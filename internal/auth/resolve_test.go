// resolve_test.go — the shared resolver's focused cells (openspec
// fix-report-viewer-session-cookie, design §6: the resolver's own pins
// and their mutants, the ones the owner's P0 named): the lane set and
// its precedence (the header lanes first, the cookie lane only when no
// header token rides the request, the header token winning over any
// cookie), the cookie lane's session-store-only law (a key-shaped
// cookie value never rides the key lane), the dead-cookie refusal
// (expired/revoked never falls through to another lane), and the
// copy-and-mark invariant (the shared principal cache is never
// mutated: a bearer request never caches ViaCookie, a cookie request's
// principal never leaks into a keyed lane).
package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// resolveEnv is one scratch DB with the session store, a user, a
// cookie-delivery session, an API key and the admin digest armed —
// every lane resolvable in one place.
type resolveEnv struct {
	users     *UserStore
	sessions  *SessionStore
	owner     string
	cookieTok string
	keyTok    string
}

func newResolveEnv(t *testing.T) *resolveEnv {
	t.Helper()
	d := testDB(t)
	users := NewUserStore(d)
	owner, err := users.CreateUser(t.Context(), NewUser{
		Org: model.DefaultOrgID, Login: "resolve.owner", Password: "correct-horse-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := NewSessionStore(d, []byte("pepper"), users, 0)
	cookieTok, _, err := sessions.Mint(t.Context(), owner.ID, "browser")
	if err != nil {
		t.Fatal(err)
	}
	keys := NewKeyStore(d, []byte("pepper"))
	keyTok, _, err := keys.Create(t.Context(), NewKey{
		Org: model.DefaultOrgID, Name: "resolve-key", Projects: []string{"own"},
		Scopes: []string{"testRuns:read"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &resolveEnv{users: users, sessions: sessions, owner: owner.ID,
		cookieTok: cookieTok, keyTok: keyTok}
}

// req builds a request against an arbitrary host with optional header
// token and cookie ("" = absent).
func resolveReq(t *testing.T, bearer, cookie string) *http.Request {
	t.Helper()
	r := httptest.NewRequest("GET", "https://example.com/api/v1/x", nil)
	r.Host = "example.com"
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: HostSessionCookie, Value: cookie}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	}
	return r
}

// TestResolveCredentialLaneSet pins the lane each credential resolves
// through and its naming (design §2.3): the admin digest, the session
// bearer, the key, the cookie session — and the precedence, the header
// lanes first.
func TestResolveCredentialLaneSet(t *testing.T) {
	e := newResolveEnv(t)
	cfg := ResolveConfig{
		AdminHash: DigestToken("tor_admin_token_0123456789"),
		Sessions:  e.sessions,
		Store:     NewKeyStore(testDB(t), []byte("pepper")),
	}
	// the key store needs the SAME db the key was minted into: rebuild
	// the config with the env's stores (a second KeyStore over the same
	// db as the mint is the honest wiring — the store is stateless).
	d := e.sessions.d
	cfg.Store = NewKeyStore(d, []byte("pepper"))

	// Admin digest: header-admin.
	res := ResolveCredential(resolveReq(t, "tor_admin_token_0123456789", ""), cfg)
	if res.Principal == nil || res.Lane != LaneHeaderAdmin {
		t.Fatalf("admin digest = principal %v lane %q failure %q, want header-admin", res.Principal, res.Lane, res.Failure)
	}
	// Session bearer: the header token resolves as a login session.
	res = ResolveCredential(resolveReq(t, e.cookieTok, ""), cfg)
	if res.Principal == nil || res.Lane != LaneSessionBearer {
		t.Fatalf("session bearer = principal %v lane %q, want session-bearer", res.Principal, res.Lane)
	}
	if res.Principal.ViaCookie {
		t.Fatal("bearer-resolved session principal carries ViaCookie — the flag is the cookie lane's alone")
	}
	// Key: the header token resolves as an API key.
	res = ResolveCredential(resolveReq(t, e.keyTok, ""), cfg)
	if res.Principal == nil || res.Lane != LaneKey {
		t.Fatalf("key = principal %v lane %q, want key", res.Principal, res.Lane)
	}
	if res.Principal.Kind != KindKey || res.Principal.KeyID == "" {
		t.Fatalf("key principal shape = %+v, want KindKey with KeyID", res.Principal)
	}
	// Cookie session: no header, the cookie resolves through the session
	// store and the principal is the COPY, marked ViaCookie.
	res = ResolveCredential(resolveReq(t, "", e.cookieTok), cfg)
	if res.Principal == nil || res.Lane != LaneCookieSession {
		t.Fatalf("cookie = principal %v lane %q failure %q, want cookie-session", res.Principal, res.Lane, res.Failure)
	}
	if !res.Principal.ViaCookie {
		t.Fatal("cookie-resolved principal lacks ViaCookie — the origin gate would not apply")
	}
	// Nothing at all: no-credential.
	res = ResolveCredential(resolveReq(t, "", ""), cfg)
	if res.Principal != nil || res.Failure != FailureNoCredential {
		t.Fatalf("no credential = principal %v failure %q, want no-credential", res.Principal, res.Failure)
	}
	// An unknown header token resolves nowhere (no OIDC lane armed
	// here): invalid-token.
	res = ResolveCredential(resolveReq(t, "tor_totally_unknown_token_000000000000", e.cookieTok), cfg)
	if res.Principal != nil || res.Failure != FailureInvalidToken {
		t.Fatalf("unknown header token = principal %v failure %q, want invalid-token", res.Principal, res.Failure)
	}
}

// TestResolveCredentialHeaderWins pins THE precedence (design §2.1, the
// security capability's "the header wins over the cookie"): a request
// carrying a header token is authenticated by that header ALONE — the
// cookie is never consulted, so a valid key answers by the key with a
// foreign cookie riding, and a dead cookie cannot drag a bearer
// request down.
func TestResolveCredentialHeaderWins(t *testing.T) {
	e := newResolveEnv(t)
	cfg := ResolveConfig{Sessions: e.sessions, Store: NewKeyStore(e.sessions.d, []byte("pepper"))}

	// A valid key with a foreign (junk) cookie riding: the key answers.
	res := ResolveCredential(resolveReq(t, e.keyTok, "tor_not_a_session_0000000000000000"), cfg)
	if res.Lane != LaneKey || res.Principal == nil {
		t.Fatalf("key with foreign cookie = lane %q principal %v, want key — the header wins", res.Lane, res.Principal)
	}
	// A valid session bearer with a dead cookie riding: the bearer answers.
	res = ResolveCredential(resolveReq(t, e.cookieTok, "tor_dead_session_0000000000000000"), cfg)
	if res.Lane != LaneSessionBearer || res.Principal == nil {
		t.Fatalf("bearer with dead cookie = lane %q principal %v, want session-bearer — the header wins", res.Lane, res.Principal)
	}
}

// TestResolveCredentialKeyShapedCookie pins the cookie lane's
// session-store-only law: a syntactically valid API key in the cookie
// authenticates NOTHING (never the key lane).
func TestResolveCredentialKeyShapedCookie(t *testing.T) {
	e := newResolveEnv(t)
	cfg := ResolveConfig{Sessions: e.sessions, Store: NewKeyStore(e.sessions.d, []byte("pepper"))}
	res := ResolveCredential(resolveReq(t, "", e.keyTok), cfg)
	if res.Principal != nil || res.Failure != FailureNoCredential {
		t.Fatalf("key-shaped cookie = principal %v failure %q, want a plain refusal — the cookie lane never consults the key store", res.Principal, res.Failure)
	}
}

// TestResolveCredentialDeadCookie pins the dead-cookie refusal: an
// expired or revoked session's cookie answers no-credential, never a
// fall-through to another lane (a junk-shaped cookie likewise).
func TestResolveCredentialDeadCookie(t *testing.T) {
	e := newResolveEnv(t)
	cfg := ResolveConfig{Sessions: e.sessions, Store: NewKeyStore(e.sessions.d, []byte("pepper"))}
	// A second cookie-delivery session, then revoked (Revoke takes the
	// session's row id — read it back through the hash lookup).
	dead, rec, err := e.sessions.Mint(t.Context(), e.owner, "browser2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.sessions.Revoke(context.Background(), e.owner, rec.ID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	res := ResolveCredential(resolveReq(t, "", dead), cfg)
	if res.Principal != nil || res.Failure != FailureNoCredential {
		t.Fatalf("revoked cookie = principal %v failure %q, want no-credential (never a fall-through)", res.Principal, res.Failure)
	}
	// Expired: backdate the row past its expiry.
	old, _, err := e.sessions.Mint(t.Context(), e.owner, "browser3")
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour).UnixMilli()
	if _, err := e.sessions.d.Write.ExecContext(t.Context(),
		e.sessions.d.Rebind("UPDATE sessions SET expires_at = ? WHERE token_hash = ?"),
		past, HashToken(e.sessions.pepper, old)); err != nil {
		t.Fatal(err)
	}
	res = ResolveCredential(resolveReq(t, "", old), cfg)
	if res.Principal != nil || res.Failure != FailureNoCredential {
		t.Fatalf("expired cookie = principal %v failure %q, want no-credential (never a fall-through)", res.Principal, res.Failure)
	}
}

// TestResolveCredentialCopyAndMark pins the copy-and-mark invariant
// (design §2.4): the user store's PrincipalFor caches and SHARES one
// *Principal per user, so the cookie branch's ViaCookie must land on a
// COPY — a bearer request that follows a cookie request must see
// ViaCookie=false, and the cookie request's principal must never leak
// into a keyed lane. The mutant is the resolver mutating the cached
// principal in place (drop the copy) — this cell reds both directions.
func TestResolveCredentialCopyAndMark(t *testing.T) {
	e := newResolveEnv(t)
	cfg := ResolveConfig{Sessions: e.sessions, Store: NewKeyStore(e.sessions.d, []byte("pepper"))}
	// Cookie first: the copy is marked.
	cookieRes := ResolveCredential(resolveReq(t, "", e.cookieTok), cfg)
	if !cookieRes.Principal.ViaCookie {
		t.Fatal("cookie principal lacks ViaCookie")
	}
	// Bearer next, the SAME user's session as a header token: the cached
	// principal must NOT carry the cookie request's flag.
	bearerRes := ResolveCredential(resolveReq(t, e.cookieTok, ""), cfg)
	if bearerRes.Principal.ViaCookie {
		t.Fatal("a bearer request resolved with ViaCookie=true — the cookie branch mutated the shared cached principal")
	}
	// And the reverse order, a fresh env: bearer first, then cookie.
	e2 := newResolveEnv(t)
	cfg2 := ResolveConfig{Sessions: e2.sessions, Store: NewKeyStore(e2.sessions.d, []byte("pepper"))}
	first := ResolveCredential(resolveReq(t, e2.cookieTok, ""), cfg2)
	if first.Principal.ViaCookie {
		t.Fatal("bearer-first resolution carried ViaCookie (the flag is per-request, never cached)")
	}
	second := ResolveCredential(resolveReq(t, "", e2.cookieTok), cfg2)
	if !second.Principal.ViaCookie {
		t.Fatal("cookie resolution after a bearer request lacks ViaCookie — the shared cache must not pin the bearer request's flag")
	}
	// The keyed lane: the cookie request's principal (same user) never
	// resolves as a key — the cookie lane consults the session store
	// only, and the key lane never sees the cookie at all.
	third := ResolveCredential(resolveReq(t, "", e2.cookieTok), cfg2)
	if third.Lane != LaneCookieSession {
		t.Fatalf("cookie lane = %q, want cookie-session only", third.Lane)
	}
}
