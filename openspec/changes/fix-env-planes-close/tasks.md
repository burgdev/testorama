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
      ("Server.Close settles every plane it started", "Every test env
      closes its server before its database"). It re-reads the cited
      lines against the tree and the archived `add-plugin-system`
      design (`:255`, `:324`). The open questions Q-E1 to Q-E3 (design
      6) get the owner's word or the reviewer's recommendation, none
      gating. ZONE: none, a reading. ORACLE: the review record; `npx
      --no-install openspec validate fix-env-planes-close --strict`
      ends `Change 'fix-env-planes-close' is valid`.
- [ ] 1. THE INVENTORY (zone: none, a reading; design 1.3, R-E4). A
      list of EVERY server construction in the test files (`server.New`,
      `server.NewWithOptions`, `NewWithOptions` in `internal/server/
      *_test.go`, and a grep of `cmd/testorama-srv/*_test.go` and the
      other packages for the same constructors) and every
      `httptest.NewServer(` site, each in the DONE note's shape: `file:
      line | var | how it is served (helper, inline Handler(), second
      server over a shared database, stub double) | does its cleanup
      call this server's Close before the database closes (yes / no /
      yes by a named helper) | the action (none, adopt the helper,
      add Close after its cancel)`. The seed counts the spec lane read
      by a file-level grep at `77e51187`: 71 `httptest.NewServer(`
      sites (46 serving a `Handler()`, 25 serving a stub), 40 server
      constructions, 12 with a `Close` of their variable seen in the
      file, 28 with none seen (upper bound; the `Close` of a sibling
      variable can mask or inflate it); by file the 28 are
      `it_auth_fixes_test.go` (2), `it_auth_pen_test.go` (2),
      `it_auth_test.go` (3), `it_files_isolation_test.go` (2),
      `it_mcp_test.go`, `it_notify_test.go`, `it_obs_test.go` (2),
      `it_plugins_test.go`, `it_projectcreate_test.go`,
      `it_refgrammar_property_test.go`, `it_remoteimport_identity_test.go`,
      `it_remoteimport_test.go` (3), `it_security_tenancy_postgres_test.go`,
      `it_snapshot_test.go`, `it_storage_ops_test.go`,
      `it_tls_trust_test.go`, `it_tracker_test.go`, `it_triage_test.go`
      (2), `postgres_test.go`. The task ends with the EXACT count and
      the list, and with the frames of the plane's goroutines read from
      a real goroutine dump (the oracle's frames, R-E5), never from the
      design's list. ORACLE: the note carries the table, the exact
      counts (constructions, `Close`d, not `Close`d, stubs), and the
      frame list with the dump it came from; `just` runs nothing in
      this task.
- [ ] 2. THE SERVER-SIDE CHANGE (zone S: `internal/server/routes_plugin.go`,
      `routes_analytics.go`, `server.go`). R-E2, R-E3: the plugin
      plane's `runCtx` derived from `JobsCtx` (nil = Background) and
      cancelled by `Close` through `context.AfterFunc` on `s.baseCtx`,
      its cancel and the `AfterFunc`'s stop released by the plane's own
      teardown; `Close`'s bounded wait on `WaitPluginTeardown` with
      `pluginCloseWait` (a var, 10 s unless the review rules otherwise)
      and its log-and-proceed warning; the analytics loop's context
      derived the same way; the stale comments ("production never
      cancels", `routes_plugin.go:230`, `:292` to `:298`, `:359` to
      `:363`) rewritten to what is now true. A server test beside the
      change pins: the wait's idempotence and the wedged-close warning
      (the tus pool's pin is the precedent: a var-shortened bound and a
      substituted never-settling plane), and that a `Close` AFTER the
      caller's cancel returns at once. ORACLE: `just testf '^Test(Plugin|
      Notify|Detector|ServerClose|Close)' ./internal/server`, with the
      named mutants red (remove the `AfterFunc` line: the settle pin
      fails; remove `Close`'s wait: the teardown-rows pin fails); the
      plugin, notify, detectors and storage-ops suites green; `just
      check` is the master's, after the review.
- [ ] 3. THE TEST-SIDE CONSOLIDATION (zone T: `internal/server/*_test.go`
      the inventory lists, one new helper file, one new law test file).
      R-E4: the shared helper (`serveEnv` or the lane's name; the order:
      listener, server, then the database registered earlier); every
      inventory site marked "no" adopts it, or adds `Close` after its
      cancel where it supplied `JobsCtx` (`it_plugins_test.go:196`,
      `it_notify_test.go:282`, `it_storage_ops_test.go:50`); the second
      servers over a shared database (the remote-import and
      auth-penetration simulations of a fresh process) close like the
      first; the STATIC LAW (`go/parser` over the package's test files:
      a function that constructs a server and does not close it fails,
      the ratchet EMPTY); the SERIAL PIN (no `t.Parallel`: boot E envs
      with and without `JobsCtx` and with a plugin runtime where the
      harness can afford it, finish them through the subtests' cleanups,
      poll the dump with `pollFor` until the planes' frames return to
      the baseline, name the survivors on failure) with `serverLoopFrames`
      widened to the plugin plane's and the tus pool's frames, so the
      existing `stopDetServer` check inherits them. A docs sentence only
      if the strategy page or `DEVELOPMENT.md` names the env helpers
      (read first; none is expected). ORACLE: the static law red on a
      reverted site (a named mutant per file class: an inline site, a
      second-server site, a `JobsCtx` site), the pin red under each of
      R-E5's mutants, then green; `just testf` over the touched files'
      tests in `internal/server`; the grep-0 vocabulary gate; `just
      check` is the master's. THE SHARD READING is the master's, in task
      5.
- [ ] 4. THE CODE REVIEW (sonnet, `review-medium`, fresh context,
      against the diff of tasks 2 and 3 and this spec). It reads: the
      derived context's ownership (no leak of the `AfterFunc` or the
      cancel on the plane's own teardown, no double close of a channel,
      no deadlock when `Close` is called from a cleanup that holds a
      lock), `Close`'s wait order (cancel first, tus and plane waits
      concurrent), the nil plane, the idempotence, every comment that
      said "production never cancels", the helper's cleanup order at
      each adopted site (listener before server before database), that
      no stub site was touched, that the static law fails closed, that
      the pin compares to a baseline (never asserts zero), and the zones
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
