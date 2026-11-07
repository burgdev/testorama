-- +goose Up
-- Virtual projects (openspec add-virtual-projects, reworked by
-- add-orgs-tenancy rule 6): filter-based read-only views over one or more
-- REAL projects — a projects row with kind='virtual' (00001) plus the
-- predicate + members side tables here, keyed by the project id. One slug
-- namespace per space comes free (the 00001 partial indexes cover both
-- kinds); the vp_ reserved-id-prefix guard RETIRED (kind is explicit, ids
-- are pro_ like every project).
--
-- Members are a TABLE (not a JSON doc): the SSE fan, the audit and the
-- reverse lookups query by member, and FK CASCADE keeps a deleted real
-- project from lingering as a phantom member.
--
-- Portability rules (architecture §3.1): BIGINT unix-ms, INTEGER 0/1
-- booleans, INTEGER position.

CREATE TABLE virtual_project_defs (
    project_id TEXT PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    predicate  TEXT NOT NULL DEFAULT '', -- RSQL over the testRun grammar
    position   INTEGER NOT NULL DEFAULT 0,
    created_by TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL
);

CREATE TABLE virtual_project_members (
    vp_id      TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    position   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (vp_id, project_id)
);
CREATE INDEX ix_virtual_project_members_project ON virtual_project_members(project_id);

-- +goose Down
DROP TABLE virtual_project_members;
DROP TABLE virtual_project_defs;
