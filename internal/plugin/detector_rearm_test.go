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
//     loop at the end (the loops of THIS subtest's host, counted from the
//     goroutine dump's frames that carry the subtest's own goroutine label),
//     and the plugin answers a call.
//
// TWO ANCHORS, TWO CASES of fix-test-mechanics-batch-9 (the rig read this
// test red at two lines the tip could not explain):
//
//   - THE WAIT'S ANCHOR IS READ BEFORE THE ENABLE. The shapes that wait for
//     the previous enable's attach compare the live spawn epoch against an
//     anchor; read AFTER EnablePlugin returned (the tip's shape), the
//     anchor could already hold the attach — the enable starts the re-arm's
//     loop on its own goroutine, which attaches 0.6 ms in — and the next
//     wait was then unsatisfiable at any budget: `timed out waiting for the
//     previous enable's attach`, once per shape under the rig. The anchor is
//     read before the enable now, where the epoch is stable (the disable
//     took the process away; only a loop's attach moves it); P2-a
//     (rearm_dump_test.go) holds the order. The wait itself goes through
//     waitAttach, whose timeout dumps the host's state before it fails.
//   - THE LOOP COUNT IS THIS SUBTEST's OWN. A process-wide baseline read
//     before the host started could still hold the previous subtest's dying
//     supervise frame (Host.Stop returns before the goroutine's return
//     completes): `a started plugin runs exactly one supervise loop: 1 live,
//     baseline 1`. The count reads the dump's frames that carry this
//     subtest's goroutine label (rearm_loop_count_test.go); no baseline is
//     read.
//
// THE ORACLES, continued:
//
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

// superviseFrames counts every supervise frame in this test process's
// goroutine dump: the frame is on a loop's stack wherever it waits — its
// own select, its backoff sleep, a spawn. It is a CONTEXT count for the
// dump and the mechanics cell, never a test's oracle: the re-arm tests
// count the loops of THIS subtest's host through the labelled dump
// (labelledLoopFrames, rearm_loop_count_test.go).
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

// settleLoops waits, bounded, for the plugin to be running with exactly the
// one labelled supervise loop this subtest's host began, and answers the
// labelled loop count it saw when the wait ended (the caller reports it: a
// stale loop that never leaves is the finding, not a timeout).
func settleLoops(t *testing.T, h *Host, label string) int {
	t.Helper()
	waitRunning(t, h)
	deadline := time.Now().Add(5 * time.Second)
	n := labelledLoopFrames(label).supervise
	for time.Now().Before(deadline) && n != 1 {
		time.Sleep(rearmWaitPoll)
		n = labelledLoopFrames(label).supervise
	}
	return n
}

// rearmFacts is what a ready hook and its wait need: the subtest's label
// (the goroutine label its host's loops carry), the shape's name and the
// test's audit sink — the dump's facts on a timeout.
type rearmFacts struct {
	label string
	shape string
	sink  *auditSink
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
	// for the PREVIOUS enable's ATTACH (the epoch), never for the settle — so
	// the disable lands on the process as early as the 10 ms poll of the epoch
	// can reach it: on the handshake or just after it. Exactly one spawn per
	// arm. The wait goes through waitAttach (rearm_dump_test.go): its timeout
	// dumps the host's state before it fails.
	atTheArm := func(t *testing.T, h *Host, facts rearmFacts, cycle int, prev int64) {
		if cycle > 1 {
			waitAttach(t, h, facts.sink, facts.label, facts.shape, cycle, prev)
		}
	}
	for _, shape := range []struct {
		name string
		// ready runs before each cycle's disable; for cycles after the first,
		// prev is the anchor: the epoch read after the previous cycle's
		// disable and BEFORE its enable — stable until that enable's attach.
		ready       func(t *testing.T, h *Host, facts rearmFacts, cycle int, prev int64)
		exactSpawns bool
		// gated closes the double's start gate after the first spawn, so
		// every re-armed process is held inside its handshake.
		gated bool
	}{
		{name: "no wait at all"},
		{name: "at the arm", ready: atTheArm, exactSpawns: true},
		{name: "held in its handshake", ready: atTheArm, exactSpawns: true, gated: true},
		{name: "at running pace", ready: func(t *testing.T, h *Host, facts rearmFacts, cycle int, prev int64) { waitRunning(t, h) }, exactSpawns: true},
	} {
		t.Run(shape.name, func(t *testing.T) {
			sink := &auditSink{}
			facts := rearmFacts{label: t.Name(), shape: shape.name, sink: sink}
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
			// epoch count. The host's loops carry this subtest's label.
			h := startDetectorHostLabelled(facts.label, t, "ok", env, func(o *Options) {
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
			// THIS SUBTEST's OWN loop count: exactly one, no baseline read.
			if got := labelledLoopFrames(facts.label).supervise; got != 1 {
				t.Fatalf("a started plugin runs exactly one supervise loop: %d live, want 1", got)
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
					shape.ready(t, h, facts, i, prev)
				}
				if err := h.DisablePlugin(detPluginID, "re-arm oracle"); err != nil {
					t.Fatalf("cycle %d: DisablePlugin: %v", i, err)
				}
				// THE ANCHOR IS READ BEFORE THE ENABLE (P2-a holds the order):
				// the next cycle's wait compares the live epoch against this
				// value, and the enable starts its loop on another goroutine,
				// which attaches in under a millisecond — an anchor read AFTER
				// the enable could already hold the attach it awaits, and the
				// wait would be unsatisfiable at any budget. Between the
				// disable and the enable the epoch is stable: the disable took
				// the process away, and only a loop's attach moves it.
				prev = h.SpawnEpoch(detPluginID)
				// NO settle: the re-arm lands while the old loop has not
				// observed the death of the process the disable just killed.
				if err := enablePluginLabelled(facts.label, h, detPluginID); err != nil {
					t.Fatalf("cycle %d: EnablePlugin at once after the disable: %v", i, err)
				}
			}
			t.Logf("%d disable/enable cycles with no settle took %s", cycles, time.Since(began).Round(time.Millisecond))
			if shape.gated {
				// Open: the last arm's process completes its handshake.
				if err := os.WriteFile(gate, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}

			loops := settleLoops(t, h, facts.label)
			crashed, restarted, opened := crashRecords(sink)
			consec, consecTO := streak(p)
			e1 := h.SpawnEpoch(detPluginID)
			st := h.Statuses()[0]

			if loops != 1 {
				t.Errorf("supervise loops for the plugin after the cycles: %d, want exactly 1: a stale loop survived the re-arm, or this host's loop began outside the subtest's label", loops)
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
// still one loop (this subtest's own, by its label), and the respawned
// process serves. Twice: from a steady start, and right after a re-arm
// (the death of the process the disable ended counted nothing; the death
// of the process the enable armed counts once).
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
			label := t.Name() // this subtest's loops carry its label: the count is its own
			sink := &auditSink{}
			h := startDetectorHostLabelled(label, t, "ok", nil, func(o *Options) { o.Backoff = 20 * time.Millisecond }, sink, false)
			waitRunning(t, h)
			p := h.find(detPluginID)
			sink.enforceOrder(p) // the crash rows below must precede the state they publish
			for i := 1; i <= tc.cycles; i++ {
				if err := h.DisablePlugin(detPluginID, "re-arm oracle"); err != nil {
					t.Fatalf("cycle %d: DisablePlugin: %v", i, err)
				}
				if err := enablePluginLabelled(label, h, detPluginID); err != nil {
					t.Fatalf("cycle %d: EnablePlugin: %v", i, err)
				}
			}
			if loops := settleLoops(t, h, label); loops != 1 {
				t.Fatalf("supervise loops before the crash: %d, want 1", loops)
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
			if loops := settleLoops(t, h, label); loops != 1 {
				t.Errorf("supervise loops after the crash: %d, want exactly 1", loops)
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
