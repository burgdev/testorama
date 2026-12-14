-- +goose Up
-- Ops, auth and plugin tables (specs 07/08/09; spec 12 schema via 09):
-- users/sessions/OIDC identities, groups, the defect/triage/mute base,
-- and plugin state.
--
-- ALPHA FRESH-SCHEMA POLICY (owner ruling, add-orgs-tenancy): final
-- orgs-tenancy shape from day one — later ALTERs folded into the owning
-- CREATEs (no transformation chains):
--   add-user-management    — users.instance_admin (renamed from is_admin
--                            by add-rbac-model: the flag was always the
--                            INSTANCE operations plane, never a content
--                            pass — the honest name); sessions bearer-
--                            token columns (token_hash/name/last_used_at
--                            + partial unique)
--   add-rbac-model          — org_members (the plane-1 membership table:
--                            user_id × org_id → org role, UNIQUE pair,
--                            role CHECK in the five org roles, disabled
--                            membership column — a disabled row fails
--                            login byte-identically to no-such-user)
--   add-mcp-oidc           — oidc_identities (the first-login binding) and
--                            the lowercase-email unique partial index
--                            (the pre-tenancy `identities` table is dead
--                            weight under the fresh-schema policy: dropped)
--   add-triage-defects     — the defect matching-engine columns
--                            (fingerprint, message, fixed/verified_at,
--                            occurrences, last_occurrence_at) and the
--                            mutes defect_id/created_by lane
--   add-triage-signature-ux — defects signature/message_key/match_source/
--                            override_* columns
--   add-resolution-policies — defects verify_override/verify_exempt
--   The triage action log is created in its FINAL nullable-ref shape (the
--   pre-tenancy 00006 rebuild dance dies with the fresh-schema policy).

CREATE TABLE users (
    id            VARCHAR(30) PRIMARY KEY, -- usr_ + ULID body
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                  REFERENCES orgs(id),
    login         TEXT NOT NULL UNIQUE,
    display_name  TEXT NOT NULL DEFAULT '',
    email         TEXT NOT NULL DEFAULT '', -- lowercased identity key (unique when set)
    password_hash TEXT NOT NULL DEFAULT '',
    disabled      INTEGER NOT NULL DEFAULT 0,
    instance_admin INTEGER NOT NULL DEFAULT 0, -- instance-operations flag (add-rbac-model rename of is_admin)
    created_at BIGINT NOT NULL
);
-- Email as an identity key: unique per non-empty email (many "no email"
-- rows stay legal — the partial index; portable shape as everywhere else).
CREATE UNIQUE INDEX uq_users_email ON users(email) WHERE email <> '';

-- ORG MEMBERSHIP (add-rbac-model plane 1): the real membership table.
-- users.org_id stays as the default-org pointer (single-org v1 — the UI
-- shows one org); org_members carries the ROLE and the door state.
-- LAWS:
--   * Every user has a row in their home org (CreateUser writes it;
--     the migration-stamp gate pins it).
--   * The org role is the DEFAULT across all org projects; per-project
--     overrides (user_/group_project_roles) only RAISE it.
--   * role CHECK in the five org roles: owner > admin (governance,
--     content-blind) / maintainer (content management) > developer >
--     viewer — admin and maintainer are DIFFERENT planes, not rungs.
--   * disabled = suspended membership: login fails byte-identically to
--     no-such-user and the principal resolves without org access.
CREATE TABLE org_members (
    user_id    VARCHAR(30) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    role       TEXT NOT NULL
               CHECK (role IN ('owner', 'admin', 'maintainer', 'developer', 'viewer')),
    disabled   INTEGER NOT NULL DEFAULT 0,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (user_id, org_id)
);
CREATE INDEX ix_org_members_org ON org_members(org_id);

CREATE TABLE sessions (
    id           TEXT PRIMARY KEY,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                 REFERENCES orgs(id),
    user_id      VARCHAR(30) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    csrf         TEXT NOT NULL DEFAULT '',
    token_hash   TEXT NOT NULL DEFAULT '', -- peppered sha256 of the bearer token; '' = pre-PW row
    name         TEXT NOT NULL DEFAULT '',
    created_at   BIGINT NOT NULL,
    expires_at   BIGINT NOT NULL,
    last_used_at BIGINT
);
-- Partial UNIQUE: token_hash '' (legacy/hand-inserted empties) never
-- collides — only real token hashes participate.
CREATE UNIQUE INDEX ix_sessions_token ON sessions(token_hash) WHERE token_hash <> '';
CREATE INDEX ix_sessions_user ON sessions(user_id);

-- OIDC identity binding (add-mcp-oidc): (issuer, sub) -> user on FIRST
-- login — a later email change at the IdP can never silently remap the
-- SSO onto a different account. The binding follows the user's deletion.
CREATE TABLE oidc_identities (
    issuer     TEXT NOT NULL,
    sub        TEXT NOT NULL,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    user_id    VARCHAR(30) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email      TEXT NOT NULL DEFAULT '', -- the claim at LINK time (audit trail)
    linked_at  BIGINT NOT NULL,
    PRIMARY KEY (issuer, sub)
);
CREATE INDEX ix_oidc_identities_user ON oidc_identities(user_id);

CREATE TABLE groups (
    id          VARCHAR(30) PRIMARY KEY, -- grp_ + ULID body
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    name        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL
);

CREATE TABLE group_members (
    group_id VARCHAR(30) NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    user_id  VARCHAR(30) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id   VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    added_at BIGINT NOT NULL,
    PRIMARY KEY (group_id, user_id)
);
CREATE INDEX ix_group_members_user ON group_members(user_id);

CREATE TABLE defects (
    id          VARCHAR(30) PRIMARY KEY, -- dfc_ + ULID body
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id),
    title       TEXT NOT NULL DEFAULT '',
    state       TEXT NOT NULL DEFAULT 'new'
                CHECK (state IN ('new', 'known', 'fixed', 'verified', 'invalid')),
    category    TEXT NOT NULL DEFAULT 'product'
                CHECK (category IN ('product', 'test', 'env', 'known')),
    created_by  TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL,
    -- matching engine (add-triage-defects); fp_type (add-fingerprint-types)
    -- names which fingerprint TYPE the stored hash speaks (top | bottom |
    -- case_top | case_bottom | plugin:<id>): the defect's own key is
    -- (fp_type, fingerprint) — tier 2 matches on the pair, so a project
    -- whose matching type flips never collides old rows with new ones.
    fingerprint TEXT NOT NULL DEFAULT '',
    fp_type     TEXT NOT NULL DEFAULT 'top',
    message     TEXT NOT NULL DEFAULT '',
    fixed_at    BIGINT,
    verified_at BIGINT,
    occurrences BIGINT NOT NULL DEFAULT 0,
    last_occurrence_at BIGINT,
    -- signature transparency + editable overrides (add-triage-signature-ux)
    signature   TEXT NOT NULL DEFAULT '', -- normalized signature JSON
    message_key TEXT NOT NULL DEFAULT '', -- status + message lines (no case key)
    match_source TEXT NOT NULL DEFAULT 'computed'
                CHECK (match_source IN ('computed', 'override')),
    override_message TEXT NOT NULL DEFAULT '',
    override_trace  TEXT NOT NULL DEFAULT '',
    overridden_by   TEXT NOT NULL DEFAULT '',
    overridden_at   BIGINT,
    -- resolution policies (add-resolution-policies): per-defect override
    -- (JSON policy, '' = none) + the human re-open pin
    verify_override TEXT NOT NULL DEFAULT '',
    verify_exempt  INTEGER NOT NULL DEFAULT 0,
    -- milestone stamps (add-analytics-foundations): the release context of
    -- the defect's lifecycle edges, stamped ONCE at the transition — the
    -- run's assigned milestone at first occurrence (introduced) and at the
    -- fixed transition (fixed). NULL = unassigned run / not yet stamped;
    -- "regressed in 1.4 after fixed in 1.3" is these two columns + names.
    introduced_milestone_id VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
    fixed_milestone_id      VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL
);
CREATE INDEX ix_defects_fingerprint ON defects(project_id, fingerprint);
CREATE INDEX ix_defects_fp_typed ON defects(project_id, fp_type, fingerprint);
CREATE INDEX ix_defects_message_key ON defects(project_id, message_key)
    WHERE message_key <> '' AND match_source = 'computed';
CREATE INDEX ix_defects_introduced ON defects(project_id, introduced_milestone_id)
    WHERE introduced_milestone_id IS NOT NULL;
CREATE INDEX ix_defects_fixed_ms ON defects(project_id, fixed_milestone_id)
    WHERE fixed_milestone_id IS NOT NULL;

CREATE TABLE defect_links (
    defect_id  VARCHAR(30) NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    case_id    TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    created_at BIGINT NOT NULL,
    PRIMARY KEY (defect_id, case_id)
);
CREATE INDEX ix_defect_links_case ON defect_links(case_id);

CREATE TABLE defect_scopes (
    id          TEXT PRIMARY KEY,
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    defect_id   VARCHAR(30) NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    scope_type  TEXT NOT NULL CHECK (scope_type IN ('label', 'rsql', 'project')),
    scope_value TEXT NOT NULL DEFAULT ''
);

-- Triage action log: nullable defect/result refs (NULL passes the FK; the
-- ''-sentinel shape the pre-tenancy rebuild replaced never exists here).
CREATE TABLE triage (
    id         TEXT PRIMARY KEY,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    defect_id  VARCHAR(30) REFERENCES defects(id) ON DELETE CASCADE,
    result_id  VARCHAR(30) REFERENCES test_results(id) ON DELETE CASCADE,
    actor      TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL
);

CREATE TABLE mutes (
    id         TEXT PRIMARY KEY,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    case_id    TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    scope      TEXT NOT NULL DEFAULT '',
    reason     TEXT NOT NULL DEFAULT '',
    until BIGINT, -- unix ms; NULL = no expiry
    defect_id  TEXT NOT NULL DEFAULT '', -- defect-driven mutes (lift on fixed)
    created_by TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL
);
CREATE INDEX ix_mutes_case ON mutes(project_id, case_id);
CREATE INDEX ix_mutes_defect ON mutes(defect_id);
-- One defect-driven mute per (case, defect): inserts use ON CONFLICT DO
-- NOTHING, so a dual-consumer race replaying the same event cannot mint
-- duplicates. Manual mutes (defect_id = '') sit outside the index.
CREATE UNIQUE INDEX uq_mutes_case_defect ON mutes(case_id, defect_id) WHERE defect_id <> '';

CREATE TABLE plugin_state (
    plugin     TEXT NOT NULL,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,
    updated_at BIGINT NOT NULL,
    PRIMARY KEY (plugin, key)
);

CREATE TABLE plugin_registrations (
    id            TEXT PRIMARY KEY,
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                  REFERENCES orgs(id),
    kind          TEXT NOT NULL CHECK (kind IN ('wasm', 'js-action', 'sidecar')),
    version       TEXT NOT NULL DEFAULT '',
    config_hash   TEXT NOT NULL DEFAULT '',
    enabled       INTEGER NOT NULL DEFAULT 1,
    registered_at BIGINT NOT NULL
);

-- +goose Down
DROP TABLE plugin_registrations;
DROP TABLE plugin_state;
DROP TABLE mutes;
DROP TABLE triage;
DROP TABLE defect_scopes;
DROP TABLE defect_links;
DROP TABLE defects;
DROP TABLE group_members;
DROP TABLE groups;
DROP TABLE oidc_identities;
DROP TABLE org_members;
DROP TABLE sessions;
DROP TABLE users;
