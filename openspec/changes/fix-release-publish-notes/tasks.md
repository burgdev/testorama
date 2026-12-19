# Tasks: fix-release-publish-notes

THE LAWS: the private clone `/home/tobias/.tmp-ci/release-notes-micro`
(branch `fix-release-publish-notes` at `f8060141`); the worktree READ-ONLY
(`git --no-optional-locks`); logs under `~/.tmp-ci/release-notes-micro-logs/`;
`TMPDIR=$HOME/.tmp-ci`; every Go test through `./devtool test '<Focus>'
'<pkg>'`; every goreleaser run capped (`--parallelism 2`,
`GOFLAGS=-p=4 GOMAXPROCS=4`) under `scripts/compile-slot.sh`; the LOCAL tag
never pushed and deleted after; nothing published, pushed or tagged on
GitHub; `dev lint` ONCE at the end. A4: the specs state what a test pins and
which mutants red.

## 1. The notes outside the checkout

- [x] 1.1 `.github/workflows/release.yml`: the notes step writes
  `$RUNNER_TEMP/release-notes.md`; the publish reads it from there; the
  comment says why (the validation runs first; a dirty tree refuses).
  Done; actionlint v1.7.12 with the integrations off rc 0 over every
  workflow (`/home/tobias/.tmp-ci/release-notes-micro-logs/50-actionlint.log`); zizmor no findings (`/home/tobias/.tmp-ci/release-notes-micro-logs/51-zizmor.log`).
- [x] 1.2 The audit of every step of the publish job for writes into the
  checkout (proposal, item 1) — stated, confirmed by reading the job.
- [x] 1.3 P1 and M4: the static pin — both steps name
  `$RUNNER_TEMP/release-notes.md`; no step writes `release-notes.md` into the
  checkout. M4 (the paths mismatched) red; M1 (the old form) reds the pin
  and the proof.
  Done (`/home/tobias/.tmp-ci/release-notes-micro-logs/21-mutants-static.log`: M1 "does not write
  $RUNNER_TEMP/release-notes.md outside the checkout", M4 "does not read
  $RUNNER_TEMP/release-notes.md"); M1 again on the proof clone at 3.2.

## 2. The body is the notes

- [x] 2.1 `.goreleaser.yml`: `changelog: disable: true` removed, the comment
  cites the loader (the changelog pipe) and the alpha.3 empty body.
- [x] 2.2 `release.yml`: after the publish, `gh release edit "<tag>"
  --notes-file "$RUNNER_TEMP/release-notes.md"` with `GH_TOKEN` (the
  master's remedy, idempotent), before `after-publish`.
  Done (`gh release edit "$GITHUB_REF_NAME" --repo "$GITHUB_REPOSITORY"
  --notes-file "$RUNNER_TEMP/release-notes.md"`, `GH_TOKEN` on the step).
- [x] 2.3 P3: the mechanism's proof — `goreleaser release
  --skip=build,archive,checksum,publish --release-notes <file> --debug`
  under the OLD config (a scratch copy, before the edit) and the cured one:
  the `loading file` line absent, then present (`30-mechanism-*.log`).
  Measured on a THROWAWAY clone of the branch
  (`~/.tmp-ci/release-notes-proof`: scratch commits never pushed, the tag
  local, the clone deleted after) — the lane's own tree can never pass the
  validation uncommitted: its first attempt refused on `??
  openspec/changes/fix-release-publish-notes/`, the check doing its job.
  OLD config (`/home/tobias/.tmp-ci/release-notes-micro-logs/30-mechanism-old-config.log`): `skipped generating
  changelog`, no `loading file`, rc 0. CURED config (the proof run,
  `/home/tobias/.tmp-ci/release-notes-micro-logs/40-proof-clean.log`): `generating changelog`, then `loading file
  "…/release-notes.md"`, rc 0.
- [x] 2.4 P4: `TestGoreleaserReleaseKeys` reads `changelog.disable` absent
  or false; `TestReleaseWorkflowPublishJob` reads the five steps in order,
  the edit carrying `GH_TOKEN`. M2 and M3 red.
  Done (`/home/tobias/.tmp-ci/release-notes-micro-logs/21-mutants-static.log`: M2 "changelog.disable is true: the
  pipe that loads --release-notes would be skipped and the body empty",
  M3 "steps are not notes < before-publish < publish < edit <
  after-publish").
- [x] 2.5 P5: the harness leg "an empty body" — `after-publish` exits 1
  naming it.
  Done (`/home/tobias/.tmp-ci/release-notes-micro-logs/20-cells.log`: 23 legs green, the new one "an empty body
  (the alpha.3 release as goreleaser published it)" red by the pin's
  expectation — `open with ''`).

## 3. The proof (the brief's item 3)

- [x] 3.1 On a clean clone at a LOCAL tag `v0.1.0-alpha.4` (never pushed;
  deleted after), the notes written outside the tree:
  `goreleaser release --clean --skip=publish --release-notes <file>` WITHOUT
  `--skip=validate`, capped, under the slot — rc 0; the tree clean before
  and after (`40-proof-clean.log`).
  Done (`/home/tobias/.tmp-ci/release-notes-micro-logs/40-proof-clean.log`): `getting and validating git state …
  dirty=false`, rc 0 in 22s (a warm build cache; the same command on a
  cold one took 6m12s on Dec 18), the tree after the run carrying only
  the `before` hook's `go mod tidy` edits to go.mod/go.sum (main's
  pre-existing drift, AFTER the validation; flagged in the proposal) and
  no `release-notes.md`. The validation is part of the proof from now on.
- [x] 3.2 The mutant M1: the same with the notes file written INTO the
  checkout — rc 1 with the dirty-state error, within seconds
  (`41-proof-mutant-dirty.log`).
  Done (`/home/tobias/.tmp-ci/release-notes-micro-logs/41-proof-mutant-dirty.log`): rc 1 in 0s, `git is in a
  dirty state … ?? release-notes.md` — the alpha.3 error, reproduced.

## 4. The maintainer's page

- [x] 4.1 DEVELOPMENT.md: the job-table row names the five steps and the
  notes' location.

## 5. The gates

- [x] 5.1 `openspec validate fix-release-publish-notes --strict`.
- [x] 5.2 The rooted assembler `--check --root` rc 0, 0 lost words.
- [x] 5.3 actionlint (the pinned step's command: `-shellcheck='' -pyflakes=''`)
  over every workflow; zizmor over `release.yml`.
- [x] 5.4 The focused cells: `TestReleaseWorkflow*|TestGoreleaserReleaseKeys|TestVerifyRelease*`
  through `./devtool test`; the mutants M1 to M4 each red, logged, reverted
  byte for byte.
  Done (`/home/tobias/.tmp-ci/release-notes-micro-logs/21-mutants-static.log`: M1 to M4; `/home/tobias/.tmp-ci/release-notes-micro-logs/41-proof-mutant-dirty.log`:
  M1 on the proof clone; `/home/tobias/.tmp-ci/release-notes-micro-logs/20-cells.log`: the 23 legs).
- [x] 5.5 The vocabulary gate over these files; `./devtool typos`; gofmt.
- [x] 5.6 `dev lint` once, at the end (green on the single run: `/home/tobias/.tmp-ci/release-notes-micro-logs/56-lint.log`, 1m11s).
