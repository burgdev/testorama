package plugin

// supervise_window_test.go: ONE ORACLE PER WINDOW (add-detector-plugin-protocol,
// fix round 2, the final review's addendum F4 and F5, zone P). P1
// (detector_rearm_test.go) drives the re-arm race in four shapes and
// catches the supervise loop's guards only in PAIRS, and only when the
// scheduler happens to drop a cycle into a narrow window; a mutant that
// removes ONE guard alone flips between killed and survived across runs, so
// its survivors prove nothing. Here every guard is pinned ALONE, in ITS
// window, landed deterministically every time:
//
//   - W1, between beginSpawn and the attach (attachIfCurrent's check). The
//     test holds the replaced loop at the point through the test-only hook
//     (host.go, testHoldBeforeAttach), re-arms twice, lets the live loop
//     run, then releases the stale loop. Mutant: attachIfCurrent's
//     generation check removed.
//   - W2, the handshake's fail leg, condition by condition. The double's
//     start gate holds a re-armed process inside its initialize.
//     W2a: the HOST STOP marks the process, then the handshake fails on its
//     own (the test kills it by the pid the host started it with): the
//     process is MARKED and STILL the plugin's, so only stoppedByHost
//     decides. Mutant: `pr.stoppedByHost() ||` removed.
//     W2b: the BREAKER disables the plugin mid-handshake (breakOnTimeout,
//     exactly as a timed-out call drives it: the state written, the
//     process cleared, then killed, unmarked): the process is UNMARKED and
//     NO LONGER the plugin's, so only detachIfCurrent decides. Mutant:
//     `|| !p.detachIfCurrent(pr)` removed.
//   - W3, before the move to running (setRunningIfCurrent's check). The
//     test holds a re-armed loop after its handshake (testHoldBeforeRunning),
//     re-arms again, lets the live loop run, then releases the stale loop.
//     Mutant: setRunningIfCurrent's check removed.
//   - W4, a PLAIN disable between beginSpawn and the attach, no re-arm (the
//     fourth window, ruled like the rest: a deliberate stop is not a
//     crash). The first spawn is held before its attach, DisablePlugin
//     lands while it is held, the hold is released; the handshake would
//     fail on its own (the start gate is never released past the deadline).
//     Mutant: attachIfCurrent's state check removed.
//   - F5, the two-step order: a sink that checks every describing row, at
//     the moment it is recorded, against the plugin's published state (the
//     row must come first), over the death branch and the failed-spawn
//     branch. Mutant M13: publishDeath / publishSpawnFailure moved before
//     the rows.
//
// Every mutant is planted in an isolated copy of the tree, three times;
// the kills are in the lane's report. Nothing here is skipped.

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// hold is a one-shot interleaving hold on one of spawnAndHandshake's
// test-only points: the FIRST loop to reach the point is held there (and
// reported on held, with its process) until the test releases it; every
// later loop passes at once, so a re-arm's own loop is never held.
// installHold stores the hook in its slot and registers the cleanup that
// clears the slot and releases the hold; it is registered after the host's
// own cleanup (cleanups run last-registered first), so a failed assertion
// can never leave a loop held under the host's Stop.
type hold struct {
	held    chan *proc
	release chan struct{}
	once    sync.Once
	armed   atomic.Bool
}

func installHold(t *testing.T, slot *atomic.Pointer[func(*pluginState, *proc)]) *hold {
	t.Helper()
	h := &hold{held: make(chan *proc, 1), release: make(chan struct{})}
	h.armed.Store(true)
	fn := h.at
	slot.Store(&fn)
	t.Cleanup(func() {
		slot.Store(nil) // a later test's loop must never find this hold
		h.letGo()
	})
	return h
}

// at is the hook: the first caller waits, later callers return at once.
func (h *hold) at(_ *pluginState, pr *proc) {
	if !h.armed.CompareAndSwap(true, false) {
		return
	}
	h.held <- pr
	<-h.release
}

// waitHeld blocks, bounded, until a loop reached the point, and answers
// the process it spawned.
func (h *hold) waitHeld(t *testing.T) *proc {
	t.Helper()
	select {
	case pr := <-h.held:
		return pr
	case <-time.After(5 * time.Second):
		t.Fatal("no supervise loop reached the hold point within 5s")
		return nil
	}
}

// letGo releases the held loop (idempotent: the cleanup may run first).
func (h *hold) letGo() { h.once.Do(func() { close(h.release) }) }

// rearmAtOnce is DisablePlugin followed at once by EnablePlugin (no
// settle), numbered for the messages.
func rearmAtOnce(t *testing.T, h *Host, cycle int) {
	t.Helper()
	if err := h.DisablePlugin(detPluginID, "window oracle"); err != nil {
		t.Fatalf("re-arm %d: DisablePlugin: %v", cycle, err)
	}
	if err := h.EnablePlugin(detPluginID); err != nil {
		t.Fatalf("re-arm %d: EnablePlugin at once: %v", cycle, err)
	}
}

// waitDead blocks, bounded, until the process exited.
func waitDead(t *testing.T, pr *proc, what string) {
	t.Helper()
	select {
	case <-pr.Dead():
	case <-time.After(5 * time.Second):
		t.Fatalf("%s did not die within 5s", what)
	}
}

// waitLoops blocks, bounded, until exactly want supervise loops are live.
func waitLoops(t *testing.T, want int, what string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	n := superviseFrames()
	for time.Now().Before(deadline) && n != want {
		time.Sleep(10 * time.Millisecond)
		n = superviseFrames()
	}
	if n != want {
		t.Errorf("supervise loops %s: %d, want %d", what, n, want)
	}
}

// gatedHandshakeHost boots the detector double behind its start gate
// (G16f): the first spawn answers, so the host settles; then the gate
// closes, so every later spawn sits inside its initialize until the
// host's handshake deadline or a kill ends it.
func gatedHandshakeHost(t *testing.T, mutate func(*Options), sink *auditSink) (*Host, *pluginState) {
	t.Helper()
	gate := filepath.Join(t.TempDir(), "gate")
	if err := os.WriteFile(gate, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	h := startDetectorHost(t, "ok", map[string]string{"TESTPLUGIN_START_GATE_FILE": gate}, func(o *Options) {
		o.Backoff = 20 * time.Millisecond
		o.HandshakeTimeout = 5 * time.Second
		if mutate != nil {
			mutate(o)
		}
	}, sink, false)
	waitRunning(t, h)
	if err := os.Remove(gate); err != nil {
		t.Fatal(err)
	}
	return h, h.find(detPluginID)
}

// rearmIntoHandshake re-arms at once and waits for the re-armed process
// to ATTACH (its epoch); the closed gate then holds it inside its
// initialize. Answers the process, with the plugin provably still
// starting.
func rearmIntoHandshake(t *testing.T, h *Host) *proc {
	t.Helper()
	e0 := h.SpawnEpoch(detPluginID)
	rearmAtOnce(t, h, 1)
	waitUntil(t, 5*time.Second, func() bool { return h.SpawnEpoch(detPluginID) > e0 }, "the re-armed process to attach")
	pr := h.find(detPluginID).getProc()
	if pr == nil || pr.cmd.Process == nil {
		t.Fatal("no attached process after the re-arm's attach")
	}
	if st := detState(h); st != StateStarting {
		t.Fatalf("state after the attach: %s, want starting (the gate holds the handshake)", st)
	}
	return pr
}

// W1: a re-arm between beginSpawn and the attach. The replaced loop is
// held right after its spawn (testHoldBeforeAttach); the plugin is re-armed
// twice (the second re-arm's loop passes the one-shot hold and runs); only
// when the live loop is running is the stale loop released. THE LAW: it
// attaches NOTHING (the process it spawned is nobody's, killed and never
// attached), so the live process stays the plugin's, the spawn epoch moved
// by exactly the live attach, and the plugin serves. Named mutant:
// attachIfCurrent's generation check removed: the stale loop then attaches
// over the live process, and its own refusal path detaches it, so the
// plugin holds no process while running.
func TestSuperviseWindowRearmBeforeTheAttachAttachesNothing(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	h := startDetectorHost(t, "ok", nil, func(o *Options) { o.Backoff = 20 * time.Millisecond }, sink, false)
	waitRunning(t, h)
	p := h.find(detPluginID)
	e0 := h.SpawnEpoch(detPluginID)
	hold := installHold(t, &testHoldBeforeAttach)

	// Re-arm 1: its loop spawns and is held before the attach.
	rearmAtOnce(t, h, 1)
	stale := hold.waitHeld(t)
	if got := h.SpawnEpoch(detPluginID); got != e0 {
		t.Fatalf("a loop held before its attach attached nothing: spawn epoch %d, want %d", got, e0)
	}
	if p.getProc() != nil {
		t.Fatal("nothing is the plugin's process while the re-armed loop is held before its attach")
	}

	// Re-arm 2, while that loop is held: the disable has no process to
	// kill; the enable begins the LIVE loop, which passes the hold at once.
	rearmAtOnce(t, h, 2)
	waitRunning(t, h)
	live := p.getProc()
	if live == nil || live == stale {
		t.Fatalf("the live loop attached its own process (held %p, live %p)", stale, live)
	}
	if got := h.SpawnEpoch(detPluginID); got != e0+1 {
		t.Fatalf("spawn epochs after the live attach: %d, want exactly %d", got, e0+1)
	}

	// Release the stale loop: its next step is the attach.
	hold.letGo()
	waitDead(t, stale, "the process nobody owned")
	waitLoops(t, base+1, "after the stale loop was released")

	crashed, restarted, opened := crashRecords(sink)
	consec, consecTO := streak(p)
	st := h.Statuses()[0]
	if got := p.getProc(); got != live {
		t.Errorf("the plugin's process after the stale loop ended: %v, want the live process the second re-arm attached (the stale loop attached over it and detached it)", procName(got))
	}
	if got := h.SpawnEpoch(detPluginID); got != e0+1 {
		t.Errorf("spawn epochs over two spawns: %d then %d, want exactly one attach (the stale spawn attached nothing)", e0, got)
	}
	if crashed != 0 || restarted != 0 || opened != 0 {
		t.Errorf("crash records for two re-arms: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d, want 0 and 0 and 0", crashed, restarted, opened)
	}
	if consec != 0 || consecTO != 0 {
		t.Errorf("breaker streaks after two re-arms: crash %d, timeout %d, want 0 and 0", consec, consecTO)
	}
	if st.Restarts != 0 || st.State != StateRunning {
		t.Errorf("restarts %d and state %s after two re-arms, want 0 and running (last error %q)", st.Restarts, st.State, st.LastError)
	}
	// The plugin answers on the process the second re-arm armed.
	prov := onlyProvider(t, h)
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
	if _, err := h.Health(context.Background(), detPluginID); err != nil {
		t.Errorf("health.check after the re-arms: %v", err)
	}
}

// procName renders a process for a message (nil says so).
func procName(pr *proc) string {
	if pr == nil {
		return "none"
	}
	if pr.cmd.Process != nil {
		return "pid " + strconv.Itoa(pr.cmd.Process.Pid)
	}
	return "a process"
}

// W2a: the fail leg's FIRST condition alone (pr.stoppedByHost). The host
// stop marks the process (Stop's markStopping runs while it is still the
// plugin's process, and Stop clears nothing); the handshake then fails on
// its own (the test kills the process by the pid the host started it
// with), so at the fail leg the process is MARKED and STILL the plugin's:
// only stoppedByHost decides, and the answer is a set-aside: no detach, no
// count, and the loop ends at its top (plugin.stopped, loaded to stopped,
// "host unload before start"), never through a backoff it did not earn.
// Named mutant: `pr.stoppedByHost() ||` removed from the fail leg (the
// loop then counts a crash for a process the host was stopping, and ends
// from a backoff).
func TestSuperviseWindowHandshakeFailsAfterTheHostStopMarkCountsNothing(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	h, p := gatedHandshakeHost(t, nil, sink)
	pr := rearmIntoHandshake(t, h)

	stopped := make(chan struct{})
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		h.Stop(ctx)
		close(stopped)
	}()
	waitUntil(t, 5*time.Second, func() bool { return pr.stoppedByHost() }, "the host stop to mark the held process")
	pid := pr.cmd.Process.Pid
	if err := pr.cmd.Process.Kill(); err != nil {
		t.Fatalf("kill pid %d: %v", pid, err)
	}
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Fatal("Stop did not return within 10s: the loop did not end")
	}

	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	refused := countActions(sink, AuditDetectorDescribeRejected) + countActions(sink, AuditRejected)
	st := h.Statuses()[0]
	ev := sink.events()
	if consec != 0 || consecTO != 0 {
		t.Errorf("a handshake that failed while the host was stopping the plugin counts no crash: streaks crash %d, timeout %d, want 0 and 0", consec, consecTO)
	}
	if crashed != 0 || restarted != 0 || opened != 0 || refused != 0 {
		t.Errorf("rows for a handshake the host stop ended: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d refused=%d, want all 0 (%v)", crashed, restarted, opened, refused, sink.actions())
	}
	if len(ev) == 0 {
		t.Fatal("no audit rows at all")
	}
	if last := ev[len(ev)-1]; last.Action != AuditStopped || last.From != string(StateLoaded) {
		t.Errorf("the loop ends at its top, never through a backoff: last row %s (%s to %s, %q), want plugin.stopped loaded to stopped, host unload before start", last.Action, last.From, last.To, last.Detail)
	}
	if st.State != StateStopped || st.Restarts != 0 {
		t.Errorf("state %s with %d restarts after the stop, want stopped and 0 (last error %q)", st.State, st.Restarts, st.LastError)
	}
	waitLoops(t, base, "after the host stop")
}

// W2b: the fail leg's SECOND condition alone (!p.detachIfCurrent). The
// BREAKER disables the plugin mid-handshake through breakOnTimeout,
// exactly as a timed-out call drives it: the timeout streak counted,
// plugin.circuit_open written, the state written disabled and the process
// CLEARED, then the process killed, UNMARKED (the breaker's disable clears
// p.proc, and its kill never marks: markStopping is the operator's and the
// stop's path). The handshake therefore fails with the process UNMARKED and
// NO LONGER the plugin's: only detachIfCurrent decides, and the answer is
// a set-aside:
// no crash count (the timeout streak is the breaker's own), the disabled
// state's error stays the breaker's, and the loop ends at its top on the
// disabled state. No call surface of this double reaches the breaker
// during a handshake (the detector surface refuses a starting process
// before any write, W-4; Health refuses a non-running plugin), so the
// oracle drives the breaker's own step with the threshold at one. Named
// mutant: `|| !p.detachIfCurrent(pr)` removed (the loop then counts the
// handshake the breaker broke as a crash, and the disabled plugin's last
// error becomes the death's).
func TestSuperviseWindowHandshakeFailsAfterTheBreakerDisableCountsNothing(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	h, p := gatedHandshakeHost(t, func(o *Options) { o.MaxConsecutiveFailures = 1 }, sink)
	pr := rearmIntoHandshake(t, h)

	p.breakOnTimeout(pr, &TimeoutError{PluginID: detPluginID, Method: MethodDetectorDetect, Timeout: time.Second})
	waitDead(t, pr, "the process the breaker killed")
	waitLoops(t, base, "after the breaker's disable")

	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	refused := countActions(sink, AuditDetectorDescribeRejected) + countActions(sink, AuditRejected)
	st := h.Statuses()[0]
	if consec != 0 {
		t.Errorf("the breaker's disable of a process still starting counts no crash: crash streak %d, want 0 (the timeout streak %d is the breaker's own)", consec, consecTO)
	}
	if consecTO != 1 {
		t.Errorf("timeout streak after one timed-out call: %d, want 1", consecTO)
	}
	if st.State != StateDisabled || st.Restarts != 0 {
		t.Errorf("state %s with %d restarts after the breaker opened, want disabled and 0", st.State, st.Restarts)
	}
	if !strings.Contains(st.LastError, "timed out") {
		t.Errorf("the disabled plugin's last error is the breaker's own: %q", st.LastError)
	}
	if crashed != 0 || restarted != 0 || opened != 1 || refused != 0 {
		t.Errorf("rows for the breaker's disable mid-handshake: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d refused=%d, want 0, 0, 1 and 0 (%v)", crashed, restarted, opened, refused, sink.actions())
	}
}

// W3: a re-arm before the move to running. A re-armed loop is held AFTER
// its handshake (testHoldBeforeRunning); the plugin is re-armed again (the
// disable kills the held process, marked and attached; the enable begins
// the live loop, which passes the one-shot hold and runs); only then is the
// stale loop released. THE LAW: its move to running is REFUSED: the loop
// writes no plugin.started row for the process the disable killed, counts
// no restart, and ends; the live process stays the plugin's. Named mutant:
// setRunningIfCurrent's check removed (the stale loop then publishes a
// start for a dead process: a third plugin.started row).
func TestSuperviseWindowRearmBeforeRunningWritesNoStartRow(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	h := startDetectorHost(t, "ok", nil, func(o *Options) { o.Backoff = 20 * time.Millisecond }, sink, false)
	waitRunning(t, h)
	p := h.find(detPluginID)
	e0 := h.SpawnEpoch(detPluginID)
	if started := countActions(sink, AuditStarted); started != 1 {
		t.Fatalf("plugin.started rows after the first start: %d, want 1", started)
	}
	hold := installHold(t, &testHoldBeforeRunning)

	// Re-arm 1: its loop attaches, completes its handshake, and is held
	// before the move to running.
	rearmAtOnce(t, h, 1)
	stale := hold.waitHeld(t)
	if st := detState(h); st != StateStarting {
		t.Fatalf("a loop held before its move to running leaves the plugin starting: %s", st)
	}
	if p.getProc() != stale {
		t.Fatal("the held loop's process is the plugin's while it is held")
	}
	if got := h.SpawnEpoch(detPluginID); got != e0+1 {
		t.Fatalf("spawn epochs after the first re-arm's attach: %d, want %d", got, e0+1)
	}

	// Re-arm 2, while that loop is held: the disable marks and kills the
	// held process; the enable begins the LIVE loop, which passes the hold.
	rearmAtOnce(t, h, 2)
	waitRunning(t, h)
	live := p.getProc()
	if live == nil || live == stale {
		t.Fatalf("the live loop attached its own process (held %p, live %p)", stale, live)
	}
	if got := h.SpawnEpoch(detPluginID); got != e0+2 {
		t.Fatalf("spawn epochs after the second re-arm's attach: %d, want %d", got, e0+2)
	}
	if started := countActions(sink, AuditStarted); started != 2 {
		t.Fatalf("before the release the trail holds the live loop's start row alone: plugin.started=%d, want 2 (%v)", started, sink.actions())
	}
	waitDead(t, stale, "the process the disable killed")

	// Release the stale loop: its next step is the move to running.
	hold.letGo()
	waitLoops(t, base+1, "after the stale loop was released")

	started := countActions(sink, AuditStarted)
	crashed, restarted, opened := crashRecords(sink)
	consec, consecTO := streak(p)
	st := h.Statuses()[0]
	if started != 2 {
		t.Errorf("plugin.started rows after the release: %d, want 2 (the first start and the live re-arm's): the stale loop published a start for the process the disable killed (%v)", started, sink.actions())
	}
	if crashed != 0 || restarted != 0 || opened != 0 {
		t.Errorf("crash records for two re-arms: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d, want 0 and 0 and 0", crashed, restarted, opened)
	}
	if st.Restarts != 0 || consec != 0 || consecTO != 0 {
		t.Errorf("restarts %d, streaks crash %d timeout %d after two re-arms, want 0, 0 and 0", st.Restarts, consec, consecTO)
	}
	if got := p.getProc(); got != live {
		t.Errorf("the plugin's process after the stale loop ended: %v, want the live process", procName(got))
	}
	if got := h.SpawnEpoch(detPluginID); got != e0+2 {
		t.Errorf("spawn epochs over two re-arms: %d then %d, want exactly %d", e0, got, e0+2)
	}
	if st.State != StateRunning {
		t.Errorf("state after the re-arms: %s, want running (last error %q)", st.State, st.LastError)
	}
	prov := onlyProvider(t, h)
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
	if _, err := h.Health(context.Background(), detPluginID); err != nil {
		t.Errorf("health.check after the re-arms: %v", err)
	}
}

// W4: a PLAIN disable between beginSpawn and the attach, with no re-arm,
// so the loop's generation still matches. The first spawn is held before
// its attach (the hold is installed before Start, which runs in a
// goroutine because it blocks on the settle); the operator's DisablePlugin
// lands while the loop is held, finds nothing attached to clear or kill,
// and writes the disabled state with its reason; the hold is released.
// THE LAW: the attach REFUSES on the standing disable, like every other
// step of the loop, so the process is killed at once and never attached:
// no handshake is spent on a plugin that is down, nothing is counted, and
// the operator's reason stays the plugin's last error. The handshake would
// fail on its own here: the double's start gate names a file that never
// appears, so an attached process sits in its initialize until the host's
// handshake deadline fails it. Named mutant: the refusal's state check
// removed (attachIfCurrent back to the generation check alone): the loop
// then attaches the process, handshakes it past the deadline, counts one
// crash for a disabled plugin and overwrites the operator's reason with
// the deadline's error.
func TestSuperviseWindowPlainDisableBeforeTheAttachCountsNothing(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	const reason = "a plain disable before the attach"
	// The gate names a file that never exists: every spawn waits inside its
	// initialize until the host's handshake deadline ends it.
	gate := filepath.Join(t.TempDir(), "gate-never-written")
	h := detectorHost(t, "ok", map[string]string{"TESTPLUGIN_START_GATE_FILE": gate}, func(o *Options) {
		o.Backoff = 20 * time.Millisecond
		o.HandshakeTimeout = 500 * time.Millisecond
	}, nil, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	p := h.find(detPluginID)
	hold := installHold(t, &testHoldBeforeAttach)
	started := make(chan error, 1)
	go func() { started <- h.Start(context.Background()) }()

	stale := hold.waitHeld(t) // loop 1, right after its first spawn, before the attach
	if p.getProc() != nil || h.SpawnEpoch(detPluginID) != 0 {
		t.Fatalf("a loop held before its attach attached nothing: process %v, spawn epoch %d", procName(p.getProc()), h.SpawnEpoch(detPluginID))
	}
	if st := detState(h); st != StateStarting {
		t.Fatalf("state while the loop is held: %s, want starting", st)
	}

	// THE PLAIN DISABLE: no re-arm; no process to clear or kill; the reason
	// is the operator's.
	if err := h.DisablePlugin(detPluginID, reason); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	hold.letGo()
	waitDead(t, stale, "the process the disable never saw")
	waitLoops(t, base, "after the disable")
	select {
	case err := <-started:
		if err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("Start reports the disable in the operator's words: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Start did not return within 10s")
	}

	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	refused := countActions(sink, AuditDetectorDescribeRejected) + countActions(sink, AuditRejected)
	st := h.Statuses()[0]
	if consec != 0 || consecTO != 0 {
		t.Errorf("a plain disable before the attach counts nothing: streaks crash %d, timeout %d, want 0 and 0", consec, consecTO)
	}
	if st.LastError != reason {
		t.Errorf("the disabled plugin's last error is the operator's reason, not the handshake's: got %q, want %q", st.LastError, reason)
	}
	if st.State != StateDisabled || st.Restarts != 0 {
		t.Errorf("state %s with %d restarts after the disable, want disabled and 0", st.State, st.Restarts)
	}
	if crashed != 0 || restarted != 0 || opened != 0 || refused != 0 {
		t.Errorf("rows for a plain disable: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d refused=%d, want all 0 (%v)", crashed, restarted, opened, refused, sink.actions())
	}
	if got := h.SpawnEpoch(detPluginID); got != 0 {
		t.Errorf("spawn epoch after the disable: %d, want 0 (the process was never attached: the disable stood before the attach)", got)
	}
	// The API row alone is the record of the stop, and it is the last row.
	ev := sink.events()
	if last := ev[len(ev)-1]; last.Action != AuditAPIDisabled || last.Detail != reason {
		t.Errorf("the last row is the disable's own with its reason: %s (%q)", last.Action, last.Detail)
	}
}

// F5: THE TWO-STEP ORDER: the rows precede the state they describe. The
// sink (auditSink.enforceOrder) checks every describing row, at the moment
// it is recorded, against the plugin's published state: a crash, a breaker
// opening and a refusal must all be on the trail BEFORE the publication
// wakes a reader (waitSettled, Statuses). Both branches: the death branch
// (one crash publishes restarting; the third opens the breaker and
// publishes disabled) and the failed-spawn branch (a refused describe
// publishes restarting twice, then disabled). Named mutant M13:
// publishDeath / publishSpawnFailure moved before the rows: a reader woken
// by the state then finds the trail incomplete, and the oracle sees the
// row recorded with the state already published.
func TestSuperviseRowsPrecedeTheStateTheyPublish(t *testing.T) {
	t.Run("the death branch: one crash, then the breaker", func(t *testing.T) {
		sink := &auditSink{}
		h := startDetectorHost(t, "ok", nil, func(o *Options) { o.Backoff = 20 * time.Millisecond }, sink, false)
		waitRunning(t, h)
		p := h.find(detPluginID)
		sink.enforceOrder(p)
		for i := 1; i <= 3; i++ {
			pr := p.getProc()
			if pr == nil || pr.cmd.Process == nil {
				t.Fatalf("crash %d: no live process to crash", i)
			}
			if err := pr.cmd.Process.Kill(); err != nil {
				t.Fatalf("crash %d: kill pid %d: %v", i, pr.cmd.Process.Pid, err)
			}
			// Observed before the next crash: the death is recorded, then the
			// respawn comes up (or the breaker opens on the third).
			waitUntil(t, 5*time.Second, func() bool { return detState(h) != StateRunning }, "the crash to be detected")
			if i < 3 {
				waitRunning(t, h)
			}
		}
		waitState(t, h, detPluginID, StateDisabled)
		waitLoops(t, 0, "after the breaker opened")
		crashed, restarted, opened := crashRecords(sink)
		if crashed != 3 || restarted != 2 || opened != 1 {
			t.Fatalf("three crashes in a row: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d, want 3, 2 and 1", crashed, restarted, opened)
		}
		if late := sink.lateRows(); len(late) != 0 {
			t.Errorf("the rows precede the state they publish: %d late: %v", len(late), late)
		}
		seen := strings.Join(sink.rowsSeen(), "\n")
		for _, want := range []string{
			AuditCrashed + " recorded at " + string(StateRunning) + " (" + string(StateRunning) + " to " + string(StateRestarting) + ")",
			AuditCircuitOpened + " recorded at " + string(StateRunning) + " (" + string(StateRunning) + " to " + string(StateDisabled) + ")",
		} {
			if !strings.Contains(seen, want) {
				t.Errorf("the law saw the row before its publication: want %q among:\n%s", want, seen)
			}
		}
	})
	t.Run("the failed-spawn branch: three refused describes", func(t *testing.T) {
		sink := &auditSink{}
		h := detectorHost(t, "describe-garbage", map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": "name-over-80"}, func(o *Options) {
			o.Backoff = 20 * time.Millisecond
		}, nil, sink)
		if err := h.Load(context.Background()); err != nil {
			t.Fatalf("Load: %v", err)
		}
		sink.enforceOrder(h.find(detPluginID)) // before Start: the arc's rows are written during Start
		if err := h.Start(context.Background()); err == nil {
			t.Fatal("Start must fail: a plugin whose describe is refused three times ends disabled")
		}
		waitState(t, h, detPluginID, StateDisabled)
		waitLoops(t, 0, "after the breaker opened")
		refused, opened := countActions(sink, AuditDetectorDescribeRejected), countActions(sink, AuditCircuitOpened)
		if refused != 3 || opened != 1 {
			t.Fatalf("three refused describes: plugin.detector_describe_rejected=%d plugin.circuit_open=%d, want 3 and 1 (%v)", refused, opened, sink.actions())
		}
		if late := sink.lateRows(); len(late) != 0 {
			t.Errorf("the rows precede the state they publish: %d late: %v", len(late), late)
		}
		seen := strings.Join(sink.rowsSeen(), "\n")
		for _, want := range []string{
			AuditDetectorDescribeRejected + " recorded at " + string(StateStarting) + " (" + string(StateStarting) + " to " + string(StateRestarting) + ")",
			AuditDetectorDescribeRejected + " recorded at " + string(StateStarting) + " (" + string(StateStarting) + " to " + string(StateDisabled) + ")",
			AuditCircuitOpened + " recorded at " + string(StateStarting) + " (" + string(StateStarting) + " to " + string(StateDisabled) + ")",
		} {
			if !strings.Contains(seen, want) {
				t.Errorf("the law saw the row before its publication: want %q among:\n%s", want, seen)
			}
		}
	})
}
