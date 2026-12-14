# Design: The dispatchers carry the logger they are given; the pin reads three buffers

Source: the owner's ruling of 2026-12-03 (`openspec/FOLLOWUPS.md`,
`## THE OWNER RULED "YES" TO FULL WIDTH (2026-12-03, 09:40)`, item 3,
carried verbatim in `proposal.md`), answering Q-M2 of the mechanical
lint wave 4 (`openspec/changes/fix-lint-mechanical/tasks.md`, the BLOCKED
note under Z7). Every line reference is at the lane's head (`5afe0bc5`): drafted at
`4278e2c7`, re-read line by line by task 1, the four that had drifted
corrected in place (the DONE note under task 1 in `tasks.md` records them).

## 1. Context: what exists, verified in the tree

### 1.1 The two constructors

| | transform | event |
|---|---|---|
| constructor | `NewTransformDispatcher(h *Host, opts TransformDispatcherOptions, log *slog.Logger)` `internal/plugin/dispatch.go:108` | `NewEventDispatcher(h *Host, opts EventDispatcherOptions, log *slog.Logger)` `internal/plugin/events.go:80` |
| the fallback (flagged SA4006) | `if log == nil && h != nil { log = h.log }` `:121` to `:123` (the store `:122`) | the same shape `:93` to `:95` (the store `:94`) |
| the struct literal | `host: h, log: slog.Default(), opt: opts,` `:125` | the same shape `:97` |
| the doc sentence | "log may be nil (host logger)." `:107` | "log may be nil (host logger)." `:79` |
| the dead letter | `noteDropped` `:326` to `:329`: `d.host.dispatchDropped(id)` then `d.log.Warn("plugin: transform job dead-lettered", "plugin", id, "reason", reason.Error())` `:328` | `noteDropped` `:260` to `:263`: `d.host.dispatchDropped(id)` then `d.log.Warn("plugin: event delivery dead-lettered", "plugin", id, "reason", reason.Error())` `:262` |
| who calls `noteDropped` | `dispatchedTransform.Apply` `:207` to `:215` (the call `:211`), after a failed `admit` | `EventDispatcher.Deliver` `:147` to `:150` (the call `:148`), after a failed `admit` |

The fallback's value is dead on arrival in both: the literal reads
`slog.Default()`, never `log`. Born so (`4017b626`; the events twin
`664812e2`, the wave's note). `Host.log` is never nil: `NewHost`
defaults it (`host.go:172` to `:175`), so `h.log` is always a usable
logger when `h` is non-nil.

`dispatchDropped` (`host.go:1483` to `:1489`) is a no-op for an id the
host does not know (`h.find(id)` nil): the counter accounting is keyed
by the plugin, the warning is not.

### 1.2 The callers

| site | what it passes | reaches the dispatcher's `log` field today |
|---|---|---|
| `internal/server/routes_plugin.go:410` (`startPluginRuntime`, the PRODUCTION transform seam) | `s.log` | `slog.Default()` at the generation's build |
| `internal/server/routes_notify.go:196` (`dispatcherFor`, the PRODUCTION event seam) | `nil` | `slog.Default()` (the host fallback computed and dropped) |
| `internal/plugin/dispatch_test.go:38`, `:186`, `:268`, `:360`, `:442` | `nil` | `slog.Default()` |
| `internal/plugin/events_test.go:154`, `:186`, `:207`, `:270`, `:303` | `nil` | `slog.Default()` |
| `internal/ingest/plugin_activation_test.go:130`, `:207`, `:287` | `nil` | `slog.Default()` |

Fourteen sites pass `nil` (thirteen in tests, the production event
seam one), one passes `s.log`: fifteen call sites, none passing anything
else. The server's law for its planes: the plane carries `s.log`
(`routes_notify.go:123`: `s.notify.log = s.log`; `routes_schedules.go:129`
the same); the dispatchers are the one place the given logger is
dropped. The host the dispatchers serve is built with `s.log` too
(`routes_plugin.go:394`: `plugin.NewHost(opts, s.log, s.pluginAuditSink())`),
so after the change both production seams write through the one logger.

### 1.3 What the production binary sees today

`Server.log` is `slog.Default()` read once at `NewWithOptions`
(`internal/server/server.go:259`); the default is installed at boot by
`internal/commands/logging.go:65` (`TESTORAMA_LOG_FORMAT`), and the
errors bridge re-installs it once more when a DSN is configured
(`cmd/testorama/main.go:265`, before the server is built). The
dispatchers read `slog.Default()` again at every plugin generation
(`startPluginRuntime` runs at boot and at every reload). So the HANDLER
is the same today by coincidence: two reads of one process default
with nothing between them. What is wrong is the shape: a plane that
re-reads the process default instead of carrying its logger, and a
parameter documented as honoured and ignored. The server package's
tests that build `Server{log: <recorder>}` see the fault directly: a
dead letter escapes their recorder to stderr.

### 1.4 The tests that exist

`dispatch_test.go` (the transform dispatcher against the real
testplugin subprocess; `newHungDispatcher` `:20` to `:46`,
`TestDispatchHealthyRoundTrip` `:176` to `:203`, the drop tests below),
`events_test.go` (`eventManifest` `:21`, `mkParams` `:38`,
`startEventHost` `:53` to `:66`, `TestPluginEventDispatcherDrops` `:255`
to `:296`: the hung plugin, queue 1, three deliveries, the third
drops). Every drop test asserts the counter (`Statuses().Dropped`)
and the typed error; none reads the warning, and none hands a logger
to a dispatcher. The package has the recorder precedents: `syncBuffer`
(`host_test.go:726` to `:741`) and the host logger swapped in a test
(`heartbeat_test.go:134`: `h.log = slog.New(slog.NewTextHandler(buf, nil))`).
No test in the package calls `t.Parallel()` (grep over
`internal/plugin/*_test.go`: 0), so a test that swaps the process
default is safe by construction and says so.

## 2. THE RULINGS

### R-L1 The carry

Both constructors, the same two edits:

```go
if log == nil && h != nil {
    log = h.log
}
if log == nil {
    log = slog.Default() // no host to ask: the field is never nil
}
return &TransformDispatcher{ // the events twin reads identically
    host: h, log: log, opt: opts,
    ...
}
```

THE ORDER is the ruling's: the GIVEN logger first (the ruling's words,
"CARRY THE GIVEN LOGGER"), the HOST's when none was given (the doc
sentence's promise and the production event seam's shape), the process
default last and only when there is no host to ask (the field is never
nil; the nil-host dispatcher cannot dead-letter anyway, since
`noteDropped` reads `d.host.dispatchDropped` first, but the invariant
is the struct's). The doc comments stay as they are: "log may be nil
(host logger)" is now true. THE SA4006 FINDINGS go with the dead
store: `dispatch.go:122` and `events.go:94` are reads now.

### R-L2 The callers change nothing

`routes_plugin.go:410` keeps `s.log`: it is now honoured, and it is the
same logger the host carries. `routes_notify.go:196` keeps `nil`: the
fallback carries `rt.host.log`, which is `s.log` (the host built at
`routes_plugin.go:394`). The reviewer reads both lines and the
fourteen `nil` sites; none is edited. A caller that wanted a different
logger from its host's now has a parameter that works; none does.

### R-L3 The pin: three buffers, both dispatchers, both production shapes

`TestDispatchersCarryTheGivenLogger` (`internal/plugin/dispatch_logger_test.go`,
new, package `plugin`, SERIAL: it swaps the process default logger for
the test's duration and restores it in `t.Cleanup`; no test in the
package is parallel, and the comment says so).

THE THREE RECORDERS: `given` (the logger a caller passes: the
production transform seam's `s.log`), `host` (the logger the host is
built with: `NewHost(Options{Enabled: true, Dir: root, Plugins: ...},
slog.New(slog.NewTextHandler(&host, nil)), nil)`, the manifest and the
binary wired as `TestDispatchHealthyRoundTrip` and `startEventHost` wire
them: `writePlugin`, `testPluginManifest` for the transform host,
`eventManifest(id, "testrun.finished")` and `Plugins: {id: {Env:
{"TESTPLUGIN_EVENTS": "1"}}}` for the events host, the env the
testplugin needs to report the events capability at the handshake), and
`dflt` (`slog.SetDefault(slog.New(slog.NewTextHandler(&dflt, nil)))`
at the top of the test, the previous default restored in `t.Cleanup`).
Each recorder is a `*syncBuffer` (`host_test.go:726`): the host's
supervisor and reader goroutines write its logger while the test reads,
and a bare `bytes.Buffer` races under `-race`. THE CLEANUP ORDER
(`t.Cleanup` is LIFO): the default's restore registered first, then
each host's `Stop`, then each dispatcher's `Stop`, so the dispatchers
stop before their hosts and the default comes back last. Three DISTINCT
loggers, so the pin can name where the warning went and where it did
not.

THE TABLE, two dispatchers by two shapes, four cells: {transform, event}
x {given logger, none given}, each cell its own dispatcher over the
cell's host (two hosts: one transform plugin, one events plugin, both
healthy and started; the dispatchers are cheap, the plugin processes
are not).

THE DEAD LETTER, the same in every cell, deterministic and without a
wire call: the dispatcher is built with a short `EnqueueTimeout`
(20 ms); the test fills the dispatcher's global in-flight channel to
its capacity (`for i := 0; i < cap(d.inflight); i++ { d.inflight <-
struct{}{} }`, the field is the package's own); the submission
(`hooks[0].Apply(ctx, results)` for the transform cell, the hook from
`TransformHooks()`; `Deliver(ctx, id, mkParams("testrun.finished",
"evt-1"))` for the event cell) resolves the running plugin's hook and
lane, then fails at `admit`'s global budget (`waitInflight`: the
channel is full and nothing drains it, since no job was admitted) and
dead-letters: `ErrDropped` wraps "global in-flight budget (N)
exhausted", `noteDropped` runs. No hang mode, no goroutine choreography,
one submission per cell, about 20 ms each.

THE READING, per cell, over what the cell's submission wrote: before
the submission the test takes each recorder's length
(`len(buf.String())`) and after it reads the suffix (the recorders are
shared across cells, the `host` one by both hosts and `given` by both
given cells, so a cumulative reading would see an earlier cell's
warning and turn the fixed tree red). In the suffixes: the error is
`ErrDropped`; the `want` suffix (`given` for the given cells, `host`
for the none-given cells) holds the warning (`plugin: transform job
dead-lettered` or `plugin: event delivery dead-lettered`) with
`plugin=<id>` and `reason="global in-flight budget (`; the other two
suffixes hold no "dead-lettered"; and `dflt` holds no "dead-lettered"
line at the END of the test (the ruling's "never the process default",
asserted once over all four cells).

TODAY'S RED (M1, the tree as it stands: `log: slog.Default()`): every
cell's `want` buffer is EMPTY and `dflt` holds all four warnings; the
failure lines name the cell and the buffer the warning reached ("the
warning reached the default logger, want the given one").

THE OTHER MUTANTS, each red where the pin can see it:

- M2, the precedence inverted (`if h != nil { log = h.log }`: the
  host's logger overwrites the given one): the two GIVEN cells red
  (the warning in `host`, `given` empty); the none-given cells green.
  This is the mutant that pins the ruling's word GIVEN over "the
  host's".
- M3, the host fallback dropped (`if log == nil { log = slog.Default() }`
  alone): the two NONE-GIVEN cells red (the warning in `dflt`, `host`
  empty); the given cells green. This pins the production event seam's
  shape (`routes_notify.go:196` passes `nil`).
- M4, the event constructor (`NewEventDispatcher`) left as it stands:
  the event cells red, the transform cells green (the table's rows are
  the two dispatchers).

THE EXISTING TESTS stay green unchanged: `TestDispatchBoundedNotBlocking`,
`TestDispatchGracefulDrain`, `TestPluginEventDispatcherDrops`,
`TestPluginEventDispatcherStopIdempotent` and the rest of the two files
pass `nil` and read the host's logger after the change, which is
`slog.Default()` in their hosts (built through `newHost`, `nil`): the
same handler they wrote to before, so their counters and errors read
the same. `internal/ingest/plugin_activation_test.go`'s three sites the
same.

### R-L4 What the production binary sees after the change

The handler is the one `s.log` was built with: the boot logger, or the
errors bridge when a DSN is configured (both installed before the
server is built, so the dispatchers held the same handler before by
coincidence and hold it now by construction). The two warnings keep
their message and their two attributes; what changes is that a later
`slog.SetDefault` no longer moves them, and that a server built with
its own logger (every test that records `s.log`) sees them. No
operator-visible line changes in the default deployment.

## 3. The zones (one owner per file while this change is in flight)

- Zone C, the constructors: `internal/plugin/dispatch.go`,
  `internal/plugin/events.go` (the `log:` field and the final fallback
  in each constructor; nothing else).
- Zone P, the pin: `internal/plugin/dispatch_logger_test.go` (new).

THE PRECONDITION, MET: `fix-lint-resources` (Z7, its design `:453`)
owned `internal/plugin/dispatch.go` and `internal/plugin/events.go`
while its errorlint hunks (`dispatch.go:212`, `events.go:149`: `%v` to
`%w`) were uncommitted; zone C opens only after that change lands, and
it landed at `5fbabdcc` (wave 4, by pathspec: `dispatch.go`,
`events.go` and `host.go` among its files), so the zone C files hold no
other lane's uncommitted hunk on this head (the working tree clean,
`git diff --cached` empty). Task 1 re-reads on that head; the
staged-diff check before the commit stays as the guard (`git diff
--cached -- internal/plugin/dispatch.go internal/plugin/events.go`
shows this change's two hunks alone), and the landing never commits a
file holding another lane's uncommitted hunk.

The callers (`routes_plugin.go`, `routes_notify.go`, the fourteen `nil`
sites) are READ by task 1 and edited by nobody. THE ORDER: the pin
first, red on today's tree, then the two constructors, then green under
the pin and red under the named mutants.

## 4. What stays out, and why

- Option (b) of the question (the parameter, its doc sentence and the
  fallback go; the dispatchers read `slog.Default()` by intent): the
  owner ruled (a). Recorded as the alternative, not built.
- A change to the callers: none is needed (R-L2). Passing `s.log` at
  `routes_notify.go:196` would be a no-op against the host fallback and
  a edit outside the zone; the reviewer may rule it for symmetry, and
  then it rides task 1 with the fallback still pinned by M3.
- The audit trail: the wave-4 design's decision stands (drops are
  frequent by design under a stuck plugin; the audit trail stays
  lifecycle-only, the warning is the operator's signal). This change
  moves the warning's logger, not its rank.
- The warning's level, message or attributes: unchanged (R-L4).
- The lint baseline: `scripts/lint-baseline.txt:52` (`internal/plugin
  staticcheck 2`) is the master's to lower at the landing (the
  fix-lint-mechanical lane's task 5 law), never this lane's edit.
- Docs: no page names the dispatchers' logger (read at the drafting:
  `grep -rl 'dead-letter\|dispatcher' docs-site/docs/` finds no page;
  task 1 re-runs it and records the absence).

## 5. Risks and trade-offs

- The pin swaps the process default logger for its duration: safe
  because the package has no parallel test (1.4), and the swap is
  restored in `t.Cleanup`; the test is SERIAL and says why. A parallel
  test added to the package later would race it: the comment at the top
  of the pin is the guard the code review reads (task 2).
- The pin fills `inflight` by hand: it relies on the field's name and
  the admission order (global budget first, `dispatch.go:232` to `:236`
  and `events.go:179` to `:183`), and on `cap(d.inflight)` being the
  `MaxInFlight` the constructor settled (the channel is made with that
  capacity, `dispatch.go:128`, `events.go:100`). A re-shape of admission moves the
  pin's one line with it; the alternative (the hung plugin and three
  submissions of the existing drop tests) costs a wire timeout per cell
  and buys nothing the reading needs.
- The event dispatcher reads the host's logger through a field of the
  host (`h.log`) it does not own: it already did (the fallback existed,
  unread); the fallback is now the production event seam's path. A host
  built with a nil logger still gets `slog.Default()` from `NewHost`.
- A `log` of nil AND a host of nil now yields `slog.Default()` instead
  of a nil field: strictly safer (a nil field would panic at the first
  warning; today's code already avoided that by reading the default).

## 6. Questions: the ruled ones and the owner's

RULED by this spec (the reviewer rules on each):

- R-L1: the fallback's order and the final default.
- R-L3: the pin's shape (three recorders, the four cells, the
  in-flight fill as the dead letter) and its four mutants.
- R-L2: no caller edit (`routes_notify.go:196` passes `nil`).

THE OWNER'S: none BLOCKED. Ruling 3 ("Yes" to (a)) worded everything
this change builds; the lint wave's Q-M2 BLOCKED note closes with the
landing.
