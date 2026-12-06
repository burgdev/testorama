# api-query Specification (delta)

## MODIFIED Requirements

### Requirement: The runs list batches the live badge enrich

GET /projects/{p}/testruns SHALL enrich a page's `knownFailsResolvedSince` badges with ONE probe per project of the page (whether any defect of that project sits resolved with its close time (the single-run badge's: `fixed_at`, else `verified_at`, else `updated_at`) after the oldest `finished_at` among that project's finished runs on the page) and then, for the projects the probe answers some, ONE batched read over their finished runs (a single query computing every row's count, grouped per-run), never one query per row while a batch succeeds. The batched read's semantics SHALL be identical to the single-run badge (the same open/closed defect state sets, the same per-run project and finish-snapshot boundary: each row's badge computed in ITS project, virtual pages included; a failing result counts once however many qualifying defects link it). A probe-level or batch-level query error SHALL fall back to the per-row reads (the additive-badge posture: one bad read logs and skips badges; the rows always serve).

Rationale (fix-list-performance F2, fable review PG-3): the per-row enrich is an N+1 over the page, ≤51 queries per request; on Postgres at a 50k-result run the per-row badge query seq-scans test_results (347–625ms per page measured). One probe plus one batched query collapses the round trips and scans the page's failing results only when a resolved defect can produce a badge.

#### Scenario: One batch for the page

- **WHEN** a page of finished runs is listed whose projects each hold a defect resolved after their oldest finish
- **THEN** every row's `knownFailsResolvedSince` comes from the probe and a single batched query whose counts equal the per-row badge's counts for the same rows (pinned by a parity test across defect states and link levels)

#### Scenario: The batch degrades to per-row on error

- **WHEN** the probe or the batched read fails at the query level
- **THEN** the enrich falls back to per-row reads, a failed per-row read omits only that row's badge, and the page still serves

#### Scenario: Live runs stay untouched

- **WHEN** the page contains live runs (no finish snapshot)
- **THEN** they are excluded from the probe and the batch and carry no badge, as before

## ADDED Requirements

### Requirement: The badge batch probes resolved defects first

The runs list's batched badge read (`knownFailsResolvedSince`) SHALL first answer one probe per project of the page: whether any defect of that project sits in a resolved state (`fixed`, `verified`, `invalid`) with its close time (the single-run badge's: `fixed_at`, else `verified_at`, else `updated_at`) after the oldest `finished_at` among that project's runs on the page. When no defect does, every badge of the page SHALL be zero and the batch SHALL NOT read `test_results`. When some defect does, the batch SHALL drive from those defects' occurrences and case links into the page's failing results, and its counts SHALL equal the single-run badge's for every row (the same state sets, the strict `>` on the finish snapshot, the per-run project boundary). The OpenAPI text of the runs list's `top` parameter SHALL read "each group's newest N runs in the counters", the document SHALL describe `CountBucket.parts`, `WidgetDisplay.form` and `DashboardDoc.groupBy`, and `api/openapi-v1.json` SHALL be regenerated to match.

#### Scenario: A project without resolved defects

- **WHEN** a page of finished runs belongs to a project whose defects are all open
- **THEN** the batch answers zero badges from the probe alone and no query of the batch reads `test_results`

#### Scenario: A defect resolved after a finish

- **WHEN** a defect closes after one run of the page finished and the run's failing result links to it
- **THEN** the batch reports that run's badge exactly as the single-run badge does

#### Scenario: The boundary stays strict

- **WHEN** a defect's resolution time equals a run's `finished_at`
- **THEN** that run's badge is zero, in the batch and in the single-run badge alike
