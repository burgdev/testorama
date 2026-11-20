# ci-release Specification

## Purpose

Building and releasing the repo: the three-tier verify ladder, integration hardening, bootstrap scaffolding, dogfooding, label-gated builds, and changelog and release automation.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `ci-test-tiers` — 9 requirements — the three-tier verify ladder and parity capture
- `integration-hardening` — 5 requirements — regression baselines and conservation invariants
- `project-scaffolding` — 4 requirements — single entry point, container image, CI pipeline, docs skeleton
- `dogfood-tests` — 3 requirements — the allure-go adapter and the dogfood CI lane
- `ci-build-labels` — 2 requirements — label-gated PR builds and the prerelease flow
- `ci-release` — 2 requirements — label-driven changelogs and tag-triggered releases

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
### Requirement: The regression baseline map
Every user-found integration bug SHALL be pinned by a regression test in
the cheapest tier that reproduces it, and the map (bug → pinning test,
name and file) SHALL live in one auditable place
(`internal/server/it_regression_baseline_test.go`). A map entry naming a
test that does not exist at the tree is a defect of the map; the map is
audited against the tree whenever the baseline changes.

#### Scenario: A new user-found integration bug lands

- **WHEN** an integration-level bug is found by a user
- **THEN** the fix's lane adds a regression pin in the cheapest tier that reproduces it and updates the map entry; the pin fails before the fix and passes after

#### Scenario: The map goes stale

- **WHEN** a pinned test is renamed or removed
- **THEN** the map is updated in the same change; a map entry naming a nonexistent test is treated as a broken pin
### Requirement: UI paths are a subset of the API golden
Every `/api/v1/...` request the web SPA can emit SHALL exist in the
committed OpenAPI golden (`api/openapi-v1.json`) as the same
(method, path-shape) pair. Extraction is lexer-based (comments skipped,
template interpolations normalized to path segments with ternary
alternatives expanded), covering string and template literals in
scripts and path-carrying attributes in templates. In-flight routes
riding an open openspec change MAY sit in a self-cleaning allowlist
whose entries name their owning change; an entry whose route has landed
in the golden fails the test until removed.

#### Scenario: The API renames a route the UI still calls

- **WHEN** a route the UI emits is renamed or removed from the golden
- **THEN** the contract test reds with the exact file:line of the UI call site

#### Scenario: The UI calls an undocumented surface

- **WHEN** a view or store emits a request against a path absent from the golden
- **THEN** the contract test reds — no silent undocumented-contract growth

#### Scenario: A consumer surface loses its wiring

- **WHEN** a core consumer surface (testruns list/detail, results, tree, cases, dashboards data, suggest, metrics) has no live UI call site
- **THEN** the reverse smoke reds — the hand-written-path failure mode cannot hide behind an empty view
### Requirement: Foreign-id ownership matrix
For every parameterized `/projects/{project}/...` API route — derived from the golden route table, so the matrix cannot silently shrink when routes are added — a request carrying a resource id that EXISTS under a different project SHALL answer
404 (or the route's documented non-404 contract: idempotent purge, upsert into the caller's
own namespace, honest empty list), and the response body SHALL NEVER carry the foreign
resource's data (leak markers assert the negative). Params the seed bundle cannot resolve
fail the matrix run — a new parameterized route MUST grow a seed.

#### Scenario: The lying 200 class

- **WHEN** a handler serves another project's row for a foreign id
- **THEN** the matrix reds twice: the status is neither 404 nor a documented accept, and the foreign marker appears in the body

#### Scenario: Hidden and deleted ids

- **WHEN** a resource is hidden or deleted under its owning project
- **THEN** its id answers 404 from the foreign project AND (for reads) from its own project without `?show=hidden`; a deleted id is dead everywhere

#### Scenario: Known gap discipline

- **WHEN** a route temporarily accepts a non-404 answer that leaks classification (existence/kind oracle)
- **THEN** the acceptance carries a KNOWN GAP note naming the defect and the removal condition; the gap is reported to the orchestrator as a fix-first candidate
### Requirement: Conservation invariants at the ingest→synthesis seam
After EVERY mutation path (batch upload, changed-content re-upload, explicit create+post+finish, result hide/unhide/delete, run hide/unhide/delete, snapshot export→corrupt→import replay), the stored run counters SHALL equal
an independent recomputation from the raw result rows (per-case latest visible attempt wins;
hidden attempts never happened; a case whose attempts disagreed is flaky) and the API SHALL
serve exactly the stored numbers. Every ingested attachment ref SHALL surface in the
synthesized result doc — top-level, step-nested at any depth, staged before/test/after, and
deduplicated same-content aliases — with step-scoped refs folded inline into their step's
children; every attachment link the doc surfaces SHALL resolve to the exact ingested bytes
(content-addressed), never a placeholder. Every history entry SHALL satisfy the viewer's
date predicate (stop > 0, or start > 0 and duration > 0).

#### Scenario: A mutation path forgets to re-derive

- **WHEN** any handler writes result rows without re-deriving the run's counters
- **THEN** the seam assertion reds: stored ≠ recomputed, regardless of which handler wrote the rows

#### Scenario: A step-nested attachment is dropped

- **WHEN** an allure2 result attaches files inside nested steps or staged before/after groups
- **THEN** every ref appears in the synthesized doc (inline in its step, and in the attachments array) with byte-exact blob content

#### Scenario: Snapshot import restores corrupted counters

- **WHEN** a project's stored counters are corrupted and the snapshot is re-imported
- **THEN** runs holding hidden results re-derive their counters to the recomputed truth
### Requirement: Migration completeness for statically referenced tables
Every table name statically referenced in the Go sources' SQL (FROM/JOIN/INTO/UPDATE/TABLE, case-sensitive keywords, comments stripped) SHALL have
a CREATE TABLE in `internal/db/migrations/` or be an explicitly recorded exception (goose
bookkeeping tables, composed CTE scaffolds). A referenced-but-never-created table fails the
test before the query can 500 in production; created-but-unreferenced tables are fine
(dynamic/janitor use).

#### Scenario: The requirements-missing-table class

- **WHEN** a runtime query references a table no migration creates
- **THEN** the completeness test reds at commit time with the first reference site (file:line)
### Requirement: Single entry point
The repository SHALL provide a `justfile` exposing build, test, lint, run, docker, and docs
tasks as the canonical developer entry point.

#### Scenario: Fresh clone builds
- **WHEN** a fresh clone runs `just build`
- **THEN** `bin/testorama` exists and `just test` passes
### Requirement: Container image
The project SHALL ship a multi-stage Dockerfile producing a CGO-free static binary in a
minimal base (scratch or distroless), built by `just docker`.

#### Scenario: Image builds and runs
- **WHEN** `just docker` completes
- **THEN** `docker run <image> testorama --version` prints the version without a shell
### Requirement: CI pipeline
GitHub Actions SHALL run build, lint, and tests on every PR (integration tests included),
per docs/specs/09 tiers (single job is enough at this size).

#### Scenario: PR triggers CI
- **WHEN** a PR is opened
- **THEN** CI runs `just check` and blocks merge on failure
### Requirement: Docs skeleton
A Zensical site SHALL exist under `docs/` with Diátaxis top-level nav (tutorials, how-to,
reference, explanation) and a working local preview task (`just docs`).

#### Scenario: Docs preview
- **WHEN** `just docs` runs
- **THEN** the site builds and serves locally with the four Diátaxis sections reachable
### Requirement: Opt-in allure-go adapter for the Go suites
The Go test suites SHALL be able to emit genuine allure2 results through the
allure-go adapter behind an opt-in environment switch, such that with the
switch off test runs are indistinguishable from plain `go test` (no allure
objects, no result files), and with it on every wrapped top-level test
produces exactly one allure result whose counts therefore equal `go test`
counts.

#### Scenario: Inert by default
- **WHEN** the suite runs without `TESTORAMA_DOGFOOD=1`
- **THEN** no allure results are written, subtests are plain Go subtests,
  and assertion hooks behave like plain testify

#### Scenario: One result per test, subtests as steps
- **WHEN** a wrapped test runs with dogfooding on
- **THEN** the result's labels land as the adapter emits them for a bare
  runner call (suite empty, parentSuite = the enclosing test function's
  name, package = the import path; ingest drops the empty value and
  persists the rest), each `t.Run` subtest appears as a step with real
  start/stop timings, a subtest that failed through raw testing.T calls
  — Fatal/Goexit included — is reconciled, and a body that fails the
  outer raw *testing.T is caught by a post-run result rewrite, so the
  result never reports a false green

#### Scenario: Failures carry detail
- **WHEN** a wrapped test fails, breaks or skips through the adapter
- **THEN** the result's statusDetails carry an abridged message and an
  accumulated trace, broken stays broken (never downgraded to failed),
  and a failure recorded before a Skip is never downgraded to skipped

#### Scenario: CI context files
- **WHEN** a dogfood run finishes
- **THEN** executor.json and environment.properties are written next to the
  results, with CI context (build name/order/URL) in CI runs and a
  monotonic local fallback so external_ref derivation still resolves
### Requirement: Real-adapter drift guard
The dogfood suite SHALL validate the ingest parser against output produced
by the real allure-go library, not handcrafted fixtures: a spawned palette
of wrapped tests covering every result status must parse clean and preserve
statuses, statusDetails, uuid-to-filename pairing, timings, labels, step
nesting, attachments, containers and context-file semantics.

#### Scenario: Adapter output drifts
- **WHEN** a future allure-go release changes any consumed field shape
- **THEN** the drift guard fails in `just check` before any user upload
  hits the changed format

#### Scenario: Full status palette
- **WHEN** the palette child runs
- **THEN** at least one passed, broken and skipped result is produced,
  four failed (adapter Errorf, raw subtest Fatal/Goexit, top-level
  raw-t.Fatal, fail-then-skip precedence), and each failed result's
  trace carries its error text
### Requirement: Dogfood CI lane
A CI lane SHALL run the dogfood suite with allure output on, then exercise
the product end-to-end on itself: ephemeral loopback server with auth
disabled, batch upload of the produced results through the CLI, REST
verification that the stored testrun is finished, has the derived verdict,
and counts exactly the result files uploaded, plus a report-viewer
sanity check.

#### Scenario: Counters disagree with disk
- **WHEN** the stored testrun counters do not match the number of
  uploaded result files
- **THEN** the lane fails with a message naming all three disagreeing
  sources (upload response, REST view, disk)

#### Scenario: Local mirror
- **WHEN** a contributor runs `just dogfood-loop`
- **THEN** the identical pipeline runs locally (suite, ephemeral serve,
  upload, REST verify) and prints the report viewer URL
### Requirement: Label-gated PR builds
PRs labeled BUILD:cli SHALL produce CLI binary artifacts attached to the run and
a marker-based PR comment with download instructions, and PRs labeled
BUILD:docker SHALL produce a docker build check; edge images on main SHALL be
built only when the merged PR carried BUILD:docker.

#### Scenario: BUILD:cli on a PR
- **WHEN** a reviewer adds BUILD:cli to an open PR
- **THEN** the build workflow produces the 5-target snapshot + checksums as a
  14-day artifact and upserts a single PR comment listing the latest of the last
  5 builds with the artifact link and commit

#### Scenario: Main merge without the label
- **WHEN** a PR without BUILD:docker merges to main
- **THEN** no edge image is built or pushed
### Requirement: Prerelease flow
`just release --pre <channel>` SHALL create the next semver prerelease tag whose
changelog section carries an auto pre-release note, CI SHALL publish prerelease
artifacts on the workflow run and a ghcr image WITHOUT creating a GitHub Release
or promotion tags, and the final stable cut SHALL fold all same-version
prerelease sections into one stable section.

#### Scenario: RC cut
- **WHEN** `just release --pre rc minor` runs with no existing vX.Y.Z-rc tags
- **THEN** v0.3.0-rc.1 is tagged, its changelog section exists with the
  pre-release note under the header, and pushing it publishes run-artifact
  binaries + ghcr v0.3.0-rc.1 with NO GitHub Release and no X.Y/latest tags

#### Scenario: rc2 then stable fold
- **WHEN** rc.2 is cut (new section, rc.1 untouched) and later v0.3.0 stable lands
- **THEN** all v0.3.0-rc.* sections are folded into the single `## [0.3.0]`
  section (entries unioned, deduped by PR number) and the auto notes are gone
### Requirement: Label-driven changelogs
Merged-PR titles SHALL populate CHANGELOG.md grouped by type:* labels
with `BREAKING` entries first (domains rendered per entry); PRs labeled
`domain:api`/`domain:cli`/`domain:plugin`/`domain:web` SHALL additionally
populate their per-domain changelog under changelogs/, and `INTERNAL` PRs
SHALL be excluded. A PR with multiple type labels SHALL land in exactly
one group, resolved by parser priority (breaking > feature > bug >
deprecation > refactor > docs > deps > tooling > others). A per-domain
changelog with no matching PRs SHALL NOT be written, and an existing one
that renders empty SHALL be removed.

#### Scenario: Release prep
- **WHEN** a maintainer runs `just release minor` with merged PRs labeled
  type:feature and one BREAKING + domain:api
- **THEN** CHANGELOG.md gains a versioned section (breaking entry first,
  domain shown), changelogs/API.md gains the same entry, a
  "Release vX.Y.Z" commit and annotated tag exist, and nothing was pushed

#### Scenario: Untouched domain stays absent
- **WHEN** a release contains no domain:plugin PRs
- **THEN** changelogs/PLUGIN.md is not written (and a previously written
  file that now renders empty is removed)

#### Scenario: Breaking below level warns
- **WHEN** `just release patch` runs while a BREAKING-labeled PR is
  unreleased
- **THEN** the command warns and requires confirmation (0.x: suggests
  minor)
### Requirement: Tag-triggered release automation
A pushed tag matching a strict `vX.Y.Z` shape SHALL produce a GitHub Release with git-cliff notes, goreleaser binaries
for linux/darwin/windows (amd64+arm64 where applicable) with checksums, a
multi-arch ghcr image tagged vX.Y.Z/X.Y/latest reporting its version, and
a docs deploy; pushes to main SHALL update the edge image reporting
`edge-<short sha>` as its version. Non-strict tag shapes (e.g.
`v1.2.3-rc1`) SHALL be rejected early with a clear error.

#### Scenario: Full release
- **WHEN** v1.2.3 is tagged and pushed
- **THEN** CI runs the full test gate, publishes all artifacts, and the
  GitHub Release body is the changelog section for 1.2.3

#### Scenario: Pre-release tag rejected
- **WHEN** v1.2.3-rc1 is pushed (matches the trigger glob)
- **THEN** the workflow fails its tag-shape guard immediately with a
  clear error and publishes nothing

#### Scenario: Changelog pages on the docs site
- **WHEN** the docs are built
- **THEN** the Changelog section renders one page per domain changelog
  (placeholder pages for domains that have not shipped changes) and links
  the main CHANGELOG.md to GitHub instead of embedding it
