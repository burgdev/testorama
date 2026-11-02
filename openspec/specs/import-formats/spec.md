# import-formats Specification

## Purpose
TBD - created by archiving change add-import-formats. Update Purpose after archive.
## Requirements
### Requirement: JUnit import format

The import registry MUST classify and import JUnit XML sources
(directory, listing, archive, or single file) through the existing
ingest JUnit parser, subject to the same gates and idempotency as
allure sources.

#### Scenario: JUnit URL import

- **WHEN** a URL serving `TEST-*.xml` JUnit reports is imported
- **THEN** results enter the same batch lane as file-based JUnit
  uploads with matching counters

### Requirement: Allure 3 import formats

The import registry MUST support allure3 output where its shapes
differ from allure2: raw allure3 results and/or published allure3
reports, verified against genuine allure3 CLI output (fixtures with
recorded provenance).

#### Scenario: allure3 report import

- **WHEN** a URL serving an allure3-generated report is imported
- **THEN** tests, steps, and attachments import with the same fidelity
  guarantees as allure2 reports

