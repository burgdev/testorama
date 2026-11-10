-- +goose Up
-- Org surface (openspec add-orgs-tenancy slice 3, tasks 3.1/3.3): the
-- soft-forwarding tables the slug laws ride.
--
--   * slug_history — the LAST-RESORT resolver for renamed project/space
--     slugs (design "Soft forwarding"): a stale landing segment that
--     matches no current slug checks history and forwards (301) to the
--     entity's immutable id URL. Priority rule: the CURRENT owner of a
--     name always wins — claiming a freed slug prunes the stale alias
--     rows (current-owner-wins, prune-on-yield; slice 4's URL grammar
--     is the consumer, slice 3 owns the storage laws).
--   * org_host_redirects — org slug renames change the HOST (subdomain
--     mode): the root plane's redirect table (old slug → new slug,
--     301). A new org claiming a freed slug prunes the stale row (the
--     same current-owner-wins law).
--
-- ALPHA FRESH-SCHEMA POLICY: plain DDL, portable across sqlite/pg
-- (partial plain indexes, no dialect-specific types).

CREATE TABLE slug_history (
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    kind       TEXT NOT NULL
               CHECK (kind IN ('project', 'space')), -- the slug-bearing URL entities below orgs
    entity_id  VARCHAR(30) NOT NULL,                 -- pro_ / spc_ id of the renamed entity
    old_slug   TEXT NOT NULL,
    created_at BIGINT NOT NULL,                      -- unix ms
    PRIMARY KEY (entity_id, old_slug)                -- idempotent re-record of the same rename
);
CREATE INDEX ix_slug_history_lookup ON slug_history(org_id, kind, old_slug);

CREATE TABLE org_host_redirects (
    old_slug   TEXT NOT NULL PRIMARY KEY,            -- the pre-rename host label
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    new_slug   TEXT NOT NULL,                        -- the current host label
    created_at BIGINT NOT NULL                       -- unix ms
);

-- +goose Down
DROP TABLE org_host_redirects;
DROP TABLE slug_history;
