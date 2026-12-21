// Analytics rollup engine (openspec add-analytics-foundations,
// section 2) — the SQL half shared by every caller, mirroring the
// section-1 derivation engine's shape (pure laws in comments, exported
// transaction-friendly functions, no caller ownership):
//
//   - FillMilestoneCases: the per-milestone per-case FINAL status fill
//     (last finished-run result per case, latest seq within the run) —
//     the post-retention "what was in 1.2.3" answer. Set-based,
//     idempotent: a re-run recomputes the same rows. Runs whose runs are
//     retention-purged keep their stamps (no FK + the tombstone guard in
//     the stale delete) — that is the design goal, not drift. RELEASED
//     and ARCHIVED milestones are FROZEN: the fill no-ops for them
//     (force=true is the release transition's own write) so runs
//     assigned/merged after the release never make the census disagree
//     with the frozen verdict; a manual unrelease re-enables the fill.
//   - RecomputeMilestoneVerdict: the ordered rule over milestone_cases
//     (new failed > broken > known > unknown/not-run > passed), frozen
//     once the milestone is released.
//   - RollupProjectDay: the analytics_daily slice replace for one
//     (project, day, promoted key) — a pure function of live testruns,
//     so re-runs never double and late-arriving results re-rollup
//     correctly (recompute the day). CONCURRENCY (Postgres): two
//     concurrent recomputes of the same slice race DELETE+INSERT in
//     separate transactions and can deadlock; the loser errors and the
//     next idempotent pass heals — accepted, the job registry's lease
//     already serializes same-name runs (job + manual CLI `job run` is
//     the remaining overlap window).
//   - watermark cursors + keyset walks (the ops job's incremental) and
//     the reconcile entry points (full passes for existing data).
//
// WHO CALLS: the query service (assignment changes, merges, re-derive,
// release freeze — same transaction as the assignment write), the ops
// analytics-rollup job (run finishes + result writes since the
// watermark, trailing-day rollup), and — later lanes — ingest's finish
// path (exported here precisely so that wiring is one call, not a
// rewrite). Every function takes a MilestoneExecer so callers choose the
// transaction; none of them commits.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Milestone verdict values (the ordered rule, tasks.md section 2). The
// order is law: failed (a NEW fail — not defect-linked) is worse than
// broken, broken worse than known (a fail linked to an open defect at
// stamp time), known worse than unknown (unknown results and skipped —
// not-run — cases), unknown worse than passed.
const (
	MilestoneVerdictFailed  = "failed"
	MilestoneVerdictBroken  = "broken"
	MilestoneVerdictKnown   = "known"
	MilestoneVerdictUnknown = "unknown"
	MilestoneVerdictPassed  = "passed"
)

// milestoneKnownSQL mirrors the run verdict's fail-knowledge law
// (internal/ingest/verdict.go knownFailLinkExists — drift here silently
// forks the two "known" surfaces, so this MUST stay in lockstep): a
// failing result is known when an OPEN defect (state new|known) is
// attached to the result (defect_occurrences — the match-time link) or
// linked to its CASE (defect_links — manual or scope-confirmed). The
// match-time defect_id snapshot alone is NOT sufficient: a defect that
// has since closed (fixed/verified/invalid) makes the fail no longer
// known, exactly like the run's frozen cnt_known_fails would present
// it. The project guard rides the join's testruns row (t.project_id) —
// no extra placeholder, so the statement's arg order stays stable.
const milestoneKnownSQL = `CASE WHEN r.status IN ('failed','broken') AND (
		EXISTS (SELECT 1 FROM defect_occurrences o JOIN defects d ON d.id = o.defect_id
			WHERE o.result_id = r.id AND d.project_id = t.project_id AND d.state IN ('new','known'))
		OR EXISTS (SELECT 1 FROM defect_links dl JOIN defects d ON d.id = dl.defect_id
			WHERE dl.case_id = r.case_id AND d.project_id = t.project_id AND d.state IN ('new','known'))
	) THEN 1 ELSE 0 END`

// milestoneFinalRowsSQL is the per-milestone per-case FINAL computation:
// the latest finished assigned run's latest result per case. Ordering is
// (run created_at, run id, result seq) DESC — ingest-time run order
// (deterministic; created_at is when the run entered the system), and
// within one run the per-testrun ingest law (latest seq wins per case).
// hidden runs/results never stamp (the add-deletion-hiding seam); a
// purge mark only ever rides hidden, so hidden=0 covers it.
const milestoneFinalRowsSQL = `
	FROM test_results r
	JOIN testruns t ON t.id = r.testrun_id
	WHERE t.milestone_id = ? AND t.hidden = 0 AND r.hidden = 0
	      AND t.finished_at IS NOT NULL`

// FillMilestoneCasesResult reports one fill pass.
type FillMilestoneCasesResult struct {
	Upserted int64 // rows inserted or updated (live-evidence cases)
	Deleted  int64 // stale rows removed (unassigned/hidden evidence, not purged-memory)
}

// FillMilestoneCases recomputes one milestone's milestone_cases slice
// inside the caller's transaction. Three set-based statements:
//
//  1. UPSERT the live final rows (cases with evidence in the
//     milestone's live finished runs) — live truth always wins;
//  2. DELETE stale rows: cases with NO live evidence whose stamping run
//     is NOT retention-purged. A tombstoned run's stamps are the
//     post-retention memory — the fill never erases them, only a LIVE
//     newer result may supersede (via the upsert).
//
// A milestone deleted mid-flight fills nothing (its cases cascade with
// it). RELEASED/ARCHIVED milestones skip the whole pass unless force —
// the release freeze (the census and the frozen verdict stay the pair
// they were stamped as; only a manual unrelease re-enables the fill).
// The pass is idempotent: same world in, same rows out.
func (d *DB) FillMilestoneCases(ctx context.Context, ex MilestoneExecer, milestoneID string, now int64, force bool) (FillMilestoneCasesResult, error) {
	var org, project, status string
	err := ex.QueryRowContext(ctx, d.Rebind(
		`SELECT org_id, project_id, status FROM milestones WHERE id = ?`), milestoneID).Scan(&org, &project, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return FillMilestoneCasesResult{}, nil // gone: the cascade owns its rows
	}
	if err != nil {
		return FillMilestoneCasesResult{}, fmt.Errorf("milestone fill read: %w", err)
	}
	if !force && (status == "released" || status == "archived") {
		return FillMilestoneCasesResult{}, nil // frozen: the release pair stays
	}

	res, err := ex.ExecContext(ctx, d.Rebind(`
		INSERT INTO milestone_cases (milestone_id, org_id, project_id, case_id, testrun_id, status, known, created_at, updated_at)
		SELECT ?, ?, ?, f.case_id, f.testrun_id, f.status, f.known, ?, ?
		FROM (
			SELECT r.case_id, r.testrun_id, r.status,
			       `+milestoneKnownSQL+` AS known,
			       ROW_NUMBER() OVER (PARTITION BY r.case_id
			           ORDER BY t.created_at DESC, t.id DESC, r.seq DESC) AS rn
			`+milestoneFinalRowsSQL+`
		) f
		WHERE f.rn = 1
		ON CONFLICT (milestone_id, case_id) DO UPDATE SET
			testrun_id = excluded.testrun_id,
			status = excluded.status,
			known = excluded.known,
			updated_at = excluded.updated_at`),
		milestoneID, org, project, now, now, milestoneID)
	if err != nil {
		return FillMilestoneCasesResult{}, fmt.Errorf("milestone cases fill: %w", err)
	}
	out := FillMilestoneCasesResult{}
	out.Upserted, _ = res.RowsAffected()

	// The stale delete: rows whose case lost ALL live evidence go —
	// UNLESS their run was retention-purged (run_purge_tombstones): those
	// rows are the milestone's surviving memory of a pruned run and stay
	// until a live result supersedes them through the upsert above.
	res, err = ex.ExecContext(ctx, d.Rebind(`
		DELETE FROM milestone_cases
		WHERE milestone_id = ?
		  AND testrun_id NOT IN (SELECT run_id FROM run_purge_tombstones)
		  AND case_id NOT IN (
			SELECT case_id FROM (
				SELECT r.case_id,
				       ROW_NUMBER() OVER (PARTITION BY r.case_id
				           ORDER BY t.created_at DESC, t.id DESC, r.seq DESC) AS rn
				`+milestoneFinalRowsSQL+`
			) f WHERE f.rn = 1)`), milestoneID, milestoneID)
	if err != nil {
		return out, fmt.Errorf("milestone cases stale delete: %w", err)
	}
	out.Deleted, _ = res.RowsAffected()
	return out, nil
}

// MilestoneVerdictCounts is the class census behind the verdict (the
// readiness summary surface reads the same numbers).
type MilestoneVerdictCounts struct {
	NewFailed int64 // failed, not defect-linked  -> verdict failed
	Broken    int64 // broken                     -> verdict broken
	KnownFail int64 // failed, open-defect-linked (the verdict law) -> verdict known
	Unknown   int64 // unknown results            -> verdict unknown
	NotRun    int64 // skipped (planned, never ran) -> verdict unknown
	Passed    int64 // passed                     -> verdict passed
}

// Total is the case census.
func (c MilestoneVerdictCounts) Total() int64 {
	return c.NewFailed + c.Broken + c.KnownFail + c.Unknown + c.NotRun + c.Passed
}

// WorstClass maps the census to the verdict by the ordered rule; ""
// when the milestone has no case stamps at all (no data, no verdict).
func (c MilestoneVerdictCounts) WorstClass() string {
	switch {
	case c.NewFailed > 0:
		return MilestoneVerdictFailed
	case c.Broken > 0:
		return MilestoneVerdictBroken
	case c.KnownFail > 0:
		return MilestoneVerdictKnown
	case c.Unknown+c.NotRun > 0:
		return MilestoneVerdictUnknown
	case c.Passed > 0:
		return MilestoneVerdictPassed
	default:
		return ""
	}
}

// MilestoneVerdictCounts reads the class census of one milestone's
// milestone_cases.
func (d *DB) MilestoneVerdictCounts(ctx context.Context, q MilestoneQueryer, milestoneID string) (MilestoneVerdictCounts, error) {
	var c MilestoneVerdictCounts
	err := q.QueryRowContext(ctx, d.Rebind(`
		SELECT
			COALESCE(SUM(CASE WHEN status = 'failed'  AND known = 0 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'broken'                      THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'failed'  AND known = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'unknown'                     THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'skipped'                     THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'passed'                      THEN 1 ELSE 0 END), 0)
		FROM milestone_cases WHERE milestone_id = ?`), milestoneID).
		Scan(&c.NewFailed, &c.Broken, &c.KnownFail, &c.Unknown, &c.NotRun, &c.Passed)
	if err != nil {
		return c, fmt.Errorf("milestone verdict counts: %w", err)
	}
	return c, nil
}

// RecomputeMilestoneVerdict applies the ordered rule over one
// milestone's milestone_cases and writes milestones.verdict/verdict_at.
//
// FROZEN AT RELEASED (the Opus snapshot posture): once status is
// 'released' (or 'archived' — a retired entity keeps its last verdict)
// the write is skipped unless force=true. The release transition itself
// passes force=true (the query service's UpdateMilestone) so the final
// verdict lands in the SAME transaction as the status flip, then stays.
// An empty milestone (no stamps) carries verdict NULL — no data, no
// verdict — and never writes verdict_at.
func (d *DB) RecomputeMilestoneVerdict(ctx context.Context, ex MilestoneExecer, milestoneID string, now int64, force bool) (verdict string, changed bool, err error) {
	var status string
	var cur sql.NullString
	err = ex.QueryRowContext(ctx, d.Rebind(
		`SELECT status, verdict FROM milestones WHERE id = ?`), milestoneID).Scan(&status, &cur)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("milestone verdict read: %w", err)
	}
	if !force && (status == "released" || status == "archived") {
		v := ""
		if cur.Valid {
			v = cur.String
		}
		return v, false, nil // frozen
	}
	counts, err := d.MilestoneVerdictCounts(ctx, ex, milestoneID)
	if err != nil {
		return "", false, err
	}
	next := counts.WorstClass()
	if next == "" {
		if !cur.Valid {
			return "", false, nil
		}
		if _, err := ex.ExecContext(ctx, d.Rebind(
			`UPDATE milestones SET verdict = NULL, updated_at = ? WHERE id = ?`), now, milestoneID); err != nil {
			return "", false, fmt.Errorf("milestone verdict clear: %w", err)
		}
		return "", true, nil
	}
	if cur.Valid && cur.String == next {
		// Same verdict, fresh stamp time (a recompute happened); the
		// write is cheap and keeps verdict_at meaningful.
		if _, err := ex.ExecContext(ctx, d.Rebind(
			`UPDATE milestones SET verdict_at = ? WHERE id = ?`), now, milestoneID); err != nil {
			return "", false, fmt.Errorf("milestone verdict stamp: %w", err)
		}
		return next, false, nil
	}
	if _, err := ex.ExecContext(ctx, d.Rebind(
		`UPDATE milestones SET verdict = ?, verdict_at = ?, updated_at = ? WHERE id = ?`),
		next, now, now, milestoneID); err != nil {
		return "", false, fmt.Errorf("milestone verdict write: %w", err)
	}
	return next, true, nil
}

// --- analytics_daily --------------------------------------------------------

// DayBounds answers the UTC millisecond span [start, end) of a
// YYYY-MM-DD bucket key. Lexical-day arithmetic stays in Go: date
// functions are the least portable corner of SQL.
func DayBounds(day string) (start, end int64, ok bool) {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return 0, 0, false
	}
	u := t.UTC()
	return u.UnixMilli(), u.AddDate(0, 0, 1).UnixMilli(), true
}

// AnalyticsPromotedValueMax caps a promoted property value's bucket
// key length in analytics_daily (LEFT() in the rollup SELECT). The PK
// carries promoted_value; Postgres btree index entries top out around
// 2.7KB — an unbounded property value would make the whole INSERT fail
// on PG long before SQLite noticed. Values past the cap truncate
// (pathological dimensions; distinct >256-char prefixes collapse).
const AnalyticsPromotedValueMax = 256

// RollupProjectDay replaces the analytics_daily slice of one
// (project, day, promoted key) — DELETE then INSERT..SELECT inside the
// CALLER's transaction (callers pass a tx for the pair to be atomic).
// Every row is a pure function of the live testruns: hidden runs
// excluded, unassigned runs in the ” milestone bucket, runs without
// the promoted property in the ” value bucket. A promoted key of ”
// rolls up WITHOUT the property dimension (key/value both ”).
// Returns the number of bucket rows written.
func (d *DB) RollupProjectDay(ctx context.Context, ex MilestoneExecer, projectID, day, promotedKey string, now int64) (int64, error) {
	start, end, ok := DayBounds(day)
	if !ok {
		return 0, fmt.Errorf("rollup: bucket day %q is not YYYY-MM-DD", day)
	}
	var orgID string
	if err := ex.QueryRowContext(ctx, d.Rebind(
		`SELECT org_id FROM projects WHERE id = ?`), projectID).Scan(&orgID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil // project gone: nothing to roll up
		}
		return 0, fmt.Errorf("rollup: project read: %w", err)
	}

	// The promoted-property winner per run (the precedence law:
	// api > ci > executor > transform:<id> > file; first-seen wins ties
	// inside a tier — one row per (testrun, key, source) makes the
	// ROW_NUMBER deterministic).
	promotedJoin := ""
	promotedValue := "''"
	promotedGroupBy := ""
	promotedArgs := []any{}
	if promotedKey != "" {
		promotedJoin = `
		LEFT JOIN (
			SELECT testrun_id, value FROM (
				SELECT testrun_id, value,
				       ROW_NUMBER() OVER (PARTITION BY testrun_id ORDER BY
				           CASE WHEN source = 'api' THEN 0
				                WHEN source = 'ci' THEN 1
				                WHEN source = 'executor' THEN 2
				                WHEN source LIKE 'transform:%' THEN 3
				                ELSE 4 END, source) AS rn
				FROM testrun_properties
				WHERE key = ? AND TRIM(value) <> ''
			) w WHERE w.rn = 1
		) pv ON pv.testrun_id = t.id`
		// SUBSTR(x, 1, n) is portable (SQLite + Postgres); '' stays ''. The
		// cap is the PK law above — same expression in SELECT and GROUP BY.
		promotedValue = fmt.Sprintf("SUBSTR(COALESCE(pv.value, ''), 1, %d)", AnalyticsPromotedValueMax)
		promotedGroupBy = ", " + promotedValue
		promotedArgs = append(promotedArgs, promotedKey)
	}
	// THE GROUP BY LAW: the GROUP BY names an expression, never a bare
	// constant. The '' literal in the SELECT list is lawful on both
	// dialects, but as a GROUP BY term it is SQLSTATE 42601 on Postgres
	// (grouping-inert on SQLite — the defect this shape closed), so
	// promotedValue joins the GROUP BY text only under a promoted key; no
	// placeholder moves, the args order the function documents is unchanged.

	if _, err := ex.ExecContext(ctx, d.Rebind(
		`DELETE FROM analytics_daily WHERE project_id = ? AND bucket_day = ? AND promoted_key = ?`),
		projectID, day, promotedKey); err != nil {
		return 0, fmt.Errorf("rollup: slice delete: %w", err)
	}

	// Placeholder order matches the SQL TEXT exactly: SELECT-list
	// literals (day, project, org, promoted key, the two stamps), THEN
	// the join's key (the JOIN clause follows the select list), THEN the
	// WHERE literals (project, start, end).
	args := append([]any{day, projectID, orgID, promotedKey}, now, now)
	args = append(args, promotedArgs...)
	args = append(args, projectID, start, end)
	res, err := ex.ExecContext(ctx, d.Rebind(`
		INSERT INTO analytics_daily (
			bucket_day, project_id, org_id, milestone_id, promoted_key, promoted_value,
			cnt_runs, cnt_runs_failed, cnt_passed, cnt_failed, cnt_broken, cnt_skipped,
			cnt_unknown, cnt_total, cnt_flaky, cnt_known_fails, cnt_new_fails,
			duration_ms, cnt_gate_runs, cnt_gate_passed, created_at, updated_at)
		SELECT ?, ?, ?, COALESCE(t.milestone_id, ''), ?, `+promotedValue+`,
			COUNT(*),
			SUM(CASE WHEN t.verdict IN ('failed', 'broken') THEN 1 ELSE 0 END),
			SUM(t.cnt_passed), SUM(t.cnt_failed), SUM(t.cnt_broken), SUM(t.cnt_skipped),
			SUM(t.cnt_unknown), SUM(t.cnt_total), SUM(t.cnt_flaky),
			SUM(t.cnt_known_fails), SUM(t.cnt_new_fails),
			SUM(CASE WHEN t.started_at IS NOT NULL AND t.ended_at IS NOT NULL
			         AND t.ended_at > t.started_at THEN t.ended_at - t.started_at ELSE 0 END),
			SUM(CASE WHEN t.gate_outcome <> '' THEN 1 ELSE 0 END),
			SUM(CASE WHEN t.gate_outcome = 'passed' THEN 1 ELSE 0 END),
			?, ?
		FROM testruns t`+promotedJoin+`
		WHERE t.project_id = ? AND t.created_at >= ? AND t.created_at < ? AND t.hidden = 0
		GROUP BY COALESCE(t.milestone_id, '')`+promotedGroupBy), args...)
	if err != nil {
		return 0, fmt.Errorf("rollup: slice insert: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// --- watermark cursors + keyset walks (the ops job's incremental) -------------

// Analytics watermark cursor names (analytics_state rows).
const (
	AnalyticsWatermarkFinished = "milestone_cases.finished_at" // (finished_at, run id)
	AnalyticsWatermarkResults  = "milestone_cases.results_at"  // result created_at
)

// AnalyticsWatermark reads one cursor (zero values = never walked).
func (d *DB) AnalyticsWatermark(ctx context.Context, q MilestoneQueryer, name string) (num int64, text string, err error) {
	err = q.QueryRowContext(ctx, d.Rebind(
		`SELECT value_num, value_text FROM analytics_state WHERE name = ?`), name).Scan(&num, &text)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", nil
	}
	if err != nil {
		return 0, "", fmt.Errorf("analytics watermark %s: %w", name, err)
	}
	return num, text, nil
}

// SetAnalyticsWatermark advances one cursor and NEVER REWINDS: the
// upsert only fires when the new position is strictly ahead in the
// keyset order ((num, text) lexicographic — the walk's ORDER BY). An
// overlapping job + manual CLI pass therefore can never drag a cursor
// back to the earlier runner's position (a rewind would silently skip
// re-walking everything between); equal positions are no-ops. What this
// guard does NOT fix (accepted, noted for Postgres): two concurrent
// passes may still walk the SAME chunk and race their day rollups —
// idempotent fills + slice-replace rollups make the overlap harmless
// beyond a possible deadlock (loser errors, next pass heals); see the
// RollupProjectDay concurrency note.
func (d *DB) SetAnalyticsWatermark(ctx context.Context, ex MilestoneExecer, name string, num int64, text string, now int64) error {
	if _, err := ex.ExecContext(ctx, d.Rebind(`
		INSERT INTO analytics_state (name, value_num, value_text, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (name) DO UPDATE SET
			value_num = excluded.value_num, value_text = excluded.value_text,
			updated_at = excluded.updated_at
		WHERE excluded.value_num > analytics_state.value_num
		   OR (excluded.value_num = analytics_state.value_num
		       AND excluded.value_text > analytics_state.value_text)`), name, num, text, now); err != nil {
		return fmt.Errorf("analytics watermark %s: %w", name, err)
	}
	return nil
}

// AnalyticsDirtyRun is one finished run the milestone fill must see.
type AnalyticsDirtyRun struct {
	ID          string
	ProjectID   string
	MilestoneID string // '' = unassigned (fill skips it)
	FinishedAt  int64
	CreatedAt   int64 // the run's INGEST time — its analytics_daily bucket day
}

// FinishedRunsAfter keyset-walks finished runs strictly after
// (afterAt, afterID) in (finished_at, id) order — the run-finish signal
// for the milestone fill.
func (d *DB) FinishedRunsAfter(ctx context.Context, q MilestoneQueryer, afterAt int64, afterID string, limit int) ([]AnalyticsDirtyRun, error) {
	where := `t.finished_at IS NOT NULL AND t.hidden = 0`
	args := []any{}
	if afterID != "" || afterAt > 0 {
		where += ` AND (t.finished_at > ? OR (t.finished_at = ? AND t.id > ?))`
		args = append(args, afterAt, afterAt, afterID)
	}
	rows, err := q.QueryContext(ctx, d.Rebind(`
		SELECT t.id, t.project_id, COALESCE(t.milestone_id, ''), t.finished_at, t.created_at
		FROM testruns t WHERE `+where+`
		ORDER BY t.finished_at, t.id LIMIT ?`), append(args, limit)...)
	if err != nil {
		return nil, fmt.Errorf("analytics finished walk: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []AnalyticsDirtyRun
	for rows.Next() {
		var r AnalyticsDirtyRun
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.MilestoneID, &r.FinishedAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// AnalyticsDayRef names one (project, bucket day) slice the rollup must
// recompute — the late-signal plumbing: bucket_day is the RUN's
// created_at day, and counters move without created_at ever changing,
// so staleness has to name the day explicitly.
type AnalyticsDayRef struct {
	Project string
	Day     string // YYYY-MM-DD (UTC day of the run's created_at)
}

// UTCDayOf formats a unix-millisecond timestamp's UTC day key.
func UTCDayOf(ms int64) string {
	return time.UnixMilli(ms).UTC().Format("2006-01-02")
}

// ResultsWalk is one ResultsAfter pass: the distinct affected milestones
// (id -> project; unassigned runs contribute nothing to the FILL), the
// distinct (project, run-created-day) slices the day rollup must
// recompute (unassigned runs included — their NULL bucket rolls too),
// the max result created_at seen (the cursor advance), and the ROW
// count (NOT the milestone count — the LIMIT cuts ROWS, and a chunk can
// share one millisecond; only Rows tells the caller whether the walk
// truncated).
type ResultsWalk struct {
	Milestones map[string]string
	Days       map[AnalyticsDayRef]bool
	MaxAt      int64
	Rows       int
}

// ResultsAfter keyset-walks result writes strictly after a created_at
// watermark — the late-arriving-results signal: a re-upload into an
// already-finished run never moves finished_at, but it always writes
// result rows (created_at = now). The caller advances its cursor to
// MaxAt on a complete chunk (< limit rows) or MaxAt-1 on a full one
// (rows AT MaxAt may be cut mid-millisecond — re-read idempotently).
func (d *DB) ResultsAfter(ctx context.Context, q MilestoneQueryer, afterAt int64, limit int) (ResultsWalk, error) {
	rows, err := q.QueryContext(ctx, d.Rebind(`
		SELECT DISTINCT COALESCE(t.milestone_id, ''), t.project_id, r.created_at, t.created_at
		FROM test_results r
		JOIN testruns t ON t.id = r.testrun_id
		WHERE r.created_at > ? AND t.hidden = 0 AND t.finished_at IS NOT NULL
		ORDER BY r.created_at LIMIT ?`), afterAt, limit)
	if err != nil {
		return ResultsWalk{}, fmt.Errorf("analytics results walk: %w", err)
	}
	defer func() { _ = rows.Close() }()
	w := ResultsWalk{Milestones: map[string]string{}, Days: map[AnalyticsDayRef]bool{}}
	for rows.Next() {
		var mst, project string
		var at, runCreatedAt int64
		if err := rows.Scan(&mst, &project, &at, &runCreatedAt); err != nil {
			return ResultsWalk{}, err
		}
		w.Rows++
		if at > w.MaxAt {
			w.MaxAt = at
		}
		if mst != "" {
			w.Milestones[mst] = project
		}
		w.Days[AnalyticsDayRef{Project: project, Day: UTCDayOf(runCreatedAt)}] = true
	}
	return w, rows.Err()
}

// MilestonesAfter keyset-walks ASSIGNABLE milestone entities
// (kind='milestone') strictly after (afterAt, afterID) in
// (created_at, id) order — the reconcile walk.
func (d *DB) MilestonesAfter(ctx context.Context, q MilestoneQueryer, projectID string, afterAt int64, afterID string, limit int) ([]AnalyticsDirtyRun, error) {
	where := `kind = 'milestone'`
	args := []any{}
	if projectID != "" {
		where += ` AND project_id = ?`
		args = append(args, projectID)
	}
	if afterID != "" || afterAt > 0 {
		where += ` AND (created_at > ? OR (created_at = ? AND id > ?))`
		args = append(args, afterAt, afterAt, afterID)
	}
	rows, err := q.QueryContext(ctx, d.Rebind(`
		SELECT id, project_id, '', created_at FROM milestones
		WHERE `+where+` ORDER BY created_at, id LIMIT ?`), append(args, limit)...)
	if err != nil {
		return nil, fmt.Errorf("analytics milestones walk: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []AnalyticsDirtyRun
	for rows.Next() {
		var r AnalyticsDirtyRun
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.MilestoneID, &r.FinishedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
