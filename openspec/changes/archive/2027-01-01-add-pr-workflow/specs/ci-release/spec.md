# ci-release Delta

## MODIFIED Requirements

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
