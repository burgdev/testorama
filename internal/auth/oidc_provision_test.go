package auth

// oidc_provision_test.go — the provisioning policy's pins (openspec
// add-oidc-jit-provisioning, design §10): the map's parse and its
// error table, P8 (first match and glob), P9 (the claim's shapes), P24's
// policy half (absent is not empty), the required-claim gate's reading,
// P2's unit half (the login handle) and D7 (the display name's cut).

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func mustParseMap(t *testing.T, raw string) OIDCRoleMap {
	t.Helper()
	m, err := ParseOIDCRoleMap(raw)
	if err != nil {
		t.Fatalf("ParseOIDCRoleMap(%q): %v", raw, err)
	}
	return m
}

// TestOIDCRoleMapParse: the written order is kept; every malformed shape
// is an error naming the entry (design §2).
func TestOIDCRoleMapParse(t *testing.T) {
	m := mustParseMap(t, " platform-admin = owner , team-*-admin=maintainer,team-*-dev=developer ")
	if got := strings.Join(m.Patterns(), "|"); got != "platform-admin|team-*-admin|team-*-dev" {
		t.Fatalf("patterns = %q (the written order is the law)", got)
	}
	if m[0].Role != OrgOwner || m[1].Role != OrgMaintainer || m[2].Role != OrgDeveloper {
		t.Fatalf("roles = %q %q %q", m[0].Role, m[1].Role, m[2].Role)
	}
	if empty := mustParseMap(t, ""); len(empty) != 0 {
		t.Fatal("an empty map is off (no rules)")
	}
	for _, tc := range []struct{ raw, want string }{
		{"platform-admin,team-dev=developer", `entry 1 "platform-admin" has no "="`},
		{"team-dev=superuser", `entry 1 "team-dev=superuser": unknown org role "superuser"`},
		{"a=viewer,,b=viewer", "entry 2 is empty"},
		{"a=viewer,b=viewer,", "entry 3 is empty (a trailing comma is an empty entry)"},
		{"team-*=viewer,team-*=developer", `the pattern "team-*" is written twice`},
		{"a=viewer,b=Viewer", `unknown org role "Viewer"`}, // case-sensitive vocabulary
		{"=viewer", "the pattern must be 1-256 characters"},
		{strings.Repeat("x", 257) + "=viewer", "the pattern must be 1-256 characters"},
		{"a\x01b=viewer", "control characters"},
	} {
		_, err := ParseOIDCRoleMap(tc.raw)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("ParseOIDCRoleMap(%q) = %v, want an error carrying %q", tc.raw, err, tc.want)
		}
	}
}

// TestOIDCRoleMapMatch is P8: first match wins (the ENTRY order, not the
// value order), `*` spans `/`, `?` is one character, the match is
// case-sensitive and anchored, no match is no match (M8a last match
// wins, M8b `*` stopping at `/`, M8c case folding, M8d are read here).
func TestOIDCRoleMapMatch(t *testing.T) {
	m := mustParseMap(t, "platform-admin=owner,team-*-admin=maintainer,team-*-dev=developer")
	match := func(values ...string) (role, pattern, matched string) {
		t.Helper()
		role, pattern, matched, ok := m.Match(values)
		if !ok {
			return "", "", ""
		}
		return role, pattern, matched
	}
	if role, _, matched := match("team-a-dev", "platform-admin"); role != OrgOwner || matched != "platform-admin" {
		t.Fatalf("[team-a-dev, platform-admin] = %q via %q, want owner (the entry platform-admin is written first)", role, matched)
	}
	if role, pattern, _ := match("team-b-dev", "team-b-admin"); role != OrgMaintainer || pattern != "team-*-admin" {
		t.Fatalf("[team-b-dev, team-b-admin] = %q via %q, want maintainer (entry 2 before entry 3)", role, pattern)
	}
	if role, _, _ := match("contractors"); role != "" {
		t.Fatalf("[contractors] matched %q, want no match (the caller's default role)", role)
	}
	if role, _, _ := match("Platform-Admin"); role != "" {
		t.Fatalf("[Platform-Admin] matched %q, want no match (case-sensitive)", role)
	}
	if role, _, _ := match("team-a/x-dev"); role != OrgDeveloper {
		t.Fatalf("[team-a/x-dev] = %q, want developer (`*` spans `/`)", role)
	}
	if role, _, _ := match("xteam-a-devx"); role != "" {
		t.Fatalf("[xteam-a-devx] = %q, want no match (anchored)", role)
	}
	one := mustParseMap(t, "team-?-dev=developer")
	if r, _, _, ok := one.Match([]string{"team-a-dev"}); !ok || r != OrgDeveloper {
		t.Fatalf("`?` = %q (%v), want developer (one character)", r, ok)
	}
	if r, _, _, ok := one.Match([]string{"team-ab-dev"}); ok {
		t.Fatalf("`?` matched two characters: %q", r)
	}
	if r, _, _, ok := m.Match(nil); ok {
		t.Fatalf("an empty list matched %q", r)
	}
}

// TestOIDCClaimShapes is P9: an array of strings, one string split on
// whitespace and commas, non-string members skipped, any other shape the
// empty list, nil nil (M9: a shape the reader cannot read never fails a
// sign-in — it reads as empty).
func TestOIDCClaimShapes(t *testing.T) {
	eq := func(a, b []string) bool { return slices.Equal(a, b) }
	if !eq(ClaimStrings([]any{"a", "b"}), []string{"a", "b"}) {
		t.Fatalf("array of strings = %v", ClaimStrings([]any{"a", "b"}))
	}
	if !eq(ClaimStrings([]string{"a"}), []string{"a"}) {
		t.Fatal("[]string shape")
	}
	if !eq(ClaimStrings("a b,c\td"), []string{"a", "b", "c", "d"}) {
		t.Fatalf("one string = %v, want split on whitespace and commas", ClaimStrings("a b,c\td"))
	}
	if !eq(ClaimStrings([]any{"a", 1, nil, true, "b"}), []string{"a", "b"}) {
		t.Fatalf("non-string members = %v, want skipped", ClaimStrings([]any{"a", 1, nil, true, "b"}))
	}
	for _, raw := range []any{nil, map[string]any{"a": "b"}, 42, true, []any{1, 2}} {
		if got := ClaimStrings(raw); len(got) != 0 {
			t.Fatalf("ClaimStrings(%v) = %v, want the empty list", raw, got)
		}
	}
	if ClaimPresent(nil) {
		t.Fatal("nil is absent")
	}
	if !ClaimPresent([]any{}) || !ClaimPresent("") || !ClaimPresent(map[string]any{}) {
		t.Fatal("an explicit empty list, a blank string and an object are PRESENT")
	}
}

// TestOIDCProvisioningDerive is P24's policy half: ABSENT IS NOT EMPTY —
// a missing claim derives nothing (nil; no role changes), an explicitly
// empty reading derives the default role, any other present shape reads
// as empty, a match derives the entry's role with its pattern (M24:
// absent read as empty is the D1 dip).
func TestOIDCProvisioningDerive(t *testing.T) {
	p := OIDCProvisioning{RolesClaim: "groups", DefaultRole: OrgViewer, Roles: mustParseMap(t, "team-*-dev=developer")}
	if !p.SyncOn() {
		t.Fatal("the map and its claim turn the sync on")
	}
	if d := p.Derive(map[string]any{}); d != nil {
		t.Fatalf("a MISSING claim derived %+v, want nil (no role changes)", d)
	}
	if d := p.Derive(map[string]any{"groups": nil}); d != nil {
		t.Fatalf("a null claim derived %+v, want nil", d)
	}
	for _, raw := range []any{[]any{}, "", "  ", map[string]any{"x": 1}, 7} {
		d := p.Derive(map[string]any{"groups": raw})
		if d == nil || d.Role != OrgViewer || d.Via != "default" {
			t.Fatalf("an empty reading %v derived %+v, want the default role via default", raw, d)
		}
	}
	d := p.Derive(map[string]any{"groups": []any{"team-a-dev"}})
	if d == nil || d.Role != OrgDeveloper || d.Via != "map:team-*-dev" || d.Matched != "team-a-dev" {
		t.Fatalf("a match derived %+v", d)
	}
	if d := p.Derive(map[string]any{"groups": []any{"contractors"}}); d == nil || d.Role != OrgViewer {
		t.Fatalf("no match derived %+v, want the default role", d)
	}
	// The map is the switch: the claim alone never re-roles.
	off := OIDCProvisioning{RolesClaim: "groups", DefaultRole: OrgViewer}
	if off.SyncOn() {
		t.Fatal("a map that is unset is off")
	}
	if (OIDCProvisioning{}).EffectiveDefaultRole() != OrgViewer {
		t.Fatal("an unset default role reads viewer")
	}
	// BuildOIDCProvisioning: the six keys, and a malformed map's error.
	pol, err := BuildOIDCProvisioning(true, "groups", "team-*-dev=developer", "", "testorama-users", true)
	if err != nil || !pol.AutoCreate || !pol.SyncOn() || pol.DefaultRole != "" || pol.EffectiveDefaultRole() != OrgViewer ||
		pol.RequireClaim != "testorama-users" || !pol.TakeoverExisting {
		t.Fatalf("BuildOIDCProvisioning = %+v, %v", pol, err)
	}
	if _, err := BuildOIDCProvisioning(true, "groups", "team-dev=superuser", "", "", false); err == nil || !strings.Contains(err.Error(), "superuser") {
		t.Fatalf("a malformed map must fail the build naming the entry: %v", err)
	}
}

// TestOIDCProvisioningAdmits: the required-claim gate reads the same
// list — a MISSING claim refuses (the value is not in it), a present
// value admits, no requirement admits everyone.
func TestOIDCProvisioningAdmits(t *testing.T) {
	p := OIDCProvisioning{RolesClaim: "groups"}
	if !p.Admits(map[string]any{}) {
		t.Fatal("no requirement admits everyone")
	}
	p.RequireClaim = "testorama-users"
	if p.Admits(map[string]any{}) || p.Admits(map[string]any{"groups": nil}) {
		t.Fatal("a MISSING claim must refuse under a required claim")
	}
	if p.Admits(map[string]any{"groups": []any{"team-a-dev"}}) || p.Admits(map[string]any{"groups": "Testorama-Users"}) {
		t.Fatal("a list without the exact value must refuse")
	}
	if !p.Admits(map[string]any{"groups": []any{"team-a-dev", "testorama-users"}}) || !p.Admits(map[string]any{"groups": "x testorama-users"}) {
		t.Fatal("a list carrying the exact value admits")
	}
}

// TestOIDCLoginHandle is P2's unit half: preferred_username lowercased
// when it is a handle; the email's local part under the same rule when
// it is not (Zitadel's is often email-shaped); "" when neither is.
func TestOIDCLoginHandle(t *testing.T) {
	for in, want := range map[string]string{
		"Alice.Zhang|alice@example.com":                     "alice.zhang",
		"alice.zhang@corp.example|alice.zhang@corp.example": "alice.zhang",
		"|bob@corp.example":                                 "bob",
		"a|a@corp.example":                                  "",      // the local part too is not a handle (3-64 characters)
		"ab|abc@corp.example":                               "abc",   // the local part rescues a too-short preferred_username
		"al+ice@corp.example|al+ice@corp.example":           "",      // a plus-addressed local part is not a handle
		"-alice|alice@corp.example":                         "alice", // a leading hyphen falls back to the local part
	} {
		parts := strings.SplitN(in, "|", 2)
		if got := OIDCLoginHandle(parts[0], parts[1]); got != want {
			t.Fatalf("OIDCLoginHandle(%q, %q) = %q, want %q", parts[0], parts[1], got, want)
		}
	}
}

// TestOIDCDisplayName is D7: the name is trimmed and cut at 128 RUNES (a
// CJK name is not cut at 42 characters); blank falls back to the login.
func TestOIDCDisplayName(t *testing.T) {
	if got := OIDCDisplayName("  Alice Zhang  ", "alice"); got != "Alice Zhang" {
		t.Fatalf("trimmed name = %q", got)
	}
	long := strings.Repeat("n", OIDCDisplayNameMaxRunes+50)
	if got := OIDCDisplayName(long, "alice"); utf8.RuneCountInString(got) != OIDCDisplayNameMaxRunes {
		t.Fatalf("a long name cut at %d runes, got %d", OIDCDisplayNameMaxRunes, utf8.RuneCountInString(got))
	}
	cjk := strings.Repeat("名", OIDCDisplayNameMaxRunes) // 3 bytes each: 384 bytes, 128 runes
	if got := OIDCDisplayName(cjk, "alice"); got != cjk {
		t.Fatalf("a 128-rune CJK name must not be cut (the count is runes, not bytes): %d runes kept", utf8.RuneCountInString(got))
	}
	if got := OIDCDisplayName(strings.Repeat("名", OIDCDisplayNameMaxRunes+1), "alice"); utf8.RuneCountInString(got) != OIDCDisplayNameMaxRunes {
		t.Fatal("129 CJK runes cut to 128")
	}
	for _, blank := range []string{"", "   "} {
		if got := OIDCDisplayName(blank, "alice"); got != "alice" {
			t.Fatalf("blank name %q → %q, want the login", blank, got)
		}
	}
}
