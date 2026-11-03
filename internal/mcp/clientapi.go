// clientapi.go — the transport-facing client contract (add-mcp-remote):
// tools reach the API through apiClient, and the two transports bind it
// differently — stdio pins ONE *apiclient.Client (flags/env → one origin,
// one key, fixed at process start), while the hosted /mcp endpoint
// resolves it PER REQUEST from the caller's context so every tool call
// travels the server's own auth middleware with the /mcp caller's Bearer
// (the same scope enforcement as the REST API, re-checked per call).
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/burgdev/testorama/internal/apiclient"
)

// apiClient is the slice of the apiclient surface the tools use (the
// concrete *apiclient.Client satisfies it structurally; the hosted
// transport binds the in-process client below). Wire behavior — APIError
// on HTTP ≥400, the response-size cap, verbatim JSON bodies — is the same
// either way, so a tool cannot tell which transport executed it.
type apiClient interface {
	CallRaw(ctx context.Context, method, path, contentType string,
		body io.Reader, extra map[string]string) ([]byte, error)
	Call(ctx context.Context, method, path, contentType string,
		body io.Reader, out any, extra map[string]string) error
}

// caller carries one /mcp request's credential and peer address into tool
// execution. The mount (internal/server routes_mcp.go) binds it AFTER the
// auth gate resolved the principal; the hosted env turns it into a
// per-call client.
type caller struct {
	token      string // the caller's Bearer credential ("" in auth mode none)
	remoteAddr string // the /mcp peer address (limiter/audit fidelity)
}

type callerKey struct{}

// WithCaller binds the /mcp caller into ctx (idempotent: the latest wins).
func WithCaller(ctx context.Context, token, remoteAddr string) context.Context {
	return context.WithValue(ctx, callerKey{}, &caller{token: token, remoteAddr: remoteAddr})
}

// callerFrom unwraps the caller (nil when ctx never crossed a /mcp mount).
func callerFrom(ctx context.Context) *caller {
	c, _ := ctx.Value(callerKey{}).(*caller)
	return c
}

// selfOrigin is the synthetic origin in-process requests carry. It is
// never dialed — the request is served straight into the server's root
// handler — but a valid absolute URL keeps net/http request semantics
// (path/query parsing, ContentLength) intact.
const selfOrigin = "http://mcp.internal.testorama"

// selfClient executes apiclient-shaped calls against the server's OWN
// root handler (versioning → auth → routes): no socket, no second
// service, and the /mcp caller's Bearer rides the request so the auth
// middleware resolves scopes per call — the exact REST enforcement,
// in-process. This keeps the slice-1 law: the MCP layer re-implements no
// scope logic and duplicates no business logic; the public API stays the
// single tool backend.
type selfClient struct {
	root       http.Handler
	bearer     string
	remoteAddr string
}

func (c *selfClient) CallRaw(ctx context.Context, method, path, contentType string,
	body io.Reader, extra map[string]string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, selfOrigin+path, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range extra {
		req.Header.Set(k, v)
	}
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	// The middleware's pre-auth bucket and audit rows key on the peer
	// address: carry the /mcp caller's, not an empty in-process one.
	req.RemoteAddr = c.remoteAddr

	rec := &probeWriter{h: make(http.Header)}
	c.root.ServeHTTP(rec, req)
	data := rec.buf.Bytes()
	if len(data) > apiclient.MaxResponseBytes {
		return nil, fmt.Errorf(
			"response exceeds the %d MiB client cap (GET %s); narrow it with the tool's limit argument or a filter",
			apiclient.MaxResponseBytes>>20, path)
	}
	if rec.status >= 400 {
		// Same mapping apiclient performs on the wire: the API's error
		// envelope becomes *apiclient.APIError so the tools render the
		// upstream status, code and guidance verbatim.
		ae := &apiclient.APIError{Status: rec.status}
		if jsonErr := json.Unmarshal(data, ae); jsonErr != nil || ae.Code == "" {
			ae.Code = http.StatusText(rec.status)
			ae.Message = strings.TrimSpace(string(data))
		}
		return nil, ae
	}
	return data, nil
}

func (c *selfClient) Call(ctx context.Context, method, path, contentType string,
	body io.Reader, out any, extra map[string]string) error {
	data, err := c.CallRaw(ctx, method, path, contentType, body, extra)
	if err != nil {
		return err
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// deniedClient is the defensive binding when a tool somehow runs without a
// /mcp caller in its context (the mount gates every request, so this is
// unreachable through the server — it exists so the failure is an honest
// tool error, never a silent anonymous call).
type deniedClient struct{}

func (deniedClient) CallRaw(context.Context, string, string, string,
	io.Reader, map[string]string) ([]byte, error) {
	return nil, &apiclient.APIError{
		Status: http.StatusUnauthorized, Code: "unauthorized",
		Message: "the tool call carries no /mcp caller credential",
		Guidance: "reconnect the MCP client — every /mcp request must carry " +
			"Authorization: Bearer tor_…",
	}
}

func (d deniedClient) Call(ctx context.Context, method, path, contentType string,
	body io.Reader, out any, extra map[string]string) error {
	_, err := d.CallRaw(ctx, method, path, contentType, body, extra)
	return err
}

// probeWriter is the minimal ResponseWriter an in-process request is
// served into: status + headers + a capped body buffer, nothing else.
// Flush is a no-op — the API endpoints the tools call are
// request/response JSON, not streams.
type probeWriter struct {
	h      http.Header
	buf    bytes.Buffer
	status int
}

func (w *probeWriter) Header() http.Header    { return w.h }
func (w *probeWriter) WriteHeader(status int) { w.status = status }
func (w *probeWriter) Flush()                 {}

// Write is the write-side twin of the wire client's io.LimitReader: the
// buffer stops growing at MaxResponseBytes+1, so an oversized response
// (get_report_data on a huge run) costs cap bytes of memory — amplified
// only never — and errors explicitly once the handler returns (CallRaw
// above). Writes past the cap report the writer's full length and are
// dropped, so handlers keep their ordinary control flow.
func (w *probeWriter) Write(b []byte) (int, error) {
	room := apiclient.MaxResponseBytes + 1 - w.buf.Len()
	if room <= 0 {
		return len(b), nil
	}
	if len(b) > room {
		w.buf.Write(b[:room])
		return len(b), nil
	}
	return w.buf.Write(b)
}
