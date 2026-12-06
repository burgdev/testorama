# Design: fix-triage-followups

Diagnosed read-only at the branch tip: every mechanism read by symbol,
nothing run, code cited by symbol. One section per item: the mechanism,
the ruling, the pin and its mutant, the tier.

## 1. The lock order of the pattern save family (item 1)

### 1.1 The mechanism

Postgres's write pool has several connections (`internal/db`, the
Postgres branch), and READ COMMITTED gives each UPDATE and DELETE a row
lock. SQLite's one writer cannot interleave two writers, so the cycle
is Postgres-only.

- THE LIVE ATTACH locks the defect, then the pattern. `attachMatchTx`
  runs `attachTx` first: its `INSERT INTO defect_occurrences` takes a
  key-share lock on the defect row (the foreign key), its `UPDATE
  defects SET occurrences …` the row lock; then, when the attach wrote
  and tier 0 routed it, `bumpPatternMatchTx` runs `UPDATE
  custom_patterns SET match_count …`. The supplement's
  `attachCustomLinkTx` only inserts its evidence row (the key share)
  and bumps the pattern. Tier 0 loads the active `authored`,
  `accepted` and `auto_merged` rows (`loadCustomCandidatesTx`); a bump
  follows only a human row's attach or evidence link (`customPassTx`):
  never an `auto_merged` row's, nor a ref'd replace with the flag off.
- THE WRITERS that take the pattern row first:
  - `UpdateCustomPattern`: since fix-pattern-update-order its `UPDATE
    custom_patterns` precedes `setOverrideGateTx`,
    `applyCustomNarrowingTx`, the gate upkeep on the old target and
    `releaseCustomTx(old)`.
  - `upsertDefectCustomTx`, edit branch (`SavePatternOverride` and the
    broaden in `MergeDefects`): the `UPDATE custom_patterns`, then the
    gate and the narrowing on the defect.
  - `acceptPluginRuleTx`: `AcceptPluginRuleShaped`, then
    `rehashPatternBornTx` (an auto_merged standalone's regex edit) or
    the gate and the narrowing on the target.
  - `DeleteCustomPattern`: the `DELETE FROM custom_patterns`, then
    `releaseCustomTx(old)`.
- THE CYCLE: the save holds pattern P and waits for defect D; the live
  attach holds D (its `UPDATE defects`) and waits for P (its bump).
  Postgres's detector aborts one side with 40P01: the save's answer is
  the raw 500.
- LAWFUL BY ORDER TODAY: `CreateCustomPattern` and the verb's create
  branch (a new row is invisible until commit, so no live attach waits
  for it); `RevokePluginRule` (its release runs before the revoke's
  UPDATE); the merge's void and re-point (defects, then patterns).

### 1.2 The ruling: defects before the pattern row

THE LAW: a transaction of the pattern save family SHALL hold the row
lock of every `defects` row it will write that a live attach can lock
before it writes an EXISTING `custom_patterns` row.

- THE LOCK: one helper, `lockDefectRowsTx(ctx, tx, ids…)`, runs one
  portable no-op UPDATE per id, ascending and distinct (`UPDATE defects
  SET updated_at = updated_at WHERE id = ?`): the `LockPluginRuleOptin`
  precedent (`internal/db/queries/plugin_rules.sql`, the booking's
  serialization point). On Postgres it takes exactly the lock
  `attachTx`'s UPDATE needs and, changing no key, does not block a
  concurrent key-share insert; on SQLite it is a no-op under the single
  writer. No `FOR UPDATE` (not portable; hard rule 4). It writes no
  value and emits no event; a missing id locks nothing and the save's
  own probe answers the 404.
- THE SETS, by writer, taken immediately before the pattern-row write:
  - `UpdateCustomPattern`: the old target and the new target (the gate
    upkeep and `releaseCustomTx(old)` write only these);
  - `upsertDefectCustomTx`, edit branch: the defect `d` (the no-op gate
    returns before it);
  - `acceptPluginRuleTx`: the target when ref'd, and the old pair's
    pattern-born defect when an auto_merged standalone is rehashed (the
    row `rehashPatternBornTx` resolves and writes after the
    compare-and-set);
  - `DeleteCustomPattern`: the old target.
- WHY THE SETS ARE ENOUGH: a live attach waits for P only after a
  routing by P, and lands on P's target or its pattern-born defect,
  which the save locked first. The narrowing's re-match may take
  further defects (E) and their patterns (Q) after P; a live attach on
  E takes E then Q, never P or D, so it closes no cycle with the save.
  The mint on a final pair may reuse a defect of that hash; a live
  attach reaches it only through a pattern of the same pair, which the
  active-pair unique index forbids.
- ACCEPT, HONESTLY: its row is inert until its commit (a proposal or an
  auto_merged standalone routes no live attach), so no live attach can
  bump it during the accept. Its lock is the family's uniform law, not
  a reachable deadlock: its leg pins the ORDER.
- RESIDUALS, named, not this change's: two saves whose narrowings
  re-attach into each other's targets; the consumer's multi-result
  batch order; the plugin-rules review's A-R3-3 (every writer of a
  plugin's rows takes the opt-in row first). Each still answers 40P01
  as a raw 500. ROUTED by name: `fix-pg-deadlock-answer` (a 40P01 to
  503 mapping with a retry hint), if the owner wants it.

REJECTED: the row write moved back after the narrowing (reverses
fix-pattern-update-order, confirmed by opus); the live attach bumping
first (a pattern-row lock on the ingest hot path).

### 1.3 The pin (Postgres; the package's testcontainers precedent)

L1, `TestPatternSaveLockOrderOnPostgres`, on
`TestPluginRuleOffWaitsForABookingOnPostgres`'s pattern: it skips
loudly without docker and waits on `pg_locks` waiters. One leg per
writer: Update (a narrowing edit), the verb (an edit), Accept (an
auto_merged standalone with a regex edit), Delete, and the merge
(through the verb's edit branch).

1. The test's transaction L takes the live attach's defect-row lock the
   way `attachTx` takes it (its `UPDATE defects` statement on D, no-op
   form).
2. The verb starts in a goroutine; the test waits until one waiter
   shows in `pg_locks`.
3. ORDER: a third transaction, under `SET LOCAL lock_timeout`, runs a
   no-op UPDATE on P. It SUCCEEDS: the verb has not locked P.
4. L runs the real `bumpPatternMatchTx` on P and commits. NO DEADLOCK:
   L's bump and commit succeed, the verb succeeds, and no error carries
   40P01.

M1: the helper's call removed from one writer. Step 3 reds: the probe
times out on the locked P (55P03). Step 4 reds as well where the row
routes live attaches (Update, the verb, Delete, the merge): 40P01 from
L's bump or from the verb. Each leg reds under its own writer's M1.

The SQLite controls: the existing families stay green, U1 and I1 of
fix-pattern-update-order and P3 and P5 of fix-pattern-save-deadlock
among them.

TIER: sonnet (product code).

## 2. The bounds (item 2)

### 2.1 The mechanism

- Every pattern verb runs its write transaction on the caller's
  context: `SavePatternOverride`, `ClearPatternOverride`,
  `CreateCustomPattern`, `UpdateCustomPattern`, `DeleteCustomPattern`,
  `AcceptPluginRule`, `RevokePluginRule` and `MergeDefects`. Each
  handler hands `r.Context()`; the server sets `ReadHeaderTimeout` only
  (`cmd/testorama-srv`); the UI's fetch carries no timeout.
- `BeginTx` on the write pool waits in `database/sql` for a connection
  with no bound but the context; so does every statement. On SQLite
  that is the one writer; on Postgres a lock wait or the deadlock
  detector's delay.
- `AuditWriter.Record` runs `InsertAudit` on the write pool with the
  caller's context: a starved pool pins the request (the deadlock's
  shape, now without the deadlock).

### 2.2 The ruling: two bounds, each where it belongs

- B1, THE SAVE: each pattern verb's write transaction, from `BeginTx`
  to `Commit`, runs under `patternSaveBudget` (60 s; a package
  variable, so the pin can shorten it). Past it database/sql rolls the
  transaction back (on SQLite the writer is released) and the verb
  answers 503 `pattern-save-timeout` ("the save waited longer than 60
  s for the database and was rolled back; nothing changed; retry"),
  and only when the budget expired while the caller's own context was
  live (a caller's cancel stays today's answer). The audit rows after
  the commit and the reload run on the CALLER's context, so a save
  that commits near the budget still writes its rows. Update's
  adoption rolls back first and hands the CALLER's context to the
  accept, which takes its own budget. Why 60 s: the narrowing walk is
  bounded by the target's own occurrences; the budget caps how long one
  verb may hold or wait for the writer, and so how long every other
  writer of the instance may stall behind it.
- B2, THE AUDIT (the deadlock spec's deferred wording, now in its
  zone): `Record` runs `InsertAudit` under
  `context.WithTimeout(ctx, auditWriteBudget)`, `auditWriteBudget`
  30 s (SQLite's own `busy_timeout`): a write the pool would have
  served is not cut; a starved pool is given up on. The context's
  values stay. The failure law is unchanged: the row is logged
  `audit: write failed` with the action named and the action is
  counted.

REJECTED: a server-wide `WriteTimeout` (it would cut SSE and the
upload streams); `context.WithoutCancel` in `Record` (a different
question).

### 2.3 The pins

- T1, `TestPatternVerbBudget` (triage, SQLite): one leg per verb. The
  test holds the write pool's one connection with its own transaction,
  sets the budget to 200 ms and runs the verb in a goroutine under a
  10 s watchdog (fifty times the bound; its comment names the quiet
  time and what it proves, test-strategy's margin law). GREEN: the
  answer arrives within the watchdog, is an `APIError` 503
  `pattern-save-timeout`, and after the test's rollback the pattern
  row and the defect are unchanged. A control leg cancels the CALLER's
  context: the answer is not the 503. M2a: the budget not applied in
  one verb: its leg hangs and the watchdog reds.
- T2, `TestAuditRecordBounded` (auth, SQLite): the pool held, the
  budget 200 ms, `Record(context.Background(), …)` under the same
  watchdog. GREEN: it returns, and the captured log carries `audit:
  write failed` with the action. M2b: the bound removed: the watchdog
  reds.

TIER: opus (B2 decides when an audit row is given up).

## 3. The space-icon route's probe class (item 3)

### 3.1 The mechanism

`handleSpaceIconGet` answers one 404 `not-found` "no such icon" for an
unknown id, an iconless space, a refusal by `spaceIconServedFor`
(another org's space; a key scoped outside the space) and a missing
blob. The code is byte-identical by construction; the debt is in the
tests: the sweep's exemption (`path != "/api/v1/spaces/{id}/icon"`,
the ruling) and the pipeline test's status-only 404s.

### 3.2 The ruling and the pin

- S1, a case in the sweep's switch for the route. Seeds, through the
  admin verbs: an iconed space whose only member is the victim project;
  an iconed space with the caller's project as a member; an iconless
  space. A foreign-org session joins the cast (a user created through
  the API and moved to a second org by direct SQL, the tenancy
  battery's pattern in `bootBattEnv`).
  - For the scoped key: the victim-member space answers as the ghost
    does.
  - For the foreign-org session: every org space answers as the ghost
    does.
  - For every member: the iconless space answers as the ghost does.
  - Anonymous: the same answer on every leg.
  - Equal status and equal bytes, `normIds` as the other classes; no
    icon bytes on a refused leg.
  - CONTROLS: the scoped key reads the member space 200; a member
    reads it 200 with the stored bytes.
- `TestSpaceIconPipeline`: its unknown-space, cleared-icon and
  scoped-outside answers are compared byte for byte (the discarded
  body goes).
- The exemption and its comment are deleted; the completeness
  assertion covers the route.

M3 (product code, the lane's clone, reverted): the visibility refusal
answered 403, or the miss answering a body that names the space. S1
reds; under the second form the pipeline's byte-identity reds too.
CONTROL RUN: S1 removed and the exemption deleted, the sweep reds "has
no probe class".

TIER: opus (the security sweep; a leak it finds BLOCKS for the owner,
never a relaxed sweep).

## 4. P5's second-Tx rule (item 4)

### 4.1 The mechanism

`TestNoAuditInsideAnOpenTx` records ONE `openFrom` per function: the
start for a received `*sql.Tx`, else the FIRST `BeginTx`. An audit is
"after" whenever any Commit lies between that open and the audit. In
`Begin; Commit; Begin; auditf` the first Commit clears an audit that
sits inside the second Tx.

### 4.2 The ruling and the pin

- THE RULE BY ORDER, one function at a time. For each audit call
  (`auditf`, `auditReleasedClaims`) its Tx is the LAST open before it:
  the latest `BeginTx` or `Begin` before the audit, else the function's
  start when a `*sql.Tx` is received. The audit is legal when nothing
  opened before it, or when a Commit or a plain Rollback lies between
  that open and the audit. A DEFERRED Rollback never closes a Tx (it
  runs at exit; counting it would clear every function).
- THE SHAPE: the per-function judgment moves into one function the
  package scan and a fixture share.
- P5f, a fixture table of parsed source strings: (a) Begin, Commit,
  Begin, audit, Commit is REPORTED; (b) Begin, Commit, audit is clean;
  (c) a received Tx with an audit is REPORTED; (d) Begin, audit is
  REPORTED; (e) Begin, a deferred Rollback, audit is REPORTED; (f)
  Begin, a plain Rollback, audit is clean.
- M4: the first-Begin rule restored. (a) goes RED; (b) to (f) keep
  their answers. The package scan stays green on the tree (a red is a
  finding, never a relaxed scan).

The breaker's call-graph scan (fix-breaker-reset-deadlock's P3) is
untouched.

TIER: sonnet (the fixture makes the scan pinned behaviour).

## 5. The Postgres 409/500 path (item 5)

### 5.1 The mechanism

- `triage.isUniqueViolation` (`verify.go`) matches `UNIQUE
  constraint`, SQLite's text. pgx says `duplicate key value violates
  unique constraint … (SQLSTATE 23505)`. So on Postgres Create's INSERT
  and Update's UPDATE never recognise the violation of
  `uq_custom_patterns_pair` and answer the raw 500.
- Were it recognised, the re-probe `dupActivePatternTx` runs on the
  SAME transaction, which Postgres has aborted: it errors, and the raw
  500 comes back anyway.
- `upsertDefectCustomTx` (UPDATE and INSERT) and `acceptPluginRuleTx`
  (`AcceptPluginRuleShaped`) map nothing. On SQLite the single writer
  makes their in-Tx probe authoritative; on Postgres the probe is READ
  COMMITTED and advisory, so a concurrent winner raises the violation:
  a 500.
- `MergeDefects` swallows a 409 from the broaden as `pattern-conflict`
  and goes on; on Postgres that would be inside an aborted
  transaction.
- `verify.go`'s raced verify mint swallows nothing on Postgres for the
  same reason; it runs on the pool, outside any transaction, so the
  predicate fix alone makes it lawful.

### 5.2 The ruling: recognise, contain, re-probe

- R1: `isUniqueViolation` matches both engines: SQLite's `UNIQUE
  constraint`, Postgres's `duplicate key value`, and `23505` (the
  `internal/ingest` helper's set; the jsdetector helper in this
  package already matches both).
- R2: every pattern-row write runs under a SAVEPOINT through one
  helper: `SAVEPOINT pattern_row`, the statement, then `RELEASE`; on a
  unique violation `ROLLBACK TO`, then the re-probe
  `dupActivePatternTx` on the usable transaction, naming the holder
  (Create and Update run it today; the verb and Accept gain it; none
  found: the same 409 without a name). The writes: Create's INSERT,
  Update's UPDATE, `upsertDefectCustomTx`'s UPDATE and INSERT, Accept's
  `AcceptPluginRuleShaped`. SAVEPOINT is portable to both engines
  (hard rule 4); on SQLite it changes nothing (a failed statement
  already rolls back alone).
- THE MERGE: after the rollback to the savepoint the broaden has
  written nothing, so its skip is honest on both engines: the same
  `pattern-conflict` reason, the merge holding.
- THE ANSWER'S NAME: the brief's "the 409 mapped without a re-probe
  inside an aborted transaction": the transaction is never left
  aborted.

REJECTED: a re-probe on the read pool after a full rollback (it ends
the transaction, so the merge's skip would become a failed merge).

### 5.3 The pins

- D0 (SQLite, every run): `isUniqueViolation` answers true for
  SQLite's text, for pgx's text, for `23505` alone, and false for a
  plain error. M5a (R1 reverted) reds it in milliseconds, no docker.
- D1, `TestPatternRowUniqueViolationIs409OnPostgres` (the
  testcontainers precedent): the test's T0 holds the winning pair X
  uncommitted; the verb under test passes its probe (READ COMMITTED
  does not see T0) and blocks on the unique index; the test sees the
  waiter and commits T0. GREEN per leg: Create, Update, the verb and
  Accept answer the 409 naming T0's row; Merge succeeds with reason
  `pattern-conflict` and its source voided. M5a: every leg answers
  500. M5b: R2's savepoint removed: four legs answer 500 ("current
  transaction is aborted"), the merge leg fails.
- The SQLite controls: `TestCustomPatternDedup409` and
  `TestFixReactivationDedupIs409` stay green.

TIER: sonnet (product code; no audit row moves).

## 6. The detector breaker's probe class (item 6): RULED, no code

Does the breaker need a sweep probe class, as the icon route does?

- The breaker (`internal/triage/breaker.go`) keys its circuits by (org,
  producer) and HAS NO ROUTE OF ITS OWN.
- Its manual reset is the settings row
  `triage.detector.breaker:<org>:<producer>`, written through `PUT
  /api/v1/settings`, whose first act is `instancePlaneGate` (an
  org-stamped caller never reaches it); the route carries no path
  parameter.
- Its plugin close rides `POST /api/v1/plugins/{id}/enable`:
  `instancePlaneGate` first, then `EnablePlugin`. The sweep exempts
  the `/api/v1/plugins` prefix. THAT IS THE PRECEDENT: an
  instance-plane surface has no foreign org to probe.
- Its one project-plane answer is the preview's 409
  `detector_breaker_open` (`Preview` in `jsdetector_service.go`),
  keyed by the caller's own org, after `jsWriteGate`; its route
  already rides the sweep's project class.

RULING: the precedent applies; no probe class is owed. The ledger
line closes on this design; the spec review confirms the ruling.

## 7. Zones (one lane; or two in parallel: A = Z1 to Z3, B = Z4 and Z5)

- Z1, the triage product: `custom_patterns.go`, `overrides.go`,
  `plugin_rules.go`, `defect_merge.go`, `verify.go`, a new
  `pattern_save_tx.go` (the lock helper, the savepoint helper, the
  budget and its 503).
- Z2, the triage pins: new files for L1, T1, D0 and D1;
  `custom_patterns_audit_test.go`.
- Z3, auth: `internal/auth/audit.go` and its T2 file.
- Z4, server: `it_security_sweep_internal_test.go`,
  `it_space_icons_test.go`, `openapi.go` and `api/openapi-v1.json`
  (`dev openapi`).
- Z5, docs: `docs-site/docs/guides/defects.md` (the 503 and the 409 on
  both engines), `docs-site/docs/developers/index.md` (the audit
  writer's bound, beside the write-pool bullet).
- UNTOUCHED: `internal/db/**` (no migration, no query file), `web/**`,
  the breaker files, the handlers in `routes_*.go` (the 503 is a typed
  `APIError` that `asAPIErr` passes through).

## 8. Risks and open questions

- [The no-op UPDATE lands on a defect the save then leaves unchanged]
  It writes no value; on Postgres one dead tuple per save.
- [60 s refuses a legitimately slow save] An honest 503 that rolled
  back; a narrowing walk of a minute is a finding in itself.
- [The Postgres pins need docker] They skip loudly without it, as the
  package's twins do; the lane and the reviewer run them where it is.
- [A callee audits inside its caller's Tx] Out of any lexical scan's
  reach; the breaker's call-graph scan covers its own route, the code
  review reads the rest.
- Open for the reviewer: B2's scope (the deferred wording's literal
  item; separable); the budget's value; Accept's lock kept for
  uniformity. Item 6 is ruled (section 6): nothing to implement.
