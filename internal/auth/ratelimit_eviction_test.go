// ratelimit_eviction_test.go — the B4-20 battery (fable Block 4 round
// 2, THE must): the login limiter's ACCOUNT keyspace could be PINNED by
// one unauthenticated address because Blocked() allocated a bucket for
// every unseen login name — 64K junk logins pinned the map to its cap,
// the fail-open limiter stopped tracking new accounts, and a /48
// attacker (65,536 /64s, each with its own fresh IP bucket) escaped the
// per-account bound entirely. Fable's probe: after the pin, 40 wrong
// guesses against a fresh victim were ALL evaluated. The
// FABLE-DECIDED fix, pinned here law by law:
//
//  1. Blocked NEVER allocates — an unseen key reads as not-blocked
//     and leaves no trace (a bucket exists only after a spend).
//  2. Eviction is by FULLNESS, not idleness alone: a bucket that is
//     full after refill is indistinguishable from a fresh one, so
//     deleting it loses nothing. The periodic idle sweep AND an
//     at-cap pass (at most one per second) both delete full buckets.
//  3. Only when the map is STILL at the cap after that pass does the
//     fail-open keyspace fail open — keeping a cap that survives
//     eviction now needs 64K accounts each failing an EVALUATED
//     (bcrypt-paid) attempt every six seconds.
//
// Written FIRST and red against the allocating Blocked (fix-b4-20).
package auth

import (
	"fmt"
	"testing"
	"time"
)

// TestBlockedCheckAllocatesNothing — law 1: 100,000 Blocked checks on
// unseen keys leave the map EMPTY, in BOTH limiter shapes. Pre-fix:
// every call allocated a bucket (the fail-open shape pinned the map to
// ipMaxKeys; the pooled shape additionally grew the shared overflow).
func TestBlockedCheckAllocatesNothing(t *testing.T) {
	for name, l := range map[string]*IPRateLimiter{
		"fail-open (the login ACCOUNT keyspace)": NewIPRateLimiterFailOpen(600),
		"pooled (the per-IP keyspace)":           NewIPRateLimiter(600),
	} {
		t.Run(name, func(t *testing.T) {
			base := time.Date(2025, 6, 5, 14, 0, 0, 0, time.UTC)
			for i := 0; i < 100000; i++ {
				if blocked, _ := l.Blocked(fmt.Sprintf("junk-%d", i), base.Add(time.Duration(i)*time.Millisecond)); blocked {
					t.Fatalf("Blocked(junk-%d) reported an UNSEEN key blocked — unseen keys read as not-blocked", i)
				}
			}
			l.mu.Lock()
			n := len(l.buckets)
			l.mu.Unlock()
			if n != 0 {
				t.Fatalf("100,000 Blocked checks left %d buckets in the map, want 0 — a blocked source must not pin the map", n)
			}
		})
	}
}

// TestFullBucketsAreEvictedBeforeFailOpen — laws 2+3: fill the
// fail-open keyspace to its cap with spent buckets, advance the clock
// past a full refill, and a NEW key is TRACKED again — its 11th spend
// refuses. Pre-fix: the map stayed pinned and every new key failed
// open forever (fable's probe: the victim's account bound was off).
func TestFullBucketsAreEvictedBeforeFailOpen(t *testing.T) {
	l := NewIPRateLimiterFailOpen(10) // the login plane's 10/min
	base := time.Date(2025, 6, 5, 14, 0, 0, 0, time.UTC)
	for i := 0; i < ipMaxKeys; i++ {
		if ok, _ := l.Allow(fmt.Sprintf("fill-%d", i), base); !ok {
			t.Fatalf("fill key %d refused — a fresh key under the cap gets its own full bucket", i)
		}
	}
	l.mu.Lock()
	if n := len(l.buckets); n != ipMaxKeys {
		t.Fatalf("fill phase left %d buckets, want the cap (%d) — the pin must be real for the eviction to bite", n, ipMaxKeys)
	}
	l.mu.Unlock()
	// Past a full refill every spent bucket is full again — worthless.
	// A new key arriving now must be TRACKED: the at-cap fullness pass
	// evicts, the fresh key gets its own bucket, and its 11th spend is
	// refused — fail-open happens only at a cap that SURVIVES eviction.
	now := base.Add(2 * time.Minute)
	for i := 0; i < 10; i++ {
		if ok, _ := l.Allow("fresh-victim", now.Add(time.Duration(i)*time.Millisecond)); !ok {
			t.Fatalf("fresh-victim spend %d refused — after the fullness pass a new key is tracked and starts with a full bucket", i+1)
		}
	}
	if ok, wait := l.Allow("fresh-victim", now.Add(10*time.Millisecond)); ok || wait <= 0 {
		t.Fatalf("fresh-victim 11th spend = (ok=%v, wait=%v), want refused with a Retry-After — the keyspace must track new keys again after eviction", ok, wait)
	}
	l.mu.Lock()
	n := len(l.buckets)
	l.mu.Unlock()
	if n != 1 { // fresh-victim alone: the 65,536 fill buckets were full → evicted
		t.Fatalf("map holds %d buckets after the eviction pass, want 1 (the tracked new key) — full buckets must be gone", n)
	}
}

// TestFullBucketsAreEvictedByTheIdleSweep — law 2's sweep half: the
// once-a-minute pass deletes FULL buckets even when they are far from
// the 10-minute idle age — a full bucket is worthless state no matter
// how recently it was spent. Pre-fix the sweep keyed on idleness alone
// and full junk buckets lived out their ten minutes.
func TestFullBucketsAreEvictedByTheIdleSweep(t *testing.T) {
	l := NewIPRateLimiter(600)
	base := time.Date(2025, 6, 5, 14, 0, 0, 0, time.UTC)
	l.Allow("a", base) // own bucket, one token spent (599)
	l.Allow("b", base) // same
	// 70s later both long since refilled to full; the next Allow crosses
	// the one-minute sweep gate and the sweep deletes them — full, not
	// idle (they are 70s old, not 10 minutes).
	if ok, _ := l.Allow("c", base.Add(70*time.Second)); !ok {
		t.Fatal("the sweep-path Allow itself was refused")
	}
	l.mu.Lock()
	n := len(l.buckets)
	l.mu.Unlock()
	if n != 1 {
		t.Fatalf("after the sweep the map holds %d buckets, want 1 (the fresh key's) — the sweep must evict FULL buckets, not just idle ones", n)
	}
}
