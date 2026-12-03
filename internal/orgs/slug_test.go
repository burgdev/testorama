// Slug-law probes (openspec add-orgs-tenancy slice 3, task 3.1):
// derivation, the rename bookkeeping (current-owner-wins,
// prune-on-yield) and the resolution seam (current slug first, history
// row second, genuine 404 last).
package orgs

import (
	"context"
	"errors"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

func TestSlugifyGrammar(t *testing.T) {
	cases := map[string]string{
		"Payments":        "payments",
		"Pay API!":        "pay-api",
		"  spaced  out  ": "spaced-out",
		"Ünicode—Name":    "nicode-name", // non-ASCII folds to dashes
		"A--B":            "a-b",         // dash runs fold
		"---":             "",            // no alphanumeric: refuses (caller)
	}
	for name, want := range cases {
		if got := Slugify(name); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", name, got, want)
		}
	}
	if got := Slugify(""); got != "" {
		t.Errorf("Slugify empty = %q", got)
	}
	// the cap: a 100-char name slugs to ≤ slugMax, trimmed of a trailing cut dash
	long := Slugify(stringOf('a', 100))
	if len(long) != slugMax {
		t.Fatalf("cap: %d", len(long))
	}
}

func stringOf(r byte, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = r
	}
	return string(b)
}

// seedSlugEntity inserts a bare space row with the given slug (the
// partial unique index enforces the namespace; history rides the store).
func seedSlugEntity(t *testing.T, s *Store, org, id, slug string) {
	t.Helper()
	if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
		`INSERT INTO spaces (id, org_id, slug, name, created_at) VALUES (?, ?, ?, ?, 1)`),
		id, org, slug, slug); err != nil {
		t.Fatalf("seed space %s: %v", id, err)
	}
}

// TestSlugHistoryForwardingLaws pins the storage laws:
//   - a rename records the freed slug (stale links forward);
//   - claiming a freed slug PRUNES the alias (current owner wins —
//     the alias yields, names are never locked);
//   - resolution: current owner first, history second, nothing third;
//   - a deleted entity's history dies with it (a stale link to a dead
//     entity is a genuine 404, never a forward).
func TestSlugHistoryForwardingLaws(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	org := model.DefaultOrgID

	seedSlugEntity(t, s, org, "spc_one", "one")
	seedSlugEntity(t, s, org, "spc_two", "two")

	// rename one → three: "one" becomes a forwarding alias
	if err := s.SlugRenamed(ctx, org, KindSpace, "spc_one", "one", "three"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`UPDATE spaces SET slug = 'three' WHERE id = 'spc_one'`)); err != nil {
		t.Fatal(err)
	}
	if res, ok, _ := s.resolve(t, ctx, org, "one"); !ok || res.EntityID != "spc_one" || !res.FromHistory {
		t.Fatalf("forwarding alias: %+v ok=%v", res, ok)
	}
	if res, ok, _ := s.resolve(t, ctx, org, "three"); !ok || res.EntityID != "spc_one" || res.FromHistory {
		t.Fatalf("current owner: %+v ok=%v", res, ok)
	}

	// ANOTHER space claims the freed "one": the alias yields and prunes
	// (current-owner-wins); "one" now resolves to the claimer directly.
	seedSlugEntity(t, s, org, "spc_two_half", "one")
	if err := s.ClaimSlug(ctx, org, KindSpace, "one"); err != nil {
		t.Fatal(err)
	}
	if res, ok, _ := s.resolve(t, ctx, org, "one"); !ok || res.EntityID != "spc_two_half" || res.FromHistory {
		t.Fatalf("claimed alias: %+v ok=%v", res, ok)
	}

	// a slug with no owner and no history is a genuine miss
	if _, ok, _ := s.resolve(t, ctx, org, "ghost"); ok {
		t.Fatal("ghost resolved")
	}

	// rename onto a FREE former name: idempotent re-record (spc_two:
	// two → deux; "two" becomes its forwarding alias). Renaming onto a
	// LIVE slug ("one", owned by spc_two_half) is refused by the store's
	// unique index — pinned by the spaces suite.
	if err := s.SlugRenamed(ctx, org, KindSpace, "spc_two", "two", "deux"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`UPDATE spaces SET slug = 'deux' WHERE id = 'spc_two'`)); err != nil {
		t.Fatal(err)
	}
	if res, ok, _ := s.resolve(t, ctx, org, "two"); !ok || res.EntityID != "spc_two" || !res.FromHistory {
		t.Fatalf("second rename: %+v ok=%v", res, ok)
	}
	// "one" still resolves to its CURRENT owner spc_two_half (the claim
	// pruned the stale alias during the earlier rename).
	if res, ok, _ := s.resolve(t, ctx, org, "one"); !ok || res.EntityID != "spc_two_half" || res.FromHistory {
		t.Fatalf("current owner after second rename: %+v ok=%v", res, ok)
	}

	// a deleted entity's history dies with it
	if err := s.ForgetSlugHistory(ctx, org, KindSpace, "spc_two"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.resolve(t, ctx, org, "two"); ok {
		t.Fatal("dead entity forwarded")
	}

	// kind separation: a project row with the same slug never answers a
	// space resolution (the two URL namespaces are distinct)
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('pro_x', ?, 'three', 'three', 1)`), org); err != nil {
		t.Fatal(err)
	}
	if res, ok, _ := s.resolve(t, ctx, org, "three"); !ok || res.EntityID != "spc_one" {
		t.Fatalf("kind separation: %+v ok=%v", res, ok)
	}
	if _, _, err := s.ResolveSlug(ctx, org, "bogus-kind", "three"); err == nil {
		t.Fatal("unknown kind accepted")
	}
}

func (s *Store) resolve(t *testing.T, ctx context.Context, org, slug string) (SlugResolution, bool, error) {
	t.Helper()
	return s.ResolveSlug(ctx, org, KindSpace, slug)
}

// TestHostRedirectClaimPrune: a NEW org claiming a freed host slug kills
// the stale redirect (current owner wins; the redirect table is
// best-effort, never a reservation).
func TestHostRedirectClaimPrune(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	a, err := s.CreateOrg(ctx, "alpha", "Alpha")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateOrg(ctx, a.ID, nil, strp("alpha-two")); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, _ := s.ResolveHostRedirect(ctx, "alpha"); !ok {
		t.Fatal("redirect missing")
	}
	// a new org claims the freed "alpha": the CREATE prunes the stale
	// redirect — the live owner always shadows the alias
	if _, err := s.CreateOrg(ctx, "alpha", "New Alpha"); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, _ := s.ResolveHostRedirect(ctx, "alpha"); ok {
		t.Fatal("stale redirect survived the claim")
	}
	// renaming onto a LIVE slug still refuses
	if _, err := s.UpdateOrg(ctx, a.ID, nil, strp("alpha")); !errors.Is(err, ErrSlugTaken) {
		t.Fatalf("rename onto live slug: %v", err)
	}
	// the renamed org is empty: deletable, and its redirect rows die with it
	if err := s.DeleteOrg(ctx, a.ID); err != nil {
		t.Fatalf("delete empty org: %v", err)
	}
}
