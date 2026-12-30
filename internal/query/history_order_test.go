// Case-history order tests (openspec fix-late-answers-and-order, item 1):
// a run's attempts are listed newest first by the attempt's own time and
// sequence, never by its id. Every attempt of a run ties on `created`
// (the testRun's time), and a result id's order among them is a hash's
// (resultIDFor), so each fixture here sorts its ids AGAINST the order it
// expects: a tie left to the id reads backwards.
package query

import (
	"context"
	"slices"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// histAttempt is one attempt of the shared case inside one run.
type histAttempt struct {
	id    string
	seq   int
	start int64
}

// seedHistAttempts makes one run whose attempts of case-h are exactly the
// given ones, direct-seeded as seedHistRun does.
func seedHistAttempts(t *testing.T, s *Service, project string, attempts ...histAttempt) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed attempts: %v", err)
		}
	}
	seedHistRun(t, s, project, "run-a", nil, nil)
	must(`DELETE FROM test_results WHERE id = 'res-run-a'`)
	for _, a := range attempts {
		must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, start_ms, created_at)
			VALUES (abs(random()), ?, 'run-a', ?, 'case-h', ?, ?, 'failed', 'n-h', 'fn-h', ?, 1000)`,
			a.id, project, a.id+".json", a.seq, a.start)
	}
}

// historyIDs reads the whole history in one page.
func historyIDs(t *testing.T, s *Service, project string, order ...string) []string {
	t.Helper()
	h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, project, "case-h", ListOpts{Limit: 100, Order: order})
	if aerr != nil {
		t.Fatalf("order %v: %v", order, aerr)
	}
	ids := []string{}
	for _, it := range h.Items {
		ids = append(ids, it.ID)
	}
	return ids
}

// walkHistoryIDs reads the history one row at a time through the keyset
// cursor, bounded so a cursor that stands still fails instead of looping.
func walkHistoryIDs(t *testing.T, s *Service, project string, order ...string) []string {
	t.Helper()
	ids, after := []string{}, ""
	for range 10 {
		h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, project, "case-h", ListOpts{Limit: 1, Order: order, After: after})
		if aerr != nil {
			t.Fatalf("walk %v: %v", order, aerr)
		}
		for _, it := range h.Items {
			ids = append(ids, it.ID)
		}
		if after = h.NextAfter; after == "" {
			return ids
		}
	}
	t.Fatalf("walk %v never ended: %v", order, ids)
	return nil
}

func wantHistory(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// TestCaseHistoryListsTheLaterAttemptFirst: two attempts whose ids sort
// in the inverse of their ingest order.
func TestCaseHistoryListsTheLaterAttemptFirst(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedHistAttempts(t, s, "ho",
		histAttempt{id: "res-z-older", seq: 1, start: 100},
		histAttempt{id: "res-a-later", seq: 2, start: 200})

	wantHistory(t, "no order", historyIDs(t, s, "ho"), "res-a-later", "res-z-older")
	wantHistory(t, "created:desc", historyIDs(t, s, "ho", "created:desc"), "res-a-later", "res-z-older")
	// the two keys follow the last named key's direction
	wantHistory(t, "created:asc", historyIDs(t, s, "ho", "created:asc"), "res-z-older", "res-a-later")
	// a caller naming seq keeps its order
	wantHistory(t, "created:desc,seq:asc", historyIDs(t, s, "ho", "created:desc", "seq:asc"), "res-z-older", "res-a-later")

	wantHistory(t, "walk, no order", walkHistoryIDs(t, s, "ho"), "res-a-later", "res-z-older")
	wantHistory(t, "walk, created:desc", walkHistoryIDs(t, s, "ho", "created:desc"), "res-a-later", "res-z-older")

	// a cursor minted for another order is refused as such
	ctx := context.Background()
	first, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "ho", "case-h", ListOpts{Limit: 1})
	if aerr != nil {
		t.Fatal(aerr)
	}
	_, aerr = s.CaseHistory(ctx, model.DefaultOrgID, "ho", "case-h",
		ListOpts{Limit: 1, Order: []string{"created:asc"}, After: first.NextAfter})
	if aerr == nil || aerr.Code != "bad-cursor" {
		t.Errorf("a cursor of another order: got %v, want bad-cursor", aerr)
	}
}

// TestCaseHistoryOrdersByStartThenSeq: the start decides (an attempt
// ingested last can have started first), the sequence breaks a start tie,
// and each follows when the caller named the other alone.
func TestCaseHistoryOrdersByStartThenSeq(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedHistAttempts(t, s, "ho",
		histAttempt{id: "res-1-newest", seq: 3, start: 200},
		histAttempt{id: "res-2-middle", seq: 2, start: 200},
		histAttempt{id: "res-3-oldest", seq: 4, start: 100})

	newestFirst := []string{"res-1-newest", "res-2-middle", "res-3-oldest"}
	wantHistory(t, "no order", historyIDs(t, s, "ho"), newestFirst...)
	wantHistory(t, "walk, no order", walkHistoryIDs(t, s, "ho"), newestFirst...)
	// start named: seq alone follows it
	wantHistory(t, "start:asc", historyIDs(t, s, "ho", "start:asc"), "res-3-oldest", "res-2-middle", "res-1-newest")
	wantHistory(t, "walk, start:asc", walkHistoryIDs(t, s, "ho", "start:asc"), "res-3-oldest", "res-2-middle", "res-1-newest")
}
