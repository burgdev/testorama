# Tasks: fix-job-owner-arm-same-instance

The implementer's map (A4: the spec states the pins; the mechanics are
yours). The probe
`internal/ops/jobs_ownerarm_probe_test.go` (the spec lane's,
untracked) is the starting point for P1 and P5's shapes; its logs are
`~/.tmp-ci/job-owner-arm-logs/01-` (SQLite) and `02-` (Postgres).
Run the focused cells through the devtool (`./devtool test '<Focus>'
'./internal/ops'`), never a raw `go test`; `dev lint` ONCE, at the
end; logs under `~/.tmp-ci/job-owner-arm-logs/impl/` (the implementation
lane's; the spec lane's are its parent's).

## 1. The in-flight set (design §4)

- [x] 1.1 `Registry` gains the in-flight set (`map[string]struct{}`)
  guarded by the registry's own `mu`; `RunOnce` checks it after the
  unknown-job lookup and BEFORE the claim: a present name answers the
  skipped summary (the claim-refused path's shape) and writes nothing;
  a fresh name is marked, and a deferred removal drains it on every
  return path (completion, the lost-lease abort, a failed claim, a
  panic's unwind).
- [x] 1.2 `RunOnce`'s doc gains the skip's two causes (another
  worker's live lease; this registry's in-flight run); the enqueue
  routes' comment line ("the loop only re-claims after a crash",
  `routes_remoteimport.go` and `routes_schedules.go`, one line each)
  states the cured truth (the tick skips while the enqueue run is in
  flight; the re-claim lands only after that run has ended — a run
  that ended without its release by the same instance's arm, a dead
  process's by the expiry).
  Evidence (1.1): `internal/ops/jobs.go`: `Registry.inflight`, `enterInflight` (lock, check, mark, unlock), `leaveInflight` (the deferred drain), the check before `ClaimJob`. All under ~/.tmp-ci/job-owner-arm-logs/impl.
  Evidence (1.2): `RunOnce`'s doc (the skip's two causes), `RemoveJob`'s doc; the one line in `internal/server/routes_remoteimport.go` and `routes_schedules.go` ("the loop's tick skips while that run is in flight …"). All under ~/.tmp-ci/job-owner-arm-logs/impl.

## 2. The pins (design §8; every pin red on main first, green under
the cure, and each mutant red under the cure)

- [x] 2.1 P1 (both dialects): the import shape as a pin — the tick
  answers skipped; one claim row (`runs=1`); the overlap ledger's max
  in flight 1; the write sequence one run's; the rows one run's; and
  the entry race beside it (SQLite leg — the set is registry-local,
  dialect-blind): two `RunOnce` callers of one name released by one
  barrier, the job's step slow — exactly one caller enters, the other
  answers skipped. Mutants: M1-a the set removed (the overlap,
  `runs=2`, the tear); M1-b the check after the claim (`runs=2`, the
  write landed on a refusal); M1-c the atomic step split into a
  check-then-act shape — the check and the mark in two critical
  sections, the window between them widened (a test-time edit) — both
  racing callers pass and both claim (`runs=2`, two runs in flight).
- [x] 2.2 P2: the run's exit awaited, the next tick runs (a second,
  sequential run; `runs` +1 per run). Mutant: M2-a the deferred drain
  dropped (every later tick skipped, the job never runs again).
- [x] 2.3 P3 (both dialects): the self-heal — a release made to miss
  (yesterday's P6 construction: the lock held past a shrunk
  `jobReleaseTimeout`), the same registry's next `RunOnce` re-claims
  at once by the owner arm; beside it the two-instance law (the other
  registry's tick refused while the lease is live; its post-expiry
  claim by the expired arm — `RegistryOptions.Now` advanced past TTL +
  margin, yesterday's two-registry shape). Mutant: M3-a the owner arm
  removed from `ClaimJob`'s WHERE (a test-time edit, byte-recorded and
  restored) — the self-heal waits the expiry; the two-instance legs
  stay green.
- [x] 2.4 P4: the import's record — exactly one `job.run` audit row
  and one `job.finished` event for the job after the direct run and
  the removal. Mutant: M1-a (the doubled history).
- [x] 2.5 P5 (both dialects): yesterday's
  `disposedRunLateReleasePin` re-cut to the cured ordering — the boot
  pass's `RunOnce` answers skipped while the disposed run's `RunOnce`
  is in flight (the row keeps the disposed run's stamp: no claim
  written); the old run's step ends, its `RunOnce` returns; the new
  loop's NEXT tick claims and runs; the zero-read window OPENS at the
  new claim — the row may lawfully read `0` in the release-to-claim
  gap (the landed release's zero of an unclaimed row; the pin's reads
  may fall in it and must not fail on it) and never reads `0` from the claim on while the new run is in
  flight; the new run's renewals advance; the REPLAY: once the new run
  is in flight, the pin releases with the disposed run's last stamp
  (`ReleaseJob`, the same instance) — the row keeps the new run's stamp.
  Mutants: M1-a (the boot pass reclaims at once while the old run
  lingers); M5 (the compare dropped from `ReleaseJob` — the replayed
  release zeroes the new lease, the new run aborts).
- [x] 2.6 The probe file is REMOVED at the landing (its shapes live
  in the pins; the spec lane's evidence stays in the logs).
  Evidence (2.1): P1 `TestJobOneRunPerInstanceTickSkipsWhileDirectRunInFlight` + `TestPostgresJobOneRunPerInstanceTickSkipsWhileDirectRunInFlight` (`oneRunPerInstancePin`); the entry race `TestJobInFlightEntryIsAtomic` (10 races). Red on the uncured tree: `10-red-sqlite-today.log`, `11-red-postgres-today.log` (3 runs in flight, runs=3, the tear, 24 rows; 2 runs entered in race 1). Green: `20-green-sqlite-cure.log`, `21-green-postgres-cure.log`. M1-a: `30-mutants-record.txt`, `30-mutant-M1-a-sqlite.log`, `31-mutant-M1-a-postgres.log`; M1-b: `30-mutant-M1-b-*.log` (runs 3 → 4 on a refusal, the race's 2 claims for 1 race); M1-c: `30-mutant-M1-c-sqlite.log` (2 runs entered in race 1; P1, P4 green under it). All under ~/.tmp-ci/job-owner-arm-logs/impl.
  Evidence (2.2): P2 `TestJobNextTickRunsAfterRunExits` (green on both trees: `20-green-sqlite-cure.log`). M2-a: `30-mutant-M2-a-sqlite.log` ("three sequential runs … not met"). All under ~/.tmp-ci/job-owner-arm-logs/impl.
  Evidence (2.3): P3 `TestJobOwnerArmSelfHealsAfterUnreleasedLease` + `TestPostgresJobOwnerArmSelfHealsAfterUnreleasedLease` (`ownerArmSelfHealPin`: the P6 lock, the shrunk bound, the Warn, then the re-ensure's boot pass re-claims at once; on Postgres the bound's pending waiter is cancelled before the lock goes — `cancelReleaseWaiter`); leg (b) `TestJobTwoRegistriesKeepTheLeaseLaw` + `TestPostgresJobTwoRegistriesKeepTheLeaseLaw`. Green: `20-green-sqlite-cure.log`, `21-green-postgres-cure.log`. M3-a: `30-mutant-M3-a-sqlite.log`, `31-mutant-M3-a-postgres.log` (leg (a) "the self-heal at once … not met" on both; leg (b), P5 and `TestEnsureJobLeaseExclusive` green under it). All under ~/.tmp-ci/job-owner-arm-logs/impl.
  Evidence (2.4): P4 `TestRemoteImportHistoryIsSingle` (1 audit row, 1 event: `20-green-sqlite-cure.log`; 3 and 3 on the uncured tree: `10-red-sqlite-today.log`). M1-a: `30-mutant-M1-a-sqlite.log` (FAIL); M1-b reds it too through P1's body. All under ~/.tmp-ci/job-owner-arm-logs/impl.
  Evidence (2.5): P5 re-cut in place: `disposedRunLateReleasePin` (the test names kept: `TestDisposedRunLateReleaseKeepsNewRunLease`, `TestPostgresDisposedRunLateReleaseKeepsNewRunLease`); TTL 1.5 s so the disposed run's claim stamp is its last (its flight logged against the beat). Red on the uncured tree (the boot pass ran: `10-red-sqlite-today.log`, `11-red-postgres-today.log`); green (`20-`, `21-`). M1-a: `30-mutant-M1-a-*` (both legs); M5: `30-mutant-M5-sqlite.log`, `31-mutant-M5-postgres.log` (the replayed release zeroed the new lease, both dialects). All under ~/.tmp-ci/job-owner-arm-logs/impl.
  Evidence (2.6): `internal/ops/jobs_ownerarm_probe_test.go` removed from the clone (the spec lane's evidence stays in `~/.tmp-ci/job-owner-arm-logs/01-`, `02-`). All under ~/.tmp-ci/job-owner-arm-logs/impl.

## 3. The family and the gates

- [x] 3.1 The family green, focused: the jobs family
  (`TestJob*`, `TestEnsureJob*`, `TestDisposedRun*`,
  `TestClaimJob*`, `TestHeartbeat*`, `TestRelease*` and their
  Postgres legs), `TestEnsureJobLeaseExclusive` (the ledger — the
  two-registry law unchanged), the busy tests
  (`TestJobBusy*`), the volume supervisor's tests
  (`internal/live`). Every mutant red recorded (test-time edit,
  sha256 of the touched file before and after, restored).
- [x] 3.2 `dev lint` ONCE, at the end; `dev typos`; the vocabulary
  gate (`scripts/check-vocabulary.sh` — grep 0 over the files you
  wrote); `openspec validate fix-job-owner-arm-same-instance
  --strict`; the assembler's `--check --root` (rc 0, lost words 0
  outside the declared spans).
- [x] 3.3 The handoff report: per-task evidence (test tails, the
  mutants' reds, file:symbol for every claim), the files-touched list
  COMPLETE (the master's pathspec), zone conflicts flagged, what the
  spec was silent on + your decision.
  Evidence (3.2): `50-gate-vocabulary.log`, `53-typos.log`, `51-openspec-validate.log`, `52-assembler-check.log`, `60-dev-lint.log` — under `~/.tmp-ci/job-owner-arm-logs/impl`. All under ~/.tmp-ci/job-owner-arm-logs/impl.
  Evidence (3.3): The handoff report (the lane's final message; the record `HANDOFF.md` beside the logs). All under ~/.tmp-ci/job-owner-arm-logs/impl.

  Evidence (3.1): The focused family and the whole `internal/ops` package on both dialects: `40-whole-package-ops.log` (SQLite suite + the Docker legs inside it); the mutants: `30-mutants-record.txt` (sha256 before/applied/restored for each). All under ~/.tmp-ci/job-owner-arm-logs/impl.