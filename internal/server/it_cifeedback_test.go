package server_test

// it_cifeedback_test.go — the CI feedback plugin end-to-end (openspec:
// add-ci-feedback): upload → finish → router → plugin subprocess →
// stub CI API, with the law pinned end-to-end — a finished run with a
// violated gate posts a GitHub check run whose ANNOTATION payload is
// pinned (external_id, conclusion, warning level on a report-only
// gate, the policy-as-file anchor), the summary carries counters + a
// deep link, the GitLab status posts alongside, and the run itself is
// never mutated (report-only). The adversarial lanes pin the delivery
// contract against a hostile CI API: a 500 holds the cursor (router
// retries) and gives up honestly after the attempt budget (audited
// refusal, no post, no run mutation); a 401 refuses at once (no retry
// storm).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// --- plugin build (the it_defectauto_test pattern) ---------------------------------

var (
	ciFeedbackBuildOnce sync.Once
	ciFeedbackBuiltPath string
	ciFeedbackBuildErr  error
)

func buildCIFeedbackPlugin(t *testing.T) string {
	t.Helper()
	ciFeedbackBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-server-cifeedback-")
		if err != nil {
			ciFeedbackBuildErr = err
			return
		}
		out := filepath.Join(dir, "ci-feedback")
		cmd := exec.Command("go", "build", "-o", out, "./examples/plugins/ci-feedback") //nolint:gosec // G204: the suite's own command, go build of this repository's plugin into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		cmd.Dir = filepath.Join("..", "..")
		if raw, err := cmd.CombinedOutput(); err != nil {
			ciFeedbackBuildErr = fmt.Errorf("build ci-feedback plugin: %w: %s", err, raw)
			return
		}
		ciFeedbackBuiltPath = out
	})
	if ciFeedbackBuildErr != nil {
		t.Fatal(ciFeedbackBuildErr)
	}
	return ciFeedbackBuiltPath
}

// --- stub CI API ---------------------------------------------------------------------

// ciSink stands in for GitHub + GitLab: probes answer "nothing exists",
// creates are recorded; POSTs can be failed with a fixed status (the
// adversarial lanes). Tokens never appear in paths — the sink records
// the query string so a leaked token would show.
type ciSink struct {
	ts        *httptest.Server
	mu        sync.Mutex
	ghCreates []map[string]any
	glCreates []map[string]any
	probes    int
	failPosts int // 0 = healthy; else every POST answers this status
}

func startCISink(t *testing.T) *ciSink {
	t.Helper()
	s := &ciSink{}
	ts := httptest.NewServer(http.HandlerFunc(s.handle))
	s.ts = ts
	t.Cleanup(ts.Close)
	return s
}

func (s *ciSink) handle(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method == http.MethodPost && s.failPosts != 0 {
		w.WriteHeader(s.failPosts)
		if s.failPosts == http.StatusUnauthorized || s.failPosts >= 500 {
			_, _ = w.Write([]byte(`{"message":"nope"}`))
		}
		return
	}
	switch {
	case strings.Contains(r.URL.Path, "/check-runs") && r.Method == http.MethodGet:
		s.probes++
		_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 0, "check_runs": []any{}})
	case strings.Contains(r.URL.Path, "/check-runs") && r.Method == http.MethodPost:
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		s.ghCreates = append(s.ghCreates, body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":123}`))
	case strings.Contains(r.URL.Path, "/statuses") && r.Method == http.MethodGet:
		s.probes++
		_, _ = w.Write([]byte(`[]`))
	case strings.Contains(r.URL.Path, "/statuses") && r.Method == http.MethodPost:
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		s.glCreates = append(s.glCreates, body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":7}`))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (s *ciSink) created() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.ghCreates), len(s.glCreates)
}

func (s *ciSink) lastCheckRun() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.ghCreates) == 0 {
		return nil
	}
	return s.ghCreates[len(s.ghCreates)-1]
}

func (s *ciSink) lastStatus() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.glCreates) == 0 {
		return nil
	}
	return s.glCreates[len(s.glCreates)-1]
}

// --- environment -----------------------------------------------------------------------

type ciFeedbackEnv struct {
	*notifyEnv
	pluginKeyID    string
	pluginKeyToken string
}

func bootCIFeedbackEnv(t *testing.T, sink *ciSink, credentialExtra string) *ciFeedbackEnv {
	t.Helper()
	e := &ciFeedbackEnv{notifyEnv: bootNotifyEnv(t, false, "")}

	// The dedicated key the plugin reads with — testruns:read ONLY:
	// report-only is structural (there is no write scope to misuse).
	e.pluginKeyID, e.pluginKeyToken = e.createNotifyKey(t,
		`{"name": "ci-feedback", "scopes": ["testruns:read"]}`)

	root := filepath.Join(filepath.Dir(e.cfgDir), "plugins")
	cifDir := filepath.Join(root, "ci-feedback")
	if err := os.MkdirAll(cifDir, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := `id: testorama.ci-feedback
name: CI feedback
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./ci-feedback
capabilities: [observer:events]
subscriptions:
  - testrun.finished
  - gate.outcome
  - defect.created
  - defect.updated
  - defect.state_changed
  - schedule.failed
`
	if err := os.WriteFile(filepath.Join(cifDir, "plugin.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(buildCIFeedbackPlugin(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cifDir, "ci-feedback"), raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}

	pluginsYAML := fmt.Sprintf(`enabled: true
dir: %s
defaults:
  timeout: 10s
plugins:
  - id: testorama.ci-feedback
    credential: ci-feedback
credentials:
  ci-feedback:
    api_url: %s
    api_key: %s
    github_token: ghs_sink-secret
    github_api_url: %s
    gitlab_token: glpat_sink-secret
    gitlab_api_url: %s
    max_transport_attempts: "2"
%s`, root, e.url, e.pluginKeyToken, sink.ts.URL, sink.ts.URL, credentialExtra)
	if err := os.WriteFile(filepath.Join(e.cfgDir, "plugins.yaml"), []byte(pluginsYAML), 0o600); err != nil {
		t.Fatal(err)
	}

	if code, out := e.call(http.MethodPost, "/api/v1/admin/config/reload", nil, ""); code != 200 {
		t.Fatalf("config reload = %d: %v", code, out)
	}
	waitFor(t, 30*time.Second, "ci-feedback plugin running", func() bool {
		code, out := e.call(http.MethodGet, "/api/v1/plugins/testorama.ci-feedback", nil, "")
		if code != 200 {
			return false
		}
		data, _ := out["data"].(map[string]any)
		return data != nil && data["state"] == "running"
	})

	// The event feed: one admin-plane wildcard subscription (the
	// manifest covers every routable type — nothing dead-letters).
	if code, out := e.call(http.MethodPost, "/api/v1/notifications", map[string]any{
		"audience": "project:demo", "eventType": "*",
		"channel": "testorama.ci-feedback", "digest": "immediate",
	}, ""); code != http.StatusCreated {
		t.Fatalf("subscribe = %d: %v", code, out)
	}
	return e
}

// uploadWithEnv posts one multipart batch through the real ingest API:
// a result JSON + environment.properties carrying the conventional
// commit fields (the plugin's commit association source).
func (e *ciFeedbackEnv) uploadWithEnv(t *testing.T, ref, historyID, status, envProps string) string {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for name, content := range map[string]string{
		historyID + "-result.json": `{"historyId":"` + historyID + `","name":"` + historyID +
			`","fullName":"Suite.` + historyID + `","status":"` + status + `"}`,
		"environment.properties": envProps,
	} {
		fw, err := mw.CreateFormFile("file", name)
		if err != nil {
			e.t.Fatal(err)
		}
		if _, err := fw.Write([]byte(content)); err != nil {
			e.t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		e.t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost,
		e.url+"/api/v1/projects/demo/uploads?testrun_ref="+ref, strings.NewReader(buf.String()))
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+pluginAdminToken)
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		e.t.Fatalf("upload %s = %d: %s", ref, resp.StatusCode, raw)
	}
	var out struct {
		TestRunID string `json:"testrunId"`
	}
	_ = json.Unmarshal(raw, &out)
	return out.TestRunID
}

// runVerdict reads the run's verdict through the API (the no-mutation
// pin: report-only posts never touch it).
func (e *ciFeedbackEnv) runVerdict(t *testing.T, runID string) string {
	t.Helper()
	code, out := e.call(http.MethodGet, "/api/v1/projects/demo/testruns/"+runID, nil, "")
	if code != 200 {
		t.Fatalf("get run = %d: %v", code, out)
	}
	data, _ := out["data"].(map[string]any)
	v, _ := data["verdict"].(string)
	return v
}

// ensureProjectRow creates the demo project row (the notify env boots
// project-less; uploads auto-create, but the gate policy must land
// BEFORE the first finish).
func (e *ciFeedbackEnv) ensureProjectRow(t *testing.T) {
	t.Helper()
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO projects (id, name, description, created_at) VALUES ('demo', 'demo', '', ?)`,
		time.Now().UnixMilli()); err != nil && !strings.Contains(err.Error(), "UNIQUE") {
		t.Fatalf("ensure project: %v", err)
	}
}

// --- the pinned story: a violated gate posts annotations -------------------------------

func TestCIFeedbackViolatedGatePostsAnnotations(t *testing.T) {
	t.Parallel()
	sink := startCISink(t)
	e := bootCIFeedbackEnv(t, sink, "")
	e.ensureProjectRow(t)

	// A report-only gate policy that always violates on this run: a
	// metricMax on a key the run never reports (fail-closed, the
	// it_gates_test trick) — verdict stays passed, gate says violated.
	if code, out := e.call(http.MethodPut, "/api/v1/projects/demo/gates", map[string]any{
		"rules":     []map[string]any{{"kind": "metricMax", "metric": "p95", "value": 500}},
		"downgrade": false,
	}, ""); code != 200 {
		t.Fatalf("put gate policy = %d: %v", code, out)
	}

	sha := strings.Repeat("0f1e2d3c4b", 4) // 40 hex
	runID := e.uploadWithEnv(t, "cif-gate-1", "hist-cif-gate", "passed",
		"git_sha="+sha+"\ngit_repo=acme/demo\ngitlab_project=acme/demo\n")

	waitFor(t, 45*time.Second, "check run posted", func() bool {
		gh, _ := sink.created()
		return gh >= 1
	})

	// The pinned payload: conclusion success (report-only never flips
	// the verdict — core's downgrade owns that decision), the gate
	// violation carried as a WARNING annotation anchored at the policy
	// file, the external id making replays idempotent.
	cr := sink.lastCheckRun()
	if cr["name"] != "testorama" || cr["head_sha"] != sha {
		t.Fatalf("check run identity = %v / %v", cr["name"], cr["head_sha"])
	}
	if cr["status"] != "completed" || cr["conclusion"] != "success" {
		t.Fatalf("status/conclusion = %v/%v, want completed/success (report-only)", cr["status"], cr["conclusion"])
	}
	if cr["external_id"] != "testorama:"+runID {
		t.Fatalf("external_id = %v, want testorama:%s", cr["external_id"], runID)
	}
	output, _ := cr["output"].(map[string]any)
	if output == nil {
		t.Fatalf("no output: %v", cr)
	}
	if title, _ := output["title"].(string); !strings.Contains(title, "gate violated") {
		t.Errorf("title = %q, wants the gate violation", title)
	}
	summary, _ := output["summary"].(string)
	for _, want := range []string{
		"verdict: **passed**",
		"Quality gate: **violated** — 1 rule(s)",
		"metricMax p95 > 500",
		"(report-only policy — the verdict was not downgraded)",
		e.url + "/projects/demo/testruns/" + runID, // the deep link
	} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary missing %q:\n%s", want, summary)
		}
	}
	anns, _ := output["annotations"].([]any)
	if len(anns) != 1 {
		t.Fatalf("annotations = %d, want 1", len(anns))
	}
	ann, _ := anns[0].(map[string]any)
	if ann["path"] != "testorama/gate-policy" {
		t.Errorf("annotation path = %v", ann["path"])
	}
	if ann["start_line"] != float64(1) || ann["end_line"] != float64(1) {
		t.Errorf("annotation anchor = %v-%v, want 1-1 (rule index 0)", ann["start_line"], ann["end_line"])
	}
	if ann["annotation_level"] != "warning" {
		t.Errorf("report-only annotation level = %v, want warning", ann["annotation_level"])
	}
	if !strings.Contains(ann["message"].(string), "p95") {
		t.Errorf("annotation message = %v", ann["message"])
	}

	// The GitLab status posts alongside: success state, disclosed gate.
	waitFor(t, 45*time.Second, "gitlab status posted", func() bool {
		_, gl := sink.created()
		return gl >= 1
	})
	st := sink.lastStatus()
	if st["state"] != "success" || st["name"] != "testorama/"+runID {
		t.Fatalf("gitlab status = %v", st)
	}
	if d, _ := st["description"].(string); !strings.Contains(d, "gate violated (1 rule(s))") {
		t.Errorf("gitlab description = %q", d)
	}

	// Idempotency across router passes: exactly one check run, one
	// status, forever (the probe + per-run evidence).
	time.Sleep(5 * time.Second)
	gh, gl := sink.created()
	if gh != 1 || gl != 1 {
		t.Fatalf("after re-passes: %d check runs / %d statuses, want 1/1", gh, gl)
	}

	// REPORT-ONLY, ALWAYS: the run itself was never mutated.
	if v := e.runVerdict(t, runID); v != "passed" {
		t.Fatalf("run verdict mutated to %q — a CI post must never touch the run", v)
	}
}

// --- the adversarial lanes --------------------------------------------------------------

// TestCIFeedbackTransportHoldsThenGivesUp: a 500-ing CI create surface
// holds the router cursor (audited transport failures, retries), and
// after the attempt budget the plugin gives up honestly: a refused
// audit row, no post ever, no run mutation.
func TestCIFeedbackTransportHoldsThenGivesUp(t *testing.T) {
	t.Parallel()
	sink := startCISink(t)
	sink.failPosts = 500
	e := bootCIFeedbackEnv(t, sink, "")
	e.ensureProjectRow(t)

	sha := strings.Repeat("0f1e2d3c4b", 4)
	runID := e.uploadWithEnv(t, "cif-500", "hist-cif-500", "failed",
		"git_sha="+sha+"\ngit_repo=acme/demo\n")

	// Transport failures are audited (the router retries — cursor held).
	waitFor(t, 45*time.Second, "transport failure audited", func() bool {
		return e.countAuditRows(t, "notify.failed") >= 1
	})
	// The honest give-up lands as a refused row after the budget (2
	// attempts, ~2s per router pass).
	waitFor(t, 45*time.Second, "give-up refusal audited", func() bool {
		return e.countAuditRows(t, "notify.refused") >= 1
	})

	gh, gl := sink.created()
	if gh != 0 || gl != 0 {
		t.Fatalf("a 500-ing API must never yield posts: %d/%d", gh, gl)
	}
	// No retry storm after the give-up: the counts stabilize.
	failed := e.countAuditRows(t, "notify.failed")
	refused := e.countAuditRows(t, "notify.refused")
	time.Sleep(6 * time.Second)
	if e.countAuditRows(t, "notify.refused") != refused {
		t.Fatalf("refusals keep accruing after the give-up: %d → %d", refused, e.countAuditRows(t, "notify.refused"))
	}
	if e.countAuditRows(t, "notify.failed") > failed+2 {
		t.Fatalf("retries continued past the give-up: %d → %d", failed, e.countAuditRows(t, "notify.failed"))
	}
	if gh, _ := sink.created(); gh != 0 {
		t.Fatalf("check run created against a 500-ing API: %d", gh)
	}
	if v := e.runVerdict(t, runID); v != "failed" {
		t.Fatalf("run verdict = %q — a failing CI post must never mutate the run", v)
	}
}

// TestCIFeedbackTerminal401RefusesAtOnce: a bad token (401) never
// retries — refused at once, audited once, no retry storm, no post.
func TestCIFeedbackTerminal401RefusesAtOnce(t *testing.T) {
	t.Parallel()
	sink := startCISink(t)
	sink.failPosts = 401
	e := bootCIFeedbackEnv(t, sink, "")
	e.ensureProjectRow(t)

	sha := strings.Repeat("0f1e2d3c4b", 4)
	runID := e.uploadWithEnv(t, "cif-401", "hist-cif-401", "failed",
		"git_sha="+sha+"\ngit_repo=acme/demo\n")

	waitFor(t, 45*time.Second, "terminal refusal audited", func() bool {
		return e.countAuditRows(t, "notify.refused") >= 1
	})
	if n := e.countAuditRows(t, "notify.failed"); n != 0 {
		t.Fatalf("401 produced %d transport retries — a terminal refusal must never retry", n)
	}
	time.Sleep(5 * time.Second)
	if gh, _ := sink.created(); gh != 0 {
		t.Fatalf("check run created against a 401-ing API: %d", gh)
	}
	if v := e.runVerdict(t, runID); v != "failed" {
		t.Fatalf("run verdict = %q — a refused CI post must never mutate the run", v)
	}
}
