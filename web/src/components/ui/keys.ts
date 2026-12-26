/**
 * THE key registry (add-design-system S-N, DESIGN.md §8.3): ONE owner
 * of the app's keyboard layer. Surfaces register bindings with a
 * scope (global, surface, layer); the registry suppresses single keys
 * while focus is in a text field, routes through the layer stack (the
 * top modal layer's scope wins), detects conflicts in dev, and
 * generates the `?` help sheet so it stops being hand-written.
 *
 * THE GRAMMAR (§8.3, decided): `?` help · `/` focus the surface
 * filter · `f` zen · `g` then a letter to go to a place (`g r`
 * testruns, `g d` defects, `g c` testcases, `g b` boards, `g m`
 * milestones) · `Ctrl/Cmd+K` palette (RESERVED for add-command-
 * palette) · existing surface keys stay (`defects/keymap.ts`
 * registers into it when its zone adopts this). The single-letter tab
 * keys were REJECTED by the owner: `c` and `d` already mean something
 * on surfaces.
 *
 * THE DISPATCH CONTRACT (§7.3): this listener is BUBBLE-phase on
 * `window`, AFTER `ui/layers.ts`'s capture-phase Esc owner. The stack
 * consumes first and marks `preventDefault()` — a binding never fires
 * on a consumed event (`e.defaultPrevented` short-circuits below).
 * When a binding consumes, IT marks `preventDefault()` too: the
 * legacy bubbling handlers (the board's own Esc) read the same flag,
 * so one Esc never does two things.
 *
 * THE FILTER LAW (§7.3, mirrored): a text entry WITH a value consumes
 * the first Esc to clear itself; an empty entry passes the key. All
 * single keys (no modifier) are suppressed while focus is in a text
 * field — typing `f` in the filter types an `f`.
 *
 * ROUTER-FREE BY THE TIER LAW (L5): the global §8.3 grammar is
 * DECLARED here with its help labels, but the actions (zen toggle,
 * help sheet, filter focus, `g`-go) are INJECTED through
 * `installGlobalKeys(actions)` — App.vue wires them (it owns the
 * shell, the help dialog and `useZen`). `f` therefore works app-wide
 * from this slice on, EXCEPT on the routes that still run a legacy
 * surface keymap (THE INTERIM ROUTE GATE, the fix-round amendment to
 * §7.6/§8.3: on the defects and compare routes the surface's OWN
 * keymap owns the keyboard — `f` is mark-fixed on a defect — until
 * S4/S6 adopt the registry; App.vue injects the check through
 * `yieldSurface`, so this file still never reads a route).
 *
 * GLOBAL KEYS YIELD UNDER A MODAL LAYER (the fix-round ruling): a
 * dialog on top owns the keyboard — the global single keys and `g`
 * sequences never fire through an open dialog (they would push
 * `?zen=1` or navigate away, and the afterEach transient close would
 * eat the dialog). The top layer's OWN bindings and Esc stay live.
 */
import { openLayers, type LayerHandle } from '@/components/ui/layers'

export type KeyScope = 'global' | 'surface' | 'layer'

export interface KeyBinding {
  /** stable id (conflict reports, help dedup) */
  id: string
  /** the key as `e.key` spells it ('f', '/', '?', 'Escape', 'k'); a
   *  letter is matched case-SENSITIVELY against the binding ('f' not
   *  'F') and case-INSENSITIVELY for sequence letters. Optional when
   *  `seq` carries the binding (the two-key go sequences). */
  key?: string
  /** requires Ctrl or Cmd (the palette reservation); modifier combos
   *  are never field-suppressed */
  mod?: boolean
  /** a two-key sequence ('g' then 'r'): the FIRST key arms the prefix
   *  window, the second completes. Bindings with `seq` ignore `key`. */
  seq?: readonly [string, string]
  scope: KeyScope
  /** the layer this binding belongs to (scope 'layer'): it wins only
   *  while it is the TOP modal layer */
  layer?: LayerHandle | null
  /** the help line's action text */
  label: string
  /** runtime gate; a false return makes the binding inert (and hides
   *  it from the help sheet) */
  when?: () => boolean
  run: (ev: KeyboardEvent) => void
  /** registered to hold the key: never runs, and the help sheet leaves
   *  it out until it does something (Ctrl/Cmd+K) */
  reserved?: boolean
}

export interface HelpEntry {
  keys: string
  label: string
}
export interface HelpGroup {
  group: string
  entries: HelpEntry[]
}

/** the registry (module scope — the app has ONE keyboard layer) */
const bindings = new Map<string, KeyBinding>()
let installed = false

// ── field suppression (§8.3) ─────────────────────────────────────────

/** true while focus is in a text-entry surface — single keys are the
 *  user's text, not commands */
export function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  if (target.isContentEditable) return true
  if (target instanceof HTMLTextAreaElement) return true
  if (target instanceof HTMLInputElement) {
    return !['checkbox', 'radio', 'button', 'submit', 'file', 'range', 'color', 'image'].includes(target.type)
  }
  return false
}

/** the filter law (§7.3): a text entry WITH a value consumes the
 *  first Esc to clear itself; empty entries pass it on */
function escHeldByTextValue(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  if (target.isContentEditable) return target.textContent !== ''
  if (target instanceof HTMLTextAreaElement) return target.value !== ''
  if (target instanceof HTMLInputElement) return isEditableTarget(target) && target.value !== ''
  return false
}

// ── registration ─────────────────────────────────────────────────────

/**
 * Register a binding; returns its unregister. CONFLICT DETECTION runs
 * in dev only: two live bindings with the same key/seq + modifiers
 * and overlapping scope order (layer bindings conflict only on the
 * same layer) log a warning — the later registration still wins the
 * dispatch (last-registered-first), but the collision is never silent.
 */
export function registerKey(b: KeyBinding): () => void {
  bindings.set(b.id, b)
  if (import.meta.env.DEV) detectConflict(b)
  return () => {
    const cur = bindings.get(b.id)
    if (cur === b) bindings.delete(b.id)
  }
}

function bindingKeys(b: KeyBinding): string {
  if (b.seq) return `${b.seq[0]} ${b.seq[1]}`
  return b.mod ? `Ctrl+${b.key ?? ''}` : (b.key ?? '')
}

/** the help sheet's key SPELL-OUT (the S4 fix round): a shifted
 *  letter binding ('X' matches `e.key` only with Shift held) reads
 *  `Shift+X` — never a bare capital beside its lowercase sibling
 *  (the old hand-written sheet already said Shift+X) */
function helpKeys(b: KeyBinding): string {
  const raw = bindingKeys(b)
  return /^[A-Z]$/.test(raw) ? `Shift+${raw}` : raw
}

function detectConflict(b: KeyBinding): void {
  for (const other of bindings.values()) {
    if (other === b || other.reserved || b.reserved) continue
    if (bindingKeys(other) !== bindingKeys(b)) continue
    if (b.scope === 'layer' && other.scope === 'layer' && other.layer !== b.layer) continue
    if (b.scope !== other.scope) continue
    console.warn(
      `[keys] conflict: '${b.id}' and '${other.id}' both claim '${bindingKeys(b)}' in the ${b.scope} scope`,
    )
  }
}

// ── the dispatch (bubble-phase, after the stack's capture-phase Esc) ─

/** the active bindings in dispatch order: the top modal layer's
 *  bindings first, then surface, then global (§8.3: "the top modal
 *  layer's scope wins") */
function ordered(): KeyBinding[] {
  const layers: KeyBinding[] = []
  const surface: KeyBinding[] = []
  const global: KeyBinding[] = []
  const top = topModalLayer()
  const registered = [...bindings.values()].sort((a, b) => a.id.localeCompare(b.id))
  for (const b of registered) {
    if (b.scope === 'layer') {
      if (top && b.layer === top) layers.push(b)
    } else if (b.scope === 'surface') surface.push(b)
    else global.push(b)
  }
  return [...layers, ...surface, ...global]
}

function topModalLayer(): LayerHandle | null {
  const stack = openLayers()
  for (let i = stack.length - 1; i >= 0; i--) {
    if (stack[i]?.modal) return stack[i] ?? null
  }
  return null
}

// the 'g' prefix window (§8.3's go sequences): 800ms to complete
const SEQ_WINDOW_MS = 800
let pendingPrefix: string | null = null
let seqTimer: ReturnType<typeof setTimeout> | undefined

function armPrefix(key: string): void {
  pendingPrefix = key
  clearTimeout(seqTimer)
  seqTimer = setTimeout(() => {
    pendingPrefix = null
  }, SEQ_WINDOW_MS)
}

function modHeld(ev: KeyboardEvent): boolean {
  return ev.ctrlKey || ev.metaKey
}

function onKeydown(ev: KeyboardEvent): void {
  // the stack (or an earlier consumer) took it, or an input method owns the composition
  if (ev.defaultPrevented || ev.isComposing) return
  if (ev.altKey) return // Alt combos belong to the browser/screen readers
  const inField = isEditableTarget(ev.target)
  // GLOBAL KEYS YIELD UNDER A MODAL LAYER (the fix-round ruling,
  // §7.3/§8.3): a dialog on top owns the keyboard — `f` must not push
  // `?zen=1` through it (afterEach's transient close would then eat
  // the dialog), `g r` must not navigate away. The top layer's OWN
  // bindings still dispatch (they are first in `ordered()`), and Esc
  // passes (the stack's capture-phase owner consumes it under a
  // modal; the zen-exit gate already requires an empty stack).
  const top = topModalLayer()
  const candidates = ordered().filter(
    (b) => !b.reserved && b.when?.() !== false && (!top || b.scope === 'layer' || b.key === 'Escape'),
  )

  // sequence completion: 'g' then a letter (the prefix consumed the
  // first key; a miss CANCELS and never falls through to a single)
  if (pendingPrefix) {
    const prefix = pendingPrefix
    pendingPrefix = null
    clearTimeout(seqTimer)
    if (ev.key !== 'Escape') {
      const seq = candidates.find(
        (b) => b.seq && b.seq[0] === prefix && b.seq[1].toLowerCase() === ev.key.toLowerCase(),
      )
      if (seq) {
        ev.preventDefault()
        seq.run(ev)
        return
      }
    }
    // a miss (or Esc) cancels the sequence; the key itself may still
    // match a single binding below (the prefix was the consumed part)
  }

  // THE PREFIX NEVER DISPATCHES (the go-sequences bug this guards:
  // 'g' armed the window AND ran the first seq binding — 'g' alone
  // went to boards): arming is separate from the single dispatch
  const armsPrefix = !inField && !modHeld(ev) && ev.key.length === 1 && candidates.some((b) => b.seq?.[0] === ev.key)

  const single = candidates.find((b) => {
    if (b.seq) return false // prefix keys only ARM (above)
    if (b.key === undefined) return false
    if (b.mod !== true) return !modHeld(ev) && b.key === ev.key
    return modHeld(ev) && b.key.toLowerCase() === ev.key.toLowerCase()
  })
  if (!single) {
    if (armsPrefix) {
      ev.preventDefault() // the grammar owns the key this window
      armPrefix(ev.key)
    }
    return
  }
  // field suppression (§8.3): single keys are the user's TEXT while
  // editing; modifier combos and Esc pass (Esc follows the filter law)
  if (inField && !single.mod && single.key !== 'Escape') return
  if (single.key === 'Escape' && escHeldByTextValue(ev.target)) return
  ev.preventDefault()
  single.run(ev)
}

/**
 * Install the ONE window keydown listener (bubble phase — the stack's
 * capture-phase Esc owner consumes first). Idempotent; App.vue calls
 * it once at boot.
 */
export function installKeyRegistry(): void {
  if (installed) return
  installed = true
  window.addEventListener('keydown', onKeydown)
}

/** test/dev hook: the live bindings (a copy) */
export function registeredKeys(): readonly KeyBinding[] {
  return [...bindings.values()]
}

/** test hook: drop every registered binding (the window listener
 *  stays — it is the app's ONE keyboard layer; tests re-register) */
export function __clearRegisteredKeys(): void {
  bindings.clear()
  pendingPrefix = null
  clearTimeout(seqTimer)
}

// ── the generated `?` help (§8.3) ────────────────────────────────────

/**
 * The help sheet's data, GENERATED from the live registry (§8.3:
 * "generates the `?` help sheet, so KeyboardHelp stops being
 * hand-written"). Groups: the top layer's bindings (when a modal
 * layer is open), the surface, then the global grammar + the go
 * sequences. It lists only keys that do something: a binding whose
 * `when` answers false and a reserved one are left out.
 */
export function keyHelp(): HelpGroup[] {
  const top = topModalLayer()
  const active = [...bindings.values()].filter((b) => !b.reserved && b.when?.() !== false)
  // THE TAKEN-KEY LAW (the S4 fix round): a key a live surface or
  // top-layer binding owns is TAKEN — the global grammar's same-key
  // entry would describe an action the key does not do there (with a
  // defect open, `f` marks it fixed; listing `f Zen` under Everywhere
  // would be the lie the interim gate's own comment warns about). The
  // surface wins the sheet the way it wins the dispatch
  const taken = new Set(
    active
      .filter((b) => b.scope === 'surface' || (top !== null && b.scope === 'layer' && b.layer === top))
      .map(bindingKeys),
  )
  const group = (name: string, list: KeyBinding[]): HelpGroup | null => {
    const seen = new Set<string>()
    const entries = list
      .filter((b) => {
        const k = bindingKeys(b)
        if (seen.has(k)) return false
        seen.add(k)
        return true
      })
      .sort((a, b) => bindingKeys(a).localeCompare(bindingKeys(b)))
      .map((b) => ({ keys: helpKeys(b), label: b.label }))
    return entries.length ? { group: name, entries } : null
  }
  const layerBindings = active.filter((b) => b.scope === 'layer' && b.layer === top)
  const surface = active.filter((b) => b.scope === 'surface')
  const global = active.filter((b) => b.scope === 'global' && !taken.has(bindingKeys(b)))
  return [
    ...(top && layerBindings.length ? [group('In this dialog', layerBindings)]! : []),
    ...[group('On this page', surface)]!,
    ...[group('Everywhere', global)]!,
  ].filter((g): g is HelpGroup => g !== null)
}

// ── the §8.3 global grammar (actions injected — see the header) ──────

/** the `g` go-to places, in grammar order */
export type GoPlace = 'testruns' | 'defects' | 'testcases' | 'boards' | 'milestones'

export const GO_KEYS: Readonly<Record<GoPlace, string>> = {
  testruns: 'r',
  defects: 'd',
  testcases: 'c',
  boards: 'b',
  milestones: 'm',
}

/** the help sheet's place names (the URL segment ≠ the label) */
export const GO_LABELS: Readonly<Record<GoPlace, string>> = {
  testruns: 'test runs',
  defects: 'defects',
  testcases: 'test cases',
  boards: 'dashboards',
  milestones: 'milestones',
}

export interface GlobalKeyActions {
  /** `?` — open the generated help sheet (App.vue's TorDialog) */
  help: () => void
  /** `/` — focus the surface filter */
  filter: () => void
  /** `f` — toggle zen (§7.6; suppressed in text fields) */
  zen: () => void
  /** Esc's zen exit gate: true when zen is active AND no layer is
   *  open above it (§7.6: "Esc when no layer is open above it") */
  zenEsc: () => boolean
  /** `g <letter>` — go to a place */
  goTo: (place: GoPlace) => void
  /** THE INTERIM ROUTE GATE (the fix-round amendment, §7.6/§8.3):
   *  true while the surface's OWN pre-registry keymap owns the
   *  keyboard — the defects and compare routes, whose legacy window
   *  listeners bind the same letters (`f` is MARK-FIXED on a defect
   *  detail — §7.6's old "f is free" claim was wrong; `/` focuses
   *  the compare filter; the `g` letters are compare verbs). While
   *  true the global single-key + g-sequence bindings are inert (and
   *  hidden from the help sheet) until those zones adopt the registry
   *  (S4/S6); App.vue injects the route check so this file stays
   *  router-free. */
  yieldSurface?: () => boolean
}

/**
 * Register the §8.3 GLOBAL grammar with injected actions. THE `f`
 * ZEN BINDING LIVES HERE (§7.6's enter rule, §8.3's grammar) — App.vue
 * injects `useZen().toggle()`; this file stays router-free (L5). The
 * Esc zen exit is registered here too (§7.6's exit rule) behind the
 * `zenEsc` gate: the stack's capture-phase owner consumes every Esc
 * while a layer is open, so this binding only ever sees the
 * stack-empty case. Returns unregister (tests).
 */
export function installGlobalKeys(actions: GlobalKeyActions): () => void {
  const offs: Array<() => void> = []
  const add = (b: KeyBinding) => offs.push(registerKey(b))
  // the interim route gate rides `when` (§7.6's corrected f-claim): on
  // a legacy-keymap surface the binding is inert AND hidden from the
  // generated help — listing `f zen` where `f` marks a defect fixed
  // would be a lie
  const free = () => actions.yieldSurface?.() !== true
  add({
    id: 'tor:help',
    key: '?',
    scope: 'global',
    label: 'Keyboard help',
    when: free,
    run: () => actions.help(),
  })
  add({
    id: 'tor:filter',
    key: '/',
    scope: 'global',
    label: 'Focus the filter',
    when: free,
    run: () => actions.filter(),
  })
  add({
    id: 'tor:zen',
    key: 'f',
    scope: 'global',
    label: 'Zen (hide app chrome)',
    when: free,
    run: () => actions.zen(),
  })
  add({
    id: 'tor:zen-esc',
    key: 'Escape',
    scope: 'global',
    label: 'Exit zen',
    when: () => actions.zenEsc(),
    run: () => actions.zen(),
  })
  for (const [place, letter] of Object.entries(GO_KEYS) as Array<[GoPlace, string]>) {
    add({
      id: `tor:go-${place}`,
      seq: ['g', letter],
      scope: 'global',
      label: `Go to ${GO_LABELS[place]}`,
      when: free,
      run: () => actions.goTo(place),
    })
  }
  add({
    id: 'tor:palette',
    key: 'k',
    mod: true,
    scope: 'global',
    reserved: true,
    label: 'Command palette',
    run: () => {},
  })
  return () => {
    for (const off of offs) off()
  }
}
