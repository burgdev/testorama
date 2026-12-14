package plugin

// dispatch_test.go — the transform dispatcher (slice 2a): bounded
// admission, per-plugin backpressure, dead-letter accounting, graceful
// drain. Runs against the REAL testplugin subprocess (hang mode = a
// plugin that answers the handshake then never replies).

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// newHungDispatcher builds a started host over one hang-mode plugin plus
// a tight dispatcher (queue 1, fast admission timeout) and returns both.
func newHungDispatcher(t *testing.T, fail FailPolicyName, timeout time.Duration) (*Host, *TransformDispatcher) {
	t.Helper()
	manifest := strings.Replace(testPluginManifest, "fail: fail-open", "fail: "+string(fail), 1)
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {
			Env:     map[string]string{"TESTPLUGIN_MODE": "hang"},
			Timeout: timeout,
		},
	}, func(root string) {
		writePlugin(t, root, "tp", manifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start (hang mode completes the handshake): %v", err)
	}
	d := NewTransformDispatcher(h, TransformDispatcherOptions{
		QueuePerPlugin: 1,
		MaxInFlight:    4,
		EnqueueTimeout: 50 * time.Millisecond,
		DrainTimeout:   5 * time.Second,
	}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })
	return h, d
}

// applyAsync runs one Apply on its own goroutine reporting over a
// dedicated buffered channel — no shared slice writes from goroutines.
func applyAsync(hook Transform, name string) <-chan error {
	ch := make(chan error, 1)
	go func() {
		ch <- hook.Apply(context.Background(), []model.Result{{Name: name}})
	}()
	return ch
}

// TestDispatchBoundedNotBlocking: against a hung plugin every Apply
// returns within its budget — wire calls time out, excess jobs DROP fast
// (per-plugin backpressure) — and nothing waits unbounded. The drop is a
// typed ErrDropped the seam maps through the fail policy.
func TestDispatchBoundedNotBlocking(t *testing.T) {
	_, d := newHungDispatcher(t, FailOpen, 200*time.Millisecond)
	hooks := d.TransformHooks()
	if len(hooks) != 1 {
		t.Fatalf("hooks: %d", len(hooks))
	}

	// Sequential calls: each bounded by the per-call budget (timeout),
	// never a hang. The breaker opens after the third; after that the
	// error is the typed circuit-open, still immediate.
	for i := 0; i < 3; i++ {
		start := time.Now()
		err := hooks[0].Apply(context.Background(), []model.Result{{Name: "r"}})
		el := time.Since(start)
		if err == nil {
			t.Fatalf("call %d: hung plugin must not succeed", i)
		}
		if el > 2*time.Second {
			t.Fatalf("call %d blocked %s — dispatch must bound the wait", i, el)
		}
		var te *TimeoutError
		if !errors.As(err, &te) {
			t.Fatalf("call %d: want TimeoutError, got %T %v", i, err, err)
		}
	}
	// The breaker's kill and the disable land asynchronously — wait for
	// the settled state, then the typed refusal is deterministic.
	waitUntil(t, 5*time.Second, func() bool {
		return d.host.Statuses()[0].State == StateDisabled
	}, "timeout circuit to open")
	start := time.Now()
	err := hooks[0].Apply(context.Background(), []model.Result{{Name: "r"}})
	if el := time.Since(start); el > 2*time.Second {
		t.Fatalf("post-breaker call blocked %s — must fail immediately", el)
	}
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("post-breaker call: want circuit-open, got %T %v", err, err)
	}
}

// TestDispatchQueueFullDrops: with one running + one queued job, the
// third submission drops at admission (queue full) in EnqueueTimeout,
// not the call budget — per-plugin backpressure is what keeps a slow
// plugin from stacking unbounded work.
func TestDispatchQueueFullDrops(t *testing.T) {
	h, d := newHungDispatcher(t, FailOpen, 300*time.Millisecond)
	hook := d.TransformHooks()[0]
	pendingIs := func(n int) bool {
		return h.Statuses()[0].Pending == n
	}

	// Job 1: occupies the worker (~300 ms timeout).
	r1 := applyAsync(hook, "1")
	waitUntil(t, 2*time.Second, func() bool { return pendingIs(1) }, "job 1 admitted")
	// Job 2: fills the queue slot (capacity 1).
	r2 := applyAsync(hook, "2")
	waitUntil(t, 2*time.Second, func() bool { return pendingIs(2) }, "job 2 queued")
	// Job 3: queue full → ErrDropped within the admission budget.
	dropStart := time.Now()
	err3 := hook.Apply(context.Background(), []model.Result{{Name: "3"}})
	dropEl := time.Since(dropStart)
	err1, err2 := <-r1, <-r2

	if !errors.Is(err3, ErrDropped) {
		t.Fatalf("job 3: want ErrDropped, got %T %v", err3, err3)
	}
	if dropEl > 2*time.Second {
		t.Fatalf("drop took %s — admission must bound it near EnqueueTimeout", dropEl)
	}
	for i, err := range map[int]error{1: err1, 2: err2} {
		var te *TimeoutError
		if !errors.As(err, &te) {
			t.Fatalf("job %d: want TimeoutError, got %T %v", i, err, err)
		}
	}
	st := h.Statuses()[0]
	if st.Dropped < 1 {
		t.Fatalf("Dropped counter = %d, want ≥1 (dead-letter accounting)", st.Dropped)
	}
	if st.Pending != 0 {
		t.Fatalf("Pending = %d after all jobs settled, want 0", st.Pending)
	}
}

// TestDispatchFailClosedDrop: a dropped job under a fail-closed plugin
// reports the policy verbatim — the seam (ingest applyChain) turns that
// into a batch rejection; the dispatcher itself stays policy-free.
func TestDispatchFailClosedDrop(t *testing.T) {
	h, d := newHungDispatcher(t, FailClosed, 300*time.Millisecond)
	hook := d.TransformHooks()[0]
	if hook.Policy() != FailClosed {
		t.Fatalf("policy = %q, want fail-closed from manifest", hook.Policy())
	}
	r1 := applyAsync(hook, "1")
	waitUntil(t, 2*time.Second, func() bool { return h.Statuses()[0].Pending == 1 }, "job 1 admitted")
	r2 := applyAsync(hook, "2")
	waitUntil(t, 2*time.Second, func() bool { return h.Statuses()[0].Pending == 2 }, "job 2 queued")
	err3 := hook.Apply(context.Background(), []model.Result{{Name: "3"}})
	// The hung plugin answers the two admitted jobs with their timeouts:
	// the receives are the wait, job 3's drop is the subject.
	for i, r := range []<-chan error{r1, r2} {
		var te *TimeoutError
		if err := <-r; !errors.As(err, &te) {
			t.Errorf("admitted job %d: want the hung plugin's TimeoutError, got %v", i+1, err)
		}
	}
	if !errors.Is(err3, ErrDropped) {
		t.Fatalf("job 3: want ErrDropped under fail-closed, got %v", err3)
	}
}

// TestDispatchHealthyRoundTrip: a healthy plugin round-trips through the
// dispatcher (labels applied, policy live), counters settle at zero and
// nothing is dead-lettered.
func TestDispatchHealthyRoundTrip(t *testing.T) {
	h := newHost(t, nil, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	d := NewTransformDispatcher(h, TransformDispatcherOptions{}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	hook := d.TransformHooks()[0]
	if hook.Kind() != "plugin" || hook.ID() != "testorama.testplugin" || hook.Policy() != FailOpen {
		t.Fatalf("hook metadata: %s %s %s", hook.Kind(), hook.ID(), hook.Policy())
	}
	results := []model.Result{{Name: "r", Source: "r.json"}}
	if err := hook.Apply(context.Background(), results); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if len(results[0].Labels) == 0 || results[0].Labels[0].Name != "plugin" || results[0].Labels[0].Value != "testplugin" {
		t.Fatalf("label not applied: %+v", results[0].Labels)
	}
	if st := h.Statuses()[0]; st.Pending != 0 || st.Dropped != 0 {
		t.Fatalf("counters after healthy round-trip: pending %d dropped %d, want 0/0", st.Pending, st.Dropped)
	}
}

// TestDispatchGracefulDrain: Stop with jobs admitted (one running
// against a hung plugin, one queued) drains both — every waiter gets its
// result — then closes admission; post-stop submissions drop.
func TestDispatchGracefulDrain(t *testing.T) {
	h, d := newHungDispatcher(t, FailOpen, 200*time.Millisecond)
	hook := d.TransformHooks()[0]

	r1 := applyAsync(hook, "1")
	waitUntil(t, 2*time.Second, func() bool { return h.Statuses()[0].Pending == 1 }, "job 1 admitted")
	r2 := applyAsync(hook, "2")
	waitUntil(t, 2*time.Second, func() bool { return h.Statuses()[0].Pending == 2 }, "job 2 queued")

	stopErr := make(chan error, 1)
	go func() { stopErr <- d.Stop(context.Background()) }()
	var te *TimeoutError
	if err := <-r1; !errors.As(err, &te) {
		t.Fatalf("job 1: want TimeoutError, got %T %v", err, err)
	}
	if err := <-r2; !errors.As(err, &te) {
		t.Fatalf("job 2: want TimeoutError, got %T %v", err, err)
	}
	if err := <-stopErr; err != nil {
		t.Fatalf("Stop drain: %v", err)
	}
	if st := h.Statuses()[0]; st.Pending != 0 {
		t.Fatalf("Pending = %d after drain, want 0", st.Pending)
	}
	// Admission is closed: further work dead-letters immediately.
	err := hook.Apply(context.Background(), []model.Result{{Name: "3"}})
	if !errors.Is(err, ErrDropped) {
		t.Fatalf("post-stop Apply: want ErrDropped, got %T %v", err, err)
	}
	if hooks := d.TransformHooks(); len(hooks) != 0 {
		t.Fatalf("stopped dispatcher must expose no hooks, got %d", len(hooks))
	}
	// Stop is idempotent.
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("second Stop: %v", err)
	}
}

// TestDispatchStopTimeoutDeferredReap: a Stop whose drain times out
// returns the deadline error but leaks nothing — the deferred reaper
// closes the lanes once the jobs settle on their own budgets, the
// workers exit, and repeated Stops converge on the same teardown
// (deadline error while reaping is still in flight, nil once done).
func TestDispatchStopTimeoutDeferredReap(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {
			Env:     map[string]string{"TESTPLUGIN_MODE": "hang"},
			Timeout: 700 * time.Millisecond,
		},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	// No t.Cleanup Stop: this test drives Stop itself, including the
	// timeout path (DrainTimeout below the job's call budget).
	d := NewTransformDispatcher(h, TransformDispatcherOptions{
		QueuePerPlugin: 4, MaxInFlight: 4,
		EnqueueTimeout: 100 * time.Millisecond, DrainTimeout: 100 * time.Millisecond,
	}, nil)

	hook := d.TransformHooks()[0]
	r1 := applyAsync(hook, "1")
	waitUntil(t, 2*time.Second, func() bool { return h.Statuses()[0].Pending == 1 }, "job 1 admitted")

	stopErr := make(chan error, 1)
	go func() { stopErr <- d.Stop(context.Background()) }()
	// The job hangs ~700ms > DrainTimeout (100ms): deadline error.
	if err := <-stopErr; err == nil || !strings.Contains(err.Error(), "dispatcher drain") {
		t.Fatalf("Stop during hang: want drain deadline error, got %v", err)
	}
	// While the job is still running, a repeat Stop reports the same
	// still-pending teardown instead of a false nil.
	sctx, scancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer scancel()
	if err := d.Stop(sctx); err == nil {
		t.Fatal("second Stop during deferred drain must not report nil")
	}
	// The job settles on its own budget; the reaper then closes the
	// lanes, reaps the workers and marks teardown done.
	var te *TimeoutError
	if err := <-r1; !errors.As(err, &te) {
		t.Fatalf("job 1: want TimeoutError, got %T %v", err, err)
	}
	waitUntil(t, 10*time.Second, func() bool {
		select {
		case <-d.done:
			return true
		default:
			return false
		}
	}, "deferred reaper to close lanes and reap workers")
	// Every lane channel is closed (a closed, drained channel yields
	// immediately) — the workers' for-range loops have exited.
	d.mu.Lock()
	if len(d.lanes) == 0 {
		d.mu.Unlock()
		t.Fatal("no lanes exist")
	}
	for id, l := range d.lanes {
		select {
		case _, ok := <-l.ch:
			if ok {
				d.mu.Unlock()
				t.Fatalf("lane %s channel still open with a queued job", id)
			}
		default:
			d.mu.Unlock()
			t.Fatalf("lane %s channel not closed after reap", id)
		}
	}
	d.mu.Unlock()
	if st := h.Statuses()[0]; st.Pending != 0 {
		t.Fatalf("Pending = %d after deferred reap, want 0", st.Pending)
	}
	// Repeated Stop is idempotent once teardown settled.
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("third Stop after reap: %v", err)
	}
}

// TestDispatchHotLaneDoesNotSerializeHealthyLanes: admission waits for
// one hot (full) lane must not hold the dispatcher's locks — healthy
// lanes admit and round-trip within EnqueueTimeout, not queued behind
// the hot lane's waiters, and TransformHooks (chain resolution) never
// blocks on a lane wait either.
func TestDispatchHotLaneDoesNotSerializeHealthyLanes(t *testing.T) {
	const enqTO = 250 * time.Millisecond
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {
			Env:     map[string]string{"TESTPLUGIN_MODE": "hang"},
			Timeout: 1200 * time.Millisecond, // keeps the hot worker busy through the measurement
		},
		"testorama.second": {},
		"testorama.third":  {},
	}, func(root string) {
		writePlugin(t, root, "a", testPluginManifest, testPluginBin, "testplugin")
		m2 := strings.Replace(testPluginManifest, "testorama.testplugin", "testorama.second", 1)
		writePlugin(t, root, "b", m2, testPluginBin, "testplugin")
		m3 := strings.Replace(testPluginManifest, "testorama.testplugin", "testorama.third", 1)
		writePlugin(t, root, "c", m3, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	d := NewTransformDispatcher(h, TransformDispatcherOptions{
		QueuePerPlugin: 1, MaxInFlight: 16, EnqueueTimeout: enqTO,
	}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	byID := map[string]Transform{}
	for _, hk := range d.TransformHooks() {
		byID[hk.ID()] = hk
	}
	hot := byID["testorama.testplugin"]
	healthy := byID["testorama.second"]
	if hot == nil || healthy == nil {
		t.Fatalf("hooks by id: %v", byID)
	}
	pendingOf := func(id string) int {
		for _, st := range h.Statuses() {
			if st.ID == id {
				return st.Pending
			}
		}
		return -1
	}

	// Fill the hot lane: worker busy (running job) + queue full (cap 1).
	r1 := applyAsync(hot, "1")
	waitUntil(t, 2*time.Second, func() bool { return pendingOf("testorama.testplugin") == 1 }, "hot job 1 admitted")
	r2 := applyAsync(hot, "2")
	waitUntil(t, 2*time.Second, func() bool { return pendingOf("testorama.testplugin") == 2 }, "hot job 2 queued")
	// Three waiters, each parked a full EnqueueTimeout at admission.
	waiters := []<-chan error{applyAsync(hot, "w1"), applyAsync(hot, "w2"), applyAsync(hot, "w3")}
	time.Sleep(50 * time.Millisecond) // let them park in their waits

	// Chain resolution while the waiters are parked: must be immediate.
	hStart := time.Now()
	if hooks := d.TransformHooks(); len(hooks) != 3 {
		t.Fatalf("TransformHooks while hot lane waits: %d hooks", len(hooks))
	}
	if el := time.Since(hStart); el > 100*time.Millisecond {
		t.Fatalf("TransformHooks serialized behind hot-lane waits: %s", el)
	}
	// A healthy lane admits and round-trips well within EnqueueTimeout
	// (the serialized bound would be N×250ms of hot waiters).
	start := time.Now()
	if err := healthy.Apply(context.Background(), []model.Result{{Name: "h1"}}); err != nil {
		t.Fatalf("healthy Apply: %v", err)
	}
	if el := time.Since(start); el > 200*time.Millisecond {
		t.Fatalf("healthy lane serialized behind hot-lane waits: %s (> EnqueueTimeout %s)", el, enqTO)
	}

	// The hot waiters did wait the full budget and dead-lettered — the
	// lane was genuinely hot for the whole measurement.
	for i, ch := range waiters {
		if err := <-ch; !errors.Is(err, ErrDropped) {
			t.Fatalf("hot waiter %d: want ErrDropped, got %T %v", i, err, err)
		}
	}
	var te *TimeoutError
	for i, ch := range []<-chan error{r1, r2} {
		if err := <-ch; !errors.As(err, &te) {
			t.Fatalf("hot job %d: want TimeoutError, got %T %v", i, err, err)
		}
	}
}

// TestDispatchGlobalInFlightCap: the global budget bounds admitted jobs
// across lanes even when per-plugin queues have room.
func TestDispatchGlobalInFlightCap(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Env: map[string]string{"TESTPLUGIN_MODE": "hang"}, Timeout: 250 * time.Millisecond},
		"testorama.second":     {Env: map[string]string{"TESTPLUGIN_MODE": "hang"}, Timeout: 250 * time.Millisecond},
	}, func(root string) {
		writePlugin(t, root, "a", testPluginManifest, testPluginBin, "testplugin")
		manifest2 := strings.Replace(testPluginManifest, "testorama.testplugin", "testorama.second", 1)
		writePlugin(t, root, "b", manifest2, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	d := NewTransformDispatcher(h, TransformDispatcherOptions{
		QueuePerPlugin: 4, MaxInFlight: 2, EnqueueTimeout: 50 * time.Millisecond,
	}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	hooks := d.TransformHooks()
	if len(hooks) != 2 {
		t.Fatalf("hooks: %d", len(hooks))
	}
	results := make([]<-chan error, 0, 4)
	for i := 0; i < 4; i++ {
		results = append(results, applyAsync(hooks[i%2], fmt.Sprint(i)))
	}
	drops, timeouts := 0, 0
	for _, ch := range results {
		err := <-ch
		var te *TimeoutError
		switch {
		case errors.Is(err, ErrDropped):
			drops++
		case errors.As(err, &te):
			timeouts++
		case err == nil:
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if drops < 2 || timeouts > 2 {
		t.Fatalf("global cap (2) with 4 submissions: drops %d timeouts %d — the budget must bound admission", drops, timeouts)
	}
}
