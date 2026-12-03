package importfmt

// stream_test.go — batched iteration (add-streaming-import): streamed
// batches equal the whole-batch import, batches respect the file/byte
// bounds, the final batch is the only Last one, an interrupted import
// resumes from the journal without re-fetching landed files, a
// completed re-run no-ops, and the spooler bounds disk at one batch.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// genResultsDir writes n minimal allure2 result files into dir.
func genResultsDir(t *testing.T, dir string, n int) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < n; i++ {
		body := map[string]any{
			"uuid":   fmt.Sprintf("uid-%04d", i),
			"name":   fmt.Sprintf("case %d", i),
			"status": "passed",
			"start":  int64(1700000000000 + i),
			"stop":   int64(1700000001000 + i),
			"labels": []map[string]string{{"name": "suite", "value": "gen"}},
		}
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("uid-%04d-result.json", i)), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// batchRecorder collects flushed batches.
type batchRecorder struct {
	batches []*StreamBatch
	failAt  int // 1-based batch index that fails (0 = never)
}

func (r *batchRecorder) sink(_ context.Context, b *StreamBatch) error {
	if r.failAt > 0 && b.Index == r.failAt {
		return fmt.Errorf("injected failure at batch %d", b.Index)
	}
	cp := *b
	cp.Files = append([]ingest.FileInput(nil), b.Files...)
	cp.Keys = append([]string(nil), b.Keys...)
	r.batches = append(r.batches, &cp)
	return nil
}

func (r *batchRecorder) files() []ingest.FileInput {
	var out []ingest.FileInput
	for _, b := range r.batches {
		out = append(out, b.Files...)
	}
	return out
}

// assertSameFiles pins name+content equality of two file sets.
func assertSameFiles(t *testing.T, want, got []ingest.FileInput) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("file count = %d, want %d", len(got), len(want))
	}
	byName := map[string]string{}
	for _, f := range got {
		byName[f.Name] = string(f.Content)
	}
	for _, f := range want {
		g, ok := byName[f.Name]
		if !ok {
			t.Fatalf("streamed batch is missing %s", f.Name)
		}
		if g != string(f.Content) {
			t.Fatalf("content mismatch for %s", f.Name)
		}
	}
}

// TestStreamBatchesMatchWholeImport pins the equivalence: every core
// format streamed in tiny batches produces exactly the files its
// whole-batch Import produces.
func TestStreamBatchesMatchWholeImport(t *testing.T) {
	cases := []struct {
		name string
		dir  string // under testdata
	}{
		{"allure-results", "results"},
		{"allure2-report", "report"},
		{"allure3-report", "allure3-report"},
		// junit moved out of core (add-plugin-platform): its streaming
		// equivalence is covered by plugins/junit + pluginadapt_test's
		// real-plugin round-trips.
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := fileServer(t, filepath.Join("testdata", tc.dir))
			whole, err := NewRegistry().ImportURL(context.Background(), srv.URL+"/", "", Options{})
			if err != nil {
				t.Fatalf("whole import: %v", err)
			}
			rec := &batchRecorder{}
			streamed, err := NewRegistry().StreamURL(context.Background(), srv.URL+"/", "",
				Options{}, StreamConfig{BatchFiles: 2, BatchBytes: 4096}, nil, rec.sink)
			if err != nil {
				t.Fatalf("stream import: %v", err)
			}
			assertSameFiles(t, whole.Files, rec.files())
			if len(rec.batches) < 2 {
				t.Fatalf("expected multiple batches, got %d", len(rec.batches))
			}
			// Only the final batch is Last, and it carries files.
			for i, b := range rec.batches {
				if b.Last != (i == len(rec.batches)-1) {
					t.Fatalf("batch %d Last=%v (want only the final one)", b.Index, b.Last)
				}
				if len(b.Files) == 0 {
					t.Fatalf("batch %d is empty", b.Index)
				}
				if b.Index != i+1 {
					t.Fatalf("batch indexes not sequential: %v", b.Index)
				}
			}
			if streamed.Report.Results != whole.Report.Results {
				t.Fatalf("results = %d, want %d", streamed.Report.Results, whole.Report.Results)
			}
			if streamed.Report.Files != whole.Report.Files {
				t.Fatalf("report files = %d, want %d", streamed.Report.Files, whole.Report.Files)
			}
			if whole.Run != nil && (streamed.Run == nil || streamed.Run.ReportName != whole.Run.ReportName) {
				t.Fatalf("run summary lost in streaming: %v vs %v", streamed.Run, whole.Run)
			}
		})
	}
}

// TestStreamBatchBounds pins the N-files / M-bytes bounds.
func TestStreamBatchBounds(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 20)
	srv := fileServer(t, dir)

	t.Run("file bound", func(t *testing.T) {
		rec := &batchRecorder{}
		if _, err := NewRegistry().StreamURL(context.Background(), srv.URL+"/", "allure-results",
			Options{}, StreamConfig{BatchFiles: 3}, nil, rec.sink); err != nil {
			t.Fatal(err)
		}
		for _, b := range rec.batches {
			if len(b.Files) > 3 {
				t.Fatalf("batch %d carries %d files (cap 3)", b.Index, len(b.Files))
			}
		}
		if len(rec.batches) < 6 {
			t.Fatalf("expected ≥6 batches, got %d", len(rec.batches))
		}
	})

	t.Run("byte bound", func(t *testing.T) {
		rec := &batchRecorder{}
		if _, err := NewRegistry().StreamURL(context.Background(), srv.URL+"/", "allure-results",
			Options{}, StreamConfig{BatchBytes: 800}, nil, rec.sink); err != nil {
			t.Fatal(err)
		}
		for _, b := range rec.batches {
			var n int64
			for _, f := range b.Files {
				n += int64(len(f.Content))
			}
			// A single file larger than the bound rides alone.
			if n > 800 && len(b.Files) > 1 {
				t.Fatalf("batch %d carries %d bytes over the 800 cap in %d files", b.Index, n, len(b.Files))
			}
		}
	})
}

// TestStreamBoundaryAlignedLastBatch pins the hold-back discipline: a
// batch-count-aligned import still ends with exactly one Last batch.
func TestStreamBoundaryAlignedLastBatch(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 6)
	srv := fileServer(t, dir)
	rec := &batchRecorder{}
	if _, err := NewRegistry().StreamURL(context.Background(), srv.URL+"/", "allure-results",
		Options{}, StreamConfig{BatchFiles: 3}, nil, rec.sink); err != nil {
		t.Fatal(err)
	}
	if len(rec.batches) != 2 {
		t.Fatalf("expected 2 boundary-aligned batches, got %d", len(rec.batches))
	}
	if !rec.batches[1].Last || rec.batches[0].Last {
		t.Fatalf("Last flags wrong: [%v %v]", rec.batches[0].Last, rec.batches[1].Last)
	}
}

// TestStreamProgressPerFile pins that Options.Progress fires per file
// through the budget funnel.
func TestStreamProgressPerFile(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 7)
	srv := fileServer(t, dir)
	var calls int32
	opts := Options{Progress: func(files int, bytes int64, current string) {
		atomic.AddInt32(&calls, 1)
	}}
	rec := &batchRecorder{}
	if _, err := NewRegistry().StreamURL(context.Background(), srv.URL+"/", "allure-results",
		opts, StreamConfig{BatchFiles: 2}, nil, rec.sink); err != nil {
		t.Fatal(err)
	}
	if int(calls) != 7 {
		t.Fatalf("progress fired %d times, want 7", calls)
	}
}

// TestStreamResumeAfterFailure pins the journal contract: a failed
// batch is not marked, a re-run fetches only the remainder, and the
// combined runs cover the source exactly once.
func TestStreamResumeAfterFailure(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 9)
	var dataFetches int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "-result.json") && r.Method == http.MethodGet {
			atomic.AddInt32(&dataFetches, 1)
		}
		http.ServeFile(w, r, filepath.Join(dir, filepath.Clean("/"+r.URL.Path))) //nolint:gosec // G703: the test's own fixture server: dir joined with filepath.Clean("/"+r.URL.Path), rooted at the slash so every .. collapses before the join (dir a t.TempDir child) (fix-lint-gosec, R-LG-4)
	}))
	t.Cleanup(srv.Close)
	url := srv.URL + "/"
	jdir := filepath.Join(t.TempDir(), "spool")

	j, err := OpenJournal(jdir, url, "ci#1")
	if err != nil {
		t.Fatal(err)
	}
	cfg := StreamConfig{BatchFiles: 3}
	rec := &batchRecorder{failAt: 2} // first batch lands, second fails
	if _, err := NewRegistry().StreamURL(context.Background(), url, "allure-results",
		Options{}, cfg, j, rec.sink); err == nil {
		t.Fatal("expected the injected batch failure to fail the import")
	}
	if len(rec.batches) != 1 {
		t.Fatalf("first run landed %d batches, want 1", len(rec.batches))
	}
	landed := rec.files()
	firstFetches := atomic.LoadInt32(&dataFetches)
	if firstFetches == 0 {
		t.Fatal("no result files fetched on the first run")
	}
	if j.UploadedCount() != 3 {
		t.Fatalf("journal marks %d keys, want the 3 landed files", j.UploadedCount())
	}

	// Re-run with the same journal: only the remainder is fetched.
	rec2 := &batchRecorder{}
	j2, err := OpenJournal(jdir, url, "ci#1")
	if err != nil {
		t.Fatal(err)
	}
	out, err := NewRegistry().StreamURL(context.Background(), url, "allure-results",
		Options{}, cfg, j2, rec2.sink)
	if err != nil {
		t.Fatalf("resume run: %v", err)
	}
	rem := rec2.files()
	all := append(append([]ingest.FileInput(nil), landed...), rem...)
	if len(all) != 9 {
		t.Fatalf("resumed import produced %d files total, want 9", len(all))
	}
	seen := map[string]bool{}
	for _, f := range all {
		if seen[f.Name] {
			t.Fatalf("file %s landed twice across runs", f.Name)
		}
		seen[f.Name] = true
	}
	if secondFetches := atomic.LoadInt32(&dataFetches) - firstFetches; secondFetches != 6 {
		t.Fatalf("resume re-fetched %d result files, want 6 (the remainder only)", secondFetches)
	}
	if out.Report.Resumed != 3 {
		t.Fatalf("report resumed = %d, want 3", out.Report.Resumed)
	}

	// A fully-completed re-run no-ops: zero batches, zero fetches.
	rec3 := &batchRecorder{}
	j3, err := OpenJournal(jdir, url, "ci#1")
	if err != nil {
		t.Fatal(err)
	}
	out3, err := NewRegistry().StreamURL(context.Background(), url, "allure-results",
		Options{}, cfg, j3, rec3.sink)
	if err != nil {
		t.Fatalf("no-op re-run: %v", err)
	}
	if len(rec3.batches) != 0 {
		t.Fatalf("completed re-run flushed %d batches, want 0", len(rec3.batches))
	}
	if n := atomic.LoadInt32(&dataFetches) - firstFetches - 6; n != 0 {
		t.Fatalf("no-op re-run fetched %d result files, want 0", n)
	}
	if out3.Report.Resumed != 9 {
		t.Fatalf("no-op report resumed = %d, want 9", out3.Report.Resumed)
	}
}

// TestStreamResumeRepublishedSourceNewAttachments pins the smoke's
// finding: a source re-published with NEW attachments after a fully
// completed run must resume cleanly — the new files land in batches,
// the journal marks them, and the held-back final batch is NOT dropped
// (the pre-fix walk refused with ErrNoResults after every result file
// was journal-skipped, and the error path skipped em.Close).
func TestStreamResumeRepublishedSourceNewAttachments(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 9)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(dir, filepath.Clean("/"+r.URL.Path))) //nolint:gosec // G703: the test's own fixture server: dir joined with filepath.Clean("/"+r.URL.Path), rooted at the slash so every .. collapses before the join (dir a t.TempDir child) (fix-lint-gosec, R-LG-4)
	}))
	t.Cleanup(srv.Close)
	url := srv.URL + "/"
	jdir := filepath.Join(t.TempDir(), "spool")
	cfg := StreamConfig{BatchFiles: 3}

	// Run 1: everything lands, all 9 results journaled.
	j1, err := OpenJournal(jdir, url, "ci#1")
	if err != nil {
		t.Fatal(err)
	}
	rec1 := &batchRecorder{}
	if _, err := NewRegistry().StreamURL(context.Background(), url, "allure-results",
		Options{}, cfg, j1, rec1.sink); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if j1.UploadedCount() != 9 {
		t.Fatalf("journal marks %d keys, want 9", j1.UploadedCount())
	}

	// The source is re-published: 4 NEW attachment files appear.
	for i := 0; i < 4; i++ {
		att := fmt.Sprintf("uid-%04d-attachment.txt", i)
		if err := os.WriteFile(filepath.Join(dir, att), []byte("new attachment bytes"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Run 2, same journal: the 9 results skip, the 4 attachments land
	// (BatchFiles 2 → boundary batch + held-back final batch), the
	// journal marks everything, and the walk does NOT refuse.
	j2, err := OpenJournal(jdir, url, "ci#1")
	if err != nil {
		t.Fatal(err)
	}
	rec2 := &batchRecorder{}
	out, err := NewRegistry().StreamURL(context.Background(), url, "allure-results",
		Options{}, cfg, j2, rec2.sink)
	if err != nil {
		t.Fatalf("re-published resume run: %v", err)
	}
	if got := len(rec2.files()); got != 4 {
		t.Fatalf("resume landed %d files, want the 4 new attachments", got)
	}
	for _, f := range rec2.files() {
		if !strings.Contains(f.Name, "-attachment.") {
			t.Fatalf("resume re-fetched non-attachment %s", f.Name)
		}
	}
	if n := rec2.batches[len(rec2.batches)-1]; !n.Last {
		t.Fatalf("final batch not marked Last: %+v", n)
	}
	if j2.UploadedCount() != 13 {
		t.Fatalf("journal marks %d keys, want 13 (9 results + 4 attachments — the final batch must land too)", j2.UploadedCount())
	}
	if out.Report.Resumed != 9 || out.Report.Attachments != 4 {
		t.Fatalf("report resumed=%d attachments=%d, want 9/4", out.Report.Resumed, out.Report.Attachments)
	}
}

// TestStreamJunitFullResumeNewReport is the junit twin of the resume
// law, now driving the REAL junit plugin (openspec add-plugin-platform:
// the format moved out of core): a fully journaled JUnit source
// re-published with one new report file must resume — the plugin's
// DETERMINISTIC uuids (sha256 of the source-relative path) make the
// scratch file names stable across runs, so the journal skips the
// landed ones.
func TestStreamJunitFullResumeNewReport(t *testing.T) {
	reg := NewRegistry()
	if err := AttachPluginFormats(context.Background(), reg, startJunitOnlyHost(t), PluginFormatOptions{}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	xml := `<?xml version="1.0"?><testsuites><testsuite name="s" tests="1"><testcase name="t" classname="c"/></testsuite></testsuites>`
	if err := os.WriteFile(filepath.Join(dir, "TEST-a.xml"), []byte(xml), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := fileServer(t, dir)
	url := srv.URL + "/"
	jdir := filepath.Join(t.TempDir(), "spool")

	j1, err := OpenJournal(jdir, url, "ci#1")
	if err != nil {
		t.Fatal(err)
	}
	rec1 := &batchRecorder{}
	if _, err := reg.StreamURL(context.Background(), url, "junit",
		Options{}, StreamConfig{BatchFiles: 2}, j1, rec1.sink); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if j1.UploadedCount() != 1 {
		t.Fatalf("journal marks %d keys, want 1", j1.UploadedCount())
	}

	if err := os.WriteFile(filepath.Join(dir, "TEST-b.xml"), []byte(xml), 0o600); err != nil {
		t.Fatal(err)
	}
	j2, err := OpenJournal(jdir, url, "ci#1")
	if err != nil {
		t.Fatal(err)
	}
	rec2 := &batchRecorder{}
	out, err := reg.StreamURL(context.Background(), url, "junit",
		Options{}, StreamConfig{BatchFiles: 2}, j2, rec2.sink)
	if err != nil {
		t.Fatalf("re-published resume run: %v", err)
	}
	if got := len(rec2.files()); got != 1 {
		t.Fatalf("resume landed %d files, want the 1 new report", got)
	}
	if out.Report.Resumed != 1 || out.Report.Results != 1 {
		t.Fatalf("report resumed=%d results=%d, want 1/1", out.Report.Resumed, out.Report.Results)
	}
}

// TestJournalSourceMismatch pins the binding: a journal written for
// one source refuses a different source.
func TestJournalSourceMismatch(t *testing.T) {
	jdir := t.TempDir()
	j, err := OpenJournal(jdir, "https://a.test/report/", "ref-a")
	if err != nil {
		t.Fatal(err)
	}
	if err := j.MarkUploaded("a.json"); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenJournal(jdir, "https://b.test/report/", "ref-b"); err == nil {
		t.Fatal("expected a source-mismatch refusal")
	}
	// Same source still opens and sees the mark.
	j2, err := OpenJournal(jdir, "https://a.test/report/", "ref-a")
	if err != nil {
		t.Fatal(err)
	}
	if !j2.Skip("a.json") || j2.Skip("b.json") {
		t.Fatal("journal skip state wrong after reload")
	}
}

// TestSpoolerBoundedDisk pins the spool discipline: one batch dir at a
// time, removed after the batch lands (or fails).
func TestSpoolerBoundedDisk(t *testing.T) {
	root := t.TempDir()
	sp := &Spooler{Root: root}
	var sawFiles []string
	var peak int
	err := sp.Land(&StreamBatch{Index: 1, Files: []ingest.FileInput{
		{Name: "a-result.json", Content: []byte(`{}`)},
		{Name: "sub/b.txt", Content: []byte("b")},
	}}, func(dir string, files []string) error {
		peak = countFiles(t, dir)
		sawFiles = files
		// Only this batch's dir exists while landing.
		entries, _ := os.ReadDir(root)
		if len(entries) != 1 {
			t.Fatalf("spool holds %d batch dirs mid-land, want 1", len(entries))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if peak != 2 || len(sawFiles) != 2 {
		t.Fatalf("landed %d files (%v), want 2", peak, sawFiles)
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 {
		t.Fatalf("spool dir not removed after land (%d entries)", len(entries))
	}
	// A failing land also cleans up.
	err = sp.Land(&StreamBatch{Index: 2, Files: []ingest.FileInput{
		{Name: "c.txt", Content: []byte("c")},
	}}, func(string, []string) error { return errors.New("upload failed") })
	if err == nil {
		t.Fatal("expected the land failure to surface")
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 {
		t.Fatalf("failed batch dir left behind (%d entries)", len(entries))
	}
}

func countFiles(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	err := filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			n++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// TestStreamFallsBackForNonStreamingFormats pins the plugin
// compatibility path: a plain Format still streams (sliced batches).
func TestStreamFallsBackForNonStreamingFormats(t *testing.T) {
	reg := NewRegistry()
	dummy := &sliceFormat{}
	if err := reg.Register(dummy); err != nil {
		t.Fatal(err)
	}
	rec := &batchRecorder{}
	u, _ := url.Parse("https://x.test/")
	loc := &Location{URL: u}
	out, err := StreamFormat(context.Background(), dummy, loc, Options{},
		StreamConfig{BatchFiles: 2}, nil, rec.sink)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.batches) != 2 || len(rec.files()) != 3 {
		t.Fatalf("fallback slicing wrong: %d batches, %d files", len(rec.batches), len(rec.files()))
	}
	if out.Report.Files != 3 {
		t.Fatalf("report files = %d, want 3", out.Report.Files)
	}
}

// sliceFormat is a non-streaming format carrying three files.
type sliceFormat struct{}

func (sliceFormat) ID() string                                     { return "slice-test" }
func (sliceFormat) Sniff(context.Context, *Location) (bool, error) { return false, nil }
func (sliceFormat) Import(_ context.Context, _ *Location, _ Options) (*Output, error) {
	out := &Output{Report: &ImportReport{Format: "slice-test", Files: 3, Results: 3}}
	for i := 0; i < 3; i++ {
		out.Files = append(out.Files, ingest.FileInput{
			Name:    fmt.Sprintf("f%d-result.json", i),
			Content: []byte(`{"status":"passed"}`),
		})
	}
	return out, nil
}

// TestStreamCapsEnforcedMidStream pins that the output caps fire
// during the walk (a hostile source never sizes memory past one batch
// plus the cap).
func TestStreamCapsEnforcedMidStream(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 30)
	srv := fileServer(t, dir)
	rec := &batchRecorder{}
	_, err := NewRegistry().StreamURL(context.Background(), srv.URL+"/", "allure-results",
		Options{MaxFiles: 5}, StreamConfig{BatchFiles: 2}, nil, rec.sink)
	if !errors.Is(err, ErrTooManyFiles) {
		t.Fatalf("err = %v, want ErrTooManyFiles", err)
	}
	// At least the first batch landed before the cap tripped — the
	// refusal is mid-stream by design, and everything before it is on
	// the server (the held-back second batch never landed: its keys
	// are unmarked, so a re-run re-uploads it).
	if len(rec.batches) < 1 {
		t.Fatalf("expected landed batches before the cap refusal, got %d", len(rec.batches))
	}
}

// TestStreamZeroBatchResumeReportFormats pins finding 5's engine side:
// a FULL resume of the report formats (a2-report walks its cases but
// skips every emission; a3-report returns ErrNoResults which
// StreamFormat converts) completes with ZERO flushed batches and a
// success carry — the caller-side finish contract (the CLI resolves
// the ref and finishes explicitly; see stream.go's Close doc).
func TestStreamZeroBatchResumeReportFormats(t *testing.T) {
	srv := fileServer(t, filepath.Join("testdata", "report"))
	url := srv.URL + "/"
	jdir := filepath.Join(t.TempDir(), "spool")
	cfg := StreamConfig{BatchFiles: 2}

	// Run 1: everything lands (multiple batches, marks written).
	j1, err := OpenJournal(jdir, url, "ci#1")
	if err != nil {
		t.Fatal(err)
	}
	rec1 := &batchRecorder{}
	out1, err := NewRegistry().StreamURL(context.Background(), url, "allure2-report",
		Options{}, cfg, j1, rec1.sink)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	if len(rec1.batches) == 0 || out1.Report.Results == 0 {
		t.Fatalf("first run landed nothing: %d batches, %+v", len(rec1.batches), out1.Report)
	}

	// Run 2, same ref: FULL resume — zero batches, success, Resumed>0.
	j2, err := OpenJournal(jdir, url, "ci#1")
	if err != nil {
		t.Fatal(err)
	}
	rec2 := &batchRecorder{}
	out2, err := NewRegistry().StreamURL(context.Background(), url, "allure2-report",
		Options{}, cfg, j2, rec2.sink)
	if err != nil {
		t.Fatalf("full-resume run: %v", err)
	}
	if len(rec2.batches) != 0 {
		t.Fatalf("full resume flushed %d batches, want 0 (the zero-batch finish contract)", len(rec2.batches))
	}
	if out2.Report.Resumed == 0 {
		t.Fatalf("full resume reports resumed=0: %+v", out2.Report)
	}

	// Run 3, DIFFERENT ref: the journal resets — the same URL re-imports
	// in full under the new ref (marks are a claim about one run).
	j3, err := OpenJournal(jdir, url, "ci#2")
	if err != nil {
		t.Fatal(err)
	}
	if j3.UploadedCount() != 0 {
		t.Fatalf("journal kept %d marks across a ref change, want a reset", j3.UploadedCount())
	}
	rec3 := &batchRecorder{}
	out3, err := NewRegistry().StreamURL(context.Background(), url, "allure2-report",
		Options{}, cfg, j3, rec3.sink)
	if err != nil {
		t.Fatalf("ref-change run: %v", err)
	}
	if len(rec3.batches) != len(rec1.batches) || out3.Report.Results != out1.Report.Results {
		t.Fatalf("ref-change run landed %d batches / %d results, want %d / %d",
			len(rec3.batches), out3.Report.Results, len(rec1.batches), out1.Report.Results)
	}
}

// TestJournalRefMismatchReset pins the ref binding: a journal recorded
// under one ref resets its marks when opened under another (the file is
// rewritten immediately — the reset survives an early crash).
func TestJournalRefMismatchReset(t *testing.T) {
	jdir := t.TempDir()
	j, err := OpenJournal(jdir, "https://a.test/report/", "ref-a")
	if err != nil {
		t.Fatal(err)
	}
	if err := j.MarkUploaded("a.json", "b.json"); err != nil {
		t.Fatal(err)
	}
	j2, err := OpenJournal(jdir, "https://a.test/report/", "ref-b")
	if err != nil {
		t.Fatal(err)
	}
	if j2.UploadedCount() != 0 || j2.Skip("a.json") {
		t.Fatal("marks survived a ref change")
	}
	// The reset persisted: a third open under the new ref sees no marks.
	j3, err := OpenJournal(jdir, "https://a.test/report/", "ref-b")
	if err != nil {
		t.Fatal(err)
	}
	if j3.UploadedCount() != 0 {
		t.Fatalf("reset not persisted: %d marks on reopen", j3.UploadedCount())
	}
	// A journal with NO recorded ref (legacy hand-written) opens for any
	// ref keeping its marks.
	raw := `{"source":"https://a.test/report/","uploaded":{"x.json":true}}`
	if werr := os.WriteFile(filepath.Join(jdir, "journal.json"), []byte(raw), 0o600); werr != nil {
		t.Fatal(werr)
	}
	j4, err := OpenJournal(jdir, "https://a.test/report/", "ref-c")
	if err != nil {
		t.Fatal(err)
	}
	if !j4.Skip("x.json") {
		t.Fatal("legacy journal without a ref lost its marks")
	}
}

// TestJournalReadCapStatFirst pins finding 8: an oversized journal file
// is refused by its SIZE (stat) — the bytes are never read, so a hostile
// spool dir cannot size memory through the journal path. The file is
// sparse: its size exceeds the cap without 64 MiB of content.
func TestJournalReadCapStatFirst(t *testing.T) {
	jdir := t.TempDir()
	p := filepath.Join(jdir, "journal.json")
	f, err := os.Create(p) //nolint:gosec // G304: the test's own journal file (jdir, a t.TempDir child) joined with the constant journal.json (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	if _, serr := f.WriteString(`{"source":"https://a.test/","uploaded":{`); serr != nil {
		t.Fatal(serr)
	}
	if terr := f.Truncate(journalReadCap + 1); terr != nil {
		t.Fatal(terr)
	}
	_ = f.Close()
	if _, err := OpenJournal(jdir, "https://a.test/", "r"); err == nil ||
		!strings.Contains(err.Error(), "read cap") {
		t.Fatalf("err = %v, want the read-cap refusal", err)
	}
}
