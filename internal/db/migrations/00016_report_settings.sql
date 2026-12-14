-- +goose Up
-- Per-project report settings (milestone: no-iframe report integration,
-- slice 2): the default group_by for the test-selection hierarchy (tree
-- sidebar, nav column). Portability rules (architecture §3.1): TEXT ids,
-- BIGINT unix-ms.

CREATE TABLE report_settings (
    project_id       TEXT PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    default_group_by TEXT NOT NULL DEFAULT 'suite'
                     CHECK (default_group_by IN ('suite', 'behaviors', 'package', 'file')),
    updated_at       BIGINT NOT NULL,
    updated_by       TEXT NOT NULL DEFAULT ''
);

-- +goose Down
DROP TABLE report_settings;
