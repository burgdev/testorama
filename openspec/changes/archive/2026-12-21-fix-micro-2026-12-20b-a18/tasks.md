# Tasks: fix-micro-2026-12-20b-a18

THE LAWS: private clone on branch `fix-micro-2026-12-20b-a18` at `7d58aa82`
(`main` at the dispatch); the shared worktree READ-ONLY (reads with
`git --no-optional-locks`); logs under `~/.tmp-ci/micro-a18-logs/`; never
commit (the master lands by pathspec); `/usr/lib/go-1.27/bin` first on the
PATH in every shell; text only — no Go, no `web/`, no `dev lint` owed (no Go
file changes); no design; the box: no heavy gate runs (the typos gate walks
files alone); the banned word never written (AGENTS.md law 1). The master's
brief is spec content, carried verbatim in the proposal. A13's form: this
spec-as-list and its implementation are one pass.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief; AGENTS.md; the lane-worker skill; the archived
  first micro of Dec 20 (the form: its proposal as a list, its tasks, its
  delta, its pin script and assembler under `~/.tmp-ci/micro-1220-logs/`);
  Opus's ruling record whole (`ruling-a18-opus.md`) and the ledger's RULING
  entry of Dec 20 (DELEGATED to Opus); the three skills; the root spec's
  "The lane throughput budget" at `7d58aa82`.
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`01-dev-build.log`).
- [x] 1.3 The record's two A18 blocks cut by a script (never retyped) into
  `a18-current.txt` and `a18-new.txt`; the tree's block at `7d58aa82`
  compared by `cmp` to the record's current block BEFORE the edit:
  identical (`a18-tree-at-head.txt`, sha256 `57df75f2…`).
- [x] 1.4 The pins written once (`micro-pins.sh`) and run on the untouched
  tree FIRST, in a scratch copy at `7d58aa82`: 2 of 56 green (P1h, P4k: the
  two "kept" pins), 54 red (`04-pins-baseline-red.log`); the tree after
  A18's replacement alone: item 1's pins green, the rest red
  (`04b-pins-after-item1.log`); after the skills and the delta: 58 green,
  the change folder's pins alone red (`04c-pins-mid-way.log`).

## 2. The item (one lane, one zone map — the proposal's "The zone")

- [x] 2.1 Brief item 1: A18 replaced WHOLE by the record's text, byte for
  byte (`03-diff.patch`; the tree's block compared by `cmp` to the record's
  new block AFTER the edit: identical, `a18-tree-after.txt`, sha256
  `398e93e9…`).
- [x] 2.2 Brief items 2 and 3: the delta written by the rooted assembler
  (`build-deltas.py`, the first micro's shape) at `7d58aa82`: two pure
  insertions — the attribution, the bound, the pair's definition and the
  reached-screen sentence in SHALL form; the sibling scenario "The screen
  reached decides".
- [x] 2.3 Brief item 4: the lane-ui-reviewer's "A NO-PIXEL CHANGE IS EXEMPT"
  bullet and the lane-master's "No pixel, no UI review (A18)" bullet gain
  the two sentences (verbatim, with the exemption, behind the lead-in);
  the lane-worker's "The handoff report" gains the pair's duties.
- [x] 2.4 The change folder: the proposal as a list (the brief verbatim,
  the item with its pins and mutants, the returned ledger line).

## 3. The pins and the mutants (red, then green; the mutants in scratch copies)

- [x] 3.1 The pins green on the tree: 62 of 62, the six guards among them
  (G1 the lane laws' heading byte-identical to HEAD; G2 `openspec/specs/`
  untouched; G3 `web/` untouched; G4 no `file:line` citation; G5 the
  banned word in none of the written files; G6 one diff hunk per skill)
  (`05-pins-tree-green.log`).
- [x] 3.2 The mutants, twenty-three, each on a scratch copy, each red
  exactly where expected and nowhere else (`06-mutants.log`): M1a to M1f
  (A18); M2a to M2f (the delta's requirement); M3a to M3d (the sibling
  scenario); M4a to M4g (the three skills); the copies removed after; the
  tree's `git diff --stat` identical before and after; the pins green again
  on the tree.

## 4. The gates

- [x] 4.1 The assembler wrote the delta (`07-assembler-write-and-check.log`);
  `--check --root <clone>` rc 0: ci-release MODIFIED 964 → 1336 words, two
  spans, 0 replaced, 0 lost, 12 scenarios; no line over 76 columns.
- [x] 4.2 `openspec validate fix-micro-2026-12-20b-a18 --strict`: "Change
  'fix-micro-2026-12-20b-a18' is valid" (`11-validate.log`; the final run
  after the tasks were ticked: `14-validate-final.log`).
- [x] 4.3 The vocabulary gate: the gate's own grep by hand over the six
  files written, 0 hits (AGENTS.md: its allowlisted law lines, the count
  unchanged from HEAD); `bash scripts/check-vocabulary.sh` with the change
  folder added intent-to-add, clean (`12-vocab.log`).
- [x] 4.4 `./devtool typos --json`: at or under the dictionary's recorded
  count, none in this change's files (`13-typos.json`).
- [x] 4.5 No docs build owed: no file of the docs site changes (the
  proposal's zone); no server, no port (the brief).
- [x] 4.6 No `file:line` citation in the change's files (A4; guard G4);
  A18: the diff under `web/` empty (G3), nothing embedded.

## 5. The handoff

- [x] 5.1 The handoff report (the lane-worker skill's format, with the
  pair's duties this change adds to it): per item the exact lines landed
  with greps (`17-handoff-greps.log`); the pins' red and green logs; the
  mutants' log; the gates' tails; the COMPLETE files-touched list (the
  master's pathspec); what could not be applied byte for byte (nothing);
  then STOP — never commit — and PARK for the one GLM review (A13, A7).
