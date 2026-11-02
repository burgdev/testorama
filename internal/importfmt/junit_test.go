package importfmt

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// junitFixtureNames are the genuine-XML files of testdata/junit (see its
// PROVENANCE.md): 5 surefire testcases (1 failure, 1 error, 1 disabled,
// 2 passes) + 5 pytest testcases (1 failure, 1 error, 1 skip, 2 passes)
// + the empty outer surefire suite.
var junitFixtureXMLs = []string{
	"TEST-demo.ShopTest.xml",
	"TEST-demo.ShopTest$CartTests.xml",
	"junit-pytest-xunit2.xml",
}

// TestJUnitImportListing: a directory listing of genuine JUnit XML
// (Go fileserver flavor) classifies as junit; XML passes through
// BYTE-IDENTICAL; the PROVENANCE.md sibling is ignored, not imported.
func TestJUnitImportListing(t *testing.T) {
	srv := fileServer(t, "testdata/junit")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDJUnit {
		t.Fatalf("format = %s, want %s", out.Report.Format, IDJUnit)
	}
	if out.Report.Results != 3 || len(out.Files) != 3 {
		t.Fatalf("results = %d files = %d, want 3/3: %v", out.Report.Results, len(out.Files), fileNames(out))
	}
	for _, name := range junitFixtureXMLs {
		f := fileByName(t, out, name)
		orig, rerr := os.ReadFile(filepath.Join("testdata/junit", name))
		if rerr != nil {
			t.Fatal(rerr)
		}
		if string(f.Content) != string(orig) {
			t.Fatalf("%s must pass through byte-identical (the ingest parser owns the parsing)", name)
		}
	}
	if out.Report.Ignored != 1 { // PROVENANCE.md
		t.Fatalf("ignored = %d, want 1 (PROVENANCE.md)", out.Report.Ignored)
	}
}

// TestJUnitImportApacheListing: the apache autoindex flavor.
func TestJUnitImportApacheListing(t *testing.T) {
	srv := apacheServer(t, "testdata/junit")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDJUnit || out.Report.Results != 3 {
		t.Fatalf("format=%s results=%d", out.Report.Format, out.Report.Results)
	}
}

// TestJUnitImportArchiveZip: the CI-artifact shape (surefire-reports/
// wrapper stripped by the archive transport).
func TestJUnitImportArchiveZip(t *testing.T) {
	body := makeZip(t, "testdata/junit", "surefire-reports")
	srv := serveBytes(t, "application/zip", body)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL, "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDJUnit || out.Report.Results != 3 {
		t.Fatalf("format=%s results=%d", out.Report.Format, out.Report.Results)
	}
	fileByName(t, out, "junit-pytest-xunit2.xml")
}

// TestJUnitImportNestedDirsKeepPaths: nested module trees keep their
// location-relative names (multi-module publishes must not collide on
// base names; matches what a zip upload of the same tree carries).
func TestJUnitImportNestedDirsKeepPaths(t *testing.T) {
	dir := t.TempDir()
	for _, mod := range []string{"module-a", "module-b"} {
		if err := os.MkdirAll(filepath.Join(dir, mod), 0o755); err != nil {
			t.Fatal(err)
		}
		src, err := os.ReadFile("testdata/junit/junit-pytest-xunit2.xml")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, mod, "junit.xml"), src, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	srv := fileServer(t, dir)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Results != 2 {
		t.Fatalf("results = %d, want 2", out.Report.Results)
	}
	fileByName(t, out, "module-a/junit.xml")
	fileByName(t, out, "module-b/junit.xml")
}

// TestJUnitImportSingleFile: a lone XML document URL (the single-file
// transport) classifies and imports as junit — named after the URL's own
// file segment.
func TestJUnitImportSingleFile(t *testing.T) {
	data, err := os.ReadFile("testdata/junit/junit-pytest-xunit2.xml")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/reports/junit-pytest-xunit2.xml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = w.Write(data)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	loc, err := OpenLocation(context.Background(), srv.URL+"/reports/junit-pytest-xunit2.xml", Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	if loc.KindName() != KindSingleFile {
		t.Fatalf("kind = %s, want %s", loc.KindName(), KindSingleFile)
	}
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/reports/junit-pytest-xunit2.xml", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDJUnit || out.Report.Results != 1 {
		t.Fatalf("format=%s results=%d", out.Report.Format, out.Report.Results)
	}
	if got := fileByName(t, out, "junit-pytest-xunit2.xml"); string(got.Content) != string(data) {
		t.Fatal("single-file import must be byte-identical")
	}
}

// TestJUnitSingleFileHostileName: a URL whose file segment cannot be a
// safe batch name (backslash smuggled via percent-encoding) fails
// honestly at open, never reaching a fetch.
func TestJUnitSingleFileHostileName(t *testing.T) {
	u, err := url.Parse("http://h/artifacts/re%5cport.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (&Location{URL: u}).openSingleFile(u); err == nil {
		t.Fatal("hostile single-file name must be rejected")
	}
}

// TestJUnitNonJUnitXMIgnored: sibling .xml with a different root
// (coverage.xml) never enters the batch — ignored, not quarantined
// downstream; a tree of ONLY non-junit xml does not classify.
func TestJUnitNonJUnitXMIgnored(t *testing.T) {
	dir := t.TempDir()
	junitSrc, err := os.ReadFile("testdata/junit/junit-pytest-xunit2.xml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "TEST-demo.ShopTest.xml"), junitSrc, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "coverage.xml"),
		[]byte(`<?xml version="1.0"?><coverage line-rate="0.42"/>`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.txt"), []byte("not xml"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := fileServer(t, dir)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDJUnit || out.Report.Results != 1 {
		t.Fatalf("format=%s results=%d, want junit/1", out.Report.Format, out.Report.Results)
	}
	if out.Report.Ignored != 2 {
		t.Fatalf("ignored = %d, want 2 (coverage.xml + README.txt)", out.Report.Ignored)
	}

	// The coverage-only tree classifies as nothing (honest ClassifyError).
	if err := os.Remove(filepath.Join(dir, "TEST-demo.ShopTest.xml")); err != nil {
		t.Fatal(err)
	}
	srv2 := fileServer(t, dir)
	_, err = r.ImportURL(context.Background(), srv2.URL+"/", "", Options{})
	var ce *ClassifyError
	if !errors.As(err, &ce) {
		t.Fatalf("coverage-only tree must not classify, got %v", err)
	}
}

// TestJUnitMatchingCountersVsFileUpload pins the spec scenario: results
// from a URL import enter the same batch lane as file-based JUnit
// uploads, with MATCHING counters.
func TestJUnitMatchingCountersVsFileUpload(t *testing.T) {
	srv := fileServer(t, "testdata/junit")
	svc := newIngestService(t)
	reg := NewRegistry()
	ctx := context.Background()

	out, err := reg.ImportURL(ctx, srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	fromURL, aerr := svc.IngestBatch(ctx, ingest.BatchRequest{
		Project: "e2e", ExternalRef: "junit#url", Files: out.Files})
	if aerr != nil {
		t.Fatalf("IngestBatch url: %d %s", aerr.Status, aerr.Message)
	}
	var direct []ingest.FileInput
	for _, name := range junitFixtureXMLs {
		data, rerr := os.ReadFile(filepath.Join("testdata/junit", name))
		if rerr != nil {
			t.Fatal(rerr)
		}
		direct = append(direct, ingest.FileInput{Name: name, Content: data})
	}
	fromFiles, aerr := svc.IngestBatch(ctx, ingest.BatchRequest{
		Project: "e2e", ExternalRef: "junit#direct", Files: direct})
	if aerr != nil {
		t.Fatalf("IngestBatch direct: %d %s", aerr.Status, aerr.Message)
	}
	if fromURL.Counts != fromFiles.Counts {
		t.Fatalf("counters drifted: url=%+v direct=%+v", fromURL.Counts, fromFiles.Counts)
	}
	// 10 genuine testcases across the three files (surefire: failure/
	// error/disabled/pass/pass; pytest: two failures incl. the raised
	// exception — pytest reports uncaught exceptions as <failure> — /
	// skip/pass/pass).
	want := ingest.BatchResult{}.Counts
	want.Passed, want.Failed, want.Broken, want.Skipped, want.Total, want.Flaky = 4, 3, 1, 2, 10, 0
	// Verdict pin (add-run-verdict-known-fails): the implicit-batch
	// finish snapshots fail knowledge — 4 fails (3 failed + 1 broken),
	// none defect-linked, so newFails = fails and knownFails = 0. Pinned
	// here so a drifted derivation breaks the import suite too, not
	// only the verdict ITs (model.Counts grew the field; the struct
	// equality alone would silently pass on zeros).
	want.NewFails = 4
	if fromURL.Counts != want {
		t.Fatalf("counters = %+v, want %+v", fromURL.Counts, want)
	}
	if fromURL.Verdict != "failed" {
		t.Fatalf("verdict = %s, want failed", fromURL.Verdict)
	}
}

// TestJUnitIdempotentDoubleImportModelLayer: same URL twice → every
// second-batch file a noop, counters stay put (openspec D6).
func TestJUnitIdempotentDoubleImportModelLayer(t *testing.T) {
	srv := fileServer(t, "testdata/junit")
	svc := newIngestService(t)
	reg := NewRegistry()
	ctx := context.Background()
	importOnce := func() *ingest.BatchResult {
		out, err := reg.ImportURL(ctx, srv.URL+"/", "", Options{})
		if err != nil {
			t.Fatalf("import: %v", err)
		}
		res, aerr := svc.IngestBatch(ctx, ingest.BatchRequest{
			Project: "e2e", ExternalRef: "junit#1", Files: out.Files})
		if aerr != nil {
			t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
		}
		return res
	}
	first, second := importOnce(), importOnce()
	if first.TestRunID != second.TestRunID || second.Created {
		t.Fatalf("testRun drifted or recreated: %s/%v", second.TestRunID, second.Created)
	}
	noops := 0
	for _, f := range second.Files {
		if f.Status != ingest.OutcomeNoop {
			t.Fatalf("second import file %q: status %q, want noop", f.Filename, f.Status)
		}
		noops++
	}
	if noops != len(second.Files) || first.Counts != second.Counts {
		t.Fatalf("double import not idempotent: %+v vs %+v", first.Counts, second.Counts)
	}
}

// TestJUnitGateInterplay: the fetch caps bite with typed errors (never
// truncation); the attachment gate does NOT touch XML report files (they
// are result files, not attachments).
func TestJUnitGateInterplay(t *testing.T) {
	srv := fileServer(t, "testdata/junit")
	r := NewRegistry()
	if _, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{MaxFileBytes: 16}); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("want ErrFileTooLarge, got %v", err)
	}
	if _, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{MaxFiles: 2}); !errors.Is(err, ErrTooManyFiles) {
		t.Fatalf("want ErrTooManyFiles, got %v", err)
	}
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{MaxAttachmentBytes: 4})
	if err != nil {
		t.Fatalf("attachment gate must not gate XML result files: %v", err)
	}
	if out.Report.Results != 3 || len(out.Report.SkippedAttachments) != 0 {
		t.Fatalf("gate misfired: %+v", out.Report)
	}
}

// TestJunitSniffPrefixBounded: the root probe works on a prefix (files
// larger than SniffBytes classify without a full read).
func TestJunitSniffPrefixBounded(t *testing.T) {
	big := append([]byte(`<?xml version="1.0"?><testsuites><testsuite name="s"/>`),
		strings.Repeat("<!-- padding -->", 12<<10)...)
	srv := serveBytes(t, "application/xml", big)
	loc, err := OpenLocation(context.Background(), srv.URL+"/report.xml", Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	ok, err := JUnitFormat{}.Sniff(context.Background(), loc)
	if err != nil || !ok {
		t.Fatalf("sniff = %v err = %v (root element sits in the prefix)", ok, err)
	}
}

// TestJUnitImportSingleFileBOM: a UTF-8-BOM'd lone JUnit document (editors
// and some CI toolchains emit one) must classify as single-file and import.
// The BOM previously hid the markup from looksLikeHTML, so classification
// fell through to a ClassifyError BEFORE --format forcing could rescue
// (classification precedes format); the batch parser itself is BOM-tolerant,
// so results land in the model layer too.
func TestJUnitImportSingleFileBOM(t *testing.T) {
	src, err := os.ReadFile("testdata/junit/junit-pytest-xunit2.xml")
	if err != nil {
		t.Fatal(err)
	}
	data := append(utf8BOM, src...)
	mux := http.NewServeMux()
	mux.HandleFunc("/reports/bom.xml", func(w http.ResponseWriter, _ *http.Request) {
		// text/plain: the markup sniff alone must carry classification.
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write(data)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	loc, err := OpenLocation(context.Background(), srv.URL+"/reports/bom.xml", Options{})
	if err != nil {
		t.Fatalf("BOM'd single-file XML must classify, got %v", err)
	}
	defer loc.Close()
	if loc.KindName() != KindSingleFile {
		t.Fatalf("kind = %s, want %s", loc.KindName(), KindSingleFile)
	}

	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/reports/bom.xml", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDJUnit || out.Report.Results != 1 {
		t.Fatalf("format=%s results=%d, want junit/1", out.Report.Format, out.Report.Results)
	}
	// Byte-identical passthrough, BOM included — the batch parser owns
	// normalization from there.
	if got := fileByName(t, out, "bom.xml"); !bytes.Equal(got.Content, data) {
		t.Fatal("single-file import must be byte-identical (BOM included)")
	}

	// Model layer: the same parse, dedupe and testRun-resolution path
	// (JUnit carries no CI metadata — the ref names the testRun).
	svc := newIngestService(t)
	res, aerr := svc.IngestBatch(context.Background(), ingest.BatchRequest{
		Project: "bom", ExternalRef: "bom#1", Files: out.Files})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}
	if res.Counts.Total != 5 || res.Verdict != "failed" {
		t.Fatalf("BOM'd results must land: %+v", res.Counts)
	}
}
