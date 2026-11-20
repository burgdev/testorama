# dogfood-tests Specification

## Purpose
TBD - created by archiving change add-dogfood-tests. Update Purpose after archive.
## Requirements

### Requirement: Opt-in allure-go adapter for the Go suites
The Go test suites SHALL be able to emit genuine allure2 results through the
allure-go adapter behind an opt-in environment switch, such that with the
switch off test runs are indistinguishable from plain `go test` (no allure
objects, no result files), and with it on every wrapped top-level test
produces exactly one allure result whose counts therefore equal `go test`
counts.

#### Scenario: Inert by default
- **WHEN** the suite runs without `TESTORAMA_DOGFOOD=1`
- **THEN** no allure results are written, subtests are plain Go subtests,
  and assertion hooks behave like plain testify

#### Scenario: One result per test, subtests as steps
- **WHEN** a wrapped test runs with dogfooding on
- **THEN** the result's labels land as the adapter emits them for a bare
  runner call (suite empty, parentSuite = the enclosing test function's
  name, package = the import path; ingest drops the empty value and
  persists the rest), each `t.Run` subtest appears as a step with real
  start/stop timings, a subtest that failed through raw testing.T calls
  — Fatal/Goexit included — is reconciled, and a body that fails the
  outer raw *testing.T is caught by a post-run result rewrite, so the
  result never reports a false green

#### Scenario: Failures carry detail
- **WHEN** a wrapped test fails, breaks or skips through the adapter
- **THEN** the result's statusDetails carry an abridged message and an
  accumulated trace, broken stays broken (never downgraded to failed),
  and a failure recorded before a Skip is never downgraded to skipped

#### Scenario: CI context files
- **WHEN** a dogfood run finishes
- **THEN** executor.json and environment.properties are written next to the
  results, with CI context (build name/order/URL) in CI runs and a
  monotonic local fallback so external_ref derivation still resolves


### Requirement: Real-adapter drift guard
The dogfood suite SHALL validate the ingest parser against output produced
by the real allure-go library, not handcrafted fixtures: a spawned palette
of wrapped tests covering every result status must parse clean and preserve
statuses, statusDetails, uuid-to-filename pairing, timings, labels, step
nesting, attachments, containers and context-file semantics.

#### Scenario: Adapter output drifts
- **WHEN** a future allure-go release changes any consumed field shape
- **THEN** the drift guard fails in `just check` before any user upload
  hits the changed format

#### Scenario: Full status palette
- **WHEN** the palette child runs
- **THEN** at least one passed, broken and skipped result is produced,
  four failed (adapter Errorf, raw subtest Fatal/Goexit, top-level
  raw-t.Fatal, fail-then-skip precedence), and each failed result's
  trace carries its error text


### Requirement: Dogfood CI lane
A CI lane SHALL run the dogfood suite with allure output on, then exercise
the product end-to-end on itself: ephemeral loopback server with auth
disabled, batch upload of the produced results through the CLI, REST
verification that the stored testrun is finished, has the derived verdict,
and counts exactly the result files uploaded, plus a report-viewer
sanity check.

#### Scenario: Counters disagree with disk
- **WHEN** the stored testrun counters do not match the number of
  uploaded result files
- **THEN** the lane fails with a message naming all three disagreeing
  sources (upload response, REST view, disk)

#### Scenario: Local mirror
- **WHEN** a contributor runs `just dogfood-loop`
- **THEN** the identical pipeline runs locally (suite, ephemeral serve,
  upload, REST verify) and prints the report viewer URL
