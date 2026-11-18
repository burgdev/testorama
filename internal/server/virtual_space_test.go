// Space-bound virtual projects (openspec add-space-scope, owner ruling
// 2026-11-09 verbatim: "We dont need space wide runs and dashboards, but
// virtual projects are space bound"): the Go half's end-to-end law —
// the one-space write validation (same-space ok, cross-space refused
// naming every offender with its space, ungrouped-only ok, grandfathered
// cross-space rows refusing every edit until repaired), the space field
// round-tripping on the admin CRUD + the projects listing, and the
// honesty of the stamped binding (member moves re-stamp it immediately
// — the assign/unassign paths re-derive every affected virtual project,
// so no read ever serves a space the member set no longer shares; the
// next write still refuses a set that diverged).
package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// vsEnv seeds the cast: two spaces (Payments holding pay-api + pay-web,
// Shop holding shop-api) and one ungrouped project (edge-raw).
func vsEnv(t *testing.T) (e *authEnv, payments, shop string) {
	t.Helper()
	e = newAuthEnv(t, nil)
	for _, p := range []string{"pay-api", "pay-web", "shop-api", "edge-raw"} {
		seedProj(t, e.dbh, p)
	}
	payments = apiCreateSpace(t, e, "Payments")
	shop = apiCreateSpace(t, e, "Shop")
	apiAssignSpace(t, e, payments, "pay-api")
	apiAssignSpace(t, e, payments, "pay-web")
	apiAssignSpace(t, e, shop, "shop-api")
	return e, payments, shop
}

// vsCreate creates a virtual project (admin) and returns status + body.
func vsCreate(t *testing.T, e *authEnv, members ...string) (int, map[string]any) {
	t.Helper()
	status, _, body := e.admin("POST", "/api/v1/admin/virtual-projects",
		jsonBody(t, map[string]any{"name": "vs-" + strings.Join(members, "-"), "members": members}))
	return status, body
}

// vsPut issues a partial PUT (admin).
func vsPut(t *testing.T, e *authEnv, id string, body map[string]any) (int, map[string]any) {
	t.Helper()
	status, _, parsed := e.admin("PUT", "/api/v1/admin/virtual-projects/"+id, jsonBody(t, body))
	return status, parsed
}

// TestVirtualProjectSpaceBoundWrites pins the one-space law on the write
// paths: same-space members bind (the space rides the response), a mixed
// set refuses naming EVERY member with its resolved space, ungrouped-only
// members are fine, and ungrouped+spaced mixes refuse like two spaces.
func TestVirtualProjectSpaceBoundWrites(t *testing.T) {
	e, payments, _ := vsEnv(t)

	// Same space: creatable, binding stamped on the wire.
	status, body := vsCreate(t, e, "pay-api", "pay-web")
	if status != http.StatusCreated {
		t.Fatalf("same-space create = %d: %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["spaceId"] != payments || data["spaceName"] != "Payments" {
		t.Fatalf("create binding: spaceId=%v spaceName=%v, want %s/Payments", data["spaceId"], data["spaceName"], payments)
	}
	if id, _ := data["id"].(string); id == "" {
		t.Fatalf("create response id: %v", body)
	}

	// Cross space: refused, code + message honest about every offender.
	status, body = vsCreate(t, e, "pay-api", "shop-api")
	if status != http.StatusBadRequest {
		t.Fatalf("cross-space create = %d: %v", status, body)
	}
	if code, _ := body["error"].(string); code != "cross-space-members" {
		t.Fatalf("cross-space code = %v, want cross-space-members", body)
	}
	msg, _ := body["message"].(string)
	for _, want := range []string{"pay-api", "Payments", "shop-api", "Shop"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("cross-space message %q must name %q", msg, want)
		}
	}

	// Ungrouped-only: creatable, NO binding on the wire.
	status, body = vsCreate(t, e, "edge-raw")
	if status != http.StatusCreated {
		t.Fatalf("ungrouped create = %d: %v", status, body)
	}
	data, _ = body["data"].(map[string]any)
	if v, ok := data["spaceId"]; ok && v != "" {
		t.Fatalf("ungrouped binding must be absent, got spaceId=%v", v)
	}

	// Ungrouped + spaced: refused exactly like two spaces (NULL is its
	// own value — a mix is a mix).
	status, body = vsCreate(t, e, "pay-api", "edge-raw")
	if status != http.StatusBadRequest {
		t.Fatalf("ungrouped+spaced create = %d: %v", status, body)
	}
	if code, _ := body["error"].(string); code != "cross-space-members" {
		t.Fatalf("ungrouped+spaced code = %v", body)
	}
	msg, _ = body["message"].(string)
	if !strings.Contains(msg, "edge-raw (ungrouped)") {
		t.Fatalf("ungrouped offender must be named: %q", msg)
	}

	// Duplicates never mask a divergence: the deduped set still refuses.
	status, body = vsCreate(t, e, "pay-api", "pay-api", "shop-api")
	if status != http.StatusBadRequest {
		t.Fatalf("deduped cross-space create = %d: %v", status, body)
	}
}

// apiUnassignSpace removes a project from a space through the admin
// API (204 on success — the unassign path is the other member move).
func apiUnassignSpace(t *testing.T, e *authEnv, spaceID, project string) {
	t.Helper()
	status, _, body := e.admin("DELETE",
		"/api/v1/admin/spaces/"+spaceID+"/projects/"+project, nil)
	if status != http.StatusNoContent {
		t.Fatalf("unassign %s from %s: status %d body %v", project, spaceID, status, body)
	}
}

// vsPublicBinding reads one virtual project's space binding off the
// PUBLIC projects listing (the viewer surface — same binding, no
// member ids needed). The slug rides with it (fix-ledger-go): the
// listing carries the space's server-derived slug.
func vsPublicBinding(t *testing.T, e *authEnv, id string) (sid, sname string) {
	t.Helper()
	status, _, body := e.admin("GET", "/api/v1/projects", nil)
	if status != http.StatusOK {
		t.Fatalf("projects list = %d: %v", status, body)
	}
	for _, raw := range body["data"].([]any) {
		if m, ok := raw.(map[string]any); ok && m["id"] == id {
			sid, _ = m["spaceId"].(string)
			sname, _ = m["spaceName"].(string)
			return sid, sname
		}
	}
	t.Fatalf("virtual project %s missing from the public listing", id)
	return "", ""
}

// vsPublicSlug reads one row's spaceSlug off the public listing ("
// when the row is absent).
func vsPublicSlug(t *testing.T, e *authEnv, id string) string {
	t.Helper()
	status, _, body := e.admin("GET", "/api/v1/projects", nil)
	if status != http.StatusOK {
		t.Fatalf("projects list = %d: %v", status, body)
	}
	for _, raw := range body["data"].([]any) {
		if m, ok := raw.(map[string]any); ok && m["id"] == id {
			slug, _ := m["spaceSlug"].(string)
			return slug
		}
	}
	return ""
}

// TestVirtualProjectBindingFollowsMemberMove pins the review fold: a
// member project changing space re-derives every affected virtual
// project's binding IMMEDIATELY (no virtual-project write involved) —
// converging moves re-stamp the new space (id AND name, admin read and
// public listing alike), diverging moves drop the binding (the OLD
// space's id and name must not survive the move — that name could
// reach a viewer who can no longer see the space), and unassignment
// follows the same law.
func TestVirtualProjectBindingFollowsMemberMove(t *testing.T) {
	e, payments, shop := vsEnv(t)

	id := vtCreate(t, e, `{"name":"vs-follow","members":["pay-api","pay-web"]}`)
	if sid, _ := vsPublicBinding(t, e, id); sid != payments {
		t.Fatalf("initial binding = %q, want %s", sid, payments)
	}

	// Diverging move (pay-web -> Shop): the mixed set drops the binding
	// at once — no stale Payments id/name on the admin read.
	apiAssignSpace(t, e, shop, "pay-web")
	status, _, body := e.admin("GET", "/api/v1/admin/virtual-projects/"+id, nil)
	if status != http.StatusOK {
		t.Fatalf("post-diverge get = %d: %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if sid, ok := data["spaceId"]; ok && sid != "" {
		t.Fatalf("diverged binding = %v, want empty (stale space id leaked)", sid)
	}
	if sn, ok := data["spaceName"]; ok && sn != "" {
		t.Fatalf("diverged binding name = %v, want empty (stale space name leaked)", sn)
	}

	// Converging move (pay-api -> Shop too): both members share Shop —
	// the binding re-stamps the NEW space on the admin read AND the
	// public listing (id + name both follow).
	apiAssignSpace(t, e, shop, "pay-api")
	status, _, body = e.admin("GET", "/api/v1/admin/virtual-projects/"+id, nil)
	if status != http.StatusOK {
		t.Fatalf("post-converge get = %d: %v", status, body)
	}
	data, _ = body["data"].(map[string]any)
	if data["spaceId"] != shop || data["spaceName"] != "Shop" {
		t.Fatalf("converged binding = %v/%v, want %s/Shop", data["spaceId"], data["spaceName"], shop)
	}
	if sid, sname := vsPublicBinding(t, e, id); sid != shop || sname != "Shop" {
		t.Fatalf("public binding = %q/%q, want %s/Shop", sid, sname, shop)
	}
	// The server's own slug rides the public row too (fix-ledger-go,
	// the İ edge): the client resolves healed slug segments against
	// THIS value, never a mirrored grammar.
	if slug := vsPublicSlug(t, e, id); slug != "shop" {
		t.Fatalf("public spaceSlug = %q; want the server slug shop", slug)
	}

	// Unassignment diverges the same way: pulling pay-web out of Shop
	// leaves the set mixed — the binding empties at once.
	apiUnassignSpace(t, e, shop, "pay-web")
	status, _, body = e.admin("GET", "/api/v1/admin/virtual-projects/"+id, nil)
	if status != http.StatusOK {
		t.Fatalf("post-unassign get = %d: %v", status, body)
	}
	if sid, ok := body["data"].(map[string]any)["spaceId"]; ok && sid != "" {
		t.Fatalf("post-unassign binding = %v, want empty", sid)
	}
}

// TestVirtualProjectSpaceGrandfathered pins "validated on next write":
// a stored cross-space row (a member MOVED spaces after the binding was
// stamped — the migration-era shape) refuses every edit, rename
// included, until its member set shares one space again; the repairing
// write re-stamps the binding and ordinary edits flow once more.
func TestVirtualProjectSpaceGrandfathered(t *testing.T) {
	e, payments, shop := vsEnv(t)

	// A compliant row (all members in Payments)…
	status, body := vsCreate(t, e, "pay-api", "pay-web")
	if status != http.StatusCreated {
		t.Fatalf("create = %d: %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	id, _ := data["id"].(string)

	// …goes cross-space when a member moves (single-level containers:
	// assigning shop-api's space to pay-web MOVES it out of Payments).
	apiAssignSpace(t, e, shop, "pay-web")

	// The binding follows the move IMMEDIATELY (the assign path
	// re-stamps every affected virtual project — no stale id/name):
	// the now-mixed set reads as unbound on the wire (mixed is not a
	// value anyone may write, so the wire never presents one).
	status, _, body = e.admin("GET", "/api/v1/admin/virtual-projects/"+id, nil)
	if status != http.StatusOK {
		t.Fatalf("get = %d: %v", status, body)
	}
	if sid, ok := body["data"].(map[string]any)["spaceId"]; ok && sid != "" {
		t.Fatalf("post-move binding = %v, want empty (the member set went mixed — a stale %s must not survive the move)", sid, payments)
	}

	// A rename-only write (members untouched) revalidates the stored
	// set and refuses with the offenders named.
	status, body = vsPut(t, e, id, map[string]any{"name": "renamed"})
	if status != http.StatusBadRequest {
		t.Fatalf("grandfathered rename = %d: %v", status, body)
	}
	if code, _ := body["error"].(string); code != "cross-space-members" {
		t.Fatalf("grandfathered rename code = %v", body)
	}
	msg, _ := body["message"].(string)
	for _, want := range []string{"pay-api", "pay-web", "Shop"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("grandfathered message %q must name %q", msg, want)
		}
	}

	// Replacing members with a still-mixed set keeps refusing.
	status, body = vsPut(t, e, id, map[string]any{"members": []string{"pay-api", "shop-api"}})
	if status != http.StatusBadRequest {
		t.Fatalf("mixed member replace = %d: %v", status, body)
	}

	// Repairing members (one space — dropping the member that moved)
	// unsticks the row and re-stamps the binding on the SAME write.
	status, body = vsPut(t, e, id, map[string]any{"members": []string{"pay-api"}, "name": "renamed"})
	if status != http.StatusOK {
		t.Fatalf("repairing replace = %d: %v", status, body)
	}
	data, _ = body["data"].(map[string]any)
	if data["name"] != "renamed" || data["spaceId"] != payments || data["spaceName"] != "Payments" {
		t.Fatalf("repaired row: %v", data)
	}
	if members, _ := data["members"].([]any); len(members) != 1 || members[0] != "pay-api" {
		t.Fatalf("repaired members: %v", data["members"])
	}

	// Ordinary edits flow again (the row revalidated clean).
	status, body = vsPut(t, e, id, map[string]any{"position": 7})
	if status != http.StatusOK {
		t.Fatalf("post-repair rename = %d: %v", status, body)
	}
	if data, _ := body["data"].(map[string]any); data["spaceId"] != payments {
		t.Fatalf("post-repair binding: %v", data)
	}
}

// TestVirtualProjectSpaceWireRoundTrip pins the space field across every
// read surface: the admin CRUD (create/get/list) and the PUBLIC projects
// listing (where non-admin viewers would read it — no member ids
// needed), plus the empty wire for ungrouped rows.
func TestVirtualProjectSpaceWireRoundTrip(t *testing.T) {
	e, payments, _ := vsEnv(t)

	spaced := vtCreate(t, e, `{"name":"vs-spaced","members":["pay-api","pay-web"]}`)
	ungrouped := vtCreate(t, e, `{"name":"vs-ungrouped","members":["edge-raw"]}`)

	// One row.
	status, _, body := e.admin("GET", "/api/v1/admin/virtual-projects/"+spaced, nil)
	if status != http.StatusOK {
		t.Fatalf("get = %d: %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["spaceId"] != payments || data["spaceName"] != "Payments" {
		t.Fatalf("get binding: %v", data)
	}

	// The listing.
	status, _, body = e.admin("GET", "/api/v1/admin/virtual-projects", nil)
	if status != http.StatusOK {
		t.Fatalf("list = %d: %v", status, body)
	}
	bindings := map[string][2]string{}
	for _, raw := range body["data"].([]any) {
		m, _ := raw.(map[string]any)
		sid, _ := m["spaceId"].(string)
		sname, _ := m["spaceName"].(string)
		bindings[m["id"].(string)] = [2]string{sid, sname}
	}
	if bindings[spaced] != [2]string{payments, "Payments"} {
		t.Fatalf("list binding for %s: %v", spaced, bindings[spaced])
	}
	if b := bindings[ungrouped]; b != [2]string{"", ""} {
		t.Fatalf("ungrouped list binding must be empty: %v", b)
	}

	// The PUBLIC projects listing (the viewer surface): the virtual
	// entry carries kind/members plus the SAME binding.
	status, _, body = e.admin("GET", "/api/v1/projects", nil)
	if status != http.StatusOK {
		t.Fatalf("projects list = %d: %v", status, body)
	}
	rows := map[string]map[string]any{}
	for _, raw := range body["data"].([]any) {
		if m, ok := raw.(map[string]any); ok && m["kind"] == "virtual" {
			rows[m["id"].(string)] = m
		}
	}
	if len(rows) != 2 {
		t.Fatalf("virtual entries: %d (%v)", len(rows), body["data"])
	}
	if rows[spaced]["spaceId"] != payments || rows[spaced]["spaceName"] != "Payments" {
		t.Fatalf("public listing binding: %v", rows[spaced])
	}
	if sid, ok := rows[ungrouped]["spaceId"]; ok && sid != "" {
		t.Fatalf("ungrouped public binding must be absent: %v", rows[ungrouped])
	}
}
