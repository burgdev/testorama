// FIX-review integration tests (change add-auth-config): SSE testRun-topic
// isolation end-to-end, admin-token rotation digest round-trip across a
// simulated restart, pre-auth per-IP 429 on token hammering, and the
// rejected-reload ops alarm (audit row + event_outbox event).
package server_test

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// --- 1: SSE testRun topics (integration) --------------------------------------------

func TestEventsTestRunTopicLeakIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	_, token := e.createKey(keyBody("scoped", []string{"ci"}, nil, ""))

	// project-scoped key subscribing a caller-chosen testRun id: denied in
	// the middleware (403, JSON error) — the SSE handler never starts, and
	// the body carries no testRun-id echo (no existence oracle).
	status, _, body := e.call("GET", "/api/v1/events?topics=testrun.victim-testRun-id", token, nil, nil)
	if status != http.StatusForbidden {
		t.Fatalf("testRun topic for scoped key = %d %v", status, body)
	}
	if raw, _ := json.Marshal(body); strings.Contains(string(raw), "victim-testRun-id") {
		t.Fatalf("error body echoes the testRun id: %v", body)
	}
	// the admin (unrestricted) token opens the stream
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/events?topics=testrun.anything", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin testRun-topic stream = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("stream content-type = %q", ct)
	}
	buf := make([]byte, 64)
	n, _ := resp.Body.Read(buf) // the immediate "connected" comment
	if n == 0 {
		t.Fatal("stream produced no immediate bytes (handler stalled?)")
	}
}

// --- 2: admin-token rotation digest round-trip -------------------------------------

const rotatedAdminToken = "tor_RotatedAdminToken1234567890123456"

func TestAdminTokenRotationDigestRoundTripIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil) // boots with the known env admin token

	// shape validation: a non-token value is refused, nothing stored
	status, _, _ := e.admin("PUT", "/api/v1/settings",
		strings.NewReader(`{"name":"auth.admin_token","value":"not-a-token"}`))
	if status != http.StatusBadRequest {
		t.Fatalf("malformed rotation accepted: %d", status)
	}

	// rotate: the route must store the DIGEST (bootstrap-compatible), never
	// the raw token — a raw row would corrupt the next boot's
	// hex.DecodeString → permanent admin lockout + plaintext at rest.
	status, _, body := e.admin("PUT", "/api/v1/settings",
		strings.NewReader(`{"name":"auth.admin_token","value":"`+rotatedAdminToken+`"}`))
	if status != http.StatusOK {
		t.Fatalf("rotation = %d %v", status, body)
	}
	var stored string
	if err := e.dbh.Read.QueryRow(
		`SELECT value FROM settings WHERE name = 'auth.admin_token'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == rotatedAdminToken || len(stored) != 64 {
		t.Fatalf("stored admin_token is not a sha256-hex digest: %q", stored)
	}
	if _, err := hex.DecodeString(stored); err != nil {
		t.Fatalf("stored digest not hex-decodable (bootstrap would fail): %v", err)
	}

	// live middleware picked the rotation up: new token works, old fails
	if status, _, _ := e.call("GET", "/api/v1/admin/keys", rotatedAdminToken, nil, nil); status != http.StatusOK {
		t.Fatalf("rotated token rejected on the live server: %d", status)
	}
	if status, _, _ := e.call("GET", "/api/v1/admin/keys", adminToken, nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("pre-rotation token still accepted: %d", status)
	}

	// simulated restart: a fresh server on the same DB with NO env token
	// re-bootstraps from the stored digest — the rotated token survives.
	objDir := filepath.Join(t.TempDir(), "objects")
	st, err := storage.NewFS(objDir)
	if err != nil {
		t.Fatal(err)
	}
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg2 := &config.Config{
		Addr: ":0", DBURL: "sqlite://restarted", StorageURL: "fs://" + objDir, DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: "",
		KeyPepper: "integration-pepper",
	}
	srv2 := server.New(cfg2, e.dbh, st, svc, ops.NewChecker(objDir))
	ts2 := httptest.NewServer(srv2.Handler())
	defer ts2.Close()
	do := func(token string) int {
		req, _ := http.NewRequest("GET", ts2.URL+"/api/v1/admin/keys", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := ts2.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if got := do(rotatedAdminToken); got != http.StatusOK {
		t.Fatalf("after restart the rotated token = %d, want 200 (digest corrupted?)", got)
	}
	if got := do(adminToken); got != http.StatusUnauthorized {
		t.Fatalf("after restart the pre-rotation token = %d, want 401", got)
	}
}

// --- 6: pre-auth per-IP cap over HTTP ------------------------------------------------

func TestIPRateLimitHammerIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil) // fresh env: the probe IP's bucket starts full
	codes := map[int]int{}
	// 720 against the 600/min cap: the 120-request margin absorbs the
	// bucket's refill under load — a full battery shares the machine, and
	// at ~10 tokens/s refilled the trailing requests must still outrun
	// the refill (the old 620 margin flaked exactly there).
	for i := 0; i < 720; i++ {
		status, _, _ := e.call("GET", "/api/v1/projects/ci/testruns",
			"tor_hammerunknownbutshaped0123456789", nil, nil)
		codes[status]++
	}
	if codes[http.StatusTooManyRequests] == 0 {
		t.Fatalf("720 hammering requests never hit the pre-auth per-IP cap (600/min): %v", codes)
	}
	if codes[http.StatusUnauthorized] < 100 {
		t.Fatalf("hammering did not reach authn before the cap: %v", codes)
	}
	if codes[http.StatusUnauthorized]+codes[http.StatusTooManyRequests] != 720 {
		t.Fatalf("unexpected statuses while hammering: %v", codes)
	}
}

// --- 10: rejected reload raises the ops alarm ---------------------------------------

func TestConfigReloadRejectAlarmIntegration(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("limits:\n  max_body_mb: 64\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := newAuthEnv(t, nil)
	st, _ := storage.NewFS(filepath.Join(dir, "objects"))
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg := &config.Config{Addr: ":0", DBURL: "sqlite://x", StorageURL: "fs://x", DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: adminToken,
		KeyPepper: "integration-pepper", EnvSet: map[string]bool{}}
	mgr, err := config.NewManager(cfg, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := server.NewWithOptions(cfg, e.dbh, st, svc, nil, server.Options{Manager: mgr})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	outboxCount := func() int {
		var n int
		if err := e.dbh.Read.QueryRow(
			`SELECT COUNT(*) FROM event_outbox WHERE event_type = 'config.reload_rejected'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	reload := func() int {
		req, _ := http.NewRequest("POST", ts.URL+"/api/v1/admin/config/reload", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	if outboxCount() != 0 {
		t.Fatal("fixture assumption: alarm rows already present")
	}
	// invalid reload → 409 + audit row + event_outbox alarm
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("limits:\n  max_body_mb: banana\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if status := reload(); status != http.StatusConflict {
		t.Fatalf("invalid reload = %d", status)
	}
	if n := outboxCount(); n != 1 {
		t.Fatalf("rejected reload emitted %d outbox alarms, want 1", n)
	}
	_, _, audit := e.admin("GET", "/api/v1/admin/audit?limit=5", nil)
	rows, _ := audit["data"].([]any)
	found := false
	if rows != nil {
		if m, _ := rows[0].(map[string]any); m != nil && m["action"] == "config.reload.rejected" {
			found = true
		}
	}
	if !found {
		t.Fatalf("audit row missing after rejected reload: %v", audit)
	}

	// a VALID reload emits no further alarm (exactly-once per rejection)
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("limits:\n  max_body_mb: 8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if status := reload(); status != http.StatusOK {
		t.Fatalf("valid reload = %d", status)
	}
	if n := outboxCount(); n != 1 {
		t.Fatalf("valid reload changed the alarm count: %d", n)
	}
	_ = fmt.Sprint()
}
