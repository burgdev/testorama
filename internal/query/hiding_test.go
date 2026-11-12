// Hidden-entity seam tests (openspec add-deletion-hiding): one hidden
// run/result/case vanishes from every query-plane surface — list, groups,
// facets, counts, CSV sizing, case list, case history, detail, RunVisible
// (the SSE/report gate) — and the show=hidden maintainer view brings the
// rows back with their flag block. Seeding mirrors visibility_test.go
// (straight core-table rows; the ingest path has its own file).
package query

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"testing"
	"time"
)

// hidEnv seeds two runs (one to hide), two cases, three results.
func hidEnv(t *testing.T) *Service {
	t.Helper()
	s := newReqTestService(t)
	visSeedRun(t, s, "hp", "run-a", "im910")
	visSeedRun(t, s, "hp", "run-b", "elara")
	// A second case in run-b to hide as a case.
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('case-c2', 'hp', 'sk-c2', 'full-name-hash', 'fn-c2', 'n-c2', 'run-b', 1000)`)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (abs(random()), 'res-c2', 'run-b', 'hp', 'case-c2', 'g.json', 2, 'failed', 'n-c2', 'fn-c2', 1000)`)
	return s
}

func hidListIDs(t *testing.T, s *Service, project string, o ListOpts) []string {
	t.Helper()
	res, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, project, o)
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	ids := []string{}
	for _, it := range res.Items {
		ids = append(ids, it.ID)
	}
	return ids
}

func TestHiddenRunVanishesFromQueryPlane(t *testing.T) {
	t.Parallel()
	s := hidEnv(t)
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE testruns SET hidden = 1, hidden_by = 'user:u', hidden_at = 500 WHERE id = 'run-a'`)); err != nil {
		t.Fatal(err)
	}

	// The list drops it; the total is honest.
	res, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "hp", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.Total != 1 || len(res.Items) != 1 || res.Items[0].ID != "run-b" {
		t.Fatalf("list wrong: total=%d ids=%v", res.Total, hidListIDs(t, s, "hp", ListOpts{Limit: 100}))
	}
	// Counts (export sizing) drop it.
	n, aerr := s.TestRunCount(ctx, model.DefaultOrgID, "hp", ListOpts{})
	if aerr != nil || n != 1 {
		t.Fatalf("count: %d %v", n, aerr)
	}
	// Facets drop it from the population and the histogram.
	f, aerr := s.Facets(ctx, model.DefaultOrgID, "hp", "label.platform", ListOpts{})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if f.Total != 1 {
		t.Fatalf("facet total: %d", f.Total)
	}
	for _, v := range f.Values {
		if v.Value == "im910" {
			t.Fatalf("hidden run's platform leaked into facets: %+v", f.Values)
		}
	}
	// Properties: the hidden run contributes no keys.
	props, aerr := s.Properties(ctx, model.DefaultOrgID, "hp")
	if aerr != nil {
		t.Fatal(aerr)
	}
	for _, p := range props {
		if p.Key == "label.platform" && p.TestRuns > 1 {
			t.Fatalf("hidden run counted in properties: %+v", p)
		}
	}
	// Detail 404s; RunVisible (SSE/report gate) denies.
	if _, _, aerr := s.GetTestRunDetail(ctx, model.DefaultOrgID, "hp", "run-a"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("detail: %+v", aerr)
	}
	if ok, aerr := s.RunVisible(ctx, model.DefaultOrgID, "hp", "run-a"); aerr != nil || ok {
		t.Fatalf("RunVisible: %v %v", ok, aerr)
	}
	// Suggestions never hint at hidden values.
	sugs, aerr := s.Suggest(ctx, model.DefaultOrgID, "hp", "label.platform==", nil)
	if aerr != nil {
		t.Fatal(aerr)
	}
	for _, sg := range sugs {
		if sg.Kind == "value" && sg.Value == "im910" {
			t.Fatalf("suggested hidden value: %+v", sg)
		}
	}

	// show=hidden (the maintainer view): the row returns WITH its flags.
	res, aerr = s.ListTestRuns(ctx, model.DefaultOrgID, "hp", ListOpts{Limit: 100, ShowHidden: true})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.Total != 2 || len(res.Items) != 2 {
		t.Fatalf("show=hidden list wrong: %+v", res)
	}
	found := false
	for _, it := range res.Items {
		if it.ID == "run-a" {
			found = true
			if !it.Hidden || it.HiddenBy != "user:u" || it.HiddenAt != 500 {
				t.Fatalf("flag block missing: %+v", it)
			}
		}
	}
	if !found {
		t.Fatal("hidden run missing from show=hidden view")
	}
	// Detail under the maintainer view loads.
	if d, _, aerr := s.GetTestRunDetailForView(ctx, model.DefaultOrgID, "hp", "run-a", true); aerr != nil || d.ID != "run-a" {
		t.Fatalf("detail show=hidden: %+v", aerr)
	}
}

func TestHiddenResultVanishesFromSurfaces(t *testing.T) {
	t.Parallel()
	s := hidEnv(t)
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE test_results SET hidden = 1, hidden_at = 500 WHERE id = 'res-c2'`)); err != nil {
		t.Fatal(err)
	}

	// The results list drops it (and the total with it).
	res, aerr := s.ListResults(ctx, model.DefaultOrgID, "hp", "run-b", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.Total != 1 || len(res.Items) != 1 || res.Items[0].ID != "res-run-b" {
		t.Fatalf("results list wrong: %+v", res)
	}
	// show=hidden brings it back flagged.
	res, aerr = s.ListResults(ctx, model.DefaultOrgID, "hp", "run-b", ListOpts{Limit: 100, ShowHidden: true})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.Total != 2 {
		t.Fatalf("show=hidden results total: %d", res.Total)
	}
	// Case history of the hidden result's case drops it.
	h, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "hp", "case-c2", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if h.Total != 0 || len(h.Items) != 0 {
		t.Fatalf("case history leaked hidden result: %+v", h)
	}
	// The tree drops it.
	tree, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "hp", "run-b", TreeOpts{GroupBy: "suite"})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if tree.Results != 1 {
		t.Fatalf("tree total: %d", tree.Results)
	}
}

func TestHiddenRunHidesItsResultsAndCaseStats(t *testing.T) {
	t.Parallel()
	s := hidEnv(t)
	ctx := context.Background()
	// Hide run-b entirely: its results (res-run-b, res-c2) drop from the
	// case history even though the RESULTS carry no flag of their own.
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE testruns SET hidden = 1, hidden_at = 500 WHERE id = 'run-b'`)); err != nil {
		t.Fatal(err)
	}
	h, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "hp", "case-run-b", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if h.Total != 0 {
		t.Fatalf("hidden run's results leaked into history: %d", h.Total)
	}
	// The case stays listed (visible through run-a? no — distinct cases
	// here; case-run-b is invisible as a case of a hidden run only under
	// a standing boundary. Without a boundary the case row itself lists.)
}

func TestHiddenCaseVanishesFromCaseList(t *testing.T) {
	t.Parallel()
	s := hidEnv(t)
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE test_cases SET hidden = 1, hidden_at = 500 WHERE id = 'case-c2'`)); err != nil {
		t.Fatal(err)
	}
	res, aerr := s.ListCases(ctx, model.DefaultOrgID, "hp", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.Total != 2 || len(res.Items) != 2 {
		t.Fatalf("case list wrong: %+v", res)
	}
	for _, it := range res.Items {
		if it.ID == "case-c2" {
			t.Fatal("hidden case listed")
		}
	}
	// History of the hidden case is the honest 404.
	if _, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "hp", "case-c2", ListOpts{}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("hidden case history: %+v", aerr)
	}
	// show=hidden restores.
	res, aerr = s.ListCases(ctx, model.DefaultOrgID, "hp", ListOpts{Limit: 100, ShowHidden: true})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.Total != 3 {
		t.Fatalf("show=hidden cases total: %d", res.Total)
	}
	for _, it := range res.Items {
		if it.ID == "case-c2" && !it.Hidden {
			t.Fatal("hidden flag missing on case item")
		}
	}
}

// TestStaleAfterDays pins the removed-tests facet: a case whose
// maintained last_seen predates the project window reads stale; the
// setting drives the window (default 30) and 0 disables it.
func TestStaleAfterDays(t *testing.T) {
	t.Parallel()
	s := hidEnv(t)
	ctx := context.Background()
	// run-a's case: last seen long ago (created_at 1000, the seeded
	// aggregate mirrors it). run-b's case: fresh.
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen, runs, updated_at, updated_reason)
		VALUES ('case-run-b', 'hp', 'failed', 1, 2, 1, 'ingest')`)
	fresh := nowMs() + 1
	must(`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen, runs, updated_at, updated_reason)
		VALUES ('case-c2', 'hp', 'failed', ?, 1, 1, 'ingest')`, fresh)

	res, aerr := s.ListCases(ctx, model.DefaultOrgID, "hp", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	byID := map[string]CaseItem{}
	for _, it := range res.Items {
		byID[it.ID] = it
	}
	if !byID["case-run-b"].Stale {
		t.Fatal("old case not marked stale")
	}
	if byID["case-c2"].Stale {
		t.Fatal("fresh case marked stale")
	}

	// A narrower window flips the fresh case stale too.
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by)
		 VALUES ('hp', 'stale_after_days', '0', 1, 'test')`)); err != nil {
		t.Fatal(err)
	}
	if days := s.StaleAfterDays(ctx, model.DefaultOrgID, "hp"); days != 0 {
		t.Fatalf("setting not honored: %d", days)
	}
	res, aerr = s.ListCases(ctx, model.DefaultOrgID, "hp", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatal(aerr)
	}
	for _, it := range res.Items {
		if it.Stale {
			t.Fatal("stale facet not disabled by 0")
		}
	}
}

func nowMs() int64 { return time.Now().UnixMilli() }
