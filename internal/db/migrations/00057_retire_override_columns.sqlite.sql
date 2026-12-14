-- +goose NO TRANSACTION
-- +goose Up
-- 00057_retire_override_columns (openspec add-custom-patterns, the
-- override retirement) — the SQLite twin. The dance is 00055's recipe
-- (foreign_keys OFF outside, BEGIN IMMEDIATE inside) with ONE
-- COMBINED TRANSACTION (opus review fix 6): the pattern copy and the
-- defects rebuild commit atomically or not at all. The earlier
-- per-block shape was NOT crash-resumable — a crash between the
-- blocks left block 1 committed, and the re-run died on
-- uq_custom_patterns_pair (the copy re-inserted); a crash after
-- block 2 left the columns gone, and the re-run died selecting
-- d.override_message ("no such column"). One transaction makes every
-- crash point converge: the rollback restores the pre-migration
-- shape whole, and goose re-runs the file from its top.
--
-- The copy also carries a NOT EXISTS pair-guard (belt and braces for
-- degenerate states the single transaction cannot reach — a database
-- that somehow holds an active custom with an override defect's exact
-- pair): the skip, never the constraint error.
--
-- PRIORITY FROM THE OLD STATE ORDER (opus review fix 13, a recorded
-- ruling): the retired override tier ordered its candidates by state
-- rank then age (matcher.go's overriddenDefectsTx: known → new →
-- fixed → verified, then created_at). Migrating every row at priority
-- 0 silently re-ordered overlapping regexes by created_at alone —
-- a known defect's override could lose its tie to a newer fixed one.
-- The CASE below maps the old rank onto tier-0's priority DESC
-- (known=3, new=2, fixed=1, else 0) so priority-then-created_at
-- answers EXACTLY the order the old probe picked; ties stay on
-- created_at (the custom ORDER BY's second key).
--
-- THE NO-RESURRECTION GATE SURVIVES: match_source keeps 'override'
-- (the CHECK stays; the computed tiers' exclusion gate keys on it).
-- The pattern row is the provenance now.
--
-- NO TRANSACTION remains load-bearing: goose would wrap this file in
-- ITS transaction, and PRAGMA foreign_keys is a NO-OP inside one —
-- the defects rebuild's DROP would cascade-delete child rows.

PRAGMA foreign_keys = OFF;

-- ONE atomic block: (1) copy every override defect's pattern pair
-- into custom_patterns (replace mode, auto_merge on, priority from
-- the old state order; duplicate pairs keep the LOWEST defect id's
-- row, the uq_custom_patterns_pair law), (2) rebuild defects without
-- the four override_* columns, recreate every index.
BEGIN IMMEDIATE;
INSERT INTO custom_patterns (id, org_id, project_id, message_re, trace_re,
    target_defect_id, priority, mode, auto_merge, created_by, created_at, updated_at, active)
SELECT 'cpt_' || substr(d.id, 5), d.org_id, d.project_id,
    COALESCE(d.override_message, ''), COALESCE(d.override_trace, ''),
    d.id,
    CASE d.state WHEN 'known' THEN 3 WHEN 'new' THEN 2 WHEN 'fixed' THEN 1 ELSE 0 END,
    'replace', 1, COALESCE(d.overridden_by, ''),
    COALESCE(d.overridden_at, d.created_at), COALESCE(d.overridden_at, d.updated_at), 1
FROM defects d
WHERE d.match_source = 'override'
  AND (COALESCE(d.override_message, '') <> '' OR COALESCE(d.override_trace, '') <> '')
  AND d.id = (SELECT MIN(d2.id) FROM defects d2
               WHERE d2.project_id = d.project_id
                 AND COALESCE(d2.override_message, '') = COALESCE(d.override_message, '')
                 AND COALESCE(d2.override_trace, '') = COALESCE(d.override_trace, '')
                 AND d2.match_source = 'override'
                 AND (COALESCE(d2.override_message, '') <> '' OR COALESCE(d2.override_trace, '') <> ''))
  AND NOT EXISTS (SELECT 1 FROM custom_patterns c
                   WHERE c.project_id = d.project_id AND c.active = 1
                     AND c.message_re = COALESCE(d.override_message, '')
                     AND c.trace_re = COALESCE(d.override_trace, ''));

-- --- the defects rebuild: 00055's recreate minus the four retired columns.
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
    -- names which fingerprint TYPE the stored hash speaks: the defect's
    -- own key is (fp_type, fingerprint) — tier 2 matches on the pair.
    fingerprint TEXT NOT NULL DEFAULT '',
    fp_type     TEXT NOT NULL DEFAULT 'top',
    message     TEXT NOT NULL DEFAULT '',
    fixed_at    BIGINT,
    verified_at BIGINT,
    occurrences BIGINT NOT NULL DEFAULT 0,
    last_occurrence_at BIGINT,
    -- signature transparency (add-triage-signature-ux); the editable
    -- pattern surface is custom_patterns now (add-custom-patterns):
    -- match_source stays the no-resurrection gate ('override' marks a
    -- defect whose own computed shape a replace custom abandoned).
    signature   TEXT NOT NULL DEFAULT '', -- normalized signature JSON
    message_key TEXT NOT NULL DEFAULT '', -- status + message lines (no case key)
    match_source TEXT NOT NULL DEFAULT 'computed'
                CHECK (match_source IN ('computed', 'override')),
    -- resolution policies (add-resolution-policies)
    verify_override TEXT NOT NULL DEFAULT '',
    verify_exempt  INTEGER NOT NULL DEFAULT 0,
    -- milestone stamps (add-analytics-foundations)
    introduced_milestone_id VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
    fixed_milestone_id      VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
    -- root-cause key (00036)
    root_cause_key TEXT NOT NULL DEFAULT ''
);
INSERT INTO defects_new
    (id, org_id, project_id, title, state, category, created_by,
     created_at, updated_at, fingerprint, fp_type, message, fixed_at, verified_at,
     occurrences, last_occurrence_at, signature, message_key,
     match_source, verify_override, verify_exempt,
     introduced_milestone_id, fixed_milestone_id, root_cause_key)
SELECT
    id, org_id, project_id, title, state, category, created_by,
    created_at, updated_at, fingerprint, fp_type, message, fixed_at, verified_at,
    occurrences, last_occurrence_at, signature, message_key,
    match_source, verify_override, verify_exempt,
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

PRAGMA foreign_keys = ON;

-- +goose Down
-- RESTORATIVE (the readpaths DownTo/up cycle law; the Postgres twin
-- carries the full rationale): re-add the four columns and repopulate
-- them from the tier-0 rows while the table still exists. Correlated
-- subqueries keep it portable; SQLite ALTER ADD COLUMN takes the
-- DEFAULT shapes.
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;
ALTER TABLE defects ADD COLUMN override_message TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN override_trace TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN overridden_by TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN overridden_at BIGINT;
UPDATE defects SET
  override_message = COALESCE((SELECT c.message_re FROM custom_patterns c
     WHERE c.target_defect_id = defects.id AND c.mode = 'replace' AND c.active = 1
     ORDER BY c.priority DESC, c.created_at, c.id LIMIT 1), ''),
  override_trace  = COALESCE((SELECT c.trace_re FROM custom_patterns c
     WHERE c.target_defect_id = defects.id AND c.mode = 'replace' AND c.active = 1
     ORDER BY c.priority DESC, c.created_at, c.id LIMIT 1), ''),
  overridden_by   = COALESCE((SELECT c.created_by FROM custom_patterns c
     WHERE c.target_defect_id = defects.id AND c.mode = 'replace' AND c.active = 1
     ORDER BY c.priority DESC, c.created_at, c.id LIMIT 1), ''),
  overridden_at  = (SELECT c.updated_at FROM custom_patterns c
     WHERE c.target_defect_id = defects.id AND c.mode = 'replace' AND c.active = 1
     ORDER BY c.priority DESC, c.created_at, c.id LIMIT 1)
WHERE match_source = 'override';
COMMIT;
PRAGMA foreign_keys = ON;
