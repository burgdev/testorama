-- +goose Up
-- Space icons (openspec fix-nav-selectors, owner ruling 2026-11-16
-- verbatim: "Add the option to add a space icon (svg or png, with crop
-- option and reduce it before storing. Store as blob in DB)"): one
-- operator-uploaded square icon per space, rendered in the rail's space
-- selector (the letter fallback answers when absent).
--
-- THE BLOB PLANE, not a naked column: the bytes are a content-addressed
-- blob in the object store (storage is truth), the ledger row in blobs
-- keeps the accounting (blobledger.Referrers names spaces as a fourth
-- referrer), and THESE columns are the space's live reference — the
-- same shape every referrer table carries (org_id + hash + size + a
-- timestamp), so the reconcile/GC/quota machinery covers icon blobs
-- with zero special cases. The client crop/downscales BEFORE upload
-- (128px square target); the server re-caps and sanitizes (svg) — the
-- stored bytes are always small, typed and inert.
--
-- icon_hash '' = no icon (every read degrades to the letter fallback);
-- icon_mime is the SERVE mime ('image/svg+xml' | 'image/png'), never
-- the client-declared upload mime; icon_at is the set-time epoch ms
-- (audit + cache-busting ?v= in the API's icon URL).

ALTER TABLE spaces ADD COLUMN icon_hash VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE spaces ADD COLUMN icon_size BIGINT NOT NULL DEFAULT 0;
ALTER TABLE spaces ADD COLUMN icon_mime TEXT NOT NULL DEFAULT '';
ALTER TABLE spaces ADD COLUMN icon_at BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE spaces DROP COLUMN icon_at;
ALTER TABLE spaces DROP COLUMN icon_mime;
ALTER TABLE spaces DROP COLUMN icon_size;
ALTER TABLE spaces DROP COLUMN icon_hash;
