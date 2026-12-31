-- +goose Up
-- 00071_attachment_sources (openspec fix-attachments-swapped, design R1):
-- A REF KEEPS ITS FILE. One side table, one portable file (every
-- statement is SQLite AND Postgres; the up/down pin runs on both engines,
-- internal/db/upgrade_00071_test.go). attachments is untouched.
--
--   attachment_sources
--                keyed by the ref as the adapter wrote it (its result, its
--                name, its source): the content hash linked under it. An
--                attachments row is (result_id, name, hash), so two files
--                under one name differ there by hash alone; this table
--                says which of them a ref names. A table, not a column on
--                attachments: two refs whose files hold the same bytes
--                share one attachments row and keep one source each.
--
-- NO BACKFILL (design R5): most sources were kept nowhere. The rows of a
-- result leave with it (CASCADE). The index serves the run's read of its
-- own rows and its count and newest stored_at.

CREATE TABLE attachment_sources (
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    testrun_id  VARCHAR(30) NOT NULL,
    result_id   VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,        -- the ref's name
    source      TEXT NOT NULL,        -- the ref's source, as written
    hash        TEXT NOT NULL,        -- sha256 hex of the bytes linked under it
    stored_at   BIGINT NOT NULL,      -- unix ms of the link that named this hash
    PRIMARY KEY (result_id, name, source)
);
CREATE INDEX ix_attachment_sources_run ON attachment_sources(testrun_id, stored_at);

-- +goose Down
DROP TABLE attachment_sources;
