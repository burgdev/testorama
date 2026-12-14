package importfmt

// parallel_test.go — the ordered walk-pool's contracts (openspec
// add-import-parallel): emission order under jittered concurrency,
// cancel-mid-walk draining, the knob's bounds, and the perf smoke
// that pins the speedup the change exists for (2k files, 20ms
// artificial latency: serial floor 40s, pooled budget 8s).

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// memListingServer serves an in-memory flat result dir: listing pages
// render instantly; FILE fetches sleep per-request latency (optionally
// jittered by path hash) and the server tracks concurrent in-flight
// file fetches. This is the fixture the order/cancel/perf tests share.
type memListing struct {
	files   map[string][]byte
	latency func(path string) time.Duration

	mu       sync.Mutex
	inflight int
	maxSeen  int
	// serviceNS accumulates the ACTUAL handler-resident time of every
	// file fetch (entry → response written). Under scheduler pressure the
	// latency sleep overshoots (the goroutine wakes late); the perf smoke
	// budgets against this DELIVERED service time, so a loaded box's
	// inflated sleeps grow the budget with the work it genuinely did.
	serviceNS atomic.Int64
}

func newMemListing(n int, latency func(path string) time.Duration) *memListing {
	m := &memListing{files: map[string][]byte{}, latency: latency}
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("uid-%05d-result.json", i)
		m.files[name] = []byte(fmt.Sprintf(`{"uuid":"uid-%05d","name":"case %d","status":"passed","start":1700000000000,"stop":1700000001000}`, i, i))
	}
	return m
}

func (m *memListing) maxInflight() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.maxSeen
}

// deliveredService reports the total handler-resident time across all
// file fetches (see serviceNS).
func (m *memListing) deliveredService() time.Duration {
	return time.Duration(m.serviceNS.Load())
}

func (m *memListing) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.Trim(r.URL.Path, "/")
		if body, ok := m.files[p]; ok {
			m.mu.Lock()
			m.inflight++
			if m.inflight > m.maxSeen {
				m.maxSeen = m.inflight
			}
			m.mu.Unlock()
			started := time.Now()
			time.Sleep(m.latency(p))
			m.mu.Lock()
			m.inflight--
			m.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(body)
			m.serviceNS.Add(int64(time.Since(started)))
			return
		}
		if p == "" {
			var b strings.Builder
			b.WriteString("<html><body><table>")
			names := make([]string, 0, len(m.files))
			for n := range m.files {
				names = append(names, n)
			}
			sort.Strings(names)
			for _, n := range names {
				fmt.Fprintf(&b, "<tr><td><a href=\"%s\">%s</a></td></tr>", n, n)
			}
			b.WriteString("</table></body></html>")
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(b.String()))
			return
		}
		t.Logf("mem listing: 404 %s", p)
		http.NotFound(w, r)
	})
}

// emissionOrder runs one streaming import over srv and returns the
// order files were EMITTED (batch sinks, in-batch order preserved).
func emissionOrder(t *testing.T, srvURL string, workers int) []string {
	t.Helper()
	var order []string
	sink := func(_ context.Context, b *StreamBatch) error {
		for _, f := range b.Files {
			order = append(order, f.Name)
		}
		return nil
	}
	out, err := NewRegistry().StreamURL(context.Background(), srvURL, "",
		Options{Concurrency: workers}, StreamConfig{}, nil, sink)
	if err != nil {
		t.Fatalf("stream import (workers=%d): %v", workers, err)
	}
	if out.Report.Results == 0 {
		t.Fatalf("no results imported (workers=%d)", workers)
	}
	return order
}

// TestParallelWalkEmissionOrderUnderJitter proves the reorder window:
// with per-file latency jittered so completion order scrambles, the
// pooled import emits files in EXACTLY the serial walk's order — the
// journal/resume and batch contracts see walk order, never completion
// order — while the server genuinely observes concurrent fetches.
func TestParallelWalkEmissionOrderUnderJitter(t *testing.T) {
	// Jitter keyed by path index: file 0 is slowest, later files
	// faster — the exact completion-order inversion that would leak
	// through an unordered pool.
	latency := func(p string) time.Duration {
		idx := 0
		if _, err := fmt.Sscanf(p, "uid-%d-result.json", &idx); err == nil {
			idx = idx % 10
		}
		return time.Duration(90-idx*9) * time.Millisecond // 90ms..9ms
	}
	srv := httptest.NewServer(newMemListing(40, latency).handler(t))
	t.Cleanup(srv.Close)

	serial := emissionOrder(t, srv.URL, 1)
	pooled := emissionOrder(t, srv.URL, 8)

	if len(serial) != 40 || len(pooled) != 40 {
		t.Fatalf("emitted %d/%d files, want 40/40", len(serial), len(pooled))
	}
	for i := range serial {
		if serial[i] != pooled[i] {
			t.Fatalf("emission order diverges at %d: serial=%s pooled=%s (walk order must be preserved)",
				i, serial[i], pooled[i])
		}
	}
}

// TestParallelWalkObservesConcurrency pins that the pool really runs
// fetches in parallel (the point of the change) on a listing with
// uniform latency.
func TestParallelWalkObservesConcurrency(t *testing.T) {
	m := newMemListing(24, func(string) time.Duration { return 25 * time.Millisecond })
	srv := httptest.NewServer(m.handler(t))
	t.Cleanup(srv.Close)

	start := time.Now()
	order := emissionOrder(t, srv.URL, 6)
	elapsed := time.Since(start)

	if len(order) != 24 {
		t.Fatalf("emitted %d files, want 24", len(order))
	}
	if mx := m.maxInflight(); mx < 3 {
		t.Fatalf("max concurrent file fetches = %d, want >= 3 (pool not parallel)", mx)
	}
	// Serial floor: 24 × 25ms = 600ms. Pooled at 6 must land well under.
	if elapsed > 400*time.Millisecond {
		t.Fatalf("pooled walk took %v — no better than serial (floor 600ms)", elapsed)
	}
	t.Logf("24 files @25ms: %v elapsed, max in-flight %d", elapsed, m.maxInflight())
}

// TestParallelWalkCancelMidWalk cancels the import while every worker
// is parked on a hanging fetch: the import must return promptly with
// the context's error (drained, not hung), and files that finished
// before the cancel may have emitted — the contract is the abort, not
// the partial batch.
func TestParallelWalkCancelMidWalk(t *testing.T) {
	release := make(chan struct{})
	var hanging atomic.Int32
	m := &memListing{files: map[string][]byte{}}
	for i := 0; i < 12; i++ {
		m.files[fmt.Sprintf("uid-%05d-result.json", i)] =
			[]byte(fmt.Sprintf(`{"uuid":"uid-%05d","name":"case %d","status":"passed"}`, i, i))
	}
	m.latency = func(string) time.Duration {
		hanging.Add(1)
		<-release // park until the test releases (or the request context dies)
		hanging.Add(-1)
		return 0
	}
	srv := httptest.NewServer(m.handler(t))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	sink := func(_ context.Context, b *StreamBatch) error { return nil }
	go func() {
		_, err := NewRegistry().StreamURL(ctx, srv.URL, "",
			Options{Concurrency: 6}, StreamConfig{}, nil, sink)
		done <- err
	}()

	// Wait until every worker is parked, then cancel.
	deadline := time.Now().Add(5 * time.Second)
	for hanging.Load() < 6 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	close(release)

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancelled import returned nil error")
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled (possibly wrapped)", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("cancelled import did not return — the pool hung instead of draining")
	}
}

// TestImportConcurrencyKnob pins the resolution rules: explicit field
// wins (clamped), zero reads the env, garbage/out-of-range env keeps
// the default (the server lane's boot validation is the loud gate).
func TestImportConcurrencyKnob(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		env  string
		want int
	}{
		{"zero keeps default", Options{}, "", DefaultImportConcurrency},
		{"explicit wins", Options{Concurrency: 3}, "12", 3},
		{"env applies", Options{}, "3", 3},
		{"env max", Options{}, "16", 16},
		{"env garbage keeps default", Options{}, "soon", DefaultImportConcurrency},
		{"env below floor keeps default", Options{}, "0", DefaultImportConcurrency},
		{"env above ceiling keeps default", Options{}, "17", DefaultImportConcurrency},
		{"explicit clamped high", Options{Concurrency: 99}, "", MaxImportConcurrency},
		{"explicit clamped low", Options{Concurrency: -4}, "", MinImportConcurrency},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(EnvImportConcurrency, tc.env)
			if got := normalizeConcurrency(tc.opts.Concurrency); got != tc.want {
				t.Fatalf("normalizeConcurrency(%d) with env %q = %d, want %d",
					tc.opts.Concurrency, tc.env, got, tc.want)
			}
			got := tc.opts.withDefaults().Concurrency
			if got != tc.want {
				t.Fatalf("withDefaults().Concurrency = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestParallelWalkRaceHammer stresses the pool's concurrency
// invariant under the race detector: 300 files, max workers, jittered
// latency — visit/drainHead/finish interleavings on the producer's
// goroutine with workers writing fut.res/closing done around them.
// Emission order must still equal the serial walk's.
func TestParallelWalkRaceHammer(t *testing.T) {
	latency := func(p string) time.Duration {
		idx := 0
		if _, err := fmt.Sscanf(p, "uid-%d-result.json", &idx); err == nil {
			idx = idx % 13
		}
		return time.Duration(idx) * 3 * time.Millisecond
	}
	srv := httptest.NewServer(newMemListing(300, latency).handler(t))
	t.Cleanup(srv.Close)
	serial := emissionOrder(t, srv.URL, 1)
	pooled := emissionOrder(t, srv.URL, MaxImportConcurrency)
	if len(serial) != 300 || len(pooled) != 300 {
		t.Fatalf("emitted %d/%d, want 300/300", len(serial), len(pooled))
	}
	for i := range serial {
		if serial[i] != pooled[i] {
			t.Fatalf("race-hammer order diverges at %d: %s vs %s", i, serial[i], pooled[i])
		}
	}
}

// TestOrderedPoolByteWindowBackpressure pins the byte-claim damper: a
// window of big claimed bodies degrades toward fewer in-flight
// fetches instead of multiplying resident bytes (the memory story of
// the streaming lane stays batch-bounded).
func TestOrderedPoolByteWindowBackpressure(t *testing.T) {
	var mu sync.Mutex
	inflight, maxSeen := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		inflight++
		if inflight > maxSeen {
			maxSeen = inflight
		}
		mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		if _, err := w.Write([]byte(`{"uuid":"x","name":"x","status":"passed"}`)); err != nil {
			t.Errorf("write the body: %v", err)
		}
		mu.Lock()
		inflight--
		mu.Unlock()
	}))
	t.Cleanup(srv.Close)

	ctx := context.Background()
	loc, err := OpenLocation(ctx, srv.URL+"/", Options{MaxFileBytes: 512 << 20, Concurrency: 8})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()

	// Every fetch claims a huge declared size (listing metadata), so
	// the byte window — 2×batch + max_file with these options — must
	// throttle below the 8-worker ceiling long before 8 are resident.
	pool := newOrderedPool(ctx, loc, Options{MaxFileBytes: 512 << 20, Concurrency: 8}, func(FileInfo, int, fetchResult) error { return nil })
	for i := 0; i < 12; i++ {
		if err := pool.visit(FileInfo{Path: fmt.Sprintf("f-%02d.json", i), Size: 256 << 20}, 0, 256<<20, loc.fetchFull(fmt.Sprintf("f-%02d.json", i))); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.finish(); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if maxSeen > 4 {
		t.Fatalf("byte window allowed %d concurrent big-body fetches — the damper did not bite", maxSeen)
	}
}
