# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows each
wave's implementation (OPUS on every product file, the advice's tier for
L4, because each fix is a judgment about a lifetime; SONNET on the test
files this change adds); fix-first verdicts get a fix round; UX work gets
no UI review here (no UI file is touched). Implementers never commit;
the master lands by strict pathspec and re-checks the committed tree.
Commands go through `just`. Every task names its ZONE (design 4) and
its ORACLE (design 7). A BEFORE red is recorded, never asserted: its log
lands under `$TMPDIR` with this change's prefix (`flx-`), never a bare
`/tmp` name. THE LANE'S ROUTE (design 6): the committed
`scripts/lint-baseline.txt` is copied to
`$TMPDIR/fix-lint-context-baseline.txt` at the lane's start, the copy is
lowered with `LINT_BASELINE=$TMPDIR/fix-lint-context-baseline.txt bash
scripts/lint-baseline.sh write` on the lane's tree, the lane's lint leg
is read with the same `LINT_BASELINE`, and the copy's diff is the task
note's evidence; the lane never edits the committed file. THE ORDER
(design 5): wave 1 Z1 (Z2 reads zero at birth), wave 2 Z3 (Z4 reads
zero), wave 3 Z5 with Z6, wave 4 Z7 alone; two lanes at a time in
different zones, each in its own worktree; the classes visit a zone in
the order L2, L3, L4, L5, so each of this change's lanes starts when
L3's lane has left its zone. (THE MASTER'S NOTE, 2026-12-01: WAVE 1
STARTED OUT OF THAT ORDER, L4 before L2 and L3 on Z1, because the lane
gate's lint leg read RED at HEAD on this class's own key
(`internal/server contextcheck 18 against 16`, two latent chains lane
B's Go sub-zone made reachable, FOLLOWUPS 2026-12-01) and the key had
to be paid before any other class's lane could read its gate on the
package; NO lane held Z1 at the moment (the one-owner law kept), the
BOX free (the race battery's measurement landed, the fixture's readings
not begun); mechanical's and resources' Z1 lanes therefore rebase on
THIS wave's landing and read their findings on the born JSON against
the tree as it stands, tus.go shared by all four classes as their
designs already say.) THE START AGAINST THE WORK IN FLIGHT:
THE BOX IS A STANDING CONDITION: no lane runs lint or a test until the
master records the box free (the race battery's `RACE_P` measurement
and the template fixture's readings are what puts it there); the box
was lifted on 2026-11-30, and a later measurement puts it back until
the master records it free again; the anatomy's P lane and the
sweep's lanes hold web test files only, so no file here, but the box
until then. The product-file findings of a zone may start
once task 0 is approved and L3 has left it; no test file is touched for
the two linters (R-L3), so the template fixture's lanes block no
finding here; the tests this change adds are new files or additions to
a package's own test files and never edit the fixture's named files
(`internal/auth`: zone A is `store_test.go` plus the new
`dbtemplate_main_test.go` exactly, while `middleware_test.go`,
`oidc_rs_test.go` and `sessions_bearer_test.go` follow `testDB` and are
not edited; `internal/triage`: `consumer_test.go`, `defects_test.go`,
`ingest_stamp_test.go`, `fingerprint_backfill_test.go`, `plugindetector_main_test.go`);
`add-retriage-hold-point` owns `internal/triage/retriage.go` when its
lane opens (task 3 takes that file only when no lane holds it, else
defers its four findings to task 6); a cross-zone edit (R-LC-8: the
drop is in another package, traced on the lane's own JSON) is taken
only where no open lane holds the file AND no lint lane of any class
holds the file's zone (else task 6, the zone named), the master
confirming at the dispatch. A finding a lane reads as a
product fault is BLOCKED with the finding in its task note and routed
(the proposal's Open questions); the opus review rules the six files
the advice names. THE LINT FORM WITH A DASH may be quoted only inside
backticks, and is better described.

- [x] 0. THE OPUS SPEC REVIEW (the fallback reviewer first while the
      Claude quota is out, the OPUS review of record once
      it returns, 23:00 Europe/Zurich, against the same brief). The
      review rules on design 3 (R-LC-1 to R-LC-6: the thread, the
      detach with its two shapes (post-response work under
      `WithoutCancel`; long-running work under the root context where
      the service has one, never immortal and never a root this change
      adds) and its stored-context clause (a registry's stored context
      is never request-derived: suppressed naming the storage), the
      shutdown path, the context-carrying APIs with the opener's and the
      plugin process's exceptions, the store
      method), on the six files the advice names and their
      readings (design 1 and 3), design 4 (the zone rulings, R-LC-7),
      design 5 and 6 (the order, the route, R-LC-8's two conditions),
      the delta in `security` ("Hardened static analysis": the R-L3
      clause's context discipline, standing on `fix-lint-resources`
      (L3)'s archived letter) and the owner's
      delegation carried verbatim in the proposal; its verdict is folded
      into design.md. Review tier of the code review: opus on product
      files, sonnet on the added tests, per wave. ORACLE: the review
      record; `npx --no-install openspec validate fix-lint-context
      --strict` ends `Change 'fix-lint-context' is valid`.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being out,
      a GLM reviewer took the brief; FIX-FIRST, eight items, folded in one
      round, the first the one that would have written a defect: the job
      registry STORES the context it is given as the loop's lifetime, so
      the ruled detach would have parked a requester's principal on a job
      for the server's life; the four route lines keep the server's root
      under a scoped suppression naming the storage, and the letter says
      so. A re-review found every item folded and one the parallel rounds
      could not see: this delta still carried the resources class's close
      form from before its own fix; rebuilt on the LANDED letter, the
      diff two hunks, the master's own count the same.

      (THE OPUS REVIEW OF RECORD, 2026-11-30, after the quota returned:
      every count matched the JSON to the finding, the zones
      file-disjoint, the rulings lawful as written (the detach with
      WithoutCancel, the stored-job ruling against EnsureJob, the
      shutdown path, the opener detach, the comma-list directives, the
      baseline route). FIX-FIRST on eight items, folded by a GLM round
      with every citation verified at HEAD: the store interface that
      does not exist (a sibling method on the concrete KeyStore pays the
      finding without touching a test); the touch before any principal
      is attached; the plugin supervisor's false premise (a scoped
      suppression, not a thread); the letter's scope parenthetical moved
      to its ruling and the lifecycle-owned child clause added; the
      retriage kick's risk written; three rulings folded so the lanes do
      not wait (bridge.go, oneshot.go, run.go, facts.go); the archive
      order gated on the resources class; the stale box and the fixture
      list. The master folded the round's leftovers: the detach premise
      qualified at the touch site; the clause extended to a
      lifecycle-ended goroutine; the EnsureJob ruling recorded lawful;
      the two unrated sites (custom_backfill.go:101, offline.go:213) the
      lane's to rule with their mutants. A fresh opus re-review of the fold was taken (2026-11-30, replicated-cerf: FIX-FIRST on six small items, folded; the fallback confirmed the fold; THE OPUS CONFIRMATION OF THE THIRD ROUND, 2026-11-30 09:00: CONTEXT and GOSEC both APPROVED, every item read as folded, no duplicated sentence in either change, the chained letter equal, the spec debt of this change CLOSED.)
- [x] 1. WAVE 1, Z1 (`internal/server` product files; Z2's zero
      recorded; design 4.1 and 4.2). ZONE Z1 (16 findings, 9 files):
      `routes_plugin.go:398`, `:1050`, `:1074` (threads),
      `routes_reports.go:420`, `:464`, `:614` (a non-inherited new
      context: traced on the lane's own JSON before any edit, the
      package named, R-LC-8 on that package's zone, the files named in
      the note if taken here), `routes_remoteimport.go:615` and
      `routes_schedules.go:604` (`EnsureJob(s.imports.ctx, ...)`: the
      stored job context, kept and suppressed, never detached) with
      `:630` and `:625` (the rooted run's goroutines, suppressed with
      the same reason; G118 on the lines named as L5's), `tus.go:1223`
      and `:1237` (the context forwarded), `middleware_orgurl.go:379`
      (one derivation, the second line gone), `routes_notify.go:228`
      (the deliverer's lifetime: the root context explicit or the
      suppression naming it), `routes_oidc.go:288` (the closure takes
      `ctx`), `routes_query.go:934` (the export job's
      `context.WithoutCancel(r.Context())`, the hand-attached principal
      replaced, the comment kept and completed). THE TESTS: M-C2 and
      M-C3 for the export job's detach (its run sees the requester's
      principal after the response), M-C4 where a thread reaches a query
      (or the stated reason). ZONE Z2: the recorded zero (the lane's JSON and the copy).
      ORACLE: M-C1 (Z1 by file; the key `internal/server contextcheck`
      reads zero on the copy); M-C2, M-C3, M-C4; M-C7; M-C8; M-C9
      (`just testf` for the touched families; the server battery at the
      landing); the evidence diff per key with both numbers. REVIEW:
      OPUS on the product files (the six named files of this zone:
      `routes_oidc.go`, `tus.go`; `bridge.go` is Z7's), sonnet on the
      added tests.

      (DONE 2026-12-01, on a clone of `24420fc5` (the parent
      `5139e546` plus one ledger commit; no product file differs), in the
      one lane commit this note rides in. THE COUNT: 18, the spec's 16
      plus the master's two (lane B's Go sub-zone made the chains
      reachable); the lines below are HEAD's where the spec's moved:
      `routes_plugin.go` `:398` is `:462`, `:1050` is `:1156`, `:1074` is
      `:1180`. THE ORACLE
      LINES, both recorded: BEFORE `lint-baseline: RED: internal/server
      contextcheck: counted 18, recorded 16` (`$TMPDIR/flx-lint-before.log`,
      the committed file on a pristine `git archive` extract of HEAD);
      AFTER `lint-baseline: green: 2472 findings in 193 keys, none above
      the baseline (/home/tobias/.tmp-ci/fix-lint-context-baseline.txt,
      2026-12-01)` (`$TMPDIR/flx-lint-after.log`). THE EVIDENCE DIFF (the
      copy against the committed file, one line): `internal/server
      contextcheck 16` -> `1`; `write` on the lane's tree refused
      nothing (`flx-write.log`: 2472 = 2489 minus 17); no other key
      moved, no gosec key lowered by the cross-class lines (G118 stays
      on `routes_remoteimport.go:639` and `routes_schedules.go:633`, L5's,
      named); `Report.Warnings` empty; no nolintlint finding in the zone
      (every directive specific, explained and used). THE KEY READS ONE,
      NOT ZERO: 17 of 18 paid; the eighteenth is R-LC-8's residue, below.

      THE SEVENTEEN, by HEAD line. THREADS (R-LC-1): `routes_plugin.go:462`
      `s.detachRuntime(watchCtx, rt)` -> `detachRuntime(ctx, rt)` ->
      `stopRuntime(ctx, rt)`; the teardown runs after the context that
      triggered it died (the lifecycle ended, or a rebuild swapped the
      generation out), so inside `stopRuntime` it takes the DETACH's
      cleanup form ruled for `bridge.go:153` and `oneshot.go:152`:
      `context.WithTimeout(context.WithoutCancel(ctx), 30s)`, the same
      budget, a fix with the same semantics (a threaded `watchCtx` alone
      would have ended the drain and the graceful stop at once: the
      product fault the design warns of, not taken); `routes_plugin.go:1156`,
      `:1180` `buildPluginViews(ctx, rt, tokens)`, `tokens.List(ctx)`, the
      two handlers pass `r.Context()`; `routes_oidc.go:288` `fail :=
      func(ctx, reason)`, the nine call sites pass `r.Context()` (the
      lifetime unchanged: the closure read `r.Context()` before);
      `tus.go:1223`, `:1237` `Enabled(ctx)` and `Handle(ctx)` forward the
      context tusd hands in (the `_` becomes `ctx`);
      `middleware_orgurl.go:379` ONE derivation
      `r.Clone(auth.WithOrg(withURLOrg(r.Context(), res.OrgID), res.OrgID))`,
      the second `WithContext` gone (the code now says what its comment
      said). THE DETACH (R-LC-2): `routes_query.go:934` `jobCtx :=
      context.WithoutCancel(r.Context())`, the hand-attached principal
      replaced, the comment kept and completed (the request's values ride
      the job, the cancellation alone is dropped). THE STORED LIFETIME
      (R-LC-2, suppressed, never detached, the design's own directive on
      each line): `routes_remoteimport.go:615`, `:630`,
      `routes_schedules.go:604`, `:625`, all four keeping `s.imports.ctx`.

      THE THREE `routes_reports.go` LINES (`:420`, `:464`, `:614`), THE
      TRACE: the lane's own JSON names NO package: the "non-inherited
      new context" is `r.Context()` on the request `viewerProjectGate`
      RETURNED (`r, ok = s.viewerProjectGate(w, r, va, project)`, the
      gate's `r.WithContext(auth.WithOrg(..., org))` at `:266` and
      `:294`, both derived from this request's own `r.Context()`), which
      contextcheck's request-following does not traverse through a call's
      result (its `getHttpReqCtx` follows the parameter, phis, loads and
      stores only): an inheritance the linter cannot see, in correct code,
      not a drop in any package, so R-LC-8 names nothing. THE RULING
      (the spec silent on a trace that lands in no package; recorded for
      the review): the thread made visible IN Z1, same semantics.
      `viewerProjectGate(ctx, w, r, va, project) (context.Context, bool)`
      takes the request's context first and returns the derived one
      (`auth.WithOrg(ctx, org)` / `auth.WithOrg(auth.WithPrincipal(ctx, p),
      org)`); each of the three callers does `ctx, ok :=
      s.viewerProjectGate(r.Context(), ...)`, then `r = r.WithContext(ctx)`
      (the sub-handlers keep reading the re-parented request), and the
      three reported sites pass `ctx` (`ReportArtifact(ctx, testRun)`
      twice, `ResultSnapshotFor(ctx, ...)`). The values below the gate
      are the same as before (the principal, the org, the request's
      cancellation); `viewerAuthenticate`'s contract line updated.

      `routes_notify.go:228` (`dispatcherFor(rt)`), THE PREMISE CORRECTED:
      the goroutine (`dispatcherFor$1`) is in THIS file (`:184`), not
      inside `internal/plugin`, and it is the PREVIOUS host generation's
      bounded drain on a swap (`old.Stop`), not a deliverer living for the
      server's life; no Z7 file is entered. THE RULING: a thread plus the
      detach's cleanup form, both in Z1: `dispatcherFor(ctx, rt)`,
      `Deliver` passes `ctx`, the drain runs under
      `context.WithTimeout(context.WithoutCancel(ctx),
      plugin.DefaultEventDrainTimeout)`: the delivery that found the swap
      must not cut the in-flight deliveries short, the budget is the same.

      THE MASTER'S TWO ADDITIONS. `routes_query.go:954` (HEAD; `:957`
      after): "Function `NewExportJob->NewExportJob$1` should pass the
      context parameter" VERIFIED: `WithoutCancel(r.Context())` pays `:934`
      alone; `$1` is `internal/query`'s OWN closure
      (`service.go:2890-2891`: `write(context.Background(), &j.buf)`, the
      job runner's bare context, Z4), reached through the call at `:954`
      whatever the server passes. RULING: the scoped suppression on the
      reported line, of `routes_notify.go:228`'s precedent (the lifetime
      named where the line is reported, when the cross-zone thread is not
      taken): the export job outlives the request (R-LC-2), its writer
      runs on `jobCtx` and never reads the runner's bare context. THE
      RESIDUE (task 6, Z4 named): `NewExportJob(ctx, ...)` ->
      `createExport` -> `write(ctx, &j.buf)`, after which the server
      passes `jobCtx` explicitly, the closure uses its `ctx`, and the
      directive goes (nolintlint flags it unused the moment it is).
      `routes_plugin.go:1270` (HEAD; `:1283` after): "Function
      `ResetPluginProducer->resetPluginProducerRecords->breakerClose`
      should pass the context parameter". RULING: the THREAD is the right
      lifetime (the enable's `detector.breaker.reset` rows are the
      operator's action, written before the handler returns, like the
      `plugin.enable` row on the next line, already under `r.Context()`);
      the drop is `breakerClose`'s `context.Background()`
      (`internal/triage/breaker.go:137`, reached through
      `plugindetector.go:348` -> `:315` -> `:333`), Z5, the SAME callee
      Z5's own `breaker.go:82` finding threads; R-LC-8's cross-zone edit
      was not confirmed at the dispatch, so the line is THE RESIDUE (task
      6, Z5 named), left visible (the key's 1): no suppression, because
      the lifetime at that line is the request's and a directive would
      name a lifetime the code does not have. The thread for task 6:
      `ResetPluginProducer(ctx, pluginID)` -> `resetPluginProducerRecords(ctx,
      producer, path)` -> `breakerClose(ctx, org, producer, path)`;
      `breakerBlocks` passes its `ctx` at `:82` (Z5's finding paid with
      it); the four `plugindetector_records_test.go` call sites follow the
      signature (a package's own test file, compile-forced).

      ZONE Z2: the recorded zero (the lane's JSON holds no `contextcheck`
      or `noctx` finding in any `internal/server` test file; the copy
      carries no such key). THE FILES TOUCHED: `internal/server/
      routes_plugin.go`, `routes_query.go`, `routes_reports.go`,
      `routes_notify.go`, `routes_oidc.go`, `routes_remoteimport.go`,
      `routes_schedules.go`, `tus.go`, `middleware_orgurl.go` (nine
      product files) and the NEW `internal/server/context_threads_test.go`
      (package `server`, the unexported seams); this file. Nothing
      outside Z1 edited.

      THE TESTS (M-C2, M-C3, M-C4), `context_threads_test.go`:
      `TestExportJobRunsDetachedFromRequest` (M-C2 the writer's context
      carries the requester's principal and org; M-C3 the request's
      cancel, landed after the 202 and before the writer runs, does not
      reach it; the order forced through a gate channel, never raced),
      `TestBuildPluginViewsReadsOnRequestContext` (M-C4: a cancelled
      context stops the registrations' read at `TokenStore.List`'s
      `QueryContext`; the live context reads on),
      `TestViewerProjectGateDerivesFromGivenContext` (the gate's returned
      context carries the principal and the org, and the caller's
      cancellation; the cancellation leg hands a dead ctx beside a live
      request, since the org gate's own read refuses 503 under a dead
      request before any derivation). GREEN under race: `just testf` the
      three, `ok ... 26.816s` (`$TMPDIR/flx-tests-green.log`). RED UNDER
      THE MUTANTS, each planted alone and reverted byte-identical
      (`cmp` against pre-mutant copies): `jobCtx := r.Context()` ->
      `M-C3: ... got context canceled` (`flx-mutant-mc3-parentctx.log`);
      `jobCtx := context.Background()` -> `M-C2: ... got <nil>`
      (`flx-mutant-mc2-barectx.log`); `tokens.List(context.Background())`
      -> `M-C4: ... got err=<nil>` (`flx-mutant-mc4-views-barectx.log`);
      the gate deriving from `context.Background()` -> `the caller's
      cancellation must reach ... got err=<nil>`
      (`flx-mutant-gate-barectx.log`). M-C4's STATED REASONS where no
      test is owed: `fail(ctx, ...)`, the viewer gate and the tus adapter
      change no lifetime (the context was the request's own before);
      `stopRuntime` and `dispatcherFor` end in a drain that must NOT stop
      (the detach), no query.

      M-C7: `git diff scripts/lint-baseline.txt` empty; the gate's verdict
      names the copy. M-C8: a scratch void directive (`//nolint:contextcheck
      - void probe`, `internal/server/tus.go:1225`) failed the guard
      before the linter ran (`lint-baseline: RED: 1 void //nolint
      directive(s), nothing linted`, `$TMPDIR/flx-guard.log`), the file
      restored byte-identical; every directive the lane wrote parses.
      M-C9: `just testf` the touched families in four batches, 177 tests
      (`flx-mc9-batch{1,2,3,4}.log`): the plugin plane with the close
      pins (32, `ok 216.9s`), imports, schedules and tus (71, `ok 135.9s`),
      orgs URL, notify, OIDC (29, `ok 307.6s`) GREEN; query, export,
      visibility, reports and the sweep (45) TWO FAILINGS, BOTH
      PRE-EXISTING BY A/B, not this lane's: `TestSecuritySweepForeignProjectIsolation`
      fails IDENTICALLY on a pristine `git archive` extract of HEAD
      (`flx-ab-sweep-head.log`: `sweep incomplete: no seed for {fingerprint}`
      and `{defect}`, and `mounted param route "GET /api/v1/spaces/{id}/icon"
      has no probe class`: the sweep's seed and mux tables lag the routes
      other lanes landed; no route was added here);
      `TestExportJobLifecycle` (`export B while A is live: want 429, got
      202`) is the test's own 750 ms `ExportJobTTL` window read under
      race and a loaded box: alone on this tree `ok 6.7s`
      (`flx-ab-export-lane.log`); this lane touched neither the TTL nor
      the job cap (the first request answered its 202). The vocabulary
      gate over the diff and the new file: 0; no em-dash on an added
      line; gofmt and vet clean. THE SERVER BATTERY is the master's at the
      landing.

      THE TESTS REVIEW'S FOLD (2026-12-01, the sonnet review of task 1's
      tests: FIX-FIRST on one small test fix, one optional hardening,
      both taken in the fix round's commit on top of `0cc03994`).
      ITEM 1, `TestViewerProjectGateDerivesFromGivenContext`: the review
      planted the bare-context mutant and the value legs stayed green, so
      the comment's claim was false; the gate stamps the principal and
      the org itself (`va.principal`, `viewerOrgGate`), and those two
      legs pin its OWN stamping, which the comment now says. The
      derivation is pinned by a new leg: the file-scope type
      `gateProbeKey` (a type, not a global), a value placed on the
      context handed to the gate (`context.WithValue(live.Context(),
      gateProbeKey{}, "carried")`, `:145`), asserted back after the org
      leg (`:155`: the derived context must keep the values of the
      context it was GIVEN). ITEM 2,
      `TestExportJobRunsDetachedFromRequest`: the unbounded `got :=
      <-seen` is a bounded select (30 s, "the export job's writer never
      ran", `:68` to `:75`; the `time` import). GREEN, the three through
      `just testf` with `-v`: `ok ... 114.602s`, three PASS
      (`$TMPDIR/flx-r1-green.log`; a loaded box, 29 to 45 s a test
      against 7 to 11 s in the mutant runs). RED UNDER THE FIVE MUTANTS,
      each planted alone and restored byte-identical (`cmp` against
      pre-mutant copies): M-C3 `routes_query.go:952` `jobCtx :=
      r.Context()` -> `:83: M-C3: ... got context canceled`
      (`flx-r1-mutant-mc3-parentctx.log`); M-C2 `jobCtx :=
      context.Background()` -> `:77: M-C2: ... got <nil>`
      (`flx-r1-mutant-mc2-barectx.log`); M-C4 `routes_plugin.go:1131`
      `tokens.List(context.Background())` -> `:101: M-C4: ... got
      err=<nil>` (`flx-r1-mutant-mc4-views-barectx.log`); the gate's
      bare context (`routes_reports.go:276`, `:304`) -> `:156: the
      derived context must keep the values of the context it was GIVEN,
      got ""` (the NEW leg, `flx-r1-mutant-gate-barectx.log`); the
      gate's `r.Context()` -> `:156` the same
      (`flx-r1-mutant-gate-reqctx.log`). THE CANCELLATION LEG (`:166`,
      the review's `:144`) under each gate mutant: unreached in those
      two runs because the probe leg's `Fatalf` ends the test first, so
      each mutant ran a second time with that one `Fatalf` softened to
      `Errorf` in a scratch edit (the test file restored byte-identical
      after): BOTH legs red in each, `:156 ... got ""` and `:166: the
      caller's cancellation must reach ... got err=<nil>`
      (`flx-r1-mutant-gate-barectx-diag.log`,
      `flx-r1-mutant-gate-reqctx-diag.log`). In every run only the
      targeted test failed. `just lint` through the lane's copy: `green:
      2472 findings in 193 keys`, the key at 1 (`routes_plugin.go:1283`,
      the residue; `flx-r1-lint.log`); the vocabulary gate `OK: 3007
      files walked` (`flx-r1-vocab.log`), 0 over the diff; no em dash on
      an added line; gofmt and vet clean. No Go battery, no race slot,
      no `pkill`, no `pgrep`.

      THE PRODUCT REVIEW'S FOLD (2026-12-01, ROUND 1: the opus review of
      task 1's nine product files at `c8182938`, FIX-FIRST on ONE item,
      item 8, every other ruling APPROVED as written; taken in the fix
      round's commit on top of `c8182938`). ITEM 8: the two cleanup
      detaches were UNPINNED. The review planted each mutant alone in its
      clone: `stopRuntime`'s `WithoutCancel` dropped
      (`context.WithTimeout(ctx, 30*time.Second)`) with the whole batch-1
      family green under it, `ok ... 285.775s`
      (`~/.tmp-ci/rvlc3-mutA-stopruntime-batch1.log`); the notify drain's
      dropped with `TestNotify*`, `TestOrgGovernanceNotifyAudience`,
      `TestVisibilityNotifyDeliveryIT` and `TestPluginsTransformE2E` green,
      `ok ... 105.040s` (`rvlc3-mutB-notifydrain.log`). `watchCtx` is
      always dead when `stopRuntime` runs, so under the first mutant the
      dispatcher drain and the host's graceful stop end at once: the fault
      the lane's own comment describes. No seam exists at either site (a
      live host, an in-flight delivery), so the pin takes design 3.2's
      no-seam shape, the review's prototype applied byte-identical: the
      helper `cleanupContext(parent, budget)` (`routes_plugin.go:541`,
      `context.WithTimeout(context.WithoutCancel(parent), budget)`, the
      form in ONE place), called at `routes_plugin.go:528` (`stopRuntime`,
      30 s) and `routes_notify.go:191` (`dispatcherFor`'s old-generation
      drain, `plugin.DefaultEventDrainTimeout`), the budgets and the
      semantics unchanged; and `TestCleanupContextDetachesFromParent`
      (`context_threads_test.go:176`, the review's text): a parent
      carrying a probe value under a 1 ms timeout, cancelled BEFORE the
      call; M-C2 the value kept; M-C3 `ctx.Err()` nil; the deadline the
      budget's own (`time.Hour`: `ok`, and not before
      `before.Add(budget-time.Minute)`); the helper's own `cancel()` ends
      it. THE PIN'S RED LINES, each mutant planted alone in the helper
      and restored byte-identical (`cmp`), only the targeted test red:
      the helper returning `context.WithTimeout(parent, budget)` ->
      `:188: M-C3: a dead parent must not reach the cleanup, got context
      canceled` (`flx-r2-mutant1-parent.log`); the helper with no budget
      (`WithCancel(WithoutCancel(parent))`) -> `:191: the cleanup runs on
      its own budget, never the parent's deadline: got 0001-01-01 00:00:00
      +0000 UTC (ok=false)` (`flx-r2-mutant2-nobudget.log`). GREEN: the
      three earlier tests and the new one through `just testf` with `-v`,
      `ok ... 22.964s`, four PASS (`flx-r2-green.log`); the batch-1
      family under the fix, `just testf
      '^(TestPlugin|ServerClose|ServerReload|Notify)'`, `ok ... 194.344s`
      (34 tests by name, `flx-r2-batch1.log`). `just lint` through the
      lane's copy: `green: 2472 findings in 193 keys`, the key at 1, the
      residue moved to `routes_plugin.go:1292` (the helper's nine lines
      above it; `flx-r2-lint.log`); no finding added or removed (the
      same 2472); M-C7, the committed file untouched. The vocabulary
      gate `OK` (3007 files walked, `flx-r2-vocab.log`), 0 over the diff;
      no em dash on an added line; gofmt and vet clean; `openspec
      validate --strict` valid. The logs: `~/.tmp-ci/flx-r2-*.log`. THE
      LIMIT, plainly: the no-seam shape pins the HELPER, not its call
      sites; a site written inline (`context.WithTimeout(ctx, ...)`
      beside the helper) stays green under the family, as the review's
      two mutants showed before the fix. No Go battery, no race slot,
      no `pkill`, no `pgrep`.

- [x] 2. WAVE 2, Z3 (`cmd/testorama`, `internal/commands`,
      `internal/commands/full`; Z4's zero recorded; design 4.3 and
      4.4). (THE MASTER'S NOTE, 2026-12-02 08:45: WAVE 2 STARTS NOW on
      Z3: L2's and L3's waves 2 landed at dff33d9c and 1904d6c0, so Z3
      is L4's; the box free; the born JSON (`flg-R4.json`, 2026-11-29)
      predates those two landings on this zone (deletions, defers and
      error conversions in cmd/testorama and internal/commands): the
      lane reads the born JSON, then its OWN JSON on the current tree,
      and reconciles; `just lint` at HEAD reads GREEN at 1632 findings
      in 164 keys.) ZONE Z3 (13 findings, 5 files): `internal/commands/watch.go:464`,
      `:479`, `:498` (the shutdown path's three scoped suppressions
      naming the reason; M-C5: the shutdown test, red under the mutant
      that hands the shutdown the signal's context), `internal/commands/run.go:292`
      (RULED, design 3.4: the comma list `//nolint:gosec,noctx // opaque by design: the user's own command line; the runner ends the child through its own signal path (R-LC-4)`,
      the standing reason kept and this change's added after it, one
      directive on the line; no thread and no test here; the
      `WaitDelay` bug stays with its own change),
      `internal/commands/full/offline.go:183`, `:185`, `:191` and
      `full/query.go:252`, `:254`, `:256` (the opener:
      `exec.CommandContext(context.WithoutCancel(ctx), ...)` with the
      comment; M-C6's reading), `full/serve.go:259`, `:279`, `:371`
      (`(*net.ListenConfig).Listen(ctx, ...)` with the serve's
      context; the shutdown test that the listeners close). ZONE Z4:
      the recorded zero. ORACLE: M-C1 (Z3 by file; the three keys read
      zero on the copy); M-C5 recorded; M-C6; M-C7; M-C8; M-C9 (`just
      testf '.' ./internal/commands/...`; the srv and full serve tests
      named); the evidence diff per key. REVIEW: OPUS on the product
      files (`watch.go` among the six named), sonnet on the added
      tests.

      (DONE 2026-12-02, on a clone of `517d2a62` (`$HOME/.tmp-ci/lc3-clone`,
      the branch `design-testorama-allure-architecture`), in one lane
      commit; the logs under `$TMPDIR` with the prefix `flx-z3-`.
      THE RECONCILIATION: the born JSON (`flg-R4.json`, 2026-11-29)
      against the lane's own on the current tree
      (`flx-z3-issues-before.json`, 1632 findings). The class's lines in
      Z3 read 13 before and 13 after, EVERY ONE at the same file:line
      (moved 0, gone 0, new 0). The zone's OTHER keys went from 19 to 6
      under L2's and L3's wave 2: thirteen keys gone (bodyclose in all
      three directories; errorlint in `cmd/testorama` and
      `internal/commands`; errcheck in `internal/commands` and `full`;
      nolintlint in `cmd/testorama` and `internal/commands`; staticcheck
      in the same two; unused in `internal/commands` and `full`) and two
      gosec keys lowered (`internal/commands gosec` 53 to 52,
      `internal/commands/full gosec` 49 to 48); the lane's six Z3 keys
      equal the committed file's (`flx-z3-reconcile-keys.txt`). BEFORE:
      `just lint` on the pristine clone with the committed file,
      `lint-baseline: green: 1632 findings in 164 keys, none above the
      baseline (scripts/lint-baseline.txt, 2026-12-02)`
      (`flx-z3-lint-before.log`).

      THE THIRTEEN, by HEAD line. THE SHUTDOWN PATH (R-LC-3):
      `watch.go:464`, `:479`, `:498` each carry
      `//nolint:contextcheck // the shutdown path's fresh context is
      deliberate: the signal context is already canceled (watch.go
      shutdown)`, design 3.3's form verbatim. THE COMMA LIST (R-LC-4,
      ruled): `run.go:292` `//nolint:gosec,noctx // opaque by design:
      the user's own command line; the runner ends the child through its
      own signal path (R-LC-4)`, the standing reason first; no thread, no
      test. THE OPENER (R-LC-4): `openBrowser(ctx, url)`
      (`full/offline.go`), its three lines (`:187`, `:189`, `:195` after)
      `exec.CommandContext(context.WithoutCancel(ctx), ...)`, the doc
      comment naming what outlives what; its caller `full/report.go:125`
      passes `guard.ctx`. `openReportURL(ctx, env, id)`
      (`full/query.go`), its three lines (`:256`, `:258`, `:260` after) the
      same form and a comment; its caller `:146` passes the request
      context (the per-request timeout the command cancels at its
      return). THE LISTENERS (R-LC-5): `full/serve.go:259`, `:279` (`:263`,
      `:283` after) `listenCfg.Listen(ctx, "tcp", ...)` on one
      `net.ListenConfig`, `newTLSListener(ctx, addr, certFile, keyFile)`
      (`:371` is `:377` after), the serve's signal context at `:77`;
      `serve_tls_test.go:70`, `:140` follow the signature
      (compile-forced). ZONE Z4: the recorded zero (the lane's JSON holds
      no `contextcheck` or `noctx` finding under `internal/query` or
      `internal/snapshot`; the copy carries no such key). THE FILES
      TOUCHED: `internal/commands/watch.go`, `run.go`,
      `internal/commands/full/offline.go`, `query.go`, `report.go`,
      `serve.go`, `full/serve_tls_test.go` (seven tracked) and the NEW
      `internal/commands/watch_shutdown_test.go`,
      `internal/commands/full/opener_context_test.go`,
      `internal/commands/full/serve_context_test.go`; this directory.
      Nothing outside Z3 edited.

      M-C5: `TestWatchShutdownFinishesOnFreshContext`
      (`watch_shutdown_test.go`): an agent prepared against the package's
      fake executor server with one settled result queued; the loop is
      handed a context already cancelled; the drain uploads the batch (1
      upload) and the finish lands (1 finish), the loop returns nil.
      RED UNDER THE MUTANT (the loop's context parked where `shutdown()`
      builds its two-minute one), planted alone and reverted
      byte-identical (`cmp`): `watch_shutdown_test.go:72: M-C5: the
      shutdown must run on a fresh context, got context canceled`
      (`flx-z3-mutant-mc5-signalctx.log`); the upload detoured into the
      journal and the finish never reached the server.

      M-C6 THE OPENER: `TestOpenBrowserOutlivesTheCommand`
      (`opener_context_test.go`): the opener is this test binary re-exec'd
      through a symlink named for the platform's opener, first on PATH
      (a `TestMain` in the package, none existed, answers a flag env
      before any test runs); the fake opener records its start, holds for
      a release, then records that it is alive. The command returns in
      0.16 s while the child is still held; after `cancel()` and the
      release the child is alive. RED UNDER THE MUTANT
      (`exec.CommandContext(ctx, ...)`, the parent context):
      `opener_context_test.go:124: M-C6: the browser was killed by the
      command's cancel: alive never appeared`
      (`flx-z3-mutant-mc6-opener-parentctx.log`). M-C6 THE LISTENERS:
      `TestTLSListenerTakesTheServeContext` (`serve_context_test.go`):
      a cancelled serve context refuses the bind (`errors.Is(err,
      context.Canceled)`, no listener); a live one binds and the
      serve's `Shutdown` closes it (a dial is refused). RED UNDER THE
      MUTANT (`listenCfg.Listen(context.Background(), ...)` at `:377`):
      `serve_context_test.go:35: M-C6: a cancelled serve must refuse the
      bind, got listener=true err=<nil>`
      (`flx-z3-mutant-mc6-listener-barectx.log`). THE STDLIB'S READING,
      measured (a probe, then the test): `(*net.ListenConfig).Listen`
      consults its context in the address resolution and nowhere else; a
      numeric address (`127.0.0.1:0`) binds under a dead context, a name
      (`localhost:0`) fails with `operation was canceled` (wrapping
      `context.Canceled`); the refusal leg uses the name. THE TWO SITES
      INSIDE `Serve()` (`:263`, `:283`) have no seam (a live boot); the
      full flavor's e2e serve tests re-run green (below); the redirect
      listener binds `:80` (root) and is read, not run.

      THE RULINGS WHERE THE SPEC WAS SILENT (recorded for the review).
      (1) A SIXTH PRODUCT FILE: the opener's thread needs its caller;
      `full/report.go:125` passes `guard.ctx` (the offline guard's
      context, cancelled by a real signal only; `stop()` does not
      cancel it), compile-forced, in Z3. (2) THE REAP: the child would
      stay a zombie without a `Wait` (no `watchCtx` is armed:
      `context.WithoutCancel`'s `Done` is nil, `os/exec` arms the
      watcher only on a non-nil one); `openBrowser` now ends with
      `go func() { _ = cmd.Wait() }()`, as `openReportURL` already did,
      its comment saying so. (3) THE WATCH DIRECTIVE'S TEXT: design
      3.3's quoted form carries no R-LC tag, unlike 3.4's; it is used
      verbatim (the brief: the design's exact forms), its reason naming
      the lifetime as 3.5 asks. (4) M-C6 FOR `openReportURL`: its opener
      runs only when `env.ui.Styled()`, a terminal check on the writer
      (`cli.newStyleBackend`), and the repo has no pty seam; the start
      is not observable from a test, so THE STATED READING stands (the
      browser outlives the command; the request's `cancel()` at the
      command's return must not kill it), and the detach's form is
      tested through `openBrowser`: the same three platform openers, the
      same `WithoutCancel`, the same mutant. (5) A GOSEC KEY LOWERED BY
      THE CROSS-CLASS LINE, quoted with its class (design 6):
      `internal/commands/full gosec` 48 to 47; the line is
      `serve.go:279`'s G102 (`Binds to all network interfaces`, the
      `:80` redirect listener), L5's: gosec's G102 matches `net.Listen`
      and not `(*net.ListenConfig).Listen`; the bind on `:80` is
      unchanged (the redirect listener still opens on every interface
      when `tls.redirect_http` is on); the six G204s on the opener
      lines stay (6 before, 6 after), `cmd/testorama gosec` 42 and
      `internal/commands gosec` 52 unmoved. (6) TWO DIRECTIVES IN A
      TEST FILE: gosec's taint analysis (G703) reads `os.Args[0]` as a
      source, and the fake opener writes into the directory it was
      exec'd from; the two sink lines carry `//nolint:gosec // test: the
      opener's scratch directory is this test's own t.TempDir()`, the
      form `serve_tls_test.go` already uses (a directive on the `func`
      line does not cover the body: nolintlint read it unused).

      THE ORACLES. M-C1: the lane's own JSON on the final tree
      (`flx-z3-issues-after.json`, 1618 findings) holds ZERO `contextcheck`
      or `noctx` finding in the zone's files; the three keys read zero
      on the copy; the gate `LINT_BASELINE=$TMPDIR/fix-lint-context-baseline.txt
      just lint` GREEN: `lint-baseline: green: 1618 findings in 161 keys,
      none above the baseline (/home/tobias/.tmp-ci/fix-lint-context-baseline.txt,
      2026-12-02)` (`flx-z3-lint-after.log`). THE EVIDENCE DIFF (the copy
      against the committed file, `flx-z3-evidence-diff.txt`): the
      regenerated header line; `internal/commands contextcheck 3` ->
      dropped; `internal/commands noctx 1` -> dropped;
      `internal/commands/full noctx 9` -> dropped; `internal/commands/full
      gosec 48` -> `47` (the G102, L5's, above); nothing else moved.
      `write` on the lane's tree refused nothing (`flx-z3-write.log`:
      1618 = 1632 minus 13 minus the G102); `Report.Warnings` empty;
      no nolintlint finding in the zone (every directive specific,
      explained and used). M-C5, M-C6: above. M-C7: `git diff
      scripts/lint-baseline.txt` empty; the gate's verdict names the
      copy. M-C8: a scratch void directive (`//nolint:gosec,noctx - void
      probe //`, `run.go:292`) failed the guard before the linter ran
      (`lint-baseline: void //nolint directive at internal/commands/run.go:292
      ...` then `lint-baseline: RED: 1 void //nolint directive(s),
      nothing linted`, `flx-z3-guard.log`), the file restored
      byte-identical; every directive the lane wrote parses. M-C9: `just
      testf '.' ./internal/commands/... 30m` GREEN, `ok
      .../internal/commands 12.158s`, `ok .../internal/commands/full
      59.258s` (`flx-z3-mc9-commands.log`); THE SERVE TESTS NAMED: the
      full flavor's `TestTLSListenerTakesTheServeContext`,
      `TestTLSListenerRoundTrip`, `TestTLSListenerBadCertFails`,
      `TestRedirectHandler`, `TestMigrateAtBootDefault`,
      `TestMigrateAtBootPropagatesError`, `TestMigrateAtBootSkipsWhenOff`,
      `TestMigrateAtBootSkipOnFreshDB`, `TestIPRatePerMinFromEnv` (all
      PASS, `flx-z3-mc9-serve-families-v.log`), and its e2e
      `TestE2EServeDefaultLoopbackAuthFree`, `TestE2EServeInsecureBindOptIn`
      (the real binary through `full.Serve`; PASS, `ok .../cmd/testorama
      3.550s`, `flx-z3-mc9-e2e-serve-v.log`); the srv flavor's
      `TestSrvPortBinding` (`cmd/testorama-srv`) binds Z7's own
      listener (`serve.go:148`), which no file of this wave reaches: named,
      not run. The new tests GREEN under race in both runs; the six
      serve and opener tests with `-v`: `ok .../internal/commands 1.041s`,
      `ok .../internal/commands/full 1.259s`, six PASS
      (`flx-z3-tests-green-v.log`). The vocabulary gate: `vocab: OK`, 3013
      files walked (`flx-z3-vocab.log`); the word: 0 over the diff and
      the new files; no em dash on an added line; gofmt and vet clean.

      OBSERVATIONS OUTSIDE THE FINDINGS (not fixed): `openBrowser`'s
      standing comment says the opener is "detached from our process
      group", but no `SysProcAttr` sets a session and the child stays in
      the command's process group (its `Start()` is unchanged by this
      wave). The born JSON's reading of `cmd/testorama` by prefix also
      lists `cmd/testorama-srv/serve.go:148`, Z7's listener, not this
      zone's. No Go battery, no race slot, no `pkill`, no `pgrep`.)

      (THE Z3 PRODUCT REVIEW'S FIX ROUND, DONE 2026-12-03, on a clone
      of `a916701a` (`$HOME/.tmp-ci/lc3fix-clone`), one lane commit;
      the logs under `$HOME/.tmp-ci/lc3fix-logs/`. THE REVIEW OF
      RECORD: `_work/briefs/code-review-lint-context-z3-product.round1.md`
      (opus, a continuation frozen 23 hours on a permission): FIX-FIRST,
      comment-only; the code approved as written, every oracle and
      mutant green. ITEM 1, THE REAP COMMENT: already the review's text
      at `a916701a`, both the comment (`full/offline.go:200-203`) and
      ruling (2) above; `grep` for the old claim (`CommandContext
      arms`) reads 0 over the tree; DONE-BY-PREDECESSOR, verified by
      grep, nothing edited. ITEM 2, THE LISTENER COMMENTS (both parts
      still on the tree): `full/serve.go`'s comment above `var
      listenCfg` (`:261-263` before, `:261-266` after; the `var` is
      `:267`) and `newTLSListener`'s doc (`:408-409` before, `:409-415`
      after) carried "a serve cancelled before the bind cannot leave a
      listener open" / "a cancelled serve cannot leave a listener
      open", design 3.4's own phrase, true of the serve as a whole
      (the Done arm) and false of the bind itself; replaced with the
      record's reading: the stdlib consults the context only in the
      address resolution, a NAMED address is refused under a dead
      context, a numeric one like the 127.0.0.1:0 default or :80 binds
      regardless, and the serve's shutdown closes the listeners it
      serves (the Done arm's `Shutdown` calls, `serve.go:323-329`).
      Measured again on this box's go1.27.4 by a probe: a dead context
      binds `127.0.0.1:0`, `:0` and `0.0.0.0:0`, and refuses
      `localhost:0` wrapping `context.Canceled`
      (`lc3fix-logs/probe-dead-ctx.txt`). The tag `(fix-lint-context,
      R-LC-5)` stays on the first comment; no em dash on an added line.
      Design 3.4's R-LC-5 parenthetical still carries the old phrase:
      the design's text, not touched here (the master's call). THE
      PROOF IT IS COMMENT-ONLY: a strip-and-hash (`go/parser` without
      `ParseComments` + `go/printer`, the output re-parsed to assert 0
      comment groups; `lc3fix-logs/striphash/main.go`) reads the same
      sha256 for `serve.go` before and after (`71d0a446e030...`) and
      for the untouched `offline.go` (`1be18ef63d92...`), the stripped
      files `cmp`-identical; the raw `serve.go` moved `b017ea449f67...`
      to `48d47f90b26d...`, `offline.go`'s raw `4535e7d5c47c...` unmoved;
      `git diff -U0`: 12 changed lines, 0 non-comment
      (`lc3fix-logs/strip-and-hash-proof.txt`). THE GATES, on the
      clone: gofmt clean; `just vet` GREEN; `just testf
      'TestTLSListener|TestOpenBrowser' ./internal/commands/full 5m`
      GREEN, `ok .../internal/commands/full 1.245s`, the four PASS by
      name (`TestOpenBrowserOutlivesTheCommand`,
      `TestTLSListenerTakesTheServeContext`, `TestTLSListenerRoundTrip`,
      `TestTLSListenerBadCertFails`); `just lint` GREEN on its own
      fresh cache: `lint-baseline: green: 1075 findings in 106 keys,
      none above the baseline (scripts/lint-baseline.txt, 2026-12-03)`;
      the vocabulary gate `vocab: OK`, 3032 files walked. No Go
      battery, no race slot beyond `testf`'s own, no `pkill`, no
      `pgrep`.)

- [x] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5

      STARTED (2026-12-03, the master): mechanical's and resources' Z5
      and Z6 on the tree (3064a196, 75111c36, 30c9c974; the order law
      kept); two lanes on GLM, visible, in their own clones on
      2c445619. The lanes read their class findings on a FRESH linter
      cache (the gate does so itself since f0cf01dc); note the R-S1
      routing in the ledger: `TestQueriesRebindSweep` reads five query
      sites in `internal/triage` (`fpolicy_read.go:268`, `:270`,
      `jsdetector_service.go:166`, `:170`, `:174`) as dynamic and not
      Rebound: the Z5 lane reads them FIRST and says in its report
      whether each is a real Postgres hazard or the sweep's reader
      missing a hoisted literal (fixing nothing outside its class). The
      reports owed at `_work/briefs/impl-lint-context-z5.report.md` and
      `impl-lint-context-z6.report.md`.

      (THE Z5 HALF, DONE 2026-12-03, on a clone of `6000cfde`
      (`$HOME/.tmp-ci/lc5-clone`, the branch
      `design-testorama-allure-architecture`), in one lane commit; the
      logs under `$HOME/.tmp-ci/lc5-logs/`. Z6's half is the Z6 lane's
      own note.)
      (THE Z5 HALF LANDED 2026-12-03, the master: the code dd87b7fa
      applied by pathspec at cb8e1711, the review's nit folded (the
      test's first comment line ASCII); the review of record
      `_work/briefs/code-review-lint-context-z5.round1.md` APPROVED with
      THE RULING on R-S1: none of the five sites a Postgres hazard, the
      sweep's reader's three gaps (a const Ident, a pass-through
      parameter, a lowercase struct-field rebind) and its name-keyed
      dedup hiding `:178`: the sweep owner's; the baseline lowered at
      c1f1bbe7, 1075 in 106. TASK 6's residue named by the review:
      `plugindetector.go:336`'s bare context, compile-forced until Z1's
      `routes_plugin.go:1285` thread lands.)


      THE RECONCILIATION: the born JSON is the lane's own on `6000cfde`
      (`$HOME/.tmp-ci/lc5-born.json`, a fresh private cache, 1132
      findings, the gate GREEN on the pristine clone: `lint-baseline:
      green: 1132 findings in 109 keys`, `lint-before.log`). The class
      in Z5 reads 50: the spec's 48 plus task 8's two
      (`jsdetector_service.go:992`, `jsrun.go:136`), every one
      `contextcheck`; `internal/importfmt` reads zero (recorded; the
      copy carries no such key). Two of the spec's lines moved or were
      named by their site: `breaker.go:82` is `:81`; the backfill's
      finding is REPORTED at `custom_backfill.go:101`, the `go`
      statement (the design's `:101` names the `WithCancel` site beside
      it), and the directive sits on the reported line.

      THE ROUTED READING (the ledger's R-S1, read FIRST; nothing
      fixed outside the class): NOT ONE of the five is a Postgres
      hazard; the text reaching the driver is rebound or
      placeholder-free at every one, and the sweep's reader misses
      three shapes. `fpolicy_read.go:268`: a HOISTED LITERAL, the
      package const `fpProjectPolicyProbe` (`:264`,
      `SELECT value FROM project_settings WHERE 0 = 1`, no `?`);
      `rebindSweepFoldLiteral` folds string literals, parens and `+`
      only, so an `*ast.Ident` naming a const reads "dynamic".
      `:270`: a PASS-THROUGH ADAPTER's parameter
      (`fpProjectLayerRemoved.QueryRowContext` forwards `query,
      args...` verbatim to the inner `fpQuerier`); its one product
      caller is `fpCfgFor` (`:360`), whose five reads wrap their
      literal in `s.db.Rebind` through a helper taking `rebind`
      (`projectScopeTx` `fpolicy.go:611`, `globalFingerprintPolicyTx`,
      `orgFingerprintPolicyTx`, `spaceFingerprintPolicyTx`,
      `projectFingerprintPolicy` `:705`), and the inner querier is the
      `*sql.Tx` of `:345`, which rebinds nothing and needs nothing;
      the reader cannot prove the parameter (`QueryRowContext` is an
      exported, duplicate-named method; the callers dispatch through
      the interface). `jsdetector_service.go:166`, `:170`, `:174`: the
      rebind FUNC AS A STRUCT FIELD, `t.rebind(q)` on `jsTxQ`; all
      four constructions (`:685`, `:788`, `:882`, `:1539`) pass
      `rebind: s.db.Rebind`; the reader knows the threaded rebind only
      as an `*ast.Ident` named `rebind` or a `.Rebind` selector, and a
      lowercase field selector matches neither arm. ONE OBSERVATION for
      the owner: the sibling `:178` (`jsTxQ.QueryRowContext`, the same
      shape) is NOT among the five because the walker keys functions
      by NAME and walks only the FIRST declaration of a duplicated name
      (pass 3's `fn.body != fd.Body` returns before inspecting the
      body): `QueryRowContext` is declared twice in the package
      (`fpolicy_read.go:266` first, by file order), so `:178` is
      hidden by the same blind spot; the list of five is partly an
      artifact of that dedup.

      THE FIFTY, by HEAD line. THE THREADS (R-LC-1): `triageRow(ctx,
      tx, rebind, ...)` (`service.go:571`) -> `triageSubjectRow(ctx,
      ...)`; `emit(ctx, tx, rebind, ...)` (`events.go:28`), its
      statement `tx.ExecContext(ctx, rebind(...))` (`:36`); the 43
      call sites pass `ctx` (`defects.go` 12, `custom_patterns.go` 9,
      `defect_merge.go` 4, `manual_links.go` 4, `mutes.go` 4,
      `retriage.go` 2, `overrides.go` 3, `fingerprint_aliases.go` 2,
      `service.go` 2, `policy.go` 1); `breaker.go:81`
      `breakerClose(ctx, org, producer, "manual")` ->
      `breakerClose(ctx, ...)` (`:133`; its audit under `ctx`, `:140`);
      `facts.go:222` (the spec's `:219`) `syncDetectorFacts(ctx, ...)`:
      COMPUTE-ONLY CONFIRMED (the three sync detectors' `Detect` take
      `_ context.Context` and touch no store, `detector.go:244`,
      `:278`, `:321`; the writes are `SeedResultFingerprintsTx`'s,
      `facts.go:57`), so the thread per the ruling (at HEAD the
      shipped detectors ignore their context: the thread is the
      request's for a detector that honours it). THE SUPPRESSIONS
      (R-LC-2, design 3.2's shape verbatim): `retriage.go:172`,
      `:234` (the kick's lifetime, the shutdown gap named);
      `custom_backfill.go:101` (the manual cancel named: the run ends
      through `CancelPatternBackfill`'s `run.cancel`, `:133`). THE TWO
      OF TASK 8 (R-LC-4's family, `host.go:453`'s):
      `jsdetector_service.go:992`, `jsrun.go:136`
      `run := s.jsRunnerGet()`: the CPU pool is the service's own
      lifetime, built once by `NewPool` (`script/pool.go:257`: its
      `poolCtx` from a bare context, the workers `go p.worker(i)`) and
      ended by `Service.Close` -> `closeJS` -> `Pool.Close`'s `stop`
      (`service.go:256`, `jsdetector.go:549`, `pool.go:717`); a job's
      context is `Run`'s own argument (`pool.go:344`, `pend.ctx`), the
      request's at `:1003` and `:147`; `jsRunnerGet` has no context to
      take (the pool is memoized on first use and shared by every
      request; a request's context there would end the pool with it),
      so the directive names the lifetime. No bare
      `context.Background()` was written where a parent's values
      matter: the one written (`plugindetector.go:336`, below) has no
      parent.

      THE RULINGS WHERE THE SPEC WAS SILENT (recorded for the review).
      (1) `breakerClose`'s signature is compile-forced on its other
      caller, `resetPluginProducerRecords` (`plugindetector.go:315`,
      Z5), which is the Z1 residue's own chain (`routes_plugin.go:1285`
      `s.tri.ResetPluginProducer(id)` -> `ResetPluginProducer`, `:351`
      -> `:315` -> `:336`): the chain stays context-less as wave 1
      left it (a cross-zone edit of the Z1 line was not confirmed at
      this dispatch), and `:336` passes a bare context with a comment
      naming the residue; the Z1 finding stays where it was (the key's
      1). (2) `plugindetector_test.go:697` follows the signature
      (compile-forced; not a fixture file; `ctx` already in scope).
      (3) `add-retriage-hold-point` has NO directory under
      `openspec/changes/` (active or archived) and no branch: no lane
      holds `retriage.go`, and its four findings are paid here.
      (4) M-C4 MEASURED: on a transaction begun under a live context,
      `tx.ExecContext` with an already-cancelled context is refused by
      the driver (`context.Canceled`), so the pin exists.

      THE TEST (M-C4), `context_threads_test.go` (package `triage`,
      the new file): `TestTriageHelpersRunOnGivenContext` (the
      transaction begun under a live context, the helpers handed one
      already cancelled: the error is the context's and no row lands,
      for `emit` and `triageRow` each) and its control
      `TestTriageHelpersRunOnALiveContext` (the same transaction on a
      live context: both rows land and commit; the read pool sees
      them). GREEN under race: `just testf 'TestTriageHelpersRunOn'
      ./internal/triage 20m`, `ok ... 9.369s` (`mc4-green.log`). RED
      UNDER THE MUTANTS, each planted alone and restored byte-identical
      (`cmp`): `emit`'s statement on a bare context ->
      `context_threads_test.go:61: M-C4 emit: ... got err=<nil>` and
      `:73: 1 outbox row(s) landed under a cancelled context, want 0`
      (`mc4-mutant1-emit-barectx.log`); `triageRow`'s -> `:64` and
      `:79`, the same for the triage row
      (`mc4-mutant2-triagerow-barectx.log`); in each run the control
      leg passed. No test is owed at the breaker thread (the audit
      goes through the audit hook, nil in the tests that do not
      assert rows, and `breakerBlocks`'s read was a `QueryRowContext`
      under the context it already had) nor at the seed (the shipped
      detectors ignore their context).

      THE ORACLES. M-C1: the lane's own JSON on the final tree
      (`$HOME/.tmp-ci/lc5-after.json` and the final `lc5-after-final.json`, 1082 findings) holds ZERO
      `contextcheck` or `noctx` finding in `internal/triage` or
      `internal/importfmt`; `Report.Warnings` empty; no nolintlint
      finding in the zone. `write` on the copy refused nothing
      (`write.log`: `written: ... 1082 findings in 108 keys`); the
      gate `LINT_BASELINE=$HOME/.tmp-ci/lc5-baseline.txt just lint`
      GREEN: `lint-baseline: green: 1082 findings in 108 keys, none
      above the baseline (/home/tobias/.tmp-ci/lc5-baseline.txt,
      2026-12-03)` (`lint-after.log`). THE EVIDENCE DIFF (the copy
      against the committed file, `evidence-diff.txt`): the
      regenerated header line; `internal/triage contextcheck 50` ->
      dropped; nothing else moved (`internal/triage gosec` 19 stays;
      no gosec key lowered by a cross-class line). M-C7: `git diff
      scripts/lint-baseline.txt` empty; the gate's verdict names the
      copy. M-C8: a scratch void directive (`//nolint:contextcheck -
      void probe //`, `breaker.go:81`) failed the guard before the
      linter ran (`lint-baseline: void //nolint directive at
      internal/triage/breaker.go:81 ...` then `RED: 1 void //nolint
      directive(s), nothing linted`, `mc8-guard.log`), the file
      restored byte-identical. M-C9: `just build` and `just vet`
      clean, gofmt clean; the touched families by name (29 tests:
      `Breaker|PluginReset|PluginCrashRespawn|PluginHostReload|PluginPerOrgBreaker|PluginAttachKeeps|JSRowID|Retriage|ReTriage|Backfill|TriageHelpers|FPProjectLayerRemoved|FingerprintPolicy`)
      `ok ... 621.627s` (`mc9-touched-families.log`); THE WHOLE
      PACKAGE ONCE, `just testf '.' ./internal/triage 45m` (372
      tests): the single run was CUT TWICE at the ceiling on a loaded box (load 15 to 44 through the first: `FAIL ... 2700.861s`,
      `TestPluginParkSweepAttachesThePluginFact` running at the cut,
      `mc9-whole-package-cut-loaded.log`; load 10 to 23 through the
      second: `FAIL ... 2701.018s`, `TestFingerprintPlanePrecedence`
      running at the cut, `mc9-whole-package-cut2-loaded.log`), NO
      `--- FAIL` line before either cut; the package was then run ONCE
      IN FOUR ALPHABETICAL BATCHES, every test once, 372 of 372:
      `^Test[A-F]` (102) `ok ... 1289.996s`, `^Test[G-J]` (51) `ok
      ... 809.258s`, `^Test[K-P]` (130) `ok ... 1176.281s`, `^Test[Q-Z]`
      (89) `ok ... 855.450s` (`mc9-batch-*-*.log`). The lint readings
      were re-taken on the final bytes after one comment-only rewording
      (`lint-after-final.log` the same green, `$HOME/.tmp-ci/lc5-after-final.json`
      the same zero). The committed-tree battery remains the master's. The vocabulary gate
      `vocab: OK`, 3021 files walked (`vocab.log`), the word 0 over the
      diff and the new file; no em dash on an added line; `openspec validate
      --strict` valid.

      THE FILES TOUCHED: `internal/triage/` `breaker.go`,
      `custom_backfill.go`, `custom_patterns.go`, `defect_merge.go`,
      `defects.go`, `events.go`, `facts.go`, `fingerprint_aliases.go`,
      `jsdetector_service.go`, `jsrun.go`, `manual_links.go`,
      `mutes.go`, `overrides.go`, `plugindetector.go`, `policy.go`,
      `retriage.go`, `service.go` (seventeen product files),
      `plugindetector_test.go` (one line, compile-forced), the NEW
      `context_threads_test.go`; this directory. Nothing outside Z5
      edited.

      THE RESIDUE (task 6, Z1 named): `routes_plugin.go:1285`
      `s.tri.ResetPluginProducer(id)`; the thread:
      `ResetPluginProducer(ctx, pluginID)` -> `resetPluginProducerRecords(ctx,
      producer, path)` -> `breakerClose(ctx, ...)` at
      `plugindetector.go:336` (the bare context and its comment go);
      the five `plugindetector_records_test.go` call sites follow the
      signature (compile-forced). Until then the key reads 1.
      (48 findings, 13 files): the two helpers take `ctx` first
      (`triageRow`, `emit`), the 43 call sites pass theirs (ten files;
      the counts in design 3.1), `breaker.go:82` (a thread),
      `retriage.go:172` and `:234` (the kick's lifetime: the scoped
      suppression naming the lifetime and the shutdown gap, since
      `triage.Service` has no root at HEAD and none is given here;
      read against `add-retriage-hold-point`'s lane: deferred to task 6
      if that lane holds the file), `custom_backfill.go:101` (the
      manual backfill's cancel: the suppression naming it, no root
      derived), `facts.go:219` (the seed, RULED design 3.2: `ctx`
      threaded if `syncDetectorFacts` is compute-only, the lane
      confirming it writes nothing; if it writes, the detach). ZONE Z6 (7
      findings, 3 files): `examples/synthetic/audit/harness.go:95`
      (the listener), `:132`, `:147` (the harness's own commands),
      `:168` (`NewRequestWithContext`), `explain.go:82`, `:117` and
      `plugins/xcresult/db.go:265` (`QueryContext`). ORACLE: M-C1 (Z5
      and Z6 by file; the three keys read zero on the copy); M-C4 where
      a thread reaches a query (the triage helpers: the stated reason
      where the transaction already carries the context); M-C7; M-C8;
      M-C9 (`just testf '.' ./internal/triage` with the heavy manifest's
      ceiling, `./examples/synthetic/...`, `./plugins/xcresult/...`);
      the evidence diff per key. REVIEW: OPUS on the product files,
      sonnet on the added tests.

      (DONE 2026-12-03, THE Z6 HALF, on a clone of `6000cfde`
      (`$HOME/.tmp-ci/lc6-clone`, the branch
      `design-testorama-allure-architecture`), in one lane commit; the
      logs under `$HOME/.tmp-ci/lc6-logs/`, the readings
      `$HOME/.tmp-ci/lc6-born.json` and `lc6-after.json`, the copy
      `$HOME/.tmp-ci/lc6-baseline.txt`. The box of this task stays the
      master's: the Z5 half runs beside this lane.)
      (THE Z6 HALF LANDED 2026-12-03, the master: the code a27f7181
      applied by pathspec at ec838711; the review of record
      `_work/briefs/code-review-lint-context-z6.round1.md` APPROVED:
      the three mutants red, twenty times green under race, the
      `xcresult` site's standing form ruled right (no context on the
      plugin's RPC chain); the baseline lowered at b78685ff, 1125 in
      107; NAMED for the resources class: `startServer` leaks the serve
      log's fd on a `cmd.Start()` failure.)


      THE RECONCILIATION: the class in Z6 reads 7 before and 7 after on
      the current tree, every finding of the lane's own JSON at the
      design's file:line (`harness.go` `:95`, `:132`, `:147`, `:168`;
      `explain.go` `:84` and `:118`, the design's `:82` and `:117`
      moved two and one line by resources' Z6 `75111c36`;
      `plugins/xcresult/db.go:265`): moved 0 beyond that, gone 0, new
      0. The zone's other keys are gosec's alone and read the same
      before and after (`lc6-logs/after-z6-keys.txt`). BEFORE: the
      gate with the committed file, `lint-baseline: green: 1132
      findings in 109 keys, none above the baseline
      (scripts/lint-baseline.txt, 2026-12-03)`
      (`lc6-logs/lint-before.log`); the born JSON 1132 findings,
      `Report.Warnings` empty. AFTER: `lint-baseline: green: 1125
      findings in 107 keys, none above the baseline
      (/home/tobias/.tmp-ci/lc6-baseline.txt, 2026-12-03)`
      (`lc6-logs/lint-after.log`).

      THE SEVEN, by HEAD line, EVERY ONE FIXED (no suppression, no
      detach, no directive written: the audit's root is `run()`'s bare
      `context.Background()` at `main.go:53`, never cancelled at HEAD,
      so every thread below is behaviour-identical today; Go 1.27's
      `os/exec` arms the kill watcher only where `Done()` is non-nil
      (`exec.go:791`), and a bare context arms none). THE THREADS OF
      THE RUN'S CONTEXT (R-LC-4, R-LC-5): `harness.go:95` (now `:101`)
      `freePort(ctx)` on `(*net.ListenConfig).Listen(ctx, "tcp",
      "127.0.0.1:0")`, the context handed in by `newHarness(ctx, ...)`,
      to which `run()` passes its root (the declaration hoisted above
      the constructor: one statement moved, the same object and the
      same lifetime); `harness.go:132` (now `:141`) `gitSHA(ctx)` on
      `exec.CommandContext(ctx, "git", ...)`, its two callers passing
      theirs (`build` at `:118`; `writeJSON(ctx, s)` at
      `report.go:90`, called with `ctx` at `main.go:83`);
      `harness.go:147` (now `:159`)
      `exec.CommandContext(ctx, h.binServer, "serve")`: the scratch
      server belongs to the run (its comment names both ends: the
      context's kill where the run's context is ever cancelled, the
      graceful `stopServer` Interrupt otherwise); `harness.go:168`
      (now `:180`) `http.NewRequestWithContext(ctx, ...)` and
      `h.client.Do(req)` on it; `explain.go:84` and `:118`
      `db.db.QueryContext(ctx, ...)` (the closure's EXPLAIN above them
      and the summary reads below already carried `ctx`). THE ONE
      SITE WHERE THE DESIGN WROTE `ctx` AND THE SITE HAS NONE:
      `plugins/xcresult/db.go:265` (now `:268`) takes
      `db.QueryContext(context.Background(), ...)`: the plugin carries
      no context anywhere on its chain (`convert(p, cancelled func()
      bool, prog)` at `convert.go:237`; the host's cancel is a flag
      that `rpc.go:101` polls between bundles), so there is nothing to
      thread and this change adds no root: the line takes the
      package's own standing form (`scanRows` at `db.go:688`,
      `hasObjectStore` at `bundle.go:60` with its comment,
      `openBundleDB` at `bundle.go:87`), its comment saying so; not a
      bare background where a parent's values matter (no parent, no
      values). Recorded for the review.

      THE TEST (`examples/synthetic/audit/harness_context_test.go`,
      new; the test binary re-exec'd as the fake child through a flag
      TestMain answers, the Z3 opener test's shape; a fake child holds
      five seconds and leaves on its own, so none outlives its test).
      `TestStartServerReadsTheRunContext`: the health wait's target is
      a counting `httptest` server whose handler ends the run's
      context on the FIRST request, then holds; the health wait must
      answer an error, never ready (M-C4: the request carries the
      context), and the server child must be gone (M-C6:
      `errors.Is(signal 0, os.ErrProcessDone)`, the kill landing as
      the context ends). `TestGitSHAReadsTheRunContext`: `git` is the
      test binary under its name on PATH; on a dead context `gitSHA`
      answers `context.Canceled` (Go 1.27's `Start` refuses an
      already-done context before anything runs, `exec.go:715`).
      GREEN under race through `just testf`: `ok
      .../examples/synthetic/audit 1.032s`, two PASS
      (`lc6-logs/tests-green-v.log`); twenty iterations green
      (`tests-green-x20.log`); no stray child after any run. RED UNDER
      THE THREE MUTANTS, each planted alone in `harness.go` and
      restored byte-identical (`cmp`), only the targeted test red:
      `:159` back to `exec.Command` -> `harness_context_test.go:140:
      M-C6: the server child outlived the run's context (still running
      after startServer returned)` (`mutant-mc6-server-exec-command.log`);
      `:180` back to `h.client.Get` -> `:129: M-C4: the health wait
      reported the server ready after the run's context ended`
      (`mutant-mc4-health-get.log`); `:141` back to `exec.Command` ->
      `:161: M-C6: git did not end with the run's dead context: sha=""
      err=<nil>` (`mutant-mc6-git-exec-command.log`).

      THE STATED READINGS WHERE NO TEST IS OWED (recorded for the
      review). `freePort`, measured on this box (`lc6-logs/probe-freeport-deadctx.log`):
      `(*net.ListenConfig).Listen` consults its context in the address
      resolution alone; `127.0.0.1:0` is numeric and binds under a
      dead context (`localhost:0` fails `operation was canceled`, the
      Z3 lane's reading confirmed), and the listener closes in the
      same function: the thread is the context-carrying API on the
      run's context, with nothing a cancel can reach. `explain.go`'s
      two statements: the run's root is never cancelled at HEAD, and
      the closure's first statement (the EXPLAIN, already under `ctx`)
      stops a dead context at the census walk before either site: a
      test cannot isolate them without a seam the package does not
      have (the statements now carry the run's context as their
      neighbours do). `db.go:268`: no context on the chain, nothing
      to observe; the linter's verdict is the oracle.

      THE ORACLES. M-C1: the lane's own JSON on the final tree
      (`lc6-after.json`, 1125 findings) holds ZERO `contextcheck` or
      `noctx` finding in the zone's files; the two keys dropped on
      the copy; `write` refused nothing (`lc6-logs/write.log`: 1125 =
      1132 minus 7; 107 = 109 minus 2 keys). THE EVIDENCE DIFF (the
      copy against the committed file, `lc6-logs/evidence-diff.txt`):
      the regenerated header line; `examples/synthetic/audit noctx 6`
      -> dropped; `plugins/xcresult noctx 1` -> dropped; nothing else
      moved (no gosec key lowered by a cross-class line: the two G204s
      on `harness.go:141` and `:159` stay L5's;
      `examples/synthetic/audit gosec` 8 before and after). THE
      WHOLE CLASS: `noctx` 17 -> 10, `contextcheck` 65 -> 65 (Z1's
      and Z5's residues, not this zone's). `Report.Warnings` empty;
      no nolintlint finding in the zone. M-C4, M-C6: above. M-C7:
      `git diff scripts/lint-baseline.txt` empty; the gate's verdict
      names the copy. M-C8: a scratch void directive (a reason written
      after a dash, planted in a scratch clone) failed the guard
      before the linter ran (`lint-baseline: void //nolint directive
      at examples/synthetic/audit/harness.go:95 ...`, then
      `lint-baseline: RED: 1 void //nolint directive(s), nothing
      linted`, `lc6-logs/guard.log`), the file restored
      byte-identical. M-C9: `just testf '.' './examples/synthetic/...'
      20m` GREEN, `ok .../examples/synthetic/audit 1.038s`, `ok
      .../examples/synthetic/gen 29.438s`; `just testf '.'
      './plugins/xcresult/...' 20m` GREEN, `ok .../plugins/xcresult
      3.650s` (`lc6-logs/mc9-examples-synthetic.log`,
      `mc9-plugins-xcresult.log`). `just build`, `just vet` and gofmt
      clean (`lc6-logs/build.log`, `vet.log`); the vocabulary gate
      `vocab: OK` (3021 files walked, `lc6-logs/vocab.log`); the word
      0 over the diff and the new file; no em dash on an added line.
      THE WRITE'S FIRST REFUSAL, answered: the first `write` refused a
      NEW key, `examples/synthetic/audit errorlint 1`, the new test's
      own `==` between an error and `os.ErrProcessDone`; rewritten
      `errors.Is`, the key gone (the three mutants re-planted on the
      final file, the same lines).

      THE RULINGS WHERE THE SPEC WAS SILENT (recorded for the review).
      (1) TWO MORE PRODUCT FILES for `gitSHA`'s thread: `report.go`
      (`writeJSON(ctx, s)`) and `main.go` (the root hoisted one
      statement; the constructor and `writeJSON` called with it),
      compile-forced, in Z6. (2) THE SERVER'S TWO ENDS: the design
      rules `:147` the harness's own (the thread); the comment names
      both ends because the thread's is a kill (SIGKILL through
      `CommandContext`) where `stopServer`'s is a graceful Interrupt:
      at HEAD the run's context is never cancelled, so the kill never
      lands; a signal-bound root, if one is ever given, makes Ctrl-C
      end the scratch server by the kill (its state is scratch by the
      harness's own law). (3) M-C6'S SHAPE FOR THE SERVER: a dead
      context from the start pins nothing at `:168` (`Start` refuses
      it before the health wait runs), so the context ends the moment
      the server is first asked; no timing is assumed, and each
      mutant is red alone.

      OBSERVATIONS OUTSIDE THE FINDINGS (not fixed): `startServer`
      opens the serve log before `cmd.Start()` (`harness.go:152`) and
      returns on a start failure without closing it (`:169`): a file
      descriptor leaked on that error path, once per failed start,
      the resources class's to read. golangci-lint's runner lock is a
      machine-wide flock (`/tmp/golangci-lint.lock`), not the private
      cache's: two lanes' lint legs serialize on it, the second
      refusing with `parallel golangci-lint is running` until the
      first ends. No Go battery, no race slot, no `pkill`; `pgrep`
      only to wait on that lock and to count stray children, none
      killed.)

- [x] 4. WAVE 4, Z7 ALONE (design 4.7; 18 findings, 11 files). THE SIX

      STARTED (2026-12-03, the master): mechanical's and resources' Z7
      on the tree (76ecc458; resources' landing at the tip); one lane on
      GLM, visible, in its own clone on the branch tip; a fresh-context
      GLM review (the owner's ruling of 2026-12-03, proposal 1). The
      report owed at `_work/briefs/impl-lint-context-z7.report.md`.
      NAMED FILES' REMAINDER FIRST: `internal/auth/sessions.go:305`,
      `:309` (the reap detached: `context.WithoutCancel(ctx)`, the
      comment) and `:320` (`touchLastUsed(ctx, id)`:
      `context.WithTimeout(context.WithoutCancel(ctx), 5s)`; M-C2 and
      M-C3 through the store's recording seam or the row: the touch
      lands after the request's cancel and under the request's value;
      the mutant red, recorded), `internal/auth/middleware.go:441` (the
      store method, RULED design 3.6: `(*KeyStore) AuthenticateContext(ctx, token)`
      added, the middleware calls it, `Authenticate(token)` stays as
      its wrapper over `context.Background()`; the new method threads
      `ctx` into `LookupAPIKeyByHash` and detaches `touchLastUsed`'s
      goroutine (`store.go:320`, `:336`, `:352`, `:403`; M-C2 and M-C3
      for the key touch); no test file and no Z1 file edited; the PAT
      scope monotonicity property test re-run,
      M-C9), `internal/live/bridge.go:153` (RULED design 3.3:
      `context.WithTimeout(context.WithoutCancel(ctx), 2s)`, the
      existing comment kept, no directive). Then:
      `internal/tui/exec.go:114`, `:119`, `:158` (the opener, detached)
      and `:177` (the editor, threaded; M-C6: a cancelled context ends
      the editor the TUI started), `internal/offline/offline.go:213`
      (the heartbeat's lifetime, read) and `:383` (the listener),
      `internal/ops/oneshot.go:152` (the release closure, RULED design
      3.2: `context.WithTimeout(context.WithoutCancel(ctx), 5s)`, the
      existing comment kept, no directive), `internal/plugin/host.go:453`
      (the supervisor's lifetime, RULED design 3.2: no thread; the
      scoped `//nolint:contextcheck // the supervisor's lifetime is the host's, ended by Stop's stopCh; Start's ctx bounds only the settle wait (fix-lint-context, R-LC-4)`,
      of `process.go:120`'s family), `cmd/gendocs-cli/main.go:142` and
      `internal/plugin/testplugin/main.go:390` (`CommandContext` with
      the main context), `cmd/testorama-srv/serve.go:148` (the
      listener), `internal/plugin/process.go:120` (the lifecycle's

      LANDED (2026-12-03, the master: the 22 zone files and the idle
      reap's oracle (adc2f1c6 rebased, 1945bd2d) by pathspec; the GLM
      review under ruling 1
      `_work/briefs/code-review-lint-context-z7.round1.md` FIX-FIRST on
      ONE test-only item (the idle reap's detach had no red oracle: the
      reviewer's own test, proven red under both plants and green by the
      fix lane), one VERBATIM-TRIVIAL design line folded by the master
      (A8: 4.7's table names `:128` threaded); the baseline lowered
      through the gate in the consecutive commit.)
      scoped suppression, the group kill named). ORACLE: M-C1 (Z7 by
      file; the eleven keys read zero on the copy); M-C2, M-C3 for the
      session detach; M-C6; M-C7; M-C8; M-C9 (`just testf '.' ./<package>`
      per touched package; the auth suites and the property test
      named); the evidence diff per key. REVIEW: OPUS on the product
      files (`sessions.go`, `middleware.go`, `bridge.go` among the six
      named), sonnet on the added tests; the reviewer re-plants the
      detach's mutant and the shutdown's.

      (DONE 2026-12-03, on a clone of `e25e1e42` (`$HOME/.tmp-ci/lc7-clone`,
      the branch `design-testorama-allure-architecture`), REBASED by the
      continuation lane onto the branch tip `a3f67386` (the stash
      re-applied with no conflict: four of the 22 files overlap resources'
      Z7 landing `5fbabdcc`, `sessions.go` (RevokeAllForUser's rows.Err
      check), `plugin/host.go` (supervise's death wrap), `plugin/process.go`
      (spawnProcess's group-kill log, the `%w`s), `tui/api_v2_test.go`
      (v2Server's `w.Write`), each scores of lines from this zone's hunks;
      this zone's added and removed lines identical before and after the
      pop, read per file; the other 18 files byte-identical), in one lane
      commit; the logs under `$HOME/.tmp-ci/lc7-logs/`, the readings
      `$HOME/.tmp-ci/lc7-born.json` (on `e25e1e42`) and the copy
      `$HOME/.tmp-ci/lc7-baseline.txt`; the continuation's logs carry the
      `r2-` prefix and its stage lines `r2-progress.log`. The worktree
      untouched. The box rebooted at about 11:40 and at 16:18 that day;
      from the afternoon the owner's CPU rule held (`GOFLAGS=-p=4`,
      `GOMAXPROCS=4`, one compile-heavy gate at a time, `just lint` once,
      at the very end).)

      THE RECONCILIATION: the born JSON is the lane's own on `e25e1e42`
      (a fresh private cache, 1075 findings, `Report.Warnings` empty; the
      gate GREEN on the pristine clone: `lint-baseline: green: 1075
      findings in 106 keys, none above the baseline
      (scripts/lint-baseline.txt, 2026-12-03)`, `lint-before.log`). The
      class reads 25 in the JSON: Z7's 18 and Z1's residue 7
      (`internal/server contextcheck 7`: task 8's six and the recorded 1
      at `routes_plugin.go:1285`, not this zone's). The class in Z7 reads
      18 before and 0 after: the design's eighteen at its file:line, ONE
      moved: `offline.go:383` is `:392` (resources' Z7 landing); gone 0,
      new 0. On `e25e1e42` the after JSON read 1057 in 95 keys
      (`lc7-after.json`, `after-json-text.log`), zero `contextcheck` or
      `noctx` outside `internal/server`. AT THE TIP the committed file
      reads 567 findings in 60 keys (gosec Z6's lowering at `c2750659`),
      and its eleven keys of this class are all still there; the copy is
      that file, lowered by `write` on the rebased tree: `lint-baseline: written: /home/tobias/.tmp-ci/lc7-baseline.txt (2026-12-03 at a3f67386): 549 findings in 49 keys` (567 minus the class's 18, 60 minus its 11 keys; nothing refused)
      (`r2-write.log`); the gate through the copy, run once at the very
      end on the final tree: `lint-baseline: green: 549 findings in 49 keys, none above the baseline (/home/tobias/.tmp-ci/lc7-baseline.txt, 2026-12-03)` (`r2-lint-after.log`).

      THE EIGHTEEN, by HEAD line. THE DETACH (R-LC-2): `sessions.go:305`,
      `:309` `s.reap(context.WithoutCancel(ctx), sessionID)` (the expired
      and the idle reap), one comment above the two naming the move;
      `:320` `s.touchLastUsed(ctx, sessionID)`, its goroutine
      `context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)`
      with its comment (the request's values as they are at the touch,
      never a principal: Authenticate runs before one is attached; its
      cancel never reaches it). `bridge.go:153` and `oneshot.go:152`:
      `context.WithTimeout(context.WithoutCancel(ctx), 2s)` and `5s`, the
      existing comments kept and COMPLETED (their "fresh" context is now
      "detached from the dying one" and "detached from the guarded one":
      the values kept, the cancellation dropped), no directive; a fix
      with the same semantics. THE STORE METHOD (R-LC-6): `(*KeyStore)
      AuthenticateContext(ctx, token)` (store.go), the middleware calls
      it with `r.Context()` (`middleware.go:441`); `Authenticate(token)`
      stays as its wrapper over `context.Background()` (its callers:
      `PinnedVersion`, the test files, Z1's residue line
      `routes_reports.go:231`); the new method threads `ctx` into
      `LookupAPIKeyByHash` and into `touchLastUsed(ctx, rec, now)` on
      both paths (the cache hit and the miss), whose goroutine detaches
      like the session touch. THE CONTEXT-CARRYING APIS (R-LC-4, R-LC-5):
      `tui/exec.go:114`, `:119` (xdg-open, the text last resort and the
      binary opener) and `:158` (the browser, through `browserCommand`)
      `exec.CommandContext(detachedFrom(ctx), ...)` on the package's
      `detachedFrom` helper (the opener outlives the TUI's cancel);
      `tui/exec.go:177` `editorCommand(ctx, ed, path)`, that is
      `exec.CommandContext(ctx, ed, path)` (the viewer the TUI waits
      for); `cmd/gendocs-cli/main.go:142` `exec.CommandContext(ctx, bin,
      full...)`, `ctx` threaded from `main` through `run`, `renderCLI`
      and `capture`; `internal/plugin/testplugin/main.go:390`
      `exec.CommandContext(context.Background(), exe)` with its comment;
      `cmd/testorama-srv/serve.go:148` `listenCfg.Listen(ctx, "tcp",
      cfg.Addr)` on the serve's signal context. THE SUPPRESSIONS (3.2's
      form): `offline.go:213` (the heartbeat's lifetime),
      `offline.go:392` (the listener; the thread is the residue, below),
      `host.go:453` (the design's text verbatim), `process.go:120` (the
      design's text with the kill sites as they stand at HEAD).

      THE RULINGS WHERE THE SPEC WAS SILENT (recorded for the review).
      (1) `tui/exec.go:128`: 4.7's table lists it with the detached
      openers, 3.4's ruling text names three openers (`:114`, `:119`,
      `:158`) and omits it, and the task's start note follows 3.4.
      `commandWithArgs` runs the text attachment's `$EDITOR`/`$PAGER`
      under `tea.ExecProcess`, the loop suspended until it exits:
      `:177`'s own shape, a viewer the TUI waits for, so THREADED on the
      TUI's context (mutant 8 pins it); detached it would be a pager
      left running after the TUI ended, risk 10's own wording. One word
      to flip (`detachedFrom(ctx)`) if the review rules the table.
      (2) THE TUI'S CONTEXT: the design threads `:177` on "the TUI's
      context"; the Model carried none at HEAD and bubbletea v1.3.10's
      program context is private (`externalCtx`/`ctx`, no message carries
      it to the model). `Run` makes the run's own
      (`context.WithCancel(context.Background())`, `defer cancel()`),
      hands it to the model (`m.ctx`) and to the program
      (`tea.WithContext`); `New` binds a bare one for the tests' models.
      No root is added anywhere else, and this one is scoped to one
      function and ends at its return. THE LIMIT, plainly: at HEAD no
      path cancels the run's context while a viewer runs (the loop blocks
      in `p.exec` until the child exits, `tea.go:471`), so the thread is
      the structure R-LC-4 asks for and the cancel path the tests
      exercise is the tests' own. (3) `testplugin/main.go:390`: "the
      plugin's main context" exists nowhere (the plugin imports no
      `context` at HEAD): the context-carrying API on a bare context with
      its comment, the Z6 shape ruled right for `plugins/xcresult`'s
      `db.go:268`; a context that could end the child would defeat the
      spawnchild mode (the child exists to receive the host's group kill;
      `TestHostStopKillsPluginChildren` re-runs green). (4) gendocs-cli:
      `main` has no parent, so it passes a bare context down
      (behaviour-identical to `exec.Command`; no signal handling added);
      the three test call sites pass `t.Context()`. (5) `process.go:120`:
      the design's "(start's cleanup)" names no site at HEAD; the group
      kill lives in the reaper after Wait (`:160`) and in `kill` on a
      host stop (`:609`), and the directive says so. (6) `offline.go:213`,
      THE HEARTBEAT READ: `Boot(guard.ctx, ...)` in both callers, the
      guard's context cancelled by a real signal only, then the cleanup
      that closes the scratch; the heartbeat's lifetime is the SCRATCH's
      (`Close` ends it through `s.hb`), the browse phase's, never the
      ingest's budget: a thread would end the liveness mark with a
      caller's ingest timeout and let a later boot's sweep reap a live
      session, the wrong-lifetime fault 3.2 warns of. The scoped
      suppression of R-LC-4's owner-ended goroutine family
      (`host.go:453`'s precedent). (7) `offline.go:392`: the thread, a
      `ctx` parameter on `(*Scratch) Listen()` (`offline.go:389`, which
      takes none at HEAD), is compile-forced on two Z3 call sites
      (`internal/commands/full/report.go:110`, `internal/commands/full/tui_offline.go:65`,
      both `scratch.Listen()` today, `guard.ctx` once threaded); R-LC-8's
      cross-zone edit was not confirmed at the
      dispatch, so the reported line takes the scoped suppression naming
      the lifetime and THE RESIDUE is task 6's (Z3 named), of
      `routes_query.go:945`'s precedent. (8) THE TEST SEAM: no product
      seam was added; the statement's context is observed at the driver
      (a `driver.Conn` wrapper on the write pool over the same SQLite
      file), and the order is forced, never raced, by holding the write
      pool's single connection before the request: the detached statement
      WAITS in database/sql's pool (observed through `Stats().WaitCount`)
      until the test has cancelled the request and released the
      connection, and a context the pool finds cancelled answers the
      context's error there (the driver's own interrupt is a race the
      tests never depend on). (9) `internal/tui/main_test.go`: TestMain's
      fake-child branch, three lines (the children are the test binary
      re-exec'd, the Z3 and Z6 shape); each subtest its own marker (a
      stale one proves nothing). (10) One `//nolint:gosec // test:` in
      the TUI test (G703 reads the marker's path, handed down through
      the env, as tainted), Z3's form.

      THE TESTS. `internal/auth/context_detach_test.go` (new, package
      `auth`): `TestSessionTouchRunsDetachedFromRequest` (M-C2 the
      statement's context carries the request's value, read at the
      driver; M-C3 the touch lands after the request's cancel),
      `TestSessionReapRunsDetachedFromRequest` (the same two legs for
      the expired reap, Authenticate on its own goroutine since the reap
      is synchronous),
      `TestIdleReapRunsDetachedFromRequest` (the same two legs for the
      IDLE reap of a bearer session left past its window: the review's
      item 1, its red oracle added in the fix round; GREEN on the clean
      tree, `fix/R3-clean.log`),
      `TestKeyTouchRunsDetachedFromRequest` (the key touch, through
      `AuthenticateContext`), `TestKeyLookupRunsOnTheRequestContext`
      (M-C4: a request already cancelled stops the lookup, no touch is
      born), `TestMiddlewareKeyLaneHandsTheRequestContext` (the thread
      at `middleware.go:441`: the touch the middleware spawns carries the
      request's value and survives its cancel). GREEN under race on the
      final bytes, `just testf` with `-v`: `ok ... 152.492s`, five PASS
      (`mc2mc3mc4-green-final.log`; the 26 to 40 s a test is the
      package's own migration on a loaded box: `TestKeyLifecycle` alone
      reads 33 s, `compare-keylifecycle.log`), and again on the rebased
      tree among the auth families below. `internal/tui/exec_context_test.go`
      (new, package `tui`): `TestViewerEndsWithTheTUIContext` (M-C6, two
      legs: the edit round-trip's `$EDITOR`, the text attachment's
      viewer: the child starts, the TUI's cancel ends it),
      `TestOpenerOutlivesTheTUIContext` (M-C6's reading, three legs: the
      image and the text attachment's xdg-open, the browser: the opener
      starts and keeps running under a context the TUI has already
      cancelled), `TestDetachedFromKeepsValuesAndDropsCancel` (the
      helper's table: a value kept, the cancel not reaching, a deadline
      dropped). GREEN under race on the final bytes: `ok ... 7.828s`,
      `TestChooseOpener` and the three new ones PASS, five subtests PASS
      (`mc6-green-final.log`); no stray child after any run (`pgrep`,
      none killed). `api_v2_test.go`'s four `chooseOpener` calls follow
      the signature (compile-forced). RED UNDER THE FIFTEEN MUTANTS,
      each planted alone on the final bytes and restored byte-identical
      (`cmp`), only the targeted test red: the session touch on the
      parent context -> `context_detach_test.go:268: M-C3: the session
      touch did not land after the request's cancel`
      (`mutant-1-sessiontouch-parentctx.log`); on a bare background ->
      `:270: M-C2 the session touch: the detached context must carry the
      request's value, got <nil>` (`mutant-2-sessiontouch-barectx.log`);
      the expired reap on the parent context -> `:301: M-C3: the session
      reap did not land` (`mutant-3-sessionreap-parentctx.log`); on a
      bare background -> `:303: M-C2 the session reap: ... got <nil>`
      (`mutant-4-sessionreap-barectx.log`); the key touch on the parent
      context -> `:368` in the key touch test and `:425` in the
      middleware test, the same M-C3 in both
      (`mutant-5-keytouch-parentctx.log`); the middleware on a bare
      context -> `:427: M-C2 the middleware's key touch: ... got <nil>`
      (`mutant-6-middleware-barectx.log`); the lookup on a bare context
      -> `:389: M-C4: a cancelled request must stop the key lookup, got
      a usable key` (`mutant-13-keylookup-barectx.log`); the idle reap
      on the parent context -> `:337: M-C3: the idle reap did not land`
      (`fix/R1-idle-parentctx.log`); on a bare background -> `:339:
      M-C2 the idle reap: ... got <nil>` (`fix/R2-idle-barectx.log`);
      the editor
      without a context -> `exec_context_test.go:163: M-C6: the viewer outlived the TUI's
      cancel (still running 10s after it)` (`mutant-7-tui-editor-noctx.log`);
      the text viewer without a context -> the same line, that leg alone
      (`mutant-8-tui-textviewer-noctx.log`); the image opener on the
      parent context -> `:218: M-C6: the opener was refused by the TUI's
      cancel: context canceled` (`mutant-9-tui-image-opener-parentctx.log`);
      the text last-resort opener and the browser on the parent context
      -> the same line, each leg alone (`mutant-10-tui-text-opener-parentctx.log`,
      `mutant-11-tui-browser-parentctx.log`); the helper returning its
      argument -> all three opener legs at `:218` and the table test at
      `:248: the parent's cancel must not reach the detached context`
      (`mutant-12-tui-detachedfrom-identity.log`). The opener's
      HEAD form (`exec.Command`, no context) is BEHAVIOUR-IDENTICAL to
      the detach for a cancelled parent (nothing kills the child either
      way): no test can tell them apart, and the linter's verdict is the
      oracle there; the stated reading (the browser outlives the
      command) is the design's own for that case. The mutants ran on
      `e25e1e42`'s bytes; the rebase changed no line of this zone's
      hunks, and the continuation did not re-plant them. Mutants 14 and
      15 (the idle reap, the review's item 1) were planted alone on the
      fix round's rebased tree (`aa377704` plus the test), through the
      devtool (`just dev test`), `sessions.go` restored byte-identical
      after each; the test's 36 lines at `:305` moved the four citations
      past it (`:332`, `:353`, `:389`, `:391` read `:368`, `:389`,
      `:425`, `:427`); the logs under `lc7-logs/fix/` (`fix-round.log`).

      THE ORACLES. M-C1: the lane's own JSON on the final `e25e1e42`
      tree (`$HOME/.tmp-ci/lc7-after.json`, 1057 findings) holds ZERO
      `contextcheck` or `noctx` finding outside `internal/server` (the
      seven there are Z1's residue, above); the class reads 25 -> 7;
      `Report.Warnings` empty; no nolintlint finding on a file of this
      wave (the two in `internal/ops` are `jobs_test.go:276`, `:278`,
      standing). On the rebased tree the continuation reads M-C1 from
      the gate's own text output of its one `just lint` (every finding
      printed, the caps off; the owner's CPU rule: no third lint run):
      zero `contextcheck` or `noctx` finding outside `internal/server` (0 of the class there, 7 in it: Z1's residue, the same seven; `r2-mc1-class-outside-server.txt` empty); the two nolintlint findings the standing pair in `internal/ops/jobs_test.go` (`r2-lint-after.log`). The copy: the tip's committed
      file (567 in 60) seeded at `$HOME/.tmp-ci/lc7-baseline.txt`, the
      predecessor's written copy kept as
      `lc7-logs/baseline-copy-e25e1e42-written.txt` (1057 in 95, its own
      `write.log`); `write` on the rebased tree refused nothing and wrote
      `lint-baseline: written: /home/tobias/.tmp-ci/lc7-baseline.txt (2026-12-03 at a3f67386): 549 findings in 49 keys` (567 minus the class's 18, 60 minus its 11 keys; nothing refused) (`r2-write.log`); the gate through the copy, once, at
      the very end: `lint-baseline: green: 549 findings in 49 keys, none above the baseline (/home/tobias/.tmp-ci/lc7-baseline.txt, 2026-12-03)` (`r2-lint-after.log`). THE EVIDENCE DIFF
      (the copy against the tip's committed file, `r2-evidence-diff.txt`):
      the regenerated header line (`567 findings in 60 keys` at `c2750659` becomes `549 findings in 49 keys` at `a3f67386`); eleven keys DROPPED, the design's eleven: `cmd/gendocs-cli noctx 1`, `cmd/testorama-srv noctx 1`, `internal/auth contextcheck 4`, `internal/live contextcheck 1`, `internal/offline contextcheck 1`, `internal/offline noctx 1`, `internal/ops contextcheck 1`, `internal/plugin contextcheck 1`, `internal/plugin noctx 1`, `internal/plugin/testplugin noctx 1`, `internal/tui noctx 5`; nothing else moved (25 diff lines). NO GOSEC KEY LOWERED BY A CROSS-CLASS LINE
      (the eleven keys above are the whole movement). M-C2, M-C3, M-C4,
      M-C6: above. M-C7: `git diff scripts/lint-baseline.txt` empty
      (empty on the rebased tree (`r2-progress.log`, the LT line)); the gate's verdict names the copy. M-C8: a scratch void
      directive (`//nolint:contextcheck - void probe //`,
      `internal/live/bridge.go:156`) failed the guard before the linter
      ran (`lint-baseline: void //nolint directive at
      internal/live/bridge.go:156 ...` then `lint-baseline: RED: 1 void
      //nolint directive(s), nothing linted`, `mc8-guard.log`), the file
      restored byte-identical; the guard passed on the rebased tree in
      both of the continuation's runs. M-C9, ON `e25e1e42`: `just build`
      and `just vet` exit 0, gofmt clean (`build.log`, `vet.log`,
      `fmt.log`). The touched packages: `just testf '.' ./cmd/gendocs-cli
      30m` GREEN, `ok ... 34.356s` (the three call sites follow,
      `mc9-cmd-gendocs-cli.log`); `./internal/offline` GREEN, `ok ...
      182.553s` (`mc9-internal-offline.log`); `./internal/live` GREEN,
      `ok ... 450.400s` (`mc9-internal-live.log`); `./cmd/testorama-srv`
      GREEN, `ok ... 82.245s`, fifteen tests
      (`mc9-cmd-testorama-srv.log`), the listener's `TestSrvPortBinding`
      and the cold boot's `TestSrvStartupBudget` named with `-v`
      (`mc9-cmd-testorama-srv-named-v.log`); `internal/ops` (the heavy
      package) by family: `TestRunOneShotPassSQLite`,
      `TestAdvisoryPassLockOverlapPG`, `TestAdvisoryPassLockSQLiteNoop`
      (`mc9-internal-ops-families.log`, `mc9-internal-ops-named-v.log`);
      `internal/plugin` by family (forty tests: `TestHost`, `TestSupervis`,
      `TestRequiredPlugin`, `TestDispatchStop`, `TestHeartbeat`,
      `TestAdminStop`) GREEN, `ok ... 21.685s`
      (`mc9-internal-plugin-families.log`), eight named with `-v`
      GREEN, `ok ... 10.087s`, among them `TestHostStopKillsPluginChildren`
      (the spawnchild mode's group kill) and `TestHostLifecycleRoundTrip`
      (`mc9-internal-plugin-named-v.log`). `internal/tui` whole GREEN,
      `ok ... 73.872s` (130 tests, `mc9-internal-tui-whole.log`).
      `internal/auth` in alphabetical slices under race: `^Test[A-D]`
      GREEN `ok ... 238.335s` (`mc9-auth-batch-A-D.log`), `^Test[E-L]`
      GREEN `ok ... 1083.222s` (22 tests, `mc9-auth-batch-E-L.log`);
      `^Test[M-R]` was TERMINATED by signal 15 when the lane closed
      (`mc9-auth-batch-M-R.log`), `^Test[S-Z]` never ran; the property
      test named, `TestPATScopeMonotonicityProperty`, PASS `ok ...
      849.599s` on the re-run of the same tree (`mc9-auth-property-v-rerun.log`;
      its first run failed once at load 136 on the test's own loopback
      client, `context deadline exceeded`, `mc9-auth-property-v.log`).
      M-C9, ON THE REBASED TREE (the continuation, under the CPU rule):
      `just build` and `just vet` exit 0, gofmt clean over the tree and over the 22 paths (`r2-build.log`, `r2-vet.log`, `r2-fmt.log`, `r2-fmt-zone.log`); `internal/tui` whole GREEN `ok ... 67.125s` (`r2-tui-whole.log`); `internal/plugin` by family (`TestHost`, `TestSupervis`, `TestRequiredPlugin`, `TestDispatchStop`, `TestHeartbeat`, `TestAdminStop`, `TestProcessGroup`, `TestPluginExitK`) GREEN `ok ... 22.458s` (`r2-plugin-families.log`) and eighteen named with `-v` GREEN `ok ... 7.155s`, among them `TestHostStopKillsPluginChildren`, `TestHostLifecycleRoundTrip`, `TestProcessGroupGone`, `TestPluginExitKillsGroupQuietly` (`r2-plugin-named-v.log`); `cmd/testorama-srv` named: `TestSrvStartupBudget` PASS (the cold start 368 ms against the 500 ms budget; its quiet-box leg SKIPPED itself, "under load, not measurable here", the box at 61% busy), `TestSrvJobsOneShotPG` and `TestSrvPortBinding` PASS, `ok ... 114.648s` (`r2-srv-named-v.log`); `cmd/gendocs-cli` (light) whole GREEN `ok ... 28.567s` (`r2-gendocs-cli-whole.log`); `internal/live`'s `TestBridge*` family, five, PASS `ok ... 137.495s` (`r2-live-bridge.log`); `internal/offline` by family (`TestListen`, `TestListenerClose`, `TestBoot`, `TestSweepReaps`, `TestFixtureBoot`; six) PASS `ok ... 184.907s` (`r2-offline-families.log`); `internal/auth` by family (`TestSession`, `TestKeyLifecycle`, `TestKeyTouch`, `TestKeyLookup`, `TestKeyLastUsed`, `TestKeyExpiry`, `TestMiddleware`, `TestBearerSession`, `TestTokensAndPass`, `TestPATWildcard`, `TestPATMintAndUse`, `TestPATCeiling`, `TestRevoke`, `TestPerKeyLimiter`, `TestPrincipalForProject`, `TestValidTokenFormat`: 35 tests, the five new among them) PASS `ok ... 915.864s` (`r2-auth-families.log`); `internal/ops` named `TestRunOneShotPassSQLite`, `TestAdvisoryPassLockOverlapPG` (docker up), `TestAdvisoryPassLockSQLiteNoop`: the first run RED on `TestRunOneShotPassSQLite` alone, `oneshot_test.go:47: pass: jobs pass: migrate: db: migrate up: partial migration error (type:sql,version:55): context deadline exceeded` at 30.10 s, the test's own 30 s budget (`r2-ops-named-v.log`; the box at load 15 to 26, the migration set the same at the tip as at `e25e1e42`), the same bytes GREEN on the re-run alone at load 5.65: `--- PASS: TestRunOneShotPassSQLite (9.32s)`, `ok ... 10.502s` (`r2-ops-oneshot-rerun.log`): the box's, not the zone's (the zone's one hunk in `oneshot.go` sits in `AcquireAdvisoryPass`'s release closure, which the SQLite path never reaches; the migrate at `:90` runs on the test's own context). The property test was not re-run by the continuation (its green above stands: the rebase changed no byte of `store.go` or `middleware.go`, and `sessions.go`'s one incoming hunk is RevokeAllForUser's).
      The vocabulary gate exit 0, `vocab: OK`, 3039 files walked, (`r2-vocab.log`; on `e25e1e42`:
      `vocab: OK`, 3033 files walked, `vocab.log`); the word 0 over the
      diff and the new files; no em dash on an added line
      (`added-lines.txt`: 805 added lines, 0 and 0); `openspec validate
      fix-lint-context --strict` valid, before and after this note was written (`r2-openspec-validate.log`).

      THE FILES TOUCHED: `internal/auth/sessions.go`, `store.go`,
      `middleware.go`, `internal/live/bridge.go`, `internal/ops/oneshot.go`,
      `internal/tui/exec.go`, `model.go`, `run.go`, `view.go`,
      `command.go`, `internal/offline/offline.go`, `internal/plugin/host.go`,
      `process.go` (the directive on `:120`; gofmt realigned the two
      trailing comments beside it), `internal/plugin/testplugin/main.go`,
      `cmd/gendocs-cli/main.go`, `cmd/testorama-srv/serve.go` (sixteen
      product files); the NEW `internal/auth/context_detach_test.go` and
      `internal/tui/exec_context_test.go`; compile-forced follows in
      `internal/tui/api_v2_test.go` (four calls), `internal/tui/main_test.go`
      (TestMain's branch), `cmd/gendocs-cli/main_test.go` (two) and
      `cmd/gendocs-cli/docs_mdx_test.go` (one); this directory. Nothing
      outside Z7 edited.

      THE RESIDUE (task 6, Z3 named): `internal/offline/offline.go:392`
      keeps its directive until `(*Scratch) Listen()` (`:389`) takes a
      `ctx` with its two callers, `internal/commands/full/report.go:110`
      and `internal/commands/full/tui_offline.go:65`, passing `guard.ctx`
      (the serve's own context,
      cancelled by a real signal only); then the directive goes
      (nolintlint flags it unused the moment it is).

      OBSERVATIONS OUTSIDE THE FINDINGS (not fixed): Z1's residue line
      `routes_reports.go:231` (`s.keys.Authenticate(token)`) now reads
      "Function `Authenticate` should pass the context parameter" in the
      linter's mouth (the wrapper's call site, the same line, the same
      key at 7): when task 8 threads it, `AuthenticateContext(r.Context(),
      token)` is the call. `internal/server/middleware_auth.go:277`
      `s.keys.PinnedVersion(auth.TokenFromRequest(r))` resolves the
      versioning middleware's key pin through `PinnedVersion`, hence the
      wrapper on a bare context: its lookup and touch run on no
      request's context (no finding of this class: no context is in
      scope inside `PinnedVersion`); named for the owner. golangci-lint's
      runner lock is machine-wide (Z6's note): this lane's lint legs
      serialized behind other lanes'. No Go battery, no race slot,
      no `pkill` on a test binary, `pgrep` only to count stray children,
      none found.

- [x] 5. THE MASTER LOWERS THE COMMITTED FILE at each landing (the
      master alone). The wave's code lands by strict pathspec; on the
      committed tree the master runs `bash scripts/lint-baseline.sh
      write` (which refuses any rise or new key), reads the file's diff
      against the lane's evidence (the same keys lowered or dropped,
      the same numbers, plus nothing; a gosec key lowered by a
      cross-class line quoted with its class named: none is expected,
      the two G118 sites stay L5's), and
      lands the file as its own commit; then the committed-tree
      battery, its lint leg green with the lowered file. ORACLE: the
      battery's log shows `lint-baseline: green` with the lowered
      total; `git log` shows the code commit and the file commit
      consecutive; the file's diff is lowered counts and dropped keys
      only; the vocabulary gate; no em-dash on an added line (a grep
      over the diff, zero).
      (DONE FOR WAVE 1, 2026-12-01: the code at a0a4b9c9 (the eleven
      paths by strict pathspec: nine product files, the test file, this
      directory; no em dash on an added line, 0; the vocabulary gate
      0), THE FILE at 4b96f619, consecutive: `internal/server
      contextcheck 16` to `1`, the one key the wave lowered, nothing
      risen, no new key, the diff two lines (the count and the
      regenerated header); `just lint` on the committed tree GREEN:
      2472 findings in 193 keys. THE REVIEWS OF RECORD: the opus product
      review (4072ac28) FIX-FIRST on one item, the two cleanup detaches
      unpinned, fixed from the reviewer's own prototype
      (`cleanupContext`, `TestCleanupContextDetachesFromParent`),
      byte-identical to it (42 lines of 42), the two mutants red at
      :188 and :191, the batch-1 family green at 194 s; the sonnet
      tests review (5c331c18) FIX-FIRST on one item, the gate test's
      probe-value leg, folded (c8182938) and re-reviewed APPROVED
      (04298e40). The master's verification before the commit: the
      four tests PASS, gofmt, vet, validate. THE COMMITTED-TREE BATTERY
      follows in the ledger. The residue for task 6 at
      routes_plugin.go:1292 (the breaker-close chain, Z5's).)

- [x] 6. THE HELD FILES (the residue): the files a wave could not take
      because another lane held them (`internal/triage/retriage.go`'s
      four findings if `add-retriage-hold-point`'s lane held it; a
      cross-zone file of R-LC-8 if its package's lane was open OR if a
      lint lane of any class held the file's zone, the zone named in
      the note). The
      master schedules this task when each holder has landed; a file
      never held was paid in its wave and this task records it. ORACLE:
      M-C1 for the files; M-C9; the evidence diff; the master's
      lowering as in task 5. REVIEW: OPUS on the product files (the
      retriage reading of design 3.2 among them).
      (TAKEN 2026-12-04, the lane impl-lint-held-files, the clone
      `$HOME/.tmp-ci/lint-held-clone`, the commit after the mechanical
      class's on `4093aaed`; the worktree and the baseline file never
      touched. THE READING, fresh and private
      (`lint-held-logs/reading-before.json`): `internal/server
      contextcheck 7`: the recorded 1 of tasks 1 and 5 (the
      breaker-close chain, reshaped since into
      `ResetPluginProducer->resetPluginProducerRecords`, now at
      `routes_plugin.go` :1319) and the SIX of task 8's Z1 revisit
      list (`routes_admin.go` :421, `routes_oidc.go` :437,
      `routes_plugin.go` :1305, `routes_reports.go` :231,
      `routes_users.go` :439 and :588), taken here under the master's
      brief of the day (the files free: the fixture lanes landed, Z1
      held by no lane), each under design 3.5's law, a fix or the
      scoped directive. THREE THREADS. (1) `SessionIDByToken` takes
      `ctx` first (R-LC-1; the store's every other method already
      did) and its lookup runs on it: `routes_oidc.go` :437
      (`handleOIDCClaim`), `routes_users.go` :439 (`handleLogout`)
      and :588 (`handleMyPassword`) pass `r.Context()`; the two test
      callers in `internal/auth/users_test.go` pass theirs. THE PIN
      (M-C4), `TestSessionIDLookupRunsOnTheRequestContext` in
      `internal/auth/context_detach_test.go`, the key lookup's shape:
      a live context resolves the token to its id, a request already
      cancelled answers "" (the pool answers the context's error
      before the driver runs); THE MUTANT (the bare context inside
      the lookup) red: "M-C4: a cancelled request must stop the
      session lookup, got the id ..." (`mutant-m4-session-lookup.log`),
      the file restored byte-identical
      (`mutants-context-restore.txt`). (2) `ResetPluginProducer(ctx,
      pluginID)` and `resetPluginProducerRecords(ctx, producer, path)`
      take `ctx` first and `breakerClose` audits under it (its own
      contract: the row is written on the path that closed the
      circuit, never detached): `handlePluginEnable` passes
      `r.Context()`; `AttachPluginDetectors`, the server's wiring call
      with no request in scope, passes a bare context as before, its
      comment saying so; the fixture lane's note at the reshaped site
      ("task 6 threads it from the handler") is paid and gone; the
      five test callers in `plugindetector_records_test.go` pass
      theirs. THE PIN (M-C2),
      `TestPluginResetAuditsUnderTheCallersContext`: a value planted
      on the caller's context is observed where the reset's audit row
      is written; THE MUTANT (the bare context inside the reset) red:
      "M-C2: ... got , want \"the enable request\""
      (`mutant-m5-reset-audit.log`), restored byte-identical. (3)
      `routes_reports.go` :231 (`viewerAuthenticate`) calls the ruled
      sibling `AuthenticateContext(r.Context(), token)` (R-LC-6; wave
      1's M-C2/M-C3 pins on the store stand); the viewer auth families
      re-run. TWO DIRECTIVES, design 3.5's form on the reported line:
      `routes_plugin.go` :1305 (`rt.host.EnablePlugin(id)`, R-LC-4,
      the ruled `Start` supervisor's family: `EnablePlugin` takes no
      context, its `supervise` goroutine ends at the host's Stop or a
      disable through the loop's own gate, and `spawnAndHandshake`'s
      timeout bounds only the handshake: a thread would end a
      supervisor when a request's budget does);
      `routes_admin.go` :421 (`s.cfgMgr.Reload()`, R-LC-2's no-root
      clause: `config.Manager` has no root context at HEAD, its
      `StartWatching` goroutine ends at `Stop` and calls the same
      `Reload`, and a request-derived context reaching `resolve`'s
      overrides read, which is LOGGED AND SKIPPED on failure, would
      swap in a snapshot without the overrides: the naive thread is a
      hazard, read first; a root for the manager is a lifecycle change
      outside this class, ledgered). THE GATES: gofmt 0; vet 0; the
      families green under race through the devtool: auth 135.9 s
      (the session and key families with the new pin), triage 25.0 s
      (the plugin reset family with the new pin), server 300.3 s (the
      config reload, plugin enable, logout, password, OIDC session
      and report viewer auth families by name). A SLIP OF THE LANE,
      named: the first planting of the two mutants ran on package
      paths without `./` (two build failures, not readings), and
      their restore by `git checkout` dropped the uncommitted thread
      edits of the two product files: both re-applied byte for byte,
      the mutants planted again from saved copies and restored
      against sha256. THE READING AFTER, fresh and private
      (`reading-after-context.json`): ZERO findings, ZERO keys, no
      warning, the linter's exit 0. THE EXPECTED BASELINE at this
      class's landing (after the two others'): 7 findings in 1 key to
      0 in 0, the debt list at its end. The report:
      `_work/briefs/impl-lint-held-files.report.md`.)

- [x] 7. THE ARCHIVE (the master's, after task 6's landing and its
      battery). The change cannot archive while a key of this class
      (`contextcheck`, `noctx`) remains in `scripts/lint-baseline.txt`,
      or while a finding of the class is BLOCKED and unrouted; it
      cannot archive before `fix-lint-resources` has archived (the
      delta stands on L3's letter: archived first, the main spec would
      get L3's close form early; archived after L4, L3 would silently
      revert the context clause); at the archive, diff the delta's
      block against the main block: only the R-L3 hunk and the two
      scenarios differ. ORACLE:
      `grep -E ' (contextcheck|noctx) [0-9]+$' scripts/lint-baseline.txt`
      prints nothing; the file's header still names the four owner
      changes; `fix-lint-resources` is under
      `openspec/changes/archive/`; the diff of the delta's block (in
      `openspec/changes/fix-lint-context/specs/security/spec.md`)
      against the main block (`openspec/specs/security/spec.md`) shows
      only the R-L3 hunk and the two scenarios;
      `npx --no-install openspec validate fix-lint-context
      --strict` passes; the archive commit carries the change under
      `openspec/changes/archive/` with the tasks' DONE notes whole.

- [x] 8. THE FRESH CACHE'S RESIDUE (fix-lint-gate-fresh-cache, design
      R-C3; the master schedules it; paid before the archive, which
      task 7's oracle forbids while a key of this class remains). The
      EIGHT findings the day's warm linter cache hid from the baseline's
      two keys: `scripts/lint-baseline.txt` records
      `internal/server contextcheck 1` and `internal/triage
      contextcheck 48` where a fresh, private cache reads 7 and 50 (the
      keys' correction lands with that change, R-C2); the seventh
      server finding is the recorded 1 (`routes_plugin.go:1285`, the
      `breakerClose` chain, tasks 1 and 5's residue; `:1292` in the
      design's reading at `e7d94975`), NOT this task's. The other
      EIGHT, real `contextcheck` findings on a fresh cache at
      `5bf61b23`, by file and line: Z1, a REVISIT of wave 1
      (`internal/server` product files, six): `routes_admin.go:421`
      (`Reload->resolve`), `routes_oidc.go:437` (`SessionIDByToken`),
      `routes_plugin.go:1271` (`EnablePlugin->supervise->spawnAndHandshake`;
      `:1278` in the design's reading, the file moved seven lines up at
      `5bf61b23`), `routes_reports.go:231`
      (`Authenticate->touchLastUsed`), `routes_users.go:439` and `:588`
      (`SessionIDByToken`); Z5 (`internal/triage` product files, two):
      `jsdetector_service.go:992` and `jsrun.go:136`
      (`jsRunnerGet->NewPool->worker->slotRun`). The same law as every
      other finding of the class (design 3.5): a real fix, or the
      scoped directive under 3.5's form; a product fault BLOCKED with
      the finding in the task note and routed. THE ORDER: the two of Z5
      ride with wave 3's Z5 list (task 3) if that wave is still open
      when the master dispatches it, and are paid here otherwise; the
      six of Z1 are taken when no lane holds Z1 (the one-owner law, the
      preamble). THE READING IS FRESH: the lane's lint leg and its
      `write` on its copy run through `scripts/lint-baseline.sh` on the
      private cache it creates (fix-lint-gate-fresh-cache R-C1); a
      reading taken through a reused cache is void (R-C5), so a lane
      that started before that change's landing re-copies the corrected
      committed file before its next `write`. ORACLE: M-C1 (the eight
      by file; `internal/server contextcheck` and
      `internal/triage contextcheck` read zero on the lane's copy,
      from the corrected 7 and 50); M-C7; M-C9 (`just testf '.'
      ./internal/server` with the heavy manifest's ceiling,
      `./internal/triage`); the evidence diff per key; the master's
      lowering as in task 5. REVIEW: OPUS on the product files, the
      reviewer reading on a fresh cache.

## THE LANDED WAVE (the master's note, 2026-12-04 08:50 by the box clock)

- Task 3, wave 3 (Z5 with Z6): the Z5 half at `cb8e1711` (the baseline
  `c1f1bbe7`: the debt list at 1082 in 106), the Z6 half at `ec838711`.

## THE MASTER'S NOTES (2026-12-05)

- Task 6 DONE: the residue paid at 471d6d01 (`c67efba5`: the seven
  server contextcheck findings: five threaded to the request context
  (the OIDC claim, logout, the password change, the viewer
  authentication, the ResetPluginProducer chain), two directives in the
  class's form with true facts (`EnablePlugin` takes no context and its
  supervisor goroutine outlives the request; `Reload` under the no-root
  clause); the sonnet review APPROVED-WITH-FOLDS).
- Task 8 DONE: the fresh cache's eight: the two of Z5 paid in wave 3's
  Z5 half (cb8e1711), the six of Z1 by task 6 above; `just lint` reads
  no contextcheck finding tree-wide on 2026-12-05.
- Task 7 DONE: `fix-lint-resources` archived first (this delta's block
  stands on L3's letter); the battery's legs read individually on the committed tree on
2026-12-05 (the quiet readings of record: `just lint` `0 issues.`, the
sweep 61 packages `ok`, the web leg's two allowed reds, the builds and
the strict docs build; the server battery's cut at its 20 m alarm is a
ledger item, `fix-server-battery-bound`: R1 and R2 landed, its cost
setter owed a quiet proof run). Archived.
