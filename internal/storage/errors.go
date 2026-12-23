package storage

// errors.go — the storage error classes (openspec add-storage-backpressure,
// design section 2): the two verdicts a slow or saturated backend answers
// (ErrBusy at the gate, ErrSlow after the retries), each wrapping its
// cause, and Classify, the one vocabulary the series and the logs share.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws/ratelimit"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	smithy "github.com/aws/smithy-go"
)

// The eight classes of a storage error (Classify): the wire plane's
// outcome label, the interface plane's error class and the log keys.
const (
	ClassBusy      = "busy"
	ClassTimeout   = "timeout"
	ClassThrottled = "throttled"
	ClassServer    = "server"
	ClassClient    = "client"
	ClassNotFound  = "not_found"
	ClassCanceled  = "canceled"
	ClassOther     = "other"
)

// ClassOK is Classify's answer for a nil error (an outcome label, never an
// error class: the error counters fire on errors alone).
const ClassOK = "ok"

var (
	// ErrBusy: the write gate had no slot within inflight_wait; the request
	// was never sent. The SDK's retryer refuses it (BusyError.RetryableError
	// is false): the caller's own retry is the backoff.
	ErrBusy = errors.New("storage: write gate busy")
	// ErrSlow: the last attempt failed after the retries — a timeout, a 5xx,
	// a connection error or a dry retry bucket. A write answers 429 for it,
	// a read 503; never a 500.
	ErrSlow = errors.New("storage: storage slow")
)

// BusyError is the gate's refusal of one write: nothing was sent.
type BusyError struct {
	// Wait is the bounded wait that passed with no slot.
	Wait time.Duration
	// Inflight is the count of writes holding slots when the wait ended.
	Inflight int
	// Limit is the bound itself ([storage] max_inflight).
	Limit int
}

func (e *BusyError) Error() string {
	return fmt.Sprintf("%v after %s (%d of %d writes in flight)", ErrBusy, e.Wait, e.Inflight, e.Limit)
}

// Is makes errors.Is(err, ErrBusy) hold for every BusyError.
func (e *BusyError) Is(target error) bool { return target == ErrBusy }

// Unwrap exposes the sentinel; the cause chain ends there (nothing was
// sent, so there is no lower cause to wrap).
func (e *BusyError) Unwrap() error { return ErrBusy }

// RetryableError is the SDK's own contract: false, so its retryer refuses
// the refusal (retry.RetryableError heads its retryable set).
func (e *BusyError) RetryableError() bool { return false }

// SlowError is the last attempt's failure after the retries, with its class
// and the interface op it arose on.
type SlowError struct {
	// Op is the interface op the slow verdict arose on (put, get, head,
	// delete, list, get range): a write's verdict answers a route with the
	// 429, a read's with the 503 (WriteVerdict).
	Op string
	// Class is Classify's name for the cause (timeout, server, ...).
	Class string
	// Err is the cause: the SDK's MaxAttemptsError or its joined quota error.
	Err error
}

func (e *SlowError) Error() string {
	return fmt.Sprintf("%v: %s: %v", ErrSlow, e.Class, e.Err)
}

// Is makes errors.Is(err, ErrSlow) hold for every SlowError.
func (e *SlowError) Is(target error) bool { return target == ErrSlow }

// Unwrap exposes the cause (the last attempt's error).
func (e *SlowError) Unwrap() error { return e.Err }

// budgetError is the transport's own verdict when an attempt's budget ran
// out: a timeout to the SDK (Timeout and Temporary true, so its retryer
// retries it inside the remaining attempts) and NEVER a context error — a
// caller that asks errors.Is(err, context.DeadlineExceeded) must only ever
// be told about its own deadline.
type budgetError struct {
	class  string // the wire class the budget belongs to (put, head, ...)
	budget time.Duration
	cause  error // the transport's own error (a url.Error wrapping DeadlineExceeded)
}

func (e *budgetError) Error() string {
	return fmt.Sprintf("storage: s3 %s budget of %s exhausted: %v", e.class, e.budget, e.cause)
}

func (e *budgetError) Timeout() bool   { return true }
func (e *budgetError) Temporary() bool { return true }

// Unwrap exposes a sentinel of the budget class, never the context error
// underneath (the text carries it).
func (e *budgetError) Unwrap() error { return errBudget }

var errBudget = errors.New("storage: attempt budget exhausted")

// IsVerdict reports whether err is one of the storage's two verdicts: the
// gate's ErrBusy or a SlowError (never a 500 on any route).
func IsVerdict(err error) bool {
	return errors.Is(err, ErrBusy) || errors.Is(err, ErrSlow)
}

// WriteVerdict reports whether a storage verdict (the gate's ErrBusy or a
// SlowError) arose on a WRITE: a put or a delete (the multipart's control
// requests ride a put). The gate refuses writes alone — reads never take a
// slot — so ErrBusy is always a write's. The server's error writer answers
// a write's verdict with the 429 and a read's with the 503, one code, the
// same header, without knowing the route.
func WriteVerdict(err error) bool {
	if errors.Is(err, ErrBusy) {
		return true
	}
	var slow *SlowError
	if errors.As(err, &slow) {
		return slow.Op == "put" || slow.Op == "delete"
	}
	return false
}

// slowAfterRetries reports whether err is the SDK's terminal failure of a
// retryable class — MaxAttemptsError (the last attempt after four) or the
// joined quota error of a dry token bucket — the two shapes the configured
// retryer ends an operation with when the backend kept failing slowly.
func slowAfterRetries(err error) bool {
	var maxed *retry.MaxAttemptsError
	if errors.As(err, &maxed) {
		return true
	}
	var quota ratelimit.QuotaExceededError
	return errors.As(err, &quota)
}

// Classify names a storage error's class: busy, timeout, throttled, server,
// client, not_found, canceled or other; a nil error is ClassOK. A cancelled
// or expired CALLER context is canceled; the transport's budget is timeout
// (the two never mix: the budget never surfaces as a context error).
func Classify(err error) string {
	if err == nil {
		return ClassOK
	}
	var busy *BusyError
	if errors.As(err, &busy) {
		return ClassBusy
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return ClassCanceled
	}
	if errors.Is(err, errBudget) {
		return ClassTimeout
	}
	var quota ratelimit.QuotaExceededError
	if errors.As(err, &quota) {
		// A dry retry bucket: the retries were spent on a throttle storm.
		return ClassThrottled
	}
	if errors.Is(err, ErrNotFound) {
		return ClassNotFound
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch code := apiErr.ErrorCode(); {
		case isThrottleCode(code):
			return ClassThrottled
		case code == "RequestTimeout" || code == "RequestTimeoutException":
			return ClassTimeout
		}
	}
	var httpErr interface{ HTTPStatusCode() int }
	if errors.As(err, &httpErr) {
		switch code := httpErr.HTTPStatusCode(); {
		case code == 429:
			return ClassThrottled
		case code == 408:
			return ClassTimeout
		case code >= 500:
			return ClassServer
		case code == 404:
			return ClassNotFound
		case code >= 400:
			return ClassClient
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return ClassTimeout
	}
	var timeouter interface{ Timeout() bool }
	if errors.As(err, &timeouter) && timeouter.Timeout() {
		return ClassTimeout
	}
	return ClassOther
}

// isThrottleCode names the throttle class: the SDK's own set (SlowDown,
// Throttling, RequestLimitExceeded, ...), read before the HTTP status so a
// 503 SlowDown is throttled, not server.
func isThrottleCode(code string) bool {
	_, ok := retry.DefaultThrottleErrorCodes[code]
	return ok
}
