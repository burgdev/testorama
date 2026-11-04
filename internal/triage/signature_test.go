package triage

import (
	"regexp"
	"strings"
	"testing"
)

// Signature transparency (add-triage-signature-ux): every normalized
// line round-trips to a concrete regex that matches FRESH raw-shaped
// text of the same failure. These tests pin the round-trip per token
// class and across the whole fixture suite.

// lineRoundTrip asserts: the generated regex for one normalized line
// matches the given fresh text (preNormalized the way the matcher does)
// and rejects the miss text.
func lineRoundTrip(t *testing.T, name, normLine, hit, miss string) {
	t.Helper()
	re, err := regexp.Compile(`(?i)` + linePattern(normLine))
	if err != nil {
		t.Fatalf("%s: generated pattern does not compile: %v", name, err)
	}
	if !re.MatchString(preNormalize(hit)) {
		t.Errorf("%s: generated %q does not match fresh text %q", name, re.String(), hit)
	}
	if miss != "" && re.MatchString(preNormalize(miss)) {
		t.Errorf("%s: generated %q must not match %q", name, re.String(), miss)
	}
}

// TestLinePatternTokenRoundTrip walks every token class — including
// tokens embedded mid-word (the normalizer replaces anywhere, so
// "port=<n>):" and "(<n>.<n>)" must expand too, not just whole words).
func TestLinePatternTokenRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, norm, hit, miss string
	}{
		{"number whole word", "retry <n> of <n> attempts", "retry 3 of 17 attempts", "retry some of many attempts"},
		{"number embedded", "port=<n>): max retries", "port=8080): max retries", "port=abc): max retries"},
		{"uuid", "request <uuid> failed", "request 6f1c2ab8-1234-4d5e-9f01-aabbccddeeff failed", "request 6f1c2ab8-1234 failed"},
		{"epoch timestamp", "job <n> started at <ts>", "job 7 started at 1700000000000", "job 7 started at 1234"},
		{"epoch seconds", "failed at <ts> sharp", "failed at 1700000000 sharp", "failed at 99999999999 sharp"},
		{"iso timestamp", "failed at <ts> utc", "failed at 2025-01-30T08:12:44Z utc", "failed at 2025-01-30 utc"},
		{"iso with offset", "failed at <ts>", "failed at 2025-01-30 08:12:44+02:00", ""},
		{"hex 0x", "pointer <hex> dereferenced", "pointer 0xc0000a6010 dereferenced", "pointer 12345 dereferenced"},
		{"long hex run", "hash <hex> mismatch", "hash aabbccddeeff0011 mismatch", "hash abc mismatch"},
		{"duration", "timed out after <dur>", "timed out after 30000ms", "timed out after 30000 bytes"},
		{"duration micro", "took <dur> total", "took 42µs total", "took 42s of cpu"},
		{"mixed tokens", "get /api/v1/cart returned <n> at <ts> (request <uuid>)",
			"GET /api/v1/cart returned 503 at 2025-02-01T19:03:02Z (request 00aa11bb-4321-4d5e-9f01-001122334455)", ""},
		{"dotted quad", "refused (<n>.<n>.<n>.<n>, <n>)", "refused (127.0.0.1, 8080)", "refused (localhost, 8080)"},
	} {
		lineRoundTrip(t, tc.name, tc.norm, tc.hit, tc.miss)
	}
}

// TestPreNormalizeHalfwayForm pins the halfway contract: trim, lowercase,
// strip quotes, collapse whitespace per line — but keep raw values.
func TestPreNormalizeHalfwayForm(t *testing.T) {
	got := preNormalize("  Expected 'OK' got \"DECLINED\"  \nat Shop.checkout (shop.spec.ts:42)")
	want := "expected ok got declined\nat shop.checkout (shop.spec.ts:42)"
	if got != want {
		t.Fatalf("preNormalize = %q, want %q", got, want)
	}
	if preNormalize("") != "" {
		t.Fatal("empty input must stay empty")
	}
}

// TestGeneratePatternsFixtureSuiteRoundTrip: the generated regex pair of
// EVERY fixture group's first input must match the message and trace of
// every other input in the group — the concrete proof that the stored
// signature explains the hash and the popover regex is honest.
func TestGeneratePatternsFixtureSuiteRoundTrip(t *testing.T) {
	f := loadFixtures(t)
	cfg := DefaultSettings().Fingerprint
	for _, g := range f.Groups {
		sig := SignatureParts(cfg, g.Status, g.Inputs[0].Message, g.Inputs[0].Trace)
		pats := GeneratePatterns(sig)
		if pats.Message == "" {
			t.Fatalf("%s: empty generated message pattern", g.Name)
		}
		if pats.Trace == "" {
			t.Fatalf("%s: empty generated trace pattern", g.Name)
		}
		mre, err := regexp.Compile(pats.Message)
		if err != nil {
			t.Fatalf("%s: message pattern %q: %v", g.Name, pats.Message, err)
		}
		tre, err := regexp.Compile(pats.Trace)
		if err != nil {
			t.Fatalf("%s: trace pattern %q: %v", g.Name, pats.Trace, err)
		}
		for i, in := range g.Inputs {
			if !mre.MatchString(preNormalize(in.Message)) {
				t.Errorf("%s [%s] input %d: message pattern %q does not match %q",
					g.Name, g.Lang, i, pats.Message, in.Message)
			}
			if !tre.MatchString(preNormalize(in.Trace)) {
				t.Errorf("%s [%s] input %d: trace pattern %q does not match trace:\n%s",
					g.Name, g.Lang, i, pats.Trace, in.Trace)
			}
		}
	}
}

// TestGeneratePatternsShape pins the structural rules: message lines
// join on whitespace, trace frames join order-tolerantly (vendor frames
// interleave), empty sides are no-ops, case is tolerated.
func TestGeneratePatternsShape(t *testing.T) {
	sig := SignatureInfo{
		Status:  "failed",
		Message: []string{"expected ok"},
		Trace:   []string{"at own.a (a.ts:<n>)", "at own.b (b.ts:<n>)"},
	}
	p := GeneratePatterns(sig)
	if !strings.HasPrefix(p.Message, "(?i)") || !strings.Contains(p.Message, `expected\s+ok`) {
		t.Errorf("message pattern = %q, want case-insensitive expected\\s+ok", p.Message)
	}
	re := regexp.MustCompile(p.Trace)
	withVendor := "at own.a (a.ts:1)\n    at Object.run (/repo/node_modules/playwright/index.js:881)\n    at own.b (b.ts:2)"
	if !re.MatchString(preNormalize(withVendor)) {
		t.Errorf("trace pattern %q must tolerate interleaved vendor frames:\n%s", p.Trace, withVendor)
	}
	// Out-of-order frames must not match (ordered join).
	if re.MatchString(preNormalize("at own.b (b.ts:2)\nat own.a (a.ts:1)")) {
		t.Errorf("trace pattern %q must be order-sensitive", p.Trace)
	}
	// Case tolerance comes from the (?i) prefix.
	if !regexp.MustCompile(p.Message).MatchString(preNormalize("Expected OK")) {
		t.Error("message pattern must be case-insensitive")
	}
	// Empty sides are no constraints, never invalid regexes.
	empty := GeneratePatterns(SignatureInfo{Status: "failed"})
	if empty.Message != "" || empty.Trace != "" {
		t.Errorf("empty signature must generate empty patterns, got %+v", empty)
	}
}

// TestMessageKeyStableUnderTraceChange: the message tier identity ignores
// the trace entirely — same status+message across differing traces (and
// across cases: no stable key) is the merge-candidate identity.
func TestMessageKeyStableUnderTraceChange(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	a := MessageKey(cfg, "failed", "boom one")
	b := MessageKey(cfg, "failed", "boom one\nwith more noise")
	c := MessageKey(cfg, "failed", "boom two")
	if a != b {
		t.Error("message key must consider only the first M message lines")
	}
	if a == c {
		t.Error("different messages must produce different keys")
	}
	if MessageKey(cfg, "failed", "boom one") == MessageKey(cfg, "broken", "boom one") {
		t.Fatal("sanity: keys should differ by status")
	}
	if MessageKey(cfg, "failed", "boom one") == "" {
		t.Fatal("empty key")
	}
}
