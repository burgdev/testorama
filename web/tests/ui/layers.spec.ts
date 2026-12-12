/**
 * The layer stack's law tests (add-design-system S2, DESIGN.md §7.3 —
 * every contract §7.3 states, pinned):
 *  - Esc closes the TOP layer only, capture phase, preventDefault when
 *    consumed (the board's exitBare race, round-4 review);
 *  - the filter-law exception, NARROWED to the opt-in (the ds
 *    follow-up of 2026-11-26): only a text entry wearing
 *    `data-tor-esc-self` keeps its first Esc while it has a value; a
 *    RAW filled input, and any contenteditable without the opt-in,
 *    pass it to the stack (the old blanket exception never made a
 *    field clear, so a filled field's Esc did nothing at all);
 *  - the dirty ask remembers whether a traversal is OWED
 *    (`dirtyAskReplayOwed`): a Back over a URL-backed layer and a
 *    blocked Forward owe the replay; Esc, a blocked push and a Back
 *    over a non-URL layer owe nothing;
 *  - per-layer body containers with data-tor-layer/data-tor-modal;
 *  - the inert set: every body child except the top modal container,
 *    non-modal containers above it, #tor-toasts and #tor-live —
 *    recomputed on push and pop (nested modals; closing gives the
 *    lower modal back);
 *  - focus on open (modal default) and return to the opener on close;
 *  - closeTopForTraversal (one non-URL layer), closeTransient (all
 *    non-URL, URL-backed stay), closeSiblings (siblings replace);
 *  - the dirty hook: Esc asks (never closes), the ask hook fires, and
 *    a dirty-capable layer on a FIRST entry (history.state.back ===
 *    null) arms beforeunload — not on a later entry;
 *  - isSettling/setSettling round-trip.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  announce,
  askTopDirtyLayer,
  closeSiblings,
  closeTopForTraversal,
  closeTransient,
  dirtyAskArmed,
  dirtyAskReplayOwed,
  ensureShellOutlets,
  escHeldByEntry,
  ESC_SELF_ATTR,
  isSettling,
  layerOf,
  onLayersChange,
  openLayers,
  popLayer,
  popLayerKeepingRoot,
  pushLayer,
  resolveDirtyAsk,
  setDirtyDiscardHook,
  setDirtyKeepHook,
  setSettling,
  topDirtyLayer,
} from '@/components/ui/layers'

function esc(): KeyboardEvent {
  return new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
}

/** dispatch a REAL Esc from `target` (or window) — the stack's capture
 *  listener on window sees it on the way down */
function dispatchEsc(target?: EventTarget | null): KeyboardEvent {
  const e = esc()
  ;(target ?? window).dispatchEvent(e)
  return e
}

function pushInput(value: string, opts: { optIn?: boolean } = {}): HTMLInputElement {
  const input = document.createElement('input')
  input.value = value
  if (opts.optIn) input.setAttribute(ESC_SELF_ATTR, '')
  document.body.appendChild(input)
  return input
}

/** a rich-text entry (CodeMirror's content is one): the opt-in is the
 *  ONLY thing the stack reads — jsdom has no isContentEditable at all */
function pushEditable(text: string, opts: { optIn?: boolean } = {}): HTMLDivElement {
  const div = document.createElement('div')
  div.setAttribute('contenteditable', 'true')
  div.textContent = text
  if (opts.optIn) div.setAttribute(ESC_SELF_ATTR, '')
  document.body.appendChild(div)
  return div
}

beforeEach(() => {
  document.body.innerHTML = '<div id="app">app</div>'
  // a non-first entry by default (beforeunload never arms)
  window.history.replaceState({ position: 3, back: '/somewhere' }, '', '/')
})

afterEach(() => {
  // close whatever is left, synchronously
  for (const l of [...openLayers()]) popLayer(l)
  window.history.replaceState({ position: 3, back: '/somewhere' }, '', '/')
  document.body.innerHTML = ''
})

describe('layers — the stack, containers, Esc', () => {
  it('push creates a per-layer body container with data-tor-layer and data-tor-modal', () => {
    const l = pushLayer({ id: 'pop-1', close: () => {} })
    const el = document.querySelector('[data-tor-layer="pop-1"]')
    expect(el).not.toBeNull()
    expect(el!.getAttribute('data-tor-modal')).toBe('0')
    expect(el!.parentElement).toBe(document.body)
    expect(openLayers()).toHaveLength(1)
    popLayer(l)
    expect(document.querySelector('[data-tor-layer="pop-1"]')).toBeNull()
    expect(openLayers()).toHaveLength(0)
  })

  it('Esc closes the TOP layer only and calls preventDefault (the board contract)', () => {
    const closed: string[] = []
    const a = pushLayer({ id: 'a', close: () => closed.push('a') })
    const b = pushLayer({ id: 'b', close: () => { closed.push('b'); popLayer(b) } })
    const e = dispatchEsc()
    expect(e.defaultPrevented).toBe(true) // THE round-4 contract
    expect(closed).toEqual(['b'])
    expect(openLayers()).toHaveLength(1)
    expect(openLayers()[0]!.id).toBe('a')
    popLayer(a)
  })

  it('Esc with an empty stack does nothing (no layer, no preventDefault)', () => {
    const e = dispatchEsc()
    expect(e.defaultPrevented).toBe(false)
  })

  it('THE NARROWED FILTER LAW: a RAW filled input no longer holds the first Esc — it never cleared itself, so the key is the stack\'s', () => {
    const closed: string[] = []
    const l = pushLayer({ id: 'f', close: () => { closed.push('f'); popLayer(l) } })
    // the measured bug (the GUI\'s UX re-check): twice from a filled name
    // field — nothing. The blanket exception assumed the field clears.
    const raw = pushInput('a name')
    const e = dispatchEsc(raw)
    expect(closed).toEqual(['f']) // the Esc closed the layer: never "nothing"
    expect(e.defaultPrevented).toBe(true) // consumed by the stack, marked
    raw.remove()
  })

  it('an OPTED-IN entry WITH a value keeps its first Esc (not consumed, never prevented); empty, it passes the key to the stack', () => {
    const closed: string[] = []
    const l = pushLayer({ id: 'f2', close: () => { closed.push('f2'); popLayer(l) } })
    const field = pushInput('abc', { optIn: true })
    const e1 = dispatchEsc(field)
    expect(e1.defaultPrevented).toBe(false) // the entry\'s own Esc: the stack leaves it alone
    expect(closed).toEqual([])
    expect(escHeldByEntry(field)).toBe(true)
    field.value = ''
    expect(escHeldByEntry(field)).toBe(false)
    const e2 = dispatchEsc(field)
    expect(e2.defaultPrevented).toBe(true)
    expect(closed).toEqual(['f2'])
    field.remove()
  })

  it('NEVER any contenteditable by itself: a rich-text entry holds Esc only through the opt-in (the TorCodeEditor contract)', () => {
    const closed: string[] = []
    const l = pushLayer({ id: 'f3', close: () => { closed.push('f3'); popLayer(l) } })
    const plain = pushEditable('some rich text')
    expect(escHeldByEntry(plain)).toBe(false)
    dispatchEsc(plain)
    expect(closed).toEqual(['f3']) // no opt-in: the stack\'s, like a raw field\'s
    const opted = pushEditable('function key(r) {\n  return r\n}', { optIn: true })
    expect(escHeldByEntry(opted)).toBe(true)
    const e = dispatchEsc(opted)
    expect(e.defaultPrevented).toBe(false) // left to the editor\'s own Esc step
    expect(closed).toEqual(['f3'])
    opted.textContent = ''
    expect(escHeldByEntry(opted)).toBe(false) // empty: the stack\'s from the first press
    plain.remove()
    opted.remove()
  })

  it('the opt-in off, a non-element target and a disabled field all pass (the predicate is total)', () => {
    expect(escHeldByEntry(null)).toBe(false)
    expect(escHeldByEntry(window)).toBe(false)
    expect(escHeldByEntry(document.body)).toBe(false)
    const ta = document.createElement('textarea')
    ta.value = 'text'
    expect(escHeldByEntry(ta)).toBe(false)
    ta.setAttribute(ESC_SELF_ATTR, '')
    expect(escHeldByEntry(ta)).toBe(true)
  })

  it('focus moves into a modal layer on open and returns to the opener on close', () => {
    const opener = document.createElement('button')
    document.body.appendChild(opener)
    opener.focus()
    const l = pushLayer({ id: 'm1', modal: true, close: () => popLayer(l), opener })
    expect(document.activeElement).toBe(l.root) // focused the container
    l.close()
    expect(document.activeElement).toBe(opener) // returned to the opener
    opener.remove()
  })

  it('a non-modal layer does not steal focus on open (peek previews)', () => {
    const opener = document.createElement('button')
    document.body.appendChild(opener)
    opener.focus()
    const l = pushLayer({ id: 'p1', modal: false, close: () => popLayer(l), opener, focusOnOpen: false })
    expect(document.activeElement).toBe(opener)
    l.close()
    opener.remove()
  })

  it('popping a layer force-closes its descendants first (children nest)', () => {
    const closed: string[] = []
    const parent = pushLayer({ id: 'parent', close: () => closed.push('parent') })
    const child = pushLayer({ id: 'child', close: () => closed.push('child'), parent })
    pushLayer({ id: 'grandchild', close: () => closed.push('grandchild'), parent: child })
    popLayer(parent)
    expect(closed).toEqual([]) // force-close: no owner callbacks
    expect(openLayers()).toHaveLength(0)
    expect(document.querySelector('[data-tor-layer="child"]')).toBeNull()
    expect(document.querySelector('[data-tor-layer="grandchild"]')).toBeNull()
    // a late manual pop of a dead descendant is a no-op
    expect(() => child.close()).not.toThrow()
  })

  it('siblings replace: closeSiblings closes same-parent popovers, keeps children', () => {
    const closed: string[] = []
    const dlg = pushLayer({ id: 'dlg', modal: true, close: () => { closed.push('dlg'); popLayer(dlg) } })
    const s1 = pushLayer({ id: 's1', close: () => { closed.push('s1'); popLayer(s1) }, parent: dlg })
    const kid = pushLayer({ id: 'kid', close: () => { closed.push('kid'); popLayer(kid) }, parent: s1 })
    const s2 = pushLayer({ id: 's2', close: () => { closed.push('s2'); popLayer(s2) }, parent: dlg })
    closeSiblings(dlg, s2)
    expect(closed).toEqual(['s1']) // the sibling closed; its CHILD went with it (§3.4: closing a parent closes its children)
    expect(openLayers().map((l) => l.id)).toEqual(['dlg', 's2'])
    popLayer(dlg)
    popLayer(s2)
  })
})

describe('layers — the inert set (§7.3 M3b)', () => {
  it('a modal layer inerts #app and every body child except the top modal container + the shell outlets', () => {
    ensureShellOutlets()
    const app = document.getElementById('app')!
    const l = pushLayer({ id: 'm', modal: true, close: () => popLayer(l) })
    const root = document.querySelector('[data-tor-layer="m"]') as HTMLElement
    expect(app.hasAttribute('inert')).toBe(true)
    expect(root.hasAttribute('inert')).toBe(false)
    expect(document.getElementById('tor-toasts')!.hasAttribute('inert')).toBe(false)
    expect(document.getElementById('tor-live')!.hasAttribute('inert')).toBe(false)
    l.close()
    expect(app.hasAttribute('inert')).toBe(false)
  })

  // THE INERT-BEFORE-FOCUS LAW (the S5 GUI's final UX check, 2026-11-26):
  // popLayer used to call opener.focus() while #app was still inert, so
  // a real browser refused it and focus fell to <body> after EVERY modal
  // close. jsdom has no inert, so the existing 'returns to the opener'
  // pin passed regardless. This pin watches the ORDER: inert must be
  // lifted BEFORE the opener is focused — asserted through a spy on the
  // opener's focus event checking #app's inert attribute at that moment.
  it('the inert lifts BEFORE focus returns to the opener (the real-browser law)', () => {
    ensureShellOutlets()
    const app = document.getElementById('app')!
    const opener = document.createElement('button')
    opener.textContent = 'open'
    app.appendChild(opener)
    opener.focus()
    const l = pushLayer({ id: 'inert-order', modal: true, close: () => popLayer(l) })
    expect(app.hasAttribute('inert')).toBe(true)
    let inertAtFocus: boolean | null = null
    opener.addEventListener('focus', () => { inertAtFocus = app.hasAttribute('inert') })
    l.close()
    expect(inertAtFocus).toBe(false) // #app was NOT inert when the opener took focus
    expect(document.activeElement).toBe(opener)
    opener.remove()
  })

  it('nested modals: the lower modal goes inert; closing the top gives it back', () => {
    const a = pushLayer({ id: 'a', modal: true, close: () => popLayer(a) })
    const b = pushLayer({ id: 'b', modal: true, close: () => popLayer(b) })
    const ra = document.querySelector('[data-tor-layer="a"]') as HTMLElement
    const rb = document.querySelector('[data-tor-layer="b"]') as HTMLElement
    expect(ra.hasAttribute('inert')).toBe(true) // lower modal inerts
    expect(rb.hasAttribute('inert')).toBe(false)
    b.close()
    expect(ra.hasAttribute('inert')).toBe(false) // recomputed on pop
    a.close()
  })

  it('a non-modal layer ABOVE the top modal is exempt (popover in dialog)', () => {
    const dlg = pushLayer({ id: 'd', modal: true, close: () => popLayer(dlg) })
    const pop = pushLayer({ id: 'p', modal: false, close: () => popLayer(pop), parent: dlg })
    const rp = document.querySelector('[data-tor-layer="p"]') as HTMLElement
    expect(rp.hasAttribute('inert')).toBe(false)
    pop.close()
    dlg.close()
  })

  it('layerOf finds the innermost layer containing an element', () => {
    const dlg = pushLayer({ id: 'd2', modal: true, close: () => popLayer(dlg) })
    const btn = document.createElement('button')
    dlg.root.appendChild(btn)
    expect(layerOf(btn)?.id).toBe('d2')
    const pop = pushLayer({ id: 'p2', close: () => popLayer(pop), parent: dlg })
    const inner = document.createElement('span')
    pop.root.appendChild(inner)
    expect(layerOf(inner)?.id).toBe('p2')
    pop.close()
    dlg.close()
    expect(layerOf(document.getElementById('app'))).toBeNull()
  })
})

describe('layers — traversal + transient + dirty', () => {
  it('closeTopForTraversal closes ONE non-URL layer and reports it', () => {
    const a = pushLayer({ id: 't1', close: () => popLayer(a) })
    const b = pushLayer({ id: 't2', close: () => popLayer(b) })
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: false })
    expect(openLayers().map((l) => l.id)).toEqual(['t1'])
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: false })
    expect(closeTopForTraversal()).toEqual({ handled: false, replay: false }) // clean stack
    expect(openLayers()).toHaveLength(0)
  })

  it('URL-backed layers are never traversal-closed; closeTransient skips them', () => {
    const sheet = pushLayer({ id: 'sheet', urlBacked: true, close: () => popLayer(sheet) })
    const pop = pushLayer({ id: 'pop3', close: () => popLayer(pop) })
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: false }) // the popover, not the sheet
    expect(openLayers().map((l) => l.id)).toEqual(['sheet'])
    closeTransient()
    expect(openLayers().map((l) => l.id)).toEqual(['sheet']) // sheet survives
    popLayer(sheet)
  })

  it('Esc on a DIRTY layer asks instead of closing (the inline ask)', () => {
    const ask = vi.fn()
    const closed: string[] = []
    let dirty = true
    const l = pushLayer({
      id: 'dirty1',
      dirty: () => dirty,
      onDirtyAsk: ask,
      close: () => { closed.push('l'); popLayer(l) },
    })
    const e = dispatchEsc()
    expect(e.defaultPrevented).toBe(true) // the ask consumes the Esc
    expect(ask).toHaveBeenCalledOnce()
    expect(closed).toEqual([])
    dirty = false
    dispatchEsc()
    expect(closed).toEqual(['l'])
  })

  it('a dirty-capable layer arms beforeunload ONLY on the first entry (history.state.back === null)', () => {
    window.history.replaceState({ position: 0, back: null }, '', '/')
    let dirty = false
    const l = pushLayer({ id: 'd2', dirty: () => dirty, close: () => popLayer(l) })
    const seen: Event[] = []
    const probe = (e: Event) => seen.push(e)
    window.addEventListener('beforeunload', probe)
    try {
      // armed (the layer CAN go dirty) — but the prompt only fires when dirty NOW
      window.dispatchEvent(new Event('beforeunload', { cancelable: true }))
      expect(seen.at(-1)!.defaultPrevented).toBe(false)
      dirty = true
      window.dispatchEvent(new Event('beforeunload', { cancelable: true }))
      expect(seen.at(-1)!.defaultPrevented).toBe(true)
      dirty = false
      l.close()
      // not first entry: never armed at all
      window.history.replaceState({ position: 3, back: '/x' }, '', '/')
      const l2 = pushLayer({ id: 'd3', dirty: () => true, close: () => popLayer(l2) })
      window.dispatchEvent(new Event('beforeunload', { cancelable: true }))
      expect(seen.at(-1)!.defaultPrevented).toBe(false)
      l2.close()
    } finally {
      window.removeEventListener('beforeunload', probe)
    }
  })

  it('topDirtyLayer/askTopDirtyLayer; a clean dirty() reports nothing', () => {
    expect(topDirtyLayer()).toBeNull()
    expect(askTopDirtyLayer()).toBe(false)
    const ask = vi.fn()
    const l = pushLayer({ id: 'nd', dirty: () => false, onDirtyAsk: ask, close: () => popLayer(l) })
    expect(topDirtyLayer()).toBeNull()
    expect(askTopDirtyLayer()).toBe(false)
    l.close()
  })

  it('the settle flag round-trips and notifies change subscribers', () => {
    const seen: boolean[] = []
    const off = onLayersChange(() => seen.push(isSettling()))
    expect(isSettling()).toBe(false)
    setSettling(true)
    expect(isSettling()).toBe(true)
    setSettling(false)
    off()
    expect(seen).toEqual([true, false])
  })
})

describe('layers — the review fix-round contracts (never silently discarded)', () => {
  it('closeTransient SKIPS a layer that is dirty right now (a query step never discards input)', () => {
    let dirty = true
    const l = pushLayer({ id: 'dtx', dirty: () => dirty, onDirtyAsk: () => {}, close: () => popLayer(l) })
    closeTransient()
    expect(openLayers().map((x) => x.id)).toEqual(['dtx']) // survived — §7.3 "never silently discarded"
    dirty = false
    closeTransient()
    expect(openLayers()).toHaveLength(0) // clean now: closes
  })

  it('Back over a DIRTY URL-backed layer ASKS instead of passing (the Forward-parity fix); Discard replays', () => {
    const ask = vi.fn()
    let dirty = true
    const sheet = pushLayer({
      id: 'dsheet',
      urlBacked: true,
      dirty: () => dirty,
      onDirtyAsk: ask,
      close: () => popLayer(sheet),
    })
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: true }) // the ask; the traversal itself closes it — replay
    expect(ask).toHaveBeenCalledOnce()
    expect(openLayers()).toHaveLength(1) // nothing closed silently
    dirty = false
    popLayer(sheet)
  })

  it('Back with a clean layer over a dirty one asks about the DIRTY layer first (the directions agree)', () => {
    const ask = vi.fn()
    const dlg = pushLayer({ id: 'dq', dirty: () => true, onDirtyAsk: ask, close: () => popLayer(dlg) })
    const pop = pushLayer({ id: 'pq', close: () => popLayer(pop) })
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: false }) // asked, not closed
    expect(ask).toHaveBeenCalledOnce()
    expect(openLayers().map((l) => l.id)).toEqual(['dq', 'pq']) // neither closed
    popLayer(pop)
    popLayer(dlg)
  })
})

describe('layers — the ask remembers what OWES the close (dirtyAskReplayOwed, the TorSheet contract)', () => {
  it('a Back over a dirty URL-backed layer owes the replay; over a non-URL layer nothing is owed', () => {
    const url = pushLayer({ id: 'owed-url', urlBacked: true, dirty: () => true, onDirtyAsk: () => {}, close: () => popLayer(url) })
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: true })
    expect(dirtyAskReplayOwed(url)).toBe(true)
    resolveDirtyAsk(url, 'keep')
    expect(dirtyAskReplayOwed(url)).toBe(false) // declined: nothing is owed any more
    popLayer(url)
    const view = pushLayer({ id: 'owed-view', urlBacked: false, dirty: () => true, onDirtyAsk: () => {}, close: () => popLayer(view) })
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: false })
    expect(dirtyAskReplayOwed(view)).toBe(false) // asked, but the Discard IS the close
    popLayer(view)
  })

  it('Esc, the owner\'s own ask and a blocked PUSH owe nothing; a blocked FORWARD (askTopDirtyLayer(true)) does', () => {
    const l = pushLayer({ id: 'owed-esc', dirty: () => true, onDirtyAsk: () => {}, close: () => popLayer(l) })
    dispatchEsc()
    expect(dirtyAskReplayOwed(l)).toBe(false) // Esc never blocked a traversal
    resolveDirtyAsk(l, 'keep')
    expect(askTopDirtyLayer()).toBe(true) // the binding\'s push branch: default, nothing owed
    expect(dirtyAskReplayOwed(l)).toBe(false)
    resolveDirtyAsk(l, 'keep')
    expect(askTopDirtyLayer(true)).toBe(true) // the binding\'s Forward branch
    expect(dirtyAskReplayOwed(l)).toBe(true)
    popLayer(l)
    expect(dirtyAskReplayOwed(l)).toBe(false) // a closed layer owes nothing
  })

  it('the discard hook fires for every ask still showing at pop — owed or not; only the OWED one has a traversal to replay (the binding\'s side)', () => {
    // WHAT THE OWNER MUST NOT GUESS: "armed" (an ask is showing) is not
    // "owed". Both asks below fire the hook on pop; the binding\'s replay
    // is a no-op unless it recorded a blocked delta. That is exactly why
    // a URL-backed owner reads `dirtyAskReplayOwed` and not the bare ask.
    const hook = vi.fn()
    setDirtyDiscardHook(hook)
    try {
      const esc = pushLayer({ id: 'hook-esc', dirty: () => true, onDirtyAsk: () => {}, close: () => popLayer(esc) })
      dispatchEsc()
      expect(dirtyAskReplayOwed(esc)).toBe(false)
      popLayer(esc)
      expect(hook).toHaveBeenCalledTimes(1) // fires; the binding replays nothing (no blocked delta)
      const url = pushLayer({ id: 'hook-url', urlBacked: true, dirty: () => true, onDirtyAsk: () => {}, close: () => popLayer(url) })
      closeTopForTraversal()
      expect(dirtyAskReplayOwed(url)).toBe(true)
      popLayer(url)
      expect(hook).toHaveBeenCalledTimes(2)
      const declined = pushLayer({ id: 'hook-keep', urlBacked: true, dirty: () => true, onDirtyAsk: () => {}, close: () => popLayer(declined) })
      closeTopForTraversal()
      resolveDirtyAsk(declined, 'keep')
      popLayer(declined)
      expect(hook).toHaveBeenCalledTimes(2) // Keep declined: nothing fires
    } finally {
      setDirtyDiscardHook(null)
    }
  })
})

describe('layers — fix round 1 (the e9188f38 code review: the P1 re-ask, the IME\'s Esc, the dead ask)', () => {
  it('THE P1: re-asking is IDEMPOTENT — Esc over an ask a BACK armed keeps what it owes (one Discard, one navigation)', () => {
    const ask = vi.fn()
    const sheet = pushLayer({ id: 'p1-back', urlBacked: true, dirty: () => true, onDirtyAsk: ask, close: () => popLayer(sheet) })
    // hardware Back: the traversal arms the ask and the binding records delta −1
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: true })
    expect(dirtyAskReplayOwed(sheet)).toBe(true)
    // the user dismisses the ask the natural way — Esc. Esc blocked no
    // traversal: it may re-show the ask, never change what the ask OWES
    const e = dispatchEsc()
    expect(e.defaultPrevented).toBe(true) // consumed: the ask IS the consumption
    expect(ask).toHaveBeenCalledTimes(2) // re-shown for the same layer
    expect(dirtyAskArmed(sheet)).toBe(true)
    expect(dirtyAskReplayOwed(sheet)).toBe(true) // RED at e9188f38: the re-ask reset it to "owes nothing"
    popLayer(sheet)
    expect(dirtyAskReplayOwed(sheet)).toBe(false) // closed: nothing owed any more
  })

  it('THE P1, the FORWARD branch: askTopDirtyLayer(true), then Esc, still owes', () => {
    const ask = vi.fn()
    const sheet = pushLayer({ id: 'p1-fwd', urlBacked: true, dirty: () => true, onDirtyAsk: ask, close: () => popLayer(sheet) })
    expect(askTopDirtyLayer(true)).toBe(true) // the binding\'s Forward branch
    expect(dirtyAskReplayOwed(sheet)).toBe(true)
    dispatchEsc()
    expect(ask).toHaveBeenCalledTimes(2)
    expect(dirtyAskReplayOwed(sheet)).toBe(true) // RED at e9188f38
    popLayer(sheet)
  })

  it('THE P1, the PUSH branch is the one branch where the ask MUST reset: the binding records no delta for a push', () => {
    // Back blocked (the ask owes go(−1)) → a page-changing push is then
    // blocked over the same sheet. The binding\'s push branch writes
    // `blockedDelta = null` (a push re-issues no navigation), so the ask
    // has to say "owes nothing" again or the two records disagree: the
    // stack would claim a replay the binding never runs, and a
    // URL-backed owner that trusted it would pop its layer, emit no
    // close, and leave its host believing the sheet is open. The guard
    // that is right for Esc is wrong here — this pin is why.
    const sheet = pushLayer({ id: 'p1-push', urlBacked: true, dirty: () => true, onDirtyAsk: () => {}, close: () => popLayer(sheet) })
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: true })
    expect(dirtyAskReplayOwed(sheet)).toBe(true)
    expect(askTopDirtyLayer()).toBe(true) // the binding\'s push branch (default: nothing owed)
    expect(dirtyAskArmed(sheet)).toBe(true) // still asked...
    expect(dirtyAskReplayOwed(sheet)).toBe(false) // ...owing nothing
    popLayer(sheet)
  })

  it('THE EXIT PRIMITIVE (the fix round\'s P2-3): popLayerKeepingRoot empties the stack AT ONCE — inert lifted, focus back, hooks fired — and keeps the container mounted until release', () => {
    ensureShellOutlets()
    const app = document.getElementById('app')!
    const hook = vi.fn()
    setDirtyDiscardHook(hook)
    try {
      const opener = document.createElement('button')
      app.appendChild(opener)
      opener.focus()
      let dirty = true
      const l = pushLayer({
        id: 'exit',
        modal: true,
        urlBacked: true,
        dirty: () => dirty,
        onDirtyAsk: () => {},
        close: () => popLayer(l),
        opener,
      })
      const root = l.root
      expect(app.hasAttribute('inert')).toBe(true)
      expect(closeTopForTraversal()).toEqual({ handled: true, replay: true }) // asked (an owed one)
      dirty = false
      const release = popLayerKeepingRoot(l)
      if (!release) throw new Error('popLayerKeepingRoot returned null for an open layer')
      expect(openLayers()).toHaveLength(0) // the LAYER is gone: Esc is free
      expect(l.closed).toBe(true)
      expect(hook).toHaveBeenCalledOnce() // the discard hook fired with the pop, not with the release
      expect(app.hasAttribute('inert')).toBe(false) // inert lifted at once: the page is interactive
      expect(document.activeElement).toBe(opener) // focus returned at once
      expect(root.isConnected).toBe(true) // …while the ROOT still outlives: the exit has somewhere to play
      release()
      expect(root.isConnected).toBe(false)
      release() // idempotent
      expect(root.isConnected).toBe(false)
      expect(popLayerKeepingRoot(l)).toBeNull() // a closed handle defers nothing
      opener.remove()
    } finally {
      setDirtyDiscardHook(null)
    }
  })

  it('AN IME\'s ESC IS THE IME\'S: key "Escape" with isComposing neither closes nor asks, and is never consumed', () => {
    const closed: string[] = []
    const ask = vi.fn()
    let dirty = false
    const l = pushLayer({
      id: 'ime',
      dirty: () => dirty,
      onDirtyAsk: ask,
      close: () => {
        closed.push('ime')
        popLayer(l)
      },
    })
    const composing = (): KeyboardEvent => {
      // Firefox reports the composition-cancel key as key "Escape" with
      // isComposing (Chrome too, keyCode 229): it ends the composition
      const e = new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true })
      window.dispatchEvent(e)
      return e
    }
    const clean = composing()
    expect(clean.isComposing).toBe(true) // the probe itself is honest (jsdom honours the init)
    expect(clean.defaultPrevented).toBe(false) // not consumed
    expect(closed).toEqual([]) // RED at e9188f38: the clean layer closed on the IME\'s Esc
    dirty = true
    composing()
    expect(ask).not.toHaveBeenCalled() // never an ask on a composition\'s Esc either
    // the same key outside a composition is the stack\'s, as ever
    dirty = false
    expect(dispatchEsc().defaultPrevented).toBe(true)
    expect(closed).toEqual(['ime'])
  })

  it('THE DEAD ASK: a force-closed descendant\'s ask dies with it — the stale askedEntry answers for no dead layer', () => {
    const keep = vi.fn()
    setDirtyKeepHook(keep)
    try {
      const parent = pushLayer({ id: 'ask-parent', close: () => popLayer(parent) })
      const child = pushLayer({ id: 'ask-child', dirty: () => true, onDirtyAsk: () => {}, close: () => popLayer(child), parent })
      dispatchEsc() // the child is asked
      expect(dirtyAskArmed(child)).toBe(true)
      popLayer(parent) // the parent\'s pop force-closes the child (no callbacks — §3.4)
      expect(openLayers()).toHaveLength(0)
      expect(dirtyAskArmed(child)).toBe(false) // RED at e9188f38: the dead child was still "the asked one"
      // a late answer for the dead layer reaches no hook: a stale Keep must
      // never clear a blocked traversal that belongs to somebody else
      resolveDirtyAsk(child, 'keep')
      expect(keep).not.toHaveBeenCalled()
    } finally {
      setDirtyKeepHook(null)
    }
  })
})

describe('layers — the shell outlets', () => {
  it('ensureShellOutlets creates #tor-toasts and the polite #tor-live exactly once; announce replaces the node', () => {
    const a = ensureShellOutlets()
    const b = ensureShellOutlets()
    expect(a.toasts).toBe(b.toasts)
    expect(a.live).toBe(b.live)
    expect(a.live.getAttribute('role')).toBe('status')
    expect(a.live.getAttribute('aria-live')).toBe('polite')
    announce('Copied')
    expect(a.live.textContent).toBe('Copied')
    announce('Copied')
    expect(a.live.childNodes).toHaveLength(1) // replaced, not appended
  })
})

// ── fix-popover-engine-retake, item 3: THE LANDING ON OPEN IS TWO STEPS (a
// law's pin — design 5's L1; web-ui-shell's "Modal containment"). The stack
// lands the layer's CONTAINER in the push itself, before the owner's content
// exists in it (the push makes `#app` inert, and a focus left on an inert
// element would fall to the body, outside every layer); an owner whose keys
// ride an element below the container lands its own on its first tick after
// its content mounts (TorDialog and TorFullscreen on their panels, TorSheet
// on its frame, the popover engine on its panel). A layer whose focus stays
// on its container is a finding of its owner, never of the stack. Green on
// the tip — the stack's behaviour is unchanged here, `layers.ts` moves in
// comments only. The mutants: the container focus dropped from the push
// (focus stays on the opener — an inert `#app` element in a browser); the
// pop's return dropped (the owner's element keeps focus after the pop).
describe('layers — L1 (fix-popover-engine-retake, item 3): the landing on open is two steps', () => {
  it("L1: the push lands the EMPTY container; an owner's landing on a later tick holds it; the pop returns to the opener from inside", async () => {
    const opener = document.createElement('button')
    document.getElementById('app')!.append(opener)
    opener.focus()
    expect(document.activeElement).toBe(opener)
    const l = pushLayer({ id: 'two-step', modal: true, opener, focusOnOpen: true, close: () => popLayer(l) })
    // STEP 1 — the stack's: in the push, the container is empty and holds the focus
    expect(l.root.children, 'the container is empty in the push: the owner has not rendered into it yet').toHaveLength(0)
    expect(document.activeElement, 'step 1: the container, from the push').toBe(l.root)
    // STEP 2 — the owner's: its content mounts a tick later and lands its own element
    await Promise.resolve()
    const own = document.createElement('div')
    own.tabIndex = -1
    l.root.append(own)
    own.focus()
    expect(document.activeElement, "step 2: the owner's landing, on its own tick").toBe(own)
    // THE POP: back to the opener from wherever inside the layer the focus rested
    popLayer(l)
    expect(document.activeElement, 'the pop returns focus to the opener').toBe(opener)
  })
})

describe('layers — P2a (fix-product-follow-ups-batch-3, item 2): escOnlyWhenDirty', () => {
  it('P2a: clean escOnlyWhenDirty layer leaves Escape unprevented and calls neither close nor onDirtyAsk; dirty consumes Escape and calls onDirtyAsk; stacked popover above still consumes Escape and closes', () => {
    let dirty = false
    const draftClose = vi.fn()
    const draftAsk = vi.fn()
    const draft = pushLayer({
      id: 'board-draft',
      modal: false,
      urlBacked: true,
      focusOnOpen: false,
      escOnlyWhenDirty: true,
      dirty: () => dirty,
      onDirtyAsk: draftAsk,
      close: draftClose,
    })

    // Leg 1: clean draft -> Escape passes through unprevented, neither close nor onDirtyAsk runs (RED on tip)
    const cleanEv = dispatchEsc()
    expect(cleanEv.defaultPrevented, 'clean escOnlyWhenDirty layer must leave Escape unprevented').toBe(false)
    expect(draftClose).not.toHaveBeenCalled()
    expect(draftAsk).not.toHaveBeenCalled()
    expect(openLayers().map((l) => l.id)).toEqual(['board-draft'])

    // Leg 2: dirty draft -> Escape is consumed (defaultPrevented) and calls onDirtyAsk
    dirty = true
    const dirtyEv = dispatchEsc()
    expect(dirtyEv.defaultPrevented, 'dirty escOnlyWhenDirty layer must consume Escape').toBe(true)
    expect(draftAsk).toHaveBeenCalledTimes(1)
    expect(draftClose).not.toHaveBeenCalled()

    // Leg 3: standard popover stacked above a clean (or dirty) escOnlyWhenDirty layer still consumes Escape and closes
    dirty = false
    const popClose = vi.fn()
    const pop = pushLayer({
      id: 'above-popover',
      modal: false,
      close: () => {
        popClose()
        popLayer(pop)
      },
    })
    const popEv = dispatchEsc()
    expect(popEv.defaultPrevented, 'standard popover above board-draft must consume Escape').toBe(true)
    expect(popClose).toHaveBeenCalledTimes(1)
    expect(draftClose).not.toHaveBeenCalled()
    expect(openLayers().map((l) => l.id)).toEqual(['board-draft'])

    // After popover closes, clean draft still leaves Escape unprevented
    const cleanAfterPop = dispatchEsc()
    expect(cleanAfterPop.defaultPrevented).toBe(false)
    expect(draftClose).not.toHaveBeenCalled()
    popLayer(draft)
  })
})
