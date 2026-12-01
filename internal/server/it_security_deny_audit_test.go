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
	t.Parallel()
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

// TestSecurityDenyAuditQueryStripped — the query-strip half of the
// deny row's target on a denial that REALLY 403s with a secret riding
// the query (review must: the old key-in-query probe answers the 400
// guidance prose BEFORE the middleware 403s, so no deny row ever
// carried a query and the routeTarget strip was untested — mutating it
// to r.URL.RequestURI() stayed green). A missing-scope request with a
// decoy api_key in the query must 403, land its deny row, and the
// row's target must be method + path EXACTLY — the query (and its
// secret) never reaches audit_log through the target or anywhere
// else in the row.
func TestSecurityDenyAuditQueryStripped(t *testing.T) {
	t.Parallel()
	e := bootSweepEnv(t, nil)
	if status, body := e.admin("POST", "/api/v1/projects", map[string]any{"name": "deny-q"}); status != http.StatusCreated {
		t.Fatalf("create project: %d %v", status, body)
	}
	// A read-only key: the results WRITE plane 403s it — a REAL
	// middleware denial (the scope check fires before any handler or
	// query-validation prose could answer first).
	status, body := e.admin("POST", "/api/v1/admin/keys", map[string]any{
		"name": "deny-q-viewer", "projects": []string{"deny-q"},
		"scopes": []string{"results:read"}})
	if status != http.StatusCreated {
		t.Fatalf("mint key: %d %v", status, body)
	}
	keyTok, _ := body["token"].(string)
	if keyTok == "" {
		t.Fatalf("mint key carried no token: %v", body)
	}

	// The probe: the missing-scope POST with a DECOY SECRET in the
	// query (a NEUTRAL param name — an api_key-named param is caught by
	// the key-in-query-string guidance 400 during authn, BEFORE the
	// scope check, and never reaches the 403 this test exists to
	// audit). It must 403 (the scope deny), and its audit row must carry
	// method + path only — findDeny matches the target EXACTLY, so a
	// routeTarget that ever appends the query fails right here.
	const secret = "tor_qstrip_never_log_me_SECRET"
	const path = "/api/v1/projects/deny-q/testruns/den-q/results"
	if status, raw := e.raw(http.MethodPost, path+"?x="+secret, keyTok,
		`{"name":"deny-q-probe","status":"passed","start":1,"stop":2}`, nil); status != http.StatusForbidden {
		t.Fatalf("missing-scope write with a query = %d, want the REAL 403 (body %s)", status, rlTrunc(raw, 160))
	}
	r := findDeny(t, e, "POST "+path)
	if r.Target != "POST "+path {
		t.Fatalf("LAW VIOLATION: deny target = %q, want method+path EXACTLY (%q)", r.Target, "POST "+path)
	}
	if r.Actor == "" || r.Actor == "system" {
		t.Errorf("query-strip deny row actor = %q, want the refused principal", r.Actor)
	}
	// And no deny row anywhere carries the query's secret — not via
	// the target, the actor, the reason or the source ip.
	for _, row := range denyRows(e) {
		if strings.Contains(row.Actor+row.Target+row.After+row.IP, secret) {
			t.Errorf("LAW VIOLATION: the query secret appears in a deny row: %+v", row)
		}
	}
}

// TestSecurityDenyAuditOriginGate — the cookie write-gate's 403 lands the
// auth/origin-check row: same principal, the origin-carried reason, and
// the write never happened.
func TestSecurityDenyAuditOriginGate(t *testing.T) {
	t.Parallel()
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
	defer resp.Body.Close()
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
