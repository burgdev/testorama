package ingest

// containers_explain_test.go — the container probes' QUERY PLANS (openspec
// add-allure2-container-ingest, design §5, §11 P9 and P16's M23): the
// children-to-rows probe (db.ResultsForSourceUUIDs) is served by the
// partial index ix_results_source_uuid on SQLite — the review's probe
// showed the partial index answers only a WHERE that implies its own
// (INDEXED BY over the IN list alone fails "no query solution", unpinned
// it scans) — and the orphan read (db.ResultContainersForChildren) by
// ix_result_containers_child. Both statements are the shared builders'
// renders, the strings production runs: a pin dropped from the builder or
// the partial index dropped from the migration (M23) fails these EXPLAINs.

import (
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// TestP9ChildrenProbePlanPinnedToSourceUUIDIndex: the probe's REAL
// statement plans onto ix_results_source_uuid as a SEARCH, never a SCAN.
func TestP9ChildrenProbePlanPinnedToSourceUUIDIndex(t *testing.T) {
	s := newBareService(t)
	runID, _ := mapProbeWorld(t, s, 3)
	plan := explainPlan(t, s, db.ResultsForSourceUUIDs(s.db.Dialect, "?, ?, ?"),
		runID, "9f8e7d6c-1111-4111-8111-00000000000a", "5e000000-0000-4000-8000-00000000000c", "b2c3d4e5-0000-4000-8000-000000000002")
	if !strings.Contains(plan, "SEARCH") || !strings.Contains(plan, "ix_results_source_uuid") {
		t.Fatalf("the children probe plan drifted off ix_results_source_uuid: %q — the partial index is not serving the probe (M23, or the WHERE lost its source_uuid <> '' term)", plan)
	}
	if strings.Contains(plan, "SCAN") {
		t.Fatalf("the children probe plans a SCAN: %q", plan)
	}
	// The statement carries the term that lets the partial index serve it.
	if stmt := db.ResultsForSourceUUIDs(s.db.Dialect, "?"); !strings.Contains(stmt, "source_uuid <> ''") {
		t.Fatalf("the probe's WHERE lost the partial index's term: %q", stmt)
	}
}

// TestP9OrphanContainersReadPlanPinnedToChildIndex: the result batch's
// orphan read (the container-first order) plans onto
// ix_result_containers_child as a SEARCH, never a SCAN.
func TestP9OrphanContainersReadPlanPinnedToChildIndex(t *testing.T) {
	s := newBareService(t)
	runID, _ := mapProbeWorld(t, s, 1)
	plan := explainPlan(t, s, db.ResultContainersForChildren("?, ?"),
		runID, "9f8e7d6c-1111-4111-8111-00000000000a", "5e000000-0000-4000-8000-00000000000c")
	if !strings.Contains(plan, "SEARCH") || !strings.Contains(plan, "ix_result_containers_child") {
		t.Fatalf("the orphan read plan drifted off ix_result_containers_child: %q", plan)
	}
	if strings.Contains(plan, "SCAN") {
		t.Fatalf("the orphan read plans a SCAN: %q", plan)
	}
}
