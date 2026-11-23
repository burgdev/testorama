/**
 * useSelectionRoute + useOverlayRoute law tests (add-design-system
 * S-N, DESIGN.md §7.1/§7.3/§7.4): push from the overview, replace on
 * step, close to the overview; the fs grammar's open/step/close; the
 * session flags surviving every writer; and the first-entry base seed.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createRouter, createMemoryHistory, type Router } from 'vue-router'
import { routes } from '@/router/routes'
import { useSelectionRoute } from '@/composables/useSelectionRoute'
import { useOverlayRoute, parseFs, __resetOverlaySeed } from '@/composables/useOverlayRoute'
import { __resetZenSeed } from '@/composables/useZen'

let router: Router
let captured: Record<string, unknown> = {}

/** mount a probe that runs the composables and exposes them */
async function boot(at: string, run: () => void): Promise<void> {
  router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(at)
  await router.isReady()
  const probe = {
    setup() {
      run()
    },
    render: () => null,
  }
  mount(probe, { global: { plugins: [createPinia(), router] } })
  await flushPromises()
}

beforeEach(() => {
  __resetZenSeed()
  __resetOverlaySeed()
  captured = {}
  // a NON-first entry by default (the seed tests set their own state)
  window.history.replaceState({ position: 2, back: '/before' }, '', '')
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('parseFs — the ?fs= grammar', () => {
  it('parses <kind>:<key>', () => {
    expect(parseFs('trace:rid-1')).toEqual({ kind: 'trace', key: 'rid-1' })
    expect(parseFs('att:9f2a')).toEqual({ kind: 'att', key: '9f2a' })
    expect(parseFs('fixture:demo')).toEqual({ kind: 'fixture', key: 'demo' })
  })
  it('a malformed value selects nothing (the URL is the truth)', () => {
    expect(parseFs(undefined)).toBeNull()
    expect(parseFs('')).toBeNull()
    expect(parseFs('trace')).toBeNull() // no key
    expect(parseFs(':key')).toBeNull() // no kind
    expect(parseFs('Trace:key')).toBeNull() // kinds are lowercase
    expect(parseFs('a b:key')).toBeNull()
  })
})

describe('useSelectionRoute — the Select law (§7.1)', () => {
  it('open PUSHES from the overview state; step REPLACES between items', async () => {
    await boot('/spaces/general/projects/demo/defects?zen=1', () => {
      captured.sel = useSelectionRoute({ key: 'sel' })
    })
    const sel = captured.sel as ReturnType<typeof useSelectionRoute>
    const pushSpy = vi.spyOn(router, 'push')
    const replaceSpy = vi.spyOn(router, 'replace')
    sel.open('id-1')
    await flushPromises()
    expect(pushSpy).toHaveBeenCalledTimes(1) // from the overview: a new place
    expect(router.currentRoute.value.query.sel).toBe('id-1')
    sel.step('id-2')
    await flushPromises()
    expect(replaceSpy).toHaveBeenCalledTimes(1) // stepping: one Back returns
    expect(router.currentRoute.value.query.sel).toBe('id-2')
    // the session flags survived both writes
    expect(router.currentRoute.value.query.zen).toBe('1')
  })

  it('open on an existing selection replaces (the auto law)', async () => {
    await boot('/spaces/general/projects/demo/defects?sel=id-1', () => {
      captured.sel = useSelectionRoute({ key: 'sel' })
    })
    const sel = captured.sel as ReturnType<typeof useSelectionRoute>
    const replaceSpy = vi.spyOn(router, 'replace')
    sel.open('id-2')
    await flushPromises()
    expect(replaceSpy).toHaveBeenCalledTimes(1)
    expect(router.currentRoute.value.query.sel).toBe('id-2')
  })

  it('close pushes the overview (the base URL, other keys riding)', async () => {
    await boot('/spaces/general/projects/demo/defects?sel=id-1&q=x', () => {
      captured.sel = useSelectionRoute({ key: 'sel' })
    })
    const sel = captured.sel as ReturnType<typeof useSelectionRoute>
    sel.close()
    await flushPromises()
    expect(router.currentRoute.value.query.sel).toBeUndefined()
    expect(router.currentRoute.value.query.q).toBe('x')
  })

  it('the first-entry seed: a deep-linked selection lands on a REAL base entry', async () => {
    window.history.replaceState({ position: 0, back: null }, '', '')
    await boot('/spaces/general/projects/demo/defects?sel=id-1', () => {
      captured.sel = useSelectionRoute({ key: 'sel' })
    })
    const sel = captured.sel as ReturnType<typeof useSelectionRoute>
    await flushPromises()
    // the deep link still reads selected (the seed pushed it back)
    expect(sel.selected.value).toBe('id-1')
    expect(router.currentRoute.value.query.sel).toBe('id-1')
    // and the base entry exists beneath: Back (memory history) drops sel
    await router.back()
    await flushPromises()
    expect(router.currentRoute.value.query.sel).toBeUndefined()
  })

  it('a non-first entry never seeds', async () => {
    await boot('/spaces/general/projects/demo/defects?sel=id-1', () => {
      captured.sel = useSelectionRoute({ key: 'sel' })
    })
    const sel = captured.sel as ReturnType<typeof useSelectionRoute>
    expect(sel.selected.value).toBe('id-1')
    expect(router.currentRoute.value.query.sel).toBe('id-1')
  })
})

describe('useOverlayRoute — the fs rung (§7.4)', () => {
  it('openOverlay pushes, stepOverlay replaces, flags survive', async () => {
    await boot('/spaces/general/projects/demo/testruns/r1/report?zen=1&show=hidden', () => {
      captured.ov = useOverlayRoute()
    })
    const ov = captured.ov as ReturnType<typeof useOverlayRoute>
    const pushSpy = vi.spyOn(router, 'push')
    const replaceSpy = vi.spyOn(router, 'replace')
    ov.openOverlay('trace', 'rid-1')
    await flushPromises()
    expect(pushSpy).toHaveBeenCalledTimes(1)
    expect(router.currentRoute.value.query.fs).toBe('trace:rid-1')
    expect(ov.overlay.value).toEqual({ kind: 'trace', key: 'rid-1' })
    ov.stepOverlay('att', '9f2a')
    await flushPromises()
    expect(replaceSpy).toHaveBeenCalledTimes(1)
    expect(router.currentRoute.value.query.fs).toBe('att:9f2a')
    expect(router.currentRoute.value.query.zen).toBe('1')
    expect(router.currentRoute.value.query.show).toBe('hidden')
  })

  it('closeOverlay replaces the flag off when back is foreign', async () => {
    await boot('/spaces/general/projects/demo/testruns/r1/report?fs=trace:rid-1', () => {
      captured.ov = useOverlayRoute()
    })
    const ov = captured.ov as ReturnType<typeof useOverlayRoute>
    window.history.replaceState({ position: 3, back: '/other' }, '', '')
    await ov.closeOverlay()
    await flushPromises()
    expect(router.currentRoute.value.query.fs).toBeUndefined()
  })

  it('the first-entry deep link seeds the base entry: Back lands on the overview', async () => {
    window.history.replaceState({ position: 0, back: null }, '', '')
    await boot('/spaces/general/projects/demo/testruns/r1/report?fs=trace:rid-1&zen=1', () => {
      captured.ov = useOverlayRoute()
    })
    const ov = captured.ov as ReturnType<typeof useOverlayRoute>
    await flushPromises()
    expect(ov.isOpen.value).toBe(true)
    expect(router.currentRoute.value.query.fs).toBe('trace:rid-1')
    await router.back()
    await flushPromises()
    // the overview state: no fs (the seed dropped the deep-link flags)
    expect(router.currentRoute.value.query.fs).toBeUndefined()
    expect(router.currentRoute.value.query.zen).toBeUndefined()
  })

  it('openOverlay captures the anchor rect for the grow animation', async () => {
    await boot('/spaces/general/projects/demo/testruns/r1/report', () => {
      captured.ov = useOverlayRoute()
    })
    const ov = captured.ov as ReturnType<typeof useOverlayRoute>
    const anchor = document.createElement('button')
    document.body.append(anchor)
    ov.openOverlay('trace', 'r', anchor)
    await flushPromises()
    // the layer stack consumed it on the TorFullscreen's open — here we
    // only assert the write happened without error; the rect path is
    // covered by the TorFullscreen component tests
    expect(router.currentRoute.value.query.fs).toBe('trace:r')
    anchor.remove()
  })
})
