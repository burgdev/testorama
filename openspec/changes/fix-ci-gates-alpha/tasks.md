# Tasks: fix-ci-gates-alpha

THE LAWS: private self-contained clone `~/.tmp-ci/cga-impl` (branch
`cga-impl`) off worktree tip `3c053465`; worktree READ-ONLY; private
non-symlink `web/node_modules`; nothing under bare `/tmp`; heavy work
under `scripts/compile-slot.sh` with `GOFLAGS=-p=4 GOMAXPROCS=4`.

## 1. The nine CI and security gate fixes

- [x] 1.1 ITEM-1 (lint): pin `golangci-lint` `v2.15.0` in
      `.github/workflows/ci.yaml`.
- [x] 1.2 ITEM-2 (web heap): set `TESTORAMA_WEB_WORKERS: '2'` and
      `NODE_OPTIONS: '--max-old-space-size=4096'` on `web` and `ci`
      jobs in `.github/workflows/ci.yaml`; measure `vue-tsc -b` and
      `vitest --maxWorkers=2` peaks locally.
- [x] 1.3 ITEM-3 (codeql): add `actions: read` to the `codeql` job's
      `permissions` block in `.github/workflows/security.yml`.
- [x] 1.4 ITEM-4 (zizmor cache-poisoning): drop `cache: pnpm` /
      `cache-dependency-path` and set `package-manager-cache: false`
      on `actions/setup-node` in `.github/workflows/release.yml`'s
      `docs` job.
- [x] 1.5 ITEM-5 (tenancy markers): restore ASCII `-- tenancy: global -- `
      markers on all 12 marked global statements in
      `internal/db/queries/keys.sql` (5) and
      `internal/db/queries/settings.sql` (7); regenerate with pinned
      `sqlc v1.30.0` via `just sqlc`.
- [x] 1.6 ITEM-6a (web deps): add minimal patched `pnpm.overrides` in
      `web/package.json` (`cross-spawn`, `dompurify`, `glob`,
      `minimatch`, `ws`), refresh `web/pnpm-lock.yaml` in the private
      install, verify frozen install and zero audit/OSV advisories.
- [x] 1.7 ITEM-6b (Go deps & toolchain): bump `go 1.27.5` in `go.mod`
      and `go-version: '1.27.5'` across all workflows (`ci.yaml`,
      `security.yml`, `release.yml`, `dogfood.yml`, `build.yml`);
      upgrade `golang.org/x/net` to `v0.64.0` and
      `github.com/klauspost/compress` to `v1.20.2`; retire the three
      resolved entries in `osv-scanner.toml`.
- [x] 1.8 ITEM-7 (semgrep D11 markdown ruling): add exact-path
      exception for `web/src/components/markdown/TorMarkdown.vue` with
      proof and reason to `web-no-v-html` in `.semgrep/web.yml`; prove
      other `web/src/**` files still fail on `v-html`.
- [x] 1.9 ITEM-8 (gitleaks triage): triage all 8 findings (0 real
      secrets); add commented exact-path fixture entries plus a
      `condition = "AND"` file+literal entry for `web/src/stores/prefs.ts`
      in `.gitleaks.toml`; prove a real secret in `prefs.ts` still fails.
- [x] 1.10 ITEM-9 (dependency-review graceful skip): add a compare-API
      probe pre-step in `.github/workflows/security.yml` skipping
      `dependency-review` with a named `::notice::` on HTTP 403/404.

## 2. Spec delta and local proof

- [x] 2.1 Generate `openspec/changes/fix-ci-gates-alpha/specs/security/spec.md`
      via `build-deltas.py` (3 MODIFIED requirements, `TOTAL lost words: 0`).
- [x] 2.2 Run full `just security` locally (all 8 gates PASS: `_sec-go`,
      `_sec-deps`, `_sec-secrets`, `_sec-semgrep`, `_sec-actions`,
      `_sec-web`, `_sec-licenses`, `_sec-orgscope`).
- [x] 2.3 Run `just lint` (`v2.15.0`, 0 issues), `just _sqlc-check`,
      Go builds (`cmd/testorama`, `cmd/testo-client`), and focused Go
      tests (`internal/db/...`, `internal/commands/...`).
- [x] 2.4 Run `TESTORAMA_WEB_WORKERS=2 NODE_OPTIONS="--max-old-space-size=4096" just web test`
      and `pnpm run build` with the updated web deps.
- [x] 2.5 Run `bash scripts/check-vocabulary.sh`, `just typos` (count <= 2),
      `openspec validate fix-ci-gates-alpha --strict`, and confirm
      `git diff -- web/src` is empty (A18).

## 3. Fix round (review FF-1..FF-3 + PR checks ci race-slot & CodeQL probe)

- [x] 3.1 FF-1: anchor `.semgrep/web.yml` `web-no-v-html` `paths.exclude` to
      `"/web/src/components/markdown/TorMarkdown.vue"`; replay real file
      pass, `semgrep --test` 3/3, sibling mutant red, nested mutant red,
      and exclude warning gone.
- [x] 3.2 FF-2: add inline-HTML `style=` smuggling payloads and `expectInert`
      `style` attribute guard (allowing only hardcoded `TH`/`TD` table
      alignment) in `web/tests/markdownXss.spec.ts` (zero `web/src` edits);
      verify baseline green and mutants `M-MD1`/`M-MD2`/`M-MD3` each red.
- [x] 3.3 FF-3: update `specs/security/spec.md`, `.semgrep/web.yml`, and
      `proposal.md` to state the true `TorMarkdown` caller set (including
      `CaseDescriptionCard.vue`'s result-synced case descriptions) and anchor
      D11 strictly on `renderer.ts` being safe by construction.
- [x] 3.4 PR `ci` race-slot guard: set `RACE_P: '1'` and `RACE_SLOTS: '1'` on
      `.github/workflows/ci.yaml`'s `ci` job and `.github/workflows/release.yml`'s
      `ci` job (every runner job executing `just check` / `just release`).
- [x] 3.5 PR `codeql` probe: add `Probe code-scanning availability` pre-step
      (env-passed `GH_TOKEN`/`REPO`, skip with named notice on 403/404 except
      404 `"no analysis found"`, proceed fail-closed otherwise) in
      `.github/workflows/security.yml` and codify in `specs/security/spec.md`
      (`TOTAL lost words: 0`).
- [x] 3.6 Re-verify full `just security`, markdown unit/XSS specs, workflow
      YAML parse + probe shell cases, `build-deltas.py --check --root`,
      `check-vocabulary.sh`, `just typos`, `openspec validate --strict`,
      and empty `web/src` diff.

## 4. Round 2 fix (FF-R2-1 — Strategy A sharded two-vCPU CI matrix)

- [x] 4.1 Add `scripts/go-sweep-shard.sh` (deterministic LPT bin-packing
      by `*_test.go` LOC across 6 shards + `--heavy-json` /
      `--heavy-ceiling` with full `scripts/test-heavy.txt` validation);
      verify exact 64-package partition (0 missing, 0 overlap).
- [x] 4.2 Extend `justfile` `test-server` with optional 1-based
      `SERVER_SHARD_INDEX` (`1..SERVER_SHARDS`, default unset = unchanged
      local behavior); add `_ci-checks`, `_ci-race-guard`,
      `_test-tier2-sweep`, `_test-tier2-heavy`, `_test-tier2-server`,
      `_ci-merge-cover` (exact expected count guard), and `_ci-release-tail`
      (`_web-build` before `journey`).
- [x] 4.3 Shard `.github/workflows/ci.yaml` (`plan`, `ci-checks`, 6
      `go-sweep`, dynamic `go-heavy`, 4 `go-server` at
      `SERVER_SHARD_PARALLEL=2`, `release-e2e` on `push`, fail-closed `ci`
      coverage merge) and `.github/workflows/release.yml` (`tag-guard` ->
      sharded Tier-2 legs with caching disabled -> `ci` exporting `shape`).
- [x] 4.4 Update `DEVELOPMENT.md` (verification battery & release CI table),
      `openspec/changes/fix-ci-gates-alpha/proposal.md` (Strategy A
      arithmetic), and generate `specs/ci-release/spec.md` (`Three-tier
      verify ladder`, 0 lost words) via `build-deltas.py`.
- [x] 4.5 Verify `just _sec-actions` (zizmor), workflow YAML parse,
      `just --list`, `TestJustfileWebGatesCarryThePoolCap`, shard partition
      & merge-cover tests, `build-deltas.py --check --root` (`TOTAL lost
      words: 0`), `check-vocabulary.sh`, `just typos`, `openspec validate
      fix-ci-gates-alpha --strict`, and empty `web/src` diff.

## 5. Round 3 fix (FF-R3-1, VT-1, and PR #1 matrix run gate-config fixes)

- [x] 5.1 FF-R3-1: add `web` to `jobs.ci.needs`, `RES_WEB` to
      `Verify all required CI legs succeeded`'s `env:`, and `"web:$RES_WEB"`
      to the fail-closed check loop in `.github/workflows/ci.yaml`.
- [x] 5.2 VT-1: update `openspec/changes/fix-ci-gates-alpha/proposal.md`
      item 2 with HEAD server test counts (`753` / `810`), single-core
      `internal/triage` scaling (`~1.5–1.9×` against `20m`), `run1`/`run2`
      Shard 4/4 outlier beside quiet `4.4–6.3m`, and the watch-list legs
      with live PR #1 run `48980913578` readings.
- [x] 5.3 PR matrix item (A) — coverage upload hidden-directory fix: add
      `include-hidden-files: true` to all four `actions/upload-artifact`
      steps reading `/home/runner/.tmp-ci/...` in `.github/workflows/ci.yaml`;
      verify locally where `_test-tier2-heavy` and `_test-tier2-server`
      write their `.cover` files under `$TMPDIR`.
- [x] 5.4 PR matrix gate-config fixes: install sha256-pinned `sqlc v1.30.0`
      in `go-heavy` when `matrix.pkg == 'internal/db'` (`ci.yaml` and
      `release.yml`, fixing `TestSqlcGeneratedIsCurrent`), and surface
      `--- FAIL:` lines before `tail -25` on `test-server` shard failure
      in `justfile`.
- [x] 5.5 PR matrix item (B) — triage sweep 4/6 (`TestE2EUploadExecutorMerge`),
      sweep 5/6 (7 `internal/commands` CI-env tests), and heavy `ops`
      (`TestPruneAudit` UTC PK collision): reproduce locally, confirm test
      defects (not gate-config), record by name and return to queue
      without skipping or muting.
- [x] 5.6 Verify workflow YAML parse, aggregator needs/loop completeness
      (including failing closed on `RES_WEB=failure`), `just _sec-actions`
      (zizmor), `build-deltas.py --check --root` (`TOTAL lost words: 0`),
      `check-vocabulary.sh`, `just typos`, `openspec validate --strict`,
      and empty `web/src` diff.

## 6. Round 4 fix (embedded web bundle on `go-server` legs)

- [x] 6.1 Confirm on PR #1 run `48985337407` (`b9afbcb4`) that `go-server`
      2/4, 3/4, 4/4 failed exclusively on the three `requireWebBundle`
      tests (`TestZeroTelemetry`, `TestZeroTelemetryShellCSP`,
      `TestAnalyticsInjectionAndCSP`; 0 other server failures) and that
      `go-heavy` (`auth`, `query`, `ingest`, `db`) + `go-server` (1/4)
      all uploaded `.cover` artifacts cleanly under `include-hidden-files: true`.
- [x] 6.2 Reproduce shard 2/4 failure locally with `web/dist` absent under
      `CI=true`, run `NODE_OPTIONS="--max-old-space-size=4096" just web build`
      (`2m 35.94s`, 217 files embedded), and verify all 3 tests pass under
      `CI=true` (`15.282s`).
- [x] 6.3 Add `pnpm/action-setup`, `actions/setup-node` (`cache: pnpm` in
      `ci.yaml`, `package-manager-cache: false` in `release.yml`),
      `TESTORAMA_WEB_WORKERS: '2'`, `NODE_OPTIONS: '--max-old-space-size=4096'`,
      and `just web build` (`timeout-minutes: 10`) before `_test-tier2-server`
      in `.github/workflows/ci.yaml` and `.github/workflows/release.yml`.
- [x] 6.4 Update `proposal.md` arithmetic (+~2.5–3.5m bundle wall) and
      regenerate `specs/ci-release/spec.md` (`Three-tier verify ladder`,
      0 lost words) via `build-deltas.py`.
- [x] 6.5 Verify YAML parse, `just _sec-actions` (zizmor),
      `build-deltas.py --check --root` (`TOTAL lost words: 0`),
      `openspec validate --strict`, `check-vocabulary.sh`, `just typos`,
      and empty `web/src` diff.
- [x] 6.6 Item E1 (concurrency): add top-level `concurrency:` on
      `.github/workflows/ci.yaml` (`cancel-in-progress: ${{ github.event_name != 'push' }}`)
      and `.github/workflows/release.yml` (`cancel-in-progress: false`).
- [x] 6.7 Item E2 (ledger fast path): add `scripts/ci-fast-path.sh`, wire
      `plan` (`fetch-depth: 0`, `persist-credentials: false`, `run` output)
      to gate `go-sweep`, `go-heavy`, `go-server`, `web`, and `web-security`
      while keeping `ci-checks` always on, and update `ci` aggregator to
      accept skipped test legs only when `EVENT_NAME=pull_request` and
      `RUN_TESTS=false`.
- [x] 6.8 Item E3 (minutes arithmetic): measure all 187 runs on 2026-12-12
      (2,201 billed min across 37 pushed SHAs; 21/34 fast-path commits) and
      record per-push costs (~185–190m code vs ~8–9m ledger) in
      `proposal.md`, `DEVELOPMENT.md`, and `specs/ci-release/spec.md`
      (`TOTAL lost words: 0`).

## 7. Round 5 fix (close E2 cancelled-head gate hole + owner budget note)

- [x] 7.1 Extend `scripts/ci-fast-path.sh` to query
      `GET /repos/{owner}/{repo}/actions/workflows/ci.yaml/runs?head_sha=<before>`
      and emit `run=false` ONLY when the latest matching run for `<before>`
      has `status == completed` and `conclusion == success` (failing closed
      to `run=true` on `cancelled`, `failure`, `timed_out`, `startup_failure`,
      `in_progress`, absent, missing token, HTTP != 200, or parse error).
- [x] 7.2 Grant job-scoped `permissions: { actions: read, contents: read }`
      on `jobs.plan` in `.github/workflows/ci.yaml` and pass `GH_TOKEN` /
      `REPO` via `env:` to the `fastpath` step.
- [x] 7.3 Update `proposal.md` (close the trade-off, name ledger-after-green
      ~9m vs ledger-cancelling-code ~200m, add the 3-option owner budget
      note), `DEVELOPMENT.md`, and regenerate `specs/ci-release/spec.md`
      via `build-deltas.py` (`TOTAL lost words: 0`).
- [x] 7.4 Verify extended synthetic HTTP + git dry proofs (`success`,
      `cancelled`, `absent`, `failure`, `in_progress`, `timed_out`,
      `startup_failure`, no token, HTTP 403, network error), 9-case
      aggregator replay, YAML parse, `bash -n`, `just _sec-actions`
      (zizmor), `build-deltas.py --check --root`, `openspec validate
      --strict`, `check-vocabulary.sh`, and `just typos`.

## 8. Round 6 fix (Item F — native multi-arch Docker build stages & job timeouts)

- [x] 8.1 Measure BEFORE on live PR #1 run `49132265400` (job `151138131730`,
      emulated `Dockerfile` `42.00m`, `docker/Dockerfile.ui` `23.42m`,
      `Dockerfile.srv` in progress at `8.59m`, total `74.27m`+) and locally on
      container builder `gates-r6` at tip `00d42740` (unpinned arm64 stages
      emulated by `buildkit-qemu-aarch64`, timing out at `600s` / `240s` /
      `240s` caps while native `amd64` finished in `~265s` / `~105s` / `~195s`).
- [x] 8.2 Pin `--platform=$BUILDPLATFORM` on all build stages in `Dockerfile`
      (`webdist`, `build`), `Dockerfile.srv` (`build`), and
      `docker/Dockerfile.ui` (`build` + native `nginx-check` stage copied into
      final stage + `COPY --chmod=0755` for `ui-init.sh` so every final stage
      executes zero `RUN` instructions under target emulation).
- [x] 8.3 Make the `setup-buildx-action` comments true and add arithmetic-backed
      `timeout-minutes` (`45` on `docker.yml` `pr`, `50` on `docker.yml`
      `edge` and `release.yml` `docker`), plus document native multi-arch
      builds and timeouts in `DEVELOPMENT.md`.
- [x] 8.4 Prove AFTER on `gates-r6` container builder (`--no-cache`,
      `linux/amd64,linux/arm64` OCI archives): `server` `274.36s`, `srv`
      `117.17s`, `ui` `122.29s` (0 `linux/arm64` `RUN` steps), verify arm64
      manifests + `file` + `go version -m` (`ARM aarch64`, `GOARCH=arm64`),
      official multi-arch `nginx:1.28-alpine` arm64 base, arch-independent
      `web/dist` (`219` files, 0 native binaries), loaded `amd64` smoke tests
      on port `8994` (`--version`, `serve` `/healthz`/`/readyz`/`/`, `ui`
      `/env.js`), and `nginx-check` mutant RED (`rc=1`).
- [x] 8.5 Re-derive `specs/ci-release/spec.md` (`Container image`) and
      `specs/security/spec.md` through `build-deltas.py` (`--check --root`,
      `TOTAL lost words: 0`), run all gates (YAML parse, `just _sec-actions`,
      `openspec validate fix-ci-gates-alpha --strict`, `check-vocabulary.sh`,
      `./devtool typos`), commit by pathspec, and tear down `gates-r6` builder.
