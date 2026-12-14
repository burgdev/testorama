package importfmt

// retry.go — per-fetch bounded retry for TRANSIENT transport failures
// (openspec add-remote-import, the mid-walk throttle fix). Owner
// report: a 3.5k-file remote import died at file ~3,501 with
// `fetch data/test-cases/<id>.json: Get "http://10.0.3.30/...": dial
// tcp 10.0.3.30:80: connect: connection refused` — the origin
// (their artifact nginx) throttled/refused a new connection mid-burst
// and the URL worked again moments later; a single socket error must
// not kill an import after thousands of fetched files.
//
// Scope (deliberately narrow): ONLY the transient classes retry —
// connection refused/reset, EOF, and the origin-throttling statuses
// (429, 502, 503, 504, honoring Retry-After when present). Everything
// else (404/403 — definitive answers; DNS and TLS failures —
// configuration) stays fatal immediately: retrying a 404 only hides
// it, and a 3-attempt loop on a wrong hostname just adds latency.
//
// Pacing (not implemented — noted as an option): when the fetcher's
// concurrency can burst hard enough to trip origin limits, a modest
// per-host pacing knob (minimum inter-request delay) is the
// complement; the bounded retry alone already absorbs the bursty
// refusal class without slowing healthy origins.

import (
	"context"
	"errors"
	"io"
	"net/http"
	"syscall"
	"time"
)

// fetchRetryDefault is Options.FetchRetries' default: 3 total attempts
// per fetch (the first try plus two retries), covering the observed
// mid-burst refusal pattern at a bounded worst-case latency.
const fetchRetryDefault = 3

// fetchBackoffBase / fetchBackoffCap bound the exponential backoff
// between retry attempts: 250ms, 500ms, 1s … capped at 5s — enough for
// an origin to catch its breath, never enough to look hung.
const (
	fetchBackoffBase = 250 * time.Millisecond
	fetchBackoffCap  = 5 * time.Second
)

// retryAfterCap bounds a server-declared Retry-After: honored up to
// 30s (an origin asking for more is over the import's patience — the
// typed fetch error is the honest answer then).
const retryAfterCap = 30 * time.Second

// fetchAttempts resolves Options.FetchRetries into a total attempt
// count: 0 = the default 3; negative = 1 (retries disabled); a
// positive n = n attempts total.
func fetchAttempts(n int) int {
	switch {
	case n > 0:
		return n
	case n < 0:
		return 1
	default:
		return fetchRetryDefault
	}
}

// fetchBackoff is the wait before retry attempt i (0-based): base ×
// 2^i, capped. A server-declared Retry-After replaces it (capped at
// retryAfterCap) when present.
func fetchBackoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		if retryAfter > retryAfterCap {
			return retryAfterCap
		}
		return retryAfter
	}
	d := fetchBackoffBase << attempt
	if d > fetchBackoffCap || d <= 0 { // <= 0 guards the shift overflow
		return fetchBackoffCap
	}
	return d
}

// transientFetchErr decides whether one fetch failure is TRANSIENT
// (worth a bounded retry): connection refused/reset, unexpected EOF,
// and the throttling statuses (429, 502, 503, 504). A plain io.EOF
// from a zero-length body close is not retried on its own — only the
// unexpected-EOF class (a body that died mid-read) is — but transport
// dial errors wrap it as unexpected; both spellings match here
// because a mid-burst origin reset can surface either way.
func transientFetchErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.ECONNABORTED) ||
		errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var fe *FetchError
	if errors.As(err, &fe) {
		switch fe.Status {
		case http.StatusTooManyRequests, http.StatusBadGateway,
			http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
	}
	return false
}

// retryFetchGet runs one GET through the transient-retry loop: the
// opener (a single-attempt fetch) is retried while the failure is
// transient and attempts remain, waiting fetchBackoff (or the declared
// Retry-After) between tries. A cancelled context returns the pending
// error immediately — the caller's abort must not stall on backoff.
func retryFetchGet(ctx context.Context, attempts int, open func() error) error {
	err := open()
	for attempt := 1; attempt < attempts && transientFetchErr(err); attempt++ {
		after := time.Duration(0)
		var fe *FetchError
		if errors.As(err, &fe) {
			after = fe.RetryAfter
		}
		wait := fetchBackoff(attempt-1, after)
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return err
		case <-timer.C:
		}
		err = open()
	}
	return err
}
