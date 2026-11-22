# python/ — the demo suite (pytest + allure-pytest + uv)

Runner #1 of the [example gallery](../../../README.md) and the engine of the
demo tour: `just demo all` runs this suite live against a local server
([the demo runbook](../../../../DEVELOPMENT.md#run-the-demo-suite)).

A 13-item suite exercising the full status palette: stable passes, a
deterministic failure, a broken (unexpected exception), a skip, a
seeded flaky test with retries, a parameterized browser×user matrix
(one combo failing), and attachments of every flavor (text log, JSON,
CSV, and a PNG generated with the stdlib — no pillow). Together with
`test_step_tree.py` (the steps-view generator: 10-level hierarchies,
large multi-level class setup/teardowns, first-only shared fixtures,
5 items) a full run expects
`12 passed, 3 failed, 2 broken, 1 skipped (+1 flaky) — total 18`; the
suite exits non-zero **on purpose** — the failure palette is the demo.

## Run it

```sh
just demo all              # server + live upload + report viewer URL
just demo tests            # local only: cd examples/demo/tests/python && uv run pytest
DEMO_SEED=7 just demo all  # a different flaky outcome (seeded RNG)
```

Results land in `.allure-results/` (gitignored).

## Files

- `test_demo.py` — the palette (the header comment documents every
  counter the report viewer should show)
- `test_random.py` — the seeded-RNG smoke test
- `conftest.py` — the adapter compensations: per-variant `testCaseId`
  for parameterized tests (so the matrix does not collapse into one
  case), chronological retry upload order, container stages folded
  into result files (the report-styles carrier), and
  `environment.properties` for the run properties surface
- `demo_png.py` — a stdlib PNG encoder (screenshots without pillow)
- `pyproject.toml` + `uv.lock` — pinned deps (`uv sync`)

## Metric fixtures (upcoming)

Metric fixtures (startup-time scalars, battery series, sensor states —
CSV and JSON carriers) land with `add-metric-history`. The producers
already exercise all three metric carriers in this suite (long CSV via
the `allure_metrics` helper, wide CSV declared `text/csv+metrics`, JSON
envelope declared `application/json+metrics` — see
[the dashboards guide](../../../../docs/guides/dashboards.md)).
