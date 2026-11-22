# triage-defects Specification

## ADDED Requirements

### Requirement: Fingerprints are typed facts

Each failing result SHALL carry per-type fingerprint facts (builtin
top and bottom; plugin types registered), the defect registry SHALL
key on (project, type, hash), and the matching settings SHALL select
the active type(s) — changing them never rewrites stored facts.

#### Scenario: The anchor flip

- **WHEN** the project's matching type flips from top to bottom
- **THEN** stored fingerprints are untouched and matching uses the
  bottom facts immediately

#### Scenario: Claims cover every type

- **WHEN** a defect gains a member (confirm, confirm-into, attach,
  merge)
- **THEN** the registry claims that member's hash in EVERY stored
  type, so a later type flip keeps routing the shape to the same
  defect with no backfill

#### Scenario: The suggestion a human dismissed under one type

- **WHEN** the matching type flips away and back
- **THEN** the dismissal stays sticky on its own typed row (the live
  index keys on project, type, hash) and the same shape under another
  type is a new triage question

#### Scenario: The plugin hook is batched and async

- **WHEN** a fingerprint plugin is gated on for a project
- **THEN** its typed facts store from the async consumer's per-batch
  hook call, never inside the ingest transaction

#### Scenario: The plugin is down or hung

- **WHEN** the hook times out or errors during a batch
- **THEN** only the builtin types store that batch, matching falls
  back to the builtin rule while the hook is unavailable (logged,
  rate-limited), and recovery is automatic on the next good answer

#### Scenario: The async primary stamps once

- **WHEN** a project's matching type is a plugin type and a failure is
  ingested
- **THEN** the ingest-time stamp seeds the builtin facts and attaches
  nothing; the async consumer performs exactly one attach, under the
  plugin type

#### Scenario: Related by the alternate anchor

- **WHEN** the defect detail asks for the alternate-anchor group
- **THEN** defects whose members share this defect's members' hash
  under the other anchor (the raise chain for a top-matched defect)
  are listed read-time, mergeable states only, hidden results
  excluded

#### Scenario: Retention rides the results

- **WHEN** a result is deleted by the GC ladder
- **THEN** its typed fingerprint rows are reclaimed with it (cascade;
  no facts-specific GC exists)
