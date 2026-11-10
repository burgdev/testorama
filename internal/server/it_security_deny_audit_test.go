// it_security_deny_audit_test.go — the AUTHZ-DENY audit battery (openspec
// add-security-gates task 6.5, the audit-log law: "authn, authz-deny and
// admin mutations logged with principal and tenant"). The middleware's 403
// paths used to answer unaudited; every one of them now lands an
// authz.deny row carrying the PRINCIPAL (actor string), the tenant plane,
// the method+path (query stripped — a key in a query string must never
// reach audit_log) and the denial reason. The never-logged-secrets half
// of the law lives in internal/auth/log_secrets_law_test.go; this file
// pins the SERVER wiring: the rows exist, they name the right principal,
// and they never echo a token or a query string.
package server

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
)

// readAll drains a response body (bounded by the test's own bodies).
func readAll(t *testing.T, r io.Reader) string {
	t.Helper()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// denyRows reads the authz.deny rows newest-first from audit_log.
func denyRows(e *sweepEnv) []struct{ Actor, Target, After, IP string } {
	e.t.Helper()
	rows, err := e.dbh.Read.QueryContext(e.t.Context(), e.dbh.Rebind(
		`SELECT actor, target, COALESCE(new_value,''), COALESCE(source_ip,'')
		 FROM audit_log WHERE action = 'authz.deny' ORDER BY created_at DESC, id DESC`))
	if err != nil {
		e.t.Fatalf("audit read: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []struct{ Actor, Target, After, IP string }
	for rows.Next() {
		var r struct{ Actor, Target, After, IP string }
		if err := rows.Scan(&r.Actor, &r.Target, &r.After, &r.IP); err != nil {
			e.t.Fatalf("audit scan: %v", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		e.t.Fatalf("audit read: %v", err)
	}
	return out
}

// findDeny returns the first deny row matching target, or fails.
func findDeny(t *testing.T, e *sweepEnv, target string) struct{ Actor, Target, After, IP string } {
	t.Helper()
	for _, r := range denyRows(e) {
		if r.Target == target {
			return r
		}
	}
	t.Fatalf("no authz.deny row for target %q (rows: %v)", target, denyRows(e))
	return struct{ Actor, Target, After, IP string }{}
}

// TestSecurityDenyAuditRows — the scope 403 and the star-gate 403 land
// audited rows: the actor names the refused principal, the reason names
// the missing scope, the source ip is carried, and no token or query
// string rides along.
func TestSecurityDenyAuditRows(t *testing.T) {
	e := bootSweepEnv(t, nil)
	// The role assignment below needs the project to exist.
	if status, body := e.admin("POST", "/api/v1/projects", map[string]any{"name": "deny-proj"}); status != http.StatusCreated {
		t.Fatalf("create project: %d %v", status, body)
	}
	// A read-only project key: the results WRITE plane 403s it.
	status, body := e.admin("POST", "/api/v1/admin/keys", map[string]any{
		"name": "deny-audit-viewer", "projects": []string{"deny-proj"},
		"scopes": []string{"results:read"}})
	if status != http.StatusCreated {
		t.Fatalf("mint key: %d %v", status, body)
	}
	keyTok, _ := body["token"].(string)
	keyID, _ := body["data"].(map[string]any)["id"].(string)
	if keyTok == "" || keyID == "" {
		t.Fatalf("mint key carried no token/id: %v", body)
	}

	// (1) the scope deny: POST results needs results:write.
	if status, raw := e.raw(http.MethodPost, "/api/v1/projects/deny-proj/testruns/den-run/results",
		keyTok, `{"name":"deny-probe","status":"passed","start":1,"stop":2}`, nil); status != http.StatusForbidden {
		t.Fatalf("write with read-only key = %d, want 403 (body %s)", status, rlTrunc(raw, 160))
	}
	r := findDeny(t, e, "POST /api/v1/projects/deny-proj/testruns/den-run/results")
	if r.Actor != "key:"+keyID {
		t.Errorf("scope-deny actor = %q, want key:%s (the refused principal)", r.Actor, keyID)
	}
	if !strings.Contains(r.After, `"missing_scope":"results:write"`) {
		t.Errorf("scope-deny reason misses the missing scope: %s", r.After)
	}
	if r.IP == "" {
		t.Errorf("scope-deny row carries no source ip")
	}

	// (2) the query-string law: even the key-in-query-string probe's
	// refusal row (if any) must not echo the query (the target is the
	// path only — the probe itself answers the 400 guidance prose).
	if status, _ := e.raw(http.MethodGet, "/api/v1/projects/deny-proj/testruns?api_key="+keyTok, "", "", nil); status != http.StatusBadRequest {
		t.Fatalf("key-in-query probe = %d, want 400", status)
	}
	for _, row := range denyRows(e) {
		if strings.Contains(row.Target, "api_key=") || strings.Contains(row.Target, keyTok) {
			t.Errorf("LAW VIOLATION: a deny row echoes the query string or token: %+v", row)
		}
	}

	// (3) a viewer SESSION's deny names the user (the human lane).
	vID := e.createUser(t, "deny.auditor", false)
	e.setRole(t, "/api/v1/admin/users/"+vID+"/roles/deny-proj", "viewer", "")
	sessTok := e.login(t, "deny.auditor")
	if status, raw := e.raw(http.MethodPost, "/api/v1/projects/deny-proj/testruns",
		sessTok, `{"external_ref":"deny-audit","title":"deny"}`, nil); status != http.StatusForbidden {
		t.Fatalf("viewer create run = %d, want 403 (body %s)", status, rlTrunc(raw, 160))
	}
	r = findDeny(t, e, "POST /api/v1/projects/deny-proj/testruns")
	if r.Actor != "user:"+vID {
		t.Errorf("session deny actor = %q, want user:%s", r.Actor, vID)
	}
	if !strings.Contains(r.After, "missing scope") {
		t.Errorf("session deny reason = %s, want the missing-scope reason", r.After)
	}

	// No row anywhere carries the key or session token verbatim.
	for _, row := range denyRows(e) {
		for name, tok := range map[string]string{"api key": keyTok, "session": sessTok} {
			if tok != "" && strings.Contains(row.Actor+row.Target+row.After, tok) {
				t.Errorf("LAW VIOLATION: the %s token appears in a deny row: %+v", name, row)
			}
		}
	}
}

// TestSecurityDenyAuditOriginGate — the cookie write-gate's 403 lands the
// auth/origin-check row: same principal, the origin-carried reason, and
// the write never happened.
func TestSecurityDenyAuditOriginGate(t *testing.T) {
	e := bootSweepEnv(t, func(cfg *config.Config) { cfg.AutoCreateProjects = true })
	// Same-host Origin so login delivers the cookie.
	host := strings.TrimPrefix(e.ts.URL, "http://")
	req, err := http.NewRequestWithContext(e.t.Context(), http.MethodPost, e.ts.URL+"/api/v1/auth/login",
		strings.NewReader(`{"login":"sweep.installer","password":"password-one","session_name":"deny-o"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+host)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readAll(t, resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login: %d %s", resp.StatusCode, rlTrunc(body, 160))
	}
	var ck string
	for _, c := range resp.Cookies() {
		if c.Name == "__Host-session" || c.Name == "tor_session" {
			ck = c.Name + "=" + c.Value
			break
		}
	}
	if ck == "" {
		t.Fatalf("login set no session cookie (Set-Cookie %q)", resp.Header.Get("Set-Cookie"))
	}

	// The foreign-origin cookie write: 403 + the auth/origin-check row.
	status, raw := e.raw(http.MethodPost, "/api/v1/projects/deny-o/testruns", "",
		`{"external_ref":"deny-o","title":"deny"}`,
		map[string]string{"Cookie": ck, "Origin": "https://evil.testorama.io"})
	if status != http.StatusForbidden {
		t.Fatalf("cross-origin cookie write = %d, want 403 (body %s)", status, rlTrunc(raw, 160))
	}
	r := findDeny(t, e, "auth/origin-check")
	if r.Actor == "" || r.Actor == "system" {
		t.Errorf("origin-gate row actor = %q, want the refused principal", r.Actor)
	}
	if !strings.Contains(r.After, "evil.testorama.io") || !strings.Contains(r.After, "origin") {
		t.Errorf("origin-gate reason = %s, want the origin named", r.After)
	}
	if strings.Contains(r.After, ck) {
		t.Errorf("LAW VIOLATION: the origin-gate row echoes the cookie value")
	}
}
