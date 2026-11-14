package apiclient

// batch_test.go — the streaming-import upload lane's client surface:
// ZipFiles builds a valid deterministic zip of the staged batch files,
// and PostUploadBatch rides the existing upload lane with the testrun
// ref header and the live (no auto-finish) switch.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestZipFilesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"a-result.json":           `{"uuid":"a"}`,
		"sub/0f1e-attachment.png": "\x89PNG",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := ZipFiles(context.Background(), dir, []string{"a-result.json", "sub/0f1e-attachment.png"})
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	r.Finish(nil)
	zr, zerr := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if zerr != nil {
		t.Fatalf("not a valid zip: %v", zerr)
	}
	got := map[string]string{}
	for _, f := range zr.File {
		rc, oerr := f.Open()
		if oerr != nil {
			t.Fatal(oerr)
		}
		body, _ := io.ReadAll(rc)
		_ = rc.Close()
		got[f.Name] = string(body)
	}
	for name, want := range files {
		if got[name] != want {
			t.Fatalf("entry %s = %q, want %q", name, got[name], want)
		}
	}
	if len(got) != len(files) {
		t.Fatalf("zip carries %d entries, want %d", len(got), len(files))
	}
}

func TestPostUploadBatchWire(t *testing.T) {
	var gotPath, gotRef, gotLive, gotCT, gotExec string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotRef, gotLive = r.URL.Path, r.Header.Get("X-Testrun-Ref"), r.URL.Query().Get("live")
		gotCT, gotExec = r.Header.Get("Content-Type"), r.Header.Get("X-Testrun-Executor")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"batchId": "b1", "testrunId": "t1", "lifecycle": "live", "verdict": "unknown",
		})
	}))
	t.Cleanup(srv.Close)

	c := New(srv.URL, "", 5*time.Second)
	res, err := c.PostUploadBatch(context.Background(), "acme", "ci#42", "a title", true,
		`{"name":"testorama-agent"}`, strings.NewReader("zip-bytes"))
	if err != nil {
		t.Fatal(err)
	}
	if res.BatchID != "b1" || res.TestRunID != "t1" {
		t.Fatalf("decoded result = %+v", res)
	}
	if gotPath != "/api/v1/projects/acme/uploads" || gotRef != "ci#42" || gotLive != "1" || gotCT != "application/zip" {
		t.Fatalf("wire shape wrong: path=%s ref=%s live=%s ct=%s", gotPath, gotRef, gotLive, gotCT)
	}
	if gotExec != `{"name":"testorama-agent"}` {
		t.Fatalf("X-Testrun-Executor = %q, want the executor JSON", gotExec)
	}

	// The final batch (live=false) leaves the run open server-side; an
	// empty executor sends no header at all.
	if _, err := c.PostUploadBatch(context.Background(), "acme", "ci#42", "", false,
		"", strings.NewReader("zip-bytes")); err != nil {
		t.Fatal(err)
	}
	if gotLive != "" {
		t.Fatalf("live= present on the final batch: %q", gotLive)
	}
	if gotExec != "" {
		t.Fatalf("empty executor still sent a header: %q", gotExec)
	}
}

// TestBatchFilesDecodeAndCounts pins the fix-upload-dedup honest-response
// seam: the per-file outcomes ride the batch wire (files[].status:
// stored | noop | quarantined) and FileOutcomeCounts derives the
// imported/deduped/quarantined vocabulary the direct lane reports —
// noop = deduped (identical content already in this testRun).
func TestBatchFilesDecodeAndCounts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"batchId": "b1", "testrunId": "t1", "lifecycle": "finished", "verdict": "passed",
			"files": []map[string]any{
				{"filename": "a.json", "status": "stored", "version": 1},
				{"filename": "r2/a.json", "status": "noop", "version": 1,
					"detail": "identical content already in this testRun (deduped)"},
				{"filename": "bad.json", "status": "quarantined", "version": 1},
			},
		})
	}))
	t.Cleanup(srv.Close)

	c := New(srv.URL, "", 5*time.Second)
	res, err := c.PostUploadBatch(context.Background(), "acme", "ci#42", "", false,
		"", strings.NewReader("zip-bytes"))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Files) != 3 {
		t.Fatalf("files decoded = %d, want 3 (the per-file outcomes ride the wire)", len(res.Files))
	}
	if res.Files[1].Status != "noop" || !strings.Contains(res.Files[1].Detail, "deduped") {
		t.Fatalf("noop outcome = %+v, want the deduped detail", res.Files[1])
	}
	stored, deduped, quarantined := FileOutcomeCounts(res.Files)
	if stored != 1 || deduped != 1 || quarantined != 1 {
		t.Fatalf("counts = stored %d deduped %d quarantined %d, want 1/1/1", stored, deduped, quarantined)
	}
	// The silent case: no files decoded (older server) counts zeros, never panics.
	if s, d, q := FileOutcomeCounts(nil); s != 0 || d != 0 || q != 0 {
		t.Fatalf("nil files = %d/%d/%d, want 0/0/0", s, d, q)
	}
}

func TestPostUploadBatchSurfacesAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": 409, "error": "testrun-closed", "message": "the run is closed",
		})
	}))
	t.Cleanup(srv.Close)
	c := New(srv.URL, "", 5*time.Second)
	_, err := c.PostUploadBatch(context.Background(), "acme", "ci#42", "", false,
		"", strings.NewReader("zip-bytes"))
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 409 || ae.Code != "testrun-closed" {
		t.Fatalf("err = %v, want the APIError envelope", err)
	}
}

// TestZipStreamFinishUnwindsFailedAttempt pins the retry discipline: a
// request that fails before consuming the body leaves no writer blocked
// on the pipe — Finish unblocks it, and a fresh ZipFiles stream is
// independent of the dead one.
func TestZipStreamFinishUnwindsFailedAttempt(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a-result.json"), []byte(`{"uuid":"a"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	zs := ZipFiles(context.Background(), dir, []string{"a-result.json"})
	// Simulate a request that never reads the body.
	sentinel := errors.New("connection refused")
	done := make(chan struct{})
	go func() {
		zs.Finish(sentinel)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Finish did not unwind the writer goroutine")
	}
	if _, err := zs.Read(make([]byte, 8)); !errors.Is(err, sentinel) {
		t.Fatalf("read after failed attempt = %v, want the request error", err)
	}
	// A retry builds a fresh, working stream from the same spool.
	zs2 := ZipFiles(context.Background(), dir, []string{"a-result.json"})
	raw, err := io.ReadAll(zs2)
	if err != nil {
		t.Fatal(err)
	}
	zs2.Finish(nil)
	if zr, zerr := zip.NewReader(bytes.NewReader(raw), int64(len(raw))); zerr != nil || len(zr.File) != 1 {
		t.Fatalf("retry stream invalid: %v (%d entries)", zerr, len(zr.File))
	}
}
