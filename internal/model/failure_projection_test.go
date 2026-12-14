// Failure-projection tests: the message-key normalization shape and the
// AI-verdict contract validation.
package model

import (
	"strings"
	"testing"
)

func TestResultMessageKeyShape(t *testing.T) {
	// Same reason (after normalization) → same key: number/duration
	// noise normalizes away. (Hostnames do NOT — they are signal.)
	a := ResultMessageKey("failed", "Connection refused after 3001 ms (attempt 7)")
	b := ResultMessageKey("failed", "connection refused after 12 ms (attempt 3)")
	if a != b {
		t.Fatalf("normalized-equal messages must share the key:\n%s\n%s", a, b)
	}
	// Different status → different key.
	if ResultMessageKey("failed", "boom") == ResultMessageKey("broken", "boom") {
		t.Fatal("status participates in the key")
	}
	// Different (non-normalized-away) message → different key.
	if ResultMessageKey("failed", "timeout waiting for lock") == ResultMessageKey("failed", "connection refused") {
		t.Fatal("distinct reasons must differ")
	}
	// Case + whitespace + UUID/timestamp noise normalize away.
	c := ResultMessageKey("failed", "Request 3f2504e0-4f89-11d3-9a0c-0305e82c3301 FAILED")
	d := ResultMessageKey("failed", "request <uuid> failed")
	if c != d {
		t.Fatalf("uuid noise must normalize away: %s vs %s", c, d)
	}
	// Only the FIRST message line participates.
	if ResultMessageKey("failed", "line one\nline two") != ResultMessageKey("failed", "line one\nother") {
		t.Fatal("only the first message line participates")
	}
	// Empty message: still a stable key.
	if len(ResultMessageKey("failed", "")) != 64 {
		t.Fatal("empty message still hashes (64 hex)")
	}
	// Determinism: same input, same digest (double compute).
	if a, b := ResultMessageKey("failed", "x"), ResultMessageKey("failed", "x"); a != b {
		t.Fatalf("must be deterministic: %s vs %s", a, b)
	}
}

func TestNormalizeMessageLine(t *testing.T) {
	cases := [][2]string{
		{"  Hello   World  ", "hello world"},
		{"assert 1 == 2", "assert <n> == <n>"},
		{"waited 150ms", "waited <dur>"},
		{"at 0x7f3a1b2c", "at <hex>"},
		{"sha 74f2a1b3c4d5e6f708192a3b4c5d6e7f checksum", "sha <hex> checksum"},
		{"'quoted' \"text\"", "quoted text"},
		{"2026-11-08T10:30:00Z marker", "<ts> marker"},
	}
	for _, c := range cases {
		if got := NormalizeMessageLine(c[0]); got != c[1] {
			t.Errorf("NormalizeMessageLine(%q) = %q, want %q", c[0], got, c[1])
		}
	}
	if NormalizeMessageLine("   ") != "" {
		t.Error("whitespace-only line normalizes to empty")
	}
}

func TestAIVerdictContract(t *testing.T) {
	// Absent/empty → nil, no error.
	if v, err := ParseAIVerdict(""); err != nil || v != nil {
		t.Fatalf("empty payload: %+v %v", v, err)
	}
	// The canonical shape.
	v, err := ParseAIVerdict(`{"verdict":"flaky infra","nextAction":"rerun once"}`)
	if err != nil || v.Verdict != "flaky infra" || v.NextAction != "rerun once" {
		t.Fatalf("canonical payload: %+v %v", v, err)
	}
	// Verdict-only is legal.
	if v, err = ParseAIVerdict(`{"verdict":"ok"}`); err != nil || v.NextAction != "" {
		t.Fatalf("verdict-only: %+v %v", v, err)
	}
	// Garbage refuses (recorded, never fatal at ingest).
	for _, bad := range []string{
		"just a sentence",
		`{"nextAction":"no verdict"}`,
		`[]`,
		`{"verdict":123}`,
	} {
		if _, err := ParseAIVerdict(bad); err == nil {
			t.Errorf("payload %q must refuse", bad)
		}
	}
	// Length bound.
	if _, err := ParseAIVerdict(`{"verdict":"` + strings.Repeat("x", 5000) + `"}`); err == nil {
		t.Error("oversized payload must refuse")
	}
	// Canonical encode/decode round-trip; empty verdict encodes to ''.
	enc := EncodeAIVerdict(&AIVerdict{Verdict: "v", NextAction: "n"})
	if back, err := ParseAIVerdict(enc); err != nil || back.Verdict != "v" || back.NextAction != "n" {
		t.Fatalf("encode round-trip: %s → %+v %v", enc, back, err)
	}
	if EncodeAIVerdict(&AIVerdict{Verdict: "  "}) != "" {
		t.Error("blank verdict encodes to none")
	}
	if EncodeAIVerdict(nil) != "" {
		t.Error("nil encodes to none")
	}
}

// TestEncodeAIVerdictLengthGuard: the encoder's bound covers the ENCODED
// JSON — escaping overhead included — so every emitted payload parses
// back (the round-trip invariant); huge fields clamp, not overflow.
func TestEncodeAIVerdictLengthGuard(t *testing.T) {
	// A verdict just under the raw bound but full of quotes/newlines:
	// JSON escaping expands it past 4KiB unless the guard clamps.
	evil := strings.Repeat("a\"\n", 1400) // 4200 raw chars, ~2.4x escape expansion
	enc := EncodeAIVerdict(&AIVerdict{Verdict: evil, NextAction: "rerun"})
	if enc == "" {
		t.Fatal("clamp must keep the payload, not drop it")
	}
	if len(enc) > AIVerdictMaxLen {
		t.Fatalf("encoded payload %d > %d (escaping overhead must count)", len(enc), AIVerdictMaxLen)
	}
	v, err := ParseAIVerdict(enc)
	if err != nil || v == nil || strings.TrimSpace(v.Verdict) == "" {
		t.Fatalf("clamped payload must round-trip: %v", err)
	}
	// A huge nextAction clamps too (the roomier field trims first).
	enc = EncodeAIVerdict(&AIVerdict{Verdict: "flaky", NextAction: strings.Repeat("z", 9000)})
	if len(enc) > AIVerdictMaxLen {
		t.Fatalf("nextAction clamp: %d", len(enc))
	}
	if v, err := ParseAIVerdict(enc); err != nil || v.Verdict != "flaky" {
		t.Fatalf("verdict survives the nextAction clamp: %v", err)
	}
	// Multibyte runes never split mid-sequence (the payload re-parses as
	// valid JSON regardless — json.Marshal replaces broken UTF-8 — but
	// the clamp backs off to rune boundaries).
	enc = EncodeAIVerdict(&AIVerdict{Verdict: strings.Repeat("ü", 3000)})
	if v, err := ParseAIVerdict(enc); err != nil || len(v.Verdict) < 2000 {
		t.Fatalf("rune-boundary clamp: %v", err)
	}
	// A verdict that cannot fit at all is dropped (never an over-long row).
	if enc := EncodeAIVerdict(&AIVerdict{Verdict: strings.Repeat("x", AIVerdictMaxLen)}); len(enc) > AIVerdictMaxLen {
		t.Fatalf("hard bound: %d", len(enc))
	}
}
