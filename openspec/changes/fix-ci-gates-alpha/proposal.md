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
pixels move, code review alone). One spec delta (`specs/security/spec.md`)
records the three places where written security law moves: the design D11
markdown `v-html` ruling (`Ingested content is untrusted`), the CodeQL
`actions: read` permission and code-scanning availability probe (`CI security
workflow and cadence`), and the report-only 403/404 probe on
`dependency-review` (`Mechanical dependency gates`), assembled through
`build-deltas.py` with **0 lost words** across all three requirements. The
tenancy SQL law's letter is untouched.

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
- **Fix**: set job-level `env` (`TESTORAMA_WEB_WORKERS: '2'` via
  `scripts/web-workers.sh` and `NODE_OPTIONS: '--max-old-space-size=4096'`)
  on both `web` and `ci` jobs in `.github/workflows/ci.yaml`. In the fix
  round, PR job `150630263610` passed lint (`0 issues.`) and then hit the
  race-slot guard on the 2-vCPU runner:
  `race-slot: RACE_P 5 x 2 slot(s) = 10 > ncpu/2 = 1 (ncpu 2): lower RACE_P or RACE_SLOTS`.
  Added `RACE_P: '1'` and `RACE_SLOTS: '1'` (`1 x 1 <= 1`, lawful serial
  runner execution) to every workflow job running `just check` / `just release`:
  `.github/workflows/ci.yaml`'s `ci` job and `.github/workflows/release.yml`'s
  `ci` job (alongside the same web heap/worker caps on `release.yml`'s `ci` job).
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

## Capabilities

- `security` (delta, `specs/security/spec.md`): three MODIFIED requirements,
  pure additions, **0 lost words** (`Ingested content is untrusted`: 180 ->
  415 words, 0 lost; `CI security workflow and cadence`: 206 -> 390 words,
  0 lost; `Mechanical dependency gates`: 105 -> 232 words, 0 lost).
