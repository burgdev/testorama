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
  /** `org` is the plane between the instance (`global` in the shell's
   *  word) and the space (add-policy-picker D7: the detection policy
   *  resolves project > space > org > instance > boot) */
  plane: 'global' | 'space' | 'org' | 'project' | 'default'
  /** the value this layer contributes; undefined + set=false = not set */
  value?: unknown
  set?: boolean
  /** display override (e.g. the space's name); defaults to the plane word */
  name?: string
  /** pre-formatted value for the preview/list (e.g. tab labels) */
  display?: string
  /** this plane spells a value the resolver SKIPPED for this field (a
   *  role-law skip; add-policy-picker §10 item 7): its row stays on
   *  screen as the plane's contribution, but it never wins under
   *  Inherit or a pin (the winner is the plane the server names).
   *  Unset everywhere else: an undefined flag changes nothing */
  skipped?: boolean
  /** this scope's own layer is set but empty (Manual with nothing chosen):
   *  the preview answers what the planes above answer, in plain words,
   *  never "from <this scope>" for an unset value */
  inheritsWhenEmpty?: boolean
}
