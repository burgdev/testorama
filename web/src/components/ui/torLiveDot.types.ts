/**
 * TorLiveDot's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

/**
 * THE connection states the ONE dot speaks (S-L, §8.5) — the same
 * union `stores/live.ts`'s ConnState carries, restated here so the
 * primitive stays store-free (L5: hosts pass `:state="live.conn"`).
 */
export type LiveDotState = 'idle' | 'connecting' | 'live' | 'reconnecting' | 'polling'
