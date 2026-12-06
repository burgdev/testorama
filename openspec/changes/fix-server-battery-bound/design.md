# Design: the server battery's bound

## 1. Context, verified in the tree at 3b75e1c5 (no `internal/` change since a8c044e7)

- THE RECIPE. `test-server` lists the package's tests (`go test -list`:
  the in-package tests, then the external ones, then the fuzz targets),
  deals them round-robin into `SERVER_SHARDS` (4) processes at
  `-parallel SERVER_SHARD_PARALLEL` (6), each under
  `-timeout SERVER_SHARD_TIMEOUT` (20 m). `_test-full` (Tier 3, and the
  committed-tree battery `just check committed-full`) calls it WITHOUT
  `TESTORAMA_SKIP_SLOW`: 790 tests, no carve. `_test-tier2` sets the
  valve: the 15 prefixes of `scripts/server-slow-it.txt` (corrected
  from 23 by the 12-05 reading).
- THE LAW. The Slow-family valve requirement: "`just test-server` and
  Tier 3 always run the full list". The load contract (fix-race-battery-
  shape design 5): the server battery keeps its own bound; a cut is a
  budget defect fixed by a change, never a raised ceiling.
- GO'S TWO PHASES. A shard runs its top-level tests in list order; a
  test that calls `t.Parallel()` pauses, and the paused tests resume
  only after EVERY serial test has finished. Of the 790: 266 serial,
  524 parallel (a scan of each test body's first lines). A shard's
  wall is (its serial sum) + (its parallel phase), the sum on one thread.
- THE PASSWORD COST. `auth.PasswordBcryptCost` = 12 (a constant, the
  auth-checklist law, pinned by `internal/auth`'s password test: the
  minted digest >= 12, the timing dummy == 12). `HashPassword` and the
  timing dummy use it; every server IT that creates a user through
  `POST /api/v1/admin/users` (the sweep env's bootstrap absorber, every
  `createUser`) hashes once, every login attempt that reaches the
  verifier compares once. The server ITs assert NO property of the
  cost: `it_orgs_tenancy_test.go` says it outright ("the timing
  equalization is pinned in internal/auth"), and the login-budget tests
  already drive the limiter clock through `auth.Now` (`stepAuthClock`)
  precisely so bcrypt's duration cannot move their verdict.
- THE BOX. A 12th Gen i7-1280P laptop CPU, 20 logical CPUs, 28 W base
  (the 11-30 reading); the platform profile `performance`, the EPP
  `performance`, the governor `powersave` after today's 11:45 reboot
  (AGENTS.md A3 says never powersave: the master's item, not this
  change's). Under 12 to 18 load the mean clock read 720 to 813 MHz,
  the package at 69 C (not thermal).

## 2. The reading (the dumps of 12:35, `$HOME/.tmp-ci/sbb-diag/`)

Every shard's alarm dump lists ONE running test (the serial walk) and
its paused parallel tests with their waits in minutes; mapping each
paused test into the shard's dealt order (the deal reproduced from the
list order, verified against the dumps' eight named tests) gives the
minute the walk reached it, so the cost of the serial tests between:

| shard | dealt | serial walked / serial dealt | parallel paused / dealt | in flight at 1200 s | mean s per serial test |
| --- | --- | --- | --- | --- | --- |
| 1 (`-0`) | 198 | ~59 / 66 | 120 / 132 | TestTusMimeParityWithBatchLane (1 s) | 20.0 |
| 2 (`-1`) | 198 | ~49 / 69 | 100 / 129 | TestSecurityCookieSharedPrincipalBypass (21 s) | 24.0 |
| 3 (`-2`) | 197 | ~48 / 69 | 101 / 128 | TestSecurityCORSFromAllowlist (21 s) | 24.5 |
| 4 (`-3`) | 197 | ~42 / 62 | 66 / 135 | TestPluginDetectorReloadServesTheNewHostsTypes (14 s) | 27.9 |

No shard reached its parallel phase: the cut is the SERIAL sum alone
over 20 m; the parallel phase (128 to 135 tests a shard) is on top.

Where the serial minutes went (the walk's segments, minutes of the
shard's 20; a segment is the serial tests between two reached
parallel ones, so the family names are the segment's members):

| family (serial) | shard 1 | shard 2 | shard 3 | shard 4 | sum | why it costs |
| --- | --- | --- | --- | --- | --- | --- |
| TestLogin* (`it_login_bound_internal_test.go`) + TestModeNone* | 3 | 4 | 1 | 7 | 15 | one bcrypt per attempt; one 65,586-request flood (AccountMap) |
| TestLoginRateLimit* (slow-listed, Tier 2 only) | 5 | 3 | 6 | 4 | 18 | one bcrypt per attempt, 11+ attempts a test |
| TestOrgsURL* + TestPluginRules* | 1 | 3 | 3 | 1 | 8 | env boot + users + logins |
| the plugin-era internal tests (PluginGeneration, ServerClose, Tus internals) | 4 | 3 | 2 | 1 | 10 | many small tests, env boots |
| TestPluginDetector* + TestPlugins* | 2 | 2 | 2 | 1+ | 7+ | process plugins, respawns |
| the rest (auth, analytics, case layer, obs, tracker, ...) | 5 | 5 | 6 | 6 | 22 | env boots |

THE LOGIN FAMILIES ARE 33 OF THE 80 SERIAL SHARD-MINUTES (41 percent).

WHAT GREW. 31 server tests since the 11-30 reading (759 to 790), 28 of
them serial (ServerClose 9, PluginRules 6, ServerReload 2, and single
plugin-era internals). The growth deepened the serial phase, but it is
not the cause: the 11-30 battery (759 tests) cut at 20 m AND at 40 m
(`FOLLOWUPS.md`), and the shapes 8 x 3 and 7 x 2 with the slow list
applied cut at 20 m too.

## 3. The measurements by name (`GOFLAGS=-p=2 GOMAXPROCS=2`, `-race`, under the readings lane's load 12 to 18)

The probe (`bcrypt` alone, `-race`, 756 MHz mean): cost 12 hashes in
10.14 s and compares in 10.44 s; cost 4 (`bcrypt.MinCost`) 0.059 s and
0.058 s: x170.

The A/B (two clones of 3b75e1c5, B with the cost at 4, the same focused
selections side by side under the same load; the logs
`$HOME/.tmp-ci/sbb-diag/{ab-a,ab-b,m-login,b-login}.log`):

| selection (the same tests, side by side) | cost 12 (A) | cost 4 (B) | factor |
| --- | --- | --- | --- |
| the whole selection, 28 tests (`go test` wall) | 1221.6 s | 492.6 s | 2.48 |
| TestLoginBlockedGuessNeverReachesVerifier (serial) | 160.1 s | 15.7 s | 10.2 |
| TestLoginOwnAccountSuccessDoesNotRefillIPBudget (serial) | 200.8 s | 20.3 s | 9.9 |
| TestOrgsURL*, 10 tests (serial) | 580.3 s | 226.9 s | 2.56 |
| TestSecurityCookie*, 5 tests (serial) | 252.6 s | 90.5 s | 2.79 |
| 13 parallel ITs (TestNotify* 7, TestSecuritySweep* 2, TestLoginSessionPlane, TestOrgsLoginNoEnumeration, TestDefectS0Compare, TestVisibilityMetricsIT) | 767.0 s | 345.2 s | 2.22 |

At cost 4 the rest of the login-bound file read
TestLoginKnownGoodPairSurvivesTargetedLockout 16.8 s,
TestLoginAccountMapCannotBePinnedByBlockedSource 55.1 s (its cost is
the 65,586-request flood, not bcrypt) and
TestModeNoneRejectsForeignOrigin 11.2 s. The floor of a server IT at
cost 4 under that load is about 17 to 19 s: the env's boot, which
R-B3 (section 5a) now touches. Every verdict matched between A and B
except the two reds of section 7, both shown there to be pre-existing.

## 4. The mechanism, least harmful first

1. THE SLOW LIST: REJECTED for this defect. It is Tier 2's valve; the
   cut is Tier 3's battery, which by requirement deals the full list.
   No entry is added or removed (Tier 2's carve stays as it stands).
2. ONE MORE SHARD: REJECTED. The rule (`justfile`, R-S2) binds
   `RACE_P` (5, the sweep's `-p`) x `RACE_SLOTS` (2) <= ncpu/2; the
   shard count is no operand, so by the letter five shards are
   allowed. The spirit: a race binary's own `t.Parallel` fans out at
   GOMAXPROCS, and the battery's note reads 4 x 6 as about 24 live
   servers on 20 cores; 5 x 6 is 30. The 12-05 reading's arithmetic:
   the walk 152 / 5 = 30 fresh boots x 14 s = 8.6 min, the parallel
   phase 528 / 5 = 106 ITs x 62 s / 6 = 18.2 min at today's cost: 27 to
   31 min.
   And the box is bound by total work at its collapsed clock (8 x 3
   and 7 x 2 cut on 11-30), which a split does not reduce.
3. A SLOW IT MADE CHEAP, WHERE THE COST IS WASTE: CHOSEN. The password
   hash at `bcrypt.MinCost` inside the server package's test binary
   (RULING R-B1 below). The waste is exact: the cost is a security
   property of production, pinned where it lives (`internal/auth`);
   the server ITs pin the PLANES (who may log in, which bucket
   refuses, which status, which audit row), none reading the cost. The
   login families lose almost their whole cost (section 3).

3a. A SEEDED COST-4 DIGEST (a pre-hashed fixture in the DB): REJECTED.
   The compare reads the cost from the stored digest, but the
   unknown-account path compares against the timing dummy, still at
   12, and the ITs create their users through `POST /api/v1/admin/users`
   (hashing at 12: part of what they pin); seeding behind the API
   would rewrite those ITs and stop pinning the create path. The
   setter cheapens both paths with no IT rewritten.

4. THE BOUND: untouched, `SERVER_SHARD_TIMEOUT` 20 m;
   `SERVER_SHARDS` 4 and `SERVER_SHARD_PARALLEL` 6 untouched.

THE ARITHMETIC (per shard, minutes; the morning's walk re-priced by
the measured factors: the login families at 10x, every other serial
test at 2.6x, the unwalked tail at its shard's mean x 2.6x):

| shard | login families: 20 m reading → cost 4 | other serial walked → cost 4 | serial tail → cost 4 | serial phase, cost 4 |
| --- | --- | --- | --- | --- |
| 1 | 8 → 0.8 | 12 → 4.6 | 6 x 20.0 s = 2.0 → 0.8 | 6.2 |
| 2 | 7 → 0.7 | 13 → 5.0 | 19 x 24.0 s = 7.6 → 2.9 | 8.6 |
| 3 | 7 → 0.7 | 13 → 5.0 | 20 x 24.5 s = 8.2 → 3.1 | 8.8 |
| 4 | 11 → 1.4 (the flood kept) | 9 → 3.5 | 19 x 27.9 s = 8.8 → 3.4 | 8.3 |

THE PARALLEL PHASE was projected that morning, not read (never
reached): the 11-30 single shard (Tier 2's carve, full clock, cost 12)
ran 119 parallel tests in 482 s alone (527 s at 130 a shard); the
11-30 diagnostic read them at 1.8x to 4.8x beside the other shards;
divided by the measured 2.22 for parallel ITs at cost 4: 7.1 min
(1.8x), 9.9 min (2.5x), 19.0 min (4.8x).

PROJECTED SHARD WALL (serial + parallel): 13.3 to 15.9 min at 1.8x;
16.1 to 18.7 min at 2.5x; 25 to 28 min at 4.8x (a cut). Under the
bound at the low and central contention, the 20 percent margin
(16 min) only at the low end, and NOT under the bound at the 11-30
worst. The projection's weak term is the box's contention, which the
cost cut itself lowers (less CPU under the same 24 envs, so less clock
collapse) but by an amount no focused run can read: the time oracle
(section 6, T1) is a real reading BEFORE the landing, never this
table.

## 5. RULING R-B1: the test-only password cost

- `internal/auth` keeps `const PasswordBcryptCost = 12`. The hasher
  (`HashPassword`) and the timing dummy read ONE package setting that
  defaults to it, so both move together (the equal-cost law holds in
  every binary: an unknown login costs what a wrong password does).
- A test-only setter lowers the setting to a value in
  `[bcrypt.MinCost, PasswordBcryptCost]` and answers a restore. It
  REFUSES (panics, naming itself) when `testing.Testing()` is false
  (any non-test binary) and refuses a value outside the range.
- The timing dummy is derived at the cost in force and re-derived when
  the setting no longer matches the cost it was derived at
  (in production, where the setting never moves, once per process).
  The equal-cost law therefore holds by construction in every binary and
  in any test order: an unknown login costs what a wrong password does
  at the cost in force. The setter's restore puts the default back and
  is never refused. The setting and the derived dummy are read race-free
  (the login path reads them on every unknown-account attempt);
  the setter runs from TestMain or a non-parallel test.
- `internal/server`'s `TestMain` (`baseline_db_test.go`) calls it with
  `bcrypt.MinCost` before `m.Run()`, for the whole binary (the
  in-package and the external tests share it): every shard, every
  focused `just testf`, Tier 1's smoke slice.
- WHY a guarded setter, not an exported variable (the `auth.Now`
  shape): a writable cost is a production foot-gun on the password
  path; the guard makes the lowering impossible outside a test binary
  and costs one `testing` import (`internal/dogfood` imports `testing`
  in a non-test file but links into no production binary:
  `internal/auth` is the first production package to link `testing`;
  its flags register only in `testing.Init`, so the server's flags are
  unchanged). The guard is the link-time string cmd/go sets for test
  binaries (`-X testing.testBinary=1`); the code review greps the
  build recipes and release config for it: 0.
- WHY not a build tag: the recipes would carry the tag, and a focused
  run without it would silently pay the full cost again.

## 5a. RULING R-B3: every env root copies the template (the amendment of 2026-12-05)

- THE READING (the quiet T1 on tree 119058f3,
  `_work/briefs/reading-server-battery-t1-quiet-2026-12-05.md`): all
  four shards cut IN THE PARALLEL phase (the walks 8.8 to 13.0 min: R-B1
  did its part). 465 of the 794 tests boot through a FROM-SCRATCH
  `db.Migrate` at 32 env roots; the baseline copy of
  `baseline_db_test.go` serves `newEnv` alone. A fresh boot: 14 s median
  under `-race`, the copy 1 to 2 s; 152 fresh boots x 14 s = 35.5 of the
  walk's 41.8 min; at the cut 21 of 24 slots sat inside `db.Migrate`.
- THE MECHANISM IS THE TREE'S: `internal/testutil/dbtemplate`
  (add-db-template-fixture; the test-harness law "A migrated test
  database is a copy of a template migrated once per binary", whose
  design 13 named this package's `newEnv` family its later lane, "by
  the same contract"). `dbtemplate.Copy` builds the template ONCE a
  binary through `db.Open` then `Migrate` and hands every asker a
  byte-identical copy; its pin "A copy against a fresh migration" (the
  schema, the goose rows, `auto_vacuum` among the pragmas) is green in
  the tree. The add-ci-speed builder (`migratedBaseline`,
  `copyMigratedBaseline`) is RETIRED by the routing: one mechanism.
- THE WRAPPER (a `package server` test file behind an `export_test.go`
  bridge, one for both test packages; no production file touched):
  `newEnv` and the 32 roots call it where their `db.Open` stood. THE
  PATH EXISTS: opened as it is, never overwritten (`dbtemplate` refuses
  an ask on an existing path, so the predicate sits before the ask;
  `bootTusEnv`, `bootPluginEnv`, `bootTokenEnv` each boot twice or more
  over one file today). ABSENT: `dbtemplate.Copy`, then `db.Open`. THE
  OPT-OUT `TESTORAMA_NO_BASELINE_DB=1`: read here alone, the root's own
  `db.Open` and `Migrate` (B1's allowlist holds no other root; one that
  needs the chain joins it with its why). `TestMain` calls
  `dbtemplate.Remove` after `m.Run()` and FAILS a passing binary (exit
  1, the count printed) that counted a fresh boot outside the opt-out:
  `go test` on a package discards a passing binary's whole output.
- THE 36 `db.Open` SITES (the tree at 3b00a376; every one migrates within
  five lines; no no-schema opener exists): `migratedBaseline` (retired),
  `newEnv`, the POSTGRES TWINS `newPGEnv`, `newPGAuthEnv` (their
  dialect's chain: OUT), and the 32 ROOTS TO ROUTE, by symbol in task
  2a.1, by reach: `newAuthEnv` 158, `bootSweepEnv` 73, `newTriageEnvRaw`
  53, `newMCPEnvIPRate` 29, then 20 to 1 test each; TWELVE sit in
  `package server` and cannot call `server_test` (hence the bridge). The
  three that seed before the boot seed after the copy
  (`TestOrgsURLSlugKindSeparation`, `bootRulesEnv`, `newSSEGateEnv`);
  `TestFirstUserBootstrap` boots the empty install the template IS; the
  restart trio opens once, boots twice.
- THE PINS (each red under its mutant): B1 THE STATIC ORACLE, a source
  scan of the package's test files: a `db.Open` site outside the
  allowlist (the wrapper, the Postgres twins) fails naming file and
  function; mutant: a root reverts to its own `db.Open`. B2 THE
  EXISTENCE PREDICATE: mutant: the wrapper's check dropped, so a second
  boot asks on an existing path: `TestPluginsPepperSurvivesRestart`,
  `TestTusResumeAcrossServerRestart` red. B3 THE BOOT-COUNT PIN: the
  wrapper counts a boot FRESH when the database it opened carried no
  schema (read after the open, before any write); an env-booting IT
  reads zero, the binary's exit too (the opt-out: neither); mutant:
  the wrapper's copy skipped. The T1 reads the `ok` lines (6).
- THE PROJECTION, read by a T1, never trusted: the walks 2.0 / 2.0 /
  4.4 / 3.0 min (the fresh boots at 2 s, the builder's one 14 s and
  the stragglers kept); the parallel phase 2 to 3 min a shard (132 ITs
  at 5 to 8 s over six slots; 7 at 20 s an IT); WALL 4 TO 12 MIN A
  SHARD against the 16 m margin (shard 3 at the top of both terms).
## 6. The oracles

- THE PINS (law L4; each red under its named mutant):
  - P1 the seam took effect: a server IT creates a user through the
    API and reads its stored digest's cost: `bcrypt.MinCost`. Mutant:
    TestMain's call removed: P1 reds (cost 12).
  - P2 production keeps the law: `internal/auth`'s password test
    (unchanged) still reads >= 12 for a minted digest and == 12 for the
    dummy under the default. Mutant: the setting's default 4: it reds.
  - P3 the dummy moves with the hasher: an `internal/auth` test lowers
    the setting (with restore), derives a digest and reads the dummy
    at the same cost, restores, and reads the dummy at 12 again.
    Mutants: the dummy reads the constant, or is derived once: P3's
    lowered leg reds; re-derived on a lowering only: its restore leg.
  - P4 the guard: the setter refuses a value below `bcrypt.MinCost` or
    above 12, naming itself, the setting unchanged. Mutant: the
    range check dropped: P4 reds.
  - P5 no production caller: a source scan in `internal/auth` fails if
    any non-`_test.go` file of the module other than the setter's own
    definition in `internal/auth/password.go` names the setter. Mutant:
    a call added to a non-test file: P5 reds.
  - The `testing.Testing()` refusal itself cannot be exercised from a
    test binary; P5 is its proxy, and the review reads the guard.
- THE TIME ORACLE, TWO READINGS (the acceptance):
  - T1 BEFORE THE LANDING, the lane's clone with the change applied,
    in the quiet window the master names (load under 2 at the start,
    named; the slot held): `just test-server`, the FULL list at 4 x 6:
    all four shards end with an `ok` or `FAIL` line, none with the
    alarm (an `ok` is zero fresh boots, 5a); each shard's time and its
    margin to 1200 s are recorded. A shard over 960 s (the 20 percent margin)
    is reported before the code review closes, with its dump's phase,
    so the master decides on the landing with the number in hand.

    IF T1 CUTS (any shard at the alarm), the change does not land with
    its bound scenario unmet. The reading names the phase and the
    families in flight. The master then picks one of two paths: (a)
    land R1 and R2 alone (zones Z4, Z5: they stand on their own), with
    R-B1 parked here until the next lever joins this change by a
    design amendment (a re-check round); or (b) bring it to the owner.
  - T2 AFTER THE LANDING, `just check committed-full` on the landed
    tree, quiet: the four shards' times and margins recorded the same
    way, with Tier 2's carve read in the same window. The recorded
    readings replace this design's projection in the docs page.
- THE BEHAVIOUR ORACLE: every server IT green in T1 and T2 (the login,
  rate-limit and lockout families included; R1 and R2 fixed, section
  7): the cost moved no verdict. A red there is dispositioned before
  the landing, never carried as "known".

## 7. The two pre-existing reds the measurement found (RULING R-B2: fixed here)

Neither is caused by the cost; both stand between the battery and
green once it finishes inside its bound, hidden by the cut (R2 since
11-30; R1 first in B's run; law L7: the change that finds a red dispositions it).

- R1, A DATA RACE IN THE RE-TRIAGE START (product,
  `internal/triage`). `Service.StartFingerprintReTriage` registers the
  run under `retriMu`, releases the lock, kicks the project's lane,
  and THEN copies `run.status` for its answer; the lane's
  `retriageProgress` writes the same counters under the lock. B's
  run reported it (`WARNING: DATA RACE`, write at
  `retriageProgress`, previous read at `StartFingerprintReTriage`,
  via `handleQueueConfirm`), failing TestDefectS0Compare and
  TestNotifyMachineAudienceDeliveryBoundary (the race detector fails
  every test in flight). The code is the same at cost 12: the faster
  lane only made the interleaving likelier.
  TestDefectS0Compare's 11-30 red (7 x 2) was another cause
  (`SQLITE_BUSY` on its "pattern broaden" step, no DATA RACE report:
  `$HOME/.tmp-ci/frb-shape-7x2/btmp/server-shard-0.log`), not R1's
  evidence; task 3.1's focused green is the check. THE FIX
  (behaviour): the start answers the status snapshot taken while it
  still holds the lock. THE PIN: an `internal/triage` test drives a
  start whose lane publishes progress before the start answers, under
  `-race`; mutant: the snapshot moved back after the unlock reds it
  (the implementer shows the mutant's red; a pin that reds only
  sometimes is not accepted).
- R2, THE FOREIGN-PROJECT SWEEP HAS NO SEED FOR `{fingerprint}`
  (test, security sweep). `DELETE /defects/{id}/fingerprints/
  {fingerprint}` (landed 11-21 with the fingerprint registry) has no
  entry in the sweep's param seeds, so
  TestSecuritySweepForeignProjectIsolation reports "sweep incomplete:
  no seed for {fingerprint} ... grow sweepSeeds" 8 times and FAILS,
  deterministically, at cost 12 (A) and cost 4 (B) alike; it was red
  in the 11-30 8 x 3 reading. The route has therefore never been
  probed for foreign-project isolation. THE FIX: the sweep seeds a
  foreign fingerprint owned by the foreign project's defect (and its
  miss twin), so the route joins both classes' probes; the sweep's
  invariants are unchanged (3.2 DONE: no leak; one would have been
  BLOCKED for the owner, the sweep kept strict).
  THE PIN: the sweep itself, green, with the route in its
  probe count; mutant: the seed removed reds it (the existing
  completeness check).

## 8. The zones (one owner per file while this change is in flight)

- Z1 `internal/auth/password.go` (the setting, the setter) and the new
  `internal/auth` pin file (P3 to P5).
- Z2 `internal/server/baseline_db_test.go` (TestMain's call) and the
  P1 pin (a new `internal/server` test file).
- Z3 `docs-site/docs/developers/test-strategy.md`: the Integration
  row, the Tier 2 / Tier 3 gate rows' server-shard note, the load
  contract paragraph (the measured shard times).
- Z4 `internal/triage/retriage.go` (`StartFingerprintReTriage`'s
  snapshot) and the R1 pin (a new `internal/triage` test file).
- Z5 `internal/server/it_security_sweep_internal_test.go` (the
  fingerprint seed, R2).
- Z6 (R-B3, 5a) the env roots: the 28 test files holding the 32 roots
  of 5a (Z5's file among them), the wrapper over `internal/testutil/
  dbtemplate` and its bridge (`baseline_db_test.go` keeps Z2's TestMain
  call, gains `dbtemplate.Remove` and the fresh-boot exit, loses the
  add-ci-speed builder), the B1 to B3 pin files.
- NOT TOUCHED (pinned by the review): `scripts/server-slow-it.txt`, the
  justfile (the bound line `server_shard_timeout := ... "20m"`, the
  shard count and width), `auth.PasswordBcryptCost`.

## 9. Risks / Trade-offs

- [A server IT that needed bcrypt's slowness to hold a window open]
  → none found (the limiter tests step the clock; the bcrypt gate test
  installs its own sleeping verifier); the behaviour oracle catches one.
- [The cut moves to the parallel phase] → so it went on 12-05 (5a):
  R-B3 is the next lever, inside this change; a shard that still cuts
  or lands over 960 s names the phase, and the lever after it is a
  follow-up change opened at once, never a raised bound.
- [R2's probe finds a real leak] → found none (3.2).
- [The box's clocks] → the oracle is read quiet with the load named;
  the governor's `powersave` is the master's item (A3), not fixed here.
- [Coverage] → none lost: the hash path runs at a lower cost, the same
  code.

## 10. Open questions

None for the owner: the mechanism is inside the brief's third lever
and keeps the bound, the slow list and the shard shape.
