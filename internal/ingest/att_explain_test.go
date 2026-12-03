package ingest

// att_explain_test.go — add-ingest-batching (opus review): the ingest
// probes' QUERY PLANS are pinned by test, not by luck. The review's root
// cause was a plan choice — `WHERE testrun_id=? AND filename=? ORDER BY
// seq DESC LIMIT 1` planned onto ix_results_testrun(testrun_id, seq) and
// walked the run's rows newest-first (1-6ms per probe at the 4000 shape,
// ~240× the ix_results_filename cost, EXPLAIN-verified with sqlite_stat1
// absent). Fix 2's law: every statement asserted here is rendered by the
// SAME shared builder the production callers use
// (internal/db/ingestplans.go) — a pin deleted from a builder, or a
// shape reshaped, changes the statement PRODUCTION runs and fails these
// EXPLAINs. Hand-copied SQL is gone: these tests can fail again.

import (
	"context"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// explainPlan flattens EXPLAIN QUERY PLAN for one statement.
func explainPlan(t *testing.T, s *Service, query string, args ...any) string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), "EXPLAIN QUERY PLAN "+query, args...)
	if err != nil {
		t.Fatalf("EXPLAIN %q: %v", query, err)
	}
	defer rows.Close()
	var bits []string
	for rows.Next() {
		var id, parent, notused int64
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatalf("EXPLAIN scan: %v", err)
		}
		bits = append(bits, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return strings.Join(bits, " | ")
}

// TestResultIDsForFilesPlanPinnedToFilenameIndex: the resolution map's
// chunk probe (the REAL statement resultIDsForFiles runs, straight from
// the shared builder) MUST plan onto ix_results_filename — the planner
// freedom that walked ix_results_testrun in the retired per-file probe
// is the root cause this change exists to bury.
func TestResultIDsForFilesPlanPinnedToFilenameIndex(t *testing.T) {
	s := newBareService(t)
	runID, _ := mapProbeWorld(t, s, 3)
	plan := explainPlan(t, s,
		db.ResultIDsForFiles("?, ?, ?"),
		runID, "f-0000-result.json", "f-0001-result.json", "f-0002-result.json")
	if !strings.Contains(plan, "SEARCH") || !strings.Contains(plan, "ix_results_filename") {
		t.Fatalf("resolution-map probe plan drifted off ix_results_filename: %q — the retired probe's disease", plan)
	}
	if strings.Contains(plan, "SCAN") {
		t.Fatalf("resolution-map probe plans a SCAN: %q", plan)
	}
}

// TestLatestResultsForCasesPlanPinnedToCaseIndex: the retry-chain seed
// chunk's REAL statement (latestResultsForCasesTx renders it through
// the shared builder, pin included) — unpinned, the planner serves the
// testrun-led arm off ix_results_testrun and walks the run's index
// filtering the case set (34.6µs/row at the 10k shape vs 3.2µs at 600,
// growth-audit evidence on the audit DB). A pin dropped from the
// builder is a pin dropped from production — this EXPLAIN fails.
func TestLatestResultsForCasesPlanPinnedToCaseIndex(t *testing.T) {
	s := newBareService(t)
	runID, _ := mapProbeWorld(t, s, 3)
	cases := []string{"c-r-0000", "c-r-0001", "c-r-0002"}
	plan := explainPlan(t, s,
		db.LatestResultsForCases(s.db.Dialect, "?, ?, ?"),
		runID, cases[0], cases[1], cases[2])
	if !strings.Contains(plan, "ix_results_case") {
		t.Fatalf("retry-chain chunk plan lost the ix_results_case pin: %q", plan)
	}
	if strings.Contains(plan, "SCAN") {
		t.Fatalf("retry-chain chunk plan is a SCAN: %q", plan)
	}
}

// TestRunLandedRefsScanPlanSortFree: the landed-refs scan's REAL
// statement (runLandedRefsTx via the shared builder) dropped its
// ORDER BY (a TEMP B-TREE sort of the run's whole registry per batch —
// 72ms at the 10k shape); the plan must stay sort-free and
// index-served.
func TestRunLandedRefsScanPlanSortFree(t *testing.T) {
	s := newBareService(t)
	runID, _ := mapProbeWorld(t, s, 3)
	plan := explainPlan(t, s, db.LandedRefsScan(), runID)
	if strings.Contains(plan, "TEMP B-TREE") || strings.Contains(plan, "SCAN") {
		t.Fatalf("landed-refs scan regressed to a sort or scan: %q", plan)
	}
}

// TestRefIndexIncrementalProbePlan: the cached declared-ref index's
// incremental probe (`seq > highWater` — refIndexFor's REAL statement
// via the shared builder) is the ONE statement for which
// ix_results_testrun is exactly right — assert it stays that shape.
func TestRefIndexIncrementalProbePlan(t *testing.T) {
	s := newBareService(t)
	runID, _ := mapProbeWorld(t, s, 3)
	plan := explainPlan(t, s, db.RefIndexIncrement(), runID, 0)
	if !strings.Contains(plan, "ix_results_testrun") || strings.Contains(plan, "SCAN") {
		t.Fatalf("incremental ref-index probe plan drifted: %q", plan)
	}
}

// TestSurvivingPerFileProbesPinnedToFilenameIndex: the per-file shape
// survives in exactly two ingest-path callers (metrics' resultFor,
// tus's resolveLinks) — both render their statements through the SAME
// shared builders this test EXPLAINs, dialect pin included. Unpinned,
// SQLite (stat1 absent) walks ix_results_testrun newest-first — the
// retired probe's disease. A pin deleted from either builder fails
// HERE, because this is the statement production runs.
func TestSurvivingPerFileProbesPinnedToFilenameIndex(t *testing.T) {
	s := newBareService(t)
	runID, _ := mapProbeWorld(t, s, 3)
	for name, q := range map[string]string{
		"metrics resultFor": db.LatestResultCtxByFilename(s.db.Dialect),
		"tus resolveLinks":  db.LatestResultIDByFilename(s.db.Dialect),
	} {
		plan := explainPlan(t, s, q, runID, "f-0000-result.json")
		if !strings.Contains(plan, "ix_results_filename") {
			t.Fatalf("%s: pinned per-file probe left ix_results_filename: %q", name, plan)
		}
		if strings.Contains(plan, "SCAN") {
			t.Fatalf("%s: plan is a SCAN: %q", name, plan)
		}
	}
	// And the unpinned twin must still be the disease the pins exist to
	// bury — if SQLite ever plans it onto ix_results_filename by default
	// (stats landed), the pins become harmless belt-and-braces.
	unpinned := explainPlan(t, s,
		`SELECT id FROM test_results WHERE testrun_id = ? AND filename = ? ORDER BY seq DESC LIMIT 1`,
		runID, "f-0000-result.json")
	t.Logf("unpinned per-file twin plans: %q (the shape the pins remove from the ingest path)", unpinned)
}
