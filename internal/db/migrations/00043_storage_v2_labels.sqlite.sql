-- +goose Up
-- Storage v2: the labels dictionary (openspec add-storage-v2; the
-- advisor's recorded lever, fix-db-bloat-and-storage-view). The
-- specimen evidence: test_labels 8.3 MiB table + 7.2 MiB indexes for
-- 78,104 rows carrying only ~780 DISTINCT (name, value) pairs — the
-- bytes are the repeated TEXT keys and per-row org_id, not the
-- strings. The dictionary keys through the label_kinds kind keyspace
-- (ONE taxonomy: `tag` is a kind); NO hard FK to label_kinds because
-- default kinds live only in the code-level registry and drafts are
-- inserted in the same batch transaction. NO org_id: derived via
-- result/project like every other project-leading surface.
--
-- DIALECT-SPLIT FILE (db.go filters .sqlite.sql from Postgres): the
-- pair table is WITHOUT ROWID — the PK (result_rid, label_id) IS the
-- table b-tree, and the secondary index covers the value->results
-- direction; every pair read in either direction is index-only.

-- Backfill bookkeeping for the Go-side content pass at Migrate (zstd
-- steps compression + attachments_json retirement): a resumable
-- cursor, so an interrupted pass continues at the next boot instead of
-- rescanning (or skipping) the big DB.
CREATE TABLE storage_meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
INSERT INTO storage_meta (key, value) VALUES ('storage_v2_backfill', 'pending');

-- The integer join key becomes a real constraint (rid was already
-- unique by deterministic mint; the pair FK needs it).
CREATE UNIQUE INDEX uq_results_rid ON test_results(rid);

-- The dictionary. id is the rowid alias (INTEGER PRIMARY KEY): a
-- single B-tree rowid probe per pair read; UNIQUE is the
-- project-scoped seek for value->results.
CREATE TABLE label_values (
    id         INTEGER PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL,
    value      TEXT NOT NULL,
    UNIQUE (project_id, kind, value)
);

-- The pairs: int-keyed, covering in both directions (PK
-- (result_rid, label_id) + ix (label_id, result_rid)), WITHOUT ROWID
-- (no rowid copy, no separate PK index — half the bytes of the wide
-- table at the owner shape).
CREATE TABLE result_labels (
    result_rid INTEGER NOT NULL REFERENCES test_results(rid) ON DELETE CASCADE,
    label_id   INTEGER NOT NULL REFERENCES label_values(id) ON DELETE CASCADE,
    PRIMARY KEY (result_rid, label_id)
) WITHOUT ROWID;
CREATE INDEX ix_result_labels_label ON result_labels(label_id, result_rid);

-- Backfill (pure SQL — portable on both engines). DISTINCT collapses
-- the 78k rows to the ~780 dictionary entries; the pair join is
-- unique by construction (old UNIQUE (result_id, name, value)).
INSERT INTO label_values (project_id, kind, value)
SELECT DISTINCT r.project_id, l.name, l.value
FROM test_labels l
JOIN test_results r ON r.id = l.result_id;

INSERT INTO result_labels (result_rid, label_id)
SELECT DISTINCT r.rid, lv.id
FROM test_labels l
JOIN test_results r ON r.id = l.result_id
JOIN label_values lv ON lv.project_id = r.project_id AND lv.kind = l.name AND lv.value = l.value;

-- steps_json becomes the zstd side (SQLite dynamic typing stores the
-- BLOB under TEXT affinity unchanged; the Go codec decodes on detail
-- fetch only, legacy JSON passes through by magic-prefix check).
-- This file's schema is unchanged on SQLite — the PG twin ALTERs the
-- column to BYTEA.

-- The compatibility VIEW: every column the unmigrated readers select
-- (lid/org_id/created_at were stamped from the same batch p.now/org as
-- the result itself, so the derived values are identical; lid is
-- storage-tier and never read — the result's rid stands in). Readers
-- OUTSIDE this change's zone (internal/metrics batchedLabels,
-- internal/triage verify.go, server spec tests) keep working against
-- this view; the INSTEAD OF triggers keep the legacy writer contract
-- (duplicate pairs ignored — the old UNIQUE (result_id, name, value)
-- behavior).
DROP TABLE test_labels;
-- +goose StatementBegin
-- The ORDER BY is part of the CONTRACT, not presentation: first-value-
-- wins readers without their own ORDER BY (internal/metrics
-- batchedLabels) must see values in TEXT order per (result, name) —
-- the old UNIQUE(result_id, name, value) index gave that order for
-- free; the dictionary's rowid order would NOT (insertion order).
-- Outer queries with their own ORDER BY override it, as usual.
CREATE VIEW test_labels (lid, org_id, result_id, name, value, created_at) AS
SELECT r.rid, r.org_id, r.id, lv.kind, lv.value, r.created_at
FROM result_labels rl
JOIN label_values lv ON lv.id = rl.label_id
JOIN test_results r ON r.rid = rl.result_rid
ORDER BY r.id, lv.kind, lv.value;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER trg_test_labels_insert INSTEAD OF INSERT ON test_labels BEGIN
    INSERT OR IGNORE INTO label_values (project_id, kind, value)
    SELECT r.project_id, NEW.name, NEW.value FROM test_results r WHERE r.id = NEW.result_id;
    INSERT OR IGNORE INTO result_labels (result_rid, label_id)
    SELECT r.rid, lv.id FROM test_results r
    JOIN label_values lv ON lv.project_id = r.project_id AND lv.kind = NEW.name AND lv.value = NEW.value
    WHERE r.id = NEW.result_id;
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER trg_test_labels_update INSTEAD OF UPDATE ON test_labels BEGIN
    DELETE FROM result_labels WHERE result_rid = (SELECT rid FROM test_results WHERE id = OLD.result_id)
      AND label_id = (SELECT lv.id FROM label_values lv
                      JOIN test_results r ON r.project_id = lv.project_id
                      WHERE r.id = OLD.result_id AND lv.kind = OLD.name AND lv.value = OLD.value
                      LIMIT 1);
    INSERT OR IGNORE INTO label_values (project_id, kind, value)
    SELECT r.project_id, NEW.name, NEW.value FROM test_results r WHERE r.id = NEW.result_id;
    INSERT OR IGNORE INTO result_labels (result_rid, label_id)
    SELECT r.rid, lv.id FROM test_results r
    JOIN label_values lv ON lv.project_id = r.project_id AND lv.kind = NEW.name AND lv.value = NEW.value
    WHERE r.id = NEW.result_id;
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER trg_test_labels_delete INSTEAD OF DELETE ON test_labels BEGIN
    DELETE FROM result_labels WHERE result_rid = (SELECT rid FROM test_results WHERE id = OLD.result_id)
      AND label_id = (SELECT lv.id FROM label_values lv
                      JOIN test_results r ON r.project_id = lv.project_id
                      WHERE r.id = OLD.result_id AND lv.kind = OLD.name AND lv.value = OLD.value
                      LIMIT 1);
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER trg_test_labels_delete;
DROP TRIGGER trg_test_labels_update;
DROP TRIGGER trg_test_labels_insert;
DROP VIEW test_labels;
-- The wide table returns (lid from ROW_NUMBER: the original
-- deterministic InternalRid is a Go sha, not expressible in SQL; lid
-- is storage-tier, never read — uniqueness is all that ever mattered).
CREATE TABLE test_labels (
    lid        BIGINT NOT NULL,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    value      TEXT NOT NULL,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (created_at, lid),
    UNIQUE (result_id, name, value)
);
CREATE INDEX ix_labels_name_value ON test_labels(name, value);
INSERT INTO test_labels (lid, org_id, result_id, name, value, created_at)
SELECT ROW_NUMBER() OVER (ORDER BY r.id, lv.kind, lv.value),
       r.org_id, r.id, lv.kind, lv.value, r.created_at
FROM result_labels rl
JOIN label_values lv ON lv.id = rl.label_id
JOIN test_results r ON r.rid = rl.result_rid;
DROP INDEX ix_result_labels_label;
DROP TABLE result_labels;
DROP TABLE label_values;
DROP INDEX uq_results_rid;
DROP TABLE storage_meta;
