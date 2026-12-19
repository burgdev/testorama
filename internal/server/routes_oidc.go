// routes_oidc.go — the OIDC single sign-on flow on the login plane
// (openspec add-mcp-oidc). Four mounts, all KindPublic to the scope
// middleware (the auth/login precedent: mount-public, self-guarded by
// the SAME per-IP login limiter) and all inert unless the operator
// configured an issuer (OIDC is OFF by default — the honest 503):
//
//	GET  /api/v1/auth/oidc/status    the login door probes this: is SSO
//	                                 configured, and under what issuer?
//	GET  /api/v1/auth/oidc/login     start: 302 to the issuer's
//	                                 authorize endpoint (state + PKCE
//	                                 challenge; the state cookie rides
//	                                 along httpOnly)
//	GET  /api/v1/auth/oidc/callback  the issuer returns here; state +
//	                                 cookie + code are redeemed
//	                                 (the flow is a DATABASE row —
//	                                 claimed by delete, so any replica
//	                                 finishes the sign-in; the PKCE
//	                                 verifier sealed at rest in it),
//	                                 identity maps through the
//	                                 (issuer, sub) binding — onto an
//	                                 EXISTING user by verified email, or
//	                                 onto an account created at this
//	                                 sign-in while auth.oidc_auto_create_users
//	                                 is on (add-oidc-jit-provisioning) —
//	                                 the operator's role map is applied,
//	                                 a login session is minted and set as
//	                                 the httpOnly tor_session cookie,
//	                                 and the browser lands back on the
//	                                 SPA's /login with sso=ok
//	POST /api/v1/auth/oidc/session   the SPA's claim: exchange the
//	                                 tor_session cookie for the same
//	                                 token in its Bearer slot
//	                                 (same-origin only)
//	GET /login                       the front door (add-sso-onboarding):
//	                                 302 into the flow when SSO is on,
//	                                 the SPA shell otherwise (?sso=…
//	                                 landing, ?local=1 hatch, SSO off)
//
// The flow diagram and the credential fallback matrix live in
// openspec/changes/add-mcp-oidc/design.md and docs/developers/mcp/.
package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// errOIDCNoAccount marks a just-in-time creation the callback refused
// and named in the server log (design §4): the caller lands the one
// refusal shape without logging the cause twice.
var errOIDCNoAccount = errors.New("oidc: no account could be created")

// oidcLoginPerMin shares the login plane's per-IP bucket with the
// password route (loginLimiter): one SSO is three requests (start,
// callback, claim) against the same 10/min budget as three password
// attempts — brute-force equivalence across the two doors.
const oidcStateTTLSeconds = 600 // mirrors the provider's 10-minute request TTL

func (s *Server) routesOIDC(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/auth/oidc/status", s.handleOIDCStatus)
	m.HandleFunc("GET /api/v1/auth/oidc/login", s.handleOIDCLogin)
	m.HandleFunc("GET /api/v1/auth/oidc/callback", s.handleOIDCCallback)
	m.HandleFunc("POST /api/v1/auth/oidc/session", s.handleOIDCClaim)
	// The SPA login path's front door (add-sso-onboarding task 3):
	// registered as an exact pattern so it wins over the shell's "GET /"
	// catch-all — the door either redirects into the SSO flow or serves
	// the shell itself. It stays in shellPathExact (routes_ui.go): the
	// shell path IS still a client route whenever this handler delegates.
	m.HandleFunc("GET /login", s.handleLoginDoor)
}

// oidcUnavailable is the honest OFF answer: OIDC is opt-in, so the
// surfaces stay mounted and explain themselves (the login-unavailable
// precedent).
func (s *Server) oidcUnavailable(w http.ResponseWriter) bool {
	if s.oidc != nil {
		return false
	}
	guidance := "set auth.oidc_issuer_url + auth.oidc_client_id in testorama.toml (env TESTORAMA_OIDC_ISSUER_URL / TESTORAMA_OIDC_CLIENT_ID) and restart to turn on single sign-on"
	if s.sessions == nil {
		guidance = "oidc login needs the user login plane (auth.mode keys or single-admin; mode none has none). " + guidance
	}
	s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
		Code: "oidc-unavailable", Message: "single sign-on is not configured on this server",
		Guidance: guidance})
	return true
}

// oidcLimiterAllow is the shared per-IP gate (the password login's
// bucket, the same honest 429).
func (s *Server) oidcLimiterAllow(w http.ResponseWriter, r *http.Request) bool {
	if ok, wait := s.loginLimiter.Allow(s.clientIP(r), auth.Now()); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
		s.writeJSON(w, http.StatusTooManyRequests, &ingest.APIError{Status: 429,
			Code: "rate-limited", Message: "too many login attempts",
			Guidance: "retry after the Retry-After interval (per-IP login cap, " +
				strconv.Itoa(loginPerMin) + "/min)"})
		return false
	}
	return true
}

// handleOIDCStatus answers the login door's probe: is SSO on, and what
// issuer backs the button. The issuer URL is public by nature (every
// authorize redirect carries it); no secrets cross.
func (s *Server) handleOIDCStatus(w http.ResponseWriter, r *http.Request) {
	if s.sessions == nil {
		s.writeJSON(w, http.StatusOK, map[string]any{"configured": false})
		return
	}
	if s.oidc == nil {
		s.writeJSON(w, http.StatusOK, map[string]any{"configured": false})
		return
	}
	cfg := s.oidc.Config()
	s.writeJSON(w, http.StatusOK, map[string]any{
		"configured": true, "issuer": cfg.IssuerURL, "scopes": cfg.Scopes,
	})
}

// oidcNext sanitizes the ?next= resume path: same-origin relative
// only — a scheme-relative (//host), backslashed or absolute value is
// dropped to the default. The SPA re-validates on landing; this is the
// server-side half of open-redirect hygiene. Control characters are
// rejected wholesale (fix round finding 7): nothing below 0x20 (CRLF,
// NUL, tab…) and no DEL ever rides into a Location header, even
// percent-decoded later.
func oidcNext(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") || raw == "/" {
		return ""
	}
	if strings.HasPrefix(raw, "//") || strings.HasPrefix(raw, "/\\") ||
		strings.HasPrefix(raw, "/*") {
		return ""
	}
	// The size bound (add-oidc-state-store, design 6.8): the path is
	// PERSISTED with the flow, so a value past the bound is dropped like
	// an attack value — and the same cut is re-applied at the callback's
	// read of the row (a row is data, not a verdict). The cut also caps
	// the landing's Location.
	if len(raw) > auth.OIDCMaxNextBytes {
		return ""
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < 0x20 || raw[i] == 0x7f {
			return ""
		}
	}
	return raw
}

// oidcBase resolves the externally visible origin for redirect_uri
// building: config BaseURL when the operator pinned one (the proxied
// deployment story), else the request's own scheme+host.
func (s *Server) oidcBase(r *http.Request) string {
	if b := strings.TrimSuffix(s.cfg.BaseURL, "/"); b != "" {
		return b
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// oidcSecure decides the cookies' Secure flag (fix round finding 3):
// from the EXTERNALLY VISIBLE scheme, not r.TLS — behind a
// TLS-terminating proxy the request arrives plain HTTP while the
// browser sees https, and the tor_session bearer cookie must never
// ship without Secure there. oidcBase already folds in the operator's
// base_url, so https there means https outside.
func (s *Server) oidcSecure(r *http.Request) bool {
	return strings.HasPrefix(s.oidcBase(r), "https://")
}

// handleLoginDoor is the front door (add-sso-onboarding task 3, the
// owner ask: "should not the testorama login automatically redirect to
// SSO if enabled?"). With single sign-on configured it answers 302 into
// the flow instead of rendering the local form first — the browser ends
// up on the CONFIGURED issuer's authorize endpoint with state + PKCE,
// exactly the hand the SSO button deals.
//
// The redirect target is issuer-config-only BY CONSTRUCTION: the door
// 302s to the server's own flow start (/api/v1/auth/oidc/login), and
// only that handler builds an authorize URL — from the operator's
// issuer, never from the request. No parameter on /login can bend the
// chain anywhere else; ?next= rides sanitized (oidcNext) as a
// same-origin relative resume path. The door draws no limiter budget
// itself; the flow start does, once, like any SSO begin.
//
// Three shapes serve the SPA shell instead of redirecting:
//
//   - the callback landing (?sso=…): the issuer just returned the
//     browser here to finish the session claim — redirecting again
//     would bounce a completed flow straight back to the issuer;
//   - the local-form escape hatch (?local=1) while local password
//     logins exist (the user login plane on). When only SSO exists the
//     hatch is refused: no local-form surface at all;
//   - single sign-on off (no issuer configured): the door stays the
//     SPA's own, exactly as before this change.
func (s *Server) handleLoginDoor(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	localHatch := q.Get("local") == "1" && s.sessions != nil
	if s.oidc != nil && s.sessions != nil && !q.Has("sso") && !localHatch {
		flow := "/api/v1/auth/oidc/login"
		if next := oidcNext(q.Get("next")); next != "" {
			flow += "?next=" + url.QueryEscape(next)
		}
		// Per-request door: whether SSO answers is boot config, but the
		// hop itself must never be served from any cache that outlives a
		// restart or a config flip (the shell document itself is
		// no-cache for the same reason).
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, flow, http.StatusFound)
		return
	}
	s.handleUIShell(w, r)
}

// handleOIDCLogin starts the flow. Operator-facing failures (limiter,
// misconfiguration, discovery) answer JSON here — this is the surface
// an operator curls while wiring SSO; the callback (mid-flow, a human
// is waiting) redirects errors back to the SPA instead.
func (s *Server) handleOIDCLogin(w http.ResponseWriter, r *http.Request) {
	if s.oidcUnavailable(w) {
		return
	}
	if !s.oidcLimiterAllow(w, r) {
		return
	}
	next := oidcNext(r.URL.Query().Get("next"))
	login, err := s.oidc.StartLogin(r.Context(),
		s.oidcBase(r)+"/api/v1/auth/oidc/callback", next, s.clientIP(r))
	if err != nil {
		// Operator-facing failure: the DETAIL (discovery URLs, upstream
		// messages) goes to the server log; the client gets the generic
		// shape + the operator pointer (fix round finding 4 — never leak
		// upstream internals to an unauthenticated caller).
		if errors.Is(err, auth.ErrOIDCBusy) {
			s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
				Code: "oidc-busy", Message: "too many single sign-ins are in flight from this client",
				Guidance: "finish or wait for an in-flight sign-in to expire (10-minute budget), then retry"})
			return
		}
		if errors.Is(err, auth.ErrOIDCRedirectURI) {
			// The redirect URI is persisted with the flow and bounded: a
			// base past the bound (an absurd Host header, a base_url
			// nobody wrote) is refused before anything is written.
			s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400,
				Code: "oidc-redirect-uri", Message: "the redirect URI for single sign-on is too long",
				Guidance: "set server.base_url to the externally visible origin (at most 2048 bytes) or send a shorter Host header"})
			return
		}
		if errors.Is(err, auth.ErrOIDCStore) {
			// The flow state's store failed: the logged 500 the session
			// mint's failure gets — never a discovery shape.
			s.log.Error("oidc state store failed at the sign-in start", "err", err.Error())
			s.writeErr(w, err)
			return
		}
		s.log.Error("oidc login start failed", "err", err.Error(), "issuer", s.cfg.OIDCIssuerURL)
		s.writeJSON(w, http.StatusBadGateway, &ingest.APIError{Status: 502,
			Code: "oidc-discovery", Message: "the configured single sign-on issuer could not be reached or validated",
			Guidance: "check the issuer URL and the server log (this error's detail is server-side only); a common cause is an issuer mismatch in the discovery document"})
		return
	}
	// The state cookie: httpOnly (script never reads it), SameSite=Lax
	// (top-level navigations to the issuer carry it; cross-site fetches
	// do not), scoped to the flow's own paths, 10-minute life. The
	// callback requires parameter == cookie == a live store entry — the
	// state-fixation guard.
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is conditional by design: set whenever the externally visible scheme is https (oidcSecure: the operator's base_url when set, else the request's own TLS), off only for the http development mode; HttpOnly and SameSite=Lax are set (fix-lint-gosec, R-LG-8)
		Name: auth.OIDCStateCookie, Value: login.State, Path: "/api/v1/auth/oidc",
		MaxAge: oidcStateTTLSeconds, HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: s.oidcSecure(r),
	})
	http.Redirect(w, r, login.AuthorizeURL, http.StatusFound)
}

// oidcFinish redirects the browser back to the SPA's login door with
// the outcome (ok or an error reason slug the SPA renders honestly).
func (s *Server) oidcFinish(w http.ResponseWriter, r *http.Request, outcome string, next string) {
	q := url.Values{}
	if outcome != "ok" {
		q.Set("sso", "err")
		q.Set("reason", outcome)
	} else {
		q.Set("sso", "ok")
		if next != "" {
			q.Set("next", next)
		}
	}
	// The state cookie is single-use and the flow is over either way.
	// DELETION cookie (MaxAge: -1, empty value) with the SAME conditional
	// Secure as the state cookie above (the parity follow-up add-security-gates
	// tracked, closed by fix-lint-gosec: an https response never sets a
	// cookie without Secure, and the http development mode keeps it off,
	// since a browser refuses a Secure cookie from an http origin);
	// HttpOnly is set, the value carries nothing (semgrep triage).
	// nosemgrep: go-http-cookie-flags
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is the state cookie's own conditional by design (oidcSecure), the parity the comment above names (fix-lint-gosec, R-LG-8)
		Name: auth.OIDCStateCookie, Value: "", Path: "/api/v1/auth/oidc",
		MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: s.oidcSecure(r),
	})
	http.Redirect(w, r, "/login?"+q.Encode(), http.StatusFound)
}

// handleOIDCCallback redeems the issuer's redirect: state binding,
// PKCE exchange, identity mapping, session mint, cookie. Errors
// redirect to the SPA with a reason slug (a human just came back from
// their IdP; they get the login door with an honest message, never a
// bare JSON wall).
func (s *Server) handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	if s.oidcUnavailable(w) {
		return
	}
	if !s.oidcLimiterAllow(w, r) {
		return
	}
	ip := s.clientIP(r)
	// The refusal's audit row rides the request's context, handed in at
	// each call: the closure takes ctx instead of reaching for the
	// captured request (fix-lint-context, R-LC-1; the lifetime is the
	// request's own, unchanged).
	fail := func(ctx context.Context, reason string) {
		// The row carries the reason SLUG (add-oidc-jit-provisioning, P22):
		// the cause an administrator needs is in the server log, never in
		// the browser — one refusal shape, no account oracle.
		s.audit.Record(ctx, auth.AuditEntry{
			Actor: "oidc:" + ip, Action: "user.login.failed", Target: "auth.oidc", SourceIP: ip,
			After: map[string]any{"reason": reason},
		})
		s.oidcFinish(w, r, reason, "")
	}
	q := r.URL.Query()
	if e := q.Get("error"); e != "" {
		fail(r.Context(), "idp")
		return
	}
	code, stateParam := q.Get("code"), q.Get("state")
	var cookieState string
	if c, err := r.Cookie(auth.OIDCStateCookie); err == nil {
		cookieState = c.Value
	}
	// The flow is a database row: Redeem reads it once (the next path
	// rides the consumed row) and claims it by delete; the exchange
	// presents the row's own redirect URI (add-oidc-state-store).
	ident, err := s.oidc.Redeem(r.Context(), stateParam, cookieState, code)
	if err != nil {
		if errors.Is(err, auth.ErrOIDCStore) {
			// The store failed (the database answered an error): the
			// logged 500 the session mint's failure gets, no reason slug.
			s.log.Error("oidc state store failed at the callback", "err", err.Error())
			s.writeErr(w, err)
			return
		}
		if errors.Is(err, auth.ErrOIDCSeal) {
			// THE CAUSE, in the server log alone (add-oidc-state-store,
			// design §3): the slug is the one refusal shape, and an
			// operator whose replicas run two peppers (the ephemeral
			// pepper's trap) reads it here. The chain's text names the
			// class and the cipher's verdict — never a byte of the state
			// or the verifier (P8 reads the error texts).
			s.log.Warn("oidc sign-in refused: the flow state does not open — sealed under another pepper, or altered", "err", err.Error())
		}
		switch {
		case errors.Is(err, auth.ErrOIDCState):
			fail(r.Context(), "state")
		case errors.Is(err, auth.ErrOIDCExchange):
			fail(r.Context(), "exchange")
		case errors.Is(err, auth.ErrOIDCDiscovery):
			fail(r.Context(), "idp")
		default:
			fail(r.Context(), "idp")
		}
		return
	}
	// A row is data, not a verdict: the persisted path is re-sanitized
	// at the read (design 6.8) — an honest row lands as it would have.
	next := oidcNext(ident.Next)

	// Identity mapping (fix round findings 1+2): the (issuer, sub)
	// BINDING decides first — once a subject is linked to an account,
	// SSO maps through the binding FOREVER, so an email change at the
	// IdP can never remap the sign-in onto a different (e.g. admin)
	// account. A first login bootstraps the binding through the verified
	// email onto an EXISTING account — or, only while
	// auth.oidc_auto_create_users is on, creates one (add-oidc-jit-
	// provisioning, design §3 and §4). Duplicate/ambiguous emails fail
	// CLOSED (GetUserByEmail refuses to pick a row); an unverified (or
	// absent) email never bootstraps, creation or not.
	//
	// THE ORDER (design §3): the limiter ran first; the required-claim
	// gate runs before any lookup; a bound account that is disabled is
	// refused before any session row; the role sync runs last, for a
	// created account, a first binding and a bound return alike.
	pol := s.oidc.Config().Provisioning
	if !pol.Admits(ident.Claims) {
		// THE REQUIRED-CLAIM GATE (design §7): an unauthorized subject
		// never creates, binds or mints, and learns nothing — the row and
		// the slug are one shape with every refusal, and the server log
		// names the cause: a subject that does not hold the value, or — when
		// the gate is CLOSED (fix-oidc-gate-keeps-on: a value or claim name
		// past its shape at a policy built without the validation) — a
		// configuration that did not validate, which the boot line names
		// too (an administrator is not sent to the issuer's groups for it).
		if pol.GateClosed {
			s.log.Info("oidc sign-in refused: the required-claim gate is closed (the configuration did not validate)", "sub", ident.Sub, "claim", pol.RolesClaim)
		} else {
			s.log.Info("oidc sign-in refused: the required claim is not held", "sub", ident.Sub, "claim", pol.RolesClaim)
		}
		fail(r.Context(), "no-account")
		return
	}
	issuer := s.oidc.Config().IssuerURL
	u, err := s.users.UserByOIDCIdentity(r.Context(), issuer, ident.Sub)
	if err != nil && !errors.Is(err, auth.ErrNotFound) {
		s.log.Error("oidc identity lookup failed", "err", err.Error(), "sub", ident.Sub)
		fail(r.Context(), "idp")
		return
	}
	created := false // whether THIS sign-in created the account (the log line)
	if errors.Is(err, auth.ErrNotFound) {
		// First login for this subject: bootstrap through the verified
		// email, then bind. An unverified (or absent) email never
		// bootstraps (ident.EmailVerified folds in the explicit-false and
		// missing-claim policy from the provider) — creation or not.
		if ident.Email == "" || !ident.EmailVerified {
			fail(r.Context(), "email-unverified")
			return
		}
		u, err = s.users.GetUserByEmail(r.Context(), ident.Email)
		if errors.Is(err, auth.ErrNotFound) && pol.AutoCreate {
			u, err = s.oidcCreateAccount(r.Context(), pol, issuer, ident, ip)
			created = err == nil
		}
		if err != nil || u.Disabled {
			// One honest shape for unknown, duplicate-email, disabled and
			// every creation refusal — no account oracle, never an
			// arbitrary row; the cause is in the server log.
			switch {
			case u != nil && u.Disabled:
				s.log.Info("oidc sign-in refused: the account with that email is disabled", "user", u.ID, "sub", ident.Sub)
			case errors.Is(err, auth.ErrNotFound):
				s.log.Info("oidc sign-in refused: no account carries the email and just-in-time creation is off", "sub", ident.Sub)
			case errors.Is(err, errOIDCNoAccount):
				// oidcCreateAccount named its cause.
			default:
				s.log.Error("oidc email lookup failed closed", "err", err.Error(), "sub", ident.Sub)
			}
			fail(r.Context(), "no-account")
			return
		}
		if lerr := s.users.LinkOIDCIdentity(r.Context(), issuer, ident.Sub, u.ID, ident.Email); lerr != nil {
			s.log.Error("oidc identity link failed", "err", lerr.Error(), "sub", ident.Sub)
			fail(r.Context(), "idp")
			return
		}
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: "user:" + u.ID, Action: "user.oidc.link", Target: "oidc:" + issuer + ":" + ident.Sub,
			After:    map[string]any{"login": u.Login, "email": ident.Email},
			SourceIP: ip,
		})
	} else if u.Disabled {
		// A bound account disabled since its binding is refused HERE,
		// before any session row and any user.login row (design §3, P5):
		// the resolve-time 401 stays the backstop, the audit stops
		// reading "login" for a refused account.
		s.log.Info("oidc sign-in refused: the bound account is disabled", "user", u.ID, "sub", ident.Sub)
		fail(r.Context(), "no-account")
		return
	}
	// THE ROLE SYNC (design §6) when the map is on. A store failure is a
	// failed sign-in (idp): a role that could not be synchronized is
	// never left stale under a minted session.
	if pol.SyncOn() {
		events, verdict, serr := s.users.ApplyOIDCOrgRole(r.Context(), u.OrgID, u.ID, pol.RolesClaim,
			pol.Derive(ident.Claims), pol.TakeoverExisting)
		if serr != nil {
			s.log.Error("oidc role sync failed", "err", serr.Error(), "user", u.ID)
			fail(r.Context(), "idp")
			return
		}
		s.log.Info("oidc role sync", "user", u.ID, "created", created, "verdict", verdict, "events", len(events))
		for _, ev := range events {
			action := "user.oidc.role" // the applied change is the bare action
			if ev.Action != auth.OIDCRoleApplied {
				action = "user.oidc.role." + ev.Action
			}
			// The role rows are the MAP's act, not the user's (design §9).
			s.audit.Record(r.Context(), auth.AuditEntry{
				Actor: "system", Action: action, Target: "user:" + u.ID,
				Before: ev.Before, After: ev.After, SourceIP: ip,
			})
		}
	}
	token, rec, err := s.sessions.Mint(r.Context(), u.ID, "sso")
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: "user:" + u.ID, Action: "user.login", Target: "session:" + rec.ID,
		After:    map[string]any{"login": u.Login, "session_name": "sso", "via": "oidc", "sub": ident.Sub},
		SourceIP: ip,
	})
	// The SSO session cookie (add-security-gates 8.8: the __Host-session
	// name, one cookie lane for password login and SSO): httpOnly (XSS
	// cannot read it), Secure + Path=/ + no Domain (the __Host- contract
	// — host-only, structurally immune to cookie tossing from sibling
	// org subdomains), SameSite=Lax so the hosted /mcp mount can accept
	// it (add-mcp-oidc's credential lane). The token value is an ordinary
	// session bearer — revocation and expiry apply per request, exactly
	// like the header lane.
	http.SetCookie(w, auth.NewSessionCookie(token, rec.ExpiresAt))
	s.oidcFinish(w, r, "ok", next)
}

// oidcCreateAccount runs design §4 for a subject with no binding whose
// verified email no account carries, while auth.oidc_auto_create_users
// is on: the empty-install refusal (the first account is the operator's),
// the login handle (preferred_username, else the email's local part),
// the collision refusal, and the creation with the default or the mapped
// role — instance_admin false, no password, the record written. Every
// refusal returns errOIDCNoAccount and names its cause in the server log;
// the caller lands the one shape.
func (s *Server) oidcCreateAccount(ctx context.Context, pol auth.OIDCProvisioning, issuer string, ident auth.OIDCIdentity, ip string) (*auth.UserRecord, error) {
	if n, err := s.users.CountUsers(ctx); err != nil {
		return nil, err
	} else if n == 0 {
		s.log.Warn("oidc just-in-time creation refused: the users table is empty — the first account is the operator's to create", "sub", ident.Sub)
		return nil, errOIDCNoAccount
	}
	role, via := pol.EffectiveDefaultRole(), "default"
	if pol.SyncOn() {
		if d := pol.Derive(ident.Claims); d != nil {
			role, via = d.Role, d.Via
		}
	}
	login := auth.OIDCLoginHandle(ident.PreferredLogin, ident.Email)
	if login == "" {
		s.log.Warn("oidc just-in-time creation refused: no login handle can be derived from preferred_username or the email", "sub", ident.Sub, "preferred_username", ident.PreferredLogin)
		return nil, errOIDCNoAccount
	}
	if other, lerr := s.users.GetUserByLogin(ctx, login); lerr == nil && other != nil {
		// An administrator pre-creates the account with the verified email
		// and the email bootstrap binds it (the documented cure).
		s.log.Warn("oidc just-in-time creation refused: the login is taken", "sub", ident.Sub, "login", login, "user", other.ID)
		return nil, errOIDCNoAccount
	}
	rec, err := s.users.CreateUserFromOIDC(ctx, auth.NewUser{
		Login: login, DisplayName: ident.Name, Email: ident.Email, OrgRole: role, Org: model.DefaultOrgID})
	if err != nil {
		// The insert race (ErrLoginTaken / ErrEmailTaken) lands the same
		// shape; the next sign-in finds the account by its email and binds it.
		s.log.Warn("oidc just-in-time creation failed", "err", err.Error(), "sub", ident.Sub)
		return nil, err
	}
	s.audit.Record(ctx, auth.AuditEntry{
		Actor: "user:" + rec.ID, Action: "user.oidc.create", Target: "oidc:" + issuer + ":" + ident.Sub,
		After: map[string]any{"login": rec.Login, "email": rec.Email, "display_name": rec.DisplayName,
			"org": rec.OrgID, "org_role": rec.OrgRole, "instance_admin": false, "via": via},
		SourceIP: ip,
	})
	return rec, nil
}

// handleOIDCClaim is the SPA's cookie→Bearer exchange after a
// successful SSO: same-origin only, the session cookie resolves to a
// live principal, and the response is the login endpoint's own shape
// (token, expires_at, user) so the SPA fills its one Bearer slot and
// proceeds identically to a password login. The claimer already holds
// the credential (the cookie); this reads it out for the header lane.
func (s *Server) handleOIDCClaim(w http.ResponseWriter, r *http.Request) {
	if s.oidcUnavailable(w) {
		return
	}
	if !s.oidcLimiterAllow(w, r) {
		return
	}
	c, err := r.Cookie(auth.HostSessionCookie)
	if err != nil || c.Value == "" {
		w.Header().Set("WWW-Authenticate", `Bearer realm="testorama"`)
		s.writeJSON(w, http.StatusUnauthorized, &ingest.APIError{Status: 401,
			Code: "unauthorized", Message: "no SSO session cookie",
			Guidance: "sign in through single sign-on first (the cookie is set on the callback)"})
		return
	}
	// STRICT ORIGIN (add-security-gates 8.9): the claim is a POST that
	// exchanges the cookie for a Bearer token — a credential export, the
	// most sensitive cookie-authenticated write there is. Browsers send
	// Origin on every POST, so the strict missing-Origin-rejects form is
	// safe for the SPA; a sibling-org page (same site, so Lax cookies
	// ride) is refused by the exact-match law. Ordered AFTER the
	// cookie-presence check: a cookie-less probe is an honest 401, not
	// an origin verdict.
	if !auth.CookieOriginAllowed(r, s.browser.list) {
		s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403,
			Code: "cross-origin", Message: "the SSO session can only be claimed by this server or a configured UI origin",
			Guidance: "browsers send Origin on every POST; a missing or foreign Origin never rides the cookie lanes (add-security-gates 8.9)"})
		return
	}
	p := s.sessions.Authenticate(r.Context(), c.Value)
	if p == nil || p.Kind != auth.KindUser {
		w.Header().Set("WWW-Authenticate", `Bearer realm="testorama"`)
		s.writeJSON(w, http.StatusUnauthorized, &ingest.APIError{Status: 401,
			Code: "unauthorized", Message: "the SSO session is no longer valid",
			Guidance: "it may have expired or been revoked — sign in again"})
		return
	}
	var expires any
	if sid := s.sessions.SessionIDByToken(r.Context(), c.Value); sid != "" {
		if rows, lerr := s.sessions.List(r.Context(), p.ID); lerr == nil {
			for _, row := range rows {
				if row.ID == sid {
					expires = row.ExpiresAt
				}
			}
		}
	}
	u, err := s.users.GetUser(r.Context(), p.ID)
	if err != nil {
		u = nil
	}
	resp := map[string]any{"token": c.Value}
	if expires != nil {
		resp["expires_at"] = expires
	}
	if u != nil {
		resp["user"] = u
	}
	s.writeJSON(w, http.StatusOK, resp)
}
