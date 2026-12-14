-- +goose Up
-- Numeric property projection (fable B3-01): testrun_properties gains a
-- write-time DOUBLE PRECISION column so numeric ordering filters
-- (=gt= =ge= =lt= =le=) read a maintained projection instead of casting
-- stored text at query time. The query-time CAST was wrong on BOTH
-- dialects: SQLite's CAST('abc' AS REAL) is 0.0 (junk silently matched
-- =lt= filters) and Postgres raises 22P02 (an opaque 500), at REAL
-- (float4) precision — integers above 2^24 collided. The column is
-- maintained by the ingest write seam under model.PropNumValue's strict
-- decimal grammar (finite only; junk text stores NULL); existing rows
-- are backfilled Go-side at Migrate (the 00043 storage_meta pattern).
-- SQLite's REAL is 8-byte float already — only the Postgres twin needs
-- the DOUBLE PRECISION spelling (and the testrun_derived.num_value
-- widening, whose REAL column carries the derived date-ms projection
-- with the same float4 collision; 00005 already bans REAL there).
ALTER TABLE testrun_properties ADD COLUMN num_value REAL;
CREATE INDEX ix_testrun_properties_key_num ON testrun_properties(key, num_value);

-- Backfill bookkeeping (the resumable Go-side pass at Migrate).
INSERT INTO storage_meta (key, value) VALUES ('props_num_backfill', 'pending');

-- +goose Down
DELETE FROM storage_meta WHERE key = 'props_num_backfill';
DROP INDEX ix_testrun_properties_key_num;
ALTER TABLE testrun_properties DROP COLUMN num_value;
