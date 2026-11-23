/**
 * The ONE defects keymap (ux-overhaul major #10, the keymap half —
 * lane D): DefectsView and DefectView each used to install their own
 * window keydown listener, so a key could fire twice (`g m` opened the
 * Mutes lane AND the merge) and letters kept firing under open strips
 * and dialogs. This module is the single source of truth for every
 * window-level key on the defects surface:
 *
 *   - DEFECTS_KEYMAP is the declarative map. KeyboardHelp renders it
 *     verbatim, so the cheat sheet can never drift from the handler
 *     (the feature-check law: the sheet lists exactly what works).
 *   - runDefectsKeymap is the ONE dispatcher. DefectsView installs it
 *     as the only window listener; DefectView answers its
 *     subject-context letters THROUGH it (detailKey), never with a
 *     listener of its own.
 *
 * What deliberately stays OUT of this map: element-scoped control keys
 * (the sort menu's arrow roving, a strip's own Esc, the tablist's
 * arrows, the split's arrow steps, everything typed into an input).
 * Those belong to their controls; the app map yields to them.
 *
 * The ratified ladder (DETAIL V2 F2): Esc closes, in order, the help
 * sheet, then the lane's open things (its strips and menus), then the
 * open view's own things (the escClose contract: composer, strips,
 * notices, disclosure menus), then full width, then the detail.
 *
 * The occurrence keys ([ ] o b) stay REGISTERED but inert until the
 * S3 surfaces mount: no toast, no preventDefault, nothing — and they
 * are not on the sheet. `c` went LIVE with V3-A (DESIGN-DETAIL-V3
 * §1.3): the row verbs left the 36px rows, so the keyboard confirms
 * the focused suggestion (a tiered row opens its detail with the
 * strip armed — the consequence is always stated first). The g-prefix
 * lane keys retired with the lanes (owner ruling 2 / U1) and stay
 * retired.
 */

/** every handler the map needs; the shell wires them, the view and the
 *  lane answer through their exposed methods */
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
  // the subject-context letters, answered by the open DefectView
  detailKey(e: KeyboardEvent): boolean
  /** ANY overlay open (help sheet, lane strips and menus, the view's
   *  strips/composer/notices/menus, an inline ConsequenceStrip)? While
   *  one is, the map yields — only '?' and Esc stay live (they close
   *  overlays). This is the overlay guard, the escClose contract's
   *  other half. */
  overlayOpen(): boolean
}

/** the declarative map — KeyboardHelp's sections, verbatim */
export const DEFECTS_KEYMAP: readonly { title: string; rows: readonly [keys: string, what: string][] }[] = [
  {
    title: 'Registry',
    rows: [
      ['j / k', 'move to the next / previous row'],
      ['Enter', 'open the row under the cursor'],
      ['x', 'select the row under the cursor'],
      ['Shift+X', 'select the range to the cursor'],
      ['c', 'confirm the suggestion under the cursor'],
      ['/', 'focus the search box'],
    ],
  },
  {
    title: 'Detail',
    rows: [
      ['a', 'acknowledge'],
      ['f', 'mark fixed'],
      ['v', 'close as fixed'],
      ['i', 'close as not a defect (opens the strip)'],
      ['m', 'merge'],
      ['s', 'open the Signature tab'],
      ['e', 'open Signature with the editor focused'],
      ['r', 'rename'],
      ['Shift+C', 'pick what to compare'],
      ['Shift+F', 'toggle full width'],
      ['Esc', 'close the help sheet, then the open strip, then full width, then the detail'],
    ],
  },
  {
    title: 'Everywhere',
    rows: [
      ['z', 'undo the pending action'],
      ['?', 'this cheat sheet'],
    ],
  },
]

/** keys stay inert while focus sits in an editable control */
export function inEditable(t: EventTarget | null): boolean {
  return (
    t instanceof HTMLElement &&
    (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable)
  )
}

/** Enter's grid meaning yields to the control the focus sits on: a
 *  focused button/link/tab/summary activates itself (the browser's
 *  native Enter), never the cursor row. Letter keys keep their grid
 *  meaning from buttons — j/k must keep moving after focusing a row. */
export function onInteractiveTarget(t: EventTarget | null): boolean {
  return (
    t instanceof HTMLElement &&
    t.closest('button, a[href], [role="button"], [role="tab"], select, summary') !== null
  )
}

/**
 * The ONE dispatcher. Consumes (preventDefault) exactly where the
 * ratified map says the app acted; browser/OS combos (Ctrl+F find,
 * Ctrl+Z the browser's undo, Ctrl+C/V copy) pass through untouched —
 * Shift stays live, since '?' and Shift+X ride it.
 */
export function runDefectsKeymap(e: KeyboardEvent, map: DefectsKeymap): void {
  // THE DISPATCH CONTRACT (§7.3, the fix-round belt+suspenders): an
  // event another owner already consumed (the key registry's window
  // listener runs FIRST — App mounts before the async route component)
  // never reaches the surface's verbs — one key, one action
  if (e.defaultPrevented) return
  if (inEditable(e.target)) return
  if (e.ctrlKey || e.metaKey || e.altKey) return
  const k = e.key
  // '?' and Esc stay live under overlays: they close them
  if (k === '?') {
    map.toggleHelp()
    e.preventDefault()
    return
  }
  if (k === 'Escape') {
    if (map.escape()) e.preventDefault()
    return
  }
  // THE OVERLAY GUARD: while a strip, composer, dialog, menu or the
  // error surface is open, the map yields
  if (map.overlayOpen()) return
  switch (k) {
    // the occurrence keys ([ ] o b): registered but inert until S3
    // mounts their surfaces — no preventDefault, nothing
    case '[':
    case ']':
    case 'o':
    case 'b':
      return
    case 'c':
      // V3-A: the row verbs left the rows, the keyboard carries the
      // confirm (a tiered row still opens its strip first)
      map.confirmCursorRow()
      e.preventDefault()
      return
    case 'j':
      map.moveCursor(1)
      e.preventDefault()
      return
    case 'k':
      map.moveCursor(-1)
      e.preventDefault()
      return
    case 'Enter':
      if (onInteractiveTarget(e.target)) return // the control's own activation wins
      map.openCursorRow()
      e.preventDefault()
      return
    case 'x':
      map.toggleCursorSelect(false)
      e.preventDefault()
      return
    case 'X':
      map.toggleCursorSelect(true)
      e.preventDefault()
      return
    case '/':
      map.focusSearch()
      e.preventDefault()
      return
    case 'F':
      map.toggleFull()
      e.preventDefault()
      return
    case 'z':
      map.undo()
      e.preventDefault()
      return
    default:
      // the detail-context letters (a/f/v/i/m/e/s/r and Shift+C's
      // picker) route to the ONE open view; when no subject can act,
      // the press falls through
      if (map.detailKey(e)) e.preventDefault()
  }
}
