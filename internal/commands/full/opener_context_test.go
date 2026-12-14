package full

// opener_context_test.go pins M-C6 of fix-lint-context (design 3.4,
// R-LC-4) for the browser opener: the child is started, the command
// returns without waiting for it, and the command's cancel does not kill
// it (the browser outlives the command that opened it). The opener is
// this test binary re-exec'd: TestMain answers the fake-opener flag
// before any test runs, so a symlink named for the platform's opener on
// PATH is the "fake opener binary in a temp dir". The mutant that hands
// the opener the parent context kills the child at cancel() and turns the
// test red.

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeOpenerFlagEnv, set to 1, tells TestMain this process is the opener
// (the directory it reports into is the one it was exec'd from: no path
// travels through the environment).
const fakeOpenerFlagEnv = "TESTORAMA_FAKE_OPENER"

// TestMain is the fake opener's entry point (re-exec'd as xdg-open/open
// with the URL as the only argument), else the package's tests.
func TestMain(m *testing.M) {
	if os.Getenv(fakeOpenerFlagEnv) == "1" {
		fakeOpener()
		return
	}
	os.Exit(m.Run())
}

// fakeOpener records its start, holds until the test releases it (the
// opener must have returned by then: it is never waited for), then
// records that it is alive, all in the directory of the symlink it was
// exec'd through (gosec reads that exec path as tainted: it is the
// symlink this test placed in its own t.TempDir()). Without a release it
// gives up after ten seconds, so a dead test never leaves it behind.
func fakeOpener() {
	dir := filepath.Dir(os.Args[0])
	report := func(name, body string) {
		_ = os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600) //nolint:gosec // test: the opener's scratch directory is this test's own t.TempDir()
	}
	report("started", strings.Join(os.Args[1:], " "))
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(dir, "release")); err == nil { //nolint:gosec // test: the opener's scratch directory is this test's own t.TempDir()
			report("alive", "")
			os.Exit(0)
		}
		time.Sleep(10 * time.Millisecond)
	}
	os.Exit(1)
}

// fakeOpenerOnPath puts the platform's opener name on PATH, as a symlink
// to this test binary, and marks this process as the opener's parent.
func fakeOpenerOnPath(t *testing.T, dir string) {
	t.Helper()
	name := "xdg-open"
	switch runtime.GOOS {
	case "darwin":
		name = "open"
	case "windows":
		t.Skip("the fake opener is a symlink to the test binary: no Windows shape here")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(self, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(fakeOpenerFlagEnv, "1")
}

// waitForFile fails the test unless path appears within ten seconds.
func waitForFile(t *testing.T, path, what string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%s: %s never appeared", what, filepath.Base(path))
}

// TestOpenBrowserOutlivesTheCommand: the opener starts, the command
// returns while it is still held, and it survives the command's cancel.
func TestOpenBrowserOutlivesTheCommand(t *testing.T) {
	dir := t.TempDir()
	fakeOpenerOnPath(t, dir)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	start := time.Now()
	if err := openBrowser(ctx, "http://127.0.0.1:1/projects/p/testruns/t"); err != nil {
		t.Fatalf("openBrowser: %v", err)
	}
	waitForFile(t, filepath.Join(dir, "started"), "the opener's start")
	// The command returned without waiting for the opener: it is still
	// held (no release exists), so a wait would have run into its
	// ten-second give-up and returned an error.
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("openBrowser took %s: it waited for the opener", elapsed)
	}

	// The command's cancel: Ctrl-C on the report server. Under the mutant
	// (the parent context handed to CommandContext) the kill lands here.
	cancel()
	time.Sleep(100 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(dir, "release"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// M-C6: the browser outlives the cancel.
	waitForFile(t, filepath.Join(dir, "alive"), "M-C6: the browser was killed by the command's cancel")
}
