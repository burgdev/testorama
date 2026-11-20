//go:build darwin

package tui

import (
	"syscall"
	"testing"
)

// TestDarwinTermiosMapping — the BSD constant mapping is pinned
// (fix-cross-build): the request pair must be TIOCGETA/TIOCSETA with
// their darwin values (identical on amd64 and arm64), and VMIN/VTIME
// must index inside the darwin Cc array ([20]) so the shared flips in
// termios_unix.go stay in bounds.
func TestDarwinTermiosMapping(t *testing.T) {
	if tcGetReq != 0x40487413 {
		t.Fatalf("tcGetReq = %#x, want TIOCGETA 0x40487413", tcGetReq)
	}
	if tcSetReq != 0x80487414 {
		t.Fatalf("tcSetReq = %#x, want TIOCSETA 0x80487414", tcSetReq)
	}
	if tcGetReq != syscall.TIOCGETA || tcSetReq != syscall.TIOCSETA {
		t.Fatal("request constants drifted from the syscall package")
	}
	var tm termios
	if syscall.VMIN >= len(tm.Cc) || syscall.VTIME >= len(tm.Cc) {
		t.Fatalf("VMIN=%d/VTIME=%d out of Cc bounds (len %d)",
			syscall.VMIN, syscall.VTIME, len(tm.Cc))
	}
}
