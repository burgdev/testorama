package tracker

import (
	"testing"
	"time"
)

func TestIPLimiterBurstAndIsolation(t *testing.T) {
	t.Parallel()
	l := newIPLimiter(3) // burst 3, refill 3/min
	for i := 0; i < 3; i++ {
		if !l.Allow("10.0.0.1") {
			t.Fatalf("call %d within the burst must be admitted", i+1)
		}
	}
	if l.Allow("10.0.0.1") {
		t.Fatal("4th call in the burst must be refused")
	}
	// Per-IP isolation: a different source is unaffected.
	if !l.Allow("10.0.0.2") {
		t.Fatal("a different IP must not pay for 10.0.0.1's burst")
	}
}

func TestIPLimiterDefaultRate(t *testing.T) {
	t.Parallel()
	l := newIPLimiter(0) // 0 → default
	if l.rate != defaultWebhookRatePerMin {
		t.Fatalf("rate: %d", l.rate)
	}
	for i := 0; i < defaultWebhookRatePerMin; i++ {
		if !l.Allow("ip") {
			t.Fatalf("call %d within the default burst must be admitted", i+1)
		}
	}
	if l.Allow("ip") {
		t.Fatal("beyond the default burst must be refused")
	}
}

func TestIPLimiterPrunesIdleBuckets(t *testing.T) {
	t.Parallel()
	l := newIPLimiter(3)
	l.Allow("10.0.0.1")
	// Age the bucket past the idle window, then trip the prune.
	l.mu.Lock()
	l.last["10.0.0.1"] = time.Now().Add(-bucketIdle - time.Minute)
	l.pruned = time.Now().Add(-2 * time.Minute)
	l.mu.Unlock()
	if !l.Allow("10.0.0.9") {
		t.Fatal("unrelated admission")
	}
	l.mu.Lock()
	_, stale := l.last["10.0.0.1"]
	l.mu.Unlock()
	if stale {
		t.Fatal("idle bucket must be pruned (bounded memory under floods)")
	}
}
