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
// the hard cap and (b) never re-trigger the idle sweep more than once
// per minute (the old len>1024 gate made EVERY Allow an O(n) scan under
// the global mutex once the map was pinned by fresh entries).
//
// fix-b4-20 (fable round 2) added FULLNESS EVICTION to both laws'
// mechanism, so the flood is pinned in the two shapes that now exist:
//
//   - TIGHT window (no refill possible): full buckets cannot exist, the
//     at-cap pass frees nothing and fresh keys past the cap share the
//     ONE overflow budget (the original run-3 semantics — a flood that
//     outspends its own refill blocks ITSELF).
//   - LONG window (refill outpaces the flood): full buckets are
//     recycled, the map never exceeds the cap, and every fresh address
//     keeps its own per-key budget (B4-20: the cap may bound retained
//     state, never per-key semantics — pinning it against eviction now
//     needs spends faster than the refill, ~64K evaluated attempts per
//     refill window).
func TestIPRateLimiterBoundedCardinality(t *testing.T) {
	l := NewIPRateLimiter(600)
	base := time.Date(2025, 6, 5, 14, 0, 0, 0, time.UTC)
	// TIGHT flood: cap + 5000 distinct addresses, 1µs apart (70ms total
	// — a 600/min bucket refills one token in 100ms, so NO bucket can
	// refill to full inside the window; eviction has nothing to evict).
	floodOK := 0
	for i := 0; i < ipMaxKeys+5000; i++ {
		ip := fmt.Sprintf("2001:db8::%x", i)
		if ok, _ := l.Allow(ip, base.Add(time.Duration(i)*time.Microsecond)); ok {
			floodOK++
		}
	}
	// Past the cap the flood shares ONE overflow budget: the cap got
	// its own full buckets, then ~600 more from the pooled budget
	// (initial + continuous refill over the ~5ms pooled tail).
	if floodOK > ipMaxKeys+1400 || floodOK < ipMaxKeys {
		t.Fatalf("flood allowed %d, want ~cap + one shared (refilled) overflow budget, not per-key buckets", floodOK)
	}
	l.mu.Lock()
	n := len(l.buckets)
	l.mu.Unlock()
	if n > ipMaxKeys+1 { // +1: the shared overflow bucket
		t.Fatalf("bucket map = %d, want <= cap+1 (%d): the flood must not grow unbounded state", n, ipMaxKeys+1)
	}
	// The overflow path is SHARED: 15ms after the flood (inside the
	// at-cap pass's one-second gate — no eviction can run), the next
	// burst of fresh addresses draws the drained pooled budget, not one
	// each. This is the run-3 self-blocking law: an address flood that
	// outspends its refill blocks itself.
	burstOK := 0
	for i := 0; i < 700; i++ {
		if ok, _ := l.Allow(fmt.Sprintf("2001:db8:ffff::%x", i), base.Add(80*time.Millisecond)); ok {
			burstOK++
		}
	}
	if burstOK > 600 {
		t.Fatalf("overflow burst allowed %d, want <= perMin (one shared bucket)", burstOK)
	}
	// LONG flood (fresh limiter): cap + 5000 addresses 1ms apart (70s —
	// a 600/min bucket refills to full 700 times over). The sweep at
	// t≈60s and the at-cap pass recycle the full buckets; the map stays
	// under the cap and EVERY fresh address got its own per-key budget
	// (B4-20: eviction recycles, it never pools a refillable map).
	l3 := NewIPRateLimiter(600)
	floodOK = 0
	for i := 0; i < ipMaxKeys+5000; i++ {
		if ok, _ := l3.Allow(fmt.Sprintf("2001:db8:1::%x", i), base.Add(time.Duration(i)*time.Millisecond)); ok {
			floodOK++
		}
	}
	if floodOK != ipMaxKeys+5000 {
		t.Fatalf("long flood allowed %d of %d, want ALL — full buckets must be recycled so per-key budgets survive a refillable cap", floodOK, ipMaxKeys+5000)
	}
	l3.mu.Lock()
	n3 := len(l3.buckets)
	l3.mu.Unlock()
	if n3 > ipMaxKeys+1 {
		t.Fatalf("long-flood bucket map = %d, want <= cap+1 (%d): recycling must bound retained state", n3, ipMaxKeys+1)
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
	if !l2.lastSweep.Equal(swept) {
		t.Fatal("sweep re-ran inside the one-minute window - per-request O(n) cost is back")
	}
	l2.mu.Unlock()
	// ...and one minute later it does run (full and idle entries drop).
	_, _ = l2.Allow("10.9.9.9", base.Add(11*time.Minute))
	l2.mu.Lock()
	if l2.lastSweep.Equal(swept) || len(l2.buckets) == 0 {
		t.Fatalf("sweep did not run after the window: lastSweep moved=%v buckets=%d", !l2.lastSweep.Equal(swept), len(l2.buckets))
	}
	l2.mu.Unlock()
}
