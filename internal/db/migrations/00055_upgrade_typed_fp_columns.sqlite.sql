-- +goose NO TRANSACTION
-- 00055_upgrade_typed_fp_columns (openspec fix-migration-upgrade-path):
-- the typed-fingerprint + case-view columns reach EXISTING databases.
--
-- THE BUG this heals (the owner hit it live on the demo, 2026-11-21:
-- "list defects: SQL logic error: no such column: fp_type"):
-- add-fingerprint-types and add-case-view FOLDED their columns into the
-- applied base CREATEs (00002 defects.fp_type + ix_defects_fp_typed,
-- 00006 triage_suggestions.fp_type + the typed uq_suggestions_live_fp,
-- the typed alias PK and the 'attach' source tier, 00024
-- case_comments.parent_id) instead of shipping new migrations — fresh
-- databases got the typed shape, UPGRADED databases (goose marks the
-- versions applied, the tables stay old) break at the first typed-fp
-- query. add-categories-import folded 'category' into 00006's kind
-- CHECK the same way. This migration converges pre-typed databases to
-- the fresh shape — it is the generalized form of the SQL that healed
-- the demo by hand (new table + copy + drop + rename, verified there).
--
-- SHAPE TOLERANCE (required, not idempotency-for-taste): goose applies
-- this file on EVERY fresh install too, where 00002/00006/00024 have
-- already created the typed shape — a plain ALTER ADD COLUMN would die
-- with "duplicate column name" on every fresh database. So each of the
-- four touched tables is RECREATED in its final fresh shape with the
-- data copied through an explicit old-shape column list: the typed
-- columns are supplied by their column DEFAULTs (fp_type 'top' — the
-- pre-typed world only ever spoke the top tier; parent_id NULL). On a
-- fresh database the tables are empty at this point in the chain, so
-- the copy is a no-op and the schema lands byte-for-byte as before.
-- Already-hand-healed databases that run this file will have existing
-- typed rows reset to 'top' and may collide on the typed alias PK —
-- stamp those for version 55 instead of running it (one goose_db_version
-- insert); see the change's proposal.
--
-- THE DANCE, per table (the recipe verified on the demo): with
-- foreign_keys OFF — BEGIN IMMEDIATE (SQLite DDL is transactional, so
-- the whole block — DROP a half-applied _new leftover, CREATE <t>_new
-- in the exact fresh shape, copy, DROP <t>, RENAME <t>_new to <t>,
-- recreate every index — commits atomically or not at all), COMMIT.
-- Per-block transactions are the crash story: a failure at ANY
-- statement leaves that table all-old (the open transaction rolls
-- back — including the DROP, so <t>_new never holds the only copy)
-- while earlier blocks stay all-new; re-running the file converges
-- (completed blocks re-copy harmlessly: their typed columns are all
-- 'top' or the tables empty — no writer runs mid-migration on the
-- serialized connection). The PRAGMAs stay OUTSIDE the blocks:
-- PRAGMA foreign_keys is a no-op inside a transaction, but once set
-- on the connection it is sticky across them (the single write
-- connection, max-open-conns=1).
-- Drop-then-rename order matters: RENAME rewrites REFERENCES clauses
-- that name the renamed table, so renaming <t> to something else would
-- repoint every child FK at the corpse; dropping <t> touches no child
-- clause text, and no clause ever names <t>_new.
--
-- NO TRANSACTION remains load-bearing: goose would otherwise wrap
-- this file in ITS transaction, and PRAGMA foreign_keys is a NO-OP
-- inside one — the drops would cascade-delete child rows
-- (defect_occurrences, defect_links, case_comment_attachments, ...).
-- This file instead runs autocommit-per-statement on the serialized
-- write connection and manages its own per-block transactions.
--
-- Zone note: triage_suggestions' final shape includes proposed_by
-- (00054, the detection-policy lane) and root_cause_key (00036) —
-- both are real ALTER-era columns every upgradeable database already
-- has, so the recreate carries them; the fresh-schema gate in
-- upgrade_00055_test pins the mirror against drift.
--
-- Coupled runtime surfaces this restores on upgraded databases (the
-- queries that fail on the old shape): triage/defects.go defectCols
-- (COALESCE(fp_type,'top') on defects), matcher.go's
-- ON CONFLICT (project_id, fp_type, fingerprint) WHERE kind =
-- 'fingerprint'... (uq_suggestions_live_fp must be typed), the alias
-- upserts ON CONFLICT (project_id, fp_type, fingerprint) (the typed
-- PK), and categories.go's kind='category' writes (the CHECK + the
-- uq_suggestions_category index).

-- +goose Up
PRAGMA foreign_keys = OFF;

-- --- defects: fp_type TEXT NOT NULL DEFAULT 'top' --------------------
-- Final shape = 00002's CREATE (fp_type between fingerprint and
-- message) + 00036's appended root_cause_key.
BEGIN IMMEDIATE;
DROP TABLE IF EXISTS defects_new;
CREATE TABLE defects_new (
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
    fixed_milestone_id      VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
    -- root-cause key (00036): the always-computed bottom-anchored signature
    root_cause_key TEXT NOT NULL DEFAULT ''
);
-- Old-shape column list (every column a pre-typed database has; fp_type
-- rides the DEFAULT 'top' backfill).
INSERT INTO defects_new
    (id, org_id, project_id, title, state, category, created_by,
     created_at, updated_at, fingerprint, message, fixed_at, verified_at,
     occurrences, last_occurrence_at, signature, message_key,
     match_source, override_message, override_trace, overridden_by,
     overridden_at, verify_override, verify_exempt,
     introduced_milestone_id, fixed_milestone_id, root_cause_key)
SELECT
    id, org_id, project_id, title, state, category, created_by,
    created_at, updated_at, fingerprint, message, fixed_at, verified_at,
    occurrences, last_occurrence_at, signature, message_key,
    match_source, override_message, override_trace, overridden_by,
    overridden_at, verify_override, verify_exempt,
    introduced_milestone_id, fixed_milestone_id, root_cause_key
FROM defects;
DROP TABLE defects;
ALTER TABLE defects_new RENAME TO defects;
CREATE INDEX ix_defects_fingerprint ON defects(project_id, fingerprint);
CREATE INDEX ix_defects_fp_typed ON defects(project_id, fp_type, fingerprint);
CREATE INDEX ix_defects_message_key ON defects(project_id, message_key)
    WHERE message_key <> '' AND match_source = 'computed';
CREATE INDEX ix_defects_introduced ON defects(project_id, introduced_milestone_id)
    WHERE introduced_milestone_id IS NOT NULL;
CREATE INDEX ix_defects_fixed_ms ON defects(project_id, fixed_milestone_id)
    WHERE fixed_milestone_id IS NOT NULL;
CREATE INDEX ix_defects_root_cause ON defects(project_id, root_cause_key);
CREATE INDEX ix_defects_project_updated
    ON defects(project_id, updated_at DESC, id);
CREATE INDEX ix_defects_suffix ON defects(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));
COMMIT;

-- --- triage_suggestions: fp_type + the 'category' kind ----------------
-- Final shape = 00006's CREATE (fp_type between signature and anchor_at,
-- kind CHECK with 'category', all four partial uniques) + 00037's
-- appended root_cause_key + 00054's appended proposed_by.
BEGIN IMMEDIATE;
DROP TABLE IF EXISTS triage_suggestions_new;
CREATE TABLE triage_suggestions_new (
    id             VARCHAR(30) PRIMARY KEY, -- sug_ + 26-char ULID body (model.PrefixSuggestion)
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                   REFERENCES orgs(id),
    project_id     TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    kind           TEXT NOT NULL CHECK (kind IN ('fingerprint', 'scope', 'verify', 'category')),
    fingerprint    TEXT NOT NULL DEFAULT '',
    defect_id      VARCHAR(30) REFERENCES defects(id) ON DELETE CASCADE,
    case_id        TEXT REFERENCES test_cases(id) ON DELETE CASCADE,
    result_id      VARCHAR(30) REFERENCES test_results(id) ON DELETE CASCADE,
    category       TEXT NOT NULL DEFAULT 'product'
                   CHECK (category IN ('product', 'test', 'env', 'known')),
    state          TEXT NOT NULL DEFAULT 'open'
                   CHECK (state IN ('open', 'dismissed', 'confirmed', 'absorbed')),
    resolution     TEXT NOT NULL DEFAULT ''
                   CHECK (resolution IN ('', 'confirm', 'confirm-into', 'merge-candidate',
                                         'pattern-absorb', 'recompute-absorb', 'recompute-fold',
                                         'retriage', 'dismiss')),
    absorbed_into  VARCHAR(30),              -- tombstone redirect: the surviving sug_ id (recompute folds)
    title          TEXT NOT NULL DEFAULT '', -- '' = derived from the sample message head, never a bare hash
    draft_message_re TEXT NOT NULL DEFAULT '',
    draft_trace_re   TEXT NOT NULL DEFAULT '',
    draft_by       TEXT NOT NULL DEFAULT '',
    draft_at       BIGINT,
    note           TEXT NOT NULL DEFAULT '',
    pinned         INTEGER NOT NULL DEFAULT 0, -- 0/1; pinned rows sort first in the queue
    dismissed_until BIGINT,                   -- NULL + dismissed = until a human reopens it
    dismissed_seen  BIGINT NOT NULL DEFAULT 0, -- occurrences counted while dismissed (the silent bump)
    dismissed_run_id VARCHAR(30) NOT NULL DEFAULT '', -- the this-run hide: hidden from exactly that run's feed
    split_from_defect VARCHAR(30) REFERENCES defects(id) ON DELETE SET NULL, -- a narrowing mint's lineage
    sample_status  TEXT NOT NULL DEFAULT '',
    sample_message TEXT NOT NULL DEFAULT '',
    sample_trace   TEXT NOT NULL DEFAULT '',
    occurrences    BIGINT NOT NULL DEFAULT 1,
    first_seen_at  BIGINT NOT NULL,
    last_seen_at   BIGINT NOT NULL,
    resolved_at    BIGINT,
    resolved_by    TEXT NOT NULL DEFAULT '',
    updated_at     BIGINT NOT NULL,
    last_result_id VARCHAR(30) NOT NULL DEFAULT '', -- idempotent occurrence counting
    confidence     TEXT NOT NULL DEFAULT '',        -- match-confidence tier
    signature      TEXT NOT NULL DEFAULT '',        -- normalized signature JSON
    fp_type        TEXT NOT NULL DEFAULT 'top',     -- the fingerprint TYPE the stored hash speaks (add-fingerprint-types)
    anchor_at      BIGINT NOT NULL DEFAULT 0,       -- verify rows: the fixed_at anchor
    root_cause_key TEXT NOT NULL DEFAULT '',        -- 00036: the raise-chain signature key
    proposed_by    TEXT NOT NULL DEFAULT ''         -- 00054: the detection policy's suggest-type recorder
);
-- Old-shape column list (pre-typed + pre-category databases have every
-- column below; fp_type rides the DEFAULT 'top' backfill).
INSERT INTO triage_suggestions_new
    (id, org_id, project_id, kind, fingerprint, defect_id, case_id,
     result_id, category, state, resolution, absorbed_into, title,
     draft_message_re, draft_trace_re, draft_by, draft_at, note, pinned,
     dismissed_until, dismissed_seen, dismissed_run_id, split_from_defect,
     sample_status, sample_message, sample_trace, occurrences,
     first_seen_at, last_seen_at, resolved_at, resolved_by, updated_at,
     last_result_id, confidence, signature, anchor_at, root_cause_key,
     proposed_by)
SELECT
    id, org_id, project_id, kind, fingerprint, defect_id, case_id,
    result_id, category, state, resolution, absorbed_into, title,
    draft_message_re, draft_trace_re, draft_by, draft_at, note, pinned,
    dismissed_until, dismissed_seen, dismissed_run_id, split_from_defect,
    sample_status, sample_message, sample_trace, occurrences,
    first_seen_at, last_seen_at, resolved_at, resolved_by, updated_at,
    last_result_id, confidence, signature, anchor_at, root_cause_key,
    proposed_by
FROM triage_suggestions;
DROP TABLE triage_suggestions;
ALTER TABLE triage_suggestions_new RENAME TO triage_suggestions;
CREATE UNIQUE INDEX uq_suggestions_live_fp
    ON triage_suggestions(project_id, fp_type, fingerprint)
    WHERE kind = 'fingerprint' AND state IN ('open', 'dismissed');
CREATE UNIQUE INDEX uq_suggestions_open_scope
    ON triage_suggestions(project_id, defect_id, case_id)
    WHERE kind = 'scope' AND state = 'open';
CREATE UNIQUE INDEX uq_suggestions_open_verify
    ON triage_suggestions(project_id, defect_id)
    WHERE kind = 'verify' AND state = 'open';
CREATE UNIQUE INDEX uq_suggestions_category
    ON triage_suggestions(project_id, title, draft_message_re, draft_trace_re)
    WHERE kind = 'category';
CREATE INDEX ix_suggestions_state ON triage_suggestions(project_id, state, kind);
CREATE INDEX ix_suggestions_queue ON triage_suggestions(project_id, pinned DESC, last_seen_at DESC);
CREATE INDEX ix_suggestions_root_cause ON triage_suggestions(project_id, root_cause_key);
CREATE INDEX ix_triage_suggestions_suffix ON triage_suggestions(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));
COMMIT;

-- --- defect_fingerprint_aliases: the typed registry PK ----------------
-- Final shape = 00006's CREATE verbatim: fp_type in the key
-- (project_id, fp_type, fingerprint) + the 'attach' source tier.
BEGIN IMMEDIATE;
DROP TABLE IF EXISTS defect_fingerprint_aliases_new;
CREATE TABLE defect_fingerprint_aliases_new (
    project_id     TEXT NOT NULL,
    fp_type        TEXT NOT NULL DEFAULT 'top',
    fingerprint    TEXT NOT NULL,
    defect_id      VARCHAR(30) NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                   REFERENCES orgs(id),
    source         TEXT NOT NULL CHECK (source IN ('confirm-into', 'merge-candidate', 'defect-merge', 'attach')),
    created_by     TEXT NOT NULL DEFAULT '',
    created_at     BIGINT NOT NULL,
    seed_result_id VARCHAR(30),
    PRIMARY KEY (project_id, fp_type, fingerprint)
);
-- Old-shape copy (the pre-typed registry): fp_type rides the DEFAULT
-- 'top' backfill — exactly the column the hand-heal carried.
INSERT INTO defect_fingerprint_aliases_new
    (project_id, fingerprint, defect_id, org_id, source, created_by,
     created_at, seed_result_id)
SELECT
    project_id, fingerprint, defect_id, org_id, source, created_by,
    created_at, seed_result_id
FROM defect_fingerprint_aliases;
DROP TABLE defect_fingerprint_aliases;
ALTER TABLE defect_fingerprint_aliases_new RENAME TO defect_fingerprint_aliases;
CREATE INDEX ix_fp_alias_defect ON defect_fingerprint_aliases(defect_id);
COMMIT;

-- --- case_comments: the threaded parent_id ----------------------------
-- Final shape = 00024's CREATE verbatim (parent_id + the self FK).
BEGIN IMMEDIATE;
DROP TABLE IF EXISTS case_comments_new;
CREATE TABLE case_comments_new (
    id          TEXT PRIMARY KEY,
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
            REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    case_id     TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    author      TEXT NOT NULL,             -- actor string: user:<id> | key:<id> | admin | system
    author_name TEXT NOT NULL DEFAULT '',  -- display name captured at write (renders when the user row is gone)
    body        TEXT NOT NULL,             -- markdown, capped in code
    parent_id   TEXT REFERENCES case_comments(id), -- NULL = root; one nesting level only
    created_at  BIGINT NOT NULL,           -- unix ms
    edited_at   BIGINT NOT NULL DEFAULT 0,
    edited      INTEGER NOT NULL DEFAULT 0,
    deleted_at  BIGINT,                    -- NULL = live; set = soft-deleted placeholder
    deleted_by  TEXT NOT NULL DEFAULT ''
);
-- Old-shape copy: parent_id stays NULL — every pre-thread comment is a
-- root by definition.
INSERT INTO case_comments_new
    (id, org_id, project_id, case_id, author, author_name, body,
     created_at, edited_at, edited, deleted_at, deleted_by)
SELECT
    id, org_id, project_id, case_id, author, author_name, body,
    created_at, edited_at, edited, deleted_at, deleted_by
FROM case_comments;
DROP TABLE case_comments;
ALTER TABLE case_comments_new RENAME TO case_comments;
CREATE INDEX ix_case_comments_case ON case_comments(case_id, created_at, id);
CREATE INDEX ix_case_comments_project ON case_comments(project_id, created_at);
CREATE INDEX ix_case_comments_parent ON case_comments(parent_id) WHERE parent_id IS NOT NULL;
COMMIT;

PRAGMA foreign_keys = ON;

-- +goose Down
-- Intentionally empty: 00055 is a CONVERGENCE migration — it brings
-- pre-typed databases to the shape fresh installs already have, so its
-- "undo" is not a schema the binaries below 00055 can serve (the typed
-- columns are queried unconditionally). Rolling back means rolling the
-- binary back with the schema, which the base files' own Downs cover
-- (DownTo(0) drops the whole schema; the up/down/up cycle converges).
