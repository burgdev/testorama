-- +goose Up
-- (orgs-tenancy: org_id stamped on every table; shapes otherwise unchanged
-- under the alpha fresh-schema policy.)
-- Link templates change (openspec add-link-templates): template
-- variables and run link templates.
--
-- template_vars: the EDITABLE half of {var.*} (PoC settings table shape —
-- name/value/description). The locked half comes from the deployment
-- (TESTORAMA_VARS_FILE + TESTORAMA_VAR_*) and never touches the DB;
-- locked values win at render time and refuse API writes.
--
-- link_templates: API-managed run links (PoC table shape — ported).
-- links.yaml (config dir) contributes deployment-owned entries that win
-- over same-named DB rows; this table holds the editable layer only.

CREATE TABLE template_vars (
    name        TEXT PRIMARY KEY,
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    value       TEXT NOT NULL DEFAULT '',
    description TEXT,
    updated_at  BIGINT NOT NULL,
    updated_by  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE link_templates (
    name         TEXT PRIMARY KEY,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                 REFERENCES orgs(id),
    scope        TEXT NOT NULL DEFAULT 'run',
    label        TEXT,
    icon         TEXT,
    url_template TEXT NOT NULL,
    condition    TEXT,
    description  TEXT,
    sort_order   INTEGER NOT NULL DEFAULT 0,
    enabled      INTEGER NOT NULL DEFAULT 1
);

-- +goose Down
DROP TABLE link_templates;
DROP TABLE template_vars;
