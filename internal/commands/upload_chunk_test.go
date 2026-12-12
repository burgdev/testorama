package commands

// upload_chunk_test.go — add-chunked-uploads (Block 5 B5-01a/B5-02),
// the CLI side: the chunk planner (result+attachment affinity, bounds,
// oversized units), the chunked --results-dir lane's wire contract
// (live=1 on every chunk but the last, chunks partition the dir, the
// finish rides the final chunk), the landed-hash resume probe, and the
// adaptive re-chunk on a cap 400.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/testutil/cienv"
)

// ---------- the chunk planner ----------

// writeResults seeds a results dir with n results; every attachEvery-th
// result references attachment file "att-i.txt" written alongside.
func writeResults(t *testing.T, dir string, n, attachEvery int) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("r%04d-result.json", i)
		body := fmt.Sprintf(`{"historyId":"h-%d","name":"t%d","fullName":"S.t%d","status":"passed","start":1,"stop":2`, i, i, i)
		if attachEvery > 0 && i%attachEvery == 0 {
			att := fmt.Sprintf("att-%d.txt", i)
			if err := os.WriteFile(filepath.Join(dir, att), []byte(fmt.Sprintf("attachment bytes %d", i)), 0o600); err != nil {
				t.Fatal(err)
			}
			body += `,"attachments":[{"name":"log","source":"` + att + `","type":"text/plain"}]`
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body+"}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPlanChunksKeepsResultWithAttachment(t *testing.T) {
	dir := t.TempDir()
	writeResults(t, dir, 10, 3) // results r0,r3,r6,r9 each reference an att
	files, err := collectResultFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	chunks := planChunks(dir, files, 4, 0)
	if len(chunks) < 2 {
		t.Fatalf("chunks = %d, want a split at 4 files/chunk", len(chunks))
	}
	seen := map[string]bool{}
	for _, c := range chunks {
		if len(c) > 4 {
			t.Fatalf("chunk exceeds the file bound: %v", c)
		}
		for _, f := range c {
			if seen[f] {
				t.Fatalf("file %s posted twice", f)
			}
			seen[f] = true
		}
	}
	if len(seen) != len(files) {
		t.Fatalf("chunks cover %d files, want %d", len(seen), len(files))
	}
	// Affinity: each result rides the chunk its attachment rides.
	attChunk := map[string]int{}
	for i, c := range chunks {
		for _, f := range c {
			if strings.HasPrefix(filepath.Base(f), "att-") {
				attChunk[f] = i
			}
		}
	}
	for i, c := range chunks {
		for _, f := range c {
			base := filepath.Base(f)
			if !strings.HasPrefix(base, "r") {
				continue
			}
			for att, ci := range attChunk {
				want := fmt.Sprintf("att-%s.txt", strings.TrimPrefix(strings.TrimSuffix(base, "-result.json"), "r"))
				if att == want && ci != i {
					t.Fatalf("result %s (chunk %d) separated from its attachment %s (chunk %d)", base, i, att, ci)
				}
			}
		}
	}
}

func TestPlanChunksByteBound(t *testing.T) {
	dir := t.TempDir()
	writeResults(t, dir, 6, 0)
	files, err := collectResultFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	// A byte bound smaller than 3 files' worth: chunks of ≤2.
	var one int64
	for _, f := range files {
		if st, err := os.Stat(filepath.Join(dir, f)); err == nil {
			one = st.Size()
		}
	}
	if one <= 0 {
		t.Fatal("fixture produced empty files")
	}
	chunks := planChunks(dir, files, 0, one*2+1)
	for _, c := range chunks {
		if len(c) > 2 {
			t.Fatalf("byte bound not honored: chunk %v", c)
		}
	}
	if len(chunks) < 3 {
		t.Fatalf("chunks = %d, want ≥3 under a 2-file byte bound", len(chunks))
	}
}

func TestPlanChunksSingleChunkUnsplit(t *testing.T) {
	dir := t.TempDir()
	writeResults(t, dir, 5, 0)
	files, err := collectResultFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	chunks := planChunks(dir, files, 100, 1<<30)
	if len(chunks) != 1 || len(chunks[0]) != 5 {
		t.Fatalf("small set must stay one chunk, got %v", chunks)
	}
}

// ---------- the chunked lane (fake server) ----------

// fakeChunkServer records the chunk POSTs and answers the landed probe.
type fakeChunkServer struct {
	mu        sync.Mutex
	srv       *httptest.Server
	live      []string // ?live= per batch POST
	zipped    [][]string
	finished  int
	created   int
	landed    map[string]bool // hash → landed
	probeHits int
	probe404  bool // simulate an older server: no probe route
	capOnce   int  // answer batch-too-large with this cap on first POST
	posts     int
}

func newFakeChunkServer(t *testing.T) *fakeChunkServer {
	t.Helper()
	cienv.Scrub(t)
	f := &fakeChunkServer{landed: map[string]bool{}}
	mux := http.NewServeMux()
	view := func(lifecycle, verdict string) map[string]any {
		return map[string]any{
			"id": "tr-1", "projectId": "p1", "externalRef": "ci#1",
			"lifecycle": lifecycle, "verdict": verdict,
			"counters": map[string]any{"passed": 1, "total": 1},
		}
	}
	mux.HandleFunc("POST /api/v1/projects/{p}/uploads", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.posts++
		capOnce, armed := f.capOnce, f.capOnce > 0
		if armed {
			f.capOnce = 0
		}
		idx := len(f.live)
		f.mu.Unlock()
		if armed {
			w.Header().Set("X-Max-Batch-Files", fmt.Sprint(capOnce))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": 400, "error": "batch-too-large",
				"message":  fmt.Sprintf("batch of 5 files exceeds the cap of %d files per batch", capOnce),
				"guidance": "split into smaller batches (the CLI chunks automatically)",
			})
			return
		}
		body, _ := io.ReadAll(r.Body)
		var names []string
		if zr, zerr := zip.NewReader(bytes.NewReader(body), int64(len(body))); zerr == nil {
			for _, zf := range zr.File {
				names = append(names, zf.Name)
			}
		}
		f.mu.Lock()
		f.live = append(f.live, r.URL.Query().Get("live"))
		if idx < len(f.zipped) || idx == len(f.zipped) {
			f.zipped = append(f.zipped, names)
		}
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"batchId": fmt.Sprintf("b-%d", idx+1), "testrunId": "tr-1", "externalRef": "ci#1",
			"lifecycle": "live", "verdict": "unknown",
			"counters": map[string]any{"passed": 1, "total": 1},
		})
	})
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.created++
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(view("live", "unknown"))
	})
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns/{id}/finish", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.finished++
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(view("finished", "passed"))
	})
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns/{id}/uploads/landed", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.probeHits++
		is404 := f.probe404
		landed := map[string]bool{}
		for k, v := range f.landed {
			landed[k] = v
		}
		f.mu.Unlock()
		if is404 {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"status": 404, "error": "not-found"})
			return
		}
		var req struct {
			Hashes []string `json:"hashes"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		out := []string{}
		for _, h := range req.Hashes {
			if landed[h] {
				out = append(out, h)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"landed": out})
	})
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns/{id}/upload-lease", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"testrunId": "tr-1", "uploading": true,
				"leaseRefreshedAt": 1794429600000, "graceMs": 300000},
		})
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func runChunkedUpload(t *testing.T, apiURL, dir string, extra ...string) error {
	t.Helper()
	args := append([]string{
		"--api-url", apiURL, "--project", "p1", "--testrun-ref", "ci#1",
		"--format", "text", "--retries", "1", "-d", dir, "--no-git-props",
	}, extra...)
	return Upload(args)
}

func TestUploadDirChunksAndFinishSemantics(t *testing.T) {
	f := newFakeChunkServer(t)
	dir := t.TempDir()
	writeResults(t, dir, 7, 0)

	_, errOut := captureOutput(t, func() error {
		return runChunkedUpload(t, f.srv.URL, dir, "--chunk-files", "3")
	})
	if !strings.Contains(errOut, "testrun tr-1") {
		t.Fatalf("stderr missing the outcome line:\n%s", errOut)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.live) != 3 {
		t.Fatalf("chunk POSTs = %d, want 3 (7 files at 3/chunk)", len(f.live))
	}
	for i, l := range f.live[:len(f.live)-1] {
		if l != "1" {
			t.Fatalf("chunk %d live=%q, want 1 (intermediate chunks never finish)", i+1, l)
		}
	}
	if f.live[len(f.live)-1] != "" {
		t.Fatalf("final chunk live=%q, want absent (the finish rides it)", f.live[len(f.live)-1])
	}
	posted := map[string]int{}
	for i, c := range f.zipped {
		if len(c) > 3 {
			t.Fatalf("chunk %d carries %d files, want ≤3", i+1, len(c))
		}
		for _, n := range c {
			posted[n]++
		}
	}
	if len(posted) != 7 {
		t.Fatalf("chunks posted %d distinct files, want 7", len(posted))
	}
	for n, c := range posted {
		if c != 1 {
			t.Fatalf("file %s posted %d times", n, c)
		}
	}
	// Leased session: resolve + begin once, explicit close at the end.
	if f.created != 1 || f.finished != 1 {
		t.Fatalf("create/finish = %d/%d, want 1/1", f.created, f.finished)
	}
}

func TestUploadDirOneChunkStaysClassic(t *testing.T) {
	f := newFakeChunkServer(t)
	dir := t.TempDir()
	writeResults(t, dir, 4, 0)
	_, _ = captureOutput(t, func() error {
		return runChunkedUpload(t, f.srv.URL, dir, "--chunk-files", "5000")
	})
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.live) != 1 || f.live[0] != "" {
		t.Fatalf("one-chunk set must POST once without live, got %v", f.live)
	}
	if f.probeHits != 0 {
		t.Fatalf("single-chunk uploads skip the probe, got %d", f.probeHits)
	}
}

func TestUploadDirResumeSkipsLandedFiles(t *testing.T) {
	f := newFakeChunkServer(t)
	dir := t.TempDir()
	writeResults(t, dir, 6, 0)
	files, err := collectResultFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate an interrupted earlier run: the first three files' hashes
	// already landed.
	landedSet := map[string]bool{}
	for _, rel := range files[:3] {
		h, err := fileHash(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		landedSet[h] = true
	}
	f.mu.Lock()
	f.landed = landedSet
	f.mu.Unlock()

	_, errOut := captureOutput(t, func() error {
		return runChunkedUpload(t, f.srv.URL, dir, "--chunk-files", "3")
	})
	if !strings.Contains(errOut, "testrun tr-1") {
		t.Fatalf("stderr missing the outcome line:\n%s", errOut)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.probeHits != 1 {
		t.Fatalf("probe hits = %d, want 1 (multi-chunk uploads probe)", f.probeHits)
	}
	posted := map[string]bool{}
	for _, c := range f.zipped {
		for _, n := range c {
			posted[n] = true
		}
	}
	if len(posted) != 3 {
		t.Fatalf("re-run posted %d files, want exactly the 3 un-landed (%v)", len(posted), posted)
	}
	for _, rel := range files[:3] {
		if posted[rel] {
			t.Fatalf("landed file %s was re-POSTed", rel)
		}
	}
	if len(f.live) != 1 || f.live[0] != "" {
		t.Fatalf("after the skip one chunk remains and carries the finish, got %v", f.live)
	}
}

func TestUploadDirFullResumeZeroBatches(t *testing.T) {
	f := newFakeChunkServer(t)
	dir := t.TempDir()
	writeResults(t, dir, 3, 0)
	files, err := collectResultFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	landedSet := map[string]bool{}
	for _, rel := range files {
		h, err := fileHash(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		landedSet[h] = true
	}
	f.mu.Lock()
	f.landed = landedSet
	f.mu.Unlock()

	_, errOut := captureOutput(t, func() error {
		return runChunkedUpload(t, f.srv.URL, dir, "--chunk-files", "2")
	})
	if !strings.Contains(errOut, "testrun tr-1") {
		t.Fatalf("stderr missing the outcome line:\n%s", errOut)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.live) != 0 {
		t.Fatalf("full resume POSTed %d batches, want 0", len(f.live))
	}
	if f.finished != 1 {
		t.Fatalf("full resume must finish explicitly, finished=%d", f.finished)
	}
}

func TestUploadDirProbe404DegradesToFullUpload(t *testing.T) {
	f := newFakeChunkServer(t)
	f.mu.Lock()
	f.probe404 = true
	f.mu.Unlock()
	dir := t.TempDir()
	writeResults(t, dir, 5, 0)
	_, _ = captureOutput(t, func() error {
		return runChunkedUpload(t, f.srv.URL, dir, "--chunk-files", "2")
	})
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.probeHits != 1 {
		t.Fatalf("probe attempts = %d, want 1", f.probeHits)
	}
	n := 0
	for _, c := range f.zipped {
		n += len(c)
	}
	if n != 5 {
		t.Fatalf("degraded probe must fall back to the full upload, posted %d files", n)
	}
}

func TestUploadDirAdaptsToServerCap(t *testing.T) {
	f := newFakeChunkServer(t)
	f.mu.Lock()
	f.capOnce = 2 // first POST: refuse, advertise cap 2
	f.mu.Unlock()
	dir := t.TempDir()
	writeResults(t, dir, 5, 0)
	_, errOut := captureOutput(t, func() error {
		return runChunkedUpload(t, f.srv.URL, dir, "--chunk-files", "5")
	})
	if strings.Contains(errOut, "upload failed") {
		t.Fatalf("the CLI must adapt to the cap instead of failing:\n%s", errOut)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, c := range f.zipped {
		if len(c) > 2 {
			t.Fatalf("chunk %d carries %d files, want ≤2 (the advertised cap)", i+1, len(c))
		}
	}
	n := 0
	for _, c := range f.zipped {
		n += len(c)
	}
	if n != 5 {
		t.Fatalf("all files must land after the re-chunk, got %d", n)
	}
}

// guard imports used only in some builds of this file.
var _ = context.Background
