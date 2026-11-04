# Upload results

Send test results to Testorama over HTTP — from a CI job, a script, or any
tool that can POST. All lanes end in the same idempotent pipeline; pick the
one that matches how your results exist on disk.

**Prerequisites:** a running server (`./bin/testorama serve` is enough — see
[Quickstart](../tutorials/quickstart.md)); results as an Allure2 directory, a
JUnit XML tree, or raw Allure2 result JSON. All examples use
`http://localhost:8080` and were verified against the current binary.

## Choose a lane

| You have | Use | Content type |
| --- | --- | --- |
| A results directory (allure-results, junit XMLs) | zip lane | `application/zip` |
| Loose files from a script | multipart lane | `multipart/form-data` |
| Single result JSON objects (streaming, agent-style) | JSON lane | `application/json` |

All three go to the same endpoint — the server dispatches on `Content-Type`:

```text
POST /api/v1/projects/{project}/uploads      auto-resolves the test run, auto-finishes
POST /api/v1/projects/{p}/testruns/{l}/uploads   explicit test run (live transports)
POST /api/v1/projects/{p}/testruns/{l}/results   JSON lane, same shape as uploads
```

If you send an empty body or a JSON array where a zip was expected you will
get a precise error (`415 unsupported-media-type` lists what is accepted).

## Resolve the test run (X-Testrun-Ref)

Every project-level upload must resolve to a testrun. The reference is a CI
job plus build (`ci-tests#42`); send it whichever way fits your pipeline:

- Header: `X-Testrun-Ref: ci-tests#42` (recommended)
- Query parameter: `?testrun_ref=ci-tests%2342` (URL-encode `#` as `%23`!)
- Multipart form field: `-F 'testrun_ref=ci-tests#42'`
- Implicitly, from `executor.json` in the batch itself (`buildName` +
  `buildOrder` → `ci-tests#42`)

If none is present the upload fails with `400 external-ref-required` and
guidance text — nothing is stored. The resolved test run is auto-created on
first sight (disable via `TESTORAMA_AUTO_CREATE_PROJECTS=false`); a
`?title=…` query parameter or `title` form field names it.

## Upload a zip of a results directory

```console
$ cd allure-results            # or any dir with *-result.json / *.xml
$ zip -qr /tmp/results.zip .
$ curl -s -X POST http://localhost:8080/api/v1/projects/demo/uploads \
    -H 'X-Testrun-Ref: ci-tests#42' \
    -H 'Content-Type: application/zip' \
    --data-binary @/tmp/results.zip
```

```json
{"batchId":"e221d87a…","testrunId":"lda32ac7f…","lifecycle":"finished",
 "verdict":"passed","created":true,
 "counters":{"passed":2,"failed":0,"broken":0,"skipped":0,"unknown":0,"total":2,"flaky":1},
 "files":[{"filename":"00-login-passed-result.json","status":"stored","version":1,"hash":"1a3f2f1c…"},…]}
```

A zip is one request body: good for CI steps that finish with a bundle.
Entries may be nested (`allure2/00-…-result.json` works — dispatch is on the
base name). Zip guards: entry paths are sanitized (no `../`, no absolute
paths), total uncompressed size is capped at 10× the body limit
(`413 zip-bomb`), single entries at 50 MB (`413 file-too-large`).

## Upload loose files as multipart

```console
$ curl -s -X POST http://localhost:8080/api/v1/projects/demo/uploads \
    -F 'testrun_ref=ci-tests#42' \
    -F 'title=Nightly #42' \
    -F 'file=@00-login-passed-result.json' \
    -F 'file=@screenshot-1-attachment.png'
```

Part names for files are ignored (the filename is what matters); form fields
`testrun_ref` / `external_ref` and `title` ride along as test run metadata.

## Upload result JSON one at a time (live lane)

The per-result lane takes a single result object or an array; the filename is
derived from the result's `uuid`:

```console
$ curl -s -X POST http://localhost:8080/api/v1/projects/demo/testruns/<testrunId>/results \
    -H 'Content-Type: application/json' \
    -d '{"uuid":"9a0f6c3e-2222-4bbb-9002-000000000003","name":"checkout","status":"passed"}'
```

Note the test run id in the path — this lane always targets an explicit testrun.
Get the id from the create-test run response or the first batch response
(`testrunId`). Results stream in one by one; the counters update per request.
Status mapping is Allure2 (`passed`/`failed`/`broken`/`skipped`/`unknown`);
see [Result formats](../reference/formats.md) for the full field mapping.

## Rely on idempotency (retries are free)

Uploads are keyed by `(test run, filename)` and content-hashed:

- **Identical re-upload → `noop`.** Same file, same hash: the response
  reports `"status":"noop"` with the already-stored version, counters do not
  move. Retry a failed CI step as often as you like.

  ```json
  {"filename":"00-login-passed-result.json","status":"noop","version":1,"hash":"1a3f2f1c…"}
  ```

- **Changed content, same filename → new immutable version.** The new bytes
  land as `…-result.json-v2` in raw storage; the superseded version's indexed
  rows are replaced (deleted and re-indexed), so counters are recomputed —
  never double-counted:

  ```json
  {"filename":"01-checkout-failed-result.json","status":"stored","version":2,"hash":"4fe38e5d…"}
  ```

  (This is why a rerun that overwrites `01-…-result.json` in place with fixed
  content replaces the failure instead of adding to it.)

- The JSON lane derives filenames from the `uuid`, so re-posting an edited
  result with the same `uuid` hits the same registry row and the same rules
  apply.

- **The results directory is the boundary (Allure parity).** Files with
  the same historyId inside one directory are attempts of the same case:
  a later attempt chains onto the earlier via `retry_of` within the run,
  counters are deduplicated per case (the latest attempt counts), and a
  case whose attempts disagree is flagged flaky. Uploading an uncleaned,
  accumulated `allure-results` directory into a fresh run therefore lands
  its accumulated attempts as retries — the same chaining Allure's
  Retries tab shows. There is deliberately NO cross-run content dedup:
  clean the directory between runs (the demo's default mode) to keep runs
  isolated, or keep one shared run (same ref) and let the dir accumulate
  (the demo's `non-clean` mode). Within one run, identical re-uploads of
  the same file still noop per the registry rule above.

## Keep a test run open: `?live=1`

By default a project-level upload **auto-finishes** its test run when the
request completes (`lifecycle: finished`, `finishReason: implicit-batch`).
To accumulate results across several requests — long-running suites, an
agent, a matrix job — suppress the auto-finish:

```console
$ curl -s -X POST 'http://localhost:8080/api/v1/projects/demo/uploads?live=1' \
    -H 'X-Testrun-Ref: ci-tests#43' \
    -H 'Content-Type: application/zip' \
    --data-binary @/tmp/partial-results.zip
```

The test run stays `live` (and is created `live` if new). Finish it explicitly
when the run ends — `executor` context becomes test run properties:

```console
$ curl -s -X POST http://localhost:8080/api/v1/projects/demo/testruns/<testrunId>/finish \
    -H 'Content-Type: application/json' \
    -d '{"executor":{"name":"gha","type":"github","buildName":"ci-tests","buildOrder":43}}'
{"testrunId":"l74f1e0c…","lifecycle":"finished","verdict":"passed","finishReason":"explicit",…}
```

`finish` is idempotent on a finished testrun. `finish_reason` (optional) must
be one of `explicit|implicit-batch|heartbeat|timeout` (default `explicit`).
Uploading to a **finished** test run is still allowed (results are indexed);
only `closed` test runs reject — close one with `POST …/testruns/{l}/close`
and see [Inspect uploads and health](seed-and-inspect.md) for what the
rejection does.

## Executor context at creation

Executor context and `environment.properties` land on the test run **at run
creation / first batch** — before any test results import — so a run is never
blank mid-flight and **every** finish path (explicit, implicit batch, the
heartbeat timeout) keeps them. You do not have to wait for the finish call:

- The **create body** carries `executor` next to `external_ref`:

  ```console
  $ curl -s -X POST http://localhost:8080/api/v1/projects/demo/testruns \
      -H 'Content-Type: application/json' \
      -d '{"external_ref":"ci-tests#43","executor":{"name":"gha","type":"github","buildName":"ci-tests","buildOrder":43}}'
  ```

- Any **upload** may carry the wrapper executor as the `X-Testrun-Executor`
  header (a JSON executor object) — zip POSTs have no form fields, and the
  first batch may itself create the run:

  ```console
  $ curl -s -X POST 'http://localhost:8080/api/v1/projects/demo/uploads?testrun_ref=ci-tests%2343' \
      -H 'Content-Type: application/zip' \
      -H 'X-Testrun-Executor: {"name":"gha","type":"github","buildName":"ci-tests","buildOrder":43}' \
      --data-binary @/tmp/results.zip
  ```

- `executor.json` in the batch and the finish body keep working (the finish
  is idempotent — same context, no duplicates).

Precedence: the **wrapper executor wins on its keys** (`executor.*`,
`build.*`, `report.url` — it knows the real CI context); `environment.properties`
props fill the rest and update in place on re-upload (a CI retry reusing the
ref replaces `ci.exit_code`).

## Handle a rejected upload

The API answers errors as `{"status":…, "error":"<code>", "message":…,
"guidance":…}`. The ones uploads can hit:

| HTTP | `error` | Meaning / fix |
| --- | --- | --- |
| 400 | `external-ref-required` | No ref found — send `X-Testrun-Ref` or include `executor.json` |
| 409 | `testrun-closed` | Test run is closed; files were **quarantined** (batchId in the response) |
| 413 | `body-too-large` / `file-too-large` / `too-many-parts` / `zip-bomb` | Over a limit — see [Configure the server](configure-server.md) |
| 507 | `disk-full` | Disk over the cap; ingest paused — free space (visible in `/api/v1/health`) |

Parse errors are *per-file*, not fatal: the file reports
`"status":"quarantined"` and the rest of the batch proceeds. Retrying the
same broken file reports `noop` (it will fail identically); fix the file and
re-upload under the same name to version past it.
