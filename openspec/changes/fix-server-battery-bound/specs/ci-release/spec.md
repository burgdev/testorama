## ADDED Requirements

### Requirement: The server ITs hash at the floor cost

The server package's test binary SHALL hash and compare login
passwords at `bcrypt.MinCost`, set once before its tests run, and the
timing dummy SHALL be derived at that same cost. Production binaries
and every other package's tests SHALL keep `auth.PasswordBcryptCost`
(12) for the hasher and the timing dummy alike. The setting SHALL be
lowerable only by a test-only setter that refuses outside a test
binary, refuses a value outside `[bcrypt.MinCost,
PasswordBcryptCost]`, and the timing dummy SHALL always carry the cost
in force; no non-test file SHALL call it. The server battery's bound
(`SERVER_SHARD_TIMEOUT`, 20 m), its shape and the slow-family manifest
SHALL be unchanged by this requirement.

#### Scenario: A server IT mints a floor-cost digest

- **WHEN** a server IT creates a user through the API and reads the
  user's stored digest
- **THEN** the digest's cost is `bcrypt.MinCost`

#### Scenario: Production keeps the law

- **WHEN** `internal/auth`'s tests mint a digest and derive the timing
  dummy with the setting at its default
- **THEN** the digest's cost is at least 12 and the dummy's cost is
  exactly 12

#### Scenario: The dummy moves with the hasher

- **WHEN** a test lowers the setting, mints a digest and derives the
  timing dummy, then restores the default
- **THEN** both carry the lowered cost while it is in force, and the
  dummy carries 12 again after the restore

#### Scenario: The setter refuses what it must not do

- **WHEN** the setter is given a value below `bcrypt.MinCost` or above
  12
- **THEN** it refuses, naming itself, and the setting is unchanged

#### Scenario: No production caller

- **WHEN** any non-test Go file of the module other than the setter's
  definition names the setter
- **THEN** the source-scan pin in `internal/auth` fails naming the file

#### Scenario: The committed-tree battery fits its bound

- **WHEN** the committed-tree battery runs the server battery's full
  list at its default shape on a quiet box with the slot held
- **THEN** every shard passes within 20 m, and each shard's time and
  margin are recorded

## MODIFIED Requirements

### Requirement: Per-process baseline DB

The server IT harness SHALL build ONE migrated SQLite schema per test
binary (lazily, on first use), and EVERY env root of the server
package's tests (every function that opens a fresh SQLite file for a
test environment) SHALL copy it instead of running the migration
chain. The from-scratch chain SHALL run in the baseline's builder
alone, outside the Postgres roots and any root the static oracle's
allowlist names with its reason (none today). The baseline SHALL be
migrated but EMPTY (no seeded rows — tests keep from-scratch
semantics), and the copy SHALL land only on a path that does not exist
yet: a boot over an existing database never overwrites it.
`TESTORAMA_NO_BASELINE_DB=1` SHALL restore per-test migration at every
root (the bisection valve).

#### Scenario: A new env copies the baseline

- **WHEN** a test binary's first env root runs
- **THEN** the harness builds the migrated empty schema once and the
  env receives a copy, keeping from-scratch test semantics without
  per-test migration

#### Scenario: Every env root boots from the copy

- **WHEN** any env root of the server package's tests opens its SQLite
  database
- **THEN** the database is a copy of the baseline and the root's
  `Migrate` call verifies a complete schema instead of building one,
  and a source scan of the package's test files finds no from-scratch
  migration outside the builder, the Postgres roots and the allowlist

#### Scenario: The fresh-boot count reads zero

- **WHEN** an env-booting test runs with the baseline in force
- **THEN** the harness's count of boots that found no schema reads
  zero, and the test binary logs the count at its end
