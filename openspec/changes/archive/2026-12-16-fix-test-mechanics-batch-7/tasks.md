# Tasks: fix-test-mechanics-batch-7

THE LAWS: a private clone at `~/.tmp-ci/mech7` on branch
`fix-test-mechanics-batch-7` from `fe1814855507a426c3fe1127d14cfbda52ebb770`
(that commit is `origin/main`); the worktree READ-ONLY; logs under
`~/.tmp-ci/mech7-logs/`; `TMPDIR=~/.tmp-ci`; `just dev-build` for the
devtool; a PRIVATE `web/node_modules` (a real directory from
`pnpm install --frozen-lockfile --prefer-offline`, never a symlink); Go
tests only through `./devtool test '<Focus>' '<pkg> -count=N'` under the
compile slot with `GOFLAGS=-p=4 GOMAXPROCS=4`; the rig
`scripts/stress-run.sh` with one hog per core. The owner's words are spec
content, carried verbatim in the proposal with their reading. One design
decision, recorded here (no design.md: the change has no product code —
`web/src` and `internal/triage`'s non-test files are byte-identical to the
parent).

## 1. Item 1 — `web/tests/reportPaneKeys.spec.ts`, the focus read behind a fixed delay

- [x] 1.1 THE RED READ from CI: run `49864859666`'s `web` job
  (`153666001134`), the cell's fifth press at the `key` helper's pre-check
  (`ci-49864859666-job-153666001134.log`; the proposal's "The red").
- [x] 1.2 THE PROBE (untracked copies, deleted after): the step's first
  flush drops the focus to the body; the pane's poll lands the restore 37
  to 74 ms after the key — 10 to 11 ms after the bar where the probe read
  the bar (54 to 57 ms after the key, on the loaded box) — and 4 to 11 ms
  before `settle()` returned here (`11-item1-probe-once.log`,
  `12-item1-probe-lean.log`).
- [x] 1.3 THE RATES AT THE TIP (`cell-rate.sh`, the file alone, `-t` the
  cell): quiet 0 of 100 red (863 s; `20-baseline-quiet.summary`); under
  the rig 0 of 40 of the race — 4 reds, all the suite's own 20 s timeout
  (2105 s; `65-m2-nowait-rig.summary`, the copy without its wait).
- [x] 1.4 THE CURE: `focusInPane` and `awaitPaneFocus` (the shared helper's
  `waitForFact`) in the spec; the `key` helper awaits the fact after each
  press; the sibling kind-crossing cell awaits it before its oracle reads;
  the header states the law and the measurement. No bound added or widened.
- [x] 1.5 The fixed cell, quiet: 0 of 100 red (1097 s;
  `60-fixed-quiet.summary`).
- [x] 1.6 The fixed cell under the rig (20 hogs, cpu-busy 99 %, peak-runnable
  124): 95 of 100 green; the 5 reds are the suite's own `Test timed out in
  20000ms` (bodies 20.4 to 22.0 s; the passing runs 13.0 to 19.8 s), none at
  the wait (5099 s; `64-fixed-rig.summary`). Under HALF the rig (10 hogs,
  cpu-busy 67 %): 0 of 40 red (785 s; `68-fixed-halfrig.summary`).
- [x] 1.7 THE HOLD (the product's poll at 250 ms, a scratch copy through
  `with-mutation.sh`): the cell without its wait 20 of 20 red (189 s;
  `61-hold-nowait.summary`); the fixed cell 0 of 20 red (152 s;
  `62-hold-fixed.summary`).
- [x] 1.8 M1, THE PUBLICATION REMOVED (the step's `restorePaneFocus()` call
  gone): the fixed cell 3 of 3 red, at the wait's message naming the fact
  (31 s; `63-m1-norestore-fixed.summary`).
- [x] 1.9 M2, THE WAIT REMOVED (the two `await awaitPaneFocus` lines gone):
  quiet is the tip's own 0 of 100 (the copy carries the tip's cell logic);
  under the rig 0 of 40 of the race — 4 reds, all the suite's own 20 s
  timeout, as the fixed cell's (2105 s; `65-m2-nowait-rig.summary`).

## 2. Item 2 — `internal/triage`, the lane that outlives its test

- [x] 2.1 THE RED READ from CI: run `49864859666`'s `go race sweep (1/6)`
  (`153666001144`), the report's frames by symbol
  (`ci-49864859666-job-153666001144.log`).
- [x] 2.2 THE CURE: `TestAssertionStrictRelatedAnchorProbesBottom`
  registers `t.Cleanup(func() { awaitRetriage(t, e.svc, dX.DefectID) })`
  after each of its two confirms (the package's one wait; the service has
  no stop or wait for the lane — `Service.Close` closes the JS runtime
  alone, the lane's `go` statement names the shutdown gap);
  `TestBreakerTripResetAudit` writes `nowFunc` before `newParkEnv`, restores
  it in the cleanup registered first, and moves the clock through an
  `atomic.Int64` (the `brdEnv` idiom).
- [x] 2.3 THE PROOFS (the two tests in file order, `-race`, through the
  devtool): the fixed pair `-count=20` quiet `ok … 20.045s` and under the
  rig `ok … 121.173s` (cpu-busy 99 %, peak-runnable 41); the whole package
  once `ok … 517.194s`, exit 0; THE MUTANT (the two cleanup waits removed,
  `item2-mutant.sh`) quiet: no report in 20; under the rig (cpu-busy 99 %,
  peak-runnable 69): 1 report in 20, `--- FAIL: TestBreakerTripResetAudit`,
  CI's race by shape (`40-` to `44-` logs).
- [x] 2.4 THE CLASS, RETURNED (A16): `item2-audit.py` reads 61 functions in
  23 files that kick the lane with no `awaitRetriage` in their own body
  (`50-item2-audit-at-the-tip.txt`); the shape of the follow-up is in the
  proposal ("The class, returned").

## 3. The spec

- [x] 3.1 `proposal.md`: the owner's standing words verbatim; a section per
  item with the red, the numbers, the cause, the cure, the pins and their
  mutants; the delta ruling; the zone.
- [x] 3.2 The delta by the rooted assembler (`mech7-logs/build-deltas.py`,
  copied from the deps lane's and re-cut):
  `openspec/changes/fix-test-mechanics-batch-7/specs/test-strategy/spec.md`,
  "No oracle waits on a transient state" carried whole, two scenarios
  appended; `--check --root` rc 0, 0 lost words (`70-`, `71-` logs).
- [x] 3.3 `openspec validate fix-test-mechanics-batch-7 --strict`: "Change
  'fix-test-mechanics-batch-7' is valid" (`72-gate-validate.log`).

## 4. The gates (each once, at the end)

- [x] 4.1 `./devtool web test`: exit 0 — the token lint OK, the vocabulary
  OK, the quarantine OK (326 spec files), `Test Files 326 passed (326)`,
  `Tests 5406 passed | 1 skipped (5407)`, 213.03 s, eslint 0 errors (108
  warnings, the tree's own) (`80-gate-webtest.log`).
- [x] 4.2 The triage package under `-race` — the pair ×20 (twice) and the
  whole package once: `ok` (2.3).
- [x] 4.3 `./devtool lint`: lint-directives green (1264 Go files walked),
  `0 issues.`, exit 0 (`81-gate-lint.log`).
- [x] 4.4 `./devtool typos`: 2 findings over 4643 files, at the dictionary's
  recorded count 2 (both the tree's own, one in `TestRunReportView.vue`
  and one in `navRailRound3.spec.ts`), exit 0 (`82-gate-typos.log`).
- [x] 4.5 The vocabulary gate: `vocab: OK — 3175 files walked` (`73-gate-vocab.log`).
- [x] 4.6 The web gates a landing under `web/` owes (the token lint and the
  law specs by file) ride `dev web test`'s own recipe (`_web-test`: the
  token lint, the vocabulary, the quarantine check, the type check, the
  suite, the lint); the file's own law specs read green there (4.1).

## 5. The record

- [x] 5.1 The commit by strict pathspec, as the bot; the tip and the parent
  in the handoff reply (a commit cannot carry its own hash).
