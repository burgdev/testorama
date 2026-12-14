-- +goose Up
-- Upload lease (openspec add-upload-lease): the uploader handshake's
-- server-side state. lease_refreshed_at is the last lease refresh in
-- unix ms; NULL = no lease was ever opened. "Warm" (refreshed within
-- the heartbeat timeout — one inactivity law, one knob) means an
-- uploader session is in flight: the implicit batch finish and the
-- timeout finisher hold off, and the run row presents uploading=true.
-- The stamp itself lives on the run row (not a side table): every
-- read surface (runs list, detail, TUI) needs it with zero joins, and
-- it is a single-row UPDATE on the PK — no index needed.
ALTER TABLE testruns ADD COLUMN lease_refreshed_at BIGINT;

-- +goose Down
ALTER TABLE testruns DROP COLUMN lease_refreshed_at;
