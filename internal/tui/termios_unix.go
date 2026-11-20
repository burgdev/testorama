//go:build linux || darwin

// termios_unix.go — the raw-mode pair shared by the unix targets
// (fix-cross-build): the flag flips are identical on linux and darwin
// (same names, per-OS values); only the request constants and the
// Termios shape differ, and those live in the per-GOOS files below.
// STDLIB-ONLY on purpose: no x/term — go.mod is a one-owner shared
// file (add-tui-v2's law).
package tui

import (
	"os"
	"syscall"
	"unsafe"
)

// ioctl is the raw syscall trampoline (SYS_IOCTL on both targets).
// The unsafe pointer pass is the termios contract itself — the kernel
// reads/writes the struct in place (audited, fix-cross-build).
func ioctl(fd uintptr, req uintptr, t *termios) error { //nolint:gosec // deliberate raw ioctl — the struct IS the argument
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(t))) //nolint:gosec // same deliberate pass, same audit
	if errno != 0 {
		return errno
	}
	return nil
}

// rawMode flips the tty to raw and returns the saved state (ok=false
// leaves the terminal untouched).
func rawMode(tty *os.File) (termios, bool) {
	saved, err := termiosGet(tty.Fd())
	if err != nil {
		return saved, false
	}
	raw := saved
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 0
	raw.Cc[syscall.VTIME] = 0 // pure non-blocking; the poll loop paces
	if err := termiosSet(tty.Fd(), &raw); err != nil {
		return saved, false
	}
	return saved, true
}

// restoreMode puts the saved state back.
func restoreMode(tty *os.File, saved termios) {
	_ = termiosSet(tty.Fd(), &saved)
}
