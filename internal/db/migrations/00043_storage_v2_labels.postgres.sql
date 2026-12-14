-- +goose Up
-- Storage v2: the labels dictionary (openspec add-storage-v2) — the
-- Postgres twin of 00043_storage_v2_labels.sqlite.sql (db.go filters
-- .postgres.sql from SQLite; the shared shape and reasoning live in
-- the sqlite twin's comments and the change's design.md).
--
-- PG layout — the EXPLICIT decision (against the archived design's
-- "(created_at, lid) partition autoindex" comment): a plain pair table
-- with UNIQUE (result_rid, label_id) + secondary (label_id,
-- result_rid). Postgres has no WITHOUT ROWID; the pair table carries
-- no created_at (a partition-shaped PK would need a fabricated lead
-- column), and both join directions stay index-only b-trees.

CREATE TABLE storage_meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
INSERT INTO storage_meta (key, value) VALUES ('storage_v2_backfill', 'pending');

-- The integer join key becomes a real constraint (rid was already
-- unique by deterministic mint; the pair FK requires it on PG).
CREATE UNIQUE INDEX uq_results_rid ON test_results(rid);

CREATE TABLE label_values (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL,
    value      TEXT NOT NULL,
    UNIQUE (project_id, kind, value)
);

CREATE TABLE result_labels (
    result_rid BIGINT NOT NULL REFERENCES test_results(rid) ON DELETE CASCADE,
    label_id   BIGINT NOT NULL REFERENCES label_values(id) ON DELETE CASCADE,
    PRIMARY KEY (result_rid, label_id)
);
CREATE INDEX ix_result_labels_label ON result_labels(label_id, result_rid);

INSERT INTO label_values (project_id, kind, value)
SELECT DISTINCT r.project_id, l.name, l.value
FROM test_labels l
JOIN test_results r ON r.id = l.result_id;

INSERT INTO result_labels (result_rid, label_id)
SELECT DISTINCT r.rid, lv.id
FROM test_labels l
JOIN test_results r ON r.id = l.result_id
JOIN label_values lv ON lv.project_id = r.project_id AND lv.kind = l.name AND lv.value = l.value;

-- steps_json becomes the zstd side: BYTEA (legacy JSON rows are
-- converted byte-for-byte via convert_to UTF8; the Go pass at Migrate
-- then compresses them — decode passes non-zstd bytes through, so the
-- window between ALTER and backfill is transparent). The TEXT default
-- ('[]') must go first — PG refuses to auto-cast a text default to
-- bytea — and returns as the bytea literal for the same bytes.
ALTER TABLE test_results ALTER COLUMN steps_json DROP DEFAULT;
ALTER TABLE test_results ALTER COLUMN steps_json TYPE BYTEA
    USING convert_to(steps_json, 'UTF8');
ALTER TABLE test_results ALTER COLUMN steps_json SET DEFAULT '\x5b5d'::bytea;

DROP TABLE test_labels;
-- The ORDER BY is part of the CONTRACT, not presentation (see the
-- sqlite twin): first-value-wins readers without their own ORDER BY
-- must see values in TEXT order; PG honors a view's ORDER BY the same
-- way (outer ORDER BY overrides).
CREATE VIEW test_labels (lid, org_id, result_id, name, value, created_at) AS
SELECT r.rid, r.org_id, r.id, lv.kind, lv.value, r.created_at
FROM result_labels rl
JOIN label_values lv ON lv.id = rl.label_id
JOIN test_results r ON r.rid = rl.result_rid
ORDER BY r.id, lv.kind, lv.value;

-- Legacy writer contract through the view (duplicate pairs ignored —
-- the old UNIQUE (result_id, name, value) behavior).
-- +goose StatementBegin
CREATE FUNCTION trg_test_labels_insert() RETURNS trigger AS $$
BEGIN
    INSERT INTO label_values (project_id, kind, value)
    SELECT r.project_id, NEW.name, NEW.value FROM test_results r WHERE r.id = NEW.result_id
    ON CONFLICT DO NOTHING;
    INSERT INTO result_labels (result_rid, label_id)
    SELECT r.rid, lv.id FROM test_results r
    JOIN label_values lv ON lv.project_id = r.project_id AND lv.kind = NEW.name AND lv.value = NEW.value
    WHERE r.id = NEW.result_id
    ON CONFLICT DO NOTHING;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER trg_test_labels_insert INSTEAD OF INSERT ON test_labels
    FOR EACH ROW EXECUTE FUNCTION trg_test_labels_insert();

-- +goose StatementBegin
CREATE FUNCTION trg_test_labels_update() RETURNS trigger AS $$
BEGIN
    DELETE FROM result_labels rl
    WHERE rl.result_rid = (SELECT rid FROM test_results WHERE id = OLD.result_id)
      AND rl.label_id = (SELECT lv.id FROM label_values lv
                         JOIN test_results r ON r.project_id = lv.project_id
                         WHERE r.id = OLD.result_id AND lv.kind = OLD.name AND lv.value = OLD.value
                         LIMIT 1);
    INSERT INTO label_values (project_id, kind, value)
    SELECT r.project_id, NEW.name, NEW.value FROM test_results r WHERE r.id = NEW.result_id
    ON CONFLICT DO NOTHING;
    INSERT INTO result_labels (result_rid, label_id)
    SELECT r.rid, lv.id FROM test_results r
    JOIN label_values lv ON lv.project_id = r.project_id AND lv.kind = NEW.name AND lv.value = NEW.value
    WHERE r.id = NEW.result_id
    ON CONFLICT DO NOTHING;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER trg_test_labels_update INSTEAD OF UPDATE ON test_labels
    FOR EACH ROW EXECUTE FUNCTION trg_test_labels_update();

-- +goose StatementBegin
CREATE FUNCTION trg_test_labels_delete() RETURNS trigger AS $$
BEGIN
    DELETE FROM result_labels rl
    WHERE rl.result_rid = (SELECT rid FROM test_results WHERE id = OLD.result_id)
      AND rl.label_id = (SELECT lv.id FROM label_values lv
                         JOIN test_results r ON r.project_id = lv.project_id
                         WHERE r.id = OLD.result_id AND lv.kind = OLD.name AND lv.value = OLD.value
                         LIMIT 1);
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER trg_test_labels_delete INSTEAD OF DELETE ON test_labels
    FOR EACH ROW EXECUTE FUNCTION trg_test_labels_delete();

-- +goose Down
DROP TRIGGER trg_test_labels_delete ON test_labels;
DROP FUNCTION trg_test_labels_delete();
DROP TRIGGER trg_test_labels_update ON test_labels;
DROP FUNCTION trg_test_labels_update();
DROP TRIGGER trg_test_labels_insert ON test_labels;
DROP FUNCTION trg_test_labels_insert();
DROP VIEW test_labels;
ALTER TABLE test_results ALTER COLUMN steps_json DROP DEFAULT;
ALTER TABLE test_results ALTER COLUMN steps_json TYPE TEXT
    USING convert_from(steps_json, 'UTF8');
ALTER TABLE test_results ALTER COLUMN steps_json SET DEFAULT '[]';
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
