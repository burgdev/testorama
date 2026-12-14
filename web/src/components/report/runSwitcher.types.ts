/**
 * RunSwitcher's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

import type { TestRunItem } from '@/api/types'

/** a list row; `properties` is the wire gap noted above — optional,
 * rendered the moment the server ships it */
export type SwitchRun = TestRunItem & { properties?: Record<string, string> }

/** C3's compare envelope base block, verbatim shape. resolved gates the
 * row mark (the review ruling): 'default' bases carry the compare-base
 * chip — an explicit base is the user's own choice, already visible to
 * them; the mark exists to surface what the POLICY resolved silently */
export interface BaseHint {
  id: string
  resolved?: string
  policy?: string
}
