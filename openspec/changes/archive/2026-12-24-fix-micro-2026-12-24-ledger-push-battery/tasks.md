# Tasks: fix-micro-2026-12-24-ledger-push-battery

THE LAWS: private clone on branch
`fix-micro-2026-12-24-ledger-push-battery` at `3dab6731` (`main` at
the dispatch); logs under `~/.tmp-ci/ledger-push-logs/`; never commit
(the master lands by pathspec); never an install through the symlinked
`web/node_modules` (nothing here installs anything); `dev lint` not
owed (zero Go files, nothing for it to read — the ci-and-docs micro's
precedent); no design (a config micro of one item); zero `web/`, zero
`web/src`, zero `web/tests`, zero Go, zero migrations, zero recipes,
zero docs pages; no cold docs build owed (the test-strategy page states
no trigger law — the brief's conditional, the proposal's decision 5).
`/usr/lib/go-1.27/bin` first on the PATH in every shell;
`TMPDIR=$HOME/.tmp-ci`. A13's form: this spec-as-list and its
implementation are one pass. THE FORM: the archived micros (the Dec 24
ci-and-docs micro nearest, the batch-files-default micro for one item).

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill, the two
  Dec 24 archived micros (ci-and-docs: proposal, tasks, deltas,
  assembler, pins; batch-files-default: proposal, tasks, delta), the
  five workflows' `on:` blocks (parsed, the pull_request-side ignores),
  the standing `ci-release` letter ("Tag-triggered release
  automation" and its neighbours), GitHub's workflow-syntax documentation (the
  `paths-ignore` semantics), the two Dec 24 pushes' file lists
  (`3dab6731`, `b4d9ada2`), the test-strategy page's greps.
  EVIDENCE: Read: the brief, AGENTS.md, the lane-worker skill, the
  ci-and-docs micro's five files and the batch-files-default micro's
  three; the five `on:` blocks parsed (PyYAML: `on.push` =
  `branches: [main]`, no paths key; four of five carry the
  pull_request-side screenshots ignore; `docs.yml` has no
  pull_request trigger); the standing letter read whole
  ("Tag-triggered release automation" carries add-docs-deploy's
  "no path filter" law and the docs-site-only deploy scenario — the
  carve's target); GitHub's docs read
  (`on.<push|pull_request|pull_request_target>.<paths|paths-ignore>`:
  "When all the path names match patterns in `paths-ignore`, the
  workflow will not run. If any path names do not match patterns in
  `paths-ignore`, even if some path names match the patterns, the
  workflow will run." — and "the workflow will only run when both
  filters are satisfied" for branches+paths); the two pushes:
  `git diff-tree --no-renames --name-only -r 3dab6731` answers
  `openspec/FOLLOWUPS.md` alone (+4 lines), `b4d9ada2` answers twenty
  paths (the ledger and nineteen outside it); the test-strategy greps
  in task 5.5's log.
- [x] 1.2 `just dev-build`.
  EVIDENCE: "devtool: built ./devtool (instant mode: ./devtool
  <command>)" (the devtool present before any gate ran).
- [x] 1.3 The pins written once (`pins.sh` under the lane's logs) and
  run on the untouched tree FIRST: RED at `3dab6731` — P1 the key
  absent in all five; P1-whole, P2, P5 and P6 green at the base.
  EVIDENCE: `20-pins-baseline.log`: P1 RED —
  `on.push.paths-ignore = None` named for all five; P1-whole GREEN;
  P2 GREEN (parse + actionlint at the base); P5 GREEN; P6 GREEN
  ("the zone untouched: nothing modified, untracked exactly the change
  folder"); `pins rc=1` (the expected red).

## 2. The spec-as-list (A13: one lane; the delta by the assembler)

- [x] 2.1 `build-deltas.py` under the lane's logs (the lanes' rooted
  form): the `ci-release` requirement "Tag-triggered release
  automation" carried whole with THREE declared spans (the docs
  no-path-filter sentence becomes the ledger exception and states the
  five workflows' law; the deploy scenario gains the ledger carve; one
  scenario appended); written, `--check --root` rc 0, zero lost words.
  EVIDENCE: `50-build-deltas-write.log`: the root spec untouched
  (equals the base letter @3dab6731), every span's anchor exactly
  once, wrote the delta (1113 → 1310 words; 3 declared spans;
  scenarios 11 → 12); `51-build-deltas-check.log`: the on-disk delta
  equals its derivation byte for byte, lost words 0, gained outside
  the spans 0, one MODIFIED block, the first line carries SHALL, no
  L-word, no `path:line` citation, `rc=0`.
- [x] 2.2 `proposal.md` (the fact, the item, the semantics, the zone,
  the pins and the mutants, the delta, "Silent on the brief").
  EVIDENCE: `proposal.md` written — the fact (the five bare push
  triggers, the measured push verified, the landing-with-ledger push,
  the standing letter's words), the rule, the semantics (GitHub's
  quoted words and the two-push dry reasoning, the honest limit), the
  zone, P1/P1-whole/P2/P5/P6 with M1/M2, the delta's form, seven
  decisions in "Silent on the brief".
- [x] 2.3 `openspec validate fix-micro-2026-12-24-ledger-push-battery
  --strict` before the items apply.
  EVIDENCE: `60-validate-before-impl.log`: "Change
  'fix-micro-2026-12-24-ledger-push-battery' is valid", rc 0.

## 3. The item (the five push blocks and the two header comments)

- [x] 3.1 The five workflows' `push` blocks gain the comment and
  `paths-ignore: ['openspec/FOLLOWUPS.md']`; `docs.yml`'s and
  `security.yml`'s header comments that stated the old law move with
  it; nothing else in the workflows changes.
  EVIDENCE: `git diff --numstat`: ci.yaml +11, docker.yml +11,
  dogfood.yml +11, docs.yml +16/−2 (the push block +11, the header
  comment's "No path filter" sentence re-cut +5/−2), security.yml
  +14/−2 (the push block +11, the header's "ride every push and PR"
  sentence re-cut +3/−2). The parsed documents change only in the five
  push blocks: P1-whole green (the tip's parse minus the new key
  equals the base's parse, cut from `3dab6731` by `git show`).
- [x] 3.2 `actionlint` on the five workflows, rc 0 each, beside the
  YAML parses (P2 green on the tip).
  EVIDENCE: `32-actionlint-after.log`: rc 0 over the five;
  `70-pins-green.log`: P2 GREEN — "all five parse and actionlint
  reads each clean".

## 4. The pins green, the mutants red (copies, never the tree)

- [x] 4.1 `pins.sh` on the tip: all green (P1 the key in all five,
  P1-whole the parses equal, P2, P5, P6 the zone).
  EVIDENCE: `70-pins-green.log`: P1 GREEN — "all five carry
  on.push.paths-ignore ['openspec/FOLLOWUPS.md'], branches [main]";
  P1-whole, P2, P5, P6 GREEN; `pins rc=0 (tip)`.
- [x] 4.2 M1, the key removed from one workflow in a copy under
  `mut/`: P1 red, naming the file.
  EVIDENCE: `71-mutant-M1.log`: P1 RED — `ci.yaml:
  on.push.paths-ignore = None` (the key removed from ci.yaml's copy
  under `mut/m1/`; the other four intact); P2, P5 GREEN; rc 1.
- [x] 4.3 M2, a tab in the `paths-ignore` block of a copy under
  `mut/`: the parse fails, P2 red, naming the file.
  EVIDENCE: `71-mutant-M2.log`: P2 RED — `docs.yml:yaml-parse
  docs.yml:actionlint` (a tab for the entry's indent in docs.yml's
  copy under `mut/m2/`; PyYAML refuses the character, actionlint
  reds with it); rc 1.
- [x] 4.4 `pins.sh` once more on the tree after the mutants: all
  green, the tree untouched by the mutants (the sha256s compared).
  EVIDENCE: `mut/tree-all-five.sha256` checked after the mutant runs:
  all five OK; `72-pins-green-after-mutants.log`: all pins GREEN,
  `pins rc=0 (after-mutants)`.

## 5. The gates

- [x] 5.1 `openspec validate fix-micro-2026-12-24-ledger-push-battery
  --strict` (the final read).
  EVIDENCE: `94-validate-final.log`: "Change
  'fix-micro-2026-12-24-ledger-push-battery' is valid", rc 0.
- [x] 5.2 `./devtool build` (the Go build, through the devtool's cap).
  EVIDENCE: `80-build.log`: ok, `GOFLAGS=-p=4 GOMAXPROCS=4 just
  build`, exit 0, 41.2 s, "compile-slot: took slot 2 of 2" (the slot
  law observed), `go build -o bin/testorama ./cmd/testorama`.
- [x] 5.3 `bash scripts/check-vocabulary.sh` (the tracked tree; the
  change's untracked files read by P5 beside it).
  EVIDENCE: `92-vocabulary.log`: "vocab: OK — 3424 files walked, no
  stray L-word outside the 44 allowlisted legitimate uses", rc 0; the
  change's untracked files by P5 (`70-pins-green.log`: no L-word, no
  `path:line` citation in the five workflows and the change's files).
- [x] 5.4 `./devtool typos`.
  EVIDENCE: `93-typos.log`: ok, exit 0 — "typos: 2 findings over 5285
  files … 2 at or under the dictionary's recorded count 2" (both
  findings pre-existing in files this change never touched:
  `web/src/views/TestRunReportView.vue` and
  `web/tests/navRailRound3.spec.ts`).
- [x] 5.5 The docs-page conditional, recorded: grep `push` (one line,
  the "Where it runs" cell) and grep `paths-ignore` (none) over
  `docs-site/docs/developers/test-strategy.md` — the page states no
  trigger law, no line added, no cold docs build owed.
  EVIDENCE: `35-docs-page-grep.log`: grep `push` answers one line (the
  Tier-3 row's "Where it runs" cell naming CI's push gate); grep
  `paths-ignore` answers none; the page states the gates' contents,
  never the trigger law — the brief's conditional fails, no line, no
  docs build.

## 6. The handoff

- [x] 6.1 The handoff report: what changed per file, the pins' logs,
  the complete file list (the zone), the gates' results; STOP there,
  never commit.
  EVIDENCE: the handoff report delivered to the master with this
  tick; the clone left dirty (the five modified workflows and the
  untracked change folder), never committed; no server started, no
  install run, no process left behind.
