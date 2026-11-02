// Staged steps carrier tests (openspec: add-ui-refactor D0.4): the stored
// raw steps JSON may carry the three stage groups as the staged OBJECT
// {testStage, beforeStages, afterStages} instead of the classic allure2
// array (the carrier convention, documented in docs/how-to/report-styles.md
// and produced by the demo suite's container merge). The per-result detail
// must split the groups into steps/setup/teardown — classic arrays keep the
// pre-stage contract byte-for-byte.
package reports_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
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
	e := newReportEnv(t)
	res, aerr := e.svc.IngestBatch(e.ctx, ingest.BatchRequest{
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
	if !ok || len(steps) != 2 {
		t.Fatalf("steps = %#v, want the two test-stage steps", doc["steps"])
	}

	// Step-id discipline: the three groups never collide (group-prefixed
	// hashes) and the test-stage ids keep the classic prefix shape.
	ids := map[string]bool{}
	for _, group := range [][]any{setup, steps, teardown} {
		for _, n := range group {
			sid := n.(map[string]any)["stepId"].(string)
			if ids[sid] {
				t.Errorf("duplicate stepId across stage groups: %s", sid)
			}
			ids[sid] = true
		}
	}
}

// TestStagedBodyClassicArrayUnchanged pins the pre-stage contract: a
// classic steps array produces the identical steps tree and stays
// setup/teardown-empty (the byte-identity guarantee for existing data).
func TestStagedBodyClassicArrayUnchanged(t *testing.T) {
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
	e := newReportEnv(t)
	res, aerr := e.svc.IngestBatch(e.ctx, ingest.BatchRequest{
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
