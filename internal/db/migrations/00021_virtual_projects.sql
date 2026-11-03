-- +goose Up
-- Virtual projects (openspec add-virtual-projects): filter-based
-- read-only views over one or more REAL projects — a member set plus an
-- optional RSQL predicate over the testRun grammar, resolved at the
-- query plane's WHERE seam (the standing-filter seam) and composed with
-- the caller's boundary per member row.
--
-- Members are a TABLE (not a JSON doc): the SSE fan, the audit and the
-- reverse lookups query by member, and FK CASCADE keeps a deleted real
-- project from lingering as a phantom member.
--
-- Portability rules (architecture §3.1): TEXT ids, BIGINT unix-ms,
-- INTEGER 0/1 booleans, INTEGER position.

CREATE TABLE virtual_projects (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE,
    predicate  TEXT NOT NULL DEFAULT '',
    position   INTEGER NOT NULL DEFAULT 0,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    created_by TEXT NOT NULL DEFAULT ''
);

CREATE TABLE virtual_project_members (
    vp_id      TEXT NOT NULL REFERENCES virtual_projects(id) ON DELETE CASCADE,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    position   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (vp_id, project_id)
);

CREATE INDEX ix_virtual_project_members_project ON virtual_project_members(project_id);

-- +goose Down
DROP TABLE virtual_project_members;
DROP TABLE virtual_projects;
