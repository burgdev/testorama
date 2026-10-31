## ADDED Requirements

### Requirement: Raw bytes persisted
Every uploaded byte SHALL be stored unchanged under p/{project}/l/{launch}/raw/… and
referenced from the DB; attachments are content-addressed and deduplicated put-if-absent.

#### Scenario: Upload then inspect storage
- **WHEN** a launch with attachments is ingested
- **THEN** raw files exist under the launch prefix and identical attachments share one blob

### Requirement: Rebuildable index
`testorama rebuild` SHALL reconstruct the DB from storage ordered by raw-internal
timestamps, deterministic-first transform replay, plus newest state snapshot; CI asserts
rebuild equals steady-state incremental.

#### Scenario: Rebuild parity
- **WHEN** a fixed scenario is ingested incrementally and also rebuilt from storage
- **THEN** launch/result/case rows and aggregates are identical (golden test)

### Requirement: Disk hygiene floor
M0 SHALL ship a disk-cap alarm and manual delete; full GC/rebuild/snapshots land in
add-storage-ops (architecture §12 phasing).

#### Scenario: Disk pressure
- **WHEN** storage exceeds the configured cap ratio
- **THEN** ingest pauses with an alarm event rather than silently filling the disk
