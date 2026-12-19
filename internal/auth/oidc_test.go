// oidc_test.go — the OIDC RP's security core, unit-pinned: PKCE S256
// correctness (RFC 7636 test vector), discovery issuer validation (the
// poisoning guard), the state store's single-use/binding laws over the
// DATABASE (openspec add-oidc-state-store: the pins P4–P7, P9, P11 of
// its design §4), and the authorize URL's wire shape (the verifier NEVER
// appears on it). The store's own pins live in oidc_state_test.go.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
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
// authorize (records the challenge AND the redirect_uri, mints a code) +
// token (enforces PKCE S256 against the recorded challenge and the OAuth
// law that the token request's redirect_uri equals the authorize
// request's) + userinfo. poison flips the discovery doc's issuer claim
// (the poisoning knob); rejectCode forces the token endpoint to refuse a
// specific code; tokenCalls counts the token endpoint's requests (P6:
// the issuer refusal precedes any issuer call).
type stubIssuer struct {
	srv        *httptest.Server
	issuer     string
	poison     atomic.Bool
	rejectCode atomic.Value // string
	tokenCalls atomic.Int32

	mu           sync.Mutex // guards below
	challenges   map[string]string
	redirectURIs map[string]string // code -> the authorize request's redirect_uri
	codes        map[string]string // access token -> sub key
}

func newStubIssuer(t *testing.T) *stubIssuer {
	t.Helper()
	st := &stubIssuer{challenges: map[string]string{}, redirectURIs: map[string]string{}, codes: map[string]string{}}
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
		st.mu.Lock()
		st.challenges[code] = challenge
		st.redirectURIs[code] = q.Get("redirect_uri")
		st.mu.Unlock()
		q2 := url.Values{"code": {code}, "state": {q.Get("state")}}
		http.Redirect(w, r, q.Get("redirect_uri")+"?"+q2.Encode(), http.StatusFound) //nolint:gosec // G710: the fake IdP's authorize redirect: redirect_uri is the callback of the test's own client (the provider the test registered), the code and state the fake minted itself; the test's own server (fix-lint-gosec, R-LG-8)
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		st.tokenCalls.Add(1)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", 400)
			return
		}
		code := r.PostForm.Get("code")
		verifier := r.PostForm.Get("code_verifier")
		var want, redirectURI string
		st.mu.Lock()
		want = st.challenges[code]
		redirectURI = st.redirectURIs[code]
		st.mu.Unlock()
		if rc, ok := st.rejectCode.Load().(string); ok && rc == code {
			want = "" // forced failure: the stored challenge vanishes
		}
		// The OAuth law (RFC 6749 §4.1.3): the token request's
		// redirect_uri equals the authorize request's.
		if want == "" || pkceChallenge(verifier) != want || r.PostForm.Get("redirect_uri") != redirectURI {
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

// newTestProvider builds the RP over a state store on a fresh migrated
// SQLite database (testDB), the test pepper.
func newTestProvider(t *testing.T, st *stubIssuer) (*OIDCProvider, *db.DB) {
	t.Helper()
	d := testDB(t)
	return NewOIDCProvider(OIDCConfig{
		IssuerURL: st.issuer, ClientID: "testorama",
		HTTPClient: st.srv.Client(), Timeout: 5 * time.Second,
	}, NewOIDCStateStore(d, []byte("test-pepper"))), d
}

// noFollow is a client that reports redirects instead of following them
// (the flow tests drive each hop by hand, asserting every Location).
func noFollow() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

// authorizeHop drives the stub's authorize and answers the callback URL
// (the code and the state the stub round-tripped).
func authorizeHop(t *testing.T, st *stubIssuer, login OIDCLogin) *url.URL {
	t.Helper()
	resp, err := noFollow().Get(login.AuthorizeURL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
	cb, _ := url.Parse(resp.Header.Get("Location"))
	return cb
}

// TestOIDCPKCERoundTrip: the happy path — discovery validates, the
// authorize URL carries the S256 challenge but NEVER the verifier, and
// the redemption presents the server-stored verifier (the stub enforces
// the pair; success proves the verifier matched the challenge) and the
// flow's own redirect URI (the stub enforces the OAuth law).
func TestOIDCPKCERoundTrip(t *testing.T) {
	st := newStubIssuer(t)
	p, d := newTestProvider(t, st)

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
	if n := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states`); n != 1 {
		t.Fatalf("rows after the start = %d, want 1 (the flow is a database row)", n)
	}

	cb := authorizeHop(t, st, login)
	ident, rerr := p.Redeem(context.Background(), cb.Query().Get("state"), login.State, cb.Query().Get("code"))
	if rerr != nil {
		t.Fatalf("redeem: %v", rerr)
	}
	if ident.Email != "alice@example.com" || !ident.EmailVerified || ident.Sub == "" {
		t.Fatalf("identity = %+v", ident)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states`); n != 0 {
		t.Fatalf("rows after the callback = %d, want 0 (the delete IS the claim)", n)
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
	p, _ := newTestProvider(t, st)

	login, _ := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	cb := authorizeHop(t, st, login)
	code := cb.Query().Get("code")

	// The stub forgets the challenge (simulating that whatever verifier
	// the attacker presents cannot match the genuine one).
	st.rejectCode.Store(code)
	_, rerr := p.Redeem(context.Background(), cb.Query().Get("state"), login.State, code)
	if rerr == nil || !strings.Contains(rerr.Error(), ErrOIDCExchange.Error()) {
		t.Fatalf("redeem with a stale/foreign verifier = %v, want ErrOIDCExchange", rerr)
	}
}

// TestOIDCStateBinding: redemption requires parameter == cookie == a
// live store entry; anything else is ErrOIDCState (fixation, replay,
// foreign browser), and a consumed state never redeems twice.
func TestOIDCStateBinding(t *testing.T) {
	st := newStubIssuer(t)
	p, _ := newTestProvider(t, st)

	login, _ := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	cb := authorizeHop(t, st, login)
	state, code := cb.Query().Get("state"), cb.Query().Get("code")
	if state != login.State {
		t.Fatalf("issuer round-tripped state %q, want the minted %q", state, login.State)
	}

	// Foreign cookie (fixation): the state param names ANOTHER flow.
	other, _ := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	if _, err := p.Redeem(context.Background(), state, other.State, code); err == nil {
		t.Fatal("redeem with a mismatched cookie succeeded — state fixation is possible")
	}
	// Missing cookie.
	if _, err := p.Redeem(context.Background(), state, "", code); err == nil {
		t.Fatal("redeem without the cookie succeeded")
	}
	// Unknown state.
	if _, err := p.Redeem(context.Background(), "forged-state", state, code); err == nil {
		t.Fatal("redeem with a forged state parameter succeeded")
	}
	// The genuine pair still works — and consumes the flow.
	if _, err := p.Redeem(context.Background(), state, login.State, code); err != nil {
		t.Fatalf("genuine redeem failed: %v", err)
	}
	// Replay: the same state+cookie is dead now (single-use).
	if _, err := p.Redeem(context.Background(), state, login.State, code); err == nil {
		t.Fatal("state replay succeeded — flows must be single-use")
	}
}

// TestOIDCStateExpiry (P5): past the request TTL the state is dead even
// though nothing was consumed, and its row is removed — the authorize
// round-trip budget. The stub's token endpoint is never called.
func TestOIDCStateExpiry(t *testing.T) {
	old := Now
	defer func() { Now = old }()
	base := time.Now().UTC()
	Now = func() time.Time { return base }
	st := newStubIssuer(t)
	d := testDB(t)
	p := NewOIDCProvider(OIDCConfig{
		IssuerURL: st.issuer, ClientID: "testorama",
		HTTPClient: st.srv.Client(), RequestTTL: time.Minute,
	}, NewOIDCStateStore(d, []byte("test-pepper")))
	login, err := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	// Time passes beyond the TTL.
	Now = func() time.Time { return base.Add(2 * time.Minute) }
	_, err = p.Redeem(context.Background(), login.State, login.State, "any-code")
	if err == nil || !errors.Is(err, ErrOIDCState) {
		t.Fatalf("expired state redeemed: %v, want ErrOIDCState", err)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states`); n != 0 {
		t.Fatalf("the expired row survived its refusal: %d rows", n)
	}
	if st.tokenCalls.Load() != 0 {
		t.Fatal("an expired flow reached the issuer's token endpoint")
	}
}

// TestOIDCStateForeignIssuer (P6): a row minted under another issuer —
// the operator changed the issuer between the start and the callback —
// is refused BEFORE any call to the issuer (the verifier never leaves
// for a foreign token endpoint) and removed.
func TestOIDCStateForeignIssuer(t *testing.T) {
	st := newStubIssuer(t)
	p, d := newTestProvider(t, st)
	store := NewOIDCStateStore(d, []byte("test-pepper"))
	// The row another issuer's start would have written.
	if _, _, err := store.Put(context.Background(), OIDCFlowRecord{
		StateHash: OIDCStateDigest("state-from-issuer-x"), Issuer: "https://other-issuer.example.com",
		RedirectURI: "http://rp.example.com/cb", Verifier: "verifier-of-x", NextPath: "", ClientIP: "127.0.0.1",
		CreatedAt: Now().UnixMilli(), ExpiresAt: Now().Add(time.Minute).UnixMilli(),
	}, oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	_, err := p.Redeem(context.Background(), "state-from-issuer-x", "state-from-issuer-x", "any-code")
	if err == nil || !errors.Is(err, ErrOIDCState) {
		t.Fatalf("a foreign-issuer state redeemed: %v, want ErrOIDCState", err)
	}
	if st.tokenCalls.Load() != 0 {
		t.Fatal("the foreign-issuer flow reached the token endpoint — the verifier left for it")
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states`); n != 0 {
		t.Fatalf("the foreign-issuer row survived: %d rows", n)
	}
}

// TestOIDCRedeemPresentsStoredRedirectURI (P7): the token exchange
// presents the redirect URI STORED with the flow — the one the authorize
// request carried — never one rebuilt at the callback. The stub enforces
// the OAuth law (equality with the authorize request's); Redeem takes no
// URI parameter, so the exchange can only present the row's.
func TestOIDCRedeemPresentsStoredRedirectURI(t *testing.T) {
	st := newStubIssuer(t)
	p, _ := newTestProvider(t, st)
	login, err := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	cb := authorizeHop(t, st, login)
	// A callback that "arrives under another host": nothing in Redeem
	// lets the exchange learn that host; the stored URI is presented and
	// the stub (which requires equality with the authorize request's)
	// accepts.
	if _, err := p.Redeem(context.Background(), cb.Query().Get("state"), login.State, cb.Query().Get("code")); err != nil {
		t.Fatalf("redeem with the stored redirect URI failed: %v", err)
	}
}

// TestOIDCRedirectURIBound (P9's column bound): a redirect URI past
// OIDCMaxRedirectURIBytes refuses the start before anything is written.
func TestOIDCRedirectURIBound(t *testing.T) {
	st := newStubIssuer(t)
	p, d := newTestProvider(t, st)
	long := "http://rp.example.com/" + strings.Repeat("a", OIDCMaxRedirectURIBytes)
	_, err := p.StartLogin(context.Background(), long, "", "127.0.0.1")
	if err == nil || !errors.Is(err, ErrOIDCRedirectURI) {
		t.Fatalf("a %d-byte redirect URI = %v, want ErrOIDCRedirectURI", len(long), err)
	}
	if n := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states`); n != 0 {
		t.Fatalf("the refused start wrote a row: %d", n)
	}
	// At the bound: accepted (the column is at most the bound).
	at := "http://rp.example.com/" + strings.Repeat("a", OIDCMaxRedirectURIBytes-len("http://rp.example.com/"))
	if _, err := p.StartLogin(context.Background(), at, "", "127.0.0.1"); err != nil {
		t.Fatalf("a redirect URI at the bound refused: %v", err)
	}
}

// TestOIDCProviderWithoutStore (P11): a provider built with no store
// refuses both state calls with ErrOIDCStore — nothing is minted in
// memory — while Discovery still answers (the store-free unit seams).
func TestOIDCProviderWithoutStore(t *testing.T) {
	st := newStubIssuer(t)
	p := NewOIDCProvider(OIDCConfig{
		IssuerURL: st.issuer, ClientID: "testorama",
		HTTPClient: st.srv.Client(), Timeout: 5 * time.Second,
	}, nil)
	if _, err := p.Discovery(context.Background()); err != nil {
		t.Fatalf("Discovery needs no store: %v", err)
	}
	if _, err := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1"); !errors.Is(err, ErrOIDCStore) {
		t.Fatalf("StartLogin without a store = %v, want ErrOIDCStore (no memory fallback)", err)
	}
	if _, err := p.Redeem(context.Background(), "s", "s", "c"); !errors.Is(err, ErrOIDCStore) {
		t.Fatalf("Redeem without a store = %v, want ErrOIDCStore", err)
	}
}

// TestOIDCStoreFailureClass (P16): a store over a closed database — the
// start answers ErrOIDCStore, never one of the flow's refusals.
func TestOIDCStoreFailureClass(t *testing.T) {
	st := newStubIssuer(t)
	d := testDB(t)
	p := NewOIDCProvider(OIDCConfig{
		IssuerURL: st.issuer, ClientID: "testorama",
		HTTPClient: st.srv.Client(), Timeout: 5 * time.Second,
	}, NewOIDCStateStore(d, []byte("test-pepper")))
	_ = d.Close() // a read-side pool close the test owns: no reader for its error (fix-lint-gosec, R-LG-2)
	_, err := p.StartLogin(context.Background(), "http://rp.example.com/cb", "", "127.0.0.1")
	if !errors.Is(err, ErrOIDCStore) {
		t.Fatalf("a closed store = %v, want ErrOIDCStore", err)
	}
	for _, refusal := range []error{ErrOIDCState, ErrOIDCBusy, ErrOIDCDiscovery, ErrOIDCExchange} {
		if errors.Is(err, refusal) {
			t.Fatalf("the store failure was wrapped as the flow refusal %v", refusal)
		}
	}
}

// TestOIDCDiscoveryPoisoning: a discovery document naming a foreign
// issuer refuses the flow — no authorize redirect is built at all (the
// error comes from StartLogin, before any browser round-trip).
func TestOIDCDiscoveryPoisoning(t *testing.T) {
	st := newStubIssuer(t)
	p, _ := newTestProvider(t, st)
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
		}, nil)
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

// TestOIDCFlowBoundNext: the consumed row's next path rides Redeem's
// answer (the one read); an unknown state answers nothing.
func TestOIDCFlowBoundNext(t *testing.T) {
	st := newStubIssuer(t)
	p, _ := newTestProvider(t, st)
	login, _ := p.StartLogin(context.Background(), "http://rp.example.com/cb", "/dash", "127.0.0.1")
	cb := authorizeHop(t, st, login)
	ident, err := p.Redeem(context.Background(), cb.Query().Get("state"), login.State, cb.Query().Get("code"))
	if err != nil {
		t.Fatal(err)
	}
	if ident.Next != "/dash" {
		t.Fatalf("the redeemed flow's next = %q, want /dash", ident.Next)
	}
	if _, err := p.Redeem(context.Background(), "unknown", "unknown", "c"); err == nil {
		t.Fatal("an unknown state redeemed")
	}
}

// TestOIDCPerIPFlowCap (fix round finding 6): at most 8 concurrent
// flows per client IP; a different IP is unaffected (the cap bounds
// per-IP backlog, not the store globally). Counted on the table.
func TestOIDCPerIPFlowCap(t *testing.T) {
	st := newStubIssuer(t)
	p, _ := newTestProvider(t, st)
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

// TestOIDCCapsAcrossReplicas (P4): two providers over ONE database — two
// replicas — share the per-IP cap: eight live flows from one IP spread
// over them, and the ninth, on EITHER, is refused; another IP passes.
// The SQLite leg: two concurrent starts from one IP at the cap's edge
// cannot overshoot (the counts sit inside the start's one write).
func TestOIDCCapsAcrossReplicas(t *testing.T) {
	st := newStubIssuer(t)
	d := testDB(t)
	pepper := []byte("test-pepper")
	a := NewOIDCProvider(OIDCConfig{IssuerURL: st.issuer, ClientID: "testorama", HTTPClient: st.srv.Client(), Timeout: 5 * time.Second}, NewOIDCStateStore(d, pepper))
	b := NewOIDCProvider(OIDCConfig{IssuerURL: st.issuer, ClientID: "testorama", HTTPClient: st.srv.Client(), Timeout: 5 * time.Second}, NewOIDCStateStore(d, pepper))
	const cbURI = "http://rp.example.com/cb"
	ctx := context.Background()
	// Seven live flows from one IP, alternating replicas.
	for i := 0; i < oidcPerIPFlows-1; i++ {
		p := a
		if i%2 == 1 {
			p = b
		}
		if _, err := p.StartLogin(ctx, cbURI, "", "10.0.0.9"); err != nil {
			t.Fatalf("flow %d refused: %v", i, err)
		}
	}
	// Two concurrent starts from that IP, one on each replica: exactly
	// one wins the eighth slot.
	var wg sync.WaitGroup
	var okCount atomic.Int32
	errs := make([]error, 2)
	for i, p := range []*OIDCProvider{a, b} {
		wg.Add(1)
		go func(i int, p *OIDCProvider) {
			defer wg.Done()
			_, err := p.StartLogin(ctx, cbURI, "", "10.0.0.9")
			errs[i] = err
			if err == nil {
				okCount.Add(1)
			}
		}(i, p)
	}
	wg.Wait()
	if okCount.Load() != 1 {
		t.Fatalf("concurrent starts at the cap's edge: %d won, want exactly 1 (errs %v)", okCount.Load(), errs)
	}
	// The ninth, on either replica, is refused with today's text.
	for _, p := range []*OIDCProvider{a, b} {
		_, err := p.StartLogin(ctx, cbURI, "", "10.0.0.9")
		if !errors.Is(err, ErrOIDCBusy) || !strings.Contains(err.Error(), "concurrent sign-ins from this client") {
			t.Fatalf("the ninth flow from one IP = %v, want ErrOIDCBusy with the per-IP text", err)
		}
	}
	if _, err := b.StartLogin(ctx, cbURI, "", "10.0.0.10"); err != nil {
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
	}, nil)
	if _, err := p.exchange(context.Background(), src.URL+"/token", "some-code", "http://rp/cb", "the-verifier-value"); err == nil {
		t.Fatal("cross-host token-endpoint redirect was followed — the exchange must refuse")
	}
}
