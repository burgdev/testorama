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
      testf '^Test(Plugin|Notify|Detector|ServerClose|Close)'
      ./internal/server`, with the named mutants red (remove the
      `AfterFunc` line: the teardown-rows pin fails (the plane never
      settles; `Close` gives up at the var-shortened bound with the
      describes unbooked), and task 3's serial pin once it exists; remove
      `Close`'s wait: the teardown-rows pin fails, and the serial pin
      does NOT; remove the reload guard: the reload-after-`Close` pin
      fails); the plugin, notify, detectors and storage-ops suites
      green; `just check` is the master's, after the review.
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
- [ ] 4. THE CODE REVIEW (sonnet, `review-medium`, fresh context,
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
- [ ] 5. THE MASTER LANDS (zone: strict pathspec, the files of tasks 2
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
