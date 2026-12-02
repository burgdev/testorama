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

- [ ] 2. WAVE 2, Z3 (`cmd/testorama`, `internal/commands`,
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

- [ ] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5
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

- [ ] 4. WAVE 4, Z7 ALONE (design 4.7; 18 findings, 11 files). THE SIX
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
      scoped suppression, the group kill named). ORACLE: M-C1 (Z7 by
      file; the eleven keys read zero on the copy); M-C2, M-C3 for the
      session detach; M-C6; M-C7; M-C8; M-C9 (`just testf '.' ./<package>`
      per touched package; the auth suites and the property test
      named); the evidence diff per key. REVIEW: OPUS on the product
      files (`sessions.go`, `middleware.go`, `bridge.go` among the six
      named), sonnet on the added tests; the reviewer re-plants the
      detach's mutant and the shutdown's.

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

- [ ] 6. THE HELD FILES (the residue): the files a wave could not take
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

- [ ] 7. THE ARCHIVE (the master's, after task 6's landing and its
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
