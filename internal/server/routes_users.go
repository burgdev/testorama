// User-management API routes (openspec add-user-management): the login
// plane (bcrypt + long-lived bearer sessions - public to the scope
// middleware, self-guarded by a dedicated per-IP login limiter like the
// /metrics scrape), the me plane (profile, password change, session
// self-service - KindSelf, the principal IS the resource), and the admin
// management surface (users, groups, membership, per-project role
// assignment + standing filters). Scope enforcement lives in the auth
// middleware route table; handlers are thin adapters over
// internal/auth's stores.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// loginPerMin caps login attempts per client IP (brute-force bound; the
// bcrypt check carries the per-attempt cost, this carries the rate).
const loginPerMin = 10

func (s *Server) routesUsers(m *http.ServeMux) {
	m.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	m.HandleFunc("POST /api/v1/auth/logout", s.handleLogout)
	m.HandleFunc("GET /api/v1/auth/sessions", s.handleMySessions)
	m.HandleFunc("DELETE /api/v1/auth/sessions/{id}", s.handleMySessionRevoke)
	m.HandleFunc("GET /api/v1/me", s.handleMe)
	m.HandleFunc("PUT /api/v1/me/password", s.handleMyPassword)
	m.HandleFunc("POST /api/v1/me/tokens", s.handlePATMint)
	m.HandleFunc("GET /api/v1/me/tokens", s.handlePATList)
	m.HandleFunc("DELETE /api/v1/me/tokens/{id}", s.handlePATRevoke)

	m.HandleFunc("POST /api/v1/admin/users", s.handleUserCreate)
	m.HandleFunc("GET /api/v1/admin/users", s.handleUserList)
	m.HandleFunc("GET /api/v1/admin/users/{id}", s.handleUserGet)
	m.HandleFunc("PUT /api/v1/admin/users/{id}", s.handleUserUpdate)
	m.HandleFunc("DELETE /api/v1/admin/users/{id}", s.handleUserDelete)
	m.HandleFunc("PUT /api/v1/admin/users/{id}/roles/{project}", s.handleUserRoleSet)
	m.HandleFunc("DELETE /api/v1/admin/users/{id}/roles/{project}", s.handleUserRoleClear)
	// org-role write (add-rbac-model): the membership seam — plane 1's
	// escalation ladder lives in the handler, every write audited.
	m.HandleFunc("PUT /api/v1/admin/users/{id}/org-role", s.handleUserOrgRoleSet)

	m.HandleFunc("POST /api/v1/admin/groups", s.handleGroupCreate)
	m.HandleFunc("GET /api/v1/admin/groups", s.handleGroupList)
	m.HandleFunc("GET /api/v1/admin/groups/{id}", s.handleGroupGet)
	m.HandleFunc("PUT /api/v1/admin/groups/{id}", s.handleGroupUpdate)
	m.HandleFunc("DELETE /api/v1/admin/groups/{id}", s.handleGroupDelete)
	m.HandleFunc("POST /api/v1/admin/groups/{id}/members/{member}", s.handleGroupMemberAdd)
	m.HandleFunc("DELETE /api/v1/admin/groups/{id}/members/{member}", s.handleGroupMemberRemove)
	m.HandleFunc("PUT /api/v1/admin/groups/{id}/roles/{project}", s.handleGroupRoleSet)
	m.HandleFunc("DELETE /api/v1/admin/groups/{id}/roles/{project}", s.handleGroupRoleClear)
}

// --- login plane -----------------------------------------------------------------

type loginBody struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Name     string `json:"session_name"` // device/label hint ("ci-laptop")
	// Org is the OPTIONAL org hint (slice 2 no-enumeration): accepted,
	// never informative — a login belonging to another org answers the
	// same honest 401 as an unknown one (wrong-org == no-such-user,
	// body AND timing). Absent = the single-surface default (any org).
	Org string `json:"org"`
}

// userPlaneActive guards the login plane: auth mode none has no login
// surface at all (the anonymous principal already carries everything).
func (s *Server) userPlaneActive(w http.ResponseWriter) bool {
	if s.sessions == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code:     "login-unavailable",
			Message:  "login is not active in auth mode none",
			Guidance: "set auth.mode keys (or single-admin) and restart to use user login"})
		return false
	}
	return true
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	// THE BOUND (fix-b4-musts B4-01, hardened by fable round 2's B4-20
	// + B4-21; FABLE-DECIDED: "a real bound beats 'the correct password
	// is never refused'"). The previous shape ran the bcrypt check FIRST
	// and consulted the limiters only to choose between 401 and 429 — a
	// correct guess always 200'd, guessing was unbounded and every
	// request bought unthrottled bcrypt. The bound:
	//
	//   1. SPEND-AND-CHECK IN ONE ATOMIC CALL, BEFORE any credential
	//      work (B4-21): the per-IP bucket takes Allow first, then the
	//      ACCOUNT bucket (unless the pair is known-good). No
	//      check-then-spend window: 20 parallel guesses on a 10-guess
	//      budget can no longer all be evaluated.
	//   2. The per-IP bucket counts EVERY attempt (correct or not): a
	//      correct guess after ten guesses is refused; success never
	//      resets it (the interleaver with one valid account used to
	//      refill it forever). IPv6 keys collapse to the /64 — rotation
	//      inside one subnet is one bucket.
	//   3. The ACCOUNT and ORG buckets count FAILURES only; success
	//      resets the ACCOUNT bucket alone (the proven identity clears
	//      its own failure budget — the pre-bcrypt spend is returned
	//      through the same Reset) and never the org's.
	//   4. A KNOWN-GOOD (account, ip-prefix) pair — written on success —
	//      skips the ACCOUNT spend for that pair only (never the IP
	//      one): an attacker draining the victim's account bucket from
	//      IP B cannot lock the victim out from IP A.
	//   5. THE MAP CANNOT BE PINNED (B4-20): Blocked() never allocates
	//      (unseen keys leave no trace), full buckets are evicted before
	//      the fail-open cap bites, and the per-IP spend runs FIRST so a
	//      junk flood from a drained address allocates no account state
	//      at all — one unauthenticated address can no longer switch the
	//      per-account bound off for accounts it never named.
	//   6. A 503 from the bcrypt gate REFUNDS both spends (auth's
	//      process-wide semaphore): the attempt was never evaluated, so
	//      it consumes no budget. A full gate answers 503 + Retry-After
	//      — honest backpressure, never a queue.
	ip := s.clientIP(r)
	ipKey := loginIPKey(ip)
	writeLimited := func(bucket string, wait time.Duration) {
		w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
		s.writeJSON(w, http.StatusTooManyRequests, &ingest.APIError{Status: 429,
			Code: "rate-limited", Message: "too many failed login attempts" + bucket,
			Guidance: "retry after the Retry-After interval (" +
				map[bool]string{true: "per-account", false: "per-IP"}[bucket == " for this account"] +
				" login cap, " + strconv.Itoa(loginPerMin) + "/min — every attempt counts, correct or not)"})
	}
	var body loginBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	// Per-ACCOUNT key: lowercased login, length-capped (the bucket map
	// must not hold unbounded attacker strings; existing or not — no
	// account-existence oracle: failures spend the budget either way).
	acctKey := strings.ToLower(strings.TrimSpace(body.Login))
	if len(acctKey) > 128 {
		acctKey = acctKey[:128]
	}
	// Per-ORG hint key (slice 2): the hint's own failure budget —
	// existing or not, failures spend it either way (no oracle).
	orgHint := strings.ToLower(strings.TrimSpace(body.Org))
	if orgHint != "" {
		if len(orgHint) > 128 {
			orgHint = orgHint[:128]
		}
	}
	// DELIVERY BY ORIGIN (add-security-gates 8.8, design D11), decided
	// BEFORE any credential work: browsers always send Origin on POST —
	// present-and-allowed means the httpOnly __Host-session cookie (never
	// a token in the body, so no script can read the session), absent
	// means the CLI lane with the token in the body (existing `testo`
	// versions keep working unchanged). The halves decide apart (review
	// fix, must 3): SAME-HOST always keeps the cookie (it works); an
	// ALLOWLISTED cross-site origin keeps the cookie by default (the
	// same-site split mode: credentialed CORS) but takes the BEARER lane
	// under TESTORAMA_BEARER_MODE=1 — a host-only SameSite=Lax cookie is
	// UNUSABLE cross-site, so delivering it under bearer mode would log
	// the SPA in and never authenticate a request (the reviewer's catch:
	// bearer mode must hand the allowlisted SPA the memory token, with
	// the CORS the same allowlist already emits). A present Origin that
	// is neither this host nor allowlisted cannot use a host-only cookie
	// at all, so login refuses honestly UP FRONT (spec: "rather than
	// appearing to succeed without a working session") — no account
	// resolution happens, so the refusal carries no oracle — unless the
	// operator opted into bearer mode (8.11: token in the body for the
	// SPA's memory slot, short idle timeout, the weaker option).
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	sameHost := auth.OriginIsHost(r)
	allowlisted := s.originAllowed(r) // "" Origin → false
	cookieDelivery := origin != "" && (sameHost || (allowlisted && !s.browser.bearerMode))
	delivery := auth.SessionDeliveryCookie
	if origin != "" && !cookieDelivery {
		if !sameHost && !allowlisted && !s.browser.bearerMode {
			s.audit.Record(r.Context(), auth.AuditEntry{
				Actor: "login:" + clampLoginActor(body.Login), Action: "user.login.refused",
				Target: "auth.login", After: map[string]any{"reason": "origin-not-allowed", "origin": origin}, SourceIP: ip,
			})
			s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403,
				Code:    "origin-not-allowed",
				Message: "this server delivers browser sessions as a host-only cookie, which an SPA on " + origin + " cannot use",
				Guidance: "same-origin is the recommended deployment; for a same-site split add " +
					"this origin to TESTORAMA_UI_ORIGINS (credentialed CORS + Origin check); for cross-site set TESTORAMA_BEARER_MODE=1 " +
					"AND add the SPA origin to TESTORAMA_UI_ORIGINS (the server emits the CORS the memory-token SPA reads) — see the deployment-modes docs"})
			return
		}
		delivery = auth.SessionDeliveryBearer
	}
	// (1)+(5): THE PER-IP SPEND — one atomic spend-and-check, ordered
	// FIRST so a junk flood from a drained address allocates no account
	// state on its way to the 429 (B4-20: the account check used to run
	// first and its Blocked() allocated a bucket for every unseen
	// login name — the pin). IPv4 keys the whole address; IPv6 the /64.
	if ok, wait := s.loginLimiter.Allow(ipKey, auth.Now()); !ok {
		writeLimited("", wait)
		return
	}
	// (1)+(4): THE PER-ACCOUNT SPEND — one atomic spend-and-check,
	// skipped for a known-good (account, ip-prefix) pair (the targeted-
	// lockout defence). A refused spend answers 429 BEFORE any bcrypt —
	// the message an IPv6-rotating brute-forcer sees (the IP bucket keys
	// the /64 and rotates with them).
	acctSpent := false
	if !s.loginKnownGood(acctKey, ipKey) {
		if ok, wait := s.accountLimiter.Allow(acctKey, auth.Now()); !ok {
			writeLimited(" for this account", wait)
			return
		}
		acctSpent = true
	}
	token, user, session, err := s.sessions.Login(r.Context(), orgHint, body.Login, body.Password, body.Name, delivery)
	if err != nil {
		// (6) A full bcrypt gate: the credential was never checked (no
		// oracle), the load is honest backpressure — retry, don't queue.
		// The attempt was never EVALUATED, so both budgets are refunded
		// (B4-21): a 503 must not consume the bound.
		if errors.Is(err, auth.ErrBcryptBusy) {
			s.loginLimiter.Refund(ipKey)
			if acctSpent {
				s.accountLimiter.Refund(acctKey)
			}
			w.Header().Set("Retry-After", "1")
			s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
				Code: "login-busy", Message: "login verification capacity is busy",
				Guidance: "retry after the Retry-After interval (concurrent login checks are capped)"})
			return
		}
		s.writeErr(w, err)
		return
	}
	if token == "" {
		// The credential check FAILED (unknown login, wrong password,
		// disabled user, unset password): FAILURES consume — the IP and
		// ACCOUNT budgets were spent BEFORE the check (the atomic
		// spend-and-check above), so only the org-hint budget spends
		// here. The account and IP spends answer the honest 401 (a spent
		// budget's NEXT attempt meets the pre-credential 429 — the
		// password was wrong either way, no oracle); the ORG spend is the
		// org bound's only surface (the pre-credential spends cover IP and
		// account alone), so a refused org spend answers 429 — an
		// already-failed attempt only, never the success path.
		if orgHint != "" {
			if ok, wait := s.orgLimiter.Allow(orgHint, auth.Now()); !ok {
				w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
				s.writeJSON(w, http.StatusTooManyRequests, &ingest.APIError{Status: 429,
					Code: "rate-limited", Message: "too many failed login attempts for this org",
					Guidance: "retry after the Retry-After interval (per-org failure cap, " +
						strconv.Itoa(loginPerMin) + "/min)"})
				return
			}
		}
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: "login:" + clampLoginActor(body.Login), Action: "user.login.failed",
			Target: "auth.login", SourceIP: ip,
		})
		w.Header().Set("WWW-Authenticate", `Bearer realm="testorama"`)
		s.writeJSON(w, http.StatusUnauthorized, &ingest.APIError{Status: 401,
			Code: "unauthorized", Message: "login failed",
			Guidance: "check the login and password (the account may also be disabled or have no password set)"})
		return
	}
	// Success (3)+(4): the identity proved itself — reset the ACCOUNT
	// bucket alone (dropping it also returns the pre-bcrypt spend) and
	// record the known-good (account, ip-prefix) pair that survives a
	// future targeted drain of the account bucket from another IP. The
	// per-IP bucket stays SPENT, never reset (2): its token went out
	// before the credential check — a correct guess is an attempt like
	// any other, and the interleaver must not refill the bound. The org
	// hint's budget also stays spent (failures own it) — the
	// fix-b4-musts adjudication supersedes the old audit-fixes-3/4
	// resets, which moved the limiter ever further from the credential
	// check until it stopped limiting.
	s.accountLimiter.Reset(acctKey)
	s.recordLoginKnownGood(acctKey, ipKey)
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: "user:" + user.ID, Action: "user.login", Target: "session:" + session.ID,
		After: map[string]any{"login": user.Login, "session_name": session.Name,
			"delivery": map[bool]string{true: "cookie", false: "bearer"}[cookieDelivery]}, SourceIP: ip,
	})
	if cookieDelivery {
		http.SetCookie(w, auth.NewSessionCookie(token, session.ExpiresAt))
		// Cookie mode: the body carries identity + expiry but NEVER the
		// token — document.cookie, localStorage and sessionStorage hold
		// no session credential (spec "Script cannot read the session").
		s.writeJSON(w, http.StatusOK, map[string]any{
			"expires_at": session.ExpiresAt, "user": user, "mode": "cookie",
		})
		return
	}
	// Bearer lane (CLI with no Origin, or the 8.11 opt-in): the token
	// exists exactly once — here, never again.
	s.writeJSON(w, http.StatusOK, map[string]any{
		"token": token, "expires_at": session.ExpiresAt, "user": user, "mode": "bearer",
	})
}

// --- the login bound's helpers (fix-b4-musts B4-01) -------------------------------

// loginIPKey normalizes a client IP into the login buckets' key:
// IPv4 and IPv4-mapped stay whole; IPv6 collapses to its /64 — address
// rotation INSIDE one subnet is one bucket (the run-3 rotation proof's
// lesson, one level coarser). Malformed inputs key on themselves
// (fail-closed: they share one bucket).
func loginIPKey(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	a = a.Unmap() // ::ffff:1.2.3.4 keys as 1.2.3.4
	if a.Is6() {
		if p, perr := a.Prefix(64); perr == nil {
			return p.String()
		}
	}
	return a.String()
}

// loginKnownGoodTTL is how long a proven (account, ip-prefix) pair
// exempts that pair from the ACCOUNT block: the SESSION lifetime
// (auth.DefaultSessionTTL, 30 days — B4-22, fable round 2). The old
// 30 minutes made the defence protect the wrong people: someone who
// needs to log in has, almost by definition, no fresh pair, so the
// targeted-lockout memory expired exactly when it was needed. The
// longer memory costs nothing — the exemption lifts ONLY the account
// block, never the IP one, so the /64 bound keeps its rate — and a
// restart still empties the memory (the signed device cookie is the
// recorded follow-up).
const loginKnownGoodTTL = auth.DefaultSessionTTL

// loginKnownGoodBound caps the pair memory (per-key state behind one
// mutex — bounded like every limiter map; past the bound eviction is
// OLDEST-FIRST, never a whole-map wipe — B4-22).
const loginKnownGoodBound = 8192

// loginKnownGood answers whether the (account, ip-prefix) pair proved
// itself recently (a successful login recorded it) — the targeted-
// lockout defence: the pair skips the ACCOUNT block, never the IP one.
// The age runs on the login plane's clock seam (auth.Now), the same
// clock that refills the buckets, so a test's clock and the wire agree.
func (s *Server) loginKnownGood(acct, ipKey string) bool {
	s.knownGoodMu.Lock()
	defer s.knownGoodMu.Unlock()
	seen, ok := s.knownGood[acct+"\x00"+ipKey]
	return ok && auth.Now().Sub(seen) < loginKnownGoodTTL
}

// recordLoginKnownGood writes one proven pair (called on every
// successful login).
func (s *Server) recordLoginKnownGood(acct, ipKey string) {
	s.knownGoodMu.Lock()
	defer s.knownGoodMu.Unlock()
	if s.knownGood == nil {
		s.knownGood = map[string]time.Time{}
	}
	if len(s.knownGood) >= loginKnownGoodBound {
		evictKnownGoodLocked(s.knownGood, auth.Now())
	}
	s.knownGood[acct+"\x00"+ipKey] = auth.Now()
}

// evictKnownGoodLocked makes room under the map bound (caller holds
// knownGoodMu): oldest-first, NEVER a whole-map wipe (B4-22 — the old
// wipe dropped all 8,192 live exemptions at once, a fleet-wide
// thundering herd of lockouts; the junk flood that pinned the map took
// every proven pair down with it). Stale pairs go first — lossless in
// effect, a lookup would refuse them anyway; if the map is still at
// the bound with nothing stale, the single OLDEST pair is evicted, the
// minimum loss that keeps the bound. One O(n) scan per capped insert;
// a successful login dwarfs it with bcrypt. (The B4-20 eviction seam
// — evictFullLocked, ratelimit.go — is the LOSSLESS bucket-side
// sibling and stays as it is.)
func evictKnownGoodLocked(m map[string]time.Time, now time.Time) {
	for k, at := range m {
		if now.Sub(at) >= loginKnownGoodTTL {
			delete(m, k)
		}
	}
	if len(m) < loginKnownGoodBound {
		return
	}
	oldestKey, oldestAt, first := "", time.Time{}, true
	for k, at := range m {
		if first || at.Before(oldestAt) {
			oldestKey, oldestAt, first = k, at, false
		}
	}
	if oldestKey != "" {
		delete(m, oldestKey)
	}
}

// clampLoginActor bounds the raw body input before it lands in an
// audit row: the login field rides a 64 KiB request body, and the
// failed-login actor echoes it verbatim. Clamp to the login grammar's
// 64-char ceiling with an explicit truncation marker (never splitting
// a multi-byte character).
func clampLoginActor(login string) string {
	l := strings.TrimSpace(login)
	if len(l) <= 64 {
		return l
	}
	cut := 64
	for cut > 0 && !utf8.RuneStart(l[cut]) {
		cut--
	}
	return l[:cut] + "…"
}

// handleLogout revokes the presenting token's session (self plane).
// The presenting token is the Authorization header's, or — header-less
// — the __Host-session cookie's (add-security-gates 8.8: browser
// sessions present by cookie; SessionIDByToken resolves the row so
// logout keeps working for both lanes with one code path).
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil || p.Kind != auth.KindUser {
		w.WriteHeader(http.StatusNoContent) // nothing session-shaped to revoke
		return
	}
	presenting := auth.TokenFromRequest(r)
	if presenting == "" {
		presenting = auth.SessionCookieToken(r)
	}
	if sid := s.sessions.SessionIDByToken(r.Context(), presenting); sid != "" {
		if _, err := s.sessions.Revoke(r.Context(), p.ID, sid); err != nil {
			s.writeErr(w, err)
			return
		}
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: p.Actor(), Action: "user.logout", Target: "session:" + sid, SourceIP: s.clientIP(r),
		})
	}
	// Clear the browser session cookies (8.8's "Logout" scenario: the
	// server deletes the session row AND clears the cookie). Both names:
	// the __Host-session cookie, and the legacy tor_session an upgraded
	// browser may still be mailing at the API (never SET anymore — a
	// lingering cookie would keep sending a dead credential until its
	// MaxAge lapsed).
	auth.ClearSessionCookies(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMySessions(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil || p.Kind != auth.KindUser {
		s.writeJSON(w, http.StatusOK, map[string]any{"data": []any{}})
		return
	}
	rows, err := s.sessions.List(r.Context(), p.ID)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

func (s *Server) handleMySessionRevoke(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil || p.Kind != auth.KindUser {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "session-not-found",
			Message: "no such session (login sessions only)"})
		return
	}
	id := r.PathValue("id")
	ok, err := s.sessions.Revoke(r.Context(), p.ID, id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "session-not-found",
			Message: "no such session (you can only revoke your own)"})
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "session.revoke", Target: "session:" + id, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- me plane --------------------------------------------------------------------

// handleMe answers the caller's identity: the full user profile with
// groups and effective per-project access for login sessions; a flat
// principal summary for keys/admin/anonymous.
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		s.writeJSON(w, http.StatusUnauthorized, &ingest.APIError{Status: 401,
			Code: "unauthorized", Message: "no principal on this request"})
		return
	}
	if p.Kind != auth.KindUser || s.users == nil {
		s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
			"kind": p.Kind, "id": p.ID, "name": p.Name,
			"scopes": p.Scopes.Strings(), "projects": p.Projects,
		}})
		return
	}
	ea, err := s.users.EffectiveAccess(r.Context(), p.ID)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	groups, err := s.users.ListUserGroups(r.Context(), p.ID)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	projects := make([]map[string]any, 0, len(ea.Projects))
	for proj, pa := range ea.Projects {
		projects = append(projects, map[string]any{
			"project": proj, "roles": pa.Roles,
			"scopes":                    pa.Scopes.Strings(),
			"bypasses_standing_filters": pa.BypassesStandingFilters,
			"standing_filters":          pa.StandingFilters,
		})
	}
	// instance_admin is the honest name (add-rbac-model); global_admin/
	// is_admin stay as deprecated wire mirrors until the web lane
	// migrates. org_role + the org bundles are the plane-1 answer.
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"user": ea.User, "instance_admin": ea.InstanceAdmin,
		"global_admin": ea.InstanceAdmin, // DEPRECATED mirror
		"org_role":     ea.OrgRole, "org_scopes": ea.OrgScopes.Strings(),
		"gov_scopes": ea.GovScopes.Strings(),
		"groups":     groups, "projects": projects,
	}})
}

// handleMyPassword changes the caller's own password: the CURRENT
// password is required (an abandoned browser must not let the next
// sitter take over the account), every OTHER session is revoked.
func (s *Server) handleMyPassword(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil || p.Kind != auth.KindUser {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "no-login-session",
			Message: "password change needs a login session (bearer keys have no password)"})
		return
	}
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	hash, err := s.users.PasswordHash(r.Context(), p.ID)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !auth.CheckPassword(hash, body.CurrentPassword) {
		s.writeJSON(w, http.StatusUnauthorized, &ingest.APIError{Status: 401,
			Code: "wrong-password", Message: "current_password does not match"})
		return
	}
	if _, err := s.users.UpdateUser(r.Context(), p.ID, auth.UserUpdate{Password: body.NewPassword}); err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	// Keep the presenting session, drop every other device.
	keep := s.sessions.SessionIDByToken(r.Context(), auth.TokenFromRequest(r))
	if n, err := s.sessions.RevokeAllForUser(r.Context(), p.ID, keep); err == nil && n > 0 {
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: p.Actor(), Action: "session.revoke", Target: "user:" + p.ID,
			After: map[string]any{"revoked": n, "reason": "password-change"}, SourceIP: s.clientIP(r),
		})
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.password.change", Target: "user:" + p.ID,
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- personal access tokens (me plane) ---------------------------------------------

// handlePATMint mints a PAT: an ordinary API key capped at the CALLER's
// own effective scopes at mint time (excess scopes refuse 400 naming the
// scope; omitted scopes = exactly-as-capable-as-me across the token's
// projects). The token returns exactly once.
func (s *Server) handlePATMint(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) || !s.keysAvailable(w) {
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil || p.Kind != auth.KindUser {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "no-login-session",
			Message: "personal tokens need a login session (use the admin keys surface for deployment keys)"})
		return
	}
	var body struct {
		Name     string   `json:"name"`
		Scopes   []string `json:"scopes"`
		Projects []string `json:"projects"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if strings.TrimSpace(body.Name) == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "name-required",
			Message: "tokens need a name (they surface in audit rows and last-used reports)"})
		return
	}
	token, rec, err := s.keys.MintPAT(r.Context(), p, body.Name, body.Scopes, body.Projects)
	if err != nil {
		s.writePATErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "pat.mint", Target: "key:" + rec.ID,
		After:    map[string]any{"name": rec.Name, "projects": rec.Projects, "scopes": rec.Scopes},
		SourceIP: s.clientIP(r),
	})
	// The token exists exactly once: here, never again — under `data` beside
	// the record, and at the top level for older clients (the admin mint's
	// envelope: one `KeyCreated` schema for both mints).
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": mintedKey{KeyRecord: rec, Token: token}, "token": token})
}

func (s *Server) handlePATList(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) || !s.keysAvailable(w) {
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil || p.Kind != auth.KindUser {
		s.writeJSON(w, http.StatusOK, map[string]any{"data": []any{}})
		return
	}
	rows, err := s.keys.ListPATs(r.Context(), p)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

func (s *Server) handlePATRevoke(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) || !s.keysAvailable(w) {
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil || p.Kind != auth.KindUser {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "token-not-found",
			Message: "no such token (login sessions only)"})
		return
	}
	id := r.PathValue("id")
	ok, err := s.keys.RevokePAT(r.Context(), p, id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "token-not-found",
			Message: "no such token (you can only revoke your own)"})
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "pat.revoke", Target: "key:" + id,
		After: map[string]any{"revoked": true}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": id, "revoked": true}})
}

// writePATErr maps ceiling violations to honest 400s naming the excess.
func (s *Server) writePATErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrPATNotUser):
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "no-login-session", Message: err.Error()})
	case errors.Is(err, auth.ErrPATNoProjects):
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "nothing-to-delegate", Message: err.Error()})
	case errors.Is(err, auth.ErrPATScopeExcess):
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "scope-beyond-own",
			Message:  err.Error(),
			Guidance: "personal tokens cannot exceed your own effective scopes - drop the scope or narrow the token's projects"})
	case errors.Is(err, auth.ErrPATProjectForeign):
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "project-not-assigned", Message: err.Error()})
	default:
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-token", Message: err.Error()})
	}
}

// --- users (admin) -----------------------------------------------------------------

type userCreateBody struct {
	Login       string `json:"login"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	// InstanceAdmin is the operations-plane flag (renamed from is_admin
	// by add-rbac-model; the legacy field still decodes — the web lane
	// migrates on its own cadence).
	InstanceAdmin bool `json:"instance_admin"`
	IsAdmin       bool `json:"is_admin"` // DEPRECATED alias of instance_admin
	// OrgRole is the home-org membership role ("" = viewer, the
	// least-privilege member default). The FIRST user of an empty
	// install is forced to instance_admin + owner regardless of body.
	OrgRole string `json:"org_role"`
	// Org names the tenant (slice 2): a user lives in exactly one org.
	// The stamped caller context supplies it; the INSTANCE-scope operator
	// may override it explicitly (an org_ id) — the pre-root-plane way
	// to administer a second org.
	Org string `json:"org"`
}

// --- user-management ladder (add-rbac-model, review fix round) -------------------
//
// The route-table users:write scope only proves SOME governance reach;
// these helpers decide what THIS caller may write. Two laws:
//
//	1. CREATE ladder — the requested org role must be inside the
//	   caller's CanAssignOrgRole reach, and the instance_admin flag is
//	   the instance plane's alone (org admins mint ≤ maintainer
//	   members; only owners/instance mint admins/owners).
//	2. TARGET ladder — every mutation of an EXISTING user must respect
//	   the target's CURRENT rung (org role + instance flag): an org
//	   admin can never touch an owner-level or instance-admin user,
//	   whatever field the request names (password reset, disable,
//	   delete, role write).

// rbacPlane is the caller's resolved governance plane.
type rbacPlane struct {
	role     string // the caller's org-membership role ("" = no org governance reach)
	instance bool   // the instance plane: operator token, instance_admin flag, or an instance-plane-issued key
}

// rbacCallerPlane resolves the caller's ladder reach:
//
//	session       → its stamped org role + instance_admin flag
//	operator token → the instance plane
//	key/PAT       → its CREATOR's ladder at the key's org — a machine
//	                 token never exceeds its minter (the PAT-ceiling law
//	                 extended to the ladder). Operator-issued keys
//	                 (created_by "admin") are the instance plane; an org
//	                 admin's PAT acts at the org-admin rung; a deleted
//	                 or unknown minter fails closed.
func (s *Server) rbacCallerPlane(ctx context.Context, p *auth.Principal) rbacPlane {
	if p == nil {
		return rbacPlane{}
	}
	switch p.Kind {
	case auth.KindUser:
		return rbacPlane{role: p.OrgRole, instance: p.InstanceAdmin}
	case auth.KindAdmin:
		return rbacPlane{instance: true}
	case auth.KindKey:
		if s.keys == nil || s.users == nil || p.KeyID == "" || p.OrgID == "" {
			return rbacPlane{} // fail closed
		}
		rec, err := s.keys.Get(ctx, p.OrgID, p.KeyID)
		if err != nil || rec == nil {
			return rbacPlane{}
		}
		creator := strings.TrimPrefix(rec.CreatedBy, "user:")
		if creator == "" || creator == rec.CreatedBy {
			// Not a user mint (created_by "admin"/system): the operator
			// plane issued this key — an admin-issued delegation.
			return rbacPlane{instance: true}
		}
		minter, err := s.users.GetUser(ctx, creator)
		if err != nil {
			return rbacPlane{} // unknown/deleted minter: fail closed
		}
		if minter.InstanceAdmin {
			return rbacPlane{instance: true}
		}
		role, _ := s.users.Membership(ctx, minter.ID, p.OrgID)
		return rbacPlane{role: role}
	}
	return rbacPlane{}
}

// rbacTargetReachable applies the ladder to the TARGET's current rung
// (law 2 above): the instance plane reaches everyone (audited); an org
// role reaches exactly the roles it could assign; an instance_admin
// target is plane 2 — org governance never touches the flag's bearers.
// A target with no membership row ranks as the viewer floor (the
// stamp-gate law keeps that state from existing; fail-open to the
// lowest rung keeps admin flows usable on legacy rows).
func rbacTargetReachable(caller rbacPlane, target *auth.UserRecord) bool {
	if caller.instance {
		return true
	}
	if target.InstanceAdmin {
		return false
	}
	r := target.OrgRole
	if r == "" {
		r = auth.OrgViewer
	}
	return auth.CanAssignOrgRole(caller.role, false, r)
}

// writeRbacLadderErr is the ladder's honest refusal (403): it never
// names the target's stored role beyond the ladder grammar (no probe).
func (s *Server) writeRbacLadderErr(w http.ResponseWriter, what, guidance string) {
	s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403, Code: "forbidden",
		Message: what, Guidance: guidance})
}

const rbacLadderGuidance = "the org-role ladder: admins assign viewer, developer or maintainer; " +
	"only owners or the instance plane assign admins or owners — and no caller may touch a member ranked above its own reach"

const rbacFlagGuidance = "the instance_admin flag is the operations plane (plane 2): only the instance plane (operator token or an instance admin) sets it"

func (s *Server) handleUserCreate(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	var body userCreateBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	org := s.org(r)
	if o := strings.TrimSpace(body.Org); o != "" {
		// An explicit org target: only meaningful for the operator (an
		// org-bound admin naming a foreign org gets the honest refusal —
		// the store validates the org_ grammar, the org gate owns the rest).
		if org != "" && o != org {
			s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403, Code: "forbidden",
				Message: "an org-bound admin creates users in their own org only"})
			return
		}
		org = o
	}
	if org == "" {
		org = model.DefaultOrgID // the operator plane keys the default org until the root plane (slice 3)
	}
	// CREATE LADDER (review blocker 1): the create path is an org-role
	// assignment in disguise — the same CanAssignOrgRole reach as the
	// membership seam, plus the plane-2 gate on the instance_admin flag.
	// (An invalid role string falls through to the store's 400; an empty
	// install's first user is the operator-minted bootstrap and the
	// store forces its rank regardless of the body.)
	plane := s.rbacCallerPlane(r.Context(), auth.PrincipalFromContext(r.Context()))
	reqRole := body.OrgRole
	if reqRole == "" {
		reqRole = auth.OrgViewer
	}
	if auth.ValidOrgRole(reqRole) && !auth.CanAssignOrgRole(plane.role, plane.instance, reqRole) {
		s.writeRbacLadderErr(w, "this caller may not create a member with that org role", rbacLadderGuidance)
		return
	}
	if (body.InstanceAdmin || body.IsAdmin) && !plane.instance {
		s.writeRbacLadderErr(w, "this caller may not mint an instance admin", rbacFlagGuidance)
		return
	}
	rec, err := s.users.CreateUser(r.Context(), auth.NewUser{
		Login: body.Login, DisplayName: body.DisplayName, Email: body.Email,
		Password: body.Password, InstanceAdmin: body.InstanceAdmin || body.IsAdmin,
		OrgRole: body.OrgRole, Org: org,
	})
	if err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.create", Target: "user:" + rec.ID,
		After: map[string]any{"login": rec.Login, "instance_admin": rec.InstanceAdmin,
			"org_role": rec.OrgRole, "has_password": body.Password != ""},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": rec})
}

func (s *Server) handleUserList(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	rows, err := s.users.ListUsers(r.Context(), s.org(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

// handleUserGet returns the user + groups + direct assignments.
func (s *Server) handleUserGet(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	id := r.PathValue("id")
	// ORG-SCOPED (fix round): a foreign-org user is the same honest 404
	// as an unknown id — by-id must not leak what the list hides.
	rec, err := s.users.GetUserInOrg(r.Context(), s.org(r), id)
	if err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	groups, err := s.users.ListUserGroups(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	roles, err := s.users.ListUserProjectRoles(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	// add-spaces: the user's direct space grants ride the detail row -
	// the one-grant-covers-many lane (space detail shows the same grants
	// from the space's side; effective fills land in /access).
	spaceRoles, err := s.users.ListUserSpaceRoles(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"user": rec, "groups": groups, "roles": roles, "space_roles": spaceRoles,
	}})
}

func (s *Server) handleUserUpdate(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	id := r.PathValue("id")
	var body struct {
		DisplayName *string `json:"display_name"`
		Email       *string `json:"email"`
		Disabled    *bool   `json:"disabled"`
		// InstanceAdmin (renamed; is_admin decodes as the deprecated alias).
		InstanceAdmin *bool  `json:"instance_admin"`
		IsAdmin       *bool  `json:"is_admin"` // DEPRECATED alias of instance_admin
		Password      string `json:"password"` // admin RESET
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	flag := body.InstanceAdmin
	if flag == nil {
		flag = body.IsAdmin
	}
	target, err := s.users.GetUserInOrg(r.Context(), s.org(r), id)
	if err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	// TARGET LADDER (review blocker 2): the mutation respects the
	// TARGET's current rung — an org admin can never patch an
	// owner-level or instance-admin user, whatever field is named
	// (the reviewer's probe: an org admin's password reset + disable of
	// the OWNER answered 200 before this gate).
	plane := s.rbacCallerPlane(r.Context(), auth.PrincipalFromContext(r.Context()))
	if !rbacTargetReachable(plane, target) {
		s.writeRbacLadderErr(w, "this caller may not manage that member", rbacLadderGuidance)
		return
	}
	// The instance_admin COLUMN is plane 2: writing it (either way) is
	// the instance plane's alone.
	if flag != nil && !plane.instance {
		s.writeRbacLadderErr(w, "this caller may not change the instance_admin flag", rbacFlagGuidance)
		return
	}
	rec, err := s.users.UpdateUser(r.Context(), id, auth.UserUpdate{
		DisplayName: body.DisplayName, Email: body.Email,
		Disabled: body.Disabled, InstanceAdmin: flag, Password: body.Password,
	})
	if err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	// A reset password or a disabled account kills every live session of
	// that user (the admin lane has no "keep current" - there is no
	// current session of the admin's). Disabling also kills the user's
	// PERSONAL ACCESS TOKENS: api_keys has no FK to users, so the machine
	// credentials would otherwise outlive the account (revocation is
	// terminal - re-enabling does not resurrect them).
	if body.Password != "" || (body.Disabled != nil && *body.Disabled) {
		if n, rerr := s.sessions.RevokeAllForUser(r.Context(), id, ""); rerr == nil && n > 0 {
			s.audit.Record(r.Context(), auth.AuditEntry{
				Actor: p.Actor(), Action: "session.revoke", Target: "user:" + id,
				After:    map[string]any{"revoked": n, "reason": map[bool]string{true: "admin-reset", false: "disabled"}[body.Password != ""]},
				SourceIP: s.clientIP(r),
			})
		}
		if body.Disabled != nil && *body.Disabled {
			s.revokeUserPATs(r, p, id, "user-disabled")
		}
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.update", Target: "user:" + id,
		After: map[string]any{"display_name": rec.DisplayName, "email": rec.Email,
			"disabled": rec.Disabled, "instance_admin": rec.InstanceAdmin, "password_reset": body.Password != ""},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rec})
}

func (s *Server) handleUserDelete(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	id := r.PathValue("id")
	p := auth.PrincipalFromContext(r.Context())
	if p != nil && p.Kind == auth.KindUser && p.ID == id {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "self-delete",
			Message: "delete your own account through another admin (a self-delete locks the audit trail's actor)"})
		return
	}
	target, err := s.users.GetUserInOrg(r.Context(), s.org(r), id)
	if err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	// TARGET LADDER (review blocker 2): the delete respects the target's
	// current rung — an org admin deleting the OWNER (the reviewer's
	// 204 probe) refuses like every other mutation of an above-reach
	// member. The instance plane reaches everyone (audited), and the
	// LAST-OWNER guard still applies below it (409 at the store).
	if plane := s.rbacCallerPlane(r.Context(), p); !rbacTargetReachable(plane, target) {
		s.writeRbacLadderErr(w, "this caller may not delete that member", rbacLadderGuidance)
		return
	}
	ok, derr := s.users.DeleteUser(r.Context(), id)
	if derr != nil {
		s.writeUserErr(w, derr, "user") // 404 unknown, 409 last-owner
		return
	}
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "user-not-found", Message: "no such user"})
		return
	}
	// The FK cascade removes memberships, roles and sessions - PATs have
	// no FK, so they die here (a deleted user's machine credential must
	// not keep writing).
	s.revokeUserPATs(r, p, id, "user-deleted")
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.delete", Target: "user:" + id, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// handleUserOrgRoleSet is the membership seam (add-rbac-model): set or
// suspend the target's home-org membership. THE ESCALATION LADDER (the
// route's users:write scope only proves SOME governance reach — the
// ladder decides what THIS caller may write, both which ROLE and which
// TARGET — see rbacCallerPlane/rbacTargetReachable):
//
//	instance plane (operator token / instance_admin / their keys) → any role, audited
//	org owner   → any role
//	org admin   → viewer | developer | maintainer (never admin/owner)
//	anyone else → 403
//
// Every write lands in the audit log (target, before → after role,
// suspended flag) — an instance admin minting itself an org role is
// visible by construction, never silent.
func (s *Server) handleUserOrgRoleSet(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	id := r.PathValue("id")
	var body struct {
		Role     *string `json:"role"`
		Disabled *bool   `json:"disabled"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.Role == nil && body.Disabled == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "nothing-to-set",
			Message: "send role and/or disabled (a no-op membership write is a bug)"})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	// The caller's plane: the org-bound governance role (resolved from
	// the caller's OWN membership — never from the request body) or the
	// instance plane (operator token / instance_admin flag / their keys).
	plane := s.rbacCallerPlane(r.Context(), p)
	// TARGET LADDER (review blocker 2): the ladder also respects the
	// TARGET's current rung — an org admin demoting or suspending the
	// OWNER (the reviewer's probes) refuses here, not just at the
	// new-role check below.
	target, terr := s.users.GetUserInOrg(r.Context(), s.org(r), id)
	if terr != nil {
		s.writeUserErr(w, terr, "user")
		return
	}
	if !rbacTargetReachable(plane, target) {
		s.writeRbacLadderErr(w, "this caller may not manage that member", rbacLadderGuidance)
		return
	}
	if body.Role != nil && !auth.CanAssignOrgRole(plane.role, plane.instance, *body.Role) {
		s.writeRbacLadderErr(w, "this caller may not assign that org role", rbacLadderGuidance)
		return
	}
	// Suspending a member is a membership write of the same class as a
	// role change and is covered by the same two checks above: the
	// target's rung (an org admin suspends non-admin members) and the
	// last-owner guard at the store (nobody suspends the last owner).
	before, wasDisabled, err := s.users.SetOrgMembership(r.Context(), s.org(r), id, body.Role, body.Disabled)
	if err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	// AUDITED MEMBERSHIP WRITE (task 3.4/4.3): the audit row IS the
	// visibility of instance-plane mints.
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.orgrole.set", Target: "user:" + id,
		Before:   map[string]any{"org_role": before, "disabled": wasDisabled},
		After:    map[string]any{"org_role": body.Role, "disabled": body.Disabled},
		SourceIP: s.clientIP(r),
	})
	rec, err := s.users.GetUserInOrg(r.Context(), s.org(r), id)
	if err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rec})
}

// --- role assignment (admin) --------------------------------------------------------

type roleSetBody struct {
	Role           string `json:"role"`
	StandingFilter string `json:"standing_filter"`
}

func (s *Server) handleUserRoleSet(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	var body roleSetBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	id, project := r.PathValue("id"), r.PathValue("project")
	p := auth.PrincipalFromContext(r.Context())
	// CALLER-ORG RESOLUTION FIRST (add-audit-fixes-4 finding 2): the
	// sibling lanes' pre-check — the target resolves inside the CALLER's
	// org (s.org(r); "" = the operator plane) before any grant lane
	// runs; a foreign-org user is the byte-identical no-leak 404 of an
	// unknown one (an org-B governance credential used to grant and
	// revoke org-A users' project roles here).
	if _, uerr := s.users.GetUserInOrg(r.Context(), s.org(r), id); uerr != nil {
		s.writeUserErr(w, uerr, "user")
		return
	}
	if err := s.users.SetUserProjectRole(r.Context(), s.org(r), id, project, body.Role, body.StandingFilter, p.Actor()); err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.role.set", Target: "user:" + id + ":" + project,
		After:    map[string]any{"role": body.Role, "standing_filter": body.StandingFilter != ""},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"user_id": id, "project": project, "role": body.Role, "standing_filter": body.StandingFilter,
	}})
}

func (s *Server) handleUserRoleClear(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	id, project := r.PathValue("id"), r.PathValue("project")
	// Caller-org pre-check (finding 2): foreign-org target = no-leak 404.
	if _, uerr := s.users.GetUserInOrg(r.Context(), s.org(r), id); uerr != nil {
		s.writeUserErr(w, uerr, "user")
		return
	}
	if err := s.users.ClearUserProjectRole(r.Context(), s.org(r), id, project); err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.role.clear", Target: "user:" + id + ":" + project,
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- groups (admin) ------------------------------------------------------------------

type groupBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Org targets the create (operator-only, org_ grammar validated at
	// the store; org-bound admins naming a foreign org get the 403).
	Org string `json:"org"`
}

func (s *Server) handleGroupCreate(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	var body groupBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	org := resolveCreateOrg(w, r, s, body.Org)
	if org == "" {
		return // response written
	}
	rec, err := s.users.CreateGroup(r.Context(), org, body.Name, body.Description)
	if err != nil {
		s.writeUserErr(w, err, "group")
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "group.create", Target: "group:" + rec.ID,
		After: map[string]any{"name": rec.Name}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": rec})
}

func (s *Server) handleGroupList(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	rows, err := s.users.ListGroups(r.Context(), s.org(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

func (s *Server) handleGroupGet(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	rec, err := s.users.GetGroup(r.Context(), s.org(r), r.PathValue("id"))
	if err != nil {
		s.writeUserErr(w, err, "group")
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rec})
}

func (s *Server) handleGroupUpdate(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if _, gerr := s.users.GetGroup(r.Context(), s.org(r), r.PathValue("id")); gerr != nil {
		s.writeUserErr(w, gerr, "group")
		return
	}
	rec, err := s.users.UpdateGroup(r.Context(), r.PathValue("id"), body.Name, body.Description)
	if err != nil {
		s.writeUserErr(w, err, "group")
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "group.update", Target: "group:" + rec.ID,
		After: map[string]any{"name": rec.Name, "description": rec.Description}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rec})
}

func (s *Server) handleGroupDelete(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	id := r.PathValue("id")
	if _, gerr := s.users.GetGroup(r.Context(), s.org(r), id); gerr != nil {
		s.writeUserErr(w, gerr, "group")
		return
	}
	ok, err := s.users.DeleteGroup(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "group-not-found", Message: "no such group"})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "group.delete", Target: "group:" + id, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleGroupMemberAdd(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	groupID, member := r.PathValue("id"), r.PathValue("member")
	if _, gerr := s.users.GetGroup(r.Context(), s.org(r), groupID); gerr != nil {
		s.writeUserErr(w, gerr, "group")
		return
	}
	if err := s.users.AddMember(r.Context(), groupID, member); err != nil {
		s.writeMemberErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "group.member.add", Target: "group:" + groupID,
		After: map[string]any{"member": member}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"group_id": groupID, "user_id": member, "member": true,
	}})
}

func (s *Server) handleGroupMemberRemove(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	groupID, member := r.PathValue("id"), r.PathValue("member")
	if _, gerr := s.users.GetGroup(r.Context(), s.org(r), groupID); gerr != nil {
		s.writeUserErr(w, gerr, "group")
		return
	}
	if err := s.users.RemoveMember(r.Context(), groupID, member); err != nil {
		s.writeMemberErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "group.member.remove", Target: "group:" + groupID,
		After: map[string]any{"member": member}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleGroupRoleSet(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	var body roleSetBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	groupID, project := r.PathValue("id"), r.PathValue("project")
	p := auth.PrincipalFromContext(r.Context())
	// Caller-org pre-check (finding 2): the group resolves inside the
	// caller's org first — foreign-org group = the no-leak 404.
	if _, gerr := s.users.GetGroup(r.Context(), s.org(r), groupID); gerr != nil {
		s.writeUserErr(w, gerr, "group")
		return
	}
	if err := s.users.SetGroupProjectRole(r.Context(), s.org(r), groupID, project, body.Role, body.StandingFilter, p.Actor()); err != nil {
		s.writeUserErr(w, err, "group")
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "group.role.set", Target: "group:" + groupID + ":" + project,
		After:    map[string]any{"role": body.Role, "standing_filter": body.StandingFilter != ""},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"group_id": groupID, "project": project, "role": body.Role, "standing_filter": body.StandingFilter,
	}})
}

func (s *Server) handleGroupRoleClear(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	groupID, project := r.PathValue("id"), r.PathValue("project")
	// Caller-org pre-check (finding 2): foreign-org group = no-leak 404.
	if _, gerr := s.users.GetGroup(r.Context(), s.org(r), groupID); gerr != nil {
		s.writeUserErr(w, gerr, "group")
		return
	}
	if err := s.users.ClearGroupProjectRole(r.Context(), s.org(r), groupID, project); err != nil {
		s.writeUserErr(w, err, "group")
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "group.role.clear", Target: "group:" + groupID + ":" + project,
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- error mapping ----------------------------------------------------------------

// revokeUserPATs kills a user's personal access tokens (api_keys rows
// with created_by = user:<id>) with one audit row per key naming the
// cause. Best-effort hygiene beside the store cascade: a failure logs
// loudly but fails no admin operation (the user row is already gone on
// the delete path).
func (s *Server) revokeUserPATs(r *http.Request, actor *auth.Principal, userID, cause string) {
	if s.keys == nil {
		return
	}
	ids, err := s.keys.RevokeByCreator(r.Context(), "user:"+userID)
	if err != nil {
		s.log.Error("auth: revoke user PATs failed", "user", userID, "err", err.Error())
	}
	for _, id := range ids {
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: actor.Actor(), Action: "pat.revoke", Target: "key:" + id,
			After:    map[string]any{"revoked": true, "reason": cause},
			SourceIP: s.clientIP(r),
		})
	}
}

// writeUserErr maps store errors to honest status codes: 404 unknown,
// 409 duplicates and the last-owner guard, 400 validation.
func (s *Server) writeUserErr(w http.ResponseWriter, err error, what string) {
	switch {
	case errors.Is(err, auth.ErrNotFound):
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: what + "-not-found",
			Message: "no such " + what})
	case errors.Is(err, auth.ErrLastOwner):
		// The last-owner guard (demote/suspend/disable/delete): the org's
		// governance ladder needs at least one active owner.
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "last-owner",
			Message:  err.Error(),
			Guidance: "promote another owner first — an org without an active owner locks its own governance ladder"})
	case errors.Is(err, auth.ErrLoginTaken):
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "login-taken",
			Message: "that login is already in use"})
	case errors.Is(err, auth.ErrEmailTaken):
		// Fix round finding 1: emails are unique identity keys (the SSO
		// account mapping) - a collision refuses, the existing account
		// wins, never a silent second mapping.
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "email-taken",
			Message:  "that email is already in use by another account",
			Guidance: "emails map single sign-on onto exactly one account - the existing account keeps it"})
	case errors.Is(err, auth.ErrGroupNameTaken):
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "group-name-taken",
			Message: "that group name is already in use"})
	case errors.Is(err, auth.ErrProjectNotFound):
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "project-not-found",
			Message:  "no such project: the role assignment needs an existing project",
			Guidance: "create the project first (ingest auto-creates on first upload)"})
	default:
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-" + what, Message: err.Error()})
	}
}

// writeMemberErr maps membership errors (either side of the pair may be
// the missing row).
func (s *Server) writeMemberErr(w http.ResponseWriter, err error) {
	if errors.Is(err, auth.ErrNotFound) {
		// AddMember checks the user first, then the group - the message
		// names what the store looked up, no extra probing.
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "member-not-found",
			Message: "no such user or group", Guidance: "check the user id and group id"})
		return
	}
	s.writeUserErr(w, err, "group")
}

// resolveCreateOrg resolves the org for an org-owning CREATE (groups,
// spaces, virtual projects): the stamped caller context, an explicit
// operator override (org_ id), else the default org. Returns "" when
// the response was written (an org-bound admin naming a foreign org).
func resolveCreateOrg(w http.ResponseWriter, r *http.Request, s *Server, bodyOrg string) string {
	org := s.org(r)
	if o := strings.TrimSpace(bodyOrg); o != "" {
		if org != "" && o != org {
			s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403, Code: "forbidden",
				Message: "an org-bound admin creates in their own org only"})
			return ""
		}
		org = o
	}
	return orgOrDefault(org)
}
