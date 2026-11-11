package auth

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// mwEnv builds the middleware + a next handler that echoes the resolved
// principal kind, over a real key store (sqlite).
func mwEnv(t *testing.T, mode string, mutate func(*MiddlewareConfig)) (*Middleware, *httptest.Server, *client) {
	t.Helper()
	d := testDB(t)
	cfg := MiddlewareConfig{
		Mode:      mode,
		AdminHash: DigestToken("tor_adminsecret"),
		Store:     NewKeyStore(d, []byte("pepper")),
		Limiter:   NewRateLimiter(1000, 1000),
	}
	if mutate != nil {
		mutate(&cfg)
	}
	mw := NewMiddleware(cfg)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := PrincipalFromContext(r.Context())
		name := "none"
		if p != nil {
			name = p.Kind + "/" + p.ID
		}
		_, _ = w.Write([]byte(name))
	})
	ts := httptest.NewServer(mw.Wrap(next))
	t.Cleanup(ts.Close)
	c := &client{ts: ts, t: t}
	return mw, ts, c
}

type client struct {
	ts *httptest.Server
	t  *testing.T
}

func (c *client) do(method, path, token string) *http.Response {
	c.t.Helper()
	req, err := http.NewRequest(method, c.ts.URL+path, nil)
	if err != nil {
		c.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	c.t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func bodyJSON(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return m
}

// mint creates a key in the middleware's store and returns the token.
func mint(t *testing.T, mw *Middleware, mutate func(nk *NewKey)) string {
	t.Helper()
	nk := NewKey{Org: model.DefaultOrgID, Name: "test", Projects: []string{"ci"}, Scopes: []string{"results:write", "read:*"}}
	if mutate != nil {
		mutate(&nk)
	}
	tok, _, err := storeOf(mw).Create(t.Context(), nk, nil)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func storeOf(mw *Middleware) *KeyStore { return mw.cfg.Store }

func TestMiddlewareNoneModePassthrough(t *testing.T) {
	_, _, c := mwEnv(t, ModeNone, nil)
	resp := c.do("POST", "/api/v1/projects/ci/testruns", "")
	if resp.StatusCode != 200 {
		t.Fatalf("none mode denied: %d", resp.StatusCode)
	}
}

func TestMiddleware401MissingAndInvalid(t *testing.T) {
	_, _, c := mwEnv(t, ModeKeys, nil)
	resp := c.do("GET", "/api/v1/projects/ci/testruns", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing key = %d, want 401", resp.StatusCode)
	}
	if resp.Header.Get("WWW-Authenticate") == "" {
		t.Fatal("401 must carry WWW-Authenticate")
	}
	// invalid token is indistinguishable from missing (no validity leak)
	inv := c.do("GET", "/api/v1/projects/ci/testruns", "tor_notarealtoken0000000000000000000000000000000000000000")
	if inv.StatusCode != 401 {
		t.Fatalf("invalid key = %d, want 401", inv.StatusCode)
	}
	if fmt.Sprint(bodyJSON(t, inv)) != fmt.Sprint(bodyJSON(t, resp)) {
		t.Fatal("invalid-key body differs from missing-key body")
	}
}

func TestMiddlewareAdminTokenAllScopes(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	for _, path := range []string{
		"/api/v1/projects/ci/testruns",
		"/api/v1/admin/keys",
		"/api/v1/settings",
	} {
		resp := c.do("GET", path, "tor_adminsecret")
		if resp.StatusCode != 200 {
			t.Fatalf("admin denied on %s: %d", path, resp.StatusCode)
		}
	}
	_ = mw
}

func TestMiddlewareKeyHappyPath(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	tok := mint(t, mw, nil)
	if resp := c.do("GET", "/api/v1/projects/ci/testruns", tok); resp.StatusCode != 200 {
		t.Fatalf("read denied: %d", resp.StatusCode)
	}
	if resp := c.do("POST", "/api/v1/projects/ci/testruns", tok); resp.StatusCode != 200 {
		t.Fatalf("write denied: %d", resp.StatusCode)
	}
}

func TestMiddleware403NamesMissingScope(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	tok := mint(t, mw, func(nk *NewKey) { nk.Scopes = []string{"read:*"} })
	resp := c.do("POST", "/api/v1/projects/ci/filters", tok)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("scope denial = %d, want 403", resp.StatusCode)
	}
	body := bodyJSON(t, resp)
	if body["error"] != "forbidden" || !contains(body["message"], "filters:write") {
		t.Fatalf("403 must name the missing scope: %v", body)
	}
}

func TestMiddleware404NoLeakCrossProject(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	tok := mint(t, mw, nil) // scoped to "ci"
	// foreign project (exists or not) is a 404 identical to the genuine
	// unknown-project shape — never a 403 revealing existence.
	foreign := c.do("GET", "/api/v1/projects/other-team/testruns", tok)
	if foreign.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-project = %d, want 404", foreign.StatusCode)
	}
	b1 := bodyJSON(t, foreign)
	if b1["error"] != "project-not-found" {
		t.Fatalf("cross-project body = %v", b1)
	}
	nonexistent := c.do("GET", "/api/v1/projects/never-existed/testruns", tok)
	b2 := bodyJSON(t, nonexistent)
	// Same status + code; the only difference is the caller's own project
	// name echoed back — the response cannot distinguish "exists but
	// forbidden" from "never existed".
	if b2["error"] != b1["error"] || b2["status"] != b1["status"] {
		t.Fatalf("foreign vs nonexistent shapes differ: %v vs %v", b1, b2)
	}
	if !contains(b2["message"], "does not exist") {
		t.Fatalf("nonexistent message = %v", b2["message"])
	}
	// allowed project still passes
	if resp := c.do("GET", "/api/v1/projects/ci/testruns", tok); resp.StatusCode != 200 {
		t.Fatalf("own project denied: %d", resp.StatusCode)
	}
}

func TestMiddlewareUploadStatusProjectResolution(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, func(cfg *MiddlewareConfig) {
		cfg.ResolveUploadProject = func(ctx context.Context, id string) (string, bool) {
			if id == "b1" {
				return "secret-project", true
			}
			return "", false
		}
	})
	tok := mint(t, mw, nil) // scoped to "ci"
	resp := c.do("GET", "/api/v1/uploads/b1", tok)
	if resp.StatusCode != 404 {
		t.Fatalf("foreign batch = %d, want 404-no-leak", resp.StatusCode)
	}
	if body := bodyJSON(t, resp); body["error"] != "batch-not-found" {
		t.Fatalf("foreign batch body = %v", body)
	}
	// unknown batches pass through to the handler — which owns the
	// genuine batch-not-found response (here the echo handler answers 200).
	resp = c.do("GET", "/api/v1/uploads/unknown", tok)
	if resp.StatusCode != 200 {
		t.Fatalf("unknown batch = %d, want pass-through to handler", resp.StatusCode)
	}
}

func TestMiddlewareEventsTopicIsolation(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	tok := mint(t, mw, nil) // scoped to "ci"
	// foreign topic → 404 no-leak
	if resp := c.do("GET", "/api/v1/events?topics=project.other-team", tok); resp.StatusCode != 404 {
		t.Fatalf("foreign topic = %d, want 404", resp.StatusCode)
	}
	// own topic streams
	if resp := c.do("GET", "/api/v1/events?topics=project.ci", tok); resp.StatusCode != 200 {
		t.Fatalf("own topic denied: %d", resp.StatusCode)
	}
	// global stream ("*" / no topics) needs an unrestricted key
	if resp := c.do("GET", "/api/v1/events", tok); resp.StatusCode != 403 {
		t.Fatalf("scoped key on global stream = %d, want 403", resp.StatusCode)
	}
}

func TestMiddlewareQueryStringKeyRejected(t *testing.T) {
	_, ts, _ := mwEnv(t, ModeKeys, nil)
	req, _ := http.NewRequest("GET", ts.URL+"/api/v1/projects/ci/testruns?key=tor_supersecretkey1234567890123456789012", nil)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("query-string key = %d, want 400", resp.StatusCode)
	}
	if body := bodyJSON(t, resp); body["error"] != "key-in-query-string" {
		t.Fatalf("body = %v", body)
	}
}

func TestMiddlewareRateLimited429(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, func(cfg *MiddlewareConfig) {
		cfg.Limiter = NewRateLimiter(2, 1000) // 2 writes/min
	})
	tok := mint(t, mw, nil)
	var last *http.Response
	for i := 0; i < 3; i++ {
		last = c.do("POST", "/api/v1/projects/ci/testruns", tok)
	}
	if last.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("third write = %d, want 429", last.StatusCode)
	}
	if ra := last.Header.Get("Retry-After"); ra == "" {
		t.Fatal("429 must carry Retry-After")
	}
	// reads unaffected
	if resp := c.do("GET", "/api/v1/projects/ci/testruns", tok); resp.StatusCode != 200 {
		t.Fatalf("read throttled by write bucket: %d", resp.StatusCode)
	}
	// admin tokens are not key-rate-capped
	for i := 0; i < 5; i++ {
		if resp := c.do("POST", "/api/v1/projects/ci/testruns", "tor_adminsecret"); resp.StatusCode != 200 {
			t.Fatalf("admin write rate-limited: %d", resp.StatusCode)
		}
	}
}

func TestMiddlewareSingleAdminAnonymousRead(t *testing.T) {
	_, _, c := mwEnv(t, ModeSingleAdmin, func(cfg *MiddlewareConfig) { cfg.AnonymousRead = true })
	if resp := c.do("GET", "/api/v1/projects/ci/testruns", ""); resp.StatusCode != 200 {
		t.Fatalf("anonymous read denied: %d", resp.StatusCode)
	}
	if resp := c.do("POST", "/api/v1/projects/ci/testruns", ""); resp.StatusCode != 401 {
		t.Fatalf("anonymous write allowed: %d", resp.StatusCode)
	}
	// opt-out
	_, _, c2 := mwEnv(t, ModeSingleAdmin, nil)
	if resp := c2.do("GET", "/api/v1/projects/ci/testruns", ""); resp.StatusCode != 401 {
		t.Fatalf("anonymous read allowed when off: %d", resp.StatusCode)
	}
}

func TestMiddlewarePublicHealthAndUnknownPaths(t *testing.T) {
	_, _, c := mwEnv(t, ModeKeys, nil)
	if resp := c.do("GET", "/api/v1/health", ""); resp.StatusCode != 200 {
		t.Fatalf("health not public: %d", resp.StatusCode)
	}
	resp := c.do("GET", "/api/v1/admin/secret", "")
	if resp.StatusCode != 404 {
		t.Fatalf("unknown admin path = %d, want 404", resp.StatusCode)
	}
	if body := bodyJSON(t, resp); body["error"] != "not-found" {
		t.Fatalf("unknown path body = %v", body)
	}
}

func contains(v any, sub string) bool {
	s, ok := v.(string)
	return ok && strings.Contains(s, sub)
}

// --- trusted proxies (add-tls) -------------------------------------------------

// doXFF issues one request with an explicit X-Forwarded-For header and
// returns the status (the pre-auth bucket path under test).
func doXFF(t *testing.T, tsURL, path, token, xff string) int {
	t.Helper()
	req, err := http.NewRequest("GET", tsURL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("X-Forwarded-For", xff)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode
}

// Spec tls scenario "Rate limiting behind a proxy": with the proxy CIDR
// trusted, two clients behind it get INDEPENDENT rate buckets keyed on
// their forwarded IPs — one abusive client no longer 429s the other.
func TestMiddlewareIPRateTrustedProxySeparateBuckets(t *testing.T) {
	mw, ts, _ := mwEnv(t, ModeKeys, func(cfg *MiddlewareConfig) {
		cfg.IPRatePerMin = 2
		// The httptest peer is 127.0.0.1 — trust it as "the proxy".
		cfg.TrustedProxies = trustFor(t, "127.0.0.0/8")
	})
	tok := mint(t, mw, nil)
	const p = "/api/v1/projects/ci/testruns"
	for i := 0; i < 2; i++ {
		if got := doXFF(t, ts.URL, p, tok, "203.0.113.9"); got != 200 {
			t.Fatalf("client A request %d = %d, want 200", i+1, got)
		}
	}
	// Client A's bucket (cap 2) is exhausted…
	if got := doXFF(t, ts.URL, p, tok, "203.0.113.9"); got != 429 {
		t.Fatalf("client A third request = %d, want 429", got)
	}
	// …but client B behind the same proxy is a DIFFERENT bucket.
	if got := doXFF(t, ts.URL, p, tok, "198.51.100.7"); got != 200 {
		t.Fatalf("client B throttled by client A's bucket: %d, want 200", got)
	}
}

// Spec tls scenario "Untrusted forwarded header": a DIRECT client's
// spoofed X-Forwarded-For is ignored — the peer IP is the bucket key,
// exactly as before the knob (whether or not a trust list exists for
// other networks).
func TestMiddlewareIPRateUntrustedForwardedIgnored(t *testing.T) {
	mw, ts, _ := mwEnv(t, ModeKeys, func(cfg *MiddlewareConfig) {
		cfg.IPRatePerMin = 2
		// Trust exists — but NOT for the loopback peer the requests
		// actually come from.
		cfg.TrustedProxies = trustFor(t, "10.0.0.0/8")
	})
	tok := mint(t, mw, nil)
	const p = "/api/v1/projects/ci/testruns"
	// Two different spoofed forwarded values: if the header were
	// honored these would be separate buckets and all three pass.
	if got := doXFF(t, ts.URL, p, tok, "1.1.1.1"); got != 200 {
		t.Fatalf("request 1 = %d, want 200", got)
	}
	if got := doXFF(t, ts.URL, p, tok, "2.2.2.2"); got != 200 {
		t.Fatalf("request 2 = %d, want 200", got)
	}
	if got := doXFF(t, ts.URL, p, tok, "3.3.3.3"); got != 429 {
		t.Fatalf("request 3 = %d, want 429 (all three share the peer bucket)", got)
	}
}

// TestMiddlewareUserPrincipalRateLimited429 (add-audit-fixes-4 finding
// 7): the per-key rate caps bind USER principals too — the session
// lanes are key-equivalent, so a login-session principal over the write
// cap answers 429 exactly like a key would (the bucket keys on the
// user id; the operator planes stay uncapped).
func TestMiddlewareUserPrincipalRateLimited429(t *testing.T) {
	d := testDB(t)
	users := NewUserStore(d)
	owner, err := users.CreateUser(context.Background(), NewUser{
		Org: model.DefaultOrgID, Login: "cap.user", Password: "correct-horse-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := NewSessionStore(d, []byte("pepper"), users, 0)
	tok, _, err := sessions.MintBearer(context.Background(), owner.ID, "memory")
	if err != nil {
		t.Fatal(err)
	}
	mw, _, c := mwEnv(t, ModeKeys, func(cfg *MiddlewareConfig) {
		cfg.Sessions = sessions
		cfg.Limiter = NewRateLimiter(2, 1000) // 2 writes/min
	})
	_ = mw
	var last *http.Response
	for i := 0; i < 3; i++ {
		last = c.do("POST", "/api/v1/projects/ci/testruns", tok)
	}
	if last.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("third session write = %d, want 429 (user principals ride the per-key caps)", last.StatusCode)
	}
	if ra := last.Header.Get("Retry-After"); ra == "" {
		t.Fatal("429 must carry Retry-After")
	}
	// reads unaffected by the write bucket
	if resp := c.do("GET", "/api/v1/projects/ci/testruns", tok); resp.StatusCode != 200 {
		t.Fatalf("session read throttled by write bucket: %d", resp.StatusCode)
	}
	// the admin token stays uncapped (the operator plane)
	for i := 0; i < 5; i++ {
		if resp := c.do("POST", "/api/v1/projects/ci/testruns", "tor_adminsecret"); resp.StatusCode != 200 {
			t.Fatalf("admin write rate-limited: %d", resp.StatusCode)
		}
	}
}
