# cli-git-capture Specification

## Purpose
TBD - created by archiving change add-analytics-foundations. Update Purpose after archive.
## Requirements

### Requirement: CI environment detection primary, zero spawns
The upload CLI SHALL capture git context from CI environment variables
first — GitHub (GITHUB_REF_NAME/GITHUB_REF_TYPE/GITHUB_SHA, with
GITHUB_HEAD_REF fallback on PR refs), GitLab (CI_COMMIT_BRANCH/
CI_COMMIT_TAG/CI_COMMIT_SHA, with CI_MERGE_REQUEST_SOURCE_BRANCH_NAME
fallback), Jenkins (GIT_BRANCH/TAG_NAME/GIT_COMMIT) — writing
`git.branch`, `git.tag` and `git.commit` as source=ci properties without
ever spawning a process. An env value disagreeing with the .git files
SHALL resolve env-first with the CI system treated as authoritative for
its own ref.

#### Scenario: GitHub Actions needs no git binary
- **WHEN** testo upload runs with GITHUB_REF_TYPE=tag and
  GITHUB_REF_NAME=v1.2.3 on a runner without git installed
- **THEN** the run carries git.tag=v1.2.3, git.branch from the fallback
  resolution, and git.commit from GITHUB_SHA — zero subprocesses spawned


### Requirement: Direct .git file reads fallback, no git runtime
When CI env vars are absent and a .git directory exists, the CLI SHALL
read it as pure file access — `.git/HEAD` for the branch (or the
detached sha), `.git/refs/tags/` plus a `.git/packed-refs` walk
(CRLF/NUL/truncated-tolerant, orphan `^` entries handled) to resolve
whether HEAD's sha carries a tag — with NO subprocess to the git binary
and no go-git dependency. Branch AND tag AND commit are all captured.
`--no-git-props` SHALL opt out entirely; URL-source uploads SHALL capture
env-only (no .git of the local checkout leaking into a remote import).

#### Scenario: The local checkout case
- **WHEN** testo runs from a plain checkout with .git/HEAD at
  `ref: refs/heads/release/1.2` and no CI env
- **THEN** git.branch=release/1.2 resolves by reading files alone, and a
  tag pointing at HEAD's sha resolves through refs/tags/ or packed-refs


### Requirement: --milestone/--version flags with templates
The CLI SHALL accept `--milestone`/`--version` flags and
TESTORAMA_MILESTONE/TESTORAMA_VERSION env vars (both expanding `{KEY}`
templates from the [cli] env_file), stamping `milestone=`/`version=`
properties that ride environment.props like env-file entries with
precedence flag > env var > env-file per key; the server consumes them
through the section-1 source rules (key `milestone`).

#### Scenario: The template expands from the env file
- **WHEN** TESTORAMA_MILESTONE is unset and the [cli] env_file defines
  `REL=1.4` with `--milestone {REL}` passed
- **THEN** the run carries property milestone=1.4 with source=ci
