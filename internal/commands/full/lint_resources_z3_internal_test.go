package full

// lint_resources_z3_internal_test.go: the pin of the lint debt's
// resource class on this package (openspec fix-lint-resources, task 2,
// Z3): the group help page's write surfaces its error (groups.go:481,
// the io.WriteString a CLI can act on: a help page lost to a closed
// stdout is returned, so the command exits 1 instead of 0).

import (
	"io"
	"os"
	"strings"
	"testing"
)

// swapStdout points os.Stdout at f for the test's remainder.
// GroupHelpCmd writes to the package variable, never to fd 1.
func swapStdout(t *testing.T, f *os.File) {
	t.Helper()
	old := os.Stdout
	os.Stdout = f
	t.Cleanup(func() { os.Stdout = old })
}

// TestGroupHelpCmdSurfacesWriteError pins that a help page lost to a
// closed stdout is returned, not swallowed: GroupHelpCmd writes through
// WriteGroupHelp, whose io.WriteString error is now the return. Before
// the fix the error was discarded and the command answered nil, so a
// `testo test -h` with a dead stdout exited 0 having printed nothing.
// The control row proves the swap itself writes: an open pipe takes the
// page and the command answers nil.
func TestGroupHelpCmdSurfacesWriteError(t *testing.T) {
	t.Run("a closed stdout surfaces the write's error", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer w.Close()
		swapStdout(t, w)
		// The reader is gone: the next write to the pipe fails with EPIPE
		// (a pipe's write end is not fd 1 or 2, so no SIGPIPE).
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		if err := GroupHelpCmd(AllGroups["test"]); err == nil {
			t.Fatal("GroupHelpCmd returned nil for a closed stdout, want the write's error")
		}
	})
	t.Run("an open stdout takes the page", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		swapStdout(t, w)
		page := make(chan string, 1)
		go func() {
			b, _ := io.ReadAll(r)
			page <- string(b)
		}()
		if err := GroupHelpCmd(AllGroups["test"]); err != nil {
			t.Fatalf("GroupHelpCmd = %v, want nil", err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		got := <-page
		if !strings.Contains(got, "usage:") || !strings.Contains(got, "subcommands:") {
			t.Fatalf("the help page did not reach stdout; got %q", got)
		}
	})
}
