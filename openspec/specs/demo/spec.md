# demo Specification

## Purpose
TBD - created by archiving change add-demo-examples. Update Purpose after archive.
## Requirements

### Requirement: Runnable example suite
The repo SHALL contain `examples/demo/tests/python` (uv + pytest +
allure-pytest) producing all result statuses
(passed/failed/broken/skipped/flaky-with-retries), parameterized tests,
and text, JSON, CSV, and PNG attachments, plus `just demo-*` targets
that start the server, run the suite with live upload, finish the test
run, and verify it is queryable — one command (`just demo all`) from
clean clone to finished testrun. (Owner ruling, 2026-11-09, verbatim:
'This should all be in the demo app / Examples/demo/tests/python' —
the suite lives in the demo app tree at examples/demo/tests/python,
moved from examples/python/; the sibling suites and the demo app's
reference config follow under examples/demo/ — see the examples
capability delta in this change.)

#### Scenario: One-command demo
- **WHEN** a user runs `just demo all` on a fresh clone with uv installed
- **THEN** a local server starts, the suite runs with live upload via the agent, the test run
  finishes, and the printed counters match the pytest summary (pass+fail+skip counts)

#### Scenario: Full palette visible
- **WHEN** the demo test run is opened in the report viewer
- **THEN** passed, failed, broken, skipped, and flaky-with-retry results are present, with
  attachments renderable on at least one result of each of text, JSON, CSV, and PNG
