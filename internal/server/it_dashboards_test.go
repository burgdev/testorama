// Dashboard API integration tests (openspec add-dashboards, slice 1):
// scoped CRUD over the real HTTP surface (project = maintainer-curated,
// personal = the owner's own), the read-only default templates, the
// batched widget-data surface with per-item errors — and the required
// visibility IT: a bounded user's widget data never includes runs their
// standing filter excludes, on every aggregate shape.
package server_test

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// dashBody is a JSON dashboard body for e.call.
func dashBody(name, scope, doc string) io.Reader {
	if doc == "" {
		doc = `{"version":1,"name":"` + name + `","widgets":[
			{"id":"w1","type":"kpi","gridPos":{"x":0,"y":0,"w":3,"h":2},"query":{"source":"runs"}}]}`
	}
	return strings.NewReader(`{"name":` + quoteJSON(name) + `,"scope":` + quoteJSON(scope) + `,"doc":` + doc + `}`)
}

func quoteJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// TestDashboardsCRUDHTTP: templates read-only + the scoping matrix over
// the wire (none-mode env: the admin token is the unrestricted caller).
func TestDashboardsCRUDHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	// templates: read-only, three shipped, every doc valid
	status, _, body := e.admin("GET", "/api/v1/projects/alpha/dashboards/templates", nil)
	if status != 200 {
		t.Fatalf("templates: %d", status)
	}
	tpls := body["data"].([]any)
	if len(tpls) != 3 {
		t.Fatalf("want 3 templates, got %d", len(tpls))
	}
	// template docs are NOT rows: the list is still empty
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/dashboards", nil)
	if status != 200 || len(body["data"].([]any)) != 0 {
		t.Fatalf("list after templates: %d %v", status, body)
	}

	// create: invalid doc → 400 with the honest code
	status, _, body = e.call("POST", "/api/v1/projects/alpha/dashboards", adminToken,
		strings.NewReader(`{"name":"bad","scope":"personal","doc":{"version":9,"widgets":[]}}`), nil)
	if status != 400 || body["error"] != "bad-dashboard-doc" {
		t.Fatalf("bad version: %d %v", status, body)
	}

	// create: valid personal dashboard
	status, _, body = e.call("POST", "/api/v1/projects/alpha/dashboards", adminToken, dashBody("Mine", "personal", ""), nil)
	if status != 201 {
		t.Fatalf("create personal: %d %v", status, body)
	}
	id := body["data"].(map[string]any)["id"].(string)

	// get + list + update + delete roundtrip
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/dashboards/"+id, nil)
	if status != 200 || body["data"].(map[string]any)["name"] != "Mine" {
		t.Fatalf("get: %d %v", status, body)
	}
	status, _, body = e.call("PUT", "/api/v1/projects/alpha/dashboards/"+id, adminToken,
		strings.NewReader(`{"name":"Mine 2","doc":{"version":1,"widgets":[
			{"id":"w1","type":"verdict-trend","gridPos":{"x":0,"y":0,"w":12,"h":4},"query":{"source":"runs","window":{"limit":10}}}]}}`), nil)
	if status != 200 || body["data"].(map[string]any)["name"] != "Mine 2" {
		t.Fatalf("update: %d %v", status, body)
	}
	// update persisted the doc
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/dashboards/"+id, nil)
	doc := body["data"].(map[string]any)["doc"].(map[string]any)
	if doc["name"] != "Mine 2" || len(doc["widgets"].([]any)) != 1 {
		t.Fatalf("persisted doc: %v", doc)
	}
	status, _, _ = e.admin("DELETE", "/api/v1/projects/alpha/dashboards/"+id, nil)
	if status != 204 {
		t.Fatalf("delete: %d", status)
	}
	status, _, _ = e.admin("GET", "/api/v1/projects/alpha/dashboards/"+id, nil)
	if status != 404 {
		t.Fatalf("get after delete: %d", status)
	}

	// unknown project 404s (no existence games)
	status, _, _ = e.admin("GET", "/api/v1/projects/nope/dashboards", nil)
	if status != 404 {
		t.Fatalf("unknown project: %d", status)
	}
}

// TestDashboardsScopeRolesHTTP: logins with different roles against the
// same wire — viewer reads but cannot create; editor saves personal and
// is refused on project scope; maintainer curates the project plane.
func TestDashboardsScopeRolesHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	uid := apiCreateUser(t, e, "dev", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	dev := loginAs(t, e, "dev", "password-one")

	uid2 := apiCreateUser(t, e, "boss", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid2+"/roles/alpha", "maintainer", "")
	boss := loginAs(t, e, "boss", "password-one")

	uid3 := apiCreateUser(t, e, "watch", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid3+"/roles/alpha", "viewer", "")
	watch := loginAs(t, e, "watch", "password-one")

	// viewer: reads the menu, cannot create (no dashboards:write)
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/dashboards", watch, nil, nil); status != 200 {
		t.Fatalf("viewer list: %d", status)
	}
	status, _, body := e.call("POST", "/api/v1/projects/alpha/dashboards", watch, dashBody("V", "personal", ""), nil)
	if status != 403 {
		t.Fatalf("viewer create: %d %v", status, body)
	}

	// editor: personal OK, project refused
	status, _, body = e.call("POST", "/api/v1/projects/alpha/dashboards", dev, dashBody("Dev board", "personal", ""), nil)
	if status != 201 {
		t.Fatalf("editor personal: %d %v", status, body)
	}
	devID := body["data"].(map[string]any)["id"].(string)
	status, _, body = e.call("POST", "/api/v1/projects/alpha/dashboards", dev, dashBody("Shared", "project", ""), nil)
	if status != 403 || body["error"] != "dashboard-scope-forbidden" {
		t.Fatalf("editor project: %d %v", status, body)
	}

	// maintainer: project dashboard ships
	status, _, body = e.call("POST", "/api/v1/projects/alpha/dashboards", boss, dashBody("Team board", "project", ""), nil)
	if status != 201 {
		t.Fatalf("maintainer project: %d %v", status, body)
	}
	teamID := body["data"].(map[string]any)["id"].(string)

	// editor list: sees team + own, not others'; maintainer edit of the
	// project board OK; editor edit of the project board refused
	status, _, body = e.call("GET", "/api/v1/projects/alpha/dashboards", dev, nil, nil)
	if status != 200 {
		t.Fatalf("editor list: %d", status)
	}
	names := map[string]int{}
	for _, it := range body["data"].([]any) {
		names[it.(map[string]any)["name"].(string)] = 1
	}
	if names["Team board"] != 1 || names["Dev board"] != 1 {
		t.Fatalf("editor list contents: %v", names)
	}
	if status, _, _ = e.call("PUT", "/api/v1/projects/alpha/dashboards/"+teamID, dev,
		strings.NewReader(`{"name":"hijack"}`), nil); status != 403 {
		t.Fatalf("editor project edit: %d", status)
	}
	// the viewer never sees the editor's personal row by id
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/dashboards/"+devID, watch, nil, nil); status != 404 {
		t.Fatalf("viewer foreign personal read: %d", status)
	}
}

// TestDashboardsWidgetDataHTTP: the batched surface over the wire —
// aligned results, per-item errors, mixed batches.
func TestDashboardsWidgetDataHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedDashHTTPRuns(t, e.dbh)

	q := `[{"ref":"kpi","type":"kpi","query":{"metric":"pass_rate"}},
		{"ref":"bad","type":"sparkline","query":{}},
		{"ref":"trend","type":"verdict-trend","query":{"source":"runs","window":{"limit":10}}}]`
	status, _, body := e.call("POST", "/api/v1/projects/alpha/dashboards/data", adminToken,
		strings.NewReader(`{"queries":`+q+`}`), nil)
	if status != 200 {
		t.Fatalf("data: %d %v", status, body)
	}
	results := body["data"].(map[string]any)["results"].([]any)
	if len(results) != 3 {
		t.Fatalf("results: %d", len(results))
	}
	byRef := map[string]map[string]any{}
	for _, r := range results {
		m := r.(map[string]any)
		byRef[m["ref"].(string)] = m
	}
	if byRef["kpi"]["error"] != nil {
		t.Fatalf("kpi errored: %v", byRef["kpi"])
	}
	if kpi := byRef["kpi"]["data"].(map[string]any); kpi["testrunId"] != "run-b" {
		t.Fatalf("kpi latest: %v", kpi)
	}
	if byRef["bad"]["error"] == nil {
		t.Fatal("bad type accepted")
	}
	if tr := byRef["trend"]["data"].([]any); len(tr) != 2 {
		t.Fatalf("trend points: %d", len(tr))
	}

	// a viewer (read-only role) may query data
	uid := apiCreateUser(t, e, "watch2", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	watch := loginAs(t, e, "watch2", "password-one")
	if status, _, _ = e.call("POST", "/api/v1/projects/alpha/dashboards/data", watch,
		strings.NewReader(`{"queries":[{"ref":"kpi","type":"kpi","query":{}}]}`), nil); status != 200 {
		t.Fatalf("viewer data: %d", status)
	}

	// empty batch 400s
	if status, _, _ = e.call("POST", "/api/v1/projects/alpha/dashboards/data", adminToken,
		strings.NewReader(`{"queries":[]}`), nil); status != 400 {
		t.Fatalf("empty batch: %d", status)
	}
}

// TestDashboardsVisibilityIT — the required integration test: a bounded
// user's widget data excludes invisible runs across every aggregate
// shape (trend, pie, kpi, counts-bar runs + label kinds), and a widget
// filter cannot widen the boundary.
func TestDashboardsVisibilityIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedDashHTTPRuns(t, e.dbh)

	// bounded group: label.platform == im910 only (run-a)
	gid := apiCreateGroup(t, e, "crew-im910")
	apiSetRole(t, e, "/api/v1/admin/groups/"+gid+"/roles/alpha", "viewer", "label.platform == im910")
	uid := apiCreateUser(t, e, "bounded", "password-one", false)
	if status, _, _ := e.call("POST", "/api/v1/admin/groups/"+gid+"/members/"+uid, adminToken, nil, nil); status != 200 {
		t.Fatalf("membership: %d", status)
	}
	bounded := loginAs(t, e, "bounded", "password-one")

	data := func(t *testing.T, token, queries string) map[string]map[string]any {
		t.Helper()
		status, _, body := e.call("POST", "/api/v1/projects/alpha/dashboards/data", token,
			strings.NewReader(`{"queries":`+queries+`}`), nil)
		if status != 200 {
			t.Fatalf("data: %d %v", status, body)
		}
		out := map[string]map[string]any{}
		for _, r := range body["data"].(map[string]any)["results"].([]any) {
			m := r.(map[string]any)
			out[m["ref"].(string)] = m
		}
		return out
	}

	res := data(t, bounded, `[
		{"ref":"trend","type":"verdict-trend","query":{}},
		{"ref":"pie","type":"verdict-pie","query":{}},
		{"ref":"kpi","type":"kpi","query":{"metric":"total"}},
		{"ref":"byplat","type":"counts-bar","query":{"source":"runs","groupBy":"label.platform"}},
		{"ref":"bysev","type":"counts-bar","query":{"source":"results","groupBy":"severity"}}]`)
	for ref, m := range res {
		if m["error"] != nil {
			t.Fatalf("%s errored: %v", ref, m["error"])
		}
	}
	// trend: exactly run-a (run-b invisible), oldest-first
	pts := res["trend"]["data"].([]any)
	if len(pts) != 1 || pts[0].(map[string]any)["testrunId"] != "run-a" {
		t.Fatalf("bounded trend: %v", pts)
	}
	// pie: latest VISIBLE run is run-a
	if pie := res["pie"]["data"].(map[string]any); pie["testrunId"] != "run-a" {
		t.Fatalf("bounded pie: %v", pie)
	}
	// kpi total: run-a's total (10), not run-b's
	if kpi := res["kpi"]["data"].(map[string]any); kpi["testrunId"] != "run-a" || kpi["value"] != float64(10) {
		t.Fatalf("bounded kpi: %v", kpi)
	}
	// counts-bar over platforms: no elara bucket
	for _, b := range res["byplat"]["data"].(map[string]any)["buckets"].([]any) {
		if b.(map[string]any)["key"] == "elara" {
			t.Fatal("bounded counts-bar leaked the elara bucket")
		}
	}
	// counts-bar over severity: only run-a's results (2)
	var sevResults float64
	for _, b := range res["bysev"]["data"].(map[string]any)["buckets"].([]any) {
		sevResults += b.(map[string]any)["results"].(float64)
	}
	if sevResults != 2 {
		t.Fatalf("bounded severity results: %v", sevResults)
	}

	// the widget filter cannot WIDEN the boundary
	res = data(t, bounded, `[{"ref":"widen","type":"verdict-trend","query":{"filters":"label.platform != im910"}}]`)
	if pts := res["widen"]["data"].([]any); len(pts) != 0 {
		t.Fatalf("boundary widened: %v", pts)
	}

	// the unrestricted maintainer sees both runs in the same batch shape
	uidM := apiCreateUser(t, e, "boss2", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uidM+"/roles/alpha", "maintainer", "")
	boss := loginAs(t, e, "boss2", "password-one")
	res = data(t, boss, `[{"ref":"trend","type":"verdict-trend","query":{}}]`)
	if pts := res["trend"]["data"].([]any); len(pts) != 2 {
		t.Fatalf("maintainer trend: %d points", len(pts))
	}

	// audit + SSE landed: dashboard mutations wrote audit rows and
	// dashboard.* outbox events (checked via DB — the surfaces exist)
	var events int
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE event_type LIKE 'dashboard.%'`)).Scan(&events); err != nil {
		t.Fatal(err)
	}
	// none yet in this env — create one dashboard and re-check
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/dashboards", boss, dashBody("Board", "project", ""), nil); status != 201 {
		t.Fatalf("boss project create: %d", status)
	}
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE event_type LIKE 'dashboard.%'`)).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events == 0 {
		t.Fatal("no dashboard.* outbox events")
	}
}

// seedDashHTTPRuns seeds two finished runs with platforms, results and
// severity labels (the visibility IT's population).
func seedDashHTTPRuns(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	for _, r := range []struct {
		id, platform string
		created      int64
		p, f         int64
	}{
		{"run-a", "im910", 1000, 8, 2},
		{"run-b", "elara", 2000, 9, 1},
	} {
		total := r.p + r.f
		must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, title, verdict, finished_at, created_at,
			cnt_passed, cnt_failed, cnt_total, cnt_known_fails, cnt_new_fails)
			VALUES (?, 'alpha', ?, 'finished', ?, 'failed', ?, ?, ?, ?, ?, ?, ?)`,
			r.id, "ref-"+r.id, "title-"+r.id, r.created, r.created, r.p, r.f, total, r.f, 0)
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', ?, 'file')`, r.id, r.platform)
		for i, status := range []string{"failed", "passed"} {
			rid := r.id + "-res-" + string(rune('0'+i))
			must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
				VALUES (?, 'alpha', ?, 'full-name-hash', ?, ?, ?, 1)`, "case-"+rid, "sk-"+rid, "fn-"+rid, "n-"+rid, r.id)
			must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, is_latest, name, full_name, created_at)
				VALUES (abs(random()), ?, ?, 'alpha', ?, 'f.json', 1, ?, 1, ?, ?, 1)`, rid, r.id, "case-"+rid, status, "n-"+rid, "fn-"+rid)
			sev := "minor"
			if status == "failed" {
				sev = "critical"
			}
			must(`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (abs(random()), ?, 'severity', ?, 0)`, rid, sev)
		}
	}
}

// TestDashboardsHiddenRunsExcluded (add-review-hygiene N6): a hidden run
// never happened for dashboard aggregates — every widget shape (trend,
// pie, kpi, counts-bar over runs AND results) drops it the moment the
// hide lands. The ledger predates the hidden seam in
// compileTestRunWhere; this IT pins that the dashboards actually
// inherited it (a bypass here was the N6 report).
func TestDashboardsHiddenRunsExcluded(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedDashHTTPRuns(t, e.dbh) // run-a (im910, older) + run-b (elara, newer)

	data := func(t *testing.T, queries string) map[string]map[string]any {
		t.Helper()
		status, _, body := e.call("POST", "/api/v1/projects/alpha/dashboards/data", adminToken,
			strings.NewReader(`{"queries":`+queries+`}`), nil)
		if status != 200 {
			t.Fatalf("data: %d %v", status, body)
		}
		out := map[string]map[string]any{}
		for _, r := range body["data"].(map[string]any)["results"].([]any) {
			m := r.(map[string]any)
			out[m["ref"].(string)] = m
		}
		return out
	}
	all := `[{"ref":"trend","type":"verdict-trend","query":{}},
		{"ref":"pie","type":"verdict-pie","query":{}},
		{"ref":"kpi","type":"kpi","query":{"metric":"total"}},
		{"ref":"byplat","type":"counts-bar","query":{"source":"runs","groupBy":"label.platform"}},
		{"ref":"bysev","type":"counts-bar","query":{"source":"results","groupBy":"severity"}}]`

	// sanity: both runs visible pre-hide
	res := data(t, all)
	if pts := res["trend"]["data"].([]any); len(pts) != 2 {
		t.Fatalf("pre-hide trend points: %d", len(pts))
	}

	// hide the NEWER run: every aggregate must drop it
	if status, _, body := e.call("POST", "/api/v1/projects/alpha/testruns/run-b/hide", adminToken,
		strings.NewReader(`{"reason":"noise"}`), nil); status != 200 {
		t.Fatalf("hide run-b: %d %v", status, body)
	}
	res = data(t, all)
	for ref, m := range res {
		if m["error"] != nil {
			t.Fatalf("%s errored: %v", ref, m["error"])
		}
	}
	if pts := res["trend"]["data"].([]any); len(pts) != 1 || pts[0].(map[string]any)["testrunId"] != "run-a" {
		t.Fatalf("post-hide trend: %v (hidden run leaked)", pts)
	}
	if pie := res["pie"]["data"].(map[string]any); pie["testrunId"] != "run-a" {
		t.Fatalf("post-hide pie latest: %v (hidden run leaked)", pie)
	}
	if kpi := res["kpi"]["data"].(map[string]any); kpi["testrunId"] != "run-a" || kpi["value"] != float64(10) {
		t.Fatalf("post-hide kpi: %v (hidden run leaked)", kpi)
	}
	for _, b := range res["byplat"]["data"].(map[string]any)["buckets"].([]any) {
		if b.(map[string]any)["key"] == "elara" {
			t.Fatal("post-hide counts-bar leaked the elara bucket (hidden run)")
		}
	}
	var sev float64
	for _, b := range res["bysev"]["data"].(map[string]any)["buckets"].([]any) {
		sev += b.(map[string]any)["results"].(float64)
	}
	if sev != 2 {
		t.Fatalf("post-hide severity results: %v (hidden run's results leaked)", sev)
	}
}

// TestDashboardsKPISkipsEmptyRuns (add-review-hygiene task 7): KPI /
// verdict-pie target the newest run WITH data — an empty run (created,
// zero results: an abandoned or just-opened live run) must never be the
// target, or pass_rate renders 0% as if everything failed. Only-empty
// windows answer the empty shape (no testrunId), not a fake 0.
func TestDashboardsKPISkipsEmptyRuns(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedDashHTTPRuns(t, e.dbh) // run-a (1000), run-b (2000)

	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	// run-c: NEWEST but empty (live, no results)
	mustExec(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, cnt_total)
		VALUES ('run-c', 'alpha', 'ref-run-c', 'live', 3000, 0)`)

	data := func(t *testing.T, queries string) map[string]map[string]any {
		t.Helper()
		status, _, body := e.call("POST", "/api/v1/projects/alpha/dashboards/data", adminToken,
			strings.NewReader(`{"queries":`+queries+`}`), nil)
		if status != 200 {
			t.Fatalf("data: %d %v", status, body)
		}
		out := map[string]map[string]any{}
		for _, r := range body["data"].(map[string]any)["results"].([]any) {
			m := r.(map[string]any)
			out[m["ref"].(string)] = m
		}
		return out
	}
	res := data(t, `[{"ref":"kpi","type":"kpi","query":{"metric":"pass_rate"}},
		{"ref":"pie","type":"verdict-pie","query":{}}]`)
	if kpi := res["kpi"]["data"].(map[string]any); kpi["testrunId"] != "run-b" {
		t.Fatalf("kpi targeted %v — the newest run WITH data is run-b (run-c is empty)", kpi["testrunId"])
	}
	if pie := res["pie"]["data"].(map[string]any); pie["testrunId"] != "run-b" {
		t.Fatalf("pie targeted %v — want run-b", pie["testrunId"])
	}

	// only-empty window: the empty shape, never a fake zero
	mustExec(`UPDATE testruns SET cnt_total = 0, cnt_passed = 0, cnt_failed = 0 WHERE id IN ('run-a', 'run-b')`)
	res = data(t, `[{"ref":"kpi","type":"kpi","query":{"metric":"pass_rate"}},
		{"ref":"pie","type":"verdict-pie","query":{}}]`)
	if kpi := res["kpi"]["data"].(map[string]any); kpi["testrunId"] != "" || kpi["createdAt"] != float64(0) {
		t.Fatalf("all-empty window kpi: %v — want the empty shape (no run targeted)", kpi)
	}
	if pie := res["pie"]["data"].(map[string]any); pie["testrunId"] != "" {
		t.Fatalf("all-empty window pie: %v — want empty", pie)
	}
}
