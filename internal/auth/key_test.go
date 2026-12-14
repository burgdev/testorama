package auth

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestNewTokenFormat(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		tok, err := NewToken()
		if err != nil {
			t.Fatal(err)
		}
		if !ValidTokenFormat(tok) {
			t.Fatalf("generated token fails format check: %q", tok)
		}
		if len(tok) != len(TokenPrefix)+tokenLen {
			t.Fatalf("token length = %d, want %d", len(tok), len(TokenPrefix)+tokenLen)
		}
		if seen[tok] {
			t.Fatalf("token collision at iteration %d", i)
		}
		seen[tok] = true
	}
	// alphabet sanity: base62 only
	tok, _ := NewToken()
	for _, c := range tok[len(TokenPrefix):] {
		if !bytes.ContainsRune([]byte(tokenAlphabet), c) {
			t.Fatalf("non-base62 char %q in %q", c, tok)
		}
	}
}

func TestValidTokenFormatRejects(t *testing.T) {
	for _, bad := range []string{"", "tor_", "tor_abc", "tor_short_but_way_too_short_to_be_real_key!",
		"xhr_0123456789012345678901234567890123456789012345",
		"tor_0123456789012345678901234567890123456789012345EXTRAEXTRAEXTRAEXTRAEXTRAEXTRA"} {
		if ValidTokenFormat(bad) {
			t.Errorf("ValidTokenFormat(%q) = true", bad)
		}
	}
}

// TestValidTokenFormatRefusesMultiByteRunes pins the byte-wise alphabet
// check (fix-lint-gosec, R-LG-1, oracle M-G2): the body is iterated as BYTES,
// so a multi-byte rune is never one of the alphabet. RED before the check,
// where the loop ranged over runes and truncated each to a byte: U+0130
// (0x130) read as 0x30, the digit 0, and a body of twelve of them passed
// the format filter; GREEN after; the mutant that ranges over runes again
// turns it red.
func TestValidTokenFormatRefusesMultiByteRunes(t *testing.T) {
	for _, body := range []string{
		strings.Repeat("\u0130", 12), // U+0130: the low byte 0x30 is '0'
		strings.Repeat("\u0141", 12), // U+0141: the low byte 0x41 is 'A'
		strings.Repeat("\u0161", 12), // U+0161: the low byte 0x61 is 'a'
		"abcdefghij\u0130l",          // one multi-byte rune among base62 bytes
	} {
		tok := TokenPrefix + body
		if ValidTokenFormat(tok) {
			t.Errorf("ValidTokenFormat(%q) = true, want false: a multi-byte rune is not base62", tok)
		}
	}
	// The control: the ASCII digits and letters the low bytes mimic pass.
	for _, body := range []string{"000000000000", "AAAAAAAAAAAA", "aaaaaaaaaaaa", "abcdefghij0l"} {
		if !ValidTokenFormat(TokenPrefix + body) {
			t.Errorf("ValidTokenFormat(%q) = false, want true", TokenPrefix+body)
		}
	}
}

func TestHashTokenPeppered(t *testing.T) {
	pepperA, pepperB := []byte("pepper-a"), []byte("pepper-b")
	h1 := HashToken(pepperA, "tor_x")
	if h1 != HashToken(pepperA, "tor_x") {
		t.Fatal("hash not deterministic")
	}
	if h1 == HashToken(pepperB, "tor_x") {
		t.Fatal("pepper ignored")
	}
	if h1 == HashToken(pepperA, "tor_y") {
		t.Fatal("token ignored")
	}
	// shape: hex sha256
	if raw, err := hex.DecodeString(h1); err != nil || len(raw) != sha256.Size {
		t.Fatalf("hash is not hex sha256: %q", h1)
	}
}

func TestConstantTimeEqual(t *testing.T) {
	a := DigestToken("tor_admin")
	if !ConstantTimeEqual(a, DigestToken("tor_admin")) {
		t.Fatal("equal digests must compare equal")
	}
	if ConstantTimeEqual(a, DigestToken("tor_other")) {
		t.Fatal("different digests compared equal")
	}
	if ConstantTimeEqual(a[:31], a) {
		t.Fatal("length mismatch compared equal")
	}
}

func TestTokenFromRequestCarriers(t *testing.T) {
	mk := func(headers map[string]string) *http.Request {
		r := &http.Request{Header: http.Header{}, URL: &url.URL{Path: "/api/v1/health"}}
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		return r
	}
	if got := TokenFromRequest(mk(map[string]string{"Authorization": "Bearer tor_abc"})); got != "tor_abc" {
		t.Fatalf("bearer = %q", got)
	}
	if got := TokenFromRequest(mk(map[string]string{"Authorization": "bearer tor_abc"})); got != "tor_abc" {
		t.Fatalf("scheme must be case-insensitive, got %q", got)
	}
	if got := TokenFromRequest(mk(map[string]string{"X-Testorama-Key": " tor_xyz "})); got != "tor_xyz" {
		t.Fatalf("x-key = %q", got)
	}
	if got := TokenFromRequest(mk(nil)); got != "" {
		t.Fatalf("no carriers = %q", got)
	}
	// query strings NEVER carry keys — not read, and flagged
	r := mk(nil)
	r.URL, _ = url.Parse("/api/v1/projects/ci/testruns?key=tor_supersecret1234567890123456789")
	if got := TokenFromRequest(r); got != "" {
		t.Fatalf("query-string key leaked into token: %q", got)
	}
	if name := QueryStringKeyViolation(r); name != "key" {
		t.Fatalf("query-string violation not flagged: %q", name)
	}
	if name := QueryStringKeyViolation(mk(nil)); name != "" {
		t.Fatalf("clean request flagged: %q", name)
	}
}
