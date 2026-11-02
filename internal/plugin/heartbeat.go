package plugin

// heartbeat.go — periodic health.check fan-out (openspec: add-plugin-system,
// slice 2a plumbing; the server's config-driven start is slice 2b wiring).
//
// Stance (the design doc is silent beyond task 1.1's "periodic health
// heartbeat"; decisions recorded in the change's design.md):
//
//   - OFF BY DEFAULT: nothing runs until StartHeartbeats is called — the
//     slice-2b server decides from config (no heartbeat key exists in
//     plugins.yaml today; wiring one is server-lane work).
//   - BOUNDED FREQUENCY: the interval is clamped to ≥ MinHeartbeatInterval
//     and one audit event fires per probed plugin per tick — a stuck
//     plugin cannot flood the audit trail faster than the ticker.
//   - FEEDS THE SAME SURFACE AS Health: every probe lands in Statuses
//     (LastHealth/LastHealthAt) whether it came from the heartbeat or an
//     explicit operator call.
//   - PROBE FAILURES COUNT: a heartbeat health.check goes through the
//     normal call path, so its timeouts feed the hang streak — a plugin
//     that only ever hangs on health checks still reaches the breaker.
//   - STOPS WITH THE HOST: the loop exits on ctx cancellation or host
//     Stop (it is registered in the host's WaitGroup).

import (
	"context"
	"time"
)

// Heartbeat cadence bounds.
const (
	// DefaultHeartbeatInterval is the cadence used when interval <= 0.
	DefaultHeartbeatInterval = 30 * time.Second
	// MinHeartbeatInterval clamps operator error away from a busy-loop.
	MinHeartbeatInterval = time.Second
)

// StartHeartbeats runs the periodic health.check fan-out until ctx ends
// or the host stops. Each tick probes every RUNNING plugin and records
// one plugin.heartbeat audit event per plugin (ok or failed). Plugins in
// other states are skipped — no wire call, no audit row. Idempotent per
// host: starting twice logs a warning and keeps the first loop.
func (h *Host) StartHeartbeats(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = DefaultHeartbeatInterval
	}
	if interval < MinHeartbeatInterval {
		interval = MinHeartbeatInterval
	}
	h.mu.Lock()
	if h.heartbeating || h.stopped {
		h.mu.Unlock()
		h.log.Warn("plugin: heartbeat fan-out already running (ignored)")
		return
	}
	h.heartbeating = true
	// wg.Add under the SAME critical section that observes !stopped: a
	// concurrent Stop's wg.Wait (which runs after setting stopped) can
	// never race a late Add — either this Add strictly precedes Stop's
	// Wait (the loop is awaited before Stop returns) or Stop already won
	// (no loop starts, no goroutine outlives the host to audit into it).
	h.wg.Add(1)
	h.mu.Unlock()
	restore := func() {
		h.mu.Lock()
		h.heartbeating = false
		h.mu.Unlock()
	}
	go func() {
		defer h.wg.Done()
		defer restore()
		t := time.NewTicker(interval)
		defer t.Stop()
		h.beat(ctx) // probe once at start: an operator enabling the
		// heartbeat wants signal now, not after one silent interval.
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if h.isStopped() {
					return
				}
				h.beat(ctx)
			}
		}
	}()
}

// beat is one fan-out tick: probe every running plugin, record the view,
// audit one row each.
func (h *Host) beat(ctx context.Context) {
	for _, p := range h.Statuses() {
		if p.State != StateRunning {
			continue
		}
		h.beatOne(ctx, p.ID)
	}
}

// beatOne probes one plugin and audits its row. The Statuses snapshot
// can be stale by the time the probe returns: a plugin that went
// non-running mid-tick (config flip or the breaker) must not log a
// spurious "not running" failure row — re-check the live state before
// auditing a failure.
func (h *Host) beatOne(ctx context.Context, id string) {
	res, err := h.Health(ctx, id)
	switch {
	case err != nil:
		if ps := h.find(id); ps == nil || ps.curState() != StateRunning {
			return // went non-running mid-tick — not a health failure
		}
		h.audit(AuditHeartbeat, id, string(StateRunning), string(StateRunning),
			"health.check failed: "+err.Error())
	case res.Status != "ok":
		h.audit(AuditHeartbeat, id, string(StateRunning), string(StateRunning),
			"health: "+res.Status+" "+res.Detail)
	default:
		h.audit(AuditHeartbeat, id, string(StateRunning), string(StateRunning), "health: ok")
	}
}

func (h *Host) isStopped() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.stopped
}
