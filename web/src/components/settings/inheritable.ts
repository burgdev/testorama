/**
 * inheritable.ts (add-settings-inheritance-ux): the shared vocabulary of
 * the InheritableSetting row, in a plain module so every consumer
 * (the component, editors, specs) imports real types — never through an
 * SFC's member exports, which TS tooling resolves unevenly.
 */

/** the plane being edited */
export type InheritScope = 'project' | 'space' | 'global'

/** the source selector's states: inherit (unset here), pinned
 *  (explicitly follow global, skipping the space plane; needs the
 *  /source write), manual (this scope sets its own value) */
export type InheritMode = 'inherit' | 'pinned' | 'manual'

/** one layer of the resolution chain (outermost first) */
export interface InheritLayer {
  plane: 'global' | 'space' | 'project' | 'default'
  /** the value this layer contributes; undefined + set=false = not set */
  value?: unknown
  set?: boolean
  /** display override (e.g. the space's name); defaults to the plane word */
  name?: string
  /** pre-formatted value for the preview/list (e.g. tab labels) */
  display?: string
}
