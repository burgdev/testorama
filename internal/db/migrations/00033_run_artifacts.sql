-- +goose Up
-- Run-level artifacts (openspec add-run-artifacts): Allure-3 parity for
-- the RUN plane — global errors and global attachments (stdout/stderr
-- captures, process errors, custom globals). One row per run-scoped
-- artifact:
--
--   kind        stdout | stderr | error | attachment (the globals tabs)
--   name        display name (attachment name, error headline, "stdout")
--   content     inline TEXT body for stdout/stderr/error rows, CAPPED at
--               write time (1 MiB) — attachment-kind rows keep it empty
--               and point at the blob plane instead (ref/hash below)
--   hash/ref    attachment-kind rows: sha256 + {org}/blobs/{sha256} —
--               the SAME content-addressed blob plane + blobs ledger the
--               result-attachment plane uses (dedup within the org)
--   meta_json   structured fidelity fields (environment, expected,
--               actual — the allure3 globals reader shapes)
--   source      provenance: ingested (a *-globals.json in a results
--               batch) | api | cli (testo upload --global-*)
--
-- Identity is (testrun_id, kind, name, source): a re-upload from the
-- same lane REPLACES its row (latest stdout wins; identical re-ingest is
-- idempotent), distinct lanes never clobber each other. org_id on every
-- row (the tenancy law), like every slice-1 table.

CREATE TABLE run_artifacts (
    rid         BIGINT NOT NULL,      -- storage-tier, NEVER exposed
    id          TEXT NOT NULL UNIQUE,
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    project_id  TEXT NOT NULL,
    testrun_id  VARCHAR(30) NOT NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('stdout','stderr','error','attachment')),
    name        TEXT NOT NULL,
    mime        TEXT NOT NULL DEFAULT '',
    size        BIGINT NOT NULL DEFAULT 0,
    content     TEXT NOT NULL DEFAULT '',
    hash        TEXT NOT NULL DEFAULT '', -- sha256 hex (attachment rows; '' while bytes are pending)
    ref         TEXT NOT NULL DEFAULT '', -- {org}/blobs/{sha256} — org-scoped, deduped within the org only
    source_file TEXT NOT NULL DEFAULT '', -- results-dir filename an ingested attachment references
    meta_json   TEXT NOT NULL DEFAULT '{}',
    source      TEXT NOT NULL CHECK (source IN ('ingested','api','cli')),
    created_at  BIGINT NOT NULL,
    deleted_at  BIGINT,                -- retention tombstone (same posture as attachments)
    PRIMARY KEY (created_at, rid),
    UNIQUE (testrun_id, kind, name, source)
);
CREATE INDEX ix_run_artifacts_run ON run_artifacts(testrun_id);

-- +goose Down
DROP TABLE run_artifacts;
