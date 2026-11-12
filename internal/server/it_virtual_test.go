// Virtual-project integration tests (openspec add-virtual-projects
// slice 1): the admin CRUD + audit over the real wire, the read-only
// union over members with per-member standing-filter composition (the
// both-groups union inside one member), the honest-counts law, write
// and non-virtual-surface refusals (400 with pointed guidance), the
// no-leak 404 for zero-access principals, the projects-list entries and
// the SSE topic fan with the per-member frame gate.
package server_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ids"
)

// vtRun seeds one finished run + property + case + result into an
// explicit project (created_at makes list order deterministic).
func vtRun(t *testing.T, e *authEnv, project, id, platform string, created int64) string {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed run %s: %v", id, err)
		}
	}
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'passed', 1000, ?, 0, 1)`, id, project, "ref-"+id, created)
	if platform != "" {
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', ?, 'file')`, id, platform)
	}
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1000)`, "case-"+id, project, "sk-"+id, "fn-"+id, "n-"+id, id)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'passed', ?, ?, 1000)`, "res-"+id, id, project, "case-"+id, "n-"+id, "fn-"+id)
	return id
}

// vtList fetches the testruns list for a project id and returns the ids.
func vtList(t *testing.T, e *authEnv, token, project string) []string {
	t.Helper()
	status, _, body := e.call("GET", "/api/v1/projects/"+project+"/testruns?limit=50", token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list %s: %d %v", project, status, body)
	}
	var ids []string
	if rows, ok := body["data"].([]any); ok {
		for _, r := range rows {
			if m, ok := r.(map[string]any); ok {
				ids = append(ids, m["id"].(string))
			}
		}
	}
	return ids
}

func wantVtIDs(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("ids = %v, want %v", got, want)
	}
}

// vtCreate creates a virtual project as admin and returns its id.
func vtCreate(t *testing.T, e *authEnv, body string) string {
	t.Helper()
	status, _, parsed := e.admin("POST", "/api/v1/admin/virtual-projects", strings.NewReader(body))
	if status != http.StatusCreated {
		t.Fatalf("create virtual project = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	id, _ := data["id"].(string)
	if id == "" || !strings.HasPrefix(id, "pro_") {
		t.Fatalf("create response id (pro_ grammar, add-orgs-tenancy rule 6): %v", parsed)
	}
	return id
}

// vtEnv builds the virtual cast: alpha/beta/gamma projects with web+api
// runs, groups webteam/apiteam (bounded roles in alpha), and users with
// distinct member reach.
func vtEnv(t *testing.T) (e *authEnv, vp, vpWeb string, web, both, alphaOnly, gammaOnly string) {
	t.Helper()
	e = newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedProj(t, e.dbh, "beta")
	seedProj(t, e.dbh, "gamma")
	vtRun(t, e, "alpha", "av-web", "web", 1000)
	vtRun(t, e, "alpha", "av-api", "api", 2000)
	vtRun(t, e, "beta", "bv-web", "web", 3000)
	vtRun(t, e, "beta", "bv-api", "api", 4000)
	vtRun(t, e, "gamma", "gv-1", "web", 5000)

	gWeb := apiCreateGroup(t, e, "webteam")
	gApi := apiCreateGroup(t, e, "apiteam")
	apiSetRole(t, e, "/api/v1/admin/groups/"+gWeb+"/roles/alpha", "viewer", "label.platform == web")
	apiSetRole(t, e, "/api/v1/admin/groups/"+gApi+"/roles/alpha", "viewer", "label.platform == api")

	mk := func(login string, groups []string, directProject string) string {
		uid := apiCreateUser(t, e, login, "password-one", false)
		for _, g := range groups {
			if status, _, _ := e.call("POST", "/api/v1/admin/groups/"+g+"/members/"+uid, adminToken, nil, nil); status != http.StatusOK {
				t.Fatalf("membership %s: %d", login, status)
			}
		}
		if directProject != "" {
			apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/"+directProject, "viewer", "")
		}
		return loginAs(t, e, login, "password-one")
	}
	web = mk("dev.web", []string{gWeb}, "beta")
	both = mk("dev.both", []string{gWeb, gApi}, "beta")
	alphaOnly = mk("dev.alpha", []string{gWeb}, "")
	gammaOnly = mk("dev.gamma", nil, "gamma")

	vp = vtCreate(t, e, `{"name":"Combo","members":["alpha","beta"]}`)
	vpWeb = vtCreate(t, e, `{"name":"WebOnly","members":["alpha","beta"],"predicate":"label.platform==web"}`)
	return e, vp, vpWeb, web, both, alphaOnly, gammaOnly
}

// TestVirtualCRUDIT: admin CRUD + write-time validation + the admin
// plane's scope boundary (a session principal never reaches it).
func TestVirtualCRUDIT(t *testing.T) {
	t.Parallel()
	e, _, vpWeb, _, _, _, _ := vtEnv(t)

	// Read back.
	status, _, body := e.admin("GET", "/api/v1/admin/virtual-projects", nil)
	if status != http.StatusOK {
		t.Fatalf("list: %d", status)
	}
	if !strings.Contains(fmt.Sprint(body), "Combo") || !strings.Contains(fmt.Sprint(body), "WebOnly") {
		t.Fatalf("list content: %v", body)
	}
	status, _, body = e.admin("GET", "/api/v1/admin/virtual-projects/"+vpWeb, nil)
	if status != http.StatusOK || !strings.Contains(fmt.Sprint(body), "label.platform==web") {
		t.Fatalf("get: %d %v", status, body)
	}

	// Update: rename + drop a member.
	status, _, body = e.admin("PUT", "/api/v1/admin/virtual-projects/"+vpWeb,
		strings.NewReader(`{"name":"WebOnly2","members":["alpha"]}`))
	if status != http.StatusOK || !strings.Contains(fmt.Sprint(body), "WebOnly2") {
		t.Fatalf("update: %d %v", status, body)
	}

	// Validation: virtual-of-virtual, unknown member, bad predicate.
	if status, _, body = e.admin("POST", "/api/v1/admin/virtual-projects",
		strings.NewReader(`{"name":"Nested","members":["`+vpWeb+`"]}`)); status != http.StatusBadRequest ||
		!strings.Contains(fmt.Sprint(body), "virtual-of-virtual") {
		t.Fatalf("virtual-of-virtual: %d %v", status, body)
	}
	if status, _, _ = e.admin("POST", "/api/v1/admin/virtual-projects",
		strings.NewReader(`{"name":"Ghost","members":["nope"]}`)); status != http.StatusBadRequest {
		t.Fatalf("unknown member: %d", status)
	}
	if status, _, _ = e.admin("POST", "/api/v1/admin/virtual-projects",
		strings.NewReader(`{"name":"BadPred","members":["alpha"],"predicate":"label.platform=="}`)); status != http.StatusBadRequest {
		t.Fatalf("bad predicate: %d", status)
	}

	// A session principal never reaches the admin plane.
	status, _, _ = e.call("POST", "/api/v1/admin/virtual-projects",
		"dev.web-login", strings.NewReader(`{"name":"X","members":["alpha"]}`), nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("garbage token on admin plane: %d", status)
	}

	// Delete.
	status, _, _ = e.admin("DELETE", "/api/v1/admin/virtual-projects/"+vpWeb, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete: %d", status)
	}
	if status, _, _ = e.admin("GET", "/api/v1/admin/virtual-projects/"+vpWeb, nil); status != http.StatusNotFound {
		t.Fatalf("get after delete: %d", status)
	}
}

// TestVirtualUnionIT: the core law over HTTP — the union of what the
// viewer may see in each member, narrowed by the virtual predicate;
// rows render with their REAL project; totals are honest per viewer.
func TestVirtualUnionIT(t *testing.T) {
	t.Parallel()
	e, vp, vpWeb, web, both, alphaOnly, gammaOnly := vtEnv(t)

	// Admin (unrestricted): the full union, newest first, real project
	// on every row.
	status, _, body := e.admin("GET", "/api/v1/projects/"+vp+"/testruns?limit=50", nil)
	if status != http.StatusOK {
		t.Fatalf("admin list: %d %v", status, body)
	}
	rows, _ := body["data"].([]any)
	if len(rows) != 4 {
		t.Fatalf("admin union rows: %d %v", len(rows), body)
	}
	first, _ := rows[0].(map[string]any)
	if first["projectId"] != "beta" {
		t.Fatalf("row does not render its real project: %v", first)
	}
	page, _ := body["page"].(map[string]any)
	if page["total"].(float64) != 4 {
		t.Fatalf("admin honest total: %v", page)
	}

	// dev.web: bounded to web in alpha (group standing), unrestricted in
	// beta — exactly the union of what they may see in each member.
	wantVtIDs(t, vtList(t, e, web, vp), "bv-api", "bv-web", "av-web")

	// dev.both: BOTH groups' predicates OR inside alpha (web + api) plus
	// all of beta — the both-groups union through the virtual seam.
	wantVtIDs(t, vtList(t, e, both, vp), "bv-api", "bv-web", "av-api", "av-web")

	// dev.alpha: no beta access — beta contributes nothing.
	// add-rbac-model: dev.alpha is an org MEMBER — the viewer floor
	// reaches EVERY member project (beta's runs ride unfiltered; the
	// alpha-side standing boundaries still apply per member). The
	// pre-RBAC "beta contributes nothing" law was the assignment
	// restriction the org floor lifted.
	wantVtIDs(t, vtList(t, e, alphaOnly, vp), "bv-api", "bv-web", "av-web")

	// dev.gamma: also a member — the floor reaches every member too (the
	// zero-member 404 now only exists for principals OUTSIDE the org;
	// the tenancy battery pins that boundary).
	status, _, body = e.call("GET", "/api/v1/projects/"+vp+"/testruns", gammaOnly, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("member access through the org floor: %d %v", status, body)
	}

	// Virtual predicate narrows on top: web-only over the same reach.
	wantVtIDs(t, vtList(t, e, web, vpWeb), "bv-web", "av-web")
	wantVtIDs(t, vtList(t, e, both, vpWeb), "bv-web", "av-web")

	// The predicate narrows the DERIVED surfaces too — not just the run
	// list. Cases, properties and case history answer 200 with narrowed
	// rows: their WHERE hosts no testruns row of its own, so the
	// predicate rides inside the run-subqueries / rebinds onto the
	// properties CTE alias (the surfaces that once 500'd here).
	vtCases := func(project string) (string, float64) {
		t.Helper()
		cst, _, cb := e.call("GET", "/api/v1/projects/"+project+"/testcases?limit=50", web, nil, nil)
		if cst != http.StatusOK {
			t.Fatalf("cases %s: %d %v", project, cst, cb)
		}
		rows, _ := cb["data"].([]any)
		ids := []string{}
		for _, r := range rows {
			if m, ok := r.(map[string]any); ok {
				ids = append(ids, m["id"].(string))
			}
		}
		sort.Strings(ids)
		pg, _ := cb["page"].(map[string]any)
		return strings.Join(ids, ","), pg["total"].(float64)
	}
	// Bare vp: dev.web sees case-bv-api too (beta unbounded for them).
	if ids, total := vtCases(vp); ids != "case-av-web,case-bv-api,case-bv-web" || total != 3 {
		t.Fatalf("bare-vp cases: %s total=%v", ids, total)
	}
	// Predicated vp: only cases appearing in web runs — case-bv-api
	// drops even though dev.web is unbounded in beta (the narrowing is
	// the predicate's, not the boundary's).
	if ids, total := vtCases(vpWeb); ids != "case-av-web,case-bv-web" || total != 2 {
		t.Fatalf("predicated cases: %s total=%v", ids, total)
	}

	// /properties: one key over exactly the two web runs (av-api already
	// excluded by dev.web's alpha boundary; bv-api by the predicate).
	status, _, body = e.call("GET", "/api/v1/projects/"+vpWeb+"/properties", web, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("predicated properties: %d %v", status, body)
	}
	if props, _ := body["data"].([]any); len(props) != 1 {
		t.Fatalf("predicated properties rows: %v", body)
	} else {
		p := props[0].(map[string]any)
		if p["key"] != "label.platform" || p["testruns"].(float64) != 2 {
			t.Fatalf("predicated properties: %v", p)
		}
	}

	// /testcases/{id}/results: the predicated case history serves for a
	// case the predicate admits, and a case it hides through EVERY
	// member is the honest 404 (never a leaky empty 200).
	status, _, body = e.call("GET", "/api/v1/projects/"+vpWeb+"/testcases/case-bv-web/results", web, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("predicated case history: %d %v", status, body)
	}
	if pg, _ := body["page"].(map[string]any); pg["total"].(float64) != 1 {
		t.Fatalf("predicated case history rows: %v", body)
	}
	status, _, body = e.call("GET", "/api/v1/projects/"+vpWeb+"/testcases/case-bv-api/results", web, nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("case hidden by the predicate: %d %v", status, body)
	}

	// CSV export rides the same seam.
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/projects/"+vp+"/testruns?format=csv", nil)
	req.Header.Set("Authorization", "Bearer "+web)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("csv export: %d", resp.StatusCode)
	}
	buf := new(strings.Builder)
	if _, err := io.Copy(buf, resp.Body); err != nil {
		t.Fatal(err)
	}
	csvBody := buf.String()
	for _, want := range []string{"av-web", "bv-web", "bv-api"} {
		if !strings.Contains(csvBody, want) {
			t.Fatalf("csv missing %s", want)
		}
	}
	if strings.Contains(csvBody, "av-api") {
		t.Fatalf("csv leaked alpha's api run past the member boundary")
	}
}

// TestVirtualRefusalsIT: writes and real-project surfaces refuse 400
// with pointed guidance; the read set serves.
func TestVirtualRefusalsIT(t *testing.T) {
	t.Parallel()
	e, vp, vpWeb, web, _, _, _ := vtEnv(t)
	token := web
	refuses := func(method, path string, body string) {
		t.Helper()
		var rd io.Reader
		if body != "" {
			rd = strings.NewReader(body)
		}
		status, _, parsed := e.call(method, path, token, rd, nil)
		if status != http.StatusBadRequest {
			t.Fatalf("%s %s = %d, want 400: %v", method, path, status, parsed)
		}
		if !strings.Contains(fmt.Sprint(parsed), "virtual-project-readonly") {
			t.Fatalf("%s %s refusal shape: %v", method, path, parsed)
		}
	}
	p := "/api/v1/projects/" + vp
	refuses("POST", p+"/testruns", `{"externalRef":"x"}`) // CI create — results:write
	refuses("POST", p+"/testruns/av-web/uploads", `{}`)   // upload batch
	refuses("POST", p+"/testruns/av-web/results", `[]`)   // result write
	refuses("POST", p+"/testruns/av-web/finish", ``)      // finish
	refuses("GET", p+"/triage/queue", "")                 // real-project read surface
	refuses("GET", p+"/defects", "")                      // defects read
	// S0 defect views (add-defect-view-refactoring): every defect-plane
	// read is a real-project surface — the virtual refusal covers the
	// whole family, reads and writes alike.
	refuses("GET", p+"/defects/d1/occurrences", "")
	refuses("GET", p+"/defects/d1/timeline", "")
	refuses("GET", p+"/defects/d1/activity", "")
	refuses("GET", p+"/defects/d1/compare", "")
	refuses("GET", p+"/defects/timeline?ids=d1", "")
	refuses("PATCH", p+"/defects/d1", `{"title":"x"}`)
	refuses("POST", p+"/defects/d1/merge", `{"into":"d2"}`)
	refuses("GET", p+"/requirements", "")                                 // requirements read
	refuses("GET", p+"/filters", "")                                      // saved filters
	refuses("GET", p+"/settings", "")                                     // project settings
	refuses("GET", p+"/metrics", "")                                      // metrics (bypassed-honest)
	refuses("GET", p+"/snapshot", "")                                     // snapshots (bypassed-honest)
	refuses("PUT", p+"/report/settings", `{}`)                            // report settings write
	refuses("POST", p+"/dashboards", `{"name":"d"}`)                      // dashboard write
	refuses("PUT", p+"/settings/label-kinds/team", `{"status":"hidden"}`) // settings write

	// The read set serves through the seam — on the BARE vp AND the
	// PREDICATED vp alike: the predicate must compile into every
	// surface's WHERE (running this loop on the bare vp only once masked
	// three broken surfaces: cases list/count/CSV, case-history
	// existence, the properties per-key CTE). av-web is a web-platform
	// run, so the run-keyed paths exist under both scopes.
	for _, base := range []string{vp, vpWeb} {
		p := "/api/v1/projects/" + base
		for _, ok := range []string{
			"/testruns", "/testruns/av-web", "/testruns/av-web/results",
			"/testruns/av-web/results/tree?group_by=suite", "/testcases", "/testcases/case-av-web/results",
			"/properties", "/facets?facet=label.platform", "/results/group-by", "/dashboards",
		} {
			if status, _, parsed := e.call("GET", p+ok, token, nil, nil); status != http.StatusOK {
				t.Fatalf("read surface %s%s = %d: %v", base, ok, status, parsed)
			}
		}
	}
	// Dashboards list honestly empty on a virtual id.
	status, _, body := e.call("GET", p+"/dashboards", token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("dashboards list: %d %v", status, body)
	}
	if d, ok := body["data"].([]any); !ok || len(d) != 0 {
		t.Fatalf("dashboards not honestly empty: %v", body)
	}
}

// TestVirtualProjectsListIT: the projects list carries virtual entries
// with the EFFECTIVE member count, hidden members never leak.
func TestVirtualProjectsListIT(t *testing.T) {
	t.Parallel()
	e, vp, _, web, _, alphaOnly, gammaOnly := vtEnv(t)

	entry := func(token string) map[string]any {
		t.Helper()
		status, _, body := e.call("GET", "/api/v1/projects", token, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("projects list: %d", status)
		}
		rows, _ := body["data"].([]any)
		for _, r := range rows {
			if m, ok := r.(map[string]any); ok && m["id"] == vp {
				return m
			}
		}
		return nil
	}
	// Admin sees the full membership.
	adm := entry(adminToken)
	if adm == nil || adm["kind"] != "virtual" || adm["members"].(float64) != 2 {
		t.Fatalf("admin entry: %v", adm)
	}
	// dev.web reaches both members.
	if m := entry(web); m == nil || m["members"].(float64) != 2 {
		t.Fatalf("web entry: %v", m)
	}
	// add-rbac-model: dev.alpha and dev.gamma are org MEMBERS — the
	// viewer floor reaches every member project, so their EFFECTIVE
	// member count is the full 2 (the pre-RBAC narrowed counts were the
	// assignment restriction the floor lifted; cross-org members stay
	// refused by the org gate — the tenancy battery pins that boundary).
	if m := entry(alphaOnly); m == nil || m["members"].(float64) != 2 {
		t.Fatalf("alpha-only entry (org floor): %v", m)
	}
	if m := entry(gammaOnly); m == nil || m["members"].(float64) != 2 {
		t.Fatalf("gamma-only entry (org floor): %v", m)
	}
}

// TestVirtualSSEIT: project.<vp> fans over the effective member topics;
// the frame gate then applies each member's boundary per frame.
func TestVirtualSSEIT(t *testing.T) {
	t.Parallel()
	e, vp, _, web, _, _, _ := vtEnv(t)
	conn := openVisSSE(t, e, web, "project."+vp)
	defer conn.close()

	// Frames: alpha's web run (member, inside the boundary) arrives;
	// alpha's api run (outside dev.web's alpha boundary) never does;
	// gamma's run (not a member) never does.
	ctx := context.Background()
	seedFrame := func(run, project string) string {
		id := ids.New()
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
			`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
			 VALUES (?, 'testrun.finished', ?, ?, 'system', '{}', ?)`), id, project, run, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
		return id
	}
	seedFrame("av-api", "alpha")
	seedFrame("gv-1", "gamma")
	seedFrame("av-web", "alpha")

	conn.waitFor(t, 5*time.Second, func(line string) bool {
		return strings.Contains(line, "av-web")
	})
	time.Sleep(700 * time.Millisecond)
	for {
		select {
		case line := <-r_lines(conn):
			if strings.Contains(line, "av-api") || strings.Contains(line, "gv-1") {
				t.Fatalf("frame leaked through the virtual fan: %s", line)
			}
		default:
			return
		}
	}
}

// TestVirtualCoverageIT: the partial-visibility audit — effective
// member coverage per user and per group plus the inverted member gaps.
func TestVirtualCoverageIT(t *testing.T) {
	t.Parallel()
	e, vp, _, _, _, _, _ := vtEnv(t)
	status, _, body := e.admin("GET", "/api/v1/admin/virtual-projects/"+vp+"/visibility", nil)
	if status != http.StatusOK {
		t.Fatalf("coverage: %d %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	users, _ := data["users"].([]any)
	groups, _ := data["groups"].([]any)
	gaps, _ := data["memberGaps"].([]any)
	// add-rbac-model: 5 users (the four fixtures + env.installer, the
	// first-user-bootstrap absorber); every org MEMBER sees every member
	// project (the viewer floor) — the gap rows survive with EMPTY blind
	// lists (the inverted view went quiet, not away).
	if len(users) != 5 || len(groups) < 2 || len(gaps) != 2 {
		t.Fatalf("coverage shape: %d users, %d groups, %d gaps", len(users), len(groups), len(gaps))
	}
	byLogin := map[string]map[string]any{}
	for _, u := range users {
		m, _ := u.(map[string]any)
		byLogin[m["login"].(string)] = m
	}
	// dev.web reaches both members; dev.gamma sees nothing.
	if w := byLogin["dev.web"]; fmt.Sprint(w["sees"]) != "[alpha beta]" || w["missing"] != nil {
		t.Fatalf("dev.web coverage: %v", w)
	}
	if g := byLogin["dev.gamma"]; fmt.Sprint(g["sees"]) != "[alpha beta]" || g["missing"] != nil {
		t.Fatalf("dev.gamma coverage (org viewer floor): %v", g)
	}
	// The inverted view: the org viewer floor leaves NOBODY blind on
	// beta — the gap row survives with an empty blind list.
	blindBeta := ""
	for _, gp := range gaps {
		m, _ := gp.(map[string]any)
		if m["project"] == "beta" {
			blindBeta = fmt.Sprint(m["blindUsers"])
		}
	}
	if strings.Contains(blindBeta, "dev.alpha") || strings.Contains(blindBeta, "dev.gamma") {
		t.Fatalf("beta gap list still names blind members (the org floor sees them): %s", blindBeta)
	}
	// Group coverage: webteam holds a role in alpha only.
	for _, g := range groups {
		m, _ := g.(map[string]any)
		if m["name"] == "webteam" {
			if fmt.Sprint(m["sees"]) != "[alpha]" || fmt.Sprint(m["missing"]) != "[beta]" {
				t.Fatalf("webteam coverage: %v", m)
			}
		}
	}
}
