-- +goose Up
-- Blob ledger (openspec add-storage-quotas, spec 03): dedup-aware byte
-- accounting for quotas and usage reporting. One row per content-addressed
-- blob PER ORG; refcount = number of LIVE (deleted_at IS NULL) attachment
-- rows referencing the hash within the org — maintained transactionally
-- at put (refcount++) and retention tombstone (refcount--), and the row
-- is dropped when the GC sweep deletes the object (guarded on
-- refcount = 0). Cascaded hard-deletes (result/testrun row expiry) leave
-- no hook for a decrement and can only leave refcounts too HIGH (live
-- refs vanished); the quota job's drift-reconcile sub-pass re-derives
-- refcounts from the attachment rows and logs + fixes drift —
-- overcounting is the safe direction for a ceiling.
--
-- ALPHA FRESH-SCHEMA POLICY (owner ruling, add-orgs-tenancy): the ledger
-- is created in its FINAL org-keyed shape — (org_id, hash) PK, cross-org
-- dedupe FORBIDDEN (rule 7b: a shared hash across tenants is an
-- existence oracle and shares refcount behavior). The pre-tenancy
-- backfill INSERT..SELECT (which only existed to seed rows over a
-- pre-ledger world) dies with the fresh-schema policy; the quota job's
-- reconcile insert IS the backfill on any world.
--
-- size is the UNCOMPRESSED byte count (billing/usage truth: hashing and
-- dedup are over uncompressed bytes, spec 03). compressed_size is the
-- stored (possibly zstd) size where known — informational only; 0 =
-- unknown.

CREATE TABLE blobs (
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                    REFERENCES orgs(id),
    hash            TEXT NOT NULL,     -- sha256 hex, == attachments.hash
    size            BIGINT NOT NULL,
    compressed_size BIGINT NOT NULL DEFAULT 0,
    refcount        BIGINT NOT NULL DEFAULT 0, -- LIVE refs within the org
    stored_at       BIGINT NOT NULL,   -- first put, unix ms
    PRIMARY KEY (org_id, hash)
);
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
