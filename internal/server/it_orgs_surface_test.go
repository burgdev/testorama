// it_orgs_surface_test.go — THE ORG SURFACE BATTERY (openspec
// add-orgs-tenancy slice 3, tasks 3.1-3.3):
//
//  1. ROOT PLANE — org CRUD over the wire: the slug naming laws (the
//     400/409 shapes), the list with census counts, renames (a slug
//     rename writes the host-redirect row), the delete refusals and
//     the empty-org delete.
//  2. ORG ADMIN SURFACE — the governance plane: members roster, the
//     settings tier (secret masking over the wire, typed validation),
//     the org's PATs (list + admin revoke). Plane laws: an org-bound
//     owner/admin reaches their OWN org only (a foreign org is the
//     byte-identical 404 of a ghost); a content-plane principal
//     (viewer) gets 403; a NON-instance org owner's content wildcard
//     never opens the root plane (the star gate).
//  3. SETTINGS TIER — the org scope feeds the effective resolution
//     (source "org"), explicit-beats-inherited still holds.
//  4. SLUG FORWARDING — space create/rename/claim write the
//     slug_history laws through the API (current-owner-wins,
//     prune-on-yield).
package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/orgs"
)

// orgSurfaceEnv is a sweepEnv with the org-plane cast: the instance
// absorber (owner + instance flag), a NON-instance org owner, a plain
// viewer, and the seeded second org for cross-org probes.
type orgSurfaceEnv struct {
	*sweepEnv
	instToken   string // the admin token (instance scope)
	instSess    string // the absorber session (owner + instance)
	ownerLogin  string
	ownerSess   string // NON-instance org owner (the star-gate probe)
	viewerSess  string // a content-plane member (the 403 probe)
	secondOrgID string
}

func bootOrgSurfaceEnv(t *testing.T) *orgSurfaceEnv {
	t.Helper()
	e := &orgSurfaceEnv{sweepEnv: bootSweepEnv(t, func(cfg *config.Config) {})}
	e.instToken = sweepAdminToken
	// The absorber is the first API-created user (instance flag + owner).
	e.instSess = e.login(t, "sweep.installer")

	// A NON-instance owner: created plain, promoted through the org-role
	// seam by the instance plane (every write audited — the ladder).
	e.ownerLogin = "orgs.surface.owner"
	uid := e.createUser(t, e.ownerLogin, false)
	if status, body := e.admin("PUT", "/api/v1/admin/users/"+uid+"/org-role",
		map[string]any{"role": "owner"}); status != http.StatusOK {
		t.Fatalf("promote owner: %d %v", status, body)
	}
	e.ownerSess = e.login(t, e.ownerLogin)

	// A plain member (default org role — the content plane).
	vlogin := "orgs.surface.viewer"
	_ = e.createUser(t, vlogin, false)
	e.viewerSess = e.login(t, vlogin)

	// The second org, direct-seeded (the cross-org no-leak probes) —
	// mirrors the tenancy battery's org B.
	e.secondOrgID = "org_00000000000000000000000009"
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("orgs surface seed: %v", err)
		}
	}
	must(`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'surface-b', 'Surface B', 0)`, e.secondOrgID)
	return e
}

// TestOrgsRootPlaneLifecycle pins the org CRUD wire shapes.
func TestOrgsRootPlaneLifecycle(t *testing.T) {
	t.Parallel()
	e := bootOrgSurfaceEnv(t)

	// CREATE: the naming laws.
	create := func(slug string) (int, map[string]any) {
		return e.admin("POST", "/api/v1/admin/orgs", map[string]any{"slug": slug, "name": "Org " + slug})
	}
	status, body := create("acme")
	if status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	data := body["data"].(map[string]any)
	orgID, _ := data["id"].(string)
	if !strings.HasPrefix(orgID, "org_") || orgID == model.DefaultOrgID {
		t.Fatalf("org id grammar: %q", orgID)
	}
	if data["slug"] != "acme" {
		t.Fatalf("slug: %v", data["slug"])
	}
	for slug, want := range map[string]int{
		"acme":                       http.StatusConflict, // taken (live)
		"default":                    http.StatusConflict, // taken (the boot org)
		"Acme":                       http.StatusBadRequest,
		"-acme":                      http.StatusBadRequest,
		"acme-":                      http.StatusBadRequest,
		"way-too-long-slug-for-orgs": http.StatusBadRequest,
		"api":                        http.StatusBadRequest, // reserved infra label
	} {
		if st, _ := create(slug); st != want {
			t.Errorf("create %q: got %d want %d", slug, st, want)
		}
	}

	// LIST: census counts (the absorber is default-org's active member).
	status, body = e.admin("GET", "/api/v1/admin/orgs", nil)
	if status != http.StatusOK {
		t.Fatalf("list: %d %v", status, body)
	}
	rows := body["data"].([]any)
	if len(rows) != 3 { // default + acme + the battery's seeded second org
		t.Fatalf("list rows: %d", len(rows))
	}
	byID := map[string]map[string]any{}
	for _, r := range rows {
		m := r.(map[string]any)
		byID[m["id"].(string)] = m
	}
	if byID[model.DefaultOrgID]["member_count"].(float64) < 1 {
		t.Fatalf("default org census: %v", byID[model.DefaultOrgID])
	}

	// RENAME: display name only — no host redirect.
	status, body = e.admin("PUT", "/api/v1/admin/orgs/"+orgID, map[string]any{"name": "Acme Incorporated"})
	if status != http.StatusOK || body["data"].(map[string]any)["name"] != "Acme Incorporated" {
		t.Fatalf("name rename: %d %v", status, body)
	}
	if n := countRows(t, e, `SELECT COUNT(*) FROM org_host_redirects`); n != 0 {
		t.Fatalf("name rename wrote a redirect: %d", n)
	}

	// RENAME: the slug — the HOST change; old slug redirects to the new.
	status, body = e.admin("PUT", "/api/v1/admin/orgs/"+orgID, map[string]any{"slug": "acme-inc"})
	if status != http.StatusOK || body["data"].(map[string]any)["slug"] != "acme-inc" {
		t.Fatalf("slug rename: %d %v", status, body)
	}
	if n := countRows(t, e, `SELECT COUNT(*) FROM org_host_redirects WHERE old_slug = 'acme' AND new_slug = 'acme-inc' AND org_id = '`+orgID+`'`); n != 1 {
		t.Fatalf("host redirect row: %d", n)
	}
	// renaming onto a LIVE slug refuses
	if st, _ := e.admin("PUT", "/api/v1/admin/orgs/"+orgID, map[string]any{"slug": "default"}); st != http.StatusConflict {
		t.Fatalf("rename onto live slug: %d", st)
	}

	// DELETE: the empty org goes; its redirect row dies with it.
	if st, _ := e.admin("DELETE", "/api/v1/admin/orgs/"+orgID, nil); st != http.StatusNoContent {
		t.Fatalf("delete empty org: %d", st)
	}
	if n := countRows(t, e, `SELECT COUNT(*) FROM org_host_redirects WHERE org_id = '`+orgID+`'`); n != 0 {
		t.Fatal("redirect row survived the org delete")
	}
	if st, _ := e.admin("GET", "/api/v1/admin/orgs/"+orgID, nil); st != http.StatusNotFound {
		t.Fatalf("deleted org read: %d", st)
	}
	// the non-empty refusal: the default org owns members + consumers
	if st, body := e.admin("DELETE", "/api/v1/admin/orgs/"+model.DefaultOrgID, nil); st != http.StatusConflict ||
		body["error"] != "org-not-empty" {
		t.Fatalf("non-empty delete: %d %v", st, body)
	}
	// unknown org: the honest 404
	if st, _ := e.admin("DELETE", "/api/v1/admin/orgs/org_0000000000000000000000dead", nil); st != http.StatusNotFound {
		t.Fatalf("ghost delete: %d", st)
	}
}

func countRows(t *testing.T, e *orgSurfaceEnv, q string) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(q)).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

// TestOrgsAdminSurfacePlanes pins the governance plane laws.
func TestOrgsAdminSurfacePlanes(t *testing.T) {
	t.Parallel()
	e := bootOrgSurfaceEnv(t)
	def := model.DefaultOrgID
	ghost := "org_0000000000000000000000ghost"

	// The org-bound OWNER reads their own org; a FOREIGN org is the
	// byte-identical 404 of a ghost (no existence oracle).
	st, body := e.call("GET", "/api/v1/admin/orgs/"+def, e.ownerSess, nil)
	if st != http.StatusOK || body["data"].(map[string]any)["slug"] != "default" {
		t.Fatalf("owner reads own org: %d %v", st, body)
	}
	fst, fbody := e.raw("GET", "/api/v1/admin/orgs/"+e.secondOrgID, e.ownerSess, "", nil)
	mst, mbody := e.raw("GET", "/api/v1/admin/orgs/"+ghost, e.ownerSess, "", nil)
	if fst != mst || fbody != mbody || fst != 404 {
		t.Fatalf("foreign vs ghost: (%d %s) vs (%d %s)", fst, fbody, mst, mbody)
	}

	// MEMBERS: the governance roster.
	st, body = e.call("GET", "/api/v1/admin/orgs/"+def+"/members", e.ownerSess, nil)
	if st != http.StatusOK {
		t.Fatalf("members: %d %v", st, body)
	}
	members := body["data"].([]any)
	if len(members) < 2 {
		t.Fatalf("members roster: %v", members)
	}
	foundOwner := false
	for _, m := range members {
		mm := m.(map[string]any)
		if mm["login"] == e.ownerLogin && mm["role"] == "owner" {
			foundOwner = true
		}
		if _, ok := mm["password_hash"]; ok {
			t.Fatal("password hash on the member shape")
		}
	}
	if !foundOwner {
		t.Fatalf("promoted owner missing from roster: %v", members)
	}
	// the foreign members probe is the ghost 404 (byte-identical)
	fst, fbody = e.raw("GET", "/api/v1/admin/orgs/"+e.secondOrgID+"/members", e.ownerSess, "", nil)
	mst, mbody = e.raw("GET", "/api/v1/admin/orgs/"+ghost+"/members", e.ownerSess, "", nil)
	if fst != mst || fbody != mbody || fst != 404 {
		t.Fatalf("foreign vs ghost members: (%d %s) vs (%d %s)", fst, fbody, mst, mbody)
	}

	// The CONTENT-plane member (no governance bundle) gets 403 — not 404:
	// the scope check runs before any org resolution names a resource.
	if st, _ := e.call("GET", "/api/v1/admin/orgs/"+def+"/members", e.viewerSess, nil); st != http.StatusForbidden {
		t.Fatalf("viewer members: %d", st)
	}

	// The ROOT plane is closed to org-bound principals: the owner's
	// content wildcard NEVER opens org CRUD (the star gate), and the
	// list needs orgs:read (governance never carried it).
	if st, _ := e.call("POST", "/api/v1/admin/orgs", e.ownerSess, map[string]any{"slug": "nope", "name": "Nope"}); st != http.StatusForbidden {
		t.Fatalf("owner creates org: %d", st)
	}
	if st, _ := e.call("GET", "/api/v1/admin/orgs", e.ownerSess, nil); st != http.StatusForbidden {
		t.Fatalf("owner lists orgs: %d", st)
	}
	// the instance session (owner + flag) reaches both
	if st, _ := e.call("GET", "/api/v1/admin/orgs", e.instSess, nil); st != http.StatusOK {
		t.Fatalf("instance lists orgs: %d", st)
	}
	if st, _ := e.call("GET", "/api/v1/admin/orgs/"+e.secondOrgID, e.instSess, nil); st != http.StatusOK {
		t.Fatalf("instance reads foreign org: %d", st)
	}
}

// TestOrgsSettingsSurface pins the org settings tier over the wire:
// typed validation, the secrets law (never rendered), and the tier's
// seat in the effective resolution.
func TestOrgsSettingsSurface(t *testing.T) {
	t.Parallel()
	e := bootOrgSurfaceEnv(t)
	def := model.DefaultOrgID

	// SET: ui.* (the effective tier's namespace) + the enumerated
	// per-org keys; a secret-class value rides the write-only lane.
	st, body := e.call("PUT", "/api/v1/admin/orgs/"+def+"/settings", e.ownerSess,
		map[string]any{"values": map[string]string{
			"ui.theme": "dark", "oidc.issuer": "https://sso.example.com",
			"oidc.client_secret": "super-secret-value", "smtp.port": "587",
		}})
	if st != http.StatusOK {
		t.Fatalf("settings set: %d %v", st, body)
	}
	raw, _ := json.Marshal(body)
	if strings.Contains(string(raw), "super-secret-value") {
		t.Fatalf("secret value rendered: %s", raw)
	}
	// the masked marker answers
	masked := false
	for _, entry := range body["data"].([]any) {
		if entry.(map[string]any)["key"] == "oidc.client_secret" {
			if !entry.(map[string]any)["secret"].(bool) || entry.(map[string]any)["value"] != "" {
				t.Fatalf("secret entry: %v", entry)
			}
			masked = true
		}
	}
	if !masked {
		t.Fatal("secret entry missing")
	}

	// GET: still masked; the plain keys round-trip.
	st, body = e.call("GET", "/api/v1/admin/orgs/"+def+"/settings", e.ownerSess, nil)
	if st != http.StatusOK {
		t.Fatalf("settings get: %d", st)
	}
	raw, _ = json.Marshal(body)
	if strings.Contains(string(raw), "super-secret-value") {
		t.Fatal("secret leaked on read")
	}
	if !strings.Contains(string(raw), `"ui.theme":"dark"`) && !strings.Contains(string(raw), `"key":"ui.theme"`) {
		t.Fatalf("ui.theme missing: %s", raw)
	}

	// typed validation over the wire
	st, _ = e.call("PUT", "/api/v1/admin/orgs/"+def+"/settings", e.ownerSess,
		map[string]any{"values": map[string]string{"smtp.port": "70000"}})
	if st != http.StatusBadRequest {
		t.Fatalf("bad port: %d", st)
	}

	// DELETE one key; double delete 404s.
	if st, _ := e.call("DELETE", "/api/v1/admin/orgs/"+def+"/settings/oidc.issuer", e.ownerSess, nil); st != http.StatusNoContent {
		t.Fatalf("settings delete: %d", st)
	}
	if st, _ := e.call("DELETE", "/api/v1/admin/orgs/"+def+"/settings/oidc.issuer", e.ownerSess, nil); st != http.StatusNotFound {
		t.Fatalf("double delete: %d", st)
	}

	// THE TIER IN THE RESOLUTION: ui.theme=dark answers with source
	// "org" for a project of THIS org; the user pref still wins
	// (explicit-beats-inherited, unchanged).
	if st, _ := e.admin("POST", "/api/v1/projects", map[string]any{"name": "org-tier-proj"}); st != http.StatusCreated {
		t.Fatalf("project create: %d", st)
	}
	read := func(token string) map[string]string {
		t.Helper()
		st, body := e.call("GET", "/api/v1/projects/org-tier-proj/settings/effective", token, nil)
		if st != http.StatusOK {
			t.Fatalf("effective: %d %v", st, body)
		}
		out := map[string]string{}
		for _, entry := range body["data"].([]any) {
			m := entry.(map[string]any)
			if m["key"] == "theme" {
				out["source"], _ = m["source"].(string)
				out["value"], _ = m["value"].(string)
			}
		}
		return out
	}
	if got := read(e.viewerSess); got["source"] != "org" || got["value"] != "dark" {
		t.Fatalf("org tier: %v", got)
	}
	// the viewer's own pref wins
	if st, _ := e.call("PUT", "/api/v1/me/prefs", e.viewerSess,
		map[string]any{"values": map[string]any{"theme": "light"}}); st != http.StatusOK {
		t.Fatalf("prefs set: %d", st)
	}
	if got := read(e.viewerSess); got["source"] != "user" || got["value"] != "light" {
		t.Fatalf("user wins: %v", got)
	}
}

// TestOrgsTokensSurface pins the per-org tokens lane: the list carries
// the org's PATs without secrets, the admin revoke works, and the
// revoked PAT stops authenticating.
func TestOrgsTokensSurface(t *testing.T) {
	t.Parallel()
	e := bootOrgSurfaceEnv(t)
	def := model.DefaultOrgID

	// the owner mints a PAT (the me plane)
	st, body := e.call("POST", "/api/v1/me/tokens", e.ownerSess,
		map[string]any{"name": "surface pat", "scopes": []string{"read:*"}})
	if st != http.StatusCreated {
		t.Fatalf("pat mint: %d %v", st, body)
	}
	patToken, _ := body["token"].(string)
	patID, _ := body["data"].(map[string]any)["id"].(string)

	// the governance list carries it — no token secret anywhere
	st, body = e.call("GET", "/api/v1/admin/orgs/"+def+"/tokens", e.ownerSess, nil)
	if st != http.StatusOK {
		t.Fatalf("tokens list: %d %v", st, body)
	}
	raw, _ := json.Marshal(body)
	if strings.Contains(string(raw), patToken) {
		t.Fatal("PAT secret rendered on the org surface")
	}
	if !strings.Contains(string(raw), patID) {
		t.Fatalf("PAT missing from the org list: %s", raw)
	}

	// the PAT authenticates (read lane)
	if st, _ := e.call("GET", "/api/v1/projects", patToken, nil); st != http.StatusOK {
		t.Fatalf("pat use: %d", st)
	}

	// the admin revokes it; use now 401s
	if st, _ := e.call("DELETE", "/api/v1/admin/orgs/"+def+"/tokens/"+patID, e.ownerSess, nil); st != http.StatusNoContent {
		t.Fatalf("pat revoke: %d", st)
	}
	if st, _ := e.call("GET", "/api/v1/projects", patToken, nil); st != http.StatusUnauthorized {
		t.Fatalf("revoked pat use: %d", st)
	}
	// a ghost revoke is the same 404 (no oracle)
	if st, _ := e.call("DELETE", "/api/v1/admin/orgs/"+def+"/tokens/key_ghost", e.ownerSess, nil); st != http.StatusNotFound {
		t.Fatalf("ghost revoke: %d", st)
	}
}

// TestOrgsSpaceSlugForwardingAPI pins the space slug laws through the
// API: create derives the slug, rename records history, a new claim
// prunes the alias (current-owner-wins).
func TestOrgsSpaceSlugForwardingAPI(t *testing.T) {
	t.Parallel()
	e := bootOrgSurfaceEnv(t)
	hist := func(slug string) int {
		return countRows(t, e, `SELECT COUNT(*) FROM slug_history WHERE kind = 'space' AND old_slug = '`+slug+`'`)
	}

	st, body := e.admin("POST", "/api/v1/admin/spaces", map[string]any{"name": "Payments"})
	if st != http.StatusCreated {
		t.Fatalf("space create: %d %v", st, body)
	}
	first, _ := body["data"].(map[string]any)["id"].(string)
	if body["data"].(map[string]any)["slug"] != "payments" {
		t.Fatalf("derived slug: %v", body["data"])
	}

	// rename: the freed slug lands in history
	st, body = e.admin("PUT", "/api/v1/admin/spaces/"+first, map[string]any{"name": "Billing"})
	if st != http.StatusOK || body["data"].(map[string]any)["slug"] != "billing" {
		t.Fatalf("space rename: %d %v", st, body)
	}
	if hist("payments") != 1 {
		t.Fatalf("history after rename: %d", hist("payments"))
	}

	// a NEW space claims the freed slug: the alias yields and prunes
	st, body = e.admin("POST", "/api/v1/admin/spaces", map[string]any{"name": "Payments"})
	if st != http.StatusCreated {
		t.Fatalf("reclaim: %d %v", st, body)
	}
	if hist("payments") != 0 {
		t.Fatalf("alias survived the claim: %d", hist("payments"))
	}

	// duplicate slugs refuse (the partial unique index law)
	if st, _ := e.admin("POST", "/api/v1/admin/spaces", map[string]any{"name": "payments"}); st != http.StatusConflict {
		t.Fatalf("duplicate slug: %d", st)
	}

	// delete: the entity's history dies with it
	st, _ = e.admin("PUT", "/api/v1/admin/spaces/"+first, map[string]any{"name": "Invoicing"})
	if st != http.StatusOK {
		t.Fatalf("second rename: %d", st)
	}
	if hist("billing") != 1 {
		t.Fatalf("history after second rename: %d", hist("billing"))
	}
	if st, _ := e.admin("DELETE", "/api/v1/admin/spaces/"+first, nil); st != http.StatusNoContent {
		t.Fatalf("space delete: %d", st)
	}
	if hist("invoicing") != 0 || hist("billing") != 0 {
		t.Fatalf("history survived the delete: invoicing=%d billing=%d", hist("invoicing"), hist("billing"))
	}
}

// TestOrgsSurfaceGroupsNeverURLNavigable pins the 3.3 law: groups are
// permission containers — they appear ONLY under the admin plane, never
// as a URL-facing resource anywhere in the mux.
func TestOrgsSurfaceGroupsNeverURLNavigable(t *testing.T) {
	t.Parallel()
	s := &Server{log: slog.Default(), mux: http.NewServeMux()}
	s.routes()
	for _, p := range muxPatterns(t, s.mux) {
		lower := strings.ToLower(p)
		if strings.Contains(lower, "/groups") && !strings.Contains(lower, "/api/v1/admin/") {
			t.Fatalf("group route outside the admin plane: %q", p)
		}
	}
	// and the store-level seam exists for the resolvers (compile pin)
	var _ = orgs.KindSpace
}

// TestOrgsStaleHostRedirectNeverForwardsToAnotherOrg pins the slice-3
// review MUST 1 over the wire: org1 renames rra→rrb→rrc; org2 then
// claims rrb. The stale host row for 'rra' must still name ORG1 and its
// CURRENT slug rrc — never org2's label.
func TestOrgsStaleHostRedirectNeverForwardsToAnotherOrg(t *testing.T) {
	t.Parallel()
	e := bootOrgSurfaceEnv(t)
	create := func(slug string) string {
		st, body := e.admin("POST", "/api/v1/admin/orgs", map[string]any{"slug": slug, "name": "Org " + slug})
		if st != http.StatusCreated {
			t.Fatalf("create %s: %d %v", slug, st, body)
		}
		id, _ := body["data"].(map[string]any)["id"].(string)
		return id
	}
	rename := func(id, slug string) {
		st, body := e.admin("PUT", "/api/v1/admin/orgs/"+id, map[string]any{"slug": slug})
		if st != http.StatusOK {
			t.Fatalf("rename %s: %d %v", slug, st, body)
		}
	}

	org1 := create("rra")
	rename(org1, "rrb")
	rename(org1, "rrc")
	org2 := create("rrb")
	if org1 == "" || org2 == "" || org1 == org2 {
		t.Fatalf("org ids: %q %q", org1, org2)
	}

	// The stale host resolves to org1's CURRENT slug — never org2's.
	if n := countRows(t, e, `SELECT COUNT(*) FROM org_host_redirects
		WHERE old_slug = 'rra' AND org_id = '`+org1+`' AND new_slug = 'rrc'`); n != 1 {
		t.Fatalf("stale host row (rra → org1/rrc): %d", n)
	}
	if n := countRows(t, e, `SELECT COUNT(*) FROM org_host_redirects
		WHERE old_slug = 'rra' AND (org_id <> '`+org1+`' OR new_slug = 'rrb')`); n != 0 {
		t.Fatalf("stale host rra forwards to another org or to org2's label: %d", n)
	}
	// org2 claiming rrb pruned the stale rrb alias (current-owner-wins):
	// the LIVE label rrb answers no redirect at all.
	if n := countRows(t, e, `SELECT COUNT(*) FROM org_host_redirects WHERE old_slug = 'rrb'`); n != 0 {
		t.Fatalf("claimed label rrb still redirects: %d", n)
	}
}

// TestOrgsDeleteLinkTemplatesOnlyOrg pins the slice-3 review MUST 2
// over the wire: an org owning ONLY a non-member, non-project
// org-stamped row (the reviewer's probe: link_templates) answers the
// honest 409 org-not-empty — never the raw FK-constraint 400.
func TestOrgsDeleteLinkTemplatesOnlyOrg(t *testing.T) {
	t.Parallel()
	e := bootOrgSurfaceEnv(t)
	st, body := e.admin("POST", "/api/v1/admin/orgs", map[string]any{"slug": "linky", "name": "Linky"})
	if st != http.StatusCreated {
		t.Fatalf("create: %d %v", st, body)
	}
	orgID, _ := body["data"].(map[string]any)["id"].(string)
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO link_templates (name, org_id, scope, url_template)
		 VALUES ('probe', ?, 'run', 'https://x.test/{run}')`), orgID); err != nil {
		t.Fatal(err)
	}
	st, body = e.admin("DELETE", "/api/v1/admin/orgs/"+orgID, nil)
	if st != http.StatusConflict || body["error"] != "org-not-empty" {
		t.Fatalf("link_templates-only delete: %d %v (want 409 org-not-empty, not the raw 400)", st, body)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`DELETE FROM link_templates WHERE name = 'probe' AND org_id = ?`), orgID); err != nil {
		t.Fatal(err)
	}
	if st, _ := e.admin("DELETE", "/api/v1/admin/orgs/"+orgID, nil); st != http.StatusNoContent {
		t.Fatalf("delete after cleanup: %d", st)
	}
}

// TestOrgsSettingsPutAtomic pins the slice-3 review MUST 3 over the
// wire: a two-key PUT whose SECOND key is invalid persists NOTHING —
// no settings row (not even the first key, possibly a SECRET) and NO
// org.settings.set audit row; a valid batch persists whole and audits
// exactly once.
func TestOrgsSettingsPutAtomic(t *testing.T) {
	t.Parallel()
	e := bootOrgSurfaceEnv(t)
	st, body := e.admin("POST", "/api/v1/admin/orgs", map[string]any{"slug": "atomic", "name": "Atomic"})
	if st != http.StatusCreated {
		t.Fatalf("create: %d %v", st, body)
	}
	orgID, _ := body["data"].(map[string]any)["id"].(string)
	rowsFor := func() int {
		return countRows(t, e, `SELECT COUNT(*) FROM org_settings WHERE org_id = '`+orgID+`'`)
	}
	auditsFor := func() int {
		return countRows(t, e, `SELECT COUNT(*) FROM audit_log
			WHERE action = 'org.settings.set' AND target = 'org-settings:`+orgID+`'`)
	}
	if rowsFor() != 0 || auditsFor() != 0 {
		t.Fatalf("dirty baseline: rows=%d audits=%d", rowsFor(), auditsFor())
	}

	// The reviewer's shape: a SECRET first key, an invalid second —
	// the response is 400 and NOTHING lands (rows, secret, audit).
	st, body = e.admin("PUT", "/api/v1/admin/orgs/"+orgID+"/settings",
		map[string]any{"values": map[string]string{"smtp.password": "hunter2", "smtp.port": "70000"}})
	if st != http.StatusBadRequest {
		t.Fatalf("invalid second key: %d %v", st, body)
	}
	if n := rowsFor(); n != 0 {
		t.Fatalf("refused batch persisted %d row(s) — partial write", n)
	}
	if n := countRows(t, e, `SELECT COUNT(*) FROM org_settings WHERE value = 'hunter2'`); n != 0 {
		t.Fatal("the secret from a refused batch landed in storage")
	}
	if n := auditsFor(); n != 0 {
		t.Fatalf("refused batch wrote %d audit row(s)", n)
	}

	// The ui.* vocabularies (minor d): junk refuses — same all-or-
	// nothing posture.
	if st, _ := e.admin("PUT", "/api/v1/admin/orgs/"+orgID+"/settings",
		map[string]any{"values": map[string]string{"ui.theme": "solarized"}}); st != http.StatusBadRequest {
		t.Fatalf("junk ui.theme: %d", st)
	}
	if n := rowsFor(); n != 0 {
		t.Fatalf("junk ui.theme persisted %d row(s)", n)
	}

	// A fully valid batch persists whole and audits exactly once.
	st, body = e.admin("PUT", "/api/v1/admin/orgs/"+orgID+"/settings",
		map[string]any{"values": map[string]string{"ui.theme": "dark", "smtp.port": "587"}})
	if st != http.StatusOK {
		t.Fatalf("valid batch: %d %v", st, body)
	}
	if n := rowsFor(); n != 2 {
		t.Fatalf("valid batch rows: %d (want 2)", n)
	}
	if n := auditsFor(); n != 1 {
		t.Fatalf("valid batch audits: %d (want exactly 1)", n)
	}
}

// TestOrgsSettingsGhostOrg404 pins the slice-3 review minor (a): the
// settings GET/PUT/DELETE handlers run the org existence check — an
// instance-scope probe of a GHOST org id gets the honest org-not-found
// 404, not a 200 list / 400 validation / 204 delete.
func TestOrgsSettingsGhostOrg404(t *testing.T) {
	t.Parallel()
	e := bootOrgSurfaceEnv(t)
	ghost := "org_0000000000000000000000ghost"
	if st, body := e.admin("GET", "/api/v1/admin/orgs/"+ghost+"/settings", nil); st != http.StatusNotFound || body["error"] != "org-not-found" {
		t.Fatalf("ghost settings get: %d %v", st, body)
	}
	if st, body := e.admin("PUT", "/api/v1/admin/orgs/"+ghost+"/settings",
		map[string]any{"values": map[string]string{"smtp.port": "587"}}); st != http.StatusNotFound || body["error"] != "org-not-found" {
		t.Fatalf("ghost settings put: %d %v", st, body)
	}
	if st, body := e.admin("DELETE", "/api/v1/admin/orgs/"+ghost+"/settings/smtp.port", nil); st != http.StatusNotFound || body["error"] != "org-not-found" {
		t.Fatalf("ghost settings delete: %d %v", st, body)
	}
	if n := countRows(t, e, `SELECT COUNT(*) FROM org_settings WHERE org_id = '`+ghost+`'`); n != 0 {
		t.Fatalf("ghost org persisted %d settings row(s)", n)
	}
}

// TestOrgsRootLanesOrgStampedKey (add-audit-fixes-3 finding 4, LOW):
// the ROOT plane's list/create honor the key's org stamp — an
// org-stamped orgs:read key lists ONLY its own org's metadata row
// (the owner ruling: listing stays metadata-only discoverable, bound
// to the stamp), an org-stamped orgs:write key never mints a NEW org
// off the instance plane, and the instance plane (operator token,
// instance_admin flag) keeps today's whole-instance behavior.
func TestOrgsRootLanesOrgStampedKey(t *testing.T) {
	t.Parallel()
	// LEAN BOOT (race-suite budget): the battery env creates 3 users +
	// 3 logins (six bcrypt ops); this test needs only the org plane, a
	// second org, ONE instance-admin session (the sweep absorber) and
	// the key store — bootSweepEnv + one login carries it at a third of
	// the cost.
	e := bootSweepEnv(t, func(cfg *config.Config) {})
	secondOrg := "org_00000000000000000000000033"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'root-b', 'Root B', 0)`), secondOrg); err != nil {
		t.Fatal(err)
	}
	instSess := e.login(t, "sweep.installer") // the absorber: instance_admin flag

	// The audit's principal: operator-minted keys STAMPED to the second
	// org with explicit orgs scopes (narrow scopes pass the star gate —
	// the delegation the finding rode).
	mint := func(name string, scopes []string) string {
		st, body := e.admin("POST", "/api/v1/admin/keys", map[string]any{
			"name": name, "scopes": scopes, "org": secondOrg})
		if st != http.StatusCreated {
			t.Fatalf("mint %s: %d %v", name, st, body)
		}
		tok, _ := body["token"].(string)
		if tok == "" {
			t.Fatalf("mint %s: no token: %v", name, body)
		}
		return tok
	}
	reader := mint("orgs-stamped-read", []string{"orgs:read"})
	writer := mint("orgs-stamped-write", []string{"orgs:write"})

	// LIST bound to the stamp: exactly the second org's metadata row —
	// never the instance-wide census (org ids, slugs, member counts).
	st, body := e.call("GET", "/api/v1/admin/orgs", reader, nil)
	if st != http.StatusOK {
		t.Fatalf("stamped list: %d %v", st, body)
	}
	rows, _ := body["data"].([]any)
	if len(rows) != 1 {
		t.Fatalf("stamped list rows = %d, want exactly the stamped org's row: %v", len(rows), body)
	}
	if row, _ := rows[0].(map[string]any); row["id"] != secondOrg {
		t.Fatalf("stamped list row = %v, want the second org only", rows[0])
	}

	// INSTANCE-PLANE CONTROLS: the operator token and the instance_admin
	// session still list every org (the ruling narrows only org-stamped
	// principals, never the instance plane).
	for name, tok := range map[string]string{"operator": sweepAdminToken, "instance-admin": instSess} {
		st, body := e.call("GET", "/api/v1/admin/orgs", tok, nil)
		if st != http.StatusOK {
			t.Fatalf("%s list: %d %v", name, st, body)
		}
		if rows, _ = body["data"].([]any); len(rows) < 2 {
			t.Fatalf("%s list rows = %d — the instance plane must keep every org (default + seeded second)", name, len(rows))
		}
	}

	// CREATE refused off the instance plane: the org-stamped writer gets
	// the pointed 403, and no org row lands.
	st, body = e.call("POST", "/api/v1/admin/orgs", writer, map[string]any{
		"slug": "stamped-no", "name": "Never Created"})
	if st != http.StatusForbidden || body["error"] != "org-create-instance-plane" {
		t.Fatalf("stamped create: %d %v, want the 403 org-create-instance-plane", st, body)
	}
	if n := countRows(t, &orgSurfaceEnv{sweepEnv: e}, `SELECT COUNT(*) FROM orgs WHERE slug = 'stamped-no'`); n != 0 {
		t.Fatalf("stamped create landed %d row(s)", n)
	}
	// The operator's create still works (the control the lifecycle test
	// pins; one green leg here proves the refusal was the stamp's, not a
	// broken plane).
	if st, _ := e.admin("POST", "/api/v1/admin/orgs", map[string]any{
		"slug": "root-lane-control", "name": "Control"}); st != http.StatusCreated {
		t.Fatalf("operator create after the refusal: %d", st)
	}
}
