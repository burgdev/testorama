package auth

import (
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
