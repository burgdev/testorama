// sessions_bearer_test.go — the cookie-session + bearer-mode store and
// middleware battery (openspec add-security-gates tasks 8.8-8.11): the
// delivery column (cookie default vs bearer), the bearer idle timeout
// (with reaping, and the cookie lane's immunity to it), the middleware's
// __Host-session cookie lane (header wins, cookie never resolves keys,
// ViaCookie flag), and the strict Origin gate on cookie-authenticated
// writes (missing/foreign Origin refused, same-host and allowlisted
// origins pass, bearer lanes skip by construction).
package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// bearerTestEnv is one store over a scratch DB plus a minted pair of
// sessions (cookie-delivery and bearer-delivery) for the same user.
type bearerTestEnv struct {
	users     *UserStore
	sessions  *SessionStore
	owner     string
	cookieTok string
	bearerTok string
}

func newBearerTestEnv(t *testing.T) *bearerTestEnv {
	t.Helper()
	d := testDB(t)
	users := NewUserStore(d)
	owner, err := users.CreateUser(context.Background(), NewUser{
		Org: model.DefaultOrgID, Login: "idle.owner", Password: "correct-horse-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := NewSessionStore(d, []byte("pepper"), users, 0)
	cookieTok, _, err := sessions.Mint(context.Background(), owner.ID, "browser")
	if err != nil {
		t.Fatal(err)
	}
	bearerTok, _, err := sessions.MintBearer(context.Background(), owner.ID, "memory")
	if err != nil {
		t.Fatal(err)
	}
	return &bearerTestEnv{users: users, sessions: sessions, owner: owner.ID,
		cookieTok: cookieTok, bearerTok: bearerTok}
}

// TestSessionDeliveryStamp: Mint stamps the cookie default, MintBearer
// stamps 'bearer', and the row is honest about its own delivery.
func TestSessionDeliveryStamp(t *testing.T) {
	e := newBearerTestEnv(t)
	ctx := context.Background()
	var cookieDelivery, bearerDelivery string
	if err := e.sessions.d.Read.QueryRowContext(ctx,
		e.sessions.d.Rebind("SELECT delivery FROM sessions WHERE token_hash = ?"),
		HashToken(e.sessions.pepper, e.cookieTok)).Scan(&cookieDelivery); err != nil {
		t.Fatal(err)
	}
	if err := e.sessions.d.Read.QueryRowContext(ctx,
		e.sessions.d.Rebind("SELECT delivery FROM sessions WHERE token_hash = ?"),
		HashToken(e.sessions.pepper, e.bearerTok)).Scan(&bearerDelivery); err != nil {
		t.Fatal(err)
	}
	if cookieDelivery != SessionDeliveryCookie {
		t.Fatalf("Mint delivery = %q, want the cookie default %q", cookieDelivery, SessionDeliveryCookie)
	}
	if bearerDelivery != SessionDeliveryBearer {
		t.Fatalf("MintBearer delivery = %q, want %q", bearerDelivery, SessionDeliveryBearer)
	}
}

// TestBearerSessionIdleTimeout: a bearer session whose last activity is
// older than the idle window is dead AND its row reaped; the cookie
// session with the SAME staleness stays live (the idle law is the
// bearer lane's alone — the httpOnly cookie keeps the 30-day life).
func TestBearerSessionIdleTimeout(t *testing.T) {
	e := newBearerTestEnv(t)
	ctx := context.Background()
	if p := e.sessions.Authenticate(ctx, e.bearerTok); p == nil {
		t.Fatal("fresh bearer session must authenticate")
	}
	// The stale shape: a session this process NEVER saw activity for (no
	// in-memory throttle entry — the map is the true last-activity record
	// for a live process, so backdating a row the map covers would be
	// masked, correctly). Mint a fresh bearer row and backdate BOTH its
	// anchors: last_used_at and created_at (the never-used fallback).
	staleTok, _, err := e.sessions.MintBearer(ctx, e.owner, "stale")
	if err != nil {
		t.Fatal(err)
	}
	stale := time.Now().Add(-DefaultBearerIdleTimeout - time.Minute).UnixMilli()
	if _, err := e.sessions.d.Write.ExecContext(ctx,
		e.sessions.d.Rebind("UPDATE sessions SET last_used_at = ?, created_at = ? WHERE token_hash = ?"),
		stale, stale, HashToken(e.sessions.pepper, staleTok)); err != nil {
		t.Fatal(err)
	}
	if p := e.sessions.Authenticate(ctx, staleTok); p != nil {
		t.Fatal("idle-expired bearer session authenticated — the in-memory token must die with the idle window")
	}
	var n int
	if err := e.sessions.d.Read.QueryRowContext(ctx,
		e.sessions.d.Rebind("SELECT COUNT(*) FROM sessions WHERE token_hash = ?"),
		HashToken(e.sessions.pepper, staleTok)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("idle-expired bearer session row not reaped")
	}
	// The cookie session: same staleness, still live.
	if _, err := e.sessions.d.Write.ExecContext(ctx,
		e.sessions.d.Rebind("UPDATE sessions SET last_used_at = ?, created_at = ? WHERE token_hash = ?"),
		stale, stale, HashToken(e.sessions.pepper, e.cookieTok)); err != nil {
		t.Fatal(err)
	}
	if p := e.sessions.Authenticate(ctx, e.cookieTok); p == nil {
		t.Fatal("idle staleness killed a COOKIE session — the idle timeout is the bearer lane's alone")
	}
}

// TestBearerSessionIdleBoundary: activity INSIDE the window keeps the
// bearer session alive (the check is a threshold, not "any last_used_at
// older than the row").
func TestBearerSessionIdleBoundary(t *testing.T) {
	e := newBearerTestEnv(t)
	ctx := context.Background()
	fresh := time.Now().Add(-time.Minute).UnixMilli() // well inside 30min
	if _, err := e.sessions.d.Write.ExecContext(ctx,
		e.sessions.d.Rebind("UPDATE sessions SET last_used_at = ? WHERE token_hash = ?"),
		fresh, HashToken(e.sessions.pepper, e.bearerTok)); err != nil {
		t.Fatal(err)
	}
	if p := e.sessions.Authenticate(ctx, e.bearerTok); p == nil {
		t.Fatal("bearer session inside the idle window must live")
	}
}

// TestSessionCookieTokenShape: the cookie seam's pre-filter — junk
// values (never token-shaped) answer "" without a DB round-trip, and a
// PAT-shaped value is NOT the session cookie's business (the cookie
// lane never resolves keys).
func TestSessionCookieTokenShape(t *testing.T) {
	r := httptest.NewRequest("POST", "/api/v1/x", nil)
	if tok := SessionCookieToken(r); tok != "" {
		t.Fatalf("no cookie → %q, want \"\"", tok)
	}
	r.AddCookie(&http.Cookie{Name: HostSessionCookie, Value: "not-a-token"}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	if tok := SessionCookieToken(r); tok != "" {
		t.Fatalf("junk cookie pre-filter → %q, want \"\"", tok)
	}
	r2 := httptest.NewRequest("POST", "/api/v1/x", nil)
	r2.AddCookie(&http.Cookie{Name: HostSessionCookie, Value: "tor_abcdefabcdefabcdef"}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	if tok := SessionCookieToken(r2); tok != "tor_abcdefabcdefabcdef" {
		t.Fatalf("token-shaped cookie → %q, want it passed through", tok)
	}
	// The legacy name is never read.
	r3 := httptest.NewRequest("POST", "/api/v1/x", nil)
	r3.AddCookie(&http.Cookie{Name: LegacySessionCookie, Value: "tor_abcdefabcdefabcdef"}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	if tok := SessionCookieToken(r3); tok != "" {
		t.Fatal("legacy tor_session cookie must not authenticate post-upgrade (the one-time-logout migration)")
	}
}

// TestNewSessionCookieAttributes pins the Set-Cookie law: __Host-session,
// HttpOnly, Secure, SameSite=Lax, Path=/, never a Domain, MaxAge>0.
// (Kept over the e2e twin TestSecurityCookieDeliveryAndAttributes: the
// Tier-2 coverage battery instruments non-server packages ONLY from the
// unit suites — the IT's exercise of cookie.go does not count there.)
func TestNewSessionCookieAttributes(t *testing.T) {
	c := NewSessionCookie("tor_x", time.Now().Add(time.Hour).UnixMilli())
	if c.Name != "__Host-session" {
		t.Fatalf("cookie name = %q, want __Host-session", c.Name)
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("attributes: HttpOnly=%v Secure=%v SameSite=%v — want all three hardened", c.HttpOnly, c.Secure, c.SameSite)
	}
	if c.Path != "/" {
		t.Fatalf("Path = %q, want /", c.Path)
	}
	if c.Domain != "" {
		t.Fatalf("Domain = %q — the __Host- contract forbids it (host-only)", c.Domain)
	}
	if c.MaxAge <= 0 {
		t.Fatalf("MaxAge = %d, want > 0", c.MaxAge)
	}
}

// TestCookieWriteOriginGate — the 8.9 matrix on the middleware's own
// gate: same-host Origin passes; foreign Origin (the sibling-org
// subdomain shape) is refused with nothing changed; MISSING Origin is
// refused; an allowlisted UI origin passes; a bearer-token write
// without any Origin passes (the gate is cookie-only by construction).
func TestCookieWriteOriginGate(t *testing.T) {
	e := newBearerTestEnv(t)
	_, ts2, _ := mwEnv(t, ModeKeys, func(cfg *MiddlewareConfig) {
		cfg.Sessions = e.sessions
		cfg.SessionCookie = HostSessionCookie
		cfg.UIOrigins = []string{"https://ui.example.com"}
		cfg.Store = nil
	})
	// The write surface is the self plane (PUT /api/v1/me/password —
	// KindSelf): no scope check, no star gate, so the ONLY 403 the
	// middleware can answer is the Origin gate (a KindGlobal probe like
	// POST /api/v1/projects would conflate the scope/star 403s in).
	post := func(origin string, withCookie bool) int {
		req2, _ := http.NewRequest("PUT", ts2.URL+"/api/v1/me/password", strings.NewReader("{}"))
		req2.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req2.Header.Set("Origin", origin)
		}
		if withCookie {
			req2.AddCookie(&http.Cookie{Name: HostSessionCookie, Value: e.cookieTok}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
		}
		resp, err := ts2.Client().Do(req2)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
		return resp.StatusCode
	}

	// Same-origin write (the SPA's shape): passes.
	if s := post("http://"+strings.TrimPrefix(ts2.URL, "http://"), true); s == http.StatusForbidden {
		t.Fatal("same-host Origin refused on a cookie write")
	}
	// Foreign origin (the spec's evil.testorama.io sibling-org shape).
	if s := post("https://evil.testorama.io", true); s != http.StatusForbidden {
		t.Fatalf("sibling-org Origin on cookie write = %d, want 403", s)
	}
	// Missing Origin: refused (the strict law).
	if s := post("", true); s != http.StatusForbidden {
		t.Fatalf("missing Origin on cookie write = %d, want 403", s)
	}
	// Allowlisted UI origin: passes.
	if s := post("https://ui.example.com", true); s == http.StatusForbidden {
		t.Fatal("allowlisted UI origin refused on a cookie write")
	}
	// Bearer lane: no cookie, no Origin — the gate must not apply (the
	// token rides the header, which no cross-site page can attach
	// without script access).
	reqB, _ := http.NewRequest("PUT", ts2.URL+"/api/v1/me/password", strings.NewReader("{}"))
	reqB.Header.Set("Content-Type", "application/json")
	reqB.Header.Set("Authorization", "Bearer "+e.cookieTok)
	respB, err := ts2.Client().Do(reqB)
	if err != nil {
		t.Fatal(err)
	}
	_ = respB.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
	if respB.StatusCode == http.StatusForbidden {
		t.Fatal("bearer write without Origin hit the cookie gate — the gate is cookie-only by construction")
	}
	// THE BYPASS PIN (rule-4 adversarial): the user store CACHES and
	// shares one *Principal per user — a prior BEARER-authenticated
	// request caches ViaCookie=false, and a cookie lane that mutated the
	// shared pointer would let the NEXT cookie-authenticated write skip
	// the gate entirely. Warm the cache bearer-first, then attack
	// cookie-style: the foreign-Origin write must STILL refuse.
	warm, _ := http.NewRequest("GET", ts2.URL+"/api/v1/me", nil)
	warm.Header.Set("Authorization", "Bearer "+e.cookieTok)
	if resp, err := ts2.Client().Do(warm); err != nil {
		t.Fatal(err)
	} else {
		_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
	}
	if s := post("https://evil.testorama.io", true); s != http.StatusForbidden {
		t.Fatalf("cookie write after a bearer request = %d, want 403 — the shared cached principal must not leak ViaCookie=false into the cookie lane", s)
	}
}

// TestCookieOriginAllowedTable — the EXACT-HOST pin (review fix,
// must 1): the gate's host compare is byte-exact after the case/dot
// fold, never a suffix match. The middleware battery above cannot pin
// this: its serving host is always 127.0.0.1:port, against which a
// HasSuffix mutation survives every foreign-origin probe (the
// reviewer's mutation stayed GREEN there). A DNS-shaped serving host
// (example.com) makes the suffix attack reachable: evil.example.com
// and notexample.com both END with the serving host and must still
// refuse; the trailing-dot fold (example.com.) must still pass.
func TestCookieOriginAllowedTable(t *testing.T) {
	// One request shape: serving host example.com (a DNS host, not a
	// loopback:port), Origin per row.
	req := func(origin string) *http.Request {
		r := httptest.NewRequest("PUT", "https://example.com/api/v1/x", nil)
		r.Host = "example.com"
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		return r
	}
	uiOrigins := []string{"https://ui.example.com"}
	cases := []struct {
		name   string
		origin string
		want   bool
	}{
		// The passing shapes.
		{"same host", "https://example.com", true},
		{"same host case-folded", "https://EXAMPLE.com", true},
		{"trailing-dot fold (origin side)", "https://example.com.", true},
		{"allowlisted UI origin", "https://ui.example.com", true},
		// The suffix attack: a subdomain of the serving host is a
		// DIFFERENT origin (this is the row a HasSuffix compare would
		// wave through).
		{"subdomain suffix attack", "https://evil.example.com", false},
		// The host-suffix lookalike: notexample.com ENDS with
		// example.com but shares no label boundary.
		{"host-suffix lookalike", "https://notexample.com", false},
		{"port mismatch", "https://example.com:8443", false},
		{"scheme-bearing lookalike in allowlist lane", "https://evil-ui.example.com", false},
		// The malformed + degenerate shapes never pass.
		{"null origin", "null", false},
		{"userinfo host confusion", "https://example.com@evil.com", false},
		{"unparseable", "://x", false},
		{"hostless", "https://", false},
		{"missing", "", false},
	}
	for _, tc := range cases {
		if got := CookieOriginAllowed(req(tc.origin), uiOrigins); got != tc.want {
			t.Errorf("%s: Origin %q → %v, want %v", tc.name, tc.origin, got, tc.want)
		}
		if got := OriginIsHost(req(tc.origin)); tc.want && tc.name != "allowlisted UI origin" && got != tc.want {
			t.Errorf("%s: OriginIsHost(%q) → %v, want %v", tc.name, tc.origin, got, tc.want)
		}
	}
	// The serving host's own trailing dot folds too (RFC 3986 dot
	// labeling): example.com. serves https://example.com.
	r := httptest.NewRequest("PUT", "https://example.com./api/v1/x", nil)
	r.Host = "example.com."
	r.Header.Set("Origin", "https://example.com")
	if !CookieOriginAllowed(r, nil) {
		t.Error("trailing-dot fold (host side): https://example.com must match serving host example.com.")
	}
	// And the allowlist stays an EXACT compare: neither a suffix of an
	// entry nor a trailing-dot variant of one passes.
	r2 := httptest.NewRequest("PUT", "https://example.com/api/v1/x", nil)
	r2.Host = "api.example.com"
	r2.Header.Set("Origin", "https://evil-ui.example.com")
	if CookieOriginAllowed(r2, uiOrigins) {
		t.Error("allowlist suffix lookalike https://evil-ui.example.com passed — the allowlist is exact")
	}
}
