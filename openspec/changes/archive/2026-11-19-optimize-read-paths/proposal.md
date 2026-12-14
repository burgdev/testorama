# Optimize the hot read paths: reports, aggregations, defects, dashboards

## Why (the owner, 2026-11-19, verbatim)

"If more schema optimizations are possible do it. Fast test report
loading as well as aggregations, defects, dashboards are important."

## What Changes

The prior audit (archive/2026-11-19-optimize-db-schema) verified the
per-run-slice index law holds. This change goes after the remaining
read-path levers at schema level, under the same laws: no functionality
drops, planner-pinned decisions, red-first N+1/query-count proofs.

1. REPORT LOADING: the report/tree paths (tree.go, the run-detail wire,
   latest-result slices) — covering/partial indexes for the hot
   test_results scans (status-lead partials for failure paths, the
   labels join), measured with EXPLAIN before/after on seeded scale.
2. AGGREGATIONS: the run totals, status counts, and the dashboard
   bucket queries (trend/stack/pie) — covering indexes or precomputed
   shapes where the planner shows heap row-loads; the labels/grouping
   joins under the grouping engine.
3. DEFECTS: the occurrence walks, signature grouping, and the counts —
   keyset/column coverage for (signature, created_at) shapes; the
   run-scoped defect-links join.
4. DASHBOARDS: the per-widget window scans (created_at DESC LIMIT) —
   verify/extend the window indexes; the favorites/templates reads.
5. THE LEDGERED ITEMS from the prior audit carried in: stop persisting
   noop rows where the anchor invariant allows; narrow the fat columns
   where the planner shows cost.

Every decision EXPLAIN-evidenced in evidence.md (both dialects where
they differ); every reshaped consumer pinned.

## Capabilities

### storage

- The hot read paths (report loading, aggregations, defects,
  dashboards) are schema-optimized with planner-pinned evidence, at
  millions-of-testruns scale.
