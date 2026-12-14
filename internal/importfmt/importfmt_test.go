package importfmt

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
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

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// --- helpers ----------------------------------------------------------------

func fileServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	return srv
}

// staticServer emulates a GH-Pages-style static host: files are served,
// directories are NOT listed (404 unless an index.html exists).
func staticServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		st, err := os.Stat(p) //nolint:gosec // G703: the test's own static fixture server: dir joined with filepath.Clean("/"+r.URL.Path), rooted at the slash so every .. collapses before the join (fix-lint-gosec, R-LG-4)
		switch {
		case err == nil && !st.IsDir():
			http.ServeFile(w, r, p) //nolint:gosec // G703: the test's own static fixture server: the same joined p, served to the test's own client (fix-lint-gosec, R-LG-4)
		case err == nil && st.IsDir():
			if idx := filepath.Join(p, "index.html"); fileExists(idx) {
				http.ServeFile(w, r, idx) //nolint:gosec // G703: idx, the same joined p joined with the constant index.html, served to the test's own client (fix-lint-gosec, R-LG-4)
				return
			}
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	_ = mux
	t.Cleanup(srv.Close)
	return srv
}

func fileExists(p string) bool {
	_, err := os.Stat(p) //nolint:gosec // G703: p, the fixture server's own joined path (staticServer's p or its index.html child), under the test's own tree (fix-lint-gosec, R-LG-4)
	return err == nil
}

// apacheServer emits apache-mod_autoindex-style HTML (name column links,
// sort links, parent link) and serves the files.
func apacheServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		st, err := os.Stat(p) //nolint:gosec // G703: the test's own apache-style fixture server: dir joined with filepath.Clean("/"+r.URL.Path), rooted at the slash so every .. collapses before the join (fix-lint-gosec, R-LG-4)
		if err == nil && !st.IsDir() {
			http.ServeFile(w, r, p) //nolint:gosec // G703: the test's own apache-style fixture server: the same joined p, served to the test's own client (fix-lint-gosec, R-LG-4)
			return
		}
		if err != nil || !st.IsDir() {
			http.NotFound(w, r)
			return
		}
		entries, _ := os.ReadDir(p)
		var b strings.Builder
		b.WriteString("<!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 3.2 Final//EN\">\n<html><head><title>Index of ")
		b.WriteString(r.URL.Path)
		b.WriteString("</title></head><body><h1>Index of ")
		b.WriteString(r.URL.Path)
		b.WriteString("</h1><table><tr><th><a href=\"?C=N;O=D\">Name</a></th></tr>")
		b.WriteString("<tr><td><a href=\"../\">Parent Directory</a></td></tr>")
		for _, e := range entries {
			href := e.Name()
			if e.IsDir() {
				href += "/"
			}
			fmt.Fprintf(&b, "<tr><td><a href=\"%s\">%s</a></td></tr>", href, e.Name())
		}
		b.WriteString("</table></body></html>")
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, b.String())
	}))
	t.Cleanup(srv.Close)
	return srv
}

// makeZip builds a zip archive in memory from dir; withWrapper nests every
// file under one top-level directory (the "allure-results/…" CI shape).
func makeZip(t *testing.T, dir, wrapper string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		name := filepath.ToSlash(rel)
		if wrapper != "" {
			name = wrapper + "/" + name
		}
		w, werr := zw.Create(name)
		if werr != nil {
			return werr
		}
		f, ferr := os.Open(p) //nolint:gosec // G122: the walk is the test's own tree, which no network client writes (dir); G304: p is the walk's own path under that root (fix-lint-gosec, R-LG-5, R-LG-4)
		if ferr != nil {
			return ferr
		}
		defer f.Close()
		_, cerr := io.Copy(w, f)
		return cerr
	})
	if err != nil {
		t.Fatalf("zip fixture: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

// makeTgz builds a tar.gz in memory from dir (with optional wrapper).
func makeTgz(t *testing.T, dir, wrapper string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		name := filepath.ToSlash(rel)
		if wrapper != "" {
			name = wrapper + "/" + name
		}
		hdr, herr := tar.FileInfoHeader(info, "")
		if herr != nil {
			return herr
		}
		hdr.Name = name
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		f, ferr := os.Open(p) //nolint:gosec // G122: the walk is the test's own tree, which no network client writes (dir); G304: p is the walk's own path under that root (fix-lint-gosec, R-LG-5, R-LG-4)
		if ferr != nil {
			return ferr
		}
		defer f.Close()
		_, cerr := io.Copy(tw, f)
		return cerr
	})
	if err != nil {
		t.Fatalf("tgz fixture: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar close: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

func serveBytes(t *testing.T, contentType string, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func fileByName(t *testing.T, out *Output, name string) ingest.FileInput {
	t.Helper()
	for _, f := range out.Files {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("batch lacks %q (has: %v)", name, fileNames(out))
	return ingest.FileInput{}
}

func fileNames(out *Output) []string {
	names := make([]string, 0, len(out.Files))
	for _, f := range out.Files {
		names = append(names, f.Name)
	}
	return names
}

// --- registry ---------------------------------------------------------------

func TestRegistryDuplicateIDRejected(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(&AllureResultsFormat{}); err == nil {
		t.Fatal("duplicate registration must be rejected")
	}
	if err := r.Register(&spyFormat{id: ""}); err == nil {
		t.Fatal("empty ID must be rejected")
	}
	if _, ok := r.Get("nope"); ok {
		t.Fatal("unknown format must not resolve")
	}
	if got := r.IDs(); len(got) != 3 || got[0] != IDAllure2Report || got[1] != IDAllure3Report ||
		got[2] != IDAllureResults {
		t.Fatalf("IDs() = %v", got)
	}
}

// spyFormat counts Sniff calls (forced-format bypass proof).
type spyFormat struct {
	id    string
	noise int
}

func (s *spyFormat) ID() string { return s.id }
func (s *spyFormat) Sniff(_ context.Context, _ *Location) (bool, error) {
	s.noise++
	return false, nil
}
func (s *spyFormat) Import(_ context.Context, _ *Location, _ Options) (*Output, error) {
	return nil, errors.New("not implemented")
}

func TestForcedFormatSkipsSniffing(t *testing.T) {
	r := NewRegistry()
	spy := &spyFormat{id: "spy"}
	if err := r.Register(spy); err != nil {
		t.Fatal(err)
	}
	srv := fileServer(t, "testdata/results")
	_, err := r.ImportURL(context.Background(), srv.URL+"/", "allure-results", Options{})
	if err != nil {
		t.Fatalf("forced import: %v", err)
	}
	if spy.noise != 0 {
		t.Fatalf("forced format must not sniff other formats (sniffed %d times)", spy.noise)
	}
	// Unknown forced format is a clear error.
	if _, err := r.ImportURL(context.Background(), srv.URL+"/", "nope", Options{}); err == nil ||
		!strings.Contains(err.Error(), "unknown format") {
		t.Fatalf("unknown format error, got %v", err)
	}
}

// --- listing parser ---------------------------------------------------------

func TestParseListingVariants(t *testing.T) {
	base, _ := url.Parse("http://h/d/")

	apache := `<html><body><h1>Index of /d/</h1>
	<table><tr><th><a href="?C=N;O=D">Name</a></th></tr>
	<tr><td><a href="../">Parent</a></td></tr>
	<tr><td><a href="a-result.json">a-result.json</a></td></tr>
	<tr><td><a href="sub/">sub/</a></td></tr>
	<tr><td><a href="https://elsewhere.example/x">off</a></td></tr>
	<tr><td><a href="mailto:a@b">mail</a></td></tr>
	</table></body></html>`
	entries, ok := parseListing([]byte(apache), base)
	if !ok || len(entries) != 2 {
		t.Fatalf("apache parse = %v ok=%v", entries, ok)
	}
	if entries[0].Path != "a-result.json" || entries[0].IsDir ||
		entries[1].Path != "sub" || !entries[1].IsDir {
		t.Fatalf("apache entries wrong: %+v", entries)
	}

	nginx := `<html><head><title>Index of /d/</title></head><body>
	<h1>Index of /d/.</h1><hr><pre><a href="../">../</a>
	<a href="one.json">one.json</a>          12  1-Jan-2024 10:00
	</pre><hr></body></html>`
	entries, ok = parseListing([]byte(nginx), base)
	if !ok || len(entries) != 1 || entries[0].Path != "one.json" {
		t.Fatalf("nginx parse = %v ok=%v", entries, ok)
	}

	jekyll := `<!DOCTYPE html><html><body>
	<ul><li><a href="data/">data/</a></li><li><a href="report.json">report.json</a></li></ul>
	</body></html>` // base is the site root here
	root, _ := url.Parse("http://h/")
	entries, ok = parseListing([]byte(jekyll), root)
	if !ok || len(entries) != 2 || entries[0].Path != "data" || !entries[0].IsDir ||
		entries[1].Path != "report.json" {
		t.Fatalf("jekyll parse = %v ok=%v", entries, ok)
	}

	notListing := `<html><body><div id="app"></div><script src="app.js"></script></body></html>`
	if _, ok := parseListing([]byte(notListing), base); ok {
		t.Fatal("SPA shell must not classify as a listing")
	}
}

// --- transports + formats ---------------------------------------------------

func TestImportArchiveZipResults(t *testing.T) {
	// Wrapper dir exercises the path rewrite ("allure-results/…" stripped).
	body := makeZip(t, "testdata/results", "allure-results")
	srv := serveBytes(t, "application/zip", body)

	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL, "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDAllureResults {
		t.Fatalf("format = %s", out.Report.Format)
	}
	if out.Report.Results != 2 {
		t.Fatalf("results = %d, want 2", out.Report.Results)
	}
	f := fileByName(t, out, "executor.json")
	if !strings.Contains(string(f.Content), "demo-job") {
		t.Fatalf("executor passthrough broken: %s", f.Content)
	}
	fileByName(t, out, "0f1e2d3c-4b5a-6789-8000-1234567890ab-attachment.png")
	fileByName(t, out, "environment.properties")
	if out.Report.Ignored != 1 { // history/history-login.json
		t.Fatalf("ignored = %d, want 1 (history/)", out.Report.Ignored)
	}
	// Result files pass through byte-identical (D1).
	orig, _ := os.ReadFile("testdata/results/22222222-aaaa-bbbb-cccc-222222222222-result.json")
	if !bytes.Equal(fileByName(t, out, "22222222-aaaa-bbbb-cccc-222222222222-result.json").Content, orig) {
		t.Fatal("result file must be byte-identical through the archive transport")
	}
}

func TestImportArchiveTarGzResults(t *testing.T) {
	body := makeTgz(t, "testdata/results", "")
	srv := serveBytes(t, "application/gzip", body)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL, "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Results != 2 || out.Report.Format != IDAllureResults {
		t.Fatalf("results=%d format=%s", out.Report.Results, out.Report.Format)
	}
}

func TestArchiveZipSlipEntriesSkipped(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range map[string]string{
		"allure-results/good-result.json":        `{"uuid":"g"}`,
		"../evil-result.json":                    `{"uuid":"e"}`,
		"/abs-result.json":                       `{"uuid":"a"}`,
		"allure-results/nested/deep-result.json": `{"uuid":"d"}`,
	} {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(content))
	}
	_ = zw.Close()
	srv := serveBytes(t, "application/zip", buf.Bytes())

	loc, err := OpenLocation(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	var paths []string
	if err := loc.Walk(context.Background(), "", func(fi FileInfo) error {
		paths = append(paths, fi.Path)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		if strings.HasPrefix(p, "..") || strings.HasPrefix(p, "/") {
			t.Fatalf("unsafe entry escaped rewrite: %q (all: %v)", p, paths)
		}
	}
	if len(paths) != 2 {
		t.Fatalf("walk = %v", paths)
	}
}

func TestImportListingResults(t *testing.T) {
	// Go's fileserver emits its own HTML listing format — the parser must
	// handle it (it is yet another generated variant).
	srv := fileServer(t, "testdata/results")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDAllureResults || out.Report.Results != 2 {
		t.Fatalf("format=%s results=%d", out.Report.Format, out.Report.Results)
	}
}

func TestImportApacheListingResults(t *testing.T) {
	srv := apacheServer(t, "testdata/results")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDAllureResults || out.Report.Results != 2 {
		t.Fatalf("format=%s results=%d", out.Report.Format, out.Report.Results)
	}
	if out.Report.Ignored != 1 {
		t.Fatalf("ignored = %d, want 1", out.Report.Ignored)
	}
}

func TestImportAllure2ReportListing(t *testing.T) {
	// Autoindex host: the full report tree is walkable (index.html would
	// mask the root listing on Go's fileserver, so the apache-style
	// listing server forces directory indexes).
	srv := apacheServer(t, "testdata/report")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	assertGenuineReportImport(t, out)
}

func TestImportAllure2ReportGoFileServer(t *testing.T) {
	// Go's fileserver serves the report's own index.html at the root —
	// classification runs through the static-report marker instead of a
	// root listing, and the import must be identical.
	srv := fileServer(t, "testdata/report")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	assertGenuineReportImport(t, out)
}

// assertGenuineReportImport pins allure2-report fidelity against the
// GENUINE CLI fixtures (allure 2.34.1 over a pytest + allure-pytest suite;
// entity shape verified against upstream TestResult.java / StageResult.java /
// Step.java / RetryItem.java — see testdata/report/PROVENANCE.md).
func assertGenuineReportImport(t *testing.T, out *Output) {
	t.Helper()
	if out.Report.Format != IDAllure2Report {
		t.Fatalf("format = %s", out.Report.Format)
	}
	// 4 case files + 1 hidden earlier attempt (the retry block's uid HAS
	// its own file — no orphan synthesis).
	if out.Report.Results != 5 {
		t.Fatalf("results = %d, want 5 (4 cases + 1 hidden retry file); files: %v",
			out.Report.Results, fileNames(out))
	}
	// Every referenced attachment is fetched: 5 fixture-level
	// environment.properties copies (beforeStages), the per-step
	// submit-payload.json, and the per-step step-log.txt.
	if out.Report.Attachments != 7 {
		t.Fatalf("attachments = %d, want 7 (incl. per-step refs): %v",
			out.Report.Attachments, fileNames(out))
	}

	// The failed case: flat entity statusMessage/statusTrace survive into
	// statusDetails; nested steps convert shape with per-step message,
	// parameters and attachment refs intact.
	failed := decodeResult(t, fileByName(t, out, "b73b4b84a900e098-result.json").Content)
	if failed.UUID != "b73b4b84a900e098" || failed.Status != "failed" {
		t.Fatalf("failed record wrong: %+v", failed)
	}
	if !strings.Contains(failed.Message, "session cookie missing for bob") {
		t.Fatalf("statusMessage fidelity broken: %q", failed.Message)
	}
	if !strings.Contains(failed.Trace, "test_shapes.py") {
		t.Fatalf("statusTrace fidelity broken: %q", failed.Trace)
	}
	var steps []map[string]any
	if err := json.Unmarshal(failed.Steps, &steps); err != nil || len(steps) != 1 {
		t.Fatalf("steps must convert 1:1, got %s (%v)", failed.Steps, err)
	}
	outer := steps[0]
	if outer["name"] != "outer context step" || outer["status"] != "failed" {
		t.Fatalf("outer step wrong: %v", outer)
	}
	sd, _ := outer["statusDetails"].(map[string]any)
	if sd == nil || !strings.Contains(sd["message"].(string), "session cookie missing") {
		t.Fatalf("per-step statusMessage lost: %v", outer)
	}
	if start, _ := outer["start"].(float64); start == 0 {
		t.Fatalf("step time.start must map to start: %v", outer)
	}
	inner, _ := outer["steps"].([]any)
	if len(inner) != 2 {
		t.Fatalf("nested steps lost: %v", outer)
	}
	submit, _ := inner[1].(map[string]any)
	if submit["name"] != "submit credentials" || submit["status"] != "failed" {
		t.Fatalf("submit step wrong: %v", submit)
	}
	if params, _ := submit["parameters"].([]any); len(params) != 1 {
		t.Fatalf("per-step parameters lost: %v", submit)
	}
	stepAtts, _ := submit["attachments"].([]any)
	if len(stepAtts) != 1 {
		t.Fatalf("per-step attachment refs lost: %v", submit)
	}
	att0, _ := stepAtts[0].(map[string]any)
	if att0["source"] != "32d03d04e12e2533.json" || att0["name"] != "submit-payload.json" {
		t.Fatalf("per-step attachment ref wrong: %v", att0)
	}
	// The per-step attachment BYTES are fetched from data/attachments.
	attBytes := fileByName(t, out, "32d03d04e12e2533.json").Content
	if !strings.Contains(string(attBytes), `"csrf": "tok"`) {
		t.Fatalf("per-step attachment bytes wrong: %q", attBytes)
	}

	// The broken case: broken status + step message survive.
	broken := decodeResult(t, fileByName(t, out, "9f0fce258d828131-result.json").Content)
	if broken.Status != "broken" || !strings.Contains(broken.Message, "gateway unreachable") {
		t.Fatalf("broken record wrong: status=%s message=%q", broken.Status, broken.Message)
	}

	// The flaky case: latest attempt passed; the earlier FAILED attempt
	// ships as its own hidden file and imports as a plain result sharing
	// the historyId (the model layer chains them as retries).
	latest := decodeResult(t, fileByName(t, out, "55ecd66487772a19-result.json").Content)
	earlier := decodeResult(t, fileByName(t, out, "d9fc4b16d4663998-result.json").Content)
	if latest.Status != "passed" || earlier.Status != "failed" {
		t.Fatalf("retry chain wrong: latest=%s earlier=%s", latest.Status, earlier.Status)
	}
	if latest.HistoryID == "" || latest.HistoryID != earlier.HistoryID {
		t.Fatalf("retry attempts must share historyId: %q vs %q",
			latest.HistoryID, earlier.HistoryID)
	}

	// beforeStages attachment refs are fetched too (the environment
	// fixture's properties land per-test in a genuine report).
	fileByName(t, out, "e8f0b0fd2cef8243.txt")

	// executor.json: array widget, buildOrder 7 wins.
	ex := fileByName(t, out, "executor.json")
	var exParsed struct {
		BuildOrder int64  `json:"buildOrder"`
		BuildName  string `json:"buildName"`
	}
	if err := json.Unmarshal(ex.Content, &exParsed); err != nil {
		t.Fatalf("executor json: %v", err)
	}
	if exParsed.BuildOrder != 7 || exParsed.BuildName != "shape-job" {
		t.Fatalf("executor latest-wins broken: %+v", exParsed)
	}

	// environment.properties from the environment widget.
	envp := string(fileByName(t, out, "environment.properties").Content)
	for _, want := range []string{"browser=chromium\n", "region=eu-1\n", "suite=shape-capture\n"} {
		if !strings.Contains(envp, want) {
			t.Fatalf("environment.properties missing %q: %q", want, envp)
		}
	}

	// Run summary: reportName + timing from widgets/summary.json. The
	// statistic widget is deliberately NOT imported (recomputed downstream).
	if out.Run == nil || out.Run.ReportName != "Shape capture #7" ||
		out.Run.StartMs != 1793608384466 || out.Run.StopMs != 1793608384482 {
		t.Fatalf("run summary wrong: %+v", out.Run)
	}
}

// TestImportLegacyResultShapeReport pins the CHEAP TOLERANCE path: a
// handcrafted report whose case files use the RESULT-file shape (nested
// statusDetails, top-level steps/attachments/retries) still imports —
// including orphaned-retry synthesis from a top-level retries block.
func TestImportLegacyResultShapeReport(t *testing.T) {
	srv := fileServer(t, "testdata/report-legacy")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("legacy import: %v", err)
	}
	if out.Report.Results != 4 {
		t.Fatalf("results = %d, want 4 (3 files + 1 orphaned retry)", out.Report.Results)
	}
	failed := decodeResult(t, fileByName(t, out, "11111111-aaaa-bbbb-cccc-111111111111-result.json").Content)
	if failed.UUID != "f23a17be9c" || failed.Status != "failed" ||
		!strings.Contains(failed.Message, "expected welcome banner") ||
		!strings.Contains(failed.Trace, "AssertionError") {
		t.Fatalf("legacy nested statusDetails broken: %+v", failed)
	}
	orphan := decodeResult(t, fileByName(t, out, "9ee55fd1c3-result.json").Content)
	if orphan.UUID != "9ee55fd1c3" || orphan.Status != "broken" || orphan.Name != "" {
		t.Fatalf("orphan retry record wrong: %+v", orphan)
	}
	if !strings.Contains(orphan.Message, "gateway error on first attempt") {
		t.Fatalf("orphan message: %q", orphan.Message)
	}
}

// decodeResult parses a synthesized result file through the REAL ingest
// parser — proving the batch enters the pipeline losslessly.
func decodeResult(t *testing.T, data []byte) model.Result {
	t.Helper()
	r, err := ingest.ParseAllure2Result("x-result.json", data)
	if err != nil {
		t.Fatalf("result file does not round-trip through ParseAllure2Result: %v\n%s", err, data)
	}
	return r
}

func TestImportAllure2ReportStaticHost(t *testing.T) {
	// GH-Pages-style static host: the report's own index.html answers at
	// the root, directories are not listable — cases enumerate via the
	// report's OWN data/suites.json tree (leaf uids), exactly as a real
	// GH-Pages report is shaped.
	srv := staticServer(t, "testdata/report-static")
	r := NewRegistry()
	loc, err := OpenLocation(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllure2Report, Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	// 4 index cases + the hidden attempt synthesized from the latest
	// case's extra.retries (its own file is invisible on a static host —
	// the retries block still carries uid/status/message/time).
	if out.Report.Results != 5 {
		t.Fatalf("results = %d, want 5 (4 suites.json leaves + 1 retry orphan)", out.Report.Results)
	}
	// uid-named report files derive uid result-file names.
	fileByName(t, out, "b73b4b84a900e098-result.json")
	fileByName(t, out, "d9fc4b16d4663998-result.json") // synthesized orphan
	if out.Run == nil || out.Run.ReportName != "Shape capture #7" {
		t.Fatalf("run summary: %+v", out.Run)
	}
	// The index-driven import fetches attachment bytes over the static
	// host too (per-step refs included).
	if out.Report.Attachments == 0 {
		t.Fatal("static import must fetch attachment bytes")
	}
	fileByName(t, out, "32d03d04e12e2533.json")
}

func TestImportManifestFallback(t *testing.T) {
	// Listings off: root serves a bare HTML shell, manifest.json names the
	// files under /files/ (the D2 escape hatch).
	fs := http.FileServer(http.Dir("testdata/results"))
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" {
			manifest := `["files/11111111-aaaa-bbbb-cccc-111111111111-result.json",
				"files/22222222-aaaa-bbbb-cccc-222222222222-result.json",
				"files/executor.json"]`
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(manifest))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/files/") {
			http.StripPrefix("/files/", fs).ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><body>listing disabled</body></html>"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	loc, err := OpenLocation(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	if loc.KindName() != KindManifest {
		t.Fatalf("kind = %s, want manifest", loc.KindName())
	}
	f, err := AllureResultsFormat{}.Import(context.Background(), loc, Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if f.Report.Results != 2 {
		t.Fatalf("results = %d", f.Report.Results)
	}
	fileByName(t, f, "executor.json")
}

// --- failure envelopes ------------------------------------------------------

func TestClassificationFailureNamesProbes(t *testing.T) {
	// A plain text page whose host 404s everything else: no archive
	// magic, not a listing, no manifest, no report marker — the command
	// must fail honestly, naming every probe that ran (marker chain
	// included). A catch-all 200 host would stop the chain at the first
	// marker probe, so this stub answers the root page and 404s every
	// child path a real static host would not have.
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("hello, i am a teapot, not a test report"))
			return
		}
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	r := NewRegistry()
	_, err := r.ImportURL(context.Background(), srv.URL, "", Options{})
	var ce *ClassifyError
	if !errors.As(err, &ce) {
		t.Fatalf("want ClassifyError, got %v", err)
	}
	msg := err.Error()
	for _, want := range []string{srv.URL, "manifest.json", "widgets/summary.json", "summary.json", "test-results.json"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("classification error must name the probe %q: %s", want, msg)
		}
	}
}

// TestStaticHostRootSummaryMarker pins the root summary.json marker
// (owner bug 1b): a static-hosted report whose widget layout carries no
// widgets/summary.json and whose test-results.json is absent or junk
// still classifies as a static report through the ROOT summary — the
// marker that COMPLEMENTS (never replaces) the widgets probe.
func TestStaticHostRootSummaryMarker(t *testing.T) {
	for _, tc := range []struct {
		name    string
		indexOf string // the test-results.json body served at the root
	}{
		{"index absent (removed)", ""},
		{"junk index", `{"unrelated":[1,2,3]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := copyTree("testdata/allure3-report", dir); err != nil {
				t.Fatal(err)
			}
			idx := filepath.Join(dir, "test-results.json")
			if tc.indexOf == "" {
				if err := os.Remove(idx); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(idx, []byte(tc.indexOf), 0o600); err != nil {
				t.Fatal(err)
			}
			srv := staticServer(t, dir)
			loc, err := OpenLocation(context.Background(), srv.URL+"/", Options{})
			if err != nil {
				t.Fatalf("root summary.json marker must classify: %v", err)
			}
			defer loc.Close()
			if loc.KindName() != KindListing {
				t.Fatalf("kind = %s, want static report tree (%s)", loc.KindName(), KindListing)
			}
			marker := false
			for _, p := range loc.Probes {
				if p.Outcome == "report-marker" && strings.HasSuffix(p.URL, "/summary.json") {
					marker = true
				}
			}
			if !marker {
				t.Fatalf("classification must name the root summary.json marker: %+v", loc.Probes)
			}
		})
	}
}

// TestStaticHostKnownPathSet pins the static fetcher's KNOWN PATH SET
// (owner bug 2): the widget files and root-level report files enumerate
// on a no-listing static host — existence-checked, so the listing only
// ever names files the host actually serves — and a Walk from the root
// covers exactly that set.
func TestStaticHostKnownPathSet(t *testing.T) {
	srv := staticServer(t, "testdata/report-static")
	loc, err := OpenLocation(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()

	// The widgets dir enumerates the KNOWN widget names that exist
	// (this fixture carries executors/environment/summary — the executor
	// and environment facts ride these files into the import).
	entries, err := loc.List(context.Background(), "widgets")
	if err != nil {
		t.Fatalf("widgets must be listable on a static host: %v", err)
	}
	got := map[string]bool{}
	for _, e := range entries {
		got[e.Path] = true
	}
	for _, want := range []string{
		"widgets/executor.json",    // absent here — known but not served
		"widgets/executors.json",   // the array form this host carries
		"widgets/environment.json", // → environment.properties
	} {
		if has := got[want]; has != (want != "widgets/executor.json") {
			t.Fatalf("widgets listing wrong for %s: %+v", want, entries)
		}
	}
	if got["widgets/executor.json"] {
		t.Fatal("existence check broken: this host serves no widgets/executor.json")
	}

	// The root enumerates the known root files + the widgets dir; a
	// Walk from the root covers the whole set without an unlistable
	// error.
	rootEntries, err := loc.List(context.Background(), "")
	if err != nil {
		t.Fatalf("root must be listable on a static host: %v", err)
	}
	rootGot := map[string]bool{}
	for _, e := range rootEntries {
		rootGot[e.Path] = true
	}
	if !rootGot["index.html"] || !rootGot["widgets"] {
		t.Fatalf("root listing wrong: %+v", rootEntries)
	}
	var walked []string
	if err := loc.Walk(context.Background(), "", func(fi FileInfo) error {
		walked = append(walked, fi.Path)
		return nil
	}); err != nil {
		t.Fatalf("walk from the root over the known set: %v", err)
	}
	walkedGot := map[string]bool{}
	for _, p := range walked {
		walkedGot[p] = true
	}
	for _, want := range []string{"index.html", "widgets/executors.json", "widgets/environment.json", "widgets/summary.json"} {
		if !walkedGot[want] {
			t.Fatalf("walk must cover %s: %v", want, walked)
		}
	}
}

func TestUnsupportedSchemeRejected(t *testing.T) {
	for _, u := range []string{"file:///tmp/x", "ftp://h/x", "gopher://h"} {
		if _, err := OpenLocation(context.Background(), u, Options{}); err == nil {
			t.Fatalf("scheme %s must be rejected", u)
		}
	}
}

// --- gate + caps -------------------------------------------------------------

func TestAttachmentGateSkipsAndRecords(t *testing.T) {
	srv := fileServer(t, "testdata/report")
	r := NewRegistry()
	// Limit smaller than every fixture attachment: skip + record, import
	// still succeeds. Seven referenced attachments → seven skips.
	limit := int64(4)
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{MaxAttachmentBytes: limit})
	if err != nil {
		t.Fatalf("gate must never be fatal: %v", err)
	}
	if out.Report.Attachments != 0 {
		t.Fatalf("attachments = %d, want 0 (gated)", out.Report.Attachments)
	}
	if len(out.Report.SkippedAttachments) != 7 {
		t.Fatalf("skipped_attachments = %+v", out.Report.SkippedAttachments)
	}
	sk := out.Report.SkippedAttachments[0]
	if sk.Limit != limit || sk.Size < limit {
		t.Fatalf("skip record wrong: %+v", sk)
	}
	// Results unaffected by the gate.
	if out.Report.Results != 5 {
		t.Fatalf("results = %d", out.Report.Results)
	}
}

func TestAttachmentGateOnArchive(t *testing.T) {
	body := makeZip(t, "testdata/results", "allure-results")
	srv := serveBytes(t, "application/zip", body)
	r := NewRegistry()
	limit := int64(4) // fixture attachment is 8 bytes
	out, err := r.ImportURL(context.Background(), srv.URL, "", Options{MaxAttachmentBytes: limit})
	if err != nil {
		t.Fatalf("gate must never be fatal: %v", err)
	}
	if out.Report.Attachments != 0 || len(out.Report.SkippedAttachments) != 1 {
		t.Fatalf("archive gate: atts=%d skipped=%+v", out.Report.Attachments, out.Report.SkippedAttachments)
	}
	// Archive knows sizes exactly from the central directory.
	if out.Report.SkippedAttachments[0].Size != 8 {
		t.Fatalf("size = %d, want 8", out.Report.SkippedAttachments[0].Size)
	}
}

func TestFileCapIsAnErrorNotTruncation(t *testing.T) {
	srv := fileServer(t, "testdata/results")
	r := NewRegistry()
	_, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{MaxFileBytes: 16})
	if !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("want ErrFileTooLarge, got %v", err)
	}
}

func TestRequestTimeoutBoundsFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(600 * time.Millisecond)
		_, _ = w.Write([]byte("late"))
	}))
	t.Cleanup(srv.Close)
	_, err := OpenLocation(context.Background(), srv.URL, Options{RequestTimeout: 100 * time.Millisecond})
	if err == nil {
		t.Fatal("slow origin must fail within the request timeout")
	}
}

// TestParseListingSchemeAllowlist pins fix-codeql-first-sweep M3: opaque and
// authority-bearing non-HTTP/cross-scheme anchors are dropped while same-scheme
// http and relative child anchors continue to resolve.
func TestParseListingSchemeAllowlist(t *testing.T) {
	base, err := url.Parse("http://example.test/dir/")
	if err != nil {
		t.Fatal(err)
	}
	rejected := []string{
		"data:text/html,hello",
		"vbscript:msgbox",
		"javascript:void(0)",
		"JAVASCRIPT:void(0)",
		"data://example.test/dir/child-data.json",
		"vbscript://example.test/dir/child-vbs.json",
		"JAVASCRIPT://example.test/dir/child-js.json",
		"https://example.test/dir/child-https.json",
	}
	for _, href := range rejected {
		entries, ok := parseListing([]byte(`<a href="`+href+`">x</a>`), base)
		if ok || len(entries) != 0 {
			t.Errorf("parseListing(%q) = (%+v, %v), want ([], false)", href, entries, ok)
		}
	}
	accepted := []struct {
		href string
		want string
	}{
		{"http://example.test/dir/legit.json", "legit.json"},
		{"HTTP://EXAMPLE.TEST/dir/upper.json", "upper.json"},
		{"rel-child.json", "rel-child.json"},
		{"subdir/", "subdir"},
	}
	for _, tc := range accepted {
		entries, ok := parseListing([]byte(`<a href="`+tc.href+`">x</a>`), base)
		if !ok || len(entries) != 1 || entries[0].Path != tc.want {
			t.Errorf("parseListing(%q) = (%+v, %v), want Path=%q", tc.href, entries, ok, tc.want)
		}
	}
}
