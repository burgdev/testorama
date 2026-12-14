// Virtual-project seam tests (openspec add-virtual-projects slice 1):
// the store's validation (virtual-of-virtual, unknown members, bad
// predicates), the WHERE-seam expansion (member union + predicate), the
// per-member standing composition (bounded member ANDs its boundary,
// unbounded member stays bare, excluded member contributes nothing, the
// both-groups OR union), run-keyed entry points through a virtual id,
// and the fail-closed surfaces (zero-member 1=0, RunBoundary refusal).
package query

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"errors"
	"sort"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// withVirtual installs a virtual resolver serving one scope (nil for
// every other id — real projects).
func withVirtual(t *testing.T, s *Service, vp *VirtualScope) {
	t.Helper()
	s.Virtual = func(ctx context.Context, org, project string) (*VirtualScope, error) {
		if vp != nil && project == vp.ID {
			return vp, nil
		}
		return nil, nil
	}
}

func vis(t *testing.T, preds ...StandingPredicate) *Visibility {
	t.Helper()
	v, err := NewVisibility(preds)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func vpScope(id string, members ...VirtualMember) *VirtualScope {
	return &VirtualScope{ID: id, Name: "v-" + id, Members: members}
}

func vListIDs(t *testing.T, s *Service, project, filter string) []string {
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

func wantIDs(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("ids = %v, want %v", got, want)
	}
}

// TestVirtualStoreValidation pins the write-time refusals.
func TestVirtualStoreValidation(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	ctx := context.Background()
	vs := NewVirtualStore(s.db)
	seed := func(id string) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx,
			s.db.Rebind(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`), id, id); err != nil {
			t.Fatal(err)
		}
	}
	seed("alpha")
	seed("beta")

	// Happy path: create → get → update → delete round-trip.
	vp, err := vs.Create(ctx, model.DefaultOrgID, "Combined", []string{"alpha", "beta"}, "label.platform==web", 3, "admin")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !strings.HasPrefix(vp.ID, "pro_") || len(vp.ID) != 30 {
		t.Fatalf("id %q lacks the pro_ grammar shape (add-orgs-tenancy rule 6)", vp.ID)
	}
	got, err := vs.Get(ctx, model.DefaultOrgID, vp.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "Combined" || got.Predicate != "label.platform==web" ||
		strings.Join(got.Members, ",") != "alpha,beta" || got.Position != 3 {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
	name := "Renamed"
	if _, err = vs.Update(ctx, model.DefaultOrgID, vp.ID, &name, []string{"beta"}, nil, nil, "admin"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if got, _ = vs.Get(ctx, model.DefaultOrgID, vp.ID); strings.Join(got.Members, ",") != "beta" || got.Name != "Renamed" {
		t.Fatalf("update mismatch: %+v", got)
	}
	if ok, err := vs.Delete(ctx, model.DefaultOrgID, vp.ID); err != nil || !ok {
		t.Fatalf("delete: %v %v", ok, err)
	}

	// Virtual-of-virtual refuses (the cycle guard).
	first, err := vs.Create(ctx, model.DefaultOrgID, "First", []string{"alpha"}, "", 0, "admin")
	if err != nil {
		t.Fatal(err)
	}
	_, err = vs.Create(ctx, model.DefaultOrgID, "Nested", []string{first.ID}, "", 0, "admin")
	var ae *ingest.APIError
	if !errors.As(err, &ae) || ae.Status != 400 || !strings.Contains(ae.Message, "virtual-of-virtual") {
		t.Fatalf("virtual-of-virtual: %v", err)
	}

	// Unknown member refuses.
	if _, err = vs.Create(ctx, model.DefaultOrgID, "Ghost", []string{"nope"}, "", 0, "admin"); !errors.As(err, &ae) || ae.Status != 400 {
		t.Fatalf("unknown member: %v", err)
	}

	// Duplicate members are DEDUPLICATED preserving first-seen order
	// (the spec's law — both write shapes: create and update).
	vpDup, err := vs.Create(ctx, model.DefaultOrgID, "Dup", []string{"alpha", "beta", "alpha"}, "", 0, "admin")
	if err != nil {
		t.Fatalf("create with duplicates: %v", err)
	}
	if got, _ := vs.Get(ctx, model.DefaultOrgID, vpDup.ID); strings.Join(got.Members, ",") != "alpha,beta" {
		t.Fatalf("create did not dedupe preserving order: %v", got.Members)
	}
	if _, err = vs.Update(ctx, model.DefaultOrgID, vpDup.ID, nil, []string{"beta", "alpha", "beta"}, nil, nil, "admin"); err != nil {
		t.Fatalf("update with duplicates: %v", err)
	}
	if got, _ := vs.Get(ctx, model.DefaultOrgID, vpDup.ID); strings.Join(got.Members, ",") != "beta,alpha" {
		t.Fatalf("update did not dedupe preserving order: %v", got.Members)
	}

	// Bad predicate refuses at write time.
	if _, err = vs.Create(ctx, model.DefaultOrgID, "BadPred", []string{"alpha"}, "label.platform==", 0, "admin"); !errors.As(err, &ae) || ae.Code != "bad-predicate" {
		t.Fatalf("bad predicate: %v", err)
	}

	// Empty member list refuses.
	if _, err = vs.Create(ctx, model.DefaultOrgID, "Empty", nil, "", 0, "admin"); !errors.As(err, &ae) || !strings.Contains(ae.Message, "at least one member") {
		t.Fatalf("empty members: %v", err)
	}
}

// TestVirtualListUnion: the seam's core — member-set union, the virtual
// predicate narrowing it, rows rendering with their REAL project, and
// the per-member boundary composition.
func TestVirtualListUnion(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "alpha", "a1", "web")
	visSeedRun(t, s, "alpha", "a2", "api")
	visSeedRun(t, s, "beta", "b1", "api")
	visSeedRun(t, s, "gamma", "g1", "web") // NOT a member — never in the view

	// Unrestricted viewer over both members (created desc, id desc on
	// the seeded tie).
	withVirtual(t, s, vpScope("vp_x",
		VirtualMember{Project: "alpha"},
		VirtualMember{Project: "beta"}))
	wantIDs(t, vListIDs(t, s, "vp_x", ""), "b1", "a2", "a1")

	// Rows carry their REAL project.
	res, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, "vp_x", ListOpts{Limit: 10})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.Items[0].ProjectID != "beta" || res.Items[2].ProjectID != "alpha" {
		t.Fatalf("real project ids: %v %v", res.Items[0].ProjectID, res.Items[2].ProjectID)
	}
	if res.Total != 3 {
		t.Fatalf("honest total: %d", res.Total)
	}

	// Virtual predicate narrows the union.
	withVirtual(t, s, &VirtualScope{ID: "vp_x", Name: "v", Predicate: "label.platform==web",
		Members: []VirtualMember{{Project: "alpha"}, {Project: "beta"}}})
	wantIDs(t, vListIDs(t, s, "vp_x", ""), "a1")

	// Per-member standing composition: alpha bounded to web, beta
	// unbounded — the union is exactly what the viewer may see in each
	// member (a2 hidden, b1 visible), narrowed by nothing (no predicate).
	withVirtual(t, s, vpScope("vp_x",
		VirtualMember{Project: "alpha", Vis: vis(t, StandingPredicate{Source: "group:g", Predicate: "label.platform==web"})},
		VirtualMember{Project: "beta"}))
	wantIDs(t, vListIDs(t, s, "vp_x", ""), "b1", "a1")

	// Both-groups union INSIDE one member: two group predicates OR.
	withVirtual(t, s, vpScope("vp_x",
		VirtualMember{Project: "alpha", Vis: vis(t,
			StandingPredicate{Source: "group:g1", Predicate: "label.platform==web"},
			StandingPredicate{Source: "group:g2", Predicate: "label.platform==api"})},
		VirtualMember{Project: "beta", Vis: vis(t, StandingPredicate{Source: "user", Predicate: "label.platform==nope"})}))
	wantIDs(t, vListIDs(t, s, "vp_x", ""), "a2", "a1") // beta's boundary excludes b1
}

// TestVirtualExcludedMember: a member without access contributes
// NOTHING (never "unrestricted") — and a zero-member effective set is
// the empty relation.
func TestVirtualExcludedMember(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "alpha", "a1", "web")
	visSeedRun(t, s, "beta", "b1", "web")

	// beta excluded (no access): only alpha's rows.
	withVirtual(t, s, vpScope("vp_x", VirtualMember{Project: "alpha"}))
	wantIDs(t, vListIDs(t, s, "vp_x", ""), "a1")

	// Zero effective members: 1=0 — empty list, honest zero total.
	withVirtual(t, s, vpScope("vp_x"))
	wantIDs(t, vListIDs(t, s, "vp_x", ""))
	res, aerr := s.TestRunCount(context.Background(), model.DefaultOrgID, "vp_x", ListOpts{})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res != 0 {
		t.Fatalf("zero-member count: %d", res)
	}
}

// TestVirtualRunKeyedSurfaces: detail, results, tree, cases, history,
// facets and RunVisible through a virtual id.
func TestVirtualRunKeyedSurfaces(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "alpha", "a1", "web")
	visSeedRun(t, s, "beta", "b1", "web")
	visSeedRun(t, s, "gamma", "g1", "web") // foreign project
	withVirtual(t, s, vpScope("vp_x",
		VirtualMember{Project: "alpha"},
		VirtualMember{Project: "beta"}))

	// Run detail: member run visible with its real project; foreign run
	// is a missing run.
	d, _, aerr := s.GetTestRunDetail(context.Background(), model.DefaultOrgID, "vp_x", "b1")
	if aerr != nil {
		t.Fatalf("detail: %v", aerr)
	}
	if d.ProjectID != "beta" {
		t.Fatalf("detail project: %s", d.ProjectID)
	}
	if ok, rerr := s.RunVisible(context.Background(), model.DefaultOrgID, "vp_x", "g1"); rerr != nil || ok {
		t.Fatalf("foreign run visible: %v %v", ok, rerr)
	}
	if _, _, aerr := s.GetTestRunDetail(context.Background(), model.DefaultOrgID, "vp_x", "g1"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("foreign detail: %v", aerr)
	}

	// Results list + tree under a member run.
	if _, aerr := s.ListResults(context.Background(), model.DefaultOrgID, "vp_x", "a1", ListOpts{Limit: 10}); aerr != nil {
		t.Fatalf("results: %v", aerr)
	}
	if _, aerr := s.ResultsTree(context.Background(), model.DefaultOrgID, "vp_x", "a1", TreeOpts{GroupBy: "suite"}); aerr != nil {
		t.Fatalf("tree: %v", aerr)
	}

	// Cases: union of both members' cases.
	cases, aerr := s.ListCases(context.Background(), model.DefaultOrgID, "vp_x", ListOpts{Limit: 100})
	if aerr != nil {
		t.Fatalf("cases: %v", aerr)
	}
	if len(cases.Items) != 2 || cases.Total != 2 {
		t.Fatalf("cases: %d items, total %d", len(cases.Items), cases.Total)
	}

	// Case history through the virtual id (case lives in alpha).
	if _, aerr := s.CaseHistory(context.Background(), model.DefaultOrgID, "vp_x", "case-a1", ListOpts{Limit: 10}); aerr != nil {
		t.Fatalf("history: %v", aerr)
	}

	// Group-by options: the member `group` key is offered on the
	// VIRTUAL scope only — real projects keep their registry-driven set
	// (a real project's rows all share one project id).
	gbo, aerr := s.GroupByOptions(context.Background(), model.DefaultOrgID, "vp_x")
	if aerr != nil {
		t.Fatalf("group-by options (virtual): %v", aerr)
	}
	hasGroup := false
	for _, o := range gbo {
		if o.Key == "group" {
			hasGroup = true
		}
	}
	if !hasGroup {
		t.Fatalf("virtual scope lacks the group key: %v", gbo)
	}
	gbo, aerr = s.GroupByOptions(context.Background(), model.DefaultOrgID, "alpha")
	if aerr != nil {
		t.Fatalf("group-by options (real): %v", aerr)
	}
	for _, o := range gbo {
		if o.Key == "group" {
			t.Fatalf("real project offers the group key: %v", gbo)
		}
	}

	// Facets over the union.
	f, aerr := s.Facets(context.Background(), model.DefaultOrgID, "vp_x", "label.platform", ListOpts{})
	if aerr != nil {
		t.Fatalf("facets: %v", aerr)
	}
	if f.Total != 2 {
		t.Fatalf("facet total: %d", f.Total)
	}

	// Suggestions over the union (property-key lane).
	sug, aerr := s.Suggest(context.Background(), model.DefaultOrgID, "vp_x", "label.platform==", nil)
	if aerr != nil {
		t.Fatalf("suggest: %v", aerr)
	}
	if len(sug) == 0 {
		t.Fatal("no value suggestions over the virtual scope")
	}
}

// TestVirtualPredicateDerivedSurfaces: the derived read surfaces whose
// WHERE hosts NO testruns row of their own — cases list/count, case
// history existence, properties (per-key CTE) — narrow under a virtual
// predicate too: the predicate rides inside the run-subqueries / rebinds
// onto the CTE alias, never onto a cases row. The honest 404 for a case
// the predicate hides through EVERY member is part of the law.
func TestVirtualPredicateDerivedSurfaces(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "alpha", "a1", "web")
	visSeedRun(t, s, "alpha", "a2", "api")
	visSeedRun(t, s, "beta", "b1", "web")
	visSeedRun(t, s, "beta", "b2", "api")
	ctx := context.Background()

	caseIDs := func() (string, int64) {
		t.Helper()
		res, aerr := s.ListCases(ctx, model.DefaultOrgID, "vp_x", ListOpts{Limit: 100})
		if aerr != nil {
			t.Fatalf("cases: %v", aerr)
		}
		ids := make([]string, len(res.Items))
		for i, it := range res.Items {
			ids[i] = it.ID
		}
		sort.Strings(ids)
		return strings.Join(ids, ","), res.Total
	}

	// Unbounded members + predicate web: every derived surface narrows
	// to the web runs (b2's case drops even though beta is unbounded).
	withVirtual(t, s, &VirtualScope{ID: "vp_x", Name: "v", Predicate: "label.platform==web",
		Members: []VirtualMember{{Project: "alpha"}, {Project: "beta"}}})
	if ids, total := caseIDs(); ids != "case-a1,case-b1" || total != 2 {
		t.Fatalf("predicated cases: %s total=%d", ids, total)
	}
	if n, aerr := s.CaseCount(ctx, model.DefaultOrgID, "vp_x", ListOpts{}); aerr != nil || n != 2 {
		t.Fatalf("predicated case count: %d %v", n, aerr)
	}
	props, aerr := s.Properties(ctx, model.DefaultOrgID, "vp_x")
	if aerr != nil {
		t.Fatalf("properties: %v", aerr)
	}
	if len(props) != 1 || props[0].Key != "label.platform" || props[0].TestRuns != 2 {
		t.Fatalf("predicated properties: %+v", props)
	}
	if h, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "vp_x", "case-a1", ListOpts{Limit: 10}); aerr != nil || len(h.Items) != 1 {
		t.Fatalf("predicated history: %d %v", len(h.Items), aerr)
	}
	// A case whose only run fails the predicate through EVERY member is
	// the honest 404, never a leaky empty 200.
	if _, aerr := s.CaseHistory(ctx, model.DefaultOrgID, "vp_x", "case-b2", ListOpts{Limit: 10}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("predicated history 404: %v", aerr)
	}

	// Boundary AND predicate compose INSIDE the run-subquery: alpha
	// bounded to web, beta unbounded, predicate api — only b2's case
	// survives (a1: predicate kills it; a2: boundary kills it).
	withVirtual(t, s, &VirtualScope{ID: "vp_x", Name: "v", Predicate: "label.platform==api",
		Members: []VirtualMember{
			{Project: "alpha", Vis: vis(t, StandingPredicate{Source: "group:g", Predicate: "label.platform==web"})},
			{Project: "beta"},
		}})
	if ids, total := caseIDs(); ids != "case-b2" || total != 1 {
		t.Fatalf("boundary+predicate cases: %s total=%d", ids, total)
	}
}

// TestVirtualFailClosed: a resolver error and a predicate that no longer
// parses refuse the read; RunBoundary (the out-of-package seam used by
// metrics/snapshots) refuses a virtual id instead of degrading.
func TestVirtualFailClosed(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	visSeedRun(t, s, "alpha", "a1", "")

	s.Virtual = func(ctx context.Context, org, project string) (*VirtualScope, error) {
		return nil, errors.New("store down")
	}
	if _, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, "vp_x", ListOpts{}); aerr == nil || aerr.Code != "virtual-unavailable" {
		t.Fatalf("resolver error: %v", aerr)
	}

	s.Virtual = func(ctx context.Context, org, project string) (*VirtualScope, error) {
		return &VirtualScope{ID: project, Name: "v", Predicate: "label.platform=="}, nil
	}
	if _, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, "vp_x", ListOpts{}); aerr == nil || aerr.Code != "visibility-invalid" {
		t.Fatalf("broken predicate: %v", aerr)
	}

	s.Virtual = func(ctx context.Context, org, project string) (*VirtualScope, error) {
		if project != "vp_x" {
			return nil, nil // real projects (alpha) — the resolver is id-scoped
		}
		return &VirtualScope{ID: project, Name: "v", Members: []VirtualMember{{Project: "alpha"}}}, nil
	}
	if _, _, aerr := s.RunBoundary(context.Background(), model.DefaultOrgID, "vp_x"); aerr == nil || aerr.Code != "virtual-project-readonly" {
		t.Fatalf("run boundary: %v", aerr)
	}
	// Real ids keep the ordinary boundary behavior ("" = unrestricted).
	if frag, _, aerr := s.RunBoundary(context.Background(), model.DefaultOrgID, "alpha"); aerr != nil || frag != "" {
		t.Fatalf("real boundary: %q %v", frag, aerr)
	}
}
