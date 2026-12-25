/**
 * PaneTabStrip's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

/** one tab: the icon — a TorIcon REGISTRY NAME (Allure's glyph or the
 *  registry's Lucide fallback, e.g. the message glyph: one path, every
 *  tab icon renders through TorIcon — fix-icon-consistency 2.5), the
 *  sentence-case label, the optional count (0/undefined → no badge) */
export interface PaneTabDef {
  key: string
  label: string
  icon?: string
  count?: number
  /** THE TWO-NUMBER BADGE (fix-mobile-parity-2, the owner's report
   *  3: "show both numbers .. (similar to navigation)"): the run's
   *  Defects tab carries defects AND suggestions side by side in the
   *  nav-badge grammar — two tone-coded stadiums with their lane
   *  glyphs, one figure each, from the feeds' page.total (never
   *  capped row lengths). Present → the single Counter badge
   *  yields. */
  lanes?: { defects: number; suggestions: number }
  /** a tab without content: dimmed, native-disabled and aria-disabled,
   *  skipped by the keys (improve-test-view-results-first R12) */
  disabled?: boolean
  /** the tab's title: the reason a disabled tab is disabled */
  title?: string
}
