package reports_test

// containers_test.go — the report's container pins (openspec
// add-allure2-container-ingest, design §11: P10 to P13 with their named
// mutants M14 to M20; the corpus leg reads the committed parity sample
// testdata/conformance/allure-pytest against reference/, and the two-result
// shared-fixture cell is M20's ground, never the corpus).

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
)

// containerFiles loads the committed directory (internal/ingest/testdata/
// allure2-container) in list order.
func containerFiles(t *testing.T) []ingest.FileInput {
	t.Helper()
	dir := filepath.Join("..", "ingest", "testdata", "allure2-container")
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []ingest.FileInput
	for _, e := range ents {
		if e.IsDir() || strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // G304: the test's own committed directory joined with an entry ReadDir listed from it
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, ingest.FileInput{Name: e.Name(), Content: b})
	}
	return out
}

// ingestFiles seeds one live run from the given files and answers its id.
func ingestFiles(t *testing.T, e *rEnv, project, ref string, live bool, files []ingest.FileInput) string {
	t.Helper()
	res, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{Project: project, ExternalRef: ref, Live: live, Files: files})
	if aerr != nil {
		t.Fatalf("ingest %s: %d %s", ref, aerr.Status, aerr.Message)
	}
	return res.TestRunID
}

// docOf answers a result's document by result name (a fresh build).
func docOf(t *testing.T, snap *reports.Snapshot, name string) map[string]any {
	t.Helper()
	for i := range snap.Results {
		if snap.Results[i].Name == name {
			raw, err := snap.Data("data/test-results/" + snap.Results[i].ID + ".json")
			if err != nil {
				t.Fatalf("document of %s: %v", name, err)
			}
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatalf("parse document of %s: %v", name, err)
			}
			return m
		}
	}
	t.Fatalf("no result named %q in the run", name)
	return nil
}

func group(doc map[string]any, key string) []map[string]any {
	raw, _ := doc[key].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, r := range raw {
		if m, ok := r.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func names(group []map[string]any) []string {
	out := make([]string, 0, len(group))
	for _, n := range group {
		s, _ := n["name"].(string)
		out = append(out, s)
	}
	return out
}

// childKinds answers a node's children as "kind:name".
func childKinds(node map[string]any) []string {
	raw, _ := node["steps"].([]any)
	out := make([]string, 0, len(raw))
	for _, c := range raw {
		m, _ := c.(map[string]any)
		kind, _ := m["type"].(string)
		n, _ := m["name"].(string)
		if kind == "attachment" {
			if link, ok := m["link"].(map[string]any); ok {
				n, _ = link["name"].(string)
			}
		}
		out = append(out, kind+":"+n)
	}
	return out
}

func has(key string, node map[string]any) bool {
	_, ok := node[key]
	return ok
}

// TestP10DocumentOfTheContainerFedTest: the document of
// test_container_fixtures — setup = [login session: passed, 90, [open
// browser 45], session.log], teardown = [logout session: passed, 85,
// [close browser 40], teardown.log]; the result's start 2000, stop 2500,
// duration 500; attachments[] empty and the body fold free of both; a
// decoy's groups empty. M14 (the merge removed) and M15 (the fixture
// attachment folded into the body or listed top-level) red here.
func TestP10DocumentOfTheContainerFedTest(t *testing.T) {
	e := newReportEnv(t)
	snap := e.build(ingestFiles(t, e, "p10", "p10#1", false, containerFiles(t)))
	doc := docOf(t, snap, "test_container_fixtures")
	setup, teardown := group(doc, "setup"), group(doc, "teardown")
	if n := names(setup); len(n) != 1 || n[0] != "login session" {
		t.Fatalf("setup = %v, want [login session]", n)
	}
	if n := names(teardown); len(n) != 1 || n[0] != "logout session" {
		t.Fatalf("teardown = %v, want [logout session]", n)
	}
	if s := setup[0]; s["status"] != "passed" || asInt(s["duration"]) != 90 || strings.Join(childKinds(s), ",") != "step:open browser,attachment:session.log" {
		t.Errorf("the before node = status %v duration %v children %v", s["status"], s["duration"], childKinds(s))
	} else if open := s["steps"].([]any)[0].(map[string]any); open["status"] != "passed" || asInt(open["duration"]) != 45 {
		t.Errorf("the fixture's step = %v", open)
	}
	if a := teardown[0]; a["status"] != "passed" || asInt(a["duration"]) != 85 || strings.Join(childKinds(a), ",") != "step:close browser,attachment:teardown.log" {
		t.Errorf("the after node = status %v duration %v children %v", a["status"], a["duration"], childKinds(a))
	}
	// The result is untouched: its own timing and body.
	for k, want := range map[string]int64{"start": 2000, "stop": 2500, "duration": 500} {
		if asInt(doc[k]) != want {
			t.Errorf("%s = %v, want %d (the result file's own)", k, doc[k], want)
		}
	}
	if doc["status"] != "passed" {
		t.Errorf("status = %v, want passed", doc["status"])
	}
	if atts, _ := doc["attachments"].([]any); len(atts) != 0 {
		t.Errorf("top-level attachments = %v, want [] (the fixture's alone)", atts)
	}
	steps := fmt.Sprint(doc["steps"])
	if strings.Contains(steps, "attachment") || !strings.Contains(steps, "place order") {
		t.Errorf("the body fold = %s, want the body step alone", steps)
	}
	for _, decoy := range []string{"test_decoy_named_like_the_child", "test_decoy_uuid_like_the_container", "test_decoy_uuid_like_the_container_filename"} {
		d := docOf(t, snap, decoy)
		if len(group(d, "setup")) != 0 || len(group(d, "teardown")) != 0 {
			t.Errorf("decoy %s carries fixtures", decoy)
		}
	}
}

// TestP11TheOrderRule: two containers and a carrier stage interleave by
// start — the oracle's afters shape (a container landing LAST carrying
// the earlier afters): Set up lists 1800 (the carrier's own), 1850, 1900;
// Tear down lists the carrier's own, then 343, 343 (ties keep document
// order), then 463. M16 (file order: the afters inverted) reds here.
func TestP11TheOrderRule(t *testing.T) {
	e := newReportEnv(t)
	files := []ingest.FileInput{
		// The oracle's shape in relative ms: the result 1000 to 2000; the
		// carrier's own before at 1800 and after at 2001; container A
		// (landing FIRST) carries the LATEST after (2063); container B the
		// earlier two (2010, 2010 — a tie keeping document order).
		{Name: "r-result.json", Content: []byte(`{"uuid":"u-order","name":"test_order","status":"passed","start":1000,"stop":2000,
			"steps":{"testStage":[{"name":"body","status":"passed"}],
			         "beforeStages":[{"name":"carrier before","status":"passed","start":1800,"stop":1850}],
			         "afterStages":[{"name":"carrier after","status":"passed","start":2001,"stop":2010}]}}`)},
		{Name: "a-container.json", Content: []byte(`{"uuid":"c-a","children":["u-order"],
			"befores":[{"name":"a before","status":"passed","start":1900,"stop":1950}],
			"afters":[{"name":"a after","status":"passed","start":2063,"stop":2070}]}`)},
		{Name: "b-container.json", Content: []byte(`{"uuid":"c-b","children":["u-order"],
			"befores":[{"name":"b before","status":"passed","start":1850,"stop":1860}],
			"afters":[{"name":"b after one","status":"passed","start":2010,"stop":2010},{"name":"b after two","status":"passed","start":2010,"stop":2011}]}`)},
	}
	snap := e.build(ingestFiles(t, e, "p11", "p11#1", false, files))
	doc := docOf(t, snap, "test_order")
	if got := names(group(doc, "setup")); strings.Join(got, ",") != "carrier before,b before,a before" {
		t.Errorf("setup order = %v, want carrier before (1800), b before (1850), a before (1900)", got)
	}
	if got := names(group(doc, "teardown")); strings.Join(got, ",") != "carrier after,b after one,b after two,a after" {
		t.Errorf("teardown order = %v, want carrier after (2001), b after one, b after two (2010, 2010), a after (2063)", got)
	}
	// An untimed entry keeps its document place: listed first in its
	// container, it stays ahead of its timed sibling.
	files2 := []ingest.FileInput{
		{Name: "u-result.json", Content: []byte(`{"uuid":"u-untimed","name":"test_untimed","status":"passed","start":1000,"stop":2000,"steps":[]}`)},
		{Name: "u-container.json", Content: []byte(`{"uuid":"c-u","children":["u-untimed"],
			"befores":[{"name":"untimed first"},{"name":"timed second","status":"passed","start":900,"stop":950}],"afters":[]}`)},
	}
	snap = e.build(ingestFiles(t, e, "p11", "p11#2", false, files2))
	if got := names(group(docOf(t, snap, "test_untimed"), "setup")); strings.Join(got, ",") != "untimed first,timed second" {
		t.Errorf("setup order with an untimed entry = %v, want the document's", got)
	}
}

// TestP12StatusAndError: a fixture `failed` with statusDetails renders
// status `failed` and the message on its node (statusDetails and error
// alike); an absent status renders `unknown`; a stop-less fixture has no
// `duration` key; the test's status is the result file's. M17
// (statusDetails or error dropped) and M18 (an absent status rendered
// empty) red here.
func TestP12StatusAndError(t *testing.T) {
	e := newReportEnv(t)
	files := []ingest.FileInput{
		{Name: "s-result.json", Content: []byte(`{"uuid":"u-status","name":"test_status","status":"passed","message":"","start":1000,"stop":2000,"steps":[]}`)},
		{Name: "s-container.json", Content: []byte(`{"uuid":"c-s","children":["u-status"],
			"befores":[{"name":"broken login","status":"failed","statusDetails":{"message":"session expired","trace":"Traceback: login"},"start":900,"stop":990},
			           {"name":"legacy hook"},
			           {"name":"stopless","status":"passed","start":995}],
			"afters":[{"name":"weird","status":"nonsense"}]}`)},
	}
	snap := e.build(ingestFiles(t, e, "p12", "p12#1", false, files))
	doc := docOf(t, snap, "test_status")
	setup, teardown := group(doc, "setup"), group(doc, "teardown")
	if len(setup) != 3 || len(teardown) != 1 {
		t.Fatalf("setup %v teardown %v", names(setup), names(teardown))
	}
	failed := setup[0]
	if failed["status"] != "failed" {
		t.Errorf("the failed fixture's status = %v", failed["status"])
	}
	if sd, _ := failed["statusDetails"].(map[string]any); sd == nil || sd["message"] != "session expired" || sd["trace"] != "Traceback: login" {
		t.Errorf("statusDetails = %v", failed["statusDetails"])
	}
	if er, _ := failed["error"].(map[string]any); er == nil || er["message"] != "session expired" || er["trace"] != "Traceback: login" {
		t.Errorf("error = %v", failed["error"])
	}
	if asInt(failed["duration"]) != 90 {
		t.Errorf("the failed fixture's duration = %v, want 90", failed["duration"])
	}
	if legacy := setup[1]; legacy["status"] != "unknown" || has("duration", legacy) || has("statusDetails", legacy) || has("error", legacy) {
		t.Errorf("the status-less, time-less fixture = %v, want status unknown and no duration/statusDetails/error keys", legacy)
	}
	if sl := setup[2]; sl["status"] != "passed" || has("duration", sl) || asInt(sl["start"]) != 995 {
		t.Errorf("the stop-less fixture = %v, want passed, start 995 and no duration key", sl)
	}
	if weird := teardown[0]; weird["status"] != "unknown" {
		t.Errorf("an unrecognized status renders %v, want unknown", weird["status"])
	}
	if doc["status"] != "passed" || asInt(doc["duration"]) != 1000 {
		t.Errorf("the result = %v/%v, want passed/1000 (the file's own)", doc["status"], doc["duration"])
	}
	if er, _ := doc["error"].(map[string]any); len(er) != 0 {
		t.Errorf("the result's error = %v, want none (the fixture's message never becomes the test's)", doc["error"])
	}
}

// TestP13CorpusParityAndTheSharedCensus: the committed corpus's passed
// test — setup and teardown equal the reference's by name, status and
// order (2 and 3 entries; durations 1, 6, 0 where the reference has
// them); the failed test's groups empty (M19: `children` ignored, the
// `region` fixture appears on the failed test); the deviation lists name
// the two differences; and a two-result cell sharing ONE container
// (children [u1, u2], one before with a fixed window): the second
// result's node carries `shared: true`, the owner's does not (M20: the
// census skipping container rows).
func TestP13CorpusParityAndTheSharedCensus(t *testing.T) {
	e := newReportEnv(t)
	snap := ingestCorpus(t, e, "p13", "corpus-run", filepath.Join("testdata", "conformance", "allure-pytest"))
	ref := refResultDetailsByName(t)
	passed := docOf(t, snap, "test_pass_with_steps_and_attachment")
	refPassed := ref["test_pass_with_steps_and_attachment"]
	if got, want := names(group(passed, "setup")), names(group(refPassed, "setup")); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("the passed test's setup = %v, want the reference's %v", got, want)
	}
	if got, want := names(group(passed, "teardown")), names(group(refPassed, "teardown")); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("the passed test's teardown = %v, want the reference's %v", got, want)
	}
	wantDur := []int64{1, 6}
	for i, n := range group(passed, "setup") {
		if asInt(n["duration"]) != wantDur[i] {
			t.Errorf("setup[%d] duration = %v, want %d", i, n["duration"], wantDur[i])
		}
	}
	td := group(passed, "teardown")
	if asInt(td[0]["duration"]) != 0 || has("duration", td[1]) || has("duration", td[2]) {
		t.Errorf("teardown durations = %v %v %v, want 0, none, none (the stop-less afters)", td[0]["duration"], td[1]["duration"], td[2]["duration"])
	}
	if td[1]["status"] != "unknown" || td[2]["status"] != "unknown" {
		t.Errorf("the status-less afters render %v/%v, want unknown", td[1]["status"], td[2]["status"])
	}
	failed := docOf(t, snap, "test_fail_with_error[eu]")
	if len(group(failed, "setup")) != 0 || len(group(failed, "teardown")) != 0 {
		t.Errorf("the failed test carries fixtures (the children-less `region` container attached): %v %v", failed["setup"], failed["teardown"])
	}
	// The recorded differences.
	if _, ok := conformanceDeviations["stage-node-shape"]; !ok {
		t.Error("stage-node-shape is not recorded")
	}
	if _, ok := conformanceLacking["result.teardown[].duration"]; !ok {
		t.Error("the stop-less fixture's absent duration is not recorded in conformanceLacking")
	}
	// The pass result's own timing excludes the fixtures (design §9).
	if asInt(passed["duration"]) != 3 {
		t.Errorf("the passed test's duration = %v, want 3 (its file's own)", passed["duration"])
	}

	// The two-result cell: ONE container, two children, one fixed window.
	files := []ingest.FileInput{
		{Name: "o1-result.json", Content: []byte(`{"uuid":"u1","name":"test_shared_owner","status":"passed","start":1000,"stop":1500,"steps":[]}`)},
		{Name: "o2-result.json", Content: []byte(`{"uuid":"u2","name":"test_shared_child","status":"passed","start":2000,"stop":2500,"steps":[]}`)},
		{Name: "shared-container.json", Content: []byte(`{"uuid":"c-shared","children":["u1","u2"],
			"befores":[{"name":"session fixture","status":"passed","start":900,"stop":950}],"afters":[]}`)},
	}
	snap = e.build(ingestFiles(t, e, "p13", "shared-run", false, files))
	owner := group(docOf(t, snap, "test_shared_owner"), "setup")
	child := group(docOf(t, snap, "test_shared_child"), "setup")
	if len(owner) != 1 || len(child) != 1 {
		t.Fatalf("setup groups = %d/%d, want one fixture each", len(owner), len(child))
	}
	if owner[0]["shared"] == true {
		t.Errorf("the owner's node is marked shared: %v", owner[0])
	}
	if child[0]["shared"] != true {
		t.Errorf("the second result's node carries no shared mark: %v", child[0])
	}
}
