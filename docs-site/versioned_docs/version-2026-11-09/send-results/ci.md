# CI

Four packaged lanes push results from a CI job; every one ends in the
same idempotent [uploads pipeline](index.md):

| Lane | Tool | When |
| --- | --- | --- |
| `testo run -- <cmd>` | the repo binary | **The default.** Live uploads while the suite runs; the test run carries the exit code. See [CLI](cli.md). |
| `scripts/testo.sh` | bash + curl/wget + zip | Zero install: any runner with bash, no binary download |
| `testo-client` | the thin binary (~8 MB) | CI steps that only wrap a test command |
| `testo upload` | the repo binary | One batch after the suite, or a URL import |

CI jobs usually provision the short spelling once per runner — `mv
testorama /usr/local/bin/testo`, or a symlink — or call the binary by
its full name; the examples on this page assume `testo` is on `PATH`
(same one-liner as the [Quick start](../quick-start.md)).

## GitHub Actions

The repo ships a composite action wrapping `scripts/testo.sh`;
`live: true` keeps the test run updating for the whole job:

```yaml
<!-- FROZEN-SNAPSHOT: inlined from examples/ci/github-actions.yml" section upload as of 2026-11-09; live includes are forbidden in versioned pages -->
```text
name: tests
on: [push]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Run tests
        run: ./run-tests.sh   # writes allure-results/ as it goes

      - name: Upload test results
        uses: your-org/testorama/.github/actions/upload@main
        with:
          api-url: https://testorama.example.com
          project: acme
          results-dir: allure-results
          live: true          # stream batches during the job, finish at the end
        env:
          TESTORAMA_API_KEY: ${{ secrets.TESTORAMA_API_KEY }}
          # testrun-ref defaults to <job>#<run_number> when omitted
# --8<-- 
```
```

The `testrun-ref` input defaults to `<job>#<run_number>`.

## GitLab CI

```yaml
<!-- FROZEN-SNAPSHOT: inlined from examples/ci/gitlab-ci.yml" section upload as of 2026-11-09; live includes are forbidden in versioned pages -->
```text
upload-results:
  stage: .post
  image: alpine:3.20
  before_script:
    - apk add --no-cache bash curl zip
  variables:
    TESTORAMA_API_URL: "$TESTORAMA_URL"
    TESTORAMA_PROJECT: "acme"
    TESTORAMA_TESTRUN_REF: "$CI_JOB_NAME#$CI_PIPELINE_ID"
  script:
    - bash scripts/testo.sh upload allure-results
# --8<-- 
```
```

## Jenkins

```groovy
<!-- FROZEN-SNAPSHOT: inlined from examples/ci/Jenkinsfile" section upload as of 2026-11-09; live includes are forbidden in versioned pages -->
```text
pipeline {
  agent any
  environment {
    TESTORAMA_API_URL = 'http://testorama:8080'
    TESTORAMA_PROJECT = 'acme'
    TESTORAMA_TESTRUN_REF = "${JOB_NAME}#${BUILD_NUMBER}"
  }
  stages {
    stage('Tests') {
      steps {
        sh './gradlew test'   // writes allure-results/ as it goes
      }
    }
  }
  post {
    always {
      sh './scripts/testo.sh upload allure-results'
    }
  }
}
// --8<-- 
```
```

For live updates during a long suite, run `testo.sh watch` as a
background step and let the stage's SIGTERM finish the test run.

## The test run ref

A ref is (job, build): `ci-tests#42`. It keys idempotency and
retries, so use the CI system's job name plus build number or
pipeline id; `#` and friends are fine (the clients URL-encode).
Re-running the same step converges on the same test run.

## Git context rides along

Every `testo upload`/`run`/`watch` captures the version-control
context as run properties: `git.branch`, `git.tag`, `git.commit`. No
git binary is spawned: the capture composes CI environment variables
(GitHub Actions, GitLab CI, Jenkins, Woodpecker, Buildkite,
CircleCI, Bitbucket, Azure, Drone are known) with direct `.git`
reads as the fallback (local runs from a checkout). The capture wins
per key over values your suite wrote into `environment.properties`;
unrelated keys pass through. `--no-git-props` skips it entirely.

`--milestone` / `--version` (or `TESTORAMA_MILESTONE` /
`TESTORAMA_VERSION`) stamp the `milestone` / `version` properties the
same way, and accept `{KEY}` templates expanding from the `[cli]`
env file:

```console
$ testo upload --testrun-ref ci#42 --results-dir allure-results \
    --milestone 'sprint-{SPRINT}' --version 1.2.3-rc.1
# props.env: SPRINT=42  →  property milestone=sprint-42
```

## Quality gates

A **gate policy** turns a run's finish into an outcome you can act
on: an ordered rule list evaluated atomically with the verdict
snapshot (every finish path), stored on the run, reported everywhere,
and never re-evaluated by later batches. One policy per project:

```sh
curl -X PUT "$API/api/v1/projects/acme/gates" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" -d '{
    "rules": [
      {"kind": "newFails", "value": 0},
      {"kind": "duration", "value": 3600000},
      {"kind": "metricMax", "metric": "page.load", "value": 5000},
      {"kind": "metricMaxDeltaPercent", "metric": "page.load", "value": 10}
    ],
    "downgrade": false
  }'
```

Rule kinds compare the finish-snapshot counters (`newFails`,
`knownFails`, `failed`, `broken`), run wall `duration` (ms), or the
run's mean for a metric key (max, or delta % vs the previous run).
A metric the run did not report is **violated** (a gate on absent
evidence is not satisfied); a delta without an earlier run is
**skipped**. Outcomes appear on run payloads, the
`testrun.finished` event, the CSV export, and a dedicated
`gate.outcome` event you can subscribe to (predicate
`outcome != passed`).

By default a violated gate is report-only. `"downgrade": true`
lets it rewrite a passing run's verdict to `failed` at finish:
gates become authoritative for CI.

## Post the verdict back to the VCS

The first-party **ci-feedback plugin** closes the block-the-merge
loop: when a run finishes, its verdict posts as a GitHub check run
(one annotation per violated gate rule) or a GitLab commit status.
The plugin reads through a read-only key (a failing post can never
mutate a run) and anchors every post on the run's commit, resolved
from run properties (`git_sha`, `git_repo` / `CI_PROJECT_PATH`) or a
pinned per-project repo. Unanchorable runs refuse delivery loudly
instead of posting to the wrong place. Setup follows the email
channel pattern: declare it in `plugins.yaml` with its credential
(one CI token), subscribe it through the notification router. Create
the read-only key with the `testruns:read` scope only. `passed` posts
success, `failed` posts failure, and `unstable` posts neutral by
default (set `unstable` to `success` or `failure`, globally or per
project). Full setup:
[plugin README](https://github.com/burgdev/testorama/blob/main/plugins/examples/ci-feedback/README.md).
