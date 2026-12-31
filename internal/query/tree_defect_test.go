// Results-tree DEFECT-grouping tests (V3-E group-tests-by-defect,
// openspec add-defect-view-refactoring DESIGN-DETAIL-V3 §6): one group
// per CONFIRMED defect owning results, defectless results as ROOT
// leaves (the unknown-skip law — never a synthetic "No defect" node),
// empty defects never appearing, one-result-one-count (a result linked
// to several defects resolves to ONE), the state-ordered groups, lazy
// expansion, the mode param (group=defect|none, group_by=defect) and
// the report_tree_group setting tiers with the default OFF.
//
// DB-backed over hand-seeded rows (the triage matcher's own attach
// paths are pinned by internal/triage and the server e2e
// it_tree_group_test.go); this file pins the grouping math and the
// mode-resolution contract.
package query

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// dgSeed builds: project dgt with run run-dg, six latest results —
// r1..r3 linked to dfc_a (r3 ALSO to dfc_z: the lowest id must win, so
// dfc_z owns nothing and never appears), r4 linked to dfc_b, r5/r6
// defectless — plus dfc_empty (no occurrences: never a placeholder
// node) and a FOREIGN-project defect linked to r5 (the boundary: a
// defect outside the project never groups its results).
func dgSeed(t *testing.T) *Service {
	t.Helper()
	s := newReqTestService(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES ('dgt', 'dgt', 1)`)
	must(`INSERT INTO projects (id, name, created_at) VALUES ('other', 'other', 1)`)
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, finished_at, verdict)
		VALUES ('run-dg', 'dgt', 'ref-dg', 'finished', 1, 2, 'failed')`)
	for i := 1; i <= 6; i++ {
		must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
			VALUES (?, 'dgt', ?, 'full-name-hash', ?, ?, 'run-dg', 1)`,
			dgCase(i), "sk-"+dgCase(i), "fn-"+dgCase(i), dgCase(i))
	}
	status := map[int]string{1: "failed", 2: "failed", 3: "broken", 4: "failed", 5: "passed", 6: "skipped"}
	for i := 1; i <= 6; i++ {
		must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
			VALUES (abs(random()), ?, 'run-dg', 'dgt', ?, 'f.json', ?, ?, ?, ?, 1)`,
			dgRes(i), dgCase(i), i, status[i], "t"+dgRes(i), "fn"+dgRes(i))
	}
	dgDefect := func(id, project, title, state string) {
		must(`INSERT INTO defects (id, project_id, title, state, created_at, updated_at)
			VALUES (?, ?, ?, ?, 1, 1)`, id, project, title, state)
	}
	dgDefect("dfc_a", "dgt", "Failed: login matrix collapsed", "known")
	dgDefect("dfc_b", "dgt", "Broken: payments gateway unreachable", "new")
	dgDefect("dfc_z", "dgt", "zombie twin (higher id, must never group)", "known")
	dgDefect("dfc_empty", "dgt", "empty defect never renders", "known")
	dgDefect("dfc_foreign", "other", "a defect in another project", "known")
	dgLink := func(defect, res, caseID string) {
		must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
			VALUES (?, ?, 'dgt', ?, 'run-dg', 1)`, defect, res, caseID)
	}
	dgLink("dfc_a", dgRes(1), dgCase(1))
	dgLink("dfc_a", dgRes(2), dgCase(2))
	dgLink("dfc_a", dgRes(3), dgCase(3))
	dgLink("dfc_z", dgRes(3), dgCase(3)) // multi-defect result: ONE group (the lowest id)
	dgLink("dfc_b", dgRes(4), dgCase(4))
	// r5's link lives in ANOTHER project — outside the boundary, so r5
	// stays a defectless leaf. (defect_occurrences.project_id is dgt here
	// but the DEFECT is other-project: the loader joins d.project_id.)
	must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
		VALUES ('dfc_foreign', ?, 'other', ?, 'run-dg', 1)`, dgRes(5), dgCase(5))
	return s
}

func dgRes(i int) string  { return fmt.Sprintf("res-dg-%d", i) }
func dgCase(i int) string { return fmt.Sprintf("case-dg-%d", i) }

// TestTreeDefectGroupingRoot pins the root level: defect groups first
// (state rank: new before known; count desc within a state), then the
// defectless results as ROOT LEAVES — never an "Other"/"No defect"
// bucket, never an empty-defect placeholder, never the voided twin.
func TestTreeDefectGroupingRoot(t *testing.T) {
	t.Parallel()
	s := dgSeed(t)
	ctx := context.Background()
	res, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "defect"})
	if aerr != nil {
		t.Fatalf("tree: %v", aerr)
	}
	if res.GroupBy != "defect" || len(res.Levels) != 1 || res.Levels[0] != "defect" || res.Node != "" {
		t.Fatalf("envelope = %+v", res)
	}
	// dfc_b (new, rank 0) before dfc_a (known, rank 1); then r5, r6 leaves.
	if len(res.Children) != 4 {
		t.Fatalf("root children = %d (%+v), want dfc_b, dfc_a + 2 defectless leaves", len(res.Children), res.Children)
	}
	b, a := res.Children[0], res.Children[1]
	if b.Key != "dfc_b" || b.Name != "Broken: payments gateway unreachable" {
		t.Errorf("first group = %+v, want dfc_b under its title", b)
	}
	if b.Meta == nil || b.Meta.Kind != "defect" || b.Meta.State != "new" {
		t.Errorf("dfc_b meta = %+v, want {defect new} (the glyph renders without a fetch)", b.Meta)
	}
	if b.Path != "dfc_b" || !b.Expandable || b.Result != nil {
		t.Errorf("dfc_b node shape = %+v", b)
	}
	if b.Counters.Total != 1 || b.Counters.Failed != 1 {
		t.Errorf("dfc_b counters = %+v, want total=1 failed=1", b.Counters)
	}
	if a.Key != "dfc_a" || a.Name != "Failed: login matrix collapsed" {
		t.Errorf("second group = %+v, want dfc_a under its title", a)
	}
	if a.Meta == nil || a.Meta.State != "known" {
		t.Errorf("dfc_a meta = %+v, want state known", a.Meta)
	}
	// One defect node spans every suite: dfc_a owns r1..r3 (failed,
	// failed, broken) — three results, ONE node, honest counters.
	if a.Counters.Total != 3 || a.Counters.Failed != 2 || a.Counters.Broken != 1 {
		t.Errorf("dfc_a counters = %+v, want total=3 failed=2 broken=1", a.Counters)
	}
	for _, c := range res.Children[2:] {
		if c.Type != "result" || c.Result == nil || c.Expandable || c.Meta != nil {
			t.Errorf("defectless child %+v must be a plain result leaf", c)
		}
	}
	if res.Children[2].Result.ID != dgRes(5) || res.Children[3].Result.ID != dgRes(6) {
		t.Errorf("leaf order = %s, %s; want seq order r5, r6", res.Children[2].Result.ID, res.Children[3].Result.ID)
	}
	// Honest totals: every latest result counted exactly once.
	if res.Results != 6 || res.TotalChildren != 4 || res.Truncated {
		t.Errorf("root summary = results=%d totalChildren=%d truncated=%v; want 6/4/false", res.Results, res.TotalChildren, res.Truncated)
	}
	// The voided twin and the empty defect never render.
	for _, c := range res.Children {
		if c.Key == "dfc_z" || c.Key == "dfc_empty" || c.Key == "dfc_foreign" {
			t.Errorf("node %q must never appear (twin lost the lowest-id race / empty / foreign)", c.Key)
		}
	}
}

// TestTreeDefectGroupExpansion pins the lazy second level: a defect
// node expands to ITS results in seq order; a defect owning nothing
// under the current view is the honest 404; deeper paths are a 400.
func TestTreeDefectGroupExpansion(t *testing.T) {
	t.Parallel()
	s := dgSeed(t)
	ctx := context.Background()
	res, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "defect", Node: "dfc_a"})
	if aerr != nil {
		t.Fatalf("expand dfc_a: %v", aerr)
	}
	if res.Node != "dfc_a" || res.NodeName != "Failed: login matrix collapsed" {
		t.Errorf("node echo = %q / %q, want dfc_a under its title", res.Node, res.NodeName)
	}
	if len(res.Children) != 3 || res.Results != 3 || res.TotalChildren != 3 {
		t.Fatalf("dfc_a children = %+v (results=%d), want its 3 results", res.Children, res.Results)
	}
	for i, want := range []string{dgRes(1), dgRes(2), dgRes(3)} {
		c := res.Children[i]
		if c.Type != "result" || c.Result == nil || c.Result.ID != want {
			t.Errorf("dfc_a leaf %d = %+v, want %s (seq order)", i, c, want)
		}
	}
	// A defect with no rows under this view (dfc_empty owns nothing) is
	// a miss — the client refetches the root, exactly the classic law.
	if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "defect", Node: "dfc_empty"}); aerr == nil || aerr.Status != 404 || aerr.Code != "tree-node-not-found" {
		t.Errorf("empty-defect node err = %v, want 404 tree-node-not-found", aerr)
	}
	// A filter that empties the group turns the SAME node into a miss.
	if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "defect", Node: "dfc_b", Filter: "status==passed"}); aerr == nil || aerr.Status != 404 {
		t.Errorf("filtered-out node err = %v, want 404", aerr)
	}
	if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "defect", Node: "dfc_a/x"}); aerr == nil || aerr.Status != 400 || aerr.Code != "bad-node" {
		t.Errorf("deeper-than-one node err = %v, want 400 bad-node", aerr)
	}
}

// TestTreeDefectHiddenLatestContributesNoOccurrence (upload-dedup
// review finding 1, defense in depth): the occurrence join pairs
// is_latest with the visible seam. A hidden row that STILL carries
// is_latest=1 — the pre-fix repair-hide shape, or any legacy writer —
// must contribute no occurrence: not to the link map, not to the
// bucket counters. The drift state is seeded EXACTLY so (hidden=1,
// is_latest left on) to pin the guard against legacy data the write-side
// fix can no longer produce but older deployments left behind.
func TestTreeDefectHiddenLatestContributesNoOccurrence(t *testing.T) {
	t.Parallel()
	s := dgSeed(t)
	ctx := context.Background()

	// Sanity: r1's link resolves before the hide.
	links, lerr := s.defectLinksForRun(ctx, []string{"dgt"}, "run-dg")
	if lerr != nil {
		t.Fatalf("links: %v", lerr)
	}
	if _, ok := links[dgRes(1)]; !ok || links[dgRes(1)].defectID != "dfc_a" {
		t.Fatalf("setup: r1 must link dfc_a, got %+v", links[dgRes(1)])
	}

	// The drift state: hide r1 WITHOUT touching its latest flag.
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE test_results SET hidden = 1 WHERE id = ?`), dgRes(1)); err != nil {
		t.Fatalf("hide r1: %v", err)
	}

	links, lerr = s.defectLinksForRun(ctx, []string{"dgt"}, "run-dg")
	if lerr != nil {
		t.Fatalf("links after hide: %v", lerr)
	}
	if _, ok := links[dgRes(1)]; ok {
		t.Fatal("hidden latest row contributed an occurrence (join must pair is_latest with hidden = 0)")
	}
	if _, ok := links[dgRes(2)]; !ok {
		t.Fatal("visible latest r2 lost its occurrence")
	}

	// The tree's bucket agrees: dfc_a spans r2 and r3 only, and the run's
	// honest totals drop r1 with it.
	res, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "defect"})
	if aerr != nil {
		t.Fatalf("tree: %v", aerr)
	}
	var a *TreeNode
	for i := range res.Children {
		if res.Children[i].Key == "dfc_a" {
			a = &res.Children[i]
		}
	}
	if a == nil {
		t.Fatal("dfc_a group missing after hiding one of its results")
	}
	if a.Counters.Total != 2 || a.Counters.Failed != 1 || a.Counters.Broken != 1 {
		t.Errorf("dfc_a counters = %+v, want total=2 failed=1 broken=1 (the hidden latest row never counts)", a.Counters)
	}
	if res.Results != 5 {
		t.Errorf("root results = %d, want 5 (r1 hidden)", res.Results)
	}
}

// TestTreeDefectGroupByToken: group_by=defect is the same grouper (the
// design's tree token) — the classic mode's vocabulary lands on the one
// implementation.
func TestTreeDefectGroupByToken(t *testing.T) {
	t.Parallel()
	s := dgSeed(t)
	ctx := context.Background()
	res, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{GroupBy: "defect"})
	if aerr != nil {
		t.Fatalf("tree: %v", aerr)
	}
	if res.GroupBy != "defect" || len(res.Children) != 4 || res.Children[0].Key != "dfc_b" {
		t.Fatalf("group_by=defect tree = groupBy=%s children=%d, want the defect tree", res.GroupBy, len(res.Children))
	}
}

// TestTreeDefectModeDefaultOff pins the opt-in law: with no setting
// row on ANY tier, an absent group param is the classic tree —
// group_by still required, no defect nodes, nothing moves.
func TestTreeDefectModeDefaultOff(t *testing.T) {
	t.Parallel()
	s := dgSeed(t)
	ctx := context.Background()
	if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{}); aerr == nil || aerr.Status != 400 || aerr.Code != "bad-group-by" {
		t.Errorf("absent group_by err = %v, want today's 400 (the default changes NOTHING)", aerr)
	}
	res, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{GroupBy: "suite"})
	if aerr != nil {
		t.Fatalf("classic tree: %v", aerr)
	}
	if res.GroupBy != "suite" {
		t.Fatalf("groupBy = %s, want suite", res.GroupBy)
	}
	for _, c := range res.Children {
		if c.Meta != nil {
			t.Errorf("classic child carries meta: %+v", c)
		}
	}
	// group=none is the same classic tree, stated explicitly.
	res2, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "none", GroupBy: "suite"})
	if aerr != nil || res2.GroupBy != "suite" || len(res2.Children) != len(res.Children) {
		t.Errorf("group=none tree = %+v err=%v, want the classic tree", res2, aerr)
	}
	// The mode vocabulary is closed.
	if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "sometimes"}); aerr == nil || aerr.Status != 400 || aerr.Code != "bad-group" {
		t.Errorf("bad mode err = %v, want 400 bad-group", aerr)
	}
}

// TestTreeDefectModeSettingDefault pins the settings-tier seam: the
// absent param resolves report_tree_group (user > project > space >
// org > built-in none); an explicit group param beats the setting both
// ways; the key's value shape is validated at write.
func TestTreeDefectModeSettingDefault(t *testing.T) {
	t.Parallel()
	s := dgSeed(t)
	ctx := context.Background()
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "dgt", "op", map[string]json.RawMessage{
		ReportTreeGroupKey: mustJSON(t, "defect"),
	}); aerr != nil {
		t.Fatal(aerr)
	}
	// Absent group → the project tier's defect default applies.
	res, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{GroupBy: "suite", Principal: "alice"})
	if aerr != nil {
		t.Fatalf("tree: %v", aerr)
	}
	if res.GroupBy != "defect" || len(res.Children) != 4 || res.Children[0].Meta == nil {
		t.Fatalf("setting-defaulted tree = groupBy=%s children=%d, want the defect tree", res.GroupBy, len(res.Children))
	}
	// Explicit group=none beats the setting default.
	res, aerr = s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "none", GroupBy: "suite", Principal: "alice"})
	if aerr != nil || res.GroupBy != "suite" {
		t.Fatalf("explicit none over the setting: %+v err=%v", res, aerr)
	}
	// The user tier outranks the project tier.
	if aerr := s.SetUserPrefs(ctx, "alice", map[string]json.RawMessage{
		ReportTreeGroupKey: mustJSON(t, "none"),
	}); aerr != nil {
		t.Fatal(aerr)
	}
	res, aerr = s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{GroupBy: "suite", Principal: "alice"})
	if aerr != nil || res.GroupBy != "suite" {
		t.Fatalf("user tier (none) over project (defect): %+v err=%v", res, aerr)
	}
	// A principal without prefs still lands on the project tier.
	res, aerr = s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{GroupBy: "suite", Principal: "bob"})
	if aerr != nil || res.GroupBy != "defect" {
		t.Fatalf("project tier for a pref-less principal: %+v err=%v", res, aerr)
	}
	// The value shape is validated at write (the honest 400).
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "dgt", "op", map[string]json.RawMessage{
		ReportTreeGroupKey: mustJSON(t, "sometimes"),
	}); aerr == nil || aerr.Status != 400 {
		t.Errorf("bad report_tree_group write err = %v, want 400", aerr)
	}
}

// TestTreeDefectFilterLeavesGroupsBehind: the RSQL filter rides BEFORE
// grouping — a filter that empties a defect's rows removes its group
// (no zero-count placeholder), and defectless rows keep their place.
func TestTreeDefectFilterLeavesGroupsBehind(t *testing.T) {
	t.Parallel()
	s := dgSeed(t)
	ctx := context.Background()
	res, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", "run-dg", TreeOpts{Group: "defect", Filter: "status==passed"})
	if aerr != nil {
		t.Fatalf("tree: %v", aerr)
	}
	if len(res.Children) != 1 || res.Children[0].Type != "result" || res.Children[0].Result.ID != dgRes(5) {
		t.Fatalf("filtered children = %+v, want only the passed defectless leaf", res.Children)
	}
	if res.Results != 1 {
		t.Errorf("filtered results = %d, want 1", res.Results)
	}
}

// TestTreeRootAlwaysAnswers (openspec fix-reader-visible-defects, R1):
// the ROOT with no matching row is an empty level, never the named
// node's 404 — by suite and by defect, under a filter that matches
// nothing and over a testrun with no result at all.
func TestTreeRootAlwaysAnswers(t *testing.T) {
	t.Parallel()
	s := dgSeed(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, finished_at, verdict)
		VALUES ('run-clean', 'dgt', 'ref-clean', 'finished', 1, 2, 'passed')`)
	for i := 1; i <= 8; i++ {
		caseID, resID := fmt.Sprintf("case-clean-%d", i), fmt.Sprintf("res-clean-%d", i)
		must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
			VALUES (?, 'dgt', ?, 'full-name-hash', ?, ?, 'run-clean', 1)`, caseID, "sk-"+caseID, "fn-"+caseID, caseID)
		must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
			VALUES (abs(random()), ?, 'run-clean', 'dgt', ?, 'f.json', ?, 'passed', ?, ?, 1)`, resID, caseID, i, "t"+resID, "fn"+resID)
	}
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, verdict)
		VALUES ('run-empty', 'dgt', 'ref-empty', 'live', 1, 'unknown')`)

	groupings := []struct {
		name   string
		opts   TreeOpts
		levels string
	}{
		{"suite", TreeOpts{GroupBy: "suite"}, "[parentSuite suite subSuite]"},
		{"defect", TreeOpts{Group: "defect"}, "[defect]"},
	}
	roots := []struct{ name, run, filter string }{
		{"a filter that matches nothing", "run-clean", "flaky==true"},
		{"a run with no result", "run-empty", ""},
	}
	for _, g := range groupings {
		for _, r := range roots {
			t.Run(g.name+"/"+r.name, func(t *testing.T) {
				opts := g.opts
				opts.Filter = r.filter
				res, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "dgt", r.run, opts)
				if aerr != nil {
					t.Fatalf("root = %d %s (%s), want the empty level", aerr.Status, aerr.Code, aerr.Message)
				}
				if res.Children == nil || len(res.Children) != 0 {
					t.Errorf("children = %#v, want an empty list", res.Children)
				}
				if res.Results != 0 || res.TotalChildren != 0 || res.Truncated || res.Node != "" {
					t.Errorf("envelope = %+v, want the empty root", res)
				}
				if got := fmt.Sprint(res.Levels); got != g.levels {
					t.Errorf("levels = %s, want %s", got, g.levels)
				}
			})
		}
	}
}
