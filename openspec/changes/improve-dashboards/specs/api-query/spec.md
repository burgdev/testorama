# api-query Specification (delta)

## ADDED Requirements

### Requirement: The badge batch probes resolved defects first

The runs list's batched badge read (`knownFailsResolvedSince`) SHALL first answer one probe per project of the page: whether any defect of that project sits in a resolved state (`fixed`, `verified`, `invalid`) with its resolution time after the oldest `finished_at` among that project's runs on the page. When no defect does, every badge of the page SHALL be zero and the batch SHALL NOT read `test_results`. When some defect does, the batch SHALL drive from those defects' occurrences and case links into the page's failing results, and its counts SHALL equal the single-run badge's for every row (the same state sets, the strict `>` on the finish snapshot, the per-run project boundary). The OpenAPI text of the runs list's `top` parameter SHALL read "each group's newest N runs in the counters".

#### Scenario: A project without resolved defects

- **WHEN** a page of finished runs belongs to a project whose defects are all open
- **THEN** the batch answers zero badges from the probe alone and no query of the batch reads `test_results`

#### Scenario: A defect resolved after a finish

- **WHEN** a defect closes after one run of the page finished and the run's failing result links to it
- **THEN** the batch reports that run's badge exactly as the single-run badge does

#### Scenario: The boundary stays strict

- **WHEN** a defect's resolution time equals a run's `finished_at`
- **THEN** that run's badge is zero, in the batch and in the single-run badge alike
