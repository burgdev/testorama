-- +goose Up
-- 00069_access_stamps (openspec add-access-aware-retention, design §5):
-- THE ACCESS STAMP — the last read of a testrun, of a blob and of a
-- pack, one column per table. THREE ADD COLUMNs, one portable file
-- (every statement is SQLite AND Postgres; the 00066/00068 house
-- ADD COLUMN ... NOT NULL DEFAULT precedent, the 00067 single-file
-- law), no data rewritten, no index in the letter.
--
--   testruns.last_accessed_at
--   blobs.last_accessed_at
--   raw_packs.last_accessed_at
--                unix SECONDS (design R1 — the unit the cold tier's
--                contract reads), BIGINT, 0 = never read. The sweep
--                compares MAX(last_accessed_at, the row's creation in
--                seconds) — a never-read object's effective access is
--                its own write (design R2), so the ladder's behaviour
--                on every existing row is exactly today's until a read
--                lands, and a never-read object is deletable at its
--                TTL. NO INSERT WRITER CHANGES: the stamp is written by
--                the access recorder's flush alone (MAX-merge, never a
--                write per read); the migration rewrites no data (every
--                existing row reads 0, "never read since write").
--
-- The stamp's OWNERS: the request handlers stamp (the closed list,
-- design §2.2 — the run-scoped reads, the byte planes); internal reads
-- never stamp. No index required by the letter: the sweeps drive off
-- the existing candidate indexes and read the stamp beside rows
-- already in hand (the effective-access join rides the candidate set).
--
-- The next change's contract (add-cold-storage-tier, design §6) reads
-- the SAME columns with no migration of them: per object, per run,
-- second granularity, written by the request handlers.

ALTER TABLE testruns ADD COLUMN last_accessed_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE blobs ADD COLUMN last_accessed_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE raw_packs ADD COLUMN last_accessed_at BIGINT NOT NULL DEFAULT 0;

-- +goose Down
-- Drops the three columns in reverse (the 00066/00068 house Down
-- shape: a plain DROP of exactly what this file created).
ALTER TABLE raw_packs DROP COLUMN last_accessed_at;
ALTER TABLE blobs DROP COLUMN last_accessed_at;
ALTER TABLE testruns DROP COLUMN last_accessed_at;
