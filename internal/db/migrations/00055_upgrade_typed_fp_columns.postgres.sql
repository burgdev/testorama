-- 00055_upgrade_typed_fp_columns, Postgres twin (openspec
-- fix-migration-upgrade-path): the typed-fingerprint + case-view
-- columns reach EXISTING databases. See the .sqlite.sql twin for the
-- full root cause (the folded-in columns of add-fingerprint-types /
-- add-case-view / add-categories-import broke every upgraded database
-- at the first typed-fp query) — the same convergence, the Postgres
-- way: guarded ALTERs (ADD COLUMN IF NOT EXISTS — this file also runs
-- on every FRESH install, where 00002/00006/00024 already created the
-- typed shape) plus the registry PK rebuild and the CHECK/index swaps,
-- all in goose's default transaction.
--
-- Coupled runtime surfaces restored (identically to the SQLite twin):
-- triage/defects.go defectCols (COALESCE(fp_type,'top')), matcher.go's
-- ON CONFLICT (project_id, fp_type, fingerprint) partial target
-- (uq_suggestions_live_fp must be typed), the alias upserts ON CONFLICT
-- (project_id, fp_type, fingerprint) (the typed PK), and categories.go's
-- kind='category' writes (CHECK swap + uq_suggestions_category).

-- +goose Up

-- defects: the typed key column + its tier-2 index.
ALTER TABLE defects ADD COLUMN IF NOT EXISTS fp_type TEXT NOT NULL DEFAULT 'top';
CREATE INDEX IF NOT EXISTS ix_defects_fp_typed ON defects(project_id, fp_type, fingerprint);

-- triage_suggestions: the typed column, the category kind, and the
-- typed live-fingerprint uniqueness (the old untyped unique index made
-- the matcher's typed ON CONFLICT target unmatchable).
ALTER TABLE triage_suggestions ADD COLUMN IF NOT EXISTS fp_type TEXT NOT NULL DEFAULT 'top';
ALTER TABLE triage_suggestions DROP CONSTRAINT IF EXISTS triage_suggestions_kind_check;
ALTER TABLE triage_suggestions
    ADD CONSTRAINT triage_suggestions_kind_check
    CHECK (kind IN ('fingerprint', 'scope', 'verify', 'category'));
DROP INDEX IF EXISTS uq_suggestions_live_fp;
CREATE UNIQUE INDEX uq_suggestions_live_fp
    ON triage_suggestions(project_id, fp_type, fingerprint)
    WHERE kind = 'fingerprint' AND state IN ('open', 'dismissed');
CREATE UNIQUE INDEX IF NOT EXISTS uq_suggestions_category
    ON triage_suggestions(project_id, title, draft_message_re, draft_trace_re)
    WHERE kind = 'category';

-- defect_fingerprint_aliases: the typed registry — fp_type joins the
-- primary key (project_id, fp_type, fingerprint) and the source CHECK
-- gains the 'attach' tier (the flip law's every-member-gain claims).
-- The PK rebuild preserves every existing row's values (fp_type was
-- backfilled 'top' by the guarded ADD above; pre-typed rows were all
-- top-tier by construction, so uniqueness holds).
ALTER TABLE defect_fingerprint_aliases ADD COLUMN IF NOT EXISTS fp_type TEXT NOT NULL DEFAULT 'top';
ALTER TABLE defect_fingerprint_aliases DROP CONSTRAINT IF EXISTS defect_fingerprint_aliases_pkey;
ALTER TABLE defect_fingerprint_aliases
    ADD PRIMARY KEY (project_id, fp_type, fingerprint);
ALTER TABLE defect_fingerprint_aliases DROP CONSTRAINT IF EXISTS defect_fingerprint_aliases_source_check;
ALTER TABLE defect_fingerprint_aliases
    ADD CONSTRAINT defect_fingerprint_aliases_source_check
    CHECK (source IN ('confirm-into', 'merge-candidate', 'defect-merge', 'attach'));
CREATE INDEX IF NOT EXISTS ix_fp_alias_defect ON defect_fingerprint_aliases(defect_id);

-- case_comments: the one-level thread pointer (NULL = root).
ALTER TABLE case_comments ADD COLUMN IF NOT EXISTS parent_id TEXT REFERENCES case_comments(id);
CREATE INDEX IF NOT EXISTS ix_case_comments_parent
    ON case_comments(parent_id) WHERE parent_id IS NOT NULL;

-- +goose Down
-- Intentionally empty: 00055 is a CONVERGENCE migration — it brings
-- pre-typed databases to the shape fresh installs already have, so its
-- "undo" is not a schema the binaries below 00055 can serve (the typed
-- columns are queried unconditionally). Rolling back means rolling the
-- binary back with the schema, which the base files' own Downs cover.
