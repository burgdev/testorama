# Proposal: fix-release-publish-notes

A workflow fix in A13's class (ONE lane, ONE review; the first change after
the alpha.3 cut, `f8060141`). Spec-as-list; no design (a micro needs none).
Logs under `/home/tobias/.tmp-ci/release-notes-micro-logs/`.

## Why (the facts)

The alpha.3 release run (`50425307895`, Dec 19): every job green but
`goreleaser`, which failed in fourteen seconds — `git is in a dirty state … ?? release-notes.md`
(the job's log: the notes file the only file named). The job's notes step
wrote `release-notes.md` INTO the checkout, and `goreleaser release --clean`
validates the git state first. The lane that built the job (#42) proved it
with `--skip=publish --skip=validate`, which skips that check. The master
then published alpha.3 by hand and found the second slip: the release
carried an EMPTY body although `--release-notes <file>` was given.

**Why the body was empty — read in goreleaser 2.19.0's source at the tag**
(`internal/pipe/changelog/changelog.go`, `internal/pipe/release/body.go`):
the `--release-notes` file is read in ONE place, the changelog pipe's `Run`
— `notes, err := loadContent(ctx, ctx.ReleaseNotesFile, ctx.ReleaseNotesTmpl);
ctx.ReleaseNotes = notes; if ctx.ReleaseNotesFile != "" … { return nil }` —
and that pipe's `Skip` returns `ctx.Config.Changelog.Disable`. Our
`.goreleaser.yml` carries `changelog: disable: true` (the notes come from the
committed, folded `CHANGELOG.md`), so the pipe is skipped, `ctx.ReleaseNotes`
stays empty, and the release pipe's `describeBody` — a template over
`Header`, `ReleaseNotes`, `Footer` — writes an empty body. The stable path's
job carried the same latent defect; neither shape had run live before.

A third fact, pre-existing and out of this zone: at `f8060141` `go mod tidy`
(goreleaser's `before` hook) rewrites `go.mod`/`go.sum` (a stale
`modules/minio` require; `testcontainers-go` direct). It never reached the
dirty check because the validation runs BEFORE the hooks (the CI log names
the notes file alone); a micro item.

## The list

1. **The notes live outside the checkout.** `release.yml`'s notes step
   writes `$RUNNER_TEMP/release-notes.md` and the publish reads it from
   there (`--release-notes "$RUNNER_TEMP/release-notes.md"`). Every step of
   the publish job audited for writes into the checkout: `checkout`,
   `setup-go`, `Install goreleaser` (`/usr/local/bin`), the notes step (now
   the runner's temp), `before-publish` and `after-publish` (their work dir
   is `mktemp -d "$TMPDIR/verify-release.XXXXXX"`, the runner's temp), the
   summary (`echo`). `changelog-prerelease.py extract` reads only (its
   `fold` mode writes; `extract` prints).
   - **P1** static: the notes step's and the publish step's commands name
     `$RUNNER_TEMP/release-notes.md`; no step writes `release-notes.md` into
     the checkout; the same path in both (a mismatch reds). M1 (the file
     into the checkout again) and M4 (the paths mismatched) red.
   - **P2** the proof, on a clean clone at a LOCAL tag (never pushed,
     deleted after): `goreleaser release --clean --skip=publish
     --release-notes <outside the tree>` WITHOUT `--skip=validate`, capped
     (`--parallelism 2`, `GOFLAGS=-p=4 GOMAXPROCS=4`, under
     `scripts/compile-slot.sh`, `TMPDIR=$HOME/.tmp-ci`) — rc 0, the tree
     clean before and after. M1 reds it within seconds with the
     dirty-state error. **The real validation is part of the proof from
     now on.**
2. **The body is the notes, by two means.** (a) `.goreleaser.yml` drops
   `changelog: disable: true`: the changelog pipe is the flag's loader; with
   a notes file it loads it and generates nothing (the pipe returns before
   any git log; the workflow always passes the flag). (b) After the
   publish, `gh release edit "<tag>" --notes-file "$RUNNER_TEMP/release-notes.md"`
   (the master's own remedy, idempotent) with the job's token, so the next
   cut cannot publish an empty body whatever goreleaser's internals;
   `after-publish`'s header check then reads it by itself.
   - **P3** the mechanism: on the clean clone, `goreleaser release
     --skip=build,archive,checksum,publish --release-notes <file> --debug`
     under the cured config logs the changelog pipe loading the file
     (`loading file`), and under the old config (a scratch copy of the
     config) the pipe is skipped and the line is absent. M2
     (`changelog.disable: true` back) reds the static pin and removes the
     line.
   - **P4** the static pin: `TestGoreleaserReleaseKeys` reads
     `changelog.disable` absent or false; `TestReleaseWorkflowPublishJob`
     reads the steps notes → `before-publish` → publish → the edit →
     `after-publish`, the edit carrying `GH_TOKEN`. M3 (the edit step
     dropped) reds.
   - **P5** the harness: a new leg "an empty body" — `after-publish` exits
     1 naming it (the master's line: `the release notes of v0.1.0-alpha.3
     open with ''`). Already red by construction; pinned.
3. **DEVELOPMENT.md**: the job-table row names the steps in order and the
   notes' location.

## What does NOT change

The draft law (`before-publish`), the asset checks, `mode: replace` and
`replace_existing_artifacts`, `prerelease: auto`, the images, the docs'
recipes. `go.mod` (pre-existing drift, flagged).

## The gates

`openspec validate fix-release-publish-notes --strict`; the delta under
`ci-release` (MODIFIED, two declared spans, 0 lost: the rooted assembler);
`actionlint` (the pinned step's command) and zizmor over `release.yml`;
the vocabulary gate over these files; `./devtool typos`; the focused cells
(`release_workflow_test.go`, `verify_release_test.go`) through
`./devtool test`; `dev lint` once at the end.
