-- +goose Up
-- Numeric property projection (fable B3-01), Postgres twin: same shape
-- as the SQLite file, plus the REAL→DOUBLE PRECISION widening REAL
-- (float4) banned on this column class (00005_case_aggregates: "REAL
-- (PG float4) is banned here" — the ban never reached 00001's
-- testrun_derived). DOUBLE PRECISION is float8: 1.5e9 pipeline ids and
-- 1.7e12 date-ms values stay distinguishable.
ALTER TABLE testrun_properties ADD COLUMN num_value DOUBLE PRECISION;
CREATE INDEX ix_testrun_properties_key_num ON testrun_properties(key, num_value);
ALTER TABLE testrun_derived ALTER COLUMN num_value TYPE DOUBLE PRECISION;

-- Backfill bookkeeping (the resumable Go-side pass at Migrate).
INSERT INTO storage_meta (key, value) VALUES ('props_num_backfill', 'pending');

-- +goose Down
DELETE FROM storage_meta WHERE key = 'props_num_backfill';
DROP INDEX ix_testrun_properties_key_num;
ALTER TABLE testrun_properties DROP COLUMN num_value;
ALTER TABLE testrun_derived ALTER COLUMN num_value TYPE REAL;
