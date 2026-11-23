/**
 * The ONE defects keymap — REGISTERED (add-design-system S4, DESIGN
 * §8.3 + the F-RE-RULING of §7.6): the defects surface adopts
 * `ui/keys.ts` (the one key registry). ux-overhaul #10's window
 * listener is retired: this module now DECLARATIVELY registers the
 * surface's bindings (scope 'surface' — they win over the global
 * grammar on the defects routes and yield under a modal layer), and
 * the registry owns the dispatch contract (§7.3: the layer stack
 * consumes first and marks `preventDefault`; a binding never fires on
 * a consumed event, and its own consumption marks the flag for every
 * legacy bubbling handler).
 *
 * THE F-RE-RULING (DESIGN §7.6, re-recorded on S4): `f` is NOT free
 * here — on an open DEFECT it is MARK-FIXED, the surface binding
 * (registered below, gated on `detailAccepts('f')`). With NO defect
 * subject open the surface binding is inert and the GLOBAL `f` (zen)
 * answers — so `f` marks a defect when one is open and toggles zen on
 * the bare registry, one key, one action at a time, never a
 * double-fire. The interim route gate (App.vue's
 * LEGACY_KEYMAP_ROUTES) drops 'defects'/'defect-detail' with this
 * adoption; `?` opens the surface's generated cheat sheet
 * (KeyboardHelp renders `keyHelp()`, §8.3: it stops being
 * hand-written).
 *
 * What deliberately stays OUT (unchanged): element-scoped control keys
 * (the sort menu's arrow roving, a strip's own Esc, the tablist's
 * arrows, the split's arrow steps, everything typed into an input) —
 * those belong to their controls; the registry's field suppression
 * covers the typing half.
 *
 * The ratified ladder (DETAIL V2 F2) is unchanged: Esc closes, in
 * order, the help sheet, then the lane's open things (its strips and
 * menus), then the open view's own things (the escClose contract:
 * composer, strips, notices, disclosure menus), then full width, then
 * the detail — and only then does Esc reach the registry's global
 * zen-exit (§7.6's "Esc when no layer is open above it").
 */

import { installKeyRegistry, registerKey } from '@/components/ui/keys'

/** every handler the surface needs; the shell wires them, the view and
 *  the lane answer through their exposed methods */
export interface DefectsKeymap {
  // registry keys
  moveCursor(delta: 1 | -1): void
  openCursorRow(): void
  toggleCursorSelect(range: boolean): void
  focusSearch(): void
  /** V3-A (DESIGN-DETAIL-V3 §1.3): confirm the focused SUGGESTION — a
   *  T0 row fires straight, a tiered row opens its detail with the
   *  strip armed first; anything else is inert */
  confirmCursorRow(): void
  // everywhere keys
  undo(): void
  toggleHelp(): void
  /** Shift+F: the in-place full width (only with a subject open) */
  toggleFull(): void
  /** the Esc ladder; true = a rung consumed the press */
  escape(): boolean
  /** true when the Esc ladder HAS a rung (help open, an overlay open,
   *  a selection whose full-width/detail could close) — while false
   *  the surface Esc binding is inert and the press falls through to
   *  the registry's global zen-exit */
  escAvailable(): boolean
  /** the detail-context letters (a/f/v/i/m/e/s/r/C), answered by the
   *  open DefectView; true = the key was the map's to consume (even
   *  when the machine guard blocks the move, the press never leaks) */
  detailKey(e: KeyboardEvent): boolean
  /** does the open subject answer THIS detail letter right now? (the
   *  binding's gate — `f` with no defect open stays the global zen
   *  key, the F-RE-RULING) */
  detailAccepts(key: string): boolean
  /** ANY overlay open (help sheet, lane strips and menus, the view's
   *  strips/composer/notices/menus, an inline ConsequenceStrip)? While
   *  one is, the map yields — only '?' and Esc stay live (they close
   *  overlays). This is the overlay guard, the escClose contract's
   *  other half. */
  overlayOpen(): boolean
}

/** keys stay inert while focus sits in an editable control — the
 *  registry's own field suppression (isEditableTarget) owns this now;
 *  the helper stays exported for the roving pickers that read it */
export { isEditableTarget as inEditable } from '@/components/ui/keys'

/** Enter's grid meaning yields to the control the focus sits on: a
 *  focused button/link/tab/summary activates itself (the browser's
 *  native Enter), never the cursor row — EXCEPT the row's own open
 *  control (.dopen): activating it IS opening the cursor row, so the
 *  grid meaning survives focus landing there (j/k move focus onto
 *  it after every move). Letter keys keep their grid meaning from
 *  buttons regardless — j/k must keep moving after focusing a row. */
export function onInteractiveTarget(t: EventTarget | null): boolean {
  if (!(t instanceof HTMLElement)) return false
  if (t.closest('.dopen')) return false
  return t.closest('button, a[href], [role="button"], [role="tab"], select, summary') !== null
}

/** one binding's shape, minus the id/scope the installer owns */
interface Spec {
  key: string
  label: string
  run: (ev: KeyboardEvent) => void
  when?: () => boolean
}

/** THE DECLARATIVE SHEET DATA (§8.3's feature-check law, kept
 *  testable): key/label pairs of the surface's bindings — the
 *  generated `?` sheet renders these same labels through the
 *  registry (keyHelp()), so the two can never drift; tests compare
 *  the sheet against THIS list */
export const DEFECTS_KEY_ROWS: readonly { key: string; label: string }[] = [
  { key: 'j', label: 'move to the next row' },
  { key: 'k', label: 'move to the previous row' },
  { key: 'Enter', label: 'open the row under the cursor' },
  { key: 'x', label: 'select the row under the cursor' },
  { key: 'X', label: 'select the range to the cursor' },
  { key: 'c', label: 'confirm the suggestion under the cursor' },
  { key: '/', label: 'focus the search box' },
  { key: 'z', label: 'undo the pending action' },
  { key: '?', label: 'this cheat sheet' },
  {
    key: 'Escape',
    label: 'close the help sheet, then the open strip, then full width, then the detail',
  },
  { key: 'F', label: 'toggle full width' },
  { key: 'a', label: 'acknowledge' },
  { key: 'f', label: 'mark fixed' },
  { key: 'v', label: 'close as fixed' },
  { key: 'i', label: 'close as not a defect (opens the strip)' },
  { key: 'm', label: 'merge' },
  { key: 's', label: 'open the Signature tab' },
  { key: 'e', label: 'open Signature with the editor focused' },
  { key: 'r', label: 'rename' },
  { key: 'C', label: 'pick what to compare' },
]

/**
 * Register the defects surface's bindings into the ONE registry.
 * Returns the unregister (the view calls it on unmount — the registry
 * is module scope, so a lane leaving the route must take its keys
 * with it). Idempotently installs the registry's window listener
 * first (App.vue does this at boot; a component test that mounts the
 * view without the shell gets it here).
 */
export function installDefectsKeys(map: DefectsKeymap): () => void {
  installKeyRegistry()

  const free = () => !map.overlayOpen()

  const SPECS: readonly Spec[] = DEFECTS_KEY_ROWS.map((row) => {
    switch (row.key) {
      case 'j':
        return { ...row, run: () => map.moveCursor(1), when: free }
      case 'k':
        return { ...row, run: () => map.moveCursor(-1), when: free }
      case 'Enter':
        return {
          ...row,
          run: () => map.openCursorRow(),
          // a focused control's own activation wins (the browser's Enter)
          when: () => free() && !onInteractiveTarget(document.activeElement),
        }
      case 'x':
        return { ...row, run: () => map.toggleCursorSelect(false), when: free }
      case 'X':
        return { ...row, run: () => map.toggleCursorSelect(true), when: free }
      case 'c':
        return { ...row, run: () => map.confirmCursorRow(), when: free }
      case '/':
        return { ...row, run: () => map.focusSearch(), when: free }
      case 'z':
        return { ...row, run: () => map.undo(), when: free }
      case '?':
        // '?' stays live under overlays (it closes the sheet); under a
        // MODAL layer the registry itself yields (the dialog owns keys)
        return { ...row, run: () => map.toggleHelp() }
      case 'Escape':
        return {
          ...row,
          run: () => {
            map.escape()
          },
          // no rung → the press falls through to the global zen exit
          when: () => map.escAvailable(),
        }
      case 'F':
        // consumed as before, a no-op without a subject (toggleFull
        // guards internally)
        return { ...row, run: () => map.toggleFull(), when: free }
      default: {
        // the detail-context letters — GATED on detailAccepts so `f`
        // (and every letter) falls through to the global grammar when
        // no subject answers it (the F-RE-RULING)
        const key = row.key
        return { ...row, run: (ev) => void map.detailKey(ev), when: () => free() && map.detailAccepts(key) }
      }
    }
  })

  const offs = SPECS.map((spec) =>
    registerKey({
      id: `defects:${spec.key}`,
      key: spec.key,
      scope: 'surface',
      label: spec.label,
      when: spec.when,
      run: spec.run,
    }),
  )
  return () => {
    for (const off of offs) off()
  }
}
