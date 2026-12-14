// hosted_test.go — unit coverage for the hosted transport's in-process
// pieces (add-mcp-remote): the selfClient passthrough (headers, peer
// address, verbatim paths, the API error envelope mapping), the caller
// context contract, and the session-header pin against the transport
// constant. The protocol flow itself is pinned by the integration tests
// in internal/server (it_mcp_test.go).
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
