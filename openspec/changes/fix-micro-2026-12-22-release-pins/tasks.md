# Tasks: fix-micro-2026-12-22-release-pins

THE LAWS: private clone on branch `fix-micro-2026-12-22-release-pins` at
`4b6cd40d` (`main` at the dispatch); logs under
`~/.tmp-ci/release-pins-1222-micro-logs/`; never commit (the master lands
by pathspec); never an install through the symlinked `web/node_modules`
(the docs site's install is its own, private under `docs-site/`); `dev
lint` NOT run (no Go file may change); no design; zero `web/src`, zero Go,
zero migrations, zero config; one heavy gate at a time. `/usr/lib/go-1.27/bin`
first on the PATH in every shell; `TMPDIR=$HOME/.tmp-ci`. A13's form: this
spec-as-list and its implementation are one pass. THE FORM: the two archived
re-pins (`openspec/changes/archive/2026-12-2[19]-fix-micro-*-release-pins/`).

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill, the two archived
  re-pins (proposal, tasks, delta), the twelve pin files as they stand, the
  upgrade page's Job name and "from", `DEVELOPMENT.md`'s "Cutting a release"
  and its remote-half table's `tag-guard` row (the row already carries the
  step; the section does not), the lane-master skill whole, the release
  workflow's guard step and the chart's `appVersion` comment, the standing
  `docs` and `ci-release` letters, and the wider tree's alpha.4 mentions for
  the history classification (none outside the zones and the standing
  `docs` letter; `11-brief-greps-baseline.log`).
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).
- [x] 1.3 The pins, written once and run on the untouched tree FIRST
  (`release-pins.sh` under the lane's logs: P1a, P1b, P1c, P2a–P2e, P4, P5,
  P6, P7 — P3 is the docs build): RED at `4b6cd40d`, rc 1 — P1a the alpha.5
  grep answering nothing, P1b the alpha.4 grep answering nineteen lines,
  P2 neither section matching `appVersion` (no checklist section in the
  skill), P4 the Job's name on alpha-4 (`10-pins-baseline.log`); the brief's
  own two greps beside it (`11-brief-greps-baseline.log`: alpha.4 answers
  nineteen lines, alpha.5 nothing; `appVersion` in neither section).

## 2. The spec-as-list (A13: one lane; the deltas by the assembler)

- [x] 2.1 `build-deltas.py` under the lane's logs (the lanes' rooted form):
  the base letters cut from the root's own history at `4b6cd40d`, the
  `docs` letter carried whole with seven replacement spans, the
  `ci-release` requirement ADDED with one scenario; written
  (`30-build-deltas-write.log`), `--check --root` rc 0, zero lost words
  (`31-build-deltas-check.log`). One validator finding before any
  implementation: the strict validator reads a requirement's FIRST line
  alone for SHALL/MUST — the ADDED requirement's first sentence reworded to
  carry it; valid before the first edit (`32-validate-spec-before-impl.log`).
- [x] 2.2 `proposal.md` (the two items, the reading, the zone, the pins and
  the mutants, the deltas, "Silent on the brief").

## 3. The items (one lane, one zone map — the proposal's "The zone")

- [x] 3.1 Item 1, the twelve pin files: the tagged token `v0.1.0-alpha.5`,
  the token alone, by exact-text replacement — README 1, quick-start 1,
  install 1, Kubernetes 3, serverless 1, the CI page 1, the CLI page 1, the
  Jenkinsfile 1, the GitHub Actions workflow 2, the GitLab CI file 3, the
  compose file 1; the upgrade page 4 (the pull line's two, the run line,
  the Job image) + the Job's name (`testorama-migrate-v0-1-0-alpha-5`) +
  the illustrated "from" (`v0.1.0-alpha.3` → `v0.1.0-alpha.4`). Nineteen
  changed lines, twenty-two token moves; `git diff --numstat`: every pin
  file +N/−N with N its changed lines (P5b).
- [x] 3.2 Item 2, `DEVELOPMENT.md`'s "Cutting a release": one hunk of
  additions after its paragraph (+12) — the order (the chart, the cut, the
  push), the chart's step first; `.agents/skills/lane-master/SKILL.md`: one
  hunk of additions after its pipeline section (+13) — "## The release
  checklist". No existing line moves; the remote-half table, the lane laws,
  the justfile, the workflows, the scripts and the chart untouched (P5a).

## 4. The pins and the mutants (red, then green; the mutants in copies)

- [x] 4.1 `release-pins.sh` green on the edited tree: "pins: OK" — P1a
  exactly the nineteen lines (twenty mentions), P1b the one "from" line,
  P1c the counts, P2a/P2b both sections matching the three tokens, P2c/P2d
  the step before the cut, P2e the handbook's history whole and no v-tagged
  pin in either prose file, P4 the Job on alpha.5 in name and image, P5a
  exactly the fourteen tracked files, P5b the token law on every pin file,
  P5c additions only in one hunk each, P5d the change folder's four
  untracked, P6 the vocabulary, P7 no `file:line` citation
  (`40-pins-green.log`). Two findings on the way, one in the harness and one
  in the prose: P5b's second condition was written wrong (a substituted line
  is +1/−1 in numstat; the law is `+ = −`, and the token-normalised compare
  is the real check) — fixed in the script; the skill's first item wrapped
  "ahead of the" and "cut" across two lines, so the brief's phrase did not
  read on one line — the item re-wrapped (the handbook needed nothing).
- [x] 4.2 The mutants, each applied to a SCRATCH copy of the zone under the
  lane's logs `mut/` (never the tree) and read with `ROOT=<scratch>`
  (`mutants.sh`, `41-mutants.log`): M1 as fourteen (one per pin file + the
  pull line's two references), M2, M3, M4, M5, M6, M7 — "21 of 21 red at
  their pins, 0 FAIL" (M4 at P4 ONLY; M6 at P2c ONLY; M7 at P2d ONLY; M5 at
  every P1 and P4 — the kept line is compared whole, so the "from" left at
  alpha.3 reds P1a and P1c too, more than the proposal predicted, honestly).
  Three harness bugs fixed during the run (the verdict's membership test on
  a space-joined string; two mutant texts whose backticks bash ran as
  substitutions; the swap searching a whole file for numbered items) — the
  files untouched by all three. The scratch removed; the clone green again
  after the run (`42-pins-green-after-mutants.log`).

## 5. The gates

- [x] 5.1 P3 — the strict docs build (`./devtool docs build --quiet
  --json`), started in the background (the pid recorded, the streams
  closed): AFTER on the edited tree `"ok": true`, exit 0, 32 s
  (`50-docs-build-after.log`); the tree clean of tracked rewrites after it
  — the status before and after the build identical (`55-tree-after-docs-build-after.log`;
  the generators' outputs are gitignored: `/build/`, `/api/`,
  `/.generated/`, `/src/generated/`). BEFORE at `4b6cd40d`: built too
  (05:18, its output since rebuilt in place) and the tree clean after it,
  but its devtool log came out EMPTY under `--quiet` alone
  (`20-docs-build-before.log`, 0 bytes; the lock holder ran 11 minutes and
  the build output existed) — named; the base side of the pair rebuilt in a
  scratch worktree with `--json`: `"ok": true`, 97 s (`61-base-docs-build.log`).
- [x] 5.2 `openspec validate fix-micro-2026-12-22-release-pins --strict`:
  "valid", rc 0 (`51-validate.log`).
- [x] 5.3 The assembler's rooted check, at the end:
  `build-deltas.py --check --root <clone>` rc 0, "TOTAL lost words: 0"
  (`52-build-deltas-final.log`).
- [x] 5.4 The vocabulary gate `bash scripts/check-vocabulary.sh`: "vocab:
  OK — 3332 files walked" (`53-vocab.log`); its grep by hand over the
  UNTRACKED change folder and the touched files: no hit; "test run"/"test
  case" in none of the change's files (testrun/testcase).
- [x] 5.5 `./devtool typos`: "typos: OK — 2 at or under the dictionary's
  recorded count 2" (`54-typos.log`; both findings pre-existing in `web/`
  files this lane did not touch).
- [x] 5.6 No `file:line` citation in the change's files (P7) and the
  vocabulary (P6): green in `40-pins-green.log`; the L-word never.
- [x] 5.7 A18, the cheap-form pair of the upgrade page: before at
  `4b6cd40d` (a scratch worktree under the lane scratch, its docs built by
  the same devtool; removed after, the worktree list clean again) and
  after at the working tree, by ONE committed recipe (`just docs
  mobile-check --pages /self-hosting/upgrade/ --widths 1280 --shots <dir>
  --themes light --json <manifest>`), each side's log naming its commit and
  every shot's sha256 (`60-pair-after.log`, `62-pair-before.log`,
  `pair/PAIR-MANIFEST.txt`): cssHeight 3581 both sides, scrollWidth 1280,
  zero pans, zero errors — the layout identical, the shots differing in the
  version string alone (read in both viewport shots: `alpha.4` → `alpha.5`
  on the pull and run lines). `git diff --stat -- web/src` empty; no Go
  file touched (`57-a18.log`). The flagged recipe went through `just docs`
  direct (the devtool's docs delegate cannot carry `--pages`), named per
  the skill's exception; Playwright READ from the symlinked
  `web/node_modules`; the docs site's install its own private
  `docs-site/node_modules`, in the clone and in the scratch worktree alike.
- [x] 5.8 The composite action's ref resolves at the tag:
  `git ls-tree v0.1.0-alpha.5 .github/actions/upload` answers `action.yml`
  (blob `e50645f0`, the blob alpha.4 carried; the tag at `27ff2bfd`)
  (`56-action-ref.log`).

## 6. The handoff

- [x] 6.1 The handoff report (the lane-worker skill's format): what changed
  per file with the greps; the pins' red and green logs; the mutants' log;
  the COMPLETE files-touched list (the zone: fourteen tracked files + the
  change folder's four); the gates' results; the pair's manifest; what the
  brief was silent on and the decisions (the proposal's "Silent on the
  brief"); the diff's shape named (substitutions inside existing lines plus
  the two prose additions, no other line added or removed). Then STOP and
  PARK for the one GLM review (A13, A7). NEVER COMMIT — the master lands by
  strict pathspec.
