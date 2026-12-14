// Staged steps carrier tests (openspec: add-ui-refactor D0.4): the stored
// raw steps JSON may carry the three stage groups as the staged OBJECT
// {testStage, beforeStages, afterStages} instead of the classic allure2
// array (the carrier convention, documented in docs/guides/testruns/
// and produced by the demo suite's container merge). The per-result detail
// must split the groups into steps/setup/teardown — classic arrays keep the
// pre-stage contract byte-for-byte.
package reports_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
)

// stagedFiles is a one-result allure2 batch whose result file carries the
// staged steps object: a setup stage with a step + an attachment, a test
// stage with two steps, and a teardown stage with one step. The stage
// attachments ride the result-level attachments array (the model layer's
// only attachment concept).
func stagedFiles() []ingest.FileInput {
	staged := `{
  "testStage": [
    {"name": "open dashboard", "status": "passed"},
    {"name": "assert widgets", "status": "passed"}
  ],
  "beforeStages": [
    {"name": "session_rng", "status": "passed",
     "steps": [{"name": "seed rng", "status": "passed"}],
     "attachments": [{"name": "env-dump.txt", "source": "env-dump-attachment.txt", "type": "text/plain"}]}
  ],
  "afterStages": [
    {"name": "teardown_logs", "status": "passed",
     "steps": [{"name": "collect logs", "status": "passed"}]}
  ]
}`
	res := `{` +
		`"uuid":"staged-1","historyId":"h-staged","name":"staged demo test","fullName":"demo#staged",` +
		`"status":"passed","stage":"finished","start":1000,"stop":2000,` +
		`"labels":[{"name":"suite","value":"Staged"}],` +
		`"attachments":[{"name":"env-dump.txt","source":"env-dump-attachment.txt","type":"text/plain"}],` +
		`"steps":` + staged + `}`
	return []ingest.FileInput{
		{Name: "staged-result.json", Content: []byte(res)},
		{Name: "env-dump-attachment.txt", Content: []byte("platform=linux\n")},
	}
}

func TestStagedBodySplitsStageGroups(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "p", ExternalRef: "staged-run", Files: stagedFiles()})
	if aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	snap := e.build(res.TestRunID)
	if len(snap.Latest) != 1 {
		t.Fatalf("staged fixture: %d latest results, want 1", len(snap.Latest))
	}
	data, err := snap.Data("data/test-results/" + snap.Latest[0].ID + ".json")
	if err != nil {
		t.Fatalf("per-result doc: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode doc: %v", err)
	}

	setup, ok := doc["setup"].([]any)
	if !ok || len(setup) != 1 {
		t.Fatalf("setup = %#v, want one stage", doc["setup"])
	}
	st := setup[0].(map[string]any)
	if st["name"] != "session_rng" {
		t.Errorf("setup stage name = %v, want session_rng", st["name"])
	}
	stageSteps := st["steps"].([]any)
	if len(stageSteps) != 2 { // seeded step + attachment child
		t.Fatalf("setup stage children = %d, want step + attachment child", len(stageSteps))
	}
	if got := stageSteps[0].(map[string]any)["name"]; got != "seed rng" {
		t.Errorf("setup step name = %v, want 'seed rng'", got)
	}
	attChild := stageSteps[1].(map[string]any)
	if attChild["type"] != "attachment" {
		t.Errorf("setup attachment child type = %v, want attachment", attChild["type"])
	}
	if link := attChild["link"].(map[string]any); link["name"] != "env-dump.txt" {
		t.Errorf("setup attachment child = %v, want env-dump.txt", link["name"])
	}

	teardown, ok := doc["teardown"].([]any)
	if !ok || len(teardown) != 1 || teardown[0].(map[string]any)["name"] != "teardown_logs" {
		t.Fatalf("teardown = %#v, want the teardown_logs stage", doc["teardown"])
	}

	steps, ok := doc["steps"].([]any)
	if !ok || len(steps) != 3 { // two test-stage steps + the folded result attachment (CLI parity)
		t.Fatalf("steps = %#v, want the two test-stage steps + the folded attachment", doc["steps"])
	}
	if steps[2].(map[string]any)["type"] != "attachment" {
		t.Errorf("folded tail node = %#v, want the attachment node", steps[2])
	}

	// Step-id discipline: the three groups never collide (group-prefixed
	// hashes) and the test-stage ids keep the classic prefix shape. The
	// folded attachment node has no stepId (it is a link, not a step).
	ids := map[string]bool{}
	for _, group := range [][]any{setup, steps[:2], teardown} {
		for _, n := range group {
			sid := n.(map[string]any)["stepId"].(string)
			if ids[sid] {
				t.Errorf("duplicate stepId across stage groups: %s", sid)
			}
			ids[sid] = true
		}
	}
}

// TestSharedStageMarking pins fix-report-steps' shared-fixture detection:
// a session/class fixture's stage window re-listed VERBATIM by ≥2
// DISTINCT results of the run AND lying entirely outside a result's
// own window is marked `shared: true` on the doc's stage node (the UI
// fades it) — EXCEPT the window's OWNER (fix round): the earliest-
// starting witness for a before window (the run's first test, whose
// own setup ends just before its start — the real data's
// fleet_session [702,703] vs result-start 705), the latest-stopping
// witness for an after window (the last test). The cross-result
// identity is the honest discriminator — a naive window-outside
// comparison over-marks function-scoped fixtures, whose windows sit
// ADJACENT to the result window (setup ends ms before the result's
// start, teardown ms after its stop) in real allure-pytest output.
func TestSharedStageMarking(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)

	// Three results sharing ONE class fixture window (before
	// [1000,1100], after [3000,3100] — the classic pytest shape: setup
	// just before the first test, teardown after the last; shared-a's
	// start 1102 sits 2ms after the setup's stop, exactly the real
	// data's adjacency), plus a per-result fresh fixture inside each
	// window (function scope) and an untimed stage (never marked — no
	// window, no claim).
	mk := func(uuid string, start, stop int) string {
		return `{"uuid":"` + uuid + `","historyId":"h-` + uuid + `","testCaseId":"tc-` + uuid + `",` +
			`"name":"` + uuid + `","fullName":"demo#` + uuid + `","status":"passed","stage":"finished",` +
			`"start":` + itoa(start) + `,"stop":` + itoa(stop) + `,` +
			`"labels":[{"name":"suite","value":"Staged"}],` +
			`"steps":{"testStage":[],` +
			`"beforeStages":[` +
			`{"name":"class_fixture","status":"passed","start":1000,"stop":1100,"steps":[{"name":"mount","status":"passed"}]},` +
			`{"name":"fresh_env","status":"passed","start":` + itoa(start-10) + `,"stop":` + itoa(start-5) + `,"steps":[{"name":"ctx","status":"passed"}]},` +
			`{"name":"untimed_fixture","status":"passed","steps":[{"name":"no clock","status":"passed"}]}` +
			`],` +
			`"afterStages":[` +
			`{"name":"class_fixture::1","status":"passed","start":3000,"stop":3100,"steps":[{"name":"unmount","status":"passed"}]}` +
			`]}}`
	}
	files := []ingest.FileInput{
		{Name: "shared-a-result.json", Content: []byte(mk("shared-a", 1102, 1202))},
		{Name: "shared-b-result.json", Content: []byte(mk("shared-b", 1400, 1500))},
		{Name: "shared-c-result.json", Content: []byte(mk("shared-c", 1600, 1700))},
	}
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "p", ExternalRef: "shared-run", Files: files})
	if aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	snap := e.build(res.TestRunID)
	if len(snap.Latest) != 3 {
		t.Fatalf("shared fixture: %d latest results, want 3", len(snap.Latest))
	}
	// the owner map (fix round): shared-a OWNS the before window
	// (earliest start — its setup ended 2ms before its own test),
	// shared-c OWNS the after window (latest stop); the middle result
	// fades both.
	wantShared := map[string]map[string]bool{
		"shared-a": {"class_fixture": false, "class_fixture::1": true, "fresh_env": false},
		"shared-b": {"class_fixture": true, "class_fixture::1": true, "fresh_env": false},
		"shared-c": {"class_fixture": true, "class_fixture::1": false, "fresh_env": false},
	}
	for _, r := range snap.Latest {
		data, err := snap.Data("data/test-results/" + r.ID + ".json")
		if err != nil {
			t.Fatalf("per-result doc: %v", err)
		}
		var doc struct {
			Setup    []map[string]any `json:"setup"`
			Teardown []map[string]any `json:"teardown"`
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("decode doc: %v", err)
		}
		byName := func(list []map[string]any, name string) map[string]any {
			for _, s := range list {
				if s["name"] == name {
					return s
				}
			}
			t.Fatalf("%s: no stage %q in %#v", r.Name, name, list)
			return nil
		}
		// the class fixture fades for the NON-OWNERS only (window
		// re-listed by all 3, before every result's start — but the
		// earliest-starting witness RAN it)
		if v, has := byName(doc.Setup, "class_fixture")["shared"]; has || v == true {
			if !wantShared[r.Name]["class_fixture"] {
				t.Errorf("%s: class_fixture.shared = %v, want ABSENT (earliest-start witness owns the before window — it ran the setup)", r.Name, v)
			}
		} else if wantShared[r.Name]["class_fixture"] {
			t.Errorf("%s: class_fixture.shared missing, want true (one-time window [1000,1100] re-listed by 3 results, this result is not the owner)", r.Name)
		}
		// the fresh fixture (its OWN window per result, adjacent but
		// unique) is NOT shared
		if _, has := byName(doc.Setup, "fresh_env")["shared"]; has {
			t.Errorf("%s: fresh_env wrongly marked shared (function-scoped window is unique per result)", r.Name)
		}
		// the untimed stage is never marked
		if _, has := byName(doc.Setup, "untimed_fixture")["shared"]; has {
			t.Errorf("%s: untimed_fixture wrongly marked shared (no window, no claim)", r.Name)
		}
		// the class teardown (one-time window [3000,3100], after every
		// result's stop) fades for everyone EXCEPT the latest-stopping
		// witness — the symmetric owner case
		if v, has := byName(doc.Teardown, "class_fixture::1")["shared"]; has || v == true {
			if !wantShared[r.Name]["class_fixture::1"] {
				t.Errorf("%s: class_fixture::1.shared = %v, want ABSENT (latest-stop witness owns the after window — it ran the teardown)", r.Name, v)
			}
		} else if wantShared[r.Name]["class_fixture::1"] {
			t.Errorf("%s: class_fixture::1.shared missing, want true (teardown window [3000,3100] lies after this result, which is not the owner)", r.Name)
		}
	}

	// The per-result snapshot (the doc the UI pane actually fetches)
	// keeps the marking: the run-wide index rides along, NOT the
	// single-case subset.
	one := snap.Latest[1].ID
	perRes, err := reports.NewSynthesizer(e.db, e.st).ResultSnapshotFor(e.ctx, "p", res.TestRunID, one)
	if err != nil {
		t.Fatalf("ResultSnapshotFor: %v", err)
	}
	data, err := perRes.Data("data/test-results/" + one + ".json")
	if err != nil {
		t.Fatalf("per-result doc: %v", err)
	}
	var doc struct {
		Setup []map[string]any `json:"setup"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode per-result doc: %v", err)
	}
	for _, s := range doc.Setup {
		if s["name"] == "class_fixture" {
			if v, has := s["shared"]; !has || v != true {
				t.Errorf("per-result doc: class_fixture.shared = %v, want true (the run-wide index must survive the derivation)", v)
			}
			return
		}
	}
	t.Fatalf("per-result doc: class_fixture stage missing")
}

func itoa(n int) string { return strconv.Itoa(n) }

// TestSharedStageMarkingDistinctResults pins the fix round's counting
// rule: the ≥2-witness test counts DISTINCT RESULTS per window, not
// occurrences — ONE result listing the same window twice (a nested
// carrier re-listing its session fixture) is still a single witness
// and never fades.
func TestSharedStageMarkingDistinctResults(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)

	// ONE result whose beforeStages list the same fleet window twice.
	mk := func(uuid string, start, stop int) string {
		stage := `{"name":"fleet_session","status":"passed","start":500,"stop":600,"steps":[]}`
		return `{"uuid":"` + uuid + `","historyId":"h-` + uuid + `","testCaseId":"tc-` + uuid + `",` +
			`"name":"` + uuid + `","fullName":"demo#` + uuid + `","status":"passed","stage":"finished",` +
			`"start":` + itoa(start) + `,"stop":` + itoa(stop) + `,` +
			`"labels":[{"name":"suite","value":"Staged"}],` +
			`"steps":{"testStage":[],"beforeStages":[` + stage + `,` + stage + `],"afterStages":[]}}`
	}
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "p", ExternalRef: "distinct-run", Files: []ingest.FileInput{
			{Name: "solo-result.json", Content: []byte(mk("solo", 700, 800))},
		}})
	if aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	snap := e.build(res.TestRunID)
	if len(snap.Latest) != 1 {
		t.Fatalf("distinct results: %d latest, want 1", len(snap.Latest))
	}
	data, err := snap.Data("data/test-results/" + snap.Latest[0].ID + ".json")
	if err != nil {
		t.Fatalf("per-result doc: %v", err)
	}
	var doc struct {
		Setup []map[string]any `json:"setup"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode doc: %v", err)
	}
	if len(doc.Setup) != 2 {
		t.Fatalf("setup stages: %d, want 2 (both listings render)", len(doc.Setup))
	}
	for i, s := range doc.Setup {
		if _, has := s["shared"]; has {
			t.Errorf("stage %d: wrongly marked shared (one result listing its window twice is ONE witness, not two)", i)
		}
	}
}

// TestSharedStageMarkingNestedTime pins the fix round's timing rule:
// a stage timed via the NESTED time object (the java adapter shape —
// time:{start,stop} with no top-level timestamps) enters the window
// index and fades exactly like the bare top-level shape, while still
// rendering durations (stepTimes carries the nested object onto the
// node). Before the fix such stages rendered durations but never
// faded: the index read only the top-level fields.
func TestSharedStageMarkingNestedTime(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)

	mk := func(uuid string, start, stop int) string {
		return `{"uuid":"` + uuid + `","historyId":"h-` + uuid + `","testCaseId":"tc-` + uuid + `",` +
			`"name":"` + uuid + `","fullName":"demo#` + uuid + `","status":"passed","stage":"finished",` +
			`"start":` + itoa(start) + `,"stop":` + itoa(stop) + `,` +
			`"labels":[{"name":"suite","value":"Staged"}],` +
			`"steps":{"testStage":[],` +
			`"beforeStages":[` +
			`{"name":"suite_setup","status":"passed","time":{"start":100,"stop":200,"duration":100},"steps":[]}` +
			`],"afterStages":[]}}`
	}
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "p", ExternalRef: "nested-time-run", Files: []ingest.FileInput{
			{Name: "nt-a-result.json", Content: []byte(mk("nt-a", 300, 400))}, // earliest start — the OWNER
			{Name: "nt-b-result.json", Content: []byte(mk("nt-b", 500, 600))},
		}})
	if aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	snap := e.build(res.TestRunID)
	if len(snap.Latest) != 2 {
		t.Fatalf("nested time: %d latest, want 2", len(snap.Latest))
	}
	wantShared := map[string]bool{"nt-a": false, "nt-b": true}
	for _, r := range snap.Latest {
		data, err := snap.Data("data/test-results/" + r.ID + ".json")
		if err != nil {
			t.Fatalf("per-result doc: %v", err)
		}
		var doc struct {
			Setup []map[string]any `json:"setup"`
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("decode doc: %v", err)
		}
		if len(doc.Setup) != 1 {
			t.Fatalf("%s: setup stages: %d, want 1", r.Name, len(doc.Setup))
		}
		st := doc.Setup[0]
		// the duration still renders (stepTimes carried the nested time)
		if _, has := st["duration"]; !has {
			t.Errorf("%s: suite_setup lost its duration (nested time must keep rendering)", r.Name)
		}
		_, shared := st["shared"]
		if shared != wantShared[r.Name] {
			t.Errorf("%s: suite_setup.shared = %v, want %v (nested-time window [100,200] re-listed by 2 results; owner exempt)",
				r.Name, shared, wantShared[r.Name])
		}
	}
}

// TestStagedBodyClassicArrayUnchanged pins the pre-stage contract: a
// classic steps array produces the identical steps tree and stays
// setup/teardown-empty (the byte-identity guarantee for existing data).
func TestStagedBodyClassicArrayUnchanged(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("p", "classic-run", "main", false)
	snap := e.build(testRun)
	for _, r := range snap.Latest {
		data, err := snap.Data("data/test-results/" + r.ID + ".json")
		if err != nil {
			t.Fatalf("per-result doc: %v", err)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("decode doc: %v", err)
		}
		if s, ok := doc["setup"].([]any); !ok || len(s) != 0 {
			t.Errorf("classic result %s: setup = %#v, want empty", r.Name, doc["setup"])
		}
		if s, ok := doc["teardown"].([]any); !ok || len(s) != 0 {
			t.Errorf("classic result %s: teardown = %#v, want empty", r.Name, doc["teardown"])
		}
		if !strings.Contains(string(data), `"steps"`) {
			t.Errorf("classic result %s: doc lost the steps key", r.Name)
		}
	}
}

// The filtered-synthesis path must carry the stage groups through ?dims=
// (the awesome style's filtered view renders Set up/Tear down too).
func TestStagedBodySurvivesDimsFilter(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "p", ExternalRef: "staged-run", Files: stagedFiles()})
	if aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	snap := e.build(res.TestRunID)
	dims, derr := reports.ParseDims([]string{"suite=Staged"})
	if derr != nil {
		t.Fatalf("ParseDims: %v", derr)
	}
	filtered := snap.Filtered(dims)
	data, err := filtered.Data("data/test-results/" + snap.Latest[0].ID + ".json")
	if err != nil {
		t.Fatalf("filtered per-result doc: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode doc: %v", err)
	}
	if s, _ := doc["setup"].([]any); len(s) != 1 {
		t.Errorf("filtered setup = %#v, want the one stage", doc["setup"])
	}
}

// stepTimesFiles is a one-result batch whose classic allure2 step array
// exercises every timing shape: a step with the nested allure2 `time`
// object (carrying a nested sub-step with its own), a step with
// top-level start/stop/duration fields, and a timing-less step that must
// gain nothing (the viewers' honest "unknown" stays).
func stepTimesFiles() []ingest.FileInput {
	steps := `[
  {"name":"open app","status":"passed",
   "time":{"start":100,"stop":250,"duration":150},
   "steps":[{"name":"load shell","status":"passed",
             "time":{"start":110,"stop":200,"duration":90}}]},
  {"name":"assert title","status":"passed","start":260,"stop":300,"duration":40},
  {"name":"no timing","status":"passed"}
]`
	res := `{"uuid":"times-1","historyId":"h-times","name":"timed test","fullName":"demo#timed",` +
		`"status":"passed","stage":"finished","start":90,"stop":310,` +
		`"labels":[{"name":"suite","value":"Timed"}],"steps":` + steps + `}`
	return []ingest.FileInput{{Name: "timed-result.json", Content: []byte(res)}}
}

// TestStepTimesCarryThroughSynthesis pins the user-reported fix: step
// timings survive synthesis. The nested `time` object flows through
// verbatim AND its start/stop/duration land top-level (the composed
// detail's stageDuration() sums top-level start/stop; the vendored
// viewer's TrStepInfo formats top-level duration). Nested sub-steps carry
// their own; timing-less steps add no fields.
func TestStepTimesCarryThroughSynthesis(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "p", ExternalRef: "timed-run", Files: stepTimesFiles()})
	if aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	snap := e.build(res.TestRunID)
	data, err := snap.Data("data/test-results/" + snap.Latest[0].ID + ".json")
	if err != nil {
		t.Fatalf("per-result doc: %v", err)
	}
	var doc struct {
		Steps []map[string]any `json:"steps"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode doc: %v", err)
	}
	if len(doc.Steps) != 3 {
		t.Fatalf("steps = %d, want 3", len(doc.Steps))
	}

	// Step 1: nested time object — verbatim AND flattened.
	s1 := doc.Steps[0]
	timeObj, _ := s1["time"].(map[string]any)
	if timeObj == nil || timeObj["start"].(float64) != 100 || timeObj["stop"].(float64) != 250 ||
		timeObj["duration"].(float64) != 150 {
		t.Errorf("step 1 time = %#v, want the raw {start:100, stop:250, duration:150} verbatim", s1["time"])
	}
	if s1["start"].(float64) != 100 || s1["stop"].(float64) != 250 || s1["duration"].(float64) != 150 {
		t.Errorf("step 1 flattened timing = start:%v stop:%v duration:%v, want 100/250/150 top-level",
			s1["start"], s1["stop"], s1["duration"])
	}
	// The nested sub-step carries its own timing.
	sub, _ := s1["steps"].([]any)
	if len(sub) != 1 {
		t.Fatalf("step 1 sub-steps = %d, want 1", len(sub))
	}
	subMap, _ := sub[0].(map[string]any)
	if subMap["start"].(float64) != 110 || subMap["stop"].(float64) != 200 || subMap["duration"].(float64) != 90 {
		t.Errorf("nested step timing = start:%v stop:%v duration:%v, want 110/200/90",
			subMap["start"], subMap["stop"], subMap["duration"])
	}

	// Step 2: top-level fields carried as-is.
	s2 := doc.Steps[1]
	if s2["start"].(float64) != 260 || s2["stop"].(float64) != 300 || s2["duration"].(float64) != 40 {
		t.Errorf("step 2 timing = start:%v stop:%v duration:%v, want 260/300/40", s2["start"], s2["stop"], s2["duration"])
	}

	// Step 3: timing-less — no fabricated fields.
	s3 := doc.Steps[2]
	for _, k := range []string{"time", "start", "stop", "duration"} {
		if _, has := s3[k]; has {
			t.Errorf("timing-less step gained a fabricated %q field", k)
		}
	}
}
