# observability Specification

## Purpose
TBD - created by archiving change add-observability. Update Purpose after archive.
## Requirements

### Requirement: Product metrics endpoint
/metrics SHALL expose ingest/test run/system series with cardinality caps and require a
global scrape token or admin scope — never a project-scoped key.

#### Scenario: Project key denied
- **WHEN** a project-scoped key requests /metrics
- **THEN** the request is denied (cross-project series leak prevented)


### Requirement: Health endpoints
The server SHALL expose /healthz (liveness) and /readyz (readiness: db ping, storage HEAD,
config valid, migrations current); readiness never writes to storage.

#### Scenario: Storage down
- **WHEN** the storage backend is unreachable
- **THEN** /readyz fails with a reason code while /healthz stays green


### Requirement: Ingest counters count committed work
The ingest metric series SHALL count committed work, not attempts:
`testorama_ingest_results_total` increments only after a batch's write
transaction commits (a rolled-back attempt adds zero), and
`testorama_ingest_batch_duration_seconds` observes committed batches only.
Every batch attempt — committed, rolled back, or rejected — SHALL be
counted on
`testorama_ingest_batches_total{project, outcome=committed|rolled_back|rejected}`,
and the write-transaction hold window SHALL be observed on
`testorama_ingest_writer_hold_seconds{project}` so instance sizing reads
the writer-occupancy number the performance bar judges (the B5-01
acceptance metric as a scraped series). `testorama_ingest_uploads_total`
keeps its attempt-plane `{ok|rejected}` semantics, disambiguated by the
batches counter.

#### Scenario: A rolled-back batch adds zero results
- **WHEN** a batch parses 2,000 results but its write transaction rolls
  back (client timeout, lock contention past the retry budget)
- **THEN** `ingest_results_total` for the project is unchanged,
  `batch_duration` gains no sample, and `ingest_batches_total` counts
  exactly one `rolled_back`

#### Scenario: A committed batch counts once, after commit
- **WHEN** a batch commits on its second busy-retry attempt
- **THEN** its results are counted exactly once (post-commit), the
  batch counts one `committed`, and `writer_hold_seconds` observed the
  retry seam's wall window
