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
- [x] 1. THE HELPER (zone H, `internal/testutil/dbtemplate/` only;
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
      (DONE 2026-12-03, in the clone `$TMPDIR/dbt-h-clone`, two commits on
      4278e2c7 (the helper 6137360f, O4's cleanup f0767969; the note and the
      pin's count in the commit after them); the report
      `_work/briefs/impl-db-template-helper.report.md`, every log under
      `$TMPDIR/dbt-h-logs/`. WHAT LANDED: `internal/testutil/dbtemplate`
      (dbtemplate.go, dbtemplate_test.go, zone_test.go), its API
      `Copy(t testing.TB, dir, name string) string` and `Remove() error`.
      Under a once (`sync.OnceFunc`), in the task's order: the sweep of the
      dead owners' roots (a root whose owner lock the sweep takes, and one
      with no owner file past a minute, are removed; a held lock is left,
      whatever its age); the root from `os.MkdirTemp("",
      "testorama-dbtemplate-")`, recorded in an atomic before the first
      fallible step; its `owner` file opened without truncation, flocked
      for the process's life, the pid written in; the build line
      `dbtemplate: root <root> pid <pid>`; the key, the SHA-256 over the
      sorted `.sql` files of `db.MigrationsFS(db.DialectSQLite)` (the name's
      length, the name, the length, the bytes; the key function takes the
      set as an `fs.FS`); the build through `db.Open` and `(*DB).Migrate`
      under `context.Background()` into `<root>/template-<key>.sqlite3`;
      `PRAGMA wal_checkpoint(TRUNCATE)` on the write pool, the close, the
      check that no `-wal` and no `-shm` remain, the `0o444`; the copy at
      `0o644` with its size checked, `dir/name` refused when it exists (the
      check names the path, `O_EXCL` refuses a late arrival) and nothing
      written over it; the build error recorded and served to every caller;
      `Remove()` a no-op before a build and twice, removing the binary's
      own root alone. THE ORACLES: O1 (a) RED first, the named mutant
      planted in tree on the key (`o1a-mutant-red.log`: "one existing
      file's bytes edited: the key reads EQUAL (59)", "a file renamed: the
      key reads EQUAL (59)"; the added file reads equal there too, the
      in-tree mutant ignoring its set, the field's reading being (b)), then
      GREEN (`suite-green-3.log`: three keys differ, a non-migration
      file's edit changes nothing, the key is deterministic); O1 (b) in
      the scratch copy `dbt-mut-6137360f-o1b` (`o1b-scratch.log`): the key
      `e00b2681...` over 53 files becomes `0f346241...` over 54, and a
      copy's `sqlite_master` lists `scratch_probe`, goose at 60; O2 green
      (the copy's size and SHA-256 equal the template's: 1,736,704 bytes
      at this tree); O3 green (399 `sqlite_master` rows and 54
      `goose_db_version` rows equal, sorted; `journal_mode` wal,
      `auto_vacuum` 2, `page_size` 4096, `encoding` UTF-8, `user_version`
      0, `application_id` 0 on both); O4 green under `-race` (64 parallel
      askers, one build, one distinct hash, no report; the first wave waits
      on the once: 20 of 64 at the default parallelism, 64 of 64 under
      `-parallel=64`, `o4-parallel64.log`); O5 green (the root gone after
      `Remove()`, the no-ops before a build and twice, no root naming the
      pid; the sweep by its unit test: the free-locked root and the old
      ownerless root removed, the held root (a child process's flock) and
      the young ownerless root left, the held root taken once its holder
      ended); O6 green (119 tables with the fresh migration's counts on
      both copies, the probe row absent from the second); O8 red by design
      in the scratch copy `dbt-mut-f0767969-o8` (`o8-scratch-2.log`): the
      64 askers, their parent and the four asking tests fail naming
      `version:60` and the SQL error, and `Remove()` still removes the
      failed build's root; O9 green (`TestZoneHNoProductFileImportsTestutil`
      with the package under the directory: 491 product files, 782 closure
      packages, 0 imports, `o9a-zone-guard.log`; the static pin green in
      the suite) and RED under its two mutants in scratch copies
      (`o9b-pin-mutant-token.log`: a `goose.` token names the file;
      `o9c-pin-mutant-sql.log`: a `SELECT 1` names the file and the line).
      THE GATES (`gate-*.log`): `just build` 0, `just vet` 0, gofmt 0
      files, `just testf '.' ./internal/testutil/dbtemplate/...` ok (47.6 s
      on a box at load 25 to 40), `just lint` green against the baseline
      (1075 findings in 106 keys, none above it, 0 in the zone), the
      vocabulary gate (3028 files), the openspec validate. WHERE THE SPEC
      WAS SILENT, the lane's decisions for the review: (1) the once is a
      `sync.OnceFunc` that `Remove()` re-arms, so a binary run with
      `-count=2` builds its own template in its second pass instead of
      copying a removed file, and a second `Remove()` stays a no-op; (2)
      the build error names the migration by goose's own identity
      (`version:60`) with the SQL error, not by file: the file name sits on
      goose's `PartialError`, which the helper may not name (R-T3's
      letter, the `goose.` token the pin refuses); (3) O4 is 64
      `t.Parallel()` subtests, each the test goroutine of its own copy,
      since a Fatal from a raw goroutine is refused by vet and by the
      testing package; a cleanup reports with `Errorf`, never `Fatalf`: a
      Goexit in a cleanup skips the `--- FAIL` lines of the parent and of
      every subtest (seen in O8's first reading, fixed in f0767969);
      (4) `Copy` refuses an empty `dir`; `TestScratchMigrationIsListed`
      (O1 (b), by `DBTEMPLATE_SCRATCH_TABLE`) and `TestHelperProcess` (the
      lock holder) skip in a normal run, by design; (5) the suite's order
      is the file's, and its first and last tests say so. The review
      follows: a fresh-context GLM review under the owner's ruling of
      2026-12-03. THE REVIEW OF RECORD (`_work/briefs/code-review-db-template-helper.round1.md`)
      ruled FIX-FIRST on two items, both APPLIED IN FIX ROUND 1 (the clone
      rebased onto f37d30eb first: nothing in the zone had moved).
      (F1) THE SWEEP'S GRACE COMES BEFORE ITS LOCK PROBE, FOR EVERY ROOT.
      `acquireOwnerLock` creates `<root>/owner` before it flocks it, and
      the sweep read that pre-lock state as a dead owner's (an existing
      owner file whose lock takes), removing a LIVE root younger than the
      grace; the grace had guarded the root with NO owner file only.
      `sweepRoot` now stats the root first, leaves anything younger than
      the grace whatever its files, and probes the lock only past it (the
      maker untouched; the design's "every one whose lock it takes is
      removed" reads "every one past the grace whose lock it takes", for
      the master's ruling; a dead root survives until the next build after
      its minute). THE PIN, in `TestSweepRemovesDeadOwnersRoots`: a young
      root WITH an owner file (`sweep-making-`) planted as the pre-lock
      state and asserted left, the dead roots and the held root made old
      so each fact is isolated under the fix. RED on the pre-fix tree
      (`fix1/pin1-unit-red.log`: "the young root with an owner file did not
      survive the sweep"), GREEN after (`fix1/gate-testf.log`: "left ...
      sweep-making-... (young, with an owner file: its maker pre-lock)").
      The reviewer's timeline END TO END, the window widened to 75 s by a
      plant in a scratch copy of each tree (binary A's root with its owner
      file pre-lock, binary B's sweep): pre-fix RED (`fix1/e2e-prefix3-timeline.log`:
      "A's root REMOVED at 5 s old, before A's lock", A red at
      `TestCopyIsTheTemplateByteForByte`: "the owner file: open
      .../owner: no such file or directory"); post-fix GREEN
      (`fix1/e2e-postfix2-timeline.log`: "A's root stood through B's sweep
      and through every test until A's own Remove", 11 PASS, 0 FAIL).
      (F2) THE STATIC PIN REFUSES THE MIGRATION LIBRARY'S IMPORT under any
      name: `forbiddenImport = "github.com/pressly/goose"` (the path or a
      subpackage of it), since a call through an alias or a dot import
      carries no `goose.` token. RED under both mutants in scratch copies
      (`fix1/pin2-alias-red.log`, `fix1/pin2-dot-red.log`: "dbtemplate.go
      imports github.com/pressly/goose/v3"), GREEN on the source
      (`fix1/gate-testf.log`: "0 import github.com/pressly/goose"; the
      summary counts the import hits as it counted the token hits).
      THE GATES, under the owner's CPU rule of 2026-12-03 (`GOFLAGS=-p=4`,
      `GOMAXPROCS=4`, `just lint` once, last): `just build` 0, `just vet`
      0, gofmt 0 files, `just testf '.' ./internal/testutil/dbtemplate/... -v`
      ok (88.7 s; 11 PASS, 2 SKIP by design), once more at `-parallel=64`
      ok (65.0 s; O4: 64 askers, 1 build, 1 distinct hash, no report),
      `just lint` green against the rebased baseline (567 findings in 60
      keys, none above it, 0 in the zone), the vocabulary gate, the
      openspec validate. The logs under `$TMPDIR/dbt-h-logs/fix1/`; the
      report's FIX ROUND 1 carries each line.)
- [x] 2. LANE 1, TRIAGE (zone T; design 10): (a) THE BEFORE READING,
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
      (STATUS 2026-12-04, after FIX ROUND 1: NOT CLOSED, the box stays open
      for (d) and the before reading is the master's. In the clone
      `$TMPDIR/dbt-t-clone`, rebased onto `8db74923` (the branch tip, the
      product fix `01810d9b` in it), the bot's commits: `9f86dc3f` THE
      ROUTING, as the task spells it (five files, 37 insertions and 21
      deletions); `8b1bc9b6` the two files the master's ruling widened
      zone T to (13 and 16); this note in the commit after them; seven
      files, 50 insertions and 37 deletions over the tip. The read-pool
      warm-up the first round proposed (`b0ee8ff8`, `f4919c11` on the old
      base `e9314ebc`) is DROPPED by the ruling, with its note: the
      product fix landed. The report `_work/briefs/impl-db-template-triage.report.md`
      (FIX ROUND 1); every log under `$TMPDIR/dbt-t-logs/fix1/`.
      WHAT LANDED: the routing as the task spells it. `newConsumerEnv`,
      `newDefectsEnv` and `newStampEnv` take their file from
      `dbtemplate.Copy(t, t.TempDir(), <name>)` (the names kept:
      `consumer.db`, `defects.db`, `stamp.db`) and open it through `db.Open`
      with no `Migrate`; `TestFingerprintBackfillGatesSQLite` the same way
      (`fp.sqlite3`), its Postgres twin untouched (its `Migrate` at `:226`);
      the plugin `TestMain` removes the template's root after `m.Run()`, the
      error printed as `dbtemplate TestMain: ...`, a failed removal turning
      a zero code into one; the twelve derived helpers untouched. THE ZONE,
      WIDENED BY THE RULING: `context_threads_test.go` (`:32` and `:89`,
      `TestTriageHelpersRunOnGivenContext` and `TestTriageHelpersRunOnALiveContext`,
      two `t.Parallel()` tests) and `lint_resources_z5_internal_test.go`
      (`z5Service`), routed in `8b1bc9b6` in the same shape (`threads.db`,
      `threads-live.db`, `z5.db`); with them the only `Migrate(` left in the
      package's tests is the Postgres twin's. O7: `z5ArmRead`'s second
      connection opens the copy's own path, its assertions unchanged. THE
      FINDING of the first round (the open DSN's `auto_vacuum(INCREMENTAL)`
      taking the write lock at every connection's open, so a read
      connection first opened under a writer stalled 30 s and failed
      SQLITE_BUSY; `dbt-t-logs/finding-auto-vacuum-lock.md`) is CLOSED by
      `fix-sqlite-auto-vacuum-lock` (`01810d9b`: the read pool's DSN drops
      the pragma, the write pool's keeps it): the stall is gone by
      construction, no `database is locked` line in the after reading, and
      `TestDetectorCapThreeSurfaces`, red at 91.77 s in the first round's
      `after-1.log`, passes unworked-around. THE READINGS, each the package
      alone at `-race -count=1` through `just testf '.' './internal/triage -v'`
      under `GOFLAGS=-p=4 GOMAXPROCS=4` in a race slot taken by hand
      (`fix1/reading.sh`: the pid written, released after), the probe lines
      first and last. (a) THE BEFORE, OWED to the master's quiet window: the
      first round's `dbt-t-logs/before-1.log` was stopped by the lane at
      970 s on a box at a quarter of its speed (81 tests PASS; the cluster
      on that box at [9, 31) s: 55 of the 81, 902.7 of 919.3 s; the same 81
      in 3.7's log: 54 in [4.6, 6.5), 309.7 of 330.0 s), named, never
      asserted; 3.7's own log reads 82 tests in the design's [4.6, 5.8)
      and 223 in [4.6, 6.5) (210 in 3.7's [5, 6.5), 56.8 percent). (c) THE
      AFTER: `fix1/after-fix1.log` at `8b1bc9b6`, a reading by the rule
      (probe 6.0 before and 0.3 after, the load 3.31 and 4.21; the governor
      still reading powersave, the busy cores at 1.8 to 2.4 GHz,
      `fix1/after-fix1.box.txt`): 372 PASS, 0 FAIL, 1 SKIP; `ok ... 568.790s`,
      9.5 min; the cluster [4.6, 6.5) 2 tests, 11.8 s, 2.1 percent of the
      wall; the histogram's mass at the copy's cost, 229 tests under 0.5 s,
      102 at 0.5 to 1.0 s, 358 of the 372 under 2.5 s. The wall is the
      package's own, not the fixture's: `TestSeedJobBoundCountsScannedNotSeeded`
      138.49 s (3.7: 104.35), `TestSeedJobBounds` 105.96 s (90.80),
      `TestPluginRetrySetDropsStaleIdsAndBoundsAnOrgsShare` 35.71 s (34.59),
      `TestPluginOperatorDisableWithCallsInFlightIsNotACrash` 16.61 s
      (22.29), the first asker carrying the template's build
      `TestAssertionStrictComputeWhenActive` 9.30 s (3.7: 4.31), and
      `TestEffectiveFingerprintPolicy` 8.93 s (3.7: 106.95: it opens many
      databases). The SKIP is `TestSeedScanCostPerThousandProjects` (35.67 s
      then skip: the detector's record-and-skip); the Postgres twin ran,
      docker being up, and passed. O5 by pid: the root gone after the run's
      own exit, no root naming the binary's pid. The first round's three
      after runs on the throttled box (1523, 1611 and 1106 s;
      `dbt-t-logs/after-1.log` to `after-3.log`) stand as that box's
      evidence, not as readings. (d) THE LEAVING READING, OWED: both slots
      with a second battery at the landing sha and no vitest or Playwright
      lane beside; the manifest edit is the master's. THE GATES
      (`$TMPDIR/dbt-t-logs/fix1/`): `go vet ./internal/triage/` 0
      (`gate-vet.log`), gofmt 0 files; `dev test` the touched families by
      name, 8 tests through the four sites, the widened files and the
      formerly red one, `ok 13.938s` (`fast-1-touched-families.log`); the
      whole package ONCE at the end in four alphabetical batches through the
      devtool, each under its 20 m: `^Test[A-F]` `ok 51.031s` (102 tests by
      the partition; run without `-v`), `^Test[G-O]` `ok 92.109s` (97
      PASS), `^Test[P-R]` `ok 124.315s` (106 PASS), `^Test[S-Z]|^Example`
      `ok 281.308s` (68 PASS); the four ranges proven over the 373 top-level
      names, none unmatched, none doubled (`batch-1.log` to `batch-4.log`,
      `batches.summary`); `dev lint` ONCE, green: 404 findings in 45 keys,
      none above the baseline (`gate-lint.log`); the vocabulary gate,
      3063 files (`gate-vocabulary.log`); the openspec validate. THE
      LANDING HAND-OVER, RESOLVED BY THE REBASE: the lg5 lane's gosec
      commits (`e9ba1cad`) landed on `plugindetector_main_test.go` (lines
      36 and 118 to 142) before this lane's rebase, which merged clean, both
      deltas in the file; `01810d9b` touched one line of
      `lint_resources_z5_internal_test.go` (its DSN mirror lost the pragma),
      and the routing sits on top of it. WHERE THE SPEC WAS SILENT: the
      reading script waits for a free compile slot before its BEFORE probe,
      since `testf` now holds a machine-wide compile slot for its whole
      life (add-compile-slot); the batch cut points are contiguous
      first-letter ranges balanced by count and time; the copy's names kept
      per site; batch 1 ran without `-v`, its runner having died to the
      lane's own pkill before its trailer (its `ok` line stands), batches 2
      to 4 with `-v`.)
- [x] 3. THE READING THAT DECIDES (BLOCKED on task 2's after and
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
- [x] 4. LANE 2, AUTH AND INGEST (zones A and I; design 10; runs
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
      a new `dbtemplate_main_test.go`;
      `lint_resources_z7_internal_test.go` in both packages (`z7DB`, the fix
      round of the code review: the shape the design routes, landed after its
      tree) and auth's `context_detach_test.go` (`openRecordedDB`, the second
      fix round: the same shape, landed after its tree); `owner_shape_seed_test.go`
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
      (DONE 2026-12-03, in the clone `$TMPDIR/dbt-ai-clone`, the routing
      in one commit on e9314ebc (`9a1ab335`, the bot's) and this note in
      the commit after it; the before readings from a pristine clone of
      the starting sha, `$TMPDIR/dbt-ai-base`; the report
      `_work/briefs/impl-db-template-auth-ingest.report.md`, every log
      under `$TMPDIR/dbt-ai-logs/`.) (d) THE LEAVING READING IS OWED to
      the master's window: it holds both slots and wants the manifest's
      rows removed in a committed-tree clone and a second battery started
      first in another; the lane took it not. WHAT LANDED: ten
      `dbtemplate.Copy` sites in the round's commit, twelve after FIX
      ROUND 1 and thirteen after FIX ROUND 2 below, each opened through
      `db.Open` with no
      Migrate. Zone A: `testDB` (`store_test.go`; `mwEnv`, `newRSEnv` and
      `newBearerTestEnv` follow it) and a new `dbtemplate_main_test.go`
      (`package auth`). Zone I: `newBareService` (`service_test.go`),
      `newTransformService` and `TestTransformDoesNotHoldWriter`
      (`transform_tx_test.go`), `metricsService`
      (`metrics_commit_test.go`), `ingestWorld`
      (`profile_harness_test.go`), `busyRetryDBs` and
      `TestBatchWaitsForForeignWriter` (`busy_retry_test.go`),
      `TestAttachmentLaneRetriesBusyThrough` (`busy_attachment_test.go`),
      `TestTier3CommitProbe` (`commit_probe_test.go`, its env gate kept)
      and a new `dbtemplate_main_test.go` (`package ingest`);
      `owner_shape_seed_test.go` untouched. One `Migrate` call remains
      in the two packages' tests: the seeder's (`owner_shape_seed_test.go`,
      its product). THE ORACLES:
      O5 by pid, green per package (`o5-auth.log`: the build line names
      pid 481801, the root gone after the exit, no root naming the pid;
      `o5-o7-ingest.log`: pid 480963, the same; the after readings name
      their pids 732765 and 774357, 0 roots after); O7 green, unchanged:
      the three foreign-writer tests BEFORE (`o7-before-ingest.log`, the
      base) 24.55, 16.36 and 18.29 s, AFTER (`o5-o7-ingest.log`) 17.04 s
      (the first asker, the one build), 1.34 s and 0.65 s; the routed
      families by name green through the devtool (auth, the 76 tests
      reaching `testDB`: `ok ... 970.174s`; ingest, the 153 reaching the
      five roots: `ok ... 581.340s`); O10, each suite green: the after
      readings. THE READINGS (design 8: `just testf '.' './internal/<pkg>
      -v' 60m`, a hand-taken slot, the probe on both sides, the clock
      beside it; the 3.7 method over each `-v` log, lane 1's
      `analyze.sh`): auth BEFORE of record `before-auth-2.log`
      (`e9314ebc`): probes 9.2 and 49.1, the clock 4078 MHz at the start
      then 600 to 2200, `ok ... 2004.840s` (33.4 min, 134 tests), the
      migration's floor 6.0 to 6.5 s, the cluster [5, 16) s 52 tests,
      mean 11.2 s, 29.0 percent of the wall; auth AFTER `after-auth.log`
      (`9a1ab335`): probes 27.9 and 13.9, the clock 1100 to 2000 MHz,
      `ok ... 548.321s` (9.1 min, 134 tests), the cluster gone (89 tests
      under 0.5 s; the 10 in [6, 20) s each named: the first asker's
      build, the two unrouted z7 tests, seven of the package's own
      bcrypt, rate-window and JWT work); 3.66x. ingest BEFORE
      `before-ingest.log` (`e9314ebc`): probes 35.3 and 7.3, the clock
      700 to 3000 MHz, `ok ... 1561.919s` (26.0 min, 191 pass, 3 skip by
      their own gates), the migration's cluster tight at 5.5 to 7.0 s (84
      tests), the cluster [5, 12) s 134 tests, mean 7.2 s, 61.4 percent
      of the wall (3.7's reading for triage: 56); ingest AFTER
      `after-ingest.log` (`9a1ab335`): probes 6.0 and 47.8, the clock
      2900 falling to 1000 MHz, `ok ... 219.642s` (3.7 min), the cluster
      gone (135 tests under 0.5 s; the 5 in [5, 12) s each named); 7.1x.
      A first before-auth (`before-auth.log`, 47.9 min at 400 to 800 MHz,
      its own AFTER probe line lost to the lane's error and a by-hand
      59.8 percent nine minutes after) is superseded; a first
      before-ingest was refused by its BEFORE probe (56.6 percent) and
      stopped in its compile. THE BOX: every cpu in the `powersave`
      governor all evening (A3 says never), the busy cores at 400 to 3000
      MHz of 4700 under a 64 W package limit (the throttle count 6438 at
      19:45, 6741 at 22:30; the cores at 60 to 64 C), which the probe
      cannot see; every reading's log carries its clock lines, and
      `clock.log` the box every 30 s. The master carried it to the owner
      at about 19:50. A COUNT THE DESIGN MISSED: a test that builds an
      env per subtest paid a migration per subtest;
      `TestRSJWTValidationMatrix` runs 21 subtests through `newRSEnv`,
      11.8 to 12.4 s a cell before and 0.39 to 0.44 s after (280.5 s to
      10.4 s); auth ran about 180 to 240 migrations a run, not its 76
      tests' worth. THE GATES: `go vet` on both packages 0; gofmt 0
      files; the suites green (the after readings); `just lint` RED once
      by the lane's own G301 (`os.MkdirAll(dir, 0o755)` in `ingestWorld`,
      counted 40 against 39) and GREEN after the fix (`0o750`, the
      test's own directory): `lint-baseline: green: 565 findings in 59
      keys, none above the baseline`; the vocabulary gate (3048 files);
      0 em-dashes on the added lines; the openspec validate (its line in
      the report). WHERE THE SPEC WAS SILENT, the lane's decisions for
      the review: (1) `ingestWorld` takes a directory its caller has not
      made (the open made it); the routed helper makes it before the
      copy, `0o750`; (2) the ingest `TestMain` sits in `package ingest`
      (a binary has one; either test package could carry it); (3) TWO
      FILES THE DESIGN DID NOT KNOW, flagged by the round outside zones
      A and I and ROUTED IN FIX ROUND 1 (the review's item 1):
      `internal/auth/lint_resources_z7_internal_test.go` and
      `internal/ingest/lint_resources_z7_internal_test.go`
      (`5fbabdcc`, the lint debt's Z7 wave, after the design's tree),
      whose `z7DB` opens and migrates a fresh file for five tests
      (auth's `TestRevokeAllForUserProceedsOnRowsErr` and
      `TestLintResourcesWrappedCauses`; ingest's
      `TestRefIndexForKeepsHighWaterOnRowsErr`,
      `TestMaintainTestRunCasesSkipsCaseListOnRowsErr` and
      `TestReplacementFailsBatchOnSupersededWalkErr`, all three through
      `z7Service`): no import cycle stood in their way (internal/db
      imports neither package); with item 1 landed
      the design's counts read 84 of 138 and 156 of 194 today (its way:
      `^func Test` without the `TestMain` the routing added; round 2's
      file carries the six); (4) a
      reading refused by its BEFORE probe is stopped at once and written
      not read; `driver.sh` applies the letter (three probe samples
      under 50 to admit, a retry while the log says refused or owed a
      repeat). THE REVIEW follows: a fresh-context GLM review under the
      owner's ruling of 2026-12-03; its mutation pointers are in the
      report.
      (FIX ROUND 1, 2026-12-03, the review of record
      `_work/briefs/code-review-db-template-auth-ingest.round1.md`,
      FIX-FIRST on ONE item: the two z7 files JOIN the routing. The
      reviewer's exact patch (`$TMPDIR/rv-dbtai-logs/m4-z7.patch`)
      applied verbatim in the clone: `z7DB` in both packages takes its
      file from `dbtemplate.Copy(t, t.TempDir(), "z7.db")` and opens it
      through `db.Open` with no `Migrate` (auth's file drops its
      `path/filepath` import; each gains the helper's); twelve
      `dbtemplate.Copy` sites; `grep -n "\.Migrate("` over the two
      packages' tests returns ONE line, the seeder's. THE FIVE TESTS BY
      NAME through the devtool, `-v`, under upstream's compile slot:
      `fix1-z7-ingest.json`: the build line names pid 1197988,
      `TestRefIndexForKeepsHighWaterOnRowsErr (12.70s)` (the first
      asker, the one build), `TestMaintainTestRunCasesSkipsCaseListOnRowsErr (0.50s)`,
      `TestReplacementFailsBatchOnSupersededWalkErr (0.55s)`,
      `ok ... 14.928s`; `fix1-z7-auth.json`: pid 1199501,
      `TestRevokeAllForUserProceedsOnRowsErr (21.98s)` (the build),
      `TestLintResourcesWrappedCauses (0.01s)` (18.77 s in the after
      reading), `ok ... 23.081s`; no root names either pid after the
      exit. THE FAMILIES once each (`fix1-family-auth.log`, 79 names
      run: the 78 and one no-database test the lane's grep credited:
      `ok ... 627.072s`; `fix1-family-ingest.log`: the lane's name list
      came out EMPTY (an awk reserved word), so the empty pattern ran
      the WHOLE package, 194 tests, `ok ... 265.251s`, a superset of the
      156: recorded as the accident it was). THE GATES: `go vet` on both
      packages 0 (`fix1-vet.log`); gofmt 0 files; `just lint` green
      with the round's own count, the fold adding no finding
      (`fix1-lint.log`: `lint-baseline: green: 565 findings in 59 keys,
      none above the baseline`); the vocabulary gate (3050 files); 0
      em-dashes on the added lines. A THIRD FILE THE DESIGN DID NOT
      KNOW, upstream only at `1612477d` (fix-lint-context wave 4, Z7)
      and so in neither the round's clone nor this brief:
      `internal/auth/context_detach_test.go`, whose `openRecordedDB`
      (`:96`; `db.Open` at `:101`, `Migrate` at `:106`) feeds six tests
      (`TestSessionTouchRunsDetachedFromRequest`,
      `TestSessionReapRunsDetachedFromRequest`,
      `TestIdleReapRunsDetachedFromRequest`,
      `TestKeyTouchRunsDetachedFromRequest`,
      `TestKeyLookupRunsOnTheRequestContext`,
      `TestMiddlewareKeyLaneHandsTheRequestContext`): the same shape
      (a plain fresh migration, then its pools rebuilt over the file's
      path), routable by the same three-line fold; flagged in the report
      with the exact lines, not touched here. The design's and the
      task's own lines for items 2 and 3 (zones A and I, task 4's (b))
      are the master's folds in the worktree; the exact replacement
      lines are in the report's FIX ROUND 1.)
      (FIX ROUND 2, 2026-12-03, the re-read of record
      `_work/briefs/code-review-db-template-auth-ingest.round2.md`:
      APPROVED-WITH-FOLDS, the code standing; ONE count fold and the third
      file joining. THE COUNT FOLD: the denominators above counted the
      `TestMain` the routing itself added (round 1's grep, `^func Test`,
      matches `func TestMain`); the design's way reads 132 and 194 at
      round 1's tree, and the fold is applied. THE THIRD FILE: the clone
      took origin's tip `a6fac78e` by a merge (`48305fb8`) to carry
      `internal/auth/context_detach_test.go` (`1612477d`); its
      `openRecordedDB` (`:98`) now takes its file from
      `dbtemplate.Copy(t, t.TempDir(), "auth-context.db")` and opens it
      through `db.Open` with no `Migrate` (its `path/filepath` import,
      the old line's only use, gone; the helper's import after
      `internal/model`); the recorded write pool is rebuilt over the
      copy's path as before. Thirteen `dbtemplate.Copy` sites; ONE
      `Migrate` call in the two packages' tests, the seeder's. THE SIX BY
      NAME through the devtool, `-v`, on the merged tree:
      `fix2-six-auth.log`: the build line names pid 1427479,
      `TestSessionTouchRunsDetachedFromRequest (18.56s)` (the first
      asker, the one build), `TestSessionReapRunsDetachedFromRequest (7.47s)`
      and `TestIdleReapRunsDetachedFromRequest (12.09s)` (their own idle
      windows), `TestKeyTouchRunsDetachedFromRequest (0.73s)`,
      `TestKeyLookupRunsOnTheRequestContext (0.33s)`,
      `TestMiddlewareKeyLaneHandsTheRequestContext (0.63s)`,
      `ok ... 40.982s`; a first run the same (`fix2-six-auth.json`, pid
      1418431, `ok ... 30.532s`); no "seam was never reached" line; no
      root names either pid after the exit. THE FAMILIES once each on the
      merged tree (which carries the auto-vacuum landing's `db.Open` DSN):
      auth, 85 names (the 84 and the loose grep's one no-database
      credit), `ok ... 411.579s` (`fix2-family-auth.log`); ingest, 156,
      `ok ... 158.134s` (`fix2-family-ingest.log`). THE GATES: `go vet`
      on auth 0; gofmt 0 files; `dev lint` (the merged tree's devtool,
      in the compile slot) green against the lowered baseline
      (`fix2-lint.log`: `lint-baseline: green: 405 findings in 46 keys,
      none above the baseline`), 0 findings naming the three files; the
      vocabulary gate (3061 files); 0 em-dashes. THE MERGE: the two
      `lint_resources_z7_internal_test.go` files merged by themselves,
      the auto-vacuum landing's DSN hunks beside this lane's, no shared
      line; against the tip the tree differs by the lane's files alone.)
- [x] 5. LANE 3, DB, QUERY AND OPS (zones D, Q and O; design 8 and 10;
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
      `TESTORAMA_SPECIMEN_COPY`). Query, ROUTED: five roots, three
      inline sites and `lint_resources_z4_internal_test.go` (`z4Service`,
      nine tests; the fix round of the code review: the shape the design
      routes, landed after its tree), no exception; never its three
      `*_postgres_test.go` files and `fts_dialect_test.go`'s Postgres
      test. Ops, ROUTED:
      three roots and seven inline sites (`usage_perf_test.go:101`,
      `:206`; `usage_rollup_test.go:33`, `:55`, `:129`, `:182`;
      `usage_wire_contract_test.go:73`); `usage_tx_test.go`
      (`newUsageTxDB`, two tests) and `lint_resources_z7_internal_test.go`
      (`z7DB`, one test), both the fix round of the code review;
      NEVER, NO-SCHEMA:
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
      (DONE 2026-12-04 for (a), (b) and (c); (d) OWED, the checkbox open
      for it: the clone `$TMPDIR/dbt-dqo-clone`, four commits of the bot on
      57d81f00 (the routing 5af4e8b1; the ops lease tests' clock through
      the seam 60546d69; an em-dash off a modified comment line 073b42ea;
      this note after them); the report
      `_work/briefs/impl-db-template-db-query-ops.report.md`, every log
      under `$TMPDIR/dbt-dqo-logs/`. THE BAR, stated before the readings
      as the task has it: a tenth of the wall, read over the ROUTABLE
      share (design 8). THE THREE BEFORE READINGS (each the alone command
      at `-race -count=1` through `just testf '.' './internal/<pkg> -v'
      60m`, under `GOFLAGS=-p=4 GOMAXPROCS=4`, in a race slot taken by
      hand, the house's probe on both sides, the 3.7 method over each log;
      the box at powersave throughout, its busy cores 900 to 2900 MHz of
      4700, lane 2's readings and the lint lanes' compiles beside it:
      named, not argued with; every probe under 50): db, `before-db.log`,
      `ok 809.833s` (13.5 m), 63 PASS, 3 SKIP (the env-gated specimen
      tests), 0 FAIL, probes 9.2 % and 12.3 %: the cluster this box's
      clock puts the migration in, [8, 16) s (the tests whose own work is
      near zero read 8.0 s), 42 tests, 58.5 % of the wall; THE ROUTABLE
      SHARE 2.8 % (2 of the 4 routable tests in the band, 22.6 s; the four
      tests' whole time 91.0 s, 11.2 % of the wall, named beside): BELOW
      THE BAR, RECORDED AND NOT ROUTED, no file of `internal/db` edited
      (its cluster is the INTERNAL-TEST class's and the upgrade walks', 31
      tests through `newAnalyticsTestDB`, `newMilestoneTestDB`,
      `busyTestDB` and `newMigratedDB`, which the cycle's ruling keeps
      from the helper); query, `before-query.log`, `ok 1505.977s` (25.1
      m), 225 PASS, 0 FAIL, probes 14.5 % and 11.2 %: the package is
      parallel (the sum 252 % of the wall), so the share of the wall reads
      above 100 %: the band [8, 42) s, 161 tests, 3191 s = 212 % of the
      wall and 84.1 % of the test time sum; the migration's floor, the
      fastest routable test, 8.15 s, 152 x 8.15 s = 82 % of the wall:
      ABOVE THE BAR, ROUTED; ops, `before-ops.log`, `ok 2173.134s` (36.2
      m), 119 PASS, 2 SKIP (`TestStorageViewReadPathBudget`, the
      detector's record-and-skip, 607 s; `TestUsageSpecimenBudgets`), 0
      FAIL, probes 15.3 % and 22.2 %: the band [8, 40) s, 90 tests, 62.6
      % of the wall; THE ROUTABLE SHARE 60.5 % (87 tests, 1315 s): ABOVE
      THE BAR, ROUTED. THE ROUTING (5af4e8b1): query's five roots and
      three inline sites through `dbtemplate.Copy` with no `Migrate`
      (`newCountingService`'s counting pool and the derived helpers on
      the copy's path) and a `dbtemplate_main_test.go` (`package query`;
      the `package query_test` file rides the same binary); ops's three
      roots and seven inline sites the same (`busyPair`'s foreign writer
      on the copy's path, O7) and a `dbtemplate_main_test.go`;
      `sqlitePassDB`, `TestUsageSpecimenBudgets` and every Postgres file
      untouched. THE AFTER READINGS, each under 1.25x its before: query
      at 5af4e8b1, `after-query.log` under 32 m, `ok 472.637s` (7.9 m,
      minus 68.6 %), 225 PASS, 0 FAIL, probes 28.0 % and 35.8 %: the
      cluster 161 to 17 (9 the `z4Service` tests of
      `lint_resources_z4_internal_test.go`, a site outside the zone as
      written; 2 the Postgres twins; 5 routable tests at their own cost;
      1 that reaches no database), the routable tests' whole time 3519 s
      to 395 s, the first asker `TestSetCaseDescriptionPinsAndRevises`
      carrying the build (12.18 s), the fastest routable test 0.29 s, O4
      IN THE FIELD (178 parallel askers under the detector, no report),
      O5 by pid (the root gone after the run's own exit, none naming the
      pid); ops, the first reading at 5af4e8b1 RED (`after-ops-1-red-lease.log`:
      `FAIL 498.451s`, 117 PASS, 2 FAIL, `TestClaimJobLeaseExclusivityAndSteal`
      and `TestRegistryStealAfterWorkerDeath`, each in under 0.3 s,
      probes 39.5 % and 6.2 %), THE FINDING NAMED: not the auto-vacuum
      stall (0 stalls in every after reading, and no SQLITE_BUSY line
      beyond `busyPair`'s own harness): the two lease tests stamp their
      leases with the wall clock read BEFORE the claim under TTLs of 50
      and 80 ms, and on a copy the first claim is the file's first write,
      the write pool opening its connection inside it (the DSN's pragmas,
      the WAL and shm files, the mmap): 130 to 200 ms under the detector
      against 0.18 ms on a fresh file after `Migrate`
      (`scratch-firstwrite.log`, the scratch test's source beside it), so
      the lease is born expired: 10 of 10 red on the copy at `-count=5`
      (`lease-copy-x5.log`), 10 of 10 green on the fresh path
      (`lease-fresh-x5.log`). The fix is the tests' mechanics through the
      seam the product already has (`ClaimJob`'s `now`,
      `RegistryOptions.Now`), `TestClaimJobStealMargin`'s shape beside
      them: a fixed `t0` and `t0.Add(...)` per claim, one hand-moved clock
      for both registries and the seed claim, the 200 ms sleep gone; no
      pool warmed, no product file touched (60546d69: 15 of 15 on the copy
      at `-count=5`, `lease-copy-fixed-x5.log`; 9 of 9 on the fresh path
      with the same patch, `lease-fresh-fixed-x3.log`). ops at 60546d69,
      `after-ops-2.log` under 46 m, `ok 665.903s` (11.1 m, minus 69.4 %),
      119 PASS, 0 FAIL, 2 SKIP as before, probes 15.0 % and 17.0 %: the
      cluster 90 to 5 (the two post-design sites' three tests,
      `sqlitePassDB`'s pass, and the first asker
      `TestAnalyticsRollupIncrementalAndIdempotent` carrying the build at
      11.96 s), the routable tests' whole time 1475 s to 77 s; the wall is
      now `TestStorageViewReadPathBudget`'s seed (483 s, the detector's
      skip), 183 s without it; O5 by pid. THE GATES (logs under
      `$TMPDIR/dbt-dqo-logs/`): `go vet` 0 for each package
      (`gate-vet-ops-2.log`, `gate-vet-query-2.log`, `gate-vet-ops-3.log`
      after the fix), gofmt 0 files; `dev test` thirteen tests through
      every ops root and inline site `ok 29.815s` (`fast-ops-focus.log`;
      with `-v`, `ok 39.769s`, O5 by pid, `fast-ops-focus-v-o5.log`);
      eighteen through every query root, derived helper and inline site
      `ok 237.294s`, 0 FAIL, O5 by pid (`fast-query-focus-v-o5.log`); `dev
      lint` ONCE, at the end, GREEN against the baseline (405 findings in
      46 keys, none above it, none on an added line, none in the two new
      files, `gate-lint.log`); the vocabulary gate (3060 files,
      `gate-vocabulary.log`); the openspec validate; 0 em-dashes on the
      added lines. THREE SITES OUTSIDE THE ZONE AS WRITTEN, arrived after
      the design's tree and NOT ROUTED, for the master's ruling (a design
      fold, or a change of its own): `usage_tx_test.go`'s `newUsageTxDB`
      (f9324896, two tests), `lint_resources_z7_internal_test.go`'s `z7DB`
      (5fbabdcc, one test) and `lint_resources_z4_internal_test.go`'s
      `z4Service` (1904d6c0, nine tests); their routing is one patch that
      applies clean at 57d81f00 (`dbt-dqo-logs/zone-widening.patch`), never
      committed. (d) THE LEAVING READING, OWED for ops and query (the
      sibling founded their rows, 25 m each): both slots with a real
      second battery at the same sha, the manifest edit in the clone (the
      master's), a box at speed and quiet; db has no row and no reading
      owed.
      (FIX ROUND 1, 2026-12-04, the GLM review's one fix-first item,
      `_work/briefs/code-review-db-template-db-query-ops.round1.md`: the
      three sites above are ROUTED at fbea92e0, the lane's own patch as the
      review ruled it sound, applied as it stood at c5564304; the static
      oracle over the two packages' tests names five `Migrate` left, each a
      Postgres twin's (`gc_postgres_test.go:46`,
      `badge_detail_postgres_test.go:57`, `conformance_matrix_postgres_test.go:69`,
      `fts_dialect_test.go:117`, `props_num_postgres_test.go:48`), none on a
      SQLite path, 21 `Copy` sites, no fresh-file open left; the twelve
      tests by name through the devtool: ops `ok 16.085s`, query `ok
      21.406s`, each root gone by pid after its run's own exit
      (`dbt-dqo-logs/fix1/`); gofmt 0, `go vet` 0, `dev lint` ONCE green
      against the baseline (405 findings in 46 keys, none above it, none in
      the three files); the five commits of the lane cherry-pick clean onto
      the origin's tip 8db74923 with `go vet` 0 (`fix1/mergecheck-vet.log`).
      (c) is not re-taken; the after readings stand for their trees; (d)
      stays owed. The lines of design 10's zones Q and O and of (b) that
      name the three files are the master's fold.)
- [x] 6. THE DOCS (zone C): `docs-site/docs/developers/test-strategy.md`,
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
      (DONE 2026-12-04, in the clone `$HOME/.tmp-ci/dbt-docs-clone` on
      the tip `98f0b15e`: the page `35435306`, this note the commit
      after it; the report `_work/briefs/impl-db-template-docs.report.md`;
      every log under `$HOME/.tmp-ci/dbt-docs-logs/`. WHAT LANDED:
      `docs-site/docs/developers/test-strategy.md` (801 to 1037 lines,
      +236): the manifest's section closes with `### The database
      template fixture`, this change's text FOURTH on the page, the
      three before it and the quarantine's paragraph being there (the
      page was free): the routed helper and the `TestMain` as the tree
      carries them (auth's `testDB`: `dbtemplate.Copy`, `db.Open`, no
      `Migrate`; `dbtemplate.Remove()` after `m.Run()`, a failed removal
      turning a zero code into one); the contract in six points (one
      build per binary and never across runs; the digest of the
      migrations set as the key, a migration added, renamed or edited a
      new template; the copy's contract; the ask failing loudly; the
      root and its owner lock; the removal on every exit path by its two
      agents, the proof by pid); which packages are routed (triage,
      auth, ingest, query, ops) and which are not, by class, with db
      recorded and not routed at a 2.8 percent routable share and the
      serial manifest's two rows named as leaving by their own law; what
      a copy changes for a test (the lanes' two findings); the reading
      that lets a row leave (the sweep at the measured `RACE_P`, both
      slots, no row left yet); the lanes' alone readings in a six-row
      table with their eleven logs under `$TMPDIR`, and the box's clock
      named (`powersave`, 1000 to 4078 MHz of 4700 in the logs' clock
      lines, the walls this box's). `DEVELOPMENT.md` (436 lines, +3/-3):
      the Catchup battery's row gains its clause, and the sentence under
      the table that lists the page's sections names the fixture. THE
      GATES: `just dev docs build` (strict, through the devtool, under
      `GOFLAGS=-p=4 GOMAXPROCS=4`) exit 0: 174 s with the page
      uncommitted on the tip (`docs-build.first-pass.log`, a cold clone's
      installs in it), 82 s again at the page's own commit `35435306`
      (`docs-build.log`: `docs build: lock taken`, `[SUCCESS] Generated
      static files in "build"`, 0 errors, 0 warnings, no tracked drift;
      the built page carries `#the-database-template-fixture` and the
      table); the
      oracle's grep (`oracle.sh`, `oracle-cites.txt`): 0 misses over 2
      recipes (`testf` in `just --list`; `_test-tier2`, underscore-prefixed
      and so absent from `just --list` by just's rule, resolved by `just
      -n` and cited at `justfile:376`), 3 justfile lines, 19
      `file:line` cites each landing on the symbol it names, 3 script
      and testutil paths, 3 Go files, 11 logs, 6 symbols, 2 env
      variables; `bash scripts/check-vocabulary.sh` OK (3063 files); 0
      em-dashes over the diff; the one heading added in sentence case;
      `just dev lint` ONCE, last: `lint-baseline: green: 404 findings in
      45 keys, none above the baseline`. ONE CITE PENDS THE LANES'
      LANDING: `internal/auth/dbtemplate_main_test.go`, cited by name
      for the `TestMain` the page shows, is in the auth/ingest lane's
      clone (`dbt-ai-clone` at `1b67b2d1`) and lands with zone A, before
      zone C by task 8's order. WHERE THE SPEC WAS SILENT: (1) a `###`
      subsection at the end of the manifest's section (the rig's shape
      under the load contract), not one paragraph: the brief's list runs
      236 lines; (2) four words in the sentence under `DEVELOPMENT.md`'s
      table that lists the page's sections, a clause beside the row;
      (3) the page carries the lanes' two findings as the developer's
      "what a copy changes for a test": a copy's connections are opened
      by the test's own first statements (the ops lease tests' clock
      through the product's seam), and the `auto_vacuum` lock a read
      connection met, fixed in the product (`internal/db/db.go:201`)
      with no workaround in the fixture; (4) triage's readings as its
      lane recorded them: its after of record (`after-3.log`, 18.4 min)
      was taken on a tree carrying the warm-up the master ruled does not
      land, so the page says the landing tree's reading is owed beside
      the before at speed; (5) the page's OLDER `justfile:` cites, 28 of
      them, have drifted with the justfile's growth (each lands at the tip
      in another recipe's body, on a comment or on a blank line) and are
      not edited here (outside this task's letter; the micro change's):
      `justfile:370` for
      `_test-tier2` (now `:376`), `:589` for `_test-full` (`:599`), `:855`
      for `testf` (`:868`), `:1098` for `_docs-build` (`:1117`), `:361`
      for `RACE_P` (`:366`); the new text cites the tip's lines. The
      review follows: GLM, ruling 1.)
- [x] 7. THE CODE REVIEW (sonnet, fresh context, per lane; the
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
- [x] 8. THE MASTER LANDS by strict pathspec (zones H, then T, A, I,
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

## THE READINGS OF RECORD and the landing note (the master's, 2026-12-04 07:12 by the box clock)

Task 3, the reading that decides (`_work/briefs/impl-db-template-landing.report.md`;
logs under `$HOME/.tmp-ci/dbt-landing-logs/`; both race slots held,
probe first and last, the governor `powersave`):

| Reading | Wall | PASS | Probes | The 6 s cluster |
|---|---|---|---|---|
| (a) before, triage alone at `-race` | `ok 2553.794s` (42 m 34 s) | 405 | 1.0 / 0.5 | 209 tests, 54.7 percent |
| (d) leaving, triage alone at `-race` | `ok 417.161s` (6 m 57 s) | 405 | 1.7 / 0.5 | 1 test |
| (d) the sweep's leg at `RACE_P` | `ok 437.564s` (7 m 18 s) | | 1.0 / 5.5 | |

UNDER 20 m in the sweep (437.6 s against 1200 s): nothing is sharded,
the triage row left the manifest at the landing. The before wall is
42.6 min, not 3.7's 36.3 (405 tests, 39 more); a first before reading
was VOID by the rule (a web lane's uncapped `vitest run` beside it:
load 32; `TestSeedScanCostPerThousandProjects` red at 4.9 s under the
saturation, green at 4.0 s on the quiet re-take). THE OWNER'S ANSWER (2026-12-04,
about 07:40 by the box clock, verbatim, on the master's suggestion to
confirm: "Do the 3 points as u suggested"): confirmed, under 20 m;
no sharding change; the manifest row stays removed. The task closes
with the reading and the answer.

Task 8: landed by strict pathspec as the landing train assembled it
(`dbt-landing` at 08461dbb: zones T, A, I, Q, O, C and the folded
reviews, cherry-picked as f319d5e5 to 7a105af4; one real conflict in
`internal/ops/jobs_test.go`, the branch's lint forms over the lane's
routing); triage's row removed from `scripts/test-heavy.txt`; build,
vet, gofmt, `just dev lint` once (39 findings in 14 keys, none on a
landed line), the vocabulary gate, the validator green. OWED, never
silent: the committed-tree battery (`just check committed-full`, whose
sweep prints triage's `ok` line under 20 m and each remaining row's
own), scheduled after `add-plugin-supplied-rules`' fix round 4 lands
(its dated OpenAPI copy turns the battery's docs leg green); the
leaving readings of auth, ingest, query and ops in the sweep's own
lines (tasks 4 and 5's "(d) OWED") read from that battery's log; the
archive follows it.

## THE LEAVING READINGS OF RECORD AND THE ARCHIVE (the master's note, 2026-12-05)

Tasks 4 and 5's owed (d), read from the committed-tree legs of
2026-12-05 (`_work/briefs/final-battery-2026-12-05.report.md`):
THE SWEEP's own lines, quiet (`$TMPDIR/frb-quiet-1448.log`): triage
720.3 s (from 36.3 min before the fixture), auth 385.9 s, ingest 127.4
s, ops 518.3 s, query 342.9 s; SLOT-HELD, two batteries at once
(`$TMPDIR/frb-held-1-1712.log`, `frb-held-2-1712.log`): triage 964 s,
auth 436.6 and 435.9 s, ingest 133.9, ops 370.4 and 371.5, query 235.3
and 244.3; every ceiling carries; db, NOT ROUTED by its bar, cut the
sweep's alarm in the first held pair and was founded a heavy row
(07640f57: 722.6 s held as a row, 48 percent of its ceiling): the
follow-up its design 8 foresaw (the migration chain's cost under
-race). Task 8's oracle: the sweep's ok lines (61), the removed row's
ok line under 20 m (triage), each remaining row's ok line under its
ceiling (quiet and held), the legs after the battery (the web leg with
its two allowed reds and its Errors line named in the ledger, the
builds, the strict docs), the vocabulary gate; the ledger's two fixture
entries closed by this landing. Archived.
