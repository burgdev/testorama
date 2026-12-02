package main

// errors_e2e_test.go: fix-round finding 1's proof: a FAILING command
// with TESTORAMA_ERRORS_DSN set reaches the (fake) DSN endpoint before
// the process exits. The exit funnel in main (exitCode) captures the
// terminal error and flushes the async transport; a binary-level e2e
// is the only honest way to exercise main()'s os.Exit path.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestE2EFailingCommandReachesErrorDSN: `testo init` refusing to
// clobber an existing config is a fast, deterministic command failure;
// with the DSN pointed at a stub ingest, the captured error must
// arrive before exit code 1.
func TestE2EFailingCommandReachesErrorDSN(t *testing.T) {
	var mu sync.Mutex
	var events []map[string]any
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "{") {
				continue
			}
			var probe map[string]any
			if json.Unmarshal([]byte(line), &probe) == nil {
				if _, isEvent := probe["event_id"]; isEvent {
					mu.Lock()
					events = append(events, probe)
					mu.Unlock()
				}
			}
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer stub.Close()
	bin := testoramaBin(t)

	// A directory with an existing config: `testo init` refuses.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "testorama.toml"), []byte("# existing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dsn := "http://publickey@" + stub.Listener.Addr().String() + "/1"

	cmd := exec.Command(bin, "init") //nolint:gosec // G204: the suite's own binary under test (testoramaBin: this package built once into a temp dir), run with the harness's own arguments (fix-lint-gosec, R-LG-6)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TESTORAMA_ERRORS_DSN="+dsn)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("init unexpectedly succeeded (want the clobber refusal):\n%s", out)
	}
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 1 {
		t.Fatalf("init exit = %v, want exit code 1", err)
	}

	// The captured terminal error must have reached the ingest.
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(events)
		mu.Unlock()
		if n > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("failing command's error never reached the DSN stub (output: %s)", out)
		}
		time.Sleep(50 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	found := false
	for _, ev := range events {
		// CaptureException renders the error into the exception items'
		// values (not a top-level message field): search both.
		blob := fmt.Sprint(ev["message"], " ", ev["exception"])
		if strings.Contains(blob, "already exists") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the terminal error text is missing from the captured events: %v", events)
	}
}

// TestE2ECleanExitNoErrorEvents: without a failure, a successful
// command must not send error events (and without a DSN at all, the
// binary makes zero outbound connections: the zero-telemetry law at
// the CLI level).
func TestE2ECleanExitNoErrorEvents(t *testing.T) {
	var mu sync.Mutex
	var conns int
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		conns++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer stub.Close()
	bin := testoramaBin(t)

	// `testo init --print` succeeds and needs no server.
	cmd := exec.Command(bin, "init", "--print") //nolint:gosec // G204: the suite's own binary under test (testoramaBin: this package built once into a temp dir), run with the harness's own arguments (fix-lint-gosec, R-LG-6)
	cmd.Env = append(os.Environ(), "TESTORAMA_ERRORS_DSN=http://publickey@"+stub.Listener.Addr().String()+"/1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("init --print failed: %v\n%s", err, out)
	}
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if conns != 0 {
		t.Fatalf("clean command sent %d request(s) to the error ingest (error tracking must stay silent without an error)", conns)
	}
}
