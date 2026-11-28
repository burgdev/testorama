package plugin

// detector_rearm_test.go — THE ORACLE FIRST (add-detector-plugin-protocol,
// fix round, zone P): THE RE-ARM RACES THE WATCHER. DisablePlugin followed
// at once by EnablePlugin must read as what it is — a deliberate stop and
// a new arm — never as a crash (design 2.1, THE SENT CONTRACT: a deliberate
// stop is not a crash). The seed-trigger lane found the old supervise loop
// reading the death of the process the disable killed as an unplanned
// death: it detached the process the re-arm had just attached, counted a
// crash against the breaker streak, and respawned under a second loop.
//
// The oracles, red first:
//
//   - P1: disable then enable at once, NO settle, 20 cycles in a tight
//     loop — exactly two spawn epochs per cycle (the process the disable
//     ends and the process the enable arms, so the epoch counter moves by
//     exactly one per cycle), zero crash records, exactly one supervise
//     loop at the end (counted from a goroutine dump: the loop's frame is
//     on its stack wherever it waits), and the plugin answers a call.
//   - P3: a REAL crash — the current process killed by the pid the host
//     started it with — is still exactly one crash record and exactly one
//     restart, from a steady start and right after a re-arm: the guard
//     must not swallow real deaths.
//
// P2 (the mutant: the guard removed) and P4 (the existing stop, disable
// and breaker rows stay green) are run by hand and reported with this
// file's lines; nothing here is skipped.
//
// THE WINDOW ORACLES (the final review's addendum, fix round 2) live in
// supervise_window_test.go: P1 lands in the narrow windows only when the
// scheduler happens to, so it catches the loop's guards in pairs and
// probabilistically; there each guard is pinned ALONE in ITS window,
// deterministically, through a test-only hold in spawnAndHandshake.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// superviseFrames counts the live supervise loops in this test process by
// a goroutine dump: one count per `(*pluginState).supervise` frame. The
// frame is on a loop's stack wherever it waits — its own select, its
// backoff sleep, a spawn — so the dump is a loop COUNT, not a sample of a
// state a loop may be passing through. A test takes a BASELINE before it
// starts its host and asserts on the delta, so a loop another test left
// behind can never be blamed on (or hide inside) this one.
func superviseFrames() int {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			return strings.Count(string(buf[:n]), "(*pluginState).supervise(")
		}
		buf = make([]byte, 2*len(buf)) // the dump was cut: the process has more goroutines than the buffer
	}
}

// crashRecords counts the audit rows a deliberate stop must never write:
// a crash, a restart and an opened breaker.
func crashRecords(sink *auditSink) (crashed, restarted, opened int) {
	return countActions(sink, AuditCrashed), countActions(sink, AuditRestarted), countActions(sink, AuditCircuitOpened)
}

// streak reads the plugin's crash and timeout streaks under its lock.
func streak(p *pluginState) (consec, consecTO int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.consec, p.consecTO
}

// settleAfterCycles waits, bounded, for the plugin to be running with
// exactly the supervise loops it began with, and answers the loop count
// it saw when the wait ended (the caller reports it: a stale loop that
// never leaves is the finding, not a timeout).
func settleAfterCycles(t *testing.T, h *Host, wantLoops int) int {
	t.Helper()
	waitRunning(t, h)
	deadline := time.Now().Add(5 * time.Second)
	n := superviseFrames()
	for time.Now().Before(deadline) && n != wantLoops {
		time.Sleep(10 * time.Millisecond)
		n = superviseFrames()
	}
	return n
}

// P1: the re-arm at once — DisablePlugin followed immediately by
// EnablePlugin, no settle between the two — repeated in a tight loop of
// 20 cycles, in the four shapes the race takes. Whatever the shape, no
// death is a crash, no stale loop survives, and the plugin serves.
//
//   - no wait at all: the cycles run back-to-back (~100 µs each). A loop
//     the next cycle supersedes before it spawned never spawns: the
//     epoch moves by AT MOST one per cycle (a stale loop that respawned
//     would move it further).
//   - at the arm: before each disable the test waits only for the
//     enable's ATTACH (the epoch), never for the settle — so the disable
//     lands on the process as early as the 10 ms poll of the epoch can
//     reach it: on the handshake or just after it. Exactly one spawn per
//     arm.
//   - held in its handshake: the mid-spawn window by construction. The
//     double's start gate (TESTPLUGIN_START_GATE_FILE) is closed before
//     the cycles, so every re-armed process provably sits inside its
//     initialize until the disable kills it; the gate opens once, after
//     the cycles, for the last arm. Exactly one spawn per arm.
//   - at running pace: before each disable the test waits for running,
//     then disables and enables at once — every disable kills a LIVE
//     process whose loop sits in its serve select: the death-branch
//     window the seed-trigger lane reported ([api_disabled api_enabled
//     plugin.crashed plugin.started plugin.restarted], three epochs).
//     Exactly one spawn per arm.
//
// One spawn per arm is two spawn epochs per cycle: the process the
// disable ends and the process the enable arms.
func TestDetectorRearmDisableEnableAtOnceIsNotACrash(t *testing.T) {
	const cycles = 20
	// atTheArm is the ready hook of the shapes that disable as early as an
	// arm can be observed attached: before each cycle after the first, wait
	// for the PREVIOUS enable's attach (its epoch), nothing more.
	atTheArm := func(t *testing.T, h *Host, cycle int, prev int64) {
		if cycle > 1 {
			waitUntil(t, 5*time.Second, func() bool { return h.SpawnEpoch(detPluginID) > prev }, "the previous enable's attach")
		}
	}
	for _, shape := range []struct {
		name string
		// ready runs before each cycle's disable; for cycles after the first,
		// prev is the epoch read right after the previous cycle's enable (its
		// attach may still be pending).
		ready       func(t *testing.T, h *Host, cycle int, prev int64)
		exactSpawns bool
		// gated closes the double's start gate after the first spawn, so
		// every re-armed process is held inside its handshake.
		gated bool
	}{
		{name: "no wait at all"},
		{name: "at the arm", ready: atTheArm, exactSpawns: true},
		{name: "held in its handshake", ready: atTheArm, exactSpawns: true, gated: true},
		{name: "at running pace", ready: func(t *testing.T, h *Host, cycle int, prev int64) { waitRunning(t, h) }, exactSpawns: true},
	} {
		t.Run(shape.name, func(t *testing.T) {
			base := superviseFrames()
			sink := &auditSink{}
			env := map[string]string(nil)
			gate := filepath.Join(t.TempDir(), "gate")
			if shape.gated {
				// Open for the first spawn: the host's Start settles at once.
				if err := os.WriteFile(gate, nil, 0o600); err != nil {
					t.Fatal(err)
				}
				env = map[string]string{"TESTPLUGIN_START_GATE_FILE": gate}
			}
			// A short backoff, so a stale loop that still means to respawn
			// does so well inside the settle window and is seen by the
			// epoch count.
			h := startDetectorHost(t, "ok", env, func(o *Options) {
				o.Backoff = 20 * time.Millisecond
				o.HandshakeTimeout = 5 * time.Second
			}, sink, false)
			waitRunning(t, h)
			if shape.gated {
				// Closed: every later spawn waits inside its initialize until the
				// gate opens again, after the cycles.
				if err := os.Remove(gate); err != nil {
					t.Fatal(err)
				}
			}
			if got := superviseFrames(); got != base+1 {
				t.Fatalf("a started plugin runs exactly one supervise loop: %d live, baseline %d", got, base)
			}
			p := h.find(detPluginID)
			e0 := h.SpawnEpoch(detPluginID)
			if e0 == 0 {
				t.Fatal("SpawnEpoch must be set once the plugin spawned")
			}

			began := time.Now()
			prev := e0
			for i := 1; i <= cycles; i++ {
				if shape.ready != nil {
					shape.ready(t, h, i, prev)
				}
				if err := h.DisablePlugin(detPluginID, "re-arm oracle"); err != nil {
					t.Fatalf("cycle %d: DisablePlugin: %v", i, err)
				}
				// NO settle: the re-arm lands while the old loop has not
				// observed the death of the process the disable just killed.
				if err := h.EnablePlugin(detPluginID); err != nil {
					t.Fatalf("cycle %d: EnablePlugin at once after the disable: %v", i, err)
				}
				prev = h.SpawnEpoch(detPluginID)
			}
			t.Logf("%d disable/enable cycles with no settle took %s", cycles, time.Since(began).Round(time.Millisecond))
			if shape.gated {
				// Open: the last arm's process completes its handshake.
				if err := os.WriteFile(gate, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}

			loops := settleAfterCycles(t, h, base+1)
			crashed, restarted, opened := crashRecords(sink)
			consec, consecTO := streak(p)
			e1 := h.SpawnEpoch(detPluginID)
			st := h.Statuses()[0]

			if loops != base+1 {
				t.Errorf("supervise loops for the plugin after the cycles: %d, want exactly %d (baseline %d + 1): a stale loop survived the re-arm", loops, base+1, base)
			}
			if crashed != 0 || opened != 0 {
				t.Errorf("crash records for %d deliberate stops: plugin.crashed=%d plugin.circuit_open=%d, want 0 and 0", cycles, crashed, opened)
			}
			if restarted != 0 || st.Restarts != 0 {
				t.Errorf("restarts for %d deliberate stops: plugin.restarted=%d Statuses.Restarts=%d, want 0 and 0", cycles, restarted, st.Restarts)
			}
			if consec != 0 || consecTO != 0 {
				t.Errorf("breaker streaks after %d deliberate stops: crash %d, timeout %d, want 0 and 0", cycles, consec, consecTO)
			}
			if e1 > e0+cycles || e1 < e0+1 || (shape.exactSpawns && e1 != e0+cycles) {
				t.Errorf("spawn epochs over %d cycles: %d then %d, want at most %d and exactly %d in this shape (one spawn per arm: two epochs per cycle, the process the disable ends and the process the enable arms)", cycles, e0, e1, e0+cycles, e0+cycles)
			}
			if st.State != StateRunning {
				t.Errorf("state after the cycles: %s, want running (last error %q)", st.State, st.LastError)
			}

			// The plugin answers: a detector call over the wire and a health
			// round trip, both on the process the last arm started.
			prov := onlyProvider(t, h)
			wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
			if _, err := h.Health(context.Background(), detPluginID); err != nil {
				t.Errorf("health.check after the cycles: %v", err)
			}
		})
	}
}

// P3: a real crash — the current process killed by the pid the host
// started it with — is still a crash: exactly one plugin.crashed row,
// exactly one plugin.restarted row, one restart counted, one new spawn,
// still one loop, and the respawned process serves. Twice: from a steady
// start, and right after a re-arm (the death of the process the disable
// ended counted nothing; the death of the process the enable armed counts
// once).
func TestDetectorRearmRealCrashOfTheCurrentProcessIsStillACrash(t *testing.T) {
	for _, tc := range []struct {
		name   string
		rearm  bool
		cycles int
	}{
		{name: "from a steady start"},
		{name: "right after a re-arm", rearm: true, cycles: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := superviseFrames()
			sink := &auditSink{}
			h := startDetectorHost(t, "ok", nil, func(o *Options) { o.Backoff = 20 * time.Millisecond }, sink, false)
			waitRunning(t, h)
			p := h.find(detPluginID)
			sink.enforceOrder(p) // the crash rows below must precede the state they publish
			for i := 1; i <= tc.cycles; i++ {
				if err := h.DisablePlugin(detPluginID, "re-arm oracle"); err != nil {
					t.Fatalf("cycle %d: DisablePlugin: %v", i, err)
				}
				if err := h.EnablePlugin(detPluginID); err != nil {
					t.Fatalf("cycle %d: EnablePlugin: %v", i, err)
				}
			}
			if loops := settleAfterCycles(t, h, base+1); loops != base+1 {
				t.Fatalf("supervise loops before the crash: %d, want %d", loops, base+1)
			}
			e0 := h.SpawnEpoch(detPluginID)
			if c, r, _ := crashRecords(sink); c != 0 || r != 0 {
				t.Fatalf("before the crash the trail holds no crash and no restart: %d, %d", c, r)
			}

			// THE CRASH: the current process, by the pid the host started it with.
			pr := p.getProc()
			if pr == nil || pr.cmd.Process == nil {
				t.Fatal("no live process to crash")
			}
			pid := pr.cmd.Process.Pid
			if err := pr.cmd.Process.Kill(); err != nil {
				t.Fatalf("kill pid %d: %v", pid, err)
			}
			waitUntil(t, 5*time.Second, func() bool { return detState(h) != StateRunning }, "the crash to be detected")
			waitRunning(t, h)
			// The restart row follows the Running transition on the supervise
			// goroutine; the loop count settles with it.
			if loops := settleAfterCycles(t, h, base+1); loops != base+1 {
				t.Errorf("supervise loops after the crash: %d, want exactly %d", loops, base+1)
			}

			crashed, restarted, opened := crashRecords(sink)
			st := h.Statuses()[0]
			consec, _ := streak(p)
			e1 := h.SpawnEpoch(detPluginID)
			if crashed != 1 || restarted != 1 {
				t.Errorf("a real crash is exactly one crash record and one restart record: plugin.crashed=%d plugin.restarted=%d", crashed, restarted)
			}
			if opened != 0 || st.State != StateRunning {
				t.Errorf("one crash does not open the breaker (three in a row do): plugin.circuit_open=%d state=%s", opened, st.State)
			}
			if st.Restarts != 1 || consec != 1 {
				t.Errorf("restarts=%d crash streak=%d after one real crash, want 1 and 1", st.Restarts, consec)
			}
			if e1 != e0+1 {
				t.Errorf("spawn epochs across the crash: %d then %d, want exactly one respawn", e0, e1)
			}
			if late := sink.lateRows(); len(late) != 0 {
				t.Errorf("the crash rows precede the state they publish: %v", late)
			}
			next := p.getProc()
			if next == nil || next == pr || next.cmd.Process.Pid == pid {
				t.Errorf("after the crash a NEW process is attached (pid %d)", pid)
			}
			prov := onlyProvider(t, h)
			wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
			if _, err := h.Health(context.Background(), detPluginID); err != nil {
				t.Errorf("health.check after the respawn: %v", err)
			}
		})
	}
}

// The record of a stop that is NOT a crash, pinned beside P1 so the guard
// is read with its opposite: the process a disable kills dies, the
// written call it abandons answers ErrStopped, and the trail carries the
// API rows alone. (The full row is TestDetectorSeamOperatorDisable
// AbandonsInFlightAsStopped; this one only pins that no crash row is
// written when the loop observes the death AFTER a settle.)
func TestDetectorRearmPlainDisableWritesNoCrashRow(t *testing.T) {
	sink := &auditSink{}
	h := startDetectorHost(t, "ok", nil, nil, sink, false)
	waitRunning(t, h)
	prov := onlyProvider(t, h) // taken while running: a disabled plugin exposes none
	if err := h.DisablePlugin(detPluginID, "a plain disable"); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	waitState(t, h, detPluginID, StateDisabled)
	waitUntil(t, 5*time.Second, func() bool { return h.find(detPluginID).getProc() == nil }, "the disabled plugin to hold no process")
	if crashed, restarted, opened := crashRecords(sink); crashed != 0 || restarted != 0 || opened != 0 {
		t.Fatalf("a plain disable writes no crash, restart or breaker row: %d, %d, %d (%v)", crashed, restarted, opened, sink.actions())
	}
	if !sink.contains(AuditAPIDisabled) {
		t.Fatalf("the API row is the record of the stop: %v", sink.actions())
	}
	if _, err := prov.Detect(context.Background(), "failing-file", nil, twoInputs); !errors.Is(err, ErrCircuitOpen) {
		t.Errorf("after the disable a call is the breaker's own refusal: %v", err)
	}
}
