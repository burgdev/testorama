# ingest Specification

## Purpose
TBD - created by archiving change add-core-data-plane. Update Purpose after archive.
## Requirements
### Requirement: Idempotent ingest
Uploads SHALL be idempotent per (test run, filename) + content hash; changed content for the
same filename stores a new immutable raw version without double counting.

#### Scenario: Re-upload identical batch
- **WHEN** the same results directory is uploaded twice to the same test run
- **THEN** counters are unchanged and the second response reports no-op per file

### Requirement: Format registry with allure2 and JUnit
The ingest pipeline SHALL accept allure2 directories and JUnit XML (PoC dialect tolerance),
normalize to the canonical model, and record normalizer version per result.

#### Scenario: Malformed label tolerated
- **WHEN** a result JSON contains a label without a value
- **THEN** that label is skipped, the result ingests, nothing fails with 5xx

### Requirement: Test run resolution and finish
Uploads MUST carry a resolvable external_ref (else 400 with guidance); project-level batch
uploads auto-finish the test run unless `?live=1`.

#### Scenario: Batch upload finishes test run
- **WHEN** a batch upload succeeds without `?live=1`
- **THEN** the test run lifecycle becomes `finished` with reason `implicit-batch`

