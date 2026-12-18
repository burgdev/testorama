# CI

Recipes for pushing results from a CI job. Each one fetches the bash
uploader, `scripts/testo.sh`, from the Testorama repository **by a pinned
tag** and uploads the finished results directory in one batch after the
suite — the upload runs whether the suite passed or failed, and the job's
verdict stays the suite's own exit code. Every recipe ends in the same
idempotent upload pipeline ([Send results](index.md)): re-running a job
is always safe, and a retry converges on the same test run.

## What a job needs

Three things, once per project:

1. **The uploader.** `scripts/testo.sh` needs bash, zip and curl or wget
   — the stock toolset of most runners — and nothing installed. Fetch it
   from the Testorama repository by a pinned tag (today `v0.1.0-alpha.2`)
   at `raw.githubusercontent.com/burgdev/testorama/<tag>/scripts/testo.sh`,
   or use the composite action pinned to that tag (GitHub Actions, below).
   Why a tag: a prerelease is never `releases/latest` (that redirect resolves to the latest full release only), so the recipe pins a tag.
2. **The server URL**, for example `https://testorama.example.com`.
3. **An API key with the upload permission.** Mint one per project
   with the `results:write` scope:
   [Set up for your team](../self-hosting/set-up-for-your-team.md#3-mint-a-key-for-ci).
   Store it as a secret in your CI system; every recipe reads it from
   `TESTORAMA_API_KEY`.

| Way to send | Tool | When to use it |
| --- | --- | --- |
| `testo run -- <command>` | `testo-client` or `testorama` | Live uploads while the suite runs; the test run carries the exit code ([CLI](cli.md)) |
| `scripts/testo.sh` | bash + zip + curl/wget | Nothing to install: every recipe on this page. One batch after the suite, pass or fail. |
| `testo upload` | either binary | Results already on disk or behind a URL ([Import from a URL](import.md), [CLI](cli.md)) |

The CLI page spells the binary commands with the `testo` alias; the
recipes on this page need none of that.

## GitHub Actions

The composite action from the Testorama repo wraps `scripts/testo.sh`
from the tag it is pinned to; `if: always()` keeps the upload when the
suite fails:

```yaml
--8<-- "examples/ci/github-actions.yml:upload"
```

## GitLab CI

`after_script` runs after the suite, pass or fail, so a failing suite
still uploads:

```yaml
--8<-- "examples/ci/gitlab-ci.yml:upload"
```

## Jenkins

The `post` block runs after the suite, pass or fail:

```groovy
--8<-- "examples/ci/Jenkinsfile:upload"
```

## The test run ref

A ref names the run as (job, build): `ci-tests#42`. It decides which
test run an upload belongs to, so use the CI system's job name plus
build number or pipeline id; `#` and friends are fine (the clients
URL-encode). Re-running the same step converges on the same test run;
a different build number starts a fresh one. Without `-R` or
`TESTORAMA_TESTRUN_REF` the ref defaults to `run-<timestamp>`, which
is right for local runs and wrong for CI.

## Git context on every upload

`testo upload` records the version-control context as run properties:
`git.branch`, `git.tag`, `git.commit`. No
git binary is needed: the capture reads CI environment variables
(GitHub Actions, GitLab CI, Jenkins, Woodpecker, Buildkite,
CircleCI, Bitbucket, Azure, Drone are recognized) and falls back to
reading `.git` directly (local runs from a checkout). Captured values
win over the same keys in `environment.properties`; unrelated keys
pass through. `--no-git-props` skips the capture entirely.

`--milestone` / `--version` (or `TESTORAMA_MILESTONE` /
`TESTORAMA_VERSION`) on `testo upload` set the `milestone` / `version`
properties the same way, and accept `{KEY}` templates expanding from
the `[cli]` env file:

```console
$ testo upload -p acme -R "ci#42" --milestone 'sprint-{SPRINT}' --version 1.2.3-rc.1 -d allure-results
# props.env: SPRINT=42  →  property milestone=sprint-42
```

## Gate the merge on the verdict

A test run's verdict (`passed`, `unstable`, `failed`) can do more
than color the UI: **quality gates** turn a finish into an outcome
your pipeline can act on, and the **ci-feedback plugin** posts the
verdict back to GitHub or GitLab as a check run or commit status.
Both live in [Quality gates](../guides/quality-gates.md).
