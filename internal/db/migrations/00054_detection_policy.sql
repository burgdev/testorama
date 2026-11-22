-- +goose Up
-- The detection policy (openspec add-detection-policy, slice 2 of the
-- detector platform): proposed_by on triage_suggestions — the ordered
-- suggest list's recorder. On a primary miss, each configured suggest
-- type is probed in LIST ORDER; the first hit sets defect_id with the
-- type's declared confidence, and proposed_by names WHICH suggest type
-- proposed the candidate ('' on plain misses and every legacy row:
-- the historical message tier never recorded its proposer, and the
-- default policy's [message] list reads it back from day one).
ALTER TABLE triage_suggestions ADD COLUMN proposed_by TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE triage_suggestions DROP COLUMN proposed_by;
