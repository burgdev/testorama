# cli Specification (delta)

## MODIFIED Requirements

### Requirement: CI environment detection primary, zero spawns
The upload CLI SHALL capture git context from CI environment variables
first — GitHub (GITHUB_REF_NAME/GITHUB_REF_TYPE/GITHUB_SHA, with
GITHUB_HEAD_REF fallback on PR refs), GitLab (CI_COMMIT_BRANCH/
CI_COMMIT_TAG/CI_COMMIT_SHA, with CI_MERGE_REQUEST_SOURCE_BRANCH_NAME
fallback), Jenkins (GIT_BRANCH/TAG_NAME/GIT_COMMIT) — writing
`git.branch`, `git.tag` and `git.commit` as source=ci properties without
ever spawning a process. An env value disagreeing with the .git files
SHALL resolve env-first with the CI system treated as authoritative for
its own ref. The capture SHALL also write `git.merge_request` where the CI system
names one: `CI_MERGE_REQUEST_IID` on GitLab, and on GitHub Actions a
`GITHUB_REF` of the form `refs/pull/<number>/merge`; the value is the
digits alone, and a pipeline without one writes no such property.
`--no-git-props` opts out of it as of the other three, and URL-source
uploads capture it from the environment only.

#### Scenario: GitHub Actions needs no git binary
- **WHEN** testo upload runs with GITHUB_REF_TYPE=tag and
  GITHUB_REF_NAME=v1.2.3 on a runner without git installed
- **THEN** the run carries git.tag=v1.2.3, git.branch from the fallback
  resolution, and git.commit from GITHUB_SHA — zero subprocesses spawned

#### Scenario: The merge-request id rides the upload
- **WHEN** `testo upload` runs with `GITLAB_CI=1` and `CI_MERGE_REQUEST_IID=123`, or with `GITHUB_ACTIONS=true` and `GITHUB_REF=refs/pull/456/merge`
- **THEN** the run carries `git.merge_request=123` (or `456`) beside `git.branch` and `git.commit`; a branch pipeline with no such variable carries no `git.merge_request` property, and a value that is not digits alone writes none
