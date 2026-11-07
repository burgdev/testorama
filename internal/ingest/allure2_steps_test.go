// Step-scoped attachment ingestion (user-reported bug): allure-pytest
// attaches inside `with allure.step(...)` blocks, riding the STEP's own
// attachments array nested in steps — those refs used to be silently
// dropped at parse, orphaning the bytes (no attachment row, no viewer
// child, no metric extraction: one bug, three symptoms). These tests pin
// the parse-time walk and the user's exact end-to-end repro.
package ingest

import (
	"context"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// TestParseAllure2StepScopedAttachments pins the walk's contract on the
// classic allure2 step array: every nested step's attachments collected,
// top-level refs FIRST, steps in document order, name+source dedup.
func TestParseAllure2StepScopedAttachments(t *testing.T) {
	raw := []byte(`{
		"uuid": "step-att-1", "historyId": "h1", "testCaseId": "tc1",
		"name": "nested steps attach", "fullName": "F.nested steps attach",
		"status": "passed",
		"steps": [
			{
				"name": "outer", "status": "passed",
				"attachments": [{"name": "s1", "source": "u1-attachment.txt", "type": "text/plain"}],
				"steps": [
					{
						"name": "middle", "status": "passed",
						"attachments": [{"name": "s2", "source": "u2-attachment.txt", "type": "text/plain"}],
						"steps": [
							{
								"name": "inner", "status": "passed",
								"attachments": [{"name": "s3", "source": "u3-attachment.txt", "type": "text/plain"}]
							}
						]
					}
				]
			},
			{
				"name": "second outer", "status": "passed",
				"attachments": [
					{"name": "s4", "source": "u4-attachment.txt", "type": "text/plain"},
					{"name": "s1", "source": "u1-attachment.txt", "type": "text/plain"}
				]
			}
		],
		"attachments": [{"name": "top", "source": "t0-attachment.png", "type": "image/png"}]
	}`)
	r, err := ParseAllure2Result("step-att-result.json", raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := []model.AttachmentInput{
		{Name: "top", Source: "t0-attachment.png", Type: "image/png"},
		{Name: "s1", Source: "u1-attachment.txt", Type: "text/plain"},
		{Name: "s2", Source: "u2-attachment.txt", Type: "text/plain"},
		{Name: "s3", Source: "u3-attachment.txt", Type: "text/plain"},
		{Name: "s4", Source: "u4-attachment.txt", Type: "text/plain"},
	}
	if len(r.Attachments) != len(want) {
		t.Fatalf("attachments = %+v, want %d refs %+v", r.Attachments, len(want), want)
	}
	for i, w := range want {
		if r.Attachments[i] != w {
			t.Errorf("attachments[%d] = %+v, want %+v (order: top-level first, then steps in document order)", i, r.Attachments[i], w)
		}
	}
	// The steps JSON itself passes through verbatim (the viewer renders
	// step attachment children from it).
	if !strings.Contains(string(r.Steps), `"inner"`) {
		t.Errorf("steps JSON must pass through unstripped: %s", r.Steps)
	}
}

// TestParseAllure2TopLevelOnlyAttachmentsUnchanged: results with only
// top-level attachments (the long-standing shape) parse exactly as
// before — refs only, no walk artifacts.
func TestParseAllure2TopLevelOnlyAttachmentsUnchanged(t *testing.T) {
	raw := []byte(`{
		"uuid": "tl-1", "name": "top only", "fullName": "F.top only", "status": "passed",
		"steps": [{"name": "plain step", "status": "passed"}],
		"attachments": [{"name": "log", "source": "a1-attachment.log", "type": "text/plain"}]
	}`)
	r, err := ParseAllure2Result("tl-result.json", raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := []model.AttachmentInput{{Name: "log", Source: "a1-attachment.log", Type: "text/plain"}}
	if len(r.Attachments) != 1 || r.Attachments[0] != want[0] {
		t.Fatalf("attachments = %+v, want %+v", r.Attachments, want)
	}
}

// TestParseAllure2StagedCarrierStepAttachments: the folded steps carrier
// ({"testStage", "beforeStages", "afterStages"} — docs/how-to/report-styles.md)
// rides the same walk: stage-level AND nested step attachments collect,
// stages in execution order (before → test → after).
func TestParseAllure2StagedCarrierStepAttachments(t *testing.T) {
	raw := []byte(`{
		"uuid": "staged-1", "name": "staged carrier", "fullName": "F.staged", "status": "passed",
		"steps": {
			"beforeStages": [
				{"name": "setUp", "status": "passed",
				 "attachments": [{"name": "boot", "source": "b1-attachment.txt", "type": "text/plain"}]}
			],
			"testStage": [
				{"name": "run", "status": "passed",
				 "steps": [{"name": "deep", "status": "passed",
				            "attachments": [{"name": "deep-att", "source": "d1-attachment.txt", "type": "text/plain"}]}]}
			],
			"afterStages": [
				{"name": "tearDown", "status": "passed",
				 "attachments": [{"name": "tear", "source": "z1-attachment.txt", "type": "text/plain"}]}
			]
		}
	}`)
	r, err := ParseAllure2Result("staged-result.json", raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := []string{"boot", "deep-att", "tear"}
	if len(r.Attachments) != len(want) {
		t.Fatalf("attachments = %+v, want %d refs in order %v", r.Attachments, len(want), want)
	}
	for i, name := range want {
		if r.Attachments[i].Name != name {
			t.Errorf("attachments[%d].name = %q, want %q (execution order: before → test → after)", i, r.Attachments[i].Name, name)
		}
	}
}

// TestParseAllure2StepWalkBoundedAndTolerant: the walk is depth-bounded
// (a chain deeper than the bound drops its refs without exploding — a
// rail against hostile input, cycles being impossible in decoded JSON)
// and tolerant of non-step steps JSON (null, scalar) — parse never fails
// on steps shape; the raw bytes still pass through.
func TestParseAllure2StepWalkBoundedAndTolerant(t *testing.T) {
	// 38-deep chain under a top-level step: the ref on the top-level
	// step collects; the one at the chain's bottom sits past the
	// depth bound and drops — the walk terminates, never explodes.
	inner := `{"name":"bottom","status":"passed","attachments":[{"name":"lost","source":"lost-attachment.txt","type":"text/plain"}]}`
	for i := 0; i < 37; i++ {
		inner = `{"name":"wrap","status":"passed","steps":[` + inner + `]}`
	}
	head := `{"name":"head","status":"passed","steps":[` + inner + `],"attachments":[{"name":"kept","source":"kept-attachment.txt","type":"text/plain"}]}`
	r, err := ParseAllure2Result("deep-result.json", []byte(
		`{"uuid":"deep-1","name":"deep","fullName":"F.deep","status":"passed","steps":[`+head+`]}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(r.Attachments) != 1 || r.Attachments[0].Name != "kept" {
		t.Errorf("attachments = %+v, want only the top-level step's ref (chain-bottom ref past the bound)", r.Attachments)
	}

	for name, steps := range map[string]string{
		"null steps":   `"steps":null`,
		"scalar steps": `"steps":5`,
		"empty object": `"steps":{}`,
	} {
		r, err := ParseAllure2Result("tolerant-result.json", []byte(
			`{"uuid":"tol-1","name":"tol","fullName":"F.tol","status":"passed",`+steps+
				`,"attachments":[{"name":"top","source":"t1-attachment.txt","type":"text/plain"}]}`))
		if err != nil {
			t.Fatalf("%s: parse: %v", name, err)
		}
		if len(r.Attachments) != 1 || r.Attachments[0].Name != "top" {
			t.Errorf("%s: attachments = %+v, want the top-level ref untouched", name, r.Attachments)
		}
	}
}

// TestIngestStepScopedAttachmentEndToEnd is the user's exact repro: an
// allure-pytest-shaped result file whose ONLY attachment refs ride steps
// (allure.attach() inside `with allure.step(...)` — the allure_metrics
// helper), no top-level attachments array at all. With extraction
// enabled (metrics_config auto), one batch must land the carrier as an
// ordinary result-linked attachment row AND extract its metric rows —
// before the fix both came out empty (refs dropped at parse).
func TestIngestStepScopedAttachmentEndToEnd(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()

	// Project + metrics toggle up front (AutoCreateProjects would make
	// the project, but the config row must predate the extract pass).
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('p-stepatt', 'p-stepatt', 1000)`); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO metrics_config (project_id, mode, dims_json, updated_at) VALUES ('p-stepatt', 'auto', '[]', 1)`); err != nil {
		t.Fatalf("seed metrics config: %v", err)
	}

	// The allure-pytest shape: carriers attached inside nested steps,
	// long-CSV header exactly what the allure_metrics helper writes.
	result := []byte(`{
		"uuid": "9f1e2d3c-0000-4aaa-9009-00000000000f",
		"historyId": "hist-random-1",
		"testCaseId": "tc-random-1",
		"name": "test_random",
		"fullName": "test_random.py::test_random",
		"status": "passed",
		"stage": "finished",
		"statusDetails": {},
		"start": 1767139200000,
		"stop": 1767139202500,
		"labels": [{"name": "suite", "value": "Random tests"}],
		"steps": [
			{
				"name": "Get Metrics", "status": "passed", "stage": "finished",
				"statusDetails": {}, "start": 1767139200100, "stop": 1767139200200,
				"attachments": [
					{"name": "metrics", "source": "9f1e2d3c-attachment.csv", "type": "text/csv"}
				],
				"steps": [
					{"name": "Got metrics", "status": "passed", "stage": "finished",
					 "statusDetails": {}, "start": 1767139200150, "stop": 1767139200200}
				]
			},
			{
				"name": "Iteration 1", "status": "passed", "stage": "finished",
				"statusDetails": {}, "start": 1767139200200, "stop": 1767139200240,
				"attachments": [
					{"name": "metrics", "source": "9f1e2d3c-attachment-1.csv", "type": "text/csv"}
				]
			}
		]
	}`)
	carrier := []byte("metric,value,unit\nlong_run_ms,42,ms\n")
	carrier2 := []byte("metric,value,unit\ncounter,3,\n")

	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p-stepatt", ExternalRef: "ci#stepatt", Files: []FileInput{
			{Name: "9f1e2d3c-test-random-result.json", Content: result},
			{Name: "9f1e2d3c-attachment.csv", Content: carrier},
			{Name: "9f1e2d3c-attachment-1.csv", Content: carrier2},
		},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}

	// Attachment refs linked: every step-scoped carrier became an
	// ordinary result-linked attachment row.
	type attRow struct{ name, resultID string }
	atts, err := s.db.Read.QueryContext(ctx,
		`SELECT name, result_id FROM attachments WHERE testrun_id = ? ORDER BY name`, res.TestRunID)
	if err != nil {
		t.Fatalf("query attachments: %v", err)
	}
	defer atts.Close()
	var got []attRow
	for atts.Next() {
		var a attRow
		if err := atts.Scan(&a.name, &a.resultID); err != nil {
			t.Fatalf("scan attachment: %v", err)
		}
		got = append(got, a)
	}
	if err := atts.Err(); err != nil {
		t.Fatalf("attachments rows: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("attachment rows = %+v, want 2 (both step-scoped carriers linked)", got)
	}
	for _, a := range got {
		if a.resultID == "" {
			t.Errorf("attachment %q not linked to a result", a.name)
		}
	}

	// Metric rows appear: the user's families (long_run_ms / counter)
	// had zero rows before the fix.
	type mRow struct {
		name, unit, resultID string
		value                float64
	}
	rows, err := s.db.Read.QueryContext(ctx,
		`SELECT name, unit, value_num, result_id FROM metric_rows WHERE testrun_id = ? ORDER BY name`, res.TestRunID)
	if err != nil {
		t.Fatalf("query metric rows: %v", err)
	}
	defer rows.Close()
	var metrics []mRow
	for rows.Next() {
		var m mRow
		if err := rows.Scan(&m.name, &m.unit, &m.value, &m.resultID); err != nil {
			t.Fatalf("scan metric row: %v", err)
		}
		metrics = append(metrics, m)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("metric rows: %v", err)
	}
	if len(metrics) != 2 {
		t.Fatalf("metric rows = %+v, want 2 (long_run_ms + counter — both were 0 before the fix)", metrics)
	}
	byName := map[string]mRow{}
	for _, m := range metrics {
		byName[m.name] = m
	}
	if m := byName["long_run_ms"]; m.unit != "ms" || m.value != 42 {
		t.Errorf("long_run_ms row = %+v, want unit ms value 42", m)
	}
	if m := byName["counter"]; m.value != 3 {
		t.Errorf("counter row = %+v, want value 3", m)
	}
	// The metric rows anchor to the SAME result the attachment rows link.
	for _, m := range metrics {
		linked := false
		for _, a := range got {
			if a.resultID == m.resultID {
				linked = true
			}
		}
		if !linked {
			t.Errorf("metric %q anchors result %s, no attachment links it", m.name, m.resultID)
		}
	}
}
