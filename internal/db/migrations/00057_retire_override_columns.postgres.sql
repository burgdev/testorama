-- +goose Up
-- 00057_retire_override_columns (openspec add-custom-patterns, the
-- override retirement): every override defect's pattern columns become
-- tier-0 custom_patterns rows (replace mode, auto_merge on, priority
-- 0), then the defects.override_* columns retire in the same change.
--
-- THE NO-RESURRECTION GATE SURVIVES (the r3 spot 1 law): defects.match_source
-- keeps its 'override' value — the computed tier (defects.go), the
-- message-only tier (matcher.go + the partial index) and the alias
-- gate (fingerprint_aliases.go) all key on it; resetting it would
-- resurrect the old fingerprint the override meant to abandon. The
-- CHECK constraint ('computed' | 'override') is unchanged: the value's
-- WRITER becomes the custom-pattern CRUD (set at replace-custom create
-- time, cleared when no active replace custom targets the defect), and
-- its READER stays the matching tiers' exclusion gate.
--
-- Duplicate pairs (two override defects carrying the identical regex
-- pair — nothing prevented it): the uq_custom_patterns_pair index
-- allows one ACTIVE row per (project, pair), so the migration keeps
-- the LOWEST defect id's row; the other defect keeps its
-- match_source='override' gate (no resurrection) but its regex no
-- longer routes anywhere — honest for a degenerate configuration two
-- tier-0 rules could never express anyway.
--
-- The dialect split follows 00055's pattern: SQLite rebuilds the table
-- (ONE combined BEGIN IMMEDIATE block — review fix 6, crash-resumable
-- by construction: any crash rolls the whole file back to the
-- pre-migration shape); Postgres drops the columns in place (goose
-- runs this file in ITS transaction — atomic already).
--
-- PRIORITY FROM THE OLD STATE ORDER (opus review fix 13, a recorded
-- ruling): the retired override tier ordered its candidates by state
-- rank then age (overriddenDefectsTx: known → new → fixed → verified,
-- then created_at). Migrating every row at priority 0 silently
-- re-ordered overlapping regexes by created_at alone — a known
-- defect's override could lose its tie to a newer fixed one. The CASE
-- below maps the old rank onto tier-0's priority DESC (known=3,
-- new=2, fixed=1, else 0) so priority-then-created_at answers EXACTLY
-- the order the old probe picked.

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

ALTER TABLE defects DROP COLUMN override_message;
ALTER TABLE defects DROP COLUMN override_trace;
ALTER TABLE defects DROP COLUMN overridden_by;
ALTER TABLE defects DROP COLUMN overridden_at;

-- +goose Down
-- RESTORATIVE (the readpaths DownTo/up cycle law): re-add the four
-- columns and repopulate them from the tier-0 rows while the table
-- still exists (00056's Down drops it right after this one runs).
-- The top-priority active replace custom per defect answers the pair
-- (the common one-pattern shape round-trips exactly; a defect several
-- customs target keeps the winner — the degenerate case 00057's Up
-- already degrades honestly). The binaries below this version read
-- these columns; the cycle's re-Up copies them back through 00055's
-- recreate and 00057's Up re-mints the customs — converging.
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
