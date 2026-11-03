# Case layer: per-case aggregates, flaky stats, reconcile, drift guard

## Why

The M1 case layer had no home (change-set review gap #2): per-case aggregates (flaky%,
duration p50/p95, last_seen), the reconcile job, and the rebuild-vs-incremental drift
guard — the substrate for triage, trends, and query fields.

## What Changes

Aggregates tables + incremental maintenance on ingest/finish, nightly reconcile job,
flaky rollup per spec 01 definition, duration stats, `case.status_changed` enrichment
(regression/recovered detection), drift metrics.

## Capabilities

### New Capabilities
- `case-layer`: aggregates, flaky stats, reconcile, drift guard
