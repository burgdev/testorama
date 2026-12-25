-- +goose Up
-- 00070_cold_storage_place (openspec add-cold-storage-tier, design §5.1):
-- THE PLACE — which storage root holds a blob's or a pack's object, and
-- when that last changed. One portable file (every statement is SQLite
-- AND Postgres), no data rewritten: every existing row reads 'hot',
-- which is true.
--
--   blobs.place, raw_packs.place
--                'hot' (TESTORAMA_STORAGE) or 'cold'
--                (TESTORAMA_STORAGE_COLD). A blobs row with stored_as
--                'pack' says nothing: its packs' rows carry theirs.
--   blobs.placed_at, raw_packs.placed_at
--                unix MILLISECONDS of the row's last change of place,
--                0 = never. It holds an object that was just moved or
--                uploaded again for a full cold age.
--
-- The partial indexes hold the cold rows alone: "is anything cold?" is
-- answered from an empty index on an instance without a tier.

ALTER TABLE blobs ADD COLUMN place TEXT NOT NULL DEFAULT 'hot' CHECK (place IN ('hot', 'cold'));
ALTER TABLE blobs ADD COLUMN placed_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE raw_packs ADD COLUMN place TEXT NOT NULL DEFAULT 'hot' CHECK (place IN ('hot', 'cold'));
ALTER TABLE raw_packs ADD COLUMN placed_at BIGINT NOT NULL DEFAULT 0;
CREATE INDEX ix_blobs_cold ON blobs(org_id, hash) WHERE place = 'cold';
CREATE INDEX ix_raw_packs_cold ON raw_packs(testrun_id) WHERE place = 'cold';

-- +goose Down
-- For development only: a binary before this change reads the hot root
-- alone, so a downgrade after moves follows the docs' "Leaving the tier"
-- steps first.
DROP INDEX ix_raw_packs_cold;
DROP INDEX ix_blobs_cold;
ALTER TABLE raw_packs DROP COLUMN placed_at;
ALTER TABLE raw_packs DROP COLUMN place;
ALTER TABLE blobs DROP COLUMN placed_at;
ALTER TABLE blobs DROP COLUMN place;
