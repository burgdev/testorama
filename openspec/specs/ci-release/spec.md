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

- `just test` (Tier 1, target <5 minutes on a quiet box): all pure unit
  tests + web vitest + the curated smoke IT manifest, with NO race
  detector, the serial manifest's packages running one at a time after
  the parallel sweep and not in it;
- `just check` (Tier 2, target ~15-20 minutes on a quiet box): Tier 1's
  coverage at -race across every package, the full
  ingest/query/db/auth packages, the security sweeps, with the slowest
  wall-clock server IT families carved out through the slow-family
  manifest, plus a merged coverage profile and its printed total, plus
  the strict docs build;
- `just release` (Tier 3): everything: the full IT battery with no
  carve-outs, e2e, journeys, dogfood, the full web gates, and the docs
  build.

The version-cut flow SHALL be `just release cut [major|minor|patch]
[--pre rc|beta|alpha]` (it tags a release and never runs tests).

No `justfile` recipe SHALL run `pnpm install` in the working tree
through a symlinked `node_modules`. The recipes that exist to install or
to build (`_web-install`, `_web-build`, `_web-build-steps`, `scale` and
`security-browser` over `web/node_modules`, and `_docs-install` over
`docs-site/node_modules`) SHALL refuse with exit 2 before starting a
scratch server, taking a compile slot or invoking `pnpm` whenever their
`node_modules` path is a symlink (live or dangling), naming the law that
a clone running an installing gate carries a real, private install
(`fix-micro-2026-12-12`). `journey` and `visual`, the gates a lane runs
by hand, SHALL accept a `web/node_modules` symlink that leads to a
directory and then run on it with no install at all; a symlink that
leads to no directory they refuse with exit 2 before the scratch server
starts; a real or absent `web/node_modules` they install as before.
Their `pnpm exec` SHALL turn pnpm's own dependency check off
(`--config.verify-deps-before-run=false`): that check can run an install
through the link (`fix-micro-2026-12-25`).
`journey-viewer-cookie` runs no install and builds no SPA: it runs on
the `node_modules` it finds and refuses (exit 2) when
`web/distembed_gen.go` is absent, the SPA being `_web-build`'s.

On standard two-vCPU GitHub Actions runners (`ubuntu-latest`, 7 GiB
RAM), `.github/workflows/ci.yaml` and `.github/workflows/release.yml`
SHALL execute Tier 2 (and Tier 3 on pushes to `main`) through a
parallel matrix of `just` recipes rather than serializing the whole
race battery onto one runner (`openspec fix-ci-gates-alpha` FF-R2-1).
A pull request runs of these the legs its diff selects
(`pull-request-flow`, "A pull request's checks are focused"); a push to
`main` runs them all:
- Every Go race runner SHALL enforce the race-slot guard with
  `RACE_P=1` and `RACE_SLOTS=1` (`1 x 1 <= 2/2`);
- Non-server, non-heavy packages SHALL partition deterministically
  across 6 parallel LPT sweep shards weighted by `*_test.go` line count
  (`scripts/go-sweep-shard.sh`, invoked by `just _test-tier2-sweep`)
  so the union of shards equals the full sweep with zero dropped or
  duplicated packages;
- Each row of `scripts/test-heavy.txt` SHALL run on its own dedicated
  runner under its validated ceiling (`just _test-tier2-heavy`, matrix
  derived dynamically from `scripts/go-sweep-shard.sh --heavy-json`);
- `internal/server` SHALL split across 4 parallel runners via
  `SERVER_SHARDS=4`, `SERVER_SHARD_INDEX=1..4`, and
  `SERVER_SHARD_PARALLEL=2` (`just _test-tier2-server`, honoring
  `TESTORAMA_SKIP_SLOW=1` and `SERVER_SHARD_TIMEOUT=35m` on PRs and
  `TESTORAMA_SKIP_SLOW=0` and `SERVER_SHARD_TIMEOUT=45m` on pushes to
  `main`); each server runner SHALL first build the embedded web bundle
  via `just web build` (`gen-web-buildinfo`, `pnpm run build`,
  `gen-embed`, carrying `TESTORAMA_WEB_WORKERS=2` and
  `NODE_OPTIONS=--max-old-space-size=4096`) so `web/distembed_gen.go`
  is present for the zero-telemetry and shell-CSP tests under `CI=true`;
- Static checks, fat and thin builds, and the strict docs build SHALL
  run via `just _ci-checks`, while `web` runs `just web test` in
  parallel (`TESTORAMA_WEB_WORKERS=2`,
  `NODE_OPTIONS=--max-old-space-size=4096`) and pushes to `main` run
  the Tier-3 tail as two further parallel jobs
  (`fix-ci-split-release-tail`), each embedding `web/dist` via `just
  web build` before it serves anything: `journeys`, a matrix of sixteen,
  each runner running `just journey --shard=N/16` against its own
  scratch server and seed on its own port (`JOURNEY_PORT`), the
  recipe's own file filter kept, so that the sixteen shards together run
  every cell of the run's file set (`journey-battery`, "The touch floors
  run when a change can move them": `journeys` needs `plan`, whose
  `touch_floors` output it hands the recipe) and none twice; and
  `e2e-dogfood`, holding what the tail has that is no journey file:
  `just e2e`, `just dogfood-loop` with `just dogfood-clean`, then the
  viewer-cookie cells under their own world (`just
  journey-viewer-cookie`: under the seeded `journey` gate they skip,
  naming the recipe — an auth=none server cannot state their world —
  so `web/tests/journey/viewer-cookie-recipe.sh` serves, runs and
  stops them, one take of the compile slot, both servers stopped by
  their recorded pids on every exit path; a cell that fails or skips
  fails the step, and each cell's outcome is printed; openspec
  fix-viewer-cookie-journey-world); the tail runs no web gate and no
  docs build of its own, `web` (`just web test`) and `ci-checks` (the
  strict docs build and the skill-link check) running both on the same
  commit; `just _ci-release-tail` keeps the whole serial sequence for
  a box of one's own;
- The `ci` aggregator job SHALL fail closed whenever any required leg
  does not succeed, its `needs` carrying every other job of the
  workflow: on a pull request every leg the plan selected is required,
  a skipped one failing `ci`; on a push to `main` and on a manual run
  every leg is, `web-security`, `journeys` (all sixteen shards) and
  `e2e-dogfood` included, the source readers and the pull request's journeys excepted (the Go shards and the journey shards run their tests); SHALL merge all shard coverage profiles on
  those full runs via
  `just _ci-merge-cover` (asserting the exact expected profile count),
  print the total coverage percentage, and upload the single
  `go-coverage-profile` artifact;
- `.github/workflows/ci.yaml` SHALL also start by hand
  (`workflow_dispatch`, boolean input `all_journeys`, default false),
  and a manual run SHALL run what a push runs: the full server battery,
  `journeys` and `e2e-dogfood`;
- `.github/workflows/release.yml` SHALL mirror the same sharded Tier-2
  gate behind `tag-guard` with action/package caches disabled
  (`cache: false`, `package-manager-cache: false`, `skip-cache: true`),
  preserving `needs.ci.outputs.shape` for downstream publishing jobs;
- Minutes economy (`openspec fix-ci-gates-alpha` item E):
  `.github/workflows/ci.yaml` SHALL define a top-level `concurrency`
  group keyed by workflow, event, and ref (`github.head_ref ||
  github.ref`) with `cancel-in-progress: true`
  (`fix-ci-split-release-tail`, the owner's ruling of 2026-12-24: a
  newer push cancels the run it supersedes, on a pull request and on
  `main` alike, so that a landing pushes over a running battery
  instead of waiting for it; the price is that a superseded commit on
  `main` may never get a green battery of its own), and `.github/workflows/release.yml`
  SHALL define a top-level `concurrency` group keyed by workflow,
  event, and ref with `cancel-in-progress: false` (never cancelling a
  release tag); because a superseded `main` run proves nothing,
  the demo and a release cut SHALL read the green `ci` run of the
  EXACT commit they take, never an ancestor's or a descendant's (save
  that a commit differing from a green one in `openspec/FOLLOWUPS.md`
  alone, which starts no run, is read by that green run), and after
  three landings on `main` without a completed green battery the next
  push SHALL wait for one, a push that cures a red battery excepted (a
  rule the master and the release flow follow; no code checks it); on `pull_request` `synchronize` events, `plan` (carrying
  job-scoped `actions: read` alongside `contents: read`) SHALL run
  `scripts/ci-fast-path.sh` over `git diff --no-renames --name-only before after`
  (requiring `fetch-depth: 0` with `persist-credentials: false`,
  failing closed to `run=true` on any non-PR event, non-`synchronize`
  action, unreachable SHA, or diff outside `openspec/*`,
  `_work/*`, `docs/*`, and root `*.md`; a root `*.md` that a Go test reads
  and a `pr-checks.txt` whose lines the push adds or changes count as
  outside, while the archive's move of that file changes no line) AND SHALL prove the superseded
  `before` head by querying
  `GET /repos/{owner}/{repo}/actions/workflows/ci.yaml/runs?head_sha=<before>`:
  `plan` SHALL emit `run=false` ONLY when every changed path matches
  AND the latest `ci.yaml` run for `<before>` has `status == completed`
  and `conclusion == success` (failing closed to `run=true` on
  `cancelled`, `failure`, `timed_out`, `startup_failure`,
  `in_progress`, absent run, missing token, or API error), so a ledger
  push that cancelled an in-flight code run runs the legs of the whole diff
  (`~190–195` billed minutes in `ci.yaml`, `e2e-pg-s3` included, as measured
  for the full matrix before a pull request's legs followed its diff), while a ledger push after a
  green run skips Go and web test matrices while `ci-checks` (including
  the strict docs build) still runs and the `ci` aggregator accepts the
  skipped test legs as satisfied (`~8–9` billed minutes). The fast path
  answers one question: may a light push skip the legs its pull request's
  whole diff selects? Where it answers `run=true`, `plan` starts the legs
  of the whole diff (`pull-request-flow`), which for a diff that is light
  as a whole are none beyond `ci-checks` and `helm`;
- Local single-box `just check` (`_ci`), `just release` (`_ci-release`),
  and `just test-server` (with `SERVER_SHARD_INDEX` unset) SHALL stay
  unchanged.

#### Scenario: PR and merge gates
- **WHEN** CI runs on a pull request
- **THEN** it runs the Tier 2 legs its diff selects, the strict docs
  build always included (the PR job installs pnpm, node and the docs-site
  dependencies, as the push job does), and the pull request's own
  journeys
- **WHEN** CI runs on a push to main
- **THEN** it runs Tier 3 (`just release`) and uploads the merged
  coverage profile as an artifact

#### Scenario: No test is deleted by the ladder
- **WHEN** any test exists in the server package
- **THEN** it runs in Tier 3; Tier 2 excludes at most the manifest-listed
  slow families; Tier 1 includes at least the smoke manifest

#### Scenario: The docs cannot build
- **WHEN** a docs page does not compile as MDX, a link is broken, or a
  dated API spec is out of step with the committed OpenAPI document
- **THEN** `just check` fails naming the page or the check, before the
  change can land

#### Scenario: A package is in the serial manifest
- **WHEN** Tier 1 runs with a package named in `scripts/test-serial.txt`
- **THEN** that package's tests run in full, once, alone (no other
  package at the same time), after the parallel sweep, which does not
  include it; Tier 2 does not read the manifest

#### Scenario: An installing recipe refuses a symlinked node_modules before installing
- **WHEN** `web/node_modules` is a symlink (live or dangling) and a
  working-tree installing recipe (`_web-install`, `_web-build`,
  `_web-build-steps`, `scale`, `security-browser`) — runs
- **THEN** the recipe refuses with exit 2 before starting
  `_journey-serve`, before taking a compile slot and before invoking
  `pnpm`, naming `web/node_modules` as a symlink and stating the law
  that a clone running the gate carries a real, private install;
  `_docs-install` refuses a symlinked `docs-site/node_modules` the same
  way before invoking `pnpm`

#### Scenario: A hand-run gate on a linked install
- **WHEN** `web/node_modules` is a symlink that leads to a directory and
  `just journey` or `just visual` runs
- **THEN** the recipe starts its scratch server and runs Playwright on
  the linked install, `pnpm install` is never invoked and the linked
  directory's `.modules.yaml` is unchanged, also where pnpm's
  `verifyDepsBeforeRun` is set to `install`; with the install left
  unconditional the run installs through the link, and with the refusal
  kept the recipe exits 2 (each red)

#### Scenario: A hand-run gate on a dangling link
- **WHEN** `web/node_modules` is a symlink that leads to no directory and
  `just journey` or `just visual` runs
- **THEN** the recipe exits 2 naming the link and its target, before
  `_journey-serve` and before invoking `pnpm`

#### Scenario: The viewer-cookie cells run under their own world
- **WHEN** a push to `main` runs the tier-3 tail (`e2e-dogfood`)
- **THEN** after the e2e suite and the dogfood loop one further step
  runs `just journey-viewer-cookie`: the three cells pass under the recipe's
  world, and a cell that fails, or skips (the world is the recipe's
  own), fails the step, its outcome printed; under the seeded
  `journey` gate the same cells skip, naming the recipe

#### Scenario: CI shards Tier 2 across parallel two-vCPU runners without skipping coverage
- **WHEN** `.github/workflows/ci.yaml` runs on a pull request whose diff
  selects every Go leg (`go.mod`, the justfile) against a two-vCPU
  `ubuntu-latest` runner pool
- **THEN** `ci-checks`, 6 `go-sweep` shards (`scripts/go-sweep-shard.sh`),
  1 `go-heavy` leg per `scripts/test-heavy.txt` row, 4 `go-server`
  shards (building the embedded web bundle via `just web build` before
  `SERVER_SHARD_INDEX=1..4`, `SERVER_SHARD_PARALLEL=2`,
  `TESTORAMA_SKIP_SLOW=1`), and `web` run in parallel with `RACE_P=1`
  and `RACE_SLOTS=1` satisfying the race-slot guard on every Go runner,
  every non-server and non-carved server test runs with `-race` and
  atomic coverage, and the `ci` gate job fails closed on any non-success
  leg; on a push to `main` it also merges all expected shard profiles
  into one `go-coverage-profile` artifact — the `e2e-pg-s3` leg
  (`add-ci-pg-s3-e2e`: a Postgres in the `C` collation and a path-style
  Garage, `TESTORAMA_AUTH=keys`, tus, the read sweep and the log scan)
  runs in parallel with them on every pull request whose diff selects it
  and on every push to `main`

#### Scenario: Ledger-only PR push fast-paths only after a proven previous head
- **WHEN** a pull-request `synchronize` push changes only paths under
  `openspec/`, `_work/`, `docs/`, or root `*.md`, none of them a root
  `*.md` that a Go test reads or a `pr-checks.txt` with an added or changed
  line (the diff read with rename detection off, so a rename counts its source path as well as its
  destination)
- **THEN** `ci.yaml`'s `concurrency` group cancels any superseded
  in-flight PR run, `plan` (`scripts/ci-fast-path.sh`, with
  `actions: read`) queries `ci.yaml`'s latest run for the `before` SHA
  and emits `run=false` ONLY when that run completed with conclusion
  `success` (answering `run=true` fail-closed on `cancelled`,
  `failure`, `timed_out`, `startup_failure`, `in_progress`, absent, or
  unreadable API); when `run=false`, Go and web test matrices skip (`e2e-pg-s3`
  with them)
  while `ci-checks` (including `just _docs-build`) still runs and `ci`
  succeeds if and only if `plan`, `ci-checks` and `helm` succeed (a broken
  docs build still fails `ci`, a ledger push that cancelled an in-flight
  code run executes the legs of the whole diff, pushes to `main` never
  fast-path, and release tags never cancel or fast-path)

#### Scenario: A landing pushes over a running battery
- **WHEN** a push to `main` arrives while the `ci` run of an earlier
  push to `main` is still in progress
- **THEN** the earlier run is cancelled and the newer one runs whole;
  the earlier commit carries no green battery, so neither the demo nor
  a release cut takes it; a push that changes only
  `openspec/FOLLOWUPS.md` starts no run and cancels none; a release
  tag's run in `release.yml` is never cancelled

#### Scenario: Three landings without a green battery
- **WHEN** three landings in a row on `main` have left no completed
  green battery
- **THEN** the next push waits until one battery has completed green;
  a battery that has completed red does not turn green by waiting, so
  the push that cures it is not held

#### Scenario: The journeys run as sixteen shards
- **WHEN** a push to `main` runs the tier-3 tail
- **THEN** sixteen `journeys` runners each build, serve and seed their own
  server and run their own part of the journey gate: whole files, save the
  cells of a file in parallel mode, which are dealt in chunks; each runner's
  journey step is bounded at 60 minutes; a red cell fails its shard and
  `ci`, and the other fifteen shards still run to their end

#### Scenario: A manual run
- **WHEN** `ci.yaml` is started by hand
- **THEN** the sixteen journey shards, `e2e-dogfood` and the four server
  shards run as on a push and `ci` requires them; with `all_journeys` set
  every journey file runs

#### Scenario: A red browser security suite reds `ci`
- **WHEN** `web-security` fails on a push, or on a pull request that
  selected it
- **THEN** the `ci` job fails, naming `web-security`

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
file, printing the total coverage percentage. CI SHALL merge and upload
the profile on `main`'s battery and on a manual run, the runs that see
every package; a pull request's focused run SHALL merge none.

#### Scenario: The merged profile reports the total

- **WHEN** Tier 2 completes its battery shards
- **THEN** the shard profiles and the rest-packages profile merge into
  one file and the run prints the total coverage percentage

### Requirement: Per-process baseline DB

The server IT harness SHALL build ONE migrated SQLite schema per test
binary (lazily, on first use) through the test-only package
`internal/testutil/dbtemplate` (the harness law: a migrated test
database is a copy of a template migrated once per binary), and EVERY
env root of the server package's tests (every function that opens a
fresh SQLite file for a test environment) SHALL take a copy through
the harness's one wrapper instead of running the migration chain. The
from-scratch chain SHALL run in the template's builder alone, outside
the Postgres roots and the wrapper's opt-out branch; any other root the
static oracle's allowlist names carries its reason (none today). The
template SHALL be migrated but EMPTY (no seeded rows — tests keep
from-scratch semantics), and the copy SHALL land only on a path that
does not exist yet: a boot over an existing database opens it as it is
and never overwrites it. `TESTORAMA_NO_BASELINE_DB=1` SHALL restore
per-test migration at every root (the bisection valve), read by the
wrapper alone; the valve is this package's named exception to the
test-harness rule that a package routed to the template opens no fresh
migration in its tests, and unset it opens none.

#### Scenario: A new env copies the template

- **WHEN** a test binary's first env root runs
- **THEN** the template is built once through `db.Open` and `Migrate`
  and the env receives a copy, keeping from-scratch test semantics
  without per-test migration

#### Scenario: Every env root boots from the copy

- **WHEN** any env root of the server package's tests opens its SQLite
  database on a path that does not exist
- **THEN** the database is a copy of the template, and a source scan of
  the package's test files finds no from-scratch migration outside the
  wrapper's opt-out branch and the Postgres roots

#### Scenario: A boot over an existing database keeps it

- **WHEN** an env root boots over a path that already holds a database
- **THEN** no copy is asked for, the file is opened as it is, and the
  rows of the earlier boot are still there

#### Scenario: The fresh-boot count reads zero

- **WHEN** an env-booting test runs with the template in force
- **THEN** the wrapper's count of boots that found no schema reads
  zero, and a test binary whose wrapper counted such a boot outside the
  opt-out exits non-zero, naming the count, even when every test passed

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
alternatives expanded), covering string and template literals in scripts
and path-carrying attributes in templates. A literal SHALL be read as a
path only where a path can start: the literal's first non-empty static
text begins with `/api/v1` (a leading interpolation, a base URL, is
skipped); a literal whose `/api/v1` sits later in its text quotes a URL
and is not a call site. A path literal at the top level of its module or
script block, outside every bracket (a path constant an expression-bodied
helper returns), SHALL be read with the client's default verb, GET, since
no call of its own carries a verb; a literal inside brackets resolves its
verb within its own enclosing bracket. Inside an interpolation the lexer
SHALL skip a regex literal as it skips a string, so a quote, a brace or
a backtick inside one never ends the interpolation early. In-flight routes
riding an open openspec change MAY sit in a self-cleaning allowlist
whose entries name their owning change; an entry whose route has landed
in the golden fails the test until removed.

The verb walk's end markers SHALL use that same path predicate: the
forward walk SHALL stop for the next call site, and the sibling scan
SHALL stop for an earlier one, only at a literal the path predicate
accepts; a literal that merely quotes a URL (a hint, a note) inside a
call's argument span SHALL NOT end either walk, so a `method:` after
it still resolves the verb.

#### Scenario: The API renames a route the UI still calls

- **WHEN** a route the UI emits is renamed or removed from the golden
- **THEN** the contract test reds with the exact file:line of the UI call site

#### Scenario: The UI calls an undocumented surface

- **WHEN** a view or store emits a request against a path absent from the golden
- **THEN** the contract test reds — no silent undocumented-contract growth

#### Scenario: A consumer surface loses its wiring

- **WHEN** a core consumer surface (testruns list/detail, results, tree, cases, dashboards data, suggest, metrics) has no live UI call site
- **THEN** the reverse smoke reds — the hand-written-path failure mode cannot hide behind an empty view

#### Scenario: A string quotes a URL

- **WHEN** a string or template literal under `web/src` carries `/api/v1` anywhere but at its start (a failing test's title specimen, a hint text)
- **THEN** the extraction emits no use for it, and the contract test neither reds on it nor counts it

#### Scenario: A path constant sits outside every call

- **WHEN** a path literal stands at the top level of its module or script block, outside every bracket (an expression-bodied helper that returns the path prefix), whatever verbs the calls below it declare
- **THEN** the extraction reads it with the client's default verb, GET, and a call site inside a call keeps the verb that call declares

#### Scenario: A regex inside an interpolation

- **WHEN** a template literal's interpolation carries a regex literal (the rsql escaper's `/'/g`)
- **THEN** the lexer reads the interpolation whole and the template as one literal; the quote inside the regex opens no string, and a path literal after it in the same script is still read

#### Scenario: A prose string quotes a URL inside a call's argument span

- **WHEN** a positional call's options carry a prose string quoting
  `/api/v1/...` before its `method: 'POST'`
- **THEN** the extraction reads the call's path with POST, and the
  contract pin reads zero drift

#### Scenario: A prose string sits between the method and the path of a request object

- **WHEN** a request object declares `method: 'POST'`, then a prose
  field quoting a URL, then `path:`
- **THEN** the extraction reads the path with POST, and a marker
  reverted to a plain containment test reds the pin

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

Across all three multi-arch Dockerfiles (`Dockerfile`, `Dockerfile.srv`,
and `docker/Dockerfile.ui`), every build stage — Node SPA builds
(`webdist` / `build`), Go compilation stages (`build`), and
`docker/Dockerfile.ui`'s `nginx -t` ship-check stage (`nginx-check`) —
SHALL pin `FROM --platform=$BUILDPLATFORM` so `linux/amd64,linux/arm64`
builds execute natively on the builder without QEMU emulation
(`openspec fix-ci-gates-alpha` item F). Go build stages SHALL
cross-compile natively via `GOARCH=${TARGETARCH:-amd64}` (with
`ARG TARGETARCH` and `ARG VERSION` declared after shared download/copy
layers so `go mod download` runs once per build), the built web SPA
bundle (`web/dist`) SHALL remain arch-independent with zero native
binaries, and every final stage — the two server images on
`distroless/static-debian13:nonroot`, the UI image on the newest numbered
minor line of `nginxinc/nginx-unprivileged` (today `1.31-alpine`, nginx's
mainline), each pinned by its
multi-arch index digest — SHALL remain on the target platform with zero
`RUN` instructions (base pull, `COPY` and image metadata — `LABEL`,
`USER`, `EXPOSE`, `HEALTHCHECK` — only, including `COPY --chmod=0755`
for `docker/ui-init.sh` and copying the validated configs from
`nginx-check` so BuildKit always executes the `nginx -t` ship-check).
Each of the three images SHALL carry a `HEALTHCHECK`. The two server
images' check SHALL run the binary's own `healthcheck` subcommand — one
GET to the listener `serve` binds, at `/healthz`, the first answer being
the verdict (a redirect is not followed); exit 0 on a 200, exit 1 on any
other outcome of the probe, exit 2 on a usage error; the shell-less
image has no curl.
The one exception is a role that binds no HTTP listener
(`TESTORAMA_ROLES=worker`): the check SHALL dial nothing, exit 0 and
print one line naming that the role has no listener to probe (a usage
error still exits 2).
A wildcard listen address (`0.0.0.0`, `::`, an empty host) SHALL be
probed on the loopback of its own family first and, when that probe
yields no HTTP answer, on the loopback of the other family.
An address the check cannot dial — not a TCP host and port, the config
default's kernel-picked port (`0`), or any other port that is not a
number from 1 to 65535 — SHALL be refused before any dial, the refusal
naming which it is.
Over TLS, the check SHALL verify the listener against the server's own
configured certificate (`server.tls.cert_file`, the leaf as its own
root) and fail when it cannot.
The name the listener is verified under SHALL be taken from that
certificate's DNS names and IP addresses alone, in this order: its first
DNS name that is not a wildcard, its first IP address, its first
wildcard DNS name; a certificate naming none of these SHALL be refused
before the dial, the refusal naming the file, the lack and — when a
common name is there — that a common name is no verification name.
The UI image's check SHALL run busybox `wget` against
its own `location = /healthz` — `200` with the body `ok` and
`Cache-Control: no-store`, in both nginx variants. The start period
SHALL cover a server that binds in under two seconds, probed every
second inside it. The check SHALL be a liveness check only: `/readyz`
is the platform's readiness probe, never the image's check. `docker
run`, Compose and Swarm run the image's `HEALTHCHECK`; Kubernetes
ignores it and dials its own liveness probe at `/healthz` and its own
readiness probe at `/readyz` — the self-hosting documentation states
both. Every CI multi-arch docker build job SHALL carry
an explicit `timeout-minutes` derived from measured native multi-arch
build time times a named safety margin rather than the 360-minute
GitHub Actions default: `timeout-minutes: 45` on `.github/workflows/docker.yml`'s
`pr` build-only job and `timeout-minutes: 50` on `.github/workflows/docker.yml`'s
`edge` and `.github/workflows/release.yml`'s `docker` push jobs.

THE CLIENT IMAGE IS THE FOURTH (`docker/Dockerfile.client`,
`add-prerelease-client-assets`): its build stage pins
`FROM --platform=$BUILDPLATFORM` as the three do, and its final stage
sits on `debian:13-slim` by digest — the owner's standing
base for the repository's server images — with a non-root `USER` and
ONE `RUN`, the tools'
install, which runs under emulation on the non-native platform (the
repository's one emulated step; the jobs set the emulator up first);
it carries NO `HEALTHCHECK`: it binds
no listener (a job image runs one command and exits; a probe would have
nothing to dial, and the CI runners that use the image ignore the
instruction). The health-check law above is the three listener images'
and stays theirs.

#### Scenario: Image builds and runs
- **WHEN** `just docker` completes
- **THEN** `docker run <image> testorama --version` prints the version without a shell

#### Scenario: Multi-arch container builds run natively without target emulation and stay bounded
- **WHEN** `docker buildx build --platform linux/amd64,linux/arm64`
  builds `Dockerfile`, `Dockerfile.srv`, and `docker/Dockerfile.ui` on
  an `amd64` host or CI runner (`.github/workflows/docker.yml` `pr` /
  `edge` and `.github/workflows/release.yml` `docker`)
- **THEN** every build stage runs natively on `$BUILDPLATFORM` with
  zero `linux/arm64` `RUN` steps (Node builds the arch-independent SPA
  once, `nginx -t` validates both UI configs natively in `nginx-check`
  and fails the build on invalid config, and Go cross-compiles natively
  via `GOARCH=${TARGETARCH:-amd64}`), the `linux/arm64` OCI manifests
  record `architecture: arm64` carrying genuine `ARM aarch64` static Go
  binaries (and the `linux/arm64/v8`
  `nginxinc/nginx-unprivileged:1.31-alpine` base for the UI image), and each CI docker job enforces its explicit
  `timeout-minutes` bound (`45m` PR build-only, `50m` edge and release
  push) so any emulation regression or registry hang fails red well
  below the 360-minute default

#### Scenario: The UI image runs unprivileged from start to finish
- **WHEN** the UI image (`docker/Dockerfile.ui`) starts in either
  variant, `static` or `proxy`
- **THEN** its entrypoint script, `nginx -t`, the nginx master and every
  worker run as uid 101 — nginx's unprivileged build, `USER 101` — and
  no process runs as root; the SPA and the rewritten `env.js` are
  served on container port `8080`; the shipped templates and the bundle
  stay read-only, so a restart re-derives the installed variant and
  `env.js` from them; and a URL value the SPA would silently ignore
  still stops the container

#### Scenario: Every image reports its health
- **WHEN** a container of any of the three images starts with its
  listener configured (`TESTORAMA_ADDR`, or the platform's `PORT` for
  `testorama-srv`)
- **THEN** `docker ps` reports `(healthy)` within the start period (the
  server binds in under two seconds) and `docker inspect` shows each
  image's `HEALTHCHECK` configuration; `testorama healthcheck` and
  `testo-server healthcheck` exit 0 on a 200 from `/healthz`, 1 on any
  other answer of the listener (a 503, a redirect, a refused dial) and
  2 on a usage error; a check that cannot reach its listener — a dead
  port, a UI image whose `/healthz` location is gone (the SPA fallback
  must not answer for it) — turns its container `(unhealthy)`

#### Scenario: The address's refusal prints before the certificate file's
- **WHEN** the check is asked with an address it cannot dial (a port
  without a host) AND a certificate file it cannot read
- **THEN** the one line it prints is the address's refusal (`invalid
  listen address`, naming the address), never the certificate file's
  (`read the configured certificate`): the order of the verdicts is the
  flags, the role, the address, the certificate file, the dial; the pin
  holds both causes present, and the mutant that reads the certificate
  file first reds naming the certificate's words
  (`fix-test-mechanics-batch-8`, `internal/healthcheck`)

### Requirement: CI pipeline
GitHub Actions SHALL run build, lint, and the tests the diff selects on
every PR (integration tests included; `pull-request-flow`, "A pull
request's checks are focused"), and every test on `main`.

Every CI test leg SHALL reach the same pass/fail verdict regardless of
the runner's ambient CI provider environment variables and host
timezone (`openspec fix-runner-exposed-tests`):
- **CI environment isolation**: upload, watch, and e2e tests SHALL
  isolate their process and child-process environments through the
  single stdlib-only test helper `internal/testutil/cienv` (`Scrub` for
  in-process tests, `CleanEnviron` for child processes) before setting
  any test-specific overrides; the helper's canonical variable list
  SHALL be pinned by a bidirectional exact-set guard over the product
  CI detectors' source (with a non-zero floor per detector symbol so
  neither an unregistered read, a stale list entry, nor an emptied
  detector symbol can pass silently), leaving every product CI detector
  untouched by construction. Every child spawn of the binary under test
  and `scripts/testo.sh` in `cmd/testorama` SHALL route through the
  scrubbed base environment (except caller-supplied explicit
  environments), enforced by a package-wide static guard over
  `exec.Command` and `os.Environ`.
- **Timezone independence**: neither `justfile` nor CI workflows fix
  `TZ`; every test's verdict SHALL be independent of the host's local
  timezone and DST transitions (explicit `time.Location` for wall-clock
  arithmetic and timezone-independent fixture IDs; never local
  wall-clock formatting as a database primary key). Before a release
  cut, the master SHALL run one quiet-window full-battery sweep under
  `TZ=UTC` (Go battery with embedded web bundle plus the web unit
  suite) on the commit to be cut and return any exposed
  UTC-only failure under the same per-test law.
- **Zero silent weakenings**: a runner-exposed failure SHALL NOT be
  skipped, muted, or masked with a blindly widened deadline; a
  runner-exposed load-class failure or a missing runner prerequisite
  (such as an absent embedded web bundle under `CI=true` for
  `requireWebBundle`) SHALL be returned by name to its owning lane
  rather than weakening the assertion.

#### Scenario: PR triggers CI
- **WHEN** a PR is opened
- **THEN** CI runs the legs its diff selects and `ci` blocks the merge on
  failure

#### Scenario: Upload and e2e tests isolate ambient CI provider variables
- **WHEN** `cmd/testorama` e2e tests or `internal/commands` upload and
  watch tests run under ambient GitHub Actions, GitLab CI, Jenkins,
  CircleCI, Buildkite, Azure Pipelines, Bitbucket Pipelines,
  Woodpecker, Drone, TeamCity, Cirrus CI, or AWS CodeBuild variables
- **THEN** `internal/testutil/cienv` scrubs every CI-detector variable
  from the test and child environments (with every `cmd/testorama`
  child spawn routed through the scrubbed base environment, guarded
  statically against un-routed `exec.Command` or raw `os.Environ`
  uses) so tests pass identically with or without runner CI variables,
  while dropping the scrub turns the affected upload and e2e tests red
  under those variables and product CI detectors stay untouched

#### Scenario: Bidirectional scrubber guard catches drift, stale entries, or emptied detectors
- **WHEN** a product CI detector (`internal/vcs`, `internal/commands`,
  `internal/cli`, or `internal/dogfood`) reads a CI environment
  variable absent from `internal/testutil/cienv.Vars`, or `Vars`
  carries a stale variable no detector reads, or a guarded detector
  symbol disappears or yields zero variables
- **THEN** `internal/testutil/cienv`'s exact-set guard fails naming
  the missing variable, stale entry, or missing symbol

#### Scenario: Test verdicts hold identically in UTC and DST timezones
- **WHEN** `internal/ops` (`TestPruneAudit`) and any other test fixed
  under this law run with `TZ=UTC` and with a DST-observing timezone
- **THEN** every fixture primary key and wall-clock assertion uses
  timezone-independent IDs and an explicit `time.Location`,
  `TestPruneAudit` verifies which row survived (fresh ID and
  timestamp, not merely row count), passing in every timezone while
  reverting to local `150405.000` wall-clock IDs or inverting the
  prune predicate fails in `TZ=UTC`

#### Scenario: Missing runner prerequisites and load-class failures are returned, never muted
- **WHEN** a CI runner exposes a test failing on a missing gate
  prerequisite (such as `requireWebBundle` under `CI=true` without an
  embedded web bundle) or on runner CPU saturation
- **THEN** the assertion is neither skipped nor weakened and no
  deadline is blindly widened; the gate-config or load-class defect is
  returned by name to its owning lane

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
`just release cut --pre <channel>` SHALL create the next semver prerelease tag whose
changelog section carries an auto pre-release note, CI SHALL publish a
GitHub prerelease — a release marked `prerelease`, never `releases/latest`
— carrying the archives goreleaser builds for the tag (the
`testo-client_*` archives among them), their `checksums.txt` and the
folded changelog notes, and a ghcr image and the client image, WITHOUT
promotion tags, and the final stable cut SHALL fold all same-version
prerelease sections into one stable section.

#### Scenario: RC cut
- **WHEN** `just release cut minor --pre rc` runs with no existing vX.Y.Z-rc tags
- **THEN** v0.3.0-rc.1 is tagged, its changelog section exists with the
  pre-release note under the header, and pushing it publishes the GitHub
  prerelease `v0.3.0-rc.1` (the ten archives and `checksums.txt`, marked
  prerelease, never `latest`), the ghcr images `v0.3.0-rc.1` and no X.Y/latest
  tags

#### Scenario: rc2 then stable fold
- **WHEN** rc.2 is cut (new section, rc.1 untouched) and later v0.3.0 stable lands
- **THEN** all v0.3.0-rc.* sections are folded into the single `## [0.3.0]`
  section (entries unioned, deduped by PR number) and the auto notes are gone

#### Scenario: The same tag twice
- **WHEN** the release workflow runs again for a tag — after a publish
  that completed, after one that failed midway (its release left as a
  draft), or after the tag was deleted and pushed again (its published
  release turned back into a draft)
- **THEN** before the publish the job's `before-publish` step deletes
  every draft carrying the tag and leaves a published release to the
  publish's replace mode (found by its tag: notes replaced, each asset
  already present deleted and uploaded again), and after the publish the
  check counts every release carrying the tag, drafts included — exactly
  one, marked as the tag's shape says; a draft left in place, a second
  release, or a publish that stops on an already-present asset fails the
  job naming it

#### Scenario: A prerelease is never the latest release
- **WHEN** only prereleases exist and a reader or a recipe resolves
  `releases/latest` — the redirect, or `gh release download` with no tag
- **THEN** it answers no prerelease (today: not found, since no stable
  release exists); a stable cut later takes it; a prerelease's assets are
  reachable under their own tag alone (`releases/download/<tag>/<asset>`),
  and the docs' recipes pin that tag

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
- **WHEN** a maintainer runs `just release cut minor` with merged PRs labeled
  type:feature and one BREAKING + domain:api
- **THEN** CHANGELOG.md gains a versioned section (breaking entry first,
  domain shown), changelogs/API.md gains the same entry, a
  "Release vX.Y.Z" commit and annotated tag exist, and nothing was pushed

#### Scenario: Untouched domain stays absent
- **WHEN** a release contains no domain:plugin PRs
- **THEN** changelogs/PLUGIN.md is not written (and a previously written
  file that now renders empty is removed)

#### Scenario: Breaking below level warns
- **WHEN** `just release cut patch` runs while a BREAKING-labeled PR is
  unreleased
- **THEN** the command warns and requires confirmation (0.x: suggests
  minor)

#### Scenario: Merge-commit pull requests render once, direct commits never
- **WHEN** a pull request is merged to `main` with a merge commit (its
  inner commits carry no pull-request data) and the release range also
  holds a commit without a pull request (the release commit, the
  initial commit)
- **THEN** CHANGELOG.md renders that pull request once, as its title
  under its group, renders none of its inner commits and no commit
  without a pull request in any group, and prints no heading for a
  group left empty (`cmd/devtool/cliff_template_test.go`,
  fix-micro-2026-12-15-b)

#### Scenario: The configs' comments name the cut as the recipe takes it
- **WHEN** a reader reads a comment in any of the five git-cliff configs
  (`.cliff/cliff.toml`, `cliff-api.toml`, `cliff-cli.toml`,
  `cliff-plugin.toml`, `cliff-web.toml`)
- **THEN** every comment that means the version cut names it as
  `just release cut` (the cut is the only recipe that runs these configs)
  and none names it as the bare `just release`, the Tier-3 battery; "just
  release notes", the adverb, stays as it is; each config parsed as TOML
  is the data it was before (comments alone move); a comment set back to
  the bare form fails the grep

### Requirement: Tag-triggered release automation
A pushed tag matching a strict `vX.Y.Z` shape SHALL produce a GitHub Release with git-cliff notes, goreleaser binaries
for linux/darwin/windows (amd64+arm64 where applicable) with checksums, a
multi-arch ghcr image tagged vX.Y.Z/X.Y/latest reporting its version, and
a docs deploy; pushes to main SHALL update the edge image reporting
`edge-<short sha>` as its version. Non-strict tag shapes (e.g.
`v1.2.3-rc1`) SHALL be rejected early with a clear error.
The docs site SHALL be built from `main`. A push to `main` that changes a
file under `docs-site/` SHALL deploy the docs built from that commit
through the `docs` workflow, and no other push SHALL: the CLI help and the
API spec the docs embed are generated from the code, so a change to those
alone reaches the site with the next push under `docs-site/` or by a
manual dispatch. A push that changes only `openspec/FOLLOWUPS.md` SHALL
start no `main`-tracking workflow: the `push` trigger of each of the four
that track every other change of `main` (`ci`, `security`, `dogfood` and
`docker`) SHALL ignore that one path and nothing else, the `docs` trigger
names `docs-site/` alone, and GitHub's skip reads the whole push (the
workflow does not run only when EVERY changed file matches the ignore
list; a push with one file outside it runs), so a landing pushed together
with its ledger, as the landing law has it, runs those four. The
`schedule` and `workflow_dispatch` triggers are untouched, and so is
`release` (tag-triggered). A manual dispatch
SHALL re-deploy the ref it is given. The deploy SHALL run the same
`just docs build` chain
as the release workflow's `docs` job, so a red build never deploys. A
deploy in flight SHALL never be cancelled. A pre-release tag SHALL deploy
no docs. A stable release's own docs deploy SHALL stay as it is — the
same site, built from its tag. It SHALL win by ordering: it runs after
the release's CI, later than any deploy the `main` push that carried the
release commit started.

The `docs` workflow SHALL run the docs mobile check after its build and
before its upload: the built pages are loaded at the phone widths 412,
390, 360 and 320, and a page whose document is wider than the screen
fails the run naming the page, the width and the element at the end of
the overflow chain, so a page that pans never deploys, as a red build
never does. It SHALL run the docs hit-area check in the same place, after the mobile
check and before the upload (openspec fix-docs-copy-button-floor): every
Copy button's hit area — and every icon-only button beside one's —
measures 44 by 44 under a coarse pointer, at the default font size and at
a root of 14 pixels, and a button under the floor fails the run naming the
page, the width, the button and the measured hit area. The release workflow's `docs` job is unchanged and runs no
mobile check: it deploys the tag's build whether or not that commit's
`docs` run on `main` passed the check — the gap the queue's micro item
closes.
The `docs` workflow SHALL wait for the run's artifact listing before
it deploys: `actions/deploy-pages` lists the run's artifacts once and
retries nothing, and the listing can lag the upload, so the workflow
SHALL wait until the run lists the artifact the attempt uploaded and no
other `github-pages` artifact — at most five minutes — and SHALL fail
with a clear message when it never does. A re-run of a failed deploy
SHALL find one artifact: the workflow SHALL delete the run's stale
`github-pages` artifacts before the attempt's upload, so re-running the
failed job is the remedy for a failed deploy.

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

#### Scenario: A push to `main` deploys the docs
- **WHEN** a commit lands on `main` that changes a page under `docs-site/`
- **THEN** the `docs` workflow builds the docs from that commit through
  `just docs build` and deploys `docs-site/build` to the `github-pages`
  environment

#### Scenario: A push outside the docs starts no docs run
- **WHEN** a commit lands on `main` that changes nothing under
  `docs-site/`, a CLI flag or the API spec included
- **THEN** neither the `docs` nor the `docs-screenshots` workflow starts,
  and a manual dispatch of either still runs it

#### Scenario: A red build never deploys
- **WHEN** the strict build fails — a broken link, a missing include, a
  versions drift the versions check refuses, a missing explorer asset
- **THEN** the `docs` workflow fails before its upload and the site keeps
  its previous deployment

#### Scenario: A page that pans never deploys
- **WHEN** the strict build succeeds but the mobile check finds a page
  whose document is wider than the screen at a phone width
- **THEN** the `docs` workflow fails after the build, before its upload,
  naming the page, the width and the element at the end of the overflow
  chain, and the site keeps its previous deployment

#### Scenario: A deploy in flight is never cancelled
- **WHEN** a second push to `main` arrives while a docs deploy runs
- **THEN** the second waits (the `pages` concurrency group) and the first
  completes

#### Scenario: A pre-release deploys no docs
- **WHEN** `vX.Y.Z-rc.N` is pushed
- **THEN** no docs deploy runs: release.yml's `docs` job stays gated on
  the stable shape, and the `docs` workflow triggers on `main` pushes
  that change `docs-site/` and on manual dispatches only

#### Scenario: A stable release's deploy wins by ordering
- **WHEN** `vX.Y.Z` is cut — its release commit lands on `main` and the
  tag is pushed with it (`git push origin main vX.Y.Z`)
- **THEN** release.yml's `docs` job deploys the tag's build after the
  release's CI; where the release commit changes `docs-site/`, the `main`
  push deploys through the `docs` workflow first, and neither cancels the
  other

#### Scenario: A failed deploy is fixed by re-running the job
- **WHEN** a `docs` deploy fails — the run's artifact listing lagged the
  upload, or the artifact never listed — and the failed job is re-run
- **THEN** the re-run deletes the run's stale `github-pages` artifact
  before uploading its own, waits until the run lists the new artifact
  and no other `github-pages` artifact (at most five minutes), and
  deploys it

#### Scenario: The workflow's comments name the cut as the recipe takes it
- **WHEN** a reader reads the release workflow's header, its tag-guard
  comment or the publish job's release-notes comment
- **THEN** each names the version cut as `just release cut` and none names
  it as the bare `just release`: the header says the workflow is triggered
  by the push of a tag `just release cut` made (the cut tags and never
  pushes), the tag-guard comment names the mirror of the two tag shapes
  as the configs' `tag_pattern` and `just release cut`, and the
  release-notes comment names the folded `CHANGELOG.md` as the
  `just release cut` commit; the workflow parsed as YAML is the document
  it was before (comments alone move); a comment set back to the bare
  form fails the grep, a directive changed fails the comparison

#### Scenario: A ledger-only push starts nothing
- **WHEN** a push to `main` changes only `openspec/FOLLOWUPS.md`
- **THEN** no `main`-tracking workflow starts a run: the `ci`,
  `security`, `dogfood` and `docker` workflows' `push` triggers each
  ignore that one path, the `docs` trigger does not name it, their
  `schedule` and `workflow_dispatch` triggers are untouched, and a
  landing pushed together with its ledger starts those four as before,
  since GitHub's skip needs every changed file of the push to match the
  ignore list

### Requirement: The docs build is serialized across lanes

The `_docs-build` recipe SHALL take an exclusive, descriptor-held lock
on `$TMPDIR/testorama-docs-build.lock` before its first step, whichever
recipe or lane invoked it, and SHALL release it on every exit path, so
that a second build started while the first runs waits for it, and
prints that it waits, instead of writing the same files at the same
time. The build regenerates tracked
reference files and writes `docs-site/.docusaurus` and
`docs-site/build`, and the lanes share the working tree.

#### Scenario: A build started by hand

- **WHEN** a lane runs `just docs build` by hand while another build holds the lock
- **THEN** the by-hand build waits for the lock and runs after it, and writes nothing while it waits

#### Scenario: Two lanes run the gate at once
- **WHEN** a second `just check` reaches the docs build while the
  first holds it
- **THEN** the second waits, prints that it waits, and builds after the
  first finishes; neither run fails from the other's writes

#### Scenario: The lock is released
- **WHEN** the holder of the lock and its children have ended by any
  exit path
- **THEN** the lock is released and a waiting run proceeds

#### Scenario: A config key deprecated by the docs framework
- **WHEN** the docs framework deprecates a site config key the site uses
- **THEN** the config moves it to the successor key the framework names,
  before the major version that removes it

### Requirement: The load contract of a tier

Tier 1 SHALL be green (every test passes, the vitest slice included) on
a saturated box: one busy loop per core for the whole run, on the
shared box only (a CI runner's few cores make one busy loop per core a
different load). Tier 2 and Tier 3 SHALL promise green on the shared
box with a slot held, at the batteries' parallelism `RACE_P`,
alongside at most `race_slots` batteries plus any Tier-1 lanes; they
SHALL make no promise under the rig until a rig run of their own
exists. The time targets of both tiers SHALL hold on a quiet box only,
and Tier 2's target SHALL NOT be read as covering a package named in
the heavy-package manifest, whose ceiling is that package's honest
number until its owner change empties the row. A tier SHALL assume of
the host the 600 s per-package timeout and nothing else. A test that fails
only under saturation SHALL be treated as a load-class defect of the
test (its budget or its oracle) and dispositioned in the change that
finds it. A per-package timeout that fires under saturation SHALL be
filed the same way, and so SHALL a package cut at the sweep's ceiling
in a battery that held a slot under the promise's conditions.

#### Scenario: The saturated run
- **WHEN** `just test` runs under the rig with one busy loop per core
- **THEN** every test of Tier 1 passes, and the report line names the
  load the run produced

#### Scenario: A test fails only under saturation
- **WHEN** a test passes alone and fails under the rig
- **THEN** the change that finds it fixes its budget or its oracle, or
  names it in the serial manifest with the reason once it is green in
  the serial leg under the rig, before it lands

#### Scenario: The box is slow and the tests are right
- **WHEN** a green suite takes longer than its target on a saturated
  box
- **THEN** no per-package timeout fires, and the run is reported green
  with its load line; the target is a quiet-box number (the 600 s
  timeout is the only bound a saturated run is promised)

#### Scenario: A sweep package is cut with the slot held
- **WHEN** a package not named in the heavy-package manifest is cut at
  the sweep's 20 m in a battery that held a slot, at `RACE_P`, on the
  shared box with no load other than the slotted batteries and Tier-1
  lanes
- **THEN** the cut is a budget defect to disposition in the change
  that finds it: never "the box was busy", never a row in the manifest
  and never a wider sweep

#### Scenario: The box carries load outside the promise
- **WHEN** a battery runs beside a load the promise does not name (a
  lane's private soak, a rig, a build)
- **THEN** its reds and cuts are not evidence of anything: the run is
  repeated under the promise's conditions and the load is named in the
  note

#### Scenario: A heavy row runs past its ceiling
- **WHEN** a package named in the heavy-package manifest is cut at its
  ceiling in a battery that held a slot
- **THEN** it fails like any timeout and is a budget defect to
  disposition in the change that finds it, never a higher ceiling

### Requirement: The serial manifest

Tier 1 SHALL run the Go packages named in `scripts/test-serial.txt` one
at a time after its parallel sweep, each in full. Every entry SHALL be
the package's directory path from the repository root, exactly as
`go list ./...` prints it without the module prefix, SHALL name a
package the parallel sweep runs, and SHALL carry, directly above it
with no blank line between, a comment naming the load sensitivity the
package cannot shed and the saturated run that showed it (the file's
header, everything before its first blank line, is never a reason, and
a bare `#` is not one; the tier checks the reason's presence and its
content is enforced in review). An entry SHALL appear once. An entry
naming no directory SHALL fail the tier. The manifest SHALL start empty, gain a row only from a
change that showed the test red under the rig after the harness shapes
were applied and green in the serial leg under the rig (the rig's busy
loops run through the serial leg too, so the leg only removes the
gate's own parallel sweep), and lose the row in the change that makes
the test hold. A package SHALL run once: the parallel sweep SHALL NOT
include a package the manifest names.

#### Scenario: The manifest is empty
- **WHEN** Tier 1 runs with an empty manifest
- **THEN** the recipe prints that no serial package is named, so an
  empty manifest is told from a broken one

#### Scenario: An entry goes stale
- **WHEN** a manifest entry names a directory that does not exist
- **THEN** Tier 1 fails with a message naming the entry

#### Scenario: An entry has no reason
- **WHEN** a manifest entry has no comment naming the load sensitivity
  and the run that showed it
- **THEN** Tier 1 fails naming the entry

#### Scenario: An entry the sweep does not run
- **WHEN** a manifest entry names a package the parallel sweep leaves
  out (`internal/server`, which has its own slice)
- **THEN** Tier 1 fails naming the entry, since the sweep could not drop
  it and the row would run beside another leg

#### Scenario: A duplicate entry
- **WHEN** a package is named twice in the manifest
- **THEN** Tier 1 fails naming the entry

#### Scenario: An entry is not green in the serial leg under the rig
- **WHEN** a package is red under the rig even when it runs alone in
  the serial leg
- **THEN** it is not admitted to the manifest and its budget or oracle
  is fixed instead

#### Scenario: An entry runs once
- **WHEN** Tier 1 runs with a package named in the manifest
- **THEN** the parallel sweep's package list omits it and the serial
  leg runs it exactly once

### Requirement: The saturated run

The repository SHALL expose `just test-saturated`, which runs Tier 1
under `scripts/stress-run.sh` with one busy loop per core. The rig
SHALL record every hog's pid, end the hogs on every exit path (a hog
also ends itself when the rig is no longer alive, so even a KILL of
the rig leaves none), verify by the recorded pids only (never by
command line: other lanes' hogs share it) that none survives (alive
means the pid exists and is not a zombie), refuse a run whose recorded
hogs are not alive (on the count of live hogs, never on system-wide
CPU), refuse a hog count above the core count, never end a recorded
pid whose parent is no longer the rig (a reused pid is a stranger;
it is named in a line and counted neither as a leak nor as ended),
keep the peak runnable count as a running maximum, make its scratch
file with `mktemp` under `TMPDIR`, and print one line with the CPU busy
percent, the peak runnable count, the load average at both ends and
the exit code. The command SHALL run in the background, in its own
process group, the rig blocking in a wait that a trapped signal
interrupts; a signal sent to the rig's own pid (INT, TERM or HUP)
SHALL be forwarded to that group at once by its recorded leader pid,
the rig SHALL exit 130, 143 or 129 within a stated bound, and a command
that outlives the bound SHALL be killed by that pid, in a line. A
change that lands a load-class fix SHALL run the tests it names under
the rig before the fix (red) and after it (green) and record both runs.
A run without the report line SHALL NOT be cited as a saturated run.
No scheduled run of the recipe SHALL exist until the owner lifts the
deferral of 2026-11-28 ("no nightly run (yet)"): the recipe runs when
a change lands a load-class fix, and by hand.

#### Scenario: The recipe runs
- **WHEN** `just test-saturated` finishes
- **THEN** the rig's last line reports the CPU busy percent, the peak
  runnable count, both load averages and the exit code (on a red run
  `just`'s own one-line trailer follows it)

#### Scenario: An interrupted run
- **WHEN** the rig's pid alone receives INT, TERM or HUP while its
  command runs, or the recipe is interrupted as a group
- **THEN** the command's process group receives the signal at once, the
  rig exits 130, 143 or 129 within its stated bound (a command that
  outlives the bound is killed by its recorded leader pid, in a line),
  and none of the rig's recorded hogs survives; a surviving one fails
  the script, whatever other busy loops share the box

#### Scenario: The rig itself is killed
- **WHEN** the rig's pid is killed with KILL, the one signal no trap
  covers
- **THEN** every hog it recorded ends itself within two seconds, because
  each hog checks once a second that the rig is alive

#### Scenario: A hog count above the core count
- **WHEN** the rig is asked for more hogs than the box has cores
- **THEN** it refuses as a usage error and runs nothing

#### Scenario: A reused pid
- **WHEN** a recorded pid's parent is no longer the rig when the stop
  runs
- **THEN** the rig does not end it, names it in a line, and counts it
  neither as a leak nor as ended

#### Scenario: Another lane's load, and no hog of its own
- **WHEN** a run starts no hog while other lanes load the box
- **THEN** the rig refuses it on its count of live hogs and does not
  call it saturated

#### Scenario: The before and after of a fix
- **WHEN** a change lands a load-class fix
- **THEN** its tasks record the red run before the fix and the green run
  after it, each with its report line

#### Scenario: No schedule
- **WHEN** no change lands a load-class fix
- **THEN** no workflow trigger and no committed timer names
  `test-saturated` or `scale` (a grep over `.github/workflows` and the
  repository's timer files, by recipe name), and a red found by a
  by-hand run is dispositioned like any other load-class red

### Requirement: The heavy race batteries take a machine-wide slot

The two heavy race batteries, `_test-tier2` and `_test-full`, SHALL
each take a machine-wide slot before any of their work runs, a just
dependency included, and SHALL take whichever slot is released first
when every slot is taken, printing that they wait and the pid of a
holder. A slot SHALL be an exclusive lock held on an open descriptor
for the work's life and inherited by the work's children, so that it
is released when the holder's whole process tree has ended, by any
exit path. The number of slots SHALL come from one variable. Each
battery SHALL take its parallelism from one variable, `RACE_P`, passed
to `go test` as `-p` for the sweep and the sdk module's run, and
SHALL refuse, before it takes a slot and before any work runs, a
`RACE_P` whose product with the slot count exceeds half the box's core
count, and an empty, non-numeric, zero or negative `RACE_P` the same
way; the recipe SHALL print the rule's numbers at the slot take. Tier
1 and the focused run `just testf` SHALL take no slot, and a recipe
holding a slot SHALL NOT invoke the other slotted battery.

#### Scenario: Every slot is taken
- **WHEN** a heavy battery starts while every slot is held
- **THEN** it prints that it waits and the pid of a holder, writes
  nothing, and takes the slot that is released first, whichever it is

#### Scenario: The other slot frees first
- **WHEN** a waiter has found every slot held and the second slot's
  holder ends
- **THEN** the waiter takes the second slot at once, not waiting for
  the first

#### Scenario: A holder's shell is killed
- **WHEN** a holder's shell ends by `SIGKILL` while its children still
  run
- **THEN** the slot stays taken until those children end and is
  released then, and a waiter is told that the holder's pid has ended
  while its process tree holds the slot

#### Scenario: A dependency of the battery
- **WHEN** `_test-full` runs its server battery
- **THEN** the slot is taken before the server battery starts

#### Scenario: A focused run
- **WHEN** a lane runs `just testf` while every slot is taken
- **THEN** the focused run starts at once

#### Scenario: The product is above the bound
- **WHEN** `RACE_P=6` meets two slots on a box of 20 cores
- **THEN** the recipe refuses with exit 2, printing that 6 times 2 is
  12 against `ncpu/2` equal to 10, opens no slot file and runs no test

#### Scenario: The rule's line
- **WHEN** a battery takes a slot with `RACE_P=4` at two slots on a
  box of 20 cores
- **THEN** the line after the take prints `RACE_P 4 x 2 slot(s) = 8
  <= ncpu/2 = 10 (ncpu 20)`

#### Scenario: An invalid RACE_P
- **WHEN** `RACE_P` is empty, a letter, zero or negative
- **THEN** the recipe refuses with exit 2 as a usage error and runs
  nothing, like an invalid slot count

### Requirement: The committed tree is the last gate

After every merge the committed tree SHALL be checked by `main`'s `ci`
battery, whose runners each start from a pristine checkout; the battery
that completes is the train's (`pull-request-flow`, "The full battery
runs on main once per train"). The local form (`just check
committed-full`, on a pristine copy of the commit) SHALL stay for a box
of one's own and for the days CI cannot run, and that battery SHALL
include a docs leg,
`just battery-docs`: a local clone with its history checked out at
that sha, the web and docs-site dependencies installed from the
machine's shared store without the network, the whole docs build with
its generators, and then a failure on any tracked file the build
changed.
That battery SHALL build the web bundle in its copy BEFORE any Go step
compiles (the Go binaries embed `web/dist` at compile time through the
bridge file `just web build` generates, so the committed-tree server
battery tests the built product), and the server battery's recipe
(`just test-server`) SHALL print, before its first shard compiles,
whether the bundle is embedded in the tree it runs from — read from
that bridge file, never from `web/dist` alone — naming, when it is
not, the skip's reason and the recipe that builds it. The recipe SHALL
NOT build the bundle itself (`_test-tier2` calls it nested inside its
held race slot, and the bundle is the caller's to build).

That docs leg SHALL then prove that its build tells the truth of the
files its pages include: in its clone, after the drift check, it SHALL
change one file a handbook page embeds through the snippet seam, build
a second time under the same lock, and fail naming the page, the
included file and the marker it planted when the second build's
page or search index carries the first build's content of that file. A
leg whose first build does not embed that file SHALL fail naming the
pair, never pass as a proof of what it could not read. The leg's cost
is two docs builds.

#### Scenario: A landing leaves a page that does not build
- **WHEN** a committed page carries a broken link
- **THEN** the battery's docs leg fails naming the page

#### Scenario: A landing omits a regenerated file
- **WHEN** a commit changes a generator's input and does not include
  the regenerated reference page
- **THEN** the docs leg's build rewrites the page in its clone, and
  the leg fails naming the file

#### Scenario: The install cannot be done offline
- **WHEN** the shared store lacks a package of the lockfile
- **THEN** the leg fails naming the install and does not use the
  network

#### Scenario: The leg leaves nothing behind
- **WHEN** the docs leg ends by any exit path
- **THEN** its clone is removed, or the directory it left is named

#### Scenario: The committed-tree battery tests the built product
- **WHEN** `just check committed-full` runs on a landing whose server
  tests read the built SPA or viewer shell
- **THEN** the bundle is built in the copy before the first Go step,
  the server battery's output says the bundle is embedded, and no test
  skips for want of the bundle

#### Scenario: A tree without the bundle says so
- **WHEN** `just test-server` runs from a tree whose web bridge
  (`web/distembed_gen.go`) is absent
- **THEN** the recipe prints the absent notice, naming the skip and
  `just web build`, before its first shard compiles, and builds nothing

#### Scenario: The second build keeps the first's include
- **WHEN** the docs leg changes an embedded file in its clone after
  its first build and builds again on a tree whose docs build reuses
  an earlier build's cache
- **THEN** the leg fails naming the page, the included file and the
  marker the second build's page or index lacks, and on a tree whose
  docs build reuses no cache the leg is green with both builds timed in
  its last line

### Requirement: The lint gate is honest

The `lint` recipe SHALL run golangci-lint when the linter is installed
and SHALL run `go vet ./...` only when it is not, printing that the
reduced leg ran; a lint failure SHALL fail the recipe and SHALL never
reach the fallback. `.golangci.yml` SHALL set `max-issues-per-linter`
and `max-same-issues` to 0 and `uniq-by-line` to false, so that every
finding is counted, two on one line included. The lint
SHALL refuse, before the linter runs, a `//nolint` directive whose
linter list carries anything but linter names, commas and the blanks
around them (a reason
written without the `//` separator is read as linter names, so the
suppression is void), naming the file and the line; a comment or a
string that quotes the bad form is resolved by rewording, never by
weakening the refusal. The comment in
`.golangci.yml` SHALL teach the parsed form only. The lint SHALL run
under the default build tags, so a finding that is false under a build
flavor the `justfile` builds (the thin client's `nostyle`, the server
flavor's `srv nostyle`) because a file behind that tag reaches the
symbol SHALL be moved into the file behind that tag where its whole
use is there, so the finding never arises under either tag set, and
ELSE suppressed inline, on the reported line, naming the flavor and the
file that reaches the symbol; either way proven by building that
flavor; such a symbol SHALL NOT be deleted and no path-wide exclude
SHALL be added for it. The reading SHALL come from a fresh, private
linter cache: the `lint` recipe SHALL point `GOLANGCI_LINT_CACHE` at a
directory it creates empty for that one run and removes afterwards, so
that the reading never depends on what an earlier run left in a cache,
the caller's own cache included. A reading from a reused cache is not
evidence. A warning of the linter (a dead exclusion rule, an unknown
linter name in a directive) SHALL fail the recipe as a finding does.

#### Scenario: A caller's cache is never read

- **WHEN** `just lint` runs with `GOLANGCI_LINT_CACHE` set by the
  caller to a directory, warm or empty
- **THEN** the reading equals a run of the linter on a fresh,
  private cache of the same tree, the caller's directory is left as
  it was, and the recipe's own cache directory is gone after the run

#### Scenario: A finding is planted

- **WHEN** a scratch file carries a finding in any package and linter
- **THEN** `just lint` fails naming the package, the linter and the
  finding

#### Scenario: A dead exclusion rule

- **WHEN** a rule of `.golangci.yml` excludes nothing on the tree (a
  rule whose path or text no finding matches)
- **THEN** the linter names it in a warning and `just lint` fails,
  where without the warning failing the recipe would read green

#### Scenario: The linter is not installed

- **WHEN** `just lint` runs on a machine without `golangci-lint`
- **THEN** the recipe runs `go vet ./...` and prints that the reduced
  leg ran

#### Scenario: A void directive

- **WHEN** a Go file carries `//nolint:noctx` followed by a reason
  with no `//` separator
- **THEN** `just lint` fails naming the file and the line, before the
  linter runs

#### Scenario: A product file drops its context

- **WHEN** a file that is not a `_test.go` file makes an HTTP request
  without a context
- **THEN** `just lint` reports the `noctx` finding and fails, even
  though test files are excluded from that linter

#### Scenario: A symbol reached only under a build flavor

- **WHEN** the `unused` linter reports a symbol that a file behind the
  `nostyle` build tag constructs, and the thin client links it
- **THEN** the family moves into the file behind the tag and no
  directive is written, `just build`, `just build thin` and `just build
  srv` build, and a scratch deletion of the symbol fails `just build
  thin`

### Requirement: Generated SQL code is regenerable

The sqlc-generated Go files under `internal/db/queries` SHALL be
generated by sqlc through one recipe, `just sqlc`, from the committed
`sqlc.yaml` and the query files, and SHALL never be edited by hand
(these are the files headed `// Code generated by sqlc. DO NOT EDIT.`;
`rebind.go` is hand-written and not one of them); the recipe SHALL
succeed on a clean checkout with the pinned sqlc installed, and SHALL
fail, naming the install line, when the binary is absent.

#### Scenario: The recipe reproduces the committed code
- **WHEN** `just sqlc` runs on the committed tree with the pinned sqlc
- **THEN** the generated files are byte-identical to the committed ones
  and the recipe exits 0

#### Scenario: A generated file edited by hand
- **WHEN** a generated file differs from what `just sqlc` writes
- **THEN** the committed-tree pin fails naming the file, and the fix is
  the query or the schema, never the generated file

#### Scenario: The binary is absent
- **WHEN** `just sqlc` runs on a machine without sqlc
- **THEN** the recipe fails naming the pinned version and its install
  line, and the committed-tree pin skips with the reason; and in CI
  (`CI` set) the absent binary fails the gate

#### Scenario: A migration missing from the schema list
- **WHEN** a migration is added and `sqlc.yaml`'s schema list lacks it
- **THEN** `TestSqlcSchemaListIsTheSQLiteView` fails naming the file

### Requirement: The compile budget

The devtool SHALL cap each command's compile at four workers by
default: `GOMAXPROCS=4` unless GOMAXPROCS is set, and `-p=4` appended
to the caller's GOFLAGS unless it already holds a `-p` entry (the
caller's other flags are kept), on every delegate, `dev check` and
`dev release` included; it SHALL add `-trimpath` to the child's GOFLAGS
unless the caller's already holds a `-trimpath` entry in any spelling,
whether or not the caller holds a `-p` entry and under `--uncapped`
too, so that every clone on the machine shares one set of compiled
packages; `--uncapped` SHALL remove GOMAXPROCS from the
child's environment and strip every `-p` entry from GOFLAGS, the
caller's own exports included; the dry run and the `dev: →` line SHALL
print the environment the plan sets, before the argv. The recipes
`testf`, `lint`, `build` and `_web-build` SHALL take a machine-wide
compile slot of two before they compile, holding it for the wrapped
command's whole life, taking whichever slot is released first when both
are taken, and printing one line that says it waits and names the
holders' pids; a command already inside the slot SHALL give its
children no slot. `TESTORAMA_COMPILE_SLOTS=0` SHALL turn the slot off
(the master's quiet window); CI keeps the slot on, since an ephemeral
runner's slots are always free.

A type check of the web app and a web bundle SHALL also take the one
machine-wide web slot, and SHALL start only with 6 GB of memory
available, or half the machine's memory when that is less
(`TESTORAMA_WEB_MIN_GB` sets another whole number, `0` turns the memory
rule off, any other value is refused before anything runs). The web
slot, the memory and a compile slot SHALL be taken together or not at
all: a waiter SHALL hold none of them, so a web gate that waits never
keeps a Go gate out. The waiter SHALL print one line naming what is
missing, and another only when the reason changes. The memory rule
SHALL not apply under CI or on a machine that does not report its
available memory. Every recipe and script of the repository that builds
or type-checks the web app SHALL go through this gate, `dev web types`
(the type check alone, with no install) included.

A command run through the slot script SHALL carry an `oom_score_adj` of
at least 900, its children included, so the kernel ends a build before
it ends the session that started it; where the value cannot be set the
command SHALL run all the same.

#### Scenario: Three lanes compile at once
- **WHEN** a third compile-heavy gate starts while both compile slots
  are held
- **THEN** it prints one line that it waits, naming the holders' pids,
  and takes whichever slot is released first

#### Scenario: The second slot frees first
- **WHEN** a waiter waits and slot 2's holder ends
- **THEN** it takes slot 2 at once

#### Scenario: A gate inside the slot
- **WHEN** a slotted command starts a just recipe that is itself slotted
- **THEN** the child takes no slot (`TESTORAMA_COMPILE_SLOTS=0` is
  exported)

#### Scenario: The cap is visible
- **WHEN** `dev test . ./internal/db --dry-run` runs
- **THEN** it prints `'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just testf .
  ./internal/db`; with `--uncapped` it prints no GOMAXPROCS and no
  `-p`, and keeps `-trimpath`

#### Scenario: The quiet window
- **WHEN** the master runs the battery with `TESTORAMA_COMPILE_SLOTS=0`
- **THEN** no gate waits for a compile slot; a run through the devtool
  stays capped unless `--uncapped` is given

#### Scenario: A lane that exports its own width
- **WHEN** a lane exports `GOFLAGS=-p=4` and runs `dev test`
- **THEN** its `-p=4` is kept and `-trimpath` is added beside it

#### Scenario: A new clone's first Go test
- **WHEN** another clone has compiled the same sources through the
  devtool and a new clone runs its first `dev test`
- **THEN** the packages come from the shared cache and are not compiled
  again

#### Scenario: Two web builds at once
- **WHEN** a web build runs and a second lane starts a type check
- **THEN** the second waits, its line naming the web slot's holder, and
  a Go gate started meanwhile takes the free compile slot

#### Scenario: Memory is short
- **WHEN** a type check asks to start with 4 GB available
- **THEN** it waits, its line naming the memory available and the 6 GB
  it needs, holding no slot; it starts once the memory is there

#### Scenario: The box runs out of memory
- **WHEN** a slotted build is running and the kernel must end a process
- **THEN** the build's processes carry a score adjustment of at least
  900 and are preferred over the session that started them

### Requirement: The spelling advisory reads the repo's dictionary

The repository SHALL carry its typos dictionary at the root,
`_typos.toml`, as the config of the coding agent's spelling advisory
(crate-ci `typos`, which pi-lens runs as `typos-lsp` over the repo
root); with the file present the runner SHALL inject no default of its
own, so the file is read alone. The dictionary's word tables SHALL
carry only a term that names a product concept of Testorama, an
identifier the repository declares or a third party spells as written
(a fragment included), or a valid English formation the tokenizer
misreads; a real misspelling SHALL be fixed in its file, never listed.
A shape rule
SHALL name a construct (a numeral, an inflected acronym, a quoted
span), never a word. An exclusion SHALL name a tree that is not the
repository's prose. A word that is a test's input or a third-party
oracle's text SHALL be accepted in the file that tests or reproduces
it alone. Every entry SHALL carry its reason in the file and SHALL be
removed when its reason goes (the word retires, the identifier is
renamed).

The dictionary SHALL be verified by the engine's own count whenever it
changes, because the runner reports a broken file in silence (one
unknown key or table name makes it discard the whole file and serve
its defaults) and a file that parses is no proof that it is live. The
count SHALL be a gate, `just typos` (`dev typos` through the devtool):
the recipe SHALL run the engine the advisory runs, the way the advisory
runs it (the server spawned bare, the repository root its one
workspace folder, no config injected), over every tracked and every
untracked, unignored text file; it SHALL print the count; and it SHALL
fail when the count is over the dictionary's recorded count, which
SHALL be pinned in the recipe and move only with the dictionary, in
the same commit. A file the server does not answer for SHALL fail the
gate by name, never lower the count. Where the server's binary is
absent the gate SHALL say it skipped and pass, except under CI, where
it SHALL fail.

#### Scenario: A domain word the engine misreads
- **WHEN** a lane opens a file that declares the plugin rule opt-in
  (the `plugin_rule_optins` table, the `GetPluginRuleOptin` query)
- **THEN** the advisory reports nothing for those words, where before
  this change it reported each one

#### Scenario: A real misspelling stays visible
- **WHEN** a tracked file outside an excluded tree carries a real
  misspelling whose spelling the dictionary does not name, in prose or
  inside an identifier
- **THEN** the advisory reports it

#### Scenario: A misspelling that is a test's input
- **WHEN** the engine reads a file whose input is a misspelling by
  design (the devtool's did-you-mean table)
- **THEN** the advisory reports nothing in that file, and reports the
  same word in any other file

#### Scenario: A broken dictionary
- **WHEN** the dictionary carries an unknown key or an unknown table name
- **THEN** the runner discards the whole file and serves its defaults
  without an error, and
  the before-and-after count shows that the file is not live

#### Scenario: The gate on a broken dictionary
- **WHEN** `just typos` runs on a tree whose dictionary carries one
  stray key
- **THEN** the gate prints the engine's count over the defaults (in the
  thousands: 3,453 on 2026-12-05, where the dictionary reads 2), fails, and
  lists the findings

#### Scenario: The gate on a new misspelling
- **WHEN** a file under the tree carries a real misspelling the
  dictionary does not name
- **THEN** `just typos` fails naming its file, line and column, and
  passes again once the misspelling is fixed in its file

#### Scenario: The gate without the engine
- **WHEN** `just typos` runs on a machine without the `typos-lsp`
  binary
- **THEN** it prints that it skipped and passes outside CI, and fails
  under CI

### Requirement: The lint gate is plain and guarded

`just lint` SHALL run `golangci-lint run ./...` plainly when the linter
is installed and SHALL fail on any finding, with no baseline, ratchet or
path-wide exclude in between. The dated debt list this requirement WAS
named for (`scripts/lint-baseline.txt`)
WAS born 2026-11-29 at `91c6928c` with 2487 findings in 193 keys (a
header naming the day of its birth, the sha and the owner changes,
then one sorted line per key, `<package directory> <linter> <count>`),
owned by the debt changes `fix-lint-mechanical`, `fix-lint-resources`,
`fix-lint-context` and `fix-lint-gosec`, each driving its zones' keys
to zero under a gate that compared every count with the file, failed
on any new key or any higher count, failed when a count fell but the
file was not lowered, and was regenerated by the master alone,
downward, at landing; the last debt change emptied it and deleted it
with its script `scripts/lint-baseline.sh`. A finding SHALL be paid or
suppressed inline with its reason. The directive-form guard SHALL
survive the script's deletion: `scripts/lint-directives.sh` SHALL run
before the linter in the `lint` recipe and in the committed-tree
battery, and SHALL refuse a `//nolint` directive whose linter list
carries anything but linter names, commas and the blanks around them,
naming the file and the line, before the linter runs. A baseline or
ratchet for the Go linters SHALL NOT be reintroduced.

#### Scenario: The last key is paid

- **WHEN** the last debt change leaves the file with no key
- **THEN** that change deletes the script and the file, `just lint`
  runs the plain `golangci-lint run ./...`, and any finding is red
  again with no baseline in between

#### Scenario: A finding after the deletion

- **WHEN** a change adds a finding in any package and linter
- **THEN** `just lint` fails naming the package, the linter and the
  line, with no count to hide in

#### Scenario: The guard outlives the script

- **WHEN** a Go file carries a `//nolint` directive followed by a
  reason with no `//` separator
- **THEN** `just lint` fails naming the file and the line through
  `scripts/lint-directives.sh`, before the linter runs

#### Scenario: The committed tree after the deletion

- **WHEN** the master's battery runs on the commit that deleted the
  file and the script
- **THEN** its lint leg is the guard and the plain run, and the run
  reports no finding

#### Scenario: The linter itself fails

- **WHEN** golangci-lint exits with a code other than 0 or 1 (a
  timeout, a typecheck failure, a refused configuration)
- **THEN** `just lint` fails with that code and prints the linter's
  own diagnosis

#### Scenario: A baseline is proposed again

- **WHEN** a change proposes a committed count file, a ratchet or a
  path-wide exclude for a Go linter
- **THEN** the review refuses it: the finding is paid or suppressed
  inline with its reason, or the change is BLOCKED with the finding

### Requirement: The heavy-package manifest

Tier 2 and Tier 3 SHALL run the packages named in
`scripts/test-heavy.txt` alone, each in its own `go test` with its own
`-timeout`, after the parallel sweep and inside the slot the battery
holds, and the sweep's package list SHALL omit them by an exact match
on the whole path (the module-prefixed import path, as the serial
manifest's match), so a row runs once. Every entry SHALL be `<package
path> <ceiling>`: the package's directory from the repository root
exactly as `go list ./...` prints it without the module prefix, and a
ceiling of the shape `<integer><unit>`, the unit one of `s`, `m` or
`h` (a shape `go test -timeout` takes unchanged; a compound Go
duration such as `1h30m` or `20m0s` is refused), above the sweep's
ceiling. Directly above each entry, with
no blank line between, SHALL be a comment naming the measured reading
(alone, at `-race`, on a quiet box), the log that showed it, the
margin the ceiling adds, the slot-held reading that proves the ceiling
and the owner change; the file's header,
everything before its first blank line, is never a reason, and a bare
`#` is not one. An entry naming no directory, an entry without its
reason, an entry the sweep does not run, a duplicate entry, a ceiling
not of that shape and a ceiling at or under the sweep's SHALL
each fail the battery before any test runs, naming the entry. Tier 2
SHALL merge each heavy package's coverage profile into the total. The
batteries SHALL print how many heavy packages are held and SHALL print
that none is named when the manifest is empty. The list SHALL only
shrink: a row is removed by the change that makes the package finish
under the sweep's ceiling at `RACE_P` on a quiet box with the slot
held, a ceiling is never raised, and a row is never added after the
founding (a new cut is a budget defect under the load contract). The
list's owner SHALL be `add-db-template-fixture`, which empties it.

#### Scenario: A row runs once
- **WHEN** a battery runs with a package named in the manifest
- **THEN** the sweep's package list omits it, the heavy step prints
  the row's line before it and its own result line after, and no
  other package runs beside it

#### Scenario: The manifest is empty
- **WHEN** a battery runs with a manifest that names no package
- **THEN** the batteries run as before the step existed and print
  that no heavy package is named

#### Scenario: An entry goes stale
- **WHEN** an entry names a directory that does not exist
- **THEN** the battery fails naming the entry, before any test runs

#### Scenario: An entry has no reason
- **WHEN** an entry has no comment directly above it naming the
  reading, the log, the margin and the owner
- **THEN** the battery fails naming the entry, before any test runs

#### Scenario: An entry the sweep does not run
- **WHEN** an entry names `internal/server`, which has its own slice,
  or a package of another module
- **THEN** the battery fails naming the entry, since the sweep could
  not drop it and the row would run beside another leg

#### Scenario: A duplicate entry
- **WHEN** a package is named twice in the manifest
- **THEN** the battery fails naming the entry, before any test runs

#### Scenario: A ceiling that is not a ceiling
- **WHEN** an entry's ceiling is not a single `<integer><unit>` with
  the unit `s`, `m` or `h` (a compound Go duration such as `1h30m` or
  `20m0s` included), or is at or under the sweep's 20 m
- **THEN** the battery fails naming the entry and the ceiling, before
  any test runs

#### Scenario: The coverage stays the total
- **WHEN** Tier 2 completes with heavy packages named
- **THEN** the merged profile includes each heavy package's own
  profile, and the printed total is the total of every package

#### Scenario: A row is removed
- **WHEN** a change makes a heavy package finish under 20 m at `RACE_P`
  on a quiet box with the slot held
- **THEN** that change removes the row, and the package returns to the
  sweep

#### Scenario: A ceiling is raised
- **WHEN** a change raises a ceiling or adds a row after the founding
- **THEN** the review returns a fix verdict, and the cut is
  dispositioned under the load contract

### Requirement: The web gates cap the vitest pool

Every recipe that runs the web unit suite SHALL pass the vitest pool's width
to the engine (`--maxWorkers`) — `just test`'s web slice, `_web-vitest`,
`_web-test` and `_check-committed-full`'s web leg alike — read from one
script: the `TESTORAMA_WEB_WORKERS` value when it is set (a positive
integer, read base ten; any other value refused before any test runs, naming
the variable), else, when the machine's one-minute load is above 12, four or
half the cores, whichever is fewer, else half the machine's cores, never
fewer than one; under CI
with the variable unset, the width SHALL be the engine's own run-mode
default (the cores less one, never fewer than one), since an ephemeral
runner shares nothing, whatever its load. A machine that does not report its
load SHALL count as unloaded. The devtool's `--uncapped` SHALL not lift this cap:
the variable is its only door.

#### Scenario: Two lanes run the web gate at once
- **WHEN** two lanes run `just check web` on a twenty-core box with
  the variable unset and a load of 12 or less
- **THEN** each vitest pool counts ten workers, and the line the lane's
  timing reading rests on is not voided by the other's

#### Scenario: A lane widens the pool by hand
- **WHEN** `TESTORAMA_WEB_WORKERS=3 just check web` runs
- **THEN** the pool counts three workers

#### Scenario: A refused width
- **WHEN** `TESTORAMA_WEB_WORKERS=abc just check web` runs
- **THEN** the recipe exits before any test runs, naming the variable
  and the value

#### Scenario: CI keeps its time
- **WHEN** CI runs `just check` on a four-core runner with the
  variable unset
- **THEN** the pool counts three workers, the engine's own default

#### Scenario: The box is loaded
- **WHEN** `just check web` starts on the twenty-core box at a load of
  15 with the variable unset
- **THEN** the pool counts four workers; with
  `TESTORAMA_WEB_WORKERS=8` it counts eight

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

### Requirement: The lane throughput budget

Findings of one class (one surface, one law, one tier) SHALL batch
into one change: one proposal and one spec with a section per item,
one implementation lane, one code review, and one UI review where the
change moves a pixel or an interaction. A batch SHALL name every item
it absorbs and every item it returns, and an item that outgrows its
batch SHALL return to the queue, never swell it. The full
battery SHALL run on `main` once per train of merged pull requests;
each pull request SHALL run its own focused checks, and a fix round's
re-check SHALL be the focused cells of the files it touched and their
mutants, then the pull request's checks. Nothing
SHALL reach the demo before its train's battery is green. A change that
provably moves no pixel (a test, a comment, a doc, a gate, a spec)
SHALL owe the code review alone, its proof a pixel-identical pair or
an empty diff under `web/src`, verified by the reviewer and never
taken from the lane's word alone.
THE SCREEN DECIDES (the owner's ruling of 2026-12-20): a change
that alters what a reader sees SHALL owe the UI review whatever file
produces the change; an empty diff under `web/src` SHALL be no proof
when the server's data moves a cell; and for such a change the UI
review MAY take the cheap form and read the evidence pair
(ruled on the owner's delegation, 2026-12-20); a change
that also moves markup, a style or a control SHALL owe the full form.
THE EVIDENCE PAIR SHALL be the lane's: the before built at the
change's base on `main`, the after at the reviewed tip, both shot by
ONE committed recipe (the surface's own journey cells, or the rig),
each side's log naming its commit and every shot's sha256; the
reviewer SHALL open every shot that differs, read axe and the
computed ratios where the data chooses a colour or a role, and build
a server only for a side it doubts. THE SCREEN REACHED DECIDES TOO: a
change that alters which screen a reader settles on, in any reachable
condition (a redirect's target, a route swapped, a state replacing a
state; inside a race, a failure or a role), SHALL owe the UI review
in its cheap form, its pair shot on arrival INSIDE that condition and
the journey cell that stages the condition asserting the screen
reached; an arrival shot byte-identical to the screen's reviewed shot
SHALL prove the reviewed screen arrived whole. A fix that only removes
a transient (a flash, a bounce, an error that heals) while the settled
screen is unchanged SHALL owe the code review alone, its cell asserting
the transient gone; replacing a wrong SETTLED screen SHALL NOT be that
exemption.
 A UI review SHALL read an evidence
rig's manifest (before and after pairs, axe, computed ratios) instead
of building its own servers wherever a rig exists. Claude (opus,
sonnet) SHALL be reserved for one batched confirmation per landed
train (one fresh context reading several approved changes: their
specs, their review records, their diffs), a contested ruling, a
disagreement between fallback rounds, and nothing else; the fallbacks
SHALL run first (GLM-5.4 for code, implementations and spec round 1;
GLM-5.3 for re-check rounds and UI reviews; GLM-5.3-flash for
mechanical folds and probes only), every fallback verdict marked
PRE-REVIEW and re-confirmed at the standing tiers. A spent model pool
SHALL be probed in its neighbouring pools with one request each
before any lane waits, and a per-minute request limit SHALL be met
with fewer lanes at once, a pause, and a reopen.
CLAUDE SHALL NEVER STAND IN FOR A GLM LANE (the owner's ruling of
2026-12-20): on a spent GLM pool the neighbouring GLM tiers SHALL be
probed, one request each, and otherwise the lane SHALL wait for the
reset, named in the ledger.

#### Scenario: Like items open as one change

- **WHEN** the queue holds findings of one class (one surface, one
  law, one tier)
- **THEN** they open as one change: one proposal, one spec with a
  section per item, one implementation lane, one code review, and one
  UI review where pixels move

#### Scenario: An item outgrows its batch

- **WHEN** an item grows past its batch's shape
- **THEN** it returns to the queue named, and the batch never swells

#### Scenario: One check per train

- **WHEN** several pull requests merge before a battery on `main`
  completes
- **THEN** the full battery completes once, on the last merged commit,
  and each pull request has already passed its own focused checks

#### Scenario: A fix round's re-check

- **WHEN** a fix round is pushed to a pull request
- **THEN** its re-check is the focused cells of the files it touched
  and their mutants, then the pull request's checks on the new head

#### Scenario: Nothing ships before the train's check

- **WHEN** a train's battery is not green
- **THEN** nothing in the train reaches the demo

#### Scenario: A no-pixel change owes the code review alone

- **WHEN** a change proves it moves no pixel: an empty diff under
  `web/src` or a pixel-identical pair
- **THEN** it owes the code review alone, the proof verified by the
  reviewer, never taken from the lane's word alone

#### Scenario: The UI review reads the rig

- **WHEN** an evidence rig exists for the surface under review
- **THEN** the UI review reads the rig's manifest (before and after
  pairs, axe, computed ratios) instead of building its own servers

#### Scenario: Claude's one confirmation

- **WHEN** a train lands
- **THEN** one fresh Claude context reads the approved changes' specs,
  review records and diffs as the train's batched confirmation of the
  fallback verdicts; Claude serves a contested ruling or a
  disagreement between fallback rounds otherwise, and nothing else

#### Scenario: A spent pool is probed before anyone waits

- **WHEN** a pool's five-hour quota is spent
- **THEN** its neighbouring pools are probed with one request each
  before any lane waits, and a per-minute request limit is met with
  fewer lanes at once, a pause, and a reopen

#### Scenario: The screen decides whether a UI review is owed

- **WHEN** a change alters what a reader sees and no file under
  `web/src` changes: the server's data moves a cell
- **THEN** the change owes the UI review whatever file produces the
  change, an empty diff under `web/src` is no proof, and the review
  may take the cheap form: it reads the evidence pair (before and
  after by one recipe, axe, the computed ratios) and builds no
  server of its own; the landing asks "what does the reader see
  differently?" before "does a pixel move?"

#### Scenario: The screen reached decides

- **WHEN** a change alters which screen a reader settles on in a
  reachable condition: a redirect's target, a route swapped, a state
  replacing a state; inside a race, a failure or a role
- **THEN** it owes the UI review in its cheap form: its pair is shot on
  arrival inside that condition, before at the base and after at the
  tip by the journey cell that stages the condition, and that cell
  asserts the screen reached; an arrival shot byte-identical to the
  screen's reviewed shot proves the reviewed screen arrived whole; a
  fix that only removes a transient (a flash, a bounce, an error that
  heals) while the settled screen is unchanged owes the code review
  alone instead, its cell asserting the transient gone, and a fix that
  replaces a wrong settled screen is never that exemption

#### Scenario: Claude never stands in for a GLM lane

- **WHEN** a GLM pool is spent and its neighbouring GLM tiers are
  probed with one request each
- **THEN** none answering, the lane waits for the reset, the wait
  named in the ledger, and Claude is not dispatched for the lane;
  Claude serves its batched confirmation, a contested ruling or a
  disagreement between fallback rounds, and nothing else

### Requirement: Postgres + S3 end to end in CI

The `ci` workflow SHALL run a job `e2e-pg-s3` on every pull request whose
run is not a fast-path skip and on every push to `main`, before the
required `ci` gate closes, with the job-default shell `bash` declared and
NO job-level environment naming the `runner` context (it exists at step
level only; GitHub refuses the whole file otherwise). The job SHALL build
the `testorama` binary from the tree under review and run ONE script,
`scripts/ci/e2e-pg-s3.sh`, and nothing else of the product; the script
SHALL resolve its own work directory, one rule for a runner and a local
run alike. The `ci-checks` job SHALL lint every workflow file with
actionlint's own checks at a pinned version before its heavy leg — the
shellcheck and pyflakes integrations disabled by explicit flags, so the
verdict is the same on any machine — so a file GitHub would refuse at run
time is red before any leg needs it; the shell findings in the run
scripts are a separate class, queued, never this gate's verdict.

The script SHALL own its two containers on a network and a port band of
its own and SHALL remove them on every exit path: a Postgres started
with the `C` collation and the `UTF8` encoding, and an S3 service that
serves path-style requests, its image tag and digest pinned to an image
the registry serves. It SHALL assert the collation it was promised and
SHALL refuse a container that came up otherwise.

Every credential of the run SHALL be generated in that run into the
script's work directory: the S3 service's RPC secret (32 random bytes,
hex-encoded), its access key (created by the service's own CLI), the
admin token and the key pepper. The service's configuration SHALL be
written by the script from the generated secret and mounted read-only;
nothing secret SHALL be committed; the log SHALL carry identifiers and
lengths alone, never a value.

The script SHALL start `testorama serve` with the environment of the
reported deployment (`TESTORAMA_AUTH=keys`, auto-create of projects
off, a Postgres DSN, an S3 URL carrying `pathstyle=1`, a tus staging
directory, the admin token, a key pepper and the S3 credentials); the
port SHALL be asserted free before the start, the listener SHALL belong
to a pid the script recorded, and the server SHALL be stopped by that
recorded pid after its executable is checked.

Through the admin API the script SHALL create a user and a project, a
key carrying ONLY `results:write` for the uploads, and the UI's own
key, carrying `read:*` (the viewer alias the UI's token page suggests);
every token SHALL be asserted non-empty before any use. It SHALL upload
a JUnit fixture and an Allure fixture with `scripts/testo.sh upload`,
and an Allure fixture whose attachment travels by tus through the
product's own client, asserting the tus events in that client's
output; every upload's exit SHALL be asserted, and its results and
attachments SHALL be read back.

The script SHALL call the read endpoints the UI's project, run, result
and attachment views use with the UI's key, and every answer SHALL be
2xx; with the write-only key every such answer SHALL be 403, the scope
gate — never a 401. It SHALL fail on any `panic serving` line in the
server's log, and no step of the script SHALL pass without asserting
its own fact.

#### Scenario: The job is red on the two P0 defects of the alpha.3 report
- **WHEN** the job runs against a tree where `(*Service).Projects`
  groups by `p.id` alone while selecting columns of `spaces` (the
  project list's 500, `SQLSTATE 42803`), or where `serve` stores a nil
  `*ops.Checker` in the `ingest.Options.Disk` interface under S3
  storage (every upload's `http: panic serving`)
- **THEN** `e2e-pg-s3` fails — the read sweep on the 500, the upload
  legs on the transport failure, the log scan on the panic line — and
  the `ci` gate is red

#### Scenario: The job is green on the cured tree
- **WHEN** the job runs against a tree that cures both defects
- **THEN** every step asserts its fact, the tus leg's client output
  carries the tus events, every attachment a result names answers 200
  with the committed bytes, the server's log carries no `panic serving`
  line, and the server, the containers and the network are gone when
  the script exits

#### Scenario: A container is not what the job promised
- **WHEN** the Postgres container comes up with another collation, the
  S3 service does not answer path-style requests, the server's port is
  already held, or a pinned image tag is no longer served
- **THEN** the script fails at that step, naming the fact, and removes
  what it started

#### Scenario: A key leg that never worked
- **WHEN** a key-create answer carries no token, or a token under a
  field the script does not read
- **THEN** the script fails at that step, before any upload: the read
  sweep's 2xx with the UI's key and the write-only key's 403 are both
  unreachable for an empty bearer, so the leg is red by construction

#### Scenario: A workflow file GitHub would refuse at run time
- **WHEN** a workflow names a context outside its level — a job-level
  `env:` naming `${{ runner.temp }}` — which GitHub rejects only when a
  run starts, with zero jobs run
- **THEN** actionlint in `ci-checks` fails naming the file, the line and
  the contexts allowed there, before any leg of the run exists — with
  shellcheck installed on the runner or absent, the finding and only it

#### Scenario: Credentials are generated per run
- **WHEN** the script runs
- **THEN** the RPC secret, the admin token and the pepper were generated
  in that run, the mounted configuration was written by the script, no
  committed file carries a secret-shaped literal, and the run's log
  names identifiers and lengths alone

### Requirement: Docker-gated suites never skip silently

The `go-sweep`, `go-heavy` and `go-server` legs of `ci.yaml` SHALL —
and `release.yml`'s copies of the same three legs SHALL — run their
tests with verbose output (`GOFLAGS=-v`) and keep that output in a
file: the sweep and heavy legs through a `tee` under `shell: bash`, the
step's verdict being the recipe's own exit and never the file writer's;
the server legs in the battery's own shard logs. A guard step SHALL
read the file after the test step on every outcome.

The guard SHALL fail the leg when a skipped test's message carries the
docker vocabulary (`docker/<service> unavailable` — today
`docker/Postgres unavailable` and `docker/Garage unavailable`), naming
the test and its message. The docker-gated tests of a package SHALL be
computed from its sources at run time — every test whose body reaches a
container start (`postgres.Run`, `minio.Run`) through the functions it
calls, to a fixed point — and a leg's expectation SHALL follow from
them, never from a committed shard set: a sweep or heavy leg is expected
when a package of its own list (`scripts/go-sweep-shard.sh <shard>
<total>`, the heavy row) holds a gated test; a server leg is expected
when its slice of the battery's own partition holds one — the recipe's
test list (`go test -list`), the event's slow filter
(`TESTORAMA_SKIP_SLOW` over `scripts/server-slow-it.txt`) and its
round-robin, reproduced by the guard. A leg that is expected and whose
log shows no service container started (`Creating container for image
postgres:` or the Garage image; the reaper's line is reported, never
counted) SHALL fail; a leg that is not expected SHALL be green at zero
containers. A missing list or log SHALL be named and SHALL fail under
the flag; every leg, green or red, SHALL print the service containers
started, the docker-skips and the other skips. A skip of any other
wording SHALL be reported and SHALL NOT fail the leg. The vocabulary
SHALL be the contract of every docker-gated site: a site that skips
because its container could not start SHALL word its skip with it.

The guard SHALL carry a committed pin in the devtool's own style
(`cmd/devtool/pg_skip_guard_test.go`, the script run directly inside
temp repositories over synthetic test lists and package sources, no
Docker): one vocabulary skip red under the flag; the same log green with
its counts without the flag; another wording reported and green; a
missing list or file named and red; a package, and a server shard whose
slice, that should hold a gated test with no service container red; a
server shard whose slice should hold none green at zero containers; and
the named mutant that widens the docker-skip match to every skip
turning the another-wording case red.

#### Scenario: Docker is unavailable on a runner
- **WHEN** a runner has no usable Docker daemon, or the registry
  refuses a gated suite's image, and the suite skips
- **THEN** the leg's guard fails, naming the skipped test and its
  message; the `ci` gate is red; and the leg's log shows the skip

#### Scenario: A leg expected to start containers starts none
- **WHEN** a sweep or heavy leg's package list, or a server leg's slice
  of the battery's partition, holds a docker-gated test and its log
  shows no service container started — a build tag turned off, a suite
  dropped from the deal, a silent zero
- **THEN** the guard fails the leg naming the tests it expected, and
  the expectation follows the deal the recipe itself made, never a
  committed list

#### Scenario: A server shard whose slice holds no gated test
- **WHEN** the battery's partition — the event's slow filter applied —
  leaves a server shard without a docker-gated test and its log shows
  no container, as the push event's first matrix shard does on the day
  of this change
- **THEN** the leg is green at zero containers; the expectation moves
  with the recipe's own deal as server tests are added or removed

#### Scenario: A list or log the guard was promised is missing
- **WHEN** the test list the server guard reproduces the partition from
  is missing or empty, or a step never wrote the leg's log
- **THEN** it names the file and fails under the flag, in place of a
  green line over nothing

#### Scenario: A local run without the guard's flag
- **WHEN** a developer runs the same recipes without the guard's flag
- **THEN** the output states how many service containers started and
  how many docker-skips occurred, and the run's verdict is the tests'
  alone

#### Scenario: The S3 conformance suite boots the pinned Garage
- **WHEN** `internal/storage`'s S3 conformance suite runs on a leg
- **THEN** it boots the pinned Garage image with a configuration
  generated for the run, fails when the key, the layout or the bucket
  cannot be made (never skips), skips with `docker/Garage unavailable`
  alone when no daemon answers, and its container line is counted on a
  green leg

#### Scenario: A red recipe through the tee stays red
- **WHEN** a sweep or heavy recipe fails after its output was written
  to the leg's file
- **THEN** the step fails with the recipe's exit; a job without
  `shell: bash` would answer the file writer's exit instead, the named
  mutant of the implementation

#### Scenario: The committed pin
- **WHEN** the guard's vocabulary match is widened to every skip, its
  partition or closure drifts from the recipe's, or its missing-file,
  zero-container or flag handling is dropped
- **THEN** the pin's named case turns red in Tier 1, Tier 2 and the
  sweep

### Requirement: The client image
The repository SHALL ship a fourth image, `ghcr.io/<repository>-client`
(`ghcr.io/burgdev/testorama-client`, the siblings' template: `-ui`,
`-srv`), built from `docker/Dockerfile.client`:
the thin client (`testo-client`, built with the `nostyle` tag, its version
injected as the server images' is) at `/usr/local/bin/testo-client`,
`scripts/testo.sh` at `/usr/local/bin/testo.sh`, and what that script
needs — bash, curl, zip — beside the CA bundle a static Go binary reads
for an `https` upload. It binds no listener, so it carries no
`HEALTHCHECK` (the exemption is stated under `Container image`). The image
SHALL run as a non-root user (uid 65532, the server images' `nonroot`)
with `HOME` on a writable path, SHALL take the binary as its `ENTRYPOINT`
and `--version` as its default command (`docker run <image> --version`
prints the tag; a job's arguments replace the default), and SHALL be
built for `linux/amd64` and `linux/arm64`: its build stage on
`$BUILDPLATFORM` (the cross-compile native), its final stage on
`debian:13-slim` — the owner's standing base for the repository's server
images — pinned by its multi-arch index digest wherever the Dockerfile
names it and re-pinned by DEVELOPMENT.md's `BUILD:docker` procedure,
carrying ONE `RUN` there, the tools' install (bash, curl, zip and the CA
bundle),
which runs under emulation on the non-native platform — the repository's
one emulated step; the jobs set the emulator up before the build. It
SHALL be built by the same jobs as its three
siblings under the same tag policy: on a pull request carrying
`BUILD:docker` (build only), on the `main` pushes that build the `:edge`
images (`:edge`, reporting `edge-<short sha>`), and on every release tag
(`vX.Y.Z-<pre>.N` alone on a prerelease; `vX.Y.Z`, `X.Y` and `latest` on a
stable cut). The nightly security tier SHALL scan it as it scans the
others: report-only, under its own code-scanning category.

#### Scenario: The image runs one command and exits, unprivileged
- **WHEN** the built image runs `--version`; runs `id -u` by its
  entrypoint overridden; runs `/usr/local/bin/testo.sh` by its entrypoint
  overridden with no mode; and `docker inspect` reads it
- **THEN** the first prints the injected tag, the second `65532`, the
  third the script's usage (bash, curl and zip are present), and the
  inspection shows no `HEALTHCHECK`; a final stage with a second `RUN`
  beyond the install, an install missing a package, a root `USER`, or a
  `HEALTHCHECK` fails the pin

#### Scenario: The image is built on every path its siblings are
- **WHEN** `docker.yml` runs for a pull request labelled `BUILD:docker`
  and for a `main` push whose merged pull request carried the label, and
  `release.yml` runs for a tag of either shape
- **THEN** each job builds `docker/Dockerfile.client` for both platforms
  beside the three, the emulator set up first (build only on the pull
  request; pushed as
  `ghcr.io/burgdev/testorama-client:edge` on the `main` push; pushed under
  the release tag, and under `X.Y` and `latest` only on a stable cut),
  the `VERSION` build-arg carrying the tag or `edge-<short sha>`; a job
  that skips the fourth image, or the emulator, fails the pin

#### Scenario: The nightly scan reads four images
- **WHEN** the nightly tier, or its manual dispatch, runs
- **THEN** the `trivy` matrix carries a `client` leg (the file
  `docker/Dockerfile.client`, the category `trivy-image-client`) whose
  SARIF uploads under that category, report-only as its siblings'
  (`exit-code` `0`); a matrix without the leg fails the pin

### Requirement: A published release is verified by the job that published it
The job that publishes a release through goreleaser SHALL run the release
check (`scripts/verify-release.sh`) in two steps, stable or prerelease
alike. BEFORE the publish, `before-publish` SHALL list the releases,
delete every DRAFT carrying the tag (a first publish that failed midway
leaves one — the release is created as a draft and published only after
every upload — and so does a tag deleted and pushed again) and leave a
PUBLISHED release to the publish's replace mode. AFTER the publish,
`after-publish` SHALL read the published state through the GitHub API
with the job's own token and fail the job, naming the cause, unless
every one of these holds: exactly one release carries the tag, drafts
included, and it is not a draft; its assets are exactly the
eleven goreleaser builds — for `<version>`, the tag without its `v`:
`testo-client_<version>_Linux_x86_64.tar.gz`,
`testo-client_<version>_Linux_arm64.tar.gz`,
`testo-client_<version>_Darwin_x86_64.tar.gz`,
`testo-client_<version>_Darwin_arm64.tar.gz`,
`testo-client_<version>_Windows_x86_64.zip`, the five `testorama_`
archives of the same shape, and `checksums.txt` — none of them empty;
`checksums.txt` names exactly the ten archives; the release's
`prerelease` flag is true for a prerelease tag and false for a stable
one; the release notes carry the folded changelog section's header; and,
for a prerelease, `GET /repos/{owner}/{repo}/releases/latest` does not
name the tag. The check SHALL also prove the documented download: with no
token, it fetches
`https://github.com/<owner>/<repo>/releases/download/<tag>/testo-client_<version>_Linux_x86_64.tar.gz`,
extracts `testo-client`, runs it, and reads the tag as its version. The
run's own artifact SHALL NOT be uploaded: the release is the one durable
copy.

THE NOTES ARE WRITTEN OUTSIDE THE CHECKOUT AND ARE THE RELEASE'S BODY.
The notes step SHALL write the tag's folded section to the runner's
temp directory (`$RUNNER_TEMP/release-notes.md`), never into the checkout,
and the publish SHALL read it from there: `goreleaser release` validates
the git state first and refuses a dirty tree, so nothing the job writes
may land in the checkout before it. The body SHALL be the notes by two
means: the `--release-notes` file — which goreleaser 2.19 loads in its
changelog pipe alone, so `.goreleaser.yml` SHALL NOT disable that pipe
(`changelog.disable` was the alpha.3 empty body) — and, idempotently,
`gh release edit --notes-file` with the same file after the publish;
`after-publish`'s header check then reads it by itself. THE PROOF FROM NOW
ON INCLUDES THE VALIDATION: a `goreleaser release --skip=publish` that
also skips `validate` proves nothing about the tree.

#### Scenario: The prerelease carries the client's archives
- **WHEN** `after-publish` runs after a prerelease tag's publish
- **THEN** the release exists once, marked `prerelease`, with the eleven
  assets by name and the notes' header, and `releases/latest` names
  another tag or nothing; an asset missing, an asset empty, the flag
  false, a draft beside it, a second release for the tag, or `latest`
  naming the tag fails the job naming it

#### Scenario: A draft left by a failed publish
- **WHEN** the workflow runs again after a publish that failed midway (its
  release left as a draft), or after the tag was deleted and pushed again
- **THEN** `before-publish` deletes the draft carrying the tag and names
  it, the publish creates the release afresh, and `after-publish` counts
  one release for the tag, not a draft; a `before-publish` that leaves the
  draft, or an `after-publish` that counts published releases alone,
  fails the pin

#### Scenario: A published release is updated, never duplicated
- **WHEN** the workflow runs again after a publish that completed
- **THEN** `before-publish` finds the published release and deletes
  nothing, the publish replaces its notes and its assets by its replace
  mode, and `after-publish` counts the one release; a second release for
  the tag fails the check

#### Scenario: The documented download works
- **WHEN** the check fetches the Linux amd64 client archive from the
  release's download URL with no credentials
- **THEN** the archive unpacks a `testo-client` that prints the tag; a
  fetch that answers nothing, an archive without the binary, or another
  printed version fails the job

#### Scenario: The check reads recorded answers
- **WHEN** the two steps run against recorded API answers —
  `before-publish` over a set holding a draft and a published release,
  over a draft alone, over a published release alone, over none;
  `after-publish` over the complete set, then the set with one asset name
  dropped, the flag false, a draft beside the published release, two
  releases for the tag, and `latest` naming the tag
- **THEN** `before-publish` deletes the draft and nothing published and
  exits 0 each time; `after-publish` exits 0 on the complete set and 1 on
  each other, naming the cause; a step that passes a dropped name, the
  false flag, the draft, the double release or the `latest` hit fails the
  pin

#### Scenario: The notes never dirty the checkout, and the body is the notes
- **WHEN** the publish job runs — the notes step, the publish, the edit
- **THEN** the notes file lives under the runner's temp directory, the
  publish passes it to `--release-notes` with the changelog pipe enabled,
  the body is set again from the same file after the publish, and
  `after-publish` reads the section's header in it; a notes file written
  into the checkout fails the publish with the dirty-state error, and an
  empty body fails `after-publish` — both proven on a clean clone at a
  local tag with the validation on

#### Scenario: A step names the notes file inside the checkout by another spelling
- **WHEN** a step of the publish job names `release-notes.md` in the
  checkout by any spelling but the runner's temp path — a copy of
  `$RUNNER_TEMP/release-notes.md` to `./release-notes.md`, or into a
  subdirectory of the checkout
- **THEN** the static pin of the workflow, `TestReleaseWorkflowPublishJob`,
  fails naming the step: it reads every step's `run` with the temp path
  removed and refuses the bare file name, so no spelling of the name in
  a step's `run` passes it (the pin read two spellings alone before, and
  such a copy passed it); the three primary pins — the notes step writes
  the temp file, the publish reads it, the edit sets the body from it —
  stay as they are

### Requirement: The module files are tidy
`go.mod` and `go.sum` SHALL be what `go mod tidy` writes: `go mod tidy
-diff` SHALL answer nothing on the committed tree, so every build flavor
and the release's `before` hook (which runs `go mod tidy`) change nothing —
a module the tree no longer imports is not required, a module the tree
imports directly is a direct requirement, and go.sum carries no line tidy
drops. A dependency change is reviewed as the diff of these two files,
never left to the hook; the Dependabot configuration and the images'
module handling (`COPY go.* ./`, then `go mod download`) are not this
pin's to move.

#### Scenario: The tree drifts from tidy
- **WHEN** a change imports a module directly and leaves it in the
  indirect block, keeps a require the tree no longer imports (the MinIO
  module after its suite moved to Garage), or leaves a go.sum line tidy
  drops
- **THEN** the static pin of `cmd/devtool`, `TestGoModTidyAnswersNothing`,
  fails printing the diff `go mod tidy -diff` answers — 34 lines at the
  drift this pin closed — and `go mod tidy` applied by hand turns it green

### Requirement: The Helm chart is one library-free chart whose defaults are the Kubernetes page
The repository SHALL ship one Helm chart at `deploy/helm/testorama/`
(`Chart.yaml`: `apiVersion: v2`, `name: testorama`, `type: application`,
no `dependencies` — no library, no subchart) and no second deploy
artefact of its class. The chart SHALL NOT be published: no chart
archive on the release (the release check counts the eleven assets it
counts today), no `index.yaml`, no OCI artifact — the install path is a
checkout of the repository at a release tag. A production-shaped values
file SHALL ship beside the chart (`deploy/helm/values.production.yaml`,
outside the packaged directory): the REPORTED DEPLOYMENT'S SHAPE, never
its deployment — Postgres by Secret, a Garage endpoint with
`pathstyle=1`, single sign-on on, `TESTORAMA_AUTH=keys`,
`TESTORAMA_AUTO_CREATE_PROJECTS=false`, two replicas on a ReadWriteMany
claim, a PodDisruptionBudget, an Ingress with nginx's `proxy-buffering`
and `proxy-read-timeout` annotations, a trusted-proxies range — under
the handbook's example hostnames alone, with no image tag pinned (the
chart's `appVersion` is the file's tag).

The chart's defaults SHALL be the Kubernetes page's manifests: the
server Deployment (uid 65532, a read-only root filesystem, the `/tmp`
`emptyDir`, `/data` for `TESTORAMA_TUS_STAGING_DIR`,
`TESTORAMA_ADDR=0.0.0.0:8080`, the `/healthz` and `/readyz` probes on
8080, the `Recreate` strategy, `TESTORAMA_AUTH=keys`, a Postgres URL by
Secret, the page's S3 URL with `pathstyle=1`), the Service (the
image's 8080 as the port named `http`) and the migrate Job. The chart
SHALL render an Ingress stub (`networking.k8s.io/v1`) to the server's
Service, a PodDisruptionBudget (`policy/v1`, off by default) and
`resources`, and SHALL deploy the server image alone — neither the
client image (a CI job image with no Deployment) nor the UI image (that
optional Deployment and its Ingress wiring are returned by name); it
SHALL render
NO Secret, ConfigMap or ServiceAccount, and SHALL manage no Postgres,
no S3 store and no identity provider. Every secret SHALL be a
`secretKeyRef` to a Secret the operator created, named by a value whose
default is the page's name (`testorama-db`/`url`,
`testorama`/`key-pepper`, `testorama-s3`/`access-key-id` and
`secret-access-key`, `testorama-oidc`/`client-id`); the admin token's
and the metrics token's Secrets SHALL have no default and render
nothing while unset.

The migrate Job SHALL be ordered before the Deployment: a `batch/v1`
Job annotated `helm.sh/hook: pre-install,pre-upgrade` (weight `0`,
delete policy `before-hook-creation`) at the Deployment's own image and
tag, `args: ["migrate"]`, `TESTORAMA_DB` from the database Secret and
no other variable, `backoffLimit: 0`, `restartPolicy: Never`. While
migrations are enabled (the default) the Deployment's arguments SHALL
be `serve` then `--no-migrate`; with them disabled the chart SHALL
render no Job and a `serve` that migrates at boot. Every `TESTORAMA_*`
name the templates set SHALL be one the server binary reads — named in
the generated configuration schema (`schemas/config.v1.json`, a
sufficient list, never a complete one) or cited by its reading site
(`TESTORAMA_TUS_STAGING_DIR`, `internal/server/tus.go`) — and the chart
SHALL set no client secret. At
any replica count the Service SHALL carry no `sessionAffinity` and no
affinity annotation (single sign-on's state and the hosted MCP
endpoint's sessions are database rows); `strategy` SHALL be `Recreate`
by default and `RollingUpdate` by value, anything else refused at the
render.

The chart's `version` SHALL be the chart's own: it moves when the
chart's templates or values change, in that change's own commit — a
patch for a fix or a default that keeps every value's name and meaning,
a minor for a new template or value, a major for a removed or renamed
value or a changed default behaviour — and an app release that changes
nothing under `deploy/helm/` leaves it. `appVersion` SHALL be the
release tag with its `v`, and the default image tag (`image.tag` empty
means it). The tag SHALL be set per release by hand — `appVersion` is a
server-image reference and moves with the handbook's pinned tag, in the
commit ahead of the cut — and the release recipe (`_release-cut`) SHALL
write nothing under `deploy/helm/`. The release workflow's `tag-guard`
job SHALL verify it, by a step after its checkout that refuses a tag
whose chart `appVersion` differs from the tag, before any other job
spends a minute. The workflow never writes to the
repository.

#### Scenario: The chart's defaults are the page
- **WHEN** the chart renders with its default values
- **THEN** the Deployment is the page's (uid 65532, the read-only root, the two mounts, the address, the probes), the Service selects it on the port named `http`, the migrate Job carries the three hook annotations and the database Secret alone, and the Deployment's arguments read `serve` then `--no-migrate`; the Job on another tag, `--no-migrate` dropped, or the hook narrowed to one phase fails the pin

#### Scenario: Two replicas, no session affinity
- **WHEN** the chart renders at `replicaCount=2`, then with the strategy `RollingUpdate`, then with a strategy outside the two
- **THEN** the first reads `replicas: 2` and no render carries a `sessionAffinity` key or an affinity annotation, the second reads `type: RollingUpdate`, the third fails the render; a `sessionAffinity: ClientIP` on the Service, or a misspelled `replicaCount` in the template (lint alone stays green), fails the pin

#### Scenario: No secret is templated, every name is the binary's
- **WHEN** the templates and the two values files are read
- **THEN** no template renders a Secret, a ConfigMap or a ServiceAccount, every `TESTORAMA_*` name the templates and the files set is in the schema's names or cited by its reading site, and no client secret is set; a Secret template, a `TESTORAMA_OIDC_CLIENT_SECRET` entry, a misspelled variable, or an `appVersion` without its `v` fails the pin

#### Scenario: The production-shaped file is a shape, never a deployment
- **WHEN** `deploy/helm/values.production.yaml` renders
- **THEN** the render carries `pathstyle=1`, the single sign-on pair, `TESTORAMA_AUTH` `keys`, auto-create at `false`, `replicas: 2`, a claim on `/data`, a PodDisruptionBudget, the two nginx annotations and a trusted-proxies range, and the file pins no image tag and names no hostname of the reported deployment; `pathstyle=1` dropped, or a tag pinned in the file, fails the pin

#### Scenario: A release names itself in the chart
- **WHEN** a tag of either shape is pushed
- **THEN** `tag-guard` refuses the push before any other job when `Chart.yaml`'s `appVersion` is not the tag, naming the file, and a cut whose commit carries the hand-bumped line passes it; the guard's step removed, or placed before its checkout, fails the pin

### Requirement: The chart is valid at every tip
The `ci` workflow SHALL run a job `helm` on every pull request and
every push to `main`, with no `needs` and no `if` (it runs through the
fast path too), before the required `ci` gate closes: `runs-on:
ubuntu-latest`, an explicit `timeout-minutes`, the job-default shell
`bash` declared under `defaults.run`, NO job-level environment naming
the `runner` context (it exists at step level only), checkout with
`persist-credentials: false`, and no permission beyond the workflow's
`contents: read`. The job SHALL install Helm at a pinned version from
the release tarball, verified by `sha256sum -c` against the digest
recorded in the workflow (today v3.19.0), the way `just` and `sqlc` are
installed — no third-party action — and every `uses:` SHALL be a commit
SHA with its version comment. The job SHALL run ONE script,
`scripts/ci/helm-chart.sh`, and nothing else of the product. The script
SHALL require `helm` on `PATH` and fail naming it when absent (never a
skip), write its renders under
`${TMPDIR:-${RUNNER_TEMP:-/tmp}}/helm-chart/`, run `helm lint --strict`
over the default values and over the production-shaped file and
`helm template` over both, over `--set replicaCount=2` and over
`--set migrations.enabled=false`, and assert the rendered facts — the
migrate Job's order and image, the replicas without affinity, the
production shape, no `kind: Secret` in any render — each failure one
line naming the render and the fact. The exit code alone SHALL NOT be
the verdict: a misspelled value reference renders an empty field and
stays green on lint and template, so the rendered facts are read. The
`ci` aggregator's `needs` SHALL carry `helm`, and its always-required
loop SHALL name it. The letter a render cannot show — the chart's
kinds, the environment's names, the job's shape and the guard's step —
SHALL be a static read under `cmd/devtool`.

#### Scenario: A broken chart never merges
- **WHEN** a pull request carries a template that does not parse, a values file that does not parse, a Job without its hook, a Service with session affinity, or a production-shaped file without `pathstyle=1`
- **THEN** the `helm` job is red naming the file and the line, or the render and the fact, and the `ci` gate is red

#### Scenario: The job is shaped by the workflow laws
- **WHEN** `ci.yaml` is read by actionlint in `ci-checks` and by the static read
- **THEN** the job carries its laws and the aggregator names it; a job-level `env:` naming `runner.temp` is red by actionlint before any leg runs and by the static read, and the job dropped from the aggregator's `needs` or its required loop is red by the static read

#### Scenario: The script fails naming a missing Helm
- **WHEN** the script runs where `helm` is not on `PATH`
- **THEN** it exits non-zero naming the binary, and never skips

### Requirement: The release step is written where the release is cut from
The hand-bumped `appVersion` SHALL be stated in the handbook's release
recipe and in the lane-master skill's release checklist — the two places a
cut is read from — in its place in the order: BEFORE the cut. (The step is
the Helm chart requirement's, "The Helm chart is one library-free chart
whose defaults are the Kubernetes page": the tag set by hand in the commit
ahead of the cut, verified by `tag-guard`.) `DEVELOPMENT.md`'s "Cutting a
release" section SHALL say that `deploy/helm/testorama/Chart.yaml`'s
`appVersion` names the tag, bumped by hand in the commit ahead of the cut,
and that the release guard (`tag-guard`) refuses the tag otherwise, before
any other job spends a minute; `.agents/skills/lane-master/SKILL.md` SHALL
carry a short release checklist section with the same line. Both SHALL be
prose: no recipe, no workflow and no lane law changes with them.

#### Scenario: A cut is read from the handbook or the skill
- **WHEN** a maintainer reads `DEVELOPMENT.md`'s "Cutting a release"
  section, or the master reads the lane-master skill's release checklist
- **THEN** both name the step — the chart's `appVersion` names the tag,
  bumped by hand in the commit ahead of the cut, and `tag-guard` refuses
  the tag otherwise before any other job spends a minute — and the step
  stands before the cut in each; the handbook's step, or the skill's
  section, removed fails the pin

### Requirement: Every `just` download in the workflows retries
Every workflow step that downloads `just` from its GitHub release SHALL
make three attempts a short sleep apart and fail loudly after the last:
the failure's one error line names the URL and the attempts, and the
step exits non-zero, so a job that goes red for the download says so by
name. A failed download SHALL NOT pass silently: the pipeline's status
is read with `pipefail`, so an attempt fails whenever `curl` fails,
whatever `tar` makes of the stream. Nothing else of the step changes:
the pinned version, the install path, the step's name and its condition
stay as they were. The pin is a grep, since no gate in the tree parses
the workflows beyond their YAML: the retry's block stands whole at every
download site — its marker, its loop, its `pipefail`, its `sleep 5` and
its loud-failure line — the counts equal (sixteen sites over five
workflows at the change: the CI and release workflows' thirteen, the
docs, docs-screenshots and security workflows' one each); the YAML
parses, which the CI's own `actionlint` step reads. A site without the
retry reds the pin; so does a download step added to a workflow without
it.

#### Scenario: A release asset is not served for a moment
- **WHEN** the `just` tarball's download fails on the first or the
  second attempt of a step
- **THEN** the step waits five seconds, tries again, and the job proceeds
  as before once an attempt succeeds

#### Scenario: The download fails every time
- **WHEN** all three attempts of a step fail
- **THEN** the step exits non-zero after one error line naming the URL
  and the three attempts, and the job's red names the download

### Requirement: The Go files are gofmt-clean
`gofmt -l`, run with the gofmt of the toolchain the module selects, SHALL
name no Go file of the tree (tracked or newly written; `.git`,
`node_modules`, `_work` and `.claude` are not the tree's). The pin SHALL
compare and never rewrite.

#### Scenario: A file lands off gofmt's form
- **WHEN** a change leaves a Go file that `gofmt -l` names
- **THEN** the static pin of `cmd/devtool`, `TestGofmtCleanTree`, fails
  naming the file; `gofmt -w` applied to it turns the pin green

### Requirement: The token lint answers the same on every run
`scripts/token-lint.sh` SHALL decide whether a referenced token is defined
without a pipe whose writer can die under `pipefail` when the reader
leaves at its match: a defined token never reads as missing, whatever the
timing or the size of the definitions list.

#### Scenario: A large definitions list
- **WHEN** the lint runs over a tree whose definitions list is many pipe
  buffers long and whose one referenced token sorts first
- **THEN** it exits 0 (`TestTokenLintReadsADefinedTokenAsDefined`); with
  the membership test piped into `grep -q` the pin reds, the token read
  as missing

### Requirement: The web type check is incremental and never trusts a timestamp

The web app's type check SHALL reuse the result of the clone's last
check and look again only at what changed, whether it runs alone
(`pnpm run check`) or as the first half of `pnpm run build`. The cache SHALL live in the clone,
never in a `node_modules` that clones share.

A check SHALL never pass on the strength of a timestamp alone. When any
input of any project changed on disk after the last green check started
(edited, added, deleted or replaced, whatever modification time it
carries), or when the lockfile or the installed dependencies did, the
caches not being refused, the check SHALL compare contents in every
project, the test project's imports from `src` included, and SHALL
print one line saying why: the first changed file, or, where the caches
themselves cannot be trusted (one is missing, their times differ after
a check that did not end green, or all stand at the epoch), that
instead, naming no source file. After a green check the cache SHALL
count as fresh from the moment that check started, before it looked at
any file, also when the check rewrote it; after a red or an interrupted
one, or a run that checked nothing (`--dry`), it SHALL not.

`--force` SHALL read no cache. The seed's `make` and `just check
committed-full` SHALL use it; a lane's own checks SHALL not need it.

The type check SHALL run once per lane (the lane law). The implementer
SHALL check the types once before the handoff and once after each fix
round, through `dev web types` or `pnpm run check`, the log named in
the handoff. The lane's logged type check is one of the gates read; a
handoff without it SHALL be returned. A reviewer's build, an evidence
pair and a journey rebuild of that commit SHALL bundle only: their
commit is already checked. The merged tree's check SHALL be CI's web job,
on the pull request and again on `main`, which has no cache and is full.

The web app SHALL have a bundle-only build that runs no type check:
`pnpm run build:bundle` is `vite build` and nothing else, and `pnpm run
build` SHALL stay the type check followed by that bundle. `dev web
bundle` (`just web bundle`) SHALL write the build stamp, bundle, embed
the app and build the binary through the web gate, with no install and
no type check, so it works in a clone whose `node_modules` is a link;
`dev web build` SHALL keep its install and its check. The five
evidence-pair builds (`declared-pair.sh`, `git-link-evidence-pair.sh`,
`packs-evidence-pair.sh` and `projects-repo-key-pair.sh` under
`scripts/`, and `web/tests/journey/viewer-cookie-recipe.sh
capture-before`) SHALL bundle only, calling `vite build` itself, since
the before clone they build may predate the bundle script. The hand
build of the tip that the viewer-cookie recipe's header names SHALL
bundle only too.

The checker SHALL be `vue-tsc` 3.4.5 or later: the floor in
`web/package.json` SHALL NOT fall below it. A version of the checker
SHALL be taken only when the peak memory of a clean full check
(`--force`, no cache in the clone) of this tree is 2.6 GB or less,
counted as `/usr/bin/time -v`'s maximum resident set size in kbytes
over a million.

#### Scenario: Nothing changed
- **WHEN** a lane runs the type check twice with no edit between
- **THEN** the second run reads no source file's contents and is green

#### Scenario: A mutant is restored with its old timestamp
- **WHEN** a file with a type error takes the place of a checked file
  and carries that file's old modification time (`cp -p`)
- **THEN** the next check compares contents and fails naming the error

#### Scenario: A source edit breaks only a spec
- **WHEN** an export under `web/src` that only a spec imports is
  renamed or its file deleted, and no spec is edited
- **THEN** the next check fails naming the spec

#### Scenario: A dependency changed
- **WHEN** the lockfile or the installed dependencies changed after the
  last green check and no source file did
- **THEN** the next check compares contents and reads the new types

#### Scenario: An edit lands while the check runs
- **WHEN** a check that rewrites the cache is running and a file is
  edited after the check has read it and before it ends green
- **THEN** the next check looks at the file

#### Scenario: A check is killed half way
- **WHEN** a clone's first check is killed after it wrote one project's
  cache and before the others, and a file was edited while it ran
- **THEN** the next check compares contents in every project

#### Scenario: The train's check
- **WHEN** `just check committed-full` reaches its web leg
- **THEN** the type check runs with `--force`

#### Scenario: A bundle runs no check
- **WHEN** a type error stands under `web/src` and `dev web bundle` runs
- **THEN** it succeeds, and `pnpm run check` on the same tree fails
  naming the error (`TestTheBundleScriptRunsNoTypeCheck`,
  `TestWebGates`)

#### Scenario: A rebuild in a clone with a linked install
- **WHEN** `dev web bundle` runs in a clone whose `node_modules` is a
  link
- **THEN** it takes the web gate, installs nothing, checks no types and
  leaves a binary that serves the app
  (`TestTheBundleRecipeInstallsAndChecksNothing`,
  `TestEveryWebBuildAndCheckGoesThroughTheGate`)

#### Scenario: An evidence pair's side
- **WHEN** one of the five evidence-pair builds builds a side, a base
  that predates the bundle script included
- **THEN** it bundles with `vite build` and runs no type check
  (`TestTheEvidencePairScriptsBundleOnly`)

#### Scenario: A handoff with no type check
- **WHEN** a lane hands off and names no log of a type check
- **THEN** the handoff is returned

#### Scenario: A floor below the checker's
- **WHEN** `web/package.json` asks for a `vue-tsc` below 3.4.5
- **THEN** the floor pin in `web/tests/typeCheckCache.spec.ts` reds

#### Scenario: A version over the memory bar
- **WHEN** a version's clean full check peaks above 2.6 GB
- **THEN** it is not taken

### Requirement: A new clone starts from a seeded type check

After a merge `just lane-seeds` SHALL refresh a machine-wide seed of the
type check's cache (`lane-workspaces`, "A workspace starts from its
base's build"), made by a forced, green check of a tree with no change
under `web/`; a
red check or a changed tree SHALL leave the previous seed as it was.
Creating a clone, or provisioning a lane workspace
(`scripts/lane-workspace.sh provision`), SHALL copy the seed into it
with its timestamps at the epoch, so the tree's first check compares
contents with it. A seed SHALL be offered only to a tree with the same
TypeScript, the same vue-tsc and the same path to its `node_modules`;
any other tree, and a machine with no seed, SHALL get none, with one
line saying why and no failure. The seed SHALL carry the record of
what made its caches. A cache already in the tree SHALL never be
replaced. The lane workspaces SHALL have one layout (a Paseo worktree
workspace), and the seed SHALL be made in that layout: `just lane-seeds`
runs `make` in the standing base workspace at the merged commit, so one
seed serves them all. A clone of another layout gets none, as before.

#### Scenario: A new tree's first check

- **WHEN** a workspace of the lanes' layout is seeded and its tree
  differs from the seed's commit in a few files
- **THEN** its first check looks again at those files and what imports
  them, and a type error in one of them fails it

#### Scenario: The seed is older than the tree

- **WHEN** the seed was made some landings ago
- **THEN** the first check is slower and its verdict is the same

#### Scenario: Another layout

- **WHEN** a tree with another path to its `node_modules` asks for the
  seed
- **THEN** it gets none, one line says why, the command exits 0, and
  its first check is a full one

#### Scenario: The seed is made where the lanes run

- **WHEN** `just lane-seeds` makes the seed in the base workspace at the
  merged commit
- **THEN** a new lane workspace's `apply` seeds its caches, and a clone
  under the scratch root gets none

#### Scenario: The forced check is red

- **WHEN** the forced check that makes the seed fails
- **THEN** no seed is written and the previous one stays

### Requirement: A cache is trusted only from the same checker and configuration

Beside its caches a clone SHALL keep a record of what made them: the
path from `web/` to the real `node_modules`, the exact TypeScript and
vue-tsc versions, a hash of the installed lockfile's entries of the
checker (`typescript`, `vue-tsc`, `@vue/language-core`, `@volar/*`) and
a hash of every TypeScript configuration a project reads. A check that
finds caches whose record differs from its own, or that carry none,
SHALL refuse them: it SHALL remove them, print one line naming each
difference (both versions, or the configuration or toolchain that
differs) and run a full check. The record SHALL be written before the
check runs, not after a green one, so a red or killed check's caches
stay reusable.

#### Scenario: A cache from another checker version
- **WHEN** the record beside the caches names another vue-tsc
- **THEN** the line `type-check: cache refused:` names both versions and
  the check is full

#### Scenario: Another build of the checker under one version
- **WHEN** an entry of the installed lockfile that belongs to the checker
  changed
- **THEN** the caches are refused, the line naming the toolchain

#### Scenario: Another configuration
- **WHEN** a TypeScript configuration, or one it extends, changed
- **THEN** the caches are refused, the line naming the file

#### Scenario: Another layout
- **WHEN** the record names another path to `node_modules`
- **THEN** the caches are refused, the line naming both paths

#### Scenario: A cache that does not say what made it
- **WHEN** caches stand with no record beside them
- **THEN** they are refused

#### Scenario: A dependency outside the checker
- **WHEN** the installed lockfile changed in another package's entry
- **THEN** the caches are reused and contents are compared

#### Scenario: A red check's cache
- **WHEN** a clone's first check is red and the check runs again
- **THEN** its caches are reused

### Requirement: A landing's type check starts from the implementer's cache

The merged tree's type check SHALL be the pull request's `web` job, which
runs on GitHub's merge of the branch and `main`. Where the master checks
a merged tree on the box, that check SHALL run from the caches of
the implementer's tree (its lane workspace, or a clone), copied with
their record at the epoch (`scripts/web-types-seed.sh apply <tree>
<from>`), so that it compares contents and looks again only at what
differs from the tested tip and what imports it. It SHALL be full only
when those caches are refused or there are none. A `<from>` with no
cache SHALL fall back to the seed, with a line saying so; a `<from>`
that is no tree SHALL be an error. Caches SHALL never be added beside
caches that another record covers. The seed's `make` SHALL stay a
forced check, run by `just lane-seeds` in the base workspace at the
merged commit.

#### Scenario: The merged tree equals the tested tip

- **WHEN** a fresh landing workspace takes the implementer's caches
  and its web sources equal the implementer's
- **THEN** the check is green and its verdict line says it reused the
  cache

#### Scenario: The merged tree differs

- **WHEN** a file of the merged tree has a type error that the
  implementer's tree did not
- **THEN** the check reusing the caches fails naming it

#### Scenario: The implementer's tree holds no cache

- **WHEN** `<from>` holds no cache
- **THEN** the seed is applied and a line says so

#### Scenario: The landing workspace already holds another check's caches

- **WHEN** its caches carry a record unlike the source's
- **THEN** nothing is added and one line says why

### Requirement: Each type check says what it cost

Every run that checks SHALL end with one line, `type-check: verdict:`,
giving the outcome (green or red), whether it reused the caches (all of
them, or how many of how many) or was full and why (`--force`, no cache,
refused), the wall time in seconds and the checker's peak memory in GB
(maximum resident set size in kbytes over a million).

#### Scenario: A reused check
- **WHEN** a check reads the caches of an earlier one
- **THEN** its verdict line says `reused the cache` with a time and a
  peak

#### Scenario: A full check
- **WHEN** a check reads no cache
- **THEN** its verdict line says `full check` and why

### Requirement: A read of the installed type checker is no web build or check

The web gate's pin SHALL take a READ of the installed type checker out of
a line before it reads the line for a web build or check, and the rest of
the line SHALL be read as any other: a run beside a read is still a site.
The pin is `TestEveryWebBuildAndCheckGoesThroughTheGate`
(`cmd/devtool/web_gate_test.go`). The reads SHALL be forms, each by its
exact text with its reason, in one list (`webReads`): an allowlist of
forms, never of lines or of files. A new read SHALL join the list by its
exact form, with its reason; a line that runs the checker SHALL go through
the web gate (`scripts/compile-slot.sh --web`) or not exist.

#### Scenario: The lane workspace's shared-install check
- **WHEN** the pin reads `scripts/lane-workspace.sh`, whose
  `holds_type_check` loops over `typescript vue-tsc` to read each
  package's installed version, and whose `shared_install` names the two
  packages in its refusal
- **THEN** it counts no web build or check on either line, and its sites
  are exactly the lawful list (`want`)

#### Scenario: The cure reverted
- **WHEN** the two forms of `scripts/lane-workspace.sh` are gone from
  `webReads`
- **THEN** the pin fails naming the loop head and the refusal, and the
  sites it lists hold that script twice

#### Scenario: A run beside a read's form
- **WHEN** a line of a script carries a read's form and runs the checker:
  the loop head made a one-liner that runs `vue-tsc`, or a refusal made to
  carry `pnpm run check`
- **THEN** the pin fails on that line

### Requirement: A pre-release section stands as its tag holds it

A pre-release cut SHALL put every EARLIER pre-release section of
`CHANGELOG.md` back as its own tag holds it — `vX.Y.Z-<pre>.N:CHANGELOG.md`,
the header and the body byte-equal — after git-cliff re-renders the file
and `scripts/changelog-prerelease.py fold` has kept the version's
pre-release sections, and before `git add CHANGELOG.md`, by
`scripts/changelog-prerelease.py restore --file CHANGELOG.md --except
<the version being cut>` (`just release cut <level> --pre <channel>`, the
justfile's `_release-cut`). (git-cliff renders the whole changelog from
commits at every cut and its body template prints pull-request-matched
commits alone, so a pre-release's hand-worded lines — its notes paragraph
and its lines without a pull request — live in the tagged file alone;
without the step they vanish at the next cut.) The section being cut
SHALL be left as the render and the fold made it. A pre-release section
whose tag the repository does not hold, or whose tagged file lacks the
section, SHALL stop the step with a message naming the tag, before
anything is written. The step SHALL run at a pre-release cut alone: the
stable cut's fold drops the pre-release sections by design ("Prerelease
flow"). The per-domain changelogs (`changelogs/*.md`) SHALL NOT be
restored: no hand-worded line lives in them (the release note is written
into `CHANGELOG.md`'s section alone).

#### Scenario: Two earlier alphas survive the next cut byte-equal
- **WHEN** a repository holds `v0.1.0-alpha.1` and `v0.1.0-alpha.2`, each
  tag's `CHANGELOG.md` carrying its section with the auto note, a
  hand-worded notes paragraph and a line without a pull request, and the
  file as the alpha.3 cut's render leaves it (both sections re-printed
  with their pull-request line alone, alpha.1's with no group at all)
  runs through the recipe's two steps, `fold --keep-version 0.1.0` then
  `restore --file CHANGELOG.md --except 0.1.0-alpha.3`
  (`cmd/devtool/changelog_restore_test.go`)
- **THEN** the alpha.1 and alpha.2 sections are byte-equal to their tags'
  (header, note, notes paragraph, every line, the compare link), the
  alpha.3 section is as the render wrote it, the preamble and the section
  order are unchanged, the step's one line names the two sections it
  restored, and a second run of the step changes no byte

#### Scenario: A tag is missing
- **WHEN** the step meets a pre-release section whose tag the repository
  does not hold (`v0.1.0-alpha.2` deleted)
- **THEN** it exits non-zero naming `v0.1.0-alpha.2` and writes nothing:
  the file is byte-identical to what the render left

#### Scenario: The cure reverted
- **WHEN** the `restore` call is gone from the justfile's `_release-cut`
  recipe (`TestReleaseCutRestoresEarlierPrereleaseSections`)
- **THEN** the pin fails: the recipe's steps are not fold < restore <
  `git add CHANGELOG.md`, the restore on the pre-release branch alone;
  the restore moved before the fold, or after `git add`, fails it the
  same way

#### Scenario: The step reads the working tree in place of the tag
- **WHEN** `restore` is made to take each section from the file as
  rendered instead of `git show <tag>:CHANGELOG.md` (the step a no-op)
- **THEN** the cell fails: both sections keep the render's line alone and
  have lost their notes paragraphs

### Requirement: The release checklist names the quiet-box run

Both places a cut is read from SHALL carry, BEFORE the cut's step in
each, the quiet-box run: the handbook's release checklist
(`DEVELOPMENT.md`, "Cutting a release") and the lane-master skill's
(`.agents/skills/lane-master/SKILL.md`, "The release checklist") — the
step the journey battery owes (`openspec/specs/journey-battery`: "The
quiet-box run SHALL be the same recipe in its strict form, run by hand on
a quiet box before a release"): `just scale quiet-box` green on a quiet
box, turbo off, the log named; or the owner's waiver in the ledger. Both
SHALL be prose: no recipe, no workflow and no lane law changes with them.

#### Scenario: A cut is read from the handbook or the skill
- **WHEN** a maintainer reads `DEVELOPMENT.md`'s "Cutting a release"
  section, or the master reads the lane-master skill's release checklist
- **THEN** each carries the step — `just scale quiet-box`, turbo off, the
  log named, or the owner's waiver in the ledger — before its cut step
  (`just release cut`); the step removed from either fails the pin
  (`cmd/devtool/release_checklist_test.go`), as does a step placed after
  the cut's

