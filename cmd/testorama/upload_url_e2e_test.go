// CLI URL-source e2e (openspec add-remote-import): `testo upload <URL>`
// against a real served Allure 2 report — classify client-side through
// the same importfmt registry, stream through the batch lane, and with
// --include-report upload the report snapshot artifact (verifiable via
// the run's report URL). Plus the honest classification-error envelope
// for an unrecognized location.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/commands"
)

// serveReportFixture serves importfmt's committed report fixture as a
// published report (index.html at the root — the GH-Pages shape, so the
// location classifies through the static-report marker).
func serveReportFixture(t *testing.T) string {
	t.Helper()
	fs := http.FileServer(http.Dir(filepath.Join("..", "..", "internal", "importfmt", "testdata", "report")))
	srv := httptest.NewServer(fs)
	t.Cleanup(srv.Close)
	return srv.URL + "/"
}

func TestE2EUploadURLReport(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	src := serveReportFixture(t)

	stdout, stderr, err := e2eRun(t, bin, "upload",
		"--api-url", base, "--project", "e2e-url", "--testrun-ref", "url#1",
		"--format", "json", src)
	if err != nil {
		t.Fatalf("upload URL: %v\nstderr:\n%s", err, stderr)
	}
	var res commands.BatchResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &res); err != nil {
		t.Fatalf("stdout not one JSON object: %v\n%s", err, stdout)
	}
	// The shape-true fixture (pinned by importfmt's own model-layer
	// test): 4 counted results (the flaky retry pair collapses), 1 flaky.
	if res.Counts.Total != 4 || res.Counts.Passed != 2 ||
		res.Counts.Failed != 1 || res.Counts.Broken != 1 || res.Counts.Flaky != 1 {
		t.Fatalf("counts = %+v (stderr: %s)", res.Counts, stderr)
	}
	l := e2eWaitTestRun(t, base, "e2e-url", "url#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if l.Verdict != "failed" {
		t.Fatalf("verdict = %s", l.Verdict)
	}
}

func TestE2EUploadURLIncludeReport(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	src := serveReportFixture(t)

	stdout, stderr, err := e2eRun(t, bin, "upload",
		"--api-url", base, "--project", "e2e-url", "--testrun-ref", "url#2",
		"--format", "json", "--include-report", src)
	if err != nil {
		t.Fatalf("upload URL --include-report: %v\nstderr:\n%s", err, stderr)
	}
	var res commands.BatchResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &res); err != nil {
		t.Fatalf("stdout not one JSON object: %v\nstdout:%s\nstderr:%s", err, stdout, stderr)
	}
	// The snapshot lane: the run's report URL serves the zipped location.
	deadline := time.Now().Add(10 * time.Second)
	var zr *zip.Reader
	for time.Now().Before(deadline) {
		resp, gerr := http.Get(base + "/testruns/" + url.PathEscape(res.TestRunID) + "/report/") //nolint:noctx — e2e probe
		if gerr == nil {
			raw, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == 200 {
				if zr, gerr = zip.NewReader(bytes.NewReader(raw), int64(len(raw))); gerr == nil {
					break
				}
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if zr == nil {
		t.Fatalf("report snapshot never served (stdout: %s)", stdout)
	}
	found := map[string]bool{}
	for _, f := range zr.File {
		found[f.Name] = true
	}
	if !found["widgets/summary.json"] || !found["index.html"] {
		t.Fatalf("snapshot missing report files: %v", found)
	}
}

func TestE2EUploadURLClassificationError(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	// A location that matches no format: plain text, no listing, no
	// manifest, no report marker.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("just some text"))
	}))
	t.Cleanup(srv.Close)

	_, stderr, err := e2eRun(t, bin, "upload",
		"--api-url", base, "--project", "e2e-url", "--testrun-ref", "url#3",
		"--retries", "1", srv.URL+"/")
	if err == nil {
		t.Fatalf("unclassifiable URL accepted (stderr: %s)", stderr)
	}
	// The honest envelope: names what was probed and what was tried.
	for _, want := range []string{"cannot classify location", "probed", "format"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, stderr)
		}
	}
	if !strings.Contains(stderr, srv.URL) {
		t.Errorf("envelope does not name the URL:\n%s", stderr)
	}
}

func TestE2EUploadURLHeaderEnv(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)

	// A header-demanding host: the env-provided header must ride every
	// client-side fetch (the full report tree behind the token check).
	inner := http.FileServer(http.Dir(filepath.Join("..", "..", "internal", "importfmt", "testdata", "report")))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Ci-Auth") != "tok-123" {
			http.Error(w, "unauthorized", 401)
			return
		}
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	env := append(os.Environ(), "TESTORAMA_IMPORT_HEADER_X-Ci-Auth=tok-123")
	stdout, stderr, err := e2eRunEnv(t, env, bin, "upload",
		"--api-url", base, "--project", "e2e-url", "--testrun-ref", "url#4",
		"--format", "json", "--retries", "1", srv.URL+"/")
	if err != nil {
		t.Fatalf("header-authed upload failed: %v\nstdout:%s\nstderr:\n%s", err, stdout, stderr)
	}
	var resH commands.BatchResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &resH); err != nil {
		t.Fatalf("stdout not one JSON object: %v\nstdout:%s\nstderr:%s", err, stdout, stderr)
	}
	if resH.Counts.Total != 4 {
		t.Fatalf("header-authed import landed wrong counts: %s", stdout)
	}
}

// --- streaming lane (add-streaming-import, review findings 2 & 5) --------------

// genLargeResultsZip writes a >100 MiB allure-results zip (STORE method —
// the payload bytes stay on the wire; 120 results + 110 × 1 MiB
// attachments ≈ 110 MiB) and serves it range-capable: one whole-archive
// POST would exceed the server's default 100 MB body cap (the 413 class),
// the streaming lane must land it in bounded batches.
func genLargeResultsZip(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "big-allure-results.zip")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for i := 0; i < 120; i++ {
		w, cerr := zw.CreateHeader(&zip.FileHeader{
			Name:   fmt.Sprintf("allure-results/u%03d-result.json", i),
			Method: zip.Store,
		})
		if cerr != nil {
			t.Fatal(cerr)
		}
		if _, err = w.Write([]byte(fmt.Sprintf(
			`{"uuid":"u%03d","name":"case %d","status":"passed","start":1700000000000,"stop":1700000001000}`, i, i))); err != nil {
			t.Fatal(err)
		}
	}
	buf := make([]byte, 1<<20)
	for i := range buf { // incompressible-ish fill: store keeps the size anyway
		buf[i] = byte(i * 31)
	}
	for i := 0; i < 110; i++ {
		w, cerr := zw.CreateHeader(&zip.FileHeader{
			Name:   fmt.Sprintf("allure-results/u%03d-attachment.bin", i),
			Method: zip.Store,
		})
		if cerr != nil {
			t.Fatal(cerr)
		}
		if _, err = io.Copy(w, bytes.NewReader(buf)); err != nil {
			t.Fatal(err)
		}
	}
	if err = zw.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestE2EUploadURLStreamingLargeZip kills the 413 class end to end: a
// 110 MiB zip through the NEW CLI path (preflight + ranged members +
// bounded batch POSTs + final-batch finish) against a real server with
// the default 100 MB body cap — the old spool-then-one-POST lane died
// with HTTP 413 here; the streaming lane must finish the run with all
// 120 results and never POST more than one batch per request.
func TestE2EUploadURLStreamingLargeZip(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	p := genLargeResultsZip(t)
	fr, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fr.Close() })
	st, err := fr.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() <= 100<<20 {
		t.Fatalf("generated zip too small to prove the point: %d bytes", st.Size())
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		http.ServeContent(w, r, "", time.Time{}, io.NewSectionReader(fr, 0, st.Size()))
	}))
	t.Cleanup(srv.Close)

	stdout, stderr, err := e2eRun(t, bin, "upload",
		"--api-url", base, "--project", "e2e-url", "--testrun-ref", "url#big",
		"--format", "json", "--batch-bytes", "32mb", "--retries", "2", srv.URL+"/big.zip")
	if err != nil {
		t.Fatalf("streaming upload of a %d-byte zip failed (the 413 class must be dead): %v\nstdout:%s\nstderr:\n%s",
			st.Size(), err, stdout, stderr)
	}
	var res commands.BatchResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &res); err != nil {
		t.Fatalf("stdout not one JSON object: %v\nstdout:%s\nstderr:%s", err, stdout, stderr)
	}
	// The batch count from the CLI's summary line (evidence for the report).
	n := 0
	if _, serr := fmt.Sscanf(stderr, "%s", new(string)); serr == nil {
		for _, line := range strings.Split(stderr, "\n") {
			if strings.Contains(line, " in ") && strings.Contains(line, " batches") {
				if _, e := fmt.Sscanf(line[strings.Index(line, " in ")+4:], "%d", &n); e != nil {
					t.Logf("batch-count parse: %v (%q)", e, line)
				}
			}
		}
	}
	l := e2eWaitTestRun(t, base, "e2e-url", "url#big",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 30*time.Second)
	if l.Counts.Total != 120 || l.Counts.Passed != 120 {
		t.Fatalf("counts = %+v (stderr: %s)", l.Counts, stderr)
	}
	if l.Verdict != "passed" {
		t.Fatalf("verdict = %s", l.Verdict)
	}
	t.Logf("streamed %s (%d bytes) in %d batches; run finished with %d results",
		"the large zip", st.Size(), n, l.Counts.Total)
	if n != 0 && n < 4 {
		t.Fatalf("only %d batches for a %d-byte zip at 32mb — batching suspect", n, st.Size())
	}
}

// TestE2EUploadURLResumeZeroBatchFinish pins finding 5 end to end: a
// re-run of a fully-landed source with the same ref (shared spool dir)
// posts NOTHING, resolves the ref and finishes explicitly — exit 0, the
// run stays finished, the counts unchanged.
func TestE2EUploadURLResumeZeroBatchFinish(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	src := serveReportFixture(t)
	spool := t.TempDir()
	env := append(os.Environ(), "TESTORAMA_IMPORT_SPOOL="+spool)

	args := []string{"upload", "--api-url", base, "--project", "e2e-url",
		"--testrun-ref", "url#resume", "--format", "json"}
	stdout1, stderr1, err := e2eRunEnv(t, env, bin, append(args, src)...)
	if err != nil {
		t.Fatalf("first run: %v\nstdout:%s\nstderr:\n%s", err, stdout1, stderr1)
	}
	l1 := e2eWaitTestRun(t, base, "e2e-url", "url#resume",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)

	// Second run, same source + same ref: zero batches, explicit finish.
	stdout2, stderr2, err := e2eRunEnv(t, env, bin, append(args, src)...)
	if err != nil {
		t.Fatalf("zero-batch re-run: %v\nstdout:%s\nstderr:\n%s", err, stdout2, stderr2)
	}
	if !strings.Contains(stderr2, "nothing to upload") {
		t.Fatalf("re-run did not take the zero-batch path:\n%s", stderr2)
	}
	var res commands.BatchResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout2)), &res); err != nil {
		t.Fatalf("stdout not one JSON object: %v\n%s", err, stdout2)
	}
	if res.Lifecycle != "finished" {
		t.Fatalf("zero-batch outcome lifecycle = %s (stdout: %s)", res.Lifecycle, stdout2)
	}
	// The run is still the SAME run, finished, with unchanged counts.
	l2 := e2eTestRunByRef(t, base, "e2e-url", "url#resume")
	if l2.ID != l1.ID || l2.Lifecycle != "finished" || l2.Counts.Total != l1.Counts.Total {
		t.Fatalf("run changed across the zero-batch re-run: %+v vs %+v", l1, l2)
	}
}
