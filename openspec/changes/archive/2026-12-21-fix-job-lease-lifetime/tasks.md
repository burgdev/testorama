# Tasks: fix-job-lease-lifetime

THE LAWS: a private clone on a lane branch from `main` (this spec was
written at `23ba454c`); the shared worktree READ-ONLY (reads take
`git --no-optional-locks`); logs under `~/.tmp-ci/job-lease-logs/`;
`TMPDIR=~/.tmp-ci`; go-1.27 first on `PATH`; every test through the
devtool (`./devtool test '<Focus>' '<pkg>'` focused — the recipe takes
the compile slot and `-race`; a repeat count travels in the package
argument), `dev build`, `dev check`; `dev lint` ONCE at the very end;
never two compile-heavy gates at once in the lane; never an install
through the symlinked `web/node_modules`; never commit. A4: the deltas
and design §7 state what each pin proves and which mutants red; the
mechanics are the implementer's. The brief's asks are in the proposal's
table, verbatim; the design is `design.md` (ten sections); the deltas
are under `specs/` (`server-ops` ADDED, two requirements;
`test-strategy` MODIFIED, carried whole — `20-carry-check-test-strategy.log`
is the proof). THE ORDER (design §9): ruling 1, ruling 2, ruling 3, the
gates.

## 0. The spec passes (this document's own gates)

- [x] 0.1 The spec written: `proposal.md`, `design.md` (400 lines or
  fewer), `tasks.md`, the two deltas; both facts reproduced on main's
  bytes and each cure's shape probed by byte-restored edits
  (`00-sha256-before.txt`, `sha256sum -c` OK after every edit);
  `openspec validate fix-job-lease-lifetime --strict` valid; the
  vocabulary gate over the written files; `./devtool typos`.
  EVIDENCE: `~/.tmp-ci/job-lease-logs/{01,02,04,05,06,07,08,09,10,11}-*.log`,
  `20-carry-check-test-strategy.log`, `30-openspec-validate.log`,
  `31-gate-vocab-explicit.log`, `31-gate-vocab-script.log`,
  `32-gate-typos.log`, `33-design-lines.txt`.
- [x] 0.2 Round 1's fix pass (the author, A7; the record
  `_work/briefs/spec-review-fix-job-lease-lifetime.round1-prereview-glm54.md`,
  FIX-FIRST; the master's rulings per item): D1 — the delta MODIFIES
  "Server.Close settles the planes it owns" (carried whole, the
  parenthetical replaced: the assembler's one declared span), the ADDED
  sentence replaced, "attempted on every stop path" here and in the
  design, the queued handbook clause re-worded to that truth; D2 — the
  bound RULED from the pool's own busy timeout (`db.SQLiteBusyTimeout` +
  5 s), binding every release, its miss logged (one Warn), pin P6,
  mutant M6, probed (`fixround/12-`); D3 — the release run-scoped
  (`ReleaseJob` compares the stamp the run last wrote; the claim and each
  renewal return it), pin P5, mutant M5, proven by byte-restored edit
  (`fixround/10-`, `11-`); F1 — applied exactly (`grep -n "not runnable
  on this box" design.md`: 1 → 0), then amended under Q2; Q1 — the
  design's parenthetical names the claim's own comparison; Q2 — the
  Postgres leg owed, both dialects in the acceptance, probed
  (`fixround/15-`); Q3 — the lost-lease WARN's error folded (task 2.1b);
  N1 — the read side warmed in P1's setup (task 1.4).
  EVIDENCE: `~/.tmp-ci/job-lease-logs/fixround/{00,10,11,12,13,15,20,21}-*`,
  `fixround/build-deltas.py`, `30-openspec-validate.log`,
  `31-gate-vocab-explicit.log`, `32-gate-typos.log`, `33-design-lines.txt`.

## 1. Ruling 1 — the lease measured from its write (design §3)

- [x] 1.1 `(*db.DB).ClaimJob` and `(*db.DB).HeartbeatJob` take
  `now func() time.Time`; each opens `d.Write.BeginTx(ctx, nil)`, defers
  the rollback, reads `now()` INSIDE the transaction, runs its unchanged
  statement through the transaction and commits (the commit's error
  wrapped), and RETURNS the stamp it wrote (D3: the claim as
  `(leaseUntil, claimed, err)`, zero when not claimed; the renewal as
  `(leaseUntil, ok, err)`, zero when not ok — the exact shape the
  implementer's). The statements, their binds and `JobStealMargin` keep
  their bytes. The doc comments state the order and why (a lease born
  expired under a write slower than its TTL).
  EVIDENCE: `~/.tmp-ci/job-lease-logs/impl/apply-ruling1.py` (the edit,
  by script); `21-green-P1-under-ruling1.log` (P1-a +1.195 s, P1-b
  +1.198 s, P1-c +1.198 s of a 1.2 s TTL after a 3 s wait); the red on
  today's behaviour first — `10-red-on-today-tree-shape-only.log` (the
  signature shape alone, no cure: −1.814 s, −1.840 s, −1.814 s).
- [x] 1.2 `(*Registry).RunOnce` passes `r.now` to both writers.
  EVIDENCE: `impl/apply-shape.py` (the call sites), `apply-ruling2.py`
  (the kept stamp); `31-green-all-pins-under-both-rulings.log`.
- [x] 1.3 The twenty-one call sites take a closure over the timestamp they
  gave and the three-return shape (`internal/ops/jobs_test.go` ×12
  claim/renewal in five tests and ×2 release, `internal/ops/gc_postgres_test.go`
  ×4 and ×1, `internal/db/db_test.go` ×2); no assertion moves.
  EVIDENCE: `impl/apply-shape.py`; the count as the tree has it: 12 + 1
  release in `jobs_test.go` (one release call, not two), 4 + 1 in
  `gc_postgres_test.go`, 2 in `db_test.go` — twenty in all; the family
  green under the full shape `31-`, the Postgres parity `60-`.
- [x] 1.4 The pins P1-a, P1-b, P1-c as tests in `internal/ops`
  (design §7: the held connections — SQLite's one, Postgres's eight
  (`startPG`) — the held lock with the claimant's connection warmed first
  (SQLite's leg), the held connections around a renewal on both
  dialects; the real clock; `lease_until` after the return ≥ the clock +
  TTL/2; the READ side warmed in the setup (N1)).
  EVIDENCE: `TestClaimJobWaitsForPoolWritesLiveLease`,
  `TestClaimJobWaitsForLockWritesLiveLease`,
  `TestHeartbeatJobWaitsForPoolWritesLiveLease` (`internal/ops/jobs_test.go`);
  the Postgres legs `TestPostgresClaimJobWaitsForPoolWritesLiveLease`,
  `TestPostgresHeartbeatJobWaitsForPoolWritesLiveLease`
  (`internal/ops/gc_postgres_test.go`, eight connections each); red on
  today `10-`, green `21-` and `60-` (Postgres: +1.19 s of 1.2 s after a
  3 s wait); the wait for the pool anchored on the pool's own WaitCount,
  the lock leg's on the claimant's InUse — a fact, never a delay.
- [x] 1.5 The mutants, each a byte-restored edit, each red at its leg:
  M1-a (the clock above `BeginTx` in the claim: both claim legs),
  M1-b (`Conn`/`Close` in place of the transaction: the lock leg ALONE),
  M1-c (the clock above `BeginTx` in the renewal: the renewal leg).
  EVIDENCE: `impl/22-mutant-M1a.log` (P1-a −1.814 s, P1-b −1.841 s,
  P1-c green), `22-mutant-M1b.log` (P1-a green, P1-b −1.842 s, P1-c
  green), `22-mutant-M1c.log` (P1-a/b green, P1-c −1.815 s);
  `mutants-m1.py`; `sha256sum -c` OK ×3 (`20-sha256-ruling1-tree.txt`).

## 2. Ruling 2 — the release outlives the cancellation (design §5)

- [x] 2.1 `internal/db/db.go`: `SQLiteBusyTimeout` (30 s) named and
  exported, `openSQLite`'s DSN built from it (the literal
  `busy_timeout(30000)` goes). `internal/ops/jobs.go`:
  `jobReleaseTimeout = db.SQLiteBusyTimeout + 5*time.Second` (a package
  variable, as `jobBusyAttempts` is); `RunOnce` releases under
  `context.WithTimeout(context.WithoutCancel(ctx), jobReleaseTimeout)` —
  synchronously, before `recordRun`, on EVERY release (a completion's, a
  removal's, a shutdown's: never conditioned on the loop's
  cancellation); a failed release logs ONE Warn — `job lease release
  failed: the expiry covers the handover`, `job`, `err` (D2);
  `FinishJob` and `recordRun` keep `ctx`.
  EVIDENCE: `impl/apply-ruling1.py` (the constant), `apply-ruling2.py`
  (the release); P6 green `62-green-P6-both-dialects.log` (the Warn at
  200 ms under a 200 ms bound, on both dialects).
- [x] 2.1b (Q3, one line) the lost-lease WARN carries the renewal's
  error (`job lease lost — aborting run`, `job`, `err`), so a failed write
  and a lost lease read apart.
  EVIDENCE: `impl/apply-ruling2.py`; the line in `31-` and `51-`'s
  outputs: `WARN job lease lost — aborting run job=watch err=<nil>` (a
  lost lease: the write matched no row) beside P6's failed-write line
  with its error.
- [x] 2.2 `RemoveJob`'s doc: the release is ATTEMPTED on every stop path
  under a context of its own, another worker claiming at its next tick
  when it lands, the expiry covering a crash; `ReleaseJob`'s doc keeps
  "crash-free shutdown", true of the attempt (D1).
  EVIDENCE: `impl/apply-ruling2.py` (RemoveJob), `apply-ruling1.py`
  (ReleaseJob).
- [x] 2.3 The release RUN-SCOPED (D3): `(*db.DB).ReleaseJob` takes the
  stamp the run last wrote and its statement gains `AND lease_until = ?`
  (no migration); `RunOnce` keeps the latest stamp (the claim's, then
  each renewal's — stored by the heartbeat goroutine, read after
  `wg.Wait()`) and passes it; a release matching no row is not a failure
  and logs nothing.
  EVIDENCE: `impl/apply-ruling1.py`, `apply-ruling2.py`; P5 green
  `31-` (never 0 across 101 reads over three beats, the stamp advancing)
  and `60-` (Postgres, 105 reads); M5 red `40-mutant-M5.log` and
  `63-mutant-M5-postgres.log`.
- [x] 2.4 The pins P2, P3, P5, P6 as tests in `internal/ops` (design
  §7): P2 `lease_until == 0` after `RemoveJob` (two registries over one
  database), its wait declared with the measured Quiet and its multiple;
  P3 the run's return within half a beat, the removal taken right after
  an observed renewal under a long-beat TTL; P5 the same registry removes
  and re-ensures while the removed run lingers in a step blind to its
  context — the new run's stamp never 0 over three beats, the new run in
  flight (both dialects); P6 the bound shrunk through its package
  variable, the write lock (the job's row on Postgres) held past it — one
  Warn with the job and the error at the bound, the stamp intact.
  EVIDENCE: `TestRemoveJobReleasesLeaseUnderCancelledLoop`,
  `TestRemoveJobStillAbortsTheRun`, `TestDisposedRunLateReleaseKeepsNewRunLease`,
  `TestJobLeaseReleaseBoundMissIsLogged` (`internal/ops/jobs_test.go`);
  `TestPostgresDisposedRunLateReleaseKeepsNewRunLease`,
  `TestPostgresJobLeaseReleaseBoundMissIsLogged` (`gc_postgres_test.go`);
  red on today `10-` (P2, P6; P3 and P5 green there, their reds the
  mutants'), green `31-`: P2 the release 11 ms after RemoveJob (Quiet
  3 ms × 100), P3 the run back at 0 ms, P6 the Warn at 205 ms;
  Postgres `60-`, `62-`. P6's stamp is asserted WHILE the lock stands on
  both dialects and after the lock goes on SQLite alone — on Postgres the
  bound's statement stays pending server-side (pgx's default context
  handler) and may land with the lock's release: logged, not pinned; the
  probe `probes/61-probe-pg-cancel.log`, its source beside it.
- [x] 2.5 The mutants, each red at its pin: M2-a (`ReleaseJob(ctx, …)`:
  P2), M2-b (the call deleted: P2), M2-c (`runCtx` from
  `context.WithoutCancel(ctx)`: P3 — note P2 stays green under it), M5
  (`AND lease_until = ?` dropped: P5 — the new run's lease zeroed, the
  new run aborted on a false WARN), M6 (the Warn dropped: P6).
  EVIDENCE: `impl/40-mutant-M2a.log` (P2 and P4's handover red, P3
  green), `40-mutant-M2b.log` (P2 red), `40-mutant-M2c.log` (P3 red —
  the run not back within half a beat — P2 GREEN, 68 ms), `40-mutant-M5.log`
  (P5 red on SQLite and Postgres: read 0, run 2 aborted; P2 green),
  `40-mutant-M6.log` (P6 red; P2 green), `63-mutant-M6-postgres.log`;
  `mutants-m2-m5-m6.py`; `sha256sum -c` OK after each
  (`30-sha256-cured-tree.txt`, `70-sha256-final-tree.txt`).

## 3. Ruling 3 — the exclusivity test states the lease's law (design §6)

- [x] 3.1 `TestEnsureJobLeaseExclusive`'s body: the two-phase ledger body
  from the seed's (`git -C ~/.tmp-ci/test-mech-b11-spec --no-optional-locks
  show ee3671ef:internal/ops/jobs_test.go` — the commit exists only in
  the seed's clone; read-only), both clocks real in phase 1 (the laws
  L1–L3 read at the window's end; a lawful steal inside it logged, the
  count agreeing), the challenger's clock set past TTL + margin + ε for
  phase 2, the law read at the close (the seed's D3), the dispossessed run's exit
  waited for (L2), the row naming the one run in flight (L3).
  EVIDENCE: `internal/ops/jobs_test.go` (`exclLedger`, `readWindow`,
  `overlaps`, the test); green `31-` (phase 2's forced steal read lawful
  at 540 ms past the lease by the challenger's clock; the dispossessed
  run's exit at 62 ms; the law at the close); L1's later run reads the
  claim's own clock (the row's `last_run_at` at its entry), and a run
  dispossessed at its own entry is UNLAWFUL (the implementer's decision,
  named in the handoff: the seed's exemption let a dropped guard escape
  by a coin flip).
- [x] 3.2 The seed's D2 applied: phase 2's waited fact is the forced steal itself
  (one overlap more than the window read), never "the challenger has
  entered". R1 applied: a count and a row that disagree at the window's
  end are read again through the one wait helper, not failed.
  EVIDENCE: the wait on `l.overlaps(...)` count in the test; `readWindow`'s
  re-read loop (two rounds at most, each through `wait.For`).
- [x] 3.3 The handover step REWRITTEN for ruling 2: the drift to zero,
  `RemoveJob` on the CURRENT holder, the takeover awaited as the
  RELEASE (`lease_until == 0`) and the taker's entry at its next tick;
  the seed's "the handover is by expiry" comment and its `Quiet: TTL +
  margin` wait removed. The warm-up write kept or dropped (design §6),
  its comment true either way.
  EVIDENCE: the handover block in the test; the warm-up write DROPPED
  (ruling 1 makes it unnecessary; the comment says why). The taker's
  loop is stopped before the holder's removal and re-armed after the
  release is read, so the released state is STABLE for the wait (a
  free-running 40 ms taker closes it anywhere between nothing and 40 ms —
  a fact, never a window raced); green `31-` (the release 12 ms, the
  taker's entry 52 ms after RemoveJob — the handover 64 ms, by the
  release), red on today `10-` (the zero never comes).
- [x] 3.4 The mutants, each red at its pin: M4-a (the claim's WHERE
  dropped: phase 1 at L1, deterministically), M4-b (the standing
  `aRuns+bRuns != 1` assertion restored after the phase-2 steal: CI's
  line `lease not exclusive: a=1 b=1`), M4-c (`cancel()` dropped in the
  heartbeat's not-ok branch: the dispossessed run's exit).
  EVIDENCE: `impl/50-mutant-M4a.log` (phase 1, −536 ms before the
  margin), `51-mutant-M4a-x5.log` (×5: 5/5 red, 5/5 through the
  "dispossessed at its own entry" branch — the branch the seed left
  unchecked), `50-mutant-M4b.log` (`lease not exclusive: a=1 b=1`),
  `50-mutant-M4c.log` (the dispossessed run's exit never comes);
  `mutants-m4.py`; `sha256sum -c` OK after each.
- [x] 3.5 P4 under repetition as evidence, never the oracle:
  `./devtool test 'TestEnsureJobLeaseExclusive' './internal/ops -count=50'`.
  EVIDENCE: ×200 under `-race` on the final tree —
  `impl/91-race-lease-test-x200.log` (200 PASS, 0 FAIL, 139 s; the
  handover 53–66 ms after RemoveJob, the release 11–14 ms, the first
  claim 154–420 ms, 0 lawful steals inside the window in 200); a first
  ×200 on a loaded moment (200 PASS; the release up to 236 ms, the first
  claim up to 898 ms) widened the two waits' multiples —
  `impl/superseded/91-race-lease-test-x200.log`.

## 4. The gates

- [x] 4.1 The focused cells under `-race`: the seven pins beside the
  standing family — `./devtool test
  '<the pins>|Job|Lease|Claim|Heartbeat|Registry|Postgres' './internal/ops'`
  — and `./devtool test 'TestFinishJobOwnerGuard' './internal/db'`; the
  Postgres legs of P1-a, P1-c, P5 and P6 on `startPG` (the box has
  docker; Q2) and the standing `TestPostgresJobLeaseParity` green under
  the changed signatures — never a skip on this box.
  DONE: the pins green `impl/31-`; the Postgres legs green, no skip,
  `60-` and `62-` (the parity test green there under the changed
  signatures); the spec's own focus 28 PASS, 0 FAIL, 0 SKIP
  (`impl/superseded/pre-lint/96-gate-focus-ops.log`, run 23:24, after
  the P3/P6 restructure and before the lint cures — the handoff's bare
  `96-gate-focus-ops.log` path is stale, the file was moved) and the
  `internal/db` cell green (`impl/97-gate-focus-db.log`, three cells
  PASS, run 21:38, pre-restructure) — both subsumed on the committed
  tip `a804f5f8` by the whole packages under `-race`, both dialects,
  no skip: `impl/cont-94-whole-ops.log` (ok 259.309s, 0 SKIP lines;
  the Postgres legs proven by the docker daemon's event log: 11
  postgres:17-alpine container starts 02:26:53–02:33:36, inside the
  run's window) and `impl/cont-95-whole-db.log` (ok 390.196s, 0 SKIP
  lines); the jobs family ×200 under `-race` on the tip:
  `impl/cont-93-race-jobs-family-x200.log` (20 tests × 200, ok
  3378.299s, 0 FAIL, exit=0).
- [x] 4.2 Every mutant red at its pin, recorded (1.5, 2.5, 3.4).
  EVIDENCE: `impl/22-*` (M1-a/b/c), `40-*` (M2-a/b/c, M5, M6),
  `63-*` (M5, M6 on Postgres), `50-*`/`51-*` (M4-a/b/c); every edit
  byte-restored (`sha256sum -c` OK in each log).
- [x] 4.3 `dev build`; `dev lint` ONCE, at the end; `./devtool typos`;
  the vocabulary gate over the zone (`bash scripts/check-vocabulary.sh`);
  the deltas re-checked after any edit to them
  (`~/.tmp-ci/job-lease-logs/fixround/build-deltas.py --check --root <clone>`:
  0 lost words).
  DONE: `dev build` rc 0 `impl/85-dev-build.log` (21:33, before the
  P3/P6 restructure and the lint cures; the final tree compiles green
  through the whole-package runs `99-`, `cont-94-`, `cont-95-` and the
  ×200 family gate's own build); `./devtool typos` OK `81-`; the
  vocabulary gate OK `80-` (script rc 0; the explicit grep over the zone
  and the change folder: 0 hits); the deltas `--check` rc 0, lost words
  0 `83-` — after a re-carry of the `test-strategy` delta (main
  archived batch 11 under this branch's merge: the standing block grew
  one scenario; the delta carries today's block byte for byte with ours
  appended, `84-build-deltas.log`); `dev lint` — the first run found
  six issues (`impl/superseded/pre-lint/98-dev-lint-run1.log`: errcheck
  ×3 on unchecked `tx.Rollback` — two in `internal/db/jobs.go`, one in
  `internal/ops/jobs_test.go`; ineffassign and SA4006 on the ledger
  test's `lawful`; S1024 `time.Until` in `jobs_test.go`), cured at
  23:26 by the implementer — the cures are in the committed tip
  (`sha256sum -c impl/70-sha256-final-tree.txt` OK at `a804f5f8`), its
  clean run `impl/98-dev-lint.log` (0 issues, exit=0) — and the
  continuation's run on the committed tip: `impl/cont-98-dev-lint.log`
  (lint-directives green over 1317 files, 0 issues, rc=0; no cure
  needed).
- [x] 4.4 The handoff: the files-touched list complete (the master's
  pathspec), the zone map honoured, what the spec was silent on and the
  decision recorded, the evidence under the lane's logs. Never committed.
  DONE: the implementer's `impl/HANDOFF.md` (its three PENDING gates
  closed by the continuation — the family ×200 `cont-93-`, the whole
  packages `cont-94-`/`cont-95-`, lint `cont-98-`; its post-handoff
  work verified: the lint cures and the whole-package runs `99-`, all
  on the tree the tip commits, `70-` OK against `a804f5f8`) and the
  continuation's `impl/cont-HANDOFF.md`; never committed (the clone's
  only modification is this file).
