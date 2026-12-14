// Analytics service surface (openspec add-analytics-foundations,
// section 2): the rollup + verdict reads and the operator triggers.
// Route mounting is the server lane's (section 4/5 wire the API); every
// method here is the service contract behind those routes.
//
// The ENGINE lives in internal/db (FillMilestoneCases,
// RecomputeMilestoneVerdict, RollupProjectDay) — this file is the
// project-scoped, validated, audited half:
//
//   - the promoted-property setting (analytics.promoted_key): the typed
//     registry owns the vocabulary, the setting picks ONE registered
//     base key as the rollup's extra dimension;
//   - the analytics_daily + milestone_cases reads (dashboards and the
//     "what was in 1.2.3" surface);
//   - RollupAnalyticsDays / ReconcileMilestoneCases — the bounded,
//     idempotent operator triggers (also the test surface for the
//     adversarial battery);
//   - the fill wiring on every membership mutation the section-1
//     surface owns: manual assign/clear, merge, re-derive, and the
//     release freeze (verdicts recompute in the SAME transaction).
package query

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
)

// AnalyticsPromotedKeySetting is the project_settings key holding the
// promoted property (a registered property_keys base key). Empty = no
// promoted dimension in analytics_daily.
const AnalyticsPromotedKeySetting = "analytics.promoted_key"

// analyticsReconcileChunk bounds one reconcile chunk (milestones walked
// per transaction-bounded pass; the loop chunks to completion).
const analyticsReconcileChunk = 200

// analyticsDaysCap bounds the day-window of one explicit rollup call
// ( RollupAnalyticsDays clamps daysBack to this — a bounded, idempotent
// re-run, never an unbounded scan).
const analyticsDaysCap = 3660 // ~10 years of days

// --- the promoted-property setting ----------------------------------------------

// GetAnalyticsPromotedKey reads the promoted property (” = none).
func (s *Service) GetAnalyticsPromotedKey(ctx context.Context, org, project string) (string, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return "", aerr
	}
	return s.readPromotedKey(ctx, project)
}

func (s *Service) readPromotedKey(ctx context.Context, project string) (string, *ingest.APIError) {
	var v string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM project_settings WHERE project_id = ? AND key = ?`),
		project, AnalyticsPromotedKeySetting).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", s.internalQ(err)
	}
	return strings.Trim(strings.TrimSpace(v), `"`), nil
}

// SetAnalyticsPromotedKey picks the promoted property. The key MUST be a
// registered base key of the typed dimension registry (property_keys,
// parent_key = ”) — the registry owns the vocabulary, the setting only
// promotes one of its keys; unregistered keys refuse with guidance (the
// label.* shapes die here too: labels are result-level, never a rollup
// dimension).
//
// The switch RE-ROLLS HISTORY under the new key (bounded): every day
// from the project's first run to today rolls oldest-first, capped at
// analyticsDaysCap (~10 years) — days past the cap stay un-rolled under
// the new key until `job run analytics-reconcile` covers them (oldest
// history first means the cap bites the NEWEST days in that pathological
// case; run the reconcile to finish). Each day is its own idempotent
// slice-replace transaction, so a crash mid-re-roll leaves a partially
// fresh history the next rollup/reconcile pass completes.
func (s *Service) SetAnalyticsPromotedKey(ctx context.Context, org, project, actor, key string) *ingest.APIError {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	key = strings.TrimSpace(key)
	if key != "" {
		var n int
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT COUNT(*) FROM property_keys WHERE project_id = ? AND key = ? AND parent_key = ''`),
			project, key).Scan(&n); err != nil {
			return s.internalQ(err)
		}
		if n == 0 {
			return badMst("promoted-key-not-registered",
				"key %q is not a registered property key of this project", key)
		}
	}
	now := time.Now().UnixMilli()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO project_settings (org_id, project_id, key, value, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (project_id, key) DO UPDATE SET value = excluded.value,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		org, project, AnalyticsPromotedKeySetting, key, now, actor); err != nil {
		return s.internalQ(err)
	}
	// A key switch would otherwise show only the trailing window under
	// the new dimension — kick the bounded history re-roll NOW (the
	// reconcile machinery's day walk, bounded per project; see the doc
	// comment above for the cap).
	if aerr := s.rollupProjectHistory(ctx, project, key); aerr != nil {
		return aerr
	}
	return nil
}

// rollupProjectHistory re-rolls every day from the project's first run
// to today under the given promoted key (oldest-first, capped at
// analyticsDaysCap — the reconcile day walk, bounded to one project).
func (s *Service) rollupProjectHistory(ctx context.Context, project, key string) *ingest.APIError {
	var firstMs sql.NullInt64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT MIN(created_at) FROM testruns WHERE project_id = ?`), project).Scan(&firstMs); err != nil {
		return s.internalQ(err)
	}
	if !firstMs.Valid {
		return nil // no runs: no days to roll
	}
	now := time.Now()
	nowMs := now.UnixMilli()
	day := db.UTCDayOf(firstMs.Int64)
	today := now.UTC().Format("2006-01-02")
	for rolled := 0; day <= today && rolled < analyticsDaysCap; rolled++ {
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return s.internalQ(err)
		}
		if _, err := s.db.RollupProjectDay(ctx, tx, project, day, key, nowMs); err != nil {
			_ = tx.Rollback()
			return s.internalQ(err)
		}
		if err := tx.Commit(); err != nil {
			return s.internalQ(err)
		}
		if t, err := time.Parse("2006-01-02", day); err == nil {
			day = t.AddDate(0, 0, 1).Format("2006-01-02")
		} else {
			return s.internalQ(err)
		}
	}
	return nil
}

// --- analytics_daily read ---------------------------------------------------------

// AnalyticsDailyRow is one bucket of the rollup series.
type AnalyticsDailyRow struct {
	Day           string `json:"day"`
	MilestoneID   string `json:"milestoneId"` // '' = the unassigned bucket
	PromotedKey   string `json:"promotedKey"`
	PromotedValue string `json:"promotedValue"`
	Runs          int64  `json:"runs"`
	RunsFailed    int64  `json:"runsFailed"`
	Passed        int64  `json:"passed"`
	Failed        int64  `json:"failed"`
	Broken        int64  `json:"broken"`
	Skipped       int64  `json:"skipped"`
	Unknown       int64  `json:"unknown"`
	Total         int64  `json:"total"`
	Flaky         int64  `json:"flaky"`
	KnownFails    int64  `json:"knownFails"`
	NewFails      int64  `json:"newFails"`
	DurationMS    int64  `json:"durationMs"`
	GateRuns      int64  `json:"gateRuns"`
	GatePassed    int64  `json:"gatePassed"`
	UpdatedAt     int64  `json:"updatedAt"`
}

// AnalyticsDaily reads the rollup series for [fromDay, toDay]
// (YYYY-MM-DD, both inclusive; empty bounds open the range). The read
// follows the CURRENT promoted key — a key switch starts a fresh slice;
// the old dimension's rows stay self-describing in the table.
func (s *Service) AnalyticsDaily(ctx context.Context, org, project, milestoneID, fromDay, toDay string, limit int) ([]AnalyticsDailyRow, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	key, aerr := s.readPromotedKey(ctx, project)
	if aerr != nil {
		return nil, aerr
	}
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLimit
	}
	where := "project_id = ? AND promoted_key = ?"
	args := []any{project, key}
	if milestoneID != "" {
		where += " AND milestone_id = ?"
		args = append(args, milestoneID)
	}
	if fromDay != "" {
		if _, _, ok := db.DayBounds(fromDay); !ok {
			return nil, badMst("bad-day", "fromDay %q is not YYYY-MM-DD", fromDay)
		}
		where += " AND bucket_day >= ?"
		args = append(args, fromDay)
	}
	if toDay != "" {
		if _, _, ok := db.DayBounds(toDay); !ok {
			return nil, badMst("bad-day", "toDay %q is not YYYY-MM-DD", toDay)
		}
		where += " AND bucket_day <= ?"
		args = append(args, toDay)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT bucket_day, milestone_id, promoted_key, promoted_value, cnt_runs, cnt_runs_failed,
		       cnt_passed, cnt_failed, cnt_broken, cnt_skipped, cnt_unknown, cnt_total, cnt_flaky,
		       cnt_known_fails, cnt_new_fails, duration_ms, cnt_gate_runs, cnt_gate_passed, updated_at
		FROM analytics_daily WHERE `+where+`
		ORDER BY bucket_day, milestone_id, promoted_value LIMIT ?`), append(args, limit)...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []AnalyticsDailyRow{}
	for rows.Next() {
		var r AnalyticsDailyRow
		if err := rows.Scan(&r.Day, &r.MilestoneID, &r.PromotedKey, &r.PromotedValue, &r.Runs,
			&r.RunsFailed, &r.Passed, &r.Failed, &r.Broken, &r.Skipped, &r.Unknown, &r.Total,
			&r.Flaky, &r.KnownFails, &r.NewFails, &r.DurationMS, &r.GateRuns, &r.GatePassed,
			&r.UpdatedAt); err != nil {
			return nil, s.internalQ(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// --- milestone_cases read -----------------------------------------------------------

// MilestoneCaseItem is one row of the "what was in X" answer.
type MilestoneCaseItem struct {
	CaseID    string `json:"caseId"`
	FullName  string `json:"fullName,omitempty"` // best-effort: the case row may be gone
	Status    string `json:"status"`
	Known     bool   `json:"known"`
	TestRunID string `json:"testrunId"` // the stamping run (may be purged — no FK by design)
	UpdatedAt int64  `json:"updatedAt"`
}

// ListMilestoneCases answers the per-milestone case census (the
// post-retention surface: rows survive run purge). status filters
// (passed|failed|broken|skipped|unknown); ” = all. The census is
// project-scoped like the entity reads: a milestone id outside THIS
// project answers the same 404 as an unknown one — never another
// project's (or another org's) case names, statuses, or run ids.
func (s *Service) ListMilestoneCases(ctx context.Context, org, project, milestoneID, status string, limit, offset int) ([]MilestoneCaseItem, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	// Ownership guard (GetMilestone's shape): the project check above
	// proves nothing about the MILESTONE — filtering by milestone_id
	// alone would serve a foreign entity's census through any project
	// the caller owns (the leak the review caught). project_id here
	// transitively enforces the org too (the project row is org-scoped).
	var own int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM milestones WHERE id = ? AND project_id = ?`), milestoneID, project).Scan(&own)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("milestone", milestoneID)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	if status != "" && !validResultStatusMst(status) {
		return nil, badMst("bad-case-status", "status %q is not passed|failed|broken|skipped|unknown", status)
	}
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLimit
	}
	if offset < 0 || offset > MaxOffset {
		offset = 0
	}
	where := "mc.milestone_id = ?"
	args := []any{milestoneID}
	if status != "" {
		where += " AND mc.status = ?"
		args = append(args, status)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT mc.case_id, COALESCE(c.full_name, ''), mc.status, mc.known, mc.testrun_id, mc.updated_at
		FROM milestone_cases mc
		LEFT JOIN test_cases c ON c.id = mc.case_id
		WHERE `+where+`
		ORDER BY mc.updated_at DESC, mc.case_id
		LIMIT ? OFFSET ?`), append(args, limit, offset)...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []MilestoneCaseItem{}
	for rows.Next() {
		var it MilestoneCaseItem
		var known int
		if err := rows.Scan(&it.CaseID, &it.FullName, &it.Status, &known, &it.TestRunID, &it.UpdatedAt); err != nil {
			return nil, s.internalQ(err)
		}
		it.Known = known == 1
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

func validResultStatusMst(s string) bool {
	switch s {
	case "passed", "failed", "broken", "skipped", "unknown":
		return true
	}
	return false
}

// --- the operator triggers -----------------------------------------------------------

// AnalyticsRollupSummary reports one explicit rollup pass.
type AnalyticsRollupSummary struct {
	Project     string   `json:"project"`
	Days        []string `json:"days"`
	RowsWritten int64    `json:"rowsWritten"`
	PromotedKey string   `json:"promotedKey"`
}

// RollupAnalyticsDays recomputes the project's analytics_daily for the
// trailing daysBack days (clamped to analyticsDaysCap), today included.
// Idempotent by construction (each day's slice is replaced), so a re-run
// after late-arriving results simply recomputes the same days — the
// battery's "re-rollup correctness" lever.
func (s *Service) RollupAnalyticsDays(ctx context.Context, org, project string, daysBack int) (*AnalyticsRollupSummary, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	if daysBack < 0 {
		daysBack = 0
	}
	if daysBack > analyticsDaysCap {
		daysBack = analyticsDaysCap
	}
	key, aerr := s.readPromotedKey(ctx, project)
	if aerr != nil {
		return nil, aerr
	}
	now := time.Now()
	sum := &AnalyticsRollupSummary{Project: project, PromotedKey: key, Days: []string{}}
	for i := daysBack; i >= 0; i-- {
		day := now.UTC().AddDate(0, 0, -i).Format("2006-01-02")
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return nil, s.internalQ(err)
		}
		n, err := s.db.RollupProjectDay(ctx, tx, project, day, key, now.UnixMilli())
		if err != nil {
			_ = tx.Rollback()
			return nil, s.internalQ(err)
		}
		if err := tx.Commit(); err != nil {
			return nil, s.internalQ(err)
		}
		sum.Days = append(sum.Days, day)
		sum.RowsWritten += n
	}
	return sum, nil
}

// MilestoneReconcileSummary reports one milestone reconcile pass.
type MilestoneReconcileSummary struct {
	MilestonesWalked int64 `json:"milestonesWalked"`
	CasesUpserted    int64 `json:"casesUpserted"`
	CasesDeleted     int64 `json:"casesDeleted"`
	VerdictsChanged  int64 `json:"verdictsChanged"`
	Truncated        bool  `json:"truncated"` // more milestones remain — run again
}

// milestoneReconcileBudget bounds one reconcile call's milestone walks
// (every pass progresses; a huge project loops the call).
const milestoneReconcileBudget = 5000

// ReconcileMilestoneCases walks EVERY assignable milestone of the
// project (kind='milestone', keyset-chunked, each chunk its own
// transaction) and recomputes milestone_cases + the verdict — the
// reconcile pass for data that predates the incremental wiring. Verdicts
// of released/archived milestones stay frozen (the engine's guard).
func (s *Service) ReconcileMilestoneCases(ctx context.Context, org, project, actor string) (*MilestoneReconcileSummary, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	sum := &MilestoneReconcileSummary{}
	var afterAt int64
	var afterID string
	for {
		chunk, err := s.db.MilestonesAfter(ctx, s.db.Read, project, afterAt, afterID, analyticsReconcileChunk)
		if err != nil {
			return nil, s.internalQ(err)
		}
		if len(chunk) == 0 {
			break
		}
		now := time.Now().UnixMilli()
		for _, m := range chunk {
			tx, terr := s.db.Write.BeginTx(ctx, nil)
			if terr != nil {
				return nil, s.internalQ(terr)
			}
			filled, ferr := s.db.FillMilestoneCases(ctx, tx, m.ID, now, false)
			if ferr != nil {
				_ = tx.Rollback()
				return nil, s.internalQ(ferr)
			}
			_, _, verr := s.db.RecomputeMilestoneVerdict(ctx, tx, m.ID, now, false)
			if verr != nil {
				_ = tx.Rollback()
				return nil, s.internalQ(verr)
			}
			if cerr := tx.Commit(); cerr != nil {
				return nil, s.internalQ(cerr)
			}
			sum.MilestonesWalked++
			sum.CasesUpserted += filled.Upserted
			sum.CasesDeleted += filled.Deleted
			if sum.MilestonesWalked >= milestoneReconcileBudget {
				sum.Truncated = true
				break
			}
		}
		if sum.Truncated {
			break
		}
		last := chunk[len(chunk)-1]
		afterAt, afterID = last.FinishedAt, last.ID
		if len(chunk) < analyticsReconcileChunk {
			break
		}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	if err := s.emitMstEvent(ctx, tx, "milestone.rollup_reconciled", project, "", actor, map[string]any{
		"milestones": sum.MilestonesWalked, "upserted": sum.CasesUpserted,
		"deleted": sum.CasesDeleted, "truncated": sum.Truncated}); err != nil {
		_ = tx.Rollback()
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return sum, nil
}

// --- the fill wiring on membership mutations -------------------------------------------

// fillMilestoneTx fills one milestone's cases + verdict inside the given
// transaction (nil milestone id is a no-op; frozen verdicts skip by the
// engine's guard). Used by assign/clear, merge, and re-derive — every
// membership mutation the section-1 surface owns.
func (s *Service) fillMilestoneTx(ctx context.Context, tx *sql.Tx, milestoneID string, now int64) error {
	if milestoneID == "" {
		return nil
	}
	if _, err := s.db.FillMilestoneCases(ctx, tx, milestoneID, now, false); err != nil {
		return err
	}
	_, _, err := s.db.RecomputeMilestoneVerdict(ctx, tx, milestoneID, now, false)
	return err
}

// fillMilestonesLoop is the unbounded-set variant (re-derive): one
// transaction per milestone, no giant tx. Order is sorted for
// deterministic writes.
func (s *Service) fillMilestonesLoop(ctx context.Context, affected map[string]bool) (int, error) {
	if len(affected) == 0 {
		return 0, nil
	}
	ids := make([]string, 0, len(affected))
	for id := range affected {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	now := time.Now().UnixMilli()
	filled := 0
	for _, id := range ids {
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return filled, err
		}
		if err := s.fillMilestoneTx(ctx, tx, id, now); err != nil {
			_ = tx.Rollback()
			return filled, err
		}
		if err := tx.Commit(); err != nil {
			return filled, err
		}
		filled++
	}
	return filled, nil
}
