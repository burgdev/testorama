# Tasks: fix-repo-no-outbound-pin-counts-connections

THE LAWS: a private clone on branch
`fix-repo-no-outbound-pin-counts-connections` at the base the master
names (the master's ruling on Q3: the TRUNK's head at the
implementation's opening, which carries `countingListener`); the shared
worktree untouched; logs under the logs dir the brief names (the
implementation lane's own); never commit (the master lands by
pathspec); `/usr/lib/go-1.27/bin` first on the PATH and
`TMPDIR=$HOME/.tmp-ci` in every shell; Go tests ONLY through the
devtool (`./devtool test '<Focus>' './internal/server'`, focused; the
recipe takes the compile slot and runs at `-race` itself; the full log
to a file), never a raw `go test`; `dev lint` ONCE, at the very end;
`dev check` is the Tier-2 battery, the master's quiet-window and
committed-tree run (A17; the proposal's decision 7). Test mechanics are
the implementer's (A4); the shape is the reviewer's validated cure, now
LANDED as the package's `countingListener`, and the three properties of
the listener are the law's (the proposal, "What Changes"). TWO items,
two files, two pins (the proposal's "Why" and "The second item"). The
brief and the master's rulings are spec content, carried verbatim in the
proposal.

## 1. The reads

- [x] 1.1 Read: the proposal and its two deltas; AGENTS.md; the
  lane-worker skill; `TestRepoNoOutboundE2E` and its file's header;
  `handleRepoSet` in `internal/server/routes_repo.go` (item one's
  mutants' site: on the accepted pair, after `ParseRepoAddress`, before
  `SetProjectRepo`); `TestRemoteImportSSRFDefaultDeny`,
  `serveImportFixture` and their file's header
  (`internal/server/it_remoteimport_test.go`); `handleRemoteImport` and
  `checkImportDestination` in `internal/server/routes_remoteimport.go`
  (item two's mutants' site: before `guard.CheckHost`, the site whose
  comment promises "no connection"; the worker's fetch in
  `runRemoteImport` is never reached by this pin: no job is enqueued);
  how a probe server takes a listener (`httptest.NewUnstartedServer`,
  `.Listener`, `Start`, the accept loop that parks in `Accept`,
  `Close`); the review's D1 and the cure (`own/D1-cure.patch` under
  `code-review-repo-key-logs`, with `09-D1-cure-green.log`,
  `10-D1-cure-xdial.log`, `11-D1-cure-m7.log`); the three standing
  requirements (the proposal's "What the tree's law says").
  LANE: read whole: the proposal and both deltas, AGENTS.md, the skill,
  both pins and their headers, `handleRepoSet`, `handleRemoteImport` and
  `checkImportDestination`, the Go 1.27.5 `httptest` and
  `http.Server.Serve` sources, the sibling's D1 and its cure, the three
  standing letters at the trunk's head.
- [x] 1.2 THE BASE, READ (the master's ruling on Q3): the base is the
  trunk's head, which carries `countingListener` in package
  `server_test` (`internal/server/it_declared_test.go`, landed by
  `93495cd0`): grep it, record the hit. This change USES that
  declaration and declares NONE, in either file; that file is READ,
  never edited. If the grep finds no declaration, STOP and hand back to
  the master (the ruling's premise failed; never declare a second).
  LANE: the grep at the trunk's head `578e51dc` hits ONE declaration,
  `internal/server/it_declared_test.go` in package `server_test`: USED,
  none declared by this change. The brief's clone stands on the OLDER
  base (`89e45fd4`, no declaration: this task's STOP condition, reported
  to the master in the handoff); the work ran in a scratch copy of that
  clone, detached at the trunk's head (`setup/00-scratch-setup.log`,
  `setup/01-change-dir-and-bases.log`).
- [x] 1.3 THE FIXTURE'S CONSUMERS, READ: `serveImportFixture` has seven
  callers, one outside the zone (`internal/server/it_schedules_test.go`,
  `TestScheduleTickFiresImport`): its SIGNATURE stays
  (`(*httptest.Server, *int64)`); the accepted count reaches the pin
  through the fixture's own return, in a shape that leaves those seven
  calls unchanged (the implementer's; the file imports no `net` today).
  LANE: seven callers (six in the file, `TestScheduleTickFiresImport` in
  `it_schedules_test.go`), none moved: the signature stays;
  `serveCountingImportFixture` is the one body and returns the listener,
  `serveImportFixture` its two-value entry; no `net` import (the
  listener `httptest` made, wrapped).

## 2. The proofs of the holes, BEFORE the cures

- [x] 2.1 (item one) On the base, with the pin still counting handler
  hits: M12 as a dial in `handleRepoSet` (`net.DialTimeout` to the
  declared host, then `Close`; nothing sent, nothing written).
  `./devtool test TestRepoNoOutboundE2E ./internal/server` PASSES: the
  defect, on record. The sha256 of `routes_repo.go` before, the patch
  under the logs, the restore (`git restore`, or the scratch copy
  discarded) verified sha256-identical. EVIDENCE:
  `hole-dial-on-base.log`, `mutants/M12-dial.patch`, the sha256 pair.
  LANE: `21-hole-dial-on-base.log`: the standing pin PASSES under the
  dial (`ok ... 8.121s`), the defect on record;
  `mutants/M12-dial.patch`; `routes_repo.go` `332428a0...` before and
  after the restore.
- [x] 2.2 (item two) On the base, with the pin still reading handler
  hits: the dial in `checkImportDestination`, before `guard.CheckHost`
  (`net.DialTimeout` to `u.Host`, then `Close`; nothing sent, nothing
  written). `./devtool test TestRemoteImportSSRFDefaultDeny
  ./internal/server` PASSES: the defect, on record. The sha256 of
  `routes_remoteimport.go` before, the patch under the logs, the
  restore verified sha256-identical. EVIDENCE:
  `hole-ssrf-dial-on-base.log`, `mutants/ssrf-dial.patch`, the sha256
  pair.
  LANE: `23-hole-ssrf-dial-on-base.log`: the standing pin PASSES under
  the dial (`ok ... 6.428s`); `mutants/ssrf-dial.patch`;
  `routes_remoteimport.go` `36e8c77e...` before and after the restore.

## 3. The cures (two test files; `countingListener` used, none declared)

- [x] 3.1 (item one) THE LISTENER: the listener handed to the probe
  server (`probe.Listener`) is the package's `countingListener`
  (task 1.2), counting a connection after each SUCCESSFUL accept
  (never on the parked call that waits for one, never on an error) and
  race-safe (written from the probe's accept goroutine, read from the
  test's; the focused recipe itself runs at `-race`). Declared by none
  of this change's files.
  LANE: `mutants/cure-it_repo_test.patch`: the probe's listener is the
  landed `countingListener`; no declaration in either file of this
  change (grep: 0).
- [x] 3.2 (item one) THE HANDLER: the probe's HTTP handler keeps its
  `200` and drops `hits++`.
  LANE: the handler keeps its `200`, `hits++` gone
  (`mutants/cure-it_repo_test.patch`).
- [x] 3.3 (item one) THE ASSERTIONS: every no-outbound assertion reads
  the accepted count, at the flow's end at the least; the message names
  the CONNECTION count and the mutant, `M12: a probe` (the reviewer's
  wording, adapted from the sibling's: "the server reached the
  repository host: %d connection(s) (M12: a probe)"). A per-leg
  assertion is the implementer's.
  LANE: four reads, one after each leg (`noContact`), on
  `counts.accepted.Load()`; the message: `the server reached the
  repository host: %d connection(s), first counted after the %s (M12: a
  probe)`.
- [x] 3.4 (item one) THE COMMENTS: the test's doc comment and the
  file's header say the listener counts connections at its Accept.
  LANE: the test's doc and the file's header say the listener counts
  CONNECTIONS at its Accept.
- [x] 3.5 (item one) WHAT STAYS: the E2E's world and its name (the
  proposal's "What stays"); `gofmt -l` over the file: clean.
  LANE: the E2E's world and its name unchanged; `gofmt -l` clean.
- [x] 3.6 (item two) THE FIXTURE'S LISTENER: the server
  `serveImportFixture` serves listens through the package's
  `countingListener` (an unstarted `httptest.Server` whose `Listener`
  is the counter, started by the fixture), the count a connection after
  each SUCCESSFUL accept (never the parked call, never an error),
  race-safe under the `-race` recipe. The fixture's signature stays
  (task 1.3); its handler keeps `hits++` (the tests that prove a fetch
  happened read it).
  LANE: `mutants/cure-it_remoteimport_test.patch`: `NewUnstartedServer`,
  its own listener wrapped, `Start()`; the count after each successful
  accept, the listener's atomic.
- [x] 3.7 (item two) THE ASSERTION: `TestRemoteImportSSRFDefaultDeny`
  reads the accepted count at the flow's end (the POST answered `400`
  with the `ssrf-refused` envelope); the message keeps its standing
  words ("guard refused AFTER connecting"), names the CONNECTION count
  and the act (a dial that sent nothing; no standing mutant id exists
  for this pin). `TestRemoteImportURLUserinfoRefused` is NOT this
  change's (the proposal's decision 13): its assertion stays.
  LANE: one read at the flow's end on `conns.accepted.Load()`; the
  message: `guard refused AFTER connecting: %d connection(s) (the
  destination was dialed, with or without a request)`;
  `TestRemoteImportURLUserinfoRefused` untouched.
- [x] 3.8 (item two) THE COMMENTS: the pin's doc and the fixture's doc
  say the listener counts connections at its Accept, the handler hits.
  LANE: the pin's doc and the fixture's doc say what each counts.
- [x] 3.9 (item two) WHAT STAYS: the pin's world and its name (the
  proposal's "What stays"); `gofmt -l` over the file: clean.
  LANE: the pin's world and its name unchanged; `gofmt -l` clean.

## 4. The proofs (the logs)

- [x] 4.1 (item one) GREEN ON THE TREE: `./devtool test
  TestRepoNoOutboundE2E ./internal/server` passes with the count 0.
  This green is also the proof the count sits after a successful
  accept: a count on the parked call reds the clean tree (4.5).
  EVIDENCE: `green-tree.log`.
  LANE: `40-green-tree.log` (`ok ... 7.003s`; the pass is the count 0 at
  all four reads).
- [x] 4.2 (item one) M12 AS A DIAL: RED. The patch of 2.1 applied to
  the cured tree; the pin fails naming 1 connection and `M12: a probe`.
  The red is the pin's message, never a data-race report (the recipe
  runs at `-race`; a report there is the counter not race-safe). One
  theoretical race, for the record: the dial returns at the handshake
  and the count lands a moment later, on the probe's accept goroutine;
  the three reads that follow the PUT are its settle. If a run ever
  shows the PUT answered and the count still 0, re-run and record it;
  never weaken the assertion. EVIDENCE: `red-m12-dial.log`.
  LANE: `42-red-m12-dial.log`: RED, `1 connection(s), first counted
  after the PUT (M12: a probe)`, no data race. The settle, measured:
  `51-red-m12-dial-x5.log`, five iterations, five reds, the count landed
  by the FIRST read after the PUT each time.
- [x] 4.3 (item one) M12 AS A REQUEST: RED. At the same site, `http.Get`
  of the declared address (the sibling lane's M7 shape); the same
  message. EVIDENCE: `red-m12-request.log`, `mutants/M12-request.patch`.
  LANE: `43-red-m12-request.log`: RED, the same message;
  `mutants/M12-request.patch`.
- [x] 4.4 THE RESTORES: after each mutant, `routes_repo.go` and
  `routes_remoteimport.go` sha256-identical to the base's; `git status
  --short` names no path outside the zone and this change's own
  directory (the symlinked `web/node_modules` aside). EVIDENCE:
  `mutants/routes_repo.sha256`, `mutants/routes_remoteimport.sha256`
  (before, after each restore).
  LANE: `mutants/base.sha256` and `mutants/after.sha256`:
  `routes_repo.go`, `routes_remoteimport.go` and `it_declared_test.go`
  identical to the base's; every mutant's log ends `RESTORE: IDENTICAL`;
  `git status --short` names the two zone files and the change's
  directory alone.
- [x] 4.5 THE FALSE CURE, ONE RUN FOR BOTH PINS: the count moved to
  before the accept returns (on the parked call) in the LANDED
  `countingListener`'s `Accept` (`it_declared_test.go`, outside the
  zone): a scratch copy of the clone, or a byte-recorded edit restored
  to the file's sha256; `./devtool test
  'TestRepoNoOutboundE2E|TestRemoteImportSSRFDefaultDeny'
  ./internal/server` (both cures on the tree) REDS on the CLEAN tree,
  each pin naming 1 connection; `it_declared_test.go` never in the
  handoff's diff. EVIDENCE: `red-false-cure.log`, the file's sha256
  pair.
  LANE: `45-red-false-cure.log`: both pins RED on the CLEAN tree, each
  naming 1 connection; `mutants/false-cure.patch` applied in the scratch
  copy; `it_declared_test.go` `453109c2...` before and after; never in
  the diff.
- [x] 4.6 (item two) GREEN ON THE TREE: `./devtool test
  TestRemoteImportSSRFDefaultDeny ./internal/server` passes with the
  count 0. EVIDENCE: `green-tree-ssrf.log`.
  LANE: `46-green-tree-ssrf.log` (`ok ... 6.572s`).
- [x] 4.7 (item two) THE SSRF DIAL: RED. The patch of 2.2 applied to
  the cured tree; the pin fails naming 1 connection; the red is the
  pin's message, never a data-race report. The settle note of 4.2
  applies with one leg, not three: the dial returns at the handshake
  and the count lands a moment later, and the POST's answer is the only
  road back to the test; a bounded poll of the count before the
  zero-assertion never weakens it and is the implementer's to add if a
  run ever shows the count 0 with the dial in place (record the run;
  never weaken the assertion). EVIDENCE: `red-ssrf-dial.log`.
  LANE: `47-red-ssrf-dial.log`: RED, `1 connection(s)`, no data race.
  The settle, measured: `50-red-ssrf-dial-x10.log`, ten iterations, ten
  reds, none at 0; NO poll added (this task adds one only if a run shows
  0).
- [x] 4.8 (item two) THE SSRF REQUEST: RED. At the same site, `http.Get`
  of the destination; the same message. EVIDENCE:
  `red-ssrf-request.log`, `mutants/ssrf-request.patch`.
  LANE: `48-red-ssrf-request.log`: RED, the same message;
  `mutants/ssrf-request.patch`.
- [x] 4.9 (item two) EVERY CONSUMER OF THE FIXTURE: `./devtool test
  'TestRemoteImport|TestScheduleTickFiresImport' ./internal/server`
  green with the cure (the fixture's signature kept, its server moved
  under the counter). EVIDENCE: `green-fixture-consumers.log`.
  LANE: `49-green-fixture-consumers.log`:
  `TestRemoteImport|TestScheduleTickFiresImport` `ok ... 31.136s`.

## 5. The gates

- [x] 5.1 The diff: TWO files, `internal/server/it_repo_test.go` and
  `internal/server/it_remoteimport_test.go`; `git diff --stat` names
  them alone; nothing under `web/` (A18: the code review alone; the
  proof is the empty diff under `web/src`).
  LANE: `git diff --stat`: the two files alone, 58 insertions, 19
  deletions; nothing under `web/`.
- [x] 5.2 `dev lint` ONCE, at the very end (0 issues; the lane's log
  kept). `dev build` is not owed (no non-test file changes); `dev
  check` is the master's (A17).
  LANE: `dev build`: `65-dev-build.log`; `dev lint` once at the end:
  `66-dev-lint.log`; `./devtool typos`: `64-typos.log`.
- [x] 5.3 The ticks of this file are the implementer's; the spec's text
  changes only through the master.
  LANE: the ticks are the implementer's; the spec's sentences untouched.

## 6. The handoff (the lane-worker skill's report)

- [x] 6.1 What landed, with the evidence of tasks 2 and 4 for BOTH pins
  (tails, the sha256 pairs, the patch per mutant); the files-touched
  list COMPLETE (two test files; the master's pathspec); task 1.2's
  answer (the grep's hit: used, none declared); task 1.3's shape; what
  the spec was silent on and the decision; no server started, no port
  bound; the clone's status at the stop.
  LANE: `handoff.md` under the logs dir; the extra rows:
  `44-green-m12-close-without-dial.log` and
  `49-green-ssrf-close-without-dial.log` (a Close without a dial, GREEN,
  both pins), `52-green-three-pins.log` (the three pins of the one
  listener, together).
