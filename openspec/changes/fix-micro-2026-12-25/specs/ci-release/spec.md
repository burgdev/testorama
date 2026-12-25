# ci-release Specification (delta)

## ADDED Requirements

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

## MODIFIED Requirements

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
race battery onto one runner (`openspec fix-ci-gates-alpha` FF-R2-1):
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
  web build` before it serves anything: `journeys`, a matrix of four,
  each runner running `just journey --shard=N/4` against its own
  scratch server and seed on its own port (`JOURNEY_PORT`), the
  recipe's own file filter kept, so that the four shards together run
  every cell of the serial journey gate and none twice; and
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
  workflow: `web-security` required on every push and every full
  pull-request run (skipped only where the fast path skips the web
  matrices), `journeys` (all four shards) and `e2e-dogfood` required
  on every push to `main`; SHALL merge all shard coverage profiles on PRs via
  `just _ci-merge-cover` (asserting the exact expected profile count),
  print the total coverage percentage, and upload the single
  `go-coverage-profile` artifact;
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
  action, unreachable SHA, or diff outside `openspec/FOLLOWUPS.md`,
  `_work/*`, `docs/*`, and root `*.md`) AND SHALL prove the superseded
  `before` head by querying
  `GET /repos/{owner}/{repo}/actions/workflows/ci.yaml/runs?head_sha=<before>`:
  `plan` SHALL emit `run=false` ONLY when every changed path matches
  AND the latest `ci.yaml` run for `<before>` has `status == completed`
  and `conclusion == success` (failing closed to `run=true` on
  `cancelled`, `failure`, `timed_out`, `startup_failure`,
  `in_progress`, absent run, missing token, or API error), so a ledger
  push that cancelled an in-flight code run runs the full matrix
  (`~185–190` billed minutes in `ci.yaml`) — `~190–195`
  with the `e2e-pg-s3` leg (`add-ci-pg-s3-e2e`) while a ledger push after a
  green run skips Go and web test matrices while `ci-checks` (including
  the strict docs build) still runs and the `ci` aggregator accepts the
  skipped test legs as satisfied (`~8–9` billed minutes);
- Local single-box `just check` (`_ci`), `just release` (`_ci-release`),
  and `just test-server` (with `SERVER_SHARD_INDEX` unset) SHALL stay
  unchanged.

#### Scenario: PR and merge gates
- **WHEN** CI runs on a pull request
- **THEN** it runs Tier 2 (`just check`), the strict docs build
  included (the PR job installs pnpm, node and the docs-site
  dependencies, as the push job does), and uploads the merged coverage
  profile as an artifact
- **WHEN** CI runs on a push to main
- **THEN** it runs Tier 3 (`just release`)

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
- **WHEN** `.github/workflows/ci.yaml` runs on a pull request against a
  two-vCPU `ubuntu-latest` runner pool
- **THEN** `ci-checks`, 6 `go-sweep` shards (`scripts/go-sweep-shard.sh`),
  1 `go-heavy` leg per `scripts/test-heavy.txt` row, 4 `go-server`
  shards (building the embedded web bundle via `just web build` before
  `SERVER_SHARD_INDEX=1..4`, `SERVER_SHARD_PARALLEL=2`,
  `TESTORAMA_SKIP_SLOW=1`), and `web` run in parallel with `RACE_P=1`
  and `RACE_SLOTS=1` satisfying the race-slot guard on every Go runner,
  every non-server and non-carved server test runs with `-race` and
  atomic coverage, and the `ci` gate job fails closed on any non-success
  leg and merges all expected shard profiles into one
  `go-coverage-profile` artifact — the `e2e-pg-s3` leg
  (`add-ci-pg-s3-e2e`: a Postgres in the `C` collation and a path-style
  Garage, `TESTORAMA_AUTH=keys`, tus, the read sweep and the log scan)
  runs in parallel with them on every `run=true` pull request and on
  every push to `main`

#### Scenario: Ledger-only PR push fast-paths only after a proven previous head
- **WHEN** a pull-request `synchronize` push changes only paths under
  `openspec/FOLLOWUPS.md`, `_work/`, `docs/`, or root `*.md` (the diff read with
  rename detection off, so a rename counts its source path as well as its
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
  succeeds if and only if `plan` and `ci-checks` succeed (a broken docs
  build still fails `ci`, a ledger push that cancelled an in-flight
  code run executes the full matrix, pushes to `main` never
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

#### Scenario: The journeys run as four shards
- **WHEN** a push to `main` runs the tier-3 tail
- **THEN** four `journeys` runners each build, serve and seed their own
  server and run their own quarter of the journey gate; a red cell
  fails its shard and `ci`, and the other three shards still run to
  their end

#### Scenario: A red browser security suite reds `ci`
- **WHEN** `web-security` fails on a push or on a full pull-request run
- **THEN** the `ci` job fails, naming `web-security`
