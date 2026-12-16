package main

// healthcheck_e2e_test.go: the container HEALTHCHECK's client arm through
// main()'s own exit paths (openspec fix-image-hardening-2026-12-16). The
// shared helper's unit tests pin the dial itself (internal/healthcheck);
// these pin the WIRING a container runtime reads: TESTORAMA_ADDR in the
// image's spelling reaches the check, the exit codes are 0 / 1 / 2, and
// a probe's failure is never captured to the error plane — the mirror of
// TestE2EFailingCommandReachesErrorDSN (errors_e2e_test.go): every failed
// probe would otherwise report, and an outage would flood the DSN.

import (
	"bytes"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// healthcheckEnv is the harness base environment without any TESTORAMA_*
// or PORT entry (a developer's shell must not pick the address), plus the
// given entries.
func healthcheckEnv(extra ...string) []string {
	out := make([]string, 0, len(extra)+8)
	for _, kv := range e2eBaseEnv() {
		if k, _, ok := strings.Cut(kv, "="); ok && (strings.HasPrefix(k, "TESTORAMA_") || k == "PORT") {
			continue
		}
		out = append(out, kv)
	}
	return append(out, extra...)
}

// runHealth runs the built binary's healthcheck arm and returns its
// stdout, stderr and exit code.
func runHealth(t *testing.T, bin, dir string, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := e2eCommand(bin, args...)
	cmd.Dir = dir
	cmd.Env = healthcheckEnv(env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("healthcheck %v: %v", args, err)
	}
	return out.String(), errb.String(), code
}

// deadPort is the number of a loopback port nothing listens on.
func deadPort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return port
}

func TestE2EHealthcheckArm(t *testing.T) {
	bin := testoramaBin(t)
	live := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer live.Close()
	_, port, err := net.SplitHostPort(live.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	dir := t.TempDir() // no testorama.toml above it: unset means the config default

	// The image's spelling: the wildcard bind, dialed through loopback.
	out, errb, code := runHealth(t, bin, dir, []string{"TESTORAMA_ADDR=0.0.0.0:" + port}, "healthcheck")
	if code != 0 {
		t.Fatalf("a live listener: exit %d, want 0 (stdout %q, stderr %q)", code, out, errb)
	}
	for _, want := range []string{"testorama: healthcheck ok", "http://127.0.0.1:" + port + "/healthz", "200"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the pass line lacks %q: %q", want, out)
		}
	}
	if errb != "" {
		t.Fatalf("a pass wrote to stderr: %q", errb)
	}

	// --addr repeats a `serve --addr` value; --timeout bounds the dial.
	out, _, code = runHealth(t, bin, dir, nil, "healthcheck", "--addr", "127.0.0.1:"+port, "--timeout", "2s")
	if code != 0 || !strings.Contains(out, "healthcheck ok") {
		t.Fatalf("--addr/--timeout: exit %d, stdout %q", code, out)
	}

	// A dead listener: exit 1, the refusal on stderr, nothing on stdout.
	out, errb, code = runHealth(t, bin, dir, []string{"TESTORAMA_ADDR=127.0.0.1:" + deadPort(t)}, "healthcheck")
	if code != 1 || !strings.Contains(errb, "refused") || out != "" {
		t.Fatalf("a dead listener: exit %d, stdout %q, stderr %q (want exit 1, the refusal on stderr)", code, out, errb)
	}

	// TESTORAMA_ADDR unset: the config default is a kernel-picked port,
	// which cannot be probed — exit 1 naming the knob, never a silent 0.
	_, errb, code = runHealth(t, bin, dir, nil, "healthcheck")
	if code != 1 || !strings.Contains(errb, "TESTORAMA_ADDR") {
		t.Fatalf("the config default: exit %d, stderr %q (want exit 1 naming TESTORAMA_ADDR)", code, errb)
	}

	// Usage: a bad flag is 2; help is success.
	_, errb, code = runHealth(t, bin, dir, nil, "healthcheck", "--bogus")
	if code != 2 || !strings.Contains(errb, "unknown flag") {
		t.Fatalf("--bogus: exit %d, stderr %q (want exit 2)", code, errb)
	}
	out, errb, code = runHealth(t, bin, dir, nil, "healthcheck", "--help")
	if code != 0 || !strings.Contains(errb, "usage: testorama healthcheck") || out != "" {
		t.Fatalf("--help: exit %d, stdout %q, stderr %q (want exit 0, the page on stderr)", code, out, errb)
	}
}

// TestE2EHealthcheckFailureIsNeverCaptured: with the error plane wired to
// a stub DSN, a failing probe still exits 1 — and the stub sees no
// request. exitCode flushed before the process left, so a capture would
// have landed by the time Run returns; the short grace only covers the
// transport's own latency.
func TestE2EHealthcheckFailureIsNeverCaptured(t *testing.T) {
	var mu sync.Mutex
	hits := 0
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer stub.Close()
	bin := testoramaBin(t)
	dsn := "http://publickey@" + stub.Listener.Addr().String() + "/1"

	_, errb, code := runHealth(t, bin, t.TempDir(),
		[]string{"TESTORAMA_ERRORS_DSN=" + dsn, "TESTORAMA_ADDR=127.0.0.1:" + deadPort(t)}, "healthcheck")
	if code != 1 || !strings.Contains(errb, "refused") {
		t.Fatalf("a dead listener with the plane wired: exit %d, stderr %q (want exit 1, the refusal)", code, errb)
	}
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if hits != 0 {
		t.Fatalf("a failed probe reported to the error plane (%d request(s)): a liveness verdict is not a crash — every probe of an outage would flood the DSN", hits)
	}
}
