package auth

import (
	"fmt"
	"testing"
	"time"
)

func TestRateLimiterBuckets(t *testing.T) {
	l := NewRateLimiter(2, 3) // tiny caps for the test
	now := time.Now()
	// write bucket: capacity 2
	for i := 0; i < 2; i++ {
		if ok, _ := l.Allow("k1", true, now); !ok {
			t.Fatalf("write %d denied with capacity left", i)
		}
	}
	ok, wait := l.Allow("k1", true, now)
	if ok || wait <= 0 {
		t.Fatalf("write over cap allowed (ok=%v wait=%v)", ok, wait)
	}
	// read bucket is independent
	if ok, _ := l.Allow("k1", false, now); !ok {
		t.Fatal("read bucket exhausted by writes")
	}
	// keys are independent
	if ok, _ := l.Allow("k2", true, now); !ok {
		t.Fatal("other key throttled")
	}
	// refill: after a full window the bucket recovers
	ok, _ = l.Allow("k1", true, now.Add(time.Minute))
	if !ok {
		t.Fatal("bucket did not refill after a minute")
	}
}

func TestRateLimiterRefillPartial(t *testing.T) {
	l := NewRateLimiter(60, 60) // 1 token/sec refill
	now := time.Now()
	for i := 0; i < 60; i++ {
		l.Allow("k", true, now)
	}
	if ok, _ := l.Allow("k", true, now); ok {
		t.Fatal("cap exceeded")
	}
	// 30s later: ~30 tokens refilled
	if ok, _ := l.Allow("k", true, now.Add(30*time.Second)); !ok {
		t.Fatal("partial refill did not unlock")
	}
}

func TestRateLimiterDisabled(t *testing.T) {
	l := NewRateLimiter(0, 0)
	now := time.Now()
	for i := 0; i < 1000; i++ {
		if ok, _ := l.Allow("k", i%2 == 0, now); !ok {
			t.Fatal("disabled limiter denied")
		}
	}
}

// TestIPRateLimiterBoundedCardinality is the run-3 regression
// (auth-ipratelimiter-unbounded-bucket-cardinality-full-sweep): a flood
// of distinct client addresses must (a) NEVER grow the bucket map past
// the hard cap - fresh keys at the cap share the overflow bucket, and
// (b) never re-trigger the idle sweep more than once per minute (the
// old len>1024 gate made EVERY Allow an O(n) scan under the global
// mutex once the map was pinned by fresh entries).
func TestIPRateLimiterBoundedCardinality(t *testing.T) {
	l := NewIPRateLimiter(600)
	base := time.Date(2025, 6, 5, 14, 0, 0, 0, time.UTC)
	// Flood: cap + 5000 distinct addresses, 1ms apart (the run-3 probe
	// shape - every entry fresh, so the old age-only sweep removed
	// nothing). Below the cap every fresh bucket starts full; past it the
	// flood shares ONE overflow budget (perMin allowances at most).
	floodOK := 0
	for i := 0; i < ipMaxKeys+5000; i++ {
		ip := fmt.Sprintf("2001:db8::%x", i)
		if ok, _ := l.Allow(ip, base.Add(time.Duration(i)*time.Millisecond)); ok {
			floodOK++
		}
	}
	// Not every fresh key got its own full bucket: past the cap the
	// flood shares one overflow budget (initial perMin + continuous
	// refill over the ~70s flood window ≈ 600+700; one-bucket-each would
	// be all ipMaxKeys+5000).
	if floodOK > ipMaxKeys+1400 || floodOK < ipMaxKeys {
		t.Fatalf("flood allowed %d, want ~cap + one shared (refilled) overflow budget, not per-key buckets", floodOK)
	}
	l.mu.Lock()
	n := len(l.buckets)
	l.mu.Unlock()
	if n > ipMaxKeys+1 { // +1: the shared overflow bucket
		t.Fatalf("bucket map = %d, want <= cap+1 (%d): the flood must not grow unbounded state", n, ipMaxKeys+1)
	}
	// The overflow path is SHARED: after the cap, the next burst of fresh
	// addresses draws one collective budget, not one each.
	burstOK := 0
	for i := 0; i < 700; i++ {
		if ok, _ := l.Allow(fmt.Sprintf("2001:db8:ffff::%x", i), base.Add(time.Minute)); ok {
			burstOK++
		}
	}
	if burstOK > 600 {
		t.Fatalf("overflow burst allowed %d, want <= perMin (one shared bucket)", burstOK)
	}
	// Per-request cost: within one minute window NO sweep runs - a pinned
	// map does not force O(n) per request (the sweep ran at most once, at
	// the first Allow past the window boundary).
	l2 := NewIPRateLimiter(600)
	for i := 0; i < 2000; i++ {
		_, _ = l2.Allow(fmt.Sprintf("10.0.%d.%d", i/256, i%256), base.Add(time.Duration(i)*time.Millisecond))
	}
	l2.mu.Lock()
	swept := l2.lastSweep
	l2.mu.Unlock()
	_, _ = l2.Allow("10.9.9.9", base.Add(30*time.Second))
	l2.mu.Lock()
	if l2.lastSweep != swept {
		t.Fatal("sweep re-ran inside the one-minute window - per-request O(n) cost is back")
	}
	l2.mu.Unlock()
	// ...and one minute later it does run (idle entries drop).
	_, _ = l2.Allow("10.9.9.9", base.Add(11*time.Minute))
	l2.mu.Lock()
	if l2.lastSweep == swept || len(l2.buckets) == 0 {
		t.Fatalf("sweep did not run after the window: lastSweep moved=%v buckets=%d", l2.lastSweep == swept, len(l2.buckets))
	}
	l2.mu.Unlock()
}
