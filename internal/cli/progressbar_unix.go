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
