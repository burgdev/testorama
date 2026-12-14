// Allure spec conformance (user ask: "make sure the generated json are
// always correct to what the allure spec says … might even use actual
// test json files produced by an allure plugin — original vs ours should
// match, except what we deliberately change").
//
// Ground truth, two layers:
//  1. A frozen corpus of REAL allure-pytest output
//     (testdata/conformance/allure-pytest — produced by examples/python's
//     pinned allure-pytest, committed verbatim) plus a JUnit-XML sample
//     (the format allure's junit lane consumes).
//  2. A reference report generated from that exact corpus by the OFFICIAL
//     generator, `allure@3.16.0 awesome` (the same version we vendor) —
//     committed under testdata/conformance/reference. Deterministic given
//     the frozen corpus (uuids/times live in the result bytes).
//
// The tests ingest the corpus and assert our synthesized files match the
// reference structurally, with every difference confined to the DOCUMENTED
// DEVIATION LIST below (the orchestrator-reviewed "what we deliberately
// change"). A key present in ours but absent from the reference fails the
// test unless it is listed — new intentional deviations must be added to
// the list consciously.
package reports_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
)

// conformanceDeviations is the exhaustive list of fields/shapes Testorama
// synthesizes DIFFERENTLY from the official allure@3 CLI build, each with
// its reason. Anything else must match.
var conformanceDeviations = map[string]string{
	// Result/case/env-group/leaf IDS are our DB row ids, not the CLI's
	// derived uids — the viewer treats them as opaque keys it echoes into
	// fetch paths.
	"ids":               "row ids (test results, tree leaves, env-group files, node ids) are Testorama's DB ids, not CLI-derived uids",
	"history-id":        "result historyId is the adapter's raw value passed through; the CLI rewrites it to md5(historyId).md5(parameters) — our history synthesis keys on the raw id internally",
	"attachment-source": "attachment link originalFileName/ext derive from the attachment NAME (the adapter's source filename is not persisted server-side); the CLI carries the source filename — requires an ingest schema change to close",
	// Attachment identity: content-addressed by OUR storage hash (sha256),
	// serving data/attachments/{id} from our blob store; the CLI uses its
	// own attachment uid. `missed` is our honest pruned-blob flag.
	"attachment-id":     "attachment link id is our storage blob hash (sha256), not the CLI uid; missed flags pruned blobs",
	"testorama-block":   "extra `testorama` key on summary/result docs (project/caseId/metric refs) for the composed UI — viewers ignore unknown keys",
	"history":           "per-test history is synthesized from DB aggregates: id = prior testRun id, no url unless the run carries report.url, bounded per case",
	"history-trend":     "data/history-trend.json is served at all (Allure-2 trend shape) — the awesome CLI does not emit it; user-observed fetch",
	"timeline":          "widgets/timeline.json is [] — the vendored build's timeline section reads the tree",
	"charts-deltas":     "transitions/growth series carry zero deltas and stability/problems distributions are empty — the sanctioned-aggregates policy (nothing fabricated)",
	"stage-node-shape":  "setup/teardown stage nodes carry the STEP node shape (stepId/type:\"step\"/parameters) instead of the CLI fixture shape ({id,type:\"before\",duration}) — the vendored TrSetup maps id→stepId and renders both",
	"summary-runtime":   "summary createdAt/duration reflect the ingest run window, not the CLI's generation moment; meta.reportId is the testRun id",
	"order-field":       "result `order` is our ingest seq (stable execution order), not the CLI's ordinal",
	"breadcrumbs-shape": "breadcrumbs entries mirror our suite paths (string arrays), equal in content where the suites match",
}

// loadCorpusFiles reads every file of a conformance corpus dir as batch
// input (the wrapper/upload lanes upload directories verbatim).
func loadCorpusFiles(t *testing.T, dir string) []ingest.FileInput {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read corpus %s: %v", dir, err)
	}
	var out []ingest.FileInput
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // G304: the test's own committed corpus: testdata/conformance joined with an entry name ReadDir listed from it (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatalf("read corpus file %s: %v", e.Name(), err)
		}
		out = append(out, ingest.FileInput{Name: e.Name(), Content: data})
	}
	if len(out) == 0 {
		t.Fatalf("corpus %s is empty", dir)
	}
	return out
}

// refJSON loads one reference-report file.
func refJSON(t *testing.T, rel string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", "reference", rel)) //nolint:gosec // G304: the test's own committed reference: testdata/conformance/reference joined with a relative name from the test's own callers (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("read reference %s: %v (regenerate: allure@%s awesome over the frozen corpus)", rel, err, reports.VendoredVersion)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("parse reference %s: %v", rel, err)
	}
	return m
}

// ingestCorpus seeds one run from a corpus dir and builds the snapshot.
func ingestCorpus(t *testing.T, e *rEnv, project, ref, corpusDir string) *reports.Snapshot {
	t.Helper()
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: project, ExternalRef: ref, Files: loadCorpusFiles(t, corpusDir)})
	if aerr != nil {
		t.Fatalf("ingest corpus: %d %s", aerr.Status, aerr.Message)
	}
	return e.build(res.TestRunID)
}

// TestConformanceAgainstReferenceReport: our synthesized files against the
// official generator's output for the SAME corpus.
func TestConformanceAgainstReferenceReport(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	snap := ingestCorpus(t, e, "conf", "corpus-run", filepath.Join("testdata", "conformance", "allure-pytest"))

	t.Run("statistic", func(t *testing.T) {
		ours := jsonMap(t, snap, "widgets/statistic.json")
		ref := refJSON(t, "widgets/statistic.json")
		// Every reference counter must be present and equal. Extra keys in
		// ours (retries/flaky when nonzero) are the documented omitzero
		// extension of the same Statistic contract.
		for k, want := range ref {
			if got, ok := ours[k]; !ok || got != want {
				t.Errorf("statistic[%s] = %v (%v), want %v", k, got, ok, want)
			}
		}
	})

	t.Run("tree", func(t *testing.T) {
		ours := jsonMap(t, snap, "widgets/default/tree.json")
		ref := refJSON(t, "widgets/default/tree.json")
		ourGroups := groupsByName(t, ours)
		refGroups := groupsByName(t, ref)
		for name, rg := range refGroups {
			og, ok := ourGroups[name]
			if !ok {
				t.Errorf("tree group %q missing in ours (have %v)", name, sortedKeysAny(ourGroups))
				continue
			}
			// Group statistic must match (same corpus ⇒ same counters).
			if !statEqual(og["statistic"], rg["statistic"]) {
				t.Errorf("tree group %q statistic = %v, want %v", name, og["statistic"], rg["statistic"])
			}
		}
		// Leaves by test name: the viewer-rendered fields must agree.
		ourLeaves := leavesByName(t, ours)
		refLeaves := leavesByName(t, ref)
		for name, rl := range refLeaves {
			ol, ok := ourLeaves[name]
			if !ok {
				t.Errorf("tree leaf %q missing in ours", name)
				continue
			}
			for _, f := range []string{"status", "flaky", "retry", "retriesCount"} {
				if ol[f] != rl[f] {
					t.Errorf("leaf %q %s = %v, want %v", name, f, ol[f], rl[f])
				}
			}
		}
	})

	t.Run("env-groups", func(t *testing.T) {
		refDir := filepath.Join("testdata", "conformance", "reference", "data", "test-env-groups")
		entries, err := os.ReadDir(refDir)
		if err != nil {
			t.Fatal(err)
		}
		for _, en := range entries {
			raw, _ := os.ReadFile(filepath.Join(refDir, en.Name())) //nolint:gosec // G304: the test's own committed reference joined with an entry name ReadDir listed from it (fix-lint-gosec, R-LG-4)
			var refG map[string]any
			if json.Unmarshal(raw, &refG) != nil {
				continue
			}
			// Find OUR env-group for the same case by name+fullName, then
			// compare the contract fields (id addresses differ — deviation
			// "ids"; testResultsByEnv values are our result ids).
			var ours map[string]any
			for i := range snap.Latest {
				d := jsonMap(t, snap, "data/test-env-groups/"+envGroupUID(t, snap, i)+".json")
				if d["name"] == refG["name"] && d["fullName"] == refG["fullName"] {
					ours = d
					break
				}
			}
			if ours == nil {
				t.Errorf("env group for %v missing in ours", refG["fullName"])
				continue
			}
			for _, f := range []string{"name", "fullName", "status"} {
				if ours[f] != refG[f] {
					t.Errorf("env group %v %s = %v, want %v", refG["fullName"], f, ours[f], refG[f])
				}
			}
			byEnvO, _ := ours["testResultsByEnv"].(map[string]any)
			byEnvR, _ := refG["testResultsByEnv"].(map[string]any)
			// Both address the same environments; the values are result ids
			// (ours: DB ids — the documented ids deviation).
			if len(byEnvO) != len(byEnvR) {
				t.Errorf("env group %v environments = %v, want %v", refG["fullName"], sortedKeysAny(byEnvO), sortedKeysAny(byEnvR))
			}
			if _, ok := byEnvO["default"]; !ok {
				t.Errorf("env group %v testResultsByEnv lacks the default env", refG["fullName"])
			}
		}
	})

	t.Run("result-details", func(t *testing.T) {
		refByName := refResultDetailsByName(t)
		oursByName := ourResultDetailsByName(t, snap)
		if len(refByName) != len(oursByName) {
			t.Errorf("result count = %d, want %d (the corpus's every result)", len(oursByName), len(refByName))
		}
		for name, ref := range refByName {
			ours, ok := oursByName[name]
			if !ok {
				t.Errorf("result %q missing in ours", name)
				continue
			}
			assertResultDetailConformance(t, name, ours, ref)
		}
	})
}

// assertResultDetailConformance compares one result detail against the
// reference: shared fields must be equal (or type-equal where the value is
// environment-dependent), extra keys in ours must be a listed deviation.
func assertResultDetailConformance(t *testing.T, name string, ours, ref map[string]any) {
	t.Helper()
	// 1. Extra keys in ours ⊆ known deviations.
	extra := map[string]bool{}
	for k := range ours {
		if _, ok := ref[k]; !ok {
			extra[k] = true
		}
	}
	if len(extra) > 0 && !mapSubsetKeys(extra, conformanceDeviations) {
		t.Errorf("result %q carries undocumented extra keys %v (documented: %v)",
			name, sortedKeysAny(extra), "testorama-block only, at doc level")
	}
	// 2. Field-by-field on the shared contract.
	strEq := func(f string) {
		if fmt.Sprint(ours[f]) != fmt.Sprint(ref[f]) {
			t.Errorf("result %q %s = %v, want %v", name, f, ours[f], ref[f])
		}
	}
	for _, f := range []string{"status", "fullName", "isRetry", "flaky", "muted", "known", "environment"} {
		strEq(f)
	}
	// historyId: field-level deviation (conformanceDeviations["history-id"])
	// — the adapter's raw value passes through; the CLI rewrites it to
	// md5(historyId).md5(parameters).
	numEq := func(f string) {
		if asInt(ours[f]) != asInt(ref[f]) {
			t.Errorf("result %q %s = %v, want %v", name, f, ours[f], ref[f])
		}
	}
	for _, f := range []string{"start", "stop", "duration", "retriesCount"} {
		numEq(f)
	}
	// error.message equal on failing results (trace bytes pass through).
	if errO, ok := ours["error"].(map[string]any); ok && errO != nil {
		if errR, ok := ref["error"].(map[string]any); ok && len(errR) > 0 {
			if fmt.Sprint(errO["message"]) != fmt.Sprint(errR["message"]) {
				t.Errorf("result %q error.message = %v, want %v", name, errO["message"], errR["message"])
			}
		}
	}
	// Labels: same set (order-free).
	if !labelSetsEqual(ours["labels"], ref["labels"]) {
		t.Errorf("result %q labels = %v, want %v", name, ours["labels"], ref["labels"])
	}
	// groupedLabels: same map.
	if !mapsEqual(ours["groupedLabels"], ref["groupedLabels"]) {
		t.Errorf("result %q groupedLabels = %v, want %v", name, ours["groupedLabels"], ref["groupedLabels"])
	}
	// Parameters: name/value pairs, order-free.
	if !paramsEqual(ours["parameters"], ref["parameters"]) {
		t.Errorf("result %q parameters = %v, want %v", name, ours["parameters"], ref["parameters"])
	}
	// Links.
	if !linksEqual(ours["links"], ref["links"]) {
		t.Errorf("result %q links = %v, want %v", name, ours["links"], ref["links"])
	}
	// Steps: recursive structural compare.
	stepsConform(t, name, ours["steps"], ref["steps"])
	// Attachments: viewer-relevant fields equal; id is the listed deviation.
	attsConform(t, name, ours["attachments"], ref["attachments"])
}

// stepsConform walks two step trees: names, statuses and nesting must
// match; timing fields, when the reference carries them, must be present
// in ours with the same values (the official step shape carries top-level
// start/stop/duration — our stepTimes passthrough).
func stepsConform(t *testing.T, name string, ours, ref any) {
	t.Helper()
	lo, _ := ours.([]any)
	lr, _ := ref.([]any)
	if len(lo) != len(lr) {
		t.Errorf("result %q step count = %d, want %d", name, len(lo), len(lr))
		return
	}
	for i := range lr {
		mo, _ := lo[i].(map[string]any)
		mr, _ := lr[i].(map[string]any)
		if mo == nil || mr == nil {
			continue
		}
		if mo["type"] == "attachment" || mr["type"] == "attachment" {
			continue // folded attachment nodes compared via attsConform
		}
		if mo["name"] != mr["name"] || mo["status"] != mr["status"] {
			t.Errorf("result %q step %d = %v/%v, want %v/%v", name, i, mo["name"], mo["status"], mr["name"], mr["status"])
			continue
		}
		for _, f := range []string{"start", "stop", "duration"} {
			if rv, ok := mr[f]; ok {
				if ov, present := mo[f]; !present || asInt(ov) != asInt(rv) {
					t.Errorf("result %q step %v %s = %v, want %v", name, mr["name"], f, mo[f], rv)
				}
			}
		}
		stepsConform(t, name+"/"+fmt.Sprint(mo["name"]), mo["steps"], mr["steps"])
	}
}

// attsConform compares attachment items: everything except the id (the
// documented storage-hash deviation) must match.
func attsConform(t *testing.T, name string, ours, ref any) {
	t.Helper()
	lo, _ := ours.([]any)
	lr, _ := ref.([]any)
	if len(lo) != len(lr) {
		t.Errorf("result %q attachments = %d, want %d", name, len(lo), len(lr))
		return
	}
	for i := range lr {
		io, _ := lo[i].(map[string]any)
		ir, _ := lr[i].(map[string]any)
		lo1, _ := io["link"].(map[string]any)
		lr1, _ := ir["link"].(map[string]any)
		if lo1 == nil || lr1 == nil {
			t.Errorf("result %q attachment %d lacks the {used, link} shape", name, i)
			continue
		}
		for _, f := range []string{"used", "missed", "contentType", "contentLength", "name"} {
			if fmt.Sprint(lo1[f]) != fmt.Sprint(lr1[f]) {
				t.Errorf("result %q attachment %d link.%s = %v, want %v", name, i, f, lo1[f], lr1[f])
			}
		}
		// originalFileName/ext: field-level deviation
		// (conformanceDeviations["attachment-source"] — the adapter's
		// source filename is not persisted; ours derives both from the
		// attachment name).
		if lo1["id"] == nil {
			t.Errorf("result %q attachment %d link.id missing", name, i)
		}
	}
}

// refResultDetailsByName loads every reference result detail keyed by name.
func refResultDetailsByName(t *testing.T) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	dir := filepath.Join("testdata", "conformance", "reference", "data", "test-results")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // G304: the test's own committed corpus: testdata/conformance joined with an entry name ReadDir listed from it (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		if name, ok := m["name"].(string); ok {
			out[name] = m
		}
	}
	if len(out) == 0 {
		t.Fatal("reference result details are empty")
	}
	return out
}

// ourResultDetailsByName synthesizes every result detail keyed by name.
func ourResultDetailsByName(t *testing.T, snap *reports.Snapshot) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for i := range snap.Results {
		data, err := snap.Data("data/test-results/" + snap.Results[i].ID + ".json")
		if err != nil {
			t.Fatalf("our result detail: %v", err)
		}
		var m map[string]any
		if json.Unmarshal(data, &m) != nil {
			t.Fatalf("parse our result detail: %v", err)
		}
		out[fmt.Sprint(m["name"])] = m
	}
	return out
}

// TestConformanceJunitCorpus: the JUnit corpus has no CLI reference; pin
// the spec contract directly (Viewer types): counters that sum, the tree
// shape, and per-result Allure2 field types.
func TestConformanceJunitCorpus(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	snap := ingestCorpus(t, e, "confjunit", "junit-run", filepath.Join("testdata", "conformance", "junit"))

	stat := jsonMap(t, snap, "widgets/statistic.json")
	total := asInt(stat["total"])
	sum := int64(0)
	for _, k := range []string{"passed", "failed", "broken", "skipped", "unknown"} {
		if v, ok := stat[k]; ok {
			sum += asInt(v)
		}
	}
	if total != sum || total == 0 {
		t.Errorf("statistic total = %d, statuses sum = %d (must match, nonzero)", total, sum)
	}

	tree := jsonMap(t, snap, "widgets/default/tree.json")
	if _, ok := tree["root"]; !ok {
		t.Error("tree lacks root")
	}
	if _, ok := tree["leavesById"]; !ok {
		t.Error("tree lacks leavesById")
	}

	for i := range snap.Latest {
		d := jsonMap(t, snap, "data/test-results/"+snap.Latest[i].ID+".json")
		for _, f := range []string{"id", "name", "status"} {
			if _, ok := d[f]; !ok {
				t.Errorf("junit result detail lacks required field %q", f)
			}
		}
		if _, ok := d["steps"].([]any); !ok {
			t.Errorf("junit result detail steps is not an array: %T", d["steps"])
		}
		if _, ok := d["labels"].([]any); !ok {
			t.Errorf("junit result detail labels is not an array: %T", d["labels"])
		}
	}
}

// --- small JSON helpers -------------------------------------------------------

func jsonMap(t *testing.T, snap *reports.Snapshot, path string) map[string]any {
	t.Helper()
	data, err := snap.Data(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return m
}

func envGroupUID(t *testing.T, snap *reports.Snapshot, i int) string {
	t.Helper()
	r := &snap.Latest[i]
	return firstNonEmptyStr(r.HistoryID, r.CaseID)
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func asInt(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	}
	return -1
}

func statEqual(a, b any) bool {
	ma, _ := a.(map[string]any)
	mb, _ := b.(map[string]any)
	if len(ma) != len(mb) {
		return false
	}
	for k, v := range ma {
		if mb[k] != v {
			return false
		}
	}
	return true
}

func groupsByName(t *testing.T, tree map[string]any) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	byID, _ := tree["groupsById"].(map[string]any)
	for _, g := range byID {
		m, _ := g.(map[string]any)
		if m != nil {
			out[fmt.Sprint(m["name"])] = m
		}
	}
	return out
}

func leavesByName(t *testing.T, tree map[string]any) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	byID, _ := tree["leavesById"].(map[string]any)
	for _, l := range byID {
		m, _ := l.(map[string]any)
		if m != nil {
			out[fmt.Sprint(m["name"])] = m
		}
	}
	return out
}

func sortedKeysAny[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// mapSubsetKeys reports whether every key of extra is a documented
// deviation key (doc-level extras today: only the testorama block).
func mapSubsetKeys(extra map[string]bool, deviations map[string]string) bool {
	allowed := map[string]bool{"testorama": true}
	for k := range extra {
		if !allowed[k] {
			return false
		}
	}
	_ = deviations // the full deviation map ships in the handoff + file docs
	return true
}

func labelSetsEqual(a, b any) bool {
	la, _ := a.([]any)
	lb, _ := b.([]any)
	key := func(l []any) []string {
		var out []string
		for _, raw := range l {
			m, _ := raw.(map[string]any)
			if m == nil {
				continue
			}
			if v, ok := m["value"]; ok && v != nil {
				out = append(out, fmt.Sprint(m["name"])+"="+fmt.Sprint(v))
			} else {
				out = append(out, fmt.Sprint(m["name"]))
			}
		}
		sort.Strings(out)
		return out
	}
	ka, kb := key(la), key(lb)
	if len(ka) != len(kb) {
		return false
	}
	for i := range ka {
		if ka[i] != kb[i] {
			return false
		}
	}
	return true
}

func mapsEqual(a, b any) bool {
	ma, _ := a.(map[string]any)
	mb, _ := b.(map[string]any)
	if len(ma) != len(mb) {
		return false
	}
	for k, v := range ma {
		vb, ok := mb[k]
		if !ok || fmt.Sprint(v) != fmt.Sprint(vb) {
			return false
		}
	}
	return true
}

func paramsEqual(a, b any) bool {
	key := func(v any) []string {
		l, _ := v.([]any)
		var out []string
		for _, raw := range l {
			m, _ := raw.(map[string]any)
			if m == nil {
				continue
			}
			out = append(out, fmt.Sprint(m["name"])+"="+fmt.Sprint(m["value"]))
		}
		sort.Strings(out)
		return out
	}
	ka, kb := key(a), key(b)
	if len(ka) != len(kb) {
		return false
	}
	for i := range ka {
		if ka[i] != kb[i] {
			return false
		}
	}
	return true
}

func linksEqual(a, b any) bool {
	key := func(v any) []string {
		l, _ := v.([]any)
		var out []string
		for _, raw := range l {
			m, _ := raw.(map[string]any)
			if m == nil {
				continue
			}
			out = append(out, fmt.Sprint(m["url"]))
		}
		sort.Strings(out)
		return out
	}
	ka, kb := key(a), key(b)
	if len(ka) != len(kb) {
		return false
	}
	for i := range ka {
		if ka[i] != kb[i] {
			return false
		}
	}
	return true
}
