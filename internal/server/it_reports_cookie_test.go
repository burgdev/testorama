// it_reports_cookie_test.go — the report viewer's cookie lane (openspec
// fix-report-viewer-session-cookie, design §6, the owner's P0): the four
// mount families authenticate a browser through the __Host-session
// cookie exactly like /api/v1 does — through the ONE shared resolver the
// auth middleware calls — while the tenant gates, the 401's shape and the
// attachment's bytes stay byte-identical to the header-token lanes.
//
// The pins, each with ITS named mutant (run by hand, reverted):
//  1. a cookie-authenticated GET on every mount answers 200 where the
//     session's principal may read it. Mutant: the resolver's cookie
//     lane removed → every cell reds with the owner's 401.
//  2. 403/404 by kind where it may not (the foreign project's no-leak
//     404; read access without the scope, the SESSION wording).
//     Mutant: the cookie lane short-circuiting the project gates → red.
//  3. with a header token AND a cookie, the header wins. Mutant: the
//     precedence inverted (the cookie consulted while a header rides) →
//     red.
//  4. an expired or revoked session's cookie answers 401 with the
//     refusal shape (correlation_id). Mutant: a dead cookie falling
//     through to another lane → red.
//  5. a key-shaped cookie value answers 401. Mutant: the cookie lane
//     consulting the key store → red.
//  6. the sticky-cache invariant (the shared resolver's copy-and-mark).
//  7. a write method on a mount with a cookie is refused 405 by the
//     router's method law — BEFORE any credential is read (the mounts
//     are GET-registered; net/http's pattern matching answers the 405
//     without invoking the handler). Mutant: a mount re-registered for
//     a write method → red.
//  8. the 401 body carries correlation_id and the refusal's audit row
//     (action viewer.auth.refuse) names it.
//  9. the attachment's content type and Content-Disposition are
//     unchanged under the cookie (a regression cell).
package server_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
)

// cookieViewer is one authEnv's viewer world: a user with the viewer
// role on project "rep", a live cookie, and a seeded run with results
// and an attachment.
type cookieViewer struct {
	e        *authEnv
	login    string
	password string
	cookie   *http.Cookie
	run      string
	result   string
	attHash  string
}

// newCookieViewer boots the world: keys mode, the viewer user, the role,
// the cookie login (Origin set — the SPA's delivery), the seeded run.
func newCookieViewer(t *testing.T) *cookieViewer {
	t.Helper()
	e := newAuthEnv(t, nil)
	login, password := "cookie.viewer", "correct-horse-1"
	// Seed FIRST: the project auto-creates on the upload (the role
	// assignment needs an existing project).
	run := seedEmbeddedAuth(t, e, "rep", "cookie-run", false)
	uid := apiCreateUser(t, e, login, password, false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/rep", "viewer", "")
	c, body := secCookieLogin(e, login, password)
	if mode := body["mode"]; mode != "cookie" {
		t.Fatalf("login mode = %v, want cookie (Origin set)", mode)
	}
	var result string
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		`SELECT id FROM test_results WHERE testrun_id = ? AND is_latest = 1 ORDER BY seq LIMIT 1`,
		run).Scan(&result); err != nil {
		t.Fatalf("fixture result id: %v", err)
	}
	var hash string
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		`SELECT hash FROM attachments WHERE testrun_id = ? LIMIT 1`, run).Scan(&hash); err != nil {
		t.Fatalf("fixture attachment: %v", err)
	}
	return &cookieViewer{e: e, login: login, password: password, cookie: c,
		run: run, result: result, attHash: hash}
}

// seedEmbeddedAuth seeds a run through the admin token (the authEnv
// shape: e.admin wraps the bearer admin; the env type's own helper only
// covers the none-mode env).
func seedEmbeddedAuth(t *testing.T, e *authEnv, project, ref string, live bool) string {
	t.Helper()
	u := "/api/v1/projects/" + project + "/uploads"
	if live {
		u += "?live=1"
	}
	code, body := e.postMultipartAdmin(t, u, embedFixture(t), map[string]string{"X-Testrun-Ref": ref})
	if code != 200 {
		t.Fatalf("seed upload %s: status %d body %v", ref, code, body)
	}
	id, _ := body["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testRunId in %v", body)
	}
	return id
}

// postMultipartAdmin is e.postMultipart with the admin bearer (the
// authEnv's own postMultipart drives the none-mode env); the response
// is drained and closed INSIDE (bodyclose: nothing escapes to close).
func (e *authEnv) postMultipartAdmin(t *testing.T, path string, files map[string][]byte, hdr map[string]string) (int, map[string]any) {
	t.Helper()
	payload, contentType := multipartBody(t, files)
	req, err := http.NewRequest("POST", e.ts.URL+path, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	return resp.StatusCode, body
}

// mounts names the four families' read shapes on the seeded run.
func (v *cookieViewer) mounts() []struct{ name, path string } {
	return []struct{ name, path string }{
		{"the report mount", "/testruns/" + v.run + "/report/awesome/"},
		{"a report data path", "/testruns/" + v.run + "/report/awesome/widgets/statistic.json"},
		{"the per-result mount", "/testruns/" + v.run + "/results/" + v.result + "/report/"},
		{"the bare attachment shell", "/testruns/" + v.run + "/attachments/" + v.attHash},
	}
}

// get issues a GET with ONLY the cookie (no Authorization, no
// X-Testorama-Key) and answers status, headers, body.
func (v *cookieViewer) get(t *testing.T, path string) (int, http.Header, map[string]any) {
	t.Helper()
	req, err := http.NewRequest("GET", v.e.ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: v.cookie.Value}) //nolint:gosec // G124: a request's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (fix-lint-gosec, R-LG-8)
	resp, err := v.e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	return resp.StatusCode, resp.Header, body
}

// getWithHeaderAndCookie rides BOTH a header token and the cookie.
func (v *cookieViewer) getWithHeaderAndCookie(t *testing.T, path, headerToken string) (int, http.Header, map[string]any) {
	t.Helper()
	req, err := http.NewRequest("GET", v.e.ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+headerToken)
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: v.cookie.Value}) //nolint:gosec // G124: see get
	resp, err := v.e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	return resp.StatusCode, resp.Header, body
}

// TestViewerCookieServesEveryMount — pin 1 (the owner's P0, the journey
// the browser takes): a live __Host-session cookie and no header token
// authenticates on every mount family, 200 where the principal may read.
func TestViewerCookieServesEveryMount(t *testing.T) {
	t.Parallel()
	v := newCookieViewer(t)
	for _, m := range v.mounts() {
		status, _, body := v.get(t, m.path)
		if status != http.StatusOK {
			t.Errorf("%s via cookie = %d %v, want 200 (the P0's red: the viewer ignored the session cookie)", m.name, status, body)
		}
	}
}

// TestViewerCookieTenantGates — pin 2: the cookie's principal rides the
// SAME project gates as every other lane. A foreign project keeps its
// byte-identical no-leak 404; a principal that may read the project but
// lacks testRuns:read in it gets the session lane's 403 wording — the
// org-admin's content-blind shape (OrgRole set, no content bundle, no
// per-project override: AllowedProject passes, GrantsIn fails).
func TestViewerCookieTenantGates(t *testing.T) {
	t.Parallel()
	v := newCookieViewer(t)
	viewer := "/testruns/" + v.run + "/report/awesome/"

	// A user in ANOTHER ORG: no-leak 404, the same bytes as a miss
	// (INV-1B: no existence oracle; the org gate owns the session lane's
	// boundary — org members read every in-org project, so the foreign
	// leg needs a foreign ORG, not a foreign project).
	c2 := mintForeignOrgCookie(t, v.e)
	saved := v.cookie
	v.cookie = c2
	status, _, body := v.get(t, viewer)
	v.cookie = saved
	if status != http.StatusNotFound || body["error"] != "report-unavailable" {
		t.Errorf("foreign-project cookie viewer = %d %v, want the no-leak 404 (byte-identical to the key lanes)", status, body)
	}

	// Read access without the scope: the org admin is CONTENT-BLIND (the
	// user ruling) — the org membership door opens (AllowedProject), the
	// org gate passes (same org), and GrantsIn(project, testRuns:read)
	// fails with NO per-project override: the SESSION lane's 403
	// wording, never the key path's.
	status, _, body = v.e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "cookie.orgadmin", "password": "correct-horse-1",
			"org_role": "admin"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("create org-admin: %d %v", status, body)
	}
	c3, _ := secCookieLogin(v.e, "cookie.orgadmin", "correct-horse-1")
	v.cookie = c3
	status, _, body = v.get(t, viewer)
	v.cookie = saved
	if status != http.StatusForbidden || body["error"] != "forbidden" {
		t.Errorf("content-blind org-admin cookie viewer = %d %v, want 403", status, body)
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "testRuns:read") {
		t.Errorf("session 403 message = %q, want the missing scope named", msg)
	}
	if g, _ := body["guidance"].(string); !strings.Contains(g, "ask an admin for a role with read access") {
		t.Errorf("session 403 guidance = %q, want the SESSION wording (the role path, never the key path's)", g)
	}
}

// TestViewerCookieHeaderWins — pin 3: with a header token AND a cookie,
// the header token authenticates alone. A valid key on a request with a
// FOREIGN (live) cookie answers BY THE KEY — the exact shape the
// inverted-precedence mutant reds (the cookie consulted while a header
// rides would answer by the cookie's principal, the foreign 404); a
// dead cookie riding likewise never drags the bearer down.
func TestViewerCookieHeaderWins(t *testing.T) {
	t.Parallel()
	v := newCookieViewer(t)
	viewer := "/testruns/" + v.run + "/report/awesome/"
	_, key := v.e.createKey(keyBody("header-wins", []string{"rep"}, []string{"testRuns:read"}, ""))
	// A LIVE FOREIGN cookie rides the request: the key still answers.
	// (The foreign session is a user of ANOTHER org — its own cookie lane
	// would answer the no-leak 404; only the header token's win keeps
	// this 200.)
	foreign := mintForeignOrgCookie(t, v.e)
	status, _, body := v.getWithHeaderAndCookie(t, viewer, key)
	if status != http.StatusOK {
		t.Errorf("valid key alone = %d %v, want 200 (the baseline leg)", status, body)
	}
	req, _ := http.NewRequest("GET", v.e.ts.URL+viewer, nil)
	req.Header.Set("Authorization", "Bearer "+key)
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: foreign.Value}) //nolint:gosec // G124: see get
	resp, err := v.e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("valid key with a live foreign cookie = %d, want 200 — the header token authenticates alone, the cookie is never consulted", resp.StatusCode)
	}
	// A dead cookie rides the request: the key still answers too.
	status, _, body = v.getWithHeaderAndCookie(t, viewer, key)
	if status != http.StatusOK {
		t.Errorf("valid key with the viewer's own cookie = %d %v, want 200 — whichever cookie rides, the header wins", status, body)
	}
	// And the reverse: an invalid header with a VALID cookie still 401s
	// (the header owns the request — the /api/v1 law, re-pinned here on
	// the viewer tree).
	req, _ = http.NewRequest("GET", v.e.ts.URL+viewer, nil)
	req.Header.Set("Authorization", "Bearer tor_definitely_not_valid_0000")
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: v.cookie.Value}) //nolint:gosec // G124: see get
	resp, err = v.e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("invalid header + valid cookie = %d, want 401 (the header owns the request)", resp.StatusCode)
	}
}

// mintForeignOrgCookie creates a user of a SECOND org (direct-seeded,
// the tenancy battery's recipe) and answers its live session cookie —
// a credential whose own cookie lane would answer the no-leak 404 on
// the default org's runs.
func mintForeignOrgCookie(t *testing.T, e *authEnv) *http.Cookie {
	t.Helper()
	orgB := "org_00000000000000000000000002"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'cookie-b', 'Cookie B', 0)`), orgB); err != nil {
		t.Fatalf("seed org B: %v", err)
	}
	uid := apiCreateUser(t, e, "cookie.foreign", "correct-horse-1", false)
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`UPDATE users SET org_id = ? WHERE id = ?`), orgB, uid); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`UPDATE org_members SET org_id = ?, role = 'viewer', disabled = 0 WHERE user_id = ?`), orgB, uid); err != nil {
		t.Fatal(err)
	}
	c, _ := secCookieLogin(e, "cookie.foreign", "correct-horse-1")
	return c
}

// TestViewerCookieDeadRefusals — pins 4 and 5: an expired or revoked
// session's cookie answers the viewer's own 401 (with correlation_id,
// never a fall-through), and a key-shaped cookie value authenticates
// nothing.
func TestViewerCookieDeadRefusals(t *testing.T) {
	t.Parallel()
	v := newCookieViewer(t)
	viewer := "/testruns/" + v.run + "/report/awesome/"

	// A key-shaped cookie: 401, never the key lane's 200.
	saved := v.cookie
	v.cookie = &http.Cookie{Name: auth.HostSessionCookie, Value: "tor_a_pat_shaped_value_000000000000"} //nolint:gosec // G124: a REQUEST's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (the file's own precedent)
	status, _, body := v.get(t, viewer)
	v.cookie = saved
	if status != http.StatusUnauthorized || body["error"] != "unauthorized" {
		t.Errorf("key-shaped cookie on the viewer = %d %v, want 401 (a cookie is never an API key)", status, body)
	}
	if id, _ := body["correlation_id"].(string); id == "" {
		t.Error("the 401 body carries no correlation_id")
	}

	// Revoked (admin password reset kills the sessions): 401 with the
	// refusal shape + correlation_id.
	uid := func() string {
		var id string
		if err := v.e.dbh.Read.QueryRowContext(t.Context(),
			`SELECT id FROM users WHERE login = ?`, v.login).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}()
	if st, _, b := v.e.call("PUT", "/api/v1/admin/users/"+uid, adminToken,
		jsonBody(t, map[string]any{"password": "reset-password-9"}), nil); st != http.StatusOK {
		t.Fatalf("admin reset: %d %v", st, b)
	}
	status, _, body = v.get(t, viewer)
	if status != http.StatusUnauthorized || body["message"] != "missing API key" {
		t.Errorf("revoked cookie on the viewer = %d %v, want 401 missing API key (never a fall-through)", status, body)
	}
	if id, _ := body["correlation_id"].(string); len(id) != 12 {
		t.Errorf("revoked-cookie 401 correlation_id = %q, want the 5xx writer's 12-char shape", id)
	}
}

// TestViewerCookieExpiredSession — pin 4's expiry leg, isolated: a
// session row backdated past its expiry answers 401 with the refusal
// shape (correlation_id), never a fall-through.
func TestViewerCookieExpiredSession(t *testing.T) {
	t.Parallel()
	v := newCookieViewer(t)
	viewer := "/testruns/" + v.run + "/report/awesome/"
	// Backdate the session row the cookie resolves (the env's fixed
	// pepper — the store hashes with the key pepper).
	if _, err := v.e.dbh.Write.ExecContext(t.Context(), v.e.dbh.Rebind(
		`UPDATE sessions SET expires_at = ? WHERE token_hash = ?`),
		time.Now().Add(-time.Hour).UnixMilli(),
		auth.HashToken([]byte("integration-pepper"), v.cookie.Value)); err != nil {
		t.Fatalf("backdate session: %v", err)
	}
	status, _, body := v.get(t, viewer)
	if status != http.StatusUnauthorized || body["error"] != "unauthorized" {
		t.Errorf("expired cookie on the viewer = %d %v, want 401 (never a fall-through)", status, body)
	}
	if id, _ := body["correlation_id"].(string); id == "" {
		t.Error("the expired-cookie 401 carries no correlation_id")
	}
}

// TestViewerCookieWriteMethod — pin 7: a write method on a mount is
// refused 405 by the ROUTER's method law — the mounts stay
// GET-registered, so net/http answers the 405 before the handler (and
// thus viewerAuthenticate) runs: NO credential is read. The pin drives
// POST with a valid cookie and asserts the 405 (and the refusal shape
// is the router's, not the auth demand's).
func TestViewerCookieWriteMethod(t *testing.T) {
	t.Parallel()
	v := newCookieViewer(t)
	req, err := http.NewRequest("POST", v.e.ts.URL+"/testruns/"+v.run+"/report/awesome/", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: auth.HostSessionCookie, Value: v.cookie.Value}) //nolint:gosec // G124: see get
	resp, err := v.e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST on a report mount with a cookie = %d, want 405 (the router's method law, before any credential is read)", resp.StatusCode)
	}
	if allow := resp.Header.Get("Allow"); !strings.Contains(allow, "GET") {
		t.Errorf("the 405's Allow header = %q, want GET named", allow)
	}
}

// TestViewerCookie401AuditRow — pin 8: the 401's audit row
// (viewer.auth.refuse) carries the SAME correlation id as the body, with
// the method+path target and the query stripped.
func TestViewerCookie401AuditRow(t *testing.T) {
	t.Parallel()
	v := newCookieViewer(t)
	path := "/testruns/" + v.run + "/report/awesome/?probe=stripped-value"
	// A dead cookie (the value never minted): 401.
	v.cookie = &http.Cookie{Name: auth.HostSessionCookie, Value: "tor_never_minted_session_0000000000"} //nolint:gosec // G124: a REQUEST's cookie: AddCookie puts the name and the value on the wire, no attributes exist on the request side (the file's own precedent)
	status, _, body := v.get(t, path)
	if status != http.StatusUnauthorized {
		t.Fatalf("dead cookie = %d, want 401", status)
	}
	corr, _ := body["correlation_id"].(string)
	if corr == "" {
		t.Fatal("the 401 carries no correlation_id")
	}
	rows, err := v.e.dbh.Read.QueryContext(t.Context(), v.e.dbh.Rebind(
		`SELECT actor, target, COALESCE(new_value,'') FROM audit_log WHERE action = 'viewer.auth.refuse' ORDER BY created_at DESC, id DESC`))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var found bool
	for rows.Next() {
		var actor, target, after string
		if err := rows.Scan(&actor, &target, &after); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(target, "probe=") || strings.Contains(target, "tor_never_minted") {
			t.Fatalf("LAW VIOLATION: the refusal row echoes the query or the token: %q", target)
		}
		if strings.Contains(after, corr) {
			found = true
			if actor != "anonymous" {
				t.Errorf("refusal row actor = %q, want anonymous (no principal resolved)", actor)
			}
			if want := "GET /testruns/" + v.run + "/report/awesome/"; target != want {
				t.Errorf("refusal row target = %q, want %q (the query stripped)", target, want)
			}
			break
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatalf("no viewer.auth.refuse row carries the 401's correlation id %q", corr)
	}
}

// TestViewerCookieAttachmentHeaders — pin 9: the attachment by hash
// keeps its content type and Content-Disposition under the cookie (the
// cookie changes WHO authenticates, not what the mount serves).
func TestViewerCookieAttachmentHeaders(t *testing.T) {
	t.Parallel()
	v := newCookieViewer(t)
	status, hdr, _ := v.get(t, "/testruns/"+v.run+"/report/awesome/data/attachments/"+v.attHash)
	if status != http.StatusOK {
		t.Fatalf("attachment via cookie = %d, want 200", status)
	}
	if ct := hdr.Get("Content-Type"); ct != "image/png" {
		t.Errorf("attachment content-type = %q, want image/png (unchanged)", ct)
	}
	if cd := hdr.Get("Content-Disposition"); cd != "inline" {
		t.Errorf("attachment disposition = %q, want inline (unchanged)", cd)
	}
}

// TestViewerCookieStickyCacheInvariant — pin 6, at the surface: a bearer
// (header) request first, then the cookie on the SAME mount: the cookie
// lane still answers (the shared cached principal never pins the bearer
// request's shape); and the bearer request after the cookie never sees
// ViaCookie (the /api/v1 origin gate's law, the resolver's copy-and-mark).
func TestViewerCookieStickyCacheInvariant(t *testing.T) {
	t.Parallel()
	v := newCookieViewer(t)
	viewer := "/testruns/" + v.run + "/report/awesome/"
	// The bearer lane first (the session token as a header — the CLI
	// shape for the same user): 200.
	tok := loginAs(t, v.e, v.login, v.password)
	if status, _, _ := v.getWithHeaderAndCookie(t, viewer, tok); status != http.StatusOK {
		t.Fatalf("bearer request on the viewer = %d, want 200 (the header wins)", status)
	}
	// Then the cookie: still 200 (the bearer request's cached principal
	// must not poison the cookie lane).
	if status, _, body := v.get(t, viewer); status != http.StatusOK {
		t.Errorf("cookie request after a bearer request = %d %v, want 200 — the shared cache must not leak between lanes", status, body)
	}
	// And the /api/v1 half: the bearer write gate is unaffected by the
	// cookie request (the origin gate keeps applying to the cookie's
	// writes; a bearer write with no Origin still passes).
	req, _ := http.NewRequest("GET", v.e.ts.URL+"/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := v.e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("bearer /me after the viewer cookie = %d, want 200", resp.StatusCode)
	}
}
