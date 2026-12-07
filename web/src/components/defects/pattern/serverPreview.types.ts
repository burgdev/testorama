/**
 * ServerPreview's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

export interface PreviewBucket {
  count: number
  sampleRids: string[]
}
export interface ServerPreviewData {
  wouldDetach: PreviewBucket
  wouldAbsorb: PreviewBucket
  wouldAlsoMatch: PreviewBucket & { defects: number }
}
