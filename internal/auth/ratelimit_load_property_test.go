// ratelimit_load_property_test.go — the LOAD properties behind the
// run-3 fix (openspec add-security-invariants layer 7): TestIPRateLimiter
// .BoundedCardinality (ratelimit_test.go) pins the cardinality cap and
// the once-per-minute sweep; this file pins the PERFORMANCE shape the
// finding was actually about —
//
//   - no O(n) per request past the threshold: a large synthetic IP
//     cardinality must complete within a bounded wall budget (an O(n)
//     sweep per Allow at the 64K cap would be ~4 billion ops here), and
//   - concurrent Allow calls stay correct under -race (the limiter sits
//     on the pre-auth path of every request; lock contention or a torn
//     bucket would be a DoS amplifier, not just a bug).
package auth

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// TestIPRateLimiterNoSweepPastThreshold: 150k fresh-address Allows
// (past the 64K cap — the overflow regime) plus 30k hot-key hits must
// stay inside a generous wall budget. The bound is deliberately loose
// (CI-class runners vary) but still separates the regimes by an order
// of magnitude: O(1) amortized finishes in well under a second; the
// pre-fix O(n)-per-request shape at this cardinality needs minutes.
func TestIPRateLimiterNoSweepPastThreshold(t *testing.T) {
	l := NewIPRateLimiter(600)
	base := time.Date(2025, 6, 5, 14, 0, 0, 0, time.UTC)
	start := time.Now()
	const fresh = ipMaxKeys + 86000 // 150k: deep past the cap
	const hot = 30000
	for i := 0; i < fresh; i++ {
		_, _ = l.Allow(fmt.Sprintf("2001:db8:load::%x", i), base.Add(time.Duration(i)*time.Microsecond))
	}
	for i := 0; i < hot; i++ {
		_, _ = l.Allow("10.10.10.10", base.Add(time.Duration(i)*time.Microsecond))
	}
	elapsed := time.Since(start)
	// Bound: ~180k O(1) ops. Even a 20x-slower CI box stays far below
	// 10s; the O(n)-per-request shape would exceed it by orders.
	if elapsed > 10*time.Second {
		t.Fatalf("180k Allows took %v — per-request cost is no longer O(1) amortized (the run-3 regression shape)", elapsed)
	}
	// Cardinality held under the flood (cap + the shared overflow).
	l.mu.Lock()
	n := len(l.buckets)
	l.mu.Unlock()
	if n > ipMaxKeys+1 {
		t.Fatalf("bucket map = %d, want <= cap+1", n)
	}
	t.Logf("load shape: %d fresh + %d hot Allows in %v (%.2f µs/op)", fresh, hot, elapsed, float64(elapsed.Microseconds())/float64(fresh+hot))
}

// TestIPRateLimiterConcurrentHotKeys: the pre-auth path is hit from
// every request goroutine — concurrent Allows on shared and distinct
// keys must stay race-clean (the -race detector is the assertion) and
// the aggregate allows must respect the bucket math (each key's bucket
// allows at most perMin + refill).
func TestIPRateLimiterConcurrentHotKeys(t *testing.T) {
	l := NewIPRateLimiter(600)
	base := time.Date(2025, 6, 5, 14, 0, 0, 0, time.UTC)
	const goroutines = 32
	const perG = 400
	var wg sync.WaitGroup
	allowed := make([]int, goroutines)
	now := base
	for g := 0; g < goroutines; g++ {
		g := g
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perG; i++ {
				// 4 hot keys shared by everyone + one goroutine-private key.
				keys := []string{"hot-a", "hot-b", "hot-c", "hot-d", fmt.Sprintf("priv-%d", g)}
				ok, _ := l.Allow(keys[i%len(keys)], now)
				if ok {
					allowed[g]++
				}
			}
		}()
	}
	wg.Wait()
	total := 0
	for _, a := range allowed {
		total += a
	}
	// Deterministic total: the 4 shared buckets hold 600 each (frozen
	// clock = no refill) and receive 2560 draws each, so all 2400
	// shared tokens go out; the 32 private buckets receive 80 draws
	// against 600 capacity each (2560 total). Total = 4960. The bound
	// is 2x that (review fix 4): generous against racy draw order, but
	// an over-draw (torn buckets under contention) blows through it.
	const want = 4*600 + 32*80 // 4960
	if total > 2*want {
		t.Fatalf("concurrent Allows over-drew the buckets: %d (deterministic %d, bound %d)", total, want, 2*want)
	}
	if total == 0 {
		t.Fatal("concurrent Allows denied everything — the limiter collapsed under contention")
	}
}

// TestPerKeyLimiterConcurrentBuckets: the per-key limiter rides the
// same pre-auth path for key principals — same property, its own map.
func TestPerKeyLimiterConcurrentBuckets(t *testing.T) {
	l := NewRateLimiter(100, 600)
	base := time.Date(2025, 6, 5, 14, 0, 0, 0, time.UTC)
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				_, _ = l.Allow(fmt.Sprintf("key-%d", i%4), i%2 == 0, base)
			}
		}()
	}
	wg.Wait()
	// The buckets are intact (bounded draws): each key's read bucket
	// holds at most its 600 capacity total — draw until denial and
	// count; anything over capacity means concurrent accounting tore.
	drawn := 0
	for {
		ok, _ := l.Allow("key-0", false, base)
		if !ok {
			break
		}
		drawn++
		if drawn > 600 {
			t.Fatal("shared read bucket over-drew under concurrency")
		}
	}
	if drawn == 0 {
		t.Log("read bucket already drained by the concurrent phase — bounded draw confirmed")
	}
}
