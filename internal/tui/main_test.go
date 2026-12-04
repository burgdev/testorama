package tui

// TestMain pins the persisted-state file to a throwaway path for the
// whole package: persist() fires on theme cycles and project picks, and
// without this the tests would rewrite the developer's real
// ~/.config/testorama/tui.json (that is exactly how a "theme dark"
// phantom once leaked into every later manual run).
import (
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	if fakeChild() {
		return
	}
	if dir, err := os.MkdirTemp("", "tui-state-test-*"); err == nil {
		_ = os.Setenv("TESTORAMA_TUI_STATE", filepath.Join(dir, "tui.json"))
		defer func() { _ = os.RemoveAll(dir) }() // the dir came from MkdirTemp — no traversal surface
	}
	os.Exit(m.Run())
}
