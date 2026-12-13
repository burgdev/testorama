// Integration tests for the tracker surface (openspec
// add-tracker-integrations): config layering (locked file layer, 409s,
// secret refusal), the failure→defect→issue round-trip against a stub
// tracker (create with marker+templates, link-back, webhook IN with
// signature verify + replay refusal), scope enforcement (tracker:read /
// tracker:write), and queue visibility on tracker outages.
package server_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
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
	"github.com/burgdev/testorama/internal/testutil/wait"
	"github.com/burgdev/testorama/internal/triage"
)

// --- harness -----------------------------------------------------------------------

// stubGitHub is the e2e stand-in tracker (GitHub Issues shaped).
type stubGitHub struct {
	mu       sync.Mutex
	creates  []map[string]any
	comments map[string][]string
	states   map[string]string
	auth     []string
	num      int
	failAll  bool
}

func newStubGitHub() *stubGitHub {
	return &stubGitHub{comments: map[string][]string{}, states: map[string]string{}, num: 100}
}

func (g *stubGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.failAll {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"message":"stub outage"}`))
		return
	}
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	switch {
	case r.Method == "POST" && r.URL.Path == "/repos/acme/app/issues":
		g.auth = append(g.auth, r.Header.Get("Authorization"))
		g.creates = append(g.creates, body)
		g.num++
		_ = json.NewEncoder(w).Encode(map[string]any{"number": g.num,
			"html_url": fmt.Sprintf("https://stub.example/acme/app/issues/%d", g.num)})
	case r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/comments"):
		key := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/repos/acme/app/issues/"), "/comments")
		g.comments[key] = append(g.comments[key], fmt.Sprint(body["body"]))
		w.WriteHeader(http.StatusCreated)
	case r.Method == "PATCH" && strings.HasPrefix(r.URL.Path, "/repos/acme/app/issues/"):
		key := strings.TrimPrefix(r.URL.Path, "/repos/acme/app/issues/")
		g.states[key] = fmt.Sprint(body["state"])
		_ = json.NewEncoder(w).Encode(map[string]any{"number": key, "state": body["state"]})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

const whSigningKey = "whsec_e2e"

func signedBody(t *testing.T, payload map[string]any) ([]byte, string) {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte(whSigningKey))
	mac.Write(raw)
	return raw, "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// trackerEnv is a full server with fast triage + tracker loops and an
// optional config dir (trackers.yaml locked layer).
type trackerEnv struct {
	ts     *httptest.Server
	dbh    *db.DB
	client *http.Client
	dir    string
	cancel context.CancelFunc
}

func newTrackerEnv(t *testing.T, cfgOpts func(*config.Config), configDir string) *trackerEnv {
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
		ConfigDir:          configDir,
		// fix-b4-musts B4-02: the egress guard is always on — these
		// tests dial httptest stubs at loopback, the operator-allowlist
		// arm exactly like an on-prem Jira target.
		Trackers: config.Trackers{AllowPrivateHosts: []string{"127.0.0.1"}},
		Limits: config.Limits{
			MaxBodyBytes:      100 << 20,
			MaxFileBytes:      50 << 20,
			MaxMultipartParts: 20000,
			ZipBombFactor:     10,
		},
	}
	if cfgOpts != nil {
		cfgOpts(cfg)
	}
	settings := triage.DefaultSettings()
	settings.PollInterval = 40 * time.Millisecond
	settings.SweepInterval = 80 * time.Millisecond
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	runCtx, cancel := context.WithCancel(context.Background())
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{
		Triage:       &settings,
		TriageCtx:    runCtx,
		TrackerCtx:   runCtx,
		TrackerPoll:  20 * time.Millisecond,
		IPRatePerMin: -1,
	})
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	t.Cleanup(cancel) // LIFO: stop loops before pools close
	return &trackerEnv{ts: ts, dbh: d, client: ts.Client(), dir: configDir, cancel: cancel}
}

func (e *trackerEnv) req(t *testing.T, method, path string, body any, hdr map[string]string) (int, map[string]any) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.ts.URL+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var out map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return resp.StatusCode, out
}

func (e *trackerEnv) get(t *testing.T, path string) (int, map[string]any) {
	return e.req(t, http.MethodGet, path, nil, nil)
}

func (e *trackerEnv) post(t *testing.T, path string, body any) (int, map[string]any) {
	return e.req(t, http.MethodPost, path, body, nil)
}

// writeTrackersYAML drops a locked layer into the env's config dir.
func (e *trackerEnv) writeTrackersYAML(t *testing.T, yaml string) {
	t.Helper()
	if e.dir == "" {
		t.Fatal("env has no config dir")
	}
	if err := os.WriteFile(filepath.Join(e.dir, "trackers.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
}

// seedDefect uploads a failing result, waits for the suggestion, confirms
// it (defect lands in state known — the default create_on), and returns
// the defect id.
func (e *trackerEnv) seedDefect(t *testing.T) string {
	t.Helper()
	result := failedResult("e1000000-0000-0000-0000-000000000001", "tr-checkout",
		"ShopTests.guest can check out", msgDeclined, traceDeclined(42))
	raw, _ := json.Marshal(result)
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/proj/uploads", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Testrun-Ref", mstr(t, result, "uuid"))
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("upload: %d", resp.StatusCode)
	}
	var suggID string
	eventually(t, "fingerprint suggestion", func() bool {
		code, qb := e.get(t, "/api/v1/projects/proj/triage/queue?state=open")
		if code != 200 {
			return false
		}
		items, ok := qb["data"].([]any) // nil slice marshals as null until one lands
		if !ok {
			return false
		}
		for _, s := range items {
			m := s.(map[string]any)
			if strings.Contains(mstr(t, m, "sampleMessage"), "CARD_DECLINED") {
				suggID = mstr(t, m, "id")
				return true
			}
		}
		return false
	})
	code, body := e.post(t, "/api/v1/projects/proj/triage/queue/"+suggID+"/confirm",
		map[string]any{"category": "product"})
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, body)
	}
	out := body["data"].(map[string]any)
	return mstr(t, out, "defectId")
}

// defectState polls the defect's state through the API.
func (e *trackerEnv) defectState(t *testing.T, id string) string {
	t.Helper()
	code, body := e.get(t, "/api/v1/projects/proj/defects/"+id)
	if code != 200 {
		return ""
	}
	return mstr(t, body["data"].(map[string]any)["defect"].(map[string]any), "state")
}

// webhook posts a signed GitHub-shaped webhook.
func (e *trackerEnv) webhook(t *testing.T, tracker, delivery string, payload map[string]any, sigOverride string) (int, map[string]any) {
	t.Helper()
	raw, sig := signedBody(t, payload)
	if sigOverride != "" {
		sig = sigOverride
	}
	req, err := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/trackers/"+tracker+"/webhook",
		bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Delivery", delivery)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	rawBody, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(rawBody, &out)
	return resp.StatusCode, out
}

// putAPITracker installs an API-managed github tracker bound to the stub.
func putAPITracker(t *testing.T, e *trackerEnv, stubURL string) {
	t.Helper()
	code, body := e.req(t, http.MethodPut, "/api/v1/config/trackers", map[string]any{
		"trackers": []map[string]any{{
			"name": "gh-api", "type": "github", "base_url": stubURL, "repo": "acme/app",
			"issue_title":  "[{defect.category}] {defect.title}",
			"rate_per_min": 6000, "timeout_ms": 2000,
		}},
	}, nil)
	if code != 200 {
		t.Fatalf("put trackers: %d %v", code, body)
	}
}

// --- config plane -------------------------------------------------------------------

// TestTrackerConfigLayeringE2E: locked file layer wins, PUT/DELETE of
// locked names refuse 409, secret fields refuse 400, listings redact.
func TestTrackerConfigLayeringE2E(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	e := newTrackerEnv(t, nil, dir)
	e.writeTrackersYAML(t, `
- name: locked-gh
  type: github
  repo: acme/app
  token: ghp_topsecret
  webhook_secret: `+whSigningKey+`
  issue_title: "[{defect.category}] {defect.title} (locked)"
`)

	// Locked layer lists with origin/locked + has-flags; the token value
	// never appears anywhere in the payload.
	code, body := e.get(t, "/api/v1/config/trackers")
	if code != 200 {
		t.Fatalf("list: %d %v", code, body)
	}
	d := dataMap(t, body)
	raw, _ := json.Marshal(d)
	if strings.Contains(string(raw), "ghp_topsecret") {
		t.Fatalf("secret leaked in listing: %s", raw)
	}
	list := d["trackers"].([]any)
	if len(list) != 1 {
		t.Fatalf("want locked layer listed, got %v", list)
	}
	locked := list[0].(map[string]any)
	if locked["origin"] != "file" || locked["locked"] != true {
		t.Fatalf("locked view: %v", locked)
	}
	if locked["has_token"] != true || locked["has_webhook_secret"] != true {
		t.Fatalf("has-flags: %v", locked)
	}

	// PUT naming the locked tracker → 409.
	code, body = e.req(t, http.MethodPut, "/api/v1/config/trackers", map[string]any{
		"trackers": []map[string]any{{"name": "locked-gh", "type": "github", "repo": "x/y"}},
	}, nil)
	if code != 409 {
		t.Fatalf("locked PUT: %d %v", code, body)
	}
	// DELETE of the locked name → 409.
	code, _ = e.req(t, http.MethodDelete, "/api/v1/config/trackers/locked-gh", nil, nil)
	if code != 409 {
		t.Fatalf("locked DELETE: %d", code)
	}
	// Secret fields are refused outright (never accepted via API).
	for _, secret := range []string{"token", "webhook_secret"} {
		code, body = e.req(t, http.MethodPut, "/api/v1/config/trackers", map[string]any{
			"trackers": []map[string]any{{"name": "nope", "type": "github", "repo": "x/y",
				secret: "s3cret"}},
		}, nil)
		if code != 400 {
			t.Fatalf("secret %s should refuse 400, got %d %v", secret, code, body)
		}
	}
	// Valid API row + both layers merged (file wins on name clash).
	stub := httptest.NewServer(newStubGitHub())
	t.Cleanup(stub.Close)
	code, body = e.req(t, http.MethodPut, "/api/v1/config/trackers", map[string]any{
		"trackers": []map[string]any{{"name": "gh-api", "type": "github",
			"base_url": stub.URL, "repo": "acme/app"}},
	}, nil)
	if code != 200 {
		t.Fatalf("api put: %d %v", code, body)
	}
	list = dataMap(t, body)["trackers"].([]any)
	if len(list) != 2 {
		t.Fatalf("merged layers: %v", list)
	}
	// API row deletes fine; the locked one still refuses.
	code, _ = e.req(t, http.MethodDelete, "/api/v1/config/trackers/gh-api", nil, nil)
	if code != 200 {
		t.Fatalf("api delete: %d", code)
	}
	// Preview: the locked tracker's template renders against a defect.
	defectID := e.seedDefect(t)
	code, body = e.post(t, "/api/v1/config/trackers/preview",
		map[string]any{"name": "locked-gh", "defect_id": defectID})
	if code != 200 {
		t.Fatalf("preview: %d %v", code, body)
	}
	pv := dataMap(t, body)
	if !strings.Contains(mstr(t, pv, "title"), "(locked)") ||
		!strings.Contains(mstr(t, pv, "body"), triage.MarkerPrefix+defectID) {
		t.Fatalf("preview render: %v", pv)
	}
}

// --- round-trip ---------------------------------------------------------------------

// TestDefectTrackerRoundTripE2E: failure → suggestion → confirm (defect
// known) → issue created on the stub with marker + templates → link-back
// visible → webhook comment notes the defect → webhook close fixes it →
// replays refuse. All through the API against a real (stub) tracker.
func TestDefectTrackerRoundTripE2E(t *testing.T) {
	t.Parallel()
	stub := newStubGitHub()
	stubTS := httptest.NewServer(stub)
	t.Cleanup(stubTS.Close)

	dir := t.TempDir()
	e := newTrackerEnv(t, nil, dir)
	e.writeTrackersYAML(t, `
- name: locked-gh
  type: github
  base_url: `+stubTS.URL+`
  repo: acme/app
  token: ghp_topsecret
  webhook_secret: `+whSigningKey+`
  issue_title: "[{defect.category}] {defect.title}"
`)

	defectID := e.seedDefect(t) // confirm → known → create fires

	// The tailer+worker file the issue: marker + rendered title + token
	// auth; the link-back appears on the defect's issues endpoint.
	var issueKey, issueURL string
	eventually(t, "issue filed + link-back visible", func() bool {
		code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/issues")
		if code != 200 {
			return false
		}
		issues := dataMap(t, body)["issues"].([]any)
		if len(issues) == 0 {
			return false
		}
		m := issues[0].(map[string]any)
		// The merged chip view (add-defect-issues): tracker-filed rows carry
		// source=tracker and the issue key rides issueRef.
		issueKey = mstr(t, m, "issueRef")
		issueURL = mstr(t, m, "url")
		return m["tracker"] == "locked-gh" && m["source"] == "tracker" && strings.Contains(issueURL, "stub.example")
	})
	stub.mu.Lock()
	if len(stub.creates) != 1 {
		stub.mu.Unlock()
		t.Fatalf("stub creates: %v", stub.creates)
	}
	create := stub.creates[0]
	stub.mu.Unlock()
	if !strings.HasPrefix(fmt.Sprint(create["title"]), "[product]") {
		t.Fatalf("title template not rendered: %v", create["title"])
	}
	if !strings.Contains(fmt.Sprint(create["body"]), triage.MarkerPrefix+defectID+" -->") {
		t.Fatalf("marker missing: %v", create["body"])
	}
	stub.mu.Lock()
	auth := stub.auth[0]
	stub.mu.Unlock()
	if auth != "Bearer ghp_topsecret" {
		t.Fatalf("file-layer token not used: %q", auth)
	}
	// Exactly one issue (create is idempotent under worker replays).
	eventually(t, "queue settles", func() bool {
		code, body := e.get(t, "/api/v1/projects/proj/trackers/locked-gh/jobs?state=done")
		return code == 200 && len(dataMap(t, body)["jobs"].([]any)) >= 1
	})

	// Webhook IN: comment → defect note (triage row).
	payload := map[string]any{
		"action":  "created",
		"issue":   map[string]any{"number": 101, "state": "open"},
		"comment": map[string]any{"body": "repro on staging"},
	}
	code, body := e.webhook(t, "locked-gh", "del-1", payload, "")
	if code != 200 || dataMap(t, body)["applied"] != true {
		t.Fatalf("comment webhook: %d %v", code, body)
	}
	noteCount := func() int {
		rows, err := e.dbh.Read.Query(
			`SELECT COUNT(*) FROM triage WHERE defect_id = ? AND actor = 'tracker:locked-gh'`, defectID)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var n int
		_ = rows.Next()
		_ = rows.Scan(&n)
		if err := rows.Err(); err != nil {
			t.Fatalf("triage notes: %v", err)
		}
		return n
	}
	if noteCount() != 1 {
		t.Fatalf("want 1 tracker note, got %d", noteCount())
	}

	// Replay the same delivery: 200 duplicate, nothing applied.
	code, body = e.webhook(t, "locked-gh", "del-1", payload, "")
	if code != 200 || dataMap(t, body)["duplicate"] != true {
		t.Fatalf("replay: %d %v", code, body)
	}
	if noteCount() != 1 {
		t.Fatalf("replay doubled notes: %d", noteCount())
	}

	// Webhook IN: issue closed → defect fixed (default state map).
	code, body = e.webhook(t, "locked-gh", "del-2", map[string]any{
		"action": "closed", "issue": map[string]any{"number": 101, "state": "closed"},
	}, "")
	if code != 200 || dataMap(t, body)["applied"] != true {
		t.Fatalf("close webhook: %d %v", code, body)
	}
	eventually(t, "defect fixed via state map", func() bool {
		return e.defectState(t, defectID) == "fixed"
	})
	// Replay the close: still fixed.
	e.webhook(t, "locked-gh", "del-2", map[string]any{
		"action": "closed", "issue": map[string]any{"number": 101, "state": "closed"},
	}, "")
	if s := e.defectState(t, defectID); s != "fixed" {
		t.Fatalf("replay moved defect: %s", s)
	}

	// Bad signature → 401; unknown tracker → 404.
	code, _ = e.webhook(t, "locked-gh", "del-3", payload, "sha256="+"0bad0bad")
	if code != 401 {
		t.Fatalf("bad signature: %d", code)
	}
	code, _ = e.webhook(t, "nope", "del-4", payload, "")
	if code != 404 {
		t.Fatalf("unknown tracker: %d", code)
	}

	// Defect transition (fixed → known) comments the reopened issue OUT.
	if code, tb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "known", "note": "back"}); code != 200 {
		t.Fatalf("reopen: %d %v", code, tb)
	}
	eventually(t, "reopen comment on issue", func() bool {
		stub.mu.Lock()
		defer stub.mu.Unlock()
		return len(stub.comments[issueKey]) == 1 &&
			strings.Contains(stub.comments[issueKey][0], "known")
	})

	// Manual create endpoint on a second (API-managed) tracker: sync —
	// the composer's file-now lane (add-defect-issues; the old 202
	// queue lane lives on only for the tailer's create-on transition).
	putAPITracker(t, e, stubTS.URL)
	code, body = e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/issues/create",
		map[string]any{"tracker": "gh-api"})
	if code != 201 {
		t.Fatalf("manual create: %d %v", code, body)
	}
	acc := dataMap(t, body)
	if mstr(t, acc, "tracker") != "gh-api" || mstr(t, acc, "key") == "" {
		t.Fatalf("created body: %v", acc)
	}
	// The created issue is linked immediately (sync, not job status) —
	// chip row + the locked-gh auto link = 2, URL-deduped.
	code, ib := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/issues")
	if code != 200 || len(dataMap(t, ib)["issues"].([]any)) != 2 {
		t.Fatalf("issues after sync create: %d %v", code, ib)
	}
}

// TestTrackerOutageNeverBreaksTriageE2E: a 502-ing tracker fails jobs
// visibly; triage mutations keep working throughout; recovery completes
// the create job without depending on real-clock retry backoff.
func TestTrackerOutageNeverBreaksTriageE2E(t *testing.T) {
	t.Parallel()
	stub := newStubGitHub()
	stubTS := httptest.NewServer(stub)
	t.Cleanup(stubTS.Close)

	e := newTrackerEnv(t, nil, "")
	putAPITracker(t, e, stubTS.URL)

	// Arm the outage BEFORE seedDefect: POST .../confirm commits
	// defect.created (state=known) to event_outbox before returning HTTP
	// 200, so arming failAll after seedDefect raced the 20ms tracker plane
	// under load (job finished state=done before failAll flipped -> empty
	// jobs?state=failed forever).
	stub.mu.Lock()
	stub.failAll = true
	stub.mu.Unlock()

	defectID := e.seedDefect(t) // confirm → known → create_issue enqueued

	// Quiet measurement (2026-12-13, TrackerPoll 20ms): 31ms quiet, 71ms
	// under GOMAXPROCS=1 + 32 busy goroutines. Quiet=100ms x Multiple=200
	// keeps the existing 20s ceiling unchanged while logging margin (L3).
	wait.For(t, wait.Bound{
		What:     "create_issue job failed visibly with HTTP 502",
		Quiet:    100 * time.Millisecond,
		Multiple: 200,
		Every:    30 * time.Millisecond,
	}, func() bool {
		code, body := e.get(t, "/api/v1/projects/proj/trackers/gh-api/jobs")
		if code != 200 {
			return false
		}
		for _, raw := range dataMap(t, body)["jobs"].([]any) {
			j := raw.(map[string]any)
			if mstr(t, j, "op") != "create_issue" {
				continue
			}
			switch mstr(t, j, "state") {
			case "done":
				t.Fatalf("create_issue succeeded while outage was armed: %v", j)
			case "failed":
				return strings.Contains(mstr(t, j, "lastError"), "HTTP 502")
			}
		}
		return false
	})

	// Triage is fully functional while the tracker is down.
	code, tb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "fixed"})
	if code != 200 || mstr(t, tb["data"].(map[string]any), "state") != "fixed" {
		t.Fatalf("triage must not be blocked: %d %v", code, tb)
	}

	// Recovery: lift the outage and explicitly open the failed job's
	// retry-backoff window inside the poll (same house pattern as
	// plane_test.go TestPlaneTransientErrorsRetry and
	// TestTriageMuteExpiryAutoLifts) so neither load-burned exponential
	// backoff (up to 30s > 20s), exhausted maxAttempts=8, nor an in-flight
	// running 502 finishing right after failAll=false can starve recovery.
	// Quiet measurement: 31ms quiet, 71ms under GOMAXPROCS=1 + 32 spinners;
	// Quiet=100ms x Multiple=200 keeps the 20s ceiling unchanged (L3).
	stub.mu.Lock()
	stub.failAll = false
	stub.mu.Unlock()
	wait.For(t, wait.Bound{
		What:     "recovered create_issue links the issue",
		Quiet:    100 * time.Millisecond,
		Multiple: 200,
		Every:    30 * time.Millisecond,
	}, func() bool {
		code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/issues")
		if code == 200 && len(dataMap(t, body)["issues"].([]any)) == 1 {
			return true
		}
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
			`UPDATE tracker_jobs SET updated_at = 0, attempts = 1
			 WHERE defect_id = ? AND tracker = 'gh-api' AND op = 'create_issue'
			   AND state = 'failed' AND updated_at > 0`), defectID); err != nil {
			t.Fatalf("open tracker retry backoff window: %v", err)
		}
		return false
	})
}

// TestTrackerWebhookFloodGuardE2E: the public mount admits a burst per
// source IP (default 60/min), 429s the flood beyond it (Retry-After set,
// rate-limited envelope), and accepts deliveries again once capacity
// refills — the HMAC is the auth, this is the flood control the shared
// pre-auth limiter cannot give a public route.
func TestTrackerWebhookFloodGuardE2E(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	e := newTrackerEnv(t, nil, dir)
	e.writeTrackersYAML(t, `
- name: locked-gh
  type: github
  repo: acme/app
  webhook_secret: `+whSigningKey+"\n")

	// Unmapped-issue close payloads: 200 applied=false, no side effects —
	// cheap, legal deliveries for the flood.
	payload := func(i int) map[string]any {
		return map[string]any{
			"action": "closed",
			"issue":  map[string]any{"number": 900 + i, "state": "closed", "body": "not ours"},
		}
	}
	// Pre-sign all wave payloads on the test goroutine, then fire a
	// barrier-aligned concurrent wave so the in-memory token bucket (burst 60)
	// drains ahead of SQLite even under heavy -race contention. Workers never
	// call t.Fatal; all assertions run on the test goroutine after done.Wait().
	const waveSize = 80
	type signedWebhook struct {
		delivery string
		raw      []byte
		sig      string
	}
	wave := make([]signedWebhook, waveSize)
	for i := range wave {
		raw, sig := signedBody(t, payload(i))
		wave[i] = signedWebhook{
			delivery: fmt.Sprintf("flood-%d", i),
			raw:      raw,
			sig:      sig,
		}
	}
	type waveResult struct {
		code       int
		retryAfter string
		body       map[string]any
		err        error
	}
	results := make([]waveResult, waveSize)
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	ready.Add(waveSize)
	done.Add(waveSize)
	for i := 0; i < waveSize; i++ {
		go func(i int) {
			defer done.Done()
			w := wave[i]
			req, err := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/trackers/locked-gh/webhook",
				bytes.NewReader(w.raw))
			if err != nil {
				ready.Done()
				results[i].err = err
				return
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Hub-Signature-256", w.sig)
			req.Header.Set("X-GitHub-Delivery", w.delivery)
			ready.Done()
			<-start
			resp, err := e.client.Do(req)
			if err != nil {
				results[i].err = err
				return
			}
			rawBody, readErr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if readErr != nil {
				results[i].err = readErr
				return
			}
			var out map[string]any
			_ = json.Unmarshal(rawBody, &out)
			results[i] = waveResult{
				code:       resp.StatusCode,
				retryAfter: resp.Header.Get("Retry-After"),
				body:       out,
			}
		}(i)
	}
	ready.Wait()
	close(start)
	done.Wait()

	ok, limited := 0, 0
	for i, r := range results {
		if r.err != nil {
			t.Fatalf("flood hit %d transport error: %v", i, r.err)
		}
		switch r.code {
		case 200:
			ok++
		case 429:
			limited++
			if mstr(t, r.body, "error") != "rate-limited" {
				t.Fatalf("429 envelope: %v", r.body)
			}
			if r.retryAfter == "" {
				t.Fatalf("429 hit %d missing Retry-After header", i)
			}
		default:
			t.Fatalf("flood hit %d: unexpected %d %v", i, r.code, r.body)
		}
	}
	if ok < 50 {
		t.Fatalf("burst must be admitted, got %d x 200", ok)
	}
	if limited < 5 {
		t.Fatalf("flood beyond the burst must 429, got %d", limited)
	}
	// Capacity refills: poll unique delivery ids until a token refills and a
	// legit delivery lands again (429s are shed before dedupe and preserve
	// fractional refill in ipLimiter.Allow).
	// quiet box (non-race and -race): 1.1s (60/min = 1 token/s; TestTrackerWebhookFloodGuardE2E, 2026-12-12);
	// 20x (22s) covers a 20-hog saturated -race run.
	attempt := 0
	wait.For(t, wait.Bound{
		What:     "webhook flood bucket refills and admits a fresh delivery",
		Quiet:    1100 * time.Millisecond,
		Multiple: 20,
		Every:    100 * time.Millisecond,
	}, func() bool {
		attempt++
		code, body := e.webhook(t, "locked-gh", fmt.Sprintf("flood-after-%d", attempt), payload(99+attempt), "")
		if code == http.StatusTooManyRequests {
			return false
		}
		if code != http.StatusOK || dataMap(t, body)["duplicate"] == true {
			t.Fatalf("post-backoff delivery %d: %d %v", attempt, code, body)
		}
		return true
	})
}

// --- scopes --------------------------------------------------------------------------

// TestTrackerScopeEnforcementE2E: tracker:read rides read:* (viewer);
// the defs/jobs write surface needs tracker:write; the defect-issue
// plane rides defects:read/write (add-defect-issues); the config
// surface needs config scopes; the webhook mount needs no key at all.
func TestTrackerScopeEnforcementE2E(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	e := newTrackerEnv(t, func(c *config.Config) {
		c.AuthMode = config.AuthKeys
		c.AdminToken = adminToken
		c.KeyPepper = "tracker-pepper"
	}, dir)
	e.writeTrackersYAML(t, `
- name: locked-gh
  type: github
  repo: acme/app
  webhook_secret: `+whSigningKey+`
`)

	mint := func(name string, scopes ...string) string {
		body, _ := json.Marshal(map[string]any{"name": name, "projects": []string{"proj"}, "scopes": scopes})
		req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/admin/keys", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out map[string]any
		_ = json.Unmarshal(mustRead(t, resp.Body), &out)
		return mstr(t, out, "token")
	}
	viewer := mint("viewer", "read:*")
	writer := mint("writer", "tracker:write")
	configless := mint("configless", "tracker:read", "tracker:write")

	call := func(method, path, token string, body any) int {
		rd, _ := json.Marshal(body)
		if body == nil {
			rd = nil
		}
		req, _ := http.NewRequest(method, e.ts.URL+path, bytes.NewReader(rd))
		req.Header.Set("Authorization", "Bearer "+token)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	// read:* covers tracker:read (viewer sees the project's trackers).
	if code := call(http.MethodGet, "/api/v1/projects/proj/trackers", viewer, nil); code != 200 {
		t.Fatalf("viewer tracker read: %d", code)
	}
	// tracker:write alone does NOT read (least privilege is explicit).
	if code := call(http.MethodGet, "/api/v1/projects/proj/trackers", writer, nil); code != 403 {
		t.Fatalf("write-only key must not read: %d", code)
	}
	// Viewer cannot link/create issues (read:* has no defects:write);
	// a defects:write key passes the scope gate and hits the honest 404
	// (defect missing). tracker:write alone no longer reaches the issue
	// plane (add-defect-issues moved it to defects:write).
	if code := call(http.MethodPost, "/api/v1/projects/proj/defects/zzz/issues", viewer,
		map[string]any{"url": "https://github.com/acme/app/issues/9"}); code != 403 {
		t.Fatalf("viewer link: %d", code)
	}
	if code := call(http.MethodPost, "/api/v1/projects/proj/defects/zzz/issues", writer,
		map[string]any{"url": "https://github.com/acme/app/issues/9"}); code != 403 {
		t.Fatalf("tracker:write must not reach the issue plane: %d", code)
	}
	defectWriter := mint("defect-writer", "defects:write")
	if code := call(http.MethodPost, "/api/v1/projects/proj/defects/zzz/issues", defectWriter,
		map[string]any{"url": "https://github.com/acme/app/issues/9"}); code != 404 {
		t.Fatalf("defects:write link (defect missing): %d", code)
	}
	// The config plane needs config scopes (tracker:* is not admin).
	if code := call(http.MethodGet, "/api/v1/config/trackers", configless, nil); code != 403 {
		t.Fatalf("config plane with tracker scopes: %d", code)
	}
	if code := call(http.MethodGet, "/api/v1/config/trackers", "", nil); code != 401 {
		t.Fatalf("anonymous config read: %d", code)
	}
	// The webhook mount carries no key at all — signature is the auth.
	raw, sig := signedBody(t, map[string]any{
		"action": "closed", "issue": map[string]any{"number": 5, "state": "closed", "body": "x"},
	})
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/trackers/locked-gh/webhook", bytes.NewReader(raw))
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Delivery", "scope-del-1")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("anonymous signed webhook: %d", resp.StatusCode)
	}
}

func mustRead(t *testing.T, r io.Reader) []byte {
	t.Helper()
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
