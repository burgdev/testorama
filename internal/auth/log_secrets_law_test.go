// log_secrets_law_test.go — the LOG-OUTPUT half of the secrets law
// (openspec add-security-gates tasks 6.5/8.13): a test that tokens and
// passwords never appear in log output. The at-rest half (hash-only,
// never ULID-shaped) is pinned by secrets_class_law_test.go; this file
// pins the wire-to-log seam — every token-bearing path (mint, login
// success and failure, authenticate, revoke, middleware denials) runs
// with a capturing slog handler, and NONE of the live secrets may
// surface in the stream.
//
// The capturing logger is installed as the package default BEFORE the
// stores are built (constructors capture slog.Default()); the
// middleware receives it explicitly like production wiring does.
package auth

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/model"
)

// syncBuffer serializes handler writes (slog handlers may log from any
// goroutine; the auth paths here are sequential, but the law must not
// depend on that).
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

// TestTokensAndPasswordsNeverLogged runs the token-bearing surface with
// a capturing logger and asserts none of the live secrets — session
// token, API-key token, PAT token, admin token, the real password, the
// wrong password, a bogus probe token — ever reach the log stream.
// The one legal shape is the token PREFIX in guidance prose ("Bearer
// tor_…"), so raw `tor_` bodies are checked as prefixes + hex payloads,
// never a blanket "tor_" ban.
func TestTokensAndPasswordsNeverLogged(t *testing.T) {
	out := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	d := testDB(t)
	pepper := []byte("log-law-pepper")
	ctx := context.Background()

	// --- the user + login surface ------------------------------------
	// The fixtures are deliberately-fake secrets: distinctive strings the
	// log-law test hunts in captured output (gitleaks scans fixtures by
	// exact path only — none listed for this one).
	const (
		realPassword  = "Correct-Horse-9xy-LAW"
		wrongPassword = "Wr0ng-Passw0rd-Zz9-LAW"
		probeBadToken = "tor_bogus_probe_loglaw_0000000000000000000" //nolint:gosec // G101: a fixture token for the local test server, deliberately credential-shaped: a bogus probe the stores must refuse and the log law must keep out of every output; never deployed (fix-lint-gosec, R-LG-9)
		adminPlainTok = "tor_admin_loglaw_0123456789abcdefghijklmnop"
	)
	users := NewUserStore(d)
	owner, err := users.CreateUser(ctx, NewUser{
		Org: model.DefaultOrgID, Login: "log.law.owner", Password: realPassword, OrgRole: OrgOwner,
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := NewSessionStore(d, pepper, users, 0)

	// Successful login (mints the session token), wrong-password and
	// unknown-login failures (the timing-dummy paths), and both
	// authenticate shapes.
	sessTok, _, _, err := sessions.Login(ctx, "", "log.law.owner", realPassword, "log-law-test", SessionDeliveryCookie)
	if err != nil || sessTok == "" {
		t.Fatalf("login: %v (has token: %v)", err, sessTok != "")
	}
	_, _, _, _ = sessions.Login(ctx, "", "log.law.owner", wrongPassword, "", SessionDeliveryCookie)
	_, _, _, _ = sessions.Login(ctx, "", "ghost.login.law", realPassword, "", SessionDeliveryCookie)
	if p := sessions.Authenticate(ctx, sessTok); p == nil {
		t.Fatal("minted session token stopped authenticating")
	}
	_ = sessions.Authenticate(ctx, probeBadToken)
	if _, err := sessions.RevokeAllForUser(ctx, owner.ID, ""); err != nil {
		t.Fatal(err)
	}

	// --- the key + PAT surface ---------------------------------------
	keys := NewKeyStore(d, pepper)
	keyTok, _, err := keys.Create(ctx, NewKey{
		Org: model.DefaultOrgID, Name: "ci", Projects: []string{"law-proj"},
		Scopes: []string{"results:write"}, CreatedBy: "admin",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rec := keys.Authenticate(keyTok); rec == nil {
		t.Fatal("minted key token stopped authenticating")
	}
	_ = keys.Authenticate(probeBadToken)
	principal, err := users.PrincipalFor(ctx, owner.ID)
	if err != nil || principal == nil {
		t.Fatalf("principal: %v %v", principal, err)
	}
	patTok, _, err := keys.MintPAT(ctx, principal, "log-law-pat", []string{"results:write"}, []string{"law-proj"})
	if err != nil {
		t.Fatal(err)
	}

	// --- the middleware surface (production wiring shape) ------------
	digest, err := BootstrapAdmin(ctx, adminPlainTok, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	// A key row carrying GARBAGE scopes (planted by direct SQL — Create
	// validates, but the parser must still hold against stored rot):
	// its authentication runs the middleware's ONE refusal log path, so
	// the capture provably sees real auth log output.
	badTok, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO api_keys (id, org_id, name, key_hash, prefix, projects, scopes, created_by, created_at, version)
		 VALUES (?, ?, 'law-bad', ?, '', '[]', '["not a scope"]', 'law', ?, 1)`),
		"key_lawbad_0001", model.DefaultOrgID, HashToken(pepper, badTok), Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	mw := NewMiddleware(MiddlewareConfig{
		Mode: ModeKeys, AdminHash: digest,
		Store: keys, Sessions: sessions,
		Log: slog.Default(), // the capturing logger
		// The deny-audit seam (add-security-gates 6.5): every 403 the
		// middleware answers lands as an authz.deny row — the LAW
		// extension below reads every row back and asserts the secrets
		// never reach the AUDIT plane either (log output alone is half
		// the law).
		DenyAudit: NewAuditWriter(dbqueries.NewRebind(d.Write, d.Rebind)),
	})
	h := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	fire := func(name, token, method, path string) {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code == http.StatusInternalServerError {
			t.Fatalf("%s: 500 through the middleware", name)
		}
	}
	fire("admin token read", adminPlainTok, http.MethodGet, "/api/v1/projects")
	fire("session token read", sessTok, http.MethodGet, "/api/v1/projects")
	fire("key token read", keyTok, http.MethodGet, "/api/v1/projects")
	fire("PAT token read", patTok, http.MethodGet, "/api/v1/projects")
	fire("bogus token", probeBadToken, http.MethodGet, "/api/v1/projects")
	fire("stored-rot key", badTok, http.MethodGet, "/api/v1/projects") // logs the refusal (key id, never the token)
	fire("no token", "", http.MethodGet, "/api/v1/projects")
	// The key-in-query-string refusal (the one path that WARNED about
	// tokens near logs — its message must stay guidance prose).
	fire("key in query string", keyTok, http.MethodGet, "/api/v1/projects?api_key="+keyTok)
	// The AUTHZ-DENY lanes (add-security-gates 6.5): the scope 403s now
	// write audit rows — drive them with the key-in-query-string probe
	// OFF (path only) so the rows themselves join the LAW hunt below.
	// keyTok carries results:write ONLY: the results READ plane 403s
	// (missing scope), the /api/v1/status admin plane 403s (star gate).
	fire("write-scope key read deny", keyTok, http.MethodGet, "/api/v1/projects/law-proj/results")
	fire("read-scope key admin deny", keyTok, http.MethodGet, "/api/v1/status")

	// --- THE LAW ------------------------------------------------------
	logged := out.String()
	secrets := map[string]string{
		"session token":   sessTok,
		"api-key token":   keyTok,
		"PAT token":       patTok,
		"admin token":     adminPlainTok,
		"real password":   realPassword,
		"wrong password":  wrongPassword,
		"probe bad token": probeBadToken,
		"rot-row token":   badTok,
	}
	for name, secret := range secrets {
		if strings.Contains(logged, secret) {
			t.Errorf("LAW VIOLATION: the %s appears verbatim in log output:\n%s", name,
				strings.Join(linesWith(logged, secret), "\n"))
		}
	}
	if logged == "" {
		t.Fatal("the capturing logger saw nothing — the test exercised no log path; make it real")
	}

	// --- THE LAW, audit half (6.5 extension) ----------------------------
	// The deny rows are the newest thing in audit_log: read them ALL back
	// and hunt the same secrets there. A 403 carrying the refused token
	// (or the query string of a key-in-query-string probe) into its audit
	// row would be the same leak with a longer shelf life (180 days).
	audit := mw.cfg.DenyAudit.(*AuditWriter)
	rows, err := audit.List(ctx, "", 64, 0)
	if err != nil {
		t.Fatal(err)
	}
	seenDeny := false
	var auditAll strings.Builder
	for _, row := range rows {
		auditAll.WriteString(row.Actor + " " + row.Action + " " + row.Target + " " + row.Before + " " + row.After + "\n")
		if row.Action == AuditAuthzDeny {
			seenDeny = true
			if row.SourceIP == "" {
				t.Errorf("authz.deny row without a source ip: %+v", row)
			}
		}
	}
	if !seenDeny {
		t.Fatal("no authz.deny rows recorded — the deny-lane fires above wrote nothing; make the test real")
	}
	for name, secret := range secrets {
		if strings.Contains(auditAll.String(), secret) {
			t.Errorf("LAW VIOLATION: the %s appears verbatim in audit rows:\n%s", name,
				strings.Join(linesWith(auditAll.String(), secret), "\n"))
		}
	}
}

// linesWith returns the logged lines containing s (bounded, for the
// failure message).
func linesWith(logged, s string) []string {
	var out []string
	for _, l := range strings.Split(logged, "\n") {
		if strings.Contains(l, s) && len(out) < 5 {
			out = append(out, "  "+strings.TrimSpace(l))
		}
	}
	return out
}

// TestOIDCFlowSecretsNeverLogged is the log law's OIDC leg (openspec
// add-oidc-state-store, P8): through a sign-in start, a successful
// redemption, every refusal (the binding, a replay, an unknown state, an
// expired flow, a foreign issuer) and the store failures (a closed
// database; a table gone under the store, so the put's own statements
// fail), neither a minted PKCE verifier nor a state value ever reaches
// the log stream — AND never the TEXT of an error the store or the
// provider returns: the handlers log those texts (the two seams' Error
// lines and writeErr's), so the law is asserted on every returned error
// at the seams (M8b: a store error carrying the record reds here), not
// only on the stream.
func TestOIDCFlowSecretsNeverLogged(t *testing.T) {
	out := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	// The capture's sentinel: one line of the test's own proves the
	// handler is live — the provider and its store log NOTHING on the
	// paths below by design, so an otherwise-empty stream is the law
	// holding, not a dead capture.
	const sentinel = "oidc-log-law-leg-started"
	slog.Default().Info(sentinel)

	st := newStubIssuer(t)
	ctx := context.Background()
	const cbURI = "http://rp.example.com/cb"
	p, d := newTestProvider(t, st)

	// Learn one minted verifier through the store (the take consumes that
	// flow; its verifier is a real minted secret the law covers).
	secrets := map[string]string{}
	learned, err := p.StartLogin(ctx, cbURI, "", "10.0.0.1")
	checkErr := func(where string, err error) {
		t.Helper()
		if err == nil {
			return
		}
		text := err.Error()
		for name, secret := range secrets {
			if secret != "" && strings.Contains(text, secret) {
				t.Errorf("LAW VIOLATION at %s: the %s appears in the error the seams log: %s", where, name, linesWith(text, secret)[0])
			}
		}
		if re := secretShape.FindString(text); re != "" {
			t.Errorf("LAW VIOLATION at %s: the error the seams log carries a minted secret's shape (%s): %s", where, re, text)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	learnedRec, claimed, err := p.store.Take(ctx, OIDCStateDigest(learned.State))
	if err != nil || !claimed {
		t.Fatalf("learning take: claimed %v err %v", claimed, err)
	}
	secrets["state value"] = learned.State
	secrets["PKCE verifier"] = learnedRec.Verifier

	// A start, a success, the refusals — every returned error read.
	login, err := p.StartLogin(ctx, cbURI, "/next", "10.0.0.2")
	checkErr("the start", err)
	if err != nil {
		t.Fatal(err)
	}
	secrets["state value (second flow)"] = login.State
	cb := authorizeHop(t, st, login)
	_, err = p.Redeem(ctx, cb.Query().Get("state"), login.State, cb.Query().Get("code"))
	checkErr("the success", err)
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Redeem(ctx, cb.Query().Get("state"), login.State, cb.Query().Get("code")) // the replay
	checkErr("the replay", err)
	_, err = p.Redeem(ctx, cb.Query().Get("state"), "another-cookie", cb.Query().Get("code")) // the binding
	checkErr("the binding", err)
	_, err = p.Redeem(ctx, "forged-state", "forged-state", "code") // unknown
	checkErr("the unknown state", err)
	// An expired flow (the Now seam).
	old := Now
	Now = func() time.Time { return time.Now().UTC().Add(-time.Hour) }
	expired, err := p.StartLogin(ctx, cbURI, "", "10.0.0.3") // minted "an hour ago": expired on the clock
	Now = old
	checkErr("the expired start", err)
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Redeem(ctx, expired.State, expired.State, "code")
	checkErr("the expired flow", err)
	// A foreign issuer's row.
	_, _, err = NewOIDCStateStore(d, testPepper).Put(ctx, OIDCFlowRecord{
		StateHash: OIDCStateDigest("foreign-state"), Issuer: "https://other.example.com", RedirectURI: cbURI,
		Verifier: "foreign-verifier", ClientIP: "10.0.0.4", CreatedAt: Now().UnixMilli(), ExpiresAt: Now().Add(time.Minute).UnixMilli(),
	}, oidcPerIPFlows, maxPendingFlows)
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Redeem(ctx, "foreign-state", "foreign-state", "code")
	checkErr("the foreign issuer", err)
	// A closed store: the start's and the redeem's errors.
	d2 := testDB(t)
	closed := NewOIDCProvider(OIDCConfig{IssuerURL: st.issuer, ClientID: "testorama", HTTPClient: st.srv.Client(), Timeout: 5 * time.Second}, NewOIDCStateStore(d2, testPepper))
	_ = d2.Close() // a read-side pool close the test owns: no reader for its error (fix-lint-gosec, R-LG-2)
	_, err = closed.StartLogin(ctx, cbURI, "", "10.0.0.5")
	checkErr("the closed store's start", err)
	_, err = closed.Redeem(ctx, "s", "s", "c")
	checkErr("the closed store's redeem", err)
	// A table gone under the store: the put's own statements fail — the
	// seam where a record could ride an error's text (M8b).
	d3 := testDB(t)
	if _, err := d3.Write.ExecContext(ctx, `DROP TABLE oidc_flow_states`); err != nil {
		t.Fatal(err)
	}
	gone := NewOIDCProvider(OIDCConfig{IssuerURL: st.issuer, ClientID: "testorama", HTTPClient: st.srv.Client(), Timeout: 5 * time.Second}, NewOIDCStateStore(d3, testPepper))
	_, err = gone.StartLogin(ctx, cbURI, "", "10.0.0.6")
	checkErr("the gone table's start", err)
	if err == nil || !errors.Is(err, ErrOIDCStore) {
		t.Fatalf("the gone table's start = %v, want ErrOIDCStore", err)
	}
	// The store's own error for a KNOWN record: the record's verifier
	// never rides the text.
	known := rec("known-verifier", "10.0.0.7", time.Minute)
	known.Verifier = "known-verifier-0123456789abcdefghijklmnopqrstuv"
	_, _, err = NewOIDCStateStore(d3, testPepper).Put(ctx, known, oidcPerIPFlows, maxPendingFlows)
	checkErr("the known record's put", err)
	if err == nil {
		t.Fatal("the put over a gone table succeeded")
	}
	// A row that does not open (another pepper): the redeem's error.
	other := NewOIDCProvider(OIDCConfig{IssuerURL: st.issuer, ClientID: "testorama", HTTPClient: st.srv.Client(), Timeout: 5 * time.Second}, NewOIDCStateStore(d, []byte("another-pepper")))
	unopenable, err := p.StartLogin(ctx, cbURI, "", "10.0.0.8")
	checkErr("the unopenable start", err)
	if err != nil {
		t.Fatal(err)
	}
	secrets["state value (unopenable flow)"] = unopenable.State
	_, err = other.Redeem(ctx, unopenable.State, unopenable.State, "code")
	checkErr("the unopenable redeem", err)

	logged := out.String()
	if !strings.Contains(logged, sentinel) {
		t.Fatal("the capturing handler is not live — the leg proved nothing")
	}
	for name, secret := range secrets {
		if secret != "" && strings.Contains(logged, secret) {
			t.Errorf("LAW VIOLATION: the %s appears verbatim in the log stream:\n%s", name,
				strings.Join(linesWith(logged, secret), "\n"))
		}
	}
}

// secretShape is a minted flow secret's shape on the wire: a 43-char
// base64url run (randomURL(32)). No error the store returns may carry one.
var secretShape = regexp.MustCompile(`[A-Za-z0-9_-]{43}`)
