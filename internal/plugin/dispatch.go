package plugin

// dispatch.go — the transform dispatcher (openspec: add-plugin-system,
// slice 2a): bounds plugin transform work behind per-plugin queues so a
// slow, hung or disabled plugin can never wedge the ingest pipeline.
//
// What this file owns (the ingest seam itself lives in internal/ingest):
//
//   - BOUNDED ADMISSION: a transform job is admitted only if a global
//     in-flight slot AND a per-plugin queue slot are free within a short
//     bounded wait. Admission failure is a DROP — never an unbounded
//     queue, never a blocked batch.
//   - PER-PLUGIN BACKPRESSURE: each plugin gets ONE worker and a bounded
//     queue. One worker because the subprocess wire serializes anyway
//     (one writeMu per process); a slow plugin therefore backs up ONLY
//     its own lane, and only up to the queue cap, before dropping.
//   - DEAD-LETTER ACCOUNTING: drops and pending jobs are counted per
//     plugin and surfaced through Host.Statuses (Pending/Dropped) — the
//     operator-visible DLQ signal until the persistent event DLQ (task
//     1.2) lands.
//   - GRACEFUL DRAIN: Stop closes admission, waits for every admitted
//     job to complete (bounded by DrainTimeout), then reaps workers.
//
// Fail policy is NOT applied here: the dispatcher's transforms report
// Policy() from the underlying hook and return admission/wire errors
// verbatim; internal/ingest's applyChain is the single place where
// fail-open (log + transform_skipped) vs fail-closed (reject the batch)
// is decided. The async 202 worker (spec 07 "moves the batch to the
// async worker") is server wiring — slice 2b.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// Dispatcher defaults. QueuePerPlugin bounds WAITING jobs per lane (one
// more runs); MaxInFlight bounds admitted-but-unfinished jobs across all
// lanes (a memory guard: each job pins a full result batch).
const (
	DefaultQueuePerPlugin = 8
	DefaultMaxInFlight    = 32
	DefaultEnqueueTimeout = 250 * time.Millisecond
	DefaultDrainTimeout   = 30 * time.Second
)

// ErrDropped: a transform job was dead-lettered at admission (per-plugin
// queue full, global in-flight budget exhausted, dispatcher stopped, or
// the caller's context ended while waiting for a slot). The ingest seam
// maps it through the hook's fail policy like any other Apply error.
var ErrDropped = errors.New("plugin transform job dropped")

// TransformDispatcherOptions configures the dispatcher; zero fields take
// the Default* values.
type TransformDispatcherOptions struct {
	// QueuePerPlugin is the per-plugin waiting-queue capacity.
	QueuePerPlugin int
	// MaxInFlight is the global admitted-job budget across plugins.
	MaxInFlight int
	// EnqueueTimeout bounds how long admission waits for queue space
	// before dropping.
	EnqueueTimeout time.Duration
	// DrainTimeout bounds Stop's wait for admitted jobs (0 → default).
	// Jobs always finish — each wire call carries its own per-call
	// budget — so a drain timeout only gives up WAITING, not liveness.
	DrainTimeout time.Duration
}

// TransformDispatcher bounds plugin transform hooks behind per-plugin
// lanes. Construct with NewTransformDispatcher after the host started;
// TransformHooks snapshots the RUNNING transform plugins wrapped in
// their lanes. Lanes persist and each lane's worker hook is PINNED at
// first sight (laneForLocked): freshness across snapshots comes from the
// hook's *pluginState indirection, not from re-resolving — so a plugin
// that came up late joins on the next batch, but a RELOADED plugin keeps
// being served by its old lane hook (stale-hook trap for 2b: reload must
// rebuild lanes or resolve hooks per job). Safe for concurrent use;
// Stop is idempotent.
type TransformDispatcher struct {
	host *Host
	log  *slog.Logger
	opt  TransformDispatcherOptions

	mu      sync.Mutex // guards lanes/closed (lane map + stopped flag only)
	lanes   map[string]*dispatchLane
	closed  bool
	jobs    sync.WaitGroup // admitted jobs (Add at admission, Done at completion)
	workers sync.WaitGroup // lane worker goroutines
	done    chan struct{}  // closed exactly once when teardown completes (reap)

	// admitMu fences queue SENDS against Stop's channel CLOSE: admits
	// hold the read side across their bounded attempts (shared — lanes
	// admit in parallel), reap takes the write side before closing.
	// Ordering rule: nothing acquires admitMu while holding mu, so the
	// one nested order used by admit (admitMu.RLock → mu for the closed
	// flag) is acyclic.
	admitMu  sync.RWMutex
	inflight chan struct{} // global admission semaphore (buffered MaxInFlight)
}

// NewTransformDispatcher builds a dispatcher over the host's transform
// plugins. log may be nil (host logger).
func NewTransformDispatcher(h *Host, opts TransformDispatcherOptions, log *slog.Logger) *TransformDispatcher {
	if opts.QueuePerPlugin < 1 {
		opts.QueuePerPlugin = DefaultQueuePerPlugin
	}
	if opts.MaxInFlight < 1 {
		opts.MaxInFlight = DefaultMaxInFlight
	}
	if opts.EnqueueTimeout <= 0 {
		opts.EnqueueTimeout = DefaultEnqueueTimeout
	}
	if opts.DrainTimeout <= 0 {
		opts.DrainTimeout = DefaultDrainTimeout
	}
	if log == nil && h != nil {
		log = h.log
	}
	if log == nil {
		log = slog.Default() // no host to ask: the field is never nil
	}
	return &TransformDispatcher{
		host: h, log: log, opt: opts,
		lanes:    map[string]*dispatchLane{},
		done:     make(chan struct{}),
		inflight: make(chan struct{}, opts.MaxInFlight),
	}
}

// dispatchLane is one plugin's queue + worker.
type dispatchLane struct {
	id   string
	hook Transform
	ch   chan *dispatchJob
}

// dispatchJob is one admitted batch awaiting its plugin worker.
type dispatchJob struct {
	ctx     context.Context
	results []model.Result
	done    chan error // buffered 1; the ONLY send is the worker's
}

// TransformHooks returns the host's current transform hooks wrapped in
// their dispatcher lanes, id-sorted (host order). Non-running plugins
// are excluded by the host snapshot; a lane outliving a dead plugin
// drains naturally (its hook errors, the seam applies policy). Lanes
// persist and PIN their worker hook at first sight — each call wraps the
// CURRENT host hooks (so a late plugin joins on the next batch), but the
// pinned lane hook is what executes (stale-hook trap for 2b reload).
// Returns nil once stopped.
func (d *TransformDispatcher) TransformHooks() []Transform {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || d.host == nil {
		return nil
	}
	hooks := d.host.TransformHooks()
	out := make([]Transform, 0, len(hooks))
	for _, h := range hooks {
		out = append(out, dispatchedTransform{d: d, lane: d.laneForLocked(h), hook: h})
	}
	return out
}

// laneForLocked returns (creating on first sight) the plugin's lane.
// Caller must hold d.mu; the whole closed-check→create path sharing
// Stop's mutex is what makes post-stop lane leaks impossible. NOTE: the
// lane pins THIS hook value — the worker runs it for the lane's whole
// life. Safe today because every hook is a transformHook whose calls
// route through the same *pluginState; if 2b ever recreates plugin
// states (reload), lanes must be rebuilt or this becomes a stale hook.
func (d *TransformDispatcher) laneForLocked(h Transform) *dispatchLane {
	id := h.ID()
	if l, ok := d.lanes[id]; ok {
		return l
	}
	l := &dispatchLane{id: id, hook: h, ch: make(chan *dispatchJob, d.opt.QueuePerPlugin)}
	d.lanes[id] = l
	d.workers.Add(1)
	go d.work(l)
	return l
}

// dispatchedTransform adapts one hook to the dispatcher: metadata is
// live from the hook, Apply is a bounded-queue submission.
type dispatchedTransform struct {
	d    *TransformDispatcher
	lane *dispatchLane
	hook Transform
}

func (t dispatchedTransform) Kind() string           { return "plugin" }
func (t dispatchedTransform) ID() string             { return t.hook.ID() }
func (t dispatchedTransform) Version() string        { return t.hook.Version() }
func (t dispatchedTransform) Policy() FailPolicyName { return t.hook.Policy() }

// Apply submits the batch to the plugin's lane. Admission is bounded
// (EnqueueTimeout); a failed admission returns an ErrDropped error for
// the seam's fail policy. Once admitted, the call waits for the job's
// completion UNCONDITIONALLY: the worker mutates results in place, so
// returning on ctx cancellation would race the ingest pipeline reading
// the same slice. The wait is bounded by the plugin's per-call budget
// (callHook applies Options.Timeout whatever the incoming ctx).
func (t dispatchedTransform) Apply(ctx context.Context, results []model.Result) error {
	d := t.d
	j := &dispatchJob{ctx: ctx, results: results, done: make(chan error, 1)}
	if err := d.admit(ctx, t.lane, j); err != nil {
		d.noteDropped(t.lane.id, err)
		return fmt.Errorf("%w: plugin %s: %w", ErrDropped, t.lane.id, err)
	}
	return <-j.done
}

// admit reserves a global slot and a queue slot, both within bounded
// waits. The waits run WITHOUT d.mu — a hot full lane's EnqueueTimeout
// must not serialize other lanes' admits or TransformHooks' snapshot
// behind it. Instead of holding the lock, queue sends are fenced by
// admitMu's read side against Stop's write side: a close can never
// interleave with a send (a send to a closed channel would panic) while
// concurrent admits stay parallel (shared RLock). d.mu stays the guard
// for lanes/closed only, so hook-chain resolution never queues behind a
// lane wait; lock order stays d.mu → h.mu.
func (d *TransformDispatcher) admit(ctx context.Context, l *dispatchLane, j *dispatchJob) error {
	if d.isClosed() { // cheap pre-filter, no locks held
		return errors.New("dispatcher stopped")
	}
	// Global in-flight budget first (cheapest rejection); the bounded
	// wait for a slot happens lock-free.
	select {
	case d.inflight <- struct{}{}:
	default:
		if err := d.waitInflight(ctx); err != nil {
			return err
		}
	}
	d.admitMu.RLock()
	defer d.admitMu.RUnlock()
	if d.isClosed() { // re-check under the send fence: no admit slips past Stop
		<-d.inflight
		return errors.New("dispatcher stopped")
	}
	d.jobs.Add(1) // under the fence: Stop's jobs.Wait can never miss it
	d.host.dispatchPending(l.id, 1)
	// Queue slot: immediate, then bounded wait (holding only the shared
	// read fence — other lanes admit in parallel).
	select {
	case l.ch <- j:
		return nil
	default:
	}
	if err := d.waitQueue(ctx, l, j); err != nil {
		d.jobs.Done()
		d.host.dispatchPending(l.id, -1)
		<-d.inflight
		return err
	}
	return nil
}

func (d *TransformDispatcher) isClosed() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.closed
}

func (d *TransformDispatcher) waitInflight(ctx context.Context) error {
	t := time.NewTimer(d.opt.EnqueueTimeout)
	defer t.Stop()
	select {
	case d.inflight <- struct{}{}:
		return nil
	case <-t.C:
		return fmt.Errorf("global in-flight budget (%d) exhausted", d.opt.MaxInFlight)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (d *TransformDispatcher) waitQueue(ctx context.Context, l *dispatchLane, j *dispatchJob) error {
	t := time.NewTimer(d.opt.EnqueueTimeout)
	defer t.Stop()
	select {
	case l.ch <- j:
		return nil
	case <-t.C:
		return fmt.Errorf("per-plugin queue full (capacity %d)", d.opt.QueuePerPlugin)
	case <-ctx.Done():
		return ctx.Err()
	}
}

// work drains one plugin's lane until the dispatcher stops. The worker
// exits only via channel close, which reap performs after every
// admitted job completed — sends are fenced by admitMu against that
// close, so no send can follow it.
func (d *TransformDispatcher) work(l *dispatchLane) {
	defer d.workers.Done()
	for j := range l.ch {
		err := d.run(j, l)
		// Settle ALL accounting BEFORE notifying the waiter: Statuses
		// must never show a job as pending after its Apply returned (nor
		// Stop return before counters settled).
		d.jobs.Done() // job completed
		d.host.dispatchPending(l.id, -1)
		<-d.inflight // release the global slot
		j.done <- err
	}
}

// run performs the wire call. A caller context that already ended while
// the job waited skips the call entirely (the batch is gone; the result
// is discarded) but still completes promptly so drains stay bounded.
func (d *TransformDispatcher) run(j *dispatchJob, l *dispatchLane) error {
	if err := j.ctx.Err(); err != nil {
		return fmt.Errorf("caller context ended while queued: %w", err)
	}
	return l.hook.Apply(j.ctx, j.results)
}

// noteDropped counts the dead letter (Statuses surface) and logs it —
// drops are frequent by design under a stuck plugin, so the AUDIT trail
// stays lifecycle-only (decision recorded in the change's design.md).
func (d *TransformDispatcher) noteDropped(id string, reason error) {
	d.host.dispatchDropped(id)
	d.log.Warn("plugin: transform job dead-lettered", "plugin", id, "reason", reason.Error())
}

// Stop closes admission, waits (bounded by ctx/DrainTimeout) for every
// admitted job to complete, then reaps the lane workers. On timeout it
// returns the deadline error AND leaves a deferred reaper running: jobs
// always finish on their own per-call budgets, and when they do the
// reaper closes the lanes so the workers exit — no goroutine, channel
// or waiter outlives the dispatcher. A repeated Stop waits for the same
// teardown (nil once settled), so Stop stays idempotent across the
// timeout path too.
func (d *TransformDispatcher) Stop(ctx context.Context) error {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		// A prior Stop is draining (or reaping after its timeout):
		// converge on the same full-teardown point.
		select {
		case <-d.done:
			return nil
		case <-ctx.Done():
			return fmt.Errorf("plugin: dispatcher drain: %w", ctx.Err())
		}
	}
	d.closed = true
	d.mu.Unlock()

	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d.opt.DrainTimeout)
		defer cancel()
	}
	waited := make(chan struct{})
	go func() { d.jobs.Wait(); close(waited) }()
	select {
	case <-waited:
	case <-ctx.Done():
		go d.reap() // deferred: jobs settle on their own budgets, then reaper takes over
		return fmt.Errorf("plugin: dispatcher drain: %w", ctx.Err())
	}
	d.reap()
	return nil
}

// reap is the teardown tail, run EXACTLY ONCE per dispatcher (inline on
// a clean drain, deferred behind the jobs otherwise): wait for every
// admitted job, close each lane channel under the send fence (reaping
// the workers' for-range loops), wait for the workers, then mark
// teardown done. New lanes cannot appear meanwhile — admission checks
// closed under d.mu and TransformHooks returns nil once stopped.
func (d *TransformDispatcher) reap() {
	d.jobs.Wait()
	d.mu.Lock()
	lanes := make([]*dispatchLane, 0, len(d.lanes))
	for _, l := range d.lanes {
		lanes = append(lanes, l)
	}
	d.mu.Unlock()
	d.admitMu.Lock() // fence: no in-flight admit can send past this point
	for _, l := range lanes {
		close(l.ch)
	}
	d.admitMu.Unlock()
	d.workers.Wait()
	close(d.done)
}
