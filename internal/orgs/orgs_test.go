// orgs package probes (openspec add-orgs-tenancy slice 3): the org CRUD
// laws, the slug grammar, the rename-forwarding storage laws
// (current-owner-wins, prune-on-yield) and the org settings tier
// (validation + secret redaction). sqlite scratch; the server-plane
// battery (routes, planes, no-leak) lives in internal/server.
package orgs

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

func testDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "orgs.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	return NewStore(testDB(t))
}

// TestOrgSlugLaws pins the naming laws: the ≤20-char DNS-label grammar
// and the reserved infra-label denylist (subdomain-mode squatting).
func TestOrgSlugLaws(t *testing.T) {
	good := []string{"a", "acme", "acme-corp", "a1", "01234567890123456789"} // the last is exactly 20
	for _, slug := range good {
		if err := ValidateOrgSlug(slug); err != nil {
			t.Errorf("good slug %q rejected: %v", slug, err)
		}
	}
	bad := map[string]string{
		"":                       "empty",
		"Acme":                   "uppercase",
		"-acme":                  "leading hyphen",
		"acme-":                  "trailing hyphen",
		"acme corp":              "space",
		"acme.corp":              "dot",
		"012345678901234567890":  "21 chars",
		"0123456789012345678901": "22 chars",
		"api":                    "reserved",
		"www":                    "reserved",
		"mcp":                    "reserved",
	}
	for slug := range bad {
		if err := ValidateOrgSlug(slug); err == nil {
			t.Errorf("bad slug %q accepted", slug)
		}
	}
}

// TestOrgCRUDLifecycle: create → read (id + slug) → rename (name, slug
// with the redirect row) → delete refusal laws.
func TestOrgCRUDLifecycle(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	rec, err := s.CreateOrg(ctx, "acme", "Acme Corp")
	if err != nil {
		t.Fatal(err)
	}
	if model.IDKind(rec.ID) != model.PrefixOrg {
		t.Fatalf("id grammar: %q", rec.ID)
	}
	if got, err := s.GetOrgBySlug(ctx, "acme"); err != nil || got.ID != rec.ID {
		t.Fatalf("get by slug: %v %v", got, err)
	}

	// duplicate slug: 409-shaped ErrSlugTaken (the seeded default org's
	// slug included)
	if _, err := s.CreateOrg(ctx, "acme", "Other"); !errors.Is(err, ErrSlugTaken) {
		t.Fatalf("duplicate slug: %v", err)
	}
	if _, err := s.CreateOrg(ctx, "default", "X"); !errors.Is(err, ErrSlugTaken) {
		t.Fatalf("default slug: %v", err)
	}

	// display-name rename: no redirect row
	renamed, err := s.UpdateOrg(ctx, rec.ID, strp("Acme Incorporated"), nil)
	if err != nil || renamed.Name != "Acme Incorporated" || renamed.Slug != "acme" {
		t.Fatalf("name rename: %v %+v", err, renamed)
	}
	if _, _, ok, _ := s.ResolveHostRedirect(ctx, "acme"); ok {
		t.Fatal("name rename must not write a host redirect")
	}

	// slug rename: the freed slug redirects to the new one
	renamed, err = s.UpdateOrg(ctx, rec.ID, nil, strp("acme-inc"))
	if err != nil || renamed.Slug != "acme-inc" {
		t.Fatalf("slug rename: %v %+v", err, renamed)
	}
	org, newSlug, ok, err := s.ResolveHostRedirect(ctx, "acme")
	if err != nil || !ok || org != rec.ID || newSlug != "acme-inc" {
		t.Fatalf("host redirect: %q %q %v %v", org, newSlug, ok, err)
	}

	// delete refusals: the seeded default org is pinned by the instance
	// consumer rows (infra stamped to it at migration seed) — the honest
	// 409 is OrgNotEmpty.
	if err := s.DeleteOrg(ctx, model.DefaultOrgID); !errors.Is(err, ErrOrgNotEmpty) {
		t.Fatalf("consumer-pinned org delete: %v", err)
	}
	// the fresh org is empty and deletable
	if err := s.DeleteOrg(ctx, rec.ID); err != nil {
		t.Fatalf("delete empty org: %v", err)
	}
	if _, err := s.GetOrg(ctx, rec.ID); !errors.Is(err, ErrOrgNotFound) {
		t.Fatalf("deleted org read: %v", err)
	}
	// the LAST-ORG guard: with the consumer rows gone, the default org is
	// the only one left — untouchable even though it now owns nothing.
	// (link_types joins the consumer class: the typed-links registry
	// seeds 3 builtin rows into the default org at migration — 00035 —
	// without this delete the census refuses with OrgNotEmpty and the
	// guard never reaches ErrLastOrg; red since b6494da3, proven at HEAD.)
	for _, q := range []string{
		`DELETE FROM notify_consumer`, `DELETE FROM tracker_consumer`, `DELETE FROM triage_consumer`,
		`DELETE FROM link_types`,
	} {
		if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(q)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteOrg(ctx, model.DefaultOrgID); !errors.Is(err, ErrLastOrg) {
		t.Fatalf("last org delete: %v", err)
	}
}

// TestOrgDeleteRefusesNonEmpty: members, projects, spaces and keys each
// pin the org — tenancy data is never silently destroyed.
func TestOrgDeleteRefusesNonEmpty(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	rec, err := s.CreateOrg(ctx, "holder", "Holder")
	if err != nil {
		t.Fatal(err)
	}
	type seed struct{ q, cleanup string }
	seeds := map[string]seed{
		"member": {`INSERT INTO org_members (user_id, org_id, role, disabled, created_at) VALUES ('usr_x', ?, 'viewer', 0, 1)`,
			`DELETE FROM org_members WHERE user_id = 'usr_x'`},
		"project": {`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('pro_x', ?, 'p', 'p', 1)`,
			`DELETE FROM projects WHERE id = 'pro_x'`},
		"space": {`INSERT INTO spaces (id, org_id, slug, name, created_at) VALUES ('spc_x', ?, 'sp', 'sp', 1)`,
			`DELETE FROM spaces WHERE id = 'spc_x'`},
		"key": {`INSERT INTO api_keys (id, org_id, name, key_hash, created_at) VALUES ('key_x', ?, 'k', 'h', 1)`,
			`DELETE FROM api_keys WHERE id = 'key_x'`},
	}
	// the member seed needs the user row first (the FK)
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO users (id, login, created_at) VALUES ('usr_x', 'probe', 1)`)); err != nil {
		t.Fatal(err)
	}
	for name, seed := range seeds {
		if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(seed.q), rec.ID); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		if err := s.DeleteOrg(ctx, rec.ID); !errors.Is(err, ErrOrgNotEmpty) {
			t.Fatalf("delete with %s: %v", name, err)
		}
		if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(seed.cleanup)); err != nil {
			t.Fatal(err)
		}
	}
	// empty again: deletable
	if err := s.DeleteOrg(ctx, rec.ID); err != nil {
		t.Fatalf("delete after cleanup: %v", err)
	}
}

// TestOrgMembersRoster: the governance list carries roles + door state.
func TestOrgMembersRoster(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO users (id, login, display_name, email, created_at) VALUES
		('usr_a', 'a', 'Alice', 'a@x.io', 1), ('usr_b', 'b', 'Bob', 'b@x.io', 1)`)
	must(`INSERT INTO org_members (user_id, org_id, role, disabled, created_at) VALUES
		('usr_a', ?, 'owner', 0, 5), ('usr_b', ?, 'viewer', 1, 6)`, model.DefaultOrgID, model.DefaultOrgID)
	rows, err := s.ListMembers(ctx, model.DefaultOrgID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].UserID != "usr_a" || rows[0].Role != "owner" ||
		rows[1].UserID != "usr_b" || !rows[1].Disabled {
		t.Fatalf("roster: %+v", rows)
	}
}

func strp(v string) *string { return &v }

// TestOrgRenameRedirectNeverCrossesOrgs pins the slice-3 review MUST 1
// repro verbatim: org1 renames aaa→bbb→ccc, then org2 is created AS
// bbb. The stale host 'aaa' must resolve to ORG1's current slug (ccc)
// — never to 'bbb', which is now ORG2's live host.
func TestOrgRenameRedirectNeverCrossesOrgs(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	org1, err := s.CreateOrg(ctx, "aaa", "Org One")
	if err != nil {
		t.Fatal(err)
	}
	for _, to := range []string{"bbb", "ccc"} {
		if _, err := s.UpdateOrg(ctx, org1.ID, nil, strp(to)); err != nil {
			t.Fatalf("rename to %s: %v", to, err)
		}
	}
	org2, err := s.CreateOrg(ctx, "bbb", "Org Two")
	if err != nil {
		t.Fatal(err)
	}
	if org1.ID == org2.ID {
		t.Fatal("org2 == org1")
	}

	// THE LAW: the stale host resolves to org1's CURRENT slug — or
	// misses outright — but NEVER forwards into org2's label.
	org, newSlug, ok, err := s.ResolveHostRedirect(ctx, "aaa")
	if err != nil {
		t.Fatal(err)
	}
	if !ok || org != org1.ID || newSlug != "ccc" {
		t.Fatalf("stale host 'aaa' resolves to (%q, %q, %v) — want (%q, %q, true); it must NEVER answer org2's slug bbb",
			org, newSlug, ok, org1.ID, "ccc")
	}
	// and never org2, structurally: no redirect row may name org2 or
	// its slug as a target of another org's history.
	if org, _, ok, _ := s.ResolveHostRedirect(ctx, "bbb"); ok || org == org2.ID {
		t.Fatalf("'bbb' (org2's live host) still redirects: (%q, %v)", org, ok)
	}

	// The repoint law generalizes: EVERY alias the org still owns
	// follows it to the current slug on each rename. ('bbb' is gone
	// for org1 — org2's claim pruned that alias, current-owner-wins.)
	if _, err := s.UpdateOrg(ctx, org1.ID, nil, strp("ddd")); err != nil {
		t.Fatalf("rename to ddd: %v", err)
	}
	for _, old := range []string{"aaa", "ccc"} {
		org, newSlug, ok, err := s.ResolveHostRedirect(ctx, old)
		if err != nil || !ok || org != org1.ID || newSlug != "ddd" {
			t.Fatalf("alias %q after rename to ddd: (%q, %q, %v, %v)", old, org, newSlug, ok, err)
		}
	}
}

// TestOrgDeleteRefusesLinkTemplatesRow pins the slice-3 review MUST 2:
// an org owning ONLY a non-member, non-project org-stamped row (the
// reviewer's probe: link_templates) must refuse deletion with the
// honest ErrOrgNotEmpty — never leak the schema's FOREIGN KEY
// refusal through as a raw error.
func TestOrgDeleteRefusesLinkTemplatesRow(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	rec, err := s.CreateOrg(ctx, "linky", "Linky")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO link_templates (name, org_id, scope, url_template)
		 VALUES ('probe', ?, 'run', 'https://x.test/{run}')`), rec.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteOrg(ctx, rec.ID); !errors.Is(err, ErrOrgNotEmpty) {
		t.Fatalf("link_templates-only org delete: %v", err)
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM link_templates WHERE name = 'probe'`)); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteOrg(ctx, rec.ID); err != nil {
		t.Fatalf("delete after cleanup: %v", err)
	}
}

// TestOrgDeleteOwnFootprintGoesWithOrg pins the census exclusion list:
// the org's OWN rows (settings tier, rename redirects, audit trail)
// never pin the org — they are deleted WITH it (the documented
// own-footprint law; the slice-3 owner-attention ledger keeps that
// behavior).
func TestOrgDeleteOwnFootprintGoesWithOrg(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	rec, err := s.CreateOrg(ctx, "footy", "Footy")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSetting(ctx, rec.ID, "ui.theme", "dark", "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateOrg(ctx, rec.ID, nil, strp("footy-two")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO audit_log (id, org_id, actor, action, created_at) VALUES ('aud_x', ?, 'admin', 'probe', 1)`), rec.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteOrg(ctx, rec.ID); err != nil {
		t.Fatalf("own-footprint-only org delete: %v", err)
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM org_settings WHERE org_id = ?`,
		`SELECT COUNT(*) FROM org_host_redirects WHERE org_id = ?`,
		`SELECT COUNT(*) FROM audit_log WHERE org_id = ?`,
	} {
		var n int
		if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(q), rec.ID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("own footprint survived the delete: %q -> %d (%v)", q, n, err)
		}
	}
}
