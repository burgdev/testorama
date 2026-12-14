/**
 * viewport tiers (fable Block 0 R1, §2.1 THE MOBILE LAW): useViewport
 * is the ONE source every surface reads its tier from. The contract:
 *
 *   compact  ≤ 640    (max-width: 640px)
 *   narrow   641–1023 ((min-width: 641px) and (max-width: 1023px))
 *   wide     ≥ 1024   — derived, and the default when matchMedia is
 *                       unavailable (jsdom, exotic embedders): a
 *                       featureless environment gets the desktop
 *                       posture, exactly like the shell's old rail
 *                       query defaulted wide
 *
 * The stubs below replace window.matchMedia with hand-rolled
 * MediaQueryLists so the spec drives the tiers without a layout
 * engine (jsdom computes no real media queries).
 */
import { describe, expect, it, vi, afterEach } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount, type VueWrapper } from '@vue/test-utils'
import { flushPromises } from '@vue/test-utils'
import { COMPACT_MAX, NARROW_MAX, useViewport, type ViewportTiers } from '@/lib/viewport'

/** a steerable MediaQueryList stand-in: fire() is the browser's
 *  'change' event (matches + listeners in one step) */
function makeMql(initial: boolean) {
  const listeners = new Set<(e: { matches: boolean }) => void>()
  return {
    matches: initial,
    addEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.add(fn)
    }),
    removeEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.delete(fn)
    }),
    fire(matches: boolean) {
      this.matches = matches
      for (const fn of listeners) fn({ matches })
    },
  }
}

/** the two queries useViewport wires, routed to their own mql */
function stubMedia(compactMql: ReturnType<typeof makeMql>, narrowMql: ReturnType<typeof makeMql>) {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) =>
      query.includes(`max-width: ${COMPACT_MAX}px)`) ? compactMql : narrowMql,
    ),
  )
}

function mountHost(): { w: VueWrapper; tiers: ViewportTiers } {
  let tiers!: ViewportTiers
  const w = mount(
    defineComponent({
      setup() {
        tiers = useViewport()
        return () => h('div')
      },
    }),
  )
  return { w, tiers }
}

describe('useViewport (Block 0 R1 — the tier law)', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('exports the two tier boundaries the CSS lint pins (640 / 1023)', () => {
    expect(COMPACT_MAX).toBe(640)
    expect(NARROW_MAX).toBe(1023)
  })

  it('defaults WIDE when matchMedia is unavailable (jsdom, exotic embedders)', () => {
    vi.stubGlobal('matchMedia', undefined)
    const { tiers, w } = mountHost()
    expect(tiers.compact.value).toBe(false)
    expect(tiers.narrow.value).toBe(false)
    expect(tiers.wide.value).toBe(true)
    w.unmount()
  })

  it('compact tier: (max-width: 640px) matches → compact only, wide false', async () => {
    const compactMql = makeMql(true)
    stubMedia(compactMql, makeMql(false))
    const { tiers, w } = mountHost()
    await flushPromises()
    expect(tiers.compact.value).toBe(true)
    expect(tiers.narrow.value).toBe(false)
    expect(tiers.wide.value).toBe(false)
    w.unmount()
  })

  it('narrow tier: 641–1023 matches → narrow only (the shell mini-rail tier)', async () => {
    const compactMql = makeMql(false)
    const narrowMql = makeMql(true)
    stubMedia(compactMql, narrowMql)
    const { tiers, w } = mountHost()
    await flushPromises()
    expect(tiers.compact.value).toBe(false)
    expect(tiers.narrow.value).toBe(true)
    expect(tiers.wide.value).toBe(false)
    w.unmount()
  })

  it('wide tier: no query matches → wide', async () => {
    stubMedia(makeMql(false), makeMql(false))
    const { tiers, w } = mountHost()
    await flushPromises()
    expect(tiers.compact.value).toBe(false)
    expect(tiers.narrow.value).toBe(false)
    expect(tiers.wide.value).toBe(true)
    w.unmount()
  })

  it('change events flip the tier live (a resize crossing 1024 goes narrow→wide)', async () => {
    const compactMql = makeMql(false)
    const narrowMql = makeMql(true)
    stubMedia(compactMql, narrowMql)
    const { tiers, w } = mountHost()
    await flushPromises()
    expect(tiers.narrow.value).toBe(true)

    narrowMql.fire(false) // the viewport grew past 1023
    expect(tiers.narrow.value).toBe(false)
    expect(tiers.wide.value).toBe(true)
    expect(tiers.compact.value).toBe(false)

    compactMql.fire(true) // and shrunk under 641
    expect(tiers.compact.value).toBe(true)
    expect(tiers.wide.value).toBe(false)
    w.unmount()
  })

  it('drops its matchMedia listeners on unmount (no tier leaks across surfaces)', async () => {
    const compactMql = makeMql(false)
    const narrowMql = makeMql(true)
    stubMedia(compactMql, narrowMql)
    const { w } = mountHost()
    await flushPromises()
    w.unmount()
    expect(compactMql.removeEventListener).toHaveBeenCalledWith('change', expect.any(Function))
    expect(narrowMql.removeEventListener).toHaveBeenCalledWith('change', expect.any(Function))
    // after unwiring, a stray event changes nothing (refs still exist)
    const before = narrowMql.matches
    narrowMql.fire(!before)
    expect(narrowMql.removeEventListener).toHaveBeenCalledTimes(1)
  })
})
