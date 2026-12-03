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
//   - W5, a PLAIN disable between the handshake's completion and the move
//     to running (setRunningIfCurrent's STATE check): W4's window one step
//     later, with the loop's generation still matching. A loop is held
//     after its handshake (testHoldBeforeRunning) and the disable lands
//     while it is held: the operator's (W5a), and the breaker's, through
//     breakOnTimeout exactly as a timed-out call drives it (W5b). Mutant:
//     setRunningIfCurrent's state check removed (the generation check
//     alone).
//   - W6, a PLAIN disable BETWEEN the count and the publish
//     (publishSpawnFailure's and publishDeath's STATE checks). No hold
//     point reaches that seam; the audit sink does: the describing row is
//     recorded on the loop's own goroutine, between the two locked steps,
//     so a sink that disables the plugin at that row lands the operator's
//     stop exactly there, every time. W6a: the failed-spawn branch, at the
//     refused-describe row. W6b: the death branch, at the crash row.
//     Mutants: publishSpawnFailure's state check removed; publishDeath's
//     state check removed.
//   - W7 and W8, the publish guards' GENERATION legs, each alone: a RE-ARM
//     (DisablePlugin and EnablePlugin at once) lands at the same rows,
//     where the plain disable of W6 stands, so the stale loop reaches its
//     publish with the plugin re-armed and `loaded` or `starting`, a state
//     the state check alone does not refuse. The sink's callback holds the
//     stale loop until the re-armed loop has taken its gate, and the
//     re-armed loop's first spawn is held before its attach
//     (installHoldSkipping), so the state read while it is held is exact:
//     `starting` by law; under the mutant the stale loop's `restarting`,
//     a transient flash over the re-armed plugin. W7: publishSpawnFailure's
//     generation check. W8: publishDeath's generation check.
//   - W9, countSpawnFailure's GENERATION check, alone, in
//     supervise_count_window_test.go: no row precedes the count on any
//     reachable path (every failed-spawn row follows it, and the fail
//     leg's process guards send a loop re-armed before the detach to a
//     set-aside), so its interleaving point is the supply-chain gate
//     itself: a pinned entrypoint swapped for a FIFO after the start holds
//     the loop inside checkEntrypoint, between beginSpawn and the count,
//     with no lock held. The harm is one spurious streak count, and the
//     rejection row, over a re-armed plugin that runs.
//
// COUNTDEATH's THREE LEGS ARE NOT CHASED HERE (the master's ruling): they
// are redundant on every reachable path, because an API re-arm clears the
// process, writes the state and bumps the generation in one breath under
// the plugin's lock; whichever leg a mutant removes, another refuses the
// same stale loop. They are exercised only in PAIRS (detector_rearm_test.go
// and W8), never alone.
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
// installHoldSkipping names how many callers pass BEFORE the held one (0
// is the plain hold: a plugin that spawns during Start and is then
// re-armed spends the first pass on its own first spawn).
// installHold stores the hook in its slot and registers the cleanup that
// clears the slot and releases the hold; it is registered after the host's
// own cleanup (cleanups run last-registered first), so a failed assertion
// can never leave a loop held under the host's Stop.
type hold struct {
	held    chan *proc
	release chan struct{}
	once    sync.Once
	tickets atomic.Int64 // callers still to pass at once; the one taking the last is held
}

func installHold(t *testing.T, slot *atomic.Pointer[func(*pluginState, *proc)]) *hold {
	t.Helper()
	return installHoldSkipping(t, slot, 0)
}

// installHoldSkipping is installHold for a plugin whose current loop
// still has a spawn to make before the loop the oracle is about: the
// first skip callers pass the point at once and the next one is held.
func installHoldSkipping(t *testing.T, slot *atomic.Pointer[func(*pluginState, *proc)], skip int) *hold {
	t.Helper()
	h := &hold{held: make(chan *proc, 1), release: make(chan struct{})}
	h.tickets.Store(int64(skip) + 1)
	fn := h.at
	slot.Store(&fn)
	t.Cleanup(func() {
		slot.Store(nil) // a later test's loop must never find this hold
		h.letGo()
	})
	return h
}

// at is the hook: the callers with a ticket to spare return at once, the
// one that took the last waits, and every later caller returns.
func (h *hold) at(_ *pluginState, pr *proc) {
	if h.tickets.Add(-1) != 0 {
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

// rearmAtTheRow is the sink's interleaving for the generation legs (W7,
// W8): the operator's disable and its enable, called ON THE STALE LOOP'S
// GOROUTINE at a describing row, between the two locked steps, then a
// bounded wait until the re-armed loop has taken its gate (the plugin reads
// starting). The stale loop is inside this call meanwhile, so the live
// loop's beginSpawn is ordered before whatever the stale loop does next:
// its publish lands on `starting`, where the state check alone does not
// refuse. This is not the test's goroutine: a miss is reported, never
// fatal.
func rearmAtTheRow(t *testing.T, h *Host) {
	t.Helper()
	if err := h.DisablePlugin(detPluginID, "window oracle"); err != nil {
		t.Errorf("DisablePlugin at the row: %v", err)
		return
	}
	if err := h.EnablePlugin(detPluginID); err != nil {
		t.Errorf("EnablePlugin at the row: %v", err)
		return
	}
	deadline := time.Now().Add(5 * time.Second)
	for detState(h) != StateStarting && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if st := detState(h); st != StateStarting {
		t.Errorf("the re-armed loop's gate did not run within 5s: state %s", st)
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

// W5a: a PLAIN disable between the handshake's completion and the move to
// running (setRunningIfCurrent's point), no re-arm, so the loop's
// generation still matches: W4's window one step later. A loop is held
// after its handshake (testHoldBeforeRunning); the operator's
// DisablePlugin lands while it is held: it marks and kills the held
// process and writes the disabled state with its reason; the hold is
// released. THE LAW: the move to running REFUSES on the standing disable,
// as the attach does (W4), so nothing is published over the operator's
// disable: no plugin.started row for a process the disable already
// killed, the state stays disabled with the operator's reason, no streak,
// no restart, and the loop ends. Named mutant: setRunningIfCurrent's
// STATE check removed (the generation check alone): the loop then
// publishes `running` over the disable, an operator-disabled plugin reads
// running with no process and its reason erased, and it writes
// plugin.started for the dead process.
func TestSuperviseWindowPlainDisableBeforeRunningPublishesNothing(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	const reason = "a plain disable before the move to running"
	h := detectorHost(t, "ok", nil, func(o *Options) { o.Backoff = 20 * time.Millisecond }, nil, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	p := h.find(detPluginID)
	hold := installHold(t, &testHoldBeforeRunning)
	started := make(chan error, 1)
	go func() { started <- h.Start(context.Background()) }()

	held := hold.waitHeld(t) // loop 1, its handshake complete, before the move to running
	if p.getProc() != held {
		t.Fatal("the held loop's process is the plugin's while it is held")
	}
	if st := detState(h); st != StateStarting {
		t.Fatalf("state while the loop is held after its handshake: %s, want starting", st)
	}
	if n := countActions(sink, AuditStarted); n != 0 {
		t.Fatalf("plugin.started rows before the release: %d, want 0", n)
	}
	e1 := h.SpawnEpoch(detPluginID)

	// THE PLAIN DISABLE, no re-arm: the held process is marked and killed,
	// the disabled state is written with the operator's reason.
	if err := h.DisablePlugin(detPluginID, reason); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	hold.letGo()
	waitDead(t, held, "the process the disable killed")
	waitLoops(t, base, "after the disable")
	var startErr error
	select {
	case startErr = <-started:
	case <-time.After(10 * time.Second):
		// Not fatal: the assertions below name what the loop published.
		t.Errorf("Start did not return within 10s: a plugin moved to running over the disable has no process to settle it (setRunningIfCurrent's state check)")
	}

	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	st := h.Statuses()[0]
	if st.State != StateDisabled || st.LastError != reason {
		t.Errorf("state %s with last error %q after a plain disable before the move to running, want disabled and the operator's reason %q (setRunningIfCurrent's state check: the loop published running over the disable)", st.State, st.LastError, reason)
	}
	if startErr == nil {
		t.Errorf("Start answered nil for a plugin disabled before the move to running (setRunningIfCurrent's state check: a publish over the disable would settle Start)")
	} else if !strings.Contains(startErr.Error(), reason) {
		t.Errorf("Start reports the disable in the operator's words: %v", startErr)
	}
	if n := countActions(sink, AuditStarted); n != 0 {
		t.Errorf("plugin.started rows after the disable: %d, want 0 (the loop published a start for the process the disable had already killed: %v)", n, sink.actions())
	}
	if crashed != 0 || restarted != 0 || opened != 0 {
		t.Errorf("rows for a plain disable: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d, want all 0", crashed, restarted, opened)
	}
	if consec != 0 || consecTO != 0 {
		t.Errorf("a plain disable before the move to running counts nothing: streaks crash %d, timeout %d, want 0 and 0", consec, consecTO)
	}
	if st.Restarts != 0 {
		t.Errorf("%d restarts after the disable, want 0", st.Restarts)
	}
	if got := h.SpawnEpoch(detPluginID); got != e1 {
		t.Errorf("spawn epoch %d then %d, want no further attach", e1, got)
	}
	if got := p.getProc(); got != nil {
		t.Errorf("a process is attached to a disabled plugin: %s", procName(got))
	}
	if last := sink.events()[len(sink.events())-1]; last.Action != AuditAPIDisabled || last.Detail != reason {
		t.Errorf("the last row is the disable's own with its reason: %s (%q)", last.Action, last.Detail)
	}
}

// W5b: the BREAKER's disable at the same point, through breakOnTimeout
// exactly as a timed-out call drives it (W2b's stop, one step later: the
// timeout streak counted, plugin.circuit_open written, the state written
// disabled and the process cleared, then killed, unmarked). The process
// the breaker killed completed its handshake; the move to running must
// still refuse: a breaker-disabled plugin never reads running. Named
// mutant: the same state check removed (setRunningIfCurrent's).
func TestSuperviseWindowBreakerDisableBeforeRunningPublishesNothing(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	h := detectorHost(t, "ok", nil, func(o *Options) {
		o.Backoff = 20 * time.Millisecond
		o.MaxConsecutiveFailures = 1
	}, nil, sink)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	p := h.find(detPluginID)
	hold := installHold(t, &testHoldBeforeRunning)
	started := make(chan error, 1)
	go func() { started <- h.Start(context.Background()) }()

	held := hold.waitHeld(t)
	if p.getProc() != held || detState(h) != StateStarting {
		t.Fatalf("the held loop's process is the plugin's and the plugin starting (process %v, state %s)", procName(p.getProc()), detState(h))
	}
	e1 := h.SpawnEpoch(detPluginID)

	p.breakOnTimeout(held, &TimeoutError{PluginID: detPluginID, Method: MethodDetectorDetect, Timeout: time.Second})
	hold.letGo()
	waitDead(t, held, "the process the breaker killed")
	waitLoops(t, base, "after the breaker's disable")
	var startErr error
	select {
	case startErr = <-started:
	case <-time.After(10 * time.Second):
		// Not fatal: the assertions below name what the loop published.
		t.Errorf("Start did not return within 10s: a plugin moved to running over an open circuit has no process to settle it (setRunningIfCurrent's state check)")
	}

	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	st := h.Statuses()[0]
	if st.State != StateDisabled || !strings.Contains(st.LastError, "timed out") {
		t.Errorf("state %s with last error %q after the breaker's disable before the move to running, want disabled and the breaker's own error (setRunningIfCurrent's state check: the loop published running over the open circuit)", st.State, st.LastError)
	}
	if startErr == nil {
		t.Errorf("Start answered nil for a plugin the breaker disabled before the move to running (setRunningIfCurrent's state check: a publish over the open circuit would settle Start)")
	} else if !strings.Contains(startErr.Error(), "timed out") {
		t.Errorf("Start reports the breaker's disable in the breaker's words: %v", startErr)
	}
	if n := countActions(sink, AuditStarted); n != 0 {
		t.Errorf("plugin.started rows after the breaker's disable: %d, want 0 (the loop published a start over an open circuit: %v)", n, sink.actions())
	}
	if crashed != 0 || restarted != 0 || opened != 1 {
		t.Errorf("rows for the breaker's disable: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d, want 0, 0 and 1", crashed, restarted, opened)
	}
	if consec != 0 || consecTO != 1 {
		t.Errorf("streaks crash %d, timeout %d after the breaker's disable, want 0 and 1 (the timeout streak is the breaker's own)", consec, consecTO)
	}
	if st.Restarts != 0 {
		t.Errorf("%d restarts after the breaker's disable, want 0", st.Restarts)
	}
	if got := h.SpawnEpoch(detPluginID); got != e1 {
		t.Errorf("spawn epoch %d then %d, want no further attach", e1, got)
	}
	if got := p.getProc(); got != nil {
		t.Errorf("a process is attached to a breaker-disabled plugin: %s", procName(got))
	}
}

// W6a: THE COUNT TO PUBLISH SEAM, the failed-spawn branch, a PLAIN
// disable. The double's describe is refused on every spawn; the branch
// counts in one locked step (countSpawnFailure), records its row, and
// publishes in a second locked step (publishSpawnFailure), whose guards
// exist for a stop that lands between the two. No hold point reaches that
// seam; the audit sink does: the row is recorded on the loop's own
// goroutine, so a sink that disables the plugin at the FIRST
// refused-describe row lands the operator's stop exactly there, every
// time. THE LAW: the publish REFUSES on the standing disable, so the
// operator's disable is never overwritten by a `restarting` the loop then
// acts on: one refused row, the state disabled with the operator's
// reason, no breaker row, no restart. Named mutant: publishSpawnFailure's
// STATE check removed (the generation check alone): the stale publish
// writes `restarting` over the disable, and the loop, finding its own
// state at its top, RESPAWNS a plugin the operator disabled: twice more
// in this branch, until the breaker's error replaces the operator's.
func TestSuperviseWindowPlainDisableBetweenTheCountAndThePublishOfAFailedSpawn(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	const reason = "a plain disable between the count and the publish"
	var h *Host
	var fired atomic.Bool
	var auditFn AuditFunc = func(e AuditEvent) {
		sink.record(e)
		if e.Action == AuditDetectorDescribeRejected && fired.CompareAndSwap(false, true) {
			// On the loop's goroutine, between countSpawnFailure's unlock and
			// publishSpawnFailure's lock: the operator's disable lands HERE.
			if err := h.DisablePlugin(detPluginID, reason); err != nil {
				t.Errorf("DisablePlugin at the row: %v", err)
			}
		}
	}
	h = detectorHost(t, "describe-garbage", map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": "name-over-80"}, func(o *Options) {
		o.Backoff = 20 * time.Millisecond
	}, nil, nil)
	h.auditFn = auditFn
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	p := h.find(detPluginID)
	started := make(chan error, 1)
	go func() { started <- h.Start(context.Background()) }()
	waitLoops(t, base, "after the disable: the loop ended")
	var startErr error
	select {
	case startErr = <-started:
	case <-time.After(10 * time.Second):
		// Not fatal: the assertions below name what the loop published.
		t.Errorf("Start did not return within 10s: a plugin left restarting by a stale publish never settles (publishSpawnFailure's state check)")
	}

	st := h.Statuses()[0]
	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	refused := countActions(sink, AuditDetectorDescribeRejected)
	if st.State != StateDisabled || st.LastError != reason {
		t.Errorf("state %s with last error %q, want disabled and the operator's reason %q (publishSpawnFailure's state check: the loop published restarting over the disable)", st.State, st.LastError, reason)
	}
	if startErr != nil && !strings.Contains(startErr.Error(), reason) {
		t.Errorf("Start reports the disable in the operator's words: %v", startErr)
	}
	if refused != 1 || opened != 0 || restarted != 0 || crashed != 0 {
		t.Errorf("rows: plugin.detector_describe_rejected=%d plugin.circuit_open=%d plugin.restarted=%d plugin.crashed=%d, want 1, 0, 0 and 0 (publishSpawnFailure's state check: the loop respawned over the disable: %v)", refused, opened, restarted, crashed, sink.actions())
	}
	if consec != 1 || consecTO != 0 {
		t.Errorf("streaks crash %d timeout %d, want 1 (the refusal the stop preceded) and 0", consec, consecTO)
	}
	if st.Restarts != 0 {
		t.Errorf("%d restarts, want 0", st.Restarts)
	}
	if last := sink.events()[len(sink.events())-1]; last.Action != AuditAPIDisabled || last.Detail != reason {
		t.Errorf("the last row is the disable's own: %s (%q)", last.Action, last.Detail)
	}
}

// W6b: the same seam, the death branch, a PLAIN disable. The running
// plugin is crashed by the pid the host started it with; at the
// plugin.crashed row (between countDeath's unlock and publishDeath's
// lock) the sink disables the plugin, in the operator's words. THE LAW:
// the loop publishes nothing over it: the crash is counted once, the
// state stays disabled with the operator's reason, no respawn. Named
// mutant: publishDeath's STATE check removed (the generation check
// alone): the stale publish writes `restarting` over the disable, and
// the loop, finding its own state at its top, RESPAWNS: the plugin is
// running with Restarts 1 after a disable.
func TestSuperviseWindowPlainDisableBetweenTheCountAndThePublishOfADeath(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	const reason = "a plain disable between the count and the publish of a death"
	var h *Host
	var fired atomic.Bool
	var auditFn AuditFunc = func(e AuditEvent) {
		sink.record(e)
		if e.Action == AuditCrashed && fired.CompareAndSwap(false, true) {
			// On the loop's goroutine, between countDeath's unlock and
			// publishDeath's lock: the operator's disable lands HERE.
			if err := h.DisablePlugin(detPluginID, reason); err != nil {
				t.Errorf("DisablePlugin at the row: %v", err)
			}
		}
	}
	h = detectorHost(t, "ok", nil, func(o *Options) { o.Backoff = 20 * time.Millisecond }, nil, nil)
	h.auditFn = auditFn
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	p := h.find(detPluginID)
	pr := p.getProc()
	if pr == nil || pr.cmd.Process == nil {
		t.Fatal("no live process to crash")
	}
	if err := pr.cmd.Process.Kill(); err != nil {
		t.Fatalf("kill pid %d: %v", pr.cmd.Process.Pid, err)
	}
	waitLoops(t, base, "after the disable: the loop ended")

	st := h.Statuses()[0]
	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	started := countActions(sink, AuditStarted)
	if st.State != StateDisabled || st.LastError != reason {
		t.Errorf("state %s with last error %q, want disabled and the operator's reason %q (publishDeath's state check: the loop published restarting over the disable)", st.State, st.LastError, reason)
	}
	if crashed != 1 || restarted != 0 || opened != 0 || started != 1 {
		t.Errorf("rows: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d plugin.started=%d, want 1, 0, 0 and 1 (publishDeath's state check: the loop respawned over the disable: %v)", crashed, restarted, opened, started, sink.actions())
	}
	if consec != 1 || consecTO != 0 {
		t.Errorf("streaks crash %d timeout %d, want 1 (the real crash) and 0", consec, consecTO)
	}
	if st.Restarts != 0 {
		t.Errorf("%d restarts, want 0", st.Restarts)
	}
	if got := p.getProc(); got != nil {
		t.Errorf("a process is attached to a plugin the operator disabled: %s", procName(got))
	}
	if last := sink.events()[len(sink.events())-1]; last.Action != AuditAPIDisabled || last.Detail != reason {
		t.Errorf("the last row is the disable's own: %s (%q)", last.Action, last.Detail)
	}
}

// W7: the same seam as W6a, a RE-ARM instead of the plain disable:
// publishSpawnFailure's GENERATION check, alone. At the first
// refused-describe row the sink disables and enables the plugin at once
// and, on the stale loop's goroutine, waits until the re-armed loop has
// taken its gate (the plugin reads starting): the stale loop's next step,
// its publish, therefore lands on a re-armed plugin in `starting`, which
// the state check alone does not refuse. The re-armed loop's first spawn
// is held before its attach (the first start spent the hold's pass), so
// nothing overwrites the state until the oracle has read it. THE LAW: the
// stale publish is REFUSED: the re-armed plugin reads `starting` while
// its loop is held, and the stale loop ends without touching it. Named
// mutant: publishSpawnFailure's generation check removed (the state check
// alone): the stale loop flashes `restarting` over the re-armed plugin.
func TestSuperviseWindowRearmBetweenTheCountAndThePublishOfAFailedSpawnPublishesNothing(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	var h *Host
	var fired atomic.Bool
	var eAtRow int64 // the spawn epoch at the row: the first loop's attach, read before the re-arm
	var auditFn AuditFunc = func(e AuditEvent) {
		sink.record(e)
		if e.Action == AuditDetectorDescribeRejected && fired.CompareAndSwap(false, true) {
			// On the loop's goroutine, between countSpawnFailure's unlock and
			// publishSpawnFailure's lock: the re-arm lands HERE.
			eAtRow = h.SpawnEpoch(detPluginID)
			rearmAtTheRow(t, h)
		}
	}
	h = detectorHost(t, "describe-garbage", map[string]string{"TESTPLUGIN_DETECTOR_GARBAGE": "name-over-80"}, func(o *Options) {
		o.Backoff = 20 * time.Millisecond
	}, nil, nil)
	h.auditFn = auditFn
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	p := h.find(detPluginID)
	hold := installHoldSkipping(t, &testHoldBeforeAttach, 1) // the first start passes; the re-arm's first spawn is held
	started := make(chan error, 1)
	go func() { started <- h.Start(context.Background()) }()

	held := hold.waitHeld(t) // the re-armed loop's first spawn, before its attach
	// THE HOLD'S TARGET, CHECKED: everything read below is also true of the
	// first start, so the oracle is honest only if the re-arm had landed at
	// the row before the hold caught a spawn. If the helper's skip ever
	// drifts so that it holds the first start, this fails by name instead
	// of passing for the wrong reason.
	if eAtRow == 0 {
		t.Fatalf("the hold took the first start, not the re-armed loop's spawn: the re-arm had not landed at the row (the hold helper's skip has drifted)")
	}
	waitLoops(t, base+1, "the stale loop ended")
	st := h.Statuses()[0]
	if p.getProc() == held {
		t.Errorf("the re-armed loop's process is the plugin's while it is held before its attach: %s", procName(held))
	}
	if st.State != StateStarting {
		t.Errorf("state %s while the re-armed loop is held before its attach, want starting (publishSpawnFailure's generation check: the stale loop flashed restarting over the re-armed plugin; last error %q)", st.State, st.LastError)
	}
	if st.LastError != "" {
		t.Errorf("last error %q on a re-armed plugin whose loop is starting, want empty", st.LastError)
	}
	if got := h.SpawnEpoch(detPluginID); got != eAtRow {
		t.Errorf("spawn epoch %d then %d while the re-armed loop is held before its attach, want no further attach yet", eAtRow, got)
	}

	hold.letGo()
	waitState(t, h, detPluginID, StateDisabled) // the double refuses every describe: the re-armed loop walks the arc to the breaker
	waitLoops(t, base, "after the breaker opened")
	select {
	case err := <-started:
		// The failed spawn's disable is this scenario's expected answer
		// from Start; the trail below is the assertion.
		_ = err
	case <-time.After(10 * time.Second):
		t.Errorf("Start did not return within 10s after the re-armed plugin settled disabled")
	}
	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	refused := countActions(sink, AuditDetectorDescribeRejected)
	if refused != 4 || opened != 1 || crashed != 0 || restarted != 0 {
		t.Errorf("rows: plugin.detector_describe_rejected=%d plugin.circuit_open=%d plugin.crashed=%d plugin.restarted=%d, want 4, 1, 0 and 0 (one refusal before the re-arm, three after it: %v)", refused, opened, crashed, restarted, sink.actions())
	}
	if consec != 3 || consecTO != 0 {
		t.Errorf("streaks after the re-armed arc: crash %d, timeout %d, want 3 and 0 (the re-arm's reset, then the three refusals)", consec, consecTO)
	}
	if got := h.SpawnEpoch(detPluginID); got != eAtRow+3 {
		t.Errorf("spawn epochs over the re-armed arc: %d then %d, want exactly three more attaches", eAtRow, got)
	}
}

// W8: the same seam as W6b, a RE-ARM instead of the plain disable:
// publishDeath's GENERATION check, alone. The running plugin is crashed
// by the pid the host started it with; at the plugin.crashed row the sink
// disables and enables the plugin at once and, on the stale loop's
// goroutine, waits until the re-armed loop has taken its gate; the
// re-armed loop's first spawn is held before its attach (the first start
// is past the point). THE LAW: the stale publish is REFUSED: the
// re-armed plugin reads `starting` with no last error while its loop is
// held, then comes up running with the crash counted once and no restart
// row over the re-arm. Named mutant: publishDeath's generation check
// removed (the state check alone): the stale loop flashes `restarting`
// with the death's detail over the re-armed plugin.
func TestSuperviseWindowRearmBetweenTheCountAndThePublishOfADeathPublishesNothing(t *testing.T) {
	base := superviseFrames()
	sink := &auditSink{}
	var h *Host
	var fired atomic.Bool
	var auditFn AuditFunc = func(e AuditEvent) {
		sink.record(e)
		if e.Action == AuditCrashed && fired.CompareAndSwap(false, true) {
			// On the loop's goroutine, between countDeath's unlock and
			// publishDeath's lock: the re-arm lands HERE.
			rearmAtTheRow(t, h)
		}
	}
	h = detectorHost(t, "ok", nil, func(o *Options) { o.Backoff = 20 * time.Millisecond }, nil, nil)
	h.auditFn = auditFn
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	p := h.find(detPluginID)
	e0 := h.SpawnEpoch(detPluginID)
	hold := installHold(t, &testHoldBeforeAttach) // the first start is past the point: the re-arm's first spawn is held
	pr := p.getProc()
	if pr == nil || pr.cmd.Process == nil {
		t.Fatal("no live process to crash")
	}
	if err := pr.cmd.Process.Kill(); err != nil {
		t.Fatalf("kill pid %d: %v", pr.cmd.Process.Pid, err)
	}

	held := hold.waitHeld(t) // the re-armed loop's first spawn, before its attach
	waitLoops(t, base+1, "the stale loop ended")
	st := h.Statuses()[0]
	if st.State != StateStarting {
		t.Errorf("state %s while the re-armed loop is held before its attach, want starting (publishDeath's generation check: the stale loop flashed restarting over the re-armed plugin)", st.State)
	}
	if st.LastError != "" {
		t.Errorf("last error %q on a re-armed plugin whose loop is starting, want empty (publishDeath's generation check: the stale publish wrote the death's detail over the re-arm)", st.LastError)
	}
	if got := h.SpawnEpoch(detPluginID); got != e0 {
		t.Errorf("spawn epoch %d then %d while the re-armed loop is held before its attach, want no further attach yet", e0, got)
	}
	if got := p.getProc(); got == held || got != nil {
		t.Errorf("a process is the plugin's while the re-armed loop is held before its attach: %s, want none (the crash's process was detached)", procName(got))
	}

	hold.letGo()
	waitRunning(t, h)
	waitLoops(t, base+1, "the re-armed loop alone")
	consec, consecTO := streak(p)
	crashed, restarted, opened := crashRecords(sink)
	started := countActions(sink, AuditStarted)
	if crashed != 1 || restarted != 0 || opened != 0 || started != 2 {
		t.Errorf("rows: plugin.crashed=%d plugin.restarted=%d plugin.circuit_open=%d plugin.started=%d, want 1, 0, 0 and 2 (the crash before the re-arm; no restart row over the re-arm: %v)", crashed, restarted, opened, started, sink.actions())
	}
	if consec != 0 || consecTO != 0 {
		t.Errorf("streaks after the re-arm and the respawn: crash %d, timeout %d, want 0 and 0 (the re-arm's reset)", consec, consecTO)
	}
	st = h.Statuses()[0]
	if st.State != StateRunning || st.Restarts != 0 || st.LastError != "" {
		t.Errorf("state %s with %d restarts and last error %q after the re-arm, want running, 0 and empty", st.State, st.Restarts, st.LastError)
	}
	if got := h.SpawnEpoch(detPluginID); got != e0+1 {
		t.Errorf("spawn epochs over the crash and the re-arm: %d then %d, want exactly %d", e0, got, e0+1)
	}
	// The plugin answers on the process the re-arm armed.
	prov := onlyProvider(t, h)
	wantKeys(t, detect(t, prov, twoInputs), twoKeys...)
	if _, err := h.Health(context.Background(), detPluginID); err != nil {
		t.Errorf("health.check after the re-arm: %v", err)
	}
}
