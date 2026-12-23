package storage

// s3_wire_test.go — the wire plane's pins (openspec add-storage-backpressure,
// design section 9): pin 4 RETRIES AND JITTER, pin 5 THE BUDGETS (both
// halves), the budget table (the delta's "A large body gets its floor"),
// Classify's eight classes and (*S3).verdict's unwrapping of the caller's
// context error. The fake S3 is the backend; the configured SDK retryer
// runs.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws/ratelimit"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	smithy "github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

// countingReporter records the wire reporter's feed.
type countingReporter struct {
	mu       sync.Mutex
	requests map[string]int // "method outcome" → count
	latency  map[string]time.Duration
	retries  map[string]int
	inflight map[string]int64
	gauges   []string // every gauge report in order, "class=n" (the reservation pin reads the sequence)
	runs     map[string]int
}

func newCountingReporter() *countingReporter {
	return &countingReporter{
		requests: map[string]int{}, latency: map[string]time.Duration{},
		retries: map[string]int{}, inflight: map[string]int64{}, runs: map[string]int{},
	}
}

func (c *countingReporter) S3Request(method, outcome string, latency time.Duration, testRun string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.requests[method+" "+outcome]++
	c.latency[method+" "+outcome] = latency
	if testRun != "" {
		c.runs[testRun]++
	}
}

func (c *countingReporter) S3Retries(method string, retries int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.retries[method] += retries
}

func (c *countingReporter) S3Inflight(class string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.inflight[class] = n
	c.gauges = append(c.gauges, fmt.Sprintf("%s=%d", class, n))
}

func (c *countingReporter) request(method, outcome string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.requests[method+" "+outcome]
}

func (c *countingReporter) retryCount(method string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.retries[method]
}

// gauge is the class's last reported value, and whether it was reported.
func (c *countingReporter) gauge(class string) (int64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.inflight[class]
	return n, ok
}

// failPuts returns a failure script: the first `failures` attempts of every
// PUT answer status with code (the rest succeed).
func failPuts(failures, status int, code string) func(*http.Request, int) (int, string) {
	return func(r *http.Request, attempt int) (int, string) {
		if r.Method == http.MethodPut && attempt <= failures {
			return status, code
		}
		return 0, ""
	}
}

// spread reports the share of ds below lo and above hi.
func spread(ds []time.Duration, lo, hi time.Duration) (under, over float64) {
	if len(ds) == 0 {
		return 0, 0
	}
	var u, o int
	for _, d := range ds {
		if d < lo {
			u++
		}
		if d > hi {
			o++
		}
	}
	return float64(u) / float64(len(ds)), float64(o) / float64(len(ds))
}

// tuneRetryer installs the retryer mutants' and pins' seam for one test.
func tuneRetryer(t *testing.T, opts ...func(*retry.StandardOptions)) {
	t.Helper()
	prev := retryerTune
	retryerTune = opts
	t.Cleanup(func() { retryerTune = prev })
}

// TestPin4RetriesWithJitterOnA503: the backend answers 503 to the first two
// attempts of every PUT and 200 to the third — 200 puts land on their third
// attempt; the gap before the second attempt lies in (0, 500ms] and the gap
// before the third in (0, 1s], each spread over its range (at least a tenth
// of the samples under a quarter of the range and a tenth over three
// quarters); the SDK refused nothing else and the reporter counted two
// retries a call. The retries' token bucket is the SDK's own self-limit (a
// storm of 400 retries drains its 500 tokens at the 36th key, by the
// design's own account), so this pin runs with the SDK's rate-limit switch
// off and TestTheDryBucketEndsTheOpSlow pins the bucket's verdict.
// Mutants: the attempts set to 2 (no third attempt); the jitter removed.
func TestPin4RetriesWithJitterOnA503(t *testing.T) {
	tuneRetryer(t, func(o *retry.StandardOptions) { o.RateLimiter = ratelimit.None })
	st, fake := openFake(t, OpenOptions{})
	rep := newCountingReporter()
	st.wire.report.set(rep)
	fake.Fail = failPuts(2, http.StatusServiceUnavailable, "")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	const n = 200
	if err := putMany(WithTestRun(ctx, "RUN-PIN4"), st, "pin4", n, 32); err != nil {
		t.Fatalf("a put did not land on its third attempt: %v", err)
	}
	if got := fake.Count("PUT"); got != 3*n {
		t.Errorf("the backend saw %d PUTs, want %d (three attempts each)", got, 3*n)
	}
	var first, second []time.Duration
	for w := 0; w < 32; w++ {
		for i := 0; i < workerCount(n, 32, w); i++ {
			key := "/testorama/" + keyOfWorker("pin4", n, 32, w, i)
			if a := fake.Attempts("PUT", key); a != 3 {
				t.Fatalf("%s saw %d attempts, want 3", key, a)
			}
			gaps := fake.Gaps("PUT", key)
			if len(gaps) != 2 {
				t.Fatalf("%s: %d gaps, want 2", key, len(gaps))
			}
			first, second = append(first, gaps[0]), append(second, gaps[1])
		}
	}
	const tol = 100 * time.Millisecond // the fake's own answer time and the scheduler
	for _, g := range first {
		if g <= 0 || g > 500*time.Millisecond+tol {
			t.Fatalf("a first gap of %s lies outside (0, 500ms]", g)
		}
	}
	for _, g := range second {
		if g <= 0 || g > time.Second+tol {
			t.Fatalf("a second gap of %s lies outside (0, 1s]", g)
		}
	}
	u1, o1 := spread(first, 125*time.Millisecond, 375*time.Millisecond)
	u2, o2 := spread(second, 250*time.Millisecond, 750*time.Millisecond)
	if u1 < 0.10 || o1 < 0.10 || u2 < 0.10 || o2 < 0.10 {
		t.Errorf("the gaps are not spread over their ranges: first under a quarter %.2f over three quarters %.2f; second %.2f %.2f (want at least a tenth each)", u1, o1, u2, o2)
	}
	if got := rep.retryCount(WirePut); got != 2*n {
		t.Errorf("the reporter counted %d put retries, want %d", got, 2*n)
	}
	if got := rep.request(WirePut, ClassOK); got != n {
		t.Errorf("the reporter counted %d ok puts, want %d", got, n)
	}
	if got := rep.request(WirePut, ClassServer); got != 2*n {
		t.Errorf("the reporter counted %d server-refused puts, want %d", got, 2*n)
	}
	if got := rep.runs["RUN-PIN4"]; got != 3*n {
		t.Errorf("the reporter attributed %d requests to the testrun stamp, want %d", got, 3*n)
	}
	t.Logf("200 puts on their third attempt; first gap under 125ms %.2f over 375ms %.2f; second gap under 250ms %.2f over 750ms %.2f; retries reported %d",
		u1, o1, u2, o2, rep.retryCount(WirePut))
}

// TestTheDryBucketEndsTheOpSlow: the SDK's retry token bucket is kept (500
// tokens, 14 a retry, a refund for the retry that succeeded): two failures
// on every PUT cost 14 net a key, so a storm of 200 keys drains it at the
// 36th — the rest answer ErrSlow of class throttled (the SDK's
// RetryQuotaExceededError, "classified slow" by the design), never a 500.
func TestTheDryBucketEndsTheOpSlow(t *testing.T) {
	// The backoff is the test's to shorten: the bucket's law is the token
	// count, not the wait. One put at a time, so the drain is legible.
	tuneRetryer(t, func(o *retry.StandardOptions) { o.BaseDelay = time.Millisecond })
	st, fake := openFake(t, OpenOptions{})
	fake.Fail = failPuts(2, http.StatusServiceUnavailable, "")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	landed, slow := 0, 0
	for i := 0; i < 200; i++ {
		_, err := st.Put(ctx, fmt.Sprintf("dry/%d.json", i), strings.NewReader("x"))
		var se *SlowError
		switch {
		case err == nil:
			landed++
		case errors.As(err, &se) && se.Class == ClassThrottled:
			slow++
		default:
			t.Fatalf("put %d answered %v, want landed or ErrSlow of class throttled", i, err)
		}
	}
	if landed == 0 || landed >= 200 {
		t.Errorf("%d of 200 landed, want the bucket to drain after the first keys", landed)
	}
	if slow != 200-landed {
		t.Errorf("%d landed and %d slow, want the two to cover the 200", landed, slow)
	}
	t.Logf("%d landed on their third attempt, %d answered ErrSlow (throttled) on the dry bucket", landed, slow)
}

// TestPin4AThrottlingAnswerBacksOffFromOneSecond: the first attempt answers
// 503 with the SlowDown code — the gap before the retry lies in (0, 1s],
// and past 500ms for some (the throttle class starts at 1s, not 500ms).
func TestPin4AThrottlingAnswerBacksOffFromOneSecond(t *testing.T) {
	st, fake := openFake(t, OpenOptions{})
	fake.Fail = failPuts(1, http.StatusServiceUnavailable, "SlowDown")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	const n = 60
	if err := putMany(ctx, st, "pin4b", n, 30); err != nil {
		t.Fatalf("a put did not land on its second attempt: %v", err)
	}
	var gaps []time.Duration
	over500 := 0
	for w := 0; w < 30; w++ {
		for i := 0; i < workerCount(n, 30, w); i++ {
			g := fake.Gaps("PUT", "/testorama/"+keyOfWorker("pin4b", n, 30, w, i))
			if len(g) != 1 {
				t.Fatalf("want one gap, got %d", len(g))
			}
			if g[0] <= 0 || g[0] > time.Second+100*time.Millisecond {
				t.Fatalf("a throttle gap of %s lies outside (0, 1s]", g[0])
			}
			if g[0] > 500*time.Millisecond {
				over500++
			}
			gaps = append(gaps, g[0])
		}
	}
	if over500 == 0 {
		t.Errorf("no throttle gap passed 500ms: the backoff ran from the 500ms base, not the throttle class's 1s (gaps %v)", gaps[:10])
	}
	t.Logf("%d throttle gaps in (0, 1s], %d of them over 500ms", len(gaps), over500)
}

// TestPin5TheBudgetEndsAHungRequest: the backend accepts a DELETE and never
// answers (ten seconds) — the call answers ErrSlow of class timeout within
// four budgets plus the backoffs, the backend counted four attempts, and
// the error never claims the caller's deadline. The delete budget is scaled
// to 1s here (the table's 10s is pinned in TestTheBudgetTable); the
// arithmetic is the design's: four budgets plus three backoffs.
// Mutant: the budget removed, the call waits the backend out.
func TestPin5TheBudgetEndsAHungRequest(t *testing.T) {
	st, fake := openFake(t, OpenOptions{})
	st.wire.budgets.del = time.Second
	fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodDelete {
			return 10 * time.Second
		}
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rep := newCountingReporter()
	st.wire.report.set(rep)
	start := time.Now()
	err := st.Delete(ctx, "pin5/gone.json")
	took := time.Since(start)
	var slow *SlowError
	if !errors.Is(err, ErrSlow) || !errors.As(err, &slow) {
		t.Fatalf("a hung DELETE answered %v after %s, want ErrSlow", err, took)
	}
	if slow.Class != ClassTimeout || Classify(err) != ClassTimeout {
		t.Errorf("the class = %q / %q, want timeout", slow.Class, Classify(err))
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("the budget's verdict claims the caller's deadline")
	}
	if took > 4*time.Second+3500*time.Millisecond {
		t.Errorf("the call took %s, want at most four budgets plus the backoffs (about 7.5s at a 1s budget)", took)
	}
	if a := fake.Attempts("DELETE", "/testorama/pin5/gone.json"); a != 4 {
		t.Errorf("the backend counted %d DELETE attempts, want 4 (the configured attempts)", a)
	}
	if got := rep.request(WireDelete, ClassTimeout); got != 4 {
		t.Errorf("the reporter counted %d timed-out deletes, want 4", got)
	}
	t.Logf("the hung DELETE answered %v after %s, four attempts", err, took)
}

// TestPin5ACancelledCallerIsNeverRetried: the caller's context is cancelled
// while a PUT is in flight (the backend holds it three seconds) — the call
// returns the caller's context error within milliseconds and the backend
// counted exactly one attempt for that key. Mutant: the cancel retried,
// the backend counts two.
func TestPin5ACancelledCallerIsNeverRetried(t *testing.T) {
	st, fake := openFake(t, OpenOptions{})
	fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodPut {
			return 3 * time.Second
		}
		return 0
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errc := make(chan error, 1)
	go func() {
		_, err := st.Put(ctx, "pin5/cancelled.json", strings.NewReader("x"))
		errc <- err
	}()
	// Cancel once the backend holds the PUT.
	deadline := time.Now().Add(5 * time.Second)
	for fake.Held() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the backend never held the PUT")
		}
		time.Sleep(2 * time.Millisecond)
	}
	start := time.Now()
	cancel()
	err := <-errc
	took := time.Since(start)
	if !errors.Is(err, context.Canceled) || errors.Unwrap(err) != nil {
		t.Errorf("a cancelled caller got %v, want its own context.Canceled unwrapped of every verdict", err)
	}
	if took > 500*time.Millisecond {
		t.Errorf("the call returned %s after the cancel, want milliseconds", took)
	}
	if errors.Is(err, ErrBusy) || errors.Is(err, ErrSlow) {
		t.Errorf("a cancelled caller got a verdict: %v", err)
	}
	// No retry reached the backend after the cancel either.
	time.Sleep(300 * time.Millisecond)
	if a := fake.Attempts("PUT", "/testorama/pin5/cancelled.json"); a != 1 {
		t.Errorf("the backend counted %d attempts for the key, want 1", a)
	}
	t.Logf("the cancelled PUT returned %v %s after the cancel; one attempt", err, took)
}

// TestTheBudgetTable pins the per-attempt budgets (design section 2): a
// 16 MiB object uploaded as one PUT has 46s (30 plus 16), an 8 MiB part 38,
// HEAD and DELETE 10, the multipart's control POSTs 30, a LIST page 60, a
// GET of an object none on its context (the transport's 30s
// response-header timeout is its first byte's bound).
func TestTheBudgetTable(t *testing.T) {
	b := defaultWireBudgets
	for _, tc := range []struct {
		method string
		length int64
		list   bool
		want   time.Duration
	}{
		{http.MethodPut, 16 * MiB, false, 46 * time.Second},
		{http.MethodPut, 8 * MiB, false, 38 * time.Second},
		{http.MethodPut, 0, false, 30 * time.Second},
		{http.MethodPut, 8*MiB + 1, false, 39 * time.Second},
		{http.MethodHead, 0, false, 10 * time.Second},
		{http.MethodDelete, 0, false, 10 * time.Second},
		{http.MethodPost, 0, false, 30 * time.Second},
		{http.MethodGet, 0, true, 60 * time.Second},
		{http.MethodGet, 0, false, 0},
	} {
		if got := b.budgetFor(tc.method, tc.length, tc.list); got != tc.want {
			t.Errorf("budget(%s, %d, list=%v) = %s, want %s", tc.method, tc.length, tc.list, got, tc.want)
		}
	}
	st, _ := openFake(t, OpenOptions{})
	inner, ok := st.wire.inner.(*awshttp.BuildableClient)
	if !ok {
		t.Fatalf("the inner client is %T, want the SDK's BuildableClient", st.wire.inner)
	}
	if got := inner.GetTransport().ResponseHeaderTimeout; got != ResponseHeaderTimeout {
		t.Errorf("the transport's ResponseHeaderTimeout = %s, want %s", got, ResponseHeaderTimeout)
	}
	// The configured retryer, not the ambient one.
	r := newRetryer()
	if r.MaxAttempts() != RetryAttempts || RetryAttempts != 4 {
		t.Errorf("MaxAttempts = %d, want 4", r.MaxAttempts())
	}
	if d, err := r.RetryDelay(1, errors.New("x")); err != nil || d < 0 || d > RetryBaseDelay {
		t.Errorf("the first backoff %s lies outside (0, %s]", d, RetryBaseDelay)
	}
	if r.IsErrorRetryable(&BusyError{}) {
		t.Errorf("the retryer would retry the gate's ErrBusy")
	}
	if r.IsErrorRetryable(fmt.Errorf("storage: put %q: %w", "k", &BusyError{})) {
		t.Errorf("the retryer would retry a wrapped ErrBusy")
	}
	if !r.IsErrorRetryable(&budgetError{class: "delete", budget: time.Second}) {
		t.Errorf("the retryer would not retry a budget timeout")
	}
	canceled := &smithy.CanceledError{Err: context.Canceled}
	if r.IsErrorRetryable(canceled) {
		t.Errorf("the retryer would retry a cancelled caller")
	}
	if r.IsErrorRetryable(errors.New("a plain 400-class failure")) {
		t.Errorf("the retryer would retry an unclassified error")
	}
}

// TestClassifyNamesTheEightClasses: Classify's vocabulary — busy, timeout,
// throttled, server, client, not_found, canceled, other — over the SDK's
// error shapes and the module's own.
func TestClassifyNamesTheEightClasses(t *testing.T) {
	statusErr := func(code int, apiCode string) error {
		return &smithy.OperationError{ServiceID: "S3", OperationName: "PutObject", Err: &awshttp.ResponseError{
			ResponseError: &smithyhttp.ResponseError{
				Response: &smithyhttp.Response{Response: &http.Response{StatusCode: code}},
				Err:      &smithy.GenericAPIError{Code: apiCode},
			},
		}}
	}
	for _, tc := range []struct {
		err  error
		want string
	}{
		{nil, ClassOK},
		{&BusyError{}, ClassBusy},
		{fmt.Errorf("storage: s3 put %q: %w", "k", &BusyError{}), ClassBusy},
		{&SlowError{Class: ClassTimeout, Err: &budgetError{class: "put", budget: time.Second}}, ClassTimeout},
		{&budgetError{class: "put", budget: time.Second, cause: context.DeadlineExceeded}, ClassTimeout},
		{&retry.MaxAttemptsError{Attempt: 4, Err: &budgetError{class: "delete", budget: time.Second}}, ClassTimeout},
		{context.Canceled, ClassCanceled},
		{&smithy.CanceledError{Err: context.Canceled}, ClassCanceled},
		{context.DeadlineExceeded, ClassCanceled},
		{statusErr(503, "SlowDown"), ClassThrottled},
		{statusErr(503, "RequestLimitExceeded"), ClassThrottled},
		{statusErr(429, "TooManyRequests"), ClassThrottled},
		{statusErr(400, "RequestTimeout"), ClassTimeout},
		{statusErr(503, "InternalError"), ClassServer},
		{statusErr(500, "InternalError"), ClassServer},
		{statusErr(504, ""), ClassServer},
		{statusErr(403, "AccessDenied"), ClassClient},
		{statusErr(400, "InvalidRequest"), ClassClient},
		{statusErr(404, "NoSuchKey"), ClassNotFound},
		{ErrNotFound, ClassNotFound},
		{fmt.Errorf("storage: s3 get %q: %w", "k", ErrNotFound), ClassNotFound},
		{errors.New("something else"), ClassOther},
		{&url.Error{Op: "Put", URL: "http://x", Err: &budgetError{class: "put", budget: time.Second}}, ClassTimeout},
	} {
		if got := Classify(tc.err); got != tc.want {
			t.Errorf("Classify(%v) = %q, want %q", tc.err, got, tc.want)
		}
	}
}

// TestVerdictUnwrapsTheCallersContext pins (*S3).verdict's law: a cancelled
// or expired caller context gets its own context error, never a verdict;
// the gate's refusal is ErrBusy naming the key; the terminal retry failure
// is ErrSlow with its class; a plain failure keeps its operation context.
func TestVerdictUnwrapsTheCallersContext(t *testing.T) {
	st, _ := openFake(t, OpenOptions{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := st.verdict(ctx, "put", "k", &BusyError{}); !errors.Is(got, context.Canceled) || errors.Unwrap(got) != nil {
		t.Errorf("a cancelled caller with a busy cause got %v, want context.Canceled", got)
	}
	if got := st.verdict(ctx, "put", "k", &retry.MaxAttemptsError{Err: errors.New("x")}); !errors.Is(got, context.Canceled) || errors.Unwrap(got) != nil {
		t.Errorf("a cancelled caller with a slow cause got %v, want context.Canceled", got)
	}
	live := context.Background()
	busy := st.verdict(live, "put", "k.json", &BusyError{Wait: 2 * time.Second, Inflight: 8, Limit: 8})
	if !errors.Is(busy, ErrBusy) || !strings.Contains(busy.Error(), `"k.json"`) || !strings.Contains(busy.Error(), "2s") {
		t.Errorf("the busy verdict = %v, want ErrBusy naming the key and the wait", busy)
	}
	slow := st.verdict(live, "delete", "k.json", &retry.MaxAttemptsError{Attempt: 4, Err: &budgetError{class: "delete", budget: time.Second}})
	var se *SlowError
	if !errors.Is(slow, ErrSlow) || !errors.As(slow, &se) || se.Class != ClassTimeout || !strings.Contains(slow.Error(), `"k.json"`) {
		t.Errorf("the slow verdict = %v, want ErrSlow of class timeout naming the key", slow)
	}
	plain := st.verdict(live, "get", "k.json", errors.New("boom"))
	if !strings.Contains(plain.Error(), `storage: s3 get "k.json": boom`) || errors.Is(plain, ErrSlow) || errors.Is(plain, ErrBusy) {
		t.Errorf("the plain verdict = %v, want the operation context and no verdict", plain)
	}
}

// TestTheStampsRideTheContext: the testrun stamp and the batch tally are
// read back from a derived context and absent from an unstamped one; the
// tally counts concurrently.
func TestTheStampsRideTheContext(t *testing.T) {
	ctx := WithTestRun(context.Background(), "RUN-ABC1234")
	if TestRunFrom(ctx) != "RUN-ABC1234" || TestRunFrom(context.Background()) != "" {
		t.Errorf("the testrun stamp does not ride the context")
	}
	bctx, tally := WithBatchTally(ctx)
	if BatchTallyFrom(bctx) != tally || BatchTallyFrom(ctx) != nil {
		t.Errorf("the batch tally does not ride the context")
	}
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tally.Add(1, 100)
		}()
	}
	wg.Wait()
	if o, b := tally.Snapshot(); o != 50 || b != 5000 {
		t.Errorf("tally = %d objects %d bytes, want 50 5000", o, b)
	}
}
