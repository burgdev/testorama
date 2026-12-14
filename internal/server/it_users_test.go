// User-management integration tests (openspec add-user-management): the
// management surface (admin plane), login + sessions (bcrypt + long-lived
// bearer tokens, the me plane) and - the load-bearing part - per-project
// role enforcement through the single middleware: a user's scopes resolve
// IN the route's project, foreign projects 404 without existence leak,
// and read:* never unlocks the admin surface.
package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
)

// stepAuthClock is this (external) test package's copy of the login
// battery's deterministic clock stepper — full rationale in
// it_security_ratelimit_test.go (internal package): the login buckets
// refill 10/min and the cap assertions must not depend on how long
// bcrypt takes under -race instrumentation, so the test drives the
// seam the production code already uses (auth.Now, wall clock by
// default) with a 1ms-per-call stepper. Call it BEFORE newAuthEnv
// boots (the swap happens with no server goroutines alive; LIFO
// cleanup restores the wall clock only after the env teardown closes
// the server).
func stepAuthClock(t *testing.T) {
	t.Helper()
	var n atomic.Int64
	base := time.Now().UTC()
	prev := auth.Now
	auth.Now = func() time.Time {
		return base.Add(time.Duration(n.Add(1)) * time.Millisecond)
	}
	t.Cleanup(func() { auth.Now = prev })
}

// seedProj inserts a project row directly (role assignments FK to it).
func seedProj(t *testing.T, d *db.DB, id string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO projects (id, name, description, created_at) VALUES (?, ?, '', ?)`),
		id, id, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
}

// jsonBody builds a JSON request body reader.
func jsonBody(t *testing.T, v any) *strings.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return strings.NewReader(string(b))
}

// loginAs logs in and returns the bearer token (fatal on anything else).
func loginAs(t *testing.T, e *authEnv, login, password string) string {
	t.Helper()
	status, _, body := e.call("POST", "/api/v1/auth/login", "", jsonBody(t, map[string]string{
		"login": login, "password": password, "session_name": "it",
	}), nil)
	if status != http.StatusOK {
		t.Fatalf("login %s: status %d body %v", login, status, body)
	}
	tok, _ := body["token"].(string)
	if tok == "" {
		t.Fatalf("login %s: no token in %v", login, body)
	}
	return tok
}

// createUser/admin helper over the management API.
func apiCreateUser(t *testing.T, e *authEnv, login, password string, isAdmin bool) string {
	t.Helper()
	status, _, body := e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": login, "password": password,
			"display_name": login, "is_admin": isAdmin}), nil)
	if status != http.StatusCreated {
		t.Fatalf("create user %s: status %d body %v", login, status, body)
	}
	id, _ := body["data"].(map[string]any)["id"].(string)
	return id
}

func apiCreateGroup(t *testing.T, e *authEnv, name string) string {
	t.Helper()
	status, _, body := e.call("POST", "/api/v1/admin/groups", adminToken,
		jsonBody(t, map[string]string{"name": name, "description": "it group"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("create group %s: status %d body %v", name, status, body)
	}
	id, _ := body["data"].(map[string]any)["id"].(string)
	return id
}

func apiSetRole(t *testing.T, e *authEnv, path, role, standing string) {
	t.Helper()
	status, _, body := e.call("PUT", path, adminToken,
		jsonBody(t, map[string]string{"role": role, "standing_filter": standing}), nil)
	if status != http.StatusOK {
		t.Fatalf("set role %s=%s: status %d body %v", path, role, status, body)
	}
}

// TestUserManagementAdminSurface pins the management API: CRUD, honest
// duplicates, detail joins, assignment guards, audit, and the admin-scope
// wall (read:* never unlocks users/groups).
func TestUserManagementAdminSurface(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	status, _, body := e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "Dev.One", "password": "password-one",
			"display_name": "Dev One", "email": "dev@example.test"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("create user: %d %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["login"] != "dev.one" {
		t.Fatalf("login not normalized: %v", data["login"])
	}
	userID, _ := data["id"].(string)
	if _, has := data["password_hash"]; has {
		t.Fatal("password hash leaked on the wire")
	}

	// Duplicates and validation refuse honestly.
	status, _, _ = e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "dev.one"}), nil)
	if status != http.StatusConflict {
		t.Fatalf("duplicate login = %d, want 409", status)
	}
	status, _, _ = e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "x"}), nil)
	if status != http.StatusBadRequest {
		t.Fatalf("bad login = %d, want 400", status)
	}

	// Groups, membership, assignment.
	groupID := apiCreateGroup(t, e, "crew")
	status, _, _ = e.call("POST", "/api/v1/admin/groups/"+groupID+"/members/"+userID,
		adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("add member: %d", status)
	}
	apiSetRole(t, e, "/api/v1/admin/groups/"+groupID+"/roles/alpha", "developer",
		"label.platform == im910")

	// Standing filters validate as RSQL at write time.
	status, _, _ = e.call("PUT", "/api/v1/admin/groups/"+groupID+"/roles/alpha",
		adminToken, jsonBody(t, map[string]string{"role": "developer", "standing_filter": "not rsql !!!"}), nil)
	if status != http.StatusBadRequest {
		t.Fatalf("bad standing filter = %d, want 400", status)
	}
	// Unknown role and unknown project refuse.
	status, _, _ = e.call("PUT", "/api/v1/admin/groups/"+groupID+"/roles/alpha",
		adminToken, jsonBody(t, map[string]string{"role": "boss"}), nil)
	if status != http.StatusBadRequest {
		t.Fatalf("unknown role = %d, want 400", status)
	}
	status, _, _ = e.call("PUT", "/api/v1/admin/groups/"+groupID+"/roles/ghost",
		adminToken, jsonBody(t, map[string]string{"role": "viewer"}), nil)
	if status != http.StatusNotFound {
		t.Fatalf("role on unknown project = %d, want 404", status)
	}

	// Detail views join members and assignments.
	status, _, body = e.call("GET", "/api/v1/admin/groups/"+groupID, adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("group detail: %d", status)
	}
	gd, _ := body["data"].(map[string]any)
	if members, _ := gd["members"].([]any); len(members) != 1 {
		t.Fatalf("group detail members: %v", gd["members"])
	}
	if roles, _ := gd["roles"].([]any); len(roles) != 1 {
		t.Fatalf("group detail roles: %v", gd["roles"])
	}
	status, _, body = e.call("GET", "/api/v1/admin/users/"+userID, adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("user detail: %d", status)
	}
	ud, _ := body["data"].(map[string]any)
	if groups, _ := ud["groups"].([]any); len(groups) != 1 {
		t.Fatalf("user detail groups: %v", ud["groups"])
	}

	// List surfaces exist.
	for _, path := range []string{"/api/v1/admin/users", "/api/v1/admin/groups"} {
		status, _, body = e.call("GET", path, adminToken, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("list %s: %d", path, status)
		}
		// users: env.installer (the first-user-bootstrap absorber) +
		// dev.one; groups: the one crew group this test created.
		want := map[string]int{"/api/v1/admin/users": 2, "/api/v1/admin/groups": 1}[path]
		if list, _ := body["data"].([]any); len(list) != want {
			t.Fatalf("list %s = %v (want %d)", path, list, want)
		}
	}

	// Audit captured the management actions.
	status, _, body = e.call("GET", "/api/v1/admin/audit?limit=50", adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("audit: %d", status)
	}
	actions := map[string]bool{}
	if rows, ok := body["data"].([]any); ok {
		for _, r := range rows {
			if m, ok := r.(map[string]any); ok {
				actions[m["action"].(string)] = true
			}
		}
	}
	for _, want := range []string{"user.create", "group.create", "group.member.add", "group.role.set"} {
		if !actions[want] {
			t.Fatalf("audit missing %q (have %v)", want, actions)
		}
	}

	// Update (admin password reset) + delete.
	status, _, _ = e.call("PUT", "/api/v1/admin/users/"+userID, adminToken,
		jsonBody(t, map[string]any{"display_name": "Dev One Updated"}), nil)
	if status != http.StatusOK {
		t.Fatalf("update user: %d", status)
	}
	other := apiCreateUser(t, e, "temp.user", "password-temp", false)
	status, _, _ = e.call("DELETE", "/api/v1/admin/users/"+other, adminToken, nil, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete user: %d", status)
	}
}

// TestLoginSessionPlane pins login (bcrypt, honest 401), the me plane,
// session self-service, password change and the revocation cascades
// (admin reset, disable).
func TestLoginSessionPlane(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	userID := apiCreateUser(t, e, "login.er", "password-one", false)

	// Unknown login and wrong password: same 401, no oracle.
	for _, pw := range []string{"totally-wrong-1", ""} {
		status, _, _ := e.call("POST", "/api/v1/auth/login", "",
			jsonBody(t, map[string]string{"login": "login.er", "password": pw}), nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("bad login (%q) = %d, want 401", pw, status)
		}
	}
	status, _, _ := e.call("POST", "/api/v1/auth/login", "",
		jsonBody(t, map[string]string{"login": "ghost", "password": "whatever-pass"}), nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("unknown login = %d, want 401", status)
	}

	tok := loginAs(t, e, "login.er", "password-one")
	// me: the full user profile with effective access.
	status, _, body := e.call("GET", "/api/v1/me", tok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me: %d %v", status, body)
	}
	me, _ := body["data"].(map[string]any)
	if u, _ := me["user"].(map[string]any); u["id"] != userID {
		t.Fatalf("me user: %v", me["user"])
	}
	// me for the admin token: flat summary, not a user profile.
	status, _, body = e.call("GET", "/api/v1/me", adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me (admin): %d", status)
	}
	if meAdmin, _ := body["data"].(map[string]any); meAdmin["kind"] != "admin" {
		t.Fatalf("me (admin) kind: %v", meAdmin)
	}

	// Sessions: list, third device, revoke by id (list is newest-first -
	// sessions[0] is the PRESENTING session's row when it is newest).
	status, _, body = e.call("GET", "/api/v1/auth/sessions", tok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("sessions: %d", status)
	}
	if sessions, _ := body["data"].([]any); len(sessions) != 1 {
		t.Fatalf("sessions = %v", body["data"])
	}
	tok2 := loginAs(t, e, "login.er", "password-one")
	tok3 := loginAs(t, e, "login.er", "password-one")
	_, _, body = e.call("GET", "/api/v1/auth/sessions", tok2, nil, nil)
	sessions, _ := body["data"].([]any)
	if len(sessions) != 3 {
		t.Fatalf("sessions after third login = %d", len(sessions))
	}
	// Revoke the newest (tok3's own row) through tok2 - own rows only.
	sid, _ := sessions[0].(map[string]any)["id"].(string)
	status, _, _ = e.call("DELETE", "/api/v1/auth/sessions/"+sid, tok2, nil, nil)
	if status != http.StatusNoContent {
		t.Fatalf("revoke session: %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/me", tok3, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("revoked session still answers: %d", status)
	}
	if status, _, _ = e.call("DELETE", "/api/v1/auth/sessions/"+sid, tok, nil, nil); status != http.StatusNotFound {
		t.Fatalf("revoking an absent row = %d, want 404", status)
	}

	// Password change: wrong current refused; right one keeps the
	// presenting session and kills the others.
	status, _, _ = e.call("PUT", "/api/v1/me/password", tok,
		jsonBody(t, map[string]string{"current_password": "wrong", "new_password": "password-two"}), nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("wrong current password = %d, want 401", status)
	}
	status, _, _ = e.call("PUT", "/api/v1/me/password", tok2,
		jsonBody(t, map[string]string{"current_password": "password-one", "new_password": "password-two"}), nil)
	if status != http.StatusNoContent {
		t.Fatalf("password change = %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/me", tok, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("other session survived password change: %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/me", tok2, nil, nil); status != http.StatusOK {
		t.Fatalf("current session died on password change: %d", status)
	}

	// Logout revokes the presenting session only.
	if status, _, _ := e.call("POST", "/api/v1/auth/logout", tok2, nil, nil); status != http.StatusNoContent {
		t.Fatalf("logout: %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/me", tok2, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("token alive after logout: %d", status)
	}

	// Admin password reset kills every session; disable too.
	uid2 := apiCreateUser(t, e, "reset.me", "password-one", false)
	rtok := loginAs(t, e, "reset.me", "password-one")
	status, _, _ = e.call("PUT", "/api/v1/admin/users/"+uid2, adminToken,
		jsonBody(t, map[string]any{"password": "password-new"}), nil)
	if status != http.StatusOK {
		t.Fatalf("admin reset: %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/me", rtok, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("session survived admin reset: %d", status)
	}
	ntok := loginAs(t, e, "reset.me", "password-new")
	status, _, _ = e.call("PUT", "/api/v1/admin/users/"+uid2, adminToken,
		jsonBody(t, map[string]any{"disabled": true}), nil)
	if status != http.StatusOK {
		t.Fatalf("disable: %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/me", ntok, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("session survived disable: %d", status)
	}
	if status, _, _ = e.call("POST", "/api/v1/auth/login", "",
		jsonBody(t, map[string]string{"login": "reset.me", "password": "password-new"}), nil); status != http.StatusUnauthorized {
		t.Fatalf("disabled login = %d, want 401", status)
	}
}

// TestLoginRefusesInNoneMode pins the none-mode posture: no login
// surface (503 - a minted token would be inert under the anonymous
// admin principal anyway).
func TestLoginRefusesInNoneMode(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/auth/login",
		strings.NewReader(`{"login":"a","password":"b"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("login in none mode = %d, want 503", resp.StatusCode)
	}
}

// TestUserProjectScopedAccess pins the load-bearing middleware behavior:
// a login session's scopes resolve IN the route's project (union of group
// + direct roles), foreign projects 404 without existence leak, the admin
// surface stays behind users:/groups: scopes, and service-role principals
// write but do not read.
func TestUserProjectScopedAccess(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedProj(t, e.dbh, "beta")

	// editor via GROUP on alpha only.
	edID := apiCreateUser(t, e, "group.editor", "password-one", false)
	gID := apiCreateGroup(t, e, "alpha-crew")
	if status, _, _ := e.call("POST", "/api/v1/admin/groups/"+gID+"/members/"+edID, adminToken, nil, nil); status != http.StatusOK {
		t.Fatal("member add failed")
	}
	apiSetRole(t, e, "/api/v1/admin/groups/"+gID+"/roles/alpha", "developer", "")
	edTok := loginAs(t, e, "group.editor", "password-one")

	// viewer via DIRECT role on alpha.
	vwID := apiCreateUser(t, e, "direct.viewer", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+vwID+"/roles/alpha", "viewer", "")
	vwTok := loginAs(t, e, "direct.viewer", "password-one")

	// maintainer via direct role on alpha; service via direct on alpha.
	mtID := apiCreateUser(t, e, "direct.maintainer", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+mtID+"/roles/alpha", "maintainer", "")
	mtTok := loginAs(t, e, "direct.maintainer", "password-one")
	svID := apiCreateUser(t, e, "machine.service", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+svID+"/roles/alpha", "service", "")
	svTok := loginAs(t, e, "machine.service", "password-one")

	// ga: global-admin flag.
	gaID := apiCreateUser(t, e, "global.admin", "password-one", true)
	gaTok := loginAs(t, e, "global.admin", "password-one")

	// --- editor ----------------------------------------------------------------
	if status, _, body := e.call("GET", "/api/v1/projects/alpha/testruns", edTok, nil, nil); status != http.StatusOK {
		t.Fatalf("editor reads alpha: %d %v", status, body)
	}
	// add-rbac-model: beta is IN-ORG — the org viewer floor reads it (the
	// pre-RBAC project 404 was the restriction the org floor lifted);
	// WRITE powers on beta stay refused (the developer override is
	// alpha-only, the org floor is read-only).
	if status, _, _ := e.call("GET", "/api/v1/projects/beta/testruns", edTok, nil, nil); status != http.StatusOK {
		t.Fatalf("editor reads beta (in-org): %d, want 200 (org viewer floor)", status)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/beta/defects", edTok,
		jsonBody(t, map[string]any{"title": "beta probe", "category": "product"}), nil); status != http.StatusForbidden {
		t.Fatalf("editor writes beta via the org floor = %d, want 403 (floor is read-only)", status)
	}
	if status, _, body := e.call("POST", "/api/v1/projects/alpha/defects", edTok,
		jsonBody(t, map[string]any{"title": "editor can file", "category": "product"}), nil); status != http.StatusCreated {
		t.Fatalf("editor files defect on alpha: %d %v", status, body)
	}
	// add-rbac-model: beta is reachable (org floor) and the write refuses
	// at the SCOPE check — the floor is read-only, the developer override
	// is alpha-only.
	if status, _, _ := e.call("POST", "/api/v1/projects/beta/defects", edTok,
		jsonBody(t, map[string]any{"title": "x"}), nil); status != http.StatusForbidden {
		t.Fatalf("editor files defect on beta: %d, want 403 (org floor is read-only)", status)
	}
	if status, _, _ := e.call("PUT", "/api/v1/projects/alpha/settings", edTok,
		jsonBody(t, map[string]any{"values": map[string]any{"theme": `"dark"`}}), nil); status != http.StatusForbidden {
		t.Fatalf("editor writes project settings: %d, want 403", status)
	}

	// --- viewer ----------------------------------------------------------------
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", vwTok, nil, nil); status != http.StatusOK {
		t.Fatalf("viewer reads alpha: %d", status)
	}
	status, _, body := e.call("POST", "/api/v1/projects/alpha/defects", vwTok,
		jsonBody(t, map[string]any{"title": "viewer cannot file"}), nil)
	if status != http.StatusForbidden {
		t.Fatalf("viewer files defect: %d, want 403", status)
	}
	apiErr, _ := body["error"].(string)
	if apiErr != "forbidden" || !strings.Contains(body["message"].(string), "defects:write") {
		t.Fatalf("403 must name the missing scope: %v", body)
	}

	// --- maintainer --------------------------------------------------------------
	status, _, mbody := e.call("PUT", "/api/v1/projects/alpha/settings", mtTok,
		jsonBody(t, map[string]any{"values": map[string]any{"theme": "dark"}}), nil)
	if status != http.StatusOK {
		t.Fatalf("maintainer writes project settings: %d %v", status, mbody)
	}
	// add-rbac-model: beta is reachable (org floor); the write refuses at
	// the scope check — the floor is read-only, the maintainer override is
	// alpha-only.
	if status, _, _ := e.call("PUT", "/api/v1/projects/beta/settings", mtTok,
		jsonBody(t, map[string]any{"values": map[string]any{}}), nil); status != http.StatusForbidden {
		t.Fatalf("maintainer writes beta settings: %d, want 403 (org floor is read-only)", status)
	}

	// --- service ------------------------------------------------------------------
	if status, _, body := e.call("POST", "/api/v1/projects/alpha/testruns", svTok,
		jsonBody(t, map[string]any{"external_ref": "svc-1", "executor": "svc"}), nil); status != http.StatusCreated {
		t.Fatalf("service creates testrun: %d %v", status, body)
	}
	// add-rbac-model: the service OVERRIDE stays write-only (no read
	// wildcard — the unit suite pins the bundle), but this user's org
	// viewer floor reads; the machine-lane narrowness lives in service
	// KEYS (scope-based, unchanged).
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", svTok, nil, nil); status != http.StatusOK {
		t.Fatalf("service user reads testruns: %d, want 200 (org viewer floor)", status)
	}

	// --- admin surface wall ---------------------------------------------------
	for _, tok := range []string{edTok, vwTok, mtTok} {
		if status, _, _ := e.call("GET", "/api/v1/admin/users", tok, nil, nil); status != http.StatusForbidden {
			t.Fatalf("non-admin lists users: %d, want 403", status)
		}
		if status, _, _ := e.call("GET", "/api/v1/admin/keys", tok, nil, nil); status != http.StatusForbidden {
			t.Fatalf("non-admin lists keys: %d, want 403", status)
		}
	}
	// The global-admin flag opens it.
	if status, _, _ := e.call("GET", "/api/v1/admin/users", gaTok, nil, nil); status != http.StatusOK {
		t.Fatalf("global-admin lists users: %d", status)
	}
	// me shows the boundary (maintainer bypass flag, standing filters).
	status, _, body = e.call("GET", "/api/v1/me", mtTok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("maintainer me: %d", status)
	}
	if !strings.Contains(mustJSON(t, body), `"bypasses_standing_filters":true`) {
		t.Fatalf("maintainer me must show the bypass flag: %v", body)
	}

	// Self-delete refuses - a global-admin deleting their own account
	// would vanish as the audit actor mid-flight.
	if status, _, _ := e.call("DELETE", "/api/v1/admin/users/"+gaID, gaTok, nil, nil); status != http.StatusBadRequest {
		t.Fatalf("global-admin self-delete = %d, want 400", status)
	}
	// Deleting another user works for the global admin.
	if status, _, _ := e.call("DELETE", "/api/v1/admin/users/"+svID, gaTok, nil, nil); status != http.StatusNoContent {
		t.Fatalf("global-admin deletes service user = %d, want 204", status)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestPATPlane pins personal access tokens end-to-end: the mint-time
// scope ceiling (refusal naming the excess, intersection default), the
// PAT as an ordinary bearer key (scoped, project-isolated), last-used
// stamping, self-service list/revoke, admin visibility, and the
// login-session requirement.
func TestPATPlane(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedProj(t, e.dbh, "beta")

	// pat.user: editor in alpha, viewer in beta (direct roles).
	uid := apiCreateUser(t, e, "pat.user", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/beta", "viewer", "")
	tok := loginAs(t, e, "pat.user", "password-one")

	// The admin token has no "personal" to delegate.
	status, _, body := e.call("POST", "/api/v1/me/tokens", adminToken,
		jsonBody(t, map[string]any{"name": "no"}), nil)
	if status != http.StatusBadRequest || body["error"] != "no-login-session" {
		t.Fatalf("admin-token mint = %d %v, want 400 no-login-session", status, body)
	}

	// Default mint: omitted scopes = the intersection (viewer reads)
	// across both projects.
	status, _, body = e.call("POST", "/api/v1/me/tokens", tok,
		jsonBody(t, map[string]any{"name": "reader"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("default mint = %d %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	readerPAT, _ := body["token"].(string)
	if readerPAT == "" || data["created_by"] != "user:"+uid {
		t.Fatalf("mint result: %v", body)
	}
	if mustJSON(t, data["scopes"]) != `["read:*"]` {
		t.Fatalf("default scopes = %v, want the viewer intersection", data["scopes"])
	}
	if mustJSON(t, data["projects"]) != `["alpha","beta"]` {
		t.Fatalf("default projects = %v", data["projects"])
	}

	// Excess scope refuses naming the scope (400, never a silent clamp).
	status, _, body = e.call("POST", "/api/v1/me/tokens", tok,
		jsonBody(t, map[string]any{"name": "greedy", "scopes": []string{"defects:write"}}), nil)
	if status != http.StatusBadRequest || body["error"] != "scope-beyond-own" ||
		!strings.Contains(body["message"].(string), "defects:write") {
		t.Fatalf("excess mint = %d %v, want 400 naming defects:write", status, body)
	}
	// ORG-MEMBER NARROWING (add-rbac-model): a member may name any org
	// project — the token is org-bound and the org gate owns the boundary
	// at use (a ghost project is an inert 404 there, byte-identical to
	// any unknown project — pinned by the tenancy battery). The refusal
	// survives only for principals without org reach.
	status, _, body = e.call("POST", "/api/v1/me/tokens", tok,
		jsonBody(t, map[string]any{"name": "wide", "projects": []string{"alpha", "ghost"}}), nil)
	if status != http.StatusCreated {
		t.Fatalf("org-member in-org naming mint = %d %v, want 201 (ghosts are inert at use)", status, body)
	}

	// Narrowed mint: defects:write in alpha only - allowed there.
	status, _, body = e.call("POST", "/api/v1/me/tokens", tok,
		jsonBody(t, map[string]any{"name": "triager", "scopes": []string{"defects:write"},
			"projects": []string{"alpha"}}), nil)
	if status != http.StatusCreated {
		t.Fatalf("narrowed mint = %d %v", status, body)
	}
	triagerPAT, _ := body["token"].(string)
	triagerID, _ := body["data"].(map[string]any)["id"].(string)

	// The PATs act as ordinary bearer keys, capped and isolated.
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/testruns", readerPAT, nil, nil); status != http.StatusOK {
		t.Fatalf("reader PAT reads alpha: %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/projects/beta/testruns", readerPAT, nil, nil); status != http.StatusOK {
		t.Fatalf("reader PAT reads beta: %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/projects/beta/testruns", triagerPAT, nil, nil); status != http.StatusNotFound {
		t.Fatalf("alpha-only PAT reads beta: %d, want 404 no-leak", status)
	}
	if status, _, _ = e.call("POST", "/api/v1/projects/alpha/defects", triagerPAT,
		jsonBody(t, map[string]any{"title": "pat files"}), nil); status != http.StatusCreated {
		t.Fatalf("triager PAT files defect: %d", status)
	}
	if status, _, _ = e.call("POST", "/api/v1/projects/alpha/defects", readerPAT,
		jsonBody(t, map[string]any{"title": "nope"}), nil); status != http.StatusForbidden {
		t.Fatalf("reader PAT files defect: %d, want 403", status)
	}

	// Last-used stamps (best-effort async - poll briefly).
	stamped := false
	for i := 0; i < 20 && !stamped; i++ {
		time.Sleep(150 * time.Millisecond)
		_, _, body = e.call("GET", "/api/v1/me/tokens", tok, nil, nil)
		for _, row := range body["data"].([]any) {
			if m, ok := row.(map[string]any); ok && m["last_used_at"] != nil {
				stamped = true
			}
		}
	}
	if !stamped {
		t.Fatal("last_used_at never stamped after PAT use")
	}
	// The list never carries key material.
	if strings.Contains(mustJSON(t, body), readerPAT) || strings.Contains(mustJSON(t, body), triagerPAT) {
		t.Fatal("PAT list leaked a token")
	}

	// Admin visibility: the PATs are ordinary keys in the admin list.
	status, _, body = e.call("GET", "/api/v1/admin/keys", adminToken, nil, nil)
	if status != http.StatusOK || !strings.Contains(mustJSON(t, body), "user:"+uid) {
		t.Fatalf("admin keys list missing the PATs: %d %v", status, body)
	}

	// Self-service revoke: immediate effect, idempotent 404 after.
	status, _, _ = e.call("DELETE", "/api/v1/me/tokens/"+triagerID, tok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("revoke own PAT: %d", status)
	}
	if status, _, _ = e.call("POST", "/api/v1/projects/alpha/defects", triagerPAT,
		jsonBody(t, map[string]any{"title": "dead"}), nil); status != http.StatusUnauthorized {
		t.Fatalf("revoked PAT still works: %d", status)
	}
	if status, _, _ = e.call("DELETE", "/api/v1/me/tokens/"+triagerID, tok, nil, nil); status != http.StatusNotFound {
		t.Fatalf("double revoke = %d, want 404", status)
	}
	// An override-less MEMBER delegates the org default (add-rbac-model):
	// an org-wide read-only token — the viewer bundle, every org project.
	// (A user with NO membership cannot log in at all — the door law —
	// so the nothing-to-delegate refusal is unreachable from this plane
	// and lives in the unit suite.)
	_ = apiCreateUser(t, e, "nobody.user", "password-one", false)
	nbTok := loginAs(t, e, "nobody.user", "password-one")
	status, _, body = e.call("POST", "/api/v1/me/tokens", nbTok,
		jsonBody(t, map[string]any{"name": "empty"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("member default mint = %d %v, want 201", status, body)
	}
	if nbData, _ := body["data"].(map[string]any); mustJSON(t, nbData["scopes"]) != `["read:*"]` {
		t.Fatalf("member default scopes = %v, want the org viewer bundle", nbData["scopes"])
	}
}

// TestLoginRateLimit pins the dedicated per-IP login cap: a burst of
// FAILURES from one IP hits 429, and — the fix-b4-musts B4-01 ruling —
// the CORRECT password meets the same 429 while the bucket is drained
// (every attempt counts; the pre-credential block check refuses before
// any bcrypt). The limiter is a refilling token bucket (capacity 10,
// +10/min), so the test bursts past the bucket's capacity rather than
// counting exact attempts.
func TestLoginRateLimit(t *testing.T) {
	// NOT t.Parallel: this test swaps the process-global auth.Now clock
	// (stepAuthClock), and the swap/restore is only safe with no other
	// test's server goroutines alive — parallel tests in this package
	// run concurrently once the sequential phase ends (race seen live:
	// the restore vs a parallel test's audit Record reading auth.Now).
	stepAuthClock(t) // deterministic bucket refill (see it_security_ratelimit_test.go)
	e := newAuthEnv(t, nil)
	_ = apiCreateUser(t, e, "limited.user", "password-one", false)
	limited := false
	for i := 0; i < 25 && !limited; i++ {
		status, _, body := e.call("POST", "/api/v1/auth/login", "",
			jsonBody(t, map[string]string{"login": "limited.user", "password": "wrong-pass-x"}), nil)
		switch status {
		case http.StatusUnauthorized: // attempt counted, password refused
		case http.StatusTooManyRequests:
			if body["error"] != "rate-limited" {
				t.Fatalf("429 without the rate-limited code: %v", body)
			}
			limited = true
		default:
			t.Fatalf("attempt %d = %d %v, want 401 or 429", i, status, body)
		}
	}
	if !limited {
		t.Fatal("25 rapid failures never hit the login cap")
	}
	// With the RIGHT password the cap now REFUSES TOO (fix-b4-musts
	// B4-01, FABLE-DECIDED: "a real bound beats 'the correct password is
	// never refused'" — the old fail-only pin, audit-fixes-4 finding 8,
	// inverted by the ruling): the pre-credential block check runs
	// BEFORE any bcrypt, so the drained per-IP bucket answers 429 for
	// the correct password exactly as for a wrong one. The bound is a
	// RATE: honest recovery is the Retry-After refill, not a bypass.
	status, hdr, body := e.call("POST", "/api/v1/auth/login", "",
		jsonBody(t, map[string]string{"login": "limited.user", "password": "password-one"}), nil)
	if status != http.StatusTooManyRequests {
		t.Fatalf("right password after cap = %d %v, want 429 — every attempt counts, correct or not", status, body)
	}
	if body["error"] != "rate-limited" || hdr.Get("Retry-After") == "" {
		t.Fatalf("the bounded correct attempt must be an honest rate-limited 429 with Retry-After: %v %q", body, hdr.Get("Retry-After"))
	}
}

// TestDisableDeleteRevokePATs pins review fix 1: disable and delete kill
// the account's PERSONAL ACCESS TOKENS too (api_keys has no FK to users
// - the machine credentials would otherwise outlive the account), with
// a pat.revoke audit row per key naming the cause.
func TestDisableDeleteRevokePATs(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	mintPAT := func(login string) (userID, pat string) {
		uid := apiCreateUser(t, e, login, "password-one", false)
		apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
		tok := loginAs(t, e, login, "password-one")
		status, _, body := e.call("POST", "/api/v1/me/tokens", tok,
			jsonBody(t, map[string]any{"name": login + " pat"}), nil)
		if status != http.StatusCreated {
			t.Fatalf("mint PAT for %s: %d %v", login, status, body)
		}
		pat, _ = body["token"].(string)
		if pat == "" {
			t.Fatalf("no token for %s: %v", login, body)
		}
		return uid, pat
	}

	// Disabled: the PAT worked, then dies with the account.
	disID, disPAT := mintPAT("disable.pat")
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", disPAT, nil, nil); status != http.StatusOK {
		t.Fatalf("PAT before disable: %d", status)
	}
	if status, _, _ := e.call("PUT", "/api/v1/admin/users/"+disID, adminToken,
		jsonBody(t, map[string]any{"disabled": true}), nil); status != http.StatusOK {
		t.Fatalf("disable: %d", status)
	}
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", disPAT, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("disabled user's PAT still answers: %d, want 401", status)
	}

	// Deleted: same terminal state (no FK cascade exists for keys).
	delID, delPAT := mintPAT("delete.pat")
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", delPAT, nil, nil); status != http.StatusOK {
		t.Fatalf("PAT before delete: %d", status)
	}
	if status, _, _ := e.call("DELETE", "/api/v1/admin/users/"+delID, adminToken, nil, nil); status != http.StatusNoContent {
		t.Fatalf("delete: %d", status)
	}
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", delPAT, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("deleted user's PAT still answers: %d, want 401", status)
	}

	// One pat.revoke audit row per key, naming the cause.
	status, _, body := e.call("GET", "/api/v1/admin/audit?limit=50", adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("audit: %d", status)
	}
	reasons := map[string]bool{}
	if rows, ok := body["data"].([]any); ok {
		for _, r := range rows {
			m, _ := r.(map[string]any)
			if m == nil || m["action"] != "pat.revoke" {
				continue
			}
			// after rides the wire as a bound JSON string.
			raw, _ := m["after"].(string)
			var after map[string]any
			if json.Unmarshal([]byte(raw), &after) == nil {
				if reason, _ := after["reason"].(string); reason != "" {
					reasons[reason] = true
				}
			}
		}
	}
	if !reasons["user-disabled"] || !reasons["user-deleted"] {
		t.Fatalf("pat.revoke audit rows missing causes (have %v)", reasons)
	}
}

// TestServiceRoleRunsCILane pins review fix 2: the service bundle carries
// uploads:read, so a service-role principal runs its whole CI lane -
// create testRun → upload → POLL the batch status → finish - without a
// 403 at the poll step.
func TestServiceRoleRunsCILane(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	svID := apiCreateUser(t, e, "ci.service", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+svID+"/roles/alpha", "service", "")
	svTok := loginAs(t, e, "ci.service", "password-one")

	// Create the run (results:write).
	status, _, body := e.call("POST", "/api/v1/projects/alpha/testruns", svTok,
		jsonBody(t, map[string]any{"external_ref": "svc#1", "executor": "svc"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("service creates testrun: %d %v", status, body)
	}
	runID, _ := body["id"].(string)

	// Upload the batch (results:write), kept live for the explicit finish.
	payload, contentType := multipartBody(t, allureFixture(t))
	status, _, body = e.call("POST", "/api/v1/projects/alpha/uploads?live=1", svTok,
		strings.NewReader(string(payload)),
		map[string]string{"Content-Type": contentType, "X-Testrun-Ref": "svc#1"})
	if status != http.StatusOK {
		t.Fatalf("service uploads batch: %d %v", status, body)
	}
	if body["lifecycle"] != "live" {
		t.Fatalf("live upload lifecycle = %v", body["lifecycle"])
	}
	batchID, _ := body["batchId"].(string)
	if batchID == "" {
		t.Fatalf("no batchId in %v", body)
	}

	// THE POLL (uploads:read - the review fix; this was the 403).
	status, _, body = e.call("GET", "/api/v1/uploads/"+batchID, svTok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("service polls batch status: %d %v - the service bundle needs uploads:read", status, body)
	}
	if _, ok := body["files"].([]any); !ok {
		t.Fatalf("batch status shape: %v", body)
	}

	// Finish (results:write).
	status, _, body = e.call("POST", "/api/v1/projects/alpha/testruns/"+runID+"/finish",
		svTok, strings.NewReader("{}"), nil)
	if status != http.StatusOK {
		t.Fatalf("service finishes testrun: %d %v", status, body)
	}
	if body["lifecycle"] != "finished" {
		t.Fatalf("finished lifecycle = %v", body["lifecycle"])
	}

	// add-rbac-model: the service OVERRIDE stays write-only (no read
	// wildcard — pinned at unit level), but the user's org viewer floor
	// reads. The narrowness that matters operationally: the CI LANE's
	// service KEY (scope-based) still has no read wildcard.
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", svTok, nil, nil); status != http.StatusOK {
		t.Fatalf("service user reads testruns: %d, want 200 (the org viewer floor; the service bundle itself stays write-only)", status)
	}
}

// TestProjectAdminStaysProjectScoped pins review fix 3: the project-admin
// role's wildcard is ROLE-sourced - full power on project routes inside
// the assigned projects, but never the no-project admin plane (KindGlobal
// takes unrestricted principals only: the admin token, a global-admin
// user, a global key). A PAT minted under the role inherits the same
// boundary. Only the users.is_admin flag is the everywhere variant.
func TestProjectAdminStaysProjectScoped(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedProj(t, e.dbh, "beta")

	paID := apiCreateUser(t, e, "project.admin", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+paID+"/roles/alpha", "admin", "")
	paTok := loginAs(t, e, "project.admin", "password-one")

	// Full power on project routes in alpha (testruns:write and project
	// settings are admin-role-only territory among human roles).
	if status, _, body := e.call("POST", "/api/v1/projects/alpha/testruns", paTok,
		jsonBody(t, map[string]any{"external_ref": "pa#1"}), nil); status != http.StatusCreated {
		t.Fatalf("project-admin creates testrun in alpha: %d %v", status, body)
	}
	if status, _, _ := e.call("PUT", "/api/v1/projects/alpha/settings", paTok,
		jsonBody(t, map[string]any{"values": map[string]any{"theme": "dark"}}), nil); status != http.StatusOK {
		t.Fatalf("project-admin writes alpha settings: %d", status)
	}
	// add-rbac-model: beta is IN-ORG — the org viewer floor reads it; the
	// project-admin STAR never widens beyond alpha for WRITES (beta writes
	// refuse by the org floor being read-only).
	if status, _, _ := e.call("GET", "/api/v1/projects/beta/testruns", paTok, nil, nil); status != http.StatusOK {
		t.Fatalf("project-admin reads beta (in-org): %d, want 200 (org viewer floor)", status)
	}

	// The admin plane refuses the role-sourced wildcard - even though the
	// flat scope set would grant every admin-resource scope. add-rbac-
	// model: with the org viewer floor the flat set no longer carries a
	// star for these surfaces, so the SCOPE check names the missing
	// resource first (an even more precise boundary verdict; the star
	// gate remains the belt for star-holding principals).
	for _, path := range []string{"/api/v1/admin/keys", "/api/v1/admin/users", "/api/v1/settings"} {
		status, _, body := e.call("GET", path, paTok, nil, nil)
		if status != http.StatusForbidden {
			t.Fatalf("project-admin at %s: %d, want 403 (role wildcards stay project-scoped)", path, status)
		}
		msg, _ := body["message"].(string)
		if !strings.Contains(msg, "unrestricted principal") && !strings.Contains(msg, "missing scope") {
			t.Fatalf("admin-plane denial must name the boundary: %v", body)
		}
	}

	// A PAT minted under the role inherits the same boundary: the `*`
	// works in-project, never on the admin plane.
	status, _, body := e.call("POST", "/api/v1/me/tokens", paTok,
		jsonBody(t, map[string]any{"name": "admin pat"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("project-admin mints PAT: %d %v", status, body)
	}
	pat, _ := body["token"].(string)
	data, _ := body["data"].(map[string]any)
	// add-rbac-model: the default mint intersects the minter's flat set —
	// the run-4 star containment keeps the project-admin wildcard OFF
	// default tokens, so the org viewer floor's read:* is the shape (the
	// star stays requestable only for instance-admin minters).
	if mustJSON(t, data["scopes"]) != `["read:*"]` || mustJSON(t, data["projects"]) != `["alpha"]` {
		t.Fatalf("PAT shape for a project-admin minter: %v", data)
	}
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", pat, nil, nil); status != http.StatusOK {
		t.Fatalf("admin-role PAT reads alpha: %d", status)
	}
	if status, _, _ := e.call("GET", "/api/v1/projects/beta/testruns", pat, nil, nil); status != http.StatusNotFound {
		t.Fatalf("admin-role PAT reads beta: %d, want 404", status)
	}
	if status, _, _ := e.call("GET", "/api/v1/admin/keys", pat, nil, nil); status != http.StatusForbidden {
		t.Fatalf("admin-role PAT at the admin plane: %d, want 403", status)
	}

	// The is_admin flag remains the everywhere variant (contrast case).
	_ = apiCreateUser(t, e, "flag.admin", "password-one", true)
	gaTok := loginAs(t, e, "flag.admin", "password-one")
	if status, _, _ := e.call("GET", "/api/v1/admin/keys", gaTok, nil, nil); status != http.StatusOK {
		t.Fatalf("global-admin flag at the admin plane: %d, want 200", status)
	}
}

// TestGroupDeleteCascadeHTTP pins the group-deletion cascade over HTTP
// (review fix 10): members and per-project roles vanish with the group,
// the member USERS survive untouched.
func TestGroupDeleteCascadeHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	u1 := apiCreateUser(t, e, "crew.one", "password-one", false)
	u2 := apiCreateUser(t, e, "crew.two", "password-one", false)
	gID := apiCreateGroup(t, e, "doomed-crew")
	for _, uid := range []string{u1, u2} {
		if status, _, _ := e.call("POST", "/api/v1/admin/groups/"+gID+"/members/"+uid, adminToken, nil, nil); status != http.StatusOK {
			t.Fatalf("add member %s: %d", uid, status)
		}
	}
	apiSetRole(t, e, "/api/v1/admin/groups/"+gID+"/roles/alpha", "developer", "")

	if status, _, _ := e.call("DELETE", "/api/v1/admin/groups/"+gID, adminToken, nil, nil); status != http.StatusNoContent {
		t.Fatalf("delete group: %d", status)
	}
	if status, _, _ := e.call("GET", "/api/v1/admin/groups/"+gID, adminToken, nil, nil); status != http.StatusNotFound {
		t.Fatalf("deleted group detail: %d, want 404", status)
	}
	// Idempotent second delete.
	if status, _, _ := e.call("DELETE", "/api/v1/admin/groups/"+gID, adminToken, nil, nil); status != http.StatusNotFound {
		t.Fatalf("double delete: %d, want 404", status)
	}

	// The cascade removed membership rows and role assignments...
	for _, q := range []string{
		`SELECT COUNT(*) FROM group_members WHERE group_id = ?`,
		`SELECT COUNT(*) FROM group_project_roles WHERE group_id = ?`,
	} {
		var n int
		if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(q), gID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("cascade left rows (%s): %v %d", q, err, n)
		}
	}
	// ...but the users survive, login and all.
	for _, login := range []string{"crew.one", "crew.two"} {
		loginAs(t, e, login, "password-one") // fatal if the account died
	}
}

// TestFailedLoginAuditActorClamped pins review fix 8: the failed-login
// audit actor clamps the raw body login (the JSON body accepts 64 KiB -
// the actor field must not echo it verbatim).
func TestFailedLoginAuditActorClamped(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	_ = apiCreateUser(t, e, "clamped.one", "password-one", false)
	long := strings.Repeat("a", 5000)
	if status, _, _ := e.call("POST", "/api/v1/auth/login", "",
		jsonBody(t, map[string]string{"login": long, "password": "wrong-pass-x"}), nil); status != http.StatusUnauthorized {
		t.Fatalf("long-login attempt = %d, want 401", status)
	}
	status, _, body := e.call("GET", "/api/v1/admin/audit?limit=20", adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("audit: %d", status)
	}
	found := false
	if rows, ok := body["data"].([]any); ok {
		for _, r := range rows {
			m, _ := r.(map[string]any)
			if m["action"] != "user.login.failed" {
				continue
			}
			found = true
			// 64 chars of login + the 3-byte ellipsis + the "login:" prefix.
			if actor, _ := m["actor"].(string); len(actor) > len("login:")+64+3 {
				t.Fatalf("failed-login actor not clamped: %d chars %q…", len(actor), actor[:40])
			}
		}
	}
	if !found {
		t.Fatal("no user.login.failed audit row")
	}
}

// TestLoginAccountRateLimitRotationProof is the run-3 regression
// (auth-ipratelimiter-unbounded-bucket-cardinality family): the per-IP
// login cap alone hands IPv6-rotating brute-forcers a fresh 10/min
// budget per address - the per-ACCOUNT bucket keeps the brute-force
// bound attached to the LOGIN being guessed. 20 failed logins for ONE
// account from 20 DISTINCT trusted-proxy client IPs (every per-IP
// bucket fresh) still reach the 429; a different account from the same
// IPs is unaffected.
func TestLoginAccountRateLimitRotationProof(t *testing.T) {
	// NOT t.Parallel: swaps the process-global auth.Now clock (see
	// TestLoginRateLimit's note — the same race, seen swap-vs-swap).
	stepAuthClock(t) // deterministic bucket refill (see it_security_ratelimit_test.go)
	e := newAuthEnv(t, func(cfg *config.Config) { cfg.TrustedProxies = []string{"127.0.0.1"} })
	_ = apiCreateUser(t, e, "rot.target", "password-one", false)
	_ = apiCreateUser(t, e, "other.user", "password-one", false)
	loginFrom := func(ip, login, pass string) (int, map[string]any) {
		status, _, body := e.call("POST", "/api/v1/auth/login", "",
			jsonBody(t, map[string]string{"login": login, "password": pass}),
			map[string]string{"X-Forwarded-For": ip})
		return status, body
	}
	// Every attempt rotates to a fresh /64 (fix-b4-20 ordering note:
	// the per-IP spend runs FIRST and one /64 is ONE IP bucket —
	// host-bit rotation inside it drains the shared bucket; the old
	// account-check-first order masked that): no per-IP bucket is ever
	// drained twice, so ONLY the account-side bucket can bound the run.
	saw429 := false
	for i := 0; i < 20; i++ {
		ip := fmt.Sprintf("2001:db8:%x::1", i)
		status, body := loginFrom(ip, "rot.target", "wrong-pass-x")
		switch status {
		case http.StatusUnauthorized: // attempt counted, password refused
		case http.StatusTooManyRequests:
			if body["message"] != "too many failed login attempts for this account" {
				t.Fatalf("429 from the wrong limiter: %v", body)
			}
			saw429 = true
		default:
			t.Fatalf("attempt %d = %d %v, want 401 or the account 429", i, status, body)
		}
	}
	if !saw429 {
		t.Fatal("20 rotated-IP attempts for one account never hit the per-account cap")
	}
	// The cap is account-keyed, not IP-keyed: a DIFFERENT account from
	// a DIFFERENT /64 (fix-b4-musts keys IPv6 on the prefix — the attack
	// range shares one bucket, so the survivor needs its own) still logs
	// in fine (no cross-account contamination). The blind-bucket
	// property (right password also refused while drained) is pinned by
	// TestLoginRateLimit's same-IP variant - here the refill window
	// would race the bcrypt-slow attempts.
	if status, _ := loginFrom("2001:db8:1::99", "other.user", "password-one"); status != http.StatusOK {
		t.Fatalf("other account login = %d, want 200 (no cross-account contamination)", status)
	}
}
