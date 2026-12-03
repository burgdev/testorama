// Quality-gate unit tests (openspec add-quality-gates, task 5.1):
// validation matrix, pure evaluation math (ops, duration, metricMax
// present/missing, delta-percent incl. the better=higher flip, zero and
// missing baselines, negative baselines), the 100-rule cap policy, the
// stored-detail truncation bound, the wall-time seam (created_at and the
// finish moment are BOTH unix ms — the raw delta IS the wall time), and
// the finish-transaction seam (store + report-only vs opt-in downgrade
// + event, atomic with the verdict snapshot, straggler freeze).
package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/model"
)

// --- validation ----------------------------------------------------------------

func TestGatePolicyValidation(t *testing.T) {
	rule := func(kind string, mutate func(*GateRule)) GateRule {
		r := GateRule{Kind: kind, Value: 1}
		if mutate != nil {
			mutate(&r)
		}
		return r
	}
	cases := []struct {
		name    string
		policy  GatePolicy
		max     int
		wantErr string
	}{
		{"empty rules refused", GatePolicy{}, 100, "at least one rule"},
		{"over cap", GatePolicy{Rules: []GateRule{
			rule("newFails", nil), rule("knownFails", nil), rule("broken", nil),
		}}, 2, "caps one policy at 2"},
		{"unknown kind", GatePolicy{Rules: []GateRule{rule("nope", nil)}}, 100, "not a gate kind"},
		{"bad op", GatePolicy{Rules: []GateRule{rule("newFails", func(r *GateRule) { r.Op = "lt" })}}, 100, "must be gt or gte"},
		{"negative value", GatePolicy{Rules: []GateRule{rule("newFails", func(r *GateRule) { r.Value = -1 })}}, 100, ">= 0"},
		{"zero duration", GatePolicy{Rules: []GateRule{rule("duration", func(r *GateRule) { r.Value = 0 })}}, 100, "positive value"},
		{"metricMax without key", GatePolicy{Rules: []GateRule{rule("metricMax", nil)}}, 100, "needs the metric key"},
		{"metric key whitespace", GatePolicy{Rules: []GateRule{rule("metricMax", func(r *GateRule) { r.Metric = "a b" })}}, 100, "no whitespace"},
		{"valid counter", GatePolicy{Rules: []GateRule{rule("newFails", nil)}}, 100, ""},
		{"valid gte broken", GatePolicy{Rules: []GateRule{rule("broken", func(r *GateRule) { r.Op = "gte"; r.Value = 1 })}}, 100, ""},
		{"valid metric delta", GatePolicy{Rules: []GateRule{rule("metricMaxDeltaPercent", func(r *GateRule) { r.Metric = "duration"; r.Value = 10 })}}, 100, ""},
		{"valid zero value counter", GatePolicy{Rules: []GateRule{rule("newFails", func(r *GateRule) { r.Value = 0 })}}, 100, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			aerr := ValidateGatePolicy(&tc.policy, tc.max)
			if tc.wantErr == "" {
				if aerr != nil {
					t.Fatalf("unexpected error: %s", aerr.Message)
				}
				return
			}
			if aerr == nil || !strings.Contains(aerr.Message, tc.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", aerr, tc.wantErr)
			}
			if aerr.Status != 400 {
				t.Fatalf("status = %d, want 400", aerr.Status)
			}
		})
	}
	// NaN / ±Inf values (hand-built; JSON can't carry them, the API can
	// still be fed via 1e309-style overflow refused at decode — the guard
	// covers direct struct use).
	for _, v := range []float64{nan(), inf(1), inf(-1)} {
		p := GatePolicy{Rules: []GateRule{{Kind: GateNewFails, Value: v}}}
		if aerr := ValidateGatePolicy(&p, 100); aerr == nil {
			t.Fatalf("value %v accepted", v)
		}
	}
	// maxRules <= 0 floors onto the default (hand-built configs).
	p := GatePolicy{Rules: []GateRule{{Kind: GateNewFails, Value: 1}}}
	if aerr := ValidateGatePolicy(&p, 0); aerr != nil {
		t.Fatalf("floored cap rejected a valid policy: %s", aerr.Message)
	}
}

func nan() float64 {
	var z float64
	return z / z
}

func inf(sign int) float64 { return math.Inf(sign) }

// --- pure evaluation -----------------------------------------------------------

func TestGateEvaluateCounters(t *testing.T) {
	counts := model.Counts{Passed: 3, Failed: 2, Broken: 1, Unknown: 1, Total: 7,
		KnownFails: 1, NewFails: 2}
	cases := []struct {
		rule    GateRule
		violate bool
	}{
		{GateRule{Kind: GateNewFails, Value: 1}, true},  // 2 > 1
		{GateRule{Kind: GateNewFails, Value: 2}, false}, // 2 > 2 false
		{GateRule{Kind: GateNewFails, Op: GateOpGte, Value: 2}, true},
		{GateRule{Kind: GateKnownFails, Value: 0}, true}, // 1 > 0
		{GateRule{Kind: GateFailed, Value: 2}, false},    // 2 > 2
		{GateRule{Kind: GateFailed, Op: GateOpGte, Value: 2}, true},
		{GateRule{Kind: GateBroken, Value: 0}, true},
		{GateRule{Kind: GateBroken, Op: GateOpGte, Value: 1}, true}, // the proposal's broken >= 1
		{GateRule{Kind: GateNewFails, Value: 5}, false},
	}
	for _, tc := range cases {
		res := evaluateGateRules(GatePolicy{Rules: []GateRule{tc.rule}},
			gateEvalInput{Counts: counts})
		want := GateOutcomePassed
		if tc.violate {
			want = GateOutcomeViolated
		}
		if res.Outcome != want {
			t.Errorf("%s %s %g: outcome = %s, want %s", tc.rule.Kind, tc.rule.Op, tc.rule.Value, res.Outcome, want)
		}
	}
}

func TestGateEvaluateDuration(t *testing.T) {
	in := gateEvalInput{WallMs: 120000}
	res := evaluateGateRules(GatePolicy{Rules: []GateRule{{Kind: GateDuration, Value: 60000}}},
		in)
	if res.Outcome != GateOutcomeViolated || len(res.Violated) != 1 ||
		!strings.Contains(res.Violated[0].Reason, "wall time") {
		t.Fatalf("duration gate = %+v, want violated with a wall-time reason", res)
	}
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{{Kind: GateDuration, Op: GateOpGte, Value: 120000}}}, in)
	if res.Outcome != GateOutcomeViolated {
		t.Fatalf("duration gte at the boundary = %s, want violated (>=)", res.Outcome)
	}
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{{Kind: GateDuration, Value: 120000}}}, in)
	if res.Outcome != GateOutcomePassed {
		t.Fatalf("duration gt at the boundary = %s, want passed", res.Outcome)
	}
}

func TestGateEvaluateMetricMax(t *testing.T) {
	in := gateEvalInput{Means: map[string]float64{"duration": 1500, "throughput": 90},
		Prev: map[string]float64{}, Better: map[string]string{}}
	// Present key, over the max.
	res := evaluateGateRules(GatePolicy{Rules: []GateRule{{Kind: GateMetricMax, Metric: "duration", Value: 1000}}}, in)
	if res.Outcome != GateOutcomeViolated {
		t.Fatalf("metricMax over = %s, want violated", res.Outcome)
	}
	if res.Violated[0].Actual == nil || *res.Violated[0].Actual != 1500 {
		t.Fatalf("violation actual = %v, want 1500", res.Violated[0].Actual)
	}
	// Present key, under the max.
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{{Kind: GateMetricMax, Metric: "throughput", Value: 100}}}, in)
	if res.Outcome != GateOutcomePassed {
		t.Fatalf("metricMax under = %s, want passed", res.Outcome)
	}
	// MISSING key: fail-closed — violated with a reason naming the key.
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{{Kind: GateMetricMax, Metric: "p95", Value: 100}}}, in)
	if res.Outcome != GateOutcomeViolated || len(res.Violated) != 1 ||
		!strings.Contains(res.Violated[0].Reason, `"p95"`) ||
		res.Violated[0].Actual != nil {
		t.Fatalf("metricMax on missing key = %+v, want violated-with-reason, no actual", res)
	}
}

func TestGateEvaluateMetricDelta(t *testing.T) {
	base := gateEvalInput{
		Means:  map[string]float64{"duration": 1250, "score": 75, "shift": -50, "flat": 10},
		Prev:   map[string]float64{"duration": 1000, "score": 100, "shift": -200, "flat": 0},
		Better: map[string]string{},
	}
	// 25% regression over a 10% allowance, direction unset (lower better).
	res := evaluateGateRules(GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "duration", Value: 10}}}, base)
	if res.Outcome != GateOutcomeViolated {
		t.Fatalf("delta regression = %s, want violated", res.Outcome)
	}
	if got := *res.Violated[0].Actual; got < 24.99 || got > 25.01 {
		t.Fatalf("delta actual = %v, want 25", got)
	}
	// Same 25% IMPROVEMENT: no violation without a direction.
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "score", Value: 10}}}, base)
	if res.Outcome != GateOutcomePassed || len(res.Violated) != 0 {
		t.Fatalf("delta improvement (unset direction) = %+v, want passed", res)
	}
	// better=higher: the same 25% drop IS a violation.
	higher := base
	higher.Better = map[string]string{"score": "higher"}
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "score", Value: 10}}}, higher)
	if res.Outcome != GateOutcomeViolated {
		t.Fatalf("delta drop under better=higher = %s, want violated", res.Outcome)
	}
	// Negative baseline: -200 → -50 is a +75% change (magnitude ratio on
	// |baseline| — the sign never flips the ratio).
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "shift", Value: 50}}}, base)
	if res.Outcome != GateOutcomeViolated {
		t.Fatalf("delta on negative baseline = %s, want violated (+75%%)", res.Outcome)
	}
	if got := *res.Violated[0].Actual; got < 74.99 || got > 75.01 {
		t.Fatalf("negative-baseline actual = %v, want 75", got)
	}
	// gte boundary: exactly at the allowance violates.
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "duration", Op: GateOpGte, Value: 25}}}, base)
	if res.Outcome != GateOutcomeViolated {
		t.Fatalf("delta gte at boundary = %s, want violated", res.Outcome)
	}
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "duration", Value: 25}}}, base)
	if res.Outcome != GateOutcomePassed {
		t.Fatalf("delta gt at boundary = %s, want passed", res.Outcome)
	}

	// Missing baseline (no earlier run carries the key) → SKIPPED, not
	// violated; zero baseline mean → SKIPPED (undefined ratio).
	noBase := gateEvalInput{Means: base.Means,
		Prev: map[string]float64{"flat": 0}} // no "duration" entry; flat=0
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "duration", Value: 10},
		{Kind: GateMetricPct, Metric: "flat", Value: 10}}}, noBase)
	if res.Outcome != GateOutcomePassed || len(res.Skipped) != 2 {
		t.Fatalf("delta skips = %s skipped=%d, want passed with 2 skips", res.Outcome, len(res.Skipped))
	}
	for _, s := range res.Skipped {
		if !strings.Contains(s.Reason, "cannot regress") && !strings.Contains(s.Reason, "zero") {
			t.Errorf("skip reason = %q", s.Reason)
		}
	}
	// Current value missing entirely → skipped (metricMax is the
	// fail-closed rule for absence; delta has nothing to compare).
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "absent", Value: 10}}}, base)
	if res.Outcome != GateOutcomePassed || len(res.Skipped) != 1 ||
		!strings.Contains(res.Skipped[0].Reason, "not reported") {
		t.Fatalf("delta on absent key = %+v, want one not-reported skip", res)
	}

	// The "run purged" baseline state (add-storage-analytics-retention
	// A4): a missing baseline whose earlier carrier was purged says so
	// explicitly — never the "first run" reading of a silently-vanished
	// baseline. Skipped ≠ violated either way.
	purged := gateEvalInput{Means: base.Means,
		Prev:       map[string]float64{"flat": 0},
		PrevPurged: map[string]bool{"duration": true},
		Better:     map[string]string{}}
	res = evaluateGateRules(GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "duration", Value: 10}}}, purged)
	if res.Outcome != GateOutcomePassed || len(res.Skipped) != 1 ||
		!strings.Contains(res.Skipped[0].Reason, "purged") {
		t.Fatalf("purged baseline = %+v, want one purged skip", res)
	}
	if strings.Contains(res.Skipped[0].Reason, "cannot regress") {
		t.Fatalf("purged baseline must not read as a first run: %q", res.Skipped[0].Reason)
	}
}

// TestGateHundredRules: a policy at the default cap evaluates fully —
// every rule visited, outcome correct (the adversarial policy-size
// case; the finish-path cost is pinned by TestGatesFinishPathIT).
// 100 violated rules sit exactly AT the detail cap — no truncation.
func TestGateHundredRules(t *testing.T) {
	rules := make([]GateRule, 0, 100)
	for i := 0; i < 100; i++ {
		switch i % 4 {
		case 0:
			rules = append(rules, GateRule{Kind: GateNewFails, Value: 1000})
		case 1:
			rules = append(rules, GateRule{Kind: GateBroken, Op: GateOpGte, Value: 50})
		case 2:
			rules = append(rules, GateRule{Kind: GateDuration, Value: 9e12})
		default:
			rules = append(rules, GateRule{Kind: GateMetricMax,
				Metric: fmt.Sprintf("m%d", i), Value: 9e12})
		}
	}
	if aerr := ValidateGatePolicy(&GatePolicy{Rules: rules}, DefaultGateMaxRules); aerr != nil {
		t.Fatalf("100-rule policy rejected: %s", aerr.Message)
	}
	if aerr := ValidateGatePolicy(&GatePolicy{Rules: append(rules, GateRule{Kind: GateNewFails})},
		DefaultGateMaxRules); aerr == nil {
		t.Fatal("101 rules accepted at the default cap")
	}
	counts := model.Counts{Passed: 10, Total: 10}
	res := evaluateGateRules(GatePolicy{Rules: rules}, gateEvalInput{
		Counts: counts, WallMs: 1000, Means: map[string]float64{}, Prev: map[string]float64{}})
	if res.Outcome != GateOutcomeViolated || len(res.Violated) != 25 {
		t.Fatalf("100-rule outcome = %s violated = %d, want violated with the 25 missing-metricMax rules",
			res.Outcome, len(res.Violated))
	}
	if res.ViolatedTruncated != 0 || res.SkippedTruncated != 0 {
		t.Fatalf("at-cap detail lists were truncated: %+v", res)
	}
}

// TestGateDetailTruncation: the stored result's per-rule DETAIL lists
// are bounded at maxGateDetailEntries — every rule is still evaluated
// and counted (outcome + payload scalars stay true); only the detail
// entries beyond the cap are dropped, with the dropped counts noted in
// the JSON (the operator-raised max_rules=10000 posture).
func TestGateDetailTruncation(t *testing.T) {
	mk := func(n int, kind string) []GateRule {
		rules := make([]GateRule, 0, n)
		for i := 0; i < n; i++ {
			rules = append(rules, GateRule{Kind: kind, Metric: fmt.Sprintf("%s%d", kind, i), Value: 1})
		}
		return rules
	}
	in := gateEvalInput{Counts: model.Counts{Passed: 1, Total: 1},
		Means: map[string]float64{}, Prev: map[string]float64{}}
	// 150 violated (metricMax on unreported keys — fail-closed) + 150
	// skipped (delta on unreported keys): both detail lists cut to the
	// cap with the dropped counts noted.
	res := evaluateGateRules(GatePolicy{Rules: append(mk(150, GateMetricMax),
		mk(150, GateMetricPct)...)}, in)
	if res.Outcome != GateOutcomeViolated {
		t.Fatalf("outcome = %s, want violated (evaluation visits every rule)", res.Outcome)
	}
	if len(res.Violated) != maxGateDetailEntries || res.ViolatedTruncated != 50 {
		t.Fatalf("violated detail = %d truncated = %d, want %d kept + 50 noted",
			len(res.Violated), res.ViolatedTruncated, maxGateDetailEntries)
	}
	if len(res.Skipped) != maxGateDetailEntries || res.SkippedTruncated != 50 {
		t.Fatalf("skipped detail = %d truncated = %d, want %d kept + 50 noted",
			len(res.Skipped), res.SkippedTruncated, maxGateDetailEntries)
	}
	// The kept detail is the FRONT of the ordered list (index 99 is the
	// last kept violation; 100..149 dropped) — evidence order preserved.
	if last := res.Violated[len(res.Violated)-1]; last.Index != maxGateDetailEntries-1 {
		t.Fatalf("last kept violation index = %d, want %d", last.Index, maxGateDetailEntries-1)
	}
	// Serialized bound + the truncation note rides the JSON.
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > maxGatePolicyBytes {
		t.Fatalf("stored result = %d bytes, want it bounded by the policy document bound", len(raw))
	}
	for _, want := range []string{`"violatedTruncated":50`, `"skippedTruncated":50`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("stored JSON lacks %s: %s", want, raw)
		}
	}
	// The event payload's flat scalars stay TRUE to the full evaluation.
	payload := GateEventPayload(&res, in.Counts, false)
	if payload["violatedCount"] != 150 || payload["skippedCount"] != 150 {
		t.Fatalf("payload counts = %v/%v, want the true 150/150",
			payload["violatedCount"], payload["skippedCount"])
	}
	if payload["violatedTruncated"] != 50 || payload["skippedTruncated"] != 50 {
		t.Fatalf("payload truncation notes = %v/%v", payload["violatedTruncated"], payload["skippedTruncated"])
	}
	// Exactly at the cap: no drop, no note.
	res2 := evaluateGateRules(GatePolicy{Rules: mk(100, GateMetricMax)}, in)
	if len(res2.Violated) != 100 || res2.ViolatedTruncated != 0 {
		t.Fatalf("at-cap detail = %d truncated = %d, want 100 + 0", len(res2.Violated), res2.ViolatedTruncated)
	}
	if raw2, _ := json.Marshal(res2); strings.Contains(string(raw2), "runcated") {
		t.Fatalf("at-cap result notes truncation: %s", raw2)
	}
}

// TestGatesDurationWallMsFromCreatedAt: the wall time is the RAW ms
// delta between the finish moment and created_at (both unix ms). A run
// backdated 11 minutes violates a 10-minute duration gate with actual
// ≈ 660000ms — the pin that caught the /1e6 division (it reported 0.66).
func TestGatesDurationWallMsFromCreatedAt(t *testing.T) {
	s := newBareService(t)
	putPolicy(t, s, "proj", GatePolicy{Rules: []GateRule{
		{Kind: GateDuration, Value: 600000}, // 10 min
	}})
	runID := uploadLive(t, s, "gate-duration#1", mkResult("a", "case-a", "passed"))
	backdate := time.Now().UnixMilli() - 11*60*1000
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`UPDATE testruns SET created_at = ? WHERE id = ?`), backdate, runID); err != nil {
		t.Fatalf("backdate created_at: %v", err)
	}
	view := finishRun(t, s, runID)
	if view.Gate == nil || view.Gate.Outcome != GateOutcomeViolated || len(view.Gate.Violated) != 1 {
		t.Fatalf("duration gate = %+v, want one violated duration rule", view.Gate)
	}
	if actual := *view.Gate.Violated[0].Actual; actual < 660000 || actual > 720000 {
		t.Fatalf("wall time = %v ms, want ~660000 (11 min) — a /1e6 division would report 0.66", actual)
	}
	if !strings.Contains(view.Gate.Violated[0].Reason, "660") {
		t.Fatalf("violation reason = %q, want the observed wall time in ms", view.Gate.Violated[0].Reason)
	}

	// Control: a fresh run's sub-second wall time passes the same gate.
	run2 := uploadLive(t, s, "gate-duration#2", mkResult("b", "case-b", "passed"))
	view2 := finishRun(t, s, run2)
	if view2.Gate == nil || view2.Gate.Outcome != GateOutcomePassed {
		t.Fatalf("fresh-run gate = %+v, want passed (wall time is milliseconds)", view2.Gate)
	}
}

// --- finish-transaction seam ---------------------------------------------------

// putPolicy writes the project's policy directly (unit tests bypass the
// HTTP surface; the IT covers the route). The project row is ensured
// first — the policy's FK needs it and some tests put the policy
// BEFORE the first upload auto-creates the project.
func putPolicy(t *testing.T, s *Service, project string, p GatePolicy) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)
		 ON CONFLICT(id) DO NOTHING`), project, project); err != nil {
		t.Fatalf("ensure project: %v", err)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO gate_policies (project_id, policy_json, updated_at, updated_by)
		 VALUES (?, ?, 1, 'test')
		 ON CONFLICT(project_id) DO UPDATE SET policy_json = excluded.policy_json`),
		project, string(raw)); err != nil {
		t.Fatalf("put policy: %v", err)
	}
}

// gateRow reads the stored gate columns.
func gateRow(t *testing.T, s *Service, testRunID string) (outcome, js string) {
	t.Helper()
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COALESCE(gate_outcome,''), COALESCE(gate_json,'') FROM testruns WHERE id = ?`),
		testRunID).Scan(&outcome, &js); err != nil {
		t.Fatalf("gate row: %v", err)
	}
	return outcome, js
}

// outboxCount counts events of one type for a run.
func outboxCount(t *testing.T, s *Service, testRunID, typ string) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE testrun_id = ? AND event_type = ?`),
		testRunID, typ).Scan(&n); err != nil {
		t.Fatalf("outbox count: %v", err)
	}
	return n
}

// TestGatesFinishReportOnlyNeverMutates: a violated policy with
// downgrade=false stores the outcome and fires the event, and the
// verdict + counters are EXACTLY the snapshot values.
func TestGatesFinishReportOnlyNeverMutates(t *testing.T) {
	s := newBareService(t)
	putPolicy(t, s, "proj", GatePolicy{Rules: []GateRule{
		{Kind: GateNewFails, Value: 0}, // any unknown fail violates
	}})
	runID := uploadLive(t, s, "gate-report-only#1",
		mkResult("a", "case-a", "failed"), mkResult("b", "case-b", "passed"))
	view := finishRun(t, s, runID)

	// The verdict is the plain snapshot: failed (an unknown fail exists —
	// the gate did not make it failed, the result did). Report-only means
	// the gate ADDS the outcome, never touches verdict/counters.
	if view.Verdict != "failed" || view.Counts.NewFails != 1 {
		t.Fatalf("view = %s newFails=%d, want failed 1", view.Verdict, view.Counts.NewFails)
	}
	if view.Gate == nil || view.Gate.Outcome != GateOutcomeViolated {
		t.Fatalf("view gate = %+v, want violated", view.Gate)
	}
	if len(view.Gate.Violated) != 1 || view.Gate.Violated[0].Rule.Kind != GateNewFails {
		t.Fatalf("violated = %+v, want one newFails rule", view.Gate.Violated)
	}
	if len(view.Gate.Rules) != 1 {
		t.Fatalf("rule snapshot = %d rules, want 1", len(view.Gate.Rules))
	}
	outcome, js := gateRow(t, s, runID)
	if outcome != GateOutcomeViolated || !strings.Contains(js, `"newFails"`) {
		t.Fatalf("stored gate = %s %s", outcome, js)
	}
	if n := outboxCount(t, s, runID, GateOutcomeEvent); n != 1 {
		t.Fatalf("gate.outcome events = %d, want 1", n)
	}
}

// TestGatesFinishEventsSequenced: the explicit-finish transaction's two
// outbox events (gate.outcome + testrun.finished) carry ids from ONE
// EventSequencer — the ids.go contract for multi-event transactions.
// Both are minted in the same millisecond; the sequencer gives them a
// shared ms+nonce prefix and a strictly increasing seq, so consumers
// replaying by id (SSE resume, webhooks) see the emission order,
// gate.outcome first. Per-event ids.NewEvent ids share no prefix and
// order 50/50 on their random suffixes — the shared-prefix + lexical-
// order pin catches that regression deterministically, no coin flip.
func TestGatesFinishEventsSequenced(t *testing.T) {
	s := newBareService(t)
	putPolicy(t, s, "proj", GatePolicy{Rules: []GateRule{
		{Kind: GateNewFails, Value: 0},
	}})
	runID := uploadLive(t, s, "gate-seq#1", mkResult("a", "case-a", "passed"))
	finishRun(t, s, runID)

	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT id, event_type FROM event_outbox
		 WHERE testrun_id = ? AND event_type IN (?, ?)`),
		runID, GateOutcomeEvent, events.TestRunFinished)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	byType := map[string]string{} // event_type → id
	for rows.Next() {
		var id, typ string
		if err := rows.Scan(&id, &typ); err != nil {
			t.Fatal(err)
		}
		byType[typ] = id
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(byType) != 2 {
		t.Fatalf("outbox events = %v, want exactly gate.outcome + testrun.finished", byType)
	}
	gateID, finID := byType[GateOutcomeEvent], byType[events.TestRunFinished]
	// One sequencer ⇒ one shared 48-bit nonce (hex chars 12–24, after
	// the 48-bit ms prefix): ids.NewEvent suffixes are pure random, so
	// a shared nonce is proof both came from the SAME sequencer. (The
	// ms prefix itself may tick forward mid-transaction — Next clamps
	// only backward steps — so the prefix is deliberately NOT asserted.)
	if gateID[12:24] != finID[12:24] {
		t.Fatalf("ids share no sequencer nonce (per-event ids?): gate=%s finished=%s", gateID, finID)
	}
	// Emission order = lexical order, structurally: the trailing seq is
	// strictly increasing in mint order (and the ms prefix never steps
	// back), so gate.outcome replays before testrun.finished, always.
	gateSeq, finSeq := mustSeq(t, gateID), mustSeq(t, finID)
	if gateSeq >= finSeq {
		t.Fatalf("sequencer seqs not increasing: gate=%d finished=%d (%s / %s)", gateSeq, finSeq, gateID, finID)
	}
	if gateID >= finID {
		t.Fatalf("replay order broken: gate.outcome id %s sorts at/after testrun.finished id %s", gateID, finID)
	}
}

// mustSeq decodes an EventSequencer id's trailing 32-bit sequence
// number (last 8 hex chars).
func mustSeq(t *testing.T, id string) uint32 {
	t.Helper()
	v, err := strconv.ParseUint(id[24:], 16, 32)
	if err != nil {
		t.Fatalf("id %s: trailing seq not sequencer-shaped: %v", id, err)
	}
	return uint32(v)
}

// TestGatesDowngradeOptIn: downgrade=true flips a passing run's stored
// verdict to failed inside the same transaction; the counters stay
// truthful (zero fails) and the finished event carries the downgrade.
func TestGatesDowngradeOptIn(t *testing.T) {
	s := newBareService(t)
	putPolicy(t, s, "proj", GatePolicy{Downgrade: true, Rules: []GateRule{
		// Deterministic violation: metricMax on a key the run never
		// reports is fail-closed (a duration gate would race the test's
		// own sub-millisecond wall time).
		{Kind: GateMetricMax, Metric: "p95", Value: 100},
	}})
	runID := uploadLive(t, s, "gate-downgrade#1", mkResult("a", "case-a", "passed"))
	view := finishRun(t, s, runID)

	if view.Verdict != "failed" {
		t.Fatalf("verdict = %q, want failed (downgraded)", view.Verdict)
	}
	if view.Counts.Failed != 0 || view.Counts.Passed != 1 || view.Counts.NewFails != 0 {
		t.Fatalf("counters mutated: %+v — downgrade rewrites the VERDICT, never the counters", view.Counts)
	}
	if view.Gate == nil || view.Gate.Outcome != GateOutcomeViolated || !view.Gate.Downgrade {
		t.Fatalf("gate = %+v, want violated+downgrade", view.Gate)
	}
	var coarse string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT verdict FROM testruns WHERE id = ?`), runID).Scan(&coarse); err != nil {
		t.Fatal(err)
	}
	if coarse != "failed" {
		t.Fatalf("stored coarse verdict = %q, want failed", coarse)
	}
	// The finished event presents failed (post-downgrade view).
	var payload string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT payload FROM event_outbox WHERE testrun_id = ? AND event_type = 'testrun.finished'`),
		runID).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(payload, `"verdict":"failed"`) || !strings.Contains(payload, `"gate"`) {
		t.Fatalf("finished payload lacks the downgraded verdict/gate block: %s", payload)
	}
}

// TestGatesDowngradeOnlyPassed: an already-failing (or unstable) run is
// NEVER re-verdicted by the downgrade — only passed→failed is the
// recorded semantics.
func TestGatesDowngradeOnlyPassed(t *testing.T) {
	s := newBareService(t)
	putPolicy(t, s, "proj", GatePolicy{Downgrade: true, Rules: []GateRule{
		{Kind: GateNewFails, Value: 0},
	}})
	runID := uploadLive(t, s, "gate-downgrade-fail#1", mkResult("a", "case-a", "failed"))
	view := finishRun(t, s, runID)
	if view.Verdict != "failed" || view.Counts.NewFails != 1 {
		t.Fatalf("failing run view = %+v — downgrade must not touch it", view)
	}
	if view.Gate == nil || view.Gate.Outcome != GateOutcomeViolated {
		t.Fatalf("gate = %+v", view.Gate)
	}
}

// TestGatesNoPolicyNoOutcome: a project without a policy finishes with
// gate_outcome ” and no gate.outcome event; the view omits the block.
func TestGatesNoPolicyNoOutcome(t *testing.T) {
	s := newBareService(t)
	runID := uploadLive(t, s, "gate-none#1", mkResult("a", "case-a", "passed"))
	view := finishRun(t, s, runID)
	if view.Gate != nil {
		t.Fatalf("gate block = %+v, want nil", view.Gate)
	}
	outcome, js := gateRow(t, s, runID)
	if outcome != "" || js != "" {
		t.Fatalf("stored gate = %q %q, want empty", outcome, js)
	}
	if n := outboxCount(t, s, runID, GateOutcomeEvent); n != 0 {
		t.Fatalf("gate.outcome events = %d, want 0", n)
	}
}

// TestGatesPassedOutcome: a policy that passes stores passed + fires
// the event (the event family is for EVERY evaluation, not violations).
func TestGatesPassedOutcome(t *testing.T) {
	s := newBareService(t)
	putPolicy(t, s, "proj", GatePolicy{Rules: []GateRule{
		{Kind: GateNewFails, Value: 5},
	}})
	runID := uploadLive(t, s, "gate-pass#1", mkResult("a", "case-a", "passed"))
	view := finishRun(t, s, runID)
	if view.Gate == nil || view.Gate.Outcome != GateOutcomePassed || len(view.Gate.Violated) != 0 {
		t.Fatalf("gate = %+v, want passed with no violations", view.Gate)
	}
	if n := outboxCount(t, s, runID, GateOutcomeEvent); n != 1 {
		t.Fatalf("gate.outcome events = %d, want 1 (passed outcomes fire too)", n)
	}
}

// TestGatesStragglerNeverReEvaluates: a policy landed AFTER the finish
// (or was edited) — a straggler batch on the finished run never
// evaluates or rewrites the gate columns (snapshot law).
func TestGatesStragglerNeverReEvaluates(t *testing.T) {
	s := newBareService(t)
	ref := "gate-straggler#1"
	runID := uploadLive(t, s, ref, mkResult("a", "case-a", "passed"))
	finishRun(t, s, runID)
	if outcome, _ := gateRow(t, s, runID); outcome != "" {
		t.Fatalf("no-policy finish stored gate outcome %q", outcome)
	}
	// The policy appears AFTER the finish: the run predates it.
	putPolicy(t, s, "proj", GatePolicy{Rules: []GateRule{{Kind: GateNewFails, Value: 0}}})
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: ref, Live: true,
		Files: []FileInput{mkResult("late", "case-late", "failed")},
	})
	if aerr != nil {
		t.Fatalf("straggler batch: %d %s", aerr.Status, aerr.Message)
	}
	if res.TestRunID != runID {
		t.Fatalf("straggler created run %s", res.TestRunID)
	}
	if outcome, js := gateRow(t, s, runID); outcome != "" || js != "" {
		t.Fatalf("straggler evaluated gates: outcome=%q json=%q — the gate snapshot is frozen at finish", outcome, js)
	}
	if n := outboxCount(t, s, runID, GateOutcomeEvent); n != 0 {
		t.Fatalf("gate.outcome events = %d, want 0", n)
	}
	// Idempotent re-finish: same freeze.
	finishRun(t, s, runID)
	if outcome, _ := gateRow(t, s, runID); outcome != "" {
		t.Fatalf("re-finish evaluated gates: %q", outcome)
	}
}

// seedRunMetric inserts one run-scope metric summary row (the
// perf-metrics store shape; values chosen, not extracted).
func seedRunMetric(t *testing.T, s *Service, project, testRunID, name string, cnt int64, mean float64) {
	t.Helper()
	id := fmt.Sprintf("ms-%s-%s", testRunID, name)
	if len(id) > 100 { // keep ids stable-ish for very long run ids
		id = id[:100]
	}
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(`
		INSERT INTO metric_run_summaries (id, project_id, testrun_id, case_id, name, unit,
			identity_json, cnt, min, max, mean, last_at, updated_at, scope)
		VALUES (?, ?, ?, '', ?, 'ms', '{}', ?, ?, ?, ?, 1, 1, 'run')
		ON CONFLICT(testrun_id, case_id, name, identity_json) DO UPDATE SET
			cnt = excluded.cnt, mean = excluded.mean, min = excluded.min, max = excluded.max`),
		id, project, testRunID, name, cnt, mean, mean, mean); err != nil {
		t.Fatalf("seed metric summary: %v", err)
	}
}

// TestGatesMetricRulesAtFinish: metricMax over the run's per-key mean,
// and metricMaxDeltaPercent against the previous run's mean — the
// baseline is the most recent EARLIER run carrying the key.
func TestGatesMetricRulesAtFinish(t *testing.T) {
	s := newBareService(t)
	// Run 1 (baseline): duration mean 1000.
	run1 := uploadLive(t, s, "gate-metric#1", mkResult("a", "case-a", "passed"))
	seedRunMetric(t, s, "proj", run1, "duration", 2, 1000)
	finishRun(t, s, run1)

	// Run 2: duration mean 1250 (a +25% regression); gate at 10%.
	putPolicy(t, s, "proj", GatePolicy{Rules: []GateRule{
		{Kind: GateMetricMax, Metric: "duration", Value: 1200},
		{Kind: GateMetricPct, Metric: "duration", Value: 10},
	}})
	run2 := uploadLive(t, s, "gate-metric#2", mkResult("a", "case-a", "passed"))
	seedRunMetric(t, s, "proj", run2, "duration", 2, 1250)
	view := finishRun(t, s, run2)

	if view.Gate == nil || view.Gate.Outcome != GateOutcomeViolated {
		t.Fatalf("gate = %+v, want violated", view.Gate)
	}
	if len(view.Gate.Violated) != 2 {
		t.Fatalf("violated = %d rules, want 2 (max + delta)", len(view.Gate.Violated))
	}
	kinds := map[string]bool{}
	for _, v := range view.Gate.Violated {
		kinds[v.Rule.Kind] = true
	}
	if !kinds[GateMetricMax] || !kinds[GateMetricPct] {
		t.Fatalf("violated kinds = %v, want metricMax + metricMaxDeltaPercent", kinds)
	}
	// First-run delta posture: run1 (before the policy existed) has no
	// outcome; a delta rule on a run with NO baseline skips. Pin via a
	// third key with no history.
	putPolicy(t, s, "proj", GatePolicy{Rules: []GateRule{
		{Kind: GateMetricPct, Metric: "fresh", Value: 10}}})
	run3 := uploadLive(t, s, "gate-metric#3", mkResult("a", "case-a", "passed"))
	seedRunMetric(t, s, "proj", run3, "fresh", 1, 42)
	view3 := finishRun(t, s, run3)
	if view3.Gate == nil || view3.Gate.Outcome != GateOutcomePassed || len(view3.Gate.Skipped) != 1 {
		t.Fatalf("first-run delta = %+v, want passed with one skip", view3.Gate)
	}
}

// TestGateEventPayloadShape pins the gate.outcome payload's flat,
// predicate-friendly top level.
func TestGateEventPayloadShape(t *testing.T) {
	counts := model.Counts{Passed: 2, Total: 2}
	res := GateResult{Outcome: GateOutcomeViolated, Downgrade: true,
		Rules:    []GateRule{{Kind: GateDuration, Value: 1}},
		Violated: []GateViolation{{Index: 0, Rule: GateRule{Kind: GateDuration, Value: 1}, Reason: "r"}},
	}
	payload := GateEventPayload(&res, counts, true)
	if payload["outcome"] != "violated" || payload["verdict"] != "failed" ||
		payload["violatedCount"] != 1 || payload["skippedCount"] != 0 {
		t.Fatalf("payload scalars = %v %v %v %v", payload["outcome"], payload["verdict"],
			payload["violatedCount"], payload["skippedCount"])
	}
	if payload["downgraded"] != true {
		t.Fatalf("downgraded = %v, want true", payload["downgraded"])
	}
}

// TestGateResultRoundTrip: the stored JSON decodes back (the view's
// ParseGateResult) and empty/corrupt rows degrade to nil.
func TestGateResultRoundTrip(t *testing.T) {
	res := GateResult{Outcome: GateOutcomePassed, Rules: []GateRule{{Kind: GateNewFails, Value: 1}}}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	back := ParseGateResult(string(raw))
	if back == nil || back.Outcome != GateOutcomePassed || len(back.Rules) != 1 {
		t.Fatalf("round trip = %+v", back)
	}
	if ParseGateResult("") != nil || ParseGateResult("{nope") != nil {
		t.Fatal("empty/corrupt rows must degrade to nil, never error a read")
	}
}
