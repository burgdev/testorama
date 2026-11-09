-- +goose Up
-- Root-cause keys (openspec add-triage-fingerprint-scope, addendum 2):
-- the always-computed bottom-anchored signature (the raise chain) gets
-- a hash key column on defects and triage_suggestions so the
-- shared-by-root-cause group ("which tests sit on this raise chain")
-- is one indexed equality per project — never a JSON probe (portable
-- SQL only; SQLite and Postgres run the identical queries). The
-- root-cause signature itself rides the stored signature JSON
-- (signature.rootCause); this key is its lookup form, written by every
-- signature writer (the consumer's suggestion mint, the confirm create,
-- the admin fingerprint recompute).
--
-- NOT UNIQUE by law: two defects may share a root cause — the fast
-- merge surface exists precisely to merge them by hand; matching never
-- auto-merges on it (the root-cause window is INFO, never the matching
-- key unless the signature_anchor knob selects bottom).
ALTER TABLE defects ADD COLUMN root_cause_key TEXT NOT NULL DEFAULT '';
ALTER TABLE triage_suggestions ADD COLUMN root_cause_key TEXT NOT NULL DEFAULT '';

-- the group reads: defects of one project sharing a root cause, and
-- the open fingerprint suggestions that would ride the same merge (the
-- broadened pattern's absorb pass claims them).
CREATE INDEX ix_defects_root_cause ON defects(project_id, root_cause_key);
CREATE INDEX ix_suggestions_root_cause ON triage_suggestions(project_id, root_cause_key);

-- +goose Down
DROP INDEX ix_suggestions_root_cause;
DROP INDEX ix_defects_root_cause;
ALTER TABLE triage_suggestions DROP COLUMN root_cause_key;
ALTER TABLE defects DROP COLUMN root_cause_key;
