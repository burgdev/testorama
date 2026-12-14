package obs

import (
	"strings"
	"sync"
)

// limiter is the cardinality cap (spec 11): every capped metric registers
// its distinct label tuples here; once the global set reaches max, new
// tuples are DROPPED (the sample never reaches a collector) and the drop
// is counted so a misconfigured promotion is visible, not silent.
//
// Fingerprints never expire in v1: "active" is enforced as "ever seen",
// the conservative reading — an expired-but-remembered tuple costs one map
// entry, an expired-and-forgotten one risks re-admitting a runaway
// property after every restart bounce. A server restart resets the set.
type limiter struct {
	mu   sync.Mutex
	max  int
	seen map[string]struct{}
}

func newLimiter(max int) *limiter {
	if max <= 0 {
		return nil // unlimited (explicitly disabled)
	}
	return &limiter{max: max, seen: make(map[string]struct{})}
}

// allow reports whether one label tuple of the named metric may become a
// live series. A nil limiter allows everything (tests that build bare
// metrics without a cap).
func (l *limiter) allow(metric string, labelValues []string) bool {
	if l == nil {
		return true
	}
	key := metric + "\x00" + strings.Join(labelValues, "\x00")
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.seen[key]; ok {
		return true
	}
	if len(l.seen) >= l.max {
		return false
	}
	l.seen[key] = struct{}{}
	return true
}

// active returns the number of tracked series fingerprints (diagnostics).
func (l *limiter) active() int {
	if l == nil {
		return -1
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.seen)
}
