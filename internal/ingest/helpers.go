package ingest

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// Storage keys (spec 03 layout; paths are opaque to clients).

func rawKey(projectID, testRunID, name string, version int) string {
	if version <= 1 {
		return fmt.Sprintf("p/%s/l/%s/raw/%s", projectID, testRunID, name)
	}
	// Changed content → new immutable raw version, suffix -v2, -v3, … —
	// URL-safe for the /files/{ref} serving path (spec 02/03).
	return fmt.Sprintf("p/%s/l/%s/raw/%s-v%d", projectID, testRunID, name, version)
}

// The quarantine prefix (p/{project}/l/{run}/quarantine/…) was written by
// builds before the packs: a parse failure's bytes are a raw member now,
// and the event's key names that member (add-ingest-batch-packs, ruling
// 6). No build writes the prefix; the manual delete takes what remains.

func blobKey(orgID, hash string) string { return orgID + "/blobs/" + hash }

// IsBlobKey reports whether a storage key is a content-addressed blob
// reference ({org}/blobs/{sha256}) rather than a raw/quarantine path.
// Raw keys are p/{project}/l/{run}/… and cannot contain a /blobs/
// segment (project ids are slash-free by sanitizeName). purgeRaw uses
// this to skip object deletion for blob-keyed registry rows: those
// bytes belong to the blob plane's refcount sweep, whose TTL (the
// attachments ladder) is the honest lifetime for attachment bytes
// (fix-db-bloat-and-storage-view: one copy, one TTL).
//
// STRICT grammar (review fix): exactly {org}/blobs/{64 lowercase hex},
// three segments. Raw keys are p/{project}/l/{run}/raw/{name} where
// {name} is client-chosen and MAY contain "/blobs/" — a substring test
// let a crafted filename make purgeRaw skip the delete forever (an
// unbounded raw-object leak that outlives retention).
func IsBlobKey(key string) bool {
	parts := strings.Split(key, "/")
	if len(parts) != 3 || parts[0] == "" || parts[0] == "p" || parts[1] != "blobs" || len(parts[2]) != 64 {
		return false
	}
	for _, c := range parts[2] {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// THE PACK GRAMMAR (openspec add-ingest-batch-packs, design §3) lives in
// package storage — the layout's owner, below every reader of a ref (the
// pack read of internal/blobstore dispatches on it). These are the ingest
// package's names for it, beside IsBlobKey: the builders the batch writer
// uses, and the strict classifier and parser of member refs.
//
// A ref is {pack key}/{sha256 of the member's original bytes}, seven
// segments, carrying no offset, servable under /files/, and CANNOT BE
// FORGED BY AN UPLOADED FILE NAME: rawKey (and the retired quarantineKey)
// fix a raw key's fifth segment to raw or quarantine, and the strict grammar takes
// a batch id (ids.New's 32 hex) under .tpk and 64 lowercase hex after it.

func packKey(projectID, testRunID, batchID string) string {
	return storage.PackKey(projectID, testRunID, batchID)
}

func packRef(packKey, hash string) string { return storage.PackRef(packKey, hash) }

// PackRefParts parses a pack ref into its pack's key and the member's
// hash; ok=false for every other shape.
func PackRefParts(ref string) (packKey, hash string, ok bool) { return storage.PackRefParts(ref) }

// IsPackRef reports whether a storage ref names a pack member.
func IsPackRef(ref string) bool { return storage.IsPackRef(ref) }

// Deterministic id minting (openspec add-orgs-tenancy rules 1-2, via
// internal/model): the 48-bit ms timestamp prefix keeps inserts
// time-sortable, the 80-bit sha over the identity inputs keeps re-ingest
// and rebuild idempotent. testRuns derive from (org, project,
// external_ref); results from (testRun, filename, occurrence) — cases
// keep their c-hash24 stable-key shape (no registered prefix yet).

func testRunIDFor(orgID, projectID, externalRef string, now int64) string {
	return model.DeterministicID(model.PrefixRun, now, orgID, projectID, externalRef)
}

func caseIDFor(projectID, stableKey string) string {
	return "c" + hash24(projectID+"\x00"+stableKey)
}

func resultIDFor(testRunID, filename string, occurrence int, now int64) string {
	return model.DeterministicID(model.PrefixResult, now,
		testRunID, filename, strconv.Itoa(occurrence))
}

func hash24(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:12]) // 24 hex chars
}

// sanitizeName enforces safe relative paths for uploaded file names
// (zip guards, spec 02: no ../, no absolute paths).
func sanitizeName(name string) error {
	if name == "" {
		return fmt.Errorf("empty file name")
	}
	if len(name) > 512 {
		return fmt.Errorf("file name too long")
	}
	clean := path.Clean(strings.ReplaceAll(name, "\\", "/"))
	if strings.HasPrefix(clean, "/") || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("unsafe file name %q", name)
	}
	if clean == "." {
		return fmt.Errorf("empty file name %q", name)
	}
	return nil
}

// SQL value helpers.

func nullString(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }

func nullableInt(i int64) sql.NullInt64 { return sql.NullInt64{Int64: i, Valid: i != 0} }

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// JSON helpers (portable TEXT columns; empty slices as '[]').

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

func paramsJSON(ps []model.Param) string {
	if len(ps) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(ps)
	return string(b)
}

func stepsJSON(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "[]"
	}
	return string(raw)
}

func linksJSON(ls []model.Link) string {
	if len(ls) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(ls)
	return string(b)
}

// attachmentsJSON persists a result's declared attachment refs so late
// attachment batches can link by source name (spec 02 out-of-order).
func attachmentsJSON(atts []model.AttachmentInput) string {
	if len(atts) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(atts)
	return string(b)
}

// dedupeFiles keeps the last occurrence of duplicate filenames within one
// batch: the run-file registry is one row per (batch, filename, version).
func dedupeFiles(files []FileInput) []FileInput {
	if len(files) < 2 {
		return files
	}
	idx := map[string]int{}
	out := make([]FileInput, 0, len(files))
	for _, f := range files {
		if i, ok := idx[f.Name]; ok {
			out[i] = f
			continue
		}
		idx[f.Name] = len(out)
		out = append(out, f)
	}
	return out
}

// effectiveMime applies the magic-byte fallback when the declared type is
// empty or a generic bucket (spec 02: declared type wins, fallback magic
// bytes).
func effectiveMime(content []byte, declared string) string {
	switch strings.ToLower(strings.TrimSpace(declared)) {
	case "", "application/octet-stream", "binary/octet-stream", "application/binary":
		if m := sniffMime(content); m != "" {
			return m
		}
	}
	return declared
}

// sniffMime detects common content types by magic bytes.
func sniffMime(b []byte) string {
	switch {
	case len(b) >= 8 && bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "image/jpeg"
	case len(b) >= 6 && (bytes.HasPrefix(b, []byte("GIF87a")) || bytes.HasPrefix(b, []byte("GIF89a"))):
		return "image/gif"
	case len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp"
	case len(b) >= 4 && bytes.HasPrefix(b, []byte("%PDF")):
		return "application/pdf"
	case len(b) >= 4 && bytes.Equal(b[:4], []byte("PK\x03\x04")):
		return "application/zip"
	}
	// No binary magic: treat NUL-free leading bytes as text.
	if n := len(b); n > 0 {
		probe := n
		if probe > 512 {
			probe = 512
		}
		if !bytes.ContainsRune(b[:probe], 0) {
			return "text/plain; charset=utf-8"
		}
	}
	return ""
}

// chainJSON records the declared transform chain per testRun (spec 02).
func chainJSON(ts []Transform) string {
	b, _ := json.Marshal(chainFrom(ts))
	return string(b)
}

// firstNormalizer picks the batch's format@version for the testRun row.
func firstNormalizer(results []model.Result) string {
	for _, r := range results {
		if r.Normalizer != "" {
			return r.Normalizer
		}
	}
	return ""
}

func nowMillis() int64 { return time.Now().UnixMilli() }
