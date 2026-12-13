// FIX-review integration tests (change add-auth-config): SSE testRun-topic
// isolation end-to-end, admin-token rotation digest round-trip across a
// simulated restart, pre-auth per-IP 429 on token hammering, and the
// rejected-reload ops alarm (audit row + event_outbox event).
package server_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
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
	ts2 := serveEnv(t, srv2)
	do := func(token string) int {
		req, _ := http.NewRequest("GET", ts2.URL+"/api/v1/admin/keys", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := ts2.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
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
	// Configure a small pre-auth per-IP cap (6/min, refill 0.1 tokens/s =
	// 1 token / 10 s; 12 requests fail to trip only if T >= 60 s, < 0.20 req/s
	// — a 300x lower throughput cliff than the production 600/min 720-request
	// loop, while TestIPRateLimitDefaultZeroUsesDefaultIPPerMin pins the
	// 0 -> DefaultIPPerMin (600) default at a frozen clock;
	// fix-test-mechanics-batch-4 Item 3).
	dir := t.TempDir()
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after listener & server close
	objDir := filepath.Join(dir, "objects")
	st, err := storage.NewFS(objDir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + objDir,
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		AuthMode:           config.AuthKeys,
		AdminToken:         adminToken,
		KeyPepper:          "integration-pepper",
		TrustedProxies:     []string{"127.0.0.1/32", "::1/128"},
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(objDir),
	})
	const capPerMin = 6
	const hammerN = 12
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{IPRatePerMin: capPerMin})
	ts := serveEnv(t, srv)

	callAs := func(clientIP, token string) (int, http.Header, map[string]any) {
		t.Helper()
		req, rerr := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/projects/ci/testruns", nil)
		if rerr != nil {
			t.Fatal(rerr)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Forwarded-For", clientIP)
		resp, derr := ts.Client().Do(req)
		if derr != nil {
			t.Fatal(derr)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		return resp.StatusCode, resp.Header, body
	}

	const ipA = "198.51.100.10"
	const ipB = "198.51.100.20"
	const unknownTok = "tor_hammerunknownbutshaped0123456789"

	codes := map[int]int{}
	hammerStart := time.Now()
	for range hammerN {
		status, hdr, body := callAs(ipA, unknownTok)
		codes[status]++
		if status == http.StatusTooManyRequests {
			ra, perr := strconv.Atoi(hdr.Get("Retry-After"))
			if perr != nil || ra <= 0 {
				t.Fatalf("429 missing positive integer Retry-After header, got %q", hdr.Get("Retry-After"))
			}
			if body["error"] != "rate-limited" || body["message"] != "per-IP rate limit exceeded" {
				t.Fatalf("429 body = %v, want error=rate-limited message='per-IP rate limit exceeded'", body)
			}
		}
	}
	hammerElapsed := time.Since(hammerStart)
	t.Logf("hammer (%d/min, N=%d): elapsed=%v rate=%.2f req/s codes=%v",
		capPerMin, hammerN, hammerElapsed.Round(time.Millisecond), float64(hammerN)/hammerElapsed.Seconds(), codes)
	if codes[http.StatusTooManyRequests] == 0 {
		t.Fatalf("%d hammering requests from %s never hit the pre-auth per-IP cap (%d/min): %v", hammerN, ipA, capPerMin, codes)
	}
	if codes[http.StatusUnauthorized] < capPerMin {
		t.Fatalf("hammering did not reach authn before the cap (%d): %v", capPerMin, codes)
	}
	if codes[http.StatusUnauthorized]+codes[http.StatusTooManyRequests] != hammerN {
		t.Fatalf("unexpected statuses while hammering: %v", codes)
	}

	// Per-IP isolation: while ipA is exhausted, a distinct client ipB is not
	// throttled (unknown token reaches authn -> 401; valid admin token -> 200).
	if stBUnknown, _, body := callAs(ipB, unknownTok); stBUnknown != http.StatusUnauthorized {
		t.Fatalf("distinct IP %s with unknown token = %d %v, want 401 (must not share %s's exhausted bucket)", ipB, stBUnknown, body, ipA)
	}
	if stBAdmin, _, body := callAs(ipB, adminToken); stBAdmin != http.StatusOK {
		t.Fatalf("distinct IP %s with admin token = %d %v, want 200 (must not be throttled by %s)", ipB, stBAdmin, body, ipA)
	}
}

// --- 10: rejected reload raises the ops alarm ---------------------------------------

func TestConfigReloadRejectAlarmIntegration(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.MkdirAll(dir, 0o750); err != nil {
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
	ts := serveEnv(t, srv)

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
		defer resp.Body.Close()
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
