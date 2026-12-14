# Fix the pattern save's self-deadlock: the claim-release audit moves after the commit

## Why

THE OWNER'S WORDS (2026-12-05, verbatim): "Make sure we can finish
everything today".

THE DEFECT (a product P1, CONFIRMED). Since `95bde82b` (2026-11-24,
"Land the custom patterns …") every pattern save that narrows a defect
deadlocks on itself. By symbol: `applyCustomNarrowingTx`
(`internal/triage/custom_patterns.go`) runs inside the Write Tx; when
the DELETE of a narrowed-away shape's registry claim touches a row it
calls `s.auditf` at once, still inside the Tx; `auditf` reaches the
server's closure (`initTriage`, `internal/server/server.go`) over
`AuditWriter.Record`, whose only write is `InsertAudit` — an
`ExecContext` on the pool bound to the same `d.Write`
(`dbqueries.NewRebind(d.Write, d.Rebind)`). That pool is
`write.SetMaxOpenConns(1)`, "the single serialized writer"
(`internal/db/db.go`): the handler holds its one connection, so
`database/sql.(*DB).conn` queues for a second that cannot be granted
until the Tx ends, and the Tx cannot end until the audit returns.

THE FACTS (the disposition,
`_work/briefs/disposition-server-t1-reds-2026-12-05.md`; every code
claim re-read by symbol on `d16f98b6`, unchanged):

- 6 of 6 focused runs of `TestDefectD0AbsorbAttach` hung on the
  identical stack: the test in the client's `Do`, the handler in
  `(*DB).conn` under `InsertAudit` under `Record` under `auditf` under
  `applyCustomNarrowingTx`, the Tx's `awaitDone` on the same pointer,
  and the env's background planes queued behind on the one pool.
- With ONLY that `s.auditf` call disabled: `ok 8.114s`, the whole test
  green.
- The audit bound to the READ pool is NOT a fix, measured: `ok
  68.683s` (the test 66.12 s) and two `ERROR audit: write failed
  action=defect.fingerprint_claim.release err="database is locked (5)
  (SQLITE_BUSY)"` 30 s apart — the write Tx holds the RESERVED lock
  from BEGIN (`_txlock=immediate`).
- Every one of the 11 recorded executions since 11-24 hung. In the
  batteries the test sat at `t.Parallel()` and never got a slot before
  the cut, which is why it read as "one observation".
- No timeout of its own ends it: the wait is in `database/sql`'s pool,
  so `busy_timeout` never starts. In production the request hangs
  until the client disconnects (the server sets `ReadHeaderTimeout`
  only; the UI's fetch carries no timeout); then the context is
  canceled, the Tx rolls back, the save is lost, and until that
  moment every other writer of the instance (jobs, tracker, consumer,
  other users' saves) waits the same stretch.

THE MASTER'S RULING (2026-12-05, verbatim): "KEEP the per-claim audit
rows, their shape unchanged; only their TIMING moves: the released
claims are collected inside the Tx and their
`defect.fingerprint_claim.release` rows are emitted AFTER the commit,
where every sibling audit already stands (`custom_patterns.go:443`,
`:1035`, `overrides.go:89`, `fingerprint_aliases.go:402`); if the
post-commit audit fails, the save stands (committed) and the audit's
failure is logged and counted as every sibling's (never a rollback of
a committed save; never a lost row silently: say which and pin it)."

## What Changes

- `internal/triage` is the only package whose product code changes.
  `applyCustomNarrowingTx` stops auditing inside the Tx: it appends
  each released claim (its `fpType` and fingerprint) to the
  `customEditApplied` it already answers, in the release loop's order,
  and keeps counting `released` as today. One helper beside the
  narrowing writes the per-claim rows; each of the five entry points
  that open the Write Tx calls it right after its `tx.Commit()` and
  before its own summary row (`defect.pattern_override`,
  `pattern.create`, `pattern.update`, `pattern.accept`,
  `defect.merge`).
- The rows keep their shape: action `defect.fingerprint_claim.release`,
  target `defect:<id>`, the claim's fingerprint and `fpType` as the
  before state, the reason as the after state, the same actor. The
  summary rows' `released` / `claimsReleased` counts do not change.
- The failure law, said once (design 5): the hook returns nothing, so
  a committed save can no longer be undone by its audit; a row that
  fails to write is logged by `AuditWriter.Record` with the action
  named and counted as every audit action is; the rows that fail are
  the ones lost, never the save.
- UNTOUCHED: the narrowing's SQL and order (the gate before the
  re-match), `AuditWriter.Record` and the audit table, the pools (one
  write connection stays), the request context (no new timeout), the
  API, the migrations, the web UI.
- Pins (design 6): P1 the witness `TestDefectD0AbsorbAttach`, its file
  unchanged, run focused under `-timeout=90s`; P2 a unit pin in
  `internal/triage` — the release audit fires only once the committed
  save is visible to another connection; P3 one row per released
  claim, one leg per entry point; P4 a failed post-commit audit is
  loud and never undoes the save; P5 a source scan — no `s.auditf`
  call while a Tx is open in its function.
- Docs: one bullet in the developers page's conventions (the SQLite
  write pool is one connection) and the two spec deltas below.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `storage`: one ADDED requirement, "The write pool's one connection
  is never awaited twice" (no pooled statement while the same call
  holds the SQLite write pool's only connection in a transaction).
- `web-ui-defects`: one ADDED requirement, "A narrowing save audits
  its released claims after the commit" (the per-claim rows kept,
  their shape unchanged, written after the commit; a failed row never
  undoes the save and is logged).

## Impact

- Code: `internal/triage/custom_patterns.go` (the narrowing, the
  helper, `CreateCustomPattern`, `UpdateCustomPattern`),
  `internal/triage/overrides.go` (`SavePatternOverride`),
  `internal/triage/plugin_rules.go` (`acceptPluginRuleTx`),
  `internal/triage/defect_merge.go` (`MergeDefects`); one new test
  file in `internal/triage`. The brief named
  `internal/triage/custom_patterns.go` alone: the commits the rows
  must follow live in the four files above (design 2), all one package.
- `internal/server/it_defectview_d0_test.go` is NOT edited: it is the
  witness as it stands.
- Security: the audit trail's integrity is security-adjacent, so the
  code review is OPUS (AGENTS.md hard rule 2). A `security` delta:
  none — `openspec/specs/security/spec.md` carries no requirement on
  when an audit row is written (its audit mentions are the
  security-audit skill, a dependency scanner and the audit log's
  tenancy isolation). On Postgres the move also ends a false record:
  an in-Tx row that committed on a second connection before the save
  did (design 7).
- No migration, no API change, no UI change, no change to the content
  of any audit row.
