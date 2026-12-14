-- +goose Up
-- Saved filters (spec 04): dedicated table instead of plugin_state — exact
-- project_id scoping (no LIKE matching, which leaked across project ids
-- containing % or _) and real FK/index semantics.
--
-- ALPHA FRESH-SCHEMA POLICY: final shape from day one — the later ALTER
-- lanes are folded in (add-project-properties: group_name/group_order;
-- add-user-management: scope/owner/group_id + the filter_favorites table
-- lives there with the other user-plane tables). org_id stamped
-- (add-orgs-tenancy).

CREATE TABLE saved_filters (
    id          TEXT PRIMARY KEY,
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    filter      TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    favorite    INTEGER NOT NULL DEFAULT 0,
    group_name  TEXT NOT NULL DEFAULT '', -- group assignment ("group" is reserved SQL)
    group_order INTEGER NOT NULL DEFAULT 0,
    scope       TEXT NOT NULL DEFAULT 'project'
                CHECK (scope IN ('personal', 'group', 'project')),
    owner       TEXT NOT NULL DEFAULT '', -- audit actor string for personal scope
    group_id    TEXT NOT NULL DEFAULT '', -- grp_ id for group scope
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL
);

CREATE INDEX ix_saved_filters_project ON saved_filters(project_id, created_at);

-- +goose Down
DROP TABLE saved_filters;
