/**
 * Build provenance (openspec add-test-strategy, layer 4: the build badge).
 *
 * The stamp is injected at BUILD TIME via vite define (see
 * scripts/gen-web-buildinfo.sh + web/.buildstamp.json, gitignored) —
 * this tracked file is a STATIC default that never changes, so local
 * builds never dirty the tree and cross-machine merges never conflict.
 *
 * The badge exists to make stale-serving a glance: the value is baked
 * into the DIST at build time, so a browser showing an old hash/time is
 * serving an old embedded bundle — check the binary, not the worktree.
 */
declare const __BUILD_SHA__: string | undefined
declare const __BUILD_TS__: string | undefined

/** git sha of the build ('dev' when built without the generator) */
export const BUILD_SHA: string = typeof __BUILD_SHA__ !== 'undefined' ? __BUILD_SHA__ : 'dev'

/** ISO-8601 UTC build timestamp ('' when built without the generator) */
export const BUILD_TS: string = typeof __BUILD_TS__ !== 'undefined' ? __BUILD_TS__ : ''
