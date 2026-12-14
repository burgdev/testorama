-- +goose Up
-- Text-dictionary GC grace window (run-9 fix round, fix-audit-run9):
-- the dictionary GC (internal/ingest/textdict_gc.go) reclaims rows
-- whose last result reference died, but a row an in-flight ingest
-- transaction just RE-USED (INSERT .. ON CONFLICT DO NOTHING inserts
-- nothing and locks nothing on the pre-existing row) must not be
-- deleted from under that transaction on Postgres: under READ
-- COMMITTED the sweep's NOT EXISTS probe sees only committed results,
-- so a just-referenced-but-not-yet-committed row reads as an orphan.
-- created_at stamps every dictionary row (unix ms); the sweep takes
-- only rows older than the grace window (24h — no ingest transaction
-- plausibly holds across it; SQLite is serialized anyway by its single
-- write connection, the race is Postgres-only). DEFAULT 0 ages all
-- PRE-EXISTING rows past any window: a row whose refs died on the
-- retention ladder is necessarily older than the grace (retention
-- days >> grace hours), so the fresh column never shields true
-- backlog. The 00044 backfill and the ingest writer stamp the column
-- from here on.

ALTER TABLE messages ADD COLUMN created_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE traces   ADD COLUMN created_at BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE traces   DROP COLUMN created_at;
ALTER TABLE messages DROP COLUMN created_at;
