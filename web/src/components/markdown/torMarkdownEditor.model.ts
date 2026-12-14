/**
 * TorMarkdownEditor's model — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so it lives in this sibling module, where every language tool resolves
 * it; the SFC imports and re-exports it. Types, consts and pure helpers:
 * nothing here holds state.
 */

/** the attachment caps (the comment plane's law: 5 files, 4 MiB each). */
export const MAX_FILES = 5
export const MAX_FILE_BYTES = 4 << 20
