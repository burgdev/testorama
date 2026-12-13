# Proposal: fix-ci-gates-alpha

<change type="fix-ci-gates" scope="ci, security, deps, queries, semgrep, gitleaks">The alpha release PR's CI and security gates in one batch</change>

## Why

The alpha release PR (`burgdev/testorama#1`, `design-testorama-allure-architecture`
into `main`) ran the repository's GitHub Actions workflows for the first time
and surfaced nine CI and security gate failures across `ci.yaml`, `security.yml`,
`release.yml`, `internal/db/queries/`, `web/package.json`, `go.mod`,
`.semgrep/web.yml` and `.gitleaks.toml`. Under rulings A13 and A16 (config,
dependency and citation fixes batched into one spec-as-list, one lane, one
review, one landing), every item was measured from the PR's job logs
(`150599210939`, `150599210645`, `150599295269`, `150599295108`,
`150599295257`, `150599294934`) and reproduced locally in a self-contained
private clone off tip `3c053465` before editing.

No file under `web/src/` changed (`git diff -- web/src` empty; A18: zero
pixels move, code review alone). Two spec deltas
(`specs/security/spec.md` and `specs/ci-release/spec.md`) record every
place where written law moves: the design D11 markdown `v-html` ruling
(`Ingested content is untrusted`), the CodeQL `actions: read` permission
and code-scanning availability probe (`CI security workflow and cadence`),
the report-only 403/404 probe on `dependency-review` (`Mechanical
dependency gates`), and the sharded two-vCPU CI matrix for Tier 2 / Tier 3
(`Three-tier verify ladder`), assembled through `build-deltas.py` with
**0 lost words** across all four requirements. The tenancy SQL law's
letter is untouched.

## What Changes

THE LIST (items 1–9, each measured first, then fixed).

### 1. THE LINT (`.github/workflows/ci.yaml`): pin `golangci-lint` `v2.15.0`

- **Measure**: job `150599210939` failed in 87 ms (exit 3):
  `Error: can't load config: the Go language version (go1.24) used to build golangci-lint is lower than the targeted Go version (1.27.3)`
  because `ci.yaml` pinned `version: v2.1.0` under `golangci-lint-action`
  v7.0.1. Locally `golangci-lint --version` is `2.15.0 built with go1.27.3`
  (tag `v2.15.0` verified present on `golangci/golangci-lint` releases).
- **Fix**: pin `version: v2.15.0` in `.github/workflows/ci.yaml`.
- **Proof**: `just lint` (`lint-directives`: 1239 Go files clean;
  `golangci-lint v2.15.0 run ./...` against `go 1.27.5`): `0 issues.`.

### 2. THE WEB SUITE's HEAP (`.github/workflows/ci.yaml`): cap workers and Node old-space

- **Measure**: job `150599210645` died inside `_web-test` during
  `pnpm run check` (`vue-tsc -b`) before reaching `vitest`:
  `Mark-Compact (reduce) 2040.6 (2052.5) -> 2033.6 (2044.5) MB` ->
  `FATAL ERROR: Ineffective mark-compacts near heap limit Allocation failed - JavaScript heap out of memory`
  (exit 134). Measured locally with `NODE_OPTIONS="--max-old-space-size=4096"`:
  `vue-tsc -b` peaks at **3,302,724 kB (~3.15 GiB)** RSS (42.41 s);
  `vitest run --maxWorkers=2` peaks at **884,604 kB (~864 MiB)** per worker
  (322/322 test files, 5312 passed | 1 skipped, 474.50 s).
- **Fix (Strategy A — Sharded PR/release matrix, FF-R2-1)**:
  - Set job-level `env` (`TESTORAMA_WEB_WORKERS: '2'` via
    `scripts/web-workers.sh`, `NODE_OPTIONS: '--max-old-space-size=4096'`)
    on `web` (`timeout-minutes: 30`; measured **13.5 min** live on a 2-vCPU
    GitHub runner in PR #1 run `48977409818`).
  - Round 1 fix (`c5ffa686`) added `RACE_P: '1'` and `RACE_SLOTS: '1'` to
    satisfy the race-slot guard (`1 x 1 <= 2/2`) on 2-vCPU runners, which
    Round 2 review (`FF-R2-1`) proved would serialize **~115–152+ min** (at
    20-core lower-bound speeds; **~140–240+ min** on 2 vCPUs) inside
    `ci.yaml`'s 60-minute timeout while still oversubscribing
    `internal/server` at 4×6 = 24 concurrent `-race` servers under a 20m
    shard timeout.
  - **Chosen strategy — Strategy (A): Sharded CI matrix** across standard
    2-vCPU `ubuntu-latest` runners (every test runs with `-race` and
    atomic coverage, zero skips, local `just check` / `just release` /
    `just test-server` untouched, `DEVELOPMENT.md` and `specs/ci-release/spec.md`
    updated):
    - Added `scripts/go-sweep-shard.sh` (deterministic LPT bin-packing by
      `*_test.go` line count across 6 shards over all 64 non-server,
      non-heavy packages; exact union = 64, 0 overlaps; plus `--heavy-json`
      and `--heavy-ceiling <pkg>` with full `scripts/test-heavy.txt`
      manifest validation).
    - Extended `just test-server` with optional 1-based `SERVER_SHARD_INDEX`
      (`1..SERVER_SHARDS`, default unset = run all shards locally).
    - Added sharded CI recipes in `justfile`: `_ci-checks`,
      `_ci-race-guard`, `_test-tier2-sweep`, `_test-tier2-heavy`,
      `_test-tier2-server`, `_ci-merge-cover` (asserting exact expected
      profile count), and `_ci-release-tail` (embedding `web/dist` via
      `_web-build` before `journey`).
    - Wired `.github/workflows/ci.yaml` (`plan`, `ci-checks`, 6 `go-sweep`,
      dynamic `go-heavy`, 4 `go-server`, `web`, `release-e2e` on `push`,
      fail-closed `ci` aggregator checking every needed job — including
      `web`, closing FF-R3-1 with 0 min added PR wall — and merging all 15
      `.cover` profiles into `go-coverage-profile`) and
      `.github/workflows/release.yml` (`tag-guard` -> sharded Tier-2 legs
      with caching disabled -> `ci` preserving `needs.ci.outputs.shape`).
  - **Per-leg timeout arithmetic** (20-core `i7-1280P` lower bounds from
    `~/.tmp-ci/tier3-logs/release-run4a-go-green-journey-install-aborted.log`,
    `frb-quiet-1448.log`, `frb-held-1-1712.log`, and PR #1 live 2-vCPU
    runner runs; conservative factor **2.0×** on 20-core with-cover
    readings, **2.5×** on 20-core no-cover multi-package readings combining
    ~1.35× atomic-coverage overhead × ~1.85× 2-vCPU scaling; single-threaded
    `0`–`3 t.Parallel()` packages like `internal/db`, `auth`, `ops`,
    `triage`, `metrics`, `notify`, `live`, `config` are single-vCPU bound):
    - `ci-checks` (1 runner): ~4.2 min lower bound (`lint` 1.0m on 2 vCPUs
      + builds 1.0m + docs 2.0m + scripts 0.2m) -> expected ~5–8 min;
      **step timeout 25m**.
    - `go-sweep` (6 LPT shards, `RACE_P=1 RACE_SLOTS=1`): shard lower
      bounds on 20 cores no-cover = `10.45m` (`triage`, `8.93m` in `run3`),
      `12.34m`, `15.53m`, `11.69m`, `17.14m` (max), `12.73m`. Shard 1/6
      (`internal/triage`, 3 `t.Parallel()`, single-core bound) scales at
      ~**1.5–1.9×** (`1.2–1.5×` single-core × `1.25×` cover -> `~13.4–19.6m`
      against the `20m` Go sweep ceiling, rather than the generic 2.5×
      multi-package upper bound which would read `26.14m > 20m`); shards
      2–6 reach `42.9m` at the 2.5× upper bound (expected ~21–34m); Go
      per-pkg `-timeout 20m`, **step timeout 60m**.
    - `go-heavy` (5 runners, 1 per `scripts/test-heavy.txt` row,
      `RACE_P=1 RACE_SLOTS=1`): 20-core with-cover readings `ingest` 2.12m,
      `query` 5.71m, `auth` 6.43m, `ops` 8.64m, `db` 12.04m held / 18.55m
      busy (`0 t.Parallel()`, single-vCPU bound -> `14.4–18.1m` expected at
      `1.2–1.5×` on `12.04m`); Go ceiling `25m` (manifest law), **step
      timeout 45m**.
    - `go-server` (4 shards, `RACE_P=1 RACE_SLOTS=1`,
      `SERVER_SHARD_PARALLEL=2`, `TESTORAMA_WEB_WORKERS=2`,
      `NODE_OPTIONS=--max-old-space-size=4096`): each shard first runs
      `just web build` (`gen-web-buildinfo`, `pnpm install --frozen-lockfile`,
      `pnpm run build`, `gen-embed` -> `web/distembed_gen.go`; measured
      **2m 35.94s** / 2.77 GiB peak RSS locally, adding **~2.5–3.5m** wall
      on a 2-vCPU runner under `timeout-minutes: 10`, also warming the Go
      build cache) before `just _test-tier2-server "$SHARD" 4` so the three
      `requireWebBundle` zero-telemetry/CSP ITs (`TestZeroTelemetry` shard
      2/4, `TestZeroTelemetryShellCSP` shard 3/4,
      `TestAnalyticsInjectionAndCSP` shard 4/4) pass under `CI=true`. Quiet
      4-shard baseline (`e28ab445`) is `4.4–6.3m` per shard (sum `20.47m`),
      while `run2`/`run1` summed `28.4–36.7m` (~6.6–8.5m/shard Tier-2 carved
      — **753** tests on HEAD, `[189, 188, 188, 188]`, 57 carved — and
      ~7.1–9.2m Tier-3 full — **810** tests on HEAD, `[203, 203, 202, 202]`,
      with an observed `run1`/`run2` Shard 4/4 wall-clock outlier of
      `13.66m`/`16.36m`); live PR #1 run `48985337407` test wall was
      `2.5m` (1/4), `3.1m` (2/4), `12.6m` (3/4), `2.5m` (4/4), so adding
      `~2.5–3.5m` for `just web build` yields ~5–16m live (2.2× upper ~17–24m
      PR / ~19–26m main); **bundle step 10m**, **PR `SERVER_SHARD_TIMEOUT=35m`
      / step 45m**; **main `SERVER_SHARD_TIMEOUT=45m` / step 60m**.
      Same `just web build` step (with `package-manager-cache: false` for
      zizmor) added to `release.yml`'s `go-server` job.
    - `web` (1 runner, wired into `ci.needs`): **13.5m measured live** on
      PR #1 2-vCPU runner -> **step timeout 30m**.
    - `release-e2e` (`push` to `main` only): journeys ~45m + web 13.5m +
      e2e/dogfood/docs ~8.5m = ~67m expected -> **step timeout 120m**.
    - `ci` aggregator (1 runner): ~1–2m merge & upload -> **step timeout
      15m**.
    - **Expected PR wall**: **~18–31 minutes** (bounded by slowest parallel
      Go leg; `web` at 13.5m adds 0 min to wall).
    - **Watch list for the PR's own run (recorded, not widened blindly)**:
      (a) `go-sweep` shard 1/6 (`internal/triage`) is tight against its
      `20m` Go sweep ceiling (`1.02–1.49×` margin); (b) `go-heavy`
      `internal/db` sits at `1.38–1.73×` against its `25m` Go manifest
      ceiling — both measured live on PR #1 run `48980913578` well under
      ceiling (`go-sweep` 1/6: **12m 30s** PASS; `go-heavy` `internal/db`:
      **6m 44s**; `auth` 7m 17s, `ops` 7m 14s, `query` 6m 24s, `ingest`
      4m 37s; `go-server` 1/4: 4m 58s / `112.1s` test time, 2/4–4/4:
      6m–13m; `web`: 12m 24s; `ci-checks`: 5m 45s).
    - **First PR matrix run (`48980913578`) gate-config fixes folded in
      Round 3**:
      - `actions/upload-artifact` v7 defaults to `include-hidden-files:
        false`, which skips glob wildcards (`heavy-*.cover`,
        `server-shard-*.cover`) inside dot-directory `/home/runner/.tmp-ci/`
        even while non-globbed paths (`cover-sweep-1.out`) succeed; set
        `include-hidden-files: true` on all four coverage upload steps in
        `ci.yaml`.
      - `go-heavy` (`internal/db`) failed `TestSqlcGeneratedIsCurrent`
        because `sqlc v1.30.0` was only installed in `ci-checks`; added
        sha256-pinned `Install sqlc` (`if: matrix.pkg == 'internal/db'`)
        to `go-heavy` in `ci.yaml` and `release.yml`.
      - `justfile` `test-server` prints matching `--- FAIL:` / `FAIL\t`
        lines before `tail -25` on shard failure so CI logs name failing
        server tests directly.
    - **Test defects exposed on GitHub Actions (returned to queue; NOT
      silenced or skipped in CI)**:
      - `cmd/testorama/e2e_test.go:1211` `TestE2EUploadExecutorMerge`
        (sweep 4/6): leaks runner `GITHUB_ACTIONS` / `GITHUB_JOB` /
        `GITHUB_RUN_*` env into `testorama upload` (reproduced locally:
        PASS clean `4.65s`, FAIL `rc=1` with `GITHUB_ACTIONS=true`).
      - `internal/commands` 7 tests in `upload_git_test.go`,
        `upload_props_test.go`, `upload_stream_test.go` (sweep 5/6): same
        leaked `GITHUB_ACTIONS` / `GITHUB_HEAD_REF` / `GITHUB_SHA` runner
        env (reproduced locally: PASS clean `1.23s`, FAIL `rc=1` with
        `GITHUB_ACTIONS=true`).
      - `internal/ops/jobs_test.go:384` `TestPruneAudit` (heavy `ops`):
        deterministic UTC PK collision (`UNIQUE constraint failed:
        audit_log.id`) on `now.Add(-200*24*time.Hour)` + `Format("150405.000")`
        when timezone has no DST.
      - `internal/server` shards 2/4, 3/4, 4/4 on run `48985337407`
        (`b9afbcb4`, with the new `test-server` diagnostic line): failed
        exclusively on the three `requireWebBundle` tests
        (`TestZeroTelemetry` in 2/4, `TestZeroTelemetryShellCSP` in 3/4,
        `TestAnalyticsInjectionAndCSP` in 4/4; zero other server failures
        across all 753 tests) — fixed in Item D above by running
        `just web build` before `_test-tier2-server` on every server leg.
    - **Item E — Minutes economy (E1 concurrency + E2 ledger fast path +
      E3 arithmetic, folded with Item D in Round 4)**:
      - **Incident**: on 2026-12-12, GitHub refused to start all 16 jobs of
        run `48988271744` (`6c855cd0`) with `The job was not started because
        recent account payments have failed or your spending limit needs to
        be increased`.
      - **Measured burn (E3 — complete `gh run list -L 250` across all 187
        runs on 2026-12-12, 37 unique pushed head SHAs, 367 executed jobs,
        96 refused)**:
        - `ci`: 37 runs -> **1,849 billed min** (`1,733.2` actual job-min —
          84.0% of total burn, because `ci.yaml` lacked a `concurrency:`
          group while `security.yml` and `dogfood.yml` already cancelled
          superseded runs)
        - `security`: 37 runs -> **310 billed min** (`219.5` actual)
        - `dogfood`: 37 runs -> **42 billed min** (`28.1` actual)
        - `build` / `docker`: 38 runs each -> **0 billed min** (skipped)
        - **Total burned today**: **2,201 billed job-minutes** (`1,980.8`
          actual). **Included quota assumption**: org billing plan is not
          readable by the bot; assuming GitHub Free private repo (**2,000
          included Linux minutes/month**; GitHub Team carries 3,000/month),
          2,201 billed minutes exhausted a 2,000-minute monthly pool in one
          afternoon. Of 34 inspected `ci` pushes in local history, **21
          (62%)** were 1-file `openspec/FOLLOWUPS.md` or `README.md` commits
          (four consecutive ledger pushes alone burned 666 billed minutes!).
      - **Ruling E1 (concurrency)**: add top-level `concurrency:` on both
        `.github/workflows/ci.yaml` (`group: ${{ github.workflow }}-${{
        github.event_name }}-${{ github.head_ref || github.ref }}`,
        `cancel-in-progress: ${{ github.event_name != 'push' }}` — cancels
        superseded PR runs within seconds, never cancels pushes to `main`)
        and `.github/workflows/release.yml` (`group: ${{ github.workflow
        }}-${{ github.event_name }}-${{ github.ref }}`,
        `cancel-in-progress: false` — never cancels a release tag).
      - **Ruling E2 (fail-closed ledger/briefs/docs fast path — inductive
        proof of `before`)**: `scripts/ci-fast-path.sh` runs in `plan`
        (`fetch-depth: 0`, `persist-credentials: false`, job-scoped
        `actions: read`, ~9–10s on fast path / ~30s full — the single
        Actions API GET adds **<1 s**, and only executes on fast-path
        diffs) on `git diff --name-only before after`:
        1. Fails closed to `run=true` on non-PR events, non-`synchronize`
           PR actions, missing/unreachable SHAs (e.g. force-push), empty
           diff, or any path outside `{openspec/FOLLOWUPS.md, _work/*,
           docs/*, <root>/*.md}`.
        2. Proves the superseded `before` head via
           `GET /repos/{owner}/{repo}/actions/workflows/ci.yaml/runs?head_sha=<before>&per_page=20`
           with `GH_TOKEN` (`actions: read`): answers `run=false` ONLY when
           the latest matching `ci.yaml` run for `<before>` has
           `status == completed` AND `conclusion == success` (inductive
           chain: a prior fast-path `success` proved its own predecessor
           back to the last green code run). Any other state (`cancelled`,
           `failure`, `timed_out`, `startup_failure`, `in_progress`,
           absent, no token, HTTP != 200, or parse error) fails closed to
           `run=true`, closing the cancelled-in-flight-code gate hole
           completely.
        3. When `run=false`, `go-sweep`, `go-heavy`, `go-server`, `web`,
           and `web-security` skip while **`ci-checks` STILL RUNS**
           (protecting `just _docs-build` against broken docs/root-md
           changes), and the required `ci` aggregator accepts skipped
           Go/web legs only when `EVENT_NAME=pull_request` and
           `RUN_TESTS=false` (failing closed if `plan` or `ci-checks`
           fails).
      - **Per-push cost after E1 + E2 + D (E3)**:
        - **Code push (`run=true`)**: `ci.yaml` **~185–190 billed min**
          (`plan` 1m + `ci-checks` 7m + 6 `go-sweep` 75m + 5 `go-heavy`
          36m + 4 `go-server` ~51m incl. +12m for Item D's `just web build`
          + `web` 13m + `web-security` 2m + `ci` 1m) + `security` ~10m +
          `dogfood` ~1m = **~195–200 billed min** total; superseded pushes
          cancel within seconds.
        - **Ledger / brief / docs-only PR push after a GREEN run
          (`run=false`)**: `plan` (~9s -> 1m) + `ci-checks` (~6–7m, incl.
          strict docs build) + `ci` (~10s -> 1m) = **~8–9 billed min** in
          `ci.yaml` (~95% reduction).
        - **Ledger push that cancelled an in-flight code run (or follows a
          failed/absent run, `run=true`)**: **~185–190 billed min** in
          `ci.yaml` (~195–200 total) — the honest price of order.
      - **Owner budget note (informational — no workflow change; 10 full
        code pushes at ~195–200 billed min exhaust a 2,000-minute/month
        pool)**:
        - **Self-hosted runner on the owner's 20-core box**: `0` billed
          GitHub minutes/month and runs the local 20-core `RACE_P=5` shape
          (~15–20m wall on one host); carries fork-PR untrusted-code
          execution risk (acceptable while the repo stays private with
          trusted maintainers/bots only; must be revisited before public
          visibility).
        - **Paid GitHub plan / raised spending limit**: GitHub Team
          includes `3,000` Linux minutes/month (~15 full code pushes before
          overage), and overage 2-vCPU Linux minutes bill at `$0.008/min`
          (`~$1.60` per 200-min code push, `~$16` per 10 pushes) with zero
          runner maintenance.
        - **Fewer PR legs**: deferring the 5 heavy packages or uncarved
          sweeps from PRs to merge-to-main / nightly cuts a code PR to
          ~40–60 billed minutes (~35–50 pushes inside 2,000 min/month),
          trading earlier PR race/coverage signal for budget (requires an
          explicit spec ruling).
- **Proof**: `TESTORAMA_WEB_WORKERS=2 NODE_OPTIONS="--max-old-space-size=4096" just web test`
  green (peak RSS 3,311,220 kB ~3.16 GiB; `token-lint` OK, `vocab` OK,
  `quarantine` OK, `vue-tsc -b` OK, 322/322 vitest files / 5312 passed,
  `eslint` 0 errors); `pnpm run build` green (`built in 28.54s`, peak RSS
  3,297,296 kB).

### 3. CODEQL (`.github/workflows/security.yml`): add `actions: read` and probe code scanning

- **Measure**: jobs `150599295108` (`go`) and `150599295257`
  (`javascript-typescript`) completed extraction and SARIF export, then died
  in `Perform CodeQL Analysis` with:
  `Resource not accessible by integration - https://docs.github.com/rest/actions/workflow-runs#get-a-workflow-run`
  because top-level permissions are `contents: read` and the `codeql` job
  only added `security-events: write`. After adding `actions: read`, jobs
  `150630390067` (`go`) and `150630390042` (`javascript-typescript`) failed
  at SARIF upload with:
  `Advanced Security must be enabled for this repository to use code scanning.`;
  probing `GET /repos/burgdev/testorama/code-scanning/alerts?per_page=1`
  directly returned HTTP **403 Forbidden** with that exact message
  (`X-Accepted-Github-Permissions: security_events=read`).
- **Fix**: add `actions: read` to the `codeql` job's `permissions` block in
  `.github/workflows/security.yml` and add a `Probe code-scanning availability`
  pre-step (env-passed `GH_TOKEN` and `REPO`, zero template injection)
  gating `setup-go`, `Initialize CodeQL`, and `Perform CodeQL Analysis`:
  skips gracefully with a named `::notice::` when GitHub answers HTTP `403`
  or `404` (except HTTP `404` `"no analysis found"`, which means code
  scanning IS enabled with zero prior analyses uploaded), and proceeds
  fail-closed on `200` and unexpected errors. Codify in
  `specs/security/spec.md` (`CI security workflow and cadence`).
- **Proof**: `just _sec-actions` (zizmor `--pedantic --min-severity medium`)
  reports `No findings to report.`; shell probe verified across HTTP 200,
  403, 404 (disabled), 404 (`"no analysis found"`), 500, and transport error.

### 4. ZIZMOR's HIGH (`cache-poisoning`, `.github/workflows/release.yml:293`)

- **Measure**: job `150599295269` (`_sec-actions`) and local `zizmor v1.32.0`
  exited 14 with 1 high finding: `error[cache-poisoning]` at
  `.github/workflows/release.yml:293:9` on `actions/setup-node` v5 (`omitting
  package-manager-cache enables caching` and `cache: pnpm`). The three
  `actions/setup-go` steps in `release.yml` already set `cache: false` for
  the same reason.
- **Fix**: in `.github/workflows/release.yml`'s `docs` job, drop `cache: pnpm`
  and `cache-dependency-path: docs-site/pnpm-lock.yaml`, and set
  `package-manager-cache: false` with the matching zizmor rationale comment
  (release runs are rare; no shared cache in a publishing workflow).
- **Proof**: `just _sec-actions` -> `No findings to report. Good job! (52 ignored)`,
  exit 0.

### 5. THE TENANCY MARKERS (`internal/db/queries/{keys,settings}.sql` + `just sqlc`)

- **Measure**: job `150599295269` (`_sec-orgscope`) failed with **12**
  offenders — 5 in `internal/db/queries/keys.sql` (`GetAPIKey`, `ListAPIKeys`,
  `LookupAPIKeyByHash`, `RevokeAPIKey`, `TouchAPIKeyLastUsed`) and 7 in
  `internal/db/queries/settings.sql` (`GetSetting`, `ListSettings`,
  `UpsertSetting`, `DeleteSetting`, `ListConfigOverrides`, `ListAudit`,
  `PruneAuditBefore`). All 12 already carried reasoned global markers before
  commit `34375085` (`fix-sqlc-generate` R-S2), which replaced UTF-8 em
  dashes (`—`) with commas (`,`) to avoid sqlc v1.30.0's SQLite multibyte
  comment offset bug; `scripts/check-org-scope.sh` matches `[—-]+` (em dash
  or ASCII hyphen), not `,`.
- **Fix**: change `-- tenancy: global, ` to `-- tenancy: global -- ` (ASCII
  double hyphen, matching `plugin_rules.sql` and `js_detectors.sql`, safe
  for sqlc v1.30.0 and accepted by `scripts/check-org-scope.sh`) on all 12
  statements while keeping every original reason verbatim; regenerate
  `keys.sql.go` and `settings.sql.go` with pinned `sqlc v1.30.0` via
  `just sqlc`. Tenancy spec letter untouched.
- **Proof**: `just _sqlc-check` exit 0; `just _sec-orgscope` PASS (110 tenant
  tables derived, all 12 marked global queries listed with reasons);
  comment-only SHA-256 oracle (`sed '/^[[:space:]]*--/d'`) identical before
  and after for both `.sql` files; `go test ./internal/db/...` green.

### 6. THE DEPENDENCIES (Web + Go + `osv-scanner.toml`)

- **Web measure**: `_sec-deps` (`osv-scanner` on `web/pnpm-lock.yaml`) and
  `_sec-web` (`pnpm audit --audit-level=high`) failed on **11 vulnerabilities**
  (1 critical, 4 high, 6 moderate) across 5 transitive packages:
  - `cross-spawn@7.0.6` (`eslint`): `GHSA-ghv9-86vm-4v8m` CRITICAL (`>=7.1.0`),
    `GHSA-m6qr-m48x-3xhh` HIGH (`>=7.1.0`), `GHSA-w3gc-668g-rf8f` HIGH (`>=7.1.1`)
  - `dompurify@3.4.17` (`@allurereport/web-commons`, `mermaid`):
    `GHSA-hrxw-jjj6-2g2j` HIGH (`>=3.5.0`), `GHSA-qm7q-q8h9-jg8q` MODERATE (`>=3.4.18`)
  - `ws@8.22.1` (`jsdom`): `GHSA-37g9-w4hg-h9qr` HIGH (`>=8.23.0`)
  - `glob@13.0.6` (`@vue/test-utils > js-beautify`): `GHSA-3g3m-2fjr-6pw4`,
    `GHSA-c6wh-w8c3-cv3g`, `GHSA-qxr8-q827-836c` MODERATE (`>=14.0.6`)
  - `minimatch@10.2.6` (`eslint`, `@vue/test-utils > js-beautify > editorconfig`):
    `GHSA-g3hv-75wg-m249`, `GHSA-c859-jr93-m5j4` MODERATE (`>=11.0.8`)
- **Web fix**: extend `pnpm.overrides` in `web/package.json` with the minimal
  patched ranges (`cross-spawn: ^7.1.1`, `dompurify: ^3.5.0`, `glob: ^14.0.6`,
  `minimatch: ^11.0.8`, `ws: ^8.23.0`) and refresh `web/pnpm-lock.yaml` in the
  clone's private install (`+7 -6` packages; frozen install verified).
- **Go measure**: reading `justfile` `_sec-go` proved report-only findings
  NEVER fail the gate — only **REACHABLE** call stacks terminating in
  `github.com/burgdev/testorama` block. In CI, `actions/setup-go` with
  `go-version: '1.27'` and default `check-latest: false` picked cached
  `go1.27.4`, exposing **6 reachable stdlib CVEs** (`GO-2026-7037`, `7038`,
  `7039`, `7049`, `7051`, `7052`), all fixed in `go1.27.5`. Locally on
  `go1.27.5`, 5 vanished and **1 unbaselined reachable CVE** remained:
  `GO-2026-7051` via `golang.org/x/net v0.61.0` (`idna.ToASCII` ->
  `http2` -> `net/http.RoundTrip` -> `internal/commands.RoundTrip`), fixed in
  `v0.64.0`; plus baselined reachable `GO-2026-6865` in
  `github.com/klauspost/compress v1.20.1`, fixed in `v1.20.2`.
  `GO-2026-6911` (`github.com/mark3labs/mcp-go v1.5.0`) is unreachable
  (report-only).
- **Go fix**: bump `go.mod` `go 1.27.3` -> `go 1.27.5`, update
  `go-version: '1.27'` -> `'1.27.5'` across `.github/workflows/{ci.yaml,security.yml,release.yml,dogfood.yml,build.yml}`,
  upgrade `golang.org/x/net` to `v0.64.0` (which also pulls `x/crypto v0.60.0`,
  `x/sync v0.25.0`, `x/sys v0.50.0`, `x/text v0.44.0`) and
  `github.com/klauspost/compress` to `v1.20.2`, and retire all 3 now-resolved
  `[[IgnoredVulns]]` entries in `osv-scanner.toml` (`GO-2026-6865`,
  `GHSA-cg2g-xh64-v4q7`, `GHSA-mrv2-3pqr-j5jr`).
- **Proof**: `pnpm audit` (`No known vulnerabilities found`), `just _sec-web`
  PASS, `just _sec-deps` PASS (0 issues, 0 unused ignores), `just _sec-go`
  PASS (0 reachable, 0 baselined; only unreachable report-only `GO-2026-6911`),
  `just _sec-licenses` PASS, Go builds (`cmd/testorama`, `cmd/testo-client`),
  `go test ./internal/db/... ./internal/commands/...`, `pnpm run build`, and
  full `just web test` (322/322 vitest files, eslint 0 errors) all green.

### 7. SEMGREP's BLOCKING (`TorMarkdown.vue:295`, `.semgrep/web.yml`, `markdownXss.spec.ts` + D11 delta)

- **Measure**: job `150599295269` (`_sec-semgrep`) failed with 1 blocking
  finding: `web/src/components/markdown/TorMarkdown.vue:295`
  `v-html="render.html"` under `semgrep.web-no-v-html`.
- **Ruling (amended in fix round per FF-1, FF-2, FF-3)**: **extend the
  semgrep rule's exception to the root-anchored single file
  `/web/src/components/markdown/TorMarkdown.vue`, pin inline-HTML `style`
  attribute rejection in `web/tests/markdownXss.spec.ts`, and codify the D11
  ruling in `specs/security/spec.md`** (do NOT move `TorMarkdown` into a
  sandboxed iframe). Why:
  1. True caller set (`grep TorMarkdown web/src/`): `CaseCommentsPanel.vue`
     (case comments), `CaseDescriptionCard.vue` (case descriptions synced
     from the case's newest **ingested** test result until manually pinned),
     `TorMarkdownEditor.vue` (live preview), and future defect-note surfaces;
     report-surface result descriptions (`DescriptionSection.vue`,
     `AttachmentChip.vue`) remain outside `TorMarkdown` on Allure's
     `MarkdownPreview`.
  2. `TorMarkdown` requires SPA router navigation (`@click` -> `router.push`),
     batch ULID ref resolution (`RUN-`/`DFC-`/`SUG-`/`CASE-`), and
     authenticated `apiBlob` image fetches, which a `sandbox=""` iframe
     cannot perform.
  3. The D11 exception therefore rests **strictly on
     `web/src/lib/markdown/renderer.ts` (`renderMarkdown()`) being safe by
     construction — never on assuming trusted-only input**: every literal
     text run and attribute value passes through `esc()`, every URL passes
     through `safeSchemeHref()`, inline HTML passes through `scanHtmlTag()`'s
     strict tag+attribute allowlist (`HTML_TAGS`, `HTML_ATTRS`; no `style`
     attribute), block nesting caps at `MAX_NESTING = 32`, and no raw user
     byte is ever copied unescaped; pinned by `web/tests/markdownXss.spec.ts`
     (including `style` attribute disallowance outside hardcoded `TH`/`TD`
     table alignment) and the justified inline `eslint-disable vue/no-v-html`.
- **Fix**:
  - `.semgrep/web.yml` (`web-no-v-html`): root-anchor `exclude` to
    `["/web/src/components/markdown/TorMarkdown.vue"]` (FF-1) and state the
    true caller set and strict safe-by-construction basis (FF-3).
  - `web/tests/markdownXss.spec.ts` (FF-2, zero edits under `web/src/`):
    assert in `expectInert` that no `style` attribute survives outside
    hardcoded GFM table alignment (`TH`/`TD` `text-align: left|center|right`)
    and add inline-HTML `style=` smuggling payloads across `a`, `abbr`,
    `span`, `b`, `strong`, and aligned table cells.
  - Codify in `specs/security/spec.md` (`Ingested content is untrusted`).
- **Proof**: `just _sec-semgrep` PASS (`6/6` + `3/3` rule tests, `0 findings`
  across 1450 files, zero exclude deprecation warning); FF-1 mutants
  (sibling `web/src/components/markdown/__ff1_sibling_mutant.vue` AND nested
  `web/src/evil/web/src/components/markdown/TorMarkdown.vue` with `v-html`)
  both fail `semgrep.web-no-v-html` (`rc=1`); `vitest run tests/markdownXss.spec.ts
  tests/markdownRenderer.spec.ts` passes on baseline and all three FF-2
  mutants (`M-MD1` unescaped run, `M-MD2` `style` added to `HTML_ATTRS`,
  `M-MD3` `javascript:` allowed in `safeSchemeHref`) fail RED (`rc=1`).

### 8. GITLEAKS' 8 (`.gitleaks.toml`)

- **Measure**: job `150599295269` (`_sec-secrets`) reported 8 leaks; local
  `gitleaks detect --no-git` AND full 3168-commit git-history scan both
  returned the exact same **8 findings** — **0 real secrets** (no rotation
  owed):
  1. `examples/compose/zitadel-postgres/README.md:73` (`curl-auth-header`,
     `change-me-before-anything-real`) — demo docs curl placeholder.
  2. `examples/compose/zitadel-postgres/sso-setup.sh:261` (`curl-auth-header`,
     `change-me-before-anything-real`) — demo helper echoing same placeholder.
  3. `internal/server/it_tracker_token_host_internal_test.go:197`
     (`generic-api-key`, `tok_leaky_secret_0123456789`) — IT fixture token
     against loopback `httptest.Server`.
  4. `internal/server/it_tracker_repoint_internal_test.go:127`
     (`generic-api-key`, `tok_mole_secret_0123456789`) — IT fixture token
     for refusal-leak test.
  5. `internal/tracker/client_guard_test.go:177` (`generic-api-key`,
     `tok_downgrade_secret_01`) — unit test fixture token for HTTP downgrade
     refusal (already `//nolint:gosec // G101`).
  6. `internal/triage/plugindetector_candidates_test.go:444`
     (`generic-api-key`, `p-0123456789abcdef`) — synthetic 64-bit hex
     `ConfigKey` in key-collision unit test (not a credential).
  7. `internal/triage/plugindetector_test.go:713` (`generic-api-key`,
     `p-0123456789abcdef`) — synthetic 64-bit hex `ConfigKey` in snapshot
     unit test (not a credential).
  8. `web/src/stores/prefs.ts:65` (`generic-api-key`,
     `testorama.prefs.v1.migrated`) — browser `localStorage` key constant
     `MIGRATED_KEY` in product code (not a credential).
- **Fix**: convert `.gitleaks.toml` to `[[allowlists]]`: exact-path entries
  with reasons for the 7 demo/test fixtures alongside existing
  `log_secrets_law_test.go`, plus a dedicated `condition = "AND"` allowlist
  on `web/src/stores/prefs.ts` matching BOTH the exact file path AND exact
  secret literal `^testorama\.prefs\.v1\.migrated$` so product code is never
  path-wide allowlisted.
- **Proof**: `gitleaks detect --source . --no-git` clean; `just _sec-secrets`
  (3168 commits, 72.30 MB) clean (`no leaks found`); sensitivity mutant
  appending an AWS key literal to a scratch copy of `web/src/stores/prefs.ts`
  still fails with `leaks found: 1`.

### 9. THE DEPENDENCY REVIEW JOB (`.github/workflows/security.yml` + delta)

- **Measure**: job `150599294934` failed because `burgdev/testorama` is a
  private repository without Dependency graph + GitHub Advanced Security
  enabled; probing `GET /repos/burgdev/testorama/dependency-graph/compare/{base}...{head}`
  directly returned HTTP **403 Forbidden** (`dependency-graph/sbom` returned
  HTTP **404 Not Found**).
- **Fix**: add a `Probe dependency-graph availability` pre-step in
  `.github/workflows/security.yml` passing `github.token`, `github.repository`,
  and PR base/head SHAs via `env:` (zero template injection); on HTTP `403`
  or `404`, emit a `::notice::` naming the disabled repository setting and
  set `available=false` so `actions/dependency-review-action` skips
  gracefully (report-only until enabled by the owner); any other status sets
  `available=true` so enabled repos gate normally and unexpected errors fail
  closed. Record in `specs/security/spec.md` (`Mechanical dependency gates`).
- **Proof**: zizmor `--pedantic --min-severity medium .github/` reports zero
  findings on the updated `security.yml`.

### 10. ITEM F — MULTI-ARCH DOCKER BUILD STAGES ON `$BUILDPLATFORM` & JOB TIMEOUTS (`Dockerfile`, `Dockerfile.srv`, `docker/Dockerfile.ui`, `.github/workflows/{docker,release}.yml`, `DEVELOPMENT.md`)

- **Measure (PR #1 live run `49132265400`, job `151138131730`, `ubuntu-latest`, started `2026-12-13T16:10:38Z` + local `gates-r6` container builder at tip `00d42740`)**:
  - None of the three Dockerfiles pinned `--platform=$BUILDPLATFORM` on its build
    stages (`FROM node:24-alpine AS webdist` and `FROM golang:1.27-alpine AS build`
    in `Dockerfile`; `FROM golang:1.27-alpine AS build` in `Dockerfile.srv`;
    `FROM node:24-alpine AS build` plus final-stage `RUN chmod` / `RUN nginx -t`
    in `docker/Dockerfile.ui`). Although `.github/workflows/docker.yml` claimed
    "no QEMU needed: the Dockerfile cross-compiles per TARGETARCH", BuildKit's
    container image (`moby/buildkit:buildx-stable-1`) bundles
    `/usr/bin/buildkit-qemu-aarch64` and silently emulated every unpinned
    `linux/arm64` stage.
  - **Live PR #1 run `49132265400` (queried at `2026-12-13T17:24:54Z`, elapsed
    `74.27m` and still running)**:
    - Step 6 (`Dockerfile`, server multi-arch): **`42.00m`** (`2,520.0s`,
      `16:10:51Z -> 16:52:51Z`, `success`).
    - Step 8 (`docker/Dockerfile.ui`, UI multi-arch): **`23.42m`** (`1,405.0s`,
      `16:52:52Z -> 17:16:17Z`, `success`).
    - Step 10 (`Dockerfile.srv`, serverless multi-arch): `in_progress`,
      **`8.59m`** elapsed so far (`17:16:19Z -> ...`; full emulated total
      recorded when the job concludes).
  - **Local BEFORE on `gates-r6` container builder at tip `00d42740`** (host
    `/proc/sys/fs/binfmt_misc/` has no arm64 binfmt — `docker run --platform
    linux/arm64 alpine:3 uname -m` fails `exec format error` — while
    `buildkit-qemu-aarch64` inside the container builder emulated the arm64
    stages):
    - `Dockerfile`: `linux/amd64` finished in `~265s`, while `linux/arm64`
      took `3.1s` vs `0.3s` (`corepack`), `145.8s` vs `24.6s` (`pnpm install`),
      `51.9s` vs `20.0s` (`go mod download`), and stalled inside emulated
      `vue-tsc -b` past the **`600s` timeout** before even starting arm64
      `go build`.
    - `Dockerfile.srv` (`--no-cache`, `240s` cap): `linux/amd64` finished in
      `~105s`, while emulated `linux/arm64` `go build` timed out at **`240.34s`
      (`rc=124`)**.
    - `docker/Dockerfile.ui` (`--no-cache`, `240s` cap): `linux/amd64`
      finished in `~195s`, while emulated `linux/arm64` took `156.0s` vs
      `16.6s` (`pnpm install`) and stalled in `pnpm run build` at **`240.17s`
      (`rc=124`)**.
  - Neither `.github/workflows/docker.yml` (`pr`, `edge`) nor
    `.github/workflows/release.yml` (`docker`) set `timeout-minutes` (falling
    back to GitHub Actions' 360-minute default).
- **Fix**:
  - Pin every build stage to `--platform=$BUILDPLATFORM`:
    - `Dockerfile`: `FROM --platform=$BUILDPLATFORM node:24-alpine AS webdist`
      and `FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build` (moving
      `ARG VERSION` / `ARG TARGETARCH` below shared `go mod download` and
      `COPY` layers so they run once across both platforms; `GOARCH=${TARGETARCH:-amd64}`
      cross-compiles natively).
    - `Dockerfile.srv`: `FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build`
      (same shared `go mod download` / `COPY` placement).
    - `docker/Dockerfile.ui`: `FROM --platform=$BUILDPLATFORM node:24-alpine AS build`,
      move the `nginx -t` ship-check of both nginx configs into
      `FROM --platform=$BUILDPLATFORM nginx:1.28-alpine AS nginx-check` (copied
      into the final stage so BuildKit always executes it without target
      emulation), and replace `RUN chmod 0755` with `COPY --chmod=0755` so the
      final `FROM nginx:1.28-alpine` stage has zero `RUN` steps.
  - Make the `setup-buildx-action` comments in `.github/workflows/docker.yml`
    and `.github/workflows/release.yml` true, document native multi-arch builds
    and bounds in `DEVELOPMENT.md`, and codify under `Container image` in
    `specs/ci-release/spec.md`.
  - **Timeout arithmetic (measured native multi-arch cold `--no-cache` times on
    `gates-r6` × conservative runner scaling × named safety margin; never a
    silent cut — a timeout that fires is a red)**:
    - Measured cold local multi-arch (`linux/amd64,linux/arm64`, 0 arm64 `RUN`
      steps): `Dockerfile` **`274.36s` (`4.57m`)** + `docker/Dockerfile.ui`
      **`122.29s` (`2.04m`)** + `Dockerfile.srv` **`117.17s` (`1.95m`)** =
      **`513.82s` (`8.56m`)** cold sum.
    - Expected GitHub Actions `ubuntu-latest` native wall: **`~13m`** on
      4-vCPU public runners (`~1.5×` cold sum), **`~17.1m`** worst-case on
      2-vCPU private runners (`2.0×` cold sum); add **`~2–3m`** for GHCR
      multi-arch layer/manifest push on `edge` and `release.yml` (`~15m`
      4-vCPU / `~20m` 2-vCPU).
    - `.github/workflows/docker.yml` `pr` (build-only): **`timeout-minutes: 45`**
      (`17.1m × 2.6×` margin over 2-vCPU worst case; `~3.5×` over 4-vCPU
      expected; still well below the >`74m` emulated run).
    - `.github/workflows/docker.yml` `edge` and `.github/workflows/release.yml`
      `docker` (build + GHCR push): **`timeout-minutes: 50`** (`20m × 2.5×`
      margin over 2-vCPU worst case; `~3.3×` over 4-vCPU expected).
- **Proof**:
  - All three multi-arch (`linux/amd64,linux/arm64`) cold `--no-cache` builds
    succeeded to OCI archives with **0** `linux/arm64` `RUN` steps (`server`
    `274.36s` / `48.0 MB` tar; `srv` `117.17s` / `36.6 MB` tar; `ui` `122.29s`
    / `56.0 MB` tar).
  - OCI manifest & binary proofs: `server` arm64 manifest `sha256:8cf85a06...`
    (`arm64/linux`, `/usr/local/bin/testorama` `65,011,872 B`, `testo` symlink,
    `file`: `ELF 64-bit LSB executable, ARM aarch64 ... statically linked`,
    `go version -m`: `go1.27.5`, `CGO_ENABLED=0`, `GOARCH=arm64`, `GOOS=linux`);
    `srv` arm64 manifest `sha256:f29462a2...` (`arm64/linux`,
    `/usr/local/bin/testo-server` `48,431,264 B`, `file`: `ELF 64-bit LSB
    executable, ARM aarch64 ... statically linked`, `go version -m`:
    `-tags=srv,nostyle`, `CGO_ENABLED=0`, `GOARCH=arm64`, `GOOS=linux`);
    `ui` arm64 manifest `sha256:36c079e3...` (`arm64/linux`, official
    `nginx:1.28-alpine` `linux/arm64/v8` base `sha256:1be286f7...`,
    `/usr/sbin/nginx` `ELF 64-bit LSB pie executable, ARM aarch64`,
    `10-testorama-ui.sh` mode `0755`, `web/dist` `219` static files with `0`
    native binaries).
  - Loaded `amd64` smoke tests on port `8994`: `server` `--version` & `testo
    --version` (`gates-r6-after`), README `serve` `/healthz` `200`, `/readyz`
    `200`, `/` embedded SPA `200` (`1052 B`); `srv` `--version`
    (`gates-r6-after`), no-arg `serve` `/healthz` `200`; `ui` `/` `200`
    (`1052 B`) and `/env.js` `200` (`apiUrl: 'https://api.example.test'`);
    `nginx-check` mutant (invalid nginx directive in `nginx-default.conf`)
    failed RED (`rc=1`).

## Capabilities

- `security` (delta, `specs/security/spec.md`): three MODIFIED requirements,
  pure additions, **0 lost words** (`Ingested content is untrusted`: 1001 ->
  1236 words, 0 lost; `CI security workflow and cadence`: 206 -> 390 words,
  0 lost; `Mechanical dependency gates`: 105 -> 232 words, 0 lost).
- `ci-release` (delta, `specs/ci-release/spec.md`): two MODIFIED requirements,
  pure additions, **0 lost words** (`Three-tier verify ladder`: 528 -> 1306
  words, 0 lost; `Container image`: 51 -> 370 words, 0 lost).
