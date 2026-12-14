// Grouping presets store tests (openspec fix-dashboards-grouping) +
// the property_keys hidden flag: scoping (personal = owner, project =
// maintainer-published), the favorite star, validation, and the
// visibility law — hidden property keys leave the suggest feed and the
// registry read carries the flag, while the flag survives scans.
package query

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

func TestGroupingPresetCRUDScoping(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedDashProject(t, s)
	ctx := context.Background()

	owner := &GroupingPresetViewer{Actor: "user:a"}
	editor := &GroupingPresetViewer{Actor: "user:b"}
	maintainer := &GroupingPresetViewer{Actor: "user:c", SharedWrite: true}

	// personal favorite: one click forever
	p, aerr := s.CreateGroupingPreset(ctx, model.DefaultOrgID, "proj", "by platform", "dashboard", "label.platform", "", true, 0, owner)
	if aerr != nil {
		t.Fatalf("create personal: %v", aerr)
	}
	if p.Scope != PresetScopePersonal || p.Owner != "user:a" || !p.Favorite {
		t.Fatalf("create shape: %+v", p)
	}

	// project template: maintainer-gated
	if _, aerr := s.CreateGroupingPreset(ctx, model.DefaultOrgID, "proj", "shared", "dashboard", "verdict", PresetScopeProject, false, 0, editor); aerr == nil || aerr.Code != "preset-scope-forbidden" {
		t.Fatalf("editor publishing project template: %v", aerr)
	}
	if _, aerr := s.CreateGroupingPreset(ctx, model.DefaultOrgID, "proj", "shared", "testruns", "verdict,lifecycle", PresetScopeProject, false, 0, maintainer); aerr != nil {
		t.Fatalf("maintainer template: %v", aerr)
	}

	// list scoping: the owner sees own + project; the editor sees project only
	// (the template lives in the testruns context; the board list carries the
	// owner's personal preset alone)
	mine, aerr := s.ListGroupingPresets(ctx, model.DefaultOrgID, "proj", "dashboard", owner)
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	if len(mine) != 1 || mine[0].Scope != PresetScopePersonal {
		t.Fatalf("owner dashboard list: %+v", mine)
	}
	theirs, aerr := s.ListGroupingPresets(ctx, model.DefaultOrgID, "proj", "dashboard", editor)
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	if len(theirs) != 0 {
		t.Fatalf("editor dashboard list: %+v", theirs)
	}
	// context filter narrows to the shared template
	runs, aerr := s.ListGroupingPresets(ctx, model.DefaultOrgID, "proj", "testruns", owner)
	if aerr != nil || len(runs) != 1 || runs[0].Scope != PresetScopeProject {
		t.Fatalf("context filter: %v %+v", aerr, runs)
	}

	// edits: the owner stars/renames; a stranger cannot (404 — no oracle)
	if _, aerr := s.UpdateGroupingPreset(ctx, model.DefaultOrgID, "proj", p.ID, nil, nil, nil, boolPtr(false), nil, editor); aerr == nil || aerr.Code != "grouping-preset-not-found" {
		t.Fatalf("stranger update: %v", aerr)
	}
	updated, aerr := s.UpdateGroupingPreset(ctx, model.DefaultOrgID, "proj", p.ID, strPtr("by platform + branch"), strPtr("label.platform,branch"), nil, boolPtr(true), nil, owner)
	if aerr != nil {
		t.Fatalf("owner update: %v", aerr)
	}
	if updated.Name != "by platform + branch" || updated.GroupBy != "label.platform,branch" || !updated.Favorite {
		t.Fatalf("updated: %+v", updated)
	}

	// validation: >3 keys, empty key, internal key
	for _, bad := range []string{"a,b,c,d", "a,,b", "_internal", ""} {
		if _, aerr := s.CreateGroupingPreset(ctx, model.DefaultOrgID, "proj", "x", "testruns", bad, "", false, 0, owner); aerr == nil || aerr.Code != "bad-preset-body" {
			t.Fatalf("bad groupBy %q accepted: %v", bad, aerr)
		}
	}
	if _, aerr := s.CreateGroupingPreset(ctx, model.DefaultOrgID, "proj", "x", "nope", "verdict", "", false, 0, owner); aerr == nil || aerr.Code != "bad-preset-body" {
		t.Fatalf("bad context accepted: %v", aerr)
	}

	// delete: the owner may; the stranger gets the 404
	if aerr := s.DeleteGroupingPreset(ctx, model.DefaultOrgID, "proj", p.ID, editor); aerr == nil || aerr.Code != "grouping-preset-not-found" {
		t.Fatalf("stranger delete: %v", aerr)
	}
	if aerr := s.DeleteGroupingPreset(ctx, model.DefaultOrgID, "proj", p.ID, owner); aerr != nil {
		t.Fatalf("owner delete: %v", aerr)
	}
	rest, aerr := s.ListGroupingPresets(ctx, model.DefaultOrgID, "proj", "", owner)
	if aerr != nil || len(rest) != 1 {
		t.Fatalf("after delete: %v %+v", aerr, rest)
	}
}

func boolPtr(b bool) *bool { return &b }

// TestPropertyKeyHiddenFlag: the picker-visibility flag — the registry
// read carries it, the visibility write manages it, scans PRESERVE it,
// and the suggest key feed EXCLUDES hidden keys (picker visibility
// only: the data and every compiled query stay untouched).
func TestPropertyKeyHiddenFlag(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedGroupFixture(t, s) // registers the env label kind + the two runs
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('g-old', 'env.region', 'eu', 'file')`)
	must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('g-old', 'env.zone', 'a', 'file')`)

	// hide env.region
	if _, aerr := s.SetPropertyKeyHidden(ctx, model.DefaultOrgID, "proj", "env.region", true, "op"); aerr != nil {
		t.Fatalf("hide: %v", aerr)
	}
	keys, aerr := s.ListPropertyKeys(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	hidden := map[string]bool{}
	for _, k := range keys {
		hidden[k.Key] = k.Hidden
	}
	if !hidden["env.region"] || hidden["env.zone"] {
		t.Fatalf("hidden flags: %+v", keys)
	}

	// the suggest key feed drops the hidden key, keeps the visible one
	fv := &FilterViewer{Actor: "admin", Admin: true}
	sugs, aerr := s.Suggest(ctx, model.DefaultOrgID, "proj", "env.", fv)
	if aerr != nil {
		t.Fatalf("suggest: %v", aerr)
	}
	sawRegion, sawZone := false, false
	for _, sg := range sugs {
		if sg.Kind != "key" {
			continue
		}
		if sg.Value == "env.region" {
			sawRegion = true
		}
		if sg.Value == "env.zone" {
			sawZone = true
		}
	}
	if sawRegion || !sawZone {
		t.Fatalf("suggest keys after hiding: region=%v zone=%v", sawRegion, sawZone)
	}

	// picker visibility ONLY: a filter referencing the hidden key still
	// compiles and answers (the graceful saved-URL law)
	list, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{Filter: "env.region==eu", Limit: 100})
	if aerr != nil {
		t.Fatalf("filter on hidden key: %v", aerr)
	}
	if len(list.Items) != 1 || list.Items[0].ID != "g-old" {
		t.Fatalf("filtered on hidden key: %+v", list.Items)
	}

	// scans preserve the flag (upsert ON CONFLICT never touches hidden)
	if _, aerr := s.InferPropertyTypes(ctx, model.DefaultOrgID, "proj"); aerr != nil {
		t.Fatalf("scan: %v", aerr)
	}
	keys, aerr = s.ListPropertyKeys(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatalf("relist: %v", aerr)
	}
	for _, k := range keys {
		if k.Key == "env.region" && !k.Hidden {
			t.Fatalf("scan clobbered the hidden flag: %+v", k)
		}
	}

	// unhide restores the feed
	if _, aerr := s.SetPropertyKeyHidden(ctx, model.DefaultOrgID, "proj", "env.region", false, "op"); aerr != nil {
		t.Fatalf("unhide: %v", aerr)
	}
	keys, _ = s.ListPropertyKeys(ctx, model.DefaultOrgID, "proj")
	for _, k := range keys {
		if k.Key == "env.region" && k.Hidden {
			t.Fatalf("unhide did not stick: %+v", k)
		}
	}
}
