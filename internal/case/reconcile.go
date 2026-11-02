package testcase

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ids"
)

// defaultDetailLimit bounds the drift entries persisted per run.
const defaultDetailLimit = 50

// DriftEntry is one field-level divergence between the stored aggregate and
// the recompute.
type DriftEntry struct {
	CaseID     string `json:"caseId"`
	Field      string `json:"field"`
	Stored     any    `json:"stored"`
	Recomputed any    `json:"recomputed"`
}

// Report is one reconcile run's outcome. Report-only by design (spec 03
// drift guard): drifted aggregates are NOT rewritten — the warning and the
// recorded run are the operator's signal to investigate (the sanctioned
// repair is re-running maintenance, which recomputes from the same inputs).
type Report struct {
	ID               string
	StartedAt        int64
	FinishedAt       int64
	CasesChecked     int64
	CasesDrifted     int64
	MaxFlakyPctDelta float64
	Epsilon          float64
	Status           string // clean | drift
	Drift            []DriftEntry
}

// storedAggregate mirrors case_aggregates for comparison.
type storedAggregate struct {
	currentStatus      string
	lastSeen           int64
	runs               int64
	flakyEver          int64
	windowTestRuns     int64
	windowFlakyTestRun int64
	flakyPct           float64
	durationsJSON      string
	durationP50        int64
	durationP95        int64
}

// caseRef identifies one case to the scan (id + owning project).
type caseRef struct{ id, project string }

// Reconcile recomputes every case's aggregates on the read pool, diffs them
// against the stored rows, records the run (case_reconcile_runs is the
// warning-metric surface until the obs package ships), and logs a warning
// when drift exceeds epsilon. It never writes case_aggregates.
//
// Concurrent-maintenance false positives (documented judgment call): the
// scan is narrowed to PER-CASE snapshot consistency — computeCase and the
// stored row read inside one short read transaction per case, so a
// maintenance transaction that commits BETWEEN the two reads can no longer
// read as drift. What remains open by design: a maintenance committing
// DURING a case's snapshot shows nothing (invisible, benign), and a window
// config row changed mid-run is cached for the whole run (drift that
// clears on the next run).
//
// detailLimit bounds the persisted per-field drift list; the counters always
// cover the full scan.
func (m *Maintainer) Reconcile(ctx context.Context, epsilon float64, detailLimit int) (*Report, error) {
	rep, _, err := m.reconcileScan(ctx, epsilon, detailLimit, true)
	return rep, err
}

// reconcileScan is the shared reconcile/repair pass. record decides whether
// the scan's report is persisted as a run row (Reconcile records; Repair
// records only its verification pass, after rewriting). The returned drift
// list is the FULL set of drifted case refs (never the display-capped
// rep.Drift) — repair targets must not depend on a display knob.
func (m *Maintainer) reconcileScan(ctx context.Context, epsilon float64, detailLimit int,
	record bool) (*Report, []caseRef, error) {
	if epsilon <= 0 {
		epsilon = DefaultEpsilon
	}
	if detailLimit <= 0 {
		detailLimit = defaultDetailLimit
	}
	rep := &Report{
		ID:        ids.New(),
		StartedAt: time.Now().UnixMilli(),
		Epsilon:   epsilon,
	}

	rows, err := m.db.Read.QueryContext(ctx, m.db.Rebind(
		`SELECT id, project_id FROM test_cases ORDER BY id`))
	if err != nil {
		return nil, nil, fmt.Errorf("reconcile: list cases: %w", err)
	}
	var cases []caseRef
	for rows.Next() {
		var c caseRef
		if err := rows.Scan(&c.id, &c.project); err != nil {
			_ = rows.Close()
			return nil, nil, fmt.Errorf("reconcile: scan case: %w", err)
		}
		cases = append(cases, c)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("reconcile: iterate cases: %w", err)
	}

	var drifted []caseRef
	windows := map[string]Window{}
	for _, c := range cases {
		w, ok := windows[c.project]
		if !ok {
			if w, err = m.windowFor(ctx, m.db.Read, c.project); err != nil {
				return nil, nil, err
			}
			windows[c.project] = w
		}
		// Per-case snapshot: compute + stored read in one read transaction
		// (see the Reconcile doc comment). One Begin/Commit pair per case is
		// the whole cost — cheap next to the two queries it wraps.
		sctx := context.WithoutCancel(ctx)
		st, stored, err := m.caseSnapshot(sctx, c.id, w)
		if err != nil {
			return nil, nil, err
		}
		rep.CasesChecked++
		drift := diffAggregate(c.id, stored, st, epsilon)
		if len(drift) == 0 {
			continue
		}
		rep.CasesDrifted++
		drifted = append(drifted, c)
		for _, d := range drift {
			if d.Field == "flaky_pct" {
				if delta := absF64(anyF64(d.Stored) - anyF64(d.Recomputed)); delta > rep.MaxFlakyPctDelta {
					rep.MaxFlakyPctDelta = delta
				}
			}
		}
		if len(rep.Drift) < detailLimit {
			rep.Drift = append(rep.Drift, drift...)
		}
	}
	rep.Status = "clean"
	if rep.CasesDrifted > 0 {
		rep.Status = "drift"
	}
	rep.FinishedAt = time.Now().UnixMilli()

	if !record {
		return rep, drifted, nil
	}
	if err := m.recordRun(ctx, rep); err != nil {
		return nil, nil, err
	}
	if rep.Status == "drift" {
		m.log.Warn("case aggregate drift detected — reconcile is report-only, aggregates NOT rewritten",
			"casesChecked", rep.CasesChecked, "casesDrifted", rep.CasesDrifted,
			"maxFlakyPctDelta", rep.MaxFlakyPctDelta, "epsilon", rep.Epsilon)
	}
	return rep, drifted, nil
}

// caseSnapshot reads one case's recompute AND stored aggregate inside a
// single read transaction (per-case snapshot consistency; see Reconcile).
func (m *Maintainer) caseSnapshot(ctx context.Context, caseID string, w Window) (*caseStats, *storedAggregate, error) {
	tx, err := m.db.Read.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("reconcile: snapshot tx for %s: %w", caseID, err)
	}
	defer func() { _ = tx.Rollback() }()
	st, err := m.computeCase(ctx, tx, caseID, w)
	if err != nil {
		return nil, nil, err
	}
	stored, err := m.storedAggregate(ctx, tx, caseID)
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("reconcile: snapshot commit for %s: %w", caseID, err)
	}
	return st, stored, nil
}

// recordRun persists one scan's report as a case_reconcile_runs row.
func (m *Maintainer) recordRun(ctx context.Context, rep *Report) error {
	details, err := json.Marshal(rep.Drift)
	if err != nil {
		return fmt.Errorf("reconcile: marshal drift: %w", err)
	}
	if _, err := m.db.Write.ExecContext(ctx, m.db.Rebind(`
		INSERT INTO case_reconcile_runs (id, started_at, finished_at, cases_checked,
			cases_drifted, max_flaky_pct_delta, epsilon, status, details_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		rep.ID, rep.StartedAt, rep.FinishedAt, rep.CasesChecked, rep.CasesDrifted,
		rep.MaxFlakyPctDelta, rep.Epsilon, rep.Status, string(details)); err != nil {
		return fmt.Errorf("reconcile: record run: %w", err)
	}
	return nil
}

// Repair is the sanctioned fix for reconcile findings and the upgrade
// backfill (run `reconcile --repair` once when upgrading a pre-case-layer
// deployment): it scans exactly like Reconcile, re-runs Maintain on every
// drifted case (missing rows included), then verifies with a recorded
// clean/drift scan. Repairs recompute values but fire NO events (see
// ReasonRepair). Returns the verification report and the number of cases
// rewritten.
func (m *Maintainer) Repair(ctx context.Context, epsilon float64, detailLimit int) (*Report, int, error) {
	_, drifted, err := m.reconcileScan(ctx, epsilon, detailLimit, false)
	if err != nil {
		return nil, 0, err
	}
	if len(drifted) == 0 {
		rep, _, rerr := m.reconcileScan(ctx, epsilon, detailLimit, true)
		return rep, 0, rerr
	}

	// Group the drifted cases by project (window config is per project).
	byProject := map[string][]string{}
	for _, d := range drifted {
		byProject[d.project] = append(byProject[d.project], d.id)
	}
	repaired := 0
	for _, ids := range byProject {
		repaired += len(ids)
	}

	const chunk = 200
	for project, ids := range byProject {
		for start := 0; start < len(ids); start += chunk {
			end := start + chunk
			if end > len(ids) {
				end = len(ids)
			}
			if err := m.maintainTx(ctx, project, ids[start:end]); err != nil {
				return nil, 0, err
			}
		}
	}
	rep, _, rerr := m.reconcileScan(ctx, epsilon, detailLimit, true)
	return rep, repaired, rerr
}

// maintainTx runs one no-event repair maintenance pass in its own write
// transaction.
func (m *Maintainer) maintainTx(ctx context.Context, project string, caseIDs []string) error {
	tx, err := m.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("repair: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := m.Maintain(ctx, tx, project, "", caseIDs, time.Now().UnixMilli(), ReasonRepair,
		func(events.Event) error { return nil }); err != nil {
		return err
	}
	return tx.Commit()
}

// storedAggregate loads the persisted row for one case (nil when absent —
// an unmaintained case is itself drift, surfaced as a missing-row diff).
func (m *Maintainer) storedAggregate(ctx context.Context, q queryer, caseID string) (*storedAggregate, error) {
	var a storedAggregate
	err := q.QueryRowContext(ctx, m.db.Rebind(`
		SELECT current_status, last_seen, runs, flaky_ever, window_testruns,
		       window_flaky_testruns, flaky_pct, durations_json, duration_p50, duration_p95
		FROM case_aggregates WHERE case_id = ?`), caseID).
		Scan(&a.currentStatus, &a.lastSeen, &a.runs, &a.flakyEver, &a.windowTestRuns,
			&a.windowFlakyTestRun, &a.flakyPct, &a.durationsJSON, &a.durationP50, &a.durationP95)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reconcile: read aggregate for %s: %w", caseID, err)
	}
	return &a, nil
}

// diffAggregate compares a stored row against the recompute; flaky_pct uses
// the epsilon tolerance, everything else is exact.
func diffAggregate(caseID string, stored *storedAggregate, st *caseStats, epsilon float64) []DriftEntry {
	if stored == nil {
		// Never maintained (e.g. upgrade bootstrap): one summary entry.
		return []DriftEntry{{CaseID: caseID, Field: "case_aggregates_row",
			Stored: "missing", Recomputed: "present"}}
	}
	var out []DriftEntry
	add := func(field string, got, want any) {
		if got != want {
			out = append(out, DriftEntry{CaseID: caseID, Field: field, Stored: got, Recomputed: want})
		}
	}
	add("current_status", stored.currentStatus, st.currentStatus)
	add("last_seen", stored.lastSeen, st.lastSeen)
	add("runs", stored.runs, st.runs)
	add("flaky_ever", stored.flakyEver, st.flakyEver)
	add("window_testruns", stored.windowTestRuns, st.windowTestRuns)
	add("window_flaky_testruns", stored.windowFlakyTestRun, st.windowFlakyTestRun)
	add("duration_p50", stored.durationP50, st.p50)
	add("duration_p95", stored.durationP95, st.p95)
	durJSON, _ := json.Marshal(st.durations)
	add("durations_json", stored.durationsJSON, string(durJSON))
	if d := absF64(stored.flakyPct - st.flakyPct); d > epsilon {
		out = append(out, DriftEntry{CaseID: caseID, Field: "flaky_pct",
			Stored: stored.flakyPct, Recomputed: st.flakyPct})
	}
	return out
}

func absF64(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func anyF64(v any) float64 {
	if f, ok := v.(float64); ok {
		return f
	}
	return 0
}

// RunLoop is the nightly job: reconcile immediately, then on every tick. A
// failed run is logged and retried on the next tick (the loop must survive
// transient DB errors); drift warnings come from Reconcile.
func (m *Maintainer) RunLoop(ctx context.Context, interval time.Duration, epsilon float64) error {
	if interval <= 0 {
		return nil
	}
	run := func() {
		if _, err := m.Reconcile(ctx, epsilon, defaultDetailLimit); err != nil {
			m.log.Error("case reconcile failed", "err", err.Error())
		}
	}
	run()
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			run()
		}
	}
}

// IntervalFromEnv resolves the reconcile interval config knob
// (TESTORAMA_RECONCILE_INTERVAL, a Go duration; default 24h, "0" disables).
// The knob lives with the case layer rather than internal/config: the job
// owns its schedule, per-project windows live in case_window_config.
func IntervalFromEnv() (time.Duration, error) {
	v := os.Getenv("TESTORAMA_RECONCILE_INTERVAL")
	if v == "" {
		return 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("TESTORAMA_RECONCILE_INTERVAL: %w", err)
	}
	if d < 0 {
		return 0, fmt.Errorf("TESTORAMA_RECONCILE_INTERVAL: negative duration %q", v)
	}
	return d, nil
}

// DurationCapFromEnv resolves the distinct-duration cap knob
// (TESTORAMA_CASE_DURATION_CAP, a positive integer; default 10_000). The
// cap is a DEPLOYMENT CONSTANT: serve, reconcile --repair and any rebuild
// must run with the same value, or durations_json comparisons read as
// drift (a deliberate change is fine — follow it with one reconcile
// --repair to re-baseline every case). Overhead for exceeding it:
// durations quantize to power-of-ten ms buckets and percentiles read low
// by less than one bucket (see rleEncodeCapped).
func DurationCapFromEnv() (int, error) {
	v := os.Getenv("TESTORAMA_CASE_DURATION_CAP")
	if v == "" {
		return DefaultDurationCap, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("TESTORAMA_CASE_DURATION_CAP: not an integer: %q", v)
	}
	if n <= 0 {
		return 0, fmt.Errorf("TESTORAMA_CASE_DURATION_CAP: must be > 0, got %d", n)
	}
	return n, nil
}
