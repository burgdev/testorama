# Carry the given logger in the plugin dispatchers: dead-letter warnings reach the host's logger, never the process default

## Why

THE OWNER'S WORDS, verbatim (`openspec/FOLLOWUPS.md`, the entry
`## THE OWNER RULED "YES" TO FULL WIDTH (2026-12-03, 09:40)`, item 3;
the owner's answer to the master's six proposals was "Yes"):

> 3. Q-M2 RULED (a): the two plugin constructors CARRY THE GIVEN LOGGER
> (`plugin/dispatch.go:122`, `events.go:94`; the dead-letter warnings
> go through the host's logger, not `slog.Default()`): a small spec,
> `fix-plugin-logger-carry`, written today.

THE QUESTION IT ANSWERS, verbatim (the same ledger, the entry `## Three
lint waves in, the server's Close fixed, the demo current; two owner
questions (2026-12-02, 16:05)`, the Q-M2 paragraph; the question
`openspec/changes/fix-lint-mechanical/tasks.md`, wave 4's BLOCKED note,
carries in the same words):

> (Q-M2) `plugin/dispatch.go:122` and `events.go:94` SA4006: both
> constructors fall back to `h.log` and then build with
> `slog.Default()`; the production caller passes `s.log`
> (`routes_plugin.go:417`), which is IGNORED, so the dead-letter
> warnings go through the default logger; (a) carry the given logger (a
> behaviour change: which handler and attributes), or (b) the
> parameter, its doc and the fallback go.

The lint wave's reading of the tree (staticcheck SA4006, "this value of
`log` is never used") is the symptom; the product fault under it is
that a plane of the server does not carry the logger it was given.
`NewTransformDispatcher` (`internal/plugin/dispatch.go:108`) and
`NewEventDispatcher` (`internal/plugin/events.go:80`) each take `log
*slog.Logger` ("log may be nil (host logger)"), fall back to the host's
logger when it is nil (`:122`, `:94`: the two flagged stores), and then
build the struct with `log: slog.Default()` (`:125`, `:97`): the
parameter and the fallback are never read. The production caller passes
the server's logger (`internal/server/routes_plugin.go:410`,
`plugin.NewTransformDispatcher(host, plugin.TransformDispatcherOptions{},
s.log)`; the ledger's `:417` drifted to `:410` by the landings above
it), and the dispatcher ignores it: its dead-letter warnings
(`dispatch.go:328`, "plugin: transform job dead-lettered";
`events.go:262`, "plugin: event delivery dead-lettered") go through
whatever `slog.Default()` is at the moment a plugin generation is
built, not through the logger the server, the host and every other
plane of the server carry (`routes_notify.go:123` and
`routes_schedules.go:129` hand `s.log` to their planes). The server's
own tests build `Server{log: <recorder>}` (`server_close_internal_test.go:92`,
`routes_plugin_gen_test.go:129`): a dead letter in those tests escapes
the recorder to stderr today.

## What changes

1. THE CARRY (zone: the two constructors). `NewTransformDispatcher` and
   `NewEventDispatcher` build their struct with `log: log`: the logger
   the caller gave, else the host's, else `slog.Default()` (only when
   there is no host to ask). The doc sentence "log may be nil (host
   logger)" becomes true. Nothing else in either file moves: the two
   dead-letter warnings keep their message and their `plugin` and
   `reason` attributes; the audit trail stays lifecycle-only (the
   wave-4 design's decision).
2. THE CALLERS change nothing: `routes_plugin.go:410` passes `s.log`
   (now honoured); `routes_notify.go:196` passes `nil` and rides the
   host fallback (`rt.host.log`, the same `s.log` the host was built
   with at `routes_plugin.go:395`). The thirteen test sites that pass
   `nil` keep their meaning (the host's logger).
3. THE CONTRACT, in the `plugins` spec (MODIFIED "Bounded transform
   dispatch (per-plugin backpressure)"): a dead-letter warning is
   written through the logger the dispatcher was given, or its host's
   when none was given, never through the process default, and names
   the plugin and the reason. The event dispatcher rides the same
   admission rule (`events.go`'s header: one discipline, two lanes) and
   is named in the same scenario.
4. THE PIN, red first: a dead letter under a logger reaches THAT
   logger, not the default. Three recording loggers (the given, the
   host's, the process default, the last installed through
   `slog.SetDefault` for the test and restored after it), both
   dispatchers, both production shapes (a given logger; none given):
   each cell's warning lands in exactly one buffer. Red on today's tree
   (the warning in the default's buffer), green after; the mutants of
   design R-L3 red.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `plugins`: MODIFIED, "Bounded transform dispatch (per-plugin
  backpressure)" (the dead-letter warning's logger; the requirement
  already owns "a failed admission is dead-lettered with per-plugin
  accounting", and the warning is written beside the counter it
  names).

## Impact

- `internal/plugin/dispatch.go` and `internal/plugin/events.go`: one
  line each in the constructors (the `log:` field, the final fallback
  around the host fallback), the doc comments untouched or made true.
  No caller changes; no wire, schema, migration or web change.
- `internal/plugin/dispatch_logger_test.go` (new): the pin and its
  three loggers. The existing dispatcher and event suites stay green
  unchanged.
- What the production binary sees: today the server's `s.log` is
  `slog.Default()` read once at `NewWithOptions` (`server.go:259`),
  and the dispatchers read `slog.Default()` again at every plugin
  generation, so the handler is the same by coincidence as long as
  nothing re-installs the default between the two reads. After the
  change the dispatchers hold the logger they were built with, like
  every other plane: a later `slog.SetDefault` (the errors bridge at
  `cmd/testorama/main.go:265`, a test, a future format reload) no
  longer splits the warnings from the rest of the server's log.
- The lint ledger: the two SA4006 findings (`internal/plugin
  staticcheck 2` in `scripts/lint-baseline.txt:83`) go to 0 at the
  landing; the master lowers the baseline with the landing commit.
- Docs: none names the dispatchers' logger (design section 4 reads
  first; none is expected).
- The lint wave's BLOCKED note (fix-lint-mechanical, wave 4, Q-M2)
  closes with this landing.
