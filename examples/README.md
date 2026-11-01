# Testorama examples

Runnable example suites that double as living documentation and manual-test
fixtures. Each subdirectory is self-contained.

## python/ — pytest + allure-pytest + uv

A 13-item suite exercising the full status palette: stable passes, a
deterministic failure, a broken (unexpected exception), a skip, a seeded flaky
test with retries, a parameterized browser×user matrix (one combo failing),
and attachments of every flavor (text log, JSON, CSV, and a PNG generated with
the stdlib — no pillow).

### Run it (one command, from a fresh clone)

Prereqs: [Go](https://go.dev) 1.24+, [uv](https://docs.astral.sh/uv/), curl.

```sh
just demo-all
```

That builds the server, starts it auth-free on a loopback port (`.demo/`
state), runs `testo watch` alongside pytest so results upload LIVE while the
suite runs, finishes the launch, prints the counters, and gives you the
report-viewer URL. Expect:

```
demo: counters  passed=9 failed=2 broken=1 skipped=1 flaky=1 total=13 (verdict: failed)
demo: report viewer → http://127.0.0.1:8080/report-viewer/<launch-id>/
```

(The suite fails on purpose — that's the demo.)

### Variations

```sh
just demo-serve        # server only (reused if already running)
just demo-tests        # run pytest locally, no upload
just demo-live         # the live-upload lane alone
DEMO_SEED=7 just demo-all   # different flaky outcome (seeded RNG)
DEMO_PORT=18080 just demo-all
just demo-clean        # stop everything, wipe .demo/
```

Docs: [how-to/demo](../docs/how-to/demo.md) — troubleshooting, SSE evidence,
what the counters mean.

## Upcoming

Metric fixtures (startup-time scalars, battery series, sensor states — CSV and
JSON carriers) land with `add-metric-history`.
