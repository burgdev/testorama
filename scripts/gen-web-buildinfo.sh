#!/usr/bin/env bash
# gen-web-buildinfo.sh — bake build provenance into the web dist
# (openspec add-test-strategy, layer 4: the build badge).
#
# Writes web/.buildstamp.json (GITIGNORED) with the git short SHA + UTC
# build time; web/vite.config.ts reads it and `define`s __BUILD_SHA__ /
# __BUILD_TS__ at bundle time. The TRACKED buildInfo.ts never changes —
# local builds never dirty the tree, cross-machine merges never
# conflict over a stamp, and the badge still renders whatever the DIST
# carries (a browser showing an old stamp is serving an old bundle).
#
# Outside a git worktree (git-archive trees carry no .git) the SHA falls
# back to "dev" — never a hard failure: `pnpm run build` alone stays
# usable.
set -euo pipefail
cd "$(dirname "$0")/.."

sha="dev"
if git rev-parse --short HEAD >/dev/null 2>&1; then
    sha="$(git rev-parse --short HEAD)"
fi
ts="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

printf '{"sha":"%s","ts":"%s"}\n' "$sha" "$ts" > web/.buildstamp.json
echo "buildinfo: web/.buildstamp.json → $sha @ $ts (injected via vite define)"
