-- +goose Up
-- Metric history (openspec add-metric-history, slice 1): attachment-carried
-- measurements extracted at ingest into typed rows at result grain, plus
-- per-run summaries kept forever (a case_aggregates sibling — reduce at
-- ingest, prune the raw; see internal/metrics).
--
-- Portability rules (architecture §3.1, same as 00005): TEXT ids, BIGINT
-- unix-ms, INTEGER 0/1 booleans, TEXT JSON; DOUBLE PRECISION for numeric
-- values so they round-trip Go float64 bit-for-bit on both dialects
-- (PG float8; SQLite maps DOUBLE PRECISION to REAL, i.e. float64).
--
-- RETENTION / REBUILD POSTURE (spec 03, registered in the rebuild-exclusion
-- list): scalar rows (dense = 0) and metric_run_summaries are NON-DERIVABLE
-- once their attachment blob prunes — a rebuild must not wipe them, and the
-- state-snapshot set carries them once add-state-snapshots lands. Dense
-- point rows (dense = 1) are an index of the blob and die with their result
-- row (retention wiring in internal/ops is a follow-up; no FK cascade by
-- design — a cascade would take the forever-lived scalars with it).

CREATE TABLE metric_rows (
    id            TEXT PRIMARY KEY,   -- deterministic: testrun+result+attachment+metric+captured_at+seq
    project_id    TEXT NOT NULL,
    testrun_id     TEXT NOT NULL,
    result_id     TEXT NOT NULL,      -- producing result (no FK: dense rows prune, scalars stay)
    case_id       TEXT NOT NULL,
    attachment    TEXT NOT NULL DEFAULT '', -- attachment source file name within the testrun
    name          TEXT NOT NULL,      -- metric name (series key part 1)
    unit          TEXT NOT NULL DEFAULT '',
    type          TEXT NOT NULL CHECK (type IN ('number', 'state', 'categorical')),
    value_num     DOUBLE PRECISION,   -- number; state on/off=true/false -> 1/0; NULL for categorical
    value_str     TEXT NOT NULL DEFAULT '', -- raw string for state/categorical
    captured_at   BIGINT NOT NULL,    -- result start_ms + t offset (never ingest time)
    dims_json     TEXT NOT NULL DEFAULT '{}',  -- all point dims (identity + breakdown + unknown annotations)
    identity_json TEXT NOT NULL DEFAULT '{}',  -- allowlisted identity dims only (canonical, sorted keys)
    dense         INTEGER NOT NULL DEFAULT 0,  -- 1 = point of a dense series (prunes with the blob); 0 = scalar (forever)
    quarantine    INTEGER NOT NULL DEFAULT 0,  -- 1 = unit drift against the existing series
    created_at    BIGINT NOT NULL
);
-- Series identity = (case, name, identity dims); unit-drift lookups and
-- windowed series scans both start here.
CREATE INDEX ix_metric_rows_series ON metric_rows(case_id, name, identity_json, captured_at);
CREATE INDEX ix_metric_rows_project ON metric_rows(project_id, name, captured_at);
CREATE INDEX ix_metric_rows_testrun ON metric_rows(testrun_id);
CREATE INDEX ix_metric_rows_result ON metric_rows(result_id);

-- Per-run (testrun x series) summaries, kept FOREVER: min/max/mean/p95/count
-- over the numeric points of one run, so history survives attachment/blob
-- pruning. Non-numeric series keep count + first/last only (NULL stats).
CREATE TABLE metric_run_summaries (
    id            TEXT PRIMARY KEY,   -- deterministic: testrun+case+name+identity
    project_id    TEXT NOT NULL,
    testrun_id     TEXT NOT NULL,
    case_id       TEXT NOT NULL,
    name          TEXT NOT NULL,
    unit          TEXT NOT NULL DEFAULT '',
    identity_json TEXT NOT NULL DEFAULT '{}',
    cnt           BIGINT NOT NULL DEFAULT 0,
    min           DOUBLE PRECISION,
    max           DOUBLE PRECISION,
    mean          DOUBLE PRECISION,
    p95           DOUBLE PRECISION,   -- nearest-rank over the run's numeric points
    first_at      BIGINT NOT NULL DEFAULT 0,
    last_at       BIGINT NOT NULL DEFAULT 0,
    updated_at    BIGINT NOT NULL DEFAULT 0,
    UNIQUE (testrun_id, case_id, name, identity_json)
);
CREATE INDEX ix_metric_summaries_series ON metric_run_summaries(case_id, name, identity_json, last_at);
CREATE INDEX ix_metric_summaries_project ON metric_run_summaries(project_id, name);

-- Per-project extraction config: toggle off|auto|strict (default off — no
-- row = off with an empty dim allowlist) and the dim allowlist
-- ([{key, class: identity|breakdown}], default []). DB-backed like
-- case_window_config (the projects/*.yaml surface is a follow-up wiring in
-- the config lane).
CREATE TABLE metrics_config (
    project_id TEXT PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    mode       TEXT NOT NULL DEFAULT 'off' CHECK (mode IN ('off', 'auto', 'strict')),
    dims_json  TEXT NOT NULL DEFAULT '[]',
    updated_at BIGINT NOT NULL DEFAULT 0
);

-- Per-metric chart preference (project-scoped): {"query": {...}, "option":
-- {...ECharts option JSON...}} — JSON-safe subset only, validated on write
-- and re-validated on read (invalid stored prefs fall back to the
-- auto-proposed default).
CREATE TABLE metric_chart_prefs (
    project_id TEXT NOT NULL,
    name       TEXT NOT NULL,
    pref_json  TEXT NOT NULL,
    updated_at BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (project_id, name)
);

-- +goose Down
DROP TABLE metric_chart_prefs;
DROP TABLE metrics_config;
DROP TABLE metric_run_summaries;
DROP INDEX ix_metric_rows_result;
DROP INDEX ix_metric_rows_testrun;
DROP INDEX ix_metric_rows_project;
DROP INDEX ix_metric_rows_series;
DROP TABLE metric_rows;
