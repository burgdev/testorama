# storage spec delta: labels dictionary + content compression (add-storage-v2)

## ADDED Requirements

### Requirement: Labels stored as a project-scoped dictionary

The system SHALL store result labels as integer-keyed pairs over a
project-scoped dictionary (`label_values(project_id, kind, value)`
unique per triple, `kind` = the label name keyspace governed by
label_kinds) instead of per-result text rows. Pair reads in both
directions (result→values, value→results) SHALL be index-only
(covering) seeks: SQLite stores the pair table WITHOUT ROWID with PK
(result_rid, label_id) plus secondary (label_id, result_rid); Postgres
stores a plain pair table with the same two unique indexes.

#### Scenario: dictionary dedupe

- **WHEN** two results in one project carry the same (name, value)
- **THEN** exactly one label_values row exists and both results point
  at it through result_labels

#### Scenario: first-value tie-break parity

- **WHEN** a result carries one label name with several values and a
  surface takes the first value
- **THEN** the winner is the lowest TEXT value (byte-wise), never a
  dictionary-id order

### Requirement: test_labels compatibility view

The system SHALL expose `test_labels(lid, org_id, result_id, name,
value, created_at)` as a view over the dictionary with INSTEAD OF
INSERT/UPDATE/DELETE triggers preserving the legacy writer contract
(duplicate pairs ignored), so unmigrated readers keep working.

#### Scenario: legacy INSERT through the view

- **WHEN** a caller inserts a (result_id, name, value) pair through the
  view
- **THEN** the dictionary and pair rows appear and a duplicate insert
  is a no-op

### Requirement: steps compressed on the result row

The system SHALL store step trees zstd-compressed in steps_json and
decode them only where steps are presented (result detail) or digested
(compare body); the ingest path SHALL compress at write time and a
resumable, WAL-hygienic migration pass SHALL compress pre-existing rows.

#### Scenario: detail decode

- **WHEN** a result detail is fetched
- **THEN** the decompressed step tree is byte-identical to the JSON the
  parser produced at ingest

### Requirement: attachments_json keeps only the linking state

The system SHALL retain in attachments_json only declared attachment
refs that have no attachments row yet (matched on result_id + name);
linked refs live in the attachments table alone.

#### Scenario: link retires the ref

- **WHEN** an attachment is linked to a result
- **THEN** its declared ref is removed from that result's
  attachments_json in the same transaction and late-link scans no
  longer see it

## REMOVED Requirements

(none — the wide test_labels table's behavior is preserved through the
view; retirement of the view is a later wave once every reader is
migrated.)
