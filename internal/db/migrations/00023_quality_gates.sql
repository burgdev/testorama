-- +goose Up
-- Quality gates (openspec add-quality-gates): per-project verdict
-- policies evaluated at the finish snapshot. Two storage pieces:
--
-- 1. gate_policies — ONE row per project holding the whole policy as
--    a JSON document {rules: [...], downgrade: bool}. The ordered rule
--    list is replaced atomically by one PUT; there is no per-rule
--    identity to maintain (order IS the list).
--
-- 2. testruns.gate_outcome + gate_json — the finish-time evaluation
--    result, written INSIDE the verdict-snapshot transaction (the
--    add-run-verdict-known-fails seam) and frozen by the same snapshot
--    law: straggler batches and idempotent re-finishes never rewrite
--    it. gate_outcome is the queryable/CSV projection ('' = the run
--    finished with no policy); gate_json carries the full result
--    (evaluated rule snapshot + violated + skipped with reasons) so
--    history stays self-contained when the policy is later edited or
--    deleted. Additive columns only — testruns is an FK-parent table
--    (the 00013 posture: no rebuilds in plain portable SQL).

CREATE TABLE gate_policies (
    project_id  TEXT PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    policy_json TEXT NOT NULL,
    updated_at  BIGINT NOT NULL,
    updated_by  TEXT NOT NULL DEFAULT ''
);

ALTER TABLE testruns ADD COLUMN gate_outcome TEXT NOT NULL DEFAULT ''
    CHECK (gate_outcome IN ('', 'passed', 'violated'));
ALTER TABLE testruns ADD COLUMN gate_json TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE testruns DROP COLUMN gate_json;
ALTER TABLE testruns DROP COLUMN gate_outcome;
DROP TABLE gate_policies;
