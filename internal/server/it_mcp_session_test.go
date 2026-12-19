package server_test

// it_mcp_session_test.go — the hosted MCP endpoint's SESSION pins at the
// wire (openspec add-mcp-session-store, design §4): the replica simulation
// is TWO servers over ONE database, each with its own transport memory —
// the honest shape, the second transport knowing nothing of the first's
// sessions. P2: a session minted on A is served on B (the tool list, the
// listening stream) and the boot line names the store. P3: a session
// terminated on A is refused on B and A alike, idempotent, the row gone.
// P6: the gate order — an unauthenticated or throttled request never reads
// the store. P7: the session carries no authority — under another
// credential it acts as that credential. P8: a replica's own memory sweep
// ends no live session. P14 (server leg): a mint under a failed write
// issues no session id, fail closed. P15 (server leg): the transport's own
// sweep line carries no session id value. The pins speak the SESSION era
// (the legacy protocol version in the handshake and the header — design
// §1's modern era has no session to pin).
import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	testomcp "github.com/burgdev/testorama/internal/mcp"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// sessionEra is mcp-go's LATEST_LEGACY_PROTOCOL_VERSION: the version a
// session-era client negotiates and then carries in its header.
const sessionEra = "2025-11-25"

// mcpSessionIDDigest is the row's key for a session id (design §3).
func mcpSessionIDDigest(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}

// mcpSessionRows counts the session table (the shared *db.DB, read directly).
func mcpSessionRows(t *testing.T, d *db.DB, where string, args ...any) int {
	t.Helper()
	q := `SELECT COUNT(*) FROM mcp_sessions` + where
	var n int
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(q), args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// mcpSessionEnv is the two-replica rig: servers A and B over one database,
// the capturing log every component wrote to (installed as the default
// BEFORE the servers were built, so the servers, their transports and their
// stores all hold it).
type mcpSessionEnv struct {
	a, b *authEnv
	dbh  *db.DB
	log  *syncBuffer
}

// newMCPReplicaEnv boots TWO servers over ONE database — the replica
// simulation — with a capturing default logger installed BEFORE the servers
// are built. The shape is newMCPEnvOpts's: the same config, one ingest
// service, the first-user bootstrap absorber (the viewer fixtures below must
// not be the forced instance admin of the empty install).
func newMCPReplicaEnv(t *testing.T, cfgFn func(*config.Config), srvOpts server.Options) *mcpSessionEnv {
	t.Helper()
	logBuf := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("captured log (tail):\n%s", lastLines(logBuf.String(), 40))
		}
	})

	dir := t.TempDir()
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, dir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listeners and the servers closed
	st, err := storage.NewFS(dir + "/objects")
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + dir + "/test.db",
		StorageURL:         "fs://" + dir + "/objects",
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
	if cfgFn != nil {
		cfgFn(cfg)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(dir + "/objects"),
	})
	build := func() *authEnv {
		srv := server.NewWithOptions(cfg, d, st, svc, nil, srvOpts)
		ts := serveEnv(t, srv)
		return &authEnv{ts: ts, dbh: d, client: ts.Client(), t: t, srv: srv}
	}
	env := &mcpSessionEnv{a: build(), b: build(), dbh: d, log: logBuf}
	// The first-user bootstrap absorber (newMCPEnvOpts's law).
	if status, _, body := env.a.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "mcp.installer", "password": "password-one"}), nil); status != http.StatusCreated && status != http.StatusServiceUnavailable {
		t.Fatalf("mcp bootstrap absorber: %d %v", status, body)
	}
	return env
}

// mcpJSON posts one JSON-RPC message to /mcp on e and answers the status,
// the headers and the decoded result (a JSON-RPC response; an SSE-framed
// answer is unwrapped from its data: line). A session id and the session
// era's protocol header ride every message that carries an id.
func mcpJSON(t *testing.T, e *authEnv, token, sid, body string) (int, http.Header, map[string]any, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, e.ts.URL+"/mcp", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", sessionEra)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if sid != "" {
		req.Header.Set(testomcp.SessionIDHeader, sid)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	var parsed map[string]any
	if strings.Contains(resp.Header.Get("Content-Type"), "event-stream") {
		for _, line := range strings.Split(string(raw), "\n") {
			if data, ok := strings.CutPrefix(line, "data:"); ok {
				if json.Unmarshal([]byte(strings.TrimSpace(data)), &parsed) == nil && parsed != nil {
					break
				}
			}
		}
	} else {
		_ = json.Unmarshal(raw, &parsed)
	}
	return resp.StatusCode, resp.Header, parsed, string(raw)
}

// mcpInitialize performs the session-era handshake on e and answers the
// status and the issued session id ("" when none was issued).
func mcpInitialize(t *testing.T, e *authEnv, token string) (int, string) {
	t.Helper()
	status, hdr, _, raw := mcpJSON(t, e, token, "",
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"`+sessionEra+`","capabilities":{},"clientInfo":{"name":"it","version":"0"}}}`)
	if status == http.StatusOK && !strings.Contains(raw, `"serverInfo"`) {
		t.Fatalf("initialize lacks the result: %s", raw)
	}
	return status, hdr.Get(testomcp.SessionIDHeader)
}

const mcpToolsList = `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`

// mcpToolsOf answers the tool names of a tools/list result.
func mcpToolsOf(t *testing.T, res map[string]any) []string {
	t.Helper()
	result, _ := res["result"].(map[string]any)
	tools, _ := result["tools"].([]any)
	var names []string
	for _, tl := range tools {
		if m, ok := tl.(map[string]any); ok {
			if n, _ := m["name"].(string); n != "" {
				names = append(names, n)
			}
		}
	}
	return names
}

// mcpGet opens GET /mcp on e with the given session id ("" = none) and
// answers the status and the content type, closing the stream at once.
func mcpGet(t *testing.T, e *authEnv, token, sid string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+"/mcp", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("MCP-Protocol-Version", sessionEra)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if sid != "" {
		req.Header.Set(testomcp.SessionIDHeader, sid)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	ct := resp.Header.Get("Content-Type")
	_ = resp.Body.Close() // the stream ends with the client's close
	return resp.StatusCode, ct
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// TestMCPHostedSessionServedAcrossReplicas (P2): a session initialized on
// server A is served by server B — the tool list and the listening stream —
// with B's transport holding nothing of A's; the row stands behind the id;
// the boot line names the store; an id-less GET mints nothing (D1/M5c).
// M2: the library's stateful option kept (B answers 404); M2b: the request
// path handed the library's own manager.
func TestMCPHostedSessionServedAcrossReplicas(t *testing.T) {
	env := newMCPReplicaEnv(t, nil, server.Options{})
	status, sid := mcpInitialize(t, env.a, adminToken)
	if status != http.StatusOK || sid == "" {
		t.Fatalf("initialize on A = %d, session %q", status, sid)
	}
	if n := mcpSessionRows(t, env.dbh, ` WHERE id_hash = ?`, mcpSessionIDDigest(sid)); n != 1 {
		t.Fatalf("rows for the minted session = %d, want 1 (keyed by the digest)", n)
	}
	if !strings.Contains(env.log.String(), "session_store=database") {
		t.Fatalf("the boot line does not name the store:\n%s", lastLines(env.log.String(), 10))
	}
	// B: the tool list under the id A issued.
	status, _, res, raw := mcpJSON(t, env.b, adminToken, sid, mcpToolsList)
	if status != http.StatusOK {
		t.Fatalf("tools/list on B with A's session = %d: %s", status, raw)
	}
	if names := mcpToolsOf(t, res); len(names) != len(testomcp.ToolInventory) {
		t.Fatalf("tools/list on B = %d tools (%v), want the inventory's %d", len(names), names, len(testomcp.ToolInventory))
	}
	// B: the listening stream under the same id, and the anonymous stream
	// with no id at all — which mints nothing.
	if status, ct := mcpGet(t, env.b, adminToken, sid); status != http.StatusOK || !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("GET /mcp on B with A's session = %d %q, want 200 text/event-stream", status, ct)
	}
	if status, ct := mcpGet(t, env.b, adminToken, ""); status != http.StatusOK || !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("an id-less GET on B = %d %q, want 200 text/event-stream (the anonymous stream)", status, ct)
	}
	if n := mcpSessionRows(t, env.dbh, ""); n != 1 {
		t.Fatalf("rows = %d, want 1: the id-less GET minted a row nobody can present (M5c)", n)
	}
}

// mcpDelete sends DELETE /mcp with the given session id ("" = none).
func mcpDelete(t *testing.T, e *authEnv, token, sid string) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, e.ts.URL+"/mcp", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("MCP-Protocol-Version", sessionEra)
	if sid != "" {
		req.Header.Set(testomcp.SessionIDHeader, sid)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

// TestMCPHostedSessionTerminatedEverywhere (P3): DELETE on A ends the
// session for B and A alike — the same 404 as a never-issued id — and the
// row is gone; a DELETE of a never-issued id, and of no id at all, answers
// 2xx. M3: a memory tombstone.
func TestMCPHostedSessionTerminatedEverywhere(t *testing.T) {
	env := newMCPReplicaEnv(t, nil, server.Options{})
	_, sid := mcpInitialize(t, env.a, adminToken)
	if code := mcpDelete(t, env.a, adminToken, sid); code >= 300 {
		t.Fatalf("DELETE /mcp on A = %d, want 2xx", code)
	}
	for name, e := range map[string]*authEnv{"B": env.b, "A": env.a} {
		if status, _, _, raw := mcpJSON(t, e, adminToken, sid, mcpToolsList); status != http.StatusNotFound {
			t.Fatalf("tools/list with the terminated session on %s = %d, want 404: %s", name, status, raw)
		}
	}
	if n := mcpSessionRows(t, env.dbh, ""); n != 0 {
		t.Fatalf("rows = %d, want 0 after the termination", n)
	}
	never := testomcp.SessionIDPrefix + strings.Repeat("N", 43)
	if status, _, _, _ := mcpJSON(t, env.b, adminToken, never, mcpToolsList); status != http.StatusNotFound {
		t.Fatalf("a never-issued id on B = %d, want the same 404 as the ended id", status)
	}
	if code := mcpDelete(t, env.b, adminToken, never); code >= 300 {
		t.Fatalf("DELETE of a never-issued id on B = %d, want 2xx (idempotent)", code)
	}
	if code := mcpDelete(t, env.b, adminToken, ""); code >= 300 {
		t.Fatalf("a session-less DELETE on B = %d, want 2xx (the shape check, no statement)", code)
	}
}

// TestMCPHostedSessionGateOrder (P6): the auth middleware's verdict and the
// rate limiter's come BEFORE any session read — an unauthenticated POST
// with a well-formed id answers the API's 401, a drained pre-auth bucket
// answers 429 even with a valid credential, and the store's read counter
// never moves. M6: a session read added before the probe or the limiter.
func TestMCPHostedSessionGateOrder(t *testing.T) {
	e := newMCPEnvOpts(t, func(c *config.Config) {
		c.TrustedProxies = []string{"127.0.0.1/32", "::1/128"}
	}, server.Options{IPRatePerMin: 8})
	const ipA = "198.51.100.10"
	wellFormed := testomcp.SessionIDPrefix + strings.Repeat("A", 43)
	hdr := func() map[string]string {
		return map[string]string{
			"Content-Type":           "application/json",
			"Accept":                 "application/json, text/event-stream",
			"X-Forwarded-For":        ipA,
			testomcp.SessionIDHeader: wellFormed,
		}
	}
	reads := testomcp.SessionReads()
	// No credential: the middleware's own 401, replayed; no read.
	status, _, body := e.call("POST", "/mcp", "", strings.NewReader(mcpToolsList), hdr())
	if status != http.StatusUnauthorized || body["error"] != "unauthorized" {
		t.Fatalf("unauthenticated POST with a well-formed id = %d %v, want the API's 401", status, body)
	}
	if got := testomcp.SessionReads() - reads; got != 0 {
		t.Fatalf("store reads after the 401 = %d, want 0 (M6: a read before the probe)", got)
	}
	// Drain the pre-auth bucket from ipA, then a VALID credential from the
	// same IP: the pre-auth cap sits before any token work — 429, no read.
	saw429 := false
	for i := 0; i < 16; i++ {
		status, _, _ = e.call("POST", "/mcp", "", strings.NewReader(mcpToolsList), hdr())
		if status == http.StatusTooManyRequests {
			saw429 = true
		}
	}
	if !saw429 {
		t.Fatal("the pre-auth bucket never tripped")
	}
	status, _, body = e.call("POST", "/mcp", adminToken, strings.NewReader(mcpToolsList), hdr())
	if status != http.StatusTooManyRequests || body["error"] != "rate-limited" {
		t.Fatalf("an authenticated POST from the drained bucket = %d %v, want the replayed 429", status, body)
	}
	if got := testomcp.SessionReads() - reads; got != 0 {
		t.Fatalf("store reads through the whole flood = %d, want 0 (M6: a read before the limiter)", got)
	}
}

// TestMCPHostedSessionCarriesNoAuthority (P7): a session minted under the
// admin token and presented on B with a VIEWER's PAT runs as the viewer —
// the write tool carries the API's scope refusal — and under the admin
// token the same call passes the scope check (the control). M7: a principal
// or scope column, or the standing scope check bypassed.
func TestMCPHostedSessionCarriesNoAuthority(t *testing.T) {
	env := newMCPReplicaEnv(t, nil, server.Options{})
	seedProj(t, env.dbh, "alpha")
	uid := apiCreateUser(t, env.a, "mcp.viewer7", "password-one", false)
	apiSetRole(t, env.a, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	sessionTok := loginAs(t, env.a, "mcp.viewer7", "password-one")
	status, _, body := env.a.call("POST", "/api/v1/me/tokens", sessionTok, jsonBody(t, map[string]any{"name": "mcp-p7"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("mint PAT = %d %v", status, body)
	}
	pat, _ := body["token"].(string)
	_, sid := mcpInitialize(t, env.a, adminToken)
	call := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"confirm_suggestion","arguments":{"project":"alpha","id":"s-none","note":"it"}}}`
	status, _, _, raw := mcpJSON(t, env.b, pat, sid, call)
	if status != http.StatusOK {
		t.Fatalf("tools/call on B = %d: %s", status, raw)
	}
	lower := strings.ToLower(raw)
	if !strings.Contains(lower, "missing scope") || !strings.Contains(lower, `"iserror":true`) {
		t.Fatalf("the viewer's write under the admin's session was not refused by the API's scope middleware (M7): %s", raw)
	}
	// The control: the admin's credential on the same session passes the
	// scope check and fails on the resource instead.
	status, _, _, raw = mcpJSON(t, env.b, adminToken, sid, call)
	if status != http.StatusOK || strings.Contains(strings.ToLower(raw), "missing scope") {
		t.Fatalf("the admin's call on its own session = %d: %s (want the resource's 404, scope passed)", status, raw)
	}
}

// TestMCPHostedReplicaSweepEndsNoLiveSession (P8): with a two-second TTL
// the transport's own sweep runs each second on every replica; a session
// minted on A and kept in use on B stays valid on B — A's sweep asks the
// bookkeeping manager and deletes no row. M8: the nil-request manager
// deleting (the library's Terminate semantics kept).
func TestMCPHostedReplicaSweepEndsNoLiveSession(t *testing.T) {
	env := newMCPReplicaEnv(t, nil, server.Options{MCPIdleTTL: 2 * time.Second})
	_, sid := mcpInitialize(t, env.a, adminToken)
	// Three TTLs of use on B, a call every 300ms: B's touches keep the row
	// fresh while A's sweep (idle on A since the mint) runs at least once.
	deadline := time.Now().Add(3 * 2 * time.Second)
	calls := 0
	for time.Now().Before(deadline) {
		status, _, _, raw := mcpJSON(t, env.b, adminToken, sid, mcpToolsList)
		calls++
		if status != http.StatusOK {
			t.Fatalf("tools/list on B = %d at call %d (A's sweep ended the live session: M8): %s", status, calls, raw)
		}
		time.Sleep(300 * time.Millisecond)
	}
	if calls < 10 {
		t.Fatalf("calls = %d — the loop did not keep the session in use", calls)
	}
	if n := mcpSessionRows(t, env.dbh, ` WHERE id_hash = ?`, mcpSessionIDDigest(sid)); n != 1 {
		t.Fatalf("rows for the live session = %d, want 1", n)
	}
	if !strings.Contains(env.log.String(), "Sweeping expired session") {
		t.Fatalf("A's transport sweep never ran in 6s (TTL 2s) — the pin did not exercise it:\n%s", lastLines(env.log.String(), 20))
	}
}

// TestMCPHostedMintFailsClosed (P14, server leg): with the write pool
// closed, the initialize answers the library's session-less shape — a 200
// with no Mcp-Session-Id, no row, an Error line naming the store — and the
// next message, carrying no id, is 400. M14: a memory fallback minting an
// id.
func TestMCPHostedMintFailsClosed(t *testing.T) {
	env := newMCPReplicaEnv(t, nil, server.Options{})
	if err := env.dbh.Write.Close(); err != nil {
		t.Fatal(err)
	}
	status, sid := mcpInitialize(t, env.a, adminToken)
	if status != http.StatusOK {
		t.Fatalf("initialize under a failed write = %d, want the transport's 200", status)
	}
	if sid != "" {
		t.Fatalf("a session id was issued under a failed write (M14): %q", sid)
	}
	if n := mcpSessionRows(t, env.dbh, ""); n != 0 {
		t.Fatalf("rows = %d, want 0", n)
	}
	if log := env.log.String(); !strings.Contains(log, "level=ERROR") || !strings.Contains(log, "mcp session store") {
		t.Fatalf("no Error line names the store's failure:\n%s", lastLines(log, 20))
	}
	if status, _, _, raw := mcpJSON(t, env.a, adminToken, "", mcpToolsList); status != http.StatusBadRequest {
		t.Fatalf("the next id-less message = %d, want 400: %s", status, raw)
	}
}

// TestMCPHostedTransportSweepLogsNoSessionId (P15, server leg): with a
// two-second TTL, the transport's own sweep ends the session's transport
// memory and logs "Sweeping expired session" — through the redacting
// logger: no captured line carries the id value (the digest may). M15b: the
// wrapper removed.
func TestMCPHostedTransportSweepLogsNoSessionId(t *testing.T) {
	env := newMCPReplicaEnv(t, nil, server.Options{MCPIdleTTL: 2 * time.Second})
	_, sid := mcpInitialize(t, env.a, adminToken)
	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(env.log.String(), "Sweeping expired session") {
		if time.Now().After(deadline) {
			t.Fatalf("the transport's sweep never ran (TTL 2s):\n%s", lastLines(env.log.String(), 20))
		}
		time.Sleep(100 * time.Millisecond)
	}
	// Let the sweep line's goroutine finish writing, then read the whole stream.
	time.Sleep(200 * time.Millisecond)
	if log := env.log.String(); strings.Contains(log, sid) {
		t.Fatalf("a log line carries the session id value (M15b):\n%s", lastLines(log, 20))
	}
}

// TestMCPHostedTransportLogsScrubTheSessionIdValue (code review round 1,
// D3 — the log law on ANY path): the transport's sampling-response error
// carries the session id INSIDE its `err` attribute for any authenticated
// client that posts a response with its own live id — a path this
// configuration reaches with one POST. The redacting logger scrubs the
// VALUE, not two names: the error line is on the log, the id is not, under
// any key. M15c: the value scrub dropped (a name-only redaction).
func TestMCPHostedTransportLogsScrubTheSessionIdValue(t *testing.T) {
	env := newMCPReplicaEnv(t, nil, server.Options{})
	_, sid := mcpInitialize(t, env.a, adminToken)
	// A client-to-server RESPONSE to a request the server never made — on the
	// minting replica (the session is active there: "no pending request", 400)
	// and on another (no active session object: "no active session", 404):
	// both branches return the id INSIDE the error the transport logs.
	const response = `{"jsonrpc":"2.0","id":7,"result":{"x":1}}`
	if status, _, _, raw := mcpJSON(t, env.a, adminToken, sid, response); status != http.StatusBadRequest {
		t.Fatalf("a sampling response for an unknown request on the minting replica = %d, want 400: %s", status, raw)
	}
	if status, _, _, raw := mcpJSON(t, env.b, adminToken, sid, response); status != http.StatusNotFound {
		t.Fatalf("a sampling response with a live id on another replica = %d, want 404: %s", status, raw)
	}
	time.Sleep(100 * time.Millisecond) // the error lines are written before the status; let the buffer settle
	log := env.log.String()
	if n := strings.Count(log, "Failed to handle sampling response"); n != 2 {
		t.Fatalf("the sampling-response error path ran %d times, want twice — the pin did not exercise it:\n%s", n, lastLines(log, 20))
	}
	if strings.Contains(log, sid) || strings.Contains(log, sid[len(testomcp.SessionIDPrefix):]) {
		t.Fatalf("the session id value reached a log line under some other name (M15c):\n%s", lastLines(log, 20))
	}
	for _, want := range []string{
		"no pending request found for session " + testomcp.SessionIDPrefix + "[redacted], request 7",
		"no active session found for session " + testomcp.SessionIDPrefix + "[redacted]",
	} {
		if !strings.Contains(log, want) {
			t.Fatalf("a scrubbed error line is missing (%s):\n%s", want, lastLines(log, 20))
		}
	}
}

// TestMCPHostedDetachedWritesCarryNoBearer (code review round 1, D2 —
// design §3's TOUCH, round 1's D5): a session kept in use across the
// touch interval schedules detached touches on the replica that serves it;
// the request's context carries the caller's bearer, and the detached
// writes must not — the captured log never carries the bearer, on any
// line, under any key. M11c: the detached closure threading the request's
// context (and logging the caller).
func TestMCPHostedDetachedWritesCarryNoBearer(t *testing.T) {
	env := newMCPReplicaEnv(t, nil, server.Options{MCPIdleTTL: 2 * time.Second})
	_, sid := mcpInitialize(t, env.a, adminToken)
	hash := mcpSessionIDDigest(sid)
	var mintedAt int64
	if err := env.dbh.Read.QueryRowContext(context.Background(), env.dbh.Rebind(`SELECT last_seen_at FROM mcp_sessions WHERE id_hash = ?`), hash).Scan(&mintedAt); err != nil {
		t.Fatal(err)
	}
	// 2s TTL → a touch once per 333ms: a few calls on B over ~1.2s cross it.
	for i := 0; i < 12; i++ {
		if status, _, _, raw := mcpJSON(t, env.b, adminToken, sid, mcpToolsList); status != http.StatusOK {
			t.Fatalf("tools/list on B = %d: %s", status, raw)
		}
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond) // the detached touches land
	var seenAt int64
	if err := env.dbh.Read.QueryRowContext(context.Background(), env.dbh.Rebind(`SELECT last_seen_at FROM mcp_sessions WHERE id_hash = ?`), hash).Scan(&seenAt); err != nil {
		t.Fatal(err)
	}
	if seenAt <= mintedAt {
		t.Fatalf("no touch landed (last_seen_at %d, minted %d) — the pin did not exercise a detached write", seenAt, mintedAt)
	}
	log := env.log.String()
	if strings.Contains(log, adminToken) {
		t.Fatalf("the caller's bearer reached a log line through a detached write (M11c):\n%s", lastLines(log, 20))
	}
	if strings.Contains(log, "caller=") {
		t.Fatalf("a detached write logged the caller:\n%s", lastLines(log, 20))
	}
}
