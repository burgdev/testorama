// graphics.go — the terminal graphics probe (add-tui-v2 4.2): asks the
// terminal what it can render BEFORE the program takes over the tty.
// DA1 (CSI c) answers sixel support (";4;" in the attributes); the
// kitty query (CSI ? u) answers the kitty protocol family. One
// raw-mode round-trip with a hard deadline — a terminal that never
// answers (pipes, plain ssh) reports no graphics, and every image
// degrades to the browser fallback. STDLIB-ONLY on purpose: x/term is
// an indirect dep and go.mod is a one-owner shared file.
package tui

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// graphicsCaps is what the terminal admitted.
type graphicsCaps struct {
	sixel bool // DA1 attribute 4 (sixel graphics)
	kitty bool // CSI ? u answered (the kitty graphics protocol family)
}

// probeGraphics asks the controlling terminal. Failures of any kind
// (no tty, raw mode refused, timeout) return the zero caps — images
// then render through the browser fallback, never garbage.
func probeGraphics() graphicsCaps {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR|syscall.O_NONBLOCK, 0)
	if err != nil {
		return graphicsCaps{}
	}
	defer func() { _ = tty.Close() }()

	saved, ok := rawMode(tty)
	if !ok {
		return graphicsCaps{}
	}
	defer restoreMode(tty, saved)

	if _, err := tty.WriteString("\x1b[c\x1b[?u"); err != nil {
		return graphicsCaps{}
	}
	buf := make([]byte, 512)
	var resp []byte
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) && len(resp) < cap(buf) {
		n, err := tty.Read(buf)
		if n > 0 {
			resp = append(resp, buf[:n]...)
		}
		s := string(resp)
		if strings.Contains(s, "c") && strings.Contains(s, "u") {
			break // both answers landed (DA1 ends with c, kitty with u)
		}
		if err != nil && !isAgain(err) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	return parseCaps(string(resp))
}

// parseCaps reads the probe answers (split out for tests).
func parseCaps(resp string) graphicsCaps {
	caps := graphicsCaps{}
	// DA1: CSI ? <attrs> c — attribute 4 = sixel
	if i := strings.Index(resp, "\x1b[?"); i >= 0 {
		if j := strings.IndexByte(resp[i:], 'c'); j > 0 {
			for _, a := range strings.Split(resp[i+3:i+j], ";") {
				if a == "4" {
					caps.sixel = true
				}
			}
		}
	}
	// kitty: CSI ? <flags> u anywhere after a CSI ? lead
	for i := 0; i+3 < len(resp); i++ {
		if resp[i:i+3] == "\x1b[?" && i+3 < len(resp) {
			if j := strings.IndexByte(resp[i+3:], 'u'); j > 0 {
				caps.kitty = true
			}
			break
		}
	}
	return caps
}

// isAgain reports a would-block read.
func isAgain(err error) bool {
	return err != nil && (os.IsTimeout(err) || strings.Contains(err.Error(), "again"))
}

// termios mirror (linux TCGETS/TCSETS) — the minimal raw-mode pair.
type termios struct {
	Iflag, Oflag, Cflag, Lflag uint32
	Line                       uint8
	Cc                         [32]uint8
	Ispeed, Ospeed             uint32
}

func ioctl(fd uintptr, req uintptr, t *termios) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(t)))
	if errno != 0 {
		return errno
	}
	return nil
}

// rawMode flips the tty to raw and returns the saved state (ok=false
// leaves the terminal untouched).
func rawMode(tty *os.File) (termios, bool) {
	var saved termios
	if err := ioctl(tty.Fd(), syscall.TCGETS, &saved); err != nil {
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
	if err := ioctl(tty.Fd(), syscall.TCSETS, &raw); err != nil {
		return saved, false
	}
	return saved, true
}

// restoreMode puts the saved state back.
func restoreMode(tty *os.File, saved termios) {
	_ = ioctl(tty.Fd(), syscall.TCSETS, &saved)
}

// kittyImage renders one PNG's bytes through the kitty graphics
// protocol: transmit (base64, chunked), display at the cursor cell.
// Returns "" for empty input (the caller shows the fallback line).
func kittyImage(png []byte, cellW int) string {
	if len(png) == 0 || cellW <= 0 {
		return ""
	}
	const chunk = 4096
	enc := base64.StdEncoding.EncodeToString(png)
	var b strings.Builder
	b.WriteString("\x1b_Gf=100,a=T,q=2")
	first := true
	for len(enc) > 0 {
		n := chunk
		m := 0 // more-chunks flag
		if len(enc) <= chunk {
			n = len(enc)
			m = 1
		}
		if first {
			fmt.Fprintf(&b, ",s=%d,v=%d,c=%d,r=1;", len(enc), m, cellW)
			first = false
		} else {
			fmt.Fprintf(&b, "\x1b_Gm=%d;", m)
		}
		b.WriteString(enc[:n])
		b.WriteString("\x1b\\")
		enc = enc[n:]
	}
	return b.String()
}
