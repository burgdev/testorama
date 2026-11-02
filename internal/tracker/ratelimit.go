// Webhook flood guard: the webhook mount is public (the HMAC signature is
// the auth), and the shared pre-auth IP limiter never sees public routes —
// so admission control lives HERE, per source IP, ahead of the body read
// (2 MiB cap + parse + HMAC is real work a flooder must not get for free).
//
// Token bucket per IP: burst capacity = rate, continuous refill at
// rate/minute. Default 60/min — generous for a legitimate tracker
// (GitHub/Jira send serially per event, occasionally bursting after a
// queue catch-up) while capping floods at hundreds/sec to a trickle.
package tracker

import (
	"sync"
	"time"
)

// defaultWebhookRatePerMin is the per-IP webhook admission budget.
const defaultWebhookRatePerMin = 60

// bucketIdle is how long an idle per-IP bucket survives before pruning
// (bounded memory under IP-spoofed floods through a trusted proxy).
const bucketIdle = 10 * time.Minute

// ipLimiter is a per-IP token bucket (mutex-guarded; webhook requests are
// cheap to admit, the map stays small under the idle prune).
type ipLimiter struct {
	mu     sync.Mutex
	rate   int
	tokens map[string]float64
	last   map[string]time.Time
	pruned time.Time
}

// newIPLimiter builds the limiter (rate <= 0 → the default).
func newIPLimiter(ratePerMin int) *ipLimiter {
	if ratePerMin <= 0 {
		ratePerMin = defaultWebhookRatePerMin
	}
	return &ipLimiter{rate: ratePerMin,
		tokens: map[string]float64{}, last: map[string]time.Time{}, pruned: time.Now()}
}

// Allow spends one token for ip; false = over budget (answer 429).
// A first-seen IP starts with a full bucket (burst = rate).
func (l *ipLimiter) Allow(ip string) bool {
	if ip == "" {
		ip = "?"
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.pruned) >= time.Minute {
		for k, t := range l.last {
			if now.Sub(t) > bucketIdle {
				delete(l.tokens, k)
				delete(l.last, k)
			}
		}
		l.pruned = now
	}
	capacity := float64(l.rate)
	tok, seen := l.tokens[ip]
	if !seen {
		tok = capacity
	} else if t, ok := l.last[ip]; ok {
		tok += now.Sub(t).Seconds() * (capacity / 60)
		if tok > capacity {
			tok = capacity
		}
	}
	l.last[ip] = now
	if tok < 1 {
		l.tokens[ip] = tok
		return false
	}
	l.tokens[ip] = tok - 1
	return true
}
