package notify

// router.go - the routing engine (openspec: add-notifications, slice 2).
// It tails the canonical event_outbox behind its own cursor (the tracker
// consumer pattern), matches events against subscriptions, batches per
// the digest mode, honours quiet hours + mute, and pushes each routed
// notification to a CHANNEL PLUGIN through the Deliverer (the server's
// bridge to the plugin event dispatcher - core carries zero channel
// logic).
//
// Delivery semantics - at-least-once with a hold-on-transport-error
// cursor (the slice-1 event dispatcher's contract): a transport failure
// holds the cursor SHORT of the event, and the next pass re-delivers.
// Fan-out means a partial failure can re-deliver to a subscription whose
// channel DID succeed on the previous pass - duplicates are possible and
// every send is audited, which is the honest trade for never silently
// dropping. A channel's terminal refusal (Ack.Accepted=false) and an
// admission drop (ErrDropped) advance the cursor: neither will succeed on
// retry, so holding would only block every later event behind it.
//
// Digest flushing is self-healing rather than trigger-shaped: per-run
// batches flush on any pass whose run is already finished (the finished
// event and the lifecycle update commit in one transaction, so the pass
// that sees testrun.finished also flushes it) - run-less rows (the
// defect set, which is project-scoped) flush on the next pass, since
// there is no run to wait for; held batches flush once quiet hours end;
// daily batches flush from the jobs-registry lane (hourly cadence,
// quiet-aware - a quiet window never skips a day, the batch simply
// waits for the next attempt outside it) as ONE mail per subscription
// per day: only buckets holding a row older than the current local day
// are due, so a day's events always fold into that day's single digest.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// ErrDropped marks an admission drop (the dispatcher's bounded queues
// were full): terminal per job - audit as dropped, advance the cursor.
var ErrDropped = errors.New("notify: delivery dropped")

const (
	// tailBatch bounds one outbox read (the tracker plane's value).
	tailBatch = 200
	// DefaultPoll is the router pass cadence when the server does not
	// override it (tests shrink it; the jobs lane carries the interval).
	DefaultPoll = 2 * time.Second
)

// Router routes subscribable events to channel plugins per the
// subscriptions table. Construct with NewRouter; drive with Pass (the
// jobs registry calls it) or Run (a plain ticker loop, for embedders).
type Router struct {
	// passMu serializes in-process pass and digest-flush entrypoints
	// (Pass, FlushPerRun, FlushHeld, FlushDaily) so concurrent callers —
	// background jobs (notify.route, notify.digest.daily) and direct
	// pass/flush calls — never overlap on cursor/digest reads and writes.
	// Plain sync.Mutex: zero-value safe, and every locked entrypoint
	// hands ctx to r.store.* immediately so cancelled contexts exit
	// cleanly. Injected callbacks (Deliverer, AuditFunc, VisibilityFunc,
	// Now) must not re-enter Router's pass/flush methods.
	passMu    sync.Mutex
	store     *Store
	deliverer Deliverer
	audit     AuditFunc
	log       *slog.Logger
	poll      time.Duration
	// Visible gates one delivery by audience (add-user-management slice
	// 3): before any send, the subscription's audience must see the event.
	// nil = no gating (embedders/tests). Invisible events skip with an
	// audit row (notify.skipped, reason visibility) - a terminal outcome,
	// the cursor advances.
	Visible VisibilityFunc
	// now resolves the wall clock for quiet-hours evaluation (local
	// time - per-user timezones are out of scope for v1; the server's
	// zone is the deployment's zone). Tests pin it.
	now func() time.Time
}

// VisibilityFunc reports whether one audience may see one event's
// data. testRun is "" for run-less project events (defect.*, case.
// comment.*, schedule.failed): the check is then the audience's PROJECT
// access - no event class skips the boundary (run-4 fix; the old
// run-less bypass let a foreign project's defect stream reach any
// subscriber). org is the event's TENANT stamp: for the ORG-SCOPED
// events (project "" too - detector.generation.activated) the check is
// the org-governance question (the audience is an owner/admin member of
// that org, or the instance plane) - the event's default audience.
// Errors fail closed: the delivery skips rather than sending unfiltered.
type VisibilityFunc func(ctx context.Context, audience, project, testRun, org string) (bool, error)

// RouterOptions tunes the router; zero fields take defaults.
type RouterOptions struct {
	Poll    time.Duration
	Now     func() time.Time
	Log     *slog.Logger
	Visible VisibilityFunc
}

// NewRouter builds a Router over the store + deliverer.
func NewRouter(store *Store, deliverer Deliverer, audit AuditFunc, opts RouterOptions) *Router {
	if opts.Poll <= 0 {
		opts.Poll = DefaultPoll
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	if audit == nil {
		audit = func(context.Context, string, string, string, any, any) {}
	}
	return &Router{store: store, deliverer: deliverer, audit: audit,
		log: opts.Log, poll: opts.Poll, now: opts.Now, Visible: opts.Visible}
}

// Run ticks Pass until the context ends (a standalone loop; the server
// rides the jobs-registry lane instead, where a DB lease makes the tail
// single-writer across worker processes).
func (r *Router) Run(ctx context.Context) {
	t := time.NewTicker(r.poll)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := r.Pass(ctx); err != nil {
				r.log.Warn("notify: route pass failed", "err", err.Error())
			}
		}
	}
}

// Pass is one routing pass: tail new events, route them (immediate
// deliveries fire here; per-run/daily events buffer), then flush what is
// due (finished per-run batches, quiet-hours holds that ended). Returns
// an error when a transport failure held the cursor - the caller retries
// the pass; buffered rows are never lost by a held cursor.
func (r *Router) Pass(ctx context.Context) error {
	r.passMu.Lock()
	defer r.passMu.Unlock()

	cursor, err := r.store.Cursor(ctx)
	if err != nil {
		return fmt.Errorf("notify: cursor: %w", err)
	}
	events, err := r.store.Tail(ctx, cursor, tailBatch)
	if err != nil {
		return fmt.Errorf("notify: tail: %w", err)
	}
	lastOK := cursor
	hold := false
	for _, e := range events {
		if held := r.routeEvent(ctx, e); held {
			hold = true
			break
		}
		lastOK = e.ID
	}
	if lastOK != cursor {
		if err := r.store.SetCursor(ctx, lastOK); err != nil {
			return fmt.Errorf("notify: advance cursor: %w", err)
		}
	}
	// Flushes run even on a held cursor: buffered rows from earlier
	// passes may be deliverable, and flush retries do not touch the tail.
	// Call the unlocked internal helper directly — r.passMu is already held.
	if err := r.flushBatches(ctx, DigestPerRun); err != nil {
		r.log.Warn("notify: per-run flush", "err", err.Error())
	}
	if err := r.flushBatches(ctx, bucketHeld); err != nil {
		r.log.Warn("notify: held flush", "err", err.Error())
	}
	if hold {
		return errors.New("notify: transport failure held the cursor (will retry)")
	}
	return nil
}

// routeEvent matches one event against the subscriptions and produces
// its routing outcomes. Returns true when a transport error held the
// event (the caller stops the pass at it; the failing SUBSCRIPTION does
// not block the event's other subscriptions - they deliver now and see
// the documented duplicate on the retry pass).
func (r *Router) routeEvent(ctx context.Context, e Event) bool {
	subs, err := r.store.Matching(ctx, e.Type, e.ProjectID)
	if err != nil {
		r.log.Error("notify: matching", "event", e.ID, "err", err.Error())
		return true // DB trouble behaves like a transport hold: retry
	}
	held := false
	for _, sub := range subs {
		if sub.Muted {
			r.audit(ctx, "system", AuditSkipped, subTarget(sub.ID),
				nil, map[string]any{"eventId": e.ID, "eventType": e.Type, "reason": "muted"})
			continue
		}
		pred, perr := ParsePredicate(sub.Predicate)
		if perr != nil {
			// Validated at write time; a row that slipped through is
			// skipped loudly, not delivered unfiltered.
			r.audit(ctx, "system", AuditSkipped, subTarget(sub.ID),
				nil, map[string]any{"eventId": e.ID, "eventType": e.Type, "reason": "invalid predicate: " + perr.Error()})
			continue
		}
		if !pred.Matches(e.Payload) {
			continue
		}
		// Visibility boundary (slice 3): an invisible event never even
		// buffers - digest rows for it are never written.
		if !r.allow(ctx, sub, e) {
			continue
		}
		switch sub.Digest {
		case DigestPerRun, DigestDaily:
			if err := r.store.BufferDigest(ctx, sub.ID, sub.Digest, e); err != nil {
				r.log.Error("notify: buffer digest", "sub", sub.ID, "err", err.Error())
				return true // buffer write failed: hold and retry
			}
		default: // immediate
			if r.inQuiet(&sub) {
				if err := r.store.BufferDigest(ctx, sub.ID, bucketHeld, e); err != nil {
					r.log.Error("notify: buffer hold", "sub", sub.ID, "err", err.Error())
					return true
				}
				r.audit(ctx, "system", AuditHeld, subTarget(sub.ID),
					nil, map[string]any{"eventId": e.ID, "eventType": e.Type,
						"reason": "quiet hours", "quietStart": sub.QuietStart, "quietEnd": sub.QuietEnd})
				continue
			}
			if held2 := r.deliver(ctx, sub, e, 1, "immediate"); held2 {
				held = true
			}
		}
	}
	return held
}

// allow applies the visibility gate to one (subscription, event) pair:
// EVERY event passes it - run-scoped (the audience must see the run)
// and run-less alike (the audience must see the project; run-4 HIGH
// fix: the old run-less bypass streamed foreign defect/comment events
// to any subscriber). An invisible event skips with an audit row; a
// resolution failure fails CLOSED - skip-and-audit, never deliver
// unfiltered. Both outcomes are terminal (the router must not hold the
// outbox cursor behind them).
func (r *Router) allow(ctx context.Context, sub Subscription, e Event) bool {
	if r.Visible == nil {
		return true
	}
	ok, verr := r.Visible(ctx, sub.Audience, e.ProjectID, e.TestRunID, e.OrgID)
	if verr != nil {
		r.audit(ctx, "system", AuditSkipped, subTarget(sub.ID), nil, map[string]any{
			"audience": sub.Audience, "eventId": e.ID, "eventType": e.Type,
			"testRun": e.TestRunID, "project": e.ProjectID,
			"reason": "visibility-unavailable: " + verr.Error()})
		r.log.Warn("notify: delivery skipped (visibility resolution failed)",
			"sub", sub.ID, "audience", sub.Audience, "eventId", e.ID, "err", verr.Error())
		return false
	}
	if ok {
		return true
	}
	r.audit(ctx, "system", AuditSkipped, subTarget(sub.ID), nil, map[string]any{
		"audience": sub.Audience, "eventId": e.ID, "eventType": e.Type,
		"testRun": e.TestRunID, "project": e.ProjectID, "reason": "visibility"})
	return false
}

// deliver pushes one delivery to the channel and audits the outcome.
// Returns true when a transport error says retry (cursor hold / row kept).
func (r *Router) deliver(ctx context.Context, sub Subscription, e Event, batchCount int, reason string) bool {
	// The flush lanes land here too - a run that went invisible between
	// buffering and flushing is skipped at the send boundary (belt and
	// braces over the route-time gate; the batch's representative event
	// carries the run). A skipped batch deletes its rows on return false
	// - the same terminal-skip semantics as a muted flush.
	if !r.allow(ctx, sub, e) {
		return false
	}
	d := Delivery{Event: e, Subscription: sub, BatchCount: batchCount, Reason: reason}
	ack, err := r.deliverer.Deliver(ctx, sub.Channel, d)
	switch {
	case err == nil && ack.Accepted:
		r.audit(ctx, "system", AuditSent, subTarget(sub.ID), nil, map[string]any{
			"channel": sub.Channel, "recipient": sub.Recipient, "eventId": e.ID,
			"eventType": e.Type, "testRun": e.TestRunID, "project": e.ProjectID,
			"batch": batchCount, "digest": sub.Digest, "reason": reason, "detail": ack.Detail})
		return false
	case err == nil: // terminal channel refusal
		r.audit(ctx, "system", AuditRefused, subTarget(sub.ID), nil, map[string]any{
			"channel": sub.Channel, "recipient": sub.Recipient, "eventId": e.ID,
			"eventType": e.Type, "batch": batchCount, "reason": reason, "detail": ack.Detail})
		return false
	case errors.Is(err, ErrDropped):
		r.audit(ctx, "system", AuditDropped, subTarget(sub.ID), nil, map[string]any{
			"channel": sub.Channel, "recipient": sub.Recipient, "eventId": e.ID,
			"eventType": e.Type, "batch": batchCount, "reason": reason, "detail": err.Error()})
		return false
	default: // transport error: retry later
		r.audit(ctx, "system", AuditFailed, subTarget(sub.ID), nil, map[string]any{
			"channel": sub.Channel, "recipient": sub.Recipient, "eventId": e.ID,
			"eventType": e.Type, "batch": batchCount, "reason": reason,
			"detail": err.Error(), "retry": true})
		r.log.Warn("notify: delivery failed (will retry)", "sub", sub.ID,
			"channel", sub.Channel, "eventId", e.ID, "err", err.Error())
		return true
	}
}

// FlushPerRun delivers per-run digest batches that are due: the batch's
// testrun is finished (run-scoped events fold until the run closes; the
// finished run's own testrun.finished event is in the batch, having
// committed atomically with the lifecycle update), or the rows carry no
// resolvable run (the defect set - project-scoped, never run-scoped -
// or a run since deleted): those flush on the next pass, since there is
// no run whose finish could ever release them. Quiet hours keep the
// batch buffered.
func (r *Router) FlushPerRun(ctx context.Context) error {
	r.passMu.Lock()
	defer r.passMu.Unlock()
	return r.flushBatches(ctx, DigestPerRun)
}

// FlushHeld delivers immediate-digest deliveries that quiet hours parked
// in the held bucket, once the subscription's quiet window has ended.
func (r *Router) FlushHeld(ctx context.Context) error {
	r.passMu.Lock()
	defer r.passMu.Unlock()
	return r.flushBatches(ctx, bucketHeld)
}

// FlushDaily delivers the daily digest: ONE notification per
// subscription per day, grouping that day's rows across runs. A batch
// is due only when it holds a row older than the current local day
// (dayStart) - today's events keep folding for tomorrow's mail. The
// jobs registry drives the flush hourly: the first attempt after
// midnight lands the previous day's digest; a quiet window delays the
// flush to the next attempt, never skips it (rows keep until delivered
// or muted).
func (r *Router) FlushDaily(ctx context.Context) error {
	r.passMu.Lock()
	defer r.passMu.Unlock()

	batches, err := r.store.DailyDueBatches(ctx, r.dayStart())
	if err != nil {
		return fmt.Errorf("notify: daily batches: %w", err)
	}
	for _, b := range batches {
		if r.flushBatch(ctx, b, "daily digest") {
			return errors.New("notify: daily flush held by transport failure (will retry)")
		}
	}
	return nil
}

// dayStart is the current local day's midnight in unix ms (the daily
// digest's fold boundary; local - the server's zone is the deployment's
// zone, the quiet-hours rule).
func (r *Router) dayStart() int64 {
	now := r.now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UnixMilli()
}

// flushBatches is the per-run/held flush: load due batches, deliver each
// outside quiet hours. A transport failure keeps the rows (next pass
// retries) but does not abort the other subscriptions' batches.
func (r *Router) flushBatches(ctx context.Context, bucket string) error {
	var batches []DigestBatch
	var err error
	if bucket == bucketHeld {
		batches, err = r.store.HeldBatches(ctx)
	} else {
		batches, err = r.store.PerRunDueBatches(ctx)
	}
	if err != nil {
		return fmt.Errorf("notify: %s batches: %w", bucket, err)
	}
	for _, b := range batches {
		reason := "per-run digest"
		if bucket == bucketHeld {
			reason = "quiet hours ended"
		}
		_ = r.flushBatch(ctx, b, reason)
	}
	return nil
}

// flushBatch delivers ONE batch. Returns true on a transport failure
// (rows kept, retry). Muted subscriptions drop their buffer (audited);
// deleted subscriptions drop theirs silently - the routing rule is gone.
func (r *Router) flushBatch(ctx context.Context, b DigestBatch, reason string) bool {
	sub, err := r.store.Get(ctx, b.SubscriptionID)
	if errors.Is(err, sql.ErrNoRows) {
		_ = r.store.DeleteDigestRows(ctx, b.RowIDs) // subscription deleted
		return false
	}
	if err != nil {
		return true // DB trouble: keep rows, retry
	}
	if sub.Muted {
		r.audit(ctx, "system", AuditSkipped, subTarget(sub.ID), nil, map[string]any{
			"reason": "muted", "droppedBuffered": b.Count, "bucket": b.Bucket})
		_ = r.store.DeleteDigestRows(ctx, b.RowIDs)
		return false
	}
	if sub.Digest == DigestImmediate && b.Bucket == bucketHeld && r.inQuiet(&sub) {
		return false // still quiet: keep holding
	}
	if sub.Digest != DigestImmediate && r.inQuiet(&sub) {
		return false // digest moment inside quiet hours: keep buffering
	}
	if r.deliver(ctx, sub, b.Latest, b.Count, reason) {
		return true // transport failure: rows kept, retried next pass
	}
	if err := r.store.DeleteDigestRows(ctx, b.RowIDs); err != nil {
		r.log.Error("notify: digest rows delete", "sub", sub.ID, "err", err.Error())
	}
	return false
}

// bucketHeld is the notify_digest bucket for immediate deliveries parked
// by quiet hours (flushed when the window ends).
const bucketHeld = "held"

// Audit action vocabulary (every routing decision leaves a row).
const (
	AuditSent    = "notify.sent"    // channel accepted the delivery
	AuditRefused = "notify.refused" // channel terminally refused
	AuditDropped = "notify.dropped" // dispatcher admission drop (terminal)
	AuditFailed  = "notify.failed"  // transport error - will retry
	AuditHeld    = "notify.held"    // parked by quiet hours
	AuditSkipped = "notify.skipped" // muted / unroutable (no send)
)

func subTarget(id string) string { return "subscription:" + id }

// inQuiet reports whether t sits inside the subscription's quiet window.
// Minutes are since LOCAL midnight; a window may wrap midnight
// (22:00-07:00); start == end is an empty window (never quiet). The
// clock is sampled ONCE - a minute rollover between the two reads must
// not split the evaluation.
func (r *Router) inQuiet(sub *Subscription) bool {
	if sub.QuietStart < 0 || sub.QuietEnd < 0 {
		return false
	}
	now := r.now()
	m := now.Hour()*60 + now.Minute()
	s, e := sub.QuietStart, sub.QuietEnd
	if s == e {
		return false
	}
	if s < e {
		return m >= s && m < e
	}
	return m >= s || m < e // wraps midnight
}
