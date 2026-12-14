// login_test.go — the login/logout/whoami lane (openspec add-cli-login)
// against an in-process fake of the user plane: the session flow (the
// password makes exactly one trip and NEVER lands in the store), the
// --pat flow (mint through the session, drop the bootstrap session,
// store the PAT), the honest refusals (auth mode none 503, 401, bad
// URL), logout's session revocation vs the PAT clear-with-note, and
// whoami's resolution report (flag > env > stored; a stored token never
// travels to a different server).
package full

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/commands"
)

// fakeUserPlane implements just the user-plane endpoints the CLI lane
// touches, recording every request (method, path, bearer, body).
type fakeUserPlane struct {
	mu       sync.Mutex
	requests []string // "POST /api/v1/auth/login bearer=… body=…"

	// scripted responses
	loginStatus int
	loginBody   string
	meBody      string
	meStatus    int
	patStatus   int
	patBody     string
}

func newFakeUserPlane() *fakeUserPlane {
	return &fakeUserPlane{
		loginStatus: http.StatusOK,
		loginBody:   `{"token":"tor_sess_1","expires_at":1796295389591,"user":{"id":"u1","login":"dev.one","display_name":"Dev One","email":"dev@example.test"}}`,
		meBody:      `{"data":{"user":{"id":"u1","login":"dev.one","display_name":"Dev One","email":"dev@example.test","is_admin":false},"global_admin":false,"groups":[{"id":"g1","name":"platform"}],"projects":[{"project":"acme","roles":["maintainer"],"scopes":["read:*"],"bypasses_standing_filters":true}]}}`,
		meStatus:    http.StatusOK,
		patStatus:   http.StatusCreated,
		patBody:     `{"data":{"id":"k9","name":"laptop"},"token":"tor_pat_9"}`,
	}
}

func (f *fakeUserPlane) record(r *http.Request, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	bearer := r.Header.Get("Authorization")
	if bearer == "" {
		bearer = "-"
	}
	f.requests = append(f.requests, fmt.Sprintf("%s %s bearer=%s body=%s", r.Method, r.URL.Path, bearer, body))
}

func (f *fakeUserPlane) requests_() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.requests...)
}

func (f *fakeUserPlane) hasRequest(fragment string) bool {
	for _, r := range f.requests_() {
		if strings.Contains(r, fragment) {
			return true
		}
	}
	return false
}

func (f *fakeUserPlane) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body := ""
	if r.Body != nil {
		b := new(bytes.Buffer)
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
	}
	f.record(r, body)
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == "POST" && r.URL.Path == "/api/v1/auth/login":
		w.WriteHeader(f.loginStatus)
		_, _ = w.Write([]byte(f.loginBody))
	case r.Method == "POST" && r.URL.Path == "/api/v1/me/tokens":
		if r.Header.Get("Authorization") != "Bearer tor_sess_1" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"status":400,"error":"no-login-session","message":"personal tokens need a login session"}`))
			return
		}
		w.WriteHeader(f.patStatus)
		_, _ = w.Write([]byte(f.patBody))
	case r.Method == "POST" && r.URL.Path == "/api/v1/auth/logout":
		w.WriteHeader(http.StatusNoContent)
	case r.Method == "GET" && r.URL.Path == "/api/v1/me":
		if f.meStatus == 0 {
			f.meStatus = http.StatusOK
		}
		w.WriteHeader(f.meStatus)
		_, _ = w.Write([]byte(f.meBody))
	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"status":404,"error":"not-found","message":"no such route"}`))
	}
}

// loginTestEnv wires the store at a temp path and returns it.
func loginTestEnv(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "cli.json")
	t.Setenv("TESTORAMA_CLI_STATE", p)
	return p
}

func loadStore(t *testing.T) *commands.StoredCredential {
	t.Helper()
	sc, warn := commands.LoadStoredCredential()
	if sc == nil {
		t.Fatalf("no stored credential (warn=%q)", warn)
	}
	return sc
}

func storeStat(t *testing.T, p string) os.FileInfo {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatalf("store missing: %v", err)
	}
	return fi
}

func TestLoginSessionFlow(t *testing.T) {
	store := loginTestEnv(t)
	fake := newFakeUserPlane()
	ts := httptest.NewServer(fake)
	defer ts.Close()

	var out bytes.Buffer
	err := runLogin(loginOptions{
		apiURL: ts.URL, login: "dev.one", password: "s3cret!",
		sessionName: "cli-test", out: &out,
	})
	if err != nil {
		t.Fatalf("runLogin: %v", err)
	}

	// The password made exactly one trip — inside the login request —
	// and the store holds a TOKEN, never the password.
	if !fake.hasRequest("POST /api/v1/auth/login bearer=- body=") ||
		!fake.hasRequest(`"password":"s3cret!"`) {
		t.Errorf("login request missing/malformed: %v", fake.requests_())
	}
	sc := loadStore(t)
	if sc.Kind != commands.CredKindSession || sc.Token != "tor_sess_1" {
		t.Errorf("stored credential = %+v, want session tor_sess_1", sc)
	}
	if sc.APIURL != ts.URL || sc.Login != "dev.one" || sc.Name != "cli-test" || sc.ExpiresAt != 1796295389591 {
		t.Errorf("stored credential metadata drifted: %+v", sc)
	}
	if fi := storeStat(t, store); fi.Mode().Perm() != 0o600 {
		t.Errorf("store mode = %v, want 0600", fi.Mode().Perm())
	}
	raw, _ := os.ReadFile(store) //nolint:gosec // G304: the test's own store: the path pinned through TESTORAMA_CLI_STATE, under t.TempDir() (fix-lint-gosec, R-LG-4)
	if strings.Contains(string(raw), "s3cret!") {
		t.Errorf("the password leaked into the store: %s", raw)
	}
	if s := out.String(); !strings.Contains(s, "logged in as dev.one") || !strings.Contains(s, "session") {
		t.Errorf("output missing the summary: %q", s)
	}
}

func TestLoginPATFlow(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	ts := httptest.NewServer(fake)
	defer ts.Close()

	var out bytes.Buffer
	err := runLogin(loginOptions{
		apiURL: ts.URL, login: "dev.one", password: "s3cret!",
		patName: "laptop", sessionName: "cli-test", out: &out,
	})
	if err != nil {
		t.Fatalf("runLogin --pat: %v", err)
	}

	// The mint rode the session bearer; the bootstrap session was
	// dropped after; the STORE holds the PAT, not the session token.
	if !fake.hasRequest("POST /api/v1/me/tokens bearer=Bearer tor_sess_1") {
		t.Errorf("PAT mint did not ride the session: %v", fake.requests_())
	}
	if !fake.hasRequest("POST /api/v1/auth/logout bearer=Bearer tor_sess_1") {
		t.Errorf("bootstrap session not dropped: %v", fake.requests_())
	}
	sc := loadStore(t)
	if sc.Kind != commands.CredKindPAT || sc.Token != "tor_pat_9" || sc.Name != "laptop" {
		t.Errorf("stored credential = %+v, want pat tor_pat_9 named laptop", sc)
	}
	if s := out.String(); !strings.Contains(s, "laptop") || !strings.Contains(s, "personal") {
		t.Errorf("output missing the PAT note: %q", s)
	}
}

func TestLoginAuthNoneRefusesHonestly(t *testing.T) {
	store := loginTestEnv(t)
	fake := newFakeUserPlane()
	fake.loginStatus = http.StatusServiceUnavailable
	fake.loginBody = `{"status":503,"error":"login-unavailable","message":"login is not active in auth mode none","guidance":"set auth.mode keys (or single-admin) and restart to use user login"}`
	ts := httptest.NewServer(fake)
	defer ts.Close()

	err := runLogin(loginOptions{apiURL: ts.URL, login: "dev.one", password: "x", sessionName: "cli", out: &bytes.Buffer{}})
	if err == nil || !strings.Contains(err.Error(), "auth mode none") {
		t.Fatalf("auth=none: err = %v, want the honest refusal", err)
	}
	if _, serr := os.Stat(store); !os.IsNotExist(serr) {
		t.Errorf("refused login still wrote a store at %s", store)
	}
}

func TestLoginBadCredentials(t *testing.T) {
	store := loginTestEnv(t)
	fake := newFakeUserPlane()
	fake.loginStatus = http.StatusUnauthorized
	fake.loginBody = `{"status":401,"error":"unauthorized","message":"login failed"}`
	ts := httptest.NewServer(fake)
	defer ts.Close()

	err := runLogin(loginOptions{apiURL: ts.URL, login: "dev.one", password: "wrong", sessionName: "cli", out: &bytes.Buffer{}})
	if err == nil || !strings.Contains(err.Error(), "login failed") {
		t.Fatalf("401: err = %v, want the login-failed wording", err)
	}
	if _, serr := os.Stat(store); !os.IsNotExist(serr) {
		t.Error("failed login still wrote a store")
	}
}

func TestLoginRateLimited(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	fake.loginStatus = http.StatusTooManyRequests
	fake.loginBody = `{"status":429,"error":"rate-limited","message":"too many login attempts"}`
	ts := httptest.NewServer(fake)
	defer ts.Close()

	err := runLogin(loginOptions{apiURL: ts.URL, login: "dev.one", password: "x", sessionName: "cli", out: &bytes.Buffer{}})
	if err == nil || !strings.Contains(err.Error(), "too many login attempts") {
		t.Fatalf("429: err = %v, want the rate-cap wording", err)
	}
}

func TestLoginURLValidation(t *testing.T) {
	loginTestEnv(t)
	err := runLogin(loginOptions{apiURL: "testorama.example.com", login: "a", password: "b", sessionName: "c", out: &bytes.Buffer{}})
	if err == nil || !strings.Contains(err.Error(), "http://") {
		t.Fatalf("scheme-less URL: err = %v, want a usage error naming the scheme", err)
	}
}

// recordedBody returns the recorded request body for one method+path
// (the fake logs "METHOD /path bearer=… body=…").
func recordedBody(t *testing.T, fake *fakeUserPlane, method, path string) string {
	t.Helper()
	prefix := method + " " + path + " "
	for _, r := range fake.requests_() {
		if strings.HasPrefix(r, prefix) {
			if i := strings.Index(r, " body="); i >= 0 {
				return r[i+len(" body="):]
			}
		}
	}
	t.Fatalf("no %s %s request recorded: %v", method, path, fake.requests_())
	return ""
}

// TestLoginControlBytesStayValidJSON pins the marshal-not-%q rule: a
// pasted control byte in the password must still produce a VALID JSON
// body (\u00NN), so the server answers with an auth verdict — not a
// 400 bad-json from \xNN escaping that hides the real outcome.
func TestLoginControlBytesStayValidJSON(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	ts := httptest.NewServer(fake)
	defer ts.Close()

	pw := "pa\x01ss\x1f!"
	if err := runLogin(loginOptions{
		apiURL: ts.URL, login: "dev.one", password: pw,
		sessionName: "cli-test", out: &bytes.Buffer{},
	}); err != nil {
		t.Fatalf("runLogin with control bytes: %v", err)
	}
	body := recordedBody(t, fake, "POST", "/api/v1/auth/login")
	var doc map[string]string
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("login body is not valid JSON (%v): %s", err, body)
	}
	if doc["password"] != pw {
		t.Errorf("login body password = %q, want the control bytes preserved", doc["password"])
	}
}

// TestLoginPATMintFailureDropsSession pins the orphan fix: a failed PAT
// mint must still drop the bootstrap session server-side — the login
// itself worked and the session is valid for ~30 days.
func TestLoginPATMintFailureDropsSession(t *testing.T) {
	store := loginTestEnv(t)
	fake := newFakeUserPlane()
	fake.patStatus = http.StatusInternalServerError
	fake.patBody = `{"status":500,"error":"internal","message":"mint failed"}`
	ts := httptest.NewServer(fake)
	defer ts.Close()

	err := runLogin(loginOptions{
		apiURL: ts.URL, login: "dev.one", password: "s3cret!",
		patName: "laptop", sessionName: "cli-test", out: &bytes.Buffer{},
	})
	if err == nil || !strings.Contains(err.Error(), "minting the personal token") {
		t.Fatalf("mint failure: err = %v, want the mint-failure wording", err)
	}
	if !fake.hasRequest("POST /api/v1/auth/logout bearer=Bearer tor_sess_1") {
		t.Errorf("failed mint orphaned the bootstrap session server-side: %v", fake.requests_())
	}
	if _, serr := os.Stat(store); !os.IsNotExist(serr) {
		t.Errorf("failed mint still wrote a store at %s", store)
	}
}

// TestLoginPATEmptyTokenDropsSession is the second mint-exit: the
// server answered 2xx but no key material — the session still must not
// be orphaned.
func TestLoginPATEmptyTokenDropsSession(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	fake.patBody = `{"data":{"id":"k9","name":"laptop"}}` // no "token"
	ts := httptest.NewServer(fake)
	defer ts.Close()

	err := runLogin(loginOptions{
		apiURL: ts.URL, login: "dev.one", password: "s3cret!",
		patName: "laptop", sessionName: "cli-test", out: &bytes.Buffer{},
	})
	if err == nil || !strings.Contains(err.Error(), "no key material") {
		t.Fatalf("empty PAT token: err = %v, want the no-key-material wording", err)
	}
	if !fake.hasRequest("POST /api/v1/auth/logout bearer=Bearer tor_sess_1") {
		t.Errorf("empty-token exit orphaned the bootstrap session: %v", fake.requests_())
	}
}

// TestTestoFinishNotesCorruptStore pins the seam fix: a corrupt store
// surfaces as a stderr note (exactly ONCE per invocation — the URL and
// key layers return the same note) instead of reading as "logged out".
func TestTestoFinishNotesCorruptStore(t *testing.T) {
	p := loginTestEnv(t)
	if err := os.WriteFile(p, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	stderr := captureStderr(t, func() {
		if err := (&testoEnv{}).finish(); err == nil {
			t.Error("finish with a corrupt store and no flags/env: want a usage error")
		}
	})
	if n := strings.Count(stderr, "corrupt login state ignored"); n != 1 {
		t.Errorf("corrupt-store note printed %d times, want exactly once: %q", n, stderr)
	}
	if !strings.Contains(stderr, p) {
		t.Errorf("stderr = %q, want the store path named", stderr)
	}
}

func TestLogoutRevokesSession(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	ts := httptest.NewServer(fake)
	defer ts.Close()
	if err := commands.SaveStoredCredential(&commands.StoredCredential{
		APIURL: ts.URL, Token: "tor_sess_1", Kind: commands.CredKindSession,
		Name: "cli-test", Login: "dev.one", CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := runLogout(&out); err != nil {
		t.Fatalf("runLogout: %v", err)
	}
	if !fake.hasRequest("POST /api/v1/auth/logout bearer=Bearer tor_sess_1") {
		t.Errorf("logout did not revoke the session: %v", fake.requests_())
	}
	if sc, _ := commands.LoadStoredCredential(); sc != nil {
		t.Error("logout left the store behind")
	}
	if s := out.String(); !strings.Contains(s, "revoked server-side") {
		t.Errorf("output missing the revocation note: %q", s)
	}
}

func TestLogoutPATClearsWithNote(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	ts := httptest.NewServer(fake)
	defer ts.Close()
	if err := commands.SaveStoredCredential(&commands.StoredCredential{
		APIURL: ts.URL, Token: "tor_pat_9", Kind: commands.CredKindPAT,
		Name: "laptop", Login: "dev.one", CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := runLogout(&out); err != nil {
		t.Fatalf("runLogout: %v", err)
	}
	// A PAT cannot revoke itself (the me/tokens plane needs a login
	// session) — logout must NOT call the server, only clear locally.
	if fake.hasRequest("/api/v1/") {
		t.Errorf("PAT logout touched the server: %v", fake.requests_())
	}
	if sc, _ := commands.LoadStoredCredential(); sc != nil {
		t.Error("logout left the store behind")
	}
	if s := out.String(); !strings.Contains(s, "laptop") || !strings.Contains(s, "until revoked") {
		t.Errorf("output missing the honest PAT note: %q", s)
	}
}

func TestLogoutNothingStored(t *testing.T) {
	loginTestEnv(t)
	var out bytes.Buffer
	if err := runLogout(&out); err != nil {
		t.Fatalf("runLogout (empty): %v", err)
	}
	if s := out.String(); !strings.Contains(s, "not logged in") {
		t.Errorf("empty logout output = %q", s)
	}
}

// captureStderr runs fn with os.Stderr redirected into a buffer.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	defer func() { os.Stderr = old }()
	done := make(chan string)
	go func() {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r)
		done <- buf.String()
	}()
	fn()
	_ = w.Close()
	return <-done
}

func TestWhoamiStoredLogin(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	ts := httptest.NewServer(fake)
	defer ts.Close()
	if err := commands.SaveStoredCredential(&commands.StoredCredential{
		APIURL: ts.URL, Token: "tor_sess_1", Kind: commands.CredKindSession,
		Name: "cli-test", Login: "dev.one", CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := runWhoami(whoamiOptions{out: &out}); err != nil {
		t.Fatalf("runWhoami: %v", err)
	}
	if !fake.hasRequest("GET /api/v1/me bearer=Bearer tor_sess_1") {
		t.Errorf("whoami did not use the stored token: %v", fake.requests_())
	}
	s := out.String()
	for _, want := range []string{"dev.one", "platform", "acme", "maintainer", "stored login (session)"} {
		if !strings.Contains(s, want) {
			t.Errorf("whoami output missing %q:\n%s", want, s)
		}
	}
}

func TestWhoamiFlagBeatsStored(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	ts := httptest.NewServer(fake)
	defer ts.Close()
	if err := commands.SaveStoredCredential(&commands.StoredCredential{
		APIURL: "http://elsewhere:9999", Token: "tor_stored", Kind: commands.CredKindSession,
		CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	err := runWhoami(whoamiOptions{apiURL: ts.URL, apiKey: "tor_flag", urlFromFlag: true, keyFromFlag: true, out: &out})
	if err != nil {
		t.Fatalf("runWhoami: %v", err)
	}
	if !fake.hasRequest("GET /api/v1/me bearer=Bearer tor_flag") {
		t.Errorf("flag key did not win: %v", fake.requests_())
	}
	if s := out.String(); !strings.Contains(s, "from flag") {
		t.Errorf("output missing the flag source label:\n%s", s)
	}
}

func TestWhoamiEnvBeatsStored(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	ts := httptest.NewServer(fake)
	defer ts.Close()
	t.Setenv("TESTORAMA_API_URL", ts.URL)
	t.Setenv("TESTORAMA_API_KEY", "tor_env")
	if err := commands.SaveStoredCredential(&commands.StoredCredential{
		APIURL: "http://elsewhere:9999", Token: "tor_stored", Kind: commands.CredKindSession,
		CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	// Whoami's flag DEFAULTS carry the env (the family pattern), so the
	// options mirror exactly what the flag layer hands runWhoami.
	if err := runWhoami(whoamiOptions{
		apiURL: os.Getenv("TESTORAMA_API_URL"), apiKey: os.Getenv("TESTORAMA_API_KEY"),
		out: &out,
	}); err != nil {
		t.Fatalf("runWhoami: %v", err)
	}
	if !fake.hasRequest("GET /api/v1/me bearer=Bearer tor_env") {
		t.Errorf("env key did not win: %v", fake.requests_())
	}
	if s := out.String(); !strings.Contains(s, "env TESTORAMA_API_KEY") {
		t.Errorf("output missing the env source label:\n%s", s)
	}
}

func TestWhoamiMismatchSkipsStored(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	// A flat principal answers the keyless call (auth=none posture).
	fake.meBody = `{"data":{"kind":"anonymous","id":"anon","name":"anonymous","scopes":[],"projects":[]}}`
	ts := httptest.NewServer(fake)
	defer ts.Close()
	if err := commands.SaveStoredCredential(&commands.StoredCredential{
		APIURL: "http://elsewhere:9999", Token: "tor_stored", Kind: commands.CredKindSession,
		CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	stderr := captureStderr(t, func() {
		if err := runWhoami(whoamiOptions{apiURL: ts.URL, urlFromFlag: true, out: &out}); err != nil {
			t.Errorf("runWhoami: %v", err)
		}
	})
	// The stored token must NOT travel to the other server.
	if !fake.hasRequest("GET /api/v1/me bearer=-") {
		t.Errorf("stored token leaked to a different server: %v", fake.requests_())
	}
	if !strings.Contains(stderr, "skipped") || !strings.Contains(stderr, "elsewhere:9999") {
		t.Errorf("stderr = %q, want the honest skip note", stderr)
	}
	if s := out.String(); !strings.Contains(s, "anonymous") {
		t.Errorf("output missing the flat principal:\n%s", s)
	}
}

func TestWhoamiJSONVerbatim(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	ts := httptest.NewServer(fake)
	defer ts.Close()
	if err := commands.SaveStoredCredential(&commands.StoredCredential{
		APIURL: ts.URL, Token: "tor_sess_1", Kind: commands.CredKindSession, CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := runWhoami(whoamiOptions{jsonOut: true, out: &out}); err != nil {
		t.Fatalf("runWhoami -j: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("-j output is not the verbatim me document: %v\n%s", err, out.String())
	}
}

func TestWhoamiRejectedCredential(t *testing.T) {
	loginTestEnv(t)
	fake := newFakeUserPlane()
	fake.meStatus = http.StatusUnauthorized
	fake.meBody = `{"status":401,"error":"unauthorized","message":"no principal"}`
	ts := httptest.NewServer(fake)
	defer ts.Close()
	if err := commands.SaveStoredCredential(&commands.StoredCredential{
		APIURL: ts.URL, Token: "tor_dead", Kind: commands.CredKindSession, CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}

	err := runWhoami(whoamiOptions{out: &bytes.Buffer{}})
	if err == nil || !strings.Contains(err.Error(), "testo login") {
		t.Fatalf("rejected credential: err = %v, want re-login guidance", err)
	}
}

func TestWhoamiNotLoggedIn(t *testing.T) {
	loginTestEnv(t)
	err := runWhoami(whoamiOptions{out: &bytes.Buffer{}})
	if err == nil || !strings.Contains(err.Error(), "testo login") {
		t.Fatalf("not logged in: err = %v, want the login guidance", err)
	}
}
