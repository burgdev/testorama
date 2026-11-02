# Use the CLI (`testo`)

The `testorama testo` subcommands are the human lane over the public v1
API: one binary, no extra tooling. `testo run` wraps a whole test command
(the primary CI entry), the query family reads test runs/testcases/defects, and
the triage actions (mute, confirm, dismiss) work the same queue the web UI
shows.

Everything here also works machine-first: every command takes `--json`
(the API's own schema, passed through verbatim) and degrades fully outside
a terminal — piped output has no ANSI escapes and stays greppable, with or
without `NO_COLOR`.

## `testo run` — the primary CI entry

`testo run` mirrors Allure TestOps' `allurectl watch -- <cmd>`: it creates
a test run, watches your results directory with live uploads while the
command runs, then finishes the test run carrying the command's **exit code
and duration**. The wrapped command is opaque — uv, poetry, npm, pytest,
make, a shell script — and its environment is never touched (Testorama
never sources virtualenvs or injects toolchain variables).

```console
$ testorama testo run --api-url http://testorama:8080 --project acme \
    --testrun-ref "ci#42" --results-dir allure-results -- uv run pytest
```

- Results upload **live** while the suite runs (`--live` is the default;
  `--live=false` batches everything at the end).
- The command's stdio streams through untouched — its own output, exit
  codes and signals behave exactly as without the wrapper.
- On exit, the test run is finished with the exit code and wall duration
  recorded as the test run properties `ci.exit_code` / `ci.duration_ms`
  (filterable like any test run property, e.g. `ci.exit_code!=0`).
- **`testo run` exits with the wrapped command's exit code** (128+signal
  when it was killed), so CI gates on the suite. `SIGINT`/`SIGTERM` are
  forwarded to the command, then the tail flushes and the finish preserves
  the code; a second signal aborts the graceful wait and kills the
  command immediately. The kill timer after a first signal is
  `--grace` (default 10s) — the flush + finish after the command exits
  have their own 2-minute budget, independent of `--grace`.
- If the upload/finish flow itself fails after the command ran (server
  gone at finish time), `testo run` exits 1 with the error instead of the
  command's code. A signal during test run creation (before anything ran)
  also exits 1 with `interrupted during test run creation`.
- A CI **retry reusing the same `--testrun-ref`** is detected: results
  append to the existing test run, a `reuse` event is printed, and the
  re-uploaded `environment.properties` **supersedes** attempt 1's
  `ci.exit_code` — property filters reflect the LAST attempt.
- `--format json` prints one event object per line (`test run`, `reuse`,
  `batch`, `heartbeat`, `signal`, `finish`, `exit`) for CI logging.

Connection flags mirror `watch`/`upload` (`--api-url`, `--project`,
`--api-key`, with `TESTORAMA_*` env fallbacks); `--testrun-ref` defaults to
`run-<timestamp>`. Batch tuning (`--debounce`, `--settle`, `--batch-files`,
`--batch-wait`, `--poll`) and `--heartbeat` mirror `watch`.

## The query family

| Command | What it shows |
| --- | --- |
| `testo testruns [--filter RSQL]` | test run list with verdicts and counters |
| `testo test run <id> [--results] [--failed-only]` | one test run (plus its results) |
| `testo cases [--filter] [--flaky] [--muted]` | case list with runs/status/stats |
| `testo case <name> [--history] [--window 30d]` | one case; history + flaky share |
| `testo defects [--state …] [--category …]` | defect queues by state/category |
| `testo mute <case> --reason <text> [--until 7d]` | mute a case (expiry optional) |
| `testo unmute <case>` | lift a case's mutes |
| `testo triage [--confirm <id>] [--dismiss <id>]` | the suggestion queue + actions |
| `testo properties [--keys]` | discovered test run properties (filter building) |

Case names resolve by name, full name, stable key or id — whatever you
type. `--flaky`/`--muted` are shorthands for the equivalent RSQL
(`flaky==true`, `muted==true`); combine them with `--filter` (both AND).

```console
$ testorama testo testruns --api-url http://localhost:8080 --project demo
test runs — project demo
test run            verdict  life      p/f/b/s/t  flaky  age
nightly#42        failed   finished  2/1/0/0/3  1      4m
nightly#41        passed   finished  3/0/0/0/3  0      1d

$ testorama testo case "ShopTests.guest can check out" --history --window 7d
ShopTests.guest can check out — history 7d
flaky 1 of 12 results (8.3%) · status passed
...
```

Filters are the API's RSQL grammar — `verdict==failed`,
`current_status==broken`, `ci.exit_code!=0`, `created=ge=<epoch-ms>` — the
same expressions the web UI's filter bar produces. `testo properties` (or
`testo properties --keys`) lists the discovered keys so you can build
filters against your own CI metadata.

## Triage from the terminal

`testo triage` lists the open suggestion queue (failure-signature
aggregates and scope links). Confirm a fingerprint suggestion to create
the defect (state `known`) with the case linked and policy mutes applied;
dismiss drops it:

```console
$ testorama testo triage --api-url http://localhost:8080 --project demo
triage queue — project demo
id    kind        status  cat  sample                        occ  last
s91   fingerprint failed  product  AssertionError: cart total …  3    2h

$ testorama testo triage --confirm s91 --note "INFRA-41 infra flake"
confirmed s91
```

`testo mute`/`testo unmute` manage case mutes directly
(`--until 7d` sets the expiry; defect-driven mutes lift automatically when
the defect is fixed).

## Machine output and CI discipline

- `--json` on any query command prints **the API's JSON verbatim** — the
  schema is the public v1 API, never a CLI re-encoding, so jq pipelines
  and version pinning behave predictably. `testo test run <id> --results
  --json` prints `{"test run": …, "results": …}`, both verbatim documents.
- Non-TTY output (pipes, files, CI) is plain: no colors, no borders,
  aligned columns. `NO_COLOR` produces byte-identical output to a pipe —
  assert it in your own scripts safely.
- Exit codes: `0` success, `1` runtime failure, `2` usage error.
  `testo run` instead exits with the wrapped command's code.

## Server-side logging knobs (serve and friends)

The server and one-shot commands log through one central slog setup:

| Env | Values | Default |
| --- | --- | --- |
| `TESTORAMA_LOG_FORMAT` | `auto` \| `pretty` \| `json` | `auto` (pretty on a TTY, json otherwise) |
| `TESTORAMA_LOG_LEVEL` | `debug` \| `info` \| `warn` \| `error` | `info` |

`pretty` colors levels with the same status palette as the CLI
(passed=green, warn=amber, error=red) and honors `NO_COLOR`/`TERM=dumb`.
Collectors get structured JSON by default — no configuration needed.

## Where to go next

- [Publish from CI](ci-upload.md) — the zero-dependency curl script and
  when to prefer it over `testo run`
- [Upload results](upload-results.md) — the one-shot batch lane
- The API these commands ride: `testorama openapi`
