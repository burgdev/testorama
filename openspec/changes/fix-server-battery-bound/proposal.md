# Fix the server battery's bound: the password hash at its floor cost in the server ITs

## Why

THE OWNER'S WORDS (2026-12-05, verbatim): "Make sure we can finish
everything today".

THE DEFECT. `just check committed-full` on the landed tree (a8c044e7 /
d6b52ac9; 12:15, load 1.57 at its start, the box just rebooted) cut ALL
FOUR server shards at their 20 m alarm (`FAIL internal/server
1200.6 s` x4, `$HOME/.tmp-ci/sbb-diag/fls-committed-full.log`); the same
cut on 2026-12-04 at 08:49 (load 10) and 10:07, and on 2026-11-30 at
20 m and at 40 m (`openspec/FOLLOWUPS.md`, the server battery's quiet
reading and its 40 m reading). Under the load contract (fix-race-battery-
shape design 5) a shard cut on a quiet box is a budget defect: a
change, never a raised ceiling. The bound stays 20 m.

WHAT THE DUMPS SAY (design 2). At the alarm every shard was still in
Go's SERIAL phase: its `t.Parallel` tests sat paused (120, 100, 101 and
66 of them), the parallel phase never started, and the serial walk had
covered only 43 to 60 of each shard's 62 to 69 serial tests at a mean
of 20 to 28 s a test (the 11-30 single-shard reading: 7.4 s). The
biggest serial sinks are the login families (7 to 11 min of each
shard's 20), whose cost is one bcrypt operation per attempt.

WHY THE SLOW LIST CANNOT BE THE FIX. The slow-family valve
(`scripts/server-slow-it.txt`, `TESTORAMA_SKIP_SLOW=1`) is Tier 2's;
the Slow-family valve requirement says `just test-server` and Tier 3
always run the full list, and the committed-tree battery is
`_test-full` (Tier 3: 790 tests dealt, no carve line in its log). A
longer list leaves the cut where it is.

WHY NOT MORE SHARDS. Measured on 2026-11-30 on this box: 8 x 3 and 7 x
2 (with the slow list applied) cut at 20 m on every shard; the box is a
28 W laptop CPU whose clocks fall to 600 to 1100 MHz under the
battery's load (today: a mean of 720 to 810 MHz at load 12 to 18), so
the battery is bound by its TOTAL work, which a different split does
not change.

THE WASTE. Every server IT that creates a user or logs in pays bcrypt
at the production cost, 12 (`auth.PasswordBcryptCost`): measured today
under `-race` at the box's loaded clock, 10.1 s to hash and 10.4 s to
compare; at the floor cost (`bcrypt.MinCost`, 4) 0.06 s each. The
server ITs pin NO property of the cost (the timing equaliser and the
cost law are pinned in `internal/auth`, which keeps them), so the cost
is waste in that package: the brief's third mechanism, "making a slow
IT cheap ... only where the cost is waste, never where a pin weakens".

THE QUIET T1 AFTER R-B1 (design 5a) cut again, all four shards IN THE
PARALLEL phase: the binding cost is now the ENV BOOT, a from-scratch
migration chain at 32 env roots (465 of 794 tests; 14 s a boot under
`-race`, against 1 to 2 s for the baseline copy that only `newEnv`
takes today).

## What Changes

- `internal/auth`: the cost the hasher and the timing dummy use becomes
  one package-level setting that defaults to `PasswordBcryptCost` (12,
  unchanged, the constant kept), and a test-only setter lowers it
  within `[bcrypt.MinCost, PasswordBcryptCost]`; the setter refuses
  outside a test binary (`testing.Testing()`), so a production binary
  cannot lower the cost.
- `internal/server`'s `TestMain` sets the floor cost before `m.Run()`,
  once per test binary (every shard; every focused run).
- Pins: the server ITs mint floor-cost digests (the seam took effect);
  `internal/auth`'s cost law and equal-cost dummy pins keep running at
  the default; no non-test file calls the setter (a source scan).
- R-B3 (design 5a, the amendment of 2026-12-05): every env root of the
  server package's tests takes a copy of the per-binary migrated
  template instead of running the chain, through
  `internal/testutil/dbtemplate` (the tree's one template mechanism,
  add-db-template-fixture) behind a server-side wrapper (32 roots
  today; the Postgres roots stay as they are; a copy lands only on a
  path that does not exist). Pins: a static oracle (no from-scratch
  migration outside the wrapper and the Postgres twins), the existence
  predicate (a second boot over one file keeps it) and a boot-count pin
  (an env-booting test reads zero fresh boots).
- Two PRE-EXISTING reds the measurement found, hidden behind the cut
  (R2 since at least 11-30; R1 first reported in the cost-4 run), fixed here because the battery cannot go green
  without them (design 7): R1, a data race in
  `triage.Service.StartFingerprintReTriage` (its answer copied after
  the unlock while the lane writes the counters); R2, the
  foreign-project security sweep has no seed for `{fingerprint}`, so
  it fails deterministically and the fingerprint-delete route has
  never been probed for isolation.
- `scripts/server-slow-it.txt`, the shard count, the parallel width and
  `SERVER_SHARD_TIMEOUT` (20 m): UNTOUCHED.
- The docs page (`docs-site/docs/developers/test-strategy.md`): the
  Integration tier row and the load contract paragraph name the floor
  cost and the measured shard times.
- The oracle: a quiet-window reading of the full server battery on the
  lane's clone BEFORE the landing, then the committed-tree battery
  after it; the four shards green under 20 m, each time and margin
  recorded (design 6).

THE MEASURED EFFECT (design 3): the same 28 tests side by side, cost 12
against cost 4: 1221.6 s against 492.6 s (x2.48); the login ITs x10;
the other serial ITs x2.6; the parallel ITs x2.2. Projected shard wall
16 to 19 min at the central contention, 13 to 16 at the low, a cut at
the 11-30 worst (design 4): the reading before the landing decides,
not the projection. R-B3's own projection is 4 to 12 min a shard
(design 5a); the same T1 reads it.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `ci-release`: one ADDED requirement, "The server ITs hash at the
  floor cost" (the harness lowers the password cost for its own
  binary; production and `internal/auth`'s pins keep 12), and one
  MODIFIED requirement, "Per-process baseline DB" (every env root
  copies the template through `dbtemplate`, not `newEnv` alone; a copy
  never overwrites an existing database).

## Impact

- Code: `internal/auth/password.go` (the setting and the setter),
  `internal/auth` tests (the source-scan pin), `internal/server`'s
  `TestMain` (`baseline_db_test.go`) and one pin IT;
  `internal/triage/retriage.go` (R1) and its pin;
  `internal/server/it_security_sweep_internal_test.go` (R2);
  the 32 env roots of `internal/server`'s tests (28 files), the
  wrapper over `internal/testutil/dbtemplate`, its bridge and its pins
  (R-B3, design 5a).
- Security: the production cost is unchanged and the setter is dead in
  a production binary; the change touches the password path, so the
  code review is opus (AGENTS.md hard rule 2: security), not sonnet.
- No product behaviour, API, migration or UI changes.
