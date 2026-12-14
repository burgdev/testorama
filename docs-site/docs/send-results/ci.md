# CI

Recipes for pushing results from a CI job. The `testo run` recipes
wrap a test command, upload results live while it runs, and finish
the test run with the suite's exit code, so the job fails exactly
when the tests fail; the `testo.sh` fallbacks upload one batch after
the suite. All of them end in the same idempotent upload pipeline
([Send results](index.md)): re-running a job is always safe, and a
retry converges on the same test run.

## What a job needs

Three things, once per project:

1. **The client binary.** `testo-client` (~8 MB, exactly `run`,
   `watch` and `upload`) is a single static file from the
   [releases page](https://github.com/burgdev/testorama/releases).
   Release archives carry the version in their file name, so the
   recipes resolve the latest stable release first: GitHub Actions uses
   `gh release download` with a pattern; GitLab and Jenkins resolve
   the tag from the `releases/latest` redirect, then fetch the
   versioned archive with curl. (Prereleases such as `v0.1.0-alpha.1`
   attach binaries to their release workflow run rather than a GitHub
   Release object; download them with `gh run download` or use the
   `scripts/testo.sh` fallback below.)
2. **The server URL**, for example `https://testorama.example.com`.
3. **An API key with the upload permission.** Mint one per project
   with the `results:write` scope:
   [Set up for your team](../self-hosting/set-up-for-your-team.md#3-mint-a-key-for-ci).
   Store it as a secret in your CI system; every recipe reads it from
   `TESTORAMA_API_KEY`.

| Way to send | Tool | When to use it |
| --- | --- | --- |
| `testo run -- <command>` | `testo-client` or `testorama` | **The default.** Live uploads while the suite runs; the test run carries the exit code. |
| `scripts/testo.sh` | bash + curl/wget + zip | No binary allowed: any runner with bash. One batch after the suite (the fallback recipes below). |
| `testo upload` | either binary | Results already on disk or behind a URL ([Import from a URL](import.md)) |

The recipes type `testo-client`; if you install the full binary
instead, spell it `testo run` the same way ([CLI](cli.md)).

## GitHub Actions

```yaml
--8<-- "examples/ci/github-actions.yml:run"
```

The zero-install fallback is the composite action from the Testorama
repo, which wraps `scripts/testo.sh` (bash, zip, curl: the stock
runner toolset). It uploads the finished results directory in one
batch after the tests:

```yaml
--8<-- "examples/ci/github-actions.yml:fallback"
```

## GitLab CI

```yaml
--8<-- "examples/ci/gitlab-ci.yml:run"
```

The zero-binary fallback fetches `scripts/testo.sh` from the Testorama
repo (the script does not live in your repository) and uploads the
finished results directory in one batch:

```yaml
--8<-- "examples/ci/gitlab-ci.yml:fallback"
```

## Jenkins

```groovy
--8<-- "examples/ci/Jenkinsfile:run"
```

The fallback runs `scripts/testo.sh` in the `post` block, after the
suite has written its results:

```groovy
--8<-- "examples/ci/Jenkinsfile:fallback"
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
