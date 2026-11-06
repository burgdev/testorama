package auth

import (
	"math"
	"sync"
	"time"
)

// Default per-key rate caps (spec 09 limits): 100 req/min ingest (write
// methods), 600/min read. Token buckets: capacity = per-minute rate,
// continuous refill, 429 + Retry-After on exhaust.
const (
	DefaultIngestPerMin = 100
	DefaultReadPerMin   = 600
)

// DefaultIPPerMin is the pre-auth per-IP cap (amplification guard).
// 600/min (10/sec): high enough that a modern SPA's burst pattern
// (5-6 concurrent API calls per view interaction - run + results +
// tree + detail + defects) NEVER trips it during normal browsing,
// low enough to still stop amplification attacks. The OLD 120/min
// (2/sec) throttled legitimate SPA usage on LANs where a single
// user's IP makes every request - a UX bug, not a security feature
// (user report: "I often see per-IP rate limit exceeded but I use it
// normally").
const DefaultIPPerMin = 600

// RateLimiter is the per-key token-bucket pair. Buckets are keyed by key id
// (not token) so rotation/revocation changes identity; the map is sized by
// the key table (admin-managed, small) - no eviction needed.
type RateLimiter struct {
	mu           sync.Mutex
	buckets      map[string]*rlEntry
	ingestPerMin int
	readPerMin   int
}

type rlEntry struct{ write, read bucket }

type bucket struct {
	tokens float64
	last   time.Time
}

// NewRateLimiter builds the limiter; non-positive rates disable that class.
func NewRateLimiter(ingestPerMin, readPerMin int) *RateLimiter {
	return &RateLimiter{
		buckets:      map[string]*rlEntry{},
		ingestPerMin: ingestPerMin,
		readPerMin:   readPerMin,
	}
}

// Allow consumes one token from the key's bucket (write methods hit the
// ingest bucket, reads the read bucket) and reports the wait until a token
// refills when exhausted.
func (l *RateLimiter) Allow(keyID string, write bool, now time.Time) (ok bool, retryAfter time.Duration) {
	var rate int
	if write {
		rate = l.ingestPerMin
	} else {
		rate = l.readPerMin
	}
	if rate <= 0 { // disabled class
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e, okEntry := l.buckets[keyID]
	if !okEntry {
		e = &rlEntry{}
		l.buckets[keyID] = e
	}
	b := &e.read
	if write {
		b = &e.write
	}
	b.refill(float64(rate), now)
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	need := 1 - b.tokens
	wait := time.Duration(need / float64(rate) * float64(time.Minute))
	if wait < time.Second {
		wait = time.Second
	}
	return false, wait
}

func (b *bucket) refill(perMin float64, now time.Time) {
	if b.last.IsZero() {
		b.tokens = perMin // full bucket on first sight
		b.last = now
		return
	}
	elapsed := now.Sub(b.last)
	if elapsed <= 0 {
		return
	}
	b.tokens = math.Min(perMin, b.tokens+elapsed.Seconds()*(perMin/60))
	b.last = now
}

// IPRateLimiter is the PRE-AUTH per-IP token bucket: unauthenticated
// junk (invalid tokens, missing tokens) must not cost DB reads, so every
// request consumes from its client-IP bucket before any token work
// starts. Keyed by RemoteAddr host (no X-Forwarded-For - spoofable). Idle
// buckets are swept at most once per minute so the map tracks live client
// IPs; a HARD cardinality cap (run-3 fix) bounds retained state and
// per-request cost independent of client-address diversity - a flood of
// fresh addresses (IPv6 /64 rotation) shares one overflow bucket instead
// of pinning the map above the sweep threshold and serializing every
// request behind O(n) scans under the global mutex.
type IPRateLimiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	perMin    int
	lastSweep time.Time
}

// ipMaxKeys caps retained buckets per limiter instance (64K - a
// deployment's live client population, orders above the old >1024 sweep
// threshold yet bounded against address-diversity floods).
const ipMaxKeys = 1 << 16

// ipOverflowKey is the shared fallback bucket for fresh keys once the map
// is at the cap (never collides with a real address).
const ipOverflowKey = "<overflow>"

// NewIPRateLimiter builds the limiter; perMin <= 0 disables it (Allow
// always passes).
func NewIPRateLimiter(perMin int) *IPRateLimiter {
	return &IPRateLimiter{buckets: map[string]*bucket{}, perMin: perMin}
}

// Reset drops one key's bucket. The login account limiter uses it on a
// SUCCESSFUL login: the budget counts failures, never activity, so a
// proven identity clears its own failure budget (a budget-drained
// legitimate user recovers the moment their credentials check out - no
// attacker-induced lockout of the success path).
func (l *IPRateLimiter) Reset(key string) {
	l.mu.Lock()
	delete(l.buckets, key)
	l.mu.Unlock()
}

// Allow consumes one token for ip and reports the wait until a token
// refills when exhausted.
func (l *IPRateLimiter) Allow(ip string, now time.Time) (ok bool, retryAfter time.Duration) {
	if l.perMin <= 0 {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	// Amortized sweep (run-3 fix): at most ONE idle pass per minute - a
	// pinned map never forces a full O(n) scan on every request.
	if now.Sub(l.lastSweep) > time.Minute {
		l.lastSweep = now
		for k, b := range l.buckets {
			if now.Sub(b.last) > 10*time.Minute {
				delete(l.buckets, k)
			}
		}
	}
	b, okEntry := l.buckets[ip]
	if !okEntry {
		if len(l.buckets) >= ipMaxKeys {
			// Cap reached: unseen keys share the overflow bucket - the
			// flood collectively draws one bucket's budget instead of
			// growing the map without bound.
			b = l.buckets[ipOverflowKey]
			if b == nil {
				b = &bucket{}
				l.buckets[ipOverflowKey] = b
			}
		} else {
			b = &bucket{}
			l.buckets[ip] = b
		}
	}
	b.refill(float64(l.perMin), now)
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	need := 1 - b.tokens
	wait := time.Duration(need / float64(l.perMin) * float64(time.Minute))
	if wait < time.Second {
		wait = time.Second
	}
	return false, wait
}
