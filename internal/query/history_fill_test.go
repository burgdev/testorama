// Case-history payload tests (openspec add-report-v3, task 2.1): the
// history SQL returns LABELS + the owning run's PUBLIC PROPERTIES per
// attempt — the report-v3 history-mode payload (item 5: the union
// picker over labels+properties across runs, dates, quick chips). The
// seams: hidden runs' props never ride (their rows are not on the page;
// show=hidden restores them WITH their props), project scope holds
// (the fill reads only the page's runs — already boundary-gated), and
// `_`-prefixed internal properties are stripped, last source wins.
package query

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// seedHistRun inserts one finished run with properties + one result
// carrying labels, straight into the core tables (mirrors visSeedRun's
// direct seeding — the read plane is under test, not the ingest path).
// props are key/value pairs written source='file'; labels name/value
// pairs on the result row.
func seedHistRun(t *testing.T, s *Service, project, id string, props [][2]string, labels [][2]string) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)
		ON CONFLICT(id) DO NOTHING`, project, project)
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_passed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'passed', 1000, 1000, 1, 1)`, id, project, "ref-"+id)
	for _, kv := range props {
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, 'file')`, id, kv[0], kv[1])
	}
	// ONE shared case: the history is per-case across runs.
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('case-h', ?, 'sk-h', 'full-name-hash', 'fn-h', 'n-h', ?, 1000)
		ON CONFLICT(id) DO NOTHING`, project, id)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (abs(random()), ?, ?, ?, 'case-h', 'f.json', 1, 'passed', 'n-h', 'fn-h', 1000)`, "res-"+id, id, project)
	for _, kv := range labels {
		must(`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (abs(random()), ?, ?, ?, 0)`, "res-"+id, kv[0], kv[1])
	}
}

func TestCaseHistoryCarriesLabelsAndProperties(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedHistRun(t, s, "hp", "run-a",
		[][2]string{{"build.name", "nightly-41"}, {"env", "staging"}, {"_internal.note", "never rides"}},
		[][2]string{{"platform", "Elara"}, {"suite", "checkout"}})
	seedHistRun(t, s, "hp", "run-b",
		[][2]string{{"build.name", "nightly-42"}, {"deploy.region", "eu"}},
		[][2]string{{"platform", "im910"}})

	h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100})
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
	// labels per attempt (the union across runs is the picker's source)
	a, b := byRun["run-a"], byRun["run-b"]
	wantA := []model.Label{{Name: "platform", Value: "Elara"}, {Name: "suite", Value: "checkout"}}
	if len(a.Labels) != 2 || a.Labels[0] != wantA[0] || a.Labels[1] != wantA[1] {
		t.Fatalf("run-a labels: %+v", a.Labels)
	}
	wantB := []model.Label{{Name: "platform", Value: "im910"}}
	if len(b.Labels) != 1 || b.Labels[0] != wantB[0] {
		t.Fatalf("run-b labels: %+v", b.Labels)
	}
	// properties per attempt: public keys only, per-run values (the
	// UNION across runs differs — exactly the user's scenario)
	if a.TestRun.Properties["build.name"] != "nightly-41" || a.TestRun.Properties["env"] != "staging" {
		t.Fatalf("run-a props: %+v", a.TestRun.Properties)
	}
	if b.TestRun.Properties["build.name"] != "nightly-42" || b.TestRun.Properties["deploy.region"] != "eu" {
		t.Fatalf("run-b props: %+v", b.TestRun.Properties)
	}
	for _, it := range h.Items {
		if _, ok := it.TestRun.Properties["_internal.note"]; ok {
			t.Fatalf("internal property leaked: %+v", it.TestRun.Properties)
		}
		if it.TestRun.Properties == nil {
			t.Fatal("properties must be a map, never nil")
		}
	}
}

func TestCaseHistoryPropsHiddenScoped(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	ctx := context.Background()
	seedHistRun(t, s, "hp", "run-a", [][2]string{{"build.name", "nightly-41"}}, [][2]string{{"platform", "Elara"}})
	seedHistRun(t, s, "hp", "run-b", [][2]string{{"build.name", "nightly-42"}}, [][2]string{{"platform", "im910"}})
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE testruns SET hidden = 1, hidden_by = 'user:u', hidden_at = 500 WHERE id = 'run-b'`)); err != nil {
		t.Fatal(err)
	}

	// Plain view: the hidden run's row AND its labels/props never ride.
	h, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 1 || h.Items[0].TestRun.ID != "run-a" {
		t.Fatalf("hidden run leaked into history: %+v", h.Items)
	}
	if h.Items[0].TestRun.Properties["build.name"] != "nightly-41" {
		t.Fatalf("visible run props: %+v", h.Items[0].TestRun.Properties)
	}

	// Maintainer view: both rows back, each with its own props.
	h, aerr = s.CaseHistory(ctx, model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100, ShowHidden: true})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 2 {
		t.Fatalf("show=hidden history: %d items", len(h.Items))
	}
	for _, it := range h.Items {
		want := "nightly-41"
		if it.TestRun.ID == "run-b" {
			want = "nightly-42"
		}
		if it.TestRun.Properties["build.name"] != want {
			t.Fatalf("%s props wrong: %+v", it.TestRun.ID, it.TestRun.Properties)
		}
	}
}

func TestCaseHistoryPropsProjectScoped(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedHistRun(t, s, "hp", "run-a", [][2]string{{"build.name", "nightly-41"}}, [][2]string{{"platform", "Elara"}})
	// A FOREIGN project's run with the same property key (the fill must
	// read only the page's runs; the foreign value never rides).
	seedHistRun(t, s, "other", "run-x", [][2]string{{"build.name", "foreign-build"}}, [][2]string{{"platform", "foreign"}})

	h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 1 || h.Items[0].TestRun.ID != "run-a" {
		t.Fatalf("foreign run leaked: %+v", h.Items)
	}
	if h.Items[0].TestRun.Properties["build.name"] != "nightly-41" {
		t.Fatalf("foreign property leaked: %+v", h.Items[0].TestRun.Properties)
	}
	// the foreign case is a different case row (project-scoped): its
	// history is the honest 404 from THIS project
	if _, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "hp", "case-x", ListOpts{}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("foreign case history: %+v", aerr)
	}
}

func TestCaseHistoryPropsLastSourceWins(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedHistRun(t, s, "hp", "run-a", [][2]string{{"build.name", "from-file"}}, nil)
	// a LATER source for the same key (a transform rewrites the value;
	// ingest only guards executor-owned keys, so file + transform rows
	// coexist — the read rule is the testRun detail's: last row in
	// (key, source) order wins)
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('run-a', 'build.name', 'from-transform', 'transform:t1')`)); err != nil {
		t.Fatal(err)
	}
	h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 10})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 1 {
		t.Fatalf("items: %d", len(h.Items))
	}
	if got := h.Items[0].TestRun.Properties["build.name"]; got != "from-transform" {
		t.Fatalf("last source must win, got %q", got)
	}
}

// TestCaseHistoryPurgedState (add-storage-analytics-retention A4): a
// case whose every attempt died with its runs answers the pinned
// "purged" state on the listing — never a silently-empty history. The
// evidence chain: the case row survives (cases die only via purge
// intent), the case's aggregate row proves attempts existed once, and
// no carrier result joins a live run anymore. Hidden ≠ purged: a
// surviving hidden carrier keeps the state silent; a filtered empty is
// the filter's answer, not a purge claim.
func TestCaseHistoryPurgedState(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedHistRun(t, s, "hp", "run-a", nil, nil)

	// The sweep's effect: tombstone + row delete; the aggregate row the
	// ingest path maintains survives (aggregates outlive result rows).
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO run_purge_tombstones (run_id, project_id, purged_at) VALUES ('run-a', 'hp', 999)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`DELETE FROM testruns WHERE id = 'run-a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen, last_testrun_id, runs, updated_at, updated_reason)
		 VALUES ('case-h', 'hp', 'passed', 1000, 'run-a', 1, 1000, 'finish')`); err != nil {
		t.Fatal(err)
	}

	h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 0 || h.Total != 0 {
		t.Fatalf("want the empty listing, got %d items / total %d", len(h.Items), h.Total)
	}
	if h.State != StatePurged {
		t.Fatalf("state = %q, want the pinned purged state", h.State)
	}

	// A filter shaping the emptiness keeps the state silent (the honest
	// answer is "no matches under the filter", not a purge claim).
	h, aerr = s.CaseHistory(context.Background(), model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100, Filter: "status==failed"})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if h.State != "" {
		t.Fatalf("filtered empty: state = %q, want none", h.State)
	}
}

// TestCaseHistoryHiddenCarrierIsNotPurged: hidden ≠ purged — when a
// surviving (hidden) run still carries the case, the empty visible
// history is view-shaped and the purged state must NOT be claimed.
func TestCaseHistoryHiddenCarrierIsNotPurged(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedHistRun(t, s, "hp", "run-a", nil, nil)
	ctx := context.Background()
	// The run survives, hidden (the deletion-hiding seam).
	if _, err := s.db.Write.ExecContext(ctx,
		`UPDATE testruns SET hidden = 1 WHERE id = 'run-a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen, last_testrun_id, runs, updated_at, updated_reason)
		 VALUES ('case-h', 'hp', 'passed', 1000, 'run-a', 1, 1000, 'finish')`); err != nil {
		t.Fatal(err)
	}

	h, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 0 {
		t.Fatalf("hidden run: want the empty visible listing, got %d", len(h.Items))
	}
	if h.State != "" {
		t.Fatalf("hidden carrier: state = %q, want none (hidden ≠ purged)", h.State)
	}
	// The maintainer view still sees the attempt (and no purged claim).
	h, aerr = s.CaseHistory(context.Background(), model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100, ShowHidden: true})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 1 || h.State != "" {
		t.Fatalf("show=hidden: %d items state=%q, want the attempt back, no state", len(h.Items), h.State)
	}
}

// TestCaseHistoryVisibilityEmptyStaysSilent (add-review-hygiene task 13,
// from the storage-tail review): a standing-filter boundary — NOT a
// hidden run — can empty a case's history for one caller. That
// emptiness is view-shaped and must never surface a page.state: the
// bounded caller gets the honest missing-case 404 (outside the boundary
// = does not exist for them, no leak), and the purge probe never fires
// for them even though the case's aggregates row exists — the carriers
// are alive, merely out of boundary. Distinct from the hidden-carrier
// test above: there the run is hidden; here everything is visible, only
// the caller's standing filter excludes it.
func TestCaseHistoryVisibilityEmptyStaysSilent(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	// run-a carries case-h but NO label.platform property → outside the
	// label.platform == im910 boundary below.
	seedHistRun(t, s, "hp", "run-a", nil, nil)
	ctx := context.Background()
	// The trap condition: an aggregates row proving attempts existed —
	// WITHOUT the boundary-aware existence check this is exactly the
	// shape that would claim "purged" (aggregates exist, no VISIBLE
	// carrier to the caller).
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen, last_testrun_id, runs, updated_at, updated_reason)
		 VALUES ('case-h', 'hp', 'passed', 1000, 'run-a', 1, 1000, 'finish')`); err != nil {
		t.Fatal(err)
	}
	withStanding(t, s, StandingPredicate{Source: "user", Predicate: "label.platform == im910"})

	// The bounded caller: the case does not exist for them — 404, never
	// an empty listing, never a purged claim (page.state is a listing
	// field; it must never materialize for a boundary-shaped emptiness).
	_, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100})
	if aerr == nil || aerr.Status != 404 {
		t.Fatalf("bounded caller: %+v — want the honest missing-case 404, no state surface", aerr)
	}

	// The same case with the boundary lifted: history back, state silent
	// (the carriers were alive all along — this is the "stays silent"
	// half: nothing anywhere claimed a purge).
	s.Standing = nil
	h, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "hp", "case-h", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(h.Items) != 1 || h.State != "" {
		t.Fatalf("unbounded: %d items state=%q — want the attempt back, no state", len(h.Items), h.State)
	}
}
