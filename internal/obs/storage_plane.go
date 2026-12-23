package obs

// storage_plane.go — the storage backpressure's wire plane and its WARN
// (openspec add-storage-backpressure, design section 4). *Metrics implements
// storage.WireReporter, the interface the S3 transport reports through
// (storage must not import obs); WireStorageMetrics hands the reporter to
// the S3 backend under a store. THE WARN: per S3 method, a window of the
// minute's samples (time, latency, testrun), evaluated lazily at its
// boundary by the next request — no goroutine — and ONE line per method per
// window when the p95 of at least 20 requests exceeds the threshold.

import (
	"log/slog"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/storage"
)

// The WARN window's laws: a wall-clock minute, at least this many requests,
// and the latency ring's capacity (the most recent samples the p95 reads
// when a minute overflows it; the request and run counts cover the whole
// window).
const (
	s3WindowSpan       = time.Minute
	s3WindowMinRequest = 20
	s3WindowRingCap    = 4096
)

// storagePlane is the wire plane's state behind one mutex: the threshold,
// the clock and the per-method windows. Set once at the server's
// construction (before the first request) by the setters below.
type storagePlane struct {
	mu        sync.Mutex
	threshold time.Duration // 0: the WARN is off
	now       func() time.Time
	log       *slog.Logger
	windows   map[string]*s3Window
}

func (p *storagePlane) init() {
	p.now = time.Now
	p.windows = map[string]*s3Window{}
}

// SetStorageSlowThreshold sets the S3 p95 latency that draws the one-minute
// WARN ([storage] slow_p95_ms); 0 turns the WARN off. Call before the first
// request. Nil-safe.
func (m *Metrics) SetStorageSlowThreshold(ms int) {
	if m == nil {
		return
	}
	m.storagePlane.mu.Lock()
	if ms <= 0 {
		m.storagePlane.threshold = 0
	} else {
		m.storagePlane.threshold = time.Duration(ms) * time.Millisecond
	}
	m.storagePlane.mu.Unlock()
}

// SetStorageClock sets the WARN window's clock (the tests' fake time).
// Call before the first request. Nil-safe.
func (m *Metrics) SetStorageClock(now func() time.Time) {
	if m == nil || now == nil {
		return
	}
	m.storagePlane.mu.Lock()
	m.storagePlane.now = now
	m.storagePlane.mu.Unlock()
}

// SetStorageLogger sets the WARN's logger (a test captures it); the default
// is slog's. Nil-safe.
func (m *Metrics) SetStorageLogger(l *slog.Logger) {
	if m == nil {
		return
	}
	m.storagePlane.mu.Lock()
	m.storagePlane.log = l
	m.storagePlane.mu.Unlock()
}

// WireStorageMetrics hands the S3 backend under st (every wrapper walked;
// nil for the fs backend and bare constructors) its wire reporter.
func WireStorageMetrics(st storage.Storage, m *Metrics) {
	storage.SetWireReporter(st, m)
}

// S3Request records one wire request's end (storage.WireReporter): the
// method's counter with its outcome, its latency on the duration histogram
// and a sample in the method's WARN window. A request refused at the gate
// (class busy) never reached the backend: it counts on the counter alone —
// its wait says nothing about the backend's speed.
func (m *Metrics) S3Request(method, outcome string, latency time.Duration, testRun string) {
	if m == nil {
		return
	}
	m.StorageS3Requests.Inc(method, outcome)
	if outcome == storage.ClassBusy {
		return
	}
	m.StorageS3Duration.Observe(latency.Seconds(), method)
	m.storagePlane.sample(method, latency, testRun)
}

// S3Retries records the retries one SDK call made (storage.WireReporter).
func (m *Metrics) S3Retries(method string, retries int) {
	if m == nil || retries <= 0 {
		return
	}
	m.StorageS3Retries.Add(float64(retries), method)
}

// S3Inflight sets a class's in-flight gauge (storage.WireReporter).
func (m *Metrics) S3Inflight(class string, n int64) {
	if m == nil {
		return
	}
	m.StorageS3Inflight.Set(float64(n), class)
}

// sample adds one request to its method's window, evaluating the window
// that just closed first when the request opens a new minute.
func (p *storagePlane) sample(method string, latency time.Duration, run string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	minute := now.Truncate(s3WindowSpan)
	w := p.windows[method]
	if w == nil {
		w = &s3Window{start: minute, runs: map[string]int{}}
		p.windows[method] = w
	}
	if !minute.Equal(w.start) {
		p.evaluate(method, w)
		w.reset(minute)
	}
	w.add(latency, run)
}

// evaluate is THE WARN's law for one closed window: at least the minimum
// requests, the p95 over the threshold, one line with its keys.
func (p *storagePlane) evaluate(method string, w *s3Window) {
	if p.threshold <= 0 || w.n < s3WindowMinRequest {
		return
	}
	p95 := w.percentile(0.95)
	if p95 <= p.threshold {
		return
	}
	log := p.log
	if log == nil {
		log = slog.Default()
	}
	log.Warn("storage: s3 "+method+" p95 over threshold",
		"backend", "s3", "op", method,
		"p95Ms", p95.Milliseconds(), "thresholdMs", p.threshold.Milliseconds(),
		"window", w.start.Format(time.RFC3339),
		"requests", w.n, "testRun", w.maxRun, "runs", len(w.runs))
}

// s3Window is one S3 method's current minute: every request counted, the
// most recent ringCap latencies kept for the p95, and the stamped testruns
// counted so the line can name the run with the most requests.
type s3Window struct {
	start  time.Time
	n      int
	ring   []time.Duration
	runs   map[string]int
	maxRun string
	maxN   int
}

func (w *s3Window) reset(start time.Time) {
	w.start = start
	w.n = 0
	w.ring = w.ring[:0]
	w.runs = map[string]int{}
	w.maxRun, w.maxN = "", 0
}

func (w *s3Window) add(latency time.Duration, run string) {
	w.n++
	if len(w.ring) < s3WindowRingCap {
		w.ring = append(w.ring, latency)
	} else {
		// Full: overwrite the oldest sample (the count before this one, modulo the capacity).
		w.ring[(w.n-1)%s3WindowRingCap] = latency
	}
	if run == "" {
		return
	}
	n := w.runs[run] + 1
	w.runs[run] = n
	if n > w.maxN {
		w.maxRun, w.maxN = run, n
	}
}

// percentile answers the q-quantile of the window's kept latencies: the
// ceil(q x n)-th, 1-based.
func (w *s3Window) percentile(q float64) time.Duration {
	if len(w.ring) == 0 {
		return 0
	}
	sorted := append([]time.Duration(nil), w.ring...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	idx := int(math.Ceil(q * float64(len(sorted))))
	if idx < 1 {
		idx = 1
	}
	if idx > len(sorted) {
		idx = len(sorted)
	}
	return sorted[idx-1]
}
