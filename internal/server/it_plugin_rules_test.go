package server

// it_plugin_rules_test.go — THE WIRING AND THE ROUTES' ORACLES (openspec
// add-plugin-supplied-rules, task 4, ZONE S). The test double proposes
// through the REAL host (TESTPLUGIN_RULES=ok:N: detector.rules is asked
// once per spawn, validated by the host, handed to the server's rules
// drainer through Options.OnDetectorRules), and the four verbs are
// driven over the mounted mux, behind the real middleware.
//
// THE ORACLES (design 3 and R-R6, R-R8, R-R10 at the HTTP edge):
//
//   - TestPluginRulesBookingLandsInEveryRealProject: the fan-out — three
//     inert `proposed` rows in each real project, none in a virtual one,
//     one `pattern.propose` summary row per real project, nothing refused.
//   - TestPluginRulesVerbsAnswerTheCodes: accept 200 and the author;
//     accept on an authored row 409 pattern-not-a-proposal; revoke 200 and
//     the tombstone (the same answer booked again changes nothing, no
//     summary row); revoke on an authored row 400; the list's lifecycle
//     fields.
//   - TestPluginRulesOptInOnCountsAHeldPairAndOffRevokes: the PUT's 200
//     with merged, superseded and skipped (a held pair skipped and
//     counted), the list's switch block, OFF revoking every merged row
//     (the list shows them revoked, optin_off), a plugin id the host does
//     not know taking a no-op row, a malformed id 400 before anything is
//     written, the body bound to say which way, the body's byte cap.
//   - TestPluginRulesOptInProjectRoleLeg (REVIEW ROUND 1, FIX 8): an org
//     developer with a project admin override 200 and the row written; the
//     same developer with a project maintainer override 403 BEFORE any
//     handler runs; the org owner 200; the content-blind org admin 403.
//   - TestPluginRulesCloseSettlesABookingInFlight and
//     TestPluginRulesCloseSettlesWhenTheBookingNeverLands: the teardown
//     pin — a booking in flight at Close lands before the database closes
//     or not at all (each project's transaction is whole), and the plane
//     settles inside Close.
//
// Internal: the pins read the plane's fields (p.rulesBook), and the role
// leg reuses the sweep env's user and login helpers.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/plugin"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/triage"
)

const (
	rulesTestPluginID = "testorama.rules"
	rulesActor        = "plugin:" + rulesTestPluginID
	rulesAdminToken   = "tor_rules_admin_token_0123456789abcdef"
	rulesProjA        = "rules-proj-a"
	rulesProjB        = "rules-proj-b"
	rulesProjVirtual  = "rules-virtual"
	rulesWaitBooked   = 20 * time.Second
	rulesBookSummary  = "plugin-rules:" + rulesTestPluginID + "@project:"
	rulesOptInSummary = "plugin-opt-in:" + rulesTestPluginID + "@project:"
)

var rulesRealProjects = []string{rulesProjA, rulesProjB}

// lawfulRules is the double's lawful answer as the host validates it
// (testplugin's lawfulRule i), rebuilt here for a direct booking.
func lawfulRules(n int) []plugin.RuleProposal {
	rules := make([]plugin.RuleProposal, 0, n)
	for i := 1; i <= n; i++ {
		rules = append(rules, plugin.RuleProposal{
			Key:       fmt.Sprintf("rule-%d", i),
			MessageRe: fmt.Sprintf("^timeout in step %d$", i), TraceRe: fmt.Sprintf("at step-%d", i)})
	}
	return rules
}

// rulesPluginBuildOnce builds the test double once for the test binary
// (it_plugins_test.go's pattern; that file is the external test package).
var (
	rulesPluginBuildOnce sync.Once
	rulesPluginPath      string
	rulesPluginBuildErr  error
)

func buildRulesTestPlugin(t *testing.T) string {
	t.Helper()
	rulesPluginBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-server-rules-testplugin-")
		if err != nil {
			rulesPluginBuildErr = err
			return
		}
		out := filepath.Join(dir, "testplugin")
		cmd := exec.Command("go", "build", "-o", out, "./internal/plugin/testplugin") //nolint:gosec // G204: the suite's own command, go build of this repository's plugin into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		cmd.Dir = filepath.Join("..", "..")
		if raw, err := cmd.CombinedOutput(); err != nil {
			rulesPluginBuildErr = fmt.Errorf("build testplugin: %w: %s", err, raw)
			return
		}
		rulesPluginPath = out
	})
	if rulesPluginBuildErr != nil {
		t.Fatal(rulesPluginBuildErr)
	}
	return rulesPluginPath
}

// rulesEnv is one full server boot with the rules double live: the sweep
// env's request helpers over the harness's own admin token.
type rulesEnv struct {
	*sweepEnv
	jobsCancel context.CancelFunc
}

// bootRulesEnv boots the server with the rules double answering `rules`
// (TESTPLUGIN_RULES) and seeds two real projects and one virtual one.
// The stop is registered at the boot, so a failed test tears its server
// down exactly like a passed one: the plane settles (the drainers' last
// attempts) BEFORE the database closes.
func bootRulesEnv(t *testing.T, rules string) *rulesEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "rules.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// THE SEED PRECEDES THE BOOT: the host starts asynchronously and the
	// double's first spawn books AT ONCE (R-R8: a project created after a
	// spawn receives the plugin's proposals at its next spawn), so the
	// projects must stand before the server is built, or the first
	// booking walks an empty fleet and nothing lands until a respawn.
	seedRulesProjects(t, d)
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	root := filepath.Join(dir, "plugins")
	pdir := filepath.Join(root, rulesTestPluginID)
	if err := os.MkdirAll(pdir, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := "id: " + rulesTestPluginID + "\nname: Rules test plugin\nversion: 1.0.0\n" +
		"api: \">=1.3.0 <2.0.0\"\nentrypoint: ./testplugin\ncapabilities: [provider:triage.rules]\n"
	if err := os.WriteFile(filepath.Join(pdir, "plugin.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(buildRulesTestPlugin(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pdir, "testplugin"), raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}
	cfgDir := filepath.Join(dir, "conf")
	if err := os.MkdirAll(cfgDir, 0o750); err != nil {
		t.Fatal(err)
	}
	pluginsYAML := "enabled: true\ndir: " + root + "\ndefaults:\n  timeout: 2s\n  fail: fail-open\n" +
		"plugins:\n  - id: " + rulesTestPluginID + "\n    env:\n      TESTPLUGIN_RULES: \"" + rules + "\"\n"
	if err := os.WriteFile(filepath.Join(cfgDir, "plugins.yaml"), []byte(pluginsYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://" + filepath.Join(dir, "rules.db"),
		StorageURL: "fs://" + filepath.Join(dir, "objects"), DiskCapRatio: 0.90,
		AutoCreateProjects: true,
		AuthMode:           config.AuthKeys,
		AdminToken:         rulesAdminToken,
		KeyPepper:          "rules-it-pepper",
		ConfigDir:          cfgDir,
		Limits:             config.Limits{MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20, MaxMultipartParts: 20000, ZipBombFactor: 10},
	}
	mgr, err := config.NewManager(cfg, cfgDir, nil)
	if err != nil {
		t.Fatalf("config manager: %v", err)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true, DiskCapRatio: cfg.DiskCapRatio,
		Disk: ops.NewChecker(filepath.Join(dir, "objects")),
	})
	settings := triage.DefaultSettings()
	settings.PollInterval = 200 * time.Millisecond
	settings.SweepInterval = 200 * time.Millisecond
	jobsCtx, jobsCancel := context.WithCancel(context.Background())
	srv := NewWithOptions(cfg, d, st, svc, nil, Options{
		Manager: mgr, JobsCtx: jobsCtx, Triage: &settings, IPRatePerMin: -1})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		jobsCancel()
		<-srv.WaitPluginTeardown() // the drainers settle before the database closes
		ts.Close()
		srv.Close()
		_ = d.Close()
	})
	e := &rulesEnv{sweepEnv: &sweepEnv{ts: ts, dbh: d, t: t, client: ts.Client(), srv: srv}, jobsCancel: jobsCancel}
	// FIRST-USER BOOTSTRAP ABSORBER (add-rbac-model): every empty install
	// forces its first API-created user to instance_admin + org owner;
	// create that user here so the cast's users behave as requested.
	if status, body := e.admin(http.MethodPost, "/api/v1/admin/users", map[string]any{
		"login": "rules.installer", "password": "password-one"}); status != http.StatusCreated {
		t.Fatalf("bootstrap absorber: %d %v", status, body)
	}
	return e
}

// seedRulesProjects writes two real projects and one virtual one by hand
// (the fan-out's project set: kind <> 'virtual').
func seedRulesProjects(t *testing.T, d *db.DB) {
	t.Helper()
	for _, p := range []struct{ id, kind string }{
		{rulesProjA, "real"}, {rulesProjB, "real"}, {rulesProjVirtual, "virtual"},
	} {
		if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
			`INSERT INTO projects (id, name, org_id, space_id, kind, created_at) VALUES (?, ?, ?, NULL, ?, 1)`),
			p.id, p.id, model.DefaultOrgID, p.kind); err != nil {
			t.Fatalf("seed project %s: %v", p.id, err)
		}
	}
}

// admin issues an admin-token JSON request (the sweep env's admin uses
// its own token; this is the rules harness's).
func (e *rulesEnv) admin(method, path string, body any) (int, map[string]any) {
	e.t.Helper()
	return e.call(method, path, rulesAdminToken, body)
}

// setRole grants a project-role override through the governance plane,
// as the instance admin.
func (e *rulesEnv) setRole(t *testing.T, userID, project, role string) {
	t.Helper()
	status, body := e.admin(http.MethodPut, "/api/v1/admin/users/"+userID+"/roles/"+project,
		map[string]any{"role": role, "standing_filter": ""})
	if status != http.StatusOK {
		t.Fatalf("set role %s on %s: %d %v", role, project, status, body)
	}
}

func (e *rulesEnv) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(query), args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

// ruleRow is a custom_patterns row as the guards read it.
type ruleRow struct {
	id, lifecycle, createdBy, acceptedBy, proposedBy, revokedBy, revokedKind, ruleKey, contentHash string
	active, autoMerge, priority                                                                    int
	acceptedAt, revokedAt                                                                          sql.NullInt64
	target, mode                                                                                   string
}

func (e *rulesEnv) rule(t *testing.T, project, key string) ruleRow {
	t.Helper()
	var r ruleRow
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT id, lifecycle, active, created_by, accepted_by, proposed_by, revoked_by, revoked_kind, rule_key, content_hash,
		        COALESCE(target_defect_id,''), mode, auto_merge, priority, accepted_at, revoked_at
		 FROM custom_patterns WHERE project_id = ? AND proposed_by = ? AND rule_key = ?
		 ORDER BY created_at DESC, id DESC LIMIT 1`), project, rulesActor, key).Scan(
		&r.id, &r.lifecycle, &r.active, &r.createdBy, &r.acceptedBy, &r.proposedBy, &r.revokedBy, &r.revokedKind,
		&r.ruleKey, &r.contentHash, &r.target, &r.mode, &r.autoMerge, &r.priority, &r.acceptedAt, &r.revokedAt); err != nil {
		t.Fatalf("rule %s/%s: %v", project, key, err)
	}
	return r
}

// pluginRules is every plugin-origin row of a project (every lifecycle).
func (e *rulesEnv) pluginRules(t *testing.T, project string, lifecycle string) []ruleRow {
	t.Helper()
	q := `SELECT id, lifecycle, active, created_by, accepted_by, proposed_by, revoked_by, revoked_kind, rule_key, content_hash,
	             COALESCE(target_defect_id,''), mode, auto_merge, priority, accepted_at, revoked_at
	      FROM custom_patterns WHERE project_id = ? AND proposed_by = ?`
	args := []any{project, rulesActor}
	if lifecycle != "" {
		q += ` AND lifecycle = ?`
		args = append(args, lifecycle)
	}
	q += ` ORDER BY rule_key`
	rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(q), args...)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []ruleRow
	for rows.Next() {
		var r ruleRow
		if err := rows.Scan(&r.id, &r.lifecycle, &r.active, &r.createdBy, &r.acceptedBy, &r.proposedBy, &r.revokedBy, &r.revokedKind,
			&r.ruleKey, &r.contentHash, &r.target, &r.mode, &r.autoMerge, &r.priority, &r.acceptedAt, &r.revokedAt); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// auditAfter answers the parsed new_value of the audit rows an action
// wrote with the given target (the writer's after-snapshot).
func (e *rulesEnv) auditAfter(t *testing.T, action, target string) []map[string]any {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(
		`SELECT new_value FROM audit_log WHERE action = ? AND target = ? ORDER BY created_at, id`), action, target)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []map[string]any
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatalf("audit %s %s: new_value is not JSON: %v", action, target, err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// waitRulesLanded waits until the double runs and its booking landed
// `want` proposed rows in every real project.
func (e *rulesEnv) waitRulesLanded(t *testing.T, want int) {
	t.Helper()
	deadline := time.Now().Add(rulesWaitBooked)
	for {
		landed := true
		for _, proj := range rulesRealProjects {
			if e.count(t, `SELECT count(*) FROM custom_patterns WHERE project_id = ? AND proposed_by = ? AND lifecycle = 'proposed'`, proj, rulesActor) < want {
				landed = false
			}
		}
		if landed {
			return
		}
		if time.Now().After(deadline) {
			var diag strings.Builder
			for _, proj := range rulesRealProjects {
				fmt.Fprintf(&diag, " %s=%d", proj, e.count(t, `SELECT count(*) FROM custom_patterns WHERE project_id = ? AND proposed_by = ?`, proj, rulesActor))
			}
			status, body := e.admin(http.MethodGet, "/api/v1/plugins/"+rulesTestPluginID, nil)
			raw, _ := json.Marshal(body)
			t.Fatalf("the booking did not land %d proposed rows in every real project within %v (plugin rows:%s; status %d %s; refused answers %d)",
				want, rulesWaitBooked, diag.String(), status, raw,
				e.count(t, `SELECT count(*) FROM audit_log WHERE action = 'plugin.rules_rejected'`))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func dataOf(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("the body carries no data object: %v", body)
	}
	return data
}

func dataListOf(t *testing.T, body map[string]any) []map[string]any {
	t.Helper()
	raw, ok := body["data"].([]any)
	if !ok {
		t.Fatalf("the body carries no data list: %v", body)
	}
	out := make([]map[string]any, 0, len(raw))
	for _, x := range raw {
		m, ok := x.(map[string]any)
		if !ok {
			t.Fatalf("a data entry is not an object: %v", x)
		}
		out = append(out, m)
	}
	return out
}

// errCode reads the error envelope's code (ingest.APIError: the error
// field IS the code).
func errCode(body map[string]any) string {
	c, _ := body["error"].(string)
	return c
}

// str reads a string field, an omitted one reading "" (omitempty).
func fieldStr(m map[string]any, key string) string {
	c, _ := m[key].(string)
	return c
}

func field(m map[string]any, key string) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	}
	return -1
}

// --- the fan-out ---------------------------------------------------------------

// TestPluginRulesBookingLandsInEveryRealProject — design 3's end-to-end
// oracle and R-R8's fan-out: the double answers ok:3 through the REAL
// host; the booking lands three `proposed` rows in each real project and
// none in the virtual one; every row is inert (active 0, no target) with
// the provenance, the key and the content hash; one `pattern.propose`
// summary row per real project names three new; nothing was refused.
func TestPluginRulesBookingLandsInEveryRealProject(t *testing.T) {
	e := bootRulesEnv(t, "ok:3")
	e.waitRulesLanded(t, 3)
	for _, proj := range rulesRealProjects {
		rows := e.pluginRules(t, proj, "")
		if len(rows) != 3 {
			t.Fatalf("%s: %d plugin rows, want 3", proj, len(rows))
		}
		for i, r := range rows {
			if r.lifecycle != triage.LifecycleProposed || r.active != 0 || r.proposedBy != rulesActor ||
				r.target != "" || r.ruleKey != fmt.Sprintf("rule-%d", i+1) || r.contentHash == "" || r.createdBy != rulesActor {
				t.Errorf("%s: an inert proposal reads %+v", proj, r)
			}
		}
		if n := len(e.auditAfter(t, "pattern.propose", rulesBookSummary+proj)); n != 1 {
			t.Errorf("%s: %d pattern.propose summary rows, want 1", proj, n)
		} else if after := e.auditAfter(t, "pattern.propose", rulesBookSummary+proj)[0]; field(after, "new") != 3 || field(after, "merged") != 0 {
			t.Errorf("%s: the summary row counts new 3 merged 0, got %v", proj, after)
		}
	}
	if n := len(e.pluginRules(t, rulesProjVirtual, "")); n != 0 {
		t.Fatalf("the virtual project received %d proposals; the walk is kind <> 'virtual'", n)
	}
	if n := e.count(t, `SELECT count(*) FROM audit_log WHERE action = 'plugin.rules_rejected'`); n != 0 {
		t.Fatalf("%d refused answers: the lawful set was refused", n)
	}
	// the same answer booked again (the plugin's next spawn) writes
	// nothing: the fan-out is idempotent at the wiring too.
	if err := e.srv.bookDetectorRules(context.Background(), plugin.DetectorRulesEvent{PluginID: rulesTestPluginID, Rules: lawfulRules(3)}); err != nil {
		t.Fatal(err)
	}
	for _, proj := range rulesRealProjects {
		if n := len(e.pluginRules(t, proj, "")); n != 3 {
			t.Errorf("%s after a second booking: %d plugin rows, want 3", proj, n)
		}
		if n := len(e.auditAfter(t, "pattern.propose", rulesBookSummary+proj)); n != 1 {
			t.Errorf("%s after a second booking: %d pattern.propose rows, want 1 (a re-book writes no summary row)", proj, n)
		}
	}
}

// --- the human's verbs -----------------------------------------------------------

// TestPluginRulesVerbsAnswerTheCodes — R-R10 at the HTTP edge: accept 200
// and the author (created_by = accepted_by the actor, proposed_by the
// plugin kept, the rule live); accept on an AUTHORED row 409
// pattern-not-a-proposal; revoke 200 and the tombstone (revoked human;
// the same answer booked again changes nothing and writes no summary
// row); revoke on an authored row 400 naming pattern-not-plugin-authored;
// a second revoke a 200 no-op; the list carrying the lifecycle fields.
func TestPluginRulesVerbsAnswerTheCodes(t *testing.T) {
	e := bootRulesEnv(t, "ok:3")
	e.waitRulesLanded(t, 3)
	const base = "/api/v1/projects/" + rulesProjA + "/custom-patterns"

	status, body := e.admin(http.MethodGet, base, nil)
	if status != http.StatusOK {
		t.Fatalf("list: %d %v", status, body)
	}
	list := dataListOf(t, body)
	if len(list) != 3 {
		t.Fatalf("the list carries %d rules, want the three proposals", len(list))
	}
	for _, v := range list {
		if v["lifecycle"] != triage.LifecycleProposed || v["proposedBy"] != rulesActor || v["active"] != false ||
			v["ruleKey"] == "" || v["contentHash"] == "" || fieldStr(v, "revokedKind") != "" {
			t.Errorf("the list's proposal reads %v", v)
		}
	}

	// ACCEPT as proposed (an empty body): 200 and the author.
	r1 := e.rule(t, rulesProjA, "rule-1")
	status, body = e.admin(http.MethodPost, base+"/"+r1.id+"/accept", nil)
	if status != http.StatusOK {
		t.Fatalf("accept: %d %v", status, body)
	}
	got := dataOf(t, body)
	if got["lifecycle"] != triage.LifecycleAccepted || got["createdBy"] == rulesActor || got["createdBy"] != got["acceptedBy"] ||
		got["proposedBy"] != rulesActor || got["active"] != true || got["standalone"] != true {
		t.Fatalf("the accepted rule reads %v", got)
	}
	if row := e.rule(t, rulesProjA, "rule-1"); row.lifecycle != triage.LifecycleAccepted || row.createdBy != got["createdBy"] || row.active != 1 {
		t.Errorf("the stored row reads %+v", row)
	}
	if n := len(e.auditAfter(t, "pattern.accept", "pattern:"+r1.id)); n != 1 {
		t.Errorf("%d pattern.accept rows, want 1", n)
	}

	// An AUTHORED row (a human's create) refuses the accept: 409.
	status, body = e.admin(http.MethodPost, base, map[string]any{"messageRe": "^authored rule$", "confirmBreadth": true})
	if status != http.StatusCreated {
		t.Fatalf("create an authored rule: %d %v", status, body)
	}
	authored := dataOf(t, body)["id"].(string)
	status, body = e.admin(http.MethodPost, base+"/"+authored+"/accept", nil)
	if status != http.StatusConflict || errCode(body) != "pattern-not-a-proposal" {
		t.Fatalf("accept on an authored row: %d %s, want 409 pattern-not-a-proposal: %v", status, errCode(body), body)
	}

	// REVOKE the accepted rule: 200, revoked by the human.
	status, body = e.admin(http.MethodPost, base+"/"+r1.id+"/revoke", map[string]any{"note": "not this one"})
	if status != http.StatusOK {
		t.Fatalf("revoke: %d %v", status, body)
	}
	got = dataOf(t, body)
	if got["lifecycle"] != triage.LifecycleRevoked || got["revokedKind"] != triage.RevokedKindHuman || got["active"] != false || got["revokedBy"] == "" {
		t.Fatalf("the revoked rule reads %v", got)
	}
	// A second revoke is a 200 no-op.
	if status, body = e.admin(http.MethodPost, base+"/"+r1.id+"/revoke", nil); status != http.StatusOK {
		t.Fatalf("a second revoke: %d %v, want the 200 no-op", status, body)
	}
	// THE TOMBSTONE at the wiring: the same answer booked again — the
	// revoked row stays revoked, no new row, no summary row.
	if err := e.srv.bookDetectorRules(context.Background(), plugin.DetectorRulesEvent{PluginID: rulesTestPluginID, Rules: lawfulRules(3)}); err != nil {
		t.Fatal(err)
	}
	if row := e.rule(t, rulesProjA, "rule-1"); row.lifecycle != triage.LifecycleRevoked || row.revokedKind != triage.RevokedKindHuman {
		t.Errorf("the re-proposed tombstone reads %+v", row)
	}
	if n := len(e.pluginRules(t, rulesProjA, "")); n != 3 {
		t.Errorf("%d plugin rows after the re-proposal, want 3", n)
	}
	if n := len(e.auditAfter(t, "pattern.propose", rulesBookSummary+rulesProjA)); n != 1 {
		t.Errorf("%d pattern.propose rows after the re-proposal, want 1", n)
	}

	// REVOKE on the authored row: 400, pattern-not-plugin-authored.
	// FIX ROUND 1 (the code review of record, item 4): the leg reads the CODE
	// (the spec's R-R10 and the web's isNotPluginAuthored read it), which
	// the message-only reading let drift to bad-request.
	status, body = e.admin(http.MethodPost, base+"/"+authored+"/revoke", nil)
	if status != http.StatusBadRequest || errCode(body) != "pattern-not-plugin-authored" {
		t.Fatalf("revoke on an authored row: %d %s, want 400 with code pattern-not-plugin-authored: %v", status, errCode(body), body)
	}
}

// --- the switch --------------------------------------------------------------------

// TestPluginRulesOptInOnCountsAHeldPairAndOffRevokes — R-R6 at the HTTP
// edge. The held pair is a human rule over rule-1's pair, created before
// the flip: the PUT ON answers 200 with merged 2, superseded 0, skipped
// 1; the merged rows are fenced (standalone, supplement, the flag off,
// the plugin the author, the admin the acceptor); the held row stays
// proposed; the pattern.opt_in row names the same counts; the list's
// switch block reads the flag, who set it and the counts. A malformed id
// refuses 400 before anything is written; a body that does not say which
// way refuses 400; a plugin id the host does not know takes a no-op row
// and the list shows it. OFF answers 200 with revoked 2: every merged row
// revoked optin_off by the system, the list shows them revoked, the held
// row still proposed, the accepted-by-a-human row untouched. The body is
// bounded like every authoring body.
func TestPluginRulesOptInOnCountsAHeldPairAndOffRevokes(t *testing.T) {
	e := bootRulesEnv(t, "ok:3")
	e.waitRulesLanded(t, 3)
	const base = "/api/v1/projects/" + rulesProjA + "/custom-patterns"
	const optins = base + "/plugin-opt-ins"

	// The held pair: a human rule over rule-1's regexes.
	if status, body := e.admin(http.MethodPost, base, map[string]any{
		"messageRe": "^timeout in step 1$", "traceRe": "at step-1", "confirmBreadth": true}); status != http.StatusCreated {
		t.Fatalf("create the holding rule: %d %v", status, body)
	}
	// A malformed plugin id: 400, and nothing was written.
	status, body := e.admin(http.MethodPut, optins+"/Bad_Id", map[string]any{"autoMerge": true})
	if status != http.StatusBadRequest || errCode(body) != "malformed-plugin-id" {
		t.Fatalf("a malformed plugin id: %d %s, want 400 malformed-plugin-id: %v", status, errCode(body), body)
	}
	if n := e.count(t, `SELECT count(*) FROM plugin_rule_optins`); n != 0 {
		t.Fatalf("%d opt-in rows after a malformed id", n)
	}
	// The body must say which way.
	// (The decoder matches names case-insensitively, so "automerge" still
	// says which way; the snake_case spelling is the real typo.)
	for name, b := range map[string]any{"an empty object": map[string]any{}, "a null field": map[string]any{"autoMerge": nil}, "a typo'd field": map[string]any{"auto_merge": true}} {
		if status, body = e.admin(http.MethodPut, optins+"/"+rulesTestPluginID, b); status != http.StatusBadRequest || errCode(body) != "auto-merge-required" {
			t.Errorf("%s: %d %s, want 400 auto-merge-required: %v", name, status, errCode(body), body)
		}
	}
	if st, raw := e.raw(http.MethodPut, optins+"/"+rulesTestPluginID, rulesAdminToken, "{not json", nil); st != http.StatusBadRequest || !strings.Contains(raw, "bad-json") {
		t.Errorf("a body that is not JSON: %d %s, want 400 bad-json", st, raw)
	}
	if n := e.count(t, `SELECT count(*) FROM plugin_rule_optins`); n != 0 {
		t.Fatalf("%d opt-in rows after refused bodies", n)
	}

	// ON.
	status, body = e.admin(http.MethodPut, optins+"/"+rulesTestPluginID, map[string]any{"autoMerge": true})
	if status != http.StatusOK {
		t.Fatalf("PUT on: %d %v", status, body)
	}
	got := dataOf(t, body)
	if got["autoMerge"] != true || field(got, "merged") != 2 || field(got, "superseded") != 0 || field(got, "skipped") != 1 || field(got, "revoked") != 0 {
		t.Fatalf("the ON answer reads %v, want merged 2 superseded 0 skipped 1", got)
	}
	for _, key := range []string{"rule-2", "rule-3"} {
		r := e.rule(t, rulesProjA, key)
		if r.lifecycle != triage.LifecycleAutoMerged || r.active != 1 || r.target != "" || r.mode != "supplement" || r.autoMerge != 0 ||
			r.createdBy != rulesActor || r.acceptedBy != "admin" || !r.acceptedAt.Valid {
			t.Errorf("%s: the merged row reads %+v", key, r)
		}
	}
	if r := e.rule(t, rulesProjA, "rule-1"); r.lifecycle != triage.LifecycleProposed || r.active != 0 {
		t.Errorf("the held pair's row reads %+v, want proposed and inert", r)
	}
	rows := e.auditAfter(t, "pattern.opt_in", rulesOptInSummary+rulesProjA)
	if len(rows) != 1 || field(rows[0], "merged") != 2 || field(rows[0], "skipped") != 1 || rows[0]["autoMerge"] != true {
		t.Errorf("the pattern.opt_in rows read %v, want one naming merged 2 skipped 1", rows)
	}
	if n := e.count(t, `SELECT count(*) FROM audit_log WHERE action = 'pattern.auto_merge' AND actor = ?`, rulesActor); n != 2 {
		t.Errorf("%d pattern.auto_merge rows, want 2", n)
	}
	status, body = e.admin(http.MethodGet, optins, nil)
	if status != http.StatusOK {
		t.Fatalf("the opt-ins list: %d %v", status, body)
	}
	if list := dataListOf(t, body); len(list) != 1 || list[0]["pluginId"] != rulesTestPluginID || list[0]["autoMerge"] != true ||
		list[0]["setBy"] != "admin" || field(list[0], "setAt") <= 0 || field(list[0], "waiting") != 1 || field(list[0], "merged") != 2 {
		t.Errorf("the opt-ins list reads %v", body)
	}

	// A plugin id the host does not know: a no-op row, listed.
	status, body = e.admin(http.MethodPut, optins+"/other.plugin", map[string]any{"autoMerge": true})
	if status != http.StatusOK || field(dataOf(t, body), "merged") != 0 {
		t.Fatalf("an unknown plugin id: %d %v, want 200 with nothing merged", status, body)
	}
	status, body = e.admin(http.MethodGet, optins, nil)
	list := dataListOf(t, body)
	if status != http.StatusOK || len(list) != 2 || list[0]["pluginId"] != "other.plugin" || list[1]["pluginId"] != rulesTestPluginID {
		t.Fatalf("the opt-ins list after the unknown id reads %v, want other.plugin then testorama.rules", body)
	}

	// OFF.
	status, body = e.admin(http.MethodPut, optins+"/"+rulesTestPluginID, map[string]any{"autoMerge": false})
	if status != http.StatusOK {
		t.Fatalf("PUT off: %d %v", status, body)
	}
	if got = dataOf(t, body); got["autoMerge"] != false || field(got, "revoked") != 2 || field(got, "merged") != 0 || field(got, "skipped") != 0 {
		t.Fatalf("the OFF answer reads %v, want revoked 2", got)
	}
	for _, key := range []string{"rule-2", "rule-3"} {
		if r := e.rule(t, rulesProjA, key); r.lifecycle != triage.LifecycleRevoked || r.revokedKind != triage.RevokedKindOptInOff ||
			r.active != 0 || r.revokedBy != triage.ActorSystem || r.revokedAt.Valid != true {
			t.Errorf("%s: the OFF row reads %+v", key, r)
		}
	}
	if r := e.rule(t, rulesProjA, "rule-1"); r.lifecycle != triage.LifecycleProposed {
		t.Errorf("the held row after OFF reads %+v, want proposed", r)
	}
	if n := e.count(t, `SELECT count(*) FROM audit_log WHERE action = 'pattern.revoke' AND actor = ?`, triage.ActorSystem); n != 2 {
		t.Errorf("%d pattern.revoke rows by the system, want 2", n)
	}
	// The list shows them revoked.
	status, body = e.admin(http.MethodGet, base, nil)
	if status != http.StatusOK {
		t.Fatalf("the patterns list after OFF: %d %v", status, body)
	}
	byKey := map[string]map[string]any{}
	for _, v := range dataListOf(t, body) {
		if v["proposedBy"] == rulesActor {
			byKey[v["ruleKey"].(string)] = v
		}
	}
	if byKey["rule-2"]["lifecycle"] != triage.LifecycleRevoked || byKey["rule-2"]["revokedKind"] != triage.RevokedKindOptInOff ||
		byKey["rule-3"]["lifecycle"] != triage.LifecycleRevoked || byKey["rule-1"]["lifecycle"] != triage.LifecycleProposed {
		t.Errorf("the list after OFF reads %v", byKey)
	}
	status, body = e.admin(http.MethodGet, optins, nil)
	list = dataListOf(t, body)
	if status != http.StatusOK || len(list) != 2 || list[1]["autoMerge"] != false || field(list[1], "waiting") != 1 || field(list[1], "merged") != 0 {
		t.Errorf("the opt-ins list after OFF reads %v", body)
	}

	// The body is bounded like every authoring body: over a mebibyte
	// refuses 400 before the handler reads it.
	if st, _ := e.raw(http.MethodPut, optins+"/"+rulesTestPluginID, rulesAdminToken, strings.Repeat("x", (1<<20)+1), nil); st != http.StatusBadRequest {
		t.Errorf("an oversized body: %d, want 400", st)
	}
}

// TestPluginRulesOptInProjectRoleLeg — REVIEW ROUND 1, FIX 8: the
// PROJECT-role column of the PUT's oracle. An org DEVELOPER alone is
// refused (no plugins:write in the developer's bundle); with a project
// ADMIN override the same developer answers 200 and the row is written
// (set_by the developer); with a project MAINTAINER override the same
// developer answers 403 BEFORE any handler runs — proven by a malformed
// plugin id, which the handler would refuse 400: the middleware's 403
// comes first — and the row is unchanged. The org owner answers 200 (the
// content star); the content-blind org admin 403. Red under the mutant
// that makes the PUT an instance-plane lane again: the admin leg's 200
// becomes 403.
func TestPluginRulesOptInProjectRoleLeg(t *testing.T) {
	e := bootRulesEnv(t, "ok:3")
	e.waitRulesLanded(t, 3)
	const base = "/api/v1/projects/" + rulesProjA + "/custom-patterns/plugin-opt-ins"
	const put = base + "/" + rulesTestPluginID

	status, body := e.admin(http.MethodPost, "/api/v1/admin/users", map[string]any{
		"login": "rules.dev", "password": "password-one", "org_role": "developer"})
	if status != http.StatusCreated {
		t.Fatalf("cast developer: %d %v", status, body)
	}
	devID := dataOf(t, body)["id"].(string)
	dev := e.login(t, "rules.dev")

	// The org developer alone: refused before any handler runs.
	if status, body = e.call(http.MethodPut, base+"/Bad_Id", dev, map[string]any{"autoMerge": true}); status != http.StatusForbidden {
		t.Fatalf("an org developer without an override: %d, want 403 (the handler would say 400): %v", status, body)
	}
	// The project admin override: 200 and the row written.
	e.setRole(t, devID, rulesProjA, "admin")
	status, body = e.call(http.MethodPut, put, dev, map[string]any{"autoMerge": true})
	if status != http.StatusOK {
		t.Fatalf("the project admin override: %d, want 200: %v", status, body)
	}
	if got := dataOf(t, body); field(got, "merged") != 3 {
		t.Errorf("the admin's flip reads %v, want three merged", got)
	}
	var autoMerge int
	var setBy string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT auto_merge, set_by FROM plugin_rule_optins WHERE project_id = ? AND plugin_id = ?`), rulesProjA, rulesTestPluginID).Scan(&autoMerge, &setBy); err != nil {
		t.Fatal(err)
	}
	if autoMerge != 1 || setBy != "user:"+devID {
		t.Fatalf("the row after the admin's flip reads auto_merge %d set_by %q, want 1 and the developer", autoMerge, setBy)
	}
	// The maintainer override: 403 before any handler runs, the row unchanged.
	e.setRole(t, devID, rulesProjA, "maintainer")
	if status, body = e.call(http.MethodPut, base+"/Bad_Id", dev, map[string]any{"autoMerge": true}); status != http.StatusForbidden {
		t.Errorf("a project maintainer with a malformed id: %d, want the middleware's 403 (the handler would say 400): %v", status, body)
	}
	if status, body = e.call(http.MethodPut, put, dev, map[string]any{"autoMerge": false}); status != http.StatusForbidden {
		t.Errorf("a project maintainer: %d, want 403: %v", status, body)
	}
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT auto_merge, set_by FROM plugin_rule_optins WHERE project_id = ? AND plugin_id = ?`), rulesProjA, rulesTestPluginID).Scan(&autoMerge, &setBy); err != nil {
		t.Fatal(err)
	}
	if autoMerge != 1 || setBy != "user:"+devID {
		t.Fatalf("the row after the maintainer's refused call reads auto_merge %d set_by %q, want it unchanged", autoMerge, setBy)
	}
	// The org roles: the owner's star grants; the content-blind admin is refused.
	owner := e.login(t, "rules.installer")
	if status, body = e.call(http.MethodPut, base+"/other.plugin", owner, map[string]any{"autoMerge": true}); status != http.StatusOK {
		t.Errorf("the org owner: %d, want 200: %v", status, body)
	}
	status, body = e.admin(http.MethodPost, "/api/v1/admin/users", map[string]any{
		"login": "rules.orgadmin", "password": "password-one", "org_role": "admin"})
	if status != http.StatusCreated {
		t.Fatalf("cast org admin: %d %v", status, body)
	}
	orgAdmin := e.login(t, "rules.orgadmin")
	if status, body = e.call(http.MethodPut, base+"/other.plugin", orgAdmin, map[string]any{"autoMerge": false}); status != http.StatusForbidden {
		t.Errorf("the content-blind org admin: %d, want 403: %v", status, body)
	}
}

// --- the teardown pin ------------------------------------------------------------

// TestPluginRulesCloseSettlesABookingInFlight — THE TEARDOWN PIN of the
// rules drainer (the env-planes law: the rows land before the database
// closes, or not at all). A booking is held in flight (its first attempt
// waits for its context); Close begins; the teardown's cancel ends the
// attempt — the per-project transaction never ran, nothing is
// half-landed — and the drainer's LAST bounded attempt books the answer
// before the plane settles: read AT ONCE after Close returned, the three
// proposals stand in every real project and none in the virtual one, and
// the plane is settled inside the bound. Red when planeDone's closer
// stops waiting for rulesDone (Close returns with the rows absent and
// the plane unsettled) and when the rules hook is not wired at boot.
func TestPluginRulesCloseSettlesABookingInFlight(t *testing.T) {
	old := pluginCloseWait
	pluginCloseWait = 3 * time.Second
	t.Cleanup(func() { pluginCloseWait = old })

	srv := bootClosePinServer(t, Options{}, nil)
	seedRulesProjects(t, srv.db)
	p := srv.plugins
	var calls atomic.Int32
	entered := make(chan struct{})
	real := srv.bookDetectorRules
	p.rulesBook = func(ctx context.Context, ev plugin.DetectorRulesEvent) error {
		if calls.Add(1) == 1 {
			close(entered)
			<-ctx.Done() // the booking in flight: only the teardown's cancel ends it
			return ctx.Err()
		}
		return real(ctx, ev)
	}
	p.rulesObserved(plugin.DetectorRulesEvent{PluginID: rulesTestPluginID, Rules: lawfulRules(3)})
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the booking never began")
	}
	start := time.Now()
	srv.Close()
	elapsed := time.Since(start)
	// READ AT ONCE, no polling.
	if got := calls.Load(); got != 2 {
		t.Fatalf("the teardown ended the in-flight attempt and allowed ONE last booking: want 2 attempts, got %d", got)
	}
	for _, proj := range rulesRealProjects {
		var n int
		if err := srv.db.Read.QueryRowContext(context.Background(), srv.db.Rebind(
			`SELECT count(*) FROM custom_patterns WHERE project_id = ? AND proposed_by = ? AND lifecycle = 'proposed'`), proj, rulesActor).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 3 {
			t.Errorf("%s: %d proposed rows right after Close returned (%v), want 3: Close returned before the booking landed", proj, n, elapsed)
		}
	}
	if n := eCount(t, srv.db, `SELECT count(*) FROM custom_patterns WHERE project_id = ?`, rulesProjVirtual); n != 0 {
		t.Errorf("the virtual project received %d proposals", n)
	}
	select {
	case <-srv.WaitPluginTeardown():
	default:
		t.Fatalf("Close returned after %v with the plugin plane unsettled: it gave up at the bound", elapsed)
	}
	if elapsed >= pluginCloseWait {
		t.Fatalf("Close took %v — the bound; the last attempt should have landed first", elapsed)
	}
}

// TestPluginRulesCloseSettlesWhenTheBookingNeverLands — the pin's other
// half ("or not at all"): a booking the last attempt cannot land writes
// NOTHING — no proposal, no summary row: each project's transaction is
// whole — and the plane settles anyway inside the bound, so Close
// returns and a lost answer waits for the plugin's next spawn (the
// booking is idempotent).
func TestPluginRulesCloseSettlesWhenTheBookingNeverLands(t *testing.T) {
	old := pluginCloseWait
	pluginCloseWait = 3 * time.Second
	t.Cleanup(func() { pluginCloseWait = old })

	srv := bootClosePinServer(t, Options{}, nil)
	seedRulesProjects(t, srv.db)
	p := srv.plugins
	var attempts atomic.Int32
	p.rulesBook = func(context.Context, plugin.DetectorRulesEvent) error {
		attempts.Add(1)
		return errors.New("read projects: database is locked (5) (SQLITE_BUSY)")
	}
	p.rulesObserved(plugin.DetectorRulesEvent{PluginID: rulesTestPluginID, Rules: lawfulRules(3)})
	// Let the drainer take the event and fail its first attempt, so the
	// plane is mid-retry (the bounded ladder) when Close begins.
	deadline := time.Now().Add(5 * time.Second)
	for attempts.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if attempts.Load() == 0 {
		t.Fatal("the drainer never took the event")
	}
	start := time.Now()
	srv.Close()
	elapsed := time.Since(start)
	if n := eCount(t, srv.db, `SELECT count(*) FROM custom_patterns`); n != 0 {
		t.Errorf("%d custom_patterns rows after a booking that never landed", n)
	}
	if n := eCount(t, srv.db, `SELECT count(*) FROM audit_log WHERE action = 'pattern.propose'`); n != 0 {
		t.Errorf("%d summary rows after a booking that never landed", n)
	}
	select {
	case <-srv.WaitPluginTeardown():
	default:
		t.Fatalf("Close returned after %v with the plugin plane unsettled: it gave up at the bound", elapsed)
	}
	if elapsed >= pluginCloseWait {
		t.Fatalf("Close took %v — the bound; a failing last attempt returns at once", elapsed)
	}
	if attempts.Load() < 2 {
		t.Errorf("the teardown allowed one last attempt: %d attempts", attempts.Load())
	}
}

func eCount(t *testing.T, d *db.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(query), args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
