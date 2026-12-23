-- +goose Up
-- 00066_blobs_missing_at (openspec fix-storage-trust-registered-blobs,
-- design §4): THE MISSING FLAG on the blobs ledger. One column, one
-- partial index; ONE portable file (the "single portable SQL set" policy
-- — every statement below is SQLite AND Postgres; the up/down cycle test
-- is both engines' proof; 00060 is the house's ADD COLUMN … NOT NULL
-- DEFAULT + DROP COLUMN Down precedent).
--
--   missing_at — epoch ms of the moment the row was last found absent
--                (0 = trusted, the default every row before this file
--                reads). The flag is the ONLY record of absence: the
--                ledger never probes the object store for presence. It is
--                set by a blob read that answers not-found, yields bytes
--                that do not hash to the key, or meets a frame the
--                store's decoder rejects; and by the GC sweep, which
--                verifies registered rows from the listing it already
--                makes (one confirming probe per row it changes). It is
--                cleared by a landing of the same content through any
--                writer (blobledger.Landed) or by a sweep that finds the
--                object back. A flagged row is trusted by no writer (the
--                next landing writes the object again — nothing
--                fabricates or restores bytes) and is missed by the
--                report's synthesis.
--
-- The partial index keeps every reader of the flag — the report's
-- freshness check (is anything flagged?), the sweep's clear set — off
-- the full ledger: the flagged rows are few, and the healthy instance's
-- set is empty.
--
-- No data is rewritten: every existing row reads 0 (trusted), which is
-- the write order's own witness — every ledger row was written after its
-- object's write completed.

ALTER TABLE blobs ADD COLUMN missing_at BIGINT NOT NULL DEFAULT 0;
CREATE INDEX ix_blobs_missing ON blobs(missing_at) WHERE missing_at > 0;

-- +goose Down
DROP INDEX ix_blobs_missing;
ALTER TABLE blobs DROP COLUMN missing_at;
