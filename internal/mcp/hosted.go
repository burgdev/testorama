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
//
// SESSIONS LIVE IN THE DATABASE (openspec add-mcp-session-store, design §2
// and §3): the transport's session-id seam — mcp-go's SessionIdManager,
// chosen per request by its resolver — is answered by MCPSessionStore
// (session_store.go) IN PLACE OF the library's in-process
// InsecureStatefulSessionIdManager, which its stateful option installs. Any
// replica serves a session another replica minted; a session terminated on
// one replica is refused on every replica; the id is never stored (its
// SHA-256 digest is the row) and never logged. The decision add-mcp-remote
// slice 1 made for one instance ("one instance, real termination;
// multi-instance scale-out would revisit this") is superseded: real
// termination survives the database. The library's own session OBJECT is
// ephemeral by construction (its life is the request; it is always
// "initialized"), so nothing it holds needs to survive a request; what the
// library still owns here is the ephemeral object per request, the
// listening stream per GET, the header's issuance, the 404/400 shapes and
// ITS OWN memory sweep on the TTL (WithSessionIdleTTL kept) — that sweep
// asks the store with no request and deletes no row (the bookkeeping
// manager), so a replica never ends a session live on another.
package mcp

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	mcpserver "github.com/mark3labs/mcp-go/server"
)

// SessionIDHeader is the MCP streamable-http session header the mount
// reads for per-session rate limiting (pinned to the transport constant by
// test so the two can never drift).
const SessionIDHeader = "Mcp-Session-Id"

// DefaultIdleTTL is an MCP session's idle lifetime — ONE TTL for both
// sweepers: the store refuses and removes a session unused for this long,
// and the transport's own sweeper frees its memory for it.
const DefaultIdleTTL = 30 * time.Minute

// HostedConfig wires the hosted transport to its host server.
type HostedConfig struct {
	// Root returns the server's ROOT handler (versioning → auth → routes).
	// Resolved lazily per tool call so construction order never matters
	// and config hot-reload keeps serving through the live stack.
	Root func() http.Handler
	// Log receives the boot line (nil = slog.Default()).
	Log *slog.Logger
	// IdleTTL caps a session's idle lifetime (<= 0 = DefaultIdleTTL) — the
	// SAME value the store was built with.
	IdleTTL time.Duration
	// Sessions is the session registry (MCPSessionStore). A nil store is
	// the refusing shape: the transport serves no session and issues none
	// (never a nil resolver — the library would turn it into its stateless
	// manager, which validates EVERY id: fail-open). There is NO memory
	// fallback.
	Sessions *MCPSessionStore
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
	log := cfg.Log
	if log == nil {
		log = slog.Default()
	}
	// THE SESSION SEAM: the store's resolver (a request → the request-bound
	// manager over the database; nil → the bookkeeping manager that deletes
	// nothing) — in place of the library's stateful option, whose in-process
	// maps made a session id stop validating past the process that minted it.
	// WithSessionIdleTTL stays: each replica still sweeps its own transport
	// memory on the same TTL the store keeps.
	resolver := mcpserver.SessionIdManagerResolver(refusingResolver{})
	storeKind := "none"
	if cfg.Sessions != nil {
		resolver = cfg.Sessions.Resolver()
		storeKind = "database"
	}
	// THE TRANSPORT'S LOGGER, REDACTING BY NAME AND BY VALUE: the library
	// logs a session id under the attribute names `session` and `sessionID`
	// (its sweeper's line, CloseSessions' warning, the owner and resume
	// lines) AND inside the `err` attribute of its sampling-response error
	// ("no pending request found for session …") — a path any authenticated
	// client reaches with one POST carrying its own live id; its other
	// id-bearing name, mcp.session.id, fires only under WithLogger,
	// WithTracer or the tool rate limiter, none set. The wrapper drops the
	// names and scrubs the value wherever it renders, so the id value
	// reaches no log on any replica, on any path (the master's rulings:
	// round 1's D2 — the log law is not narrowed; the code review's D3).
	transportLog := slog.New(redactSessionAttrs{inner: log.Handler()})
	h := mcpserver.NewStreamableHTTPServer(s,
		// Re-bind the mount's caller onto whatever context the JSON-RPC
		// layer hands tool handlers (the mount already wrapped
		// r.Context(); this covers library paths that fork contexts).
		mcpserver.WithHTTPContextFunc(rebindCaller),
		mcpserver.WithSessionIdleTTL(ttl),
		mcpserver.WithSessionIdManagerResolver(resolver),
		mcpserver.WithStreamableHTTPLogger(transportLog),
	)
	log.Info("mcp hosted endpoint ready",
		"transport", "streamable-http",
		"session_store", storeKind,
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

// redactSessionAttrs wraps a slog.Handler for the transport's logger so the
// session id VALUE reaches no log line on any path: the attributes named
// `session` and `sessionID` — the two names the transport's logger logs an
// id under (its sweeper's line, CloseSessions' warning, the owner and
// resume lines) — are dropped outright, and every OTHER attribute's
// rendered text (a string; an `error`, which slog carries as KindAny), every
// attribute nested in a group, and the message itself are scrubbed of the
// minted id's shape: the transport's sampling-RESPONSE error carries the id
// INSIDE its `err` attribute — "no pending request found for session
// mcp-session-…, request 7" — for any authenticated client that posts a
// response with its own live id (code review round 1, D3), a path this
// configuration DOES reach. WithAttrs and WithGroup return the wrapper
// (names dropped and values scrubbed before an attribute is baked into the
// inner handler; the record's own attributes at Handle). The library's one
// other id-bearing name, mcp.session.id, fires only under WithLogger,
// WithTracer or the tool rate limiter, none set. The digest may appear (the
// store logs it, never the id).
type redactSessionAttrs struct {
	inner slog.Handler
}

var _ slog.Handler = redactSessionAttrs{}

// sessionAttrNames are the library's id-bearing attribute names on the
// transport's logger — dropped wherever they appear, at the top level or in
// a group.
var sessionAttrNames = map[string]bool{"session": true, "sessionID": true}

// sessionIDShape is the minted id's shape (ValidSessionID's), matched in
// any rendered text; sessionIDRedacted replaces it.
var (
	sessionIDShape    = regexp.MustCompile(`mcp-session-[A-Za-z0-9_-]{43}`)
	sessionIDRedacted = SessionIDPrefix + "[redacted]"
)

// scrubSessionIDs replaces every minted session id in s with a placeholder.
func scrubSessionIDs(s string) string {
	if !strings.Contains(s, SessionIDPrefix) {
		return s
	}
	return sessionIDShape.ReplaceAllString(s, sessionIDRedacted)
}

// scrubSessionAttr drops an id-bearing name and scrubs an id-bearing value
// (strings and KindAny — an error's text — descend into groups).
func scrubSessionAttr(a slog.Attr) slog.Attr {
	if sessionAttrNames[a.Key] {
		return slog.Attr{}
	}
	switch a.Value.Kind() {
	case slog.KindString, slog.KindAny:
		return slog.Attr{Key: a.Key, Value: slog.StringValue(scrubSessionIDs(a.Value.String()))}
	case slog.KindGroup:
		return slog.Attr{Key: a.Key, Value: slog.GroupValue(scrubSessionAttrs(a.Value.Group())...)}
	}
	return a
}

// scrubSessionAttrs filters attrs through scrubSessionAttr, dropping the
// empties (a dropped name) and the groups left with nothing.
func scrubSessionAttrs(attrs []slog.Attr) []slog.Attr {
	out := make([]slog.Attr, 0, len(attrs))
	for _, a := range attrs {
		scrubbed := scrubSessionAttr(a)
		if scrubbed.Equal(slog.Attr{}) {
			continue
		}
		if scrubbed.Value.Kind() == slog.KindGroup && len(scrubbed.Value.Group()) == 0 {
			continue
		}
		out = append(out, scrubbed)
	}
	return out
}

func (h redactSessionAttrs) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h redactSessionAttrs) Handle(ctx context.Context, r slog.Record) error {
	filtered := make([]slog.Attr, 0, r.NumAttrs())
	r.Attrs(func(a slog.Attr) bool {
		filtered = append(filtered, scrubSessionAttrs([]slog.Attr{a})...)
		return true
	})
	out := slog.NewRecord(r.Time, r.Level, scrubSessionIDs(r.Message), r.PC)
	out.AddAttrs(filtered...)
	return h.inner.Handle(ctx, out)
}

func (h redactSessionAttrs) WithAttrs(attrs []slog.Attr) slog.Handler {
	return redactSessionAttrs{inner: h.inner.WithAttrs(scrubSessionAttrs(attrs))}
}

func (h redactSessionAttrs) WithGroup(name string) slog.Handler {
	return redactSessionAttrs{inner: h.inner.WithGroup(name)}
}
