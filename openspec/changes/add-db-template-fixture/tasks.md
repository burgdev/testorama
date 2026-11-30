# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review (sonnet OR
opus by complexity) follows the last implementation task; fix-first
verdicts get a fix round; implementers never commit; the master lands
by strict pathspec, then the committed tree re-checked. Skipping a
review step is a violation, not an optimization. No UX surface is
touched (no opus UI review is owed). SECURITY-CRITICAL SURFACES: none
(a test-only helper; the zone H guard keeps it out of the product).
Every task names its ZONE (design 10) and its ORACLE (design 11).
Commands go through `just`. THE ORDER (the advice, "two at a time"):
lanes 1 and 2 run together (tasks 2 and 4); lane 3 (task 5) starts
when one of them has landed, and its readings come before its
routing; task 3, THE READING THAT DECIDES, is BLOCKED on task 2's
after and leaving readings and edits nothing; the docs (task 6) wait
their turn, FOURTH in the page's order; the manifest
(`scripts/test-heavy.txt`) is the master's at each landing (design 9):
a lane records its leaving reading and touches no manifest. THE ORDER
AGAINST THE SIBLING (`fix-race-battery-shape`, the justfile's owner;
design 10): steps (a) to (c) of each lane may run before it landed (it has);
step (d), the leaving reading, and the master's manifest edits
waited for it; it has landed, so (d) is open; a package the sibling
did not found a row for has no leaving reading, and its after
reading closes its task. A reading wants a quiet box: a leaving
reading holds both slots, so no vitest lane and
no Playwright lane runs beside any reading; and a lint lane (the lint
debt's zones Z4, Z5 and Z7 cover these packages' tests) takes none of
this change's named files while its lane is open. A BEFORE red is
recorded, never asserted: every reading's log lands under `$TMPDIR`
with this change's prefix (`dbt-`), never a bare `/tmp` name, and its
first and last lines carry the box's CPU busy percent over 200 ms of
`/proc/stat`, before and after the run (the house's probe, design 8),
the load average beside them as information. The box does not go
quiet on its own: the master schedules every reading, and a reading
taken outside the promise's conditions, or whose busy percent on
either side is above the house threshold (50, half the CPUs), is
repeated and both readings named, never argued with. THE QUOTA: the
spec review runs on the fallback first and the opus confirmation is
owed on the record once the quota returns (the sibling's precedent,
design 12). No product file, no migration and no justfile line is
edited by any task.

- [x] 0. THE SPEC REVIEW, on the rules of design 2 to 9 (R-T1 to R-T5:
      the template per binary, the digest as the key, the production
      path as the only builder, the two readings and lane 3's bar, the
      manifest's one writer) and on the added requirements ("A migrated
      test database is a copy of a template migrated once per binary",
      "A database fixture's template is removed on every exit path"),
      and on the ruling that `ci-release` carries no delta today (its
      manifest requirement's letter is unchanged; the sharding
      change's delta, if its reading admits it, is written by that
      change, never here). On the FALLBACK first (the
      GLM fallback reviewer takes the brief); the OPUS CONFIRMATION is
      OWED on the record once the quota returns, 23:00 Europe/Zurich,
      against the same brief. ORACLE: the review record, its fix-first
      items folded in one round and re-read once;
      `npx --no-install openspec validate add-db-template-fixture --strict`
      ends `Change 'add-db-template-fixture' is valid`.
      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being
      out, a GLM reviewer took the brief and read the linter's own
      dependencies' sources to rule the mechanism: the WAL checkpoint
      before the copy, the digest over the sorted migrations, the once
      per binary, a TestMain per package, no product seam. FIX-FIRST,
      eight items, all spec text, folded in one round: a specimen
      instrument struck from the routable list; the db zone's lists
      completed both ways; the timeout exit made honest (a lock held
      for the process's life, a sweep of dead owners' roots at each
      build); the digest oracle made a unit test over two file sets,
      since the named mutant could not redden; the order against the
      work in flight written; the sharding ruled a change of its own;
      the readings' quiet by the CPU-busy probe, the ceilings'
      multiples; two contract nits. A fresh re-review APPROVED, every
      cite it sampled standing in the tree, the sweep safe beside a
      live neighbour; its one note for the db lane's brief: once the
      root is routed, its Migrate serves the Postgres caller alone and
      the SQLite callers reach a copy with none, task 7's oracle the
      tie-breaker. THE OPUS REVIEW IS OWED on the record against
      _work/briefs/spec-review-db-template.md.)

      (THE FALLBACK REVIEW OF RECORD, 2026-11-30, Claude's five-hour limit
      being spent until 04:00: the fallback's approval and its eight folds
      CONFIRMED; the fixture's contract, the lane order and the zone map,
      the usage_perf citations, the delta and the copy laws CONFIRMED
      (56 citations checked, 89 migration sites mapped). FIX-FIRST on
      three items, folded by a GLM round and the master: (1) THE IMPORT
      CYCLE IN TEST, a mechanism no earlier round saw: Go refuses an
      internal test file's import of a package that imports the package
      under test, and the helper imports internal/db by R-T3, so
      seven of the eleven tests the design routed, in three `package db`
      files, cannot reach the template; a fourth
      exception class, zone D routed down to its two package db_test
      files (one helper, four tests), the delta's clause widened, the
      bar's share counted over the routable tests, the risk listed;
      (2) the dated facts the sibling's landing made false, re-dated
      (five rows, RACE_P 5, the evidence leg's readings), and the
      master's fold of the round's leftovers: the callers as the code
      has them, busy_test.go named internal-test where section 6
      counted it routed, the green run's 60 m restored, the page's
      order FOURTH with the quarantine's paragraph landed; (3) one cite
      re-pointed at its heading (test-strategy.md:638 at HEAD). The opus
      confirmation is OWED on the record at 04:00; a fresh fallback
      re-review of the round is owed first.

      (THE SECOND FALLBACK RE-REVIEW, 2026-11-30, fresh: the fold faithful
      in the three files; the cycle proven again in a five-file scratch
      module; zone D's ten package db files classed six, two and two;
      the callers as the code has them; the delta, the copy laws,
      validate; some thirty citations sampled at HEAD, all standing.
      FIX-FIRST on six items of text, folded by the master: the
      record's count (seven tests in three files, not seven files),
      the risk's six disambiguated as the INTERNAL-TEST class's, and
      the proposal, which the round had not touched: the page's order
      FOURTH in two places, the sibling landed, the fourth exception
      class. A note for the db lane's brief: its dbtemplate_main_test.go
      must be package db_test. The fallback chain closes here; the OPUS
      REVIEW OF RECORD at 04:00 closes the spec's debt.)

      (THE OPUS REVIEW OF RECORD, 2026-11-30, 04:00, after the five-hour
      limit: the import cycle's ruling CONFIRMED with its two rejected
      alternatives named (an injected builder would weaken R-T3's static
      pin; moving the internal tests to db_test would rewrite tests that
      use unexported API); the fallback's approval and every fold of its
      three rounds CONFIRMED; the contract, the lane order and the zone
      map, the delta standing on the main spec's letters; some thirty
      citations sampled, all standing but the drifted comment blocks the
      reviewer called tolerable. FIX-FIRST on two text items, folded by
      the master: the usage_perf hand-off's range and tense (`:175` to
      `:198`, the pin landed at 2058c413) and one justfile cite (`:377`);
      the db lane's TestMain owed its package in the zone map and the
      task, `package db_test`, the cycle's own reason. THE SPEC'S DEBT IS
      CLOSED on the reviewer's own words; the lanes open when the box is
      free, triage first.)
- [ ] 1. THE HELPER (zone H, `internal/testutil/dbtemplate/` only;
      design 2 to 7): the package with `Copy(t, dir, name) string` and
      `Remove() error`; under `sync.Once`, in this order: the sweep of
      dead owners' roots first (every `testorama-dbtemplate-*` root
      under the temp root whose `owner` lock takes, and one with no
      `owner` file older than a minute; a held lock is left, whatever
      the age), then the root from `os.MkdirTemp("", "testorama-dbtemplate-")`,
      recorded before the build, its `<root>/owner` opened without
      truncation and `flock`ed for the process's life with the pid
      written into it (R14's shape; the lock guards no build, it is
      the ownership fact the sweep reads), the build line naming root
      and pid; the build through `db.Open` and `(*DB).Migrate` into
      `<root>/template-<digest>.sqlite3` under `context.Background()`,
      never a test's context; the digest over `db.MigrationsFS(db.DialectSQLite)`
      (sorted names, lengths and bytes, SHA-256), the key function
      taking the set as an `fs.FS`; the checkpoint, the close, the
      check that no `-wal` and no `-shm` remain, the `0o444` mode; the
      copy at `0o644` with its size checked, refused when `dir/name`
      exists (the ask fails naming the path, writing nothing over it);
      the build error recorded and served to every caller; `Remove()` a
      no-op before a build and twice, removing the binary's own root
      alone. ITS OWN UNIT TESTS and the
      zone test (the static pin of design 5: no `goose.` token and no
      SQL of its own in the package's non-test sources, its one
      checkpoint named in the allowlist). ORACLE (design 11): O1, the
      key by mutant: (a) in tree, deterministic, a unit test feeds the
      key function two `fstest.MapFS` sets differing in one existing
      file's bytes, then in a file's name (a rename), then in an added
      file, and asserts each digest key differs; THE NAMED MUTANT, a
      key that returns `LatestEmbeddedMigration()` alone, reads equal
      on the edit and on the rename (the red recorded, in tree);
      (b) in a scratch copy (`git archive` under `$TMPDIR/dbt-mut-<sha>`):
      a scratch migration `00060_scratch.sql` added changes the digest
      and a copy's `sqlite_master` lists its table; O2, every copy's
      size and SHA-256 equal the template's; O3, a copy's
      `sqlite_master` rows and `goose_db_version` rows (`version_id`,
      `is_applied`; never `tstamp`, goose's `datetime('now')` at
      `internal/dialects/sqlite3.go:23` of the module; sorted) and its
      file-level pragmas equal a fresh `db.Open` and `Migrate` file's;
      O4, 64 goroutines under `-race` with one build, no report and 64
      equal hashes; O5, the root gone after `Remove()`, the no-ops,
      and the sweep by its unit test: a root whose lock is free and
      one with no `owner` file older than a minute are removed at the
      next build, a root whose lock is held (by a child process the
      test starts and ends) is left; O6, a copy's
      seeded-table counts equal a fresh file's and a row written to
      one copy is absent from the next; O8, a scratch migration with a
      syntax error fails every asking test naming it and the root is
      still removed; O9, `TestZoneHNoProductFileImportsTestutil` green
      with the package under the directory, and the static pin red
      under its mutant (a `goose.` token planted in a scratch copy);
      the package's suite green under `-race` (`just testf '.' ./internal/testutil/dbtemplate`);
      the vocabulary gate; no em-dash on an added line; sentence case.
- [ ] 2. LANE 1, TRIAGE (zone T; design 10): (a) THE BEFORE READING,
      scheduled by the master: the package alone at `-race -count=1`
      through `just testf '.' './internal/triage -v' 60m` (60 m, 1.65x
      the measured 36.3 min; law L3) inside a hand-taken race slot
      (`flock` on `$TMPDIR/testorama-race-slot.<n>`, the pid written,
      released after), quiet by the probe (the log's first and last
      lines, each under 50; above, the reading is repeated); the 3.7
      method over its log: the per-test histogram, the migration
      cluster, the share, the wall time (3.7's reading is the prior:
      36.3 min, 210 tests in the 5 to 6.5 s cluster, 56 percent). (b)
      THE ROUTING:
      `newConsumerEnv` (`consumer_test.go:23`), `newDefectsEnv`
      (`defects_test.go:29`) and `newStampEnv` (`ingest_stamp_test.go:46`)
      take their file from `dbtemplate.Copy(t, t.TempDir(), <name>)`
      and open it through `db.Open` with no `Migrate`; the SQLite test
      at `fingerprint_backfill_test.go:187` the same way (its Postgres
      twin at `:202` untouched); `plugindetector_main_test.go`'s
      `TestMain` (at `:28`) gains `dbtemplate.Remove()` after `m.Run()`, a failed
      removal turning a zero code into one. The twelve derived helpers
      are not edited. (c) THE AFTER READING, the same command under
      45 m (the manifest's own margin, 36 min times 1.25), in the same
      slot: the cluster gone, the wall time, the share. (d) THE
      LEAVING READING (design 8; AFTER `fix-race-battery-shape` has
      landed, since it needs the measured `RACE_P`, the heavy step and
      the founded rows; where the sibling founded no triage row there
      is no leaving reading, and (c) closes the task): in a
      committed-tree clone at the lane's sha whose manifest carries no
      triage row, `just _test-tier2` at the measured `RACE_P` with BOTH
      slots held (the battery's and a real second battery's, started
      first in another clone at the same sha; no vitest or Playwright
      lane beside it); triage's `ok` line with its time, the log's
      probe lines before and after. ORACLE: the suite green (`just testf '.' ./internal/triage 45m`);
      O5 by pid, no `testorama-dbtemplate-*` root under `$TMPDIR`
      naming the run's pid after a run that ended by its own exit; O7,
      the
      package's own tests that open a second connection pass
      unchanged; O10, the before and the after readings recorded with
      their logs' names and probe lines, the table in the note; THE
      ROW: if the leaving reading is under 20 m, the note says so and
      the master removes the row at the landing; if it is over, the
      note carries the two readings to task 3 and the row stays, the
      honest number. OWED, if the box is not quiet in the lane's
      window: written so, and the master re-schedules.
- [ ] 3. THE READING THAT DECIDES (BLOCKED on task 2's after and
      leaving readings; design 9; the advice: "Shard triage's binary
      only if it still does not"). This task edits nothing: no
      justfile line, no file of any zone. It reads task 2's readings
      and puts them to the owner with their table: the package's
      alone `-race` wall time after the template (the expected about
      22 min against the measured 36.3 before) and, where the sibling
      founded a row, its leaving reading in the sweep at `RACE_P` with
      both slots held against 20 m. If the leaving reading is under
      20 m, this task closes with the reading and nothing is
      sharded; the master removes the row at the landing. If it is
      over: the task closes with the reading, and the master opens
      the sharding CHANGE named in the proposal's Follow-ups, with
      its zone (the justfile: the sweep's list, and a sharded step
      shaped like the server battery's: `go test -list` dealt
      round-robin into shard processes, each under its own ceiling
      inside the slot, the profiles merged; each shard binary builds
      its own template) and its first act, a `ci-release` delta of
      its own (MODIFIED "The heavy-package manifest": a package that
      leaves the sweep for its own sharded step, as `internal/server`
      did, its row removed because the sweep no longer runs it),
      reviewed before any code; it lands AFTER `fix-race-battery-shape`
      (the justfile's owner). ORACLE: the two readings in the note
      with their logs' names and probe lines; the owner's answer on
      the record. Never decided in the lane: the reading is put to
      the owner with its table.
- [ ] 4. LANE 2, AUTH AND INGEST (zones A and I; design 10; runs
      beside lane 1, two at a time): per package, (a) THE BEFORE
      READING (the alone command under 60 m, the sibling lane's
      ceiling, never 30 m: the sibling's evidence leg read both (13.9
      and 15.2 min); this change's before reading is the ceiling's
      basis; the slot; the probe lines; the 3.7 method; no bar: the
      serial manifest names the fixture as their cost); (b) THE
      ROUTING: auth's `testDB` (`store_test.go:14`) and a new
      `dbtemplate_main_test.go` carrying the `TestMain` of the
      removal; ingest's `newBareService` (`service_test.go:27`),
      `newTransformService` (`transform_tx_test.go:26`) and its inline
      test at `:79`, `metricsService` (`metrics_commit_test.go:30`),
      `ingestWorld` (`profile_harness_test.go:276`), `busyRetryDBs`
      (`busy_retry_test.go:61`) and its inline test at `:176`, the
      inline tests at `busy_attachment_test.go:51` and
      `commit_probe_test.go:133` (the probe keeps its env gate), and
      a new `dbtemplate_main_test.go`; `owner_shape_seed_test.go`
      untouched (the seeder's database is its product); (c) THE AFTER
      READING, under 60 m, or 1.25x its own before reading once that
      is written in the note; (d) THE LEAVING READING, one sweep for
      both packages, AFTER `fix-race-battery-shape` has landed, both
      slots held (design 8); a package the sibling founded no row for
      has none, and (c) closes its task. ORACLE: each suite green
      (`just testf '.' ./internal/auth 60m`,
      `just testf '.' ./internal/ingest 60m`); O5 by pid per
      package; O7, the foreign-writer tests (`TestBatchWaitsForForeignWriter`,
      `TestAttachmentLaneRetriesBusyThrough`, `TestTransformDoesNotHoldWriter`)
      pass unchanged on a copy's path; O10, the readings recorded;
      THE ROWS, as task 2 says, per package.
- [ ] 5. LANE 3, DB, QUERY AND OPS (zones D, Q and O; design 8 and 10;
      starts when task 2 or task 4 has landed): (a) THE THREE BEFORE
      READINGS first, each the alone command under 60 m (the sibling's
      evidence leg read ops 12.7 min alone, db's quiet sweep 876 s and
      no query reading; this change's before readings are the ceilings'
      basis; never 30 m) in a hand-taken slot, quiet by the probe
      lines, the 3.7 method; THE BAR (a tenth of the package's quiet
      wall time, stated before the readings) decides per package:
      ROUTED at a tenth or more, RECORDED AND NOT ROUTED below it, the
      table in the note and, if the package is cut at 20 m, carried to
      the owner as the advice's "what would change my mind" (its cost
      is its own fixture's, a change of its own). (b) THE ROUTING of
      each admitted package, its exceptions untouched and named by
      class (design 10). Db, ROUTED, its `package db_test` files
      alone: `runTenancySchemaGates` (`orgs_stamp_test.go:328`, its
      `Migrate` kept for the Postgres caller at `:518`) with the SQLite
      test that calls it, `TestTenancySchemaGatesSQLite` (`:505`), and
      the two that migrate inline beside it,
      `TestSQLiteBINARYOrderingForIDs` (`:463`) and
      `TestDefaultOrgIDMatchesMigrationLiteral` (`:575`), and
      `TestDefectsAttachCostSQLite` (`defects_attach_cost_test.go:311`);
      NEVER, INTERNAL-TEST (the helper imports `internal/db`:
      `import cycle not allowed in test`): `newAnalyticsTestDB`,
      `newMilestoneTestDB`, `busyTestDB` (`busy_test.go:79`),
      `TestFinishJobOwnerGuard` (`db_test.go:71`),
      `backfill_messages_test.go`, `storage_v2_test.go`;
      MIGRATION-PATH: `db_test.go:13` (`TestMigrateSQLite`),
      `upgrade_00025_test.go:31` (`TestRequirementSourcesFreshInstall00025`),
      `migrate_specimen_test.go:14` (`TestMigrateSpecimenCopy`),
      `orgs_stamp_test.go:637` (`TestMigrationUpDownUpCycle`), the
      `upgrade_*` families and the two index tests' walks
      (`readpaths_index_test.go:71`, `upload_registry_index_test.go:125`);
      NO-SCHEMA: `db_test.go:51` (`TestWritePoolIsSerialized`);
      BASELINE-COPY: `specimen_v2_evidence_test.go:108` and
      `specimen_message_evidence_test.go:23` (env-gated by
      `TESTORAMA_SPECIMEN_COPY`). Query, ROUTED: five roots and three
      inline sites, no exception; never its three `*_postgres_test.go`
      files and `fts_dialect_test.go`'s Postgres test. Ops, ROUTED:
      three roots and seven inline sites (`usage_perf_test.go:101`,
      `:206`; `usage_rollup_test.go:33`, `:55`, `:129`, `:182`;
      `usage_wire_contract_test.go:73`); NEVER, NO-SCHEMA:
      `oneshot_test.go:25` (`sqlitePassDB`: the pass that migrates is
      its subject); BASELINE-COPY: `usage_rollup_test.go:255`
      (`TestUsageSpecimenBudgets`, its open at `:265`: a copy of the
      `TESTORAMA_USAGE_SPECIMEN` specimen, migrated by nothing;
      routed, the owner-shape database would be an empty template and
      the suite would stay green because the test skips);
      `gc_postgres_test.go` untouched; a `dbtemplate_main_test.go` per
      routed package (db's in `package db_test`, the cycle's reason). (c)
      THE AFTER READING per routed package, under
      60 m or 1.25x its own before reading. (d) THE LEAVING READING,
      one sweep for the lane, AFTER `fix-race-battery-shape` has
      landed, both slots held; a package it founded no row for has
      none, and (c) closes its task. ORACLE: each routed suite green
      (`just testf '.' ./internal/<pkg> 60m`); O4 in the
      field: query, the parallel package (178 `t.Parallel()` calls),
      green under `-race` on its copies; O5 by pid per package; O10;
      THE ROWS per package as task 2 says. A package not routed has
      its reading in the note and no edit.
- [ ] 6. THE DOCS (zone C): `docs-site/docs/developers/test-strategy.md`,
      the manifest's section ("The heavy-package manifest") gains the
      template's paragraph: the contract in brief (once per binary,
      the digest, the copy, the removal through `TestMain`), the
      readings that let a row leave, and the readings of this
      change's rows with their logs; this change's own paragraph lands
      FOURTH among the changes in flight (after `fix-lint-gate`,
      `fix-race-battery-shape` and `fix-load-class-reds`; the
      quarantine's paragraph is on the page), so the task waits its turn if another
      holds the page; `DEVELOPMENT.md`'s battery rows say the same in
      a clause (the race suite's sweep gains nothing new to run; the
      heavy packages named are fewer or none). ORACLE: `just docs build`
      is green with the page; every recipe, script and path the page
      names exists (a grep against `just --list`, `ls scripts` and
      `ls internal/testutil`, zero misses); the vocabulary gate; no
      em-dash on an added line (a grep over the diff, zero); sentence
      case.
- [ ] 7. THE CODE REVIEW (sonnet, fresh context, per lane; the
      helper's review to opus when the quota allows, else sonnet with
      the opus confirmation owed on the record; design 12), by
      mutation: the reviewer re-plants O1's named mutant (in tree, on
      the key) and its scratch copy's part, runs O4 and O5 (the
      sweep's planted facts with it), and reads each routed helper
      against its root (no `Migrate` left on a routed path; each
      exception, by class, as named in its zone; each routed package's
      `TestMain` present). Fix-first verdicts get a fix
      round. ORACLE: the review record per lane; the lane gate `just
      check` green on the lane's tree, its race battery finishing
      with its sweep `ok` for every package not in the manifest and
      each remaining heavy row under its ceiling.
- [ ] 8. THE MASTER LANDS by strict pathspec (zones H, then T, A, I,
      D, Q, O as each lane's review approves, then C), removes from
      `scripts/test-heavy.txt` each row whose leaving reading is
      recorded (zone M, design 9: never a row added, never a ceiling
      raised; the manifest's guards green on the committed file) and
      re-checks the committed tree: `just check committed-full`, whose
      sweep prints each removed package's `ok` line. THE ARCHIVE
      follows when every task is closed or its reading recorded as
      owed in its task, never silently. ORACLE: the battery's log, its
      first line carrying the load, the rule's line after each take,
      the removed packages' `ok` lines in the sweep with their times
      under 20 m, each remaining row's own `ok` line under its
      ceiling, and the legs after the battery (vitest, builds, docs)
      green; the vocabulary gate on the committed tree; the ledger's
      two fixture entries ("The triage package's fixture", "The auth
      and ingest packages' fixture") closed by the landing with the
      readings' shas, per the standing order.
