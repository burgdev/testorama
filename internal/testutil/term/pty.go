//go:build linux || darwin

package term

import (
	"bytes"
	"os"
	"sync"
	"testing"
	"time"
)

// Pty is a pseudo-terminal a test drives. Slave is the child's terminal
// (its stdin, stdout and stderr: `cmd.Stdin, cmd.Stdout, cmd.Stderr`);
// Master is the terminal's input side. A goroutine reads the pane's
// byte stream from the master into Raw and the Screen as it lands, so a
// Snapshot mid-run is the screen at that moment.
//
// The pair carries its size (rows×cols; 0×0 opens a pty whose size is
// UNKNOWN — TIOCGWINSZ answers 0×0 — the case the footer falls back on;
// the model lays such a stream out on a nominal 24×80 screen).
//
// START THE CHILD IN ITS OWN SESSION WITH THE SLAVE AS ITS CONTROLLING
// TERMINAL for the full terminal contract (SIGWINCH on a resize reaches
// the foreground group by the kernel's own hand):
//
//	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
//	cmd.Stdin, cmd.Stdout, cmd.Stderr = p.Slave, p.Slave, p.Slave
//
// The ioctls go through SyscallConn, so the master stays pollable: its
// Close wakes the reader (a blocking fd's would not).
type Pty struct {
	Master, Slave *os.File
	rows, cols    int
	mu            sync.Mutex
	raw           bytes.Buffer
	model         *Screen
	err           error // the first sequence the model refused
	done          chan struct{}
	answered      int // the cursor-position queries answered so far
}

// The two stateless queries a styled program's library sends a terminal
// at start (OSC 11: the background colour; CSI 6n: the cursor position)
// and the answers a terminal gives: a dark background and the cursor home.
// The helper answers them on the master's input side as a terminal does,
// so a program that waits for the answers does not sit out their timeout
// (five seconds on a pty that answers nothing).
const (
	dsrRequest  = "\x1b[6n"
	dsrResponse = "\x1b]11;rgb:0000/0000/0000\x1b\\\x1b[1;1R"
)

// Snapshot is the pane at one moment: the raw bytes so far and the
// screen they built.
type Snapshot struct {
	Raw         []byte
	Rows        []string // the screen's rows, trailing blanks trimmed (row 1 first)
	Row, Col    int      // the cursor, 1-based
	Top, Bottom int      // the scroll region, 1-based
	SGR         []string // every SGR the stream carried, in order
	Queries     []string // every OSC string and status report request, in order (no effect on the screen)
	Err         error    // the first sequence the model refused (nil none did)
}

// Open opens a pty pair of rows×cols (0×0: a pty of unknown size) and
// starts reading its master. A pty that cannot be opened FAILS the
// test naming the cause: it never skips.
func Open(t testing.TB, rows, cols int) *Pty {
	t.Helper()
	master, slave, err := openPty(rows, cols)
	if err != nil {
		t.Fatalf("open a pseudo-terminal (%d×%d): %v", rows, cols, err)
	}
	mr, mc := rows, cols
	if mr < 1 || mc < 1 {
		mr, mc = 24, 80 // nominal: the stream of an unsized pty still lays out on a screen
	}
	p := &Pty{Master: master, Slave: slave, rows: rows, cols: cols, model: NewScreen(mr, mc), done: make(chan struct{})}
	go p.read()
	t.Cleanup(p.close)
	return p
}

// read copies the master into the raw buffer and the model until the
// master closes (every slave fd gone answers EIO) or the test closes it.
func (p *Pty) read() {
	defer close(p.done)
	buf := make([]byte, 8192)
	for {
		n, err := p.Master.Read(buf)
		if n > 0 {
			p.mu.Lock()
			p.raw.Write(buf[:n])
			if p.err == nil {
				_, merr := p.model.Write(buf[:n])
				p.err = merr
			}
			asked := bytes.Count(p.raw.Bytes(), []byte(dsrRequest))
			p.mu.Unlock()
			for ; p.answered < asked; p.answered++ {
				if _, werr := p.Master.Write([]byte(dsrResponse)); werr != nil {
					return
				}
			}
		}
		if err != nil {
			return
		}
	}
}

func (p *Pty) close() {
	_ = p.Slave.Close()
	_ = p.Master.Close()
	select {
	case <-p.done:
	case <-time.After(10 * time.Second):
	}
}

// Snapshot returns the pane now: the raw bytes and the modelled screen.
func (p *Pty) Snapshot() Snapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	row, col := p.model.Cursor()
	top, bot := p.model.Region()
	return Snapshot{
		Raw:  append([]byte(nil), p.raw.Bytes()...),
		Rows: p.model.Text(),
		Row:  row, Col: col,
		Top: top, Bottom: bot,
		SGR:     p.model.SGR(),
		Queries: p.model.Queries(),
		Err:     p.err,
	}
}

// WaitFor polls the pane every 10 ms until cond holds, failing at the
// timeout with the pane's raw bytes (escapes shown) in the message.
func (p *Pty) WaitFor(t testing.TB, what string, timeout time.Duration, cond func(Snapshot) bool) Snapshot {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var snap Snapshot
	for {
		snap = p.Snapshot()
		if cond(snap) {
			return snap
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("the pane never reached %s within %s; the model's error: %v; the pane's bytes so far (escapes shown):\n%s",
				what, timeout, snap.Err, ShowEscapes(snap.Raw))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Resize sets the pty's size (TIOCSWINSZ on the master: the kernel
// signals SIGWINCH to the terminal's foreground group) and resizes the
// model at the stream's current position.
func (p *Pty) Resize(t testing.TB, rows, cols int) {
	t.Helper()
	if err := setWinsize(p.Master, rows, cols); err != nil {
		t.Fatalf("resize the pseudo-terminal to %d×%d: %v", rows, cols, err)
	}
	p.mu.Lock()
	p.rows, p.cols = rows, cols
	p.model.Resize(rows, cols)
	p.mu.Unlock()
}

// WriteToSlave writes bytes as the terminal's OUTPUT (what a program on
// the slave would print), e.g. the filler rows of a used terminal; they
// land on the master's stream and in the model like any other output.
func (p *Pty) WriteToSlave(t testing.TB, s string) {
	t.Helper()
	if _, err := p.Slave.Write([]byte(s)); err != nil {
		t.Fatalf("write to the pty's slave: %v", err)
	}
}
