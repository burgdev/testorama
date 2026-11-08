# Capture git context in CI

Every `testo upload` captures the version-control context of the run —
**branch, tag and commit** — and rides it with the batch as
`environment.properties` properties: `git.branch`, `git.tag`,
`git.commit`. Those keys drive the analytics plane (milestone source
rules match on them, dashboards filter on them) with **zero dependency
on the git runtime**: no `git` binary is ever spawned, no go-git
library is linked. The CLI reads what is already there.

## Where the context comes from

The capture composes two sources, environment variables over `.git`
reads, per field:

1. **CI environment variables** (the primary source — the CI system
   already knows the ref it checked out):

   | System | Branch | Tag | Commit |
   | --- | --- | --- | --- |
   | GitHub Actions | `GITHUB_HEAD_REF` (PRs), else `GITHUB_REF_NAME` when `GITHUB_REF_TYPE=branch` | `GITHUB_REF_NAME` when `GITHUB_REF_TYPE=tag` | `GITHUB_SHA` |
   | GitLab CI | `CI_COMMIT_BRANCH`, else `CI_MERGE_REQUEST_SOURCE_BRANCH_NAME` (merge-request pipelines) | `CI_COMMIT_TAG` | `CI_COMMIT_SHA` |
   | Jenkins | `GIT_LOCAL_BRANCH`, else `GIT_BRANCH` | `TAG_NAME` | `GIT_COMMIT` |
   | Woodpecker | `CI_COMMIT_BRANCH` | `CI_COMMIT_TAG` | `CI_COMMIT_SHA` |
   | Buildkite | `BUILDKITE_BRANCH` | `BUILDKITE_TAG` | `BUILDKITE_COMMIT` |
   | CircleCI | `CIRCLE_BRANCH` | `CIRCLE_TAG` | `CIRCLE_SHA1` |
   | Bitbucket Pipelines | `BITBUCKET_BRANCH` | `BITBUCKET_TAG` | `BITBUCKET_COMMIT` |
   | Azure Pipelines | `BUILD_SOURCEBRANCHNAME` | `BUILD_SOURCEBRANCH` (`refs/tags/…` stripped) | `BUILD_SOURCEVERSION` |
   | Drone | `DRONE_BRANCH` | `DRONE_TAG` | `DRONE_COMMIT` |

   The first system whose marker matches supplies the fields it knows
   (a branch pipeline has no tag variable — the tag stays empty there
   unless the `.git` fallback resolves one).

2. **Direct `.git` reads** (the fallback — the local-run case: `testo`
   run from a checkout, no CI variables at all). Pure file access:

   - `.git/HEAD` — `ref: refs/heads/<branch>` gives the branch; a bare
     40/64-hex line is a detached HEAD and gives the commit
   - the commit sha from the loose ref file (`.git/refs/heads/…`) or
     `.git/packed-refs`
   - the tag from `.git/refs/tags/*` plus `packed-refs` — a tag counts
     only when it resolves to the run's commit (the `^{}` peel lines
     in `packed-refs` carry the annotated tag's underlying commit)
   - `.git` **file** indirection for linked worktrees (`gitdir:`),
     with `commondir` pointing refs back at the main repository

The repo is found by walking up from the working directory, then — for
`--results-dir` uploads — from the results directory (the results dir
often sits inside the checkout while `testo` runs from outside it).
Corrupt or missing `.git` state never fails the upload: the capture
just yields what it could read. Non-regular files (FIFOs, devices) in
the `.git` tree are rejected without being opened — opening a FIFO for
reading blocks until a writer appears, and a hostile tree must hang
nothing.

**URL sources are environment-only**: `testo upload
https://ci.example.test/…` imports a report from a *remote* location,
and the machine running `testo` is usually inside a completely
different repository — attaching its branch/tag/commit would lie about
the import. The CI environment variables still ride (they describe the
pipeline that *triggered* the import); the `.git` fallback never runs.
On the ref-less server lane (no `--testrun-ref`, the server fetches)
no properties ride at all — see below.

## What rides, and what wins

The captured pairs merge into the batch's `environment.properties`
(on every property-carrying lane: batch, tus, URL stream — the staged
batches get the merge too). The capture wins per key over
values your suite wrote into `environment.properties` itself — the CI
context is the authority — while unrelated keys pass through
untouched. Keys the capture does not know (a tag on a branch pipeline)
keep whatever the file said.

```console
$ TESTORAMA_API_URL=http://testorama:8080 TESTORAMA_PROJECT=acme \
    testo upload --testrun-ref ci-tests#42 --results-dir allure-results
testorama upload: project acme (from flag or env)
uploaded batch 01J…
testrun run_9f86… (ci-tests#42) finished/passed — …

$ testo upload -v …   # -v narrates the capture and its sources
testorama upload: git context: branch=main [github-actions], commit=9f86d081… [github-actions]
```

## Stamping the milestone and version

`--milestone` and `--version` stamp run properties directly — the
`milestone` / `version` keys riding the same `environment.properties`
as the git capture and the `[cli]` env-file entries:

```console
$ testo upload --testrun-ref ci-tests#42 --results-dir allure-results \
    --milestone v1.2 --version 1.2.3-rc.1
```

Both accept `{KEY}` templates that expand from the `[cli]` env file,
like `--testrun-ref` and `--title` (a missing key stays literal and
warns):

```console
$ testo upload --testrun-ref ci-tests#42 --milestone 'sprint-{SPRINT}' …
# props.env: SPRINT=42  →  property milestone=sprint-42
```

The environment variables `TESTORAMA_MILESTONE` and
`TESTORAMA_VERSION` set the same stamps without flags. Precedence per
key: **flag > `TESTORAMA_*` env var > `[cli]` env-file entry > the
value your suite wrote into `environment.properties`**.

These are plain properties — the server's [milestone source
rules](dashboards.md) decide how a `milestone` (or any other) property
key becomes milestone membership, and the typed dimension registry
types `version` (semver comparisons, `version.major > 1`). No extra
server call is made: the stamps ride the upload you were already
making. On the ref-less URL lane (no `--testrun-ref`, the server
fetches) there are no client-side batches to carry properties — the
flags warn and are ignored; pass `--testrun-ref` to stamp a remote
import.

## Opting out

`--no-git-props` skips the capture entirely — no `git.*` properties
are read or attached:

```console
testo upload --no-git-props --testrun-ref ci-tests#42 --results-dir allure-results
```

## Notes and boundaries

- Jenkins `GIT_BRANCH` may carry a remote prefix (`origin/main`); the
  value rides **as-is** — no silent rewriting of what the CI reported.
- GitLab **merge-request pipelines** export no `CI_COMMIT_BRANCH` —
  the capture falls back to `CI_MERGE_REQUEST_SOURCE_BRANCH_NAME` (the
  PR's source branch, not the target). Branch and tag pipelines are
  untouched: `CI_COMMIT_BRANCH` wins whenever it is set.
- A loose **annotated** tag (not yet packed) cannot be peeled without
  parsing git objects, which is out of scope for pure file access; such
  tags resolve once `git pack-refs` has written them (CI checkouts are
  usually packed or shallow-with-env-vars, where the environment source
  carries the ref anyway).
- The [milestones](dashboards.md) plane consumes `git.tag` /
  `git.branch` through configurable source rules — see the analytics
  documentation for how run properties become milestone membership.
