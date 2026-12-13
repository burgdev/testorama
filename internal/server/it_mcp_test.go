// Hosted /mcp integration tests (openspec add-mcp-remote slice 1): the
// Streamable HTTP endpoint end-to-end through the REAL handler stack —
// the pre-handshake auth gate (401 + WWW-Authenticate mirrors the API's
// own middleware response), the initialize handshake with SSE framing and
// session-id issuance, tools/list, tools/call executing IN-PROCESS with
// the caller's principal (a viewer PAT's write is refused by the API's
// scope middleware, not by MCP), session termination, credential
// revocation mid-session, and the per-session rate bucket.
package server_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	testomcp "github.com/burgdev/testorama/internal/mcp"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

// newMCPEnv boots the full server like newAuthEnv but with the pre-auth
// per-IP limiter disabled — the /mcp plane's OWN per-session bucket is the
// rate limiter under test here, and the auth probe crossing the middleware
// would otherwise trip the shared 120/min IP bucket first (the production
// posture is both; this isolates the plane's).
func newMCPEnv(t *testing.T, opts func(*config.Config)) *authEnv {
	return newMCPEnvIPRate(t, opts, -1)
}

// newMCPEnvIPRate is newMCPEnv with an explicit pre-auth per-IP limiter
// setting (same semantics as server.Options.IPRatePerMin: 0 = the default
// auth.DefaultIPPerMin, negative = off).
func newMCPEnvIPRate(t *testing.T, opts func(*config.Config), ipRatePerMin int) *authEnv {
	t.Helper()
	return newMCPEnvOpts(t, opts, server.Options{IPRatePerMin: ipRatePerMin})
}

// newMCPEnvOpts is newMCPEnv with explicit server.Options (e.g. tiny
// IPRatePerMin / MCPSessionRatePerMin caps for load-independent rate tests).
func newMCPEnvOpts(t *testing.T, opts func(*config.Config), srvOpts server.Options) *authEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, dir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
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
	if opts != nil {
		opts(cfg)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(dir + "/objects"),
	})
	srv := server.NewWithOptions(cfg, d, st, svc, nil, srvOpts)
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	e := &authEnv{ts: ts, dbh: d, client: ts.Client(), t: t, srv: srv}
	// FIRST-USER BOOTSTRAP ABSORBER (add-rbac-model — the newAuthEnv
	// comment): without it this env's "viewer" fixtures would be the
	// forced instance_admin+owner of the empty install, and the PAT
	// ceiling's instance-admin early-return would mint WILDCARD tokens
	// (observed: the viewer-scope MCP probe reached the resource).
	// 503 = login-unavailable, the none-mode env (the newAuthEnv law:
	// no user plane, no bootstrap to absorb).
	if status, _, body := e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "mcp.installer", "password": "password-one"}), nil); status != http.StatusCreated && status != http.StatusServiceUnavailable {
		t.Fatalf("mcp bootstrap absorber: %d %v", status, body)
	}
	return e
}

// TestMCPHostedAuthGate: the mount authenticates BEFORE the MCP handshake
// and its failure responses ARE the auth middleware's (401 +
// WWW-Authenticate; the query-string key rejection; GET streams gated
// too). An unauthenticated client never reaches the JSON-RPC layer.
func TestMCPHostedAuthGate(t *testing.T) {
	t.Parallel()
	e := newMCPEnv(t, nil)

	// No credential: 401 + WWW-Authenticate, the middleware's own body.
	status, hdr, body := e.call("POST", "/mcp", "",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`), nil)
	if status != http.StatusUnauthorized || body["error"] != "unauthorized" {
		t.Fatalf("unauthenticated POST /mcp = %d %v, want 401 unauthorized", status, body)
	}
	if hdr.Get("WWW-Authenticate") != `Bearer realm="testorama"` {
		t.Fatalf("WWW-Authenticate = %q, want the API's Bearer challenge", hdr.Get("WWW-Authenticate"))
	}

	// Unknown credential: same honest 401.
	status, _, body = e.call("POST", "/mcp", "tor_totally_bogus",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`), nil)
	if status != http.StatusUnauthorized || body["error"] != "unauthorized" {
		t.Fatalf("bogus-token POST /mcp = %d %v, want 401", status, body)
	}

	// Keys never travel in query strings — the middleware's rejection,
	// not a handshake.
	status, _, body = e.call("POST", "/mcp?api_key=tor_leaked", adminToken, nil, nil)
	if status != http.StatusBadRequest || body["error"] != "key-in-query-string" {
		t.Fatalf("key-in-query POST /mcp = %d %v, want 400 key-in-query-string", status, body)
	}

	// The listening stream (GET) is gated before the transport too.
	req, _ := http.NewRequest("GET", e.ts.URL+"/mcp", nil)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET /mcp = %d, want 401", resp.StatusCode)
	}
}

// TestMCPHostedHandshakeAndTools: initialize over the wire (SSE framing +
// session id), tools/list pinned to the shared inventory, and a tools/call
// executing in-process with the caller's credential.
func TestMCPHostedHandshakeAndTools(t *testing.T) {
	t.Parallel()
	e := newMCPEnv(t, nil)

	// Seed one run so tools/call has data to return.
	status, _, _ := e.admin("POST", "/api/v1/projects/demo/testruns",
		jsonBody(t, map[string]string{"external_ref": "mcp-it-1", "title": "MCP IT run"}))
	if status != http.StatusCreated {
		t.Fatalf("seed testrun = %d", status)
	}

	// Raw initialize: SSE response framing + the session id handshake.
	init := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{` +
		`"protocolVersion":"2026-07-28","capabilities":{},` +
		`"clientInfo":{"name":"it","version":"0"}}}`
	req, _ := http.NewRequest("POST", e.ts.URL+"/mcp", strings.NewReader(init))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("initialize = %d: %s", resp.StatusCode, raw)
	}
	// The Streamable HTTP spec allows a single-result POST to answer
	// either application/json or an SSE stream — both shapes must carry
	// the JSON-RPC result with the server info.
	framed := string(raw)
	ct := resp.Header.Get("Content-Type")
	switch {
	case strings.Contains(ct, "text/event-stream"):
		if !strings.Contains(framed, "data:") || !strings.Contains(framed, `"serverInfo"`) {
			t.Fatalf("SSE initialize lacks data framing of the result: %s", framed)
		}
	case strings.Contains(ct, "application/json"):
		if !strings.Contains(framed, `"serverInfo"`) {
			t.Fatalf("JSON initialize lacks the result: %s", framed)
		}
	default:
		t.Fatalf("initialize content-type = %q, want application/json or text/event-stream", ct)
	}
	if sid := resp.Header.Get(testomcp.SessionIDHeader); sid == "" {
		t.Fatal("initialize must issue the session id header")
	}

	// The listening stream (GET) is the contractual SSE surface: with a
	// live session it answers text/event-stream and stays open.
	req, _ = http.NewRequest("GET", e.ts.URL+"/mcp", nil)
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set(testomcp.SessionIDHeader, resp.Header.Get(testomcp.SessionIDHeader))
	stream, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = stream.Body.Close() // closed at once: the listening stream stays open server-side, a defer would hold it through the full-client flow below; the stream was never read, the error has no meaning
	if stream.StatusCode != http.StatusOK || !strings.Contains(stream.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("listening stream = %d %q, want 200 text/event-stream",
			stream.StatusCode, stream.Header.Get("Content-Type"))
	}

	// Full client flow: initialize → tools/list → tools/call.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c, err := client.NewStreamableHttpClient(e.ts.URL+"/mcp",
		transport.WithHTTPHeaders(map[string]string{"Authorization": "Bearer " + adminToken}))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var ireq mcp.InitializeRequest
	ireq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	ireq.Params.ClientInfo = mcp.Implementation{Name: "testorama-it", Version: "0"}
	if _, err := c.Initialize(ctx, ireq); err != nil {
		t.Fatalf("client initialize: %v", err)
	}
	lt, err := c.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	if len(lt.Tools) != len(testomcp.ToolInventory) {
		t.Fatalf("tools/list = %d tools, want the shared %d-tool inventory", len(lt.Tools), len(testomcp.ToolInventory))
	}
	got := map[string]bool{}
	for _, tl := range lt.Tools {
		got[tl.Name] = true
	}
	for _, want := range testomcp.ToolInventory {
		if !got[want] {
			t.Fatalf("tools/list missing %q", want)
		}
	}

	// tools/call rides the caller's credential in-process: the admin
	// token reads the seeded run back through the real query plane.
	res, err := c.CallTool(ctx, mcp.CallToolRequest{Params: mcp.CallToolParams{
		Name:      "list_testruns",
		Arguments: map[string]any{"project": "demo", "limit": 5},
	}})
	if err != nil {
		t.Fatalf("tools/call list_testruns: %v", err)
	}
	if res.IsError {
		t.Fatalf("list_testruns failed: %+v", res.Content)
	}
	if txt := toolText(t, res); !strings.Contains(txt, "mcp-it-1") {
		t.Fatalf("list_testruns did not return the seeded run: %s", txt)
	}
}

// TestMCPHostedCallerScopesEnforced: a viewer PAT's tools/call is refused
// BY THE API's scope middleware (403 naming the missing scope), while the
// same call with an unrestricted credential passes the scope check and
// fails on the resource instead — proof the tools/call executes with the
// caller's principal, not the server's. The folded JWT leg (formerly the
// deleted TestMCPOIDCScopeParity) proves the parity half: an OIDC-mapped
// viewer's tool calls get the SAME verdict a viewer PAT gets — no new
// permission model behind the JWT lane.
func TestMCPHostedCallerScopesEnforced(t *testing.T) {
	t.Parallel()
	e := newMCPEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	uid := apiCreateUser(t, e, "mcp.viewer", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	sessionTok := loginAs(t, e, "mcp.viewer", "password-one")
	status, _, body := e.call("POST", "/api/v1/me/tokens", sessionTok,
		jsonBody(t, map[string]any{"name": "mcp-it"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("mint PAT = %d %v", status, body)
	}
	pat, _ := body["token"].(string)
	if pat == "" {
		t.Fatalf("mint PAT returned no token: %v", body)
	}

	mcpCall := func(token, tool string, args map[string]any) (*mcp.CallToolResult, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		c, err := client.NewStreamableHttpClient(e.ts.URL+"/mcp",
			transport.WithHTTPHeaders(map[string]string{"Authorization": "Bearer " + token}))
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		var ireq mcp.InitializeRequest
		ireq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
		ireq.Params.ClientInfo = mcp.Implementation{Name: "testorama-it", Version: "0"}
		if _, err := c.Initialize(ctx, ireq); err != nil {
			return nil, fmt.Errorf("initialize: %w", err)
		}
		return c.CallTool(ctx, mcp.CallToolRequest{Params: mcp.CallToolParams{
			Name: tool, Arguments: args,
		}})
	}

	// The viewer PAT reads (read:* covers testruns:read)…
	res, err := mcpCall(pat, "list_testruns", map[string]any{"project": "alpha", "limit": 3})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("viewer list_testruns failed: %+v", res.Content)
	}
	// …and its write is refused by the scope middleware, surfaced as a
	// tool error carrying the API's own message and guidance.
	res, err = mcpCall(pat, "confirm_suggestion",
		map[string]any{"project": "alpha", "id": "s-does-not-exist", "note": "it"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Fatalf("viewer confirm_suggestion unexpectedly succeeded: %+v", res.Content)
	}
	if txt := toolText(t, res); !strings.Contains(txt, "missing scope: triage:write") {
		t.Fatalf("viewer confirm_suggestion error lacks the scope verdict: %s", txt)
	}
	// The same call with an unrestricted credential passes the scope
	// check and fails on the resource instead (404, not 403).
	res, err = mcpCall(adminToken, "confirm_suggestion",
		map[string]any{"project": "alpha", "id": "s-does-not-exist", "note": "it"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError || !strings.Contains(toolText(t, res), "404") {
		t.Fatalf("admin confirm_suggestion = %+v — want the resource 404 (scope passed)", res.Content)
	}

	// SCOPE PARITY (folded from TestMCPOIDCScopeParity): an OIDC-mapped
	// viewer gets exactly the PAT viewer's verdicts on the same surface —
	// reads pass, writes carry the same missing-scope refusal.
	idp := newJwksIdp(t)
	eJWT := newMCPOIDCEnv(t, idp, "")
	seedProj(t, eJWT.dbh, "alpha")
	uidJ := apiCreateUserWithEmail(t, eJWT, "mcp.jwtviewer", "jwtviewer@example.com", "password-one")
	apiSetRole(t, eJWT, "/api/v1/admin/users/"+uidJ+"/roles/alpha", "viewer", "")
	jwt := idp.mint(t, "sub-jwt-viewer", "jwtviewer@example.com", nil)

	mcpCallJWT := func(tool string, args map[string]any) *mcp.CallToolResult {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		c, cerr := client.NewStreamableHttpClient(eJWT.ts.URL+"/mcp",
			transport.WithHTTPHeaders(map[string]string{"Authorization": "Bearer " + jwt}))
		if cerr != nil {
			t.Fatal(cerr)
		}
		defer c.Close()
		var ireq mcp.InitializeRequest
		ireq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
		ireq.Params.ClientInfo = mcp.Implementation{Name: "testorama-oidc-it", Version: "0"}
		if _, ierr := c.Initialize(ctx, ireq); ierr != nil {
			t.Fatalf("initialize: %v", ierr)
		}
		cres, cerr2 := c.CallTool(ctx, mcp.CallToolRequest{Params: mcp.CallToolParams{Name: tool, Arguments: args}})
		if cerr2 != nil {
			t.Fatal(cerr2)
		}
		return cres
	}
	// Read passes (the org viewer floor).
	if res := mcpCallJWT("list_testruns", map[string]any{"project": "alpha", "limit": 3}); res.IsError {
		t.Fatalf("JWT viewer list_testruns failed: %+v", res.Content)
	}
	// Write is refused by the API's scope middleware — the same verdict a
	// viewer PAT receives.
	resJ := mcpCallJWT("confirm_suggestion", map[string]any{"project": "alpha", "id": "s-none", "note": "it"})
	if !resJ.IsError {
		t.Fatalf("JWT viewer confirm_suggestion unexpectedly succeeded: %+v", resJ.Content)
	}
	if txt := toolText(t, resJ); !strings.Contains(txt, "missing scope: triage:write") {
		t.Fatalf("JWT scope verdict differs from the PAT's: %s", txt)
	}
}

// TestMCPHostedSessionLifecycle: DELETE terminates the session; the next
// POST with the dead session id is refused with 404.
func TestMCPHostedSessionLifecycle(t *testing.T) {
	t.Parallel()
	e := newMCPEnv(t, nil)
	sid := mcpInitializeRaw(t, e, adminToken)

	req, _ := http.NewRequest("DELETE", e.ts.URL+"/mcp", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set(testomcp.SessionIDHeader, sid)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		t.Fatalf("DELETE /mcp = %d, want 2xx session termination", resp.StatusCode)
	}

	status, _, _ := e.call("POST", "/mcp", adminToken,
		strings.NewReader(`{"jsonrpc":"2.0","id":9,"method":"tools/list","params":{}}`),
		map[string]string{testomcp.SessionIDHeader: sid, "Content-Type": "application/json",
			"Accept": "application/json, text/event-stream"})
	if status != http.StatusNotFound {
		t.Fatalf("tools/list on terminated session = %d, want 404", status)
	}
}

// TestMCPHostedRevocationIsImmediate: a revoked PAT fails the NEXT /mcp
// request even mid-session — every request re-resolves the credential,
// exactly like the REST API.
func TestMCPHostedRevocationIsImmediate(t *testing.T) {
	t.Parallel()
	e := newMCPEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	uid := apiCreateUser(t, e, "mcp.editor", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	sessionTok := loginAs(t, e, "mcp.editor", "password-one")
	status, _, body := e.call("POST", "/api/v1/me/tokens", sessionTok,
		jsonBody(t, map[string]any{"name": "mcp-rev"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("mint PAT = %d %v", status, body)
	}
	pat, _ := body["token"].(string)
	data, _ := body["data"].(map[string]any)
	patID, _ := data["id"].(string)

	mcpInitializeRaw(t, e, pat) // a live session exists…

	status, _, _ = e.call("DELETE", "/api/v1/me/tokens/"+patID, sessionTok, nil, nil)
	if status != http.StatusNoContent && status != http.StatusOK {
		t.Fatalf("revoke PAT = %d", status)
	}
	status, _, body = e.call("POST", "/mcp", pat,
		strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`),
		map[string]string{"Content-Type": "application/json", "Accept": "application/json, text/event-stream"})
	if status != http.StatusUnauthorized || body["error"] != "unauthorized" {
		t.Fatalf("revoked PAT on /mcp = %d %v, want 401 unauthorized", status, body)
	}
}

// TestMCPHostedSessionRateLimit: the per-session bucket refuses a runaway
// session with 429 + Retry-After + rate-limited envelope — keyed on the
// session id once the handshake issued one, leaving sibling sessions
// unthrottled. Uses a tiny configured cap (MCPSessionRatePerMin: 6, N=12,
// refill 0.10 req/s, 12-request cliff 0.20 req/s — 100x lower than the
// old 240/min N=300 20.0 req/s cliff and 247x below the 49.5 req/s
// 1-core-contended reading; production default 240/min is pinned at a
// frozen clock by TestMCPSessionRateLimitDefaultZeroUses240).
func TestMCPHostedSessionRateLimit(t *testing.T) {
	t.Parallel()
	const capPerMin = 6
	const floodN = 12
	e := newMCPEnvOpts(t, nil, server.Options{
		IPRatePerMin:         -1,
		MCPSessionRatePerMin: capPerMin,
	})
	sid1 := mcpInitializeRaw(t, e, adminToken)

	codes := map[int]int{}
	okCount := 0
	start := time.Now()
	for i := range floodN {
		status, hdr, body := e.call("POST", "/mcp", adminToken,
			strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`),
			map[string]string{
				testomcp.SessionIDHeader: sid1,
				"Content-Type":           "application/json",
				"Accept":                 "application/json, text/event-stream",
			})
		codes[status]++
		switch {
		case status == http.StatusTooManyRequests:
			ra, perr := strconv.Atoi(hdr.Get("Retry-After"))
			if perr != nil || ra <= 0 {
				t.Fatalf("429 missing positive integer Retry-After header, got %q", hdr.Get("Retry-After"))
			}
			if body["error"] != "rate-limited" || body["message"] != "MCP session rate limit exceeded" {
				t.Fatalf("429 shape = %v, want error=rate-limited message='MCP session rate limit exceeded'", body)
			}
		case status >= 200 && status < 300:
			okCount++
		default:
			t.Fatalf("request %d: unexpected %d %v", i, status, body)
		}
	}
	elapsed := time.Since(start)
	t.Logf("mcp session rate (%d/min, N=%d): elapsed=%v rate=%.2f req/s codes=%v",
		capPerMin, floodN, elapsed.Round(time.Millisecond), float64(floodN)/elapsed.Seconds(), codes)
	if codes[http.StatusTooManyRequests] == 0 {
		t.Fatalf("%d requests in session %s never hit the %d/min bucket: %v", floodN, sid1, capPerMin, codes)
	}
	if okCount < capPerMin {
		t.Fatalf("session %s did not admit full burst (%d) before 429: %v", sid1, capPerMin, codes)
	}
	if okCount+codes[http.StatusTooManyRequests] != floodN {
		t.Fatalf("unexpected status tally: %v", codes)
	}

	// Per-session isolation: while sid1 is exhausted, a fresh session sid2
	// initializes cleanly (initialize keys on ip:, only 2 calls <= cap 6)
	// and its own session bucket is unthrottled.
	sid2 := mcpInitializeRaw(t, e, adminToken)
	status2, _, body2 := e.call("POST", "/mcp", adminToken,
		strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`),
		map[string]string{
			testomcp.SessionIDHeader: sid2,
			"Content-Type":           "application/json",
			"Accept":                 "application/json, text/event-stream",
		})
	if status2 < 200 || status2 >= 300 {
		t.Fatalf("sibling session %s throttled while %s exhausted: %d %v", sid2, sid1, status2, body2)
	}
}

// TestMCPHostedPreAuthRateLimitReplay: an unauthenticated flood of /mcp
// requests from one client IP trips the AUTH MIDDLEWARE's pre-auth per-IP
// bucket — NOT the plane's session bucket — and /mcp replays the
// middleware's 429 verbatim (status, positive Retry-After, pre-auth error
// envelope) while leaving a second client IP unthrottled.
//
// Configures tiny caps preserving the production asymmetry
// IPRatePerMin (8) > MCPSessionRatePerMin (4) (mirroring 600 > 240 so
// inverting gate order in handleMCP trips the session bucket on request 5
// and reds immediately; N=16, refill 0.133 req/s, 16-request cliff
// 0.267 req/s — 1,162x lower than the old 600/min N=620 310.0 req/s cliff
// and 185x below the 49.4 req/s 1-core-contended reading). Routing via
// TrustedProxies + X-Forwarded-For also isolates the test IP from the
// 127.0.0.1 bootstrap call in newMCPEnvOpts.
func TestMCPHostedPreAuthRateLimitReplay(t *testing.T) {
	t.Parallel()
	const ipCapPerMin = 8
	const sessionCapPerMin = 4
	const floodN = 16
	const ipA = "198.51.100.10"
	const ipB = "198.51.100.20"

	e := newMCPEnvOpts(t, func(c *config.Config) {
		c.TrustedProxies = []string{"127.0.0.1/32", "::1/128"}
	}, server.Options{
		IPRatePerMin:         ipCapPerMin,
		MCPSessionRatePerMin: sessionCapPerMin,
	})

	codes := map[int]int{}
	start := time.Now()
	for i := range floodN {
		status, hdr, body := e.call("POST", "/mcp", "",
			strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`),
			map[string]string{
				"Content-Type":    "application/json",
				"Accept":          "application/json, text/event-stream",
				"X-Forwarded-For": ipA,
			})
		codes[status]++
		switch status {
		case http.StatusTooManyRequests:
			if body["error"] != "rate-limited" || body["message"] != "per-IP rate limit exceeded" {
				t.Fatalf("429 body = %v — want the middleware's pre-auth shape verbatim", body)
			}
			ra, perr := strconv.Atoi(hdr.Get("Retry-After"))
			if perr != nil || ra <= 0 {
				t.Fatalf("replayed 429 lacks positive integer Retry-After header, got %q", hdr.Get("Retry-After"))
			}
		case http.StatusUnauthorized:
			// expected before the pre-auth bucket trips
		default:
			t.Fatalf("request %d: unexpected %d %v (want 401 until the bucket trips)", i, status, body)
		}
	}
	elapsed := time.Since(start)
	t.Logf("mcp pre-auth replay (%d/min > session %d/min, N=%d): elapsed=%v rate=%.2f req/s codes=%v",
		ipCapPerMin, sessionCapPerMin, floodN, elapsed.Round(time.Millisecond), float64(floodN)/elapsed.Seconds(), codes)
	if codes[http.StatusTooManyRequests] == 0 {
		t.Fatalf("%d requests from %s never tripped the pre-auth bucket (%d/min): %v", floodN, ipA, ipCapPerMin, codes)
	}
	if codes[http.StatusUnauthorized] < ipCapPerMin {
		t.Fatalf("pre-auth flood did not admit full burst (%d) before 429 (gate order inverted?): %v", ipCapPerMin, codes)
	}
	if codes[http.StatusUnauthorized]+codes[http.StatusTooManyRequests] != floodN {
		t.Fatalf("unexpected status tally: %v", codes)
	}

	// Cross-IP isolation: while ipA is throttled, ipB still reaches authn (401).
	statusB, _, bodyB := e.call("POST", "/mcp", "",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`),
		map[string]string{
			"Content-Type":    "application/json",
			"Accept":          "application/json, text/event-stream",
			"X-Forwarded-For": ipB,
		})
	if statusB != http.StatusUnauthorized {
		t.Fatalf("bystander IP %s = %d %v, want 401 (must not share %s's exhausted bucket)", ipB, statusB, bodyB, ipA)
	}
}

// mcpInitializeRaw performs the raw initialize handshake and returns the
// issued session id.
func mcpInitializeRaw(t *testing.T, e *authEnv, token string) string {
	t.Helper()
	init := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{` +
		`"protocolVersion":"2026-07-28","capabilities":{},` +
		`"clientInfo":{"name":"it","version":"0"}}}`
	req, _ := http.NewRequest("POST", e.ts.URL+"/mcp", strings.NewReader(init))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drainBody(resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("initialize = %d", resp.StatusCode)
	}
	sid := resp.Header.Get(testomcp.SessionIDHeader)
	if sid == "" {
		t.Fatal("initialize issued no session id")
	}
	return sid
}

// toolText extracts the first text content of a tool result.
func toolText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	for _, c := range res.Content {
		if tc, ok := c.(mcp.TextContent); ok {
			return tc.Text
		}
	}
	t.Fatalf("tool result carries no text content: %+v", res.Content)
	return ""
}
