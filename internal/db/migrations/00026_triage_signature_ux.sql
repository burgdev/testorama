-- +goose Up
-- Triage signature UX (openspec add-triage-signature-ux): transparent
-- signatures, match-confidence tiers, and editable pattern overrides.
--
-- Signature transparency: defects and suggestions store the normalized
-- signature (status + message lines + trace frames) as JSON alongside
-- the opaque hash; the concrete regexes are derived from it on read.
--
-- Message tier: defects store a message_key (status + normalized message
-- lines, no case key) so a same-message/different-trace failure can
-- SUGGEST a merge (confidence medium) without ever auto-attaching. Only
-- computed defects participate — an overridden defect is matched by its
-- human pattern alone (the no-resurrection rule).
--
-- Ownership rule: match_source records whether a defect is matched by
-- its computed fingerprint ('computed') or a stored human pattern
-- ('override'). An override REPLACES the fingerprint — never supplements
-- it — and the abandoned fingerprint becomes unclaimed (failures of the
-- old shape produce fresh suggestions, never a re-attach).

ALTER TABLE defects ADD COLUMN signature TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN message_key TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN match_source TEXT NOT NULL DEFAULT 'computed'
                   CHECK (match_source IN ('computed', 'override'));
ALTER TABLE defects ADD COLUMN override_message TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN override_trace TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN overridden_by TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN overridden_at BIGINT;
CREATE INDEX ix_defects_message_key ON defects(project_id, message_key)
    WHERE message_key <> '' AND match_source = 'computed';

ALTER TABLE triage_suggestions ADD COLUMN confidence TEXT NOT NULL DEFAULT '';
-- The triggering failure's normalized signature (JSON), stored for the
-- popover alongside the sample text.
ALTER TABLE triage_suggestions ADD COLUMN signature TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE triage_suggestions DROP COLUMN signature;
ALTER TABLE triage_suggestions DROP COLUMN confidence;
DROP INDEX ix_defects_message_key;
ALTER TABLE defects DROP COLUMN overridden_at;
ALTER TABLE defects DROP COLUMN overridden_by;
ALTER TABLE defects DROP COLUMN override_trace;
ALTER TABLE defects DROP COLUMN override_message;
ALTER TABLE defects DROP COLUMN match_source;
ALTER TABLE defects DROP COLUMN message_key;
ALTER TABLE defects DROP COLUMN signature;
