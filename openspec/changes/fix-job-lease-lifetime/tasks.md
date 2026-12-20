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

## 1. Ruling 1 — the lease measured from its write (design §3)

- [ ] 1.1 `(*db.DB).ClaimJob` and `(*db.DB).HeartbeatJob` take
  `now func() time.Time`; each opens `d.Write.BeginTx(ctx, nil)`, defers
  the rollback, reads `now()` INSIDE the transaction, runs its unchanged
  statement through the transaction and commits (the commit's error
  wrapped). The statements, their binds and `JobStealMargin` keep their
  bytes. The doc comments state the order and why (a lease born expired
  under a write slower than its TTL).
- [ ] 1.2 `(*Registry).RunOnce` passes `r.now` to both writers.
- [ ] 1.3 The eighteen call sites take a closure over the timestamp they
  gave (`internal/ops/jobs_test.go` ×12 in five tests,
  `internal/ops/gc_postgres_test.go` ×4, `internal/db/db_test.go` ×2); no
  assertion moves.
- [ ] 1.4 The pins P1-a, P1-b, P1-c as tests in `internal/ops`
  (design §7: the held connection, the held lock with the claimant's
  connection warmed first, the held connection around a renewal; the
  real clock; `lease_until` after the return ≥ the clock + TTL/2).
- [ ] 1.5 The mutants, each a byte-restored edit, each red at its leg:
  M1-a (the clock above `BeginTx` in the claim: both claim legs),
  M1-b (`Conn`/`Close` in place of the transaction: the lock leg ALONE),
  M1-c (the clock above `BeginTx` in the renewal: the renewal leg).
  EVIDENCE: the three logs; `sha256sum -c` OK after each.

## 2. Ruling 2 — the release outlives the cancellation (design §5)

- [ ] 2.1 `RunOnce` releases under
  `context.WithTimeout(context.WithoutCancel(ctx), <stated timeout>)`
  (five seconds unless measured otherwise), synchronous, before
  `recordRun`; `FinishJob` and `recordRun` keep `ctx`.
- [ ] 2.2 `RemoveJob`'s doc states the one outcome (released at once
  under a context of its own; the expiry covers a crash);
  `ReleaseJob`'s doc keeps "crash-free shutdown" now true on every stop
  path.
- [ ] 2.3 The pins P2 and P3 as tests in `internal/ops` (design §7): P2
  `lease_until == 0` after `RemoveJob` (two registries over one
  database), its wait declared with the measured Quiet and its multiple;
  P3 the run's return within half a beat, the removal taken right after
  an observed renewal under a long-beat TTL.
- [ ] 2.4 The mutants, each red at its pin: M2-a (`ReleaseJob(ctx, …)`:
  P2), M2-b (the call deleted: P2), M2-c (`runCtx` from
  `context.WithoutCancel(ctx)`: P3 — note P2 stays green under it).
  EVIDENCE: the logs; `sha256sum -c` OK after each.

## 3. Ruling 3 — the exclusivity test states the lease's law (design §6)

- [ ] 3.1 `TestEnsureJobLeaseExclusive`'s body: the two-phase ledger body
  from the seed's (`git -C ~/.tmp-ci/test-mech-b11-spec --no-optional-locks
  show ee3671ef:internal/ops/jobs_test.go` — the commit exists only in
  the seed's clone; read-only), both clocks real in phase 1 (the laws
  L1–L3 read at the window's end; a lawful steal inside it logged, the
  count agreeing), the challenger's clock set past TTL + margin + ε for
  phase 2, the law read at the close (D3), the dispossessed run's exit
  waited for (L2), the row naming the one run in flight (L3).
- [ ] 3.2 D2 applied: phase 2's waited fact is the forced steal itself
  (one overlap more than the window read), never "the challenger has
  entered". R1 applied: a count and a row that disagree at the window's
  end are read again through the one wait helper, not failed.
- [ ] 3.3 The handover step REWRITTEN for ruling 2: the drift to zero,
  `RemoveJob` on the CURRENT holder, the takeover awaited as the
  RELEASE (`lease_until == 0`) and the taker's entry at its next tick;
  the seed's "the handover is by expiry" comment and its `Quiet: TTL +
  margin` wait removed. The warm-up write kept or dropped (design §6),
  its comment true either way.
- [ ] 3.4 The mutants, each red at its pin: M4-a (the claim's WHERE
  dropped: phase 1 at L1, deterministically), M4-b (the standing
  `aRuns+bRuns != 1` assertion restored after the phase-2 steal: CI's
  line `lease not exclusive: a=1 b=1`), M4-c (`cancel()` dropped in the
  heartbeat's not-ok branch: the dispossessed run's exit).
  EVIDENCE: the logs; `sha256sum -c` OK after each.
- [ ] 3.5 P4 under repetition as evidence, never the oracle:
  `./devtool test 'TestEnsureJobLeaseExclusive' './internal/ops -count=50'`.

## 4. The gates

- [ ] 4.1 The focused cells under `-race`: the six pins beside the
  standing family — `./devtool test
  '<the pins>|Job|Lease|Claim|Heartbeat|Registry' './internal/ops'` —
  and `./devtool test 'TestFinishJobOwnerGuard' './internal/db'`; the
  Postgres parity (`gc_postgres_test.go`) where the box has docker, else
  its skip recorded.
- [ ] 4.2 Every mutant red at its pin, recorded (1.5, 2.4, 3.4).
- [ ] 4.3 `dev build`; `dev lint` ONCE, at the end; `./devtool typos`;
  the vocabulary gate over the zone (`bash scripts/check-vocabulary.sh`).
- [ ] 4.4 The handoff: the files-touched list complete (the master's
  pathspec), the zone map honoured, what the spec was silent on and the
  decision recorded, the evidence under the lane's logs. Never committed.
