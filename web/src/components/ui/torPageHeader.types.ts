/**
 * TorPageHeader's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

/** TorMetaLine's item (the pass-through): a fact, or a hole that drops */
export type MetaLineItem = string | number | null | undefined | false
