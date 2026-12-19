// it_oidc_test.go — the OIDC login flow end-to-end through the REAL
// handler stack against a stub issuer (discovery + authorize + PKCE-
// enforcing token endpoint + userinfo), plus the hosted /mcp
// credential fallback matrix (Bearer PATs always; the SSO session
// cookie only when OIDC is on; unauthenticated keeps the 401 contract)
// and the adversarial set: state fixation/replay, PKCE verifier theft,
// discovery poisoning, cookie-without-OIDC, expired-session /mcp
// access, unknown/unverified identity, open-redirect hygiene and the
// cross-origin claim refusal.
package server_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
)

// idpStub is the OIDC issuer the flow talks to: a real httptest server
// speaking discovery, authorize (records every request, mints a code
// for the "user" the test names via the user= param), token (PKCE S256
// enforced against the recorded challenge, and the OAuth law that the
// token request's redirect_uri equals the authorize request's — recorded
// per code, add-oidc-state-store P7) and userinfo (the named user's
// claims). tamperChallenge lets a test corrupt the recorded challenge
// for one code (the verifier-theft shape); tokenCalls counts the token
// endpoint's requests (P6 at the server's disposal).
type idpStub struct {
	srv    *httptest.Server
	issuer string

	mu           sync.Mutex
	authorize    []url.Values
	challenge    map[string]string
	redirectURIs map[string]string // code -> the authorize request's redirect_uri
	userByTok    map[string]idpUser
	tokenCalls   atomic.Int32
}

type idpUser struct {
	sub          string
	email        string
	verified     bool
	omitVerified bool // the missing-claim shape: userinfo omits email_verified
	// add-oidc-jit-provisioning: the roles claim as raw JSON of any shape
	// (nil = the claim is ABSENT from userinfo), the name and the
	// preferred_username claims ("" = the email, the pre-change shape).
	groups    json.RawMessage
	name      string
	preferred string
}

func newIdpStub(t *testing.T) *idpStub {
	t.Helper()
	st := &idpStub{challenge: map[string]string{}, redirectURIs: map[string]string{}, userByTok: map[string]idpUser{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":                 st.issuer,
			"authorization_endpoint": st.issuer + "/authorize",
			"token_endpoint":         st.issuer + "/token",
			"userinfo_endpoint":      st.issuer + "/userinfo",
		})
	})
	mux.HandleFunc("GET /authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		state := q.Get("state")
		if state == "" || len(state) < 8 {
			http.Error(w, "state missing", http.StatusBadRequest)
			return
		}
		code := "idp-code-" + state[:8]
		sub := "idp-sub-" + q.Get("user")
		if v := q.Get("sub"); v != "" {
			sub = v // pinned subject: the same-IdP-user-with-a-changed-email shape
		}
		st.mu.Lock()
		st.authorize = append(st.authorize, q)
		st.challenge[code] = q.Get("code_challenge")
		st.redirectURIs[code] = q.Get("redirect_uri")
		u := idpUser{
			sub:          sub,
			email:        q.Get("user"),
			verified:     q.Get("unverified") == "",
			omitVerified: q.Get("omit-verified") == "1",
			name:         q.Get("name"),
			preferred:    q.Get("preferred_username"),
		}
		if g := q.Get("groups"); g != "" {
			if !json.Valid([]byte(g)) {
				http.Error(w, "groups is not JSON", http.StatusBadRequest)
				return
			}
			u.groups = json.RawMessage(g)
		}
		st.userByTok[code] = u
		st.mu.Unlock()
		cb := url.Values{"code": {code}, "state": {state}}
		http.Redirect(w, r, q.Get("redirect_uri")+"?"+cb.Encode(), http.StatusFound) //nolint:gosec // G710: the fake IdP's authorize endpoint redirects to the redirect_uri the server under test sent, the callback this test registered with its own fake (fix-lint-gosec, R-LG-8)
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		st.tokenCalls.Add(1)
		_ = r.ParseForm()
		code, verifier := r.PostForm.Get("code"), r.PostForm.Get("code_verifier")
		sum := sha256.Sum256([]byte(verifier))
		want := base64.RawURLEncoding.EncodeToString(sum[:])
		st.mu.Lock()
		recorded, redirectURI := st.challenge[code], st.redirectURIs[code]
		st.mu.Unlock()
		// The OAuth law (RFC 6749 §4.1.3): the token request's
		// redirect_uri equals the authorize request's.
		if recorded == "" || recorded != want || r.PostForm.Get("redirect_uri") != redirectURI {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		if r.PostForm.Get("client_id") == "" || r.PostForm.Get("grant_type") != "authorization_code" {
			http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": code})
	})
	mux.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		st.mu.Lock()
		u, ok := st.userByTok[tok]
		st.mu.Unlock()
		if !ok {
			http.Error(w, "unknown token", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		name, preferred := u.name, u.preferred
		if name == "" {
			name = u.email
		}
		if preferred == "" {
			preferred = u.email
		}
		claims := map[string]any{
			"sub": u.sub, "email": u.email, "email_verified": u.verified,
			"preferred_username": preferred, "name": name,
		}
		if u.groups != nil {
			claims["groups"] = u.groups // the raw shape, as the issuer would send it
		}
		if u.omitVerified {
			delete(claims, "email_verified")
		}
		_ = json.NewEncoder(w).Encode(claims)
	})
	st.srv = httptest.NewServer(mux)
	t.Cleanup(st.srv.Close)
	st.issuer = st.srv.URL
	return st
}

// tamperChallenge corrupts the recorded PKCE challenge for a code (the
// verifier-theft simulation: no verifier the server presents can match).
func (st *idpStub) tamperChallenge(code string) {
	st.mu.Lock()
	st.challenge[code] = "b3Rhbi10YW1wZXJlZC1jaGFsbGVuZ2UtNDMtY2hhcnMhIQ"
	st.mu.Unlock()
}

// newOIDCEnv boots the full server (auth=keys) with OIDC pointed at
// the stub issuer and alice@example.com mapped onto a local account.
func newOIDCEnv(t *testing.T, idp *idpStub) *authEnv {
	t.Helper()
	e := newMCPEnv(t, func(c *config.Config) {
		c.OIDCIssuerURL = idp.issuer
		c.OIDCClientID = "testorama"
		c.OIDCScopes = nil // default set
	})
	apiCreateUserWithEmail(t, e, "alice", "alice@example.com", "password-one")
	return e
}

// apiCreateUserWithEmail is apiCreateUser plus the email the OIDC
// mapping resolves (the plain helper creates users without one).
func apiCreateUserWithEmail(t *testing.T, e *authEnv, login, email, password string) string {
	t.Helper()
	status, _, body := e.admin("POST", "/api/v1/admin/users",
		jsonBody(t, map[string]any{"login": login, "email": email, "password": password}))
	if status != http.StatusCreated {
		t.Fatalf("create %s = %d %v", login, status, body)
	}
	data, _ := body["data"].(map[string]any)
	id, _ := data["id"].(string)
	return id
}

// noFollow is a client that reports redirects instead of following
// them (every hop is asserted by hand).
func noFollow() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

// oidcStart begins the flow server-side and returns the parsed
// authorize URL + the state cookie value.
func oidcStart(t *testing.T, e *authEnv, next string) (*url.URL, string) {
	t.Helper()
	q := ""
	if next != "" {
		q = "?next=" + url.QueryEscape(next)
	}
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/auth/oidc/login"+q, nil)
	resp, err := noFollow().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drainBody(resp)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("oidc/login = %d, want 302", resp.StatusCode)
	}
	au, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	var stateCookie string
	for _, c := range resp.Cookies() {
		if c.Name == auth.OIDCStateCookie {
			stateCookie = c.Value
		}
	}
	if stateCookie == "" {
		t.Fatal("oidc/login set no state cookie")
	}
	return au, stateCookie
}

// oidcComplete drives the stub authorize ("the user signs in" as who)
// and returns the callback URL the issuer lands the browser on.
func oidcComplete(t *testing.T, idp *idpStub, au *url.URL, who string) *url.URL {
	t.Helper()
	return oidcCompleteAs(t, idp, au, who, nil)
}

// oidcCompleteAs is oidcComplete with extra authorize params (sub= to
// pin the subject across an IdP email change, omit-verified=1 for the
// missing-claim shape).
func oidcCompleteAs(t *testing.T, idp *idpStub, au *url.URL, who string, extra url.Values) *url.URL {
	t.Helper()
	q := au.Query()
	q.Set("user", who)
	for k, vs := range extra {
		for _, v := range vs {
			q.Set(k, v)
		}
	}
	au2 := *au
	au2.RawQuery = q.Encode()
	req, _ := http.NewRequest("GET", au2.String(), nil)
	r2, err2 := noFollow().Do(req)
	if err2 != nil {
		t.Fatal(err2)
	}
	drainBody(r2)
	if r2.StatusCode != http.StatusFound {
		t.Fatalf("authorize = %d, want the callback 302", r2.StatusCode)
	}
	cb, _ := url.Parse(r2.Header.Get("Location"))
	if !strings.Contains(cb.Path, "/api/v1/auth/oidc/callback") {
		t.Fatalf("authorize redirected to %q, want the testorama callback path", cb.String())
	}
	return cb
}

// drainBody reads resp's body to its end and closes it: a drained body
// lets the client reuse the connection, and neither error changes what a
// test asserts (the status, the headers, the cookies). bodyclose reads
// the close inside a function the response is passed to.
func drainBody(resp *http.Response) {
	_, _ = io.Copy(io.Discard, resp.Body) // drained: the copy's error has no meaning here
	_ = resp.Body.Close()                 // read to its end: the close's error adds nothing
}

// oidcCallback hits the callback with the browser's state cookie,
// drains and closes the body, and returns the response (not followed).
// The directive tells bodyclose the helper is the one that closes (it
// skips a function that returns *http.Response and would otherwise hold
// every caller to a close of the already-closed body).
//
//bodyclose:handled
func oidcCallback(t *testing.T, e *authEnv, cb *url.URL, stateCookie string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest("GET", e.ts.URL+cb.RequestURI(), nil)
	req.AddCookie(&http.Cookie{Name: auth.OIDCStateCookie, Value: stateCookie}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp, err := noFollow().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drainBody(resp)
	return resp
}

// sessionCookieFrom extracts the tor_session cookie value ("" = none).
func sessionCookieFrom(t *testing.T, resp *http.Response) string {
	t.Helper()
	for _, c := range resp.Cookies() {
		if c.Name == auth.HostSessionCookie && c.Value != "" {
			return c.Value
		}
	}
	return ""
}

const mcpInitBody = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{` +
	`"protocolVersion":"2026-07-28","capabilities":{},` +
	`"clientInfo":{"name":"it","version":"0"}}}`

// mcpInitializeStatus performs the raw initialize with a bearer and
// reports the status (200 = the credential passed the mount's gate).
func mcpInitializeStatus(e *authEnv, token string) int {
	req, _ := http.NewRequest("POST", e.ts.URL+"/mcp", strings.NewReader(mcpInitBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return -1
	}
	drainBody(resp)
	return resp.StatusCode
}

// mcpInitCookie performs the raw initialize with ONLY a cookie (no
// Authorization header) and reports the status.
func mcpInitCookie(e *authEnv, cookieName, cookieValue string) int {
	req, _ := http.NewRequest("POST", e.ts.URL+"/mcp", strings.NewReader(mcpInitBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.AddCookie(&http.Cookie{Name: cookieName, Value: cookieValue}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp, err := e.client.Do(req)
	if err != nil {
		return -1
	}
	drainBody(resp)
	return resp.StatusCode
}

// mcpInitCookieOrigin is mcpInitCookie with an explicit Origin header
// (the 8.9 strict Origin law: the cookie lane answers only this host
// or a configured UI origin).
func mcpInitCookieOrigin(e *authEnv, cookieValue, origin string) int {
	req, _ := http.NewRequest("POST", e.ts.URL+"/mcp", strings.NewReader(mcpInitBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Origin", origin)
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: cookieValue}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp, err := e.client.Do(req)
	if err != nil {
		return -1
	}
	drainBody(resp)
	return resp.StatusCode
}

// TestOIDCFlowEndToEnd: status probe → login start (state cookie, S256
// challenge, NO verifier on the wire) → stub authorize → callback
// (session cookie) → the SPA claim (cookie→Bearer) → /me under the
// token.
func TestOIDCFlowEndToEnd(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	status, _, body := e.call("GET", "/api/v1/auth/oidc/status", "", nil, nil)
	if status != http.StatusOK || body["configured"] != true {
		t.Fatalf("status = %d %v, want configured", status, body)
	}
	if iss, _ := body["issuer"].(string); iss != idp.issuer {
		t.Fatalf("issuer = %q, want the stub %q", iss, idp.issuer)
	}

	au, stateCookie := oidcStart(t, e, "/next-path")
	q := au.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		t.Fatalf("authorize params lack S256 PKCE: %v", q)
	}
	if q.Get("code_verifier") != "" {
		t.Fatal("the PKCE verifier leaked onto the authorize URL")
	}
	if q.Get("client_id") != "testorama" || q.Get("response_type") != "code" {
		t.Fatalf("authorize params = %v", q)
	}
	if ru := q.Get("redirect_uri"); !strings.Contains(ru, "/api/v1/auth/oidc/callback") {
		t.Fatalf("redirect_uri = %q", ru)
	}
	if sc := q.Get("scope"); !strings.HasPrefix(sc, "openid") {
		t.Fatalf("scope = %q, want the openid-first default set", sc)
	}
	if state := q.Get("state"); state == "" || state != stateCookie {
		t.Fatal("the authorize state and the cookie state must match")
	}

	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp := oidcCallback(t, e, cb, stateCookie)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("callback = %d, want 302", resp.StatusCode)
	}
	loc := resp.Header.Get("Location")
	if !strings.HasPrefix(loc, "/login?") {
		t.Fatalf("callback redirect = %q, want the /login door", loc)
	}
	lp, _ := url.ParseQuery(strings.TrimPrefix(loc, "/login?"))
	if lp.Get("sso") != "ok" || lp.Get("next") != "/next-path" {
		t.Fatalf("callback redirect params = %v, want sso=ok next=/next-path", lp)
	}
	token := sessionCookieFrom(t, resp)
	if token == "" {
		t.Fatal("callback set no session cookie")
	}

	// The SPA claim: no cookie → 401; the cookie → the token + user.
	status, _, _ = e.call("POST", "/api/v1/auth/oidc/session", "", nil, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("claim without cookie = %d, want 401", status)
	}
	req, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/auth/oidc/session", nil)
	// 8.9: the claim is a cookie-authenticated POST — the strict Origin
	// law applies (browsers always send Origin on POST; the SPA's own
	// claim carries it, so the positive path sends the serving origin).
	req.Header.Set("Origin", e.ts.URL)
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: token}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp2, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	var claim map[string]any
	_ = json.NewDecoder(resp2.Body).Decode(&claim)
	if resp2.StatusCode != http.StatusOK || claim["token"] != token {
		t.Fatalf("claim = %d %v", resp2.StatusCode, claim)
	}
	user, _ := claim["user"].(map[string]any)
	if user == nil || user["login"] != "alice" {
		t.Fatalf("claim user = %v, want alice", claim["user"])
	}

	status, _, body = e.call("GET", "/api/v1/me", token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me with claimed token = %d %v", status, body)
	}
}

// TestOIDCOffIsHonest: with no issuer configured the surfaces stay
// mounted and explain themselves (503 + configured=false) — OIDC is
// OFF by default, never a silent dead door — and (folded from the
// deleted TestLoginDoorSSOOffServesShell) the /login door is the
// SPA's own login page: a 200 shell, no redirect, exactly as before
// the SSO change.
func TestOIDCOffIsHonest(t *testing.T) {
	t.Parallel()
	e := newMCPEnv(t, nil)
	status, _, body := e.call("GET", "/api/v1/auth/oidc/status", "", nil, nil)
	if status != http.StatusOK || body["configured"] != false {
		t.Fatalf("status = %d %v, want configured=false", status, body)
	}
	status, _, body = e.call("GET", "/api/v1/auth/oidc/login", "", nil, nil)
	if status != http.StatusServiceUnavailable || body["error"] != "oidc-unavailable" {
		t.Fatalf("login when off = %d %v, want 503 oidc-unavailable", status, body)
	}
	// The front door with SSO off (folded leg): the SPA shell, 200.
	req, _ := http.NewRequest("GET", e.ts.URL+"/login", nil)
	resp, err := noFollow().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drainBody(resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /login with SSO off = %d, want the SPA shell", resp.StatusCode)
	}
}

// TestMCPHostedCredentialMatrix pins THE matrix (add-mcp-oidc): Bearer
// PATs work with OIDC off AND on; the SSO session cookie works ONLY
// when OIDC is on; unauthenticated keeps the 401 contract.
func TestMCPHostedCredentialMatrix(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	eOn := newOIDCEnv(t, idp)

	pat := mintPAT(t, eOn, "patuser", "password-one")

	au, stateCookie := oidcStart(t, eOn, "")
	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp := oidcCallback(t, eOn, cb, stateCookie)
	cookie := sessionCookieFrom(t, resp)
	if cookie == "" {
		t.Fatal("SSO flow minted no session cookie")
	}

	// OIDC ON: PAT bearer passes, cookie passes, nothing = 401.
	if s := mcpInitializeStatus(eOn, pat); s != http.StatusOK {
		t.Fatalf("PAT bearer /mcp with OIDC on = %d, want 200", s)
	}
	if s := mcpInitCookieOrigin(eOn, cookie, eOn.ts.URL); s != http.StatusOK {
		t.Fatalf("session cookie /mcp with OIDC on = %d, want 200", s)
	}
	if s := mcpInitializeStatus(eOn, ""); s != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /mcp = %d, want 401 (the contract holds)", s)
	}

	// OIDC OFF: the PAT still works; the cookie lane does NOT — even
	// OIDC OFF (add-security-gates 8.8 generalized the lane): the cookie
	// is the browser session credential for PASSWORD logins too, so a
	// genuine session cookie on /mcp authenticates regardless of OIDC —
	// but only under the STRICT Origin law (8.9): mcpInitCookie sends no
	// Origin header, and a cookie-authenticated /mcp POST without a
	// matching Origin is the cross-site shape the strict check refuses
	// (a sibling org subdomain would ride SameSite=Lax otherwise).
	eOff := newMCPEnv(t, nil)
	patOff := mintPAT(t, eOff, "patuser", "password-one")
	if s := mcpInitializeStatus(eOff, patOff); s != http.StatusOK {
		t.Fatalf("PAT bearer /mcp with OIDC off = %d, want 200 (PATs never depend on OIDC)", s)
	}
	sess := loginAs(t, eOff, "patuser", "password-one")
	if s := mcpInitCookie(eOff, auth.HostSessionCookie, sess); s != http.StatusForbidden {
		t.Fatalf("session cookie /mcp without Origin = %d, want 403 (8.9 strict: missing Origin never rides the cookie lane)", s)
	}
	if s := mcpInitCookieOrigin(eOff, sess, eOff.ts.URL); s != http.StatusOK {
		t.Fatalf("session cookie /mcp with same-host Origin = %d, want 200 (the session cookie is the browser credential, OIDC or not)", s)
	}
	if s := mcpInitCookieOrigin(eOff, sess, "https://evil.testorama.io"); s != http.StatusForbidden {
		t.Fatalf("sibling-org cookie /mcp = %d, want 403 (same site is NOT same origin — SameSite=Lax does not stop subdomains)", s)
	}
}

// TestOIDCAdversarialState: state fixation (a foreign browser's
// cookie) and state replay — both land on /login?sso=err reason=state
// with NO session cookie. (One env, one limiter budget: starts +
// callbacks both draw from the per-IP login cap.)
func TestOIDCAdversarialState(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	// State fixation: the attacker's flow state, the victim's cookie.
	auAttacker, _ := oidcStart(t, e, "")
	cbAttacker := oidcComplete(t, idp, auAttacker, "attacker@example.com")
	_, victimCookie := oidcStart(t, e, "")
	resp := oidcCallback(t, e, cbAttacker, victimCookie)
	if resp.StatusCode != http.StatusFound || !strings.Contains(resp.Header.Get("Location"), "reason=state") {
		t.Fatalf("fixation callback = %d %q, want reason=state", resp.StatusCode, resp.Header.Get("Location"))
	}
	if sessionCookieFrom(t, resp) != "" {
		t.Fatal("a failed flow must not mint a session")
	}

	// Replay: a genuine round-trip twice; the second is dead.
	au, cookie := oidcStart(t, e, "")
	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp = oidcCallback(t, e, cb, cookie)
	if resp.StatusCode != http.StatusFound || !strings.Contains(resp.Header.Get("Location"), "sso=ok") {
		t.Fatalf("genuine callback = %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	resp = oidcCallback(t, e, cb, cookie)
	if !strings.Contains(resp.Header.Get("Location"), "reason=state") {
		t.Fatalf("replayed callback = %q, want reason=state (single-use)", resp.Header.Get("Location"))
	}
}

// TestOIDCAdversarialIdentity: PKCE verifier theft (the exchange must
// fail when the verifier cannot match), unknown email (no
// auto-provisioning) and unverified email — honest reasons, no
// session, on a fresh env (its own limiter budget).
func TestOIDCAdversarialIdentity(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	// PKCE verifier theft: the recorded challenge is corrupted, so the
	// server's stored verifier cannot match — the exchange fails and
	// the flow lands with reason=exchange, no session.
	au2, cookie2 := oidcStart(t, e, "")
	cb2 := oidcComplete(t, idp, au2, "alice@example.com")
	idp.tamperChallenge(cb2.Query().Get("code"))
	resp := oidcCallback(t, e, cb2, cookie2)
	if !strings.Contains(resp.Header.Get("Location"), "reason=exchange") {
		t.Fatalf("wrong-verifier callback = %q, want reason=exchange", resp.Header.Get("Location"))
	}
	if sessionCookieFrom(t, resp) != "" {
		t.Fatal("a failed exchange must not mint a session")
	}

	// Unknown email: no auto-provisioning, honest reason.
	au3, cookie3 := oidcStart(t, e, "")
	cb3 := oidcComplete(t, idp, au3, "stranger@example.com")
	resp = oidcCallback(t, e, cb3, cookie3)
	if !strings.Contains(resp.Header.Get("Location"), "reason=no-account") {
		t.Fatalf("unknown-email callback = %q, want reason=no-account", resp.Header.Get("Location"))
	}

	// Unverified email.
	au5, cookie5 := oidcStart(t, e, "")
	q5 := au5.Query()
	q5.Set("unverified", "1")
	au5.RawQuery = q5.Encode()
	cb5 := oidcComplete(t, idp, au5, "alice@example.com")
	resp = oidcCallback(t, e, cb5, cookie5)
	if !strings.Contains(resp.Header.Get("Location"), "reason=email-unverified") {
		t.Fatalf("unverified-email callback = %q, want reason=email-unverified", resp.Header.Get("Location"))
	}
}

// TestOIDCDiscoveryPoisoningServer: a discovery document whose issuer
// claim names a foreign issuer refuses the flow at the START — a 502
// with the mismatch named, no redirect, no authorize round-trip.
func TestOIDCDiscoveryPoisoningServer(t *testing.T) {
	t.Parallel()
	hostile := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, ".well-known") {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{ //nolint:gosec // G101: the hostile IdP's discovery document: the OIDC field name token_endpoint with the fake's own URL, a fixture, not a credential (fix-lint-gosec, R-LG-9)
				"issuer":                 "https://attacker.example.com",
				"authorization_endpoint": "https://attacker.example.com/authorize",
				"token_endpoint":         "https://attacker.example.com/token",
				"userinfo_endpoint":      "https://attacker.example.com/userinfo",
			})
			return
		}
		http.Error(w, "unreachable", http.StatusNotFound)
	}))
	t.Cleanup(hostile.Close)
	e := newMCPEnv(t, func(c *config.Config) {
		c.OIDCIssuerURL = hostile.URL
		c.OIDCClientID = "testorama"
	})
	status, _, body := e.call("GET", "/api/v1/auth/oidc/login", "", nil, nil)
	if status != http.StatusBadGateway || body["error"] != "oidc-discovery" {
		t.Fatalf("poisoned login = %d %v, want 502 oidc-discovery", status, body)
	}
	if msg, _ := body["guidance"].(string); !strings.Contains(msg, "issuer mismatch") {
		t.Fatalf("guidance = %q, want the mismatch named", msg)
	}
}

// TestOIDCExpiredSessionMCPCookie: an expired session behind the
// cookie is a 401 on the NEXT /mcp request (per-request resolution,
// exactly like the header lane).
func TestOIDCExpiredSessionMCPCookie(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)
	au, cookie := oidcStart(t, e, "")
	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp := oidcCallback(t, e, cb, cookie)
	sess := sessionCookieFrom(t, resp)
	if sess == "" {
		t.Fatal("no session cookie")
	}
	if s := mcpInitCookieOrigin(e, sess, e.ts.URL); s != http.StatusOK {
		t.Fatalf("fresh cookie /mcp = %d, want 200", s)
	}
	if _, err := e.dbh.Write.Exec("UPDATE sessions SET expires_at = ?",
		time.Now().Add(-time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if s := mcpInitCookieOrigin(e, sess, e.ts.URL); s != http.StatusUnauthorized {
		t.Fatalf("expired cookie /mcp = %d, want 401", s)
	}
}

// TestOIDCHygiene: open-redirect resistance (?next= is same-origin
// relative or dropped, control chars never ride a Location — the
// control-char table folded from the deleted TestOIDCNextControlChars
// on a FRESH env: each flow draws the per-IP login budget twice) and
// the cross-origin claim refusal.
func TestOIDCHygiene(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	// next sanitization: scheme-relative and absolute values are
	// dropped (each flow draws the per-IP login budget twice; the
	// control-char cases live in their own env below).
	for _, bad := range []string{"//evil.example.com", "https://evil.example.com", "/\\evil"} {
		au, cookie := oidcStart(t, e, bad)
		cb := oidcComplete(t, idp, au, "alice@example.com")
		resp := oidcCallback(t, e, cb, cookie)
		if loc := resp.Header.Get("Location"); strings.Contains(loc, "evil") {
			t.Fatalf("next=%q leaked into the redirect: %q", bad, loc)
		}
	}

	au, cookie := oidcStart(t, e, "/dashboard")
	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp := oidcCallback(t, e, cb, cookie)
	if loc := resp.Header.Get("Location"); !strings.Contains(loc, url.QueryEscape("/dashboard")) {
		t.Fatalf("good next dropped: %q", loc)
	}

	req, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/auth/oidc/session", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: "tor_whatever"}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp2, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drainBody(resp2)
	if resp2.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin claim = %d, want 403", resp2.StatusCode)
	}

	// Control characters in ?next= (folded leg — fresh env for its own
	// login-limiter budget): NUL, tab, DEL — arriving percent-encoded,
	// rejected after decode — never ride into a Location header.
	idp2 := newIdpStub(t)
	e2 := newOIDCEnv(t, idp2)
	for _, bad := range []string{"/dash\x00x", "/dash\tx", "/dash\x7fx"} {
		cAu, cCookie := oidcStart(t, e2, bad)
		cCb := oidcComplete(t, idp2, cAu, "alice@example.com")
		cResp := oidcCallback(t, e2, cCb, cCookie)
		if loc := cResp.Header.Get("Location"); strings.Contains(loc, "dash") {
			t.Fatalf("next=%q (control char) leaked into the redirect: %q", bad, loc)
		}
	}
}

// mintPAT logs in through the password plane and mints a personal
// access token (the MCP Bearer lane's credential). The user needs a
// project role — a PAT delegates the caller's effective scopes, and a
// role-less user has nothing to delegate.
func mintPAT(t *testing.T, e *authEnv, login, password string) string {
	t.Helper()
	uid := apiCreateUserWithEmail(t, e, login, login+"@example.com", password)
	seedProj(t, e.dbh, "matrix")
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/matrix", "viewer", "")
	sess := loginAs(t, e, login, password)
	status, _, body := e.call("POST", "/api/v1/me/tokens", sess,
		jsonBody(t, map[string]any{"name": "matrix-pat"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("mint PAT = %d %v", status, body)
	}
	pat, _ := body["token"].(string)
	return pat
}

// --- fix round (review findings): the account-mapping security tests --

// TestOIDCMixedCaseEmailSSO (finding 1, required test): an admin-entered
// mixed-case email round-trips — stored canonical (lowercased), found by
// the SSO mapping regardless of the case either side used.
func TestOIDCMixedCaseEmailSSO(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)
	apiCreateUserWithEmail(t, e, "pat", "Alice@Corp.com", "password-one")

	// SSO presents the lowercased form; the mapping finds the account.
	au, cookie := oidcStart(t, e, "")
	cb := oidcComplete(t, idp, au, "alice@corp.com")
	resp := oidcCallback(t, e, cb, cookie)
	if loc := resp.Header.Get("Location"); !strings.Contains(loc, "sso=ok") {
		t.Fatalf("mixed-case-email SSO = %q, want sso=ok", loc)
	}
	sess := sessionCookieFrom(t, resp)
	if sess == "" {
		t.Fatal("no session minted")
	}
	// The stored row is the canonical form (visible on the admin surface).
	status, _, body := e.call("GET", "/api/v1/me", sess, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me = %d %v", status, body)
	}
}

// TestOIDCProxySecureCookies (finding 3, required test): behind a
// TLS-terminating proxy (base_url https, request plain HTTP) BOTH SSO
// cookies carry Secure — derived from the externally visible scheme,
// never from r.TLS.
func TestOIDCProxySecureCookies(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newMCPEnv(t, func(c *config.Config) {
		c.BaseURL = "https://testorama.example" // the proxy story
		c.OIDCIssuerURL = idp.issuer
		c.OIDCClientID = "testorama"
	})
	apiCreateUserWithEmail(t, e, "alice", "alice@example.com", "password-one")

	// Plain HTTP request, https base: the state cookie is Secure.
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/auth/oidc/login", nil)
	resp, err := noFollow().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drainBody(resp)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("login = %d, want 302", resp.StatusCode)
	}
	var stateCookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == auth.OIDCStateCookie {
			stateCookie = c
		}
	}
	if stateCookie == nil || !stateCookie.Secure {
		t.Fatalf("state cookie Secure=%v behind an https proxy — must be true", stateCookie)
	}

	// …and so is the session cookie on the callback.
	au := parseAuthorize(t, resp)
	cb := oidcComplete(t, idp, au, "alice@example.com")
	req, _ = http.NewRequest("GET", e.ts.URL+cb.RequestURI(), nil)
	req.AddCookie(&http.Cookie{Name: auth.OIDCStateCookie, Value: stateCookie.Value}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp, err = noFollow().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drainBody(resp)
	var sess, deletion *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == auth.HostSessionCookie && c.Value != "" {
			sess = c
		}
		// The state cookie's DELETION (empty value, MaxAge below zero) rides the
		// same callback: its Secure flag is the state cookie's parity (M-G8).
		if c.Name == auth.OIDCStateCookie && c.Value == "" && c.MaxAge < 0 {
			deletion = c
		}
	}
	if sess == nil || !sess.Secure {
		t.Fatalf("session cookie Secure=%v behind an https proxy — must be true", sess)
	}
	if deletion == nil || !deletion.Secure {
		t.Fatalf("state deletion cookie Secure=%v behind an https proxy: must be true, the state cookie's parity", deletion)
	}
}

// parseAuthorize pulls the authorize URL out of a login redirect.
func parseAuthorize(t *testing.T, resp *http.Response) *url.URL {
	t.Helper()
	au, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return au
}

// TestOIDCDuplicateEmailFailsClosed (finding 1, required test): with
// duplicate email rows in the table (index dropped — the legacy/
// corrupted world), SSO for that email maps to NO account — never an
// arbitrary one that could be the admin's.
func TestOIDCDuplicateEmailFailsClosed(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp) // provisions alice@example.com
	carolID := apiCreateUserWithEmail(t, e, "carol", "shared@corp.com", "password-one")
	adminID := apiCreateUserWithEmail(t, e, "root", "root@corp.com", "password-one")
	// Corrupt: drop the unique index and duplicate the email onto the
	// ADMIN (raw SQL — the store would refuse; that refusal is pinned
	// at the auth-package level).
	if _, err := e.dbh.Write.Exec(`DROP INDEX uq_users_email`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.Exec(
		`UPDATE users SET email = 'shared@corp.com' WHERE id = ?`, adminID); err != nil {
		t.Fatal(err)
	}

	au, cookie := oidcStart(t, e, "")
	cb := oidcComplete(t, idp, au, "shared@corp.com")
	resp := oidcCallback(t, e, cb, cookie)
	if loc := resp.Header.Get("Location"); !strings.Contains(loc, "reason=no-account") {
		t.Fatalf("duplicate-email SSO = %q, want reason=no-account (fail closed)", loc)
	}
	if sessionCookieFrom(t, resp) != "" {
		t.Fatal("a duplicate-email mapping minted a session")
	}
	_ = carolID
}

// TestOIDCIdentityBindingSurvivesEmailChange (finding 2): once an SSO
// subject is bound, a LATER EMAIL CHANGE at the IdP cannot remap the
// sign-in onto a different local account — the binding wins over the
// email claim even when the new email matches an admin.
func TestOIDCIdentityBindingSurvivesEmailChange(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp) // provisions alice@example.com
	apiCreateUserWithEmail(t, e, "root", "root@corp.com", "password-one")

	// First login binds (issuer, idp-sub-alice@example.com) → alice.
	au, cookie := oidcStart(t, e, "")
	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp := oidcCallback(t, e, cb, cookie)
	if loc := resp.Header.Get("Location"); !strings.Contains(loc, "sso=ok") {
		t.Fatalf("first login = %q, want sso=ok", loc)
	}

	// The SAME IdP subject later presents root's email (changed at the
	// IdP). The binding must win: the session is ALICE's, never the
	// admin's.
	au2, cookie2 := oidcStart(t, e, "")
	cb2 := oidcCompleteAs(t, idp, au2, "root@corp.com",
		url.Values{"sub": {"idp-sub-alice@example.com"}})
	resp2 := oidcCallback(t, e, cb2, cookie2)
	if loc := resp2.Header.Get("Location"); !strings.Contains(loc, "sso=ok") {
		t.Fatalf("bound-subject login with a changed email = %q, want sso=ok", loc)
	}
	sess := sessionCookieFrom(t, resp2)
	if sess == "" {
		t.Fatal("no session minted for the bound subject")
	}
	status, _, body := e.call("GET", "/api/v1/me", sess, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me = %d %v", status, body)
	}
	// The me payload's user login is alice — not root.
	user, _, _ := meUser(t, e, sess)
	if user != "alice" {
		t.Fatalf("bound subject remapped onto %q — the binding must pin alice", user)
	}
}

// meUser resolves the session's login handle via the me plane.
func meUser(t *testing.T, e *authEnv, token string) (string, int, map[string]any) {
	t.Helper()
	status, _, body := e.call("GET", "/api/v1/me", token, nil, nil)
	if status != http.StatusOK {
		return "", status, body
	}
	data, _ := body["data"].(map[string]any)
	u, _ := data["user"].(map[string]any)
	login, _ := u["login"].(string)
	return login, status, body
}

// TestOIDCMissingVerifiedClaimRefused (finding 2): an issuer userinfo
// that OMITS email_verified never bootstraps a mapping (the default;
// the opt-in knob's matrix is unit-pinned in the auth package).
func TestOIDCMissingVerifiedClaimRefused(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp) // provisions alice@example.com

	au, cookie := oidcStart(t, e, "")
	cb := oidcCompleteAs(t, idp, au, "alice@example.com",
		url.Values{"omit-verified": {"1"}})
	resp := oidcCallback(t, e, cb, cookie)
	if loc := resp.Header.Get("Location"); !strings.Contains(loc, "reason=email-unverified") {
		t.Fatalf("missing-claim SSO = %q, want reason=email-unverified (refuse by default)", loc)
	}
	if sessionCookieFrom(t, resp) != "" {
		t.Fatal("a missing-claim mapping minted a session")
	}
}

// TestLoginDoorAutoRedirect (add-sso-onboarding task 3): the front
// door redirects into the SSO flow when single sign-on is on — and the
// redirect regression sits here beside the hygiene tables above: the
// chain's every hop is server-named, the authorize hop's host is the
// CONFIGURED issuer and nothing else, and the suffix-attack ?next=
// values from the table never surface in any Location. The escape
// hatch (?local=1) and the callback landing (?sso=…) serve the SPA
// shell — the landing must never bounce back to the issuer. Each
// followed chain draws the per-IP login budget once at the flow start
// (six chains here against the 10/min cap).
func TestLoginDoorAutoRedirect(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	// loginDoorChain walks /login → flow start → issuer and returns the
	// authorize hop's URL (not followed further) plus every Location
	// seen on the chain.
	loginDoorChain := func(target string) (*url.URL, []string) {
		t.Helper()
		req, _ := http.NewRequest("GET", e.ts.URL+target, nil)
		resp, err := noFollow().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		drainBody(resp)
		if resp.StatusCode != http.StatusFound {
			t.Fatalf("GET %s = %d, want the 302 into the SSO flow", target, resp.StatusCode)
		}
		first := resp.Header.Get("Location")
		if first != "/api/v1/auth/oidc/login" && !strings.HasPrefix(first, "/api/v1/auth/oidc/login?") {
			t.Fatalf("GET %s redirects to %q, want the server's own flow start", target, first)
		}
		req2, _ := http.NewRequest("GET", e.ts.URL+first, nil)
		resp2, err2 := noFollow().Do(req2)
		if err2 != nil {
			t.Fatal(err2)
		}
		drainBody(resp2)
		if resp2.StatusCode != http.StatusFound {
			t.Fatalf("flow start = %d, want 302 to the issuer", resp2.StatusCode)
		}
		au, err := url.Parse(resp2.Header.Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		return au, []string{first, resp2.Header.Get("Location")}
	}

	// shellDoor asserts the door serves the SPA shell (200, no redirect).
	shellDoor := func(target string) {
		t.Helper()
		req, _ := http.NewRequest("GET", e.ts.URL+target, nil)
		resp, err := noFollow().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		drainBody(resp)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d, want the SPA shell (no redirect)", target, resp.StatusCode)
		}
	}

	// The plain door: chain ends on the CONFIGURED issuer's authorize
	// endpoint with PKCE and the client id — never anywhere else.
	au, _ := loginDoorChain("/login")
	if !strings.HasPrefix(au.String(), idp.issuer) {
		t.Fatalf("authorize hop %q does not name the configured issuer %q", au.String(), idp.issuer)
	}
	q := au.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		t.Fatalf("authorize params lack S256 PKCE: %v", q)
	}
	if q.Get("code_verifier") != "" {
		t.Fatal("the PKCE verifier leaked onto the authorize URL")
	}
	if q.Get("client_id") != "testorama" || q.Get("response_type") != "code" {
		t.Fatalf("authorize params = %v", q)
	}

	// The suffix-attack table rides the door too: none of these values
	// may surface in ANY Location of the chain — the only origin the
	// chain ever names is the configured issuer.
	for _, bad := range []string{"//evil.example.com", "https://evil.example.com", "/\\evil", "/dash\x00x"} {
		au, locs := loginDoorChain("/login?next=" + url.QueryEscape(bad))
		if !strings.HasPrefix(au.String(), idp.issuer) {
			t.Fatalf("next=%q bent the chain to %q", bad, au.String())
		}
		for _, loc := range locs {
			if strings.Contains(loc, "evil") {
				t.Fatalf("next=%q leaked into a Location: %q", bad, loc)
			}
		}
	}

	// A good next rides the chain through to the flow start's own
	// ?next= (the callback's resume path — pinned end-to-end in the
	// flow test above; here the hop must carry it, sanitized).
	req, _ := http.NewRequest("GET", e.ts.URL+"/login?next=/dashboard", nil)
	resp, err := noFollow().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drainBody(resp)
	if loc := resp.Header.Get("Location"); !strings.Contains(loc, url.QueryEscape("/dashboard")) {
		t.Fatalf("good next dropped by the door: %q", loc)
	}

	// The local-form escape hatch serves the shell while local password
	// logins exist (this env: auth=keys, alice has a password).
	shellDoor("/login?local=1")
	// The callback landing never bounces back to the issuer — both the
	// success shape and the error shape report on the shell.
	shellDoor("/login?sso=ok&next=/dashboard")
	shellDoor("/login?sso=err&reason=state")
}
