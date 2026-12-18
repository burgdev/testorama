# ci-release Specification (delta)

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

Every `justfile` recipe that runs `pnpm install` in the working tree
(`_web-install`, `_web-build`, `_web-build-steps`, `journey`, `scale`,
`visual` and `security-browser` over `web/node_modules`, and
`_docs-install` over `docs-site/node_modules`) SHALL refuse with exit
2 before starting a scratch server, taking a compile slot or invoking
`pnpm` whenever its `node_modules` path is a symlink (live or
dangling), naming the law that a clone running an installing gate
carries a real, private install (`fix-micro-2026-12-12`).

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
  the Tier-3 tail (`just _ci-release-tail`, embedding `web/dist` via
  `_web-build` before `journey`);
- The `ci` aggregator job SHALL fail closed whenever any required leg
  does not succeed, SHALL merge all shard coverage profiles on PRs via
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
  github.ref`) with `cancel-in-progress: ${{ github.event_name !=
  'push' }}` (cancelling superseded PR runs immediately, never
  cancelling pushes to `main`), and `.github/workflows/release.yml`
  SHALL define a top-level `concurrency` group keyed by workflow,
  event, and ref with `cancel-in-progress: false` (never cancelling a
  release tag); on `pull_request` `synchronize` events, `plan` (carrying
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

#### Scenario: The journey recipe refuses a symlinked node_modules before installing
- **WHEN** `web/node_modules` is a symlink (live or dangling) and
  `just journey` — or any other working-tree installing recipe
  (`_web-install`, `_web-build`, `_web-build-steps`, `scale`, `visual`,
  `security-browser`) — runs
- **THEN** the recipe refuses with exit 2 before starting
  `_journey-serve`, before taking a compile slot and before invoking
  `pnpm`, naming `web/node_modules` as a symlink and stating the law
  that a clone running the gate carries a real, private install;
  `_docs-install` refuses a symlinked `docs-site/node_modules` the same
  way before invoking `pnpm`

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
  code run executes the full matrix, and pushes to `main` or release
  tags never cancel or fast-path)

## ADDED Requirements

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
