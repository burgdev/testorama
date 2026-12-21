// Analytics engine tests (openspec add-analytics-foundations, section
// 2): the adversarial battery — idempotent re-runs (no double rows),
// late-arriving results (re-rollup correctness), concurrent fills, the
// retention-tombstone interplay (a purged run's rows leave the ROLLUP
// honestly while milestone_cases keep the memory), and the verdict
// ordering pinned end-to-end.
package db

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func newAnalyticsTestDB(t *testing.T) *DB {
	t.Helper()
	d, err := Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "an.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d
}

// anProject seeds a project row. Rebind wraps the placeholders so the
// same helper seeds either dialect (the Postgres parity leg; the raw '?'
// broke pgx — fix-analytics-rollup-postgres design 5's wrinkle).
func anProject(t *testing.T, d *DB, id string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`), id, id); err != nil {
		t.Fatal(err)
	}
}

// anMilestone mints a milestone entity; id is the caller's literal.
func anMilestone(t *testing.T, d *DB, project, id, status string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO milestones (id, project_id, name, kind, status, origin, created_at, updated_at)
		VALUES (?, ?, ?, 'milestone', ?, 'manual', 100, 100)`), id, project, "m-"+id, status); err != nil {
		t.Fatal(err)
	}
}

// anRun seeds a run. finishedAt > 0 marks it finished (the fill's gate);
// milestone ” leaves it unassigned; hidden flips the decision state.
func anRun(t *testing.T, d *DB, project, id string, createdAt, finishedAt int64, milestone string, hidden bool, gate string) {
	t.Helper()
	_, err := d.Write.ExecContext(context.Background(), d.Rebind(`
		INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, created_at, finished_at,
			started_at, ended_at, verdict, cnt_passed, cnt_failed, cnt_total, gate_outcome, hidden)
		VALUES (?, ?, ?, '', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		id, project, "ref-"+id, lifecycleOf(finishedAt), createdAt, nullMs(finishedAt),
		createdAt+1000, createdAt+9000, runVerdictOf(gate), 1, 1, 2, gate, hiddenInt(hidden))
	if err != nil {
		t.Fatal(err)
	}
	if milestone != "" {
		if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
			`UPDATE testruns SET milestone_id = ?, milestone_source = 'manual' WHERE id = ?`),
			milestone, id); err != nil {
			t.Fatal(err)
		}
	}
}

func lifecycleOf(finished int64) string {
	if finished > 0 {
		return "finished"
	}
	return "live"
}

func nullMs(v int64) any {
	if v <= 0 {
		return nil
	}
	return v
}

func hiddenInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func runVerdictOf(gate string) string {
	if gate == "violated" {
		return "failed"
	}
	return "passed"
}

// anCase seeds a test case row (milestone_cases FK target).
func anCase(t *testing.T, d *DB, project, id string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, '', 1)`), id, project, "sk-"+id, "fn-"+id, id); err != nil {
		t.Fatal(err)
	}
}

// anResult seeds one result row. known=true links an OPEN defect
// (state 'new') through defect_occurrences — the aligned fail-knowledge
// law (the fill's known mirrors the run verdict's open-defect-through-
// occurrences-or-links); the match-time defect_id snapshot rides along.
func anResult(t *testing.T, d *DB, id, run, caseID string, seq int, status string, createdAt int64, known bool) {
	t.Helper()
	defect := ""
	if known {
		defect = "dfc_" + id
		if len(defect) > 30 {
			defect = defect[:30]
		}
	}
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`
		INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, defect_id, created_at)
		VALUES (?, ?, ?, (SELECT project_id FROM testruns WHERE id = ?), ?, 'f.json', ?, ?, ?, ?)`),
		time.Now().UnixNano(), id, run, run, caseID, seq, status, defect, createdAt); err != nil {
		t.Fatal(err)
	}
	if known {
		anDefectLink(t, d, defect, id, run, caseID, "new")
	}
}

// anDefectLink mints a defect in the given state + its result-level
// occurrence link (the triage consumer's shape). The result row must
// already exist (the occurrence's FK).
func anDefectLink(t *testing.T, d *DB, defID, resultID, run, caseID, state string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`
		INSERT INTO defects (id, project_id, title, state, created_at, updated_at)
		VALUES (?, (SELECT project_id FROM testruns WHERE id = ?), 'd-'+?, ?, 1, 1)`),
		defID, run, defID, state); err != nil {
		t.Fatalf("defect %s: %v", defID, err)
	}
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`
		INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
		VALUES (?, ?, (SELECT project_id FROM testruns WHERE id = ?), ?, ?, 1)`),
		defID, resultID, run, caseID, run); err != nil {
		t.Fatalf("occurrence %s/%s: %v", defID, resultID, err)
	}
}

func milestoneCaseRow(t *testing.T, d *DB, milestone, caseID string) (status string, known int, run string, ok bool) {
	t.Helper()
	err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT status, known, testrun_id FROM milestone_cases WHERE milestone_id = ? AND case_id = ?`),
		milestone, caseID).Scan(&status, &known, &run)
	if err != nil {
		return "", 0, "", false
	}
	return status, known, run, true
}

func countRows(t *testing.T, d *DB, q string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(q), args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", q, err)
	}
	return n
}

// --- the fill ------------------------------------------------------------------

// TestFillLatestWinsPerCase: the fill's "last result per case per
// milestone window" law — latest finished RUN wins (created_at order),
// latest SEQ wins within a run (the per-testrun ingest law), LIVE runs
// never stamp, and retries inside one run collapse to the last.
func TestFillLatestWinsPerCase(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_a", "open")
	anCase(t, d, "p1", "c1")
	anCase(t, d, "p1", "c2")

	// Run 1 (older): c1 failed, then retried to passed (seq 2 wins).
	anRun(t, d, "p1", "run1", 1000, 2000, "mst_a", false, "")
	anResult(t, d, "r1a", "run1", "c1", 1, "failed", 1100, false)
	anResult(t, d, "r1b", "run1", "c1", 2, "passed", 1200, false)
	// Run 2 (newer): c1 broken — supersedes run 1's passed.
	anRun(t, d, "p1", "run2", 3000, 4000, "mst_a", false, "")
	anResult(t, d, "r2a", "run2", "c1", 1, "broken", 3100, false)
	// Run 3 (newest but LIVE): never stamps — c2 stays absent.
	anRun(t, d, "p1", "run3", 5000, 0, "mst_a", false, "")
	anResult(t, d, "r3a", "run3", "c2", 1, "failed", 5100, false)
	// Run 4 (newest finished, but HIDDEN): never stamps.
	anRun(t, d, "p1", "run4", 6000, 7000, "mst_a", true, "")
	anResult(t, d, "r4a", "run4", "c1", 1, "failed", 6100, false)

	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_a", 9999, false); err != nil {
		t.Fatalf("fill: %v", err)
	}
	if st, _, run, ok := milestoneCaseRow(t, d, "mst_a", "c1"); !ok || st != "broken" || run != "run2" {
		t.Fatalf("c1: got status=%s run=%s ok=%v, want broken/run2 (latest finished run wins; hidden run4 never stamps)", st, run, ok)
	}
	if _, _, _, ok := milestoneCaseRow(t, d, "mst_a", "c2"); ok {
		t.Fatal("c2 (live run only) must not be stamped")
	}
}

// TestFillIdempotentNoDoubleRows: re-running the fill recomputes the
// same slice — one row per (milestone, case), no doubles.
func TestFillIdempotentNoDoubleRows(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_a", "open")
	anCase(t, d, "p1", "c1")
	anCase(t, d, "p1", "c2")
	anRun(t, d, "p1", "run1", 1000, 2000, "mst_a", false, "")
	anResult(t, d, "r1", "run1", "c1", 1, "failed", 1100, false)
	anResult(t, d, "r2", "run1", "c2", 1, "passed", 1200, false)

	for i := 0; i < 3; i++ {
		if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_a", int64(10000+i), false); err != nil {
			t.Fatalf("fill %d: %v", i, err)
		}
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM milestone_cases WHERE milestone_id = ?`, "mst_a"); n != 2 {
		t.Fatalf("idempotent fill must keep exactly 2 rows, got %d", n)
	}
}

// TestFillLateArrivingResultRecomputes: a late result into an
// already-finished run (the retry re-upload case — finished_at never
// moved) changes the stamp on the next fill; the verdict follows.
func TestFillLateArrivingResultRecomputes(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_a", "open")
	anCase(t, d, "p1", "c1")
	anRun(t, d, "p1", "run1", 1000, 2000, "mst_a", false, "")
	anResult(t, d, "r1", "run1", "c1", 1, "failed", 1100, false)

	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_a", 5000, false); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := d.RecomputeMilestoneVerdict(ctx, d.Write, "mst_a", 5001, false); v != MilestoneVerdictFailed {
		t.Fatalf("verdict before late result: got %q want failed", v)
	}
	// The late arrival: a retry INSIDE the same finished run (seq 2).
	anResult(t, d, "r2", "run1", "c1", 2, "passed", 9000, false)
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_a", 10000, false); err != nil {
		t.Fatal(err)
	}
	if st, _, _, ok := milestoneCaseRow(t, d, "mst_a", "c1"); !ok || st != "passed" {
		t.Fatalf("late retry must flip the stamp to passed, got %q ok=%v", st, ok)
	}
	if v, _, _ := d.RecomputeMilestoneVerdict(ctx, d.Write, "mst_a", 10001, false); v != MilestoneVerdictPassed {
		t.Fatalf("verdict after late result: got %q want passed", v)
	}
}

// TestFillRetentionTombstoneInterplay: a purged run's stamps are the
// milestone's MEMORY — they survive every re-fill; the rollup instead
// drops the run's contributions honestly on recompute; stale rows whose
// run is NOT tombstoned go.
func TestFillRetentionTombstoneInterplay(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_a", "open")
	anCase(t, d, "p1", "c1")
	anCase(t, d, "p1", "c2")
	anRun(t, d, "p1", "run1", 1000, 2000, "mst_a", false, "")
	anResult(t, d, "r1", "run1", "c1", 1, "failed", 1100, true)
	anResult(t, d, "r2", "run1", "c2", 1, "passed", 1200, false)
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_a", 3000, false); err != nil {
		t.Fatal(err)
	}

	// Rollup BEFORE purge: both cases' run counts in.
	day := time.UnixMilli(1000).UTC().Format("2006-01-02")
	if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "", 3001); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, d, `SELECT cnt_runs FROM analytics_daily WHERE project_id = 'p1'`); n != 1 {
		t.Fatalf("pre-purge cnt_runs = %d, want 1", n)
	}

	// The purge: tombstone + hard delete (the gc machinery's exact shape).
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO run_purge_tombstones (run_id, project_id, purged_at) VALUES ('run1', 'p1', 9000)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM test_results WHERE testrun_id = 'run1'`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM testruns WHERE id = 'run1'`); err != nil {
		t.Fatal(err)
	}

	// Re-fill: the tombstoned stamps SURVIVE (the post-retention answer).
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_a", 10000, false); err != nil {
		t.Fatal(err)
	}
	if _, _, _, ok := milestoneCaseRow(t, d, "mst_a", "c1"); !ok {
		t.Fatal("c1's stamp must survive the purge (tombstone memory)")
	}
	if _, _, _, ok := milestoneCaseRow(t, d, "mst_a", "c2"); !ok {
		t.Fatal("c2's stamp must survive the purge (tombstone memory)")
	}
	// Re-rollup: the purged run's contributions LEAVE honestly — the
	// day's slice is empty (no bucket row at all: absence, not zeros).
	if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "", 10001); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM analytics_daily WHERE project_id = 'p1'`); n != 0 {
		t.Fatalf("post-purge bucket rows = %d, want 0 (the rollup reflects live truth)", n)
	}

	// Stale rows WITHOUT a tombstone go: a live run's unassignment
	// clears its cases' stamps on the next fill (c3 below), while the
	// tombstoned memory rows (c1, c2 — stamped by the purged run1) stay.
	anCase(t, d, "p1", "c3")
	anRun(t, d, "p1", "run_new", 11000, 12000, "mst_a", false, "")
	anResult(t, d, "r3", "run_new", "c3", 1, "passed", 11100, false)
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_a", 15000, false); err != nil {
		t.Fatal(err)
	}
	if _, _, _, ok := milestoneCaseRow(t, d, "mst_a", "c3"); !ok {
		t.Fatal("c3 (live assigned run) must stamp")
	}
	// Unassign run_new (no tombstone — it is alive) and re-fill.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE testruns SET milestone_id = NULL, milestone_source = NULL WHERE id = 'run_new'`)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_a", 20000, false); err != nil {
		t.Fatal(err)
	}
	if _, _, _, ok := milestoneCaseRow(t, d, "mst_a", "c3"); ok {
		t.Fatal("c3's stamp must clear (unassigned live evidence, not tombstoned)")
	}
	for _, c := range []string{"c1", "c2"} {
		if _, _, _, ok := milestoneCaseRow(t, d, "mst_a", c); !ok {
			t.Fatalf("%s's tombstone memory must survive the re-fill", c)
		}
	}
}

// TestFillConcurrent: two fills + a rollup racing on the same milestone
// converge to the correct slice (serialized writes, idempotent upserts —
// the concurrent-fills battery item).
func TestFillConcurrent(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_a", "open")
	for i := 0; i < 8; i++ {
		anCase(t, d, "p1", fmt.Sprintf("c%d", i))
		anRun(t, d, "p1", fmt.Sprintf("run%d", i), int64(1000+i*100), int64(2000+i*100), "mst_a", false, "")
		anResult(t, d, fmt.Sprintf("r%d", i), fmt.Sprintf("run%d", i), fmt.Sprintf("c%d", i), 1,
			[]string{"passed", "failed", "broken", "unknown"}[i%4], int64(1100+i*100), i%2 == 0)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 6)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_a", time.Now().UnixMilli(), false); err != nil {
				errs <- err
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		day := time.UnixMilli(1000).UTC().Format("2006-01-02")
		if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "", time.Now().UnixMilli()); err != nil {
			errs <- err
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, _, err := d.RecomputeMilestoneVerdict(ctx, d.Write, "mst_a", time.Now().UnixMilli(), false); err != nil {
			errs <- err
		}
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent fill: %v", err)
		}
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM milestone_cases WHERE milestone_id = 'mst_a'`); n != 8 {
		t.Fatalf("concurrent fills must converge to 8 rows, got %d", n)
	}
}

// --- the verdict ordering (pinned end-to-end) ------------------------------------

// TestVerdictOrdering walks the ordered rule from the best world down,
// adding one worse class at a time — every step pinned.
func TestVerdictOrdering(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_v", "open")

	stamp := func(status string, known bool) string {
		id := fmt.Sprintf("c_%s_%v", status, known)
		anCase(t, d, "p1", id)
		anRun(t, d, "p1", "run_"+id, 1000, 2000, "mst_v", false, "")
		anResult(t, d, "res_"+id, "run_"+id, id, 1, status, 1100, known)
		return id
	}

	expect := func(want string) {
		t.Helper()
		// The verdict reads milestone_cases — fill first (the job /
		// mutation wiring does the same), then apply the rule.
		if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_v", time.Now().UnixMilli(), false); err != nil {
			t.Fatal(err)
		}
		got, _, err := d.RecomputeMilestoneVerdict(ctx, d.Write, "mst_v", time.Now().UnixMilli(), false)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("verdict = %q, want %q", got, want)
		}
	}

	// Empty milestone: no data, no verdict.
	expect("")

	stamp("passed", false)
	expect(MilestoneVerdictPassed)

	// Not-run (skipped) and unknown are WORSE than passed.
	stamp("skipped", false)
	expect(MilestoneVerdictUnknown)
	stamp("unknown", false)
	expect(MilestoneVerdictUnknown)

	// A KNOWN fail (defect-linked) outranks the unknowns.
	stamp("failed", true)
	expect(MilestoneVerdictKnown)

	// Broken outranks known.
	stamp("broken", false)
	expect(MilestoneVerdictBroken)

	// A NEW fail (not defect-linked) is the worst class.
	stamp("failed", false)
	expect(MilestoneVerdictFailed)

	// The census agrees with the rule end-to-end.
	c, err := d.MilestoneVerdictCounts(ctx, d.Read, "mst_v")
	if err != nil {
		t.Fatal(err)
	}
	if c.NewFailed != 1 || c.Broken != 1 || c.KnownFail != 1 || c.Unknown != 1 || c.NotRun != 1 || c.Passed != 1 {
		t.Fatalf("census = %+v", c)
	}
	if c.Total() != 6 || c.WorstClass() != MilestoneVerdictFailed {
		t.Fatalf("census total/worst = %d/%s", c.Total(), c.WorstClass())
	}
}

// TestVerdictFrozenAtReleased: released/archived milestones keep their
// verdict (every later recompute is a no-op); force bypasses the freeze
// (the release transition's own write).
func TestVerdictFrozenAtReleased(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_f", "open")
	anCase(t, d, "p1", "c1")
	anRun(t, d, "p1", "run1", 1000, 2000, "mst_f", false, "")
	anResult(t, d, "r1", "run1", "c1", 1, "passed", 1100, false)
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_f", 3000, false); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := d.RecomputeMilestoneVerdict(ctx, d.Write, "mst_f", 3001, false); v != MilestoneVerdictPassed {
		t.Fatalf("pre-release verdict = %q", v)
	}

	// Release; then the world gets worse.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE milestones SET status = 'released', released_at = 4000 WHERE id = 'mst_f'`)); err != nil {
		t.Fatal(err)
	}
	anResult(t, d, "r2", "run1", "c1", 2, "failed", 4100, false)
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_f", 5000, false); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE milestone_cases SET status = 'failed' WHERE milestone_id = 'mst_f'`)); err != nil {
		t.Fatal(err)
	}
	if v, changed, _ := d.RecomputeMilestoneVerdict(ctx, d.Write, "mst_f", 6000, false); v != MilestoneVerdictPassed || changed {
		t.Fatalf("released verdict must stay frozen: got %q changed=%v", v, changed)
	}
	// force (the transition's own write path) is the only bypass.
	if v, _, _ := d.RecomputeMilestoneVerdict(ctx, d.Write, "mst_f", 7000, true); v != MilestoneVerdictFailed {
		t.Fatalf("forced recompute = %q, want failed", v)
	}
}

// --- the day rollup ---------------------------------------------------------------

// analyticsRow reads one bucket (missing row = zero row).
func analyticsRow(t *testing.T, d *DB, day, project, milestone, key, value string) (runs, failed, gates, gatePassed, dur, newFails int64) {
	t.Helper()
	err := d.Read.QueryRowContext(context.Background(), d.Rebind(`
		SELECT cnt_runs, cnt_failed, cnt_gate_runs, cnt_gate_passed, duration_ms, cnt_new_fails
		FROM analytics_daily
		WHERE bucket_day = ? AND project_id = ? AND milestone_id = ? AND promoted_key = ? AND promoted_value = ?`),
		day, project, milestone, key, value).Scan(&runs, &failed, &gates, &gatePassed, &dur, &newFails)
	if err != nil {
		return 0, 0, 0, 0, 0, 0
	}
	return
}

// TestRollupBucketsAndCounters: the NULL milestone bucket, the promoted
// property's value buckets (precedence law), the gates counter pair, and
// hidden-run exclusion.
func TestRollupBucketsAndCounters(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_a", "open")

	// Two runs on day D: one assigned (gate passed), one unassigned (gate
	// violated), one hidden (never counted), one on the next day.
	d1 := time.UnixMilli(1000).UTC().Format("2006-01-02")
	d2 := time.UnixMilli(1000).UTC().AddDate(0, 0, 1).Format("2006-01-02")
	anRun(t, d, "p1", "run1", 1000, 9000, "mst_a", false, "passed")
	setProp(t, d, "run1", "component", "api", "file")
	setProp(t, d, "run1", "component", "web", "api") // api wins
	anRun(t, d, "p1", "run2", 1100, 9100, "", false, "violated")
	setProp(t, d, "run2", "component", "api", "ci")
	anRun(t, d, "p1", "run3", 1200, 9200, "mst_a", true, "passed")
	anRun(t, d, "p1", "run4", 1000+86400000, 9000+86400000, "", false, "")

	for _, day := range []string{d1, d2} {
		if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "component", 10000); err != nil {
			t.Fatal(err)
		}
	}
	runs, failed, gates, gatePassed, dur, _ := analyticsRow(t, d, d1, "p1", "mst_a", "component", "web")
	if runs != 1 || failed != 1 || gates != 1 || gatePassed != 1 || dur != 8000 {
		t.Fatalf("assigned+promoted=web bucket: runs=%d failed=%d gates=%d/%d dur=%d", runs, failed, gates, gatePassed, dur)
	}
	runs2, _, gates2, gatePassed2, _, _ := analyticsRow(t, d, d1, "p1", "", "component", "api")
	if runs2 != 1 || gates2 != 1 || gatePassed2 != 0 {
		t.Fatalf("unassigned+promoted=api bucket: runs=%d gates=%d/%d (run2 gate=violated)", runs2, gates2, gatePassed2)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM analytics_daily WHERE project_id = 'p1'`); n != 3 {
		t.Fatalf("3 buckets expected (d1: mst_a/web + unassigned/api, d2: unassigned/no-value), got %d", n)
	}
}

func setProp(t *testing.T, d *DB, run, key, value, source string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, ?)`),
		run, key, value, source); err != nil {
		t.Fatal(err)
	}
}

// TestRollupIdempotentAndLateResults: re-running the day never doubles;
// a late result landing on an OLD day is picked up by re-rolling that
// day (the re-rollup correctness battery item).
func TestRollupIdempotentAndLateResults(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	day := time.UnixMilli(1000).UTC().Format("2006-01-02")
	anRun(t, d, "p1", "run1", 1000, 9000, "", false, "")

	for i := 0; i < 3; i++ {
		if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "", int64(10000+i)); err != nil {
			t.Fatal(err)
		}
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM analytics_daily WHERE project_id = 'p1'`); n != 1 {
		t.Fatalf("idempotent re-roll must keep 1 row, got %d", n)
	}

	// A late run created TODAY but... no: a run created on the OLD day
	// (backdated upload). The day re-roll must pick it up.
	anRun(t, d, "p1", "run_late", 1500, 9500, "", false, "")
	if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "", 20000); err != nil {
		t.Fatal(err)
	}
	if runs, _, _, _, _, _ := analyticsRow(t, d, day, "p1", "", "", ""); runs != 2 {
		t.Fatalf("late-arriving run must re-roll into the day: runs=%d want 2", runs)
	}
}

// TestRollupPromotedKeyChange: switching the promoted key starts a fresh
// slice; the old dimension's rows stay (self-describing, never silently
// erased).
func TestRollupPromotedKeyChange(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	day := time.UnixMilli(1000).UTC().Format("2006-01-02")
	anRun(t, d, "p1", "run1", 1000, 9000, "", false, "")
	setProp(t, d, "run1", "component", "api", "file")
	setProp(t, d, "run1", "team", "core", "file")

	if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "component", 10000); err != nil {
		t.Fatal(err)
	}
	if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "team", 11000); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM analytics_daily WHERE project_id = 'p1' AND promoted_key = 'component'`); n != 1 {
		t.Fatalf("old key slice must survive, got %d rows", n)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM analytics_daily WHERE project_id = 'p1' AND promoted_key = 'team'`); n != 1 {
		t.Fatalf("new key slice must exist, got %d rows", n)
	}
}

// --- the watermarks ----------------------------------------------------------------

// TestWatermarkWalks: the finished-run keyset walk and the results walk
// advance correctly and see late finishes / late results.
func TestWatermarkWalks(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_a", "open")
	anCase(t, d, "p1", "c1")
	anRun(t, d, "p1", "run1", 1000, 2000, "mst_a", false, "")
	anResult(t, d, "r1", "run1", "c1", 1, "passed", 1100, false)
	anRun(t, d, "p1", "run2", 3000, 0, "", false, "") // live: never walked

	runs, err := d.FinishedRunsAfter(ctx, d.Read, 0, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].ID != "run1" {
		t.Fatalf("finished walk = %+v", runs)
	}
	// Keyset: same cursor position → nothing new.
	runs, err = d.FinishedRunsAfter(ctx, d.Read, runs[0].FinishedAt, runs[0].ID, 100)
	if err != nil || len(runs) != 0 {
		t.Fatalf("keyset must be strict: %+v err=%v", runs, err)
	}

	w, err := d.ResultsAfter(ctx, d.Read, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	if w.MaxAt != 1100 || len(w.Milestones) != 1 || w.Rows != 1 {
		t.Fatalf("results walk = %+v maxAt=%d", w.Milestones, w.MaxAt)
	}
	if !w.Days[AnalyticsDayRef{Project: "p1", Day: UTCDayOf(1000)}] {
		t.Fatalf("results walk must name the run's created day: %+v", w.Days)
	}
	// A late result past the cursor is seen.
	anResult(t, d, "r2", "run1", "c1", 2, "failed", 5000, false)
	w, err = d.ResultsAfter(ctx, d.Read, 1100, 100)
	if err != nil {
		t.Fatal(err)
	}
	if w.MaxAt != 5000 || len(w.Milestones) != 1 {
		t.Fatalf("late result walk = %+v maxAt=%d", w.Milestones, w.MaxAt)
	}

	// Watermark persistence round-trip.
	if err := d.SetAnalyticsWatermark(ctx, d.Write, AnalyticsWatermarkFinished, 2000, "run1", 9999); err != nil {
		t.Fatal(err)
	}
	num, text, err := d.AnalyticsWatermark(ctx, d.Read, AnalyticsWatermarkFinished)
	if err != nil || num != 2000 || text != "run1" {
		t.Fatalf("watermark round-trip: %d/%s err=%v", num, text, err)
	}
}

// --- the fix-round battery (review FIX-FIRST) -------------------------------------

// TestFillSkipsReleasedMilestone: released/archived milestones are
// FROZEN — runs assigned after the release never mutate the census
// (force=false no-ops; force=true is the release transition's own
// write); a manual unrelease re-enables the live fill.
func TestFillSkipsReleasedMilestone(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_r", "open")
	anCase(t, d, "p1", "c1")
	anCase(t, d, "p1", "c9")
	anRun(t, d, "p1", "run1", 1000, 2000, "mst_r", false, "")
	anResult(t, d, "r1", "run1", "c1", 1, "failed", 1100, false)
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_r", 3000, false); err != nil {
		t.Fatal(err)
	}

	// Release, then a NEW run lands on the milestone.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE milestones SET status = 'released', released_at = 3500 WHERE id = 'mst_r'`)); err != nil {
		t.Fatal(err)
	}
	anRun(t, d, "p1", "run2", 4000, 5000, "mst_r", false, "")
	anResult(t, d, "r9", "run2", "c9", 1, "passed", 4100, false)

	// force=false: the fill no-ops — the census stays the release pair.
	if res, err := d.FillMilestoneCases(ctx, d.Write, "mst_r", 6000, false); err != nil || res.Upserted != 0 {
		t.Fatalf("released fill must no-op: %+v err=%v", res, err)
	}
	if _, _, _, ok := milestoneCaseRow(t, d, "mst_r", "c9"); ok {
		t.Fatal("a post-release run must NOT stamp (census frozen at release)")
	}

	// force=true (the release transition's own write path) fills through.
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_r", 6500, true); err != nil {
		t.Fatal(err)
	}
	// Undo the force fill so the unrelease half starts from the frozen pair.
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM milestone_cases WHERE case_id = 'c9'`); err != nil {
		t.Fatal(err)
	}

	// Manual unrelease re-enables the live fill.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE milestones SET status = 'open' WHERE id = 'mst_r'`)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_r", 7000, false); err != nil {
		t.Fatal(err)
	}
	if _, _, _, ok := milestoneCaseRow(t, d, "mst_r", "c9"); !ok {
		t.Fatal("unreleased milestone must fill again (c9 stamps)")
	}

	// Archived freezes the same way.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE milestones SET status = 'archived' WHERE id = 'mst_r'`)); err != nil {
		t.Fatal(err)
	}
	anCase(t, d, "p1", "c8")
	anRun(t, d, "p1", "run3", 8000, 9000, "mst_r", false, "")
	anResult(t, d, "r8", "run3", "c8", 1, "passed", 8100, false)
	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_r", 9500, false); err != nil {
		t.Fatal(err)
	}
	if _, _, _, ok := milestoneCaseRow(t, d, "mst_r", "c8"); ok {
		t.Fatal("archived milestone must not stamp either")
	}
}

// TestFillKnownAlignedWithRunVerdict: the census "known" flag mirrors
// the run verdict's fail-knowledge law (internal/ingest/verdict.go) —
// an OPEN defect through a result occurrence OR a case link; a CLOSED
// defect, a bare match-time defect_id snapshot, or a non-failing status
// is NOT known.
func TestFillKnownAlignedWithRunVerdict(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_k", "open")

	seed := func(caseID string) string {
		anCase(t, d, "p1", caseID)
		anRun(t, d, "p1", "run_"+caseID, 1000, 2000, "mst_k", false, "")
		return "run_" + caseID
	}

	// k1: failed + OPEN defect occurrence -> known.
	run := seed("k1")
	anResult(t, d, "res_k1", run, "k1", 1, "failed", 1100, true)
	// k2: failed + occurrence to a FIXED defect -> NOT known (resolved).
	run = seed("k2")
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, defect_id, created_at)
		VALUES (?, 'res_k2', ?, 'p1', 'k2', 'f.json', 1, 'failed', 'dfc_res_k2', 1200)`),
		time.Now().UnixNano(), run); err != nil {
		t.Fatal(err)
	}
	anDefectLink(t, d, "dfc_res_k2", "res_k2", run, "k2", "fixed")
	// k3: failed, NO occurrence, but a CASE-level link to an open defect -> known.
	run = seed("k3")
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO defects (id, project_id, title, state, created_at, updated_at)
		VALUES ('dfc_caselink_k3', 'p1', 'linked', 'new', 1, 1)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO defect_links (defect_id, case_id, created_at)
		VALUES ('dfc_caselink_k3', 'k3', 1)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		VALUES (?, 'res_k3', ?, 'p1', 'k3', 'f.json', 1, 'failed', 1300)`),
		time.Now().UnixNano(), run); err != nil {
		t.Fatal(err)
	}
	// k4: PASSED with an open-defect occurrence -> NOT known (fails only).
	run = seed("k4")
	anResult(t, d, "res_k4", run, "k4", 1, "passed", 1400, true)
	// k5: failed with ONLY the match-time defect_id snapshot (no
	// occurrence, no link) -> NOT known under the aligned law.
	run = seed("k5")
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, defect_id, created_at)
		VALUES (?, 'res_k5', ?, 'p1', 'k5', 'f.json', 1, 'failed', 'dfc_snapshot_only', 1500)`),
		time.Now().UnixNano(), run); err != nil {
		t.Fatal(err)
	}

	if _, err := d.FillMilestoneCases(ctx, d.Write, "mst_k", 9000, false); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"k1": 1, "k2": 0, "k3": 1, "k4": 0, "k5": 0}
	for caseID, k := range want {
		if _, got, _, ok := milestoneCaseRow(t, d, "mst_k", caseID); !ok || got != k {
			t.Fatalf("%s known = %d (ok=%v), want %d", caseID, got, ok, k)
		}
	}
	// The census agrees: 2 known fails, 2 new fails, 1 passed -> failed.
	c, err := d.MilestoneVerdictCounts(ctx, d.Read, "mst_k")
	if err != nil {
		t.Fatal(err)
	}
	if c.KnownFail != 2 || c.NewFailed != 2 || c.Passed != 1 {
		t.Fatalf("census = %+v, want known=2 new=2 passed=1", c)
	}
}

// TestWatermarkNeverRewinds: the cursor only advances — a stale writer
// (an overlapping CLI pass that walked an older chunk) can never drag
// it back past a newer position; equal positions are no-ops.
func TestWatermarkNeverRewinds(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	mustSet := func(num int64, text string) {
		t.Helper()
		if err := d.SetAnalyticsWatermark(ctx, d.Write, AnalyticsWatermarkFinished, num, text, 1); err != nil {
			t.Fatal(err)
		}
	}
	read := func() (int64, string) {
		num, text, err := d.AnalyticsWatermark(ctx, d.Read, AnalyticsWatermarkFinished)
		if err != nil {
			t.Fatal(err)
		}
		return num, text
	}

	mustSet(2000, "run1")
	if num, text := read(); num != 2000 || text != "run1" {
		t.Fatalf("round-trip = %d/%s", num, text)
	}
	// An older position must not rewind.
	mustSet(1000, "run9")
	if num, text := read(); num != 2000 || text != "run1" {
		t.Fatalf("rewind blocked: got %d/%s, want 2000/run1", num, text)
	}
	// Equal num, lesser id must not rewind (keyset order).
	mustSet(2000, "run0")
	if num, text := read(); num != 2000 || text != "run1" {
		t.Fatalf("id rewind blocked: got %d/%s, want 2000/run1", num, text)
	}
	// Equal num, greater id advances (same millisecond, later run).
	mustSet(2000, "run2")
	if num, text := read(); num != 2000 || text != "run2" {
		t.Fatalf("id advance = %d/%s, want 2000/run2", num, text)
	}
	// Strictly ahead always advances.
	mustSet(3000, "")
	if num, text := read(); num != 3000 || text != "" {
		t.Fatalf("advance = %d/%s, want 3000/\"\"", num, text)
	}
}

// TestRollupPromotedValueCapped: promoted values past 256 chars
// truncate into the PK bucket (the PG btree entry limit); values
// sharing the 256-char prefix collapse into ONE bucket.
func TestRollupPromotedValueCapped(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	day := time.UnixMilli(1000).UTC().Format("2006-01-02")
	anRun(t, d, "p1", "run1", 1000, 9000, "", false, "")
	setProp(t, d, "run1", "component", strings.Repeat("x", 300), "file")
	anRun(t, d, "p1", "run2", 1100, 9100, "", false, "")
	// Same 256-char prefix, different tail: collapses with run1.
	setProp(t, d, "run2", "component", strings.Repeat("x", 299)+"y", "file")

	if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "component", 10000); err != nil {
		t.Fatal(err)
	}
	runs, _, _, _, _, _ := analyticsRow(t, d, day, "p1", "", "component", strings.Repeat("x", AnalyticsPromotedValueMax))
	if runs != 2 {
		t.Fatalf("capped bucket runs = %d, want 2 (prefix collapse)", runs)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM analytics_daily WHERE project_id = 'p1'`); n != 1 {
		t.Fatalf("buckets = %d, want exactly 1 (the truncated bucket)", n)
	}
}

// TestResultsWalkRowsTruncationAndDays: the walk counts ROWS (not
// distinct milestones) — a LIMIT cut mid-millisecond is detected
// (Rows >= limit) so the caller re-reads from MaxAt-1; the day set
// names every affected (project, run-created-day) slice, unassigned
// runs included.
func TestResultsWalkRowsTruncationAndDays(t *testing.T) {
	d := newAnalyticsTestDB(t)
	ctx := context.Background()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_a", "open")
	day1 := UTCDayOf(1000)
	day2 := UTCDayOf(1000 + 86400000)

	// Two DISTINCT rows at ms 100 (assigned runs with different
	// created_at), two more at ms 200 (unassigned runs, next day).
	for _, c := range []string{"c1", "c2", "c3", "c4"} {
		anCase(t, d, "p1", c)
	}
	anRun(t, d, "p1", "run_a", 1000, 2000, "mst_a", false, "")
	anResult(t, d, "res_a1", "run_a", "c1", 1, "failed", 100, false)
	anRun(t, d, "p1", "run_c", 1100, 2100, "mst_a", false, "")
	anResult(t, d, "res_c1", "run_c", "c2", 1, "failed", 100, false)
	anRun(t, d, "p1", "run_b", 1000+86400000, 2000+86400000, "", false, "")
	anResult(t, d, "res_b1", "run_b", "c3", 1, "passed", 200, false)
	anRun(t, d, "p1", "run_d", 1100+86400000, 2100+86400000, "", false, "")
	anResult(t, d, "res_d1", "run_d", "c4", 1, "passed", 200, false)

	// LIMIT 3 cuts INSIDE millisecond 200: Rows reports the truncation.
	w, err := d.ResultsAfter(ctx, d.Read, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	if w.Rows != 3 || w.MaxAt != 200 {
		t.Fatalf("truncated walk = rows %d maxAt %d, want 3/200", w.Rows, w.MaxAt)
	}
	if len(w.Milestones) != 1 || w.Milestones["mst_a"] != "p1" {
		t.Fatalf("milestones = %+v (assigned only)", w.Milestones)
	}
	if !w.Days[AnalyticsDayRef{Project: "p1", Day: day1}] || !w.Days[AnalyticsDayRef{Project: "p1", Day: day2}] {
		t.Fatalf("days must cover BOTH run-created days (unassigned too): %+v", w.Days)
	}

	// The maxAt-1 re-read sees the whole shared millisecond.
	w, err = d.ResultsAfter(ctx, d.Read, w.MaxAt-1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if w.Rows != 2 || w.MaxAt != 200 {
		t.Fatalf("re-read = rows %d maxAt %d, want 2/200 (both ms-200 rows)", w.Rows, w.MaxAt)
	}
	if len(w.Milestones) != 0 {
		t.Fatalf("unassigned rows contribute no fill milestones: %+v", w.Milestones)
	}
	if !w.Days[AnalyticsDayRef{Project: "p1", Day: day2}] {
		t.Fatalf("re-read must still name day2: %+v", w.Days)
	}
}
