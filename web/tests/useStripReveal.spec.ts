/**
 * useStripReveal spec (openspec simplify-settings-sections, lot 2; R9, U6):
 * the one composable that brings a strip's open entry into view, shared by
 * the report's tab strip (PaneTabStrip), Settings' section strip and
 * Preferences'. jsdom lays nothing out, so a strip's geometry is scripted
 * here (scrollWidth, clientWidth, scrollBy and the rects) and each re-reveal
 * is read as a scrollBy call: the open entry changing, the strip resized, an
 * entry that comes late. PaneTabStrip's own cells (badgesAndNav,
 * caseDefectLinks, mobileDefectsLayout, intentTokenMigration) stay green
 * unedited; here it is mounted once, to pin that it wears the composable.
 *
 * The fade's cells are useScrollFades.spec's, unedited; the two lot 2 adds
 * are here: an entry that comes after the strip is drawn moves the fade.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick, ref, type Ref } from 'vue'
import { mount, type VueWrapper } from '@vue/test-utils'
import { useScrollFades } from '@/composables/useScrollFades'
import { useStripReveal } from '@/composables/useStripReveal'
import PaneTabStrip from '@/components/report/PaneTabStrip.vue'

/** the fade's width: the open entry stands clear of it */
const FADE_PX = 24

/** a scripted strip: jsdom has no layout, so the geometry is the test's own.
 *  `scrollBy` is recorded and moves the fake scrollLeft, which the entries'
 *  rects read back: the strip's alone, as in a browser */
function scriptStrip(el: HTMLElement, clientWidth: number, scrollWidth: number) {
  const geo = { clientWidth, scrollWidth, scrollLeft: 0 }
  const calls: { left: number; behavior?: string }[] = []
  Object.defineProperty(el, 'clientWidth', { get: () => geo.clientWidth, configurable: true })
  Object.defineProperty(el, 'scrollWidth', { get: () => geo.scrollWidth, configurable: true })
  Object.defineProperty(el, 'scrollLeft', {
    get: () => geo.scrollLeft,
    set: (v: number) => {
      geo.scrollLeft = v
    },
    configurable: true,
  })
  el.scrollBy = ((o: ScrollToOptions) => {
    calls.push({ left: o.left ?? 0, behavior: o.behavior })
    geo.scrollLeft = Math.max(0, Math.min(geo.scrollWidth - geo.clientWidth, geo.scrollLeft + (o.left ?? 0)))
  }) as typeof el.scrollBy
  const rect = (left: number, right: number) =>
    ({ left, right, top: 0, bottom: 44, width: right - left, height: 44, x: left, y: 0, toJSON: () => ({}) }) as DOMRect
  el.getBoundingClientRect = () => rect(0, geo.clientWidth)
  /** place an entry: its box in the content's own x */
  const place = (child: HTMLElement, at: number, width: number) => {
    child.getBoundingClientRect = () => rect(at - geo.scrollLeft, at - geo.scrollLeft + width)
  }
  return { geo, calls, place }
}

/** a strip of buttons, the first open */
function stripOf(clientWidth: number, scrollWidth: number, keys: string[]) {
  const el = document.createElement('div')
  const s = scriptStrip(el, clientWidth, scrollWidth)
  const children = keys.map((key, i) => {
    const b = document.createElement('button')
    b.dataset.key = key
    if (i === 0) b.setAttribute('data-open', '')
    el.appendChild(b)
    return b
  })
  return { el, ...s, children }
}

/** the fake ResizeObserver: what the composable watches is read back, and
 *  its callback is fired by hand (a resize) */
class FakeRO {
  static all: FakeRO[] = []
  seen = new Set<Element>()
  constructor(readonly cb: ResizeObserverCallback) {
    FakeRO.all.push(this)
  }
  observe(el: Element) {
    this.seen.add(el)
  }
  unobserve(el: Element) {
    this.seen.delete(el)
  }
  disconnect() {
    this.seen.clear()
  }
  fire() {
    this.cb([], this as unknown as ResizeObserver)
  }
}

beforeEach(() => {
  FakeRO.all = []
  vi.stubGlobal('ResizeObserver', FakeRO)
})
afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

/** a host that pipes the strip into the composable; `open` is the source
 *  the views pass (the open entry's key) */
function mountHost(strip: HTMLElement, open?: Ref<string>) {
  const Host = defineComponent({
    setup() {
      const r = ref<HTMLElement | null>(strip)
      useStripReveal(
        r,
        () => strip.querySelector<HTMLElement>('[data-open]'),
        open ? [open] : [],
      )
      return () => h('i')
    },
  })
  return mount(Host, { attachTo: document.body })
}

/** the fade's host, as useScrollFades.spec's: the state on an attribute */
function mountFadeHost(el: HTMLElement | null) {
  const Host = defineComponent({
    setup() {
      const state = useScrollFades(ref(el))
      return () => h('div', { 'data-state': state.value })
    },
  })
  const w = mount(Host, { attachTo: document.body })
  return () => w.find('[data-state]').attributes('data-state')
}

describe('useStripReveal (R9: the open entry in view, the strip alone moving, at once)', () => {
  it('the open entry beyond the far edge: the strip scrolls it clear of the fade', async () => {
    const s = stripOf(100, 300, ['a', 'b'])
    s.children[0]!.removeAttribute('data-open')
    s.children[1]!.setAttribute('data-open', '')
    s.place(s.children[1]!, 250, 50)
    mountHost(s.el)
    expect(s.calls, 'one scroll, by the strip alone').toEqual([{ left: 300 - 100 + FADE_PX, behavior: 'instant' }])
    expect(s.geo.scrollLeft, 'clamped to the strip').toBe(200)
  })

  it('the open entry behind the near edge, inside the fade: the strip scrolls back', async () => {
    const s = stripOf(100, 300, ['a', 'b'])
    s.place(s.children[0]!, 0, 50)
    s.geo.scrollLeft = 200
    mountHost(s.el)
    expect(s.calls).toEqual([{ left: -200 - FADE_PX, behavior: 'instant' }])
    expect(s.geo.scrollLeft, 'back to the start').toBe(0)
  })

  it('everything fits, or the entry stands clear: nothing moves', async () => {
    const fits = stripOf(300, 300, ['a'])
    mountHost(fits.el)
    expect(fits.calls, 'no overflow, no scroll').toEqual([])
    const clear = stripOf(100, 300, ['a'])
    clear.place(clear.children[0]!, 40, 30)
    mountHost(clear.el)
    expect(clear.calls, 'the entry already clear of the fade').toEqual([])
  })

  it('the open entry changes: revealed again, after the DOM', async () => {
    const s = stripOf(100, 300, ['a', 'b'])
    s.place(s.children[0]!, 40, 30)
    s.place(s.children[1]!, 250, 50)
    const open = ref('a')
    mountHost(s.el, open)
    expect(s.calls).toEqual([])
    s.children[0]!.removeAttribute('data-open')
    s.children[1]!.setAttribute('data-open', '')
    open.value = 'b'
    await nextTick()
    expect(s.calls, 'the strip followed the open entry').toEqual([{ left: 224, behavior: 'instant' }])
  })

  it('the strip is resized: it and every entry in it are watched, and the reveal follows', async () => {
    const s = stripOf(300, 300, ['a'])
    s.place(s.children[0]!, 250, 50)
    mountHost(s.el)
    expect(s.calls).toEqual([])
    const ro = FakeRO.all.at(-1)
    expect(ro, 'the composable keeps a ResizeObserver').toBeTruthy()
    expect(ro!.seen.has(s.el), 'the strip is watched').toBe(true)
    expect(ro!.seen.has(s.children[0]!), 'its entries are watched').toBe(true)
    s.geo.clientWidth = 100 // the pane narrowed: the entry stands beyond the far edge
    ro!.fire()
    expect(s.calls, 'the strip brought the entry back in view').toEqual([{ left: 224, behavior: 'instant' }])
  })

  it('an entry comes late: revealed again, and watched from then', async () => {
    const s = stripOf(100, 100, ['a'])
    s.place(s.children[0]!, 0, 100)
    mountHost(s.el)
    expect(s.calls).toEqual([])
    // the scope's list changes under the open section: new entries stand in
    // the strip and the open one now lies beyond the far edge
    s.geo.scrollWidth = 300
    s.children[0]!.removeAttribute('data-open')
    const late = document.createElement('button')
    late.setAttribute('data-open', '')
    s.el.appendChild(late)
    s.place(late, 250, 50)
    await vi.waitFor(() => expect(s.calls.length, 'the strip revealed the late entry').toBe(1))
    expect(s.calls[0]).toEqual({ left: 224, behavior: 'instant' })
    expect(FakeRO.all.at(-1)!.seen.has(late), 'the late entry is watched too').toBe(true)
  })

  /** a strip that states a scroll-padding (or none), and whether the focus it
   *  takes is the keyboard's */
  function focusable(padding: string, keyboard: boolean) {
    vi.spyOn(window, 'getComputedStyle').mockReturnValue({ scrollPaddingLeft: padding } as CSSStyleDeclaration)
    const s = stripOf(100, 300, ['a', 'b'])
    s.place(s.children[0]!, 40, 30)
    s.place(s.children[1]!, 80, 50)
    s.children[1]!.matches = (selector: string) => selector === ':focus-visible' && keyboard
    return s
  }
  const focus = (el: HTMLElement) => el.dispatchEvent(new FocusEvent('focusin', { bubbles: true }))

  it('an entry focused by the keyboard is brought clear of the strip\'s scroll-padding', () => {
    const s = focusable('24px', true)
    mountHost(s.el)
    focus(s.children[1]!)
    expect(s.calls).toEqual([{ left: 80 + 50 - 100 + FADE_PX, behavior: 'instant' }])
  })

  it('a pointer\'s focus, or a strip that states no padding, moves nothing', () => {
    const pointer = focusable('24px', false)
    mountHost(pointer.el)
    focus(pointer.children[1]!)
    expect(pointer.calls, 'the entry stays under the finger').toEqual([])
    const bare = focusable('auto', true)
    mountHost(bare.el)
    focus(bare.children[1]!)
    expect(bare.calls, 'the report\'s strip states none').toEqual([])
  })

  it('on unmount the observers and the focus listener are gone', async () => {
    const s = focusable('24px', true)
    const w = mountHost(s.el)
    const ro = FakeRO.all.at(-1)!
    expect(ro.seen.size, 'the strip and its entries were watched').toBe(3)
    w.unmount()
    expect(ro.seen.size, 'the ResizeObserver let go').toBe(0)
    focus(s.children[1]!)
    expect(s.calls, 'no focus listener').toEqual([])
    const late = document.createElement('button')
    late.setAttribute('data-open', '')
    s.children[0]!.removeAttribute('data-open')
    s.place(late, 250, 50)
    s.el.appendChild(late)
    await new Promise((done) => setTimeout(done, 0))
    expect(s.calls, 'no MutationObserver: a late entry is nobody\'s').toEqual([])
  })

  it('PaneTabStrip wears it: a tab switch brings the open tab in', async () => {
    const w = mount(PaneTabStrip, {
      props: {
        tabs: [
          { key: 'overview', label: 'Overview' },
          { key: 'defects', label: 'Defects' },
        ],
        modelValue: 'overview',
        label: 'Report sections',
        idPrefix: 'pane-tab',
      },
      attachTo: document.body,
    }) as VueWrapper
    const strip = w.element as HTMLElement
    const s = scriptStrip(strip, 100, 300)
    s.place(strip.querySelector<HTMLElement>('[data-testid="pane-tab-overview"]')!, 0, 80)
    s.place(strip.querySelector<HTMLElement>('[data-testid="pane-tab-defects"]')!, 250, 50)
    await nextTick()
    expect(s.calls, 'on arrival the open tab stands at the start: the strip is asked back by the fade, and clamps').toEqual([{ left: -FADE_PX, behavior: 'instant' }])
    expect(s.geo.scrollLeft, 'clamped at the start').toBe(0)
    await w.setProps({ modelValue: 'defects' })
    expect(s.calls[1], 'the open tab scrolled into the strip').toEqual({ left: 224, behavior: 'instant' })
    w.unmount()
  })
})

describe('useScrollFades: the entries that come and go (lot 2, R9)', () => {
  it('an entry that comes late moves the fade: none, then the right edge', async () => {
    const el = document.createElement('div')
    const geo = { scrollWidth: 100, clientWidth: 100, scrollLeft: 0 }
    Object.defineProperty(el, 'scrollWidth', { get: () => geo.scrollWidth, configurable: true })
    Object.defineProperty(el, 'clientWidth', { get: () => geo.clientWidth, configurable: true })
    Object.defineProperty(el, 'scrollLeft', {
      get: () => geo.scrollLeft,
      set: (v: number) => {
        geo.scrollLeft = v
      },
      configurable: true,
    })
    el.appendChild(document.createElement('button'))
    const state = mountFadeHost(el)
    expect(state(), 'the strip fits when it is drawn').toBe('none')
    // the account group joins after the sign-in probe: the strip overflows
    geo.scrollWidth = 300
    el.appendChild(document.createElement('button'))
    await vi.waitFor(() => expect(state(), 'the right edge fades now').toBe('start'))
  })

  it('on unmount the scroll listener and the observers are gone', async () => {
    const el = document.createElement('div')
    const geo = { scrollWidth: 300, clientWidth: 100, scrollLeft: 0 }
    Object.defineProperty(el, 'scrollWidth', { get: () => geo.scrollWidth, configurable: true })
    Object.defineProperty(el, 'clientWidth', { get: () => geo.clientWidth, configurable: true })
    Object.defineProperty(el, 'scrollLeft', { get: () => geo.scrollLeft, configurable: true })
    el.appendChild(document.createElement('button'))
    let state!: Ref<string>
    const w = mount(
      defineComponent({
        setup() {
          state = useScrollFades(ref(el))
          return () => h('i')
        },
      }),
    )
    const ro = FakeRO.all.at(-1)!
    expect(ro.seen.size, 'the strip and its entry were watched').toBe(2)
    expect(state.value).toBe('start')
    w.unmount()
    expect(ro.seen.size, 'the ResizeObserver let go').toBe(0)
    geo.scrollLeft = 200
    el.dispatchEvent(new Event('scroll'))
    expect(state.value, 'no scroll listener').toBe('start')
    el.appendChild(document.createElement('button'))
    await new Promise((done) => setTimeout(done, 0))
    expect(state.value, 'no MutationObserver').toBe('start')
  })

  it('an entry that leaves moves the fade back', async () => {
    const el = document.createElement('div')
    const geo = { scrollWidth: 300, clientWidth: 100, scrollLeft: 0 }
    Object.defineProperty(el, 'scrollWidth', { get: () => geo.scrollWidth, configurable: true })
    Object.defineProperty(el, 'clientWidth', { get: () => geo.clientWidth, configurable: true })
    Object.defineProperty(el, 'scrollLeft', { get: () => geo.scrollLeft, set: (v: number) => { geo.scrollLeft = v }, configurable: true })
    for (let i = 0; i < 3; i++) el.appendChild(document.createElement('button'))
    const state = mountFadeHost(el)
    expect(state(), 'it overflows when it is drawn').toBe('start')
    geo.scrollWidth = 100
    el.lastElementChild!.remove()
    await vi.waitFor(() => expect(state(), 'everything fits again').toBe('none'))
  })
})
