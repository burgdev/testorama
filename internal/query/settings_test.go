// Settings-plane query tests (openspec add-project-properties): project
// KV validation + CRUD, the label-kind registry merge (defaults vs stored
// rows vs drafts), filter groups (rename follows saved filters), effective
// resolution (user > project > global > default, sources stated),
// saved-filter grouping, and the export/import doc engine (strict shape,
// preview diff, apply upserts). DB-backed against a real migrated SQLite
// like the requirements tests.
package query

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

func newSettingsTestService(t *testing.T) *Service {
	t.Helper()
	return newReqTestService(t)
}

// seedSettingsProject inserts the bare project row.
func seedSettingsProject(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`); err != nil {
		t.Fatal(err)
	}
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestProjectSettingsKV(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// empty list on a real project; unknown project 404s
	if entries, aerr := s.ListProjectSettings(ctx, model.DefaultOrgID, "proj"); aerr != nil || len(entries) != 0 {
		t.Fatalf("empty list: %v %v", entries, aerr)
	}
	if _, aerr := s.ListProjectSettings(ctx, model.DefaultOrgID, "nope"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown project: %v", aerr)
	}

	// set two keys (merge), read back
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		"default_group_by": mustJSON(t, "behaviors"),
		"ui.extra":         mustJSON(t, map[string]int{"n": 1}),
	}); aerr != nil {
		t.Fatalf("set: %v", aerr)
	}
	entries, aerr := s.ListProjectSettings(ctx, model.DefaultOrgID, "proj")
	if aerr != nil || len(entries) != 2 {
		t.Fatalf("list after set: %v %v", entries, aerr)
	}
	if entries[0].Key != "default_group_by" || string(entries[0].Value) != `"behaviors"` {
		t.Fatalf("entry[0]: %+v", entries[0])
	}

	// known-key shape validation
	for key, val := range map[string]any{
		"theme":            "neon",
		"density":          3,
		"default_group_by": "",
		"table_columns":    "name",
	} {
		if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
			key: mustJSON(t, val)}); aerr == nil {
			t.Fatalf("bad value for %s accepted", key)
		}
	}
	// key shape validation
	for _, key := range []string{"", "UPPER", "1x", "has space"} {
		if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
			key: mustJSON(t, 1)}); aerr == nil {
			t.Fatalf("bad key %q accepted", key)
		}
	}
	// non-JSON value refused
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		"ui.bad": json.RawMessage(`{nope`)}); aerr == nil {
		t.Fatal("invalid JSON accepted")
	}

	// delete + delete-missing
	if aerr := s.DeleteProjectSetting(ctx, model.DefaultOrgID, "proj", "ui.extra"); aerr != nil {
		t.Fatalf("delete: %v", aerr)
	}
	if aerr := s.DeleteProjectSetting(ctx, model.DefaultOrgID, "proj", "ui.extra"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("delete missing: %v", aerr)
	}
}

// TestGroupingOptionsKV pins the grouping_options setting (add-grouping-settings):
// an ordered subset of the known grouping tabs, duplicates refused, the
// honest 400 naming the accepted list — the user's thrice-given law
// ("grouping defined in the settings, per default only Suites").
func TestGroupingOptionsKV(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// ordered subset accepted, order preserved verbatim
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		"grouping_options": mustJSON(t, []string{"behaviors", "suites"})}); aerr != nil {
		t.Fatalf("set: %v", aerr)
	}
	entries, _ := s.ListProjectSettings(ctx, model.DefaultOrgID, "proj")
	for _, e := range entries {
		if e.Key == "grouping_options" && string(e.Value) != `["behaviors","suites"]` {
			t.Fatalf("stored order = %s, want [behaviors,suites] verbatim", e.Value)
		}
	}

	// refused shapes: unknown tab (files was dropped from the vocabulary
	// by add-report-refinements item 9), duplicate, non-string entries,
	// non-array — every refusal names the accepted list
	for _, bad := range []any{
		"suites",                     // not an array
		nil,                          // null is not an array (fix-round small)
		[]string{"suites", "nope"},   // unknown tab
		[]string{"suites", "suites"}, // duplicate
		[]any{"suites", 3},           // non-string entry
		[]string{"suite"},            // singular is not the tab vocabulary
		[]string{"files"},            // dropped from the dropdown (item 9)
		[]string{"suites", "behaviors", "packages", "suites"}, // 4 entries: more tabs than exist (the dup also bites)
	} {
		aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
			"grouping_options": mustJSON(t, bad)})
		if aerr == nil || aerr.Status != 400 {
			t.Fatalf("bad value %#v accepted (%v)", bad, aerr)
		}
		if !strings.Contains(aerr.Message, "suites | behaviors | packages") {
			t.Fatalf("refusal %q must name the accepted list", aerr.Message)
		}
	}
}

// TestEffectiveGroupings pins the settings-derived tab list: default
// Suites only when ABSENT, the setting's order verbatim, EMPTY = the
// stored hide-all (add-report-refinements item 9), unknown project
// 404s like every settings surface.
func TestEffectiveGroupings(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// absent → Suites only (the user's law)
	tabs, aerr := s.EffectiveGroupings(ctx, model.DefaultOrgID, "proj")
	if aerr != nil || len(tabs) != 1 || tabs[0].Key != "suite" || tabs[0].Label != "Suites" {
		t.Fatalf("default tabs = %+v err=%v, want one Suites tab", tabs, aerr)
	}
	// unknown project: 404 (settings posture)
	if _, aerr := s.EffectiveGroupings(ctx, model.DefaultOrgID, "nope"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown project = %v, want 404", aerr)
	}
	// the setting drives the list, order verbatim, plural → API keys
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		"grouping_options": mustJSON(t, []string{"packages", "behaviors", "suites"})}); aerr != nil {
		t.Fatal(aerr)
	}
	tabs, aerr = s.EffectiveGroupings(ctx, model.DefaultOrgID, "proj")
	if aerr != nil || len(tabs) != 3 {
		t.Fatalf("tabs = %+v err=%v", tabs, aerr)
	}
	want := []struct{ key, label string }{
		{"package", "Packages"}, {"behaviors", "Behaviors"}, {"suite", "Suites"},
	}
	for i, w := range want {
		if tabs[i].Key != w.key || tabs[i].Label != w.label {
			t.Fatalf("tab[%d] = %+v, want %s/%s", i, tabs[i], w.key, w.label)
		}
	}
	// EMPTY array = the stored HIDE-ALL (add-report-refinements item 9:
	// "and hide-all") — no grouping tabs; the web offers only its
	// always-on Flat list. Only ABSENCE answers the Suites default.
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		"grouping_options": mustJSON(t, []string{})}); aerr != nil {
		t.Fatal(aerr)
	}
	if tabs, aerr = s.EffectiveGroupings(ctx, model.DefaultOrgID, "proj"); aerr != nil || len(tabs) != 0 {
		t.Fatalf("empty tabs = %+v err=%v, want hide-all ([])", tabs, aerr)
	}
}

func TestLabelKindRegistry(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// defaults appear without any rows
	kinds, aerr := s.ListLabelKinds(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	if len(kinds) != len(model.DefaultLabelKinds()) {
		t.Fatalf("default registry: %d kinds, want %d", len(kinds), len(model.DefaultLabelKinds()))
	}
	if kinds[0].Kind != "parentSuite" || kinds[0].Status != model.LabelKindDefault || !kinds[0].UseTree {
		t.Fatalf("kinds[0]: %+v", kinds[0])
	}

	// a custom kind lands as confirmed
	k, aerr := s.UpsertLabelKind(ctx, model.DefaultOrgID, "proj", "alice", model.LabelKind{
		Kind: "flakinessBand", DisplayName: "Flakiness band", Position: 20,
		UseTree: true, UseMetadata: true, UseFacet: true})
	if aerr != nil {
		t.Fatalf("upsert custom: %v", aerr)
	}
	if k.Status != model.LabelKindConfirmed {
		t.Fatalf("custom kind status: %q", k.Status)
	}

	// a default kind materializes with edits (status default)
	k, aerr = s.UpsertLabelKind(ctx, model.DefaultOrgID, "proj", "alice", model.LabelKind{
		Kind: "tag", Hidden: true, Position: 5, UseTree: false, UseMetadata: true, UseFacet: true})
	if aerr != nil {
		t.Fatalf("upsert default: %v", aerr)
	}
	if k.Status != model.LabelKindDefault {
		t.Fatalf("default kind status: %q", k.Status)
	}
	kinds, _ = s.ListLabelKinds(ctx, model.DefaultOrgID, "proj")
	var tag *model.LabelKind
	for i := range kinds {
		if kinds[i].Kind == "tag" {
			tag = &kinds[i]
		}
	}
	if tag == nil || !tag.Hidden {
		t.Fatalf("materialized default not hidden: %+v", tag)
	}

	// deleting the materialized row falls back to the built-in values
	if aerr := s.DeleteLabelKind(ctx, model.DefaultOrgID, "proj", "tag"); aerr != nil {
		t.Fatalf("delete: %v", aerr)
	}
	kinds, _ = s.ListLabelKinds(ctx, model.DefaultOrgID, "proj")
	for _, kk := range kinds {
		if kk.Kind == "tag" && kk.Hidden {
			t.Fatal("delete did not fall back to the default values")
		}
	}
	if aerr := s.DeleteLabelKind(ctx, model.DefaultOrgID, "proj", "tag"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("delete missing: %v", aerr)
	}

	// validation: bad kind, 'default' status by hand, bad status
	if _, aerr := s.UpsertLabelKind(ctx, model.DefaultOrgID, "proj", "alice", model.LabelKind{Kind: "not a kind!"}); aerr == nil {
		t.Fatal("invalid kind accepted")
	}
	if _, aerr := s.UpsertLabelKind(ctx, model.DefaultOrgID, "proj", "alice", model.LabelKind{Kind: "x", Status: model.LabelKindDefault}); aerr == nil {
		t.Fatal("status default accepted by hand")
	}
	if _, aerr := s.UpsertLabelKind(ctx, model.DefaultOrgID, "proj", "alice", model.LabelKind{Kind: "x", Status: "beta"}); aerr == nil {
		t.Fatal("unknown status accepted")
	}

	// group_by options: builtins + tree-enabled non-draft kinds only
	draft, aerr := s.UpsertLabelKind(ctx, model.DefaultOrgID, "proj", "alice", model.LabelKind{Kind: "rawDraft", Status: model.LabelKindDraft})
	if aerr != nil || draft.Status != model.LabelKindDraft {
		t.Fatalf("draft upsert: %v %+v", aerr, draft)
	}
	opts, aerr := s.GroupByOptions(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatalf("group-by options: %v", aerr)
	}
	var hasDraft, hasCustom bool
	for _, o := range opts {
		if o.Key == "rawDraft" {
			hasDraft = true
		}
		if o.Key == "flakinessBand" {
			hasCustom = true
		}
	}
	if hasDraft || !hasCustom {
		t.Fatalf("group-by options: draft=%v custom=%v opts=%v", hasDraft, hasCustom, opts)
	}
	// the composites (suite / behaviors) already stand in for their member
	// kinds — those must NOT also appear as standalone tree options.
	for _, o := range opts {
		switch o.Key {
		case "parentSuite", "subSuite", "epic", "feature", "story":
			t.Fatalf("composite member %q offered as a standalone group_by option: %v", o.Key, opts)
		}
	}
}

func TestFilterGroupsAndSavedFilterGroups(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	g1, aerr := s.CreateFilterGroup(ctx, model.DefaultOrgID, "proj", "Regression", 0)
	if aerr != nil {
		t.Fatalf("create: %v", aerr)
	}
	if _, aerr := s.CreateFilterGroup(ctx, model.DefaultOrgID, "proj", "Regression", 1); aerr == nil {
		t.Fatal("duplicate name accepted")
	}
	if _, aerr := s.CreateFilterGroup(ctx, model.DefaultOrgID, "proj", " ", 0); aerr == nil {
		t.Fatal("empty name accepted")
	}

	// saved filters carrying the group
	f1, aerr := s.CreateFilter(ctx, model.DefaultOrgID, "proj", "flaky-only", "flaky=ge=1", "", true, "Regression", 1, FilterScopeProject, "", nil)
	if aerr != nil {
		t.Fatalf("filter create: %v", aerr)
	}
	f2, aerr := s.CreateFilter(ctx, model.DefaultOrgID, "proj", "today", "start=ge=2026-01-01", "", false, "Regression", 0, FilterScopeProject, "", nil)
	if aerr != nil {
		t.Fatalf("filter create 2: %v", aerr)
	}
	ungrouped, aerr := s.CreateFilter(ctx, model.DefaultOrgID, "proj", "scratch", "verdict==passed", "", false, "", 0, FilterScopeProject, "", nil)
	if aerr != nil {
		t.Fatalf("filter create 3: %v", aerr)
	}
	filters, aerr := s.ListFilters(ctx, model.DefaultOrgID, "proj", nil)
	if aerr != nil {
		t.Fatalf("list filters: %v", aerr)
	}
	// ordered by (group, group_order): today before flaky-only inside the
	// group; ungrouped ('' sorts first) before both.
	if filters[0].ID != ungrouped.ID || filters[1].ID != f2.ID || filters[2].ID != f1.ID {
		t.Fatalf("filter order: %v", filters)
	}
	if filters[2].Group != "Regression" || filters[2].GroupOrder != 1 {
		t.Fatalf("filter group fields: %+v", filters[2])
	}

	// update the group fields through UpdateFilter
	grp := ""
	if _, aerr := s.UpdateFilter(ctx, model.DefaultOrgID, "proj", ungrouped.ID, nil, nil, nil, nil, &grp, nil, nil, nil, nil); aerr != nil {
		t.Fatalf("update filter group: %v", aerr)
	}

	// rename follows the filters
	renamed, aerr := s.UpdateFilterGroup(ctx, model.DefaultOrgID, "proj", g1.ID, strPtr("Regressions"), nil)
	if aerr != nil {
		t.Fatalf("rename group: %v", aerr)
	}
	if renamed.Name != "Regressions" {
		t.Fatalf("rename result: %+v", renamed)
	}
	filters, _ = s.ListFilters(ctx, model.DefaultOrgID, "proj", nil)
	for _, f := range filters {
		if f.ID == f1.ID && f.Group != "Regressions" {
			t.Fatalf("rename did not follow the filter: %+v", f)
		}
	}

	// delete clears the assignment
	if aerr := s.DeleteFilterGroup(ctx, model.DefaultOrgID, "proj", g1.ID); aerr != nil {
		t.Fatalf("delete group: %v", aerr)
	}
	filters, _ = s.ListFilters(ctx, model.DefaultOrgID, "proj", nil)
	for _, f := range filters {
		if f.Group != "" {
			t.Fatalf("group assignment survived delete: %+v", f)
		}
	}
}

func strPtr(s string) *string { return &s }

func TestEffectiveSettingsResolution(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// nothing set: built-in defaults, source "default"
	eff, aerr := s.EffectiveSettings(ctx, model.DefaultOrgID, "admin", "proj")
	if aerr != nil {
		t.Fatalf("effective: %v", aerr)
	}
	byKey := map[string]EffectiveEntry{}
	for _, e := range eff {
		byKey[e.Key] = e
	}
	if string(byKey["theme"].Value) != `"system"` || byKey["theme"].Source != "default" {
		t.Fatalf("theme default: %+v", byKey["theme"])
	}
	if string(byKey["table_columns"].Value) != "null" {
		t.Fatalf("table_columns default: %+v", byKey["table_columns"])
	}

	// ORG plane (add-orgs-tenancy 3.2): today's global tier BECAME the
	// org tier — org_settings row ui.theme. Org settings store PLAIN
	// strings (not JSON), so the stored value is `dark`, not `"dark"` —
	// the effective read must marshal it to valid JSON or the whole body
	// breaks. (An instance-settings ui.* row stays INSTANCE-level now:
	// it no longer feeds the per-org resolution.)
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO org_settings (org_id, key, value, updated_at, updated_by) VALUES (?, 'ui.theme', 'dark', 1, 'admin')`,
		model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	// project plane: project_settings density
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		"density": mustJSON(t, "compact")}); aerr != nil {
		t.Fatal(aerr)
	}
	// user plane: theme (user wins over the org tier) + own default_project
	if aerr := s.SetUserPrefs(ctx, "admin", map[string]json.RawMessage{
		"theme":           mustJSON(t, "light"),
		"default_project": mustJSON(t, "proj")}); aerr != nil {
		t.Fatal(aerr)
	}
	eff, _ = s.EffectiveSettings(ctx, model.DefaultOrgID, "admin", "proj")
	for _, e := range eff {
		switch e.Key {
		case "theme":
			if string(e.Value) != `"light"` || e.Source != "user" {
				t.Fatalf("theme: %+v", e)
			}
		case "density":
			if string(e.Value) != `"compact"` || e.Source != "project" {
				t.Fatalf("density: %+v", e)
			}
		case "default_project":
			if string(e.Value) != `"proj"` || e.Source != "user" {
				t.Fatalf("default_project: %+v", e)
			}
		}
	}

	// a second principal sees the ORG theme, not admin's. The plain-string
	// org value must come back as VALID JSON (`"dark"`), and every
	// effective value must parse — a single invalid value corrupts the
	// whole /settings/effective body on the wire.
	eff, _ = s.EffectiveSettings(ctx, model.DefaultOrgID, "key:other", "proj")
	for _, e := range eff {
		if !json.Valid(e.Value) {
			t.Fatalf("effective value for %q is not valid JSON: %s", e.Key, e.Value)
		}
		if e.Key == "theme" && (string(e.Value) != `"dark"` || e.Source != "org") {
			t.Fatalf("other principal theme: %+v", e)
		}
	}

	// unknown project 404s (not 200 + defaults) — effective is a per-project
	// surface, not an existence oracle.
	if _, aerr := s.EffectiveSettings(ctx, model.DefaultOrgID, "admin", "nope"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("effective on unknown project: %v", aerr)
	}

	// user prefs CRUD + isolation
	entries, aerr := s.ListUserPrefs(ctx, "admin")
	if aerr != nil || len(entries) != 2 {
		t.Fatalf("prefs list: %v %v", entries, aerr)
	}
	other, _ := s.ListUserPrefs(ctx, "key:other")
	if len(other) != 0 {
		t.Fatalf("prefs isolation broken: %v", other)
	}
	if aerr := s.DeleteUserPref(ctx, "admin", "theme"); aerr != nil {
		t.Fatalf("pref delete: %v", aerr)
	}
}

func TestSettingsExportImportProject(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// seed state across every section
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		"default_group_by": mustJSON(t, "behaviors")}); aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.UpsertLabelKind(ctx, model.DefaultOrgID, "proj", "alice", model.LabelKind{Kind: "band",
		Position: 20, UseMetadata: true}); aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.CreateFilterGroup(ctx, model.DefaultOrgID, "proj", "Regression", 0); aerr != nil {
		t.Fatal(aerr)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO project_vars (project_id, name, value, description, updated_at, updated_by)
		 VALUES ('proj', 'gitlab_host', 'https://proj.git', 'project host', 1, 'alice')`); err != nil {
		t.Fatal(err)
	}
	if _, aerr := s.SetRequirementConfig(ctx, model.DefaultOrgID, "proj", "alice", model.RequirementExtractionConfig{
		LabelName: "req", LinkType: "", KeyPattern: `REQ-(\d+)`, URLTemplate: ""}); aerr != nil {
		t.Fatal(aerr)
	}

	doc, aerr := s.ExportProject(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatalf("export: %v", aerr)
	}
	if doc.SchemaVersion != 1 || doc.Plane != "project" || doc.Project != "proj" {
		t.Fatalf("doc header: %+v", doc)
	}
	if len(doc.Vars) != 1 || doc.Vars[0].Value != "https://proj.git" {
		t.Fatalf("doc vars: %+v", doc.Vars)
	}
	if len(doc.RequirementSources) != 1 || doc.RequirementSources[0].Name != "requirement" ||
		doc.RequirementSources[0].LabelName != "req" || doc.RequirementSources[0].KeyPattern != `REQ-(\d+)` {
		t.Fatalf("doc requirement sources: %+v", doc.RequirementSources)
	}
	// The legacy single-config section is gone from new exports (the
	// named-sources model supersedes it; imports still accept it).
	if doc.RequirementsConfig != nil {
		t.Fatalf("legacy section must not export: %+v", doc.RequirementsConfig)
	}
	// defaults are NOT exported; the custom kind + group are
	var band *model.LabelKind
	for i := range doc.LabelKinds {
		if doc.LabelKinds[i].Kind == "band" {
			band = &doc.LabelKinds[i]
		}
	}
	if band == nil || len(doc.FilterGroups) != 1 {
		t.Fatalf("doc kinds/groups: %+v %+v", doc.LabelKinds, doc.FilterGroups)
	}

	// strict shape: unknown top-level key refused, wrong plane refused,
	// wrong schema refused
	raw, _ := json.Marshal(map[string]any{"schema_version": 1, "plane": "project", "surprise": true})
	if _, err := ParseSettingsDoc(raw, "project"); err == nil || !strings.Contains(err.Error(), "surprise") {
		t.Fatalf("unknown key: %v", err)
	}
	raw, _ = json.Marshal(map[string]any{"schema_version": 1, "plane": "user"})
	if _, err := ParseSettingsDoc(raw, "project"); err == nil {
		t.Fatal("wrong plane accepted")
	}
	raw, _ = json.Marshal(map[string]any{"schema_version": 2, "plane": "project"})
	if _, err := ParseSettingsDoc(raw, "project"); err == nil || !strings.Contains(err.Error(), "schema_version") {
		t.Fatalf("wrong schema: %v", err)
	}

	// import into a FRESH project: preview shows adds, apply lands them
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj2', 'proj2', 1)`); err != nil {
		t.Fatal(err)
	}
	diff, aerr := s.ImportProject(ctx, model.DefaultOrgID, "proj2", "bob", doc, false)
	if aerr != nil {
		t.Fatalf("preview: %v", aerr)
	}
	if diff.Apply {
		t.Fatal("preview flagged as apply")
	}
	if diff.Counts["settings.add"] != 1 || diff.Counts["vars.add"] != 1 ||
		diff.Counts["label_kinds.add"] != 1 || diff.Counts["filter_groups.add"] != 1 {
		t.Fatalf("preview counts: %+v", diff.Counts)
	}
	// requirements sources: the doc carries the project source; fresh
	// project → one add
	found := false
	for _, c := range diff.Changes {
		if c.Section == "requirement_sources" && c.Key == "requirement" && c.Op == "add" {
			found = true
		}
	}
	if !found {
		t.Fatalf("requirement_sources change missing: %+v", diff.Changes)
	}

	// nothing applied yet
	if vars, _ := s.db.Read.QueryContext(ctx,
		`SELECT COUNT(*) FROM project_vars WHERE project_id = 'proj2'`); vars != nil {
		defer vars.Close()
		var count int
		// The row is really read: a Scan before Next errors and leaves count at 0.
		if !vars.Next() {
			t.Fatalf("count vars: %v", vars.Err())
		}
		if err := vars.Scan(&count); err != nil {
			t.Fatalf("count vars: %v", err)
		}
		if count != 0 {
			t.Fatal("preview wrote data")
		}
	}

	diff, aerr = s.ImportProject(ctx, model.DefaultOrgID, "proj2", "bob", doc, true)
	if aerr != nil {
		t.Fatalf("apply: %v", aerr)
	}
	if !diff.Apply || diff.Counts["settings.add"] != 1 {
		t.Fatalf("apply diff: %+v", diff)
	}
	// applied state reads back equal; a re-import is all keeps
	diff2, aerr := s.ImportProject(ctx, model.DefaultOrgID, "proj2", "bob", doc, true)
	if aerr != nil {
		t.Fatalf("re-import: %v", aerr)
	}
	if len(diff2.Changes) != 0 || diff2.Counts["settings.keep"] != 1 || diff2.Counts["vars.keep"] != 1 {
		t.Fatalf("re-import not idempotent: %+v", diff2)
	}

	// import never deletes: a key absent from the doc stays
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj2", "bob", map[string]json.RawMessage{
		"extra.key": mustJSON(t, 7)}); aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.ImportProject(ctx, model.DefaultOrgID, "proj2", "bob", doc, true); aerr != nil {
		t.Fatal(aerr)
	}
	entries, _ := s.ListProjectSettings(ctx, model.DefaultOrgID, "proj2")
	var hasExtra bool
	for _, e := range entries {
		if e.Key == "extra.key" {
			hasExtra = true
		}
	}
	if !hasExtra {
		t.Fatal("import deleted an absent key")
	}

	// invalid docs refuse at import time (no partial apply)
	bad := *doc
	bad.LabelKinds = []model.LabelKind{{Kind: "not a kind!"}}
	if _, aerr := s.ImportProject(ctx, model.DefaultOrgID, "proj2", "bob", &bad, true); aerr == nil {
		t.Fatal("invalid doc applied")
	}
}

// TestImportProjectNormalizationAndStatus covers two import-apply fixes:
// requirements_config is stored normalized (trimmed, matching the PUT path),
// and label_kinds status is defaulted/validated in the pre-write pass so junk
// 400s instead of tripping the status CHECK constraint at insert time (500).
func TestImportProjectNormalizationAndStatus(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// Fix 5: a blank status imports as confirmed; the row lands cleanly.
	doc := &SettingsExportDoc{SchemaVersion: SettingsSchemaVersion, Plane: "project", Project: "proj",
		LabelKinds: []model.LabelKind{{Kind: "band", Position: 20, UseMetadata: true, Status: ""}}}
	if _, aerr := s.ImportProject(ctx, model.DefaultOrgID, "proj", "bob", doc, true); aerr != nil {
		t.Fatalf("blank-status import: %v", aerr)
	}
	kinds, _ := s.ListLabelKinds(ctx, model.DefaultOrgID, "proj")
	var band *model.LabelKind
	for i := range kinds {
		if kinds[i].Kind == "band" {
			band = &kinds[i]
		}
	}
	if band == nil || band.Status != model.LabelKindConfirmed {
		t.Fatalf("blank status not defaulted to confirmed: %+v", band)
	}

	// Fix 5: an unknown status is refused with 400 (never reaches the CHECK).
	bad := &SettingsExportDoc{SchemaVersion: SettingsSchemaVersion, Plane: "project", Project: "proj",
		LabelKinds: []model.LabelKind{{Kind: "band2", Status: "beta"}}}
	if _, aerr := s.ImportProject(ctx, model.DefaultOrgID, "proj", "bob", bad, true); aerr == nil || aerr.Status != 400 {
		t.Fatalf("junk status not 400: %v", aerr)
	}

	// Fix 3: an untrimmed requirements_config stores trimmed, like the PUT path.
	doc = &SettingsExportDoc{SchemaVersion: SettingsSchemaVersion, Plane: "project", Project: "proj",
		RequirementsConfig: &model.RequirementExtractionConfig{
			LabelName: "  req  ", LinkType: "", KeyPattern: `  REQ-(\d+)  `, URLTemplate: ""}}
	if _, aerr := s.ImportProject(ctx, model.DefaultOrgID, "proj", "bob", doc, true); aerr != nil {
		t.Fatalf("requirements import: %v", aerr)
	}
	cfg, aerr := s.GetRequirementConfig(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatalf("read requirements: %v", aerr)
	}
	if cfg.LabelName != "req" || cfg.KeyPattern != `REQ-(\d+)` {
		t.Fatalf("requirements_config not stored trimmed: %+v", cfg)
	}
}

func TestUserExportImport(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	ctx := context.Background()
	if aerr := s.SetUserPrefs(ctx, "key:k1", map[string]json.RawMessage{
		"theme": mustJSON(t, "dark")}); aerr != nil {
		t.Fatal(aerr)
	}
	doc, err := s.ExportUser(ctx, "key:k1")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Plane != "user" || doc.Settings["theme"] == nil {
		t.Fatalf("user doc: %+v", doc)
	}
	// import onto another principal (their own row)
	diff, aerr := s.ImportUser(ctx, "key:k2", doc, true)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if diff.Counts["settings.add"] != 1 {
		t.Fatalf("user import diff: %+v", diff)
	}
	entries, _ := s.ListUserPrefs(ctx, "key:k2")
	if len(entries) != 1 || string(entries[0].Value) != `"dark"` {
		t.Fatalf("user import result: %+v", entries)
	}
}

// TestCustomGroupingsKV (report-v3 custom label hierarchies): the
// definitions' shape law (2-5 label-key levels, id/name/icon bounds,
// unique ids + levels), the grouping_options custom:<id> tokens, and the
// read-side self-heal (a token whose definition is gone vanishes).
func TestCustomGroupingsKV(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	good := []CustomGrouping{{
		ID: "platform-tree", Name: "Platform tree", Icon: "layers",
		Levels: []string{"platform", "subplatform"},
	}}
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		CustomGroupingKey: mustJSON(t, good)}); aerr != nil {
		t.Fatalf("set custom_groupings: %v", aerr)
	}
	got, aerr := s.ListCustomGroupings(ctx, model.DefaultOrgID, "proj")
	if aerr != nil || len(got) != 1 || got[0].ID != "platform-tree" || len(got[0].Levels) != 2 {
		t.Fatalf("ListCustomGroupings = %+v err=%v", got, aerr)
	}

	// refused shapes: 1 level (below the multi-level law), 6 levels,
	// duplicate levels, duplicate ids, bad id, empty name, junk level key
	for _, bad := range [][]CustomGrouping{
		{{ID: "x", Name: "X", Levels: []string{"a"}}},
		{{ID: "x", Name: "X", Levels: []string{"a", "b", "c", "d", "e", "f"}}},
		{{ID: "x", Name: "X", Levels: []string{"a", "a"}}},
		{{ID: "x", Name: "X", Levels: []string{"a", "b"}}, {ID: "x", Name: "Y", Levels: []string{"c", "d"}}},
		{{ID: "Bad Id", Name: "X", Levels: []string{"a", "b"}}},
		{{ID: "x", Name: " ", Levels: []string{"a", "b"}}},
		{{ID: "x", Name: "X", Levels: []string{"a", `b"c`}}},
	} {
		if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
			CustomGroupingKey: mustJSON(t, bad)}); aerr == nil || aerr.Status != 400 {
			t.Fatalf("bad custom_groupings %#v accepted (%v)", bad, aerr)
		}
	}

	// grouping_options accepts custom:<id> tokens among the builtins
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		"grouping_options": mustJSON(t, []string{"suites", "custom:platform-tree"})}); aerr != nil {
		t.Fatalf("custom token in grouping_options: %v", aerr)
	}
	// shape-checked tokens: a malformed custom id is refused; a non-string
	// entry still is; duplicates still are
	for _, badTok := range []any{
		[]string{"custom:Bad Id"},
		[]string{"custom:"},
		[]string{"custom:platform-tree", "custom:platform-tree"},
	} {
		if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
			"grouping_options": mustJSON(t, badTok)}); aerr == nil || aerr.Status != 400 {
			t.Fatalf("bad grouping_options %#v accepted (%v)", badTok, aerr)
		}
	}

	// the effective list resolves the token to name + icon, order verbatim
	tabs, aerr := s.EffectiveGroupings(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatalf("EffectiveGroupings: %v", aerr)
	}
	if len(tabs) != 2 || tabs[0].Key != "suite" || tabs[1].Key != "custom:platform-tree" ||
		tabs[1].Label != "Platform tree" || tabs[1].Icon != "layers" {
		t.Fatalf("effective tabs = %+v, want Suites + the custom (name+icon)", tabs)
	}

	// SELF-HEAL: deleting the definition makes the stale token vanish
	// (no 500, no ghost tab) — the editor rewrites both keys, older
	// clients may not
	if aerr := s.DeleteProjectSetting(ctx, model.DefaultOrgID, "proj", CustomGroupingKey); aerr != nil {
		t.Fatalf("delete definitions: %v", aerr)
	}
	tabs, aerr = s.EffectiveGroupings(ctx, model.DefaultOrgID, "proj")
	if aerr != nil || len(tabs) != 1 || tabs[0].Key != "suite" {
		t.Fatalf("after delete tabs = %+v err=%v, want Suites only", tabs, aerr)
	}

	// GroupByOptions lists customs (source=custom) after the builtins
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		CustomGroupingKey: mustJSON(t, good)}); aerr != nil {
		t.Fatalf("re-set definitions: %v", aerr)
	}
	opts, aerr := s.GroupByOptions(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatalf("GroupByOptions: %v", aerr)
	}
	var found *GroupByOption
	for i := range opts {
		if opts[i].Key == "custom:platform-tree" {
			found = &opts[i]
		}
	}
	if found == nil || found.Source != "custom" || found.Label != "Platform tree" || found.Icon != "layers" {
		t.Fatalf("custom option = %+v, want source=custom with name+icon", found)
	}
}

// TestCustomGroupingIconShape (fix round, adversarial): the icon is
// OPTIONAL; when present the server pins the SHAPE (kebab-case
// [a-z0-9-], ≤32 — the shape of every TorIcon registry key). The
// curated vocabulary itself is client UX — an unknown name renders
// nothing client-side — but spaces, uppercase, punctuation and
// overlong values must never reach storage or the tree API.
func TestCustomGroupingIconShape(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()
	set := func(icon string) *ingest.APIError {
		return s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
			CustomGroupingKey: mustJSON(t, []CustomGrouping{{
				ID: "g", Name: "G", Icon: icon, Levels: []string{"a", "b"},
			}})})
	}

	// valid shapes round-trip: absent, single word, multi-segment kebab,
	// digits, leading digit, the 32-char boundary
	for _, icon := range []string{
		"", "layers", "flask-conical", "git2", "3d", "chevron-up", strings.Repeat("a", 32),
	} {
		if aerr := set(icon); aerr != nil {
			t.Fatalf("valid icon %q refused: %v", icon, aerr)
		}
		got, aerr := s.ListCustomGroupings(ctx, model.DefaultOrgID, "proj")
		if aerr != nil || len(got) != 1 || got[0].Icon != icon {
			t.Fatalf("icon %q did not round-trip: %+v err=%v", icon, got, aerr)
		}
	}

	// adversarial shapes are refused 400: spaces (inner, leading,
	// trailing, only-space), uppercase, punctuation, leading hyphen,
	// the 33-char overage, non-ASCII
	for _, icon := range []string{
		"two words", " leading", "tag ", " ",
		"Layers", "ALERT",
		"tag!", "tag_v2", "tag/v2", "tag.v2", "tag:v2", "tag,v2",
		"-tag", "🎉",
		strings.Repeat("a", 33),
	} {
		if aerr := set(icon); aerr == nil || aerr.Status != 400 {
			t.Fatalf("bad icon %q accepted (%v)", icon, aerr)
		}
	}
}

// TestFingerprintPolicyDialectsKV — the fingerprint_policy key's dual
// dialects on the KV planes (add-detection-policy): the legacy
// spellings parse as ever, the detection dialect (primary | fallback |
// suggest | enabled | detectors) parses with the ACTIVE-SET vocabulary
// (the owner's ruling: the windows ride enabled[], message is always
// on), mixing the dialects in one layer is the honest 400, and the
// same-layer coherence law refuses an incoherent primary.
// TestFingerprintPolicyDetectorCapKV — the detector cap's query-plane
// mirror (add-async-detector-substrate): enabled[]'s ASYNC-family
// entries beyond triage.detector_max_types (the same env knob the
// triage package reads — one process, one cap) are the honest 400
// naming the cap; windows never count; a raised knob widens both.
func TestFingerprintPolicyDetectorCapKV(t *testing.T) {
	// NOT parallel: t.Setenv (the shared env knob the mirror reads)
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	set := func(v any) *ingest.APIError {
		return s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice",
			map[string]json.RawMessage{FingerprintPolicyKey: mustJSON(t, v)})
	}

	// at the DEFAULT cap (8): nine async entries refuse
	t.Setenv("TESTORAMA_TRIAGE_DETECTOR_MAX_TYPES", "")
	tooMany := []any{"top", "bottom"}
	for i := range 9 {
		tooMany = append(tooMany, fmt.Sprintf("plugin:p%d", i))
	}
	if aerr := set(map[string]any{"enabled": tooMany}); aerr == nil ||
		!strings.Contains(aerr.Error(), "triage.detector_max_types") {
		t.Fatalf("the over-cap layer is the honest 400 naming the cap, got %v", aerr)
	}
	// windows never count toward the cap (the four + message-always-on
	// ride free; the enabled list's own 16 bound stays the outer limit)
	if aerr := set(map[string]any{"enabled": []any{"top", "bottom", "case_top", "case_bottom"}}); aerr != nil {
		t.Fatalf("a windows-only layer writes: %v", aerr)
	}
	// a RAISED knob widens the mirror with the triage store
	t.Setenv("TESTORAMA_TRIAGE_DETECTOR_MAX_TYPES", "12")
	if aerr := set(map[string]any{"enabled": tooMany}); aerr != nil {
		t.Fatalf("a raised cap accepts the same layer: %v", aerr)
	}
}

func TestFingerprintPolicyDialectsKV(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	set := func(v any) *ingest.APIError {
		return s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice",
			map[string]json.RawMessage{FingerprintPolicyKey: mustJSON(t, v)})
	}

	// the detection dialect writes on the project plane
	if aerr := set(map[string]any{
		"primary":   "auto",
		"fallback":  "bottom",
		"suggest":   []any{"message"},
		"enabled":   []any{"top", "bottom", "case_top", "plugin:one"},
		"detectors": map[string]any{"message": nil},
	}); aerr != nil {
		t.Fatalf("the valid detection dialect must write: %v", aerr)
	}
	// and the space plane carries the same key (the space row seeded —
	// the KV plane 404s unknown spaces)
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO spaces (id, name, description, position, created_at) VALUES ('spc', 'policy test', '', 0, 1)`)); err != nil {
		t.Fatal(err)
	}
	if aerr := s.SetSpaceSettings(ctx, model.DefaultOrgID, "spc", "alice",
		map[string]json.RawMessage{FingerprintPolicyKey: mustJSON(t, map[string]any{"enabled": []any{"top", "bottom"}})}); aerr != nil {
		t.Fatalf("the space plane must carry the key: %v", aerr)
	}

	// the vocabulary + dialect gates
	for name, v := range map[string]any{
		"mixed dialects":      map[string]any{"match_type": "top", "primary": "bottom"},
		"primary=message":     map[string]any{"primary": "message"},
		"fallback=auto":       map[string]any{"fallback": "auto"},
		"suggest window":      map[string]any{"suggest": []any{"top"}},
		"enabled message":     map[string]any{"enabled": []any{"message"}},
		"enabled dup":         map[string]any{"enabled": []any{"top", "top"}},
		"coherence missing":   map[string]any{"primary": "case_top", "enabled": []any{"top"}},
		"coherence auto":      map[string]any{"primary": "auto", "enabled": []any{"top"}},
		"unknown field":       map[string]any{"prim": "top"},
		"detectors non-obj":   map[string]any{"detectors": map[string]any{"beta": 3}},
		"detectors bad key":   map[string]any{"detectors": map[string]any{"Bad Key": nil}},
		"legacy anchor still": map[string]any{"signature_anchor": "diagonal"},
	} {
		if aerr := set(v); aerr == nil {
			t.Fatalf("%s must refuse", name)
		}
	}
	// an explicitly EMPTY enabled list is the DEFAULT active set (not
	// "all", not an error) — the owner's "empty means the default"
	if aerr := set(map[string]any{"enabled": []any{}}); aerr != nil {
		t.Fatalf("the empty active set must write (it spells the default [top, bottom]): %v", aerr)
	}
}

// TestFingerprintPolicyAssertionStrictKV — the fifth window in the KV
// plane's vocabulary (add-assertion-strict, the mirrored-vocabulary
// law): enabled[] carries it, primary and the legacy match_type spell
// it, suggest and the fallback refuse it (the holes rule), and the
// same-layer coherence 400 names it.
func TestFingerprintPolicyAssertionStrictKV(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	set := func(v any) *ingest.APIError {
		return s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice",
			map[string]json.RawMessage{FingerprintPolicyKey: mustJSON(t, v)})
	}

	// enabled[] carries the fifth window
	if aerr := set(map[string]any{"enabled": []any{"top", "bottom", "assertion_strict"}}); aerr != nil {
		t.Fatalf("enabled[] must carry assertion_strict: %v", aerr)
	}
	// primary spells it (alone — the coherence law needs nothing without
	// a same-layer enabled list), and so does the legacy match_type
	if aerr := set(map[string]any{"primary": "assertion_strict"}); aerr != nil {
		t.Fatalf("primary must spell assertion_strict: %v", aerr)
	}
	if aerr := set(map[string]any{"match_type": "assertion_strict"}); aerr != nil {
		t.Fatalf("the legacy match_type must spell assertion_strict: %v", aerr)
	}

	// the refusals: suggest (a primary, not a routing hint), the
	// fallback (the holes rule — the 400 names the FOUR), the kebab
	// spelling (a detector id, never a type name), and the same-layer
	// coherence 400 naming the fifth word
	for name, v := range map[string]any{
		"suggest strict":    map[string]any{"suggest": []any{"assertion_strict"}},
		"fallback strict":   map[string]any{"fallback": "assertion_strict"},
		"kebab spelling":    map[string]any{"enabled": []any{"assertion-strict"}},
		"coherence missing": map[string]any{"primary": "assertion_strict", "enabled": []any{"top", "bottom"}},
	} {
		aerr := set(v)
		if aerr == nil || aerr.Status != 400 {
			t.Fatalf("%s must refuse 400, got %v", name, aerr)
		}
	}
	// the refusal texts name the fifth word / the four fallbacks
	aerr := set(map[string]any{"enabled": []any{"nope"}})
	if aerr == nil || !strings.Contains(aerr.Message, "assertion_strict") {
		t.Fatalf("the enabled 400 must name the fifth word: %v", aerr)
	}
	aerr = set(map[string]any{"fallback": "assertion_strict"})
	if aerr == nil || !strings.Contains(aerr.Message, "top | bottom | case_top | case_bottom") {
		t.Fatalf("the fallback 400 must name the four concrete windows: %v", aerr)
	}
	aerr = set(map[string]any{"primary": "assertion_strict", "enabled": []any{"top", "bottom"}})
	if aerr == nil || !strings.Contains(aerr.Message, "assertion_strict") {
		t.Fatalf("the coherence 400 must name the fifth word: %v", aerr)
	}
}
