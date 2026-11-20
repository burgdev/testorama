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

#### Scenario: A manifest entry goes stale

- **WHEN** a change removes or renames a test named in
  `scripts/server-smoke-it.txt`
- **THEN** Tier 1 fails with a message naming the stale entry, and the
  change replaces the entry with the removed test's merged target
  before landing



### Requirement: Slow-family valve

Tier 2's carve-out SHALL be the committed manifest
`scripts/server-slow-it.txt` (exact Test-name prefixes). A prefix that
matches no test SHALL fail the battery (the manifest stays honest).
The carve applies ONLY where TESTORAMA_SKIP_SLOW=1 is set; `just
test-server` and Tier 3 always run the full list. The security sweep
families SHALL NOT be carved from Tier 2.

#### Scenario: The carve-out applies

- **WHEN** Tier 2 runs with TESTORAMA_SKIP_SLOW=1
- **THEN** tests matching `scripts/server-slow-it.txt` prefixes are
  skipped while every other test — security sweep families included —
  runs



### Requirement: Coverage in Tier 2

Tier 2 SHALL run the Go tests with `-cover` and merge every battery
shard profile with the rest-packages profile into a single profile
file, printing the total coverage percentage. CI SHALL upload the
profile as an artifact.

#### Scenario: The merged profile reports the total

- **WHEN** Tier 2 completes its battery shards
- **THEN** the shard profiles and the rest-packages profile merge into
  one file and the run prints the total coverage percentage



### Requirement: Per-process baseline DB

The server IT harness SHALL build ONE migrated SQLite schema per test
binary (lazily, on first use) and every `newEnv` SHALL copy it instead
of running the migration chain per test. The baseline SHALL be
migrated but EMPTY (no seeded rows — tests keep from-scratch
semantics). `TESTORAMA_NO_BASELINE_DB=1` SHALL restore per-test
migration (the bisection valve).

#### Scenario: A new env copies the baseline

- **WHEN** a test binary's first `newEnv` runs
- **THEN** the harness builds the migrated empty schema once and the
  env receives a copy, keeping from-scratch test semantics without
  per-test migration



### Requirement: Parallel where isolated
ITs that own their state (isolated temp SQLite + fs storage, dynamic ports) SHALL carry
`t.Parallel()`. ITs that mutate process environment variables or share process-global state
(the upload-lease live plane, the login rate limiter) SHALL stay serial. The shard battery
SHALL bound in-shard concurrency (`SERVER_SHARD_PARALLEL`, default 6).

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
The web SPA's initial JavaScript payload (the entry chunk plus its static vendor chunks, gzipped) SHALL stay
under 300KB. The vendor split SHALL assign chunks from the entry's static node_modules
closure (package identity from the last node_modules path segment, never substrings); a
vendor module that statically imports app code SHALL disable the split (automatic chunking
fallback) rather than risk a cross-chunk cycle.

#### Scenario: The budget holds on a web build

- **WHEN** the SPA production build completes
- **THEN** the gzipped entry chunk plus its static vendor chunks stay
  under 300KB and the check fails the build when exceeded

### Requirement: Parity capture proves selection

The parity screenshot chore SHALL prove, before capturing any
*-selected pair, that the intended test node is actually selected (the
detail pane rendered for it), and SHALL fail loudly when the selection
cannot be made — never capture a silently unselected pair.

Rationale: the recorded awesome-selected capture gap — the
best-effort text-click fallback can miss, weakening the pair evidence
without any signal.

#### Scenario: The awesome tree selection lands

- **WHEN** the chore selects a node in the vendored awesome report
- **THEN** the capture waits for the node's detail surface to render
  and only then screenshots

#### Scenario: The selection cannot be made

- **WHEN** the node row cannot be located or the detail pane does not
  render within the timeout
- **THEN** the chore fails with an error naming the view and node — no
  screenshot is written for that pair



### Requirement: Unit-test subsumption trim

The server suite SHALL drop non-server unit tests whose every
assertion an integration test already exercises end-to-end, and SHALL
keep unit tests that pin assertions no integration test pins or that
test pure functions without integration reachability.

Rationale (owner ruling, verbatim): "1a, do unit drops" — option 1a
accepts 578 server ITs as the floor; the unit-trim pass is the
remaining half of the original "integration tests should cover most"
ruling.

#### Scenario: A unit test fully covered by an IT

- **WHEN** a non-server unit test's assertions all appear in an
  integration test exercising the same code path end-to-end
- **THEN** the unit test is dropped and the drop table records the
  subsuming IT

#### Scenario: A unit test pinning an un-covered assertion

- **WHEN** a unit test asserts an edge case no integration test
  exercises
- **THEN** the unit test is kept

#### Scenario: Coverage floor

- **WHEN** the trim completes
- **THEN** Tier 2 coverage remains at or above the 79.9% bar
