package ids

import (
	"strings"
	"testing"
	"time"
)

// TestEventSequencerMonotonicWithinSequence pins the FIX-review contract:
// ids minted by one transaction's sequencer are strictly increasing in mint
// order (the same-millisecond random-suffix coin flip is gone), keep the
// 32-hex-char event-id format, and stay distinct across transactions.
func TestEventSequencerMonotonicWithinSequence(t *testing.T) {
	s := NewEventSequencer()
	prev := ""
	for i := 0; i < 20_000; i++ { // spans several ms on any machine
		id := s.Next()
		if len(id) != 32 || strings.Trim(id, "0123456789abcdef") != "" {
			t.Fatalf("id %q is not 32 lowercase hex chars", id)
		}
		if prev != "" && id <= prev {
			t.Fatalf("id %d = %q not > previous %q (mint order broken)", i, id, prev)
		}
		prev = id
	}

	// Distinct sequencers (transactions) minting in the same millisecond
	// stay collision-free via their nonces.
	a, b := NewEventSequencer(), NewEventSequencer()
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		for _, s := range []*EventSequencer{a, b} {
			id := s.Next()
			if seen[id] {
				t.Fatalf("cross-sequencer collision on %q", id)
			}
			seen[id] = true
		}
	}
}

// TestEventSequencerFormatMatchesNewEvent checks the lexical family: both
// formats carry the ms prefix in the top bits, so ids from either minter
// interleave by time.
func TestEventSequencerFormatMatchesNewEvent(t *testing.T) {
	s := NewEventSequencer()
	seqID := s.Next()
	rndID := NewEvent()
	// Same 12-hex-char (48-bit) ms prefix window: tolerate one ms of skew.
	seqMS := seqID[:12]
	rndMS := rndID[:12]
	if seqMS != rndMS {
		d := time.Now()
		_ = d
		// Re-mint both; a boundary crossing between the two mints explains a
		// one-off mismatch, two in a row does not.
		seqMS2, rndMS2 := s.Next()[:12], NewEvent()[:12]
		if seqMS2 != rndMS2 {
			t.Fatalf("ms prefixes keep diverging: %q vs %q (then %q vs %q)", seqMS, rndMS, seqMS2, rndMS2)
		}
	}
}
