# Design: the pattern save's self-deadlock

Read on `d16f98b6`; every code claim below was re-read by symbol there.

## 1. Context

- THE POOL. `db.Open` (SQLite): the write pool is
  `write.SetMaxOpenConns(1)` — "the single serialized writer" — and its
  DSN carries `_txlock=immediate`, so a Write Tx holds the database's
  RESERVED lock from BEGIN. The read pool is its own `*sql.DB` (8
  connections). `openPostgres`: 8 and 8 (section 7).
- THE WRITER. `NewWithOptions` binds the audit writer to the write pool
  (`auth.NewAuditWriter(dbqueries.NewRebind(d.Write, d.Rebind))`);
  `initTriage` hands `triage.Service.Audit` (a func field, nil = no-op)
  a closure over `AuditWriter.Record`, whose only write is
  `InsertAudit`: one autocommit `ExecContext` on the POOL, never on a
  Tx. `Record` is best-effort by law ("an audit failure must not fail
  the audited operation — it logs loudly instead"): it returns nothing,
  logs a failed write as `ERROR audit: write failed action=… err=…`,
  and increments `testorama_audit_actions_total{action}` BEFORE the
  write (the action is counted, landed or not).
- THE NARROWING. `applyCustomNarrowingTx` walks the target's own
  occurrences the new pair no longer claims; for each split-off shape
  it DELETEs the shape's registry claim on the target and, when a row
  was touched, audits at once — INSIDE the Tx. `95bde82b` (2026-11-24)
  wrote that call. Every occurrence carries claims (a member gain
  writes one per shape, `claimResultTypesTx`), so any split of one
  occurrence reaches it.
- THE WAIT. `database/sql.(*DB).conn`: no free connection and
  `numOpen >= maxOpen` → the request waits for a release or for
  `ctx.Done()`. The holder is the caller itself.
- THE PACKAGE, SCANNED. Of the 37 `s.auditf` calls in
  `internal/triage`'s non-test sources exactly ONE executes while a Tx
  is open in its own function: this one. The other 36 follow their
  commit (`acceptPluginRuleTx` included: it commits the Tx it
  receives, then audits). That count is lexical, one function at a time.
  Transitively, the breaker's manual-reset close (`breakerBlocks` →
  `breakerClose` → `breakerAudit`) audits under the consumer's and the
  park sweep's open Tx through `classifyAsyncSelection`: the same
  deadlock, latent, outside this change's zone, carried as its own
  change.

## 2. The call sites, by symbol

Five entry points open the Write Tx and reach the narrowing; every one
of them changes.

| the entry point (its verb) | reaches the narrowing through | commits, then audits |
| --- | --- | --- |
| `SavePatternOverride` (the deprecated `PUT …/defects/{id}/pattern`) | `upsertDefectCustomTx`, both of its branches | `defect.pattern_override` |
| `CreateCustomPattern` (`POST …/custom-patterns`) | directly (replace, with a target) | `pattern.create` |
| `UpdateCustomPattern` (`PATCH …/custom-patterns/{id}`, the pattern editor's save) | directly (regex changed, replace, active, with a target) | `pattern.update` |
| `AcceptPluginRule` → `acceptPluginRuleTx` (the plugin-rule accept) | directly, inside `acceptPluginRuleTx` (replace, active, with a target) | `pattern.accept` |
| `MergeDefects` (the merge's broaden) | `upsertDefectCustomTx` | `defect.merge` |

`applyCustomNarrowingTx` thus has five direct call lines
(`upsertDefectCustomTx`'s two, `CreateCustomPattern`'s,
`UpdateCustomPattern`'s, `acceptPluginRuleTx`'s); the sixth the brief
and the disposition count is `MergeDefects`' call of
`upsertDefectCustomTx`, which reaches the narrowing through those two.

## 3. THE RULING (the master's, 2026-12-05, verbatim)

"KEEP the per-claim audit rows, their shape unchanged; only their
TIMING moves: the released claims are collected inside the Tx and their
`defect.fingerprint_claim.release` rows are emitted AFTER the commit,
where every sibling audit already stands (`custom_patterns.go:443`,
`:1035`, `overrides.go:89`, `fingerprint_aliases.go:402`); if the
post-commit audit fails, the save stands (committed) and the audit's
failure is logged and counted as every sibling's (never a rollback of
a committed save; never a lost row silently: say which and pin it)."

## 4. The mechanism

1. COLLECT INSIDE. `customEditApplied` gains the released claims: one
   entry per DELETE that touched a row, in the release loop's order,
   after its per-shape dedup; an entry is the shape's `fpType` and
   fingerprint. `applyCustomNarrowingTx` appends instead of auditing
   and keeps `out.released` exactly as today; no I/O leaves the Tx.
   The list is bounded by the walk itself (the target's own
   occurrences, never a project scan).
2. EMIT OUTSIDE. One helper beside the narrowing,
   `auditReleasedClaims(ctx, actor, defectID, claims)`, writes the rows
   through `s.auditf` with the shape unchanged: action
   `defect.fingerprint_claim.release`, target `defect:<id>`, before
   `{fingerprint, fpType}`, after
   `{reason: "custom pattern narrowing split the shape off"}`, the same
   actor. Each entry point calls it immediately after its `tx.Commit()`
   returned nil and BEFORE its summary row (the relative order the
   stream had: the releases, then the save), on the caller's `ctx` as
   every sibling. `MergeDefects` keeps the broaden's `customEditApplied`
   for it (today it reads only `absorbed`).
3. WHAT DOES NOT MOVE. The gate's own claims (`setOverrideGateTx` →
   `releaseSuggestClaimsTx`) were never audited per claim and stay
   un-audited; they count in `released` only where
   `upsertDefectCustomTx` adds them (`SavePatternOverride`'s
   `claimsReleased`, the merge's broaden); `CreateCustomPattern`,
   `UpdateCustomPattern` and `acceptPluginRuleTx` discard the gate's
   count, so their `released` equals the release rows. The no-op gate,
   the breadth checks, the 409s and the triage-log row are untouched. A
   context canceled before the commit fails the commit (no save, no
   rows).

## 5. The failure law — which rows are lost, and how it is seen

- The hook returns nothing (`Service.Audit`'s signature is unchanged)
  and the commit has returned before the first row is attempted: no
  audit outcome can alter the save's result.
- A row that fails is logged by `AuditWriter.Record` (`audit: write
  failed`, the action named) and the action counter has counted it, as
  every sibling's; there is no failure metric today and this change
  adds none (the ruling: as every sibling's). No retry exists here or
  in any sibling.
- THE ROWS LOST are exactly that save's audit rows whose INSERT failed:
  its per-claim release rows and, if the fault persists to the next
  statement, its summary row. THE SAVE STANDS: the pattern row, the
  detached occurrences, the deleted claims, the triage-log row and the
  outbox event are all in the committed Tx. A lost release row loses
  the claim's IDENTITY (the summary carries only the count); the log
  line names the action, so the loss is loud, never silent.

## 6. The pins and their mutants

| pin | where | what it pins | the mutant that reds it |
| --- | --- | --- | --- |
| P1 | `internal/server`, `TestDefectD0AbsorbAttach`, the file UNCHANGED | the production path, the real writer, the one-connection pool: the second PUT narrows S and the save completes | M1, the audit call put back inside the Tx: RED by the alarm |
| P2 | `internal/triage` | when the hook fires for `defect.fingerprint_claim.release`, a reader on the READ pool already sees the committed save: the claim row gone, the pattern carrying the new pair | M1: the hook fires inside the Tx and the reader sees the old state — RED in milliseconds, no hang (the hook is a fake) |
| P3 | `internal/triage`, one leg per entry point (five) | one row per claim the narrowing deleted, in order, with the shape of 4.2, before exactly one summary row whose `released` is at least the number of rows; every leg's fixture releases at least one claim (a leg with zero rows proves nothing and M2 survives it); if no fixture can make the merge's broaden release one, the design says so and names what pins that emission instead | M2, one entry point's emission removed: its leg reds. M3, a row's shape changed |
| P4 | `internal/triage` | the real `AuditWriter` on a closed pool as the hook: the save still answers success with its rows committed; the log carries `audit: write failed` with the action named; for the implementer: `NewAuditWriter` captures `slog.Default()` when built, so P4 must call `slog.SetDefault` before constructing the writer, and cannot run in parallel | M4, `Record`'s log line removed |
| P5 | `internal/triage` | a source scan of the package's non-test files: an `s.auditf` call is legal only after the Commit of the Tx in scope in its own function (received, or begun there) (lexical, per function; a callee's audit is out of its reach — the breaker path above) | M1 again: RED in about a second, before any database opens |

- P1 RUNS FOCUSED WITH A SHORT ALARM: `just dev test
  'TestDefectD0AbsorbAttach' './internal/server -timeout=90s'` (the
  flag rides the package argument, which `testf` word-splits, and wins
  over the recipe's 20 m). Green is 8.1 s; 90 s is ten times that, so a
  load spike is not read as the mutant, and the mutant reds in a minute
  and a half, not twenty minutes; its dump names the stack (the handler
  in `(*DB).conn` under `InsertAudit` under `Record` under `auditf`
  under `applyCustomNarrowingTx`). The other four d0 tests ride one
  focused run as the family oracle, under the recipe's default timeout
  (the 90 s alarm is the witness's alone, sized from its 8.1 s), their
  time recorded.
- P2 is the brief's unit pin, with a FAKE hook: under M1 the test
  completes and the visibility assertion decides. P3's number is the
  narrowing's own rows (4.3), not `released`. P4 is the ruling's
  "never a lost row silently: say which and pin it": the REAL
  `Record` (`internal/auth` imports nothing from `internal/triage`),
  its log captured through `slog.SetDefault`. P5 is the disposition's
  optional hardening made precise: a name-based lint ("no `s.auditf`
  in a `…Tx` function") misfires on `acceptPluginRuleTx`; the scan by
  order finds exactly one site today and none after the fix. The review
  may cut P5. The implementer runs every mutant once, reverted; the
  reviewers re-run the risky ones (A9).

## 7. Postgres: latent, fixed by the same move

`openPostgres` gives the write pool 8 connections, so one save does
not deadlock there — two defects stay latent. (a) ORDER: the in-Tx
audit INSERT commits on a second connection BEFORE the save commits,
so a save that rolls back leaves a committed `release` row for a
release that never happened — a false record in the trail. (b) THE
POOL: eight concurrent narrowing saves hold all eight connections,
each waiting for a ninth; the pool deadlocks until the clients go.
Both end with the move (the rows follow the commit, on the freed
connection). Not pinned on Postgres here: the mechanism is
dialect-independent and the SQLite witness is the pin.

## 8. Rejected, with the reading

- THE READ POOL for the audit: measured — 66 s for the witness's two
  claims, two `SQLITE_BUSY` failures 30 s apart, two rows lost (the
  RESERVED lock is held from BEGIN).
- THE AUDIT THROUGH THE TX: atomic, but it turns the best-effort
  writer into a failing one (an audit fault would roll the save back)
  (the package already has a Tx-bound writer, `auditPluginRuleTx`, so
  this is a choice of law, not of plumbing: the ruling keeps `Record`'s
  best-effort law, its org stamp and its metric).
- A WIDER WRITE POOL: abandons the single-serialized-writer contract
  and only makes the deadlock rarer (Postgres shows how rare). A
  REQUEST TIMEOUT: turns the hang into a lost save — every narrowing
  save still fails.
- FOLDING THE ROWS INTO THE SUMMARY: the ruling keeps them. AN ASYNC
  EMITTER (a goroutine waiting for the Tx): rows lost at shutdown, no
  ordering, and not "where every sibling stands".

## 9. The zones (one owner: the one lane)

- Z1, product code, the one package: `internal/triage/
  custom_patterns.go`, `overrides.go`, `plugin_rules.go`,
  `defect_merge.go`. The brief named the first alone; the commits the
  rows follow are in the other three (section 2).
- Z2, the pins: `internal/triage/custom_patterns_audit_test.go` (new;
  P2 to P5). Z3, the docs: `docs-site/docs/developers/index.md`, one
  bullet.
- UNTOUCHED: `internal/server/**` (the witness's file included),
  `internal/auth/**`, `internal/db/**`, `cmd/**`, `web/**`, the
  migrations, the sibling change `fix-server-battery-bound`.

## 10. Risks, open questions, migration

- [A crash between the commit and the emission loses the rows, the
  save standing] → the ruling's accepted law, as every sibling's; the
  window is the caller's next statements; a failed write is logged.
- [Postgres unpinned] → stated (7); a Postgres IT is a follow-up if the
  owner wants one, not today. [The collected list grows with the split]
  → bounded by the walk; the old code audited the same number of rows.
- Open: none blocking. The disposition's other optional hardening (a
  bounded context inside `AuditWriter.Record`) is `internal/auth`'s
  zone, NOT in this change: deferred with that wording, not dropped.
  Migration: none; a revert restores the deadlock, no data moves.
