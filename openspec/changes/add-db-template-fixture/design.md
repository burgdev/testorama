# Design: the database template fixture

Advice carried as content: the opus advisor's answer of 2026-11-29,
kept verbatim at `openspec/advice/2026-11-29-open-questions.md`, its
Q14 (step 3 and its "what would change my mind"), written for the
owner's delegation "Keep finishing all open tasks, use opus advisor if
u have questions." (verbatim). The standing order at the head of
`openspec/FOLLOWUPS.md` governs the landing. This is the advice's step
3: `fix-race-battery-shape` (step 1, landed) bounds the battery and
founds the manifest this change owns and empties; `fix-load-class-reds`
(step 2, in flight) fixes the reds under load; the composite index for
the seed scan (step 4) is a change of its own. This change touches no
file of theirs: its zones are a new test-only package, the six
packages' test helpers, the manifest's rows and two docs pages, in
their turn.

## 1. Context: what exists, verified in the tree at `feaa1b69`

(Read, not run: the box is under a measurement. Every count below is
a grep over test sources; the method is named where it matters.)

### 1.1 The open-and-migrate path production uses

`db.Open(ctx, "sqlite://<path>")` (`internal/db/db.go:131`) opens a
SQLite file through `openSQLite` (`db.go:146`): the DSN carries the
pragmas of the discipline (`journal_mode(WAL)`, `busy_timeout(30000)`,
`foreign_keys(ON)`, `synchronous(NORMAL)`, `auto_vacuum(INCREMENTAL)`,
`journal_size_limit`, `cache_size`, `mmap_size`), the write pool takes
the lock at BEGIN (`_txlock=immediate`) and is one connection, the
read pool eight. `(*DB).Migrate` (`db.go:258`) builds the goose
provider over the embedded set through `migrations(d.Dialect)` and
runs `provider.Up(ctx)`; then three resumable backfill passes
(storage v2, message search, the numeric property projection), each a
no-op on a fresh file; then the one-time `auto_vacuum` probe, which a
fresh file (the flag is set at creation) skips in one pragma read.
`db.MigrationsFS(dialect)` (`db.go:51`) is the exported form of the
set for out-of-package callers: it hides the other engine's split
twins. `LatestEmbeddedMigration` (`db.go:361`) is the largest number
in the set. THE TEMPLATE IS BUILT BY THIS PATH AND NOTHING ELSE
(section 5).

### 1.2 The migrations set

`internal/db/migrations/*.sql`, embedded by `//go:embed migrations/*.sql`
(`db.go:44`): 62 files at `feaa1b69`, versions 00001 to 00059, nine
dialect-split pairs (00043, 00044, 00045, 00049, 00050, 00055, 00057,
00058, 00059: a `.sqlite.sql` and a `.postgres.sql` twin), the rest
shared portable SQL (AGENTS.md rule 4: raw portable SQL and sqlc
migrations only; a new column ships as a new migration; no ORM). THE
SET SEEDS ROWS OF ITS OWN: `00001_core.sql` inserts the default org
(`org_00000000000000000000000001`), and several later files carry
INSERT statements (backfill-shaped, or seed). So "a fresh database" is never a
database without rows: it is AS A FRESH `Migrate` LEAVES IT, the
schema plus the migrations' own rows. The template's contract is
worded that way (section 6). This change adds, edits and removes no
migration.

### 1.3 The packages' fixtures

The lane gate cut six packages at 20 m (`$TMPDIR/ats-gates-check.log`:
auth 1200.228 s, db 1200.375 s, ingest 1200.234 s, ops 1201.517 s,
query 1200.587 s, triage 1204.216 s). Each opens a database in a test
through its own helpers, on a fresh file under `t.TempDir()`, then
`Migrate`. The roots per package (a root is a helper whose body calls
`db.Open` and `Migrate`; every other helper reaches a root), the
inline sites (a test that opens and migrates in its own body), and
the counts (test functions whose body calls a root, a helper reaching
one, or `db.Open` directly: a grep over test bodies, so a test that
reaches a database only through a helper the grep does not know is
counted as not reaching one; the numbers are a floor):

| Package | Files | Tests | `t.Parallel()` | Roots (file:line of the func) | Inline sites | Tests reaching a database |
| --- | --- | --- | --- | --- | --- | --- |
| triage | 63 | 366 | 0 | `newConsumerEnv` `consumer_test.go:23`; `newDefectsEnv` `defects_test.go:29`; `newStampEnv` `ingest_stamp_test.go:46` | `TestFingerprintBackfillGatesSQLite` `fingerprint_backfill_test.go:187` | 273 |
| auth | 23 | 130 | 0 | `testDB` `store_test.go:14` | none | 75 |
| ingest | 41 | 191 | 0 | `newBareService` `service_test.go:27`; `newTransformService` `transform_tx_test.go:26`; `metricsService` `metrics_commit_test.go:30`; `ingestWorld` `profile_harness_test.go:276`; `busyRetryDBs` `busy_retry_test.go:61` | `busy_attachment_test.go:51`; `busy_retry_test.go:176`; `transform_tx_test.go:79`; `commit_probe_test.go:133` (env-gated); `owner_shape_seed_test.go:97` (env-gated) | 151 |
| db | 19 | 64 | 0 | `newAnalyticsTestDB` `analytics_test.go:19`; `newMilestoneTestDB` `milestones_test.go:18`; `busyTestDB` `busy_test.go:79` (all three the production path); `runTenancySchemaGates` `orgs_stamp_test.go:328` (migrates the file its caller opened; its Postgres caller at `:518` shares it); `newMigratedDB` `upgrade_00059_test.go:90` (goose direct, for walks) | `db_test.go:71` (`TestFinishJobOwnerGuard`); `backfill_messages_test.go:29`, `:118`; `storage_v2_test.go:43`, `:121`, `:200`, `:273`; `TestDefectsAttachCostSQLite` `defects_attach_cost_test.go:311`; `TestSQLiteBINARYOrderingForIDs` `orgs_stamp_test.go:463`, `TestTenancySchemaGatesSQLite` `:505` (through `runTenancySchemaGates`), `TestDefaultOrgIDMatchesMigrationLiteral` `:575`; and the exception files (below) | 46 |
| query | 42 | 213 | 178 | `newReqTestService` `requirements_test.go:17`; `newMstTestService` `milestones_test.go:21`; `newCountingService` `querycount_test.go:184`; `bootPropStack` `props_num_test.go:33`; `bootWritePathStack` `tree_cache_writepaths_test.go:28` | `failures_census_plan_test.go:136`; `readpaths_baseline_test.go:331`; `tree_cache_quota_test.go:44` | 154 |
| ops | 20 | 118 | 0 | `newAnalyticsJobDB` `analytics_test.go:21`; `openOpsDB` `jobs_test.go:22`; `busyPair` `jobs_busy_test.go:26` | `usage_perf_test.go:101`, `:206`; `usage_rollup_test.go:33`, `:55`, `:129`, `:182`; `usage_wire_contract_test.go:73` | 99 |

The derived helpers, for the zone maps: triage's `newMatchEnv`
(`matcher_test.go:26`) and `newKnobsEnv` (`matcher_knobs_test.go:22`)
reach `newConsumerEnv`; `newTypedEnv` (`typed_fingerprints_test.go:22`),
`newCatEnv` (`categories_test.go:27`) and `newBfEnv`
(`fingerprint_backfill_test.go:34`) reach `newMatchEnv`;
`newDPolicyEnv`, `newSVEnv`, `newRunScopeEnv` reach `newKnobsEnv`;
`newACLEnv`, `newParkEnv`, `newSeedEnv` reach `newTypedEnv`;
`newJSSvcEnv` reaches `newACLEnv`. Auth's `mwEnv`
(`middleware_test.go:18`), `newRSEnv` (`oidc_rs_test.go:338`) and
`newBearerTestEnv` (`sessions_bearer_test.go:32`) reach `testDB`.
Ingest's `newHideEnv` (`hide_test.go:35`) and `blobPlaneLanded`
(`resume_attachment_test.go:31`) reach `newBareService`. Query's
`badgeEnv`, `newDashTestService`, `hidEnv`, `newSettingsTestService`,
`cmpSeed`, `paramsSeed`, `ftsSeedService`, `dgSeed` reach
`newReqTestService`; `newMatrixService` reaches `newMstTestService`;
`seedTreeCacheWorld` reaches `newSettingsTestService`. Ops's `newGCEnv`
(`gc_test.go:32`), `newQuotaEnv` (`quota_test.go:36`) and
`newTestRefresher` (`usage_refresh_test.go:118`) reach `openOpsDB`.
A derived helper needs no edit: it follows its root.

THE EXCEPTIONS, which are not this fixture's to route: four classes,
each named in its lane's zone (section 10), and a lane routes none of
them. AN INTERNAL TEST OF `internal/db`: Go refuses an internal test
file's import of a package that imports the package under test
(`import cycle not allowed in test`), and the helper imports
`internal/db` by R-T3, so a `package db` file cannot reach the
template and keeps its fresh migration; the class is `internal/db`'s
alone, no product file of it importing any other lane package.
A MIGRATION-PATH test's SUBJECT is the migration path itself: it
needs the path, not a copy of its result. A NO-SCHEMA test opens a file
to test the pool or the one-shot pass, and migrates nothing, or
migrates as its subject. A BASELINE-COPY test opens a copy of an
owner-shape specimen, the strategy's own resource class (the baseline
copy its resource table names as the file an integration test owns,
`docs-site/docs/developers/test-strategy.md:61`): its rows are the
test's subject, and a template's empty schema in their place would be
a different test. In db, MIGRATION-PATH: `TestMigrateSQLite`
(`db_test.go:13`, migrate twice), `TestRequirementSourcesFreshInstall00025`
(`upgrade_00025_test.go:31`), `TestMigrateSpecimenCopy`
(`migrate_specimen_test.go:14`), the `upgrade_00055/00057/00058/00059`
families (pre-states stamped by hand, mid-file crash resumes, down
walks; their openers `buildOldShapeDB` `upgrade_00055_test.go:529`,
`freshMigrateTo` `:754` and `newMigratedDB` `upgrade_00059_test.go:90`),
`TestMigrationUpDownUpCycle` (`orgs_stamp_test.go:637`, a goose
`DownTo(0)` walk), and the index tests' `provider.DownTo` walks
(`readpaths_index_test.go:71`, `upload_registry_index_test.go:125`);
NO-SCHEMA: `TestWritePoolIsSerialized` (`db_test.go:51`, a pool test);
BASELINE-COPY: `TestSpecimenStorageV2Evidence`
(`specimen_v2_evidence_test.go:108`) and `TestSpecimenMessageSearchEvidence`
(`specimen_message_evidence_test.go:23`), both env-gated by
`TESTORAMA_SPECIMEN_COPY` (they open a specimen copy and migrate it).
In ops, NO-SCHEMA: `sqlitePassDB` (`oneshot_test.go:25`) opens WITHOUT
migrating because its test's subject is the one-shot pass that
migrates; BASELINE-COPY: `TestUsageSpecimenBudgets`
(`usage_rollup_test.go:255`, its open at `:265`), env-gated by
`TESTORAMA_USAGE_SPECIMEN`: it copies the owner-shape specimen into its
`t.TempDir()` and opens it, migrating nothing. Routing it would
replace the owner-shape database with an empty template, and the suite
would stay green because the test skips when the variable is unset: an
error no run would show.

THE POSTGRES SUITES: the `*_postgres_test.go` twins and the Postgres
halves beside SQLite ones (triage's
`TestFingerprintBackfillGatesPostgres`, `fingerprint_backfill_test.go:202`;
db's six files; query's three `*_postgres_test.go` files and the
Postgres test of `fts_dialect_test.go`; ops's `gc_postgres_test.go` and the
`:99` half of `oneshot_test.go`) start a container through
testcontainers and `t.Skipf` with a note when docker is unavailable;
`internal/server/it_postgres_rebind_sweep_test.go` is a static sweep
that opens no database. None is env-gated by a variable; all are out
of scope (section 13).

### 1.4 The test-only directory and its guard

`internal/testutil/` holds `wait` (the one wait helper, ruling R13)
and nothing else. `internal/testutil/wait/zone_test.go` is the zone H
guard: `TestZoneHNoProductFileImportsTestutil` walks every non-test Go
file under `cmd/` and `internal/` (parsed, imports only) and refuses
an import of anything under `internal/testutil`, and reads `go list
-deps` of the three product binaries to refuse the package in the
product closure; it skips the files under `internal/testutil` itself
("a helper may use a sibling"). A new package under the directory is
covered by the guard with no change to it.

### 1.5 The two manifests and the readings behind them

`scripts/test-serial.txt` (Tier 1; the test strategy's ruling R2)
names `internal/auth` (`:50`) and `internal/ingest` (`:57`) as COST
rows: "Every test migrates a fresh SQLite database", and "The real
fix, a once-migrated template database copied per test". The
sweep's ceiling there is 10 m without `-race`; a row leaves when the
change that makes it hold shows it green in the parallel sweep under
the rig.

`scripts/test-heavy.txt` (the race batteries; the sibling's ruling
R-S3) carries the five rows the sibling's task 4 founded (triage 45m,
auth 25m, ingest 25m, ops 25m, query 25m; db is not a row, the
sibling's design 4.4), each with its reading and its owner. Its law,
in its header: the list only shrinks; "a row is
removed by the change that makes the package finish under 20 m at
RACE_P on a quiet box with the slot held"; "The owner of the list is
add-db-template-fixture, the once-migrated template database copied
per test, which empties it." Its guards (an entry naming no directory,
an entry without its reason, an entry the sweep does not run, a
duplicate, a ceiling not of the shape, a ceiling at or under 1200 s)
fail the battery before any test runs.

The test strategy's 3.7 reading is this change's BEFORE for triage:
36.3 minutes under `-race` on a quiet box, 366 tests green; under the
rig 51 of 366 finish in 20 m; the fixture at 4.6 to 5.8 s per test is
56 percent (210 tests in the 5 to 6.5 s cluster). For query no
alone reading exists yet, and auth, ingest and ops were read by the
sibling's evidence leg (section 8); their before readings are this
change's tasks.

## 2. The mechanism: the template's lifecycle per binary (RULING R-T1)

ONE TEMPLATE PER TEST BINARY, NEVER ACROSS RUNS. The first test in a
binary to ask for a database builds the template; every test in that
binary, including the first, receives a copy. The template is not
cached under `$TMPDIR` or anywhere another binary or another run
reads it. WHY: a test may use only resources it owns (test-strategy,
"An integration test boots its own world": a temp directory it
created); a template left for the next run is a sibling's state, the
class of dependency the strategy forbids, and a stale one is the
defect the digest (section 3) exists to make impossible. The price is
one migration per binary per run, about 5 s under `-race`: for the six
packages about half a minute in a battery, against the minutes each
package saves. The saving a cross-run cache would add is not worth a
shared state.

THE LIFECYCLE, in order:

1. ASK. A test asks through `dbtemplate.Copy(t, dir, name)`, which
   returns the path of a file `dir/name` holding a byte-identical copy
   of the template, and the test opens it as it opened its fresh file
   before: `db.Open(ctx, "sqlite://"+path)`, no `Migrate`. The helper
   never opens a database for the test and never hands out the
   template's own path: `db.Open` stays the one way a database is
   opened (section 5). THE ASK FAILS WHEN `dir/name` EXISTS: `Copy`
   fails the test naming the path and writes nothing over it, so a
   helper ever routed onto a restart path (a test that opens its file
   again after a restart) fails loudly instead of resetting the test's
   state to an empty copy.
2. SWEEP, LOCK, BUILD, ONCE. Under a `sync.Once`, in this order:
   - THE SWEEP OF DEAD OWNERS' ROOTS, first: every directory under the
     temp root named `testorama-dbtemplate-*` whose `owner` lock the
     helper takes is removed (no process holds it: the binary that made
     it is gone, by any exit, a timeout's panic or a SIGKILL included),
     and so is one with no `owner` file once its mtime is over a minute
     old (never locked: made by hand; a younger one is a root a binary
     is making, its lock not yet taken, and is left). A root whose lock
     is held is a live binary's and is left, whatever its age (section
     7).
   - THE ROOT AND ITS LOCK: the root is created, `os.MkdirTemp("",
     "testorama-dbtemplate-")`, and recorded in a package variable
     BEFORE the first fallible step after it (law L5's letter for the
     e2e build directory); `<root>/owner` is opened without truncation,
     `flock`ed exclusively without waiting (a root just made has no
     rival; a lock that does not take fails the build naming the root)
     and the binary's pid is written into it, one line. The descriptor
     is never closed: the lock is held for the process's life and frees
     when the binary ends, by any path, SIGKILL included (R14's shape,
     the race slot's, `justfile:377`; the docs lock's letter,
     `justfile:1090`). The lock guards no build: the once does. It is
     the OWNERSHIP fact the sweep reads.
   - THE BUILD: the digest of the migrations set (section 3) is
     computed; the template is built at `<root>/template-<digest>.sqlite3`
     by `db.Open` on that path and `(*DB).Migrate(ctx)`, the
     production path with its DSN and its passes, the context
     `context.Background()` and never the first asking test's (a test's
     context ends with its test; the template serves every test in the
     binary); the build line `dbtemplate: root <root> pid <pid>` is
     printed once, the pid the oracle O5 counts by; then
     `PRAGMA wal_checkpoint(TRUNCATE)` on the write pool and `Close()`;
     then the helper checks that no `-wal` and no `-shm` file remains
     beside the template (the last connection's close folds the WAL
     into the file and removes the two; if one remains the helper fails
     the build naming it, since a template copied without its WAL would
     be a torn schema); then the file is made read-only (`0o444`) as
     defence in depth, so nothing opened by path can write into it. A
     failed build's error is recorded in a package variable: every test
     that asks fails naming it; an empty or partial template is never
     served.
3. COPY, PER TEST. `Copy` waits for the once, fails on a recorded
   build error, refuses a `dir/name` that exists (step 1), copies the
   template's bytes into `dir/name` with mode `0o644` (the copy is
   writable: the test writes to it), checks the copy's size against
   the template's and fails naming both on a mismatch, and returns the
   path. The copy lives under the test's own directory (today
   `t.TempDir()`), which the testing package removes.
4. REMOVE, AT EXIT. The routed package's `TestMain` calls
   `dbtemplate.Remove()` after `m.Run()` and before `os.Exit` (section
   7); `Remove()` removes the binary's own root and no other.

WHAT A TEST THAT NEEDS "AN EMPTY DATABASE" ASKS FOR: a copy. The copy
is as a fresh `Migrate` leaves a file (section 1.2): the schema and
the migrations' own rows, and no row any test wrote (section 6). A
test that needs a file with NO schema (the pool test), a pre-state of
the migrations (an upgrade test) or a copy of an owner-shape specimen
(a baseline-copy test) is not asking for the template: it opens its
own file as today and is named in its lane's zone.

## 3. The invalidation law: the digest is the key (RULING R-T2)

THE KEY is the SHA-256 of the SQLite-visible migrations set: for each
file `db.MigrationsFS(db.DialectSQLite)` lists, in sorted name order,
the name, the byte length and the bytes are fed to the hash; the hex
digest is the template's name (`template-<digest>.sqlite3`). A
migration added, a migration renamed, a migration edited: each
changes the digest, so each means a NEW template, never a reused one.
A `.postgres.sql` twin's edit does not change it (the twin is hidden
from the SQLite set and does not change a SQLite database). The set
is read through the exported accessor, so the key covers exactly what
`Migrate` will run.

WHY A DIGEST AND NOT A NUMBER. `LatestEmbeddedMigration()` changes
when a migration is added, and not when one is edited or renamed: a
key that is the number alone reads two different sets as one. Within
one binary the embedded set cannot change, so the digest's work is
the LAW and its ORACLE: the key is proven to differ for two sets that
differ, and nothing keyed by less (a version number, a file count, a
package name, a path) can stand in for it. THE KEY IS THE ORACLE, SO
THE MUTANT IS PROVEN ON THE KEY (law L4): the key function takes the
set as an `fs.FS` (`db.MigrationsFS` returns one, `db.go:51`; a
`fstest.MapFS` is one), and a unit test feeds it two sets that differ
in ONE existing file's bytes, then in a file's name (a rename), then
in an added file, asserting each key differs from the first set's.
THE NAMED MUTANT, a key that returns `LatestEmbeddedMigration()` alone,
reads EQUAL on the edit and on the rename (red, in tree,
deterministic) and differs on the added file alone. WHY NOT THE COPY:
under R-T1 there is no cross-run template to reuse; a scratch binary
embeds the edited migration and builds from it, so the mutant's copy
is a correct one and no copy can go red against it. THE SCRATCH COPY
(a `git archive` of HEAD under `$TMPDIR/dbt-mut-<sha>`, never a probe
in the shared tree) stays for the two readings that need a real
build: a scratch migration `00060_scratch.sql` added changes the
digest, and a copy's `sqlite_master` lists the scratch table (section
11, O1); and the build that fails loudly (O8).

## 4. The concurrency law

`t.Parallel()` tests copying one template: ONE migrate, N copies. The
build is guarded by `sync.Once`; a caller that arrives while the build
runs waits (the once blocks until the first call returns) and copies
after. The template file is read concurrently by the copies (read-only
access to a `0o444` file is safe), and every copy is written to the
caller's own path: no copy sees another's bytes. The only shared state
is three package variables (the root, the build's error, the once's
done fact) and the owner lock's descriptor, all written inside the
once and read after it: the once establishes the happens-before edge,
and `-race` is the oracle (O4:
many goroutines, one build, no report). No lock guards the build: a
process is the template's whole world (R-T1), and two different
binaries own two roots; the one file lock, the `owner` lock of section
2, guards nothing and is the ownership fact the sweep reads.

QUERY IS THE PARALLEL PACKAGE (178 `t.Parallel()` calls in 213 tests):
it is the oracle's home. Its tests will copy the template from many
goroutines at once on every run; a race there is red on the next
`just check` and names itself.

## 5. The portability law: the production path builds the template (RULING R-T3)

THE TEMPLATE IS PRODUCED BY `db.Open` AND `(*DB).Migrate`, THE PATH
PRODUCTION USES, AND BY NOTHING ELSE. The helper imports
`internal/db` and calls the two; it runs no SQL of its own, holds no
copy of the migration list, calls no goose function, and would refuse
to know a table's name. WHY: a second copy of the migrate logic is a
second thing to keep true to the first (the pruned-column class of
bug, in a fixture); a template built any other way is not what
production would have built, and the tests would run against a schema
nobody ships. AGENTS.md rule 4 stands untouched: the migrations stay
raw portable SQL under sqlc, a new column ships as a new migration,
and no ORM enters: this change writes no SQL at all. The copy is
opened by `db.Open` with the production DSN, so the copy's pragmas
(busy timeout, foreign keys, the immediate BEGIN) are the production
ones, and the file-level ones (the WAL flag, `auto_vacuum`, the page
size, the encoding) travel in the file's header with the bytes.

THE STATIC PIN: the helper's zone test reads its own package's
non-test sources and refuses the token `goose.` and any statement of
its own (the helper's only SQL is the one checkpoint pragma, named in
the test's allowlist); the zone H guard (section 1.4) refuses the
helper in any product file.

## 6. The copy's contract

- A COPY IS WHAT A FRESH `Migrate` LEAVES: the schema, the
  migrations' own rows (the default org of `00001_core.sql`), the
  goose version table at the top, and no row a test wrote. ORACLE
  (O3, O6): a copy's `sqlite_master` rows (type, name, table, SQL),
  sorted, and its `goose_db_version` rows (version, applied), sorted,
  equal a fresh migration's built in the same test; its file-level
  pragmas equal the fresh file's; its row counts in the seeded tables
  equal the fresh file's.
- A TEST THAT NEEDS SEED ROWS SEEDS THEM AFTER THE COPY, into its own
  copy, as it does today after its fresh migration (`newDefectsEnv`
  inserts its two projects after the open; the query helpers insert
  their projects and runs; the ops tests their jobs). The template is
  NEVER written to after its build: not by the helper (it opens the
  template only to build it, then closes it), not by a test (the file
  is `0o444` and its path is not exported). A row written to one copy
  is absent from the next copy (O6): the isolation every test had
  with its fresh file, kept.
- A TEST THAT OPENS A SECOND CONNECTION ON THE FILE (the ingest
  foreign-writer shape, `busy_attachment_test.go:59`,
  `busy_retry_test.go`, the ops `busyPair`; the db `busy_test.go`'s
  foreign writer is `package db`, INTERNAL-TEST and never routed, design
  10) opens it on the copy's path, as it opened it on its fresh file's:
  `Copy` returns the path, the test owns it.
- A TEST THAT NEEDS THE PATH WITHOUT A NAME OF ITS OWN passes any
  name; the helper does not care. The copy's `-wal` and `-shm` files
  are created beside it by the first open (the copy's header says
  WAL), under the test's directory, and go with it.

## 7. The removal (law L5: fixtures own their resources)

A fixture that creates a directory records it before the first
fallible step and removes it on every exit path of the package. The
template's root is created by the helper and recorded before the
build. Its removal has TWO AGENTS, because `m.Run()` does not return
on every exit.

THE BINARY'S OWN REMOVAL is the ROUTED PACKAGE's `TestMain`'s call,
after `m.Run()` and before `os.Exit`, in the e2e harness's shape
(`cmd/testorama/sandbox_worker_e2e_test.go:64`): `code := m.Run()`;
`Remove()`'s error is printed to stderr and turns a zero code into
one (a leak of this binary's own directory is its failure, not a
warning); `os.Exit(code)`. Triage's `TestMain`
(`plugindetector_main_test.go:28`, the plugin binary's directory)
gains the call beside its own removal; a package without a `TestMain`
(auth, ingest, db, query, ops today) gains one in a new `*_test.go`
file whose only business is the removal. `Remove()` before any build,
and twice, is a no-op; it removes the binary's own root and no other.

THE EXIT THE BINARY CANNOT RUN: a `go test -timeout` panic dies in the
alarm goroutine, `m.Run()` never returns, and the removal never runs.
The precedent this section cites says so itself
(`sandbox_worker_e2e_test.go:61`: "a SIGKILL (the harness's test
timeout) can run nothing, and that is the one exit no code can clean
up after"), so a promise that the root is gone after "a test's
timeout" would be false on this design's own mechanism. That exit is
the COMMON one of this change, not a corner: the six packages are the
ones the sweep cuts at 20 m today. So a root outlives such a binary,
and the second agent removes it.

THE NEXT BUILD'S SWEEP OF DEAD OWNERS' ROOTS. Every root carries its
maker's pid in `<root>/owner` and the maker's `flock` on that file for
the maker's life (section 2, step 2). At each build, before its own
root is made, the helper lists the temp root for
`testorama-dbtemplate-*` directories and removes every one whose lock
it takes (the maker is gone: any exit, the timeout's panic and a
SIGKILL included, since a flock frees with its process) and every one
with no `owner` file whose mtime is over a minute old (never locked:
made by hand; a younger one is being made and is left). A root whose
lock is held is a live binary's and is left, whatever its age. The
shape is the committed-tree battery's clone sweep (`_battery-docs-sweep`,
`justfile:2079`: the lock is the ownership fact, a held lock is never
swept, and the age is a second condition). No build sweeps a live
root, and no dead root outlives the next build on the machine.

ORACLE (O5), BY PID. A count of every `testorama-dbtemplate-*`
directory under `$TMPDIR` is ambiguous: `$TMPDIR` is every worktree's
root on the machine (`justfile:6`), and another worktree's binary
makes a root of its own at any moment. So the count is THIS RUN'S
roots by their recorded pid (the build line names it, section 2):
after a routed package's run that ended by its own exit, no root
under the temp root names the run's pid in its `owner` file; after a
run that ended by a timeout, the root naming it stands until the next
build, which removes it; after `Remove()` the binary's own root is
gone (a stat fails). The e2e build-directory oracle's shape (task
4.2's), read by pid.

WHY NOT THE testing PACKAGE'S OWN REMOVAL: `t.TempDir()` is the
TEST's directory and goes with the test, while the template must
outlive the first test that asked (a parallel test may copy long
after it ended). Go has one hook at a binary's exit, and it is
`TestMain`.

## 8. The measurement (RULING R-T4): the two readings, and lane 3's admission

The box does not go quiet on its own; the master schedules every
reading (the sibling's rule). A reading taken outside the promise's
conditions is repeated and both its probe readings named, never
argued with (the sibling's design 5).

THE ALONE READING (before and after, per package): the package alone
at `-race -count=1`, through `just testf '.' './internal/<pkg> -v'
<ceiling>` (the package argument carries `-v`, the recipe's own
documented route for a flag it does not set), inside a race slot taken
the way the batteries take it (an `flock` on
`$TMPDIR/testorama-race-slot.<n>` with the pid written into it, held
for the reading's life and released after), so no battery starts
beside the reading; the log under `$TMPDIR` with the prefix `dbt-`,
its first line the box's CPU busy percent over 200 ms of `/proc/stat`
BEFORE the run and its last line the same AFTER it, the kernel's load
average beside each as information. THE QUIET FACT IS THE PROBE, NOT
THE LOAD AVERAGE (R6 as finally ruled: a measurement that needs a quiet
box states its precondition as a probe's refusal, the strategy page's
section 'The scale family's quiet precondition' (`test-strategy.md:638`
at HEAD). The load average lags a rig by a minute, the ruling the
strategy's task 3.8 recorded when it chose the probe independent of the
path under test, read before the leg and again after it
(`openspec/changes/archive/2026-11-29-add-test-strategy/tasks.md:520`).
The house's probe is `cpuBusy()` of `cmd/testorama-srv/startup_test.go:163`
over `quietWindow`, 200 ms (`:153`), the form the rig's report line
takes at `scripts/stress-run.sh:109`, read on both sides of a leg as
`internal/query/fts_test.go:521` and `:534` read it. THE THRESHOLD IS
THE HOUSE'S: a reading whose busy percent on EITHER side is above
`srvStartupQuietBusy` (50, half the CPUs, `startup_test.go:104`) is
repeated, both readings named in the note, never argued with. THE
3.7 METHOD reads it: every test's time from its `--- PASS` line, the
histogram, the CLUSTER of tests whose time sits in the migration's
band (4.6 to 5.8 s at HEAD), and the fixture's SHARE: the cluster's
tests times the cluster's mean time, over the package's wall time.
Before: the cluster and the share (triage's is 3.7's: 210 tests, 56
percent). After: the cluster gone (each test at its own cost), the
wall time, the share.

THE CEILINGS, EACH A MULTIPLE OF A MEASURED QUIET TIME (law L3):
triage's before reading runs under 60 m, 1.65x its measured 36.3 min
(3.7's reading); its after reading and its suite's green run under
45 m, the manifest's own margin for the package (36 min times 1.25,
`scripts/test-heavy.txt`'s example row), which the expected 22 min
sits under at about half. The sibling's evidence leg read auth 13.9
min, ingest 15.2 min and ops 12.7 min alone, db's quiet sweep 876 s
and no query reading (`$TMPDIR/frb-quiet.log`, the manifest's rows);
this change's own before reading, with its probe lines, stays the
basis of each after reading's ceiling, 1.25x once written in the note,
60 m until then: the suite's green run takes 60 m until the note is
written, never 30 m, a ceiling that is a multiple of nothing being no
margin.

THE LEAVING READING (per package, once): the manifest's own letter
for a row's removal: the package finishing under 20 m at `RACE_P` on a
quiet box with the slot held. It is taken in the SWEEP, where the
package will live once its row is gone: in a committed-tree clone at
the lane's sha whose manifest carries the lane's rows removed (the
master's edit, uncommitted in the clone, exactly what will land),
`RACE_P=<the measured default> just _test-tier2` with the second slot
held by a real second battery started first in another clone at the
same sha (the sibling's design 2, step 1 (b); the proof is the two
take lines at the same sha). The package's `ok` line with its time
under 1200 s is the reading; one run serves both packages of a lane
pair. The rule's line is in the log after the take. THE READING
HOLDS BOTH SLOTS, the battery's and its holder's, and its log carries
the same probe lines before and after: so no vitest lane, no
Playwright lane and no other reading runs beside it (a leaving
reading beside a web lane is a saturated box, not the promise's), and
the alone readings want the quiet box for the same reason. IT WAITED
FOR THE SIBLING, which has landed (`RACE_P` measured at 5,
`justfile:361`; the heavy step; five rows founded): step (d) is open
to every lane from its start, and db, which has no row, has no leaving
reading. A package the sibling did not found a row for has
no leaving reading, nothing being there to remove, and its after
reading closes its task (design 10).

LANE 3 IS ADMITTED BY ITS BEFORE READING. The advice: "Measure them
like task 3.7 did before adding them to the template lanes." So lane
3's first task is the three before readings, and its bar is stated
BEFORE them: a package is ROUTED when the migration cluster's share of
its quiet wall time is a tenth or more; a package below a tenth is
RECORDED with its table and NOT ROUTED (the template would cut
nothing a next reading could tell, and the lane does not edit a
helper for a rounding), and its table goes to the owner as the
advice's "what would change my mind" if the package is cut at 20 m:
then its cost is its own fixture's, a change of its own. THE SHARE
IS COUNTED OVER THE TESTS THE LANE CAN ROUTE: a package's routable
share is the cluster's routable tests times the cluster's mean, over
the wall time, and that is the share the bar reads, since an
unroutable test's migration is cut by nothing this change does. Db's
routable set is four tests of its forty-six (design 10, the cycle's
ruling), so its table names both numbers, the cluster's share and the
routable share. Auth and
ingest (lane 2) are routed without a bar: the serial manifest already
names the fixture as their cost. Triage (lane 1) is routed on 3.7's
reading.

WHY A TENTH: the advice's own threshold is a reading that NAMES the
cost; a share under a tenth is a cost a reading cannot separate from
the run-to-run variation of a package under the detector, so a routing
below it could not be proven by its after reading (law L4: an oracle
that cannot fail is not one). The bar is a ruling for the review.

## 9. The manifest's law (RULING R-T5: one writer) and the sharding's place

THE LIST ONLY SHRINKS (the sibling's design 4.4 and the file's
header). This change removes rows and adds none; a ceiling is never
raised; a row cut at its ceiling is a budget defect under the load
contract, never a higher ceiling. THE FILE HAS ONE WRITER: the
master. Three lanes removing three rows from one file is three owners
of a shared file (AGENTS.md rule 3), so a lane records its leaving
reading in its task's note and touches no manifest; at the lane's
landing the master removes the rows whose readings exist (the strict
pathspec carries the manifest edit), and the committed-tree battery
(`just check committed-full`) shows each removed package's `ok` line
in the sweep: the proof on the committed tree. A row whose leaving
reading is owed (the box not quiet in the lane's window) stays, and
the task says so; the master re-schedules.

TRIAGE'S SHARDING IS A CHANGE OF ITS OWN, NEVER A TASK OF THIS CHANGE.
The advice's expectation (36 minutes minus about 14 leaves about 22)
says the package will not fit on the template alone. This change's
task 3 is THE READING THAT DECIDES: triage's leaving reading against
20 m at `RACE_P` (section 8), BLOCKED on that reading, editing
nothing. When the reading shows the package UNDER 20 m, task 3 closes
with the reading and nothing is sharded. When it shows it OVER, the
master opens the sharding change, named in the proposal's Follow-ups
with its zone: the justfile, the sweep's list and a sharded step
shaped like the server battery's (`go test -list` dealt round-robin
into shard processes, each under its own ceiling, inside the slot,
the profiles merged; with the template, each shard binary builds its
own template: one migration per shard), with `ci-release` MODIFIED
"The heavy-package manifest" (a package that leaves the sweep for its
own sharded step, as `internal/server` did, its row removed because
the sweep no longer runs it; the guard "an entry the sweep does not
run" then enforces what the delta states). That change's first act is
its delta, reviewed before any code (the pipeline law), and it lands
after `fix-race-battery-shape`, the justfile's owner. The sharding is
never decided in a lane, and this change edits no justfile line (the
proposal's Impact, true of every task).

## 10. The lanes and their zones (one owner per file)

THE ORDER (the advice): lanes 1 and 2 run together, two at a time;
lane 3 starts when one of them has landed; its readings come first.
THE ORDER AGAINST THE SIBLING (`fix-race-battery-shape`, the
justfile's owner, landed): steps (a) to (c) of each lane (the before
reading, the routing, the after reading) may run before the sibling
landed, and it has; they
need `just testf`, a hand-taken slot and a quiet box, none of which
the sibling edits. Step (d), the leaving reading, and the master's
manifest edits waited for it; it has landed, so (d) is open (design
8: the measured `RACE_P`, the heavy step and the founded rows). A
package the sibling did not found a row for has no leaving reading,
and its after reading closes its task. Every reading wants a quiet
box: a leaving reading holds both slots, the battery's and its
holder's, so no vitest lane and no Playwright lane runs beside any
reading. THE LINT LANES: the lint debt's zones Z4
(`internal/query`, `internal/snapshot`), Z5 (`internal/triage`,
`internal/importfmt`) and Z7 (the rest: auth, ops and db among them;
the advice's LINT (d)) cover these packages' test files, so a lint
lane takes none of the files this section names while its lane is
open, and the master schedules the two never on one file. Every
lane's zone is `*_test.go` files of its packages, plus the one new
`TestMain` file per package that lacks one. NEVER a product file,
never a migration, never the justfile, never a manifest, never a docs
page (the docs are one task, after the lanes; the manifest is the
master's).

- ZONE H, the helper (task 1): `internal/testutil/dbtemplate/`
  (new: the package, its unit tests, its zone test).
- ZONE T, lane 1, triage (task 2): `internal/triage/consumer_test.go`
  (`newConsumerEnv`), `defects_test.go` (`newDefectsEnv`),
  `ingest_stamp_test.go` (`newStampEnv`),
  `fingerprint_backfill_test.go` (the SQLite test at `:187` only; its
  Postgres twin at `:202` is untouched), `plugindetector_main_test.go`
  (the `TestMain` at `:28` gains the removal). The twelve derived helpers
  follow their roots and are not edited.
- ZONE A, lane 2, auth (task 4): `internal/auth/store_test.go`
  (`testDB`) and a new `dbtemplate_main_test.go` (the `TestMain`).
  `mwEnv`, `newRSEnv` and `newBearerTestEnv` follow `testDB`.
  `lint_resources_z7_internal_test.go` (`z7DB` at `:147`; `5fbabdcc`, after
  this design's tree: a plain fresh migration feeding two tests, routed by the
  fix round of the code review) and `context_detach_test.go`
  (`openRecordedDB` at `:99`; `1612477d`, after it too: the same shape, its
  recorded pool rebuilt over the path, feeding six tests; the second fix round).
- ZONE I, lane 2, ingest (task 4): `service_test.go`
  (`newBareService`), `transform_tx_test.go` (`newTransformService`
  and the inline test at `:79`), `metrics_commit_test.go`
  (`metricsService`), `profile_harness_test.go` (`ingestWorld`),
  `busy_retry_test.go` (`busyRetryDBs` and the inline test at `:176`),
  `busy_attachment_test.go` (the inline test at `:51`),
  `commit_probe_test.go` (the inline probe at `:133`: a plain fresh
  migration, env-gated; routed, since it is the same shape) and a new
  `lint_resources_z7_internal_test.go` (`z7DB` at `:144`, through `z7Service`
  three tests; `5fbabdcc`: the same shape, routed by the fix round).
  `dbtemplate_main_test.go`. NOT `owner_shape_seed_test.go`: the
  evidence seeder writes the database the owner asked for, into the
  owner's directory; that database is the product of the test, not a
  fixture.
- ZONE D, db, lane 3 (task 5), admitted by its reading. ROUTED, one
  helper and four tests, all in its `package db_test` files:
  `orgs_stamp_test.go` (`runTenancySchemaGates` at `:328`, whose
  `Migrate` stays for its Postgres caller at `:518`;
  `TestSQLiteBINARYOrderingForIDs` at `:463`;
  `TestTenancySchemaGatesSQLite` at `:505`, which opens its file at
  `:507` and reaches the migration through that root; and
  `TestDefaultOrgIDMatchesMigrationLiteral` at `:575`),
  `defects_attach_cost_test.go` (`TestDefectsAttachCostSQLite` at
  `:311`; its Postgres twin at `:328` untouched), and a
  `dbtemplate_main_test.go` (`TestMain`, `package db_test`: a `package db`
  file cannot import the helper). NOT ROUTED, the exceptions by
  class. INTERNAL-TEST (`import cycle not allowed in test`: the helper
  imports `internal/db`, R-T3): `analytics_test.go`
  (`newAnalyticsTestDB`), `milestones_test.go` (`newMilestoneTestDB`),
  `busy_test.go` (`busyTestDB`), `db_test.go:71`
  (`TestFinishJobOwnerGuard`), `backfill_messages_test.go`
  (`TestMessageSearchBackfill`, `TestMessageSearchBackfillResume`) and
  `storage_v2_test.go` (`TestStorageV2ViewContract`,
  `TestStorageV2TieBreakParity`, `TestStorageV2Backfill`,
  `TestStorageV2BackfillResume`). MIGRATION-PATH: `db_test.go:13`
  (`TestMigrateSQLite`),
  `upgrade_00025_test.go:31` (`TestRequirementSourcesFreshInstall00025`),
  `migrate_specimen_test.go:14` (`TestMigrateSpecimenCopy`),
  `orgs_stamp_test.go:637` (`TestMigrationUpDownUpCycle`, a goose
  `DownTo(0)` walk), the `upgrade_00055/00057/00058/00059` families
  (`buildOldShapeDB`, `freshMigrateTo`, `newMigratedDB`), and the two
  index tests' `provider.DownTo` walks (`readpaths_index_test.go:71`,
  `upload_registry_index_test.go:125`). NO-SCHEMA: `db_test.go:51`
  (`TestWritePoolIsSerialized`, a pool test). BASELINE-COPY:
  `specimen_v2_evidence_test.go:108` (`TestSpecimenStorageV2Evidence`)
  and `specimen_message_evidence_test.go:23`
  (`TestSpecimenMessageSearchEvidence`), env-gated by
  `TESTORAMA_SPECIMEN_COPY`. The Postgres twins untouched (section
  13).
- ZONE Q, query, lane 3 (task 5), admitted by its reading: the five
  roots of section 1.3 (`requirements_test.go`, `milestones_test.go`,
  `querycount_test.go`'s SQLite half, `props_num_test.go`,
  `tree_cache_writepaths_test.go`), the three inline tests
  (`failures_census_plan_test.go`, `readpaths_baseline_test.go`,
  `tree_cache_quota_test.go`), a `TestMain`;
  `lint_resources_z4_internal_test.go` (`z4Service` at `:124`; `1904d6c0`,
  after this design's tree: a plain fresh migration feeding nine tests,
  routed by the fix round of the code review); eleven sites and no
  exception; the three `*_postgres_test.go` files and
  `fts_dialect_test.go`'s Postgres test untouched (section 13).
- ZONE O, ops, lane 3 (task 5), admitted by its reading. ROUTED, three
  roots and ten tests, thirteen sites: `analytics_test.go`
  (`newAnalyticsJobDB`), `jobs_test.go` (`openOpsDB`),
  `jobs_busy_test.go` (`busyPair`), `usage_perf_test.go` (`:101`,
  `:206`), `usage_rollup_test.go` (`:33`, `:55`, `:129`, `:182`),
  `usage_wire_contract_test.go` (`:73`), a `dbtemplate_main_test.go`
  (`TestMain`). `usage_tx_test.go` (`newUsageTxDB` at `:112`, two tests;
  `f9324896`) and `lint_resources_z7_internal_test.go` (`z7DB` at
  `:138`, one test; `5fbabdcc`), both after this design's tree: the same
  shape, routed by the fix round; thirteen sites. NOT ROUTED:
  `oneshot_test.go:25` (`sqlitePassDB`, a
  NO-SCHEMA test: the one-shot pass that migrates is its subject) and
  `usage_rollup_test.go:255` (`TestUsageSpecimenBudgets`, its open at
  `:265`, a BASELINE-COPY test: it copies `TESTORAMA_USAGE_SPECIMEN`
  into its `t.TempDir()` and opens it, migrating nothing; routed, the
  owner-shape database would be an empty template and the suite would
  stay green because the test skips); `gc_postgres_test.go` untouched
  (section 13).
- ZONE M, the manifest: `scripts/test-heavy.txt`, the master's at each
  landing.
- ZONE C, the docs (task 6): `docs-site/docs/developers/test-strategy.md`
  (the manifest's section gains the template's paragraph; this
  change's own paragraph lands FOURTH among the changes in flight:
  after `fix-lint-gate`, `fix-race-battery-shape` and
  `fix-load-class-reds` (the quarantine's paragraph is on the page); the
  task waits its turn if another
  holds the page), `DEVELOPMENT.md` (the battery rows).

THE HAND-OFF OF `usage_perf_test.go` (2026-11-29): `fix-ops-budget-race-pin`
owned that file until it landed at `2058c413` (its build pair and the storage view's
4 s guard made a record-and-skip under the detector, `:175` to `:198`);
lane 3 takes it over at its start and re-reads its two citations here
(`:101`, `:206`, the lines after the pin's change landed). The two new files of
that change, `usage_perf_race_test.go` and `usage_perf_norace_test.go`, are
lane 3's with the rest of the package's tests: they are never routed (they
open no database).

## 11. The oracles (law L4: a gate is proven red under a named mutant)

The BEFORE is recorded, never asserted: the lane gate's log (section
1.3) and each package's before reading.

- O1 THE KEY, BY MUTANT: (a) IN TREE, DETERMINISTIC: a unit test feeds
  the key function (it takes the set as an `fs.FS`) two `fstest.MapFS`
  sets that differ in one existing file's bytes, then in a file's
  name (a rename), then in an added file, and asserts each digest key
  differs from the first set's; THE NAMED MUTANT, a key that returns
  `LatestEmbeddedMigration()` alone, reads EQUAL on the edit and on
  the rename (red recorded, in tree) and differs on the added file
  alone (design 3: under R-T1 no copy can go red against it, so the
  key is where it is proven). (b) IN A SCRATCH COPY (a `git archive`
  of HEAD under `$TMPDIR/dbt-mut-<sha>`, never the shared tree): a
  scratch migration `00060_scratch.sql` (one table) added: the digest
  differs from the committed tree's, and a copy's `sqlite_master`
  lists the scratch table.
- O2 A COPY IS THE TEMPLATE, BYTE FOR BYTE: for every copy, the size
  and the SHA-256 equal the template's.
- O3 THE TEMPLATE IS A FRESH MIGRATION IN SCHEMA: a copy's
  `sqlite_master` rows (type, name, table, SQL), sorted, and its
  `goose_db_version` rows (`version_id`, `is_applied`: the version and
  the applied fact), sorted, equal those of a file the test migrates
  freshly through `db.Open` and `Migrate`; `tstamp` is never compared,
  since goose sets it to `datetime('now')` at each run
  (`internal/dialects/sqlite3.go:23` of the goose module) and two
  migrations seconds apart differ there by design; the file-level
  pragmas (`journal_mode`, `auto_vacuum`, `page_size`, `encoding`,
  `user_version`, `application_id`) equal. (The bytes differ, as any
  two SQLite files' do; the schema is the claim.)
- O4 THE ONCE UNDER `-race`: 64 goroutines call `Copy` at once; the
  build count reads 1; the detector reports nothing; all 64 copies
  hash equal.
- O5 THE REMOVAL, BY PID: after `Remove()` the binary's own root is
  gone (a stat fails); `Remove()` before any build and twice are
  no-ops; per routed package, after a run that ended by its own exit
  no `testorama-dbtemplate-*` root under the temp root names the run's
  pid in its `owner` file (the build line names the pid); and the
  sweep, by its unit test: a root whose lock is free and a root with
  no `owner` file older than a minute are removed at the next build,
  and a root whose lock is held is left whatever its age (the lock
  held by a child process the test starts and ends: the planted
  facts).
- O6 NO TEST ROW IN THE TEMPLATE: a copy's counts in the seeded tables
  equal a fresh migration's; a row written to one copy is absent from
  the next.
- O7 THE SECOND CONNECTION: the ingest foreign-writer tests and the
  ops `busyPair`, unchanged in their assertions, pass on a copy (they
  are this oracle; a template that could not take a second
  connection's write would fail there).
- O8 THE BUILD FAILS LOUDLY: a scratch migration with a syntax error
  (in the scratch copy): every test that asks fails naming the
  migration and its error; no template is served and the root is
  still removed by `Remove()`.
- O9 THE ZONE GUARD: `TestZoneHNoProductFileImportsTestutil` is green
  with the new package under the directory, and the helper's own
  static pin (section 5) is green and red under its mutant (a `goose.`
  token planted in a scratch copy of the helper).
- O10 PER LANE: the package's suite green (`just testf '.' ./internal/<pkg>`);
  the after reading's cluster gone; the leaving reading in the sweep
  where a row was founded for the package; the vocabulary gate; no
  em-dash on an added line; the before reading recorded first, its
  two probe lines in the log and each under the house threshold (law
  L4: the oracle's red exists before its green).

## 12. The review tiers

THE SPEC REVIEW (task 0): on the fallback first, the sibling's
precedent (the Claude weekly quota ran out at about 10:30 on
2026-11-29; the GLM fallback reviewer took the brief; the opus
confirmation is owed on the record once the quota returns, 23:00
Europe/Zurich, against the same brief). THE CODE REVIEW per lane:
sonnet, a fresh context, by mutation (the reviewer re-plants O1's
mutant, O4 and O5 and reads each routed helper against its root). The
helper's review (task 1: the concurrency and the file copy are this
change's complexity) goes to opus when the quota allows, else sonnet
with the opus confirmation owed on the record. Fix-first verdicts get
a fix round. A fresh-context review follows the last implementation
task (the pipeline law).

## 13. What stays out, and why

- THE POSTGRES SUITES (the `*_postgres_test.go` twins and the
  Postgres halves; `internal/server/it_postgres_rebind_sweep_test.go`):
  a file copy has no Postgres counterpart (a container is created per
  test and dropped), and the twins exist to prove the portable SQL ON
  the other engine, which a pre-migrated template would remove from
  them. They skip with a note when docker is unavailable and are not
  env-gated by a variable; the brief's "env-gated" is read as that
  gate. Untouched.
- THE SERVER PACKAGE (`internal/server`): its own slice, its own
  bound (`SERVER_SHARDS x SERVER_SHARD_PARALLEL`), not among the six;
  its `newEnv` family is a candidate for a later lane, by the same
  contract.
- THE SERIAL MANIFEST'S TWO ROWS: they leave by their own law (green
  in Tier 1's parallel sweep under the rig), a reading of
  `just test-saturated` this change does not schedule; a follow-up.
- THE PACKAGES OUTSIDE THE SIX: they fit the sweep; a follow-up.
- TIER 1 AND ITS RECIPES, THE JUSTFILE, THE RIG: untouched. The
  justfile was the sibling's file until it landed; this change needs no
  recipe (a reading goes through `just testf` and a hand-taken slot).
- TRIAGE'S SHARDING: a change of its own (section 9), its zone the
  justfile and a `ci-release` delta of its own; this change edits no
  justfile line.
- A TEMPLATE SHARED ACROSS RUNS: ruled out (R-T1).
- THE MIGRATIONS, `db.Open` AND `Migrate`: called, never changed.
- THE COMPOSITE INDEX: the advice's step 4, a change of its own.

## 14. Risks and trade-offs

- A PACKAGE WHOSE FIXTURE COST IS NOT THE MIGRATION: lane 3's readings
  come first, and the bar (a tenth) is stated before them; a package
  below it is recorded, not routed, and its table goes to the owner
  with the advice's words. Never assumed, never forced.
- THE POSTGRES SUITES: untouched by design; a lane that edits one is
  a fix verdict.
- THE SEED ROWS SOME TESTS NEED: seeded after the copy, never into
  the template; O6 is the oracle, and the `0o444` mode is the fence.
- A LANE THAT FORGETS THE `TestMain`: the template's root leaks under
  the temp root until the next build sweeps it (a dead owner); O5's
  count by pid is taken per routed package.
- THE TIMEOUT EXIT: common to the six packages today; the binary
  cannot remove its root there and the next build does; a count of
  every root under `$TMPDIR` would read another worktree's too, so
  O5 counts by pid.
- A LINT LANE ON THE SAME FILES: the lint debt's zones cover these
  packages' tests; the master never schedules a lint lane and a lane
  of this change on one file (design 10).
- A READING OUTSIDE THE PROMISE'S CONDITIONS: repeated, both probe
  readings named; the master schedules; a lane never argues with a
  busy box.
- TRIAGE'S SHARDING: a change of its own, opened when task 3's
  reading shows the package over 20 m; its delta first; after the
  sibling lands. The package's row stays until then, the honest
  number.
- THE LEAVING READING COSTS A SWEEP: one per lane pair, with a second
  battery held; the price of proving the removal in the shape the
  package will live in, not beside it.
- THE TEMPLATE IS READ-ONLY, THE COPY MUST NOT BE: the copy's mode is
  `0o644` by construction; every routed suite writes to its copy, so
  a read-only copy is red at once.
- THE `srv` FLAVOUR LINKS NO SQLITE DRIVER: the batteries run the
  packages without the tag, so the driver is linked; in a `-tags srv`
  run the helper fails as any SQLite open there does ("unknown
  driver"), never silently.
- AN INTERNAL TEST OF `internal/db`: Go refuses the cycle in test and
  the helper imports `internal/db` (R-T3); the six `package db` files of zone D's INTERNAL-TEST class
  keep their fresh migration, named there, and the lane's reading
  counts db's routable share over its four routable tests.

## 15. Open questions

None. The two readings that may open one (lane 3's tables; triage's
after reading) are put to the owner with their numbers, never decided
in a lane.
