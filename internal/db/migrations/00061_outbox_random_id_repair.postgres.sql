-- +goose Up
-- 00061_outbox_random_id_repair, Postgres twin (openspec
-- fix-outbox-random-id-strand, section 5 — the repair; the owner's
-- ruling, re-ruled clock-free). See the .sqlite.sql twin for the full
-- root cause (an install that accumulated random-id outbox rows before
-- the forward fix stays broken after it: retention keeps them, the live
-- tail boots from MAX(id), the notify cursor stays at a random value) —
-- the same two statements the Postgres way.
--
-- NO CLOCK IS READ. The bound is PER ROW: each row is compared with its
-- OWN created_at, which every writer stamps in milliseconds beside its id
-- prefix — in one literal, in a read beside the mint, or in a now captured
-- earlier in the same request or transaction (all 20 insert sites;
-- milliseconds apart at most, far under the day of slack; the column is
-- BIGINT NOT NULL, unix ms). The repairing instance's boot clock must
-- never decide what is deleted: a board without a clock chip, a restored
-- VM or a container before time sync boots far behind real time, and a
-- bound read from that clock would delete every genuine row newer than
-- it, irreversibly.
--
-- (a) A row goes when its id is at or above the 48-bit hex of its own
-- created_at + 86400000 (a day of slack), guarded by created_at >=
-- 1000000000000 — a millisecond count is since 2001-09-09, so a stamp
-- that is not a millisecond count (from no known writer; a NULL is
-- impossible by the schema) can never delete a genuine row, at the price
-- of leaving a random row carrying such a stamp alone. The bound is
-- always below '02' (2039-09-07) until then, so the whole band above
-- today's prefix is covered. ONE edge, with its number: a random id less
-- than a day above its own row's created_at survives — 86 400 000 / 2^48,
-- about 3 in 10 million per random row — and sorts below the next day's
-- genuine ids, so it cannot hold a position for more than a day.
--
-- (b) The notify cursor, where it is ABOVE the newest remaining id, is
-- set to that id (empty when none remains); updated_at is untouched (a
-- portable "now" is awkward and the column is bookkeeping). A genuine
-- position is never above the newest retained row — retention prunes the
-- oldest first — so "above the newest remaining" means exactly "pointed
-- at a removed row"; clamping a cursor whose row was removed for another
-- reason is harmless (no future id lies between the two values).
--
-- A GENUINE ROW A CLOCK WROTE AHEAD is never removed: kept, it is the
-- newest id, and it holds the stream and the router until the clock
-- passes it — the state that clock had already produced before the
-- upgrade. The repair removes what an identifier proves random, never an
-- event. NO REPLAY: events stranded below the old cursor are not re-sent
-- (the owner's call, so that no flood of stale notifications follows).
-- The triage and tracker cursors are sequencer-minted and never poisoned:
-- untouched. The repair runs once: a pre-fix build writing to the same
-- database afterwards (a rollback, a second instance on a shared
-- Postgres) re-poisons it, and nothing repairs it again. No schema change.
DELETE FROM event_outbox
 WHERE id >= lpad(to_hex(created_at + 86400000), 12, '0')
   AND created_at >= 1000000000000;

UPDATE notify_consumer
   SET last_event_id = COALESCE((SELECT MAX(id) FROM event_outbox), '')
 WHERE id = 1
   AND last_event_id > COALESCE((SELECT MAX(id) FROM event_outbox), '');

-- +goose Down
-- A data repair has nothing to undo: the removed rows are gone by design
-- and the cursor's old value was the poison. The no-op keeps a Down present
-- so the chain's up/down/up cycle (TestMigrationUpDownUpCycle) runs every
-- file's Down.
SELECT 1;
