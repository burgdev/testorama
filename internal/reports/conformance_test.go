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
//     generator — the MATCHING CLI: the Allure Report release that ships the
//     app's @allurereport/web-components version, the release we vendor
//     (openspec update-vendored-allure-report, design §1; today the
//     reference is allure@3.34.1's — testdata/conformance/reference, its
//     PROVENANCE.md names the command). Deterministic given the frozen
//     corpus (uuids/times live in the result bytes).
//
// The tests ingest the corpus and assert our synthesized files match the
// reference structurally, with every difference confined to the DOCUMENTED
// DEVIATION LISTS below (the orchestrator-reviewed "what we deliberately
// change"): conformanceDeviations (shapes), conformanceLacking (a reference
// key ours does not carry) and conformanceDiffers (a shared scalar whose
// value ours writes otherwise). A key present in ours but absent from the
// reference fails the test unless it is listed; so does a reference key
// ours lacks, or a shared counter, flag or string that drifts (P7) — new
// intentional deviations are added to the lists consciously, never silently.
package reports_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
)

// conformanceDeviations is the exhaustive list of SHAPES Testorama
// synthesizes differently from the official CLI build, each with its reason.
// Anything else must match.
var conformanceDeviations = map[string]string{
	// Result/case/env-group/leaf IDS are our DB row ids, not the CLI's
	// derived uids — the viewer treats them as opaque keys it echoes into
	// fetch paths. At 3.34.1 the release's identity keys ride the same
	// deviation: the result's testCaseHash and retryHash (the env-group
	// file's address and the hash the result header copies) carry our case
	// id in the release's key names, where the CLI writes md5 of the
	// adapter's testCaseId (a value our read model does not carry); the
	// parameters hash is the release's own derivation (content, not an id).
	"ids": "row ids (test results, tree leaves, env-group files, node ids) are Testorama's DB ids, not CLI-derived uids; so are the 3.34.1 identity keys testCaseHash and retryHash (our case id under the release's key names — the CLI's is md5 of the adapter's testCaseId, which our read model does not carry)",
	// historyId is OUR key: the adapter's raw value passes through. The
	// 3.16.0 CLI rewrote it (md5(historyId).md5(parameters)); the 3.34.1
	// release writes testCaseHash/parametersHash/retryHash instead and its
	// viewer reads no historyId (zero references in the bundles) — the key
	// stays for our own readers and is listed here.
	"history-id":        "result historyId is the adapter's raw value passed through, a key of ours (our history synthesis keys on the raw id internally); the 3.34.1 release writes testCaseHash/parametersHash/retryHash instead and its viewer reads no historyId",
	"attachment-source": "attachment link originalFileName/ext derive from the attachment NAME (the adapter's source filename is not persisted server-side); the CLI carries the source filename — requires an ingest schema change to close",
	// Attachment identity: content-addressed by OUR storage hash (sha256),
	// serving data/attachments/{id} from our blob store; the CLI uses its
	// own attachment uid. `missed` is our honest pruned-blob flag.
	"attachment-id":   "attachment link id is our storage blob hash (sha256), not the CLI uid; missed flags pruned blobs",
	"testorama-block": "extra `testorama` key on summary/result docs (project/caseId/metric refs) for the composed UI — viewers ignore unknown keys",
	"history":         "per-test history is synthesized from DB aggregates: id = prior testRun id, no url unless the run carries report.url, bounded per case",
	"history-trend":   "data/history-trend.json is served at all (Allure-2 trend shape) — the awesome CLI does not emit it; user-observed fetch",
	// Pre-existing at 3.16.0 and undocumented until the 3.34.1 re-vendor.
	"environment-widget": "widgets/allure_environment.json lists the testRun's properties (the ingest run's metadata, as the composed UI shows them); the CLI lists the results directory's environment.properties — the corpus carries none",
	// The 3.34.1 CLI groups a result that carries a titlePath by it, before
	// its suite labels (the corpus's `test_conf.py` against our
	// `test_conf`): the adapter's titlePath is not persisted at ingest —
	// requires an ingest schema change to close. Found at the 3.34.1
	// re-vendor; returned to the master as a queued item.
	"tree-grouping": "the 3.34.1 CLI groups a result carrying a titlePath by it, before its suite labels; the adapter's titlePath is not persisted at ingest — requires an ingest schema change to close; ours groups by parentSuite/suite/subSuite as the 3.16.0 CLI did",
	// Pre-existing at 3.16.0 and undocumented until the 3.34.1 re-vendor:
	// the CLI matches its default category set (Product errors / Test
	// errors by status and message) into widgets/categories.json, the
	// per-tab categories, the leaves' categories and tree-filters'
	// categories; ours projects no categories.
	"categories": "widgets/categories.json, the per-tab categories, the leaves' categories and tree-filters' categories answer none: the CLI's default category matching (Product errors / Test errors by status and message) is not projected — pre-existing at 3.16.0, recorded at the 3.34.1 re-vendor",
	// The ring's arcs: plain arcs of ours (no corner radius, no pad angle);
	// the counts, their order and the percentage are the release's.
	"pie-geometry":      "pie_chart.json's slice paths are plain arcs (no 2 px corner radius, no 0.03 pad angle) — the status counts, their order and the percentage are the release's",
	"charts-deltas":     "transitions/growth series carry zero deltas and stability/problems distributions are empty — the sanctioned-aggregates policy (nothing fabricated)",
	"stage-node-shape":  "setup/teardown stage nodes carry the STEP node shape (stepId/type:\"step\"/parameters) instead of the CLI fixture shape ({id, type:\"before\"|\"after\", name, status, error, steps, duration}) — the vendored TrSetup maps id→stepId and renders both",
	"summary-runtime":   "summary createdAt/duration reflect the ingest run window, not the CLI's generation moment; meta.reportId is the testRun id",
	"order-field":       "result `order` is our ingest seq (stable execution order), not the CLI's ordinal",
	"breadcrumbs-shape": "breadcrumbs entries mirror our suite paths (string arrays), equal in content where the suites match",
}

// conformanceLacking lists the reference's keys ours does not carry, per
// document (document.key), each with its reason.
var conformanceLacking = map[string]string{
	"result.testCase.externalId": "the adapter's testCaseId is not in the reports read model (ids)",
	"summary.href":               "the CLI's own report directory relative to an overview report; ours has no overview, and the multi-file viewer fetches no summary.json",
	"leaf.categories":            "conformanceDeviations[\"categories\"]",
	"ours.group.groups":          "an empty groups array where the CLI omits the key",
	"ours.summary.testorama":     "conformanceDeviations[\"testorama-block\"]",
	"search.categories":          "conformanceDeviations[\"categories\"]",
	"search.titlePath":           "conformanceDeviations[\"tree-grouping\"] (the adapter's titlePath is not persisted at ingest)",
	// openspec add-allure2-container-ingest, design §9 PARITY: a stop-less
	// fixture (the corpus's `tmp_path::<lambda>` and
	// `tmp_path_factory::<lambda>` afters carry start alone) carries no
	// duration key in ours — the step-timing law's honest unknown — where
	// the CLI's record writes 0. The other difference, the node shape, is
	// conformanceDeviations["stage-node-shape"].
	"result.setup[].duration":    "a stop-less fixture (no stop on the wire) carries no duration in ours, the step-timing law's honest unknown, where the CLI's record writes 0 (add-allure2-container-ingest, design §9)",
	"result.teardown[].duration": "a stop-less fixture (no stop on the wire) carries no duration in ours, the step-timing law's honest unknown, where the CLI's record writes 0 (add-allure2-container-ingest, design §9)",
}

// conformanceDiffers lists the shared scalar keys whose VALUE ours writes
// otherwise, per document (document.key), each with its reason; every other
// shared scalar (counters, flags, hashes, names) must be equal.
var conformanceDiffers = map[string]string{
	"result.id":                 "ids",
	"result.retryHash":          "ids",
	"result.testCaseHash":       "ids",
	"result.testCase.id":        "ids",
	"result.titlePath":          "conformanceDeviations[\"tree-grouping\"] (not persisted at ingest)",
	"result.order":              "conformanceDeviations[\"order-field\"]",
	"summary.createdAt":         "conformanceDeviations[\"summary-runtime\"]",
	"leaf.nodeId":               "ids",
	"leaf.id":                   "ids",
	"leaf.groupOrder":           "ours orders leaves by start then seq within their group; the CLI's ordinal follows its tree walk",
	"search.id":                 "ids",
	"search.nodeId":             "ids",
	"search.retryHash":          "ids",
	"timeline.id":               "ids",
	"timeline.retryHash":        "ids",
	"envgroup.id":               "ids",
	"envgroup.testResultsByEnv": "ids (the values are our result ids)",
	"group.name":                "conformanceDeviations[\"tree-grouping\"]",
	"group.nodeId":              "ids",
	"index.id":                  "ids",
	"summary.name":              "the testRun's name (the CLI's is its --name option's default, \"Allure Report\")",
	"search.labels":             "the adapter's label order is not persisted (labels are stored by kind and value); the CLI indexes the result's labels in their own order — a bag of values either way",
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

	// The tree: groups matched by the SET of leaves they hold — the group's
	// NAME is the tree-grouping deviation (the 3.34.1 CLI groups a result
	// with a titlePath by it; ours by the suite labels).
	t.Run("tree", func(t *testing.T) {
		ours := jsonMap(t, snap, "widgets/default/tree.json")
		ref := refJSON(t, "widgets/default/tree.json")
		ourGroups := groupsByLeafSet(t, ours)
		for _, rg := range groupList(t, ref) {
			key := leafSetKey(t, ref, rg)
			og, ok := ourGroups[key]
			if !ok {
				t.Errorf("tree group %q (holding %s) missing in ours (ours hold %v)", rg["name"], key, sortedKeysAny(ourGroups))
				continue
			}
			// Group statistic must match (same corpus ⇒ same counters).
			if !statEqual(og["statistic"], rg["statistic"]) {
				t.Errorf("tree group %q statistic = %v, want %v", rg["name"], og["statistic"], rg["statistic"])
			}
			assertKeyCoverage(t, "group", og, rg)
		}
		// Leaves by test name: the viewer-rendered fields must agree, and
		// every reference key is carried or listed.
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
			assertKeyCoverage(t, "leaf", ol, rl)
		}
	})

	// The whole-document widgets: equal in meaning unless listed (the
	// 3.34.1 release's shapes, read against the matching CLI's files).
	t.Run("widgets", func(t *testing.T) {
		for _, w := range []string{
			"widgets/environments.json", "widgets/globals.json", "widgets/variables.json",
			"widgets/quality-gate.json",
			"widgets/resolution-categories.json", "widgets/default/resolution-categories.json",
			"widgets/default/statistic.json", "widgets/default/variables.json",
		} {
			ours := jsonAny(t, snap, w)
			ref := refJSONAny(t, w)
			if !reflect.DeepEqual(ours, ref) {
				t.Errorf("%s = %s, the reference's %s", w, compact(t, ours), compact(t, ref))
			}
		}
		// allure_environment: conformanceDeviations["environment-widget"] —
		// ours lists the testRun's properties, the CLI the corpus's
		// environment.properties. The corpus carries none: the day the
		// reference stops being empty, the deviation's premise moved.
		if env := refJSONAny(t, "widgets/allure_environment.json"); !reflect.DeepEqual(env, []any{}) {
			t.Errorf("the reference's allure_environment.json is no longer empty (%s): close or re-record conformanceDeviations[environment-widget]", compact(t, env))
		}
		// tree-filters: the tags equal; the categories are the listed deviation.
		ours := jsonMap(t, snap, "widgets/tree-filters.json")
		ref := refJSON(t, "widgets/tree-filters.json")
		if !reflect.DeepEqual(ours["tags"], ref["tags"]) {
			t.Errorf("tree-filters tags = %v, want %v", ours["tags"], ref["tags"])
		}
		if !reflect.DeepEqual(ours["categories"], []any{}) {
			t.Errorf("tree-filters categories = %v, want none (conformanceDeviations[categories])", ours["categories"])
		}
		// pie_chart (both mounts): the slices' statuses and counts in order
		// and the percentage — the release's success rate — are the
		// release's; the path geometry is the listed deviation.
		for _, w := range []string{"widgets/pie_chart.json", "widgets/default/pie_chart.json"} {
			ourSlices, refSlices := refSlices(t, snap, w), refSlices(t, nil, w)
			if !reflect.DeepEqual(ourSlices, refSlices) {
				t.Errorf("%s slices (status, count) = %v, the reference's %v", w, ourSlices, refSlices)
			}
			ourPct := jsonMap(t, snap, w)["percentage"]
			refPct := refJSON(t, w)["percentage"]
			if fmt.Sprint(ourPct) != fmt.Sprint(refPct) {
				t.Errorf("%s percentage = %v, the release's %v", w, ourPct, refPct)
			}
		}
		// nav: the same results in the same order (ids are ours — by name).
		ourNav := resultNames(t, snap, jsonAny(t, snap, "widgets/nav.json"))
		refNav := resultNames(t, nil, refJSONAny(t, "widgets/nav.json"))
		if !reflect.DeepEqual(ourNav, refNav) {
			t.Errorf("nav order = %v, the reference's %v", ourNav, refNav)
		}
		// summary.json and test-results.json: the root indexes.
		assertKeyCoverage(t, "summary", jsonMap(t, snap, "summary.json"), refJSON(t, "summary.json"))
		oursIdx := jsonMap(t, snap, "test-results.json")
		refIdx := refJSON(t, "test-results.json")
		ourByID, _ := oursIdx["byId"].(map[string]any)
		refByID, _ := refIdx["byId"].(map[string]any)
		ourByName := byName(t, ourByID)
		for _, rb := range refByID {
			rm, _ := rb.(map[string]any)
			om := ourByName[fmt.Sprint(rm["name"])]
			if om == nil {
				t.Errorf("test-results.json: the reference's %v missing in ours", rm["name"])
				continue
			}
			assertKeyCoverage(t, "index", om, rm)
		}
		// The per-item documents: search-index and timeline, by result name.
		for _, w := range []string{"widgets/search-index.json", "widgets/default/search-index.json", "widgets/timeline.json"} {
			ourItems := itemsByName(t, jsonAny(t, snap, w))
			refItems := itemsByName(t, refJSONAny(t, w))
			doc := "search"
			if w == "widgets/timeline.json" {
				doc = "timeline"
			}
			for name, rm := range refItems {
				om, ok := ourItems[name]
				if !ok {
					t.Errorf("%s: the reference's item for %q missing in ours (ours: %v)", w, name, sortedKeysAny(ourItems))
					continue
				}
				assertKeyCoverage(t, doc, om, rm)
			}
			for name := range ourItems {
				if _, ok := refItems[name]; !ok {
					t.Errorf("%s: ours carries an item for %q the reference lacks", w, name)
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
			assertKeyCoverage(t, "envgroup", ours, refG)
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
			assertKeyCoverage(t, "result", ours, ref)
			ourTestCase, _ := ours["testCase"].(map[string]any)
			refTestCase, _ := ref["testCase"].(map[string]any)
			assertKeyCoverage(t, "result.testCase", ourTestCase, refTestCase)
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
	if doc := undocumentedExtras(extra); doc != "" {
		t.Errorf("result %q carries undocumented extra keys %s", name, doc)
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
	// historyId: a key of OURS the 3.34.1 release does not write (its result
	// docs carry testCaseHash/parametersHash/retryHash instead; the 3.16.0
	// CLI's md5(historyId).md5(parameters) rewrite is gone) — listed through
	// resultExtraKeys as conformanceLacking["ours.result.historyId"].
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
	// The stage groups (openspec add-allure2-container-ingest, design §9
	// PARITY): the fixtures a container carries — names, statuses and order
	// equal the reference's, durations where the reference carries them
	// (a stop-less fixture's absent duration is the recorded lack).
	stagesConform(t, name, "setup", ours["setup"], ref["setup"])
	stagesConform(t, name, "teardown", ours["teardown"], ref["teardown"])
}

// stagesConform compares one stage group (setup/teardown) with the
// reference's: the same entries in the same order by name and status, a
// duration equal where the reference carries one, and the nested steps
// conforming. The node SHAPE differs by the standing stage-node-shape
// deviation (ours is the step node); a reference duration ours does not
// carry is the recorded conformanceLacking entry (the stop-less fixture:
// the step-timing law's honest unknown against the CLI's 0).
func stagesConform(t *testing.T, name, group string, ours, ref any) {
	t.Helper()
	lo, _ := ours.([]any)
	lr, _ := ref.([]any)
	if len(lo) != len(lr) {
		t.Errorf("result %q %s = %d entries, want %d (the reference's: %v)", name, group, len(lo), len(lr), ref)
		return
	}
	for i := range lr {
		mo, _ := lo[i].(map[string]any)
		mr, _ := lr[i].(map[string]any)
		if mo == nil || mr == nil {
			t.Errorf("result %q %s[%d] is not an object", name, group, i)
			continue
		}
		if mo["name"] != mr["name"] || mo["status"] != mr["status"] {
			t.Errorf("result %q %s[%d] = %v/%v, want %v/%v", name, group, i, mo["name"], mo["status"], mr["name"], mr["status"])
			continue
		}
		if rv, ok := mr["duration"]; ok {
			if ov, present := mo["duration"]; !present {
				if _, listed := conformanceLacking["result."+group+"[].duration"]; !listed || asInt(rv) != 0 {
					t.Errorf("result %q %s[%d] (%v) carries no duration where the reference's = %v — the lack is not listed in conformanceLacking", name, group, i, mr["name"], rv)
				}
			} else if asInt(ov) != asInt(rv) {
				t.Errorf("result %q %s[%d] (%v) duration = %v, want %v", name, group, i, mr["name"], ov, rv)
			}
		}
		stepsConform(t, name+"/"+group+"/"+fmt.Sprint(mr["name"]), mo["steps"], mr["steps"])
	}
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

// resultExtraKeys maps a result detail's extra keys (present in ours,
// absent from the reference) to their deviation entries.
var resultExtraKeys = map[string]string{
	"testorama": "testorama-block",
	"historyId": "history-id",
}

// undocumentedExtras lists the extra keys no deviation entry names.
func undocumentedExtras(extra map[string]bool) string {
	var out []string
	for k := range extra {
		if _, ok := resultExtraKeys[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

// The keys of ours the reference does not carry, per document, with their
// deviation entries (the other direction of conformanceLacking).
func init() {
	for k, v := range resultExtraKeys {
		conformanceLacking["ours.result."+k] = conformanceDeviations[v]
	}
}

// assertKeyCoverage is P7's mechanical half: every key of the reference
// document that ours lacks must be listed (conformanceLacking), and every
// key both carry whose value is a scalar (a counter, flag, hash or name)
// must be equal unless listed (conformanceDiffers). Composite values are
// compared by the structural comparators above.
func assertKeyCoverage(t *testing.T, doc string, ours, ref map[string]any) {
	t.Helper()
	for k, rv := range ref {
		ov, ok := ours[k]
		if !ok {
			if _, listed := conformanceLacking[doc+"."+k]; !listed {
				t.Errorf("%s: the reference's key %q (= %v) is lacking in ours and not listed in conformanceLacking", doc, k, rv)
			}
			continue
		}
		if !isJSONScalar(rv) || !isJSONScalar(ov) {
			continue
		}
		if fmt.Sprint(rv) != fmt.Sprint(ov) {
			if _, listed := conformanceDiffers[doc+"."+k]; !listed {
				t.Errorf("%s.%s = %v, the reference's %v — the values differ and the key is not listed in conformanceDiffers", doc, k, ov, rv)
			}
		}
	}
	// The other direction: a key of ours the reference lacks must be a
	// listed deviation too.
	for k := range ours {
		if _, ok := ref[k]; !ok {
			if _, listed := conformanceLacking["ours."+doc+"."+k]; !listed {
				t.Errorf("%s: ours carries the key %q the reference lacks, unlisted", doc, k)
			}
		}
	}
}

func isJSONScalar(v any) bool {
	switch v.(type) {
	case nil, bool, string, float64:
		return true
	}
	return false
}

// groupList returns a tree's group nodes.
func groupList(t *testing.T, tree map[string]any) []map[string]any {
	t.Helper()
	byID, _ := tree["groupsById"].(map[string]any)
	var out []map[string]any
	for _, g := range byID {
		m, _ := g.(map[string]any)
		if m != nil {
			out = append(out, m)
		}
	}
	return out
}

// leafSetKey names a group by the sorted leaf NAMES it holds.
func leafSetKey(t *testing.T, tree map[string]any, g map[string]any) string {
	t.Helper()
	leavesByName := leavesByName(t, tree)
	var names []string
	ids, _ := g["leaves"].([]any)
	for _, id := range ids {
		if l := leavesByName[fmt.Sprint(id)]; l != nil {
			names = append(names, fmt.Sprint(l["name"]))
		}
	}
	sort.Strings(names)
	return strings.Join(names, "\x00")
}

// groupsByLeafSet indexes a tree's groups by the set of leaf names they hold.
func groupsByLeafSet(t *testing.T, tree map[string]any) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, g := range groupList(t, tree) {
		out[leafSetKey(t, tree, g)] = g
	}
	return out
}

func jsonAny(t *testing.T, snap *reports.Snapshot, p string) any {
	t.Helper()
	data, err := snap.Data(p)
	if err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	return decodeAny(t, p, data)
}

func refJSONAny(t *testing.T, rel string) any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", "reference", rel)) //nolint:gosec // G304: the test's own committed reference joined with a constant relative name (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("read reference %s: %v (regenerate: the matching allure CLI over the frozen corpus)", rel, err)
	}
	return decodeAny(t, rel, raw)
}

func decodeAny(t *testing.T, where string, raw []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("parse %s: %v", where, err)
	}
	return v
}

func compact(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// refSlices reads a pie chart's slices as (status, count) pairs; snap nil
// reads the reference's file.
func refSlices(t *testing.T, snap *reports.Snapshot, w string) [][2]any {
	t.Helper()
	var doc any
	if snap == nil {
		doc = refJSONAny(t, w)
	} else {
		doc = jsonAny(t, snap, w)
	}
	m, _ := doc.(map[string]any)
	var out [][2]any
	for _, s := range toList(m["slices"]) {
		sm, _ := s.(map[string]any)
		out = append(out, [2]any{sm["status"], sm["count"]})
	}
	return out
}

func toList(v any) []any {
	l, _ := v.([]any)
	return l
}

// resultNames maps a nav list of result ids to the results' names through
// the snapshot (snap) or the reference's test-results index (snap nil).
func resultNames(t *testing.T, snap *reports.Snapshot, nav any) []string {
	t.Helper()
	var byID map[string]any
	if snap != nil {
		byID, _ = jsonMap(t, snap, "test-results.json")["byId"].(map[string]any)
	} else {
		byID, _ = refJSON(t, "test-results.json")["byId"].(map[string]any)
	}
	var out []string
	for _, id := range toList(nav) {
		m, _ := byID[fmt.Sprint(id)].(map[string]any)
		out = append(out, fmt.Sprint(m["name"]))
	}
	return out
}

func byName(t *testing.T, byID map[string]any) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, v := range byID {
		m, _ := v.(map[string]any)
		if m != nil {
			out[fmt.Sprint(m["name"])] = m
		}
	}
	return out
}

// itemsByName indexes an array of documents by their result name (search
// documents and timeline items carry `name`).
func itemsByName(t *testing.T, doc any) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, v := range toList(doc) {
		m, _ := v.(map[string]any)
		if m != nil {
			out[fmt.Sprint(m["name"])] = m
		}
	}
	return out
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
