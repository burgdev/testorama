-- +goose Up
-- Saved filters (spec 04): dedicated table instead of plugin_state — exact
-- project_id scoping (no LIKE matching, which leaked across project ids
-- containing % or _) and real FK/index semantics.

CREATE TABLE saved_filters (
    id          TEXT PRIMARY KEY,
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    filter      TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    favorite    INTEGER NOT NULL DEFAULT 0,
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL
);

CREATE INDEX ix_saved_filters_project ON saved_filters(project_id, created_at);

-- +goose Down
DROP TABLE saved_filters;
