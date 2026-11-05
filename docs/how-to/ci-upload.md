# Publish from CI

Four packaged lanes push results from a CI job to Testorama; every one ends
in the same idempotent `/uploads` pipeline with `X-Testrun-Ref` resolution
(see [Upload results](upload-results.md) for the API underneath):

| Lane | Tool | When |
| --- | --- | --- |
| `testorama testo run -- <cmd>` | the repo binary | **The default.** Wraps your whole test command: live uploads while it runs, test run finished with its exit code + duration (see [Use the CLI](cli.md)) |
| `scripts/testo.sh` | bash + curl|wget + zip | Zero install — works on any runner with bash, no binary download |
| `testorama upload` | the repo binary | One batch, streaming zip, `--report-url` link mode |
| `testorama watch` | the repo binary | Live updates while the suite runs (advanced; `testo run` embeds this lane) |

All snippets below run against `http://localhost:8080` and are verified
end-to-end (real server, real script/binary) by the `TestE2E*` suite in
`cmd/testorama/e2e_test.go`.

## scripts/testo.sh — the zero-dependency default

One script, two positional modes — all config rides environment
variables (there are no flags):

- **`upload [DIR]`**: zip everything in DIR, POST one batch, the server
  auto-finishes the testrun. This is the normal "step is done, ship the
  results" lane.
- **`watch [DIR]`**: poll DIR for the whole step and upload debounced
  batches as tests finish; on `SIGTERM`/`SIGINT` (step end) upload the
  tail and finish the testrun. Each live batch keeps the test run `live`
  — dashboards update while the suite runs.

```console
$ TESTORAMA_API_URL=http://testorama:8080 TESTORAMA_PROJECT=acme \
    TESTORAMA_TESTRUN_REF="ci-tests#42" TITLE="main branch" \
    scripts/testo.sh upload allure-results
testo.sh: uploaded allure-results (run finished)
```

| Env / arg | Default | Meaning |
| --- | --- | --- |
| `TESTORAMA_API_URL` | — (required) | server base URL |
| `TESTORAMA_PROJECT` | — (required) | project id |
| `TESTORAMA_TESTRUN_REF` | — (required) | test run external ref |
| `TESTORAMA_API_KEY` | — | Bearer key (auth mode `none` needs none) |
| `TITLE` | — | test run title |
| `QUIET` | `3` | debounce seconds after a change (watch) |
| `POLL` | `2` | poll interval seconds (watch) |
| `DIR` (positional) | `allure-results` | results directory |

**Portability:** the script needs bash, zip and curl **or** wget
(auto-detected); `watch` mode uses only POSIX `find` (no GNU-isms like
`-printf`), so it runs unmodified on stock macOS and mainstream Linux CI
images — the stock toolset of GitHub-hosted Ubuntu runners.

**Reliability semantics** (why it is safe as a CI step):

- The script is deliberately minimal — no client-side retry loop, no
  offline queue, no heartbeats. Its safety comes from the server:
  uploads are idempotent (content-hash dedupe), so re-uploading a whole
  dir is always correct, and a finished run accepts more files and just
  grows its counters. In `watch` mode a failed incremental upload is
  retried on the next detected change.
- `watch` batches upload with `?live=1` (no per-batch auto-finish); the
  final upload on exit finishes the run. Its liveness story IS the
  steady stream of live uploads — a crashed watcher leaves the run
  `live` until the server's inactivity auto-finish reaps it (spec 05).
- Exit codes: `0` success; non-zero on missing env config, a missing
  results dir, or a failed upload (including the final one on exit — a
  failed finish fails the step).
- Need retries with backoff, an offline queue that survives outages, or
  tus resume for huge artifacts? That is the full CLI's job (`testo
  run` / `upload` / `watch`, below) — testo.sh is the no-binary escape
  hatch, not a replacement.

## testorama upload — one batch, streaming

The binary lane for a finished results tree: builds the zip **streaming**
(chunked request body — a huge results dir never buffers in memory), POSTs
once, prints the counters, exits. `--report-url` stores an external report
link as the test run's `report.url` property (the report view shows a
quiet **External report** chip in its header when results exist — the
composed view stays the default; the run links out only when it carries
no results, or when `report.mode=link` is set explicitly):

```console
$ ./bin/testorama upload --api-url http://testorama:8080 --project acme \
    --testrun-ref "nightly#1337" --results-dir allure-results \
    --report-url "https://ci.example.test/reports/1337" --format json
{"batchId":"…","testrunId":"…","lifecycle":"finished","verdict":"failed",
 "counters":{"passed":41,"failed":2,…},…}
```

Same env fallbacks as the script. Exit codes: `0` ok, `1` upload failed
after retries, `2` server unreachable / usage error.

## testorama watch — live watching (advanced)

The full watch CLI (spec 02 agent protocol): fsnotify **plus** an always-on
polling pass (network-mount safe), per-file settle windows (half-written
tolerance), debounced batches (≤ 50 files / 2 s), 60 s heartbeats, explicit
finish with CI executor context, and a JSONL offline journal that survives
outages:

```console
$ ./bin/testorama watch --api-url http://testorama:8080 --project acme \
    --testrun-ref "smoke#42" --results-dir allure-results --format json
{"event":"test run","testrunId":"l…","externalRef":"smoke#42",…}
{"event":"batch","files":12,"batchId":"b…","counters":{…},…}
{"event":"heartbeat","at":1767000000000}
{"event":"finish","testrunId":"l…","lifecycle":"finished","verdict":"passed",…}
```

`--format json` makes the progress machine-readable (one object per line);
executor context (build name/order/URL) is derived from GitHub Actions,
GitLab CI, or Jenkins env automatically. `just watch` builds and runs it.
If batches remain in the offline journal at shutdown the watch CLI exits `1`
with the journal path — re-running it drains the queue.

## GitHub Actions

The repo ships a composite action (`.github/actions/upload`). Point it at
your server and results dir; `live: true` keeps the test run updating for the
whole job:

```yaml
- name: Upload test results
  uses: your-org/testorama/.github/actions/upload@main
  with:
    api-url: https://testorama.example.com
    project: acme
    results-dir: allure-results
    live: true          # batches stream during the job; finish on job end
  env:
    TESTORAMA_API_KEY: ${{ secrets.TESTORAMA_API_KEY }}
```

`testrun-ref` defaults to `<job>#<run_number>` when omitted. The action
wraps `scripts/testo.sh`: inputs map to the script's env contract
(`api-url` → `TESTORAMA_API_URL` and so on; `results-dir` → the
positional DIR; `live: true` → `watch` mode, otherwise one `upload`;
`poll-ms` is converted to whole seconds), so behavior is identical to
running the script directly. `report-dir` is a deprecated no-op — the
server generates reports from the uploaded results.

## Jenkins

The script needs bash, zip and curl or wget — present on stock
`agent`-style images. Batch mode in a `post` block:

```groovy
pipeline {
  agent any
  environment {
    TESTORAMA_API_URL = 'http://testorama:8080'
    TESTORAMA_PROJECT = 'acme'
    TESTORAMA_TESTRUN_REF = "${JOB_NAME}#${BUILD_NUMBER}"
  }
  post {
    always {
      sh './scripts/testo.sh upload allure-results'
    }
  }
}
```

For live updates during a long suite, start the script in `watch` mode as a
background step and let the stage's `SIGTERM` finish the test run:

```groovy
stage('Tests') {
  steps {
    sh './scripts/testo.sh watch allure-results & wait $!'
    sh './gradlew test'   // writes allure-results/ as it goes
  }
}
```

## GitLab CI

```yaml
upload-results:
  stage: .post
  image: alpine:3.20        # bash+curl+zip are pulled in below
  before_script:
    - apk add --no-cache bash curl zip
  variables:
    TESTORAMA_API_URL: "$TESTORAMA_URL"
    TESTORAMA_PROJECT: "acme"
    TESTORAMA_TESTRUN_REF: "$CI_JOB_NAME#$CI_PIPELINE_ID"
  script:
    - bash scripts/testo.sh upload allure-results
```

## What to put in the test run ref

A ref is `(job, build)` — `ci-tests#42`. It keys idempotency and retries:
re-running the same CI step re-resolves the same test run and re-uploads are
no-ops (changed files version past the old ones — never double-counted).
Use the CI system's job name + build number/pipeline id; `#` and other
special characters are fine (the script URL-encodes where needed).
