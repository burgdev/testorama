package triage

// milestone_stamps_test.go — the defect milestone stamps (openspec
// add-analytics-foundations, section 1): introduced_milestone_id at the
// first-occurrence create (suggestion confirm), fixed_milestone_id at
// the fixed transition (the latest occurrence's run context), both read
// through the MilestoneOfRun hook the server wires to
// query.Service.MilestoneOfRun. Hook nil = stamps stay NULL, nothing
// fails — the columns are optional.

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// seedMilestones wires two milestone entities on the fixture run l1's
// project (FK targets for assignments).
func seedMilestones(t *testing.T, e *consumerEnv) {
	t.Helper()
	now := time.Now().UnixMilli()
	// The project must exist before the milestone seed (FK), and before
	// seedResult would create it.
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, now); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	for _, m := range []struct{ id, name string }{
		{"mst_aaaaaaaaaaaaaaaaaaaaaaaaaa1", "1.0"},
		{"mst_aaaaaaaaaaaaaaaaaaaaaaaaaa2", "2.0"},
	} {
		if _, err := e.d.Write.ExecContext(context.Background(),
			`INSERT INTO milestones (id, org_id, project_id, name, kind, status, origin, created_at, updated_at, updated_by)
			 VALUES (?, 'org_00000000000000000000000001', 'p1', ?, 'milestone', 'open', 'manual', ?, ?, 'tester')`,
			m.id, m.name, now, now); err != nil {
			t.Fatalf("seed milestone %s: %v", m.name, err)
		}
	}
}

// wireMilestoneHook seeds the entities and wires the service's stamp
// resolver to a direct milestone_id read (the same shape
// query.Service.MilestoneOfRun answers).
func wireMilestoneHook(t *testing.T, e *consumerEnv) {
	t.Helper()
	seedMilestones(t, e)
	e.svc.MilestoneOfRun = func(ctx context.Context, testRunID string) (string, error) {
		var id sql.NullString
		err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
			`SELECT milestone_id FROM testruns WHERE id = ?`), testRunID).Scan(&id)
		if err == sql.ErrNoRows {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		if !id.Valid {
			return "", nil
		}
		return id.String, nil
	}
}

// assignRunMilestone pins l1's assignment (the derive engine's writes
// are another lane's tests; here the stamp reads a pinned assignment).
func assignRunMilestone(t *testing.T, e *consumerEnv, milestoneID string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE testruns SET milestone_id = ?, milestone_source = 'source' WHERE id = 'l1'`,
		nullableMilestone(milestoneID)); err != nil {
		t.Fatalf("assign milestone: %v", err)
	}
}

// queueFailure seeds one failed result + outbox event and runs the
// consumer until the suggestion exists; answers the open suggestion's
// id. (The run 'l1' exists from here on — assign milestones AFTER this.)
func queueFailure(t *testing.T, e *consumerEnv, resultID, caseID, message string) string {
	t.Helper()
	e.seedResult(t, resultID, caseID, message)
	e.seedEvent(t, "ev-"+resultID, resultID, caseID, "")
	c := NewConsumer(e.d, e.svc, e.settings)
	c.initCursor(context.Background())
	if err := c.pollOnce(context.Background()); err != nil {
		t.Fatalf("poll: %v", err)
	}
	sgs, _, err := e.svc.ListSuggestions(context.Background(), "p1", "open", "fingerprint", "", 50, 0)
	if err != nil {
		t.Fatalf("list suggestions: %v", err)
	}
	if len(sgs) == 0 {
		t.Fatal("expected an open suggestion for the failure")
	}
	return sgs[0].ID
}

// confirmSuggestion confirms one open suggestion — answers the defect id.
func confirmSuggestion(t *testing.T, e *consumerEnv, id string) string {
	t.Helper()
	out, err := e.svc.ConfirmSuggestion(context.Background(), "human", "p1", id, "", "", "")
	if err != nil {
		t.Fatalf("confirm: %v", err)
	}
	return out.DefectID
}

// confirmFirstFailure queues a failure and confirms it in one go — for
// tests that do NOT need a milestone assignment between the two.
func confirmFirstFailure(t *testing.T, e *consumerEnv, resultID, caseID, message string) string {
	t.Helper()
	return confirmSuggestion(t, e, queueFailure(t, e, resultID, caseID, message))
}

func defectStamp(t *testing.T, e *consumerEnv, defectID, column string) sql.NullString {
	t.Helper()
	var v sql.NullString
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT `+column+` FROM defects WHERE id = ?`), defectID).Scan(&v); err != nil {
		t.Fatalf("read %s: %v", column, err)
	}
	return v
}

// TestIntroducedStampAtFirstOccurrenceCreate: the defect minted from the
// queue's first occurrence carries that run's milestone.
func TestIntroducedStampAtFirstOccurrenceCreate(t *testing.T) {
	e := newConsumerEnv(t)
	wireMilestoneHook(t, e)
	// The run must exist before the assignment: queue the failure (which
	// seeds run l1), pin its milestone, THEN confirm — the create stamps
	// the first occurrence's run assignment at confirm time.
	suggID := queueFailure(t, e, "r1", "c1", "boom one")
	assignRunMilestone(t, e, "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa1")
	defectID := confirmSuggestion(t, e, suggID)
	if got := defectStamp(t, e, defectID, "introduced_milestone_id"); !got.Valid ||
		got.String != "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa1" {
		t.Fatalf("introduced_milestone_id = %v, want the first occurrence's run milestone", got)
	}
	// The fixed stamp is not minted at create.
	if got := defectStamp(t, e, defectID, "fixed_milestone_id"); got.Valid {
		t.Fatalf("fixed_milestone_id = %v at create, want NULL", got)
	}
}

// TestFixedStampAtTransition: the fixed transition stamps the LATEST
// occurrence's run milestone (two occurrences, the later run's
// milestone wins — the fix postdates it).
func TestFixedStampAtTransition(t *testing.T) {
	e := newConsumerEnv(t)
	wireMilestoneHook(t, e)
	suggID := queueFailure(t, e, "r1", "c1", "boom one")
	assignRunMilestone(t, e, "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa1")
	defectID := confirmSuggestion(t, e, suggID)

	// A second occurrence on the SAME run + case (same fingerprint →
	// attaches to the defect): the case row exists, so only the result
	// row seeds here.
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  message, trace, created_at) VALUES (abs(random()), 'r2', 'l1', 'p1', 'c1', 'r.json', 2, 'failed', 'boom one',
		  '    at Case.c1 (x.ts:1)', ?)`, time.Now().UnixMilli()); err != nil {
		t.Fatalf("seed r2: %v", err)
	}
	e.seedEvent(t, "ev-r2", "r2", "c1", "")
	c := NewConsumer(e.d, e.svc, e.settings)
	c.initCursor(context.Background())
	if err := c.pollOnce(context.Background()); err != nil {
		t.Fatalf("poll 2: %v", err)
	}
	assignRunMilestone(t, e, "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa2")

	if _, err := e.svc.Transition(context.Background(), "human", "p1", defectID, StateFixed, ""); err != nil {
		t.Fatalf("transition fixed: %v", err)
	}
	if got := defectStamp(t, e, defectID, "fixed_milestone_id"); !got.Valid ||
		got.String != "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa2" {
		t.Fatalf("fixed_milestone_id = %v, want the latest occurrence's run milestone", got)
	}
	// introduced stays the FIRST occurrence's stamp.
	if got := defectStamp(t, e, defectID, "introduced_milestone_id"); !got.Valid ||
		got.String != "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa1" {
		t.Fatalf("introduced_milestone_id = %v after fix, want unchanged", got)
	}
}

// TestFixedStampUnassignedRunStaysNull: an unassigned run (the
// first-class case) stamps nothing — NULL, never an error.
func TestFixedStampUnassignedRunStaysNull(t *testing.T) {
	e := newConsumerEnv(t)
	wireMilestoneHook(t, e) // run l1 stays milestone-unassigned

	defectID := confirmFirstFailure(t, e, "r1", "c1", "boom one")
	if got := defectStamp(t, e, defectID, "introduced_milestone_id"); got.Valid {
		t.Fatalf("introduced_milestone_id = %v, want NULL (unassigned run)", got)
	}
	if _, err := e.svc.Transition(context.Background(), "human", "p1", defectID, StateFixed, ""); err != nil {
		t.Fatalf("transition fixed: %v", err)
	}
	if got := defectStamp(t, e, defectID, "fixed_milestone_id"); got.Valid {
		t.Fatalf("fixed_milestone_id = %v, want NULL (unassigned run)", got)
	}
}

// TestStampsWithoutHook: hook unwired (hand-built services, unit tests)
// — the lifecycle runs unchanged and both columns stay NULL.
func TestStampsWithoutHook(t *testing.T) {
	e := newConsumerEnv(t) // no MilestoneOfRun wiring
	seedMilestones(t, e)   // FK targets exist; the hook stays nil
	suggID := queueFailure(t, e, "r1", "c1", "boom one")
	assignRunMilestone(t, e, "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa1")
	defectID := confirmSuggestion(t, e, suggID)
	if got := defectStamp(t, e, defectID, "introduced_milestone_id"); got.Valid {
		t.Fatalf("introduced_milestone_id = %v without hook, want NULL", got)
	}
	if _, err := e.svc.Transition(context.Background(), "human", "p1", defectID, StateFixed, ""); err != nil {
		t.Fatalf("transition fixed without hook: %v", err)
	}
	if got := defectStamp(t, e, defectID, "fixed_milestone_id"); got.Valid {
		t.Fatalf("fixed_milestone_id = %v without hook, want NULL", got)
	}
}

// TestReFixAfterRegressionClearsStaleStamp: the fixed stamp is
// written UNCONDITIONALLY — a re-fix whose latest-occurrence run went
// UNASSIGNED clears the previous fix's stamp (the stale-stamp bug: the
// write used to fire only when a milestone resolved, keeping the old
// fix's context forever).
func TestReFixAfterRegressionClearsStaleStamp(t *testing.T) {
	e := newConsumerEnv(t)
	wireMilestoneHook(t, e)
	suggID := queueFailure(t, e, "r1", "c1", "boom one")
	assignRunMilestone(t, e, "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa1")
	defectID := confirmSuggestion(t, e, suggID)
	if _, err := e.svc.Transition(context.Background(), "human", "p1", defectID, StateFixed, ""); err != nil {
		t.Fatalf("fix 1: %v", err)
	}
	if got := defectStamp(t, e, defectID, "fixed_milestone_id"); !got.Valid ||
		got.String != "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa1" {
		t.Fatalf("fixed_milestone_id after fix 1 = %v, want mst_…1", got)
	}
	// Regression: human reopen (fixed → known), the run's assignment
	// drops to NULL (e.g. the project's rules changed under it), then the
	// re-fix — the latest occurrence's run is now unassigned.
	if _, err := e.svc.Transition(context.Background(), "human", "p1", defectID, StateKnown, ""); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	assignRunMilestone(t, e, "")
	if _, err := e.svc.Transition(context.Background(), "human", "p1", defectID, StateFixed, ""); err != nil {
		t.Fatalf("re-fix: %v", err)
	}
	if got := defectStamp(t, e, defectID, "fixed_milestone_id"); got.Valid {
		t.Fatalf("fixed_milestone_id after re-fix on an unassigned run = %v, want NULL (stale stamp cleared)", got)
	}
	// introduced stays the FIRST occurrence's stamp through it all.
	if got := defectStamp(t, e, defectID, "introduced_milestone_id"); !got.Valid ||
		got.String != "mst_aaaaaaaaaaaaaaaaaaaaaaaaaa1" {
		t.Fatalf("introduced_milestone_id = %v after re-fix, want unchanged mst_…1", got)
	}
}

// TestManualCreateDefectHasNoIntroducedStamp: the manual create path
// carries no occurrence context — no stamp (the queue's confirm path is
// the first-occurrence stamper).
func TestManualCreateDefectHasNoIntroducedStamp(t *testing.T) {
	e := newConsumerEnv(t)
	wireMilestoneHook(t, e)
	d, err := e.svc.CreateDefect(context.Background(), "human", "p1", "manual defect", CatProduct,
		"fp-manual", nil, nil, "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got := defectStamp(t, e, d.ID, "introduced_milestone_id"); got.Valid {
		t.Fatalf("introduced_milestone_id = %v on manual create, want NULL", got)
	}
}
