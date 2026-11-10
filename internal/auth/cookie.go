// Browser session cookies (openspec add-security-gates tasks 8.8-8.12,
// web-hardening spec "Cookie sessions for the browser" + design D11):
// the browser's session credential is a host-only `__Host-session`
// cookie — HttpOnly (XSS cannot read it), Secure, SameSite=Lax, Path=/,
// and NO Domain attribute, so it belongs to exactly one host. The
// `__Host-` prefix is the structural cookie-tossing defense: a browser
// only stores a cookie under that name when it was set WITH Secure,
// Path=/ and WITHOUT Domain, so no parent-domain or sibling-subdomain
// page can ever plant or shadow it (orgs slice 4's subdomain mode makes
// every {org}.suffix host a sibling — SameSite treats them as one site,
// the __Host- prefix is what keeps each org's session on its own host).
//
// Delivery is decided at LOGIN by the Origin header (design D11):
// browsers always send Origin on POST, so Origin present means the
// cookie (never a token in the body), Origin absent means a token in
// the body (CLI/CI `testo`, unchanged). PATs stay bearer tokens for
// CLI, CI, MCP and API clients — a request carrying an Authorization
// header is authenticated by that header and never by the cookie.
package auth

import "net/http"

// HostSessionCookie is the browser session cookie set by login (and the
// OIDC SSO callback), accepted by the auth middleware when no
// Authorization header rides the request, cleared on logout. The value
// is an ordinary session bearer token — every request re-resolves it,
// so revocation and expiry apply exactly like the header lane.
const HostSessionCookie = "__Host-session"

// LegacySessionCookie is the pre-cookie-mode SSO cookie (add-mcp-oidc):
// never SET anymore, but logout still clears it so an upgraded browser
// does not keep mailing a dead credential at the API until it lapses.
const LegacySessionCookie = "tor_session"

// sessionCookieToken reads the browser session cookie and pre-filters
// its value to the token grammar — junk values never reach the session
// hash lookup (the /mcp cookie lane's precedent, now the one shared
// seam). "" when no cookie-shaped credential rides the request.
func sessionCookieToken(r *http.Request, name string) string {
	if name == "" {
		return ""
	}
	c, err := r.Cookie(name)
	if err != nil || c.Value == "" {
		return ""
	}
	if !ValidTokenFormat(c.Value) {
		return ""
	}
	return c.Value
}

// SessionCookieToken resolves the request's cookie-borne session token
// ("" when none): the __Host-session cookie only — the legacy name is
// never read, only cleared (the one-time-logout upgrade is announced in
// the changelog; stale legacy values must not keep authenticating).
func SessionCookieToken(r *http.Request) string {
	return sessionCookieToken(r, HostSessionCookie)
}

// NewSessionCookie builds the login/SSO Set-Cookie for a session token
// with the spec's attribute law: HttpOnly, Secure, SameSite=Lax, Path=/,
// MaxAge = seconds until expiry, never a Domain attribute (host-only).
// Secure is unconditional — it is part of the __Host- contract; a
// browser on a plain-http origin (other than localhost, which browsers
// treat as trustworthy) refuses the cookie, which is the honest outcome:
// cookie sessions are a TLS-plane feature, cross-site or plain-http
// deployments take bearer mode or a TLS-terminating proxy.
func NewSessionCookie(token string, expiresAtUnixMilli int64) *http.Cookie {
	maxAge := int((expiresAtUnixMilli - Now().UnixMilli()) / 1000)
	if maxAge < 1 {
		maxAge = 1
	}
	return &http.Cookie{
		Name:     HostSessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

// ClearSessionCookies writes the deletion pair for both cookie names:
// the __Host-session cookie and the legacy tor_session. A deletion
// cookie must mirror the set cookie's name/path/host scope; value and
// MaxAge -1 make browsers drop it. Secure/HttpOnly mirror the set shape
// (the value carries nothing).
func ClearSessionCookies(w http.ResponseWriter) {
	for _, name := range []string{HostSessionCookie, LegacySessionCookie} {
		// nosemgrep: go-http-cookie-flags — deletion cookie (MaxAge -1,
		// empty value); Secure+HttpOnly mirror the set cookie's shape.
		http.SetCookie(w, &http.Cookie{
			Name: name, Value: "", Path: "/",
			MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
		})
	}
}
