# test-harness Specification (delta)

## ADDED Requirements

### Requirement: A migrated test database is a copy of a template migrated once per binary

A test that needs a migrated SQLite database SHALL take it as a copy of
a template that the test binary migrated once, through the test-only
package `internal/testutil/dbtemplate`, and SHALL NOT run the embedded
migrations per test. The template SHALL be built by the open-and-migrate
path production uses (`db.Open`, then `(*DB).Migrate`) and by nothing
else: the helper SHALL run no migration logic of its own and no SQL
beyond its one checkpoint. The template SHALL be keyed by a digest of
the migrations set (the name and the bytes of every file the set
shows the SQLite dialect), so that a migration added, renamed or
edited means a new template and never a reused one. The build SHALL
run once per binary under a once, and every test in the binary, the
parallel ones included, SHALL receive a byte-identical copy of the
template in a directory of its own, opened through `db.Open` as the
fresh file was. A copy SHALL be what a fresh `Migrate` leaves a file:
the schema, the migrations' own rows and no row a test wrote; a test
that needs rows SHALL seed them into its copy after the copy, and the
template SHALL NOT be written after its build. The template SHALL
live under a root the binary owns and SHALL NOT be shared across
binaries or runs. A failed build SHALL fail every test that asks,
naming the migration and its error, and SHALL never serve an empty or
a partial template. The build SHALL run under a context of its own,
never the first asking test's, and the copy SHALL be refused when the
file it would write exists: the ask SHALL fail naming the path and
SHALL write nothing over it. A package routed to the template SHALL
open no fresh migration in its tests, except a migration-path test, a
no-schema test, a baseline-copy test or an internal test of the
package the helper imports (a `package db` file, which Go refuses to
wire to the helper), each named in its lane's zone.

#### Scenario: The first test asks

- **WHEN** the first test of a binary asks for a database
- **THEN** the embedded migrations run once into the template through
  `db.Open` and `Migrate`, and the test receives a copy; the next
  test's copy runs no migration

#### Scenario: Parallel tests ask at once

- **WHEN** tests marked `t.Parallel()` ask from many goroutines while
  the build runs
- **THEN** the migrations run once, every test receives a copy whose
  bytes equal the template's, and a run under the race detector
  reports no race

#### Scenario: A migration is added, renamed or edited

- **WHEN** a migration of the embedded set is added, renamed or edited
- **THEN** the digest differs, the template built from the new set is a
  new file, and a copy carries the change (a scratch table added by a
  scratch migration is listed by the copy's `sqlite_master`)

#### Scenario: The key is less than the set

- **WHEN** a key is the largest migration number in the set alone (the
  named mutant), and two migration sets differ in one existing file's
  bytes, then in a file's name
- **THEN** the two keys read equal while the digest's keys differ, in a
  unit test over two in-memory sets (the mutant red, in tree); an
  added file changes both keys, and no copy can go red against the
  mutant, since a binary builds only from the set it embeds

#### Scenario: A copy against a fresh migration

- **WHEN** a copy's `sqlite_master` rows and its `goose_db_version` rows
  (`version_id`, `is_applied`; never `tstamp`, which goose sets to the
  current time at each run) are compared with a file migrated freshly
  through `db.Open` and `Migrate` in the same test
- **THEN** the rows are equal, and the file-level pragmas (`journal_mode`,
  `auto_vacuum`, `page_size`, `encoding`) are equal

#### Scenario: A test needs a database with no test rows

- **WHEN** a test asks for a database to start from
- **THEN** its copy holds the schema and the migrations' own rows, and
  no row any test wrote

#### Scenario: A test seeds rows

- **WHEN** a test inserts rows into its copy
- **THEN** they are in that copy only, and the next copy has none of
  them

#### Scenario: A test opens a second connection on the file

- **WHEN** a test opens a second connection on the path the helper
  returned (a foreign writer holding the lock)
- **THEN** it sees what it saw on its fresh file, and the foreign-writer
  tests pass unchanged

#### Scenario: The build fails

- **WHEN** a migration of the embedded set fails
- **THEN** every test that asks fails naming the migration and its
  error, and no template is served

#### Scenario: The copy's path exists

- **WHEN** a routed helper asks for a copy at a path that already exists
- **THEN** the ask fails naming the path, and the file is left as it was

#### Scenario: A product file imports the helper

- **WHEN** a product file under `cmd/` or `internal/` imports the
  package, or the package enters a product binary's closure
- **THEN** the zone H guard fails naming the file and the package

#### Scenario: A routed package opens a fresh file and migrates it

- **WHEN** a test of a routed package opens a fresh file and migrates
  it, and the test is not named in its lane's zone as a migration-path
  test, a no-schema test, a baseline-copy test or an internal test of
  the package the helper imports (a `package db` file, which Go
  refuses to wire to the helper)
- **THEN** the review returns a fix verdict naming the test

### Requirement: A database fixture's template is removed on every exit path

The template's root SHALL be removed on every exit path of a routed
test binary, by two agents. The helper SHALL record the root in a
package variable before the first fallible step after creating it,
SHALL write the binary's pid into an owner file inside the root and
SHALL hold an exclusive lock on that file for the binary's life, and
the package's `TestMain` SHALL call the helper's removal after the
tests have run and before the exit; a failed removal SHALL turn a green
run into a failed one and name the root. Where the binary cannot run
the removal (a test's timeout ends the run before the tests' runner
returns), the root SHALL be removed by the next build: each build
SHALL remove every root of the helper's naming under the temp root
whose lock it takes, and every root with no owner file past a minute
old, and SHALL leave every root whose lock is held. A package routed to
the template SHALL have a `TestMain` that makes the call, and a package
without one SHALL gain one whose only business is the removal. A
removal before any template was built, and a second removal, SHALL be
no-ops.

#### Scenario: The binary ends

- **WHEN** a routed package's run ends, by passes, by failures or by a
  test's timeout
- **THEN** no `testorama-dbtemplate-*` root of that binary remains under
  the temp root once the run ended by its own exit (no root names the
  run's pid in its owner file), and a root left by the timeout's run,
  which the binary could not remove, is removed by the next build as a
  dead owner's

#### Scenario: A build meets a dead owner's root

- **WHEN** a build finds a root whose lock it takes, or a root with no
  owner file older than a minute
- **THEN** it removes that root before making its own

#### Scenario: A build meets a live owner's root

- **WHEN** a build finds a root whose lock is held by a running binary,
  whatever the root's age
- **THEN** it leaves the root and makes its own beside it

#### Scenario: The removal fails

- **WHEN** the root cannot be removed after a green run
- **THEN** the binary exits non-zero, naming the root

#### Scenario: No test asked

- **WHEN** a run of a routed package asks for no database
- **THEN** the removal is a no-op and the run's exit code is the tests'

#### Scenario: A routed package has no TestMain

- **WHEN** a lane routes a package's helper and leaves the binary with
  no removal
- **THEN** the review returns a fix verdict, and a leaked root under the
  temp root is its evidence
