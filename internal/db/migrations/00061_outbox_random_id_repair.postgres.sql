-- +goose Up
-- 00061_outbox_random_id_repair, Postgres twin (openspec
-- fix-outbox-random-id-strand, section 5 — the repair; the owner's
-- ruling). See the .sqlite.sql twin for the full root cause (an install
-- that accumulated random-id outbox rows before the forward fix stays
-- broken after it: retention keeps them, the live tail boots from MAX(id),
-- the notify cursor stays at a random value) — the same two statements the
-- Postgres way.
--
-- THE BOUND IS THE CLOCK, not a constant: B, the 48-bit hexadecimal of
-- now_ms + 86400000 (a day of slack), twelve lower-case digits — always
-- below '02' (2039-09-07) until then, so it covers every random id above
-- today's prefix (a constant '02' would leave the 0.14 % band between
-- today and 2039). Two edges, with numbers: (1) a random id minted within
-- the slack window ahead of now survives — 86 400 000 / 2^48, about 3 in
-- 10 million per random row — and sorts below the next day's genuine ids,
-- so it cannot hold a cursor for more than a day; (2) a genuine row whose
-- minting instance's clock ran more than a day ahead of this instance's
-- is removed with its event — one event per such row, and a clock that far
-- ahead already breaks the ordering everywhere.
--
-- (a) the rows at or above the bound go. (b) the notify cursor, where it
-- sits at or above the bound, becomes the newest REMAINING row's id (empty
-- when none remains); updated_at is untouched (a portable "now" is awkward
-- and the column is bookkeeping). NO REPLAY: events stranded below the old
-- cursor are not re-sent — the owner's call; the default, no flood of
-- stale notifications. The triage and tracker cursors are sequencer-minted
-- and never poisoned: untouched. Postgres reads now() once per transaction
-- (goose runs this file in its default transaction), so both statements
-- see one bound; ::bigint rounds the epoch milliseconds. No schema change.
DELETE FROM event_outbox
 WHERE id >= lpad(to_hex((extract(epoch FROM now()) * 1000)::bigint + 86400000), 12, '0');

UPDATE notify_consumer
   SET last_event_id = COALESCE((SELECT MAX(id) FROM event_outbox), '')
 WHERE id = 1
   AND last_event_id >= lpad(to_hex((extract(epoch FROM now()) * 1000)::bigint + 86400000), 12, '0');

-- +goose Down
-- A data repair has nothing to undo: the removed rows are gone by design
-- and the cursor's old value was the poison. The no-op keeps a Down present
-- so the chain's up/down/up cycle (TestMigrationUpDownUpCycle) runs every
-- file's Down.
SELECT 1;
