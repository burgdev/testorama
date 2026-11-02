# Run your first test run in 10 minutes

This tutorial takes you from a fresh clone to a finished test run with pass/fail
counters, using only `go`, `curl`, and `zip`. You will:

1. Build and start the server (SQLite + a local data directory — zero config).
2. Create a testrun.
3. Upload a real Allure2 results directory as a zip.
4. Read the test run counters and confirm idempotent re-upload.

**Prerequisites:** Go 1.27+, `curl`, `zip`, a terminal. (All commands were run
against the current `main`; every output shown is real.)

## 1. Build and start the server

From the repository root:

```console
$ just build          # or: go build -o bin/testorama ./cmd/testorama
$ ./bin/testorama serve --addr 127.0.0.1:8080
testorama: serving on http://127.0.0.1:8080 (db=sqlite storage=fs auth=none)
```

That's the whole setup: with no environment set, the server uses SQLite at
`data/testorama.db` and stores files under `data/` (both are gitignored —
delete the directory to reset). Migrations run automatically on boot.
The tutorial pins `--addr 127.0.0.1:8080` so the curl examples below stay
stable; with no `--addr` at all the server binds `127.0.0.1` on a random
free port and prints the full bound URL on that first boot line.

No key, no token, no bootstrap step: the default auth mode is `none` and
the default bind is loopback-only, so the first run is usable from your
own machine and unreachable from the network. Binding a non-loopback
address (`:8080`, `0.0.0.0:8080`, a LAN IP) is refused at boot until you
either enable auth (`TESTORAMA_AUTH=keys` plus an API key, or
`single-admin` with `TESTORAMA_ADMIN_TOKEN`) or explicitly opt in to
auth-free on that bind — see
[Configure the server](../how-to/configure-server.md).

Check it is alive:

```console
$ curl -s http://localhost:8080/api/v1/health
{"db":"ok","disk":{"over":false,"usedRatio":0.86,"usedBytes":168537718784,"total":195722883072,"observed":true},"status":"ok"}
```

`status` is `ok` (or `degraded` with HTTP 503 when the DB is unreachable or
disk usage crosses `TESTORAMA_DISK_CAP`).

## 2. Create a test run

A test run is one CI run. Its identity is `external_ref` — job name plus build
number is the convention (e.g. `ci-tests#42`):

```console
$ curl -s -X POST http://localhost:8080/api/v1/projects/demo/testruns \
    -H 'Content-Type: application/json' \
    -d '{"external_ref":"ci-tests#42","title":"Nightly #42"}'
{"id":"lda32ac7f49378c440096ce74","projectId":"demo","externalRef":"ci-tests#42",
 "title":"Nightly #42","lifecycle":"live","verdict":"",
 "counters":{"passed":0,"failed":0,"broken":0,"skipped":0,"unknown":0,"total":0,"flaky":0},
 "createdAt":1793464197516}
```

The response is the test run view: `lifecycle` starts `live`, `verdict` is empty
until results arrive. Creating the same `external_ref` again is idempotent —
you get the same test run back with HTTP 200 instead of 201.

> You can skip this step entirely: a project-level upload with an
> `X-Testrun-Ref` header creates the test run on the fly. It is done explicitly
> here so each step is visible.

## 3. Upload an Allure2 results directory

Zip the repo's Allure2 fixture (3 results, 1 attachment, executor context):

```console
$ cd internal/ingest/testdata/allure2
$ zip -qr /tmp/results.zip .
$ cd -
```

Upload it with the test run reference in the `X-Testrun-Ref` header:

```console
$ curl -s -X POST http://localhost:8080/api/v1/projects/demo/uploads \
    -H 'X-Testrun-Ref: ci-tests#42' \
    -H 'Content-Type: application/zip' \
    --data-binary @/tmp/results.zip
```

```json
{"batchId":"e221d87a6ddec7ab0a836673fe126824","projectId":"demo",
 "testrunId":"lda32ac7f49378c440096ce74","testrunTitle":"Nightly #42",
 "externalRef":"ci-tests#42","lifecycle":"finished","verdict":"passed",
 "counters":{"passed":2,"failed":0,"broken":0,"skipped":0,"unknown":0,"total":2,"flaky":1},
 "created":false,
 "files":[
   {"filename":"00-login-passed-result.json","status":"stored","version":1,"hash":"1a3f2f1c…"},
   {"filename":"01-checkout-failed-result.json","status":"stored","version":1,"hash":"a34e9471…"},
   {"filename":"02-checkout-passed-retry-result.json","status":"stored","version":1,"hash":"1af8316…"},
   {"filename":"screenshot-1-attachment.png","status":"stored","version":1,"hash":"ebf4f635…"},
   {"filename":"executor.json","status":"stored","version":1,"hash":"8d8ec625…"},
   {"filename":"environment.properties","status":"stored","version":1,"hash":"8e3b2f29…"},
   {"filename":"categories.json","status":"stored","version":1,"hash":"bfbaf334…"}]}
```

Read the response like a report:

- **`counters`** — de-duplicated per test case: the fixture has one `login`
  pass, one `checkout` fail and its passing retry; the retry chain collapses
  to `passed: 2, total: 2`, and `flaky: 1` flags that checkout's attempts
  disagreed.
- **`lifecycle: finished`** — a project-level upload auto-finishes the test run
  when it completes (append `?live=1` to keep it open for streaming uploads).
- **`verdict: passed`** — derived from the counters
  (`failed` > `broken` > `unknown` > `passed` > `skipped`).
- **`files[].status`** — per-file outcome: `stored` (indexed), `noop`
  (identical re-upload), or `quarantined` (unparsable, parked for retry).

## 4. Confirm idempotency

CI retries happen; uploads must not double-count. Re-run the exact same
upload:

```console
$ curl -s -X POST http://localhost:8080/api/v1/projects/demo/uploads \
    -H 'X-Testrun-Ref: ci-tests#42' \
    -H 'Content-Type: application/zip' \
    --data-binary @/tmp/results.zip
```

Every file now reports `"status":"noop"` with `"version":1` (the version
already stored), the counters are unchanged — `passed: 2, flaky: 1` — and the
test run stays `finished`. Changed content under the same filename becomes a new
immutable version (`-v2`) and the counters are recomputed; see
[Upload results](../how-to/upload-results.md).

## 5. Inspect the batch

Each upload gets a batch id (the `batchId` above). Query it for the per-file
record — useful when an agent needs to ack what landed:

```console
$ curl -s http://localhost:8080/api/v1/uploads/e221d87a6ddec7ab0a836673fe126824
{"id":"e221d87a6ddec7ab0a836673fe126824","projectId":"demo",
 "testrunId":"lda32ac7f49378c440096ce74","createdAt":1793464197526,
 "files":[{"filename":"00-login-passed-result.json","status":"stored","version":1,"hash":"1a3f2f1c…"},…]}
```

## What you saw, and what is next

The server accepted an Allure2 bundle, resolved the test run by reference,
indexed it into de-duplicated counters, and finished the test run — one HTTP
call, idempotent by construction.

- Keep the server running for other people: [Self-host](self-host.md)
- All upload lanes (zip, multipart, per-result JSON, live mode):
  [Upload results](../how-to/upload-results.md)
- Wire it into a pipeline in one step (`scripts/ci-upload.sh`, the GitHub
  Action, Jenkins, GitLab): [Publish from CI](../how-to/ci-upload.md)
- Every env knob (DB, storage, limits): [Configure the server](../how-to/configure-server.md)
- How files are laid out and why uploads never overwrite:
  [Storage and rebuild](../explanation/storage-and-rebuild.md)

## Run a suite through the CLI

The `testo` subcommands wrap the same API in one binary. Wrap a whole test
command — test run creation, live uploads while the suite runs, and a finish
carrying the command's exit code and duration:

```console
$ testorama testo run --api-url http://localhost:8080 --project demo \
    --testrun-ref "local#1" --results-dir allure-results -- uv run pytest
```

Afterwards, read it back without opening the browser:

```console
$ testorama testo testruns --api-url http://localhost:8080 --project demo
$ testorama testo case "ShopTests.guest can check out" --history
```

Every query command takes `--json` (the API's schema, verbatim) for jq
pipelines. See [Use the CLI](../how-to/cli.md).
