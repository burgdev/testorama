-- +goose Up
-- 00067_ingest_batch_packs (openspec add-ingest-batch-packs, design §3):
-- THE INDEX OF THE BATCH PACKS. A batch's files below the pack ceiling are
-- stored as ONE object — the pack, p/{project}/l/{run}/packs/{batch id}.tpk
-- — every file a framed member; storage stays the source of truth and this
-- file is the rebuildable index that lets ONE ranged read find a member.
-- One row per pack, one per member, and the blobs ledger learns where a
-- hash's canonical copy lives.
--
--   raw_packs
--     id          -- the pack's id IS its ingest batch's (one pack per
--                    batch; the FK pins it; NOT NULL is written on the
--                    key too — SQLite's non-integer PRIMARY KEY does not
--                    imply it): a busy restart carries the
--                    same batch id, overwrites the same key with the same
--                    bytes, and commits these rows with the batch's.
--     storage_key -- the pack object's key, unique: one object per id.
--     sha256      -- of the STORED bytes (the pack's), where a member's
--                    hash is of its ORIGINAL bytes.
--     members     -- the member count; a pack with nothing to store is no
--                    pack and no row (CHECK: at least one member).
--     format_version -- the pack head's version (TPK1), recorded at the
--                    write: a reader meets an unknown version here, as an
--                    error, before it spends a request on the object.
--     missing_at  -- unix ms when a packed read found the pack gone,
--                    truncated, replaced or failing verification (0 =
--                    whole); the sweep clears it when the object is back.
--                    The PACK is flagged, never a blobs ledger row: the
--                    ledger's word stays true of a hash's other copies.
--
--   raw_pack_members
--     pack_id     -- the pack; a member dies with its pack.
--     hash        -- sha256 hex of the ORIGINAL bytes: a ref is
--                    {pack key}/{hash}, and resolves here by primary key.
--     frame_offset, frame_len
--                 -- the frame's first byte and its WHOLE length, header
--                    plus payload: exactly the range one reader asks for.
--                    (The design's sketch says `offset`; the column is
--                    frame_offset because OFFSET is a keyword in both
--                    engines and the name pairs with frame_len.)
--     size        -- the ORIGINAL bytes' length (the decode must yield it).
--     encoding    -- 'zstd' (its own frame) or 'raw' (the skip-list, or
--                    compression off).
--
--   The three indexes: packs by testRun (the sweep's and the probes' way
--   in), the flagged packs (partial), members by hash (the holds, the
--   landed-hash probe and the repoint). Both tables carry the org stamp
--   (the tenancy law: the member's org is its pack's, stamped by
--   construction rather than exempted by derivation).
--
--   blobs.stored_as
--                 -- 'blob': a content-addressed object exists, or is
--                    trusted to, at the hash's blob key. 'pack': only pack
--                    members exist. fix-storage-trust-registered-blobs's
--                    rule "a registered hash lands no request" is true of a
--                    'blob' row only; its door treats a 'pack' row as not
--                    registered, writes the object, and the row becomes
--                    'blob' while the packed references keep serving from
--                    their members. Every row before this file reads
--                    'blob': nothing is rewritten and every INSERT writer
--                    stays valid.
--
-- ONE portable file (the "single portable SQL set" policy — every
-- statement below is SQLite AND Postgres; the up/down cycle test is both
-- engines' proof); Down drops exactly what Up adds in reverse order, the
-- fresh-schema policy.

CREATE TABLE raw_packs (
    id             TEXT PRIMARY KEY NOT NULL
                   REFERENCES upload_batches(id) ON DELETE CASCADE,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                   REFERENCES orgs(id),
    project_id     TEXT NOT NULL,
    testrun_id     VARCHAR(30) NOT NULL,
    storage_key    TEXT NOT NULL UNIQUE,
    sha256         TEXT NOT NULL,
    size           BIGINT NOT NULL,
    members        INTEGER NOT NULL CHECK (members >= 1),
    format_version INTEGER NOT NULL DEFAULT 1,
    created_at     BIGINT NOT NULL,
    missing_at     BIGINT NOT NULL DEFAULT 0
);
CREATE INDEX ix_raw_packs_testrun ON raw_packs(testrun_id);
CREATE INDEX ix_raw_packs_missing ON raw_packs(missing_at) WHERE missing_at != 0;

CREATE TABLE raw_pack_members (
    pack_id      TEXT NOT NULL REFERENCES raw_packs(id) ON DELETE CASCADE,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                 REFERENCES orgs(id),
    hash         TEXT NOT NULL,
    frame_offset BIGINT NOT NULL CHECK (frame_offset >= 0),
    frame_len    INTEGER NOT NULL CHECK (frame_len > 0),
    size         BIGINT NOT NULL CHECK (size >= 0),
    encoding     TEXT NOT NULL CHECK (encoding IN ('zstd', 'raw')),
    PRIMARY KEY (pack_id, hash)
);
CREATE INDEX ix_raw_pack_members_hash ON raw_pack_members(hash);

ALTER TABLE blobs ADD COLUMN stored_as TEXT NOT NULL DEFAULT 'blob'
    CHECK (stored_as IN ('blob', 'pack'));

-- +goose Down
ALTER TABLE blobs DROP COLUMN stored_as;
DROP INDEX ix_raw_pack_members_hash;
DROP TABLE raw_pack_members;
DROP INDEX ix_raw_packs_missing;
DROP INDEX ix_raw_packs_testrun;
DROP TABLE raw_packs;
