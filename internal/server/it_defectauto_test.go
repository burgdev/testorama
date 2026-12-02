package server_test

// it_defectauto_test.go — the defect-automation plugin end-to-end
// (openspec: add-defect-automation): upload → finish → router → plugin
// subprocess → the plugin's own API reads → defect resolved, with the
// law pinned end-to-end — N consecutive greens resolve, a human
// re-open exempts, and green runs in a foreign project never touch
// another project's defect. The plugin's credential carries a real API
// key minted on this server; the plugin acts on the same HTTP surface
// production would.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ids"
)

// --- plugin build (the it_notify_test pattern) -----------------------------------

var (
	defectAutoBuildOnce sync.Once
	defectAutoBuiltPath string
	defectAutoBuildErr  error
)

func buildDefectAutoPlugin(t *testing.T) string {
	t.Helper()
	defectAutoBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-server-defectauto-")
		if err != nil {
			defectAutoBuildErr = err
			return
		}
		out := filepath.Join(dir, "defect-automation")
		cmd := exec.Command("go", "build", "-o", out, "./plugins/examples/defect-automation") //nolint:gosec // G204: the suite's own command, go build of this repository's plugin into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		cmd.Dir = filepath.Join("..", "..")
		if raw, err := cmd.CombinedOutput(); err != nil {
			defectAutoBuildErr = fmt.Errorf("build defect-automation plugin: %w: %s", err, raw)
			return
		}
		defectAutoBuiltPath = out
	})
	if defectAutoBuildErr != nil {
		t.Fatal(defectAutoBuildErr)
	}
	return defectAutoBuiltPath
}

// --- environment -------------------------------------------------------------------

// bootDefectAutoEnv boots a plugin-less server (the notify env), then
// wires the defect-automation plugin AFTER boot: the credential needs
// both the live server URL (api_url) and a real key (api_key), so the
// manifest + plugins.yaml land mid-test and a config reload attaches
// the generation (the TestNotifyReloadKeepsDeliveries off→on path).
type defectAutoEnv struct {
	*notifyEnv
	pluginKeyID    string
	pluginKeyToken string
}

func bootDefectAutoEnv(t *testing.T, credentialExtra string) *defectAutoEnv {
	t.Helper()
	e := &defectAutoEnv{notifyEnv: bootNotifyEnv(t, false, "")}

	// The dedicated key the plugin acts with — its id is the audit
	// actor (key:<id>), and its name ties the two together in the audit
	// log's key views.
	e.pluginKeyID, e.pluginKeyToken = e.createNotifyKey(t,
		`{"name": "defect-automation", "scopes": ["defects:read", "defects:write", "tracker:read", "results:read", "testruns:read"]}`)

	// The plugin directory: manifest + binary.
	root := filepath.Join(filepath.Dir(e.cfgDir), "plugins")
	daDir := filepath.Join(root, "defect-automation")
	if err := os.MkdirAll(daDir, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := `id: testorama.defect-automation
name: Defect automation
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./defect-automation
capabilities: [observer:events]
subscriptions:
  - testrun.finished
  - defect.created
  - defect.updated
  - defect.state_changed
  - schedule.failed
`
	if err := os.WriteFile(filepath.Join(daDir, "plugin.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(buildDefectAutoPlugin(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(daDir, "defect-automation"), raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}

	pluginsYAML := fmt.Sprintf(`enabled: true
dir: %s
defaults:
  timeout: 10s
plugins:
  - id: testorama.defect-automation
    credential: defect-automation
credentials:
  defect-automation:
    api_url: %s
    api_key: %s
    auto_resolve_after_runs: "2"
%s`, root, e.url, e.pluginKeyToken, credentialExtra)
	if err := os.WriteFile(filepath.Join(e.cfgDir, "plugins.yaml"), []byte(pluginsYAML), 0o600); err != nil {
		t.Fatal(err)
	}

	// Attach the generation through the documented reload path.
	if code, out := e.call(http.MethodPost, "/api/v1/admin/config/reload", nil, ""); code != 200 {
		t.Fatalf("config reload = %d: %v", code, out)
	}
	waitFor(t, 30*time.Second, "defect-automation plugin running", func() bool {
		code, out := e.call(http.MethodGet, "/api/v1/plugins/testorama.defect-automation", nil, "")
		if code != 200 {
			return false
		}
		data, _ := out["data"].(map[string]any)
		return data != nil && data["state"] == "running"
	})

	// The event feed: one admin-plane subscription. audience project:demo
	// (an admin broadcast — always visibility-allowed); no projectId ⇒
	// every project's events route (the cross-project adversarial case
	// rides the same subscription).
	if code, out := e.call(http.MethodPost, "/api/v1/notifications", map[string]any{
		"audience": "project:demo", "eventType": "*",
		"channel": "testorama.defect-automation", "digest": "immediate",
	}, ""); code != http.StatusCreated {
		t.Fatalf("subscribe = %d: %v", code, out)
	}
	return e
}

// uploadCase posts one JSON result through the real ingest API with a
// FIXED historyId, so every run of the same case lands on the same
// case id (the stable-key contract).
func (e *defectAutoEnv) uploadCase(t *testing.T, project, ref, historyID, status string) {
	e.t.Helper()
	body := map[string]any{
		"historyId": historyID, "name": historyID, "fullName": "Suite." + historyID,
		"status": status,
	}
	raw, _ := json.Marshal(body)
	r, err := http.NewRequest(http.MethodPost,
		e.url+"/api/v1/projects/"+project+"/uploads?testrun_ref="+ref, strings.NewReader(string(raw)))
	if err != nil {
		e.t.Fatal(err)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+pluginAdminToken)
	resp, err := e.client.Do(r)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		e.t.Fatalf("upload %s (%s) = %d", ref, status, resp.StatusCode)
	}
}

// caseIDFor resolves one case id by (project, fullName) from the DB
// (the deterministic name the upload body carries).
func (e *defectAutoEnv) caseIDFor(t *testing.T, project, historyID string) string {
	e.t.Helper()
	var caseID string
	err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_cases WHERE project_id = ? AND full_name = ?`,
		project, "Suite."+historyID).Scan(&caseID)
	if err != nil {
		t.Fatalf("resolve case id for %s/%s: %v", project, historyID, err)
	}
	return caseID
}

// createKnownDefect creates one acknowledged defect linked to the cases.
func (e *defectAutoEnv) createKnownDefect(t *testing.T, project string, cases ...string) string {
	e.t.Helper()
	code, out := e.call(http.MethodPost, "/api/v1/projects/"+project+"/defects", map[string]any{
		"title": "automated defect", "category": "test", "cases": cases,
		"note": "seeded for defect-automation E2E",
	}, "")
	if code != http.StatusCreated {
		e.t.Fatalf("create defect = %d: %v", code, out)
	}
	data, _ := out["data"].(map[string]any)
	id, _ := data["id"].(string)
	if code, out := e.call(http.MethodPost, "/api/v1/projects/"+project+"/defects/"+id+"/transition",
		map[string]any{"to": "known", "note": "acknowledged by test"}, ""); code != 200 {
		e.t.Fatalf("ack defect = %d: %v", code, out)
	}
	return id
}

// defectState reads one defect's state through the API.
func (e *defectAutoEnv) defectState(t *testing.T, project, id string) string {
	e.t.Helper()
	code, out := e.call(http.MethodGet, "/api/v1/projects/"+project+"/defects/"+id, nil, "")
	if code != 200 {
		e.t.Fatalf("get defect = %d: %v", code, out)
	}
	data, _ := out["data"].(map[string]any)
	d, _ := data["defect"].(map[string]any)
	s, _ := d["state"].(string)
	return s
}

// lastDefectNote reads the newest triage history row's note for a defect.
func (e *defectAutoEnv) lastDefectNote(t *testing.T, project, id string) string {
	e.t.Helper()
	var note string
	err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT note FROM triage WHERE project_id = ? AND defect_id = ? ORDER BY created_at DESC, id DESC LIMIT 1`,
		project, id).Scan(&note)
	if err != nil {
		t.Fatalf("read triage note: %v", err)
	}
	return note
}

// auditActors returns every audit actor for one action+target.
func (e *defectAutoEnv) auditActors(t *testing.T, action, target string) []string {
	e.t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(),
		`SELECT actor FROM audit_log WHERE action = ? AND target = ?`, action, target)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var actor string
		if err := rows.Scan(&actor); err == nil {
			out = append(out, actor)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("audit actors: %v", err)
	}
	return out
}

// tickPastRunFinish guarantees the wall clock has advanced at least
// ms ticks past any timestamp taken before the call. The
// defect-automation evidence gate compares run-finish vs defect-creation
// at MILLISECOND precision, and the same-millisecond boundary is
// deliberately ambiguous (engine.go's gate: <= — a same-ms run is NOT
// evidence; under-count beats a false resolve). The tick is now
// belt-and-braces: even without it a same-ms da-run-1 would be skipped
// by the gate — but the journey pins the DISTINCT-millisecond world it
// means to test, deterministically, whatever the boundary rule.
func tickPastRunFinish() {
	target := time.Now().UnixMilli() + 2
	for time.Now().UnixMilli() < target {
		time.Sleep(time.Millisecond)
	}
}

// --- the law, end to end -------------------------------------------------------------

func TestDefectAutomationConsecutiveGreensResolve(t *testing.T) {
	t.Parallel()
	e := bootDefectAutoEnv(t, "")

	// Run 1 lands BEFORE the defect exists (its event evaluates over an
	// empty open set — no evidence, no error).
	e.uploadCase(t, "demo", "da-run-1", "hist-da-login", "passed")
	caseID := e.caseIDFor(t, "demo", "hist-da-login")
	// Same-millisecond boundary: without this tick the defect can be
	// created in the very ms da-run-1 finished. The evidence gate (<=,
	// engine.go) would skip such a run — same-ms evidence is ambiguous
	// and under-counted — so the tick is belt-and-braces, pinning the
	// distinct-ms world the test means to exercise (observed red under
	// strict-< resolved on [run1,run2] instead of [run2,run3]).
	tickPastRunFinish()
	defectID := e.createKnownDefect(t, "demo", caseID)

	// Two more green runs: N=2 reached on the second.
	e.uploadCase(t, "demo", "da-run-2", "hist-da-login", "passed")
	e.uploadCase(t, "demo", "da-run-3", "hist-da-login", "passed")

	waitFor(t, 45*time.Second, "defect auto-resolved after N=2 greens", func() bool {
		return e.defectState(t, "demo", defectID) == "fixed"
	})

	// The evidence note: plugin id, the rule, and the runs.
	note := e.lastDefectNote(t, "demo", defectID)
	for _, want := range []string{
		"auto-resolved by testorama.defect-automation",
		"2 consecutive finished runs",
	} {
		if !strings.Contains(note, want) {
			t.Errorf("note missing %q: %s", want, note)
		}
	}
	// da-run-1 predates the defect; the evidence is exactly the two
	// runs that counted (by their canonical ids).
	for _, ref := range []string{"da-run-2", "da-run-3"} {
		var runID string
		if err := e.dbh.Read.QueryRowContext(context.Background(),
			`SELECT id FROM testruns WHERE project_id = 'demo' AND external_ref = ?`, ref).Scan(&runID); err != nil {
			t.Fatalf("resolve run id for %s: %v", ref, err)
		}
		if !strings.Contains(note, runID) {
			t.Errorf("note evidence missing run %s (%s): %s", ref, runID, note)
		}
	}
	var runID1 string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM testruns WHERE project_id = 'demo' AND external_ref = 'da-run-1'`).Scan(&runID1); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(note, runID1) {
		t.Errorf("note counts the run that predates the defect: %s", note)
	}

	// THE LAW (audit): the transition's audit row carries the plugin's
	// key identity.
	target := "defect:" + defectID
	waitFor(t, 10*time.Second, "plugin-key audit row", func() bool {
		for _, actor := range e.auditActors(t, "defect.transition", target) {
			if actor == "key:"+e.pluginKeyID {
				return true
			}
		}
		return false
	})
}

func TestDefectAutomationFailResetsAndHumanReopenExempts(t *testing.T) {
	t.Parallel()
	e := bootDefectAutoEnv(t, "")

	e.uploadCase(t, "demo", "hr-run-1", "hist-hr-login", "passed")
	caseID := e.caseIDFor(t, "demo", "hist-hr-login")
	defectID := e.createKnownDefect(t, "demo", caseID)

	// One green, one FAIL (reset), one green: still open (N=2 needs two
	// consecutive).
	e.uploadCase(t, "demo", "hr-run-2", "hist-hr-login", "passed")
	e.uploadCase(t, "demo", "hr-run-3", "hist-hr-login", "failed")
	e.uploadCase(t, "demo", "hr-run-4", "hist-hr-login", "passed")
	time.Sleep(6 * time.Second) // two routing passes
	if s := e.defectState(t, "demo", defectID); s != "known" {
		t.Fatalf("defect resolved without 2 consecutive greens: %s", s)
	}

	// The second consecutive green resolves.
	e.uploadCase(t, "demo", "hr-run-5", "hist-hr-login", "passed")
	waitFor(t, 45*time.Second, "auto-resolve after the reset", func() bool {
		return e.defectState(t, "demo", defectID) == "fixed"
	})

	// A HUMAN re-opens from whatever closed state the sweep reached
	// (fixed, or core's auto-verify already promoted it to verified).
	state := e.defectState(t, "demo", defectID)
	if code, out := e.call(http.MethodPost, "/api/v1/projects/demo/defects/"+defectID+"/transition",
		map[string]any{"to": "known", "note": "human says still broken"}, ""); code != 200 {
		t.Fatalf("human reopen from %s = %d: %v", state, code, out)
	}

	// Greens pile up far past N — the exemption holds.
	for i := 6; i <= 8; i++ {
		e.uploadCase(t, "demo", fmt.Sprintf("hr-run-%d", i), "hist-hr-login", "passed")
	}
	time.Sleep(8 * time.Second) // several routing passes
	if s := e.defectState(t, "demo", defectID); s != "known" {
		t.Fatalf("exempt defect was auto-resolved: %s", s)
	}
}

// TestDefectAutomationCrossProjectScopeIsRespected is the adversarial
// case from the change brief: N green runs in a DIFFERENT project (over
// the same stable test key) must never accumulate toward another
// project's defect. Case ids are project-scoped hashes, but the law
// must be pinned structurally: the plugin only ever consults the event's
// own project.
func TestDefectAutomationCrossProjectScopeIsRespected(t *testing.T) {
	t.Parallel()
	e := bootDefectAutoEnv(t, "")

	// The defect lives in projectA, linked to its own case.
	e.uploadCase(t, "projectA", "xa-run-1", "hist-shared-login", "failed")
	caseA := e.caseIDFor(t, "projectA", "hist-shared-login")
	defectA := e.createKnownDefect(t, "projectA", caseA)

	// projectB runs the SAME stable key green three times (N=2): its
	// events route to the plugin through the same wildcard subscription.
	for i := 1; i <= 3; i++ {
		e.uploadCase(t, "projectB", fmt.Sprintf("xb-run-%d", i), "hist-shared-login", "passed")
	}
	time.Sleep(8 * time.Second)

	if s := e.defectState(t, "projectA", defectA); s != "known" {
		t.Fatalf("projectB greens resolved projectA's defect: %s", s)
	}
	// And projectA's own green pair does resolve it (the rule works in
	// its own project — the test is scoping, not paralysis).
	e.uploadCase(t, "projectA", "xa-run-2", "hist-shared-login", "passed")
	e.uploadCase(t, "projectA", "xa-run-3", "hist-shared-login", "passed")
	waitFor(t, 45*time.Second, "own-project greens resolve", func() bool {
		return e.defectState(t, "projectA", defectA) == "fixed"
	})
}

// TestDefectAutomationIssueClosedResolves pins the issue-closed rule:
// a tracker webhook's defect.updated note (the tracker plane writes it
// for issue states its state_map does not map) drives the plugin to
// resolve the defect, with the note naming tracker + issue + actor.
func TestDefectAutomationIssueClosedResolves(t *testing.T) {
	t.Parallel()
	e := bootDefectAutoEnv(t, `    resolve_on_issue_closed: "true"
`)

	e.uploadCase(t, "demo", "ic-run-1", "hist-ic-login", "failed")
	caseID := e.caseIDFor(t, "demo", "hist-ic-login")
	defectID := e.createKnownDefect(t, "demo", caseID)

	// The tracker plane's webhook lane would write exactly these two
	// rows: the issue link (state updated by the webhook) and the
	// defect.updated note event (defectNote's shape in webhook.go).
	now := time.Now().UnixMilli()
	if _, err := e.dbh.Write.ExecContext(context.Background(), `
		INSERT INTO tracker_issues (id, project_id, tracker, defect_id, issue_key, issue_url, state, created_at, updated_at)
		VALUES (?, 'demo', 'github', ?, '42', 'https://vcs.example/test/42', 'closed', ?, ?)`,
		ids.New(), defectID, now, now); err != nil {
		t.Fatalf("seed issue link: %v", err)
	}
	payload, _ := json.Marshal(map[string]any{
		"defectId": defectID, "change": "tracker", "tracker": "github",
		"note": "tracker github: issue 42 → closed",
	})
	if _, err := e.dbh.Write.ExecContext(context.Background(), `
		INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, 'defect.updated', 'demo', '', 'tracker:github', ?, ?)`,
		ids.NewEvent(), string(payload), now); err != nil {
		t.Fatalf("seed defect.updated event: %v", err)
	}

	waitFor(t, 45*time.Second, "issue-closed auto-resolve", func() bool {
		return e.defectState(t, "demo", defectID) == "fixed"
	})
	note := e.lastDefectNote(t, "demo", defectID)
	for _, want := range []string{
		"auto-resolved by testorama.defect-automation",
		"issue 42 on github closed",
		"actor tracker:github",
	} {
		if !strings.Contains(note, want) {
			t.Errorf("note missing %q: %s", want, note)
		}
	}
}
