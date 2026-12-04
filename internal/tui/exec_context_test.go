// exec_context_test.go: the two lifetimes of a child the TUI starts
// (openspec fix-lint-context, R-LC-4; oracle M-C6), pinned on the
// commands the builders return: a VIEWER the TUI waits for ($EDITOR,
// $PAGER) ends with the TUI's context, and an OPENER (xdg-open, the
// browser) outlives it. The children are this test binary re-exec'd:
// TestMain answers the marker's env var before any test runs (the
// fakeChild below), writes the marker to prove the start, then holds
// until it is killed; every test kills and reaps what it started, and
// each subtest has its own marker (a stale one proves nothing).
package tui

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// fakeChildMarkerEnv names the env var whose value is the file the fake
// child writes when it starts (empty: this is no fake child).
const fakeChildMarkerEnv = "TESTORAMA_TUI_FAKE_CHILD_MARKER"

// fakeChildHold bounds a fake child left unheld by a failing test: it
// leaves on its own, so none outlives the binary by more than this.
const fakeChildHold = 30 * time.Second

// fakeChild is TestMain's branch for the re-exec'd test binary: proves
// the start through the marker, then holds until killed.
func fakeChild() bool {
	marker := os.Getenv(fakeChildMarkerEnv)
	if marker == "" {
		return false
	}
	_ = os.WriteFile(marker, nil, 0o600) //nolint:gosec // test: the marker's path is the parent test's own t.TempDir(), handed down through the env
	time.Sleep(fakeChildHold)
	os.Exit(0)
	return true
}

// selfExecutable is this test binary's path.
func selfExecutable(t *testing.T) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return self
}

// fakeChildParent marks this process as a fake child's parent: the
// marker's env var rides os.Environ() into what the builders start.
func fakeChildParent(t *testing.T) string {
	t.Helper()
	marker := filepath.Join(t.TempDir(), "started")
	t.Setenv(fakeChildMarkerEnv, marker)
	return marker
}

// awaitMarker fails the test unless the fake child's marker appears.
func awaitMarker(t *testing.T, marker, what string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(marker); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%s never started (no marker within 15s)", what)
}

// watched is a started fake child with ONE Wait in flight, on its own
// goroutine: a test reads that Wait's result through the channel and,
// at the end, stop kills the child if it still runs and drains the same
// Wait, never a second Wait beside the first (os/exec's is not
// re-entrant), so a failing test leaves nothing behind and races nothing.
type watched struct {
	cmd     *exec.Cmd
	waited  <-chan error
	drained bool
}

func watch(cmd *exec.Cmd) *watched {
	ch := make(chan error, 1)
	go func() { ch <- cmd.Wait() }()
	return &watched{cmd: cmd, waited: ch}
}

// ended reports the Wait's result when it returned within d.
func (w *watched) ended(d time.Duration) (error, bool) {
	select {
	case err := <-w.waited:
		w.drained = true
		return err, true
	case <-time.After(d):
		return nil, false
	}
}

// stop kills the child if it still runs and drains its Wait.
func (w *watched) stop() {
	if w.cmd.Process != nil {
		_ = w.cmd.Process.Kill()
	}
	if !w.drained {
		select {
		case err := <-w.waited:
			_ = err // drained: the child is reaped
		case <-time.After(10 * time.Second):
		}
		w.drained = true
	}
}

// viewerBuilders are the two builders of a viewer the TUI waits for:
// the edit round-trip's $EDITOR, and the text attachment's $EDITOR
// through chooseOpener's text branch.
func viewerBuilders(t *testing.T, self string) map[string]func(context.Context) *exec.Cmd {
	t.Helper()
	t.Setenv("EDITOR", self)
	t.Setenv("PAGER", "")
	return map[string]func(context.Context) *exec.Cmd{
		"the edit round-trip's editor": func(ctx context.Context) *exec.Cmd {
			return editorCommand(ctx, self, "note.md")
		},
		"the text attachment's viewer": func(ctx context.Context) *exec.Cmd {
			c, _ := chooseOpener(ctx, attMeta{ContentType: "text/plain", Name: "log.txt"}, "log.txt")
			return c
		},
	}
}

// TestViewerEndsWithTheTUIContext (M-C6): the viewer the TUI waits for
// runs on the TUI's context, so cancelling the context ends the child
// the TUI started (the cancel reaches it through CommandContext).
func TestViewerEndsWithTheTUIContext(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake child is the test binary re-exec'd: no Windows shape here")
	}
	self := selfExecutable(t)
	for name, build := range viewerBuilders(t, self) {
		t.Run(name, func(t *testing.T) {
			marker := fakeChildParent(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			cmd := build(ctx)
			if cmd == nil {
				t.Fatal("no viewer command built")
			}
			if err := cmd.Start(); err != nil {
				t.Fatalf("start the viewer: %v", err)
			}
			child := watch(cmd)
			t.Cleanup(child.stop)
			awaitMarker(t, marker, "the viewer")

			cancel() // the TUI's context ends while the viewer runs
			if err, ok := child.ended(10 * time.Second); !ok {
				t.Fatal("M-C6: the viewer outlived the TUI's cancel (still running 10s after it)")
			} else if err == nil {
				t.Fatal("M-C6: the viewer exited cleanly although the TUI's cancel must end it")
			}
		})
	}
}

// openerBuilders are the openers' builders: the image attachment's and
// the text attachment's xdg-open (a symlink to the test binary, first on
// PATH), and the browser through $BROWSER.
func openerBuilders(t *testing.T, dir, self string) map[string]func(context.Context) *exec.Cmd {
	t.Helper()
	if err := os.Symlink(self, filepath.Join(dir, "xdg-open")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("EDITOR", "")
	t.Setenv("PAGER", "")
	t.Setenv("BROWSER", self)
	return map[string]func(context.Context) *exec.Cmd{
		"the image attachment's xdg-open": func(ctx context.Context) *exec.Cmd {
			c, _ := chooseOpener(ctx, attMeta{ContentType: "image/png", Name: "shot.png"}, "shot.png")
			return c
		},
		"the text attachment's xdg-open (the last resort)": func(ctx context.Context) *exec.Cmd {
			c, _ := chooseOpener(ctx, attMeta{ContentType: "text/plain", Name: "log.txt"}, "log.txt")
			return c
		},
		"the browser": func(ctx context.Context) *exec.Cmd {
			return browserCommand(ctx, self, "http://127.0.0.1:8080/")
		},
	}
}

// TestOpenerOutlivesTheTUIContext (M-C6, the opener's reading): the
// opener starts and keeps running under a context the TUI has ALREADY
// cancelled: the browser outlives the command that opened it.
func TestOpenerOutlivesTheTUIContext(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake opener is a symlink to the test binary: no Windows shape here")
	}
	self := selfExecutable(t)
	dir := t.TempDir()
	for name, build := range openerBuilders(t, dir, self) {
		t.Run(name, func(t *testing.T) {
			marker := fakeChildParent(t)
			ctx, cancel := context.WithCancel(context.Background())
			cancel() // the TUI's context is dead BEFORE the opener starts
			cmd := build(ctx)
			if cmd == nil {
				t.Fatal("no opener command built")
			}
			if err := cmd.Start(); err != nil {
				if errors.Is(err, context.Canceled) {
					t.Fatalf("M-C6: the opener was refused by the TUI's cancel: %v", err)
				}
				t.Fatalf("start the opener: %v", err)
			}
			child := watch(cmd)
			t.Cleanup(child.stop)
			awaitMarker(t, marker, "the opener")

			if err, ok := child.ended(2 * time.Second); ok {
				t.Fatalf("M-C6: the opener ended right after its start (the TUI's cancel reached it): %v", err)
			}
			// still running two seconds after its start: the cancel never reached it
		})
	}
}

// TestDetachedFromKeepsValuesAndDropsCancel pins the openers' context
// helper: a value kept, the parent's cancel not reaching, the parent's
// deadline dropped.
func TestDetachedFromKeepsValuesAndDropsCancel(t *testing.T) {
	type key struct{}
	parent, cancel := context.WithTimeout(context.WithValue(context.Background(), key{}, "carried"), time.Hour)
	defer cancel()
	cancel()
	detached := detachedFrom(parent)

	if v := detached.Value(key{}); v != "carried" {
		t.Fatalf("the detached context must keep the parent's value, got %v", v)
	}
	if err := detached.Err(); err != nil || detached.Done() != nil {
		t.Fatalf("the parent's cancel must not reach the detached context, got err=%v done=%v", err, detached.Done())
	}
	if dl, ok := detached.Deadline(); ok {
		t.Fatalf("the parent's deadline must be dropped, got %v (ok=true)", dl)
	}
}
