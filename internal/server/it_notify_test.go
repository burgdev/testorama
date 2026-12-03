package server_test

// it_notify_test.go — the notification plane end-to-end (openspec:
// add-notifications, slices 2–3): subscription CRUD + scope posture
// (notify:self on the me-plane, notify:read/write on the admin plane,
// read:* unlocking NEITHER), and the full pipe — upload → auto-finish →
// router → email plugin subprocess → SMTP — against a stub sink, with
// the sent notification audited.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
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

// --- email plugin build (the it_plugins_test pattern) ---------------------------

var (
	emailBuildOnce sync.Once
	emailBuiltPath string
	emailBuildErr  error
)

func buildEmailPlugin(t *testing.T) string {
	t.Helper()
	emailBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-server-email-")
		if err != nil {
			emailBuildErr = err
			return
		}
		out := filepath.Join(dir, "email")
		cmd := exec.Command("go", "build", "-o", out, "./examples/plugins/email") //nolint:gosec // G204: the suite's own command, go build of this repository's plugin into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		cmd.Dir = filepath.Join("..", "..")
		if raw, err := cmd.CombinedOutput(); err != nil {
			emailBuildErr = fmt.Errorf("build email plugin: %w: %s", err, raw)
			return
		}
		emailBuiltPath = out
	})
	if emailBuildErr != nil {
		t.Fatal(emailBuildErr)
	}
	return emailBuiltPath
}

// --- stub SMTP sink --------------------------------------------------------------

// stubSMTP is a minimal SMTP server that accepts everything and records
// each DATA payload. net/smtp's flow: EHLO → MAIL FROM → RCPT TO → DATA
// → "." → QUIT.
type stubSMTP struct {
	listener net.Listener
	mu       sync.Mutex
	mails    []string // full DATA payloads (headers + body)
	to       []string // every RCPT TO argument
}

func startStubSMTP(t *testing.T) *stubSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("stub smtp listen: %v", err)
	}
	s := &stubSMTP{listener: ln}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return // listener closed (test teardown)
			}
			go s.session(conn)
		}
	}()
	return s
}

func (s *stubSMTP) session(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	w := bufio.NewWriter(conn)
	r := bufio.NewReader(conn)
	fmt.Fprint(w, "220 stub sink ready\r\n")
	_ = w.Flush()
	var data strings.Builder
	inData := false
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		if inData {
			if line == "." {
				inData = false
				s.mu.Lock()
				s.mails = append(s.mails, data.String())
				s.mu.Unlock()
				data.Reset()
				fmt.Fprint(w, "250 queued\r\n")
			} else {
				data.WriteString(line)
				data.WriteString("\n")
			}
			_ = w.Flush()
			continue
		}
		upper := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
			fmt.Fprint(w, "250 stub\r\n")
		case strings.HasPrefix(upper, "AUTH"):
			fmt.Fprint(w, "235 accepted\r\n")
		case strings.HasPrefix(upper, "MAIL FROM"), strings.HasPrefix(upper, "RCPT TO"),
			strings.HasPrefix(upper, "RSET"), strings.HasPrefix(upper, "NOOP"):
			if strings.HasPrefix(upper, "RCPT TO") {
				arg := strings.TrimSpace(line[len("RCPT TO:"):])
				arg = strings.Trim(arg, "<>")
				s.mu.Lock()
				s.to = append(s.to, arg)
				s.mu.Unlock()
			}
			fmt.Fprint(w, "250 ok\r\n")
		case strings.HasPrefix(upper, "DATA"):
			inData = true
			fmt.Fprint(w, "354 end with .\r\n")
		case strings.HasPrefix(upper, "QUIT"):
			fmt.Fprint(w, "221 bye\r\n")
			_ = w.Flush()
			return
		default:
			fmt.Fprint(w, "500 unsupported\r\n")
		}
		_ = w.Flush()
	}
}

func (s *stubSMTP) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.mails)
}

func (s *stubSMTP) last() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.mails) == 0 {
		return ""
	}
	return s.mails[len(s.mails)-1]
}

// --- notify test environment ------------------------------------------------------

type notifyEnv struct {
	t      *testing.T
	url    string
	client *http.Client
	dbh    *db.DB
	srv    *server.Server
	cfgDir string // the config dir (plugins.yaml lives here)
}

// bootNotifyEnv boots a full server. withEmailPlugin wires the first-party
// email plugin (subprocess) + the stub SMTP credential; without it the
// plugin plane stays off (plain CRUD/scopes tests).
func bootNotifyEnv(t *testing.T, withEmailPlugin bool, smtpAddr string) *notifyEnv {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	d, err := db.Open(ctx, "sqlite://"+dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}

	cfgDir := filepath.Join(dir, "conf")
	if err := os.MkdirAll(cfgDir, 0o750); err != nil {
		t.Fatal(err)
	}
	var pluginsYAML string
	if withEmailPlugin {
		root := filepath.Join(dir, "plugins")
		emailDir := filepath.Join(root, "email")
		if err := os.MkdirAll(emailDir, 0o750); err != nil {
			t.Fatal(err)
		}
		manifest := `id: testorama.email
name: Email channel
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./email
capabilities: [observer:events]
subscriptions:
  - testrun.finished
  - defect.created
  - defect.updated
  - defect.state_changed
`
		if err := os.WriteFile(filepath.Join(emailDir, "plugin.yaml"), []byte(manifest), 0o600); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(buildEmailPlugin(t))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(emailDir, "email"), raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
			t.Fatal(err)
		}
		host, port, _ := net.SplitHostPort(smtpAddr)
		pluginsYAML = fmt.Sprintf(`enabled: true
dir: %s
defaults:
  timeout: 5s
plugins:
  - id: testorama.email
    credential: smtp
credentials:
  smtp:
    host: %s
    port: "%s"
    from: testorama@example.test
`, root, host, port)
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
		KeyPepper:          "notify-it-pepper",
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
		jobsCancel()
		<-srv.WaitPluginTeardown()
		ts.Close()
		srv.Close() // fix-env-planes-close: the tus pool and the base-context loops end with the env too
	})
	return &notifyEnv{t: t, url: ts.URL, client: ts.Client(), dbh: d, srv: srv, cfgDir: cfgDir}
}

// call issues a JSON request with the given bearer token ("" = admin).
func (e *notifyEnv) call(method, path string, body any, token string) (int, map[string]any) {
	e.t.Helper()
	raw, _ := json.Marshal(body)
	if token == "" {
		token = pluginAdminToken
	}
	req, err := http.NewRequest(method, e.url+path, strings.NewReader(string(raw)))
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// upload posts one result JSON through the real ingest API (project batch
// lane, auto-resolve by ref, auto-finish).
func (e *notifyEnv) upload(ref, uuid, status string) {
	e.t.Helper()
	body := map[string]any{
		"historyId": "hist-" + uuid, "name": "login-" + uuid, "fullName": "Suite.login-" + uuid,
		"status": status,
	}
	req, _ := json.Marshal(body)
	r, err := http.NewRequest(http.MethodPost, e.url+"/api/v1/projects/demo/uploads?testrun_ref="+ref,
		strings.NewReader(string(req)))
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

// --- CRUD + scopes -----------------------------------------------------------------

func TestNotifySubscriptionCRUDAndScopes(t *testing.T) {
	t.Parallel()
	e := bootNotifyEnv(t, false, "")

	// Self plane: audience is forced to the caller (notify:self).
	code, out := e.call(http.MethodPost, "/api/v1/me/notifications", map[string]any{
		"eventType": "testrun.finished", "channel": "testorama.email",
		"recipient": "admin@example.test", "predicate": "verdict != passed",
	}, "")
	if code != http.StatusCreated {
		t.Fatalf("me create = %d: %v", code, out)
	}
	mine, _ := out["data"].(map[string]any)
	if mine["audience"] != "user:admin" || mine["digest"] != "immediate" {
		t.Fatalf("me create forced wrong shape: %v", mine)
	}
	myID, _ := mine["id"].(string)

	// Admin plane: any audience.
	code, out = e.call(http.MethodPost, "/api/v1/notifications", map[string]any{
		"audience": "group:qa", "eventType": "*", "channel": "testorama.email",
		"recipient": "qa@example.test", "digest": "daily",
	}, "")
	if code != http.StatusCreated {
		t.Fatalf("admin create = %d: %v", code, out)
	}
	qa, _ := out["data"].(map[string]any)
	qaID, _ := qa["id"].(string)

	// Validation refusals (silent-never-fires shapes are loud).
	for name, body := range map[string]map[string]any{
		"bad predicate": {"audience": "group:qa", "eventType": "*", "channel": "c", "predicate": "verdict ~= x"},
		"bad audience":  {"audience": "everyone", "eventType": "*", "channel": "c"},
		"bad event":     {"audience": "group:qa", "eventType": "testrun.aborted", "channel": "c"},
		"no channel":    {"audience": "group:qa", "eventType": "*"},
		// The injection gate: a me-plane principal cannot store a
		// recipient that would smuggle headers/commands into a channel
		// envelope.
		"recipient CRLF header injection": {"audience": "group:qa", "eventType": "*", "channel": "c",
			"recipient": "ops@example.test\r\nBcc: victim@evil.test"},
		"recipient CRLF command split": {"audience": "group:qa", "eventType": "*", "channel": "c",
			"recipient": "ops@example.test\nRCPT TO:<victim@evil.test>"},
		"recipient NUL": {"audience": "group:qa", "eventType": "*", "channel": "c",
			"recipient": "ops\x00@evil.test"},
		"recipient space": {"audience": "group:qa", "eventType": "*", "channel": "c",
			"recipient": "ops @example.test"},
	} {
		if code, _ := e.call(http.MethodPost, "/api/v1/notifications", body, ""); code != http.StatusBadRequest {
			t.Errorf("%s: create = %d, want 400", name, code)
		}
	}

	// Mute via update (partial body keeps the rest).
	code, out = e.call(http.MethodPut, "/api/v1/notifications/"+qaID, map[string]any{"muted": true}, "")
	if code != http.StatusOK {
		t.Fatalf("mute = %d: %v", code, out)
	}
	if m, _ := out["data"].(map[string]any); m["muted"] != true {
		t.Fatalf("mute lost: %v", m)
	}

	// Lists: admin sees both, audience filter narrows; the me-plane sees
	// only own rows.
	code, out = e.call(http.MethodGet, "/api/v1/notifications", nil, "")
	if code != 200 {
		t.Fatalf("admin list = %d", code)
	}
	if n := len(out["data"].([]any)); n != 2 {
		t.Fatalf("admin list = %d subs, want 2", n)
	}
	code, out = e.call(http.MethodGet, "/api/v1/notifications?audience=group:qa", nil, "")
	if n := len(out["data"].([]any)); code != 200 || n != 1 {
		t.Fatalf("audience filter = %d (%d), want 1", code, n)
	}
	code, out = e.call(http.MethodGet, "/api/v1/me/notifications", nil, "")
	if n := len(out["data"].([]any)); code != 200 || n != 1 {
		t.Fatalf("me list = %d (%d), want 1 own sub", code, n)
	}

	// A viewer key (read:*) unlocks NEITHER plane's reads (notify is an
	// admin resource), but the me-plane still works for its own rows.
	_, viewerToken := e.createNotifyKey(t, `{"name":"viewer","scopes":["read:*"]}`)
	if code, _ := e.call(http.MethodGet, "/api/v1/notifications", nil, viewerToken); code != http.StatusForbidden {
		t.Errorf("viewer admin-list = %d, want 403", code)
	}
	if code, _ := e.call(http.MethodGet, "/api/v1/me/notifications", nil, viewerToken); code != 200 {
		t.Errorf("viewer me-list = %d, want 200 (KindSelf)", code)
	}
	// An explicit notify:read key does NOT unlock the admin plane anymore:
	// the admin manage plane is INSTANCE-PLANE (add-audit-fixes-4 fix-round
	// MUST-1 — every org's subscriptions, other tenants' addresses), and
	// every operator-minted key is org-stamped (the default-org clamp), so
	// the key meets the instance-plane-only refusal on both verbs. The
	// operator's own legs above are the control that the plane still
	// serves its instance principals.
	_, notifyToken := e.createNotifyKey(t, `{"name":"notify-read","scopes":["notify:read"]}`)
	if code, body := e.call(http.MethodGet, "/api/v1/notifications", nil, notifyToken); code != http.StatusForbidden {
		t.Errorf("notify:read admin-list = %d, want the instance-plane 403", code)
	} else if !strings.Contains(fmt.Sprint(body), "instance-plane-only") {
		t.Errorf("notify:read admin-list refusal = %v, want the instance-plane-only shape", body)
	}
	if code, _ := e.call(http.MethodPost, "/api/v1/notifications",
		map[string]any{"audience": "group:x", "eventType": "*", "channel": "c"}, notifyToken); code != http.StatusForbidden {
		t.Errorf("notify:read create = %d, want 403 (instance plane, never notify:write)", code)
	}

	// Ownership on the me-plane: a foreign row is a 404, not a 403.
	if code, _ := e.call(http.MethodGet, "/api/v1/me/notifications/"+qaID, nil, viewerToken); code != http.StatusNotFound {
		t.Errorf("foreign me-get = %d, want 404", code)
	}
	if code, _ := e.call(http.MethodGet, "/api/v1/me/notifications/"+myID, nil, ""); code != 200 {
		t.Errorf("own me-get = %d, want 200", code)
	}

	// Delete through the me-plane; the admin plane sees it gone.
	if code, _ := e.call(http.MethodDelete, "/api/v1/me/notifications/"+myID, nil, ""); code != http.StatusNoContent {
		t.Fatalf("me delete = %d, want 204", code)
	}
	if code, _ := e.call(http.MethodGet, "/api/v1/notifications/"+myID, nil, ""); code != http.StatusNotFound {
		t.Errorf("deleted get = %d, want 404", code)
	}
	if code, _ := e.call(http.MethodDelete, "/api/v1/notifications/"+qaID, nil, ""); code != http.StatusNoContent {
		t.Fatalf("admin delete = %d, want 204", code)
	}
	// With the plugin plane off, the channel registry is empty (not an error).
	code, out = e.call(http.MethodGet, "/api/v1/me/notifications/channels", nil, "")
	if code != 200 || len(out["data"].([]any)) != 0 {
		t.Fatalf("channels with plane off = %d %v, want empty", code, out)
	}
}

func (e *notifyEnv) createNotifyKey(t *testing.T, bodyJSON string) (string, string) {
	t.Helper()
	code, out := e.call(http.MethodPost, "/api/v1/admin/keys", json.RawMessage(bodyJSON), "")
	if code != http.StatusCreated {
		t.Fatalf("create key = %d: %v", code, out)
	}
	token, _ := out["token"].(string)
	data, _ := out["data"].(map[string]any)
	id, _ := data["id"].(string)
	if id == "" || token == "" {
		t.Fatalf("key response missing id/token: %v", out)
	}
	return id, token
}

// --- the full pipe: upload → finish → router → plugin → SMTP -----------------------

func TestNotifyEmailEndToEnd(t *testing.T) {
	t.Parallel()
	sink := startStubSMTP(t)
	e := bootNotifyEnv(t, true, sink.listener.Addr().String())

	// The channel registry sees the running plugin + its subscriptions.
	waitFor(t, 20*time.Second, "email plugin running", func() bool {
		code, out := e.call(http.MethodGet, "/api/v1/plugins/testorama.email", nil, "")
		if code != 200 {
			return false
		}
		data, _ := out["data"].(map[string]any)
		return data != nil && data["state"] == "running"
	})
	waitFor(t, 10*time.Second, "channel registry lists the plugin", func() bool {
		code, out := e.call(http.MethodGet, "/api/v1/me/notifications/channels", nil, "")
		if code != 200 {
			return false
		}
		list, _ := out["data"].([]any)
		for _, it := range list {
			m, _ := it.(map[string]any)
			if m["id"] == "testorama.email" {
				subs, _ := m["subscriptions"].([]any)
				return len(subs) == 4
			}
		}
		return false
	})

	// Subscribe: only non-passed finishes, immediate delivery.
	code, out := e.call(http.MethodPost, "/api/v1/me/notifications", map[string]any{
		"eventType": "testrun.finished", "channel": "testorama.email",
		"recipient": "ops@example.test", "predicate": "verdict != passed",
	}, "")
	if code != http.StatusCreated {
		t.Fatalf("subscribe = %d: %v", code, out)
	}

	// A passing run filters out; a failing run mails. The router's cursor
	// is sequential, so when the failing mail lands, the passing event was
	// already routed (and filtered) — exactly one mail, ever.
	e.upload("notify-ok", "ok-1", "passed")
	e.upload("notify-bad", "bad-1", "failed")
	waitFor(t, 30*time.Second, "failed-run notification mail", func() bool {
		return sink.count() >= 1
	})
	if got := sink.count(); got != 1 {
		t.Fatalf("mails = %d, want exactly 1 (the passed run is filtered)", got)
	}
	mail := sink.last()
	for _, want := range []string{
		"To: ops@example.test",
		"From: testorama@example.test",
		"Subject: [Testorama][demo] testrun finished: failed (immediate)",
		"Verdict: failed",
		"newFails",
	} {
		if !strings.Contains(mail, want) {
			t.Errorf("mail missing %q:\n%s", want, mail)
		}
	}
	if len(sink.to) != 1 || sink.to[0] != "ops@example.test" {
		t.Fatalf("RCPT TO = %v, want ops@example.test", sink.to)
	}

	// Every sent notification is audited.
	waitFor(t, 10*time.Second, "notify.sent audit row", func() bool {
		rows, err := e.dbh.Read.QueryContext(context.Background(),
			`SELECT COUNT(*) FROM audit_log WHERE action = 'notify.sent'`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var n int
		if rows.Next() {
			_ = rows.Scan(&n)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("notify.sent audit count: %v", err)
		}
		return n >= 1
	})
}

// countAuditRows counts audit rows with the given action.
func (e *notifyEnv) countAuditRows(t *testing.T, action string) int {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(),
		`SELECT COUNT(*) FROM audit_log WHERE action = ?`, action)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var n int
	if rows.Next() {
		_ = rows.Scan(&n)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("audit rows: %v", err)
	}
	return n
}

// countAlarms counts notify.channel_unavailable alarm events and
// returns one payload (for shape assertions).
func (e *notifyEnv) countAlarms(t *testing.T) (int, string) {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(),
		`SELECT COUNT(*), COALESCE((SELECT payload FROM event_outbox WHERE event_type='notify.channel_unavailable' LIMIT 1), '') FROM event_outbox WHERE event_type = 'notify.channel_unavailable'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var n int
	var payload string
	if rows.Next() {
		_ = rows.Scan(&n, &payload)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("alarm rows: %v", err)
	}
	return n, payload
}

// TestNotifyChannelUnavailableRefusedAndAlarmed pins the flapping-plugin
// contract: a channel that is not a running subscriber is a TERMINAL
// refusal (audit refused, cursor advances — no retry storm) AND raises a
// notify.channel_unavailable ops alarm, so the drop is operator-visible
// instead of a silent black hole.
func TestNotifyChannelUnavailableRefusedAndAlarmed(t *testing.T) {
	t.Parallel()
	sink := startStubSMTP(t)
	e := bootNotifyEnv(t, true, sink.listener.Addr().String())
	waitFor(t, 20*time.Second, "email plugin running", func() bool {
		code, out := e.call(http.MethodGet, "/api/v1/plugins/testorama.email", nil, "")
		if code != 200 {
			return false
		}
		data, _ := out["data"].(map[string]any)
		return data != nil && data["state"] == "running"
	})

	// A subscription naming a channel that is NOT a running subscriber
	// (the plugin plane is up; the channel id simply doesn't exist).
	code, out := e.call(http.MethodPost, "/api/v1/me/notifications", map[string]any{
		"eventType": "testrun.finished", "channel": "testorama.teams",
		"recipient": "ops@example.test",
	}, "")
	if code != http.StatusCreated {
		t.Fatalf("subscribe = %d: %v", code, out)
	}

	e.upload("notify-missing", "miss-1", "failed")

	// The delivery is refused (terminal), not retried.
	waitFor(t, 30*time.Second, "notify.refused audit row", func() bool {
		return e.countAuditRows(t, "notify.refused") >= 1
	})
	// The refusal raised an ops alarm carrying the channel.
	waitFor(t, 10*time.Second, "notify.channel_unavailable alarm", func() bool {
		n, _ := e.countAlarms(t)
		return n >= 1
	})
	_, payload := e.countAlarms(t)
	for _, want := range []string{"testorama.teams", "not a running subscriber"} {
		if !strings.Contains(payload, want) {
			t.Errorf("alarm payload missing %q: %s", want, payload)
		}
	}

	// Terminal: two poll passes later the count is still one refusal,
	// no transport retries (notify.failed), and the cursor advanced.
	time.Sleep(5 * time.Second)
	if got := e.countAuditRows(t, "notify.refused"); got != 1 {
		t.Errorf("refused audit rows = %d, want 1 (terminal, no re-delivery)", got)
	}
	if got := e.countAuditRows(t, "notify.failed"); got != 0 {
		t.Errorf("transport retries = %d, want 0 (refusal is terminal)", got)
	}
	rows, err := e.dbh.Read.QueryContext(context.Background(),
		`SELECT last_event_id FROM notify_consumer WHERE id = 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var cur string
	if rows.Next() {
		_ = rows.Scan(&cur)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("consumer cursor: %v", err)
	}
	if cur == "" {
		t.Fatal("cursor never advanced past the refused event")
	}
	// Nothing was mailed.
	if sink.count() != 0 {
		t.Fatalf("mails = %d, want 0", sink.count())
	}
}

// TestNotifyReloadKeepsDeliveries covers the generation-swap seam: a
// config reload that changes plugins.yaml rebuilds the host generation
// mid-subscription — deliveries before and after the swap both land,
// and the swap alone raises no channel_unavailable alarms (the new
// generation's dispatcher takes over; at-least-once, no drop).
func TestNotifyReloadKeepsDeliveries(t *testing.T) {
	t.Parallel()
	sink := startStubSMTP(t)
	e := bootNotifyEnv(t, true, sink.listener.Addr().String())
	pluginRunning := func() bool {
		code, out := e.call(http.MethodGet, "/api/v1/plugins/testorama.email", nil, "")
		if code != 200 {
			return false
		}
		data, _ := out["data"].(map[string]any)
		return data != nil && data["state"] == "running"
	}
	waitFor(t, 20*time.Second, "email plugin running (generation 1)", pluginRunning)

	code, out := e.call(http.MethodPost, "/api/v1/me/notifications", map[string]any{
		"eventType": "testrun.finished", "channel": "testorama.email",
		"recipient": "ops@example.test", "predicate": "verdict != passed",
	}, "")
	if code != http.StatusCreated {
		t.Fatalf("subscribe = %d: %v", code, out)
	}

	// Before the swap: one mail.
	e.upload("notify-reload-1", "rl-1", "failed")
	waitFor(t, 30*time.Second, "pre-reload mail", func() bool { return sink.count() == 1 })

	// Change plugins.yaml (a different default timeout — same plugin,
	// same credential) and reload: the plugin generation swaps.
	raw, err := os.ReadFile(filepath.Join(e.cfgDir, "plugins.yaml"))
	if err != nil {
		t.Fatalf("read plugins.yaml: %v", err)
	}
	changed := strings.Replace(string(raw), "timeout: 5s", "timeout: 6s", 1)
	if changed == string(raw) {
		t.Fatal("plugins.yaml did not carry the expected timeout line")
	}
	if err := os.WriteFile(filepath.Join(e.cfgDir, "plugins.yaml"), []byte(changed), 0o600); err != nil { //nolint:gosec // G703: the test's own path, plugins.yaml under the env's config dir, a child of t.TempDir() (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
	if code, out := e.call(http.MethodPost, "/api/v1/admin/config/reload", nil, ""); code != 200 {
		t.Fatalf("config reload = %d: %v", code, out)
	}
	waitFor(t, 30*time.Second, "email plugin running (generation 2)", pluginRunning)

	// After the swap: the next failing run still mails through the new
	// generation's dispatcher — no lost subscription, no alarm.
	e.upload("notify-reload-2", "rl-2", "failed")
	waitFor(t, 30*time.Second, "post-reload mail", func() bool { return sink.count() == 2 })
	if n, payload := e.countAlarms(t); n != 0 {
		t.Errorf("channel_unavailable alarms = %d during a clean swap: %s", n, payload)
	}
	if got := e.countAuditRows(t, "notify.refused"); got != 0 {
		t.Errorf("refused audit rows = %d, want 0", got)
	}
}
