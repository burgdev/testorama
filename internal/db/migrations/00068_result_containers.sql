-- +goose Up
-- 00068_result_containers (openspec add-allure2-container-ingest,
-- design §5): the container fixtures of a test — one column, one
-- partial index, one side table; ONE portable file (every statement
-- below is SQLite AND Postgres; the up/down cycle pin runs on both
-- engines, internal/db/upgrade_00068_test.go; 00066 is the house's ADD
-- COLUMN … NOT NULL DEFAULT + partial index + DROP Down precedent,
-- 00033 the side-table shape).
--
-- THE FINDING (the proposal's): allure-pytest's AllureFileLogger names
-- every file with a FRESH uuid (AllureFileLogger._report_item), never
-- the item's own, and a container's `children` name the results'
-- CONTENT uuids. No file-name rule pairs a container to its test, so:
--
--   test_results.source_uuid
--                the result file's own `uuid` field as written ('' for a
--                file without one and for every non-Allure-2 format). The
--                ingest INSERT names it; nothing backfills it (the DB
--                alone cannot derive it: the file name's uuid is not the
--                content's). Not unique: a re-landed attempt under
--                another name shares it; the uuid is the attempt's
--                identity, never a unique key. The parser's fallback id
--                (file:<name>) is never a source uuid.
--   ix_results_source_uuid
--                partial on (testrun_id, source_uuid) WHERE source_uuid
--                <> '': the children-to-rows probe reads it, its WHERE
--                stating the same term beside the IN list (SQLite serves
--                a partial index only to a query that implies its WHERE:
--                INDEXED BY over the IN list alone fails "no query
--                solution", unpinned it scans).
--   result_containers
--                ONE row per landed container version per child: the
--                container's identity (its wire uuid, else its file
--                name), the registry version of the landing, and the
--                `befores`/`afters` entries as written. WHY NOT THE
--                STAGED CARRIER (steps_json): the body digests hash
--                steps_json (compare, the triage digests) — a fold would
--                change a result's body identity whenever a late
--                container landed; replacement inside a folded carrier
--                needs per-stage provenance; the container-first arrival
--                order needs a children index over landed containers, and
--                this table IS that index. No result_id: the read joins
--                by child_uuid against test_results.source_uuid, one rule
--                for every arrival order. Retention rides the testrun
--                (CASCADE); a per-result delete inside a live run leaves
--                that result's rows until the run's purge — a bounded
--                residue, never read.
--
--   befores_json / afters_json
--                the entry arrays through the compressed-content codec
--                steps_json uses (db.CompressContent: zstd frames,
--                magic-prefix transparent). Their type is BYTEA under
--                BOTH engines: SQLite takes any type name (a BLOB stays
--                a BLOB whatever the column's affinity), Postgres needs
--                bytea for bytes that are not UTF-8 — the one spelling
--                that keeps this file portable (00043's dialect pair was
--                the alternative; the spec asks for one file). No
--                DEFAULT: a portable bytea literal does not exist, and
--                only the ingest writes these columns, always naming them.

ALTER TABLE test_results ADD COLUMN source_uuid TEXT NOT NULL DEFAULT '';
CREATE INDEX ix_results_source_uuid ON test_results(testrun_id, source_uuid) WHERE source_uuid <> '';

CREATE TABLE result_containers (
    rid             BIGINT NOT NULL,      -- storage-tier, NEVER exposed
    id              TEXT NOT NULL UNIQUE,
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                    REFERENCES orgs(id),
    project_id      TEXT NOT NULL,
    testrun_id      VARCHAR(30) NOT NULL REFERENCES testruns(id) ON DELETE CASCADE,
    child_uuid      TEXT NOT NULL,        -- a result's source uuid (never empty: an empty child lands no row)
    container_uuid  TEXT NOT NULL DEFAULT '', -- the container's wire uuid ('' when the file carried none)
    filename        TEXT NOT NULL,        -- the registry file name (the identity when the wire uuid is empty)
    version         INTEGER NOT NULL,     -- the registry version of this landing
    befores_json    BYTEA NOT NULL,       -- the entries as written, compressed (db.CompressContent)
    afters_json     BYTEA NOT NULL,
    created_at      BIGINT NOT NULL,      -- unix ms; PK lead (partition shape); the report's stamp reads the newest
    PRIMARY KEY (created_at, rid),
    UNIQUE (testrun_id, filename, child_uuid)
);
CREATE INDEX ix_result_containers_child ON result_containers(testrun_id, child_uuid);

-- +goose Down
DROP TABLE result_containers;
DROP INDEX ix_results_source_uuid;
ALTER TABLE test_results DROP COLUMN source_uuid;
