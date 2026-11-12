# ci-test-tiers Specification

## Purpose
TBD - created by archiving change add-ci-speed. Update Purpose after archive.
## Requirements
### Requirement: Three-tier verify ladder

The repository SHALL expose exactly three verify tiers through `just`:

- `just test` (Tier 1, target <5 minutes): all pure unit tests + web
  vitest + the curated smoke IT manifest, with NO race detector;
- `just check` (Tier 2, target ~15-20 minutes): Tier 1's coverage at
  -race across every package, the full ingest/query/db/auth packages,
  the security sweeps, with the slowest wall-clock server IT families
  carved out through the slow-family manifest, plus a merged coverage
  profile and its printed total;
- `just release` (Tier 3): everything — the full IT battery with no
  carve-outs, e2e, journeys, dogfood, the full web gates, and the docs
  build.

The version-cut flow SHALL be `just release cut [major|minor|patch]
[--pre rc|beta|alpha]` (it tags a release and never runs tests).

#### Scenario: PR and merge gates
- **WHEN** CI runs on a pull request
- **THEN** it runs Tier 2 (`just check`) and uploads the merged
  coverage profile as an artifact
- **WHEN** CI runs on a push to main
- **THEN** it runs Tier 3 (`just release`)

#### Scenario: No test is deleted by the ladder
- **WHEN** any test exists in the server package
- **THEN** it runs in Tier 3; Tier 2 excludes at most the manifest-listed
  slow families; Tier 1 includes at least the smoke manifest

### Requirement: Smoke IT manifest

Tier 1's server-package IT set SHALL be the committed manifest
`scripts/server-smoke-it.txt` (one exact test name per line, covering
login/auth, upload, report, tree, defects CRUD, and API/lifecycle
sanity). A manifest entry that no longer matches a test in the package
SHALL fail the tier with an actionable message (replace the entry in
the same change that removed the test).

### Requirement: Slow-family valve

Tier 2's carve-out SHALL be the committed manifest
`scripts/server-slow-it.txt` (exact Test-name prefixes). A prefix that
matches no test SHALL fail the battery (the manifest stays honest).
The carve applies ONLY where TESTORAMA_SKIP_SLOW=1 is set; `just
test-server` and Tier 3 always run the full list. The security sweep
families SHALL NOT be carved from Tier 2.

### Requirement: Coverage in Tier 2

Tier 2 SHALL run the Go tests with `-cover` and merge every battery
shard profile with the rest-packages profile into a single profile
file, printing the total coverage percentage. CI SHALL upload the
profile as an artifact.

### Requirement: Per-process baseline DB

The server IT harness SHALL build ONE migrated SQLite schema per test
binary (lazily, on first use) and every `newEnv` SHALL copy it instead
of running the migration chain per test. The baseline SHALL be
migrated but EMPTY (no seeded rows — tests keep from-scratch
semantics). `TESTORAMA_NO_BASELINE_DB=1` SHALL restore per-test
migration (the bisection valve).

### Requirement: Parallel where isolated

ITs that own their state (isolated temp SQLite + fs storage, dynamic
ports) SHALL carry `t.Parallel()`. ITs that mutate process environment
variables or share process-global state (the upload-lease live plane,
the login rate limiter) SHALL stay serial. The shard battery SHALL
bound in-shard concurrency (`SERVER_SHARD_PARALLEL`, default 6).

#### Scenario: A new isolated IT
- **WHEN** a new IT boots its own env via newEnv and does not mutate
  process-global state
- **THEN** it calls `t.Parallel()` as its first statement and runs
  concurrently inside its battery shard

#### Scenario: Proven-unsafe families stay serial
- **WHEN** an IT family fails in parallel and passes serial (bisection)
- **THEN** its file is reverted to serial with a comment naming the
  shared state, not deleted from any tier

### Requirement: SPA initial payload budget

The web SPA's initial JavaScript payload (the entry chunk plus its
static vendor chunks, gzipped) SHALL stay under 300KB. The vendor
split SHALL assign chunks from the entry's static node_modules
closure (package identity from the last node_modules path segment,
never substrings); a vendor module that statically imports app code
SHALL disable the split (automatic chunking fallback) rather than
risk a cross-chunk cycle.

