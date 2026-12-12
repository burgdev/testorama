package auth

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func seedProject(t *testing.T, s *UserStore, id string) {
	t.Helper()
	if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
		`INSERT INTO projects (id, name, description, created_at) VALUES (?, ?, '', ?)`),
		id, id, time.Now().UnixMilli()); err != nil && !isUniqueViolation(err) {
		t.Fatal(err)
	}
}

// TestRoleBundleShapes pins the five project roles as scope bundles:
// viewer ⊂ editor ⊂ maintainer, admin = *, service narrow without reads.
func TestRoleBundleShapes(t *testing.T) {
	viewer, _ := ProjectRoleScopes(RoleViewer)
	editor, _ := ProjectRoleScopes(RoleDeveloper)
	maintainer, _ := ProjectRoleScopes(RoleMaintainer)
	admin, _ := ProjectRoleScopes(RoleAdmin)
	service, _ := ProjectRoleScopes(RoleService)

	set := func(list []string) map[string]bool {
		m := map[string]bool{}
		for _, s := range list {
			m[s] = true
		}
		return m
	}
	vs, es, ms := set(viewer), set(editor), set(maintainer)
	for sc := range vs {
		if !es[sc] {
			t.Errorf("editor missing viewer scope %q", sc)
		}
	}
	for sc := range es {
		if !ms[sc] {
			t.Errorf("maintainer missing editor scope %q", sc)
		}
	}
	// Case collaboration (add-case-collaboration): editor+ roles comment
	// — the bundle carries comments:write; the viewer's read:* covers
	// comments:read only (comments is NOT an admin resource).
	if !es["comments:write"] || !ms["comments:write"] {
		t.Error("editor/maintainer bundle missing comments:write")
	}
	if vs["comments:write"] {
		t.Error("viewer bundle must not carry comments:write")
	}
	if !(&ScopeSet{Scope{Resource: "read", Action: "*"}}).Grants(Scope{Resource: "comments", Action: "read"}) {
		t.Error("read:* must cover comments:read")
	}
	if (&ScopeSet{Scope{Resource: "read", Action: "*"}}).Grants(Scope{Resource: "comments", Action: "write"}) {
		t.Error("read:* must never cover comments:write")
	}
	if !set(admin)["*"] {
		t.Errorf("admin role must carry the full wildcard, got %v", admin)
	}
	ss := set(service)
	if ss["read:*"] {
		t.Errorf("service role must not carry the read wildcard (own-run reads land with the visibility slice): %v", service)
	}
	for _, want := range []string{"results:write", "testruns:write", "imports:write", "uploads:read"} {
		if !ss[want] {
			t.Errorf("service role missing %q", want)
		}
	}
	if len(service) != 4 {
		t.Errorf("service bundle must stay narrow (the four CI-lane scopes), got %v", service)
	}
	if !BypassesStandingFilters(RoleMaintainer) || !BypassesStandingFilters(RoleAdmin) {
		t.Error("maintainer/admin must bypass standing filters")
	}
	if BypassesStandingFilters(RoleViewer) || BypassesStandingFilters(RoleDeveloper) || BypassesStandingFilters(RoleService) {
		t.Error("viewer/editor/service must NOT bypass standing filters")
	}
	if ValidProjectRole("ci") || ValidProjectRole("triager") || ValidProjectRole("") {
		t.Error("ci/triager/empty are not project roles (service replaced ci deliberately)")
	}
	for _, r := range ProjectRoles {
		if _, ok := ProjectRoleScopes(r); !ok {
			t.Errorf("ProjectRoleScopes missing its own vocabulary entry %q", r)
		}
	}
}

// TestUserCRUD pins the user row lifecycle and its guardrails: duplicate
// logins, password hashing, the admin flag, partial updates, deletes that
// cascade and clean prefs.
func TestUserCRUD(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	installFirstUser(t, s)

	u, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "Alice", DisplayName: "Alice A",
		Email: "alice@example.test", Password: "hunter2hunter2", InstanceAdmin: false})
	if err != nil {
		t.Fatal(err)
	}
	if u.Login != "alice" {
		t.Fatalf("login not normalized to lowercase: %q", u.Login)
	}
	if _, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "alice"}); !errors.Is(err, ErrLoginTaken) {
		t.Fatalf("duplicate login = %v, want ErrLoginTaken", err)
	}
	if _, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "x"}); err == nil {
		t.Fatal("short login accepted")
	}
	if _, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "ok-login", Email: "not-an-email"}); err == nil {
		t.Fatal("malformed email accepted")
	}
	if _, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "weak", Password: "short"}); err == nil {
		t.Fatal("short password accepted")
	}

	got, err := s.GetUser(ctx, u.ID)
	if err != nil || got.Login != "alice" {
		t.Fatalf("get: %v %+v", err, got)
	}
	if byLogin, err := s.GetUserByLogin(ctx, "ALICE"); err != nil || byLogin.ID != u.ID {
		t.Fatalf("get-by-login (case-insensitive): %v", err)
	}

	// Password hash is bcrypt and never leaves the store on records.
	hash, err := s.PasswordHash(ctx, u.ID)
	if err != nil || !strings.HasPrefix(hash, "$2") {
		t.Fatalf("password hash: %v %q", err, hash)
	}
	if !CheckPassword(hash, "hunter2hunter2") || CheckPassword(hash, "wrong") {
		t.Fatal("bcrypt check broken")
	}

	dis, adm := true, true
	upd, err := s.UpdateUser(ctx, u.ID, UserUpdate{DisplayName: strp("Alice Admin"),
		Email: strp("root@example.test"), Disabled: &dis, InstanceAdmin: &adm})
	if err != nil || !upd.Disabled || !upd.InstanceAdmin || upd.DisplayName != "Alice Admin" {
		t.Fatalf("update: %v %+v", err, upd)
	}
	// Admin password reset lands as a new hash.
	if _, err := s.UpdateUser(ctx, u.ID, UserUpdate{Password: "reset-password-1"}); err != nil {
		t.Fatal(err)
	}
	hash2, _ := s.PasswordHash(ctx, u.ID)
	if !CheckPassword(hash2, "reset-password-1") {
		t.Fatal("password reset did not land")
	}

	list, err := s.ListUsers(ctx, "")
	// installer + installer.second (the bootstrap absorbers) + alice.
	if err != nil || len(list) != 3 {
		t.Fatalf("list: %v %d", err, len(list))
	}

	// Delete cascades memberships/roles/sessions and cleans prefs.
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO user_prefs (principal, key, value, updated_at, updated_by) VALUES (?, 'theme', '"dark"', 1, '')`),
		"user:"+u.ID); err != nil {
		t.Fatal(err)
	}
	ok, err := s.DeleteUser(ctx, u.ID)
	if err != nil || !ok {
		t.Fatalf("delete: %v %v", ok, err)
	}
	if _, err := s.GetUser(ctx, u.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get after delete = %v, want ErrNotFound", err)
	}
	if ok, _ := s.DeleteUser(ctx, u.ID); ok {
		t.Fatal("second delete reported success")
	}
	var n int
	if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT COUNT(*) FROM user_prefs WHERE principal = ?`), "user:"+u.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("prefs not cleaned on delete: %v %d", err, n)
	}
}

func strp(s string) *string { return &s }

// installFirstUser absorbs the empty-install bootstrap (add-rbac-model
// task 1.4: the FIRST user of an empty users table is forced to
// instance_admin + org owner) so the fixture users that follow are
// created exactly as requested — and it pins the bootstrap itself on
// every call (the dedicated battery test exercises the full story).
func installFirstUser(t *testing.T, s *UserStore) {
	t.Helper()
	u, err := s.CreateUser(context.Background(), NewUser{Org: model.DefaultOrgID, Login: "installer"})
	if err != nil {
		t.Fatal(err)
	}
	if !u.InstanceAdmin || !u.IsAdmin || u.OrgRole != OrgOwner {
		t.Fatalf("first-user bootstrap did not fire: instance_admin=%v org_role=%q", u.InstanceAdmin, u.OrgRole)
	}
	// The second user is created EXACTLY as requested (no forced flags).
	plain, err := s.CreateUser(context.Background(), NewUser{Org: model.DefaultOrgID, Login: "installer.second"})
	if err != nil {
		t.Fatal(err)
	}
	if plain.InstanceAdmin || plain.OrgRole != OrgViewer {
		t.Fatalf("post-bootstrap create drifted: instance_admin=%v org_role=%q (want false/viewer)", plain.InstanceAdmin, plain.OrgRole)
	}
}

// TestGroupMembership pins groups + membership + the honest 404s.
func TestGroupMembership(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	u, _ := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "member1"})
	u2, _ := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "member2"})

	g, err := s.CreateGroup(ctx, model.DefaultOrgID, "platform", "the platform crew")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateGroup(ctx, model.DefaultOrgID, "platform", ""); !errors.Is(err, ErrGroupNameTaken) {
		t.Fatalf("duplicate group name = %v", err)
	}

	if err := s.AddMember(ctx, g.ID, u.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.AddMember(ctx, g.ID, u.ID); err != nil {
		t.Fatalf("re-add must be idempotent: %v", err)
	}
	if err := s.AddMember(ctx, g.ID, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("add unknown user = %v", err)
	}
	if err := s.AddMember(ctx, "nope", u2.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("add to unknown group = %v", err)
	}

	detail, err := s.GetGroup(ctx, "", g.ID)
	if err != nil || len(detail.Members) != 1 || detail.Members[0].ID != u.ID {
		t.Fatalf("group detail: %v %+v", err, detail)
	}
	ugs, err := s.ListUserGroups(ctx, u.ID)
	if err != nil || len(ugs) != 1 || ugs[0].Name != "platform" {
		t.Fatalf("user groups: %v %+v", err, ugs)
	}

	name := "platform-team"
	if _, err := s.UpdateGroup(ctx, g.ID, &name, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveMember(ctx, g.ID, u.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveMember(ctx, g.ID, u.ID); err != nil {
		t.Fatalf("re-remove must be idempotent: %v", err)
	}
	if ok, _ := s.DeleteGroup(ctx, g.ID); !ok {
		t.Fatal("group delete failed")
	}
	if _, err := s.GetGroup(ctx, "", g.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get after delete = %v", err)
	}
}

// TestRoleAssignment pins the per-project assignment surface: upserts,
// listing, clears, role vocabulary, standing-filter validation, and the
// project-existence guard.
func TestRoleAssignment(t *testing.T) {
	s := NewUserStore(testDB(t))
	s.ValidateFilter = func(f string) error {
		if strings.Contains(f, "!!!") {
			return errors.New("bad rsql")
		}
		return nil
	}
	ctx := context.Background()
	seedProject(t, s, "alpha")
	seedProject(t, s, "beta")
	u, _ := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "assignee"})
	g, _ := s.CreateGroup(ctx, model.DefaultOrgID, "crew", "")

	if err := s.SetGroupProjectRole(ctx, "", g.ID, "alpha", RoleViewer, "label.platform == im910", "admin"); err != nil {
		t.Fatal(err)
	}
	// Upsert: same (group, project) row changes role.
	if err := s.SetGroupProjectRole(ctx, "", g.ID, "alpha", RoleDeveloper, "", "admin"); err != nil {
		t.Fatal(err)
	}
	roles, err := s.ListGroupProjectRoles(ctx, g.ID)
	if err != nil || len(roles) != 1 || roles[0].Role != RoleDeveloper || roles[0].ProjectID != "alpha" {
		t.Fatalf("group roles: %v %+v", err, roles)
	}
	if err := s.SetGroupProjectRole(ctx, "", g.ID, "ghost", RoleViewer, "", ""); !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("role on unknown project = %v, want ErrProjectNotFound", err)
	}
	if err := s.SetGroupProjectRole(ctx, "", g.ID, "alpha", "boss", "", ""); err == nil {
		t.Fatal("unknown role accepted")
	}
	if err := s.SetGroupProjectRole(ctx, "", g.ID, "alpha", RoleViewer, "field !!!", ""); err == nil {
		t.Fatal("invalid standing filter accepted")
	}

	if err := s.SetUserProjectRole(ctx, "", u.ID, "beta", RoleMaintainer, "env.stage == prod", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetUserProjectRole(ctx, "", u.ID, "ghost", RoleViewer, "", ""); !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("user role on unknown project = %v", err)
	}
	uroles, err := s.ListUserProjectRoles(ctx, u.ID)
	if err != nil || len(uroles) != 1 || uroles[0].Role != RoleMaintainer {
		t.Fatalf("user roles: %v %+v", err, uroles)
	}
	if err := s.ClearUserProjectRole(ctx, "", u.ID, "beta"); err != nil {
		t.Fatal(err)
	}
	if uroles, _ = s.ListUserProjectRoles(ctx, u.ID); len(uroles) != 0 {
		t.Fatalf("clear left %d rows", len(uroles))
	}
}

// TestEffectiveAccessUnion pins the resolution core: group roles OR-union
// with the direct role, per-project isolation, standing-filter
// aggregation with sources, bypass flags, and the global-admin flag.
func TestEffectiveAccessUnion(t *testing.T) {
	s := NewUserStore(testDB(t))
	installFirstUser(t, s)
	ctx := context.Background()
	seedProject(t, s, "alpha")
	seedProject(t, s, "beta")

	u, _ := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "resolver"})
	g1, _ := s.CreateGroup(ctx, model.DefaultOrgID, "im910", "")
	g2, _ := s.CreateGroup(ctx, model.DefaultOrgID, "elara", "")
	gEmpty, _ := s.CreateGroup(ctx, model.DefaultOrgID, "nofilter", "")
	for _, g := range []string{g1.ID, g2.ID, gEmpty.ID} {
		if err := s.AddMember(ctx, g, u.ID); err != nil {
			t.Fatal(err)
		}
	}
	mustSet := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	mustSet(s.SetGroupProjectRole(ctx, "", g1.ID, "alpha", RoleViewer, "label.platform == im910", "admin"))
	mustSet(s.SetGroupProjectRole(ctx, "", g2.ID, "alpha", RoleDeveloper, "label.platform == elara", "admin"))
	mustSet(s.SetGroupProjectRole(ctx, "", gEmpty.ID, "alpha", RoleViewer, "", "admin"))
	// Direct maintainer in beta (bypass) + user predicate narrowing alpha.
	mustSet(s.SetUserProjectRole(ctx, "", u.ID, "beta", RoleMaintainer, "", "admin"))
	mustSet(s.SetUserProjectRole(ctx, "", u.ID, "alpha", RoleViewer, "severity != trivial", "admin"))

	ea, err := s.EffectiveAccess(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ea.InstanceAdmin {
		t.Fatal("flag should be off")
	}
	alpha := ea.Projects["alpha"]
	if alpha == nil {
		t.Fatal("no alpha access")
	}
	if len(alpha.Roles) != 2 || alpha.Roles[0] != RoleDeveloper || alpha.Roles[1] != RoleViewer {
		t.Fatalf("alpha roles = %v, want [editor viewer]", alpha.Roles)
	}
	if alpha.BypassesStandingFilters {
		t.Fatal("alpha viewer+editor must not bypass")
	}
	if !alpha.Scopes.Grants(Scope{"defects", "write"}) {
		t.Fatal("alpha editor bundle lost defects:write")
	}
	if alpha.Scopes.Grants(Scope{"project-settings", "write"}) {
		t.Fatal("alpha editor must not carry project-settings:write")
	}
	want := map[string]int{"group:" + g1.ID: 1, "group:" + g2.ID: 1, "user": 1}
	if len(alpha.StandingFilters) != 3 {
		t.Fatalf("alpha standing filters = %+v, want 3", alpha.StandingFilters)
	}
	for _, sf := range alpha.StandingFilters {
		want[sf.Source]--
	}
	for src, n := range want {
		if n != 0 {
			t.Fatalf("standing filter source %s off by %d", src, n)
		}
	}
	beta := ea.Projects["beta"]
	if beta == nil || !beta.BypassesStandingFilters {
		t.Fatalf("beta must be direct-maintainer with bypass: %+v", beta)
	}
	if _, has := ea.Projects["gamma"]; has {
		t.Fatal("phantom project in access")
	}

	// The instance flag: operations scopes, never unrestricted content
	// (add-rbac-model — membership is the content door).
	adm, _ := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "root", InstanceAdmin: true})
	eaAdm, err := s.EffectiveAccess(ctx, adm.ID)
	if err != nil || !eaAdm.InstanceAdmin || len(eaAdm.Projects) != 0 {
		t.Fatalf("instance admin: %v %+v", err, eaAdm)
	}
	p := eaAdm.Principal()
	if p.AllProjects() || !p.Grants(Scope{"settings", "read"}) || !p.Grants(Scope{"users", "write"}) || !p.BypassesStandingFilters {
		t.Fatalf("instance-admin principal: %+v", p)
	}
	// root IS a member (CreateUser writes the viewer row) — the flag plus
	// membership reads like any org viewer. THE LAW (plane 2): suspend the
	// membership and the content reach dies while the operations plane
	// stays — the flag alone is never a content pass.
	if !p.GrantsIn("alpha", Scope{"results", "read"}) {
		t.Fatal("instance admin WITH viewer membership must read org content")
	}
	suspend := true
	if _, _, err := s.SetOrgMembership(ctx, model.DefaultOrgID, adm.ID, nil, &suspend); err != nil {
		t.Fatal(err)
	}
	p2, err := s.PrincipalFor(ctx, adm.ID)
	if err != nil || p2 == nil {
		t.Fatalf("suspended instance admin: %v %v", p2, err)
	}
	if p2.GrantsIn("alpha", Scope{"results", "read"}) || !p2.Grants(Scope{"settings", "read"}) {
		t.Fatalf("suspended instance admin: content=%v settings=%v — content must die, operations stay", p2.GrantsIn("alpha", Scope{"results", "read"}), p2.Grants(Scope{"settings", "read"}))
	}
}

// TestPrincipalForProjectIsolation pins the request-principal semantics:
// role-less users see NOTHING (empty ≠ all), scopes resolve per project,
// disable/deletes kill principals, and mutations invalidate the cache.
func TestPrincipalForProjectIsolation(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	seedProject(t, s, "alpha")
	seedProject(t, s, "beta")

	installFirstUser(t, s)
	roleless, _ := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "nobody", Password: "password-1"})
	p, err := s.PrincipalFor(ctx, roleless.ID)
	if err != nil || p == nil {
		t.Fatalf("roleless principal: %v %v", p, err)
	}
	if p.AllProjects() {
		t.Fatal("an org member is never unrestricted — AllProjects stays false for every user principal")
	}
	// MEMBERSHIP IS THE DEFAULT (add-rbac-model): an override-less member
	// carries the org viewer role — every org project is reachable and
	// readable (the org gate owns the org boundary at the middleware).
	if !p.AllowedProject("alpha") || !p.GrantsIn("alpha", Scope{"results", "read"}) {
		t.Fatal("org viewer default missing: AllowedProject/GrantsIn(read) must hold for every org project")
	}
	if p.GrantsIn("alpha", Scope{"defects", "write"}) {
		t.Fatal("org viewer default must stay read-only")
	}
	// A SUSPENDED membership closes the door: no org reach at all (the
	// instance flag is the only thing that survives — operations only).
	dis := true
	if _, _, err := s.SetOrgMembership(ctx, model.DefaultOrgID, roleless.ID, nil, &dis); err != nil {
		t.Fatal(err)
	}
	pSus, err := s.PrincipalFor(ctx, roleless.ID)
	if err != nil || pSus == nil {
		t.Fatalf("suspended-membership principal: %v %v", pSus, err)
	}
	if pSus.OrgRole != "" || pSus.AllowedProject("alpha") || pSus.GrantsIn("alpha", Scope{"results", "read"}) {
		t.Fatalf("suspended membership still carries org reach: %+v", pSus)
	}

	scoped, _ := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "scoped"})
	g, _ := s.CreateGroup(ctx, model.DefaultOrgID, "editors", "")
	_ = s.AddMember(ctx, g.ID, scoped.ID)
	if err := s.SetGroupProjectRole(ctx, "", g.ID, "alpha", RoleDeveloper, "", "admin"); err != nil {
		t.Fatal(err)
	}
	p2, err := s.PrincipalFor(ctx, scoped.ID)
	if err != nil || p2 == nil {
		t.Fatal(err)
	}
	if !p2.AllowedProject("beta") || !p2.AllowedProject("alpha") {
		t.Fatalf("org member must reach every org project (the scope split lives in GrantsIn): %+v", p2)
	}
	if !p2.GrantsIn("alpha", Scope{"defects", "write"}) {
		t.Fatal("developer bundle missing in alpha")
	}
	if p2.GrantsIn("beta", Scope{"defects", "write"}) {
		t.Fatal("alpha override leaked into beta (org default is viewer: read-only)")
	}
	if p2.GrantsIn("alpha", Scope{"users", "write"}) {
		t.Fatal("developer must not reach the governance surface")
	}
	// Flat union never widens a foreign project (Grants is the union —
	// handlers must use GrantsIn, but the union at least stays truthful).
	if !p2.Grants(Scope{"defects", "write"}) {
		t.Fatal("flat union lost the granted scope")
	}

	// Assignment change invalidates the cache in-process.
	if err := s.SetGroupProjectRole(ctx, "", g.ID, "alpha", RoleViewer, "", "admin"); err != nil {
		t.Fatal(err)
	}
	p3, err := s.PrincipalFor(ctx, scoped.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p3.GrantsIn("alpha", Scope{"defects", "write"}) {
		t.Fatal("demotion to viewer kept editor scopes (cache not invalidated)")
	}

	// Disabled users resolve to nothing.
	disUser := true
	if _, err := s.UpdateUser(ctx, scoped.ID, UserUpdate{Disabled: &disUser}); err != nil {
		t.Fatal(err)
	}
	if p, err := s.PrincipalFor(ctx, scoped.ID); err != nil || p != nil {
		t.Fatalf("disabled principal = %v %v, want nil", p, err)
	}
	// Deleted too.
	if ok, _ := s.DeleteUser(ctx, scoped.ID); !ok {
		t.Fatal("delete failed")
	}
	if p, err := s.PrincipalFor(ctx, scoped.ID); err != nil || p != nil {
		t.Fatalf("deleted principal = %v %v, want nil", p, err)
	}
}

// TestSessionLifecycle pins mint → authenticate → revoke, expiry reaping,
// login (success and every refusal shape), and the logout helper.
func TestSessionLifecycle(t *testing.T) {
	d := testDB(t)
	users := NewUserStore(d)
	sess := NewSessionStore(d, []byte("pepper"), users, 0)
	ctx := context.Background()

	// The bootstrap absorber (add-rbac-model): sessioneer must be a
	// PLAIN member — the last-owner guard would otherwise refuse the
	// DISABLE at the disabled-login leg (the store law now covers the
	// user-level disable).
	installFirstUser(t, users)
	u, err := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "sessioneer", Password: "correct-horse-1"})
	if err != nil {
		t.Fatal(err)
	}
	tok, rec, err := sess.Mint(ctx, u.ID, "laptop")
	if err != nil {
		t.Fatal(err)
	}
	if !ValidTokenFormat(tok) {
		t.Fatalf("session token not key-shaped: %q", tok)
	}
	p := sess.Authenticate(ctx, tok)
	if p == nil || p.Kind != KindUser || p.ID != u.ID || p.Actor() != "user:"+u.ID {
		t.Fatalf("authenticate: %+v", p)
	}
	// Two sessions: revoke-all keeps the current one.
	tok2, _, err := sess.Mint(ctx, u.ID, "phone")
	if err != nil {
		t.Fatal(err)
	}
	list, err := sess.List(ctx, u.ID)
	if err != nil || len(list) != 2 {
		t.Fatalf("list sessions: %v %d", err, len(list))
	}
	if n, err := sess.RevokeAllForUser(ctx, u.ID, sess.SessionIDByToken(ctx, tok)); err != nil || n != 1 {
		t.Fatalf("revoke-all-keep: %v %d", err, n)
	}
	if sess.Authenticate(ctx, tok2) != nil {
		t.Fatal("revoked session still authenticates")
	}
	if sess.Authenticate(ctx, tok) == nil {
		t.Fatal("kept session died")
	}
	if id := sess.SessionIDByToken(ctx, tok); id != rec.ID {
		// tok is the FIRST mint's token and rec its record — the kept
		// session, so the helper must resolve exactly it.
		t.Fatalf("SessionIDByToken: %q vs %q", id, rec.ID)
	}
	if ok, _ := sess.Revoke(ctx, u.ID, rec.ID); !ok {
		t.Fatal("revoke by id failed")
	}
	if ok, _ := sess.Revoke(ctx, "other-user", rec.ID); ok {
		t.Fatal("foreign revoke succeeded (must bind to owner)")
	}

	// Login shapes: wrong password, unknown login, disabled, no password.
	if _, u2, _, err := sess.Login(ctx, "", "sessioneer", "wrong-password-x", "", SessionDeliveryCookie); err != nil || u2 != nil {
		t.Fatalf("wrong password login = %v %v, want (nil,nil)", u2, err)
	}
	if _, u3, _, err := sess.Login(ctx, "", "ghost", "whatever-pass", "", SessionDeliveryCookie); err != nil || u3 != nil {
		t.Fatalf("unknown login = %v %v, want (nil,nil)", u3, err)
	}
	pw, _, _, err := sess.Login(ctx, "", "sessioneer", "correct-horse-1", "ci", SessionDeliveryCookie)
	if err != nil || pw == "" {
		t.Fatalf("good login: %v %q", err, pw)
	}
	if sess.Authenticate(ctx, pw) == nil {
		t.Fatal("minted-by-login token does not authenticate")
	}
	if _, err := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "nopassword"}); err != nil {
		t.Fatal(err)
	}
	if _, u4, _, err := sess.Login(ctx, "", "nopassword", "anything-at-all", "", SessionDeliveryCookie); err != nil || u4 != nil {
		t.Fatalf("no-password login = %v %v, want (nil,nil)", u4, err)
	}
	dis := true
	_, _ = users.UpdateUser(ctx, u.ID, UserUpdate{Disabled: &dis})
	if _, u5, _, err := sess.Login(ctx, "", "sessioneer", "correct-horse-1", "", SessionDeliveryCookie); err != nil || u5 != nil {
		t.Fatalf("disabled login = %v %v, want (nil,nil)", u5, err)
	}
}

// TestSessionExpiry pins the TTL: an expired session authenticates to
// nothing and its row is reaped.
func TestSessionExpiry(t *testing.T) {
	d := testDB(t)
	users := NewUserStore(d)
	sess := NewSessionStore(d, []byte("pepper"), users, -1) // negative → tiny? no: <=0 resets; use custom
	sess.ttl = time.Millisecond
	ctx := context.Background()
	u, _ := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "expiring"})
	tok, _, err := sess.Mint(ctx, u.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if sess.Authenticate(ctx, tok) != nil {
		t.Fatal("expired session authenticated")
	}
	var n int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM sessions WHERE user_id = ?`), u.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("expired session row not reaped: %v %d", err, n)
	}
}

// TestPasswordHelpers pins the bcrypt wrappers' bounds.
func TestPasswordHelpers(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("short password hashed")
	}
	if _, err := HashPassword(strings.Repeat("x", 73)); err == nil {
		t.Fatal("73-char password hashed (bcrypt would truncate)")
	}
	// The ceiling is BYTES (review fix): a 30-character multi-byte
	// passphrase (90 bytes) validates on rune count but bcrypt refuses
	// it confusingly — ValidatePassword must name the bound up front.
	multi := strings.Repeat("日", 30) // 30 runes, 90 bytes
	if err := ValidatePassword(multi); err == nil || !strings.Contains(err.Error(), "72 bytes") {
		t.Fatalf("90-byte password = %v, want the 72-byte bound named", err)
	}
	// A multi-byte password INSIDE the byte bound rounds normally.
	ok := strings.Repeat("日", 20) // 20 runes, 60 bytes
	h, err := HashPassword(ok)
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, ok) {
		t.Fatal("multi-byte password inside the byte bound failed to check")
	}
	h, err = HashPassword("a-good-password")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "a-good-password") || CheckPassword(h, "another-one-1") {
		t.Fatal("check mismatch")
	}
	// The work factor law (openspec add-security-gates 6.3): every
	// minted digest carries cost >= PasswordBcryptCost (12), and the
	// timing dummy equalizes at the SAME cost (an unknown-login
	// comparison must cost exactly what a wrong-password one does —
	// a cheaper dummy would reintroduce the oracle through timing).
	cost, err := bcrypt.Cost([]byte(h))
	if err != nil {
		t.Fatal(err)
	}
	if cost < PasswordBcryptCost {
		t.Fatalf("bcrypt cost = %d, want >= %d (the auth-checklist law)", cost, PasswordBcryptCost)
	}
	CheckPasswordTimingDummy("a-good-password") // arms the dummy
	dummyCost, err := bcrypt.Cost(timingDummy())
	if err != nil {
		t.Fatalf("timing dummy not derived: %v", err)
	}
	if dummyCost != PasswordBcryptCost {
		t.Fatalf("timing dummy cost = %d, want %d (equal-cost oracle law)", dummyCost, PasswordBcryptCost)
	}
	// Verification stays cost-agnostic: a legacy DefaultCost digest
	// still checks (bcrypt embeds the cost; no migration needed).
	legacy, err := bcrypt.GenerateFromPassword([]byte("legacy-pass-1"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(string(legacy), "legacy-pass-1") {
		t.Fatal("legacy-cost digest failed to verify")
	}
	if CheckPassword("", "a-good-password") || CheckPassword("garbage", "a-good-password") {
		t.Fatal("empty/malformed stored hash must never validate")
	}
}

// TestLoginTimingEqualizedOnEveryRefusal pins the login timing oracle
// shut (review fix): every refusal shape that does not run a REAL bcrypt
// comparison must run exactly one dummy comparison — unknown login,
// disabled account, no password set — so all four shapes cost one
// bcrypt-shaped check and answer the same honest (nil, nil).
func TestLoginTimingEqualizedOnEveryRefusal(t *testing.T) {
	d := testDB(t)
	users := NewUserStore(d)
	sess := NewSessionStore(d, []byte("pepper"), users, 0)
	ctx := context.Background()

	nopw, err := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "nopassword"})
	if err != nil {
		t.Fatal(err)
	}
	_ = nopw
	disabled, err := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "disabled.one", Password: "password-one"})
	if err != nil {
		t.Fatal(err)
	}
	dis := true
	if _, err := users.UpdateUser(ctx, disabled.ID, UserUpdate{Disabled: &dis}); err != nil {
		t.Fatal(err)
	}
	if _, err := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "with.password", Password: "password-one"}); err != nil {
		t.Fatal(err)
	}

	runs := 0
	orig := timingEqualize
	timingEqualize = func(string) { runs++ }
	t.Cleanup(func() { timingEqualize = orig })

	shapes := []struct {
		name, login, password string
	}{
		{"unknown login", "ghost-user", "whatever-pass"},
		{"disabled account", "disabled.one", "password-one"},
		{"no password set", "nopassword", "anything-at-all"},
		{"wrong password", "with.password", "wrong-password-x"},
	}
	for _, sh := range shapes {
		before := runs
		tok, u, _, err := sess.Login(ctx, "", sh.login, sh.password, "", SessionDeliveryCookie)
		if err != nil || tok != "" || u != nil {
			t.Fatalf("%s: login = (%q, %v, %v), want the honest (nil,nil) refusal", sh.name, tok, u, err)
		}
		switch sh.name {
		case "wrong password":
			// The real bcrypt comparison IS the cost — no dummy.
			if runs != before {
				t.Fatalf("%s: ran %d dummy comparisons, want 0 (the real check carries the cost)", sh.name, runs-before)
			}
		default:
			if runs != before+1 {
				t.Fatalf("%s: ran %d dummy comparisons, want exactly 1", sh.name, runs-before)
			}
		}
	}
}

// TestSessionsEmptyTokenHashNotUnique pins the partial unique index
// (review fix): token_hash defaults to ” and the column ADDed onto
// pre-existing rows — hand-inserted or legacy empties must not collide
// (a plain unique index would brick every later mint).
func TestSessionsEmptyTokenHashNotUnique(t *testing.T) {
	d := testDB(t)
	users := NewUserStore(d)
	ctx := context.Background()
	u, err := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "emptyhashes"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixMilli()
	for i, id := range []string{"legacy-a", "legacy-b"} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO sessions (id, user_id, csrf, created_at, expires_at, token_hash)
			 VALUES (?, ?, '', ?, ?, '')`), id, u.ID, now+int64(i), now+1e6); err != nil {
			t.Fatalf("empty token_hash insert %d failed (index not partial?): %v", i, err)
		}
	}
	// Real mints still collide-proof: same hash refused.
	sess := NewSessionStore(d, []byte("pepper"), users, 0)
	tok, _, err := sess.Mint(ctx, u.ID, "")
	if err != nil || tok == "" {
		t.Fatalf("mint after legacy empties: %v %q", err, tok)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO sessions (id, user_id, csrf, created_at, expires_at, token_hash)
		 VALUES ('dup', ?, '', ?, ?, ?)`), u.ID, now, now+1e6, HashToken([]byte("pepper"), tok)); err == nil {
		t.Fatal("duplicate token_hash accepted — the unique index must still hold for real hashes")
	}
}

// TestSessionLastUsedMapTrimmed pins the throttle-map hygiene (review
// fix): revocation, revoke-all and expiry reaping drop the session's
// entry so the map cannot outlive its sessions.
func TestSessionLastUsedMapTrimmed(t *testing.T) {
	d := testDB(t)
	users := NewUserStore(d)
	sess := NewSessionStore(d, []byte("pepper"), users, 0)
	ctx := context.Background()
	u, err := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "trimmer", Password: "password-one"})
	if err != nil {
		t.Fatal(err)
	}
	tokA, recA, err := sess.Mint(ctx, u.ID, "a")
	if err != nil {
		t.Fatal(err)
	}
	tokB, recB, err := sess.Mint(ctx, u.ID, "b")
	if err != nil {
		t.Fatal(err)
	}
	if sess.Authenticate(ctx, tokA) == nil || sess.Authenticate(ctx, tokB) == nil {
		t.Fatal("sessions must authenticate")
	}
	sess.luMu.Lock()
	if len(sess.lastUsed) != 2 {
		sess.luMu.Unlock()
		t.Fatalf("throttle map after two touches = %d, want 2", len(sess.lastUsed))
	}
	sess.luMu.Unlock()

	// Revoke-all-keep: the kept session stays, the dropped one is
	// forgotten.
	if n, err := sess.RevokeAllForUser(ctx, u.ID, recA.ID); err != nil || n != 1 {
		t.Fatalf("revoke-all-keep: %v %d", err, n)
	}
	sess.luMu.Lock()
	if _, alive := sess.lastUsed[recB.ID]; alive {
		sess.luMu.Unlock()
		t.Fatal("revoked session still in the throttle map")
	}
	if _, alive := sess.lastUsed[recA.ID]; !alive {
		sess.luMu.Unlock()
		t.Fatal("kept session dropped from the throttle map")
	}
	sess.luMu.Unlock()

	// Single revoke + expiry reap trim too.
	if ok, _ := sess.Revoke(ctx, u.ID, recA.ID); !ok {
		t.Fatal("revoke kept session")
	}
	sess.luMu.Lock()
	if _, alive := sess.lastUsed[recA.ID]; alive {
		sess.luMu.Unlock()
		t.Fatal("revoked-by-id session still in the throttle map")
	}
	sess.luMu.Unlock()
}

// TestDeleteGroupCascadesGroupSavedFilters pins G1 (openspec
// fix-product-follow-ups-batch-3, item 5A): DeleteGroup atomically removes
// scope='group' saved_filters (and by FK cascade their filter_favorites)
// while leaving personal, project, and other groups' filters untouched.
func TestDeleteGroupCascadesGroupSavedFilters(t *testing.T) {
	d := testDB(t)
	s := NewUserStore(d)
	ctx := context.Background()
	seedProject(t, s, "alpha")
	gA, err := s.CreateGroup(ctx, model.DefaultOrgID, "group-a", "")
	if err != nil {
		t.Fatal(err)
	}
	gB, err := s.CreateGroup(ctx, model.DefaultOrgID, "group-b", "")
	if err != nil {
		t.Fatal(err)
	}
	ins := func(id, name, scope, owner, groupID string) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO saved_filters (id, org_id, project_id, name, filter, scope, owner, group_id, created_at, updated_at)
			 VALUES (?, ?, 'alpha', ?, 'verdict == failed', ?, ?, ?, 1, 1)`),
			id, model.DefaultOrgID, name, scope, owner, groupID); err != nil {
			t.Fatalf("insert filter %s: %v", id, err)
		}
	}
	ins("flt_grp_a", "Group A", "group", "", gA.ID)
	ins("flt_grp_b", "Group B", "group", "", gB.ID)
	ins("flt_proj", "Project Shared", "project", "", "")
	ins("flt_pers", "Alice Personal", "personal", "user:alice", "")
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO filter_favorites (filter_id, org_id, viewer, created_at) VALUES (?, ?, 'user:bob', 1)`),
		"flt_grp_a", model.DefaultOrgID); err != nil {
		t.Fatalf("insert favorite: %v", err)
	}

	// Deleting a missing group returns false, nil and leaves all filters intact.
	if ok, err := s.DeleteGroup(ctx, "grp_missing"); err != nil || ok {
		t.Fatalf("delete missing group: ok=%v err=%v", ok, err)
	}

	ok, err := s.DeleteGroup(ctx, gA.ID)
	if err != nil || !ok {
		t.Fatalf("delete group A: ok=%v err=%v", ok, err)
	}

	count := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", q, err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM saved_filters WHERE id = ?`, "flt_grp_a"); n != 0 {
		t.Fatalf("deleted group's saved filter survived: count=%d, want 0", n)
	}
	if n := count(`SELECT COUNT(*) FROM filter_favorites WHERE filter_id = ?`, "flt_grp_a"); n != 0 {
		t.Fatalf("deleted group filter's favorite survived: count=%d, want 0", n)
	}
	for _, want := range []struct {
		id, scope, gid string
	}{
		{"flt_grp_b", "group", gB.ID},
		{"flt_proj", "project", ""},
		{"flt_pers", "personal", ""},
	} {
		var sc, gid string
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT scope, group_id FROM saved_filters WHERE id = ?`), want.id).Scan(&sc, &gid); err != nil {
			t.Fatalf("surviving filter %s missing: %v", want.id, err)
		}
		if sc != want.scope || gid != want.gid {
			t.Fatalf("surviving filter %s mutated: scope=%q group_id=%q, want %q/%q", want.id, sc, gid, want.scope, want.gid)
		}
	}
}
