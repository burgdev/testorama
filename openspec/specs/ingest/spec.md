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

The ingest format registry MUST parse allure2 and JUnit inputs across
local, mounted, and remote-fetched sources. Remote sources MUST classify
through the import-format registry (`allure-results`, `allure2-report`)
whose transformed output enters the same idempotent ingest pipeline; the
two registries share result identities but not sniffing logic.

#### Scenario: Malformed label tolerated

- **WHEN** a result carries a malformed label
- **THEN** ingest keeps the well-formed labels and records the rejection

#### Scenario: Imported report results enter the same pipeline

- **WHEN** results arrive via remote import instead of batch upload
- **THEN** they pass the same parsing, dedupe, and testrun-resolution
  path as batch results

### Requirement: Test run resolution and finish
Uploads MUST carry a resolvable external_ref (else 400 with guidance); project-level batch
uploads auto-finish the test run unless `?live=1`.

#### Scenario: Batch upload finishes test run
- **WHEN** a batch upload succeeds without `?live=1`
- **THEN** the test run lifecycle becomes `finished` with reason `implicit-batch`

