# Fix the breaker reset's self-deadlock: the manual reset closes and audits after the transaction

## Why

THE OWNER'S WORDS (2026-12-05, verbatim): "Make sure we can finish
everything today".

THE DEFECT (a product P1, CONFIRMED by reading; N1 of
`_work/briefs/spec-review-pattern-save-deadlock.round1.md`; the same
family as `fix-pattern-save-deadlock`, one level down). The consumer
opens a Write Tx in `Consumer.processResult` and runs `matchResultTx`
with `asyncTypes: true`; `matchTypeForInput` and `ladderResolveTx` call
`classifyAsyncSelection(ctx, tx, …)`, whose arm (4) calls
`breakerBlocks(ctx, q=tx, …)`. When the circuit is open and an
operator's manual-reset row (`triage.detector.breaker:<org>:<producer>`,
`resetAt` newer than the trip) is read, `breakerBlocks` calls
`breakerClose` → `breakerAudit` → `s.auditf` → `AuditWriter.Record` →
`InsertAudit`, an autocommit statement on the write pool the Tx holds.
That pool is `write.SetMaxOpenConns(1)` ("the single serialized
writer", `db.Open`): `database/sql.(*DB).conn` waits for a second
connection that cannot be granted until the Tx ends, and the Tx cannot
end until the audit returns. The park sweep reaches the same call
through `resolveParkUnitTx`, which opens its own Write Tx and calls
`classifyAsyncSelection(ctx, tx, …)` directly.
In the poll loop the typed pre-pass probes each gated producer Tx-free first and closes the circuit at once, so the consumer leg fires when the reset lands while a batch's events run; for a quiet producer's parks the sweep's `resolveParkUnitTx` is the first reader.

THE TRIGGER: an async detector selected as a project's primary, its
circuit open, and an operator's manual reset. THE IMPACT: the
consumer's context is the server's own and ends only at shutdown, so
nothing ends the wait. The consumer stops, and every other writer of
the instance (ingest, jobs, the tracker, every user's save) queues
behind the one connection UNTIL A RESTART. This is worse than the
pattern save, whose request ends when its client disconnects.

No test reaches it today: every breaker test (`TestBreakerTripResetAudit`
and the plugin-reset tests) probes with `s.db.Read` and a fake audit
hook. Nothing drives a manual reset through a Write Tx with the real
writer.

THE RULING THIS CHANGE APPLIES (the master's, for the sibling,
2026-12-05: audit rows keep their shape and only their timing moves,
after the commit, where every sibling audit stands; a failed
post-commit audit never rolls back a committed write and is never lost
silently). Here the row records a transition of in-memory machinery
state, not of the transaction's rows (design 3).

## What Changes

- `internal/triage` is the only package whose product code changes.
  Inside a transaction, the breaker's probe only OBSERVES an
  operator's reset. It answers not-blocked, as today, and notes the
  reset on the circuit's in-memory state. It does not close the
  circuit, write the row or issue any other I/O.
- One apply step, `breakerApplyResets`, closes each circuit whose noted
  reset still postdates its last trip and writes that circuit's
  `detector.breaker.reset` row, its shape unchanged (actor `system`,
  target `detector:<producer>@org:<org>`, `{"path": "manual"}`). The
  close and the row happen together. `Consumer.processResult` and
  `resolveParkUnitTx` run the apply once their Tx has ended, on every
  return path.
- The probes that hold no transaction (`breakerBlocks` on `s.db.Read`:
  the hook runner, the js run and seed, the preview, the plugin group)
  observe and apply in one step, as they close and audit at once
  today. The apply's compare-and-set means one reset writes ONE row,
  even when two probes observe it (today it can write two).
- UNTOUCHED: the classification's answers (a reset newer than the
  trip still reads not-blocked inside the Tx that read it), the
  cooldown and the auto reset (`breakerRecord`), the plugin-enable
  reset (`resetPluginProducerRecords` → `breakerClose`), the trip's
  row, `AuditWriter.Record`, the audit table, the pools, the contexts,
  the API, the migrations, the web UI.
- Pins (design 6): W, the witness (the consumer and the sweep on the
  real writer and the one-connection pool, focused, under a 60 s
  alarm); P2, the row is attempted only after the Tx has ended; P3, a
  source scan that no call path from `classifyAsyncSelection` reaches
  the audit and that both Tx holders run the apply; P4, one reset
  writes one row; P5, the failure law.
- Docs: one sentence in `docs-site/docs/guides/js-detectors.md` (the
  manual reset writes one `detector.breaker.reset` row with
  `path: manual` when a probe first observes it).

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `plugins`: one ADDED requirement, "A manual breaker reset is closed
  and audited outside the observing transaction". It covers when the
  close happens, one row per reset, and a failed row that is logged
  and never undoes the matching. The existing requirement "The
  detector breaker and the per-failure cap" is unchanged.

## Impact

- Code: `internal/triage/breaker.go` (the observing probe, the apply,
  `breakerBlocks` re-expressed over the two), `internal/triage/park.go`
  (`classifyAsyncSelection`'s arm (4); `resolveParkUnitTx`'s apply),
  `internal/triage/consumer.go` (`Consumer.processResult`'s apply). One
  new test file in `internal/triage`.
- Disjoint from `fix-pattern-save-deadlock` (its four files are
  `custom_patterns.go`, `overrides.go`, `plugin_rules.go` and
  `defect_merge.go`) and from `fix-server-battery-bound`. This change
  ADDs no `storage` requirement: the sibling's ADDED `storage`
  requirement (the write pool's one connection is never awaited twice)
  states the general law, and this change brings the breaker path
  under it.
- Security: the audit trail's integrity is security-adjacent, so the
  code review is OPUS (hard rule 2). A `security` delta: NONE, because
  no requirement of `openspec/specs/security/spec.md` speaks to when an
  audit row is written.
- Postgres (8 write connections): latent, not live. At most two Write
  Tx holders reach the path, the consumer's event and its sweep, so
  the pool is never exhausted. The move is dialect-independent
  (design 7).
- No migration, no API change, no UI change, no change to the content
  of any audit row.
