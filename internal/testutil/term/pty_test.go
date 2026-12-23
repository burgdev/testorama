//go:build linux || darwin

package term

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// TestPtyOpenAndResize: the opener sizes the pair (TIOCGWINSZ on the
// slave answers rows×cols; 0×0 stays unknown) and a resize lands; the
// pane's bytes reach the raw buffer and the model.
func TestPtyOpenAndResize(t *testing.T) {
	p := Open(t, 24, 83)
	if rows, cols := winsize(t, p.Slave); rows != 24 || cols != 83 {
		t.Fatalf("the slave's size = %d×%d, want 24×83", rows, cols)
	}
	p.WriteToSlave(t, "hello\r\n")
	snap := p.WaitFor(t, "the pane's bytes", 5*time.Second, func(s Snapshot) bool { return bytes.Contains(s.Raw, []byte("hello")) })
	if len(snap.Rows) == 0 || snap.Rows[0] != "hello" {
		t.Fatalf("the model's row 1 = %q (rows %q)", snap.Rows[0], snap.Rows)
	}
	p.Resize(t, 30, 100)
	if rows, cols := winsize(t, p.Slave); rows != 30 || cols != 100 {
		t.Fatalf("after the resize the slave's size = %d×%d, want 30×100", rows, cols)
	}
	if got := len(p.Snapshot().Rows); got != 30 {
		t.Fatalf("the model's rows after the resize = %d, want 30", got)
	}
	u := Open(t, 0, 0)
	if rows, cols := winsize(t, u.Slave); rows != 0 || cols != 0 {
		t.Fatalf("an unsized pty reads %d×%d, want 0×0 (the unknown size)", rows, cols)
	}
}

// TestOpenNeverSkips: the helper's law is a FAILURE naming the cause
// (never a skip to green): a refused opener comes back as an error the
// test wrapper turns into Fatalf, and the wrapper's source carries no
// skip (a ratchet on the file's own bytes).
func TestOpenNeverSkips(t *testing.T) {
	if _, _, err := openPty(-1, 80); err == nil {
		t.Fatal("a negative size opened a pty")
	} else if !strings.Contains(err.Error(), "size") {
		t.Fatalf("the refusal does not name the cause: %v", err)
	}
	src, err := os.ReadFile("pty.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"t.Skip", "Skipf(", "SkipNow("} {
		if bytes.Contains(src, []byte(banned)) {
			t.Fatalf("pty.go carries %q: a pty the helper cannot open fails the test, it never skips", banned)
		}
	}
}

func winsize(t *testing.T, f *os.File) (rows, cols int) {
	t.Helper()
	conn, err := f.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var ws *unix.Winsize
	var ioctlErr error
	if err := conn.Control(func(fd uintptr) { ws, ioctlErr = unix.IoctlGetWinsize(int(fd), unix.TIOCGWINSZ) }); err != nil {
		t.Fatal(err)
	}
	if ioctlErr != nil {
		t.Fatalf("TIOCGWINSZ on the slave: %v", ioctlErr)
	}
	return int(ws.Row), int(ws.Col)
}
