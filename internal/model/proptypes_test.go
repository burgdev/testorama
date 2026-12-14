// Typed-dimension inference tests: the scalar heuristics (including the
// adversarial ULID-not-commit and short-hash-is-commit rulings), the
// semver preset, named-group derivation, and enum suggestion bounds.
package model

import (
	"testing"
)

func TestInferScalars(t *testing.T) {
	cases := []struct {
		v string
		w PropType
	}{
		{"42", PropTypeInt},
		{"-7", PropTypeInt},
		{"9223372036854775807", PropTypeInt},
		{"9223372036854775808", PropTypeCommit}, // beyond int64 + all-hex → hash shape, never a float
		{"3.14", PropTypeFloat},
		{"-0.5e-3", PropTypeFloat},
		{"1e5", PropTypeFloat},
		{"1.5e10", PropTypeFloat},
		{"-1.5E-10", PropTypeFloat},
		{"0.25", PropTypeFloat},
		// Inference poisoning (review fix): NaN/Inf spellings, hex floats
		// and hex-shaped scientific tokens are NOT numbers.
		{"nan", PropTypeText},
		{"NaN", PropTypeText},
		{"inf", PropTypeText},
		{"-Inf", PropTypeText},
		{"Infinity", PropTypeText},
		{"0x1p4", PropTypeText},
		{"1e999", PropTypeText},    // ParseFloat ErrRange → not representable
		{"123e45", PropTypeCommit}, // all-hex 6-char hash shape beats scientific
		{"1234567890123456789012345678901234567890", PropTypeCommit}, // 40-digit numeric sha1
		{"1.2.3", PropTypeSemver},
		{"1.2.3-rc.4", PropTypeSemver},
		{"1.2.3+build.5", PropTypeSemver},
		{"v1.2.3", PropTypeSemver},
		{"0.0.0", PropTypeSemver},
		{"2026-11-08", PropTypeDate},
		{"2026-11-08T10:30:00Z", PropTypeDate},
		{"2026-11-08T10:30:00.123+02:00", PropTypeDate},
		{"1731050400", PropTypeDate},    // epoch s (10 digits)
		{"1731050400123", PropTypeDate}, // epoch ms (13 digits)
		{"abc1234", PropTypeCommit},     // short hash
		{"a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d4e5f6a7b8c9d0e1f2a3b4c5d4e5f6a7b8", PropTypeCommit}, // sha256 64
		{"e5", PropTypeText}, // too short for commit, not a number
		{"main", PropTypeText},
		{"2026-Q4", PropTypeText},
		{"", PropTypeText},
		{"   ", PropTypeText},
	}
	for _, c := range cases {
		if got := InferPropType(c.v); got != c.w {
			t.Errorf("InferPropType(%q) = %s, want %s", c.v, got, c.w)
		}
	}
}

// TestULIDNotCommit: a ULID body (26 chars, Crockford base32 — including
// all-digit bodies like the migration seeds) must NEVER classify as a
// commit. Exact-26 hex-shaped values are reserved for ULIDs.
func TestULIDNotCommit(t *testing.T) {
	for _, ulid := range []string{
		"01ARZ3NDEKTSV4RRFFQ69G5FAV", // canonical ULID (letters beyond hex)
		"00000000000000000000000001", // all-digit ULID body (digits are hex chars)
		"org0000000000000000000000001",
	} {
		if got := InferPropType(ulid); got == PropTypeCommit {
			t.Errorf("ULID-shaped value %q must not classify as commit", ulid)
		}
	}
}

// TestShortHashIsCommit: the short-hash forms (7 default, 6-64 legal).
func TestShortHashIsCommit(t *testing.T) {
	for _, c := range []string{"abc1234", "deadbeef", "0123456789ab", "ABCDEF"} {
		if got := InferPropType(c); got != PropTypeCommit {
			t.Errorf("hash %q = %s, want commit", c, got)
		}
	}
	// But a 6+ digit run is an INT first (digits are ints before they are hex).
	if got := InferPropType("123456"); got != PropTypeInt {
		t.Errorf("digits classify int before commit: %s", got)
	}
}

func TestParseDateValueMs(t *testing.T) {
	if ms, ok := ParseDateValueMs("1731050400"); !ok || ms != 1731050400_000 {
		t.Fatalf("epoch s: %d %v", ms, ok)
	}
	if ms, ok := ParseDateValueMs("1731050400123"); !ok || ms != 1731050400123 {
		t.Fatalf("epoch ms: %d %v", ms, ok)
	}
	if _, ok := ParseDateValueMs("12345"); ok {
		t.Fatal("5 digits are not an epoch form")
	}
	if ms, ok := ParseDateValueMs("2026-11-08"); !ok || ms%86400000 != 0 {
		t.Fatalf("date-only: %d %v", ms, ok)
	}
}

func TestInferSample(t *testing.T) {
	s := InferPropTypeSample("build.order", []string{"1", "2", "3"})
	if s.Inferred != PropTypeInt || s.ValuesMatching != 3 || s.Distinct != 3 {
		t.Fatalf("uniform ints: %+v", s)
	}
	// Mixed shapes collapse to text; ValuesMatching counts the FINAL
	// type only (one text value of two — the honest confidence).
	s = InferPropTypeSample("k", []string{"1", "abc"})
	if s.Inferred != PropTypeText || s.ValuesMatching != 1 {
		t.Fatalf("mixed must collapse to text with final-type matching: %+v", s)
	}
	// An all-text sample matches fully.
	s = InferPropTypeSample("k", []string{"main", "dev"})
	if s.Inferred != PropTypeText || s.ValuesMatching != 2 {
		t.Fatalf("all-text: %+v", s)
	}
	// Enum suggestion: <= 20 distinct.
	if !SuggestEnum(20) || SuggestEnum(21) {
		t.Fatal("enum suggestion bound is <= 20 distinct")
	}
}

func TestSemverPresetDerivation(t *testing.T) {
	re, groups, err := DerivedFieldRegex(SemverPresetPattern)
	if err != nil {
		t.Fatalf("preset must compile: %v", err)
	}
	if len(groups) != 5 { // major, minor, patch, prerelease, build
		t.Fatalf("preset groups: %+v", groups)
	}
	dvs := ExtractDerivedGroups(re, "version", "1.2.3-rc.4")
	byKey := map[string]DerivedValue{}
	for _, dv := range dvs {
		byKey[dv.Key] = dv
	}
	if byKey["version.major"].Value != "1" || !byKey["version.major"].NumOK || byKey["version.major"].Num != 1 {
		t.Fatalf("major: %+v", byKey["version.major"])
	}
	if byKey["version.minor"].Num != 2 || byKey["version.patch"].Num != 3 {
		t.Fatalf("minor/patch: %+v %+v", byKey["version.minor"], byKey["version.patch"])
	}
	if _, ok := byKey["version.build"]; ok {
		t.Fatal("non-participating build group must be absent")
	}
	if byKey["version.prerelease"].NumOK {
		t.Fatal("prerelease is text, never numeric")
	}
	// A non-matching value derives nothing.
	if dvs := ExtractDerivedGroups(re, "version", "main"); dvs != nil {
		t.Fatalf("non-match derived %+v", dvs)
	}
	// The user's major.minor example falls out free: type the groups int.
	if gt := InferDerivedGroupTypes([]DerivedValue{{Key: "version.major", Value: "1"}, {Key: "version.major", Value: "12"}}); gt != PropTypeInt {
		t.Fatalf("major group infers int, got %s", gt)
	}
}

func TestDerivedFieldRegexValidation(t *testing.T) {
	if _, _, err := DerivedFieldRegex(""); err != nil {
		t.Fatalf("empty regex is legal (no derivation): %v", err)
	}
	if _, _, err := DerivedFieldRegex(`^(\d+)$`); err == nil {
		t.Fatal("numbered groups must not derive fields")
	}
	if _, _, err := DerivedFieldRegex(`^(?P<a>\d+)(?P<b>\d+)(?P<c>\d+)(?P<d>\d+)(?P<e>\d+)(?P<f>\d+)(?P<g>\d+)(?P<h>\d+)(?P<i>\d+)(?P<j>\d+)(?P<k>\d+)(?P<l>\d+)(?P<m>\d+)(?P<n>\d+)(?P<o>\d+)(?P<p>\d+)(?P<q>\d+)$`); err == nil {
		t.Fatal("group-count bound must refuse 17 groups")
	}
	if _, _, err := DerivedFieldRegex(`(?P<bad name>\d+)`); err == nil {
		t.Fatal("invalid group name must be refused")
	}
	if _, _, err := DerivedFieldRegex(`(`); err == nil {
		t.Fatal("compile failure must be refused")
	}
}

func TestValidPropTypeVocabulary(t *testing.T) {
	for _, s := range []string{"text", "int", "float", "semver", "date", "enum", "commit"} {
		if !ValidPropType(s) {
			t.Fatalf("%q must be valid", s)
		}
	}
	for _, s := range []string{"", "number", "boolean", "sha"} {
		if ValidPropType(s) {
			t.Fatalf("%q must be invalid", s)
		}
	}
}
