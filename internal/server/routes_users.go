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
	"encoding/json"
	"errors"
	"net/http"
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
	// Dedicated per-IP cap (the tracker-webhook / metrics precedent: a
	// mount-public route guards itself). Unknown login, wrong password,
	// disabled user, unset password - one honest 401, no oracle.
	if ok, wait := s.loginLimiter.Allow(s.clientIP(r), auth.Now()); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
		s.writeJSON(w, http.StatusTooManyRequests, &ingest.APIError{Status: 429,
			Code: "rate-limited", Message: "too many login attempts",
			Guidance: "retry after the Retry-After interval (per-IP login cap, " +
				strconv.Itoa(loginPerMin) + "/min)"})
		return
	}
	var body loginBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	// Per-ACCOUNT cap (run-3 fix + fix-round rework): IPv6 rotation hands
	// each new address a fresh per-IP budget, so the brute-force bound
	// must ALSO attach to the login being guessed. The budget counts
	// FAILURES only (a pre-credential Allow keyed on the attacker-
	// supplied string let anyone lock any known account out of its own
	// success path at 10/min): a failed check consumes, a successful
	// login RESETS, and the correct password is never refused. Keyed by
	// the lowercased login, length-capped (the bucket map must not hold
	// unbounded attacker strings; existing or not - no account-existence
	// oracle: failures spend the budget either way).
	acctKey := strings.ToLower(strings.TrimSpace(body.Login))
	if len(acctKey) > 128 {
		acctKey = acctKey[:128]
	}
	ip := s.clientIP(r)
	failAccountBudget := func() bool {
		ok, wait := s.accountLimiter.Allow(acctKey, auth.Now())
		if ok {
			return true
		}
		w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
		s.writeJSON(w, http.StatusTooManyRequests, &ingest.APIError{Status: 429,
			Code: "rate-limited", Message: "too many failed login attempts for this account",
			Guidance: "retry after the Retry-After interval (per-account failure cap, " +
				strconv.Itoa(loginPerMin) + "/min)"})
		return false
	}
	// Per-ORG cap (slice 2): the org hint carries its own failure budget
	// (the per-IP and per-account caps stay) — brute-forcing THROUGH the
	// org field is bounded like the login itself. Hint value as keyed:
	// existing or not, failures spend it either way (no oracle).
	orgHint := strings.ToLower(strings.TrimSpace(body.Org))
	if orgHint != "" {
		if len(orgHint) > 128 {
			orgHint = orgHint[:128]
		}
		if ok, wait := s.orgLimiter.Allow(orgHint, auth.Now()); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
			s.writeJSON(w, http.StatusTooManyRequests, &ingest.APIError{Status: 429,
				Code: "rate-limited", Message: "too many failed login attempts for this org",
				Guidance: "retry after the Retry-After interval (per-org failure cap, " +
					strconv.Itoa(loginPerMin) + "/min)"})
			return
		}
	}
	token, user, session, err := s.sessions.Login(r.Context(), orgHint, body.Login, body.Password, body.Name)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if token == "" {
		// The credential check FAILED (unknown login, wrong password,
		// disabled user, unset password): consume the account budget; a
		// spent budget answers 429 instead of the 401 (the password was
		// wrong either way - no oracle).
		if !failAccountBudget() {
			return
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
	// Success: the identity proved itself - clear the failure budget so
	// the account is exactly as fresh as before the attack.
	s.accountLimiter.Reset(acctKey)
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: "user:" + user.ID, Action: "user.login", Target: "session:" + session.ID,
		After: map[string]any{"login": user.Login, "session_name": session.Name}, SourceIP: ip,
	})
	// The token exists exactly once: here, never again.
	s.writeJSON(w, http.StatusOK, map[string]any{
		"token": token, "expires_at": session.ExpiresAt, "user": user,
	})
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
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if !s.userPlaneActive(w) {
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	if p == nil || p.Kind != auth.KindUser {
		w.WriteHeader(http.StatusNoContent) // nothing session-shaped to revoke
		return
	}
	if sid := s.sessions.SessionIDByToken(auth.TokenFromRequest(r)); sid != "" {
		if _, err := s.sessions.Revoke(r.Context(), p.ID, sid); err != nil {
			s.writeErr(w, err)
			return
		}
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: p.Actor(), Action: "user.logout", Target: "session:" + sid, SourceIP: s.clientIP(r),
		})
	}
	// Clear the SSO session cookie too (add-mcp-oidc): the session row
	// is already revoked server-side, but a lingering cookie would keep
	// sending a dead credential (and the /mcp cookie lane would keep
	// re-resolving it to 401s) until its MaxAge lapsed.
	// DELETION cookie (MaxAge: -1, empty value): the Secure-parity
	// follow-up for clears is tracked in add-security-gates; HttpOnly
	// is set, the value carries nothing (semgrep triage).
	// nosemgrep: go-http-cookie-flags
	http.SetCookie(w, &http.Cookie{
		Name: auth.SessionCookieName, Value: "", Path: "/",
		MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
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
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"user": ea.User, "global_admin": ea.GlobalAdmin,
		"groups": groups, "projects": projects,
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
	keep := s.sessions.SessionIDByToken(auth.TokenFromRequest(r))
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
	// The token exists exactly once: here, never again.
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": rec, "token": token})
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
	IsAdmin     bool   `json:"is_admin"`
	// Org names the tenant (slice 2): a user lives in exactly one org.
	// The stamped caller context supplies it; the INSTANCE-scope operator
	// may override it explicitly (an org_ id) — the pre-root-plane way
	// to administer a second org.
	Org string `json:"org"`
}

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
	rec, err := s.users.CreateUser(r.Context(), auth.NewUser{
		Login: body.Login, DisplayName: body.DisplayName, Email: body.Email,
		Password: body.Password, IsAdmin: body.IsAdmin, Org: org,
	})
	if err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.create", Target: "user:" + rec.ID,
		After:    map[string]any{"login": rec.Login, "is_admin": rec.IsAdmin, "has_password": body.Password != ""},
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
		IsAdmin     *bool   `json:"is_admin"`
		Password    string  `json:"password"` // admin RESET
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if _, err := s.users.GetUserInOrg(r.Context(), s.org(r), id); err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	rec, err := s.users.UpdateUser(r.Context(), id, auth.UserUpdate{
		DisplayName: body.DisplayName, Email: body.Email,
		Disabled: body.Disabled, IsAdmin: body.IsAdmin, Password: body.Password,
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
			"disabled": rec.Disabled, "is_admin": rec.IsAdmin, "password_reset": body.Password != ""},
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
	if _, err := s.users.GetUserInOrg(r.Context(), s.org(r), id); err != nil {
		s.writeUserErr(w, err, "user")
		return
	}
	ok, err := s.users.DeleteUser(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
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
	if err := s.users.SetUserProjectRole(r.Context(), id, project, body.Role, body.StandingFilter, p.Actor()); err != nil {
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
	if err := s.users.ClearUserProjectRole(r.Context(), id, project); err != nil {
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
	if err := s.users.SetGroupProjectRole(r.Context(), groupID, project, body.Role, body.StandingFilter, p.Actor()); err != nil {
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
	if err := s.users.ClearGroupProjectRole(r.Context(), groupID, project); err != nil {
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
// 409 duplicates, 400 validation.
func (s *Server) writeUserErr(w http.ResponseWriter, err error, what string) {
	switch {
	case errors.Is(err, auth.ErrNotFound):
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: what + "-not-found",
			Message: "no such " + what})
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
