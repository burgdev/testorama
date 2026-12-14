# Close the full server on every stop path: the plugin plane, the analytics loop and the three caller-context planes end on Close

## Why

THE OWNER'S WORDS, verbatim (`openspec/FOLLOWUPS.md`, the ledger entry
`## THE OWNER'S RULINGS OF 2026-12-02 (09:10), verbatim, and what each
opens`; asked for five rulings, the owner answered "1. Done 2. Spec and
apply 3. We are in alpha without customer, just add breaking api changes
4. Yes 5. Do all this"). Rulings 2 and 5 are this change's WHY, and the
ledger's own reading of them, verbatim:

> 2. Q-E4, THE FULL SERVER'S STOP PATH: "Spec and apply": a change whose
> spec says `internal/commands/full/serve.go` calls `srv.Close()` after
> `httpSrv.Shutdown` (the plugin plane torn down on graceful stop, the
> bounded wait the env planes' change gave Close), carrying Q-E5 with
> it ("do all this"): the jobs registry, the triage consumer and the
> tracker plane deriving their contexts through the same one helper so
> a caller-supplied JobsCtx, TriageCtx or TrackerCtx also ends on
> Close. The env planes' change archives on this landing.

and, the same entry's item 5:

> 5. "DO ALL THIS": Q-E5 folded into ruling 2;

THE TWO QUESTIONS the rulings answer, verbatim from the landed change
`openspec/changes/fix-env-planes-close/design.md`, section 6 ("The
owner's, carried and not built there"):

> - Q-E4 (BLOCKED; the master's question, from the review's item 1, ...):
> should the full server's stop path,
> `internal/commands/full/serve.go:311-317`, call `srv.Close()` after
> `httpSrv.Shutdown` so the plugin plane tears down on graceful stop? A
> production behaviour change. (The one binary that runs
> plugins never calls `Close` today; `internal/offline/offline.go:382`
> is a second site that never closes its server, outside scope.)
> - Q-E5 (follow-up, not BLOCKED): should the jobs registry, the triage
> consumer and the tracker plane derive their context through the same
> one helper (`server.go:414`, `:507`, `:568`), so a caller-supplied
> `JobsCtx`, `TriageCtx` or `TrackerCtx` also ends on `Close`? This
> change leaves them on the caller's lifetime.

THE READING OF THE TREE (this spec lane, at the head of the worktree,
`96080b22`, the tree fix-env-planes-close landed on at `d5f6fee2`):

- The full server builds its `server.Server` at
  `internal/commands/full/serve.go:166` (the only construction that
  passes a config `Manager`, so the only binary whose plugin plane can
  have a host) and NEVER closes it. Its exit paths after that line: the
  OTel init error (`:177`), the reconcile-interval parse error
  (`:212` to `:214`), the listener bind error (`:254` or `:259`, the
  return at `:262`), the http→https redirect listener's bind error (the
  return at `:281`), the worker-only role's `<-ctx.Done(); return nil`
  (`:235` to `:238`), the serve error (`:309`) and the graceful stop,
  which returns `httpSrv.Shutdown(shutdownCtx)` at `:317` and nothing
  else. On every one of them the deferred `mgr.Stop()` (`:230`),
  `stop()` (`:78`) and `d.Close()` (`:92`) run against a server whose
  planes are still
  alive: the plugin plane's four goroutines, the analytics loop, the
  jobs registry's loops (the worker role's whole purpose), the triage
  consumer, the tracker plane, the live tailer and the tus pool. The
  ledger read exactly this in the 40 m cut-dumps of 2026-11-30: "the
  job loops stop at Close (their "job loop stopping: database is
  closed" lines match the live envs)".
- `Server.Close` (`internal/server/server.go:672`) is, since
  fix-env-planes-close, the one lawful teardown: `s.stop()` cancels
  `baseCtx`, the plugin plane and the analytics loop follow through
  their `context.AfterFunc` derivations (`routes_plugin.go:184` to
  `:185`, `routes_analytics.go:147` to `:148`), and Close waits,
  bounded, for the tus pool (`tusCloseWait`, 5 s) and then for the
  plugin plane and the analytics loop under one `pluginCloseWait`
  deadline (10 s); the worst case is 15 s, a healthy stop is three
  channel closes. The reload guard (`routes_plugin.go:577` to `:597`,
  `lifecycleEnded` at `:769`) makes a config reload that arrives after
  Close inert. The pins are `server_close_internal_test.go`
  (`TestServerCloseWaitsForPluginPlane`, `...SettlesBufferedDescribes`,
  `...AfterCallerCancelReturnsAtOnce`, `...KeepsLastGenPastTheDetach`,
  `...WaitsOutADetachInFlight`, the two reload pins, the boot-refusal
  pin). That change's spec is the law this change builds on (design
  R-E1 to R-E6).
- THE ASYMMETRY Q-E5 NAMES: the jobs registry (`server.go:414` to
  `:417`, which also parents the remote-imports plane at `:437`), the
  triage consumer (`:508` to `:511`) and the tracker plane (`:569` to
  `:572`) default their context to `s.baseCtx` but take a caller's
  `JobsCtx`, `TriageCtx` or `TrackerCtx` UNCHANGED: a supplied context
  is not cancelled by Close. The plugin plane and the analytics loop
  derive theirs (`WithCancel(parent)` + `AfterFunc(baseCtx)`), the same
  five lines twice. The test envs that supply a context:
  `JobsCtx` at `it_plugins_test.go:196`, `it_notify_test.go:282`,
  `it_plugin_detectors_test.go:242`, `it_storage_ops_test.go:49`
  (whose comment, `:50` to `:51`, says "Close keeps a caller's context alive": true
  today, false after this change); `TriageCtx`/`TrackerCtx` at
  `it_tracker_test.go:153` to `:154`, `it_detectors_test.go:195`,
  `it_triage_test.go:95` and `:993`; and the serial pin's "jobsctx"
  subtest, `env_planes_serial_test.go:55` to `:57` (its env at `:108`),
  the fifth `JobsCtx` site, missing from the first draft (review of
  record, item 6). Eight of the nine already cancel their context in
  their own cleanup BEFORE `Close` runs (LIFO), so they keep working
  when Close also ends the context; the ninth, that subtest, cancels
  AFTER `Close` (its `t.Cleanup(cancel)` is registered before the env),
  which the new law makes harmless: the derived context is already
  done when the cancel arrives.
- `internal/offline/offline.go:382` builds a server with `server.New`
  and never closes it: `Listener.Close` (`:394` to `:405`) shuts the
  `http.Server` down and closes the socket. The stop path there HAS a
  place for the server's `Close` (after the `http.Server`'s Shutdown,
  before the socket closes; the `Listener` keeps no reference to the
  Testorama server today), and its callers already order it before the
  database (`guard.onCleanup(func() { _ = ln.Close() }) // LIFO: closes
  before scratch` at `internal/commands/full/report.go:114` and
  `tui_offline.go:69`; `Scratch.Close` closes the DB at `:354`). The
  offline server runs with `config.Defaults()` (roles all: the jobs
  registry, the live tailer, the triage consumer and the tracker plane
  all run) and no `Manager` (a hostless plugin plane). IN SCOPE by the
  brief's rule ("in scope only if the stop path there has a place to
  call Close").
- `cmd/testorama-srv/serve.go:248` already calls `srv.Close()` after
  `httpSrv.Shutdown` (the database closes by `defer d.Close()` at
  `:169`, after it): the precedent this change generalises, untouched.

## What changes

1. THE FULL SERVER'S STOP PATH (Q-E4, the owner's "Spec and apply"):
   `internal/commands/full/serve.go` closes its server on EVERY exit
   path after the construction, after the HTTP server's `Shutdown` and
   before the database closes. The
   mechanism is one deferred call registered right after the
   construction (`defer closeServer(srv)`, a package var for the pin,
   the `migrateDB` precedent at `:325`), so the graceful stop, the
   worker-only role's stop and every early return after the
   construction are covered by construction rather than by a
   branch-by-branch discipline.
2. THE OFFLINE LISTENER: `Listener.Close` closes the Testorama server
   it built, after its `http.Server`'s Shutdown and before the socket
   closes; the `Listener` carries the server. `Listen` leaves no server
   unclosed on a bind failure either: it builds the server after
   `net.Listen` succeeds, or closes it on that return (R-F2).
3. Q-E5, THE ONE HELPER: the jobs registry, the triage consumer and the
   tracker plane derive their lifecycle context through the SAME one
   helper the plugin plane and the analytics loop use (`WithCancel`
   on the caller's context, nil = Background, and an `AfterFunc` on
   `baseCtx`), so a caller-supplied `JobsCtx`, `TriageCtx` or
   `TrackerCtx` ends on Close too. No plane keeps a caller-owned
   lifetime past Close. Close still cancels these three and does not
   wait for them (today's contract for their default-context case,
   unchanged: they end at their next tick). `Close`'s doc comment and
   the ONE test-env comment that says otherwise (`it_storage_ops_test.go:50`
   to `:51`: design R-F5 and zone T edit one comment, no other test
   file) are rewritten.
4. The archive of fix-env-planes-close follows this landing: the
   master folds its two deltas into `server-ops` and `test-harness`,
   then this change's MODIFIED requirement on top.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `server-ops`: MODIFIED, "Server.Close settles the planes it owns"
  (the Q-E5 fold: every plane ends on `Close`, and a plane that takes a
  caller's context also ends with it; no caller-owned lifetime); ADDED,
  "Every production stop path closes its server" (Q-E4 and the offline
  listener).

## Impact

- `internal/commands/full/serve.go` (the deferred Close, its var and
  its comment), `internal/offline/offline.go` (the `Listener`'s field
  and the Close in `Listener.Close`), `internal/server/server.go`
  (the one helper, the three derivations, `Close`'s doc comment),
  `internal/server/routes_plugin.go` and `routes_analytics.go` (the two
  derivations move to the helper; no behaviour change), the ONE
  test-env comment, the `it_storage_ops_test.go:50` to `:51` cleanup
  comment (zone T's single edit).
- PRODUCTION BEHAVIOUR CHANGES, both the owner's ruling: a graceful
  stop of the full server (and of its worker-only role) now tears the
  plugin host and its processes down, writes the plugin plane's
  buffered lifecycle audit rows and describe bookings, ends the
  analytics forward loop, drains the tus completion pool and ends
  every loop, BEFORE the database closes; the stop can take up to 15 s
  longer in the wedged case (5 s tus + 10 s plugin/analytics, bounded
  and logged, the fix-env-planes-close bounds), a healthy stop adds
  milliseconds. The offline `report` and `tui` commands close their
  ephemeral server at exit (bounded the same way) instead of leaving
  its loops to die with the process against a closed database.
- No schema, no wire, no web change, no migration. No new job, no new
  setting.
- Docs: `docs-site/docs/self-hosting/` names graceful shutdown only
  if task 4's reading finds a page that does (read first; the
  deployment page's "stop the server" wording, if any, gains the
  bounded-teardown sentence).
