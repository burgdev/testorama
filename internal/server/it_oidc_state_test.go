package server_test

// it_oidc_state_test.go — the sign-in state in the DATABASE at the server
// (openspec add-oidc-state-store, design §4): the wiring (P12: the row
// after the start, none after the callback), the replica at the server
// (P13: a FRESH provider over the same database takes the callback the
// first one's start minted), the replay (P14), the row is data (P9's
// `//host` leg) and the next bound (P10). The limiter-first and the
// disabled-bound-account laws are the jit pins' (it_oidc_provision_test.go).

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/server"
)

// envPepper is the pepper newMCPEnvOpts boots the auth env with
// (it_mcp_test.go's KeyPepper literal): the FRESH provider of P13 must
// seal and open under the same one, as a second replica sharing
// TESTORAMA_KEY_PEPPER would.
const envPepper = "integration-pepper"

// flowRows counts the sign-in state table with plain SQL.
func flowRows(t *testing.T, e *authEnv) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(`SELECT COUNT(*) FROM oidc_flow_states`)).Scan(&n); err != nil {
		t.Fatalf("count oidc_flow_states: %v", err)
	}
	return n
}

// flowRow reads the one live row (state_hash, verifier, next_path).
func flowRow(t *testing.T, e *authEnv) (hash, verifier, next string) {
	t.Helper()
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT state_hash, verifier, next_path FROM oidc_flow_states`)).Scan(&hash, &verifier, &next); err != nil {
		t.Fatalf("read the flow row: %v", err)
	}
	return hash, verifier, next
}

// stateDigest is the row's key: the hex sha256 of the state value.
func stateDigest(state string) string {
	sum := sha256.Sum256([]byte(state))
	return hex.EncodeToString(sum[:])
}

// landingParams parses the callback's /login redirect into its query.
func landingParams(t *testing.T, resp *http.Response) url.Values {
	t.Helper()
	loc := resp.Header.Get("Location")
	if !strings.HasPrefix(loc, "/login?") {
		t.Fatalf("callback redirect = %q, want the /login door", loc)
	}
	q, err := url.ParseQuery(strings.TrimPrefix(loc, "/login?"))
	if err != nil {
		t.Fatal(err)
	}
	return q
}

// TestOIDCStateRowIsTheFlow (P12, the wiring): after the start the table
// holds exactly one row — keyed by the cookie's digest, never the cookie,
// carrying the sanitized next path and a sealed verifier — and after the
// callback none; the sign-in completes.
func TestOIDCStateRowIsTheFlow(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	au, stateCookie := oidcStart(t, e, "/next-path")
	if n := flowRows(t, e); n != 1 {
		t.Fatalf("rows after the start = %d, want 1 (the flow is a database row)", n)
	}
	hash, verifier, next := flowRow(t, e)
	if hash != stateDigest(stateCookie) || hash == stateCookie {
		t.Fatalf("the row's key is not the digest of the cookie: %q", hash)
	}
	if next != "/next-path" {
		t.Fatalf("next_path = %q, want /next-path", next)
	}
	raw, err := base64.RawURLEncoding.DecodeString(verifier)
	if err != nil || len(raw) != 12+43+16 {
		t.Fatalf("the verifier column is not a seal (12 + 43 + 16 bytes): %d bytes, %v", len(raw), err)
	}

	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp := oidcCallback(t, e, cb, stateCookie)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("callback = %d, want 302", resp.StatusCode)
	}
	if q := landingParams(t, resp); q.Get("sso") != "ok" || q.Get("next") != "/next-path" {
		t.Fatalf("landing params = %v, want sso=ok next=/next-path", q)
	}
	if n := flowRows(t, e); n != 0 {
		t.Fatalf("rows after the callback = %d, want 0 (the delete IS the claim)", n)
	}
	if token := sessionCookieFrom(t, resp); token == "" {
		t.Fatal("callback set no session cookie")
	}
}

// TestOIDCStateReplicaAtTheServer (P13): the start lands on the env's
// provider; a FRESH provider over the same database and pepper — another
// replica's, sharing nothing in memory — takes the callback: the sign-in
// completes and the row is gone.
func TestOIDCStateReplicaAtTheServer(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	au, stateCookie := oidcStart(t, e, "/after")
	server.SwapOIDCProvider(e.srv, auth.NewOIDCProvider(auth.OIDCConfig{
		IssuerURL: idp.issuer, ClientID: "testorama",
	}, auth.NewOIDCStateStore(e.dbh, []byte(envPepper))))

	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp := oidcCallback(t, e, cb, stateCookie)
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("callback on the fresh provider = %d, want 302", resp.StatusCode)
	}
	if q := landingParams(t, resp); q.Get("sso") != "ok" || q.Get("next") != "/after" {
		t.Fatalf("the fresh provider's landing = %v, want sso=ok next=/after", q)
	}
	if token := sessionCookieFrom(t, resp); token == "" {
		t.Fatal("the fresh provider's callback set no session cookie")
	}
	if n := flowRows(t, e); n != 0 {
		t.Fatalf("rows after the callback = %d, want 0", n)
	}
}

// TestOIDCStateReplayAtTheServer (P14): the same callback URL and cookie
// twice — the first lands sso=ok, the second sso=err&reason=state;
// exactly one session row and one user.login audit row exist.
func TestOIDCStateReplayAtTheServer(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	au, stateCookie := oidcStart(t, e, "")
	cb := oidcComplete(t, idp, au, "alice@example.com")
	first := oidcCallback(t, e, cb, stateCookie)
	if q := landingParams(t, first); q.Get("sso") != "ok" {
		t.Fatalf("the first callback landed %v, want sso=ok", q)
	}
	second := oidcCallback(t, e, cb, stateCookie)
	if q := landingParams(t, second); q.Get("sso") != "err" || q.Get("reason") != "state" {
		t.Fatalf("the replay landed %v, want sso=err reason=state", q)
	}
	var sessions int
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT COUNT(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.login = 'alice'`)).Scan(&sessions); err != nil || sessions != 1 {
		t.Fatalf("alice's sessions after the replay = %d (%v), want exactly 1", sessions, err)
	}
	logins := rowsFor(auditRows(t, e, 50), "user.login", "")
	if len(logins) != 1 {
		t.Fatalf("user.login audit rows = %d, want exactly 1 (no row for a replay)", len(logins))
	}
	failed := rowsFor(auditRows(t, e, 50), "user.login.failed", "")
	if len(failed) != 1 || failed[0]["after_map"].(map[string]any)["reason"] != "state" {
		t.Fatalf("the replay's failed row: %+v", failed)
	}
}

// TestOIDCStateRowIsData (P9's `//host` leg, M9c): a row shaped by hand —
// the next path replaced after the start, as a writer or a restore could
// — lands WITHOUT next: the read re-runs oidcNext.
func TestOIDCStateRowIsData(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	au, stateCookie := oidcStart(t, e, "/honest")
	if _, _, next := flowRow(t, e); next != "/honest" {
		t.Fatalf("next_path = %q before the tamper", next)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`UPDATE oidc_flow_states SET next_path = ? WHERE state_hash = ?`), "//evil.example.com/x", stateDigest(stateCookie)); err != nil {
		t.Fatal(err)
	}
	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp := oidcCallback(t, e, cb, stateCookie)
	q := landingParams(t, resp)
	if q.Get("sso") != "ok" || q.Has("next") {
		t.Fatalf("a tampered row landed %v — the read must re-sanitize the path (no next)", q)
	}
}

// TestOIDCNextBoundAtTheServer (P10): a ?next= past the bound is dropped
// at the start (nothing persisted, the landing carries no next); a base
// past the bound — an absurd Host header — is refused with 400 and
// writes no row.
func TestOIDCNextBoundAtTheServer(t *testing.T) {
	t.Parallel()
	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)

	long := "/" + strings.Repeat("n", auth.OIDCMaxNextBytes)
	au, stateCookie := oidcStart(t, e, long)
	if _, _, next := flowRow(t, e); next != "" {
		t.Fatalf("a %d-byte next was persisted: %q", len(long), next)
	}
	cb := oidcComplete(t, idp, au, "alice@example.com")
	if q := landingParams(t, oidcCallback(t, e, cb, stateCookie)); q.Get("sso") != "ok" || q.Has("next") {
		t.Fatalf("the landing for a too-long next = %v, want sso=ok without next", q)
	}

	// The absurd Host: the redirect URI the start would persist exceeds
	// the bound; the start answers 400 before anything is written.
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/auth/oidc/login", nil)
	req.Host = strings.Repeat("h", 2100)
	resp, err := noFollow().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drainBody(resp)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("a start under a %d-byte Host = %d, want 400", len(req.Host), resp.StatusCode)
	}
	if n := flowRows(t, e); n != 0 {
		t.Fatalf("the refused start left %d row(s)", n)
	}
}

// TestOIDCSealFailureIsLogged (the code review's D1): a row that does
// not open — a replica running another pepper — lands the one refusal
// shape (reason state) AND names its cause in the server log: one Warn
// line, carrying no byte of the state value. The capture is installed
// before the env boots (the server takes slog.Default() at construction);
// not parallel: the default logger is global.
func TestOIDCSealFailureIsLogged(t *testing.T) {
	out := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)
	au, stateCookie := oidcStart(t, e, "")
	server.SwapOIDCProvider(e.srv, auth.NewOIDCProvider(auth.OIDCConfig{
		IssuerURL: idp.issuer, ClientID: "testorama",
	}, auth.NewOIDCStateStore(e.dbh, []byte("another-pepper"))))

	cb := oidcComplete(t, idp, au, "alice@example.com")
	resp := oidcCallback(t, e, cb, stateCookie)
	if q := landingParams(t, resp); q.Get("sso") != "err" || q.Get("reason") != "state" {
		t.Fatalf("an unopenable flow landed %v, want sso=err reason=state (the one refusal shape)", q)
	}
	if n := flowRows(t, e); n != 0 {
		t.Fatalf("the unopenable row survived: %d", n)
	}
	logged := out.String()
	if !strings.Contains(logged, "the flow state does not open") {
		t.Fatal("the seal failure reached no server log line — an operator with two peppers would read nothing")
	}
	if strings.Contains(logged, stateCookie) {
		t.Fatalf("the state value reached the server log:\n%s", strings.Join(linesWithText(logged, stateCookie), "\n"))
	}
	if secret := secretShape.FindString(logged); secret != "" {
		t.Fatalf("a minted secret's shape reached the server log: %s", secret)
	}
}

// TestOIDCStateStoreFailureAtTheServer: the store's failure class at
// both seams — the handlers answer the logged 500, never a discovery or
// a state shape (the seam: the table dropped under the running server) —
// and no logged line carries a minted secret's shape (the code review's
// D3 at the server: the handlers log the store's error texts); not
// parallel: the default logger is global.
func TestOIDCStateStoreFailureAtTheServer(t *testing.T) {
	out := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	idp := newIdpStub(t)
	e := newOIDCEnv(t, idp)
	if _, err := e.dbh.Write.ExecContext(t.Context(), `DROP TABLE oidc_flow_states`); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/auth/oidc/login", nil)
	resp, err := noFollow().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := drainBodyJSON(t, resp)
	if resp.StatusCode != http.StatusInternalServerError || body["error"] != "internal" {
		t.Fatalf("the start over a dropped table = %d %v, want the opaque 500", resp.StatusCode, body)
	}
	// The callback: a state+cookie pair the store cannot look up.
	cb := &url.URL{Path: "/api/v1/auth/oidc/callback", RawQuery: "code=x&state=s"}
	if resp := oidcCallback(t, e, cb, "s"); resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("the callback over a dropped table = %d, want the opaque 500", resp.StatusCode)
	}
	// Both seams logged their lines (the seam's own and writeErr's); none
	// carries a minted secret's shape.
	logged := out.String()
	if !strings.Contains(logged, "oidc state store failed at the sign-in start") || !strings.Contains(logged, "oidc state store failed at the callback") {
		t.Fatalf("the two seams' lines are missing from the server log:\n%s", logged)
	}
	if secret := secretShape.FindString(logged); secret != "" {
		t.Fatalf("a minted secret's shape reached the server log: %s", secret)
	}
}

// syncBuffer serializes writes to a log buffer (slog handlers may log from
// any goroutine).
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// secretShape is a minted flow secret's shape on the wire: a 43-char
// base64url run (auth.randomURL(32)). No server log line may carry one.
var secretShape = regexp.MustCompile(`[A-Za-z0-9_-]{43}`)

// linesWithText returns the logged lines containing s (bounded).
func linesWithText(logged, s string) []string {
	var out []string
	for _, l := range strings.Split(logged, "\n") {
		if strings.Contains(l, s) && len(out) < 5 {
			out = append(out, "  "+strings.TrimSpace(l))
		}
	}
	return out
}

// drainBodyJSON drains a response and decodes its JSON body (e.call's
// shape, for a raw request that needs its own Host or no redirect).
func drainBodyJSON(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	raw, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("read the body: %v", err)
	}
	var body map[string]any
	if strings.Contains(resp.Header.Get("Content-Type"), "json") {
		_ = json.Unmarshal(raw, &body)
	}
	return body
}
