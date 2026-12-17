# Tasks: fix-test-mechanics-batch-8

THE LAWS: a private clone at `~/.tmp-ci/mech8` on branch
`fix-test-mechanics-batch-8` from `9140b5a7` (that commit is `main`); the
worktree READ-ONLY; logs under `~/.tmp-ci/mech8-logs/`;
`TMPDIR=~/.tmp-ci`; `just dev-build` for the devtool; Go tests only
through `./devtool test '<Focus>' '<pkg> -count=N'` under the compile
slot with `GOFLAGS=-p=4 GOMAXPROCS=4`; the rig `scripts/stress-run.sh`
with one hog per core, ONE heavy gate at a time (the box thermally
throttling); every scratch script under `timeout`. The owner's words are
spec content, carried verbatim in the proposal with their reading. One
design ruling, recorded in the proposal ("The design ruling, as built")
— no design.md: the change has no product code. A long battery runs in
the background with its pid recorded (`83-item2-batteries.nohup.log`,
pid 1261809) and its shapes restore the test file byte for byte.

## 1. Item 1 — `internal/triage`: ONE drain in the environment

- [x] 1.1 THE CLASS at the tip: mech7's audit script re-run — 61
  functions in 23 files (`10-item1-audit-at-the-tip.txt`); the whole
  package's run reads 26 tests ending with a lane still running, 22 of
  the 61 by name and 4 whose kick rides a helper
  (`61-item1-the-tests-that-waited.txt`).
- [x] 1.2 THE HOME: `item1-classify.py` (`11-item1-classify-at-the-tip.txt`)
  — every kicking test names an env constructor; 58 of the 61 through
  `newConsumerEnv` (directly or through its derived constructors), 2
  through `newStampEnv`, 1 through `newDefectsEnv` (a verify confirm,
  no kick); no direct `NewService(` site outside the three kicks a lane.
  The ruling: the three constructors that open a database and build the
  lane's service each register the ONE drain after their `d.Close`.
- [x] 1.3 THE DRAIN: `drainRetriageLanes` (matcher_test.go, a package
  function beside `awaitRetriage`) through `wait.For` on the lane-idle
  fact under `retriMu`; the three registrations (consumer_test.go:44,
  defects_test.go:51, ingest_stamp_test.go:67); `publishLane`'s planted
  lane released in its own cleanup (retriage_start_race_test.go); the
  two mid-test polls (`parkEnv.awaitNoRetriageLane`, the fingerprint
  hook cell's inline loop) call the one definition. No product code.
- [x] 1.4 THE BOUND from the record: the whole package once under `-race
  -v` — `ok … 375.846s`, no report; 108 drains, 82 idle at once, 26
  between 10 and 100 ms, the longest 91.2 ms → `retriageDrainBound`
  Quiet 100 ms × 125 = 12.5 s (`60-item1-whole-package-race-once-v.log`).
- [x] 1.5 THE PROOFS: the batch-7 pair `-count=20` `ok … 18.520s`
  (`62-`); the planted-lane cells and the merge cell `ok` (`63-`, no
  12.5 s wait); THE HOLD (`runReTriage` sleeping 400 ms at its top, a
  scratch copy) × the drain PRESENT, the pair `TestMatchTiers` →
  `TestParkSweepRecoversAndBounds`, `-count=10`: green 10 of 10, the
  drain's record 258 to 270 ms (`45-`); THE HOLD × the drain REMOVED
  (the three registrations deleted), ten processes: 7 of 10 red, CI's
  race whole — the read in `runReTriage`'s fail closure, the write in
  the park cell's `freeze` (`43-`, `49-1-` to `49-10-`). The instrumented
  copy reads the same timeline in every process (`50-1-` to `50-6-`);
  the silent three are the detector's own scheduler edges (the proposal
  names them); the rig once read no report (`51-`). The product file
  restored byte-identical after every proof (`item1-proof.sh`'s `cmp`).

## 2. Item 2 — `cmd/testorama`: `TestE2ETusResumeAfterKill`

- [x] 2.1 THE PROBE (`20-item2-probe-timeline-1.log`, an untracked copy,
  deleted): the 4 MiB event at 420.7 ms with the server at 2,330,301
  bytes; the kill 0.2 ms later; the staged bytes keep growing after the
  kill to exactly 4,194,304. The mechanism: `countingReader` emits at the
  client's READ position, tusgo sends the chunk after the read, and the
  settle is what the client had WRITTEN — the socket's buffers decide.
- [x] 2.2 THE RATES: the tip quiet ×1 pass (`81-`); under the rig ×40:
  **4 of 40 red** (`84-`, CI's own message at `tus_e2e_test.go:476`:
  4165301 ×2, 4066997, and once 2097152).
- [x] 2.3 THE CURE: the kill waits through `wait.For` for
  `stagedTotal >= 4<<20` after the client's cue; `tusStagedFloorBound`
  Quiet 400 ms (the probe's 356 ms, the run's 273.5 ms) × 50 = 20 s, a
  new wait's bound; no deadline widened, no product change.
- [x] 2.4 THE PROOFS: the fixed cell quiet ×1 pass, 7.24 s (`80-`), and once more on the
  final tree, 7.02 s, the staged wait 277.0 ms (`89-`);
  under the rig ×100: **100 of 100 green** (`ok … 1017.760s`; the staged wait 284 to 420 ms, mean 339 ms) (`87-`). THE HOLD (the cue moved to the
  2 MiB event): with the gate REMOVED quiet ×1 RED `staged offset =
  2097152` (`81-item2-hold0-once`), under the rig ×10 **10 of 10 red**,
  the same line (`85-`); with the gate kept quiet ×1 green, the staged wait 689 ms
  (`81-item2-hold-once`), under the rig ×10 **green, 10 of 10**, the
  staged wait at most 764 ms (`86-`).

## 3. Item 3 — `internal/healthcheck`: the refusal order pinned

- [x] 3.1 THE PIN: `TestCheckFailures`/"the address is refused before
  the certificate file is read" (healthcheck_test.go:184 to 199) — `Addr:
  "8080"` and an absent pair: `invalid listen address "8080"`, never
  `read the configured certificate`; green (`70-`).
- [x] 3.2 THE MUTANT (the certificate read moved ahead of
  `target.URLs()` in `Check`, `with-mutation.sh`): RED at
  healthcheck_test.go:194 naming `read the configured certificate`
  (`71-`); `healthcheck.go` restored, byte-identical to HEAD.

## 4. The spec

- [x] 4.1 `proposal.md`: the owner's standing words verbatim; a section
  per item with the red, the numbers, the cause, the cure, the pins and
  their mutants; the delta ruling; the zone.
- [x] 4.2 The deltas by the rooted assembler
  (`mech8-logs/build-deltas.py`, copied from `mech7-logs/` and re-cut
  for two spans): `specs/test-strategy/spec.md`, "No oracle waits on a
  transient state" carried whole, two scenarios appended (items 1 and
  2 — the precedent); `specs/ci-release/spec.md`, "Container image"
  carried whole, one scenario appended (item 3 — the letter changes: the
  order between the two refusals); `--check --root` rc 0, 0 lost words
  (`90-`, `91-`).
- [x] 4.3 `openspec validate fix-test-mechanics-batch-8 --strict`:
  "Change 'fix-test-mechanics-batch-8' is valid" (`92-gate-validate.log`).

## 5. The gates (each once, at the end)

- [x] 5.1 The triage package under `-race` — the pair ×20 and the whole
  package once (1.4, 1.5).
- [x] 5.2 `internal/healthcheck` focused: `ok` (3.1).
- [x] 5.3 The tus cell: quiet ×1, under the rig ×100, the hold ×10 ×2
  (2.2 to 2.4).
- [x] 5.4 `./devtool lint` once, at the end: lint-directives green (1275
  Go files walked), `0 issues.`, exit 0 (`94-gate-lint.log`; read again
  on the final tree after one comment-only touch, `96-gate-lint-final-tree.log`).
- [x] 5.5 `./devtool typos`: 2 findings over 4798 files, at the dictionary's
  recorded count 2 (both the tree's own), exit 0 (`95-gate-typos.log`,
  `97-gate-typos-final-tree.log`).
- [x] 5.6 The vocabulary gate: `vocab: OK — 3216 files walked` (`93-gate-vocab.log`, re-run on the final tree).
- [x] 5.7 No web surface moves: `git diff --stat -- web/` is empty; the
  web gates a landing under `web/` owes do not apply (A18).

## 6. The record

- [x] 6.1 The commit by strict pathspec, as the bot; the tip and the
  parent in the handoff reply (a commit cannot carry its own hash).
