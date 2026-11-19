# Send results

Every path ends in the same idempotent ingest pipeline. Pick the one
that matches how your results exist and where they live:

| You have | Use | Page |
| --- | --- | --- |
| A test command to wrap | `testo run -- <cmd>` | [CLI](cli.md) |
| A CI job (GitHub, GitLab, Jenkins) | one `testo run` recipe per system | [CI](ci.md) |
| A published report or artifact URL | `testo upload <URL>` or a server-side import job | [Import from a URL](import.md) |
| A directory the server can see | the volume watcher | [Mounted volumes](volume.md) |
| Just curl | the raw HTTP endpoints, below | |

Accepted formats: Allure2 results directories, JUnit XML, raw result
JSON (see [Result formats](../reference/formats.md)).

## The raw HTTP endpoints

Three content types, one endpoint; the server dispatches on
`Content-Type`:

```text
POST /api/v1/projects/{p}/uploads            auto-resolves the test run, auto-finishes
POST /api/v1/projects/{p}/testruns/{id}/uploads   explicit test run
POST /api/v1/projects/{p}/testruns/{id}/results   JSON endpoint, one result or an array
```

A zip of the results directory, one request:

```console
$ curl -X POST http://localhost:8080/api/v1/projects/demo/uploads \
    -H 'X-Testrun-Ref: ci-tests#42' -H 'Content-Type: application/zip' \
    --data-binary @results.zip
```

Loose files from a script, multipart:

```console
$ curl -X POST http://localhost:8080/api/v1/projects/demo/uploads \
    -F 'testrun_ref=ci-tests#42' -F 'title=Nightly #42' \
    -F 'file=@00-login-result.json' -F 'file=@screenshot.png'
```

## The test run ref

Every project-level upload resolves to a test run by its external ref,
a CI job plus build (`ci-tests#42`). Send it as the `X-Testrun-Ref`
header (recommended), the `?testrun_ref=` query parameter (URL-encode
`#` as `%23`), a multipart field, or implicitly via `executor.json`
in the batch. Without any of these the upload fails with
`external-ref-required`: nothing is stored. The ref keys idempotency
(see below); reuse the CI system's job name and build number.

## Idempotency (retries are free)

Uploads are keyed by (test run, filename) and content-hashed:

- **Identical re-upload** → `noop`: counters do not move. Retry a
  failed CI step as often as you like.
- **Changed content, same filename** → a new immutable version: the
  old rows are replaced, counters recompute, never double-count.
- **The results directory is the boundary**: files with the same
  historyId in one directory are attempts of one case; later attempts
  chain as retries (counters dedupe per case; disagreeing attempts
  flag the case flaky). There is no cross-run content dedup: clean
  the directory between runs, or keep one shared ref and let it
  accumulate.

## Live runs and finish

A project-level upload auto-finishes its test run when the request
completes. Add `?live=1` to accumulate results across requests (long
suites, matrix jobs) and finish explicitly:

```console
$ curl -X POST …/api/v1/projects/demo/testruns/<id>/finish \
    -H 'Content-Type: application/json' \
    -d '{"executor": {"name": "gha", "buildName": "ci-tests", "buildOrder": 42}}'
```

Executor context may also ride the create body, the
`X-Testrun-Executor` header, or `executor.json` in the batch; the
run is never blank mid-flight. Uploading to a finished test run is
allowed (late results index); only closed runs refuse, quarantining
the files with a batch id in the response.

Parse errors are per-file (the file is `quarantined`, the batch
proceeds). The error envelope carries `error`, `message` and
`guidance`: `413` classes mean a limit was hit, `507 disk-full` means
ingest paused until space frees.
