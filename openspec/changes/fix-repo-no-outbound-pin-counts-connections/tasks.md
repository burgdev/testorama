# Tasks: fix-repo-no-outbound-pin-counts-connections

THE LAWS: a private clone on branch
`fix-repo-no-outbound-pin-counts-connections` at the base the master
names (the spec's was `89e45fd4`, `main` at the dispatch); the shared
worktree untouched; logs under the logs dir the brief names (the spec
lane's: `~/.tmp-ci/no-outbound-pin-logs/`); never commit (the master
lands by pathspec); `/usr/lib/go-1.27/bin` first on the PATH and
`TMPDIR=$HOME/.tmp-ci` in every shell; Go tests ONLY through the
devtool (`./devtool test '<Focus>' './internal/server'`, focused; the
recipe takes the compile slot and runs at `-race` itself; the full log
to a file), never a raw `go test`; `dev lint` ONCE, at the very
end; `dev check` is the Tier-2 battery, the master's quiet-window and
committed-tree run (A17; the proposal's decision 7). Test mechanics are
the implementer's (A4); the shape is the reviewer's validated cure, and
the three properties of the listener are the law's (the proposal, "What
Changes"). The brief is spec content, carried verbatim in the proposal.

## 1. The reads

- [ ] 1.1 Read: the proposal and its delta; AGENTS.md; the lane-worker
  skill; `TestRepoNoOutboundE2E` and its file's header;
  `handleRepoSet` in `internal/server/routes_repo.go` (the mutants'
  site: on the accepted pair, after `ParseRepoAddress`, before
  `SetProjectRepo`); how the probe server takes a listener
  (`httptest.NewUnstartedServer`, `probe.Listener`, `Start`, the
  accept loop that parks in `Accept`, `Close`); the review's D1 and the
  cure (`own/D1-cure.patch` under `code-review-repo-key-logs`, with
  `09-D1-cure-green.log`, `10-D1-cure-xdial.log`, `11-D1-cure-m7.log`);
  the two standing requirements (the proposal's "What the tree's law
  says").
- [ ] 1.2 THE BASE, READ: does it already carry `countingListener` in
  package `server_test` (the sibling's `it_declared_test.go`, if that
  change landed first)? If yes, this change USES it and declares none;
  if no, it declares it (task 3.1). Record which, with the grep.

## 2. The proof of the hole, BEFORE the cure

- [ ] 2.1 On the base, with the pin still counting handler hits: M12 as
  a dial in `handleRepoSet` (`net.DialTimeout` to the declared host,
  then `Close`; nothing sent, nothing written).
  `./devtool test TestRepoNoOutboundE2E ./internal/server` PASSES: the
  defect, on record. The sha256 of `routes_repo.go` before, the patch
  under the logs, the restore (`git restore`, or the scratch copy
  discarded) verified sha256-identical. EVIDENCE:
  `hole-dial-on-base.log`, `mutants/M12-dial.patch`, the sha256 pair.

## 3. The cure (`internal/server/it_repo_test.go`; one file)

- [ ] 3.1 THE LISTENER: the listener handed to the probe server
  (`probe.Listener`) counts a connection after each SUCCESSFUL accept
  (never on the parked call that waits for one, never on an error) and
  is race-safe (written from the probe's accept goroutine, read from
  the test's; the focused recipe itself runs at `-race`). Named
  `countingListener` (the two lanes' contract, the proposal's zone):
  declared here when the base carries none (task 1.2).
- [ ] 3.2 THE HANDLER: the probe's HTTP handler keeps its `200` and
  drops `hits++`.
- [ ] 3.3 THE ASSERTIONS: every no-outbound assertion reads the
  accepted count, at the flow's end at the least; the message names the
  CONNECTION count and the mutant, `M12: a probe` (the reviewer's
  wording, adapted from the sibling's: "the server reached the
  repository host: %d connection(s) (M12: a probe)"). A per-leg
  assertion is the implementer's.
- [ ] 3.4 THE COMMENTS: the test's doc comment and the file's header
  say the listener counts connections at its Accept.
- [ ] 3.5 WHAT STAYS: the E2E's world and its name (the proposal's
  "What stays"); `gofmt -l` over the file: clean.

## 4. The proof (the logs)

- [ ] 4.1 GREEN ON THE TREE: `./devtool test TestRepoNoOutboundE2E
  ./internal/server` passes with the count 0. This green is also the
  proof the count sits after a successful accept: a count on the parked
  call reds the clean tree (4.5). EVIDENCE: `green-tree.log`.
- [ ] 4.2 M12 AS A DIAL: RED. The patch of 2.1 applied to the cured
  tree; the pin fails naming 1 connection and `M12: a probe`. The red
  is the pin's message, never a data-race report (the recipe runs at
  `-race`; a report there is the counter not race-safe). One
  theoretical race, for the record: the dial returns at the handshake
  and the count lands a moment later, on the probe's accept goroutine;
  the three reads that follow the PUT are its settle. If a run ever
  shows the PUT answered and the count still 0, re-run and record it;
  never weaken the assertion. EVIDENCE: `red-m12-dial.log`.
- [ ] 4.3 M12 AS A REQUEST: RED. At the same site, `http.Get` of the
  declared address (the sibling lane's M7 shape); the same message.
  EVIDENCE: `red-m12-request.log`, `mutants/M12-request.patch`.
- [ ] 4.4 THE RESTORES: after each mutant, `routes_repo.go`
  sha256-identical to the base's; `git status --short` names no path
  outside the zone and this change's own directory (the symlinked
  `web/node_modules` aside).
  EVIDENCE: `mutants/routes_repo.sha256` (before, after each restore).
- [ ] 4.5 THE FALSE CURE: the count moved to before the accept returns
  (on the parked call); the pin REDS on the CLEAN tree; the cure's
  shape restored. EVIDENCE: `red-false-cure.log`, the file's sha256
  pair.

## 5. The gates

- [ ] 5.1 The diff: ONE file, `internal/server/it_repo_test.go`;
  `git diff --stat` names it alone; nothing under `web/` (A18: the code
  review alone; the proof is the empty diff under `web/src`).
- [ ] 5.2 `dev lint` ONCE, at the very end (0 issues; the lane's log
  kept). `dev build` is not owed (no non-test file changes); `dev
  check` is the master's (A17).
- [ ] 5.3 The ticks of this file are the implementer's; the spec's text
  changes only through the master.

## 6. The handoff (the lane-worker skill's report)

- [ ] 6.1 What landed, with the evidence of tasks 2 and 4 (tails, the
  sha256 pairs, the patch per mutant); the files-touched list COMPLETE
  (the master's pathspec); task 1.2's answer (declared, or used the
  sibling's); what the spec was silent on and the decision; no server
  started, no port bound; the clone's status at the stop.
