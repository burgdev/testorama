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
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/testutil/wait"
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
	return vtEnvWith(t, nil)
}

// vtEnvWith is vtEnv with the caller's config opts (the SSE marker body
// states its poll cadence through it — fix-test-mechanics-batch-11,
// item 1); the standing helper delegates here, so its other callers
// change nothing.
func vtEnvWith(t *testing.T, opts func(*config.Config)) (e *authEnv, vp, vpWeb string, web, both, alphaOnly, gammaOnly string) {
	t.Helper()
	e = newAuthEnv(t, opts)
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

// ── the SSE marker body (fix-test-mechanics-batch-11, item 1) ──────────────
//
// Both SSE tests (and the pin that proves the construction) run ONE body,
// sseMarkerBody, over a cast. THE FACT the body awaits is the test's own
// LAST-seeded row — the marker — minted time-ordered after the forbidden
// rows by one sequencer, so its arrival on the wire proves they were
// already broadcast and judged by the gate (design §1.1); the 700 ms sleep
// and the post-marker drain the standing tests read behind are deleted,
// and every line the wait itself consumes is checked for a forbidden run.
// The standing shape — a shared 5 s wait budget, 25 polls of the cadence,
// unsaid — starved under the race detector's load (the recorded red: the
// bare frame timeout twice in 300 race iterations, at 5.78 s warm and
// 10.67 s cold).

// sseProductPoll is the cadence the two standing SSE tests judge at: the
// product's default (config.Defaults().SSEPollInterval), STATED by each
// test's env instead of inherited — the stream is judged at the cadence a
// deployment runs, and the wait's bound is derived from the same number.
// The package's 30 ms convention is refused for these two: the stall is
// load-induced in absolute time, and a shorter cadence with the same
// multiple would SHORTEN the absolute bound.
const sseProductPoll = 200 * time.Millisecond

// ssePollsBound is the standing tests' bound in polls of their cadence:
// a HUNDRED (20 s at the product's 200 ms). The standing budget — 25
// polls, unsaid — was exceeded once in 300 race iterations here and once
// on CI's 4-vCPU shard, while the marker lands inside one poll on a quiet
// box (21–104 ms warm and 250 ms cold on the virtual fan, 42–104 ms on
// the visibility boundary — the spec pass's fix-round record lines,
// 2026-12-20). A hundred polls is a hundredfold slowdown of one pipeline,
// beyond any load the readings show, and costs nothing on a green run:
// the helper returns the moment the fact lands and RECORDS the measured
// time against the bound — the record line is the evidence the next
// bound reads. THE STREAM'S OWN LIFE CAPS IT: openVisSSE gives its request
// a 10 s context, so a marker later than about 10 s after the connect can
// never arrive — the dump then reads `the stream is ended` (the reviewer's
// probe, 2026-12-20: green at an 8 s stall, red at 11 s; the second half
// of the bound is unreachable until the stream's life is the caller's).
const ssePollsBound = 100

// THE PIN's scale, declared the same way: its own cadence, its own
// stall, its own bound. The bound is the STALL's own scale — the marker
// lands at the stall plus one poll — so the helper's record line reads
// margin≈2.5x with its margin<10x marker on EVERY green run of the pin.
// That marker is EXPECTED here (the bound is not tight; it is the proof's
// size): the nightly's reader does not count the pin among the tight
// bounds. Measured on both casts (the spec pass's fix round, 3/3 each):
// the marker 786–790 ms after the seed over a 750 ms stall at 100 ms. THE
// MULTIPLE IS TWENTY POLLS (the code review's O1, 2026-12-20): the
// post-release pipeline — the next tick, the tail's query, the gate's
// reads, the write — read 29–56 ms over 100 runs and 146 ms under a
// neighbour's load (the marker at 896 ms of a 1 s bound, margin 1.1x: the
// pin is item 1's ORACLE and would red on CI's loaded shard with nothing
// wrong); 2 s leaves a loaded pipeline its room, green at the stall plus
// one poll on every run, and M1-a (five polls, 500 ms) red as before.
const (
	ssePinPoll       = 100 * time.Millisecond
	ssePinStall      = 750 * time.Millisecond // 7.5 polls of the pin's cadence: the marker's landing sits inside the 2 s bound with room for a loaded pipeline
	ssePinPollsBound = 20                     // 2 s
)

// sseSeedEventType is the outbox event every seeded row carries; the
// marker's DATA frame carries it as its type.
const sseSeedEventType = "testrun.finished"

// sseSeedRow is one outbox row the body seeds: its run and its project.
type sseSeedRow struct{ run, project string }

// sseCast is one SSE cast the marker body runs over: the env builder,
// given the cadence it states (c.SSEPollInterval), returning the env, the
// stream's token and its topics; the awaited marker run; the runs that
// must never reach the wire; and the seed rows in their order — the
// forbidden runs' rows FIRST, the marker's LAST.
type sseCast struct {
	name      string // the surface a leak is named through
	what      string // the marker fact, as the wait's clause names it
	env       func(t *testing.T, poll time.Duration) (e *authEnv, token, topics string)
	marker    string
	forbidden []string
	rows      []sseSeedRow
}

// sseMarkerBody is THE body both SSE tests run (the proposal's rulings 1
// and 4; design §1.1 and §1.4), in a fixed order: (i) the connect
// (openVisSSE — its gate's reads and the topic expansion need the pool),
// (ii) the read pool's every connection pinned, when the body is stalled
// — BEFORE the seed: every earlier query's snapshot then predates the
// seed and every later one queues behind the pins, so no tick can read
// the marker before the release, on any run; (iii) the seed — the rows
// minted by ONE ids.EventSequencer in the cast's order, the forbidden
// runs first, the marker LAST with the greatest id, the precondition
// asserting that order before anything is waited on; (iv) the stall,
// timed FROM THE SEED (the timer armed as the seed's last write
// returns); (v) the wait — the one helper, its bound derived from the
// poll by type (poll × polls), every consumed line judged as it is
// consumed.
//
// TWO FAULTS, never one: `frame leaked …` is the gate's verdict (the
// product's law); the helper's `wait: … not met within …` is the
// transport's liveness, and on the limit the predicate first dumps the
// transport's state (the outbox rows, the stream open or ended, the lines
// seen, the read pool) so the marker never written, a dead stream and a
// stalled pipeline read apart.
func sseMarkerBody(t *testing.T, cast sseCast, poll time.Duration, polls int, stall time.Duration) {
	t.Helper()
	e, token, topics := cast.env(t, poll)
	conn := openVisSSE(t, e, token, topics) // (i) the connect
	defer conn.close()

	// (ii) the pins, BEFORE the seed — outside the wait's clock.
	pinnedAfter := time.Duration(0)
	var release func()
	if stall > 0 {
		p0 := time.Now()
		release = pinReadPool(t, e)
		pinnedAfter = time.Since(p0)
	}

	// (iii) the seed: ONE sequencer, the cast's order.
	seq := ids.NewEventSequencer()
	seeded := make([]string, 0, len(cast.rows))
	for _, r := range cast.rows {
		id := seq.Next()
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
			`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
			 VALUES (?, ?, ?, ?, 'system', '{}', ?)`), id, sseSeedEventType, r.project, r.run, time.Now().UnixMilli()); err != nil {
			t.Fatalf("seed %s: %v", r.run, err)
		}
		seeded = append(seeded, id)
	}
	// The precondition: the MARKER's row — found by its run, never by its
	// position — sorts after every forbidden row; its arrival would prove
	// nothing about rows that follow it. Checked before the wait and
	// before the stall is armed: a reordered seed (or random ids) reds
	// HERE, naming the order, never a frame.
	markerID, forbiddenIDs := "", []string{}
	for i, r := range cast.rows {
		if r.run == cast.marker {
			markerID = seeded[i]
		} else {
			forbiddenIDs = append(forbiddenIDs, seeded[i])
		}
	}
	for _, f := range forbiddenIDs {
		if markerID <= f {
			t.Fatalf("precondition: the marker %s (%s) must sort after every forbidden row (%v)", cast.marker, markerID, forbiddenIDs)
		}
	}
	seededAt := time.Now() // the stall's clock: the seed's last write has returned

	// (iv) the stall, timed from the seed; the timer stopped and the
	// release idempotent; a cleanup releases on a red too, so the env's
	// Close never waits on a pin.
	var timer *time.Timer
	if stall > 0 {
		timer = time.AfterFunc(stall, release)
	}
	defer func() {
		if timer != nil {
			timer.Stop()
		}
		if release != nil {
			release()
		}
	}()

	// (v) the wait.
	isMarker := func(line string) bool {
		return strings.Contains(line, `"testrun":"`+cast.marker+`"`) && strings.Contains(line, sseSeedEventType)
	}
	forbiddenOn := func(line string) string {
		for _, f := range cast.forbidden {
			if strings.Contains(line, f) {
				return f
			}
		}
		return ""
	}
	limit := poll * time.Duration(polls)
	what := cast.what
	if stall > 0 {
		what += " under a stalled poll"
	}
	var seen []string
	leak, sawMarker := "", false
	wait.For(t, wait.Bound{What: what, Quiet: poll, Multiple: polls}, func() bool {
		for {
			select {
			case line := <-conn.lines:
				seen = append(seen, line)
				if f := forbiddenOn(line); f != "" {
					leak = f + " on the wire: " + line
					return true
				}
				if isMarker(line) {
					sawMarker = true
					return true
				}
			default:
				// The helper calls the predicate once more exactly on the
				// limit: the transport's state is dumped before its line.
				if time.Since(seededAt) >= limit {
					dumpSSETransport(t, e, conn, seen)
				}
				return false
			}
		}
	})
	delivered := time.Since(seededAt)
	if leak != "" {
		t.Fatalf("frame leaked through %s: %s", cast.name, leak)
	}
	if !sawMarker {
		t.Fatal("the wait returned without the marker")
	}
	if stall > 0 {
		t.Logf("%s: the marker %s delivered %v after the seed (the bound %v = quiet %v x %d); the pins landed %v before the seed; %d lines seen, none naming a forbidden run",
			cast.name, cast.marker, delivered.Round(time.Millisecond), limit, poll, polls, pinnedAfter.Round(time.Millisecond), len(seen))
		return
	}
	t.Logf("%s: the marker %s delivered %v after the seed (the bound %v = quiet %v x %d); %d lines seen, none naming a forbidden run",
		cast.name, cast.marker, delivered.Round(time.Millisecond), limit, poll, polls, len(seen))
}

// dumpSSETransport logs the transport's state on the wait's limit: the
// outbox rows by id and run, read on the WRITE pool (the pins never touch
// it: the marker's presence proves the test's own write landed), the
// stream open with its reader alive or ended, the lines seen since the
// connect, and the read pool's stats (the tail's query queued behind the
// pins reads as InUse at the pool's maximum with a WaitCount). Three
// signatures are told apart: the marker never written (absent from the
// rows), the stream dead (`ended`), the pipeline stalled (both well,
// nothing delivered).
func dumpSSETransport(t *testing.T, e *authEnv, conn *sseReader, seen []string) {
	t.Helper()
	rows, err := outboxRows(e)
	state := "open (reader alive)"
	select {
	case <-conn.closed:
		state = "ended"
	default:
	}
	stats := e.dbh.Read.Stats()
	t.Logf("the transport at the limit: the stream is %s; outbox=%v (err=%v); lines seen=%d %q; read pool InUse=%d WaitCount=%d MaxOpen=%d",
		state, rows, err, len(seen), seen, stats.InUse, stats.WaitCount, stats.MaxOpenConnections)
}

// outboxRows reads the outbox's ids and runs in id order, on the write pool.
func outboxRows(e *authEnv) ([]string, error) {
	rs, err := e.dbh.Write.QueryContext(context.Background(), e.dbh.Rebind(
		`SELECT id || ':' || testrun_id FROM event_outbox ORDER BY id`))
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var rows []string
	for rs.Next() {
		var s string
		if err := rs.Scan(&s); err != nil {
			return nil, err
		}
		rows = append(rows, s)
	}
	return rows, rs.Err()
}

// pinReadPool pins every connection the read pool allows —
// Stats().MaxOpenConnections, read at run time, never a typed 8 — with
// one goroutine per pin, so every pin is QUEUED before any later reader
// can take a connection the server's in-flight reads return (database/sql
// serves its waiters before the free list). The pins land once those
// reads return: measured 199–224 ms under -race (the spec pass's fix
// round, both casts). The returned func releases them, idempotently, and
// a cleanup does too: on a red the pins still queued return with their
// context instead of landing late.
func pinReadPool(t *testing.T, e *authEnv) (release func()) {
	t.Helper()
	n := e.dbh.Read.Stats().MaxOpenConnections
	ctx, cancel := context.WithCancel(context.Background())
	conns := make(chan *sql.Conn, n)
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := e.dbh.Read.Conn(ctx)
			if err != nil {
				errs <- err
				return
			}
			conns <- c
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	var once sync.Once
	release = func() {
		once.Do(func() {
			cancel()
			<-done // bounded: every pin goroutine has landed or returns with its context
			for {
				select {
				case c := <-conns:
					_ = c.Close()
				default:
					return
				}
			}
		})
	}
	t.Cleanup(release)
	// A bounded wait on the FACT (every pin held), through the one helper.
	// quiet box: 292–393 ms under -race with the three SSE tests in
	// parallel (this lane's record, 2026-12-20: 10-item1-cure-x3.log,
	// 15-item1-cure-final-x3.log); 199–224 ms alone (the spec pass's fix
	// round). The connect's own in-flight reads return first.
	wait.For(t, wait.Bound{What: "the read pool's every connection is pinned", Quiet: 400 * time.Millisecond, Multiple: 15}, func() bool {
		return len(conns) == n || len(errs) > 0
	})
	select {
	case err := <-errs:
		t.Fatalf("pin a read connection: %v", err)
	default:
	}
	return release
}

// sseVirtualCast is the virtual fan's cast of the SSE marker body:
// dev.web's stream on project.<vp> (expanded to alpha/beta at
// subscribe), alpha's api run and gamma's run seeded first as the
// forbidden rows, alpha's web run LAST as the awaited marker. The
// cadence is the caller's, stated by the env through vtEnvWith.
var sseVirtualCast = sseCast{
	name: "the virtual fan",
	what: "the marker frame av-web reaches project.<vp> on the virtual fan",
	env: func(t *testing.T, poll time.Duration) (*authEnv, string, string) {
		e, vp, _, web, _, _, _ := vtEnvWith(t, func(c *config.Config) { c.SSEPollInterval = poll })
		return e, web, "project." + vp
	},
	marker:    "av-web",
	forbidden: []string{"av-api", "gv-1"},
	rows: []sseSeedRow{
		{run: "av-api", project: "alpha"}, // member run, outside dev.web's alpha boundary: the gate denies it
		{run: "gv-1", project: "gamma"},   // not a member: no expanded topic matches, never enqueued
		{run: "av-web", project: "alpha"}, // member, inside the boundary: THE MARKER, last
	},
}

// TestVirtualSSEIT: project.<vp> fans over the effective member topics;
// the frame gate then applies each member's boundary per frame — alpha's
// web run (a member, inside dev.web's boundary) reaches the wire, alpha's
// api run (outside the boundary) never does, gamma's run (not a member)
// never does. The awaited frame is the LAST-seeded row (the marker), so
// its arrival is the fact that the forbidden rows were already broadcast
// and judged (fix-test-mechanics-batch-11, item 1: no sleep, no drain,
// every consumed line judged).
func TestVirtualSSEIT(t *testing.T) {
	t.Parallel()
	sseMarkerBody(t, sseVirtualCast, sseProductPoll, ssePollsBound, 0)
}

// TestVirtualSSEITUnderStalledPoll is THE PIN over the one body, on the
// virtual cast (the richer path — the topic expansion AND the per-frame
// gate — proves the construction once for both tests; a second standing
// pin over the visibility cast would double the pin's ≈1.3 s on every CI
// run for the same law): the read pool's every connection is pinned
// AFTER the connect and BEFORE the seed, the stall is timed from the
// seed, and the marker is delivered at the stall plus one poll inside the
// declared bound — green — while the bound shortened below the stall reds
// on every run (the mutant M1-a: `not met within the 500ms bound`, the
// dump before it naming the tail's query queued behind the pins). The
// standing tests' own 20 s bound is not stalled in the tree (a 19.5 s
// hold per CI run would cost the heavy package that time for a fact the
// pin proves at its own scale: the same helper, the same body, the same
// law). The record line's margin<10x marker is EXPECTED here (≈2.5x: the
// bound is the stall's own scale).
func TestVirtualSSEITUnderStalledPoll(t *testing.T) {
	t.Parallel()
	sseMarkerBody(t, sseVirtualCast, ssePinPoll, ssePinPollsBound, ssePinStall)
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
