# Tasks

- [x] Read the gate: `justfile` `_sec-deps` (osv-scanner over `web/pnpm-lock.yaml`, blocking at npm HIGH+ through the JSON) and `_sec-web` (`pnpm audit --audit-level=high`); `pnpm why` for the six packages — every one a development chain
- [x] Reproduce the red at the base `73d988f2` (`just _sec-deps`: exit 1, the two `ws@8.23.2` HIGH lines)
- [x] The bump in the clone's own install: `pnpm update ws minimatch @isaacs/nonrecursive-glob-match postcss-selector-parser semver`; `web/package.json` unchanged
- [x] The lockfile consistent: `pnpm install --frozen-lockfile` (`Already up to date`)
- [x] The cell green at the tip: `just _sec-deps` (`security: no npm HIGH+ advisories`), `just _sec-web` (`1 low | 1 moderate`)
- [x] The mutant: `ws` alone reverted reds naming exactly the two `ws` lines
- [x] `dev web types` (green), `dev lint` (green, once)
- [x] `openspec validate fix-small-2026-12-31-ws-advisory --strict`, the vocabulary, typos
