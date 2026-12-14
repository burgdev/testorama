// hosted.go — the hosted MCP transport (add-mcp-remote slice 1): the same
// tool/prompt assembly as the stdio server, spoken over the MCP
// Streamable HTTP transport — POST /mcp carries JSON-RPC (responses may
// stream as SSE), the initialize handshake issues the Mcp-Session-Id
// header, GET opens the server→client listening stream, DELETE terminates
// the session. Tool execution is IN-PROCESS: every call runs through the
// server's own root handler with the /mcp caller's Bearer, so the auth
// middleware resolves the caller's principal per call — the MCP layer
// re-implements no scope logic.
//
// AUTH LIVES AT THE MOUNT (internal/server routes_mcp.go): the host
// rejects unauthenticated requests with the API's own 401 shape BEFORE
// the handshake runs, then binds the caller into the request context with
// WithCaller. There is no OAuth in slice 1 — the Bearer is a session
// token, a PAT or an API key, whatever the client sends.
package mcp

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	mcpserver "github.com/mark3labs/mcp-go/server"
)

// SessionIDHeader is the MCP streamable-http session header the mount
// reads for per-session rate limiting (pinned to the transport constant by
// test so the two can never drift).
const SessionIDHeader = "Mcp-Session-Id"

// DefaultIdleTTL is an MCP session's idle lifetime (the transport's
// sweeper terminates sessions idle longer than this — a dropped client
// never pins state forever).
const DefaultIdleTTL = 30 * time.Minute

// HostedConfig wires the hosted transport to its host server.
type HostedConfig struct {
	// Root returns the server's ROOT handler (versioning → auth → routes).
	// Resolved lazily per tool call so construction order never matters
	// and config hot-reload keeps serving through the live stack.
	Root func() http.Handler
	// Log receives the boot line (nil = slog.Default()).
	Log *slog.Logger
	// IdleTTL caps a session's idle lifetime (<= 0 = DefaultIdleTTL).
	IdleTTL time.Duration
}

// NewHosted builds the Streamable-HTTP MCP endpoint as an http.Handler:
// mount it at /mcp and route every method through it (POST, GET, DELETE —
// the transport dispatches and answers wrong methods itself). The tools
// are the shared inventory (ToolInventory); no default project exists on
// the hosted surface — agents pass the project argument per call.
func NewHosted(cfg HostedConfig) http.Handler {
	root := cfg.Root
	e := &env{
		perCall: func(ctx context.Context) apiClient {
			c := callerFrom(ctx)
			if c == nil {
				return deniedClient{}
			}
			return &selfClient{root: root(), bearer: c.token, remoteAddr: c.remoteAddr}
		},
	}
	s := assemble(e)
	ttl := cfg.IdleTTL
	if ttl <= 0 {
		ttl = DefaultIdleTTL
	}
	h := mcpserver.NewStreamableHTTPServer(s,
		// Re-bind the mount's caller onto whatever context the JSON-RPC
		// layer hands tool handlers (the mount already wrapped
		// r.Context(); this covers library paths that fork contexts).
		mcpserver.WithHTTPContextFunc(rebindCaller),
		// Session lifecycle: STATEFUL tracking — a terminated or swept
		// session id stops validating (404), and idle sessions are swept
		// (default 30m) so a client that never terminates cleanly still
		// releases its session. Stateless ids (the library default, built
		// for multi-instance load balancers) would survive termination;
		// Testorama is a single binary — one instance, real termination.
		// Multi-instance scale-out would revisit this.
		mcpserver.WithStateful(true),
		mcpserver.WithSessionIdleTTL(ttl),
	)
	log := cfg.Log
	if log == nil {
		log = slog.Default()
	}
	log.Info("mcp hosted endpoint ready",
		"transport", "streamable-http",
		"session_idle_ttl", ttl.String(),
		"tools", len(ToolInventory),
		"prompts", len(PromptInventory),
	)
	return h
}

// rebindCaller copies the caller bound at the mount into the context the
// transport derives for request handling.
func rebindCaller(ctx context.Context, r *http.Request) context.Context {
	if c := callerFrom(r.Context()); c != nil {
		return WithCaller(ctx, c.token, c.remoteAddr)
	}
	return ctx
}
