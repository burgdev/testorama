# Tasks: fix-micro-2026-12-20

THE LAWS: private clone on branch `fix-micro-2026-12-20` at `23ba454c` (`main`
at the dispatch); the shared worktree READ-ONLY (reads with
`git --no-optional-locks`); logs under `~/.tmp-ci/micro-1220-logs/`; never
commit (the master lands by pathspec); `/usr/lib/go-1.27/bin` first on the
PATH in every shell; text only — no Go, no `web/`, no `dev lint` owed (no Go
file changes); no design; the box: no heavy gate runs (the typos gate walks
files alone); the banned word never written (AGENTS.md law 1). The master's
brief is spec content, carried verbatim in the proposal. A13's form: this
spec-as-list and its implementation are one pass.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill, the archived
  Dec 19 micro (the form); the ledger's two RULING entries of Dec 20 and the
  beats of 13:09, 15:11 and 16:12 (the sources of items 1 to 6); the two
  skills; the README's hit-area section and the script's header; the root
  spec's "The lane throughput budget" (where the lane laws live under
  `openspec/specs/`).
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`01-dev-build.log`).
- [x] 1.3 Item 5's old two lines copied from the file and compared with the
  brief's byte for byte BEFORE the edit: both identical
  (`02-item5-byte-check.log`).
- [x] 1.4 The pins written once (`micro-pins.sh`) and run on the untouched
  tree FIRST, in a scratch copy at `23ba454c`: 19 of 20 red (P5a green, the
  unchanged first line) (`04-pins-baseline-red.log`).

## 2. The items (one lane, one zone map — the proposal's "The zone")

- [x] 2.1 Item 1: A18's last sentence, the brief's text verbatim
  (`03-diff.patch`).
- [x] 2.2 Item 2: A19's last sentence, the brief's text verbatim.
- [x] 2.3 Item 3: the lane-master skill's four sentences — (c) in step 4,
  (a) and (d) in step 5, (b) in step 7.
- [x] 2.4 Item 4: the reviewer's line after the mutation section's first
  sentence, the brief's text verbatim.
- [x] 2.5 Item 5: the README's second line replaced by the brief's "new"
  line, the first line unchanged; the result compared with the brief's "new"
  lines byte for byte (`03b-item5-byte-check-after.log`: both identical).
- [x] 2.6 Item 6: nothing edited — the devtool's two queue items and the
  lane-laws heading's dates RETURNED in the proposal.

## 3. The pins and the mutants (red, then green; the mutants in scratch copies)

- [x] 3.1 The pins green on the tree: 24 of 24, the four guards among them
  (G1 the lane laws' heading byte-identical to HEAD; G2 `openspec/specs/`
  untouched; G3 `web/` untouched; G4 the script's header names both fault
  classes) (`05-pins-tree-green.log`).
- [x] 3.2 The mutants, eleven, each on a scratch copy, each red exactly
  where expected and nowhere else (`06-mutants.log`): M1, M1b (item 1); M2
  (item 2); M3a to M3d (item 3); M4 (item 4); M5a to M5c (item 5); the
  copies removed after; the tree's `git diff --stat` identical before and
  after; the pins green again on the tree.

## 4. The gates

- [x] 4.1 The assembler wrote the delta (`07-assembler-write-and-check.log`);
  `--check --root <clone>` rc 0: ci-release MODIFIED 696 → 964 words, three
  spans, 0 replaced, 0 lost, 11 scenarios; no line over 76 columns.
- [x] 4.2 `openspec validate fix-micro-2026-12-20 --strict`: "Change
  'fix-micro-2026-12-20' is valid" (`11-validate.log`; the delta-less run
  refused, `10-validate-delta-less.log`; the final run after the tasks were
  ticked: `14-validate-final.log`).
- [x] 4.3 The vocabulary gate: the gate's own grep by hand over the five
  files written, 0 hits; `bash scripts/check-vocabulary.sh` with the change
  folder added intent-to-add, clean (`12-vocab.log`).
- [x] 4.4 `./devtool typos --json`: at or under the dictionary's recorded
  count, none in this change's files (`13-typos.json`).
- [x] 4.5 The docs site: NO build owed — `docs-site/README.md` is not
  rendered (the proposal's item 5).
- [x] 4.6 No `file:line` citation in the change's files (A4); A18: the diff
  under `web/` empty (G3), nothing embedded (`09-embed-check.log`).

## 5. The handoff

- [x] 5.1 The handoff report (the lane-worker skill's format): per item the
  exact lines landed with greps; the pins' red and green logs; the mutants'
  logs; the COMPLETE files-touched list (the master's pathspec); what could
  not be applied byte for byte (nothing); then PARK for the one GLM review
  (A13, A7).
