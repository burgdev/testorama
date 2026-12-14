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
  `scripts/ci-fast-path.sh` over `git diff --name-only before after`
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
  (`~185–190` billed minutes in `ci.yaml`) while a ledger push after a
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
  `go-coverage-profile` artifact

#### Scenario: Ledger-only PR push fast-paths only after a proven previous head
- **WHEN** a pull-request `synchronize` push changes only paths under
  `openspec/FOLLOWUPS.md`, `_work/`, `docs/`, or root `*.md`
- **THEN** `ci.yaml`'s `concurrency` group cancels any superseded
  in-flight PR run, `plan` (`scripts/ci-fast-path.sh`, with
  `actions: read`) queries `ci.yaml`'s latest run for the `before` SHA
  and emits `run=false` ONLY when that run completed with conclusion
  `success` (answering `run=true` fail-closed on `cancelled`,
  `failure`, `timed_out`, `startup_failure`, `in_progress`, absent, or
  unreadable API); when `run=false`, Go and web test matrices skip
  while `ci-checks` (including `just _docs-build`) still runs and `ci`
  succeeds if and only if `plan` and `ci-checks` succeed (a broken docs
  build still fails `ci`, a ledger push that cancelled an in-flight
  code run executes the full matrix, and pushes to `main` or release
  tags never cancel or fast-path)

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
binaries, and every final stage (`distroless/static-debian12:nonroot`
and official multi-arch `nginx:1.28-alpine`) SHALL remain on the target
platform with zero `RUN` instructions (base pull and `COPY` only,
including `COPY --chmod=0755` for `docker/ui-init.sh` and copying the
validated configs from `nginx-check` so BuildKit always executes the
`nginx -t` ship-check). Every CI multi-arch docker build job SHALL carry
an explicit `timeout-minutes` derived from measured native multi-arch
build time times a named safety margin rather than the 360-minute
GitHub Actions default: `timeout-minutes: 45` on `.github/workflows/docker.yml`'s
`pr` build-only job and `timeout-minutes: 50` on `.github/workflows/docker.yml`'s
`edge` and `.github/workflows/release.yml`'s `docker` push jobs.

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
  binaries (and the official `linux/arm64/v8` `nginx:1.28-alpine` base
  for the UI image), and each CI docker job enforces its explicit
  `timeout-minutes` bound (`45m` PR build-only, `50m` edge and release
  push) so any emulation regression or registry hang fails red well
  below the 360-minute default
