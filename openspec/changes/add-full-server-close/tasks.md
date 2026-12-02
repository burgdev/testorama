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

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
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
      R-E1 to R-E6). ZONE: none, a reading. ORACLE: the review record;
      `npx --no-install openspec validate add-full-server-close
      --strict` ends `Change 'add-full-server-close' is valid`.
- [ ] 1. THE RE-READ (zone: none, a reading; design 1). Every line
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
- [ ] 2. THE SERVER-SIDE HELPER AND THE THREE PLANES (zone S:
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
- [ ] 3. THE FULL SERVER'S STOP PATH (zone F:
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
- [ ] 4. THE OFFLINE LISTENER (zone O: `internal/offline/offline.go`,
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
- [ ] 5. THE TEST COMMENT (zone T: `internal/server/it_storage_ops_test.go`,
      the one comment at `:50` to `:51`). R-F5: rewritten to the new
      law; the cleanup's ORDER (cancel, then Close) unchanged; no
      other test file touched. ORACLE: `just testf '^Test(Roles|Storage)'
      ./internal/server` green; the diff is the comment alone.
- [ ] 6. THE DOCS SENTENCE (zone D: `docs-site/docs/self-hosting/`,
      read first). IF a page names the stop or shutdown of the full
      server, it gains one sentence: a stop closes the server's
      planes before the database (bounded: the HTTP shutdown's 10 s
      plus at most 15 s for the pool, the plugin host and the
      analytics loop, each bound logged); IF none does, the task's
      DONE note says so and no file is edited. ORACLE: the note names
      the page or the absence; `just _web-test` is not needed for a
      sentence (the master's `just check` covers the vocabulary gate).
      AMENDED in task 7's FIX ROUND 1: the sentence carries the 2 s
      telemetry flush, `-t 30` for the 27 s.
- [ ] 7. THE CODE REVIEW (sonnet, `review-high`, fresh context, against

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
      round, then a short re-read. ORACLE: the review record and, if
      fixes, the re-read's note.
- [ ] 8. THE MASTER LANDS (zone: strict pathspec, the files of tasks 2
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
      after. ORACLE: the committed tree green, the DONE note,
      `npx --no-install openspec validate add-full-server-close
      --strict` valid until the archive, `openspec archive` clean in
      the stated order.
