// routes_mcp.go — the hosted MCP endpoint (openspec add-mcp-remote slice
// 1): the server's own /mcp mount over the MCP Streamable HTTP transport
// (POST = JSON-RPC, GET = the server→client listening stream, DELETE =
// session termination; tool assembly + transport live in internal/mcp).
//
// The mount is a PLANE like /metrics: /mcp lives outside /api/v1, so the
// auth middleware's route table cannot cover it — this handler IS the
// pre-handshake gate, and it enforces two things BEFORE the MCP transport
// runs:
//
//   - AUTH: the request's Bearer is resolved BY THE AUTH MIDDLEWARE
//     itself, through an in-process probe request (mcpAuthorize below) —
//     no second resolution path to drift. Unauthenticated or invalid
//     credentials replay the middleware's own response byte-for-byte
//     (401 + WWW-Authenticate per the MCP authorization shape, 400 for a
//     key in a query string, 429 from the pre-auth per-IP bucket). Every
//     tools/call then re-authenticates in-process with the same bearer:
//     the exact REST enforcement, re-checked per call, so a revoked key,
//     PAT or session fails the NEXT /mcp request.
//   - RATE: a per-session bucket (the session id once the client carries
//     one, the client IP before the initialize handshake) — the same
//     IPRateLimiter discipline as the /metrics scrape and login mounts.
//
// SESSIONS LIVE IN THE DATABASE (openspec add-mcp-session-store): the
// transport's session registry is the mcp_sessions table
// (mcp.MCPSessionStore, built in routesMCP over this server's database) —
// any replica serves a session another replica minted, so the hosted MCP
// endpoint needs no session affinity. The session is READ only inside the
// transport, after the probe and the bucket above: an unauthenticated or
// throttled request never reaches the store. A session carries no
// authority — every request is authenticated from its own credential.
package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	mcpserver "github.com/burgdev/testorama/internal/mcp"
)

// mcpPerMin caps /mcp requests per session (or per client IP before the
// initialize handshake minted one). MCP clients are chatty in bursts — one
// agent turn is several tools/calls — but each JSON-RPC envelope is tiny.
// NOTE: in DEFAULT config this bucket is not the binding cap — the auth
// probe (mcpAuthorize) runs BEFORE it, so every /mcp request crosses the
// auth middleware once (and every tools/call a second time via its
// in-process API round-trip): the middleware's pre-auth per-IP bucket
// (auth.DefaultIPPerMin, 600/min since the deliberate 120→600
// calibration 8d8cc29) binds first for floods; the session bucket below
// caps each authenticated session at 240/min regardless. This plane
// bucket is the backstop for deployments that RAISE or disable the
// pre-auth allowance, and it is the only cap keyed on the session; each
// tools/call additionally lands in the API's own per-key buckets when it
// crosses the middleware in-process, so this bucket caps the PROTOCOL
// surface, not the data.
const mcpPerMin = 240

// mcpPlane is the hosted MCP endpoint: the streamable-http transport over
// the shared tool assembly plus this plane's rate bucket, its session
// registry the database (the store; nil only on a server built without
// one — the transport then refuses every session).
type mcpPlane struct {
	transport http.Handler
	limiter   *auth.IPRateLimiter
	perMin    int
	sessions  *mcpserver.MCPSessionStore
}

// resolveMCPSessionRatePerMin returns the effective per-session /mcp cap:
// any non-positive option fails safely to the production default mcpPerMin (240).
func resolveMCPSessionRatePerMin(opt int) int {
	if opt > 0 {
		return opt
	}
	return mcpPerMin
}

// routesMCP constructs and mounts the hosted MCP endpoint (called from
// routes(); the transport resolves the server's root handler lazily per
// tool call, so mount order carries no construction-order hazard).
func (s *Server) routesMCP(m *http.ServeMux) {
	perMin := resolveMCPSessionRatePerMin(s.opt.MCPSessionRatePerMin)
	// ONE TTL for both sweepers: the store's clock and the transport's own
	// memory sweep read the same Options value (<= 0 = the 30m default). A
	// server built WITHOUT a database (the mounted-mux drift pins build a
	// bare Server{}) mounts no store: nil here, and the transport refuses
	// every session and issues none (the refusing resolver, design §2) with
	// session_store=none on its boot line — never a panic at the mount.
	var sessions *mcpserver.MCPSessionStore
	if s.db != nil {
		sessions = mcpserver.NewMCPSessionStore(s.db, s.opt.MCPIdleTTL)
	}
	s.mcp = &mcpPlane{
		transport: mcpserver.NewHosted(mcpserver.HostedConfig{
			Root: s.Handler, Log: s.log, IdleTTL: s.opt.MCPIdleTTL, Sessions: sessions,
		}),
		limiter:  auth.NewIPRateLimiter(perMin),
		perMin:   perMin,
		sessions: sessions,
	}
	// Method-explicit patterns: a method-less "/mcp" would collide with
	// the UI shell's "GET /" catch-all in ServeMux precedence (panic at
	// registration); explicit methods also document the protocol surface —
	// POST carries JSON-RPC, GET opens the listening stream, DELETE
	// terminates the session (HEAD is the transport's health answer).
	for _, pattern := range []string{"POST /mcp", "GET /mcp", "DELETE /mcp", "HEAD /mcp"} {
		m.HandleFunc(pattern, s.handleMCP)
	}
}

// handleMCP gates one /mcp request, then hands it to the MCP transport
// with the caller bound into the context — the binding every tools/call
// resolves its credential from.
func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	// GATE ORDER (add-review-hygiene baseline fix, the 600/min
	// calibration family): the auth probe runs FIRST so the middleware's
	// pre-auth per-IP bucket always binds before this plane's own bucket
	// — the design invariant ("in default config the API's pre-auth cap
	// binds first") held while DefaultIPPerMin was 120 < 240, silently
	// inverted when the deliberate 120→600 calibration (8d8cc29) landed,
	// and unauthenticated floods started tripping the plane bucket first
	// (the drifting second 429 shape TestMCPHostedPreAuthRateLimitReplay
	// pins). Ordering, not a number, is the invariant: whatever the
	// pre-auth calibration is, the middleware's 429 replays verbatim and
	// the plane bucket stays the backstop for raised/disabled allowances
	// (its session keying — the only cap on the protocol surface — is
	// untouched below).
	token, ok := s.mcpAuthorize(w, r)
	if !ok {
		return // the middleware's own response is already mirrored out
	}
	// Rate key: the Mcp-Session-Id once the handshake issued one, the
	// resolved client IP before it (X-Forwarded-For is honored behind
	// trusted_proxies, identically to the API's pre-auth bucket — an
	// untrusted peer's spoofed header is ignored). This pre-handshake IP
	// key is bookkeeping for honest clients, NOT a security boundary: a
	// fabricated Mcp-Session-Id mints a fresh session bucket per request
	// and bypasses it. The real pre-handshake guards are the auth probe's
	// pre-auth per-IP bucket (mcpAuthorize above) and the transport's 404
	// on session ids it never issued.
	key := "ip:" + s.clientIP(r)
	if sid := r.Header.Get(mcpserver.SessionIDHeader); sid != "" {
		key = "session:" + sid
	}
	if ok, wait := s.mcp.limiter.Allow(key, auth.Now()); !ok {
		h := w.Header()
		h.Set("Content-Type", "application/json; charset=utf-8")
		h.Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(&ingest.APIError{
			Status: http.StatusTooManyRequests, Code: "rate-limited",
			Message: "MCP session rate limit exceeded",
			Guidance: "retry after the Retry-After interval; the /mcp plane caps at " +
				strconv.Itoa(s.mcp.perMin) + " requests/min per session (pre-handshake: per client IP). " +
				"In default config the API's pre-auth per-IP cap (" +
				strconv.Itoa(auth.DefaultIPPerMin) + "/min) binds first — this bucket trips only where that allowance was raised",
		})
		return
	}
	s.mcp.transport.ServeHTTP(w, r.WithContext(mcpserver.WithCaller(r.Context(), token, r.RemoteAddr)))
}

// mcpAuthorize resolves the caller BEFORE the MCP handshake, delegating
// the resolution to the auth middleware itself: the probe re-enters
// s.authmw.Wrap on a KindSelf route shape (GET /api/v1/me — no scope
// check, so every credential kind passes: admin token, login session,
// PAT, API key; auth mode none short-circuits to the anonymous admin).
// The probe keeps the original request's headers (Authorization,
// X-Testorama-Key, X-Forwarded-For) and query string — so the
// key-in-query-string rejection and the pre-auth per-IP bucket apply to
// /mcp exactly as to the API — and reports the caller's peer address so
// limiter/audit rows name the real client, not an in-process hop.
//
// On success the bearer token is returned for per-call binding (tool
// calls re-authenticate through the full stack, so revocation is
// immediate). On failure the middleware's own status, headers and body
// are replayed verbatim — the /mcp failure shape IS the API's.
func (s *Server) mcpAuthorize(w http.ResponseWriter, r *http.Request) (string, bool) {
	token := auth.TokenFromRequest(r)
	// Session-cookie lane (add-mcp-oidc; generalized by add-security-
	// gates 8.8/8.9): a header-less request may carry the __Host-session
	// cookie — now the BROWSER credential for password logins too, not
	// just SSO, so the lane no longer keys on OIDC being configured. A
	// cookie-authenticated /mcp POST is a write-class surface: the STRICT
	// Origin check applies BEFORE any resolution (browsers send Origin on
	// every POST; a missing or foreign Origin — including a sibling org
	// subdomain, which SameSite=Lax does NOT block — never rides the
	// lane). Without this gate the in-process probe below (rewritten to
	// GET /api/v1/me, so the middleware's write-gate never fires) would
	// resolve the cookie for a cross-origin caller on its own. The
	// token-shape pre-filter keeps junk values from reaching the session
	// hash lookup.
	if token == "" {
		if ck := auth.SessionCookieToken(r); ck != "" {
			if !auth.CookieOriginAllowed(r, s.browser.list) {
				s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403,
					Code:     "cross-origin",
					Message:  "cookie-authenticated MCP calls must originate from this server or a configured UI origin",
					Guidance: "browsers send Origin on every POST; a missing or foreign Origin never rides the cookie lanes (add-security-gates 8.9)"})
				return "", false
			}
			token = ck
		}
	}
	var principal *auth.Principal
	rec := &mcpProbeWriter{h: make(http.Header)}
	probe := r.Clone(r.Context())
	probe.Method = http.MethodGet
	probe.URL = &url.URL{Path: "/api/v1/me", RawQuery: r.URL.RawQuery}
	probe.Body = http.NoBody
	probe.ContentLength = 0
	if token != "" {
		// Clone already deep-copied the headers; injecting the resolved
		// token (no-op for the header lane — it IS the original value)
		// keeps the probe's resolution identical for both lanes.
		probe.Header.Set("Authorization", "Bearer "+token)
	}
	s.authmw.Wrap(http.HandlerFunc(func(_ http.ResponseWriter, pr *http.Request) {
		principal = auth.PrincipalFromContext(pr.Context())
	})).ServeHTTP(rec, probe)
	if principal != nil {
		// Debug, not Info: this fires on EVERY /mcp request (an agent turn
		// is several of them) — the audit-worthy events are the tool calls
		// themselves, which surface through the API's own plane.
		s.log.Debug("mcp request authorized",
			"kind", principal.Kind, "principal", principal.Name, "ip", s.clientIP(r))
		return token, true
	}
	for k, vs := range rec.h {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	if rec.status == 0 {
		// Unreachable today (the middleware either answers or reaches the
		// probe handler), but a zero status would panic WriteHeader below —
		// fail as a named internal error instead of taking down the mount.
		s.writeJSON(w, http.StatusInternalServerError, &ingest.APIError{
			Status: http.StatusInternalServerError, Code: "auth-probe-no-verdict",
			Message:  "the auth middleware produced no response for the probe",
			Guidance: "retry; if this persists, report it — the middleware must always answer",
		})
		return "", false
	}
	w.WriteHeader(rec.status)
	_, _ = w.Write(rec.buf)
	return "", false
}

// mcpProbeWriter captures the middleware's verdict response (status,
// headers, body) without forwarding it — the mirror source for failures.
type mcpProbeWriter struct {
	h      http.Header
	buf    []byte
	status int
}

func (w *mcpProbeWriter) Header() http.Header { return w.h }
func (w *mcpProbeWriter) WriteHeader(st int)  { w.status = st }
func (w *mcpProbeWriter) Write(b []byte) (int, error) {
	w.buf = append(w.buf, b...)
	return len(b), nil
}
func (w *mcpProbeWriter) Flush() {}
