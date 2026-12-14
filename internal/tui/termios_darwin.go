//go:build darwin

// termios_darwin.go — the darwin arm of the probe's termios pair
// (fix-cross-build): the BSD pair TIOCGETA/TIOCSETA over the darwin
// Termios shape (uint64 flags, Cc[20]; VMIN=16/VTIME=17 in bounds) —
// the equivalent ioctls where TCGETS/TCSETS do not exist. The shared
// flag flips live in termios_unix.go.
package tui

import "syscall"

// termios is the real ABI shape, aliased from the OS package — never
// hand-rolled (the fix-cross-build law: the OS package is the oracle).
type termios = syscall.Termios

// The BSD request pair (identical on amd64 and arm64).
const (
	tcGetReq = syscall.TIOCGETA
	tcSetReq = syscall.TIOCSETA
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
