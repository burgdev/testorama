# Performance metrics: Allure 3 perf files, run-anchored metrics, trends (slice 2: gate rules)

## Why

Allure Report 3 collects RUN-LEVEL performance measurements from the
results directory (allurereport.org/docs/performance-metrics/): files
`*-perf.json` / `performance.json`, each a JSON array of
`{id, key, value, start, stop}` (id = the measured object — a page, an
endpoint, stable across runs; key = the metric name; strict parse —
missing fields or non-numeric value are ignored, never fatal).
Aggregations per key, average-per-key saved into run history (Delta/
Trend), config groups/title/unit/better(lower|higher), and quality-gate
rules (metricMax, metricMaxDeltaPercent) that can fail the run.

Testorama's metrics are result-anchored only (metric_rows hang off a
result→case via metrics attachments). Perf files ride in as ignored
files today. The models are the same measurement shape — one anchoring
generalization makes them ours. (User decision 2026-11.)

## What changes (slice 1 — ingest + run anchoring + surfaced trends)

### Ingest (every family: results dirs, archives, streams)

- Recognize `*-perf.json` and `performance.json` next to result files;
  parse strictly per the doc (ignore malformed entries, record counts);
  non-fatal, counted in the import report (the ignored/quarantine
  conventions decide nothing new here).
- Each measurement becomes a metric row with `result_id`/`case_id` NULL
  and identity = the file's `id`; key → name; value; start/stop stored.
- Idempotency: same rules as existing metric rows (content-dedupe,
  re-import no-op). Vocabulary: testrun/testcase (a run-level metric is
  "testrun-scoped", never "global run").

### Model generalization

- metric_rows: allow run-anchored rows (nullable result/case + identity
  column reused for the measured-object id). Migration is additive.
- metric_run_summaries generalize from per-case to per-(scope, identity,
  name): run-level rows summarize as average-per-key-per-run — exactly
  what Allure saves into history — so Delta/Trend and the existing
  charts/history queries cover both scopes with no fork.

### Config parity + surfacing

- Metric config gains `better` (lower|higher; additive — title/unit
  already exist); group rendering is UI-side (web slice later).
- Query/API: run-level metrics on the testrun surface (list of keys with
  latest values + deltas vs previous runs); RSQL filters on the testruns
  list (`metrics.page.load.max` style queries stay slice-2-adjacent).
- CLI: `testorama test runs --json` rows may carry metric summaries
  (additive fields).

## Slice 2 (later, one feature for BOTH scopes): metric quality gates

- Rules per key: max absolute, max delta % vs previous run (the `better`
  direction decides "worse"); violated rule → the run's finish carries a
  gate outcome (reported, not silently failing — a run verdict change is
  a separate user decision).

## Impact

- Zones: internal/importfmt (file recognition in every format walk —
  COORDINATES with add-requirements-traceability's ingest edits; this
  change queues BEHIND it), internal/metrics (parse/extract/summaries),
  internal/db (additive migration), internal/query (surface), docs.
  UI = later web slice.
