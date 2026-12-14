package auth

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

// principalWith builds a user principal through the real resolution path
// (roles per project via direct assignment).
func principalWith(t *testing.T, s *UserStore, login string, roles map[string]string) *Principal {
	t.Helper()
	ctx := context.Background()
	for proj := range roles {
		seedProject(t, s, proj)
	}
	u, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: login})
	if err != nil {
		t.Fatal(err)
	}
	for proj, role := range roles {
		if err := s.SetUserProjectRole(ctx, "", u.ID, proj, role, "", "test"); err != nil {
			t.Fatal(err)
		}
	}
	p, err := s.PrincipalFor(ctx, u.ID)
	if err != nil || p == nil {
		t.Fatalf("principal: %v %v", p, err)
	}
	return p
}

// TestPATCeiling pins the mint-time cap: excess scopes REFUSE (400 path)
// naming the scope, omitted scopes become the intersection across the
// token's projects, foreign projects refuse, role-less users have
// nothing to delegate, and global admins may mint anything.
func TestPATCeiling(t *testing.T) {
	s := NewUserStore(testDB(t))
	installFirstUser(t, s)
	ed := principalWith(t, s, "editor-viewer", map[string]string{"alpha": RoleDeveloper, "beta": RoleViewer})
	has := func(list []string, want string) bool {
		for _, v := range list {
			if v == want {
				return true
			}
		}
		return false
	}

	// Omitted scopes, all projects: intersection = the viewer bundle only.
	scopes, projects, err := patCeiling(ed, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !has(scopes, "read:*") || has(scopes, "defects:write") {
		t.Fatalf("default intersection = %v, want viewer-only", scopes)
	}
	if len(projects) != 2 || projects[0] != "alpha" || projects[1] != "beta" {
		t.Fatalf("default projects = %v", projects)
	}

	// Omitted scopes, narrowed to alpha: the full editor bundle.
	scopes, _, err = patCeiling(ed, nil, []string{"alpha"})
	if err != nil {
		t.Fatal(err)
	}
	if !has(scopes, "defects:write") || !has(scopes, "requirements:write") {
		t.Fatalf("alpha-only intersection = %v, want the editor bundle", scopes)
	}

	// Explicit scopes within the ceiling pass; beyond it refuse.
	if _, _, err := patCeiling(ed, []string{"defects:write"}, []string{"alpha"}); err != nil {
		t.Fatalf("in-ceiling scope refused: %v", err)
	}
	for _, tc := range []struct {
		scopes   []string
		projects []string
	}{
		{[]string{"defects:write"}, nil},                    // beta (viewer) can't write defects
		{[]string{"defects:write"}, []string{"beta"}},       // not in beta
		{[]string{"users:write"}, []string{"alpha"}},        // admin resource
		{[]string{"*"}, []string{"alpha"}},                  // the wildcard
		{[]string{"read:*", "project-settings:write"}, nil}, // maintainer-only scope
	} {
		_, _, err := patCeiling(ed, tc.scopes, tc.projects)
		if !errors.Is(err, ErrPATScopeExcess) {
			t.Fatalf("scopes %v projects %v = %v, want ErrPATScopeExcess", tc.scopes, tc.projects, err)
		}
		if err != nil && !strings.Contains(err.Error(), "project-settings:write") && tc.scopes[0] == "read:*" {
			t.Fatalf("excess error must name the scope: %v", err)
		}
	}

	// Readable narrower scopes are fine (the alias path).
	if _, _, err := patCeiling(ed, []string{"testruns:read"}, nil); err != nil {
		t.Fatalf("narrow read refused: %v", err)
	}

	// ORG-MEMBER NARROWING (add-rbac-model): every org project is the
	// member's to name — the org gate owns the boundary at use, and a
	// ghost project is an inert 404 there (byte-identical to any unknown
	// project probe — the server battery pins it). The refusal survives
	// only for principals WITHOUT org reach (the override-only shape).
	if _, _, err := patCeiling(ed, nil, []string{"alpha", "ghost"}); err != nil {
		t.Fatalf("org member narrowing refused in-org naming: %v", err)
	}
	overrideOnly := &Principal{Kind: KindUser, ID: "ov", OrgID: model.DefaultOrgID,
		Projects: []string{"alpha"}, ProjectScopes: map[string]ScopeSet{"alpha": mustScopes("read:*")}}
	if _, _, err := patCeiling(overrideOnly, nil, []string{"alpha", "ghost"}); !errors.Is(err, ErrPATProjectForeign) || !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("foreign project = %v, want ErrPATProjectForeign naming ghost", err)
	}

	// Malformed scope shape refuses (parse error).
	if _, _, err := patCeiling(ed, []string{"nope"}, nil); err == nil {
		t.Fatal("malformed scope accepted")
	}

	// Override-less MEMBERS (add-rbac-model): the org viewer default is
	// real delegated power — an org-wide read-only token. The nothing-to-
	// delegate refusal survives for principals with NO org reach at all.
	roleless := principalWith(t, s, "roleless", nil)
	defScopes, defProjects, err := patCeiling(roleless, nil, nil)
	if err != nil || !has(defScopes, "read:*") || has(defScopes, "defects:write") || len(defProjects) != 0 {
		t.Fatalf("member default mint = %v %v %v, want the org viewer bundle org-wide", defScopes, defProjects, err)
	}
	doorless := &Principal{Kind: KindUser, ID: "nd", OrgID: model.DefaultOrgID}
	if _, _, err := patCeiling(doorless, nil, nil); !errors.Is(err, ErrPATNoProjects) {
		t.Fatalf("membership-less mint = %v, want ErrPATNoProjects", err)
	}

	// Non-user principals cannot mint PATs at all.
	if _, _, err := patCeiling(adminPrincipal(KindAdmin), nil, nil); !errors.Is(err, ErrPATNotUser) {
		t.Fatalf("admin-token mint = %v, want ErrPATNotUser", err)
	}

	// Global admins mint anything, including unrestricted tokens.
	ga := &Principal{Kind: KindUser, ID: "ga", InstanceAdmin: true, Scopes: ScopeSet{ScopeAll}}
	scopes, projects, err = patCeiling(ga, nil, nil)
	if err != nil || !has(scopes, "*") || projects != nil {
		t.Fatalf("global-admin default = %v %v %v", scopes, projects, err)
	}
	if _, _, err := patCeiling(ga, []string{"users:write"}, nil); err != nil {
		t.Fatalf("global-admin explicit refused: %v", err)
	}
}

// TestPATMintAndUse pins the store round-trip: the minted PAT is an
// ordinary key (KindKey principal with the capped scopes + projects,
// created_by = the minter), the me-plane list filters on ownership, and
// revocation is ownership-bound.
func TestPATMintAndUse(t *testing.T) {
	d := testDB(t)
	users := NewUserStore(d)
	installFirstUser(t, users)
	keys := NewKeyStore(d, []byte("pepper"))
	ctx := context.Background()

	ed := principalWith(t, users, "pat-minter", map[string]string{"alpha": RoleDeveloper, "beta": RoleViewer})
	token, rec, err := keys.MintPAT(ctx, ed, "my laptop", []string{"defects:write"}, []string{"alpha"})
	if err != nil {
		t.Fatal(err)
	}
	if rec.CreatedBy != ed.Actor() || rec.CreatedBy != "user:"+ed.ID {
		t.Fatalf("created_by = %q, want the minter actor", rec.CreatedBy)
	}
	if len(rec.Projects) != 1 || rec.Projects[0] != "alpha" {
		t.Fatalf("projects = %v, want [alpha]", rec.Projects)
	}
	// The PAT authenticates as an ordinary key RECORD with exactly the
	// minted powers - the middleware wraps it into the KindKey principal
	// (pinned end-to-end in internal/server it_users_test.go).
	kr := keys.Authenticate(token)
	if kr == nil || kr.ID != rec.ID {
		t.Fatalf("pat authenticate: %+v", kr)
	}
	if !kr.Grants(Scope{"defects", "write"}) || kr.Grants(Scope{"requirements", "write"}) || kr.Grants(Scope{"users", "write"}) {
		t.Fatalf("pat scopes drifted from the ceiling: %v", kr.Scopes)
	}
	if len(kr.Projects) != 1 || kr.Projects[0] != "alpha" {
		t.Fatalf("pat projects drifted: %v", kr.Projects)
	}

	// List filters on the minter.
	mine, err := keys.ListPATs(ctx, ed)
	if err != nil || len(mine) != 1 || mine[0].ID != rec.ID {
		t.Fatalf("listPATs: %v %+v", err, mine)
	}
	other := principalWith(t, users, "other-minter", map[string]string{"alpha": RoleViewer})
	if mine, err = keys.ListPATs(ctx, other); err != nil || len(mine) != 0 {
		t.Fatalf("foreign listPATs = %v %v, want none", mine, err)
	}

	// Revocation is ownership-bound: a foreign principal cannot revoke,
	// the minter can, and unknown ids answer false without an oracle.
	if ok, err := keys.RevokePAT(ctx, other, rec.ID); err != nil || ok {
		t.Fatalf("foreign revoke = %v %v, want (false,nil)", ok, err)
	}
	if ok, _ := keys.RevokePAT(ctx, ed, "nope"); ok {
		t.Fatal("unknown revoke reported success")
	}
	if ok, err := keys.RevokePAT(ctx, ed, rec.ID); err != nil || !ok {
		t.Fatalf("own revoke = %v %v", ok, err)
	}
	if keys.Authenticate(token) != nil {
		t.Fatal("revoked PAT still authenticates")
	}

	// Excess scopes refuse through the store path too.
	if _, _, err := keys.MintPAT(ctx, ed, "greedy", []string{"users:write"}, nil); !errors.Is(err, ErrPATScopeExcess) {
		t.Fatalf("excess mint = %v", err)
	}
}

// TestPATCeilingAdminPlaneWildcardRefused is the run-4 HIGH regression
// (auth-pat-ceiling-project-wildcard-mints-global-plane-scopes): a
// delegated project/space admin's role-sourced wildcard (`*`) covers
// PROJECT routes only - the ceiling must refuse to flatten it into
// explicit admin-plane (KindGlobal) scopes on a PAT, or the delegated
// admin self-mints tokens (users:write, keys:write, …) that the
// middleware's KindGlobal wildcard gate deliberately admits as
// admin-issued narrow grants (demonstrated: full instance takeover via
// POST /api/v1/admin/users with is_admin=true).
func TestPATCeilingAdminPlaneWildcardRefused(t *testing.T) {
	s := NewUserStore(testDB(t))
	installFirstUser(t, s)
	pa := principalWith(t, s, "delegated-admin", map[string]string{"alpha": RoleAdmin})

	// Fixture sanity: exactly the attack shape - the flat wildcard in the
	// assigned project, WITHOUT the global-admin flag.
	if pa.InstanceAdmin || !pa.ProjectScopes["alpha"].Grants(ScopeAll) {
		t.Fatalf("fixture drifted: InstanceAdmin=%v alpha=%v", pa.InstanceAdmin, pa.ProjectScopes["alpha"])
	}

	// Every admin-plane resource, both actions and the action-wildcard
	// shape: the wildcard must NOT certify any of them onto a PAT.
	for _, sc := range []string{
		"users:write", "users:read", "keys:write", "keys:read", "keys:*",
		"settings:write", "settings:read", "spaces:write", "spaces:read",
		"audit:read", "config:read", "config:write", "usage:read",
		"notify:read", "notify:write", "virtual-projects:read",
		"groups:write", "groups:read", "plugins:read", "plugins:write",
		// Partial wildcards (fix round: the reviewer's empirical
		// bypass - resource "*" slipped past adminResources and the
		// role wildcard certified it).
		"*:write", "*:read", "*:*", "*:users",
	} {
		_, _, err := patCeiling(pa, []string{sc}, []string{"alpha"})
		if !errors.Is(err, ErrPATScopeExcess) {
			t.Errorf("project-admin mint %q = %v, want ErrPATScopeExcess", sc, err)
			continue
		}
		if !strings.Contains(err.Error(), sc) {
			t.Errorf("refusal must name the scope %q: %v", sc, err)
		}
	}

	// The store path (the HTTP mint entry) refuses identically - admin
	// scopes AND partial wildcards (fix round).
	keys := NewKeyStore(s.d, []byte("pepper"))
	for _, sc := range []string{"users:write", "keys:write", "settings:write", "audit:read", "*:write", "*:read", "*"} {
		if _, _, err := keys.MintPAT(context.Background(), pa, "ci", []string{sc}, []string{"alpha"}); !errors.Is(err, ErrPATScopeExcess) {
			t.Errorf("store mint %q = %v, want ErrPATScopeExcess", sc, err)
		}
	}

	// A space grant with role admin fills the same wildcard into every
	// member project (users.go space lane) - same refusal.
	seedSpace(t, s, "sp1")
	seedProject(t, s, "beta")
	assignSeed(t, s, "beta", "sp1")
	u, err := s.CreateUser(context.Background(), NewUser{Org: model.DefaultOrgID, Login: "space-admin"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetUserSpaceRole(context.Background(), model.DefaultOrgID, u.ID, "sp1", RoleAdmin, "", "test"); err != nil {
		t.Fatal(err)
	}
	spa, err := s.PrincipalFor(context.Background(), u.ID)
	if err != nil || spa == nil {
		t.Fatalf("space-admin principal: %v %v", spa, err)
	}
	if !spa.ProjectScopes["beta"].Grants(ScopeAll) {
		t.Fatalf("space grant did not fill the wildcard: %v", spa.ProjectScopes["beta"])
	}
	if _, _, err := patCeiling(spa, []string{"users:write"}, []string{"beta"}); !errors.Is(err, ErrPATScopeExcess) {
		t.Fatalf("space-admin mint users:write = %v, want ErrPATScopeExcess", err)
	}

	// Legit mints unaffected: project-plane scopes through the wildcard
	// still pass (the admin really is admin INSIDE the project).
	for _, sc := range []string{"read:*", "defects:write", "project-settings:write", "testruns:hide"} {
		if _, _, err := patCeiling(pa, []string{sc}, []string{"alpha"}); err != nil {
			t.Errorf("legit project scope %q refused: %v", sc, err)
		}
	}
	// The global-admin flag keeps minting admin-plane scopes (the only
	// user lane that legitimately can).
	ga := &Principal{Kind: KindUser, ID: "ga", InstanceAdmin: true, Scopes: ScopeSet{ScopeAll}}
	if _, _, err := patCeiling(ga, []string{"users:write"}, nil); err != nil {
		t.Fatalf("global-admin users:write mint refused: %v", err)
	}
}

// TestPATWildcardMintContainedAtMiddleware pins the containment layers
// of the fix-round bypass: a project-admin cannot REQUEST any
// *-resource scope at the ceiling (the mint itself refuses), and even a
// hand-crafted project-scoped star key - the full wildcard OR a partial
// `*:write` - never opens the admin plane over the real middleware (the
// KindGlobal star gate; admin-issued narrow non-star keys keep their
// documented meaning there).
func TestPATWildcardMintContainedAtMiddleware(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	users := NewUserStore(storeOf(mw).d)
	installFirstUser(t, users)
	pa := principalWith(t, users, "delegated-admin", map[string]string{"alpha": RoleAdmin})
	// The reviewer's probe shape: mint `*:write` as the project-admin →
	// REFUSED at the ceiling (before the fix the token reached POST
	// /api/v1/admin/users with 200).
	if _, _, err := storeOf(mw).MintPAT(context.Background(), pa, "probe", []string{"*:write"}, []string{"alpha"}); !errors.Is(err, ErrPATScopeExcess) {
		t.Fatalf("partial-wildcard mint = %v, want ErrPATScopeExcess (no token may exist)", err)
	}
	if _, _, err := storeOf(mw).MintPAT(context.Background(), pa, "wild", []string{"*"}, []string{"alpha"}); !errors.Is(err, ErrPATScopeExcess) {
		t.Fatalf("full-wildcard mint = %v, want ErrPATScopeExcess", err)
	}
	// Belt-and-braces (the gate, not the mint): even a directly-created
	// project-scoped star key - full or partial - 403s on the KindGlobal
	// sink. Only an admin-issued GLOBAL star key (projects empty) passes.
	mk := func(scopes ...string) string {
		tok, _, err := storeOf(mw).Create(context.Background(), NewKey{
			Org:  model.DefaultOrgID,
			Name: "star", Projects: []string{"alpha"}, Scopes: scopes}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	for _, sc := range [][]string{{"*"}, {"*:write"}, {"*:read"}} {
		tok := mk(sc...)
		if resp := c.do(http.MethodPost, "/api/v1/admin/users", tok); resp.StatusCode != http.StatusForbidden {
			t.Errorf("admin plane via project-scoped %v key = %d, want 403", sc, resp.StatusCode)
		}
	}
	// The project routes still work for the star key (the minter really
	// is admin INSIDE the project - the wildcard's documented meaning).
	if resp := c.do(http.MethodGet, "/api/v1/projects/alpha/testruns", mk("*")); resp.StatusCode != http.StatusOK {
		t.Fatalf("project route via wildcard key = %d, want 200", resp.StatusCode)
	}
	// Contrast: an admin-issued GLOBAL partial-wildcard key (no project
	// bound) is a deliberate delegation and keeps reaching the plane.
	gtok, _, err := storeOf(mw).Create(context.Background(), NewKey{
		Org:  model.DefaultOrgID,
		Name: "global-star", Projects: nil, Scopes: []string{"*:write"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp := c.do(http.MethodPost, "/api/v1/admin/users", gtok); resp.StatusCode == http.StatusForbidden {
		t.Fatal("global *:write key 403'd - admin-issued delegations keep their meaning")
	}
}
