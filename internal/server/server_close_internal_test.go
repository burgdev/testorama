package server

// server_close_internal_test.go — THE PINS of Close settling the plugin
// plane and the analytics forward loop (openspec fix-env-planes-close,
// task 2; design R-E2, R-E3 and the oracle R-E5). Internal: they read the
// plane's fields (p.book, p.runtime, p.everRan, pluginCloseWait).
//
// THE NAMED MUTANTS each pin is red under (design R-E5):
//
//   - TestServerCloseSettlesBufferedDescribes (THE TEARDOWN-ROWS PIN):
//     Close's wait removed → the describes are unbooked right after Close
//     returned (the drainer is still booking); the AfterFunc line of
//     initPlugins removed → the plane never settles, Close gives up at the
//     bound with planeDone open.
//   - TestServerReloadAfterCloseStartsNothing (THE RELOAD-AFTER-CLOSE
//     PIN): the reload guard removed → a generation attaches (everRan).
//   - TestServerReloadParkedInTheReapStartsNothingAfterClose (THE
//     GUARD'S-PLACEMENT PIN, code review round 1): the guard reduced to
//     its entry check → the reload resumes past the reap into a host.
//   - TestServerCloseWaitsForPluginPlane: the waits removed → no wait on
//     a settling plane; the bound removed → the wedged pin hangs; a
//     deadline per wait (two) → the both-wedged Close costs two bounds.
//   - TestServerCloseWaitsOutARebuildInFlight (THE IDLE-WATCHER-LOCK PIN,
//     code review round 1): the idle watcher without rebuildMu → the
//     plane settles under a rebuild in flight.
//   - TestServerCloseAnalyticsBootRefusalSettlesAtBoot (THE BOOT-REFUSAL
//     PIN, code review round 1 item 1): the two settle calls of the boot
//     refusals removed → done open and the derived context alive at boot.
//   - TestServerCloseWaitsOutADetachInFlight (THE DETACH-RACE PIN, code
//     review round 2 item 1): the idle watcher's wait on the last
//     generation's done removed → the plane settles under the running
//     teardown (the unfixed tree, red at the still-open check); the stop
//     after the wait dropped → done alone never settles the plane.
//   - TestServerCloseKeepsLastGenPastTheDetach (THE SETTER PIN, code
//     review round 3): startPluginRuntime's `p.lastGen = rt` deleted →
//     lastGen nil after a REAL start (the idle watcher would stop the
//     drainers at once: the detach race again); a clear at the detach →
//     lastGen no longer the generation that ran after Close.
//
// THE NAMED MUTANTS of add-full-server-close (design R-F6), the three
// Q-E5 pins at the end of this file, which read the Server's kept loop
// contexts and releases (jobsLifecycle, triageLifecycle, trackerLifecycle,
// loopReleases):
//
//   - TestServerCloseEndsCallerContextPlanes (THE CALLER-CONTEXT PIN): a
//     plane keeping its opts.*Ctx unchanged (the jobs registry's, the
//     triage consumer's or the tracker plane's) → its derived context is
//     never kept or stays alive after Close. Green under "the helper's
//     AfterFunc removed": Close's releases cancel the three synchronously.
//   - TestServerStopEndsTheDerivedContexts (THE AFTERFUNC PIN): the
//     helper's AfterFunc removed → the derived contexts stay alive to the
//     bound after stop() alone (TestServerCloseSettlesBufferedDescribes is
//     red there too, through the plugin plane).
//   - TestServerCloseReleasesTheLoopContexts (THE RELEASE PIN): Close
//     without its release loop → every counter stays zero.
//   - TestServerCloseAfterCallerCancelReturnsAtOnce (THE CALLER-CANCEL
//     PROBE, adapted in the code review of record's round 1, item 2): the
//     plugin settle's `p.release()` (routes_plugin.go, the planeDone
//     closer) removed → the counting wrapper of `p.release` reads 0
//     releases. (The read it replaces, `runCtx.Err()` after Close, was
//     blind to that mutant: a child of the cancelled JobsCtx is done
//     whatever settle did.)

import (
	"bytes"
	"context"
	"log/slog"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/plugin"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/triage"
)

// TestServerCloseWaitsForPluginPlane pins Close's bounded wait on the
// plugin plane and the analytics forward loop, the tus pin's shape
// (tus_internal_test.go TestTusCloseWaitsForPoolDone): hand-built servers
// with a substituted plane, a var-shortened bound. The waits are
// idempotent; a wedged plane (or loop) gets the log-and-proceed warning;
// BOTH waits ride ONE deadline, so a plugin wait that spent it leaves the
// analytics wait nothing (the 15 s worst case is tusCloseWait +
// pluginCloseWait, never more).
func TestServerCloseWaitsForPluginPlane(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))

	// A settling plane: planeDone closes 150 ms in — Close must not
	// return before the plane actually settled.
	done := make(chan struct{})
	s := &Server{log: log, plugins: &pluginPlane{planeDone: done}}
	time.AfterFunc(150*time.Millisecond, func() { close(done) })
	start := time.Now()
	s.Close()
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("Close returned after %v — it did not wait for the plugin plane", elapsed)
	}
	// Idempotent: a second Close returns at once (no re-wait).
	start = time.Now()
	s.Close()
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Fatalf("second Close took %v — the wait is not idempotent", elapsed)
	}

	// A wedged plugin plane: planeDone never closes — Close proceeds at
	// the bound with the warning.
	old := pluginCloseWait
	pluginCloseWait = 60 * time.Millisecond
	t.Cleanup(func() { pluginCloseWait = old })
	logs.Reset()
	s2 := &Server{log: log, plugins: &pluginPlane{planeDone: make(chan struct{})}}
	start = time.Now()
	s2.Close()
	elapsed := time.Since(start)
	if elapsed < 50*time.Millisecond {
		t.Fatalf("wedged plugin Close returned after %v — it did not honor the bound", elapsed)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("wedged plugin Close hung for %v — the bound is not bounded", elapsed)
	}
	if !strings.Contains(logs.String(), "plugins: plane did not settle at close; proceeding") {
		t.Fatalf("wedged plugin Close did not log the warning; logs:\n%s", logs.String())
	}

	// A wedged analytics loop: the same, from its own wait.
	logs.Reset()
	s3 := &Server{log: log, analytics: &analyticsPlane{done: make(chan struct{})}}
	start = time.Now()
	s3.Close()
	if elapsed = time.Since(start); elapsed < 50*time.Millisecond {
		t.Fatalf("wedged analytics Close returned after %v — it did not honor the bound", elapsed)
	}
	if !strings.Contains(logs.String(), "analytics: forward loop did not settle at close; proceeding") {
		t.Fatalf("wedged analytics Close did not log the warning; logs:\n%s", logs.String())
	}

	// BOTH wedged: one deadline — the whole Close costs about one bound, not
	// two, and both warnings are written. The bound is 200 ms here (the
	// 60 ms is restored after) so the assertion can tell ONE deadline
	// (about 200 ms) from a wait that starts its own (about 400 ms): at
	// 60 ms a per-wait deadline costs 120 ms and would pass.
	pluginCloseWait = 200 * time.Millisecond
	logs.Reset()
	s4 := &Server{log: log, plugins: &pluginPlane{planeDone: make(chan struct{})},
		analytics: &analyticsPlane{done: make(chan struct{})}}
	start = time.Now()
	s4.Close()
	elapsed = time.Since(start)
	if elapsed > 300*time.Millisecond {
		t.Fatalf("two wedged planes took %v — the waits do not share one timer", elapsed)
	}
	for _, want := range []string{"plugins: plane did not settle at close", "analytics: forward loop did not settle at close"} {
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("missing %q in the wedged Close's logs:\n%s", want, logs.String())
		}
	}
	pluginCloseWait = 60 * time.Millisecond

	// No plane at all: nothing to wait on, instant.
	s5 := &Server{log: log}
	start = time.Now()
	s5.Close()
	if time.Since(start) > time.Second {
		t.Fatal("Close without a plugin plane or an analytics loop must not wait")
	}
}

// bootClosePinServer builds a REAL server over a temp SQLite database
// with no config Manager (plugins off at boot: the hostless plane) and
// no listener; mutate edits the config before the boot (nil = none). The
// database closes after the server (the caller's own Close, or the
// cleanup's) — the test env's law.
func bootClosePinServer(t *testing.T, opts Options, mutate func(*config.Config)) *Server {
	t.Helper()
	dir := t.TempDir()
	ctx := t.Context()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "close.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://" + filepath.Join(dir, "close.db"),
		StorageURL: "fs://" + filepath.Join(dir, "objects"), DiskCapRatio: 0.90,
		AutoCreateProjects: true,
		Limits:             config.Limits{MaxBodyBytes: 1 << 20, MaxFileBytes: 1 << 20},
	}
	if mutate != nil {
		mutate(cfg)
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	if opts.IPRatePerMin == 0 {
		opts.IPRatePerMin = -1
	}
	srv := NewWithOptions(cfg, d, st, svc, nil, opts)
	t.Cleanup(func() {
		srv.Close()
		_ = d.Close()
	})
	return srv
}

// TestServerCloseAfterCallerCancelReturnsAtOnce pins the delta's "The
// caller's context still ends the plane" and "Close is idempotent": a
// test that cancels the JobsCtx it supplied and waits on
// WaitPluginTeardown settles the plane as before, and a later Close
// returns without waiting on it; a second Close returns at once.
func TestServerCloseAfterCallerCancelReturnsAtOnce(t *testing.T) {
	jobsCtx, cancel := context.WithCancel(context.Background())
	srv := bootClosePinServer(t, Options{JobsCtx: jobsCtx}, nil)
	p := srv.plugins
	if p.runCtx == nil {
		t.Fatal("the plane has no lifecycle context")
	}
	// The release read at the end goes through a counting wrapper, installed
	// BEFORE the cancel: the planeDone closer reads p.release only after the
	// drainers saw runCtx end, so this write is ordered before its read (the
	// code review of record, round 1 item 2 — the old read, runCtx.Err()
	// after Close, could not fail: a child of the cancelled JobsCtx is done
	// whatever settle did).
	var released atomic.Int32
	realRelease := p.release
	p.release = func() { released.Add(1); realRelease() }
	cancel()
	if p.runCtx.Err() == nil {
		t.Fatal("the caller's JobsCtx cancel did not reach the plane's derived context")
	}
	select {
	case <-srv.WaitPluginTeardown():
	case <-time.After(10 * time.Second):
		t.Fatal("the caller's JobsCtx cancel did not settle the plane")
	}
	start := time.Now()
	srv.Close()
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("Close after the caller's cancel took %v — it waited on a settled plane", elapsed)
	}
	start = time.Now()
	srv.Close()
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Fatalf("second Close took %v — not idempotent", elapsed)
	}
	// The settled plane released its derivation itself (the planeDone closer, R-F3):
	// read through a counting wrapper installed before the cancel (the closer reads
	// p.release only after the drainers saw runCtx end, so the write is ordered before
	// the read). A poll: the closer releases just AFTER planeDone closes.
	deadline := time.Now().Add(2 * time.Second)
	for released.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if n := released.Load(); n != 1 {
		t.Fatalf("the settled plane ran its release %d times, want exactly 1: the derivation was not released at settle", n)
	}
}

// TestServerCloseSettlesBufferedDescribes is THE TEARDOWN-ROWS PIN
// (design R-E5): Close does not return before the plugin plane settled
// — every describe the generation drainer still held is booked before
// Close returns. A slowed p.book (about 200 ms a booking), three
// describes sent (about 600 ms of booking, under the bound), Close, and
// the count read IMMEDIATELY after Close returns, no polling. Only the
// slowed booking is deterministic: the audit drainer writes rows as
// they arrive, with nothing a test can slow, so buffered audit rows are
// not the pin.
func TestServerCloseSettlesBufferedDescribes(t *testing.T) {
	const perBooking = 200 * time.Millisecond
	const describes = 3
	// The bound stays above the drain (about 600 ms) and makes a mutant's
	// give-up fast: a plane that never settles is given up at 3 s, not 10.
	old := pluginCloseWait
	pluginCloseWait = 3 * time.Second
	t.Cleanup(func() { pluginCloseWait = old })

	srv := bootClosePinServer(t, Options{}, nil)
	p := srv.plugins
	var booked atomic.Int64
	p.book = func(ctx context.Context, ev plugin.DetectorDescribeEvent) error {
		time.Sleep(perBooking) // the slowed booking (ignores its ctx: the point is the wait)
		booked.Add(1)
		return nil
	}
	for i := 0; i < describes; i++ {
		p.describeObserved(plugin.DetectorDescribeEvent{PluginID: "slow"})
	}
	start := time.Now()
	srv.Close()
	elapsed := time.Since(start)
	// READ AT ONCE, no polling.
	n := booked.Load()
	if n != describes {
		t.Fatalf("booked %d of %d describes right after Close returned (%v): Close returned before the plane settled", n, describes, elapsed)
	}
	select {
	case <-srv.WaitPluginTeardown():
	default:
		t.Fatalf("Close returned after %v with the plugin plane unsettled: it gave up at the bound", elapsed)
	}
	if elapsed >= pluginCloseWait {
		t.Fatalf("Close took %v — the bound; the drain (about %v) should have settled first", elapsed, time.Duration(describes)*perBooking)
	}
}

// TestServerReloadAfterCloseStartsNothing is THE RELOAD-AFTER-CLOSE PIN
// (design R-E2): a config reload that arrives after Close was called
// loads no host, spawns no process and attaches no generation. The
// server boots with plugins OFF (no Manager); Close; then onPluginsReload
// directly with a snapshot that WOULD enable plugins (an empty plugin
// root: a host loads zero plugins, but a generation still attaches and
// everRan flips — exactly what the guard must prevent). The pin fails
// deterministically when the guard is removed. It cannot tell the entry
// check from the placement after the reap (the code review reads that);
// with no runtime at boot there is no reap to wait out.
func TestServerReloadAfterCloseStartsNothing(t *testing.T) {
	srv := bootClosePinServer(t, Options{}, nil)
	p := srv.plugins
	root := t.TempDir() // an absolute, empty plugin root
	srv.Close()
	srv.onPluginsReload(nil, &config.Snapshot{Dir: &config.DirConfig{
		Plugins: &config.PluginsSettings{Enabled: true, Dir: root}}})
	p.mu.Lock()
	ran, rt := p.everRan, p.runtime
	p.mu.Unlock()
	if ran || rt != nil {
		t.Fatalf("a reload after Close started a generation: everRan=%v runtime=%p", ran, rt)
	}
	// The plane's teardown was not undone: it is settled and stays so.
	select {
	case <-srv.WaitPluginTeardown():
	default:
		t.Fatal("the plugin plane is unsettled after Close and a reload: the teardown was undone")
	}
	// Nothing was written either: the reload never reached
	// ensurePluginTokens, so the pepper row it persists is absent.
	var n int
	if err := srv.db.Read.QueryRowContext(context.Background(), srv.db.Rebind(
		`SELECT count(*) FROM settings WHERE name = ?`), pluginPepperSettingName).Scan(&n); err != nil {
		t.Fatalf("count pepper rows: %v", err)
	}
	if n != 0 {
		t.Fatalf("the reload after Close wrote the token pepper row (%d row): it reached ensurePluginTokens", n)
	}
}

// TestServerReloadParkedInTheReapStartsNothingAfterClose is THE
// GUARD'S-PLACEMENT PIN (design R-E2; the code review's round 1): the
// guard that carries the weight is the one AFTER the previous generation's
// reap, so a reload that passed the entry check and then parked in
// <-rt.done while Close ran resumes into nothing. A stub generation (a
// no-op cancel, an open done) sits on the plane; onPluginsReload runs on
// a goroutine until rebuildMu is held (the rebuild's first line to its
// return: the reap is the only place it holds it for long); Close runs;
// the stub's reap ends 200 ms later. Then no generation attached, no
// pepper row written, the plane settled. Red under the entry-check-only
// mutant (the resume loads a host: everRan flips, the pepper row lands);
// TestServerReloadAfterCloseStartsNothing PASSES under that mutant, which
// is why this pin exists.
func TestServerReloadParkedInTheReapStartsNothingAfterClose(t *testing.T) {
	srv := bootClosePinServer(t, Options{}, nil)
	p := srv.plugins
	root := t.TempDir() // an absolute, empty plugin root
	rt := &pluginRuntime{cancel: func() {}, done: make(chan struct{})}
	p.mu.Lock()
	p.runtime = rt
	p.lastGen = rt // as a generation that ran carries it (the idle watcher waits on it)
	p.mu.Unlock()

	reloaded := make(chan struct{})
	go func() {
		defer close(reloaded)
		srv.onPluginsReload(nil, &config.Snapshot{Dir: &config.DirConfig{
			Plugins: &config.PluginsSettings{Enabled: true, Dir: root}}})
	}()
	// A TryLock that succeeds is released at once and polled again; one
	// that fails means the rebuild holds the mutex, bound for the reap.
	parked := time.Now().Add(5 * time.Second)
	for p.rebuildMu.TryLock() {
		p.rebuildMu.Unlock()
		if time.Now().After(parked) {
			t.Fatal("the reload never took rebuildMu")
		}
		time.Sleep(time.Millisecond)
	}

	closed := make(chan struct{})
	go func() { srv.Close(); close(closed) }()
	time.Sleep(200 * time.Millisecond) // Close runs while the rebuild is parked in the reap
	close(rt.done)                     // the previous generation finished reaping: the reload resumes
	select {
	case <-reloaded:
	case <-time.After(10 * time.Second):
		t.Fatal("the reload did not return after the reap ended")
	}
	select {
	case <-closed:
	case <-time.After(10 * time.Second):
		t.Fatal("Close did not return")
	}
	p.mu.Lock()
	ran, got := p.everRan, p.runtime
	p.mu.Unlock()
	if ran || got != nil {
		t.Fatalf("a reload parked in the reap started a generation after Close: everRan=%v runtime=%p", ran, got)
	}
	select {
	case <-srv.WaitPluginTeardown():
	default:
		t.Fatal("the plugin plane is unsettled after Close and the reload")
	}
	var n int
	if err := srv.db.Read.QueryRowContext(context.Background(), srv.db.Rebind(
		`SELECT count(*) FROM settings WHERE name = ?`), pluginPepperSettingName).Scan(&n); err != nil {
		t.Fatalf("count pepper rows: %v", err)
	}
	if n != 0 {
		t.Fatalf("the reload parked in the reap wrote the token pepper row (%d row): it resumed into ensurePluginTokens", n)
	}
}

// TestServerCloseWaitsOutARebuildInFlight is THE IDLE-WATCHER-LOCK PIN
// (design R-E2; the code review's round 1): the idle watcher takes
// rebuildMu BEFORE it reads the runtime, so its idle decision is ordered
// with a rebuild in flight. The test HOLDS rebuildMu (a rebuild past the
// guard, nothing published yet); Close runs; the lifecycle ends (runCtx)
// but the plane must NOT settle while the lock is held — a watcher
// without the lock reads "idle", stops the drainers, and Close returns
// before the late generation is torn down. A generation published and
// the lock released: still not settled (the watcher finds it and leaves
// the drainers to its own teardown); then that teardown
// (stopAuditDrainer and the generation's done, as its watcher would)
// settles the plane and Close returns. Red under the
// watcher-without-the-lock mutant at the first still-open check.
func TestServerCloseWaitsOutARebuildInFlight(t *testing.T) {
	srv := bootClosePinServer(t, Options{}, nil)
	p := srv.plugins
	planeDone := srv.WaitPluginTeardown()
	p.rebuildMu.Lock() // a rebuild past the guard: nothing published yet
	closed := make(chan struct{})
	go func() { srv.Close(); close(closed) }()
	select {
	case <-p.runCtx.Done():
	case <-time.After(10 * time.Second):
		p.rebuildMu.Unlock()
		t.Fatal("the lifecycle context did not end at Close")
	}
	if !stillOpen(planeDone, 150*time.Millisecond) {
		p.rebuildMu.Unlock()
		t.Fatal("the plane settled while a rebuild held rebuildMu: the idle watcher decided without the lock")
	}
	rt := &pluginRuntime{cancel: func() {}, done: make(chan struct{})}
	p.mu.Lock()
	p.runtime = rt // the rebuild publishes its generation
	p.lastGen = rt // as startPluginRuntime does, beside the publish
	p.mu.Unlock()
	p.rebuildMu.Unlock()
	if !stillOpen(planeDone, 150*time.Millisecond) {
		t.Fatal("the plane settled with a generation attached: the drainers must stay for its teardown")
	}
	p.stopAuditDrainer() // the generation's teardown, as its watcher runs it
	close(rt.done)
	select {
	case <-closed:
	case <-time.After(10 * time.Second):
		t.Fatal("Close did not return after the generation tore down")
	}
}

// stillOpen reports whether ch was still open after d (true) or closed
// during it (false).
func stillOpen(ch <-chan struct{}, d time.Duration) bool {
	select {
	case <-ch:
		return false
	case <-time.After(d):
		return true
	}
}

// TestServerCloseWaitsOutADetachInFlight is THE DETACH-RACE PIN (design
// R-E2; the code review's round 2, item 1): the idle watcher, finding the
// plane idle, must not stop the drainers while the last generation's
// teardown is still running. detachRuntime clears p.runtime BEFORE
// stopRuntime runs (the dispatcher drain, host.Stop and the teardown
// rows it emits), so a watcher that reads "idle" in that window and
// stops the drainers closes planeDone under the running teardown: Close
// returns, and the plugin.stopped rows emitted afterwards stay buffered
// for good. The test makes the window deterministic: a stub generation
// (a no-op cancel, an open done) on the plane, as startPluginRuntime
// publishes it; rebuildMu HELD, so the watcher — which takes it before
// it reads the runtime — cannot read yet; Close; the lifecycle ends; the
// detach simulated (p.runtime = nil under p.mu); the lock released. The
// plane must NOT settle while the generation's done is open. Then the
// teardown's end SETTLES it (planeDone closed well inside Close's bound —
// a Close that merely returned could have given up at the bound with the
// drainers still running) and Close returns: in the first subtest as the
// runtime watcher runs it (stopAuditDrainer, then done); in the second by
// done alone, which pins the watcher's OWN stop after its wait (a plane
// whose generation was reaped by a rebuild, its watcher gone, has nobody
// else to stop the drainers at Close). Red on the unfixed tree at the
// still-open check: the watcher stops the drainers at the detach, and the
// plane settles under the running teardown.
func TestServerCloseWaitsOutADetachInFlight(t *testing.T) {
	// A mutant's give-up is fast (3 s, not 10): the assertions read the
	// plane's settlement directly, never the bound.
	old := pluginCloseWait
	pluginCloseWait = 3 * time.Second
	t.Cleanup(func() { pluginCloseWait = old })
	cases := []struct {
		name     string
		teardown func(p *pluginPlane, rt *pluginRuntime) // the generation's teardown end
	}{
		{"the teardown stops the drainer, then done, as the runtime watcher does", func(p *pluginPlane, rt *pluginRuntime) {
			p.stopAuditDrainer()
			close(rt.done)
		}},
		{"done alone: the watcher's own stop after its wait", func(_ *pluginPlane, rt *pluginRuntime) {
			close(rt.done)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := bootClosePinServer(t, Options{}, nil)
			p := srv.plugins
			planeDone := srv.WaitPluginTeardown()
			rt := &pluginRuntime{cancel: func() {}, done: make(chan struct{})}
			p.mu.Lock()
			p.runtime = rt // as startPluginRuntime publishes a generation
			p.lastGen = rt // … and records it for the idle watcher
			p.mu.Unlock()
			p.rebuildMu.Lock() // held: the watcher reads the runtime only under it, so it cannot read yet
			closed := make(chan struct{})
			go func() { srv.Close(); close(closed) }()
			select {
			case <-p.runCtx.Done():
			case <-time.After(10 * time.Second):
				p.rebuildMu.Unlock()
				t.Fatal("the lifecycle context did not end at Close")
			}
			p.mu.Lock()
			p.runtime = nil // the detach: detachRuntime clears the runtime BEFORE stopRuntime runs
			p.mu.Unlock()
			p.rebuildMu.Unlock() // the watcher now reads: idle, the teardown still running (done open)
			if !stillOpen(planeDone, 300*time.Millisecond) {
				t.Fatal("the plane settled while the detached generation's teardown was still running: the idle watcher stopped the drainers at the detach")
			}
			tc.teardown(p, rt)
			// The plane SETTLES at the teardown's end, inside the bound: this is
			// what the second case pins (the watcher's own stop after its
			// wait); Close returning alone would pass a give-up at the bound.
			select {
			case <-planeDone:
			case <-time.After(2 * time.Second):
				p.stopAuditDrainer() // let the cleanup's Close return; the verdict is already red
				t.Fatal("the plane did not settle after the generation's teardown ended: the idle watcher did not stop the drainers after its wait")
			}
			select {
			case <-closed:
			case <-time.After(10 * time.Second):
				t.Fatal("Close did not return after the plane settled")
			}
		})
	}
}

// TestServerCloseKeepsLastGenPastTheDetach is THE SETTER PIN (code
// review round 3, the one item): the detach-race fix rests on ONE
// production line, `p.lastGen = rt` in startPluginRuntime, and no
// committed test failed when it was deleted — the three pins that read
// the field (TestServerReloadParkedInTheReapStartsNothingAfterClose,
// TestServerCloseWaitsOutARebuildInFlight and
// TestServerCloseWaitsOutADetachInFlight) set it themselves, as a real
// generation carries it. With the setter gone `last` is nil at Close and
// the idle watcher stops the drainers at once: the old race is back (the
// removed real-host scratch read 6 of 8 Closes early). So this pin runs
// a REAL start: a server booted hostless (plugins off), the token store
// resolved as the reload path does (ensurePluginTokens — the start
// refuses a half-on generation without it), then startPluginRuntime
// itself over an EMPTY plugin dir (a host loads zero plugins, but a
// generation attaches: the shape the reload-after-Close pin relies on).
// Read under p.mu at the start's return: lastGen IS the runtime, set.
// Then Close: the generation's watcher detaches it (p.runtime clears
// BEFORE stopRuntime) and the plane settles; read under p.mu after the
// settle: the runtime is gone and lastGen is STILL that generation —
// never cleared, which is what lets the idle watcher wait for its done
// once the plane reads idle. Red at the first check under the
// setter-deleted mutant; red at the second under a clear at the detach.
func TestServerCloseKeepsLastGenPastTheDetach(t *testing.T) {
	srv := bootClosePinServer(t, Options{}, nil)
	p := srv.plugins
	if err := srv.ensurePluginTokens(); err != nil {
		t.Fatalf("resolve the token store: %v", err)
	}
	if err := srv.startPluginRuntime(&config.PluginsSettings{Enabled: true, Dir: t.TempDir()}, nil); err != nil {
		t.Fatalf("startPluginRuntime over the empty plugin dir: %v", err)
	}
	p.mu.Lock()
	rt, last := p.runtime, p.lastGen
	p.mu.Unlock()
	if rt == nil || last != rt {
		t.Fatalf("after a real startPluginRuntime: runtime=%p lastGen=%p — the start did not record the generation the idle watcher waits for", rt, last)
	}
	srv.Close()
	select {
	case <-srv.WaitPluginTeardown():
	case <-time.After(10 * time.Second):
		t.Fatal("the plugin plane did not settle after Close")
	}
	p.mu.Lock()
	rt2, last2 := p.runtime, p.lastGen
	p.mu.Unlock()
	if rt2 != nil {
		t.Fatalf("after Close the runtime is still attached (%p): the generation did not detach", rt2)
	}
	if last2 != rt {
		t.Fatalf("after the detach: lastGen=%p, want the generation that ran (%p) — it was cleared, and the idle watcher has nothing to wait for", last2, rt)
	}
}

// TestServerCloseAnalyticsBootRefusalSettlesAtBoot is THE BOOT-REFUSAL
// PIN (design R-E3; the code review's round 1, item 1): a plane that
// boots OFF on either of initAnalytics' two refusals — an unknown
// provider, and a describe the provider refuses (plausible's
// auto-tracking script, TestAnalyticsBootRefusal's exact shape) — never
// starts its loop, and is settled AT BOOT: done closed and the AfterFunc
// registration released, both read BEFORE Close. Without the settle calls
// done stays open and the registration live, so every Close pays
// pluginCloseWait (10 s in production) and logs the "did not settle"
// warning for a loop that never ran. Red when the two boot-refusal settle
// calls are removed.
func TestServerCloseAnalyticsBootRefusalSettlesAtBoot(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.Analytics
	}{
		{"unknown provider", config.Analytics{Provider: "nope", ScriptURL: "https://x.example.com/s.js", SiteID: "x"}},
		{"refused describe (plausible's auto-tracking script)", config.Analytics{Provider: "plausible", ScriptURL: "https://p.example.com/script.js", SiteID: "example.com"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := bootClosePinServer(t, Options{}, func(c *config.Config) { c.Analytics = tc.cfg })
			p := srv.analytics
			if p == nil {
				t.Fatal("no analytics plane")
			}
			if p.active() {
				t.Fatalf("analytics is ON at boot: provider %s", p.provider.Name())
			}
			// Read BEFORE Close.
			select {
			case <-srv.analyticsLoopDone():
			default:
				t.Fatal("analyticsLoopDone is open at boot after a boot refusal: Close will pay the bound for a loop that never ran")
			}
			// Read BEFORE Close: the derived lifecycle context is done at boot —
			// settle released it (a settle that closed done alone would leave
			// it alive, and the AfterFunc registration with it).
			if p.runCtx.Err() == nil {
				t.Fatal("the derived lifecycle context is alive at boot after a boot refusal: the derivation was not released")
			}
		})
	}
}

// loopPlaneNames orders the three caller-context planes the Q-E5 pins
// read (add-full-server-close R-F3), in the Server's construction order
// of their releases (initTriage, initTracker, then the jobs registry).
var loopPlaneNames = []string{"triage", "tracker", "jobs"}

// derivedLoopContexts reads the Server's kept derived contexts by plane
// name; a nil entry means that plane never derived through the helper.
func derivedLoopContexts(srv *Server) map[string]context.Context {
	return map[string]context.Context{
		"jobs":    srv.jobsLifecycle,
		"triage":  srv.triageLifecycle,
		"tracker": srv.trackerLifecycle,
	}
}

// bootLoopContextPinServer boots THE CALLER-CONTEXT SHAPE the Q-E5 pins
// read (add-full-server-close R-F6): roles all, so the jobs registry runs
// beside the triage consumer and the tracker plane, each on a FRESH caller
// context the test itself never cancels before Close (its cancels are the
// cleanup, registered first: they run after the server's Close), with the
// fast polls the tracker env uses. Returns the server and the caller's
// three contexts, by plane name.
func bootLoopContextPinServer(t *testing.T) (*Server, map[string]context.Context) {
	t.Helper()
	caller := map[string]context.Context{}
	for _, name := range loopPlaneNames {
		ctx, cancel := context.WithCancel(context.Background())
		caller[name] = ctx
		t.Cleanup(cancel) // registered BEFORE bootClosePinServer's: runs after its Close
	}
	settings := triage.DefaultSettings()
	settings.PollInterval, settings.SweepInterval = 40*time.Millisecond, 80*time.Millisecond
	srv := bootClosePinServer(t, Options{JobsCtx: caller["jobs"], TriageCtx: caller["triage"],
		TrackerCtx: caller["tracker"], Triage: &settings, TrackerPoll: 20 * time.Millisecond},
		func(c *config.Config) { c.Roles = config.RoleAll })
	return srv, caller
}

// TestServerCloseEndsCallerContextPlanes is THE CALLER-CONTEXT PIN
// (add-full-server-close R-F6, Q-E5): a server built with its own JobsCtx,
// TriageCtx and TrackerCtx — the three contexts the jobs registry, the
// triage consumer and the tracker plane take — and closed while the caller
// has NOT cancelled them. Every DERIVED context the server kept is done
// after Close (the three planes end on Close: no caller-owned lifetime past
// it), and the caller's three are NOT (Close cancels the child, never the
// parent: a caller that reuses its context for a second server keeps it).
// Red under the mutant "a plane keeps its opts.*Ctx unchanged" (its
// derived context is never kept, or stays alive after Close). Green under
// "the helper's AfterFunc removed": Close's releases cancel the three
// synchronously, which is why TestServerStopEndsTheDerivedContexts reads
// them after stop() alone.
func TestServerCloseEndsCallerContextPlanes(t *testing.T) {
	srv, caller := bootLoopContextPinServer(t)
	derived := derivedLoopContexts(srv)
	for _, name := range loopPlaneNames {
		if derived[name] == nil {
			t.Fatalf("no derived %s context: the %s plane did not derive through lifecycleCtx", name, name)
		}
		if derived[name].Err() != nil {
			t.Fatalf("the derived %s context is done before Close", name)
		}
	}
	srv.Close()
	for _, name := range loopPlaneNames {
		if derived[name].Err() == nil {
			t.Fatalf("the derived %s context is alive after Close: the %s plane keeps a caller-owned lifetime past Close", name, name)
		}
		if caller[name].Err() != nil {
			t.Fatalf("Close cancelled the CALLER's %s context: a caller that reuses it for a second server would lose it", name)
		}
	}
}

// TestServerStopEndsTheDerivedContexts is THE AFTERFUNC PIN
// (add-full-server-close R-F6): the derived contexts of the three
// caller-context planes are read after s.stop() ALONE — the server's own
// cancel, no Close (an internal test: s.stop is unexported) — with a
// bounded poll, because the AfterFunc cancels them a moment later in its
// own goroutine (the code's own comment, initPlugins). Then every derived
// context is done and the caller's three are NOT. THE pin for the mutant
// "the helper's AfterFunc removed": nothing but Close's releases would end
// the three, so they stay alive to the bound (TestServerCloseEnds-
// CallerContextPlanes cannot see that mutant: Close's releases cancel the
// three synchronously). The EXISTING pin that catches it through the
// plugin plane is TestServerCloseSettlesBufferedDescribes (without the
// AfterFunc the plane never settles and Close gives up at the bound).
func TestServerStopEndsTheDerivedContexts(t *testing.T) {
	srv, caller := bootLoopContextPinServer(t)
	derived := derivedLoopContexts(srv)
	const bound = 5 * time.Second
	srv.stop()
	deadline := time.Now().Add(bound)
	for _, name := range loopPlaneNames {
		for derived[name].Err() == nil {
			if time.Now().After(deadline) {
				t.Fatalf("the derived %s context is still alive %v after stop(): nothing but the helper's AfterFunc ends it here", name, bound)
			}
			time.Sleep(time.Millisecond)
		}
	}
	for _, name := range loopPlaneNames {
		if caller[name].Err() != nil {
			t.Fatalf("stop() cancelled the CALLER's %s context", name)
		}
	}
}

// TestServerCloseReleasesTheLoopContexts is THE RELEASE PIN
// (add-full-server-close R-F3's no-exception law): Close calls the
// release of every derived loop context — the AfterFunc registration
// dropped and the child cancelled synchronously, which is what makes the
// three contexts reliably done when Close returns. Each kept release is
// replaced by a counting wrapper around the real one; after Close every
// counter reads exactly one, and a second Close runs none (closeOnce).
// Red under the mutant "Close does not call the releases" (every counter
// stays zero; TestServerCloseEndsCallerContextPlanes cannot be that
// mutant's reading: it reads after Close's waits, by which time the
// AfterFunc has most likely fired).
func TestServerCloseReleasesTheLoopContexts(t *testing.T) {
	srv := bootClosePinServer(t, Options{}, func(c *config.Config) { c.Roles = config.RoleAll })
	if len(srv.loopReleases) != len(loopPlaneNames) {
		t.Fatalf("the server keeps %d loop releases, want %d (jobs registry, triage consumer, tracker plane)", len(srv.loopReleases), len(loopPlaneNames))
	}
	calls := make([]int, len(srv.loopReleases))
	for i, release := range srv.loopReleases {
		srv.loopReleases[i] = func() { calls[i]++; release() }
	}
	srv.Close()
	for i, n := range calls {
		if n != 1 {
			t.Fatalf("release %d ran %d times under Close, want exactly 1: Close does not call the releases", i, n)
		}
	}
	srv.Close()
	for i, n := range calls {
		if n != 1 {
			t.Fatalf("a second Close ran release %d again (%d calls): Close is not idempotent", i, n)
		}
	}
}
