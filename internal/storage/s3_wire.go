package storage

// s3_wire.go — the S3 wire plane (openspec add-storage-backpressure, design
// section 2): the transport under the SDK's client, classifying every
// request by METHOD (the gate's rule) and by shape (its per-attempt budget),
// deriving the budget on the request's context for every class but GET (a
// GET's budget on its context would cut a long download: the transport's
// ResponseHeaderTimeout bounds its first byte alone), and reporting each
// request to the wire reporter (obs implements it; storage must not import
// obs). The SDK's retryer is configured here too: four attempts, a 500ms
// full-jitter backoff doubling to an 8s cap, the SDK's token bucket kept.

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/defaults"
	awsmiddle "github.com/aws/aws-sdk-go-v2/aws/middleware"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/smithy-go/middleware"
)

// The wire plane's method vocabulary (the series' label).
const (
	WirePut    = "put"
	WireHead   = "head"
	WireGet    = "get"
	WireDelete = "delete"
	WirePost   = "post"
)

// The configured retryer (design section 2) and the transport's floor.
const (
	// RetryAttempts is the configured attempt count (the ambient default is 3).
	RetryAttempts = 4
	// RetryBaseDelay is the full-jitter backoff's base; the throttle class starts at 1s.
	RetryBaseDelay = 500 * time.Millisecond
	// RetryMaxBackoff caps the backoff (unreachable at three retries).
	RetryMaxBackoff = 8 * time.Second
	// ResponseHeaderTimeout bounds every request's first byte (the GET class's
	// only bound besides the caller's context).
	ResponseHeaderTimeout = 30 * time.Second
)

// wireBudgets is the per-attempt budget table by op class; the put class
// adds putPer for every MiB of body (an 8 MiB part 38s, the 16 MiB
// single-PUT ceiling 46s).
type wireBudgets struct {
	putBase time.Duration
	putPer  time.Duration
	head    time.Duration
	del     time.Duration
	post    time.Duration
	list    time.Duration
}

var defaultWireBudgets = wireBudgets{
	putBase: 30 * time.Second,
	putPer:  time.Second,
	head:    10 * time.Second,
	del:     10 * time.Second,
	post:    30 * time.Second,
	list:    60 * time.Second,
}

// MiB is the put class's body unit.
const MiB = 1 << 20

// budgetFor answers the attempt budget of a wire request: 0 for a GET of an
// object (no context budget; the transport's ResponseHeaderTimeout covers
// its first byte). contentLength is the request body's size (-1: unknown).
func (b wireBudgets) budgetFor(method string, contentLength int64, listing bool) time.Duration {
	switch method {
	case http.MethodPut:
		d := b.putBase
		if contentLength > 0 {
			d += time.Duration((contentLength+MiB-1)/MiB) * b.putPer
		}
		return d
	case http.MethodHead:
		return b.head
	case http.MethodDelete:
		return b.del
	case http.MethodPost:
		return b.post
	case http.MethodGet:
		if listing {
			return b.list
		}
		return 0
	}
	return b.post
}

// wireMethod maps an HTTP method (and the list shape) to the wire plane's
// label.
func wireMethod(method string, listing bool) string {
	switch method {
	case http.MethodPut, http.MethodHead, http.MethodGet, http.MethodDelete, http.MethodPost:
		return strings.ToLower(method)
	}
	if listing {
		return WireGet
	}
	return strings.ToLower(method)
}

// WireReporter receives the S3 wire plane's facts; obs implements it.
// Every method is safe for concurrent use and cheap when nothing listens.
type WireReporter interface {
	// S3Request records one wire request's end: its method (the wire
	// vocabulary), its outcome (ClassOK or a storage class; a refusal at
	// the gate is ClassBusy and was never sent), its latency from the
	// request's start (the wait included) to its response read, and the
	// testrun stamp of the calling context ("" when none).
	S3Request(method, outcome string, latency time.Duration, testRun string)
	// S3Retries records the retries one SDK call made (its attempt
	// results, read after the call).
	S3Retries(method string, retries int)
	// S3Inflight sets a class's in-flight gauge (ClassWrite or ClassRead).
	S3Inflight(class string, n int64)
}

// reporterSlot holds the wire reporter set once at the server's
// construction (SetWireReporter) and read per request.
type reporterSlot struct {
	mu sync.RWMutex
	r  WireReporter
}

func (s *reporterSlot) set(r WireReporter) {
	s.mu.Lock()
	s.r = r
	s.mu.Unlock()
}

func (s *reporterSlot) get() WireReporter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.r
}

func (s *reporterSlot) request(method, outcome string, latency time.Duration, run string) {
	if r := s.get(); r != nil {
		r.S3Request(method, outcome, latency, run)
	}
}

func (s *reporterSlot) retries(method string, n int) {
	if r := s.get(); r != nil && n > 0 {
		r.S3Retries(method, n)
	}
}

func (s *reporterSlot) inflight(class string, n int64) {
	if r := s.get(); r != nil {
		r.S3Inflight(class, n)
	}
}

// gatedClient is the SDK's HTTP client with the gate and the budgets in
// front of the SDK's own (a BuildableClient carrying the response-header
// timeout). It implements aws.HTTPClient and the Serialize middleware that
// reads the SDK's attempt record after each call.
type gatedClient struct {
	inner   aws.HTTPClient
	gate    *Gate // nil: the bound is off
	budgets wireBudgets
	reads   atomic.Int64 // GET/HEAD in flight (to the response headers)
	report  *reporterSlot
	now     func() time.Time
}

// newGatedClient wraps the SDK's client: the standard mode's connect and
// TLS timeouts (what the s3 client would apply to a nil client) and the
// response-header timeout on every request.
func newGatedClient(gate *Gate, report *reporterSlot) *gatedClient {
	inner := awshttp.NewBuildableClient().WithTransportOptions(func(tr *http.Transport) {
		tr.ResponseHeaderTimeout = ResponseHeaderTimeout
	})
	if mc, err := defaults.GetModeConfiguration(aws.DefaultsModeStandard); err == nil {
		if d, ok := mc.GetConnectTimeout(); ok {
			inner = inner.WithDialerOptions(func(dx *net.Dialer) { dx.Timeout = d })
		}
		if t, ok := mc.GetTLSNegotiationTimeout(); ok {
			inner = inner.WithTransportOptions(func(tr *http.Transport) { tr.TLSHandshakeTimeout = t })
		}
	}
	return &gatedClient{inner: inner, gate: gate, budgets: defaultWireBudgets, report: report, now: time.Now}
}

// requestShape is one wire request, classified.
type requestShape struct {
	method    string        // the wire label
	budget    time.Duration // 0: none on the context (a GET of an object)
	write     bool          // takes a slot: PUT, POST, DELETE
	multipart bool          // a multipart upload's part, control or abort request
}

func (c *gatedClient) shape(req *http.Request) requestShape {
	q := req.URL.Query()
	listing := req.Method == http.MethodGet && q.Get("list-type") == "2"
	shape := requestShape{
		multipart: q.Has("uploadId") || q.Has("uploads"),
		method:    wireMethod(req.Method, listing),
		budget:    c.budgets.budgetFor(req.Method, req.ContentLength, listing),
	}
	shape.write = shape.method == WirePut || shape.method == WirePost || shape.method == WireDelete
	return shape
}

// Do is the transport: classify, take a slot (writes), derive the budget,
// send, and hold the slot until the response body closes or the attempt
// fails.
func (c *gatedClient) Do(req *http.Request) (*http.Response, error) {
	shape := c.shape(req)
	parent := req.Context()
	run := TestRunFrom(parent)
	start := c.now()

	if !shape.write {
		return c.read(req, shape, parent, run, start)
	}
	return c.write(req, shape, parent, run, start)
}

// read sends a GET or HEAD: no slot, never a wait; the HEAD and LIST
// classes carry their budget on the context (released when the body
// closes), a GET of an object the caller's context alone. Reported at the
// response headers (the stream is the caller's).
func (c *gatedClient) read(req *http.Request, shape requestShape, parent context.Context, run string, start time.Time) (*http.Response, error) {
	budgeted, bctx, cancel := withBudget(req, parent, shape.budget)
	c.report.inflight(ClassRead, c.reads.Add(1))
	resp, err := c.inner.Do(budgeted)
	c.report.inflight(ClassRead, c.reads.Add(-1))
	err = c.verdict(err, parent, bctx, shape)
	if err != nil {
		c.reportShape(shape, Classify(err), c.now().Sub(start), run)
		if cancel != nil {
			cancel()
		}
		return nil, err
	}
	outcome := peekOutcome(resp)
	c.reportShape(shape, outcome, c.now().Sub(start), run)
	if cancel != nil {
		// The budget lives until the body closes: the SDK reads a LIST's
		// page after the headers, and a cancel before that reads an empty
		// page.
		var once sync.Once
		inner := cancel
		cancel = func() { once.Do(inner) }
		resp.Body = &releaseBody{ReadCloser: resp.Body, done: cancel}
	}
	return resp, nil
}

// write sends a PUT, POST or DELETE: the slot first (under a reservation:
// one of its permits, bounded by the attempt's budget; a multipart upload's
// request outside one: its own budget, not inflight_wait — the parts of ONE
// object never refuse each other; any other write: the bounded wait, then
// ErrBusy without being sent), the budget next, and the slot held until the
// response body closes or the attempt fails.
func (c *gatedClient) write(req *http.Request, shape requestShape, parent context.Context, run string, start time.Time) (*http.Response, error) {
	var release func()
	var cancel context.CancelFunc
	budgeted, bctx := req, parent
	res := reservationFrom(parent)
	switch {
	case res != nil:
		budgeted, bctx, cancel = withBudget(req, parent, shape.budget)
		if err := res.acquire(bctx); err != nil {
			return nil, c.fail(err, shape, parent, bctx, run, start, cancel)
		}
		release = res.release
		// A reserved write's take reports too (the count is the reservation's
		// whole: the gauge never lags a write of the transaction).
		c.report.inflight(ClassWrite, res.gate.Inflight())
	case c.gate != nil:
		wait := c.gate.wait
		if shape.multipart {
			// The part's wait at the gate is its own budget.
			wait = shape.budget
			budgeted, bctx, cancel = withBudget(req, parent, shape.budget)
		}
		if err := c.gate.acquire(bctx, wait); err != nil {
			return nil, c.fail(err, shape, parent, bctx, run, start, cancel)
		}
		release = c.gate.release
		c.report.inflight(ClassWrite, c.gate.Inflight())
		if cancel == nil && shape.budget > 0 {
			budgeted, bctx, cancel = withBudget(req, parent, shape.budget)
		}
	case shape.budget > 0:
		budgeted, bctx, cancel = withBudget(req, parent, shape.budget)
	}

	// The slot returns when the body closes, when the attempt fails, or
	// when the budget expires (a body the SDK never closes holds the slot
	// for at most one budget).
	var once sync.Once
	free := func() {
		once.Do(func() {
			if release != nil {
				release()
			}
			if c.gate != nil {
				c.report.inflight(ClassWrite, c.gate.Inflight())
			}
		})
	}
	if cancel != nil {
		context.AfterFunc(bctx, free)
	}
	resp, err := c.inner.Do(budgeted)
	if err != nil {
		free()
		return nil, c.fail(err, shape, parent, bctx, run, start, cancel)
	}
	outcome := peekOutcome(resp)
	resp.Body = &releaseBody{ReadCloser: resp.Body, done: func() {
		free()
		if cancel != nil {
			cancel()
		}
		c.reportShape(shape, outcome, c.now().Sub(start), run)
	}}
	return resp, nil
}

// fail maps a failed or refused write's error, reports it and returns it.
func (c *gatedClient) fail(err error, shape requestShape, parent, bctx context.Context, run string, start time.Time, cancel context.CancelFunc) error {
	if cancel != nil {
		cancel()
	}
	err = c.verdict(err, parent, bctx, shape)
	c.reportShape(shape, Classify(err), c.now().Sub(start), run)
	return err
}

func (c *gatedClient) reportShape(shape requestShape, outcome string, latency time.Duration, run string) {
	if outcome == "" {
		outcome = ClassOK
	}
	c.report.request(shape.method, outcome, latency, run)
}

// errorBodyCap bounds the error body the transport reads to classify a
// refused answer (an S3 error document is a few hundred bytes).
const errorBodyCap = 64 << 10

// peekOutcome names a response's outcome for the wire plane and returns
// the outcome: ClassOK under 400, else the class its status and error code
// name (a 503 SlowDown is throttled, a 503 server, a 404 not_found, a 403
// client). An error body is read (bounded) and replayed for the SDK; a
// success body is left untouched (a GET's stream is the caller's).
func peekOutcome(resp *http.Response) string {
	if resp.StatusCode < http.StatusBadRequest {
		return ClassOK
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, errorBodyCap))
	_ = resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))
	if code := errorCodeIn(body); code != "" {
		switch {
		case isThrottleCode(code):
			return ClassThrottled
		case code == "RequestTimeout" || code == "RequestTimeoutException":
			return ClassTimeout
		case code == "NoSuchKey" || code == "NotFound" || code == "NoSuchUpload":
			return ClassNotFound
		}
	}
	switch code := resp.StatusCode; {
	case code == http.StatusTooManyRequests:
		return ClassThrottled
	case code == http.StatusRequestTimeout:
		return ClassTimeout
	case code >= 500:
		return ClassServer
	case code == http.StatusNotFound:
		return ClassNotFound
	default:
		return ClassClient
	}
}

// errorCodeIn reads an S3 error document's Code element.
func errorCodeIn(body []byte) string {
	const open, close = "<Code>", "</Code>"
	i := bytes.Index(body, []byte(open))
	if i < 0 {
		return ""
	}
	rest := body[i+len(open):]
	j := bytes.Index(rest, []byte(close))
	if j < 0 {
		return ""
	}
	return string(rest[:j])
}

// withBudget derives the attempt's budget on the request's context when
// the class has one (budget > 0); otherwise the request and its parent
// context pass through unchanged and cancel is nil.
func withBudget(req *http.Request, parent context.Context, budget time.Duration) (*http.Request, context.Context, context.CancelFunc) {
	if budget <= 0 {
		return req, parent, nil
	}
	ctx, cancel := context.WithTimeout(parent, budget)
	return req.WithContext(ctx), ctx, cancel
}

// verdict maps the transport's error: the caller's own context error when
// its context ended (never a verdict), the gate's refusal as it is, and a
// budget that ran out as the transport's timeout class (never a context
// error: a caller asking errors.Is(err, context.DeadlineExceeded) is only
// ever told about its own deadline).
func (c *gatedClient) verdict(err error, parent, bctx context.Context, shape requestShape) error {
	if err == nil || parent.Err() != nil {
		return err
	}
	var busy *BusyError
	if errors.As(err, &busy) {
		return err
	}
	if bctx != parent && bctx.Err() != nil && errors.Is(err, context.DeadlineExceeded) {
		return &budgetError{class: shape.method, budget: shape.budget, cause: err}
	}
	return err
}

// releaseBody returns the slot when the response body closes.
type releaseBody struct {
	io.ReadCloser
	once sync.Once
	done func()
}

func (b *releaseBody) Close() error {
	b.once.Do(b.done)
	return b.ReadCloser.Close()
}

// attemptMiddleware adds the transport's Serialize middleware to an SDK
// stack (s3.Options.APIOptions).
func (c *gatedClient) attemptMiddleware(stack *middleware.Stack) error {
	return stack.Serialize.Add(serializeRecorder{c: c}, middleware.After)
}

// serializeRecorder reads the SDK's attempt record after each call (the
// retry loop runs inside Finalize; Serialize's After phase sits outside
// it) and reports the retries by method.
type serializeRecorder struct{ c *gatedClient }

func (serializeRecorder) ID() string { return "TestoramaWireAttempts" }

func (m serializeRecorder) HandleSerialize(ctx context.Context, in middleware.SerializeInput, next middleware.SerializeHandler) (
	middleware.SerializeOutput, middleware.Metadata, error,
) {
	out, md, err := next.HandleSerialize(ctx, in)
	if results, ok := retry.GetAttemptResults(md); ok && len(results.Results) > 1 {
		m.c.report.retries(operationMethod(awsmiddle.GetOperationName(ctx)), len(results.Results)-1)
	}
	return out, md, err
}

// operationMethod maps an S3 operation name to the wire plane's label.
func operationMethod(op string) string {
	switch op {
	case "PutObject", "UploadPart":
		return WirePut
	case "HeadObject":
		return WireHead
	case "GetObject", "ListObjectsV2":
		return WireGet
	case "DeleteObject", "AbortMultipartUpload":
		return WireDelete
	case "CreateMultipartUpload", "CompleteMultipartUpload":
		return WirePost
	}
	return strings.ToLower(op)
}

// retryerTune lets a test re-shape the retryer the backend is built with
// (the mutants' attempts and jitter, the rate limiter's switch); nil in
// production, read once per openS3With, never concurrently with one.
var retryerTune []func(*retry.StandardOptions)

// newRetryer is the configured retryer (design section 2): the SDK's
// standard retryer, not ambient — four attempts, a 500ms full-jitter
// backoff doubling to an 8s cap (the throttle class starts at 1s), the
// SDK's token bucket and retryable sets kept.
func newRetryer(opts ...func(*retry.StandardOptions)) aws.Retryer {
	base := []func(*retry.StandardOptions){
		func(o *retry.StandardOptions) {
			o.MaxAttempts = RetryAttempts
			o.BaseDelay = RetryBaseDelay
			o.MaxBackoff = RetryMaxBackoff
		},
	}
	return retry.NewStandard(append(base, opts...)...)
}
