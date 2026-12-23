//go:build linux

// pty_linux.go — the pty opener's Linux arm: /dev/ptmx (the Unix98
// master), TIOCSPTLCK to unlock the slave, TIOCGPTN for its number,
// /dev/pts/N for the slave itself; the size through TIOCSWINSZ. The
// constants and the ioctl helpers are golang.org/x/sys/unix's (a direct
// dependency already: no go.mod line changes).

package term

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// openPty opens a master/slave pair and sizes it (rows, cols > 0; 0×0
// leaves the size unset: TIOCGWINSZ answers 0×0 on the slave).
func openPty(rows, cols int) (master, slave *os.File, err error) {
	if rows < 0 || cols < 0 {
		return nil, nil, fmt.Errorf("a pseudo-terminal has a size of 0 or more (0×0 = unknown): got %d×%d", rows, cols)
	}
	mfd, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("open /dev/ptmx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = unix.Close(mfd)
		}
	}()
	if err = unix.IoctlSetPointerInt(mfd, unix.TIOCSPTLCK, 0); err != nil {
		return nil, nil, fmt.Errorf("TIOCSPTLCK (unlock the slave) on /dev/ptmx: %w", err)
	}
	n, err := unix.IoctlGetInt(mfd, unix.TIOCGPTN)
	if err != nil {
		return nil, nil, fmt.Errorf("TIOCGPTN (the slave's number) on /dev/ptmx: %w", err)
	}
	name := fmt.Sprintf("/dev/pts/%d", n)
	sfd, err := unix.Open(name, unix.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("open %s: %w", name, err)
	}
	master = os.NewFile(uintptr(mfd), "/dev/ptmx") // O_NONBLOCK: the poller owns it, so Close wakes the reader
	slave = os.NewFile(uintptr(sfd), name)         // blocking: the child's writes block as on a real terminal
	if rows > 0 && cols > 0 {
		if err = setWinsize(master, rows, cols); err != nil {
			_ = master.Close()
			_ = slave.Close()
			return nil, nil, err
		}
	}
	return master, slave, nil
}

// setWinsize sets the pty's size through TIOCSWINSZ on the master (the
// kernel signals SIGWINCH to the terminal's foreground process group).
// The ioctl runs through SyscallConn so the master stays pollable.
func setWinsize(f *os.File, rows, cols int) error {
	if rows < 0 || rows > 0xFFFF || cols < 0 || cols > 0xFFFF {
		return fmt.Errorf("a pty size fits uint16 (rows, cols): got %d×%d", rows, cols)
	}
	conn, err := f.SyscallConn()
	if err != nil {
		return fmt.Errorf("the master's SyscallConn: %w", err)
	}
	var ioctlErr error
	err = conn.Control(func(fd uintptr) {
		ioctlErr = unix.IoctlSetWinsize(int(fd), unix.TIOCSWINSZ, &unix.Winsize{Row: uint16(rows), Col: uint16(cols)}) //nolint:gosec // G115: rows and cols are range-checked above (0..65535)
	})
	if err != nil {
		return fmt.Errorf("control the master's descriptor: %w", err)
	}
	if ioctlErr != nil {
		return fmt.Errorf("TIOCSWINSZ (%d×%d) on the pty master: %w", rows, cols, ioctlErr)
	}
	return nil
}
