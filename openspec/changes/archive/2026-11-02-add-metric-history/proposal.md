# Metric history: attachment-carried metrics extracted at ingest into per-case trends

## Why

Real-device / system / integration testing measures values: app startup time, sensor
readings, memory, states. Nobody in the general test-platform space keeps their HISTORY
(Allure TestOps = test run-statistics widgets; ReportPortal = test run attributes; Allure 2's
InfluxDB export was aggregate-only). Manufacturing tools (TesterKit, TofuPilot, TESTMETRIX)
do measurements+limits+history but are niche, not Allure-native, not general. Testorama
bridges: attachment-carried metrics extracted at ingest into per-case history — the
measured-number trend for a test, sliced by any dimension, surviving raw pruning.

## What Changes

**Slice 1 (headless, no UI dependency):**
- Three carriers, one internal row format: long CSV (reserved header `metric,value`,
  auto-detected), wide CSV (`t,col1,col2,...`, declared via MIME marker
  `text/csv+metrics`, fan-out at ingest), JSON envelope(s) (`{metric, unit?,
  value|points, dims?, type?, plot?}`, declared via `application/json+metrics` or
  auto-detected by exact shape). Values: number | state (on/off/true/false) |
  string-categorical. When serving attachments to the Allure viewer or raw endpoint,
  the `+metrics` suffix is dropped (csv+metrics -> text/csv) so existing renderers
  behave exactly as before.
- Extraction at ingest as a transform hook (per-project toggle: off | auto | strict;
  default off) → metrics table at result grain (result_id, case_id, testrun_id, name,
  unit, type, value, captured_at anchored to result execution time, dims JSON).
- Series identity: case x metric x identity-dims from a per-project dim allowlist
  (default EMPTY; test run properties are cardinality landmines). Allowlist marks each dim
  identity (partitions series) vs breakdown (annotates points). Parameters already fold
  into case identity — never double-partitioned. Unit change on an existing series =
  quarantine flag, not a silent merge. Cardinality cap with drop-and-log (mirrors
  TESTORAMA_CASE_DURATION_CAP).
- Retention: scalars + per-run summaries (min/max/mean/p95/count) forever — sibling of
  case_aggregates (reduce at ingest, prune the raw); dense points stay in the blob.
  Registered in rebuild-exclusion + state-snapshot set (non-derivable after attachment
  pruning — a rebuild must not wipe metric history).
- Query API: metric registry (names/types/units per project), series query with filters
  (time window, dims, breakdown) and group_by over point context (envelope dims,
  env.* test run properties, label.* test labels, param.* — resolved via joins, no
  denormalization), chart preferences per metric (ECharts option JSON,
  auto-proposed by type: number->line, state->timeline lanes, categorical->steps, gauge;
  user options override, defaults when unset — JSON-safe subset only, no JS functions).

**Slice 2 (visual, lands with add-ui-shell):**
- Plot page in the native UI: filters (time window, dims multi-select, breakdown-by,
  status overlay), deep links (/testcases/{id}/metrics?dims=...&from=30d).
- Tier-2 Allure integration: shell-augmentation script (rides the existing nonce
  injection in shell.go — vendored viewer stays byte-identical) detects metric
  attachments in the embedded viewer and injects a same-origin mini-plot iframe
  (CSP frame-src 'self') + "Open series" deep link. Survives attachment pruning (reads
  the metrics table, not the blob).
- v2 (recorded, out of scope): chart-spec-as-attachment (travels with tests, renders
  standalone anywhere), "open original" buttons on image attachments via the same
  augmentation.

## Capabilities

### New Capabilities
- `metric-history`: attachment-carried metrics extracted to per-case history with
  dimension model, chart preferences, and query API
