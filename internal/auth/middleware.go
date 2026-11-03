package auth

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// Auth modes (spec 08; deployment-time via 09 config).
const (
	ModeNone        = "none"         // loopback/dev only — the bind guard refuses non-loopback
	ModeSingleAdmin = "single-admin" // one admin token + optional anonymous read
	ModeKeys        = "keys"         // admin + project API keys (default)
)

// MiddlewareConfig wires the single enforcement point (spec 08).
type MiddlewareConfig struct {
	// Mode: none | single-admin | keys ("" == none — hand-built test
	// configs; config.FromEnv resolves the production default "keys").
	Mode string
	// AdminHash is the sha256 digest of the admin token (bootstrap or
	// TESTORAMA_ADMIN_TOKEN); nil = no admin token provisioned.
	AdminHash []byte
	// Store resolves API keys; nil in none mode.
	Store *KeyStore
	// Sessions resolves login-session bearer tokens (add-user-management);
	// nil = login not wired (none mode, bare tests).
	Sessions *SessionStore
	// Limiter applies per-key rate caps; nil = off.
	Limiter *RateLimiter
	// AnonymousRead enables the single-admin mode's optional viewer
	// principal for unauthenticated reads.
	AnonymousRead bool
	// IPRatePerMin caps requests per client IP BEFORE authentication
	// (pre-auth amplification guard: unknown tokens cost DB reads
	// otherwise). 0 = default (DefaultIPPerMin); negative disables
	// (loopback/dev only).
	IPRatePerMin int
	// TrustedProxies resolves real client IPs behind a trusted reverse
	// proxy (server.trusted_proxies / TESTORAMA_TRUSTED_PROXIES): when the
	// direct peer matches a trusted CIDR, the pre-auth bucket keys on the
	// X-Forwarded-For client instead of the proxy IP. nil = the header is
	// never honored (default — spoofable, add-tls).
	TrustedProxies *ProxyTrust
	// ResolveUploadProject maps an upload-batch id to its project (DB
	// lookup) so GET /api/v1/uploads/{id} can be project-isolated in the
	// middleware — the ONLY scope-check point stays the middleware.
	ResolveUploadProject func(ctx context.Context, id string) (string, bool)
	Log                  *slog.Logger
}

// Middleware resolves (principal, project, action) for every request — the
// ONLY scope-check point (handlers stay scope-free). It wraps INSIDE the
// versioning middleware (the version resolution consults the key pin).
type Middleware struct {
	cfg       MiddlewareConfig
	log       *slog.Logger
	ipLimiter *IPRateLimiter // pre-auth per-IP bucket (nil = off)
}

// NewMiddleware builds the enforcement layer.
func NewMiddleware(cfg MiddlewareConfig) *Middleware {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	m := &Middleware{cfg: cfg, log: cfg.Log}
	switch {
	case cfg.IPRatePerMin < 0: // explicit off (tests/dev)
	case cfg.IPRatePerMin == 0:
		m.ipLimiter = NewIPRateLimiter(DefaultIPPerMin)
	default:
		m.ipLimiter = NewIPRateLimiter(cfg.IPRatePerMin)
	}
	return m
}

// SetAdminHash rotates the admin token digest (settings change).
func (m *Middleware) SetAdminHash(h []byte) { m.cfg.AdminHash = h }

// AdminDigest exposes the current admin-token digest — read-only, for the
// /metrics scrape auth (spec 11: the scrape accepts the admin token; the
// digest stays owned by the middleware so rotation keeps one source of
// truth).
func (m *Middleware) AdminDigest() []byte { return m.cfg.AdminHash }

// adminPrincipal is the unrestricted principal (bootstrap token, none mode).
func adminPrincipal(kind string) *Principal {
	return &Principal{Kind: kind, ID: "admin", Name: "admin",
		Scopes: ScopeSet{ScopeAll}, Projects: nil}
}

// Wrap applies authn, project isolation, rate limiting and the scope check.
func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if !IsAPIPath(path) && path != "/files" && !hasFilesPrefix(path) {
			next.ServeHTTP(w, r) // static/unknown non-API paths — mux answers
			return
		}

		var route Route
		var project string
		if hasFilesPrefix(path) {
			route, project = FilesRoute(filesRef(path))
		} else {
			rt, proj, ok := ResolveRoute(r.Method, path)
			if !ok {
				// Unknown API path: deny without leaking the tree.
				writeAuthErr(w, http.StatusNotFound, "not-found", "no such route", "")
				return
			}
			route, project = rt, proj
		}
		if route.Kind == KindPublic {
			next.ServeHTTP(w, r)
			return
		}

		// Pre-auth per-IP cap (amplification guard, spec 08 failure table):
		// sits BEFORE any token work so junk traffic cannot burn DB reads.
		// Keyed on the resolved client IP: the peer address unless the peer
		// is a trusted proxy (TrustedProxies resolves X-Forwarded-For
		// right-to-left; an untrusted peer's spoofed header is ignored).
		if m.ipLimiter != nil {
			if ok, wait := m.ipLimiter.Allow(m.clientIP(r), Now()); !ok {
				h := w.Header()
				h.Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
				writeAuthErr(w, http.StatusTooManyRequests, "rate-limited",
					"per-IP rate limit exceeded",
					"retry after the Retry-After interval (pre-auth cap, default "+
						strconv.Itoa(DefaultIPPerMin)+"/min per client IP)")
				return
			}
		}

		p := m.resolvePrincipal(w, r, route)
		if p == nil { // response already written
			return
		}

		// Per-key rate caps sit between authn and authorization (spec 09
		// limits; admin/anonymous principals are not key-rate-capped).
		if p.Kind == KindKey && m.cfg.Limiter != nil {
			write := isWriteMethod(r.Method)
			if ok, wait := m.cfg.Limiter.Allow(p.ID, write, Now()); !ok {
				h := w.Header()
				h.Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
				writeAuthErr(w, http.StatusTooManyRequests, "rate-limited",
					"per-key rate limit exceeded",
					"retry after the Retry-After interval; caps are 100/min ingest, 600/min read by default")
				return
			}
		}

		// Project isolation BEFORE the scope check — a foreign project is a
		// 404 without existence leak, never a 403 that reveals it exists.
		if !m.checkProject(w, r, route, project, p) {
			return
		}

		// Scope check: the one and only (spec 08). 403 names the missing
		// scope so operators can fix the key. KindSelf routes skip it: the
		// resource is the principal itself (own prefs — the handler binds
		// the row to this principal; no scope could widen or narrow that).
		// Project routes resolve the scope IN the route's project: a user
		// principal's flat Scopes are only the union across projects
		// (GrantsIn keeps project A's grant from opening project B).
		if route.Kind != KindSelf {
			granted := p.Grants(route.Scope)
			if route.Kind == KindProject {
				granted = p.GrantsIn(project, route.Scope)
			}
			if !granted {
				writeAuthErr(w, http.StatusForbidden, "forbidden",
					"missing scope: "+route.Scope.Resource+":"+route.Scope.Action,
					"this principal does not carry "+route.Scope.Resource+":"+route.Scope.Action+
						"; ask an admin to extend the key's scopes")
				return
			}
			// The admin plane (KindGlobal) has no project context to bound a
			// WILDCARD, so a project-bounded `*` never opens it: the
			// project-admin role's role-sourced wildcard in a session, or a
			// PAT minted under it, means project routes — only the
			// users.is_admin flag (the everywhere variant, design D1) or an
			// admin-issued UNRESTRICTED key reaches the global plane. Narrow
			// explicit scopes are deliberate admin-issued grants and keep
			// their meaning here (a scoped read:* key still reads
			// /api/v1/status); the gate runs after the scope check so an
			// under-scoped key still gets the 403 naming its missing scope.
			if route.Kind == KindGlobal && !p.AllProjects() && p.Grants(ScopeAll) {
				writeAuthErr(w, http.StatusForbidden, "forbidden",
					"the admin plane requires an unrestricted principal",
					"a project-scoped wildcard never opens this surface — ask for the global-admin user flag or a global (unrestricted) key")
				return
			}
		}

		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
}

// resolvePrincipal authenticates the request and writes the 401/400 on
// failure. Returns nil when the response is already sent.
func (m *Middleware) resolvePrincipal(w http.ResponseWriter, r *http.Request, route Route) *Principal {
	if m.cfg.Mode == ModeNone {
		return adminPrincipal(KindAnonymous)
	}
	if name := QueryStringKeyViolation(r); name != "" {
		writeAuthErr(w, http.StatusBadRequest, "key-in-query-string",
			"API keys must never travel in query strings (they leak into access logs)",
			"send the key as Authorization: Bearer tor_… or X-Testorama-Key instead (param "+name+")")
		return nil
	}
	token := TokenFromRequest(r)
	if token == "" {
		// single-admin's optional anonymous read (spec 08 auth modes).
		if m.cfg.Mode == ModeSingleAdmin && m.cfg.AnonymousRead && !isWriteMethod(r.Method) {
			return &Principal{Kind: KindAnonymous, ID: "anonymous", Name: "anonymous",
				Scopes: mustScopes("read:*"), Projects: nil}
		}
		w.Header().Set("WWW-Authenticate", `Bearer realm="testorama"`)
		writeAuthErr(w, http.StatusUnauthorized, "unauthorized",
			"missing API key", "send Authorization: Bearer tor_… or X-Testorama-Key: tor_…")
		return nil
	}
	// Admin token first (constant-time digest compare, spec 08 brute-force row).
	if len(m.cfg.AdminHash) > 0 && ConstantTimeEqual(DigestToken(token), m.cfg.AdminHash) {
		return adminPrincipal(KindAdmin)
	}
	// Login sessions before API keys (add-user-management): the human
	// lane — same bearer carrier, hashed like keys, resolved to the
	// user's per-project principal. Unknown here falls through to keys.
	if m.cfg.Sessions != nil {
		if p := m.cfg.Sessions.Authenticate(r.Context(), token); p != nil {
			return p
		}
	}
	if m.cfg.Store != nil {
		if rec := m.cfg.Store.Authenticate(token); rec != nil {
			set, err := ParseScopeSet(rec.Scopes)
			if err != nil {
				m.log.Error("auth: key carries invalid scopes; refusing", "key", rec.ID, "err", err.Error())
				writeAuthErr(w, http.StatusUnauthorized, "unauthorized", "invalid API key", "")
				return nil
			}
			return &Principal{
				Kind: KindKey, ID: rec.ID, Name: rec.Name, Scopes: set,
				Projects: rec.Projects, PinnedVersion: rec.PinnedVersion, KeyID: rec.ID,
			}
		}
	}
	writeAuthErr(w, http.StatusUnauthorized, "unauthorized", "missing API key",
		"send Authorization: Bearer tor_… or X-Testorama-Key: tor_…")
	return nil
}

// checkProject enforces isolation; it returns false when it wrote the
// response (404-no-leak for foreign projects).
func (m *Middleware) checkProject(w http.ResponseWriter, r *http.Request, route Route, project string, p *Principal) bool {
	switch route.Kind {
	case KindProject:
		if !p.AllowedProject(project) {
			writeNoLeakProject(w, project)
			return false
		}
	case KindUploadStatus:
		if m.cfg.ResolveUploadProject != nil {
			if bp, ok := m.cfg.ResolveUploadProject(r.Context(), lastSegment(r.URL.Path)); ok && !p.AllowedProject(bp) {
				// Same shape as the handler's own batch-not-found.
				writeAuthErr(w, http.StatusNotFound, "batch-not-found", "no such upload batch", "")
				return false
			}
		}
	case KindEvents:
		// Topics arrive comma-joined AND repeated (?topics=a,b&topics=c) —
		// every part is checked, mirroring the SSE handler's parse.
		//
		// Scoped-key rule: a non-AllProjects principal may subscribe with
		// explicit project.<id> topics ONLY. Every widening shape is denied
		// per part — "*" (alone OR mixed with allowed topics: the live
		// manager treats any set containing "*" as match-all, so
		// "*,project.mine" would stream foreign frames) and empty entries
		// (absent/blank topics = stream everything). The guard is
		// structural, never keyed on "some explicit topic exists".
		explicit := false
		for _, raw := range r.URL.Query()["topics"] {
			for _, topic := range splitTopics(raw) {
				if topic == "" || topic == "*" {
					if !p.AllProjects() {
						writeAuthErr(w, http.StatusForbidden, "forbidden",
							"the global event stream requires an unrestricted key",
							"subscribe to explicit topics (?topics=project.<id>,…) scoped to your key's projects")
						return false
					}
					continue
				}
				explicit = true
				if pid, ok := topicProject(topic); ok && !p.AllowedProject(pid) {
					writeNoLeakProject(w, pid)
					return false
				}
				// testRun.<id> topics: testRun ids are caller-chosen strings with
				// no testRun→project mapping on the stream, so a project-scoped
				// key subscribing one would stream FOREIGN projects' frames
				// (cross-project leak). DECISION: testRun topics are denied to
				// project-scoped keys ENTIRELY — resolving testRun→project at
				// subscribe time would need a DB lookup per topic and still
				// leave the long-lived stream unscoped for ids created after
				// subscribe. project.<id> topics carry the same frames for the
				// key's own projects, so nothing legitimate is lost. The 403 is
				// uniform for every testRun id — no existence oracle.
				if isTestRunTopic(topic) && !p.AllProjects() {
					writeAuthErr(w, http.StatusForbidden, "forbidden",
						"testRun topics require an unrestricted key",
						"subscribe with project.<id> topics scoped to your key's projects instead")
					return false
				}
			}
		}
		if !p.AllProjects() && !explicit {
			// No topics parameter at all — for a scoped key that is the same
			// widening as "*" (the stream handler treats empty as match-all).
			writeAuthErr(w, http.StatusForbidden, "forbidden",
				"the global event stream requires an unrestricted key",
				"subscribe to explicit topics (?topics=project.<id>,…) scoped to your key's projects")
			return false
		}
	case KindSuggest:
		if pid := r.URL.Query().Get("project"); pid != "" && !p.AllowedProject(pid) {
			writeNoLeakProject(w, pid)
			return false
		}
	}
	return true
}

func (m *Middleware) Mode() string { return m.cfg.Mode }

// clientIP resolves the request's client IP for the pre-auth bucket:
// peer IP, or the forwarded client when the peer is a trusted proxy.
func (m *Middleware) clientIP(r *http.Request) string {
	return m.cfg.TrustedProxies.ClientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For"))
}

// --- helpers -----------------------------------------------------------------------

func writeNoLeakProject(w http.ResponseWriter, project string) {
	// Byte-identical to the ingest service's genuine unknown-project 404 —
	// "no access" and "does not exist" are indistinguishable (spec 08).
	writeAuthErr(w, http.StatusNotFound, "project-not-found",
		"project "+strconv.Quote(project)+" does not exist",
		"create it first or enable TESTORAMA_AUTO_CREATE_PROJECTS")
}

func writeAuthErr(w http.ResponseWriter, status int, code, msg, guidance string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	body := map[string]any{"status": status, "error": code, "message": msg}
	if guidance != "" {
		body["guidance"] = guidance
	}
	_ = json.NewEncoder(w).Encode(body)
}

func isWriteMethod(m string) bool {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	default:
		return true
	}
}

func hasFilesPrefix(p string) bool { return p == "/files" || len(p) > 7 && p[:7] == "/files/" }

func filesRef(p string) string { return p[len("/files/"):] }

func lastSegment(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			return p[i+1:]
		}
	}
	return p
}

func topicProject(topic string) (string, bool) {
	const pref = "project."
	if len(topic) > len(pref) && topic[:len(pref)] == pref {
		return topic[len(pref):], true
	}
	return "", false
}

// isTestRunTopic matches the live stream's testRun.<id> topic shape
// (internal/live manager: frames match testRun.<TestRunID>).
func isTestRunTopic(topic string) bool {
	const pref = "testrun."
	return len(topic) > len(pref) && topic[:len(pref)] == pref
}

func splitTopics(v string) []string {
	out := []string{}
	start := 0
	for i := 0; i <= len(v); i++ {
		if i == len(v) || v[i] == ',' {
			out = append(out, trimSpace(v[start:i]))
			start = i + 1
		}
	}
	return out
}

func mustScopes(list ...string) ScopeSet {
	set, err := ParseScopeSet(list)
	if err != nil {
		panic("auth: built-in scope set invalid: " + err.Error())
	}
	return set
}

// BootstrapAdmin is the first-boot admin token flow (spec 08 failure
// table): the env token wins (locked-env rule); else a stored digest is
// reused; else a fresh token is minted, printed ONCE, digest stored.
type AdminTokenStore interface {
	AdminTokenDigest(ctx context.Context) (string, bool, error)
	SetAdminTokenDigest(ctx context.Context, digestHex string) error
}

// BootstrapAdmin resolves the effective admin digest. Returns the digest
// and the one-time plaintext token ("" unless freshly minted — the caller
// prints it exactly once).
func BootstrapAdmin(ctx context.Context, envToken string, store AdminTokenStore, print func(string)) ([]byte, error) {
	if envToken != "" {
		return DigestToken(envToken), nil
	}
	if store != nil {
		if hexd, ok, err := store.AdminTokenDigest(ctx); err != nil {
			return nil, err
		} else if ok {
			if d, derr := hex.DecodeString(hexd); derr == nil {
				return d, nil
			}
			// Corrupt digest (e.g. a pre-digest-fix rotation stored the RAW
			// token): treat as unprovisioned and re-mint below rather than
			// hex-decode-failing on every boot — a permanent admin lockout.
			// The overwrite below repairs the row.
		}
	}
	token, err := NewToken()
	if err != nil {
		return nil, err
	}
	if store != nil {
		if err := store.SetAdminTokenDigest(ctx, HashToken(nil, token)); err != nil {
			return nil, err
		}
	}
	if print != nil {
		print(token)
	}
	return DigestToken(token), nil
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	default:
		return -1
	}
}
