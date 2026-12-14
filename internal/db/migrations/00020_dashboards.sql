-- +goose Up
-- Custom dashboards (openspec add-dashboards, slice 1 — backend): one
-- JSON doc per dashboard row — {version, name, widgets:[{id, type,
-- title, gridPos, query, option?}]} (the Grafana-model document; the web
-- slice renders it on a drag/drop grid).
--
-- Scoping follows the saved-filters pattern (00003 + 00019): scope
-- 'project' = maintainer-curated, readable by everyone in the project;
-- 'personal' = the owner's own (owner holds the audit actor string
-- "user:<id>" | "key:<id>"). Standing filters apply to every widget-data
-- query at read time — never stored on the row (the boundary is the
-- CALLER's, not the dashboard's).
--
-- Portability rules (architecture §3.1): TEXT ids, BIGINT unix-ms,
-- INTEGER position, TEXT JSON doc.

CREATE TABLE dashboards (
    id         TEXT PRIMARY KEY,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    scope      TEXT NOT NULL DEFAULT 'personal'
               CHECK (scope IN ('project', 'personal')),
    owner      TEXT NOT NULL DEFAULT '',
    name       TEXT NOT NULL,
    position   INTEGER NOT NULL DEFAULT 0,
    doc        TEXT NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL
);

CREATE INDEX ix_dashboards_list ON dashboards(project_id, scope, owner, position, name);

-- +goose Down
DROP TABLE dashboards;
