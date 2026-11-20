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

#### Scenario: cloned retry entries do not multiply results

- **WHEN** a generated report's record carries `retries[]` entries that
  are clones of the parent attempt — same `historyId` AND same
  `start`/`stop` as the record holding the block, under fresh ids
  (generator output the owner's reports carried: 758 tests imported as
  ~4,700 results before this law)
- **THEN** the import emits exactly ONE result for the parent attempt:
  cloned entries are skipped at the retries expansion, never fetched by
  id and never converted from the block
- **AND** a REAL retry — an earlier attempt whose `start` differs —
  still lands (its own file, or the retries-block conversion on hosts
  where the file is unreachable), with its own identity and the retry
  chain intact (shared `historyId`)
- **AND** the clone read requires a non-zero shared start: two records
  with absent timing (0/0) never read as clones, because dropping a
  possible real retry is worse than counting a duplicate
