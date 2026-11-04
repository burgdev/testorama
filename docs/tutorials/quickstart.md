# Run your first test run in 10 minutes

One happy path, end to end, against the current binary:

**init → run → watch → import from a URL → verdicts → requirements label →
tui** — using only `go`, `curl`, `zip`, and `python3` (any static file
server works). You will:

1. Build and start the server (SQLite + a local data directory — zero config).
2. Write a starter config with `testo init`.
3. Wrap a suite with `testo run` — live uploads plus the finish contract.
4. Feed a results directory with `testo watch`.
5. Import an existing report from a URL — the server fetches, the ref derives itself.
6. Read verdicts back on the CLI.
7. Trace a requirement label into the coverage surface.
8. Open the terminal dashboard.

**Prerequisites:** Go 1.27+, `curl`, `zip`, `python3`, a terminal. (All
commands were run against the current `main`; every output shown is real.)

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
The tutorial pins `--addr 127.0.0.1:8080` so the examples below stay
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
{"db":"ok","disk":{"over":false,"usedRatio":0.84,"usedBytes":1242558218240,"total":1475303047168,"observed":true},"status":"ok"}
```

`status` is `ok` (or `degraded` with HTTP 503 when the DB is unreachable or
disk usage crosses `TESTORAMA_DISK_CAP`).

## 2. Write a starter config: `testo init`

`testo init` writes a commented `testorama.toml` into the working
directory — every key optional, commented keys show the built-in default:

```console
$ testo init
$ testo init --print > testorama.toml   # pipe instead of write
```

The file is boot-time only; `TESTORAMA_*` env vars always win. There is
nothing to edit for this tutorial — the defaults are the zero-config
server you just started. Full walk-through:
[Configure with testorama.toml](../how-to/configuration.md).

## 3. Wrap a suite: `testo run`

`testo run` mirrors Allure TestOps' `allurectl watch -- <cmd>`: it creates
a test run, uploads result files live while your command runs, then
finishes the run with the command's exit code and duration. Use the repo's
Allure2 fixture (3 results, 1 attachment, executor context) as a
stand-in suite:

```console
$ mkdir -p demo-shop && cd demo-shop
$ cp -r ../internal/ingest/testdata/allure2 allure-results
$ testo run -a http://127.0.0.1:8080 -p demo -R "local#1" -- bash -c 'sleep 1; echo suite-done'
testorama run — bash -c sleep 1; echo suite-done
watching /home/you/demo-shop/allure-results → http://127.0.0.1:8080 (project demo, ref local#1)
testorama run: project project=demo source=flag or env
testorama run: testrun testrunId=ld29faeeeeff3c8d9c6e56a12 externalRef=local#1 lifecycle=live
suite-done
testorama run: uploaded 7 files in 1 batch
testorama run: finish testrunId=ld29faeeeeff3c8d9c6e56a12 lifecycle=finished verdict=passed counters=passed=2 failed=0 broken=0 skipped=0 unknown=0 total=2 flaky=1
testorama run: exit exitCode=0 signaled=false signal=0 durationMs=1002
exit code 0 after 1.002s
```

Read the contract:

- Your command's **stdout passes through untouched** (`suite-done`); the
  `testorama run:` narration goes to stderr.
- **`project demo` was created on the fly** — first ingest auto-provisions
  the project from the flag.
- **Counters are de-duplicated per testcase**: the fixture has one `login`
  pass, one `checkout` fail and its passing retry; the retry chain
  collapses to `passed=2, total=2`, and `flaky=1` flags that checkout's
  attempts disagreed.
- **`finish … lifecycle=finished`** — the run closes when the command
  exits; the finish line carries the verdict derived from the counters
  (`failed` > `broken` > `unknown` > `passed` > `skipped`).
- **`exit code 0 after 1.002s`** — `testo run` exits with the wrapped
  command's exit code (128+signal when killed), so CI reads it as the
  suite's own status.

In a real repo the wrapped command is your suite — `testo run -- uv run
pytest`, `testo run -- npm test` — and `-d`/`-p` autodiscover from the git
repo name. All flags: [Use the CLI](../how-to/cli.md).

## 4. Feed a results directory: `testo watch`

`testo watch` is the same live lane without a wrapped command: it watches
a directory for `*-result.json` / `*-attachment.*` files, batches them
with debouncing, heartbeats, and finishes the run when you stop it (or
immediately with `--once`):

```console
$ mkdir -p watcher && cd watcher
$ cp ../internal/ingest/testdata/allure2/01-checkout-failed-result.json allure-results/
$ testo watch -a http://127.0.0.1:8080 -p demo -R "watch#1" -1 --results-dir allure-results
testorama watch: project project=demo source=flag or env
testorama watch: testrun testrunId=ldc1313f89f60f1697012e58e externalRef=watch#1 lifecycle=live
testorama watch: finish testrunId=ldc1313f89f60f1697012e58e lifecycle=finished verdict=failed counters=passed=0 failed=1 broken=0 skipped=0 unknown=0 total=1 flaky=0
```

Drop the `-1` and the watcher keeps running — CI jobs stream results into
one live run as they appear. The `verdict=failed` here is the single
failed checkout result, no retry to rescue it.

## 5. Import an existing report from a URL

Already have an Allure report or results bundle behind an HTTP URL?
`testo upload` accepts a URL as the source — and **without a
`--testrun-ref`**: the server derives the ref from the report's executor
build identity, or assigns `UP-<8hex>` from the URL and prints it back.
Serve the fixture directory and import it:

```console
$ cd ../internal/ingest/testdata/allure2
$ python3 -m http.server 8000 &      # stand-in artifact server
$ testo upload -a http://127.0.0.1:8080 -p demo http://127.0.0.1:8000/
testorama upload: project demo (from flag or env)
testorama upload: remote import enqueued as job 599ddafede7084dd7e7b46cce8e4df0d — the server fetches http://127.0.0.1:8000/ (ref resolves during the import)
testrun lda32ac7f49378c440096ce74 (ci-tests#42) finished/passed — imported 7, deduped 0, quarantined 0
Imported as ref ci-tests#42 — reuse --testrun-ref ci-tests#42 to add further imports to the same testrun.
```

Two things happened:

- **The server fetched** — `testo upload` only enqueued a job and polled
  it; the bytes never rode the CLI. Re-runs are streaming, resumable, and
  capped (`--batch-files`, `--batch-bytes`, `--max-files`, `--max-total`,
  `--job-timeout`, `--resume` — see
  [Import from a URL](../how-to/remote-import.md)).
- **The ref resolved itself** — the fixture's `executor.json` carries
  `ci-tests#42` build identity, so the import landed on that testrun; with
  no identity in the report the server assigns `UP-<8hex>` from the URL.

> The server-side fetch runs the SSRF netguard: **private destinations
> (loopback, RFC1918) are refused by default** — the loopback example
> above needs a one-line opt-in in `testorama.toml`:
> `[imports]` `allow_private_hosts = true` (then restart the server; or
> `imports.yaml` in the config dir for a hot overlay). That is exactly the
> guard you want in production; opt in only for artifact servers you own.
> The CLI-side `--allow-private-hosts` flag is the per-invocation
> equivalent when `testo` fetches locally with `--testrun-ref`.

## 6. Read the verdicts back

No browser needed — the `test` subcommands read the same v1 API:

```console
$ testo test runs -a http://127.0.0.1:8080 -p demo
testrun      verdict  life      p/f/b/s/t  flaky  age
-------      -------  ----      ---------  -----  ---
ci-tests#42  passed   finished  2/0/0/0/2  1      0s
local#1      passed   finished  2/0/0/0/2  1      2s
watch#1      failed   finished  0/1/0/0/1  0      1s
3 of 3 test runs (counts: passed/failed/broken/skipped/total)

$ testo test cases -a http://127.0.0.1:8080 -p demo "AuthTests.user can log in" --history
flaky 0 of 1 results (0.0%) · status passed
status  case                       dur   flaky  retry  when
------  ---                        ---   -----  -----  ----
passed  AuthTests.user can log in  1.5s                308d
```

Every query command takes `--json` (the API's schema, verbatim) for jq
pipelines; `testo test results <id>` prints one result's failure message
plus the report deep-link.

## 7. Trace a requirement label

Requirements are first-class: cases link to them from the test code's own
labels, and coverage falls out. Extraction is **off by default** — a fresh
project extracts nothing until a source exists. Add one, then claim a
requirement from the code.

First, claim `REQ-42` in the fixture copy from step 3:

```console
$ cd ../demo-shop
$ python3 - <<'EOF'
import json
p = 'allure-results/00-login-passed-result.json'
d = json.load(open(p))
d['labels'].append({'name': 'requirement', 'value': 'REQ-42'})
json.dump(d, open(p, 'w'), indent=2)
EOF
```

Register the extraction source (the first API write of this tutorial —
`demo` already exists from step 3's ingest):

```console
$ curl -s -X POST http://127.0.0.1:8080/api/v1/projects/demo/requirements/sources \
    -H 'Content-Type: application/json' \
    -d '{"name":"requirements","labelName":"requirement"}'
{"data":{"id":"d7c4b8f095d80b4193acf3be04be3395","name":"requirements","labelName":"requirement","linkType":"","keyPattern":"","urlTemplate":"","enabled":true,"position":0,"origin":"project",…}}
```

Re-run the suite (any changed result touches its case — identical
re-ingest is a no-op) and the requirement materializes:

```console
$ testo run -a http://127.0.0.1:8080 -p demo -R "local#2" -- bash -c 'sleep 1'   # after bumping start/stop in the fixture copy
$ curl -s http://127.0.0.1:8080/api/v1/projects/demo/requirements
{"data":[{"id":"req9d3cc8e618d0651da6de5fc4","projectId":"demo","key":"REQ-42","title":"","description":"","status":"draft","source":"code","externalUrl":"","cases":1,"passed":1,"coveragePct":100,…}],"page":{"limit":50,"offset":0,"total":1}}
```

`key` is the label value (with a `keyPattern`, group 1 is the key —
`"keyPattern":"REQ-(\\d+)"` stores the requirement as `42` and renders
`REQ-{g1}` as its external URL). The stub is `draft`, `source=code`,
`coveragePct: 100` — one linked case, latest verdict passed. Enrich it
freely (`PATCH …/requirements/REQ-42` — edits survive re-provisioning);
drop the label from the code and re-run, and the link reconciles away on
its own. Coverage rollups, untested lists and the traceability matrix:
[Track requirements and coverage](../how-to/requirements.md).

## 8. Open the terminal dashboard

`testo tui` is a full-screen, k9s-style dashboard over the same v1 API —
verdict-colored testrun rows with live counters, a run detail with the
results table and filters, the full step tree per result:

```console
$ testo tui -a http://127.0.0.1:8080 -p demo
```

It needs an interactive terminal; piped or CI stdout gets a clear refusal
(use `testo test runs --json` for machine output):

```console
$ testo tui -a http://127.0.0.1:8080 -p demo | cat
testorama: tui: stdout is not a terminal — the dashboard needs an interactive terminal (for machine output use `testorama test runs --json`)
```

Connection flags beat env, env beats saved state (`~/.config/testorama/tui.json`
— after one session a bare `testo tui` reopens where you left off); missing
flags open the URL prompt / project picker wizard. Keys and views:
[Run the terminal dashboard](../how-to/tui-dashboard.md).

## What you saw, and what is next

One binary, one happy path: `testo init` wrote the config, `testo run`
wrapped a suite and finished the run with its exit code, `testo watch`
streamed a results directory, a URL import resolved its own testrun,
verdicts read back on the CLI, a requirement label became a coverage
row — and `testo tui` puts the whole thing in your terminal.

- All upload lanes (zip, multipart, per-result JSON, tus, live mode):
  [Upload results](../how-to/upload-results.md)
- Wire it into a pipeline in one step (`scripts/testo.sh`, the GitHub
  Action, Jenkins, GitLab): [Publish from CI](../how-to/ci-upload.md)
- URL imports at scale (streaming, resume, caps, identity):
  [Import from a URL](../how-to/remote-import.md)
- Run a realistic seeded suite: [Run the demo suite](../how-to/demo.md)
- Keep the server running for other people: [Self-host](self-host.md)
- Every env knob (DB, storage, limits): [Configure the server](../how-to/configure-server.md)
- How files are laid out and why uploads never overwrite:
  [Storage and rebuild](../explanation/storage-and-rebuild.md)
