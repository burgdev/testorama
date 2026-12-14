-- +goose Up
-- Text-dictionary GC grace window, Postgres twin (run-9 fix round,
-- fix-audit-run9; see the SQLite twin's header for the full rationale
-- — THE RACE IS POSTGRES-ONLY, which is the point: same portable DDL,
-- the column the sweep's grace predicate rides on).

ALTER TABLE messages ADD COLUMN created_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE traces   ADD COLUMN created_at BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE traces   DROP COLUMN created_at;
ALTER TABLE messages DROP COLUMN created_at;
