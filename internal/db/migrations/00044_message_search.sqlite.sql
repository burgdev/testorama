-- +goose Up
-- Message/trace full-text search (openspec add-message-search).
-- The specimen evidence: 802 failed results carry only 145 DISTINCT
-- messages — per-result text columns duplicate the same strings, and an
-- FTS over test_results.message would index the duplicates too. The
-- dictionary (hash → text, deduped globally — content-addressed: the
-- hash IS sha256 of the text, so writes are idempotent INSERT ON
-- CONFLICT with NO read-back, unlike label_values' SELECT-resolved ids)
-- holds each distinct text once; results carry the hash as
-- message_id/trace_id; FTS5 (external content over the dictionary ONLY)
-- indexes the 145 texts, not the 802 rows.
--
-- GLOBAL, not org/project-scoped (the proposal's verbatim shape): a
-- failure text's identity is its bytes. Sharing a row across orgs
-- reveals only hash-equality of a text the querier already possesses
-- (no enumeration: every read joins through the caller's own results,
-- suggestion surfaces scope by run). label_values remains the precedent
-- for NAMESPACED identity; this is the precedent for CONTENT identity.
--
-- DIALECT-SPLIT FILE (db.go filters .sqlite.sql from Postgres): this
-- twin carries the FTS5 external-content tables + sync triggers; the PG
-- twin ships the dictionaries/columns/indexes only (no FTS5 on
-- Postgres — internal/query compiles a portable predicate per engine).
--
-- Dual-write law: the raw message/trace columns KEEP being written
-- (readers migrate in a follow-up change; then the columns retire —
-- the attachments_json retirement pattern).

-- The dictionaries. hash TEXT PK = the sha256 hex of text; the rowid
-- stays the FTS content rowid (external-content FTS5 requires a rowid).
CREATE TABLE messages (
    hash TEXT PRIMARY KEY,
    text TEXT NOT NULL
);
CREATE TABLE traces (
    hash TEXT PRIMARY KEY,
    text TEXT NOT NULL
);

-- The result-side join keys (raw columns stay until readers migrate).
ALTER TABLE test_results ADD COLUMN message_id TEXT NOT NULL DEFAULT '';
ALTER TABLE test_results ADD COLUMN trace_id   TEXT NOT NULL DEFAULT '';

-- hash → results direction (the FTS predicate resolves hashes, this
-- partial index probes results; '' = no text, never indexed).
CREATE INDEX ix_results_message_id ON test_results(message_id) WHERE message_id <> '';
CREATE INDEX ix_results_trace_id   ON test_results(trace_id)   WHERE trace_id <> '';

-- Backfill bookkeeping for the Go-side content pass at Migrate (SQL
-- cannot sha256 portably — the storage-v2 pattern: resumable cursor,
-- one bounded transaction per chunk, 'done' at the end).
INSERT INTO storage_meta (key, value) VALUES ('message_search_backfill', 'pending');

-- +goose StatementBegin
-- The full-text index over the dictionary ONLY (external content: the
-- index references the dictionary's text, never a second copy; the
-- unicode61 tokenizer = the proposal's "standard tokenization").
CREATE VIRTUAL TABLE messages_fts USING fts5(
    text,
    content='messages',
    content_rowid='rowid',
    tokenize='unicode61'
);
-- +goose StatementEnd
-- +goose StatementBegin
CREATE VIRTUAL TABLE traces_fts USING fts5(
    text,
    content='traces',
    content_rowid='rowid',
    tokenize='unicode61'
);
-- +goose StatementEnd

-- The sync triggers: the dictionary is the single write path, so the
-- index cannot drift — ingest inserts and the backfill pass write
-- dictionaries and the index rides along (no writer ever touches the
-- FTS tables directly).
-- +goose StatementBegin
CREATE TRIGGER messages_fts_ai AFTER INSERT ON messages BEGIN
    INSERT INTO messages_fts(rowid, text) VALUES (new.rowid, new.text);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER messages_fts_ad AFTER DELETE ON messages BEGIN
    INSERT INTO messages_fts(messages_fts, rowid, text) VALUES ('delete', old.rowid, old.text);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER messages_fts_au AFTER UPDATE ON messages BEGIN
    INSERT INTO messages_fts(messages_fts, rowid, text) VALUES ('delete', old.rowid, old.text);
    INSERT INTO messages_fts(rowid, text) VALUES (new.rowid, new.text);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER traces_fts_ai AFTER INSERT ON traces BEGIN
    INSERT INTO traces_fts(rowid, text) VALUES (new.rowid, new.text);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER traces_fts_ad AFTER DELETE ON traces BEGIN
    INSERT INTO traces_fts(traces_fts, rowid, text) VALUES ('delete', old.rowid, old.text);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER traces_fts_au AFTER UPDATE ON traces BEGIN
    INSERT INTO traces_fts(traces_fts, rowid, text) VALUES ('delete', old.rowid, old.text);
    INSERT INTO traces_fts(rowid, text) VALUES (new.rowid, new.text);
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER traces_fts_au;
DROP TRIGGER traces_fts_ad;
DROP TRIGGER traces_fts_ai;
DROP TRIGGER messages_fts_au;
DROP TRIGGER messages_fts_ad;
DROP TRIGGER messages_fts_ai;
-- DROP TABLE on a virtual table drops its shadow tables with it.
DROP TABLE traces_fts;
DROP TABLE messages_fts;
DELETE FROM storage_meta WHERE key = 'message_search_backfill';
DROP INDEX ix_results_trace_id;
DROP INDEX ix_results_message_id;
ALTER TABLE test_results DROP COLUMN trace_id;
ALTER TABLE test_results DROP COLUMN message_id;
DROP TABLE traces;
DROP TABLE messages;
