/**
 * The router binding's law tests (add-design-system S2, DESIGN.md
 * §7.3 — the round-2/3/4 mechanics, pinned):
 *
 * Driven against a FAKE router (only beforeEach/afterEach captured)
 * over the REAL jsdom history, simulating vue-router 4's exact call
 * order: guards run BEFORE the history write; a `false` makes
 * vue-router issue the relative revert `go(-info.delta)`; afterEach
 * fires for cancelled navigations WITH the failure set, after the
 * revert is issued and before it lands.
 *
 *  - the guard is SYNCHRONOUS (its return is a boolean, never a
 *    promise — the awaiting guard's corrupted-revert-pair failure);
 *  - `delta === 0` push passes a clean stack; a page-changing push
 *    with a dirty layer asks and cancels; a query-only replace passes;
 *  - `delta < 0` Back closes ONE non-URL layer and cancels; URL-backed
 *    layers are left to the navigation;
 *  - the double-Back race: two Backs 30ms apart close exactly two
 *    layers (stablePosition is NOT folded by the cancelled afterEach);
 *  - `delta > 0` Forward passes a clean stack (the transient close
 *    runs in afterEach); a dirty layer blocks Forward with the ask;
 *  - afterEach with `failure !== undefined` never updates
 *    stablePosition and never transient-closes;
 *  - the settle flag: true from the cancel until the revert's
 *    popstate lands back at stablePosition (500ms cap as backstop);
 *  - replayBlockedTraversal: waits for settle, then router.go with
 *    the ORIGINAL delta — never a push.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Router } from 'vue-router'
import type * as LayersMod from '@/components/ui/layers'
import type * as BindingMod from '@/composables/useLayerRouter'

/** fresh module instances per test (installLayers is a singleton per
 *  module — resetModules gives each test its own binding + stack) */
let layers: typeof LayersMod
let binding: typeof BindingMod

type GuardReturn = boolean | Promise<unknown>
interface FakeRouter {
  beforeEach: Router['beforeEach']
  afterEach: Router['afterEach']
  go: ReturnType<typeof vi.fn>
  runBefore: (to: { path: string; name?: string }, from: { path: string; name?: string }) => GuardReturn[]
  runAfter: (to: { path: string; name?: string }, from: { path: string; name?: string }, failure?: unknown) => void
}

function fakeRouter(): FakeRouter {
  const be: Array<(to: never, from: never) => GuardReturn> = []
  const ae: Array<(to: never, from: never, failure?: unknown) => void> = []
  const r = {
    beforeEach: (fn: never) => {
      be.push(fn)
    },
    afterEach: (fn: never) => {
      ae.push(fn)
    },
    go: vi.fn((d: number) => window.history.go(d)),
    runBefore: (to: { path: string; name?: string }, from: { path: string; name?: string }) =>
      be.map((g) => g(to as never, from as never)),
    runAfter: (to: { path: string; name?: string }, from: { path: string; name?: string }, failure?: unknown) => {
      for (const h of ae) h(to as never, from as never, failure)
    },
  } as unknown as FakeRouter
  return r
}

interface Entry {
  position: number
  back: string | null
}

function pushEntry(e: Entry, url: string): void {
  window.history.pushState({ position: e.position, back: e.back }, '', url)
}

async function popOnce(): Promise<void> {
  await new Promise<void>((resolve) => window.addEventListener('popstate', () => resolve(), { once: true }))
}

/** a REAL Back through jsdom history (popstate awaited) */
async function goBack(): Promise<void> {
  const p = popOnce()
  window.history.back()
  await p
}

beforeEach(async () => {
  vi.resetModules()
  layers = (await import('@/components/ui/layers')) as typeof LayersMod
  binding = (await import('@/composables/useLayerRouter')) as typeof BindingMod
  document.body.innerHTML = '<div id="app">app</div>'
  // a fresh 3-entry history: /a(0) → /b(1) → /c(2), sitting at /c
  window.history.replaceState({ position: 0, back: null }, '', '/a')
  pushEntry({ position: 1, back: '/a' }, '/b')
  pushEntry({ position: 2, back: '/b' }, '/c')
})

describe('installLayers — the fix-round dirty contracts (never silently discarded)', () => {
  it('a same-path query replace over a DIRTY layer: the guard passes, afterEach runs, the layer SURVIVES', () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    let dirty = true
    const closed: string[] = []
    const pop = layers.pushLayer({
      id: 'q-dirty',
      dirty: () => dirty,
      onDirtyAsk: () => {},
      close: () => {
        closed.push('q-dirty')
        layers.popLayer(pop)
      },
    })
    expect(r.runBefore({ path: '/c' }, { path: '/c' })).toEqual([true]) // a query step passes the guard
    r.runAfter({ path: '/c' }, { path: '/c' }) // CONFIRMED — closeTransient runs here
    expect(closed).toEqual([]) // the dirty layer survived the transient close
    expect(layers.openLayers()).toHaveLength(1)
    dirty = false
    layers.popLayer(pop)
  })

  it('Back blocked by a NON-URL dirty layer records NO replay delta (the Discard IS the close)', async () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    let dirty = true
    const dlg = layers.pushLayer({ id: 'nb', dirty: () => dirty, onDirtyAsk: () => {}, close: () => layers.popLayer(dlg) })
    await goBack() // /c → /b
    expect(r.runBefore({ path: '/b' }, { path: '/c' })).toEqual([false]) // blocked with the ask
    expect(binding.lastBlockedDelta()).toBeNull() // replaying go(-1) after Discard would close ANOTHER layer
    r.runAfter({ path: '/b' }, { path: '/c' }, {})
    dirty = false
    layers.popLayer(dlg) // "Discard"
    const revert = popOnce()
    window.history.go(1)
    await revert
    expect(await binding.replayBlockedTraversal()).toBe(false) // nothing outstanding
    expect(r.go).not.toHaveBeenCalled()
  })

  it('Back blocked by a DIRTY URL-BACKED layer records the replay delta (Discard navigates)', async () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    let dirty = true
    const sheet = layers.pushLayer({
      id: 'ub',
      urlBacked: true,
      dirty: () => dirty,
      onDirtyAsk: () => {},
      close: () => layers.popLayer(sheet),
    })
    await goBack() // /c → /b
    expect(r.runBefore({ path: '/b' }, { path: '/c' })).toEqual([false]) // asked, not passed
    expect(binding.lastBlockedDelta()).toBe(-1) // the traversal itself closes it — Discard replays
    r.runAfter({ path: '/b' }, { path: '/c' }, {})
    dirty = false
    layers.popLayer(sheet) // "Discard"
    const revert = popOnce()
    window.history.go(1)
    await revert
    expect(await binding.replayBlockedTraversal()).toBe(true)
    expect(r.go).toHaveBeenCalledWith(-1)
    await popOnce() // the go lands; consume its popstate
  })
})

describe('installLayers — the position-delta guard', () => {
  it('the guard returns a plain boolean synchronously (never a promise)', () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    const results = r.runBefore({ path: '/c' }, { path: '/c' })
    expect(results).toEqual([true])
    for (const res of results) expect(res).toBe(true) // typeof boolean
  })

  it('a push (delta 0) passes a clean stack; the confirmed afterEach transient-closes', () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    const closed: string[] = []
    const pop = layers.pushLayer({ id: 'pop', close: () => { closed.push('pop'); layers.popLayer(pop) } })
    // a push to a new page: guard sees the CURRENT entry (position 2,
    // stable 2 — the write happens after the guards)
    expect(r.runBefore({ path: '/d' }, { path: '/c' })).toEqual([true])
    // vue-router writes the entry, then afterEach (failure undefined)
    pushEntry({ position: 3, back: '/c' }, '/d')
    r.runAfter({ path: '/d' }, { path: '/c' })
    expect(closed).toEqual(['pop']) // the transient close ran
    expect(layers.openLayers()).toHaveLength(0)
  })

  it('Back closes ONE non-URL layer and cancels; the cancelled afterEach folds nothing', async () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    const closed: string[] = []
    const a = layers.pushLayer({ id: 'a', close: () => { closed.push('a'); layers.popLayer(a) } })
    const b = layers.pushLayer({ id: 'b', close: () => { closed.push('b'); layers.popLayer(b) } })

    const p = popOnce()
    window.history.back() // to /b — position 1, stable 2 → delta −1
    await p
    expect(r.runBefore({ path: '/b' }, { path: '/c' })).toEqual([false])
    expect(closed).toEqual(['b']) // ONE layer
    expect(layers.isSettling()).toBe(true)

    // vue-router issues the revert go(+1) AFTER the guard false; then
    // afterEach fires with the failure set
    const revert = popOnce()
    window.history.go(1)
    await revert
    r.runAfter({ path: '/b' }, { path: '/c' }, {}) // failure !== undefined
    // the cancelled afterEach never transient-closed layer a:
    expect(closed).toEqual(['b'])
    // the revert landed back at stable (position 2): settle ended
    expect(layers.isSettling()).toBe(false)
    layers.popLayer(a)
  })

  it('the double-Back race: two Backs 30ms apart close exactly two layers', async () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    const closed: string[] = []
    const a = layers.pushLayer({ id: 'a', close: () => { closed.push('a'); layers.popLayer(a) } })
    const b = layers.pushLayer({ id: 'b', close: () => { closed.push('b'); layers.popLayer(b) } })
    const c = layers.pushLayer({ id: 'c', close: () => { closed.push('c'); layers.popLayer(c) } })

    // Back 1: /c → /b
    await goBack()
    expect(r.runBefore({ path: '/b' }, { path: '/c' })).toEqual([false])
    expect(closed).toEqual(['c'])
    r.runAfter({ path: '/b' }, { path: '/c' }, {})
    // vue-router's revert for Back 1 lands us back at /c
    const revert1 = popOnce()
    window.history.go(1)
    await revert1

    // 30ms later, Back 2 — during what would be a settle window if the
    // revert had NOT landed (it did): still one more close
    await new Promise((res) => setTimeout(res, 30))
    await goBack()
    expect(r.runBefore({ path: '/b' }, { path: '/c' })).toEqual([false])
    expect(closed).toEqual(['c', 'b'])
    r.runAfter({ path: '/b' }, { path: '/c' }, {})
    const revert2 = popOnce()
    window.history.go(1)
    await revert2

    expect(closed).toEqual(['c', 'b']) // exactly two, a still open
    expect(window.location.pathname).toBe('/c') // URL unchanged
    layers.popLayer(a)
  })

  it('Back with ONLY URL-backed layers passes (the navigation closes them)', async () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    const sheet = layers.pushLayer({ id: 'sheet', urlBacked: true, close: () => layers.popLayer(sheet) })
    await goBack()
    expect(r.runBefore({ path: '/b' }, { path: '/c' })).toEqual([true])
    r.runAfter({ path: '/b' }, { path: '/c' })
    expect(layers.openLayers().map((l) => l.id)).toEqual(['sheet']) // still open — ITS close is the route's business
    layers.popLayer(sheet)
    // restore the timeline for the next test
    const fwd = popOnce()
    window.history.forward()
    await fwd
  })

  it('Forward passes a clean stack and transient-closes in afterEach; a dirty layer blocks Forward with the ask', async () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    // /c → real back to /a (clean), then a Forward to /b
    await goBack() // /b
    await goBack() // /a
    r.runAfter({ path: '/a' }, { path: '/c' }) // confirmed — stable now 0
    const closed: string[] = []
    const pop = layers.pushLayer({ id: 'f-pop', close: () => { closed.push('f-pop'); layers.popLayer(pop) } })
    const fwd = popOnce()
    window.history.forward() // /a → /b — position 1, stable 0 → delta +1
    await fwd
    expect(r.runBefore({ path: '/b' }, { path: '/a' })).toEqual([true]) // never intercepted clean
    r.runAfter({ path: '/b' }, { path: '/a' })
    expect(closed).toEqual(['f-pop']) // closeTransient ran on the confirmed navigation

    // dirty: Forward is blocked like a push — no silent discard
    const ask = vi.fn()
    let dirty = true
    const dlg = layers.pushLayer({ id: 'f-dirty', dirty: () => dirty, onDirtyAsk: ask, close: () => layers.popLayer(dlg) })
    const fwd2 = popOnce()
    window.history.forward() // /b → /c
    await fwd2
    expect(r.runBefore({ path: '/c' }, { path: '/b' })).toEqual([false])
    expect(ask).toHaveBeenCalledOnce()
    r.runAfter({ path: '/c' }, { path: '/b' }, {})
    expect(layers.openLayers().map((l) => l.id)).toEqual(['f-dirty']) // still open
    const revert = popOnce()
    window.history.go(-1)
    await revert
    dirty = false
    layers.popLayer(dlg)
  })

  it('a page-changing push with a dirty layer asks and cancels; a query-only replace passes', () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    const ask = vi.fn()
    const dlg = layers.pushLayer({ id: 'd', dirty: () => true, onDirtyAsk: ask, close: () => layers.popLayer(dlg) })
    // a push to another page (delta 0 — the entry has not changed yet)
    expect(r.runBefore({ path: '/d' }, { path: '/c' })).toEqual([false])
    expect(ask).toHaveBeenCalledOnce()
    r.runAfter({ path: '/d' }, { path: '/c' }, {})
    expect(layers.openLayers()).toHaveLength(1)
    // a query-only replace on the same path passes (selection steps,
    // filter replaces, the styleguide's ?s= writers)
    expect(r.runBefore({ path: '/c' }, { path: '/c' })).toEqual([true])
    layers.popLayer(dlg)
  })

  it('replayBlockedTraversal re-issues the ORIGINAL traversal delta via router.go, never a push', async () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    const ask = vi.fn()
    let dirty = true
    // URL-backed: its Discard closes it THROUGH the navigation, so the
    // traversal is replayed (a non-URL layer's Discard IS the close)
    const sheet = layers.pushLayer({ id: 'rd', urlBacked: true, dirty: () => dirty, onDirtyAsk: ask, close: () => layers.popLayer(sheet) })

    await goBack() // /c → /b
    expect(r.runBefore({ path: '/b' }, { path: '/c' })).toEqual([false])
    r.runAfter({ path: '/b' }, { path: '/c' }, {})
    expect(binding.lastBlockedDelta()).toBe(-1)

    // "Discard": the layer closes, then the replay
    dirty = false
    layers.popLayer(sheet)
    // land the cancelled traversal's revert so settle ends
    const revert = popOnce()
    window.history.go(1)
    await revert
    expect(layers.isSettling()).toBe(false)

    await binding.replayBlockedTraversal()
    expect(r.go).toHaveBeenCalledWith(-1) // the original delta, a go — never a push
    await popOnce() // the go lands; consume its popstate
    expect(window.location.pathname).toBe('/b') // the traversal completed
  })

  it('replayBlockedTraversal is a no-op after a blocked PUSH (nothing to replay)', async () => {
    const r = fakeRouter()
    binding.installLayers(r as unknown as Router)
    const dlg = layers.pushLayer({ id: 'pd', dirty: () => true, close: () => layers.popLayer(dlg) })
    expect(r.runBefore({ path: '/d' }, { path: '/c' })).toEqual([false])
    expect(binding.lastBlockedDelta()).toBeNull()
    expect(await binding.replayBlockedTraversal()).toBe(false)
    layers.popLayer(dlg)
  })
})
