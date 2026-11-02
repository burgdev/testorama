# Import formats — allure3 and junit URL/file sources

## Why

URL import landed with allure-results + allure2-report. Real pipelines
also publish Allure 3 output and plain JUnit XML — the ingest layer
ALREADY parses JUnit files (junit.go) and the vendored viewer IS
allure3, but the importfmt registry (and thus `testo upload <URL>` and
the server pull job) cannot classify or import either.

## What Changes

- **junit format** (registry): a directory/listing/archive of `*.xml`
  JUnit reports (or a single XML) classifies and imports through the
  EXISTING internal/ingest JUnit parser — no duplicate parsing; results
  enter the same batch lane. Classification probe: XML root
  `testsuites`/`testsuite` shape.
- **allure3 formats** (registry): verify the real shapes first —
  (a) allure3 RESULTS (the allure3 CLI's raw output — distinct from
  allure2 result files), (b) an allure3 PUBLISHED report (the
  web-awesome app's own data files — the exact shapes our synthesizer
  emits; a natural fit). Fixtures from genuine `allure3` CLI output
  (PROVENANCE.md, like the allure2 fixtures); add `allure3-results`
  and/or `allure3-report` only for shapes that genuinely differ.
- Both formats ride the existing gates (attachment size, file/byte
  caps), snapshot recorder, and idempotent ingest paths.

## Capabilities

| Capability | Effect |
|---|---|
| JUnit URL import | publish JUnit XML anywhere HTTP-reachable |
| allure3 support | results + published reports from allure3 pipelines |
