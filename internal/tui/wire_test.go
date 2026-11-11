package tui

import "testing"

// TestShortRunID pins the run short-id law's Go twin (DESIGN.md,
// add-run-identity-labels — the web's runIdentity.ts shortRunId owns
// the same format): RUN- + the LAST 7 chars of the ULID body,
// uppercase. The leading body chars are a shared timestamp — the
// entropy suffix is what distinguishes concurrent runs, so the short
// form keeps it.
func TestShortRunID(t *testing.T) {
	for _, c := range []struct{ id, want string }{
		// The DESIGN.md law's own example.
		{"run_01M6VZA2NM02VB4BP69STV7QT7", "RUN-STV7QT7"},
		// Two same-millisecond ids differ in the tail the short form keeps.
		{"run_01M6VZA2NM02VB4BP69STV7AAA", "RUN-STV7AAA"},
		{"run_01M6VZA2NM02VB4BP69STV7ZZZ", "RUN-STV7ZZZ"},
		// Lowercase server spellings fold up like the web helper.
		{"run_01m6vza2nm02vb4bp69stv7qt7", "RUN-STV7QT7"},
		// Non-run ids and malformed bodies pass through unchanged.
		{"", ""},
		{"res_01M6VZA2NM02VB4BP69STV7QT7", "res_01M6VZA2NM02VB4BP69STV7QT7"},
		{"run_short", "run_short"},
		{"l1", "l1"},
	} {
		if got := shortRunID(c.id); got != c.want {
			t.Errorf("shortRunID(%q) = %q, want %q", c.id, got, c.want)
		}
	}
}

// TestVerdictWord: only no-results differs between wire value and
// display word (fix-honest-verdicts, audit C1 — the hyphenated wire
// value reads "no results" on every surface, the same word as the
// web's StatusLabel).
func TestVerdictWord(t *testing.T) {
	for _, c := range []struct{ wire, want string }{
		{"failed", "failed"},
		{"unstable", "unstable"},
		{"passed", "passed"},
		{"no-results", "no results"},
		{"", ""},
	} {
		if got := verdictWord(c.wire); got != c.want {
			t.Errorf("verdictWord(%q) = %q, want %q", c.wire, got, c.want)
		}
	}
}
