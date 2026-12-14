// oidc_test.go — the OIDC RP's security core, unit-pinned: PKCE S256
// correctness (RFC 7636 test vector), discovery issuer validation (the
// poisoning guard), the state store's single-use/binding laws, and the
// authorize URL's wire shape (the verifier NEVER appears on it).
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestPKCEChallengeRFC7636 pins S256 against the RFC's own test vector
// (appendix B): a wrong derivation (plain, b64std padding, hashing the
// challenge) cannot pass this.
func TestPKCEChallengeRFC7636(t *testing.T) {
	const verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	const want = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	if got := pkceChallenge(verifier); got != want {
		t.Fatalf("S256(%q) = %q, want the RFC 7636 vector %q", verifier, got, want)
	}
}

// TestRandomURLShape: flow secrets are 43-char base64url (no padding,
// no +/) — the RFC 7636 unreserved alphabet.
func TestRandomURLShape(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 32; i++ {
		s, err := randomURL(32)
		if err != nil {
			t.Fatal(err)
		}
		if len(s) != 43 {
			t.Fatalf("randomURL(32) len = %d, want 43", len(s))
		}
		if strings.ContainsAny(s, "+/=") {
			t.Fatalf("randomURL emitted %q — base64url only", s)
		}
		if seen[s] {
			t.Fatalf("randomURL repeated %q", s)
		}
		seen[s] = true
	}
}

func TestWellKnownURL(t *testing.T) {
	cases := map[string]string{
		"https://sso.example.com":              "https://sso.example.com/.well-known/openid-configuration",
		"https://sso.example.com/":             "https://sso.example.com/.well-known/openid-configuration",
		"https://kc.example.com/realms/acme":   "https://kc.example.com/.well-known/openid-configuration/realms/acme",
		"https://sso.example.com/oidc/trusted": "https://sso.example.com/.well-known/openid-configuration/oidc/trusted",
	}
	for issuer, want := range cases {
		if got, err := wellKnownURL(issuer); err != nil || got != want {
			t.Errorf("wellKnownURL(%q) = %q (%v), want %q", issuer, got, err, want)
		}
	}
}

// stubIssuer is a minimal OIDC issuer for the RP tests: discovery +
// authorize (records the challenge, mints a code) + token (enforces
// PKCE S256 against the recorded challenge) + userinfo. poison flips
// the discovery doc's issuer claim (the poisoning knob); rejectCode
// forces the token endpoint to refuse a specific code.
type stubIssuer struct {
	srv        *httptest.Server
	issuer     string
	poison     atomic.Bool
	rejectCode atomic.Value // string

	mu         chan struct{} // guards below (buffered 1 = mutex)
	challenges map[string]string
	codes      map[string]string // access token -> sub key
}

func newStubIssuer(t *testing.T) *stubIssuer {
	t.Helper()
	st := &stubIssuer{mu: make(chan struct{}, 1), challenges: map[string]string{}, codes: map[string]string{}}
	st.mu <- struct{}{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		issuer := st.issuer
		if st.poison.Load() {
			issuer = "https://attacker.example.com"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":                 issuer,
			"authorization_endpoint": st.issuer + "/authorize",
			"token_endpoint":         st.issuer + "/token",
			"userinfo_endpoint":      st.issuer + "/userinfo",
		})
	})
	mux.HandleFunc("GET /authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		challenge := q.Get("code_challenge")
		code, err := randomURL(16)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		<-st.mu
		st.challenges[code] = challenge
		st.mu <- struct{}{}
		q2 := url.Values{"code": {code}, "state": {q.Get("state")}}
		http.Redirect(w, r, q.Get("redirect_uri")+"?"+q2.Encode(), http.StatusFound) //nolint:gosec // G710: the fake IdP's authorize redirect: redirect_uri is the callback of the test's own client (the provider the test registered), the code and state the fake minted itself; the test's own server (fix-lint-gosec, R-LG-8)
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", 400)
			return
		}
		code := r.PostForm.Get("code")
		verifier := r.PostForm.Get("code_verifier")
		var want string
		<-st.mu
		want = st.challenges[code]
		st.mu <- struct{}{}
		if rc, ok := st.rejectCode.Load().(string); ok && rc == code {
			want = "" // forced failure: the stored challenge vanishes
		}
		if want == "" || pkceChallenge(verifier) != want {
			http.Error(w, "invalid_grant: PKCE verification failed", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": code})
	})
	mux.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"sub": tok, "email": "alice@example.com", "email_verified": true,
			"preferred_username": "alice", "name": "Alice Example",
		})
	})
	st.srv = httptest.NewServer(mux)
	t.Cleanup(st.srv.Close)
	st.issuer = st.srv.URL
	return st
}

func newTestProvider(st *stubIssuer) *OIDCProvider {
	return NewOIDCProvider(OIDCConfig{
		IssuerURL: st.issuer, ClientID: "testorama",
		HTTPClient: st.srv.Client(), Timeout: 5 * time.Second,
	})
}

// noFollow is a client that reports redirects instead of following them
// (the flow tests drive each hop by hand, asserting every Location).
func noFollow() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

// TestOIDCPKCERoundTrip: the happy path — discovery validates, the
// authorize URL carries the S256 challenge but NEVER the verifier, and
// the redemption presents the server-stored verifier (the stub enforces
// the pair; success proves the verifier matched the challenge).
func TestOIDCPKCERoundTrip(t *testing.T) {
	st := newStubIssuer(t)
	p := newTestProvider(st)

	login, err := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	au, _ := url.Parse(login.AuthorizeURL)
	q := au.Query()
	if q.Get("code_challenge_method") != "S256" {
		t.Fatalf("method = %q, want S256", q.Get("code_challenge_method"))
	}
	if v := q.Get("code_verifier"); v != "" {
		t.Fatalf("authorize URL carries the code_verifier (%q) — the PKCE secret must stay server-side", v)
	}
	if q.Get("client_id") != "testorama" || q.Get("response_type") != "code" {
		t.Fatalf("authorize params = %v", q)
	}
	if sc := q.Get("scope"); !strings.Contains(sc, "openid") {
		t.Fatalf("scope = %q, want openid among them", sc)
	}
	if ch := q.Get("code_challenge"); len(ch) != 43 {
		t.Fatalf("challenge %q is not a 43-char S256 value", ch)
	}

	cli := noFollow()
	resp, err := cli.Get(login.AuthorizeURL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
	cb, _ := url.Parse(resp.Header.Get("Location"))
	ident, rerr := p.Redeem(context.Background(), cb.Query().Get("state"), login.State,
		cb.Query().Get("code"), "http://rp.example.com/cb")
	if rerr != nil {
		t.Fatalf("redeem: %v", rerr)
	}
	if ident.Email != "alice@example.com" || !ident.EmailVerified || ident.Sub == "" {
		t.Fatalf("identity = %+v", ident)
	}
}

// TestOIDCVerifierTheft: an attacker who steals the CODE (and even the
// state cookie) still cannot use it — only the server holds the
// verifier, and the stub's PKCE enforcement fails any redemption whose
// verifier does not hash to the recorded challenge. Forcing the stub
// to drop the challenge (the "verifier leaked/replaced" shape) makes
// the exchange fail with ErrOIDCExchange.
func TestOIDCVerifierTheft(t *testing.T) {
	st := newStubIssuer(t)
	p := newTestProvider(st)

	login, _ := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	cli := noFollow()
	resp, err := cli.Get(login.AuthorizeURL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
	cb, _ := url.Parse(resp.Header.Get("Location"))
	code := cb.Query().Get("code")

	// The stub forgets the challenge (simulating that whatever verifier
	// the attacker presents cannot match the genuine one).
	st.rejectCode.Store(code)
	_, rerr := p.Redeem(context.Background(), cb.Query().Get("state"), login.State, code, "http://rp.example.com/cb")
	if rerr == nil || !strings.Contains(rerr.Error(), ErrOIDCExchange.Error()) {
		t.Fatalf("redeem with a stale/foreign verifier = %v, want ErrOIDCExchange", rerr)
	}
}

// TestOIDCStateBinding: redemption requires parameter == cookie == a
// live store entry; anything else is ErrOIDCState (fixation, replay,
// foreign browser), and a consumed state never redeems twice.
func TestOIDCStateBinding(t *testing.T) {
	st := newStubIssuer(t)
	p := newTestProvider(st)

	login, _ := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	cli := noFollow()
	resp, err := cli.Get(login.AuthorizeURL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
	cb, _ := url.Parse(resp.Header.Get("Location"))
	state, code := cb.Query().Get("state"), cb.Query().Get("code")
	if state != login.State {
		t.Fatalf("issuer round-tripped state %q, want the minted %q", state, login.State)
	}

	// Foreign cookie (fixation): the state param names ANOTHER flow.
	other, _ := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	if _, err := p.Redeem(context.Background(), state, other.State, code, "http://rp.example.com/cb"); err == nil {
		t.Fatal("redeem with a mismatched cookie succeeded — state fixation is possible")
	}
	// Missing cookie.
	if _, err := p.Redeem(context.Background(), state, "", code, "http://rp.example.com/cb"); err == nil {
		t.Fatal("redeem without the cookie succeeded")
	}
	// Unknown state.
	if _, err := p.Redeem(context.Background(), "forged-state", state, code, "http://rp.example.com/cb"); err == nil {
		t.Fatal("redeem with a forged state parameter succeeded")
	}
	// The genuine pair still works — and consumes the flow.
	if _, err := p.Redeem(context.Background(), state, login.State, code, "http://rp.example.com/cb"); err != nil {
		t.Fatalf("genuine redeem failed: %v", err)
	}
	// Replay: the same state+cookie is dead now (single-use).
	if _, err := p.Redeem(context.Background(), state, login.State, code, "http://rp.example.com/cb"); err == nil {
		t.Fatal("state replay succeeded — flows must be single-use")
	}
}

// TestOIDCStateExpiry: past the request TTL the state is dead even
// though nothing was consumed (the authorize round-trip budget).
func TestOIDCStateExpiry(t *testing.T) {
	old := Now
	defer func() { Now = old }()
	base := time.Now().UTC()
	Now = func() time.Time { return base }
	st := newStubIssuer(t)
	p := NewOIDCProvider(OIDCConfig{
		IssuerURL: st.issuer, ClientID: "testorama",
		HTTPClient: st.srv.Client(), RequestTTL: time.Minute,
	})
	login, _ := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	// Time passes beyond the TTL.
	Now = func() time.Time { return base.Add(2 * time.Minute) }
	if _, err := p.Redeem(context.Background(), login.State, login.State, "any-code", "http://rp.example.com/cb"); err == nil {
		t.Fatal("expired state redeemed")
	}
}

// TestOIDCDiscoveryPoisoning: a discovery document naming a foreign
// issuer refuses the flow — no authorize redirect is built at all (the
// error comes from StartLogin, before any browser round-trip).
func TestOIDCDiscoveryPoisoning(t *testing.T) {
	st := newStubIssuer(t)
	p := newTestProvider(st)
	st.poison.Store(true)
	_, err := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	if err == nil || !strings.Contains(err.Error(), "issuer mismatch") {
		t.Fatalf("poisoned discovery = %v, want the issuer-mismatch refusal", err)
	}
	// And the cached good document survives a later poisoning flip
	// within the TTL (a transient hostile flip mid-flight cannot tear
	// down an already-validated issuer view).
	st.poison.Store(false)
	if _, err := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1"); err != nil {
		t.Fatalf("clean issuer refused after a poison flip: %v", err)
	}
	st.poison.Store(true)
	if _, err := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1"); err != nil {
		t.Fatalf("cached discovery was not reused within TTL: %v", err)
	}
}

// TestOIDCUserInfoStrictness (fix round finding 2): an explicit false
// ALWAYS refuses; a MISSING claim refuses by default and is accepted
// only when the deployment opted in (AllowMissingEmailVerified) — a
// self-registering issuer omitting the claim must never mint an
// account mapping.
func TestOIDCUserInfoStrictness(t *testing.T) {
	mk := func(srv *httptest.Server, allowMissing bool) *OIDCProvider {
		return NewOIDCProvider(OIDCConfig{
			IssuerURL: "https://sso.example.com", ClientID: "testorama",
			HTTPClient: srv.Client(), Timeout: 5 * time.Second,
			AllowMissingEmailVerified: allowMissing,
		})
	}
	for _, tc := range []struct {
		name         string
		claims       map[string]any
		allowMissing bool
		wantOK       bool
	}{
		{"explicit false refused", map[string]any{"sub": "s", "email": "a@x.io", "email_verified": false}, false, false},
		{"explicit false refused even with the knob", map[string]any{"sub": "s", "email": "a@x.io", "email_verified": false}, true, false},
		{"absent refused by default", map[string]any{"sub": "s", "email": "a@x.io"}, false, false},
		{"absent accepted with the opt-in", map[string]any{"sub": "s", "email": "a@x.io"}, true, true},
		{"true accepted", map[string]any{"sub": "s", "email": "a@x.io", "email_verified": true}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(tc.claims)
			}))
			defer srv.Close()
			p := mk(srv, tc.allowMissing)
			id, uerr := p.userinfo(context.Background(), srv.URL, "tok")
			if tc.wantOK && (uerr != nil || !id.EmailVerified) {
				t.Fatalf("want accept, got %v (%+v)", uerr, id)
			}
			if !tc.wantOK && uerr == nil && id.EmailVerified {
				t.Fatalf("unverified email accepted: %+v", id)
			}
		})
	}
}

// TestOIDCFlowBoundNext: StateNext returns the validated resume path
// only for the flow that owns it.
func TestOIDCFlowBoundNext(t *testing.T) {
	st := newStubIssuer(t)
	p := newTestProvider(st)
	login, _ := p.StartLogin(context.Background(), "http://rp.example.com/cb", "/dash", "127.0.0.1")
	if got := p.StateNext(login.State); got != "/dash" {
		t.Fatalf("StateNext = %q, want /dash", got)
	}
	if got := p.StateNext("unknown"); got != "" {
		t.Fatalf("StateNext(unknown) = %q, want empty", got)
	}
}

// TestOIDCPerIPFlowCap (fix round finding 6): at most 8 concurrent
// flows per client IP; a different IP is unaffected (the cap bounds
// per-IP backlog, not the store globally).
func TestOIDCPerIPFlowCap(t *testing.T) {
	st := newStubIssuer(t)
	p := newTestProvider(st)
	const cbURI = "http://rp.example.com/cb"
	for i := 0; i < oidcPerIPFlows; i++ {
		if _, err := p.StartLogin(context.Background(), cbURI, "", "10.0.0.1"); err != nil {
			t.Fatalf("flow %d from one IP refused: %v", i, err)
		}
	}
	if _, err := p.StartLogin(context.Background(), cbURI, "", "10.0.0.1"); !errors.Is(err, ErrOIDCBusy) {
		t.Fatalf("flow %d from one IP = %v, want ErrOIDCBusy", oidcPerIPFlows+1, err)
	}
	if _, err := p.StartLogin(context.Background(), cbURI, "", "10.0.0.2"); err != nil {
		t.Fatalf("a different IP was refused by the per-IP cap: %v", err)
	}
}

// TestOIDCRedirectPolicy (fix round finding 5): the outbound redirect
// law — same host, no scheme downgrade, bounded hops — pinned directly,
// plus the wire behavior: a token endpoint that redirects cross-host
// fails the exchange instead of carrying the code_verifier there.
func TestOIDCRedirectPolicy(t *testing.T) {
	mkReq := func(raw string) *http.Request {
		r, _ := http.NewRequest(http.MethodPost, raw, nil)
		return r
	}
	mkVia := func(raw string) []*http.Request { return []*http.Request{mkReq(raw)} }

	// Same host, same scheme: allowed.
	if err := oidcRedirectPolicy(mkReq("https://sso.example.com/token2"), mkVia("https://sso.example.com/token")); err != nil {
		t.Fatalf("same-host redirect refused: %v", err)
	}
	// Cross-host: refused.
	if err := oidcRedirectPolicy(mkReq("https://evil.example.com/token"), mkVia("https://sso.example.com/token")); err == nil {
		t.Fatal("cross-host redirect allowed")
	}
	// https → http downgrade (same host): refused.
	if err := oidcRedirectPolicy(mkReq("http://sso.example.com/token"), mkVia("https://sso.example.com/token")); err == nil {
		t.Fatal("scheme downgrade allowed")
	}
	// http → http (the loopback-issuer world): allowed.
	if err := oidcRedirectPolicy(mkReq("http://127.0.0.1:9/token2"), mkVia("http://127.0.0.1:9/token")); err != nil {
		t.Fatalf("plain-http same-host redirect refused: %v", err)
	}
	// Hop bound: the 4th redirect refuses.
	via := mkVia("https://sso.example.com/a")
	via = append(via, mkReq("https://sso.example.com/b"), mkReq("https://sso.example.com/c"))
	if err := oidcRedirectPolicy(mkReq("https://sso.example.com/d"), via); err == nil {
		t.Fatal("unbounded redirect chain allowed")
	}

	// Wire level: a token endpoint that 302s to another host must fail
	// the exchange (the verifier never crosses origins).
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.PostForm.Get("code_verifier") != "" {
			t.Error("the code_verifier crossed origins to the redirect target")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"leaked"}`))
	}))
	defer sink.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, ".well-known"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{
				"issuer":                 "http://" + r.Host,
				"authorization_endpoint": "http://" + r.Host + "/authorize",
				"token_endpoint":         "http://" + r.Host + "/token",
				"userinfo_endpoint":      "http://" + r.Host + "/userinfo",
			})
		case r.URL.Path == "/token":
			http.Redirect(w, r, sink.URL+"/token", http.StatusFound) // cross-host!
		default:
			http.Error(w, "unused", http.StatusNotFound)
		}
	}))
	defer src.Close()
	p := NewOIDCProvider(OIDCConfig{
		IssuerURL: src.URL, ClientID: "testorama",
		HTTPClient: src.Client(), Timeout: 5 * time.Second,
	})
	if _, err := p.exchange(context.Background(), src.URL+"/token", "some-code", "http://rp/cb", "the-verifier-value"); err == nil {
		t.Fatal("cross-host token-endpoint redirect was followed — the exchange must refuse")
	}
}
