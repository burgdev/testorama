package commands

// upload_chunk.go — add-chunked-uploads (Block 5 B5-01a/B5-02), the CLI
// chunking seam: one large --results-dir upload becomes bounded batches
// against the SAME testrun, each batch its own commit, so no single
// write transaction holds the server's writer for minutes (the 288s-
// 1197s B5-01 pathology) and a client timeout can no longer roll back
// ALL ingest work (B5-02: chunks commit independently, a re-run resumes
// through the landed-hash probe).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"

	"github.com/burgdev/testorama/internal/apiclient"
)

// chunkDefaults are the CLI's chunk bounds (B5-01a): 2,000 files or 20MiB
// of uncompressed file bytes per batch, whichever trips first. 2,000 (the
// Block 5 judgment's own number) is the measured sweet spot at the 50k
// shape: ~10-15s of writer hold per chunk on a quiet machine (the 288s
// single-batch pathological hold / 29 chunks), keeping every chunk's tx
// well under the 30s p95 acceptance bar even as the recount scan grows
// with the run. The server's default cap sits at 20,000 files
// (limits.max_batch_files) — the CLI chunks 10x under it, and adapts
// down when an operator runs a lower cap. Tunable: --chunk-files /
// --chunk-bytes (env TESTORAMA_CHUNK_FILES / TESTORAMA_CHUNK_BYTES);
// --chunk-files 0 restores the classic single-batch lane.
const (
	defaultChunkFiles = 2000
	chunkProbeBatch   = 20000 // hashes per landed-probe POST (bounded bodies)
)

// planChunks splits a results dir's sorted file list into chunks:
// units are result files GROUPED with the attachment files they
// reference (the server's same-batch blob-plane classification — one
// copy of the bytes, no registry mirror rows; a shared attachment rides
// its first referencing result's chunk), packed greedily under the
// bounds (maxFiles files, maxBytes uncompressed bytes per chunk; a
// bound ≤ 0 is not applied). An oversized unit rides alone — a result
// is never split from its attachments. Deterministic: same dir, same
// chunks (sorted order, sorted attachment refs).
func planChunks(root string, files []string, maxFiles int, maxBytes int64) [][]string {
	if len(files) == 0 {
		return nil
	}
	// Attachment refs: base name → referencing result files (the tus
	// lane's scanner — .json files with an attachments array, ≤ 4MiB
	// each). Inverted to result → attachment basenames, sorted for
	// determinism.
	attsOf := map[string][]string{}
	for base, results := range scanAllResultRefs(root) {
		for _, r := range results {
			attsOf[r] = append(attsOf[r], base)
		}
	}
	for r := range attsOf {
		sort.Strings(attsOf[r])
	}
	byBase := map[string]string{} // base name → first rel in sorted order
	sizes := map[string]int64{}
	for _, f := range files {
		if base := path.Base(filepath.ToSlash(f)); byBase[base] == "" {
			byBase[base] = f
		}
		if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(f))); err == nil {
			sizes[f] = info.Size()
		}
	}
	claimed := map[string]bool{}
	var chunks [][]string
	var cur []string
	var curN int
	var curB int64
	flush := func() {
		if len(cur) > 0 {
			chunks = append(chunks, cur)
			cur, curN, curB = nil, 0, 0
		}
	}
	for _, f := range files {
		if claimed[f] {
			continue // rode an earlier result's unit
		}
		unit := []string{f}
		unitBytes := sizes[f]
		for _, base := range attsOf[f] {
			att, ok := byBase[base]
			if !ok || att == f || claimed[att] {
				continue // absent, self, or claimed by an earlier result
			}
			unit = append(unit, att)
			unitBytes += sizes[att]
		}
		for _, u := range unit {
			claimed[u] = true
		}
		if len(cur) > 0 &&
			((maxFiles > 0 && curN+len(unit) > maxFiles) ||
				(maxBytes > 0 && curB+unitBytes > maxBytes)) {
			flush()
		}
		cur = append(cur, unit...)
		curN += len(unit)
		curB += unitBytes
	}
	flush()
	return chunks
}

// fileHash is the per-file sha256 the resume probe keys on (the
// per-run content-dedup identity, fix-upload-dedup).
func fileHash(p string) (string, error) {
	f, err := os.Open(p) //nolint:gosec // G304: the user's own results dir: p is a walked file under the root the uploader was handed (fix-lint-gosec, R-LG-4)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// probeLandedHashes asks the server which of the given content hashes
// already landed in the testrun (the resume seam,
// POST .../testruns/{l}/uploads/landed). Resume is an OPTIMIZATION, so
// every failure degrades honestly: an older server (404), a busy
// moment (503) or any transport blip answers (nil, nil) — the caller
// uploads everything and the server's idempotent dedupe absorbs it.
func probeLandedHashes(ctx context.Context, cl *client, project, runID string, hashes []string) map[string]bool {
	if runID == "" || len(hashes) == 0 {
		return nil
	}
	landed := map[string]bool{}
	for start := 0; start < len(hashes); start += chunkProbeBatch {
		end := start + chunkProbeBatch
		if end > len(hashes) {
			end = len(hashes)
		}
		body, err := json.Marshal(map[string]any{"hashes": hashes[start:end]})
		if err != nil {
			return nil
		}
		var res struct {
			Landed []string `json:"landed"`
		}
		p := "/api/v1/projects/" + url.PathEscape(project) +
			"/testruns/" + url.PathEscape(runID) + "/uploads/landed"
		if err := cl.CallBytes(ctx, http.MethodPost, p, "application/json", body, &res, nil); err != nil {
			var ae *apiError
			if errors.As(err, &ae) && ae.Status == http.StatusNotFound {
				// Older server: no probe route. Degrade silently-class.
				fmt.Fprintf(os.Stderr, "%s upload: landed-hash probe unsupported by this server — uploading everything (server-side dedupe absorbs the repeat)\n", progName)
			} else {
				fmt.Fprintf(os.Stderr, "%s upload: landed-hash probe failed (%v) — uploading everything (server-side dedupe absorbs the repeat)\n", progName, err)
			}
			return nil
		}
		for _, h := range res.Landed {
			landed[h] = true
		}
	}
	return landed
}

// chunkedUploadPost posts one chunk through the batch lane. live adds
// ?live=1 (intermediate chunks never finish the run); the final chunk
// posts without it (implicit finish leaseless; a warm lease suppresses
// it and the lane's explicit close finishes).
func chunkedUploadPost(ctx context.Context, cl *client, root, proj, ref, title string,
	live bool, reportURL string, envProps map[string]string, hdrs map[string]string,
	chunk []string, onRead func(int64)) (batchResult, error) {
	q := url.Values{}
	if title != "" {
		q.Set("title", title)
	}
	if live {
		q.Set("live", "1")
	}
	p := "/api/v1/projects/" + url.PathEscape(proj) + "/uploads"
	if enc := q.Encode(); enc != "" {
		p += "?" + enc
	}
	// The ack scales with the posted file count (fix-b5-quick B5-03's
	// law, applied per chunk).
	cl.SetMaxResponseBytes(apiclient.BatchAckCap(len(chunk)))
	var res batchResult
	zs := zipSelectedStream(ctx, root, chunk, reportURL, envProps, onRead)
	err := cl.Call(ctx, http.MethodPost, p, "application/zip", zs, &res, hdrs)
	zs.finish(err)
	return res, err
}
