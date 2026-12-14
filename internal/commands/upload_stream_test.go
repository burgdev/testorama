package commands

// upload_stream_test.go — the streaming URL lane's wiring (add-streaming-import,
// review finding 2): per-batch POSTs through the batch upload lane with
// live=1 on every batch but the last, the per-source spool root, the thin
// refusal, and the ZERO-BATCH finish path (finding 5: a full resume posts
// nothing and resolves + finishes the ref's run explicitly). The import
// engine behind the seam is exercised by importfmt's own suite and the
// fat-binary e2e; here a fake StreamURLSource drives the CLI side.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

// fakeImportServer accepts the batch/testrun/finish calls the URL lane
// makes and records them.
type fakeImportServer struct {
	mu       sync.Mutex
	srv      *httptest.Server
	uploads  []string // live param per batch POST ("" = absent)
	zipped   [][]string
	created  int
	finished int
	// Upload-lease handshake (add-upload-lease): begins counted, and
	// whether each batch POST carried X-Testrun-Lease.
	begins   int
	leaseHdr []bool
}

func newFakeImportServer(t *testing.T) *fakeImportServer {
	t.Helper()
	f := &fakeImportServer{}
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
		f.uploads = append(f.uploads, r.URL.Query().Get("live"))
		f.leaseHdr = append(f.leaseHdr, r.Header.Get("X-Testrun-Lease") == "1")
		f.mu.Unlock()
		var names []string
		if body, err := io.ReadAll(r.Body); err == nil {
			if zr, zerr := zip.NewReader(bytes.NewReader(body), int64(len(body))); zerr == nil {
				for _, zf := range zr.File {
					names = append(names, zf.Name)
				}
			}
		}
		f.mu.Lock()
		f.zipped = append(f.zipped, names)
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"batchId": "b-1", "testrunId": "tr-1", "externalRef": "ci#1",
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
	// The lease endpoint (openspec add-upload-lease): begin and refresh
	// are one idempotent call; the response carries the grace window the
	// CLI paces its keeper against.
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns/{id}/upload-lease", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.begins++
		f.mu.Unlock()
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

// fakeStream stages count files across the given batch layout and drives
// the seam; it records the spool root it was handed.
type fakeStream struct {
	mu      sync.Mutex
	t       *testing.T
	gotRoot string
	gotOpts URLStreamOptions
}

func (f *fakeStream) install(t *testing.T) {
	t.Helper()
	f.t = t
	prev := StreamURLSource
	StreamURLSource = f.run
	t.Cleanup(func() { StreamURLSource = prev })
}

func (f *fakeStream) run(ctx context.Context, rawURL string, o URLStreamOptions, spoolRoot string,
	onEstimate func(URLEstimate), onBatch func(URLStreamBatch) error,
	onProgress func(int, int64, string)) (*URLStreamResult, error) {
	f.mu.Lock()
	f.gotRoot, f.gotOpts = spoolRoot, o
	f.mu.Unlock()
	if onEstimate != nil {
		onEstimate(URLEstimate{Transport: "archive", Files: 3, FilesExact: true, Bytes: 300, BytesExact: true})
	}
	// Two batches: 2 files then 1 (the Last one) — real staged files so
	// the CLI's zip+POST runs for real.
	batches := [][]string{{"a-result.json", "b-attachment.png"}, {"c-result.json"}}
	for i, names := range batches {
		dir := filepath.Join(tDir(f.t), fmt.Sprintf("batch-%d", i))
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, err
		}
		for _, n := range names {
			if err := os.WriteFile(filepath.Join(dir, n), []byte("content-of-"+n), 0o600); err != nil {
				return nil, err
			}
		}
		if err := onBatch(URLStreamBatch{Index: i + 1, Last: i == len(batches)-1, Dir: dir, Files: names}); err != nil {
			return nil, err
		}
		if onProgress != nil {
			onProgress(len(names), int64(100*(i+1)), names[0])
		}
	}
	return &URLStreamResult{Format: "allure-results", Files: 3, Results: 2, Attachments: 1}, nil
}

func tDir(t *testing.T) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), "staging")
	if err := os.MkdirAll(d, 0o750); err != nil {
		t.Fatal(err)
	}
	return d
}

// TestUploadURLStreamingBatches pins the wire contract: every batch but
// the last POSTs with live=1, the last POSTs without it (the implicit
// finish rides it), and each POST carries a valid zip of exactly the
// staged files.
func TestUploadURLStreamingBatches(t *testing.T) {
	cienv.Scrub(t)
	f := newFakeImportServer(t)
	fs := &fakeStream{}
	fs.install(t)

	out, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--format", "text", "--retries", "1", "http://src.test/report.zip",
		})
	})
	// Stream discipline (add-cli-verbosity): the outcome line is a
	// CONTRACT line — stderr — and stdout stays clean for data.
	if !strings.Contains(errOut, "testrun tr-1") {
		t.Fatalf("stderr missing the outcome line:\n%s", errOut)
	}
	if strings.Contains(out, "testrun tr-1") {
		t.Fatalf("outcome line leaked to stdout:\n%s", out)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.uploads) != 2 {
		t.Fatalf("batch POSTs = %d, want 2", len(f.uploads))
	}
	if f.uploads[0] != "1" || f.uploads[1] != "" {
		t.Fatalf("live params = %v, want [1 ] (live=1 on every batch but the last)", f.uploads)
	}
	if len(f.zipped[0]) != 2 || len(f.zipped[1]) != 1 ||
		f.zipped[1][0] != "c-result.json" {
		t.Fatalf("batch zips wrong: %v / %v", f.zipped[0], f.zipped[1])
	}
	// The lease handshake (add-upload-lease): ONE begin, the header on
	// EVERY batch, and the session's explicit close (the implicit finish
	// the last batch used to carry is suppressed under a warm lease).
	if f.begins != 1 {
		t.Fatalf("upload-lease begins = %d, want 1", f.begins)
	}
	for i, hdr := range f.leaseHdr {
		if !hdr {
			t.Fatalf("batch %d carried no X-Testrun-Lease: %v", i+1, f.leaseHdr)
		}
	}
	if f.created != 1 || f.finished != 1 {
		t.Fatalf("handshake create/finish = %d/%d, want 1/1 (idempotent resolve + explicit close)", f.created, f.finished)
	}
}

// TestUploadURLStreamingLeaselessDegrade: TESTORAMA_UPLOAD_LEASE=0 runs
// the PRE-handshake wire contract exactly — no begin, no header, no
// explicit create/finish (the implicit finish rides the last batch). The
// old-client shape the handshake must never change.
func TestUploadURLStreamingLeaselessDegrade(t *testing.T) {
	cienv.Scrub(t)
	t.Setenv("TESTORAMA_UPLOAD_LEASE", "0")
	f := newFakeImportServer(t)
	fs := &fakeStream{}
	fs.install(t)

	_, _ = captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--format", "text", "--retries", "1", "http://src.test/report.zip",
		})
	})
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.begins != 0 {
		t.Fatalf("lease begins = %d, want 0", f.begins)
	}
	for i, hdr := range f.leaseHdr {
		if hdr {
			t.Fatalf("batch %d carried X-Testrun-Lease despite the disable", i+1)
		}
	}
	if f.created != 0 || f.finished != 0 {
		t.Fatalf("classic-lane create/finish = %d/%d, want 0/0 (implicit finish on the last batch)", f.created, f.finished)
	}
	if len(f.uploads) != 2 || f.uploads[0] != "1" || f.uploads[1] != "" {
		t.Fatalf("live params = %v, want [1 ]", f.uploads)
	}
}

// TestUploadURLStreamingZeroBatchFinish pins finding 5's CLI side: a
// full resume (zero batches) POSTs nothing and closes the lifecycle
// itself — resolve + explicit finish. A successful URL upload always
// leaves the ref's run existing and finished.
func TestUploadURLStreamingZeroBatchFinish(t *testing.T) {
	cienv.Scrub(t)
	f := newFakeImportServer(t)
	prev := StreamURLSource
	StreamURLSource = func(ctx context.Context, rawURL string, o URLStreamOptions, spoolRoot string,
		onEstimate func(URLEstimate), onBatch func(URLStreamBatch) error,
		onProgress func(int, int64, string)) (*URLStreamResult, error) {
		if onEstimate != nil {
			onEstimate(URLEstimate{Transport: "archive", Files: -1})
		}
		return &URLStreamResult{Format: "allure-results", Files: 0, Resumed: 7}, nil
	}
	t.Cleanup(func() { StreamURLSource = prev })

	out, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--format", "text", "--retries", "1", "http://src.test/report.zip",
		})
	})
	if !strings.Contains(errOut, "finished") {
		t.Fatalf("stderr missing the finished outcome:\n%s", errOut)
	}
	if strings.Contains(out, "finished") {
		t.Fatalf("outcome leaked to stdout:\n%s", out)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.uploads) != 0 {
		t.Fatalf("zero-batch resume POSTed %d batches, want 0", len(f.uploads))
	}
	if f.created != 1 || f.finished != 1 {
		t.Fatalf("resolve/finish calls = %d/%d, want 1/1", f.created, f.finished)
	}
}

// TestUploadURLSpoolRootPerSource pins the spool discipline: the root is
// a hash-of-URL directory under the spool parent (env-overridable) —
// stable for one URL, distinct for two, never shared.
func TestUploadURLSpoolRootPerSource(t *testing.T) {
	cienv.Scrub(t)
	parent := t.TempDir()
	t.Setenv("TESTORAMA_IMPORT_SPOOL", parent)
	f := newFakeImportServer(t)

	var roots sync.Map
	prev := StreamURLSource
	StreamURLSource = func(ctx context.Context, rawURL string, o URLStreamOptions, spoolRoot string,
		onEstimate func(URLEstimate), onBatch func(URLStreamBatch) error,
		onProgress func(int, int64, string)) (*URLStreamResult, error) {
		roots.Store(rawURL, spoolRoot)
		return &URLStreamResult{Format: "allure-results", Resumed: 1}, nil
	}
	t.Cleanup(func() { StreamURLSource = prev })

	for _, u := range []string{"http://a.test/x.zip", "http://b.test/x.zip", "http://a.test/x.zip"} {
		if err := Upload([]string{
			"--api-url", f.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--retries", "1", u,
		}); err != nil {
			t.Fatalf("upload %s: %v", u, err)
		}
	}
	a, _ := roots.Load("http://a.test/x.zip")
	b, _ := roots.Load("http://b.test/x.zip")
	if a == b {
		t.Fatalf("two sources share the spool root %v", a)
	}
	if got, want := a.(string), filepath.Join(parent, urlSpoolKey("http://a.test/x.zip")); got != want {
		t.Fatalf("spool root = %s, want %s", got, want)
	}
	if !strings.HasPrefix(a.(string), parent) {
		t.Fatalf("spool root %s outside the parent %s", a, parent)
	}
}

// TestUploadURLAllowPrivateHostsOptIn pins the --allow-private-hosts
// plumbing: the flag rides the CLIENT lane's URLStreamOptions (and only
// there — the ref-less server lane refuses it, pinned in
// upload_serverlane_test.go). Un-flagged runs keep the zero value.
func TestUploadURLAllowPrivateHostsOptIn(t *testing.T) {
	cienv.Scrub(t)
	f := newFakeImportServer(t)

	var mu sync.Mutex
	var got []URLStreamOptions
	prev := StreamURLSource
	StreamURLSource = func(_ context.Context, _ string, o URLStreamOptions, _ string,
		_ func(URLEstimate), _ func(URLStreamBatch) error, _ func(int, int64, string)) (*URLStreamResult, error) {
		mu.Lock()
		got = append(got, o)
		mu.Unlock()
		return &URLStreamResult{Format: "allure-results", Resumed: 1}, nil
	}
	t.Cleanup(func() { StreamURLSource = prev })

	for _, tc := range []struct {
		flag bool
		want bool
	}{
		{flag: true, want: true},
		{flag: false, want: false},
	} {
		args := []string{
			"--api-url", f.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--retries", "1", "http://src.test/report.zip",
		}
		if tc.flag {
			args = append(args, "--allow-private-hosts")
		}
		_ = captureStdout(t, func() error { return Upload(args) })
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("stream invocations = %d, want 2", len(got))
	}
	if !got[0].AllowPrivateHosts {
		t.Fatal("--allow-private-hosts did not ride URLStreamOptions.AllowPrivateHosts")
	}
	if got[1].AllowPrivateHosts {
		t.Fatal("AllowPrivateHosts set without the flag")
	}
}

// TestUploadURLThinRefusal pins the thin-client behavior: with the seam
// unwired a URL positional is a usage refusal, not a crash.
func TestUploadURLThinRefusal(t *testing.T) {
	cienv.Scrub(t)
	if StreamURLSource != nil {
		t.Skip("seam wired (fat build)")
	}
	err := Upload([]string{
		"--api-url", "http://x.test", "--project", "p1", "--testrun-ref", "ci#1",
		"http://src.test/report.zip",
	})
	var ue UsageError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want a UsageError", err, err)
	}
	if !strings.Contains(err.Error(), "full testorama binary") {
		t.Fatalf("refusal does not point at the fat binary: %v", err)
	}
}

// captureOutput runs fn with BOTH os.Stdout and os.Stderr swapped for
// pipes and returns what each collected (stdout, stderr) — the stream
// discipline pin since add-cli-verbosity: results/data on stdout,
// narration and contract lines on stderr.
func captureOutput(t *testing.T, fn func() error) (string, string) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	ro, wo, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	re, we, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = wo, we
	outCh, errCh := make(chan string), make(chan string)
	go func() { raw, _ := io.ReadAll(ro); outCh <- string(raw) }()
	go func() { raw, _ := io.ReadAll(re); errCh <- string(raw) }()
	ferr := fn()
	_ = wo.Close()
	_ = we.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	out, errs := <-outCh, <-errCh
	if ferr != nil {
		t.Fatalf("Upload failed: %v\nstdout:\n%s\nstderr:\n%s", ferr, out, errs)
	}
	return out, errs
}

// captureStdout swaps os.Stdout for a pipe, runs fn, restores.
func captureStdout(t *testing.T, fn func() error) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	done := make(chan string)
	go func() {
		raw, _ := io.ReadAll(r)
		done <- string(raw)
	}()
	ferr := fn()
	_ = w.Close()
	os.Stdout = old
	out := <-done
	if ferr != nil {
		t.Fatalf("Upload failed: %v\nstdout:\n%s", ferr, out)
	}
	return out
}
