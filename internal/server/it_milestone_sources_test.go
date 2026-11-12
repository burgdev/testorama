// Milestone source rules + the S4c read endpoints (analytics §2/§4b, the
// repair lane's B2): the HTTP contract behind
// web/src/components/analytics/MilestoneSourcesCard.vue — the two-plane
// rule list (global base + project adds with hide state), the
// failure-reason census the Failures tab renders, and the single-project
// read. Scope legs pin the auth rows (viewer reads on the content plane,
// maintainer writes on the settings plane, admin config plane).
package server_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestMilestoneSourcesAPI(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	srcBody := func(name string) io.Reader {
		return jsonBody(t, map[string]any{
			"name": name, "propertyKey": "milestone",
			"keyPattern": `^(\d+\.\d+)`, "nameTemplate": "v{g1}",
		})
	}

	// --- global plane -------------------------------------------------------
	status, _, body := e.admin("POST", "/api/v1/config/milestone-sources", srcBody("release-prop"))
	if status != http.StatusCreated {
		t.Fatalf("create global source: %d %v", status, body)
	}
	g := body["data"].(map[string]any)
	if g["origin"] != "global" || g["enabled"] != true {
		t.Fatalf("global source shape: %v", g)
	}
	gid, _ := g["id"].(string)

	// duplicate name on the SAME plane refuses.
	if s, _, b := e.admin("POST", "/api/v1/config/milestone-sources", srcBody("release-prop")); s != http.StatusBadRequest {
		t.Fatalf("dup global name: %d %v (want 400 source-name-taken)", s, b)
	}

	// the global list answers the created row.
	s, _, lb := e.admin("GET", "/api/v1/config/milestone-sources", nil)
	if s != http.StatusOK {
		t.Fatalf("global list: %d %v", s, lb)
	}
	if rows, _ := lb["data"].([]any); len(rows) != 1 {
		t.Fatalf("global list rows = %v, want 1", lb["data"])
	}

	// --- project plane: inheritance + hide ----------------------------------
	s, _, pb := e.admin("GET", "/api/v1/projects/alpha/milestones/sources", nil)
	if s != http.StatusOK {
		t.Fatalf("project list: %d %v", s, pb)
	}
	prows, _ := pb["data"].([]any)
	if len(prows) != 1 {
		t.Fatalf("project list inherits globals: rows = %v", pb["data"])
	}
	p0 := prows[0].(map[string]any)
	if p0["id"] != gid || p0["origin"] != "global" {
		t.Fatalf("inherited row shape: %v", p0)
	}
	if h, _ := p0["hidden"].(bool); h {
		t.Fatalf("fresh global must not be hidden: %v", p0)
	}

	// a project PATCHes/deletes only its OWN adds — the global id refuses.
	if s, _, b := e.admin("PATCH", "/api/v1/projects/alpha/milestones/sources/"+gid,
		jsonBody(t, map[string]any{"enabled": false})); s != http.StatusBadRequest {
		t.Fatalf("project PATCH on global id: %d %v (want 400 source-not-project)", s, b)
	}
	if s, _, _ := e.admin("DELETE", "/api/v1/projects/alpha/milestones/sources/"+gid, nil); s != http.StatusBadRequest {
		t.Fatalf("project DELETE on global id: want 400")
	}

	// hide / unhide: the project plane's only power over the base list.
	if s, _, _ := e.admin("POST", "/api/v1/projects/alpha/milestones/sources/"+gid+"/hide", nil); s != http.StatusNoContent {
		t.Fatalf("hide global: %d", s)
	}
	_, _, pb = e.admin("GET", "/api/v1/projects/alpha/milestones/sources", nil)
	if h, _ := pb["data"].([]any)[0].(map[string]any)["hidden"].(bool); !h {
		t.Fatalf("hidden flag after hide: %v", pb["data"])
	}
	if s, _, _ := e.admin("POST", "/api/v1/projects/alpha/milestones/sources/"+gid+"/unhide", nil); s != http.StatusNoContent {
		t.Fatalf("unhide global: %d", s)
	}

	// --- project adds -------------------------------------------------------
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/milestones/sources", srcBody("env-prop"))
	if status != http.StatusCreated {
		t.Fatalf("create project source: %d %v", status, body)
	}
	pr := body["data"].(map[string]any)
	if pr["origin"] != "project" {
		t.Fatalf("project source origin: %v", pr)
	}
	pid, _ := pr["id"].(string)

	// hide applies only to GLOBAL ids.
	if s, _, _ := e.admin("POST", "/api/v1/projects/alpha/milestones/sources/"+pid+"/hide", nil); s != http.StatusBadRequest {
		t.Fatalf("hide on project id: want 400 source-not-global")
	}
	// the global PATCH refuses a project-plane id.
	if s, _, _ := e.admin("PATCH", "/api/v1/config/milestone-sources/"+pid,
		jsonBody(t, map[string]any{"enabled": false})); s != http.StatusBadRequest {
		t.Fatalf("global PATCH on project id: want 400 source-not-global")
	}

	// project list: own add + inherited global, globals first.
	_, _, pb = e.admin("GET", "/api/v1/projects/alpha/milestones/sources", nil)
	if rows, _ := pb["data"].([]any); len(rows) != 2 || rows[0].(map[string]any)["id"] != gid {
		t.Fatalf("effective walk order: %v", pb["data"])
	}

	// patch + delete the project add.
	if s, _, b := e.admin("PATCH", "/api/v1/projects/alpha/milestones/sources/"+pid,
		jsonBody(t, map[string]any{"enabled": false})); s != http.StatusOK || b["data"].(map[string]any)["enabled"] != false {
		t.Fatalf("patch project source: %d %v", s, b)
	}
	if s, _, _ := e.admin("DELETE", "/api/v1/projects/alpha/milestones/sources/"+pid, nil); s != http.StatusNoContent {
		t.Fatalf("delete project source")
	}

	// unknown project: the honest 404 (not an empty list).
	if s, _, _ := e.admin("GET", "/api/v1/projects/nope/milestones/sources", nil); s != http.StatusNotFound {
		t.Fatalf("unknown project sources: want 404")
	}

	// --- scope matrix legs --------------------------------------------------
	uid := apiCreateUser(t, e, "mstsrc.view", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	view := loginAs(t, e, "mstsrc.view", "password-one")
	if s, _, _ := e.call("GET", "/api/v1/projects/alpha/milestones/sources", view, nil, nil); s != http.StatusOK {
		t.Fatalf("viewer read sources: %d (want 200 — content plane)", s)
	}
	if s, _, b := e.call("POST", "/api/v1/projects/alpha/milestones/sources", view, srcBody("nope"), nil); s != http.StatusForbidden {
		t.Fatalf("viewer write sources: %d %v (want 403)", s, b)
	}
	// the global config plane: viewer 403, admin 200 (the rows above).
	if s, _, _ := e.call("GET", "/api/v1/config/milestone-sources", view, nil, nil); s != http.StatusForbidden {
		t.Fatalf("viewer global sources: %d (want 403 — config plane)", s)
	}

	// cleanup: delete the global source (hides cascade away).
	if s, _, _ := e.admin("DELETE", "/api/v1/config/milestone-sources/"+gid, nil); s != http.StatusNoContent {
		t.Fatalf("delete global source")
	}
}

// TestFailureGroupsAPI pins the §4b census contract: grouping by the
// frozen message_key, the representative line, project-wide since, the
// bounded drill-down set, the limit, and the hidden-run 404 law.
func TestFailureGroupsAPI(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	post := func(run, payload string) {
		t.Helper()
		if s, _, b := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/results",
			adminToken, strings.NewReader(payload), nil); s != http.StatusCreated && s != http.StatusOK {
			t.Fatalf("post result: %d %v (%s)", s, b, payload)
		}
	}
	finish := func(run string) {
		t.Helper()
		if s, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/finish", adminToken,
			strings.NewReader(`{"finish_reason":"explicit"}`), nil); s != http.StatusOK {
			t.Fatalf("finish %s: %d", run, s)
		}
	}

	run1 := mstRun(t, e, "alpha", "fg#1")
	post(run1, `{"name":"case one","status":"failed","statusDetails":{"message":"checkout timeout\nthe second line never shows"},"start":1,"stop":2}`)
	post(run1, `{"name":"case two","status":"failed","statusDetails":{"message":"checkout timeout"},"start":1,"stop":3}`)
	post(run1, `{"name":"case three","status":"broken","statusDetails":{"message":"boom: nil pointer"},"start":1,"stop":4}`)
	post(run1, `{"name":"case ok","status":"passed","start":1,"stop":5}`)
	finish(run1)

	s, _, body := e.call("GET", "/api/v1/projects/alpha/testruns/"+run1+"/failure-groups?limit=50", adminToken, nil, nil)
	if s != http.StatusOK {
		t.Fatalf("failure-groups: %d %v", s, body)
	}
	groups, _ := body["data"].([]any)
	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2 (failed pair + broken): %v", len(groups), body["data"])
	}
	top := groups[0].(map[string]any)
	if top["count"].(float64) != 2 || top["status"] != "failed" || top["message"] != "checkout timeout" {
		t.Fatalf("top group: %v", top)
	}
	if top["messageKey"] == "" {
		t.Fatalf("messageKey must be the frozen projection identity")
	}
	if ids, _ := top["resultIds"].([]any); len(ids) != 2 {
		t.Fatalf("resultIds = %v, want the 2-result drill-down set", top["resultIds"])
	}
	if top["since"].(float64) <= 0 || top["sinceRun"] != run1 {
		t.Fatalf("since/sinceRun = %v/%v, want the project-wide first occurrence in run1", top["since"], top["sinceRun"])
	}
	bot := groups[1].(map[string]any)
	if bot["count"].(float64) != 1 || bot["status"] != "broken" || bot["message"] != "boom: nil pointer" {
		t.Fatalf("bottom group: %v", bot)
	}

	// limit bounds the GROUP count.
	s, _, body = e.call("GET", "/api/v1/projects/alpha/testruns/"+run1+"/failure-groups?limit=1", adminToken, nil, nil)
	if s != http.StatusOK || len(body["data"].([]any)) != 1 {
		t.Fatalf("limit=1: %d %v", s, body["data"])
	}
	// bad limit: the honest 400.
	if s, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns/"+run1+"/failure-groups?limit=zero", adminToken, nil, nil); s != http.StatusBadRequest {
		t.Fatalf("bad limit: want 400")
	}

	// a second run with the same failure: THIS-run count resets, since
	// stays pinned to the project-wide first occurrence.
	run2 := mstRun(t, e, "alpha", "fg#2")
	post(run2, `{"name":"case one","status":"failed","statusDetails":{"message":"checkout timeout"},"start":1,"stop":2}`)
	finish(run2)
	s, _, body = e.call("GET", "/api/v1/projects/alpha/testruns/"+run2+"/failure-groups", adminToken, nil, nil)
	if s != http.StatusOK {
		t.Fatalf("run2 groups: %d", s)
	}
	g2 := body["data"].([]any)[0].(map[string]any)
	if g2["count"].(float64) != 1 {
		t.Fatalf("run2 count = %v, want 1 (this-run census)", g2["count"])
	}
	if g2["sinceRun"] != run1 {
		t.Fatalf("run2 sinceRun = %v, want run1 (project-wide first)", g2["sinceRun"])
	}

	// unknown run + wrong project: the honest 404.
	if s, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns/run_nope/failure-groups", adminToken, nil, nil); s != http.StatusNotFound {
		t.Fatalf("unknown run: want 404")
	}
	if s, _, _ := e.call("GET", "/api/v1/projects/other/testruns/"+run1+"/failure-groups", adminToken, nil, nil); s != http.StatusNotFound {
		t.Fatalf("wrong project: want 404")
	}

	// hidden run: the shared gate — 404 for the viewer, 200 with
	// ?show=hidden for the maintainer-side admin.
	if s, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run1+"/hide", adminToken, nil, nil); s != http.StatusOK {
		t.Fatalf("hide run1: %d", s)
	}
	uid := apiCreateUser(t, e, "fg.view", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	view := loginAs(t, e, "fg.view", "password-one")
	if s, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns/"+run1+"/failure-groups", view, nil, nil); s != http.StatusNotFound {
		t.Fatalf("hidden run groups (viewer): want 404")
	}
	if s, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns/"+run1+"/failure-groups?show=hidden", adminToken, nil, nil); s != http.StatusOK {
		t.Fatalf("hidden run groups (admin show=hidden): want 200")
	}
}

// TestProjectGetAPI pins the single-project read: listing shape, the
// honest 404s (unknown id, and the display-filter law for a
// project-scoped key outside its boundary).
func TestProjectGetAPI(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	s, _, body := e.call("GET", "/api/v1/projects/alpha", adminToken, nil, nil)
	if s != http.StatusOK {
		t.Fatalf("get project: %d %v", s, body)
	}
	d, _ := body["data"].(map[string]any)
	if d["id"] != "alpha" || d["name"] != "alpha" {
		t.Fatalf("project row: %v", d)
	}
	if s, _, _ := e.call("GET", "/api/v1/projects/nope", adminToken, nil, nil); s != http.StatusNotFound {
		t.Fatalf("unknown project: want 404")
	}

	// the content plane: a viewer reads it like the milestone family.
	uid := apiCreateUser(t, e, "pget.view", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	view := loginAs(t, e, "pget.view", "password-one")
	if s, _, _ := e.call("GET", "/api/v1/projects/alpha", view, nil, nil); s != http.StatusOK {
		t.Fatalf("viewer get project: %d (want 200 — content plane)", s)
	}
}

// --- S4c coverage-gap legs (add-test-strategy B2) ---------------------------

// TestMilestoneSourcesUpdateValidationHTTP pins the S4c write paths the
// CRUD happy-path sweep skipped: the global PATCH success leg (the
// config plane's ONLY successful mutation shape was never exercised —
// only its 400 refusals), the inheritance of the disabled flag into
// the project view, and the validation family over the wire (the
// unit layer covers normalizeMstSource; the battery pins the CODES a
// client sees).
func TestMilestoneSourcesUpdateValidationHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	src := func(name, pattern string) io.Reader {
		return jsonBody(t, map[string]any{
			"name": name, "propertyKey": "milestone",
			"keyPattern": pattern, "nameTemplate": "v{g1}",
		})
	}
	mk := func(name string) string {
		t.Helper()
		s, _, b := e.admin("POST", "/api/v1/config/milestone-sources", src(name, `^(\d+\.\d+)`))
		if s != http.StatusCreated {
			t.Fatalf("create %s: %d %v", name, s, b)
		}
		id, _ := b["data"].(map[string]any)["id"].(string)
		return id
	}
	a, bID := mk("upd-a"), mk("upd-b")

	// rename onto a taken plane name: 400 with the taken code (the
	// plane-scoped unique index, surfaced honestly).
	if s, _, body := e.admin("PATCH", "/api/v1/config/milestone-sources/"+bID,
		jsonBody(t, map[string]any{"name": "upd-a"})); s != http.StatusBadRequest || body["error"] != "source-name-taken" {
		t.Fatalf("rename collision: %d %v (want 400 source-name-taken)", s, body)
	}

	// the global PATCH success leg: disable, and the row answers it.
	ps, _, pbody := e.admin("PATCH", "/api/v1/config/milestone-sources/"+bID,
		jsonBody(t, map[string]any{"enabled": false}))
	if ps != http.StatusOK {
		t.Fatalf("global patch: %d %v", ps, pbody)
	}
	if d, _ := pbody["data"].(map[string]any); d["enabled"] != false {
		t.Fatalf("patched row: %v", d)
	}
	// the project plane INHERITS the disabled flag (the settings card's
	// toggle state rides the same row).
	s, _, pb := e.admin("GET", "/api/v1/projects/alpha/milestones/sources", nil)
	if s != http.StatusOK {
		t.Fatalf("project sources: %d", s)
	}
	for _, r := range pb["data"].([]any) {
		row := r.(map[string]any)
		if row["id"] == bID && row["enabled"] != false {
			t.Fatalf("project view must inherit enabled=false: %v", row)
		}
		if row["id"] == a && row["enabled"] != true {
			t.Fatalf("untouched source must stay enabled: %v", row)
		}
	}

	// validation family over the wire (the codes a client programs
	// against — normalizeMstSource's unit layer is not the contract).
	bad := []struct {
		name string
		body io.Reader
		code string
	}{
		{"empty name", jsonBody(t, map[string]any{"name": "  ", "propertyKey": "milestone"}), "bad-source-name"},
		{"bad regex", src("badre", `([unclosed`), "bad-milestone-source"},
		{"bad kind", jsonBody(t, map[string]any{"name": "badkind", "propertyKey": "milestone", "kind": "epic"}), "bad-milestone-source"},
		{"bad position", jsonBody(t, map[string]any{"name": "badpos", "propertyKey": "milestone", "position": -1}), "bad-source-position"},
		{"bad json", strings.NewReader("{"), "bad-json"},
	}
	for _, c := range bad {
		s, _, body := e.admin("POST", "/api/v1/config/milestone-sources", c.body)
		if s != http.StatusBadRequest || body["error"] != c.code {
			t.Errorf("%s: %d %v (want 400 %s)", c.name, s, body, c.code)
		}
	}
	// the same regex bar applies on PATCH (update validates the merged
	// rule, not just the delta).
	if s, _, body := e.admin("PATCH", "/api/v1/config/milestone-sources/"+a,
		jsonBody(t, map[string]any{"keyPattern": `([unclosed`})); s != http.StatusBadRequest || body["error"] != "bad-milestone-source" {
		t.Fatalf("patch bad regex: %d %v", s, body)
	}

	// unknown ids: the honest 404s on both mutations.
	if s, _, _ := e.admin("PATCH", "/api/v1/config/milestone-sources/mst_nope",
		jsonBody(t, map[string]any{"enabled": false})); s != http.StatusNotFound {
		t.Fatalf("patch unknown: want 404")
	}
	if s, _, _ := e.admin("DELETE", "/api/v1/config/milestone-sources/mst_nope", nil); s != http.StatusNotFound {
		t.Fatalf("delete unknown: want 404")
	}
	// unhide without a hide: the honest 404 (a distinct code — hiding
	// state, not the source row, is missing).
	if s, _, _ := e.admin("POST", "/api/v1/projects/alpha/milestones/sources/"+a+"/unhide", nil); s != http.StatusNotFound {
		t.Fatalf("unhide not-hidden: want 404")
	}
}

// TestMilestoneSourcesForeignPlaneHTTP pins the ownership backstops on
// the project plane (the foreign-id matrix law): a project-plane rule
// belonging to ANOTHER project answers the same 404 as an unknown id
// on PATCH/DELETE/hide — never a 400 that would reveal the foreign
// row, never a re-read into a 200. (The hide lane's ownership-first
// branch is explicit in the service; PATCH/DELETE get it from the
// scoped WHERE no-op — this is the wire proof both hold.)
func TestMilestoneSourcesForeignPlaneHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedProj(t, e.dbh, "beta")
	src := func(name string) io.Reader {
		return jsonBody(t, map[string]any{
			"name": name, "propertyKey": "milestone",
			"keyPattern": `^(\d+)`, "nameTemplate": "v{g1}",
		})
	}
	cs, _, cbody := e.admin("POST", "/api/v1/projects/beta/milestones/sources", src("beta-own"))
	if cs != http.StatusCreated {
		t.Fatalf("beta create: %d %v", cs, cbody)
	}
	foreign, _ := cbody["data"].(map[string]any)["id"].(string)

	patch := func(id string) (int, string) {
		s, _, body := e.call("PATCH", "/api/v1/projects/alpha/milestones/sources/"+id,
			adminToken, jsonBody(t, map[string]any{"enabled": false}), nil)
		return s, fmt.Sprint(body["error"])
	}
	del := func(id string) int {
		s, _, _ := e.call("DELETE", "/api/v1/projects/alpha/milestones/sources/"+id, adminToken, nil, nil)
		return s
	}
	hide := func(id string) int {
		s, _, _ := e.call("POST", "/api/v1/projects/alpha/milestones/sources/"+id+"/hide", adminToken, nil, nil)
		return s
	}

	// the foreign row: 404 on all three, byte-shape-identical to the
	// unknown id (modulo the id itself) — no existence oracle.
	fs, ferr := patch(foreign)
	if fs != http.StatusNotFound {
		t.Fatalf("foreign patch: %d %s (want 404)", fs, ferr)
	}
	if del(foreign) != http.StatusNotFound {
		t.Fatalf("foreign delete: want 404")
	}
	if hide(foreign) != http.StatusNotFound {
		t.Fatalf("foreign hide: want 404")
	}
	us, uerr := patch("mst_missing")
	if us != fs || ferr != uerr {
		t.Fatalf("foreign vs unknown refusal drift: (%d,%s) vs (%d,%s)", fs, ferr, us, uerr)
	}

	// the victim still owns its row: beta reads and patches it fine.
	if s, _, b := e.admin("GET", "/api/v1/projects/beta/milestones/sources", nil); s != http.StatusOK || len(b["data"].([]any)) != 1 {
		t.Fatalf("beta list after probes: %d %v", s, b)
	}
	if s, _, b := e.admin("PATCH", "/api/v1/projects/beta/milestones/sources/"+foreign,
		jsonBody(t, map[string]any{"enabled": false})); s != http.StatusOK || b["data"].(map[string]any)["enabled"] != false {
		t.Fatalf("beta patch own: %d %v", s, b)
	}
}

// TestFailureGroupsEmptyAndViewerHiddenLeg pins the two census legs the
// happy path skipped: the empty census (a run with nothing failed —
// the Failures tab's empty state) and the shared gate's
// ignored-never-an-error law (a viewer asking ?show=hidden gets the
// ordinary view: the hidden run stays the honest 404, never a 403 that
// would leak that the run exists and is hidden).
func TestFailureGroupsEmptyAndViewerHiddenLeg(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	run := mstRun(t, e, "alpha", "fg-empty#1")
	if s, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/finish", adminToken,
		strings.NewReader(`{"finish_reason":"explicit"}`), nil); s != http.StatusOK {
		t.Fatalf("finish: %d", s)
	}
	s, _, body := e.call("GET", "/api/v1/projects/alpha/testruns/"+run+"/failure-groups", adminToken, nil, nil)
	if s != http.StatusOK {
		t.Fatalf("empty census: %d %v", s, body)
	}
	if rows, ok := body["data"].([]any); !ok || len(rows) != 0 {
		t.Fatalf("empty census data = %v (want [] — the empty state is an array, not null)", body["data"])
	}

	// viewer + show=hidden: ignored, never an error — the run stays 404.
	if s2, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/hide", adminToken, nil, nil); s2 != http.StatusOK {
		t.Fatalf("hide: %d", s2)
	}
	uid := apiCreateUser(t, e, "fgempty.view", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	view := loginAs(t, e, "fgempty.view", "password-one")
	if s3, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns/"+run+"/failure-groups?show=hidden", view, nil, nil); s3 != http.StatusNotFound {
		t.Fatalf("viewer show=hidden: %d (want 404 — the param is ignored for viewers, never an error, never a leak)", s3)
	}
}
