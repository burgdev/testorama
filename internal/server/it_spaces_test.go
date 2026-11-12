// Spaces integration tests (openspec add-spaces): the admin CRUD
// surface with audited membership, the scope wall (spaces is
// admin-bundled — read:* never unlocks it, and a project-bounded
// wildcard never opens the global plane), the explicit-beats-inherited
// enforcement through the single middleware, and the space plane of the
// effective-settings resolution.
package server_test

import (
	"net/http"
	"testing"
)

// apiCreateSpace creates a space through the admin API (fatal on error).
func apiCreateSpace(t *testing.T, e *authEnv, name string) string {
	t.Helper()
	status, _, body := e.admin("POST", "/api/v1/admin/spaces",
		jsonBody(t, map[string]any{"name": name, "description": "it space", "position": 0}))
	if status != http.StatusCreated {
		t.Fatalf("create space %s: status %d body %v", name, status, body)
	}
	id, _ := body["data"].(map[string]any)["id"].(string)
	return id
}

func apiAssignSpace(t *testing.T, e *authEnv, spaceID, project string) {
	t.Helper()
	status, _, body := e.admin("POST",
		"/api/v1/admin/spaces/"+spaceID+"/projects/"+project, nil)
	if status != http.StatusOK {
		t.Fatalf("assign %s -> %s: status %d body %v", project, spaceID, status, body)
	}
}

func TestSpacesAdminSurface(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "pay-api")
	seedProj(t, e.dbh, "shop-api")

	// CRUD + honest duplicates.
	status, _, body := e.admin("POST", "/api/v1/admin/spaces",
		jsonBody(t, map[string]any{"name": "Payments", "description": "the payments lane"}))
	if status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["name"] != "Payments" {
		t.Fatalf("record: %v", data)
	}
	spaceID, _ := data["id"].(string)
	status, _, _ = e.admin("POST", "/api/v1/admin/spaces",
		jsonBody(t, map[string]any{"name": "Payments"}))
	if status != http.StatusConflict {
		t.Fatalf("duplicate name = %d, want 409", status)
	}
	status, _, _ = e.admin("POST", "/api/v1/admin/spaces",
		jsonBody(t, map[string]any{"name": "  "}))
	if status != http.StatusBadRequest {
		t.Fatalf("blank name = %d, want 400", status)
	}
	status, _, _ = e.admin("GET", "/api/v1/admin/spaces/ghost", nil)
	if status != http.StatusNotFound {
		t.Fatalf("unknown space = %d, want 404", status)
	}

	// Assign a member (audited); unknown project 404s with guidance.
	apiAssignSpace(t, e, spaceID, "pay-api")
	status, _, body = e.admin("POST", "/api/v1/admin/spaces/"+spaceID+"/projects/ghost", nil)
	if status != http.StatusNotFound {
		t.Fatalf("assign unknown project = %d, want 404", status)
	}
	if code, _ := body["error"].(string); code != "project-not-found" {
		t.Fatalf("assign unknown project code = %v", body)
	}

	// Detail joins members + grant lanes.
	status, _, body = e.admin("GET", "/api/v1/admin/spaces/"+spaceID, nil)
	if status != http.StatusOK {
		t.Fatalf("get: %d", status)
	}
	data, _ = body["data"].(map[string]any)
	if members, _ := data["members"].([]any); len(members) != 1 {
		t.Fatalf("members: %v", data["members"])
	}

	// The space KV plane: set + effective fill for the member project.
	status, _, _ = e.admin("PUT", "/api/v1/admin/spaces/"+spaceID+"/settings",
		jsonBody(t, map[string]any{"values": map[string]any{"theme": "dark"}}))
	if status != http.StatusOK {
		t.Fatalf("space settings set: %d", status)
	}
	status, _, body = e.admin("GET", "/api/v1/projects/pay-api/settings/effective", nil)
	if status != http.StatusOK {
		t.Fatalf("effective: %d", status)
	}
	spaceSourced := false
	for _, r := range body["data"].([]any) {
		if m, _ := r.(map[string]any); m["key"] == "theme" && m["source"] == "space" {
			spaceSourced = true
		}
	}
	if !spaceSourced {
		t.Fatalf("space plane missing from effective: %v", body["data"])
	}

	// Unassign (audited) + update + delete.
	status, _, _ = e.admin("DELETE", "/api/v1/admin/spaces/"+spaceID+"/projects/pay-api", nil)
	if status != http.StatusNoContent {
		t.Fatalf("unassign: %d", status)
	}
	status, _, _ = e.admin("PUT", "/api/v1/admin/spaces/"+spaceID,
		jsonBody(t, map[string]any{"name": "Payments Renamed"}))
	if status != http.StatusOK {
		t.Fatalf("update: %d", status)
	}
	status, _, _ = e.admin("DELETE", "/api/v1/admin/spaces/"+spaceID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete: %d", status)
	}

	// Audit captured assign/unassign (the dispatch contract) + CRUD.
	status, _, body = e.call("GET", "/api/v1/admin/audit?limit=100", adminToken, nil, nil)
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
	for _, want := range []string{"space.create", "space.project.assign", "space.project.unassign",
		"space.settings.set", "space.update", "space.delete"} {
		if !actions[want] {
			t.Fatalf("audit missing %q (have %v)", want, actions)
		}
	}
}

// TestSpacesScopeWall pins the admin bundling: read:* never unlocks the
// spaces surface; explicit spaces scopes do; a project-bounded wildcard
// (the project-admin ROLE in a session) never opens the global plane.
func TestSpacesScopeWall(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)

	// A viewer wildcard key: reads projects, never spaces.
	_, viewer := e.createKey(`{"name":"v","scopes":["read:*"],"projects":[]}`)
	status, _, _ := e.call("GET", "/api/v1/admin/spaces", viewer, nil, nil)
	if status != http.StatusForbidden {
		t.Fatalf("read:* spaces list = %d, want 403", status)
	}
	status, _, _ = e.call("GET", "/api/v1/projects", viewer, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("read:* projects list = %d, want 200", status)
	}

	// A scoped spaces key: reads yes, writes no.
	_, reader := e.createKey(`{"name":"sr","scopes":["spaces:read"],"projects":[]}`)
	status, _, _ = e.call("GET", "/api/v1/admin/spaces", reader, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("spaces:read list = %d, want 200", status)
	}
	status, _, _ = e.call("POST", "/api/v1/admin/spaces", reader,
		jsonBody(t, map[string]any{"name": "Nope"}), nil)
	if status != http.StatusForbidden {
		t.Fatalf("spaces:read create = %d, want 403", status)
	}
	_, writer := e.createKey(`{"name":"sw","scopes":["spaces:write"],"projects":[]}`)
	status, _, _ = e.call("POST", "/api/v1/admin/spaces", writer,
		jsonBody(t, map[string]any{"name": "Written"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("spaces:write create = %d, want 201", status)
	}

	// A project-admin ROLE user (role-sourced *): project routes yes,
	// the spaces plane no (the KindGlobal wildcard gate).
	seedProj(t, e.dbh, "proj-a")
	status, _, body := e.admin("POST", "/api/v1/admin/users",
		jsonBody(t, map[string]any{"login": "proj.admin", "password": "password-pa"}))
	if status != http.StatusCreated {
		t.Fatalf("create user: %d", status)
	}
	uid, _ := body["data"].(map[string]any)["id"].(string)
	status, _, _ = e.admin("PUT", "/api/v1/admin/users/"+uid+"/roles/proj-a",
		jsonBody(t, map[string]any{"role": "admin"}))
	if status != http.StatusOK {
		t.Fatalf("set role: %d", status)
	}
	tok := loginAs(t, e, "proj.admin", "password-pa")
	status, _, _ = e.call("GET", "/api/v1/projects/proj-a/testruns", tok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("project-admin project route = %d, want 200", status)
	}
	status, _, _ = e.call("GET", "/api/v1/admin/spaces", tok, nil, nil)
	if status != http.StatusForbidden {
		t.Fatalf("project-admin spaces = %d, want 403", status)
	}
}

// TestSpacesRoleEnforcement pins explicit-beats-inherited through the
// single middleware: a space grant fills member projects without
// explicit grants, a project role always wins, and nothing reaches
// ungrouped projects. The project listing groups by space for the
// granted user.
func TestSpacesRoleEnforcement(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "pay-api")
	seedProj(t, e.dbh, "pay-web")
	seedProj(t, e.dbh, "shop-api")
	spaceID := apiCreateSpace(t, e, "Payments")
	apiAssignSpace(t, e, spaceID, "pay-api")
	apiAssignSpace(t, e, spaceID, "pay-web")

	// A user whose GROUP carries an editor grant on the space.
	userID := apiCreateUser(t, e, "space.dev", "password-sd", false)
	groupID := apiCreateGroup(t, e, "payments")
	status, _, _ := e.admin("POST", "/api/v1/admin/groups/"+groupID+"/members/"+userID, nil)
	if status != http.StatusOK {
		t.Fatalf("add member: %d", status)
	}
	status, _, _ = e.admin("PUT", "/api/v1/admin/groups/"+groupID+"/space-roles/"+spaceID,
		jsonBody(t, map[string]any{"role": "developer"}))
	if status != http.StatusOK {
		t.Fatalf("set space role: %d", status)
	}
	status, _, _ = e.admin("PUT", "/api/v1/admin/users/"+userID+"/space-roles/"+spaceID,
		jsonBody(t, map[string]any{"role": "viewer"}))
	if status != http.StatusOK {
		t.Fatalf("set user space role: %d", status)
	}

	// The user detail carries the direct space grants (the detail lane
	// mirrors the space side's role listing).
	status, _, body := e.admin("GET", "/api/v1/admin/users/"+userID, nil)
	if status != http.StatusOK {
		t.Fatalf("user detail: %d", status)
	}
	data, _ := body["data"].(map[string]any)
	spaceRoles, _ := data["space_roles"].([]any)
	foundGrant := false
	for _, r := range spaceRoles {
		if m, ok := r.(map[string]any); ok && m["principal_id"] == spaceID && m["role"] == "viewer" && m["kind"] == "space" {
			foundGrant = true
		}
	}
	if !foundGrant {
		t.Fatalf("user detail space_roles = %v, want the Payments viewer grant", spaceRoles)
	}

	tok := loginAs(t, e, "space.dev", "password-sd")

	// The space grant fills both members: reads everywhere, the editor
	// bundle's filters:write on at least one lane.
	for _, p := range []string{"pay-api", "pay-web"} {
		status, _, _ = e.call("GET", "/api/v1/projects/"+p+"/testruns", tok, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("space grant read %s = %d, want 200", p, status)
		}
	}
	status, _, _ = e.call("POST", "/api/v1/projects/pay-web/filters", tok,
		jsonBody(t, map[string]any{"name": "f1", "filter": "status==failed"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("space grant editor write = %d, want 201", status)
	}

	// The ungrouped project: pre-RBAC a space-scoped user was 404'd by
	// the project restriction; as an org MEMBER (add-rbac-model viewer
	// floor) the same project is readable — space grants narrow what
	// they narrow, the org floor still reads. WRITE powers on it stay
	// refused (the space's editor never reached it).
	status, _, _ = e.call("GET", "/api/v1/projects/shop-api/testruns", tok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("ungrouped project read = %d, want 200 (the org viewer floor)", status)
	}

	// Explicit beats inherited: viewer ON THE PROJECT freezes pay-api at
	// viewer — the space's editor stops mattering there.
	status, _, _ = e.admin("PUT", "/api/v1/admin/users/"+userID+"/roles/pay-api",
		jsonBody(t, map[string]any{"role": "viewer"}))
	if status != http.StatusOK {
		t.Fatalf("set project role: %d", status)
	}
	status, _, _ = e.call("POST", "/api/v1/projects/pay-api/filters", tok,
		jsonBody(t, map[string]any{"name": "f2", "filter": "status==failed"}), nil)
	if status != http.StatusForbidden {
		t.Fatalf("explicit viewer lost to space editor = %d, want 403", status)
	}

	// The listing the picker consumes: grouped rows carry their space,
	// and only the reachable projects appear for this user.
	status, _, body = e.call("GET", "/api/v1/projects", tok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("projects list: %d", status)
	}
	seen := map[string]map[string]any{}
	for _, r := range body["data"].([]any) {
		if m, ok := r.(map[string]any); ok {
			seen[m["id"].(string)] = m
		}
	}
	// add-rbac-model: an org MEMBER's listing carries every org project
	// (the viewer floor) — the two space members PLUS the ungrouped one;
	// the space fields still decorate the members.
	if len(seen) != 3 {
		t.Fatalf("project list = %v, want the two member projects plus the org-floor ungrouped one", seen)
	}
	if seen["pay-api"]["spaceId"] != spaceID || seen["pay-api"]["spaceName"] != "Payments" {
		t.Fatalf("space fields missing: %v", seen["pay-api"])
	}

	// Clearing the space grant drops the filled access (pay-web is the
	// remaining filled member; pay-api keeps its explicit viewer).
	status, _, _ = e.admin("DELETE", "/api/v1/admin/groups/"+groupID+"/space-roles/"+spaceID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("clear group space role: %d", status)
	}
	status, _, _ = e.admin("DELETE", "/api/v1/admin/users/"+userID+"/space-roles/"+spaceID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("clear user space role: %d", status)
	}
	// add-rbac-model: clearing the space grant drops the FILLED override
	// — but the org viewer floor keeps pay-web READABLE (200, read-only);
	// the pre-RBAC 404 was the project restriction the org floor lifted.
	status, _, _ = e.call("GET", "/api/v1/projects/pay-web/testruns", tok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("cleared space grant dropped the org-floor read on pay-web = %d, want 200", status)
	}
	// The override's WRITE powers are gone with the grant: the space's
	// editor bundle no longer applies (writes refuse).
	status, _, _ = e.call("POST", "/api/v1/projects/pay-web/defects", tok,
		jsonBody(t, map[string]any{"title": "floor probe", "category": "product"}), nil)
	if status != http.StatusForbidden {
		t.Fatalf("cleared space grant kept write powers = %d, want 403", status)
	}
	status, _, _ = e.call("GET", "/api/v1/projects/pay-api/testruns", tok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("explicit grant lost with the space clear = %d, want 200", status)
	}
}
