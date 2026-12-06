# Fix the triage follow-ups: one lock order, an honest 409, bounded saves, the icon route's probe, P5 by order

## Why

THE OWNER'S WORDS (2026-12-06, verbatim): "Do all thd follow-ups."

THE MASTER'S PLAN (the ledger, `openspec/FOLLOWUPS.md`, "THE OWNER
REOPENS THE BOARD", item B1): `fix-triage-followups`, the Go side's
routed items. Each was routed by a record of the two days' reviews and
is diagnosed again for this change by reading the code (design 1 to 6):

1. THE LOCK ORDER (`_work/briefs/code-review-pattern-update-order.round1.md`,
   N1). On Postgres the pattern save family writes its pattern row
   BEFORE the defect rows of its narrowing, while a live attach locks the
   defect row first (`attachTx`) and the pattern row last
   (`bumpPatternMatchTx`). An ingest of a shape being split off, running
   with the narrowing save, closes a lock cycle; Postgres aborts one of
   the two (40P01) and the save answers a raw 500.
2. THE BOUNDED CONTEXT (`_work/briefs/disposition-server-t1-reds-2026-12-05.md`,
   A3 and A5 item 4; fix-pattern-save-deadlock's design 10, "deferred
   with that wording, not dropped"). The pattern verbs' request context
   carries no deadline (`handleDefectPatternPut` hands `r.Context()` to
   `SavePatternOverride`; the server sets `ReadHeaderTimeout` only; the
   UI's fetch carries no timeout). A wait on the write pool, or an audit
   write behind a starved one, pins the request until the client gives
   up, and every other writer of the instance waits the same stretch.
3. THE SPACE-ICON ROUTE's PROBE CLASS (the master's ruling of
   2026-12-05, in `internal/server/it_security_sweep_internal_test.go`).
   `GET /api/v1/spaces/{id}/icon` is exempt from the sweep's
   completeness check; `TestSpaceIconPipeline` pins its 404s by status
   only. The probe class is owed; the exemption goes when it lands.
4. P5's SECOND-TX RULE (`_work/briefs/code-review-pattern-save-deadlock.round1.md`).
   `TestNoAuditInsideAnOpenTx` treats a function's Tx as open from its
   FIRST `BeginTx`, so an audit inside a SECOND Tx, opened after the
   first one's Commit, passes the scan.
5. THE POSTGRES 409/500 PATH (`_work/briefs/spec-review-pattern-update-order.round1.md`,
   item 3). The cause is two defects: `triage.isUniqueViolation`
   matches only SQLite's text, so on Postgres a unique violation on the
   pattern row is never recognised and answers a raw 500; and where it
   is recognised, the re-probe runs inside the transaction Postgres has
   just aborted. Create and Update carry both; the per-defect verb and
   Accept map nothing; the merge's broaden swallows a 409 and would
   carry on inside an aborted transaction.
6. THE DETECTOR BREAKER's PROBE CLASS: RULED, no code (design 6). The
   breaker has no route of its own; its reset rides the instance-plane
   settings route and its plugin close the instance-plane plugin route,
   both exempt by the sweep's own law. The host precedent applies.

## What Changes

- ONE LOCK ORDER for the pattern save family on every engine: a verb
  that writes an EXISTING pattern row first takes the row lock of every
  `defects` row it will write (a portable no-op UPDATE, ascending id),
  then the pattern row. This is the live attach's own order.
- ONE HONEST 409 for a pattern-row unique violation on both engines:
  the triage helper recognises Postgres's violation; each pattern-row
  write runs under a SAVEPOINT, so a violation undoes that statement
  alone, the transaction stays usable, and the existing re-probe names
  the holder. The merge's broaden then skips honestly on both engines.
- TWO BOUNDS: the pattern verbs' write transaction runs under a 60 s
  budget and answers 503 `pattern-save-timeout` past it (nothing
  changed; the audit rows after the commit ride the caller's context);
  `AuditWriter.Record` bounds its own write at 30 s, so a starved pool
  can never pin a request (a cut row is logged loudly, as every failed
  audit write).
- THE SWEEP's PROBE CLASS for `GET /api/v1/spaces/{id}/icon`: a
  foreign-org space, a space outside the key's scope and an iconless
  space answer a ghost id byte-identically for every principal, with
  member 200 controls. `TestSpaceIconPipeline`'s 404s are compared
  byte for byte. The exemption is deleted.
- P5 BY ORDER: each audit call is judged against the LAST Tx opened
  before it in its function; a fixture table pins the rule, the
  second-Tx case included.
- Item 6 closes on its ruling (design 6). No code.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `storage`: one ADDED requirement, "A pattern save locks its defect
  rows before its pattern row".
- `web-ui-defects`: two ADDED requirements, "A pattern row's unique
  violation answers the dedup 409 on every engine" and "A pattern
  verb's write transaction is bounded".
- `server-ops`: one ADDED requirement, "An audit write is bounded".

## Impact

- Code: `internal/triage` (`custom_patterns.go`, `overrides.go`,
  `plugin_rules.go`, `defect_merge.go`, `verify.go`, one new helper
  file); `internal/auth/audit.go`; `internal/server/openapi.go` (the
  family's descriptions name the 503; the golden regenerated). Tests:
  new triage pin files (two Postgres twins on the package's
  testcontainers precedent, which skip loudly without docker),
  `custom_patterns_audit_test.go`, one auth pin,
  `internal/server/it_security_sweep_internal_test.go` and
  `it_space_icons_test.go`. Docs: `docs-site/docs/guides/defects.md`
  and the developers page's conventions.
- No migration and no web change. One API addition: the 503
  `pattern-save-timeout` on the pattern verbs' routes.
- `verify.go`'s raced verify mint uses the same helper, so the helper
  fix makes it lawful on Postgres too (design 5).
- Security: NO `security` delta. The requirement "Foreign-project
  isolation is swept, not per-route" already demands what item 3
  brings, and its scenario calls an exemption "an exact known finding
  that must be dropped when its fix lands"; the requirement's text is
  unchanged and the handler's answer is already one 404. Items 1, 2, 4,
  5 and 6 change no security requirement; item 2's audit bound keeps
  the writer's best-effort law and is reviewed at the opus tier.
