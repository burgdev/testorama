//go:build linux || darwin

package tui

import (
	"os"
	"testing"
)

// TestRawModeRefusesNonTty — the shared unix contract: a fd that is
// not a terminal makes the get-ioctl fail (ENOTTY) and rawMode must
// report refusal (ok=false) without touching anything. This is the
// degradation gate every unix arm passes through before the browser
// fallback (fix-cross-build, runs on linux here and on darwin runners).
func TestRawModeRefusesNonTty(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Skipf("no devnull: %v", err)
	}
	defer f.Close()
	if _, ok := rawMode(f); ok {
		t.Fatal("rawMode claimed a non-tty (devnull) as raw-able")
	}
}
