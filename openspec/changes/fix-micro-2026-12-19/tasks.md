# Tasks: fix-micro-2026-12-19

THE LAWS: private clone on branch `fix-micro-2026-12-19` at `559ed6a6` (`main`
at the dispatch); the shared worktree READ-ONLY (reads with
`git --no-optional-locks`); logs under `~/.tmp-ci/micro-1219-logs/`; never
commit (the master lands by pathspec); `web/node_modules` is a symlink to the
worktree's: never an install through it; `dev lint` ONCE, at the very end (Go
files change); no design; the box: one heavy gate at a time, the devtool's cap
on. The master's brief is spec content, carried verbatim in the proposal. A13's
form: this spec-as-list and its implementation are one pass.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill; the publish-notes
  review's N1 and its tested tightening (read-only in the shared worktree);
  the docs micro's `docs-pins.sh` (a git-ignored log); `go.mod`'s drift
  (`go mod tidy -diff`: 34 lines, `02-tidy-readonly.out`); the publish job's
  steps; the pages that state the removal; `scripts/changelog-prerelease.py`'s
  fold (`merged_body`: entries unioned, notes dropped); the two requirements
  the deltas modify, as they stand in the root spec.
- [x] 1.2 `just dev-build` (the cap exported by hand): "devtool: built
  ./devtool" (`00-dev-build.log`).
- [x] 1.3 The pins, written once and run on the untouched tree FIRST: item 1's
  cell RED with its own message and the 34-line diff
  (`05-item1-pin-baseline-red.log`); item 2's probe GREEN under the old loop —
  the hole (`04-item2-probe-baseline-old-loop.log`), the tip's cells green
  (`03-…log`); item 3's six greps RED (`06-items-3-4-pins-at-baseline.log`,
  then the paragraph form `06b-…log`, then the phrase form on the two pages
  as they stand at `559ed6a6`, read in a scratch root,
  `06c-…phrase.log`); item 4's four stale pins as they stand (three red) and
  the lane's guards green (`06-…log`, `01-item4-pins-at-baseline.log`).

## 2. The items (one lane, one zone map — the proposal's "The zone")

- [x] 2.1 Item 1: `go mod tidy` applied to `go.mod` and `go.sum`
  (`20-…log`, `22-item1-go-mod-diff.patch`): five changed lines — numstat
  `1 2` and `0 2`; `go mod tidy -diff` answers nothing after
  (`21-…after.out`); the pin `cmd/devtool/go_mod_tidy_test.go`
  (`TestGoModTidyAnswersNothing`), written first and red at the baseline.
- [x] 2.2 Item 2: the loop of `TestReleaseWorkflowPublishJob` tightened by
  the record's text, verbatim (`24-item2-tightening.patch`: three lines);
  nothing else in the file moves; `release.yml` untouched.
- [x] 2.3 Item 3: one sentence in `DEVELOPMENT.md` (the end of the
  changelog-lifecycle subsection); one clause in `api.md`'s `token` sentence.
- [x] 2.4 Item 4: nothing — four moots decided by command (the guards G4a,
  G4b, G4e in `micro-pins.sh`), recorded in the proposal.

## 3. The pins and the mutants (red, then green; the mutants restored or in copies)

- [x] 3.1 Item 1 green: the cell `ok` (`23-item1-pin-green.log`);
  `./devtool build --quiet` rc 0, `bin/testorama` written (`60-dev-build.log`);
  `go build ./...` rc 0 and `go vet ./...` rc 0 under the machine-wide slot
  and the cap (`63-go-build-all-slotted.log`, `64-go-vet.log`; the first
  build's wrong slot pool is the proposal's conduct note, `61-…log`);
  P1g Dependabot and `Dockerfile.srv` byte-identical (`git diff --quiet`:
  no diff); P1d numstat `1 2`, `0 2`.
- [x] 3.2 Item 1's mutants on the tree, each restored byte for byte
  (`43-item1-mutants-summary.log`): M1 the tree at the drift — RED, 34 lines,
  naming the three go.mod lines and the two go.sum lines (`40-…log`); M2 `//
  indirect` on a direct requirement — RED, 13 lines (`41-…log`); M3 a stale
  go.sum line — RED, 13 lines, naming the two minio lines (`42-…log`); the
  cell green again after (`25-…log`, `70-…log`).
- [x] 3.3 Item 2 green under the tightened loop (`25-item2-tip-green-tightened.log`,
  rc 0); the mutants (`34-item2-mutants-summary.log`): M6 the record's probe
  RED at the loop (`30-…log`: "a step names release-notes.md inside the
  checkout", the step's `run` quoted); M8 a subdirectory spelling RED at the
  loop (`31-…log`); M1 and M4 RED at their first pins (`32-…log`, `33-…log`);
  each restored byte for byte.
- [x] 3.4 Item 3 green: `micro-pins.sh` "pins: OK (10 pins)"
  (`52-items3-4-pins-green-phrase.log`); the mutants M3-1 … M3-5 on scratch
  copies under `mut/` (removed after), each red at its pin
  (`53-item3-mutants.log`; the first run `51-…log` and its two conduct notes
  are the proposal's).

## 4. The gates

- [x] 4.1 The assembler wrote both deltas (`10-assembler-write.log`);
  `--check --root <clone>` rc 0 (`81-assembler-check.log`): ci-release
  MODIFIED 884 → 1014 words, one span, 0 replaced, 0 lost, plus the ADDED
  "The module files are tidy" (a true addition); docs MODIFIED 183 → 365
  words, two spans, 0 replaced, 0 lost; every block with a scenario.
- [x] 4.2 `openspec validate fix-micro-2026-12-19 --strict`: "Change
  'fix-micro-2026-12-19' is valid" (`80-validate.log`; the early run after
  the spec was written: `12-validate-early.log`).
- [x] 4.3 `bash scripts/check-vocabulary.sh` with the change folder and the
  new test staged: "vocab: OK — 3260 files walked" (`72-vocab.log`); the
  gate's own grep by hand over the folder and the zone: 0 hits.
- [x] 4.4 `./devtool typos --json`: ok — "2 at or under the dictionary's
  recorded count 2" (both pre-existing under `web/`; `73-typos.json`).
- [x] 4.5 `gofmt -l` on the two Go files: nothing (`74-gofmt.txt`).
- [x] 4.6 `dev lint` ONCE, at the end: `lint-directives: green: 1299 Go
  file(s) walked, no void //nolint directive`, the machine-wide slot 2 of 2,
  `0 issues.`, 1m01s (`90-lint.json`, `90-lint.stderr`).
- [x] 4.7 No `file:line` citation in the change's files (A4: the grep over
  the folder answers nothing); A18: the diff under `web/src` is empty (the
  code review alone is owed).

## 5. The handoff

- [x] 5.1 The handoff report (the lane-worker skill's format): what landed
  per file; the pins' red and green logs; the mutants' logs; the COMPLETE
  files-touched list; what the brief was silent on and the decision; then
  PARK for the one GLM review (A13, A7).
