// Batched live-badge enrich tests (openspec fix-list-performance): the
// runs list fills knownFailsResolvedSince with ONE batched read over the
// page's finished runs, each badge in its own project; an enrich-level
// database failure degrades to badge-less rows (the additive-badge
// posture), never a failed page. Parity of the batch against the per-row
// form lives in internal/ingest (TestResolvedSinceFailsBatchParity).
package query

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// badgeEnv seeds one project with two finished runs and one live run:
//
//	run-fix  — 1 fail, occurrence defect fixed AFTER the finish → badge 1
//	run-open — 1 fail, occurrence defect still open (known)      → no badge
//	run-live — 1 fail, still live (no snapshot)                  → never badged
func badgeEnv(t *testing.T) *Service {
	t.Helper()
	s := newReqTestService(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES ('bp', 'bp', 1)`)
	must(`INSERT INTO defects (id, project_id, title, state, created_by, created_at, updated_at, fixed_at)
		VALUES ('dfc-fix', 'bp', 'fixed one', 'fixed', 'test', 1, 1, 5000),
		       ('dfc-open', 'bp', 'open one', 'known', 'test', 1, 1, NULL)`)
	seed := func(runID, defectID, lifecycle string, finishedAt int64) {
		must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
			VALUES (?, 'bp', ?, ?, 'failed', ?, 1000, 1, 1)`, runID, "ref-"+runID, lifecycle, finishedAt)
		must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
			VALUES (?, 'bp', ?, 'full-name-hash', ?, ?, ?, 1000)`,
			"case-"+runID, "sk-"+runID, "fn-"+runID, "n-"+runID, runID)
		must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at, is_latest)
			VALUES (abs(random()), ?, ?, 'bp', ?, 'f.json', 1, 'failed', ?, ?, 1000, 1)`,
			"res-"+runID, runID, "case-"+runID, "n-"+runID, "fn-"+runID)
		if defectID != "" {
			must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
				VALUES (?, ?, 'bp', ?, ?, 1)`, defectID, "res-"+runID, "case-"+runID, runID)
		}
	}
	seed("run-fix", "dfc-fix", "finished", 1000) // fixed_at 5000 > 1000 → badge
	seed("run-open", "dfc-open", "finished", 1000)
	seed("run-live", "", "live", 0) // live: excluded from the batch entirely
	return s
}

// TestListBadgeBatched pins the happy path THROUGH the list: the page's
// badges arrive from the one batched read (a broken batch SQL fails this
// test — the list has no other badge source now), live rows stay
// badge-free, and absent badge means omitted (omitempty contract).
func TestListBadgeBatched(t *testing.T) {
	t.Parallel()
	s := badgeEnv(t)
	res, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, "bp", ListOpts{Limit: 50})
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	byID := map[string]TestRunItem{}
	for _, it := range res.Items {
		byID[it.ID] = it
	}
	if len(byID) != 3 {
		t.Fatalf("page = %d rows, want 3", len(byID))
	}
	if n := byID["run-fix"].KnownFailsResolvedSince; n != 1 {
		t.Errorf("run-fix badge = %d, want 1 (defect fixed after finish)", n)
	}
	if n := byID["run-open"].KnownFailsResolvedSince; n != 0 {
		t.Errorf("run-open badge = %d, want 0 (defect still open — fail known)", n)
	}
	if n := byID["run-live"].KnownFailsResolvedSince; n != 0 {
		t.Errorf("run-live badge = %d, want 0 (live run, no snapshot)", n)
	}
	// TestDetailBadgeBatched pins the DETAIL's badge through the SAME
	// batched read (fix-ledger-go, the PG-3 residue): run-fix answers 1,
	// run-open 0 (fail still known), the live run never badged. A broken
	// batch SQL fails here too — the detail has no other badge source now.
	t.Run("detail", func(t *testing.T) {
		d, _, aerr := s.GetTestRunDetail(context.Background(), model.DefaultOrgID, "bp", "run-fix")
		if aerr != nil {
			t.Fatalf("detail run-fix: %v", aerr)
		}
		if d.KnownFailsResolvedSince != 1 {
			t.Errorf("detail badge run-fix = %d, want 1", d.KnownFailsResolvedSince)
		}
		d, _, aerr = s.GetTestRunDetail(context.Background(), model.DefaultOrgID, "bp", "run-open")
		if aerr != nil {
			t.Fatalf("detail run-open: %v", aerr)
		}
		if d.KnownFailsResolvedSince != 0 {
			t.Errorf("detail badge run-open = %d, want 0 (defect still open)", d.KnownFailsResolvedSince)
		}
		d, _, aerr = s.GetTestRunDetail(context.Background(), model.DefaultOrgID, "bp", "run-live")
		if aerr != nil {
			t.Fatalf("detail run-live: %v", aerr)
		}
		if d.KnownFailsResolvedSince != 0 {
			t.Errorf("detail badge run-live = %d, want 0 (no snapshot)", d.KnownFailsResolvedSince)
		}
	})
}

// TestListBadgeDegradedNeverBreaksRows pins the additive-badge posture at
// the enrich seam: a database that fails under the enrich (batch AND
// per-row fallback both error) must leave the rows badge-less and whole —
// never panic, never zero the page.
func TestListBadgeDegradedNeverBreaksRows(t *testing.T) {
	t.Parallel()
	s := badgeEnv(t)
	// A closed pool fails every query deterministically (std stdlib
	// stub connector — no real database involved); the page itself is
	// already loaded (we hand the enrich its rows directly).
	dead := sql.OpenDB(stubConnector{})
	_ = dead.Close()
	save := s.db.Read
	s.db.Read = dead
	defer func() { s.db.Read = save }()

	items := []TestRunItem{
		{ID: "run-fix", ProjectID: "bp", FinishedAt: 1000},
		{ID: "run-open", ProjectID: "bp", FinishedAt: 1000},
	}
	s.enrichResolvedSince(context.Background(), model.DefaultOrgID, "bp", items)
	if len(items) != 2 || items[0].ID != "run-fix" || items[1].ID != "run-open" {
		t.Fatalf("rows broken under degraded enrich: %+v", items)
	}
	for i := range items {
		if items[i].KnownFailsResolvedSince != 0 {
			t.Errorf("row %s badged under a failed read: %d", items[i].ID, items[i].KnownFailsResolvedSince)
		}
	}
}

// stubConnector hands out nothing (every dial fails) — enough to build a
// *sql.DB whose queries fail deterministically once closed.
type stubConnector struct{}

func (stubConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("stub: no dial")
}
func (stubConnector) Driver() driver.Driver { return stubDriver{} }

type stubDriver struct{}

func (stubDriver) Open(string) (driver.Conn, error) { return nil, errors.New("stub: no dial") }
