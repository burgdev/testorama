-- +goose Up
-- Blob ledger (openspec add-storage-quotas, spec 03): dedup-aware byte
-- accounting for quotas and usage reporting. One row per content-addressed
-- blob; refcount = number of LIVE (deleted_at IS NULL) attachment rows
-- referencing the hash — maintained transactionally at put (refcount++) and
-- retention tombstone (refcount--), and the row is dropped when the GC sweep
-- deletes the object (guarded on refcount = 0). Cascaded hard-deletes
-- (result/testrun row expiry) leave no hook for a decrement and can only
-- leave refcounts too HIGH (live refs vanished); the quota job's
-- drift-reconcile sub-pass re-derives refcounts from the attachment rows and
-- logs + fixes drift — overcounting is the safe direction for a ceiling.
--
-- size is the UNCOMPRESSED byte count (billing/usage truth: hashing and
-- dedup are over uncompressed bytes, spec 03). compressed_size is the stored
-- (possibly zstd) size where known — informational only; 0 = unknown
-- (backfilled rows, or blobs written before the ledger existed).

CREATE TABLE blobs (
    hash            TEXT PRIMARY KEY,  -- sha256 hex, == attachments.hash
    size            BIGINT NOT NULL,
    compressed_size BIGINT NOT NULL DEFAULT 0,
    refcount        BIGINT NOT NULL DEFAULT 0,
    stored_at       BIGINT NOT NULL     -- first put, unix ms
);

-- Backfill from live refs: one row per distinct hash among LIVE attachment
-- rows; refcount = live refs, stored_at = first put. size = MAX(size) over
-- the hash's rows: sizes agree by construction (content-addressed), and MAX
-- lets any real size win over legacy rows recorded with size = 0 — a hash
-- whose every row says 0 backfills at 0 and undercounts until the blob is
-- re-put (documented limit: the ledger cannot invent sizes the DB never
-- saw). Tombstoned-only hashes get no row (refcount 0 = not counted).
INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at)
SELECT a.hash, MAX(a.size), 0, COUNT(*), MIN(a.stored_at)
FROM attachments a
WHERE a.deleted_at IS NULL
GROUP BY a.hash;

-- Usage joins (quota job + /api/v1/status; zero storage-backend calls):
-- (a) per-project usage = SUM(blobs.size) over the DISTINCT hashes the
--     project's live attachment rows reference. The leading
--     (project_id, deleted_at) pair with hash as the third column keeps
--     that distinct scan index-covering (complements ix_attachments_purge,
--     which carries stored_at for the retention age walk).
CREATE INDEX ix_attachments_usage ON attachments(project_id, deleted_at, hash);
-- (b) global usage = SUM(size) WHERE refcount > 0 — a partial index keeps
--     the sum's working set tiny as tombstoned hashes accumulate.
CREATE INDEX ix_blobs_live ON blobs(refcount) WHERE refcount > 0;

-- +goose Down
DROP INDEX ix_blobs_live;
DROP INDEX ix_attachments_usage;
DROP TABLE blobs;
