# Proposal: add-usage-precompute (the storage view's <500ms last mile)

## Why (owner ruling, verbatim)

> "Yrs, also do all other follow ups and improvements.."

The storage view's live aggregates floor at ~1.2s per project on SQLite
at the owner shape (304k refs) even after the index wave — the <500ms
interactive bar needs the reads precomputed, not aggregated live.

## What changes

- A usage rollup (per project, per day or per sweep: blob bytes, pinned,
  DB estimate inputs, ref counts) maintained by the daily sweep and the
  analytics snapshot jobs (the existing analytics_daily cadence is the
  natural carrier — reuse, do not invent a second scheduler).
- The storage view reads the rollup for the summary strip and per-project
  rows; live queries remain only for the just-now delta (the current
  run's uncommitted bytes) or are dropped where the staleness is
  acceptable (state clearly which).
- The 14-day trend reads the rollup directly (no per-open aggregation).
- Freshness law: the rollup's as-of stamp renders on the view ("as of
  HH:MM"); a manual refresh verb recomputes on demand.
- Acceptance: the view opens <500ms at the owner shape (measured, the
  number in the report); the rollup maintenance costs <2s per sweep at
  that shape.

## Impact

internal/ops (the rollup build + reads), internal/db (the table or
analytics_daily columns), web StorageView (the read path + freshness
stamp). No API shape change beyond the as-of field.
