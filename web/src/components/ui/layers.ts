/**
 * THE layer stack (add-design-system S2, DESIGN.md §7.3): the single
 * owner of Esc, per-layer containers, the inert set, focus on
 * open/return, and the traversal API the router binding reads.
 *
 * ROUTER-FREE BY LAW (§2.1, review M4): this module never imports
 * vue-router and never reads route state. `composables/
 * useLayerRouter.ts` (installed from main.ts) is the only binder; it
 * calls `closeTopForTraversal()` / `closeTransient()` /
 * `setSettling()` here. That is what keeps `ui/` importable from any
 * tier without dragging the router in (the L5 allowlist).
 *
 * THE CONTRACTS THIS MODULE OWNS (each pinned in web/tests/ui/):
 *  - Esc: ONE capture-phase window keydown listener closes the TOP
 *    layer only and **calls `preventDefault()` when it consumes**
 *    (round-4 review): the real board's own bubbling keydown handler
 *    checks `e.defaultPrevented`, and without the mark one Esc both
 *    exits the layer and fires the board's `exitBare()` — two racing
 *    `router.replace`s, the second dropping `nav` and `tv`.
 *    Exception (the filter law, NARROWED to the opt-in — the ds
 *    follow-up of 2026-11-26): a text entry WITH a value that wears
 *    `data-tor-esc-self` handles its own first Esc (TorInput clears
 *    itself; TorCodeEditor steps focus out) and the stack leaves that
 *    Esc alone. Every other target — a raw input, any contenteditable
 *    without the opt-in, a button — passes the Esc to the stack: the
 *    old blanket exception assumed the field clears itself, and in
 *    every filled raw field of every dialog Esc did nothing at all.
 *  - Containers: every layer gets its own `<div data-tor-layer="<id>"
 *    data-tor-modal="0|1">` appended to `body`. Wrappers pass it to
 *    Naive as `:to`; `lib/clipboard.ts` finds it for the fallback
 *    textarea (the S1 anchor rule — a DOM convention, not an import).
 *  - The inert set: while a modal layer is open, EVERY body child
 *    except the TOP modal layer's container, the containers of
 *    non-modal layers stacked above it, and the two shell outlets
 *    (`#tor-toasts`, `#tor-live`) is `inert` — including `#app` and
 *    lower modal layers (nested dialogs make the first one inert;
 *    closing the top recomputes and gives it back). Recomputed on
 *    every push and pop, never toggled per component.
 *  - Focus: on open the layer's container receives focus (read layers
 *    focus their heading; peek hover previews pass `focusOnOpen:
 *    false` — §7.3's "previews do not move focus"); on close focus
 *    returns to the opener if it is still in the DOM.
 *    THE LANDING ON OPEN IS TWO STEPS (fix-popover-engine-retake, item 3):
 *    the stack lands the CONTAINER in the push itself, before the owner's
 *    content exists in it (the push makes `#app` inert, and a focus left
 *    on an inert element would fall to the body, outside every layer); an
 *    owner whose keys ride an element below the container lands its own on
 *    its first tick after its content mounts (TorDialog and TorFullscreen
 *    on their panels, TorSheet on its frame, the popover engine on its
 *    panel). A layer whose focus stays on its container is a finding of
 *    ITS OWNER, never of the stack.
 *  - Dirty: a layer may declare `dirty()`. Esc/Back/Forward on a dirty
 *    layer asks (the layer's own inline "Discard changes?" UI via
 *    `onDirtyAsk`) and never closes silently. The ask remembers whether
 *    a traversal is OWED (`dirtyAskReplayOwed`): a Back over a dirty
 *    URL-backed layer or a blocked Forward closes THROUGH the replay,
 *    so the owner's Discard must not navigate on its own; an Esc, a
 *    backdrop tap, a blocked push or a Back over a non-URL layer owes
 *    nothing, and the owner closes the layer itself. ONLY a traversal's
 *    block sets that flag: Esc re-shows an ask and never changes what it
 *    owes (the fix round's P1 — an Esc over a Back's ask used to un-owe
 *    it, and the Discard then closed twice: the host's close AND the
 *    replay). An IME's Esc (key "Escape", `isComposing`) is the IME's:
 *    it ends a composition and is never consumed, never a close, never
 *    an ask. While a dirty-capable layer is open on the tab's FIRST
 *    entry (`history.state.back == null` — the §7.3 first-entry limit),
 *    a `beforeunload` handler is armed: Back would leave the page and no
 *    guard can intercept that (the browser's own prompt is allowed).
 *
 * SIBLINGS REPLACE, CHILDREN NEST (§3.4): every layer records its
 * `parent` (the layer its opener sits in). Opening a popover closes
 * any open SIBLING (`closeSiblings` — TorPopover calls it on open);
 * popping a layer force-closes its descendants first (their DOM dies
 * with the parent's container anyway).
 *
 * THE SHELL OUTLETS (§7.3 containment M3c): `#tor-toasts` (the
 * ToastStack teleport) and `#tor-live` (the polite live region
 * `TorCopyButton` and friends announce into) are direct body children
 * this module owns the existence of and NEVER marks inert — a
 * "Copied" or "Saved" from inside a dialog must reach the reader.
 */

export type LayerHandle = {
  /** stable id: the `data-tor-layer` value and the debug name */
  readonly id: string
  /** the layer's own body container (`[data-tor-layer]`) */
  readonly root: HTMLElement
  readonly modal: boolean
  /** URL-backed layers close through the navigation itself; Back
   *  never intercepts them and they are never transient-closed */
  readonly urlBacked: boolean
  /** the layer this one was opened FROM (siblings replace, children
   *  nest) — null for root layers */
  readonly parent: LayerHandle | null
  /** manual close by the OWNER (the popover's own close path: run the
   *  leave transition, then `popLayer`). The stack calls the same
   *  routine through the options' `close`. */
  close: () => void
  /** set once the layer has left the stack (idempotent pop guard) */
  readonly closed: boolean
}

export interface LayerOptions {
  /** stable id (debugging, `data-tor-layer`); generated when omitted */
  id?: string
  /** ordering weight for future tiers (reserved; default 0) */
  tier?: number
  /** modal layers drive the inert set; popovers/menus/peeks are not */
  modal?: boolean
  /** see LayerHandle.urlBacked */
  urlBacked?: boolean
  /** the element focus returns to on close; defaults to
   *  `document.activeElement` at push time */
  opener?: HTMLElement | null
  /** the layer the opener sits in (`layerOf(opener)` from TorPopover) */
  parent?: LayerHandle | null
  /** non-empty ⇒ the layer asks before any close (§7.3 dirty guard) */
  dirty?: () => boolean
  /** the layer shows its inline "Discard changes?" ask (never closes
   *  silently, never the browser's native confirm) */
  onDirtyAsk?: () => void
  /** when true, onEsc returns early without preventDefault or close
   *  while dirty?.() is false, leaving Escape unconsumed for page-level
   *  controls (e.g. DashboardBoardView's board-draft layer); default false */
  escOnlyWhenDirty?: boolean
  /** the stack's close entry: Esc top layer, a Back traversal
   *  (`closeTopForTraversal`), a route change (`closeTransient`) all
   *  arrive here. The owner runs its leave transition and calls
   *  `popLayer` when done. */
  close: () => void
  /** move focus into the layer on open (peek hover previews pass
   *  false — §7.3 "previews do not move focus"); default: modal layers
   *  focus, non-modal do not until pinned. The FIRST step of the landing
   *  (the container, in the push); the owner's own landing on its tick is
   *  the second (the header) */
  focusOnOpen?: boolean
  /** the body container's geometry: `flow` (default — a zero-flow
   *  positioned box; popovers and fixed-position engines) or
   *  `viewport` (a fixed inset-0 pointer-transparent box whose
   *  children re-enable pointer events — required by NDrawer, whose
   *  container is `position: absolute; inset: 0` and only fills the
   *  viewport against a full-size positioned ancestor; S-N) */
  container?: 'flow' | 'viewport'
}

interface LayerEntry extends LayerHandle {
  id: string
  root: HTMLElement
  modal: boolean
  urlBacked: boolean
  parent: LayerEntry | null
  tier: number
  opener: HTMLElement | null
  dirty?: () => boolean
  onDirtyAsk?: () => void
  escOnlyWhenDirty: boolean
  focusOnOpen: boolean
  closed: boolean
  /** a STACK-initiated close is mid-flight (the owner's leave fade
   *  runs before its popLayer): a later traversal skips the entry —
   *  the double-Back race closes two layers, not one + a swallowed
   *  no-op (§7.3's settle window; S-N) */
  closeRequested?: boolean
  /** the options' close routine, hoisted onto the handle (LayerHandle.close) */
  close: () => void
}

/** the stack, bottom → top */
const stack: LayerEntry[] = []
let nextLayerId = 1
let escInstalled = false
let beforeunloadArmed = false
let settling = false

type ChangeFn = () => void
const changeFns = new Set<ChangeFn>()

function fireChange(): void {
  for (const fn of changeFns) fn()
}

// ── the shell outlets ─────────────────────────────────────────────────

export interface ShellOutlets {
  toasts: HTMLElement
  live: HTMLElement
}

/** `#tor-toasts` and `#tor-live`, created on demand as direct body
 *  children (idempotent — App's ToastStack, TorCopyButton and
 *  installLayers all may call this first). The live region is the ONE
 *  polite announce target (`role="status" aria-live="polite"`). */
export function ensureShellOutlets(): ShellOutlets {
  let toasts = document.querySelector<HTMLElement>('#tor-toasts')
  if (!toasts) {
    toasts = document.createElement('div')
    toasts.id = 'tor-toasts'
    document.body.append(toasts)
  }
  let live = document.querySelector<HTMLElement>('#tor-live')
  if (!live) {
    live = document.createElement('div')
    live.id = 'tor-live'
    live.className = 'tor-sr'
    live.setAttribute('role', 'status')
    live.setAttribute('aria-live', 'polite')
    document.body.append(live)
  }
  return { toasts, live }
}

/** Announce into `#tor-live` (polite). The content node is REPLACED,
 *  not mutated, so two identical announcements in a row both fire. */
export function announce(text: string): void {
  const { live } = ensureShellOutlets()
  const span = document.createElement('span')
  span.textContent = text
  live.replaceChildren(span)
}

// ── the stack ─────────────────────────────────────────────────────────

/** the opener default: the explicit argument, else the focused
 *  element at push time (§7.3's opener) */
function defaultOpener(explicit?: HTMLElement | null): HTMLElement | null {
  if (explicit !== undefined) return explicit
  return document.activeElement instanceof HTMLElement ? document.activeElement : null
}

function makeContainer(id: string, modal: boolean, depth: number, viewport: boolean): HTMLElement {
  const root = document.createElement('div')
  root.dataset.torLayer = id
  root.dataset.torModal = modal ? '1' : '0'
  // a positioned, z-indexed no-flow box: the container itself stacks
  // as ONE unit above #app (children keep their own fixed positioning
  // and z-index INSIDE this stacking context). z-index steps by 10 so
  // a nested layer always sits above its parent; toasts outrank every
  // layer by an order of magnitude (ToastStack's own z-index).
  //
  // VIEWPORT mode (S-N): a fixed inset-0 pointer-transparent box for
  // engines whose internals are `absolute; inset: 0` (NDrawer's
  // container — a zero-flow box would collapse it to 0×0, found live
  // by the ds-nav-order journey). The container never intercepts
  // pointers itself; the injected rule below gives direct children
  // their events back (NDrawer does the same on its own container).
  if (viewport) {
    root.dataset.torViewport = ''
    root.style.position = 'fixed'
    root.style.inset = '0'
    root.style.pointerEvents = 'none'
  } else {
    root.style.position = 'relative'
  }
  root.style.zIndex = String(1000 + depth * 10)
  document.body.append(root)
  ensureLayerCss()
  return root
}

/** the ONE injected rule the viewport containers need (idempotent):
 *  children of a pointer-transparent layer box get their events back */
let layerCssInstalled = false
function ensureLayerCss(): void {
  if (layerCssInstalled) return
  layerCssInstalled = true
  const style = document.createElement('style')
  style.id = 'tor-layer-css'
  style.textContent = '[data-tor-viewport] > * { pointer-events: auto; }'
  document.head.append(style)
}

/** Push a layer. Creates its body container, registers the entry,
 *  recomputes the inert set, moves focus when asked, and arms the
 *  first-entry `beforeunload` when a dirty-capable layer opens on a
 *  tab with no in-app back entry. */
export function pushLayer(opts: LayerOptions): LayerHandle {
  const id = opts.id ?? `layer-${nextLayerId++}`
  const modal = opts.modal ?? false
  const entry: LayerEntry = {
    id,
    root: makeContainer(id, modal, stack.length, (opts.container ?? 'flow') === 'viewport'),
    modal,
    urlBacked: opts.urlBacked ?? false,
    parent: (opts.parent as LayerEntry | null | undefined) ?? null,
    tier: opts.tier ?? 0,
    opener: defaultOpener(opts.opener),
    dirty: opts.dirty,
    onDirtyAsk: opts.onDirtyAsk,
    escOnlyWhenDirty: opts.escOnlyWhenDirty ?? false,
    focusOnOpen: opts.focusOnOpen ?? modal,
    closed: false,
    closeRequested: false,
    close: opts.close,
  }
  stack.push(entry)
  installEscListener()
  refreshBeforeunload()
  recomputeInert()
  if (entry.focusOnOpen) {
    entry.root.tabIndex = -1
    entry.root.focus()
  }
  fireChange()
  const handle: LayerHandle = entry
  return handle
}

/** Remove a layer (idempotent). Descendants are force-closed first —
 *  synchronously, without their close callbacks; their containers go
 *  at once (children-nest, §3.4). The owner calls this at the end of
 *  its leave transition; focus returns to the opener if the layer held
 *  it. */
export function popLayer(handle: LayerHandle): void {
  popInternal(handle as LayerEntry, true)
}

/** Pop a layer whose surface still has an EXIT to play (the fix round's
 *  P2-3, the TorSheet exit): the entry leaves the stack AT ONCE — inert
 *  lifts, focus returns, Esc is free, the discard hook fires, exactly as
 *  `popLayer` — but the layer's body container STAYS mounted until the
 *  owner calls the returned `release()`. An exit that runs inside a
 *  detached container is an exit nobody sees (the landing's second-open
 *  fix parked the sheet's container on the popped root, and the sheet's
 *  slide-out vanished with it). Descendants still go at once. Returns
 *  null when the handle was already closed; `release` is idempotent,
 *  and the owner MUST call it (after its transition, or a cap timer). */
export function popLayerKeepingRoot(handle: LayerHandle): (() => void) | null {
  const entry = handle as LayerEntry
  if (entry.closed) return null
  const inStack = popInternal(entry, false)
  let pending = inStack
  if (!inStack) entry.root.remove()
  return () => {
    if (!pending) return
    pending = false
    entry.root.remove()
  }
}

/** the pop itself; `removeRoot` false leaves the popped entry's own
 *  container mounted (popLayerKeepingRoot) */
function popInternal(entry: LayerEntry, removeRoot: boolean): boolean {
  if (entry.closed) return false
  const idx = stack.indexOf(entry)
  if (idx !== -1) {
    // descendants first, bottom-up order irrelevant (their containers
    // are all about to die with the parent's)
    for (let i = stack.length - 1; i >= idx; i--) {
      const e = stack[i]
      if (!e || e === entry || e.parent == null) continue
      // walk up: is this entry a descendant of the popped layer?
      let p: LayerEntry | null = e.parent
      let desc = false
      while (p) {
        if (p === entry) {
          desc = true
          break
        }
        p = p.parent
      }
      if (desc) {
        e.closed = true
        stack.splice(i, 1)
        e.root.remove()
        // a force-closed descendant's ask dies with it (the fix round's
        // P2-4): the entry is gone, so it may no longer be "the asked
        // one" — a stale askedEntry answered for a dead layer (a late
        // Keep on it reached the keep hook, which clears whatever
        // traversal is blocked RIGHT NOW)
        if (askedEntry === e) resetAsked()
      }
    }
    const hadFocus = entry.root.contains(document.activeElement)
    entry.closed = true
    stack.splice(stack.indexOf(entry), 1)
    if (removeRoot) entry.root.remove()
    refreshBeforeunload()
    // INERT LIFTS BEFORE FOCUS RETURNS (the S5 GUI's final UX check,
    // 2026-11-26): `opener.focus()` ran while #app was still inert, so
    // the browser refused it and focus fell to <body> — after EVERY
    // modal close, for every layer whose opener lives in #app. jsdom
    // has no inert, which is why the pins never saw it. Lift inert
    // first, then return focus; the openers are in #app by construction.
    recomputeInert()
    if (hadFocus || document.activeElement === document.body) {
      const opener = entry.opener
      if (opener && opener.isConnected) opener.focus()
    }
    // a layer that closed while its dirty ask was showing owes the
    // §7.3 replay (the "Discard" path); fire it AFTER the stack settles
    fireDiscardIfAsked(entry)
  } else {
    entry.closed = true
  }
  if (stack.length === 0) uninstallEscListener()
  fireChange()
  return idx !== -1
}

/** the open stack, top last (a read-only view for tests/devtools) */
export function openLayers(): readonly LayerHandle[] {
  return stack
}

/** the innermost open layer whose container contains `el` (the
 *  popover's parent lookup: a popover opened inside a modal layer is
 *  that layer's child, §7.3 M3a) */
export function layerOf(el: Element | null | undefined): LayerHandle | null {
  if (!el) return null
  let best: LayerEntry | null = null
  let bestIdx = -1
  for (const entry of stack) {
    if (entry.root.contains(el)) {
      const idx = stack.indexOf(entry)
      if (!best || idx > bestIdx) {
        best = entry
        bestIdx = idx
      }
    }
  }
  return best
}

/** the top layer's container — Naive's `:to` target for surfaces that
 *  belong to the top layer (§7.3: `activeLayerRoot()`). */
export function activeLayerRoot(): HTMLElement | null {
  const top = stack.at(-1)
  return top ? top.root : null
}

/** true while at least one modal layer is open (ToastStack's
 *  `tabindex="-1"`-while-modal flip reads this) */
export function hasModalLayer(): boolean {
  return stack.some((e) => e.modal && !e.closed)
}

/** the topmost dirty entry, or null (internal — the public wrapper
 *  below keeps the readonly handle shape) */
function topDirtyEntry(): LayerEntry | null {
  for (let i = stack.length - 1; i >= 0; i--) {
    const e = stack[i]
    if (e?.dirty?.()) return e
  }
  return null
}

/** the topmost dirty layer, or null (the router binding's block) */
export function topDirtyLayer(): LayerHandle | null {
  return topDirtyEntry()
}

// ── the dirty-ask resolution (S-N, §7.3's replay rule) ───────────────

/** the layer whose inline "Discard changes?" ask is showing, and the
 *  hooks fired when it resolves (§7.3: on "Discard" the layer closes
 *  and the app replays the blocked traversal — the binding's
 *  `replayBlockedTraversal`, injected here by App.vue so ui/ stays
 *  router-free; on "Keep editing" the ask is DECLINED, the traversal
 *  stays cancelled — and the keep hook (the fix round) clears the
 *  binding's outstanding blocked delta, so nothing replays it later). */
let askedEntry: LayerEntry | null = null
/** does the showing ask OWE a traversal replay? Set where the stack
 *  learns it: a Back over a dirty URL-BACKED layer (§7.3: "the
 *  traversal itself is what closes it") and a blocked Forward owe one;
 *  Esc, the owner's own backdrop/✕ ask, a blocked push and a Back over
 *  a non-URL layer owe nothing (the Discard IS the close). The owner's
 *  Discard reads it through `dirtyAskReplayOwed` BEFORE it acts: owed
 *  means popLayer fires the replay and the owner must not navigate;
 *  not owed means the owner closes the layer through its own host. */
let askedReplayOwed = false
let dirtyDiscardHook: (() => void) | null = null
let dirtyKeepHook: (() => void) | null = null

/** install the discard hook (App.vue wires it to the router binding's
 *  replay rule; one-shot per ask — a replay with nothing blocked is a
 *  no-op on the binding's side) */
export function setDirtyDiscardHook(fn: (() => void) | null): void {
  dirtyDiscardHook = fn
}

/** is a discard hook wired? (The fix round's P2-6 ruling — the fallback
 *  wins.) An owed Discard pops the layer and lets `popLayer` fire the
 *  hook, which replays the traversal and — through the route — tells the
 *  host to close. With NO hook (a standalone host, a harness that never
 *  ran App.vue's wiring) nothing would ever tell it: the sheet would be
 *  out of the stack and still `open`, with no layer — no Esc, no inert.
 *  Such a host must be told through its own close instead, like any
 *  un-owed Discard; an owner reads this before it trusts the replay. */
export function dirtyDiscardHookInstalled(): boolean {
  return dirtyDiscardHook !== null
}

/** install the keep hook (App.vue wires it to the binding's
 *  clearBlockedTraversal: "Keep editing" declines the ask, and the
 *  blocked traversal it answered is no longer owed) */
export function setDirtyKeepHook(fn: (() => void) | null): void {
  dirtyKeepHook = fn
}

/** answer the showing ask: 'keep' declines it (nothing owed — the
 *  traversal stays cancelled, the keep hook clears any outstanding
 *  blocked delta, and the layer stays open); 'discard' arms the
 *  close-replay for an ask the TRAVERSAL armed. A discard answering
 *  an ask the traversal never armed (the owner's own ✕ flow shows the
 *  same inline ask WITHOUT marking the entry) adopts NOTHING (the
 *  fix-round ruling: a ✕-initiated Discard never arms a replay — the
 *  old adoption fired a long-dead traversal's delta on close). */
export function resolveDirtyAsk(layer: LayerHandle, answer: 'keep' | 'discard'): void {
  if (askedEntry !== (layer as LayerEntry)) return
  if (answer === 'keep') {
    askedEntry = null
    askedReplayOwed = false
    dirtyKeepHook?.()
  }
}

/** is THIS layer's dirty ask traversal-armed right now? The discard
 *  path asks before popping: armed means popLayer will fire the
 *  replay (go(delta) once settled) and the owner must NOT push its
 *  own fallback navigation — a push racing the replay mints an entry
 *  and eats the Back slot (§7.3's never-a-push law, the S6b review's
 *  finding). Not armed (the ✕-style ask never marks) means the plain
 *  pop and the owner's own route fallback. */
export function dirtyAskArmed(layer: LayerHandle): boolean {
  return askedEntry === (layer as LayerEntry)
}

/** does THIS layer's showing ask owe the traversal replay? (The
 *  precise probe the URL-backed owners read on Discard — TorSheet.
 *  `dirtyAskArmed` only says an ask is showing for the layer: Esc and
 *  the traversal both mark it, but only the traversal's mark carries
 *  a replay. A URL-backed owner that closed through the replay on a
 *  bare "armed" would wait for a go(delta) that never comes, and one
 *  that emitted its own close on an owed ask would race the replay
 *  with a second navigation.) */
export function dirtyAskReplayOwed(layer: LayerHandle): boolean {
  return askedEntry === (layer as LayerEntry) && askedReplayOwed
}

function markAsked(entry: LayerEntry, replayOwed = false): void {
  askedEntry = entry
  askedReplayOwed = replayOwed
}

function resetAsked(): void {
  askedEntry = null
  askedReplayOwed = false
}

function fireDiscardIfAsked(entry: LayerEntry): void {
  if (askedEntry !== entry) return
  resetAsked()
  dirtyDiscardHook?.()
}

/** Ask the topmost dirty layer (its inline "Discard changes?" UI via
 *  `onDirtyAsk` — never a native confirm). True when a layer was asked;
 *  the router binding cancels the traversal either way so the ask can
 *  be answered before anything moves. `replayOwed` is the caller's own
 *  declaration and is taken LITERALLY, ask or re-ask: the Forward branch
 *  passes true (its Discard replays, the blocked delta is what closes
 *  the layer), the push branch passes nothing — and the binding records
 *  no delta for a push, so an ask it re-shows must say "owes nothing"
 *  again. (No idempotency guard here, on purpose: the two records — this
 *  flag and the binding's blocked delta — are written together, and a
 *  preserved "owed" over a dropped delta is a URL-backed owner popping
 *  its layer for a replay that never comes. Esc is the one re-ask that
 *  owes the guard, in `onEsc`: it blocks no traversal, so it changes
 *  nothing.) */
export function askTopDirtyLayer(replayOwed = false): boolean {
  const top = topDirtyEntry()
  if (!top) return false
  markAsked(top, replayOwed)
  top.onDirtyAsk?.()
  return true
}

/** Subscribe to stack changes (push/pop/settle). Returns unsubscribe. */
export function onLayersChange(fn: ChangeFn): () => void {
  changeFns.add(fn)
  return () => changeFns.delete(fn)
}

// ── the traversal API (the router binding calls these) ───────────────

/** what ONE Back press did (the router binding reads both fields):
 *  - `{ handled: false }`: the stack is clean — the navigation may
 *    proceed; URL-backed layers close through the navigation itself.
 *  - `{ handled: true, replay: false }`: a layer closed, or a dirty
 *    layer was asked — cancel the traversal, and a later "Discard"
 *    does NOT replay it (the close was the Back's whole effect).
 *  - `{ handled: true, replay: true }`: a dirty URL-BACKED layer was
 *    asked — the traversal itself is what closes it, so its
 *    "Discard" replays the traversal (goes back for real). */
export interface TraversalClose {
  handled: boolean
  replay: boolean
}

const TRAVERSAL_PASSED: TraversalClose = { handled: false, replay: false }

/** ONE Back press: a dirty layer anywhere asks FIRST — the same check
 *  the Forward branch makes (the opus-review fix round: the two
 *  directions agreed to disagree before; Back skipped URL-backed
 *  layers before ever checking dirty, so a dirty sheet's input was
 *  discarded by the navigation). Otherwise close the topmost
 *  non-URL-backed layer. §7.3: "One Back closes one layer, whatever
 *  the delta." */
export function closeTopForTraversal(): TraversalClose {
  const dirty = topDirtyEntry()
  if (dirty) {
    // owed only when the traversal itself is what closes the layer
    // (§7.3's replay rule: a URL-backed layer; a non-URL layer's
    // Discard is the close, and replaying after it would close another)
    markAsked(dirty, dirty.urlBacked)
    dirty.onDirtyAsk?.()
    return { handled: true, replay: dirty.urlBacked } // the ask consumes the traversal either way
  }
  for (let i = stack.length - 1; i >= 0; i--) {
    const e = stack[i]
    // SKIP a layer whose stack-initiated close is already mid-flight
    // (the owner's leave fade runs ~120ms before its popLayer — the
    // ds-nav-back-race journey's two Backs 30ms apart must close TWO
    // layers, not have the second swallowed by the first's fading
    // entry; §7.3's settle window). The one edge: an owner that
    // CANCELS its exit (TorPopover's re-click-during-fade) retakes
    // the entry — it MUST call `retakeLayer` to un-arm the flag (the
    // fix-round stale-flag ruling: never reset meant every later Back
    // skipped the retaken layer forever).
    if (!e || e.urlBacked || e.closeRequested) continue
    e.closeRequested = true
    e.close()
    return { handled: true, replay: false }
  }
  return TRAVERSAL_PASSED
}

/** RETAKE (§7.3, the fix-round stale-closeRequested ruling): an owner
 *  that CANCELS a stack-initiated close mid-fade (TorPopover's
 *  re-click-during-exit) calls this on the entry it keeps — the
 *  traversal guard must un-arm when the exit never completes, or
 *  every later Back skips the layer forever. */
export function retakeLayer(handle: LayerHandle): void {
  const entry = handle as LayerEntry
  if (!entry.closed && stack.includes(entry)) entry.closeRequested = false
}

/** A confirmed route change: every non-URL-backed layer closes
 *  WITHOUT blocking (clicking "Open in Defects" inside a card
 *  navigates, and the card goes away) — EXCEPT a layer that is dirty
 *  RIGHT NOW: it survives (§7.3's "never silently discarded"; the
 *  opus-review fix round — the guard only blocks page-changing
 *  navigations, so a same-path query step used to land here and
 *  silently close a dirty layer). The layer's own host decides its
 *  fate when it unmounts. */
export function closeTransient(): void {
  for (let i = stack.length - 1; i >= 0; i--) {
    const e = stack[i]
    if (!e || e.urlBacked || e.closed) continue
    if (e.dirty && e.dirty()) continue // dirty NOW: never closed by a route change
    e.close()
  }
}

/** Close every open layer with the SAME parent as `parent` except
 *  `keep` — the siblings-replace rule (§3.4): the card on the next id
 *  in a list closes the first; a second menu in a toolbar closes the
 *  first. Children (a picker INSIDE a card) nest and stay. */
export function closeSiblings(parent: LayerHandle | null, keep: LayerHandle): void {
  for (let i = stack.length - 1; i >= 0; i--) {
    const e = stack[i]
    if (!e || e === keep || e.urlBacked || e.modal) continue
    if ((e.parent as unknown) === (parent as unknown)) e.close()
  }
}

/** the settle flag (§7.3): true from a cancelled traversal until its
 *  revert has landed (the binding observes the popstate / 500ms cap).
 *  A second Back during the window is ONE more close. */
export function isSettling(): boolean {
  return settling
}

// ── the grow-anchor rect (S-N, §7.5's fullscreen motion) ───────────

/** the source element's rect captured at overlay-open time — the
 *  `?fs=` fullscreen GROWS from the opener (transform only, the move
 *  curve). Lives here (ui-importable) rather than in the overlay
 *  composable so `ui/TorFullscreen` can read it without crossing the
 *  tier law (L5): the composable WRITES it, the primitive CONSUMES
 *  it. Null = the plain reveal (no anchor known). */
let pendingRect: DOMRect | null = null

export function setPendingRect(rect: DOMRect | null): void {
  pendingRect = rect
}

/** consume the captured rect (one read per open; the exit shrink
 *  re-uses the value the primitive kept) */
export function takePendingRect(): DOMRect | null {
  const r = pendingRect
  pendingRect = null
  return r
}

/** the binding's setter (never called from ui/ components) */
export function setSettling(v: boolean): void {
  if (settling === v) return
  settling = v
  fireChange()
}

// ── Esc ───────────────────────────────────────────────────────────────

/** THE OPT-IN the filter law keys on (a DOM convention, not an import —
 *  like `data-tor-layer`): the text entry that handles its own first
 *  Esc while it holds a value wears `data-tor-esc-self`. TorInput
 *  clears itself; TorCodeEditor's text steps focus out. */
export const ESC_SELF_ATTR = 'data-tor-esc-self'

/** the filter law's exception, NARROWED to the opt-in (§7.3; the ds
 *  follow-up of 2026-11-26): ONLY a text entry that wears
 *  `data-tor-esc-self` keeps its first Esc while it holds a value —
 *  the stack leaves that Esc alone because the entry handles it.
 *  Every other target passes the Esc to the stack: a raw input (the
 *  old blanket exception assumed it clears itself, and it never did —
 *  in every filled field of every dialog Esc did nothing at all), any
 *  contenteditable without the opt-in, a button, the panel.
 *
 *  NOT the key registry's twin (ui/keys.ts `escHeldByTextValue`, left
 *  on purpose): that one answers a different question — may a MODE
 *  EXIT (zen, the board's focus mode) fire from inside a filled field?
 *  — and §8.8's ruling is never (a raw Naive popover's builder input
 *  sits on no layer, so the stack never sees its Esc; the registry's
 *  hold is what keeps one Esc from stealing the mode). Here the
 *  question is whose Esc it is, and only an entry that handles it may
 *  keep it. */
export function escHeldByEntry(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement) || !target.hasAttribute(ESC_SELF_ATTR)) return false
  if (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) return target.value !== ''
  return (target.textContent ?? '') !== ''
}

function onEsc(event: KeyboardEvent): void {
  // AN IME's ESC IS THE IME's (the fix round's P2-2; TorInput's own
  // guard, at the stack too): the key that ends a composition reports
  // as key "Escape" with isComposing (Firefox always; Chrome's keyCode
  // 229). It cancels the composition — never the layer, never an ask —
  // and is left unconsumed for the input.
  if (event.key !== 'Escape' || event.defaultPrevented || event.isComposing) return
  if (stack.length === 0) return
  if (escHeldByEntry(event.target)) return // the entry's own Esc: not consumed, never prevented
  const top = stack.at(-1)
  if (!top) return
  if (top.escOnlyWhenDirty && !(top.dirty && top.dirty())) return
  // CONSUMED: preventDefault is the contract between the stack and
  // every legacy bubbling handler (round-4 review — the board's
  // exitBare race). Called for the dirty ask too: the ask IS the
  // consumption of that Esc.
  event.preventDefault()
  if (top.dirty && top.dirty()) {
    // RE-ASKING IS IDEMPOTENT (the fix round's P1): Esc blocks no
    // traversal, so it has no say in what the ask OWES. Only a
    // traversal's block sets that (closeTopForTraversal, the binding's
    // askTopDirtyLayer branches) — when the showing ask is already this
    // layer's, its flag stands; otherwise this Esc's ask owes nothing
    // and the owner's Discard closes through its host. (The old bare
    // mark un-owed a Back's ask: the Discard then emitted `close`, the
    // host wrote the URL, and popLayer's hook replayed the still-blocked
    // traversal — two navigations for one Discard.)
    markAsked(top, askedEntry === top && askedReplayOwed)
    top.onDirtyAsk?.()
    return
  }
  top.close()
}

function installEscListener(): void {
  if (escInstalled) return
  escInstalled = true
  window.addEventListener('keydown', onEsc, true)
}

function uninstallEscListener(): void {
  if (!escInstalled) return
  escInstalled = false
  window.removeEventListener('keydown', onEsc, true)
}

// ── the inert set ─────────────────────────────────────────────────────

/** Recompute the inert set (§7.3 M3b): while a modal layer is open,
 *  every body child except the TOP modal layer's container, the
 *  containers of non-modal layers stacked ABOVE it, and the two shell
 *  outlets is inert — #app and lower modal layers included. Called on
 *  every push and pop, never per component. */
function recomputeInert(): void {
  const body = document.body
  let topModalIdx = -1
  for (let i = stack.length - 1; i >= 0; i--) {
    if (stack[i]?.modal) {
      topModalIdx = i
      break
    }
  }
  const exempt = new Set<Element>()
  const topModal = topModalIdx >= 0 ? stack[topModalIdx] : undefined
  if (topModal) {
    exempt.add(topModal.root)
    for (let i = topModalIdx + 1; i < stack.length; i++) {
      const e = stack[i]
      if (e) exempt.add(e.root)
    }
  }
  exempt.add(document.querySelector('#tor-toasts') ?? document.createElement('span'))
  exempt.add(document.querySelector('#tor-live') ?? document.createElement('span'))
  for (const child of [...body.children]) {
    // toggleAttribute (not the .inert property): the attribute is what
    // browsers, CSS ([inert]) and the tests all observe, and jsdom
    // keeps it faithful
    ;(child as HTMLElement).toggleAttribute?.('inert', topModalIdx !== -1 && !exempt.has(child))
  }
}

// ── the first-entry beforeunload (§7.3, the stated limit) ─────────────

function onBeforeunload(event: BeforeUnloadEvent): void {
  // armed only while a dirty-capable layer is open; the PROMPT fires
  // only when a layer is dirty RIGHT NOW (dirty is a live callback)
  if (stack.some((e) => e.dirty && e.dirty())) {
    event.preventDefault()
    // the legacy field some engines still require for the prompt —
    // deprecated in the DOM spec, part of the beforeunload contract
    event.returnValue = ''
  }
}

/** Arm the browser leave prompt while a dirty-capable layer is open
 *  on the tab's first entry (`history.state.back == null` — vue-router
 *  writes `back: null` on the first entry it creates). Non-first
 *  entries never arm: Back has an in-app entry and the guard owns it. */
function refreshBeforeunload(): void {
  const state = window.history.state as { back?: string | null } | null
  const firstEntry = state == null || state.back === null || state.back === undefined
  const want = firstEntry && stack.some((e) => e.dirty !== undefined)
  if (want === beforeunloadArmed) return
  beforeunloadArmed = want
  if (want) window.addEventListener('beforeunload', onBeforeunload)
  else window.removeEventListener('beforeunload', onBeforeunload)
}
