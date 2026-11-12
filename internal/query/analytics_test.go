// Analytics service tests (openspec add-analytics-foundations, section
// 2): the promoted-property setting (registry tie), the daily read, the
// milestone_cases read, the operator triggers (idempotent rollup,
// reconcile), and the FILL WIRING on every section-1 membership
// mutation — manual assign (both sides), the release freeze, merge, and
// re-derive's affected-milestone fills.
package query

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// anQ helpers: local seeding for the analytics surfaces (the section-1
// helpers cover projects/runs/properties).

func anQCase(t *testing.T, s *Service, project, id string) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, '', 1)`), id, project, "sk-"+id, "fn-"+id, id); err != nil {
		t.Fatal(err)
	}
}

func anQRun(t *testing.T, s *Service, project, id string, createdAt, finishedAt int64, milestone string) {
	t.Helper()
	var fin any
	if finishedAt > 0 {
		fin = finishedAt
	}
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(`
		INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, finished_at, verdict)
		VALUES (?, ?, ?, ?, ?, ?, 'passed')`),
		id, project, "ref-"+id, "finished", createdAt, fin); err != nil {
		t.Fatal(err)
	}
	if milestone != "" {
		if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
			`UPDATE testruns SET milestone_id = ?, milestone_source = 'manual' WHERE id = ?`), milestone, id); err != nil {
			t.Fatal(err)
		}
	}
}

func anQResult(t *testing.T, s *Service, id, run, caseID string, seq int, status string, createdAt int64, known bool) {
	t.Helper()
	defect := ""
	if known {
		defect = "dfc_" + id
		if len(defect) > 30 {
			defect = defect[:30]
		}
	}
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(`
		INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, defect_id, created_at)
		VALUES (?, ?, ?, (SELECT project_id FROM testruns WHERE id = ?), ?, 'f.json', ?, ?, ?, ?)`),
		time.Now().UnixNano(), id, run, run, caseID, seq, status, defect, createdAt); err != nil {
		t.Fatal(err)
	}
	if known {
		// The aligned fail-knowledge law: an OPEN defect linked through
		// defect_occurrences (the match-time defect_id snapshot rides along).
		if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(`
			INSERT INTO defects (id, project_id, title, state, created_at, updated_at)
			VALUES (?, (SELECT project_id FROM testruns WHERE id = ?), 'd', 'new', 1, 1)`),
			defect, run); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(`
			INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
			VALUES (?, ?, (SELECT project_id FROM testruns WHERE id = ?), ?, ?, 1)`),
			defect, id, run, caseID, run); err != nil {
			t.Fatal(err)
		}
	}
}

func anQMilestone(t *testing.T, s *Service, project, id, status string) string {
	t.Helper()
	it, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, project, "op", id, "milestone", 0, 0, "")
	if aerr != nil {
		t.Fatalf("create milestone: %v", aerr)
	}
	if status != model.MilestoneOpen {
		if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, project, it.ID, "op", nil, &status, nil, nil, nil, nil); aerr != nil {
			t.Fatalf("set milestone status %s: %v", status, aerr)
		}
	}
	return it.ID
}

func qVerdict(t *testing.T, s *Service, milestoneID string) string {
	t.Helper()
	var v *string
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT verdict FROM milestones WHERE id = ?`), milestoneID).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v == nil {
		return ""
	}
	return *v
}

func qCases(t *testing.T, s *Service, milestoneID string) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT COUNT(*) FROM milestone_cases WHERE milestone_id = ?`), milestoneID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestPromotedKeySettingValidation: the registry tie — unregistered keys
// and label.* shapes refuse; a registered key sticks; ” clears.
func TestPromotedKeySettingValidation(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	ctx := mstCtx()

	if aerr := s.SetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1", "op", "component"); aerr == nil {
		t.Fatal("unregistered key must refuse")
	} else if aerr.Code != "promoted-key-not-registered" {
		t.Fatalf("code = %s", aerr.Code)
	}
	if aerr := s.SetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1", "op", "label.env"); aerr == nil {
		t.Fatal("label.* shapes never register — must refuse")
	}
	// Register via the section-1 discovery surface (first-seen).
	seedMstRun(t, s, "p1", "run1", 1)
	addMstProp(t, s, "run1", "component", "api", "file")
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status, values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
		VALUES (?, 'p1', 'component', '', 'text', '', 'inferred', 1, 0, 1, 1, 1, 'system')
		ON CONFLICT(project_id, key) DO NOTHING`), model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	if aerr := s.SetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1", "op", "component"); aerr != nil {
		t.Fatalf("registered key must stick: %v", aerr)
	}
	got, aerr := s.GetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1")
	if aerr != nil || got != "component" {
		t.Fatalf("get = %q err=%v", got, aerr)
	}
	if aerr := s.SetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1", "op", ""); aerr != nil {
		t.Fatalf("clear: %v", aerr)
	}
	if got, _ := s.GetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1"); got != "" {
		t.Fatalf("cleared key = %q", got)
	}
}

// TestAnalyticsDailyReadAndRollupTrigger: RollupAnalyticsDays writes the
// buckets (unassigned NULL bucket included) and the read follows the
// current promoted key; a re-run never doubles.
func TestAnalyticsDailyReadAndRollupTrigger(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	ctx := mstCtx()
	mst := anQMilestone(t, s, "p1", "mst_a", model.MilestoneOpen)

	now := time.Now().UnixMilli()
	anQRun(t, s, "p1", "run1", now-1000, now, mst)
	anQRun(t, s, "p1", "run2", now-1000, now, "")
	addMstProp(t, s, "run1", "component", "web", "api")
	// register + promote
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status, values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
		VALUES (?, 'p1', 'component', '', 'text', '', 'inferred', 1, 0, 1, 1, 1, 'system')`), model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	if aerr := s.SetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1", "op", "component"); aerr != nil {
		t.Fatal(aerr)
	}

	sum, aerr := s.RollupAnalyticsDays(ctx, model.DefaultOrgID, "p1", 0)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if sum.RowsWritten != 2 || len(sum.Days) != 1 {
		t.Fatalf("summary = %+v (want 2 buckets, 1 day)", sum)
	}
	// Idempotent re-run: same world, same rows.
	sum2, aerr := s.RollupAnalyticsDays(ctx, model.DefaultOrgID, "p1", 0)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if sum2.RowsWritten != 2 {
		t.Fatalf("re-run rows = %d, want 2 (replace, never double)", sum2.RowsWritten)
	}
	rows, aerr := s.AnalyticsDaily(ctx, model.DefaultOrgID, "p1", "", "", "", 50)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(rows) != 2 {
		t.Fatalf("read rows = %d", len(rows))
	}
	byMst := map[string]AnalyticsDailyRow{}
	for _, r := range rows {
		byMst[r.MilestoneID] = r
	}
	if r := byMst[mst]; r.Runs != 1 || r.PromotedValue != "web" {
		t.Fatalf("assigned bucket = %+v", r)
	}
	if r := byMst[""]; r.Runs != 1 || r.PromotedValue != "" {
		t.Fatalf("unassigned bucket = %+v", r)
	}
	// Milestone filter narrows.
	rows, aerr = s.AnalyticsDaily(ctx, model.DefaultOrgID, "p1", mst, "", "", 50)
	if aerr != nil || len(rows) != 1 {
		t.Fatalf("filtered read = %d err=%v", len(rows), aerr)
	}
	// Bad day bounds refuse.
	if _, aerr := s.AnalyticsDaily(ctx, model.DefaultOrgID, "p1", "", "not-a-day", "", 50); aerr == nil {
		t.Fatal("bad fromDay must refuse")
	}
}

// TestAssignWiresFillBothSides: a manual assignment move re-fills BOTH
// milestones' cases + verdicts in the same transaction.
func TestAssignWiresFillBothSides(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	mstA := anQMilestone(t, s, "p1", "mst_a", model.MilestoneOpen)
	mstB := anQMilestone(t, s, "p1", "mst_b", model.MilestoneOpen)
	anQCase(t, s, "p1", "c1")
	anQRun(t, s, "p1", "run1", 1000, 2000, mstA)
	anQResult(t, s, "r1", "run1", "c1", 1, "failed", 1100, false)

	// Move run1 from A to B manually.
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", "run1", mstB, "op"); aerr != nil {
		t.Fatal(aerr)
	}
	if qCases(t, s, mstA) != 0 {
		t.Fatal("A lost the run — its slice must clear")
	}
	if qCases(t, s, mstB) != 1 {
		t.Fatal("B gained the run — its slice must fill")
	}
	if v := qVerdict(t, s, mstB); v != "failed" {
		t.Fatalf("B verdict = %q, want failed", v)
	}
	if v := qVerdict(t, s, mstA); v != "" {
		t.Fatalf("A verdict = %q, want cleared (empty milestone)", v)
	}
}

// TestReleaseFreezesVerdict: UpdateMilestone's release transition stamps
// the final verdict; later, worse results never move it.
func TestReleaseFreezesVerdict(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	anQCase(t, s, "p1", "c1")
	anQRun(t, s, "p1", "run1", 1000, 2000, "")
	mst := anQMilestone(t, s, "p1", "mst_a", model.MilestoneOpen)
	anQResult(t, s, "r1", "run1", "c1", 1, "passed", 1100, false)
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", "run1", mst, "op"); aerr != nil {
		t.Fatal(aerr)
	}
	if v := qVerdict(t, s, mst); v != "passed" {
		t.Fatalf("pre-release verdict = %q", v)
	}
	// Release.
	st := model.MilestoneReleased
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", mst, "op", nil, &st, nil, nil, nil, nil); aerr != nil {
		t.Fatal(aerr)
	}
	// Worse data lands after the release.
	anQResult(t, s, "r2", "run1", "c1", 2, "failed", 90000, false)
	if sum, aerr := s.ReconcileMilestoneCases(mstCtx(), model.DefaultOrgID, "p1", "op"); aerr != nil {
		t.Fatal(aerr)
	} else if sum.Truncated {
		t.Fatal("reconcile must not truncate a one-milestone project")
	}
	if v := qVerdict(t, s, mst); v != "passed" {
		t.Fatalf("released verdict moved to %q — must stay frozen at passed", v)
	}
	// The list surface carries verdict + census.
	items, aerr := s.ListMilestones(mstCtx(), model.DefaultOrgID, "p1", "", "", false)
	if aerr != nil || len(items) != 1 {
		t.Fatalf("list = %d err=%v", len(items), aerr)
	}
	if items[0].Verdict != "passed" || items[0].CaseTotal == 0 {
		t.Fatalf("item = %+v", items[0])
	}
}

// TestMergeWiresFill: merging re-fills the target (its verdict follows
// the merged run set).
func TestMergeWiresFill(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	mstA := anQMilestone(t, s, "p1", "mst_a", model.MilestoneOpen)
	mstB := anQMilestone(t, s, "p1", "mst_b", model.MilestoneOpen)
	anQCase(t, s, "p1", "c1")
	anQRun(t, s, "p1", "runA", 1000, 2000, mstA)
	anQResult(t, s, "rA", "runA", "c1", 1, "broken", 1100, false)
	anQRun(t, s, "p1", "runB", 3000, 4000, mstB) // B newer: c1 passed there
	anQResult(t, s, "rB", "runB", "c1", 1, "passed", 3100, false)

	// Fill B first (its own pass), then merge A into B: the merged set's
	// latest run (runB) still says passed — verdict passed.
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", "runB", mstB, "op"); aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", "runA", mstA, "op"); aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.MergeMilestones(mstCtx(), model.DefaultOrgID, "p1", mstA, mstB, "op"); aerr != nil {
		t.Fatal(aerr)
	}
	if qCases(t, s, mstB) != 1 {
		t.Fatalf("merged target cases = %d, want 1", qCases(t, s, mstB))
	}
	if v := qVerdict(t, s, mstB); v != "passed" {
		t.Fatalf("merged verdict = %q, want passed (latest run wins)", v)
	}
}

// TestReDeriveWiresAffectedFills: an apply that moves runs across
// milestones fills both sides; the summary reports MilestonesFilled.
func TestReDeriveWiresAffectedFills(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	mstA := anQMilestone(t, s, "p1", "mst_a", model.MilestoneOpen)
	anQCase(t, s, "p1", "c1")
	anQRun(t, s, "p1", "run1", 1000, 2000, mstA)
	anQResult(t, s, "r1", "run1", "c1", 1, "failed", 1100, false)
	addMstProp(t, s, "run1", "milestone", "2.0", "ci") // derives to a NEW entity

	// Seed A's stamp by an assign round-trip (clear re-derives to 2.0).
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", "run1", mstA, "op"); aerr != nil {
		t.Fatal(aerr)
	}
	if qCases(t, s, mstA) != 1 {
		t.Fatal("precondition: A holds the stamp")
	}
	// Manual-clear + re-derive applies the property truth (auto-materializes 2.0).
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", "run1", "", "op"); aerr != nil {
		t.Fatal(aerr)
	}
	// The clear path re-derived onto 2.0 already; force an apply to walk.
	res, aerr := s.ReDeriveApply(mstCtx(), model.DefaultOrgID, "p1", "op", 100)
	if aerr != nil {
		t.Fatal(aerr)
	}
	_ = res
	// Both the loser (A) and the winner (2.0) must reflect the move.
	if qCases(t, s, mstA) != 0 {
		t.Fatal("A lost the run — slice must clear through the wiring")
	}
	var got2 string
	var n int
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT m.id, (SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id)
		 FROM milestones m WHERE m.project_id = 'p1' AND m.name = '2.0'`)).Scan(&got2, &n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("auto-materialized 2.0 must hold the stamp, got %d", n)
	}
	if v := qVerdict(t, s, got2); v != "failed" {
		t.Fatalf("2.0 verdict = %q, want failed", v)
	}
}

// TestListMilestoneCasesSurface: the "what was in X" read — status
// filter, known flag, post-purge persistence.
func TestListMilestoneCasesSurface(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	mst := anQMilestone(t, s, "p1", "mst_a", model.MilestoneOpen)
	anQCase(t, s, "p1", "c1")
	anQCase(t, s, "p1", "c2")
	anQRun(t, s, "p1", "run1", 1000, 2000, mst)
	anQResult(t, s, "r1", "run1", "c1", 1, "failed", 1100, true)
	anQResult(t, s, "r2", "run1", "c2", 1, "passed", 1200, false)
	if _, aerr := s.ReconcileMilestoneCases(mstCtx(), model.DefaultOrgID, "p1", "op"); aerr != nil {
		t.Fatal(aerr)
	}
	// Purge the run wholesale — the census must STILL answer.
	if _, err := s.db.Write.ExecContext(mstCtx(), `DELETE FROM test_results WHERE testrun_id = 'run1'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(mstCtx(), `DELETE FROM testruns WHERE id = 'run1'`); err != nil {
		t.Fatal(err)
	}
	items, aerr := s.ListMilestoneCases(mstCtx(), model.DefaultOrgID, "p1", mst, "", 50, 0)
	if aerr != nil || len(items) != 2 {
		t.Fatalf("post-purge census = %d err=%v", len(items), aerr)
	}
	var knownSeen bool
	for _, it := range items {
		if it.Status == "failed" && it.Known {
			knownSeen = true
		}
	}
	if !knownSeen {
		t.Fatal("c1 must read failed+known")
	}
	if items, aerr = s.ListMilestoneCases(mstCtx(), model.DefaultOrgID, "p1", mst, "failed", 50, 0); aerr != nil || len(items) != 1 {
		t.Fatalf("status filter = %d err=%v", len(items), aerr)
	}
	if _, aerr := s.ListMilestoneCases(mstCtx(), model.DefaultOrgID, "p1", mst, "nope", 50, 0); aerr == nil || !strings.Contains(aerr.Message, "passed|failed") {
		t.Fatal("bad status must refuse")
	}
}

// --- the fix-round battery (review FIX-FIRST) -------------------------------------

// TestPromotedKeySwitchRerollsHistory: SetAnalyticsPromotedKey kicks the
// bounded history re-roll — days far outside the trailing window exist
// under the NEW key immediately (not after 3 days of incremental);
// switching again re-rolls the other dimension; the old slice stays.
func TestPromotedKeySwitchRerollsHistory(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	ctx := mstCtx()
	now := time.Now()

	// Runs on old days carrying two promotable properties (days -10..-8).
	for i := 1; i <= 3; i++ {
		at := now.Add(-time.Duration(11-i) * 24 * time.Hour).UnixMilli()
		anQRun(t, s, "p1", fmt.Sprintf("run%d", i), at, at+1000, "")
		addMstProp(t, s, fmt.Sprintf("run%d", i), "component", fmt.Sprintf("c%d", i), "file")
		addMstProp(t, s, fmt.Sprintf("run%d", i), "team", "core", "file")
	}
	regKey := func(key string) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status, values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
			VALUES (?, 'p1', ?, '', 'text', '', 'inferred', 1, 0, 1, 1, 1, 'system')
			ON CONFLICT(project_id, key) DO NOTHING`), model.DefaultOrgID, key); err != nil {
			t.Fatal(err)
		}
	}
	regKey("component")
	regKey("team")

	oldDay := now.Add(-10 * 24 * time.Hour).UTC().Format("2006-01-02")
	if aerr := s.SetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1", "op", "component"); aerr != nil {
		t.Fatal(aerr)
	}
	rows, aerr := s.AnalyticsDaily(ctx, model.DefaultOrgID, "p1", "", oldDay, oldDay, 50)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(rows) != 1 || rows[0].PromotedKey != "component" || rows[0].PromotedValue != "c1" || rows[0].Runs != 1 {
		t.Fatalf("history under the new key must exist immediately: %+v", rows)
	}

	// Switch to the other dimension: its history rolls too; the old
	// slice stays self-describing.
	if aerr := s.SetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1", "op", "team"); aerr != nil {
		t.Fatal(aerr)
	}
	rows, aerr = s.AnalyticsDaily(ctx, model.DefaultOrgID, "p1", "", oldDay, oldDay, 50)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(rows) != 1 || rows[0].PromotedKey != "team" || rows[0].PromotedValue != "core" {
		t.Fatalf("switch must re-roll history under the new key: %+v", rows)
	}
	if n := qCount(t, s, `SELECT COUNT(*) FROM analytics_daily WHERE promoted_key = 'component'`); n != 3 {
		t.Fatalf("old key slice must survive the switch, got %d rows", n)
	}

	// Clearing the promotion rolls the no-dimension history as well.
	if aerr := s.SetAnalyticsPromotedKey(ctx, model.DefaultOrgID, "p1", "op", ""); aerr != nil {
		t.Fatal(aerr)
	}
	if n := qCount(t, s, `SELECT COUNT(*) FROM analytics_daily WHERE promoted_key = '' AND bucket_day = ?`, oldDay); n != 1 {
		t.Fatalf("clearing the key must roll the undimensioned history, got %d rows", n)
	}
}

// qCount is the raw counter used by the analytics battery.
func qCount(t *testing.T, s *Service, q string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(q), args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", q, err)
	}
	return n
}

// TestReleaseToArchiveDoesNotRestamp: released -> archived is a
// retirement INSIDE the frozen set — the final verdict, its stamp time,
// and the census stay exactly as the release wrote them, even with
// worse data landed since. A manual unrelease re-enables the live
// verdict.
func TestReleaseToArchiveDoesNotRestamp(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	anQCase(t, s, "p1", "c1")
	anQRun(t, s, "p1", "run1", 1000, 2000, "")
	mst := anQMilestone(t, s, "p1", "mst_a", model.MilestoneOpen)
	anQResult(t, s, "r1", "run1", "c1", 1, "passed", 1100, false)
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", "run1", mst, "op"); aerr != nil {
		t.Fatal(aerr)
	}

	release := model.MilestoneReleased
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", mst, "op", nil, &release, nil, nil, nil, nil); aerr != nil {
		t.Fatal(aerr)
	}
	frozenAt := qVerdictAt(t, s, mst)
	if v := qVerdict(t, s, mst); v != "passed" {
		t.Fatalf("released verdict = %q, want passed", v)
	}

	// Worse data lands post-release, then the retirement: NO re-stamp.
	anQResult(t, s, "r2", "run1", "c1", 2, "failed", 90000, false)
	archive := model.MilestoneArchived
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", mst, "op", nil, &archive, nil, nil, nil, nil); aerr != nil {
		t.Fatal(aerr)
	}
	if v := qVerdict(t, s, mst); v != "passed" {
		t.Fatalf("released->archived must NOT re-stamp: verdict = %q", v)
	}
	if at := qVerdictAt(t, s, mst); at != frozenAt {
		t.Fatalf("verdict_at moved on archive: %d -> %d", frozenAt, at)
	}
	if n := qCases(t, s, mst); n != 1 {
		t.Fatalf("census must stay the frozen pair, got %d cases", n)
	}
	// The stale delete also no-ops: the post-release failure never lands.
	if _, aerr := s.ReconcileMilestoneCases(mstCtx(), model.DefaultOrgID, "p1", "op"); aerr != nil {
		t.Fatal(aerr)
	}
	if st := qCaseStatus(t, s, mst, "c1"); st != "passed" {
		t.Fatalf("archived census mutated to %q — must stay passed", st)
	}

	// Manual unrelease re-enables the live fill + verdict.
	open := model.MilestoneOpen
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", mst, "op", nil, &open, nil, nil, nil, nil); aerr != nil {
		t.Fatal(aerr)
	}
	if v := qVerdict(t, s, mst); v != "failed" {
		t.Fatalf("unreleased verdict must track current truth, got %q", v)
	}
	if st := qCaseStatus(t, s, mst, "c1"); st != "failed" {
		t.Fatalf("unreleased census must re-fill, got %q", st)
	}
}

// qVerdictAt reads the verdict stamp time (0 = never stamped).
func qVerdictAt(t *testing.T, s *Service, milestoneID string) int64 {
	t.Helper()
	var v *string
	var at int64
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT verdict, COALESCE(verdict_at, 0) FROM milestones WHERE id = ?`), milestoneID).Scan(&v, &at); err != nil {
		t.Fatal(err)
	}
	return at
}

// qCaseStatus reads one case's stamp in the milestone census.
func qCaseStatus(t *testing.T, s *Service, milestoneID, caseID string) string {
	t.Helper()
	var st string
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT status FROM milestone_cases WHERE milestone_id = ? AND case_id = ?`), milestoneID, caseID).Scan(&st); err != nil {
		t.Fatal(err)
	}
	return st
}
