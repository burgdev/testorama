// Hosted /mcp OIDC bearer integration tests (openspec add-mcp-remote
// slice 2): the resource-server lane through the REAL handler stack —
// the pre-handshake gate accepting a locally-validated issuer JWT, the
// 401 + WWW-Authenticate contract for missing/invalid tokens (JSON
// envelope, never an HTML page), the adversarial refusals (forged key,
// wrong audience, expiry beyond the leeway, alg=none, ghost kid, a
// lying discovery document), JWKS rotation mid-session, cross-org
// replay (the no-leak 404), scope parity with PATs, disabled-user
// revocation, the introspection fallback, and the unconfigured
// loopback posture staying open. Every issuer interaction goes through
// a local httptest stub — never real network.
package server_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

// --- the JWKS stub issuer ------------------------------------------------------

type itKey struct {
	kid string
	key *rsa.PrivateKey
}

type jwksIdp struct {
	ts *httptest.Server

	mu          sync.Mutex
	keys        []itKey
	lieIssuer   string
	introspect  map[string]map[string]any
	discFetches int
	jwksFetches int
	introCalls  []string
}

func newJwksIdp(t *testing.T) *jwksIdp {
	t.Helper()
	k1, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	st := &jwksIdp{keys: []itKey{{kid: "it-k1", key: k1}}, introspect: map[string]map[string]any{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		st.discFetches++
		lie := st.lieIssuer
		st.mu.Unlock()
		issuer := st.ts.URL
		if lie != "" {
			issuer = lie
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":                 issuer,
			"jwks_uri":               st.ts.URL + "/jwks",
			"introspection_endpoint": st.ts.URL + "/introspect",
			"authorization_endpoint": st.ts.URL + "/authorize",
			"token_endpoint":         st.ts.URL + "/token",
		})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		st.jwksFetches++
		keys := append([]itKey(nil), st.keys...)
		st.mu.Unlock()
		var ks []map[string]string
		for _, k := range keys {
			ks = append(ks, map[string]string{
				"kty": "RSA", "kid": k.kid, "use": "sig", "alg": "RS256",
				"n": base64.RawURLEncoding.EncodeToString(k.key.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(k.key.E)).Bytes()),
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": ks})
	})
	mux.HandleFunc("POST /introspect", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		token := r.PostForm.Get("token")
		st.mu.Lock()
		st.introCalls = append(st.introCalls, token)
		resp, ok := st.introspect[token]
		st.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if !ok {
			_ = json.NewEncoder(w).Encode(map[string]any{"active": false})
			return
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	st.ts = httptest.NewServer(mux)
	t.Cleanup(st.ts.Close)
	return st
}

// rotate swaps the published signing key set (rotation mid-session).
func (st *jwksIdp) rotate(t *testing.T, kids ...string) {
	t.Helper()
	var keys []itKey
	for _, kid := range kids {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, itKey{kid: kid, key: k})
	}
	st.mu.Lock()
	st.keys = keys
	st.mu.Unlock()
}

// mint signs an access token with the ACTIVE key (index 0).
func (st *jwksIdp) mint(t *testing.T, sub, email string, mut func(map[string]any)) string {
	t.Helper()
	st.mu.Lock()
	active := st.keys[0]
	issuer := st.ts.URL
	st.mu.Unlock()
	claims := map[string]any{
		"iss": issuer, "sub": sub, "aud": "testorama",
		"exp":   time.Now().Add(10 * time.Minute).Unix(),
		"email": email, "email_verified": true,
	}
	if mut != nil {
		mut(claims)
	}
	hb, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": active.kid})
	pb, _ := json.Marshal(claims)
	signingInput := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(pb)
	d := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, active.key, crypto.SHA256, d[:])
	if err != nil {
		t.Fatal(err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// mintForeign signs with a key the issuer NEVER publishes (forged).
func (st *jwksIdp) mintForeign(t *testing.T, claims map[string]any) string {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	st.mu.Lock()
	issuer := st.ts.URL
	st.mu.Unlock()
	claims["iss"] = issuer
	hb, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "it-k1"})
	pb, _ := json.Marshal(claims)
	signingInput := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(pb)
	d := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, d[:])
	if err != nil {
		t.Fatal(err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func newMCPOIDCEnv(t *testing.T, idp *jwksIdp, clientID string) *authEnv {
	t.Helper()
	return newMCPEnv(t, func(c *config.Config) {
		c.MCPOIDCIssuerURL = idp.ts.URL
		c.MCPOIDCAudience = "testorama"
		c.MCPOIDCClientID = clientID
	})
}

// --- the battery -----------------------------------------------------------------

// TestMCPOIDCBearerHappyPath: a valid JWT passes the pre-handshake
// gate, the initialize handshake answers JSON-RPC with a session id,
// and tools/call executes IN-PROCESS as the mapped user (first use
// bootstrapping the identity binding through the verified email).
func TestMCPOIDCBearerHappyPath(t *testing.T) {
	t.Parallel()
	idp := newJwksIdp(t)
	e := newMCPOIDCEnv(t, idp, "")
	if _, _, body := e.admin("POST", "/api/v1/projects/demo/testruns",
		jsonBody(t, map[string]string{"external_ref": "mcp-oidc-it-1", "title": "OIDC IT run"})); body == nil {
		t.Fatal("seed testrun failed")
	}
	apiCreateUserWithEmail(t, e, "mcp.alice", "alice@example.com", "password-one")
	tok := idp.mint(t, "it-sub-alice", "alice@example.com", nil)

	// Raw initialize: 200, a JSON-RPC result (either framing), the
	// session header — the spec-compliant handshake, never a 401 page.
	req, _ := http.NewRequest("POST", e.ts.URL+"/mcp", strings.NewReader(mcpInitBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"serverInfo"`) {
		t.Fatalf("initialize = %d: %s", resp.StatusCode, raw)
	}
	if resp.Header.Get("Mcp-Session-Id") == "" {
		t.Fatal("initialize must issue the session id header")
	}

	// Full client flow: initialize → tools/list → tools/call as the
	// mapped user (the org viewer floor reads the seeded run).
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c, err := client.NewStreamableHttpClient(e.ts.URL+"/mcp",
		transport.WithHTTPHeaders(map[string]string{"Authorization": "Bearer " + tok}))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var ireq mcp.InitializeRequest
	ireq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	ireq.Params.ClientInfo = mcp.Implementation{Name: "testorama-oidc-it", Version: "0"}
	if _, err := c.Initialize(ctx, ireq); err != nil {
		t.Fatalf("client initialize: %v", err)
	}
	res, err := c.CallTool(ctx, mcp.CallToolRequest{Params: mcp.CallToolParams{
		Name: "list_testruns", Arguments: map[string]any{"project": "demo", "limit": 5},
	}})
	if err != nil {
		t.Fatalf("tools/call list_testruns: %v", err)
	}
	if res.IsError {
		t.Fatalf("list_testruns failed: %+v", res.Content)
	}
	if txt := toolText(t, res); !strings.Contains(txt, "mcp-oidc-it-1") {
		t.Fatalf("list_testruns did not return the seeded run: %s", txt)
	}
}

// TestMCPOIDCMissingAndInvalidTokens: the 401 contract — missing keeps
// the plain Bearer challenge, invalid carries RFC 6750
// error="invalid_token", both with the API's JSON envelope (never an
// HTML page); the PAT lane composes (still 200 with the RS on).
func TestMCPOIDCMissingAndInvalidTokens(t *testing.T) {
	t.Parallel()
	idp := newJwksIdp(t)
	e := newMCPOIDCEnv(t, idp, "")
	apiCreateUserWithEmail(t, e, "mcp.bob", "bob@example.com", "password-one")

	// Missing token: 401 + WWW-Authenticate, JSON body.
	req, _ := http.NewRequest("POST", e.ts.URL+"/mcp", strings.NewReader(mcpInitBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token = %d, want 401", resp.StatusCode)
	}
	chal := resp.Header.Get("WWW-Authenticate")
	if !strings.HasPrefix(chal, "Bearer ") {
		t.Fatalf("missing-token challenge = %q", chal)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil || body["error"] == nil {
		t.Fatalf("401 body is not the API's JSON envelope: %s", raw)
	}

	// Invalid token (forged signature): 401 + error="invalid_token".
	forged := idp.mintForeign(t, map[string]any{"sub": "it-sub-bob", "aud": "testorama",
		"email": "bob@example.com", "email_verified": true,
		"exp": time.Now().Add(10 * time.Minute).Unix()})
	if s := mcpInitializeStatus(e, forged); s != http.StatusUnauthorized {
		t.Fatalf("forged token = %d, want 401", s)
	}
	req, _ = http.NewRequest("POST", e.ts.URL+"/mcp", strings.NewReader(mcpInitBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+forged)
	resp, err = e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	chal = resp.Header.Get("WWW-Authenticate")
	if !strings.Contains(chal, `error="invalid_token"`) {
		t.Fatalf("invalid-token challenge = %q, want RFC 6750 invalid_token", chal)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("401 content-type = %q — never a bare 401 page", ct)
	}
	if err := json.Unmarshal(raw, &body); err != nil || body["error"] == nil {
		t.Fatalf("invalid-token body is not the API's JSON envelope: %s", raw)
	}

	// The PAT lane composes: operator-issued credentials keep working.
	pat := mintPAT(t, e, "patuser", "password-one")
	if s := mcpInitializeStatus(e, pat); s != http.StatusOK {
		t.Fatalf("PAT bearer with the RS on = %d, want 200", s)
	}
}

// TestMCPOIDCAdversarialTable: the refusal matrix — each row a fresh
// env (no discovery-cache bleed between rows).
func TestMCPOIDCAdversarialTable(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name string
		mint func(t *testing.T, idp *jwksIdp, issuer string) string
	}{
		{"wrong audience", func(t *testing.T, idp *jwksIdp, issuer string) string {
			return idp.mint(t, "sub-a", "a@example.com", func(c map[string]any) { c["aud"] = "somebody-else" })
		}},
		{"expired beyond the 60s leeway", func(t *testing.T, idp *jwksIdp, issuer string) string {
			return idp.mint(t, "sub-a", "a@example.com", func(c map[string]any) {
				c["exp"] = time.Now().Add(-90 * time.Second).Unix()
			})
		}},
		{"alg=none", func(t *testing.T, idp *jwksIdp, issuer string) string {
			hb, _ := json.Marshal(map[string]string{"alg": "none", "kid": "it-k1"})
			pb, _ := json.Marshal(map[string]any{"iss": issuer, "sub": "sub-a",
				"aud": "testorama", "exp": time.Now().Add(10 * time.Minute).Unix()})
			return base64.RawURLEncoding.EncodeToString(hb) + "." +
				base64.RawURLEncoding.EncodeToString(pb) + "."
		}},
		{"kid not in JWKS", func(t *testing.T, idp *jwksIdp, issuer string) string {
			k, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				t.Fatal(err)
			}
			hb, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "ghost-kid"})
			pb, _ := json.Marshal(map[string]any{"iss": issuer, "sub": "sub-a",
				"aud": "testorama", "exp": time.Now().Add(10 * time.Minute).Unix()})
			si := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(pb)
			d := sha256.Sum256([]byte(si))
			sig, err := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, d[:])
			if err != nil {
				t.Fatal(err)
			}
			return si + "." + base64.RawURLEncoding.EncodeToString(sig)
		}},
		{"lying discovery document", func(t *testing.T, idp *jwksIdp, issuer string) string {
			idp.mu.Lock()
			idp.lieIssuer = "https://evil.example.com"
			idp.mu.Unlock()
			return idp.mint(t, "sub-a", "a@example.com", nil)
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			idp := newJwksIdp(t)
			e := newMCPOIDCEnv(t, idp, "")
			if s := mcpInitializeStatus(e, row.mint(t, idp, idp.ts.URL)); s != http.StatusUnauthorized {
				t.Fatalf("%s: /mcp initialize = %d, want 401", row.name, s)
			}
		})
	}
}

// TestMCPOIDCRotationMidSession: the cached JWKS holds k1; the issuer
// rotates to k2; the k2 token's unknown kid forces one refresh and the
// handshake proceeds. A ghost kid immediately after refuses WITHOUT a
// third fetch (the 30s forced-refresh budget).
func TestMCPOIDCRotationMidSession(t *testing.T) {
	t.Parallel()
	idp := newJwksIdp(t)
	e := newMCPOIDCEnv(t, idp, "")
	apiCreateUserWithEmail(t, e, "mcp.rot", "rot@example.com", "password-one")
	if s := mcpInitializeStatus(e, idp.mint(t, "sub-rot", "rot@example.com", nil)); s != http.StatusOK {
		t.Fatalf("k1 token = %d, want 200", s)
	}
	idp.rotate(t, "it-k2")
	if s := mcpInitializeStatus(e, idp.mint(t, "sub-rot", "rot@example.com", nil)); s != http.StatusOK {
		t.Fatalf("k2 token after rotation = %d, want 200 (forced refresh)", s)
	}
	idp.mu.Lock()
	fetches := idp.jwksFetches
	idp.mu.Unlock()
	if fetches != 2 {
		t.Fatalf("JWKS fetches = %d, want 2 (prime + forced refresh)", fetches)
	}
	// Ghost kid inside the budget: refused, no third fetch.
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	hb, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "it-ghost"})
	pb, _ := json.Marshal(map[string]any{"iss": idp.ts.URL, "sub": "sub-rot",
		"aud": "testorama", "exp": time.Now().Add(10 * time.Minute).Unix()})
	si := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(pb)
	d := sha256.Sum256([]byte(si))
	sig, err := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, d[:])
	if err != nil {
		t.Fatal(err)
	}
	if s := mcpInitializeStatus(e, si+"."+base64.RawURLEncoding.EncodeToString(sig)); s != http.StatusUnauthorized {
		t.Fatalf("ghost kid = %d, want 401", s)
	}
	idp.mu.Lock()
	fetches = idp.jwksFetches
	idp.mu.Unlock()
	if fetches != 2 {
		t.Fatalf("ghost kid triggered fetch #%d — the budget is not enforced", fetches)
	}
}

// TestMCPOIDCCrossOrgReplay: a token mapping to an org-A (default org)
// user NEVER reads org B — the org-B project is the byte-identical
// no-leak 404, indistinguishable from a project that never existed.
func TestMCPOIDCCrossOrgReplay(t *testing.T) {
	t.Parallel()
	idp := newJwksIdp(t)
	e := newMCPOIDCEnv(t, idp, "")
	apiCreateUserWithEmail(t, e, "mcp.orga", "orga@example.com", "password-one")
	ctx := context.Background()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("org seed: %v", err)
		}
	}
	must(`INSERT INTO orgs (id, slug, name, created_at) VALUES ('org_itb', 'it-b', 'IT Org B', 0)`)
	must(`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('proj_itb_1', 'org_itb', 'itb', 'ITB', 1)`)

	// Seed an IN-ORG project via the API (the admin token stamps the
	// default org — org A from the token's perspective).
	if s, _, _ := e.admin("POST", "/api/v1/projects", jsonBody(t, map[string]any{"name": "orga-home"})); s != http.StatusCreated {
		t.Fatalf("seed org-A project = %d", s)
	}

	tok := idp.mint(t, "sub-orga", "orga@example.com", nil)
	// The handshake itself passes (the credential is valid)…
	if s := mcpInitializeStatus(e, tok); s != http.StatusOK {
		t.Fatalf("org-A user initialize = %d, want 200", s)
	}
	// …the IN-ORG project answers on the data plane…
	if s, raw := func() (int, []byte) {
		req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/projects/orga-home/testruns", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, b
	}(); s != http.StatusOK {
		t.Fatalf("in-org project = %d: %s (the org floor must reach it)", s, raw)
	}
	// …and org B's project is the no-leak project 404 — never 403, never
	// data: a token for org A does not read org B, and cannot even learn
	// the project exists.
	fSt, fRaw := e.rawCall(t, "GET", "/api/v1/projects/proj_itb_1/testruns", tok, "")
	if fSt != http.StatusNotFound {
		t.Fatalf("foreign-org project = %d: %s — want the no-leak 404", fSt, fRaw)
	}
	var noLeak map[string]any
	if err := json.Unmarshal(fRaw, &noLeak); err != nil || noLeak["error"] != "project-not-found" {
		t.Fatalf("cross-org 404 is not the middleware's no-leak shape: %s", fRaw)
	}
}

// TestMCPOIDCScopeParity: the mapped user's tool calls enforce the
// API's own scopes — a viewer's JWT gets the same 403 missing-scope
// refusal a viewer's PAT gets (no new permission model).
func TestMCPOIDCScopeParity(t *testing.T) {
	t.Parallel()
	idp := newJwksIdp(t)
	e := newMCPOIDCEnv(t, idp, "")
	seedProj(t, e.dbh, "alpha")
	uid := apiCreateUserWithEmail(t, e, "mcp.viewer", "viewer@example.com", "password-one")
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	tok := idp.mint(t, "sub-viewer", "viewer@example.com", nil)

	mcpCall := func(tool string, args map[string]any) *mcp.CallToolResult {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		c, err := client.NewStreamableHttpClient(e.ts.URL+"/mcp",
			transport.WithHTTPHeaders(map[string]string{"Authorization": "Bearer " + tok}))
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		var ireq mcp.InitializeRequest
		ireq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
		ireq.Params.ClientInfo = mcp.Implementation{Name: "testorama-oidc-it", Version: "0"}
		if _, err := c.Initialize(ctx, ireq); err != nil {
			t.Fatalf("initialize: %v", err)
		}
		res, err := c.CallTool(ctx, mcp.CallToolRequest{Params: mcp.CallToolParams{Name: tool, Arguments: args}})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	// Read passes (the org viewer floor).
	if res := mcpCall("list_testruns", map[string]any{"project": "alpha", "limit": 3}); res.IsError {
		t.Fatalf("viewer list_testruns failed: %+v", res.Content)
	}
	// Write is refused by the API's scope middleware — the same verdict
	// a viewer PAT receives.
	res := mcpCall("confirm_suggestion", map[string]any{"project": "alpha", "id": "s-none", "note": "it"})
	if !res.IsError {
		t.Fatalf("viewer confirm_suggestion unexpectedly succeeded: %+v", res.Content)
	}
	if txt := toolText(t, res); !strings.Contains(txt, "missing scope: triage:write") {
		t.Fatalf("JWT scope verdict differs from the PAT's: %s", txt)
	}
}

// TestMCPOIDCDisabledUser: disabling the mapped account takes effect
// on the NEXT /mcp request (the in-process cache invalidates at the
// mutation).
func TestMCPOIDCDisabledUser(t *testing.T) {
	t.Parallel()
	idp := newJwksIdp(t)
	e := newMCPOIDCEnv(t, idp, "")
	uid := apiCreateUserWithEmail(t, e, "mcp.dis", "dis@example.com", "password-one")
	tok := idp.mint(t, "sub-dis", "dis@example.com", nil)
	if s := mcpInitializeStatus(e, tok); s != http.StatusOK {
		t.Fatalf("before disable = %d, want 200", s)
	}
	if s, _, body := e.admin("PUT", "/api/v1/admin/users/"+uid,
		jsonBody(t, map[string]any{"disabled": true})); s != http.StatusOK {
		t.Fatalf("disable = %d %v", s, body)
	}
	if s := mcpInitializeStatus(e, tok); s != http.StatusUnauthorized {
		t.Fatalf("after disable = %d, want 401 (immediate)", s)
	}
}

// TestMCPOIDCIntrospectionFallback: opaque tokens resolve through the
// issuer's introspection endpoint; JWTs and Testorama-shaped tokens
// NEVER cross to it.
func TestMCPOIDCIntrospectionFallback(t *testing.T) {
	t.Parallel()
	idp := newJwksIdp(t)
	e := newMCPOIDCEnv(t, idp, "testorama-mcp")
	apiCreateUserWithEmail(t, e, "mcp.opa", "opa@example.com", "password-one")
	idp.mu.Lock()
	idp.introspect["it-opaque-live"] = map[string]any{"active": true, "sub": "sub-opa",
		"aud": "testorama", "iss": idp.ts.URL, "email": "opa@example.com", "email_verified": true}
	idp.introspect["it-opaque-dead"] = map[string]any{"active": false}
	idp.mu.Unlock()

	if s := mcpInitializeStatus(e, "it-opaque-live"); s != http.StatusOK {
		t.Fatalf("live opaque token = %d, want 200", s)
	}
	if s := mcpInitializeStatus(e, "it-opaque-dead"); s != http.StatusUnauthorized {
		t.Fatalf("inactive opaque token = %d, want 401", s)
	}
	// A JWT (refused locally — wrong audience) and a tor_ token never
	// reach the introspection endpoint.
	wrongAud := idp.mint(t, "sub-opa", "opa@example.com", func(c map[string]any) { c["aud"] = "other" })
	if s := mcpInitializeStatus(e, wrongAud); s != http.StatusUnauthorized {
		t.Fatalf("wrong-audience JWT = %d, want 401", s)
	}
	if s := mcpInitializeStatus(e, "tor_dead_token_0000000000000000000000"); s != http.StatusUnauthorized {
		t.Fatalf("dead tor_ token = %d, want 401", s)
	}
	idp.mu.Lock()
	calls := append([]string(nil), idp.introCalls...)
	idp.mu.Unlock()
	for _, c := range calls {
		if strings.Contains(c, ".") || strings.HasPrefix(c, "tor_") {
			t.Fatalf("internal/JWT-shaped token crossed to the issuer: %q", c)
		}
	}
	if len(calls) != 2 {
		t.Fatalf("introspection calls = %d (%v), want exactly the two opaque tokens", len(calls), calls)
	}
}

// TestMCPOIDCUnconfiguredLoopbackPosture: with the knobs unset, auth
// mode none keeps /mcp OPEN unauthenticated — the loopback/demo
// posture is pinned (slice-1 behavior, unchanged by this lane).
func TestMCPOIDCUnconfiguredLoopbackPosture(t *testing.T) {
	t.Parallel()
	e := newMCPEnv(t, func(c *config.Config) { c.AuthMode = config.AuthNone })
	if s := mcpInitializeStatus(e, ""); s != http.StatusOK {
		t.Fatalf("unconfigured none-mode /mcp = %d, want 200 (the loopback posture)", s)
	}
}
