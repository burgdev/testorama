// Plugin-plane integration tests (openspec: add-plugin-system, slice 2b):
// the registration API against a real server with the reference hello
// plugin (examples/plugins/hello) running as a real subprocess — token
// lifecycle (register/verify/rotate/revoke, shown-once), the ingest
// activation end-to-end (hello labels land + transform_chain recorded),
// operator disable/re-enable semantics, pepper persistence across a full
// server restart, heartbeat wiring, and the scope posture (plugins is an
// admin resource: read:* must NOT unlock it).
package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

const pluginAdminToken = "tor_plugin_admin_token_0123456789abcdef"

// helloBuildOnce builds the reference hello plugin binary once for the
// whole test binary (the internal/plugin suite's TestMain pattern).
var (
	helloBuildOnce sync.Once
	helloBuiltPath string
	helloBuildErr  error

	testPluginBuildOnce sync.Once
	testPluginBuiltPath string
	testPluginBuildErr  error
)

func buildHelloPlugin(t *testing.T) string {
	t.Helper()
	helloBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-server-hello-")
		if err != nil {
			helloBuildErr = err
			return
		}
		out := filepath.Join(dir, "hello")
		cmd := exec.Command("go", "build", "-o", out, "./examples/plugins/hello") //nolint:gosec // G204: the suite's own command, go build of this repository's plugin into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		cmd.Dir = filepath.Join("..", "..")
		if raw, err := cmd.CombinedOutput(); err != nil {
			helloBuildErr = fmt.Errorf("build hello: %w: %s", err, raw)
			return
		}
		helloBuiltPath = out
	})
	if helloBuildErr != nil {
		t.Fatal(helloBuildErr)
	}
	return helloBuiltPath
}

// buildTestPlugin builds the misbehaving test double (internal/plugin/
// testplugin) for server-level failure-path tests.
func buildTestPlugin(t *testing.T) string {
	t.Helper()
	testPluginBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-server-testplugin-")
		if err != nil {
			testPluginBuildErr = err
			return
		}
		out := filepath.Join(dir, "testplugin")
		cmd := exec.Command("go", "build", "-o", out, "./internal/plugin/testplugin") //nolint:gosec // G204: the suite's own command, go build of this repository's plugin into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		cmd.Dir = filepath.Join("..", "..")
		if raw, err := cmd.CombinedOutput(); err != nil {
			testPluginBuildErr = fmt.Errorf("build testplugin: %w: %s", err, raw)
			return
		}
		testPluginBuiltPath = out
	})
	if testPluginBuildErr != nil {
		t.Fatal(testPluginBuildErr)
	}
	return testPluginBuiltPath
}

// pluginEnv is one full server boot with the plugin plane live.
type pluginEnv struct {
	t          *testing.T
	url        string
	client     *http.Client
	dbh        *db.DB
	dbPath     string
	cfgDir     string
	pluginRoot string
	mgr        *config.Manager
	srv        *server.Server
	jobsCancel context.CancelFunc
}

// bootPluginEnv (re)boots a server over the given db file — the restart
// scenario reuses dbPath + cfgDir across two full generations.
// pluginsYAML "" = no plugins.yaml (subsystem off).
func bootPluginEnv(t *testing.T, dir, dbPath, pluginsYAML string, reuseDB *db.DB) *pluginEnv {
	t.Helper()
	ctx := context.Background()
	var d *db.DB
	if reuseDB != nil {
		d = reuseDB
	} else {
		var err error
		d, err = db.Open(ctx, "sqlite://"+dbPath)
		if err != nil {
			t.Fatalf("open db: %v", err)
		}
		if err := d.Migrate(ctx); err != nil {
			t.Fatalf("migrate: %v", err)
		}
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}

	// Plugin root: the reference hello plugin (manifest + binary).
	pluginRoot := filepath.Join(dir, "plugins")
	helloDir := filepath.Join(pluginRoot, "hello")
	if err := os.MkdirAll(helloDir, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := `id: testorama.hello
name: Hello plugin
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./hello
capabilities: [hook:results.transform, provider:results.format, provider:defects.template, hook:requests.gate]
formats: [hello.fmt]
transforms:
  - hook: transform_results
    fail: fail-open
`
	if err := os.WriteFile(filepath.Join(helloDir, "plugin.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(buildHelloPlugin(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(helloDir, "hello"), raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}

	cfgDir := filepath.Join(dir, "conf")
	if err := os.MkdirAll(cfgDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if pluginsYAML != "" {
		if err := os.WriteFile(filepath.Join(cfgDir, "plugins.yaml"), []byte(pluginsYAML), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + dbPath,
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		AuthMode:           config.AuthKeys,
		AdminToken:         pluginAdminToken,
		KeyPepper:          "plugin-it-pepper",
		ConfigDir:          cfgDir,
		Limits: config.Limits{
			MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10,
		},
	}
	mgr, err := config.NewManager(cfg, cfgDir, nil)
	if err != nil {
		t.Fatalf("config manager: %v", err)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	jobsCtx, jobsCancel := context.WithCancel(context.Background())
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{Manager: mgr, JobsCtx: jobsCtx})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		jobsCancel()               // plugin plane teardown (drain + reap)
		<-srv.WaitPluginTeardown() // teardown audit rows written before the server closes
		ts.Close()
		srv.Close() // fix-env-planes-close: the tus pool and the base-context loops end with the env too
	})
	return &pluginEnv{t: t, url: ts.URL, client: ts.Client(), dbh: d, dbPath: dbPath,
		cfgDir: cfgDir, pluginRoot: pluginRoot, mgr: mgr, srv: srv, jobsCancel: jobsCancel}
}

const defaultPluginsYAML = "enabled: true\ndir: %s\ndefaults:\n  timeout: 2s\n  fail: fail-open\n"

// call issues an admin-authenticated JSON request and decodes the body.
// token "" = the admin token; "-" = no auth header.
func (e *pluginEnv) call(method, path string, body any, token string) (int, map[string]any) {
	e.t.Helper()
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest(method, e.url+path, strings.NewReader(string(raw)))
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token == "" {
		token = pluginAdminToken
	}
	if token != "-" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// waitPluginState polls the status route until the plugin reaches want.
func (e *pluginEnv) waitPluginState(id, want string) map[string]any {
	e.t.Helper()
	var last map[string]any
	waitFor(e.t, 20*time.Second, "plugin "+id+" to reach state "+want, func() bool {
		code, out := e.call(http.MethodGet, "/api/v1/plugins/"+id, nil, "")
		last = out
		if code == 200 {
			if data, ok := out["data"].(map[string]any); ok && data["state"] == want {
				return true
			}
		}
		return false
	})
	code, out := e.call(http.MethodGet, "/api/v1/plugins/"+id, nil, "")
	if code != 200 {
		e.t.Fatalf("status after wait: %d %v", code, last)
	}
	data, _ := out["data"].(map[string]any)
	return data
}

// uploadResults posts one allure2-shaped result through the real ingest
// API (project batch lane, auto-resolve by ref).
func (e *pluginEnv) uploadResults(ref, uuid string) (int, map[string]any) {
	e.t.Helper()
	body := map[string]any{
		"historyId": "hist-" + uuid, "name": "login-" + uuid, "fullName": "Suite.login-" + uuid,
		"status": "passed",
		"labels": []map[string]any{{"name": "severity", "value": "critical"}},
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, e.url+"/api/v1/projects/demo/uploads?testrun_ref="+ref, strings.NewReader(string(raw)))
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+pluginAdminToken)
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// pluginLabels reads the plugin-label values across a testRun's results.
func (e *pluginEnv) pluginLabels(ref string) []string {
	e.t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(
		`SELECT l.value FROM test_labels l
		 JOIN test_results r ON r.id = l.result_id
		 JOIN testruns t ON t.id = r.testrun_id
		 WHERE t.external_ref = ? AND l.name = 'plugin'`), ref)
	if err != nil {
		e.t.Fatalf("labels query: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		e.t.Fatalf("plugin labels: %v", err)
	}
	return out
}

func (e *pluginEnv) transformChain(ref string) string {
	e.t.Helper()
	var chain string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT transform_chain FROM testruns WHERE external_ref = ?`), ref).Scan(&chain); err != nil {
		e.t.Fatalf("chain query: %v", err)
	}
	return chain
}

func scopeStrings(in []any) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if v, ok := s.(string); ok {
			out = append(out, v)
		}
	}
	return out
}

// --- tests -------------------------------------------------------------------------

func TestPluginsOffAnswers503(t *testing.T) {
	dir := t.TempDir()
	env := bootPluginEnv(t, dir, filepath.Join(dir, "test.db"), "", nil)
	code, out := env.call(http.MethodPost, "/api/v1/plugins", map[string]any{"id": "x.y", "scopes": []string{"read:*"}}, "")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("register with plugins off: %d %v", code, out)
	}
	if code, out = env.call(http.MethodGet, "/api/v1/plugins", nil, ""); code != http.StatusServiceUnavailable {
		t.Fatalf("list with plugins off: %d %v", code, out)
	}
}

func TestPluginsRegistrationLifecycle(t *testing.T) {
	dir := t.TempDir()
	env := bootPluginEnv(t, dir, filepath.Join(dir, "test.db"), fmt.Sprintf(defaultPluginsYAML, filepath.Join(dir, "plugins")), nil)
	env.waitPluginState("testorama.hello", "running")

	// Register: token shown exactly once.
	code, out := env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "testorama.hello", "scopes": []string{"results:read"}}, "")
	if code != http.StatusCreated {
		t.Fatalf("register: %d %v", code, out)
	}
	tok1, _ := out["data"].(map[string]any)["token"].(string)
	if !strings.HasPrefix(tok1, "torp_") {
		t.Fatalf("token shape: %q", tok1)
	}

	// Verify resolves identity + scopes.
	code, out = env.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok1}, "")
	if code != 200 {
		t.Fatalf("verify: %d %v", code, out)
	}
	if id, _ := out["data"].(map[string]any)["id"].(string); id != "testorama.hello" {
		t.Fatalf("verify identity: %v", out)
	}

	// The status view NEVER carries the raw token — and DOES carry the
	// plane-level audit-drop counter (review finding 4: drops surfaced).
	code, out = env.call(http.MethodGet, "/api/v1/plugins", nil, "")
	if code != 200 {
		t.Fatalf("list: %d", code)
	}
	if raw, _ := json.Marshal(out); strings.Contains(string(raw), tok1) {
		t.Fatal("raw token must never appear in any listing")
	}
	if a, ok := out["audit"].(map[string]any); !ok {
		t.Fatal("list must surface the plane-level audit view")
	} else if _, ok := a["dropped"]; !ok {
		t.Fatal("audit view must carry the dropped counter")
	}

	// Re-register rotates: old token dead, new one live.
	code, out = env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "testorama.hello", "scopes": []string{"results:write"}}, "")
	if code != http.StatusCreated {
		t.Fatalf("re-register: %d %v", code, out)
	}
	tok2, _ := out["data"].(map[string]any)["token"].(string)
	if tok2 == tok1 {
		t.Fatal("rotation must mint a fresh token")
	}
	if code, _ = env.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok1}, ""); code != 404 {
		t.Fatalf("rotated-away token must fail verify: %d", code)
	}
	if code, _ = env.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok2}, ""); code != 200 {
		t.Fatalf("new token must verify: %d", code)
	}

	// Rotate endpoint keeps the grant when scopes are omitted.
	code, out = env.call(http.MethodPost, "/api/v1/plugins/testorama.hello/token", map[string]any{}, "")
	if code != 200 {
		t.Fatalf("rotate: %d %v", code, out)
	}
	tok3, _ := out["data"].(map[string]any)["token"].(string)
	code, out = env.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok3}, "")
	if code != 200 {
		t.Fatalf("rotated token must verify: %d", code)
	}
	if scopes := scopeStrings(toAny(out["data"].(map[string]any)["scopes"])); len(scopes) != 1 || scopes[0] != "results:write" {
		t.Fatalf("rotate must keep the grant: %v", scopes)
	}

	// God-scope registrations are mint-rejected.
	if code, _ = env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "testorama.evil", "scopes": []string{"results:*"}}, ""); code != 400 {
		t.Fatalf("god scope must 400: %d", code)
	}

	// Registration with a dir OUTSIDE the plugin root is refused (the API
	// must never aim the host at arbitrary executables).
	if code, _ = env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "testorama.hello", "scopes": []string{"read:*"},
			"dir": env.cfgDir}, ""); code != 400 {
		t.Fatalf("dir outside root must 400: %d", code)
	}

	// Registering a dir WITHOUT an id is rejected UP FRONT (review
	// finding 5): the id is the binding — the dir gate must never
	// validate a manifest first and only then die at the mint gate.
	code, out = env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"scopes": []string{"read:*"},
			"dir": filepath.Join(env.pluginRoot, "hello")}, "")
	if code != 400 {
		t.Fatalf("dir-only registration must 400: %d %v", code, out)
	}
	if msg, _ := out["message"].(string); !strings.Contains(msg, "id") {
		t.Fatalf("dir-only rejection must name the missing id: %v", out)
	}
	// Same up-front refusal without any dir to validate.
	if code, _ = env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"scopes": []string{"read:*"}}, ""); code != 400 {
		t.Fatalf("id-less registration must 400: %d", code)
	}

	// Revoke → verify 404s; unregister of an unregistered id 404s.
	if code, _ = env.call(http.MethodDelete, "/api/v1/plugins/testorama.hello/token", nil, ""); code != 200 {
		t.Fatalf("revoke: %d", code)
	}
	if code, _ = env.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok3}, ""); code != 404 {
		t.Fatalf("revoked token must fail verify: %d", code)
	}
	if code, _ = env.call(http.MethodDelete, "/api/v1/plugins/testorama.nope", nil, ""); code != 404 {
		t.Fatalf("unknown unregister must 404: %d", code)
	}
}

func toAny(v any) []any {
	if a, ok := v.([]any); ok {
		return a
	}
	return nil
}

// blockPluginPepperPersist installs SQLite triggers that ABORT any write
// of the plugins.token_pepper settings row — the "unpersistable pepper"
// failure (a read-only settings store) without breaking any other write:
// alarms and audit rows must still land while the pepper cannot.
func blockPluginPepperPersist(t *testing.T, d *db.DB) {
	t.Helper()
	for _, stmt := range []string{
		`CREATE TRIGGER block_plugin_pepper_ins BEFORE INSERT ON settings
		 WHEN NEW.name = 'plugins.token_pepper'
		 BEGIN SELECT RAISE(ABORT, 'pepper persist blocked for test'); END`,
		`CREATE TRIGGER block_plugin_pepper_upd BEFORE UPDATE ON settings
		 WHEN NEW.name = 'plugins.token_pepper'
		 BEGIN SELECT RAISE(ABORT, 'pepper persist blocked for test'); END`,
	} {
		if _, err := d.Write.ExecContext(context.Background(), stmt); err != nil {
			t.Fatalf("install pepper block: %v", err)
		}
	}
}

func unblockPluginPepperPersist(t *testing.T, d *db.DB) {
	t.Helper()
	for _, stmt := range []string{
		`DROP TRIGGER block_plugin_pepper_ins`,
		`DROP TRIGGER block_plugin_pepper_upd`,
	} {
		if _, err := d.Write.ExecContext(context.Background(), stmt); err != nil {
			t.Fatalf("drop pepper block: %v", err)
		}
	}
}

func countRows(t *testing.T, d *db.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(query), args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return n
}

// TestPluginsScopePosture: plugins is an ADMIN resource (auth role table)
// — neither a viewer wildcard key nor an ingest key reaches the surface;
// an explicitly granted plugins:read key reads but cannot write — and,
// since the fix-round instance-plane law (add-audit-fixes-4 MUST-1),
// NO key reaches the registry: every operator-minted key is
// org-stamped (the default-org clamp), and the plugin plane (registry
// + credential minting) answers to instance principals only. The
// operator's own legs in the surrounding tests are the control.
func TestPluginsScopePosture(t *testing.T) {
	dir := t.TempDir()
	env := bootPluginEnv(t, dir, filepath.Join(dir, "test.db"), fmt.Sprintf(defaultPluginsYAML, filepath.Join(dir, "plugins")), nil)
	env.waitPluginState("testorama.hello", "running")

	mkKey := func(name string, scopes []string) string {
		code, out := env.call(http.MethodPost, "/api/v1/admin/keys",
			map[string]any{"name": name, "scopes": scopes}, "")
		if code != 201 {
			t.Fatalf("create key %s: %d %v", name, code, out)
		}
		tok, _ := out["token"].(string)
		return tok
	}
	viewer := mkKey("viewer", []string{"read:*"})
	ci := mkKey("ci", []string{"results:write"})
	reader := mkKey("plugin-reader", []string{"plugins:read"})

	for _, tok := range []string{viewer, ci} {
		if code, _ := env.call(http.MethodGet, "/api/v1/plugins", nil, tok); code != 403 {
			t.Fatalf("non-plugin key must not list plugins: %d", code)
		}
		if code, _ := env.call(http.MethodPost, "/api/v1/plugins",
			map[string]any{"id": "x.y", "scopes": []string{"read:*"}}, tok); code != 403 {
			t.Fatalf("non-plugin key must not register: %d", code)
		}
	}
	if code, body := env.call(http.MethodGet, "/api/v1/plugins", nil, reader); code != 403 {
		t.Fatalf("plugins:read key list = %d, want the instance-plane 403", code)
	} else if !strings.Contains(fmt.Sprint(body), "instance-plane-only") {
		t.Fatalf("plugins:read list refusal = %v, want the instance-plane-only shape", body)
	}
	if code, _ := env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "x.y", "scopes": []string{"read:*"}}, reader); code != 403 {
		t.Fatalf("plugins:read key must not write: %d", code)
	}
	// The instance-plane CONTROL: the operator token drives the plane.
	if code, _ := env.call(http.MethodGet, "/api/v1/plugins", nil, ""); code != 200 {
		t.Fatalf("operator plugins list = %d — the instance plane must stay open", code)
	}
	// No auth at all: 401 (the middleware, before any handler).
	if code, _ := env.call(http.MethodGet, "/api/v1/plugins", nil, "-"); code != 401 {
		t.Fatalf("anonymous must 401: %d", code)
	}
}

// TestPluginsTransformE2E: register → ingest a fixture batch through the
// HTTP API → the hello plugin's label lands and the executed chain is
// recorded on the testRun; disabling the plugin shortens the chain
// (fail-open: batches keep flowing, no plugin label); re-enable restores.
func TestPluginsTransformE2E(t *testing.T) {
	dir := t.TempDir()
	env := bootPluginEnv(t, dir, filepath.Join(dir, "test.db"), fmt.Sprintf(defaultPluginsYAML, filepath.Join(dir, "plugins")), nil)
	env.waitPluginState("testorama.hello", "running")

	// Register the plugin first (the full production flow: register →
	// token verify → ingest).
	code, out := env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "testorama.hello", "scopes": []string{"results:read"}}, "")
	if code != http.StatusCreated {
		t.Fatalf("register: %d %v", code, out)
	}
	tok, _ := out["data"].(map[string]any)["token"].(string)
	if code, _ = env.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok}, ""); code != 200 {
		t.Fatalf("verify minted token: %d", code)
	}

	if code, out = env.uploadResults("plug-e2e", "r1"); code != 200 && code != 201 {
		t.Fatalf("upload 1: %d %v", code, out)
	}
	waitFor(t, 10*time.Second, "hello label to land", func() bool {
		return containsStr(env.pluginLabels("plug-e2e"), "testorama.hello")
	})
	chain := env.transformChain("plug-e2e")
	if !strings.Contains(chain, `"kind":"plugin","id":"testorama.hello"`) {
		t.Fatalf("recorded chain must name the plugin lane: %s", chain)
	}

	// Disable: batches keep flowing (fail-open), no plugin label.
	if code, out := env.call(http.MethodPost, "/api/v1/plugins/testorama.hello/disable", nil, ""); code != 200 {
		t.Fatalf("disable: %d %v", code, out)
	}
	env.waitPluginState("testorama.hello", "disabled")
	if code, out := env.uploadResults("plug-e2e", "r2"); code != 200 && code != 201 {
		t.Fatalf("upload 2 (disabled): %d %v — fail-open must keep ingest flowing", code, out)
	}
	waitFor(t, 10*time.Second, "disabled plugin to add no labels", func() bool {
		return len(env.pluginLabels("plug-e2e")) == 1 // only the first batch's label
	})

	// Re-enable: label returns on the next batch.
	if code, out := env.call(http.MethodPost, "/api/v1/plugins/testorama.hello/enable", nil, ""); code != 200 {
		t.Fatalf("enable: %d %v", code, out)
	}
	env.waitPluginState("testorama.hello", "running")
	if code, out := env.uploadResults("plug-e2e", "r3"); code != 200 && code != 201 {
		t.Fatalf("upload 3 (re-enabled): %d %v", code, out)
	}
	waitFor(t, 10*time.Second, "re-enabled plugin to label again", func() bool {
		return len(env.pluginLabels("plug-e2e")) >= 2
	})

	// Health probe (running plugin) + audit trail carrying the admin rows.
	if code, out := env.call(http.MethodGet, "/api/v1/plugins/testorama.hello/health", nil, ""); code != 200 {
		t.Fatalf("health: %d %v", code, out)
	}
	code, out = env.call(http.MethodGet, "/api/v1/admin/audit?limit=500", nil, "")
	if code != 200 {
		t.Fatalf("audit: %d", code)
	}
	raw, _ := json.Marshal(out)
	for _, want := range []string{"plugin.register", "plugin.started", "plugin.api_disabled", "plugin.api_enabled", "plugin.disable", "plugin.enable"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("audit trail must carry %q", want)
		}
	}
}

// TestPluginsFailClosedHungPlugin: a fail-closed transform plugin that
// never answers rejects the batch whole (409, nothing indexed) through
// the full server — the per-plugin plugins.yaml overrides (env, timeout,
// fail) ride the same generation the admin API sees.
func TestPluginsFailClosedHungPlugin(t *testing.T) {
	dir := t.TempDir()
	pluginRoot := filepath.Join(dir, "plugins")
	// hello (fail-open) AND a hung fail-closed testplugin in one root.
	helloDir := filepath.Join(pluginRoot, "hello")
	if err := os.MkdirAll(helloDir, 0o750); err != nil {
		t.Fatal(err)
	}
	helloYAML := `id: testorama.hello
name: Hello plugin
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./hello
capabilities: [hook:results.transform, provider:results.format, provider:defects.template, hook:requests.gate]
formats: [hello.fmt]
transforms:
  - hook: transform_results
    fail: fail-open
`
	if err := os.WriteFile(filepath.Join(helloDir, "plugin.yaml"), []byte(helloYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	helloBin, err := os.ReadFile(buildHelloPlugin(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(helloDir, "hello"), helloBin, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}
	tpDir := filepath.Join(pluginRoot, "hung")
	if err := os.MkdirAll(tpDir, 0o750); err != nil {
		t.Fatal(err)
	}
	tpYAML := `id: testorama.testplugin
name: Hung
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./testplugin
capabilities: [hook:results.transform, provider:results.format, provider:defects.template, hook:requests.gate]
formats: [hello.fmt]
transforms:
  - hook: transform_results
    fail: fail-closed
`
	if err := os.WriteFile(filepath.Join(tpDir, "plugin.yaml"), []byte(tpYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	tpBin, err := os.ReadFile(buildTestPlugin(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tpDir, "testplugin"), tpBin, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}
	pluginsYAML := "enabled: true\ndir: " + pluginRoot + "\ndefaults:\n  timeout: 2s\n  fail: fail-open\nplugins:\n  - id: testorama.testplugin\n    env:\n      TESTPLUGIN_MODE: hang\n    timeout: 1s\n    fail: fail-closed\n"
	env := bootPluginEnv(t, dir, filepath.Join(dir, "test.db"), pluginsYAML, nil)
	env.waitPluginState("testorama.hello", "running")
	env.waitPluginState("testorama.testplugin", "running")

	// The batch rides both lanes; hello answers, hung never does — the
	// fail-closed plugin rejects the whole batch with 409. Three batches
	// ride the hang streak to the breaker (threshold 3).
	for i := 0; i < 3; i++ {
		code, out := env.uploadResults("plug-closed", fmt.Sprintf("h%d", i))
		if code != 409 {
			t.Fatalf("hung fail-closed plugin must 409 the batch (upload %d): %d %v", i, code, out)
		}
	}
	// Nothing indexed: no labels, no testRun row for the ref.
	if labels := env.pluginLabels("plug-closed"); len(labels) != 0 {
		t.Fatalf("fail-closed batch must not index: %v", labels)
	}
	var n int
	if err := env.dbh.Read.QueryRowContext(context.Background(), env.dbh.Rebind(
		`SELECT COUNT(*) FROM testruns WHERE external_ref = ?`), "plug-closed").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("fail-closed batch must leave no testRun: %d", n)
	}
	// The hung plugin's timeouts feed the breaker (visible in status).
	waitFor(t, 15*time.Second, "hang streak to reach the breaker", func() bool {
		code, out := env.call(http.MethodGet, "/api/v1/plugins/testorama.testplugin", nil, "")
		if code != 200 {
			return false
		}
		data, _ := out["data"].(map[string]any)
		return data["state"] == "disabled"
	})
}

// TestPluginsPepperSurvivesRestart: tokens minted on one server boot
// verify on the NEXT — the pepper resolves env → settings →
// generated-and-PERSISTED, never a per-boot random.
func TestPluginsPepperSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	env := bootPluginEnv(t, dir, dbPath, fmt.Sprintf(defaultPluginsYAML, filepath.Join(dir, "plugins")), nil)
	env.waitPluginState("testorama.hello", "running")
	code, out := env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "testorama.hello", "scopes": []string{"results:read"}}, "")
	if code != http.StatusCreated {
		t.Fatalf("register: %d %v", code, out)
	}
	tok, _ := out["data"].(map[string]any)["token"].(string)

	// The generated pepper is a secret settings row: the value never
	// renders through the settings API.
	code, out = env.call(http.MethodGet, "/api/v1/settings", nil, "")
	if code != 200 {
		t.Fatalf("settings: %d", code)
	}
	if data, ok := out["data"].([]any); ok {
		for _, r := range data {
			if m, ok := r.(map[string]any); ok {
				if n, _ := m["name"].(string); n == "plugins.token_pepper" {
					if v, has := m["value"]; has && v != "" {
						t.Fatalf("pepper value leaked through the settings API: %v", v)
					}
				}
			}
		}
	}

	// Full teardown, then a fresh server over the SAME db + config dir.
	env.jobsCancel()
	<-env.srv.WaitPluginTeardown() // plane settled: processes reaped, teardown audit rows written
	if err := env.dbh.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	env2 := bootPluginEnv(t, dir, dbPath, fmt.Sprintf(defaultPluginsYAML, filepath.Join(dir, "plugins")), nil)
	env2.waitPluginState("testorama.hello", "running")
	if code, _ = env2.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok}, ""); code != 200 {
		t.Fatalf("token minted before the restart must verify after it: %d", code)
	}
	// A token minted AFTER the restart verifies too (pepper reused, not
	// rotated): the second generation honors the persisted settings row.
	code, out = env2.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "testorama.hello", "scopes": []string{"read:*"}}, "")
	if code != http.StatusCreated {
		t.Fatalf("re-register after restart: %d %v", code, out)
	}
	tok2, _ := out["data"].(map[string]any)["token"].(string)
	if code, _ = env2.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok2}, ""); code != 200 {
		t.Fatalf("post-restart token must verify: %d", code)
	}
}

// TestPluginsPepperFailClosedReloadCycle (review finding 1): boot with
// an UNPERSISTABLE pepper stays FULLY off (503 with the reason, plugins.off
// alarm, nothing spawned); a config reload RETRIES the pepper — succeed →
// fully on (off alarm superseded by plugins.on), fail → still fully off.
// The half-on state — subprocesses attached while the admin surface 503s
// with an EMPTY reason — must be impossible.
func TestPluginsPepperFailClosedReloadCycle(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	blockPluginPepperPersist(t, d)
	env := bootPluginEnv(t, dir, dbPath, fmt.Sprintf(defaultPluginsYAML, filepath.Join(dir, "plugins")), d)

	// Boot: fully OFF, and the 503 carries the pepper reason.
	code, out := env.call(http.MethodGet, "/api/v1/plugins", nil, "")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("boot with unpersistable pepper: %d %v", code, out)
	}
	if msg, _ := out["message"].(string); !strings.Contains(msg, "pepper") {
		t.Fatalf("boot 503 must carry the pepper reason (never empty): %q", msg)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM event_outbox WHERE event_type = 'plugins.off'`); n != 1 {
		t.Fatalf("boot alarm: %d plugins.off events, want 1", n)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM settings WHERE name = 'plugins.token_pepper'`); n != 0 {
		t.Fatalf("unpersistable pepper must leave no settings row: %d", n)
	}
	// Fully off also means NOTHING spawned: no host lifecycle audit rows.
	if n := countRows(t, d, `SELECT COUNT(*) FROM audit_log WHERE action LIKE 'plugin.%'`); n != 0 {
		t.Fatalf("no plugin process may exist while off: %d lifecycle rows", n)
	}

	// Reload with the pepper STILL unpersistable: stays fully off, the
	// alarm re-fires (one per failed attempt — the rejected-reload
	// pattern), still nothing spawned, still no half-on 503.
	if _, err := env.mgr.Reload(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	code, out = env.call(http.MethodGet, "/api/v1/plugins", nil, "")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("reload with unpersistable pepper must stay off: %d %v", code, out)
	}
	if msg, _ := out["message"].(string); !strings.Contains(msg, "pepper") {
		t.Fatalf("post-failed-reload 503 must carry the pepper reason: %q", msg)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM event_outbox WHERE event_type = 'plugins.off'`); n != 2 {
		t.Fatalf("failed reload re-alarms: %d plugins.off events, want 2", n)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM audit_log WHERE action LIKE 'plugin.%'`); n != 0 {
		t.Fatalf("failed reload must not spawn: %d lifecycle rows", n)
	}

	// Recovery: the settings store becomes writable; the next reload
	// resolves the pepper and the plane comes FULLY on — no restart.
	unblockPluginPepperPersist(t, d)
	if _, err := env.mgr.Reload(); err != nil {
		t.Fatalf("recovery reload: %v", err)
	}
	env.waitPluginState("testorama.hello", "running")
	code, out = env.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "testorama.hello", "scopes": []string{"results:read"}}, "")
	if code != http.StatusCreated {
		t.Fatalf("register after recovery: %d %v", code, out)
	}
	tok, _ := out["data"].(map[string]any)["token"].(string)
	if code, _ = env.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok}, ""); code != 200 {
		t.Fatalf("verify after recovery: %d", code)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM settings WHERE name = 'plugins.token_pepper'`); n != 1 {
		t.Fatalf("recovered pepper must be persisted: %d rows", n)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM event_outbox WHERE event_type = 'plugins.on'`); n != 1 {
		t.Fatalf("recovery must supersede the off alarm: %d plugins.on events, want 1", n)
	}
}

// TestPluginsPepperConcurrentFirstBoot (review finding 2): two server
// processes over one database race the FIRST pepper generation —
// insert-if-absent + re-read must converge BOTH on the winner's pepper;
// last-write-wins would silently invalidate every token the loser minted.
func TestPluginsPepperConcurrentFirstBoot(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	d, err := db.Open(ctx, "sqlite://"+dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	blockPluginPepperPersist(t, d) // both boots fail to persist: no pepper yet
	dirA, dirB := t.TempDir(), t.TempDir()
	envA := bootPluginEnv(t, dirA, dbPath, fmt.Sprintf(defaultPluginsYAML, filepath.Join(dirA, "plugins")), d)
	envB := bootPluginEnv(t, dirB, dbPath, fmt.Sprintf(defaultPluginsYAML, filepath.Join(dirB, "plugins")), d)
	for _, e := range []*pluginEnv{envA, envB} {
		if code, _ := e.call(http.MethodGet, "/api/v1/plugins", nil, ""); code != http.StatusServiceUnavailable {
			t.Fatalf("blocked boot must leave the plane off: %d", code)
		}
	}

	unblockPluginPepperPersist(t, d)
	// Race the two resolutions: both reload concurrently, both generate a
	// candidate pepper, exactly one INSERT wins.
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, e := range []*pluginEnv{envA, envB} {
		env := e
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if _, err := env.mgr.Reload(); err != nil {
				env.t.Errorf("reload: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()

	// Convergence: exactly ONE pepper row, both planes fully on.
	if n := countRows(t, d, `SELECT COUNT(*) FROM settings WHERE name = 'plugins.token_pepper'`); n != 1 {
		t.Fatalf("concurrent first boot must leave exactly one pepper row: %d", n)
	}
	envA.waitPluginState("testorama.hello", "running")
	envB.waitPluginState("testorama.hello", "running")
	// The convergence proof: a token minted by process A verifies on
	// process B — both hash under the same (winning) pepper.
	code, out := envA.call(http.MethodPost, "/api/v1/plugins",
		map[string]any{"id": "testorama.hello", "scopes": []string{"results:read"}}, "")
	if code != http.StatusCreated {
		t.Fatalf("register on A: %d %v", code, out)
	}
	tok, _ := out["data"].(map[string]any)["token"].(string)
	if code, _ := envB.call(http.MethodPost, "/api/v1/plugins/verify", map[string]any{"token": tok}, ""); code != 200 {
		t.Fatalf("token minted by A must verify on B (converged pepper): %d", code)
	}
}

// TestPluginsHeartbeatWiring: with the heartbeat interval configured
// (env), probes land on the status surface (health view) and the audit
// trail carries plugin.heartbeat rows.
func TestPluginsHeartbeatWiring(t *testing.T) {
	t.Setenv("TESTORAMA_PLUGIN_HEARTBEAT", "1s")
	dir := t.TempDir()
	env := bootPluginEnv(t, dir, filepath.Join(dir, "test.db"), fmt.Sprintf(defaultPluginsYAML, filepath.Join(dir, "plugins")), nil)
	env.waitPluginState("testorama.hello", "running")
	waitFor(t, 15*time.Second, "heartbeat health view to land", func() bool {
		code, out := env.call(http.MethodGet, "/api/v1/plugins/testorama.hello", nil, "")
		if code != 200 {
			return false
		}
		data, _ := out["data"].(map[string]any)
		h, ok := data["health"].(map[string]any)
		return ok && h["status"] == "ok"
	})
	code, out := env.call(http.MethodGet, "/api/v1/admin/audit?limit=500", nil, "")
	if code != 200 {
		t.Fatalf("audit: %d", code)
	}
	raw, _ := json.Marshal(out)
	if !strings.Contains(string(raw), "plugin.heartbeat") {
		t.Fatal("audit trail must carry plugin.heartbeat rows")
	}
}
