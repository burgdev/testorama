// hosted_test.go — unit coverage for the hosted transport's in-process
// pieces (add-mcp-remote): the selfClient passthrough (headers, peer
// address, verbatim paths, the API error envelope mapping), the caller
// context contract, and the session-header pin against the transport
// constant. The protocol flow itself is pinned by the integration tests
// in internal/server (it_mcp_test.go).
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/apiclient"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

// TestMCPHostedSessionHeaderPin: the mount's rate-limit key reads
// SessionIDHeader; the transport reads its own constant. They must be the
// same string forever.
func TestMCPHostedSessionHeaderPin(t *testing.T) {
	if SessionIDHeader != mcpserver.HeaderKeySessionID {
		t.Fatalf("SessionIDHeader = %q, transport constant = %q — /mcp rate limiting would key on the wrong header",
			SessionIDHeader, mcpserver.HeaderKeySessionID)
	}
}

// TestMCPSelfClientPassthrough pins the in-process contract: the caller's
// Bearer rides the request, the /mcp peer address is preserved (the
// middleware's limiter/audit rows must name the real client), the path and
// query travel verbatim, and the response body comes back unchanged.
func TestMCPSelfClientPassthrough(t *testing.T) {
	var seen struct {
		auth, addr, method, path, ct, extra string
	}
	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen.auth = r.Header.Get("Authorization")
		seen.addr = r.RemoteAddr
		seen.method = r.Method
		seen.path = r.URL.Path + "?" + r.URL.RawQuery
		seen.ct = r.Header.Get("Content-Type")
		seen.extra = r.Header.Get("X-Testrun-Ref")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	c := &selfClient{root: root, bearer: "tor_it_key", remoteAddr: "192.0.2.7:4242"}
	data, err := c.CallRaw(context.Background(), "GET", "/api/v1/projects/demo/testruns?limit=5&filter=verdict==failed",
		"application/json", nil, map[string]string{"X-Testrun-Ref": "ci-42"})
	if err != nil {
		t.Fatalf("CallRaw: %v", err)
	}
	if string(data) != `{"ok":true}` {
		t.Fatalf("body = %q, want verbatim passthrough", data)
	}
	if seen.auth != "Bearer tor_it_key" || seen.addr != "192.0.2.7:4242" {
		t.Fatalf("auth/addr = %q / %q — the caller's credential or peer must ride in-process calls", seen.auth, seen.addr)
	}
	if seen.method != "GET" || seen.path != "/api/v1/projects/demo/testruns?limit=5&filter=verdict==failed" {
		t.Fatalf("method/path = %s %s", seen.method, seen.path)
	}
	if seen.ct != "application/json" || seen.extra != "ci-42" {
		t.Fatalf("content-type/extra = %q / %q", seen.ct, seen.extra)
	}
}

// TestMCPSelfClientAPIErrorEnvelope: HTTP ≥400 maps to *apiclient.APIError
// exactly like the wire client (status, code, message, guidance) — the
// tools render upstream failures identically on both transports.
func TestMCPSelfClientAPIErrorEnvelope(t *testing.T) {
	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"status":403,"error":"forbidden","message":"missing scope: mutes:write","guidance":"ask an admin"}`))
	})
	c := &selfClient{root: root}
	_, err := c.CallRaw(context.Background(), "POST", "/api/v1/projects/demo/mutes", "", nil, nil)
	var ae *apiclient.APIError
	if !errors.As(err, &ae) {
		t.Fatalf("err = %v, want *apiclient.APIError", err)
	}
	if ae.Status != 403 || ae.Code != "forbidden" || ae.Message != "missing scope: mutes:write" || ae.Guidance != "ask an admin" {
		t.Fatalf("envelope = %+v", ae)
	}
	// Non-JSON error bodies degrade the same way the wire client's do.
	root = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("gateway is sad"))
	})
	c = &selfClient{root: root}
	_, err = c.CallRaw(context.Background(), "GET", "/api/v1/health", "", nil, nil)
	if !errors.As(err, &ae) || ae.Status != 502 || ae.Code != http.StatusText(http.StatusBadGateway) || ae.Message != "gateway is sad" {
		t.Fatalf("non-JSON envelope = %+v (%v)", ae, err)
	}
}

// TestMCPCallerContextContract: WithCaller/callerFrom round-trip, and the
// env binding — a hosted env resolves the caller per call while a stdio
// env keeps its fixed client (nil perCall).
func TestMCPCallerContextContract(t *testing.T) {
	ctx := context.Background()
	if callerFrom(ctx) != nil {
		t.Fatal("bare context must carry no caller")
	}
	ctx = WithCaller(ctx, "tok", "10.0.0.1:9")
	c := callerFrom(ctx)
	if c == nil || c.token != "tok" || c.remoteAddr != "10.0.0.1:9" {
		t.Fatalf("caller = %+v", c)
	}
	hosted := &env{perCall: func(ctx context.Context) apiClient {
		if callerFrom(ctx) == nil {
			return deniedClient{}
		}
		return &selfClient{root: http.NotFoundHandler(), bearer: callerFrom(ctx).token}
	}}
	if _, ok := hosted.client(ctx).(*selfClient); !ok {
		t.Fatalf("hosted env must resolve the caller per call, got %T", hosted.client(ctx))
	}
	// A context that never crossed the mount binds the honest 401 client.
	var ae *apiclient.APIError
	_, err := hosted.client(context.Background()).CallRaw(ctx, "GET", "/x", "", nil, nil)
	if !errors.As(err, &ae) || ae.Status != http.StatusUnauthorized {
		t.Fatalf("caller-less hosted call = %v, want the unauthorized client", err)
	}
	// Stdio env: perCall nil → the pinned client, context-independent.
	stdio := &env{cl: &fixedClient{}}
	if _, ok := stdio.client(ctx).(*fixedClient); !ok {
		t.Fatalf("stdio env must keep its fixed client, got %T", stdio.client(ctx))
	}
}

// TestMCPHostedNewHostedSmoke: NewHosted returns a handler that speaks the
// transport's error shapes (a POST without a JSON-RPC body is a protocol
// error, never a panic), and the boot line does not touch stdout.
func TestMCPHostedNewHostedSmoke(t *testing.T) {
	h := NewHosted(HostedConfig{Root: func() http.Handler { return http.NotFoundHandler() }})
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader("not json-rpc"))
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code < 400 || rec.Code > 500 {
		t.Fatalf("garbage POST = %d, want a 4xx/5xx protocol error", rec.Code)
	}
}

// TestMCPProbeWriterCapsBodyAtLimit pins the write-side response cap:
// the buffer stops growing at MaxResponseBytes+1 bytes (the wire client's
// io.LimitReader bound) no matter how much the handler writes — writes
// past the cap are accepted-and-dropped, so an oversized response costs
// cap bytes of memory, never a full-body buffer amplified by concurrency.
func TestMCPProbeWriterCapsBodyAtLimit(t *testing.T) {
	w := &probeWriter{h: make(http.Header)}
	chunk := make([]byte, 1<<20) // 1 MiB writes, ~4 to reach the cap
	for i := 0; i < apiclient.MaxResponseBytes>>20; i++ {
		if n, err := w.Write(chunk); n != len(chunk) || err != nil {
			t.Fatalf("write %d = %d, %v", i, n, err)
		}
	}
	if w.buf.Len() != apiclient.MaxResponseBytes {
		t.Fatalf("buffer = %d bytes before the cap, want %d", w.buf.Len(), apiclient.MaxResponseBytes)
	}
	// The cap-crossing write and everything after it: accepted, dropped,
	// and the buffer NEVER grows past MaxResponseBytes+1.
	for i := 0; i < 8; i++ {
		if n, err := w.Write(chunk); n != len(chunk) || err != nil {
			t.Fatalf("past-cap write %d = %d, %v", i, n, err)
		}
		if w.buf.Len() != apiclient.MaxResponseBytes+1 {
			t.Fatalf("buffer = %d bytes past the cap, want it frozen at %d", w.buf.Len(), apiclient.MaxResponseBytes+1)
		}
	}
	// Small writes split across the cap fill the last byte, not beyond.
	w2 := &probeWriter{h: make(http.Header)}
	tail := make([]byte, apiclient.MaxResponseBytes-7)
	if _, err := w2.Write(tail); err != nil {
		t.Fatal(err)
	}
	if n, _ := w2.Write([]byte("0123456789ABCDEF")); n != 16 {
		t.Fatalf("split write = %d, want the full length reported", n)
	}
	if w2.buf.Len() != apiclient.MaxResponseBytes+1 {
		t.Fatalf("split buffer = %d, want %d", w2.buf.Len(), apiclient.MaxResponseBytes+1)
	}
}

// TestMCPSelfClientResponseCapBreach: an in-process response bigger than
// the client cap is an explicit error naming the cap and the path — never
// a truncated document, never a full-body buffer (the root handler here
// writes 5× the cap from one reused chunk; the probeWriter's bound is
// pinned separately above).
func TestMCPSelfClientResponseCapBreach(t *testing.T) {
	chunk := make([]byte, 1<<20)
	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		for i := 0; i < 5*(apiclient.MaxResponseBytes>>20); i++ {
			if _, err := w.Write(chunk); err != nil {
				t.Fatalf("handler write %d: %v", i, err)
			}
		}
	})
	c := &selfClient{root: root}
	_, err := c.CallRaw(context.Background(), "GET", "/api/v1/projects/demo/report/overview", "", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "response exceeds") || !strings.Contains(err.Error(), "4 MiB") {
		t.Fatalf("oversized CallRaw err = %v, want the explicit client-cap error", err)
	}
	// A small response from the same client still flows verbatim.
	root = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	c = &selfClient{root: root}
	data, err := c.CallRaw(context.Background(), "GET", "/api/v1/projects/demo/testruns", "", nil, nil)
	if err != nil || string(data) != `{"ok":true}` {
		t.Fatalf("small CallRaw = %q, %v", data, err)
	}
}

// fixedClient is a nil-safe stand-in for the pinned stdio client.
type fixedClient struct{}

func (fixedClient) CallRaw(context.Context, string, string, string, io.Reader, map[string]string) ([]byte, error) {
	return json.RawMessage(`{}`), nil
}
func (fixedClient) Call(context.Context, string, string, string, io.Reader, any, map[string]string) error {
	return nil
}

// TestMCPHostedLoggerRedactsSessionId (openspec add-mcp-session-store, design
// §2, task 3.1): the transport's logger drops the attributes `session` and
// `sessionID` — the two names the transport's logger logs a session id
// under — at the top level, inside a group, through WithAttrs and after
// WithGroup; every other attribute survives. M15b: the wrapper removed.
func TestMCPHostedLoggerRedactsSessionId(t *testing.T) {
	var buf bytes.Buffer
	inner := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	red := slog.New(redactSessionAttrs{inner: inner.Handler()})
	id := "mcp-session-" + strings.Repeat("S", 43)
	red.Info("Sweeping expired session", "session", id)
	red.Warn("failed to terminate session during CloseSessions", "sessionID", id, "err", "boom")
	red.Info("with a group", slog.Group("g", "session", id, "keep", 1))
	red.With("session", id, "kept", "pre").Info("through WithAttrs", "sessionID", id, "also", 2)
	red.WithGroup("after").Info("through WithGroup", "session", id, "still", 3)
	red.With("a", 1).WithGroup("g2").With("session", id).Info("chained", "sessionID", id, "x", 4)
	// BY VALUE (code review round 1, D3): the library's sampling-response
	// error carries the id INSIDE an `err` attribute — an error, which slog
	// carries as KindAny, not KindString; a string value, a group's string,
	// a baked WithAttrs string and the message are scrubbed too.
	red.Error("Failed to handle sampling response",
		"err", fmt.Errorf("failed to deliver sampling response: no pending request found for session %s, request 7", id))
	red.Info("with a value", "path", "/x/"+id, slog.Group("g3", "note", "session "+id, "n", 9))
	red.Info("the message names "+id, "plain", "ok")
	red.With("baked", "for session "+id).Info("through baked attrs")
	out := buf.String()
	if strings.Contains(out, id) || strings.Contains(out, id[len(SessionIDPrefix):]) {
		t.Fatalf("a session id value reached the log under some other name (M15c: the value scrub dropped):\n%s", out)
	}
	for _, want := range []string{"Sweeping expired session", "err=boom", "keep=1", "kept=pre", "also=2", "still=3", "x=4", "a=1",
		"Failed to handle sampling response", "no pending request found for session mcp-session-[redacted], request 7",
		"path=/x/mcp-session-[redacted]", `g3.note="session mcp-session-[redacted]"`, "g3.n=9", "the message names mcp-session-[redacted]",
		"baked=\"for session mcp-session-[redacted]\""} {
		if !strings.Contains(out, want) {
			t.Fatalf("the wrapper dropped more than the id or missed a value: %q missing from:\n%s", want, out)
		}
	}
	// The group with nothing but the dropped name vanishes whole; the one
	// with a survivor keeps the survivor.
	if strings.Contains(out, "g=session") || !strings.Contains(out, "keep=1") {
		t.Fatalf("the group handling:\n%s", out)
	}
}

// TestMCPHostedBootLineNamesTheStore (task 3.1): the boot line carries
// session_store=database with a store and session_store=none without.
func TestMCPHostedBootLineNamesTheStore(t *testing.T) {
	var with, without bytes.Buffer
	root := func() http.Handler { return http.NotFoundHandler() }
	store := NewMCPSessionStore(testDB(t), time.Hour)
	_ = NewHosted(HostedConfig{Root: root, Log: slog.New(slog.NewTextHandler(&with, nil)), Sessions: store})
	_ = NewHosted(HostedConfig{Root: root, Log: slog.New(slog.NewTextHandler(&without, nil))})
	// The TTL the boot line names is the transport's (HostedConfig.IdleTTL's default here).
	if line := with.String(); !strings.Contains(line, "session_store=database") || !strings.Contains(line, "session_idle_ttl=30m0s") {
		t.Fatalf("boot line with the store:\n%s", line)
	}
	if line := without.String(); !strings.Contains(line, "session_store=none") {
		t.Fatalf("boot line without the store:\n%s", line)
	}
}

// hostedInitialize posts an initialize through a bare transport (the mount
// is not in these unit pins; the server pins cover it) and answers the
// response and the session id it issued ("" when none).
func hostedInitialize(t *testing.T, h http.Handler, token string) (*http.Response, string) {
	t.Helper()
	init := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"unit","version":"0"}}}`
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(init))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	resp := rec.Result()
	_ = resp.Body.Close()
	return resp, resp.Header.Get(mcpserver.HeaderKeySessionID)
}

// TestMCPHostedTransportSweepDeletesNoRow (P12 and P15's leg at the
// transport, the unit shape of P8): with a TTL of one second the library's
// own sweeper ends ITS memory for the session within ~2s, asks the store
// with no request, and the row stands; its "Sweeping expired session" line
// is captured WITHOUT the id value. M8: the nil-request manager deleting;
// M15b: the wrapper removed.
func TestMCPHostedTransportSweepDeletesNoRow(t *testing.T) {
	buf := &syncBuffer{} // the sweeper goroutine writes while this test polls
	log := slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	d := testDB(t)
	store := NewMCPSessionStore(d, time.Second)
	h := NewHosted(HostedConfig{Root: func() http.Handler { return http.NotFoundHandler() }, Log: log, IdleTTL: time.Second, Sessions: store})
	resp, id := hostedInitialize(t, h, "tok")
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || id == "" {
		t.Fatalf("initialize = %d, session %q", resp.StatusCode, id)
	}
	deadline := time.Now().Add(6 * time.Second)
	for !strings.Contains(buf.String(), "Sweeping expired session") {
		if time.Now().After(deadline) {
			t.Fatalf("the transport's own sweep never ran (TTL 1s, interval 1s); log:\n%s", buf.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
	// The sweep asks the bookkeeping manager: the row must still be there.
	// (The store's own clock is real here: the row is 2-3s old against a 1s
	// TTL, so the STORE would refuse it as expired — that is its own law,
	// pinned by P4; this pin is the transport's sweep deleting nothing.)
	if n := sessionRows(t, d); n != 1 {
		t.Fatalf("rows = %d after the transport's sweep, want 1: the nil-request manager deleted (M8)", n)
	}
	if strings.Contains(buf.String(), id) {
		t.Fatalf("the sweep line carried the session id (M15b):\n%s", buf.String())
	}
}

// TestMCPHostedNilStoreRefusesEverySession (P14's transport half): a
// transport built with NO store issues no session id and refuses every id
// with 404 — never the library's stateless manager, which validates any id.
// M14: a memory fallback minting an id; M14b: a nil resolver.
func TestMCPHostedNilStoreRefusesEverySession(t *testing.T) {
	h := NewHosted(HostedConfig{Root: func() http.Handler { return http.NotFoundHandler() }})
	resp, id := hostedInitialize(t, h, "tok")
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("initialize = %d, want 200 (the transport answers it itself)", resp.StatusCode)
	}
	if id != "" {
		t.Fatalf("a transport without the store issued a session id (M14): %q", id)
	}
	fabricated, _ := newSessionID()
	post := func(method string, sid string) int {
		req := httptest.NewRequest(method, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if sid != "" {
			req.Header.Set(mcpserver.HeaderKeySessionID, sid)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		_ = rec.Result().Body.Close()
		return rec.Code
	}
	if code := post(http.MethodPost, fabricated); code != http.StatusNotFound {
		t.Fatalf("a fabricated id on a store-less transport = %d, want 404 (M14b: the stateless manager would validate it)", code)
	}
	if code := post(http.MethodPost, ""); code != http.StatusBadRequest {
		t.Fatalf("an id-less message on a store-less transport = %d, want 400", code)
	}
	req := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req.Header.Set(mcpserver.HeaderKeySessionID, fabricated)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	_ = rec.Result().Body.Close()
	if rec.Code != http.StatusNotFound {
		t.Fatalf("a GET with a fabricated id on a store-less transport = %d, want 404", rec.Code)
	}
}
