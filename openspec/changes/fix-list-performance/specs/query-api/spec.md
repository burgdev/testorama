# query-api Specification

## ADDED Requirements

### Requirement: The runs list batches the live badge enrich

GET /projects/{p}/testruns SHALL enrich a page's
`knownFailsResolvedSince` badges with ONE batched read over the page's
finished runs (a single query computing every row's count, grouped per
run), not one query per row. The batched read's semantics SHALL be
identical to the single-run badge (the same open/closed defect state
sets, the same per-run project and finish-snapshot boundary — each
row's badge computed in ITS project, virtual pages included). A
batch-level query error SHALL fall back to the per-row reads (the
additive-badge posture: one bad read logs and skips badges; the rows
always serve).

Rationale (fix-list-performance F2, fable review PG-3): the per-row
enrich is an N+1 over the page — ≤51 queries per request; on Postgres
at a 50k-result run the per-row badge query seq-scans test_results
(347–625ms per page measured, the review's PG-3). One batched query
collapses the round trips and scans the page's failing results once.

#### Scenario: One query for the page

- **WHEN** a page of finished runs is listed
- **THEN** every row's `knownFailsResolvedSince` comes from a single
  batched query whose counts equal the per-row badge's counts for the
  same rows (pinned by a parity test across defect states and link
  levels)

#### Scenario: The batch degrades to per-row on error

- **WHEN** the batched read fails at the query level
- **THEN** the enrich falls back to per-row reads, a failed per-row
  read omits only that row's badge, and the page still serves

#### Scenario: Live runs stay untouched

- **WHEN** the page contains live runs (no finish snapshot)
- **THEN** they are excluded from the batch and carry no badge, as
  before
