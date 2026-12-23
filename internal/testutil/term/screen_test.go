package term

import (
	"strings"
	"testing"
)

// The screen model's own pins (test-strategy, "A terminal-rendering pin
// reads a modelled screen"): the model refuses what it cannot read, by
// name, and interprets the footer protocol's sequences as the terminals
// the design verified (tmux next-3.6, 83 by 24).

// feed writes s to the screen and fails on a refusal.
func feed(t *testing.T, s *Screen, b string) {
	t.Helper()
	if _, err := s.Write([]byte(b)); err != nil {
		t.Fatalf("the model refused %q: %v", ShowEscapes([]byte(b)), err)
	}
}

// TestScreenRefusesWhatItCannotRead: a sequence outside the set fails
// naming it — the cursor hidden, the screen cleared, a bell, a tab, a
// reverse index, a full reset, an alternate screen, an ANSI save.
func TestScreenRefusesWhatItCannotRead(t *testing.T) {
	for _, seq := range []string{"\x1b[?25l", "\x1b[2J", "\x07", "\t", "\x1bM", "\x1bc", "\x1b[?1049h", "\x1b7\x1b[s", "\x1b(B", "\x1b[10;2r", "\x1b[3K", "\x1b[1S", "\x1b[0J", "\x1bP"} {
		s := NewScreen(24, 80)
		_, err := s.Write([]byte("ok" + seq))
		if err == nil {
			t.Fatalf("sequence %q is outside the model's set and was not refused", ShowEscapes([]byte(seq)))
		}
		if !strings.Contains(err.Error(), "outside the model's set") && !strings.Contains(err.Error(), "scroll region") {
			t.Fatalf("the refusal does not name its cause: %v", err)
		}
		if seq == "\x1b[?1049h" && !strings.Contains(err.Error(), `\x1b[?1049h`) {
			t.Fatalf("the refusal does not name the sequence: %v", err)
		}
		t.Logf("%s", err)
	}
}

// TestScreenFooterProtocolRoundTrip: the arm from the BOTTOM row of a
// full screen, the command's lines, the lift — the screen reads as the
// tmux probe showed (design.md, Evidence): the frame alone on row H,
// the lines in order above it, the cursor home again after the lift.
func TestScreenFooterProtocolRoundTrip(t *testing.T) {
	s := NewScreen(24, 83)
	for i := 0; i < 30; i++ { // a used terminal: the screen full, the cursor on row 24
		feed(t, s, "old line "+string(rune('a'+i%26))+"\r\n")
	}
	feed(t, s, "testo run — cmd\r\n") // the start lines scroll with it
	if row, _ := s.Cursor(); row != 24 {
		t.Fatalf("the cursor before the arm = row %d, want 24", row)
	}
	feed(t, s, "\x1bD\x1b7\x1b[1;23r\x1b[24;1H\x1b[2K↷ waiting for results\x1b8\x1b[A")
	if top, bot := s.Region(); top != 1 || bot != 23 {
		t.Fatalf("region after the arm = %d..%d, want 1..23", top, bot)
	}
	if row, col := s.Cursor(); row != 23 || col != 1 {
		t.Fatalf("cursor after the arm = %d,%d, want 23,1 (the blank row above the footer)", row, col)
	}
	if got := s.Text()[23]; got != "↷ waiting for results" {
		t.Fatalf("row 24 = %q", got)
	}
	for i := 0; i < 6; i++ {
		feed(t, s, "tests/system/test_file_"+string(rune('0'+i))+".py sssssss\r\n")
	}
	rows := s.Text()
	if got := rows[23]; got != "↷ waiting for results" {
		t.Fatalf("row 24 after the command's lines = %q", got)
	}
	// The IND scrolled the full screen once: the start line sits on row
	// 16, the command's six lines follow from row 17 (the region scrolls
	// them), the cursor on the blank row 23 inside the region.
	for i := 0; i < 6; i++ {
		if got := rows[16+i]; got != "tests/system/test_file_"+string(rune('0'+i))+".py sssssss" {
			t.Fatalf("row %d = %q, want the command's line %d in order", 17+i, got, i)
		}
	}
	if got := rows[15]; !strings.HasPrefix(got, "testo run —") {
		t.Fatalf("row 16 = %q, want the start line kept", got)
	}
	if row, _ := s.Cursor(); row != 23 {
		t.Fatalf("cursor after the command's lines = row %d, want 23", row)
	}
	// A repaint: save, address row 24, erase, the frame, restore.
	feed(t, s, "\x1b7\x1b[24;1H\x1b[2K↷ uploading 3/3 · batch 1\x1b8")
	if got := s.Text()[23]; got != "↷ uploading 3/3 · batch 1" {
		t.Fatalf("row 24 after a repaint = %q", got)
	}
	if row, _ := s.Cursor(); row != 23 {
		t.Fatalf("a repaint moved the cursor: row %d", row)
	}
	// The lift.
	feed(t, s, "\x1b7\x1b[r\x1b[24;1H\x1b[2K\x1b8")
	if top, bot := s.Region(); top != 1 || bot != 24 {
		t.Fatalf("region after the lift = %d..%d, want the full screen", top, bot)
	}
	if got := s.Text()[23]; got != "" {
		t.Fatalf("row 24 after the lift = %q, want it erased", got)
	}
	if row, col := s.Cursor(); row != 23 || col != 1 {
		t.Fatalf("cursor after the lift = %d,%d, want 23,1", row, col)
	}
	// The end lines: the fresh row, then the summary. The screen is full,
	// so each line feed scrolls it (the summary ends on row 23 with the
	// empty fresh row above it, the cursor on the blank row 24).
	feed(t, s, "\r\n↷ uploaded 6 files in 1 batch\r\n")
	rows = s.Text()
	if rows[21] != "" || rows[22] != "↷ uploaded 6 files in 1 batch" {
		t.Fatalf("the end lines: row 22 = %q, row 23 = %q", rows[21], rows[22])
	}
	if row, _ := s.Cursor(); row != 24 {
		t.Fatalf("cursor after the end lines = row %d, want 24", row)
	}
}

// TestScreenLastColumnRule: the write in the last column leaves the wrap
// pending; the next printable opens the next row; a CR, a CUP and a
// DECRC clear it (the pending-wrap edge of design.md's Risks).
func TestScreenLastColumnRule(t *testing.T) {
	s := NewScreen(4, 10)
	feed(t, s, "0123456789")
	if row, col := s.Cursor(); row != 1 || col != 10 {
		t.Fatalf("after the last column: cursor %d,%d, want 1,10 (the wrap pending)", row, col)
	}
	feed(t, s, "X")
	if row, col := s.Cursor(); row != 2 || col != 2 {
		t.Fatalf("the wrap did not open row 2: cursor %d,%d", row, col)
	}
	if got := s.Text()[1]; got != "X" {
		t.Fatalf("row 2 = %q", got)
	}
	s = NewScreen(4, 10)
	feed(t, s, "0123456789\r")
	feed(t, s, "Y")
	if row, _ := s.Cursor(); row != 1 {
		t.Fatalf("a CR must clear the pending wrap: row %d", row)
	}
	s = NewScreen(4, 10)
	feed(t, s, "0123456789\x1b7") // the wrap pending, the cursor saved at the last column
	feed(t, s, "\x1b8")
	feed(t, s, "Z")
	if row, _ := s.Cursor(); row != 1 {
		t.Fatalf("DECRC must clear the pending wrap (the Risks' edge): row %d", row)
	}
	if got := s.Text()[0]; got != "012345678Z" {
		t.Fatalf("row 1 = %q", got)
	}
}

// TestScreenRegionScroll: the line feed scrolls the REGION on its last
// row and leaves the rows below it alone; below the region at the
// screen's bottom it neither scrolls nor moves; IND keeps the column.
func TestScreenRegionScroll(t *testing.T) {
	s := NewScreen(5, 10)
	feed(t, s, "\x1b[1;4r") // rows 1..4 scroll; row 5 is the footer's
	if top, bot := s.Region(); top != 1 || bot != 4 {
		t.Fatalf("region = %d..%d", top, bot)
	}
	if row, col := s.Cursor(); row != 1 || col != 1 {
		t.Fatalf("DECSTBM must home the cursor: %d,%d", row, col)
	}
	feed(t, s, "a\r\nb\r\nc\r\nd\r\n")
	rows := s.Text()
	if rows[0] != "b" || rows[3] != "" {
		t.Fatalf("the region scrolled wrong: %q", rows)
	}
	feed(t, s, "\x1b7\x1b[5;1Hfooter\x1b8")
	if row, col := s.Cursor(); row != 4 || col != 1 {
		t.Fatalf("cursor after the footer write = %d,%d, want 4,1", row, col)
	}
	feed(t, s, "\n") // row 4 is the region's last: it scrolls, the footer stays
	rows = s.Text()
	if rows[4] != "footer" || rows[0] != "c" || rows[3] != "" {
		t.Fatalf("the scroll ate the footer or kept stale rows: %q", rows)
	}
	if row, _ := s.Cursor(); row != 4 {
		t.Fatalf("cursor after the scrolling LF = row %d, want 4", row)
	}
	// Below the region at the screen's bottom.
	feed(t, s, "\x1b[5;3H")
	feed(t, s, "\n")
	if row, _ := s.Cursor(); row != 5 {
		t.Fatalf("an LF below the region at the bottom moved the cursor: row %d", row)
	}
	// IND keeps the column (the arm's first byte: a line feed under ONLCR would reset it).
	feed(t, s, "\x1b[2;5H\x1bD")
	if row, col := s.Cursor(); row != 3 || col != 5 {
		t.Fatalf("IND moved to %d,%d, want 3,5", row, col)
	}
}

// TestScreenSplitSequence: an escape sequence split across two writes
// is held until complete, never refused.
func TestScreenSplitSequence(t *testing.T) {
	s := NewScreen(24, 80)
	feed(t, s, "ab\x1b")
	feed(t, s, "[5;")
	feed(t, s, "3Hcd")
	if row, col := s.Cursor(); row != 5 || col != 5 {
		t.Fatalf("cursor = %d,%d, want 5,5", row, col)
	}
	if got := s.Text()[4]; got != "  cd" {
		t.Fatalf("row 5 = %q", got)
	}
}

// TestScreenSGRRecordedNotRendered: the styled start lines' colours
// are recorded and never rendered; the rows read as plain text.
func TestScreenSGRRecordedNotRendered(t *testing.T) {
	s := NewScreen(3, 20)
	feed(t, s, "\x1b[1mtesto run\x1b[0m — \x1b[2mcmd\x1b[0m\r\n\x1b[31mred\x1b[0m\r\n")
	if got := s.Text()[0]; got != "testo run — cmd" {
		t.Fatalf("row 1 = %q", got)
	}
	if got := s.Text()[1]; got != "red" {
		t.Fatalf("row 2 = %q", got)
	}
	if want := []string{"\x1b[1m", "\x1b[0m", "\x1b[2m", "\x1b[0m", "\x1b[31m", "\x1b[0m"}; strings.Join(s.SGR(), " ") != strings.Join(want, " ") {
		t.Fatalf("SGR recorded = %q", s.SGR())
	}
}

// TestScreenResize: a grow adds blank rows below and resets the region;
// a shrink drops the top rows; the cursor and the saved cursor clamp.
func TestScreenResize(t *testing.T) {
	s := NewScreen(4, 6)
	feed(t, s, "one\r\ntwo\r\n333\r\n444\x1b[1;3r\x1b[4;2H")
	s.Resize(6, 6)
	if top, bot := s.Region(); top != 1 || bot != 6 {
		t.Fatalf("a resize must reset the region: %d..%d", top, bot)
	}
	rows := s.Text()
	if len(rows) != 6 || rows[3] != "444" || rows[5] != "" {
		t.Fatalf("after the grow: %q", rows)
	}
	if row, _ := s.Cursor(); row != 4 {
		t.Fatalf("the cursor after the grow = row %d", row)
	}
	s.Resize(2, 3)
	rows = s.Text()
	if len(rows) != 2 || rows[0] != "333" || rows[1] != "444" {
		t.Fatalf("after the shrink (the rows around the cursor, three columns each): %q", rows)
	}
	if row, col := s.Cursor(); row != 2 || col != 2 {
		t.Fatalf("the cursor after the shrink = %d,%d, want 2,2", row, col)
	}
}

// TestScreenRecordsQueries: an OSC string and a status report request
// leave the screen alone and are recorded (the styled UI's library asks
// a terminal for its background colour at start); the bytes around them
// land as if they never were.
func TestScreenRecordsQueries(t *testing.T) {
	s := NewScreen(4, 20)
	feed(t, s, "\x1b]11;?\x1b\\\x1b[6nab\x1b]0;title\x07cd\r\n")
	if got := s.Text()[0]; got != "abcd" {
		t.Fatalf("row 1 = %q", got)
	}
	if want := []string{"\x1b]11;?\x1b\\", "\x1b[6n", "\x1b]0;title\x07"}; strings.Join(s.Queries(), " ") != strings.Join(want, " ") {
		t.Fatalf("queries recorded = %q, want %q", s.Queries(), want)
	}
	if row, col := s.Cursor(); row != 2 || col != 1 {
		t.Fatalf("cursor = %d,%d", row, col)
	}
	// A split OSC waits for its terminator.
	s = NewScreen(4, 20)
	feed(t, s, "\x1b]11;")
	feed(t, s, "?\x1b\\x")
	if got := s.Text()[0]; got != "x" || len(s.Queries()) != 1 {
		t.Fatalf("row 1 = %q, queries %q", got, s.Queries())
	}
}
