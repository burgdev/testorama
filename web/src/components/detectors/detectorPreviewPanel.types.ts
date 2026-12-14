/**
 * DetectorPreviewPanel's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

import type { DetectorPreview } from '@/api/types'

/** the preview's state, as the editor knows it */
export type PreviewState =
  | { kind: 'idle' }
  | { kind: 'running' }
  | { kind: 'ok'; preview: DetectorPreview }
  /** the server's message and guidance are never rendered: the 422 has
   * one product wording (MISMATCH_GUIDANCE) */
  | { kind: 'nondeterministic'; preview: DetectorPreview | null }
  | { kind: 'rate-limited'; retryAfter: number }
  | { kind: 'failed'; message: string; guidance?: string }
