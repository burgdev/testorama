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
