/**
 * Breadcrumbs's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

import type { RouteLocationRaw } from 'vue-router'

/** one trail segment: a link when `to` is set, the aria-current leaf
 *  when it is not. Labels arrive PRE-RESOLVED — the project NAME, the
 *  run title — never a raw id (lib/nav.ts projectLabel). */
export interface CrumbSegment {
  label: string
  to?: RouteLocationRaw
  /** leading TorIcon name (the Projects root carries one) */
  icon?: string
  /** the link's title: tooltips carry the full id where labels cut */
  title?: string
  testid?: string
}
