/**
 * HistoryKeyPicker's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

import type { HistoryItem } from '@/api/types'

/** the narrow read surface this picker consumes: per-row labels + the
 *  owning run's id/properties. HistoryItem satisfies it structurally
 *  (the history tab); the MATRIX tab (fix-compare-unified item 1b)
 *  feeds doc-derived sibling rows — same testrun, no property lane. */
export type HistoryPickerRow = Pick<HistoryItem, 'labels'> & {
  testrun?: { id?: string; properties?: Record<string, string> }
}
