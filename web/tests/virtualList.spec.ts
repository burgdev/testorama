/**
 * virtualList unit tests (openspec add-web-scale): the WINDOW MATH is
 * the load-bearing part — pure functions, pinned here; the DOM binding
 * (scroller resolution, measurement) is exercised by the journey perf
 * probe against the real 10k-case project.
 *
 *   buildOffsets  cumulative index→px table (measured + estimate mix)
 *   windowFor     the [start,end) window + spacer heights
 *   resolveScroller  self-or-ancestor scrollport (the runs table rides
 *                    the app pane's scroll — the case list owns its own)
 */
import { describe, expect, it, vi, afterEach } from 'vitest'
import { effectScope, nextTick, ref, type Ref } from 'vue'
import {
  buildOffsets,
  windowFor,
  resolveScroller,
  useVirtualList,
  type VirtualListHandle,
} from '@/lib/virtualList'

/** jsdom lays nothing out, so the DOM-binding tests mock JUST the
 *  geometry the composable reads: scrollTop (stored), scrollHeight/
 *  clientHeight/clientTop/offsetHeight (constants), and rects that MOVE
 *  with the scroller's scrollTop the way real layout does (the entire
 *  point of the opus review's offset bug: a bounding rect already moves
 *  with the scroll). */
function mockScrollGeometry(
  el: HTMLElement,
  dims: { scrollHeight: number; clientHeight: number; clientTop?: number },
) {
  let st = 0
  Object.defineProperty(el, 'scrollTop', {
    get: () => st,
    set: (v: number) => {
      st = v
    },
    configurable: true,
  })
  for (const [k, v] of Object.entries({
    scrollHeight: dims.scrollHeight,
    clientHeight: dims.clientHeight,
    clientTop: dims.clientTop ?? 0,
  })) {
    Object.defineProperty(el, k, { value: v, configurable: true })
  }
  return () => st
}

/** an ANCESTOR-scroller world (the runs-table shape): the pane scrolls,
 *  a headerPx block sits above the container, both rects ride the pane's
 *  scrollTop; the container itself never overflows (jsdom clientHeight 0
 *  keeps resolveScroller walking up to the pane). */
function makeAncestorWorld(rows: number, estimate: number, headerPx: number) {
  const scroller = document.createElement('div')
  const header = document.createElement('div')
  const container = document.createElement('div')
  scroller.append(header, container)
  document.body.append(scroller)
  const getSt = mockScrollGeometry(scroller, {
    scrollHeight: rows * estimate + headerPx,
    clientHeight: 720,
  })
  vi.spyOn(scroller, 'getBoundingClientRect').mockImplementation(
    () => ({ top: 0 }) as DOMRect,
  )
  // both the header and the container live at content-top 0/headerPx:
  // their viewport rects move UP as the pane scrolls down
  vi.spyOn(header, 'getBoundingClientRect').mockImplementation(
    () => ({ top: -getSt() }) as DOMRect,
  )
  vi.spyOn(container, 'getBoundingClientRect').mockImplementation(
    () => ({ top: headerPx - getSt() }) as DOMRect,
  )
  return { scroller, container, setScroll: (v: number) => (scroller.scrollTop = v) }
}

/** a SELF-scroller world (the case-list shape): the container is its own
 *  scrollport. */
function makeSelfWorld(rows: number, estimate: number) {
  const container = document.createElement('div')
  document.body.append(container)
  mockScrollGeometry(container, {
    scrollHeight: rows * estimate,
    clientHeight: 720,
  })
  vi.spyOn(container, 'getBoundingClientRect').mockImplementation(
    () => ({ top: 0 }) as DOMRect,
  )
  return { container, setScroll: (v: number) => (container.scrollTop = v) }
}

/** one rAF turn — scroll applies and measure batches coalesce to it.
 *  jsdom never fires `scroll` on a programmatic scrollTop set, so the
 *  worlds' setScroll dispatches it the real scroller would. */
const rafTick = () => new Promise((r) => requestAnimationFrame(() => r(null)))
function fireScroll(el: HTMLElement) {
  el.dispatchEvent(new Event('scroll'))
}

function setupVlist(
  opts: Partial<Parameters<typeof useVirtualList>[0]> & { container: Ref<HTMLElement | null> },
) {
  let vlist!: VirtualListHandle
  const scope = effectScope()
  scope.run(() => {
    vlist = useVirtualList({ estimate: 36, ...opts } as Parameters<typeof useVirtualList>[0])
  })
  return { vlist, scope }
}

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('buildOffsets', () => {
  it('uniform rows at the estimate when nothing measured', () => {
    expect(buildOffsets(3, new Map(), 36)).toEqual([0, 36, 72, 108])
  })

  it('measured rows override the estimate row-by-row (the two-line rows)', () => {
    const h = new Map<number, number>([
      [0, 36],
      [2, 49],
    ])
    // row 1 stays at the 35 estimate; rows 0 and 2 use their measures
    expect(buildOffsets(3, h, 35)).toEqual([0, 36, 71, 120])
  })

  it('zero count is just the origin', () => {
    expect(buildOffsets(0, new Map(), 36)).toEqual([0])
  })

  it('a non-positive measured height falls back to the estimate (never negative pads)', () => {
    const h = new Map<number, number>([
      [0, 0],
      [1, -12],
    ])
    expect(buildOffsets(2, h, 36)).toEqual([0, 36, 72])
  })
})

describe('windowFor', () => {
  const offsets = buildOffsets(10_000, new Map(), 36) // 360,000px of rows

  it('the first viewport: start at 0, end covers the viewport + overscan', () => {
    const w = windowFor(offsets, 0, 720, 10_000, 8)
    expect(w.start).toBe(0)
    expect(w.end).toBe(Math.ceil(720 / 36) + 8) // 20 + 8
    expect(w.padTop).toBe(0)
    // the bottom spacer keeps the scrollbar truthful: everything past end
    expect(w.padBottom).toBe((10_000 - 28) * 36)
  })

  it('mid-scroll: the window tracks scrollTop, pads stand in for both sides', () => {
    const w = windowFor(offsets, 180_000, 720, 10_000, 8) // row 5000
    expect(w.start).toBe(5000 - 8)
    expect(w.end).toBe(5000 + 20 + 8)
    expect(w.padTop).toBe((5000 - 8) * 36)
    expect(w.padBottom).toBe((10_000 - (5000 + 28)) * 36)
    // the pads + windowed rows always reconstruct the full height
    const mounted = (w.end - w.start) * 36
    expect(w.padTop + mounted + w.padBottom).toBe(10_000 * 36)
  })

  it('the bottom edge: no window past the end, no negative pads', () => {
    const w = windowFor(offsets, 360_000, 720, 10_000, 8)
    expect(w.end).toBe(10_000)
    expect(w.padBottom).toBe(0)
    // the viewport is PAST the last row's top: only the overscan reach
    // below the fold (scrollTop 360000 lands on the very last row's top,
    // which the search treats as the first visible)
    expect(w.start).toBe(10_000 - 8)
  })

  it('a NEGATIVE scrollTop (container top below the scroller viewport top, the runs-table shape)', () => {
    // the table starts 300px into the pane: the first visible row is 0,
    // and the viewport's far edge sits at 420px — row 12's top (432)
    // already lies beyond it
    const w = windowFor(offsets, -300, 720, 10_000, 8)
    expect(w.start).toBe(0)
    expect(w.end).toBe(12 + 8)
  })

  it('scrollTop exactly on a row boundary lands that row first', () => {
    const w = windowFor(offsets, 36 * 100, 720, 10_000, 0)
    expect(w.start).toBe(100)
  })

  it('measured-height rows window by their OWN offsets (the drift-free geometry)', () => {
    const h = new Map<number, number>([[0, 100]]) // one tall row, rest 36
    const off = buildOffsets(5, h, 36) // [0, 100, 136, 172, 208, 244]
    const w = windowFor(off, 100, 36, 5, 0)
    expect(w.start).toBe(1) // the tall row's own top
    expect(w.end).toBe(2) // row 2's top (136) sits AT the viewport's far edge
    expect(w.padTop).toBe(100)
    expect(w.padBottom).toBe(244 - 136)
  })

  it('empty set: a zero window, never NaN', () => {
    const w = windowFor([0], 0, 720, 0, 8)
    expect(w).toEqual({ start: 0, end: 0, padTop: 0, padBottom: 0 })
  })
})

describe('resolveScroller (the runs table rides the pane scroll)', () => {
  it('returns the element itself when nothing above scrolls (the jsdom degrade)', () => {
    const el = document.createElement('div')
    document.body.appendChild(el)
    // jsdom lays nothing out: no ancestor scrolls → the element is its
    // own (inert) scroller and the window degrades to render-all
    expect(resolveScroller(el)).toBe(el)
    el.remove()
  })
})

// ── the DOM binding (the opus fix round's repros — each one was red
// against the pre-fix composable) ─────────────────────────────────────

describe('useVirtualList: the ancestor scroller (the runs-table shape)', () => {
  // THE OFFSET BUG (opus must-fix 1): a bounding rect already moves with
  // the scroll, so rect-derived offsets must ADD the scroller's
  // scrollTop (minus its border) — omitting it doubled the local scroll
  // top on every refresh and the window jumped past the screen.
  it('windows the rows under the viewport deep in an ancestor scroller (the 200px-header repro)', () => {
    const rows = 10_000
    const world = makeAncestorWorld(rows, 36, 200)
    const count = ref(rows)
    const { vlist } = setupVlist({
      container: ref(world.container),
      count,
      estimate: 36,
      overscan: 0,
    })
    // row 5000 pinned to the viewport top: 200px header + 5000×36
    world.setScroll(5000 * 36 + 200)
    // a measured row landing mid-scroll triggers exactly this refresh
    vlist.refresh()
    expect(vlist.start.value, 'start is the row under the viewport top, not 2× scrollTop').toBe(5000)
    expect(vlist.end.value, 'the window is not empty').toBe(5000 + 20)
    expect(vlist.padTop.value).toBe(5000 * 36)
    world.scroller.remove()
  })

  it('scrollToIndex lands the row at the viewport top from an already-scrolled pane (the arrow-roving shape)', () => {
    const rows = 10_000
    const world = makeAncestorWorld(rows, 36, 200)
    const { vlist } = setupVlist({
      container: ref(world.container),
      count: ref(rows),
      estimate: 36,
      overscan: 0,
    })
    // roving happens while scrolled: focus at row 5000, step to 5001
    world.setScroll(5000 * 36 + 200)
    vlist.scrollToIndex(5001)
    expect(world.scroller.scrollTop, 'row 5001\'s top + the 200px header, not a jump to the pane top').toBe(
      5001 * 36 + 200,
    )
    world.scroller.remove()
  })
})

describe('useVirtualList: binding lifecycle', () => {
  // THE REBIND GAP (opus must-fix 2): `if (!el || ro) return` never
  // bound a re-created container — the listener + observer stayed on
  // the detached element and the new list never re-windowed.
  it('rebinds when the container element is re-created (the zero-result filter → clear shape)', async () => {
    const rows = 10_000
    const oldWorld = makeSelfWorld(rows, 36)
    const newWorld = makeSelfWorld(rows, 36)
    const container = ref<HTMLElement | null>(oldWorld.container)
    const { vlist } = setupVlist({ container, count: ref(rows), estimate: 36, overscan: 0 })

    oldWorld.setScroll(5000 * 36)
    fireScroll(oldWorld.container)
    await rafTick()
    expect(vlist.start.value).toBe(5000)

    // the v-else flip: the old element unmounts, a NEW one mounts
    oldWorld.container.remove()
    container.value = newWorld.container
    await nextTick()
    newWorld.setScroll(150 * 36)
    fireScroll(newWorld.container)
    await rafTick()
    expect(vlist.start.value, 'the re-created list re-windows under scroll').toBe(150)

    // and the DEAD element's listener is gone: scrolling it moves nothing
    oldWorld.setScroll(7000 * 36)
    fireScroll(oldWorld.container)
    await rafTick()
    expect(vlist.start.value, 'the detached element no longer drives the window').toBe(150)
    newWorld.container.remove()
  })

  // THE LEAK (opus must-fix 3): the runs table's scroller is the app
  // shell's main.content, which OUTLIVES the page — every visit leaked
  // a scroll listener, an observer and the walked-list closure.
  it('unbinds on scope dispose: no listener, no observer, no window moves', async () => {
    const rows = 10_000
    const world = makeSelfWorld(rows, 36)
    const disconnect = vi.spyOn(window.ResizeObserver.prototype, 'disconnect')
    const { vlist, scope } = setupVlist({
      container: ref(world.container),
      count: ref(rows),
      estimate: 36,
      overscan: 0,
    })
    world.setScroll(5000 * 36)
    fireScroll(world.container)
    await rafTick()
    expect(vlist.start.value).toBe(5000)

    scope.stop() // the component unmounts
    expect(disconnect, 'the ResizeObserver is disconnected').toHaveBeenCalled()
    world.setScroll(8000 * 36)
    fireScroll(world.container)
    await rafTick()
    expect(vlist.start.value, 'the outliving scroller no longer drives the dead list').toBe(5000)
    world.container.remove()
  })
})

describe('useVirtualList: grid rows (the cards shape)', () => {
  // THE 12px DRIFT (opus must-fix 5): a grid row's pitch is the card
  // height PLUS the row gap — offsets built from offsetHeight alone
  // drifted a gap per row off the top (~30,000px at 10k runs).
  it("measures a row's pitch as offsetHeight + gap", async () => {
    const world = makeSelfWorld(100, 170)
    const { vlist } = setupVlist({
      container: ref(world.container),
      count: ref(100),
      estimate: 182, // resting card height 170 + the 12px grid gap
      gap: 12,
      overscan: 0,
    })
    // a mounted card row measures 100px tall — its PITCH is 112
    const row = document.createElement('div')
    Object.defineProperty(row, 'offsetHeight', { value: 100, configurable: true })
    vlist.measure(0, row)
    await rafTick()
    vlist.scrollToIndex(1)
    expect(world.container.scrollTop, 'row 1 sits one full pitch (100+12) down').toBe(112)
    world.container.remove()
  })
})

// ── the browser's world (openspec improve-web-performance, ruling R3): the
// helper never mounts the whole set in a world that lays out. jsdom lays
// nothing out, so these cells stage it: a viewport with a height, and the
// boxes a shown or a hidden element reports.
describe('useVirtualList: a long list is never mounted whole (P5, P6)', () => {
  /** a world with layout: the document's viewport has a height */
  function layingWorld(viewport = 900) {
    vi.spyOn(document.documentElement, 'clientHeight', 'get').mockReturnValue(viewport)
  }
  /** what an element with a box (or a hidden one) answers */
  function box(el: HTMLElement, shown: () => boolean) {
    vi.spyOn(el, 'getClientRects').mockImplementation(
      () => (shown() ? [{}] : []) as unknown as DOMRectList,
    )
  }

  it('P5: 2,700 rows with no scroller yet mount fewer than 100, the spacer standing for the rest', () => {
    layingWorld()
    const { vlist } = setupVlist({ container: ref(null), count: ref(2700), estimate: 36 })
    const mounted = vlist.end.value - vlist.start.value
    expect(mounted).toBeGreaterThan(20)
    expect(mounted).toBeLessThan(100)
    expect(vlist.padBottom.value, 'the scrollbar stays true').toBe((2700 - vlist.end.value) * 36)
  })

  it('P5: a container that nothing scrolls yet is bounded too, and a list that fits mounts whole', () => {
    layingWorld()
    const long = document.createElement('div')
    const short = document.createElement('div')
    document.body.append(long, short)
    box(long, () => true)
    box(short, () => true)
    const a = setupVlist({ container: ref(long), count: ref(2700), estimate: 36 })
    const b = setupVlist({ container: ref(short), count: ref(12), estimate: 36 })
    expect(a.vlist.end.value - a.vlist.start.value).toBeLessThan(100)
    expect([b.vlist.start.value, b.vlist.end.value, b.vlist.padBottom.value]).toEqual([0, 12, 0])
  })

  it('P6: a hidden list keeps a bounded window at its former place, through a change of count', async () => {
    layingWorld()
    const world = makeSelfWorld(10_000, 36)
    let shown = true
    box(world.container, () => shown)
    const count = ref(10_000)
    const { vlist } = setupVlist({ container: ref(world.container), count, estimate: 36 })
    world.setScroll(5000 * 36)
    fireScroll(world.container)
    await rafTick()
    const before = [vlist.start.value, vlist.end.value]
    expect(before[0]).toBeGreaterThan(4900)

    // the filter hides it: a hidden element has no box and no scroll
    shown = false
    world.setScroll(0)
    fireScroll(world.container)
    await rafTick()
    vlist.refresh()
    expect([vlist.start.value, vlist.end.value], 'the window stands where it stood').toEqual(before)
    // the hidden list is replaced by a longer one: still a window
    count.value = 20_000
    await nextTick()
    expect(vlist.end.value - vlist.start.value).toBeLessThan(100)
    // and by a short one: the window follows the end of the list
    count.value = 40
    await nextTick()
    expect(vlist.end.value).toBe(40)
    expect(vlist.end.value - vlist.start.value).toBeGreaterThan(0)
  })

  it('the window reaches eight rows past the viewport on either side', async () => {
    layingWorld()
    const world = makeSelfWorld(10_000, 36)
    box(world.container, () => true)
    const { vlist } = setupVlist({ container: ref(world.container), count: ref(10_000), estimate: 36 })
    world.setScroll(5000 * 36)
    fireScroll(world.container)
    await rafTick()
    // 720 px of 36 px rows: rows 5000 to 5019 in view
    expect([vlist.start.value, vlist.end.value]).toEqual([4992, 5028])
  })

  it('P6: a list that is hidden before it was ever placed mounts a bounded window', () => {
    layingWorld()
    const el = document.createElement('div')
    document.body.append(el)
    box(el, () => false)
    const { vlist } = setupVlist({ container: ref(el), count: ref(2700), estimate: 36 })
    const mounted = vlist.end.value - vlist.start.value
    expect(mounted).toBeGreaterThan(0)
    expect(mounted).toBeLessThan(100)
  })
})

describe('resolveScroller: content that overflows visibly is no scroller', () => {
  it('passes a flex item its content runs out of and takes the pane that scrolls', () => {
    const pane = document.createElement('div')
    const item = document.createElement('div')
    const list = document.createElement('div')
    pane.style.overflowY = 'auto'
    item.style.overflowY = 'visible'
    pane.append(item)
    item.append(list)
    document.body.append(pane)
    mockScrollGeometry(pane, { scrollHeight: 5000, clientHeight: 600 })
    mockScrollGeometry(item, { scrollHeight: 5000, clientHeight: 120 })
    expect(resolveScroller(list)).toBe(pane)
  })
})
