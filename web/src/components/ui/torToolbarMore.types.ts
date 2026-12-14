/**
 * TorToolbarMore's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

/** one menu row: a verb or a view toggle (on → the check glyph) */
export interface TorToolbarMoreItem {
  key: string
  label: string
  icon?: string
  /** toggle state — rendered as the trailing check, like the pressed
   *  quick chips (glyph + label, never hue-only) */
  on?: boolean
  disabled?: boolean
  title?: string
  testid?: string
  action: () => void
}
