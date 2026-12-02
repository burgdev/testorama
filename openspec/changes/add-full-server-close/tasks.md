# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". The spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review (sonnet,
`review-high`: a production behaviour change in three binaries, the
lifecycle helper and a helper-process pin; the opus confirmation on
the stop-path order and the helper) follows the last implementation
task; fix-first verdicts get a fix round. Implementers never commit;
the master lands by strict pathspec and re-checks the committed tree.
Commands go through `just` (`just testf <Focus> <pkg>` for a focused
run, `just check` for the lane gate); raw `go test` is forbidden in a
lane. Every task names its ZONE (design section 3) and its ORACLE
(design section 2, R-F6). THE OWNER'S WORDS ARE THE WHY, carried
verbatim in `proposal.md` (rulings 2 and 5 of 2026-12-02: "Spec and
apply", "Do all this"): no further ruling is needed, and a deferred
item comes back BLOCKED with its wording. THE ORDER: zone S (task 2)
first, then F and O (tasks 3 and 4, independent of each other), T with
S (task 5), D last (task 6). SECURITY-CRITICAL SURFACES: none; the
change touches lifecycle and stop paths only, and the one invariant
to keep is the ORDER at every stop path: on a path that served, the
HTTP `Shutdown` first (it evaluates before the defers run), then the
defers in LIFO order, the config manager's stop and the OTel shutdown,
then the server's `Close`, then the database close (`mgr.Stop`, OTel,
`closeServer`, `d.Close`, `stop`: design R-F1 and the ADDED
requirement; the first draft's order here was wrong, review of record
item 3).
Vocabulary law: `testrun`/`testcase` (the gate's grep stays 0); the
word that means "to start" spelled l-a-u-n-c-h exists nowhere in this
change's text or code.

- [x] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
      section 2 (R-F1: the deferred call on every exit path over the
      explicit per-branch calls, and the OTel-shuts-down-first
      consequence; R-F2: the offline listener in scope; R-F3: the one
      helper and the releases at Close; R-F4: no wait for the three
      loops; R-F6: PIN A, PIN B, the offline pin, the Q-E5 pins and
      their mutants, PIN B's helper
      process; R-F7: the archive order) and section 5, and on the two
      requirements of the `server-ops` delta ("Server.Close settles the
      planes it owns", MODIFIED; "Every production stop path closes its
      server", ADDED). It re-reads the cited lines against the tree and
      the landed change's design (`fix-env-planes-close/design.md`,
      DONE (2026-12-02): APPROVED by the opus review and its re-review
      (`_work/briefs/spec-review-three-small.round2.md`).
      R-E1 to R-E6). ZONE: none, a reading. ORACLE: the review record;
      `npx --no-install openspec validate add-full-server-close
      --strict` ends `Change 'add-full-server-close' is valid`.
- [x] 1. THE RE-READ (zone: none, a reading; design 1). Every line
      reference of design 1 against the tree at the lane's head: the
      seven exit paths of `internal/commands/full/serve.go` after `:166`
      (the redirect-listener return included; the head's `serve.go`
      numbers sit four lower from `:253` on, the design's header says
      why) and the defers in registration order; the five derivations
      (`server.go:414`, `:508`, `:569`; `routes_plugin.go:184`;
      `routes_analytics.go:147`) and the two settle paths that release
      them; the nine test envs that supply a context and their
      cleanup order (eight cancel before `Close`, the serial pin's
      "jobsctx" subtest after); the offline callers' `onCleanup` registration
      order; the grep that no plane file imports `otel`. A drift is
      recorded in the DONE note with the new line; a drift that
      changes a RULING comes back as a question, never an edit of the
      spec. ORACLE: the note carries the table of paths and sites with
      the lane's line numbers; `just` runs nothing in this task.
      DONE (re-read at `9c9aa34a`, the clone `$HOME/.tmp-ci/fsc-clone`).
      EVERY CITED LINE'S CONTENT IS TRUE at the head; the drift is the
      pre-explained one. serve.go's exit paths after the construction
      (`:166`–`:169`): `:177` OTel init error; `:214` reconcile-interval
      parse error; `:238` the worker-only `<-ctx.Done(); return nil`;
      `:266` the listener bind error `return lerr` (design `:262`, +4);
      `:285` the redirect listener's `return fmt.Errorf(...)` (design
      `:281`, +4); `:313` the serve error (design `:309`, +4); `:321` the
      graceful stop `return httpSrv.Shutdown(shutdownCtx)`, its branch
      `:315`–`:321` (design `:311`–`:317`, +4). The four inserted lines
      are `:253`–`:256` (fix-lint-context's comment + `var listenCtx`).
      Defers in registration order: `stop()` `:78`, `d.Close()` `:92`,
      [the construction], the OTel shutdown's `defer` `:179` (the
      design's `:176` is the block's `if oerr != nil` line; the block is
      `:174`–`:181`), `mgr.Stop()` `:230`. `migrateDB` `:329` (design
      `:325`, +4). The derivations: `server.go:414`–`:417` (jobs; `:437`
      `s.imports.ctx = jobsCtx`), `:508`–`:511` (triage), `:569`–`:572`
      (tracker); `routes_plugin.go:184`–`:185`, settle `:249`–`:250`;
      `routes_analytics.go:147`–`:148`, settle `:206`–`:210`; the
      AfterFunc comment `routes_plugin.go:174`–`:176`; the reload guard
      `:577`–`:597`, `lifecycleEnded` `:769`. Close `:672`–`:721`, its
      doc `:651`–`:671` (the caller-owned-lifetime sentence `:662`–
      `:665`), `pluginCloseWait` `:649`, `tusCloseWait` tus.go `:551`.
      The nine envs: `it_plugins_test.go:196`–`:204`, `it_notify_test.go
      :282`–`:288`, `it_plugin_detectors_test.go:242` + `stopDetServer
      :280`–`:303`, `it_storage_ops_test.go:49`–`:55`, `it_tracker_test.go
      :150`–`:162`, `it_detectors_test.go:192`–`:201`, `it_triage_test.go
      :92`–`:104` and `:988`–`:996`, `env_planes_serial_test.go:55`–`:57`
      and `:108` — all true; eight cancel before Close, the ninth
      (`:56`, registered before the env) after. The offline callers:
      `report.go:114`, `tui_offline.go:69` (LIFO, untouched);
      `offline.go:382` the build, `:383`–`:385` the bind failure, `:394`
      –`:405` `Listener.Close`, `:354` the DB close; TWO ONE-LINE RANGE
      imprecisions, no content drift: the `Listener` struct is `:369`
      –`:373` (design `:368`–`:372`), `Scratch.Listen` `:377`–`:390`
      (design `:376`–`:392`), `Scratch.Close` `:348`–`:361` (design
      `:348`–`:360`). The otel grep: `grep -l otel` over the six plane
      files → zero. Also true: `manager.go:202`, `:205`, `:480`, `:488`;
      `config.go:880`–`:881`, `:568`–`:569`; `ops/jobs.go:215`–`:217`,
      `:220`; `triage/consumer.go:60`, `:66`–`:70`; `tracker/plane.go
      :194`; `cmd/testorama-srv/serve.go:169`, `:241`, `:248`;
      `it_plugin_detectors_test.go:257`–`:258`, `:290`–`:297`;
      `middleware_auth.go:34`–`:39`, `:44`–`:46`. NO RULING CHANGES.
      Outside the zones, named, not fixed: `it_triage_test.go:135`
      and `it_triage_signature_test.go:186` — `TestTriagePatternOverride
      OwnershipE2E` HANGS at HEAD in `client.Do` of `PUT .../pattern`
      (identical frame in a `git archive HEAD` extract; see task 2).
- [x] 2. THE SERVER-SIDE HELPER AND THE THREE PLANES (zone S:
      `internal/server/server.go`, `routes_plugin.go`,
      `routes_analytics.go`, `middleware_auth.go`, and the pins in
      `server_close_internal_test.go`). R-F3: the ONE helper
      `lifecycleCtx(caller) (ctx, release)` on `Server` (the five lines
      the plugin and analytics planes share); the two planes call it
      (no behaviour change: their settle paths call the returned
      `release` as they call `afterStop()` and `cancelRun()` today);
      the jobs registry (`server.go:414` to `:417`), the triage
      consumer (`:508` to `:511`) and the tracker plane (`:569` to
      `:572`) derive through it; the Server keeps the three derived
      contexts and their three releases, and `Close` calls the
      releases after its waits inside `closeOnce`
      (R-F3: those calls are what make the three contexts reliably done
      when `Close` returns); `Close` WAITS for nothing new (R-F4). `Close`'s doc
      comment (`server.go:662` to `:665`) rewritten: every plane ends
      on the server's own lifecycle, and a plane that takes a caller's
      context also ends with it; the three
      loops end at their next tick and are not waited for; the
      `Options.*Ctx` comments (`middleware_auth.go:34` to `:39`, `:44`
      to `:46`) say the same. THE PINS (R-F6): `TestServerCloseEndsCallerContextPlanes`
      (a server over `bootClosePinServer` with `JobsCtx`, `TriageCtx`
      and `TrackerCtx` and roles all; every derived context done after
      Close, the caller's three NOT; red under "the registry keeps
      `opts.JobsCtx` unchanged"), `TestServerStopEndsTheDerivedContexts`
      (the derived contexts read after `s.stop()` ALONE, an internal
      test with a bounded poll; red under "the helper's `AfterFunc`
      removed", the mutant `TestServerCloseEndsCallerContextPlanes`
      cannot see because `Close`'s releases cancel the three; the
      existing `TestServerCloseSettlesBufferedDescribes` is red there
      too through the plugin plane) and `TestServerCloseReleasesTheLoopContexts`
      (the three releases called by Close; red under "Close does not
      call the releases"), each green
      as written; the file's named-mutants header gains their entries.
      ORACLE: `just testf '^Test(ServerClose|ServerStop|Plugin|Notify|Detector|Analytics|FinishedEnvs|EveryTestEnv|ServeEnvOrder)'
      ./internal/server` green (the fix-env-planes-close oracle plus
      the three new pins), `-count=3` on the three new pins, no race; the
      three `TriageCtx`/`TrackerCtx` suites and the `Roles` suite green
      (`just testf '^Test(Tracker|Triage|JS|Roles)' ./internal/server`);
      the named mutants red with their logs; `just check` is the
      master's, after the review.
      DONE. THE HELPER `lifecycleCtx(caller) (ctx, release)` at
      `server.go:691` (the design's five lines verbatim); the Server
      keeps `jobsLifecycle`/`triageLifecycle`/`trackerLifecycle` +
      `loopReleases []func()` (`:221`–`:235`); the three planes derive
      through it (`:436`–`:438` jobs, `:533`–`:535` triage, `:597`–`:599`
      tracker); Close calls the releases after its waits inside
      `closeOnce` (`:781`–`:783`), waits for nothing new; Close's doc
      rewritten (`:701`–`:725`); the `Options.*Ctx` comments
      (`middleware_auth.go:34`–`:50`). The two planes call the helper
      (`routes_plugin.go:180`, `:243`; `routes_analytics.go:143`,
      `:203`): their two fields `cancelRun`+`afterStop` became ONE
      `release func()` (the settle paths call it where they called the
      two; no behaviour change). THE PINS (`server_close_internal_test.go`):
      `TestServerCloseEndsCallerContextPlanes` `:709`,
      `TestServerStopEndsTheDerivedContexts` `:744`,
      `TestServerCloseReleasesTheLoopContexts` `:776`, the boot helper
      `:680`, the header's entries `:40`–`:53`. GREEN: the oracle
      `^Test(ServerClose|ServerStop|Plugin|Notify|Detector|Analytics|
      FinishedEnvs|EveryTestEnv|ServeEnvOrder)` → `ok … 441.602s`
      (`$HOME/.tmp-ci/fsc-logs/02-oracle-server-close.log`; the HEAD
      baseline of the same pattern `ok … 548.029s`, `00-baseline-server-
      close.log`); the three pins `-count=3` under race → `ok … 60.377s`
      (`02-pins-new-count3.log`). THE MUTANTS, each red at its line:
      "the jobs registry keeps `opts.JobsCtx` unchanged" →
      `server_close_internal_test.go:723: the derived jobs context is
      alive after Close: the jobs plane keeps a caller-owned lifetime
      past Close` (`04-mutant-2a-jobs-keeps-caller-ctx.log`); "the
      helper's AfterFunc removed" → `:753: the derived triage context
      is still alive 5s after stop(): nothing but the helper's AfterFunc
      ends it here` AND the existing `TestServerCloseSettlesBuffered
      Describes` `:291: Close returned after 3.001s with the plugin
      plane unsettled: it gave up at the bound`, while
      `…EndsCallerContextPlanes` and `…ReleasesTheLoopContexts` stay
      green under it, as the design says (`04-mutant-2b-afterfunc-
      removed.log`); "Close does not call the releases" → `:788:
      release 0 ran 0 times under Close, want exactly 1: Close does not
      call the releases` (`04-mutant-2c-close-no-releases.log`). THE
      SECOND ORACLE `^Test(Tracker|Triage|JS|Roles)`: PRE-EXISTING RED AT
      HEAD on this machine, by A/B, not this change — (a) the 38-test
      parallel batch under `-race` saturates the box and the Triage
      `eventually` bounds expire en masse: HEAD `git archive 9c9aa34a`
      → 5 FAIL lines + timeout (`02e-baseline-HEAD-tracker-triage.log`),
      this tree → 9 FAIL lines + timeout (`02-oracle-tracker-triage.log`,
      taken while two debug runs of mine overlapped it); (b)
      `TestTriagePatternOverrideOwnershipE2E` HANGS at HEAD and here in
      the same frame (`it_triage_signature_test.go:186` → `client.Do`
      of `PUT …/pattern`), even with `-parallel=4` (`02f-…-parallel4.log`,
      0 FAIL lines + the hang). THE READING THAT HOLDS: the pattern
      with that one test skipped and `-parallel=4` is GREEN on this
      tree `ok … 144.697s` (`02g-oracle-tracker-triage-skip-hang.log`)
      and at HEAD `ok … 180.484s` (`02h-baseline-HEAD-skip-hang.log`).
      THE SPEC WAS SILENT ON: the two existing probes that read the
      plane's `afterStop` bool (`:223`, `:625` of the old file) — the
      helper's `release` has no bool, so `TestServerCloseAfterCaller
      CancelReturnsAtOnce` now calls `p.release()` (idempotence; its
      old probe was vacuous there: Close had already cancelled baseCtx,
      and `stop` reports false either way) and `TestServerCloseAnalytics
      BootRefusalSettlesAtBoot` reads `p.runCtx.Err() != nil` at boot
      (the cancel half of release, read BEFORE Close — a settle that
      closed `done` alone is still red); both green, their `done`
      readings untouched. Logs: `$HOME/.tmp-ci/fsc-logs/`.
- [x] 3. THE FULL SERVER'S STOP PATH (zone F:
      `internal/commands/full/serve.go` and its pins,
      `serve_stop_test.go` or the lane's name). R-F1: `defer
      closeServer(srv)` registered right after the construction
      (`:166` to `:169`), the package var defaulting to the real
      `Close` (the `migrateDB` precedent at `:325`), its comment
      naming the order at return (the manager's watcher and OTel,
      registered after it, run first; then the server's Close; then
      the database; then the signal context's stop) and the
      bounds (Shutdown 10 s + Close 15 s worst case); the
      `ctx.Done()` branch (`:311` to `:317`) unchanged otherwise (the
      Shutdown evaluates, then the defers run). THE PINS (R-F6): PIN A
      `TestServeClosesItsServerOnEveryExit` (in-process, booted through
      `TESTORAMA_DB` and `TESTORAMA_STORAGE`, R-F6's names: the
      reconcile-interval exit at `:212` to `:214`; the seam ran once,
      the plane settled at its return; red under the defer-removed
      mutant and under the branch-only shape) and PIN B
      `TestServeGracefulStopClosesItsServer` (the helper process: the
      marker after "serving on", exit 0 within 30 s and NOT a
      signal death (`ExitCode() == 0`; "never 143" is no reading, R-F6);
      red under the defer-removed mutant). ORACLE: `just testf
      '^TestServe' ./internal/commands/full` green, PIN B serial; the
      named mutants red with their logs; the vocabulary gate 0 on the
      diff; `just check` is the master's.
      DONE. `defer closeServer(srv)` at `serve.go:170`, right after the
      construction `:166`–`:169` (ONE line); the package var
      `closeServer` at `:353` with its order-and-bounds comment
      `:332`–`:352` (mgr.Stop, OTel, closeServer, d.Close, stop; Shutdown
      10 s + Close 15 s worst case); the `ctx.Done()` branch `:315`–`:321`
      unchanged. THE PINS (`serve_stop_test.go`, new): PIN A
      `TestServeClosesItsServerOnEveryExit` `:66` — the boot through
      `TESTORAMA_DB`/`TESTORAMA_STORAGE` (`serveStopBoot`, `:41`),
      `TESTORAMA_RECONCILE_INTERVAL=not-a-duration`, the seam records the
      server, calls the real Close and reads `WaitPluginTeardown` at
      its return; PIN B `TestServeGracefulStopClosesItsServer` `:201`
      with the helper `TestServeStopHelper` `:120` (self re-exec via
      `os.Executable()`, `-test.run=^TestServeStopHelper$`,
      `TESTORAMA_SERVE_STOP_HELPER=1`), the marker `closeServer: called`
      after "serving on", exit 0 within 30 s, `ExitCode() == -1` read
      as a signal death, the child killed by a `t.Cleanup` (its exit
      tracked by a `done` channel closed after `Wait`); serial, no
      `t.Parallel`. GREEN: `just testf '^TestServe' ./internal/commands/
      full` → `ok … 15.402s` and on the final file `ok … 14.534s`
      (`07-oracle-serve.log`); the two pins `-count=3` → `ok … 55.421s`
      (`07b-pins-serve-count3.log`). THE MUTANTS: "the defer removed"
      → PIN A `serve_stop_test.go:98: closeServer ran 0 times (servers
      []), want exactly once with the server Serve built` AND PIN B
      `:259: closeServer never ran on the graceful stop: no "closeServer:
      called" line` — the child exited 0 with its planes alive
      (`05-mutant-3a-defer-removed.log`); "the branch-only shape"
      (`closeServer(srv)` in the `ctx.Done()` and worker-only branches
      alone) → PIN A red at `:98`, PIN B GREEN: the shapes are told apart
      (`05-mutant-3b-branch-only.log`). The vocabulary gate on the diff:
      0 (`git diff` and the new file, grepped case-insensitively for the
      L-word → 0 and 0). GOSEC,
      the baseline's `write` refused a rise (50 vs 47): the test dirs
      are `0o750` (G301) and the self re-exec carries
      `//nolint:gosec // the test binary re-executes itself
      (os.Executable): the helper-process pattern, no untrusted input`
      (G204; the `plugins/junit/junit_test.go:319` precedent) — the
      baseline's counts are back to the committed 1618/161.
      AMENDED in the fix round (task 7's FIX ROUND 1: the review of
      record's items 1, 3 and 4): the bounds read the Shutdown's 10 s,
      then the OTel flush's 2 s (`otelShutdownWait`, when OTel is on),
      then Close's 15 s — 27 s, the folded spec's number; PIN B's body
      is the helper `serveStopPin(t, extraEnv, stopBound)` (`:205`),
      run by PIN B (`:297`, OTel off, the 30 s bound) and by PIN B's
      second run `TestServeGracefulStopBoundsTheTelemetryFlush` (`:316`,
      `TESTORAMA_OTEL=otel://127.0.0.1:1`, a 5 s stop bound); the boot
      wait names a child that died instead of waiting it out (`:247`–`:248`,
      the `<-done` case); the gosec directive carries the rule id, the
      fact and the ruling (`:220`, fix-lint-gosec 3.1's form).
- [x] 4. THE OFFLINE LISTENER (zone O: `internal/offline/offline.go`,
      `offline_test.go`). R-F2: the `Listener` carries the Testorama
      server; `Listener.Close` closes it after the `http.Server`'s
      Shutdown and before the socket closes; the doc comment says so.
      THE BIND FAILURE (R-F2, review of record item 4): `Listen`
      (`offline.go:383` to `:385`) returns on a `net.Listen` error
      today with the server it built at `:382` unclosed; it builds the
      server after `net.Listen` succeeds (the preferred shape: no
      server exists on the failure), or closes it on that return.
      THE PIN: `TestListenerCloseSettlesItsServer` (`Listen`, `Close`,
      `<-ln.server.WaitPluginTeardown()` within the bound); red under
      the Close-line-removed mutant, green as written. The two
      callers' LIFO (`report.go:114`, `tui_offline.go:69`) is READ and
      recorded, not edited. ORACLE: `just testf '^Test' ./internal/offline`
      green; the mutant red with its log.
      DONE. `Listener` carries the Testorama server (`offline.go:378`,
      `server *server.Server`; the `http.Server` field renamed `hs`);
      `Listen` `:387`–`:404` BINDS FIRST (`net.Listen` `:392`, then
      `server.New` `:396`: the preferred shape — no server exists on the
      failure); `Listener.Close` `:410`–`:425`: the `http.Server`'s
      Shutdown, then `l.server.Close()` `:417`, then the socket `:421`;
      the doc comments say so. THE PIN `TestListenerCloseSettlesItsServer`
      (`offline_test.go:246`): `Listen`, `Close`, then
      `<-ln.server.WaitPluginTeardown()` within 2 s, the socket closed.
      GREEN: `just testf '^Test' ./internal/offline` → `ok … 53.313s`
      (`07-oracle-offline.log`; the HEAD baseline `ok … 49.968s`,
      `00-baseline-offline.log`). THE MUTANT "the Close line removed" →
      `offline_test.go:262: the Testorama server's plugin plane is
      unsettled 2 s after Listener.Close: Close did not close the server`
      (`06-mutant-4-close-line-removed.log`). THE TWO CALLERS read and
      recorded, untouched: `report.go:114` and `tui_offline.go:69`, both
      `guard.onCleanup(func() { _ = ln.Close() }) // LIFO: closes before
      scratch`, so the planes settle before `Scratch.Close` closes the DB
      (`:354`). FOUND IN THE ZONE, FIXED, RECORDED FOR THE REVIEW: the
      pin's first green run failed at `close: close tcp …: use of closed
      network connection` — `http.Server.Shutdown` already closes the
      listener, so `l.ln.Close()` after it returned `net.ErrClosed` on
      EVERY graceful close, and every caller ignored the error
      (`_ = ln.Close()`); the pin is the first reader. The fix is one
      condition at `:421` (`!errors.Is(cerr, net.ErrClosed)`): the
      listener's second close is the idempotent case, not an error; the
      callers' contract widens from "an error nobody read" to nil.
- [x] 5. THE TEST COMMENT (zone T: `internal/server/it_storage_ops_test.go`,
      the one comment at `:50` to `:51`). R-F5: rewritten to the new
      law; the cleanup's ORDER (cancel, then Close) unchanged; no
      other test file touched. ORACLE: `just testf '^Test(Roles|Storage)'
      ./internal/server` green; the diff is the comment alone.
      DONE. The one comment at `it_storage_ops_test.go:50`–`:58`
      rewritten to the new law ("Close ends the jobs registry's DERIVED
      context too … the cancel first is still the lawful order"); the
      cleanup `t.Cleanup(func() { cancel(); srv.Close() })` `:59`
      unchanged. The diff of the file is comment lines only
      (`git diff` shows `//` lines). GREEN: `just testf
      '^Test(Roles|Storage)' ./internal/server` → `ok … 63.208s`
      (`07-oracle-roles-storage.log`).
- [x] 6. THE DOCS SENTENCE (zone D: `docs-site/docs/self-hosting/`,
      read first). IF a page names the stop or shutdown of the full
      server, it gains one sentence: a stop closes the server's
      planes before the database (bounded: the HTTP shutdown's 10 s
      plus at most 15 s for the pool, the plugin host and the
      analytics loop, each bound logged); IF none does, the task's
      DONE note says so and no file is edited. ORACLE: the note names
      the page or the absence; `just _web-test` is not needed for a
      sentence (the master's `just check` covers the vocabulary gate).
      DONE. READ FIRST: two pages name the stop of the full server,
      `docker stop testorama` — `self-hosting/database-storage.md:66`
      ("Back up": "stop, copy, start") and `self-hosting/upgrade.md:11`.
      ONE page gains ONE sentence: `database-storage.md:72`–`:76`, after
      the console block — "A stop is clean and bounded — the HTTP
      listener shuts down first (10 s at most), then the server's planes
      (the tus upload pool, the plugin host and the analytics loop)
      close against the still-open database (15 s at most, each bound
      logged when crossed), and only then the database itself — so give
      `docker stop` the worst case (`-t 30`), not its 10 s default."
      (Docker's default stop grace is 10 s; the worst case is 25 s, so
      the sentence names the operator's knob too). `upgrade.md` is not
      edited (one sentence, one page; named here for the review).
- [x] 7. THE CODE REVIEW (sonnet, `review-high`, fresh context, against

      THE TIER RAISED TO OPUS by the master (the server's lifecycle). THE
      REVIEW OF RECORD (opus, review-high; the record
      `_work/briefs/code-review-full-server-close.round1.md`):
      FIX-FIRST on two blocking items, THE SPEC FOLDED FIRST by the
      master in the reviewer's words (7593b608): (1) the OTel flush ran
      before Close UNBOUNDED (measured +10.0 s with an unreachable
      collector: a default `docker stop` would kill the process before
      `closeServer` runs): R-F1's OTel bullet, the worst case 25 s to
      27 s and the delta's bound amended, a scenario added; the lane's
      fix round bounds the flush with `otelShutdownWait` (2 s) and pins
      it (PIN B's helper under `TESTORAMA_OTEL=otel://127.0.0.1:1` with
      a 5 s stop bound, red today at 11.09 s); (2) the adapted probe in
      `TestServerCloseAfterCallerCancelReturnsAtOnce` could not fail
      (green with the plugin settle's release removed): read through a
      counting wrapper installed before the cancel; the two
      non-blocking items ride along (PIN B's boot wait ignores a child
      that died; the gosec directive's form at `serve_stop_test.go:214`).
      the diff of tasks 2 to 6 and this spec; the opus confirmation on
      two items: the stop-path ORDER at every exit path of `Serve` and
      the offline listener, and the helper's ownership). It reads: the
      defer's placement (at the construction, so every later-registered
      defer, `mgr.Stop` and OTel, runs before it and the database's
      after it), that `:317`'s Shutdown evaluates before the defers,
      that no exit path after `:166` is left unclosed, the
      OTel-first consequence (no span from Close),
      the helper's ownership (no leak of the `AfterFunc` or the cancel;
      the caller's context never cancelled; the releases idempotent;
      no double close), that Close waits for nothing new, that the
      nine context sites' cleanup order is untouched (the serial pin's
      subtest cancels after `Close`, as it does today), that the one
      comment rewrite changed no code, that `Listen` leaves no server
      unclosed on its bind failure (the bind before the build, or the
      Close on that return: R-F2), that PIN B's child cannot
      outlive a failed test (a `t.Cleanup` kill), that the zones hold
      (no file outside S, F, O, T, D). Fix-first verdicts get a fix
      DONE (2026-12-02, opus review-high; the records
      `_work/briefs/code-review-full-server-close.round1.md` and
      `.round2.md`): round 1 FIX-FIRST on two blocking items (the
      unbounded OTel flush measured at +10 s; the probe that could not
      fail), the SPEC FOLDED FIRST (7593b608), the lane's fix round at
      71482001 (the OTel pin RED at 11.04 s and GREEN at 3.05 s, stable
      at count=3; the probe's mutant red); round 2: THE CODE APPROVED AS
      DELIVERED, the one item the master's fold (36859df0: the two
      probes' reads, the ErrClosed filter in R-F2, PIN B's second run
      named, task 6 amended); the margin measured at about 1.95 s of
      slack (3.0 s of the 3.05 s are timers), so the pin is not
      load-sensitive; the fresh-cache lint difference EMPTY both ways
      against the lane's base, none of the 13 red keys this change's.
      round, then a short re-read. ORACLE: the review record and, if
      fixes, the re-read's note.
      FIX ROUND 1 (the lane; the four items in the reviewer's words; logs
      `$HOME/.tmp-ci/fsc-logs/10-…` to `33-…`): (1) THE OTEL FLUSH
      BOUNDED — `otelShutdownWait = 2 * time.Second` beside `closeServer`
      (`serve.go:363`–`:368`), the deferred shutdown on
      `context.WithTimeout(context.Background(), otelShutdownWait)` with
      the reviewer's comment (`:180`–`:187`), the `closeServer` comment's
      Bounded sentence (Shutdown 10 s, OTel 2 s, Close 15 s;
      `:357`–`:360`), the docs sentence carrying the 2 s flush
      (`database-storage.md:72`–`:78`; `-t 30` for the 27 s). THE PIN
      RED FIRST: `TestServeGracefulStopBoundsTheTelemetryFlush`
      (`serve_stop_test.go:316`), PIN B's helper `serveStopPin` run a
      second time under `TESTORAMA_OTEL=otel://127.0.0.1:1` with a 5 s
      stop bound — RED at the unfixed tree `serve_stop_test.go:317: the
      helper took 11.041647077s from SIGTERM to exit, over its 5s stop
      bound (exit 0)` (`10-fix1-otel-pin-RED.log`), GREEN after
      `serve_stop_test.go:317: SIGTERM to exit: 3.05430061s (the stop
      bound: 5s)` (`11-fix1-otel-pin-GREEN.log`), `-count=3` 3.05 / 3.04
      / 3.04 s, `ok 25.140s` (`11b-…`). (2) THE PROBE MADE ABLE TO FAIL —
      the counting wrapper of `p.release` installed before the cancel
      (`server_close_internal_test.go:233`–`:235`), the tail polls it
      and wants exactly 1 (`:255`–`:266`), the mutant in the header
      (`:56`–`:63`); MUTANT "the plugin settle's `p.release()` removed"
      (`routes_plugin.go:243`) → RED `server_close_internal_test.go:264:
      the settled plane ran its release 0 times, want exactly 1: the
      derivation was not released at settle`
      (`12-fix1-mutant-settle-skips-release.log`); restored → GREEN
      `-count=3` `ok 22.907s` (`13-fix1-probe-green.log`). (3) PIN B's
      boot wait names a child that died (`serve_stop_test.go:247`–`:248`).
      (4) The gosec directive in fix-lint-gosec 3.1's form (`:220`).
      THE GATES: `just build` ✓ (`20-…`), `just vet` ✓ (`21-…`), gofmt
      clean (`22-…`), the six pins `-count=3` — PIN A + PIN B `ok
      41.344s` (`23-…`), the offline pin `ok 22.987s` (`24-…`), the three
      Q-E5 pins `ok 67.720s` (`25-…`) —, `^TestServe` `ok 20.495s`
      (`26-…`); THE LINT ON A FRESH CACHE (`GOLANGCI_LINT_CACHE` on an
      empty dir, a scratch copy of the baseline as `LINT_BASELINE`): the
      final tree RED on 13 keys (`31-…`), THE SAME 13 as the base
      reading (the clone's HEAD `5d8e137d`, this round's files stashed;
      `30-…`), the set difference of the two runs' findings (line
      numbers stripped) EMPTY both ways: the eleven "fell without the
      file being lowered" keys of `internal/importfmt`, `internal/triage`
      and the two plugin examples — the master's fix-lint-mechanical
      wave 3 (`3064a196`), whose baseline commit is deferred — and the
      two contextcheck keys (`internal/server` counted 7 / recorded 1,
      `internal/triage` 50 / 48: the fresh-cache spec's concealment; the
      reviewer's seven lines, none on a file this change edits). The
      `internal/ingest gosec counted 105, recorded 68` of the first
      reading (`27-…`, the reviewer's too) is the G701 variance the
      lint-cache spec rules: in this A/B it showed on one lane run and
      on no base run, as 37 `internal/ingest` G701 and nothing else
      (ingest untouched). The ONE key that was this round's —
      `internal/commands/full errcheck: counted 1, recorded 0 (new
      key)`, the bound branch's `<-exited` discarding its error (`27-…`)
      — is fixed (the exit bound and named in the message) and absent
      from `31-…`. The vocabulary gate `OK — 3036 files` (`28-…`), the
      L-word 0 in the added lines; `openspec validate --strict` valid
      (`29-…`); the server-close oracle `^Test(ServerClose|ServerStop|
      Plugin|Notify|Detector|Analytics|FinishedEnvs|EveryTestEnv|
      ServeEnvOrder)` `ok 447.679s` (`33-…`).
- [x] 8. THE MASTER LANDS (zone: strict pathspec, the files of tasks 2
      to 6 and this change's directory, nothing else). `just check` on
      the working tree; commit; the committed tree re-checked (the
      pipeline's check, commit, review, check, commit). THE ARCHIVE
      ORDER (R-F7): fix-env-planes-close is archived FIRST (its two
      ADDED deltas folded into `server-ops` and `test-harness`), THEN
      this change (its MODIFIED requirement lands on the freshly folded
      "Server.Close settles the planes it owns", its ADDED beside it);
      the ledger's Q-E4 and Q-E5 lines are closed with the commit. The
      DONE note carries: the committed tree's pins (PIN A, PIN B, the
      offline pin, the three Q-E5 pins) and the mutants' reds, the
      before (the server never closed at `Serve`'s return) and the
      DONE (2026-12-02): `fix-env-planes-close` archived FIRST (68f3c191);
      the lane's two code commits applied by pathspec from
      `$HOME/.tmp-ci/fsc-clone` (round 0 3b6a8114, the fix 71482001: 17
      files, +800/-157) onto 68f3c191; the pins on the working tree and
      on the committed tree in the landing's log; the ledger's line
      closed in the consecutive commit; the archive after.
      after. ORACLE: the committed tree green, the DONE note,
      `npx --no-install openspec validate add-full-server-close
      --strict` valid until the archive, `openspec archive` clean in
      the stated order.
