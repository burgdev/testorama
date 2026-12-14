// Case-history defect seam tests (openspec fix-defect-surfaces-2 task
// B-data): each history attempt carries the defects attached to ITS
// result — the wire pair {id, state} the History tab's DFC badge and
// tooltip read. The fill is ONE batched defect_occurrences read over
// the page's result ids (ix_occurrences_result), joined to defects for
// the current state, exactly like the labels/props fills before it:
// never a fan-out join that would corrupt the LIMIT/cursor paging.
//
// The seam's own laws, tested red-first:
//   - an attempt with occurrences carries every attached defect with
//     its CURRENT state (closed states ride too — the badge glyph is
//     the vocabulary, not a filter);
//   - an attempt without occurrences carries an EMPTY array, never
//     null (the labels/props precedent: Go's nil slice marshals null);
//   - the order is deterministic (defect id) so badges never shuffle
//     between loads;
//   - project scope holds by construction (the fill reads only the
//     page's result ids — already boundary-gated rows).
package query

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// seedHistDefect inserts one defect row (straight SQL — the read plane
// is under test, not the triage write path).
func seedHistDefect(t *testing.T, s *Service, project, id, title, state string) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, created_at, updated_at, occurrences)
		 VALUES (?, ?, ?, ?, 'product', 1, 1, 1)`), id, project, title, state); err != nil {
		t.Fatalf("seed defect %s: %v", id, err)
	}
}

// seedHistOccurrence attaches a result to a defect (the occurrence
// pair the fill pages over).
func seedHistOccurrence(t *testing.T, s *Service, defectID, resultID, project, caseID, runID string) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
		 VALUES (?, ?, ?, ?, ?, 1000)`), defectID, resultID, project, caseID, runID); err != nil {
		t.Fatalf("seed occurrence %s→%s: %v", defectID, resultID, err)
	}
}

// TestCaseHistoryCarriesDefects is the contract: the badge's data seam.
func TestCaseHistoryCarriesDefects(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	// run-a's attempt carries TWO defects (an open one and a closed
	// one — the badge vocabulary is the state, never a filter);
	// run-b's attempt carries none.
	seedHistRun(t, s, "hd", "run-a", nil, nil)
	seedHistRun(t, s, "hd", "run-b", nil, nil)
	seedHistDefect(t, s, "hd", "dfc_open1", "login 500s", "known")
	seedHistDefect(t, s, "hd", "dfc_closed1", "old flake", "verified")
	seedHistOccurrence(t, s, "dfc_open1", "res-run-a", "hd", "case-h", "run-a")
	seedHistOccurrence(t, s, "dfc_closed1", "res-run-a", "hd", "case-h", "run-a")

	h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "hd", "case-h", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 2 {
		t.Fatalf("want 2 attempts, got %d", len(h.Items))
	}
	byRun := map[string]HistoryItem{}
	for _, it := range h.Items {
		byRun[it.TestRun.ID] = it
	}
	a, b := byRun["run-a"], byRun["run-b"]
	wantA := []ResultDefect{
		{ID: "dfc_closed1", State: "verified"},
		{ID: "dfc_open1", State: "known"},
	}
	if len(a.Defects) != 2 || a.Defects[0] != wantA[0] || a.Defects[1] != wantA[1] {
		t.Fatalf("run-a defects: %+v (want %+v, id-ordered)", a.Defects, wantA)
	}
	// the bare attempt carries an EMPTY array, never null
	if b.Defects == nil || len(b.Defects) != 0 {
		t.Fatalf("run-b defects: %+v (want an empty, non-nil array)", b.Defects)
	}
}

// TestCaseHistoryDefectsStateIsCurrent: the pair carries the defect's
// CURRENT state — a defect transitioned after the occurrence attached
// still answers with its live state (the badge never shows a stale
// snapshot; occurrences carry no state of their own).
func TestCaseHistoryDefectsStateIsCurrent(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedHistRun(t, s, "hd", "run-a", nil, nil)
	seedHistDefect(t, s, "hd", "dfc_late", "late triage", "new")
	seedHistOccurrence(t, s, "dfc_late", "res-run-a", "hd", "case-h", "run-a")

	h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "hd", "case-h", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 1 || len(h.Items[0].Defects) != 1 || h.Items[0].Defects[0].State != "new" {
		t.Fatalf("pre-transition defects: %+v", h.Items)
	}
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`UPDATE defects SET state = 'fixed', updated_at = 2 WHERE id = 'dfc_late'`)); err != nil {
		t.Fatal(err)
	}
	h, aerr = s.CaseHistory(context.Background(), model.DefaultOrgID, "hd", "case-h", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 1 || len(h.Items[0].Defects) != 1 || h.Items[0].Defects[0].State != "fixed" {
		t.Fatalf("post-transition defects: %+v (the state must be live)", h.Items[0].Defects)
	}
}

// TestCaseHistoryDefectsForeignResultNeverRides: the fill pages over
// the PAGE's result ids only — an occurrence naming a foreign result
// can never leak onto this page's attempts.
func TestCaseHistoryDefectsForeignResultNeverRides(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedHistRun(t, s, "hd", "run-a", nil, nil)
	// the foreign project's own case/result (different ids: the fill's
	// IN-list is the honest scope)
	seedHistRun(t, s, "other", "run-x", nil, nil)
	seedHistDefect(t, s, "other", "dfc_foreign", "foreign defect", "known")
	seedHistOccurrence(t, s, "dfc_foreign", "res-run-x", "other", "case-h", "run-x")

	h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "hd", "case-h", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 1 {
		t.Fatalf("items: %d", len(h.Items))
	}
	if len(h.Items[0].Defects) != 0 {
		t.Fatalf("foreign occurrence leaked: %+v", h.Items[0].Defects)
	}
}
