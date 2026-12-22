# Tasks: fix-micro-2026-12-22-release-comments

THE LAWS: private clone on branch `fix-micro-2026-12-22-release-comments`
at `9787ea4d` (`main` at the dispatch); logs under
`~/.tmp-ci/release-comments-micro-logs/`; never commit (the master lands
by pathspec); never an install through the symlinked `web/node_modules`;
`dev lint` NOT run (no Go file changes — the archived micros' rule; the
result would be `main`'s); no design; zero `web/src`, zero Go, zero
migrations, zero recipes, zero directives, keys, patterns, tags or values.
`/usr/lib/go-1.27/bin` and node 24 FIRST on the PATH in every shell;
`TMPDIR=$HOME/.tmp-ci`. A13's form: this spec-as-list and its
implementation are one pass. THE FORM: the archived release-command micro
(`openspec/changes/archive/2026-12-22-fix-micro-2026-12-22-release-command/`).

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill, the review
  record (its Q1 and N2), the archived release-command micro (proposal,
  tasks, delta), the justfile's `release` dispatch and `_release-cut`
  whole (the only runner of the five configs — its two `git-cliff
  --config` calls; it tags and never pushes — its own comment and its last
  echo), the six files whole, the standing `ci-release` letter's
  "Label-driven changelogs" and "Tag-triggered release automation"
  requirements.
- [x] 1.2 The brief's P1 at the baseline, RED: the backticked bare form
  answers SIXTEEN lines under `.cliff/` and `release.yml`
  (`01-P1-baseline.txt`); the tag-guard's line makes SEVENTEEN without
  backticks; the whole tree less the archive answers twenty-nine — the
  other THIRTEEN read as the BATTERY and stay (N2): `ci.yaml`'s "Local
  single-box `just check` (_ci) and `just release` (_ci-release) stay
  unchanged", the handbook's ladder table ("Local single-box `just check`
  and `just release` stay unchanged"), the docs site's test-strategy
  table ("Tier 3, `just release`"), the justfile's five comments (the
  Tier-3 battery, three of them; "the bare `just release` is the Tier-3
  verify battery now"; "`just release` (_ci-release) stay unchanged"),
  `scripts/server-slow-it.txt` ("Tier 3 (`just release`) runs ALL of
  them"), one ledger line ("`just release` (the merge-to-main gate)"), the
  standing letter's three lines (`(Tier 3)`, `(_ci-release)`, "it runs
  Tier 3 (`just release`)") (`02-bare-form-whole-tree-baseline.txt`).
- [x] 1.3 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).
- [x] 1.4 The pins, written once and run on the untouched tree FIRST
  (`release-comments.sh` under the lane's logs; the two comparators
  `yamleq`/`tomleq` compiled once from sources kept OUTSIDE the tree, in
  the clone's module context): RED at `9787ea4d` — P1a sixteen, P1b
  seventeen, P1c zero of seventeen, P5a no change yet, P5c no header hunk
  (`10-pins-baseline.log`, rc 5). Green already at the baseline because
  they read what the change must KEEP: P1d, P2a, P2b, P3a, P3b, P5b, P5d,
  P8. HONESTLY, the harness moved: four faults fixed BEFORE the first edit
  (a bash 5.2 parse quirk in a nested substitution; P7's double count;
  P5c's order-blind header normalization; P5c then tightened to "the header
  hunk seen exactly once" — `10-pins-baseline-first-run.log` is the run
  before the last two), and two adjustments AFTER the first green run,
  each a fault of the PIN, never of the tree: P5a's expected list was in
  the wrong sort order; P5d's threshold moved from 80 to 81 columns once
  the five "bumps from" lines measured 77 + 4 (the proposal's "Silent on
  the brief", item 8). The final harness re-run on `main`'s copies of the
  six files reproduces the baseline: P1a, P1b, P1c, P5c red
  (`10b-pins-baseline-final-harness.log`).
- [x] 1.5 P4 at the baseline, green: `./devtool test 'Cliff|ReleaseWorkflow|
  HelmChartReleaseGuard|GoreleaserReleaseKeys' ./cmd/devtool` → `ok …
  1.054s` (`30-p4-baseline.log`); `just _sec-actions` (zizmor over
  `.github/`) → "No findings to report. Good job! (65 ignored)"
  (`31-p4b-zizmor-baseline.log`).

## 2. The spec-as-list (A13: one lane; the delta by the assembler)

- [x] 2.1 `build-deltas.py` under the lane's logs (the lanes' rooted
  form): the base letter cut from the root's own history at `9787ea4d`;
  "Label-driven changelogs" and "Tag-triggered release automation"
  carried whole (each a prefix), one scenario appended to each (each the
  whole suffix); written, 1269 → 1510 words (`20-build-deltas-write.log`);
  `--check --root` rc 0, zero lost words, zero gained outside the
  scenarios, the scenario counts 4 → 5 and 10 → 11
  (`21-build-deltas-check-first.log`).
- [x] 2.2 `proposal.md` (the item, what stays, the zone, the pins and the
  mutants, the delta, "Silent on the brief" — eight decisions).
- [x] 2.3 `openspec validate fix-micro-2026-12-22-release-comments
  --strict`: "is valid", rc 0, BEFORE the first edit to the six files —
  the six files' diff empty in the same log
  (`22-validate-before-impl.log`).

## 3. The item (comments alone)

- [x] 3.1 The five configs: fourteen substitutions by exact text — the
  word `cut` after `just release` in each (two in `cliff.toml`, three in
  each domain config); no line added or removed (each file's line count
  equals `main`'s); the adverb's five lines untouched (P1d)
  (`03-diff-whole.log`).
- [x] 3.2 `release.yml`: the header's two lines re-worded to the brief's
  sense ("triggered by the push of a tag `just release cut` made") and
  re-wrapped; the tag-guard's comment and the release-notes comment gain
  the word `cut`; no line added or removed; `git diff --numstat` over the
  six files +18/−18 (eighteen physical lines: seventeen corrections, the
  header's second line carrying the wrap) (`03-diff-whole.log`).

## 4. The pins and the mutants (red, then green; the mutants in copies)

- [x] 4.1 `release-comments.sh` green on the edited tree: every P1a–P8,
  "pins: 0 red" (`40-pins-green.log`); the brief's own `git grep` on the
  final tree answers NOTHING under the two surfaces (`41-P1-final.txt`),
  and the whole tree less the archive and this change answers thirteen —
  the battery's lines, all (`60-bare-form-whole-tree-final.txt`).
- [x] 4.2 The mutants, each applied to a SCRATCH copy of the EDITED
  tree's six files under the lane's logs `mut/` (never the tree) and read
  with `ROOT=<scratch>` (`mutants.sh`, `42-mutants.log`): M1 → P1a, P1b,
  P1c; M1b → P1a, P1b, P1c; M1c → P1b, P1c (P1a GREEN: the brief's grep is
  blind to the unbackticked line); M2 → P2a, P2b (and P5b, P5c); M2b →
  P3a, P3b (and P5b, P5c); M3 → P1a, P1b, P1c, P5c; M4 (a Tera comment
  INSIDE a config's body template: data to TOML) → P3a, P3b (and P5b,
  P5c, P5d — that line is 86 columns on `main`) — "7 of 7 mutants red at
  exactly their pins, 0 wrong". Two earlier runs kept: M4's runner
  expectation was incomplete twice (the pin right, the expectation wrong:
  `42a-mutants-first-run.log`, `42b-mutants-second-run.log`). The clone's
  six files sha256-identical before and after each run; green again after
  (`43-pins-green-after-mutants.log`).

## 5. The gates

- [x] 5.1 `openspec validate fix-micro-2026-12-22-release-comments
  --strict`: "is valid", rc 0, at the end (`50-validate.log`).
- [x] 5.2 The assembler's rooted check, at the end:
  `build-deltas.py --check --root <clone>` rc 0, "TOTAL lost words: 0;
  TOTAL gained outside the scenarios: 0" (`51-build-deltas-final.log`).
- [x] 5.3 The vocabulary gate `bash scripts/check-vocabulary.sh`: "vocab:
  OK — 3332 files walked" (`52-vocab.log`); its grep by hand over the
  UNTRACKED change folder and the six files' added lines: 0, 0 and 0 (the
  L-word; the L-word; a space-separated spelling of testrun or testcase)
  (P7).
- [x] 5.4 `./devtool typos`: `"ok": true`, "typos: 2 findings over 5111
  files … 2 at or under the dictionary's recorded count 2" (the two
  pre-existing in untouched `web/` files; the three files more than the
  archived micro's 5108 are this change's) (`53-typos.log`).
- [x] 5.5 P4 after the change: the devtool's focused run — six tests PASS
  by name (`TestCliffTemplatesRenderPullRequestsOnly`,
  `TestCliffParserBlocksAreIdentical`, `TestHelmChartReleaseGuard`,
  `TestGoreleaserReleaseKeys`, `TestReleaseWorkflowPublishJob`,
  `TestReleaseWorkflowDockerJobBuildsTheClientImage`) (`54-p4-after.log`);
  `_sec-actions` → "No findings to report" (`55-p4b-zizmor-after.log`);
  actionlint (an extra witness, no recipe runs it) clean on both versions.
- [x] 5.6 No `file:line` citation in the change's files (P6) and the
  vocabulary (P7): green in `40-pins-green.log` and in the final run
  (the highest-numbered `*-pins-final.log` in the logs dir — every gate
  once more at the tip, after the last edit; the run numbered 61 caught
  this file itself naming the forbidden spelling of testrun in its
  evidence line: one line re-worded, the six files untouched by it); the
  L-word never.
- [x] 5.7 A18: `git diff --stat -- web/ docs-site/` empty; no Go file
  touched; nothing under `docs-site/`, `web/src` or `web/tests` names the
  six files (`56-a18.log`) — the code review alone is owed.

## 6. The handoff

- [x] 6.1 The handoff report (the lane-worker skill's format): what
  changed per file, each line's before and after; the pins' red and green
  logs; the mutants' log; the COMPLETE files-touched list (the zone: six
  tracked files + the change folder's three); the gates' results; the
  battery's thirteen lines with their reading; what the brief was silent
  on and the decisions (the proposal's "Silent on the brief"). Then STOP
  and PARK for the one review (A13, A7). NEVER COMMIT — the master lands
  by strict pathspec.
