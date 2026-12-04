package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mustWriteFile, mustMkdirAll and mustChdir fail the test on their error:
// a fixture that did not land, or a cwd that did not change, would
// otherwise fail the test's own reads later, or run it in the wrong tree.
func mustWriteFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func mustMkdirAll(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
}

func mustChdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir %s: %v", dir, err)
	}
}

func chdirTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range []string{"justfile", "go.mod"} {
		mustWriteFile(t, filepath.Join(dir, f), []byte("x"))
	}
	mustMkdirAll(t, filepath.Join(dir, "examples"))
	wd, _ := os.Getwd()
	t.Cleanup(func() {
		if err := os.Chdir(wd); err != nil {
			t.Errorf("restore the cwd %s: %v", wd, err)
		}
	})
	mustChdir(t, dir)
	return dir
}

func TestReportFromState(t *testing.T) {
	dir := chdirTemp(t)
	mustMkdirAll(t, filepath.Join(dir, ".demo"))
	mustWriteFile(t, filepath.Join(dir, stateFile), []byte(
		`{"ts":"2026-11-22T09:00:00Z","shape":"large","series":"probe","run":1,"ref":"REF1","testrun_id":"01HSTATE","report_url":"http://x/testruns/01HSTATE/report/","seed":42}`+"\n"))

	f, ok := reportFromState("REF1")
	if !ok || f.ID != "01HSTATE" {
		t.Fatalf("f = %+v ok=%v", f, ok)
	}
	if _, ok := reportFromState("MISSING"); ok {
		t.Fatal("missing ref must not resolve")
	}
	// Malformed lines are skipped, later exact matches still found.
	mustWriteFile(t, filepath.Join(dir, stateFile), []byte("garbage\n"+`{"ref":"R2","testrun_id":"ID2"}`+"\n"))
	if f, ok := reportFromState("R2"); !ok || f.ID != "ID2" {
		t.Fatalf("f = %+v ok=%v", f, ok)
	}
}

func TestReportFromAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.RawQuery, "external_ref") {
			t.Errorf("filter missing: %s", r.URL.RawQuery)
		}
		if strings.Contains(r.URL.Path, "examples-huge") {
			if _, err := w.Write([]byte(`{"data":[]}`)); err != nil { // not in this project
				t.Errorf("stub answer: %v", err)
			}
			return
		}
		if _, err := w.Write([]byte(`{"data":[{"id":"01HAPIID","title":"Large example suite (seed 42)"}]}`)); err != nil {
			t.Errorf("stub answer: %v", err)
		}
	}))
	defer srv.Close()
	// DEMO_BASE is the HOST part only (justfile semantics); the port
	// always rides separately.
	base, port, _ := strings.Cut(strings.TrimPrefix(srv.URL, "http://"), ":")
	t.Setenv("DEMO_BASE", "http://"+base)
	t.Setenv("DEMO_PORT", port)

	f, err := reportFromAPI(context.Background(), "large-42-20261122090000")
	if err != nil || f.ID != "01HAPIID" || f.Project != "examples-large" || f.Title == "" {
		t.Fatalf("f = %+v err=%v", f, err)
	}
}

func TestReportFromAPIDown(t *testing.T) {
	t.Setenv("DEMO_BASE", "http://127.0.0.1") // host part only (justfile semantics)
	t.Setenv("DEMO_PORT", "1")                // nothing listens on :1
	f, err := reportFromAPI(context.Background(), "whatever")
	if err != nil || f.ID != "" {
		t.Fatalf("a down server is a miss, not an error: %+v %v", f, err)
	}
}

func TestRunReportCommand(t *testing.T) {
	dir := chdirTemp(t)
	mustMkdirAll(t, filepath.Join(dir, ".demo"))
	mustWriteFile(t, filepath.Join(dir, stateFile), []byte(
		`{"ts":"t","shape":"large","run":1,"ref":"REF1","testrun_id":"01HSTATE","report_url":"u"}`+"\n"))
	t.Setenv("DEMO_BASE", "http://127.0.0.1:1")
	t.Setenv("DEMO_PORT", "")

	// Missing arg → usage error.
	if err := runReport(context.Background(), nil); err == nil {
		t.Fatal("missing ref must error")
	}
	if err := runReport(context.Background(), []string{"REF1", "extra"}); err == nil {
		t.Fatal("two args must error")
	}

	// State hit: human form.
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := runReport(context.Background(), []string{"REF1"})
	_ = w.Close() // the test's own stdout pipe: the close only releases the descriptor (fix-lint-gosec, R-LG-2)
	os.Stdout = old
	out := make([]byte, 1<<16)
	n, _ := r.Read(out)
	if err != nil {
		t.Fatalf("runReport: %v", err)
	}
	s := string(out[:n])
	for _, want := range []string{"REF1", "RUN-1HSTATE", "viewer", "page"} {
		if !strings.Contains(s, want) {
			t.Errorf("output missing %q:\n%s", want, s)
		}
	}

	// JSON form (--json rides argv).
	old = os.Stdout
	r, w, _ = os.Pipe()
	os.Stdout = w
	err = runReport(context.Background(), []string{"REF1", "--json"})
	_ = w.Close() // the test's own stdout pipe: the close only releases the descriptor (fix-lint-gosec, R-LG-2)
	os.Stdout = old
	n, _ = r.Read(out)
	if err != nil {
		t.Fatal(err)
	}
	var res Result
	if err := json.Unmarshal(out[:n], &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out[:n])
	}
	if !res.OK || res.TestRunID != "01HSTATE" || len(res.Links) != 2 {
		t.Errorf("res = %+v", res)
	}

	// A miss is an honest error.
	if err := runReport(context.Background(), []string{"NOPE"}); err == nil {
		t.Fatal("unresolved ref must error")
	}
}

func TestReportURLs(t *testing.T) {
	if got, want := reportURL("http://b:1", "01HX"), "http://b:1/testruns/01HX/report/"; got != want {
		t.Errorf("reportURL = %q", got)
	}
	if got, want := testrunURL("http://b:1", "01HX"), "http://b:1/testruns/01HX"; got != want {
		t.Errorf("testrunURL = %q", got)
	}
}
