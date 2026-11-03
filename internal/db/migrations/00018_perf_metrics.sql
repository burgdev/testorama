-- +goose Up
-- Performance metrics, slice 1 (openspec add-perf-metrics): run-anchored
-- metric rows from Allure 3 perf files (*-perf.json / performance.json —
-- allurereport.org/docs/performance-metrics), per-(scope, identity, name)
-- run summaries, and the `better` direction on metric config.
--
-- Anchoring generalization: metric_rows and metric_run_summaries were
-- result-anchored (every row hangs off a result -> case via attachments).
-- Perf measurements belong to the RUN, not any result. The scope column
-- makes that first-class: 'case' (produced by a result's attachment) vs
-- 'run' (anchored to the testRun itself).
--
-- result_id / case_id for run-anchored rows keep the EMPTY-STRING
-- sentinel — the representation requirement_coverage_pct already uses
-- (internal/ingest SnapshotRequirementCoverage) — instead of going
-- nullable: making NOT NULL columns nullable would rebuild metric_rows,
-- a retention-critical table (00009's rebuild-exclusion posture), in
-- plain portable SQL on both dialects. Additive columns only; '' +
-- scope='run' carries exactly the "not anchored to a result" meaning.
--
-- stop_at stores a measurement's own end time (perf entries carry
-- start/stop); 0 = the carrier has no stop concept (attachment metrics).
-- captured_at stays the start anchor, never ingest time (00009).
--
-- The backfills promote the existing run-anchored population
-- (requirement coverage snapshots: case_id = '') to scope 'run'.

ALTER TABLE metric_rows ADD COLUMN scope TEXT NOT NULL DEFAULT 'case'
    CHECK (scope IN ('case', 'run'));
ALTER TABLE metric_rows ADD COLUMN stop_at BIGINT NOT NULL DEFAULT 0;
UPDATE metric_rows SET scope = 'run' WHERE case_id = '';

ALTER TABLE metric_run_summaries ADD COLUMN scope TEXT NOT NULL DEFAULT 'case';
UPDATE metric_run_summaries SET scope = 'run' WHERE case_id = '';

-- `better` config parity (allure performance.metrics config): per metric
-- key, "lower" if smaller values are better (durations, sizes) or
-- "higher" if larger are (throughput, scores). Drives delta highlighting
-- now and the slice-2 quality-gate delta rules later. Stored as a
-- canonical JSON map {name: "lower"|"higher"}; absent = unset (deltas
-- render without a better/worse verdict).
ALTER TABLE metrics_config ADD COLUMN better_json TEXT NOT NULL DEFAULT '{}';

-- Run-surface lookups: latest run summary per (project, key) over the
-- run scope (Delta/Trend "average-per-key-per-run", what Allure saves
-- into history). The existing series indexes already serve case scope;
-- this one keeps the run listing off the project-wide scan.
CREATE INDEX ix_metric_summaries_run ON metric_run_summaries(project_id, scope, name, last_at);

-- +goose Down
DROP INDEX ix_metric_summaries_run;
ALTER TABLE metrics_config DROP COLUMN better_json;
ALTER TABLE metric_run_summaries DROP COLUMN scope;
ALTER TABLE metric_rows DROP COLUMN stop_at;
ALTER TABLE metric_rows DROP COLUMN scope;
