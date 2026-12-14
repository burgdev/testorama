// n1_pins_test.go — the query-count pins for the two N+1 fixes (openspec
// optimize-db-schema PART B): the requirement traceability matrix and the
// failure-reason census. Each pin runs the surface at two entity counts
// and asserts the READ count does not grow with the entity count — the
// per-entity loops these fixes replaced failed exactly this bar (one
// query per requirement / per message key).
package query

import (
	"context"
	"fmt"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// seedMatrixReq inserts one requirement with a linked case.
func seedMatrixReq(t *testing.T, s *Service, key string) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed %s: %v", key, err)
		}
	}
	must(`INSERT INTO requirements (id, project_id, key, title, status, created_at, updated_at)
		VALUES (?, 'proj', ?, ?, 'active', 1, 1)`, "req-"+key, key, key)
	must(`INSERT INTO requirement_links (org_id, requirement_id, case_id, project_id, source, created_at, created_by)
		VALUES (?, ?, 'c1', 'proj', 'manual', 1, 'tester')`, model.DefaultOrgID, "req-"+key)
}

// TestRequirementMatrixQueryCount pins the matrix's read count against
// requirement-count growth: 3 requirements and 45 requirements (both
// under one chunk) must issue the SAME number of read queries — the old
// per-requirement cell loop paid one aggregate per requirement (the
// delta would be 42).
func TestRequirementMatrixQueryCount(t *testing.T) {
	s, counter := newCountingService(t)
	ctx := context.Background()
	seed := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	seed(`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`)
	seed(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('c1', 'proj', 'sk1', 'full-name-hash', 'suite.one', 'one', '', 1)`)
	seed(`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen) VALUES ('c1', 'proj', 'passed', 5)`)
	seed(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, created_at)
		VALUES ('run1', 'proj', 'r1', 'finished', 'passed', 100)`)
	seed(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at, is_latest)
		VALUES (abs(random()), 'res1', 'run1', 'proj', 'c1', 'f.json', 1, 'passed', 'one', 'suite.one', 100, 1)`)

	for i := 0; i < 3; i++ {
		seedMatrixReq(t, s, fmt.Sprintf("S%03d", i))
	}
	counter.reset()
	m1, aerr := s.RequirementMatrix(ctx, model.DefaultOrgID, "proj", ListOpts{})
	if aerr != nil {
		t.Fatalf("matrix(3 reqs): %v", aerr.Message)
	}
	q1, _ := counter.snapshot()
	if len(m1.Requirements) != 3 || len(m1.Runs) != 1 {
		t.Fatalf("matrix(3 reqs) shape: %d reqs %d runs", len(m1.Requirements), len(m1.Runs))
	}
	// The cells must still be RIGHT (the batched pass answers the same
	// grid: case c1 passed in run1 for every requirement).
	for _, it := range m1.Requirements {
		c, ok := m1.Cells[it.ID]["run1"]
		if !ok || c.Cases != 1 || c.Passed != 1 {
			t.Fatalf("cell for %s = %+v (want cases=1 passed=1)", it.ID, c)
		}
	}

	// Grow to 45 requirements (< one matrixReqChunk) and re-measure.
	for i := 3; i < 45; i++ {
		seedMatrixReq(t, s, fmt.Sprintf("S%03d", i))
	}
	counter.reset()
	m2, aerr := s.RequirementMatrix(ctx, model.DefaultOrgID, "proj", ListOpts{})
	if aerr != nil {
		t.Fatalf("matrix(45 reqs): %v", aerr.Message)
	}
	q2, _ := counter.snapshot()
	if len(m2.Requirements) != 45 {
		t.Fatalf("matrix(45 reqs) listed %d", len(m2.Requirements))
	}
	for _, it := range m2.Requirements {
		c, ok := m2.Cells[it.ID]["run1"]
		if !ok || c.Cases != 1 || c.Passed != 1 {
			t.Fatalf("cell for %s = %+v (want cases=1 passed=1)", it.ID, c)
		}
	}
	if d := q2 - q1; d > 1 {
		t.Fatalf("matrix read count grew with requirement count: %d queries at 3 reqs vs %d at 45 reqs (delta %d; the per-requirement loop paid one aggregate per requirement)", q1, q2, d)
	}
}

// TestRequirementMatrixCellsPresent pins the matrix wire shape the
// batched rewrite (optimize-db-schema) silently narrowed: EVERY listed
// requirement carries a Cells entry — an EMPTY map when no linked case
// has results in the selected run window, but never a MISSING key. The
// pre-batch wire answered cells for every requirement; a client
// reading m.Cells[reqID] per row must not see the entry vanish for
// unexercised requirements (an API break under 'no functionality
// drops').
func TestRequirementMatrixCellsPresent(t *testing.T) {
	s, _ := newCountingService(t)
	ctx := context.Background()
	seed := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	seed(`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`)
	seed(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('c1', 'proj', 'sk1', 'full-name-hash', 'suite.one', 'one', '', 1)`)
	seed(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, created_at)
		VALUES ('run1', 'proj', 'r1', 'finished', 'passed', 100)`)
	seed(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at, is_latest)
		VALUES (abs(random()), 'res1', 'run1', 'proj', 'c1', 'f.json', 1, 'passed', 'one', 'suite.one', 100, 1)`)
	// One exercised requirement (linked case with a result) and one
	// UNEXERCISED (linked case, but the case has no results in the
	// selected runs — the wire break's shape), plus one with no links at
	// all.
	seedMatrixReq(t, s, "EXERCISED")
	seed(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('c2', 'proj', 'sk2', 'full-name-hash', 'suite.two', 'two', '', 1)`)
	seed(`INSERT INTO requirements (id, project_id, key, title, status, created_at, updated_at)
		VALUES ('req-unexercised', 'proj', 'unexercised', 'never ran', 'active', 1, 1)`)
	seed(`INSERT INTO requirement_links (org_id, requirement_id, case_id, project_id, source, created_at, created_by)
		VALUES (?, 'req-unexercised', 'c2', 'proj', 'manual', 1, 'tester')`, model.DefaultOrgID)
	seed(`INSERT INTO requirements (id, project_id, key, title, status, created_at, updated_at)
		VALUES ('req-unlinked', 'proj', 'unlinked', 'no cases', 'active', 1, 1)`)

	m, aerr := s.RequirementMatrix(ctx, model.DefaultOrgID, "proj", ListOpts{})
	if aerr != nil {
		t.Fatalf("matrix: %v", aerr.Message)
	}
	if len(m.Requirements) != 3 {
		t.Fatalf("matrix listed %d requirements, want 3", len(m.Requirements))
	}
	for _, it := range m.Requirements {
		cells, ok := m.Cells[it.ID]
		if !ok || cells == nil {
			t.Errorf("requirement %s (%s) has NO Cells entry — the wire must carry an (empty) cells map for every listed requirement", it.Key, it.ID)
			continue
		}
	}
	// The exercised requirement keeps its real cell; the unexercised
	// one stays empty ({} — present but cellless).
	if c, ok := m.Cells["req-EXERCISED"]["run1"]; !ok || c.Cases != 1 || c.Passed != 1 {
		t.Errorf("exercised cell = %+v (want cases=1 passed=1)", c)
	}
	if len(m.Cells["req-unexercised"]) != 0 {
		t.Errorf("unexercised requirement carries cells %v (want an empty map)", m.Cells["req-unexercised"])
	}
}

// TestFailureCensusQueryCount pins the census's read count against
// message-key growth: a run with 3 distinct failure keys and one with
// 150 (both under one censusKeyChunk) must issue the SAME number of read
// queries — the old per-key first-occurrence probe paid one query per
// key (the delta would be 147).
func TestFailureCensusQueryCount(t *testing.T) {
	s, counter := newCountingService(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		vpResRun(t, s, "proj", fmt.Sprintf("run-%d", i), fmt.Sprintf("failed:key-%d", i), int64(1000+i))
	}
	// The queried run carries all three keys.
	seed := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 3; i++ {
		seed(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, message, message_key, created_at)
			VALUES (abs(random()), ?, 'run-0', 'proj', ?, 'f.json', ?, 'failed', ?, ?, 'boom', ?, 5000)`,
			fmt.Sprintf("r0-%d", i), fmt.Sprintf("case-run-%d", i), i+2, fmt.Sprintf("n-%d", i), fmt.Sprintf("fn-%d", i), fmt.Sprintf("failed:key-%d", i))
	}
	counter.reset()
	groups, aerr := s.FailureGroups(ctx, model.DefaultOrgID, "proj", "run-0", 50, false)
	if aerr != nil {
		t.Fatalf("census(3 keys): %v", aerr.Message)
	}
	q1, _ := counter.snapshot()
	if len(groups) != 3 {
		t.Fatalf("census(3 keys) groups = %d, want 3", len(groups))
	}
	// since must stay the honest per-key first occurrence (run-i is the
	// earliest result carrying key-i at 1000+i; the queried run's own
	// rows are at 5000) — pinned EXACTLY per key (the arg-min, not a
	// lower bound).
	for _, g := range groups {
		var i int
		if _, err := fmt.Sscanf(g.MessageKey, "failed:key-%d", &i); err != nil {
			t.Fatalf("group key %q: %v", g.MessageKey, err)
		}
		if want := int64(1000 + i); g.Since != want {
			t.Fatalf("group %s since = %d, want exactly %d (the key's earliest occurrence)", g.MessageKey, g.Since, want)
		}
	}

	// Grow to 150 distinct keys (< one censusKeyChunk) and re-measure.
	for i := 3; i < 150; i++ {
		vpResRun(t, s, "proj", fmt.Sprintf("run-%d", i), fmt.Sprintf("failed:key-%d", i), int64(1000+i))
		seed(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, message, message_key, created_at)
			VALUES (abs(random()), ?, 'run-0', 'proj', ?, 'f.json', ?, 'failed', ?, ?, 'boom', ?, 5000)`,
			fmt.Sprintf("r0-%d", i), fmt.Sprintf("case-run-%d", i), i+2, fmt.Sprintf("n-%d", i), fmt.Sprintf("fn-%d", i), fmt.Sprintf("failed:key-%d", i))
	}
	counter.reset()
	groups, aerr = s.FailureGroups(ctx, model.DefaultOrgID, "proj", "run-0", 200, false)
	if aerr != nil {
		t.Fatalf("census(150 keys): %v", aerr.Message)
	}
	q2, _ := counter.snapshot()
	if len(groups) != 150 {
		t.Fatalf("census(150 keys) groups = %d, want 150", len(groups))
	}
	// The same exact arg-min holds at 150 keys (one chunk — the probe
	// covers only the returned groups now, still all 150 at limit 200).
	for _, g := range groups {
		var i int
		if _, err := fmt.Sscanf(g.MessageKey, "failed:key-%d", &i); err != nil {
			t.Fatalf("group key %q: %v", g.MessageKey, err)
		}
		if want := int64(1000 + i); g.Since != want {
			t.Fatalf("group %s since = %d, want exactly %d", g.MessageKey, g.Since, want)
		}
	}
	if d := q2 - q1; d > 1 {
		t.Fatalf("census read count grew with message-key count: %d queries at 3 keys vs %d at 150 keys (delta %d; the per-key probe paid one query per key)", q1, q2, d)
	}
}
