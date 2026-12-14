//go:build windows

// termios_windows.go — the windows arm (fix-cross-build): an honest
// stub. Windows has no termios ioctl pair, so rawMode reports
// unsupported (ok=false, the terminal untouched) and probeGraphics
// returns zero caps — every image degrades to the browser fallback,
// exactly the path a terminal that refuses raw mode already takes on
// unix. No pretend-success, no garbage escape sequences.
package tui

import "os"

// termios is an empty shape on windows: nothing is ever read or saved.
type termios struct{}

// rawMode always refuses — the honest "unsupported here".
func rawMode(tty *os.File) (termios, bool) {
	return termios{}, false
}

// restoreMode: nothing was changed, nothing to restore.
func restoreMode(tty *os.File, saved termios) {}
