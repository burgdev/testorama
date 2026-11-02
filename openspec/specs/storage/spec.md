# storage Specification

## Purpose
TBD - created by archiving change add-core-data-plane. Update Purpose after archive.
## Requirements
### Requirement: Raw bytes persisted
Every uploaded byte SHALL be stored unchanged under p/{project}/l/{test run}/raw/… and
referenced from the DB; attachments are content-addressed and deduplicated put-if-absent.

#### Scenario: Upload then inspect storage
- **WHEN** a test run with attachments is ingested
- **THEN** raw files exist under the test run prefix and identical attachments share one blob

### Requirement: Disk hygiene floor
M0 SHALL ship a disk-cap alarm and manual delete; full GC/rebuild/snapshots land in
add-storage-ops (architecture §12 phasing).

#### Scenario: Disk pressure
- **WHEN** storage exceeds the configured cap ratio
- **THEN** ingest pauses with an alarm event rather than silently filling the disk

