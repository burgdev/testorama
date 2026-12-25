# Proposal: fix-ci-split-release-tail

<change type="fix_micro" scope=".github/workflows, justfile, openspec/specs/ci-release, docs">A
CI-config micro (A13's form: one lane writes the spec and implements
it, one fresh-context review rules on both). Three things in `ci.yaml`:
a newer push cancels the run it supersedes, on `main` too; the one
serial tier-3 tail becomes `journeys` (four shards) and `e2e-dogfood`;
and the `ci` gate requires `web-security`, which it does not today.
Zero `web/src`, zero `web/tests`, zero Go, zero migrations, no pixel
moves, no UI review owed (A18: an empty diff under `web/src`).</change>

## Why

THE OWNER's RULINGS of 2026-12-24, carried as spec content (hard rule
5): "improve speed as much as possible", and that a landing may push
over a running battery. The process review of the same day (Opus,
`_work/briefs/process-review-opus-1224.md`, item 5) measured it:

- The battery takes about 44 minutes and one serial job sets the
  length: the tier-3 tail (`release-e2e`), about 26 minutes of it the
  journeys on one worker, 6.5 the web gates and 1.5 the docs build.
  Everything else is done in about 20 minutes.
- The web gates and the docs build run a second time in that tail: the
  `web` job runs the same `_web-test` and `ci-checks` the same
  `_docs-build`, on the same commit.
- The board believed a newer push cancels the older battery. `ci.yaml`
  did the opposite on `main`: pushes queued, and one release commit
  waited 43 minutes for its first job.
- `web-security` is not in the `ci` job's `needs`: a red browser
  security suite leaves `ci` green. A defect, cured here.

## What Changes

1. `ci.yaml`'s `concurrency.cancel-in-progress` is `true`. The demo and
   a release cut read the EXACT commit's green run; after three
   landings without a completed green battery on `main`, the next push
   waits for one (the cure of a red battery excepted). `release.yml` is untouched and never cancels.
2. `release-e2e` is replaced by two parallel push-only jobs:
   `journeys`, a matrix of four running `just journey --shard=N/4`, and
   `e2e-dogfood` (the e2e suite, the dogfood loop, the viewer-cookie
   cells).
3. The `ci` job `needs` `web-security`, `journeys` and `e2e-dogfood`,
   and its script reads all three.
4. `just journey` passes its arguments to playwright, after its own
   file filter. `just _ci-release-tail` keeps its full sequence.

## Impact

- `.github/workflows/ci.yaml`; one comment line in
  `.github/workflows/docs.yml`; `justfile` (the `journey` recipe's
  arguments, two stale comments); `DEVELOPMENT.md`;
  `docs-site/docs/developers/test-strategy.md`.
- `ci-release`: "Three-tier verify ladder" MODIFIED.
- Runner minutes go up: five set-ups where there was one (four
  `journeys`, `e2e-dogfood`, against one tail), offset by the web gates
  and the docs build no longer running twice and by superseded `main`
  runs no longer running to their end.
- A superseded commit on `main` shows no green run of its own.
