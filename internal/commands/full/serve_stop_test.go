package full

// serve_stop_test.go — THE STOP-PATH PINS of add-full-server-close (design
// R-F1 and R-F6): the full server closes the server it built on EVERY exit
// path after the construction, by the one deferred call registered at the
// construction (closeServer), so the planes settle before the database
// closes.
//
// THE NAMED MUTANTS each pin is red under (design R-F6):
//
//   - TestServeClosesItsServerOnEveryExit (PIN A, in-process): the defer
//     removed → the seam never ran; the branch-only shape (Close in the
//     ctx.Done() and worker-only branches alone) → the reconcile-interval
//     return never closes.
//   - TestServeGracefulStopClosesItsServer (PIN B, a helper process): the
//     defer removed → no marker: the child exits 0 with its planes alive,
//     and the marker is the only thing that tells the two apart.
//   - TestServeGracefulStopBoundsTheTelemetryFlush (PIN B's second run, the
//     code review of record's item 1): the deferred OTel shutdown on an
//     unbounded context → with OTel on and its collector refusing, the
//     stop waits out the exporters' own timeouts (SIGTERM to exit 11 s
//     measured at the unfixed tree), red at the 5 s stop bound.
//
// Every pin boots through TESTORAMA_DB and TESTORAMA_STORAGE set to a temp
// dir — the names the config reads (manager.go's env set, config.go's
// envOr) — never the defaults: under the default names a pin would create a
// real database inside this package's directory.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/server"
)

// serveStopBoot points a full-server boot at a throwaway temp dir: the
// loopback bind, a temp SQLite database and a temp storage root under the
// REAL env names, and an empty config dir. It returns nothing: the env is
// the boot's input (t.Setenv for the in-process pin; the child's
// environment for the helper process).
func serveStopBoot(dir string) map[string]string {
	return map[string]string{
		"TESTORAMA_ADDR":       "127.0.0.1:0",
		"TESTORAMA_DB":         "sqlite://" + filepath.Join(dir, "testorama.db"),
		"TESTORAMA_STORAGE":    "fs://" + filepath.Join(dir, "storage"),
		"TESTORAMA_CONFIG_DIR": filepath.Join(dir, "config"),
	}
}

// TestServeClosesItsServerOnEveryExit is PIN A (design R-F6), in-process
// and cheap: Serve boots through the real env names and exits at the FIRST
// return after the construction that needs no listener, no signal and no
// TLS — the reconcile-interval parse error (TESTORAMA_RECONCILE_INTERVAL
// is not a duration). closeServer is swapped for a seam that records the
// server and calls the real Close. Asserted: Serve returns the interval
// error; the seam ran EXACTLY once with a non-nil server; and
// WaitPluginTeardown is closed at the seam's return — the real Close
// settled the plane. Red under the defer-removed mutant (the seam never
// ran) and under the branch-only shape (that return never closes). The
// boot's migrate is the env-boot cost the ledger names (about 4 s under
// race); the test does not run in parallel (it sets env).
func TestServeClosesItsServerOnEveryExit(t *testing.T) {
	// An empty config dir: the boot validates it (an invalid one is a boot
	// error BEFORE the construction).
	boot := t.TempDir()
	if err := os.Mkdir(filepath.Join(boot, "config"), 0o750); err != nil {
		t.Fatal(err)
	}
	for k, v := range serveStopBoot(boot) {
		t.Setenv(k, v)
	}
	t.Setenv("TESTORAMA_RECONCILE_INTERVAL", "not-a-duration")

	var closed []*server.Server
	var settled []bool
	prev := closeServer
	closeServer = func(s *server.Server) {
		closed = append(closed, s) // Serve runs its defers on this goroutine: no lock
		s.Close()
		select {
		case <-s.WaitPluginTeardown():
			settled = append(settled, true)
		default:
			settled = append(settled, false)
		}
	}
	t.Cleanup(func() { closeServer = prev })

	err := Serve(nil)
	if err == nil || !strings.Contains(err.Error(), "TESTORAMA_RECONCILE_INTERVAL") {
		t.Fatalf("Serve returned %v, want the reconcile-interval error (the first exit after the construction)", err)
	}
	if len(closed) != 1 || closed[0] == nil {
		t.Fatalf("closeServer ran %d times (servers %v), want exactly once with the server Serve built", len(closed), closed)
	}
	if !settled[0] {
		t.Fatal("the plugin plane was unsettled at closeServer's return: the seam did not run the real Close")
	}
}

// serveStopHelperEnv, set to 1, tells TestServeStopHelper that this process
// is PIN B's helper (the classic re-exec: the test binary runs itself).
const serveStopHelperEnv = "TESTORAMA_SERVE_STOP_HELPER"

// serveStopMarker is the line the helper's closeServer seam writes to
// stderr before the real Close: its position (after "serving on") and its
// presence are PIN B's readings.
const serveStopMarker = "closeServer: called"

// TestServeStopHelper is PIN B's helper process body (design R-F6): in the
// parent's run it returns at once (nothing to do); re-exec'd with
// serveStopHelperEnv=1 and -test.run=^TestServeStopHelper$, it replaces
// closeServer with a seam that writes the marker and calls the real Close,
// then serves until the parent's SIGTERM. Serve's graceful return is the
// pass (the process exits 0); an error fails the helper (exit 1).
func TestServeStopHelper(t *testing.T) {
	if os.Getenv(serveStopHelperEnv) != "1" {
		return
	}
	prev := closeServer
	closeServer = func(s *server.Server) {
		fmt.Fprintln(os.Stderr, serveStopMarker)
		prev(s)
	}
	if err := Serve(nil); err != nil {
		t.Fatalf("serve: %v", err)
	}
}

// serveStopLog captures the helper's stderr line by line and closes
// `serving` when the boot banner's "serving on" line lands (exec's copying
// goroutine writes it: the lines are guarded, the signal is a channel).
type serveStopLog struct {
	mu      sync.Mutex
	pending string
	lines   []string
	serving chan struct{}
	once    sync.Once
}

func newServeStopLog() *serveStopLog {
	return &serveStopLog{serving: make(chan struct{})}
}

func (l *serveStopLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pending += string(p)
	for {
		i := strings.IndexByte(l.pending, '\n')
		if i < 0 {
			break
		}
		line := l.pending[:i]
		l.pending = l.pending[i+1:]
		l.lines = append(l.lines, line)
		if strings.Contains(line, "serving on") {
			l.once.Do(func() { close(l.serving) })
		}
	}
	return len(p), nil
}

// index returns the first line containing s, or -1.
func (l *serveStopLog) index(s string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, line := range l.lines {
		if strings.Contains(line, s) {
			return i
		}
	}
	return -1
}

func (l *serveStopLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

// serveStopPin is PIN B's body (design R-F6), the helper process: the test
// binary re-executes itself (os.Executable(), -test.run=^TestServeStopHelper$,
// serveStopHelperEnv=1) over a fresh temp boot with a VALID reconcile
// interval (the loop off: the stop path under test is the listener's) and
// the extra environment (OTel's endpoint for the second run). The parent
// waits for "serving on", sends SIGTERM, and asserts: the marker appears
// AFTER the "serving on" line (the server existed and served before it was
// closed); the child exits 0 within stopBound; and the exit is NOT a signal
// death (`ExitCode() == 0`: Go reports a signal death as -1 with the state
// marked signaled, so "never 143" is no reading — a child that died by the
// SIGTERM never reached the graceful stop at all). SIGTERM to exit is
// logged on the pass and NAMED on the bound's failure. Serial by nature: a
// child process and a loopback port (no t.Parallel). The child cannot
// outlive a failed test: a cleanup kills it.
func serveStopPin(t *testing.T, extraEnv []string, stopBound time.Duration) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	env := append(os.Environ(), serveStopHelperEnv+"=1", "TESTORAMA_RECONCILE_INTERVAL=0")
	env = append(env, extraEnv...)
	boot := serveStopBoot(t.TempDir())
	if err := os.MkdirAll(boot["TESTORAMA_CONFIG_DIR"], 0o750); err != nil {
		t.Fatal(err)
	}
	for k, v := range boot {
		env = append(env, k+"="+v)
	}
	cmd := exec.Command(self, "-test.run=^TestServeStopHelper$", "-test.timeout=2m") //nolint:gosec // G204: the test binary re-executes itself (os.Executable()) with this test's own constant argv, no untrusted input (add-full-server-close, R-F6)
	cmd.Env = env
	stderr := newServeStopLog()
	var stdout bytes.Buffer
	cmd.Stderr, cmd.Stdout = stderr, &stdout
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the helper: %v", err)
	}
	exited := make(chan error, 1)
	done := make(chan struct{}) // closed after Wait returned: the cleanup's and the boot wait's reading, whatever the test consumed
	go func() { exited <- cmd.Wait(); close(done) }()
	t.Cleanup(func() {
		select {
		case <-done:
		default:
			_ = cmd.Process.Kill()
			<-done
		}
	})

	// The boot (config, migrate, bind) under race: bounded generously. A
	// child that DIED at boot is named with its output, not waited out (the
	// code review of record, item 3: a boot refusal used to cost the whole
	// 120 s). `done` does not consume `exited`, so the stop's select below
	// still reads the exit itself.
	select {
	case <-stderr.serving:
	case <-done:
		t.Fatalf("the helper exited before serving on; stderr:\n%s\nstdout:\n%s", stderr.String(), stdout.String())
	case <-time.After(120 * time.Second):
		t.Fatalf("the helper never reported serving on; stderr:\n%s\nstdout:\n%s", stderr.String(), stdout.String())
	}
	sigterm := time.Now()
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatalf("SIGTERM the helper: %v", err)
	}
	select {
	case werr := <-exited:
		if werr != nil {
			var ee *exec.ExitError
			if errors.As(werr, &ee) && ee.ExitCode() == -1 {
				t.Fatalf("the helper died by a signal (%s), never reaching the graceful stop; stderr:\n%s", ee.ProcessState, stderr.String())
			}
			t.Fatalf("the helper exited %v, want 0; stderr:\n%s", werr, stderr.String())
		}
		t.Logf("SIGTERM to exit: %v (the stop bound: %v)", time.Since(sigterm), stopBound)
	case <-time.After(stopBound):
		// The bound was crossed: name how long the stop really took, under a
		// second generous wait — a wedged child still FAILS here (the cleanup
		// kills it), never hangs.
		select {
		case werr := <-exited:
			exit := "0"
			if werr != nil {
				exit = werr.Error()
			}
			t.Fatalf("the helper took %v from SIGTERM to exit, over its %v stop bound (exit %s); stderr:\n%s", time.Since(sigterm), stopBound, exit, stderr.String())
		case <-time.After(time.Minute):
			t.Fatalf("the helper had not exited %v after SIGTERM (stop bound %v); stderr:\n%s", time.Since(sigterm), stopBound, stderr.String())
		}
	}

	serving, marker := stderr.index("serving on"), stderr.index(serveStopMarker)
	if marker < 0 {
		t.Fatalf("closeServer never ran on the graceful stop: no %q line; stderr:\n%s", serveStopMarker, stderr.String())
	}
	if marker < serving {
		t.Fatalf("the closeServer marker (%d) precedes the serving-on banner (%d): the server was closed before it served; stderr:\n%s", marker, serving, stderr.String())
	}
}

// TestServeGracefulStopClosesItsServer is PIN B (design R-F6), the helper
// process, OTel off: the stop path under test is the listener's, and the
// stop bound is the worst case without OTel — the Shutdown's 10 s plus
// Close's 35 s; a healthy stop is about a second. Red under the
// defer-removed mutant: no marker, the child exits 0 with its planes
// alive.
func TestServeGracefulStopClosesItsServer(t *testing.T) {
	serveStopPin(t, nil, 45*time.Second)
}

// TestServeGracefulStopBoundsTheTelemetryFlush is PIN B's SECOND RUN (the
// code review of record, item 1; the delta's scenario "The telemetry flush
// cannot hold the stop"): OTel on, pointed at a collector that refuses
// (127.0.0.1:1 — a well-formed endpoint, so the boot proceeds; a malformed
// one is a boot refusal, the boot wait's reading), so the OTel shutdown
// deferred at Serve's return FLUSHES to nowhere. It runs BEFORE closeServer
// (LIFO over the registration order), so unbounded it held the stop for the
// exporters' own timeouts — SIGTERM to exit 11.09 s measured at the unfixed
// tree, the code review of record — and a default `docker stop` (10 s)
// killed the process before Close ran. With its own bound,
// `otelShutdownWait` (2 s), SIGTERM to exit is about 3 s: the pin's stop
// bound is 5 s, and the marker still has to appear after "serving on"
// (Close ran before the exit). Red under the mutant "the deferred shutdown
// on an unbounded context" (11 s, over the bound); red under "defer
// removed" as the first run is (no marker).
func TestServeGracefulStopBoundsTheTelemetryFlush(t *testing.T) {
	serveStopPin(t, []string{"TESTORAMA_OTEL=otel://127.0.0.1:1"}, 5*time.Second)
}
