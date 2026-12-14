-- +goose Up
-- Message/trace full-text search, Postgres twin (openspec
-- add-message-search; see the SQLite twin's header for the dictionary
-- rationale — content-addressed hash → text, GLOBAL scope, dual-write).
-- Postgres has no FTS5: this twin ships the dictionaries, the join
-- columns and the partial indexes only; internal/query compiles the
-- message~= / trace~= predicate per dialect (dictionary JOIN + ILIKE
-- contains here, FTS5 MATCH on SQLite). The dictionary dedupe — the
-- storage win — is identical on both engines.

CREATE TABLE messages (
    hash TEXT PRIMARY KEY,
    text TEXT NOT NULL
);
CREATE TABLE traces (
    hash TEXT PRIMARY KEY,
    text TEXT NOT NULL
);

ALTER TABLE test_results ADD COLUMN message_id TEXT NOT NULL DEFAULT '';
ALTER TABLE test_results ADD COLUMN trace_id   TEXT NOT NULL DEFAULT '';

CREATE INDEX ix_results_message_id ON test_results(message_id) WHERE message_id <> '';
CREATE INDEX ix_results_trace_id   ON test_results(trace_id)   WHERE trace_id <> '';

INSERT INTO storage_meta (key, value) VALUES ('message_search_backfill', 'pending');

-- +goose Down
DELETE FROM storage_meta WHERE key = 'message_search_backfill';
DROP INDEX ix_results_trace_id;
DROP INDEX ix_results_message_id;
ALTER TABLE test_results DROP COLUMN trace_id;
ALTER TABLE test_results DROP COLUMN message_id;
DROP TABLE traces;
DROP TABLE messages;
