# Design: The full server closes its server on every stop path; one helper derives every plane's lifecycle

Source: the owner's rulings 2 and 5 of 2026-12-02 (`openspec/FOLLOWUPS.md`,
`## THE OWNER'S RULINGS OF 2026-12-02 (09:10)`, carried verbatim in
`proposal.md`), answering fix-env-planes-close's Q-E4 ("Spec and
apply") and Q-E5 ("Do all this"). ROUND 1 of the opus spec review of
record (FIX-FIRST, nine items) is folded here. Every line reference is
at the head of the worktree (`96080b22`; the server files are as
fix-env-planes-close left them at `d5f6fee2`) and is re-read by task 1.
THE ONE DRIFT since that head, read while folding: fix-lint-context's
listener contexts (`6ec8df71`) added four lines to `serve.go` after
`:252`, so every `serve.go` reference from `:253` on sits four lines
lower at `b95b2657` (`:262` is `:266`, `:281` is `:285`, `:309` is
`:313`, `:317` is `:321`, `:325` is `:329`); the text keeps the
`96080b22` numbers, and task 1's re-read records the head's.

## 1. Context: what exists, verified in the tree

### 1.1 The full server's exit paths

`Serve` (`internal/commands/full/serve.go:38`) builds the server at
`:166` to `:169` (`server.NewWithOptions(eff, d, st, svc,checker,
server.Options{Manager: mgr, IPRatePerMin: ipRate})`, the ONLY
construction in the tree that passes a `Manager`, so the only plane
that can carry a plugin host). The defers registered BEFORE the
construction, in registration order: `stop()` (`:78`, the signal
context's), `d.Close()` (`:92`). The defers registered AFTER it, in
registration order: the OTel shutdown when enabled (`:176`),
`mgr.Stop()` (`:230`). LIFO at return today: `mgr.Stop`, OTel,
`d.Close`, `stop`. The server's planes are alive through all of it,
and the database closes under them.

The exit paths after `:166`:

| line | path | the HTTP server served? |
|---|---|---|
| `:177` | OTel init error, `return oerr` | no |
| `:214` | reconcile-interval parse error, `return err` | no |
| `:238` | worker-only role: `<-ctx.Done()`, `return nil` | no (the role has no listener) |
| `:262` | listener bind / TLS cert error, `return lerr` | no |
| `:281` | redirect listener bind error (TLS, `tls.redirect_http` on), `return fmt.Errorf(...)` | no (the main listener is bound, never served) |
| `:309` | `httpSrv.Serve` returned a non-`ErrServerClosed` error | yes, until the error |
| `:317` | the graceful stop: `return httpSrv.Shutdown(shutdownCtx)` | yes |

Only `:317` is "the stop path" the owner's words name; `:238` is the
worker-only role's stop (the same binary under `TESTORAMA_ROLES=worker`,
the role whose whole purpose is the jobs registry); `:309` is a stop the
operator did not ask for; the rest are boot failures after the server
exists. The redirect-listener return at `:281` was missing from the
table's first draft (review of record, item 9): the server exists on it
too, and the deferred call covers it anyway. A server built and not
closed on any of them keeps its planes
running against the database the deferred `d.Close()` is about to close:
the ledger's reading of the 40 m cut-dumps ("the job loops stop at Close
(their "job loop stopping: database is closed" lines match the live
envs)") is this shape in the test battery.

`cmd/testorama-srv/serve.go:241` to `:248` is the precedent: Shutdown
(`:241`), error returned if it fails, then `srv.Close()` (`:248`) with
its comment naming what Close stops; the database closes by `defer
d.Close()` (`:169`) after it.

### 1.2 Server.Close as fix-env-planes-close left it

`server.go:672` to `:721`: under `closeOnce`, `s.stop()` (cancels
`baseCtx`), `s.tri.Close()` (the JS detector CPU pool), the tus pool's
bounded wait (`tusCloseWait`, 5 s, `:695`), then ONE `pluginCloseWait`
deadline (10 s, `:649`) read as the remaining time by the plugin
plane's `WaitPluginTeardown` (`:712`) and the analytics loop's `done`
(`:716`). The plugin plane (`routes_plugin.go:184` to `:185`) and the
analytics plane (`routes_analytics.go:147` to `:148`) derive their
lifecycle: `WithCancel(parent)` where `parent` is the caller's `JobsCtx`
or Background, plus `context.AfterFunc(s.baseCtx, cancelRun)`. The
reload guard (`routes_plugin.go:577` to `:597`, `lifecycleEnded` at
`:769`) makes a reload after Close start nothing. The releases
(`afterStop()`, `cancelRun()`) run when the plane settles
(`routes_plugin.go:249` to `:250`, `routes_analytics.go:206` to
`:210`): a settled plane holds nothing.

The planes that default to `baseCtx` but take a caller's context
UNCHANGED: the jobs registry (`server.go:414` to `:417`; the same
context parents the remote-imports plane at `:437` and the five
`register*` lanes at `:421` to `:434`), the triage consumer
(`:508` to `:511`), the tracker plane (`:569` to `:572`). Their loops
end at their next select on the context (`ops/jobs.go:220` `Start`,
one goroutine per job; `triage/consumer.go:60` `Start`, two loops;
`tracker/plane.go:194` `Start`, two loops); none exposes a `done`
channel, and Close does not wait for them today in their
default-context case. The live tailer (`server.go:332`, `s.lv.Start`)
takes `baseCtx` only: no caller context, nothing to derive.

`Close`'s doc comment (`server.go:662` to `:665`) and the fix-env-planes-
close delta say the three keep "their caller-owned lifetime, which
Close does not end". `it_storage_ops_test.go:50` to `:51` says the same
("Close keeps a caller's context alive").

### 1.3 The test envs that supply a context

| site | contexts | its cleanup order today |
|---|---|---|
| `it_plugins_test.go:196` to `:204` | `JobsCtx` | `jobsCancel`, `<-WaitPluginTeardown`, `ts.Close`, `srv.Close` |
| `it_notify_test.go:282` to `:288` | `JobsCtx` | the same four |
| `it_plugin_detectors_test.go:242`, `stopDetServer` `:280` to `:303` | `JobsCtx` | `jobsCancel`, the plane's wait, `ts.Close`, `srv.Close`, the loops-gone check, `d.Close` |
| `it_storage_ops_test.go:49` to `:55` | `JobsCtx` | `cancel()`, `srv.Close` (the DB's cleanup registered first) |
| `it_tracker_test.go:150` to `:162` | `TriageCtx`, `TrackerCtx` | `cancel` (registered last: runs first), `ts.Close`, `srv.Close` via `serveEnv`, `d.Close` |
| `it_detectors_test.go:192` to `:201` | `TriageCtx` | the same shape through `serveEnv` |
| `it_triage_test.go:92` to `:104` | `TriageCtx` | the same |
| `it_triage_test.go:988` to `:996` | `TriageCtx` | `serveEnv`, then the test's own `cancel` |
| `env_planes_serial_test.go:55` to `:57`, `:108` | `JobsCtx` | `ts.Close`, `srv.Close`, `d.Close`, then `cancel` (registered before the env: runs after `Close`) |

The first eight cancel the caller's context BEFORE `Close` runs (LIFO),
so when Close also ends the derived context nothing changes for them:
the cancel is idempotent and the loops are already stopping. The NINTH
CANCELS AFTER `Close` (review of record, item 6: the fifth `JobsCtx`
site, missing from the first draft's table): its `t.Cleanup(cancel)`
is registered before the env (`:56`), so it runs after the env's own
cleanups, the server's `Close` and the database's. That is harmless
under the new law (the derived context is already done when the cancel
arrives, and the cancel is idempotent), but "every one cancels BEFORE
Close" was false as the first draft said it. The comments
that state the old law (`it_storage_ops_test.go:50` to `:51`, the
"stop loops before pools close" comments at `it_tracker_test.go:160`,
`it_detectors_test.go:200`, `it_triage_test.go:102`) stay TRUE (cancel
first is still the lawful order) except the one that says Close KEEPS
the context alive, which is rewritten.

### 1.4 The offline listener

`internal/offline/offline.go:376` to `:392` (`Scratch.Listen`) builds a
server with `server.New` (`:382`) over the scratch database with
`config.Defaults()` (roles all, no Manager: a hostless plugin plane,
the jobs registry, the live tailer, the triage consumer, the tracker
plane and the tus pool all running), serves it on `127.0.0.1:0`, and
returns a `Listener` (`:368` to `:372`: `Base`, the `http.Server`, the
listener) that does NOT carry the Testorama server. `Listener.Close`
(`:394` to `:405`) shuts the `http.Server` down (5 s) and closes the
socket. The two callers register `guard.onCleanup(func() { _ =
ln.Close() }) // LIFO: closes before scratch` (`internal/commands/full/
report.go:114`, `tui_offline.go:69`), and `Scratch.Close` (`:348` to
`:360`) closes the database (`:354`) and removes the directory. So the
stop path HAS a place for the server's Close, ordered before the
database by the callers' own LIFO: after the `http.Server`'s Shutdown
and before the socket closes, inside `Listener.Close`.

## 2. THE RULINGS

### R-F1 The full server closes its server on EVERY exit path after the construction, by one deferred call

The law is every exit path, not the graceful stop alone: the worker-only
role's stop (`:238`) is the one where the jobs registry matters most,
and a branch-by-branch discipline is what the next early return
forgets. THE MECHANISM: one line registered right after the
construction,

```go
srv := server.NewWithOptions(eff, d, st, svc, checker, server.Options{...})
defer closeServer(srv) // fix-env-planes-close's Close, on every exit path: the planes settle before d.Close
```

with `closeServer` a package var defaulting to `func(s *server.Server)
{ s.Close() }` (the `migrateDB` precedent at `:325`: a var so the pin
can observe it). THE ORDER AT RETURN, by LIFO over the registration
order `stop` (`:78`), `d.Close` (`:92`), `closeServer` (at the
construction), the OTel shutdown (`:176`), `mgr.Stop` (`:230`):
`mgr.Stop`, OTel, `closeServer`, `d.Close`, `stop`. The two defers
registered after the construction therefore run BEFORE the server's
Close; both are read and both are fine, and the invariant that
matters holds: Close runs before the database closes.

- The config manager's watcher stops before Close (`mgr.Stop` closes
  its stop channel, `internal/config/manager.go:480`, and waits for
  nothing): no NEW reload can arrive during Close, and one already in
  flight is made inert by the reload guard (`routes_plugin.go:577` to
  `:597`, `lifecycleEnded` at `:769`: the lifecycle is re-checked under
  `rebuildMu` after the reap and before anything is written), as the
  env planes' change pinned (`TestServerReloadAfterCloseStartsNothing`,
  `TestServerReloadParkedInTheReapStartsNothingAfterClose`). Moving
  the defer below `mgr.Stop`'s registration would put Close first but
  leave `:177` and `:214` unclosed: the server exists on both.
- OTel shuts down before Close. Nothing Close does emits a span: no
  `otel` import in `routes_plugin.go`, `tus.go`, `server.go`,
  `ops/jobs.go`, `triage/consumer.go` or `tracker/plane.go` (grep at
  the head: zero files); Close's output is slog lines. The OTel
  shutdown's flush therefore loses nothing from running first, and
  the alternative (register the defer after the OTel block and add an
  explicit Close to the OTel error return at `:177`) buys a span-free
  ordering at the price of a second discipline. OTel's flush also
  runs before Close in TIME. Unbounded, it waits out the exporters'
  own timeouts (measured +10.0 s with an unreachable collector, the
  code review of record's item 1), so the deferred shutdown takes its
  own bound, `otelShutdownWait` (2 s). Worst case 10 s + 2 s + 15 s =
  27 s. The alternative of registering the defer after the OTel block
  would need the per-branch Close at `:178` that R-F1 rules out.
- On the graceful path `return httpSrv.Shutdown(shutdownCtx)` (`:317`)
  evaluates the Shutdown (its own 10 s budget, `:312`) and THEN runs
  the defers: Close runs after the Shutdown, as the owner's words say,
  and before the database closes. The serve-error path (`:309`)
  returns the error through the same defers.

THE WORST CASE of a stop: the Shutdown's 10 s plus the telemetry
flush's 2 s (when OTel is on, `otelShutdownWait`) plus Close's 15 s
(`tusCloseWait` 5 s + `pluginCloseWait` 10 s, the fix-env-planes-close
bounds, logged and bounded), 27 s; a healthy stop is the Shutdown of
idle connections plus three channel closes (milliseconds; the
real-host scratch of the env planes' review read every Close at 1.3 to
3.3 ms with a host). systemd's default `TimeoutStopSec` (90 s) and
Kubernetes' default `terminationGracePeriodSeconds` (30 s) hold the
worst case; the deployment docs name the bound (task 4 reads first).

THE REJECTED ALTERNATIVE: an explicit `srv.Close()` in the
`ctx.Done()` branch (`:311` to `:317`) and in the worker-only branch
(`:237` to `:238`), as the brief's words literally say. Rejected because
it leaves `:177`, `:214`, `:262`, `:281` and `:309` unclosed (the server exists
on each) and because two explicit calls are the discipline the next
branch forgets; the defer is total by construction and the pins below
tell the two shapes apart (PIN A is red under the branch-only shape).

### R-F2 The offline listener closes the server it built

`Listener` gains the Testorama server (`srv *server.Server`, the
`http.Server` field renamed `hs` or kept, the lane's choice), and
`Listener.Close` calls the server's `Close` AFTER the `http.Server`'s
Shutdown and BEFORE the socket closes:

```go
err := l.srv.Shutdown(ctx)             // the http.Server: idle connections
...
l.server.Close()                        // the Testorama server: the planes settle (bounded, 15 s worst case)
if cerr := l.ln.Close(); cerr != nil && !errors.Is(cerr, net.ErrClosed) && err == nil { err = cerr } // a listener the Shutdown already closed is the idempotent case (net.ErrClosed filtered; code review of record, round 1)
```

The callers' LIFO already orders `ln.Close()` before `scratch.Close()`
(the database). The same bounds as R-F1; a healthy close of a hostless
plane is milliseconds, so the `report` and `tui` commands gain nothing
a user can time and lose the loops that today tick against a closed
database until the process exits.

THE BIND FAILURE (`offline.go:383` to `:385`; review of record, item
4): `Listen` builds the server (`:382`) BEFORE `net.Listen`, and
returns on the bind error without closing it: a server built and not
closed, which breaks the ADDED requirement ("Every production stop
path SHALL close the `server.Server` it built"). THE RULING: build the
server after `net.Listen` succeeds, or close it on that return (the
review's two shapes, both lawful). THE PREFERRED SHAPE is the first:
bind, then build, so no server exists on the failure and nothing is
left to close, the law total by ordering as R-F1's defer is total by
construction; the second is an explicit per-branch `Close`, the
discipline R-F1 rejects, lawful only where the build must precede the
bind (no reason for one is seen). The delta says so (the ADDED
requirement and its scenario "The offline bind failure leaves no server
behind"); the code review reads the order (task 7).

### R-F3 The one helper (Q-E5): every plane's lifecycle derives from the caller's context AND the server's own

ONE helper on `Server`, the five lines the two planes already share:

```go
// lifecycleCtx derives a plane's lifecycle context from the caller's
// (nil = Background) AND the server's own: whichever ends first ends the
// plane. release drops the AfterFunc registration and the cancel
// (idempotent); a plane that can observe its own end calls it there, and
// Close calls the rest, so a closed server holds nothing.
func (s *Server) lifecycleCtx(caller context.Context) (ctx context.Context, release func()) {
	parent := caller
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	stop := context.AfterFunc(s.baseCtx, cancel)
	return ctx, func() { stop(); cancel() }
}
```

The plugin plane and the analytics loop call it instead of their
inlined five lines (no behaviour change; their settle paths call the
returned `release` exactly as they call `afterStop()` and `cancelRun()`
today, `routes_plugin.go:249` to `:250`, `routes_analytics.go:206` to
`:210`). The jobs registry (`server.go:414` to `:417`), the triage
consumer (`:508` to `:511`) and the tracker plane (`:569` to `:572`)
derive through it: `jobsCtx, release := s.lifecycleCtx(opts.JobsCtx)`
and the two `runCtx` likewise. THE LAW: no plane keeps a caller-owned
lifetime past Close; a caller's cancel still ends its plane exactly as
before (the derived context is a child of the caller's). Close never
cancels the CALLER's context (the child is cancelled, the parent is
not). No test reuses one context for two servers today (review of
record, item 6: the first draft said two did): `it_tracker_test.go:150`
shares one context between two PLANES of ONE server (its `TriageCtx`
and its `TrackerCtx` ride the same `runCtx`), and
`it_triage_test.go:988` creates a FRESH context per server (the `boot`
closure of `TestTriageConsumerCatchUpAfterRestart`, called twice). A
caller that reuses one for a second server keeps it for the second.

THE RELEASES for the three loops: they have no `done` channel (1.2), so
they cannot observe their own end; the Server keeps their three
`release` funcs (a slice or three fields, the lane's choice) AND the
three derived contexts themselves (three fields beside the releases:
the Q-E5 pins read them, R-F6), and `Close` calls the releases after
its waits, inside `closeOnce`. THE CALLS ARE NOT A NO-OP IN EFFECT (the
first draft's claim, corrected by the review of record, item 2):
`context.AfterFunc` runs its function in its own goroutine, "a moment
later" (the code's own comment, `routes_plugin.go:174` to `:176`), so
`s.stop()` alone cancels `baseCtx` and leaves the three derived
contexts to be cancelled a moment later; the releases are what make
them RELIABLY done when `Close` returns (`stop(); cancel()` runs
synchronously: the `AfterFunc` registration dropped, the child
cancelled). They are made so that "a closed server holds nothing" has
no exception. The `lostcancel` vet check is satisfied by the helper
returning the cancel inside `release`.

The remote-imports plane (`s.imports.ctx = jobsCtx`, `:437`) and the
`register*Job` lanes ride the derived `jobsCtx`: after Close, an
`EnsureJob` on the dead context starts a loop that ends at once
(nothing starts after Close, the same law as the plugin reload guard).

### R-F4 Close cancels the three loops and does not wait for them

Today's contract for their default-context case, unchanged: Close
cancels, the loops end at their next select, and a pass caught
mid-flight returns at its first query under the cancelled context (the
`stopDetServer` comment's words, `it_plugin_detectors_test.go:257` to
`:258`). The reasons it stays: the jobs are lease-based and idempotent
by design ("every tick goes through the DB lease, so any number of
workers may run Start concurrently — exactly one executes each job",
`ops/jobs.go:215` to `:217`; a job interrupted by the database close
leaves its lease to expire and the next boot re-runs it), the triage
consumer and the tracker plane keep their cursor short of an event on a
failed pass (`triage/consumer.go:66` to `:70`: "the cursor holds short
of the event and the loop retries"), and the serial pin of the env
planes' change (`TestFinishedEnvsLeaveNoPlane`) already reads their
frames gone after Close. A wait would add a fourth bound to Close for
no row it saves. The plugin plane and the analytics loop keep their
wait (they write rows); the tus pool keeps its drain.

### R-F5 The test envs keep working; the comments say the new law

The nine sites of 1.3 keep their cleanup order as it stands. Eight
cancel first and Close second today, and the order
stays lawful (the test-harness law of the env planes' change: the
listener, the server, then the database; the cancel is the env's own
step before the listener); the ninth (`env_planes_serial_test.go:55`
to `:57`, the serial pin's "jobsctx" subtest) cancels AFTER Close,
which the new law makes harmless (the derived context is already done
when the cancel arrives; the cancel is idempotent). No site gains a
Close it lacks (that law is
the test-harness delta's, already green). The ONE comment that states
the old law, `it_storage_ops_test.go:50` to `:51` ("the jobs registry
rides JobsCtx: Close keeps a caller's context alive"), is rewritten to
the new one ("Close ends the jobs registry's derived context too; the
cancel first is still the lawful order"). `Close`'s doc comment
(`server.go:662` to `:665`) is rewritten: every plane the server starts
ends on the server's own lifecycle (`Close`), and a plane that takes a
caller's context also ends with that context (the delta's wording,
review of record, item 5: the tus pool and the live manager take no
caller's context); the three loops end at their next tick and Close
does not wait for them. The `Options.*Ctx` field comments in
`middleware_auth.go:44` to `:46` and `:34` to `:39` say the same.

### R-F6 The oracle: the pins and their mutants

THE STOP-PATH PINS, in `internal/commands/full` (zone F):

- PIN A, `TestServeClosesItsServerOnEveryExit` (in-process, cheap):
  `t.Setenv` the boot (`TESTORAMA_ADDR=127.0.0.1:0`, a temp SQLite
  `TESTORAMA_DB`, a temp `TESTORAMA_STORAGE`, an empty temp
  `TESTORAMA_CONFIG_DIR`, and `TESTORAMA_RECONCILE_INTERVAL=not-a-duration`
  so `testcase.IntervalFromEnv` fails at `:212` to `:214`, the first
  return after the construction that needs no listener, no signal and
  no TLS). THE NAMES (review of record, item 1): the environment
  variables are `TESTORAMA_DB` and `TESTORAMA_STORAGE`
  (`internal/config/manager.go:202`, `:205`, `:488` to `:490`; read
  into the config at `config.go:880` to `:881`), not
  `TESTORAMA_DB_URL` or `TESTORAMA_STORAGE_URL`, which nothing reads:
  under those names both pins boot on the defaults
  `sqlite://data/testorama.db` and `fs://data` (`config.go:568` to
  `:569`) and create a real database inside `internal/commands/full/`
  (the package's own tests set the real names,
  `upload_duplicates_test.go:159` to `:161`). `closeServer` is swapped
  for a closure that records the
  server and calls the real `Close`. Assert: `Serve` returns the
  interval error; the seam ran EXACTLY once with a non-nil server;
  `<-srv.WaitPluginTeardown()` is closed at the seam's return (the
  real Close settled the plane). RED under the mutant "the defer
  removed" (the seam never ran); RED under the mutant "the
  branch-only shape" (Close only in the `ctx.Done()` and worker-only
  branches: the `:214` return never closes); GREEN as written. The
  boot's migrate is the env-boot cost the ledger names (about 4 s
  under race); the test does not `t.Parallel` (it sets env).
- PIN B, `TestServeGracefulStopClosesItsServer` (a helper process, the
  `cmd/testorama/sandbox_worker_e2e_test.go` re-exec pattern and the
  `testo_e2e_test.go:674` SIGTERM-to-a-child pattern): the test binary
  re-executes itself (`os.Executable()`, `-test.run=^TestServeStopHelper$`,
  `TESTORAMA_SERVE_STOP_HELPER=1`) with the same temp boot
  (`TESTORAMA_DB` and `TESTORAMA_STORAGE` again, for PIN A's reason)
  and a valid interval; the helper replaces `closeServer` with a
  closure that writes the marker line `closeServer: called` to stderr
  and calls the real Close, then runs `Serve`. The parent reads stderr
  until "serving on", sends SIGTERM, and asserts: the marker appears
  AFTER the "serving on" line, the child exits 0 within 30 s (the
  Shutdown's 10 s plus Close's 15 s worst case, a healthy stop far
  below), and the exit is NOT a signal death (review of record, item
  8: assert exit 0 and not signaled, `ExitCode() == 0`; Go reports a
  signal death as `ExitCode() == -1` with the state marked signaled, so
  "never 143" was a shell convention, not a reading, and is not
  asserted. A child that died by the SIGTERM never reached the graceful
  stop at all). RED under the
  mutant "the defer removed" (no marker, the child exits 0 with its
  planes alive: the marker is the only thing that tells them apart);
  GREEN as written. SERIAL (no `t.Parallel`: a child process and a
  loopback port). The marker's position proves "after Shutdown" only
  as "after serving"; the ORDER Shutdown-then-Close is Go's return
  semantics at `:317` and is read by the code review.
  PIN B's SECOND RUN, `TestServeGracefulStopBoundsTheTelemetryFlush` (the delta's
  scenario 'The telemetry flush cannot hold the stop'): the same helper (`serveStopPin`)
  under `TESTORAMA_OTEL=otel://127.0.0.1:1` with a 5 s stop bound; RED under "the
  deferred OTel shutdown on an unbounded context" (11 s); GREEN about 3 s under race
  (2 s flush + the race runtime's 1 s exit sleep)." (code review of record, round 2.)

THE OFFLINE PIN, in `internal/offline` (zone O): `TestListenerCloseSettlesItsServer`
in `offline_test.go`: `Listen()`, `Close()`, then `<-ln.server.WaitPluginTeardown()`
(the internal field) already closed, read with a 2 s patience (the
plane's `planeDone` closes when its drainers exit, in milliseconds for
a hostless plane, before `Close` returns; the tus pool's own wait does
not hold it). RED under the mutant "the Close line removed" (the channel stays
open); GREEN as written.

THE Q-E5 PINS, in `internal/server/server_close_internal_test.go` (zone
S, the fix-env-planes-close pins' file and pattern, `bootClosePinServer`
at `:154` with its `mutate` for the roles):

- `TestServerCloseEndsCallerContextPlanes`: a server over
  `bootClosePinServer(t, Options{JobsCtx: jobsCtx, TriageCtx: triCtx,
  TrackerCtx: trkCtx, Triage: &settings}, mutate roles all)`; BEFORE
  Close each derived context is alive (`Err() == nil`: read from the
  Server's kept contexts, R-F3); `Close()`; then EVERY derived context
  is done, and the CALLER's three contexts are NOT (`jobsCtx.Err() ==
  nil` and the two others): Close cancels the child, never the parent.
  RED under the mutant "the jobs registry keeps `opts.JobsCtx`
  unchanged" (its derived context stays alive; the triage consumer's
  and the tracker plane's mutants the same); GREEN under the mutant
  "the helper's `AfterFunc` removed" (the releases `Close` calls cancel
  the three synchronously, R-F3: that mutant cannot turn THIS pin red,
  review of record, item 2); GREEN as written.
- `TestServerStopEndsTheDerivedContexts` (the lane's name), THE PIN
  for the mutant "the helper's `AfterFunc` removed": the derived
  contexts are read after `s.stop()` ALONE, no `Close` (an internal
  test, package `server`: `s.stop` is unexported) and with a bounded
  poll (the `AfterFunc` cancels a moment later, in its own goroutine);
  then every derived context is done and the caller's three are NOT.
  RED under that mutant (nothing but `Close`'s releases would end the
  three: they stay alive to the bound); GREEN as written. The EXISTING
  pin that catches the same mutant through the plugin plane is
  `TestServerCloseSettlesBufferedDescribes` (the teardown-rows pin:
  without the `AfterFunc` the plane never settles and `Close` gives up
  at the bound), named so the mutant has two readings.
- `TestServerCloseReleasesTheLoopContexts`: after Close, the three
  `release` funcs were called (a counter in the test's replacement, or
  the kept release slice emptied by Close): R-F3's no-exception law has
  its pin so the exception cannot creep back. RED under the mutant
  "Close does not call the releases" (THE pin for it:
  `TestServerCloseEndsCallerContextPlanes` reads after `Close`'s waits,
  by which time the `AfterFunc` has most likely fired, so it cannot be
  that mutant's reading).
- The EXISTING pins stay green. Two existing probes read `afterStop()`, which the
  helper's release replaces: the boot-refusal probe (`TestServerCloseAnalyticsBootRefusalSettlesAtBoot`)
  reads `runCtx.Err()` before Close; the caller-cancel probe reads a counting wrapper of `p.release`,
  installed before the cancel (code review of record, round 1 item 2; red under "the plugin settle's
  `p.release()` removed"). Unchanged: `TestServerCloseAfterCallerCancelReturnsAtOnce`'s first half
  (the caller's cancel still settles the plugin plane and a later Close
  returns at once), the serial pin `TestFinishedEnvsLeaveNoPlane` and
  the static law (`TestEveryTestEnvClosesItsServer`), the stopDetServer
  loop-count check (`it_plugin_detectors_test.go:290` to `:297`) that
  now sees the loops end through the derived context too.

THE REAL-ENV ORACLE: the four `JobsCtx` suites and the three
`TriageCtx`/`TrackerCtx` suites green (`^Test(Plugin|Notify|Detector|Storage|Roles|Tracker|Triage|JS)`),
proving no env depended on a plane outliving Close.

### R-F7 The archive order

The MODIFIED requirement of this change's `server-ops` delta rewrites
"Server.Close settles the planes it owns", a requirement that exists
today only in fix-env-planes-close's UNARCHIVED delta (the main spec at
`openspec/specs/server-ops/spec.md` has no such header; `openspec
validate --strict` does not cross-check, `specs-apply` does: "MODIFIED
failed for header ... not found"). So the master archives
fix-env-planes-close FIRST (its two ADDED deltas folded into
`server-ops` and `test-harness`), THEN this change, whose MODIFIED
lands on the freshly folded text. The task says so; the validator's
last line for this change is `Change 'add-full-server-close' is valid`
either way.

## 3. The zones (one owner per file while this change is in flight)

- Zone S, the server's lifecycle: `internal/server/server.go` (the
  helper, the three derivations, the kept contexts and their releases,
  `Close`'s doc comment), `routes_plugin.go` and `routes_analytics.go` (the two
  derivations move to the helper: five lines each, no behaviour
  change), `middleware_auth.go` (the `Options.*Ctx` comments), and the
  pins if they live in `server_close_internal_test.go` (the fix-env-
  planes-close rule: a `_test` file of the same package's names is the
  zone's).
- Zone F, the full server: `internal/commands/full/serve.go` (the
  defer, the var, its comment) and its pins (`serve_stop_test.go` or
  the lane's name).
- Zone O, the offline listener: `internal/offline/offline.go` and
  `offline_test.go`.
- Zone T, the test comments: `internal/server/it_storage_ops_test.go`
  (one comment). No other test file is edited.
- Zone D, the docs: one sentence in the self-hosting docs IF task 4's
  reading finds a page that names the stop or shutdown (read first;
  none is expected to state a bound).

Zones S, F, O, T and D are disjoint files. THE ORDER: S first (F's and
O's pins read `WaitPluginTeardown`, which exists today; S's helper
changes nothing F depends on), then F and O (independent of each
other), T with S; the master lands each by strict pathspec.

## 4. What stays out, and why

- A WAIT in Close for the jobs registry, the triage consumer or the
  tracker plane (R-F4).
- The live tailer: no caller context, nothing to derive.
- `cmd/testorama-srv/serve.go`: already closes (`:248`), no Manager
  (a hostless plane); untouched.
- The test-harness law: unchanged; this change edits one comment in
  the test files (R-F5), never an env's shape.
- The stop bound as a SETTING (a `shutdown.timeout` knob): no operator
  asked; the three bounds are package vars today and the worst case is
  stated in the docs. If a deployment needs a shorter stop, it is a
  follow-up with its own spec.
- The server battery's shape, the memory reading: other changes.

## 5. Risks and trade-offs

- A stop of the full server can take up to 27 s in the wedged case
  (Shutdown 10 s + the telemetry flush's 2 s when OTel is on + Close
  15 s), bounded and logged on each bound
  crossed. The default stop grace periods hold it (R-F1). A healthy
  stop adds milliseconds.
- The worker-only role's in-flight job at stop: cancelled, not waited
  for (R-F4); its lease expires and the next boot re-runs it, the
  registry's standing semantics for a killed worker.
- A config reload in flight when the full server stops: `mgr.Stop()`
  runs before Close (LIFO) and stops the watcher, but a callback
  already running continues into the server's hooks; the reload guard
  (`routes_plugin.go:577` to `:597`) makes it inert, as the env
  planes' change pinned (`TestServerReloadAfterCloseStartsNothing`,
  `TestServerReloadParkedInTheReapStartsNothingAfterClose`).
- The OTel shutdown before Close (R-F1): no span is emitted by Close.
- The offline `report` and `tui` commands: a bounded Close at exit,
  milliseconds healthy; a wedged tus pool would cost 5 s at the end of
  a CLI run (logged), the price of the drain law.
- `it_storage_ops_test.go`'s comment rewrite must not change its
  cleanup's ORDER (cancel, then Close): the code review reads the diff.

## 6. Questions: the ruled ones and the owner's

RULED by this spec (the reviewer rules on each):

- R-F1's mechanism: the deferred call on every exit path over the
  explicit per-branch calls the brief's words literally say.
- R-F2: the offline listener is IN scope (the brief's rule: in scope if
  the stop path has a place; it does, `Listener.Close`, ordered before
  the database by the callers' LIFO).
- R-F3's releases at Close: NOT a no-op in effect (the review of
  record, item 2): they make the three derived contexts reliably done
  when `Close` returns, and keep the no-exception law.
- R-F4: no wait for the three loops.
- R-F6's PIN B: a helper process for the graceful stop (one child boot
  per run, serial).

THE OWNER'S: none BLOCKED. Rulings 2 and 5 worded everything this
change builds. One NOTE for the owner, not a question: the stop bound
is not a setting (section 4); a deployment that needs a shorter stop
asks for a follow-up.
