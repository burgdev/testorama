// it_security_sessions_test.go — the cookie-session hardening battery
// (openspec add-security-gates tasks 8.8-8.12, web-hardening spec
// "Cookie sessions for the browser" / "Origin check on
// cookie-authenticated writes" / "Deployment modes for browser auth"):
// delivery by Origin (the __Host-session cookie vs the CLI body token),
// the full Set-Cookie attribute law, middleware acceptance (header
// wins, cookies never ride the key lane, revocation/expiry), logout's
// row-delete + cookie-clear pair, the strict Origin gate over
// cookie-authenticated writes (incl. the sibling-org subdomain the
// spec names and the shared-principal bypass), credentialed CORS from
// the UI-origin allowlist, the wildcard refusal at boot, bearer mode's
// honest cross-site refusal + in-memory token lane with the short
// idle timeout, and the 8.13 URL half (tokens never in URLs or the
// cookie-mode body).
package server_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
)

// secLogin fires a login with an explicit Origin ("" = none) and
// returns the raw response — Set-Cookie parsing needs the real
// headers, which e.call folds away. The body is left open for the
// caller to read and closed at the test's cleanup; the directive tells
// bodyclose the helper is the one that closes (it skips a function that
// returns *http.Response and would otherwise hold every caller to it).
//
//bodyclose:handled
func secLogin(e *authEnv, login, password, origin string) *http.Response {
	e.t.Helper()
	req, err := http.NewRequest("POST", e.ts.URL+"/api/v1/auth/login",
		jsonBody(e.t, map[string]string{"login": login, "password": password, "session_name": "it"}))
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// secCookieLogin logs in with the serving origin (the SPA's shape) and
// returns the parsed session cookie + body.
func secCookieLogin(e *authEnv, login, password string) (*http.Cookie, map[string]any) {
	e.t.Helper()
	resp := secLogin(e, login, password, e.ts.URL)
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if resp.StatusCode != http.StatusOK {
		e.t.Fatalf("cookie login = %d %v", resp.StatusCode, body)
	}
	for _, c := range resp.Cookies() {
		if c.Name == auth.HostSessionCookie {
			return c, body
		}
	}
	e.t.Fatal("login with serving Origin set no __Host-session cookie")
	return nil, nil
}

// secWithCookie issues a request carrying the session cookie (no
// Authorization header) and returns status + parsed body.
func secWithCookie(e *authEnv, method, path string, body io.Reader, origin string) (int, map[string]any) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.ts.URL+path, body)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: e.cookieVal}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	var parsed map[string]any
	if strings.Contains(resp.Header.Get("Content-Type"), "json") {
		_ = json.Unmarshal(raw, &parsed)
	}
	return resp.StatusCode, parsed
}

// TestSecurityCookieDeliveryAndAttributes (8.8): Origin present means
// the __Host-session cookie with the FULL attribute law and NEVER a
// token in the body; Origin absent means the CLI bearer lane, exactly
// today's shape.
func TestSecurityCookieDeliveryAndAttributes(t *testing.T) {
	e := newAuthEnv(t, nil)
	apiCreateUser(t, e, "cookie.owner", "correct-horse-1", false)

	c, body := secCookieLogin(e, "cookie.owner", "correct-horse-1")
	// The attribute law: HttpOnly, Secure, SameSite=Lax, Path=/, no
	// Domain, MaxAge>0 (host-only __Host- contract).
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie attributes: HttpOnly=%v Secure=%v SameSite=%v", c.HttpOnly, c.Secure, c.SameSite)
	}
	if c.Path != "/" || c.Domain != "" || c.MaxAge <= 0 {
		t.Fatalf("cookie scope: Path=%q Domain=%q MaxAge=%d — want / \"\" >0", c.Path, c.Domain, c.MaxAge)
	}
	// Script cannot read the session: the body carries no token.
	if tok, ok := body["token"]; ok && tok != "" {
		t.Fatalf("cookie-mode login body carries the token — the session must exist only in the httpOnly cookie")
	}
	if mode := body["mode"]; mode != "cookie" {
		t.Fatalf("cookie-mode login body mode = %v, want cookie", mode)
	}
	// The cookie value itself is token-shaped (a real credential).
	if !auth.ValidTokenFormat(c.Value) {
		t.Fatal("__Host-session cookie value is not a session token shape")
	}
	e.cookieVal = c.Value

	// The CLI lane: no Origin, token in the body, no cookie set.
	resp := secLogin(e, "cookie.owner", "correct-horse-1", "")
	var cliBody map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&cliBody)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("CLI login = %d %v", resp.StatusCode, cliBody)
	}
	if tok, _ := cliBody["token"].(string); tok == "" || !auth.ValidTokenFormat(tok) {
		t.Fatal("CLI login (no Origin) must keep returning the bearer token — existing testo versions depend on it")
	}
	for _, ck := range resp.Cookies() {
		if ck.Name == auth.HostSessionCookie {
			t.Fatal("CLI login set a session cookie — Origin-absent is the bearer lane")
		}
	}
}

// TestSecurityCookieMiddlewareAcceptance (8.8): the auth middleware
// accepts the cookie; the Authorization header WINS over it; a cookie
// never resolves through the key lane; revocation and expiry kill the
// cookie lane exactly like the header lane.
func TestSecurityCookieMiddlewareAcceptance(t *testing.T) {
	e := newAuthEnv(t, nil)
	uid := apiCreateUser(t, e, "cookie.reader", "correct-horse-1", false)
	c, _ := secCookieLogin(e, "cookie.reader", "correct-horse-1")
	e.cookieVal = c.Value

	// GET /me with the cookie alone: the user shape.
	st, body := secWithCookie(e, "GET", "/api/v1/me", nil, e.ts.URL)
	if st != http.StatusOK {
		t.Fatalf("me via cookie = %d %v", st, body)
	}
	data, _ := body["data"].(map[string]any)
	if u, _ := data["user"].(map[string]any); u == nil || u["id"] != uid {
		t.Fatalf("cookie principal = %v, want the login user", body["data"])
	}

	// Header beats cookie: an INVALID header with a VALID cookie still
	// 401s (the header owns the request, spec law).
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer tor_definitely_not_valid_0000")
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: c.Value}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("invalid header + valid cookie = %d, want 401 (Authorization header wins)", resp.StatusCode)
	}

	// A PAT-shaped cookie never rides the key lane.
	e.cookieVal = "tor_a_pat_shaped_value_000000000000"
	if st, _ := secWithCookie(e, "GET", "/api/v1/me", nil, e.ts.URL); st != http.StatusUnauthorized {
		t.Fatalf("PAT-shaped cookie = %d, want 401 (a cookie is never an API key)", st)
	}

	// Revocation (admin reset) kills the cookie lane immediately.
	e.cookieVal = c.Value
	if st, _, b := e.call("PUT", "/api/v1/admin/users/"+uid, adminToken,
		jsonBody(t, map[string]any{"password": "reset-password-2"}), nil); st != http.StatusOK {
		t.Fatalf("admin reset: %d %v", st, b)
	}
	if st, _ := secWithCookie(e, "GET", "/api/v1/me", nil, e.ts.URL); st != http.StatusUnauthorized {
		t.Fatalf("revoked session via cookie = %d, want 401", st)
	}
}

// TestSecurityCookieLogout (8.8 "Logout" scenario): logout deletes the
// session row AND clears the cookie (both names — the legacy one an
// upgraded browser may still carry).
func TestSecurityCookieLogout(t *testing.T) {
	e := newAuthEnv(t, nil)
	apiCreateUser(t, e, "cookie.leaver", "correct-horse-1", false)
	c, _ := secCookieLogin(e, "cookie.leaver", "correct-horse-1")
	e.cookieVal = c.Value

	req, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/auth/logout", nil)
	req.Header.Set("Origin", e.ts.URL)
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: c.Value}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout via cookie = %d %s", resp.StatusCode, raw)
	}
	cleared := map[string]bool{}
	for _, ck := range resp.Cookies() {
		if ck.Name == auth.HostSessionCookie || ck.Name == auth.LegacySessionCookie {
			cleared[ck.Name] = ck.MaxAge < 0 && ck.Value == ""
		}
	}
	if !cleared[auth.HostSessionCookie] || !cleared[auth.LegacySessionCookie] {
		t.Fatalf("logout must clear both cookie names (deletion shape): %v", cleared)
	}
	// The row is gone: the cookie credential is dead.
	if st, _ := secWithCookie(e, "GET", "/api/v1/me", nil, e.ts.URL); st != http.StatusUnauthorized {
		t.Fatalf("post-logout cookie = %d, want 401 (server-side revocation)", st)
	}
}

// TestSecurityCookieWriteOriginGate (8.9): cookie-authenticated writes
// need Origin == host or an allowlisted UI origin; missing Origin and
// the sibling-org subdomain (same SITE, so SameSite=Lax does not stop
// it) are refused with NOTHING changed. GETs ride the cookie freely.
// The password change IS the state change under attack.
func TestSecurityCookieWriteOriginGate(t *testing.T) {
	e := newAuthEnv(t, nil)
	uid := apiCreateUser(t, e, "cookie.victim", "correct-horse-1", false)
	c, _ := secCookieLogin(e, "cookie.victim", "correct-horse-1")
	e.cookieVal = c.Value

	pwChange := func(origin string) int {
		st, _ := secWithCookie(e, "PUT", "/api/v1/me/password",
			jsonBody(t, map[string]string{"current_password": "correct-horse-1", "new_password": "pwned-password-9"}), origin)
		return st
	}

	// The sibling-org attack (the spec's exact scenario): a page on
	// evil.testorama.io POSTs to acme.testorama.io with the Lax cookie.
	if st := pwChange("https://evil.testorama.io"); st != http.StatusForbidden {
		t.Fatalf("sibling-org cookie write = %d, want 403", st)
	}
	// Missing Origin: refused too (the strict law).
	if st := pwChange(""); st != http.StatusForbidden {
		t.Fatalf("missing-Origin cookie write = %d, want 403", st)
	}
	// Nothing changed: the ORIGINAL password still works (CLI lane —
	// a successful login answers the token, not an error envelope).
	st2, _, b := e.call("POST", "/api/v1/auth/login", "",
		jsonBody(t, map[string]string{"login": "cookie.victim", "password": "correct-horse-1"}), nil)
	if st2 != http.StatusOK {
		t.Fatalf("the refused writes changed the password — nothing may change on a 403: %d %v", st2, b)
	}
	// Same-origin write: passes.
	if st := pwChange(e.ts.URL); st != http.StatusNoContent {
		t.Fatalf("same-origin cookie write = %d, want 204", st)
	}
	_ = uid

	// GET with the (new) cookie still needs no Origin — reads are not
	// the CSRF surface. Re-login for the fresh cookie.
	c2, _ := secCookieLogin(e, "cookie.victim", "pwned-password-9")
	e.cookieVal = c2.Value
	if st, _ := secWithCookie(e, "GET", "/api/v1/me", nil, ""); st != http.StatusOK {
		t.Fatalf("cookie GET without Origin = %d, want 200 (reads ride the cookie)", st)
	}
}

// TestSecurityCookieSharedPrincipalBypass (rule-4 adversarial, found
// in review): the user store caches and SHARES one *Principal per user
// — a bearer-authenticated request warms it, and a cookie lane that
// mutated the shared pointer would inherit ViaCookie=false, silently
// skipping the Origin gate for the NEXT cookie write. Warm the cache
// bearer-first, then attack cookie-style: must still refuse.
func TestSecurityCookieSharedPrincipalBypass(t *testing.T) {
	e := newAuthEnv(t, nil)
	apiCreateUser(t, e, "cookie.shared", "correct-horse-1", false)
	c, _ := secCookieLogin(e, "cookie.shared", "correct-horse-1")
	e.cookieVal = c.Value

	// Warm the principal cache through the HEADER lane (ViaCookie=false
	// if anyone mutates the shared pointer).
	if st, _, b := e.call("GET", "/api/v1/me", c.Value, nil, nil); st != http.StatusOK {
		t.Fatalf("bearer warm-up = %d %v", st, b)
	}
	// Cookie write with the sibling-org Origin: the gate must hold.
	st, _ := secWithCookie(e, "PUT", "/api/v1/me/password",
		jsonBody(t, map[string]string{"current_password": "correct-horse-1", "new_password": "pwned-password-9"}),
		"https://evil.testorama.io")
	if st != http.StatusForbidden {
		t.Fatalf("cookie write after bearer-cached principal = %d, want 403 — ViaCookie must be per-request", st)
	}
	// THE REVERSE PIN (review fold): the sticky-ViaCookie mutation (the
	// OLD behavior — marking the flag on the SHARED cached principal)
	// kept everything above green: the poisoned cookie write itself
	// still saw ViaCookie=true and refused. The poison surfaces one
	// request LATER — a HEADER-lane write (no Origin: bearer lanes skip
	// the gate by construction) would inherit the stuck flag and 403.
	// After the cookie traffic above, the header lane must still write.
	st3, _, b3 := e.call("PUT", "/api/v1/me/password", c.Value,
		jsonBody(t, map[string]string{"current_password": "correct-horse-1", "new_password": "rotated-pass-4"}), nil)
	if st3 == http.StatusForbidden {
		t.Fatal("header-lane write after cookie traffic = 403 — ViaCookie stuck true on the shared principal must never gate a bearer write")
	}
	if st3 != http.StatusNoContent {
		t.Fatalf("header-lane password change = %d %v", st3, b3)
	}
}

// secBootEnvWithUIOrigins boots a server with TESTORAMA_UI_ORIGINS set
// (t.Setenv — no parallel tests) covering the test server's own origin
// plus a foreign split-UI origin.
func secBootEnvWithUIOrigins(t *testing.T, origins string) *authEnv {
	t.Setenv("TESTORAMA_UI_ORIGINS", origins)
	return newAuthEnv(t, nil)
}

// TestSecurityCORSFromAllowlist (8.10): the server itself emits
// credentialed CORS from the UI-origin allowlist — exact origin echo
// (never *), credentials true, Vary: Origin everywhere, preflights
// answered 204 before auth, non-allowlisted origins get nothing.
func TestSecurityCORSFromAllowlist(t *testing.T) {
	e := secBootEnvWithUIOrigins(t, "https://ui.example.com")
	apiCreateUser(t, e, "cookie.cors", "correct-horse-1", false)

	// Preflight from the allowlisted origin: 204 + the full set, and it
	// never meets the auth middleware's 404.
	req, _ := http.NewRequest("OPTIONS", e.ts.URL+"/api/v1/projects", nil)
	req.Header.Set("Origin", "https://ui.example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight = %d, want 204 (answered before auth)", resp.StatusCode)
	}
	if ao := resp.Header.Get("Access-Control-Allow-Origin"); ao != "https://ui.example.com" {
		t.Fatalf("Allow-Origin = %q, want the exact allowlisted origin", ao)
	}
	if ac := resp.Header.Get("Access-Control-Allow-Credentials"); ac != "true" {
		t.Fatalf("Allow-Credentials = %q, want true", ac)
	}
	if m := resp.Header.Get("Access-Control-Allow-Methods"); !strings.Contains(m, "POST") || strings.Contains(m, "*") {
		t.Fatalf("Allow-Methods = %q", m)
	}

	// Actual response from the allowlisted origin carries the pair too.
	req2, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/health", nil)
	req2.Header.Set("Origin", "https://ui.example.com")
	resp2, err := e.client.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if ao := resp2.Header.Get("Access-Control-Allow-Origin"); ao != "https://ui.example.com" {
		t.Fatalf("actual-response Allow-Origin = %q", ao)
	}
	if v := resp2.Header.Values("Vary"); !secHasVaryOrigin(v) {
		t.Fatalf("Vary = %v, must carry Origin (the emission is Origin-keyed)", v)
	}

	// Non-allowlisted origin: NO CORS headers at all (fail-closed), but
	// Vary stays (caches must not leak across origins).
	req3, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/health", nil)
	req3.Header.Set("Origin", "https://evil.example.org")
	resp3, err := e.client.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	if ao := resp3.Header.Get("Access-Control-Allow-Origin"); ao != "" {
		t.Fatalf("foreign origin got Allow-Origin %q — fail-closed means no header", ao)
	}
	if !secHasVaryOrigin(resp3.Header.Values("Vary")) {
		t.Fatalf("Vary = %v, must carry Origin", resp3.Header.Values("Vary"))
	}

	// Allowlisted origin on the LOGIN: cookie delivery (the split-UI
	// mode) — the origin is as good as the serving host.
	c, body := secCookieLogin(e, "cookie.cors", "correct-horse-1")
	_ = c
	if mode := body["mode"]; mode != "cookie" {
		t.Fatalf("allowlisted-origin login mode = %v, want cookie (credentialed CORS mode)", mode)
	}
	// And an allowlisted-origin cookie write passes the gate.
	e.cookieVal = c.Value
	st, _ := secWithCookie(e, "PUT", "/api/v1/me/password",
		jsonBody(t, map[string]string{"current_password": "correct-horse-1", "new_password": "rotated-pass-3"}),
		"https://ui.example.com")
	if st != http.StatusNoContent {
		t.Fatalf("allowlisted-origin cookie write = %d, want 204", st)
	}
}

func secHasVaryOrigin(values []string) bool {
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			if strings.TrimSpace(part) == "Origin" {
				return true
			}
		}
	}
	return false
}

// TestSecurityBearerModeAllowlistedSPA (review fix, must 3): under
// TESTORAMA_BEARER_MODE=1 an ALLOWLISTED origin receives the BEARER
// token (the SPA's memory slot) together with the CORS a real browser
// needs — the preflight passes AND the login response carries ACAO,
// or no script could ever read the token. Delivering the cookie here
// (the old behavior) is unusable cross-site: SameSite=Lax never sends
// a host-only cookie on a cross-site request, so the SPA would be
// logged in and never authenticate. Cookie delivery stays the default
// for allowlisted origins when bearer mode is OFF (pinned in
// TestSecurityCORSFromAllowlist), and same-host keeps the cookie even
// under bearer mode (same-origin browsers keep the stronger option).
func TestSecurityBearerModeAllowlistedSPA(t *testing.T) {
	t.Setenv("TESTORAMA_UI_ORIGINS", "https://ui.example.com")
	t.Setenv("TESTORAMA_BEARER_MODE", "1")
	e := newAuthEnv(t, nil)
	apiCreateUser(t, e, "bearer.spa", "correct-horse-1", false)

	// THE PREFLIGHT a browser sends before the cross-origin login POST:
	// 204 with the exact-origin echo (answered before auth — it carries
	// no credentials and must never meet the 404).
	req, _ := http.NewRequest("OPTIONS", e.ts.URL+"/api/v1/auth/login", nil)
	req.Header.Set("Origin", "https://ui.example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "content-type")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("login preflight = %d, want 204 (answered before auth)", resp.StatusCode)
	}
	if ao := resp.Header.Get("Access-Control-Allow-Origin"); ao != "https://ui.example.com" {
		t.Fatalf("preflight Allow-Origin = %q, want the exact allowlisted origin", ao)
	}
	if m := resp.Header.Get("Access-Control-Allow-Methods"); !strings.Contains(m, "POST") {
		t.Fatalf("preflight Allow-Methods = %q, must admit POST", m)
	}
	if h := resp.Header.Get("Access-Control-Allow-Headers"); !strings.Contains(h, "Authorization") {
		t.Fatalf("preflight Allow-Headers = %q, must admit Authorization (the token's carrier)", h)
	}

	// THE LOGIN from the allowlisted origin: mode BEARER (token in the
	// body, the SPA's memory slot), never a Set-Cookie — and the
	// response carries ACAO, the real-browser assertion: without it no
	// cross-origin script could read the token the operator asked for.
	resp2 := secLogin(e, "bearer.spa", "correct-horse-1", "https://ui.example.com")
	var body map[string]any
	_ = json.NewDecoder(resp2.Body).Decode(&body)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("allowlisted-origin login under bearer mode = %d %v", resp2.StatusCode, body)
	}
	if mode := body["mode"]; mode != "bearer" {
		t.Fatalf("allowlisted-origin login under bearer mode = %v, want bearer (a Lax cookie is unusable cross-site)", mode)
	}
	tok, _ := body["token"].(string)
	if tok == "" {
		t.Fatal("bearer-mode login body carries no token — the SPA's memory slot is the whole point")
	}
	for _, c := range resp2.Cookies() {
		if c.Name == auth.HostSessionCookie {
			t.Fatal("bearer-mode login set a cookie — cross-site delivery is the memory token only")
		}
	}
	if ao := resp2.Header.Get("Access-Control-Allow-Origin"); ao != "https://ui.example.com" {
		t.Fatalf("login response Allow-Origin = %q, want the exact allowlisted origin (the browser must read the body)", ao)
	}

	// The token authenticates as the plain header lane: a read, and a
	// WRITE without any Origin (bearer lanes skip the cookie gate by
	// construction — the token rides a header no cross-site page can
	// attach without script access).
	if st, _, b := e.call("GET", "/api/v1/me", tok, nil, nil); st != http.StatusOK {
		t.Fatalf("bearer-mode token read = %d %v", st, b)
	}
	if st, _, b := e.call("PUT", "/api/v1/me/password", tok,
		jsonBody(t, map[string]string{"current_password": "correct-horse-1", "new_password": "rotated-pass-2"}), nil); st != http.StatusNoContent {
		t.Fatalf("bearer-mode token write without Origin = %d %v, want 204 (header lane skips the cookie gate)", st, b)
	}

	// Same-host login under bearer mode still delivers the COOKIE:
	// bearer mode is the cross-site opt-in; a same-origin browser keeps
	// the stronger credential (and the header-write above rotated the
	// password, so the fresh login uses it).
	c3, body3 := secCookieLogin(e, "bearer.spa", "rotated-pass-2")
	_ = c3
	if mode := body3["mode"]; mode != "cookie" {
		t.Fatalf("same-host login under bearer mode = %v, want cookie (same-origin keeps the stronger option)", mode)
	}
}

// TestSecurityUIOriginsWildcardRefused (8.10 "Wildcard refused"):
// a "*" allowlist refuses to START, naming the setting.
func TestSecurityUIOriginsWildcardRefused(t *testing.T) {
	defer func() {
		r := recover()
		msg, _ := r.(string)
		if msg == "" || !strings.Contains(msg, "TESTORAMA_UI_ORIGINS") || !strings.Contains(msg, "*") {
			t.Fatalf("wildcard allowlist must refuse to start naming the setting, got %v", r)
		}
	}()
	secBootEnvWithUIOrigins(t, "*")
	t.Fatal("boot with TESTORAMA_UI_ORIGINS=* must panic")
}

// TestSecurityBearerModeCrossSite (8.11): cross-site login without the
// opt-in fails with the deployment-modes message; with the opt-in the
// token rides the body (SPA memory) and the session idles out quickly.
func TestSecurityBearerModeCrossSite(t *testing.T) {
	// Without the opt-in: honest 403, no cookie, no token, no session row.
	e := newAuthEnv(t, nil)
	apiCreateUser(t, e, "cross.siter", "correct-horse-1", false)
	resp := secLogin(e, "cross.siter", "correct-horse-1", "https://ui.foreign.example")
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-site login without bearer mode = %d %v, want 403", resp.StatusCode, body)
	}
	if code, _ := body["error"].(string); code != "origin-not-allowed" {
		t.Fatalf("cross-site refusal code = %v, want origin-not-allowed", body["error"])
	}
	if g, _ := body["guidance"].(string); !strings.Contains(g, "TESTORAMA_UI_ORIGINS") || !strings.Contains(g, "TESTORAMA_BEARER_MODE") {
		t.Fatalf("guidance must point at both deployment-mode fixes: %v", body["guidance"])
	}
	for _, c := range resp.Cookies() {
		if c.Name == auth.HostSessionCookie {
			t.Fatal("refused login set a cookie")
		}
	}

	// With the opt-in: the token rides the body once (memory-only), no
	// cookie; the session carries the short idle timeout.
	t.Setenv("TESTORAMA_BEARER_MODE", "1")
	e2 := newAuthEnv(t, nil)
	apiCreateUser(t, e2, "cross.siter", "correct-horse-1", false)
	resp2 := secLogin(e2, "cross.siter", "correct-horse-1", "https://ui.foreign.example")
	var body2 map[string]any
	_ = json.NewDecoder(resp2.Body).Decode(&body2)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("cross-site login with bearer mode = %d %v", resp2.StatusCode, body2)
	}
	tok, _ := body2["token"].(string)
	if tok == "" || body2["mode"] != "bearer" {
		t.Fatalf("bearer-mode login = %v (want token + mode bearer)", body2["mode"])
	}
	for _, c := range resp2.Cookies() {
		if c.Name == auth.HostSessionCookie {
			t.Fatal("bearer-mode login set a cookie — the token is the SPA's memory slot, never a cookie")
		}
	}
	// The bearer session is a header-lane credential exactly like the
	// CLI one (delivery covered above); here we pin its IDLE death:
	// backdate BOTH anchors BEFORE the first use (the store's in-memory
	// activity map is the true last-activity record for a live process —
	// an in-process use first would legitimately mask the backdate),
	// then the first use is 401 and the row is gone.
	stale := time.Now().Add(-auth.DefaultBearerIdleTimeout - time.Minute).UnixMilli()
	if _, err := e2.dbh.Write.Exec(
		e2.dbh.Rebind(`UPDATE sessions SET last_used_at = ?, created_at = ?
			WHERE user_id = (SELECT id FROM users WHERE login = 'cross.siter')`),
		stale, stale); err != nil {
		t.Fatal(err)
	}
	if st, _, _ := e2.call("GET", "/api/v1/me", tok, nil, nil); st != http.StatusUnauthorized {
		t.Fatalf("idle-expired bearer-mode session = %d, want 401", st)
	}
	var n int
	if err := e2.dbh.Read.QueryRow(
		e2.dbh.Rebind(`SELECT COUNT(*) FROM sessions WHERE user_id = (SELECT id FROM users WHERE login = 'cross.siter')`)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("idle-expired bearer-mode row not reaped")
	}
}

// TestSecurityTokensNeverInURLsOrBodies (8.13's URL half riding this
// slice): no session token appears in any response URL, Location, or —
// cookie mode — the login body; the only wire carrier for the browser
// session is the Set-Cookie value itself.
func TestSecurityTokensNeverInURLsOrBodies(t *testing.T) {
	e := newAuthEnv(t, nil)
	apiCreateUser(t, e, "url.hygiene", "correct-horse-1", false)
	c, body := secCookieLogin(e, "url.hygiene", "correct-horse-1")

	// Cookie-mode login body: no token key at all.
	if _, ok := body["token"]; ok {
		t.Fatal("cookie-mode body carries a token key")
	}
	e.cookieVal = c.Value

	// The token never rides a URL: query-string credentials are refused
	// by the middleware law (key-in-query-string), and a ?token= probe
	// on /me answers the honest 401 without echoing anything.
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/me?token="+c.Value, nil)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusOK {
		t.Fatal("?token= authenticated — tokens must never travel in URLs")
	}
	if strings.Contains(string(raw), c.Value) {
		t.Fatal("refused response echoes the token")
	}

	// Logout's response carries no token anywhere in headers/URL beyond
	// the deletion cookies (empty values).
	req2, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/auth/logout", nil)
	req2.Header.Set("Origin", e.ts.URL)
	req2.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: c.Value}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp2, err := e.client.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	lraw, _ := io.ReadAll(resp2.Body)
	if strings.Contains(resp2.Request.URL.String(), c.Value) || strings.Contains(string(lraw), c.Value) {
		t.Fatal("logout leaks the token into the URL or body")
	}
}
