# ingest Specification — DELTA for fix-b5-tier3

## ADDED Requirements

### Requirement: Batch retry-chain seeding is O(distinct cases), not O(run rows)

The batch transaction's per-case retry-chain seeding (each new result's
`retry_of` pointing at the case's current latest result in the same
testrun) SHALL be resolved with queries whose cost is bounded by the
batch's distinct cases — batched IN-list lookups on the case index —
never with a per-case probe whose plan walks the run's accumulated
result rows. At the 50k-result / 50k-distinct-case shape the per-case
probe was 90.3% of ingest CPU and made chunk holds grow linearly with
run size (8.7 s → 79 s per 2,000-file chunk); the batched seeding
holds the per-chunk cost flat (~9 s) whatever the run's size.

Rationale (Block 5 B5-01c, the FABLE-DECIDED correction): the
per-testcase fan is the prime suspect behind the unchunked 50k batch's
~5.5× blowup at 50k distinct cases vs 9k; every seam slimmed compounds
across every chunk of every upload.

#### Scenario: A chunked 50k run holds a flat per-chunk budget

- **WHEN** 50,000 distinct-case results upload in 2,000-file chunks
  against one testrun
- **THEN** each chunk's write-transaction cost stays bounded by the
  chunk (no term growing with the run's accumulated rows), and the
  p95 writer hold per chunk stays well under the 30 s bar

#### Scenario: Retry semantics are unchanged

- **WHEN** a batch carries a case that already has results in the
  testrun
- **THEN** the new result's `retry_of` points at the case's current
  latest visible result and that row loses `is_latest`, exactly as
  the per-case probe resolved it (the `is_latest` flag is the
  visible-chain law's marker — a hidden row never becomes the retry
  target)
