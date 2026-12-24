# Tasks: fix-micro-2026-12-24-ci-and-docs

THE LAWS: private clone on branch `fix-micro-2026-12-24-ci-and-docs`
at `80774641` (`main` at the dispatch); logs under
`~/.tmp-ci/micro-1224-logs/`; never commit (the master lands by
pathspec); never an install through the symlinked `web/node_modules`
(the docs site's install is its own, private under `docs-site/`);
`dev lint` not owed (no Go file changes; nothing for it to read); no
design; zero `web/src`, zero `web/tests`, zero Go, zero migrations,
zero recipes; one heavy gate at a time. `/usr/lib/go-1.27/bin` first on
the PATH in every shell; `TMPDIR=$HOME/.tmp-ci`. A13's form: this
spec-as-list and its implementation are one pass. THE FORM: the
archived micros (the Dec 22 docs-citations micro nearest).

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill, the Dec 22
  archived micro (proposal, tasks, its deltas, its assembler, its pins),
  every one of the sixty-two cited lines beside the tree at the base
  (`10-citations-read-at-base.log`), the symbols each sentence names
  (`11-`, `13-symbols-verified-at-base*.log`), the justfile's twelve
  call lines by a recipe-header walk, the storage arithmetic in the
  tree (`16-slot-arithmetic-read.log`), the five workflows' download
  steps, the quarantine count (`15-quarantine-count-at-base.log`).
  EVIDENCE: Read: the brief, AGENTS.md, the lane-worker skill, the Dec 22 micro's five files, the sixty-two cited lines beside the tree (`10-citations-read-at-base.log`, 735 lines), the symbols named (`11-`, `12-`, `13-symbols-verified-at-base*.log`), the twelve call lines by the walk, the arithmetic (`16-slot-arithmetic-read.log`), the workflows' sixteen steps, the quarantine count (`15-quarantine-count-at-base.log`: 0 annotations).
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).
  EVIDENCE: `00-dev-build.log`: "devtool: built ./devtool (instant mode: ./devtool <command>)".
- [x] 1.3 The pins, written once (`pins.sh` under the lane's logs) and run
  on the untouched tree FIRST: RED at `80774641`, rc 1 — P1 thirteen
  download steps, zero markers; P2 zero; P3 sixty lines, sixty-two
  tokens; P4 "Eight"; P6 the zone untouched; P1-whole, P1-yaml,
  P2-no-measurement, P3b, P4-tree and P5-touched-lword green at the
  base, as the proposal reads them (`20-pins-baseline.log`).
  EVIDENCE: `20-pins-baseline.log`, the FINAL pins over the pristine base (a `git archive` of `80774641` under the logs, the tree untouched): RED, rc 1 — P1 13/0/0/0 and thirteen URLs on their own lines; P1-returned five workflows bare; P2 0; P3 60 lines, 62 tokens; P3b-named fifteen names absent; P4 Eight ×1, Nine ×0; P4-named `_docs-screenshots` absent; P1-yaml, P1-whole, P2-no-measurement, P3b, P4-tree and P5-touched-lword green at the base, as the proposal reads them.

## 2. The spec-as-list (A13: one lane; the deltas by the assembler)

- [x] 2.1 `build-deltas.py` under the lane's logs (the lanes' rooted
  form): the `ci-release` requirement "Every `just` download in the
  workflows retries" ADDED with two scenarios; the `docs` requirement
  "The handbook documents slow storage" carried whole with two declared
  spans (the subsection's list gains the arithmetic; one scenario
  appended); the `test-strategy` requirement "The strategy document"
  carried whole with two declared spans (the citation paragraph's last
  sentence becomes the law for every other file and for counts; one
  scenario appended); written (`50-build-deltas-write.log`),
  `--check --root` rc 0, zero lost words (`51-build-deltas-check.log`).
  EVIDENCE: `50-build-deltas-write.log`: ci-release +313 words (one requirement, two scenarios), docs 200 → 336, test-strategy 307 → 460 (two declared spans each); `51-build-deltas-check.log`: every check ok, `TOTAL lost words: 0`, rc 0.
- [x] 2.2 `proposal.md` (the four items, the facts, the zone, the pins
  and the mutants, the deltas, the return, "Silent on the brief").
  EVIDENCE: `proposal.md`, 256 lines: the facts, the four items, the return, the zone, the pins and the mutants, the deltas, eight decisions in "Silent on the brief".
- [x] 2.3 `openspec validate fix-micro-2026-12-24-ci-and-docs --strict`
  before the items apply (`60-validate-before-impl.log`).
  EVIDENCE: `60-validate-before-impl.log`: "Change 'fix-micro-2026-12-24-ci-and-docs' is valid", rc 0 — after one rewrap: the strict validator reads a requirement's FIRST line alone for SHALL, so the `ci-release` letter's first line now carries it.

## 3. The items (one lane, one zone map — the proposal's "The zone")

- [x] 3.1 Item 1, the retry at the thirteen sites of the two named
  workflows, by `apply-item1.py` (every bare block matched to its
  download line one to one; a second run refuses; `30-apply-item1.log`):
  `ci.yaml` +128/−32, `release.yml` +80/−20. The behaviour:
  `test-step.sh` runs each wrapped step's extracted script under
  `bash -e` with stubbed `curl`, `sudo`, `sleep` and `tar`, four modes
  per site, 52 of 52 green (`31-step-test.log`); `actionlint` v1.7.12
  clean before and after (`32-actionlint-{before,after}.log`); every
  workflow parses (P1-yaml).
  EVIDENCE: `30-apply-item1.log`: ci.yaml 8 blocks matched 8 download lines and wrapped; release.yml 5 and 5; a second run REFUSED both. `31-step-test.log`: 13 sites × 4 modes = 52 PASS, 0 FAIL, under `bash -e` with stubbed curl, sudo, sleep and tar; the loud line: `::error::just: all 3 download attempts failed (last exit 2): https://github.com/casey/just/releases/download/1.59.0/just-1.59.0-x86_64-unknown-linux-musl.tar.gz`. `32-actionlint-before.log` and `32-actionlint-after.log`: rc 0 both (v1.7.12; no shellcheck on this box, so its shell read is syntax alone — the stub runs are the behaviour's proof). P1-yaml: every workflow parses.
  LANDING (the master, Dec 24): the three returned sites wrapped by `apply-item1.py <root> docs.yml docs-screenshots.yml security.yml` (one site each): the marker at sixteen sites over five workflows; the three workflows parse under `actionlint`; P1 sixteen.
- [x] 3.2 Item 2, the arithmetic sentence on the storage page, by
  `apply-items234.py` (S1, asserted once; `40-apply-items234.log`).
  EVIDENCE: `40-apply-items234.log` [S1], asserted once; `git diff --numstat`: +5/−1 on the storage page.
- [x] 3.3 Item 3, the sixty-two citations, by `apply-items234.py` (each
  replacement asserted to match exactly once; `40-apply-items234.log`
  carries every before and after with its line). The table (the line
  numbers elided as `:<n>`: the change's files carry no `path:line`
  token; the whole text is in the log):

| # | where (the sentence's own words) | before | after | form |
| --- | --- | --- | --- | --- |
| R1 | the tier row Tier 1, the timeout cell | "vitest 20 s per test and hook (`web/vitest.config.ts:<n>`)" | "vitest 20 s per test and hook (`testTimeout` and `hookTimeout` in `web/vitest.config.ts`)" | KEY |
| R2 | the tier row Tier 2, the where cell | "the lane gate and CI's pull-request gate (`.github/workflows/ci.yaml:<n>`)" | "the lane gate and CI's pull-request gate (`.github/workflows/ci.yaml`, its `ci` job)" | SYMBOL |
| R3 | the tier row Tier 3, the timeout cell | "each journey 30 s (`web/tests/journey/playwright.config.ts:<n>`)" | "each journey 30 s (`timeout` in `web/tests/journey/playwright.config.ts`)" | KEY |
| R4 | the tier row Tier 3, the where cell | "the merge-to-main gate and CI's push gate (`.github/workflows/ci.yaml:<n>`)" | "the merge-to-main gate and CI's push gate (`.github/workflows/ci.yaml`, the `ci` job's push-only leg `release-e2e`)" | SYMBOL |
| R5 | the kind row Web unit (vitest) | "20 s test and hook timeouts (`web/vitest.config.ts:<n>`)" | "20 s test and hook timeouts (`testTimeout`, `hookTimeout` in `web/vitest.config.ts`)" | KEY |
| R6 | the kind row Journey (Playwright) | "`workers: 1`, `retries: 0`, 30 s (`web/tests/journey/playwright.config.ts:<n>`)" | "`workers: 1`, `retries: 0`, 30 s (`workers`, `retries`, `timeout` in `web/tests/journey/playwright.config.ts`)" | KEY |
| R7 | the kind row Visual (Playwright) | "`maxDiffPixelRatio` 0.001 (`web/tests/visual/playwright.config.ts:<n>`)" | "`maxDiffPixelRatio` 0.001 (`toHaveScreenshot` in `web/tests/visual/playwright.config.ts`)" | SYMBOL |
| R8 | No oracle waits on a transient state: Precedent `awaitRetriage` | "Precedent: `awaitRetriage` (`internal/triage/matcher_test.go:<n>`)" | "Precedent: `awaitRetriage` (`internal/triage/matcher_test.go`)" | DROP |
| R9 | the same paragraph: `TestRetriageWaitIsAnchoredOnThePass` | "(`internal/triage/retriage_wait_pin_test.go:<n>`) pins the anchor, so" | "(`internal/triage/retriage_wait_pin_test.go`) pins the anchor, so" | DROP |
| R10 | the same paragraph: `awaitWalkDone` | "`awaitWalkDone` (`web/tests/journey/scale.e2e.ts:<n>`) waits for the" | "`awaitWalkDone` (`web/tests/journey/scale.e2e.ts`) waits for the" | DROP |
| R11 | the same paragraph: the scroll journey's poll | "journey polls the position (`web/tests/journey/ds-runs-live.e2e.ts:<n>`)." | "journey polls the position (`expect.poll` on `mainScrollTop` in ⏎ `web/tests/journey/ds-runs-live.e2e.ts`)." | SYMBOL |
| R12 | Every timing bound states its margin: the one-wait shape | "(`cmd/testorama/e2e_test.go:<n>`): one goroutine waits, a cleanup" | "(`cmd/testorama/e2e_test.go`): one goroutine waits, a cleanup" | DROP |
| R13 | the same sentence: `TestE2ECleanupWaitsOnce` | "(`cmd/testorama/e2e_test.go:<n>`) names any `Wait()` outside the" | "(`cmd/testorama/e2e_test.go`) names any `Wait()` outside the" | DROP |
| R14 | the same paragraph: the pidfile script's comparison | "executable before it signals (`scripts/stop-recorded-pid.sh:<n>`)." | "executable before it signals (`$exe` against `$expected`)." | SYMBOL |
| R15 | the same paragraph: the plugin package's `TestMain` | "The plugin package's `TestMain` (`internal/plugin/host_test.go:<n>`)" | "The plugin package's `TestMain` (`internal/plugin/host_test.go`)" | DROP |
| R16 | the call-stack limit: `TestStackOracle` | "Precedent: `TestStackOracle` (`internal/script/engine_test.go:<n>`)" | "Precedent: `TestStackOracle` (`internal/script/engine_test.go`)" | DROP |
| R17 | the same sentence: `soakLimits()` | "(`internal/script/worker_test.go:<n>`) is a clock wide open on" | "(`internal/script/worker_test.go`) is a clock wide open on" | DROP |
| R18 | the same paragraph: the security suite's 150 s | "leg with margin" (`web/tests/security/playwright.config.ts:<n>`); the" | "leg with margin" (its `timeout` key's comment, ⏎ `web/tests/security/playwright.config.ts`); the" | KEY |
| R19 | the same paragraph: the import walk's budget header | "import walk's budget header (`internal/importfmt/parallel_perf_test.go:<n>`)" | "import walk's budget header (`internal/importfmt/parallel_perf_test.go`)" | DROP |
| R20 | the same paragraph: the margin lives in the type | "margin lives in the type (`internal/testutil/wait/wait.go:<n>`)." | "margin lives in the type (`wait.Bound` in `internal/testutil/wait/wait.go`)." | SYMBOL |
| R21 | the wall-clock margin: `TestMessageSearchOwnerShapeEvidence` | "(`internal/query/fts_test.go:<n>`) reads its build from the race pair" | "(`internal/query/fts_test.go`) reads its build from the race pair" | DROP |
| R22 | the budget's teeth: `TestPerfSmokeBudgetRedsOnSerialWalk` | "(`internal/importfmt/parallel_perf_test.go:<n>`) is the import" | "(`internal/importfmt/parallel_perf_test.go`) is the import" | DROP |
| R23 | the same sentence: the vocabulary gate's floor | "than ten files (`scripts/check-vocabulary.sh:<n>`); the static pins of L1 and L2" | "than ten files (its `$checked` floor); the static pins of L1 and L2" | SYMBOL |
| R24 | A cell restores what it stubs: the e2e build | "Precedent: the e2e build (`cmd/testorama/e2e_test.go:<n>`) records" | "Precedent: the e2e build (`e2eBuild` in `cmd/testorama/e2e_test.go`) records" | SYMBOL |
| R25 | the same sentence: the package `TestMain` | "(`cmd/testorama/sandbox_worker_e2e_test.go:<n>`) removes it on every" | "(`cmd/testorama/sandbox_worker_e2e_test.go`) removes it on every" | DROP |
| R26 | the same sentence: the plugin `TestMain` | "the plugin `TestMain` ⏎ (`internal/plugin/host_test.go:<n>`); the rig's traps" | "the plugin `TestMain` ⏎ (`internal/plugin/host_test.go`); the rig's traps" | DROP |
| R27 | the same sentence: the rig's traps | "(`scripts/stress-run.sh:<n>`)." | "(`scripts/stress-run.sh`, its `finish` trap)." | SYMBOL |
| R28 | The saturated run: the report line | "(`scripts/stress-run.sh:<n>`) is the proof a run was saturated." | "(`scripts/stress-run.sh`, its `finish` report line) is the proof a run was saturated." | SYMBOL |
| R29 | L7: the quarantine gate | "Precedent: `scripts/check-quarantine.sh` (`scripts/check-quarantine.sh:<n>`) ⏎ runs in Tier 2" | "Precedent: `scripts/check-quarantine.sh` ⏎ runs in Tier 2" | DROP |
| R30 | L7: the precedent cell (the tree shows its quarantine lifted) | "owner, and counts them; the quarantined journey at ⏎ `web/tests/journey/audit-cells.e2e.ts:<n>` carries both, and fails by ⏎ name the day it passes." | "owner, and counts them; the audit's coarse-pointer cell ⏎ (`web/tests/journey/audit-cells.e2e.ts`, "the coarse-pointer floor at ⏎ 390 on the defects surface") carried both under its quarantine and was ⏎ lifted with its fix, as the comment above the cell records." | TRUTH |
| R31 | The rig: the forwarded signal | "to the command's group at once (`scripts/stress-run.sh:<n>`), and" | "to the command's group at once (`scripts/stress-run.sh`, `forward`), and" | SYMBOL |
| R32 | The serial manifest: the manifest's opening | "`scripts/test-serial.txt` (`scripts/test-serial.txt:<n>`) names Go" | "`scripts/test-serial.txt` names Go" | DROP |
| R33+R34 | the same section: the first two rows | "The first two rows landed with this change: `internal/auth` ⏎ (`scripts/test-serial.txt:<n>`) and `internal/ingest` ⏎ (`scripts/test-serial.txt:<n>`), each a fixture that migrates a" | "The first two rows landed with this change: `internal/auth` ⏎ and `internal/ingest` (their rows in `scripts/test-serial.txt`), ⏎ each a fixture that migrates a" | SYMBOL |
| R35 | The heavy-package manifest: the manifest's opening | "`scripts/test-heavy.txt` (`scripts/test-heavy.txt:<n>`) names the Go" | "`scripts/test-heavy.txt` names the Go" | DROP |
| R36 | the template list: the package's doc | "`internal/testutil/dbtemplate` (`internal/testutil/dbtemplate/dbtemplate.go:<n>`) ⏎ runs the embedded migrations once per test binary" | "`internal/testutil/dbtemplate` (`internal/testutil/dbtemplate/dbtemplate.go`, ⏎ its package doc) runs the embedded migrations once per test binary" | DROP |
| R37+R38 | the same list: `db.Open` and `(*DB).Migrate` | "(`internal/db/db.go:<n>`, `internal/db/db.go:<n>`), the path" | "(`internal/db/db.go`), the path" | DROP |
| R39 | the same list: the zone test | "(`internal/testutil/dbtemplate/zone_test.go:<n>`) and the zone H guard" | "(`internal/testutil/dbtemplate/zone_test.go`, ⏎ `TestZoneHStaticPinNoMigrationLogicOfItsOwn`) and the zone H guard" | SYMBOL |
| R40 | the same list: the zone H guard | "(`internal/testutil/wait/zone_test.go:<n>`). The build runs under a" | "(`internal/testutil/wait/zone_test.go`, `TestZoneHNoProductFileImportsTestutil`). ⏎ The build runs under a" | SYMBOL |
| R41 | the same list: the key | "(`internal/testutil/dbtemplate/dbtemplate.go:<n>`): the SHA-256 over" | "(`key` in `internal/testutil/dbtemplate/dbtemplate.go`): the SHA-256 over" | SYMBOL |
| R42 | the same list: `TestKeyDiffersForEveryChange` | "(`internal/testutil/dbtemplate/dbtemplate_test.go:<n>`), fed two" | "(`internal/testutil/dbtemplate/dbtemplate_test.go`), fed two" | DROP |
| R43 | the same list: `Copy` | "(`internal/testutil/dbtemplate/dbtemplate.go:<n>`) fails the test" | "(`internal/testutil/dbtemplate/dbtemplate.go`) fails the test" | DROP |
| R44 | the same list: the build line | "(`internal/testutil/dbtemplate/dbtemplate.go:<n>`). The lock guards no" | "(`internal/testutil/dbtemplate/dbtemplate.go`, `buildTemplate`). The lock guards no" | SYMBOL |
| R45 | the same list: `dbtemplate.Remove()` | "(`internal/testutil/dbtemplate/dbtemplate.go:<n>`) after `m.Run()` and" | "(`internal/testutil/dbtemplate/dbtemplate.go`) after `m.Run()` and" | DROP |
| R46 | the same list: the e2e harness's shape | "(`cmd/testorama/sandbox_worker_e2e_test.go:<n>`): a failed removal is" | "(`cmd/testorama/sandbox_worker_e2e_test.go`): a failed removal is" | DROP |
| R47 | the same list: the next build's sweep | "(`internal/testutil/dbtemplate/dbtemplate.go:<n>`): a root younger" | "(`internal/testutil/dbtemplate/dbtemplate.go`, `sweepDeadRoots`): a root younger" | SYMBOL |
| R48 | the pool tests: `sqlitePassDB` | "(`sqlitePassDB`, `internal/ops/oneshot_test.go:<n>`)" | "(`sqlitePassDB`, `internal/ops/oneshot_test.go`)" | DROP |
| R49+R50 | the pool tests: the serial manifest's two rows | "The serial manifest's two rows (`scripts/test-serial.txt:<n>`, ⏎ `scripts/test-serial.txt:<n>`) name this fixture as the real fix and" | "The serial manifest's two rows (`internal/auth` and `internal/ingest` in ⏎ `scripts/test-serial.txt`) name this fixture as the real fix and" | SYMBOL |
| R51+R52 | the steal-margin tests: the clock seam | "(`ClaimJob`'s `now`, `internal/db/jobs.go:<n>`; `RegistryOptions.Now`, ⏎ `internal/ops/jobs.go:<n>`), as the steal-margin test beside them" | "(`ClaimJob`'s `now` in `internal/db/jobs.go`; `RegistryOptions.Now` ⏎ in `internal/ops/jobs.go`), as the steal-margin test beside them" | DROP |
| R53 | the same paragraph: the pragma on the write pool's DSN | "`internal/db/db.go:<n>`), and the fixture carries no workaround for it." | "`openSQLite` in `internal/db/db.go`), and the fixture carries no ⏎ workaround for it." | SYMBOL |
| R54 | the busy-box probe: the house threshold | "(`cmd/testorama-srv/startup_test.go:<n>`) on both sides of every auth," | "(`srvStartupQuietBusy` in `cmd/testorama-srv/startup_test.go`) on both ⏎ sides of every auth," | SYMBOL |
| R55 | the one wait helper: the package | "`internal/testutil/wait` (`internal/testutil/wait/wait.go:<n>`). This" | "`internal/testutil/wait` (`wait.For`, `internal/testutil/wait/wait.go`). This" | SYMBOL |
| R56 | the same section: `retriageWaitBound` | "(`internal/triage/matcher_test.go:<n>`), its comment shortened:" | "(`internal/triage/matcher_test.go`), its comment shortened:" | DROP |
| R57 | L3's comment form: `retriageWaitBound` | "(`internal/triage/matcher_test.go:<n>`) and the e2e cleanup's" | "(`internal/triage/matcher_test.go`) and the e2e cleanup's" | DROP |
| R58 | the same sentence: `e2eCleanupBound` | "`e2eCleanupBound` (`cmd/testorama/e2e_test.go:<n>`), both declared with" | "`e2eCleanupBound` (`cmd/testorama/e2e_test.go`), both declared with" | DROP |
| R59+I4 | The pidfile script: the sites sentence (item 4: nine; the seed's reset mode re-cited) | "Eight sites call it: `_demo-live` twice, the SSE stop (`_demo-all`), ⏎ `_demo-stop` (its port-holder branch too), `_demo-clean`, ⏎ `dogfood-clean`, `_journey-stop` (its port-holder branch too) and the ⏎ demo seed's reset mode (`web/scripts/demo-seed.sh:<n>`). Each names its ⏎ own expectation: a ⏎ server site its own binary (`$(pwd)/.demo/testorama`, ⏎ `$(pwd)/bin/testorama`, `$(pwd)/.journey/testorama`), the watcher the ⏎ demo binary with the argument `watch`, the SSE capture `curl` with ⏎ the argument `/api/v1/events`." | "Nine sites call it: `_demo-live` twice, the SSE stop (`_demo-all`), ⏎ `_demo-stop` (its port-holder branch too), `_demo-clean`, ⏎ `dogfood-clean`, `_journey-stop` (its port-holder branch too), the docs ⏎ screenshots' cleanup (`_docs-screenshots`, its server under the scratch ⏎ home) and the demo seed's reset mode (`web/scripts/demo-seed.sh`, its ⏎ `reset` mode, through `just demo stop`); the evidence-pair and CI ⏎ scripts under `scripts/` stop their scratch servers by it too. Each ⏎ names its own expectation: a ⏎ server site its own binary (`$(pwd)/.demo/testorama`, ⏎ `$(pwd)/bin/testorama`, `$(pwd)/.journey/testorama`, the docs ⏎ screenshots' `$home/testorama`), the watcher the demo binary with the ⏎ argument `watch`, the SSE capture `curl` with ⏎ the argument `/api/v1/events`." | TRUTH |
| R60 | the same section: the comparison | "compared with the site's own expected path (`scripts/stop-recorded-pid.sh:<n>`)." | "compared with the site's own expected path (`$exe` against `$expected`)." | SYMBOL |
| R61 | the same section: the bounded 15 s | "half again; `scripts/stop-recorded-pid.sh:<n>`), then KILL." | "half again; `BOUND` in `scripts/stop-recorded-pid.sh`), then KILL." | SYMBOL |
| R62 | The scale family's quiet precondition: the refusal line | "the probe's own refusal line, 22 ms (`web/tests/journey/scale.e2e.ts:<n>`)." | "the probe's own refusal line, 22 ms (`scrollFrameStats` in `web/tests/journey/scale.e2e.ts`)." | SYMBOL |

  Thirty-one drops, twenty-four symbols, five keys, two truths (R30 the
  L7 precedent written as the tree shows it; R59 the sites sentence with
  item 4); the seventeen rotted lines in `13-rot-tally.txt`.
  EVIDENCE: `40-apply-items234.log` [R1 … R62], each asserted to match exactly once: 62 → 0 tokens (`70-pins-green.log`, P3), every re-cited name found in its file (P3b, 58 pairs) and named on the page (P3b-named); the seventeen rotted lines in `13-rot-tally.txt`; `git diff --numstat`: +79/−68 on the page.
- [x] 3.4 Item 4, the sites sentence: nine, `_docs-screenshots` named
  with its expectation, the scripts' clause (R59+I4 above). Counted from
  the tree: the justfile's seven calling recipes at twelve lines, the
  seed's reset mode through `just demo stop` (`P4-tree`).
  EVIDENCE: `40-apply-items234.log` [R59+I4]: Nine, `_docs-screenshots` named with its expectation, the scripts' clause; P4 Nine ×1, an old count ×0; P4-tree the seven calling recipes counted from the justfile; P4-named all seven on the page.

## 4. The proofs

- [x] 4.1 The pins green on the tree (`70-pins-green.log`).
  EVIDENCE: `70-pins-green.log`: `pins: OK`, rc 0, 17 PASS, 0 FAIL, 0 SKIP.
- [x] 4.2 The mutants, each in a COPY of the touched file under the
  lane's logs `mut/`, each red: M1 the retry removed at one site of
  `ci.yaml` (P1); M2 the sentence removed from the storage page (P2);
  M3 one line citation put back on the strategy page (P3); M4 the old
  count put back (P4) (`71-mutants.log`); the pins green again on the
  tree after (`72-pins-green-after-mutants.log`).
  EVIDENCE: `71-mutants.log` and `71-mutant-M{1,2,3,4}.log`: each mutant rc 1 with exactly its own pin FAIL and the other twelve PASS — M1 P1 13/12/12/12; M2 P2 0; M3 P3 one token (the `awaitWalkDone` citation put back); M4 P4 Nine ×0, an old count ×1. The copies under `scratch/M1 … M4/` (hard links to a `git archive` copy, the mutated file rewritten after its link was removed); the tree untouched throughout. `72-pins-green-after-mutants.log`: OK, rc 0.
- [x] 4.3 `./devtool build` (`80-build.log`).
  EVIDENCE: `80-build.log`: `"ok": true`, exit 0, 15.4 s, "compile-slot: took slot 1 of 2".
- [x] 4.4 The docs build ONCE, cold, at the end, through the devtool
  (`"ok": true`; the tree clean after it) (`90-docs-build.log`,
  `91-tree-after-docs-build.txt`).
  EVIDENCE: `90-docs-build.log`: `"ok": true`, exit 0, 126.5 s, cold (no `docs-site/node_modules` before it; the install is the docs site's own), Docusaurus strict compiled, `check-explorer-assets: OK`; `91-tree-before-docs-build.txt` and `91-tree-after-docs-build.txt` identical (the four tracked files and the change folder, nothing generated left behind); `90-docs-build.pids`: the devtool, just, pnpm and docusaurus processes, none alive after (the sweep in the handoff).
- [x] 4.5 `bash scripts/check-vocabulary.sh` over the untracked files
  too (`92-vocab.log`); `./devtool typos` (`93-typos.log`).
  EVIDENCE: `92-vocab.log`: "vocab: OK — 3423 files walked, no stray L-word" (the gate's source is `find . -type f`, so the untracked change folder is inside the walk), and by hand: no L-word, no two-word noun in the change folder. `93-typos.log`: `"ok": true`, "2 findings over 5273 files … at or under the dictionary's recorded count 2" (both pre-existing under `web/`; none in this change's files).
- [x] 4.6 `openspec validate … --strict` after the items
  (`94-validate-final.log`); the assembler's `--check --root` again
  (`95-build-deltas-final.log`); the pins a last time
  (`96-pins-final.log`); the diff stat (`97-diff-stat.log`).

  EVIDENCE: `94-validate-final.log`: valid, rc 0. `95-build-deltas-final.log`: rc 0, `TOTAL lost words: 0`. `96-pins-final.log`: OK, rc 0, 17 PASS. `97-diff-stat.log`: four files, +292/−121; the zone exactly the four tracked files and the change folder (five files, 561 lines).