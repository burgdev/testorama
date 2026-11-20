# state-snapshots Specification

## Purpose
TBD - created by archiving change add-state-snapshots. Update Purpose after archive.
## Requirements

### Requirement: Versioned state snapshots
Human-entered project state SHALL be persisted as versioned JSON snapshots in the
project's blob storage (event-driven debounced + explicit export), importable into
a fresh database through schema-version transformers, with secrets excluded.

#### Scenario: Disaster recovery
- **WHEN** the DB is lost and restored via migrate → re-ingest raw → import
  latest snapshot → reconcile --repair
- **THEN** mutes, defect classifications, issue links, saved filters, pattern
  rules, and project settings are all present; keys/users must be re-created

#### Scenario: Older snapshot imports
- **WHEN** a snapshot with schema_version 1 is imported by a binary at v2
- **THEN** the v1→v2 transformer runs and import succeeds; a snapshot claiming a
  FUTURE version is rejected with a clear error
