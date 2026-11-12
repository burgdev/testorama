# Tasks: add-message-search

## 1. The dictionaries + migration 00044

- [x] Migration 00044 (dialect-split pair): `messages(hash TEXT PK, text)`
      + `traces(hash TEXT PK, text)` content-addressed dictionaries (hash =
      sha256 hex of the text — the owner-approved shape; global, NOT
      org-scoped: content-addressing leaks nothing without the preimage,
      and every read reaches texts only through the caller's own
      results); `test_results.message_id` / `trace_id` (TEXT, '' default,
      dual-write — the raw columns retire in a follow-up once all readers
      migrate); partial join indexes
      `ix_results_message_id(message_id) WHERE message_id <> ''` (+trace);
      `storage_meta` marker `message_search_backfill` = 'pending'.
- [x] SQLite twin: FTS5 external-content virtual tables
      `messages_fts` / `traces_fts` (content = the dictionary,
      content_rowid = 'rowid', unicode61 tokenizer) with the standard
      AFTER INSERT/UPDATE/DELETE sync triggers — dictionary writes keep
      the index in sync by construction (the backfill and the ingest
      writer never touch the FTS tables directly).
- [x] Postgres twin: the dictionaries + columns + indexes only (no FTS5
      on PG; the query surface compiles a dialect-portable predicate —
      see task 3).
- [x] Gate seams: migrations_complete_test's create-scan learns
      `CREATE VIRTUAL TABLE`; the tenancy stamp gates exempt the four
      dictionary/FTS tables (content-addressed/global — same derivation
      note as label_values); the up/down cycle test's DownTo(0) stays
      clean (the Down drops fts tables, triggers, dictionaries, columns
      and the marker row).

## 2. The backfill pass (the storage-v2 chunked-resumable pattern)

- [x] `internal/db` Go-side content pass at Migrate: walk test_results
      in (created_at, rid) keyset chunks (one bounded transaction per
      chunk), sha256-hash each non-empty message/trace in Go (SQL cannot
      hash portably), INSERT INTO the dictionaries ON CONFLICT DO
      NOTHING, set message_id/trace_id, advance the storage_meta cursor
      inside the chunk transaction, flip 'done' at the end; the
      SQLite FTS triggers ride the dictionary inserts for free.
- [x] Resumable + idempotent: a mid-pass crash resumes at the cursor at
      next boot; a second pass is a no-op; rows born after the writer
      change (ids at insert) pass through untouched.
- [x] Migrate wiring: the pass runs after the storage-v2 backfill; WAL
      hygiene after a non-empty pass (checkpoint; the dictionaries are
      additive so no vacuum is needed).

## 3. The query surface (internal/query)

- [x] RSQL grammar: the `~=` (contains) operator — tokenizer, validOps,
      single-value guard (no lists), clear errors for other operators on
      full-text fields.
- [x] New field kind kFTS + result-grammar fields `message` and `trace`
      (ADDITIVE: structured fields unchanged); ordering on them refuses
      with guidance.
- [x] Dialect-aware compile: SQLite compiles the FTS match → ids → join
      (`r.message_id IN (SELECT m.hash FROM messages m JOIN messages_fts
      f ON f.rowid = m.rowid WHERE messages_fts MATCH ?)`, the term
      tokenized to word-prefix queries — `"conn"* "timeout"*`); Postgres
      compiles the dictionary JOIN + ILIKE contains over the same
      dictionary (no FTS5 on PG; identical field/op surface).
- [x] The dimension flows through every results-grammar consumer for
      free (results list + CSV + count, the report tree, case history)
      — no per-surface wiring.

## 4. The ingest writer (internal/ingest)

- [x] Dual-write: the result insert resolves message/trace through the
      dictionaries first (sha256 in Go — the id IS the hash, so the
      write is INSERT ON CONFLICT DO NOTHING with NO read-back), with
      the batch memo collapsing per-report repeats (the specimen: 802
      results → 145 dictionary rows); message_id/trace_id set at insert;
      the raw message/trace columns still written (migration dual-write;
      readers migrate in a follow-up).

## 5. The web surface (web/src)

- [x] The report search box gains the `message:` token dimension: bare
      terms (`message:timeout`) and quoted phrases
      (`message:"connection timeout"`), rendered as chips IN the bar
      (the tag-chip pattern), ANDed together.
- [x] Message tokens ride the WIRE (the flat fetch's filter param and
      the tree filter compose `message~='…'` RSQL) — the server-side FTS
      resolves matches beyond any client page cap (802 results > the 500
      flat page); the client-side row filter also applies them
      (idempotent over the wire-filtered set, honest during refetches).
- [x] The suggestion list (the tags menu) gains the message dimension:
      the run's top failure messages with counts (the failure-groups
      census the report already fetches), click-to-add as a quoted chip.
- [x] The defect detail's trace/message filter surface
      (web/src/components/defects/**) is READ-ONLY for this lane — the
      server-side `trace~=` dimension ships; the defects-lane wiring is
      flagged as a zone conflict in the lane report, never silently
      edited.

## 6. Evidence + verification

- [x] Owner-shape evidence test: 802 failed results carrying 145
      distinct messages (the specimen's measured ratio) through the real
      path; `message~=<term>` returns EXACTLY the matching results in
      <100ms (best-of-5); the dictionary + FTS index measure in KBs, not
      MBs (dbstat), against the raw duplication it replaces.
- [x] Specimen instrument (env-gated, the storage-v2 evidence pattern):
      migrate a specimen copy through 00044, print dictionary rows/bytes,
      FTS bytes, and the timed search over the biggest run.
- [x] Focused suites: internal/db (migration pair, backfill walk/resume/
      idempotency), internal/ingest (writer dual-write + dedupe), 
      internal/query (grammar, compile, end-to-end FTS, history surface);
      `just check fast`; web `pnpm vue-tsc -b && pnpm vitest run`.
