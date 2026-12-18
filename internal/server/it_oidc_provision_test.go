package server_test

// it_oidc_provision_test.go — the single sign-on callback's
// just-in-time provisioning legs (openspec add-oidc-jit-provisioning,
// design §10): P1 the first sign-in creates the account, P2 the login
// fallback and its refusals, P3 the unverified law, P4 the duplicate
// still closed, P5 the disabled account refused on both paths, P6 the
// empty install, P7 the required-claim gate, one server leg of P8 (first
// match and the shapes), P10 re-application, P11 the pre-existing
// account named not changed, P12 the sticky hand through the admin API,
// P13 the last owner, P14 the suspension, P15 the flag, P16 the bearer
// lane, P22 one refusal shape, P23 the limiter first, P24 the absent
// claim. The store's own legs live in internal/auth (users_oidc_test.go).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

const jitRoleMap = "platform-admin=owner,team-*-admin=maintainer,team-*-dev=developer"

// withLoginClock installs a clock the test advances between sign-ins: the
// login plane's per-IP bucket (loginPerMin a minute, shared by start,
// callback and claim) never meets a test's sign-ins. auth.Now is the
// limiter's own input, read at each Allow; the offset is atomic (the
// handlers read it on their goroutines); the original returns on cleanup.
// Not a t.Parallel test's helper: the var is the package's.
func withLoginClock(t *testing.T) func() {
	t.Helper()
	orig := auth.Now
	var offset atomic.Int64
	auth.Now = func() time.Time { return orig().Add(time.Duration(offset.Load())) }
	t.Cleanup(func() { auth.Now = orig })
	return func() { offset.Add(int64(2 * time.Minute)) }
}

// newJITEnv is newMCPEnv with the login pair on the stub and the
// provisioning keys set by the caller.
func newJITEnv(t *testing.T, idp *idpStub, pol func(c *config.Config)) *authEnv {
	t.Helper()
	return newMCPEnv(t, func(c *config.Config) {
		c.OIDCIssuerURL = idp.issuer
		c.OIDCClientID = "testorama"
		c.OIDCScopes = nil
		if pol != nil {
			pol(c)
		}
	})
}

// newEmptyJITEnv is newJITEnv WITHOUT the first-user bootstrap absorber:
// the users table is empty (P6's install).
func newEmptyJITEnv(t *testing.T, idp *idpStub, pol func(c *config.Config)) *authEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, dir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(dir + "/objects")
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://" + dir + "/test.db", StorageURL: "fs://" + dir + "/objects",
		DiskCapRatio: 0.90, AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: adminToken,
		KeyPepper:     "integration-pepper",
		Limits:        config.Limits{MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20, MaxMultipartParts: 20000, ZipBombFactor: 10},
		OIDCIssuerURL: idp.issuer, OIDCClientID: "testorama",
	}
	if pol != nil {
		pol(cfg)
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true, DiskCapRatio: cfg.DiskCapRatio, Disk: ops.NewChecker(dir + "/objects")})
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{})
	t.Cleanup(func() { _ = d.Close() })
	ts := serveEnv(t, srv)
	return &authEnv{ts: ts, dbh: d, client: ts.Client(), t: t, srv: srv}
}

// ssoResult is one sign-in's outcome as the tests read it: the
// callback's status, the landing's Location, the sso flag and reason
// parsed from it, and the __Host-session cookie the callback set ("" when
// it set none). The response itself is drained and closed inside signIn.
type ssoResult struct {
	status   int
	location string
	ok       bool
	reason   string
	cookie   string
}

// outcome answers the landing's sso flag and reason.
func (r ssoResult) outcome() (bool, string) { return r.ok, r.reason }

// signIn drives one whole single sign-on as who (the stub's user — its
// email) with the extra authorize params: the login start, the stub's
// authorize, the callback (drained and closed, oidcCallback's own shape).
func signIn(t *testing.T, e *authEnv, idp *idpStub, who string, extra url.Values) ssoResult {
	t.Helper()
	au, cookie := oidcStart(t, e, "")
	cb := oidcCompleteAs(t, idp, au, who, extra)
	req, _ := http.NewRequest("GET", e.ts.URL+cb.RequestURI(), nil)
	req.AddCookie(&http.Cookie{Name: auth.OIDCStateCookie, Value: cookie}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp, err := noFollow().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer drainBody(resp)
	res := ssoResult{status: resp.StatusCode, location: resp.Header.Get("Location"), cookie: sessionCookieFrom(t, resp)}
	if u, perr := url.Parse(res.location); perr == nil {
		res.ok, res.reason = u.Query().Get("sso") == "ok", u.Query().Get("reason")
	}
	return res
}

// meFields answers /me for a session token as one flat map: the user
// object's fields (login, display_name, email, org_id, instance_admin)
// beside the data level's org_role — the door-collapsed role
// EffectiveAccess answers (a suspended membership reads "").
func meFields(t *testing.T, e *authEnv, token string) map[string]any {
	t.Helper()
	_, status, body := meUser(t, e, token)
	if status != http.StatusOK {
		t.Fatalf("/me = %d %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	u, _ := data["user"].(map[string]any)
	if u == nil {
		t.Fatalf("/me carries no user: %v", body)
	}
	out := map[string]any{}
	for k, v := range u {
		out[k] = v
	}
	for _, k := range []string{"org_role", "instance_admin"} {
		if v, ok := data[k]; ok {
			out[k] = v
		}
	}
	return out
}

// auditRows reads the audit surface (newest first) with every row's
// after-JSON decoded under "after_map".
func auditRows(t *testing.T, e *authEnv, limit int) []map[string]any {
	t.Helper()
	_, _, body := e.admin("GET", "/api/v1/admin/audit?limit="+strconv.Itoa(limit), nil)
	raw, _ := body["data"].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, r := range raw {
		m, _ := r.(map[string]any)
		if m == nil {
			continue
		}
		if after, ok := m["after"].(string); ok && after != "" {
			var dec map[string]any
			if json.Unmarshal([]byte(after), &dec) == nil {
				m["after_map"] = dec
			}
		}
		out = append(out, m)
	}
	return out
}

// rowsFor filters audit rows by action (and target when non-empty).
func rowsFor(rows []map[string]any, action, target string) []map[string]any {
	var out []map[string]any
	for _, r := range rows {
		if r["action"] != action {
			continue
		}
		if target != "" && r["target"] != target {
			continue
		}
		out = append(out, r)
	}
	return out
}

func countUsers(t *testing.T, e *authEnv) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func countSessions(t *testing.T, e *authEnv, userID string) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM sessions WHERE user_id = ?`, userID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func countBindings(t *testing.T, e *authEnv, sub string) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM oidc_identities WHERE sub = ?`, sub).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func userByLogin(t *testing.T, e *authEnv, login string) (id string, rec map[string]any) {
	t.Helper()
	status, _, body := e.admin("GET", "/api/v1/admin/users", nil)
	if status != http.StatusOK {
		t.Fatalf("list users = %d %v", status, body)
	}
	rows, _ := body["data"].([]any)
	for _, r := range rows {
		m, _ := r.(map[string]any)
		if m != nil && m["login"] == login {
			return m["id"].(string), m
		}
	}
	return "", nil
}

func setOrgRole(t *testing.T, e *authEnv, id, role string) {
	t.Helper()
	if status, _, body := e.admin("PUT", "/api/v1/admin/users/"+id+"/org-role", jsonBody(t, map[string]any{"role": role})); status != http.StatusOK {
		t.Fatalf("set org role = %d %v", status, body)
	}
}

func setDisabled(t *testing.T, e *authEnv, id string, disabled bool) {
	t.Helper()
	if status, _, body := e.admin("PUT", "/api/v1/admin/users/"+id, jsonBody(t, map[string]any{"disabled": disabled})); status != http.StatusOK {
		t.Fatalf("set disabled = %d %v", status, body)
	}
}

// assertFailedRow pins P22's slug half: the newest user.login.failed row
// carries the reason slug in its after map.
func assertFailedRow(t *testing.T, rows []map[string]any, reason string) {
	t.Helper()
	failed := rowsFor(rows, "user.login.failed", "")
	if len(failed) == 0 {
		t.Fatalf("no user.login.failed row: %v", rows)
	}
	am, _ := failed[0]["after_map"].(map[string]any)
	if am == nil || am["reason"] != reason {
		t.Fatalf("the failed-login row carries %v, want the reason slug %q", failed[0]["after"], reason)
	}
}

// TestOIDCJITFirstSignInCreatesTheAccount is P1 and P2: the account
// (login from preferred_username, display name from name cut at 128
// runes, canonical email, the default org, the default role,
// instance_admin false, no password), the binding, the three audit rows,
// /me answering it; the login fallback and its two refusals.
func TestOIDCJITFirstSignInCreatesTheAccount(t *testing.T) {
	idp := newIdpStub(t)
	e := newJITEnv(t, idp, func(c *config.Config) { c.OIDCAutoCreateUsers = true })
	advance := withLoginClock(t)
	before := countUsers(t, e)

	advance()
	res := signIn(t, e, idp, "dana@corp.example", url.Values{"name": {"Dana Doe"}, "preferred_username": {"Dana.Doe"}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the first sign-in of an unknown verified email = %v %v, want sso=ok", res.status, res.location)
	}
	u := meFields(t, e, res.cookie)
	if u["login"] != "dana.doe" || u["display_name"] != "Dana Doe" || u["email"] != "dana@corp.example" ||
		u["org_role"] != "viewer" || u["instance_admin"] != false || u["org_id"] != model.DefaultOrgID {
		t.Fatalf("the created account = %v", u)
	}
	if id, rec := userByLogin(t, e, "dana.doe"); id == "" || rec == nil {
		t.Fatal("the account is not in the admin list")
	}
	if countUsers(t, e) != before+1 {
		t.Fatalf("users = %d, want %d", countUsers(t, e), before+1)
	}
	if countBindings(t, e, "idp-sub-dana@corp.example") != 1 {
		t.Fatal("the binding was not written")
	}
	rows := auditRows(t, e, 30)
	creates := rowsFor(rows, "user.oidc.create", "")
	if len(creates) != 1 {
		t.Fatalf("user.oidc.create rows = %d, want 1", len(creates))
	}
	am, _ := creates[0]["after_map"].(map[string]any)
	if actor, _ := creates[0]["actor"].(string); !strings.HasPrefix(actor, "user:") {
		t.Fatalf("the create row's actor = %v", creates[0]["actor"])
	}
	if target, _ := creates[0]["target"].(string); !strings.HasPrefix(target, "oidc:") || am["login"] != "dana.doe" || am["instance_admin"] != false ||
		am["org_role"] != "viewer" || am["via"] != "default" || am["email"] != "dana@corp.example" {
		t.Fatalf("the create row = %v / %v", creates[0]["target"], am)
	}
	if len(rowsFor(rows, "user.oidc.link", "")) != 1 || len(rowsFor(rows, "user.login", "")) != 1 {
		t.Fatalf("the link and login rows: %v", rows)
	}
	// A password-less account cannot log in locally.
	if status, _, _ := e.call("POST", "/api/v1/auth/login", "", jsonBody(t, map[string]any{"login": "dana.doe", "password": "x"}), nil); status == http.StatusOK {
		t.Fatal("a just-in-time account logged in with a password")
	}

	// P2a — the fallback: an email-shaped preferred_username is not a
	// handle; the email's local part is.
	advance()
	res = signIn(t, e, idp, "alice.zhang@corp.example", url.Values{"preferred_username": {"alice.zhang@corp.example"}, "name": {"Alice Zhang"}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the fallback sign-in = %v", res.location)
	}
	if u := meFields(t, e, res.cookie); u["login"] != "alice.zhang" || u["display_name"] != "Alice Zhang" {
		t.Fatalf("the fallback account = %v", u)
	}
	// D7 — a long name is cut at 128 runes; a blank one falls back to the login.
	advance()
	res = signIn(t, e, idp, "long@corp.example", url.Values{"name": {strings.Repeat("n", 300)}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the long-name sign-in = %v", res.location)
	}
	if u := meFields(t, e, res.cookie); u["display_name"] != strings.Repeat("n", 128) {
		t.Fatalf("a 300-rune name was not cut at 128: %d runes", len(u["display_name"].(string)))
	}

	// P2b — no handle can be derived: the one refusal shape, nothing written.
	advance()
	res = signIn(t, e, idp, "a@corp.example", url.Values{"preferred_username": {"a"}})
	if ok, reason := res.outcome(); ok || reason != "no-account" {
		t.Fatalf("an underivable login = %v %q, want no-account", ok, reason)
	}
	if id, _ := userByLogin(t, e, "a"); id != "" || countBindings(t, e, "idp-sub-a@corp.example") != 0 {
		t.Fatal("an underivable login left an account or a binding")
	}
	assertFailedRow(t, auditRows(t, e, 10), "no-account")

	// P2c — the login is taken: no second account, no binding; the
	// documented cure is an administrator's pre-created account.
	carolID := apiCreateUserWithEmail(t, e, "carol", "carol@other.example", "password-one")
	_ = carolID
	n := countUsers(t, e)
	advance()
	res = signIn(t, e, idp, "carol@team.example", url.Values{"preferred_username": {"carol"}})
	if ok, reason := res.outcome(); ok || reason != "no-account" {
		t.Fatalf("a taken login = %v %q, want no-account", ok, reason)
	}
	if countUsers(t, e) != n || countBindings(t, e, "idp-sub-carol@team.example") != 0 {
		t.Fatal("a taken login created a second account or a binding")
	}
	assertFailedRow(t, auditRows(t, e, 10), "no-account")
}

// TestOIDCJITUnverifiedNeverCreates is P3: an explicit false never
// creates, the opt-in or not; a MISSING claim creates only under the
// standing opt-in.
func TestOIDCJITUnverifiedNeverCreates(t *testing.T) {
	for _, tc := range []struct {
		name      string
		allowMiss bool
		extra     url.Values
		wantOK    bool
	}{
		{"explicit false refused", false, url.Values{"unverified": {"1"}}, false},
		{"explicit false refused under the opt-in too", true, url.Values{"unverified": {"1"}}, false},
		{"missing claim refused by default", false, url.Values{"omit-verified": {"1"}}, false},
		{"missing claim creates under the opt-in", true, url.Values{"omit-verified": {"1"}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			idp := newIdpStub(t)
			e := newJITEnv(t, idp, func(c *config.Config) {
				c.OIDCAutoCreateUsers = true
				c.OIDCAllowMissingEmailVerified = tc.allowMiss
			})
			before := countUsers(t, e)
			res := signIn(t, e, idp, "eve@corp.example", tc.extra)
			ok, reason := res.outcome()
			if ok != tc.wantOK {
				t.Fatalf("sign-in = %v %q, want ok=%v", ok, reason, tc.wantOK)
			}
			if !tc.wantOK {
				if reason != "email-unverified" {
					t.Fatalf("reason = %q, want email-unverified", reason)
				}
				if countUsers(t, e) != before || countBindings(t, e, "idp-sub-eve@corp.example") != 0 {
					t.Fatal("an unverified email left an account or a binding")
				}
			}
		})
	}
}

// TestOIDCJITDuplicateEmailStillClosed is P4: two rows sharing the email
// (legacy data under the index) refuse — no third account, no binding.
func TestOIDCJITDuplicateEmailStillClosed(t *testing.T) {
	idp := newIdpStub(t)
	e := newJITEnv(t, idp, func(c *config.Config) { c.OIDCAutoCreateUsers = true })
	sharedID := apiCreateUserWithEmail(t, e, "carol", "shared@corp.com", "password-one")
	adminID := apiCreateUserWithEmail(t, e, "root", "root@corp.com", "password-one")
	_, _ = sharedID, adminID
	if _, err := e.dbh.Write.Exec(`DROP INDEX uq_users_email`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.Exec(`UPDATE users SET email = 'shared@corp.com' WHERE id = ?`, adminID); err != nil {
		t.Fatal(err)
	}
	before := countUsers(t, e)
	res := signIn(t, e, idp, "shared@corp.com", nil)
	if ok, reason := res.outcome(); ok || reason != "no-account" {
		t.Fatalf("duplicate-email sign-in = %v %q, want no-account (fail closed)", ok, reason)
	}
	if countUsers(t, e) != before || countBindings(t, e, "idp-sub-shared@corp.com") != 0 {
		t.Fatal("a duplicate email created a third account or a binding")
	}
	assertFailedRow(t, auditRows(t, e, 10), "no-account")
}

// TestOIDCJITDisabledAccountRefused is P5: a disabled account is refused
// on both paths — bound or found by email — before any session row and
// any user.login row; no new account is made for its email.
func TestOIDCJITDisabledAccountRefused(t *testing.T) {
	idp := newIdpStub(t)
	e := newJITEnv(t, idp, func(c *config.Config) { c.OIDCAutoCreateUsers = true })
	advance := withLoginClock(t)

	// The bound path: created and bound, then disabled by an administrator.
	advance()
	res := signIn(t, e, idp, "bound@corp.example", nil)
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the creating sign-in = %v", res.location)
	}
	id, _ := userByLogin(t, e, "bound")
	setDisabled(t, e, id, true) // the standing law: disabling kills the live sessions
	sessions := countSessions(t, e, id)
	logins := len(rowsFor(auditRows(t, e, 50), "user.login", ""))
	advance()
	res = signIn(t, e, idp, "bound@corp.example", nil)
	if ok, reason := res.outcome(); ok || reason != "no-account" {
		t.Fatalf("a disabled bound account = %v %q, want no-account", ok, reason)
	}
	if countSessions(t, e, id) != sessions {
		t.Fatal("a disabled bound account was minted a session")
	}
	rows := auditRows(t, e, 50)
	if len(rowsFor(rows, "user.login", "")) != logins {
		t.Fatal("a disabled bound account wrote a user.login row")
	}
	assertFailedRow(t, rows, "no-account")

	// The unbound path: an administrator's account, disabled, carrying
	// the email — the IdP user with that email is refused, not created.
	deadID := apiCreateUserWithEmail(t, e, "dead", "dead@corp.example", "password-one")
	setDisabled(t, e, deadID, true)
	before := countUsers(t, e)
	advance()
	res = signIn(t, e, idp, "dead@corp.example", nil)
	if ok, reason := res.outcome(); ok || reason != "no-account" {
		t.Fatalf("a disabled account found by email = %v %q, want no-account", ok, reason)
	}
	if countUsers(t, e) != before || countBindings(t, e, "idp-sub-dead@corp.example") != 0 {
		t.Fatal("a disabled account's email created a new account or a binding")
	}
	assertFailedRow(t, auditRows(t, e, 10), "no-account")
}

// TestOIDCJITEmptyInstallNeverCreates is P6: with the users table empty
// no sign-in creates the first account — it is the operator's.
func TestOIDCJITEmptyInstallNeverCreates(t *testing.T) {
	idp := newIdpStub(t)
	e := newEmptyJITEnv(t, idp, func(c *config.Config) { c.OIDCAutoCreateUsers = true })
	if countUsers(t, e) != 0 {
		t.Fatalf("the install is not empty: %d users", countUsers(t, e))
	}
	res := signIn(t, e, idp, "first@corp.example", url.Values{"preferred_username": {"first"}})
	if ok, reason := res.outcome(); ok || reason != "no-account" {
		t.Fatalf("the empty install's first sign-in = %v %q, want no-account", ok, reason)
	}
	if countUsers(t, e) != 0 {
		t.Fatalf("the empty install created an account: %d users", countUsers(t, e))
	}
	var admins int
	_ = e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM users WHERE instance_admin = 1`).Scan(&admins)
	assertFailedRow(t, auditRows(t, e, 10), "no-account")
	if admins != 0 {
		t.Fatal("a sign-in minted an instance admin")
	}
}

// TestOIDCJITRequiredClaimGates is P7 and P22's slug half: without the
// value — or with the claim absent — every sign-in is refused before any
// lookup or creation; a bound subject is gated at its next sign-in; with
// the value it is admitted.
func TestOIDCJITRequiredClaimGates(t *testing.T) {
	idp := newIdpStub(t)
	e := newJITEnv(t, idp, func(c *config.Config) {
		c.OIDCAutoCreateUsers = true
		c.OIDCRolesClaim = "groups"
		c.OIDCRequireClaim = "testorama-users"
	})
	advance := withLoginClock(t)
	before := countUsers(t, e)

	advance()
	res := signIn(t, e, idp, "gate@corp.example", url.Values{"groups": {`["team-a-dev"]`}})
	if ok, reason := res.outcome(); ok || reason != "no-account" {
		t.Fatalf("a subject without the required value = %v %q, want no-account", ok, reason)
	}
	advance()
	res = signIn(t, e, idp, "gate2@corp.example", nil)
	if ok, reason := res.outcome(); ok || reason != "no-account" {
		t.Fatalf("a subject with the claim absent = %v %q, want no-account", ok, reason)
	}
	if countUsers(t, e) != before || countBindings(t, e, "idp-sub-gate@corp.example") != 0 || countBindings(t, e, "idp-sub-gate2@corp.example") != 0 {
		t.Fatal("a gated subject created an account or a binding")
	}
	assertFailedRow(t, auditRows(t, e, 10), "no-account")

	// With the value: admitted.
	advance()
	res = signIn(t, e, idp, "gate3@corp.example", url.Values{"groups": {`["testorama-users"]`}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("a subject holding the value = %v", res.location)
	}
	id, _ := userByLogin(t, e, "gate3")
	sessions := countSessions(t, e, id)
	live := res.cookie

	// A bound subject is gated at its next sign-in; its live session stays.
	advance()
	res = signIn(t, e, idp, "gate3@corp.example", url.Values{"groups": {`["team-a-dev"]`}})
	if ok, reason := res.outcome(); ok || reason != "no-account" {
		t.Fatalf("a bound subject without the value = %v %q, want no-account", ok, reason)
	}
	if countSessions(t, e, id) != sessions {
		t.Fatal("the gated bound subject was minted a session")
	}
	if res.cookie != "" {
		t.Fatal("a gated sign-in set a session cookie")
	}
	if status, _, _ := e.call("GET", "/api/v1/me", live, nil, nil); status != http.StatusOK {
		t.Fatal("the gate revoked the subject's live session (a login gate, the master's default)")
	}
	assertFailedRow(t, auditRows(t, e, 10), "no-account")
}

// TestOIDCJITRoleMapFirstMatch is the server leg of P8, P15 and P24's
// creation half: first match wins (the entry order, not the value's), the
// shapes, the absent claim at a creating sign-in, and the flag never set
// by a claim mapping to owner.
func TestOIDCJITRoleMapFirstMatch(t *testing.T) {
	idp := newIdpStub(t)
	e := newJITEnv(t, idp, func(c *config.Config) {
		c.OIDCAutoCreateUsers = true
		c.OIDCRolesClaim = "groups"
		c.OIDCOrgRoleMap = jitRoleMap
	})
	advance := withLoginClock(t)
	roleOf := func(who string, groups string) map[string]any {
		t.Helper()
		advance()
		extra := url.Values{}
		if groups != "" {
			extra.Set("groups", groups)
		}
		res := signIn(t, e, idp, who, extra)
		if ok, _ := res.outcome(); !ok {
			t.Fatalf("%s = %v", who, res.location)
		}
		return meFields(t, e, res.cookie)
	}
	for _, tc := range []struct{ who, groups, want string }{
		{"boss@corp.example", `["team-a-dev","platform-admin"]`, "owner"},
		{"lead@corp.example", `["team-b-dev","team-b-admin"]`, "maintainer"},
		{"none@corp.example", `["contractors"]`, "viewer"},
		{"cased@corp.example", `["Platform-Admin"]`, "viewer"},
		{"deep@corp.example", `["team-a/x-dev"]`, "developer"},
		{"string@corp.example", `"team-c-dev team-d-admin"`, "maintainer"}, // one JSON string, split on whitespace
		{"objects@corp.example", `[{"name":"platform-admin"},42,"team-e-dev"]`, "developer"},
	} {
		if u := roleOf(tc.who, tc.groups); u["org_role"] != tc.want {
			t.Fatalf("%s with %s → org_role %v, want %s", tc.who, tc.groups, u["org_role"], tc.want)
		}
	}
	// P15 — the owner role confers org governance only.
	advance()
	res := signIn(t, e, idp, "boss@corp.example", url.Values{"groups": {`["platform-admin"]`}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the boss's second sign-in = %v", res.location)
	}
	if u := meFields(t, e, res.cookie); u["instance_admin"] != false {
		t.Fatalf("a claim mapping to owner set the instance-admin flag: %v", u)
	}
	// P24's creation half — the claim ABSENT at a creating sign-in: the
	// default role, the record, one absent row; an explicitly empty list
	// is the empty list: the default, and no absent row.
	advance()
	res = signIn(t, e, idp, "ghost@corp.example", nil)
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("a creating sign-in with the claim absent = %v", res.location)
	}
	if u := meFields(t, e, res.cookie); u["org_role"] != "viewer" {
		t.Fatalf("the absent claim at creation gave %v, want the default role", u["org_role"])
	}
	ghostID, _ := userByLogin(t, e, "ghost")
	if absent := rowsFor(auditRows(t, e, 30), "user.oidc.role.absent", "user:"+ghostID); len(absent) != 1 {
		t.Fatalf("the absent row for the created account: %v", absent)
	}
	advance()
	res = signIn(t, e, idp, "empty@corp.example", url.Values{"groups": {`[]`}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("a creating sign-in with an empty list = %v", res.location)
	}
	if u := meFields(t, e, res.cookie); u["org_role"] != "viewer" {
		t.Fatalf("an empty list at creation gave %v, want the default role", u["org_role"])
	}
	emptyID, _ := userByLogin(t, e, "empty")
	if rows := auditRows(t, e, 30); len(rowsFor(rows, "user.oidc.role.absent", "user:"+emptyID)) != 0 || len(rowsFor(rows, "user.oidc.role", "user:"+emptyID)) != 0 {
		t.Fatalf("an agreed creating sign-in wrote a role row: %v", rows)
	}

	// P10 — re-application at the second sign-in: the map's removal lands,
	// audited; the third sign-in is the steady state (no row).
	advance()
	res = signIn(t, e, idp, "dev@corp.example", url.Values{"groups": {`["team-a-dev"]`}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the developer's creating sign-in = %v", res.location)
	}
	devID, _ := userByLogin(t, e, "dev")
	advance()
	res = signIn(t, e, idp, "dev@corp.example", url.Values{"groups": {`["contractors"]`}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the developer's second sign-in = %v", res.location)
	}
	if u := meFields(t, e, res.cookie); u["org_role"] != "viewer" {
		t.Fatalf("the second sign-in left the role at %v, want the default after the group's removal", u["org_role"])
	}
	applied := rowsFor(auditRows(t, e, 40), "user.oidc.role", "user:"+devID)
	if len(applied) != 1 {
		t.Fatalf("user.oidc.role rows for the developer = %d, want 1", len(applied))
	}
	am, _ := applied[0]["after_map"].(map[string]any)
	bm := map[string]any{}
	_ = json.Unmarshal([]byte(applied[0]["before"].(string)), &bm)
	if applied[0]["actor"] != "system" || bm["org_role"] != "developer" || am["org_role"] != "viewer" || am["via"] != "default" {
		t.Fatalf("the applied row = actor %v before %v after %v", applied[0]["actor"], bm, am)
	}
	advance()
	res = signIn(t, e, idp, "dev@corp.example", url.Values{"groups": {`["contractors"]`}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the developer's third sign-in = %v", res.location)
	}
	if applied = rowsFor(auditRows(t, e, 40), "user.oidc.role", "user:"+devID); len(applied) != 1 {
		t.Fatalf("the steady state wrote a role row: %d rows", len(applied))
	}
}

// TestOIDCJITPreExistingNamedNotChanged is P11's server leg: an account
// made by hand is bound by its email under the map with the take-over key
// off — one deferred row names what the map would give, the role stays,
// at every sign-in; with the key on the map is applied.
func TestOIDCJITPreExistingNamedNotChanged(t *testing.T) {
	mk := func(takeover bool) (*idpStub, *authEnv, string) {
		idp := newIdpStub(t)
		e := newJITEnv(t, idp, func(c *config.Config) {
			c.OIDCAutoCreateUsers = true
			c.OIDCRolesClaim = "groups"
			c.OIDCOrgRoleMap = "team-*-dev=developer"
			c.OIDCTakeoverExisting = takeover
		})
		login := "pre"
		if takeover {
			login = "pre2"
		}
		id := apiCreateUserWithEmail(t, e, login, login+"@corp.example", "password-one")
		setOrgRole(t, e, id, "maintainer")
		return idp, e, id
	}
	// The key off: NAMED, not changed — twice.
	idp, e, id := mk(false)
	advance := withLoginClock(t)
	for i := 0; i < 2; i++ {
		advance()
		res := signIn(t, e, idp, "pre@corp.example", url.Values{"groups": {`["contractors"]`}})
		if ok, _ := res.outcome(); !ok {
			t.Fatalf("sign-in %d = %v", i+1, res.location)
		}
		if u := meFields(t, e, res.cookie); u["org_role"] != "maintainer" {
			t.Fatalf("sign-in %d changed the pre-existing account's role: %v", i+1, u["org_role"])
		}
	}
	deferred := rowsFor(auditRows(t, e, 40), "user.oidc.role.deferred", "user:"+id)
	if len(deferred) != 2 {
		t.Fatalf("deferred rows = %d, want one per sign-in (2)", len(deferred))
	}
	am, _ := deferred[0]["after_map"].(map[string]any)
	if deferred[0]["actor"] != "system" || am["org_role"] != "maintainer" || am["wanted"] != "viewer" {
		t.Fatalf("the deferred row = %v %v", deferred[0]["actor"], am)
	}
	if rows := auditRows(t, e, 40); len(rowsFor(rows, "user.oidc.role", "user:"+id)) != 0 {
		t.Fatal("a pre-existing account was changed under the key off")
	}

	// The key on: applied, once, with its row.
	idp2, e2, id2 := mk(true)
	withLoginClock(t)
	res := signIn(t, e2, idp2, "pre2@corp.example", url.Values{"groups": {`["contractors"]`}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the take-over sign-in = %v", res.location)
	}
	if u := meFields(t, e2, res.cookie); u["org_role"] != "viewer" {
		t.Fatalf("the take-over key on left the role at %v, want the default", u["org_role"])
	}
	if applied := rowsFor(auditRows(t, e2, 40), "user.oidc.role", "user:"+id2); len(applied) != 1 {
		t.Fatalf("the take-over applied rows = %d, want 1", len(applied))
	}
}

// TestOIDCJITStickyHandThroughTheAdminAPI is P12's server leg: the
// administrator's edit (the org-role endpoint) releases the account to
// the hand at the next sign-in; the map's derivations — equal to the
// hand value or not, the claim absent or not — change nothing; the
// hand-back resumes it.
func TestOIDCJITStickyHandThroughTheAdminAPI(t *testing.T) {
	idp := newIdpStub(t)
	e := newJITEnv(t, idp, func(c *config.Config) {
		c.OIDCAutoCreateUsers = true
		c.OIDCRolesClaim = "groups"
		c.OIDCOrgRoleMap = "team-*-dev=developer"
	})
	advance := withLoginClock(t)
	signInAs := func(groups string) map[string]any {
		t.Helper()
		advance()
		res := signIn(t, e, idp, "alice@corp.example", url.Values{"groups": {groups}})
		if ok, _ := res.outcome(); !ok {
			t.Fatalf("sign-in with %s = %v", groups, res.location)
		}
		return meFields(t, e, res.cookie)
	}
	if u := signInAs(`["team-a-dev"]`); u["org_role"] != "developer" {
		t.Fatalf("the creating sign-in gave %v", u["org_role"])
	}
	id, _ := userByLogin(t, e, "alice")
	setOrgRole(t, e, id, "viewer") // the administrator's demotion
	if u := signInAs(`["team-a-dev"]`); u["org_role"] != "viewer" {
		t.Fatalf("the sync undid the administrator's demotion: %v", u["org_role"])
	}
	released := rowsFor(auditRows(t, e, 40), "user.oidc.role.released", "user:"+id)
	if len(released) != 1 {
		t.Fatalf("released rows = %d, want 1", len(released))
	}
	// The IdP drifts onto the hand value, dips, and returns: nothing moves.
	if u := signInAs(`[]`); u["org_role"] != "viewer" {
		t.Fatalf("a derived value equal to the hand value re-armed the map: %v", u["org_role"])
	}
	advance()
	res := signIn(t, e, idp, "alice@corp.example", nil)
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the sign-in with the claim absent = %v", res.location)
	}
	if u := meFields(t, e, res.cookie); u["org_role"] != "viewer" {
		t.Fatalf("the absent claim changed the role: %v", u["org_role"])
	}
	if absent := rowsFor(auditRows(t, e, 40), "user.oidc.role.absent", "user:"+id); len(absent) != 1 {
		t.Fatalf("absent rows = %d, want 1", len(absent))
	}
	if u := signInAs(`["team-a-dev"]`); u["org_role"] != "viewer" {
		t.Fatalf("the hand was not sticky: %v", u["org_role"])
	}
	if rows := auditRows(t, e, 40); len(rowsFor(rows, "user.oidc.role", "user:"+id)) != 0 || len(rowsFor(rows, "user.oidc.role.released", "user:"+id)) != 1 {
		t.Fatal("a kept hand wrote a role row")
	}
	// The hand-back: the role set to the record's value resumes the map.
	setOrgRole(t, e, id, "developer")
	if u := signInAs(`["team-a-dev"]`); u["org_role"] != "developer" {
		t.Fatalf("after the hand-back = %v", u["org_role"])
	}
	if resumed := rowsFor(auditRows(t, e, 40), "user.oidc.role.resumed", "user:"+id); len(resumed) != 1 {
		t.Fatalf("resumed rows = %d, want 1", len(resumed))
	}
	if u := signInAs(`[]`); u["org_role"] != "viewer" {
		t.Fatalf("the map does not govern after the hand-back: %v", u["org_role"])
	}
}

// TestOIDCJITLastOwnerAndSuspension is the server legs of P13 and P14.
func TestOIDCJITLastOwnerAndSuspension(t *testing.T) {
	idp := newIdpStub(t)
	e := newJITEnv(t, idp, func(c *config.Config) {
		c.OIDCAutoCreateUsers = true
		c.OIDCRolesClaim = "groups"
		c.OIDCOrgRoleMap = jitRoleMap
	})
	advance := withLoginClock(t)
	// P13: a platform-admin created as owner; the absorber steps down; the
	// IdP removes the group — the sign-in succeeds, the role stays, one
	// refused row, repeated.
	advance()
	if ok, _ := signIn(t, e, idp, "boss@corp.example", url.Values{"groups": {`["platform-admin"]`}}).outcome(); !ok {
		t.Fatal("the boss's creating sign-in")
	}
	bossID, _ := userByLogin(t, e, "boss")
	absorberID, _ := userByLogin(t, e, "mcp.installer")
	setOrgRole(t, e, absorberID, "viewer")
	for i := 0; i < 2; i++ {
		advance()
		res := signIn(t, e, idp, "boss@corp.example", url.Values{"groups": {`["contractors"]`}})
		if ok, _ := res.outcome(); !ok {
			t.Fatalf("the last owner's sign-in %d = %v, want success", i+1, res.location)
		}
		if u := meFields(t, e, res.cookie); u["org_role"] != "owner" {
			t.Fatalf("the last owner was demoted at sign-in %d: %v", i+1, u["org_role"])
		}
	}
	if refused := rowsFor(auditRows(t, e, 40), "user.oidc.role.refused", "user:"+bossID); len(refused) != 2 {
		t.Fatalf("refused rows = %d, want one per sign-in (2)", len(refused))
	}
	// P14: a suspended member's next sign-in changes the stored role and
	// lifts nothing — /me answers no org role.
	advance()
	if ok, _ := signIn(t, e, idp, "sus@corp.example", url.Values{"groups": {`["team-a-dev"]`}}).outcome(); !ok {
		t.Fatal("the suspended member's creating sign-in")
	}
	susID, _ := userByLogin(t, e, "sus")
	if status, _, body := e.admin("PUT", "/api/v1/admin/users/"+susID+"/org-role", jsonBody(t, map[string]any{"disabled": true})); status != http.StatusOK {
		t.Fatalf("suspend = %d %v", status, body)
	}
	advance()
	res := signIn(t, e, idp, "sus@corp.example", url.Values{"groups": {`["team-b-admin"]`}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("the suspended member's next sign-in = %v", res.location)
	}
	if u := meFields(t, e, res.cookie); u["org_role"] != "" {
		t.Fatalf("the suspension was lifted or the door opened: org_role %v", u["org_role"])
	}
	var role string
	var disabled int
	if err := e.dbh.Read.QueryRow(`SELECT role, disabled FROM org_members WHERE user_id = ?`, susID).Scan(&role, &disabled); err != nil {
		t.Fatal(err)
	}
	if role != "maintainer" || disabled != 1 {
		t.Fatalf("the suspended row = %q %d, want the role changed and the suspension kept", role, disabled)
	}
}

// TestOIDCJITBearerLaneNeverCreates is P16: with auto-creation and the
// map on, an issuer access token for a subject with no binding is refused
// as before — no account, no binding, no role row (M16).
func TestOIDCJITBearerLaneNeverCreates(t *testing.T) {
	idp := newJwksIdp(t)
	e := newMCPEnv(t, func(c *config.Config) {
		c.MCPOIDCIssuerURL = idp.ts.URL
		c.MCPOIDCAudience = "testorama"
		c.OIDCAutoCreateUsers = true
		c.OIDCRolesClaim = "groups"
		c.OIDCOrgRoleMap = jitRoleMap
	})
	before := countUsers(t, e)
	tok := idp.mint(t, "sub-ghost", "ghost@corp.example", func(m map[string]any) { m["groups"] = []string{"platform-admin"} })
	if s := mcpInitializeStatus(e, tok); s != http.StatusUnauthorized {
		t.Fatalf("an unbound subject's access token = %d, want 401", s)
	}
	if countUsers(t, e) != before {
		t.Fatal("the bearer lane created an account")
	}
	if rows := auditRows(t, e, 30); len(rowsFor(rows, "user.oidc.create", "")) != 0 || len(rowsFor(rows, "user.oidc.role", "")) != 0 {
		t.Fatal("the bearer lane wrote a provisioning row")
	}
}

// TestOIDCJITLimiterFirst is P23: a drained per-IP bucket answers 429 at
// the callback before the gate, the lookup or any write — no account, no
// binding, no row (M23: the check moved below the new work).
func TestOIDCJITLimiterFirst(t *testing.T) {
	idp := newIdpStub(t)
	e := newJITEnv(t, idp, func(c *config.Config) {
		c.OIDCAutoCreateUsers = true
		c.OIDCRolesClaim = "groups"
		c.OIDCOrgRoleMap = jitRoleMap
	})
	advance := withLoginClock(t)
	// probe spends one unit of the login bucket on a cheap failing
	// callback and reports the limiter's verdict.
	probe := func() bool {
		req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/auth/oidc/callback?error=x", nil)
		resp, err := noFollow().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer drainBody(resp)
		return resp.StatusCode == http.StatusTooManyRequests
	}
	// Learn the bucket's size, then reset it with the clock.
	capacity := 0
	for capacity < 100 && !probe() {
		capacity++
	}
	if capacity >= 100 {
		t.Fatal("the login bucket never answered 429")
	}
	advance()
	// Spend every unit but one, so the real sign-in's START passes and its
	// CALLBACK is the limiter's — before the gate, the lookup, any write.
	for i := 0; i < capacity-1; i++ {
		if probe() {
			t.Fatalf("the bucket answered 429 one probe early (capacity %d)", capacity)
		}
	}
	before := countUsers(t, e)
	rowsBefore := len(auditRows(t, e, 200))
	// The real sign-in of a new platform-admin: its callback is refused.
	res := signIn(t, e, idp, "late@corp.example", url.Values{"groups": {`["platform-admin"]`}})
	if res.status != http.StatusTooManyRequests {
		t.Fatalf("the drained bucket's callback = %d, want 429", res.status)
	}
	if countUsers(t, e) != before || countBindings(t, e, "idp-sub-late@corp.example") != 0 {
		t.Fatal("the limiter's refusal created an account or a binding")
	}
	if rows := auditRows(t, e, 200); len(rows) != rowsBefore {
		t.Fatalf("the limiter's refusal wrote audit rows: %d before, %d after", rowsBefore, len(rows))
	}
}

// TestOIDCJITBypassedValidationTurnsProvisioningOff pins the bypassed-
// validation fallback (the code review's N1, the master's ruling): a
// configuration built IN CODE that skips the boot validation with a
// malformed map turns provisioning AND the required-claim gate OFF —
// today's law, restored whole and logged loudly, never a half-read map
// and never a gate that fails open or closed at a map it cannot read.
// Both product paths validate at boot;
// this is the embedder's branch, a decision and not an accident.
func TestOIDCJITBypassedValidationTurnsProvisioningOff(t *testing.T) {
	idp := newIdpStub(t)
	e := newJITEnv(t, idp, func(c *config.Config) {
		c.OIDCAutoCreateUsers = true
		c.OIDCRolesClaim = "groups"
		c.OIDCOrgRoleMap = "team-dev=superuser" // malformed: the boot refuses this; built in code, it is not run
		c.OIDCRequireClaim = "testorama-users"
	})
	advance := withLoginClock(t)
	// Provisioning off: an unknown verified email creates nothing.
	before := countUsers(t, e)
	advance()
	if ok, reason := signIn(t, e, idp, "ghost@corp.example", url.Values{"groups": {`["testorama-users"]`}}).outcome(); ok || reason != "no-account" {
		t.Fatalf("with a malformed map an unknown email = %v %q, want today's law (no-account)", ok, reason)
	}
	if countUsers(t, e) != before || countBindings(t, e, "idp-sub-ghost@corp.example") != 0 {
		t.Fatal("the fallback created an account or a binding")
	}
	// The gate off: a pre-existing account signs in WITHOUT the required
	// claim — today's law, not a gate that fails open or closed at a map
	// it cannot read.
	id := apiCreateUserWithEmail(t, e, "pre", "pre@corp.example", "password-one")
	setOrgRole(t, e, id, "maintainer")
	advance()
	res := signIn(t, e, idp, "pre@corp.example", url.Values{"groups": {`["team-a-dev"]`}})
	if ok, _ := res.outcome(); !ok {
		t.Fatalf("a pre-existing account without the required claim = %v, want today's law (admitted)", res.location)
	}
	if u := meFields(t, e, res.cookie); u["org_role"] != "maintainer" {
		t.Fatalf("the fallback re-roled the account: %v", u["org_role"])
	}
	if rows := auditRows(t, e, 40); len(rowsFor(rows, "user.oidc.create", "")) != 0 || len(rowsFor(rows, "user.oidc.role", "")) != 0 {
		t.Fatal("the fallback wrote a provisioning row")
	}
}
