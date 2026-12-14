//go:build linux

// termios_linux.go — the linux arm of the probe's termios pair
// (fix-cross-build): TCGETS/TCSETS over the linux Termios shape
// (uint32 flags, Cc[32]) — exactly the pre-split behavior; the shared
// flag flips live in termios_unix.go.
package tui

import "syscall"

// termios is the real ABI shape, aliased from the OS package — never
// hand-rolled (the fix-cross-build law: the OS package is the oracle).
type termios = syscall.Termios

// The linux request pair.
const (
	tcGetReq = syscall.TCGETS
	tcSetReq = syscall.TCSETS
)

// termiosGet reads the current terminal attributes.
func termiosGet(fd uintptr) (termios, error) {
	var t termios
	if err := ioctl(fd, tcGetReq, &t); err != nil {
		return t, err
	}
	return t, nil
}

// termiosSet writes terminal attributes back.
func termiosSet(fd uintptr, t *termios) error {
	return ioctl(fd, tcSetReq, t)
}
