package main

// startup_test.go — the fast-startup law pinned (openspec
// add-serverless-deploy tasks 6 + 4b): a cold binary against a live
// Postgres answers readyz 200 in < 500ms (listener binds first, heavy
// init lands behind it — see serve.go), and the `jobs` one-shot pass
// completes with exit 0 + JSON summaries, twice in a row (idempotent;
// the advisory lock is released by the first pass). Skips with a clear
// note when the docker socket is unavailable — the same posture as the
// ops PG parity suite.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// startPG boots one Postgres for the budget + jobs tests (migrated by
// the TEST process: serve boots with migrations OFF by default — the
// deploy step, exactly what `jobs` does in production, ran here).
func startPG(t *testing.T) (*db.DB, string) {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — srv startup budget skipped (the sqlite-flavored surface tests cover the rest): %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d, dsn
}

// freePort picks an unused TCP port (bind :0, read it, close).
func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	return p
}

// TestSrvStartupBudget: exec → first readyz 200 in < 500ms, healthz
// answering before it (liveness never waits on init — a platform probe
// during cold start gets answers, not refused connections).
func TestSrvStartupBudget(t *testing.T) {
	_, dsn := startPG(t)
	bin := buildSrv(t)
	port := freePort(t)

	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(),
		"TESTORAMA_ADDR=127.0.0.1:"+fmt.Sprint(port),
		"TESTORAMA_DB="+dsn,
		"TESTORAMA_STORAGE=fs://"+t.TempDir(),
		"TESTORAMA_AUTH=none",
	)
	// Child output lands in a FILE, never a shared strings.Builder: the
	// exec package copies pipes from its own goroutine, and a Fatalf
	// reading the builder while that goroutine writes is a data race
	// (seen under -race on the first run of this test).
	logPath := filepath.Join(t.TempDir(), "boot.log")
	bootFile, ferr := os.Create(logPath)
	if ferr != nil {
		t.Fatal(ferr)
	}
	cmd.Stdout, cmd.Stderr = bootFile, bootFile
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	client := &http.Client{Timeout: 2 * time.Second}

	start := time.Now()
	deadline := time.Now().Add(30 * time.Second)
	readyAt := time.Time{}
	healthzSeen := false
	for time.Now().Before(deadline) {
		if !healthzSeen {
			if resp, err := client.Get(base + "/healthz"); err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					healthzSeen = true
				}
			}
		}
		resp, err := client.Get(base + "/readyz")
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				readyAt = time.Now()
				break
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	if readyAt.IsZero() {
		log, _ := os.ReadFile(logPath)
		t.Fatalf("server never became ready within 30s — boot log:\n%s", log)
	}
	elapsed := readyAt.Sub(start)
	if !healthzSeen {
		t.Errorf("healthz never answered 200 during boot (liveness must not wait on heavy init)")
	}
	t.Logf("srv cold start: exec → readyz 200 in %s (budget 500ms); healthz answered during init: %v",
		elapsed.Round(time.Millisecond), healthzSeen)
	if elapsed >= 500*time.Millisecond {
		log, _ := os.ReadFile(logPath)
		t.Errorf("cold start to readyz took %s (budget 500ms) — boot log:\n%s", elapsed.Round(time.Millisecond), log)
	}

	// The shell-path notice (task 2) rides the booted server: the flavor
	// serves no SPA, the notice + hosted-UI redirect answer instead.
	resp, err := client.Get(base + "/projects")
	if err != nil {
		t.Fatalf("notice probe: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "API only") {
		t.Errorf("shell path did not answer the JSON notice: %d %s", resp.StatusCode, body)
	}
}

// TestSrvJobsOneShotPG: the platform-scheduled pass against a live PG —
// exit 0, migrated, every job summarized; a second immediate pass also
// exits 0 (the advisory lock was released; the job leases expired or
// were released — idempotent maintenance).
func TestSrvJobsOneShotPG(t *testing.T) {
	_, dsn := startPG(t)
	bin := buildSrv(t)
	dir := t.TempDir()

	run := func() (string, string, int) {
		cmd := exec.Command(bin, "jobs")
		cmd.Env = append(os.Environ(),
			"TESTORAMA_DB="+dsn,
			"TESTORAMA_STORAGE=fs://"+dir,
		)
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		code := 0
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("run jobs: %v", err)
		}
		return stdout.String(), stderr.String(), code
	}
	stdout, stderr, code := run()
	if code != 0 {
		t.Fatalf("jobs pass 1: exit %d\nstderr:\n%s", code, stderr)
	}
	var summary map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &summary); err != nil {
		t.Fatalf("jobs stdout is not one JSON object: %v\n%s", err, stdout)
	}
	if m, _ := summary["migrated"].(bool); !m {
		t.Errorf("jobs pass 1: migrated flag false (summary %v)", summary)
	}
	jobs, _ := summary["jobs"].([]any)
	if len(jobs) < 3 {
		t.Errorf("jobs pass 1: expected gc+audit-prune+quota+analytics summaries, got %d (%v)", len(jobs), summary)
	}
	for _, j := range jobs {
		m, _ := j.(map[string]any)
		if outcome, _ := m["outcome"].(string); outcome == "error" {
			t.Errorf("jobs pass 1: job errored: %v", m)
		}
	}
	// Second pass: idempotent, lock released — still exit 0.
	stdout2, stderr2, code2 := run()
	if code2 != 0 {
		t.Fatalf("jobs pass 2: exit %d\nstdout:\n%s\nstderr:\n%s", code2, stdout2, stderr2)
	}
	if !strings.Contains(stdout2, `"migrated": true`) {
		t.Errorf("jobs pass 2: expected a full (migrated) pass again, got %s", stdout2)
	}
}

// TestSrvPortBinding: the platform contract — PORT binds 0.0.0.0:$PORT
// when no address is configured; an explicit TESTORAMA_ADDR wins over
// PORT. Uses an UNREACHABLE postgres DSN on purpose: the listener binds
// FIRST (the fast-startup law), healthz answers while db.Open retries —
// proving the ordering, no container needed.
func TestSrvPortBinding(t *testing.T) {
	bin := buildSrv(t)
	port := freePort(t)
	other := freePort(t)

	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(),
		"PORT="+fmt.Sprint(port),
		"TESTORAMA_DB=postgres://127.0.0.1:1/nope?sslmode=disable", // unreachable; openPostgres retries ~60s
		"TESTORAMA_STORAGE=fs://"+filepath.Join(t.TempDir(), "objects"),
		"TESTORAMA_AUTH_INSECURE_BIND=1", // 0.0.0.0:$PORT is not loopback; auth=none needs the opt-in
	)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	client := &http.Client{Timeout: 2 * time.Second}

	up := false
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := client.Get(base + "/healthz"); err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			up = resp.StatusCode == http.StatusOK
			if up {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !up {
		t.Fatalf("healthz never answered on 0.0.0.0:$PORT (PORT=%d)", port)
	}
	// readyz must be the honest "starting" 503 — the DB is unreachable.
	if resp, err := client.Get(base + "/readyz"); err == nil {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("readyz during heavy init: %d, want 503 starting", resp.StatusCode)
		}
	}
	// The PORT phase is done: stop the first server BEFORE proving the
	// override — its listener would otherwise answer on `port` forever.
	_ = cmd.Process.Kill()
	_ = cmd.Wait()

	// TESTORAMA_ADDR wins over PORT: a second boot with both set binds
	// the explicit address only.
	cmd2 := exec.Command(bin)
	cmd2.Env = append(os.Environ(), "TESTORAMA_ADDR=127.0.0.1:"+fmt.Sprint(other),
		"PORT="+fmt.Sprint(port),
		"TESTORAMA_DB=postgres://127.0.0.1:1/nope?sslmode=disable",
		"TESTORAMA_STORAGE=fs://"+filepath.Join(t.TempDir(), "objects"),
	)
	if err := cmd2.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd2.Process.Kill() })
	base2 := fmt.Sprintf("http://127.0.0.1:%d", other)
	up2 := false
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := client.Get(base2 + "/healthz"); err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			up2 = resp.StatusCode == http.StatusOK
			if up2 {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !up2 {
		t.Fatalf("TESTORAMA_ADDR did not win over PORT (nothing on %s)", base2)
	}
	if resp, err := client.Get(base + "/healthz"); err == nil {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			t.Errorf("the first server's port answered for the second boot — PORT overrode TESTORAMA_ADDR")
		}
	}
}
