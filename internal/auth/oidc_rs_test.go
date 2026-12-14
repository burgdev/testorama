package auth

// oidc_rs_test.go — the adversarial unit battery for the OIDC
// resource-server lane (add-mcp-remote slice 2). Every issuer
// interaction goes through a local httptest stub — never real network.
// The battery mirrors the SECURITY LAW in the dispatch: forged
// signatures, wrong audience, expiry with the leeway boundary pinned,
// alg=none and HMAC refusals, kid-not-found, JWKS rotation mid-session,
// a lying discovery document, introspection fallback semantics, the
// never-cross law for Testorama-shaped tokens, and the identity mapping
// laws (binding precedence, verified-email bootstrap, disabled users).
import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// --- the stub issuer ---------------------------------------------------------

type rsKeyRec struct {
	kid    string
	alg    string
	rsa    *rsa.PrivateKey
	ec     *ecdsa.PrivateKey
	ed     ed25519.PrivateKey
	keyOps []string // published as key_ops when non-nil (M7)
}

// rsStub is a local OIDC issuer: discovery + JWKS + introspection, with
// counters for the never-cross laws and knobs for the adversarial cases
// (a lying issuer, rotation, canned introspection verdicts).
type rsStub struct {
	ts *httptest.Server

	mu             sync.Mutex
	keys           []rsKeyRec
	lieIssuer      string // non-empty: discovery names THIS issuer (poisoning)
	introspect     map[string]map[string]any
	noIntrospectEp bool
	jwksFetches    int
	discFetches    int
	introCalls     []string // every token value POSTed to introspection
	// Failure/override knobs (review-round minors): the endpoints
	// answer 500 when the fail flag is set; overrideJWKS replaces the
	// discovery document's jwks_uri (M10's http-endpoint law).
	discFail     bool
	jwksFail     bool
	introFail    bool
	overrideJWKS string
}

func newRSStub(t *testing.T, keys ...rsKeyRec) *rsStub {
	t.Helper()
	st := &rsStub{keys: keys, introspect: map[string]map[string]any{}}
	st.ts = httptest.NewServer(rsStubMux(st))
	t.Cleanup(st.ts.Close)
	return st
}

// newRSTLSStub serves the same issuer over TLS (M10: an https issuer
// naming weaker endpoints must refuse).
func newRSTLSStub(t *testing.T, keys ...rsKeyRec) *rsStub {
	t.Helper()
	st := &rsStub{keys: keys, introspect: map[string]map[string]any{}}
	st.ts = httptest.NewTLSServer(rsStubMux(st))
	t.Cleanup(st.ts.Close)
	return st
}

func rsStubMux(st *rsStub) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		st.discFetches++
		lie := st.lieIssuer
		discFail := st.discFail
		overrideJWKS := st.overrideJWKS
		st.mu.Unlock()
		if discFail {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		issuer := st.tsURL()
		if lie != "" {
			issuer = lie
		}
		jwks := st.tsURL() + "/jwks"
		if overrideJWKS != "" {
			jwks = overrideJWKS
		}
		w.Header().Set("Content-Type", "application/json")
		intro := st.tsURL() + "/introspect"
		if st.noIntrospectEp {
			intro = ""
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                 issuer,
			"jwks_uri":               jwks,
			"introspection_endpoint": intro,
			"authorization_endpoint": st.tsURL() + "/authorize",
			"token_endpoint":         st.tsURL() + "/token",
		})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		st.jwksFetches++
		jwksFail := st.jwksFail
		keys := append([]rsKeyRec(nil), st.keys...)
		st.mu.Unlock()
		if jwksFail {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		var ks []map[string]any
		for _, k := range keys {
			switch {
			case k.rsa != nil:
				m := map[string]any{
					"kty": "RSA", "kid": k.kid, "use": "sig",
					"n": base64.RawURLEncoding.EncodeToString(k.rsa.N.Bytes()),
					"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(k.rsa.E)).Bytes()),
				}
				if k.alg != "" {
					m["alg"] = k.alg
				}
				if k.keyOps != nil {
					m["key_ops"] = k.keyOps
				}
				ks = append(ks, m)
			case k.ec != nil:
				size := (k.ec.Curve.Params().BitSize + 7) / 8
				// Uncompressed point via PublicKey.Bytes (SA1019: never
				// touch the deprecated .X/.Y fields).
				pt, err := k.ec.PublicKey.Bytes()
				if err != nil {
					// Unreachable for generated keys; the stub refuses loudly.
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				xb, yb := pt[1:1+size], pt[1+size:]
				m := map[string]any{
					"kty": "EC", "kid": k.kid, "use": "sig",
					"crv": ecCrvName(k.ec.Curve),
					"x":   base64.RawURLEncoding.EncodeToString(xb),
					"y":   base64.RawURLEncoding.EncodeToString(yb),
				}
				if k.alg != "" {
					m["alg"] = k.alg
				}
				if k.keyOps != nil {
					m["key_ops"] = k.keyOps
				}
				ks = append(ks, m)
			case k.ed != nil:
				pub := k.ed.Public().(ed25519.PublicKey)
				m := map[string]any{
					"kty": "OKP", "kid": k.kid, "use": "sig",
					"crv": "Ed25519", "x": base64.RawURLEncoding.EncodeToString(pub),
				}
				if k.alg != "" {
					m["alg"] = k.alg
				}
				if k.keyOps != nil {
					m["key_ops"] = k.keyOps
				}
				ks = append(ks, m)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": ks})
	})
	mux.HandleFunc("POST /introspect", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		token := r.PostForm.Get("token")
		st.mu.Lock()
		st.introCalls = append(st.introCalls, token)
		introFail := st.introFail
		resp, ok := st.introspect[token]
		clientID := r.PostForm.Get("client_id")
		st.mu.Unlock()
		if clientID == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if introFail {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if !ok {
			_ = json.NewEncoder(w).Encode(map[string]any{"active": false})
			return
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	return mux
}

func (st *rsStub) tsURL() string {
	if st.ts == nil {
		return "http://stub.invalid"
	}
	return st.ts.URL
}

func ecCrvName(c elliptic.Curve) string {
	switch c {
	case elliptic.P256():
		return "P-256"
	case elliptic.P384():
		return "P-384"
	default:
		return "P-521"
	}
}

func pad(b []byte, size int) []byte {
	if len(b) >= size {
		return b
	}
	out := make([]byte, size)
	copy(out[size-len(b):], b)
	return out
}

// rsSign builds a compact JWS over the claims with the given key.
func rsSign(t *testing.T, alg string, key rsKeyRec, header map[string]any, claims map[string]any) string {
	t.Helper()
	h := map[string]any{"alg": alg, "kid": key.kid}
	for k, v := range header {
		h[k] = v
	}
	if h["kid"] == "" {
		delete(h, "kid")
	}
	hb, _ := json.Marshal(h)
	pb, _ := json.Marshal(claims)
	signingInput := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(pb)
	var sig []byte
	switch alg {
	case "none":
		return signingInput + "."
	case "RS256", "RS384", "RS512":
		hh := rsTestHash(alg)
		d := rsTestDigest(hh, []byte(signingInput))
		var err error
		sig, err = rsa.SignPKCS1v15(rand.Reader, key.rsa, hh, d)
		if err != nil {
			t.Fatal(err)
		}
	case "PS256", "PS384", "PS512":
		hh := rsTestHash(alg)
		d := rsTestDigest(hh, []byte(signingInput))
		var err error
		sig, err = rsa.SignPSS(rand.Reader, key.rsa, hh, d, &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash})
		if err != nil {
			t.Fatal(err)
		}
	case "ES256", "ES384", "ES512":
		hh := rsTestHash(alg)
		d := rsTestDigest(hh, []byte(signingInput))
		r, s, err := ecdsa.Sign(rand.Reader, key.ec, d)
		if err != nil {
			t.Fatal(err)
		}
		size := (key.ec.Curve.Params().BitSize + 7) / 8
		sig = append(pad(r.Bytes(), size), pad(s.Bytes(), size)...)
	case "HS256":
		mac := hmac.New(sha256.New, []byte("shared-secret-the-issuer-never-gave-us"))
		mac.Write([]byte(signingInput))
		sig = mac.Sum(nil)
	case "EdDSA":
		sig = ed25519.Sign(key.ed, []byte(signingInput))
	default:
		// Unknown/unsignable algs (RS128, ghosts): arbitrary bytes —
		// validation refuses at the ALG ALLOWLIST before any signature
		// is examined, so the signature content is irrelevant here.
		sig = make([]byte, 64)
		if _, err := rand.Read(sig); err != nil {
			t.Fatal(err)
		}
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func rsTestHash(alg string) crypto.Hash {
	switch alg {
	case "RS384", "PS384", "ES384":
		return crypto.SHA384
	case "RS512", "PS512", "ES512":
		return crypto.SHA512
	default:
		return crypto.SHA256
	}
}

func rsTestDigest(h crypto.Hash, b []byte) []byte {
	switch h {
	case crypto.SHA384:
		s := sha512.Sum384(b)
		return s[:]
	case crypto.SHA512:
		s := sha512.Sum512(b)
		return s[:]
	default:
		s := sha256.Sum256(b)
		return s[:]
	}
}

// rsEnv is one resource server + stub issuer + user store.
type rsEnv struct {
	stub  *rsStub
	rs    *OIDCResourceServer
	users *UserStore
	ctx   context.Context
}

func newRSEnv(t *testing.T, cfg OIDCRSConfig, keys ...rsKeyRec) *rsEnv {
	t.Helper()
	st := newRSStub(t, keys...)
	cfg.IssuerURL = st.tsURL()
	cfg.Audience = "testorama"
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = st.ts.Client()
	}
	users := NewUserStore(testDB(t))
	rs := NewOIDCResourceServer(cfg, users)
	return &rsEnv{stub: st, rs: rs, users: users, ctx: context.Background()}
}

func rsaKey(t *testing.T, kid string) rsKeyRec {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return rsKeyRec{kid: kid, alg: "RS256", rsa: k}
}

// rsUserWithBinding creates a user and pre-binds (issuer, sub) to it.
func rsUserWithBinding(t *testing.T, e *rsEnv, login, email, sub string) *UserRecord {
	t.Helper()
	u, err := e.users.CreateUser(e.ctx, NewUser{Org: model.DefaultOrgID, Login: login, Email: email})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.users.LinkOIDCIdentity(e.ctx, e.stub.tsURL(), sub, u.ID, email); err != nil {
		t.Fatal(err)
	}
	return u
}

func rsClaims(sub string, mut func(map[string]any)) map[string]any {
	c := map[string]any{
		"iss": "PLACEHOLDER", "sub": sub, "aud": "testorama",
		"exp":   Now().Add(10 * time.Minute).Unix(),
		"email": sub + "@example.com", "email_verified": true,
	}
	if mut != nil {
		mut(c)
	}
	return c
}

// --- the JWT validation matrix -------------------------------------------------

// TestRSJWTValidationMatrix: one table, the adversarial core. Positive
// rows resolve to the bound user's principal; every refusal row answers
// nil AND leaves the identity mapping untouched.
func TestRSJWTValidationMatrix(t *testing.T) {
	victim := rsaKey(t, "victim-kid")
	attacker := rsaKey(t, "attacker-kid") // never published in JWKS
	ecKey := rsKeyRec{kid: "ec-kid", alg: "ES256", ec: mustEC(t)}
	type row struct {
		name   string
		token  func(base map[string]any) string
		wantOK bool
	}
	// Time-relative claims are minted with Now() AT ROW EXECUTION —
	// never a now captured at test start: under a loaded machine this
	// matrix can run for minutes, and a stale now would push the
	// within-leeway row across the 60s boundary (a load artifact, not
	// a validation verdict).
	rows := []row{
		{"valid RS256", func(c map[string]any) string {
			return rsSign(t, "RS256", victim, nil, c)
		}, true},
		{"forged signature (attacker key, victim kid)", func(c map[string]any) string {
			return rsSign(t, "RS256", attacker, nil, c)
		}, false},
		{"wrong issuer claim", func(c map[string]any) string {
			c["iss"] = "https://evil.example.com"
			return rsSign(t, "RS256", victim, nil, c)
		}, false},
		{"wrong audience (string)", func(c map[string]any) string {
			c["aud"] = "somebody-else"
			return rsSign(t, "RS256", victim, nil, c)
		}, false},
		{"wrong audience (array)", func(c map[string]any) string {
			c["aud"] = []string{"other", "third"}
			return rsSign(t, "RS256", victim, nil, c)
		}, false},
		{"audience array CONTAINING ours", func(c map[string]any) string {
			c["aud"] = []string{"other", "testorama"}
			return rsSign(t, "RS256", victim, nil, c)
		}, true},
		{"missing aud", func(c map[string]any) string {
			delete(c, "aud")
			return rsSign(t, "RS256", victim, nil, c)
		}, false},
		{"missing sub", func(c map[string]any) string {
			delete(c, "sub")
			return rsSign(t, "RS256", victim, nil, c)
		}, false},
		{"missing exp", func(c map[string]any) string {
			delete(c, "exp")
			return rsSign(t, "RS256", victim, nil, c)
		}, false},
		{"expired beyond leeway (90s)", func(c map[string]any) string {
			c["exp"] = Now().Add(-90 * time.Second).Unix()
			return rsSign(t, "RS256", victim, nil, c)
		}, false},
		{"expired within leeway (30s)", func(c map[string]any) string {
			c["exp"] = Now().Add(-30 * time.Second).Unix()
			return rsSign(t, "RS256", victim, nil, c)
		}, true},
		{"nbf in the future beyond leeway", func(c map[string]any) string {
			c["nbf"] = Now().Add(5 * time.Minute).Unix()
			return rsSign(t, "RS256", victim, nil, c)
		}, false},
		{"nbf just past (within leeway)", func(c map[string]any) string {
			c["nbf"] = Now().Add(-time.Second).Unix()
			return rsSign(t, "RS256", victim, nil, c)
		}, true},
		{"alg=none", func(c map[string]any) string {
			return rsSign(t, "none", victim, nil, c)
		}, false},
		{"alg=HS256 (HMAC refused)", func(c map[string]any) string {
			return rsSign(t, "HS256", victim, nil, c)
		}, false},
		{"unknown alg", func(c map[string]any) string {
			return rsSign(t, "RS128", victim, nil, c)
		}, false},
		{"no kid", func(c map[string]any) string {
			return rsSign(t, "RS256", victim, map[string]any{"kid": ""}, c)
		}, false},
		{"crit extension", func(c map[string]any) string {
			return rsSign(t, "RS256", victim, map[string]any{"crit": []string{"nocache"}}, c)
		}, false},
		{"kty confusion (EC kid for RS256 alg)", func(c map[string]any) string {
			// Header says RS256, kid selects the EC key: whatever signature
			// bytes an attacker produces, verification refuses at the
			// key-family check before any RSA math runs — so the test
			// carries RSA-2048-sized arbitrary bytes.
			hb, _ := json.Marshal(map[string]any{"alg": "RS256", "kid": "ec-kid"})
			pb, _ := json.Marshal(c)
			sig := make([]byte, 256)
			if _, err := rand.Read(sig); err != nil {
				t.Fatal(err)
			}
			return base64.RawURLEncoding.EncodeToString(hb) + "." +
				base64.RawURLEncoding.EncodeToString(pb) + "." +
				base64.RawURLEncoding.EncodeToString(sig)
		}, false},
		{"kid not in JWKS", func(c map[string]any) string {
			return rsSign(t, "RS256", attacker, map[string]any{"kid": "ghost-kid"}, c)
		}, false},
		{"payload not JSON", func(c map[string]any) string {
			hb, _ := json.Marshal(map[string]any{"alg": "RS256", "kid": "victim-kid"})
			return base64.RawURLEncoding.EncodeToString(hb) + ".bm90LWpzb24." + "AAAA"
		}, false},
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			e := newRSEnv(t, OIDCRSConfig{}, victim, ecKey)
			u := rsUserWithBinding(t, e, "alice", "alice@example.com", "sub-alice")
			c := rsClaims("sub-alice", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
			token := r.token(c)
			p := e.rs.Authenticate(e.ctx, token)
			if r.wantOK {
				if p == nil {
					t.Fatalf("want the bound user's principal, got nil")
				}
				if p.Kind != KindUser || p.ID != u.ID || p.OrgID != model.DefaultOrgID {
					t.Fatalf("principal = %s/%s org %s, want user %s in the default org", p.Kind, p.ID, p.OrgID, u.ID)
				}
			} else if p != nil {
				t.Fatalf("want refusal, got principal %s/%s", p.Kind, p.ID)
			}
		})
	}
}

// TestRSAlgFamilies: the positive paths across every allowed family.
// Each RSA key is PUBLISHED with the alg it verifies (review M7: a
// JWK's published alg binds the key — RS256-published never verifies
// PS256), so PS256 gets its own key.
func TestRSAlgFamilies(t *testing.T) {
	rsaK := rsaKey(t, "rsa-256")
	rsaPS := rsaKey(t, "rsa-ps")
	rsaPS.alg = "PS256"
	ecKey := rsKeyRec{kid: "ec-kid", alg: "ES256", ec: mustEC(t)}
	edPub, edPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	edKey := rsKeyRec{kid: "ed-kid", alg: "EdDSA", ed: edPriv}
	// The Ed25519 stub entry needs the private key's public half for the
	// JWKS export; rec carries it via ed.Public below.
	_ = edPub
	e := newRSEnv(t, OIDCRSConfig{}, rsaK, rsaPS, ecKey, edKey)
	rsUserWithBinding(t, e, "fam", "fam@example.com", "sub-fam")
	for _, alg := range []string{"RS256", "PS256", "ES256", "EdDSA"} {
		t.Run(alg, func(t *testing.T) {
			var key rsKeyRec
			switch {
			case alg == "RS256":
				key = rsaK
			case alg == "PS256":
				key = rsaPS
			case strings.HasPrefix(alg, "ES"):
				key = ecKey
			default:
				key = edKey
			}
			c := rsClaims("sub-fam", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
			if p := e.rs.Authenticate(e.ctx, rsSign(t, alg, key, nil, c)); p == nil {
				t.Fatalf("%s token refused", alg)
			}
		})
	}
}

// TestRSDiscoveryPoisoning: a discovery document naming a foreign
// issuer refuses BEFORE any key material flows (no JWKS fetch).
func TestRSDiscoveryPoisoning(t *testing.T) {
	k := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{}, k)
	e.stub.mu.Lock()
	e.stub.lieIssuer = "https://evil.example.com"
	e.stub.mu.Unlock()
	c := rsClaims("sub-x", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p != nil {
		t.Fatal("a lying discovery document must refuse")
	}
	e.stub.mu.Lock()
	jwks := e.stub.jwksFetches
	e.stub.mu.Unlock()
	if jwks != 0 {
		t.Fatalf("JWKS fetched %d times after issuer mismatch — key material flowed", jwks)
	}
}

// TestRSJWKSRotationMidSession: the cache holds k1; the issuer rotates
// to k2; the k2 token's unknown kid forces ONE refresh and validates.
// A subsequent ghost kid within the refresh budget refuses WITHOUT
// another fetch (the 30s rate limit).
func TestRSJWKSRotationMidSession(t *testing.T) {
	k1 := rsaKey(t, "k1")
	k2 := rsaKey(t, "k2")
	e := newRSEnv(t, OIDCRSConfig{}, k1)
	rsUserWithBinding(t, e, "rot", "rot@example.com", "sub-rot")
	c := func() map[string]any {
		return rsClaims("sub-rot", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
	}
	// Prime the cache with k1.
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k1, nil, c())); p == nil {
		t.Fatal("k1 token refused before rotation")
	}
	// Rotate: only k2 is published now.
	e.stub.mu.Lock()
	e.stub.keys = []rsKeyRec{k2}
	e.stub.mu.Unlock()
	// The k2 token forces a refresh mid-cache-lifetime.
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k2, nil, c())); p == nil {
		t.Fatal("k2 token refused after rotation (forced refresh missing)")
	}
	e.stub.mu.Lock()
	fetches := e.stub.jwksFetches
	e.stub.mu.Unlock()
	if fetches != 2 {
		t.Fatalf("JWKS fetches = %d, want 2 (prime + forced refresh)", fetches)
	}
	// Ghost kid inside the refresh budget: refused, no third fetch.
	ghost := rsaKey(t, "ghost")
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", ghost, nil, c())); p != nil {
		t.Fatal("ghost kid must refuse")
	}
	e.stub.mu.Lock()
	fetches = e.stub.jwksFetches
	e.stub.mu.Unlock()
	if fetches != 2 {
		t.Fatalf("ghost kid triggered JWKS fetch #%d — the refresh budget is not enforced", fetches)
	}
}

// TestRSIntrospection: the opaque-token fallback.
func TestRSIntrospection(t *testing.T) {
	k := rsaKey(t, "k1") // published but unused — the introspection lane
	e := newRSEnv(t, OIDCRSConfig{ClientID: "testorama-mcp"}, k)
	u := rsUserWithBinding(t, e, "opa", "opa@example.com", "sub-opa")
	mk := func(mut func(map[string]any)) map[string]any {
		m := map[string]any{"active": true, "sub": "sub-opa", "aud": "testorama",
			"iss": e.stub.tsURL(), "email": "opa@example.com", "email_verified": true}
		if mut != nil {
			mut(m)
		}
		return m
	}
	e.stub.mu.Lock()
	e.stub.introspect["opaque-live"] = mk(nil)
	e.stub.introspect["opaque-inactive"] = map[string]any{"active": false}
	e.stub.introspect["opaque-wrong-aud"] = mk(func(m map[string]any) { m["aud"] = "somebody-else" })
	e.stub.introspect["opaque-wrong-iss"] = mk(func(m map[string]any) { m["iss"] = "https://evil.example.com" })
	e.stub.introspect["opaque-expired"] = mk(func(m map[string]any) { m["exp"] = Now().Add(-90 * time.Second).Unix() })
	e.stub.introspect["opaque-no-sub"] = mk(func(m map[string]any) { delete(m, "sub") })
	e.stub.mu.Unlock()

	if p := e.rs.Authenticate(e.ctx, "opaque-live"); p == nil || p.ID != u.ID {
		t.Fatalf("live introspection = %v, want user %s", p, u.ID)
	}
	for _, tok := range []string{"opaque-inactive", "opaque-wrong-aud", "opaque-wrong-iss", "opaque-expired", "opaque-no-sub", "opaque-unknown"} {
		if p := e.rs.Authenticate(e.ctx, tok); p != nil {
			t.Fatalf("%s: want refusal, got %v", tok, p)
		}
	}
	// Every introspection call carried the public client id.
	e.stub.mu.Lock()
	calls := append([]string(nil), e.stub.introCalls...)
	e.stub.mu.Unlock()
	if len(calls) != 7 {
		t.Fatalf("introspection calls = %d, want 7", len(calls))
	}
}

// TestRSIntrospectionNeedsClientID: opaque tokens refuse (and never
// dial the issuer) without the fallback's client id.
func TestRSIntrospectionNeedsClientID(t *testing.T) {
	k := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{}, k)
	if p := e.rs.Authenticate(e.ctx, "an-opaque-token"); p != nil {
		t.Fatal("opaque token without client id must refuse")
	}
	e.stub.mu.Lock()
	calls := len(e.stub.introCalls)
	e.stub.mu.Unlock()
	if calls != 0 {
		t.Fatalf("issuer dialed %d times without a client id", calls)
	}
}

// TestRSTestoramaTokenNeverCrosses: tor_-shaped tokens are refused with
// ZERO outbound traffic — an internal credential must never reach the
// issuer (not even as an introspection probe).
func TestRSTestoramaTokenNeverCrosses(t *testing.T) {
	k := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{ClientID: "testorama-mcp"}, k)
	tor, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if p := e.rs.Authenticate(e.ctx, tor); p != nil {
		t.Fatal("a tor_ token must never resolve through the OIDC lane")
	}
	// A garbage dotted token is a JWT attempt: refused locally, never
	// introspected.
	if p := e.rs.Authenticate(e.ctx, "a.b.c"); p != nil {
		t.Fatal("garbage JWT resolved")
	}
	e.stub.mu.Lock()
	disc, jwks, intro := e.stub.discFetches, e.stub.jwksFetches, len(e.stub.introCalls)
	e.stub.mu.Unlock()
	if disc != 0 || jwks != 0 || intro != 0 {
		t.Fatalf("outbound traffic for internal/garbage tokens: disc=%d jwks=%d intro=%d", disc, jwks, intro)
	}
}

// TestRSIdentityMapping: the mapping laws.
func TestRSIdentityMapping(t *testing.T) {
	k := rsaKey(t, "k1")

	t.Run("binding beats a changed email", func(t *testing.T) {
		// sub bound to alice; the token now claims root's email.
		e := newRSEnv(t, OIDCRSConfig{}, k)
		alice := rsUserWithBinding(t, e, "alice", "alice@example.com", "sub-1")
		if _, err := e.users.CreateUser(e.ctx, NewUser{Org: model.DefaultOrgID, Login: "root", Email: "root@example.com"}); err != nil {
			t.Fatal(err)
		}
		c := rsClaims("sub-1", func(m map[string]any) {
			m["iss"] = e.stub.tsURL()
			m["email"] = "root@example.com" // the IdP email changed
		})
		p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c))
		if p == nil || p.ID != alice.ID {
			t.Fatalf("binding must decide: got %v, want %s", p, alice.ID)
		}
	})

	t.Run("first sight bootstraps via verified email", func(t *testing.T) {
		e := newRSEnv(t, OIDCRSConfig{}, k)
		u, err := e.users.CreateUser(e.ctx, NewUser{Org: model.DefaultOrgID, Login: "boot", Email: "boot@example.com"})
		if err != nil {
			t.Fatal(err)
		}
		c := rsClaims("sub-new", func(m map[string]any) {
			m["iss"] = e.stub.tsURL()
			m["email"] = "Boot@Example.com" // mixed case: canonicalized
		})
		p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c))
		if p == nil || p.ID != u.ID {
			t.Fatalf("bootstrap failed: %v", p)
		}
		// The binding exists now — a second use maps through it.
		if p2 := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p2 == nil || p2.ID != u.ID {
			t.Fatalf("second use through the binding failed: %v", p2)
		}
	})

	t.Run("unverified email without a binding refuses", func(t *testing.T) {
		e := newRSEnv(t, OIDCRSConfig{}, k)
		if _, err := e.users.CreateUser(e.ctx, NewUser{Org: model.DefaultOrgID, Login: "uvuser", Email: "uv@example.com"}); err != nil {
			t.Fatal(err)
		}
		c := rsClaims("sub-uv", func(m map[string]any) {
			m["iss"] = e.stub.tsURL()
			m["email_verified"] = false
		})
		if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p != nil {
			t.Fatal("unverified email must not bootstrap")
		}
	})

	t.Run("unknown email refuses", func(t *testing.T) {
		e := newRSEnv(t, OIDCRSConfig{}, k)
		c := rsClaims("sub-ghost", func(m map[string]any) {
			m["iss"] = e.stub.tsURL()
			m["email"] = "nobody@example.com"
		})
		if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p != nil {
			t.Fatal("no auto-provisioning, no arbitrary rows")
		}
	})

	t.Run("disabled user resolves to nothing", func(t *testing.T) {
		e := newRSEnv(t, OIDCRSConfig{}, k)
		rsUserWithBinding(t, e, "dis", "dis@example.com", "sub-dis")
		if _, err := e.users.d.Write.ExecContext(e.ctx,
			`UPDATE users SET disabled = 1 WHERE login = 'dis'`); err != nil {
			t.Fatal(err)
		}
		e.users.cache = map[string]pcEntry{} // drop the principal cache
		c := rsClaims("sub-dis", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
		if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p != nil {
			t.Fatal("disabled user must resolve to nothing")
		}
	})
}

// TestRSTokenSizeCap: oversized bearers never parse, never dial.
func TestRSTokenSizeCap(t *testing.T) {
	k := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{ClientID: "testorama-mcp"}, k)
	huge := strings.Repeat("x", rsMaxTokenSize+1)
	if p := e.rs.Authenticate(e.ctx, huge); p != nil {
		t.Fatal("oversized token must refuse")
	}
	e.stub.mu.Lock()
	any := e.stub.discFetches + e.stub.jwksFetches + len(e.stub.introCalls)
	e.stub.mu.Unlock()
	if any != 0 {
		t.Fatal("oversized token dialed the issuer")
	}
}

// TestRSMissingJWKSURI: a discovery document without jwks_uri
// (discovery validates, then the endpoint law refuses).
func TestRSMissingJWKSURI(t *testing.T) {
	k := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{}, k)
	var bareURL string
	bare := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/.well-known/") {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer": bareURL, "authorization_endpoint": bareURL + "/authorize",
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer bare.Close()
	bareURL = bare.URL
	rs2 := NewOIDCResourceServer(OIDCRSConfig{IssuerURL: bareURL, Audience: "testorama", HTTPClient: bare.Client()}, e.users)
	c := rsClaims("sub-x", func(m map[string]any) { m["iss"] = bareURL })
	if p := rs2.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p != nil {
		t.Fatal("a discovery document without jwks_uri must refuse")
	}
}

func mustEC(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// TestRSSignatureIsActuallyVerified pins the central claim with a
// PUBLISHED kid (review finding: the matrix's "forged signature" row
// carries the attacker's own kid, so it refuses at kid-not-found and
// never reaches signature verification — mutating rsVerifySig to
// `return nil` left it green).
func TestRSSignatureIsActuallyVerified(t *testing.T) {
	victim := rsaKey(t, "victim-kid")
	attacker := rsaKey(t, "attacker-kid")
	e := newRSEnv(t, OIDCRSConfig{}, victim)
	u := rsUserWithBinding(t, e, "alice", "alice@example.com", "sub-alice")
	claims := func(sub string) map[string]any {
		return rsClaims(sub, func(m map[string]any) { m["iss"] = e.stub.tsURL() })
	}
	// Control: the victim's own signature passes (the key IS published).
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", victim, nil, claims("sub-alice"))); p == nil || p.ID != u.ID {
		t.Fatalf("control token refused: %v", p)
	}
	// Forged: the attacker signs with THEIR key but names the victim's
	// PUBLISHED kid — only signature verification can refuse this.
	forged := rsSign(t, "RS256", attacker, map[string]any{"kid": "victim-kid"}, claims("sub-alice"))
	if p := e.rs.Authenticate(e.ctx, forged); p != nil {
		t.Fatal("a token signed with a foreign key under a published kid must refuse")
	}
	// Tampered payload: a genuine signature over claims A, spliced onto
	// claims B (privilege swap) — the signature no longer covers it.
	good := strings.Split(rsSign(t, "RS256", victim, nil, claims("sub-alice")), ".")
	other := strings.Split(rsSign(t, "RS256", victim, nil, claims("sub-bob")), ".")
	spliced := good[0] + "." + other[1] + "." + good[2]
	if p := e.rs.Authenticate(e.ctx, spliced); p != nil {
		t.Fatal("a spliced payload under another token's signature must refuse")
	}
	// Alg swap under the same kid: RS256 signature presented as PS256.
	good = strings.Split(rsSign(t, "RS256", victim, nil, claims("sub-alice")), ".")
	hdr, _ := json.Marshal(map[string]any{"alg": "PS256", "kid": "victim-kid"})
	swapped := base64.RawURLEncoding.EncodeToString(hdr) + "." + good[1] + "." + good[2]
	if p := e.rs.Authenticate(e.ctx, swapped); p != nil {
		t.Fatal("an RS256 signature relabeled PS256 must refuse")
	}
}

// TestRSEmailVerifiedIsEnforced: the bootstrap needs email_verified
// === true. The matrix's "unverified" row used a subject whose email
// matched NO account, so it refused as unknown-email — mutating the
// verified check away left it green. Here the email DOES match a real
// account, so only the verified gate can refuse.
func TestRSEmailVerifiedIsEnforced(t *testing.T) {
	k := rsaKey(t, "k1")
	for _, tc := range []struct {
		name   string
		mut    func(m map[string]any)
		wantOK bool
	}{
		{"verified true bootstraps (control)", func(m map[string]any) {}, true},
		{"verified false refuses", func(m map[string]any) { m["email_verified"] = false }, false},
		{"verified claim absent refuses", func(m map[string]any) { delete(m, "email_verified") }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newRSEnv(t, OIDCRSConfig{}, k)
			victim, err := e.users.CreateUser(e.ctx, NewUser{Org: model.DefaultOrgID, Login: "victim", Email: "victim@example.com"})
			if err != nil {
				t.Fatal(err)
			}
			c := rsClaims("sub-attacker", func(m map[string]any) {
				m["iss"] = e.stub.tsURL()
				m["email"] = "victim@example.com" // collides with a REAL account
				tc.mut(m)
			})
			p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c))
			if tc.wantOK != (p != nil) {
				t.Fatalf("principal = %v, wantOK %v", p, tc.wantOK)
			}
			if !tc.wantOK {
				if _, err := e.users.UserByOIDCIdentity(e.ctx, e.stub.tsURL(), "sub-attacker"); !errors.Is(err, ErrNotFound) {
					t.Fatalf("a refused bootstrap must leave NO binding behind (err=%v, victim=%s)", err, victim.ID)
				}
			}
		})
	}
}

// --- review round (slice 2) — minors M3–M11 -----------------------------------

// rsNowOverride pins the package clock (cache TTLs, holds) and restores it.
func rsNowOverride(t *testing.T, at time.Time) {
	t.Helper()
	old := Now
	Now = func() time.Time { return at }
	t.Cleanup(func() { Now = old })
}

// TestRSDiscoveryFailureBudget (M3): a COLD discovery against a failing
// issuer dials ONCE, then fails fast inside the rsFailHold window; the
// window lapsing re-arms the dial. The budget must record FAILED
// attempts, not just successes.
func TestRSDiscoveryFailureBudget(t *testing.T) {
	k := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{}, k)
	base := Now()
	rsNowOverride(t, base)
	e.stub.mu.Lock()
	e.stub.discFail = true
	e.stub.mu.Unlock()
	c := rsClaims("sub-x", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
	tok := rsSign(t, "RS256", k, nil, c)
	for i := 0; i < 3; i++ {
		if p := e.rs.Authenticate(e.ctx, tok); p != nil {
			t.Fatalf("request %d resolved against a failing issuer", i+1)
		}
	}
	e.stub.mu.Lock()
	disc := e.stub.discFetches
	e.stub.mu.Unlock()
	if disc != 1 {
		t.Fatalf("discovery fetches = %d, want exactly 1 (the failure budget must fail fast)", disc)
	}
	// Inside the window: still one dial total.
	rsNowOverride(t, base.Add(10*time.Second))
	if p := e.rs.Authenticate(e.ctx, tok); p != nil {
		t.Fatal("resolved inside the failure-hold window")
	}
	e.stub.mu.Lock()
	disc = e.stub.discFetches
	e.stub.mu.Unlock()
	if disc != 1 {
		t.Fatalf("discovery fetches = %d inside the window, want 1", disc)
	}
	// Past the window with the issuer healed: it dials again and works.
	e.stub.mu.Lock()
	e.stub.discFail = false
	e.stub.mu.Unlock()
	rsNowOverride(t, base.Add(rsFailHold+time.Second))
	if p := e.rs.Authenticate(e.ctx, tok); p != nil {
		t.Fatal("healed issuer still refused (unbound subject is fine to refuse, but the dial must happen)")
	}
	e.stub.mu.Lock()
	disc = e.stub.discFetches
	e.stub.mu.Unlock()
	if disc != 2 {
		t.Fatalf("discovery fetches = %d after the window, want 2", disc)
	}
}

// TestRSStaleWhileErrorJWKS (M3): with the JWKS cache TTL-lapsed and
// the issuer's JWKS erroring, the LAST GOOD KEYS keep verifying known
// kids (stale-while-error) without re-dialing inside the hold; an
// unknown kid refuses.
func TestRSStaleWhileErrorJWKS(t *testing.T) {
	k1 := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{}, k1)
	rsUserWithBinding(t, e, "stalekey", "swe@example.com", "sub-swe")
	c := rsClaims("sub-swe", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
	tok := rsSign(t, "RS256", k1, nil, c)
	if p := e.rs.Authenticate(e.ctx, tok); p == nil {
		t.Fatal("control: prime the caches before the outage")
	}
	base := Now()
	// TTL-lapse both caches, then break ONLY the JWKS endpoint.
	rsNowOverride(t, base.Add(rsCacheTTL+time.Minute))
	e.stub.mu.Lock()
	e.stub.jwksFail = true
	e.stub.mu.Unlock()
	// The failed refresh serves the stale key: the bound user still
	// authenticates through the outage.
	if p := e.rs.Authenticate(e.ctx, tok); p == nil {
		t.Fatal("stale-while-error missing: a known kid must survive a JWKS outage")
	}
	e.stub.mu.Lock()
	fetches := e.stub.jwksFetches
	e.stub.mu.Unlock()
	if fetches != 2 {
		t.Fatalf("jwks fetches = %d, want 2 (prime + the failed refresh)", fetches)
	}
	// Inside the failure hold: no further dials, stale still served.
	rsNowOverride(t, base.Add(rsCacheTTL+time.Minute+15*time.Second))
	if p := e.rs.Authenticate(e.ctx, tok); p == nil {
		t.Fatal("stale key not served inside the failure hold")
	}
	ghost := rsaKey(t, "ghost")
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", ghost, nil, c)); p != nil {
		t.Fatal("unknown kid resolved from stale keys")
	}
	e.stub.mu.Lock()
	fetches = e.stub.jwksFetches
	e.stub.mu.Unlock()
	if fetches != 2 {
		t.Fatalf("jwks fetches = %d inside the hold, want 2 (no re-dial)", fetches)
	}
}

// TestRSStaleDiscovery (M3): a TTL-lapsed discovery doc that fails to
// refresh is served STALE — the JWKS fetch proceeds against the stale
// document's uri and validation completes.
func TestRSStaleDiscovery(t *testing.T) {
	k1 := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{}, k1)
	rsUserWithBinding(t, e, "staledisc", "sd@example.com", "sub-sd")
	c := rsClaims("sub-sd", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
	tok := rsSign(t, "RS256", k1, nil, c)
	if p := e.rs.Authenticate(e.ctx, tok); p == nil {
		t.Fatal("control: prime the caches")
	}
	base := Now()
	rsNowOverride(t, base.Add(rsCacheTTL+time.Minute))
	e.stub.mu.Lock()
	e.stub.discFail = true
	e.stub.mu.Unlock()
	if p := e.rs.Authenticate(e.ctx, tok); p == nil {
		t.Fatal("stale discovery not served: a failing refresh must not sink validation")
	}
	e.stub.mu.Lock()
	disc, jwks := e.stub.discFetches, e.stub.jwksFetches
	e.stub.mu.Unlock()
	if disc != 2 || jwks != 2 {
		t.Fatalf("fetches disc=%d jwks=%d, want 2/2 (one failed refresh each, then serve)", disc, jwks)
	}
	// The hold is armed: the next request does not dial discovery again.
	rsNowOverride(t, base.Add(rsCacheTTL+time.Minute+15*time.Second))
	if p := e.rs.Authenticate(e.ctx, tok); p == nil {
		t.Fatal("stale discovery not served inside the hold")
	}
	e.stub.mu.Lock()
	disc = e.stub.discFetches
	e.stub.mu.Unlock()
	if disc != 2 {
		t.Fatalf("discovery fetches = %d inside the hold, want 2", disc)
	}
}

// TestRSIntrospectionNegativeCache (M3): a FAILED introspection (the
// issuer erroring — not an authoritative verdict) negatively caches the
// TOKEN: the same token refuses fast without a dial inside the window,
// other tokens still dial, and the window lapsing re-dials. A later
// authoritative active:false is never cached as a failure.
func TestRSIntrospectionNegativeCache(t *testing.T) {
	k := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{ClientID: "testorama-mcp"}, k)
	u := rsUserWithBinding(t, e, "neg", "neg@example.com", "sub-neg")
	base := Now()
	rsNowOverride(t, base)
	live := map[string]any{"active": true, "sub": "sub-neg", "aud": "testorama",
		"iss": e.stub.tsURL(), "email": "neg@example.com", "email_verified": true}
	e.stub.mu.Lock()
	e.stub.introspect["opaque-1"] = live
	e.stub.introspect["opaque-2"] = live
	e.stub.introFail = true
	e.stub.mu.Unlock()
	if p := e.rs.Authenticate(e.ctx, "opaque-1"); p != nil {
		t.Fatal("failing introspection resolved")
	}
	e.stub.mu.Lock()
	calls := len(e.stub.introCalls)
	e.stub.mu.Unlock()
	if calls != 1 {
		t.Fatalf("introspection calls = %d, want 1", calls)
	}
	// Same token inside the window: refused from the negative cache.
	if p := e.rs.Authenticate(e.ctx, "opaque-1"); p != nil {
		t.Fatal("negatively-cached token resolved")
	}
	// A different token still dials (the cache is per-token).
	if p := e.rs.Authenticate(e.ctx, "opaque-2"); p != nil {
		t.Fatal("failing introspection resolved")
	}
	e.stub.mu.Lock()
	calls = len(e.stub.introCalls)
	e.stub.mu.Unlock()
	if calls != 2 {
		t.Fatalf("introspection calls = %d, want 2 (per-token cache)", calls)
	}
	// Past the window, issuer healed: the token dials again and maps.
	e.stub.mu.Lock()
	e.stub.introFail = false
	e.stub.mu.Unlock()
	rsNowOverride(t, base.Add(rsFailHold+time.Second))
	p := e.rs.Authenticate(e.ctx, "opaque-1")
	if p == nil || p.ID != u.ID {
		t.Fatalf("healed introspection = %v, want user %s", p, u.ID)
	}
	e.stub.mu.Lock()
	calls = len(e.stub.introCalls)
	e.stub.mu.Unlock()
	if calls != 3 {
		t.Fatalf("introspection calls = %d, want 3 (re-dial past the window)", calls)
	}
}

// TestRSDottedTokensNeverIntrospected (M5): ANY dotted token routes to
// the JWT lane — 2/4/5-segment and empty-segment shapes refuse FAST in
// local validation and are never sent to introspection (the documented
// contract: opaque = no dots).
func TestRSDottedTokensNeverIntrospected(t *testing.T) {
	k := rsaKey(t, "k1")
	e := newRSEnv(t, OIDCRSConfig{ClientID: "testorama-mcp"}, k)
	for _, tok := range []string{"a.b", "a.b.c.d", "x.", ".y", "a..c", "....", "."} {
		if p := e.rs.Authenticate(e.ctx, tok); p != nil {
			t.Fatalf("%q: want refusal, got %v", tok, p)
		}
	}
	e.stub.mu.Lock()
	disc, jwks, intro := e.stub.discFetches, e.stub.jwksFetches, len(e.stub.introCalls)
	e.stub.mu.Unlock()
	if disc != 0 || jwks != 0 || intro != 0 {
		t.Fatalf("dotted tokens crossed outbound: disc=%d jwks=%d intro=%d", disc, jwks, intro)
	}
}

// TestRSBootstrapGuards (M6): the verified-email bootstrap refuses (and
// leaves NO binding) for a DISABLED account, and for an account that
// already holds another subject binding at the same issuer — the
// re-issued-email account-adoption hole.
func TestRSBootstrapGuards(t *testing.T) {
	k := rsaKey(t, "k1")

	t.Run("disabled account is never adopted", func(t *testing.T) {
		e := newRSEnv(t, OIDCRSConfig{}, k)
		if _, err := e.users.CreateUser(e.ctx, NewUser{Org: model.DefaultOrgID, Login: "off", Email: "off@example.com"}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.users.d.Write.ExecContext(e.ctx,
			`UPDATE users SET disabled = 1 WHERE login = 'off'`); err != nil {
			t.Fatal(err)
		}
		e.users.cache = map[string]pcEntry{} // drop the principal cache
		c := rsClaims("sub-new", func(m map[string]any) {
			m["iss"] = e.stub.tsURL()
			m["email"] = "off@example.com"
		})
		if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p != nil {
			t.Fatal("disabled account adopted through the bootstrap")
		}
		if _, err := e.users.UserByOIDCIdentity(e.ctx, e.stub.tsURL(), "sub-new"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("a refused bootstrap must leave NO binding (err=%v)", err)
		}
	})

	t.Run("second subject at the issuer never adopts a bound account", func(t *testing.T) {
		e := newRSEnv(t, OIDCRSConfig{}, k)
		// alice is already bound to sub-alice at this issuer; the issuer
		// re-issues alice's email to a NEW subject (offboarding, address
		// recycling) — the new subject must NOT land on alice's account.
		alice := rsUserWithBinding(t, e, "alice", "alice@example.com", "sub-alice")
		c := rsClaims("sub-adopt", func(m map[string]any) {
			m["iss"] = e.stub.tsURL()
			m["email"] = "alice@example.com"
		})
		if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p != nil {
			t.Fatalf("account adoption: new subject resolved to %s", alice.Login)
		}
		if _, err := e.users.UserByOIDCIdentity(e.ctx, e.stub.tsURL(), "sub-adopt"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("a second subject binding was written (err=%v)", err)
		}
		// alice's own token still maps through her binding.
		own := rsClaims("sub-alice", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
		if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, own)); p == nil || p.ID != alice.ID {
			t.Fatalf("alice's own binding broken: %v", p)
		}
	})

	t.Run("unbound account bootstraps (control)", func(t *testing.T) {
		e := newRSEnv(t, OIDCRSConfig{}, k)
		u, err := e.users.CreateUser(e.ctx, NewUser{Org: model.DefaultOrgID, Login: "fresh", Email: "fresh@example.com"})
		if err != nil {
			t.Fatal(err)
		}
		c := rsClaims("sub-fresh", func(m map[string]any) {
			m["iss"] = e.stub.tsURL()
			m["email"] = "fresh@example.com"
		})
		if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p == nil || p.ID != u.ID {
			t.Fatalf("first-subject bootstrap broken: %v", p)
		}
	})
}

// TestRSJWKAlgAndKeyOps (M7): a published JWK's alg binds the key (an
// RS256-published key never verifies a PS256 token), and a key whose
// key_ops lacks verify is never used.
func TestRSJWKAlgAndKeyOps(t *testing.T) {
	rsaK := rsaKey(t, "rsa-256") // published alg RS256
	ecKey := rsKeyRec{kid: "ec-kid", alg: "ES256", ec: mustEC(t)}
	e := newRSEnv(t, OIDCRSConfig{}, rsaK, ecKey)
	rsUserWithBinding(t, e, "ops", "ops@example.com", "sub-ops")
	c := rsClaims("sub-ops", func(m map[string]any) { m["iss"] = e.stub.tsURL() })
	// Control: the published alg agrees with the header.
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", rsaK, nil, c)); p == nil {
		t.Fatal("control refused")
	}
	// The same key, PS256-labeled: the family check alone would pass
	// (both RSA) — only the published-alg binding refuses.
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "PS256", rsaK, nil, c)); p != nil {
		t.Fatal("an RS256-published key verified a PS256 token")
	}
	// key_ops without verify: the key is skipped, the kid is unknown.
	signOnly := rsaKey(t, "sign-only")
	signOnly.keyOps = []string{"sign"}
	verifyKey := rsaKey(t, "verify-ok")
	verifyKey.keyOps = []string{"verify"}
	e.stub.mu.Lock()
	e.stub.keys = []rsKeyRec{signOnly, verifyKey}
	e.stub.mu.Unlock()
	// Force a JWKS refresh so the new keys are seen (TTL lapse).
	rsNowOverride(t, Now().Add(rsCacheTTL+time.Minute))
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", signOnly, nil, c)); p != nil {
		t.Fatal("a key_ops=[sign] key verified a token")
	}
	if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", verifyKey, nil, c)); p == nil {
		t.Fatal("a key_ops=[verify] key must work")
	}
}

// TestRSTolerantClaims (M8): email/email_verified parse tolerantly but
// fail closed — the STRING "true" verifies (IdPs that stringify
// booleans); every other odd shape is treated as absent/unverified and
// never bootstraps, while an existing binding keeps working regardless.
func TestRSTolerantClaims(t *testing.T) {
	k := rsaKey(t, "k1")

	t.Run("jwt email_verified as string", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			mut    func(m map[string]any)
			wantOK bool
		}{
			{"string true bootstraps", func(m map[string]any) { m["email_verified"] = "true" }, true},
			{"string True bootstraps (case-folded)", func(m map[string]any) { m["email_verified"] = "True" }, true},
			{"string false refuses", func(m map[string]any) { m["email_verified"] = "false" }, false},
			{"number 1 refuses (fail closed)", func(m map[string]any) { m["email_verified"] = 1 }, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				e := newRSEnv(t, OIDCRSConfig{}, k)
				u, err := e.users.CreateUser(e.ctx, NewUser{Org: model.DefaultOrgID, Login: "tol", Email: "tol@example.com"})
				if err != nil {
					t.Fatal(err)
				}
				c := rsClaims("sub-tol-"+tc.name, func(m map[string]any) {
					m["iss"] = e.stub.tsURL()
					m["email"] = "tol@example.com"
					tc.mut(m)
				})
				p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c))
				if tc.wantOK != (p != nil) {
					t.Fatalf("principal = %v, wantOK %v", p, tc.wantOK)
				}
				if tc.wantOK && p.ID != u.ID {
					t.Fatalf("bootstrapped onto %s, want %s", p.ID, u.ID)
				}
			})
		}
	})

	t.Run("jwt non-string email never bootstraps, binding unaffected", func(t *testing.T) {
		e := newRSEnv(t, OIDCRSConfig{}, k)
		u := rsUserWithBinding(t, e, "bound", "bound@example.com", "sub-bound")
		if _, err := e.users.CreateUser(e.ctx, NewUser{Org: model.DefaultOrgID, Login: "num", Email: "num@example.com"}); err != nil {
			t.Fatal(err)
		}
		// A NUMBER email is treated as absent: no bootstrap onto the
		// num@… account.
		c := rsClaims("sub-num", func(m map[string]any) {
			m["iss"] = e.stub.tsURL()
			m["email"] = 12345
		})
		if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c)); p != nil {
			t.Fatal("a non-string email bootstrapped an account")
		}
		// The same bound subject with a garbage email still maps through
		// the binding — the email is irrelevant once bound.
		c2 := rsClaims("sub-bound", func(m map[string]any) {
			m["iss"] = e.stub.tsURL()
			m["email"] = 12345
			m["email_verified"] = "true"
		})
		if p := e.rs.Authenticate(e.ctx, rsSign(t, "RS256", k, nil, c2)); p == nil || p.ID != u.ID {
			t.Fatalf("binding ignored for a bound subject: %v", p)
		}
	})

	t.Run("introspection tolerant claims", func(t *testing.T) {
		e := newRSEnv(t, OIDCRSConfig{ClientID: "testorama-mcp"}, k)
		u := rsUserWithBinding(t, e, "opa", "opa@example.com", "sub-opa")
		e.stub.mu.Lock()
		e.stub.introspect["opaque-str"] = map[string]any{"active": true, "sub": "sub-opa",
			"aud": "testorama", "iss": e.stub.tsURL(), "email_verified": "true",
			"email": "OPA@Example.com"}
		e.stub.introspect["opaque-num-email"] = map[string]any{"active": true, "sub": "sub-num",
			"aud": "testorama", "iss": e.stub.tsURL(), "email_verified": "true", "email": 12345}
		e.stub.mu.Unlock()
		if p := e.rs.Authenticate(e.ctx, "opaque-str"); p == nil || p.ID != u.ID {
			t.Fatalf("string email_verified via introspection = %v, want %s", p, u.ID)
		}
		if p := e.rs.Authenticate(e.ctx, "opaque-num-email"); p != nil {
			t.Fatal("a non-string introspection email bootstrapped an account")
		}
	})
}

// TestRSHttpsIssuerEndpointLaw (M10): an https issuer can never name an
// http endpoint — not even a loopback one (validIssuerEndpoint's
// loopback carve-out is for http ISSUERS, not https ones naming weak
// endpoints). Over TLS the happy path stays green.
func TestRSHttpsIssuerEndpointLaw(t *testing.T) {
	k := rsaKey(t, "k1")
	st := newRSTLSStub(t, k)
	users := NewUserStore(testDB(t))
	mkRS := func() *OIDCResourceServer {
		return NewOIDCResourceServer(OIDCRSConfig{
			IssuerURL: st.tsURL(), Audience: "testorama", HTTPClient: st.ts.Client(),
		}, users)
	}
	u, err := users.CreateUser(context.Background(), NewUser{Org: model.DefaultOrgID, Login: "tls", Email: "tls@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if err := users.LinkOIDCIdentity(context.Background(), st.tsURL(), "sub-tls", u.ID, "tls@example.com"); err != nil {
		t.Fatal(err)
	}
	c := rsClaims("sub-tls", func(m map[string]any) { m["iss"] = st.tsURL() })
	tok := rsSign(t, "RS256", k, nil, c)
	ctx := context.Background()
	// Control: everything https — validates end to end.
	if p := mkRS().Authenticate(ctx, tok); p == nil || p.ID != u.ID {
		t.Fatalf("https happy path refused: %v", p)
	}
	st.mu.Lock()
	st.overrideJWKS = "http://127.0.0.1:1/jwks" // loopback http from an https issuer
	st.mu.Unlock()
	if p := mkRS().Authenticate(ctx, tok); p != nil {
		t.Fatal("an https issuer naming an http (loopback) JWKS must refuse")
	}
	st.mu.Lock()
	jwks := st.jwksFetches
	st.mu.Unlock()
	if jwks != 1 {
		t.Fatalf("jwks fetches = %d, want 1 (the weak endpoint must refuse BEFORE key material flows)", jwks)
	}
}
