# Proposal: fix-b5-tier3 — batch-transaction slimming + one SSE frame per batch

## Why

Block 5's judgment (`openspec/changes/add-fable-deep-review/block-5-evidence.md`,
findings B5-01 remaining half + B5-06) left two tier-3 items after the chunking
lane landed:

1. **B5-01(c), the tx diet.** Chunking met the ≤30s p95 writer-hold bar
   (13.7s avg per 2,000-file chunk at the 50k shape), but the FABLE-DECIDED
   correction names the **per-testcase work** as the prime suspect that made
   the unchunked 50k batch scale ~5.5× worse at 50k distinct cases than at
   9k. Every seam slimmed now compounds across every chunk of every upload.
2. **B5-06, the SSE frame flood.** A committed batch fans out one
   `result.ingested` frame per result to every matching subscriber: a 50k
   run = 50k frames against a 1,024-frame subscriber buffer and a
   4,096-row replay window ⇒ overflow → reconnect → `resume: reset`. The
   additive `batch.ingested` event (add-chunked-uploads) already carries the
   summary shape; the live layer must now emit **one frame per committed
   batch instead of one per result**.

Plus the cheap docs half of B5-09: the deployment-modes docs state the
bar-scale recommendation (Postgres at 500 runs/day × 50k results) with the
measured numbers.

## What Changes

- `internal/ingest` — the batch transaction slimming, driven by a measured
  profile at the 50k shape (named seams, before/after per-chunk writer hold
  at the same shape).
- `internal/live` — SSE frame coalescing: the tail and replay paths skip
  per-result `result.ingested` rows; `batch.ingested` is the one summary
  frame per committed batch. The outbox itself is unchanged (the triage
  consumer, notify router and tracker plane tail per-result rows directly
  from `event_outbox`); the slow-consumer buffer behavior and the replay
  window are unchanged.
- `docs/` — the deployment-modes paragraph naming the bar shape as a
  Postgres deployment (B5-09's FABLE-DECIDED half).

## evidence

- Profile + before/after probe at the 50k shape: recorded in
  `evidence.md` (per-chunk holds, total wall, SSE frame count) with the
  named seams.
- Red tests: one frame per batch (`internal/server`, `internal/live`),
  updated SSE-contract tests.
