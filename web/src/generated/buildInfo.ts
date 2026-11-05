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
 * stamp: sha=b5233b6 ts=2026-11-05T04:31:33Z (regenerate with scripts/gen-web-buildinfo.sh)
 */
export const BUILD_SHA = 'b5233b6'

/** ISO-8601 UTC build timestamp ('' when built without the generator) */
export const BUILD_TS = '2026-11-05T04:31:33Z'
