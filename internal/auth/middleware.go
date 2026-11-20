package auth

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Auth modes (spec 08; deployment-time via 09 config).
const (
	ModeNone        = "none"         // loopback/dev only - the bind guard refuses non-loopback
	ModeSingleAdmin = "single-admin" // one admin token + optional anonymous read
	ModeKeys        = "keys"         // admin + project API keys (default)
)

// MiddlewareConfig wires the single enforcement point (spec 08).
type MiddlewareConfig struct {
	// Mode: none | single-admin | keys ("" == none - hand-built test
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
	// never honored (default - spoofable, add-tls).
	TrustedProxies *ProxyTrust
	// ResolveUploadProject maps an upload-batch id to its project (DB
	// lookup) so GET /api/v1/uploads/{id} can be project-isolated in the
	// middleware - the ONLY scope-check point stays the middleware.
	ResolveUploadProject func(ctx context.Context, id string) (string, bool)
	// ResolveProjectOrg maps a project id to its org (add-orgs-tenancy
	// slice 2, DB lookup): the project-chain half of the org resolution.
	// The middleware resolves and stamps the request's org BEFORE any
	// handler query runs (design rule 7) and cross-checks it against the
	// PRINCIPAL's org — a mismatch answers the same byte-identical
	// no-leak 404 as a foreign project, so an org-B principal cannot
	// even learn that an org-A project exists. ok=false with nil error
	// = the project does not exist; a non-nil error is a store failure
	// and FAILS CLOSED. nil = no org gate (bare tests, single-org
	// none-mode servers).
	ResolveProjectOrg func(ctx context.Context, project string) (string, bool, error)
	// ResolveTestRunOrg resolves a testRun id to its org (run-9 LOW,
	// fix-audit-run9: the SSE testRun.<id> topic's org gate — the
	// project-topic law for runs). Same contract as ResolveProjectOrg;
	// nil = the run gate is off (bare tests, pre-tenancy embeddings).
	ResolveTestRunOrg func(ctx context.Context, run string) (string, bool, error)
	// OIDCBearer validates external-issuer access tokens (the OIDC
	// resource-server lane, add-mcp-remote slice 2): the LAST credential
	// lane, resolved after admin/session/key for tokens that are NOT
	// Testorama-shaped. nil = off (today's behavior everywhere).
	OIDCBearer *OIDCResourceServer
	// SessionCookie names the browser session cookie (add-security-gates
	// 8.8, default HostSessionCookie — "__Host-session"): when no
	// Authorization header rides the request, the middleware accepts the
	// cookie's token through the session store ONLY (never the key lane —
	// a cookie is never an API key). "" with Sessions set = the default
	// name; the cookie lane is disabled entirely by leaving Sessions nil.
	SessionCookie string
	// DenyAudit receives the AUTHZ-DENY rows (add-security-gates 6.5,
	// the audit-log law "every authz-deny logged with principal and
	// tenant"): every 403 this middleware answers — the Origin gate, the
	// scope check, the star gate, the events-lane widenings — lands here
	// with the principal's actor string, the org plane in effect, the
	// method+path (path only, NEVER the query string — a key in a query
	// string must not reach the audit log) and the denial reason. Best
	// effort like every audit write. nil = not wired (bare tests).
	DenyAudit interface {
		Record(ctx context.Context, e AuditEntry)
	}
	// UIOrigins is the deployment's UI-origin allowlist (8.9/8.10):
	// exact scheme://host[:port] entries. Cookie-authenticated WRITES must
	// carry an Origin that equals the serving host or an entry here
	// (missing Origin is rejected — SameSite alone is not relied on:
	// every {org} subdomain of one registrable domain is the same site).
	// The same list drives the server's CORS emission. Empty = strict
	// same-host only.
	UIOrigins []string
	// ResolveVirtualProject maps a project id to its virtual project's
	// raw member list (add-virtual-projects); false = a real project.
	// The middleware needs the raw list for the access check (≥1 member),
	// the read-only surface enforcement and events-topic admission; the
	// query plane separately resolves the per-principal EFFECTIVE set
	// (access-gated, per-member standing boundaries). A non-nil error is
	// a STORE failure and FAILS CLOSED (add-audit-fixes-3 finding 6): the
	// request answers 503 — an unresolved id is never degraded to
	// real-project treatment (the write lanes would sail past the
	// read-only virtual surface on the real-project branch).
	ResolveVirtualProject func(ctx context.Context, id string) ([]string, bool, error)
	Log                   *slog.Logger
}

// Middleware resolves (principal, project, action) for every request - the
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

// AdminDigest exposes the current admin-token digest - read-only, for the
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
			next.ServeHTTP(w, r) // static/unknown non-API paths - mux answers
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

		// ORIGIN GATE on cookie-authenticated writes (add-security-gates
		// 8.9, web-hardening spec "Origin check on cookie-authenticated
		// writes"): every state-changing request authenticated by the
		// session cookie needs an Origin that EXACTLY matches the serving
		// host or an entry in the UI-origin allowlist — a missing Origin is
		// rejected too. SameSite alone cannot carry this: all subdomains of
		// one registrable domain ({org}.testorama.io) are one site, so Lax
		// cookies ride sibling-org requests. Requests that arrived with an
		// Authorization header never set ViaCookie (the header wins, the
		// cookie is not consulted), so bearer lanes skip this gate by
		// construction — a bearer token cannot be sent by a cross-site page
		// the attacker has no script access to.
		if p.ViaCookie && isWriteMethod(r.Method) && !m.cookieOriginAllowed(r) {
			m.denyAudit(r, p, orgPlane(r), "auth/origin-check", map[string]any{
				"reason": "cookie-authenticated write from a non-matching Origin",
				"origin": boundedHeader(r.Header.Get("Origin")),
			})
			writeAuthErr(w, http.StatusForbidden, "cross-origin",
				"cookie-authenticated writes must originate from this server or a configured UI origin",
				"send Origin: <this host> (browsers do on every POST), or have the operator add the UI origin to the allowlist (TESTORAMA_UI_ORIGINS)")
			return
		}

		// ORG RESOLUTION (add-orgs-tenancy slice 2, design rule 7): the
		// org is resolved BEFORE any query runs — here, not per-handler.
		// Order: the principal's org (session membership / PAT org), then
		// the project chain for project-bound routes. An org-bound
		// principal naming a foreign-org project gets the SAME no-leak
		// 404 as a foreign project (the cross-project isolation law,
		// extended one level up); the instance scope ("", the operator
		// principals) rides the project's org on project routes and stays
		// instance-wide on global ones. The stamped org is required input
		// for every org-scoped query the handlers run (WithOrg).
		org := p.OrgID
		// SENSITIVITY GUARD (add-security-gates 4.6): when the test-only
		// bypass is armed, the tenant predicate is deliberately broken —
		// the stamp carries the instance scope so orgEq and the org-plane
		// orgScope check stop separating tenants, and the guard test must
		// observe the isolation suite FAIL (a cross-tenant 200). Never on
		// in production: ArmTenancyBypassForTest panics outside go test.
		if tenancyBypassOn() {
			org = ""
		}
		if route.Kind == KindProject {
			po, exists, rerr := m.resolveProjectOrg(r, project)
			if rerr != nil {
				// Store failure: fail CLOSED — the tenancy gate refuses
				// rather than guessing (a DB blip must not open it).
				writeAuthErr(w, http.StatusServiceUnavailable, "org-resolution-unavailable",
					"the org for this request could not be resolved", "retry; if this persists, an operator must check the database")
				return
			}
			if exists {
				if org != "" && org != po {
					writeNoLeakProject(w, project)
					return
				}
				org = po // the project chain wins (never the schema default)
			}
		}

		// Per-key rate caps sit between authn and authorization (spec 09
		// limits; admin/anonymous principals are not key-rate-capped).
		// USER PRINCIPALS RIDE THE SAME CAPS (add-audit-fixes-4 finding 7):
		// the session lanes are key-equivalent — a logged-in principal
		// exerts the same per-principal load on the API a key would, so
		// the bucket keys on the user id for KindUser exactly as it keys
		// on the key id for KindKey (all of one user's sessions share one
		// bucket — the principal is the load unit, not the credential).
		// The operator planes stay uncapped (KindAdmin/KindAnonymous).
		if (p.Kind == KindKey || p.Kind == KindUser) && m.cfg.Limiter != nil {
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

		// Virtual-project resolution (add-virtual-projects): ONE lookup for
		// the access check, the read-only surface enforcement and the scope
		// check. The SSE + suggest lanes resolve their own ids in
		// checkProject (topic- and query-param-keyed). A resolver STORE
		// failure fails CLOSED (503) — never the real-project fallback
		// (finding 6: that downgrade armed writes on read-only views).
		var vmembers []string
		isVirtual := false
		if route.Kind == KindProject && m.cfg.ResolveVirtualProject != nil {
			ms, isvp, rerr := m.cfg.ResolveVirtualProject(r.Context(), project)
			if rerr != nil {
				m.log.Error("auth: virtual-project resolution failed; failing closed", "project", boundedHeader(project), "err", rerr.Error())
				writeVirtualResolveErr(w)
				return
			}
			if isvp {
				vmembers, isVirtual = ms, true
			}
		}

		// Project isolation BEFORE the scope check - a foreign project is a
		// 404 without existence leak, never a 403 that reveals it exists.
		// The org cross-check rides the same gate on every derived project
		// lane (upload batches, event topics, suggest params).
		if !m.checkProject(w, r, route, project, p, vmembers, isVirtual, org) {
			return
		}

		// Scope check: the one and only (spec 08). 403 names the missing
		// scope so operators can fix the key. KindSelf routes skip it: the
		// resource is the principal itself (own prefs - the handler binds
		// the row to this principal; no scope could widen or narrow that).
		// Project routes resolve the scope IN the route's project: a user
		// principal's flat Scopes are only the union across planes
		// (GrantsIn keeps project A's grant from opening project B, and
		// unions the org CONTENT bundle). ORG-GOVERNANCE routes (members,
		// groups) check the plane-pure GovGrants — content scopes, stars
		// included, never open membership management.
		if route.Kind != KindSelf {
			granted := p.Grants(route.Scope)
			switch route.Kind {
			case KindProject:
				granted = p.GrantsIn(project, route.Scope)
				// A virtual project holds no roles of its own: the scope must
				// come from ANY effective member (GrantsIn embeds the member
				// access check - a scope held only in a foreign member does
				// not pass there).
				if !granted && isVirtual {
					granted = grantsInAnyMember(p, vmembers, route.Scope)
				}
			case KindOrgGov:
				granted = p.GovGrants(route.Scope)
			}
			if !granted {
				m.denyAudit(r, p, orgPlane(r), routeTarget(r), map[string]any{
					"reason": "missing scope", "missing_scope": route.Scope.Resource + ":" + route.Scope.Action,
				})
				writeAuthErr(w, http.StatusForbidden, "forbidden",
					"missing scope: "+route.Scope.Resource+":"+route.Scope.Action,
					"this principal does not carry "+route.Scope.Resource+":"+route.Scope.Action+
						"; ask an admin to extend the key's scopes")
				return
			}
			// The admin planes' star gate: a star with no plane to bound it
			// never opens a plane its owner doesn't reach. INSTANCE plane
			// (KindGlobal): an org-bound star (the org owner's content
			// wildcard, a project-admin override, a PAT under either) 403s —
			// only the instance_admin flag (the operations plane) or an
			// admin-issued UNRESTRICTED key reaches it. ORG-GOVERNANCE plane
			// (KindOrgGov): the plane-pure GovGrants check above already
			// decided for user principals — an org owner's content star must
			// not lock them out of the members they govern — so the gate
			// guards only the KEY lane there (a project-scoped key star
			// never certifies membership management). Narrow explicit scopes
			// are deliberate admin-issued grants and keep their meaning (a
			// scoped read:* key still reads /api/v1/status); the gate runs
			// after the scope check so an under-scoped key still gets the
			// 403 naming its missing scope.
			starGate := route.Kind == KindGlobal ||
				(route.Kind == KindOrgGov && p.Kind != KindUser)
			if starGate && !p.AllProjects() && !p.InstanceAdmin && starScoped(p) {
				m.denyAudit(r, p, orgPlane(r), routeTarget(r), map[string]any{
					"reason": "the admin plane requires an unrestricted principal",
				})
				writeAuthErr(w, http.StatusForbidden, "forbidden",
					"the admin plane requires an unrestricted principal",
					"a project-scoped wildcard never opens this surface - ask for the instance-admin flag, an org governance role, or a global (unrestricted) key")
				return
			}
		}

		next.ServeHTTP(w, r.WithContext(WithPrincipal(WithOrg(r.Context(), org), p)))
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
		// Browser cookie lane (add-security-gates 8.8): a header-less
		// request may carry the __Host-session cookie. It resolves through
		// the SESSION store only — a cookie is never an API key, so a
		// tossed or stale cookie holding a PAT-shaped value cannot ride
		// the key lane. The principal is marked ViaCookie for the origin
		// gate above. The token-shape pre-filter lives in the cookie seam
		// (SessionCookieToken), keeping junk values off the hash lookup.
		if m.cfg.Sessions != nil {
			if ck := sessionCookieToken(r, m.sessionCookieName()); ck != "" {
				if p := m.cfg.Sessions.Authenticate(r.Context(), ck); p != nil {
					// NEVER mutate the resolved principal: the user store's
					// PrincipalFor caches and SHARES one *Principal per user, so
					// a sticky ViaCookie would leak between lanes — the deadly
					// direction is a BEARER request caching ViaCookie=false and
					// the next COOKIE write inheriting it, silently bypassing
					// this gate. The flag is per-REQUEST: copy, mark, return.
					cp := *p
					cp.ViaCookie = true
					return &cp
				}
			}
		}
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
	// lane - same bearer carrier, hashed like keys, resolved to the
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
				Kind: KindKey, ID: rec.ID, Name: rec.Name, OrgID: rec.OrgID, Scopes: set,
				Projects: rec.Projects, PinnedVersion: rec.PinnedVersion, KeyID: rec.ID,
			}
		}
	}
	// OIDC resource-server lane (add-mcp-remote slice 2): a foreign
	// bearer validates against the operator-configured issuer — the
	// ONLY remaining lane. Failure is an INVALID TOKEN (RFC 6750): the
	// challenge names the error so MCP clients and curl users see why,
	// while the body stays this middleware's JSON envelope. The detail
	// (which check failed) is server-side only — the log, never the 401.
	if m.cfg.OIDCBearer != nil {
		if p := m.cfg.OIDCBearer.Authenticate(r.Context(), token); p != nil {
			return p
		}
		w.Header().Set("WWW-Authenticate", `Bearer realm="testorama", error="invalid_token", error_description=`+
			strconv.Quote("the bearer token is not valid for this server (unknown credential, wrong issuer/audience, bad signature or expiry)"))
		writeAuthErr(w, http.StatusUnauthorized, "unauthorized", "invalid bearer token",
			"send a valid Authorization: Bearer credential — a Testorama key/PAT/session token, or an access token from the configured OIDC issuer")
		return nil
	}
	writeAuthErr(w, http.StatusUnauthorized, "unauthorized", "missing API key",
		"send Authorization: Bearer tor_… or X-Testorama-Key: tor_…")
	return nil
}

// resolveProjectOrg runs the configured project-chain resolver (nil
// config = org gate off: bare tests, none-mode single-org servers).
func (m *Middleware) resolveProjectOrg(r *http.Request, project string) (string, bool, error) {
	if m.cfg.ResolveProjectOrg == nil {
		return "", false, nil // no org gate configured (bare tests)
	}
	return m.cfg.ResolveProjectOrg(r.Context(), project)
}

// orgGate cross-checks one derived project lane (upload batch, event
// topic, suggest param) against the principal's org: a foreign-org
// project answers the same byte-identical no-leak 404. Returns false
// when it wrote the response.
func (m *Middleware) orgGate(w http.ResponseWriter, r *http.Request, org, project string) bool {
	if org == "" || m.cfg.ResolveProjectOrg == nil {
		return true
	}
	po, exists, rerr := m.cfg.ResolveProjectOrg(r.Context(), project)
	if rerr != nil {
		writeAuthErr(w, http.StatusServiceUnavailable, "org-resolution-unavailable",
			"the org for this request could not be resolved", "retry; if this persists, an operator must check the database")
		return false
	}
	if exists && po != org {
		writeNoLeakProject(w, project)
		return false
	}
	return true
}

// orgGateRun is orgGate's law for testRun.<id> topics (run-9 LOW,
// fix-audit-run9): the tenant in effect is the PRINCIPAL's org first
// (the events lane resolves no project org — an unrestricted key
// bound to org A is org A's tenant even on the default host), else
// the request's org; "" is the operator lane and passes by design
// (the existing admin-token law). A FOREIGN-org run — and an UNKNOWN
// id equally: testRun ids are caller-chosen strings, and admitting
// one would stream whichever org mints it after subscribe — answers
// one uniform 404 that never echoes the id (no existence oracle;
// byte-identical for foreign and unknown). A resolver failure fails
// CLOSED (the orgGate law: a DB blip must not open the tenancy gate).
func (m *Middleware) orgGateRun(w http.ResponseWriter, r *http.Request, org, run string, p *Principal) bool {
	tenant := org
	if p != nil && p.OrgID != "" {
		tenant = p.OrgID
	}
	if tenant == "" || m.cfg.ResolveTestRunOrg == nil {
		return true
	}
	ro, exists, rerr := m.cfg.ResolveTestRunOrg(r.Context(), run)
	if rerr != nil {
		writeAuthErr(w, http.StatusServiceUnavailable, "org-resolution-unavailable",
			"the org for this request could not be resolved", "retry; if this persists, an operator must check the database")
		return false
	}
	if !exists || ro != tenant {
		writeAuthErr(w, http.StatusNotFound, "testrun-not-found",
			"no such testRun in your org",
			"subscribe with a run id from your own org, or use project.<id> topics")
		return false
	}
	return true
}

// checkProject enforces isolation; it returns false when it wrote the
// response (404-no-leak for foreign projects). vmembers/isVirtual carry
// the KindProject virtual resolution from Wrap (one lookup, three
// checks). org is the resolved request org ("" = instance scope — the
// operator passes every org gate by design).
func (m *Middleware) checkProject(w http.ResponseWriter, r *http.Request, route Route, project string, p *Principal, vmembers []string, isVirtual bool, org string) bool {
	switch route.Kind {
	case KindProject:
		if isVirtual {
			// Visibility law: access to ≥1 member; zero members = the same
			// no-leak 404 as a foreign real project.
			if !virtualAccess(w, p, project, vmembers) {
				return false
			}
			// Slice-1 read-only surface set: the uniform pointed refusal for
			// every write scope and every real-project-owned read surface.
			if !VirtualSurfaceAllowed(route.Scope) {
				writeVirtualReadonly(w, route.Scope)
				return false
			}
			return true // scope check follows in Wrap (any-member GrantsIn)
		}
		if !p.AllowedProject(project) {
			writeNoLeakProject(w, project)
			return false
		}
	case KindUploadStatus:
		if m.cfg.ResolveUploadProject != nil {
			if bp, ok := m.cfg.ResolveUploadProject(r.Context(), lastSegment(r.URL.Path)); ok {
				if !m.orgGate(w, r, org, bp) {
					return false
				}
				if !p.AllowedProject(bp) {
					// Same shape as the handler's own batch-not-found.
					writeAuthErr(w, http.StatusNotFound, "batch-not-found", "no such upload batch", "")
					return false
				}
			}
		}
	case KindEvents:
		// Topics arrive comma-joined AND repeated (?topics=a,b&topics=c) -
		// every part is checked, mirroring the SSE handler's parse.
		//
		// Scoped-key rule: a non-AllProjects principal may subscribe with
		// explicit project.<id> topics ONLY. Every widening shape is denied
		// per part - "*" (alone OR mixed with allowed topics: the live
		// manager treats any set containing "*" as match-all, so
		// "*,project.mine" would stream foreign frames) and empty entries
		// (absent/blank topics = stream everything). The guard is
		// structural, never keyed on "some explicit topic exists".
		explicit := false
		for _, raw := range r.URL.Query()["topics"] {
			for _, topic := range splitTopics(raw) {
				if topic == "" || topic == "*" {
					if !p.AllProjects() {
						m.denyAudit(r, p, org, routeTarget(r), map[string]any{
							"reason": "the global event stream requires an unrestricted key",
							"topic":  boundedHeader(topic),
						})
						writeAuthErr(w, http.StatusForbidden, "forbidden",
							"the global event stream requires an unrestricted key",
							"subscribe to explicit topics (?topics=project.<id>,…) scoped to your key's projects")
						return false
					}
					continue
				}
				explicit = true
				if pid, ok := topicProject(topic); ok {
					// ORG FIRST (slice 2): every explicit project topic is org-
					// gated — even an UNRESTRICTED principal (empty project
					// list) never streams a foreign org's frames; the gate is
					// byte-identical to the foreign-project 404.
					if !m.orgGate(w, r, org, pid) {
						return false
					}
					if !p.AllowedProject(pid) {
						// Virtual topics (add-virtual-projects): admitted with access
						// to ≥1 member - the SSE handler fans project.<vp> over the
						// effective member topics; the frame gate then gates per
						// member exactly as today.
						if m.cfg.ResolveVirtualProject != nil {
							ms, vok, rerr := m.cfg.ResolveVirtualProject(r.Context(), pid)
							if rerr != nil {
								m.log.Error("auth: virtual-project resolution failed; failing closed", "project", boundedHeader(pid), "err", rerr.Error())
								writeVirtualResolveErr(w)
								return false
							}
							if vok {
								if !virtualAccess(w, p, pid, ms) {
									return false
								}
								continue
							}
						}
						writeNoLeakProject(w, pid)
						return false
					}
				}
				// testRun.<id> topics: testRun ids are caller-chosen strings with
				// no testRun→project mapping on the stream, so a project-scoped
				// key subscribing one would stream FOREIGN projects' frames
				// (cross-project leak). DECISION: testRun topics are denied to
				// project-scoped keys ENTIRELY - resolving testRun→project at
				// subscribe time would need a DB lookup per topic and still
				// leave the long-lived stream unscoped for ids created after
				// subscribe. project.<id> topics carry the same frames for the
				// key's own projects, so nothing legitimate is lost. The 403 is
				// uniform for every testRun id - no existence oracle.
				if isTestRunTopic(topic) {
					if !p.AllProjects() {
						m.denyAudit(r, p, org, routeTarget(r), map[string]any{
							"reason": "testRun topics require an unrestricted key",
							"topic":  boundedHeader(topic),
						})
						writeAuthErr(w, http.StatusForbidden, "forbidden",
							"testRun topics require an unrestricted key",
							"subscribe with project.<id> topics scoped to your key's projects instead")
						return false
					}
					// ORG FIRST for the admitted class too (run-9 LOW,
					// fix-audit-run9 — the run-3 replay sibling's law for runs):
					// an unrestricted key is still a TENANT's key; the run's org
					// must match before the stream opens (live frames AND
					// Last-Event-ID replay both ride this subscribe-time gate).
					// Unknown ids refuse like foreign ones (uniform, no oracle).
					if !m.orgGateRun(w, r, org, topic[len("testrun."):], p) {
						return false
					}
				}
			}
		}
		if !p.AllProjects() && !explicit {
			// No topics parameter at all - for a scoped key that is the same
			// widening as "*" (the stream handler treats empty as match-all).
			m.denyAudit(r, p, org, routeTarget(r), map[string]any{
				"reason": "the global event stream requires an unrestricted key (no topics parameter)",
			})
			writeAuthErr(w, http.StatusForbidden, "forbidden",
				"the global event stream requires an unrestricted key",
				"subscribe to explicit topics (?topics=project.<id>,…) scoped to your key's projects")
			return false
		}
	case KindSuggest:
		if pid := r.URL.Query().Get("project"); pid != "" {
			// ORG FIRST (slice 2): same law as events — every named project
			// is org-gated before the access check.
			if !m.orgGate(w, r, org, pid) {
				return false
			}
			if !p.AllowedProject(pid) {
				// Virtual ids ride the same ≥1-member law (the suggestion lane
				// reads run data through the query seam).
				if m.cfg.ResolveVirtualProject != nil {
					ms, vok, rerr := m.cfg.ResolveVirtualProject(r.Context(), pid)
					if rerr != nil {
						m.log.Error("auth: virtual-project resolution failed; failing closed", "project", boundedHeader(pid), "err", rerr.Error())
						writeVirtualResolveErr(w)
						return false
					}
					if vok {
						if !virtualAccess(w, p, pid, ms) {
							return false
						}
						break
					}
				}
				writeNoLeakProject(w, pid)
				return false
			}
		}
	}
	return true
}

func (m *Middleware) Mode() string { return m.cfg.Mode }

// sessionCookieName resolves the cookie-lane name (default the
// __Host-session constant).
func (m *Middleware) sessionCookieName() string {
	if m.cfg.SessionCookie != "" {
		return m.cfg.SessionCookie
	}
	return HostSessionCookie
}

// cookieOriginAllowed is the strict Origin check for cookie lanes: the
// Origin header MUST be present and exactly match the serving host
// (scheme-insensitive host:port compare, trailing DNS dot shed — RFC
// 3986 dot labeling, the orgURL host seam's precedent) or one of the
// configured UI origins (canonical scheme://host[:port]). "null" and
// malformed origins never pass.
func (m *Middleware) cookieOriginAllowed(r *http.Request) bool {
	return CookieOriginAllowed(r, m.cfg.UIOrigins)
}

// OriginIsHost is the same-host half of the ONE strict Origin law: the
// header, when parseable as an origin, names exactly the serving host
// (scheme-insensitive host:port compare, trailing DNS dot shed — RFC
// 3986 dot labeling, the orgURL host seam's precedent). Suffix
// lookalikes (evil.example.com vs example.com, notexample.com) are NOT
// the host; the compare is byte-exact after the case/dot fold. Login's
// delivery decision needs this half apart from the allowlist half
// (same-host keeps the cookie even under bearer mode; an allowlisted
// CROSS-SITE origin is the bearer lane's).
func OriginIsHost(r *http.Request) bool {
	o := strings.TrimSpace(r.Header.Get("Origin"))
	if o == "" {
		return false
	}
	u, err := url.Parse(o)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	return strings.TrimSuffix(strings.ToLower(u.Host), ".") == strings.TrimSuffix(strings.ToLower(r.Host), ".")
}

// CookieOriginAllowed is the ONE strict Origin law for cookie lanes
// (add-security-gates 8.9): shared by the auth middleware's
// write-gate, login's delivery decision and the SSO/MCP cookie
// fallbacks. Origin MUST be present and equal the serving host or an
// allowlisted UI origin — SameSite alone is never the answer (all
// subdomains of one registrable domain are one site, so Lax cookies
// ride sibling-org requests).
func CookieOriginAllowed(r *http.Request, uiOrigins []string) bool {
	if OriginIsHost(r) {
		return true
	}
	o := strings.TrimSpace(r.Header.Get("Origin"))
	for _, allowed := range uiOrigins {
		if strings.EqualFold(allowed, o) {
			return true
		}
	}
	return false
}

// clientIP resolves the request's client IP for the pre-auth bucket:
// peer IP, or the forwarded client when the peer is a trusted proxy.
func (m *Middleware) clientIP(r *http.Request) string {
	return m.cfg.TrustedProxies.ClientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For"))
}

// --- helpers -----------------------------------------------------------------------

// denyAudit records one AUTHZ-DENY row (add-security-gates 6.5: every
// 403 this middleware answers is audited with principal and tenant).
// Best effort like every audit write; the org plane in effect is the
// tenant marker ("" = the instance scope — the operator plane). The
// target carries method+path ONLY, never the query string (a key in a
// query string must never reach the audit log), and no token ever
// enters the row — the principal is named by its actor string.
func (m *Middleware) denyAudit(r *http.Request, p *Principal, org, target string, reason map[string]any) {
	if m.cfg.DenyAudit == nil {
		return
	}
	// TENANT STAMP (run-9 LOW, fix-audit-run9): the ACTING principal's
	// org first — it is in hand at deny time, while the context stamp
	// (WithOrg/WithPrincipal) rides the ACCEPT path only, so the
	// orgPlane lookup callers pass is structurally context-empty here.
	// The passed org plane is the fallback (the request's resolved org);
	// empty stays empty — the writer's instance-scope law (DefaultOrgID
	// stamp) then applies, which is correct for operator-lane rows.
	tenant := org
	if p != nil && p.OrgID != "" {
		tenant = p.OrgID
	}
	m.cfg.DenyAudit.Record(r.Context(), AuditEntry{
		Actor: p.Actor(), Action: AuditAuthzDeny, Target: target,
		Org:      tenant,
		After:    reason,
		SourceIP: SourceIP(r.RemoteAddr),
	})
}

// orgPlane names the tenant plane for a deny row: the PRINCIPAL's org
// on the non-project planes (KindGlobal/KindOrgGov — the org a session
// or PAT belongs to), the org the request carried at denial time
// otherwise. Empty is the instance scope (the operator lanes).
func orgPlane(r *http.Request) string {
	if p := PrincipalFromContext(r.Context()); p != nil && p.OrgID != "" {
		return p.OrgID
	}
	return OrgFromContext(r.Context())
}

// routeTarget is the deny row's target: method + path, query stripped.
func routeTarget(r *http.Request) string {
	return r.Method + " " + r.URL.Path
}

// boundedHeader caps one attacker-controllable header value for a deny
// row (junk traffic must not bloat audit_log; the audit writer bounds
// the JSON snapshot too — this is the first, cheap cut).
func boundedHeader(v string) string {
	const n = 256
	if len(v) <= n {
		return v
	}
	return v[:n] + "…<truncated>"
}

func writeNoLeakProject(w http.ResponseWriter, project string) {
	// Byte-identical to the ingest service's genuine unknown-project 404 -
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

// VirtualReadScopes lists the scope resources whose READ action serves
// a virtual project (add-virtual-projects slice 1 - the read-only view
// set): testRun lists/details/reports, results + trees, cases +
// history, properties, facets, dashboards (honestly empty), and the
// suggestion lane. Every write scope - and every read surface whose
// data is real-project-owned (triage, defects, mutes, requirements,
// saved filters, settings, metrics, snapshots, trackers, links) -
// refuses with 400 virtual-project-readonly.
var VirtualReadScopes = map[string]bool{
	"testruns": true, "results": true, "testcases": true,
	"properties": true, "facets": true, "dashboards": true,
	"query": true,
}

// VirtualSurfaceAllowed reports whether a route's scope is part of the
// virtual read set.
func VirtualSurfaceAllowed(sc Scope) bool {
	return sc.Action == "read" && VirtualReadScopes[sc.Resource]
}

// writeVirtualReadonly is the uniform pointed refusal for real-project
// surfaces addressed through a virtual project id.
func writeVirtualReadonly(w http.ResponseWriter, scope Scope) {
	writeAuthErr(w, http.StatusBadRequest, "virtual-project-readonly",
		"virtual projects are read-only views: "+scope.Resource+":"+scope.Action+" is a real-project surface",
		"open one of the member projects (see GET /api/v1/projects) - uploads, triage, defects, requirements, settings and every write stay in real projects")
}

// writeVirtualResolveErr is the fail-closed answer when the virtual
// resolver's store read fails (add-audit-fixes-3 finding 6): the
// unresolved id is NEVER treated as a real project — the read-only
// virtual surface (and the org/visibility gates behind it) cannot be
// downgraded by a transient store failure. Same posture as the
// org-resolution gate: 503, retryable, no existence oracle.
func writeVirtualResolveErr(w http.ResponseWriter) {
	writeAuthErr(w, http.StatusServiceUnavailable, "virtual-resolution-unavailable",
		"the virtual-project resolution for this request could not be completed",
		"retry; if this persists, an operator must check the database")
}

// virtualAccess admits a principal with access to at least one member
// (the virtual-projects visibility law). No member → the same no-leak
// 404 as a foreign real project.
func virtualAccess(w http.ResponseWriter, p *Principal, project string, members []string) bool {
	if anyMemberAllowed(p, members) {
		return true
	}
	writeNoLeakProject(w, project)
	return false
}

// anyMemberAllowed: ≥1 member in the principal's reach (or unrestricted).
func anyMemberAllowed(p *Principal, members []string) bool {
	if p == nil {
		return false
	}
	if p.AllProjects() {
		return true
	}
	for _, m := range members {
		if p.AllowedProject(m) {
			return true
		}
	}
	return false
}

// grantsInAnyMember: the scope held in ANY member (a user's per-project
// bundle - GrantsIn embeds the member access check itself).
func grantsInAnyMember(p *Principal, members []string, required Scope) bool {
	for _, m := range members {
		if p.GrantsIn(m, required) {
			return true
		}
	}
	return false
}

// starScoped reports whether the principal holds any *-resource scope
// (the full wildcard or a partial one like *:write). On KindGlobal routes
// a project-scoped star never opens the plane (see Wrap).
func starScoped(p *Principal) bool {
	if p == nil {
		return false
	}
	for _, sc := range p.Scopes {
		if sc.Resource == "*" {
			return true
		}
	}
	return false
}

// table): the env token wins (locked-env rule); else a stored digest is
// reused; else a fresh token is minted, printed ONCE, digest stored.
type AdminTokenStore interface {
	AdminTokenDigest(ctx context.Context) (string, bool, error)
	SetAdminTokenDigest(ctx context.Context, digestHex string) error
}

// BootstrapAdmin resolves the effective admin digest. Returns the digest
// and the one-time plaintext token ("" unless freshly minted - the caller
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
			// hex-decode-failing on every boot - a permanent admin lockout.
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
