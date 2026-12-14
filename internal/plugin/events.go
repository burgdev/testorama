package plugin

// events.go — the event-delivery dispatcher (openspec: add-notifications).
// Delivery of routed events to subscribed plugins rides the SAME
// semantics as the transform dispatcher (dispatch.go, slice 2a): bounded
// admission (global in-flight + per-plugin queue, short bounded wait,
// drop on overflow), one worker per plugin lane (the subprocess wire
// serializes anyway — a slow channel backs up only its own lane), and
// dead-letter accounting surfaced through Host.Statuses (Pending/Dropped).
//
// What differs from the transform path, deliberately:
//
//   - NO in-place mutation: the worker's value is the plugin's ACK
//     (EventDeliverResult) — the router audits it, so Deliver returns
//     the result alongside the error instead of mutating an input slice.
//   - NO retry here: a wire failure surfaces as an error and the ROUTER
//     holds its outbox cursor short of the event (the tracker-tailer
//     pattern) — the next pass re-delivers. Admission drops are terminal
//     per job (counted, logged) — queue capacity is the DLQ budget.
//   - CHANNEL refusal is not an error: Accepted=false returns normally;
//     the router audits it as a failed delivery, not a hold (a plugin
//     that refuses an address will refuse it again on retry).
//
// Freshness across reloads follows the transform lane rule: lanes pin
// their hook at first sight, and a rebuild swaps the WHOLE dispatcher
// (the server constructs one per generation, never reusing lanes across
// hosts — D-S2a.1's stale-hook trap).

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Event dispatcher defaults (the transform dispatcher's values — one
// discipline, two lanes).
const (
	DefaultEventQueuePerPlugin = 8
	DefaultEventMaxInFlight    = 32
	DefaultEventEnqueueTimeout = 250 * time.Millisecond
	DefaultEventDrainTimeout   = 30 * time.Second
)

// EventDispatcherOptions configures the event dispatcher; zero fields
// take the Default* values.
type EventDispatcherOptions struct {
	QueuePerPlugin int
	MaxInFlight    int
	EnqueueTimeout time.Duration
	DrainTimeout   time.Duration
}

// EventDispatcher bounds event delivery behind per-plugin lanes. Construct
// with NewEventDispatcher after the host started. Safe for concurrent use;
// Stop is idempotent.
type EventDispatcher struct {
	host *Host
	log  *slog.Logger
	opt  EventDispatcherOptions

	mu      sync.Mutex // guards lanes/closed only
	lanes   map[string]*eventLane
	closed  bool
	jobs    sync.WaitGroup
	workers sync.WaitGroup
	done    chan struct{}

	// admitMu fences queue sends against Stop's channel close (same
	// ordering rule as the transform dispatcher: nothing acquires admitMu
	// while holding mu).
	admitMu  sync.RWMutex
	inflight chan struct{}
}

// NewEventDispatcher builds an event dispatcher over the host's
// events-capable plugins. log may be nil (host logger).
func NewEventDispatcher(h *Host, opts EventDispatcherOptions, log *slog.Logger) *EventDispatcher {
	if opts.QueuePerPlugin < 1 {
		opts.QueuePerPlugin = DefaultEventQueuePerPlugin
	}
	if opts.MaxInFlight < 1 {
		opts.MaxInFlight = DefaultEventMaxInFlight
	}
	if opts.EnqueueTimeout <= 0 {
		opts.EnqueueTimeout = DefaultEventEnqueueTimeout
	}
	if opts.DrainTimeout <= 0 {
		opts.DrainTimeout = DefaultEventDrainTimeout
	}
	if log == nil && h != nil {
		log = h.log
	}
	if log == nil {
		log = slog.Default() // no host to ask: the field is never nil
	}
	return &EventDispatcher{
		host: h, log: log, opt: opts,
		lanes:    map[string]*eventLane{},
		done:     make(chan struct{}),
		inflight: make(chan struct{}, opts.MaxInFlight),
	}
}

// eventLane is one plugin's delivery queue + worker.
type eventLane struct {
	id   string
	hook EventHook
	ch   chan *eventJob
}

// eventJob is one admitted delivery awaiting its plugin worker.
type eventJob struct {
	ctx    context.Context
	params EventDeliverParams
	done   chan eventJobResult // buffered 1; the ONLY send is the worker's
}

type eventJobResult struct {
	res EventDeliverResult
	err error
}

// Deliver pushes one routed event to the given plugin. The hook is
// resolved per call (a late-starting plugin joins on the next event),
// while the LANE persists and pins its worker hook (the reload rule:
// rebuild the dispatcher, never reuse lanes across hosts). Returns
// ErrDropped-wrapped errors when admission failed (audit as dropped).
func (d *EventDispatcher) Deliver(ctx context.Context, pluginID string, params EventDeliverParams) (EventDeliverResult, error) {
	d.mu.Lock()
	if d.closed || d.host == nil {
		d.mu.Unlock()
		return EventDeliverResult{}, fmt.Errorf("plugin: event dispatcher stopped")
	}
	var hook EventHook
	for _, h := range d.host.EventSubscribers(params.Event.Type) {
		if h.ID() == pluginID {
			hook = h
			break
		}
	}
	lane := d.laneForLocked(hook, pluginID)
	d.mu.Unlock()
	if hook == nil || lane == nil {
		return EventDeliverResult{}, fmt.Errorf("plugin %s: not a running subscriber for %s", pluginID, params.Event.Type)
	}
	j := &eventJob{ctx: ctx, params: params, done: make(chan eventJobResult, 1)}
	if err := d.admit(ctx, lane, j); err != nil {
		d.noteDropped(lane.id, err)
		return EventDeliverResult{}, fmt.Errorf("%w: plugin %s: %w", ErrDropped, lane.id, err)
	}
	out := <-j.done
	return out.res, out.err
}

// laneForLocked returns (creating on first sight) the plugin's lane. A nil
// hook returns a nil lane (no worker without a hook — callers check).
// Caller must hold d.mu.
func (d *EventDispatcher) laneForLocked(h EventHook, id string) *eventLane {
	if h == nil {
		return nil
	}
	if l, ok := d.lanes[h.ID()]; ok {
		return l
	}
	l := &eventLane{id: id, hook: h, ch: make(chan *eventJob, d.opt.QueuePerPlugin)}
	d.lanes[h.ID()] = l
	d.workers.Add(1)
	go d.work(l)
	return l
}

// admit mirrors the transform dispatcher: global in-flight budget, then
// the per-plugin queue slot, both within bounded waits fenced by admitMu
// against Stop's channel close.
func (d *EventDispatcher) admit(ctx context.Context, l *eventLane, j *eventJob) error {
	if d.isClosed() {
		return errors.New("dispatcher stopped")
	}
	select {
	case d.inflight <- struct{}{}:
	default:
		if err := d.waitInflight(ctx); err != nil {
			return err
		}
	}
	d.admitMu.RLock()
	defer d.admitMu.RUnlock()
	if d.isClosed() {
		<-d.inflight
		return errors.New("dispatcher stopped")
	}
	d.jobs.Add(1)
	d.host.dispatchPending(l.id, 1)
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

func (d *EventDispatcher) isClosed() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.closed
}

func (d *EventDispatcher) waitInflight(ctx context.Context) error {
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

func (d *EventDispatcher) waitQueue(ctx context.Context, l *eventLane, j *eventJob) error {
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

// work drains one plugin's lane until the dispatcher stops. Accounting
// settles BEFORE the waiter is notified (Statuses never show a finished
// job as pending).
func (d *EventDispatcher) work(l *eventLane) {
	defer d.workers.Done()
	for j := range l.ch {
		res := eventJobResult{}
		if err := j.ctx.Err(); err != nil {
			res.err = fmt.Errorf("caller context ended while queued: %w", err)
		} else {
			res.res, res.err = l.hook.DeliverEvent(j.ctx, j.params)
		}
		d.jobs.Done()
		d.host.dispatchPending(l.id, -1)
		<-d.inflight
		j.done <- res
	}
}

// noteDropped counts the dead letter (Statuses surface) and logs it.
func (d *EventDispatcher) noteDropped(id string, reason error) {
	d.host.dispatchDropped(id)
	d.log.Warn("plugin: event delivery dead-lettered", "plugin", id, "reason", reason.Error())
}

// Stop closes admission, waits (bounded by ctx/DrainTimeout) for every
// admitted job, then reaps the workers. On timeout a deferred reaper
// finishes teardown — jobs always settle on their own per-call budgets.
// Idempotent: a repeated Stop converges on the same teardown point.
func (d *EventDispatcher) Stop(ctx context.Context) error {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		select {
		case <-d.done:
			return nil
		case <-ctx.Done():
			return fmt.Errorf("plugin: event dispatcher drain: %w", ctx.Err())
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
		go d.reap()
		return fmt.Errorf("plugin: event dispatcher drain: %w", ctx.Err())
	}
	d.reap()
	return nil
}

// reap is the teardown tail, run exactly once per dispatcher.
func (d *EventDispatcher) reap() {
	d.jobs.Wait()
	d.mu.Lock()
	lanes := make([]*eventLane, 0, len(d.lanes))
	for _, l := range d.lanes {
		lanes = append(lanes, l)
	}
	d.mu.Unlock()
	d.admitMu.Lock()
	for _, l := range lanes {
		close(l.ch)
	}
	d.admitMu.Unlock()
	d.workers.Wait()
	close(d.done)
}
