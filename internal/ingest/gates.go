// Quality-gate seam (openspec add-quality-gates). A gate policy is one
// ordered rule list per project; it is evaluated ONCE per run, inside
// the verdict-snapshot transaction on every finish path, and the
// outcome is stored on the run and frozen by the same snapshot law
// (add-run-verdict-known-fails): straggler batches and idempotent
// re-finishes never re-evaluate. The outcome is REPORTED — a violated
// gate mutates the verdict only when the policy explicitly opts in
// (downgrade: true, default false; the recorded user decision).
//
// Rule inputs are the three existing finish-time fact planes: the
// stored snapshot counters (run-verdict), the run-anchored per-key
// metric aggregates + their previous-run baselines (perf-metrics), and
// the run wall time (the duration histogram's measure). Nothing here
// recomputes or rewrites those facts.
package ingest

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/model"
)

// Gate outcome values (testruns.gate_outcome CHECK set). ” = the run
// finished with no policy — never conflated with passed.
const (
	GateOutcomePassed   = "passed"
	GateOutcomeViolated = "violated"

	// GateOutcomeEvent is the canonical event type fired whenever a
	// policy evaluated at finish (passed or violated). It joins the
	// notify + plugin subscribable sets (both declarations).
	GateOutcomeEvent = "gate.outcome"
)

// Rule kinds. Counter kinds read the finish-snapshot counters;
// duration reads the run wall time; metric kinds read the run-anchored
// per-key aggregates (perf-metrics).
const (
	GateNewFails   = "newFails"
	GateKnownFails = "knownFails"
	GateFailed     = "failed"
	GateBroken     = "broken"
	GateDuration   = "duration"
	GateMetricMax  = "metricMax"
	GateMetricPct  = "metricMaxDeltaPercent"
)

// Rule comparison ops ("" = gt, the default).
const (
	GateOpGt  = "gt"
	GateOpGte = "gte"
)

// DefaultGateMaxRules caps one policy's rule count (the [gates]
// max_rules knob's default; the settings-import path validates against
// this when no server config is at hand).
const DefaultGateMaxRules = 100

// maxGatePolicyBytes bounds the stored policy document.
const maxGatePolicyBytes = 64 << 10

// maxGateDetailEntries caps the per-rule DETAIL lists (violated/skipped
// entries with reasons) in a stored result and the gate.outcome payload.
// The rules snapshot is bounded transitively by maxGatePolicyBytes at PUT
// time; the detail lists were not — at the operator-raised cap
// (max_rules up to 10000) an all-violating policy would serialize
// megabytes of reasons onto EVERY finished run row and event. Every rule
// is still evaluated; the counts (outcome, violatedCount, skippedCount)
// stay true to the full evaluation — only the detail list is cut, with
// the dropped counts noted in the JSON (violatedTruncated/skippedTruncated).
const maxGateDetailEntries = 100

// GateRule is one ordered rule: a comparison of a named quantity
// against a threshold.
type GateRule struct {
	Kind   string  `json:"kind"`
	Metric string  `json:"metric,omitempty"` // metric key (metric* kinds only)
	Op     string  `json:"op,omitempty"`     // gt (default) | gte
	Value  float64 `json:"value"`
}

// GatePolicy is the per-project policy document (gate_policies.policy_json).
type GatePolicy struct {
	Rules     []GateRule `json:"rules"`
	Downgrade bool       `json:"downgrade"`
}

// GateViolation is one violated rule with the observed value and a
// human-readable reason (surfaced in payloads, CSVs and notifications).
type GateViolation struct {
	Index  int      `json:"index"`
	Rule   GateRule `json:"rule"`
	Actual *float64 `json:"actual,omitempty"` // observed value (absent when the input was missing)
	Reason string   `json:"reason"`
}

// GateSkip is one rule that could not be evaluated (delta rules
// without a usable baseline). Skipped ≠ violated — a first run never
// blocks on a rule that has nothing to compare against.
type GateSkip struct {
	Index  int      `json:"index"`
	Rule   GateRule `json:"rule"`
	Reason string   `json:"reason"`
}

// GateResult is the stored evaluation outcome (testruns.gate_json):
// the verdict of the ordered list plus the evaluated rule SNAPSHOT —
// history stays self-contained when the policy is later edited or
// deleted (the snapshot law).
type GateResult struct {
	Outcome   string          `json:"outcome"` // passed | violated
	Downgrade bool            `json:"downgrade"`
	Rules     []GateRule      `json:"rules"`
	Violated  []GateViolation `json:"violated,omitempty"`
	Skipped   []GateSkip      `json:"skipped,omitempty"`
	// Truncation notes: with an operator-raised [gates] max_rules the
	// violated/skipped detail lists carry at most maxGateDetailEntries
	// entries; these counts say how many were dropped. The outcome and
	// the event's violatedCount/skippedCount scalars are always the TRUE
	// totals — evaluation visits every rule regardless of this cap.
	ViolatedTruncated int `json:"violatedTruncated,omitempty"`
	SkippedTruncated  int `json:"skippedTruncated,omitempty"`
}

// GatePolicyView is the policy CRUD surface (row + bookkeeping).
type GatePolicyView struct {
	ProjectID string     `json:"projectId"`
	Rules     []GateRule `json:"rules"`
	Downgrade bool       `json:"downgrade"`
	UpdatedAt int64      `json:"updatedAt"`
	UpdatedBy string     `json:"updatedBy,omitempty"`
}

func gateRuleKindValid(kind string) bool {
	switch kind {
	case GateNewFails, GateKnownFails, GateFailed, GateBroken,
		GateDuration, GateMetricMax, GateMetricPct:
		return true
	}
	return false
}

func gateMetricKind(kind string) bool { return kind == GateMetricMax || kind == GateMetricPct }

// ValidateGatePolicy checks one policy against its shapes and the
// rule cap, returning a 400-shaped APIError naming the violated index.
// An empty rule list is refused (no policy ≠ empty policy: absence is
// DELETE's job, and "no rules" must never silently mean "no gates").
func ValidateGatePolicy(p *GatePolicy, maxRules int) *APIError {
	if maxRules <= 0 {
		maxRules = DefaultGateMaxRules
	}
	if len(p.Rules) == 0 {
		return apiErr(400, "bad-gate-policy",
			"a gate policy needs at least one rule (an empty list is the absence of a policy — DELETE it instead)", "")
	}
	if len(p.Rules) > maxRules {
		return apiErr(400, "bad-gate-policy",
			fmt.Sprintf("policy carries %d rules; the deployment caps one policy at %d (gates.max_rules)",
				len(p.Rules), maxRules), "")
	}
	for i, r := range p.Rules {
		where := fmt.Sprintf("rules[%d]", i)
		if !gateRuleKindValid(r.Kind) {
			return apiErr(400, "bad-gate-policy",
				fmt.Sprintf("%s: kind %q is not a gate kind (newFails|knownFails|failed|broken|duration|metricMax|metricMaxDeltaPercent)", where, r.Kind), "")
		}
		switch r.Op {
		case "", GateOpGt, GateOpGte:
		default:
			return apiErr(400, "bad-gate-policy",
				fmt.Sprintf("%s: op %q must be gt or gte", where, r.Op), "")
		}
		if math.IsNaN(r.Value) || math.IsInf(r.Value, 0) {
			return apiErr(400, "bad-gate-policy",
				fmt.Sprintf("%s: value must be a finite number", where), "")
		}
		if r.Value < 0 {
			return apiErr(400, "bad-gate-policy",
				fmt.Sprintf("%s: value must be >= 0, got %g", where, r.Value), "")
		}
		if r.Kind == GateDuration && r.Value == 0 {
			return apiErr(400, "bad-gate-policy",
				fmt.Sprintf("%s: a duration gate needs a positive value in milliseconds", where), "")
		}
		if gateMetricKind(r.Kind) {
			if r.Metric == "" {
				return apiErr(400, "bad-gate-policy",
					fmt.Sprintf("%s: kind %s needs the metric key it gates", where, r.Kind), "")
			}
			if len(r.Metric) > 128 || strings.ContainsAny(r.Metric, " \t\r\n\x00") {
				return apiErr(400, "bad-gate-policy",
					fmt.Sprintf("%s: metric %q must be a metric key (1-128 chars, no whitespace)", where, r.Metric), "")
			}
		}
	}
	return nil
}

// --- policy store (CRUD on gate_policies) ---------------------------------------

// SaveGatePolicy validates and replaces the project's policy
// (whole-list replace: order IS the policy).
func (s *Service) SaveGatePolicy(ctx context.Context, org, project string, actor string,
	p GatePolicy, maxRules int) (*GatePolicyView, *APIError) {
	if aerr := ValidateGatePolicy(&p, maxRules); aerr != nil {
		return nil, aerr
	}
	if aerr := s.projectExistsGate(ctx, project); aerr != nil {
		return nil, aerr
	}
	raw, err := json.Marshal(p)
	if err != nil || len(raw) > maxGatePolicyBytes {
		return nil, apiErr(400, "bad-gate-policy", "policy document exceeds the size bound", "")
	}
	now := time.Now().UnixMilli()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO gate_policies (org_id, project_id, policy_json, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(project_id) DO UPDATE SET policy_json = excluded.policy_json,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		org, project, string(raw), now, actor); err != nil {
		return nil, s.internalErr(err)
	}
	return &GatePolicyView{ProjectID: project, Rules: p.Rules, Downgrade: p.Downgrade,
		UpdatedAt: now, UpdatedBy: actor}, nil
}

// LoadGatePolicy loads the project's policy (nil, nil when none).
func (s *Service) LoadGatePolicy(ctx context.Context, org, project string) (*GatePolicyView, *APIError) {
	var raw string
	var view GatePolicyView
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT policy_json, updated_at, updated_by FROM gate_policies WHERE project_id = ?`),
		project).Scan(&raw, &view.UpdatedAt, &view.UpdatedBy)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, s.internalErr(err)
	}
	var p GatePolicy
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, s.internalErr(fmt.Errorf("gate policy for %s: %w", project, err))
	}
	view.ProjectID, view.Rules, view.Downgrade = project, p.Rules, p.Downgrade
	return &view, nil
}

// DeleteGatePolicy removes the policy (404 when absent).
func (s *Service) DeleteGatePolicy(ctx context.Context, org, project string) *APIError {
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM gate_policies WHERE project_id = ?`), project)
	if err != nil {
		return s.internalErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apiErr(404, "gate-policy-not-found",
			fmt.Sprintf("project %q has no gate policy", project), "")
	}
	return nil
}

// projectExistsGate 404s unknown projects (the settings-surface
// posture: these endpoints are per-project, not existence oracles).
func (s *Service) projectExistsGate(ctx context.Context, project string) *APIError {
	var one int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM projects WHERE id = ?`), project).Scan(&one); err == sql.ErrNoRows {
		return apiErr(404, "project-not-found",
			fmt.Sprintf("project %q does not exist", project), "")
	} else if err != nil {
		return s.internalErr(err)
	}
	return nil
}

// --- evaluation -----------------------------------------------------------------

// gateEvalInput is everything the pure evaluator sees — assembled by
// EvaluateGatesAtFinish from the finish transaction.
type gateEvalInput struct {
	Counts     model.Counts
	WallMs     float64            // finished - created, floored at 0
	Means      map[string]float64 // this run's run-scope per-key means
	Prev       map[string]float64 // baseline per-key means (present keys only)
	PrevPurged map[string]bool    // keys whose earlier carrier was purged (run-purge tombstones) — the "run purged" state (add-storage-analytics-retention A4): the baseline skip then says purged, never "first run"
	Better     map[string]string  // better direction per key ("" = unset → lower)
}

// gateOp applies the rule's comparison.
func gateOp(op string, actual, threshold float64) bool {
	if op == GateOpGte {
		return actual >= threshold
	}
	return actual > threshold
}

func gateCmpText(op string, threshold float64) string {
	if op == GateOpGte {
		return fmt.Sprintf(">= %s", gateNum(threshold))
	}
	return fmt.Sprintf("> %s", gateNum(threshold))
}

// gateNum renders a threshold compactly (1234 not 1234.000000).
func gateNum(v float64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.4f", v), "0"), ".")
}

// evaluateGateRules is the pure evaluation: ordered rules in, result
// out. Missing-data posture (pinned, spec):
//   - metricMax on an unreported key → VIOLATED (fail-closed: absent
//     evidence does not satisfy a gate; a typo'd key surfaces at once)
//   - metricMaxDeltaPercent without a current value or usable baseline
//     (no earlier run carries the key, or its mean is 0) → SKIPPED
//
// Delta math mirrors the metrics Delta surface: pct = (mean − base) /
// |base| · 100; violated when the WORSE-direction change exceeds value
// (increase under better=lower-or-unset, decrease under better=higher).
func evaluateGateRules(p GatePolicy, in gateEvalInput) GateResult {
	res := GateResult{Outcome: GateOutcomePassed, Downgrade: p.Downgrade,
		Rules: append([]GateRule(nil), p.Rules...)}
	for i, r := range p.Rules {
		switch r.Kind {
		case GateNewFails, GateKnownFails, GateFailed, GateBroken:
			var actual float64
			switch r.Kind {
			case GateNewFails:
				actual = float64(in.Counts.NewFails)
			case GateKnownFails:
				actual = float64(in.Counts.KnownFails)
			case GateFailed:
				actual = float64(in.Counts.Failed)
			case GateBroken:
				actual = float64(in.Counts.Broken)
			}
			if gateOp(r.Op, actual, r.Value) {
				v := actual
				res.Violated = append(res.Violated, GateViolation{Index: i, Rule: r, Actual: &v,
					Reason: fmt.Sprintf("%s is %s but the gate allows %s",
						r.Kind, gateNum(actual), gateCmpText(r.Op, r.Value))})
			}
		case GateDuration:
			if gateOp(r.Op, in.WallMs, r.Value) {
				v := in.WallMs
				res.Violated = append(res.Violated, GateViolation{Index: i, Rule: r, Actual: &v,
					Reason: fmt.Sprintf("run wall time %s ms is %s but the gate allows %s ms",
						gateNum(in.WallMs), gateCmpText(r.Op, r.Value), gateNum(r.Value))})
			}
		case GateMetricMax:
			mean, ok := in.Means[r.Metric]
			if !ok {
				res.Violated = append(res.Violated, GateViolation{Index: i, Rule: r,
					Reason: fmt.Sprintf("metric %q was not reported by this run (a gate on absent evidence is not satisfied)", r.Metric)})
				continue
			}
			if gateOp(r.Op, mean, r.Value) {
				v := mean
				res.Violated = append(res.Violated, GateViolation{Index: i, Rule: r, Actual: &v,
					Reason: fmt.Sprintf("metric %q mean %s violates the gate's %s",
						r.Metric, gateNum(mean), gateCmpText(r.Op, r.Value))})
			}
		case GateMetricPct:
			mean, ok := in.Means[r.Metric]
			if !ok {
				res.Skipped = append(res.Skipped, GateSkip{Index: i, Rule: r,
					Reason: fmt.Sprintf("metric %q was not reported by this run — no delta to evaluate", r.Metric)})
				continue
			}
			base, ok := in.Prev[r.Metric]
			if !ok {
				// The "run purged" state (add-storage-analytics-retention A4):
				// a missing baseline is NOT always a first run — when the earlier
				// carrier was purged by retention the skip says so explicitly
				// (never a silently-vanished baseline reading as "first run").
				if in.PrevPurged[r.Metric] {
					res.Skipped = append(res.Skipped, GateSkip{Index: i, Rule: r,
						Reason: fmt.Sprintf("the previous run carrying metric %q was purged (retention; state: purged) — no baseline survives: pin runs or widen retention to keep baselines", r.Metric)})
					continue
				}
				res.Skipped = append(res.Skipped, GateSkip{Index: i, Rule: r,
					Reason: fmt.Sprintf("no earlier run carries metric %q — a first run cannot regress", r.Metric)})
				continue
			}
			if base == 0 {
				res.Skipped = append(res.Skipped, GateSkip{Index: i, Rule: r,
					Reason: fmt.Sprintf("baseline mean of metric %q is zero — the delta is undefined", r.Metric)})
				continue
			}
			pct := (mean - base) / math.Abs(base) * 100
			// Worse-direction change vs the threshold; op shapes the boundary
			// (gt = strictly exceeds, gte = meets-or-exceeds) on the worse
			// side of the direction, never on the raw sign.
			worse := gateOp(r.Op, pct, r.Value)
			if in.Better[r.Metric] == "higher" {
				worse = gateOp(r.Op, -pct, r.Value)
			}
			if worse {
				v := pct
				res.Violated = append(res.Violated, GateViolation{Index: i, Rule: r, Actual: &v,
					Reason: fmt.Sprintf("metric %q mean %s is %s%% off the previous run's %s (gate allows %s%% in the worse direction)",
						r.Metric, gateNum(mean), gateNum(pct), gateNum(base), gateNum(r.Value))})
			}
		}
	}
	// Detail bound: keep the first maxGateDetailEntries entries of each
	// list, note the dropped count (the transient slice is bounded by the
	// rule cap; the STORED result and the event payload are bounded here).
	if n := len(res.Violated); n > maxGateDetailEntries {
		res.ViolatedTruncated = n - maxGateDetailEntries
		res.Violated = res.Violated[:maxGateDetailEntries]
	}
	if n := len(res.Skipped); n > maxGateDetailEntries {
		res.SkippedTruncated = n - maxGateDetailEntries
		res.Skipped = res.Skipped[:maxGateDetailEntries]
	}
	if len(res.Violated) > 0 {
		res.Outcome = GateOutcomeViolated
	}
	return res
}

// EvaluateGatesAtFinish is the finish-transaction seam: loads the
// policy, assembles the evaluation inputs from THIS transaction's
// facts, stores the outcome on the run, applies the opt-in downgrade
// and emits the gate.outcome event. A project without a policy is a
// no-op (nil result, nil error). Callers run it immediately after
// RefreshVerdict — the outcome is atomic with the verdict snapshot by
// construction. `now` is the transition moment (the caller's finish
// timestamp — the lifecycle UPDATE ordering differs per path, so the
// wall time never re-reads finished_at).
func EvaluateGatesAtFinish(ctx context.Context, tx *sql.Tx, rebind func(string) string,
	projectID, testRunID string, counts model.Counts, now int64,
	emit func(events.Event) error) (*GateResult, error) {
	// 1. Policy (absent → nothing to evaluate; gate_outcome stays '').
	var policyJSON string
	err := tx.QueryRowContext(ctx, rebind(
		`SELECT policy_json FROM gate_policies WHERE project_id = ?`), projectID).Scan(&policyJSON)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var policy GatePolicy
	if err := json.Unmarshal([]byte(policyJSON), &policy); err != nil {
		return nil, fmt.Errorf("gate policy %s: %w", projectID, err)
	}

	// 2. Inputs. Wall time from the run row; metric aggregates for the
	// rules' keys only (bounded by the policy cap).
	var created int64
	if err := tx.QueryRowContext(ctx, rebind(
		`SELECT created_at FROM testruns WHERE id = ?`), testRunID).Scan(&created); err != nil {
		return nil, err
	}
	in := gateEvalInput{Counts: counts, Means: map[string]float64{}, Prev: map[string]float64{},
		PrevPurged: map[string]bool{}, Better: map[string]string{}}
	// created_at and now are BOTH unix milliseconds (00001_core.sql) — the
	// wall time IS the raw delta in ms, the duration histogram's measure.
	// (Dividing by 1e6 here shrank a 10-minute run to WallMs 0.6 and made
	// every duration gate effectively unviolatable — pinned by the
	// backdated-created_at seam tests.)
	in.WallMs = float64(now - created)
	if in.WallMs < 0 {
		in.WallMs = 0
	}
	keys := map[string]bool{}
	for _, r := range policy.Rules {
		if gateMetricKind(r.Kind) {
			keys[r.Metric] = true
		}
	}
	if len(keys) > 0 {
		if err := gateMetricInputs(ctx, tx, rebind, projectID, testRunID, keys, in.Means, in.Prev, in.PrevPurged); err != nil {
			return nil, err
		}
		// The better direction map (metrics settings) decides which
		// delta direction is a regression; absent = lower-is-better.
		var betterJSON string
		err := tx.QueryRowContext(ctx, rebind(
			`SELECT better_json FROM metrics_config WHERE project_id = ?`), projectID).Scan(&betterJSON)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		if betterJSON != "" && betterJSON != "{}" {
			var better map[string]string
			if err := json.Unmarshal([]byte(betterJSON), &better); err == nil {
				in.Better = better
			}
		}
	}

	// 3. Evaluate + store (atomic with the snapshot).
	res := evaluateGateRules(policy, in)
	raw, merr := json.Marshal(res)
	if merr != nil {
		return nil, merr
	}
	if _, err := tx.ExecContext(ctx, rebind(
		`UPDATE testruns SET gate_outcome = ?, gate_json = ? WHERE id = ?`),
		res.Outcome, string(raw), testRunID); err != nil {
		return nil, err
	}

	// 4. Opt-in downgrade: passed → failed, ONLY when the policy asks
	// and the snapshot presents passed (a failed/unstable run needs no
	// help). A NO-RESULTS run is downgraded too — a violated min-results
	// policy on an empty run is exactly the case the operator wants red
	// (fix-honest-verdicts). Same transaction — the run is failed from
	// the first moment it is finished, never a rewrite. Counters stay
	// truthful; the coarse-failed/zero-counters row presents failed
	// everywhere (PresentedVerdict's drift-guard branch + the RSQL CASE).
	downgraded := false
	if policy.Downgrade && res.Outcome == GateOutcomeViolated {
		pv := model.PresentedVerdict(string(counts.CoarseVerdict()), counts.NewFails, counts.KnownFails, counts.Total)
		if pv == string(model.VerdictPassed) || pv == string(model.VerdictNoResults) {
			if _, err := tx.ExecContext(ctx, rebind(
				`UPDATE testruns SET verdict = 'failed' WHERE id = ?`), testRunID); err != nil {
				return nil, err
			}
			downgraded = true
		}
	}

	// 5. gate.outcome event — fired for EVERY evaluated finish (passed
	// or violated): flat predicate-friendly fields + the full result.
	if err := emit(events.New(GateOutcomeEvent, projectID, testRunID,
		GateEventPayload(&res, counts, downgraded))); err != nil {
		return nil, err
	}
	return &res, nil
}

// GateEventPayload builds the gate.outcome event payload. Top-level
// scalars keep notification predicates single-hop ("outcome !=
// passed", "violatedCount > 0"); verdict is the FINAL presented
// verdict (post-downgrade).
func GateEventPayload(res *GateResult, counts model.Counts, downgraded bool) map[string]any {
	verdict := model.PresentedVerdict(string(counts.CoarseVerdict()), counts.NewFails, counts.KnownFails, counts.Total)
	if downgraded {
		verdict = string(model.VerdictFailed)
	}
	return map[string]any{
		"outcome":           res.Outcome,
		"downgrade":         res.Downgrade,
		"downgraded":        downgraded,
		"verdict":           verdict,
		"violatedCount":     len(res.Violated) + res.ViolatedTruncated,
		"skippedCount":      len(res.Skipped) + res.SkippedTruncated,
		"violatedTruncated": res.ViolatedTruncated,
		"skippedTruncated":  res.SkippedTruncated,
		"violated":          res.Violated,
		"skipped":           res.Skipped,
		"rules":             res.Rules,
		"counters": map[string]any{
			"newFails": counts.NewFails, "knownFails": counts.KnownFails,
			"failed": counts.Failed, "broken": counts.Broken,
		},
	}
}

// gateMetricInputs reads the metric evaluation facts for the gated
// keys: this run's run-scope per-key means, and the previous run's
// per-key mean (most recent earlier testRun by created_at carrying the
// key — the metrics Delta surface's resolution, unbounded aggregate
// over that one run's summaries; two steps on purpose so a LIMIT caps
// RUNS not objects). Fills means/prev for the keys that have them.
func gateMetricInputs(ctx context.Context, tx *sql.Tx, rebind func(string) string,
	projectID, testRunID string, keys map[string]bool, means, prev map[string]float64, prevPurged map[string]bool) error {
	// This run's per-key weighted means (scope='run' summaries).
	names := make([]string, 0, len(keys))
	for k := range keys {
		names = append(names, k)
	}
	ph := strings.TrimRight(strings.Repeat("?,", len(names)), ",")
	args := make([]any, 0, len(names)+2)
	args = append(args, projectID, testRunID)
	for _, n := range names {
		args = append(args, n)
	}
	rows, err := tx.QueryContext(ctx, rebind(`
		SELECT name, cnt, mean FROM metric_run_summaries
		WHERE project_id = ? AND testrun_id = ? AND scope = 'run' AND name IN (`+ph+`)`),
		args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	type agg struct {
		weight, count float64
	}
	cur := map[string]*agg{}
	for rows.Next() {
		var name string
		var cnt int64
		var mean sql.NullFloat64
		if err := rows.Scan(&name, &cnt, &mean); err != nil {
			return err
		}
		a := cur[name]
		if a == nil {
			a = &agg{}
			cur[name] = a
		}
		a.count += float64(cnt)
		if mean.Valid {
			a.weight += mean.Float64 * float64(cnt)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_ = rows.Close()
	for name, a := range cur {
		if a.count > 0 {
			means[name] = a.weight / a.count
		}
	}

	// Baselines: previous run per key (most recent earlier carrier).
	var thisCreated int64
	if err := tx.QueryRowContext(ctx, rebind(
		`SELECT created_at FROM testruns WHERE id = ?`), testRunID).Scan(&thisCreated); err != nil {
		return err
	}
	for _, name := range names {
		if _, ok := means[name]; !ok {
			continue // no current value: delta is skipped anyway; no baseline read
		}
		var prevID string
		err := tx.QueryRowContext(ctx, rebind(`
			SELECT s.testrun_id FROM metric_run_summaries s
			JOIN testruns t ON t.id = s.testrun_id
			WHERE s.project_id = ? AND s.scope = 'run' AND s.name = ?
			  AND s.testrun_id != ? AND t.created_at < ?
			ORDER BY t.created_at DESC, t.id DESC
			LIMIT 1`), projectID, name, testRunID, thisCreated).Scan(&prevID)
		// (*sql.Row).Scan answers sql.ErrNoRows bare (sql.go), so the
		// wrapping-aware form matches the same value.
		if errors.Is(err, sql.ErrNoRows) {
			// The "run purged" state (add-storage-analytics-retention A4):
			// no LIVE earlier carrier — but the aggregates live forever, so
			// a purged carrier still leaves its summaries behind. A hit on
			// the tombstone trail proves the baseline EXISTED and was purged
			// (never a silent "first run"); s.last_at is the carrier's own
			// earlier-bound (the run row — and its created_at — is gone).
			var one int
			err := tx.QueryRowContext(ctx, rebind(`
				SELECT 1 FROM metric_run_summaries s
				JOIN run_purge_tombstones t ON t.run_id = s.testrun_id
				WHERE s.project_id = ? AND s.scope = 'run' AND s.name = ?
				  AND s.testrun_id != ? AND s.last_at < ?
				LIMIT 1`), projectID, name, testRunID, thisCreated).Scan(&one)
			if err == nil {
				prevPurged[name] = true
			} else if err != sql.ErrNoRows {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		brows, err := tx.QueryContext(ctx, rebind(`
			SELECT cnt, mean FROM metric_run_summaries
			WHERE project_id = ? AND testrun_id = ? AND scope = 'run' AND name = ?`),
			projectID, prevID, name)
		if err != nil {
			return err
		}
		var weight, count float64
		for brows.Next() {
			var cnt int64
			var mean sql.NullFloat64
			if err := brows.Scan(&cnt, &mean); err != nil {
				_ = brows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the per-metric loop: a defer would stack one close per metric until the function returns
				return err
			}
			count += float64(cnt)
			if mean.Valid {
				weight += mean.Float64 * float64(cnt)
			}
		}
		if err := brows.Err(); err != nil {
			_ = brows.Close()
			return err
		}
		_ = brows.Close()
		if count > 0 {
			prev[name] = weight / count
		}
	}
	return nil
}

// ParseGateResult decodes a stored gate_json (nil when empty/corrupt —
// read surfaces degrade to the outcome column, never 500 on a bad row).
func ParseGateResult(raw string) *GateResult {
	if raw == "" {
		return nil
	}
	var res GateResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return nil
	}
	if res.Outcome == "" {
		return nil
	}
	if res.Rules == nil {
		res.Rules = []GateRule{}
	}
	return &res
}
