// Analytics rollup job (openspec add-analytics-foundations, section 2):
// the scheduled incremental that keeps milestone_cases, the milestone
// verdicts, and analytics_daily fresh WITHOUT touching ingest (the
// section-1 law: the engine is called, never embedded).
//
// Two signals drive the milestone fill:
//
//   - run finishes: finished runs keyset-walked by (finished_at, id)
//     past a persisted watermark (analytics_state) — crash-safe because
//     fills are idempotent and the cursor only advances after a chunk's
//     fills committed;
//   - result writes: results walked by created_at — the late-arriving
//     signal. A re-upload into an ALREADY-finished run never moves
//     finished_at, but it always writes result rows, so the affected
//     milestone re-fills from the same walk.
//
// The day rollup recomputes a trailing window every pass (default 3
// days — late results, day-boundary straddlers, and verdict flips all
// land by recompute; each day's slice is replaced atomically, so the
// pass is idempotent). Older days are the reconcile job's territory.
//
// The reconcile job (analytics-reconcile) is the bounded full pass for
// data that predates the incremental: EVERY milestone re-fills, EVERY
// day from each project's first run re-rolls. CLI-first-class (interval
// 0): operators run it on demand; the boot pass covers fresh installs.
package ops

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/query"
)

// Job names (the spec-09 registry set).
const (
	JobAnalytics          = "analytics-rollup"
	JobAnalyticsReconcile = "analytics-reconcile"
)

// DefaultAnalyticsInterval is the rollup cadence (beside quota: hourly).
const DefaultAnalyticsInterval = time.Hour

// DefaultAnalyticsLookbackDays is the trailing window every rollup pass
// recomputes (today + 2 back): late-arriving results and midnight
// straddlers are the norm, not the exception.
const DefaultAnalyticsLookbackDays = 3

// analyticsWalkCap bounds one walk query's row fan. A huge backlog is
// walked down over successive passes — every pass advances its cursor;
// none is an unbounded scan.
const analyticsWalkCap = 10000

// resultsBatchCap bounds one pass's result-walk iterations (each a
// bounded range scan; 50 × 10k distinct tuples is already a heavy hour).
const resultsBatchCap = 50

// AnalyticsIntervalFromEnv resolves TESTORAMA_ANALYTICS_INTERVAL (Go
// duration, default 1h; "0" disables the in-process schedule — `job run
// analytics-rollup` stays first-class).
func AnalyticsIntervalFromEnv(getenv func(string) string) (time.Duration, error) {
	v := os.Getenv("TESTORAMA_ANALYTICS_INTERVAL")
	if getenv != nil {
		v = getenv("TESTORAMA_ANALYTICS_INTERVAL")
	}
	if v == "" {
		return DefaultAnalyticsInterval, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("ops: TESTORAMA_ANALYTICS_INTERVAL must be a non-negative duration, got %q", v)
	}
	return d, nil
}

// AnalyticsOptions tunes one rollup pass.
type AnalyticsOptions struct {
	// LookbackDays is the trailing day window (default 3, min 1).
	LookbackDays int
	// Now is the clock (tests inject).
	Now func() time.Time
	// Log receives per-project rollup degradation warnings (default
	// slog.Default) — one bad project never stops the others.
	Log *slog.Logger
}

func (o AnalyticsOptions) lookback() int {
	if o.LookbackDays <= 0 {
		return DefaultAnalyticsLookbackDays
	}
	return o.LookbackDays
}

func (o AnalyticsOptions) now() time.Time {
	if o.Now == nil {
		return time.Now()
	}
	return o.Now()
}

func (o AnalyticsOptions) log() *slog.Logger {
	if o.Log == nil {
		return slog.Default()
	}
	return o.Log
}

// AnalyticsSummary is one pass's report (audit row + job.finished
// payload + CLI printout).
type AnalyticsSummary struct {
	RunsWalked       int64 `json:"runs_walked"`
	ResultBatches    int64 `json:"result_batches"`
	MilestonesFilled int64 `json:"milestones_filled"`
	VerdictsChanged  int64 `json:"verdicts_changed"`
	ProjectsRolled   int64 `json:"projects_rolled"`
	DaysRolled       int64 `json:"days_rolled"`
	RowsWritten      int64 `json:"rows_written"`
	UsageAsOf        int64 `json:"usage_as_of"` // the usage rollup's fresh as-of stamp (0 = write failed)
	Backlog          bool  `json:"backlog"`     // a walk hit its cap — next pass continues
}

// RunAnalyticsRollup runs one incremental pass: both watermark walks,
// the affected-milestone fills, and the trailing-day rollup for every
// project under its CURRENT promoted key.
func RunAnalyticsRollup(ctx context.Context, d *db.DB, opts AnalyticsOptions) (*AnalyticsSummary, error) {
	sum := &AnalyticsSummary{}
	nowMs := opts.now().UnixMilli()

	// --- signal 1: finished runs since the watermark -------------------
	finAt, finID, err := d.AnalyticsWatermark(ctx, d.Read, db.AnalyticsWatermarkFinished)
	if err != nil {
		return nil, err
	}
	affected := map[string]bool{}
	// Day slices the walks mark stale — the LATE-SIGNAL law: a run's
	// bucket_day is its created_at day, but finishes and late results
	// only move finished_at / counters, so any run outside the trailing
	// window must have its day NAMED here or its slice stays stale
	// (hide/unhide/purge remain the reconcile job's territory — no
	// created_at signal exists for them).
	dayRefs := map[db.AnalyticsDayRef]bool{}
	walked := 0
	for {
		chunk, err := d.FinishedRunsAfter(ctx, d.Read, finAt, finID, analyticsWalkCap)
		if err != nil {
			return nil, err
		}
		if len(chunk) == 0 {
			break
		}
		for _, r := range chunk {
			if r.MilestoneID != "" {
				affected[r.MilestoneID] = true
			}
			if r.CreatedAt > 0 {
				dayRefs[db.AnalyticsDayRef{Project: r.ProjectID, Day: db.UTCDayOf(r.CreatedAt)}] = true
			}
		}
		last := chunk[len(chunk)-1]
		finAt, finID = last.FinishedAt, last.ID
		sum.RunsWalked += int64(len(chunk))
		walked += len(chunk)
		if len(chunk) < analyticsWalkCap {
			break
		}
		sum.Backlog = true
		if walked >= analyticsWalkCap {
			break
		}
	}

	// --- signal 2: result writes since the watermark --------------------
	resAt, _, err := d.AnalyticsWatermark(ctx, d.Read, db.AnalyticsWatermarkResults)
	if err != nil {
		return nil, err
	}
	for batches := 0; batches < resultsBatchCap; batches++ {
		w, err := d.ResultsAfter(ctx, d.Read, resAt, analyticsWalkCap)
		if err != nil {
			return nil, err
		}
		if w.Rows == 0 {
			break // walk complete: nothing past the cursor
		}
		sum.ResultBatches++
		for id := range w.Milestones {
			affected[id] = true
		}
		for ref := range w.Days {
			dayRefs[ref] = true
		}
		// ROWS, not distinct milestones, decide truncation: the LIMIT
		// cuts rows, and a chunk of rows can share one millisecond —
		// rows AT MaxAt may be unreturned, so the cursor moves to
		// MaxAt-1 and the next batch re-reads that one millisecond
		// idempotently.
		if w.Rows >= analyticsWalkCap {
			resAt = w.MaxAt - 1
			sum.Backlog = true
			continue
		}
		resAt = w.MaxAt // complete: everything ≤ MaxAt was seen
	}

	// --- fill + verdicts (one tx per milestone, then the cursors) -------
	verdicts, err := fillMilestones(ctx, d, affected, nowMs)
	if err != nil {
		return nil, err
	}
	sum.MilestonesFilled = int64(len(affected))
	sum.VerdictsChanged = verdicts

	// The cursors advance only now — a crash mid-fill re-walks the same
	// chunk (fills are idempotent) instead of skipping it.
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if err := d.SetAnalyticsWatermark(ctx, tx, db.AnalyticsWatermarkFinished, finAt, finID, nowMs); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	if err := d.SetAnalyticsWatermark(ctx, tx, db.AnalyticsWatermarkResults, resAt, "", nowMs); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// --- the trailing-day rollup + the walk-marked stale days -------------
	if err := rollupTrailing(ctx, d, opts, sum, dayRefs); err != nil {
		return nil, err
	}

	// --- the usage rollup rides the SAME cadence (add-usage-precompute) ---
	// usage_snapshots is the storage view's precompute; this job's hourly
	// pass rewrites today's bucket so the view's as-of stamp stays fresh
	// even when the quota job is interval-disabled (CLI-only deployments
	// keep `job run analytics-rollup` first-class). Best effort like the
	// quota job's write: a failure logs + reports usage_as_of=0, never
	// fails the analytics pass. Cost is the maintenance budget (<2s at
	// the owner shape), paid here — never on the view's open path.
	if ru, uerr := RecomputeUsageRollup(ctx, d, opts.now()); uerr != nil {
		opts.log().Warn("analytics rollup: usage snapshot write failed", "err", uerr.Error())
	} else if ru != nil {
		sum.UsageAsOf = ru.AsOf
	}
	return sum, nil
}

// fillMilestones fills every affected milestone (one transaction each)
// and counts verdict changes.
func fillMilestones(ctx context.Context, d *db.DB, affected map[string]bool, nowMs int64) (int64, error) {
	var verdicts int64
	for id := range affected {
		tx, err := d.Write.BeginTx(ctx, nil)
		if err != nil {
			return verdicts, err
		}
		if _, err := d.FillMilestoneCases(ctx, tx, id, nowMs, false); err != nil {
			_ = tx.Rollback()
			return verdicts, err
		}
		if _, changed, err := d.RecomputeMilestoneVerdict(ctx, tx, id, nowMs, false); err != nil {
			_ = tx.Rollback()
			return verdicts, err
		} else if changed {
			verdicts++
		}
		if err := tx.Commit(); err != nil {
			return verdicts, err
		}
	}
	return verdicts, nil
}

// promotedKeyOf reads the project's promoted property (” = none). Best
// effort by design: a read failure degrades to no dimension, never
// fails the rollup.
func promotedKeyOf(ctx context.Context, d *db.DB, project string) string {
	var v string
	err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT value FROM project_settings WHERE project_id = ? AND key = ?`),
		project, query.AnalyticsPromotedKeySetting).Scan(&v)
	if err != nil {
		return ""
	}
	return strings.Trim(strings.TrimSpace(v), `"`)
}

// rollupTrailing recomputes the trailing day window for every project,
// plus the extra stale day slices the walks named (late finishes /
// late results landing on days OUTSIDE the window). One project's
// failure never stops the rest: the error is logged and the pass moves
// on (the next pass retries the slice — recomputes are idempotent).
func rollupTrailing(ctx context.Context, d *db.DB, opts AnalyticsOptions, sum *AnalyticsSummary, extra map[db.AnalyticsDayRef]bool) error {
	projects, err := listProjects(ctx, d)
	if err != nil {
		return err
	}
	now := opts.now()
	trailing := make([]string, 0, opts.lookback())
	for i := opts.lookback() - 1; i >= 0; i-- {
		trailing = append(trailing, now.UTC().AddDate(0, 0, -i).Format("2006-01-02"))
	}
	nowMs := now.UnixMilli()
	for _, p := range projects {
		key := promotedKeyOf(ctx, d, p)
		days := trailing
		// The walk-marked stale days for THIS project (outside the
		// trailing window), sorted for deterministic writes.
		var extraDays []string
		for ref := range extra {
			if ref.Project == p {
				extraDays = append(extraDays, ref.Day)
			}
		}
		sort.Strings(extraDays)
		inWindow := map[string]bool{}
		for _, day := range trailing {
			inWindow[day] = true
		}
		for _, day := range extraDays {
			if !inWindow[day] {
				days = append(days, day)
			}
		}
		sum.ProjectsRolled++
		for _, day := range days {
			tx, err := d.Write.BeginTx(ctx, nil)
			if err != nil {
				opts.log().Error("analytics rollup: project skipped (begin failed)",
					"project", p, "err", err.Error())
				break
			}
			n, err := d.RollupProjectDay(ctx, tx, p, day, key, nowMs)
			if err != nil {
				_ = tx.Rollback()
				opts.log().Error("analytics rollup: day slice failed, skipping project",
					"project", p, "day", day, "err", err.Error())
				break
			}
			if err := tx.Commit(); err != nil {
				opts.log().Error("analytics rollup: project skipped (commit failed)",
					"project", p, "day", day, "err", err.Error())
				break
			}
			sum.DaysRolled++
			sum.RowsWritten += n
		}
	}
	return nil
}

// AnalyticsReconcileSummary reports the full reconcile pass.
type AnalyticsReconcileSummary struct {
	MilestonesWalked int64 `json:"milestones_walked"`
	CasesUpserted    int64 `json:"cases_upserted"`
	CasesDeleted     int64 `json:"cases_deleted"`
	VerdictsChanged  int64 `json:"verdicts_changed"`
	Truncated        bool  `json:"truncated"`
	ProjectsRolled   int64 `json:"projects_rolled"`
	DaysRolled       int64 `json:"days_rolled"`
	RowsWritten      int64 `json:"rows_written"`
}

// reconcileDayCap bounds the reconcile's day fan per project (oldest
// first — the earliest history rolls first, a retried pass continues).
const reconcileDayCap = 3660 // ~10 years

// RunAnalyticsReconcile is the bounded full pass: EVERY assignable
// milestone re-fills (keyset chunks; frozen verdicts skip inside the
// engine), then every project's days roll from its FIRST run to today
// (capped). Idempotent: re-runs recompute the same world.
func RunAnalyticsReconcile(ctx context.Context, d *db.DB, opts AnalyticsOptions) (*AnalyticsReconcileSummary, error) {
	sum := &AnalyticsReconcileSummary{}
	now := opts.now()
	nowMs := now.UnixMilli()

	// Milestones, all projects, keyset-chunked.
	var afterAt int64
	var afterID string
	for {
		chunk, err := d.MilestonesAfter(ctx, d.Read, "", afterAt, afterID, 200)
		if err != nil {
			return nil, err
		}
		if len(chunk) == 0 {
			break
		}
		for _, m := range chunk {
			tx, terr := d.Write.BeginTx(ctx, nil)
			if terr != nil {
				return nil, terr
			}
			filled, ferr := d.FillMilestoneCases(ctx, tx, m.ID, nowMs, false)
			if ferr != nil {
				_ = tx.Rollback()
				return nil, ferr
			}
			_, changed, verr := d.RecomputeMilestoneVerdict(ctx, tx, m.ID, nowMs, false)
			if verr != nil {
				_ = tx.Rollback()
				return nil, verr
			}
			if cerr := tx.Commit(); cerr != nil {
				return nil, cerr
			}
			sum.MilestonesWalked++
			sum.CasesUpserted += filled.Upserted
			sum.CasesDeleted += filled.Deleted
			if changed {
				sum.VerdictsChanged++
			}
		}
		last := chunk[len(chunk)-1]
		afterAt, afterID = last.FinishedAt, last.ID
		if len(chunk) < 200 {
			break
		}
	}

	// Days, per project, from the first run's day to today.
	projects, err := listProjects(ctx, d)
	if err != nil {
		return nil, err
	}
	today := now.UTC().Format("2006-01-02")
	for _, p := range projects {
		var firstMs sql.NullInt64
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT MIN(created_at) FROM testruns WHERE project_id = ?`), p).Scan(&firstMs); err != nil {
			return nil, err
		}
		sum.ProjectsRolled++
		if !firstMs.Valid {
			continue // no runs: no days
		}
		key := promotedKeyOf(ctx, d, p)
		day := time.UnixMilli(firstMs.Int64).UTC().Format("2006-01-02")
		for rolled := 0; day <= today && rolled < reconcileDayCap; rolled++ {
			tx, terr := d.Write.BeginTx(ctx, nil)
			if terr != nil {
				return nil, terr
			}
			n, rerr := d.RollupProjectDay(ctx, tx, p, day, key, nowMs)
			if rerr != nil {
				_ = tx.Rollback()
				return nil, fmt.Errorf("analytics reconcile %s/%s: %w", p, day, rerr)
			}
			if cerr := tx.Commit(); cerr != nil {
				return nil, cerr
			}
			sum.DaysRolled++
			sum.RowsWritten += n
			day = nextUTCDay(day)
		}
	}
	return sum, nil
}

// nextUTCDay answers the day after day (YYYY-MM-DD).
func nextUTCDay(day string) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return day
	}
	return t.AddDate(0, 0, 1).Format("2006-01-02")
}
