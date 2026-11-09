# Run the demo suite

A five-minute tour from clean clone to a live, queryable test run — no test
suite of your own required. The demo wraps `examples/demo/tests/python`, a
small pytest + [allure-pytest](https://pypi.org/project/allure-pytest/)
suite that exercises **every result status** (passed, failed, broken, skipped,
flaky-with-retries), parameterized tests, and attachments of every type —
then streams it into a local Testorama server through the live agent.

## Prerequisites

- **Go 1.24+** — builds the server and agent (one binary).
- **[uv](https://docs.astral.sh/uv/getting-started/installation/)** — runs
  the example suite (`curl -LsSf https://astral.sh/uv/install.sh | sh`, or
  `pipx install uv`).

Nothing else: the demo server is auth-free on loopback, uses SQLite + a
local data directory under `.demo/`, and the Python deps are pinned in
`examples/demo/tests/python/uv.lock`.

## One command

```console
$ just demo all
```

That recipe composes the same steps you would run by hand:

| Target | What it does |
|---|---|
| `just demo serve` | Builds `./cmd/testorama` and starts it in the background: `TESTORAMA_ADDR=127.0.0.1:8670`, `TESTORAMA_AUTH=none`, SQLite + fs storage under `.demo/`. Log: `.demo/serve.log`. |
| `just demo live` | Starts `testorama watch` watching `examples/demo/tests/python/.allure-results`, runs the suite (`uv sync` + `uv run pytest`), then signals the watcher to flush and finish the testrun. |
| `just demo all` | `demo-live` plus a counter check via the query API, a sample of the live SSE stream, and the report-viewer URL. |
| `just demo tests` | Just the suite, local only — no server, no upload. Exits non-zero (the failures are shipped on purpose). |
| `just demo clean` | Stops server/agent and deletes `.demo/` and the results dir. |

The demo port defaults to 8670; override with `DEMO_PORT=18080 just demo all`.

## Rebuilding and migrations

The server **migrates the database automatically at every boot** — there is
no separate step to forget. `just demo rebuild` (or `restart`) stops the
server, rebuilds the binary + web bundle, and starts it again; the new boot
applies any new migrations to `.demo/testorama.db`.

To run migrations explicitly (e.g. against a copied database, or before a
manual `serve`):

```console
$ ./.demo/testorama migrate
```

**If you ever see `SQL logic error: no such column: …` on detail loads**,
the running binary and the database are from different tree states — the
binary references a column whose migration is not in the tree it was built
from. This happens when building a worktree with uncommitted in-flight
changes. Fix: rebuild from a clean committed state (`git stash` or
`git archive HEAD`), or run `testorama migrate` from a binary whose tree
contains the migration.

## What you should see

The pytest run ends with a summary like:

```text
=============== 3 failed, 9 passed, 1 skipped, 1 rerun in 0.05s ===============
```

— 13 test items in total: three stable passes, one deliberate assertion
failure (`test_checkout_total_is_summed`), one broken test raising a
`RuntimeError` (`test_payment_gateway_is_reachable`), one skip
(`test_preview_dashboard`, behind `DEMO_ENABLE_PREVIEW`), one flaky test
retried by pytest-rerunfailures (`test_search_index_is_fresh`), and the
2 browsers × 3 users matrix (`test_login_matrix`) with exactly one
failing combo (firefox × bob).

Right after, `demo-all` prints the test run state from the query API:

```text
demo: test run l… → finished
demo: counters  passed=9 failed=2 broken=1 skipped=1 flaky=1 total=13 (verdict: failed)
demo: SSE sample (first frames, .demo/sse.log):
: connected
id: …
event: project.created
…
demo: report viewer → http://127.0.0.1:8670/testruns/l…/
```

The counters match the pytest summary once you account for the status
vocabularies: pytest's **3 failed** is Testorama's **2 failed + 1 broken**
(allure-pytest separates assertion failures from unexpected exceptions),
and **flaky=1** appears when the flaky test struck once and a rerun passed
(its failed attempt and passing attempt are one case with a retry chain —
open the test in the viewer to see the retries).

Open the report-viewer URL in a browser (the demo server serves it without
a key — auth-free mode is loopback-only by design and the server refuses
to start with `TESTORAMA_AUTH=none` on a non-loopback bind). You should
find:

- all four statuses on the suite's tests, with severity/epic/story labels,
- the flaky test carrying its retry chain,
- attachments renderable on at least one result of each type: a text log
  (`checkout-debug.log`), a JSON body (`search-response.json`), a CSV
  export (`cart-export.csv`), and a PNG "screenshot" encoded by a
  ~25-line stdlib-only PNG writer in `examples/demo/tests/python/demo_png.py`,
- test run properties from `environment.properties` (Python version,
  platform, seed) written by the session fixture in `conftest.py`.

The watcher log (`.demo/agent.log`) shows the live protocol end to end:
test run create, batch uploads with per-batch counters, and the explicit
finish.

## Metrics history

The demo suite exercises Testorama's metric-history lane (see
[Collect metric history](metrics.md)): the login test reports `boot_ms` (a
scalar via the long-CSV helper), the search test streams `battery_v` (a
dense wide CSV declared `text/csv+metrics`), and the cart test sends a
JSON envelope (`app_state`, declared `application/json+metrics`). The
producing tests carry a `metrics` tag and `@allure.label("env", …)` so
grouped charts are demoable, and `environment.properties` ships
`serial_number` — group by `env.serial_number` or `label.env` and get real
buckets.

Extraction is **off by default**; flip the demo project's toggle once the
server is up (the `demo-serve` step leaves it running):

```console
$ curl -X PUT http://127.0.0.1:8670/api/v1/projects/demo/metrics/settings \
    -H 'Content-Type: application/json' \
    -d '{"mode": "auto", "dims": [{"key": "device", "class": "identity"}]}'
$ just demo live        # or demo-all for the full tour
```

Then query the trend and the per-run summaries:

```console
$ curl -s 'http://127.0.0.1:8670/api/v1/projects/demo/metrics/series?name=boot_ms&group_by=env.serial_number'
$ curl -s http://127.0.0.1:8670/api/v1/projects/demo/metrics
```

The registry lists all three carriers' metrics (`boot_ms` scalar number,
`battery_v` dense series with p95 summaries, `app_state` state); the plot
page lands with the native UI (slice 2) — the API is the slice-1 surface.
In the report viewer the metric attachments render as ordinary CSV/JSON
(the `+metrics` marker is dropped at the serving boundary).

## Deterministic runs: DEMO_SEED

The flaky test draws from a session RNG (`random.random() < 0.3`). Set
`DEMO_SEED` to pin the whole run (the just demo targets default it to `3`, so `just demo all` out of the box is deterministic — override or unset it for random runs) — same draws, same order, same retry
sequence — which makes the demo snapshot-stable:

```console
$ DEMO_SEED=3 just demo all      # strike on attempt 1, pass on the rerun
```

Any integer works; a non-integer fails the run with a clear message. With
a seed chosen so the first attempt strikes, the counters above are
byte-for-byte reproducible.

## Troubleshooting

**Port busy** — `demo: server did not become ready` and `.demo/serve.log`
ends with `address already in use`. Something else owns 8080:
`DEMO_PORT=18080 just demo all` picks another port (the viewer URL and
agent follow automatically).

**Stale `.demo/` state** — a leftover server from an earlier run, or a
half-finished test run after a crash: `just demo clean` removes
`.demo/` (server state, SQLite, logs) and the results dir, then re-run.
`demo-serve` itself is idempotent — if a server from this `.demo/` is
already alive it reuses it.

**Counters read zero** — the test run finished before any batch uploaded.
The watcher uploads on a debounce (~500 ms quiet); `demo-live` waits for
the first batch before finishing the test run, so re-running `just
demo-live` fixes it. Check `.demo/agent.log` for `batch … counters=…`
lines.

**pytest exit code 1 from `just demo tests`** — expected: the suite ships
failures on purpose. `demo-tests` propagates the exit code because it is
a test command; `demo-live`/`demo-all` tolerate it.

**`uv: command not found`** — install uv (see Prerequisites), or run the
suite with your own pytest ≥ 8: the deps are pytest, allure-pytest, and
pytest-rerunfailures.

## Where the pieces live

- `examples/demo/tests/python/` — the suite: `test_demo.py` (all statuses,
  matrix, attachments, labels), `conftest.py` (`environment.properties`
  fixture, seeded RNG), `demo_png.py` (stdlib PNG writer),
  `pyproject.toml` + `uv.lock` (pinned deps, `--alluredir=.allure-results`
  wired in `[tool.pytest.ini_options]`). The demo app's reference config
  is `examples/demo/testorama.toml`.
- `justfile` `### demo ###` section — the orchestration targets.
- The test run uploads through the agent lane described in
  [Publish from CI](ci-upload.md); the ingest semantics (idempotency,
  retry chains) are in the [ingest spec](../explanation/specs/02-ingest.md).
