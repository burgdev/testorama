# Design: fix-b5-tier3

## The probe (both halves' evidence)

Two probe layers, both throwaway (gitignored under `.review/`):

- **Server probe** (`.review/tier3-probe.sh`, the throwaway-server pattern):
  fresh sqlite+fs server, 50,000 distinct-case results (the judgment's Run B
  shape — `block5-gen-results.mjs`, 6 labels, 3 steps, failure message+trace,
  1 attachment per 8), one `testo upload --results-dir` with default chunking
  (2,000 files/chunk). Captures: total wall, the
  `testorama_ingest_writer_hold_seconds` histogram, and a concurrent SSE
  subscriber's frame counts by event type.
- **Go probe** (`internal/ingest/commit_probe_test.go`, env-gated
  `TESTORAMA_TIER3_PROBE=1`): the same shape driven through `IngestBatch`
  directly against a file-backed SQLite DB — per-chunk commit walls printed
  per chunk, p50/p95/max summary, and `-cpuprofile` support for the named
  seams.

The gate is a measured per-chunk hold reduction at the same shape; every gain
compounds across chunks.

## B5-06: one frame per committed batch

The coalescing lives in the SSE plane only — `internal/live`:

- `manager.tail` and `Replay` skip `result.ingested` rows (SQL-level
  `event_type <> 'result.ingested'`, so one poll can leap past a 50k-row
  burst instead of paging 1,000 rows per 200ms).
- `batch.ingested` (one per committed batch, additive lane) is the summary
  frame; `testrun.progress` (view-only, ≤1/s per run) keeps ticking counters.
- The outbox is unchanged: per-result rows stay for the tailer consumers
  that read `event_outbox` directly (triage consumer, notify router, tracker
  plane), and the 4,096-row replay window is unchanged per the dispatch.

Consumers: the web report view already refreshes on `testrun.progress` OR
`result.ingested` and debounces true-ups; `batch.ingested` falls through the
live store's default fan-out branch. The web arrivals feed loses per-result
lines (a web-zone follow-up can key off `batch.ingested`); the TUI keys
counters off `testrun.progress`/lifecycle frames.

## The slimming (seams named by the profile)

Profiled at the 50k shape (see evidence.md); the slimming lands on the top
1-2 measured seams — candidates from the code read:

- per-result `event_outbox` INSERTs with a correlated
  `(SELECT org_id FROM projects …)` subquery per row (hoistable to one
  lookup per batch);
- per-distinct-case work: `ensureCase` (SELECT+INSERT+first_seen event),
  `latestResultForCase`, case-layer `Maintain` (per-case compute query +
  aggregate read + upsert), requirements reconcile;
- the per-batch full-run `recountTx` scan (O(run rows) per chunk — the
  quadratic term across chunks).

## B5-09 docs half

A paragraph in the deployment-modes docs: the bar shape (500 runs/day ×
50k results/run) is a Postgres deployment; SQLite is the small/medium
default — with the measured numbers (~4.4KB/result on SQLite, the
single-writer hold class).
