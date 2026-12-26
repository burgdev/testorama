package server_test

// it_detectors_test.go — the JS detector authoring surface's CONTRACT
// (openspec add-js-detector-runtime, task 9 — Zone D + E) against the
// REAL service: server.go's initTriage hands *triage.Service to the port
// (SetJSDetectorService — the seam), so every verb below runs the real
// authorship ACL (the fresh access resolver), the real four-part key and
// immutable generations, the real two-pass preview, the real activation
// with its outbox event. The handlers' own gates are real as before: the
// tenancy probe reads the DB, the scope floor is the middleware's, the
// audit rows land in audit_log, the activation's outbox row is routed by
// the live notify router.
//
// THE ENGINE: the preview and the seed job run on the REAL CPU pool over
// the REAL sandbox — the static server binary, built the way the recipe
// ships it (jsSandboxBinary) and re-exec'd as the sandbox-worker child.
// A `go test` binary cannot be that child (race-instrumented and
// cgo-linked it cannot start under the worker's address-space ceiling,
// and the pool refuses a child whose limits are not in force), so the
// service's runner seam (triage.Settings.JSRunner) carries a ROUTER:
// the real pool by default, swapped only where a law can be provoked by
// no lawful script —
//   - THE 422: a position-dependent runner. The real engine is pure by
//     construction (a fresh runtime per result; the purity layer makes
//     an impure script throw), so a genuine script that answers by batch
//     position does not exist; the double stands in for the engine bug
//     the shuffled pass exists to catch, and the verdict (two passes,
//     the comparison, the report) is the real domain's.
//   - THE 429: a gate in front of the real pool holds the first preview
//     in flight so the second one deterministically meets the org's
//     slot.
//
// THE ORACLES (the spec's scenarios of "The detector HTTP contracts,
// preview, and activation" + "Detector authorship ACL" + "The JS runtime
// kill switch"):
//   - the auth table: 8 routes, project-settings:read|write on KindProject
//   - the scope floor: a developer's writes 403 at the middleware
//   - the tenancy probe: ONE 404 for foreign / unknown / malformed /
//     soft-deleted ids; the DET- badge resolves to the full id
//   - the real authorship ladder: the owner authors org + space +
//     project; a project maintainer exactly that project; an ungrouped
//     project has no space tier; a developer nothing
//   - the blind 403: the same bytes for a nonexistent and a live slug
//   - the kill switch: the four writes 409 naming triage.js_detectors,
//     reads 200
//   - the lifecycle on the real sandbox: create → draft → preview →
//     activate → THE KEYS STORED under (row id, c<codeHash>.e<engineVer>.
//     g<marker>) by the seed job
//   - the preview: 200 (counts, samples, verdict) | 422 (the two keys)
//     | 429 (Retry-After, detector_preview_rate_limited); the three zero
//     causes read apart on the real sandbox (a draft that does not
//     compile, one that throws, one that declines); the samples and the
//     mismatch LINK (resultId + testrunId + caseId)
//   - the listing carries the switch (capabilities.runtime — true here,
//     false in TestJSDetectorKillSwitch) and each row's active identity
//     (the active code hash + the engine version — never a detail read
//     per row); the activation moves the row's updated_at (the listing's
//     "last update")
//   - the activation: the audit row + the org-admin notification land
//     (the owner's subscription routes; a content role's is skipped); a
//     drifted author's activation is refused and the draft stays
//   - the display law: displayId = DET-<last7> everywhere
//
// TestJSDetectorUnwiredFallback keeps the pre-wiring guard: SetJSDetectorService(nil)
// restores the fallback's shape — and proves the default is no longer it.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/jsdetector"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/notify"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/script"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/triage"
)

const (
	// jsKeyScript is a lawful, pure detector: the key is the message.
	jsKeyScript = `function key(r) { return 'k:' + JSON.parse(r).message; }`
	jsPolicyKey = "fingerprint_policy"
)

// --- the runner seam: the real sandbox behind a swappable router -------------------

// jsRunFunc is one runner implementation's body.
type jsRunFunc func(ctx context.Context, job script.Job) (*script.Batch, error)

// jsRunnerRouter is the service's runner (triage.Settings.JSRunner): by
// default the real CPU pool over the static sandbox binary; a test may
// swap the function for one leg. Close ends the real pool (the service's
// Close calls it).
type jsRunnerRouter struct {
	inner atomic.Pointer[jsRunFunc]
	pool  *script.Pool
}

func (r *jsRunnerRouter) Run(ctx context.Context, job script.Job) (*script.Batch, error) {
	return (*r.inner.Load())(ctx, job)
}

func (r *jsRunnerRouter) use(fn jsRunFunc) { r.inner.Store(&fn) }

func (r *jsRunnerRouter) Close() error {
	if r.pool != nil {
		return r.pool.Close()
	}
	return nil
}

// jsEnv is an authEnv whose server runs with the JS runtime switch set
// and the runner router installed.
type jsEnv struct {
	*authEnv
	router *jsRunnerRouter
}

// newJSDetectorEnv boots the server with the kill switch on or off and
// fast triage loops (the seed job's sweep discovers an activation within
// a few ticks). The cleanup order is LIFO: cancel the consumer, close
// the HTTP listener, close the server (the triage service ends the
// sandbox pool — every worker child exits), then the database — the test
// env's law (listener, server, database) through serveEnv.
func newJSDetectorEnv(t *testing.T, on bool) *jsEnv {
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
	settings := triage.DefaultSettings()
	settings.PollInterval = 40 * time.Millisecond
	settings.SweepInterval = 80 * time.Millisecond
	settings.JSDetectors = &on // the kill switch, set explicitly either way
	router := &jsRunnerRouter{}
	noop := jsRunFunc(func(context.Context, script.Job) (*script.Batch, error) {
		return nil, fmt.Errorf("no runner installed")
	})
	router.use(noop)
	settings.JSRunner = router
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	triCtx, cancel := context.WithCancel(context.Background())
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{
		Triage:       &settings,
		TriageCtx:    triCtx,
		IPRatePerMin: -1, // poll loops exceed the 120/min pre-auth cap
	})
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	t.Cleanup(cancel) // runs FIRST: the consumer stops before the pools close
	e := &jsEnv{authEnv: &authEnv{ts: ts, dbh: d, client: ts.Client(), t: t, srv: srv}, router: router}
	// FIRST-USER BOOTSTRAP ABSORBER (it_auth_test.go): instance_admin + org
	// owner — the author of every tier.
	if status, _, body := e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "env.installer", "password": "password-one"}), nil); status != http.StatusCreated {
		t.Fatalf("bootstrap absorber: %d %v", status, body)
	}
	return e
}

// realSandbox points the router at the REAL CPU pool over the static
// sandbox binary (jsSandboxBinary) — the production path, end to end.
func (e *jsEnv) realSandbox(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the sandbox needs kernel limits: linux or darwin")
	}
	pool, err := script.NewPool(script.Options{Workers: 2,
		WorkerCommand: []string{jsSandboxBinary(t), script.WorkerSubcommand}})
	if err != nil {
		t.Fatal(err)
	}
	e.router.pool = pool
	e.router.use(pool.Run)
}

// jsSandboxBinary builds the static server binary into the test's temp
// dir — THE WAY THE RECIPE SHIPS IT (justfile _build-srv: CGO_ENABLED=0,
// the srv tags, the no-dist overlay, stripped). It is the pool's worker
// argv: a `go test` binary cannot start under the worker's address-space
// ceiling, and the pool refuses a child whose limits are not in force.
// The build cache makes a warm run sub-second.
func jsSandboxBinary(t *testing.T) string {
	t.Helper()
	// go test runs in the package's directory: the root is two up
	// (openspec improve-build-time, R2). The overlay below must name the
	// REAL bridge file: a key that names none replaces nothing, and the
	// binary silently embeds the built web app.
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("repo root %q missing go.mod: %v", root, err)
	}
	stub := filepath.Join(t.TempDir(), "dist_none.go")
	if err := os.WriteFile(stub, []byte("package web\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ov := filepath.Join(t.TempDir(), "overlay.json")
	body := fmt.Sprintf(`{"Replace":{%q:%q}}`, filepath.Join(root, "web", "distembed_gen.go"), stub)
	if err := os.WriteFile(ov, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "testo-server")
	// audited — this module's own sources under an overlay this test wrote: no test input reaches the toolchain
	cmd := exec.CommandContext(t.Context(), "go", "build", "-overlay", ov, "-trimpath", "-tags", "srv nostyle", //nolint:gosec // see the comment above
		"-ldflags=-s -w", "-o", bin, "github.com/burgdev/testorama/cmd/testorama-srv")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build the static srv binary: %v: %s", err, out)
	}
	return bin
}

// --- fixtures ---------------------------------------------------------------------------

// jsSeedFailure inserts one result with its run and case rows directly.
func jsSeedFailure(t *testing.T, e *jsEnv, project, run, result, testCase, status, message string) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UnixMilli()
	for _, s := range []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES (?, ?, ?)`, []any{run, project, now}},
		{`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES (?, ?, ?, 'history-id', ?, ?, ?)`, []any{testCase, project, "sk-" + testCase, "Case." + testCase, testCase, now}},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  stable_key, message, trace, created_at) VALUES (abs(random()), ?, ?, ?, ?, 'r.json', 1, ?, ?, ?, ?, ?)`,
			[]any{result, run, project, testCase, status, "sk-" + testCase, message, "at Spec.js:1", now}},
	} {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(s.q), s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}
}

// jsSeedWindow seeds det-proj's failures: four "boom a", three "boom b",
// one broken "boom c" and twelve distinct "boom d<i>" — twenty failing
// results in the window — plus one passed (outside it).
func jsSeedWindow(t *testing.T, e *jsEnv) {
	t.Helper()
	for i := 0; i < 4; i++ {
		jsSeedFailure(t, e, "det-proj", "jsr-a", fmt.Sprintf("jsr_a%d", i), fmt.Sprintf("jsc_a%d", i), "failed", "boom a")
	}
	for i := 0; i < 3; i++ {
		jsSeedFailure(t, e, "det-proj", "jsr-b", fmt.Sprintf("jsr_b%d", i), fmt.Sprintf("jsc_b%d", i), "failed", "boom b")
	}
	jsSeedFailure(t, e, "det-proj", "jsr-c", "jsr_c", "jsc_c", "broken", "boom c")
	for i := 0; i < 12; i++ {
		jsSeedFailure(t, e, "det-proj", "jsr-d", fmt.Sprintf("jsr_d%d", i), fmt.Sprintf("jsc_d%d", i), "failed", fmt.Sprintf("boom d%d", i))
	}
	jsSeedFailure(t, e, "det-proj", "jsr-p", "jsr_p", "jsc_p", "passed", "boom a")
}

// seedDetectorRow mints and inserts one registry row by SQL (the probe
// reads the table).
func seedDetectorRow(t *testing.T, e *jsEnv, org, tier, owner, slug string, deleted bool) string {
	t.Helper()
	id := model.NewID(jsdetector.IDPrefix)
	insertDetectorRow(t, e, id, org, tier, owner, slug, deleted)
	return id
}

// insertDetectorRow inserts one registry row under a GIVEN id.
func insertDetectorRow(t *testing.T, e *jsEnv, id, org, tier, owner, slug string, deleted bool) {
	t.Helper()
	var del any
	if deleted {
		del = time.Now().UnixMilli()
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, name, description, config_schema, created_by, created_at, updated_at, deleted_at)
		 VALUES (?, ?, ?, ?, ?, ?, '', '{}', 'seed', 1, 1, ?)`), id, org, tier, owner, slug, slug, del); err != nil {
		t.Fatalf("seed detector %s: %v", slug, err)
	}
}

// jsAuditCount counts audit rows of one action and target.
func jsAuditCount(t *testing.T, e *jsEnv, action, target string) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = ? AND target = ?`, action, target).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// jsFactRows answers the stored fact identities of one type.
type jsFactRow struct {
	resultID, detectorID, fpGen, hash string
}

func jsFactsOf(t *testing.T, e *jsEnv, fpType string) []jsFactRow {
	t.Helper()
	rows, err := e.dbh.Read.Query(`SELECT result_id, detector_id, fp_gen, hash FROM result_fingerprints WHERE fp_type = ? ORDER BY result_id`, fpType)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []jsFactRow
	for rows.Next() {
		var f jsFactRow
		if err := rows.Scan(&f.resultID, &f.detectorID, &f.fpGen, &f.hash); err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("fingerprint rows: %v", err)
	}
	return out
}

// jsOutboxEvent is one activation event row.
type jsOutboxEvent struct{ id, org, project string }

// jsActivationEvents answers the activation events of one detector. The
// payloads are decoded in Go: an outbox payload is written as []byte and
// stored as a BLOB, which SQL LIKE never matches.
func jsActivationEvents(t *testing.T, e *jsEnv, detectorID string) []jsOutboxEvent {
	t.Helper()
	rows, err := e.dbh.Read.Query(`SELECT id, org_id, project_id, payload FROM event_outbox WHERE event_type = 'detector.generation.activated' ORDER BY created_at, id`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []jsOutboxEvent
	for rows.Next() {
		var ev jsOutboxEvent
		var payload []byte
		if err := rows.Scan(&ev.id, &ev.org, &ev.project, &payload); err != nil {
			t.Fatal(err)
		}
		var pl jsdetector.EventPayload
		if json.Unmarshal(payload, &pl) == nil && pl.DetectorID == detectorID {
			out = append(out, ev)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("activation events: %v", err)
	}
	return out
}

// jsLinkOf answers the testrun and the case a seeded window result
// belongs to — jsSeedWindow's naming: jsr_<group><n> runs in jsr-<group>
// as case jsc_<group><n>. A sample member's link ids.
func jsLinkOf(resultID string) (run, testCase string) {
	group := strings.TrimPrefix(resultID, "jsr_")
	for len(group) > 0 && group[len(group)-1] >= '0' && group[len(group)-1] <= '9' {
		group = group[:len(group)-1]
	}
	return "jsr-" + group, "jsc_" + strings.TrimPrefix(resultID, "jsr_")
}

// jsNum reads one JSON number off a decoded body (absent = 0).
func jsNum(m map[string]any, key string) float64 {
	v, _ := m[key].(float64)
	return v
}

// jsListRow answers the listing's row of one detector as the given
// caller sees it (the owner's vantage list carries every authorable
// tier; the row is found by id).
func jsListRow(t *testing.T, e *jsEnv, token, base, id string) map[string]any {
	t.Helper()
	status, _, body := e.call("GET", base, token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list = %d %v", status, body)
	}
	data, _ := body["data"].([]any)
	for _, raw := range data {
		if d, _ := raw.(map[string]any); d != nil && d["id"] == id {
			return d
		}
	}
	t.Fatalf("the listing carries no row %s: %v", id, body["data"])
	return nil
}

func TestJSDetectorContractIT(t *testing.T) {
	t.Parallel()
	e := newJSDetectorEnv(t, true)
	e.realSandbox(t)
	seedProj(t, e.dbh, "det-proj")
	seedProj(t, e.dbh, "det-other")
	now := time.Now().UnixMilli()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	// a space with one member project: the space tier's vantage
	must(`INSERT INTO spaces (id, org_id, slug, name, created_at) VALUES ('det-spc', ?, 'det-spc', 'det space', ?)`, model.DefaultOrgID, now)
	must(`INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES ('det-spc-proj', 'det-spc-proj', ?, 'det-spc', ?)`, model.DefaultOrgID, now)
	a := e.authEnv                                          // the package's user helpers take the plain auth env
	owner := loginAs(t, a, "env.installer", "password-one") // the bootstrap absorber: instance_admin + org owner
	apiCreateUser(t, a, "det.dev", "password-one", false)
	dev := loginAs(t, a, "det.dev", "password-one")
	devID := apiCreateUser(t, a, "det.maint", "password-one", false)
	maint := loginAs(t, a, "det.maint", "password-one")
	// a STANDING-FILTERED maintainer of det-proj: the role (and its write
	// scope) stays, the no-standing-filter law fails closed at every tier —
	// the spec's blind-403 actor
	filteredID := apiCreateUser(t, a, "det.filtered", "password-one", false)
	apiSetRole(t, a, "/api/v1/admin/users/"+filteredID+"/roles/det-proj", "maintainer", `status == "failed"`)
	filtered := loginAs(t, a, "det.filtered", "password-one")
	// a developer raised to MAINTER of det-proj: the project tier of that project only
	apiSetRole(t, a, "/api/v1/admin/users/"+devID+"/roles/det-proj", "maintainer", "")
	var ownerID string
	if err := e.dbh.Read.QueryRow(`SELECT id FROM users WHERE login = 'env.installer'`).Scan(&ownerID); err != nil {
		t.Fatal(err)
	}
	const org = model.DefaultOrgID

	// The registry rows the TENANCY PROBE reads: a project-tier row of
	// the vantage, one of another project, an org-tier row, a soft-deleted
	// one — and the window the preview runs over.
	detA := seedDetectorRow(t, e, org, jsdetector.TierProject, "det-proj", "det-a", false)
	detB := seedDetectorRow(t, e, org, jsdetector.TierProject, "det-other", "det-b", false)
	detOrg := seedDetectorRow(t, e, org, jsdetector.TierOrg, org, "det-org", false)
	detDel := seedDetectorRow(t, e, org, jsdetector.TierProject, "det-proj", "det-del", true)
	jsSeedWindow(t, e)
	const base = "/api/v1/projects/det-proj/detectors"

	// --- the auth table: 8 routes on the content plane --------------------
	t.Run("auth table", func(t *testing.T) {
		for _, rt := range []struct{ method, path, scope string }{
			{"GET", base, "project-settings:read"}, {"POST", base, "project-settings:write"},
			{"GET", base + "/{id}", "project-settings:read"}, {"PATCH", base + "/{id}", "project-settings:write"},
			{"DELETE", base + "/{id}", "project-settings:write"}, {"POST", base + "/{id}/drafts", "project-settings:write"},
			{"POST", base + "/{id}/preview", "project-settings:write"}, {"POST", base + "/{id}/activate", "project-settings:write"},
		} {
			route, project, ok := auth.ResolveRoute(rt.method, strings.ReplaceAll(rt.path, "{id}", "x"))
			if !ok {
				t.Fatalf("%s %s is not in the auth table", rt.method, rt.path)
			}
			if got := route.Scope.Resource + ":" + route.Scope.Action; got != rt.scope {
				t.Errorf("%s %s scope = %s, want %s", rt.method, rt.path, got, rt.scope)
			}
			if route.Kind != auth.KindProject || project != "det-proj" {
				t.Errorf("%s %s kind/project = %d/%q, want KindProject/det-proj", rt.method, rt.path, route.Kind, project)
			}
		}
	})

	// --- the scope floor + the REAL authorship ladder ----------------------
	t.Run("scope floor and the authorship ladder", func(t *testing.T) {
		code := `{"tier":"project","slug":"x","code":"function key(r){return r.name;}"}`
		if status, _, body := e.call("POST", base, dev, jsonBody(t, map[string]any{"tier": "project", "slug": "x", "code": "function key(r){return r.name;}"}), nil); status != http.StatusForbidden || !strings.Contains(fmt.Sprint(body["message"]), "project-settings:write") {
			t.Errorf("developer create = %d %v, want the middleware's 403 naming project-settings:write", status, body)
		}
		for _, m := range []string{"PATCH", "DELETE"} {
			if status, _, _ := e.call(m, base+"/"+detA, dev, strings.NewReader(code), nil); status != http.StatusForbidden {
				t.Errorf("developer %s = %d, want 403", m, status)
			}
		}
		for _, verb := range []string{"drafts", "preview", "activate"} {
			if status, _, _ := e.call("POST", base+"/"+detA+"/"+verb, dev, strings.NewReader(`{}`), nil); status != http.StatusForbidden {
				t.Errorf("developer %s = %d, want 403", verb, status)
			}
		}
		// The REAL ACL answers the capabilities: a developer authors nothing —
		// the listing is scoped to what the caller could author, so it is empty.
		status, _, body := e.call("GET", base, dev, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("developer list = %d %v, want 200", status, body)
		}
		if data, _ := body["data"].([]any); len(data) != 0 {
			t.Errorf("developer list carries %d rows, want 0 (no authorship)", len(data))
		}
		// THE SWITCH RIDES THE LISTING, independent of authorship: true while
		// the runtime is on — a verb that is disabled names its reason
		if caps, _ := body["capabilities"].(map[string]any); caps["org"] != false || caps["project"] != false || caps["space"] != false || caps["runtime"] != true {
			t.Errorf("developer capabilities = %v, want all three tiers false and runtime true", body["capabilities"])
		}
		if status, _ := e.rawCall(t, "GET", base+"/"+detA, dev, ""); status != http.StatusNotFound {
			t.Errorf("developer GET = %d, want the scoped 404 (reads never 403 at the handler)", status)
		}
		// A project maintainer: exactly the project tier — from an UNGROUPED
		// project there is no space tier.
		status, _, body = e.call("GET", base, maint, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("maintainer list = %d %v", status, body)
		}
		if caps, _ := body["capabilities"].(map[string]any); caps["project"] != true || caps["org"] != false || caps["space"] != false {
			t.Errorf("maintainer capabilities = %v, want project only (det-proj is ungrouped: no space tier)", body["capabilities"])
		}
		if data, _ := body["data"].([]any); len(data) != 1 {
			t.Errorf("maintainer list carries %d rows, want 1 (det-a; the org row is not the maintainer's)", len(data))
		}
		// The org owner: every tier the vantage reaches — org + project on an
		// ungrouped project; org + space + project on a space member's.
		capsOf := func(token, project string) map[string]any {
			status, _, body := e.call("GET", "/api/v1/projects/"+project+"/detectors", token, nil, nil)
			if status != http.StatusOK {
				t.Fatalf("list %s as %q = %d %v", project, token[:12], status, body)
			}
			return body["capabilities"].(map[string]any)
		}
		if caps := capsOf(owner, "det-proj"); caps["org"] != true || caps["project"] != true || caps["space"] != false {
			t.Errorf("owner capabilities on the ungrouped project = %v, want org+project, no space", caps)
		}
		if caps := capsOf(owner, "det-spc-proj"); caps["org"] != true || caps["project"] != true || caps["space"] != true {
			t.Errorf("owner capabilities on the space member = %v, want all three", caps)
		}
		if caps := capsOf(maint, "det-spc-proj"); caps["org"] != false || caps["project"] != false || caps["space"] != false {
			t.Errorf("maintainer capabilities outside their project = %v, want all false", caps)
		}
	})

	// --- the tenancy probe: ONE 404; the DET- badge resolves ---------------
	t.Run("tenancy probe", func(t *testing.T) {
		_, want := e.rawCall(t, "GET", base+"/det_0000000000000000000000000Z", owner, "") // a grammar-conforming unknown id
		for label, path := range map[string]string{
			"another project's project-tier row": base + "/" + detB,
			"soft-deleted":                       base + "/" + detDel,
			"malformed":                          base + "/not-an-id",
			"unknown badge":                      base + "/DET-ZZZZZZZ",
		} {
			status, raw := e.rawCall(t, "GET", path, owner, "")
			if status != http.StatusNotFound || string(raw) != string(want) {
				t.Errorf("%s: GET = (%d, %s), want the one 404 (%s)", label, status, truncateFor(string(raw), 120), truncateFor(string(want), 120))
			}
		}
		for _, verb := range []string{"", "/drafts", "/preview", "/activate"} {
			m := "POST"
			if verb == "" {
				m = "DELETE"
			}
			if status, raw := e.rawCall(t, m, base+"/"+detB+verb, owner, "{}"); status != http.StatusNotFound || string(raw) != string(want) {
				t.Errorf("%s %s on another project's row = (%d, %s), want the one 404", m, verb, status, truncateFor(string(raw), 120))
			}
		}
		if status, _, body := e.call("GET", "/api/v1/projects/ghost-proj/detectors/"+detA, adminToken, nil, nil); status != http.StatusNotFound || body["error"] != "project-not-found" {
			t.Errorf("ghost project = %d %v, want 404 project-not-found", status, body)
		}
		// The org-tier row is in every project's vantage; the other project's
		// row answers through its OWN project; the badge resolves to the id.
		if status, _, body := e.call("GET", base+"/"+detOrg, owner, nil, nil); status != http.StatusOK || body["data"].(map[string]any)["id"] != detOrg {
			t.Errorf("org-tier row through the vantage = %d %v, want 200 with the row", status, body)
		}
		if status, _, _ := e.call("GET", "/api/v1/projects/det-other/detectors/"+detB, owner, nil, nil); status != http.StatusOK {
			t.Errorf("own-project row through its project = %d, want 200", status)
		}
		badge := jsdetector.DisplayID(detA)
		if status, _, body := e.call("GET", base+"/"+badge, owner, nil, nil); status != http.StatusOK || body["data"].(map[string]any)["id"] != detA {
			t.Errorf("badge %s = %d %v, want 200 with %s", badge, status, body, detA)
		}
		// The REAL listing: the vantage's authorable rows — det-a (project)
		// and det-org (org); det-b is another project's, det-del is deleted.
		// The plane order, outermost first.
		status, _, body := e.call("GET", base, owner, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("owner list = %d %v", status, body)
		}
		data, _ := body["data"].([]any)
		if len(data) != 2 {
			t.Fatalf("owner list carries %d rows, want 2: %v", len(data), body["data"])
		}
		if d0, _ := data[0].(map[string]any); d0["tier"] != "org" || d0["type"] != "js:g.det-org" {
			t.Errorf("the listing's first row = %v, want the org tier (the plane order)", data[0])
		}
		if d1, _ := data[1].(map[string]any); d1["id"] != detA || d1["type"] != "js:p.det-a" {
			t.Errorf("the listing's second row = %v, want det-a", data[1])
		}
		if caps, _ := body["capabilities"].(map[string]any); caps["org"] != true || caps["project"] != true || caps["runtime"] != true {
			t.Errorf("owner capabilities = %v, want org+project true and runtime true (the switch on in this env)", body["capabilities"])
		}
		for _, raw := range data {
			d, _ := raw.(map[string]any)
			id, _ := d["id"].(string)
			if d["displayId"] != jsdetector.DisplayID(id) || !strings.HasPrefix(d["displayId"].(string), "DET-") {
				t.Errorf("display law: %v.displayId = %v", id, d["displayId"])
			}
		}
		// ?tier= narrows
		status, _, body = e.call("GET", base+"?tier=project", owner, nil, nil)
		if data, _ := body["data"].([]any); status != http.StatusOK || len(data) != 1 {
			t.Errorf("tier=project list = %d with %d rows, want 1", status, len(data))
		}
		if status, _, _ := e.call("GET", base+"?tier=team", owner, nil, nil); status != http.StatusBadRequest {
			t.Errorf("an unknown tier filter = %d, want 400", status)
		}
	})

	// --- the blind 403: WHO + the TIER's requirement, never the slug -------
	t.Run("blind 403", func(t *testing.T) {
		// A project-tier-only author (the maintainer of det-proj) on the org
		// tier: the REAL law refuses — the same bytes for a slug that never
		// existed and the live org row's.
		missBody := `{"tier":"org","slug":"never-existed","code":"function key(r){return r.name;}"}`
		liveBody := `{"tier":"org","slug":"det-org","code":"function key(r){return r.name;}"}`
		s1, b1 := e.rawCall(t, "POST", base, maint, missBody)
		s2, b2 := e.rawCall(t, "POST", base, maint, liveBody)
		if s1 != http.StatusForbidden || s2 != http.StatusForbidden || string(b1) != string(b2) {
			t.Errorf("create org tier by a project-tier author: miss=(%d,%s) live=(%d,%s) — want the same 403", s1, truncateFor(string(b1), 160), s2, truncateFor(string(b2), 160))
		}
		if !strings.Contains(string(b1), "user:"+devID) || !strings.Contains(string(b1), "org-tier") || !strings.Contains(string(b1), "org owner") {
			t.Errorf("the tier 403 must name WHO and the TIER's requirement: %s", truncateFor(string(b1), 200))
		}
		if strings.Contains(string(b1), "det-org") || strings.Contains(string(b1), "never-existed") {
			t.Errorf("the 403 leaked a slug: %s", truncateFor(string(b1), 200))
		}
		// A project-tier-only author (the maintainer of det-proj) on the org
		// row — an actor with SOME tiers writing a live row of a tier they
		// lack: the answer is THE ONE 404, byte-identical to the same call on
		// a nonexistent id and to the reads of that row (the opus review's
		// LOW: a tier 403 here revealed that the row existed while its reads
		// answered 404). Every {id} verb; the tier 403 survives on CREATE
		// alone, where the tier check runs BEFORE the key lookup — clean.
		const miss = "det_0000000000000000000000000Z"
		const draftBody = `{"code":"function key(r){return r.name;}"}`
		for _, rt := range []struct{ method, verb, body string }{
			{"GET", "", ""},
			{"PATCH", "", `{"name":"renamed"}`},
			{"DELETE", "", ""},
			{"POST", "/drafts", draftBody},
			{"POST", "/preview", `{}`},
			{"POST", "/activate", `{}`},
		} {
			live, liveBody := e.rawCall(t, rt.method, base+"/"+detOrg+rt.verb, maint, rt.body)
			gone, goneBody := e.rawCall(t, rt.method, base+"/"+miss+rt.verb, maint, rt.body)
			if live != http.StatusNotFound || gone != http.StatusNotFound || string(liveBody) != string(goneBody) {
				t.Errorf("%s %s by a project-tier author: org row = (%d,%s), nonexistent id = (%d,%s) — want the one byte-identical 404", rt.method, rt.verb,
					live, truncateFor(string(liveBody), 100), gone, truncateFor(string(goneBody), 100))
			}
			// (the one 404's GUIDANCE names the tiers generically — the leak
			// probes are the row id and the tier 403's own shape)
			if strings.Contains(string(liveBody), detOrg) || strings.Contains(string(liveBody), "may not author") || strings.Contains(string(liveBody), "user:") {
				t.Errorf("the answer leaked the row or the tier's refusal: %s", truncateFor(string(liveBody), 160))
			}
		}
		// the org row is untouched by the refused writes
		if status, _, _ := e.call("GET", base+"/"+detOrg, owner, nil, nil); status != http.StatusOK {
			t.Errorf("the org row after the refused writes = %d, want 200", status)
		}
		// The floor: NO tier authorable (the developer) — the same 403 for a
		// live row, a nonexistent id and a create.
		// The floor: NO tier authorable — the same 403 for a live row, a
		// nonexistent id and a create. The developer is stopped by the
		// middleware; the standing-filtered maintainer passes the scope and
		// fails the law everywhere (a read is scoped out, never 403).
		if status, _, _ := e.call("GET", base+"/"+detA, filtered, nil, nil); status != http.StatusNotFound {
			t.Errorf("the filtered maintainer's read of a project-tier row = %d, want the scoped 404", status)
		}
		f1, fb1 := e.rawCall(t, "POST", base+"/"+detOrg+"/drafts", filtered, `{"code":"function key(r){return r.name;}"}`)
		f2, fb2 := e.rawCall(t, "POST", base+"/det_0000000000000000000000000Z/drafts", filtered, `{"code":"function key(r){return r.name;}"}`)
		f3, fb3 := e.rawCall(t, "POST", base, filtered, missBody)
		if f1 != http.StatusForbidden || f2 != http.StatusForbidden || f3 != http.StatusForbidden || string(fb1) != string(fb2) || string(fb1) != string(fb3) {
			t.Errorf("the floor 403 must be blind: live=(%d,%s) miss=(%d,%s) create=(%d,%s)", f1, truncateFor(string(fb1), 120), f2, truncateFor(string(fb2), 120), f3, truncateFor(string(fb3), 120))
		}
		if !strings.Contains(string(fb1), "may not author JS detectors here") || !strings.Contains(string(fb1), "user:"+filteredID) {
			t.Errorf("the floor 403 must name WHO: %s", truncateFor(string(fb1), 200))
		}
		if strings.Contains(string(fb3), "never-existed") {
			t.Errorf("the floor 403 leaked the slug: %s", truncateFor(string(fb3), 200))
		}
	})

	// --- the lifecycle on the REAL sandbox: create → draft → preview →
	// activate → the keys stored under (row id, c<codeHash>.e<engineVer>.g<marker>)
	t.Run("lifecycle", func(t *testing.T) {
		status, _, body := e.call("POST", base, owner, jsonBody(t, map[string]any{
			"tier": "project", "slug": "flaky-retry", "name": "Flaky retry", "description": "d", "configSchema": `{"type":"object"}`,
			"code": jsKeyScript}), nil)
		if status != http.StatusCreated {
			t.Fatalf("create = %d %v", status, body)
		}
		d, _ := body["data"].(map[string]any)
		id, _ := d["id"].(string)
		firstDraft, _ := d["draftGenerationId"].(string)
		if !strings.HasPrefix(id, "det_") || !jsdetector.ValidID(id) || d["displayId"] != jsdetector.DisplayID(id) || d["type"] != "js:p.flaky-retry" ||
			firstDraft == "" || !strings.HasPrefix(firstDraft, "dgn_") || d["ownerId"] != "det-proj" || d["tier"] != "project" {
			t.Errorf("create shape: %v", d)
		}
		// the real one-transaction row + first draft
		var gens int
		if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM js_detector_generations WHERE detector_id = ? AND state = 'draft'`, id).Scan(&gens); err != nil || gens != 1 {
			t.Errorf("the first draft did not land with the row: %d (%v)", gens, err)
		}
		// shape refusals (400) name the field
		for _, bad := range []map[string]any{
			{"tier": "team", "slug": "x", "code": "function key(r){return r.name;}"},
			{"tier": "project", "slug": "has.dot", "code": "function key(r){return r.name;}"},
			{"tier": "project", "slug": "ok", "code": ""},
			{"tier": "project", "slug": "ok", "code": "function key(r){return r.name;}", "configSchema": "{not json"},
		} {
			if status, _, body := e.call("POST", base, owner, jsonBody(t, bad), nil); status != http.StatusBadRequest || body["error"] != "invalid-detector" {
				t.Errorf("bad body %v = %d %v, want 400 invalid-detector", bad, status, body)
			}
		}
		// the REAL four-part key: a duplicate is the domain's 409
		if status, _, body := e.call("POST", base, owner, jsonBody(t, map[string]any{"tier": "project", "slug": "det-a", "code": "function key(r){return r.name;}"}), nil); status != http.StatusConflict || body["error"] != "detector-taken" {
			t.Errorf("duplicate = %d %v, want 409 detector-taken", status, body)
		}
		// a new draft: a NEW immutable generation, the first abandons
		status, _, dbody := e.call("POST", base+"/"+id+"/drafts", owner, jsonBody(t, map[string]any{"code": jsKeyScript}), nil)
		if status != http.StatusCreated {
			t.Fatalf("draft = %d %v", status, dbody)
		}
		g, _ := dbody["data"].(map[string]any)
		gid, _ := g["id"].(string)
		sum := sha256.Sum256([]byte(jsKeyScript))
		if !strings.HasPrefix(gid, "dgn_") || gid == firstDraft || g["state"] != "draft" || g["codeBytes"].(float64) != float64(len(jsKeyScript)) ||
			g["codeHash"] != hex.EncodeToString(sum[:]) || g["codeHashPrefix"] != hex.EncodeToString(sum[:])[:8] {
			t.Errorf("draft shape: %v", g)
		}
		if status, _, _ := e.call("POST", base+"/"+id+"/drafts", owner, jsonBody(t, map[string]any{"code": strings.Repeat("x", int(jsdetector.MaxCodeBytes)+1)}), nil); status != http.StatusBadRequest {
			t.Errorf("oversized code = %d, want 400", status)
		}
		if status, _, body := e.call("PATCH", base+"/"+id, owner, jsonBody(t, map[string]any{"description": "re-keyed"}), nil); status != http.StatusOK || body["data"].(map[string]any)["description"] != "re-keyed" {
			t.Errorf("patch = %d %v", status, body)
		}
		if status, _, _ := e.call("PATCH", base+"/"+id, owner, jsonBody(t, map[string]any{}), nil); status != http.StatusBadRequest {
			t.Errorf("empty patch = %d, want 400", status)
		}
		status, _, body = e.call("GET", base+"/"+id, owner, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("get = %d %v", status, body)
		}
		d, _ = body["data"].(map[string]any)
		trail, _ := d["generations"].([]any)
		if d["displayId"] != jsdetector.DisplayID(id) || len(trail) != 2 {
			t.Errorf("detail shape: %v", d)
		}
		if g0, _ := trail[0].(map[string]any); g0["state"] != "retired" || g0["id"] != firstDraft || g0["code"] != jsKeyScript {
			t.Errorf("the abandoned first draft: %v (the trail must carry the stored code, oldest first)", trail[0])
		}
		if g1, _ := trail[1].(map[string]any); g1["state"] != "draft" || d["draftGenerationId"] != gid {
			t.Errorf("the live draft: %v / draftGenerationId %v", trail[1], d["draftGenerationId"])
		}

		// --- THE PREVIEW on the real sandbox: the two passes agree ---------
		status, hdr, body := e.call("POST", base+"/"+id+"/preview", owner, strings.NewReader("{}"), nil)
		if status != http.StatusOK {
			t.Fatalf("preview = %d %v", status, body)
		}
		pv, _ := body["data"].(map[string]any)
		if pv["n"].(float64) != 20 || pv["window"] != "last-200-failing" || pv["baseline"] != "none" || pv["generationId"] != gid ||
			pv["mergeCount"].(float64) != 7 || pv["splitCount"].(float64) != 0 || pv["mismatched"] != false ||
			pv["displayId"] != jsdetector.DisplayID(id) || pv["projectId"] != "det-proj" || pv["mismatch"] != nil {
			t.Errorf("preview shape: %v", pv)
		}
		samples, _ := pv["samples"].([]any)
		var ordered, shuffled int
		for _, raw := range samples {
			sg, _ := raw.(map[string]any)
			// each member LINKS: its result, its testrun and its case (a bare
			// result id is only citable — every result route hangs off its run)
			items, _ := sg["items"].([]any)
			for _, item := range items {
				it, _ := item.(map[string]any)
				if it == nil {
					t.Errorf("sample member %v is not an object (resultId / testrunId / caseId)", item)
					continue
				}
				rid, _ := it["resultId"].(string)
				if run, testCase := jsLinkOf(rid); rid == "" || it["testrunId"] != run || it["caseId"] != testCase {
					t.Errorf("sample member %v, want resultId %s with testrunId %s and caseId %s", it, rid, run, testCase)
				}
			}
			switch sg["pass"] {
			case "ordered":
				ordered++
				if sg["key"] == "k:boom a" && (sg["count"].(float64) != 4 || sg["merge"] != true) {
					t.Errorf("the 'boom a' group: %v", sg)
				}
			case "shuffled":
				shuffled++
			}
		}
		if ordered != 2 || shuffled != 2 {
			t.Errorf("samples: %d ordered, %d shuffled groups, want 2 and 2 (the real engine keyed a:4 and b:3)", ordered, shuffled)
		}
		// THE THREE ZERO CAUSES READ APART: a clean preview carries no compile
		// verdict and tallies no error and no decline (all 20 answered a key)
		if _, has := pv["compileError"]; has || jsNum(pv, "errorCount") != 0 || jsNum(pv, "declinedCount") != 0 {
			t.Errorf("a clean preview's tally: errorCount %v declinedCount %v compileError %v, want 0 / 0 / none", pv["errorCount"], pv["declinedCount"], pv["compileError"])
		}
		_ = hdr

		// THE LIST ROW BEFORE THE ACTIVATION claims no active identity (a
		// draft-only row keys nothing), and its last update is pinned STALE
		// so the activation's own stamp shows.
		if listed := jsListRow(t, e, owner, base, id); listed["activeCodeHash"] != nil || listed["engineVersion"] != nil || listed["activeGenerationId"] != nil {
			t.Errorf("a draft-only list row claims an active identity: %v", listed)
		}
		must(`UPDATE js_detectors SET updated_at = 1 WHERE id = ?`, id)

		// --- THE ACTIVATION: re-check, CAS, the audit row, the event -------
		// the project's policy names the type BEFORE the activation, so the
		// re-seed obligation counts it (the save-time hook resolves the live row)
		if status, _, body := e.call("PUT", "/api/v1/projects/det-proj/settings", adminToken, jsonBody(t, map[string]any{
			"values": map[string]any{jsPolicyKey: map[string]any{"enabled": []string{"top", "bottom", "js:p.flaky-retry"}}}}), nil); status != http.StatusOK {
			t.Fatalf("the project policy = %d %v", status, body)
		}
		ownerSub := jsSubscribe(t, e, owner, "owner")
		devSub := jsSubscribe(t, e, dev, "dev")
		status, _, body = e.call("POST", base+"/"+id+"/activate", owner, strings.NewReader("{}"), nil)
		if status != http.StatusOK {
			t.Fatalf("activate = %d %v", status, body)
		}
		display := jsdetector.DisplayID(id)
		if body["reseedProjects"].(float64) != 1 || body["message"] != "JS detector "+display+" activated — 1 projects under this org re-seed" ||
			body["data"].(map[string]any)["activeGenerationId"] != gid || body["data"].(map[string]any)["draftGenerationId"] != nil {
			t.Errorf("activate shape: %v", body)
		}
		// THE ROW'S LAST UPDATE MOVED with the activation (pinned stale above):
		// the activation's answer, the row and the list row agree — and the
		// LIST ROW carries the active identity (never a detail read per row)
		var updatedAt int64
		if err := e.dbh.Read.QueryRow(`SELECT updated_at FROM js_detectors WHERE id = ?`, id).Scan(&updatedAt); err != nil || updatedAt <= 1 {
			t.Errorf("the activation did not move the row's updated_at: %d (%v)", updatedAt, err)
		}
		listed := jsListRow(t, e, owner, base, id)
		if codeHash := hex.EncodeToString(sum[:]); listed["activeCodeHash"] != codeHash || listed["engineVersion"] != script.EngineVersion || listed["activeGenerationId"] != gid ||
			body["data"].(map[string]any)["updatedAt"] != float64(updatedAt) || listed["updatedAt"] != float64(updatedAt) {
			t.Errorf("after the activation: list row %v, want code hash %s under engine %s and updatedAt %d (the answer's %v)",
				listed, codeHash, script.EngineVersion, updatedAt, body["data"].(map[string]any)["updatedAt"])
		}
		var acl string
		if err := e.dbh.Read.QueryRow(`SELECT acl_recheck_json FROM js_detector_generations WHERE id = ?`, gid).Scan(&acl); err != nil || !strings.Contains(acl, `"granted":true`) || !strings.Contains(acl, `"actor":"user:`+ownerID+`"`) {
			t.Errorf("the activation's re-check record: %s (%v)", truncateFor(acl, 160), err)
		}
		// THE AUDIT ROW: the activation is audited with the re-seed obligation.
		var newValue string
		if err := e.dbh.Read.QueryRow(`SELECT new_value FROM audit_log WHERE action = 'detector.activate' AND target = ? ORDER BY created_at DESC LIMIT 1`, "detector:"+id).Scan(&newValue); err != nil {
			t.Fatalf("detector.activate audit row: %v", err)
		}
		if !strings.Contains(newValue, "reseedProjects\":1") || !strings.Contains(newValue, display) || !strings.Contains(newValue, "js:p.flaky-retry") {
			t.Errorf("the activation audit row must carry the display id, the type and the re-seed count: %s", newValue)
		}
		// THE NOTIFICATION: the REAL outbox row (org-stamped, project "")
		// routes to the owner's subscription (the governance audience) and
		// is SKIPPED for the developer's (a content role).
		events := jsActivationEvents(t, e, id)
		if len(events) != 1 {
			t.Fatalf("the activation emitted %d events, want 1", len(events))
		}
		eventID, eventOrg, eventProject := events[0].id, events[0].org, events[0].project
		if eventOrg != org || eventProject != "" {
			t.Errorf("the event's stamp: org %q project %q, want the org and no project", eventOrg, eventProject)
		}
		if err := e.srv.NotifyRouter().Pass(context.Background()); err != nil {
			t.Fatalf("router pass: %v", err)
		}
		routed := func(sub string, actions ...string) int {
			q := `SELECT COUNT(*) FROM audit_log WHERE target = ? AND action IN (` + strings.TrimSuffix(strings.Repeat("?,", len(actions)), ",") + `) AND new_value LIKE ?`
			args := []any{"subscription:" + sub}
			for _, a := range actions {
				args = append(args, a)
			}
			args = append(args, "%"+eventID+"%")
			var n int
			if err := e.dbh.Read.QueryRow(q, args...).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		}
		waitFor(t, 5*time.Second, "the owner's subscription routed the activation event", func() bool {
			return routed(ownerSub, notify.AuditRefused, notify.AuditSent) > 0
		})
		if n := routed(ownerSub, notify.AuditRefused, notify.AuditSent); n != 1 {
			t.Errorf("the owner's subscription has %d routing rows for the event, want 1 (refused: no channel plugin runs here)", n)
		}
		waitFor(t, 5*time.Second, "the developer's subscription skipped the activation event", func() bool {
			return routed(devSub, notify.AuditSkipped) > 0
		})
		if n := routed(devSub, notify.AuditSkipped); n != 1 || routed(devSub, notify.AuditRefused, notify.AuditSent) != 0 {
			t.Errorf("the developer's subscription: %d skips (want 1 — a content role is not the audience), %d routings (want 0)", n, routed(devSub, notify.AuditRefused, notify.AuditSent))
		}

		// --- THE KEYS STORED under (row id, c<codeHash>.e<engineVer>.g<marker>):
		// the seed job's sweep discovers the activation (the planes hash
		// moved) and the REAL sandbox keys the window's failures.
		wantGen := "c" + hex.EncodeToString(sum[:]) + ".e" + script.EngineVersion + ".g0"
		waitFor(t, 20*time.Second, "the seed job stored the detector's facts", func() bool {
			return len(jsFactsOf(t, e, "js:p.flaky-retry")) == 20
		})
		facts := jsFactsOf(t, e, "js:p.flaky-retry")
		byResult := map[string]jsFactRow{}
		for _, f := range facts {
			byResult[f.resultID] = f
			if f.detectorID != id || f.fpGen != wantGen {
				t.Errorf("fact %s stored under (%s, %s), want (%s, %s)", f.resultID, f.detectorID, f.fpGen, id, wantGen)
			}
		}
		// readable Keys in, host-side hashes stored: never the raw key
		for resultID, want := range map[string]string{"jsr_a0": "k:boom a", "jsr_b2": "k:boom b", "jsr_c": "k:boom c", "jsr_d7": "k:boom d7"} {
			f, ok := byResult[resultID]
			if !ok {
				t.Errorf("no fact stored for %s", resultID)
				continue
			}
			if got, wantHash := f.hash, triage.HostHashKey("js:p.flaky-retry", id, wantGen, want); got != wantHash || got == want {
				t.Errorf("%s: stored %s, want HostHashKey(%q) = %s", resultID, got, want, wantHash)
			}
		}
		if _, ok := byResult["jsr_p"]; ok {
			t.Error("the passed result stores a fact")
		}

		// --- a second generation: preview against the ACTIVE baseline -----
		status, _, dbody = e.call("POST", base+"/"+id+"/drafts", owner, jsonBody(t, map[string]any{"code": jsKeyScript + "\n// v2"}), nil)
		if status != http.StatusCreated {
			t.Fatalf("second draft = %d %v", status, dbody)
		}
		v2, _ := dbody["data"].(map[string]any)["id"].(string)
		status, _, body = e.call("POST", base+"/"+id+"/preview", owner, strings.NewReader("{}"), nil)
		if status != http.StatusOK {
			t.Fatalf("preview vs the active baseline = %d %v", status, body)
		}
		if pv := body["data"].(map[string]any); pv["baseline"] != "active" || pv["mergeCount"].(float64) != 0 || pv["splitCount"].(float64) != 0 || pv["mismatched"] != false {
			t.Errorf("an identical script vs its active generation: %v, want baseline active and 0/0", pv)
		}
		// --- activate the second: the previous RETIRES, one active --------
		status, _, body = e.call("POST", base+"/"+id+"/activate", owner, strings.NewReader("{}"), nil)
		if status != http.StatusOK || body["reseedProjects"].(float64) != 1 {
			t.Fatalf("second activate = %d %v", status, body)
		}
		var actives int
		if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM js_detector_generations WHERE detector_id = ? AND state = 'active'`, id).Scan(&actives); err != nil || actives != 1 {
			t.Errorf("actives = %d (%v), want 1", actives, err)
		}
		var retiredBy string
		if err := e.dbh.Read.QueryRow(`SELECT retired_by, activated_at FROM js_detector_generations WHERE id = ?`, gid).Scan(&retiredBy, new(sql.NullInt64)); err != nil || retiredBy != "user:"+ownerID {
			t.Errorf("the previous active did not retire by the actor: %q (%v)", retiredBy, err)
		}
		// the list row's active identity followed the NEW active generation
		if listed := jsListRow(t, e, owner, base, id); listed["activeCodeHash"] != hex.EncodeToString(toSHA256(jsKeyScript+"\n// v2")) ||
			listed["engineVersion"] != script.EngineVersion || listed["draftGenerationId"] != nil || listed["activeGenerationId"] != v2 {
			t.Errorf("after the second activation the list row = %v, want the v2 code hash as the active identity", listed)
		}
		// the second generation's keys land under ITS codeGen — the two
		// generations' facts coexist as distinct identities on a result
		wantGen2 := "c" + hex.EncodeToString(toSHA256(jsKeyScript+"\n// v2")) + ".e" + script.EngineVersion + ".g0"
		waitFor(t, 20*time.Second, "the seed job re-keyed under the second generation", func() bool {
			var n int
			_ = e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM result_fingerprints WHERE fp_type = 'js:p.flaky-retry' AND fp_gen = ?`, wantGen2).Scan(&n)
			return n == 20
		})
		var coexist int
		_ = e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM result_fingerprints WHERE fp_type = 'js:p.flaky-retry'`).Scan(&coexist)
		if coexist != 40 {
			t.Errorf("facts of the type = %d, want 40 (20 under each generation — distinct identities on the same result)", coexist)
		}

		// --- DELETE: the key frees, the trail survives --------------------
		if status, _, _ := e.call("DELETE", base+"/"+id, owner, nil, nil); status != http.StatusNoContent {
			t.Errorf("delete = %d, want 204", status)
		}
		if status, _, _ := e.call("GET", base+"/"+id, owner, nil, nil); status != http.StatusNotFound {
			t.Errorf("get after the soft delete = %d, want 404 (the key freed; the trail survives)", status)
		}
		var trailAfter int
		_ = e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM js_detector_generations WHERE detector_id = ?`, id).Scan(&trailAfter)
		if trailAfter != 3 {
			t.Errorf("the trail after the delete = %d rows, want 3 surviving", trailAfter)
		}
		// the freed key re-registers cleanly under a NEW row id
		status, _, body = e.call("POST", base, owner, jsonBody(t, map[string]any{"tier": "project", "slug": "flaky-retry", "code": jsKeyScript}), nil)
		if status != http.StatusCreated || body["data"].(map[string]any)["id"] == id {
			t.Errorf("re-create after the delete = %d %v, want 201 under a new id", status, body)
		}
		if v2 == gid {
			t.Error("the second draft minted the same generation id")
		}
	})

	// --- the preview's refusals: 422 (a position-dependent runner) and 429 --
	t.Run("preview 422 and 429", func(t *testing.T) {
		// a fresh draft to preview (the lifecycle's detector was deleted)
		status, _, body := e.call("POST", base, owner, jsonBody(t, map[string]any{"tier": "project", "slug": "verdicts", "code": jsKeyScript}), nil)
		if status != http.StatusCreated {
			t.Fatalf("create = %d %v", status, body)
		}
		id := body["data"].(map[string]any)["id"].(string)
		draft := body["data"].(map[string]any)["draftGenerationId"].(string)
		audits := jsAuditCount(t, e, "detector.preview", "detector:"+id)

		// THE 422: no lawful script answers by batch position (a fresh
		// runtime per result; the purity layer throws) — the double stands
		// in for the engine bug the shuffled pass exists to catch.
		e.router.use(func(_ context.Context, job script.Job) (*script.Batch, error) {
			batch := &script.Batch{Results: make([]script.Result, len(job.Inputs))}
			for i, in := range job.Inputs {
				var x struct {
					Message string `json:"message"`
				}
				_ = json.Unmarshal([]byte(in), &x)
				batch.Results[i] = script.Result{Key: fmt.Sprintf("%d/%d:%s", i, len(job.Inputs), x.Message)}
				batch.Stats.OK++
			}
			return batch, nil
		})
		status, _, body = e.call("POST", base+"/"+id+"/preview", owner, strings.NewReader("{}"), nil)
		e.router.use(e.router.pool.Run) // back to the real sandbox
		if status != http.StatusUnprocessableEntity || body["error"] != "detector_preview_nondeterministic" {
			t.Fatalf("mismatch preview = %d %v, want 422 detector_preview_nondeterministic", status, body)
		}
		if raw, _ := json.Marshal(body["preview"]); !strings.Contains(string(raw), `"orderedKey":"`) || !strings.Contains(string(raw), `"shuffledKey":"`) || !strings.Contains(string(raw), `"mismatched":true`) {
			t.Errorf("the 422 must carry the two differing keys and the verdict: %s", raw)
		}
		pv := body["preview"].(map[string]any)
		mm := pv["mismatch"].(map[string]any)
		okKey, shKey := mm["orderedKey"].(string), mm["shuffledKey"].(string)
		if okKey == "" || shKey == "" || okKey == shKey || mm["resultId"] == "" {
			t.Errorf("the differing pair must carry two different keys and the result: %v", mm)
		}
		// the mismatched result LINKS like a sample member
		if run, testCase := jsLinkOf(mm["resultId"].(string)); mm["testrunId"] != run || mm["caseId"] != testCase {
			t.Errorf("the mismatched result must link: %v (want testrunId %s, caseId %s)", mm, run, testCase)
		}
		if !strings.Contains(body["message"].(string), mm["resultId"].(string)) {
			t.Errorf("the 422 message names the result: %q", body["message"])
		}
		if got := jsAuditCount(t, e, "detector.preview", "detector:"+id); got != audits+1 {
			t.Errorf("the 422 preview RAN and must be audited: %d rows, want %d", got, audits+1)
		}

		// THE 429: one preview per org — a gate holds the first in flight,
		// the second answers before anything executes.
		started := make(chan struct{}, 1)
		release := make(chan struct{})
		var once sync.Once
		e.router.use(func(ctx context.Context, job script.Job) (*script.Batch, error) {
			once.Do(func() {
				started <- struct{}{}
				<-release
			})
			return e.router.pool.Run(ctx, job)
		})
		type reply struct {
			status int
			hdr    http.Header
			body   map[string]any
		}
		first := make(chan reply, 1)
		go func() {
			// a raw request: e.call would t.Fatal off the test goroutine
			req, err := http.NewRequest(http.MethodPost, e.ts.URL+base+"/"+id+"/preview", strings.NewReader("{}"))
			if err != nil {
				first <- reply{status: -1}
				return
			}
			req.Header.Set("Authorization", "Bearer "+owner)
			resp, err := e.client.Do(req)
			if err != nil {
				first <- reply{status: -2}
				return
			}
			defer func() { _ = resp.Body.Close() }()
			raw, _ := io.ReadAll(resp.Body)
			var parsed map[string]any
			_ = json.Unmarshal(raw, &parsed)
			first <- reply{resp.StatusCode, resp.Header, parsed}
		}()
		select {
		case <-started:
		case <-time.After(10 * time.Second):
			t.Fatal("the first preview never reached the runner")
		}
		audits = jsAuditCount(t, e, "detector.preview", "detector:"+id)
		status, hdr, body := e.call("POST", base+"/"+id+"/preview", owner, strings.NewReader("{}"), nil)
		close(release)
		if status != http.StatusTooManyRequests || body["error"] != "detector_preview_rate_limited" || hdr.Get("Retry-After") == "" {
			t.Errorf("rate-limited preview = %d retry-after=%q %v, want 429 detector_preview_rate_limited + Retry-After", status, hdr.Get("Retry-After"), body)
		}
		if got := jsAuditCount(t, e, "detector.preview", "detector:"+id); got != audits {
			t.Errorf("the refused preview executed nothing and must leave no audit row: %d rows, want %d", got, audits)
		}
		select {
		case r := <-first:
			if r.status != http.StatusOK || r.body["data"].(map[string]any)["mismatched"] != false {
				t.Errorf("the held preview = %d %v, want 200 agreeing", r.status, r.body)
			}
		case <-time.After(20 * time.Second):
			t.Fatal("the held preview did not finish")
		}
		e.router.use(e.router.pool.Run)
		// the slot is free again
		if status, _, body := e.call("POST", base+"/"+id+"/preview", owner, strings.NewReader("{}"), nil); status != http.StatusOK || body["data"].(map[string]any)["generationId"] != draft {
			t.Errorf("preview after the slot freed = %d %v, want 200 on the draft %s", status, body, draft)
		}
		// a handle that is not a draft, one that is nobody's, none at all
		if status, _, body := e.call("POST", base+"/"+id+"/activate", owner, strings.NewReader("{}"), nil); status != http.StatusOK {
			t.Fatalf("activate = %d %v", status, body)
		}
		if status, _, body := e.call("POST", base+"/"+id+"/preview", owner, strings.NewReader("{}"), nil); status != http.StatusConflict || body["error"] != "detector-has-no-draft" {
			t.Errorf("preview with no draft = %d %v, want 409 detector-has-no-draft", status, body)
		}
		if status, _, body := e.call("POST", base+"/"+id+"/preview", owner, jsonBody(t, map[string]any{"generationId": draft}), nil); status != http.StatusConflict || body["error"] != "generation-not-draft" {
			t.Errorf("preview the active generation = %d %v, want 409 generation-not-draft", status, body)
		}
		if status, _, body := e.call("POST", base+"/"+id+"/activate", owner, jsonBody(t, map[string]any{"generationId": draft}), nil); status != http.StatusConflict || body["error"] != "generation-not-draft" {
			t.Errorf("activate a non-draft = %d %v, want 409 generation-not-draft", status, body)
		}
		if status, _, body := e.call("POST", base+"/"+id+"/activate", owner, jsonBody(t, map[string]any{"generationId": "dgn_0000000000000000000000000Z"}), nil); status != http.StatusConflict || body["error"] != "generation-not-found" {
			t.Errorf("activate an unknown handle = %d %v, want 409 generation-not-found", status, body)
		}
	})

	// --- the three zero causes on the REAL sandbox: a draft that does not
	// compile (the verdict and where), one that throws, one that declines —
	// three previews whose counts are all 0 that a reader could not tell apart
	t.Run("preview zero causes", func(t *testing.T) {
		preview := func(slug, code string) map[string]any {
			t.Helper()
			status, _, body := e.call("POST", base, owner, jsonBody(t, map[string]any{"tier": "project", "slug": slug, "code": code}), nil)
			if status != http.StatusCreated {
				t.Fatalf("create %s = %d %v", slug, status, body)
			}
			id := body["data"].(map[string]any)["id"].(string)
			status, _, body = e.call("POST", base+"/"+id+"/preview", owner, strings.NewReader("{}"), nil)
			if status != http.StatusOK {
				t.Fatalf("preview %s = %d %v", slug, status, body)
			}
			pv := body["data"].(map[string]any)
			if jsNum(pv, "n") != 20 || pv["mismatched"] != false {
				t.Fatalf("preview %s: n %v mismatched %v, want the whole window agreeing", slug, pv["n"], pv["mismatched"])
			}
			return pv
		}

		// THE DRAFT DOES NOT COMPILE: the parser's verdict on LINE 3, every
		// result errored, nothing counted, nothing sampled — never a silent zero
		pv := preview("broken-draft", "function key(r) {\n  return 'k:' + JSON.parse(r).message;\n  var ;\n}\n")
		ce, _ := pv["compileError"].(map[string]any)
		if ce == nil || jsNum(ce, "line") != 3 || jsNum(ce, "column") != 7 || !strings.Contains(ce["message"].(string), "Unexpected token ;") {
			t.Errorf("compileError = %v, want the parser's verdict on line 3, column 7 (a syntax error on line 3)", pv["compileError"])
		}
		if jsNum(pv, "errorCount") != 20 || jsNum(pv, "declinedCount") != 0 || jsNum(pv, "mergeCount") != 0 || jsNum(pv, "splitCount") != 0 || len(pv["samples"].([]any)) != 0 {
			t.Errorf("a non-compiling draft's tally: errorCount %v declinedCount %v mergeCount %v, want 20 / 0 / 0", pv["errorCount"], pv["declinedCount"], pv["mergeCount"])
		}
		// the handler's audit row names the verdict and where
		var newValue string
		if err := e.dbh.Read.QueryRow(`SELECT new_value FROM audit_log WHERE action = 'detector.preview' AND target = ? ORDER BY created_at DESC LIMIT 1`, "detector:"+pv["detectorId"].(string)).Scan(&newValue); err != nil {
			t.Fatalf("the preview's audit row: %v", err)
		}
		if !strings.Contains(newValue, `"compileLine":3`) || !strings.Contains(newValue, `"errorCount":20`) {
			t.Errorf("the audit row of a non-compiling draft must carry the position and the tally: %s", truncateFor(newValue, 240))
		}

		// THROWS ON TWO (boom c, boom d0), DECLINES THREE (boom d1-d3), KEYS
		// FIFTEEN: 15 + 2 + 3 = 20. Only the keyed group: a 4 + b 3 merge.
		pv = preview("throwing", "function key(r) {\n  var x = JSON.parse(r);\n  if (x.message === 'boom c' || x.message === 'boom d0') { throw new Error('refused: ' + x.message); }\n  if (x.message === 'boom d1' || x.message === 'boom d2' || x.message === 'boom d3') { return ''; }\n  return 'k:' + x.message;\n}\n")
		if _, has := pv["compileError"]; has || jsNum(pv, "errorCount") != 2 || jsNum(pv, "declinedCount") != 3 {
			t.Errorf("a draft that throws on 2 and declines 3 of 20: errorCount %v declinedCount %v compileError %v, want 2 / 3 / none", pv["errorCount"], pv["declinedCount"], pv["compileError"])
		}
		if fe, _ := pv["firstError"].(string); !strings.Contains(fe, "refused: boom ") {
			t.Errorf("firstError = %q, want the throwing script's own exception", fe)
		}
		if jsNum(pv, "mergeCount") != 7 || jsNum(pv, "splitCount") != 0 {
			t.Errorf("mergeCount %v splitCount %v, want 7 / 0 (a:4 + b:3 against the no-baseline; the errored and the declined store no fact)", pv["mergeCount"], pv["splitCount"])
		}

		// DECLINES EVERYTHING: the lawful silence
		pv = preview("silent", "function key(r) { return ''; }\n")
		if _, has := pv["compileError"]; has || jsNum(pv, "errorCount") != 0 || jsNum(pv, "declinedCount") != 20 || pv["firstError"] != nil || jsNum(pv, "mergeCount") != 0 {
			t.Errorf("a draft that declines everything: errorCount %v declinedCount %v firstError %v, want 0 / 20 / none", pv["errorCount"], pv["declinedCount"], pv["firstError"])
		}
	})

	// --- the drifted author: the activation is refused, the draft stays ----
	t.Run("stale authorship at activation", func(t *testing.T) {
		// the maintainer of det-proj drafts on their project…
		status, _, body := e.call("POST", base, maint, jsonBody(t, map[string]any{"tier": "project", "slug": "stale", "code": jsKeyScript}), nil)
		if status != http.StatusCreated {
			t.Fatalf("the maintainer's create = %d %v", status, body)
		}
		id := body["data"].(map[string]any)["id"].(string)
		draft := body["data"].(map[string]any)["draftGenerationId"].(string)
		// …then a standing filter lands on their grant: the role (and its
		// write scope) stays, the no-standing-filter law fails closed.
		apiSetRole(t, a, "/api/v1/admin/users/"+devID+"/roles/det-proj", "maintainer", `status == "failed"`)
		status, _, body = e.call("POST", base+"/"+id+"/activate", maint, strings.NewReader("{}"), nil)
		if status != http.StatusForbidden || !strings.Contains(fmt.Sprint(body["message"]), "user:"+devID) {
			t.Errorf("the filtered author's activation = %d %v, want the 403 naming who", status, body)
		}
		// the draft stays a draft, unrecorded; nothing was announced
		var state, recheck string
		if err := e.dbh.Read.QueryRow(`SELECT state, acl_recheck_json FROM js_detector_generations WHERE id = ?`, draft).Scan(&state, &recheck); err != nil || state != "draft" || recheck != "" {
			t.Errorf("the refused activation moved the draft: %s %q (%v)", state, recheck, err)
		}
		if n := len(jsActivationEvents(t, e, id)); n != 0 {
			t.Errorf("a refused activation emitted %d events, want 0", n)
		}
		// WHY NO AUDIT ASSERTION HERE: the handler's authorship check and
		// the activation's re-check are the same law on the same (tier,
		// owner) for any in-vantage row, so on the wire the HANDLER's 403
		// lands first — and routes_detectors.go's blind 403 writes no audit
		// row. The domain's own refusal — the belt, audited (who + tier,
		// never the slug) with the draft left whole — is pinned in
		// internal/triage (TestJSDetectorServiceActivate).
		_ = owner
	})
}

// jsSubscribe subscribes a user to the activation event (the me plane).
func jsSubscribe(t *testing.T, e *jsEnv, token, login string) string {
	t.Helper()
	status, _, body := e.call("POST", "/api/v1/me/notifications", token, jsonBody(t, map[string]any{
		"eventType": jsdetector.EventGenerationActivated, "channel": "testorama.email", "recipient": login + "@example.org"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("subscription %s = %d %v", login, status, body)
	}
	return body["data"].(map[string]any)["id"].(string)
}

func toSHA256(s string) []byte {
	sum := sha256.Sum256([]byte(s))
	return sum[:]
}

// TestJSDetectorKillSwitch — the server with the kill switch OFF: the
// four writes answer 409 carrying the switch's name, reads answer 200
// through the real service (a switched-off deployment stays inspectable).
func TestJSDetectorKillSwitch(t *testing.T) {
	t.Parallel()
	e := newJSDetectorEnv(t, false)
	seedProj(t, e.dbh, "off-proj")
	own := seedDetectorRow(t, e, model.DefaultOrgID, jsdetector.TierProject, "off-proj", "off-a", false)
	const base = "/api/v1/projects/off-proj/detectors"
	owner := loginAs(t, e.authEnv, "env.installer", "password-one")
	code := `{"code":"function key(r){return r.name;}"}`
	for _, rt := range []struct{ method, path, body string }{
		{"POST", base, `{"tier":"project","slug":"off","code":"function key(r){return r.name;}"}`},
		{"POST", base + "/" + own + "/drafts", code},
		{"POST", base + "/" + own + "/preview", `{}`},
		{"POST", base + "/" + own + "/activate", `{}`},
	} {
		status, _, body := e.call(rt.method, rt.path, owner, strings.NewReader(rt.body), nil)
		if status != http.StatusConflict || body["error"] != "js_detectors_off" {
			t.Errorf("%s %s = %d %v, want 409 js_detectors_off", rt.method, rt.path, status, body)
			continue
		}
		if msg, _ := body["message"].(string); !strings.Contains(msg, jsdetector.KillSwitchKey) || !strings.Contains(msg, "off") {
			t.Errorf("the 409 must carry the switch's name and the off state: %q", msg)
		}
	}
	status, _, body := e.call("GET", base, owner, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list while off = %d %v, want 200", status, body)
	}
	if data, _ := body["data"].([]any); len(data) != 1 || data[0].(map[string]any)["id"] != own {
		t.Errorf("list while off = %v, want the one live row", body["data"])
	}
	if caps, _ := body["capabilities"].(map[string]any); caps["project"] != true || caps["runtime"] != false {
		t.Errorf("capabilities while off = %v (the switch never touches authorship — and rides the listing as false)", body["capabilities"])
	}
	if status, _, body := e.call("GET", base+"/"+own, owner, nil, nil); status != http.StatusOK || body["data"].(map[string]any)["id"] != own {
		t.Errorf("get while off = %d %v, want 200", status, body)
	}
	// no engine instantiated: the pool was never built
	if e.router.pool != nil {
		t.Error("the runtime built a pool while the switch was off")
	}
}

// TestJSDetectorUnwiredFallback is the pre-wiring guard: with the port
// set to nil the surface answers the fallback's shape — the tenancy
// probe still bounds every {id} route (the one 404), writes answer the
// switched-off 409, an in-vantage read answers the honest 503 — and the
// route batteries (foreign-id matrix, RBAC columns, the isolation
// sweeps) hold on this shape alone. The DEFAULT is no longer it: the
// real service answers from construction.
func TestJSDetectorUnwiredFallback(t *testing.T) {
	t.Parallel()
	e := newJSDetectorEnv(t, false)
	seedProj(t, e.dbh, "uw-proj")
	seedProj(t, e.dbh, "uw-other")
	const base = "/api/v1/projects/uw-proj/detectors"
	own := seedDetectorRow(t, e, model.DefaultOrgID, jsdetector.TierProject, "uw-proj", "uw-a", false)
	foreign := seedDetectorRow(t, e, model.DefaultOrgID, jsdetector.TierProject, "uw-other", "uw-b", false)

	// THE WIRING: untouched, the surface is the real service's (a read is
	// 200, never the registry's 503).
	if status, _, body := e.call("GET", base, adminToken, nil, nil); status != http.StatusOK {
		t.Fatalf("the wired default: list = %d %v, want 200 (the real service answers from construction)", status, body)
	}

	e.srv.SetJSDetectorService(nil)
	if status, _, body := e.call("GET", base, adminToken, nil, nil); status != http.StatusServiceUnavailable || body["error"] != "detector_registry_unavailable" {
		t.Errorf("unwired list = %d %v, want 503 detector_registry_unavailable", status, body)
	}
	if status, _, body := e.call("GET", base+"/"+own, adminToken, nil, nil); status != http.StatusServiceUnavailable || body["error"] != "detector_registry_unavailable" {
		t.Errorf("unwired get = %d %v, want 503", status, body)
	}
	// every write on an in-vantage row: the switched-off 409
	for _, rt := range []struct{ method, path, body string }{
		{"POST", base, `{"tier":"project","slug":"x","code":"function key(r){return r.name;}"}`},
		{"PATCH", base + "/" + own, `{}`}, {"DELETE", base + "/" + own, ``},
		{"POST", base + "/" + own + "/drafts", `{}`}, {"POST", base + "/" + own + "/preview", `{}`}, {"POST", base + "/" + own + "/activate", `{}`},
	} {
		if status, _, b := e.call(rt.method, rt.path, adminToken, strings.NewReader(rt.body), nil); status != http.StatusConflict || b["error"] != "js_detectors_off" {
			t.Errorf("unwired write %s %s = %d %v, want 409 js_detectors_off", rt.method, rt.path, status, b)
		}
	}
	_, want := e.rawCall(t, "GET", base+"/det_0000000000000000000000000Z", adminToken, "")
	for _, rt := range []struct{ method, path string }{
		{"DELETE", base + "/" + foreign}, {"PATCH", base + "/" + foreign},
		{"POST", base + "/" + foreign + "/drafts"}, {"POST", base + "/" + foreign + "/preview"}, {"POST", base + "/" + foreign + "/activate"},
	} {
		if status, raw := e.rawCall(t, rt.method, rt.path, adminToken, "{}"); status != http.StatusNotFound || string(raw) != string(want) {
			t.Errorf("unwired foreign %s %s = (%d, %s), want the one 404", rt.method, rt.path, status, truncateFor(string(raw), 120))
		}
	}
}
