-- +goose Up
-- Run verdict `unstable` (openspec add-run-verdict-known-fails): fail-
-- knowledge counters on testruns. The verdict COLUMN keeps its coarse
-- CHECK-constrained set ('failed','broken','unknown','passed','skipped')
-- — a portable CHECK widen would require rebuilding testruns, an FK-
-- PARENT table (testrun_properties, upload_batches reference it), which
-- plain portable SQL cannot do on both dialects (SQLite has no DROP
-- CONSTRAINT; Postgres DROP TABLE fails on the dependent FKs). The
-- presented verdict (failed | unstable | passed) is instead derived at
-- read time from the stored coarse verdict + these counters — a pure
-- function of the finish-time snapshot (TeamCity-style: the snapshot is
-- computed and stored at the lifecycle=finished transition and never
-- rewritten afterwards).

ALTER TABLE testruns ADD COLUMN cnt_known_fails BIGINT NOT NULL DEFAULT 0;
ALTER TABLE testruns ADD COLUMN cnt_new_fails BIGINT NOT NULL DEFAULT 0;

-- Verdict probes (internal/ingest/verdict.go): knownFailLinkExists hits
-- defect_occurrences by result_id and defect_links by case_id on EVERY
-- batch commit (KnownFailsInRun) and once per finished run row on list
-- pages (ResolvedSinceFails). Both tables' PKs lead with defect_id, so
-- without these the EXISTS probes scan per failing result.
CREATE INDEX ix_occurrences_result ON defect_occurrences(result_id);
CREATE INDEX ix_defect_links_case ON defect_links(case_id);

-- Legacy rows (finished before this change recorded no fail knowledge):
-- every fail of a coarse-failed run was unknown at its finish — backfill
-- newFails so `verdict==failed` keeps matching them and `newFails>0`
-- reads honestly. Coarse passed/unknown/skipped rows have zero fails by
-- definition and keep 0/0.
UPDATE testruns
   SET cnt_new_fails = cnt_failed + cnt_broken
 WHERE verdict IN ('failed', 'broken');

-- +goose Down
DROP INDEX ix_defect_links_case;
DROP INDEX ix_occurrences_result;
ALTER TABLE testruns DROP COLUMN cnt_new_fails;
ALTER TABLE testruns DROP COLUMN cnt_known_fails;
