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
   | GitLab CI | `CI_COMMIT_BRANCH` | `CI_COMMIT_TAG` | `CI_COMMIT_SHA` |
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
just yields what it could read.

## What rides, and what wins

The captured pairs merge into the batch's `environment.properties`
(on every lane: batch, tus, URL stream). The capture wins per key over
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

## Opting out

`--no-git-props` skips the capture entirely — no `git.*` properties
are read or attached:

```console
$ testo upload --no-git-props --testrun-ref ci-tests#42 --results-dir allure-results
```

## Notes and boundaries

- Jenkins `GIT_BRANCH` may carry a remote prefix (`origin/main`); the
  value rides **as-is** — no silent rewriting of what the CI reported.
- A loose **annotated** tag (not yet packed) cannot be peeled without
  parsing git objects, which is out of scope for pure file access; such
  tags resolve once `git pack-refs` has written them (CI checkouts are
  usually packed or shallow-with-env-vars, where the environment source
  carries the ref anyway).
- The [milestones](dashboards.md) plane consumes `git.tag` /
  `git.branch` through configurable source rules — see the analytics
  documentation for how run properties become milestone membership.
