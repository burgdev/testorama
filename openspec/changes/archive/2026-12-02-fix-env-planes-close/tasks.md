# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". The spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review (sonnet,
`review-medium`: the change is small and mechanical in the test files,
and bounded in the server) follows the last implementation task;
fix-first verdicts get a fix round. Implementers never commit; the
master lands by strict pathspec and re-checks the committed tree.
Commands go through `just` (`just testf <Focus> <pkg>` for a focused
run, `just check` for the lane gate); raw `go test` is forbidden in a
lane. THIS SPEC WAS DRAFTED ON SONNET as a fallback while the
implementation model (GLM) is rate-limited until 17:30 on 2026-11-30;
AN OPUS SPEC REVIEW OF RECORD FOLLOWS BEFORE ANY IMPLEMENTATION (task
0), and no task below starts until its verdict is folded. Every task
names its ZONE (design section 3) and its ORACLE (design section 2,
R-E5). THE ORDER: zone S (task 2) before zone T (task 3), because the
helper's contract and the pin are green only once `Close` settles the
plane. SECURITY-CRITICAL SURFACES: none; the change touches lifecycle
and tests only, and the plugin plane's teardown order (audit rows
before the database closes) is the one invariant to keep. Vocabulary
law: `testrun`/`testcase` (the gate's grep stays 0); the word that
means "to start" with l-a-u-n-c-h exists nowhere in this change's text
or code. The owner's explicit instructions ARE spec content: none came
with this change beyond the ledger section carried verbatim in
`proposal.md`; a deferred item comes back BLOCKED with its wording.

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
      sections 2 (R-E1 to R-E6: the teardown on `Close` in production
      too, the derived context and the bounded wait, the analytics
      loop, the helper's order and the static law, the oracle's count,
      pin and mutant) and 5, and on the two added requirements
      ("Server.Close settles the planes it owns", "Every test env
      closes its server before its database"). It re-reads the cited
      lines against the tree and the archived `add-plugin-system`
      design (`:255`, `:324`). The open questions Q-E1 to Q-E3 (design
      6) get the owner's word or the reviewer's recommendation, none
      gating. ZONE: none, a reading. ORACLE: the review record; `npx
      --no-install openspec validate fix-env-planes-close --strict`
      ends `Change 'fix-env-planes-close' is valid`.
      ROUND 1 (opus, fresh, 2026-11-30): FIX-FIRST on eight items,
      folded on the sonnet FALLBACK (GLM's rate limit until 17:30).
      The review of record is `_work/briefs/spec-review-env-planes-opus.
      round1.md`. THE MASTER'S RULINGS on the choices it left: item 1
      takes (b), the production claim (reason 1) is dropped, R-E1's
      reason 2 and test hygiene stand, the question whether the full
      server's stop path should call `Close` goes to the owner BLOCKED
      (design 6, Q-E4) and `internal/offline/offline.go:382` is listed
      as a known site outside scope; item 2 NARROWS the delta (`Close`
      cancels and waits, bounded, for the tus pool, the plugin plane and
      the analytics forward loop; the jobs, triage and tracker planes
      keep their caller-owned lifetime, said in the delta and in
      `Close`'s doc comment's rewrite) and the one-helper derivation is
      the owner's follow-up question (Q-E5); items 3 to 7 exactly as
      the review wrote them (the reload guard under `rebuildMu` with its
      pin; `NewWithVersions` and the law's two acceptance rules; 42
      constructions, a seed not a bound, four missing sites; at most the
      baseline with its own stack-printing loop and the generic frame
      string struck; the teardown-rows pin defined); item 8: the order is
      the helper's contract and the code review checks it; Q-E1 ruled
      10 s with the 15 s worst case (5 + 10) in the delta, Q-E2
      included with the `AfterFunc` note, Q-E3 a Go test beside the
      helper inside `just check`. THE RE-REVIEW is OWED (a fresh opus
      pass) on the logic items 1, 2, 3, 4, 6 and 7 before task 1
      starts; items 5 and 8 are mechanical. BLOCKED, carried as the
      master's question, from the review's item 1 (round1.md:22, where
      the review wrote: "(a) add `srv.Close()` to `full/serve.go` after
      `Shutdown`, as a new zone and task (a production behaviour change,
      so it needs the owner's word); or (b) carry it to the owner as
      BLOCKED and drop the production claim"): "should the full
      server's stop path, internal/commands/full/serve.go:311-317, call
      srv.Close() after httpSrv.Shutdown so the plugin plane tears down
      on graceful stop? a production behaviour change".
      ROUND 2 (opus, fresh, 2026-11-30): items 2 and 6 RIGHT; FIX-FIRST
      on 1a, 1b, 3, 4a to 4c, 7a, 7b, folded on the sonnet FALLBACK; a
      short third confirmation of those spots owed. The review of
      record is `_work/briefs/spec-review-env-planes-opus.round2.md`.
      (THE THIRD CONFIRMATION, opus, fresh, 2026-11-30: every fixed
      spot RIGHT (the guard's extra placement before the off branch's
      writes at `:484` harmless, the delta's own words requiring it);
      two text fixes folded by the master: the section 5 risk sentence
      now the Impact wording (Close ends the analytics loop and the
      hostless plane at `cmd/testorama-srv`'s stop, an in-flight event
      up to 5 s), and `routes_analytics.go` in the proposal's zone
      list. THE SPEC'S DEBT IS CLOSED on the reviewer's words, no
      fourth review.)
- [ ] 1. THE INVENTORY (zone: none, a reading; design 1.3, R-E4). A
      list of EVERY server construction in the test files (`server.New`,
      `server.NewWithOptions`, `NewWithOptions`, `NewWithVersions` in `internal/server/
      *_test.go`, and a grep of `cmd/testorama-srv/*_test.go` and the
      other packages for the same constructors) and every
      `httptest.NewServer(` site, each in the DONE note's shape: `file:
      line | var | how it is served (helper, inline Handler(), second
      server over a shared database, stub double) | does its cleanup
      call this server's Close before the database closes (yes / no /
      yes by a named helper) | the action (none, adopt the helper,
      add Close after its cancel)`. The seed counts the spec lane read
      by the review's `go/parser` probe at `77e51187` (a SEED, not a
      bound): 71 `httptest.NewServer(` sites (46 serving a `Handler()`,
      25 serving a stub), 42 server constructions (`New`,
      `NewWithOptions`, `NewWithVersions`), 8 closing in their own
      function, 1 closing through `stopDetServer`, 33 with no `Close`
      there; the earlier file-level list of 28 files, which omitted four
      unclosed sites (`it_analytics_test.go:72`, where the cleanup
      closes the listener and the database only; `it_version_test.go:87`
      and `it_auth_test.go:352`, both `NewWithVersions`;
      `it_remoteimport_stream_test.go:91`, a second server over
      `newEnv`'s database whose cleanup closes only the listener), is
      redone by the exact table. The earlier list by file was
      `it_auth_fixes_test.go` (2), `it_auth_pen_test.go` (2),
      `it_auth_test.go` (3), `it_files_isolation_test.go` (2),
      `it_mcp_test.go`, `it_notify_test.go`, `it_obs_test.go` (2),
      `it_plugins_test.go`, `it_projectcreate_test.go`,
      `it_refgrammar_property_test.go`, `it_remoteimport_identity_test.go`,
      `it_remoteimport_test.go` (3), `it_security_tenancy_postgres_test.go`,
      `it_snapshot_test.go`, `it_storage_ops_test.go`,
      `it_tls_trust_test.go`, `it_tracker_test.go`, `it_triage_test.go`
      (2), `postgres_test.go`. The task ends with the EXACT count and
      the list (including the helpers that return a server, judged by
      their own body), and with the frames of the plane's goroutines
      read from a real goroutine dump (the oracle's frames, R-E5; the
      generic consumer prints as `poolConsume[...]`), never from the
      design's list. It also lists the known sites outside scope
      (`internal/offline/offline.go:382`, and the full server's stop
      path, Q-E4). ORACLE: the note carries the table, the exact
      counts (constructions, `Close`d, not `Close`d, stubs), and the
      frame list with the dump it came from; `just` runs nothing in
      this task.
- [ ] 2. THE SERVER-SIDE CHANGE (zone S: `internal/server/routes_plugin.go`,
      `routes_analytics.go`, `server.go`). R-E2, R-E3: the plugin
      plane's `runCtx` derived from `JobsCtx` (nil = Background) and
      cancelled by `Close` through `context.AfterFunc` on `s.baseCtx`,
      its cancel and the `AfterFunc`'s stop released by the plane's own
      teardown; the analytics loop's context derived the same way, with
      a `done` channel the loop closes on return; `Close`'s bounded
      waits (the tus wait first, then the plugin plane's
      `WaitPluginTeardown` and the analytics `done` under one
      `pluginCloseWait` timer: a var, 10 s, so the worst case is 15 s)
      and the log-and-proceed warning; THE RELOAD GUARD: `rebuildPlugins`
      re-checks `p.runCtx.Err() != nil || s.baseCtx.Err() != nil` under
      `rebuildMu` AFTER the previous generation's reap (`<-rt.done`,
      `routes_plugin.go:481`) and BEFORE `ensurePluginTokens` (`:504`),
      the first write and spawn, and returns early when it holds (an
      entry check may be added, never instead), and the idle watcher
      takes `rebuildMu` before it reads `p.runtime`; `Close`'s DOC COMMENT
      (`server.go:638` to `:645`) REWRITTEN to say the plugin plane and
      the analytics loop now also end on `Close` while the jobs, triage
      and tracker planes on an explicit `JobsCtx`, `TriageCtx` or
      `TrackerCtx` keep the caller's lifetime; the stale comments
      ("production never cancels", `routes_plugin.go:230`, `:292` to
      `:298`, `:359` to `:363`) rewritten to what is now true. A server
      test beside the change pins: the wait's idempotence and the
      wedged-close warning (the tus pool's pin is the precedent: a
      var-shortened bound and a substituted never-settling plane), that
      a `Close` AFTER the caller's cancel returns at once, THE
      TEARDOWN-ROWS PIN (design R-E5: a slowed `p.book`, a few describes sent, for
      example 3 at about 200 ms each and under `pluginCloseWait`, the
      bookings read immediately after `Close` returns, no polling; not
      buffered audit rows, which the drainer writes as they arrive),
      and THE RELOAD-AFTER-CLOSE PIN (a reload after `Close` loads no
      host, spawns no process, attaches no generation). ORACLE: `just
      testf '^Test(Plugin|Notify|Detector|ServerClose|Close|Analytics)'
      ./internal/server` (the `^Test(…)` grouping anchors `Test` once for
      every family; the `^(TestPlugin|…)` form the round-1 runs used
      anchors every alternative and ran only `TestPlugin*` — code review
      round 2, item 2) and `just testf '^TestJSDetector'
      ./internal/server` (the env the fold edited, matched by neither
      form), with the named mutants red (remove the
      `AfterFunc` line: the teardown-rows pin fails (the plane never
      settles; `Close` gives up at the var-shortened bound with the
      describes unbooked), and task 3's serial pin once it exists; remove
      `Close`'s wait: the teardown-rows pin fails, and the serial pin
      does NOT; remove the reload guard: the reload-after-`Close` pin
      fails); the plugin, notify, detectors and storage-ops suites
      green; `just check` is the master's, after the review.
      CODE REVIEW ROUND 1 (the GLM FALLBACK, review-high; the record is
      `_work/briefs/code-review-env-planes.round1.md`; the opus
      confirmation is owed at 23:20 on the fold): FIX-FIRST on two
      items, both folded in the fix round, plus the two recommended
      pins and the widened oracle. ITEM 1 (`routes_analytics.go`): a
      plane that booted OFF on either boot refusal (an unknown
      provider; a refused describe, plausible's auto-tracking script)
      never started its loop, so `done` stayed open and the AfterFunc
      registration live, and EVERY `Close` paid the whole
      `pluginCloseWait` with the spurious "forward loop did not settle"
      warning, a cost this change introduced (`TestAnalyticsBootRefusal`
      8.59 s at `3eebee9f` against 19.44 s on the lane's tree; 10 s at
      every graceful stop of a refused config at `cmd/testorama-srv`).
      Folded as written: `p.settle()` before each of the two early
      boot-refusal returns, the goroutine's three defers replaced by
      `defer p.settle()`, and the `settle` method (done closes,
      afterStop, cancelRun) with its comment. PIN:
      `TestServerCloseAnalyticsBootRefusalSettlesAtBoot` (two real
      servers, `Analytics{Provider: "nope", ...}` and the plausible
      auto-tracking script; `analyticsLoopDone()` closed and
      `afterStop()` false, read BEFORE `Close`; `bootClosePinServer`
      gained a `mutate func(*config.Config)` parameter), green, and RED
      at `:471` on both subtests under the mutant that removes the two
      settle calls (each subtest then takes 15 s: its own cleanup's
      `Close` pays the bound). ITEM 2 (`server_close_internal_test.go`):
      the "both wedged, one deadline" assertion could not fail under
      the mutant it names (at the 60 ms bound a per-wait deadline costs
      120 ms and passes). Folded as written: `pluginCloseWait = 200ms`
      before `s4`, the threshold 300 ms, 60 ms restored after; RED at
      `:121: two wedged planes took 401.13ms` under the two-deadline
      mutant, green as written. THE TWO RECOMMENDED PINS, in the same
      round as written: `TestServerReloadParkedInTheReapStartsNothingAfterClose`
      (THE GUARD'S-PLACEMENT PIN: a stub runtime with a done channel,
      `onPluginsReload` with plugins enabled, parked in `<-rt.done` by
      `rebuildMu.TryLock()` failing, `Close` in a goroutine,
      `close(rt.done)` 200 ms later; asserts `!everRan && runtime ==
      nil`, no pepper row, `planeDone` closed; RED at `:363:
      everRan=true runtime=0x0` under the entry-check-only mutant, while
      the lane's `TestServerReloadAfterCloseStartsNothing` PASSES under
      it) and `TestServerCloseWaitsOutARebuildInFlight` (THE
      IDLE-WATCHER-LOCK PIN: `rebuildMu` held, `Close` in a goroutine,
      `planeDone` NOT closed after 150 ms, a runtime published and the
      lock released, still not closed, then `stopAuditDrainer()` and
      `close(rt.done)` and `Close` returns; RED at `:408` under the
      watcher-without-the-lock mutant, the five lane pins PASS under
      it). ORACLE, the regex WIDENED to Analytics (the review's point):
      `just testf '^(TestPlugin|Notify|Detector|ServerClose|Close|
      Analytics)' ./internal/server` on the quiet box `ok 202.861s`,
      no race [CORRECTED BY ROUND 2: that regex anchors every
      alternative and ran only `TestPlugin*` — NO Notify, Detector,
      ServerClose, Close or Analytics test ran in it; the corrected
      oracle and its result are in the round 2 note]; the pins `ok
      75.208s`; `just lint` on the scratch baseline `green: 2487 findings in 193 keys, none above the
      baseline`; the vocabulary gate 0 on the diff; `openspec validate
      --strict` valid. Logs: `$HOME/.tmp-ci/ep-fix-logs/`.
      CODE REVIEW ROUND 2 (the opus confirmation of 2026-12-01, fresh;
      the record is `_work/briefs/code-review-env-planes.round2.md`,
      CORRECTED, FIX-FIRST on two items; this round folds both). ITEM 1,
      THE DETACH RACE (`routes_plugin.go`, the idle watcher): with a
      host attached, `Close` could return before `host.Stop` finished
      and the `plugin.stopped` row was lost — `detachRuntime` clears
      `p.runtime` BEFORE `stopRuntime`, and the idle watcher, waking on
      the same `runCtx.Done()`, read "idle" in that window and stopped
      the drainers under the running teardown. The race predates the
      change (1 of 8 at `3eebee9f` on the old path; 4 of 8 on the
      lane's tree); the change makes `Close` promise it away (the
      server-ops delta's "every buffered lifecycle audit row written, …
      the host stopped"), so it is fixed here. FOLDED as the record
      directs (design R-E2, THE DETACH RACE): a `lastGen *pluginRuntime`
      field on `pluginPlane`, set beside `p.runtime = rt` in
      `startPluginRuntime` and never cleared; the idle watcher reads it
      under `p.mu` with `idle` and, when idle, waits `<-last.done`
      OUTSIDE both locks before `stopAuditDrainer()` (deadlock-free:
      `rt.done` closes after that generation's own `stopAuditDrainer`,
      whose watcher takes only `p.mu` and releases it before
      `stopRuntime`). PIN: `TestServerCloseWaitsOutADetachInFlight` (THE
      DETACH-RACE PIN, the record's deterministic shape: a stub
      generation with an open `done` on the plane, `rebuildMu` held,
      `Close` on a goroutine, `<-p.runCtx.Done()`, the detach simulated
      `p.runtime = nil` under `p.mu`, the lock released,
      `stillOpen(planeDone, 300 ms)`; then the teardown's end —
      `stopAuditDrainer()` and `close(rt.done)` as the runtime watcher
      runs it, and in a second subtest `close(rt.done)` alone, the
      watcher's own stop after its wait — must SETTLE the plane inside a
      2 s bound, far under `pluginCloseWait`, and `Close` returns. The
      settle assertion is load-bearing: the pin's first draft asserted
      only that `Close` returned, and the stop-after-the-wait-dropped
      mutant escaped it by giving up at the 10 s bound). RED 3 of 3 on
      the unfixed tree at the still-open check (`:495`, both subtests;
      `detach-pin-unfixed.log`); RED under the wait-removed mutant 3 of 3
      (`:510`, both subtests; `detach-pin-mutant-nowait.log`) and under
      the stop-after-the-wait-dropped mutant (`:520`, the done-alone
      subtest; `detach-pin-mutant-nostop.log`); GREEN 9 of 9 after
      (three runs of `-count=3`; `detach-pin-fix.run1-3.log`). THE
      REAL-HOST SCRATCH (`TestZZRVCloseHostfulTeardownRows`: the `hello`
      plugin via `bootPluginEnv`, running, `srv.Close()`, the
      `plugin.stopped` rows counted at return and 2 s later; a scratch,
      never committed): `RV: 3 of 8 Closes returned before the teardown
      row was written` on the unfixed tree (the three 44–108 µs, rows 0
      and 0; `race-hostful-unfixed.log`); `RV: 0 of 8` in each of three
      runs after (0 of 24; every `Close` 1.3–3.3 ms, the row present at
      return; `race-hostful-fix.run1-3.log`). The lane's pins plus the
      law, order and serial pins under the fix: `ok 113.491s`, 12 PASS,
      no race (`lane-pins-under-fix.log`). The two existing stub
      generations (`TestServerReloadParkedInTheReapStartsNothingAfterClose`,
      `TestServerCloseWaitsOutARebuildInFlight`) now also set
      `p.lastGen`, as every real generation carries it — behaviour-
      neutral there (an `idle == false` read; an already-closed `done`),
      flagged for the re-read. Design R-E3's stale first NOTE sentence
      struck as the confirmation invited ("could be struck in the same
      round"). ITEM 2, THE VOID ORACLE (a record correction, no code):
      `^(TestPlugin|Notify|Detector|ServerClose|Close|Analytics)` anchors
      every alternative and every test name starts with `Test`, so it
      ran only `TestPlugin*` (34 PASS: 25 `TestPlugin` + 9 `TestPlugins`;
      the record's re-run `ok 179.070s`). CORRECTED to
      `^Test(Plugin|Notify|Detector|ServerClose|Close|Analytics)` and RUN
      (this round, on this tree with the fold of item 1, the box at load
      ~1–3): `just testf '^Test(Plugin|Notify|Detector|ServerClose|Close|
      Analytics)' ./internal/server -v` `ok 374.780s`, 54 PASS / 0 FAIL /
      0 races — 5 Analytics, 1 Close, 7 Notify, 25 TestPlugin, 9
      TestPlugins, 7 ServerClose (the record's 6 plus this round's
      `TestServerCloseWaitsOutADetachInFlight`); `TestAnalyticsBootRefusal`
      5.72 s (the record's 5.56 s; 19.44 s before the round-1 fold); no
      race (`oracle-corrected.log`).
      `^TestJSDetector` (the env the fold edited, `newJSDetectorEnv`; it
      matches neither form): `just testf '^TestJSDetector' ./internal/server
      -v` `ok 70.768s`, 4 PASS / 0 FAIL (the record's `ok 49.792s`; the
      box at load ~4) (`jsdetector.log`). CORRECTED
      CLAIMS: the fallback review's O1 (`^(TestPlugin|…)` + `-v`, `ok …
      358.896s`, 34 PASS) and round 1's "widened" oracle above (`ok
      202.861s`, no race) ran NO Notify, Detector, ServerClose, Close or
      Analytics test; task 2's ORACLE line now quotes the corrected regex
      plus `^TestJSDetector`. GATES: `just lint` `lint-baseline: green:
      2487 findings in 193 keys, none above the baseline
      (scripts/lint-baseline.txt, 2026-11-29)` — the round-1 count,
      nothing added (`lint.log`); the vocabulary gate `vocab: OK — 2998
      files walked, no stray L-word outside the 36 allowlisted legitimate
      uses`, and 0 in the diff's added lines (`vocab.log`); `npx
      --no-install openspec validate fix-env-planes-close --strict`
      `Change 'fix-env-planes-close' is valid` (`validate.log`).
      BLOCKED, carried verbatim: Q-E4 and Q-E5 (design 6), unchanged.
      Logs: `$HOME/.tmp-ci/ep-r2-logs/`.
      CODE REVIEW ROUND 3 (the opus re-confirmation of 2026-12-01, fresh;
      the record is `_work/briefs/code-review-env-planes.round3.md`,
      FIX-FIRST, one item; this round folds it). THE SETTER: the
      detach-race fix of round 2 rests on ONE production line,
      `p.lastGen = rt` in `startPluginRuntime` (`routes_plugin.go:438`),
      and no committed test failed when it was deleted — the three pins
      that read the field
      (`TestServerReloadParkedInTheReapStartsNothingAfterClose`,
      `TestServerCloseWaitsOutARebuildInFlight`,
      `TestServerCloseWaitsOutADetachInFlight`) set it themselves, as a
      real generation carries it, so they passed whether or not
      production set it (the dead lane's `pin-mut-nolastgen.log`: all 7
      `^TestServerClose` PASS with the setter gone); with the setter gone
      `last` is nil at Close and the idle watcher stops the drainers at
      once — the old race (that lane's removed real-host scratch read 6
      of 8 Closes early). FOLDED as the record directs: ONE deterministic
      pin on a REAL start, `TestServerCloseKeepsLastGenPastTheDetach`
      (THE SETTER PIN, `server_close_internal_test.go:536-588`; the
      file's named-mutants header gains its entry): a hostless
      `bootClosePinServer`, the token store resolved as the reload path
      does (`ensurePluginTokens` — the start refuses a half-on generation
      without it), then `startPluginRuntime` ITSELF over an EMPTY plugin
      dir (a host loads zero plugins, a generation attaches: the
      reload-after-Close pin's shape); under `p.mu` at the start's
      return, `lastGen` IS the runtime and is set; then `Close`, the
      plane settled (`WaitPluginTeardown`), under `p.mu` the runtime is
      nil (the detach) and `lastGen` is STILL the generation that ran —
      never cleared, which is what lets the idle watcher wait for its
      `done` once the plane reads idle. GREEN 3 of 3 (`-count=3`, `ok
      13.771s`, each run 4.2 s = the boot: the cheapest existing pin,
      `TestServerCloseAfterCallerCancelReturnsAtOnce`, boots in 4.0 s;
      `setter-pin-green.log`, `boot-cost-reference.log`). RED under the
      SETTER-DELETED mutant 3 of 3 at `:571`, the first check
      (`runtime=0xc000846e60 lastGen=0x0`;
      `setter-pin-mutant-nolastgen.log`); RED under a CLEAR AT THE DETACH
      (`p.lastGen = nil` after `p.runtime = nil` in `detachRuntime`,
      `:487`) 3 of 3 at `:586`, the second check, the first PASSing
      (`setter-pin-mutant-clear-at-detach.log`). The production file
      restored byte-identical after each mutant (sha256 `f0546b71…db49f`,
      HEAD's blob; a pathspec'd checkout of that one committed file,
      never against the uncommitted test). ORACLE (this tree, the box at
      load ~1.2): `just testf
      '^Test(Plugin|Notify|Detector|ServerClose|Close|Analytics)'
      './internal/server -v'` `ok 298.787s`, 55 PASS / 0 FAIL / 0
      races — 5 Analytics, 1 Close, 7 Notify, 25 TestPlugin, 9
      TestPlugins, 8 ServerClose (the round-2 record's 7 plus this
      round's `TestServerCloseKeepsLastGenPastTheDetach`, 4.89 s); the
      one SKIP is the pre-existing `TestAnalyticsInjectionAndCSP` (its
      web bundle is not built into a local test binary)
      (`oracle-round3.log`). GATES:
      `just lint` `lint-baseline: green: 2487 findings in 193 keys,
      none above the baseline (scripts/lint-baseline.txt, 2026-11-29)`
      on this clone (golangci-lint 2.15.0; `lint.log`) — the round-3
      record's red (`contextcheck: counted 18, recorded 16`, measured
      in the reviewer's clone) did not reproduce here; the vocabulary gate `vocab: OK — 2998 files
      walked, no stray L-word outside the 36 allowlisted legitimate
      uses` (`just _web-test`; its web leg then stops at the clone's
      missing `web/node_modules` — `vue-tsc: not found`, not this
      change's zone — while the three gate scripts before it pass:
      token-lint OK, vocab OK, quarantine OK; `vocab.log`), 0 in the
      diff's added lines; `npx --no-install openspec validate
      fix-env-planes-close --strict` `Change 'fix-env-planes-close' is
      valid` (`validate.log`). BLOCKED, carried verbatim: Q-E4 and Q-E5
      (design 6), unchanged. Logs: `$HOME/.tmp-ci/ep-r3-logs/`.
- [ ] 3. THE TEST-SIDE CONSOLIDATION (zone T: `internal/server/*_test.go`
      the inventory lists, one new helper file, one new law test file).
      R-E4: the shared helper (`serveEnv` or the lane's name; the order
      is its contract: listener, server, then the database registered
      earlier; a Go test beside the helper pins the order once); every
      inventory site marked "no" adopts it, or adds `Close` after its
      cancel where it supplied `JobsCtx` (`it_plugins_test.go:196`,
      `it_notify_test.go:282`, `it_storage_ops_test.go:50`); the second
      servers over a shared database (the remote-import and
      auth-penetration simulations of a fresh process) close like the
      first; the STATIC LAW (`go/parser` over the package's test files,
      the constructors read from the package source: `NewWithOptions`
      and every function of the non-test files that returns a `*Server`
      through it, transitively (`New`, `server.go:224-225`;
      `NewWithVersions`, `versioning.go:46-48`), qualified or not; a
      function that constructs a server and neither (a) calls its
      `Close` in a `t.Cleanup` or `defer` in the same function (the
      method value `t.Cleanup(v.Close)` counts) nor (b) hands it to a
      helper, the shared one included, whose own body closes its
      parameter by rule (a), such as `stopDetServer`, fails; there is no
      third rule (no "a method on the env that closes it"); of the eight
      helpers that return a server only `bootDetPluginEnvTuned` closes
      today, and this task adds the `Close` to the other seven
      (`bootTokenEnv` registers `t.Cleanup(srv.Close)` in its own body,
      safe beside its `close()` since `Close` is idempotent); returning
      the server does not count; an unassigned or unclassifiable construction
      fails closed; no "allowed set" of names; the ratchet EMPTY); the
      SERIAL PIN (no `t.Parallel`: boot E envs with and without
      `JobsCtx` and with a plugin runtime where the harness can afford
      it, finish them through the subtests' cleanups, loop in its OWN
      bounded loop, not `pollFor`, until the planes' frames are AT MOST
      the baseline, and on failure print `serverLoopStacks()` naming the
      survivors) with `serverLoopFrames`
      widened to the plugin plane's and the tus pool's frames, so the
      existing `stopDetServer` check inherits them. A docs sentence only
      if the strategy page or `DEVELOPMENT.md` names the env helpers
      (read first; none is expected). ORACLE: the static law red on a
      reverted site (a named mutant per file class: an inline site, a
      second-server site, a `JobsCtx` site), the pin red under each of
      R-E5's mutants (the removed helper `Close`: the serial pin and the
      law; the removed wait: the teardown-rows pin of task 2), then
      green; `just testf` over the touched files'
      tests in `internal/server`; the grep-0 vocabulary gate; `just
      check` is the master's. THE SHARD READING is the master's, in task
      5.
      CODE REVIEW ROUND 1 (the same record): THE RULING at
      `it_detectors_test.go` (`newJSDetectorEnv`, the lane's flag 3):
      its `srv.Close` ran BEFORE its listener (registered after the
      listener-and-database cleanup, so it ran first), against the
      test-harness delta's "AFTER the test listener closes"; the
      master ruled the delta's order wins and the site ADOPTS the
      helper, the three lines as the review wrote them:
      `t.Cleanup(func() { _ = d.Close() })`, then `ts := serveEnv(t,
      srv)`, then `t.Cleanup(cancel)` (the `newTriageEnvRaw` shape:
      run order cancel, listener, server, database); the unused
      `httptest` import dropped, the env's doc comment made truthful,
      and design R-E4's "already-closing sites" sentence names the site
      as adopted. The law green with the site by rule (b), 30
      `serveEnv` sites; `TestServeEnvOrder`,
      `TestEveryTestEnvClosesItsServer` and `TestFinishedEnvsLeaveNoPlane`
      green in the pins' `ok 75.208s`; no stub site touched, no file
      outside `internal/server` and this change's directory, no web
      file.
- [x] 4. THE CODE REVIEW (sonnet, `review-medium`, fresh context,
      against the diff of tasks 2 and 3 and this spec). It reads: the
      derived context's ownership (no leak of the `AfterFunc` or the
      cancel on the plane's own teardown, no double close of a channel,
      no deadlock when `Close` is called from a cleanup that holds a
      lock), `Close`'s wait order (cancel first, tus and plane waits
      sequential, 15 s worst case), the reload guard under `rebuildMu`,
      ITS PLACEMENT (after the reap at `routes_plugin.go:481`, before
      `ensurePluginTokens` at `:504`; the after-`Close` pin cannot tell
      that from a check at the top) and the idle watcher's lock order
      (no deadlock), the nil plane,
      the idempotence, every comment that said "production never
      cancels" and `Close`'s rewritten doc comment, THE HELPER'S ORDER at
      each adopted site (listener before server before database: the
      law checks presence, so this review checks the order), that
      no stub site was touched, that the static law fails closed, that
      the pin compares at most to a baseline (never asserts zero or equality), and the zones
      (no file outside S and T). Fix-first verdicts get a fix round,
      then a short re-read. ORACLE: the review record and, if fixes,
      the re-read's note.
      the re-read's note.
      (THE REVIEW OF RECORD, 2026-11-30 to 2026-12-01, on the FALLBACK
      and confirmed by opus, review-high: the GLM fallback (fresh,
      `_work/briefs/code-review-env-planes.round1.md`) FIX-FIRST on two
      items (a plane that boots OFF never settled `done`, every Close
      paying the bound; a one-deadline pin that could not fail under
      its mutant), two recommended pins taken, one ruling
      (`newJSDetectorEnv`'s order: the delta's); round 1 folded
      (dd58e071); THE OPUS CONFIRMATION (`code-review-env-planes.round2.md`)
      CORRECTED, FIX-FIRST: a REAL HOLE the fallback missed (with a
      host attached, Close could return before host.Stop and lose its
      teardown row: detachRuntime nils the runtime before stopRuntime
      and the idle watcher settles early; 4 of 8 Closes on the lane's
      tree, 1 of 8 at HEAD) and THE ORACLE REGEX VOID
      (`^(TestPlugin|Notify|...)` anchored every alternative: 34 PASS
      of TestPlugin* alone); round 2 folded (f17ded7b: `lastGen` and
      the watcher's wait outside both locks, the pin
      `TestServerCloseWaitsOutADetachInFlight` red 3 of 3 unfixed,
      green 9 of 9, the real-host scratch 0 of 24; the corrected
      oracle 54 PASS across every family); the opus re-confirmation
      (round 3, after the daemon's restart killed the first) FIX-FIRST
      on ONE item (no committed test guarded the setter `p.lastGen =
      rt`: the three pins set the field themselves); round 3 folded
      (d5f6fee2: `TestServerCloseKeepsLastGenPastTheDetach` on a real
      start, the setter-deleted mutant red at :571, the clear-at-detach
      mutant red at :586, the oracle 55 PASS); THE OPUS RE-CONFIRMATION
      of round 3 APPROVED: the change's code debt closed. The lane's
      own finding about its pin (the first draft's stop-dropped mutant
      escaped because Close gave up at its bound and returned; the pin
      now reads the plane within 2 s of the teardown's end, never the
      bound) ruled right.)
- [x] 5. THE MASTER LANDS (zone: strict pathspec, the files of tasks 2
      and 3 and this change's directory, nothing else). `just check`
      on the working tree; commit; the committed tree re-checked (the
      pipeline's check, commit, review, check, commit); THE SHARD
      READING: a server shard's 40 minute cut-dump read with
      `$HOME/.tmp-ci/dumpread.py`, the plugin-plane and tus-pool
      goroutines counted against the running tests' planes (at most the
      running tests times a plane's frames), the before figures (38
      plugin drainers, 80 tus pool consumers, 20 envs' pools) beside
      the after in the DONE note; the change archived by the master
      after the owner's word, its delta folded into `server-ops` and
      `test-harness`. ORACLE: the committed tree green, the DONE note's
      before and after counts, `npx --no-install openspec validate
      fix-env-planes-close --strict` valid until the archive.
      (LANDED 2026-12-01: the 34 files by strict pathspec (31 of
      internal/server and this directory). THE BEFORE, from the 40 m
      cut-dump of the server battery (FOLLOWUPS, 2026-11-30): 38 plugin
      drainers and 80 tus pool consumers alive beside about fourteen
      live envs. THE AFTER: the serial pin `TestFinishedEnvsLeaveNoPlane`
      PASS at 17.6 s on the committed tree (the plane loops after three
      finished envs at most the baseline read before them, the stacks
      printed on failure); the static law over the 42 constructions
      green with its EMPTY ratchet; the master's verification before
      the commit: the twelve pins PASS (126 s under race), the serial
      pin PASS, gofmt clean, the vocabulary 0, validate valid; the
      oracle `^Test(Plugin|Notify|Detector|ServerClose|Close|Analytics)`
      read 55 PASS on the lane's committed tree and 54 on the dead
      reviewer's. `just lint` on the committed tree reads RED on ONE
      key, `internal/server contextcheck 18 against 16`, which is NOT
      this change's: the same red stands on the branch without it
      (measured on a clone of 6aaed1e2) and this change's tree lints
      GREEN at its own base 3eebee9f; the two findings
      (`ResetPluginProducer->...->breakerClose`, `NewExportJob->NewExportJob$1`)
      surfaced with lane B's Go sub-zone and are ledgered for a fix of
      their own. Q-E4 BLOCKED and Q-E5 the follow-up, carried verbatim
      in the ledger. The archive waits for the owner's word on Q-E4.)
