package plugin

// host_admin.go — runtime enable/disable over the host (openspec:
// add-plugin-system, slice 2b): the admin API's operator stop/re-arm,
// consumed by the server's plugin routes. The breaker's disable semantics
// are unchanged (D-S1.4: no auto-re-enable) — an API enable is an
// explicit operator re-arm, the same authority a reload/restart carries.
//
// Concurrency stance: DisablePlugin must win against EVERY interleaving
// of the supervise loop (spawning, handshaking, serving, backing off),
// and so must a re-arm that follows it at once. Three windows are closed
// by construction, each a locked step in host.go:
//
//   - MID-SPAWN: supervise's Starting→Running transition runs through
//     setRunningIfCurrent — an atomic (under p.mu) check-then-set that
//     refuses to overwrite Disabled. A disable that lands first leaves
//     the fresh process to be killed by that check; one that lands after
//     sees the attached process and kills it directly.
//   - MID-BACKOFF: beginSpawn, the loop's gate before a spawn, re-checks
//     the state, so a disable during the sleep ends the loop instead of
//     respawning.
//   - THE RE-ARM BEFORE THE LOOP SAW EITHER (a disable and its enable at
//     once): the old loop's process is no longer the plugin's and its
//     loop generation is no longer the plugin's, so every step it still
//     has to take records nothing and ends it — no detach of the process
//     the enable armed, no crash count, no restart, no second loop
//     (pluginState.loopGen; the invariant at supervise's death branch).

import (
	"errors"
	"fmt"
)

// DisablePlugin stops one plugin at runtime (admin API): the process is
// killed, the state becomes disabled, and in-flight hook calls observe
// ErrCircuitOpen through the usual state-based refusal — the transform
// fail policy decides their fate exactly like a breaker disable. New
// batches simply see a shorter chain (a disabled plugin exposes no
// hooks, D-S2a.2). Idempotent: disabling a disabled plugin is a no-op.
// Re-arm with EnablePlugin (or a reload).
func (h *Host) DisablePlugin(id, reason string) error {
	p := h.find(id)
	if p == nil {
		return ErrNotFound
	}
	if reason == "" {
		reason = "disabled via admin API"
	}
	p.mu.Lock()
	st := p.state
	p.mu.Unlock()
	switch st {
	case StateStopped:
		return fmt.Errorf("plugin %s: disable refused in state stopped (host already unloaded it)", id)
	case StateDisabled:
		return nil // idempotent (breaker or a prior API disable)
	}
	// Marked stopping BEFORE the state and the kill (design 2.1, THE SENT
	// CONTRACT): a written call the disable abandons answers ErrStopped,
	// never a crash the plugin never caused.
	p.markStopping(errors.New(reason))
	p.setState(StateDisabled, reason)
	// Re-read the process AFTER publishing the state: a spawn that
	// attached mid-disable is either visible here (killed now) or caught
	// by supervise's setRunningIfCurrent check (killed there). Either
	// way no process outlives the disable.
	p.mu.Lock()
	pr := p.proc
	p.proc = nil
	p.mu.Unlock()
	if pr != nil {
		pr.kill(errors.New(reason))
	}
	h.audit(AuditAPIDisabled, id, string(st), string(StateDisabled), reason)
	return nil
}

// EnablePlugin re-arms a disabled plugin (admin API): streaks reset, a
// fresh supervise loop starts. Refused for plugins disabled by CONFIG
// (edit plugins.yaml and reload — the file is the authority there), for
// non-disabled states, and after the host stopped.
func (h *Host) EnablePlugin(id string) error {
	h.mu.Lock()
	if h.stopped {
		h.mu.Unlock()
		return errors.New("plugin: enable refused: host is stopped (reload or restart re-arms)")
	}
	var p *pluginState
	for _, c := range h.plugins {
		if c.manifest.ID == id {
			p = c
			break
		}
	}
	if p == nil {
		h.mu.Unlock()
		return ErrNotFound
	}
	p.mu.Lock()
	if p.state != StateDisabled {
		st := p.state
		p.mu.Unlock()
		h.mu.Unlock()
		return fmt.Errorf("plugin %s: enable refused in state %s (only disabled plugins re-arm)", id, st)
	}
	if !p.enabledByConfig() {
		p.mu.Unlock()
		h.mu.Unlock()
		return fmt.Errorf("plugin %s: disabled by config (plugins.yaml enabled: false) — edit the config and reload; the API never overrides the file", id)
	}
	// Re-arm: leave Disabled before supervise's loop-top check can see it;
	// clear the failure streaks so the re-arm starts from a clean slate.
	p.state = StateLoaded
	p.lastErr = "re-armed via admin API"
	p.consec, p.consecTO = 0, 0
	p.stopping, p.stopCause = false, nil // the re-armed plugin's next process starts unmarked
	// The NEW loop's generation is taken under the same lock as the
	// transition, before its goroutine exists: from here on every step of
	// the loop the disable ended is stale (pluginState.loopGen) — the
	// death it may still be about to observe, or the handshake failure the
	// disable caused, is recorded as nothing.
	p.loopGen++
	gen := p.loopGen
	close(p.changed)
	p.changed = make(chan struct{})
	p.mu.Unlock()
	// wg.Add under the SAME critical section that observes !stopped (the
	// StartHeartbeats pattern): a concurrent Stop's Wait can never race a
	// late Add, so no supervise loop outlives the host.
	h.wg.Add(1)
	h.mu.Unlock()
	h.audit(AuditAPIEnabled, id, string(StateDisabled), string(StateLoaded), "re-armed via admin API")
	go p.supervise(gen) // supervise owns its own wg.Done
	return nil
}
