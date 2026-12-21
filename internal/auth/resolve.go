// resolve.go — the ONE shared credential resolver (openspec
// fix-report-viewer-session-cookie, design §2 "Ruling A — the shared
// resolver"; the owner's "better" from the P0 report): every
// authenticated surface resolves a request's credential through
// ResolveCredential — the auth middleware (resolvePrincipal) and the
// report viewer's mounts (viewerAuthenticate in internal/server) — so
// the lane order and the cookie invariants live in ONE place and the
// two paths cannot drift apart again (the P0's defect was exactly that
// drift: the middleware gained the __Host-session cookie lane and the
// viewer kept TokenFromRequest's header-only shape, so a browser with
// a live session met a 401 "missing API key" on the report mounts and
// the SSO login loop spent the per-IP login limiter).
//
// The contract (design §2):
//
//   - The header lanes FIRST, in the middleware's order: the admin
//     digest (constant-time), the session store, the key store, then
//     the OIDC resource-server lane — the last only where the caller
//     rides it (the middleware does; the viewer keeps its recorded
//     deviation of taking no OIDC bearers, the mcp capability's line).
//     A request carrying a header token NEVER consults the cookie.
//   - The cookie lane ONLY when no header token is present: the
//     __Host-session cookie (SessionCookieToken's grammar pre-filter
//     keeps junk off the hash lookup) resolves through the SESSION
//     store only — never the key store, so a tossed or stale cookie
//     holding a key-shaped value cannot ride the key lane.
//   - The result NAMES ITS LANE, so each caller keeps its own error
//     shapes and wordings (the middleware's RFC 6750 challenge on the
//     OIDC lane; the viewer's own 401 envelope with its correlation
//     id). Failure is named by kind for the same reason.
//   - The copy-and-mark invariant lives INSIDE the function: the
//     cookie branch copies the resolved principal and marks ViaCookie
//     on the copy (the user store's PrincipalFor caches and shares one
//     *Principal per user; a sticky flag would leak between lanes — a
//     bearer request must never cache ViaCookie, a cookie request's
//     principal must never leak into a keyed lane).
//
// Policy stays with the callers: the middleware's per-IP cap, the
// origin gate on cookie-authenticated writes, org resolution and the
// per-key caps; the viewer's anonymous-read fallback and its
// query-string key refusal. Resolution is not authorization.
package auth

import "net/http"

// CredentialLane names the lane a resolved credential came from (the
// result's Lane; "" on failure). Callers may branch on it for their own
// wording (the viewer's keyLane split) but never re-resolve.
type CredentialLane string

const (
	// LaneHeaderAdmin: the header token matched the admin digest.
	LaneHeaderAdmin CredentialLane = "header-admin"
	// LaneSessionBearer: the header token resolved as a login-session
	// bearer.
	LaneSessionBearer CredentialLane = "session-bearer"
	// LaneKey: the header token resolved as an API key/PAT.
	LaneKey CredentialLane = "key"
	// LaneOIDC: the header token resolved through the OIDC
	// resource-server lane (only where the caller rides it).
	LaneOIDC CredentialLane = "oidc"
	// LaneCookieSession: no header token; the __Host-session cookie
	// resolved through the session store (the principal is the copy,
	// marked ViaCookie).
	LaneCookieSession CredentialLane = "cookie-session"
)

// CredentialFailure names why resolution failed (the result's Failure;
// "" on success). The CALLER writes the response — each surface keeps
// its own error shapes and wordings (design §2.3).
type CredentialFailure string

const (
	// FailureNoCredential: no header token and no cookie that resolved
	// (absent, junk-shaped, expired or revoked — a dead cookie is
	// indistinguishable from none, never a fall-through to another lane).
	FailureNoCredential CredentialFailure = "no-credential" //nolint:gosec // G101: a failure-kind label, not a credential (the linter reads the word)
	// FailureInvalidKey: the key store resolved the token but its scopes
	// do not parse — the key is broken, not absent. FailedKeyID names it.
	FailureInvalidKey CredentialFailure = "invalid-key"
	// FailureInvalidToken: a header token that resolved in NO lane. With
	// the OIDC lane armed the middleware answers its RFC 6750 challenge
	// for this kind; a caller that rides no OIDC lane (the viewer) keeps
	// its own refusal envelope.
	FailureInvalidToken CredentialFailure = "invalid-token"
)

// ResolvedCredential is ResolveCredential's answer: the principal and
// its lane on success, the failure kind (and the broken key's id for
// the caller's log line) on refusal. Principal != nil iff Failure == "".
type ResolvedCredential struct {
	Principal *Principal
	Lane      CredentialLane
	Failure   CredentialFailure
	// FailedKeyID names the key record whose scopes failed to parse
	// (FailureInvalidKey only) — the caller's log line names it; the
	// response never does.
	FailedKeyID string
	// FailedKeyErr is that parse error's text (FailureInvalidKey only),
	// for the caller's log line — never the response.
	FailedKeyErr string
}

// ResolveConfig is the resolver's inputs, shared by every caller: the
// lane stores, the admin digest and the session cookie's name. The
// OIDC resource-server lane is OPT-IN: nil keeps the caller off it
// (the viewer's recorded deviation — the report viewer takes no OIDC
// bearers).
type ResolveConfig struct {
	// AdminHash is the sha256 digest of the admin token (nil = no admin
	// token provisioned).
	AdminHash []byte
	// Sessions resolves login-session bearers AND the __Host-session
	// cookie (the cookie lane's only store); nil = login not wired.
	Sessions *SessionStore
	// Store resolves API keys; nil = the key lane is off.
	Store *KeyStore
	// OIDCBearer validates external-issuer access tokens; nil = this
	// caller rides no OIDC lane.
	OIDCBearer *OIDCResourceServer
	// SessionCookie names the browser session cookie ("" = the
	// HostSessionCookie default). The cookie lane is disabled entirely
	// by leaving Sessions nil.
	SessionCookie string
}

// ResolveCredential resolves ONE request's credential through the
// shared lane order (the module comment's contract). It writes NO
// response: the caller owns every refusal's shape (design §2.3).
func ResolveCredential(r *http.Request, cfg ResolveConfig) ResolvedCredential {
	if token := TokenFromRequest(r); token != "" {
		// The header lanes, in the middleware's order. A header token
		// NEVER consults the cookie (the security capability's "the
		// header wins over the cookie": the header token is
		// authenticated by that header alone).
		if len(cfg.AdminHash) > 0 && ConstantTimeEqual(DigestToken(token), cfg.AdminHash) {
			return ResolvedCredential{Principal: adminPrincipal(KindAdmin), Lane: LaneHeaderAdmin}
		}
		if cfg.Sessions != nil {
			if p := cfg.Sessions.Authenticate(r.Context(), token); p != nil {
				return ResolvedCredential{Principal: p, Lane: LaneSessionBearer}
			}
		}
		if cfg.Store != nil {
			if rec := cfg.Store.AuthenticateContext(r.Context(), token); rec != nil {
				set, err := ParseScopeSet(rec.Scopes)
				if err != nil {
					return ResolvedCredential{Failure: FailureInvalidKey, FailedKeyID: rec.ID, FailedKeyErr: err.Error()}
				}
				return ResolvedCredential{Principal: &Principal{
					Kind: KindKey, ID: rec.ID, Name: rec.Name, OrgID: rec.OrgID, Scopes: set,
					Projects: rec.Projects, PinnedVersion: rec.PinnedVersion, KeyID: rec.ID,
				}, Lane: LaneKey}
			}
		}
		if cfg.OIDCBearer != nil {
			if p := cfg.OIDCBearer.Authenticate(r.Context(), token); p != nil {
				return ResolvedCredential{Principal: p, Lane: LaneOIDC}
			}
		}
		return ResolvedCredential{Failure: FailureInvalidToken}
	}
	// The cookie lane: SESSION STORE ONLY — a cookie is never an API
	// key, so a tossed or stale cookie holding a PAT-shaped value
	// cannot ride the key lane (the grammar pre-filter in
	// sessionCookieToken keeps junk off the hash lookup).
	if cfg.Sessions != nil {
		name := cfg.SessionCookie
		if name == "" {
			name = HostSessionCookie
		}
		if ck := sessionCookieToken(r, name); ck != "" {
			if p := cfg.Sessions.Authenticate(r.Context(), ck); p != nil {
				// NEVER mutate the resolved principal: the user store's
				// PrincipalFor caches and SHARES one *Principal per user,
				// so a sticky ViaCookie would leak between lanes — the
				// deadly direction is a BEARER request caching
				// ViaCookie=false and the next COOKIE write inheriting it,
				// silently bypassing the origin gate. The flag is
				// per-REQUEST: copy, mark, return.
				cp := *p
				cp.ViaCookie = true
				return ResolvedCredential{Principal: &cp, Lane: LaneCookieSession}
			}
		}
	}
	// A dead (expired/revoked/absent/junk) cookie is
	// FailureNoCredential — never a fall-through to any other lane.
	return ResolvedCredential{Failure: FailureNoCredential}
}
