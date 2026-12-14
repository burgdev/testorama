# Fix tus pool race — review round (boot recovery + Close wait)

## Why

The fix-tus-pool-race lifecycle fix (uncommitted in the tree) survived its
review with a FIX-FIRST verdict: two MUSTs and three minors. The kept-at-
cancel staged bytes were "salvage" in comments only — no boot scan ever
read them, the only reader was `sweepStaged`, which DELETES them after the
24h TTL. And `Server.Close()` cancelled the pool but never waited for it:
a worker past finish's entry guards kept promoting against a DB the caller
closed right after.

## MUST 1 — boot-time recovery is real

`initTus` now runs a RECOVERY pass (`tusPlane.recoverStaged`) at the head
of the consumer goroutine, BEFORE the pool consumes live events: every
staging entry whose data file holds its full declared size (the durable
offset — tusd's filestore never re-persists the `.info` offset after
chunks; `GetUpload` re-derives it from the data file too) is re-fed
through the SAME `finish` promote path as live completions — binding,
checksum and result-linkage metadata come from the staged `.info`.
No "already promoted?" DB pre-check is needed: re-feeding is idempotent
(PutIfAbsent dedupes the blob, attachment rows are ON CONFLICT DO NOTHING);
a fully-successful promote removes its staged bytes even at shutdown
(minor a), so completed leftovers are exactly the not-yet-promoted ones.
Bounded: one log line per recovered upload; partials are never touched
(the client resumes those via the protocol). Pinned end-to-end by
`TestTusPoolShutdownMidDrain` (every burst row EVENTUALLY appears after a
shutdown-mid-drain + reboot over the same staging dir — the old assertion
only proved staged bytes exist, which is deferred loss) and unit-pinned by
`TestTusRecoverableUploadScan`.

## MUST 2 — Close() waits for the pool (bounded)

`tusPlane.done` closes only after `recoverStaged` AND `poolConsume` have
returned (and `poolConsume` waits out its workers). `Server.Close` waits
on it (`tusCloseWait`, 5s) and then log-and-proceeds — a wedged pool can
no longer hang shutdown, and whatever it holds stays staged for the next
boot's recovery. Pinned by `TestTusCloseWaitsForPoolDone` (drain wait,
wedge bound, idempotence, no-plane fast path).

## Minors folded

- (a) `finish` carries a `promoted` flag: a fully-successful promote
  clears its staged bytes even under a canceled ctx (keeping them would
  double-process on the next boot's recovery pass — duplicate events,
  wasted hashing).
- (b) The blocked-sender caveat is documented on `poolConsume`: a tusd
  handler parked on the unbuffered `CompleteUploads <-` when the pool
  stops reading leaks until process exit (its response never left, so no
  client saw the upload succeed).
- (c) The false "next boot finishes the salvage" / "restart path"
  comments now name the actual mechanism (`recoverStaged`) or were
  rewritten truthfully.

## Zone

internal/server/tus.go, tus_race_test.go, tus_internal_test.go,
it_tus_test.go; internal/server/server.go ONLY the surgical Close wait
(flagged shared wiring).
