package auth

import (
	"context"
	"errors"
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
	u, err := s.CreateUser(ctx, NewUser{Login: login})
	if err != nil {
		t.Fatal(err)
	}
	for proj, role := range roles {
		if err := s.SetUserProjectRole(ctx, u.ID, proj, role, "", "test"); err != nil {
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
	ed := principalWith(t, s, "editor-viewer", map[string]string{"alpha": RoleEditor, "beta": RoleViewer})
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

	// Foreign projects refuse with the project named.
	_, _, err = patCeiling(ed, nil, []string{"alpha", "ghost"})
	if !errors.Is(err, ErrPATProjectForeign) || !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("foreign project = %v, want ErrPATProjectForeign naming ghost", err)
	}

	// Malformed scope shape refuses (parse error).
	if _, _, err := patCeiling(ed, []string{"nope"}, nil); err == nil {
		t.Fatal("malformed scope accepted")
	}

	// Role-less users: nothing to delegate.
	roleless := principalWith(t, s, "roleless", nil)
	if _, _, err := patCeiling(roleless, nil, nil); !errors.Is(err, ErrPATNoProjects) {
		t.Fatalf("role-less mint = %v, want ErrPATNoProjects", err)
	}

	// Non-user principals cannot mint PATs at all.
	if _, _, err := patCeiling(adminPrincipal(KindAdmin), nil, nil); !errors.Is(err, ErrPATNotUser) {
		t.Fatalf("admin-token mint = %v, want ErrPATNotUser", err)
	}

	// Global admins mint anything, including unrestricted tokens.
	ga := &Principal{Kind: KindUser, ID: "ga", GlobalAdmin: true, Scopes: ScopeSet{ScopeAll}}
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
	keys := NewKeyStore(d, []byte("pepper"))
	ctx := context.Background()

	ed := principalWith(t, users, "pat-minter", map[string]string{"alpha": RoleEditor, "beta": RoleViewer})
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
	// minted powers — the middleware wraps it into the KindKey principal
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
