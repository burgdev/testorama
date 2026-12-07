/**
 * BottomBar's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

import type { NavBadge as NavBadgeModel } from '@/stores/navBadges'

/** one bar tab / one More-sheet row: everything the rail's nav-item
 *  grammar carries, pre-resolved by the shell (href, active, the
 *  aria-label with the badge's meaning — the tab never re-derives
 *  routing truth the shell already owns) */
export interface BottomTab {
  /** router route name (identity only — the href is pre-resolved) */
  name: string
  label: string
  icon: string
  /** the resolved href (App.vue navTarget: project + space segments) */
  href: string
  active: boolean
  /** the accessible name incl. the badge's shown forms (navAriaLabel) */
  aria: string
  /** the hover tooltip: the WORDS ONLY (navTitle; fix round 2, R2-F2 —
   *  the shown forms are already on screen, the tooltip is for humans) */
  title: string
  /** 0..2 badges (fix-defect-icon-system §2c: the defect tab carries
   *  BOTH lane dots — open top-right, suggestions bottom-right) */
  badges?: NavBadgeModel[]
}
