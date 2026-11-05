#!/usr/bin/env bash
# gen-web-buildinfo.sh — bake build provenance into the web dist
# (openspec add-test-strategy, layer 4: the build badge).
#
# Writes web/src/generated/buildInfo.ts with the git short SHA + UTC
# build time. The committed default ("dev" / '') keeps clean clones and
# git-archive builds green; this script overwrites it during
# `just web build` (the root _web-build recipe). The badge component
# renders whatever the DIST carries — that is the point: a browser
# showing an old stamp is serving an old embedded bundle.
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

cat > web/src/generated/buildInfo.ts <<EOF
/**
 * Build provenance (openspec add-test-strategy, layer 4: the build badge).
 *
 * GENERATED at build time by scripts/gen-web-buildinfo.sh (runs from the
 * root justfile's _web-build). This committed default keeps clean clones
 * and the committed-tree gate green without the generator: it reads as
 * an honest "dev, unknown time" instead of failing the import.
 *
 * The badge exists to make stale-serving a glance: the value is baked
 * into the DIST at build time, so a browser showing an old hash/time is
 * serving an old embedded bundle — check the binary, not the worktree.
 *
 * stamp: sha=$sha ts=$ts (regenerate with scripts/gen-web-buildinfo.sh)
 */
export const BUILD_SHA = '$sha'

/** ISO-8601 UTC build timestamp ('' when built without the generator) */
export const BUILD_TS = '$ts'
EOF

echo "buildinfo: web/src/generated/buildInfo.ts → $sha @ $ts"
