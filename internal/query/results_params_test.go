// results_params tests (openspec fix-compare-unified, opus M3's data
// dependency): the opt-in parameters field on the results list — the
// enrichment rides the ordinary listing law (filter/order/paging
// unchanged), the batched read decorates ONLY the page's rows, and
// empty/absent parameters never serialize.
package query

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// paramsSeed boots project "pr" with one run carrying three results:
// two matrix siblings with parameters, one without (parameters_json
// '[]' — the omitempty law).
func paramsSeed(t *testing.T) *Service {
	t.Helper()
	s := newReqTestService(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES ('pr', 'pr', 1)`)
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, cnt_total)
		VALUES ('run_pr1', 'pr', 'ref', 'finished', 1, 3)`)
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		 VALUES ('cse_pr', 'pr', 'sk', 'history-id', 'suite#test', 'test', 'run_pr1', 1)`)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name,
		 message, parameters_json, steps_json, is_latest, duration_ms, created_at)
		 VALUES (abs(random()), 'r_chrome', 'run_pr1', 'pr', 'cse_pr', 'f.json', 1, 'failed', 't[chrome]', 'suite#test',
		 'boom', '[{"name":"browser","value":"chrome"},{"name":"locale","value":"en"}]', '[]', 1, 9, 1)`)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name,
		 message, parameters_json, steps_json, is_latest, duration_ms, created_at)
		 VALUES (abs(random()), 'r_firefox', 'run_pr1', 'pr', 'cse_pr', 'f.json', 2, 'passed', 't[firefox]', 'suite#test',
		 '', '[{"name":"browser","value":"firefox"},{"name":"locale","value":"en"}]', '[]', 0, 5, 2)`)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name,
		 message, parameters_json, steps_json, is_latest, duration_ms, created_at)
		 VALUES (abs(random()), 'r_bare', 'run_pr1', 'pr', 'cse_pr', 'f.json', 3, 'passed', 't', 'suite#t2',
		 '', '[]', '[]', 1, 1, 3)`)
	return s
}

func TestListResultsParamsDecoratesThePage(t *testing.T) {
	s := paramsSeed(t)
	res, aerr := s.ListResultsParams(context.Background(), model.DefaultOrgID, "pr", "run_pr1", ListOpts{Limit: 50})
	if aerr != nil {
		t.Fatalf("ListResultsParams: %v", aerr.Message)
	}
	if len(res.Items) != 3 {
		t.Fatalf("items = %d, want 3", len(res.Items))
	}
	byID := map[string][]ResultParam{}
	for _, it := range res.Items {
		byID[it.ID] = it.Parameters
	}
	if got := byID["r_chrome"]; len(got) != 2 || got[0].Name != "browser" || got[0].Value != "chrome" || got[1].Name != "locale" || got[1].Value != "en" {
		t.Fatalf("r_chrome parameters = %+v, want browser=chrome locale=en", got)
	}
	if got := byID["r_firefox"]; len(got) != 2 || got[0].Value != "firefox" {
		t.Fatalf("r_firefox parameters = %+v, want browser=firefox", got)
	}
	// the '[]' result: parameters STAYS nil (omitempty — never an
	// empty array on the wire)
	if got := byID["r_bare"]; got != nil {
		t.Fatalf("r_bare parameters = %+v, want nil (the omitempty law)", got)
	}
}

func TestListResultsParamsRidesTheListingLaw(t *testing.T) {
	s := paramsSeed(t)
	// the ordinary filter grammar still applies (one sibling by name)
	res, aerr := s.ListResultsParams(context.Background(), model.DefaultOrgID, "pr", "run_pr1", ListOpts{
		Limit: 10, Filter: "status==passed",
	})
	if aerr != nil {
		t.Fatalf("ListResultsParams filtered: %v", aerr.Message)
	}
	if len(res.Items) != 2 {
		t.Fatalf("filtered items = %d, want 2 (the passed rows)", len(res.Items))
	}
	for _, it := range res.Items {
		if it.Status != "passed" {
			t.Fatalf("filter leaked: %+v", it)
		}
	}
	// the decorated page keeps each row's own truth: r_firefox carries
	// its pairs, r_bare (parameters_json '[]') stays nil — never an
	// empty array on the wire
	found := map[string]int{}
	for _, it := range res.Items {
		found[it.ID] = len(it.Parameters)
	}
	if found["r_firefox"] != 2 {
		t.Fatalf("r_firefox parameters = %d, want 2", found["r_firefox"])
	}
	if found["r_bare"] != 0 {
		t.Fatalf("r_bare parameters = %d, want 0 (the omitempty law)", found["r_bare"])
	}
	// the base listing stays untouched by the enrichment (no field on
	// the wire, same rows)
	plain, aerr := s.ListResults(context.Background(), model.DefaultOrgID, "pr", "run_pr1", ListOpts{Limit: 10})
	if aerr != nil {
		t.Fatalf("ListResults: %v", aerr.Message)
	}
	if len(plain.Items) != 3 {
		t.Fatalf("plain items = %d, want 3", len(plain.Items))
	}
}
