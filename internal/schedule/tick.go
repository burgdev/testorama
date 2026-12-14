package schedule

// tick.go — the scheduler pass (the registry job "schedule.tick", one
// DB-leased single-writer pass per interval on worker-role processes).
// One pass does two things per schedule, settle-first:
//
//  1. SETTLE a pending fire: the tick never inspects in-memory job
//     state — the fired import's durable jobs-table row decides. ok →
//     the failure streak resets; error (or a lease that expired with no
//     outcome — an interrupted run — or a fire that never got claimed)
//     → the streak bumps, and at the alert threshold (and every failed
//     settle beyond it) one schedule.failed outbox event goes out for
//     the notify router.
//  2. FIRE the due slot — but only when no fire is pending (a slow
//     import blocks its schedule's next slot, never piles a second
//     job behind itself). Catch-up: a slot more than a whole period
//     stale was MISSED while the server was down — the deployment
//     policy (skip | run-once) decides; on-time slots fire normally.
//     Either way the slot advances to a future time — no burst replay.
//
// Every fire, skip and settle writes an audit row (actor "system",
// actions schedule.fire / schedule.skipped / schedule.settle); failures
// add the outbox event. All observability writes are best-effort, like
// the registry's own recordRun — a failed audit row must never fail a
// fire.

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/burgdev/testorama/internal/events"
)

// AuditFunc records one audit row (the server bridges auth.AuditWriter;
// shape shared with notify's AuditFunc).
type AuditFunc func(ctx context.Context, actor, action, target string, before, after any)

// EventFunc writes one event_outbox row (project-scoped; the notify
// router tails the same table).
type EventFunc func(ctx context.Context, eventType, projectID string, payload map[string]any)

// EnqueueFunc fires one schedule's action through the EXISTING job
// shapes — the server wires this to its remote-import enqueue path (no
// new execution paths live here). It returns the import job id that the
// settle pass will watch.
type EnqueueFunc func(ctx context.Context, s *Schedule) (jobID string, err error)

// Settle bounds: an unclaimed-but-graceful window before "never ran"
// counts as a failure (the enqueue's RunOnce goroutine claims within
// milliseconds — 15 minutes is a very generous bound that also covers
// a pruned jobs row reaching a dead tick 24 h later).
const settleGrace = 15 * time.Minute

// Scheduler runs the tick. Construct via NewScheduler; the jobs
// registry calls Tick (Interval cadence); tests call it directly.
type Scheduler struct {
	store      *Store
	enqueue    EnqueueFunc
	audit      AuditFunc
	emit       EventFunc
	log        *slog.Logger
	now        func() time.Time
	policy     CatchupPolicy
	alertAfter int // 0 = alerting disabled
}

// SchedulerOptions tunes the scheduler; zero fields take defaults.
type SchedulerOptions struct {
	Log        *slog.Logger
	Now        func() time.Time
	Policy     CatchupPolicy // default skip
	AlertAfter int           // 0 disables; -1 = the default threshold (3)
	Audit      AuditFunc     // no-op when nil
	Event      EventFunc     // no-op when nil
}

// NewScheduler builds the scheduler over the store + enqueue hook.
func NewScheduler(store *Store, enqueue EnqueueFunc, opts SchedulerOptions) *Scheduler {
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Policy == "" {
		opts.Policy = CatchupSkip
	}
	if opts.AlertAfter < 0 {
		opts.AlertAfter = DefaultAlertAfter
	}
	if opts.Audit == nil {
		opts.Audit = func(context.Context, string, string, string, any, any) {}
	}
	if opts.Event == nil {
		opts.Event = func(context.Context, string, string, map[string]any) {}
	}
	return &Scheduler{store: store, enqueue: enqueue, audit: opts.Audit,
		emit: opts.Event, log: opts.Log, now: opts.Now,
		policy: opts.Policy, alertAfter: opts.AlertAfter}
}

// Tick is one scheduler pass. It returns the pass summary for the
// job.run audit row / job.finished event; an error marks the whole pass
// failed (the registry retries on the next interval — per-schedule
// failures are counters, not pass errors).
func (sch *Scheduler) Tick(ctx context.Context) (map[string]any, error) {
	now := sch.now()
	due, err := sch.store.Due(ctx, now.UnixMilli())
	if err != nil {
		return nil, fmt.Errorf("schedule: due read: %w", err)
	}
	summary := map[string]any{"due": len(due), "fired": 0, "skipped": 0, "settled": 0, "failed": 0}
	for _, s := range due {
		if ctx.Err() != nil {
			return summary, ctx.Err()
		}
		settled := sch.settle(ctx, s, now, summary)
		// settle may have just cleared the pending job: reload the row so
		// the fire decision sees the fresh state.
		if settled {
			fresh, err := sch.store.Get(ctx, s.ProjectID, s.ID)
			if err != nil {
				sch.log.Error("schedule: reload after settle", "schedule", s.ID, "err", err.Error())
				continue
			}
			s = fresh
		}
		if s.Enabled && s.PendingJob == "" {
			sch.maybeFire(ctx, s, now, summary)
		}
	}
	return summary, nil
}

// settle resolves a pending fire from the durable jobs row. Returns
// true when the pending state changed (the caller reloads).
func (sch *Scheduler) settle(ctx context.Context, s *Schedule, now time.Time, summary map[string]any) bool {
	if s.PendingJob == "" {
		return false
	}
	jobName := "remote-import:" + s.PendingJob
	outcome, leaseUntil, exists, err := sch.store.ImportOutcome(ctx, jobName)
	if err != nil {
		sch.log.Error("schedule: settle read", "schedule", s.ID, "job", jobName, "err", err.Error())
		return false // DB trouble: retry next pass
	}
	pendingFor := now.UnixMilli() - s.PendingSince
	switch {
	case outcome == "ok":
		sch.audit(ctx, "system", "schedule.settle", "schedule:"+s.ProjectID+"/"+s.ID, nil,
			map[string]any{"job": jobName, "outcome": "ok", "failuresReset": s.ConsecutiveFailures > 0})
		if err := sch.store.RecordSettle(ctx, s.ID, "ok", 0); err != nil {
			sch.log.Error("schedule: settle write", "schedule", s.ID, "err", err.Error())
			return false
		}
		summary["settled"] = summary["settled"].(int) + 1
		return true
	case outcome == "error":
		sch.fail(ctx, s, "import failed", summary)
		return true
	case !exists && pendingFor > settleGrace.Milliseconds():
		// Fired but never claimed, or claimed, finished and pruned while
		// the tick was dead for 24 h — either way nothing will ever settle
		// it. Count it and move on.
		sch.fail(ctx, s, "fire never observed (job row absent)", summary)
		return true
	case !exists:
		return false // just fired: the goroutine hasn't claimed yet (grace)
	case outcome == "" && leaseUntil <= now.UnixMilli() && pendingFor > settleGrace.Milliseconds():
		// Lease expired, no outcome, past the grace window: the run was
		// interrupted (crash / restart mid-import). Idempotent ingest
		// makes a later fire safe; this one counts as failed.
		sch.fail(ctx, s, "import interrupted (lease expired, no outcome)", summary)
		return true
	default:
		return false // still running (lease live) or inside the grace window
	}
}

// fail settles a pending fire as failed: streak bumps, audit row, and
// the schedule.failed outbox event at/beyond the alert threshold.
func (sch *Scheduler) fail(ctx context.Context, s *Schedule, reason string, summary map[string]any) {
	failures := s.ConsecutiveFailures + 1
	if err := sch.store.RecordSettle(ctx, s.ID, "error", failures); err != nil {
		sch.log.Error("schedule: settle-fail write", "schedule", s.ID, "err", err.Error())
		return
	}
	summary["failed"] = summary["failed"].(int) + 1
	summary["settled"] = summary["settled"].(int) + 1
	sch.audit(ctx, "system", "schedule.settle", "schedule:"+s.ProjectID+"/"+s.ID, nil,
		map[string]any{"job": s.PendingJob, "outcome": "error", "reason": reason, "consecutiveFailures": failures})
	if sch.alertAfter > 0 && failures >= sch.alertAfter {
		sch.emit(ctx, EventFailed, s.ProjectID, map[string]any{
			"scheduleId": s.ID, "name": s.Name, "action": s.Action.Type, "url": s.Action.URL,
			"consecutiveFailures": failures, "reason": reason, "job": s.PendingJob,
		})
	}
}

// maybeFire fires the due slot when it is time (next_run_at <= now),
// applying the catch-up policy to stale slots.
func (sch *Scheduler) maybeFire(ctx context.Context, s *Schedule, now time.Time, summary map[string]any) {
	slot := time.UnixMilli(s.NextRunAt)
	if now.Before(slot) {
		return // not due (a settle-only row)
	}
	period := s.Period(slot)
	missed := now.Sub(slot) > period
	if missed && sch.policy == CatchupSkip {
		next, err := s.NextRun(now)
		if err != nil {
			sch.log.Error("schedule: next-run after skip", "schedule", s.ID, "err", err.Error())
			return
		}
		if err := sch.store.RecordFire(ctx, s.ID, s.LastRunAt, next.UnixMilli(), s.PendingJob, s.PendingSince,
			s.ConsecutiveFailures, s.LastOutcome); err != nil {
			sch.log.Error("schedule: skip write", "schedule", s.ID, "err", err.Error())
			return
		}
		summary["skipped"] = summary["skipped"].(int) + 1
		sch.audit(ctx, "system", "schedule.skipped", "schedule:"+s.ProjectID+"/"+s.ID, nil,
			map[string]any{"slot": slot.UnixMilli(), "missedBy": now.Sub(slot).String(),
				"policy": string(CatchupSkip), "nextRun": next.UnixMilli()})
		return
	}
	// Fire (on-time, or catch-up run-once: exactly one fire however many
	// slots were missed — never a burst).
	jobID, err := sch.enqueue(ctx, s)
	nowMs := sch.now().UnixMilli()
	next := slot
	if !missed {
		// Stable cadence: advance from the SLOT, so tick jitter never
		// drifts an every-N schedule.
		if n, nerr := s.NextRun(slot); nerr == nil && !n.IsZero() {
			next = n
		}
	}
	if next.Equal(slot) || !next.After(now) {
		// Missed catch-up fire (or a degenerate next): the next slot is a
		// future one computed from now.
		if n, nerr := s.NextRun(now); nerr == nil && !n.IsZero() {
			next = n
		} else {
			next = now.Add(period)
		}
	}
	if err != nil {
		// The enqueue itself failed (imports plane off, credential gone,
		// SSRF refusal): a failed fire — counted now, no pending job.
		failures := s.ConsecutiveFailures + 1
		if werr := sch.store.RecordFire(ctx, s.ID, nowMs, next.UnixMilli(), "", 0, failures, "error"); werr != nil {
			sch.log.Error("schedule: fire-fail write", "schedule", s.ID, "err", werr.Error())
		}
		summary["failed"] = summary["failed"].(int) + 1
		sch.audit(ctx, "system", "schedule.fire", "schedule:"+s.ProjectID+"/"+s.ID, nil,
			map[string]any{"outcome": "error", "error": err.Error(), "consecutiveFailures": failures,
				"nextRun": next.UnixMilli()})
		if sch.alertAfter > 0 && failures >= sch.alertAfter {
			sch.emit(ctx, EventFailed, s.ProjectID, map[string]any{
				"scheduleId": s.ID, "name": s.Name, "action": s.Action.Type, "url": s.Action.URL,
				"consecutiveFailures": failures, "reason": "enqueue failed: " + err.Error(),
			})
		}
		return
	}
	if err := sch.store.RecordFire(ctx, s.ID, nowMs, next.UnixMilli(), jobID, nowMs,
		s.ConsecutiveFailures, s.LastOutcome); err != nil {
		sch.log.Error("schedule: fire write", "schedule", s.ID, "err", err.Error())
		return // row not updated: the settle pass must not lose this fire
	}
	summary["fired"] = summary["fired"].(int) + 1
	sch.audit(ctx, "system", "schedule.fire", "schedule:"+s.ProjectID+"/"+s.ID, nil,
		map[string]any{"outcome": "enqueued", "job": jobID, "catchup": missed,
			"slot": slot.UnixMilli(), "nextRun": next.UnixMilli()})
}

// OutboxEvent renders the event_outbox row the server's EventFunc
// bridge writes (shared shape so the bridge stays trivial).
func OutboxEvent(projectID string, payload map[string]any) events.Event {
	return events.New(EventFailed, projectID, "", payload)
}
