// Analytics job tests (openspec add-analytics-foundations, section 2):
// the incremental pass (fills since the watermarks, trailing-day rollup),
// idempotent re-runs (no double rows, stable watermarks), late-arriving
// results picked up through the RESULTS watermark (finished_at never
// moved), the reconcile full pass (days older than the trailing window),
// and the job registration smoke.
package ops

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// newAnalyticsJobDB hands the test its database: a copy of the template the
// binary migrated once (openspec add-db-template-fixture, design 2), opened
// through db.Open with no Migrate.
func newAnalyticsJobDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "job.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func ajExec(t *testing.T, d *db.DB, q string, args ...any) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(q), args...); err != nil {
		t.Fatal(err)
	}
}

func ajCount(t *testing.T, d *db.DB, q string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(q), args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

// ajWorld seeds: project p1, milestone mst_a, case c1, one FINISHED run
// with one failed result. Clock pins to a fixed now.
func ajWorld(t *testing.T, d *db.DB, now int64) {
	t.Helper()
	ajExec(t, d, `INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`)
	ajExec(t, d, `INSERT INTO milestones (id, project_id, name, kind, status, origin, created_at, updated_at)
		VALUES ('mst_a', 'p1', '1.0', 'milestone', 'open', 'manual', 100, 100)`)
	ajExec(t, d, `INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('c1', 'p1', 'sk1', 'full-name-hash', 'fn', 'n', '', 1)`)
	ajExec(t, d, `INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, finished_at, verdict, milestone_id, milestone_source)
		VALUES ('run1', 'p1', 'r1', 'finished', ?, ?, 'failed', 'mst_a', 'manual')`, now-1000, now-100)
	ajExec(t, d, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		VALUES (1, 'res1', 'run1', 'p1', 'c1', 'f.json', 1, 'failed', ?)`, now-100)
}

// TestAnalyticsRollupIncrementalAndIdempotent: pass 1 fills + rolls;
// pass 2 is a no-op (no double rows, same counts) — the idempotent
// re-run battery item, end to end through the job.
func TestAnalyticsRollupIncrementalAndIdempotent(t *testing.T) {
	d := newAnalyticsJobDB(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	ajWorld(t, d, now.UnixMilli())

	opts := AnalyticsOptions{Now: func() time.Time { return now }}
	s1, err := RunAnalyticsRollup(ctx, d, opts)
	if err != nil {
		t.Fatal(err)
	}
	if s1.MilestonesFilled != 1 || s1.RunsWalked != 1 {
		t.Fatalf("pass1 = %+v", s1)
	}
	if n := ajCount(t, d, `SELECT COUNT(*) FROM milestone_cases WHERE milestone_id = 'mst_a'`); n != 1 {
		t.Fatalf("cases = %d", n)
	}
	var verdict string
	var vAt int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT verdict, verdict_at FROM milestones WHERE id = 'mst_a'`)).Scan(&verdict, &vAt); err != nil {
		t.Fatal(err)
	}
	if verdict != "failed" {
		t.Fatalf("verdict = %q", verdict)
	}
	if s1.RowsWritten == 0 {
		t.Fatalf("pass1 must roll days: %+v", s1)
	}

	// Pass 2: the same world — no new rows, watermarks stable.
	wmFin1, wmFinID1, err := d.AnalyticsWatermark(ctx, d.Read, db.AnalyticsWatermarkFinished)
	if err != nil {
		t.Fatal(err)
	}
	s2, err := RunAnalyticsRollup(ctx, d, opts)
	if err != nil {
		t.Fatal(err)
	}
	if s2.MilestonesFilled != 0 || s2.RunsWalked != 0 || s2.VerdictsChanged != 0 {
		t.Fatalf("pass2 must be a no-op walk: %+v", s2)
	}
	if n := ajCount(t, d, `SELECT COUNT(*) FROM milestone_cases`); n != 1 {
		t.Fatalf("cases after re-run = %d (no doubles)", n)
	}
	if n := ajCount(t, d, `SELECT COUNT(*) FROM analytics_daily`); n != s1.RowsWritten {
		t.Fatalf("analytics rows after re-run = %d, want %d", n, s1.RowsWritten)
	}
	wmFin2, wmFinID2, err := d.AnalyticsWatermark(ctx, d.Read, db.AnalyticsWatermarkFinished)
	if err != nil {
		t.Fatal(err)
	}
	if wmFin1 != wmFin2 || wmFinID1 != wmFinID2 {
		t.Fatalf("watermark drifted: %d/%s -> %d/%s", wmFin1, wmFinID1, wmFin2, wmFinID2)
	}
}

// TestAnalyticsRollupLateResultSignal: a late result into an
// already-finished run (finished_at UNCHANGED) is caught by the results
// watermark and flips the stamp + verdict on the next pass.
func TestAnalyticsRollupLateResultSignal(t *testing.T) {
	d := newAnalyticsJobDB(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	ajWorld(t, d, now.UnixMilli())
	opts := AnalyticsOptions{Now: func() time.Time { return now }}
	if _, err := RunAnalyticsRollup(ctx, d, opts); err != nil {
		t.Fatal(err)
	}

	// The late arrival: a retry in the SAME finished run, result clock
	// past the first pass's watermark (the job's Now stays pinned, so the
	// result's created_at must be forced forward explicitly).
	ajExec(t, d, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		VALUES (2, 'res2', 'run1', 'p1', 'c1', 'f.json', 2, 'passed', ?)`, now.Add(time.Hour).UnixMilli())

	later := now.Add(2 * time.Hour)
	s, err := RunAnalyticsRollup(ctx, d, AnalyticsOptions{Now: func() time.Time { return later }})
	if err != nil {
		t.Fatal(err)
	}
	if s.MilestonesFilled != 1 {
		t.Fatalf("late result must re-fill its milestone: %+v", s)
	}
	var status string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT status FROM milestone_cases WHERE milestone_id = 'mst_a'`)).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "passed" {
		t.Fatalf("stamp = %q, want passed (late retry wins)", status)
	}
	var verdict string
	_ = d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT verdict FROM milestones WHERE id = 'mst_a'`)).Scan(&verdict)
	if verdict != "passed" {
		t.Fatalf("verdict = %q, want passed", verdict)
	}
}

// TestAnalyticsReconcileCoversOldDays: the incremental's walks now
// name every (project, run-created-day) they touch — a run from 10 days
// back rolls with its results signal. What stays the reconcile's
// territory: changes that write NO created_at anywhere — a run HIDDEN
// after its walks leaves its old-day slice stale until the full pass
// recomputes it (hide/unhide/purge have no incremental signal).
func TestAnalyticsReconcileCoversOldDays(t *testing.T) {
	d := newAnalyticsJobDB(t)
	ctx := context.Background()
	now := time.Now()
	ajWorld(t, d, now.Add(-10*24*time.Hour).UnixMilli())
	oldDay := now.Add(-10 * 24 * time.Hour).UTC().Format("2006-01-02")

	// Pass 1: the results walk names the old day — it rolls NOW (the
	// late-signal law; the trailing window alone never would).
	if _, err := RunAnalyticsRollup(ctx, d, AnalyticsOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := ajCount(t, d, `SELECT cnt_runs FROM analytics_daily WHERE bucket_day = ?`, oldDay); n != 1 {
		t.Fatalf("incremental must roll the walk-named old day, got %d rows", n)
	}

	// Hide the run AFTER the walks saw it: no signal exists for the flip,
	// the old day is outside the trailing window — the slice stays stale
	// (still counting the hidden run) until the reconcile recomputes it.
	ajExec(t, d, `UPDATE testruns SET hidden = 1 WHERE id = 'run1'`)
	if _, err := RunAnalyticsRollup(ctx, d, AnalyticsOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := ajCount(t, d, `SELECT cnt_runs FROM analytics_daily WHERE bucket_day = ?`, oldDay); n != 1 {
		t.Fatalf("hidden flip must stay stale for the incremental (no signal), got %d", n)
	}

	// The reconcile covers it: the hidden run leaves the slice honestly.
	sum, err := RunAnalyticsReconcile(ctx, d, AnalyticsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if sum.MilestonesWalked != 1 {
		t.Fatalf("reconcile = %+v", sum)
	}
	if n := ajCount(t, d, `SELECT COUNT(*) FROM analytics_daily WHERE bucket_day = ?`, oldDay); n != 0 {
		t.Fatalf("reconcile must drop the hidden run's day slice, got %d rows", n)
	}
	// Idempotent: a second reconcile recomputes the same world.
	if _, err := RunAnalyticsReconcile(ctx, d, AnalyticsOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := ajCount(t, d, `SELECT COUNT(*) FROM analytics_daily`); n != 0 {
		t.Fatalf("reconcile re-run rows = %d, want 0", n)
	}
}

// TestAnalyticsRollupLateBatchRerollsOldDay: an 8-day-old run's LATE
// batch (RefreshCounters moves the counters, created_at never moves)
// re-rolls the run's created day — outside the trailing window, named
// by the results walk's day set.
func TestAnalyticsRollupLateBatchRerollsOldDay(t *testing.T) {
	d := newAnalyticsJobDB(t)
	ctx := context.Background()
	now := time.Now()
	old := now.Add(-8 * 24 * time.Hour)
	oldDay := old.UTC().Format("2006-01-02")

	ajExec(t, d, `INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`)
	ajExec(t, d, `INSERT INTO milestones (id, project_id, name, kind, status, origin, created_at, updated_at)
		VALUES ('mst_a', 'p1', '1.0', 'milestone', 'open', 'manual', 100, 100)`)
	ajExec(t, d, `INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('c1', 'p1', 'sk1', 'full-name-hash', 'fn', 'n', '', 1)`)
	ajExec(t, d, `INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, finished_at, verdict,
		milestone_id, milestone_source, cnt_failed, cnt_total)
		VALUES ('run1', 'p1', 'r1', 'finished', ?, ?, 'failed', 'mst_a', 'manual', 1, 2)`,
		old.UnixMilli(), old.Add(time.Minute).UnixMilli())
	ajExec(t, d, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		VALUES (1, 'res1', 'run1', 'p1', 'c1', 'f.json', 1, 'failed', ?)`, old.UnixMilli())

	// Pass 1: the walk names the old day; the slice rolls with the
	// frozen counters of the time.
	s1, err := RunAnalyticsRollup(ctx, d, AnalyticsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if n := ajCount(t, d, `SELECT cnt_failed FROM analytics_daily WHERE bucket_day = ?`, oldDay); n != 1 {
		t.Fatalf("pass1 old-day cnt_failed = %d, want 1 (%+v)", n, s1)
	}

	// The late batch: a retry 8 days later — new result row (created_at
	// = now), plain counters refreshed, verdict/known frozen (snapshot
	// law), created_at UNCHANGED.
	ajExec(t, d, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		VALUES (2, 'res2', 'run1', 'p1', 'c1', 'f.json', 2, 'passed', ?)`, now.UnixMilli())
	ajExec(t, d, `UPDATE testruns SET cnt_failed = 0, cnt_passed = 1 WHERE id = 'run1'`)

	s2, err := RunAnalyticsRollup(ctx, d, AnalyticsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if n := ajCount(t, d, `SELECT cnt_failed FROM analytics_daily WHERE bucket_day = ?`, oldDay); n != 0 {
		t.Fatalf("late batch must re-roll the 8-day-old day: cnt_failed = %d, want 0 (%+v)", n, s2)
	}
	if n := ajCount(t, d, `SELECT cnt_passed FROM analytics_daily WHERE bucket_day = ?`, oldDay); n != 1 {
		t.Fatalf("re-rolled day must carry the refreshed counters: cnt_passed = %d, want 1", n)
	}
}

// TestAnalyticsRollupUnassignedResultsAdvanceCursor: rows on
// UNASSIGNED runs contribute no fill milestone but still advance the
// results cursor (the ROW count decides, not the milestone set — the
// walk must never clog on unassigned-only chunks).
func TestAnalyticsRollupUnassignedResultsAdvanceCursor(t *testing.T) {
	d := newAnalyticsJobDB(t)
	ctx := context.Background()
	now := time.Now()
	ajExec(t, d, `INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`)
	ajExec(t, d, `INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('c1', 'p1', 'sk1', 'full-name-hash', 'fn', 'n', '', 1)`)
	ajExec(t, d, `INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, finished_at, verdict)
		VALUES ('run1', 'p1', 'r1', 'finished', ?, ?, 'passed')`, now.UnixMilli()-1000, now.UnixMilli()-100)
	ajExec(t, d, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		VALUES (1, 'res1', 'run1', 'p1', 'c1', 'f.json', 1, 'passed', ?)`, now.UnixMilli()-100)

	s1, err := RunAnalyticsRollup(ctx, d, AnalyticsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if s1.MilestonesFilled != 0 {
		t.Fatalf("unassigned rows fill nothing: %+v", s1)
	}
	cur, _, err := d.AnalyticsWatermark(ctx, d.Read, db.AnalyticsWatermarkResults)
	if err != nil {
		t.Fatal(err)
	}
	if cur <= 0 {
		t.Fatalf("results cursor must advance past unassigned rows, got %d", cur)
	}
	// Pass 2: nothing past the cursor — no re-read loop.
	s2, err := RunAnalyticsRollup(ctx, d, AnalyticsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if s2.ResultBatches != 0 {
		t.Fatalf("pass2 must not re-read the advanced chunk: %+v", s2)
	}
}

// TestAnalyticsRollupContinuesPerProject: one project's day roll
// failing never aborts the pass — the error is logged and the OTHER
// projects still roll (trigger-injected failure, the repo's established
// fault-injection shape).
func TestAnalyticsRollupContinuesPerProject(t *testing.T) {
	d := newAnalyticsJobDB(t)
	ctx := context.Background()
	now := time.Now()
	for _, p := range []string{"p_bad", "p_ok"} {
		ajExec(t, d, `INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, p, p)
		ajExec(t, d, `INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, finished_at, verdict)
			VALUES (?, ?, 'r', 'finished', ?, ?, 'passed')`, p+"-run1", p, now.UnixMilli()-1000, now.UnixMilli()-100)
	}
	ajExec(t, d, `CREATE TRIGGER analytics_daily_boom BEFORE INSERT ON analytics_daily
		WHEN NEW.project_id = 'p_bad'
		BEGIN SELECT RAISE(ABORT, 'injected rollup failure'); END`)

	var buf bytes.Buffer
	opts := AnalyticsOptions{Log: slog.New(slog.NewTextHandler(&buf, nil))}
	sum, err := RunAnalyticsRollup(ctx, d, opts)
	if err != nil {
		t.Fatalf("one bad project must not fail the pass: %v", err)
	}
	if n := ajCount(t, d, `SELECT COUNT(*) FROM analytics_daily WHERE project_id = 'p_ok'`); n != 1 {
		t.Fatalf("p_ok must still roll its day, got %d rows", n)
	}
	if n := ajCount(t, d, `SELECT COUNT(*) FROM analytics_daily WHERE project_id = 'p_bad'`); n != 0 {
		t.Fatalf("p_bad slice must stay absent, got %d rows", n)
	}
	if !strings.Contains(buf.String(), "p_bad") {
		t.Fatalf("the per-project failure must be logged, got %q", buf.String())
	}
	_ = sum
}

// TestAnalyticsJobRegistration: the default registry carries both jobs
// (analytics-rollup scheduled, analytics-reconcile CLI-only).
func TestAnalyticsJobRegistration(t *testing.T) {
	d := newAnalyticsJobDB(t)
	reg := NewRegistry(d, RegistryOptions{})
	if err := (DefaultDeps{DB: d}).RegisterDefaults(reg); err != nil {
		t.Fatal(err)
	}
	var rollup, reconcile bool
	for _, j := range reg.Jobs() {
		switch j.Name {
		case JobAnalytics:
			rollup = j.Interval > 0 && j.RunOnStart
		case JobAnalyticsReconcile:
			reconcile = j.Interval == 0 // CLI one-shot only
		}
	}
	if !rollup || !reconcile {
		t.Fatalf("jobs registered: rollup=%v reconcile=%v", rollup, reconcile)
	}
	// One RunOnce through the registry end to end (lease + audit + event).
	if _, err := reg.RunOnce(context.Background(), JobAnalytics); err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if n := ajCount(t, d, `SELECT COUNT(*) FROM milestone_cases`); n != 0 {
		t.Fatalf("empty world must fill nothing, got %d", n)
	}
}
