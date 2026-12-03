-- +goose Up
-- 00060_plugin_rules (openspec add-plugin-supplied-rules, Zone D — the
-- table; design 4.1, R-R1, R-R3, R-R6): the customs model (00056) learns
-- WHO authored a rule and WHERE it is in its life, plus the project
-- admin's opt-in switch. Every row before this file is a human's: the
-- DEFAULTs stamp the whole table 'authored' with '' provenance and NO
-- data is rewritten. ONE portable file (the "single portable SQL set"
-- policy — every statement below is SQLite AND Postgres; the up/down
-- cycle test is both engines' proof).
--
-- THE NINE COLUMNS on custom_patterns:
--
--   proposed_by, rule_key, content_hash — a plugin proposal's identity
--   (R-R1): 'plugin:<id>', the plugin's stable key and the SHA-256 of
--   the proposed regex pair. A human's row reads ('', '', ''). A plugin
--   that changes a rule's regex proposes a NEW content (a new row,
--   proposed again), never a silent edit of a live one.
--
--   lifecycle — authored | proposed | accepted | auto_merged | revoked
--   (R-R1), carrying THE FENCE'S CROSS-COLUMN LAW (R-R3, Q-R2 RULED,
--   REVIEW ROUND 1): an auto_merged row is standalone (target NULL),
--   supplement and flag OFF, by the ENGINE too — not only by the sqlc
--   compare-and-set writers. SQLite accepts and enforces a CHECK on
--   ADD COLUMN that names other columns (probed on 3.37); Postgres is
--   the up/down cycle test's to prove. No trigger.
--
--   accepted_by, accepted_at — the act: a human's accept (the human
--   becomes created_by too) or the admin whose opt-in allowed a merge.
--
--   revoked_by, revoked_at, revoked_kind — the end: optin_off (the
--   switch, R-R6), superseded (a NEWER content of the key went live),
--   human (a human's revoke, R-R10).
--
-- THE IDENTITY INDEX IS PARTIAL (REVIEW ROUND 1, FIX 1): every
-- pre-existing row reads ('', '', '') on the identity columns, so an
-- unpartial unique index would refuse a project's SECOND rule at
-- migration time ("UNIQUE constraint failed", proven by a SQLite probe)
-- and every human's second create after it. WHERE proposed_by <> ''
-- keeps the law where it belongs, among a plugin's proposals.
--
-- plugin_rule_optins — the project admin's switch (R-R6): one row per
-- (project, plugin); NO ROW means OFF, so every project and every
-- plugin start off. auto_merge is 0 or 1 by the CHECK.

ALTER TABLE custom_patterns ADD COLUMN proposed_by  TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN rule_key     TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN content_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN lifecycle    TEXT NOT NULL DEFAULT 'authored'
    CHECK (lifecycle IN ('authored', 'proposed', 'accepted', 'auto_merged', 'revoked')
           -- the fence's cross-column law (R-R3, Q-R2 RULED): an auto_merged
           -- row is standalone, supplement, flag off, by the engine too
           AND (lifecycle <> 'auto_merged'
                OR (target_defect_id IS NULL AND mode = 'supplement' AND auto_merge = 0)));
ALTER TABLE custom_patterns ADD COLUMN accepted_by  TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN accepted_at  BIGINT;
ALTER TABLE custom_patterns ADD COLUMN revoked_by   TEXT NOT NULL DEFAULT '';
ALTER TABLE custom_patterns ADD COLUMN revoked_at   BIGINT;
ALTER TABLE custom_patterns ADD COLUMN revoked_kind TEXT NOT NULL DEFAULT ''
    CHECK (revoked_kind IN ('', 'optin_off', 'superseded', 'human'));
-- PARTIAL (REVIEW ROUND 1, FIX 1): every pre-existing row reads ('', '', '')
-- on the identity columns; unpartial, this index would refuse a project's
-- second rule at migration time (proven on SQLite 3.37).
CREATE UNIQUE INDEX uq_custom_patterns_plugin_identity
    ON custom_patterns(project_id, proposed_by, rule_key, content_hash)
    WHERE proposed_by <> '';
CREATE INDEX ix_custom_patterns_plugin_live
    ON custom_patterns(project_id, proposed_by, lifecycle);
CREATE TABLE plugin_rule_optins (
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001' REFERENCES orgs(id),
    plugin_id  TEXT NOT NULL,
    auto_merge INTEGER NOT NULL DEFAULT 0 CHECK (auto_merge IN (0, 1)),
    set_by     TEXT NOT NULL DEFAULT '',
    set_at     BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (project_id, plugin_id)
);

-- +goose Down
DROP TABLE plugin_rule_optins;
DROP INDEX IF EXISTS ix_custom_patterns_plugin_live;
DROP INDEX IF EXISTS uq_custom_patterns_plugin_identity;
-- SQLite cannot DROP COLUMN before 3.35 portable across our floor, and
-- the lifecycle column is query-shape load-bearing for every binary at
-- this version: the honest Down is the table rebuild, which the base files'
-- DownTo(0) chain already covers (dropping custom_patterns whole). The
-- columns go in the reverse of their adding order; each one takes its own
-- CHECK with it (the cross-column CHECK on lifecycle names the column, so
-- it leaves with it on both engines).
ALTER TABLE custom_patterns DROP COLUMN revoked_kind;
ALTER TABLE custom_patterns DROP COLUMN revoked_at;
ALTER TABLE custom_patterns DROP COLUMN revoked_by;
ALTER TABLE custom_patterns DROP COLUMN accepted_at;
ALTER TABLE custom_patterns DROP COLUMN accepted_by;
ALTER TABLE custom_patterns DROP COLUMN lifecycle;
ALTER TABLE custom_patterns DROP COLUMN content_hash;
ALTER TABLE custom_patterns DROP COLUMN rule_key;
ALTER TABLE custom_patterns DROP COLUMN proposed_by;
