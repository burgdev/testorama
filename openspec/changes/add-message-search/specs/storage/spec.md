# storage spec delta: the message/trace dictionaries + full-text search (add-message-search)

## ADDED Requirements

### Requirement: Failure texts live in content-addressed dictionaries

The system SHALL store result failure texts deduplicated through
content-addressed dictionaries — `messages(hash, text)` and
`traces(hash, text)` with hash = sha256 hex of the text — with
`test_results.message_id` / `trace_id` carrying the referencing hash
('' when the text is empty). The raw `message` / `trace` columns SHALL
be dual-written until every reader migrates (their retirement is a
follow-up change). Dictionary writes SHALL be idempotent
(`INSERT … ON CONFLICT (hash) DO NOTHING`); because the key is
computable from the content, the write path SHALL NOT read the
dictionary back to resolve an id.

#### Scenario: the specimen ratio

- **WHEN** a report carries 802 failed results whose messages collapse
  to 145 distinct texts
- **THEN** the messages dictionary holds exactly 145 rows and each
  result row's message_id is the sha256 of its message

#### Scenario: idempotent re-ingest

- **WHEN** the same upload batch is retried
- **THEN** dictionary inserts conflict away and result ids resolve to
  the same hashes with no new dictionary rows

### Requirement: Existing rows are backfilled chunked and resumable

Pre-existing `test_results` rows SHALL have their dictionaries filled
and `message_id`/`trace_id` set by a chunked Go pass at Migrate —
keyset chunks over `(created_at, rid)` in bounded transactions, the
storage_meta cursor (`message_search_backfill`) advancing inside each
chunk's transaction, one `pending | <created_at>:<rid> | done` marker.
An interrupted pass SHALL resume at the next boot without rescanning
or skipping; a completed pass SHALL be a one-read no-op; rows born
with ids SHALL pass through untouched.

#### Scenario: crash mid-pass

- **WHEN** the process dies after chunk N committed
- **THEN** the next boot resumes at chunk N+1's cursor and the final
  state is byte-identical to an uninterrupted pass

### Requirement: The SQLite full-text index covers the dictionary only

On SQLite the dictionaries SHALL carry FTS5 external-content indexes
(`messages_fts` / `traces_fts`, content = the dictionary,
content_rowid = the dictionary rowid, unicode61 tokenization) kept in
sync by AFTER INSERT/UPDATE/DELETE triggers on the dictionary tables.
No writer SHALL touch the FTS tables directly; the index SHALL never
index result rows or duplicate dictionary text. On Postgres the
dictionaries and columns ship without an FTS twin and the query
surface compiles a portable predicate (see query-api delta).

#### Scenario: index stays in sync by construction

- **WHEN** a new distinct message is ingested
- **THEN** its dictionary insert fires the FTS trigger and the text is
  immediately searchable — no rebuild window
