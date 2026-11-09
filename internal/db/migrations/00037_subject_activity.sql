-- +goose Up
-- Subject-scoped activity (openspec add-defect-view-refactoring V2-B3,
-- owner ruling Q8 "always show activity"): the triage action log gains a
-- nullable suggestion ref so confirm/dismiss rows key to the suggestion
-- they resolved — the suggestion's Activity tab reads the SAME log the
-- defect tab reads (one lane, one shape). No FK by law: the log is
-- append-only audit history and outlives its subjects (backfill folds
-- delete folded suggestion rows; the fold's history stays). Defect rows
-- keep defect_id; suggestion rows set defect_id when an outcome defect
-- exists (both feeds surface the same event), result_id when the action
-- names a result.
ALTER TABLE triage ADD COLUMN suggestion_id TEXT;

CREATE INDEX ix_triage_suggestion ON triage(project_id, suggestion_id)
    WHERE suggestion_id IS NOT NULL;

-- +goose Down
DROP INDEX ix_triage_suggestion;
ALTER TABLE triage DROP COLUMN suggestion_id;
