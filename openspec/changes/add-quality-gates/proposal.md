# Quality gates: verdict policies + metric rules (both metric scopes)

## Why

User-approved gap #5, folding perf-metrics slice 2: thresholds make
verdicts actionable — fail/block policy from counters AND metrics
(per-test + run-level once add-perf-metrics lands).

## What changes

- Per-project gate POLICIES (ordered rules): verdict-count gates
  (newFails > N, knownFails > M, broken ≥ 1 …), metric gates
  (metricMax, metricMaxDeltaPercent on any key — the Allure rule set),
  duration gates (run wall > T). Evaluated at finish INSIDE the
  snapshot transaction — a gate outcome column on the run:
  passed | violated(w/ which rules) — REPORTED, never silently
  mutating the verdict; whether a violated gate CAN downgrade
  passed→failed is an explicit per-project opt-in (user decision
  recorded: default report-only).
- SSE + API + UI chip; CSV/exports carry gate outcome; notifications
  subscribe to gate events; CI feedback maps violated gates into
  check-run annotations (the block-the-merge story completes).

## Impact

- Zones: ingest finish path (evaluation seam), query/server surface,
  config, docs. Depends on add-perf-metrics for metric keys; verdict
  gates are independent.
