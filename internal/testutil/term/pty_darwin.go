//go:build darwin

// pty_darwin.go — the pty opener's darwin arm: /dev/ptmx (the master),
// TIOCPTYGNAME for the slave's path, TIOCPTYGRANT and TIOCPTYUNLK to
// grant and unlock it, the path itself for the slave; the size through
// TIOCSWINSZ. The constants are golang.org/x/sys/unix's (a direct
// dependency already: no go.mod line changes). Written against the
// ioctl set of xnu's pty driver (tcgetsize's TIOCPTYGNAME contract);
// this lane had no macOS to run it on — the change's handoff names that.

package term

import (
	"fmt"
	"os"
	"unsafe"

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
	// TIOCPTYGNAME reads the slave's path into a 128-byte buffer.
	buf := make([]byte, 128)
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(mfd), uintptr(unix.TIOCPTYGNAME), uintptr(unsafe.Pointer(&buf[0]))); errno != 0 { //nolint:gosec // the buffer IS the ioctl's argument
		return nil, nil, fmt.Errorf("TIOCPTYGNAME (the slave's name) on /dev/ptmx: %w", errno)
	}
	name := unix.ByteSliceToString(buf)
	if name == "" {
		return nil, nil, fmt.Errorf("TIOCPTYGNAME on /dev/ptmx named no slave")
	}
	if err = unix.IoctlSetPointerInt(mfd, unix.TIOCPTYGRANT, 0); err != nil {
		return nil, nil, fmt.Errorf("TIOCPTYGRANT (grant the slave %s): %w", name, err)
	}
	if err = unix.IoctlSetPointerInt(mfd, unix.TIOCPTYUNLK, 0); err != nil {
		return nil, nil, fmt.Errorf("TIOCPTYUNLK (unlock the slave %s): %w", name, err)
	}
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
