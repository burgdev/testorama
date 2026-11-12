# ingest spec delta: dictionary-resolved failure texts at insert (add-message-search)

## MODIFIED Requirements

### Requirement: The result writer resolves failure texts through the dictionaries

The ingest write path SHALL resolve every non-empty result
message/trace to its dictionary hash at insert time — sha256 of the
text in Go, `INSERT … ON CONFLICT (hash) DO NOTHING` into the
dictionary with no read-back — and write `message_id`/`trace_id`
alongside the raw columns (dual-write). A batch-local memo SHALL
collapse the per-report repeats (the specimen: 802 results over 145
distinct texts attempt at most 145 dictionary inserts per dictionary),
and the dictionary insert SHALL share the batch transaction (a
dictionary failure rolls back with the batch, exactly like a label
insert). Empty texts write '' ids and never touch the dictionary. On
SQLite the dictionary insert SHALL keep the FTS index in sync through
the dictionary's own triggers (the writer never touches the FTS
tables).

#### Scenario: dedupe within a report

- **WHEN** one upload batch carries 802 failed results over 145
  distinct messages
- **THEN** the messages dictionary gains exactly 145 rows and every
  result row carries the matching message_id

#### Scenario: same text across runs

- **WHEN** a later run repeats a message an earlier run already stored
- **THEN** the dictionary insert conflicts away and both runs' results
  reference the one row
