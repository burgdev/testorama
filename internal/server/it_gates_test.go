// Gate end-to-end IT (openspec add-quality-gates, task 5.2): the policy
// CRUD over the wire (validation 400s, cap, 404 semantics), the finish
// paths evaluating inside the snapshot transaction (report-only never
// mutates the verdict; the opt-in downgrade does; the duration wall-time
// math; the 100-rule default cap; the detail-truncation bound at a
// raised cap; the heartbeat-timeout finisher path), the SSE surfaces
// (finished payload + gate.outcome event), the read planes (detail,
// list, CSV), the metric baseline seam, and the project-plane
// export/import round-trip.
package server_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// putGatePolicy PUTs a policy body (raw JSON string) and returns
// (status, body).
func putGatePolicy(t *testing.T, e *env, project, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPut,
		e.ts.URL+"/api/v1/projects/"+project+"/gates", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	status, out := e.doQuiet(req)
	return status, out
}

func gatePolicyBody(rules string, downgrade bool) string {
	return fmt.Sprintf(`{"rules": [%s], "downgrade": %t}`, rules, downgrade)
}

// TestGatePolicyCRUDOverWire: GET 404 before any policy; PUT validates
// (empty list, unknown kind, missing metric key, over-cap); GET/DELETE
// round-trip; 404 on unknown project.
func TestGatePolicyCRUDOverWire(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {
		c.Gates.MaxRules = 3 // tight cap for the over-cap case
	})
	ensureProject(t, e, "acme")

	// No policy yet: 404 with guidance (no policy ≠ empty policy).
	status, _, body := getJSON(t, e, "/api/v1/projects/acme/gates")
	if status != 404 || body["error"] != "gate-policy-not-found" {
		t.Fatalf("GET before PUT = %d %v, want 404 gate-policy-not-found", status, body)
	}

	// Validation matrix: each 400 names the violated shape.
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"empty rules", `{"rules": []}`, "at least one rule"},
		{"unknown kind", `{"rules": [{"kind":"flakyCount","value":1}]}`, "not a gate kind"},
		{"metric without key", `{"rules": [{"kind":"metricMax","value":1}]}`, "needs the metric key"},
		{"negative value", `{"rules": [{"kind":"newFails","value":-1}]}`, ">= 0"},
		{"bad op", `{"rules": [{"kind":"newFails","op":"lt","value":1}]}`, "must be gt or gte"},
		{"over cap", gatePolicyBody(`{"kind":"newFails","value":1},{"kind":"knownFails","value":1},{"kind":"broken","op":"gte","value":1},{"kind":"failed","value":1}`, false), "caps one policy at 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, out := putGatePolicy(t, e, "acme", tc.body)
			if status != 400 {
				t.Fatalf("PUT = %d %v, want 400", status, out)
			}
			msg, _ := out["message"].(string)
			if !strings.Contains(msg, tc.want) {
				t.Fatalf("message = %q, want it to contain %q", msg, tc.want)
			}
		})
	}
	// Junk JSON refuses as bad-json.
	if status, _ := putGatePolicy(t, e, "acme", "{nope"); status != 400 {
		t.Fatalf("junk body = %d, want 400", status)
	}
	// Unknown project: 404, not a silent 200.
	if status, _ := putGatePolicy(t, e, "ghost", gatePolicyBody(`{"kind":"newFails","value":0}`, false)); status != 404 {
		t.Fatalf("PUT on unknown project = %d, want 404", status)
	}

	// Valid PUT → the view answers with the stored policy.
	status, _, body = getJSON(t, e, "/api/v1/projects/acme/gates") // re-check 404 stands (no partial writes)
	if status != 404 {
		t.Fatalf("failed PUTs left a policy: %d", status)
	}
	status, out := putGatePolicy(t, e, "acme", gatePolicyBody(`{"kind":"newFails","value":0},{"kind":"broken","op":"gte","value":1}`, true))
	if status != 200 {
		t.Fatalf("valid PUT = %d %v", status, out)
	}
	d := listData(t, out)
	if d["downgrade"] != true {
		t.Fatalf("stored downgrade = %v, want true", d["downgrade"])
	}
	rules, _ := d["rules"].([]any)
	if len(rules) != 2 {
		t.Fatalf("stored rules = %v, want 2", d["rules"])
	}

	status, _, body = getJSON(t, e, "/api/v1/projects/acme/gates")
	if status != 200 {
		t.Fatalf("GET after PUT = %d", status)
	}
	if d := listData(t, body); len(d["rules"].([]any)) != 2 {
		t.Fatalf("GET rules = %v", d["rules"])
	}

	// DELETE → 204, then 404; second DELETE 404s.
	req, _ := http.NewRequest(http.MethodDelete, e.ts.URL+"/api/v1/projects/acme/gates", nil)
	if status, _ := e.doQuiet(req); status != http.StatusNoContent {
		t.Fatalf("DELETE = %d, want 204", status)
	}
	if status, _, _ := getJSON(t, e, "/api/v1/projects/acme/gates"); status != 404 {
		t.Fatalf("GET after DELETE = %d, want 404", status)
	}
	req, _ = http.NewRequest(http.MethodDelete, e.ts.URL+"/api/v1/projects/acme/gates", nil)
	if status, _ := e.doQuiet(req); status != 404 {
		t.Fatalf("second DELETE = %d, want 404", status)
	}
}

// TestGatesFinishReportOnlyOverWire: a violated gate on a PASSING run
// with downgrade=false — the outcome rides every surface (finish view,
// SSE finished payload, gate.outcome event, detail, list, CSV) and the
// verdict stays passed.
func TestGatesFinishReportOnlyOverWire(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		c.SSEPollInterval = 30 * time.Millisecond
		c.HeartbeatTimeout = 10 * time.Second
	})
	conn := openSSE(t, e, "", "")
	defer conn.close()
	ensureProject(t, e, "acme")

	// metricMax on a key the run never reports: fail-closed violation,
	// deterministic, and independent of the run's own results.
	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(`{"kind":"metricMax","metric":"p95","value":500}`, false)); status != 200 {
		t.Fatalf("put policy: %d", status)
	}
	body := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		map[string][]byte{"01-pass-result.json": []byte(
			`{"historyId":"case-a","name":"case-a","fullName":"S.case-a","status":"passed","start":1000,"stop":1500}`)},
		map[string]string{"X-Testrun-Ref": "gate-report-only"})
	runID, _ := body["testrunId"].(string)

	fin := finishViaAPI(t, e, "acme", runID)

	// REPORTED, never mutated: the verdict stays passed.
	if fin["verdict"] != "passed" {
		t.Fatalf("report-only finish verdict = %v, want passed", fin["verdict"])
	}
	gate, ok := fin["gate"].(map[string]any)
	if !ok || gate["outcome"] != "violated" {
		t.Fatalf("finish gate = %v, want violated", fin["gate"])
	}
	violated, _ := gate["violated"].([]any)
	if len(violated) != 1 {
		t.Fatalf("violated = %v, want one rule", gate["violated"])
	}
	if v0, _ := violated[0].(map[string]any); v0["reason"] == "" || v0["actual"] != nil {
		t.Fatalf("violation = %v, want a reason and NO actual (the metric is absent)", violated[0])
	}

	// SSE: the explicit-finish transaction emits gate.outcome before
	// testrun.finished, but their outbox ids are minted per-event
	// (ids.NewEvent: ms prefix + random suffix — no EventSequencer on this
	// path), so when both land in the same millisecond the delivery order
	// is a coin flip. waitBoth pins the CONTENT of both frames without
	// assuming order — a chained wait would discard whichever frame
	// arrived first while hunting the other (this exact flake reded the
	// battery ~50% of runs). The gate.outcome event carries flat,
	// predicate-friendly scalars. (Waits are 30s, not 5s: delivery rides
	// the SSE poller, and under -race full-suite load 5s windows flaked
	// intermittently — add-straggler-fixes item 4; the test pins CONTENT,
	// not latency.)
	frames := conn.waitBoth(t, 30*time.Second, "gate.outcome", runID, "testrun.finished", runID)
	gateFrame := frames["gate.outcome"]
	for _, want := range []string{`"outcome":"violated"`, `"violatedCount":1`, `"verdict":"passed"`, `"downgraded":false`} {
		if !strings.Contains(gateFrame.data, want) {
			t.Errorf("gate.outcome payload lacks %s: %s", want, gateFrame.data)
		}
	}
	// The finished payload embeds the gate block.
	finFrame := frames["testrun.finished"]
	for _, want := range []string{`"gate"`, `"outcome":"violated"`} {
		if !strings.Contains(finFrame.data, want) {
			t.Errorf("testrun.finished payload lacks %s: %s", want, finFrame.data)
		}
	}

	// Detail + list carry the same shape.
	status, _, d := getJSON(t, e, "/api/v1/projects/acme/testruns/"+runID)
	if status != 200 {
		t.Fatalf("detail: %d", status)
	}
	data := listData(t, d)
	if data["verdict"] != "passed" {
		t.Fatalf("detail verdict = %v (report-only never mutates)", data["verdict"])
	}
	if g, _ := data["gate"].(map[string]any); g == nil || g["outcome"] != "violated" {
		t.Fatalf("detail gate = %v", data["gate"])
	}
	status, _, l := getJSON(t, e, "/api/v1/projects/acme/testruns")
	if status != 200 {
		t.Fatalf("list: %d", status)
	}
	items, _ := l["data"].([]any)
	found := false
	for _, it := range items {
		row, _ := it.(map[string]any)
		if row["id"] == runID {
			found = true
			if g, _ := row["gate"].(map[string]any); g == nil || g["outcome"] != "violated" {
				t.Fatalf("list row gate = %v", row["gate"])
			}
		}
	}
	if !found {
		t.Fatalf("run %s missing from list", runID)
	}

	// CSV: trailing gate column carries violated.
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns?format=csv", nil)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	csvBody, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	lines := strings.Split(strings.TrimSpace(string(csvBody)), "\n")
	if !strings.HasSuffix(strings.TrimSpace(lines[0]), "gate") {
		t.Fatalf("csv header = %q, want the trailing gate column", lines[0])
	}
	if !strings.HasSuffix(strings.TrimSpace(lines[len(lines)-1]), "violated") {
		t.Fatalf("csv row = %q, want the trailing violated", lines[len(lines)-1])
	}
}

// TestGatesDowngradeOverWire: downgrade=true — a violated gate on a
// passing run flips the stored verdict to failed (counters truthful),
// and the finished payload presents failed.
func TestGatesDowngradeOverWire(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		c.SSEPollInterval = 30 * time.Millisecond
		c.HeartbeatTimeout = 10 * time.Second
	})
	ensureProject(t, e, "acme")
	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(`{"kind":"metricMax","metric":"p95","value":500}`, true)); status != 200 {
		t.Fatalf("put policy: %d", status)
	}
	body := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		map[string][]byte{"01-pass-result.json": []byte(
			`{"historyId":"case-a","name":"case-a","fullName":"S.case-a","status":"passed","start":1000,"stop":1500}`)},
		map[string]string{"X-Testrun-Ref": "gate-downgrade"})
	runID, _ := body["testrunId"].(string)

	fin := finishViaAPI(t, e, "acme", runID)
	if fin["verdict"] != "failed" {
		t.Fatalf("downgraded verdict = %v, want failed", fin["verdict"])
	}
	// Counters stay truthful: the gate rewrote the VERDICT, not the facts.
	if counters, _ := fin["counters"].(map[string]any); counters == nil ||
		int(counters["passed"].(float64)) != 1 || int(counters["failed"].(float64)) != 0 {
		t.Fatalf("downgraded counters = %v, want passed=1 failed=0", fin["counters"])
	}
	if g, _ := fin["gate"].(map[string]any); g == nil || g["outcome"] != "violated" || g["downgrade"] != true {
		t.Fatalf("gate = %v, want violated with downgrade=true", fin["gate"])
	}
	// The run reads failed on the list plane too (RSQL verdict agrees
	// with the coarse-failed/zero-counters drift-guard mapping).
	status, _, l := getJSON(t, e, "/api/v1/projects/acme/testruns?filter=verdict==failed")
	if status != 200 {
		t.Fatalf("filtered list: %d", status)
	}
	items, _ := l["data"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != runID {
		t.Fatalf("verdict==failed filter = %v, want the downgraded run", l["data"])
	}
}

// TestGatesMetricBaselineOverWire: delta rules resolve the most recent
// EARLIER run carrying the key — a +25% regression over a 10% allowance
// violates, a first-run delta skips.
func TestGatesMetricBaselineOverWire(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedRunSummary := func(project, testRunID, name string, mean float64) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(`
			INSERT INTO metric_run_summaries (id, project_id, testrun_id, case_id, name, unit,
				identity_json, cnt, min, max, mean, last_at, updated_at, scope)
			VALUES (?, ?, ?, '', ?, 'ms', '{}', 2, ?, ?, ?, 1, 1, 'run')
			ON CONFLICT(testrun_id, case_id, name, identity_json) DO UPDATE SET
				cnt = excluded.cnt, mean = excluded.mean, min = excluded.min, max = excluded.max`),
			"it-"+testRunID+"-"+name, project, testRunID, name, mean, mean, mean); err != nil {
			t.Fatalf("seed summary: %v", err)
		}
	}
	// Baseline run: duration mean 1000ms.
	base := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		map[string][]byte{"01-pass-result.json": []byte(
			`{"historyId":"case-a","name":"case-a","fullName":"S.case-a","status":"passed","start":1000,"stop":1500}`)},
		map[string]string{"X-Testrun-Ref": "gate-metric-base"})
	baseID, _ := base["testrunId"].(string)
	seedRunSummary("acme", baseID, "duration", 1000)
	finishViaAPI(t, e, "acme", baseID)

	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(`{"kind":"metricMaxDeltaPercent","metric":"duration","value":10}`, false)); status != 200 {
		t.Fatalf("put policy: %d", status)
	}
	// Regression run: mean 1250 (+25%).
	reg := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		map[string][]byte{"01-pass-result.json": []byte(
			`{"historyId":"case-a","name":"case-a","fullName":"S.case-a","status":"passed","start":1000,"stop":1500}`)},
		map[string]string{"X-Testrun-Ref": "gate-metric-reg"})
	regID, _ := reg["testrunId"].(string)
	seedRunSummary("acme", regID, "duration", 1250)
	fin := finishViaAPI(t, e, "acme", regID)
	gate, _ := fin["gate"].(map[string]any)
	if gate == nil || gate["outcome"] != "violated" {
		t.Fatalf("regression gate = %v, want violated", fin["gate"])
	}
	violated, _ := gate["violated"].([]any)
	if len(violated) != 1 {
		t.Fatalf("violated = %v", gate["violated"])
	}
	v0, _ := violated[0].(map[string]any)
	actual, _ := v0["actual"].(float64)
	if actual < 24.99 || actual > 25.01 {
		t.Fatalf("delta actual = %v, want 25%%", v0["actual"])
	}

	// First-run posture: a fresh key has no baseline — skipped, passed.
	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(`{"kind":"metricMaxDeltaPercent","metric":"throughput","value":10}`, false)); status != 200 {
		t.Fatalf("put policy 2: %d", status)
	}
	fresh := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		map[string][]byte{"01-pass-result.json": []byte(
			`{"historyId":"case-b","name":"case-b","fullName":"S.case-b","status":"passed","start":1000,"stop":1500}`)},
		map[string]string{"X-Testrun-Ref": "gate-metric-fresh"})
	freshID, _ := fresh["testrunId"].(string)
	seedRunSummary("acme", freshID, "throughput", 42)
	fin2 := finishViaAPI(t, e, "acme", freshID)
	gate2, _ := fin2["gate"].(map[string]any)
	if gate2 == nil || gate2["outcome"] != "passed" {
		t.Fatalf("fresh-key gate = %v, want passed", fin2["gate"])
	}
	if skipped, _ := gate2["skipped"].([]any); len(skipped) != 1 {
		t.Fatalf("skipped = %v, want one no-baseline skip", gate2["skipped"])
	}
}

// TestGatesImplicitFinishPath: the project-level upload lane (no ?live=1)
// auto-finishes — the gate evaluates on the implicit path too (atomic
// with the batch commit) and the finished payload carries it.
func TestGatesImplicitFinishPath(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "acme")
	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(`{"kind":"newFails","value":0}`, false)); status != 200 {
		t.Fatalf("put policy: %d", status)
	}
	body := uploadFiles(t, e, "/api/v1/projects/acme/uploads",
		map[string][]byte{"01-fail-result.json": []byte(
			`{"historyId":"case-a","name":"case-a","fullName":"S.case-a","status":"failed","start":1000,"stop":1500}`)},
		map[string]string{"X-Testrun-Ref": "gate-implicit"})
	if body["lifecycle"] != "finished" {
		t.Fatalf("lifecycle = %v, want finished (implicit path)", body["lifecycle"])
	}
	gate, _ := body["gate"].(map[string]any)
	if gate == nil || gate["outcome"] != "violated" {
		t.Fatalf("implicit-finish gate = %v, want violated", body["gate"])
	}
	// The outbox carries both events from the one transaction.
	for _, typ := range []string{"testrun.finished", "gate.outcome"} {
		var n int
		if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT COUNT(*) FROM event_outbox WHERE event_type = ? AND testrun_id = ?`),
			typ, body["testrunId"]).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("%s events = %d, want 1", typ, n)
		}
	}
}

// TestGatesDurationGateOverWire: the duration rule reads the run's
// wall time (finished − created) as the RAW millisecond delta. A run
// whose created_at is backdated 11 minutes violates a 10-minute gate
// with actual ≈ 660000ms — the wire pin that the wall time is never
// rescaled (the review bug: dividing the ms delta by 1e6 reported 0.66
// and made every duration gate effectively unviolatable).
func TestGatesDurationGateOverWire(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "acme")
	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(`{"kind":"duration","value":600000}`, false)); status != 200 {
		t.Fatalf("put policy: %d", status)
	}
	body := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		map[string][]byte{"01-pass-result.json": []byte(
			`{"historyId":"case-a","name":"case-a","fullName":"S.case-a","status":"passed","start":1000,"stop":1500}`)},
		map[string]string{"X-Testrun-Ref": "gate-duration"})
	runID, _ := body["testrunId"].(string)

	// Backdate creation by 11 minutes (created_at is unix ms).
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`UPDATE testruns SET created_at = ? WHERE id = ?`),
		time.Now().UnixMilli()-11*60*1000, runID); err != nil {
		t.Fatalf("backdate created_at: %v", err)
	}

	fin := finishViaAPI(t, e, "acme", runID)
	gate, _ := fin["gate"].(map[string]any)
	if gate == nil || gate["outcome"] != "violated" {
		t.Fatalf("duration gate = %v, want violated — the backdated run's wall time is 11 min", fin["gate"])
	}
	violated, _ := gate["violated"].([]any)
	if len(violated) != 1 {
		t.Fatalf("violated = %v, want the one duration rule", gate["violated"])
	}
	v0, _ := violated[0].(map[string]any)
	actual, _ := v0["actual"].(float64)
	if actual < 660000 || actual > 720000 {
		t.Fatalf("wall time actual = %v ms, want ~660000 (11 min) — a /1e6 rescale would report 0.66", v0["actual"])
	}
}

// TestGatesHundredRulePolicyOverWire: the design-D3 cap pin over the
// wire — a policy at the DEFAULT cap (100 rules) PUTs in one shot,// the 101st rule refuses, and a run finishing under it evaluates every
// rule in order inside the normal explicit finish path (the write-lock
// hold over 100 rules stays sane — the finish returns the full view).
func TestGatesHundredRulePolicyOverWire(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil) // default gates.max_rules = 100
	ensureProject(t, e, "acme")
	// Every 4th rule (newFails >= 1) is violated by the run's one failed
	// case; the others pass across distinct kinds (incl. a duration rule
	// a fresh run's sub-second wall time satisfies).
	var b strings.Builder
	for i := 0; i < 100; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		switch i % 4 {
		case 0:
			b.WriteString(`{"kind":"newFails","op":"gte","value":1}`)
		case 1:
			b.WriteString(`{"kind":"newFails","value":5}`)
		case 2:
			b.WriteString(`{"kind":"broken","op":"gte","value":1}`) // broken=0 → passes
		default:
			b.WriteString(`{"kind":"duration","value":3600000}`) // fresh wall ≈ ms → passes
		}
	}
	status, out := putGatePolicy(t, e, "acme", gatePolicyBody(b.String(), false))
	if status != 200 {
		t.Fatalf("100-rule PUT = %d %v", status, out)
	}
	if rules, _ := listData(t, out)["rules"].([]any); len(rules) != 100 {
		t.Fatalf("stored rules = %d, want 100", len(rules))
	}
	// One rule over the shipped default cap refuses — and the refusal
	// leaves the 100-rule policy in place (whole-list replace is atomic).
	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(b.String()+`,{"kind":"newFails","value":1}`, false)); status != 400 {
		t.Fatalf("101-rule PUT at the default cap = %d, want 400", status)
	}
	if status, _, g := getJSON(t, e, "/api/v1/projects/acme/gates"); status != 200 {
		t.Fatalf("policy GET after refused PUT = %d %v", status, g)
	} else if rules, _ := listData(t, g)["rules"].([]any); len(rules) != 100 {
		t.Fatalf("refused PUT mutated the policy: %d rules", len(rules))
	}

	body := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		map[string][]byte{"01-fail-result.json": []byte(
			`{"historyId":"case-a","name":"case-a","fullName":"S.case-a","status":"failed","start":1000,"stop":1500}`)},
		map[string]string{"X-Testrun-Ref": "gate-hundred"})
	runID, _ := body["testrunId"].(string)
	fin := finishViaAPI(t, e, "acme", runID)
	gate, _ := fin["gate"].(map[string]any)
	if gate == nil || gate["outcome"] != "violated" {
		t.Fatalf("100-rule gate = %v, want violated", fin["gate"])
	}
	// Exactly the 25 rules at indexes 0,4,8,… violated, in order.
	violated, _ := gate["violated"].([]any)
	if len(violated) != 25 {
		t.Fatalf("violated = %d, want 25 (every 4th rule)", len(violated))
	}
	for i, v := range violated {
		ev, _ := v.(map[string]any)
		if idx, _ := ev["index"].(float64); int(idx) != i*4 {
			t.Fatalf("violated[%d].index = %v, want %d (order preserved)", i, ev["index"], i*4)
		}
	}
	if rules, _ := gate["rules"].([]any); len(rules) != 100 {
		t.Fatalf("rule snapshot = %d, want the full 100", len(rules))
	}
	if _, truncated := gate["violatedTruncated"]; truncated {
		t.Fatalf("25 violations must not be truncated: %v", gate["violatedTruncated"])
	}
}

// TestGatesDetailTruncationOverWire: at an operator-raised cap
// (gates.max_rules up to 10000) the STORED result stays bounded — a
// 120-rule all-violating policy stores 100 violated detail entries,
// notes the 20 dropped, and the event's violatedCount stays the TRUE
// count (evaluation still visits every rule).
func TestGatesDetailTruncationOverWire(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {
		c.Gates.MaxRules = 200 // operator-raised (config range 1..10000)
	})
	ensureProject(t, e, "acme")
	var b strings.Builder
	for i := 0; i < 120; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"kind":"metricMax","metric":"m%d","value":1}`, i)
	}
	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(b.String(), false)); status != 200 {
		t.Fatalf("put 120-rule policy: %d", status)
	}
	body := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		map[string][]byte{"01-pass-result.json": []byte(
			`{"historyId":"case-a","name":"case-a","fullName":"S.case-a","status":"passed","start":1000,"stop":1500}`)},
		map[string]string{"X-Testrun-Ref": "gate-trunc"})
	runID, _ := body["testrunId"].(string)
	fin := finishViaAPI(t, e, "acme", runID)

	gate, _ := fin["gate"].(map[string]any)
	if gate == nil || gate["outcome"] != "violated" {
		t.Fatalf("gate = %v, want violated", fin["gate"])
	}
	violated, _ := gate["violated"].([]any)
	if len(violated) != 100 {
		t.Fatalf("violated detail = %d, want the 100-entry bound", len(violated))
	}
	if trunc, _ := gate["violatedTruncated"].(float64); trunc != 20 {
		t.Fatalf("violatedTruncated = %v, want 20", gate["violatedTruncated"])
	}
	// The stored row and the outbox event agree with the view.
	for q, wants := range map[string][]string{
		`SELECT gate_json FROM testruns WHERE id = ?`:                                           {`"violatedTruncated":20`},
		`SELECT payload FROM event_outbox WHERE event_type = 'gate.outcome' AND testrun_id = ?`: {`"violatedCount":120`, `"violatedTruncated":20`},
	} {
		var payload string
		if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(q), runID).Scan(&payload); err != nil {
			t.Fatal(err)
		}
		for _, want := range wants {
			if !strings.Contains(payload, want) {
				t.Errorf("stored %s lacks %s: %s", q, want, payload)
			}
		}
	}
}

// TestGatesHeartbeatTimeoutFinishPath: the third finish path — the
// heartbeat-timeout finisher (guarded lifecycle claim, finished_at-
// derived now, manual outbox insert) — evaluates the policy inside the
// same transaction and EXACTLY once: later sweeps re-find the finished
// run and skip (the guarded claim), so one gate.outcome event survives
// a finisher loop that keeps sweeping.
func TestGatesHeartbeatTimeoutFinishPath(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {
		c.SSEPollInterval = 30 * time.Millisecond
		c.SweepInterval = 50 * time.Millisecond
		c.HeartbeatTimeout = 250 * time.Millisecond
	})
	conn := openSSE(t, e, "", "")
	defer conn.close()
	ensureProject(t, e, "acme")
	// metricMax on a key the fixture never reports: fail-closed violation,
	// deterministic regardless of the fixture's retry-superseded counters
	// (its failed checkout case is superseded by a passed retry).
	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(`{"kind":"metricMax","metric":"p95","value":500}`, false)); status != 200 {
		t.Fatalf("put policy: %d", status)
	}
	id := seedTestRun(t, e, "acme", "gate-timeout", true) // live, then abandoned

	// gate.outcome fires BEFORE testrun.finished — same transaction, same
	// emission order as the explicit and implicit paths.
	gateFrame := conn.wait(t, 5*time.Second, "gate.outcome", id)
	for _, want := range []string{`"outcome":"violated"`, `"violatedCount":1`, `"downgraded":false`} {
		if !strings.Contains(gateFrame.data, want) {
			t.Errorf("gate.outcome payload lacks %s: %s", want, gateFrame.data)
		}
	}
	conn.wait(t, 5*time.Second, "testrun.finished", id)

	// The timeout transition carries the stored outcome.
	status, _, d := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if status != 200 {
		t.Fatalf("detail: %d", status)
	}
	data := listData(t, d)
	if data["lifecycle"] != "finished" || data["finishReason"] != "timeout" {
		t.Fatalf("state after timeout = lifecycle %v reason %v", data["lifecycle"], data["finishReason"])
	}
	if g, _ := data["gate"].(map[string]any); g == nil || g["outcome"] != "violated" {
		t.Fatalf("timeout-finish gate = %v, want the violated outcome", data["gate"])
	}

	// EXACTLY ONE evaluation: several more sweeps pass (600ms at a 50ms
	// sweep interval) — the guarded claim keeps re-finds from re-finishing.
	for _, f := range conn.drain(600 * time.Millisecond) {
		if f.event == "gate.outcome" && strings.Contains(f.data, id) {
			t.Fatalf("second gate.outcome after the timeout finish: %s", f.data)
		}
	}
	for _, typ := range []string{"gate.outcome", "testrun.finished"} {
		var n int
		if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT COUNT(*) FROM event_outbox WHERE event_type = ? AND testrun_id = ?`),
			typ, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("%s events = %d, want exactly 1 (evaluated once)", typ, n)
		}
	}
}

// TestGatesExportImportRoundTrip: the policy travels in the project
// plane's gates section (preview names the add; apply restores it).
func TestGatesExportImportRoundTrip(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ensureProject(t, e, "acme")
	if status, _ := putGatePolicy(t, e, "acme", gatePolicyBody(`{"kind":"newFails","value":0},{"kind":"duration","value":3600000}`, true)); status != 200 {
		t.Fatalf("put policy: %d", status)
	}
	status, _, doc := getJSON(t, e, "/api/v1/projects/acme/settings/export")
	if status != 200 {
		t.Fatalf("export: %d", status)
	}
	d := listData(t, doc)
	gates, ok := d["gates"].(map[string]any)
	if !ok || gates["downgrade"] != true {
		t.Fatalf("export gates = %v, want the policy with downgrade=true", d["gates"])
	}

	// Wipe, then import the doc back (apply=true).
	req, _ := http.NewRequest(http.MethodDelete, e.ts.URL+"/api/v1/projects/acme/gates", nil)
	if status, _ := e.doQuiet(req); status != 204 {
		t.Fatalf("wipe: %d", status)
	}
	importDoc := map[string]any{"schema_version": 1, "plane": "project", "project": "acme", "gates": gates}
	impReq, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/acme/settings/import",
		strings.NewReader(mustJSON(t, map[string]any{"apply": true, "doc": importDoc})))
	impReq.Header.Set("Content-Type", "application/json")
	status, out := e.doQuiet(impReq)
	if status != 200 {
		t.Fatalf("import: %d %v", status, out)
	}
	if status, _, _ := getJSON(t, e, "/api/v1/projects/acme/gates"); status != 200 {
		t.Fatalf("policy not restored: %d", status)
	}
	gstatus, _, restored := getJSON(t, e, "/api/v1/projects/acme/gates")
	if gstatus != 200 {
		t.Fatalf("restored GET: %d", gstatus)
	}
	rd := listData(t, restored)
	if rd["downgrade"] != true || len(rd["rules"].([]any)) != 2 {
		t.Fatalf("restored policy = %v", rd)
	}

	// An invalid gates section refuses the whole import (all-or-nothing).
	bad := map[string]any{"schema_version": 1, "plane": "project", "project": "acme",
		"gates": map[string]any{"rules": []any{}, "downgrade": false}}
	badReq, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/acme/settings/import",
		strings.NewReader(mustJSON(t, map[string]any{"apply": true, "doc": bad})))
	badReq.Header.Set("Content-Type", "application/json")
	status, out = e.doQuiet(badReq)
	if status != 400 {
		t.Fatalf("empty-rules import = %d %v, want 400", status, out)
	}
}
