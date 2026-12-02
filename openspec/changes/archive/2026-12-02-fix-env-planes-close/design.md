# Design: Close settles the planes it owns; every env closes its server

Source: `openspec/FOLLOWUPS.md`, the section "Finished test envs keep
their planes alive for the shard's life ..." (2026-11-30), carried
verbatim in `proposal.md`. This is a SPEC DRAFTED ON THE SONNET
FALLBACK while the implementation model is rate-limited until 17:30;
the opus spec review of record follows before any implementation
(tasks 0). ROUND 1 of that review (FIX-FIRST, eight items) is folded
here on the sonnet fallback; the re-review is owed on the logic items.
Every line reference is at the head of the worktree (`77e51187`, no
code drift to `2cacb53e`) and is re-read by task 1.

## 1. Context: what exists, verified in the tree

### 1.1 The server's lifecycle contexts

- `NewWithOptions` makes `s.baseCtx, s.stop = context.WithCancel(
  context.Background())` (`server.go:248`). `Close` calls `s.stop()`
  (`server.go:650`), then `s.tri.Close()`, then waits `tusCloseWait`
  (5 s, `tus.go:549`) for the tus pool's `done`, logging "tus:
  completion pool did not drain at close; proceeding" when it passes.
  Idempotent through `closeOnce`.
- The planes that DEFAULT their context to `s.baseCtx` (so `Close`
  ends them): the live manager (`server.go:332`), the jobs registry
  (`:414` to `:416`), the triage consumer (`:507` to `:511`), the
  tracker plane (`:568` to `:572`), the tus dispatcher (`tus.go:597`,
  `case <-ctx.Done()`).
- The planes that default to `context.Background()` (so `Close` never
  ends them; the delta changes ONLY these two, review item 2): the PLUGIN plane (`routes_plugin.go:156` to `:159`,
  `runCtx := s.opt.JobsCtx; if nil, Background`) and the ANALYTICS
  forward loop (`routes_analytics.go:128` to `:131`; its goroutine ends
  on `p.runCtx.Done()`, `:251`, and only runs when a provider is
  configured, `:246`). The analytics loop is not in the source; it is
  the same asymmetry, found by the reading the source asked for, and
  it is carried as a ruling (section 2, R-E3), never silently.

### 1.2 The plugin plane's goroutines and their ends

`initPlugins` (`routes_plugin.go:154`) starts, in every server whether
plugins are enabled or not (the plane exists first, the host after):

1. the audit drainer (`:180`), ends on `p.auditStop`;
2. the generation drainer (`go p.runGenerationDrainer()`, `:213`,
   defined at `:1465`), ends on the same stop signal after its bounded
   drain, closes `genDone`;
3. the `planeDone` closer (`:214`), ends when both drainers did;
4. the idle watcher (`:232` to `:239`): `<-p.runCtx.Done()`, and when no
   runtime is attached stops the audit drainer.

With a runtime attached (plugins enabled), `startPluginRuntime` adds
the heartbeat and the watcher (`:364` to `:407`): `<-watchCtx.Done()`,
`detachRuntime`, then `stopAuditDrainer` when `p.runCtx.Err() != nil`.
All of it hangs on `p.runCtx`, which is `Options.JobsCtx` or
Background. `WaitPluginTeardown` (`:301`) hands out `planeDone`.

All four of the plane's own goroutines (the source's "three goroutines
and the generation drainer") are therefore parked for the process's
life when `JobsCtx` is Background, and a runtime adds its heartbeat and
watcher: the source's "38 envs' planes at the cut".

### 1.3 Who calls Close, and who cancels JobsCtx

- Production (review item 1, corrected): two binaries build a server.
  `cmd/testorama-srv/serve.go:209` to `:214` builds one with no config
  `Manager`, calls `srv.Close()` at `:248` after `httpSrv.Shutdown`
  (10 s) and closes the database by `defer d.Close()` at `:169` after
  it; with no `Manager` its plugin plane never has a host, audit rows
  or describe bookings (plugins start only with a `Manager`,
  `routes_plugin.go:637` to `:640`). The full server
  (`internal/commands/full/serve.go:166` to `:169` passes the
  `Manager`) returns `httpSrv.Shutdown(...)` at `:311` to `:317` and
  NEVER calls `srv.Close()`. `internal/offline/offline.go:382` builds
  a server with `server.New` and never closes it (`Listener.Close`,
  `:394` to `:405`, shuts down only the HTTP server): a known site
  OUTSIDE this change's scope. Nothing in production cancels a
  `JobsCtx` (it is unset).
- Tests that set `JobsCtx` and cancel it themselves: `it_plugins_test.go
  :196` to `:204` (cancel, `<-WaitPluginTeardown`, `ts.Close`; no
  `srv.Close`), `it_notify_test.go:282` to `:288` (the same),
  `it_plugin_detectors_test.go:248` (`stopDetServer`: it does call
  `srv.Close`, `:295`), `it_storage_ops_test.go:50` (`t.Cleanup(cancel)`
  only). The first, second and fourth settle the plane and leave the
  tus pool and the baseCtx loops running, since they never call
  `Close`.
- The env helpers: `newEnv` (`it_test.go:58`; cleanup `:98` to `:106`:
  `ts.Close(); srv.Close(); _ = d.Close()`: lawful, and the plane is
  STILL not settled, since `Close` does not touch it);
  `bootSweepEnv` (`it_security_sweep_internal_test.go:100`; cleanup
  `:109` to `:113`: the same three, lawful in the same way);
  `newAuthEnv` (`it_auth_test.go:75` to `:81`: `ts.Close(); d.Close()`,
  no server `Close`: the tus class).
- The count at the head, by the review's `go/parser` probe of
  `internal/server/*_test.go` (task 1 turns it into the exact list): 71
  `httptest.NewServer(` sites, 46 of them serving a server's `Handler()`
  and 25 serving a stub (an upstream double: no server of ours, no
  plane); 42 server constructions (`New`, `NewWithOptions`,
  `NewWithVersions`, qualified or not), 8 closing in their own
  function, 1 closing through `stopDetServer`, and 33 with no `Close`
  there. These are a SEED, not a bound: the probe reads one function at
  a time, and task 1's table is the count.

## 2. THE RULINGS

### R-E1 The plane's teardown belongs on Server.Close, for every server

Question (a): the plane's teardown on `Server.Close` for every server,
or only under a lifecycle context the test helpers cancel?

RULED: on `Server.Close`, for every server. The reasons, in order
(review item 1: the first reason of the earlier draft, "buffered rows
race the database close in production", is DROPPED, because it is
false: the full server, the only binary that gives the plane a host,
never calls `Close` at its stop, `full/serve.go:311` to `:317`, and
`cmd/testorama-srv`, which does call it at `:248`, has no `Manager`
and so a hostless plane; see 1.3):

1. The plane's own sibling planes (jobs, triage, tracker, live, tus)
   all end on `Close` by default; the plugin plane's comment
   "production never cancels" described a `Close` that did not exist
   in its present shape (the archived `add-plugin-system` design says
   "the same test-lifecycle role TriageCtx plays", and TriageCtx's
   default became `baseCtx`). Test hygiene is the claim: a finished
   env's plane must not outlive it, and `Close` is the one call every
   env already has to make.
2. The cost is bounded and visible: the stop is the plane's existing
   teardown (`detachRuntime`, `stopRuntime`: dispatcher drain, host
   stop, `30 s` `context.WithTimeout` inside `stopRuntime`,
   `routes_plugin.go:450`), reused unchanged; only its trigger is new.

This change claims NO production behaviour gain. The question whether
the full server's own stop path should call `Close` (so the plane tears
down on a graceful stop, a production behaviour change) is the
owner's, carried BLOCKED (section 6, Q-E4).

The alternative (a test-only `JobsCtx` that the env helpers cancel)
is REJECTED: it leaves the inline sites to a second discipline
(cancel a context and wait on a channel) beside the first (`Close`),
and a helper that forgets either leaks the plane again.

### R-E2 The mechanism: one derived lifecycle, the caller's or the server's

In `initPlugins`: the plane's lifecycle context is `p.runCtx`, derived
from the same parent as today (`JobsCtx`, nil = Background) and ALSO
cancelled when `s.baseCtx` is done:

```
parent := s.opt.JobsCtx  // nil = Background, as before
runCtx, cancelRun := context.WithCancel(parent)
stop := context.AfterFunc(s.baseCtx, cancelRun)  // Close cancels baseCtx
```

`Close` already calls `s.stop()`; nothing else is needed to START the
teardown. The caller's `JobsCtx` cancel keeps working unchanged (the
four tests above), and the idle watcher, the heartbeat and the watcher
read `p.runCtx` exactly as they do. `cancelRun` is released by the
plane's own teardown (after `planeDone`), and `stop()` of the
`AfterFunc` is called there as well, so a closed plane holds nothing
(the `internal/script/pool.go:428` precedent for the idiom).

THE SCOPE IS NARROW (review item 2). The derivation applies to the
plugin plane and the analytics forward loop (R-E3), the two planes whose
default is Background. The jobs registry (`server.go:414` to `:417`,
which also reads `JobsCtx`), the triage consumer (`:507` to `:511`) and
the tracker plane (`:568` to `:572`) KEEP their caller-owned lifetime
when a caller supplies `JobsCtx`, `TriageCtx` or `TrackerCtx`: a
supplied context outlives `Close` for them, as today (four test envs
pass `JobsCtx`). `Close`'s doc comment (`server.go:638` to `:645`:
"Loops started on an explicit Options.*Ctx keep their caller-owned
lifetime") is REWRITTEN by task 2 to say exactly this: the plugin plane
and the analytics loop now also end on `Close`; the jobs, triage and
tracker planes on an explicit context keep the caller's lifetime.
Deriving all of them through one helper at `:414`, `:507` and `:568` is
carried to the owner as a follow-up question (section 6, Q-E5), not
built here.

THE RELOAD GUARD (review items 3, round 2). A config reload racing
`Close` must not start a host after `Close` returned. `rebuildPlugins`
(`routes_plugin.go:462`) takes `rebuildMu` first (`:463`). THE PLACEMENT:
the rebuild re-checks `p.runCtx.Err() != nil || s.baseCtx.Err() != nil`
under `rebuildMu` AFTER the previous generation's reap (`<-rt.done`,
`routes_plugin.go:481`) and BEFORE `ensurePluginTokens` (`:504`), the
first write and spawn (and before the off branch's writes at `:484`
to `:492`); an entry check may be added, never instead. A check only at
the top fails: a reload that passed it before `Close` blocks in
`<-rt.done` (up to 30 s while the old generation stops), `Close` runs
and returns (the old watcher sees `runCtx` done, the drainers stop,
`planeDone` closes), and the reload then resumes into
`ensurePluginTokens` and `startPluginRuntime`: it loads a host, attaches
transforms and spawns processes after `Close` returned, its teardown
rows going to a drainer that has already exited. The check is on both
terms because the `AfterFunc` runs `cancelRun` in its own goroutine, a
moment after `s.stop()`, so `runCtx` alone has a window. The idle watcher
(`:232` to `:239`) takes `rebuildMu` BEFORE it reads `p.runtime`, so
the guard's check and a generation's publish are ordered with the
watcher's decision (an attached runtime is stopped by its own watcher,
none attached means the idle watcher stops the drainers). This cannot
deadlock: a rebuild's `<-rt.done` (the previous generation fully
reaped) never needs `rebuildMu`, and the reviewer traced the idle
watcher, the runtime watcher and a mid-swap rebuild: each reaches
`stopAuditDrainer`, so `planeDone` closes. The `OnReload` hook
(`:243` to `:247`) stays registered (the config manager has no
unregister); the guard makes it inert after `Close`. THE PIN: a test
that boots with plugins off, calls `Close`, calls `onPluginsReload`
directly, then asserts `!p.everRan && p.runtime == nil` (no host loaded,
no process spawned, no generation attached); it fails deterministically
when the guard is removed. The pin cannot tell a top check from the
placement above, so the code review (task 4) checks the placement.

THE DETACH RACE (code review round 2, item 1, folded). The idle watcher's
"idle" can be a DETACH in flight: `detachRuntime` clears `p.runtime`
BEFORE `stopRuntime` runs (the dispatcher drain, `host.Stop` and the
teardown rows it emits, `plugin.stopped` among them), and the generation's
own watcher stops the audit drainer only AFTER all of that. The idle
watcher wakes on the same `runCtx.Done()`, so when it reads the runtime in
that window it finds the plane idle and stops the drainers under the
running teardown: both drainers exit, `planeDone` closes, `Close` returns,
and the rows emitted afterwards stay buffered for good — against the
server-ops delta's "every buffered lifecycle audit row written, … the host
stopped", and against the runtime watcher's own comment. The race
predates this change (the old path, `jobsCancel(); <-
WaitPluginTeardown()`, lost the row 1 of 8 at `3eebee9f`; 4 of 8 on the
lane's tree, the added `rebuildMu` a suggested, unmeasured widening);
this change makes `Close` promise it away, so it is fixed here. THE FIX:
the plane keeps `lastGen`, the newest generation `startPluginRuntime`
published, never cleared (`p.runtime` clears at the detach; `lastGen`
does not). The idle watcher reads it under `p.mu` together with `idle`;
when idle, it waits for `<-last.done` OUTSIDE both locks, then stops the
drainers. It cannot deadlock: `rt.done` closes after that generation's own
`stopAuditDrainer`, whose watcher takes only `p.mu` (inside
`detachRuntime`, released before `stopRuntime`), and the wait holds
neither lock; a generation an earlier reload reaped has its `done` closed
already; a plane that never attached one (`lastGen == nil`) stops the
drainers at once, as before. `Close`'s bounded wait absorbs the teardown's
duration, and a wedged host is the ruled give-up below. THE PIN:
`TestServerCloseWaitsOutADetachInFlight` (`server_close_internal_test.go`),
the record's deterministic shape: a stub generation with an open `done` on
the plane, `rebuildMu` held, `Close` on a goroutine, the lifecycle ended,
the detach simulated (`p.runtime = nil` under `p.mu`), the lock released;
the plane must stay unsettled for 300 ms while the teardown "runs"; then
the teardown's end SETTLES it, well inside Close's bound (a `Close` that
merely returned could have given up at the bound — the first draft of the
pin let the stop-dropped mutant escape that way), as the runtime watcher
runs it and, in a second subtest, by `done` alone: the watcher's own stop
after its wait. Red 3 of 3 on the unfixed tree at the still-open check;
red under the wait-removed mutant (3 of 3, both subtests) and under the
stop-after-the-wait-dropped mutant (the done-alone subtest at the settle
check); green 9 of 9 after (three runs of three). THE REAL-HOST SCRATCH (the
`hello` plugin through `bootPluginEnv`, running, `srv.Close()`, the
`plugin.stopped` rows counted at return and 2 s later): 3 of 8 Closes
returned before the row on the unfixed tree (the record saw 4 of 8; those
Closes 44–108 µs, the rows `0` at return and `0` two seconds later, lost
for good), 0 of 24 after (three runs of 8; every `Close` 1.3–3.3 ms with
the row present at return). The lane's pins plus the law, order and serial
pins under the fix: `^(TestServerClose|TestServerReload|
TestFinishedEnvsLeaveNoPlane|TestEveryTestEnvClosesItsServer|
TestServeEnvOrder)` `ok 113.491s`, 12 PASS, no race.

`Close` then WAITS, bounded, for the plane: after the tus pool's wait,
`select { case <-s.WaitPluginTeardown(): case <-time.After(
pluginCloseWait): log "plugins: plane did not settle at close;
proceeding" }`; the analytics loop's `done` channel (closed when
`forwardLoop` returns, also on its no-provider early return) joins the
same bounded wait. The plugin wait and the analytics wait share one
timer, started when the tus wait ends. The tus drain and the plane's
teardown RUN concurrently (both start from `s.stop()` above), but the
waits are SEQUENTIAL, so the worst case is the sum: `tusCloseWait` 5 s
plus `pluginCloseWait` 10 s, 15 s in all (a healthy `Close` is far
below it: no host means three channel closes). `pluginCloseWait` is a
var, like `tusCloseWait`, so a wedged-close pin can run fast. The
delta states the 15 s.

THE BOUND, ruled (Q-E1, the reviewer's ruling): `pluginCloseWait = 10 s`.
A healthy host stops within `DefaultShutdownGrace` of 3 s
(`plugin/hooks.go:39`, `host.go:643` to `:646`); `stopRuntime`'s 30 s
(`routes_plugin.go:450`) is the wedged-host ceiling, not the target. A
wedged host exceeds the bound, and `Close` logs and proceeds: the host's
deferred reaper (the warning at `:453`, "deferred reaper finishing
teardown") finishes the reap, and what the drainers did not write stays
unwritten at process death, which is today's behavior for EVERY stop.

A nil plane (a server built outside `NewWithOptions`) already reports
an already-settled channel (`WaitPluginTeardown`'s nil branch); `Close`
needs no new guard.

IDEMPOTENCE: `Close` runs under `closeOnce`; the second call returns at
once, as today. A `Close` after the caller cancelled `JobsCtx` finds
`planeDone` closed and returns without waiting.

### R-E3 The analytics forward loop is the third plane

`routes_analytics.go:128`: the same derivation (`JobsCtx` or
Background as the parent, `AfterFunc` on `s.baseCtx`), the same ending
(`p.runCtx.Done()` already ends the loop at `:251`). The loop starts at
`:171` and returns early when no provider is configured (`:246` to
`:248`). `Close` waits for it, inside the one bounded wait of R-E2,
through a `done` channel the loop closes on return. The loop writes
nothing to the database; an event in flight holds a 5 s HTTP deadline of
its own, inside the bound. NOTE (review R-E3; its first sentence,
"nothing releases the `AfterFunc` until `Close` runs", STRUCK by the code
review's round 2 — stale against the code, since `settle` releases it at
the boot refusals, below): the lane may instead parent a nil `JobsCtx` on
`s.baseCtx` directly. (CODE REVIEW ROUND 1, item 1, folded: the lane's
`done` closed only when the loop returned, so a plane that refused at
boot — the unknown provider, the refused describe — never started the
loop, `done` stayed open, and EVERY `Close` paid the whole bound with
the spurious warning; `settle` is now the ONE exit, called at both boot
refusals and deferred by the loop's goroutine, and
`TestServerCloseAnalyticsBootRefusalSettlesAtBoot` reads `done` closed
and `afterStop` false BEFORE `Close`.) It is in the requirement's scope because the
plane must have no named exception, and it is an addition to the source
(Q-E2, ruled: include it): the source's two causes are the evidence;
this one is the same cause found while reading.

### R-E4 The test env law and its one helper (question b)

A test env's cleanup SHALL call the server's `Close` AFTER the test
server closes and BEFORE the database closes. Cleanups run LIFO, so a
helper can state the law once:

```go
// serveEnv serves srv over httptest and registers the one lawful
// cleanup order: stop the listener, settle the server's planes, then
// (the caller's earlier-registered cleanup) close the database.
func serveEnv(t testing.TB, srv *server.Server) *httptest.Server {
    t.Helper()
    t.Cleanup(srv.Close)           // registered first: runs second
    ts := httptest.NewServer(srv.Handler())
    t.Cleanup(ts.Close)            // registered last: runs first
    return ts
}
```

The exact name and signature are the lane's to settle against the
sites (the internal-package sites use `NewWithOptions` unqualified, so
the helper may need two small forms, or one taking `http.Handler` and
`func()`); the contract is the ORDER: listener, server, then the
database, and an env that has its own database cleanup registers it
BEFORE calling the helper. THE ORDER IS THE HELPER'S CONTRACT (review
item 8): the static law checks that a `Close` is present, not the order
(a `defer srv.Close()` beside `t.Cleanup(ts.Close)` would close the
server before the listener and still pass), so the order at every
adopted site is checked by the code review (task 4), and the helper's
own Go test pins it once. The helper owns `newAuthEnv`, the inline
`httptest.NewServer(srv.Handler())` sites and the second-server
sites (`srv2`, the "fresh process" simulations of the remote-import
tests: a second server over the SAME database is a second plane).

Sites whose cleanup already calls `Close` (`newEnv`, `bootSweepEnv`,
the detectors' `stopDetServer`) keep their shape: the law is satisfied
by them, and a rewrite for taste is out of scope; the one site that is
NOT a matter of taste, `newJSDetectorEnv` (`it_detectors_test.go`),
whose `srv.Close` ran BEFORE its listener against the delta's "AFTER
the test listener closes", ADOPTS the helper (the code review's round
1 found it; the master ruled the delta's order wins): its database
cleanup registered first, then `serveEnv`, then its `cancel`, so its
run order is cancel, listener, server, database. The envs that
cancel `JobsCtx` without a `Close` (`it_plugins_test.go:196`,
`it_notify_test.go:282`, `it_storage_ops_test.go:50`; the detectors'
`stopDetServer` already closes) keep their cancel and wait, and
ADD `Close` after the wait (the tus pool and the baseCtx loops were
never ended there).

THE LAW'S PIN (static, in the manner of the design system's L-laws,
`web/tests/designSystemLaw.spec.ts`): one Go test in `internal/server`
parses the package's `*_test.go` files with `go/parser` and fails when
a function constructs a server and does not close it. THE CONSTRUCTORS
(review item 4): `NewWithOptions` and every function of the package's
non-test files that returns a `*Server` through it, transitively (`New`,
`server.go:224-225`, which calls `NewWithOptions`, `:230`;
`NewWithVersions`, `versioning.go:46-48`, which calls `New`), so the set
is `New`, `NewWithOptions` and `NewWithVersions` and it starts every
plane (the sites of the last are
`it_auth_test.go:352` and `it_version_test.go:87`, both unclosed),
qualified (`server.`) or not; task 3 derives the set from the source,
never from this list, so a new constructor is caught. THE LAW ACCEPTS,
for a construction assigned to a variable `v`, exactly two things:

- (a) in the function that constructs it, a `t.Cleanup` or `defer`
  that calls `v.Close` (directly, as the method value `t.Cleanup(v.Close)`,
  which is the helper's own shape in R-E4 above, or inside a cleanup
  closure);
- (b) `v` handed to a helper, the shared one included, whose OWN body
  the law checks closes its parameter by rule (a) (`stopDetServer`).

Returning `v` to the caller does NOT count, and there is NO third rule
(round 2: a method on the env that closes the variable is NOT accepted;
it would pass `bootTokenEnv` although its `e2`,
`it_tracker_token_host_internal_test.go:226`, is never closed and its
`e1` only on the success path, `:220`). The eight helpers that construct
a server and return it (`bootNotifyEnv`, `newObsEnv`, `bootPluginEnv`,
`newProjectCreateEnv`, `newSnapEnv`, `bootRoleServer`, `bootTokenEnv`,
`bootDetPluginEnvTuned`) must satisfy rule (a) or (b) in their own body;
today only `bootDetPluginEnvTuned` does (through `stopDetServer`,
`it_plugin_detectors_test.go:253`); task 3 adds the `Close` to the other
seven (`bootPluginEnv` `:198-202`, `bootNotifyEnv` `:284-288`,
`newObsEnv`, `newProjectCreateEnv` and `newSnapEnv` close `ts`, or `ts`
and the database; `bootRoleServer` registers only `cancel`;
`bootTokenEnv` registers nothing, so it registers `t.Cleanup(srv.Close)`
in its own body, safe beside its `close()` because `Close` is
idempotent). A construction that
is not assigned to a variable, or that the AST cannot classify, FAILS
CLOSED. There is NO "allowed set" of helper names: a helper counts
only if the law reads its body. The ratchet list is EMPTY and stays
empty. With these rules the law is feasible on all 42 constructions,
and it ignores the stubs by construction (it keys on constructors, not
on `httptest`).

### R-E5 The oracle (question c): a count, a pin, a mutant

THE COUNT. The planes' goroutines by stack frame, in a goroutine dump:

- plugin plane: `server.(*Server).initPlugins.func` (the audit drainer
  and the idle watcher), `server.(*pluginPlane).runGenerationDrainer(`,
  and the `planeDone` closer; with a runtime attached,
  `server.(*Server).startPluginRuntime.func` (watcher);
- tus pool: the consumer frames of `tus.go:580` to `:600` (generic
  functions print as `poolConsume[...]`, so a frame string with a bare
  `server.poolConsume(` can never match; the exact frames are read by
  task 1 from a real dump, never from this list).

A server's plane costs a known number N of these frames; K live envs
cost K*N; zero finished.

THE PIN. A serial test (no `t.Parallel`: while it runs no parallel
test of the binary is running, the existing harness's own premise,
`it_plugin_detectors_test.go:322`) that:

1. reads the frame count B (the baseline: earlier tests may have left
   planes, and an earlier test's teardown can still be finishing; the
   pin compares, never asserts zero);
2. boots E (3) servers through the shared helper, with and without a
   `JobsCtx`, one with a plugin runtime attached when the harness can
   afford it (the detectors' env), and finishes them by running their
   cleanups (subtests, so `t.Cleanup` fires at each subtest's end);
3. polls the dump in ITS OWN bounded loop (as `stopDetServer` does,
   `it_plugin_detectors_test.go:296` to `:303`; `pollFor`, `:365`, fails
   without printing stacks, so it is NOT used) until the count is AT
   MOST B, and on the bound failing prints `serverLoopStacks()` naming
   each surviving stack.

Its law (review item 6): the count after finishing is AT MOST the
baseline, never equal to it: a `Close` that gave up waiting or an
`AfterFunc` goroutine from an earlier test can still be finishing when
B is read, so the count may legitimately DROP below B on a loaded box;
"equals B" would flake. It is the "stopDetServer" loop-count check
(`:297`, the same at-most rule; `:299` prints the stacks), widened to the planes
(`serverLoopFrames` today lists the tracker, triage and live loops; the
pin adds the plugin plane's and the tus pool's, and the existing check
inherits them).

THE TEARDOWN-ROWS PIN (review item 7, the second pin, defined): an
internal test (zone T's file for the wait, in package `server`) that
builds a server, slows the plane's `p.book` (`routes_plugin.go:170`, the
field `initPlugins` sets to `s.bookDetectorDescribe`; read at call time,
`:1548`, `:1559`), sends a few describes (for example 3 at about 200 ms
each, staying under `pluginCloseWait`), calls `Close`, and reads the
bookings IMMEDIATELY after `Close` returns, with NO polling: every
buffered describe is booked (`drainBuffered`, `:1487-1496`, books them
only after the stop). Only the slowed `p.book` is deterministic: the
audit drainer reads `p.auditCh` continuously and writes synchronously
(`:183-186`) with nothing a test can slow, so buffering audit rows is
green or flaky under the remove-the-wait mutant, never reliably red, and
is NOT the pin. It is the pin of "`Close` does not return before the
plane settled".

THE MUTANTS (law L4: a gate is proven red under a named mutant), each
caught by the pin that can see it:

- remove the `AfterFunc` line of R-E2: the TEARDOWN-ROWS pin fails (the
  plane never settles; `Close` gives up at the var-shortened bound with
  the describes unbooked), and the SERIAL pin once it exists (task 3),
  naming the plugin frames (the plane never ends);
- remove `Close`'s wait: the serial pin does NOT fail (the `AfterFunc`
  still settles the plane and the pin polls); the TEARDOWN-ROWS pin
  fails, reliably, because it reads at `Close`'s return without
  polling;
- remove the `t.Cleanup(srv.Close)` from the helper: the serial pin and
  the static law both fail;
- remove the reload guard of R-E2: the reload-after-`Close` pin fails.

THE SHARD READING. After the change lands, the master re-reads a
server shard's 40 m cut-dump with `$HOME/.tmp-ci/dumpread.py`: the
plugin-plane and tus-pool goroutines are at most the running tests'
count times N (at the cut, seven tests running: at most seven planes),
against 38 and 20 before. The shard reading is the master's evidence,
recorded in task 5's DONE note; it is never the gate.

### R-E6 Cost law: no CPU, no memory claim

The source's cost line stands: the leak is idle goroutines, no CPU;
each holds its env. This change claims the goroutine count and the
envs' release, not a memory or a wall-time gain; the parallel phase's
RSS is not read here (the source: "the memory is the parallel phase's
to show").

## 3. The zones (one owner per file while this change is in flight)

- Zone S, the server's lifecycle: `internal/server/routes_plugin.go`,
  `internal/server/routes_analytics.go`, `internal/server/server.go`
  (`Close`, its doc comment, `pluginCloseWait`, the analytics `done`
  wait, the reload guard and the idle watcher's `rebuildMu`), and the
  pins of the wait and the guard if they live in a `_test` file of the
  same names' package. One owner at a time.
- Zone T, the test side: `internal/server/*_test.go` the inventory
  names, one new helper file (`internal/server/env_serve_test.go` or the
  lane's name) and the law's test file. The lane edits only the sites
  task 1 lists.
- Zone D, the docs: one sentence in
  `docs-site/docs/developers/test-strategy.md` and/or `DEVELOPMENT.md`
  only if they name the env helpers (task 3 reads first).

Zones S and T are disjoint files; the wait's pin (a `_test` file) is
zone T's, by the rule that a zone is a file. THE ORDER: S first (the
helper's contract needs `Close` to settle the plane for the pin to be
green), T second; the master lands each by strict pathspec.

## 4. What stays out, and why

- The memory and the wall time (R-E6).
- The server battery's shape (`SERVER_SHARDS`, the shard cut): another
  change; this one only removes its idle goroutines.
- `internal/live`, `internal/triage`, `internal/tracker`: their planes
  already end on `baseCtx`; no edit.
- Stub servers (the 25 `httptest.NewServer` upstream doubles): they
  hold no plane; their `ts.Close` is theirs, untouched.
- `internal/commands/full/serve.go` (the stop path without `Close`) and
  `internal/offline/offline.go:382` (a server never closed): outside
  scope, listed in 1.3; the first is the owner's BLOCKED question
  (Q-E4), the second a known site.
- The jobs, triage and tracker planes on a caller-supplied context
  (Q-E5, a follow-up question).
- Other packages' test envs: `cmd/testorama-srv`'s are read once by task
  1 (a grep) and listed if they construct a `server.Server`; the change
  edits only `internal/server` unless task 1's DONE note shows another
  site, which then comes back as a question, never an edit.

## 5. Risks and trade-offs

- Worst case `Close` is now 15 s when both the tus pool and a wedged
  plugin host are wedged (5 s + 10 s, sequential waits; R-E2). Bounded
  and logged. One change at `cmd/testorama-srv`'s graceful stop:
  `Close` now also ends the analytics forward loop and the hostless
  plugin plane and waits for them (bounded); an in-flight event can
  hold it up to 5 s (`routes_analytics.go:134`). The full server never
  calls `Close` today (Q-E4).
- A test that calls `Close` and then keeps using the plane (a pin of
  the idempotent `Close`, `it_test.go:152`) sees the plane stopped.
  Task 2's oracle runs the plugin, notify, detectors and `Close` pins
  green to prove none depends on a live plane after `Close`.
- `AfterFunc` on `baseCtx` runs `cancelRun` in its own goroutine at
  `Close`: the teardown starts a moment after `s.stop()` returns, which
  the bounded wait absorbs.
- A plane started by a reload racing `Close` IS a window (review item
  3): `rebuildPlugins` never checks the lifecycle context today, and
  the `OnReload` hook is never unregistered, so a reload after `Close`
  could load and start a new host against a database being closed. The
  guard under `rebuildMu` (R-E2) closes it, and a pin holds it.

## 6. Questions: the ruled ones and the owner's

RULED by the opus review (round 1), none gating:

- Q-E1: `pluginCloseWait` is 10 s (R-E2); the delta states the 15 s
  worst case (5 + 10).
- Q-E2: the analytics forward loop joins the change (R-E3), with the
  `AfterFunc` note.
- Q-E3: the static law lives in a Go test beside the helper, inside
  `just check`; no separate `just` line.

THE OWNER'S, carried and not built here:

- Q-E4 (BLOCKED; the master's question, from the review's item 1,
  `_work/briefs/spec-review-env-planes-opus.round1.md:22`, where the
  review wrote: "(a) add `srv.Close()` to `full/serve.go` after
  `Shutdown`, as a new zone and task (a production behaviour change, so
  it needs the owner's word); or (b) carry it to the owner as BLOCKED
  and drop the production claim"): should the full server's stop path,
  `internal/commands/full/serve.go:311-317`, call `srv.Close()` after
  `httpSrv.Shutdown` so the plugin plane tears down on graceful stop? A
  production behaviour change. (The one binary that runs
  plugins never calls `Close` today; `internal/offline/offline.go:382`
  is a second site that never closes its server, outside scope.)
- Q-E5 (follow-up, not BLOCKED): should the jobs registry, the triage
  consumer and the tracker plane derive their context through the same
  one helper (`server.go:414`, `:507`, `:568`), so a caller-supplied
  `JobsCtx`, `TriageCtx` or `TrackerCtx` also ends on `Close`? This
  change leaves them on the caller's lifetime.
