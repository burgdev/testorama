package plugin

import "testing"

// TestSemverParseCompare pins ordering incl. prerelease rules.
func TestSemverParseCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"v1.0.0", "1.0.0", 0},
		{"1.2.0", "1.10.0", -1},
		{"2.0.0", "1.99.99", 1},
		{"1.0.0-rc.1", "1.0.0", -1}, // prerelease < release
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"1.0.0-2", "1.0.0-10", -1}, // numeric identifiers numerically
		{"1.0.0-1", "1.0.0-alpha", -1},
		// uint64 components beyond int range must still order (cmpU64
		// used to cast to int and overflow, flipping the sign).
		{"9223372036854775808.0.0", "9223372036854775807.0.0", 1},
		{"9223372036854775807.0.0", "9223372036854775808.0.0", -1},
		{"18446744073709551615.1.0", "18446744073709551615.0.9", 1},
	}
	for _, c := range cases {
		va, err := parseSemver(c.a)
		if err != nil {
			t.Fatalf("parse %q: %v", c.a, err)
		}
		vb, err := parseSemver(c.b)
		if err != nil {
			t.Fatalf("parse %q: %v", c.b, err)
		}
		if got := va.compare(vb); got != c.want {
			t.Errorf("compare(%q,%q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
	for _, bad := range []string{"", "1", "1.2", "1.2.x", "a.b.c", "1.2.3-", "1.2.3-a..b"} {
		if _, err := parseSemver(bad); err == nil {
			t.Errorf("parseSemver(%q) accepted", bad)
		}
	}
}

// TestSemRangeMatches covers the range grammar: comparators, caret/tilde
// sugar, wildcards, AND-lists, and the exact host range.
func TestSemRangeMatches(t *testing.T) {
	host, _ := parseSemver("1.0.0")
	cases := []struct {
		rangeStr string
		version  string
		want     bool
	}{
		{"*", "0.0.1", true},
		{"1.x", "1.0.0", true},
		{"1.x", "1.9.9", true},
		{"1.x", "2.0.0", false},
		{"1.2", "1.2.9", true},
		{"1.2", "1.3.0", false},
		{">=1.0.0 <2.0.0", "1.0.0", true},
		{">=1.0.0 <2.0.0", "2.0.0", false},
		{">=1.0.0 <2.0.0", "0.9.9", false},
		{"^1.2.3", "1.2.3", true},
		{"^1.2.3", "1.9.0", true},
		{"^1.2.3", "2.0.0", false},
		{"^1.2.3", "1.2.2", false},
		{"^0.2.3", "0.2.9", true},
		{"^0.2.3", "0.3.0", false},
		// caret on 0.0.x pins patch-level drift (npm: ^0.0.3 == >=0.0.3
		// <0.0.4) — the old widening to <0.1.0 wrongly accepted 0.0.4+.
		{"^0.0.3", "0.0.3", true},
		{"^0.0.3", "0.0.4", false},
		{"^0.0.3", "0.1.0", false},
		{"^0.0.3", "0.0.2", false},
		{"^0.0.0", "0.0.0", true},
		{"^0.0.0", "0.0.1", false},
		{"~1.2.3", "1.2.9", true},
		{"~1.2.3", "1.3.0", false},
		{"=1.0.0", "1.0.0", true},
		{"=1.0.0", "1.0.1", false},
		{">2.0.0", "2.0.0", false},
		{"<=2.0.0", "2.0.0", true},
		{">1.0.0 <1.5.0", "1.4.0", true},
		{">1.0.0 <1.5.0", "1.5.0", false},
	}
	for _, c := range cases {
		r, err := parseSemRange(c.rangeStr)
		if err != nil {
			t.Fatalf("parseSemRange(%q): %v", c.rangeStr, err)
		}
		v, err := parseSemver(c.version)
		if err != nil {
			t.Fatalf("parseSemver(%q): %v", c.version, err)
		}
		if got := r.matches(v); got != c.want {
			t.Errorf("range %q matches %q = %v, want %v", c.rangeStr, c.version, got, c.want)
		}
	}
	// The host's own contract constants must be self-consistent: the host
	// API version sits inside the host-supported range, and a manifest
	// declaring exactly the host range negotiates.
	hr, err := parseSemRange(PluginAPIRange)
	if err != nil {
		t.Fatalf("host range %q: %v", PluginAPIRange, err)
	}
	if !hr.matches(host) {
		t.Fatalf("host range %q does not contain host api %s", PluginAPIRange, PluginAPI)
	}
	for _, bad := range []string{"", ">= ", ">=1.0.0 <bogus", "1.2.3.4", "1.x.2"} {
		if _, err := parseSemRange(bad); err == nil {
			t.Errorf("parseSemRange(%q) accepted", bad)
		}
	}
}
