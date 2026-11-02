-- +goose Up
-- Core data plane (spec 01): projects, testruns, results, cases, labels,
-- attachments, run-file registry (idempotency/versioning), event outbox.
--
-- Portability rules (architecture §3.1): TEXT primary keys with app-generated
-- ids, BIGINT unix-millisecond timestamps, INTEGER 0/1 booleans, TEXT JSON.
-- No SERIAL, no PG-only types on the core path.

CREATE TABLE projects (
    id          TEXT PRIMARY KEY,      -- == slug; also the storage path segment p/{id}
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL       -- unix ms
);

CREATE TABLE testruns (
    id              TEXT PRIMARY KEY,
    project_id      TEXT NOT NULL REFERENCES projects(id),
    external_ref    TEXT,              -- (project, external_ref) is testrun identity (spec 01)
    title           TEXT NOT NULL DEFAULT '',
    lifecycle       TEXT NOT NULL DEFAULT 'live'
                    CHECK (lifecycle IN ('live', 'finished', 'closed')),
    finish_reason   TEXT
                    CHECK (finish_reason IS NULL
                        OR finish_reason IN ('explicit', 'implicit-batch', 'heartbeat', 'timeout')),
    finished_at BIGINT,           -- unix ms
    created_at BIGINT NOT NULL,  -- unix ms
    started_at BIGINT,           -- min result start (ms)
    ended_at BIGINT,           -- max result stop (ms)
    verdict         TEXT               -- derived; never a bare "status" on testruns (spec 01)
                    CHECK (verdict IS NULL
                        OR verdict IN ('failed', 'broken', 'unknown', 'passed', 'skipped')),
    result_seq BIGINT NOT NULL DEFAULT 0, -- per-testrun ingest order; latest seq wins per case
    cnt_passed BIGINT NOT NULL DEFAULT 0,
    cnt_failed BIGINT NOT NULL DEFAULT 0,
    cnt_broken BIGINT NOT NULL DEFAULT 0,
    cnt_skipped BIGINT NOT NULL DEFAULT 0,
    cnt_unknown BIGINT NOT NULL DEFAULT 0,
    cnt_total BIGINT NOT NULL DEFAULT 0,
    cnt_flaky BIGINT NOT NULL DEFAULT 0,
    normalizer      TEXT NOT NULL DEFAULT '',
    transform_chain TEXT NOT NULL DEFAULT '[]' -- JSON [{kind,id,version}]
);

-- Test run identity: one testrun per (project, external_ref). NULL external_ref is
-- tolerated (spec 01 failure table: WARN, idempotent per API key) — partial
-- unique index keeps multiple NULLs legal on both SQLite and Postgres.
CREATE UNIQUE INDEX uq_testruns_project_ref
    ON testruns(project_id, external_ref) WHERE external_ref IS NOT NULL;
CREATE INDEX ix_testruns_project ON testruns(project_id, created_at);

CREATE TABLE testrun_properties (
    testrun_id TEXT NOT NULL REFERENCES testruns(id) ON DELETE CASCADE,
    key       TEXT NOT NULL,
    value     TEXT NOT NULL,
    source    TEXT NOT NULL DEFAULT 'file', -- file | executor | ci | api | transform:<id>
    PRIMARY KEY (testrun_id, key, source)
);

CREATE TABLE test_cases (
    id                   TEXT PRIMARY KEY,
    project_id           TEXT NOT NULL REFERENCES projects(id),
    stable_key           TEXT NOT NULL,   -- winning key from the stable-key chain (spec 01)
    key_kind             TEXT NOT NULL
                         CHECK (key_kind IN ('testcase-id', 'history-id', 'full-name-hash')),
    full_name            TEXT NOT NULL DEFAULT '',
    name                 TEXT NOT NULL DEFAULT '',
    first_seen_testrun_id TEXT NOT NULL DEFAULT '',
    first_seen_at BIGINT NOT NULL, -- unix ms
    UNIQUE (project_id, stable_key)
);

CREATE TABLE test_results (
    id              TEXT PRIMARY KEY,
    testrun_id       TEXT NOT NULL REFERENCES testruns(id) ON DELETE CASCADE,
    project_id      TEXT NOT NULL,
    case_id         TEXT NOT NULL REFERENCES test_cases(id),
    filename        TEXT NOT NULL,         -- source file within the upload batch
    seq             INTEGER NOT NULL,      -- per-testrun ingest order; retry = lower seq
    status          TEXT NOT NULL
                    CHECK (status IN ('passed', 'failed', 'broken', 'skipped', 'unknown')),
    name            TEXT NOT NULL DEFAULT '',
    full_name       TEXT NOT NULL DEFAULT '',
    stage           TEXT NOT NULL DEFAULT '',
    message         TEXT NOT NULL DEFAULT '',
    trace           TEXT NOT NULL DEFAULT '',
    start_ms BIGINT NOT NULL DEFAULT 0,
    stop_ms BIGINT NOT NULL DEFAULT 0,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    retry_of        TEXT NOT NULL DEFAULT '', -- earlier result id for same case+testrun
    is_latest       INTEGER NOT NULL DEFAULT 1,
    flaky           INTEGER NOT NULL DEFAULT 0,
    flaky_hint      INTEGER NOT NULL DEFAULT 0, -- parser-level flaky (e.g. surefire rerun)
    history_id      TEXT NOT NULL DEFAULT '',
    test_case_id    TEXT NOT NULL DEFAULT '',
    stable_key      TEXT NOT NULL DEFAULT '',
    parameters_json TEXT NOT NULL DEFAULT '[]',
    steps_json      TEXT NOT NULL DEFAULT '[]',
    links_json      TEXT NOT NULL DEFAULT '[]',
    normalizer      TEXT NOT NULL DEFAULT '', -- e.g. "allure2@1" (recorded per result)
    attachments_json TEXT NOT NULL DEFAULT '[]', -- declared refs; late attachment batches link by source name (spec 02)
    created_at BIGINT NOT NULL          -- unix ms
);
CREATE INDEX ix_results_testrun ON test_results(testrun_id, seq);
CREATE INDEX ix_results_case ON test_results(case_id);
CREATE INDEX ix_results_filename ON test_results(testrun_id, filename);

CREATE TABLE test_labels (
    result_id TEXT NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    name      TEXT NOT NULL,
    value     TEXT NOT NULL, -- malformed (value-less) labels are skipped at parse, never stored
    PRIMARY KEY (result_id, name, value)
);
CREATE INDEX ix_labels_name_value ON test_labels(name, value);

CREATE TABLE attachments (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL,
    testrun_id  TEXT NOT NULL,
    result_id  TEXT NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    mime       TEXT NOT NULL DEFAULT '',
    size BIGINT NOT NULL DEFAULT 0,
    hash       TEXT NOT NULL, -- sha256 hex
    ref        TEXT NOT NULL, -- blobs/{sha256} — content-addressed, dedup put-if-absent (spec 03)
    stored_at BIGINT NOT NULL,
    UNIQUE (result_id, name, hash) -- one ref row per result attachment; the BLOB is what dedupes
);
CREATE INDEX ix_attachments_hash ON attachments(hash);

-- Run-file registry (batch + per-file status; (testrun, filename)+hash idempotency).
-- Rows are per upload attempt (bound to the batch); exactly one non-noop row
-- per immutable version is enforced by the partial unique index below —
-- noop re-upload attempts repeat the version bound to their own batch.
CREATE TABLE upload_batches (
    id           TEXT PRIMARY KEY,
    project_id   TEXT NOT NULL,
    testrun_id    TEXT NOT NULL,
    live         INTEGER NOT NULL DEFAULT 0,
    transform_skipped INTEGER NOT NULL DEFAULT 0, -- a fail-open hook was skipped (spec 02 flag)
    created_at BIGINT NOT NULL,
    completed_at BIGINT
);

CREATE TABLE upload_files (
    id           TEXT PRIMARY KEY,
    batch_id     TEXT NOT NULL REFERENCES upload_batches(id) ON DELETE CASCADE,
    testrun_id    TEXT NOT NULL,
    project_id   TEXT NOT NULL,
    filename     TEXT NOT NULL,        -- original name; storage key may carry a -vN suffix
    version      INTEGER NOT NULL,     -- 1, 2, ... immutable raw versions
    content_hash TEXT NOT NULL,
    size BIGINT NOT NULL,
    storage_key  TEXT NOT NULL,
    status       TEXT NOT NULL
                 CHECK (status IN ('stored', 'indexed', 'noop', 'quarantined', 'error')),
    detail       TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL,
    UNIQUE (batch_id, filename, version)
);
CREATE INDEX ix_upload_files_latest ON upload_files(testrun_id, filename, version);
-- Version allocation runs inside the write transaction behind the testrun-row
-- lock, so this is the belt-and-braces guard: at most one non-noop row per
-- stored version — a racing writer maps the conflict to the retry path
-- (spec 01 failure table).
CREATE UNIQUE INDEX uq_upload_files_version
    ON upload_files(testrun_id, filename, version) WHERE status != 'noop';

-- event_outbox: persistence for SSE resume / webhook replay (spec 05 consumes
-- later; this change only writes). Time-ordered ids double as sequence.
CREATE TABLE event_outbox (
    id         TEXT PRIMARY KEY,
    event_type TEXT NOT NULL,
    project_id TEXT NOT NULL DEFAULT '',
    testrun_id  TEXT NOT NULL DEFAULT '',
    actor      TEXT NOT NULL DEFAULT 'system',
    payload    TEXT NOT NULL, -- versioned JSON (spec 10)
    created_at BIGINT NOT NULL
);
CREATE INDEX ix_outbox_created ON event_outbox(created_at, id);
CREATE INDEX ix_outbox_type ON event_outbox(event_type, id);

-- +goose Down
DROP TABLE event_outbox;
DROP TABLE upload_files;
DROP TABLE upload_batches;
DROP TABLE attachments;
DROP TABLE test_labels;
DROP TABLE test_results;
DROP TABLE test_cases;
DROP TABLE testrun_properties;
DROP TABLE testruns;
DROP TABLE projects;
