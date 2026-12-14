## Context

Spec 01 (flaky rollup definition, status_changed kinds), 03 (aggregate drift guard, golden
test), 04 (case fields flaky/duration_p50/p95). Cases themselves are created in
add-core-data-plane; this change adds the *aggregation* layer.

## Goals / Non-Goals

**Goals:** spec-exact flaky%; reconcile recomputes and reports drift; regression/recovered
detection feeding events; everything rebuild-stable.
**Non-Goals:** case merge/split UI, test plans, manual runs.

## Decisions

Windowed rollups (30 launches / 90 d default, per project); reconcile = full recompute +
diff report + metric; drift beyond epsilon warns (never silently rewrites).
