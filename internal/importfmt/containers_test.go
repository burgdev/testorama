package importfmt

// containers_test.go — the URL importer carries containers (openspec
// add-allure2-container-ingest, design §10, §11 P14): allureResultsWalk
// emits a `*-container.json` VERBATIM like a context file — under the
// resume journal, through the plain em.Add (never the attachment gate),
// counted as context (no result, not Ignored). M21 (the container left in
// Ignored) reds here.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

const p14Container = `{"uuid": "7a6b5c4d-2222-4222-8222-00000000000b", "children": ["9f8e7d6c-1111-4111-8111-00000000000a"], "befores": [{"name": "login session", "status": "passed", "start": 1900, "stop": 1990}], "afters": [{"name": "logout session", "status": "passed", "start": 2505, "stop": 2590}]}`

// p14Dir writes one result, one container and a history/ stray into dir.
func p14Dir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, body string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a1b2c3d4-0000-4000-8000-000000000001-result.json",
		`{"name": "test_container_fixtures", "status": "passed", "start": 2000, "stop": 2500, "uuid": "9f8e7d6c-1111-4111-8111-00000000000a"}`)
	write("b2c3d4e5-0000-4000-8000-000000000002-container.json", p14Container)
	write("history/history-test.json", `{"status": "passed"}`)
	return dir
}

// TestP14URLImportCarriesContainers: the container in the output
// byte-identical, Ignored without it (history/ alone counts), a resumed
// walk skipping it.
func TestP14URLImportCarriesContainers(t *testing.T) {
	dir := p14Dir(t)
	var containerFetches int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && filepath.Base(r.URL.Path) == "b2c3d4e5-0000-4000-8000-000000000002-container.json" {
			atomic.AddInt32(&containerFetches, 1)
		}
		http.ServeFile(w, r, filepath.Join(dir, filepath.Clean("/"+r.URL.Path))) //nolint:gosec // G703: the test's own fixture server: dir joined with filepath.Clean("/"+r.URL.Path), rooted at the slash so every .. collapses before the join (dir a t.TempDir child)
	}))
	t.Cleanup(srv.Close)

	// 1. The plain import: verbatim, counted as context.
	out, err := AllureResultsFormat{}.Import(context.Background(), mustOpenLocation(t, srv.URL+"/"), Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	got := fileByName(t, out, "b2c3d4e5-0000-4000-8000-000000000002-container.json")
	if string(got.Content) != p14Container {
		t.Errorf("the container in the output differs from the source bytes:\n got  %s\n want %s", got.Content, p14Container)
	}
	if out.Report.Results != 1 {
		t.Errorf("results = %d, want 1 (a container is no result)", out.Report.Results)
	}
	if out.Report.Attachments != 0 {
		t.Errorf("attachments = %d, want 0 (a container never passes the attachment gate)", out.Report.Attachments)
	}
	if out.Report.Ignored != 1 {
		t.Errorf("ignored = %d, want 1 (history/ alone; the container is carried)", out.Report.Ignored)
	}

	// 2. The resumed walk: the journal marks the container's source path,
	// so a second walk skips it (never re-fetched, never re-emitted).
	jdir := filepath.Join(t.TempDir(), "spool")
	j, err := OpenJournal(jdir, srv.URL+"/", "ci#p14")
	if err != nil {
		t.Fatal(err)
	}
	before := atomic.LoadInt32(&containerFetches)
	rec := &batchRecorder{}
	if _, err := NewRegistry().StreamURL(context.Background(), srv.URL+"/", IDAllureResults, Options{}, StreamConfig{BatchFiles: 10}, j, rec.sink); err != nil {
		t.Fatalf("first stream: %v", err)
	}
	if n := atomic.LoadInt32(&containerFetches) - before; n != 1 {
		t.Fatalf("the first stream fetched the container %d times, want 1", n)
	}
	if len(rec.files()) != 2 {
		t.Fatalf("the first stream landed %d files, want the result and the container", len(rec.files()))
	}
	if c := fileByName(t, &Output{Files: rec.files()}, "b2c3d4e5-0000-4000-8000-000000000002-container.json"); string(c.Content) != p14Container {
		t.Errorf("the streamed container differs from the source bytes")
	}
	afterFirst := atomic.LoadInt32(&containerFetches)
	j2, err := OpenJournal(jdir, srv.URL+"/", "ci#p14")
	if err != nil {
		t.Fatal(err)
	}
	rec2 := &batchRecorder{}
	out2, err := NewRegistry().StreamURL(context.Background(), srv.URL+"/", IDAllureResults, Options{}, StreamConfig{BatchFiles: 10}, j2, rec2.sink)
	if err != nil {
		t.Fatalf("resume stream: %v", err)
	}
	if len(rec2.files()) != 0 {
		t.Errorf("the resumed walk re-emitted %d files (%v), want none", len(rec2.files()), fileNames(&Output{Files: rec2.files()}))
	}
	if n := atomic.LoadInt32(&containerFetches) - afterFirst; n != 0 {
		t.Errorf("the resumed walk re-fetched the container %d times, want none (the journal skips its source path)", n)
	}
	if out2.Report.Resumed != 2 {
		t.Errorf("resumed = %d, want 2 (the result and the container)", out2.Report.Resumed)
	}
}

func mustOpenLocation(t *testing.T, url string) *Location {
	t.Helper()
	loc, err := OpenLocation(context.Background(), url, Options{})
	if err != nil {
		t.Fatalf("open %s: %v", url, err)
	}
	t.Cleanup(func() { _ = loc.Close() })
	return loc
}
