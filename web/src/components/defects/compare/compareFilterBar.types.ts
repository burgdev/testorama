/**
 * CompareFilterBar's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

export interface FilterChip {
  key: string
  label: string
  /** absent: not read (openspec fix-loading-states, R1). The chip states no
   *  number and takes no click; a short block stands where the number comes
   *  and its name says so: "Failed, loading" */
  count?: number
  /** no number because the read FAILED: no "loading"; the block's place
   *  stays held, empty (no fill, no motion), so the strip does not shrink */
  unread?: boolean
  pressed: boolean
  disabled?: boolean
  /** the Counter island's status tint ('' = the neutral aggregate) */
  tone?: string
  /** a chip-level tone class for marks that are NOT statuses (the
   *  golden-amber diff mark); 'diff' is the one defined tone today */
  toneClass?: 'diff' | ''
  testid?: string
  title?: string
}
