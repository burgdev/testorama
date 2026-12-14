package main

// harness_context_test.go pins the threads of fix-lint-context (design
// 3.4, R-LC-4 and R-LC-5) in the harness: the run's context is the one
// the harness's own commands and its health wait read. The fake server
// and the fake git are this test binary re-exec'd (TestMain answers the
// fake-child flag before any test runs); a fake child holds for a few
// seconds and then leaves on its own, so a harness that does NOT end it
// sees a clean exit or a live child, one that does sees the context's
// end, and no child outlives its test for long. The mutant that drops
// a thread (exec.Command for either command, h.client.Get for the
// health wait) turns its leg red.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// fakeChildFlagEnv, set to 1, tells TestMain this process is a fake
// child (the scratch server, or git): it stands still for a while.
const fakeChildFlagEnv = "TESTORAMA_AUDIT_FAKE_CHILD"

// fakeChildHold is how long a fake child holds before it leaves on its
// own (exit 0): well past every bound the tests read, so a child that
// is still there at a bound was not ended, and none outlives its test.
const fakeChildHold = 5 * time.Second

// TestMain is the fake child's entry point, else the package's tests.
func TestMain(m *testing.M) {
	if os.Getenv(fakeChildFlagEnv) == "1" {
		time.Sleep(fakeChildHold)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// markFakeChildParent marks this process as a fake child's parent (the
// flag rides os.Environ() into what the harness starts).
func markFakeChildParent(t *testing.T) {
	t.Helper()
	t.Setenv(fakeChildFlagEnv, "1")
}

// selfExecutable is this test binary's path (the fake children's body).
func selfExecutable(t *testing.T) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return self
}

// serverChildEnded reports whether the harness's server child is gone:
// never started, or waited for already (os.ErrProcessDone). A live or
// an unreaped child answers false; signal 0 probes and signals nothing.
func serverChildEnded(h *harness) bool {
	if h.serverCmd == nil || h.serverCmd.Process == nil {
		return true
	}
	return errors.Is(h.serverCmd.Process.Signal(syscall.Signal(0)), os.ErrProcessDone)
}

// endFailedStart cleans up after a startServer that returned an error:
// the child is killed if it is still there, the monitors are stopped,
// the log closed. (The harness's own stopServer belongs to a server
// that came up: run() never stops a failed start, and the health loop
// may have read serverDone's one answer.)
func endFailedStart(h *harness) {
	if h.serverCmd != nil && h.serverCmd.Process != nil {
		_ = h.serverCmd.Process.Kill()
	}
	if h.serverMon != nil {
		h.serverMon.stop()
	}
	if h.serverRSS != nil {
		h.serverRSS.stop()
	}
	if h.serverLog != nil {
		_ = h.serverLog.Close()
	}
}

// TestStartServerReadsTheRunContext: the run's context ends the moment
// the server is first asked for its health. The health wait then
// returns the context's error, never "ready" (M-C4: the request carries
// the context), and the server child is ended by the context (M-C6:
// the child runs on it).
func TestStartServerReadsTheRunContext(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "logs"), 0o700); err != nil {
		t.Fatal(err)
	}
	// The health wait's target: it ends the run's context on the first
	// request, then holds. A request that carries the context is gone at
	// once; one that does not waits the hold out and is told "ready".
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		cancel()
		select {
		case <-r.Context().Done():
			return
		case <-time.After(fakeChildHold):
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	markFakeChildParent(t)

	h := &harness{dir: dir, binServer: selfExecutable(t), baseURL: srv.URL, client: srv.Client()}
	defer endFailedStart(h)

	err := h.startServer(ctx)
	if n := hits.Load(); n != 1 {
		t.Fatalf("the health wait reached the server %d time(s), want exactly 1 (startServer: %v): the test's own premise", n, err)
	}
	if err == nil {
		t.Fatal("M-C4: the health wait reported the server ready after the run's context ended: its request did not carry the context")
	}
	// M-C6: the child the harness started is ended by the context. The
	// kill lands as the context ends, before the health wait returns; a
	// child still there now is the mutant's (it would leave on its own
	// only after fakeChildHold).
	deadline := time.Now().Add(time.Second)
	for !serverChildEnded(h) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !serverChildEnded(h) {
		t.Fatal("M-C6: the server child outlived the run's context (still running after startServer returned)")
	}
}

// TestGitSHAReadsTheRunContext: on a dead run context the harness's own
// git command never runs to its end (M-C6 for the command).
func TestGitSHAReadsTheRunContext(t *testing.T) {
	dir := t.TempDir()
	// git is this test binary under the name the harness exec's.
	if err := os.Symlink(selfExecutable(t), filepath.Join(dir, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	markFakeChildParent(t)

	h := &harness{repo: dir}
	ctx, cancel := context.WithCancel(t.Context())
	cancel() // the run's context, already dead

	sha, err := h.gitSHA(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("M-C6: git did not end with the run's dead context: sha=%q err=%v", sha, err)
	}
}
