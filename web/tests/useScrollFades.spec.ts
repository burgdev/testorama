/**
 * useScrollFades spec (fix-one-shell M5): the ONE tab-strip overflow
 * affordance, extracted from DefectView's C3 pattern and shared with
 * the report's pane tabs. jsdom lays nothing out, so the strip's
 * scrollWidth/clientWidth/scrollLeft are driven by hand and the
 * composable's re-reads (scroll events, ref swaps) are asserted on the
 * data-scroll grammar the CSS masks key on.
 */
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, ref } from 'vue'
import { mount } from '@vue/test-utils'
import { useScrollFades } from '@/composables/useScrollFades'

/** a strip whose geometry is scriptable (jsdom has no layout) */
function makeStrip() {
  const geo = { scrollWidth: 300, clientWidth: 100, scrollLeft: 0 }
  const el = document.createElement('div')
  Object.defineProperty(el, 'scrollWidth', { get: () => geo.scrollWidth })
  Object.defineProperty(el, 'clientWidth', { get: () => geo.clientWidth })
  Object.defineProperty(el, 'scrollLeft', { get: () => geo.scrollLeft, set: (v: number) => { geo.scrollLeft = v } })
  for (let i = 0; i < 3; i++) el.appendChild(document.createElement('button'))
  return { el, geo }
}

/** mount a host that pipes the element into the composable */
function mountHost(el: HTMLElement | null) {
  const seen: string[] = []
  const Host = defineComponent({
    setup() {
      const r = ref<HTMLElement | null>(el)
      const state = useScrollFades(r)
      // record every state change (watchEffect-free: push in a watcher)
      let last = ''
      return () => {
        if (state.value !== last) {
          last = state.value
          seen.push(last)
        }
        return h('div', { 'data-state': state.value })
      }
    },
  })
  const w = mount(Host, { attachTo: document.body })
  return { w, seen, host: () => w.find('[data-state]') }
}

describe('useScrollFades (the M5 overflow affordance)', () => {
  it('everything fits: none (no fade)', () => {
    const { el, geo } = makeStrip()
    geo.scrollWidth = 100
    const { host } = mountHost(el)
    expect(host().attributes('data-state')).toBe('none')
  })

  it('overflow at the start: start (fade the right edge)', () => {
    const { el } = makeStrip()
    const { host } = mountHost(el)
    expect(host().attributes('data-state')).toBe('start')
  })

  it('mid-strip: middle (both edges fade)', () => {
    const { el } = makeStrip()
    el.scrollLeft = 50
    const { host } = mountHost(el)
    expect(host().attributes('data-state')).toBe('middle')
  })

  it('scrolled to the far end: end (fade the left edge)', () => {
    const { el } = makeStrip()
    el.scrollLeft = 200 // scrollWidth 300 - clientWidth 100
    const { host } = mountHost(el)
    expect(host().attributes('data-state')).toBe('end')
  })

  it('a scroll gesture re-reads the position (the passive listener)', async () => {
    const { el } = makeStrip()
    const { host } = mountHost(el)
    expect(host().attributes('data-state')).toBe('start')
    el.scrollLeft = 200
    el.dispatchEvent(new Event('scroll'))
    await vi.waitFor(() => expect(host().attributes('data-state')).toBe('end'))
  })

  it('the listeners ride the ref: a strip that mounts late (the loading branch first) attaches on arrival', async () => {
    const { el } = makeStrip()
    const r = ref<HTMLElement | null>(null)
    const state = useScrollFades(r)
    expect(state.value).toBe('none') // no strip yet: no crash, no fade
    r.value = el
    await vi.waitFor(() => expect(state.value).toBe('start'))
  })
})
