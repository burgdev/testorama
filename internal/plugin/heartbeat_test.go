package plugin

// heartbeat_test.go — the periodic health.check fan-out (slice 2a):
// bounded frequency, Statuses feed, audit rows, host-stop exit.

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestHeartbeatFeedsStatusesAndAudit: the fan-out probes every running
// plugin each tick, lands LastHealth in Statuses and writes one
// plugin.heartbeat audit row per probe.
func TestHeartbeatFeedsStatusesAndAudit(t *testing.T) {
	sink := &auditSink{}
	h := newHost(t, nil, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	h.auditFn = sink.record
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	h.StartHeartbeats(ctx, MinHeartbeatInterval) // probes once at start
	waitUntil(t, 5*time.Second, func() bool {
		st := h.Statuses()[0]
		return st.LastHealth.Status == "ok" && !st.LastHealthAt.IsZero()
	}, "first heartbeat to land in Statuses")
	if n := countActions(sink, AuditHeartbeat); n < 1 {
		t.Fatalf("audit trail has no heartbeat rows: %v", sink.actions())
	}

	// Bounded frequency: over a short window the row count stays within
	// the tick cadence (one per probe, not a flood).
	cancel()
	first := countActions(sink, AuditHeartbeat)
	time.Sleep(2 * MinHeartbeatInterval)
	if n := countActions(sink, AuditHeartbeat); n > first+1 {
		t.Fatalf("heartbeat rows kept growing after cancel: %d → %d", first, n)
	}
}

// TestHeartbeatFailureAuditsAndBreaks: a plugin that hangs on
// health.check fails the probe (audited), and because probes ride the
// normal call path their timeouts feed the hang streak — the breaker
// opens and later ticks SKIP the disabled plugin.
func TestHeartbeatFailureAuditsAndBreaks(t *testing.T) {
	sink := &auditSink{}
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {
			Env:     map[string]string{"TESTPLUGIN_MODE": "hang"},
			Timeout: 150 * time.Millisecond,
		},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	h.auditFn = sink.record
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h.StartHeartbeats(ctx, MinHeartbeatInterval)

	waitUntil(t, 15*time.Second, func() bool {
		return h.Statuses()[0].State == StateDisabled
	}, "heartbeat timeouts to open the breaker")
	// The audit trail names the failed probes and the opened breaker.
	waitUntil(t, 5*time.Second, func() bool {
		return heartbeatsWith(sink, "health.check failed") >= 1 && sink.contains(AuditCircuitOpened)
	}, "failed-probe heartbeat rows + circuit-open audit")
	if st := h.Statuses()[0]; st.LastHealth.Status != "unreachable" {
		t.Fatalf("LastHealth = %+v, want unreachable", st.LastHealth)
	}
	cancel()
}

// TestHeartbeatSkipsNonRunning: a config-disabled plugin gets no probe,
// no audit row — the fan-out covers RUNNING plugins only.
func TestHeartbeatSkipsNonRunning(t *testing.T) {
	sink := &auditSink{}
	off := false
	h := newHost(t, map[string]PluginOptions{
		"testorama.testplugin": {Enabled: &off},
	}, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	h.auditFn = sink.record
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h.StartHeartbeats(ctx, MinHeartbeatInterval)
	time.Sleep(2 * MinHeartbeatInterval)
	if n := countActions(sink, AuditHeartbeat); n != 0 {
		t.Fatalf("disabled plugin collected %d heartbeat rows, want 0", n)
	}
	if st := h.Statuses()[0]; !st.LastHealthAt.IsZero() {
		t.Fatalf("disabled plugin was probed: %+v", st.LastHealth)
	}
}

// TestHeartbeatOncePerHost: a second StartHeartbeats is refused (warned)
// — one fan-out loop per host.
func TestHeartbeatOncePerHost(t *testing.T) {
	h := newHost(t, nil, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h.StartHeartbeats(ctx, MinHeartbeatInterval)
	buf := &syncBuffer{}
	h.log = slog.New(slog.NewTextHandler(buf, nil))
	h.StartHeartbeats(ctx, MinHeartbeatInterval)
	waitUntil(t, 5*time.Second, func() bool {
		return strings.Contains(buf.String(), "already running")
	}, "duplicate heartbeat start to be warned")
	// And host Stop still completes with the loop registered in wg.
	h.Stop(context.Background())
	if st := h.Statuses()[0]; st.State != StateStopped {
		t.Fatalf("state after stop: %s", st.State)
	}
}

// TestHeartbeatStartRacesStop: StartHeartbeats concurrent with host
// Stop must never register its WaitGroup entry after Stop's Wait
// observed zero (the loop would outlive the host and audit into a
// stopped host). Stress loop; meaningful under -race.
func TestHeartbeatStartRacesStop(t *testing.T) {
	for i := 0; i < 60; i++ {
		h := newHost(t, nil, func(string) {})
		if err := h.Load(context.Background()); err != nil {
			t.Fatalf("Load: %v", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			h.StartHeartbeats(ctx, MinHeartbeatInterval)
			cancel() // unblock the loop the moment it exists
		}()
		go func() {
			defer wg.Done()
			h.Stop(context.Background())
		}()
		wg.Wait()
		// Whichever side won the race, the fan-out is fully settled now:
		// either it never started, or Stop's wg.Wait awaited its Done —
		// which runs after the heartbeating flag was restored.
		h.mu.Lock()
		beating := h.heartbeating
		h.mu.Unlock()
		if beating {
			t.Fatalf("iteration %d: heartbeat loop still marked running after Stop returned", i)
		}
	}
}

// TestHeartbeatMidTickDisableNoSpuriousRow: a plugin that goes
// non-running between a tick's snapshot and its probe must not log a
// spurious "not running" heartbeat failure row — the guard re-checks
// the live state before auditing the failure.
func TestHeartbeatMidTickDisableNoSpuriousRow(t *testing.T) {
	sink := &auditSink{}
	h := newHost(t, nil, func(root string) {
		writePlugin(t, root, "tp", testPluginManifest, testPluginBin, "testplugin")
	})
	h.auditFn = sink.record
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	id := h.Statuses()[0].ID

	// Sanity: a running probe audits exactly one healthy row.
	h.beatOne(context.Background(), id)
	if n := countActions(sink, AuditHeartbeat); n != 1 {
		t.Fatalf("healthy probe rows = %d, want 1", n)
	}
	// The stale-snapshot case: the plugin goes non-running AFTER the
	// snapshot decided to probe it — Health refuses with not-running and
	// the guard must skip the failure row instead of auditing it.
	h.find(id).setState(StateDisabled, "disabled mid-tick (test)")
	h.beatOne(context.Background(), id)
	if n := countActions(sink, AuditHeartbeat); n != 1 {
		t.Fatalf("mid-tick disable produced %d heartbeat rows total, want exactly the one healthy probe", n)
	}
}

func countActions(s *auditSink, action string) int {
	n := 0
	for _, a := range s.actions() {
		if a == action {
			n++
		}
	}
	return n
}

func heartbeatsWith(s *auditSink, substr string) int {
	n := 0
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.ev {
		if e.Action == AuditHeartbeat && strings.Contains(e.Detail, substr) {
			n++
		}
	}
	return n
}
