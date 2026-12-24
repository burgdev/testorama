// Synthesizer tests (spec 06, change add-reports): the golden fetch
// contract (CI gate — every data path the recorded vendored build fetches
// must synthesize against the fixture testRun), history policies (branch /
// baseline / all), ETag movement, link-mode status + named links, and
// pruned-attachment degradation (placeholders, never fabricated bytes).
package reports_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/storage"
)

// --- fixture environment --------------------------------------------------------

type rEnv struct {
	t   *testing.T
	db  *db.DB
	st  *storage.FS
	svc *ingest.Service
	ctx context.Context
}

func newReportEnv(t *testing.T) *rEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	svc.AttachMetrics(obs.NewMetrics(d, 0), "fs")
	return &rEnv{t: t, db: d, st: st, ctx: ctx, svc: svc}
}

// allureFiles loads the committed allure2 fixture, optionally overriding
// the branch in environment.properties.
func allureFiles(t *testing.T, branch string) []ingest.FileInput {
	t.Helper()
	dir := filepath.Join("..", "ingest", "testdata", "allure2")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read fixture dir: %v", err)
	}
	var out []ingest.FileInput
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // G304: the test's own committed fixture directory (internal/ingest/testdata/allure2) joined with an entry name ReadDir listed from it (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatalf("read fixture %s: %v", e.Name(), err)
		}
		if branch != "" && e.Name() == "environment.properties" {
			data = []byte(strings.Replace(string(data), "branch=main", "branch="+branch, 1))
		}
		out = append(out, ingest.FileInput{Name: e.Name(), Content: data})
	}
	if len(out) == 0 {
		t.Fatal("empty fixture")
	}
	return out
}

// seed ingests the fixture as one batch (finished unless live) and returns
// the testRun id.
func (e *rEnv) seed(project, ref, branch string, live bool) string {
	e.t.Helper()
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: project, ExternalRef: ref, Live: live, Files: allureFiles(e.t, branch)})
	if aerr != nil {
		e.t.Fatalf("ingest %s: %d %s", ref, aerr.Status, aerr.Message)
	}
	return res.TestRunID
}

// appendToProject ingests additional files into an existing (live) testRun.
func (e *rEnv) appendToProject(project, testRun string, files []ingest.FileInput) {
	e.t.Helper()
	if _, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: project, TestRunID: testRun, Live: true, Files: files}); aerr != nil {
		e.t.Fatalf("append to %s: %d %s", testRun, aerr.Status, aerr.Message)
	}
}

// setProp writes one testRun property (source api — last writer wins).
func (e *rEnv) setProp(testRun, key, value string) {
	e.t.Helper()
	if _, err := e.db.Write.ExecContext(e.ctx,
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, 'api')
		 ON CONFLICT (testrun_id, key, source) DO UPDATE SET value = excluded.value`,
		testRun, key, value); err != nil {
		e.t.Fatalf("set prop %s: %v", key, err)
	}
}

// touchCreated pins a testRun's created_at (deterministic trend ordering).
func (e *rEnv) touchCreated(testRun string, ts int64) {
	e.t.Helper()
	if _, err := e.db.Write.ExecContext(e.ctx,
		`UPDATE testruns SET created_at = ? WHERE id = ?`, ts, testRun); err != nil {
		e.t.Fatalf("set created_at: %v", err)
	}
}

func (e *rEnv) build(testRun string) *reports.Snapshot {
	e.t.Helper()
	syn := reports.NewSynthesizer(e.db, e.st)
	snap, err := syn.Build(e.ctx, "", testRun)
	if err != nil {
		e.t.Fatalf("build %s: %v", testRun, err)
	}
	return snap
}

// --- golden fetch contract (the re-vendor CI gate) --------------------------------

type goldenFile struct {
	VendoredVersion string `json:"vendored_version"`
	DataPaths       []struct {
		Path  string `json:"path"`
		Param string `json:"param"`
	} `json:"data_paths"`
	RecordedHosts []struct {
		Host  string `json:"host"`
		Class string `json:"class"`
	} `json:"recorded_hosts"`
}

// TestGoldenFetchContract is the spec-06 release gate — P6 of openspec
// update-vendored-allure-report: every data path the recorded vendored
// Awesome build fetches (the headless click-through recorded in
// testdata/golden-fetch-paths.json against the matching allure CLI) is
// produced by the synthesizer against the fixture testRun — concrete paths
// verbatim, parametrized ones for every id the snapshot exposes; the
// recording is same-origin only (a cross-origin path reds — M8); the two
// widgets Testorama has no data for answer in the release's shape with no
// entries; and the vendored bytes name no host the fixture does not record
// (a new host reds — M11), no recorded host being a fetch host. On a
// re-vendor with a synthesizer gap (M7: a widget's case dropped) this fails
// before release.
func TestGoldenFetchContract(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("gold", "run-1", "main", false)
	syn := reports.NewSynthesizer(e.db, e.st)
	snap := e.build(testRun)

	raw, err := os.ReadFile(filepath.Join("testdata", "golden-fetch-paths.json"))
	if err != nil {
		t.Fatalf("read golden fixture: %v", err)
	}
	var golden goldenFile
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatalf("parse golden fixture: %v", err)
	}

	// The contract is pinned to the vendored build: a re-vendor without
	// re-recording is exactly the drift this gate exists to catch.
	if golden.VendoredVersion != reports.VendoredVersion {
		t.Fatalf("golden fixture records version %q but the vendored build is %q — re-record the contract (vendor/awesome/VENDORED.md step 2)",
			golden.VendoredVersion, reports.VendoredVersion)
	}

	// Shell assets: every vendored file serves (content-hashed names, the
	// shell fetches them verbatim from the webpack manifest).
	names, err := reports.AssetNames()
	if err != nil {
		t.Fatalf("asset names: %v", err)
	}
	if len(names) < 10 {
		t.Fatalf("vendored tree implausibly small: %d files", len(names))
	}
	for _, n := range names {
		if _, ct, ok := reports.VendoredFile(n); !ok {
			t.Errorf("vendored file %s does not serve", n)
		} else if ct == "" {
			t.Errorf("vendored file %s has no content type", n)
		}
	}
	if js, css, err := reports.ShellAssets(); err != nil {
		t.Fatalf("shell assets: %v", err)
	} else {
		if _, _, ok := reports.VendoredFile(js); !ok {
			t.Errorf("manifest main.js %q does not serve", js)
		}
		// main.css is optional (P2): served when the manifest carries one.
		if css != "" {
			if _, _, ok := reports.VendoredFile(css); !ok {
				t.Errorf("manifest main.css %q does not serve", css)
			}
		}
	}

	// THE RECORDING IS SAME-ORIGIN (M8): a recorded path is a relative
	// path below the mount — never a scheme, never a protocol-relative
	// host, never a path out of the mount.
	for _, dp := range golden.DataPaths {
		p := dp.Path
		switch {
		case strings.Contains(p, "://"), strings.HasPrefix(p, "//"):
			t.Errorf("golden path %s is not same-origin", p)
		case strings.HasPrefix(p, "/"), strings.HasPrefix(p, "../"), strings.Contains(p, "/../"):
			t.Errorf("golden path %s leaves the mount", p)
		}
	}

	// THE TWO WIDGETS TESTORAMA HAS NO DATA FOR answer in the release's
	// shape with no entries (design §5): the resolution widget —
	// generateResolutionCategories writes `{groups}` — and the metrics
	// widget the viewer fetches on every load (the release's keys).
	for _, w := range []string{"widgets/resolution-categories.json", "widgets/default/resolution-categories.json"} {
		data, err := snap.Data(w)
		if err != nil {
			t.Errorf("%s: %v (M7 — the resolution widget's case)", w, err)
			continue
		}
		if string(data) != `{"groups":[]}` {
			t.Errorf("%s = %s, want the release's shape with no groups", w, data)
		}
	}
	if data, err := snap.Data("widgets/metrics.json"); err != nil {
		t.Errorf("widgets/metrics.json: %v (M7 — the metrics widget's case; the viewer fetches it on every load)", err)
	} else if string(data) != `{"current":[],"history":[]}` {
		t.Errorf("widgets/metrics.json = %s, want the release's keys with no entries", data)
	}

	// THE VENDORED BYTES NAME NO HOST THE FIXTURE DOES NOT RECORD (M11):
	// every http(s) host and every `localhost` the bundles carry is read
	// and must be in recorded_hosts; no recorded host is a fetch host (the
	// bundles fetch from none — every fetch resolves against the <base>);
	// trace.playwright.dev is recorded, the handoff target the shell's
	// start-up guard answers.
	recorded := map[string]string{}
	for _, h := range golden.RecordedHosts {
		recorded[h.Host] = h.Class
		if h.Class == "fetch" {
			t.Errorf("recorded host %s is a fetch host: the build must fetch from none", h.Host)
		}
	}
	if _, ok := recorded["trace.playwright.dev"]; !ok {
		t.Errorf("trace.playwright.dev (the Playwright trace opener's handoff target) is not among the recorded hosts")
	}
	hostRe := regexp.MustCompile(`https?://([A-Za-z0-9.-]+)(?::\d+)?`)
	for _, n := range names {
		if strings.HasSuffix(n, ".md") {
			continue
		}
		raw, _, ok := reports.VendoredFile(n)
		if !ok {
			continue
		}
		seen := map[string]bool{}
		for _, m := range hostRe.FindAllStringSubmatch(string(raw), -1) {
			seen[m[1]] = true
		}
		if strings.Contains(string(raw), "localhost") {
			seen["localhost"] = true
		}
		for h := range seen {
			if _, ok := recorded[h]; !ok {
				t.Errorf("the vendored %s names the host %s, which the fixture does not record — name it with its class or remove it (M11)", n, h)
			}
		}
	}

	// Recorded data paths: concrete ones verbatim + valid JSON; the
	// recorded set must be COMPLETE for this build (every known fetch is
	// listed) and the synthesizer must cover all of them.
	sawResults, sawEnvGroups, sawAttachments := false, false, false
	for _, dp := range golden.DataPaths {
		switch {
		case strings.Contains(dp.Path, "{id}"):
			if strings.HasPrefix(dp.Path, "data/test-results/") {
				sawResults = true
			}
			if strings.HasPrefix(dp.Path, "data/test-env-groups/") {
				sawEnvGroups = true
			}
			if strings.HasPrefix(dp.Path, "data/attachments/") {
				sawAttachments = true
			}
			continue // parametrized below
		}
		data, err := snap.Data(dp.Path)
		if err != nil {
			t.Errorf("golden path %s: %v", dp.Path, err)
			continue
		}
		if !json.Valid(data) {
			t.Errorf("golden path %s: synthesized bytes are not valid JSON", dp.Path)
		}
	}
	if !sawResults || !sawEnvGroups || !sawAttachments {
		t.Fatalf("golden fixture lacks the parametrized result/env-group/attachment paths (results=%v envGroups=%v attachments=%v)",
			sawResults, sawEnvGroups, sawAttachments)
	}

	// data/test-results/{id}.json — every attempt, retries included.
	if len(snap.Results) < 3 {
		t.Fatalf("fixture should carry >=3 result attempts, got %d", len(snap.Results))
	}
	retries := 0
	for i := range snap.Results {
		p := "data/test-results/" + snap.Results[i].ID + ".json"
		data, err := snap.Data(p)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		var detail map[string]any
		if err := json.Unmarshal(data, &detail); err != nil {
			t.Errorf("%s: invalid JSON: %v", p, err)
			continue
		}
		if detail["id"] != snap.Results[i].ID {
			t.Errorf("%s: detail id mismatch", p)
		}
		if !snap.Results[i].IsLatest {
			retries++
		}
	}
	if retries != 1 {
		t.Errorf("fixture should mark exactly 1 non-latest attempt (checkout failed → retry), got %d", retries)
	}

	// data/test-env-groups/{id}.json — every distinct case.
	cases := map[string]bool{}
	for i := range snap.Latest {
		cases[snap.Latest[i].CaseID] = true
	}
	if len(cases) != 2 {
		t.Fatalf("fixture should span 2 cases, got %d", len(cases))
	}
	for cid := range cases {
		if _, err := snap.Data("data/test-env-groups/" + cid + ".json"); err != nil {
			t.Errorf("env group %s: %v", cid, err)
		}
	}

	// data/attachments/{id} — every attachment hash streams from storage.
	var attHash string
	for i := range snap.Results {
		for _, a := range snap.Results[i].Attachments {
			rc, row, err := syn.AttachmentLive(e.ctx, testRun, a.Hash)
			if err != nil {
				t.Errorf("attachment %s (%s) does not resolve: %v", a.Hash, a.Name, err)
				continue
			}
			_ = rc.Close()
			if row.Mime != "image/png" {
				t.Errorf("attachment %s: mime %q, want image/png", a.Hash, row.Mime)
			}
			attHash = a.Hash
		}
	}
	if attHash == "" {
		t.Fatal("fixture attachment not found in results")
	}
	if _, _, err := syn.AttachmentLive(e.ctx, testRun, "deadbeef"); !errors.Is(err, reports.ErrAttachmentNotFound) {
		t.Errorf("unknown attachment hash answered %v, want ErrAttachmentNotFound", err)
	}

	// Contract gaps stay honest: an unrecorded/unknown path is the explicit
	// ErrUnavailable, not a fabricated file.
	if _, err := snap.Data("widgets/not-in-contract.json"); !errors.Is(err, reports.ErrUnavailable) {
		t.Errorf("unknown widget path: err = %v, want ErrUnavailable", err)
	}
}

// TestGoldenTreeShapes pins the shapes the viewer renders from: counters
// (retries folded), the suite tree, breadcrumbs and per-result details.
func TestGoldenTreeShapes(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("shapes", "run-1", "main", false)
	snap := e.build(testRun)

	if got := len(snap.Latest); got != 2 {
		t.Fatalf("latest results = %d, want 2 (login + checkout retry)", got)
	}

	// statistic.json — total over latest, retries counted separately.
	data, err := snap.Data("widgets/statistic.json")
	if err != nil {
		t.Fatal(err)
	}
	var stat map[string]int64
	_ = json.Unmarshal(data, &stat)
	if stat["total"] != 2 || stat["passed"] != 2 || stat["retries"] != 1 {
		t.Errorf("statistic = %v, want total=2 passed=2 retries=1", stat)
	}

	// widgets/default/tree.json — suite groups "Auth tests" and "Shop tests".
	data, err = snap.Data("widgets/default/tree.json")
	if err != nil {
		t.Fatal(err)
	}
	var tree struct {
		GroupsByID map[string]struct {
			Name   string   `json:"name"`
			Leaves []string `json:"leaves"`
		} `json:"groupsById"`
	}
	_ = json.Unmarshal(data, &tree)
	names := map[string]bool{}
	for _, g := range tree.GroupsByID {
		names[g.Name] = true
	}
	if !names["Auth tests"] || !names["Shop tests"] {
		t.Errorf("tree groups = %v, want Auth tests + Shop tests", names)
	}

	// Per-result detail: the failed first attempt carries its error and is
	// flagged as a retry; the login result keeps its steps + link.
	var failedID string
	for i := range snap.Results {
		r := &snap.Results[i]
		if r.Status == "failed" && !r.IsLatest {
			failedID = r.ID
		}
	}
	if failedID == "" {
		t.Fatal("no non-latest failed attempt in fixture")
	}
	data, err = snap.Data("data/test-results/" + failedID + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var detail map[string]any
	_ = json.Unmarshal(data, &detail)
	if detail["isRetry"] != true {
		t.Errorf("failed first attempt isRetry = %v, want true", detail["isRetry"])
	}
	if retries, _ := detail["retriesCount"].(float64); retries != 1 {
		t.Errorf("retriesCount = %v, want 1", detail["retriesCount"])
	}
	// history: the same case succeeded in this very testRun — the current
	// testRun's own attempts are excluded from the history view.
	if hist, _ := detail["history"].([]any); len(hist) != 0 {
		t.Errorf("history should exclude the current testRun, got %v", hist)
	}

	// The login case: steps converted, issue link, attachment on checkout.
	for i := range snap.Latest {
		r := &snap.Latest[i]
		data, err := snap.Data("data/test-results/" + r.ID + ".json")
		if err != nil {
			t.Fatal(err)
		}
		_ = json.Unmarshal(data, &detail)
		if r.Label("story") != "" && r.Label("story") != "auth" {
			// valueless label {"name":"story"} must not surface
			t.Errorf("valueless story label leaked: %q", r.Label("story"))
		}
		steps, _ := detail["steps"].([]any)
		if r.Name == "user can log in" && len(steps) != 3 {
			// 2 converted steps + the folded screenshot attachment node (CLI
			// parity — the official build folds result attachments into the body)
			t.Errorf("login steps = %d, want 3 (2 converted + folded attachment)", len(steps))
		}
		if r.Name == "user can log in" {
			if links, _ := detail["links"].([]any); len(links) != 1 {
				t.Errorf("login links = %v, want the ISS-1 issue link", detail["links"])
			}
		}
		// The login case (latest): steps converted + issue link; the
		// screenshot attachment rides on the failed FIRST attempt (retries are
		// fetched too — the golden contract test pins that per attempt).
		var failedAttempt string
		for i := range snap.Results {
			if !snap.Results[i].IsLatest && snap.Results[i].Status == "failed" {
				failedAttempt = snap.Results[i].ID
			}
		}
		if failedAttempt == "" {
			t.Fatal("no non-latest failed attempt in fixture")
		}
		data, err = snap.Data("data/test-results/" + failedAttempt + ".json")
		if err != nil {
			t.Fatal(err)
		}
		_ = json.Unmarshal(data, &detail)
		atts, _ := detail["attachments"].([]any)
		if len(atts) != 1 {
			t.Fatalf("failed attempt attachments = %v, want the screenshot", detail["attachments"])
		}
		// The viewer item shape is {used, link: {…}} — link fields nested.
		item, _ := atts[0].(map[string]any)
		link, _ := item["link"].(map[string]any)
		if link == nil {
			t.Fatalf("attachment item = %v, want the {used, link} wrapper shape", item)
		}
		if link["missed"] != false {
			t.Errorf("stored attachment must not be missed: %v", link)
		}
		if link["contentType"] != "image/png" {
			t.Errorf("attachment contentType = %v, want image/png", link["contentType"])
		}
	}
}

// --- history policies -------------------------------------------------------------

func TestHistoryPolicies(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	priorMain := e.seed("hp", "prior-main", "main", false)
	priorFeat := e.seed("hp", "prior-feat", "feature-x", false)
	priorRel := e.seed("hp", "prior-rel", "release", false)
	cur := e.seed("hp", "cur", "main", false)
	e.touchCreated(priorMain, 1_000)
	e.touchCreated(priorFeat, 2_000)
	e.touchCreated(priorRel, 3_000)
	e.touchCreated(cur, 4_000)

	trendIDs := func(snap *reports.Snapshot) map[string]bool {
		out := map[string]bool{}
		for _, p := range snap.Trend {
			out[p.TestRunID] = true
		}
		return out
	}

	// Default policy = branch (CI parity): only the main-branch prior.
	snap := e.build(cur)
	if snap.Policy != reports.PolicyBranch {
		t.Fatalf("default policy = %q, want branch", snap.Policy)
	}
	if got := trendIDs(snap); got[priorMain] != true || got[priorFeat] || got[priorRel] {
		t.Errorf("branch policy trend = %v, want only the main prior", got)
	}

	// Baseline policy: branch + configured baselines merged in.
	e.setProp(cur, "report.history", "baseline")
	e.setProp(cur, "report.history.baselines", `["release"]`)
	snap = e.build(cur)
	if snap.Policy != reports.PolicyBaseline {
		t.Fatalf("policy = %q, want baseline", snap.Policy)
	}
	got := trendIDs(snap)
	if !got[priorMain] || !got[priorRel] || got[priorFeat] {
		t.Errorf("baseline policy trend = %v, want main + release", got)
	}

	// All: across branches.
	e.setProp(cur, "report.history", "all")
	snap = e.build(cur)
	got = trendIDs(snap)
	if !got[priorMain] || !got[priorRel] || !got[priorFeat] {
		t.Errorf("all policy trend = %v, want every prior", got)
	}

	// The trend feeds the dynamics chart (the sanctioned history injection).
	data, err := snap.Data("widgets/charts.json")
	if err != nil {
		t.Fatal(err)
	}
	var charts struct {
		Dynamics struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		} `json:"dynamics"`
	}
	_ = json.Unmarshal(data, &charts)
	if len(charts.Dynamics.Data) != 4 { // 3 priors + current
		t.Errorf("dynamics points = %d, want 4", len(charts.Dynamics.Data))
	}

	// Unknown policy value falls back to branch, never 500s.
	e.setProp(cur, "report.history", "bogus")
	if snap := e.build(cur); snap.Policy != reports.PolicyBranch {
		t.Errorf("bogus policy = %q, want fallback branch", snap.Policy)
	}
}

// --- ETag --------------------------------------------------------------------------

func TestETagMovesWithResults(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	// Split the fixture: the login result lands first, the checkout case
	// (both attempts + its screenshot) streams in afterwards — the live
	// lane this synthesis path exists for.
	files := allureFiles(t, "")
	var login, checkout []ingest.FileInput
	for _, f := range files {
		switch {
		case strings.HasPrefix(f.Name, "00-") || f.Name == "environment.properties":
			login = append(login, f)
		default:
			checkout = append(checkout, f)
		}
	}
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "etag", ExternalRef: "live-1", Live: true, Files: login})
	if aerr != nil {
		t.Fatalf("first batch: %d %s", aerr.Status, aerr.Message)
	}
	testRun := res.TestRunID
	first := e.build(testRun)

	e.appendToProject("etag", testRun, checkout)
	second := e.build(testRun)

	if first.ETag() == "" {
		t.Fatal("empty ETag")
	}
	if first.ETag() == second.ETag() {
		t.Errorf("ETag did not move after new results: %s", first.ETag())
	}
	if second.Meta.Total <= first.Meta.Total {
		t.Errorf("counters did not advance: %d -> %d", first.Meta.Total, second.Meta.Total)
	}
}

// TestETagMovesWithProperties pins the properties digest inside etagFor
// (the serving/caching policy change): a testrun_properties edit —
// report.url, report.mode, build.*, anything — moves the stamp, so both
// Build and the memoized SnapshotFor observe it. This closes the
// SnapshotFor memo-staleness bug (FOLLOWUPS: a report.mode/report.url
// edit served a stale snapshot until server restart).
func TestETagMovesWithProperties(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("props-etag", "run-1", "", false)

	before := e.build(testRun)
	// report.url comes from the fixture's executor.json (source executor
	// — alphabetical last-wins puts it over 'api'), so the edit rides the
	// SAME source: the re-uploaded executor story.
	if _, err := e.db.Write.ExecContext(e.ctx,
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.url', 'https://reports.example.com/run-1/', 'executor')
		 ON CONFLICT (testrun_id, key, source) DO UPDATE SET value = excluded.value`,
		testRun); err != nil {
		t.Fatal(err)
	}
	after := e.build(testRun)
	if before.ETag() == after.ETag() {
		t.Fatalf("ETag did not move after a report.url edit: %s", after.ETag())
	}
	if after.Meta.Prop("report.url") != "https://reports.example.com/run-1/" {
		t.Fatal("fresh build did not observe the property")
	}

	// The memoized path must invalidate too: seed the cache with one view,
	// edit a property, and the next SnapshotFor must be a FRESH snapshot
	// (pointer identity breaks) that sees the edit.
	syn := reports.NewSynthesizer(e.db, e.st)
	cached, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	same, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	if cached != same {
		t.Fatal("unchanged props rebuilt the memoized snapshot")
	}
	e.setProp(testRun, "report.mode", "embedded")
	fresh, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	if fresh == cached {
		t.Fatal("stale memoized snapshot survived a property edit (the SnapshotFor staleness bug)")
	}
	if fresh.Meta.Prop("report.mode") != "embedded" {
		t.Fatal("memoized path served the pre-edit property value")
	}
}

// TestETagPropsStampNoDelimiterCollision pins the canonicalization
// through the public surface: two testRuns whose properties differ only
// by a delimiter-collision shape (a value that CONTAINS the pair
// separator vs the same shape split into two real keys) must not share
// an ETag — a forged key/value pair inside one value cannot stamp like
// the real keys.
func TestETagPropsStampNoDelimiterCollision(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	a := e.seed("props-stamp", "a", "", false)
	b := e.seed("props-stamp", "b", "", false)

	e.setProp(a, "k", "1;z=2")
	e.setProp(b, "k", "1")
	e.setProp(b, "z", "2")

	ea, eb := e.build(a).ETag(), e.build(b).ETag()
	if ea == eb {
		t.Fatalf("props stamp delimiter collision: %q vs %q share ETag %s", "1;z=2", "1 + separate z", ea)
	}
}

// --- memoized snapshots (review F4) --------------------------------------------------

// TestSnapshotForMemoizes pins the viewer's build memoization: unchanged
// ETag inputs (counters + result seq + case-stats version + policy)
// serve the SAME cached snapshot — one build per page view, not one per
// data file — while new results on a live testRun rebuild immediately and
// the rebuilt snapshot sees them.
func TestSnapshotForMemoizes(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	syn := reports.NewSynthesizer(e.db, e.st)

	// A finished testRun: repeated views are cache hits (pointer identity —
	// snapshots are immutable after build, the cache shares the pointer).
	finished := e.seed("memo", "run-1", "", false)
	a, err := syn.SnapshotFor(e.ctx, "", finished)
	if err != nil {
		t.Fatal(err)
	}
	b, err := syn.SnapshotFor(e.ctx, "", finished)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Error("unchanged testRun rebuilt — snapshot must be memoized on the ETag inputs")
	}
	if a.ETag() != b.ETag() {
		t.Error("memoized snapshot changed ETag")
	}

	// A live testRun ingesting more results moves the inputs: the next view
	// rebuilds (fresh pointer) and the fresh snapshot carries the new data.
	files := allureFiles(t, "")
	var login, checkout []ingest.FileInput
	for _, f := range files {
		switch {
		case strings.HasPrefix(f.Name, "00-") || f.Name == "environment.properties":
			login = append(login, f)
		default:
			checkout = append(checkout, f)
		}
	}
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "memo", ExternalRef: "live-1", Live: true, Files: login})
	if aerr != nil {
		t.Fatalf("first batch: %d %s", aerr.Status, aerr.Message)
	}
	live := res.TestRunID
	before, err := syn.SnapshotFor(e.ctx, "", live)
	if err != nil {
		t.Fatal(err)
	}
	e.appendToProject("memo", live, checkout)
	after, err := syn.SnapshotFor(e.ctx, "", live)
	if err != nil {
		t.Fatal(err)
	}
	if before == after {
		t.Fatal("stale snapshot served after new results — inputs must invalidate the cache")
	}
	if after.Meta.Total <= before.Meta.Total {
		t.Errorf("memoized path served stale counters: %d -> %d", before.Meta.Total, after.Meta.Total)
	}
	// …and settles back into the cache once the inputs stop moving.
	again, err := syn.SnapshotFor(e.ctx, "", live)
	if err != nil {
		t.Fatal(err)
	}
	if again != after {
		t.Error("rebuild without an input change — cache must hold")
	}
}

// --- status, link mode, named links -------------------------------------------------

func TestStatusEmbeddedAndLinkModes(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("status", "run-1", "main", false)

	// The fixture's executor.json carries a reportUrl, and the run HAS
	// ingested results — fix-link-mode-default: embedded wins; the
	// executor url rides along on Status.URL for the external chip.
	st := reports.StatusOf(e.build(testRun))
	if st.Mode != "embedded" || !st.Available || st.SynthesisOK != "ok" {
		t.Fatalf("executor-reportUrl with results status = %+v", st)
	}
	if st.URL != "https://ci.example.com/job/ci-tests/42/allure/" {
		t.Errorf("external url not carried: %+v", st)
	}

	// report.mode=link forces link-out even with results — explicit
	// opt-in for executors whose own report is the source of truth.
	e.setProp(testRun, "report.mode", "link")
	st = reports.StatusOf(e.build(testRun))
	if st.Mode != "link" || st.URL != "https://ci.example.com/job/ci-tests/42/allure/" || st.SynthesisOK != "n/a" {
		t.Fatalf("forced-link status = %+v", st)
	}
	e.setProp(testRun, "report.mode", "")

	// report.mode=embedded forces the vendored viewer even with a url set.
	e.setProp(testRun, "report.mode", "embedded")
	st = reports.StatusOf(e.build(testRun))
	if st.Mode != "embedded" || !st.Available || st.SynthesisOK != "ok" {
		t.Fatalf("forced-embedded status = %+v", st)
	}
	if st.Viewer != "/testruns/"+testRun+"/report/" {
		t.Errorf("viewer = %q", st.Viewer)
	}
	if st.VendoredVersion != reports.VendoredVersion {
		t.Errorf("vendored_version = %q", st.VendoredVersion)
	}

	// Named links ride along in both modes (opaque user input).
	e.setProp(testRun, "report.links",
		`[{"label":"CI build","url":"https://ci.example.com/job/42"},{"url":"https://jira.example.com/ISS-1"}]`)
	st = reports.StatusOf(e.build(testRun))
	if len(st.Links) != 2 {
		t.Fatalf("links = %v", st.Links)
	}
	if st.Links[0].Label != "CI build" || st.Links[1].Label != "https://jira.example.com/ISS-1" {
		t.Errorf("labels = %v (missing label falls back to the URL)", st.Links)
	}

	// Explicit link mode without a URL is honest: unavailable. (Drop the
	// executor-sourced report.url — property precedence is per source,
	// executor sorts after api.)
	if _, err := e.db.Write.ExecContext(e.ctx,
		`DELETE FROM testrun_properties WHERE testrun_id = ? AND key = 'report.url'`, testRun); err != nil {
		t.Fatalf("drop report.url: %v", err)
	}
	e.setProp(testRun, "report.mode", "link")
	st = reports.StatusOf(e.build(testRun))
	if st.Mode != "link" || st.Available {
		t.Fatalf("link-without-url status = %+v", st)
	}

	// fix-link-mode-default: a run with NO ingested results and an
	// executor url still defaults to link — the executor's own report
	// is all there is (the --include-report-only path). Zero the cached
	// counters too: that is exactly the state a report-only upload has.
	e.setProp(testRun, "report.mode", "")
	e.setProp(testRun, "report.url", "https://ci.example.com/job/ci-tests/42/allure/")
	if _, err := e.db.Write.ExecContext(e.ctx,
		`DELETE FROM test_results WHERE testrun_id = ?`, testRun); err != nil {
		t.Fatalf("drop results: %v", err)
	}
	if _, err := e.db.Write.ExecContext(e.ctx,
		`UPDATE testruns SET cnt_total = 0, cnt_passed = 0, cnt_failed = 0,
			cnt_broken = 0, cnt_skipped = 0, cnt_unknown = 0, cnt_flaky = 0
			WHERE id = ?`, testRun); err != nil {
		t.Fatalf("zero counters: %v", err)
	}
	st = reports.StatusOf(e.build(testRun))
	if st.Mode != "link" || !st.Available || st.URL != "https://ci.example.com/job/ci-tests/42/allure/" || st.SynthesisOK != "n/a" {
		t.Fatalf("url-without-results status = %+v", st)
	}
}

func TestTestRunLinksParsing(t *testing.T) {
	t.Parallel()
	if got := reports.TestRunLinks(""); got != nil {
		t.Errorf("empty property = %v, want nil", got)
	}
	if got := reports.TestRunLinks("{not json"); got != nil {
		t.Errorf("malformed property = %v, want nil (degrade silently)", got)
	}
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < 40; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"label":"l` + string(rune('a'+i%26)) + `","url":"https://x.io/` + string(rune('a'+i%26)) + `"}`)
	}
	b.WriteString("]")
	if got := reports.TestRunLinks(b.String()); len(got) != 32 {
		t.Errorf("capped links = %d, want 32", len(got))
	}
	if got := reports.TestRunLinks(`[{"label":"x","url":"   "},{"label":"y"}]`); len(got) != 0 {
		t.Errorf("blank/missing URLs dropped: %v", got)
	}
}

// --- pruned attachments -------------------------------------------------------------

func TestPrunedAttachmentDegrades(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("prune", "run-1", "main", false)
	e.setProp(testRun, "report.mode", "embedded") // the executor url must not mask synthesis health

	snap := e.build(testRun)
	if snap.Partial() {
		t.Fatal("fresh testRun must synthesize clean")
	}
	var hash, ref, resultID string
	for i := range snap.Results {
		for _, a := range snap.Results[i].Attachments {
			hash, ref, resultID = a.Hash, a.Ref, snap.Results[i].ID
		}
	}
	if hash == "" {
		t.Fatal("fixture attachment not found")
	}

	// Retention prunes the blob: explicit placeholders, never fabricated.
	// The fs blob store fans content-addressed keys out one level
	// ({org}/blobs/{hash[:2]}/{hash} — add-fs-sharding + the org-scoped
	// ledger, add-orgs-tenancy rule 7b), so the on-disk path of the
	// {org}/blobs/{hash} ref is the sharded one.
	onDisk := filepath.FromSlash(ref)
	if orgID, hash64, ok := storage.BlobKeyParts(ref); ok && len(hash64) == 64 {
		onDisk = filepath.Join(orgID, "blobs", hash64[:2], hash64)
	}
	if err := os.Remove(filepath.Join(e.st.Root(), onDisk)); err != nil {
		t.Fatalf("prune blob: %v", err)
	}
	// The lazy net (openspec fix-storage-trust-registered-blobs, design
	// §4/§6): presence is never probed for, so the data files still list
	// the attachment until a read or the sweep flags the row. The first
	// live read answers not-streamed AND flags — through the server's
	// store, blobstore.Reader — and the NEXT build reports the miss.
	snap = e.build(testRun)
	if snap.Partial() {
		t.Fatal("an object removed behind the ledger's back is not missed until a read or the sweep flags the row")
	}
	syn := reports.NewSynthesizer(e.db, blobstore.NewReader(e.st, e.db))
	if _, _, err := syn.AttachmentLive(e.ctx, testRun, hash); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("pruned attachment answered %v, want storage.ErrNotFound whole", err)
	}
	snap = e.build(testRun)
	if !snap.Partial() {
		t.Fatal("the build after the flagging read must mark the snapshot partial")
	}
	st := reports.StatusOf(snap)
	if st.SynthesisOK != "partial" {
		t.Errorf("synthesis_ok = %q, want partial", st.SynthesisOK)
	}
	if _, _, err := syn.AttachmentLive(e.ctx, testRun, hash); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("pruned attachment answered %v, want storage.ErrNotFound whole", err)
	}
	data, err := snap.Data("data/test-results/" + resultID + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var detail struct {
		// the viewer item shape: {used, link: {…}} — the link fields (incl.
		// missed) live UNDER link (the flat shape crashed the vendored view)
		Attachments []struct {
			Link struct {
				Missed bool   `json:"missed"`
				ID     string `json:"id"`
			} `json:"link"`
		} `json:"attachments"`
	}
	_ = json.Unmarshal(data, &detail)
	if len(detail.Attachments) != 1 || !detail.Attachments[0].Link.Missed {
		t.Errorf("attachment link = %+v, want link.missed=true", detail.Attachments)
	}
	if detail.Attachments[0].Link.ID != hash {
		t.Errorf("attachment link.id = %q, want the blob hash %q", detail.Attachments[0].Link.ID, hash)
	}
}

// --- misc guards ---------------------------------------------------------------------

func TestSnapshotTestRunNotFound(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	syn := reports.NewSynthesizer(e.db, e.st)
	if _, err := syn.Build(e.ctx, "", "lc_missing"); !errors.Is(err, reports.ErrTestRunNotFound) {
		t.Errorf("missing testRun err = %v, want ErrTestRunNotFound", err)
	}
}

func TestVendoredFileTraversalGuard(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"../etc/passwd", "..\\windows", "/etc/passwd", "a/../../b", ""} {
		if _, _, ok := reports.VendoredFile(p); ok {
			t.Errorf("path %q served, want rejected", p)
		}
	}
	if _, _, ok := reports.VendoredFile("app-does-not-exist.js"); ok {
		t.Error("unknown asset served")
	}
}
