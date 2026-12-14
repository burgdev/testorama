-- +goose Up
-- Core data plane (spec 01): the tenancy root, spaces, projects (real and
-- virtual), testruns, results, labels, attachments, the run-file registry
-- (idempotency/versioning), the event outbox and the run-purge tombstones.
--
-- ALPHA FRESH-SCHEMA POLICY (owner ruling, add-orgs-tenancy): this file
-- creates the FINAL orgs-tenancy shape directly — "as if orgs existed
-- from day one". Columns and tables introduced by later changes are
-- folded into their owning CREATE here (no ALTER chains, no backfills):
--   add-virtual-projects  — projects.kind + the side tables (reworked by
--                           add-orgs-tenancy rule 6: virtual projects ARE
--                           projects rows; the vp_ guard retired)
--   add-run-verdict-known-fails — testruns cnt_known_fails/cnt_new_fails
--   add-quality-gates     — testruns gate_outcome/gate_json
--   add-deletion-hiding   — hidden/purge columns (runs, results, cases)
--   add-storage-analytics-retention — testruns.pinned
--   add-storage-ops       — attachments.deleted_at, test_results.raw_deleted_at
--   add-spaces            — the spaces table itself lives HERE (it is the
--                           FK root for projects.space_id); 00028 owns the
--                           space roles + settings
--   add-analytics-foundations — the milestone plane (milestones,
--                           milestone_aliases, milestone_cases,
--                           testrun_derived), testruns.milestone_id/
--                           milestone_source, and the failure projection
--                           columns on test_results (message_key,
--                           defect_id, ai_verdict)
--
-- The orgs-tenancy law baked in (design rules 1-11):
--   * org_id VARCHAR(30) NOT NULL (DEFAULT = the seeded default org;
--     slice 2's middleware replaces the stamp with the caller's org) with
--     FK to orgs(id) on EVERY table.
--   * ONE id grammar: registry prefixes + 26-char Crockford base32 ULID
--     body, VARCHAR(30). run_/res_ ids are minted deterministically at
--     ingest (rule 2); case ids keep their deterministic c-hash24 shape.
--   * Hot-plane dual keys (rule 4): internal bigint rid/lid inside the
--     composite partition-shaped PK (created_at, bigint — rule 11), never
--     exposed; public id / natural key UNIQUE. SQLite cannot express
--     GENERATED ALWAYS AS IDENTITY in shared portable DDL (rule 3 bans
--     dialect forks), so the app derives rid/lid deterministically
--     (model.InternalRid).
--   * Slugs (rule 5/6b): orgs/spaces/projects ONLY. project.slug is
--     display/lookup, never an FK; uniqueness per SPACE (grouped) / per
--     ORG (ungrouped) via two partial indexes (SQL NULLs are distinct —
--     a plain composite would not enforce the ungrouped case).
--   * Blob keys {org}/blobs/{sha256}; the ledger is keyed (org_id, hash);
--     cross-org dedupe FORBIDDEN (rule 7b).
--
-- Portability rules (architecture §3.1): TEXT ids (VARCHAR(30) where the
-- 30-char grammar law applies), BIGINT unix-millisecond timestamps,
-- INTEGER 0/1 booleans, TEXT JSON, partial indexes OK (SQLite 3.8+/PG
-- 9.0+). No SERIAL, no PG-only types, one DDL for both dialects.

-- --- the tenancy root -------------------------------------------------------

CREATE TABLE orgs (
    id         VARCHAR(30) PRIMARY KEY, -- org_ + ULID body
    slug       TEXT NOT NULL UNIQUE,    -- the URL identity (subdomain label)
    name       TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL          -- unix ms
);
-- The migration-seeded default org: slice 1 stamps it via column DEFAULTs
-- (kept in sync with model.DefaultOrgID); slice 2's org resolution
-- replaces the stamp, and boot-time creation covers EMPTY installs.
INSERT INTO orgs (id, slug, name, created_at)
VALUES ('org_00000000000000000000000001', 'default', 'default', 0);

-- --- org settings (add-rbac-model plane 1) ---------------------------------
-- Per-org governance settings KV (org email, OIDC, retention,
-- analytics toggle, sharing.public — default OFF for every key:
-- absence IS the default; nothing is seeded). Keyed (org_id, key):
-- unlike the instance `settings` table (name-PK, the SMTP/storage/
-- license plane), org settings are per-org rows by construction.
-- The sharing.public key gates the public-dashboard tier (dashboard
-- slice E consumes it; this change ships the storage + default).
CREATE TABLE org_settings (
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    key        TEXT NOT NULL,
    value      TEXT NOT NULL DEFAULT '',
    updated_at BIGINT NOT NULL,
    updated_by TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (org_id, key)
);

-- --- spaces (add-spaces; table lives here as the projects FK root) ----------

CREATE TABLE spaces (
    id          VARCHAR(30) PRIMARY KEY, -- spc_ + ULID body
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    slug        TEXT NOT NULL DEFAULT '',  -- '' = slugless row, outside the namespace
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    position    INTEGER NOT NULL DEFAULT 0, -- display order in pickers
    created_at  BIGINT NOT NULL             -- unix ms
);
-- Slug uniqueness per ORG (rule 6b). Partial form: slugless rows (direct
-- tool/test inserts) stay legal — every real space gets its slug at
-- creation; renames move it (slice 3 owns the slug rules + forwarding).
CREATE UNIQUE INDEX uq_spaces_org_slug ON spaces(org_id, slug) WHERE slug <> '';

-- --- projects (real + virtual rows; add-orgs-tenancy rule 6) ----------------

CREATE TABLE projects (
    id          TEXT PRIMARY KEY,          -- pro_ + ULID body once minted
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    slug        TEXT NOT NULL DEFAULT '',  -- display/lookup ONLY, never an FK
    space_id    VARCHAR(30) REFERENCES spaces(id) ON DELETE SET NULL, -- NULL = ungrouped
    kind        TEXT NOT NULL DEFAULT 'real'
                CHECK (kind IN ('real', 'virtual')),
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL            -- unix ms
);
-- Slug uniqueness per SPACE (grouped) / per ORG (ungrouped). SQL NULLs are
-- distinct, so the ungrouped case needs its own partial index (rule 5).
-- Both indexes cover both kinds — one slug namespace per space (rule 6).
-- slug='' (a slugless row — only direct tool/test inserts; every creator
-- sets one) sits OUTSIDE the namespace so degenerate rows stay legal.
CREATE UNIQUE INDEX uq_projects_slug_space
    ON projects(space_id, slug) WHERE space_id IS NOT NULL AND slug <> '';
CREATE UNIQUE INDEX uq_projects_slug_org
    ON projects(org_id, slug) WHERE space_id IS NULL AND slug <> '';
CREATE INDEX ix_projects_space ON projects(space_id);

-- --- milestones (add-analytics-foundations) ---------------------------------
-- Cold-plane entities: plain minted ids (mst_ + ULID body — NO hash
-- dual-key; milestones are data, not content-addressed), one name per
-- project, statuses open|released|archived, kinds milestone|iteration
-- (iterations carry date windows and take NO run assignment — membership
-- is computed created_at ∈ window). origin records who minted the entity:
-- ingest (auto-materialize on first sight), manual (operator), tracker
-- (Phase B pull). testruns.milestone_id references this table below.
CREATE TABLE milestones (
    id          VARCHAR(30) PRIMARY KEY, -- mst_ + ULID body
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id),
    name        TEXT NOT NULL,
    kind        TEXT NOT NULL DEFAULT 'milestone'
                CHECK (kind IN ('milestone', 'iteration')),
    status      TEXT NOT NULL DEFAULT 'open'
                CHECK (status IN ('open', 'released', 'archived')),
    origin      TEXT NOT NULL DEFAULT 'manual'
                CHECK (origin IN ('manual', 'ingest', 'tracker')),
    tracker_ref TEXT NOT NULL DEFAULT '',  -- tracker-side id/URL (Phase B pull)
    starts_at   BIGINT,                    -- iteration window start (unix ms)
    ends_at     BIGINT,                    -- iteration window end (unix ms)
    released_at BIGINT,                    -- set at the released transition
    -- The milestone verdict (section 2, rollup lane): the ordered rule over
    -- milestone_cases (new failed > broken > known > unknown/not-run >
    -- passed — db.RecomputeMilestoneVerdict is the single writer),
    -- recomputed on run finish / assignment changes, FROZEN at released
    -- (the same snapshot posture as the run verdict). NULL = no case
    -- stamps yet (no data, no verdict).
    verdict    TEXT
                CHECK (verdict IS NULL OR verdict IN ('failed', 'broken', 'known', 'unknown', 'passed')),
    verdict_at BIGINT,                     -- last verdict (re)compute
    description TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL,
    updated_by  TEXT NOT NULL DEFAULT '',
    UNIQUE (project_id, name)
);
CREATE INDEX ix_milestones_project ON milestones(project_id, status, created_at, id);

-- Rename/merge memory: an old name keeps resolving after a merge or
-- rename, so a later ingest of the old name (CI still on the typo, the
-- pre-rename tag) lands on the SAME entity instead of forking a new one.
-- One name resolves to at most one milestone per project (PK); aliases
-- never chain (a row points at a milestone id, never at another alias).
CREATE TABLE milestone_aliases (
    project_id   TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                 REFERENCES orgs(id),
    milestone_id VARCHAR(30) NOT NULL REFERENCES milestones(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    created_at   BIGINT NOT NULL,
    created_by   TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, name)
);

-- --- testruns ---------------------------------------------------------------

CREATE TABLE testruns (
    id              VARCHAR(30) PRIMARY KEY, -- run_ + ULID body (deterministic mint)
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                    REFERENCES orgs(id),
    project_id      TEXT NOT NULL REFERENCES projects(id),
    external_ref    TEXT,              -- (project, external_ref) is testrun identity (spec 01)
    title           TEXT NOT NULL DEFAULT '',
    lifecycle       TEXT NOT NULL DEFAULT 'live'
                    CHECK (lifecycle IN ('live', 'finished', 'closed')),
    finish_reason   TEXT
                    CHECK (finish_reason IS NULL
                        OR finish_reason IN ('explicit', 'implicit-batch', 'heartbeat', 'timeout')),
    finished_at BIGINT,           -- unix ms
    created_at BIGINT NOT NULL,  -- unix ms
    started_at BIGINT,           -- min result start (ms)
    ended_at BIGINT,           -- max result stop (ms)
    verdict         TEXT               -- derived; never a bare "status" on testruns
                    CHECK (verdict IS NULL
                        OR verdict IN ('failed', 'broken', 'unknown', 'passed', 'skipped')),
    result_seq BIGINT NOT NULL DEFAULT 0, -- per-testrun ingest order; latest seq wins per case
    cnt_passed BIGINT NOT NULL DEFAULT 0,
    cnt_failed BIGINT NOT NULL DEFAULT 0,
    cnt_broken BIGINT NOT NULL DEFAULT 0,
    cnt_skipped BIGINT NOT NULL DEFAULT 0,
    cnt_unknown BIGINT NOT NULL DEFAULT 0,
    cnt_total BIGINT NOT NULL DEFAULT 0,
    cnt_flaky BIGINT NOT NULL DEFAULT 0,
    cnt_known_fails BIGINT NOT NULL DEFAULT 0, -- fail-knowledge snapshot (add-run-verdict-known-fails)
    cnt_new_fails BIGINT NOT NULL DEFAULT 0,
    normalizer      TEXT NOT NULL DEFAULT '',
    transform_chain TEXT NOT NULL DEFAULT '[]', -- JSON [{kind,id,version}]
    gate_outcome    TEXT NOT NULL DEFAULT ''    -- finish-time gate evaluation (add-quality-gates)
                    CHECK (gate_outcome IN ('', 'passed', 'violated')),
    gate_json       TEXT NOT NULL DEFAULT '',
    hidden          INTEGER NOT NULL DEFAULT 0, -- decision state (add-deletion-hiding)
    hidden_by       TEXT NOT NULL DEFAULT '',
    hidden_at       BIGINT,
    hidden_reason   TEXT NOT NULL DEFAULT '',
    purge           INTEGER NOT NULL DEFAULT 0,
    pinned          INTEGER NOT NULL DEFAULT 0, -- retention pin (add-storage-analytics-retention)
    milestone_id     VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL, -- release assignment (add-analytics-foundations)
    milestone_source TEXT -- who assigned: 'source' (rule-derived) | 'manual'; manual always wins
                    CHECK (milestone_source IS NULL OR milestone_source IN ('source', 'manual'))
);
-- Test run identity: one testrun per (project, external_ref). NULL external_ref is
-- tolerated (spec 01 failure table: WARN, idempotent per API key) — partial
-- unique index keeps multiple NULLs legal on both SQLite and Postgres.
CREATE UNIQUE INDEX uq_testruns_project_ref
    ON testruns(project_id, external_ref) WHERE external_ref IS NOT NULL;
CREATE INDEX ix_testruns_project ON testruns(project_id, created_at);
-- Milestone-scoped run lists + the rollup's most important grouping key
-- (partial: unassigned runs — the majority — never ride the index).
CREATE INDEX ix_testruns_milestone ON testruns(milestone_id)
    WHERE milestone_id IS NOT NULL;
-- Invariant kept by the service layer: milestone_id IS NULL ⟺
-- milestone_source IS NULL. ON DELETE SET NULL is the belt for orphaned
-- rows only — the delete guard refuses milestones with assigned runs
-- (merge or unassign first), so the pair never drifts in practice.

CREATE TABLE testrun_properties (
    testrun_id VARCHAR(30) NOT NULL REFERENCES testruns(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    key       TEXT NOT NULL,
    value     TEXT NOT NULL,
    source    TEXT NOT NULL DEFAULT 'file', -- file | executor | ci | api | transform:<id>
    PRIMARY KEY (testrun_id, key, source)
);

-- Derived property values (add-analytics-foundations): the named-group
-- projection of one typed run property (property_keys.regex), materialized
-- on first parse — `version` = 1.2.3-rc.4 under the semver preset becomes
-- rows version.major=1, version.minor=2, version.patch=3. Synthetic keys
-- never enter testrun_properties (the user's property space stays
-- verbatim); num_value carries the typed numeric projection for int/float
-- groups so RSQL comparisons hit an indexable column.
CREATE TABLE testrun_derived (
    testrun_id VARCHAR(30) NOT NULL REFERENCES testruns(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    key        TEXT NOT NULL,          -- <parent>.<group>, e.g. version.major
    value      TEXT NOT NULL,          -- the group's matched text
    num_value  REAL,                   -- int/float/date-ms projection; NULL for text groups
    PRIMARY KEY (testrun_id, key)
);
CREATE INDEX ix_testrun_derived_key ON testrun_derived(key, num_value);

CREATE TABLE test_cases (
    id                   TEXT PRIMARY KEY, -- deterministic c-hash24 (stable-key chain)
    org_id               VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                         REFERENCES orgs(id),
    project_id           TEXT NOT NULL REFERENCES projects(id),
    stable_key           TEXT NOT NULL,   -- winning key from the stable-key chain (spec 01)
    key_kind             TEXT NOT NULL
                         CHECK (key_kind IN ('testcase-id', 'history-id', 'full-name-hash')),
    full_name            TEXT NOT NULL DEFAULT '',
    name                 TEXT NOT NULL DEFAULT '',
    first_seen_testrun_id VARCHAR(30) NOT NULL DEFAULT '',
    first_seen_at BIGINT NOT NULL, -- unix ms
    hidden          INTEGER NOT NULL DEFAULT 0, -- decision state (add-deletion-hiding)
    hidden_by       TEXT NOT NULL DEFAULT '',
    hidden_at       BIGINT,
    hidden_reason   TEXT NOT NULL DEFAULT '',
    purge           INTEGER NOT NULL DEFAULT 0,
    UNIQUE (project_id, stable_key)
);

-- Per-milestone per-case final state (add-analytics-foundations): the
-- post-retention "what was in 1.2.3" answer — survives run pruning because
-- testrun_id carries NO FK (the referenced run may be gone). Maintained by
-- the rollup lane (section 2): final status of the case's latest result in
-- an assigned run of the milestone, plus its known-fail flag.
CREATE TABLE milestone_cases (
    milestone_id VARCHAR(30) NOT NULL REFERENCES milestones(id) ON DELETE CASCADE,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                 REFERENCES orgs(id),
    project_id   TEXT NOT NULL,
    case_id      TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    testrun_id   VARCHAR(30) NOT NULL DEFAULT '', -- NO FK: may outlive the run
    status       TEXT NOT NULL
                  CHECK (status IN ('passed', 'failed', 'broken', 'skipped', 'unknown')),
    known        INTEGER NOT NULL DEFAULT 0, -- fail linked to an open defect at stamp time
    created_at   BIGINT NOT NULL,
    updated_at   BIGINT NOT NULL,
    PRIMARY KEY (milestone_id, case_id)
);
CREATE INDEX ix_milestone_cases_case ON milestone_cases(case_id);

-- THE hot plane (rules 4 + 11): internal bigint rid inside the composite
-- PK (partition-shaped from day one), public res_ id UNIQUE, idempotent
-- ON CONFLICT unchanged. rid is derived deterministically in the app
-- (model.InternalRid) — never exposed (no API/URL/event/export/log).
CREATE TABLE test_results (
    rid             BIGINT NOT NULL,      -- storage-tier, NEVER exposed
    id              VARCHAR(30) NOT NULL UNIQUE, -- res_ + ULID body (deterministic mint)
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                    REFERENCES orgs(id),
    testrun_id      VARCHAR(30) NOT NULL REFERENCES testruns(id) ON DELETE CASCADE,
    project_id      TEXT NOT NULL,
    case_id         TEXT NOT NULL REFERENCES test_cases(id),
    filename        TEXT NOT NULL,         -- source file within the upload batch
    seq             INTEGER NOT NULL,      -- per-testrun ingest order; retry = lower seq
    status          TEXT NOT NULL
                    CHECK (status IN ('passed', 'failed', 'broken', 'skipped', 'unknown')),
    name            TEXT NOT NULL DEFAULT '',
    full_name       TEXT NOT NULL DEFAULT '',
    stage           TEXT NOT NULL DEFAULT '',
    message         TEXT NOT NULL DEFAULT '',
    trace           TEXT NOT NULL DEFAULT '',
    start_ms BIGINT NOT NULL DEFAULT 0,
    stop_ms BIGINT NOT NULL DEFAULT 0,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    retry_of        VARCHAR(30) NOT NULL DEFAULT '', -- earlier result id for same case+testrun
    is_latest       INTEGER NOT NULL DEFAULT 1,
    flaky           INTEGER NOT NULL DEFAULT 0,
    flaky_hint      INTEGER NOT NULL DEFAULT 0, -- parser-level flaky (e.g. surefire rerun)
    history_id      TEXT NOT NULL DEFAULT '',
    test_case_id    TEXT NOT NULL DEFAULT '',
    stable_key      TEXT NOT NULL DEFAULT '',
    parameters_json TEXT NOT NULL DEFAULT '[]',
    steps_json      TEXT NOT NULL DEFAULT '[]',
    links_json      TEXT NOT NULL DEFAULT '[]',
    normalizer      TEXT NOT NULL DEFAULT '', -- e.g. "allure2@1" (recorded per result)
    attachments_json TEXT NOT NULL DEFAULT '[]', -- declared refs; late batches link by source name
    created_at BIGINT NOT NULL,          -- unix ms; PK lead (partition shape)
    raw_deleted_at  BIGINT,              -- raw-pruned marker (add-storage-ops)
    hidden          INTEGER NOT NULL DEFAULT 0, -- decision state (add-deletion-hiding)
    hidden_by       TEXT NOT NULL DEFAULT '',
    hidden_at       BIGINT,
    hidden_reason   TEXT NOT NULL DEFAULT '',
    purge           INTEGER NOT NULL DEFAULT 0,
    -- failure projection (add-analytics-foundations): the normalized
    -- message identity (status + first normalized message line — the
    -- triage message tier's shape) groups unconfirmed failures by reason
    -- without a defect; defect_id is the MATCH-TIME defect snapshot
    -- (non-empty = known fail at match), frozen like cnt_known_fails and
    -- re-stamped only on explicit re-match. ai_verdict is the optional
    -- free-text AI contract column (verdict + next-action JSON, supplied
    -- by external runners/plugins — never by Testorama).
    message_key TEXT NOT NULL DEFAULT '',
    defect_id   VARCHAR(30) NOT NULL DEFAULT '',
    ai_verdict  TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (created_at, rid)
);
CREATE INDEX ix_results_testrun ON test_results(testrun_id, seq);
CREATE INDEX ix_results_case ON test_results(case_id);
CREATE INDEX ix_results_filename ON test_results(testrun_id, filename);
CREATE INDEX ix_results_message_key ON test_results(message_key)
    WHERE message_key <> '';
CREATE INDEX ix_results_defect ON test_results(defect_id) WHERE defect_id <> '';

CREATE TABLE test_labels (
    lid        BIGINT NOT NULL,      -- storage-tier, NEVER exposed
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    value      TEXT NOT NULL, -- malformed (value-less) labels are skipped at parse, never stored
    created_at BIGINT NOT NULL, -- unix ms; PK lead (partition shape)
    PRIMARY KEY (created_at, lid),
    UNIQUE (result_id, name, value) -- idempotency target
);
CREATE INDEX ix_labels_name_value ON test_labels(name, value);

-- Attachment refs (hot plane; rule 4). stored_at doubles as the created_at
-- lead of the composite PK. ref is the ORG-SCOPED blob key
-- {org}/blobs/{sha256} (rule 7b — cross-org dedupe forbidden).
CREATE TABLE attachments (
    rid         BIGINT NOT NULL,      -- storage-tier, NEVER exposed
    id          TEXT NOT NULL UNIQUE,
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    project_id  TEXT NOT NULL,
    testrun_id  VARCHAR(30) NOT NULL,
    result_id   VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    mime        TEXT NOT NULL DEFAULT '',
    size BIGINT NOT NULL DEFAULT 0,
    hash       TEXT NOT NULL, -- sha256 hex
    ref        TEXT NOT NULL, -- {org}/blobs/{sha256} — org-scoped, deduped within the org only
    stored_at BIGINT NOT NULL,  -- unix ms; PK lead (partition shape)
    deleted_at BIGINT,          -- retention tombstone (add-storage-ops)
    PRIMARY KEY (stored_at, rid),
    UNIQUE (result_id, name, hash) -- one ref row per result attachment; the BLOB is what dedupes
);
CREATE INDEX ix_attachments_hash ON attachments(hash);

-- Run-file registry (batch + per-file status; (testrun, filename)+hash
-- idempotency). Rows are per upload attempt (bound to the batch); exactly
-- one non-noop row per immutable version is enforced by the partial unique
-- index below — noop re-upload attempts repeat the version bound to their
-- own batch.
CREATE TABLE upload_batches (
    id           TEXT PRIMARY KEY,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                 REFERENCES orgs(id),
    project_id   TEXT NOT NULL,
    testrun_id   VARCHAR(30) NOT NULL,
    live         INTEGER NOT NULL DEFAULT 0,
    transform_skipped INTEGER NOT NULL DEFAULT 0, -- a fail-open hook was skipped (spec 02 flag)
    created_at BIGINT NOT NULL,
    completed_at BIGINT
);

CREATE TABLE upload_files (
    id           TEXT PRIMARY KEY,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                 REFERENCES orgs(id),
    batch_id     TEXT NOT NULL REFERENCES upload_batches(id) ON DELETE CASCADE,
    testrun_id   VARCHAR(30) NOT NULL,
    project_id   TEXT NOT NULL,
    filename     TEXT NOT NULL,        -- original name; storage key may carry a -vN suffix
    version      INTEGER NOT NULL,     -- 1, 2, ... immutable raw versions
    content_hash TEXT NOT NULL,
    size BIGINT NOT NULL,
    storage_key  TEXT NOT NULL,
    status       TEXT NOT NULL
                 CHECK (status IN ('stored', 'indexed', 'noop', 'quarantined', 'error')),
    detail       TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL,
    UNIQUE (batch_id, filename, version)
);
CREATE INDEX ix_upload_files_latest ON upload_files(testrun_id, filename, version);
-- Version allocation runs inside the write transaction behind the testrun-row
-- lock, so this is the belt-and-braces guard: at most one non-noop row per
-- stored version — a racing writer maps the conflict to the retry path
-- (spec 01 failure table).
CREATE UNIQUE INDEX uq_upload_files_version
    ON upload_files(testrun_id, filename, version) WHERE status != 'noop';

-- event_outbox: persistence for SSE resume / webhook replay (spec 05 consumes
-- later; this change only writes). Time-ordered ids (the per-tx sequencer)
-- double as sequence; org_id stamped.
CREATE TABLE event_outbox (
    id         TEXT PRIMARY KEY,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    event_type TEXT NOT NULL,
    project_id TEXT NOT NULL DEFAULT '',
    testrun_id VARCHAR(30) NOT NULL DEFAULT '',
    actor      TEXT NOT NULL DEFAULT 'system',
    payload    TEXT NOT NULL, -- versioned JSON (spec 10)
    created_at BIGINT NOT NULL
);
CREATE INDEX ix_outbox_created ON event_outbox(created_at, id);
CREATE INDEX ix_outbox_type ON event_outbox(event_type, id);

-- +goose Down
DROP TABLE milestone_cases;
DROP TABLE upload_files;
DROP TABLE upload_batches;
DROP TABLE event_outbox;
DROP TABLE attachments;
DROP TABLE test_labels;
DROP TABLE test_results;
DROP TABLE testrun_derived;
DROP TABLE testrun_properties;
DROP TABLE testruns;
DROP TABLE milestone_aliases;
DROP TABLE milestones;
DROP TABLE test_cases;
DROP TABLE projects;
DROP TABLE spaces;
DROP TABLE org_settings;
DROP TABLE orgs;
