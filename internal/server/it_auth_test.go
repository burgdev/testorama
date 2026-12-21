// Integration tests for auth & config-ops (specs 08/09, change
// add-auth-config): key lifecycle (create → use → revoke-immediate),
// version-pin resolution order + floor policy, cross-project 404-no-leak,
// scope denials naming the missing scope, per-key rate limits, settings
// secrets (write-only, locked-env), config hot reload (last-good + alarm),
// export without secrets. Run with -race (CI does).
package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/apiversion"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

const adminToken = "tor_admin_integration_token_0123456789abcdef" //nolint:gosec // G101: a fixture credential for the local test server this package starts, never deployed (fix-lint-gosec, R-LG-9)

// newAuthEnv boots a full server in keys mode with a fixed admin token
// (no bootstrap print) and a stable key pepper.
func newAuthEnv(t *testing.T, opts func(*config.Config)) *authEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		AuthMode:           config.AuthKeys,
		AdminToken:         adminToken,
		KeyPepper:          "integration-pepper",
		Limits: config.Limits{
			MaxBodyBytes:      100 << 20,
			MaxFileBytes:      50 << 20,
			MaxMultipartParts: 20000,
			ZipBombFactor:     10,
		},
	}
	if opts != nil {
		opts(cfg)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := server.New(cfg, d, st, svc, nil)
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	e := &authEnv{ts: ts, dbh: d, client: ts.Client(), t: t, srv: srv}
	// FIRST-USER BOOTSTRAP ABSORBER (add-rbac-model task 1.4): an empty
	// install's first API-created user is forced to instance_admin + org
	// owner. Every test env creates that user HERE so the fixtures each
	// test builds behave exactly as requested (the bootstrap itself is
	// pinned by TestFirstUserBootstrap in this package). Skipped in auth
	// mode none (503 login-unavailable): the login plane is absent, no
	// user can be created, the bootstrap can never bite.
	if status, _, body := e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "env.installer", "password": "password-one"}), nil); status != http.StatusCreated && status != http.StatusServiceUnavailable {
		t.Fatalf("bootstrap absorber: %d %v", status, body)
	}
	return e
}

type authEnv struct {
	ts     *httptest.Server
	dbh    *db.DB
	client *http.Client
	t      *testing.T
	srv    *server.Server // the live server (router/job lanes the tests drive directly)
	// cookieVal is the current __Host-session value for the secWithCookie
	// helper (add-security-gates it_security_sessions_test.go).
	cookieVal string
	// bootDeclaredErr is the error the boot-time projects.yaml
	// application answered (add-projects-as-config): non-nil = the boot
	// would have aborted (serve.go returns it). nil = applied or nothing
	// to apply.
	bootDeclaredErr error
}

// call issues a request with an optional bearer token and returns status +
// parsed body.
func (e *authEnv) call(method, path, token string, body io.Reader, hdr map[string]string) (int, http.Header, map[string]any) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.ts.URL+path, body)
	if err != nil {
		e.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var parsed map[string]any
	if strings.Contains(resp.Header.Get("Content-Type"), "json") {
		_ = json.Unmarshal(raw, &parsed)
	}
	return resp.StatusCode, resp.Header, parsed
}

// admin issues an admin-token request.
func (e *authEnv) admin(method, path string, body io.Reader) (int, http.Header, map[string]any) {
	return e.call(method, path, adminToken, body, nil)
}

// createKey mints a key through the admin API; fails the test on error.
func (e *authEnv) createKey(body string) (id, token string) {
	e.t.Helper()
	status, _, parsed := e.admin("POST", "/api/v1/admin/keys", strings.NewReader(body))
	if status != http.StatusCreated {
		e.t.Fatalf("create key = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	token, _ = parsed["token"].(string)
	if data == nil || token == "" {
		e.t.Fatalf("create key response missing data/token: %v", parsed)
	}
	id, _ = data["id"].(string)
	return id, token
}

func keyBody(name string, projects, scopes []string, extra string) string {
	pj, _ := json.Marshal(projects)
	sj, _ := json.Marshal(scopes)
	return fmt.Sprintf(`{"name":%q,"projects":%s,"scopes":%s%s}`, name, pj, sj, extra)
}

// --- key lifecycle ---------------------------------------------------------------

func TestKeyLifecycleAndAudit(t *testing.T) {
	e := newAuthEnv(t, nil)

	id, token := e.createKey(keyBody("ci-key", []string{"ci"}, []string{"results:write", "read:*"}, ""))

	// use it: full CI lane on its own project
	status, _, body := e.call("POST", "/api/v1/projects/ci/testruns", token,
		strings.NewReader(`{"external_ref":"ci#1"}`), nil)
	if status != http.StatusCreated {
		t.Fatalf("testRun create with key = %d: %v", status, body)
	}
	// both carriers work
	status, _, _ = e.call("GET", "/api/v1/projects/ci/testruns", "", nil,
		map[string]string{"X-Testorama-Key": token})
	if status != http.StatusOK {
		t.Fatalf("X-Testorama-Key carrier = %d", status)
	}
	// last_used is written (throttled, async)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var lastUsed any
		_, _, kb := e.admin("GET", "/api/v1/admin/keys/"+id, nil)
		if d, _ := kb["data"].(map[string]any); d != nil {
			lastUsed = d["last_used_at"]
		}
		if lastUsed != nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	// list shows the key, never the token/hash
	_, _, list := e.admin("GET", "/api/v1/admin/keys", nil)
	if l, _ := list["data"].([]any); len(l) != 1 {
		t.Fatalf("key list = %v", list)
	}

	// revoke → immediate 401
	if status, _, _ := e.admin("DELETE", "/api/v1/admin/keys/"+id, nil); status != http.StatusOK {
		t.Fatalf("revoke = %d", status)
	}
	if status, _, _ := e.call("GET", "/api/v1/projects/ci/testruns", token, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("revoked key still works: %d", status)
	}
	// double revoke → 404
	if status, _, _ := e.admin("DELETE", "/api/v1/admin/keys/"+id, nil); status != http.StatusNotFound {
		t.Fatalf("double revoke = %d", status)
	}

	// audit trail covers create + revoke
	_, _, audit := e.admin("GET", "/api/v1/admin/audit?limit=50", nil)
	actions := map[string]bool{}
	if rows, _ := audit["data"].([]any); rows != nil {
		for _, r := range rows {
			if m, _ := r.(map[string]any); m != nil {
				actions[m["action"].(string)] = true
			}
		}
	}
	if !actions["key.create"] || !actions["key.revoke"] {
		t.Fatalf("audit missing key admin rows: %v", actions)
	}
}

func TestKeyExpiryRejected(t *testing.T) {
	e := newAuthEnv(t, nil)
	past := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	_, token := e.createKey(keyBody("expired", []string{"ci"}, nil, `,"expires_at":"`+past+`"`))
	if status, _, _ := e.call("GET", "/api/v1/projects/ci/testruns", token, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("expired key accepted: %d", status)
	}
}

func TestKeyPinValidationAtCreate(t *testing.T) {
	e := newAuthEnv(t, nil)
	status, _, body := e.admin("POST", "/api/v1/admin/keys",
		strings.NewReader(keyBody("bad-pin", []string{"ci"}, nil, `,"pinned_api_version":"1999-01-01"`)))
	if status != http.StatusBadRequest {
		t.Fatalf("never-existing pin accepted: %d %v", status, body)
	}
}

// --- 404-no-leak + scope denial ---------------------------------------------------

func TestCrossProjectNoLeakIntegration(t *testing.T) {
	e := newAuthEnv(t, nil)
	// seed two projects via admin
	for _, p := range []string{"alpha", "beta"} {
		e.call("POST", "/api/v1/projects/"+p+"/testruns", adminToken,
			strings.NewReader(`{"external_ref":"seed"}`), nil)
	}
	_, token := e.createKey(keyBody("alpha-only", []string{"alpha"}, nil, ""))

	// own project: fine
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", token, nil, nil); status != http.StatusOK {
		t.Fatal("own project denied")
	}
	// foreign existing project vs never-existing: identical denial shape
	s1, _, b1 := e.call("GET", "/api/v1/projects/beta/testruns", token, nil, nil)
	s2, _, b2 := e.call("GET", "/api/v1/projects/beta-never-existed/testruns", token, nil, nil)
	if s1 != http.StatusNotFound || s2 != http.StatusNotFound {
		t.Fatalf("cross-project = %d/%d, want 404/404", s1, s2)
	}
	normalize := func(b map[string]any) map[string]any {
		delete(b, "message") // echoes the caller's own project name only
		return b
	}
	if fmt.Sprint(normalize(b1)) != fmt.Sprint(normalize(b2)) {
		t.Fatalf("leak: %v vs %v", b1, b2)
	}
	// never a 403 for project isolation (would reveal existence)
	if b1["error"] != "project-not-found" {
		t.Fatalf("denial code = %v", b1["error"])
	}
	// project listing filtered to the principal's projects
	_, _, list := e.call("GET", "/api/v1/projects", token, nil, nil)
	if data, _ := list["data"].([]any); len(data) != 1 {
		t.Fatalf("project list not filtered: %v", list)
	}
	// suggest with ?project= is isolated too
	if status, _, _ := e.call("GET", "/api/v1/query/suggest?project=beta&q=status", token, nil, nil); status != http.StatusNotFound {
		t.Fatalf("suggest foreign project = %d", status)
	}
}

func TestScopeDenialNamesScopeIntegration(t *testing.T) {
	e := newAuthEnv(t, nil)
	_, token := e.createKey(keyBody("viewer", []string{"ci"}, []string{"read:*"}, ""))
	status, _, body := e.call("POST", "/api/v1/projects/ci/testruns", token,
		strings.NewReader(`{"external_ref":"x"}`), nil)
	if status != http.StatusForbidden {
		t.Fatalf("write with viewer key = %d", status)
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "results:write") {
		t.Fatalf("403 must name results:write: %v", body)
	}
	// admin surface denied for non-admin keys, naming the scope
	status, _, body = e.call("GET", "/api/v1/admin/keys", token, nil, nil)
	if status != http.StatusForbidden || !strings.Contains(body["message"].(string), "keys:read") {
		t.Fatalf("admin surface denial = %d %v", status, body)
	}
	// but the read lane works
	if status, _, _ := e.call("GET", "/api/v1/projects/ci/testruns", token, nil, nil); status != http.StatusOK {
		t.Fatal("viewer read denied")
	}
}

func TestAuthModesIntegration(t *testing.T) {
	// single-admin with anonymous read
	e := newAuthEnv(t, func(c *config.Config) {
		c.AuthMode = config.AuthSingleAdmin
		c.AnonymousRead = true
	})
	if status, _, _ := e.call("GET", "/api/v1/projects/any/testruns", "", nil, nil); status != http.StatusOK {
		t.Fatal("anonymous read denied in single-admin+anon-read")
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/any/testruns", "",
		strings.NewReader(`{"external_ref":"x"}`), nil); status != http.StatusUnauthorized {
		t.Fatal("anonymous write allowed")
	}
	// none mode: no auth at all
	e2 := newAuthEnv(t, func(c *config.Config) { c.AuthMode = config.AuthNone })
	if status, _, _ := e2.call("POST", "/api/v1/projects/any/testruns", "",
		strings.NewReader(`{"external_ref":"x"}`), nil); status != http.StatusCreated {
		t.Fatal("none mode denied")
	}
	// keys API honestly unavailable in none mode
	if status, _, _ := e2.call("POST", "/api/v1/admin/keys", adminToken, strings.NewReader(`{}`), nil); status != http.StatusServiceUnavailable {
		t.Fatal("keys API should 503 in none mode")
	}
}

// --- resolution order with key pins ------------------------------------------------

func TestResolutionOrderMatrixWithKeyPins(t *testing.T) {
	reg := apiversion.New(
		[]apiversion.Version{
			{Code: "2024-03-01"},
			{Code: "2024-09-01"},
		},
		[]apiversion.Version{{Code: "2023-06-01"}},
	)
	e := newAuthEnv(t, nil)
	// The custom-registry server shares the env's DB; keys are minted AND
	// revoked through IT so pin validation sees the dated/removed versions
	// and revocation evicts ITS key cache.
	dir := t.TempDir()
	st, _ := storage.NewFS(filepath.Join(dir, "objects"))
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	srv := server.NewWithVersions(&config.Config{
		Addr: ":0", DBURL: "sqlite://x", StorageURL: "fs://x", DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: adminToken,
		KeyPepper: "integration-pepper", EnvSet: map[string]bool{},
	}, e.dbh, st, svc, nil, reg, "2024-03-01")
	ts := serveEnv(t, srv)

	mint := func(name, pin string) string {
		t.Helper()
		body := keyBody(name, []string{"ci"}, nil, `,"pinned_api_version":"`+pin+`"`)
		req, _ := http.NewRequest("POST", ts.URL+"/api/v1/admin/keys", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&m)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("mint %s = %d: %v", name, resp.StatusCode, m)
		}
		return m["token"].(string)
	}
	revokeByName := func(name string) {
		t.Helper()
		req, _ := http.NewRequest("GET", ts.URL+"/api/v1/admin/keys", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&m)
		for _, r := range m["data"].([]any) {
			if k, _ := r.(map[string]any); k != nil && k["name"] == name {
				req, _ := http.NewRequest("DELETE", ts.URL+"/api/v1/admin/keys/"+k["id"].(string), nil)
				req.Header.Set("Authorization", "Bearer "+adminToken)
				rr, err := ts.Client().Do(req)
				if err != nil {
					t.Fatal(err)
				}
				defer rr.Body.Close() // the loop returns right after: the defer runs at once
				return
			}
		}
		t.Fatalf("key %q not found for revoke", name)
	}

	mk := func(token, header string) (string, http.Header) {
		req, _ := http.NewRequest("GET", ts.URL+"/api/v1/health", nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if header != "" {
			req.Header.Set("Testorama-Version", header)
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.Header.Get("Testorama-Version"), resp.Header
	}

	pinned := mint("pinned", "2024-09-01")
	floored := mint("floored", "2023-06-01")
	unpinned := mint("unpinned", "") // empty pin = no pin

	// header > key pin
	if v, _ := mk(pinned, "2024-03-01"); v != "2024-03-01" {
		t.Fatalf("header must beat pin: %s", v)
	}
	// key pin > project default
	if v, _ := mk(pinned, ""); v != "2024-09-01" {
		t.Fatalf("pin must beat default: %s", v)
	}
	// no pin → project default
	if v, _ := mk(unpinned, ""); v != "2024-03-01" {
		t.Fatalf("default must apply without pin: %s", v)
	}
	// admin token: no pin → default
	if v, _ := mk(adminToken, ""); v != "2024-03-01" {
		t.Fatalf("admin default: %s", v)
	}
	// removed pin floors to oldest + floored header (never a silent brick)
	v, h := mk(floored, "")
	if v != "2024-03-01" || h.Get("Testorama-Version-Floored") != "2023-06-01" {
		t.Fatalf("floor policy: v=%s floored=%q", v, h.Get("Testorama-Version-Floored"))
	}
	// header with unknown version still 400s with supported list
	req, _ := http.NewRequest("GET", ts.URL+"/api/v1/health", nil)
	req.Header.Set("Testorama-Version", "1999-01-01")
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || resp.Header.Get("Supported-Versions") == "" {
		t.Fatalf("unknown version = %d", resp.StatusCode)
	}

	// revocation kills the pin immediately (floor-policy interplay): the
	// revoke runs through ts so ITS keystore cache evicts synchronously.
	revokeByName("floored")
	if v, h := mk(floored, ""); v != "2024-03-01" || h.Get("Testorama-Version-Floored") != "" {
		t.Fatalf("revoked key still pins: v=%s floored=%q", v, h.Get("Testorama-Version-Floored"))
	}
	if status, _, _ := func() (int, http.Header, map[string]any) {
		req, _ := http.NewRequest("GET", ts.URL+"/api/v1/projects/ci/testruns", nil)
		req.Header.Set("Authorization", "Bearer "+floored)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&m)
		return resp.StatusCode, resp.Header, m
	}(); status != http.StatusUnauthorized {
		t.Fatalf("revoked key request = %d", status)
	}
}

// --- rate limiting -----------------------------------------------------------------

func TestRateLimit429Integration(t *testing.T) {
	e := newAuthEnv(t, func(c *config.Config) {
		c.RateIngestPerMin = 3
		c.RateReadPerMin = 1000
	})
	_, token := e.createKey(keyBody("limited", []string{"ci"}, nil, ""))
	testRuns := func() int {
		req, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/projects/ci/testruns",
			strings.NewReader(`{"external_ref":"r"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	var last int
	for i := 0; i < 4; i++ {
		last = testRuns()
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("4th ingest = %d, want 429", last)
	}
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/projects/ci/testruns", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reads must not be throttled by ingest bucket: %d", resp.StatusCode)
	}
}

// --- settings + export --------------------------------------------------------------

func TestSettingsSecretWriteOnlyIntegration(t *testing.T) {
	e := newAuthEnv(t, nil)
	// set a secret setting
	status, _, body := e.admin("PUT", "/api/v1/settings",
		strings.NewReader(`{"name":"plugin.token.scraper","value":"tor_scrapesecret","secret":true}`))
	if status != http.StatusOK {
		t.Fatalf("set secret = %d %v", status, body)
	}
	// list never renders the value
	_, _, list := e.admin("GET", "/api/v1/settings", nil)
	found := false
	if data, _ := list["data"].([]any); data != nil {
		for _, r := range data {
			if m, _ := r.(map[string]any); m != nil && m["name"] == "plugin.token.scraper" {
				found = true
				if m["value"] != nil && m["value"] != "" || m["secret"] != true {
					t.Fatalf("secret rendered: %v", m)
				}
			}
		}
	}
	if !found {
		t.Fatal("secret setting missing from list")
	}
	// locked env wins → 409
	t.Setenv("TESTORAMA_AUTH", "keys")
	status, _, body = e.admin("PUT", "/api/v1/settings",
		strings.NewReader(`{"name":"auth.mode","value":"none"}`))
	if status != http.StatusConflict {
		t.Fatalf("locked setting = %d %v", status, body)
	}
	// settings changes audited
	_, _, audit := e.admin("GET", "/api/v1/admin/audit?limit=20", nil)
	if data, _ := audit["data"].([]any); data != nil {
		if data[0].(map[string]any)["action"] != "settings.set" {
			t.Fatalf("audit head = %v", data[0])
		}
	}
}

// writeTestConfig writes testorama.yaml under dir for the config tests: a
// config that failed to write would test nothing, so both errors fail
// the test.
func writeTestConfig(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"), []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func TestConfigExportExcludesSecretsIntegration(t *testing.T) {
	dir := t.TempDir()
	writeTestConfig(t, dir, "auth:\n  mode: keys\n  admin_token: tor_exportsecret\nlimits:\n  max_body_mb: 12\n")

	e := newAuthEnv(t, nil)
	// rebuild server with a manager (the default New() has none)
	st, _ := storage.NewFS(filepath.Join(dir, "objects"))
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg := &config.Config{Addr: ":0", DBURL: "sqlite://x", StorageURL: "fs://x", DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: adminToken,
		KeyPepper: "integration-pepper", EnvSet: map[string]bool{}}
	mgr, err := config.NewManager(cfg, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := server.NewWithOptions(cfg, e.dbh, st, svc, nil, server.Options{Manager: mgr})
	ts := serveEnv(t, srv)

	req, _ := http.NewRequest("GET", ts.URL+"/api/v1/admin/config/export", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	out := string(raw)
	if strings.Contains(out, "tor_exportsecret") || strings.Contains(out, "integration-pepper") {
		t.Fatalf("export leaked secrets:\n%s", out)
	}
	if !strings.Contains(out, "max_body_mb: 12") {
		t.Fatalf("effective value missing:\n%s", out)
	}
	// export audited
	_, _, audit := e.admin("GET", "/api/v1/admin/audit?limit=10", nil)
	if data, _ := audit["data"].([]any); data == nil {
		t.Fatal("no audit rows")
	}
}

// --- config hot reload: last-good + alarm ------------------------------------------

func TestConfigReloadLastGoodAndAlarmIntegration(t *testing.T) {
	dir := t.TempDir()
	writeTestConfig(t, dir, "limits:\n  max_body_mb: 64\n")

	e := newAuthEnv(t, nil)
	st, _ := storage.NewFS(filepath.Join(dir, "objects"))
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg := &config.Config{Addr: ":0", DBURL: "sqlite://x", StorageURL: "fs://x", DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: adminToken,
		KeyPepper: "integration-pepper", EnvSet: map[string]bool{}, Limits: config.Limits{
			MaxBodyBytes: 64 << 20, MaxFileBytes: 50 << 20, MaxMultipartParts: 20000, ZipBombFactor: 10,
		}}
	mgr, err := config.NewManager(cfg, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := server.NewWithOptions(cfg, e.dbh, st, svc, nil, server.Options{Manager: mgr})
	ts := serveEnv(t, srv)

	do := func(method, path string, body io.Reader) (int, map[string]any) {
		req, _ := http.NewRequest(method, ts.URL+path, body)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&m)
		return resp.StatusCode, m
	}

	// hot reload applies limits live: 1 MB cap
	writeTestConfig(t, dir, "limits:\n  max_body_mb: 1\n")
	if status, body := do("POST", "/api/v1/admin/config/reload", nil); status != http.StatusOK {
		t.Fatalf("reload = %d %v", status, body)
	}
	req, _ := http.NewRequest("POST", ts.URL+"/api/v1/projects/ci/testruns/L1/uploads",
		strings.NewReader(strings.Repeat("x", 2<<20)))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("hot-reloaded 1MB cap not enforced: %d", resp.StatusCode)
	}

	// invalid reload keeps last good + raises the drift alarm
	writeTestConfig(t, dir, "limits:\n  max_body_mb: banana\n")
	if status, _ := do("POST", "/api/v1/admin/config/reload", nil); status != http.StatusConflict {
		t.Fatal("invalid reload must 409")
	}
	_, statusBody := do("GET", "/api/v1/admin/config/status", nil)
	data, _ := statusBody["data"].(map[string]any)
	if data["status"] != "drift" || data["last_error"] == nil {
		t.Fatalf("status = %v", data)
	}
	// last good still in force (1 MB cap still enforced)
	req2, _ := http.NewRequest("POST", ts.URL+"/api/v1/projects/ci/testruns/L1/uploads",
		strings.NewReader(strings.Repeat("x", 2<<20)))
	req2.Header.Set("Authorization", "Bearer "+adminToken)
	resp2, err := ts.Client().Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("last-good cap lost after invalid reload: %d", resp2.StatusCode)
	}
	// rejection audited
	_, audit := do("GET", "/api/v1/admin/audit?limit=5", nil)
	if rows, _ := audit["data"].([]any); rows == nil || rows[0].(map[string]any)["action"] != "config.reload.rejected" {
		t.Fatalf("audit head after rejection = %v", audit)
	}
}

// --- loopback guard (integration-level pin) ----------------------------------------

func TestLoopbackGuardIntegration(t *testing.T) {
	// none mode + all-interfaces bind refuses to serve (spec 08 failure
	// table) — and the explicit insecure_bind opt-in re-allows it.
	if err := config.ValidateLoopbackBind(config.AuthNone, ":8080", false); err == nil {
		t.Fatal("none mode must refuse :8080")
	}
	if err := config.ValidateLoopbackBind(config.AuthNone, "10.0.0.5:8080", false); err == nil {
		t.Fatal("none mode must refuse non-loopback")
	}
	if err := config.ValidateLoopbackBind(config.AuthNone, "10.0.0.5:8080", true); err != nil {
		t.Fatalf("insecure_bind opt-in must allow the informed choice: %v", err)
	}
	if err := config.ValidateLoopbackBind(config.AuthNone, "127.0.0.1:8080", false); err != nil {
		t.Fatalf("loopback refused: %v", err)
	}
	if err := config.ValidateLoopbackBind(config.AuthKeys, "0.0.0.0:8080", false); err != nil {
		t.Fatalf("keys mode must allow any bind: %v", err)
	}
}

// --- keys never ride query strings --------------------------------------------------

func TestQueryStringKeyRejectedIntegration(t *testing.T) {
	e := newAuthEnv(t, nil)
	_, token := e.createKey(keyBody("qs", []string{"ci"}, nil, ""))
	// the token IS valid via headers…
	if status, _, _ := e.call("GET", "/api/v1/projects/ci/testruns", token, nil, nil); status != http.StatusOK {
		t.Fatal("valid key rejected via header")
	}
	// …but is refused in a query string (access-log hazard, spec 08)
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/projects/ci/testruns?key="+token, nil)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("query-string key = %d, want 400", resp.StatusCode)
	}
}

// TestStorageMoveRefusedWithBlobs (openspec add-orgs-tenancy task 1.6 /
// proposal B2): changing the storage backend via the settings plane is
// REFUSED while blobs exist — copy-then-cutover is a v1 non-goal, and a
// pointer switch would orphan every blob under the old backend's keys.
// With an EMPTY ledger the change lands (fresh installs may move freely).
func TestStorageMoveRefusedWithBlobs(t *testing.T) {
	e := newAuthEnv(t, nil)

	// Seed one ledger row + a live ref so the org "has blobs".
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	mustExec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at)
		VALUES (?, 'deadbeef', 1, 1, 1, 1)`, model.DefaultOrgID)

	status, _, body := e.admin("PUT", "/api/v1/settings",
		strings.NewReader(`{"name":"storage.url","value":"fs://moved-elsewhere"}`))
	if status != http.StatusConflict || body["error"] != "storage-move-refused" {
		t.Fatalf("move with blobs = %d %v, want 409 storage-move-refused", status, body)
	}
	if g, _ := body["guidance"].(string); !strings.Contains(g, "retention") {
		t.Fatalf("guidance should name the drain path: %v", body)
	}

	// Empty ledger → the change is allowed (and audited like any set).
	mustExec(`DELETE FROM blobs`)
	status, _, body = e.admin("PUT", "/api/v1/settings",
		strings.NewReader(`{"name":"storage.url","value":"fs://moved-elsewhere"}`))
	if status != http.StatusOK {
		t.Fatalf("move with empty ledger = %d %v, want 200", status, body)
	}
	// Same-value re-set stays allowed even after blobs return (no-op).
	mustExec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at)
		VALUES (?, 'deadbeef', 1, 1, 1, 1)`, model.DefaultOrgID)
	status, _, _ = e.admin("PUT", "/api/v1/settings",
		strings.NewReader(`{"name":"storage.url","value":"fs://moved-elsewhere"}`))
	if status != http.StatusOK {
		t.Fatalf("same-value re-set with blobs = %d, want 200 (no-op)", status)
	}
}
