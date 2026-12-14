//go:build windows

package tui

import "testing"

// TestWindowsStubHonest — the windows contract (fix-cross-build): the
// stub refuses (ok=false), restoreMode no-ops without panicking, and
// the probe therefore reports zero caps — images degrade to the
// browser fallback, never garbage. Safe to run: /dev/tty does not
// exist on windows, so probeGraphics bails at the open.
func TestWindowsStubHonest(t *testing.T) {
	if _, ok := rawMode(nil); ok {
		t.Fatal("windows rawMode must refuse (no termios on windows)")
	}
	restoreMode(nil, termios{}) // must not panic
	if c := probeGraphics(); c.sixel || c.kitty {
		t.Fatalf("windows probe must report zero caps, got %+v", c)
	}
}
