// Project/space URL-grammar seam probes (openspec add-orgs-tenancy
// slice 4, tasks 4.1/4.2): the id-first priority law, slug-in-scope
// resolution, the wrong-space heal, the ambiguity surface, the
// reserved general segment, and the stale-slug history fallback —
// the storage seam middleware_orgurl.go consumes over the wire (the
// wire conformance lives in internal/server/it_orgs_url_test.go).
package orgs

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

func urlTestStore(t *testing.T) *Store {
	t.Helper()
	d, err := db.Open(t.Context(), "sqlite://"+filepath.Join(t.TempDir(), "urlseam.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := d.EnsureDefaultOrg(t.Context()); err != nil {
		t.Fatal(err)
	}
	return NewStore(d)
}

func (s *Store) urlSeed(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(q), args...); err != nil {
		t.Fatalf("seed: %v\n  %s", err, q)
	}
}

// TestValidateSpaceSegment pins the reserved-segment law: "general" is
// the URL grammar's NULL-space name and never a space's own slug.
func TestValidateSpaceSegment(t *testing.T) {
	if err := ValidateSpaceSegment(GeneralSegment); err == nil {
		t.Error("general must be reserved")
	}
	for _, ok := range []string{"", "core", "platform", "general-2"} {
		if err := ValidateSpaceSegment(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
}

// TestLookupProjectSegmentPriority pins the resolver's order: the ID
// resolves first (a segment that IS a live project's id never falls
// through to a same-named slug), then the slug in scope, then
// org-wide (the wrong-space heal), then history, then the honest miss.
func TestLookupProjectSegmentPriority(t *testing.T) {
	s := urlTestStore(t)
	org := model.DefaultOrgID
	// P has a DIFFERENT id and slug; Q's slug equals P's ID (the
	// collision the priority law must survive: id wins).
	s.urlSeed(t, `INSERT INTO projects (id, org_id, slug, name, created_at)
		VALUES ('pro_seam_p', ?, 'web-shop', 'P', 1)`, org)
	s.urlSeed(t, `INSERT INTO projects (id, org_id, slug, name, created_at)
		VALUES ('pro_seam_q', ?, 'pro_seam_p', 'Q', 2)`, org)

	refs, err := s.LookupProjectSegment(t.Context(), org, nil, "pro_seam_p")
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 1 || refs[0].ProjectID != "pro_seam_p" {
		t.Fatalf("id-first: got %+v want pro_seam_p", refs)
	}
	refs, err = s.LookupProjectSegment(t.Context(), org, nil, "web-shop")
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 1 || refs[0].ProjectID != "pro_seam_p" || refs[0].Slug != "web-shop" {
		t.Fatalf("slug: got %+v", refs)
	}
	// A foreign-org id is a miss (the tenancy law at the seam).
	s.urlSeed(t, `INSERT INTO orgs (id, slug, name, created_at) VALUES ('org_seam_b', 'seam-b', 'B', 0)`)
	if refs, err = s.LookupProjectSegment(t.Context(), "org_seam_b", nil, "pro_seam_p"); err != nil || len(refs) != 0 {
		t.Fatalf("foreign-org id: refs=%d err=%v want the miss", len(refs), err)
	}
	// A genuine miss stays empty (no history row).
	if refs, err = s.LookupProjectSegment(t.Context(), org, nil, "ghost"); err != nil || len(refs) != 0 {
		t.Fatalf("ghost: refs=%d err=%v", len(refs), err)
	}
}

// TestLookupProjectSegmentScopeHeal pins the spaced-shape laws: the
// slug resolves in the named scope first; a scoped miss heals
// org-wide (rule 5's mismatch → canonical redirect — the project
// moved spaces, its old-space URL keeps resolving); ambiguity
// surfaces only on the flat shape.
func TestLookupProjectSegmentScopeHeal(t *testing.T) {
	s := urlTestStore(t)
	org := model.DefaultOrgID
	s.urlSeed(t, `INSERT INTO spaces (id, org_id, slug, name, created_at)
		VALUES ('spc_seam_core', ?, 'core', 'Core', 1)`, org)
	s.urlSeed(t, `INSERT INTO spaces (id, org_id, slug, name, created_at)
		VALUES ('spc_seam_extra', ?, 'extra', 'Extra', 1)`, org)
	s.urlSeed(t, `INSERT INTO projects (id, org_id, slug, name, space_id, created_at)
		VALUES ('pro_seam_g', ?, 'shared', 'G', 'spc_seam_core', 1)`, org)
	s.urlSeed(t, `INSERT INTO projects (id, org_id, slug, name, space_id, created_at)
		VALUES ('pro_seam_h', ?, 'shared', 'H', 'spc_seam_extra', 1)`, org)
	s.urlSeed(t, `INSERT INTO projects (id, org_id, slug, name, created_at)
		VALUES ('pro_seam_u', ?, 'solo', 'U', 1)`, org)

	core := SpaceSegment{SpaceID: "spc_seam_core"}
	general := SpaceSegment{}
	refs, err := s.LookupProjectSegment(t.Context(), org, &core, "shared")
	if err != nil || len(refs) != 1 || refs[0].ProjectID != "pro_seam_g" {
		t.Fatalf("scoped slug: refs=%+v err=%v", refs, err)
	}
	// The ungrouped scope (the general segment): solo lives there.
	refs, err = s.LookupProjectSegment(t.Context(), org, &general, "solo")
	if err != nil || len(refs) != 1 || refs[0].ProjectID != "pro_seam_u" {
		t.Fatalf("general scope: refs=%+v err=%v", refs, err)
	}
	// WRONG-SPACE HEAL: shared under the general (ungrouped) scope
	// resolves org-wide — the project is live elsewhere, the URL heals.
	refs, err = s.LookupProjectSegment(t.Context(), org, &general, "shared")
	if err != nil || len(refs) != 2 {
		t.Fatalf("wrong-space heal: refs=%d err=%v want the org-wide pair (the URL layer heals unambiguous, the picker eats ambiguous)", len(refs), err)
	}
	// Ambiguity surfaces ONLY on the flat shape (and the wrong-space
	// fall-through keeps it: never a guess which space owns a name).
	if refs, err = s.LookupProjectSegment(t.Context(), org, nil, "shared"); err != nil || len(refs) != 2 {
		t.Fatalf("flat ambiguity: refs=%d err=%v want 2", len(refs), err)
	}
	// An id segment resolves under ANY scope (ids are the truth
	// wherever the URL put them).
	refs, err = s.LookupProjectSegment(t.Context(), org, &core, "pro_seam_u")
	if err != nil || len(refs) != 1 || refs[0].ProjectID != "pro_seam_u" {
		t.Fatalf("id under a scope: refs=%+v err=%v", refs, err)
	}
}

// TestLookupProjectSegmentHistory pins the stale-slug heal seam: a
// segment with no current owner checks slug_history and answers the
// project FromHistory (the URL layer 301s to the ID url); a dead
// history row (project gone) is a genuine miss.
func TestLookupProjectSegmentHistory(t *testing.T) {
	s := urlTestStore(t)
	org := model.DefaultOrgID
	s.urlSeed(t, `INSERT INTO projects (id, org_id, slug, name, created_at)
		VALUES ('pro_seam_r', ?, 'renamed', 'R', 1)`, org)
	s.urlSeed(t, `INSERT INTO slug_history (org_id, kind, entity_id, old_slug, created_at)
		VALUES (?, 'project', 'pro_seam_r', 'old-name', 1)`, org)

	refs, err := s.LookupProjectSegment(t.Context(), org, nil, "old-name")
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 1 || refs[0].ProjectID != "pro_seam_r" || !refs[0].FromHistory {
		t.Fatalf("history: got %+v want pro_seam_r FromHistory", refs)
	}
	// The CURRENT owner still wins its own name (no history answer).
	if refs, err = s.LookupProjectSegment(t.Context(), org, nil, "renamed"); err != nil ||
		len(refs) != 1 || refs[0].FromHistory || refs[0].Slug != "renamed" {
		t.Fatalf("current owner: got %+v", refs)
	}
	// A dead history row (the project is gone) is a genuine miss.
	s.urlSeed(t, `DELETE FROM projects WHERE id = 'pro_seam_r'`)
	if refs, err = s.LookupProjectSegment(t.Context(), org, nil, "old-name"); err != nil || len(refs) != 0 {
		t.Fatalf("dead history: refs=%d err=%v want the miss", len(refs), err)
	}
}

// TestResolveSpaceSegmentAndGeneral pins the space-segment seam: the
// reserved general segment is the NULL space (never a live lookup), a
// live slug resolves, a stale slug forwards (Stale) — and a slugless
// space row stays outside the namespace.
func TestResolveSpaceSegmentAndGeneral(t *testing.T) {
	s := urlTestStore(t)
	org := model.DefaultOrgID
	s.urlSeed(t, `INSERT INTO spaces (id, org_id, slug, name, created_at)
		VALUES ('spc_seam_a', ?, 'core', 'Core', 1)`, org)

	if seg, ok, err := s.ResolveSpaceSegment(t.Context(), org, GeneralSegment); err != nil || !ok ||
		seg.SpaceID != "" || seg.Stale {
		t.Fatalf("general: got %+v ok=%v err=%v", seg, ok, err)
	}
	if seg, ok, err := s.ResolveSpaceSegment(t.Context(), org, "core"); err != nil || !ok ||
		seg.SpaceID != "spc_seam_a" || seg.Stale {
		t.Fatalf("live: got %+v ok=%v err=%v", seg, ok, err)
	}
	if _, ok, err := s.ResolveSpaceSegment(t.Context(), org, "ghost"); err != nil || ok {
		t.Fatalf("ghost: ok=%v err=%v", ok, err)
	}
	// RESERVED: a hand-seeded space owning the slug "general" (bypassing
	// the creation seam) still never shadows the NULL-space segment.
	s.urlSeed(t, `INSERT INTO spaces (id, org_id, slug, name, created_at)
		VALUES ('spc_seam_gen', ?, 'general', 'General', 1)`, org)
	if seg, ok, err := s.ResolveSpaceSegment(t.Context(), org, GeneralSegment); err != nil || !ok ||
		seg.SpaceID != "" || seg.Stale {
		t.Fatalf("reserved general with a squatting space row: got %+v ok=%v err=%v", seg, ok, err)
	}
	s.urlSeed(t, `DELETE FROM spaces WHERE id = 'spc_seam_gen'`)
	// A renamed space: core → platform, the old label forwards STALE.
	s.urlSeed(t, `UPDATE spaces SET slug = 'platform' WHERE id = 'spc_seam_a'`)
	s.urlSeed(t, `INSERT INTO slug_history (org_id, kind, entity_id, old_slug, created_at)
		VALUES (?, 'space', 'spc_seam_a', 'core', 1)`, org)
	if seg, ok, err := s.ResolveSpaceSegment(t.Context(), org, "core"); err != nil || !ok ||
		seg.SpaceID != "spc_seam_a" || !seg.Stale {
		t.Fatalf("stale space: got %+v ok=%v err=%v", seg, ok, err)
	}
}

// TestOrgUsesSpacesAndSegmentFor pins the org-level uniformity switch
// (the adoption flip's one read) and the canonical segment renderer.
func TestOrgUsesSpacesAndSegmentFor(t *testing.T) {
	s := urlTestStore(t)
	org := model.DefaultOrgID
	if used, err := s.OrgUsesSpaces(t.Context(), org); err != nil || used {
		t.Fatalf("no spaces: used=%v err=%v", used, err)
	}
	if seg, ok, err := s.SpaceSegmentFor(t.Context(), org, ""); err != nil || !ok || seg != GeneralSegment {
		t.Fatalf("ungrouped segment: %q ok=%v err=%v", seg, ok, err)
	}
	s.urlSeed(t, `INSERT INTO spaces (id, org_id, slug, name, created_at)
		VALUES ('spc_seam_z', ?, 'zero', 'Zero', 1)`, org)
	if used, err := s.OrgUsesSpaces(t.Context(), org); err != nil || !used {
		t.Fatalf("with spaces: used=%v err=%v", used, err)
	}
	if seg, ok, err := s.SpaceSegmentFor(t.Context(), org, "spc_seam_z"); err != nil || !ok || seg != "zero" {
		t.Fatalf("space segment: %q ok=%v err=%v", seg, ok, err)
	}
	// A vanished space row renders general (ok=false — the caller heals).
	if seg, ok, err := s.SpaceSegmentFor(t.Context(), org, "spc_gone"); err != nil || ok || seg != GeneralSegment {
		t.Fatalf("vanished space: %q ok=%v err=%v", seg, ok, err)
	}
}
