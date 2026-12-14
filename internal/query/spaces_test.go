package query

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"encoding/json"
	"testing"
)

// Spaces tests (openspec add-spaces): the settings resolution's middle
// plane and the grouped project listing.

// seedSpace inserts a space row directly.
func seedSpaceRow(t *testing.T, s *Service, id, name string, position int) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO spaces (id, name, description, position, created_at) VALUES (?, ?, '', ?, 1)`,
		id, name, position); err != nil {
		t.Fatal(err)
	}
}

func TestEffectiveSettingsSpacePlane(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// proj lives in the "Payments" space.
	seedSpaceRow(t, s, "sp-pay", "Payments", 0)
	if _, err := s.db.Write.ExecContext(ctx,
		`UPDATE projects SET space_id = 'sp-pay' WHERE id = 'proj'`); err != nil {
		t.Fatal(err)
	}
	if aerr := s.SetSpaceSettings(ctx, model.DefaultOrgID, "sp-pay", "admin", map[string]json.RawMessage{
		"theme": mustJSON(t, "dark"),
	}); aerr != nil {
		t.Fatalf("space set: %v", aerr)
	}
	// The ORG plane sits BELOW the space (add-orgs-tenancy 3.2: today's
	// global tier became the org tier): a space value wins over it.
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO org_settings (org_id, key, value, updated_at, updated_by) VALUES (?, 'ui.theme', 'light', 1, 'admin')`,
		model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}

	eff, aerr := s.EffectiveSettings(ctx, model.DefaultOrgID, "admin", "proj")
	if aerr != nil {
		t.Fatalf("effective: %v", aerr)
	}
	byKey := map[string]EffectiveEntry{}
	for _, e := range eff {
		byKey[e.Key] = e
	}
	if string(byKey["theme"].Value) != `"dark"` || byKey["theme"].Source != "space" {
		t.Fatalf("theme = %s (%s), want dark (space)", byKey["theme"].Value, byKey["theme"].Source)
	}

	// The project plane beats the space; the user plane beats both.
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "admin", map[string]json.RawMessage{
		"theme": mustJSON(t, "light"),
	}); aerr != nil {
		t.Fatalf("project set: %v", aerr)
	}
	eff, _ = s.EffectiveSettings(ctx, model.DefaultOrgID, "admin", "proj")
	for _, e := range eff {
		if e.Key == "theme" {
			if e.Source != "project" {
				t.Fatalf("project did not beat space: %+v", e)
			}
		}
	}
	if aerr := s.SetUserPrefs(ctx, "user:u1", map[string]json.RawMessage{
		"theme": mustJSON(t, "system"),
	}); aerr != nil {
		t.Fatalf("prefs set: %v", aerr)
	}
	eff, _ = s.EffectiveSettings(ctx, model.DefaultOrgID, "user:u1", "proj")
	for _, e := range eff {
		if e.Key == "theme" && e.Source != "user" {
			t.Fatalf("user did not beat the stack: %+v", e)
		}
	}

	// Deleting the space key falls through to the ORG tier; deleting the
	// project key exposes the space again.
	if aerr := s.DeleteSpaceSetting(ctx, model.DefaultOrgID, "sp-pay", "theme"); aerr != nil {
		t.Fatalf("space delete: %v", aerr)
	}
	if aerr := s.DeleteProjectSetting(ctx, model.DefaultOrgID, "proj", "theme"); aerr != nil {
		t.Fatalf("project delete: %v", aerr)
	}
	eff, _ = s.EffectiveSettings(ctx, model.DefaultOrgID, "admin", "proj")
	for _, e := range eff {
		if e.Key == "theme" && e.Source != "org" {
			t.Fatalf("org tier did not catch the fall-through: %+v", e)
		}
	}

	// An ungrouped project never sees space values (one hop only).
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('loner', 'loner', 1)`); err != nil {
		t.Fatal(err)
	}
	eff, _ = s.EffectiveSettings(ctx, model.DefaultOrgID, "admin", "loner")
	for _, e := range eff {
		if e.Key == "theme" && e.Source == "space" {
			t.Fatal("ungrouped project resolved a space value")
		}
	}

	// Unknown space 404s on the KV surface (honest errors); a
	// FOREIGN-ORG space is the same 404 through the (org, space) key
	// (add-audit-fixes-3 finding 1 — the store seam never crosses
	// tenants, matching the handler's GetSpace pre-check).
	if _, aerr := s.ListSpaceSettings(ctx, model.DefaultOrgID, "ghost"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown space list = %v, want 404", aerr)
	}
	seedSpaceRow(t, s, "sp-foreign", "Foreign", 0)
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO orgs (id, slug, name, created_at) VALUES ('org_00000000000000000000000002', 'foreign', 'Foreign', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`UPDATE spaces SET org_id = 'org_00000000000000000000000002' WHERE id = 'sp-foreign'`); err != nil {
		t.Fatal(err)
	}
	if _, aerr := s.ListSpaceSettings(ctx, model.DefaultOrgID, "sp-foreign"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("foreign-org space list = %v, want the same 404 as unknown", aerr)
	}
	if aerr := s.SetSpaceSettings(ctx, model.DefaultOrgID, "sp-foreign", "admin", map[string]json.RawMessage{
		"theme": mustJSON(t, "dark"),
	}); aerr == nil || aerr.Status != 404 {
		t.Fatalf("foreign-org space set = %v, want the same 404 as unknown", aerr)
	}
	if aerr := s.DeleteSpaceSetting(ctx, model.DefaultOrgID, "sp-foreign", "theme"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("foreign-org space delete = %v, want the same 404 as unknown", aerr)
	}
	// The instance plane ("") still reaches every org's space.
	if entries, aerr := s.ListSpaceSettings(ctx, "", "sp-foreign"); aerr != nil {
		t.Fatalf("instance-plane foreign read = %v, want the empty KV", aerr)
	} else if len(entries) != 0 {
		t.Fatalf("instance-plane foreign read = %v, want the empty KV", entries)
	}
}

// TestProjectsListingCarriesServerSpaceSlug (fix-ledger-go, the İ
// edge): the listing carries the space's SERVER-derived slug so the
// client stops mirroring the slug grammar — JS "İ".toLowerCase()
// yields "i̇" (i + U+0307) while Go's unicode.ToLower yields a plain
// "i", so a client re-derivation of "İzmir QA" answers "i-zmir-qa"
// where the server's slug is "izmir-qa". The server's value is the
// one that heals (slug_history 301s), so it is the one the client
// must compare against.
func TestProjectsListingCarriesServerSpaceSlug(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	ctx := context.Background()
	exec := func(q string, as ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), as...); err != nil {
			t.Fatal(err)
		}
	}
	// The İ specimen: the server's Slugify folds U+0130 to a plain i
	// (the slug every URL heal answers); a JS mirror would derive the
	// dotted form i-zmir-qa and miss.
	exec(`INSERT INTO spaces (id, name, slug, description, position, created_at)
		VALUES ('sp-izmir', 'İzmir QA', 'izmir-qa', '', 0, 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('proj-tr', 'proj-tr', 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('loose', 'loose', 1)`)
	exec(`UPDATE projects SET space_id = 'sp-izmir' WHERE id = 'proj-tr'`)

	items, aerr := s.Projects(ctx, model.DefaultOrgID, "")
	if aerr != nil {
		t.Fatalf("projects: %v", aerr)
	}
	byID := map[string]ProjectItem{}
	for _, it := range items {
		byID[it.ID] = it
	}
	if got := byID["proj-tr"].SpaceSlug; got != "izmir-qa" {
		t.Fatalf("spaceSlug = %q; want the server slug izmir-qa (the value a healed URL carries)", got)
	}
	if got := byID["loose"].SpaceSlug; got != "" {
		t.Fatalf("ungrouped project carries spaceSlug %q; want empty", got)
	}
}

func TestProjectsListingGroupsBySpace(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	ctx := context.Background()

	// Three spaces (position drives bucket order, then name) + loose
	// projects; members get assigned via space_id.
	exec := func(q string, as ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), as...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('zeta', 'zeta', 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('alpha', 'alpha', 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('mid', 'mid', 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('root-a', 'root-a', 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('root-b', 'root-b', 1)`)
	seedSpaceRow(t, s, "sp-late", "Zed Late", 20)
	seedSpaceRow(t, s, "sp-early", "Alpha Early", 0)
	exec(`UPDATE projects SET space_id = 'sp-early' WHERE id IN ('zeta', 'alpha')`)
	exec(`UPDATE projects SET space_id = 'sp-late' WHERE id = 'mid'`)

	items, aerr := s.Projects(ctx, model.DefaultOrgID, "")
	if aerr != nil {
		t.Fatalf("projects: %v", aerr)
	}
	var order []string
	for _, it := range items {
		order = append(order, it.ID)
	}
	// Grouped first (space position order, id within), ungrouped LAST.
	want := []string{"alpha", "zeta", "mid", "root-a", "root-b"}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}
	// Space fields ride the rows ("" for ungrouped).
	byID := map[string]ProjectItem{}
	for _, it := range items {
		byID[it.ID] = it
	}
	if byID["alpha"].SpaceID != "sp-early" || byID["alpha"].SpaceName != "Alpha Early" {
		t.Fatalf("space fields missing: %+v", byID["alpha"])
	}
	if byID["root-a"].SpaceID != "" || byID["root-a"].SpaceName != "" {
		t.Fatalf("ungrouped project carries space fields: %+v", byID["root-a"])
	}
}
