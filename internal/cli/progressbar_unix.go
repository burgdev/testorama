//go:build linux || darwin

// progressbar_unix.go — the bar's terminal-width query, linux/darwin
// arm (the same per-GOOS split the probe's termios infra uses,
// fix-cross-build): TIOCGWINSZ over the writer's fd, stdlib syscall
// only. The bar truncates frames to the real width so a narrow
// terminal never wraps a frame (the one-line redraw invariant).
package cli

import (
	"io"
	"os"
	"syscall"
	"unsafe"
)

// terminalWidth returns the writer's column count, 0 when it cannot be
// queried (not a file, not a tty, ioctl refused).
func terminalWidth(w io.Writer) int {
	f, ok := w.(*os.File)
	if !ok || f == nil {
		return 0
	}
	var ws struct {
		rows, cols, x, y uint16
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(),
		uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws))) //nolint:gosec // the winsize struct IS the ioctl argument
	if errno != 0 || ws.cols == 0 {
		return 0
	}
	return int(ws.cols)
}

// TerminalSize returns the writer's size in rows and columns (openspec
// fix-run-wrapper-terminal-and-status, design D1 and D2): ok is true
// when the stream is a TERMINAL that answered TIOCGWINSZ — a pty with
// no size set answers 0×0 and is still a terminal — and false when the
// stream is not one (a pipe, a file: the ioctl is refused; /dev/null is
// a character device but answers neither this nor any other terminal
// ioctl). Beside terminalWidth, which stays the bar's own query: this
// one reports rows too, and the fact of the terminal itself.
func TerminalSize(w io.Writer) (rows, cols int, ok bool) {
	f, isFile := w.(*os.File)
	if !isFile || f == nil {
		return 0, 0, false
	}
	var ws struct {
		rows, cols, x, y uint16
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(),
		uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws))) //nolint:gosec // the winsize struct IS the ioctl argument
	if errno != 0 {
		return 0, 0, false
	}
	return int(ws.rows), int(ws.cols), true
}
