/**
 * THE PILL'S RESERVE (improve-dashboards-2 design 1, R1.4; pin 11's unit
 * half): the pill's box plus its right inset above 640, read from the
 * pill's own root (`.tor-zen-pill`); 0 at 640 and below and with no
 * pill. The two rows' spacers (the strip's, the bar's: DB2-Z) bind it.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { useZenPillReserve, zenPillReserveOf, ZEN_PILL_HOOK } from '@/components/dashboards/zenPillReserve'

/** a pill whose box is steered: left/width at a viewport (the fixed corner) */
function pillAt(left: number, width: number): HTMLElement {
  const el = document.createElement('div')
  el.className = 'tor-zen-pill'
  el.getBoundingClientRect = () => ({ left, width, right: left + width, top: 8, bottom: 40, height: 32, x: left, y: 8, toJSON: () => ({}) }) as DOMRect
  document.body.appendChild(el)
  return el
}

const setWidth = (w: number): void => {
  Object.defineProperty(window, 'innerWidth', { configurable: true, writable: true, value: w })
}

class FakeRO {
  static last: FakeRO | null = null
  disconnected = false
  constructor(public cb: () => void) {
    FakeRO.last = this
  }
  observe(): void {}
  disconnect(): void {
    this.disconnected = true
  }
}

afterEach(() => {
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
  FakeRO.last = null
  setWidth(1024)
})

describe('pin 11 (unit half) — the reserve is the pill’s box plus its right inset', () => {
  it('the hook is the pill’s own class', () => {
    expect(ZEN_PILL_HOOK).toBe('.tor-zen-pill')
  })

  it('at 1024: the pill 120 wide ending 16 from the right edge reserves 136; a box that moves moves the reserve', () => {
    const pill = pillAt(1024 - 16 - 120, 120)
    expect(zenPillReserveOf(pill, 1024)).toBe(136)
    const wider = pillAt(1024 - 16 - 150, 150)
    expect(zenPillReserveOf(wider, 1024)).toBe(166)
  })

  it('0 at 640 and below (the pill sits bottom right there), 0 with no pill, not connected or not laid out', () => {
    const pill = pillAt(500, 120)
    expect(zenPillReserveOf(pill, 640)).toBe(0)
    expect(zenPillReserveOf(pill, 390)).toBe(0)
    expect(zenPillReserveOf(pill, 641)).toBeGreaterThan(0)
    expect(zenPillReserveOf(null, 1024)).toBe(0)
    pill.remove()
    expect(zenPillReserveOf(pill, 1024)).toBe(0)
    expect(zenPillReserveOf(pillAt(0, 0), 1024)).toBe(0)
  })
})

describe('the composable reads the pill once zen mounts it, re-reads on resize, lets go with zen', () => {
  function harness(active: { value: boolean }) {
    let reserve!: ReturnType<typeof useZenPillReserve>
    const C = defineComponent({
      setup() {
        reserve = useZenPillReserve(() => active.value)
        return () => h('div', String(reserve.value))
      },
    })
    return { w: mount(C, { attachTo: document.body }), reserve: () => reserve.value }
  }

  it('zen on: the pill arrives in the flush, the reserve follows it; zen off: 0 and the observer disconnects', async () => {
    vi.stubGlobal('ResizeObserver', FakeRO)
    setWidth(1024)
    const active = ref(false)
    const { w, reserve } = harness(active)
    expect(reserve()).toBe(0)
    active.value = true
    pillAt(1024 - 16 - 120, 120)
    await nextTick()
    await flushPromises()
    expect(reserve()).toBe(136)
    // the pill's box changes: the observer's callback re-reads
    document.querySelector<HTMLElement>(ZEN_PILL_HOOK)!.getBoundingClientRect = () => ({ left: 1024 - 16 - 140, width: 140, right: 1024 - 16, top: 8, bottom: 40, height: 32, x: 0, y: 8, toJSON: () => ({}) }) as DOMRect
    FakeRO.last!.cb()
    expect(reserve()).toBe(156)
    // the viewport crosses to 640: no corner to keep
    setWidth(640)
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    expect(reserve()).toBe(0)
    setWidth(1024)
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    expect(reserve()).toBe(156)
    const ro = FakeRO.last!
    active.value = false
    await nextTick()
    await flushPromises()
    expect(reserve()).toBe(0)
    expect(ro.disconnected).toBe(true)
    w.unmount()
  })

  it('zen on with no pill mounted: 0, never a stale number', async () => {
    vi.stubGlobal('ResizeObserver', FakeRO)
    const active = ref(true)
    const { w, reserve } = harness(active)
    await nextTick()
    await flushPromises()
    expect(reserve()).toBe(0)
    w.unmount()
  })
})
