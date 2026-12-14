package triage

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// boundText must truncate on a rune boundary — the result is always valid
// UTF-8 (a split rune would poison every downstream compare and render,
// and invalid UTF-8 round-trips driver-dependently through SQLite/JSON).
func TestBoundTextRuneSafe(t *testing.T) {
	multibyte := strings.Repeat("é", 400) // 2 bytes each: len 800
	for _, n := range []int{1, 2, 3, 7, 300, 799, 800} {
		got := boundText(multibyte, n)
		if !utf8.ValidString(got) {
			t.Fatalf("boundText(é…, %d) produced invalid UTF-8: %q", n, got)
		}
		if strings.ContainsRune(got, 0xFFFD) {
			t.Fatalf("replacement rune leaked in at n=%d: %q", n, got)
		}
	}
	// Mixed content: the boundary may land inside a 4-byte emoji.
	mixed := strings.Repeat("a🎉b", 300)
	for _, n := range []int{1, 2, 3, 4, 5, 900} {
		if got := boundText(mixed, n); !utf8.ValidString(got) {
			t.Fatalf("boundText(mixed, %d) produced invalid UTF-8: %q", n, got)
		}
	}
	// Short strings pass through untouched.
	if got := boundText("héllo", 100); got != "héllo" {
		t.Fatalf("short string mutated: %q", got)
	}
	// ASCII fast path unchanged.
	if got := boundText(strings.Repeat("x", 3000), 300); got != strings.Repeat("x", 300)+"…" {
		t.Fatalf("ascii truncation changed: %q", got)
	}
}
