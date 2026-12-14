// it_foreign_id_matrix_test.go — the foreign-id ownership matrix
// (add-integration-hardening Tier 1.3), table-driven OFF THE GOLDEN ROUTE
// TABLE (server.OpenAPIRoutes): every parameterized /projects/{p}/…
// route gets hit with a resource id that EXISTS — but under a different
// project (seeded in "beta", fired against empty "alpha"). The contract:
// 404 (or a documented 200-empty list), and the response body NEVER
// carries the foreign resource's name/title markers (the incident class
// was a lying 200 that served another project's row).
//
// The matrix cannot silently shrink: routes enter via OpenAPIRoutes(),
// and any parameter the seed bundle can't resolve fails the completeness
// assertion — a new parameterized route MUST grow a seed here.
//
// Beyond cross-project ids, the matrix sweeps the deleted/hidden id
// classes on the hideable kinds (the r.hidden sweep × foreign scope).
package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/jsdetector"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/netguard"
	"github.com/burgdev/testorama/internal/server"
)

// fmSeeds is the foreign-resource bundle: everything lives under project
// "beta"; values are ids/names the "alpha"-scoped URLs will carry.
type fmSeeds struct {
	run, liveRun, result, caseID string
	filter, dash, defect, mute   string
	schedule, req, source        string
	filterGroup, comment         string
	configVar, metricName        string
	labelKind, settingsKey       string
	user, attHash, scopeID       string
	runArtifact                  string // a run-level global (add-run-artifacts)
	suggestion, trackerName      string
	issueLink                    string // a defect_issues manual link (add-defect-issues)
	remoteImport, tusUpload      string
	milestone                    string // a milestones-plane entity (add-analytics-foundations)
	msource                      string // a project-plane milestone SOURCE (S4c — the /milestones/sources/{id} family)
	pattern                      string // a tier-0 custom pattern (add-custom-patterns)
	caseLink                     string // a case-owned external link (the typed extlinks routes)
	groupingPreset               string // a grouping preset (00047; the grouping lane's routes)
	fingerprint                  string // a fingerprint claim hash (the registry's remove verb)
	detector                     string // a project-tier JS detector (add-js-detector-runtime task 9; the /detectors/{id} family)
	pluginID                     string // a valid-shape plugin id: the opt-in PUT's {id} is a registry key, never an owned row (openspec fix-server-red-set-2, R3)
	markers                      []string
}

const fmVictim = "fm-alpha" // the empty project every foreign id is fired against
const fmOwner = "fm-beta"   // the project every resource actually lives under

func TestForeignIDMatrixIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, fmVictim)
	seedProj(t, e.dbh, fmOwner)
	s := seedForeignBundle(t, e)

	// --- the table, derived from the golden route list ---------------
	rows := foreignMatrixRows(t, s)
	fired, shapeOnly := 0, 0
	for _, row := range rows {
		row := row
		if row.shapeOnly {
			shapeOnly++
		} else {
			fired++
		}
		t.Run(row.method+" "+row.path, func(t *testing.T) {
			if row.shapeOnly {
				t.Logf("shape-only probe: the id is fabricated (no %q-owned row exists — 404 for ANY project); asserts 404 shape + leak-free body, pins nothing about ownership", fmOwner)
			}
			status, raw := fireForeign(t, e, row)
			if row.accept.status != 0 {
				// documented non-404 answer (upserts, idempotent purges,
				// empty lists) — assert the documented shape instead.
				if status != row.accept.status {
					t.Errorf("foreign-id %s %s = %d, documented accept %d (%s): %s",
						row.method, row.path, status, row.accept.status, row.accept.why, truncateFor(raw, 160))
					return
				}
				if row.accept.wantBody != "" && !strings.Contains(raw, row.accept.wantBody) {
					t.Errorf("foreign-id %s %s = %d but body misses %q: %s",
						row.method, row.path, status, row.accept.wantBody, truncateFor(raw, 160))
				}
			} else if status != http.StatusNotFound {
				t.Errorf("foreign-id %s %s = %d, want 404 (resource lives under %q): %s",
					row.method, row.path, status, fmOwner, truncateFor(raw, 160))
				return
			}
			for _, m := range s.markers {
				if strings.Contains(raw, m) {
					t.Errorf("LEAK: foreign marker %q in %d response body: %s", m, status, truncateFor(raw, 200))
				}
			}
		})
	}
	if fired < 60 {
		t.Fatalf("matrix fired only %d ownership-pinning ops (+%d shape-only probes) — the route scan is broken", fired, shapeOnly)
	}
	t.Logf("foreign-id matrix: %d ownership-pinning ops + %d shape-only probes fired against %q with %q-owned ids", fired, shapeOnly, fmVictim, fmOwner)
}

// fmRow is one matrix probe.
type fmRow struct {
	method string
	path   string // expanded concrete path (project = victim)
	body   string
	hdr    map[string]string
	// shapeOnly marks a probe whose foreign id is FABRICATED (never
	// inserted under fmOwner): it 404s for ANY project, so it pins the
	// route's 404 shape and leak-free body but nothing about ownership.
	// Counted and logged separately — never as an ownership pin.
	shapeOnly bool
	// accept documents a route whose honest answer for a foreign id is
	// NOT 404 (status + optional required body substring + the reason).
	accept fmAccept
}

// fmAccept is one documented non-404 expectation (the reason travels
// with the number so failures explain themselves).
type fmAccept struct {
	status   int
	wantBody string
	why      string
}

// carriesFabricated reports whether the expanded path rides a
// fabricated seed id (remote-import job id, tus upload id, metric
// name): those were never inserted under fmOwner, so they 404 for ANY
// project — the probe pins route shape, not ownership (review 5.4).
func (s *fmSeeds) carriesFabricated(expanded string) bool {
	for _, fabricated := range []string{s.remoteImport, s.tusUpload, s.metricName} {
		if fabricated != "" && strings.Contains(expanded, fabricated) {
			return true
		}
	}
	return false
}

// foreignMatrixRows walks OpenAPIRoutes() and expands every
// /projects/{project}/… route with ≥1 further path param into a probe
// against the victim project. Params the seed bundle can't resolve fail
// the run (the can't-silently-shrink property).
func foreignMatrixRows(t *testing.T, s *fmSeeds) []fmRow {
	t.Helper()
	// Direct param-name resolution.
	byName := map[string]string{
		"testRun": s.run, "result": s.result, "case": s.caseID, "user": s.user,
		"kind": s.labelKind, "key": s.settingsKey, "hash": s.attHash, "sid": s.scopeID,
		"fingerprint": s.fingerprint, "defect": s.defect,
	}
	// {id} and {name} are ambiguous across kinds — resolved by suffix.
	idOwner := []struct{ prefix, val string }{
		{"/defects/{id}", s.defect},
		{"/dashboards/{id}", s.dash},
		{"/filters/{id}", s.filter},
		{"/mutes/{id}", s.mute},
		{"/requirements/sources/{id}", s.source},
		{"/requirements/{id}", s.req},
		{"/schedules/{id}", s.schedule},
		{"/settings/filter-groups/{id}", s.filterGroup},
		{"/testcases/{case}/comments/{id}", s.comment},
		{"/milestones/{id}", s.milestone},       // {id}/merge + {id}/cases ride the prefix
		{"/milestones/sources/{id}", s.msource}, // S4c: PATCH/DELETE + hide/unhide ride the prefix
		{"/remote-import/{id}", s.remoteImport},
		{"/testruns/{testRun}/remote-import/{id}", s.remoteImport},
		{"/testruns/{testRun}/attachments/upload/{id}", s.tusUpload},
		{"/testruns/{testRun}/artifacts/{id}", s.runArtifact},
		{"/triage/queue/{id}", s.suggestion},
		// The plugin rule opt-in switch (add-plugin-supplied-rules): its {id}
		// is a PLUGIN ID — a registry key, never an owned row (openspec
		// fix-server-red-set-2, R3); a valid-shape id, and the switch upserts
		// the CALLER project's own row. The prefix does not collide with the
		// custom-pattern family's ("/custom-patterns/{id}" is a literal key).
		{"/custom-patterns/plugin-opt-ins/{id}", s.pluginID},
		{"/custom-patterns/{id}", s.pattern},
		{"/grouping-presets/{id}", s.groupingPreset},
		// the JS detector family (add-js-detector-runtime task 9): the
		// prefix match covers {id}/drafts, {id}/preview and {id}/activate.
		{"/detectors/{id}", s.detector},
	}
	nameOwner := map[string]string{
		"/config/vars/{name}":   s.configVar,
		"/metrics/{name}/chart": s.metricName,
		"/trackers/{name}/jobs": s.trackerName,
		// the manual issue link id (add-defect-issues; same-suffix shape
		// as the config vars/metrics names — keyed by full suffix)
		"/defects/{id}/issues/{name}": s.issueLink,
		// the typed extlinks (b6494da3's routes landed without matrix
		// seeds — grown here, the shared-table law): {name} is the
		// external_links id under the defect/case owner.
		"/defects/{id}/extlinks/{name}":     s.issueLink,
		"/testcases/{case}/extlinks/{name}": s.caseLink,
	}
	// Bodies the handler needs to get PAST validation and reach the
	// ownership check (keyed method+" "+suffix).
	bodies := map[string]string{
		"POST /testruns/{testRun}/results":   `{"name":"fm-probe","status":"passed","start":1,"stop":2}`,
		"POST /testruns/{testRun}/artifacts": `{"kind":"error","message":"fm-probe"}`,
		"POST /testruns/{testRun}/finish":    `{"finish_reason":"explicit"}`,
		"POST /testruns/{testRun}/uploads":   `{"name":"fm-probe","status":"passed","start":1,"stop":2}`,
		"POST /defects/{id}/transition":      `{"to":"known"}`,
		"POST /defects/{id}/merge":           `{"into":"fm-merge-target"}`,                  // S0 atomic merge
		"PATCH /defects/{id}":                `{"title":"fm-patch"}`,                        // S0 inline edit
		"POST /defects/{id}/issues":          `{"url":"https://github.com/fm/fm/issues/1"}`, // manual paste-a-URL (add-defect-issues)
		"POST /defects/{id}/issues/create":   `{"tracker":"` + s.trackerName + `"}`,
		"POST /defects/{id}/links":           `{"caseIds":["` + s.caseID + `"]}`,
		"DELETE /defects/{id}/links/{case}":  "",
		"POST /defects/{id}/scopes":          `{"type":"label","value":"fm=1"}`,
		"PUT /defects/{id}/pattern":          `{"message":"fm pattern"}`,
		"PUT /filters/{id}":                  `{"name":"fm-put"}`,
		"PUT /dashboards/{id}":               `{"name":"fm-put","doc":{"version":1,"widgets":[]}}`,
		"PUT /schedules/{id}":                `{"name":"fm-put","action":{"type":"import","url":"http://198.51.100.1/x"}}`,
		"PUT /metrics/{name}/chart":          `{"query":{},"option":{}}`,
		"PUT /settings/label-kinds/{kind}":   `{"displayName":"FM"}`,
		"PATCH /settings/filter-groups/{id}": `{"name":"fm-patch"}`,
		"PATCH /requirements/{id}":           `{"title":"fm-patch"}`,
		"PATCH /grouping-presets/{id}":       `{"name":"fm-patch"}`,
		"PATCH /triage/queue/{id}":           `{"note":"fm"}`,
		"PATCH /custom-patterns/{id}":        `{"priority":1}`,
		// The opt-in switch's body says which way it moves (the handler
		// refuses a body that does not, 400 before any write): OFF, the side
		// a roles walk may write into its own project without arming anything.
		"PUT /custom-patterns/plugin-opt-ins/{id}": `{"autoMerge":false}`,
		"POST /results/{result}/defects":           `{"defectId":"dfc-fm-unknown"}`,
		// inherited (the property lane's visibility upsert landed
		// without a body probe): the PUT needs JSON to reach ownership.
		"PUT /property-keys/{key}/visibility":             `{"hidden":true}`,
		"PATCH /requirements/sources/{id}":                `{"name":"fm-patch"}`,
		"PATCH /testcases/{case}/comments/{id}":           `{"body":"fm-patch"}`,
		"PATCH /milestones/{id}":                          `{"name":"fm-patch"}`, // add-analytics-foundations
		"PATCH /milestones/sources/{id}":                  `{"name":"fm-patch"}`, // S4c (same partial-update shape)
		"POST /milestones/{id}/merge":                     `{"into":"fm-merge-target"}`,
		"POST /testruns/{testRun}/milestone":              `{"milestoneId":"mst_fm_probe"}`,
		"PUT /property-keys/{key}/type":                   `{"type":"text"}`,
		"PUT /settings/label-kinds/{kind}/type":           `{"type":"text"}`,
		"PUT /testcases/{case}/members/{user}":            `{"role":"watcher"}`,
		"POST /testcases/{case}/comments":                 `{"body":"fm-probe"}`,
		"POST /requirements/{id}/links":                   `{"caseIds":["` + s.caseID + `"]}`,
		"POST /requirements/sources/{id}/hide":            "",
		"POST /testruns/{testRun}/remote-import":          `{"url":"http://198.51.100.1/nowhere"}`,
		"POST /testruns/{testRun}/remote-import/snapshot": "{}",
	}
	assertForeignMatrixDNSFreeURLs(t, bodies)
	tusHdr := map[string]string{ // tus protocol headers (create AND patch/delete)
		"Tus-Resumable": "1.0.0", "Upload-Length": "5",
		"Upload-Offset": "0", "Content-Type": "application/offset+octet-stream",
		"Upload-Metadata": "filename " + b64([]byte("fm.bin")),
	}
	// query strings the handler validates before the ownership check
	queries := map[string]string{
		"GET /testruns/{testRun}/results/tree": "?group_by=suite",
		"GET /testcases/{case}/prefill":        "?template=stub",
	}
	// accept documents routes whose honest answer for a foreign id is
	// NOT 404 — status (+ required body guard) + the reason.
	accept := map[string]fmAccept{
		"GET /trackers/{name}/jobs":           {status: 200, wantBody: `"jobs":[]`, why: "unknown tracker name → honest empty job list"},
		"DELETE /testruns/{testRun}/storage":  {status: 200, wantBody: `"deleted":0`, why: "idempotent prefix purge — foreign prefix deletes nothing"},
		"PUT /settings/label-kinds/{kind}":    {status: 200, why: "upsert: PUT creates the CALLER project's own entry (no B data)"},
		"DELETE /settings/label-kinds/{kind}": {status: 204, why: "upsert delete: idempotent no-op in the caller's own namespace"},
		// The registry's type overrides are upserts by design (the
		// confirmed-never-reinferred tie: an operator may confirm a type
		// before discovery) — a foreign key/kind materializes the CALLER
		// project's OWN row, never B's data.
		"PUT /property-keys/{key}/type": {status: 200, why: "upsert: the type override confirms the CALLER project's own registry row (no B data)"},
		// The plugin rule opt-in switch (openspec fix-server-red-set-2, R3):
		// the handler checks the id's SHAPE (plugin.ValidPluginID) and
		// refuses 400 before any write; a valid-shape id upserts the CALLER
		// project's own switch row keyed by plugin id — no existence check,
		// because the {id} is a registry key and never an owned row (the
		// plugins spec: "A plugin id the host does not know" is the no-op
		// switch). The label-kinds upsert's class, one seed for both matrices.
		"PUT /custom-patterns/plugin-opt-ins/{id}": {status: 200, why: "upsert: the switch is the CALLER project's own row keyed by plugin id — no B data"},
		// inherited (the property lane's visibility PUT landed without
		// an acceptance): the same upsert law as the type twin — the
		// caller project's OWN registry row materializes, never B's.
		"PUT /property-keys/{key}/visibility":   {status: 200, why: "upsert: the visibility override confirms the CALLER project's own registry row (no B data)"},
		"PUT /settings/label-kinds/{kind}/type": {status: 204, why: "upsert: the type override materializes the CALLER project's own label-kind row (no B data)"},
		// The former KNOWN GAP (classification-before-ownership oracle)
		// is CLOSED (add-review-hygiene task 10): the source-hide handler
		// now checks ownership first — a foreign project source hide is
		// the same 404 as a nonexistent id, no acceptance needed.

		// The JS detector authoring WRITES (add-js-detector-runtime, the
		// seam): the authorship FLOOR precedes the tenancy probe by design,
		// so a non-author gets the same blind 403 for a foreign row, a live
		// row and a nonexistent id — the operator token is not a member
		// (authorship is a membership act). The body names WHO and the law,
		// never the row: the leak loop below still pins that. The READ
		// (GET /detectors/{id}) stays the one 404 — reads are scoped out,
		// never refused. The blind law itself: it_detectors_test.go.
		"PATCH /detectors/{id}":         {status: 403, wantBody: "may not author JS detectors here", why: "the authorship floor precedes the probe: the blind 403 (the operator token authors nothing)"},
		"DELETE /detectors/{id}":        {status: 403, wantBody: "may not author JS detectors here", why: "the authorship floor precedes the probe: the blind 403 (the operator token authors nothing)"},
		"POST /detectors/{id}/drafts":   {status: 403, wantBody: "may not author JS detectors here", why: "the authorship floor precedes the probe: the blind 403 (the operator token authors nothing)"},
		"POST /detectors/{id}/preview":  {status: 403, wantBody: "may not author JS detectors here", why: "the authorship floor precedes the probe: the blind 403 (the operator token authors nothing)"},
		"POST /detectors/{id}/activate": {status: 403, wantBody: "may not author JS detectors here", why: "the authorship floor precedes the probe: the blind 403 (the operator token authors nothing)"},
	}

	var rows []fmRow
	for _, rt := range server.OpenAPIRoutes() {
		const prefix = "/api/v1/projects/{project}"
		if !strings.HasPrefix(rt.Path, prefix) {
			continue
		}
		suffix := rt.Path[len(prefix):]
		params := pathParams(suffix)
		if len(params) == 0 {
			continue // no foreign id possible
		}
		expanded := suffix
		for _, p := range params {
			val := ""
			if v, ok := byName[p]; ok {
				val = v
			} else if p == "id" {
				for _, own := range idOwner {
					if strings.HasPrefix(suffix, own.prefix) {
						val = own.val
						break
					}
				}
			} else if p == "name" {
				val = nameOwner[suffix]
			}
			if val == "" {
				t.Errorf("foreign-id matrix incomplete: no seed for {%s} in %s %s — grow fmSeeds",
					p, rt.Method, rt.Path)
				val = "fm-unresolved"
			}
			expanded = strings.ReplaceAll(expanded, "{"+p+"}", val)
		}
		if rt.Method == "OPTIONS" {
			continue // tus protocol discovery answers 200 by design
		}
		row := fmRow{
			method:    rt.Method,
			path:      "/api/v1/projects/" + fmVictim + expanded + queries[rt.Method+" "+suffix],
			body:      bodies[rt.Method+" "+suffix],
			accept:    accept[rt.Method+" "+suffix],
			shapeOnly: s.carriesFabricated(expanded),
		}
		if strings.Contains(rt.Path, "/attachments/upload") {
			row.hdr = tusHdr
		}
		rows = append(rows, row)
	}
	return rows
}

func pathParams(suffix string) []string {
	var out []string
	for _, seg := range strings.Split(suffix, "/") {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			out = append(out, seg[1:len(seg)-1])
		}
	}
	return out
}

// fireForeign issues one matrix probe and returns status + raw body.
func fireForeign(t *testing.T, e *authEnv, row fmRow) (int, string) {
	t.Helper()
	var rd io.Reader
	if row.body != "" {
		rd = strings.NewReader(row.body)
	}
	req, err := http.NewRequest(row.method, e.ts.URL+row.path, rd)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+adminToken)
	for k, v := range row.hdr {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", row.method, row.path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// seedForeignBundle creates every id-kind under fmOwner via the public
// API (black-box) and returns the bundle + leak markers.
func seedForeignBundle(t *testing.T, e *authEnv) *fmSeeds {
	t.Helper()
	s := &fmSeeds{}
	mark := func(name string) string {
		s.markers = append(s.markers, name)
		return name
	}

	// A finished run with results + a case (the allure fixture upload).
	files := allureFixture(t)
	payload, ctype := multipartBody(t, files)
	status, _, body := e.call("POST", "/api/v1/projects/"+fmOwner+"/uploads", adminToken,
		bytes.NewReader(payload), map[string]string{"Content-Type": ctype})
	if status != http.StatusOK {
		t.Fatalf("seed upload: %d %v", status, body)
	}
	s.run, _ = body["testrunId"].(string)
	if s.run == "" {
		t.Fatalf("seed upload carried no testrunId: %v", body)
	}
	q := func(sqlStr string, args ...any) string {
		var v string
		if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(sqlStr), args...).Scan(&v); err != nil {
			// Name the SQL: every one-shot miss used to print the same
			// "seed query: no rows" line, masking WHICH read raced (the
			// 5.5 flake hid behind this).
			t.Fatalf("seed query [%s]: %v", truncateFor(sqlStr, 64), err)
		}
		return v
	}
	s.result = q(`SELECT id FROM test_results WHERE testrun_id = ? LIMIT 1`, s.run)
	s.caseID = q(`SELECT case_id FROM test_results WHERE testrun_id = ? LIMIT 1`, s.run)

	// A live run (finished later; also feeds the triage suggestion).
	status, _, body = e.call("POST", "/api/v1/projects/"+fmOwner+"/testruns", adminToken,
		strings.NewReader(`{"external_ref":"fm-live","title":"fm-live-run"}`), nil)
	if status != http.StatusCreated {
		t.Fatalf("seed live run: %d %v", status, body)
	}
	live, _ := body["id"].(string)
	s.liveRun = live
	if s.liveRun == "" {
		t.Fatalf("seed live run carried no id: %v", body)
	}
	status, _, _ = e.call("POST", "/api/v1/projects/"+fmOwner+"/testruns/"+s.liveRun+"/results", adminToken,
		strings.NewReader(`{"name":"fm failing probe","status":"failed","start":1,"stop":2}`), nil)
	if status != http.StatusCreated && status != http.StatusOK {
		t.Fatalf("seed failed result: %d", status)
	}
	if status, _, _ = e.call("POST", "/api/v1/projects/"+fmOwner+"/testruns/"+s.liveRun+"/finish", adminToken,
		strings.NewReader(`{"finish_reason":"explicit"}`), nil); status != http.StatusOK {
		t.Fatalf("seed finish: %d", status)
	}

	// Saved filter / dashboard / defect / mute / schedule / requirement /
	// source / filter-group / comment / config var / metric chart /
	// label-kind / settings key / member user — all with FM markers.
	create := func(method, path, payload string, want int) map[string]any {
		status, _, b := e.call(method, path, adminToken, strings.NewReader(payload), nil)
		if status != want {
			t.Fatalf("seed %s %s: %d %v", method, path, status, b)
		}
		return b
	}
	idOf := func(b map[string]any) string {
		if d, ok := b["data"].(map[string]any); ok {
			if id, ok := d["id"].(string); ok {
				return id
			}
		}
		t.Fatalf("seed response carries no data.id: %v", b)
		return ""
	}

	fname := mark("fm-filter-x7")
	s.filter = idOf(create("POST", "/api/v1/projects/"+fmOwner+"/filters",
		`{"name":"`+fname+`","filter":"status==failed"}`, http.StatusCreated))
	// Run-level global (add-run-artifacts): one error row on the seeded
	// run — the artifacts routes' {id} seed.
	gname := mark("fm-global-x7")
	s.runArtifact = idOf(create("POST", "/api/v1/projects/"+fmOwner+"/testruns/"+s.run+"/artifacts",
		`{"kind":"error","message":"`+gname+`"}`, http.StatusCreated))
	dname := mark("fm-dash-x7")
	s.dash = idOf(create("POST", "/api/v1/projects/"+fmOwner+"/dashboards",
		`{"name":"`+dname+`","scope":"project","doc":{"version":1,"widgets":[]}}`, http.StatusCreated))
	// A milestones-plane entity (add-analytics-foundations §1): the
	// /milestones/{id} family (get/patch/delete/merge/cases) pins
	// ownership against it.
	mtname := mark("fm-mst-x7")
	s.milestone = idOf(create("POST", "/api/v1/projects/"+fmOwner+"/milestones",
		`{"name":"`+mtname+`"}`, http.StatusCreated))
	// A project-plane milestone SOURCE (S4c): the /milestones/sources/{id}
	// family (patch/delete + hide/unhide) pins ownership against it.
	msname := mark("fm-mstsrc-x7")
	s.msource = idOf(create("POST", "/api/v1/projects/"+fmOwner+"/milestones/sources",
		`{"name":"`+msname+`","propertyKey":"fm_prop","kind":"milestone"}`, http.StatusCreated))
	dtname := mark("fm-defect-x7")
	defect := create("POST", "/api/v1/projects/"+fmOwner+"/defects",
		`{"title":"`+dtname+`","category":"test"}`, http.StatusCreated)
	s.defect = idOf(defect)
	mreason := mark("fm-mute-x7")
	muteResp := create("POST", "/api/v1/projects/"+fmOwner+"/mutes",
		`{"reason":"`+mreason+`","caseId":"`+s.caseID+`"}`, http.StatusCreated)
	if muteList, ok := muteResp["data"].([]any); ok && len(muteList) > 0 {
		s.mute, _ = muteList[0].(map[string]any)["id"].(string)
	}
	if s.mute == "" {
		t.Fatalf("seed mute carries no id: %v", muteResp)
	}
	scname := mark("fm-sched-x7")
	s.schedule = idOf(create("POST", "/api/v1/projects/"+fmOwner+"/schedules",
		`{"name":"`+scname+`","every":"1h","action":{"type":"import","url":"http://127.0.0.1:1/x"}}`, http.StatusCreated))
	rqkey := mark("fm-req-x7")
	s.req = idOf(create("POST", "/api/v1/projects/"+fmOwner+"/requirements",
		`{"key":"`+rqkey+`","title":"`+rqkey+`"}`, http.StatusCreated))
	srcname := mark("fm-source-x7")
	s.source = idOf(create("POST", "/api/v1/projects/"+fmOwner+"/requirements/sources",
		`{"name":"`+srcname+`","keyPattern":"FM-"}`, http.StatusCreated))
	fgname := mark("fm-fgroup-x7")
	s.filterGroup = idOf(create("POST", "/api/v1/projects/"+fmOwner+"/settings/filter-groups",
		`{"name":"`+fgname+`"}`, http.StatusCreated))
	// Comment with attachment (gives the {hash} param).
	cbody := mark("fm-comment-x7")
	cb := create("POST", "/api/v1/projects/"+fmOwner+"/testcases/"+s.caseID+"/comments",
		`{"body":"`+cbody+`","attachments":[{"name":"fm.png","mime":"image/png","data":"`+b64([]byte("fm-att"))+`"}]}`,
		http.StatusCreated)
	s.comment = idOf(cb)
	if atts, ok := cb["data"].(map[string]any)["attachments"].([]any); ok && len(atts) > 0 {
		if h, ok := atts[0].(map[string]any)["hash"].(string); ok {
			s.attHash = h
		}
	}
	if s.attHash == "" {
		t.Fatalf("seed comment attachment carries no hash: %v", cb)
	}
	// Defect scope (gives the {sid} param; answers 204 No Content).
	sc := create("POST", "/api/v1/projects/"+fmOwner+"/defects/"+s.defect+"/scopes",
		`{"type":"label","value":"fm=scope"}`, http.StatusNoContent)
	_ = sc
	s.scopeID = q(`SELECT id FROM defect_scopes WHERE defect_id = ? LIMIT 1`, s.defect)
	if s.scopeID == "" {
		t.Fatal("no defect scope row seeded")
	}
	// Config var + metric chart pref + label-kind + settings key.
	// (metricName is shape-only: chart prefs attach to an EXTRACTED
	// metric; a real seed needs a metric-attachment upload — the 404
	// contract is identical for a shape-valid name no project owns.)
	s.configVar = "fm_var"
	create("PUT", "/api/v1/projects/"+fmOwner+"/config/vars",
		`{"vars":[{"name":"fm_var","value":"fm-value"}]}`, http.StatusOK)
	s.metricName = "fm_metric"
	s.labelKind = "fm_kind"
	create("PUT", "/api/v1/projects/"+fmOwner+"/settings/label-kinds/fm_kind",
		`{"displayName":"FM Kind"}`, http.StatusOK)
	s.settingsKey = "fm_settings_key"
	create("PUT", "/api/v1/projects/"+fmOwner+"/settings",
		`{"values":{"fm_settings_key":"fm"}}`, http.StatusOK)

	// A user for the members plane.
	s.user = apiCreateUser(t, e, "fmuser", "password-one", false)

	// Triage suggestion: the seeded failed result surfaces one via the
	// ASYNC outbox consumer (internal/triage Consumer tail loop, spec
	// 12) 50–150ms behind the finish response — a one-shot read races
	// it (the pre-5.5 ~50% flake). Bounded poll, suggestion row only;
	// the other q() reads are synchronous (verified 12/12 immediate).
	eventually(t, "the seeded failed result's triage suggestion", func() bool {
		return e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
			`SELECT id FROM triage_suggestions WHERE project_id = ? LIMIT 1`), fmOwner).
			Scan(&s.suggestion) == nil
	})

	// Tracker (global config, but referenced by name from project routes).
	s.trackerName = "fm-tracker"
	status, _, tb := e.call("PUT", "/api/v1/config/trackers", adminToken,
		strings.NewReader(`{"trackers":[{"name":"fm-tracker","type":"github","base_url":"http://127.0.0.1:1","repo":"fm/fm"}]}`), nil)
	if status != http.StatusOK {
		t.Fatalf("seed tracker: %d %v", status, tb)
	}

	// Manual defect issue link (add-defect-issues, reborn on
	// external_links by add-defect-typed-links): the {name} seed for
	// the DELETE route; the chip title doubles as a leak marker.
	s.issueLink = "lnk-fm-link-1"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(`
		INSERT INTO external_links (id, org_id, project_id, owner_kind, owner_id, type_key, url, tracker, ref, title, added_by, added_at)
		VALUES (?, ?, ?, 'defect', ?, 'issue', 'https://github.com/fm/fm/issues/1', 'github', 'fm/fm#1', ?, 'fm', 1)`),
		s.issueLink, model.DefaultOrgID, fmOwner, s.defect, mark("fm-issue-chip")); err != nil {
		t.Fatalf("seed defect issue link: %v", err)
	}

	// A case-owned external link (the typed extlinks lane's {name}
	// seed for the testcase variant).
	s.caseLink = "lnk-fm-case-link-1"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(`
		INSERT INTO external_links (id, org_id, project_id, owner_kind, owner_id, type_key, url, tracker, ref, title, added_by, added_at)
		VALUES (?, ?, ?, 'testcase', ?, 'issue', 'https://github.com/fm/fm/issues/2', 'github', 'fm/fm#2', ?, 'fm', 1)`),
		s.caseLink, model.DefaultOrgID, fmOwner, s.caseID, mark("fm-case-link-chip")); err != nil {
		t.Fatalf("seed case link: %v", err)
	}

	// A valid-shape plugin id for the opt-in switch's {id} (openspec
	// fix-server-red-set-2, R3): a registry key, so nothing is inserted —
	// the PUT against the victim project materializes the victim's OWN
	// switch row (the documented accept), never fmOwner's data.
	s.pluginID = "fm-optin-plugin"

	// A tier-0 custom pattern under fmOwner (add-custom-patterns): the
	// {id} seed for the pattern routes.
	s.pattern = "cpt-fm-pattern-1"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(`
		INSERT INTO custom_patterns (id, project_id, message_re, trace_re, target_defect_id,
		     priority, mode, auto_merge, created_by, created_at, updated_at, active)
		VALUES (?, ?, 'fm foreign pattern', '', ?, 0, 'replace', 1, 'fm', 1, 1, 1)`),
		s.pattern, fmOwner, s.defect); err != nil {
		t.Fatalf("seed custom pattern: %v", err)
	}

	// A grouping preset under fmOwner (the grouping lane's routes landed
	// without a matrix seed — grown here so the shared table stays
	// total).
	s.groupingPreset = "gp-fm-preset-1"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(`
		INSERT INTO grouping_presets (id, project_id, name, context, group_by, scope, owner, favorite, created_at, updated_at)
		VALUES (?, ?, 'fm preset', 'testruns', 'suite', 'project', '', 0, 1, 1)`),
		s.groupingPreset, fmOwner); err != nil {
		t.Fatalf("seed grouping preset: %v", err)
	}

	// A project-tier JS detector under fmOwner (openspec add-js-
	// detector-runtime task 9): the {id} seed for the /detectors/{id}
	// family. Seeded by SQL like the pattern and preset above — the
	// authoring API is gated by the runtime switch (OFF in these envs);
	// the trail carries an active generation so a wired registry's read
	// finds a real shape. The foreign probe (fm-alpha's URL) must answer
	// the one 404: the row's owner is fmOwner, not the vantage.
	detname := mark("fm-detector-x7")
	s.detector = model.NewID(jsdetector.IDPrefix)
	detOrg, ok, err := e.dbh.ProjectOrg(t.Context(), fmOwner)
	if err != nil || !ok {
		t.Fatalf("seed js detector: resolve %s org: ok=%v err=%v", fmOwner, ok, err)
	}
	detNow := time.Now().UnixMilli()
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(`
		INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, name, description, config_schema, created_by, created_at, updated_at)
		VALUES (?, ?, 'project', ?, ?, ?, '', '{}', 'fm', ?, ?)`),
		s.detector, detOrg, fmOwner, detname, detname, detNow, detNow); err != nil {
		t.Fatalf("seed js detector: %v", err)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(`
		INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, state, created_by, created_at, activated_at, activated_by, acl_recheck_json)
		VALUES (?, ?, ?, 'function key(r) { return r.name; }', ?, 'active', 'fm', ?, ?, 'fm', '{}')`),
		model.NewID(jsdetector.GenerationPrefix), detOrg, s.detector, strings.Repeat("a", 64), detNow, detNow); err != nil {
		t.Fatalf("seed js detector generation: %v", err)
	}

	// A fingerprint claim on fmOwner's defect (the registry's remove
	// verb routes {fingerprint}; the claim is the fmOwner-owned shape).
	s.fingerprint = "fm-fp-" + strings.Repeat("a", 8)
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(`
		INSERT INTO defect_fingerprint_aliases (project_id, fp_type, fingerprint, defect_id, source, created_by, created_at)
		VALUES (?, 'top', ?, ?, 'confirm-into', 'fm', 1)`),
		fmOwner, s.fingerprint, s.defect); err != nil {
		t.Fatalf("seed fingerprint claim: %v", err)
	}

	// Remote-import job id + tus upload id: full protocol weight is
	// covered by the dedicated remoteimport/tus ITs; the matrix needs a
	// valid-SHAPE foreign id, so it uses the deterministic id forms.
	// Both (with metricName above) render their rows SHAPE-ONLY — see
	// fmSeeds.carriesFabricated — they are labeled and excluded from the
	// ownership-pinning count.
	s.remoteImport = "jm-fm-nonexistent"
	s.tusUpload = "fm-tus-nonexistent"

	return s
}

// TestForeignIDHiddenAndDeletedSweeps covers the deleted/hidden id
// classes on top of the cross-project matrix: a hidden B-resource must
// 404 from the foreign project AND (for reads) from its OWN project
// without ?show=hidden; a deleted B-resource must 404 everywhere.
func TestForeignIDHiddenAndDeletedSweeps(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, fmVictim)
	seedProj(t, e.dbh, fmOwner)
	s := seedForeignBundle(t, e)

	// Hide B's run from B itself, then read it from A and from B.
	if status, raw := fireForeign(t, e, fmRow{method: "POST",
		path: "/api/v1/projects/" + fmOwner + "/testruns/" + s.run + "/hide",
		body: `{}`}); status != http.StatusOK {
		t.Fatalf("hide own run: %d %s", status, raw)
	}
	for scope, path := range map[string]string{
		"foreign": "/api/v1/projects/" + fmVictim + "/testruns/" + s.run,
		"own":     "/api/v1/projects/" + fmOwner + "/testruns/" + s.run,
	} {
		if status, raw := fireForeign(t, e, fmRow{method: "GET", path: path}); status != http.StatusNotFound {
			t.Errorf("hidden run GET from %s project = %d, want 404: %s", scope, status, truncateFor(raw, 160))
		}
	}
	// Hidden result: 404 from the foreign project on the attachments list.
	hres := fmRow{method: "POST", path: "/api/v1/projects/" + fmOwner + "/testruns/" + s.run + "/results/" + s.result + "/hide", body: `{}`}
	if status, raw := fireForeign(t, e, hres); status != http.StatusOK {
		t.Fatalf("hide own result: %d %s", status, raw)
	}
	if status, raw := fireForeign(t, e, fmRow{method: "GET",
		path: "/api/v1/projects/" + fmVictim + "/testruns/" + s.run + "/results/" + s.result + "/attachments"}); status != http.StatusNotFound {
		t.Errorf("hidden result attachments from foreign project = %d, want 404: %s", status, truncateFor(raw, 160))
	}

	// Hidden case: 404 from the foreign project, hidden from own list.
	if status, raw := fireForeign(t, e, fmRow{method: "POST",
		path: "/api/v1/projects/" + fmOwner + "/testcases/" + s.caseID + "/hide", body: `{}`}); status != http.StatusOK {
		t.Fatalf("hide own case: %d %s", status, raw)
	}
	if status, raw := fireForeign(t, e, fmRow{method: "GET",
		path: "/api/v1/projects/" + fmVictim + "/testcases/" + s.caseID}); status != http.StatusNotFound {
		t.Errorf("hidden case GET from foreign project = %d, want 404: %s", status, truncateFor(raw, 160))
	}

	// Deleted (from B): the id must be dead for both projects.
	if status, raw := fireForeign(t, e, fmRow{method: "DELETE",
		path: "/api/v1/projects/" + fmOwner + "/filters/" + s.filter}); status != http.StatusOK && status != http.StatusNoContent {
		t.Fatalf("delete own filter: %d %s", status, raw)
	}
	for scope, path := range map[string]string{
		"foreign": "/api/v1/projects/" + fmVictim + "/filters/" + s.filter,
		"own":     "/api/v1/projects/" + fmOwner + "/filters/" + s.filter,
	} {
		if status, raw := fireForeign(t, e, fmRow{method: "GET", path: path}); status != http.StatusNotFound {
			t.Errorf("deleted filter GET from %s project = %d, want 404: %s", scope, status, truncateFor(raw, 160))
		}
	}
}

// assertForeignMatrixDNSFreeURLs pins the DNS-free matrix law (openspec
// fix-test-mechanics-batch-6): every remote-import and schedule probe
// body in foreignMatrixRows must carry a literal IP host (zero public
// DNS) that passes netguard.Guard.CheckHost as a non-private destination
// (RFC 5737 documentation IP such as 198.51.100.1).
func assertForeignMatrixDNSFreeURLs(t *testing.T, bodies map[string]string) {
	t.Helper()
	guard := netguard.New(netguard.Options{})
	checked := 0
	for route, raw := range bodies {
		if !strings.Contains(route, "/remote-import") && !strings.Contains(route, "/schedules") {
			continue
		}
		if strings.TrimSpace(raw) == "" {
			continue
		}
		var doc struct {
			URL    string `json:"url"`
			Action *struct {
				URL string `json:"url"`
			} `json:"action"`
		}
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			t.Fatalf("foreignMatrixRows[%q]: invalid JSON body: %v", route, err)
		}
		rawURL := doc.URL
		if rawURL == "" && doc.Action != nil {
			rawURL = doc.Action.URL
		}
		if rawURL == "" {
			continue
		}
		u, err := url.Parse(rawURL)
		if err != nil || u.Host == "" {
			t.Fatalf("foreignMatrixRows[%q]: invalid probe URL %q: %v", route, rawURL, err)
		}
		if net.ParseIP(u.Hostname()) == nil {
			t.Fatalf("foreignMatrixRows[%q]: probe URL %q uses a DNS hostname; use a literal RFC 5737 IP (e.g. 198.51.100.1) so matrices never touch public DNS", route, rawURL)
		}
		if err := guard.CheckHost(t.Context(), u.Host); err != nil {
			t.Fatalf("foreignMatrixRows[%q]: parameterized probe URL %q refused by netguard (%v); use a non-private RFC 5737 IP literal (e.g. 198.51.100.1)", route, rawURL, err)
		}
		checked++
	}
	if checked < 2 {
		t.Fatalf("anti-vacuous floor: expected >= 2 DNS-free URL probe bodies in foreignMatrixRows, checked %d", checked)
	}
}
