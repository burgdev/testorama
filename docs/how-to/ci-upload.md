# Publish from CI

Four packaged lanes push results from a CI job to Testorama; every one ends
in the same idempotent `/uploads` pipeline with `X-Testrun-Ref` resolution
(see [Upload results](upload-results.md) for the API underneath):

| Lane | Tool | When |
| --- | --- | --- |
| `testorama testo run -- <cmd>` | the repo binary | **The default.** Wraps your whole test command: live uploads while it runs, test run finished with its exit code + duration (see [Use the CLI](cli.md)) |
| `scripts/ci-upload.sh` | bash + curl + zip | Zero install — works on any runner with bash, no binary download |
| `testorama upload` | the repo binary | One batch, streaming zip, `--report-url` link mode |
| `testorama watch` | the repo binary | Live updates while the suite runs (advanced; `testo run` embeds this lane) |

All snippets below run against `http://localhost:8080` and are verified
end-to-end (real server, real script/binary) by the `TestE2E*` suite in
`cmd/testorama/e2e_test.go`.

## scripts/ci-upload.sh — the zero-dependency default

One script, two modes:

- **`--once`** (default): zip everything in the results dir, POST one batch,
  the server auto-finishes the testrun. This is the normal "step is done,
  ship the results" lane.
- **`--live`**: watch the results dir for the whole step and upload
  debounced batches as tests finish; on `SIGTERM`/`SIGINT` (step end) upload
  the tail and explicitly finish the testrun. The test run stays `live` between
  batches (heartbeats every 60 s) — dashboards update while the suite runs.

```console
$ scripts/ci-upload.sh --api-url http://testorama:8080 --project acme \
    --testrun-ref "ci-tests#42" --results-dir allure-results --once \
    --title "main branch"
{"batchId":"…","testrunId":"…","lifecycle":"finished","verdict":"passed",…}
```

Every flag has an environment fallback, so CI config stays in variables:

| Flag | Env | Default |
| --- | --- | --- |
| `--api-url URL` | `TESTORAMA_API_URL` | — (required) |
| `--project P` | `TESTORAMA_PROJECT` | — (required) |
| `--testrun-ref REF` | `TESTORAMA_TESTRUN_REF` | — (required) |
| `--results-dir DIR` | — | `allure-results` |
| `--report-dir DIR` | — | — (zipped under `report/`) |
| `--api-key KEY` | `TESTORAMA_API_KEY` | — (auth mode `none` needs none) |
| `--title TEXT` | — | the ref |
| `--live` / `--once` | — | `--once` |
| `--poll-ms N` | — | `1000` (live mode) |
| `--retries N` | — | `5` per batch |
| — | `TESTORAMA_QUEUE_DIR` | `./.testorama-queue` next to the results dir |
| — | `TESTORAMA_HEARTBEAT_SECS` | `60` (live mode) |

**Portability:** the script needs bash, curl, zip and **GNU find**
(`find -printf`) — the stock toolset of GitHub-hosted Ubuntu runners and
mainstream Linux CI images. On macOS runners install `findutils`
(`brew install findutils`, then `gfind`) or run the step in a Linux
container.

**Reliability semantics** (why it is safe as a CI step):

- Retries with exponential backoff (1 s → 30 s cap) per batch. Retried
  failures: **5xx, 429, 409** (testrun-closed race — the retry lands once
  the test run re-opens) **and network errors**. A permanent 4xx (400,
  401, 403, 404 …) is *not* retried — the identical request cannot
  succeed — the batch is parked immediately instead.
- A batch that keeps failing is **parked in an offline queue** at
  `TESTORAMA_QUEUE_DIR` (default `./.testorama-queue` next to the results
  dir) and **retried every cycle and again on the next run** — uploads
  are idempotent upserts, so re-sending after an outage never
  double-counts. The queue lives outside the script's temp dir, so parked
  data survives the run.
- `--live` batches upload with `?live=1` (no per-batch auto-finish); the
  explicit finish happens once at step end. Heartbeats run every 60 s
  (`TESTORAMA_HEARTBEAT_SECS`) — on a timer that is checked even while
  writes are streaming, so a busy suite never starves the test run live.
- Exit codes: `0` success (test run finished), `1` upload/finish failed
  after retries **or batches remain parked offline** (the queue location
  is printed — fix the server/auth, rerun the same step, and the queue
  drains), `2` usage error (missing flags, no result files, missing
  binary). On a finish failure the test run still auto-finishes server-side
  via the heartbeat timeout — the results are never lost.

## testorama upload — one batch, streaming

The binary lane for a finished results tree: builds the zip **streaming**
(chunked request body — a huge results dir never buffers in memory), POSTs
once, prints the counters, exits. `--report-url` stores an external report
link as the test run's `report.url` property (link mode — Testorama never
generates reports itself):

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

`test run-ref` defaults to `<job>#<run_number>` when omitted. The action wraps
`scripts/ci-upload.sh`, so behavior (debounce, retries, exit codes) is
identical to running the script directly — including the GNU-find
requirement above (stock on GitHub-hosted Ubuntu runners).

## Jenkins

The script needs bash, curl, zip and GNU find — present on stock
`agent`-style images. Batch mode in a `post` block:

```groovy
pipeline {
  agent any
  post {
    always {
      sh '''
        ./scripts/ci-upload.sh \
          --api-url "$TESTORAMA_URL" --project acme \
          --testrun-ref "${JOB_NAME}#${BUILD_NUMBER}" \
          --results-dir allure-results --once
      '''
    }
  }
}
```

For live updates during a long suite, start the script with `--live` as a
background step and let the stage's `SIGTERM` finish the test run:

```groovy
stage('Tests') {
  steps {
    sh './scripts/ci-upload.sh --api-url "$TESTORAMA_URL" --project acme \
          --testrun-ref "${JOB_NAME}#${BUILD_NUMBER}" --live & wait $!'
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
  script:
    - bash scripts/ci-upload.sh
        --api-url "$TESTORAMA_URL" --project acme
        --testrun-ref "$CI_JOB_NAME#$CI_PIPELINE_ID"
        --results-dir allure-results --once
```

## What to put in the test run ref

A ref is `(job, build)` — `ci-tests#42`. It keys idempotency and retries:
re-running the same CI step re-resolves the same test run and re-uploads are
no-ops (changed files version past the old ones — never double-counted).
Use the CI system's job name + build number/pipeline id; `#` and other
special characters are fine (the script URL-encodes where needed).
