package importfmt

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// assertGenuineA3ReportImport pins allure3-report fidelity against the
// GENUINE CLI fixture (allure@3.16.0 generate over
// internal/ingest/testdata/allure2 — see testdata/allure3-PROVENANCE.md).
func assertGenuineA3ReportImport(t *testing.T, out *Output) {
	t.Helper()
	if out.Report.Format != IDAllure3Report {
		t.Fatalf("format = %s", out.Report.Format)
	}
	// Every attempt ships as its own record file: latest checkout
	// (passed), its hidden earlier attempt (failed, isRetry), login.
	if out.Report.Results != 3 {
		t.Fatalf("results = %d, want 3; files: %v", out.Report.Results, fileNames(out))
	}
	// One attachment byte file (the screenshot); the earlier attempt's
	// link is marked missed upstream — warned, never fetched.
	if out.Report.Attachments != 1 {
		t.Fatalf("attachments = %d, want 1; files: %v", out.Report.Attachments, fileNames(out))
	}
	fileByName(t, out, "291eaab3e3af249474f16333dd5b097d.png")
	missed := false
	for _, w := range out.Report.Warnings {
		if strings.Contains(w, "f8b91794") && strings.Contains(w, "missed") {
			missed = true
		}
	}
	if !missed {
		t.Fatalf("missed attachment link must warn, got %v", out.Report.Warnings)
	}

	// The failed earlier attempt: flat error block → statusDetails; the
	// failed step survives in the step tree.
	failed := decodeResult(t, fileByName(t, out, "1a3e83708075f1111e9015434c49bbf4-result.json").Content)
	if failed.UUID != "1a3e83708075f1111e9015434c49bbf4" || failed.Status != "failed" {
		t.Fatalf("failed record wrong: %+v", failed)
	}
	if !strings.Contains(failed.Message, "CARD_DECLINED") ||
		!strings.Contains(failed.Trace, "shop.spec.ts") {
		t.Fatalf("error fidelity broken: %q / %q", failed.Message, failed.Trace)
	}
	var steps []map[string]any
	if err := json.Unmarshal(failed.Steps, &steps); err != nil || len(steps) != 2 {
		t.Fatalf("steps must convert 1:1, got %s (%v)", failed.Steps, err)
	}
	if steps[1]["name"] != "pay" || steps[1]["status"] != "failed" {
		t.Fatalf("failed step wrong: %v", steps[1])
	}

	// Retry chain: both attempts share the historyId (the model layer
	// chains them; the latest attempt passed).
	latest := decodeResult(t, fileByName(t, out, "b86532e0c81533ebf0244888c217d9a2-result.json").Content)
	if latest.Status != "passed" || latest.HistoryID == "" || latest.HistoryID != failed.HistoryID {
		t.Fatalf("retry chain wrong: latest=%+v failed-hist=%q", latest, failed.HistoryID)
	}

	// Login: the found attachment ref (hash source) round-trips.
	login := decodeResult(t, fileByName(t, out, "b28681ce00d2f9ab693509704c15156c-result.json").Content)
	if login.Status != "passed" || len(login.Attachments) != 1 ||
		login.Attachments[0].Source != "291eaab3e3af249474f16333dd5b097d.png" {
		t.Fatalf("login record wrong: %+v", login)
	}

	// Executor recovered from index.html (allureReportOptions.executor).
	ex := fileByName(t, out, "executor.json")
	var exParsed struct {
		BuildOrder int64  `json:"buildOrder"`
		BuildName  string `json:"buildName"`
	}
	if err := json.Unmarshal(ex.Content, &exParsed); err != nil {
		t.Fatalf("executor json: %v", err)
	}
	if exParsed.BuildOrder != 42 || exParsed.BuildName != "ci-tests" {
		t.Fatalf("executor from shell options wrong: %+v", exParsed)
	}

	// Environment from widgets/allure_environment.json.
	envp := string(fileByName(t, out, "environment.properties").Content)
	for _, want := range []string{"branch=main\n", "env=staging\n", "platform=linux\n"} {
		if !strings.Contains(envp, want) {
			t.Fatalf("environment.properties missing %q: %q", want, envp)
		}
	}

	// Run summary from the shell options (reportName + runSummary).
	if out.Run == nil || out.Run.ReportName != "Allure Report" ||
		out.Run.StartMs != 1767139200000 || out.Run.StopMs != 1767139205200 {
		t.Fatalf("run summary wrong: %+v", out.Run)
	}
}

func TestAllure3ReportImportListing(t *testing.T) {
	srv := fileServer(t, "testdata/allure3-report")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	assertGenuineA3ReportImport(t, out)
}

// TestAllure3ReportImportStaticHost: GH-Pages shape — the shell answers
// the root, directories are not listable. Classification runs through
// the test-results.json marker; the static tree enumerates via the
// report's own byId index (+ the retry's own file, which static hosts
// still serve).
func TestAllure3ReportImportStaticHost(t *testing.T) {
	srv := staticServer(t, "testdata/allure3-report")
	loc, err := OpenLocation(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	assertGenuineA3ReportImport(t, out)
}

// TestAllure3ReportRetryFallbackFromRetriesBlock: when the retry's own
// record file is unreachable (host never wrote/served it), the latest
// record's retries[] entry IS the full record — the attempt imports from
// it, not synthesized.
func TestAllure3ReportRetryFallbackFromRetriesBlock(t *testing.T) {
	dir := t.TempDir()
	if err := copyTree("testdata/allure3-report", dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir,
		"data/test-results/1a3e83708075f1111e9015434c49bbf4.json")); err != nil {
		t.Fatal(err)
	}
	srv := staticServer(t, dir)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Results != 3 {
		t.Fatalf("results = %d, want 3 (2 index + 1 from retries block)", out.Report.Results)
	}
	failed := decodeResult(t, fileByName(t, out, "1a3e83708075f1111e9015434c49bbf4-result.json").Content)
	if failed.Status != "failed" || !strings.Contains(failed.Message, "CARD_DECLINED") {
		t.Fatalf("retries-block conversion wrong: %+v", failed)
	}
	var steps []map[string]any
	if err := json.Unmarshal(failed.Steps, &steps); err != nil || len(steps) != 2 {
		t.Fatalf("retries-block steps lost: %s (%v)", failed.Steps, err)
	}
}

// TestAllure3ReportImportArchiveZip: the CI-artifact shape (wrapper
// stripped by the archive transport).
func TestAllure3ReportImportArchiveZip(t *testing.T) {
	body := makeZip(t, "testdata/allure3-report", "allure-report")
	srv := serveBytes(t, "application/zip", body)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL, "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	assertGenuineA3ReportImport(t, out)
}

// TestAllure3RichImport pins the full step-tree conversion against the
// genuine rich fixture: per-step timing/message/trace/parameters, nested
// steps, step-level attachment refs, setup/teardown folding.
func TestAllure3RichImport(t *testing.T) {
	srv := fileServer(t, "testdata/allure3-rich")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Results != 1 {
		t.Fatalf("results = %d", out.Report.Results)
	}
	rec := decodeResult(t, fileByName(t, out, "787093e719060194c2999ec402ef2c7e-result.json").Content)
	if rec.Status != "failed" || !strings.Contains(rec.Message, "outer boom") ||
		!strings.Contains(rec.Trace, "rich.spec.ts") {
		t.Fatalf("record wrong: %+v", rec)
	}
	// Parameters round-trip ({name,value}).
	if len(rec.Parameters) != 1 || rec.Parameters[0].Name != "browser" ||
		rec.Parameters[0].Value != "chromium" {
		t.Fatalf("parameters lost: %+v", rec.Parameters)
	}
	// Links round-trip.
	if len(rec.Links) != 1 || rec.Links[0].Type != "issue" {
		t.Fatalf("links lost: %+v", rec.Links)
	}
	var steps []map[string]any
	if err := json.Unmarshal(rec.Steps, &steps); err != nil || len(steps) != 1 {
		t.Fatalf("steps: %s (%v)", rec.Steps, err)
	}
	outer := steps[0]
	if outer["name"] != "outer step" || outer["status"] != "failed" {
		t.Fatalf("outer step wrong: %v", outer)
	}
	if start, _ := outer["start"].(float64); start != 1790000001000 {
		t.Fatalf("step timing lost: %v", outer)
	}
	sd, _ := outer["statusDetails"].(map[string]any)
	if sd == nil || !strings.Contains(sd["message"].(string), "step boom") {
		t.Fatalf("per-step message lost: %v", outer)
	}
	// Nested step + per-step parameters + per-step attachment ref.
	inner, _ := outer["steps"].([]any)
	if len(inner) != 1 {
		t.Fatalf("nested steps lost: %v", outer)
	}
	innerStep, _ := inner[0].(map[string]any)
	if innerStep["name"] != "inner step" || innerStep["status"] != "passed" {
		t.Fatalf("inner step wrong: %v", innerStep)
	}
	if params, _ := outer["parameters"].([]any); len(params) != 1 {
		t.Fatalf("per-step parameters lost: %v", outer)
	}
	atts, _ := outer["attachments"].([]any)
	if len(atts) != 1 {
		t.Fatalf("per-step attachment ref lost: %v", outer)
	}
	att0, _ := atts[0].(map[string]any)
	if att0["source"] != "b45ba29ab68a1f0cc924848837835f1f.json" || att0["name"] != "payload" {
		t.Fatalf("per-step attachment ref wrong: %v", att0)
	}
	// Result-level refs: record's own + step-nested + the setup fixture's
	// (folded — the model layer has no before/after-stage concept); the
	// fixture step itself is dropped.
	if len(rec.Attachments) != 3 {
		t.Fatalf("result-level refs = %d, want 3 (own + step + fixture): %+v",
			len(rec.Attachments), rec.Attachments)
	}
	sources := map[string]bool{}
	for _, a := range rec.Attachments {
		sources[a.Source] = true
	}
	for _, want := range []string{
		"70ae851d789da4424f9bc32edfb5643f.txt",  // record-level screenshot
		"b45ba29ab68a1f0cc924848837835f1f.json", // step-nested payload
		"6df996e4536face242c6381f8dec9445.txt",  // setup-fixture env-log
	} {
		if !sources[want] {
			t.Fatalf("result-level refs missing %s: %+v", want, rec.Attachments)
		}
	}
	// All three attachment byte files fetched.
	if out.Report.Attachments != 3 {
		t.Fatalf("attachments = %d, want 3", out.Report.Attachments)
	}
	fileByName(t, out, "6df996e4536face242c6381f8dec9445.txt")
	// The rich input carried no executor.json: no executor in the batch.
	for _, f := range out.Files {
		if f.Name == "executor.json" {
			t.Fatal("executor must stay absent when the source had none")
		}
	}
}

// TestAllure3E2EModelLayer: the genuine fixture through the full ingest
// pipeline — external ref resolves from the recovered executor.json
// (ci-tests#42), retry chains recompute, counters derive.
func TestAllure3E2EModelLayer(t *testing.T) {
	srv := fileServer(t, "testdata/allure3-report")
	svc := newIngestService(t)
	reg := NewRegistry()
	ctx := context.Background()
	out, err := reg.ImportURL(ctx, srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{Project: "e2e", Files: out.Files})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}
	if res.ExternalRef != "ci-tests#42" {
		t.Fatalf("externalRef = %q, want ci-tests#42", res.ExternalRef)
	}
	if res.Counts.Total != 2 || res.Counts.Passed != 2 {
		t.Fatalf("counters = %+v (checkout's LATEST attempt passed)", res.Counts)
	}
	if res.Counts.Flaky != 1 {
		t.Fatalf("flaky = %d, want 1 (retry attempts disagreed)", res.Counts.Flaky)
	}
	if res.Verdict != "passed" {
		t.Fatalf("verdict = %s, want passed", res.Verdict)
	}
}

// TestAllure3IdempotentDoubleImportModelLayer: same URL twice → all
// noop, counters stay put (openspec D6).
func TestAllure3IdempotentDoubleImportModelLayer(t *testing.T) {
	srv := fileServer(t, "testdata/allure3-report")
	svc := newIngestService(t)
	reg := NewRegistry()
	ctx := context.Background()
	importOnce := func() *ingest.BatchResult {
		out, err := reg.ImportURL(ctx, srv.URL+"/", "", Options{})
		if err != nil {
			t.Fatalf("import: %v", err)
		}
		res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{Project: "e2e", Files: out.Files})
		if aerr != nil {
			t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
		}
		return res
	}
	first, second := importOnce(), importOnce()
	if second.Created || first.TestRunID != second.TestRunID {
		t.Fatalf("testRun drifted or recreated")
	}
	for _, f := range second.Files {
		if f.Status != ingest.OutcomeNoop {
			t.Fatalf("second import file %q: status %q, want noop", f.Filename, f.Status)
		}
	}
	if first.Counts != second.Counts {
		t.Fatalf("counts drifted: %+v → %+v", first.Counts, second.Counts)
	}
}

// --- gates + adversarial ------------------------------------------------------

// TestAllure3AttachmentGateSkipsAndRecords: the attachment gate skips
// and records; result records are never gated.
func TestAllure3AttachmentGateSkipsAndRecords(t *testing.T) {
	srv := fileServer(t, "testdata/allure3-report")
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "",
		Options{MaxAttachmentBytes: 4})
	if err != nil {
		t.Fatalf("gate must never be fatal: %v", err)
	}
	if out.Report.Attachments != 0 || len(out.Report.SkippedAttachments) != 1 {
		t.Fatalf("gate misfired: atts=%d skipped=%+v",
			out.Report.Attachments, out.Report.SkippedAttachments)
	}
	if out.Report.Results != 3 {
		t.Fatalf("results = %d, want 3", out.Report.Results)
	}
}

// TestAllure3HostileIndexIDsNeverFetched: hostile byId keys (path
// traversal, escapes) are dropped at parse — they can never steer a
// fetch outside the report root.
func TestAllure3HostileIndexIDsNeverFetched(t *testing.T) {
	ids, ok := parseA3IndexBody([]byte(
		`{"byId":{"../../etc/passwd":{},"a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6":{},"%2e%2e":{}}}`))
	if !ok {
		t.Fatal("index must parse")
	}
	if len(ids) != 1 || ids[0] != "a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6" {
		t.Fatalf("hostile ids survived: %v", ids)
	}
}

// TestParseA3IndexShapeTolerance pins every index shape parseA3IndexBody
// accepts (owner bug: an allure3 CLI version whose test-results.json is
// not the 3.16.0 byId map classified as "json (not a test-results
// index)"). Ids are charset-validated WHATEVER shape delivered them, and
// a body yielding no valid id is not an index.
func TestParseA3IndexShapeTolerance(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want []string
		ok   bool
	}{
		{"byId map (3.16.0)",
			`{"byId":{"b86532e0c81533ebf0244888c217d9a2":{"id":"b86532e0c81533ebf0244888c217d9a2"},"b28681ce00d2f9ab693509704c15156c":{}}}`,
			[]string{"b28681ce00d2f9ab693509704c15156c", "b86532e0c81533ebf0244888c217d9a2"}, true},
		{"results wrapper",
			`{"results":[{"id":"b86532e0c81533ebf0244888c217d9a2","name":"x"},{"id":"b28681ce00d2f9ab693509704c15156c"}]}`,
			[]string{"b28681ce00d2f9ab693509704c15156c", "b86532e0c81533ebf0244888c217d9a2"}, true},
		{"bare array of entries",
			`[{"id":"b86532e0c81533ebf0244888c217d9a2"},{"id":"b28681ce00d2f9ab693509704c15156c"}]`,
			[]string{"b28681ce00d2f9ab693509704c15156c", "b86532e0c81533ebf0244888c217d9a2"}, true},
		{"testResults entry array",
			`{"testResults":[{"id":"b86532e0c81533ebf0244888c217d9a2"}]}`,
			[]string{"b86532e0c81533ebf0244888c217d9a2"}, true},
		{"testResults byId map",
			`{"testResults":{"byId":{"b86532e0c81533ebf0244888c217d9a2":{}}}}`,
			[]string{"b86532e0c81533ebf0244888c217d9a2"}, true},
		{"testResults direct byId map",
			`{"testResults":{"b86532e0c81533ebf0244888c217d9a2":{}}}`,
			[]string{"b86532e0c81533ebf0244888c217d9a2"}, true},
		{"hybrid byId+results dedupes",
			`{"byId":{"b86532e0c81533ebf0244888c217d9a2":{}},"results":[{"id":"b86532e0c81533ebf0244888c217d9a2"},{"id":"1a3e83708075f1111e9015434c49bbf4"}]}`,
			[]string{"1a3e83708075f1111e9015434c49bbf4", "b86532e0c81533ebf0244888c217d9a2"}, true},
		// Refusals: junk shapes, empties, id-less bodies.
		{"empty object", `{}`, nil, false},
		{"empty array", `[]`, nil, false},
		{"scalar array", `[1,2,3]`, nil, false},
		{"unrelated object", `{"stats":{"total":2}}`, nil, false},
		{"results wrong type", `{"results":"nope"}`, nil, false},
		{"null", `null`, nil, false},
		{"empty results", `{"results":[]}`, nil, false},
		{"no valid ids", `{"byId":{"../../etc/passwd":{},"%2e%2e":{}}}`, nil, false},
		{"hostile ids in every shape",
			`{"results":[{"id":"../../etc/passwd"}],"testResults":{"byId":{"%2e%2e":{}}}}`, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids, ok := parseA3IndexBody([]byte(tc.body))
			if ok != tc.ok {
				t.Fatalf("ok = %v, want %v (ids %v)", ok, tc.ok, ids)
			}
			if len(ids) != len(tc.want) {
				t.Fatalf("ids = %v, want %v", ids, tc.want)
			}
			for i := range ids {
				if ids[i] != tc.want[i] {
					t.Fatalf("ids = %v, want %v", ids, tc.want)
				}
			}
		})
	}
	// Hostile ids inside an accepted shape are dropped, the honest ones
	// kept (never a whole-index rejection for one bad member).
	ids, ok := parseA3IndexBody([]byte(
		`{"results":[{"id":"../../etc/passwd"},{"id":"b86532e0c81533ebf0244888c217d9a2"}]}`))
	if !ok || len(ids) != 1 || ids[0] != "b86532e0c81533ebf0244888c217d9a2" {
		t.Fatalf("hostile entry ids must be dropped selectively: %v (ok=%v)", ids, ok)
	}
}

// TestAllure3OwnerShapeStaticHostClassifies reproduces the owner bug
// end-to-end: a static-hosted allure3 report from a CLI version whose
// test-results.json is NOT the byId map — and which carries no root
// summary.json — must classify and import like the fixture shape.
func TestAllure3OwnerShapeStaticHostClassifies(t *testing.T) {
	dir := t.TempDir()
	if err := copyTree("testdata/allure3-report", dir); err != nil {
		t.Fatal(err)
	}
	// Owner shape: results wrapper, no root summary.json.
	if err := os.Remove(filepath.Join(dir, "summary.json")); err != nil {
		t.Fatal(err)
	}
	ownerIndex := `{"results":[` +
		`{"id":"b86532e0c81533ebf0244888c217d9a2","name":"guest can check out","duration":1200,"status":"passed"},` +
		`{"id":"b28681ce00d2f9ab693509704c15156c","name":"user can log in","duration":1500,"status":"passed"}]}`
	if err := os.WriteFile(filepath.Join(dir, "test-results.json"), []byte(ownerIndex), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := staticServer(t, dir)
	loc, err := OpenLocation(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatalf("owner-shaped report must classify: %v", err)
	}
	defer loc.Close()
	marker := false
	for _, p := range loc.Probes {
		if p.Outcome == "report-marker" && strings.HasSuffix(p.URL, "/test-results.json") {
			marker = true
		}
	}
	if !marker {
		t.Fatalf("classification must ride the test-results.json marker: %+v", loc.Probes)
	}
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	assertGenuineA3ReportImport(t, out)
}

// TestAllure3UnsafeRecordIDSkipped: a record carrying an unsafe id is
// skipped with a warning — never a batch file name.
func TestAllure3UnsafeRecordIDSkipped(t *testing.T) {
	dir := t.TempDir()
	if err := copyTree("testdata/allure3-rich", dir); err != nil {
		t.Fatal(err)
	}
	rec := `{"id":"../escape","name":"evil","status":"failed"}`
	if err := os.WriteFile(filepath.Join(dir, "data/test-results/1a3e83708075f1111e9015434c49bbf4.json"),
		[]byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := fileServer(t, dir)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "allure3-report", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Results != 1 {
		t.Fatalf("results = %d, want 1 (hostile record skipped)", out.Report.Results)
	}
	warned := false
	for _, w := range out.Report.Warnings {
		if strings.Contains(w, "unsafe id") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("unsafe id must warn, got %v", out.Report.Warnings)
	}
}

// TestParseA3ShellOptions: marker extraction from shell HTML.
func TestParseA3ShellOptions(t *testing.T) {
	html := []byte(`<!DOCTYPE html><html><head><script>window.allureReportOptions = {"reportName":"R","executor":{"buildOrder":7},"runSummary":{"start":1,"stop":2}};</script></head></html>`)
	opts, ok := parseA3ShellOptions(html)
	if !ok || opts.ReportName != "R" || opts.RunSummary.Start != 1 {
		t.Fatalf("options = %+v ok=%v", opts, ok)
	}
	if string(opts.Executor) == "" || !strings.Contains(string(opts.Executor), "buildOrder") {
		t.Fatalf("executor raw = %s", opts.Executor)
	}
	if _, ok := parseA3ShellOptions([]byte("<html><script>nope</script>")); ok {
		t.Fatal("missing options must not parse")
	}
}

// injectClonedRetries rewrites the latest record (b86532e0…) so its
// retries[] carries n CLONED entries — full copies of the parent record
// under fresh ids, same historyId/start/stop/status — exactly the
// owner-shape generator output (avantgarde reports) that multiplied
// 758 tests into ~4,700 results. The REAL retry (1a3e8370…, an earlier
// attempt whose start differs) stays in the block.
func injectClonedRetries(t *testing.T, dir string, n int) {
	t.Helper()
	p := filepath.Join(dir, "data/test-results/b86532e0c81533ebf0244888c217d9a2.json")
	raw, err := os.ReadFile(p) //nolint:gosec // G304: the test's own temp copy of the committed fixture (dir, a t.TempDir child) joined with a constant record name (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	clones, _ := rec["retries"].([]any)
	for i := 0; i < n; i++ {
		clone := make(map[string]any, len(rec))
		for k, v := range rec {
			clone[k] = v
		}
		clone["id"] = fmt.Sprintf("%032x", 0xc10e0000+i) // fresh id, validUID charset
		clones = append(clones, clone)
	}
	rec["retries"] = clones
	out, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, out, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestAllure3ReportClonedRetriesNotMultiplied pins the owner's
// generated-report shape: a record whose retries[] block carries CLONED
// entries — the parent attempt copied verbatim under fresh ids (same
// historyId, same start/stop) — imports as exactly one result per real
// test. A REAL retry (a re-run: its start differs) still lands from the
// block, retry chain intact. Before the fix each clone was emitted as
// its own result: 758 tests became ~4,700 results (~6.2×) at the owner
// shape, one testRun per generator round-trip.
func TestAllure3ReportClonedRetriesNotMultiplied(t *testing.T) {
	const cloneIDPrefix = "0000000000000000000000000c10e" // %032x ids above share it

	// Listing host: every real attempt has its own file; the clones have
	// none (their only existence is the retries block).
	t.Run("listing", func(t *testing.T) {
		dir := t.TempDir()
		if err := copyTree("testdata/allure3-report", dir); err != nil {
			t.Fatal(err)
		}
		injectClonedRetries(t, dir, 5)
		srv := fileServer(t, dir)
		r := NewRegistry()
		out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
		if err != nil {
			t.Fatalf("import: %v", err)
		}
		if out.Report.Results != 3 {
			t.Fatalf("results = %d, want 3 (one per real attempt — clones skipped)", out.Report.Results)
		}
		for _, f := range out.Files {
			if strings.HasPrefix(f.Name, cloneIDPrefix) || strings.Contains(f.Name, "c10e") {
				t.Fatalf("cloned retry emitted as its own result: %s", f.Name)
			}
		}
	})

	// Static host with the real retry's file unreachable: the retries
	// block is the ONLY source for both the real retry and the clones —
	// the real retry (different start) lands, the clones do not.
	t.Run("static-block-fallback", func(t *testing.T) {
		dir := t.TempDir()
		if err := copyTree("testdata/allure3-report", dir); err != nil {
			t.Fatal(err)
		}
		injectClonedRetries(t, dir, 5)
		if err := os.Remove(filepath.Join(dir,
			"data/test-results/1a3e83708075f1111e9015434c49bbf4.json")); err != nil {
			t.Fatal(err)
		}
		srv := staticServer(t, dir)
		r := NewRegistry()
		out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
		if err != nil {
			t.Fatalf("import: %v", err)
		}
		if out.Report.Results != 3 {
			t.Fatalf("results = %d, want 3 (2 files + the REAL retry from the block; clones skipped)", out.Report.Results)
		}
		// The real retry landed with its own identity, chain intact (same
		// historyId as the latest attempt).
		failed := decodeResult(t, fileByName(t, out, "1a3e83708075f1111e9015434c49bbf4-result.json").Content)
		if failed.Status != "failed" {
			t.Fatalf("real retry lost: %+v", failed)
		}
		latest := decodeResult(t, fileByName(t, out, "b86532e0c81533ebf0244888c217d9a2-result.json").Content)
		if failed.HistoryID == "" || failed.HistoryID != latest.HistoryID {
			t.Fatalf("retry chain broken: failed=%q latest=%q", failed.HistoryID, latest.HistoryID)
		}
		for _, f := range out.Files {
			if strings.Contains(f.Name, "c10e") {
				t.Fatalf("cloned retry emitted as its own result: %s", f.Name)
			}
		}
	})
}

// copyTree copies one fixture tree (test helper for trimmed variants).
func copyTree(src, dst string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		data, err := os.ReadFile(p) //nolint:gosec // G122: the walk is the test's own tree, which no network client writes (the committed testdata fixture src); G304: p is the walk's own path under that root (fix-lint-gosec, R-LG-5, R-LG-4)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o600) //nolint:gosec // G703: target is the walk's own path under the test's temp copy (dst, a t.TempDir child), rel from filepath.Rel(src, p) (fix-lint-gosec, R-LG-4)
	})
}

// TestAllure3ResultsAreAllure2Shape (recorded verification): the
// allure3 CLI consumes allure2 result files — its raw results directory
// classifies as the EXISTING allure-results format (testdata/allure3-
// PROVENANCE.md). The *-globals.json kind used to count as Ignored;
// add-run-artifacts made it a first-class emitted file (the Emitter's
// shell-file pass extends to the globals files — the entries land as
// run_artifacts rows server-side), so the walk counts it as context.
func TestAllure3ResultsAreAllure2Shape(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{
		"11111111-aaaa-bbbb-cccc-111111111111-result.json",
		"11111111-aaaa-bbbb-cccc-111111111111-globals.json",
		"executor.json",
	} {
		data, err := os.ReadFile(filepath.Join("testdata/results", name)) //nolint:gosec // G304: the test's own committed fixture (testdata/results) joined with a constant name (fix-lint-gosec, R-LG-4)
		if err != nil {
			if os.IsNotExist(err) {
				continue // globals fixture may not exist in testdata/results
			}
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil { //nolint:gosec // G703: the test's own temp dir (dir, a t.TempDir child) joined with a constant fixture name (fix-lint-gosec, R-LG-4)
			t.Fatal(err)
		}
	}
	// A globals file the allure3 ecosystem writes alongside results.
	if err := os.WriteFile(filepath.Join(dir, "9a0f6c3e-globals.json"),
		[]byte(`{"attachments":[],"errors":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := fileServer(t, dir)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if out.Report.Format != IDAllureResults {
		t.Fatalf("allure3 raw results classify as %s, want %s (verified same shape)",
			out.Report.Format, IDAllureResults)
	}
	// add-run-artifacts: the globals file is EMITTED (context lane), no
	// longer ignored — the parse lands as run_artifacts rows server-side.
	if out.Report.Ignored != 0 {
		t.Fatalf("ignored = %d, want 0 (the *-globals.json rides the batch as a context file)", out.Report.Ignored)
	}
}

// TestAllure3BrokenRecordFailsClosed: an unparsable record is an error,
// never a partial silent import.
func TestAllure3BrokenRecordFailsClosed(t *testing.T) {
	dir := t.TempDir()
	if err := copyTree("testdata/allure3-rich", dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data/test-results/broken.json"),
		[]byte(`{not json`), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := fileServer(t, dir)
	r := NewRegistry()
	_, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllure3Report, Options{})
	if err == nil || !strings.Contains(err.Error(), "parse") {
		t.Fatalf("broken record must fail with a parse error, got %v", err)
	}
}

// TestAllure3HostileAttachmentLinkSkipped: ONE hostile attachment link
// id among good ones must degrade that link (warn + skip, allure2's
// collectRefs policy) — never hard-fail the whole import with an
// unsafe-path error that loses every result. The step-nested ref must
// drop from the step tree too, not just the fetch set.
func TestAllure3HostileAttachmentLinkSkipped(t *testing.T) {
	dir := t.TempDir()
	if err := copyTree("testdata/allure3-rich", dir); err != nil {
		t.Fatal(err)
	}
	// Forge the payload link EVERYWHERE it is referenced (step-nested +
	// the record-level aggregate): a traversal id survives JSON parsing
	// but must never reach a path.
	recPath := filepath.Join(dir, "data/test-results/787093e719060194c2999ec402ef2c7e.json")
	raw, err := os.ReadFile(recPath) //nolint:gosec // G304: the test's own temp copy (dir, a t.TempDir child) joined with a constant record name (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	forged := strings.ReplaceAll(string(raw),
		`"id":"b45ba29ab68a1f0cc924848837835f1f"`,
		`"id":"../../../etc/passwd"`)
	if !strings.Contains(forged, "etc/passwd") {
		t.Fatal("fixture no longer carries the payload link id")
	}
	if err := os.WriteFile(recPath, []byte(forged), 0o600); err != nil { //nolint:gosec // G703: recPath, the test's own temp file joined above from dir (a t.TempDir child) and a constant record name (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}

	srv := fileServer(t, dir)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllure3Report, Options{})
	if err != nil {
		t.Fatalf("one hostile link must never fail the import: %v", err)
	}
	if out.Report.Results != 1 {
		t.Fatalf("results = %d, want 1", out.Report.Results)
	}
	// The two GOOD links (record-level screenshot + setup env-log) still
	// land; only the forged one is gone.
	if out.Report.Attachments != 2 {
		t.Fatalf("attachments = %d, want 2 (good links survive): %v",
			out.Report.Attachments, out.Report.Warnings)
	}
	warned := false
	for _, w := range out.Report.Warnings {
		if strings.Contains(w, "unsafe id") && strings.Contains(w, "etc/passwd") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("hostile link must warn, got %v", out.Report.Warnings)
	}

	rec := decodeResult(t, fileByName(t, out, "787093e719060194c2999ec402ef2c7e-result.json").Content)
	// Result-level refs: the forged key dropped, both good keys remain.
	if len(rec.Attachments) != 2 {
		t.Fatalf("result-level refs = %d, want 2: %+v", len(rec.Attachments), rec.Attachments)
	}
	for _, a := range rec.Attachments {
		if strings.Contains(a.Source, "passwd") || strings.Contains(a.Source, "..") {
			t.Fatalf("hostile source survived into the batch: %+v", a)
		}
	}
	// Step-level ref dropped too — the steps JSON must carry no hostile
	// source (downstream must never see it, even unfetched).
	var steps []map[string]any
	if err := json.Unmarshal(rec.Steps, &steps); err != nil || len(steps) != 1 {
		t.Fatalf("steps: %s (%v)", rec.Steps, err)
	}
	if atts, _ := steps[0]["attachments"].([]any); len(atts) != 0 {
		t.Fatalf("hostile step-level ref must drop, got %v", atts)
	}
}
