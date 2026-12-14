-- +goose Up
-- Storage-view read path at ref-heavy shapes (openspec
-- fix-db-bloat-and-storage-view): the owner-shape evidence (6 runs,
-- 16k results, ~300k live attachment refs) showed the usage analytics
-- scan choosing ix_attachments_purge + a TEMP B-TREE for the DISTINCT
-- (project_id, org_id, hash) — the org_id in the projection is not in
-- any project-leading index — then a second TEMP B-TREE for the GROUP
-- BY: ~5s at that shape. The replacement is a PARTIAL covering index
-- over LIVE refs only: the distinct scan reads it in order (no sort,
-- no temp b-tree), the GROUP BY streams on the project_id prefix, and
-- the index stays smaller than the one it replaces (live rows only —
-- tombstoned refs leave it as retention sweeps them).
--
-- ix_attachments_usage (project_id, deleted_at, hash) had exactly one
-- consumer — the per-project usage distinct scan — which the partial
-- covering index serves better; it is REPLACED, not accompanied (every
-- index on attachments costs bytes per ref at these shapes).
CREATE INDEX ix_attachments_live ON attachments(project_id, org_id, hash) WHERE deleted_at IS NULL;
DROP INDEX ix_attachments_usage;
-- The per-project row-proportional DB-bytes estimate and the row counts
-- GROUP BY project_id over upload_files (300k rows at the owner shape)
-- and test_results: no project-leading index existed, so both scanned
-- their WIDE tables (test_results carries steps_json/trace payloads).
-- Narrow covering indexes keep those scans off the heap entirely.
CREATE INDEX ix_upload_files_project ON upload_files(project_id);
CREATE INDEX ix_results_project ON test_results(project_id);

-- +goose Down
DROP INDEX ix_results_project;
DROP INDEX ix_upload_files_project;
CREATE INDEX ix_attachments_usage ON attachments(project_id, deleted_at, hash);
DROP INDEX ix_attachments_live;
