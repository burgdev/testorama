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
