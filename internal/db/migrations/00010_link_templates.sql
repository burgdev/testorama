-- +goose Up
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
    value       TEXT NOT NULL DEFAULT '',
    description TEXT,
    updated_at  BIGINT NOT NULL,
    updated_by  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE link_templates (
    name         TEXT PRIMARY KEY,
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
