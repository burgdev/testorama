// crash.go — the crash lane (the bug-3 law): a panic anywhere in the
// TUI must never leave the user in a mangled alt screen with the
// message scrolled away. Bubble Tea already recovers panics inside its
// own Run loop and command goroutines (and restores the terminal), but
// its report goes to stdout — which the next repaint scrolls off — and
// goroutines the TUI owns outright (the SSE reader + refetch
// forwarder) have NO catch: an unrecovered panic there is a fatal
// exit-2 goroutine dump. Both gaps close here: every TUI-owned
// goroutine recovers into the crash log, and Run() keeps a final
// backstop that logs the panic, walks the terminal back to the primary
// screen, and returns the panic as a readable error.
package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

// crashLogPath resolves the crash log: next to the persisted state
// file (TESTORAMA_TUI_STATE's dir — how tests redirect it), else the
// XDG config dir's testorama/ subtree, else the temp dir. Empty only
// when nothing resolves (logCrash then no-ops).
func crashLogPath() string {
	if p := os.Getenv("TESTORAMA_TUI_STATE"); p != "" {
		return filepath.Join(filepath.Dir(p), "crash.log")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "testorama-tui-crash.log")
	}
	return filepath.Join(dir, "testorama", "crash.log")
}

// logCrash appends one panic report to the crash log. Best effort by
// design: a failing disk must never turn the crash lane into a second
// panic.
func logCrash(where string, r interface{}, stack []byte) {
	p := crashLogPath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o750)
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644) //nolint:gosec // G302: the crash log is the file the operator pastes into an issue, 0644 keeps it readable by the operator's own tools inside the user's own config directory (the TUI's directories are 0750); G304: p is crashLogPath(), the directory of the user's own TESTORAMA_TUI_STATE, else the XDG config dir's testorama/ subtree, else the temp dir: the user's own configuration, never a network input (fix-lint-gosec, R-LG-3, R-LG-4)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "=== %s · %s ===\npanic: %v\n\n%s\n",
		time.Now().Format(time.RFC3339), where, r, stack)
}

// recoverCrash is the deferred recover for goroutines the TUI owns:
// log the panic with its stack, then hand it to onRecover so the lane
// can degrade instead of dying (the SSE lane surfaces an error status
// and the TUI keeps running).
func recoverCrash(where string, onRecover func(r interface{})) {
	if r := recover(); r != nil {
		logCrash(where, r, debug.Stack())
		if onRecover != nil {
			onRecover(r)
		}
	}
}

// restoreTerminalBestEffort walks a crashed program's terminal back to
// a sane primary screen: leave the alt screen, drop all-motion mouse
// reporting, unhide the cursor. Raw sequences straight to stdout —
// deterministic, no color profile or renderer needed.
func restoreTerminalBestEffort() {
	_, _ = os.Stdout.WriteString("\x1b[?1049l\x1b[?1003l\x1b[?1006l\x1b[?25h")
}
