# Add the database template fixture: the migrations run once per test binary and each test copies the file

## Why

THE ADVICE (openspec/advice/2026-11-29-open-questions.md, Q14, step
3), verbatim: "add-db-template-fixture. Lane 1: the helper in
internal/testutil/dbtemplate, migrate once per test binary and copy
the file per test. Then lanes per package fixture (triage / auth+ingest
/ db+query+ops), two at a time. Each package leaves test-heavy.txt
when it fits 20 m at RACE_P. Shard triage's binary only if it still
does not." Its "what would change my mind", verbatim: "if RACE_P=4
still cuts db, query or ops quiet, they have their own fixture cost.
Measure them like task 3.7 did before adding them to the template
lanes." Both written under the owner's delegation, verbatim: "Keep
finishing all open tasks, use opus advisor if u have questions." This
change is the advice's step 3, the third of the three that remove the
race battery's ceiling structurally: `fix-race-battery-shape` (step 1)
bounds the battery and founds the heavy-package manifest,
`fix-load-class-reds` (step 2) fixes the reds under load, this change
pays the manifest's rows, and the composite index for the seed scan
(step 4) is a change of its own. This change is the OWNER of
`scripts/test-heavy.txt` (the sibling's design 4.4): the list only
shrinks, and each package leaves it when it fits 20 m at `RACE_P`.

THE MEASURED COST (the test strategy's task 3.7, `2b3ebb8e`; its
ledger entry). Under `-race` on a quiet box the triage package takes
36.3 minutes for 366 green tests, and its fixture is the reason: every
test that needs a database opens a fresh SQLite file and runs the
embedded migrations into it, at 4.6 to 5.8 s per test under the
detector (`internal/triage/consumer_test.go:31` into
`internal/db/db.go:258`); 210 of the 366 tests sit in the 5 to 6.5 s
cluster, about 20.6 of the package's 35.7 minutes, 56 percent. The
reviewer's figure for the owner: a once-migrated template copied per
test would cut about 14 minutes and leave about 22, still over the
sweep's 20 m, so triage needs the template AND its binary sharded like
the server package's before it fits.

THE SIX CUTS (the lane gate, `$TMPDIR/ats-gates-check.log`, a
committed-tree clone at `1974fc75`): the twenty-wide race sweep cut six
packages at the 20 m ceiling, `internal/auth` 1200.228 s, `internal/db`
1200.375 s, `internal/ingest` 1200.234 s, `internal/ops` 1201.517 s,
`internal/query` 1200.587 s and `internal/triage` 1204.216 s. The
sibling change reads the cut as oversubscription and bounds the
battery. The fixture is the structural cost underneath triage's, and
underneath auth's and ingest's (the serial manifest's two rows,
`scripts/test-serial.txt:50` and `:57`, name it as their cost and this
fixture as "the real fix"). Whether db, query and ops carry a fixture
cost of their own is the advice's open reading: they are measured
before they are routed, never assumed.

WHAT EXISTS (verified in the tree at `feaa1b69`, by reading; no run).
One open-and-migrate path production uses: `db.Open`
(`internal/db/db.go:131`) opens a SQLite file with the pragmas of the
discipline, and `(*DB).Migrate` (`db.go:258`) runs the embedded goose
set (`internal/db/migrations/*.sql`: 62 files, versions 00001 to
00059, nine dialect-split pairs) through `goose.NewProvider` and
`provider.Up`. Every package that needs a database in a test has its
own helper that calls the two on a fresh file under `t.TempDir()`:
triage has three root helpers and one inline site feeding 273 of its
366 tests; auth has one root feeding 75 of 130; ingest has five
helpers and five inline sites feeding 151 of 191; db has two helpers
on the production path beside a family of upgrade tests that drive
goose for their own down-and-up walks, 46 of 64 reaching a database;
query has five helpers and three inline sites feeding 154 of 213, with
178 `t.Parallel()` calls; ops has four helpers and seven inline sites
feeding 99 of 118 (the eighth site is a specimen instrument, not
routed; design 1.3 carries the counts and their method).
`internal/testutil/` holds one package today, `wait`, under the zone H
guard that keeps the directory test-only.

## What changes

1. ONE TEST-ONLY HELPER, `internal/testutil/dbtemplate`: the embedded
   migrations run ONCE per test binary into a template file, through
   the same open-and-migrate path production uses; each test copies
   the template file instead of migrating. The template is keyed by a
   digest of the migrations set (names and bytes, through the exported
   `db.MigrationsFS`), so a new or edited migration never reuses a
   stale template. The template lives under a root the binary owns and
   is removed on the binary's every exit path (law L5): by the
   binary's `TestMain` after the run, and where the binary cannot run
   it (a test's timeout), by the next build, which sweeps the roots of
   dead owners (each root carries its maker's pid and lock). Design 2
   to 7.
2. THE LANES, in the advice's order, two at a time: triage; auth and
   ingest; db, query and ops. Each lane routes its packages' test
   helpers through the helper and touches nothing else: never a
   product file, never a migration, never the justfile. A test whose
   subject is the migration path itself (the upgrade tests' pre-states,
   crash resumes and down walks), a test that opens a file with no
   schema for its own subject (the pool test, the one-shot pass that
   migrates), a test that opens a copy of an owner-shape specimen
   (the evidence instruments) and an internal test of `internal/db` (a
   `package db` file, which Go refuses to wire to the helper) keep their
   own path and are named in their lane's zone. Design 10.
3. THE READINGS: each package's `-race -count=1` run before and after,
   on a quiet box, inside a race slot, its per-test fixture cost read
   by the test strategy's 3.7 method (the cluster of tests that pay
   the migration, the package's wall time). Lane 3 is ADMITTED by its
   before reading (design 8): a package whose reading does not name
   the migration as its cost is recorded and not routed, and the
   reading goes to the owner as the advice's "what would change my
   mind".
4. THE MANIFEST: each package leaves `scripts/test-heavy.txt` when its
   leaving reading shows it finishing under 20 m at `RACE_P` on a
   quiet box with the slot held (the sibling's own letter for a row's
   removal), the reading recorded in the task. The file has one
   writer, the master, at each lane's landing (design 9). Triage's
   binary is sharded ONLY if its leaving reading still does not fit: a
   change of its own (Follow-ups), opened when the reading that decides
   (task 3) shows the package over, whose first act is its own delta;
   this change edits no justfile line.
5. THE DOCS: the strategy page's manifest section gains the template's
   paragraph and the page this change's paragraph, FOURTH among the
   changes in flight (after `fix-lint-gate`, `fix-race-battery-shape`
   and `fix-load-class-reds`; the quarantine's paragraph is on the page); `DEVELOPMENT.md`'s
   battery rows say the same in a clause.

Out of scope, named with the reason (design 13): the Postgres suites
(the `*_postgres_test.go` twins, which skip with a note when docker is
unavailable, and the static `it_postgres_rebind_sweep_test.go`, which
opens no database); the server package (its own slice, its own bound,
not among the six); the serial manifest's two rows (they leave by
their own law, a rig reading); the justfile (the sibling's file until
it landed; this change needs no recipe); a template shared across runs (a sibling's state, design 2).

## Capabilities

### Added capabilities

- `test-harness`: "A migrated test database is a copy of a template
  migrated once per binary" (the template's contract: once per binary;
  the digest; the copy; the database with no test rows; the seed after
  the copy; the second connection; a routed package's fresh migration)
  and "A database fixture's template is removed on every exit path"
  (the removal, law L5's shape for this fixture).

### Modified capabilities

- None today. `ci-release`'s "The heavy-package manifest" (founded by
  the sibling change) already names this change as the list's owner
  and already states the removal this change performs ("a row is
  removed by the change that makes the package finish under the sweep's
  ceiling at `RACE_P` on a quiet box with the slot held"), so its
  letter does not change and no delta is written for it. If triage's
  sharding is admitted by its reading, the sharding change's first act
  is a delta of its own (the sharded package leaves the sweep as the
  server's did, its row removed because the sweep no longer runs it),
  reviewed before any code (design 9).
- `storage`: not touched. The template changes how a TEST obtains a
  database, never how a database is opened: `db.Open` and `Migrate` are
  called, not changed.
- `test-strategy`: not touched. Its laws are applied (L3, L4, L5 and
  R6's quiet fact), not amended.

## Impact

- `internal/testutil/dbtemplate/` (new: the helper, its unit tests, a
  zone guard; test-only, under the existing zone H guard).
- The six packages' `*_test.go` helpers that open a database, by lane
  and by file (design 10): triage's four files and its `TestMain`;
  auth's one helper file and a `TestMain`; ingest's seven files and a
  `TestMain`; then, as lane 3's readings admit, db's, query's and ops'.
  Never a product file, never a migration, never the justfile.
- `scripts/test-heavy.txt`: rows removed, one per package that fits;
  never a row added, never a ceiling raised.
- `docs-site/docs/developers/test-strategy.md` (the manifest's section;
  fourth in the page's order), `DEVELOPMENT.md` (the battery rows).
- No product behaviour, no API, no migration, no schema change.

## Open questions

None. Two readings may open one, and each is put to the owner with its
table, never decided in a lane: a package of lane 3 whose before
reading names a cost other than the migration (the advice's "what
would change my mind"), and triage's sharding if its leaving reading
still does not fit 20 m.

## Follow-ups

Each is a change of its own, for the master to open; none returns to
the ledger.

- TRIAGE'S SHARDING (the advice: "Shard triage's binary only if it
  still does not"): opened when task 3's reading shows the package
  over 20 m at `RACE_P` with the template. Its zone: the justfile (the
  sweep's list, and a sharded step shaped like the server battery's:
  `go test -list` dealt round-robin into shard processes, each under
  its own ceiling inside the slot, the profiles merged) and a
  `ci-release` delta of its own for the manifest requirement; its first
  act is that delta, and it lands after `fix-race-battery-shape`, the
  justfile's owner.

- THE COMPOSITE INDEX FOR THE SEED SCAN (the advice's step 4): a new
  migration, the triage owner's, with an EXPLAIN oracle
  (`internal/triage/seed_job.go:651`, a temp B-tree per 500-row chunk;
  the ledger's entry from the same 3.7 table).
- THE SERIAL MANIFEST'S TWO ROWS (`scripts/test-serial.txt:50` and
  `:57`): their reasons name this fixture as "the real fix"; they
  leave by their own law, green in Tier 1's parallel sweep under the
  rig, a reading of `just test-saturated` this change does not
  schedule.
- THE PACKAGES OUTSIDE THE SIX that open a database per test
  (`internal/blobledger`, `internal/schedule`, `internal/links`,
  `internal/snapshot`, `internal/config`, `internal/reports`,
  `internal/commands/full`): they fit the sweep today; they may route
  through the same contract when a lane next touches their helpers.
