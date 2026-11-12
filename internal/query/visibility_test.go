// Standing-filter visibility tests (openspec add-user-management slice
// 3): boundary composition ((groups OR) AND (user)), enforcement at the
// WHERE seam across the read surfaces, crafted-RSQL escape attempts, the
// bypass pass-through, and fail-closed behavior for broken boundaries.
// Saved-filter scoping (slice 4) is pinned here too: the three scopes'
// read visibility, the write enforcement per role, per-viewer favorites.
package query

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// visSeedRun inserts one finished testRun with a label.platform property
// and one passing result/case, straight into the core tables (the read
// plane is what the boundary governs — the ingest path is not under
// test here).
func visSeedRun(t *testing.T, s *Service, project, id, platform string) {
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
	if platform != "" {
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', ?, 'file')`, id, platform)
	}
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1000)`, "case-"+id, project, "sk-"+id, "fn-"+id, "n-"+id, id)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'passed', ?, ?, 1000)`, "res-"+id, id, project, "case-"+id, "n-"+id, "fn-"+id)
}

// withStanding installs a boundary resolver returning one composed
// visibility for the given predicates.
func withStanding(t *testing.T, s *Service, preds ...StandingPredicate) {
	t.Helper()
	s.Standing = func(ctx context.Context, project string) (*Visibility, error) {
		return NewVisibility(preds)
	}
}

func visListIDs(t *testing.T, s *Service, project, filter string) []string {
	t.Helper()
	res, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, project, ListOpts{Filter: filter, Limit: 100})
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	ids := []string{}
	for _, it := range res.Items {
		ids = append(ids, it.ID)
	}
	return ids
}

func TestVisibilityComposition(t *testing.T) {
	t.Parallel()
	// No predicates: inactive.
	v, err := NewVisibility(nil)
	if err != nil || v.Active() {
		t.Fatalf("empty boundary must be inactive: %v %v", v, err)
	}
	// User-only predicate.
	v, err = NewVisibility([]StandingPredicate{{Source: "user", Predicate: "lifecycle == finished"}})
	if err != nil || !v.Active() {
		t.Fatalf("user-only: %v %v", v, err)
	}
	// Two groups + user: (g1 OR g2) AND user.
	v, err = NewVisibility([]StandingPredicate{
		{Source: "group:g1", Predicate: "label.platform == im910"},
		{Source: "group:g2", Predicate: "label.platform == elara"},
		{Source: "user", Predicate: "lifecycle == finished"},
	})
	if err != nil || !v.Active() {
		t.Fatalf("composed: %v %v", v, err)
	}
	sqlStr, args, cerr := v.RunWhere()
	if cerr != nil {
		t.Fatalf("compile: %v", cerr)
	}
	if !strings.Contains(sqlStr, " OR ") || !strings.Contains(sqlStr, " AND ") {
		t.Fatalf("composition shape: %s", sqlStr)
	}
	if len(args) != 5 {
		t.Fatalf("args: %v", args) // 2 property args per group predicate + 1 vocab arg
	}
	// Empty predicates are skipped; a group row may carry a role only.
	v, err = NewVisibility([]StandingPredicate{{Source: "group:g1", Predicate: ""}})
	if err != nil || v.Active() {
		t.Fatalf("empty predicate skipped: %v %v", v, err)
	}
	// A predicate that does not parse fails closed at composition.
	if _, err = NewVisibility([]StandingPredicate{{Source: "group:g1", Predicate: "not rsql !!!"}}); err == nil {
		t.Fatal("invalid predicate accepted")
	}
}

func TestStandingFilterListSeam(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "proj", "run-im910", "im910")
	visSeedRun(t, s, "proj", "run-elara", "elara")
	visSeedRun(t, s, "proj", "run-bare", "")

	// Single group boundary: only im910 runs.
	withStanding(t, s, StandingPredicate{Source: "group:im910", Predicate: "label.platform == im910"})
	if got := visListIDs(t, s, "proj", ""); len(got) != 1 || got[0] != "run-im910" {
		t.Fatalf("single group: %v", got)
	}
	// Explicit query ANDs on top (narrowing is fine).
	if got := visListIDs(t, s, "proj", "lifecycle == finished"); len(got) != 1 {
		t.Fatalf("narrowing: %v", got)
	}
	// Crafted RSQL cannot WIDEN: a contradicting filter yields nothing,
	// an OR against the boundary stays bounded.
	if got := visListIDs(t, s, "proj", "label.platform == elara"); len(got) != 0 {
		t.Fatalf("contradiction escaped: %v", got)
	}
	if got := visListIDs(t, s, "proj", "label.platform != im910"); len(got) != 0 {
		t.Fatalf("negation escaped (inner-join property semantics): %v", got)
	}
	if got := visListIDs(t, s, "proj", "verdict == passed, label.platform == elara"); len(got) != 1 || got[0] != "run-im910" {
		t.Fatalf("top-level OR escaped: %v", got)
	}

	// Two groups: the UNION (im910 OR elara).
	withStanding(t, s,
		StandingPredicate{Source: "group:im910", Predicate: "label.platform == im910"},
		StandingPredicate{Source: "group:elara", Predicate: "label.platform == elara"})
	got := visListIDs(t, s, "proj", "")
	if len(got) != 2 {
		t.Fatalf("union: %v", got)
	}
	// User predicate ANDs on top of the union: platform elara + finished.
	withStanding(t, s,
		StandingPredicate{Source: "group:im910", Predicate: "label.platform == im910"},
		StandingPredicate{Source: "group:elara", Predicate: "label.platform == elara"},
		StandingPredicate{Source: "user", Predicate: "label.platform == elara"})
	if got = visListIDs(t, s, "proj", ""); len(got) != 1 || got[0] != "run-elara" {
		t.Fatalf("user AND: %v", got)
	}

	// No boundary resolver: unrestricted (hand-built default).
	s.Standing = nil
	if got = visListIDs(t, s, "proj", ""); len(got) != 3 {
		t.Fatalf("unrestricted: %v", got)
	}
	// Resolver answering nil (bypass roles / non-user principals).
	s.Standing = func(ctx context.Context, project string) (*Visibility, error) { return nil, nil }
	if got = visListIDs(t, s, "proj", ""); len(got) != 3 {
		t.Fatalf("bypass: %v", got)
	}
}

func TestStandingFilterSurfaces(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "proj", "run-im910", "im910")
	visSeedRun(t, s, "proj", "run-elara", "elara")
	withStanding(t, s, StandingPredicate{Source: "group:im910", Predicate: "label.platform == im910"})
	ctx := context.Background()

	// Detail: invisible run = the same 404 as a missing one.
	if _, _, aerr := s.GetTestRunDetail(ctx, model.DefaultOrgID, "proj", "run-elara"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("invisible detail: %v", aerr)
	}
	if _, _, aerr := s.GetTestRunDetail(ctx, model.DefaultOrgID, "proj", "run-im910"); aerr != nil {
		t.Fatalf("visible detail: %v", aerr)
	}
	// RunVisible: the run-keyed check (viewer gate + SSE).
	if ok, aerr := s.RunVisible(ctx, model.DefaultOrgID, "proj", "run-im910"); !ok || aerr != nil {
		t.Fatalf("runvisible im910: %v %v", ok, aerr)
	}
	if ok, _ := s.RunVisible(ctx, model.DefaultOrgID, "proj", "run-elara"); ok {
		t.Fatal("runvisible elara: boundary bypassed")
	}
	if ok, _ := s.RunVisible(ctx, model.DefaultOrgID, "proj", "no-such-run"); ok {
		t.Fatal("runvisible missing: must be false (no oracle)")
	}
	// Results list + count: invisible run 404s like the detail.
	if _, aerr := s.ListResults(ctx, model.DefaultOrgID, "proj", "run-elara", ListOpts{}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("invisible results: %v", aerr)
	}
	if _, aerr := s.ResultCount(ctx, model.DefaultOrgID, "proj", "run-elara", ListOpts{}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("invisible result count: %v", aerr)
	}
	if _, aerr := s.ListResults(ctx, model.DefaultOrgID, "proj", "run-im910", ListOpts{}); aerr != nil {
		t.Fatalf("visible results: %v", aerr)
	}
	// Tree: invisible run 404s.
	if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "proj", "run-elara", TreeOpts{GroupBy: "suite"}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("invisible tree: %v", aerr)
	}
	if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "proj", "run-im910", TreeOpts{GroupBy: "suite"}); aerr != nil {
		t.Fatalf("visible tree: %v", aerr)
	}
	// Cases: only cases appearing in visible runs.
	cases, aerr := s.ListCases(ctx, model.DefaultOrgID, "proj", ListOpts{Limit: 50})
	if aerr != nil {
		t.Fatalf("cases: %v", aerr)
	}
	if len(cases.Items) != 1 || cases.Items[0].ID != "case-run-im910" {
		t.Fatalf("cases visible set: %+v", cases.Items)
	}
	if n, aerr := s.CaseCount(ctx, model.DefaultOrgID, "proj", ListOpts{}); aerr != nil || n != 1 {
		t.Fatalf("case count: %d %v", n, aerr)
	}
	// History: case outside the boundary = 404; inside = its visible rows.
	if _, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "proj", "case-run-elara", ListOpts{}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("invisible case history: %v", aerr)
	}
	hist, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "proj", "case-run-im910", ListOpts{Limit: 50})
	if aerr != nil || len(hist.Items) != 1 {
		t.Fatalf("visible history: %v %v", hist, aerr)
	}
	// Facets + properties reflect the boundary.
	f, aerr := s.Facets(ctx, model.DefaultOrgID, "proj", "label.platform", ListOpts{})
	if aerr != nil || f.Total != 1 {
		t.Fatalf("facets: %v %v", f, aerr)
	}
	props, aerr := s.Properties(ctx, model.DefaultOrgID, "proj")
	if aerr != nil || len(props) != 1 || props[0].TestRuns != 1 {
		t.Fatalf("properties: %v %v", props, aerr)
	}
	// CSV export + count.
	if n, aerr := s.TestRunCount(ctx, model.DefaultOrgID, "proj", ListOpts{}); aerr != nil || n != 1 {
		t.Fatalf("export count: %d %v", n, aerr)
	}
	var sb strings.Builder
	if n, aerr := s.WriteTestRunsCSV(ctx, &sb, model.DefaultOrgID, "proj", ListOpts{}); aerr != nil || n != 1 {
		t.Fatalf("csv: %d %v", n, aerr)
	}
	// Suggestions: value histogram bounded; standing predicates surface
	// in KEY position (the boundary is visible, read-only).
	sugs, aerr := s.Suggest(ctx, model.DefaultOrgID, "proj", "label.platform==", nil)
	if aerr != nil {
		t.Fatalf("suggest: %v", aerr)
	}
	sawValue := false
	for _, sg := range sugs {
		if sg.Kind == "value" && sg.Value == "elara" {
			t.Fatal("value suggestion leaked past the boundary")
		}
		if sg.Kind == "value" && sg.Value == "im910" {
			sawValue = true
		}
	}
	if !sawValue {
		t.Fatalf("value suggestions: %+v", sugs)
	}
	keys, aerr := s.Suggest(ctx, model.DefaultOrgID, "proj", "", nil)
	if aerr != nil {
		t.Fatalf("suggest keys: %v", aerr)
	}
	sawStanding := false
	for _, sg := range keys {
		if sg.Kind == "standing-filter" {
			sawStanding = true
			if sg.Value != "label.platform == im910" {
				t.Fatalf("standing surfacing: %+v", sg)
			}
		}
	}
	if !sawStanding {
		t.Fatalf("standing predicates not surfaced: %+v", keys)
	}
	// The envelope hint.
	if active, aerr := s.VisibilityActive(ctx, model.DefaultOrgID, "proj"); !active || aerr != nil {
		t.Fatalf("hint: %v %v", active, aerr)
	}
}

func TestStandingFilterFailClosed(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "proj", "run-1", "im910")
	ctx := context.Background()

	// Resolution error: reads refuse with the named error.
	s.Standing = func(ctx context.Context, project string) (*Visibility, error) {
		return nil, errors.New("store down")
	}
	if _, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{}); aerr == nil || aerr.Code != "visibility-unavailable" {
		t.Fatalf("resolver error: %v", aerr)
	}
	// A stored predicate that parses but does not COMPILE (write-time
	// validation should prevent it; enforcement refuses regardless).
	s.Standing = func(ctx context.Context, project string) (*Visibility, error) {
		return NewVisibility([]StandingPredicate{{Source: "user", Predicate: "lifecycle == bogus"}})
	}
	if _, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{}); aerr == nil || aerr.Code != "visibility-invalid" {
		t.Fatalf("invalid predicate: %v", aerr)
	}
	if _, _, aerr := s.GetTestRunDetail(ctx, model.DefaultOrgID, "proj", "run-1"); aerr == nil || aerr.Code != "visibility-invalid" {
		t.Fatalf("invalid predicate detail: %v", aerr)
	}
}

// --- saved-filter scoping (slice 4) ---------------------------------------------

func seedScopeGroups(t *testing.T, s *Service) (groupA, groupB string) {
	t.Helper()
	ctx := context.Background()
	for _, id := range []string{"grp-a", "grp-b"} {
		if _, err := s.db.Write.ExecContext(ctx,
			`INSERT INTO groups (id, name, created_at) VALUES (?, ?, 1)`, id, id); err != nil {
			t.Fatal(err)
		}
	}
	return "grp-a", "grp-b"
}

func TestSavedFilterScopes(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedScopeGroups(t, s)
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`); err != nil {
		t.Fatal(err)
	}

	editor := &FilterViewer{Actor: "user:editor", Groups: []string{"grp-a"}}
	member := &FilterViewer{Actor: "user:member", Groups: []string{"grp-a", "grp-b"}}
	outsider := &FilterViewer{Actor: "user:other", Groups: nil}
	maintainer := &FilterViewer{Actor: "user:maint", SharedWrite: true}
	admin := &FilterViewer{Actor: "user:root", Admin: true}

	// Editor saves personal by default and by name.
	p1, aerr := s.CreateFilter(ctx, model.DefaultOrgID, "proj", "mine", "lifecycle == finished", "", false, "", 0, "", "", editor)
	if aerr != nil {
		t.Fatalf("personal save: %v", aerr)
	}
	if p1.Scope != FilterScopePersonal || p1.Owner != "user:editor" {
		t.Fatalf("personal shape: %+v", p1)
	}
	// Editor CANNOT save group/project scope: 403, not a silent downgrade.
	if _, aerr = s.CreateFilter(ctx, model.DefaultOrgID, "proj", "shared", "lifecycle == finished", "", false, "", 0, FilterScopeProject, "", editor); aerr == nil || aerr.Status != 403 {
		t.Fatalf("editor project save: %v", aerr)
	}
	if _, aerr = s.CreateFilter(ctx, model.DefaultOrgID, "proj", "shared", "lifecycle == finished", "", false, "", 0, FilterScopeGroup, "grp-a", editor); aerr == nil || aerr.Status != 403 {
		t.Fatalf("editor group save: %v", aerr)
	}
	// Maintainer saves shared scopes.
	shared, aerr := s.CreateFilter(ctx, model.DefaultOrgID, "proj", "everyone", "lifecycle == finished", "", false, "", 0, FilterScopeProject, "", maintainer)
	if aerr != nil {
		t.Fatalf("maintainer project save: %v", aerr)
	}
	grouped, aerr := s.CreateFilter(ctx, model.DefaultOrgID, "proj", "crew", "lifecycle == finished", "", false, "", 0, FilterScopeGroup, "grp-a", maintainer)
	if aerr != nil {
		t.Fatalf("maintainer group save: %v", aerr)
	}
	// Group scope must name an existing group (404) and requires groupId (400).
	if _, aerr = s.CreateFilter(ctx, model.DefaultOrgID, "proj", "x", "lifecycle == finished", "", false, "", 0, FilterScopeGroup, "nope", maintainer); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown group: %v", aerr)
	}
	if _, aerr = s.CreateFilter(ctx, model.DefaultOrgID, "proj", "x", "lifecycle == finished", "", false, "", 0, FilterScopeGroup, "", maintainer); aerr == nil || aerr.Status != 400 {
		t.Fatalf("group without id: %v", aerr)
	}

	// Read visibility per scope.
	see := func(fv *FilterViewer) map[string]string {
		out := map[string]string{}
		for _, f := range s.listFiltersSync(ctx, model.DefaultOrgID, "proj", fv) {
			out[f.Name] = f.Scope
		}
		return out
	}
	if got := see(editor); got["mine"] != "personal" || got["everyone"] != "project" || got["crew"] != "group" {
		t.Fatalf("editor sees: %v", got) // group member + project member
	}
	if got := see(member); len(got) != 2 || got["crew"] != "group" || got["everyone"] != "project" {
		t.Fatalf("member sees (shared plane only, never the editor's personal): %v", got)
	}
	if got := see(outsider); got["mine"] != "" || got["crew"] != "" || got["everyone"] != "project" {
		t.Fatalf("outsider sees: %v", got) // project scope only
	}
	if got := see(admin); len(got) != 3 {
		t.Fatalf("admin sees: %v", got) // all three incl. the editor's personal (management view)
	}
	// Group-B-only member does not see the grp-A filter.
	bOnly := &FilterViewer{Actor: "user:b", Groups: []string{"grp-b"}}
	if got := see(bOnly); got["crew"] != "" {
		t.Fatalf("foreign group member sees: %v", got)
	}
	// GetFilter: invisible = 404.
	if _, aerr = s.GetFilter(ctx, model.DefaultOrgID, "proj", p1.ID, outsider); aerr == nil || aerr.Status != 404 {
		t.Fatalf("invisible get: %v", aerr)
	}

	// Edits: owner edits personal; others 404 (invisible) / 403 (visible,
	// not theirs); shared edits are maintainer+.
	newName := "mine2"
	if _, aerr = s.UpdateFilter(ctx, model.DefaultOrgID, "proj", p1.ID, &newName, nil, nil, nil, nil, nil, nil, nil, editor); aerr != nil {
		t.Fatalf("owner edit: %v", aerr)
	}
	// A maintainer cannot even SEE another user's personal filter
	// (owner-only reads) — the honest 404, not a 403 oracle.
	if _, aerr = s.UpdateFilter(ctx, model.DefaultOrgID, "proj", p1.ID, &newName, nil, nil, nil, nil, nil, nil, nil, maintainer); aerr == nil || aerr.Status != 404 {
		t.Fatalf("maintainer edits foreign personal: %v", aerr)
	}
	if _, aerr = s.UpdateFilter(ctx, model.DefaultOrgID, "proj", grouped.ID, &newName, nil, nil, nil, nil, nil, nil, nil, editor); aerr == nil || aerr.Status != 403 {
		t.Fatalf("member edits group filter: %v", aerr)
	}
	if _, aerr = s.UpdateFilter(ctx, model.DefaultOrgID, "proj", shared.ID, &newName, nil, nil, nil, nil, nil, nil, nil, editor); aerr == nil || aerr.Status != 403 {
		t.Fatalf("editor edits project filter: %v", aerr)
	}
	if _, aerr = s.UpdateFilter(ctx, model.DefaultOrgID, "proj", shared.ID, &newName, nil, nil, nil, nil, nil, nil, nil, maintainer); aerr != nil {
		t.Fatalf("maintainer edits project filter: %v", aerr)
	}

	// Favorites are per-viewer: a member favorites the shared filter —
	// only THEIR flag flips.
	fav := true
	if _, aerr = s.UpdateFilter(ctx, model.DefaultOrgID, "proj", shared.ID, nil, nil, nil, &fav, nil, nil, nil, nil, member); aerr != nil {
		t.Fatalf("member favorites shared: %v", aerr)
	}
	if f, _ := s.GetFilter(ctx, model.DefaultOrgID, "proj", shared.ID, member); !f.Favorite {
		t.Fatal("member favorite not stored")
	}
	if f, _ := s.GetFilter(ctx, model.DefaultOrgID, "proj", shared.ID, editor); f.Favorite {
		t.Fatal("favorite leaked across viewers")
	}
	// Un-favorite.
	unfav := false
	if _, aerr = s.UpdateFilter(ctx, model.DefaultOrgID, "proj", shared.ID, nil, nil, nil, &unfav, nil, nil, nil, nil, member); aerr != nil {
		t.Fatalf("unfavorite: %v", aerr)
	}
	if f, _ := s.GetFilter(ctx, model.DefaultOrgID, "proj", shared.ID, member); f.Favorite {
		t.Fatal("unfavorite failed")
	}

	// Delete: personal owner yes; foreign personal 404/403; shared
	// maintainer+.
	if aerr = s.DeleteFilter(ctx, model.DefaultOrgID, "proj", p1.ID, editor); aerr != nil {
		t.Fatalf("owner delete: %v", aerr)
	}
	if aerr = s.DeleteFilter(ctx, model.DefaultOrgID, "proj", grouped.ID, editor); aerr == nil || aerr.Status != 403 {
		t.Fatalf("member deletes group filter: %v", aerr)
	}
	if aerr = s.DeleteFilter(ctx, model.DefaultOrgID, "proj", grouped.ID, maintainer); aerr != nil {
		t.Fatalf("maintainer deletes group filter: %v", aerr)
	}
}

func TestLegacySavedFiltersStayProjectScoped(t *testing.T) {
	t.Parallel()
	// Rows predating the scoping migration (scope column default) keep
	// their behavior: everyone in the project sees them.
	s := newReqTestService(t)
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO saved_filters (id, project_id, name, filter, favorite, group_name, group_order, created_at, updated_at)
		 VALUES ('legacy', 'proj', 'old', 'lifecycle == finished', 1, '', 0, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	for _, fv := range []*FilterViewer{
		nil,
		{Actor: "user:x"},
		{Actor: "user:y", Groups: []string{"grp-a"}},
	} {
		f, aerr := s.GetFilter(ctx, model.DefaultOrgID, "proj", "legacy", fv)
		if aerr != nil || f.Scope != FilterScopeProject {
			t.Fatalf("legacy visibility for %v: %v %+v", fv, aerr, f)
		}
	}
}

func TestVisibilityCaseSurfaceSQL(t *testing.T) {
	t.Parallel()
	// The cases fragment compiles the boundary INSIDE the visible-runs
	// subquery (project binds ahead of the predicate args).
	v, err := NewVisibility([]StandingPredicate{{Source: "group:g", Predicate: "label.platform == im910"}})
	if err != nil {
		t.Fatal(err)
	}
	frag, args, aerr := visCaseFragment(v, "proj")
	if aerr != nil || frag == "" {
		t.Fatalf("fragment: %q %v", frag, aerr)
	}
	if !strings.Contains(frag, "c.id IN (SELECT r.case_id FROM test_results r JOIN testruns l") {
		t.Fatalf("shape: %s", frag)
	}
	if len(args) != 3 || args[0] != "proj" || args[1] != "label.platform" || args[2] != "im910" {
		t.Fatalf("args: %v", args)
	}
	var _ = fmt.Sprint
}

// TestStandingFilterRequirements (slice 3, review fix): the requirements
// surface's case-derived values ride the boundary — coverage counts,
// the detail's linked-case list, the matrix run columns and the link
// writes (an invisible case is the SAME refusal as a missing one, so
// the write path is not an existence oracle).
func TestStandingFilterRequirements(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "proj", "run-im910", "im910") // case-run-im910
	visSeedRun(t, s, "proj", "run-elara", "elara") // case-run-elara
	ctx := context.Background()
	aggr := func(caseID, status string) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen) VALUES (?, 'proj', ?, 1000)`),
			caseID, status); err != nil {
			t.Fatalf("aggregate %s: %v", caseID, err)
		}
	}
	aggr("case-run-im910", "passed")
	aggr("case-run-elara", "passed")
	mkReq := func(key string) string {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO requirements (id, project_id, key, title, status, source, created_at, updated_at, updated_by)
			 VALUES (?, 'proj', ?, 't', 'active', 'manual', 1, 1, 'tester')`), "req-"+key, key); err != nil {
			t.Fatal(err)
		}
		return "req-" + key
	}
	reqID := mkReq("REQ-1")
	link := func(caseID string) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO requirement_links (requirement_id, case_id, project_id, source, created_at, created_by)
			 VALUES (?, ?, 'proj', 'manual', 1, 'tester')`), reqID, caseID); err != nil {
			t.Fatal(err)
		}
	}
	link("case-run-im910")
	link("case-run-elara")

	// Unrestricted: both cases count.
	items, _, aerr := s.ListRequirements(ctx, model.DefaultOrgID, "proj", ListOpts{})
	if aerr != nil || len(items) != 1 || items[0].Cases != 2 {
		t.Fatalf("unrestricted list: %v %v", items, aerr)
	}

	// Boundary: coverage counts visible cases only; filtering on cases
	// and coverage uses the gated subqueries.
	withStanding(t, s, StandingPredicate{Source: "group:im910", Predicate: "label.platform == im910"})
	items, _, aerr = s.ListRequirements(ctx, model.DefaultOrgID, "proj", ListOpts{})
	if aerr != nil || len(items) != 1 || items[0].Cases != 1 || items[0].Passed != 1 {
		t.Fatalf("bounded list: %+v %v", items, aerr)
	}
	items, _, aerr = s.ListRequirements(ctx, model.DefaultOrgID, "proj", ListOpts{Filter: "cases == 2"})
	if aerr != nil || len(items) != 0 {
		t.Fatalf("cases filter must use the gated count: %+v %v", items, aerr)
	}
	items, _, aerr = s.ListRequirements(ctx, model.DefaultOrgID, "proj", ListOpts{Filter: "cases == 1"})
	if aerr != nil || len(items) != 1 {
		t.Fatalf("gated cases filter: %+v %v", items, aerr)
	}
	// Detail: the invisible linked case is absent.
	det, aerr := s.GetRequirement(ctx, model.DefaultOrgID, "proj", "REQ-1")
	if aerr != nil || len(det.Cases) != 1 || det.Cases[0].CaseID != "case-run-im910" {
		t.Fatalf("bounded detail: %+v %v", det, aerr)
	}
	// Matrix: run columns ride the boundary.
	m, aerr := s.RequirementMatrix(ctx, model.DefaultOrgID, "proj", ListOpts{})
	if aerr != nil {
		t.Fatalf("matrix: %v", aerr)
	}
	if len(m.Runs) != 1 || m.Runs[0].ID != "run-im910" {
		t.Fatalf("matrix runs: %+v", m.Runs)
	}
	// CSV pre-count rides the same gating (no error, one row).
	n, aerr := s.RequirementCount(ctx, model.DefaultOrgID, "proj", ListOpts{Filter: "cases == 1"})
	if aerr != nil || n != 1 {
		t.Fatalf("count: %d %v", n, aerr)
	}

	// Write oracle closed: an invisible case id is the SAME case-not-found
	// as a missing one.
	if _, aerr = s.AddRequirementLinks(ctx, model.DefaultOrgID, "proj", "REQ-1", "tester", []string{"case-run-elara"}, "manual"); aerr == nil || aerr.Code != "case-not-found" {
		t.Fatalf("invisible link write: %v", aerr)
	}
	if _, aerr = s.AddRequirementLinks(ctx, model.DefaultOrgID, "proj", "REQ-1", "tester", []string{"case-missing"}, "manual"); aerr == nil || aerr.Code != "case-not-found" {
		t.Fatalf("missing link write: %v", aerr)
	}
	// The unlink path mirrors it (invisible = the link's 404).
	if aerr = s.RemoveRequirementLink(ctx, model.DefaultOrgID, "proj", "REQ-1", "case-run-elara", "manual", "tester"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("invisible unlink: %v", aerr)
	}
	// A VISIBLE case still links.
	if linked, aerr := s.AddRequirementLinks(ctx, model.DefaultOrgID, "proj", "REQ-1", "tester", []string{"case-run-im910"}, "manual"); aerr != nil || len(linked) != 0 {
		t.Fatalf("visible idempotent link: %v %v", linked, aerr) // pair exists → no new claim
	}
}

// TestStandingFailureCodes (review fix): a stored predicate that no
// longer PARSES refuses with visibility-invalid (a maintainer must fix
// the assignment); a store failure refuses with visibility-unavailable.
func TestStandingFailureCodes(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "proj", "run-1", "im910")
	ctx := context.Background()
	s.Standing = func(context.Context, string) (*Visibility, error) {
		return nil, ErrStandingParse
	}
	if _, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{}); aerr == nil || aerr.Code != "visibility-invalid" {
		t.Fatalf("parse failure code: %v", aerr)
	}
	s.Standing = func(context.Context, string) (*Visibility, error) {
		return nil, errors.New("store down")
	}
	if _, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{}); aerr == nil || aerr.Code != "visibility-unavailable" {
		t.Fatalf("store failure code: %v", aerr)
	}
	// The composed path (a real unparsable stored predicate) hits the
	// same class through NewVisibility's wrapped sentinel.
	if _, err := NewVisibility([]StandingPredicate{{Source: "user", Predicate: "not rsql !!!"}}); !errors.Is(err, ErrStandingParse) {
		t.Fatalf("sentinel not wrapped: %v", err)
	}
}
