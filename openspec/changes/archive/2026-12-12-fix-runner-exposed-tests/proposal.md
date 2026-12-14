# Proposal: fix-runner-exposed-tests

<change type="fix-test-mechanics" scope="ci-isolation, timezone, tests, testutil">Isolate runner-exposed Go tests from ambient CI variables and host timezones in one batch</change>

## Why

The alpha release PR (`burgdev/testorama#1`, `design-testorama-allure-architecture`
into `main`) sharded Tier 2 across standard two-vCPU GitHub Actions
runners (`openspec fix-ci-gates-alpha`, landed at `dfff6cfd`). Running
the full Go race matrix on `ubuntu-latest` (UTC clock, GitHub Actions
`GITHUB_*` and `CI=true` variables exported) exposed tests that pass on
a CET/CEST workstation with a clean shell and fail on CI runners. Under
batch law A16 (like items combined into one proposal, one design, one
implementation lane, one code review) and A18 (zero files under
`web/src/`, code review alone; zero non-test production Go files
touched), every item was measured on tip `b9afbcb4` and re-checked
against tip `8413968f` in private clone `~/.tmp-ci/ret-spec` with logs
under `~/.tmp-ci/ret-spec-logs/`.

## Asks, absorbed and returned

| # | the ask (the dispatch's words) | absorbed | returned |
|---|---|---|---|
| 0 | ONE helper scrubbing every CI-detector variable (pinned against the detectors so a new provider cannot drift; self-test; product detector untouched) | stdlib-only `internal/testutil/cienv` owning the canonical 52-var list (`Vars`, `Scrub`, `CleanEnviron`) + bidirectional `go/ast` exact-set guard with non-zero floor per detector symbol; **zero production edits** | nothing |
| 1 | `cmd/testorama` `TestE2EUploadExecutorMerge`: runner `GITHUB_*` leaked via `e2eRun`'s `os.Environ()` | EVERY child spawn of the binary and `scripts/testo.sh` under `cmd/testorama` routes through `e2eBaseEnv` (`cienv.CleanEnviron(os.Environ())`), including all 11+ nil-env direct `exec.Command` sites and all 3 `os.Environ()` loops, keeping only `e2eRunEnv`'s caller-supplied `env` as passed; enforced by a package-wide static guard over `exec.Command` and `os.Environ` | nothing |
| 2 | `internal/commands` 7 upload tests in `upload_git_test.go`, `upload_props_test.go`, `upload_stream_test.go` | all 7 named tests plus sibling upload/watch tests in `internal/commands` scrubbed via `cienv.Scrub` | nothing |
| 3 | `internal/ops` `TestPruneAudit`: `UNIQUE constraint failed: audit_log.id` in UTC; probe whether reachable in production; check timezone convention | proved NOT reachable in production (all 5 writers use `ids.New`; UTC probe 5/5 ok); `TestPruneAudit` fixed with timezone-independent IDs, explicit UTC timestamps, and survivor identity assertion (`id` + `created_at` match fresh row); master pre-cut full-battery `TZ=UTC` sweep recorded (A15/A17) | no product fix and no `audit` capability delta owed |
| 4 | `internal/server` shards 2–4: failing tests not yet named above tail (slot under same laws; return load-class) | numbered Slot 4 held ready for any runner-exposed test defect named by PR #1's run on `dfff6cfd` or the master's pre-cut `TZ=UTC` sweep | `requireWebBundle` failures measured in shards 2/3/4 (`TestZeroTelemetry`, `TestZeroTelemetryShellCSP`, `TestAnalyticsInjectionAndCSP`, `web bundle ABSENT` under `CI=true`) **RETURNED as a gate-config defect to `fix-ci-gates-alpha`** (never weaken `requireWebBundle`); load-class tests return by name (the three Tier-3 load-class server tests already closed in `fix-test-mechanics-batch-3`) |

## What Changes

THE BATCH LIST (shared foundation + items 1–4; test files and testutil alone — **zero production files**):

### 0. THE SHARED ISOLATION HELPER (`internal/testutil/cienv`)

- **Measure**: exhaustive scan of all non-test Go sources (and
  `scripts/testo.sh`) found four CI-environment reader sites totaling
  **52 unique variables** across **12 CI providers** (GitHub Actions,
  GitLab CI, Woodpecker, Jenkins, Buildkite, CircleCI, Bitbucket
  Pipelines, Azure Pipelines, Drone, TeamCity, Cirrus CI, AWS CodeBuild)
  plus generic `CI`:
  - `internal/vcs/vcs.go` `providers` (read by `CaptureFromEnv` /
    `Capture`): 9 providers, 38 variables;
  - `internal/commands/watch.go` `executorFromEnv` (called by
    `creationExecutor`, `executorHeaderJSON`, `finishWith`, `Upload`,
    `Watch`, `Run`): 3 providers, 14 variables (11 beyond `vcs` ∪ `cli`);
  - `internal/cli/progressbar.go` `ciEnvVars` (read by `RunningUnderCI`
    / `ProgressAutoWanted`): 11 variables (3 beyond `vcs` ∪ `commands`);
  - `internal/dogfood/dogfood.go` `buildContext` / `writeContextFiles`:
    7 variables (0 beyond `vcs` ∪ `commands`).
- **Change**: add stdlib-only test helper package
  `internal/testutil/cienv` (`os`, `slices`, `strings`, `testing`)
  owning the canonical 52-variable list and exposing `Vars`, `Scrub`
  (`t.Setenv` + `os.Unsetenv` so `os.LookupEnv` is false and
  `t.Cleanup` restores exact prior state), and `CleanEnviron` (filtering
  `[]string` env slices for child processes). **Zero production edits**:
  no exports added to `internal/vcs` or `internal/cli`, no refactoring of
  `commands.executorFromEnv`, thin-client closure untouched, and
  white-box tests of `vcs` and `cli` remain free to import `cienv`.
  Pinned by a self-test and a **bidirectional `go/ast` exact-set guard**
  over the four existing detector symbols with a non-zero floor per
  symbol (fails on any unregistered read, stale list entry, or
  renamed/emptied detector symbol).

### 1. `cmd/testorama` `TestE2EUploadExecutorMerge` (and complete e2e child-env wall)

- **Measure** (`item1-clean.log`, `item1-gh.log`): PASS clean (`rc=0`),
  FAIL (`rc=1`, `3.47s`) with `GITHUB_ACTIONS=true` and GitHub job vars
  set (`executorFromEnv` overwrites `executor.json`'s `build.*` fields
  through `e2eRun`'s unscrubbed `os.Environ()`). Auditing all
  `cmd/testorama/*_test.go` sites found 14+ additional unscrubbed child
  paths: 11+ direct `exec.Command` calls with `cmd.Env == nil`
  (`testo_e2e_test.go`, `tus_e2e_test.go`, `mcp_e2e_test.go`,
  `autodiscovery_e2e_test.go`, `configfile_e2e_test.go`,
  `sandbox_worker_e2e_test.go`) and 3 `os.Environ()` filter loops
  (`autodiscovery_e2e_test.go` `cleanTestoramaEnv`; `e2e_test.go`
  `TestE2ECIUploadLive` and `serveRun`).
- **Change**: introduce `e2eBaseEnv` (`cienv.CleanEnviron(os.Environ())`),
  `e2eCommand`, and `e2eCommandContext` in `cmd/testorama/e2e_test.go`;
  route EVERY child spawn of the binary and `scripts/testo.sh` (all
  `e2eRun`, `newE2EProc`, direct `exec.Command` / `exec.CommandContext`
  sites, and the 3 `os.Environ()` loops) through `e2eBaseEnv`, keeping
  only `e2eRunEnv`'s caller-supplied `env` as passed. Add a package-wide
  static `go/ast` guard test over every `exec.Command` /
  `exec.CommandContext` / `os.StartProcess` and `os.Environ` use in
  `cmd/testorama/*_test.go` so no new test can reopen the hole
  (`syscall.Exec` is out of reach: it replaces the test process itself,
  spawning no child).

### 2. `internal/commands` seven upload tests (and sibling upload/watch tests)

- **Measure** (`item2-clean.log`, `item2-gh.log`, `item2-gitlab.log`,
  `item2-jenkins.log`): PASS clean (`rc=0`); FAIL (`rc=1`) on the exact
  seven PR #1 tests under GitHub Actions env
  (`TestUploadGitPropsFromEnvRideBatch`,
  `TestUploadGitPropsCaptureWinsOverRepoFile`,
  `TestUploadGitPropsFromDotGit`,
  `TestUploadGitPropsResultsDirRepoFallback`,
  `TestUploadMilestoneRidesWithGitCapture`,
  `TestUploadURLSourceGitCaptureEnvOnly` [both subtests],
  `TestUploadURLStreamingBatches`) — and 4 of them also fail under
  GitLab CI or Jenkins env.
- **Change**: scrub ambient CI variables via `cienv.Scrub(t)` at the
  entry of every upload and watch test in `internal/commands` (and
  inside `setFakeCIEnv` before its `t.Setenv` calls) so scrubbing always
  precedes any test-specific `t.Setenv` overrides.

### 3. `internal/ops` `TestPruneAudit`, Ruling (b) audit-ID proof, and pre-cut `TZ=UTC` gate

- **Measure** (`item3-local.log`, `item3-utc.log`, `audit-probe.log`,
  `tz-utc-pkgs.log`):
  - `TestPruneAudit`: PASS locally in CET/CEST (`rc=0`), FAIL in
    `TZ=UTC` (`rc=1`, `UNIQUE constraint failed: audit_log.id (1555)`).
  - **Product reachability proof**: all five production writers of
    `audit_log` (`auth.AuditWriter.Record`, `ops.Registry.recordRun`,
    `server.bookPluginGeneration`, `triage.Service.auditPluginRuleTx`,
    `query.Service.appendCaseRevisionTx`) mint `audit_log.id` via
    `ids.New` (128-bit `crypto/rand`, 32 hex chars). An outside-the-test
    UTC probe (`audit_probe.go` -> `audit-probe.log`) proved **5/5**
    production inserts 200 days apart at identical UTC ms (`140355.321`)
    plus a same-ms burst succeed with distinct IDs, while
    `TestPruneAudit`'s raw SQL expression collides (`"idŁ-140355.321"`).
  - **Timezone convention**: zero `TZ` pins across `justfile`,
    `.github/workflows/`, `scripts/`, `cmd/`, `internal/`, and `web/` ->
    per-test law (no runner `TZ` pin). Because the focused measure
    covered 4 Go packages, the master schedules ONE quiet-window
    full-battery `TZ=UTC` sweep (Go battery with embedded web bundle +
    web unit suite) at the release train's committed-tree check
    (A15/A17), routing any exposed UTC failure into Slot 4 or a
    follow-up batch.
- **Change**: update `TestPruneAudit` (`internal/ops/jobs_test.go`) to
  use `ids.New`, an explicit UTC reference timestamp
  (`time.Date(..., time.UTC)`), and an explicit **survivor identity
  assertion** (the remaining row's `id` equals the fresh ID and its
  `created_at` equals the fresh timestamp, not merely `COUNT(*) == 1`,
  making an inverted prune predicate red by construction). No product
  audit change and no `audit` delta.

### 4. `internal/server` shards 2–4 (numbered open slot + returned gate-config item)

- **Measure** (`item4-server-ci-nobundle.log`): under `just test-server`'s
  exact 753-test 4-shard partition, `it_analytics_test.go`'s three
  `requireWebBundle` callers land in **exactly shards 2, 3, and 4**
  (`TestZeroTelemetry`, `TestZeroTelemetryShellCSP`,
  `TestAnalyticsInjectionAndCSP`; zero in shard 1) and fail under
  `CI=true` when `web/dist` is absent.
- **Disposition**: `requireWebBundle` stays untouched (Ruling (e));
  missing `web/dist` embedding in `.github/workflows/{ci.yaml,release.yml}`'s
  `go-server` leg is **RETURNED to `fix-ci-gates-alpha`**. Slot 4 stays
  open for any additional runner-exposed test defect from PR #1's
  `dfff6cfd` run or the master's pre-cut `TZ=UTC` sweep; load-class
  failures return by name.

## Capabilities

- `ci-release` (delta, `specs/ci-release/spec.md`): one MODIFIED
  requirement (`CI pipeline` — disjoint from in-flight
  `fix-ci-gates-alpha`'s `Three-tier verify ladder` delta), pure
  additions via `build-deltas.py --root`, **0 lost words** (50 -> 652
  words, 0 lost).
- `audit`: **no delta** (Ruling (b) proved `audit_log.id` collision is
  not reachable in production).

## Zones & Review Tier

- **Zones (test files and testutil ONLY — zero production files)**:
  `internal/testutil/cienv/`, `internal/commands/*_test.go`,
  `cmd/testorama/*_test.go`, `internal/ops/jobs_test.go` (plus any Slot
  4 `internal/server/*_test.go` steered by the master).
- **A18**: zero edits under `web/src/` and zero non-test production Go
  files (the sole non-`_test.go` code is the stdlib-only test helper
  `internal/testutil/cienv`, imported by tests alone); code review alone,
  no UI review.
