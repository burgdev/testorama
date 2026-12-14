-- +goose Up
-- Metric history (openspec add-metric-history, slice 1): attachment-carried
-- measurements extracted at ingest into typed rows at result grain, plus
-- per-run summaries kept forever (a case_aggregates sibling — reduce at
-- ingest, prune the raw; see internal/metrics).
--
-- ALPHA FRESH-SCHEMA POLICY (owner ruling, add-orgs-tenancy): final shape
-- from day one — add-perf-metrics' ALTERs (metric_rows scope + stop_at,
-- metric_run_summaries scope, metrics_config better_json, the run-surface
-- index) are folded into the CREATEs here; its file dies with the
-- fresh-schema policy. metric_rows rides the hot-plane dual-key law
-- (rules 4 + 11): internal bigint rid inside the composite PK, public
-- deterministic id UNIQUE.
--
-- RETENTION / REBUILD POSTURE (spec 03, registered in the rebuild-exclusion
-- list): scalar rows (dense = 0) and metric_run_summaries are NON-DERIVABLE
-- once their attachment blob prunes — a rebuild must not wipe them, and
-- the state-snapshot set carries them once add-state-snapshots lands.
-- Dense point rows (dense = 1) are an index of the blob and die with their
-- result row (retention wiring in internal/ops is a follow-up; no FK
-- cascade by design — a cascade would take the forever-lived scalars with
-- it).
--
-- Portability rules (architecture §3.1, same as 00005): TEXT ids, BIGINT
-- unix-ms, INTEGER 0/1 booleans, TEXT JSON; DOUBLE PRECISION for numeric
-- values so they round-trip Go float64 bit-for-bit on both dialects.

CREATE TABLE metric_rows (
    rid            BIGINT NOT NULL,     -- storage-tier, NEVER exposed
    id             TEXT NOT NULL UNIQUE, -- deterministic: testrun+result+attachment+metric+captured_at+seq
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                   REFERENCES orgs(id),
    project_id     TEXT NOT NULL,
    testrun_id     VARCHAR(30) NOT NULL,
    result_id      VARCHAR(30) NOT NULL, -- producing result (no FK: dense rows prune, scalars stay)
    case_id        TEXT NOT NULL,        -- '' + scope='run' = anchored to the testRun itself
    attachment     TEXT NOT NULL DEFAULT '', -- attachment source file name within the testrun
    name           TEXT NOT NULL,        -- metric name (series key part 1)
    unit           TEXT NOT NULL DEFAULT '',
    type           TEXT NOT NULL CHECK (type IN ('number', 'state', 'categorical')),
    value_num      DOUBLE PRECISION,   -- number; state on/off=true/false -> 1/0; NULL for categorical
    value_str      TEXT NOT NULL DEFAULT '', -- raw string for state/categorical
    captured_at    BIGINT NOT NULL,    -- result start_ms + t offset (never ingest time)
    dims_json      TEXT NOT NULL DEFAULT '{}',  -- all point dims (identity + breakdown + unknown annotations)
    identity_json  TEXT NOT NULL DEFAULT '{}',  -- allowlisted identity dims only (canonical, sorted keys)
    dense          INTEGER NOT NULL DEFAULT 0,  -- 1 = point of a dense series (prunes with the blob); 0 = scalar (forever)
    quarantine     INTEGER NOT NULL DEFAULT 0,  -- 1 = unit drift against the existing series
    created_at     BIGINT NOT NULL,   -- PK lead (partition shape)
    scope          TEXT NOT NULL DEFAULT 'case'
                   CHECK (scope IN ('case', 'run')), -- run-anchored (perf files) vs result-anchored
    stop_at        BIGINT NOT NULL DEFAULT 0, -- measurement's own end time; 0 = no stop concept
    PRIMARY KEY (created_at, rid)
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
    id            TEXT PRIMARY KEY,    -- deterministic: testrun+case+name+identity
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                  REFERENCES orgs(id),
    project_id    TEXT NOT NULL,
    testrun_id    VARCHAR(30) NOT NULL,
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
    scope         TEXT NOT NULL DEFAULT 'case',
    UNIQUE (testrun_id, case_id, name, identity_json)
);
CREATE INDEX ix_metric_summaries_series ON metric_run_summaries(case_id, name, identity_json, last_at);
CREATE INDEX ix_metric_summaries_project ON metric_run_summaries(project_id, name);
-- Run-surface lookups: latest run summary per (project, key) over the
-- run scope (Delta/Trend "average-per-key-per-run", what Allure saves
-- into history).
CREATE INDEX ix_metric_summaries_run ON metric_run_summaries(project_id, scope, name, last_at);

-- Per-project extraction config: toggle off|auto|strict (default off — no
-- row = off with an empty dim allowlist), the dim allowlist
-- ([{key, class: identity|breakdown}], default []) and the per-metric
-- `better` direction map ({name: "lower"|"higher"}) — "lower" if smaller
-- values are better (durations, sizes), "higher" if larger are
-- (throughput, scores). Stored as canonical JSON; absent = unset (deltas
-- render without a better/worse verdict).
CREATE TABLE metrics_config (
    project_id TEXT PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    mode       TEXT NOT NULL DEFAULT 'off' CHECK (mode IN ('off', 'auto', 'strict')),
    dims_json  TEXT NOT NULL DEFAULT '[]',
    better_json TEXT NOT NULL DEFAULT '{}',
    updated_at BIGINT NOT NULL DEFAULT 0
);

-- Per-metric chart preference (project-scoped): {"query": {...}, "option":
-- {...ECharts option JSON...}} — JSON-safe subset only, validated on write
-- and re-validated on read (invalid stored prefs fall back to the
-- auto-proposed default).
CREATE TABLE metric_chart_prefs (
    project_id TEXT NOT NULL,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    name       TEXT NOT NULL,
    pref_json  TEXT NOT NULL,
    updated_at BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (project_id, name)
);

-- +goose Down
DROP TABLE metric_chart_prefs;
DROP TABLE metrics_config;
DROP TABLE metric_run_summaries;
DROP TABLE metric_rows;
