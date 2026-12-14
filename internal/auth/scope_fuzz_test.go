// scope_fuzz_test.go — FuzzParseScope / FuzzParseScopeSet (openspec
// add-security-gates task 5.1): the scope grammar is an AUTHORITY
// boundary (a malformed scope that parses wider than intended is a
// privilege escalation; a panic in the parser is a DoS on every
// token-minting surface). The fuzz laws:
//
//   - ParseScope never panics, on any input;
//   - every ACCEPTED scope round-trips: Resource+":"+Action (already
//     normalized by the parser) re-parses to the same scope;
//   - every accepted scope obeys the grammar invariant — resource and
//     action are [a-z0-9_-]{1,48} or "*" (so an accepted scope can
//     never smuggle whitespace, colons, or separator tricks that a
//     later string-join might re-split differently);
//   - ParseScopeSet never panics, rejects empty lists, and every
//     accepted set re-parses member-wise (Strings() is the wire form).
//
// Run focused: just testf FuzzParseScope ./internal/auth -fuzz FuzzParseScope
// (time-boxed per design D5's _sec-fuzz contract; seeds carry the
// attack shapes from the scope table and the ref-grammar corpus).
package auth

import (
	"strings"
	"testing"
)

func FuzzParseScope(f *testing.F) {
	seeds := []string{
		// the real grammar
		"results:write", "testruns:read", "*", "read:*", "projects:write",
		"org-settings:read", "virtual-projects:read",
		// normalization shapes
		"  Results:Write  ", "READ:*", "A_B-C:D_E-F",
		// rejection shapes worth pinning as seeds
		":", "a:", ":b", "a::b", "a b:c", "a:b c", "javascript:alert",
		"-a:b", "a:-b", "*:read", "read:read", "*", strings.Repeat("a", 49) + ":b",
		"a:" + strings.Repeat("b", 49), "a%3Ab", "a:b,c", "a:b\\c", "表格:范围",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		sc, err := ParseScope(raw)
		if err != nil {
			return // rejected: fine, as long as we did not panic
		}
		// Accepted: the grammar invariant holds part-wise.
		if !validScopePart(sc.Resource) || !validScopePart(sc.Action) {
			t.Fatalf("ParseScope(%q) accepted out-of-grammar scope %+v", raw, sc)
		}
		// Round-trip: the normalized form re-parses to the same scope.
		wire := sc.Resource + ":" + sc.Action
		again, err := ParseScope(wire)
		if err != nil {
			t.Fatalf("accepted scope %q does not round-trip: %v", wire, err)
		}
		if again != sc {
			t.Fatalf("round-trip drifted: %q -> %+v -> %+v", raw, sc, again)
		}
	})
}

func FuzzParseScopeSet(f *testing.F) {
	f.Add("", "", "")
	f.Add("*", "", "")
	f.Add("results:write", "results:write", "") // dedup shape
	f.Add("results:write", "testruns:read", "read:*")
	f.Add("read:*", "", "")
	f.Add("good:one", "bad one", "")
	f.Add("*", "", "bad:two:three")
	f.Fuzz(func(t *testing.T, one, two, three string) {
		list := []string{one, two, three}
		set, err := ParseScopeSet(list)
		if err != nil {
			return
		}
		if len(set) == 0 {
			t.Fatalf("ParseScopeSet(%q) accepted an empty set", list)
		}
		// The wire form re-parses to the same set (stable order).
		wire := set.Strings()
		again, err := ParseScopeSet(wire)
		if err != nil {
			t.Fatalf("accepted set %q does not round-trip: %v", wire, err)
		}
		if len(again) != len(set) {
			t.Fatalf("round-trip changed set size: %d -> %d (%q)", len(set), len(again), wire)
		}
		for i := range set {
			if set[i] != again[i] {
				t.Fatalf("round-trip drifted at %d: %+v vs %+v (%q)", i, set[i], again[i], wire)
			}
		}
	})
}
