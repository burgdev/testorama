-- +goose Up
-- Storage analytics (openspec add-storage-analytics-retention): daily
-- usage snapshots + the retention pin rung.
--
-- ALPHA FRESH-SCHEMA POLICY: the testruns.pinned column lives on the 00001
-- CREATE; this file owns usage_snapshots and the pinned-set index.
--
-- usage_snapshots is a TIME SERIES of the blobs-ledger usage (migration
-- 00008 + the quota job's computation) — it never computes anything itself
-- and never touches the storage backend: the quota job writes one row per
-- project per UTC day (last write of the day wins, upserted each run)
-- plus the org-total row. org_id is REAL from day one (add-orgs-tenancy
-- task 1.8: NOT NULL, default org until slice 2 threads the caller's).
--
-- The org-total row uses project_id = '' (the sentinel): PRIMARY KEY
-- columns cannot be NULL on Postgres, and a sentinel keeps the table
-- portable raw SQL (architecture §3.1). Readers go through internal/ops
-- (UsageHistory), which hides the sentinel.
--
-- Column semantics:
--   blob_bytes        SUM(blobs.size) over the DISTINCT live hashes the
--                     scope references (dedupe-aware within the scope).
--                     Per-project rows are NON-ADDITIVE: a hash shared by
--                     two projects counts fully in each project row; the
--                     org row is the UNION, so sum(project rows) >= org.
--   db_bytes          whole-scope DB estimate. Org row: exact whole-DB
--                     bytes (SQLite page_count*page_size; Postgres
--                     SUM(pg_total_relation_size)). Project rows: the
--                     row-proportional allocation ESTIMATE — labeled in
--                     every consumer, never presented as measured truth.
--   result_rows /
--   attachment_count  live row counts of the scope (context for the byte
--                     figures; attachments counts live ref rows).
--   pinned_blob_bytes bytes held by hashes with at least one live ref on
--                     a pinned testrun (pin counts toward quota — A5 —
--                     and the UI shows how much of the bill is pinned).

CREATE TABLE usage_snapshots (
    bucket_day       TEXT NOT NULL,     -- UTC day, YYYY-MM-DD (sorts lexically)
    project_id       TEXT NOT NULL DEFAULT '',  -- '' = the org-total row
    org_id           VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                     REFERENCES orgs(id),
    blob_bytes       BIGINT NOT NULL DEFAULT 0,
    db_bytes         BIGINT NOT NULL DEFAULT 0,
    result_rows      BIGINT NOT NULL DEFAULT 0,
    attachment_count BIGINT NOT NULL DEFAULT 0,
    pinned_blob_bytes BIGINT NOT NULL DEFAULT 0,
    created_at       BIGINT NOT NULL,   -- unix ms, last upsert
    PRIMARY KEY (bucket_day, project_id)
);

-- The retention pin rung (spec amendment A1: "pin forever" maps to a pin
-- on the run, not a second ladder): a pinned testrun is exempt from the
-- TTL purge walks and from quota enforcement tiers. Pin NEVER changes
-- visibility (hidden stays hidden), never resurrects tombstoned layers,
-- and pinned bytes keep counting toward quota (A5). DECISION state, not
-- derived data — plain 0/1 INTEGER per the portability rules.
-- The purge walks read "which runs of this project are pinned" once per
-- sweep; a partial index keeps that set cheap while the unpinned majority
-- never pays for the flag.
CREATE INDEX ix_testruns_pinned ON testruns(project_id) WHERE pinned = 1;

-- +goose Down
DROP INDEX ix_testruns_pinned;
DROP TABLE usage_snapshots;
