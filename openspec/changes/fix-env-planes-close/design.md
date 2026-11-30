# Design: Close settles every plane; every env closes its server

Source: `openspec/FOLLOWUPS.md`, the section "Finished test envs keep
their planes alive for the shard's life ..." (2026-11-30), carried
verbatim in `proposal.md`. This is a SPEC DRAFTED ON THE SONNET
FALLBACK while the implementation model is rate-limited until 17:30;
the opus spec review of record follows before any implementation
(tasks 0). Every line reference is at the head of the worktree
(`77e51187`) and is re-read by task 1.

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
  ends them): the PLUGIN plane (`routes_plugin.go:156` to `:159`,
  `runCtx := s.opt.JobsCtx; if nil, Background`) and the ANALYTICS
  forward loop (`routes_analytics.go:128` to `:131`; its goroutine ends
  on `p.runCtx.Done()`, `:251`, and only runs when a provider is
  configured, `:246`). The analytics loop is not in the source; it is
  the same asymmetry, found by the reading the source asked for, and
  it is carried as a ruling (section 3, R-E3), never silently.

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

- Production: `cmd/testorama-srv/serve.go:248` calls `srv.Close()`
  after `httpSrv.Shutdown` (10 s) on a graceful stop, and `:169`
  `defer d.Close()` closes the database after it. Nothing in
  production cancels a `JobsCtx` (it is unset).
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
- The count at the head, by a file-level grep (task 1 turns it into
  the exact list): 71 `httptest.NewServer(` sites, 46 of them serving
  a server's `Handler()` and 25 serving a stub (an upstream double: no
  server of ours, no plane); 40 server constructions in the test
  files, 12 whose variable shows a `Close` in the same file and 28
  with none seen (a heuristic that over-reads a file whose `Close`
  belongs to a sibling variable; the list is an upper bound on the
  class, never its count).

## 2. THE RULINGS

### R-E1 The plane's teardown belongs on Server.Close, in production too

Question (a): the plane's teardown on `Server.Close` in production, or
only under a lifecycle context the test helpers cancel?

RULED: on `Server.Close`, for every server. The reasons, in order:

1. The reason `WaitPluginTeardown` exists is a production reason that
   was written down as a test one: "teardown audit rows written
   before the server closes" and "the drainers' bounded writes
   ... never race the DB close" (`routes_plugin.go:178` to `:179`, `:292` to `:298`).
   Production's graceful stop runs `Close` and THEN closes the
   database (`serve.go:248`, `:169`): the plane's buffered audit rows
   and its pending detector-describe bookings race that close exactly
   as the test envs' did. A test-only lifecycle context would keep the
   defect where the data is.
2. The plane's own sibling planes (jobs, triage, tracker, live, tus)
   all end on `Close`; the plugin plane's comment "production never
   cancels" described a `Close` that did not exist in its present
   shape (the archived `add-plugin-system` design says "the same
   test-lifecycle role TriageCtx plays", and TriageCtx's default
   became `baseCtx`).
3. The cost is bounded and visible: the stop is the plane's existing
   teardown (`detachRuntime`, `stopRuntime`: dispatcher drain, host
   stop, `30 s` `context.WithTimeout` inside `stopRuntime`,
   `routes_plugin.go:450`), reused unchanged; only its trigger is new.

The alternative (a test-only `JobsCtx` that the env helpers cancel)
is REJECTED: it leaves the 28 inline sites to a second discipline
(cancel a context and wait on a channel) beside the first (`Close`),
keeps production's race, and a helper that forgets either leaks the
plane again.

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

`Close` then WAITS, bounded, for the plane: after the tus pool's wait,
`select { case <-s.WaitPluginTeardown(): case <-time.After(
pluginCloseWait): log "plugins: plane did not settle at close;
proceeding" }`. The wait comes AFTER the cancel and runs concurrently
with the tus drain (both were started by `s.stop()` above), so the two
bounds do not add up when both planes are healthy. `pluginCloseWait`
is a var, like `tusCloseWait`, so a wedged-close pin can run fast.

THE BOUND, proposed: `pluginCloseWait = 10 s`. `serve.go` already runs
`Shutdown` under 10 s; a healthy plane settles in well under a second
(no host: three channel closes; with a host: the host's graceful stop,
a short grace, then the kill the plane's `stopRuntime` ladder already
does). A wedged host exceeds it, and `Close` logs and proceeds: the
host's deferred reaper (the warning at `:453`, "deferred reaper
finishing teardown") finishes the reap, and what the drainers did not
write stays unwritten at process death, which is today's behavior for
EVERY stop. OPEN QUESTION Q-E1 (not gating).

A nil plane (a server built outside `NewWithOptions`) already reports
an already-settled channel (`WaitPluginTeardown`'s nil branch); `Close`
needs no new guard.

IDEMPOTENCE: `Close` runs under `closeOnce`; the second call returns at
once, as today. A `Close` after the caller cancelled `JobsCtx` finds
`planeDone` closed and returns without waiting.

### R-E3 The analytics forward loop is the third plane

`routes_analytics.go:128`: the same derivation, the same ending
(`p.runCtx.Done()` already ends the loop). No wait is needed in
`Close` (the loop writes nothing to the database; an event in flight
holds a 5 s HTTP deadline of its own). It is in the requirement's scope
because "every plane it started" must have no named exception, and it
is carried to the owner as an addition to the source (Q-E2, not
gating): the source's two causes are the evidence; this one is the
same cause found while reading.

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
BEFORE calling the helper. The helper owns `newAuthEnv`, the inline
`httptest.NewServer(srv.Handler())` sites and the second-server
sites (`srv2`, the "fresh process" simulations of the remote-import
tests: a second server over the SAME database is a second plane).

Sites whose cleanup already calls `Close` (`newEnv`, `bootSweepEnv`,
the detectors' `stopDetServer`) keep their shape: the law is satisfied
by them, and a rewrite for taste is out of scope. The four envs that
cancel `JobsCtx` and wait (`it_plugins_test.go:196`, `it_notify_test.go
:282`) keep their cancel and wait, and ADD `Close` after the wait (the
tus pool and the baseCtx loops were never ended there).

THE LAW'S PIN (static, in the manner of the design system's L-laws,
`web/tests/designSystemLaw.spec.ts`): one Go test in `internal/server`
parses the package's `*_test.go` files with `go/parser` and fails when
a function constructs a server (`server.New`, `server.NewWithOptions`,
`NewWithOptions`) whose variable is not given a `Close` (`t.Cleanup(
v.Close)`, a cleanup closure or `defer` calling `v.Close()`, or a named
helper from the allowed set) in the same function. Its ratchet list is
EMPTY and stays empty. Where the AST test cannot decide, it fails
closed, never open.

### R-E5 The oracle (question c): a count, a pin, a mutant

THE COUNT. The planes' goroutines by stack frame, in a goroutine dump:

- plugin plane: `server.(*Server).initPlugins.func` (the audit drainer
  and the idle watcher), `server.(*pluginPlane).runGenerationDrainer(`,
  and the `planeDone` closer; with a runtime attached,
  `server.(*Server).startPluginRuntime.func` (watcher);
- tus pool: `server.(*tusPlane).consume(` and `server.poolConsume(`
  (the exact frames are read by task 1 from a dump, never from this
  list).

A server's plane costs a known number N of these frames; K live envs
cost K*N; zero finished.

THE PIN. A serial test (no `t.Parallel`: while it runs no parallel
test of the binary is running, the existing harness's own premise,
`it_plugin_detectors_test.go:322`) that:

1. reads the frame count B (the baseline: earlier tests may have left
   planes; the pin compares, never asserts zero);
2. boots E (3) servers through the shared helper, with and without a
   `JobsCtx`, one with a plugin runtime attached when the harness can
   afford it (the detectors' env), and finishes them by running their
   cleanups (subtests, so `t.Cleanup` fires at each subtest's end);
3. polls the dump under the harness's bounded wait (`pollFor`) until
   the count returns to B, and fails naming each surviving stack.

Its law: the count after finishing equals the baseline. It is the
"stopDetServer" loop-count check, widened to the planes (`serverLoopFrames`
today lists the tracker, triage and live loops; the pin adds the plugin
plane's and the tus pool's, and the existing check inherits them).

THE MUTANT (law L4: a gate is proven red under a named mutant): remove
the `AfterFunc` line of R-E2 (or `Close`'s wait): the pin fails and
names the plugin frames; remove the `t.Cleanup(srv.Close)` from the
helper: the pin and the static law both fail.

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
  (`Close`, `pluginCloseWait`), and the pin of the wait if it lives in
  a `_test` file of the same names' package. One owner at a time.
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
- Other packages' test envs: `cmd/testorama-srv`'s are read once by task
  1 (a grep) and listed if they construct a `server.Server`; the change
  edits only `internal/server` unless task 1's DONE note shows another
  site, which then comes back as a question, never an edit.

## 5. Risks and trade-offs

- A graceful stop in production waits up to `pluginCloseWait` more
  when a plugin host is wedged. Bounded, logged, and the wait is
  concurrent with the tus drain; the previous behavior (no wait) lost
  the teardown rows.
- A test that calls `Close` and then keeps using the plane (a pin of
  the idempotent `Close`, `it_test.go:152`) sees the plane stopped.
  Task 2's oracle runs the plugin, notify, detectors and `Close` pins
  green to prove none depends on a live plane after `Close`.
- `AfterFunc` on `baseCtx` runs `cancelRun` in its own goroutine at
  `Close`: the teardown starts a moment after `s.stop()` returns, which
  the bounded wait absorbs.
- A plane started by a reload racing `Close`: already the shape of the
  `JobsCtx` cancel the plane handles (the comment at `:226` to
  `:231`); no new window.

## 6. Open questions for the owner

- Q-E1 (not gating): `pluginCloseWait` at 10 s (R-E2). The owner may
  prefer the stop ladder's 30 s (`stopRuntime`) or a shorter number.
- Q-E2 (not gating): the analytics forward loop joins the change
  (R-E3), an addition to the source's two causes.
- Q-E3 (not gating): the static law's name and place (a Go test beside
  the helper, the proposed shape) against a `just` gate line.
