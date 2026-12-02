// it_mode_none_gate_test.go — B4-04 (openspec fix-b4-musts; fable's
// Block 4 finding "auth mode none is open to DNS rebinding"):
// "loopback only" is a BIND guard, not an Origin gate — nothing checks
// Host or Origin, so any web page the developer visits can rebind to
// 127.0.0.1:<port> and drive the instance as admin, including the
// hosted /mcp mount. These tests were written FIRST and were red: the
// pre-gate server answered every foreign-Host request normally (fable
// confirmed the hole by absence; the tests prove it).
//
// THE GATE'S LAW (FABLE-DECIDED): in mode none, a request's Host must
// be a loopback literal or "localhost" (an explicitly allowed host, or
// — only under the insecure-bind opt-in — a private-range IP literal,
// which is how the demo reaches LAN browsers); a PRESENT Origin must
// resolve to an allowed host; and forwarded headers (X-Forwarded-For /
// Forwarded) are refused outright — a proxy in front of mode none is
// the mode being misused. Local tooling is unaffected: curl, the CLI
// and the demo all present loopback (or, under insecure_bind, private)
// Hosts and never send Origin or forwarding headers.
package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

// bootNoneGateEnv boots a mode-none server (the gate's plane). The
// insecure flag mirrors the demo's shape (TESTORAMA_ADDR=0.0.0.0 +
// TESTORAMA_AUTH_INSECURE_BIND) when asked.
func bootNoneGateEnv(t *testing.T, insecureBind bool) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	ctx := t.Context()
	d, err := db.Open(ctx, "sqlite://"+dir+"/nonegate.db")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	st, err := storage.NewFS(dir + "/objects")
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://" + dir + "/nonegate.db",
		StorageURL: "fs://" + dir + "/objects", DiskCapRatio: 0.90,
		AutoCreateProjects: true, AuthMode: config.AuthNone,
		InsecureBind: insecureBind,
		Limits:       config.Limits{MaxBodyBytes: 1 << 20, MaxFileBytes: 1 << 20},
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	srv := NewWithOptions(cfg, d, st, svc, ops.NewChecker(dir+"/objects"), Options{IPRatePerMin: -1})
	t.Cleanup(srv.Close)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

// noneGateReq issues one request with an EXPLICIT Host (the gate's
// input — httptest defaults it to the loopback URL) and optional
// Origin / forwarded headers.
func noneGateReq(t *testing.T, ts *httptest.Server, method, path, host, origin string, hdr map[string]string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw := make([]byte, 4096)
	n, _ := resp.Body.Read(raw)
	return resp.StatusCode, string(raw[:n])
}

// TestModeNoneRejectsForeignHost — the DNS-rebinding core: a request
// whose Host names a non-loopback, non-allowed host is refused with 421
// on every surface (API read, API write, /mcp), whatever the mode-none
// anonymous admin would otherwise allow. Red pre-gate: 200s everywhere.
func TestModeNoneRejectsForeignHost(t *testing.T) {
	ts := bootNoneGateEnv(t, false)
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/me"},
		{http.MethodPost, "/api/v1/projects"}, // a write route
		{http.MethodPost, "/mcp"},             // the hosted MCP mount
	} {
		status, body := noneGateReq(t, ts, tc.method, tc.path, "evil.example:8670", "", nil)
		if status != http.StatusMisdirectedRequest {
			t.Errorf("%s %s with Host evil.example = %d (%s), want 421 — mode none must not answer a foreign Host (DNS rebinding)",
				tc.method, tc.path, status, truncStr(body, 120))
		}
		if strings.Contains(body, `"data"`) {
			t.Errorf("%s %s: the 421 leaked body data: %s", tc.method, tc.path, truncStr(body, 120))
		}
	}
}

// TestModeNoneRejectsForeignOrigin — a foreign Origin on a state-
// changing request (the CSRF-shaped lane; same-origin POSTs from the
// SPA carry the serving Host) is refused even when the Host itself is
// loopback.
func TestModeNoneRejectsForeignOrigin(t *testing.T) {
	ts := bootNoneGateEnv(t, false)
	status, body := noneGateReq(t, ts, http.MethodPost, "/api/v1/projects", "127.0.0.1", "https://evil.example", nil)
	if status != http.StatusForbidden {
		t.Fatalf("POST with foreign Origin = %d (%s), want 403", status, truncStr(body, 160))
	}
}

// TestModeNoneRejectsProxiedRequests — forwarded headers mean a proxy
// fronts the instance; mode none behind a proxy is the mode being
// misused (the proxy's auth story is unenforced here). Refused, with
// guidance naming single-admin.
func TestModeNoneRejectsProxiedRequests(t *testing.T) {
	ts := bootNoneGateEnv(t, false)
	for _, hdr := range []map[string]string{
		{"X-Forwarded-For": "10.0.0.9"},
		{"Forwarded": `for=10.0.0.9`},
	} {
		status, body := noneGateReq(t, ts, http.MethodGet, "/api/v1/me", "127.0.0.1", "", hdr)
		if status != http.StatusForbidden {
			t.Fatalf("proxied request %v = %d (%s), want 403", hdr, status, truncStr(body, 160))
		}
		if !strings.Contains(body, "single-admin") {
			t.Fatalf("the proxied refusal must name single-admin as the networked alternative: %s", truncStr(body, 200))
		}
	}
}

// TestModeNoneLoopbackStillWorks — local tooling unaffected: the
// loopback Host shapes curl, the CLI and the browser all present.
func TestModeNoneLoopbackStillWorks(t *testing.T) {
	ts := bootNoneGateEnv(t, false)
	for _, host := range []string{"localhost", "127.0.0.1", "[::1]", "localhost:8670"} {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/me", nil)
		req.Host = host
		// bracketed IPv6 literal needs the host:port form
		if host == "[::1]" {
			req.Host = "[::1]:" + strings.TrimPrefix(strings.TrimPrefix(ts.URL, "http://127.0.0.1:"), "")
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatalf("Host %s: %v", host, err)
		}
		_ = resp.Body.Close() // closed inside the loop: a defer would hold every iteration's body open until the test returns; the body was never read, the close's error has no meaning
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Host %s on /api/v1/me = %d, want 200 (loopback always works)", host, resp.StatusCode)
		}
	}
}

// TestModeNoneInsecureBindAllowsPrivateLiterals — the DEMO shape
// (TESTORAMA_ADDR=0.0.0.0 + TESTORAMA_AUTH_INSECURE_BIND): a LAN client
// reaching the instance by its private IP literal is allowed under the
// explicit opt-in — and a foreign HostNAME still refuses (rebinding is
// a name trick, not an address trick; a named LAN host needs the
// operator allowlist).
func TestModeNoneInsecureBindAllowsPrivateLiterals(t *testing.T) {
	ts := bootNoneGateEnv(t, true)
	if status, body := noneGateReq(t, ts, http.MethodGet, "/api/v1/me", "192.168.10.20:8670", "", nil); status != http.StatusOK {
		t.Errorf("private literal Host under insecure_bind = %d (%s), want 200 (the demo's LAN shape)", status, truncStr(body, 120))
	}
	if status, _ := noneGateReq(t, ts, http.MethodGet, "/api/v1/me", "evil.example:8670", "", nil); status != http.StatusMisdirectedRequest {
		t.Errorf("foreign hostname Host under insecure_bind = %d, want 421 — the opt-in admits private ADDRESSES, never foreign NAMES", status)
	}
	// Without the opt-in the private literal refuses too: the loopback
	// bind never sees a private Host unless something is spoofing.
	ts2 := bootNoneGateEnv(t, false)
	if status, _ := noneGateReq(t, ts2, http.MethodGet, "/api/v1/me", "192.168.10.20:8670", "", nil); status != http.StatusMisdirectedRequest {
		t.Errorf("private literal Host without insecure_bind = %d, want 421", status)
	}
}

func truncStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return fmt.Sprintf("%s…", s[:n])
}
