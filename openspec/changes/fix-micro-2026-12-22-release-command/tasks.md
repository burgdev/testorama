# Tasks: fix-micro-2026-12-22-release-command

THE LAWS: private clone on branch `fix-micro-2026-12-22-release-command` at
`b3bbdd17` (`main` at the dispatch); logs under
`~/.tmp-ci/release-command-micro-logs/`; never commit (the master lands by
pathspec); never an install through the symlinked `web/node_modules` (the
docs site's install is its own, private under `docs-site/`); `dev lint`
NOT run (no Go file may change); no design; zero `web/src`, zero Go, zero
migrations, zero config; one heavy gate at a time. `/usr/lib/go-1.27/bin`
and node 24 FIRST on the PATH in every shell (the system node is 18 and the
docs build refuses it); `TMPDIR=$HOME/.tmp-ci`. A13's form: this
spec-as-list and its implementation are one pass. THE FORM: the archived
release-pins micro (`openspec/changes/archive/2026-12-22-fix-micro-2026-12-22-release-pins/`).

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill, the archived
  release-pins micro (proposal, tasks, delta), the justfile's `release`
  dispatch and `_release-cut` whole, `DEVELOPMENT.md`'s "Cutting a release"
  and "`just release` — the local half" through its prerelease block, the
  standing `ci-release` letter's "Three-tier verify ladder", "Prerelease
  flow" and "Label-driven changelogs" requirements, the callers' grep
  (`20-callers.log`: twenty hits, ONE `run:`, `just _ci-release-tail`), and
  the anchor greps under the four roots (none).
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).
- [x] 1.3 The defect at runtime: the four old forms RUN on the untouched
  tree — each prints the two-line usage and exits 2, nothing else runs
  (`p0-old-forms-run.log`); the dry-run of an old form prints the static
  `cut)` line too (why P2 reads the interpolated `case` line).
- [x] 1.4 The pins, written once and run on the untouched tree FIRST
  (`release-command.sh` + `transcript-check.py` under the lane's logs: P1a–c,
  P2a–b, P3a–c, P4a–c, P5a–b, P6, P7, P8 — P3d is the docs build): RED at
  `b3bbdd17`, rc 10 — P1a/P1a' six handbook lines, P1c/P2a no delta, P3b the
  heading, P4a/P4c no change yet, P5a/P6 no folder, P7 no such heading
  (`10-pins-baseline.log`; `p1-baseline.log`: the brief's own grep, ten
  lines — six handbook, four letter). Green already at the baseline because
  they read what the change does not touch: P1b, P2b (fifteen dry-runs),
  P3a, P3c, P4b, P5b, P8. Three harness faults found and fixed BEFORE the
  first edit, the tree untouched by all three: `dry` called without its
  `cut` word (fifteen false reds); P8's grammar refusing the usage's
  bracketed `[--pre <channel>]`; P3b reading the "local half, below"
  pointer on one line where the handbook wraps it over two (read flattened).

## 2. The spec-as-list (A13: one lane; the delta by the assembler)

- [x] 2.1 `build-deltas.py` under the lane's logs (the lanes' rooted form):
  the base letter cut from the root's own history at `b3bbdd17`, the
  "Prerelease flow" and "Label-driven changelogs" requirements carried whole
  with two replacement spans each; written (`30-build-deltas-write.log`),
  `--check --root` rc 0, zero lost words, zero gained outside the spans,
  682 → 686 words (`31-build-deltas-check.log`).
- [x] 2.2 `proposal.md` (the two items and the callers' read, the zone, the
  pins and the mutants, the delta, "Silent on the brief").
- [x] 2.3 `openspec validate fix-micro-2026-12-22-release-command --strict`:
  "is valid", rc 0, before the first handbook edit
  (`32-validate-spec-before-impl.log`).

## 3. The items (one lane, one zone map — the proposal's "The zone")

- [x] 3.1 Item 1, `DEVELOPMENT.md`: seven substitutions by exact text — the
  heading and the six command lines (the transcript's, the two table rows',
  the three prerelease lines'); the comments' column kept (the `#` at column
  36 on all three prerelease lines); no line added or removed
  (`git diff --numstat`: +7/−7). One finding on the way: the first edit put
  the `#` one column right on two prerelease lines — re-spaced before the
  green run.
- [x] 3.2 Item 2, the delta: written by the assembler (task 2.1), untouched
  by hand; the standing letter untouched (`git diff -- openspec/specs`
  empty; P4b).
- [x] 3.3 Item 3, the callers: read and recorded in the handoff (the
  proposal's item 3): no defect.

## 4. The pins and the mutants (red, then green; the mutants in copies)

- [x] 4.1 `release-command.sh` green on the edited tree: "pins: OK" — every
  P1a–P8 (`40-pins-green.log`; the fifteen dry-runs logged in full inside
  it, P2b, and standalone in `p2-final.log`; the brief's own grep on the
  final tree in `p1-final.log`: the handbook, README and docs answer
  nothing, the standing letter its four delta'd lines, the delta nothing).
- [x] 4.2 The mutants, each applied to a SCRATCH copy of the zone under the
  lane's logs `mut/` (never the tree) and read with `ROOT=<scratch>`
  (`mutants.sh`, `41-mutants.log`): M1 → P1a; M1b → P1a, P2a; M2 → P1c,
  P2a; M3 → P3b, P7; M4 → P7; M5 → P8 — "6 of 6 mutants red at exactly
  their pins, 0 FAIL". The scratch removed; the clone green again after the
  run (`42-pins-green-after-mutants.log`); `git diff --numstat` +7/−7
  before and after the run.

## 5. The gates

- [x] 5.1 P3d — the strict docs build COLD: `docs-site/node_modules`,
  its `.cache` and `docs-site/.docusaurus` ABSENT in the clone (a private
  install the build itself makes; nothing to remove — logged), then
  `./devtool docs build --quiet --json` (started in the background, the pid
  recorded, the streams closed): `"ok": true`, `exit_code: 0`, 88 s
  (`50-docs-build-cold.log`); the cache dirs exist after it (cold before,
  warm after); the tree's tracked status identical before and after it
  (`55-tree-after-docs-build.log`).
- [x] 5.2 `openspec validate fix-micro-2026-12-22-release-command --strict`:
  "is valid", rc 0, at the end (`51-validate.log`).
- [x] 5.3 The assembler's rooted check, at the end:
  `build-deltas.py --check --root <clone>` rc 0, "TOTAL lost words: 0; TOTAL
  gained outside the spans: 0" (`52-build-deltas-final.log`).
- [x] 5.4 The vocabulary gate `bash scripts/check-vocabulary.sh`: "vocab:
  OK — 3332 files walked" (`53-vocab.log`); its grep by hand over the
  UNTRACKED change folder and the handbook's added lines: 0 and 0 hits; no
  space-separated spelling of testrun or testcase in any of the change's
  files (P5a).
- [x] 5.5 `./devtool typos`: "typos: OK — 2 at or under the dictionary's
  recorded count 2" (`54-typos.log`; the two findings pre-existing in files
  this lane did not touch, the count the archived micros record).
- [x] 5.6 No `file:line` citation in the change's files (P6) and the
  vocabulary (P5): green in `40-pins-green.log`; the L-word never.
- [x] 5.7 A18: `git diff --stat -- web/src` empty; no Go file touched;
  `DEVELOPMENT.md` is not a docs-site page and no page includes it
  (`57-a18.log`) — the code review alone is owed.

## 6. The handoff

- [x] 6.1 The handoff report (the lane-worker skill's format): what changed
  per file with the greps; the pins' red and green logs; the mutants' log;
  the COMPLETE files-touched list (the zone: one tracked file + the change
  folder's three); the gates' results; the callers' grep with its reading;
  what the brief was silent on and the decisions (the proposal's "Silent on
  the brief"); the two same-class neighbours with their one-token patches
  (reported, not edited). Then STOP and PARK for the one review (A13, A7).
  NEVER COMMIT — the master lands by strict pathspec.
