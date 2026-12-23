// Package term is the test-only terminal harness (openspec
// fix-run-wrapper-terminal-and-status, design D8; the test-strategy
// law "A terminal-rendering pin reads a modelled screen"): a
// pseudo-terminal opener on golang.org/x/sys/unix (per-GOOS files: the
// helper is absent where it has no implementation, and the test files
// that need it are absent with it by build tag) and a screen model
// that reads a pane's byte stream into rows.
//
// TWO LAWS HOLD THE PACKAGE TOGETHER:
//
//   - a pty the helper cannot open FAILS the test naming the cause (no
//     /dev/ptmx, a refused ioctl, an exhausted file table): it never
//     skips to green;
//   - the model interprets every sequence the stream carries and FAILS
//     the test naming any sequence it cannot interpret: a search over
//     the bytes proves nothing about rows, so the pins read the screen
//     (a row, a column, a region, the cursor).
//
// The model's set is the footer protocol's plus what the start lines,
// the styled UI and the stand-in emit: printables with the
// last-column (pending-wrap) rule, CR, LF (scrolling the region on its
// last row), BS, SGR (recorded, never rendered), CUP, CUB, CUF, CUU, EL,
// IND, DECSTBM (homing the cursor) and DECSC/DECRC. Every
// other byte or sequence is refused by name.
//
// Two classes are RECORDED and leave the screen alone, because they are
// not screen changes: an OSC string (ESC ] through BEL or ST — the
// styled UI's library asks the terminal for its background colour,
// OSC 11, at a terminal start) and a status report request (CSI n: the
// cursor position report it sends beside it). A test that cares reads
// them off the snapshot's Queries; the screen reads as if they never
// were. Anything that hides a cursor, clears a screen, enters the
// alternate screen or addresses a row outside the set still fails.
package term

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// errIncomplete marks an escape sequence split across two writes: the
// model holds its bytes until the rest arrives.
var errIncomplete = fmt.Errorf("incomplete escape sequence")

// Screen is the model: rows of cells, the cursor, the scroll region and
// the one saved-cursor slot. Rows and columns are 0-based inside and
// 1-based in every accessor (the terminal's own addressing).
type Screen struct {
	rows, cols int
	cells      []rune // rows*cols; 0 = a blank cell never written (or erased)
	row, col   int    // the cursor
	wrap       bool   // the last column was written: the next printable wraps
	top, bot   int    // the scroll region, inclusive

	savedRow, savedCol int
	savedSet           bool
	sgr                []string // every SGR the stream carried, in order (recorded)
	queries            []string // every OSC string and CSI n request, in order (recorded, no effect)

	consumed int    // bytes interpreted so far
	pending  []byte // an escape sequence split across writes
}

// NewScreen builds a rows×cols screen with the full screen as its
// scroll region and the cursor home.
func NewScreen(rows, cols int) *Screen {
	if rows < 1 || cols < 1 {
		panic(fmt.Sprintf("term: NewScreen(%d, %d): a screen has at least one row and one column", rows, cols))
	}
	s := &Screen{rows: rows, cols: cols, cells: make([]rune, rows*cols), savedSet: true}
	s.top, s.bot = 0, rows-1
	return s
}

// Rows and Cols report the size.
func (s *Screen) Rows() int { return s.rows }

func (s *Screen) Cols() int { return s.cols }

// Write feeds the pane's bytes into the model. Every byte is
// interpreted; the first byte or sequence outside the set stops the
// interpretation and is returned by name (the count is len(p): the
// caller reads the error, never a short write).
func (s *Screen) Write(p []byte) (int, error) {
	in := p
	if len(s.pending) > 0 {
		in = append(append([]byte(nil), s.pending...), p...)
		s.pending = nil
	}
	i := 0
	for i < len(in) {
		b := in[i]
		switch {
		case b == 0x1b:
			n, err := s.escape(in[i:])
			if errors.Is(err, errIncomplete) {
				s.pending = append([]byte(nil), in[i:]...)
				s.consumed += len(p)
				return len(p), nil
			}
			if err != nil {
				return len(p), fmt.Errorf("byte %d: %w", s.consumed+i, err)
			}
			i += n
		case b < 0x20 || b == 0x7f:
			if err := s.control(b); err != nil {
				return len(p), fmt.Errorf("byte %d: %w", s.consumed+i, err)
			}
			i++
		default:
			r, size := utf8.DecodeRune(in[i:])
			s.put(r)
			i += size
		}
	}
	s.consumed += len(p)
	return len(p), nil
}

// put writes one printable cell with the last-column rule: a write in
// the last column leaves the cursor there with the wrap pending; the
// next printable opens the next row (a line feed inside the region).
func (s *Screen) put(r rune) {
	if s.wrap {
		s.col = 0
		s.index()
	}
	s.cells[s.row*s.cols+s.col] = r
	if s.col == s.cols-1 {
		s.wrap = true
		return
	}
	s.col++
}

// control interprets the C0 controls the set carries.
func (s *Screen) control(b byte) error {
	switch b {
	case '\r':
		s.col = 0
		s.wrap = false
	case '\n', '\v', '\f':
		s.index()
	case '\b':
		if s.col > 0 {
			s.col--
		}
		s.wrap = false
	default:
		return fmt.Errorf("control byte 0x%02x is outside the model's set", b)
	}
	return nil
}

// index is the line feed (LF, VT, FF, IND): on the region's last row it
// scrolls the region up one row; below the region at the screen's
// bottom it neither scrolls nor moves; elsewhere it moves down one row.
// The column is never touched (ONLCR's CR is the terminal's doing).
func (s *Screen) index() {
	switch {
	case s.row == s.bot:
		s.scrollUp()
	case s.row < s.rows-1:
		s.row++
	}
	s.wrap = false
}

// scrollUp moves the region's rows up one and blanks its last row.
func (s *Screen) scrollUp() {
	for r := s.top; r < s.bot; r++ {
		copy(s.cells[r*s.cols:(r+1)*s.cols], s.cells[(r+1)*s.cols:(r+2)*s.cols])
	}
	for c := 0; c < s.cols; c++ {
		s.cells[s.bot*s.cols+c] = 0
	}
}

// escape interprets ESC-prefixed sequences: DECSC, DECRC, IND and CSI.
func (s *Screen) escape(in []byte) (int, error) {
	if len(in) < 2 {
		return 0, errIncomplete
	}
	switch in[1] {
	case '7': // DECSC: the one saved-cursor slot
		s.savedRow, s.savedCol, s.savedSet = s.row, s.col, true
		return 2, nil
	case '8': // DECRC: restores the cursor (clamped) and clears a pending wrap
		if s.savedSet {
			s.row = clamp(s.savedRow, 0, s.rows-1)
			s.col = clamp(s.savedCol, 0, s.cols-1)
		}
		s.wrap = false
		return 2, nil
	case 'D': // IND
		s.index()
		return 2, nil
	case '[':
		return s.csi(in)
	case ']':
		return s.osc(in)
	}
	return 0, fmt.Errorf("escape sequence %q is outside the model's set", in[:2])
}

// osc consumes an OSC string through its terminator (BEL, or ST: ESC \)
// and records it: no effect on the screen.
func (s *Screen) osc(in []byte) (int, error) {
	for i := 2; i < len(in); i++ {
		switch {
		case in[i] == 0x07:
			s.queries = append(s.queries, string(in[:i+1]))
			return i + 1, nil
		case in[i] == 0x1b && i+1 < len(in) && in[i+1] == '\\':
			s.queries = append(s.queries, string(in[:i+2]))
			return i + 2, nil
		case in[i] == 0x1b && i+1 >= len(in):
			return 0, errIncomplete
		}
	}
	return 0, errIncomplete
}

// csi interprets the CSI sequences the set carries. Parameters and
// intermediates are collected per ECMA-48; the final byte picks the
// law; the default of an absent parameter is each sequence's own.
func (s *Screen) csi(in []byte) (int, error) {
	i := 2
	for i < len(in) && in[i] >= 0x30 && in[i] <= 0x3f {
		i++
	}
	for i < len(in) && in[i] >= 0x20 && in[i] <= 0x2f {
		i++
	}
	if i >= len(in) {
		return 0, errIncomplete
	}
	final := in[i]
	seq := in[:i+1]
	if in[2] == '?' || in[2] == '>' || in[2] == '<' || in[2] == '=' {
		return 0, fmt.Errorf("sequence %q is outside the model's set", seq)
	}
	p := params(string(in[2:i]))
	n := p.int(0, 1)
	switch final {
	case 'H', 'f': // CUP / HVP
		s.row = clamp(p.int(0, 1)-1, 0, s.rows-1)
		s.col = clamp(p.int(1, 1)-1, 0, s.cols-1)
		s.wrap = false
	case 'A': // CUU: stops at the region's top when the cursor is at or below it, else at the screen's top
		top := 0
		if s.row >= s.top {
			top = s.top
		}
		s.row = clamp(s.row-n, top, s.rows-1)
		s.wrap = false
	case 'C': // CUF
		s.col = clamp(s.col+n, 0, s.cols-1)
		s.wrap = false
	case 'D': // CUB
		s.col = clamp(s.col-n, 0, s.cols-1)
		s.wrap = false
	case 'K': // EL
		switch p.int(0, 0) {
		case 0:
			for c := s.col; c < s.cols; c++ {
				s.cells[s.row*s.cols+c] = 0
			}
		case 1:
			for c := 0; c <= s.col && c < s.cols; c++ {
				s.cells[s.row*s.cols+c] = 0
			}
		case 2:
			for c := 0; c < s.cols; c++ {
				s.cells[s.row*s.cols+c] = 0
			}
		default:
			return 0, fmt.Errorf("sequence %q is outside the model's set", seq)
		}
	case 'm': // SGR: recorded, never rendered
		s.sgr = append(s.sgr, string(seq))
	case 'n': // a status report request (the cursor position): recorded, no effect
		s.queries = append(s.queries, string(seq))
	case 'r': // DECSTBM: the region, and the cursor homes
		top, bot := p.int(0, 1), p.int(1, s.rows)
		if top < 1 || bot > s.rows || top >= bot {
			return 0, fmt.Errorf("sequence %q: a scroll region needs 1 <= top < bottom <= %d (got %d, %d)", seq, s.rows, top, bot)
		}
		s.top, s.bot = top-1, bot-1
		s.row, s.col = 0, 0
		s.wrap = false
	default:
		return 0, fmt.Errorf("sequence %q is outside the model's set", seq)
	}
	return i + 1, nil
}

// Resize models a terminal resized to rows×cols mid-stream: the scroll
// region resets to the full screen (xterm and tmux reset the margins on
// a resize), the cursor and the saved cursor are clamped, a pending
// wrap clears, and the rows are kept around the CURSOR's (a shrink
// drops the rows farthest from it: the top ones when the cursor sits
// low, as xterm's and tmux's do; a grow adds blank rows below).
func (s *Screen) Resize(rows, cols int) {
	if rows < 1 || cols < 1 {
		panic(fmt.Sprintf("term: Resize(%d, %d): a screen has at least one row and one column", rows, cols))
	}
	cells := make([]rune, rows*cols)
	srcRow0 := 0
	if rows < s.rows {
		srcRow0 = clamp(s.row-(rows-1), 0, s.rows-rows)
	}
	for r := 0; r < rows && r+srcRow0 < s.rows; r++ {
		for c := 0; c < cols && c < s.cols; c++ {
			cells[r*cols+c] = s.cells[(r+srcRow0)*s.cols+c]
		}
	}
	s.row = clamp(s.row-srcRow0, 0, rows-1)
	s.col = clamp(s.col, 0, cols-1)
	s.savedRow = clamp(s.savedRow-srcRow0, 0, rows-1)
	s.savedCol = clamp(s.savedCol, 0, cols-1)
	s.rows, s.cols, s.cells = rows, cols, cells
	s.top, s.bot = 0, rows-1
	s.wrap = false
}

// Text renders the rows with trailing blanks trimmed (row 1 first).
func (s *Screen) Text() []string {
	out := make([]string, s.rows)
	for r := range out {
		row := s.cells[r*s.cols : (r+1)*s.cols]
		end := len(row)
		for end > 0 && (row[end-1] == 0 || row[end-1] == ' ') {
			end--
		}
		line := make([]rune, end)
		for c := range line {
			if row[c] == 0 {
				line[c] = ' '
			} else {
				line[c] = row[c]
			}
		}
		out[r] = string(line)
	}
	return out
}

// Cursor reports the cursor's row and column, 1-based.
func (s *Screen) Cursor() (row, col int) { return s.row + 1, s.col + 1 }

// Region reports the scroll region's first and last row, 1-based.
func (s *Screen) Region() (top, bottom int) { return s.top + 1, s.bot + 1 }

// SGR lists every SGR sequence the stream carried, in order.
func (s *Screen) SGR() []string { return append([]string(nil), s.sgr...) }

// Queries lists every OSC string and status report request the stream
// carried, in order (recorded; no effect on the screen).
func (s *Screen) Queries() []string { return append([]string(nil), s.queries...) }

// Cell reads one cell (1-based addressing; 0 when blank).
func (s *Screen) Cell(row, col int) rune {
	if row < 1 || row > s.rows || col < 1 || col > s.cols {
		return 0
	}
	return s.cells[(row-1)*s.cols+(col-1)]
}

// params is a CSI parameter list.
type params string

// int reads the i-th parameter (0-based) with the sequence's default;
// an empty or non-numeric parameter is the default too.
func (p params) int(i, def int) int {
	parts := strings.Split(string(p), ";")
	if i >= len(parts) {
		return def
	}
	n := 0
	for _, c := range parts[i] {
		if c < '0' || c > '9' {
			return def
		}
		n = n*10 + int(c-'0')
	}
	if n == 0 && def != 0 {
		return def
	}
	return n
}

func clamp(n, lo, hi int) int {
	switch {
	case n < lo:
		return lo
	case n > hi:
		return hi
	}
	return n
}

// ShowEscapes renders bytes with ESC as "ESC" and CR as "\\r" so a
// failure message reads the stream's sequences.
func ShowEscapes(b []byte) string {
	s := strings.ReplaceAll(string(b), "\x1b", "ESC")
	return strings.ReplaceAll(s, "\r", "\\r")
}
