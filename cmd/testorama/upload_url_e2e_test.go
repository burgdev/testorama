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
	"github.com/burgdev/testorama/internal/commands"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
