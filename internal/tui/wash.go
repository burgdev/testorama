// wash.go — the hover column wash: a very dim background strip over the
// hovered table column (mouse motion), SGR-aware so it survives the
// inner \x1b[0m resets that styled cells carry. The wash is a render-time
// overlay on the visible line — no rebuilds, no state beyond the hovered
// column index, and the ❯ selection marker stays exactly as it is.
package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// hoverWashSeq is the dim wash background for one theme (a lift over the
// page background — visible, never loud).
func (t *Theme) hoverWashSeq() string {
	if t.plain {
		return "" // the plain-parity law: NO_COLOR/TERM=dumb ⇒ zero escapes
	}
	c := "#1D2430" // dark: a step above #101318
	if !t.dark {
		c = "#E8EAEE" // light: a step below #FFFFFF
	}
	// parse hex to the SGR truecolor sequence without termenv
	r, g, b := hexRGB(c)
	return "\x1b[48;2;" + itoa(r) + ";" + itoa(g) + ";" + itoa(b) + "m"
}

// cursorRowSeq is the cursor row's accent-tinted background (2.9): a
// clear step above the hover column wash — the ❯ row reads at a
// glance on every list surface (tables, trees, pickers, settings).
func (t *Theme) cursorRowSeq() string {
	if t.plain {
		return "" // the plain-parity law: zero escapes
	}
	c := "#1D3336" // dark: the page bg lifted toward tor-teal
	if !t.dark {
		c = "#D8E6E8" // light: white cooled toward the accent
	}
	r, g, b := hexRGB(c)
	return "\x1b[48;2;" + itoa(r) + ";" + itoa(g) + ";" + itoa(b) + "m"
}

// settleFlashSeq is the runs-list settle flash (4.6): the just-settled
// run's row background — one step brighter than the cursor tint, so a
// settling row outranks the cursor for its ~2 seconds. Verdict-neutral
// by design (a failed settle flashes exactly like a pass); the flash
// is two discrete states (tint on → tick → gone), never per-frame
// animation — reduced-motion-safe. Plain themes render nothing (the
// parity law).
func (t *Theme) settleFlashSeq() string {
	if t.plain {
		return "" // the plain-parity law: zero escapes
	}
	c := "#2E3A50" // dark: the cursor tint (#1D3336) lifted a step brighter
	if !t.dark {
		c = "#CBD9F0" // light: white cooled toward the flash's step
	}
	r, g, b := hexRGB(c)
	return "\x1b[48;2;" + itoa(r) + ";" + itoa(g) + ";" + itoa(b) + "m"
}

// hexRGB parses #RRGGBB byte by byte: a multi-byte rune is read as its
// bytes (neither a hex digit: 0), never as the digit its low byte happens
// to be (fix-lint-gosec, R-LG-1, oracle M-G2: TestHexRGBParsesBytes).
func hexRGB(s string) (int, int, int) {
	s = strings.TrimPrefix(s, "#")
	v := 0
	for i := 0; i < len(s); i++ {
		v = v*16 + hexVal(s[i])
	}
	return v >> 16 & 0xFF, v >> 8 & 0xFF, v & 0xFF
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return 0
}

// washSpan overlays bgSeq over the visible cell range [start, start+w)
// of a styled line: bg starts at the span, is re-applied after every
// inner reset (inner foregrounds survive; their \x1b[0m would otherwise
// clear the wash — this is the full-row cursor tint's core law: the
// wash owns the ROW's background, the content's own colors paint on
// top), and a reset ends the span.
func washSpan(line string, start, w int, bgSeq string) string {
	if w <= 0 || bgSeq == "" {
		return line
	}
	var b strings.Builder
	x := 0     // visible cell position
	inEsc := 0 // 0 = text; 1 = saw ESC; 2 = inside the sequence body
	startDone := false
	var seq []byte // the current CSI sequence's params (reset detection)
	i := 0
	n := len(line)
	for i < n {
		c := line[i]
		if inEsc == 1 {
			// the byte right after ESC is the introducer ('[') — part of
			// the sequence, never a final byte (the wash must never split
			// an escape)
			b.WriteByte(c)
			inEsc = 2
			i++
			continue
		}
		if inEsc == 2 {
			b.WriteByte(c)
			// CSI ends at the final byte (0x40–0x7E); '[' already consumed
			if c >= 0x40 && c <= 0x7E {
				inEsc = 0
				// an inner SGR reset cleared the wash's background —
				// re-arm it, unless that same sequence sets its own
				// background (then the content's bg keeps the row). seq
				// holds the params WITHOUT this final byte.
				if startDone && c == 'm' && sgrClearsWash(string(seq)) {
					b.WriteString(bgSeq)
				}
				seq = seq[:0]
				i++
				continue
			}
			if len(seq) < 64 {
				seq = append(seq, c) // cap: pathological params never grow
			}
			i++
			continue
		}
		if c == 0x1B {
			b.WriteByte(c)
			inEsc = 1
			i++
			continue
		}
		if c == '\n' || c == '\r' {
			b.WriteByte(c)
			i++
			continue
		}
		// multi-byte UTF-8: copy the whole rune, count one cell
		l := utf8Len(c)
		runeEnd := i + l
		if !startDone && x >= start {
			b.WriteString(bgSeq)
			startDone = true
		}
		if startDone && x >= start+w {
			b.WriteString("\x1b[0m")
			// remaining bytes pass through untouched
			b.WriteString(line[i:])
			return b.String()
		}
		b.WriteString(line[i:runeEnd])
		x++
		i = runeEnd
	}
	if startDone {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// sgrClearsWash reports whether one SGR sequence's params (WITHOUT the
// final 'm') reset every attribute — clearing the wash's background —
// while setting no background of its own (lipgloss cells end in a bare
// \x1b[0m; the cursor-row tint re-arms right after those).
func sgrClearsWash(params string) bool {
	if params == "" {
		return true // \x1b[m — the implicit full reset
	}
	parts := strings.Split(params, ";")
	first := strings.TrimLeft(parts[0], "0") // "0"/"00"… = reset; "" = bare
	if parts[0] == "" || first == "" {
		// a leading reset: re-arm UNLESS the same sequence sets its own
		// background (0;48;2;…m — the content's bg keeps the row)
		for _, p := range parts[1:] {
			if sgrSetsBg(p) {
				return false
			}
		}
		return true
	}
	return false // no leading reset — the wash's background survives
}

// sgrSetsBg: one SGR parameter that sets a background (48 true/256,
// 49 default-bg, 40-47 and 100-107 legacy).
func sgrSetsBg(p string) bool {
	if p == "48" || p == "49" {
		return true
	}
	if len(p) == 2 && p[0] == '4' && p[1] >= '0' && p[1] <= '7' {
		return true // 40-47
	}
	if len(p) == 3 && p[0] == '1' && p[1] == '0' && p[2] >= '0' && p[2] <= '7' {
		return true // 100-107
	}
	return false
}

// cursorRowWash paints one cursor row's FULL width with the accent
// tint (the 2.9 law: the tint owns the whole row, never just the last
// styled span). The row pads to w first — the trailing padding cells
// are part of the row — then the SGR-aware wash composes the tint
// UNDER the content's own colors. w is the same bound the caller
// truncates to (the pane's interior).
func (m *Model) cursorRowWash(row string, w int) string {
	if rw := lipgloss.Width(row); rw > w {
		w = rw // never truncate here; the caller's bound still applies
	}
	row = cellStyled(row, w)
	return washSpan(row, 0, w, m.theme.cursorRowSeq())
}

// utf8Len returns the byte length of the rune starting with c.
func utf8Len(c byte) int {
	switch {
	case c >= 0xF0:
		return 4
	case c >= 0xE0:
		return 3
	case c >= 0xC0:
		return 2
	default:
		return 1
	}
}

// setHover records the hovered column (index into cols; -1 = none) for
// the active table, clearing every other table's hover. Returns true
// when something changed (the caller lets bubbletea repaint — no
// rebuild, the wash is a render-time overlay).
func (m *Model) setHover(col int) bool {
	active := m.activeTable()
	changed := false
	for _, t := range []*ttable{m.table, pickerTable(m), detailTable(m),
		casesTable(m), historyTable(m)} {
		if t == nil {
			continue
		}
		want := -1
		if t == active && col >= 0 {
			want = col
		}
		if t.hoverCol != want {
			t.hoverCol = want
			changed = true
		}
	}
	return changed
}

func pickerTable(m *Model) *ttable {
	if m.picker != nil {
		return m.picker.table
	}
	return nil
}

func detailTable(m *Model) *ttable {
	if m.detail != nil {
		return m.detail.table
	}
	return nil
}

func casesTable(m *Model) *ttable {
	if m.cases != nil {
		return m.cases.table
	}
	return nil
}

func historyTable(m *Model) *ttable {
	if m.hist != nil {
		return m.hist.table
	}
	return nil
}
