/**
 * The layer stack's law tests (add-design-system S2, DESIGN.md §7.3 —
 * every contract §7.3 states, pinned):
 *  - Esc closes the TOP layer only, capture phase, preventDefault when
 *    consumed (the board's exitBare race, round-4 review);
 *  - the filter-law exception: a text entry WITH a value eats the
 *    first Esc; an empty one does not;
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
  ensureShellOutlets,
  isSettling,
  layerOf,
  onLayersChange,
  openLayers,
  popLayer,
  pushLayer,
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

function pushInput(value: string): HTMLInputElement {
  const input = document.createElement('input')
  input.value = value
  document.body.appendChild(input)
  return input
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

  it('the filter law: a text input WITH a value eats the first Esc; an empty one passes it to the stack', () => {
    const closed: string[] = []
    const l = pushLayer({ id: 'f', close: () => { closed.push('f'); popLayer(l) } })
    const withValue = pushInput('abc')
    const e1 = dispatchEsc(withValue)
    expect(e1.defaultPrevented).toBe(false)
    expect(closed).toEqual([])
    withValue.value = ''
    const e2 = dispatchEsc(withValue)
    expect(e2.defaultPrevented).toBe(true)
    expect(closed).toEqual(['f'])
    withValue.remove()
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
