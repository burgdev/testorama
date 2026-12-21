// it_security_sweep_internal_test.go — the systemic security sweeps
// (openspec change add-security-invariants, layers 1+2), table-driven
// off the drift tests' MUX TABLE (routes_mux_drift_test.go's
// muxPatterns walk — the SAME driver, reused): every route the server
// actually mounts, not just the documented OpenAPI table.
//
// LAYER 1 — foreign-project isolation sweep: for every mux route
// carrying a {project} path or a derived ref, a sweep-a-scoped
// principal gets a BYTE-IDENTICAL storage-miss 404 (or 401 pre-auth)
// against sweep-b resources — never data, never a distinguishable
// 400/500. Byte-identity is the strong form: the foreign answer must
// equal the nonexistent-id answer modulo the request's own echoed
// tokens, so classification-order oracles and validation-order leaks
// cannot hide behind "it's still a 404".
//
// LAYER 2 — standing-filter visibility sweep (read AND write planes):
// the same driver for the boundary — out-of-boundary rows are
// invisible on reads AND unreachable on writes (transitions, links,
// scopes, pattern overrides, resolution policies, mutes, export
// downloads, and the StandingResolver's kindkey/PAT lane).
//
// The sweeps cannot silently shrink: routes enter via the mux walk,
// and any parameterized route the seed bundle cannot resolve fails the
// completeness assertion. Per-finding regressions live in their own
// it_*_test.go files; these two sweeps are the CLASS-level net that
// would have caught each finding at introduction.
package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/jsdetector"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/netguard"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

const sweepAdminToken = "tor_sweep_admin_token_0123456789abcdef"

// sweepEnv is a fully-booted server (production registration path) plus
// the raw-HTTP helpers the sweeps need.
type sweepEnv struct {
	ts     *httptest.Server
	dbh    *db.DB
	store  storage.Storage // the fs store behind the server (GC legs walk it)
	t      *testing.T
	client *http.Client
	srv    *Server // the live server (fix-b4-musts: login-plane seams the tests reach)
}

// bootSweepEnv boots the full server on a scratch sqlite+fs with the
// pre-auth IP cap off and generous per-key caps (the sweeps fire the
// whole route table several times from one client).
func bootSweepEnv(t *testing.T, cfgMutate func(*config.Config)) *sweepEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := openEnvDB(t, ctx, filepath.Join(dir, "sweep.db"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "sweep.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		AuthMode:           config.AuthKeys,
		AdminToken:         sweepAdminToken,
		KeyPepper:          "sweep-pepper",
		RateReadPerMin:     100000,
		RateIngestPerMin:   100000,
		Limits: config.Limits{
			MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10,
		},
	}
	if cfgMutate != nil {
		cfgMutate(cfg)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true, DiskCapRatio: cfg.DiskCapRatio,
		Disk: ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := NewWithOptions(cfg, d, st, svc, nil, Options{IPRatePerMin: -1})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
		_ = d.Close()
	})
	e := &sweepEnv{ts: ts, dbh: d, store: st, t: t, client: ts.Client(), srv: srv}
	// FIRST-USER BOOTSTRAP ABSORBER (add-rbac-model): every empty install
	// forces its first API-created user to instance_admin + org owner —
	// create that user HERE so each test's fixtures behave as requested
	// (the bootBattEnv org-B cast moves its row deliberately). Skipped in
	// auth mode none: the login plane is absent there (503), no user can
	// be created, and the bootstrap can never bite.
	if status, body := e.admin("POST", "/api/v1/admin/users", map[string]any{
		"login": "sweep.installer", "password": "password-one"}); status != http.StatusCreated && status != http.StatusServiceUnavailable {
		t.Fatalf("sweep bootstrap absorber: %d %v", status, body)
	}
	return e
}

// raw issues a request and returns status + the raw wire body + method
// (byte-identity needs exact bytes; JSON parsing loses them).
func (e *sweepEnv) raw(method, path, token, body string, hdr map[string]string) (int, string) {
	e.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, e.ts.URL+path, rd)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// call is the JSON-parsed variant (seeding paths).
func (e *sweepEnv) call(method, path, token string, body any) (int, map[string]any) {
	e.t.Helper()
	rd := io.Reader(nil)
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, e.ts.URL+path, rd)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	var parsed map[string]any
	_ = json.Unmarshal(raw, &parsed)
	return resp.StatusCode, parsed
}

func (e *sweepEnv) admin(method, path string, body any) (int, map[string]any) {
	return e.call(method, path, sweepAdminToken, body)
}

// sweepMuxPatterns walks the production registration path and returns
// every mounted pattern (the drift-test driver, reused — the sweep
// layer owns this copy so the drift file stays single-purpose).
func sweepMuxPatterns(t *testing.T) []string {
	t.Helper()
	s := &Server{log: slog.Default(), mux: http.NewServeMux()}
	s.routes()
	pats := muxPatterns(t, s.mux)
	if len(pats) < 250 {
		t.Fatalf("mux walk collected %d patterns — broken", len(pats))
	}
	return pats
}

// --- the foreign resource bundle ---------------------------------------------------

// sweepSeeds is every id-kind the route table's params need, all owned
// by sweepB (the victim project) and carrying SWBM leak markers.
type sweepSeeds struct {
	run, result, caseID        string
	filter, dash, defect, mute string
	schedule, req, source      string
	filterGroup, comment       string
	configVar, metricName      string
	labelKind, settingsKey     string
	user, attHash, scopeID     string
	runArtifact                string // a run-level global (add-run-artifacts)
	suggestion, trackerName    string
	fingerprint                string // a fingerprint claim on s.defect (the /defects/{id}/fingerprints/{fingerprint} route; fix-server-battery-bound R2)
	remoteImport, tusUpload    string // fabricated (shape-only class)
	exportJob                  string // a REAL async export under sweepB
	uploadBatch                string // a REAL upload batch under sweepB
	milestone                  string // a milestone entity (add-analytics-foundations)
	detector                   string // a project-tier JS detector (add-js-detector-runtime task 9; the /detectors/{id} family)
	markers                    []string
}

const (
	sweepA     = "sweep-a"     // the caller's project
	sweepB     = "sweep-b"     // the victim project (every seeded id)
	sweepGhost = "sweep-ghost" // never exists (the project-class control)
)

func (e *sweepEnv) mark(s *sweepSeeds, name string) string {
	s.markers = append(s.markers, name)
	return name
}

// seedForeignBundle creates the full id inventory under sweepB through
// the public API + surgical SQL (mirrors the server_test fmSeeds
// bundle, self-contained for the package-server sweep).
// seedForeignBundle creates the full id inventory under ONE project,
// id-prefixed and marker-tagged by the arguments (seed it twice —
// sweep-b for the foreign probes, sweep-a for the own-project control
// legs; review fix 7).
func (e *sweepEnv) seedForeignBundle(t *testing.T, project, marker, idp string) *sweepSeeds {
	t.Helper()
	s := &sweepSeeds{}
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed [%s]: %v", truncateForSweep(q, 60), err)
		}
	}

	// A finished run with one result + case + property (SQL — the read
	// plane is what isolation governs; the API upload lane has its own ITs).
	// Timestamps are RECENT (add-rbac-model): epoch-stamped fixture rows
	// (created_at=1000, i.e. 56 years old) are the retention/quota
	// ladder's first victims — under full-suite disk pressure the boot
	// quota pass ate them mid-seed (the FK race the bisect chased).
	seedNow := time.Now().UnixMilli()
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'failed', ?, ?, 1, 1)`, idp+"run-1", project, marker+"-run-ref", seedNow, seedNow)
	must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', 'swbm', 'file')`, idp+"run-1")
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, ?)`, idp+"case-1", project, idp+"sk", marker+"-case", marker+"-case", idp+"run-1", seedNow)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'failed', ?, ?, ?)`, idp+"res-1", idp+"run-1", project, idp+"case-1", marker+"-result", marker+"-result", seedNow)
	s.run, s.result, s.caseID = idp+"run-1", idp+"res-1", idp+"case-1"

	// API-created inventory (markers in every title/name).
	pbase := "/api/v1/projects/" + project
	nm := strings.ReplaceAll(idp, "-", "_") // [a-z0-9_]-safe name space
	create := func(method, path string, payload any, want int) map[string]any {
		status, body := e.admin(method, path, payload)
		if status != want {
			t.Fatalf("seed %s %s: %d %v", method, path, status, body)
		}
		return body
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
	fname := e.mark(s, marker+"-filter")
	s.filter = idOf(create("POST", pbase+"/filters",
		map[string]any{"name": fname, "filter": "status==failed"}, http.StatusCreated))
	// Run-level global (add-run-artifacts): one error row on the seeded
	// run — the artifacts routes' {id} seed.
	gname := e.mark(s, marker+"-global")
	ga := create("POST", pbase+"/testruns/"+s.run+"/artifacts",
		map[string]any{"kind": "error", "message": gname}, http.StatusCreated)
	s.runArtifact = idOf(ga)
	dname := e.mark(s, marker+"-dash")
	s.dash = idOf(create("POST", pbase+"/dashboards",
		map[string]any{"name": dname, "scope": "project", "doc": map[string]any{"version": 1, "widgets": []any{}}}, http.StatusCreated))
	dtname := e.mark(s, marker+"-defect")
	s.defect = idOf(create("POST", pbase+"/defects",
		map[string]any{"title": dtname, "category": "test"}, http.StatusCreated))
	mreason := e.mark(s, marker+"-mute")
	muteResp := create("POST", pbase+"/mutes",
		map[string]any{"reason": mreason, "caseId": s.caseID}, http.StatusCreated)
	if muteList, ok := muteResp["data"].([]any); ok && len(muteList) > 0 {
		s.mute, _ = muteList[0].(map[string]any)["id"].(string)
	}
	scname := e.mark(s, marker+"-sched")
	s.schedule = idOf(create("POST", pbase+"/schedules",
		map[string]any{"name": scname, "every": "1h", "action": map[string]any{"type": "import", "url": "http://127.0.0.1:1/x"}}, http.StatusCreated))
	rqkey := e.mark(s, marker+"-req")
	s.req = idOf(create("POST", pbase+"/requirements",
		map[string]any{"key": rqkey, "title": rqkey}, http.StatusCreated))
	srcname := e.mark(s, marker+"-source")
	s.source = idOf(create("POST", pbase+"/requirements/sources",
		map[string]any{"name": srcname, "keyPattern": marker + "-"}, http.StatusCreated))
	fgname := e.mark(s, marker+"-fgroup")
	s.filterGroup = idOf(create("POST", pbase+"/settings/filter-groups",
		map[string]any{"name": fgname}, http.StatusCreated))
	cbody := e.mark(s, marker+"-comment")
	cb := create("POST", pbase+"/testcases/"+s.caseID+"/comments",
		map[string]any{"body": cbody, "attachments": []any{
			map[string]any{"name": "swbm.png", "mime": "image/png",
				"data": base64.StdEncoding.EncodeToString([]byte(marker + "-ATT"))},
		}}, http.StatusCreated)
	s.comment = idOf(cb)
	if atts, ok := cb["data"].(map[string]any)["attachments"].([]any); ok && len(atts) > 0 {
		s.attHash, _ = atts[0].(map[string]any)["hash"].(string)
	}
	if s.attHash == "" {
		t.Fatalf("seed comment attachment carries no hash: %v", cb)
	}
	// Defect scope (SQL — the route answers 204 and gives no id).
	create("POST", pbase+"/defects/"+s.defect+"/scopes",
		map[string]any{"type": "label", "value": marker + "=scope"}, http.StatusNoContent)
	if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
		`SELECT id FROM defect_scopes WHERE defect_id = ? LIMIT 1`), s.defect).Scan(&s.scopeID); err != nil {
		t.Fatalf("seed defect scope: %v", err)
	}
	s.configVar = nm + "var"
	create("PUT", pbase+"/config/vars",
		map[string]any{"vars": []any{map[string]any{"name": nm + "var", "value": marker + "-VALUE"}}}, http.StatusOK)
	s.metricName = nm + "metric" // shape-only (fabricated, like fmSeeds)
	s.labelKind = nm + "kind"
	create("PUT", pbase+"/settings/label-kinds/"+nm+"kind",
		map[string]any{"displayName": marker + " Kind"}, http.StatusOK)
	// A milestone entity (add-analytics-foundations §1): the /milestones
	// {id} family's seed, created through the route it probes.
	mstname := e.mark(s, marker+"-mst")
	s.milestone = idOf(create("POST", pbase+"/milestones",
		map[string]any{"name": mstname}, http.StatusCreated))
	s.settingsKey = nm + "settings_key"
	create("PUT", pbase+"/settings",
		map[string]any{"values": map[string]any{nm + "settings_key": marker + "-SET"}}, http.StatusOK)
	s.user = e.createUser(t, idp+"user", false)

	// Triage suggestion (SQL — the async consumer needs the API upload
	// lane's outbox events; TestVisibilityTriagePlaneIT seeds the same
	// row directly).
	s.suggestion = idp + "sg-1"
	must(`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, case_id, result_id, category, state, occurrences, first_seen_at, last_seen_at, updated_at)
		VALUES (?, ?, 'fingerprint', ?, ?, ?, 'product', 'open', 1, 1, 1, 1)`,
		s.suggestion, project, idp+"fp", s.caseID, s.result)

	// A fingerprint claim on the seeded defect (SQL — the registry's
	// writers are the confirm and merge paths): the {fingerprint} seed of
	// DELETE /defects/{id}/fingerprints/{fingerprint}, which had none
	// (fix-server-battery-bound R2: the sweep reported "no seed for
	// {fingerprint}" and the route was never probed for isolation).
	s.fingerprint = idp + "fp-claim"
	var fpOrg string
	if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(`SELECT org_id FROM projects WHERE id = ?`), project).Scan(&fpOrg); err != nil {
		t.Fatalf("seed fingerprint claim org: %v", err)
	}
	must(`INSERT INTO defect_fingerprint_aliases (project_id, fp_type, fingerprint, defect_id, org_id, source, created_by, created_at)
		VALUES (?, 'top', ?, ?, ?, 'attach', 'seed', ?)`, project, s.fingerprint, s.defect, fpOrg, seedNow)

	// A project-tier JS detector under the project (openspec add-js-
	// detector-runtime task 9): the {id} seed for the /detectors/{id}
	// family, surgical SQL like the suggestion above (the authoring API
	// is gated by the runtime switch — OFF in these envs). Its active
	// generation rides the trail so a wired registry's read finds a real
	// shape; the marker is the slug/name a leak would surface.
	detname := e.mark(s, marker+"-detector")
	s.detector = model.NewID(jsdetector.IDPrefix)
	var detOrg string
	if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(`SELECT org_id FROM projects WHERE id = ?`), project).Scan(&detOrg); err != nil {
		t.Fatalf("seed js detector org: %v", err)
	}
	must(`INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, name, description, config_schema, created_by, created_at, updated_at)
		VALUES (?, ?, 'project', ?, ?, ?, '', '{}', 'seed', ?, ?)`, s.detector, detOrg, project, "sw-detector", detname, seedNow, seedNow)
	must(`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, state, created_by, created_at, activated_at, activated_by, acl_recheck_json)
		VALUES (?, ?, ?, 'function key(r) { return r.name; }', ?, 'active', 'seed', ?, ?, 'seed', '{}')`,
		model.NewID(jsdetector.GenerationPrefix), detOrg, s.detector, strings.Repeat("a", 64), seedNow, seedNow)

	// A global tracker the project routes reference by name.
	if status, body := e.admin("PUT", "/api/v1/config/trackers", map[string]any{"trackers": []any{
		map[string]any{"name": idp + "tracker", "type": "github", "base_url": "http://127.0.0.1:1", "repo": "sw/sw"},
	}}); status != http.StatusOK {
		t.Fatalf("seed tracker: %d %v", status, body)
	}
	s.trackerName = idp + "tracker"

	// A REAL upload batch under sweepB (SQL row — the middleware's
	// ResolveUploadProject reads this table for GET /uploads/{id}).
	s.uploadBatch = idp + "ub-1"
	must(`INSERT INTO upload_batches (id, project_id, testrun_id, live, created_at)
		VALUES (?, ?, '', 0, ?)`, s.uploadBatch, project, seedNow)

	// A REAL async export job under sweepB (admin requests the CSV; the
	// row lands synchronously enough to poll).
	s.exportJob = e.createProjectExport(t, project, marker)

	// Fabricated ids: valid shape, owned by nobody (shape-only class —
	// they 404 for ANY project, pinning the route's 404 shape).
	s.remoteImport = idp + "jm-nonexistent"
	s.tusUpload = idp + "tus-nonexistent"
	return s
}

// createProjectExport forces an async CSV export under ONE project by
// seeding three runs and asking for the CSV with the env's tiny
// ExportCapRows (bootSweepEnv callers set it).
func (e *sweepEnv) createProjectExport(t *testing.T, project, marker string) string {
	t.Helper()
	for _, id := range []string{marker + "-e1", marker + "-e2", marker + "-e3"} {
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
			`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
			 VALUES (?, ?, ?, 'finished', 'failed', ?, ?, 1, 1)`), id, project, "ref-"+id, time.Now().UnixMilli(), time.Now().UnixMilli()); err != nil {
			t.Fatalf("seed export run: %v", err)
		}
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		status, body := e.admin("GET", "/api/v1/projects/"+project+"/testruns?format=csv&limit=50", nil)
		if status == http.StatusAccepted {
			if d, ok := body["data"].(map[string]any); ok {
				if job, ok := d["job"].(string); ok && job != "" {
					return job
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("foreign export job never created (status %d): %v", status, body)
		}
		time.Sleep(150 * time.Millisecond)
	}
}

// createUser + role + login through the admin API (the package-server
// copy of the server_test helpers).
func (e *sweepEnv) createUser(t *testing.T, login string, isAdmin bool) string {
	t.Helper()
	status, body := e.admin("POST", "/api/v1/admin/users", map[string]any{
		"login": login, "password": "password-one", "display_name": login, "is_admin": isAdmin})
	if status != http.StatusCreated {
		t.Fatalf("create user %s: %d %v", login, status, body)
	}
	id, _ := body["data"].(map[string]any)["id"].(string)
	return id
}

func (e *sweepEnv) setRole(t *testing.T, path, role, standing string) {
	t.Helper()
	status, body := e.admin("PUT", path, map[string]any{"role": role, "standing_filter": standing})
	if status != http.StatusOK {
		t.Fatalf("set role %s: %d %v", path, status, body)
	}
}

func (e *sweepEnv) login(t *testing.T, login string) string {
	t.Helper()
	status, body := e.call("POST", "/api/v1/auth/login", "", map[string]any{
		"login": login, "password": "password-one", "session_name": "sweep"})
	if status != http.StatusOK {
		t.Fatalf("login %s: %d %v", login, status, body)
	}
	tok, _ := body["token"].(string)
	if tok == "" {
		t.Fatalf("login %s: no token", login)
	}
	return tok
}

func truncateForSweep(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// --- the route expansion -----------------------------------------------------------

// sweepParamSeeds maps every param name the mux table carries to
// (foreign value, miss value). The miss values mirror the foreign
// shapes ("sw-miss-*") so byte-identity modulo ids is exact.
func sweepParamSeeds(s *sweepSeeds) map[string][2]string {
	return map[string][2]string{
		"testRun":     {s.run, "run-sw-miss"},
		"result":      {s.result, "res-sw-miss"},
		"case":        {s.caseID, "case-sw-miss"},
		"user":        {s.user, "usr-sw-miss"},
		"kind":        {s.labelKind, "sw-miss-kind"},
		"key":         {s.settingsKey, "sw-miss-key"},
		"hash":        {s.attHash, "ab" + strings.Repeat("0", 60) + "cd"},
		"sid":         {s.scopeID, "sc-sw-miss"},
		"fingerprint": {s.fingerprint, "fp-sw-miss"},
		"defect":      {s.defect, "dfc-sw-miss"},        // the /results/{result}/defects/{defect} detach route
		"id":          {"id-sw-miss-own", "id-sw-miss"}, // resolved per-suffix below
		"name":        {"name-sw-miss", "name-sw-miss"}, // resolved per-suffix below
	}
}

// sweepIDOwner resolves the ambiguous {id} param by route suffix (the
// tail after /api/v1/projects/{project}).
func sweepIDOwnerTable(s *sweepSeeds) map[string]string {
	return map[string]string{
		"/defects/{id}":                               s.defect,
		"/defects/{id}/occurrences":                   s.defect, // S0 defect views
		"/defects/{id}/timeline":                      s.defect,
		"/defects/{id}/activity":                      s.defect,
		"/defects/{id}/compare":                       s.defect,
		"/defects/{id}/merge":                         s.defect,
		"/dashboards/{id}":                            s.dash,
		"/filters/{id}":                               s.filter,
		"/mutes/{id}":                                 s.mute,
		"/requirements/sources/{id}":                  s.source,
		"/requirements/{id}":                          s.req,
		"/milestones/{id}":                            s.milestone, // add-analytics-foundations
		"/milestones/{id}/merge":                      s.milestone,
		"/milestones/{id}/cases":                      s.milestone,
		"/schedules/{id}":                             s.schedule,
		"/settings/filter-groups/{id}":                s.filterGroup,
		"/testcases/{case}/comments/{id}":             s.comment,
		"/remote-import/{id}":                         s.remoteImport,
		"/testruns/{testRun}/remote-import/{id}":      s.remoteImport,
		"/testruns/{testRun}/attachments/upload/{id}": s.tusUpload,
		"/testruns/{testRun}/artifacts/{id}":          s.runArtifact,
		"/triage/queue/{id}":                          s.suggestion,
		// the JS detector family (openspec add-js-detector-runtime task 9):
		// exact suffix keys (the sweep resolves per suffix, not by prefix)
		"/detectors/{id}":          s.detector,
		"/detectors/{id}/drafts":   s.detector,
		"/detectors/{id}/preview":  s.detector,
		"/detectors/{id}/activate": s.detector,
	}
}

func sweepNameOwnerTable(s *sweepSeeds) map[string]string {
	return map[string]string{
		"/config/vars/{name}":   s.configVar,
		"/metrics/{name}/chart": s.metricName,
		"/trackers/{name}/jobs": s.trackerName,
	}
}

// expandSweepPath substitutes {param} placeholders with the chosen
// bundle (foreign or miss).
func expandSweepPath(t *testing.T, pattern string, s *sweepSeeds, byName map[string][2]string, idOwner map[string]string, nameOwner map[string]string, foreign bool) string {
	t.Helper()
	out := pattern
	for _, param := range pathParamsSweep(pattern) {
		if param == "project" {
			continue // substituted by the caller (sweep-a / sweep-b / ghost)
		}
		val := ""
		if pair, ok := byName[param]; ok {
			if foreign {
				val = pair[0]
			} else {
				val = pair[1]
			}
		}
		if val == "" && param == "id" {
			v := idOwner[suffixKeySweep(pattern)]
			if foreign {
				val = v
			} else {
				val = "id-sw-miss"
			}
		}
		if val == "" && param == "name" {
			v := nameOwner[suffixKeySweep(pattern)]
			if foreign {
				val = v
			} else {
				val = "name-sw-miss"
			}
		}
		if val == "" {
			t.Errorf("sweep incomplete: no seed for {%s} in %s — grow sweepSeeds", param, pattern)
			val = "sw-unresolved"
		}
		out = strings.ReplaceAll(out, "{"+param+"}", val)
	}
	return out
}

func pathParamsSweep(pattern string) []string {
	var out []string
	for _, seg := range strings.Split(pattern, "/") {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") && !strings.HasSuffix(seg, "...}") {
			out = append(out, seg[1:len(seg)-1])
		}
	}
	return out
}

// suffixKeySweep strips the method and the /api/v1/projects/{project}
// prefix so per-suffix id ownership tables can key on the stable tail.
func suffixKeySweep(pattern string) string {
	path := pattern
	if i := strings.IndexByte(path, ' '); i >= 0 {
		method := path[:i]
		path = path[i+1:]
		_ = method
	}
	const prefix = "/api/v1/projects/{project}"
	if strings.HasPrefix(path, prefix) {
		return path[len(prefix):]
	}
	return path
}

// sweepBodies: bodies the handlers need to get PAST validation and
// reach the ownership check (method+suffix keyed; mirrors the proven
// foreign-matrix table).
func sweepBodies(s *sweepSeeds) map[string]string {
	return map[string]string{
		"POST /testruns/{testRun}/results":                 `{"name":"sw-probe","status":"passed","start":1,"stop":2}`,
		"POST /testruns/{testRun}/artifacts":               `{"kind":"error","message":"sw-probe"}`,
		"POST /testruns/{testRun}/finish":                  `{"finish_reason":"explicit"}`,
		"POST /testruns/{testRun}/uploads":                 `{"name":"sw-probe","status":"passed","start":1,"stop":2}`,
		"POST /defects/{id}/transition":                    `{"to":"known"}`,
		"POST /defects/{id}/merge":                         `{"into":"sw-merge-target"}`, // S0 atomic merge
		"PATCH /defects/{id}":                              `{"title":"sw-patch"}`,       // S0 inline edit
		"POST /defects/{id}/issues":                        `{"tracker":"` + s.trackerName + `"}`,
		"POST /defects/{id}/links":                         `{"caseIds":["` + s.caseID + `"]}`,
		"DELETE /defects/{id}/links/{case}":                "",
		"POST /defects/{id}/scopes":                        `{"type":"label","value":"sw=1"}`,
		"PUT /defects/{id}/pattern":                        `{"message":"sw pattern"}`,
		"PUT /defects/{id}/resolution-policy":              `{"policy":"noop"}`,
		"PUT /filters/{id}":                                `{"name":"sw-put"}`,
		"PUT /dashboards/{id}":                             `{"name":"sw-put","doc":{"version":1,"widgets":[]}}`,
		"PUT /schedules/{id}":                              `{"name":"sw-put","action":{"type":"import","url":"http://198.51.100.1/x"}}`,
		"PUT /metrics/{name}/chart":                        `{"query":{},"option":{}}`,
		"PUT /settings/label-kinds/{kind}":                 `{"displayName":"SW"}`,
		"PUT /settings/label-kinds/{kind}/type":            `{"type":"text"}`,
		"POST /milestones":                                 `{"name":"sw-probe-mst"}`,
		"PATCH /milestones/{id}":                           `{"description":"sw-patch"}`,
		"POST /milestones/{id}/merge":                      `{"into":"sw-merge-target"}`,
		"POST /testruns/{testRun}/milestone":               `{"milestoneId":""}`,
		"POST /milestones/re-derive/preview":               "",
		"POST /milestones/re-derive":                       `{"limit":10}`,
		"POST /property-keys/scan":                         "",
		"PUT /property-keys/{key}/type":                    `{"type":"text"}`,
		"PATCH /settings/filter-groups/{id}":               `{"name":"sw-patch"}`,
		"PATCH /requirements/{id}":                         `{"title":"sw-patch"}`,
		"PATCH /requirements/sources/{id}":                 `{"name":"sw-patch"}`,
		"PATCH /testcases/{case}/comments/{id}":            `{"body":"sw-patch"}`,
		"PUT /testcases/{case}/members/{user}":             `{"role":"watcher"}`,
		"POST /testcases/{case}/comments":                  `{"body":"sw-probe"}`,
		"POST /requirements/{id}/links":                    `{"caseIds":["` + s.caseID + `"]}`,
		"POST /requirements/sources/{id}/hide":             "",
		"POST /requirements/sources/{id}/unhide":           "",
		"POST /testruns/{testRun}/remote-import":           `{"url":"http://198.51.100.1/nowhere"}`,
		"POST /testruns/{testRun}/remote-import/snapshot":  "{}",
		"POST /testruns/{testRun}/hide":                    "{}",
		"POST /testruns/{testRun}/unhide":                  "{}",
		"POST /testruns/{testRun}/pin":                     "{}",
		"POST /testruns/{testRun}/unpin":                   "{}",
		"POST /testruns/{testRun}/close":                   "{}",
		"POST /testruns/{testRun}/results/{result}/hide":   "{}",
		"POST /testruns/{testRun}/results/{result}/unhide": "{}",
		"POST /testcases/{case}/hide":                      "{}",
		"POST /testcases/{case}/unhide":                    "{}",
		"POST /defects":                                    `{"title":"sw-probe"}`,
		"POST /defects/bulk":                               `{"defects":[{"title":"sw-probe"}]}`,
		"POST /filters":                                    `{"name":"sw-probe","filter":"status==failed"}`,
		"POST /mutes":                                      `{"reason":"sw-probe","caseId":"` + s.caseID + `"}`,
		"POST /schedules":                                  `{"name":"sw-probe","every":"1h","action":{"type":"import","url":"http://127.0.0.1:1/x"}}`,
		"POST /requirements":                               `{"key":"sw-probe","title":"sw-probe"}`,
		"POST /requirements/sources":                       `{"name":"sw-probe","keyPattern":"SW-"}`,
		"POST /dashboards":                                 `{"name":"sw-probe","scope":"project","doc":{"version":1,"widgets":[]}}`,
		"POST /dashboards/data":                            `{"widgets":[]}`,
		"POST /settings/filter-groups":                     `{"name":"sw-probe"}`,
		"POST /settings/import":                            `{"values":{}}`,
		"POST /snapshot/import":                            `{"kind":"testorama.snapshot","schema_version":1,"project":"sw-probe","created_at":1,"sections":{}}`,
		// Non-parameterized project-enqueue probes use loopback 127.0.0.1:1
		// (matching POST /schedules above) so TestRBACRouteTableRoleColumns
		// fails synchronously at checkImportDestination (400 ssrf-refused:private-ip)
		// with zero DNS and zero enqueued jobs/outbound TCP dials
		// (openspec fix-test-mechanics-batch-6).
		"POST /remote-import":             `{"url":"http://127.0.0.1:1/nowhere"}`,
		"POST /testruns":                  `{"external_ref":"sw-probe"}`,
		"POST /uploads":                   "",
		"POST /config/vars":               `{"vars":[]}`,
		"PUT /settings":                   `{"values":{}}`,
		"PUT /repo":                       `{"url":"https://git.example.com/team/tool","provider":"gitlab"}`,
		"PUT /report/settings":            `{"mode":"embedded"}`,
		"PUT /requirements/config":        `{}`,
		"PUT /metrics/settings":           `{}`,
		"PUT /gates":                      `{"gates":[]}`,
		"DELETE /gates":                   "",
		"POST /triage/queue/bulk":         `{"ids":[],"action":"confirm"}`,
		"POST /triage/queue/{id}/confirm": "",
		"POST /triage/queue/{id}/dismiss": "",
		// the lifecycle verbs (fix-suggestion-lifecycle): the row's PATCH,
		// the reopen, and the registry's remove (the split)
		"PATCH /triage/queue/{id}":                        `{"title":"sw-probe"}`,
		"POST /triage/queue/{id}/reopen":                  "",
		"DELETE /defects/{id}/fingerprints/{fingerprint}": "",
	}
}

// assertSweepBodiesDNSFreeURLs pins the two-class DNS-free probe law on
// sweepBodies (openspec fix-test-mechanics-batch-6): every remote-import
// and schedule probe body must carry a literal IP host (zero public DNS);
// parameterized ownership probes (PUT /schedules/{id},
// POST /testruns/{testRun}/remote-import) must carry a non-private RFC 5737
// IP admitted by netguard.Guard.CheckHost, while non-parameterized
// project-enqueue probes (POST /remote-import, POST /schedules) must carry
// a private loopback literal synchronously refused as KindPrivateIP so
// authorized RBAC legs never enqueue live outbound TCP fetches.
func assertSweepBodiesDNSFreeURLs(t *testing.T, bodies map[string]string) {
	t.Helper()
	guard := netguard.New(netguard.Options{})
	nonPrivate, privateRefused := 0, 0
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
			t.Fatalf("sweepBodies[%q]: invalid JSON body: %v", route, err)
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
			t.Fatalf("sweepBodies[%q]: invalid probe URL %q: %v", route, rawURL, err)
		}
		if net.ParseIP(u.Hostname()) == nil {
			t.Fatalf("sweepBodies[%q]: probe URL %q uses a DNS hostname; use a literal IP so matrices never touch public DNS", route, rawURL)
		}
		err = guard.CheckHost(t.Context(), u.Host)
		if strings.Contains(route, "{") {
			if err != nil {
				t.Fatalf("sweepBodies[%q]: parameterized ownership probe URL %q refused by netguard (%v); use a non-private RFC 5737 IP literal (e.g. 198.51.100.1)", route, rawURL, err)
			}
			nonPrivate++
		} else {
			kind, ok := netguard.RefusedKind(err)
			if !ok || kind != netguard.KindPrivateIP {
				t.Fatalf("sweepBodies[%q]: project-enqueue probe URL %q must be refused as %s (got err=%v); use loopback 127.0.0.1:1 so authorized RBAC legs never enqueue outbound fetches", route, rawURL, netguard.KindPrivateIP, err)
			}
			privateRefused++
		}
	}
	if nonPrivate < 2 || privateRefused < 2 {
		t.Fatalf("anti-vacuous floor: sweepBodies URL guard checked nonPrivate=%d (want >=2), privateRefused=%d (want >=2)", nonPrivate, privateRefused)
	}
}

func TestSweepBodiesProbeURLsAreDNSFree(t *testing.T) {
	t.Parallel()
	assertSweepBodiesDNSFreeURLs(t, sweepBodies(&sweepSeeds{caseID: "case-sw-guard", trackerName: "sw-guard-tracker"}))
}

var sweepTusHdr = map[string]string{
	"Tus-Resumable": "1.0.0", "Upload-Length": "5",
	"Upload-Offset": "0", "Content-Type": "application/offset+octet-stream",
	"Upload-Metadata": "filename " + base64.StdEncoding.EncodeToString([]byte("sw.bin")),
}

// sweepQueries: query strings some handlers validate before ownership.
var sweepQueries = map[string]string{
	"GET /testruns/{testRun}/results/tree": "?group_by=suite",
	"GET /testcases/{case}/prefill":        "?template=stub",
	"GET /testruns":                        "?limit=5",
	"GET /testcases":                       "?limit=5",
	"GET /defects":                         "?state=all&limit=5",
	"GET /results":                         "?limit=5",
}

// --- LAYER 1: the foreign-project isolation sweep ----------------------------------

// sweepSkipPatterns: mounted routes with no {project} path AND no
// derived ref (public/static/protocol planes — the sweep has nothing to
// pin there; the CSP/browser layer owns the shell surfaces).
var sweepSkipPatterns = map[string]bool{
	"GET /api/v1/health":             true,
	"GET /healthz":                   true,
	"GET /readyz":                    true,
	"GET /metrics":                   true,
	"GET /":                          true,
	"GET /{$}":                       true,
	"GET /mcp":                       true,
	"HEAD /mcp":                      true,
	"POST /mcp":                      true,
	"DELETE /mcp":                    true,
	"GET /api/v1/auth/oidc/callback": true,
	"GET /api/v1/auth/oidc/login":    true,
	"GET /api/v1/auth/oidc/status":   true,
	"POST /api/v1/auth/oidc/session": true,
	"POST /api/v1/auth/login":        true, // public by design (probed pre-auth below)
	"POST /api/v1/auth/logout":       true, // KindSelf-adjacent; 401-only leg
	"GET /api/v1/status":             true,
	"GET /api/v1/analytics/active":   true,
	"POST /api/v1/analytics/event":   true,
}

// sweepCast builds the principal cast: viewer key + editor session +
// project-admin session, all scoped to sweepA ONLY, plus the no-token
// leg. The project-admin matters: its role wildcard is the shape the
// escalation families rode.
type sweepCast []struct {
	name  string
	token string
}

func (e *sweepEnv) buildCast(t *testing.T) sweepCast {
	t.Helper()
	// Viewer key: read:* on sweep-a.
	status, body := e.admin("POST", "/api/v1/admin/keys", map[string]any{
		"name": "sweep-viewer", "projects": []string{sweepA}, "scopes": []string{"read:*"}})
	if status != http.StatusCreated {
		t.Fatalf("mint viewer key: %d %v", status, body)
	}
	viewerTok, _ := body["token"].(string)
	// Editor session: editor role on sweep-a.
	edID := e.createUser(t, "sweep.editor", false)
	e.setRole(t, "/api/v1/admin/users/"+edID+"/roles/"+sweepA, "developer", "")
	edTok := e.login(t, "sweep.editor")
	// Project-admin session: the run-4 shape.
	paID := e.createUser(t, "sweep.padmin", false)
	e.setRole(t, "/api/v1/admin/users/"+paID+"/roles/"+sweepA, "admin", "")
	paTok := e.login(t, "sweep.padmin")
	return sweepCast{
		{"viewer-key(read:*)", viewerTok},
		{"editor-session", edTok},
		{"project-admin-session", paTok},
	}
}

// normIds normalizes every seeded id (foreign and miss) out of a body
// so byte-identity comparisons see shape, not the request's own tokens.
func normIds(body string, ids ...string) string {
	for _, id := range ids {
		if id != "" {
			body = strings.ReplaceAll(body, id, "<id>")
		}
	}
	return body
}

// refusalCorrRe matches the viewer auth demand's correlation id in a
// 401 body: ids.New()[:12] — the 5xx writer's 12-hex-char shape, lower
// case by hex encoding — under the body's snake_case key.
var refusalCorrRe = regexp.MustCompile(`"correlation_id":"[0-9a-f]{12}"`)

// normRefusalCorr normalizes the refusal's own per-request correlation
// id VALUE out of a viewer 401 body (fix-report-viewer-session-cookie
// design §3): the id is minted fresh per refusal from nothing in the
// request, so a foreign and a miss refusal differ in that byte by
// design — the sweep's byte-identity oracle (INV-1B) reads it as the
// refusal's bookkeeping token, the same class normIds strips for the
// request's own ids: shape is compared, tokens are not. Presence and
// shape of the field stay byte-compared: a leg that omits the id, or
// carries it under another key or another grammar, still splits.
func normRefusalCorr(body string) string {
	return refusalCorrRe.ReplaceAllString(body, `"correlation_id":"<corr>"`)
}

// TestSecuritySweepForeignProjectIsolation walks the ENTIRE mux table:
// every route with a {project} path or a derived ref answers a
// sweep-a principal's probe against sweep-b resources BYTE-IDENTICALLY
// to the same probe against nonexistent ids — never data (the SWBM
// markers), never a distinguishable 400/500, and 401 pre-auth.
func TestSecuritySweepForeignProjectIsolation(t *testing.T) {
	t.Parallel()
	e := bootSweepEnv(t, func(cfg *config.Config) { cfg.ExportCapRows = 2 })
	for _, p := range []string{sweepA, sweepB} {
		if status, body := e.admin("POST", "/api/v1/projects", map[string]any{"name": p}); status != http.StatusCreated {
			t.Fatalf("create %s: %d %v", p, status, body)
		}
	}
	s := e.seedForeignBundle(t, sweepB, "SWBM", "swbm-")
	// Own-project twins (review fix 7): the SAME bundle under sweep-a
	// powers the control legs — the admin's own-project GETs must answer
	// 200, proving the probe families reach real handlers and the
	// byte-identity above is isolation, not a dead route.
	a := e.seedForeignBundle(t, sweepA, "SWAM", "swam-")
	cast := e.buildCast(t)
	byName := sweepParamSeeds(s)
	idOwner := sweepIDOwnerTable(s)
	nameOwner := sweepNameOwnerTable(s)
	bodies := sweepBodies(s)
	assertSweepBodiesDNSFreeURLs(t, bodies)
	// THE SPACE-ICON ROUTE's probe bundle (fix-triage-followups, design
	// 3.2, S1): three spaces through the admin verbs, and the cast the
	// route's own class probes with — the three above plus a foreign-org
	// session (a user created through the API, then moved to the second
	// org by direct SQL: bootBattEnv's three acts) and the anonymous leg.
	// The derived and project classes keep their three principals; the
	// cross-org twin of those is TestOrgsCrossOrgRouteSweep's.
	icons := e.seedIconSpaces(t)
	iconCast := []iconPrincipal{
		{name: cast[0].name, token: cast[0].token, scoped: []string{sweepA}}, // the viewer key: read:* on sweep-a
		{name: cast[1].name, token: cast[1].token, member: true},             // the editor session: an org member
		{name: cast[2].name, token: cast[2].token, member: true},             // the project-admin session: an org member
		{name: "foreign-org-session", token: e.foreignOrgSession(t)},
		{name: "anonymous"},
	}

	// Every id that can appear in a body (for normalization) — both
	// bundles' ids plus the miss shapes.
	allIds := []string{s.run, s.result, s.caseID, s.filter, s.dash, s.defect,
		s.mute, s.schedule, s.req, s.source, s.filterGroup, s.comment, s.scopeID,
		s.user, s.attHash, s.trackerName, s.labelKind, s.settingsKey, s.configVar,
		s.remoteImport, s.tusUpload, s.uploadBatch, s.exportJob, s.milestone, s.detector, "run-sw-miss",
		"res-sw-miss", "case-sw-miss", "usr-sw-miss", "sw-miss-kind", "sw-miss-key",
		"id-sw-miss", "name-sw-miss", "sc-sw-miss", s.fingerprint, "fp-sw-miss", "dfc-sw-miss"}

	derived, projectClass, iconProbes := 0, 0, 0
	for _, pattern := range sweepMuxPatterns(t) {
		pattern := pattern
		if sweepSkipPatterns[pattern] {
			continue
		}
		method, path, ok := strings.Cut(pattern, " ")
		if !ok {
			continue
		}
		const projPrefix = "/api/v1/projects/{project}"
		switch {
		case strings.HasPrefix(path, projPrefix):
			suffix := path[len(projPrefix):]
			suffixKey := method + " " + suffix
			params := pathParamsSweep(suffix)
			hdr := map[string]string{}
			if strings.Contains(path, "/attachments/upload") {
				for k, v := range sweepTusHdr {
					hdr[k] = v
				}
			}
			if method == "OPTIONS" {
				continue // tus discovery answers 200 by design
			}

			// CLASS 1 (derived ids): URL names sweep-a (the caller's own),
			// the ids belong to sweep-b. Control: same request with
			// sw-miss ids. Invariant: byte-identical (modulo the
			// request's own ids) for every cast member; no markers.
			if len(params) > 0 {
				fPath := "/api/v1/projects/" + sweepA + expandSweepPath(t, path, s, byName, idOwner, nameOwner, true)
				mPath := "/api/v1/projects/" + sweepA + expandSweepPath(t, path, s, byName, idOwner, nameOwner, false)
				bodyStr := bodies[suffixKey]
				if q, ok := sweepQueries[suffixKey]; ok {
					fPath += q
					mPath += q
				}
				derived++
				t.Run("derived "+pattern, func(t *testing.T) {
					for _, c := range cast {
						fs, fb := e.raw(method, fPath, c.token, bodyStr, hdr)
						ms, mb := e.raw(method, mPath, c.token, bodyStr, hdr)
						fb, mb = normIds(fb, allIds...), normIds(mb, allIds...)
						if fs != ms || fb != mb {
							t.Errorf("ISOLATION ORACLE: %s against %q = (%d, %s) but the storage miss = (%d, %s) — foreign and missing must be byte-identical (principal %s)",
								method+" "+suffix, sweepB, fs, truncateForSweep(fb, 200), ms, truncateForSweep(mb, 200), c.name)
						}
						if strings.Contains(fb, "SWBM") {
							t.Errorf("LEAK: %s %s surfaced foreign data markers (principal %s): %s",
								method, suffix, c.name, truncateForSweep(fb, 200))
						}
					}
					// Pre-auth: both legs the same 401 (or the honest
					// public answer), never data.
					fs, fb := e.raw(method, fPath, "", bodyStr, hdr)
					ms, mb := e.raw(method, mPath, "", bodyStr, hdr)
					if fs != ms || fb != mb {
						t.Errorf("PRE-AUTH SPLIT: %s %s = (%d,%s) vs (%d,%s) unauthenticated", method, suffix, fs, truncateForSweep(fb, 120), ms, truncateForSweep(mb, 120))
					}
					if strings.Contains(fb, "SWBM") {
						t.Errorf("PRE-AUTH LEAK: %s %s answered foreign data unauthenticated", method, suffix)
					}
				})
			}

			// CLASS 2 (project isolation): URL names sweep-b (exists,
			// foreign) vs sweep-ghost (does not exist). Invariant:
			// byte-identical modulo the echoed project name; never data.
			{
				fPath := "/api/v1/projects/" + sweepB + expandSweepPath(t, path, s, byName, idOwner, nameOwner, true)
				gPath := "/api/v1/projects/" + sweepGhost + expandSweepPath(t, path, s, byName, idOwner, nameOwner, true)
				bodyStr := bodies[suffixKey]
				if q, ok := sweepQueries[suffixKey]; ok {
					fPath += q
					gPath += q
				}
				projectClass++
				t.Run("project "+pattern, func(t *testing.T) {
					for _, c := range cast {
						fs, fb := e.raw(method, fPath, c.token, bodyStr, hdr)
						gs, gb := e.raw(method, gPath, c.token, bodyStr, hdr)
						fb, gb = normIds(fb, allIds...), normIds(gb, allIds...)
						fb = strings.ReplaceAll(fb, `\"`+sweepB+`\"`, `\"<project>\"`)
						gb = strings.ReplaceAll(gb, `\"`+sweepGhost+`\"`, `\"<project>\"`)
						if fs != gs || fb != gb {
							t.Errorf("PROJECT ORACLE: %s %s (existing foreign) = (%d, %s) but the nonexistent twin = (%d, %s) — isolation must be indistinguishable (principal %s)",
								method, suffix, fs, truncateForSweep(fb, 200), gs, truncateForSweep(gb, 200), c.name)
						}
						if strings.Contains(fb, "SWBM") {
							t.Errorf("LEAK: %s %s surfaced foreign data markers (principal %s): %s",
								method, suffix, c.name, truncateForSweep(fb, 200))
						}
					}
				})
			}

		case path == "/files/{ref...}":
			// The mux's non-API ref surface: foreign p/ ref vs ghost p/
			// ref vs a hostile meta/ ref — all the same honest 404, no
			// staged/snapshot bytes (the grammar table owns the deep
			// matrix; this pins the isolation angle).
			continue // covered by it_refgrammar_property_test.go + it_files_isolation_test.go

		case strings.HasPrefix(path, "/api/v1/uploads/{id}") || strings.HasPrefix(path, "/api/v1/exports/{id}"):
			// Derived-ref routes WITHOUT a project segment. Exports are
			// documented KindCapability (routes.go: "unguessable-id path —
			// scope check only"): the job id IS the grant, handed only to
			// the creating principal — the foreign-export 200 is the blobs
			// model, waived by design (the control is export-id
			// confidentiality; a listing that ever surfaces foreign job ids
			// is the finding).
			// The uploads pair is INV-1A-FIXED (add-invariants-fixes): the
			// refusal encoding is unified across middleware and handler —
			// byte-identity is the standing law below.
			isExport := strings.Contains(path, "exports")
			missID := "id-sw-miss"
			fPath := strings.ReplaceAll(path, "{id}", s.uploadBatch)
			if isExport {
				missID = "job-sw-miss"
				fPath = strings.ReplaceAll(path, "{id}", s.exportJob)
			}
			mPath := strings.ReplaceAll(path, "{id}", missID)
			t.Run("ref "+pattern, func(t *testing.T) {
				for _, c := range cast {
					fs, fb := e.raw(method, fPath, c.token, "", nil)
					ms, mb := e.raw(method, mPath, c.token, "", nil)
					fb, mb = normIds(fb, allIds...), normIds(mb, allIds...)
					if isExport {
						// Capability accept: foreign-with-id answers; a random
						// id must NOT (the unguessability premise).
						if ms != http.StatusNotFound {
							t.Errorf("CAPABILITY PREMISE BROKEN: a random export id answers %d (%s) — ids must be unguessable grants", ms, truncateForSweep(mb, 120))
						}
						continue
					}
					// ORG MEMBERS (add-rbac-model): the cast's user sessions carry
					// the org viewer floor — an in-org batch is theirs to read
					// (200 data vs the miss 404). Isolation for members is the ORG
					// boundary (pinned by the tenancy battery), not the project.
					// The BELOW-ORG principal (project-scoped key) rides the INV-1A
					// fix: the middleware's ResolveUploadProject refusal and the
					// handler's own batch-not-found share one encoding, so the pair
					// is byte-identical by law (regression guard; ledger dropped).
					isKey := strings.Contains(c.name, "key")
					if !isKey {
						if fs != http.StatusOK || ms != http.StatusNotFound {
							t.Errorf("MEMBER UPLOADS: %s foreign=%d miss=%d — an org member reads the in-org batch (200) and the miss stays 404", c.name, fs, ms)
						}
						continue
					}
					if fs != ms || fb != mb {
						t.Errorf("UPLOADS ORACLE (INV-1A fixed): %s foreign=(%d,%s) miss=(%d,%s) — the upload-not-found refusal must stay byte-identical across middleware and handler",
							c.name, fs, truncateForSweep(fb, 120), ms, truncateForSweep(mb, 120))
					}
				}
			})

		case path == "/api/v1/events":
			// The topics parameter is the derived ref (project.sweep-b).
			// SSE probes ride a BOUNDED client (the orgs battery's sseProbe
			// pattern): a legit subscription NEVER ends — io.ReadAll on the
			// stream body would hang the sweep. Post-RBAC the cast's user
			// sessions are org MEMBERS (the viewer floor): in-org topics
			// legitimately OPEN the stream, so only the HANDSHAKE status is
			// comparable (byte-identity of infinite bodies is meaningless).
			t.Run("events "+pattern, func(t *testing.T) {
				sseProbe := func(token, topic string) int {
					cl := &http.Client{Timeout: 2 * time.Second}
					req, err := http.NewRequest(method, e.ts.URL+path+"?topics=project."+topic, nil)
					if err != nil {
						t.Fatal(err)
					}
					req.Header.Set("Authorization", "Bearer "+token)
					resp, err := cl.Do(req)
					if err != nil {
						return -1 // the timeout aborts OPEN streams: only error-free handshakes count
					}
					defer func() { _ = resp.Body.Close() }()
					_, _ = io.Copy(io.Discard, resp.Body)
					return resp.StatusCode
				}
				for _, c := range cast {
					fs := sseProbe(c.token, sweepB)
					gs := sseProbe(c.token, sweepGhost)
					if fs != gs {
						t.Errorf("EVENTS ORACLE: topics=project.%s handshake %d vs project.%s %d (principal %s) — a foreign org's project and a ghost must be indistinguishable",
							sweepB, fs, sweepGhost, gs, c.name)
					}
				}
			})

		case strings.HasPrefix(path, "/testruns/{testRun}"):
			// The bare report/attachment mounts (run-keyed, no project
			// segment — handler-level isolation via the two-phase
			// viewerAuthenticate/viewerProjectGate guard).
			fPath := expandBareRun(pattern, s.run, s.attHash)
			mPath := expandBareRun(pattern, "run-sw-miss", "ab"+strings.Repeat("0", 60)+"cd")
			t.Run("bare "+pattern, func(t *testing.T) {
				for _, tok := range []string{"", cast[0].token} {
					fs, fb := e.raw(method, fPath, tok, "", nil)
					ms, mb := e.raw(method, mPath, tok, "", nil)
					fb, mb = normIds(fb, allIds...), normIds(mb, allIds...)
					// The viewer's auth-demand refusals carry a fresh
					// per-request correlation id (fix-report-viewer-session-cookie
					// design §3: support joins a reader's report to the refusal).
					// That id is minted from nothing in the request — uniform
					// random over the 5xx writer's 12-hex shape, foreign and miss
					// legs differ BY DESIGN — so it can carry no run-existence
					// information; INV-1B reads it as the refusal's own token,
					// normalized out exactly like the request's own ids above
					// (normIds' law: shape, not tokens). Presence, shape and every
					// deterministic body byte stay compared.
					fb, mb = normRefusalCorr(fb), normRefusalCorr(mb)
					// INV-1B FIXED (add-invariants-fixes): the auth demand
					// precedes the run resolution on every bare mount, so BOTH
					// legs — anonymous and authenticated — answer foreign-existing
					// and miss runs identically (401/401 unauth, the unified
					// run-miss 404 authed). Any split, in either direction, is
					// loud again (the ledger is dropped; this is the guard).
					if fs != ms || fb != mb {
						leg := "authenticated"
						if tok == "" {
							leg = "anonymous"
						}
						t.Errorf("INV-1B REGRESSED: bare mounts must answer foreign and miss identically (leg %q); foreign=(%d,%s) miss=(%d,%s)",
							leg, fs, truncateForSweep(fb, 160), ms, truncateForSweep(mb, 160))
					}
					if strings.Contains(fb, "SWBM") {
						t.Errorf("BARE-MOUNT LEAK: %s surfaced foreign bytes", path)
					}
				}
			})

		case path == "/api/v1/spaces/{id}/icon":
			// THE SPACE-ICON ROUTE (fix-triage-followups, design 3.2, S1 — the
			// exemption it carried is gone): an ORG/SPACE-visibility surface
			// outside the project plane this sweep's two classes walk. As the
			// ghost answers, so answers every refused leg, byte for byte: for
			// the scoped key the victim-member space, for the foreign-org
			// session every org space, for every member the iconless space,
			// anonymous every leg. No icon bytes on a refused leg. CONTROLS:
			// every leg a principal may read answers 200 with the STORED
			// bytes — the scoped key's member space, a member's.
			iconProbes++
			t.Run("icon "+pattern, func(t *testing.T) {
				for _, c := range iconCast {
					gs, gb := e.raw("GET", "/api/v1/spaces/spc-sw-miss/icon", c.token, "", nil)
					gb = normIds(gb, allIds...)
					// the ghost's own answer: the miss 404 for a principal, the
					// pre-auth 401 for the anonymous leg (the auth demand precedes
					// the handler; every anonymous leg must equal it)
					wantGhost := http.StatusNotFound
					if c.token == "" {
						wantGhost = http.StatusUnauthorized
					}
					if gs != wantGhost {
						t.Errorf("ICON GHOST: the unknown space answers %d, want %d (principal %s): %s", gs, wantGhost, c.name, truncateForSweep(gb, 120))
					}
					for _, sp := range icons.spaces() {
						fs, fb := e.raw("GET", "/api/v1/spaces/"+sp.id+"/icon", c.token, "", nil)
						if len(sp.icon) > 0 && fb == string(sp.icon) && !c.reads(sp) {
							t.Errorf("ICON LEAK: %s served space %q's stored icon to %s, who may not read it", pattern, sp.name, c.name)
							continue
						}
						if c.reads(sp) {
							// the CONTROL: a readable space serves 200 with the stored bytes
							if fs != http.StatusOK || fb != string(sp.icon) {
								t.Errorf("ICON CONTROL DRIFT: %s must serve space %q to %s with the stored bytes (200), got %d: %s — the refused legs would be vacuous",
									pattern, sp.name, c.name, fs, truncateForSweep(fb, 120))
							}
							continue
						}
						fb = normIds(fb, allIds...)
						if fs != gs || fb != gb {
							t.Errorf("ICON ORACLE: %s space %q refused = (%d, %s) but the ghost = (%d, %s) — a refused space must answer the unknown one byte-identically (principal %s)",
								pattern, sp.name, fs, truncateForSweep(fb, 200), gs, truncateForSweep(gb, 200), c.name)
						}
						if strings.Contains(fb, "Sweep Icon") {
							t.Errorf("ICON LEAK: %s space %q named itself to %s: %s", pattern, sp.name, c.name, truncateForSweep(fb, 200))
						}
					}
				}
			})

		default:
			// Mounted route outside the project plane with a derived ref
			// we do not seed yet: FAIL the completeness property — the
			// sweep cannot silently skip surfaces.
			if len(pathParamsSweep(path)) > 0 && !strings.HasPrefix(path, "/api/v1/admin/") &&
				!strings.HasPrefix(path, "/api/v1/me/") && !strings.HasPrefix(path, "/api/v1/auth/") &&
				!strings.HasPrefix(path, "/api/v1/notifications") && !strings.HasPrefix(path, "/api/v1/plugins") &&
				!strings.HasPrefix(path, "/api/v1/config/") && !strings.HasPrefix(path, "/api/v1/settings") &&
				path != "/api/v1/query/suggest" && path != "/api/v1/trackers/{name}/webhook" {
				t.Errorf("sweep incomplete: mounted param route %q has no probe class — extend the sweep", pattern)
			}
		}
	}
	if derived < 60 || projectClass < 60 {
		t.Fatalf("sweep fired %d derived + %d project probes — the walk is broken", derived, projectClass)
	}
	if iconProbes != 1 {
		t.Fatalf("the icon class fired %d times — the space-icon route left the sweep's walk", iconProbes)
	}
	// Control legs (review fix 7): the own-project twins answer 200 for
	// the admin on the load-bearing reads — a shared 401/403/404 pair in
	// the probes above would otherwise pass vacuously.
	for _, ctl := range []struct{ name, path string }{
		{"testrun detail", "/api/v1/projects/" + sweepA + "/testruns/" + a.run},
		{"testrun results", "/api/v1/projects/" + sweepA + "/testruns/" + a.run + "/results?limit=5"},
		{"case detail (results lane)", "/api/v1/projects/" + sweepA + "/testcases/" + a.caseID + "/results?limit=5"},
		{"defect detail", "/api/v1/projects/" + sweepA + "/defects/" + a.defect + "?state=all"},
		{"filter detail", "/api/v1/projects/" + sweepA + "/filters/" + a.filter},
		{"dashboard detail", "/api/v1/projects/" + sweepA + "/dashboards/" + a.dash},
		{"schedule detail", "/api/v1/projects/" + sweepA + "/schedules/" + a.schedule},
		{"requirement detail", "/api/v1/projects/" + sweepA + "/requirements/" + a.req},
		{"sources list", "/api/v1/projects/" + sweepA + "/requirements/sources"},
		{"comments list", "/api/v1/projects/" + sweepA + "/testcases/" + a.caseID + "/comments"},
		{"mutes list", "/api/v1/projects/" + sweepA + "/mutes?limit=5"},
		{"triage queue", "/api/v1/projects/" + sweepA + "/triage/queue?limit=5"},
		{"tracker jobs (own tracker)", "/api/v1/projects/" + sweepA + "/trackers/" + a.trackerName + "/jobs"},
	} {
		status, body := e.raw("GET", ctl.path, sweepAdminToken, "", nil)
		if status != http.StatusOK {
			t.Errorf("isolation control drift: %s = %d (want 200 — the probe family would be vacuous): %s",
				ctl.name, status, truncateForSweep(body, 140))
		}
	}
	t.Logf("foreign-project isolation sweep: %d derived-id probes + %d project probes × %d principals over the full mux table (+%d own-project controls)", derived, projectClass, len(cast), 13)
}

// expandBareRun substitutes the run-keyed bare mounts' params.
func expandBareRun(pattern, run, hash string) string {
	out := strings.ReplaceAll(pattern, "{testRun}", run)
	out = strings.ReplaceAll(out, "{result}", "res-sw-miss")
	out = strings.ReplaceAll(out, "{hash}", hash)
	if i := strings.Index(out, " "); i >= 0 {
		out = out[i+1:]
	}
	return out
}

// --- LAYER 2: the standing-filter visibility sweep ---------------------------------

// boundarySeeds: the boundary-hidden inventory under sweepC — runs on
// the elara platform (out of the im910 boundary), their cases/results,
// defects tied to them, mutes on their cases, a comment on the hidden
// case, a triage suggestion from the hidden run — plus the visible
// twins (im910) the control legs prove exist.
type boundarySeeds struct {
	visRun, hidRun       string
	visCase, hidCase     string
	visResult, hidResult string
	visDefect, hidDefect string
	visMute, hidMute     string
	hidComment           string
	visSugg, hidSugg     string
	hidCommentHash       string
	hidScope             string
	markers              []string
}

const sweepC = "sweep-c"

// seedBoundaryBundle builds the hidden/visible twin inventory under
// sweepC (SQL — itVisRun/TestVisibilityTriagePlaneIT shapes).
func (e *sweepEnv) seedBoundaryBundle(t *testing.T) *boundarySeeds {
	t.Helper()
	b := &boundarySeeds{}
	now := time.Now().UnixMilli() // recent stamps (see seedForeignBundle: epoch rows are the ladder's first victims)
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed [%s]: %v", truncateForSweep(q, 60), err)
		}
	}
	run := func(id, platform string) (caseID, resultID string) {
		must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
			VALUES (?, ?, ?, 'finished', 'failed', ?, ?, 1, 1)`, id, sweepC, "SWBD-ref-"+id, now, now)
		if platform != "" {
			must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', ?, 'file')`, id, platform)
		}
		caseID, resultID = "case-"+id, "res-"+id
		must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
			VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, ?)`, caseID, sweepC, "sk-"+id, "SWBD-"+id, "SWBD-"+id, id, now)
		must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
			VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'failed', ?, ?, ?)`, resultID, id, sweepC, caseID, "SWBD-"+id, "SWBD-"+id, now)
		return caseID, resultID
	}
	defect := func(id, runID, caseID, resultID string) {
		must(`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, occurrences)
			VALUES (?, ?, 'SWBD-title', 'new', 'product', 'tester', 1, 1, 1)`, id, sweepC)
		must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
			VALUES (?, ?, ?, ?, ?, 1)`, id, resultID, sweepC, caseID, runID)
	}
	sugg := func(id, caseID, resultID string) {
		must(`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, case_id, result_id, category, state, occurrences, first_seen_at, last_seen_at, updated_at)
			VALUES (?, ?, 'fingerprint', ?, ?, ?, 'product', 'open', 1, 1, 1, 1)`, id, sweepC, "fp-"+id, caseID, resultID)
	}
	mute := func(id, caseID string) {
		must(`INSERT INTO mutes (id, project_id, case_id, scope, reason, until, defect_id, created_by, created_at)
			VALUES (?, ?, ?, '', 'SWBD-mute-reason', NULL, '', 'tester', 1)`, id, sweepC, caseID)
	}

	b.visRun = "run-vis-im910"
	b.visCase, b.visResult = run(b.visRun, "im910")
	b.hidRun = "run-hid-elara"
	b.hidCase, b.hidResult = run(b.hidRun, "elara")
	b.visDefect, b.hidDefect = "def-vis", "def-hid"
	defect(b.visDefect, b.visRun, b.visCase, b.visResult)
	defect(b.hidDefect, b.hidRun, b.hidCase, b.hidResult)
	b.visSugg, b.hidSugg = "sgg-vis", "sgg-hid"
	sugg(b.visSugg, b.visCase, b.visResult)
	sugg(b.hidSugg, b.hidCase, b.hidResult)
	b.visMute, b.hidMute = "mute-vis", "mute-hid"
	mute(b.visMute, b.visCase)
	mute(b.hidMute, b.hidCase)

	// A scope on the hidden defect (the {sid} param — without it the
	// DELETE probe compares two nonexistent scopes and pins nothing).
	must(`INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value)
		VALUES ('sc-hid', ?, 'label', 'swbd-hidden')`, b.hidDefect)
	b.hidScope = "sc-hid"

	// A comment with attachment on the hidden case (the {hash} param).
	status, body := e.admin("POST", "/api/v1/projects/"+sweepC+"/testcases/"+b.hidCase+"/comments",
		map[string]any{"body": "SWBD-hidden-comment", "attachments": []any{
			map[string]any{"name": "swbd.png", "mime": "image/png",
				"data": base64.StdEncoding.EncodeToString([]byte("SWBD-ATT"))}}})
	if status != http.StatusCreated {
		t.Fatalf("seed hidden comment: %d %v", status, body)
	}
	if d, ok := body["data"].(map[string]any); ok {
		b.hidComment, _ = d["id"].(string)
		if atts, ok := d["attachments"].([]any); ok && len(atts) > 0 {
			b.hidCommentHash, _ = atts[0].(map[string]any)["hash"].(string)
		}
	}
	b.markers = []string{"SWBD"}
	return b
}

// boundaryCast: the bounded principals (viewer + editor under the
// im910 standing filter) and the PAT minted by the bounded viewer (the
// StandingResolver kindkey lane), plus an unbounded admin control.
func (e *sweepEnv) buildBoundaryCast(t *testing.T) (boundedViewer, boundedEditor, viewerPAT, adminSess string) {
	t.Helper()
	status, body := e.admin("POST", "/api/v1/admin/groups", map[string]any{"name": "sweep-boundary", "description": "sweep"})
	if status != http.StatusCreated && status != http.StatusOK {
		t.Fatalf("create group: %d %v", status, body)
	}
	gid, _ := body["data"].(map[string]any)["id"].(string)
	e.setRole(t, "/api/v1/admin/groups/"+gid+"/roles/"+sweepC, "viewer", "label.platform == im910")
	// The editor rides a SECOND group with the same standing filter.
	status, body = e.admin("POST", "/api/v1/admin/groups", map[string]any{"name": "sweep-boundary-ed", "description": "sweep"})
	if status != http.StatusCreated && status != http.StatusOK {
		t.Fatalf("create group 2: %d %v", status, body)
	}
	gid2, _ := body["data"].(map[string]any)["id"].(string)
	e.setRole(t, "/api/v1/admin/groups/"+gid2+"/roles/"+sweepC, "developer", "label.platform == im910")

	mk := func(login, group string) (tok string) {
		uid := e.createUser(t, login, false)
		if status, body := e.admin("POST", "/api/v1/admin/groups/"+group+"/members/"+uid, nil); status != http.StatusOK {
			t.Fatalf("member %s: %d %v", login, status, body)
		}
		return e.login(t, login)
	}
	boundedViewer = mk("sweep.bviewer", gid)
	boundedEditor = mk("sweep.beditor", gid2)
	// The PAT of the bounded viewer (KindKey at use time — the
	// StandingResolver must carry the minter's boundary).
	status, body = e.call("POST", "/api/v1/me/tokens", boundedViewer,
		map[string]any{"name": "sweep-pat", "scopes": []string{"read:*"}, "projects": []string{sweepC}})
	if status != http.StatusCreated && status != http.StatusOK {
		t.Fatalf("mint boundary PAT: %d %v", status, body)
	}
	viewerPAT, _ = body["token"].(string)
	if viewerPAT == "" {
		t.Fatal("boundary PAT carried no token")
	}
	adminSess = e.login(t, "sweep.adminctl")
	return boundedViewer, boundedEditor, viewerPAT, adminSess
}

// boundaryParamSeeds maps the BOUNDARY-GOVERNED params to
// (hidden value, miss value). Config-plane params (dashboards, filters,
// schedules, requirements, settings…) are NOT boundary-governed and
// stay out of this sweep's classes (layer 1 owns their isolation).
func boundaryParamSeeds(b *boundarySeeds) map[string][2]string {
	return map[string][2]string{
		"testRun": {b.hidRun, "run-swbd-miss"},
		"result":  {b.hidResult, "res-swbd-miss"},
		"case":    {b.hidCase, "case-swbd-miss"},
		"hash":    {b.hidCommentHash, "ab" + strings.Repeat("0", 60) + "cd"},
		"sid":     {b.hidScope, "sc-swbd-miss"},
	}
}

// boundaryIDOwner: the boundary-hidden {id} kinds by route suffix.
func boundaryIDOwner(b *boundarySeeds) map[string]string {
	return map[string]string{
		"/defects/{id}":                   b.hidDefect,
		"/mutes/{id}":                     b.hidMute,
		"/testcases/{case}/comments/{id}": b.hidComment,
		"/triage/queue/{id}":              b.hidSugg,
		"/requirements/{id}/links/{case}": "", // requirement links ride the {case} param
	}
}

// boundaryIDOwnerFor resolves a route suffix's {id} through the
// idOwner table by LONGEST segment-aligned prefix: "/defects/{id}/
// transition" resolves through "/defects/{id}". "" when no entry
// covers the route.
func boundaryIDOwnerFor(suffix string, idOwner map[string]string) string {
	best, bestLen := "", 0
	for key, val := range idOwner {
		if val == "" {
			continue
		}
		if key == suffix || strings.HasPrefix(suffix, key+"/") {
			if len(key) > bestLen {
				best, bestLen = val, len(key)
			}
		}
	}
	return best
}

// TestSecuritySweepStandingBoundary walks the mux table for the
// boundary: every route whose params resolve through the visibility
// plane answers out-of-boundary ids BYTE-IDENTICALLY to nonexistent
// ids — for the bounded viewer's session, the bounded editor (the
// write plane), and the viewer's PAT (the StandingResolver kindkey
// lane). List routes never surface the hidden markers. The unbounded
// admin control proves the rows exist (the byte-identity is the
// BOUNDARY's doing, not the seeds').
func TestSecuritySweepStandingBoundary(t *testing.T) {
	t.Parallel()
	e := bootSweepEnv(t, nil)
	if status, body := e.admin("POST", "/api/v1/projects", map[string]any{"name": sweepC}); status != http.StatusCreated {
		t.Fatalf("create %s: %d %v", sweepC, status, body)
	}
	// The sweep admin control needs the global flag.
	_ = e.createUser(t, "sweep.adminctl", true)
	b := e.seedBoundaryBundle(t)
	bvTok, beTok, patTok, admTok := e.buildBoundaryCast(t)
	_ = admTok // mid-work (security-invariants lane): cast slot unused so far
	byName := boundaryParamSeeds(b)
	idOwner := boundaryIDOwner(b)
	bodies := sweepBodies(&sweepSeeds{caseID: b.hidCase, trackerName: "swbd-tracker"})
	hiddenIds := []string{b.hidRun, b.hidCase, b.hidResult, b.hidDefect, b.hidMute,
		b.hidComment, b.hidSugg, b.hidCommentHash, b.hidScope, "run-swbd-miss",
		"res-swbd-miss", "case-swbd-miss", "id-swbd-miss", "sc-swbd-miss"}

	probes := 0
	probedSet := map[string]bool{}
	for _, pattern := range sweepMuxPatterns(t) {
		method, path, ok := strings.Cut(pattern, " ")
		if !ok {
			continue
		}
		const projPrefix = "/api/v1/projects/{project}"
		if !strings.HasPrefix(path, projPrefix) {
			continue
		}
		suffix := path[len(projPrefix):]
		suffixKey := method + " " + suffix
		// Only routes whose params are boundary-governed: a named
		// boundary param, or an {id} whose LONGEST-PREFIX idOwner entry
		// covers the route — the write-plane subroutes (transition,
		// links, scopes, pattern, resolution-policy, issues, triage
		// confirm/dismiss) hang off the governed detail routes and ride
		// the same {id}.
		governed := false
		for _, p := range pathParamsSweep(suffix) {
			if _, hit := byName[p]; hit {
				governed = true
			}
		}
		if boundaryIDOwnerFor(suffix, idOwner) != "" {
			governed = true
		}
		// Body-governed routes: the boundary id rides the request BODY
		// (POST /mutes's caseIds — the run-3 write seam).
		if suffixKey == "POST /mutes" {
			governed = true
		}
		if !governed {
			continue
		}
		if method == "OPTIONS" {
			continue
		}
		expand := func(hidden bool) string {
			out := suffix
			for _, p := range pathParamsSweep(suffix) {
				val := ""
				if p == "project" {
					val = sweepC
				} else if pair, ok := byName[p]; ok {
					if hidden {
						val = pair[0]
					} else {
						val = pair[1]
					}
				} else if p == "id" {
					if hidden {
						val = boundaryIDOwnerFor(suffix, idOwner)
					} else {
						val = "id-swbd-miss"
					}
				}
				if val == "" {
					val = "swbd-unresolved"
				}
				out = strings.ReplaceAll(out, "{"+p+"}", val)
			}
			return "/api/v1/projects" + out
		}
		hPath, mPath := expand(true), expand(false)
		bodyStr := bodies[suffixKey]
		mBodyStr := bodyStr
		if suffixKey == "POST /mutes" {
			// The boundary id rides the body: hidden caseId vs miss.
			bodyStr = `{"reason":"swbd-probe","caseId":"` + b.hidCase + `"}`
			mBodyStr = `{"reason":"swbd-probe","caseId":"case-swbd-miss"}`
		}
		if q, ok := sweepQueries[suffixKey]; ok {
			hPath += q
			mPath += q
		}
		hdr := map[string]string{}
		if strings.Contains(path, "/attachments/upload") {
			for k, v := range sweepTusHdr {
				hdr[k] = v
			}
		}
		probes++
		probedSet[suffixKey] = true
		t.Run(pattern, func(t *testing.T) {
			for _, c := range []struct {
				name, token string
			}{{"bounded-viewer", bvTok}, {"bounded-editor", beTok}, {"viewer-PAT", patTok}} {
				hs, hb := e.raw(method, hPath, c.token, bodyStr, hdr)
				ms, mb := e.raw(method, mPath, c.token, mBodyStr, hdr)
				hb, mb = normIds(hb, hiddenIds...), normIds(mb, hiddenIds...)
				if hs != ms || hb != mb {
					t.Errorf("BOUNDARY ORACLE: %s hidden = (%d, %s) but miss = (%d, %s) — out-of-boundary must equal nonexistent (principal %s)",
						suffix, hs, truncateForSweep(hb, 200), ms, truncateForSweep(mb, 200), c.name)
				}
				if strings.Contains(hb, "SWBD") {
					t.Errorf("BOUNDARY LEAK: %s surfaced hidden data markers (principal %s): %s",
						suffix, c.name, truncateForSweep(hb, 200))
				}
			}
		})
	}
	if probes < 20 {
		t.Fatalf("boundary sweep fired %d probes — the governed-route filter is broken", probes)
	}
	// Completeness (review fix 2): the write-plane subroutes the run-3
	// finding rode MUST be in the probed set — the longest-prefix
	// resolution above is what pulls them in; this assertion fails if
	// either the resolution or the route table drifts.
	for _, must := range []string{
		"POST /defects/{id}/transition", "POST /defects/{id}/links", "POST /defects/{id}/scopes",
		"PUT /defects/{id}/pattern", "PUT /defects/{id}/resolution-policy", "POST /defects/{id}/issues",
		"DELETE /defects/{id}/links/{case}", "DELETE /defects/{id}/scopes/{sid}",
		"POST /triage/queue/{id}/confirm", "POST /triage/queue/{id}/dismiss",
		"DELETE /mutes/{id}", "POST /mutes",
	} {
		if !probedSet[must] {
			t.Errorf("boundary sweep completeness: %s was NOT probed — the governed-route resolution lost a write-plane route", must)
		}
	}

	// Control legs: the unbounded admin DOES see the hidden rows on the
	// load-bearing reads — the byte-identity above is the boundary's
	// doing, not missing seeds.
	for _, ctl := range []struct{ path, marker string }{
		{"/api/v1/projects/" + sweepC + "/testruns/" + b.hidRun, b.hidRun},
		{"/api/v1/projects/" + sweepC + "/defects/" + b.hidDefect + "?state=all", b.hidDefect},
		{"/api/v1/projects/" + sweepC + "/testruns/" + b.hidRun + "/results?limit=5", b.hidResult},
		{"/api/v1/projects/" + sweepC + "/triage/queue?limit=5", b.hidSugg},
	} {
		status, body := e.raw("GET", ctl.path, admTok, "", nil)
		if status != http.StatusOK || !strings.Contains(body, ctl.marker) {
			t.Errorf("boundary control drift: admin sees %d on %s (want 200 carrying %s) — the seeds are broken",
				status, ctl.path, ctl.marker)
		}
	}

	// List planes: the hidden markers never appear for the bounded cast
	// — except the ledgered INV-2A surface below (the mutes list).
	for _, pathList := range []string{
		"/testruns?limit=50", "/testcases?limit=50", "/defects?state=all&limit=50",
		"/triage/queue?limit=50",
	} {
		for _, tok := range []string{bvTok, patTok} {
			status, body := e.raw("GET", "/api/v1/projects/"+sweepC+pathList, tok, "", nil)
			if status != http.StatusOK {
				t.Errorf("bounded list %s = %d", pathList, status)
				continue
			}
			for _, marker := range []string{"elara", "hid-"} {
				if strings.Contains(body, marker) {
					t.Errorf("BOUNDARY LIST LEAK: %s surfaced %q for a bounded principal: %s",
						pathList, marker, truncateForSweep(body, 200))
				}
			}
		}
	}

	// INV-2A FIXED (add-invariants-fixes): ListMutes composes the same
	// visFragment hidden-seam the write plane (CreateMute's caseTie
	// pre-check) and the queue/defect reads carry — a bounded viewer (and
	// their PAT, through the minter-resolving StandingResolver) never
	// sees mutes on out-of-boundary cases: no case ids, no hidden-case
	// full names, no reasons, no creators. Regression guard, ledger
	// dropped: the hidden twin must stay absent AND the visible twin
	// present (the positive control keeps this non-vacuous).
	for _, tok := range []string{bvTok, patTok} {
		status, body := e.raw("GET", "/api/v1/projects/"+sweepC+"/mutes?limit=50", tok, "", nil)
		if status != http.StatusOK {
			t.Errorf("bounded mutes list = %d (want 200 — the boundary filters rows, never the plane): %s",
				status, truncateForSweep(body, 120))
			continue
		}
		if strings.Contains(body, b.hidCase) || strings.Contains(body, b.hidMute) || strings.Contains(body, b.hidRun) {
			t.Errorf("INV-2A REGRESSED: the mutes list carries hidden-case rows (token %s…): %s",
				truncateForSweep(tok, 10), truncateForSweep(body, 200))
		}
		if !strings.Contains(body, b.visMute) {
			t.Errorf("INV-2A OVER-FILTERED: the mutes list lost the VISIBLE twin %s (token %s…) — the boundary must not narrow past the standing filter",
				b.visMute, truncateForSweep(tok, 10))
		}
	}
	t.Logf("standing-boundary sweep: %d governed probes × 3 bounded principals over the full mux table", probes)
}
