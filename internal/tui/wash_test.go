package tui

import "testing"

// TestHexRGBParsesBytes pins the byte-wise parse of #RRGGBB (fix-lint-gosec,
// R-LG-1, oracle M-G2): every BYTE of the string goes through hexVal, so a
// multi-byte rune reads as its bytes (neither a hex digit: 0), never as the
// digit its low byte happens to be. RED before the check, where the loop
// ranged over runes and truncated each to a byte: U+0141 (0x141) read as
// 0x41, 'A', so "#<U+0141>00000" parsed as #A00000; GREEN after; the mutant
// that ranges over runes again turns it red.
func TestHexRGBParsesBytes(t *testing.T) {
	cases := []struct {
		in      string
		r, g, b int
	}{
		{"#1D2430", 0x1D, 0x24, 0x30},
		{"E8EAEE", 0xE8, 0xEA, 0xEE},
		{"#ff00aA", 0xFF, 0x00, 0xAA},
		{"#\u014100000", 0, 0, 0}, // U+0141 as the bytes C5 81: neither a hex digit
		{"#0\u0130", 0, 0, 0},     // U+0130 as the bytes C4 B0: the low byte's '0' is never read
	}
	for _, c := range cases {
		r, g, b := hexRGB(c.in)
		if r != c.r || g != c.g || b != c.b {
			t.Errorf("hexRGB(%q) = #%02X%02X%02X, want #%02X%02X%02X", c.in, r, g, b, c.r, c.g, c.b)
		}
	}
}
