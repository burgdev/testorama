/**
 * useLiveList spec (add-design-system S-L, §8.5 rows 1–2): the
 * NEW-ITEMS law — rows arriving from background refreshes NEVER shift
 * the user's view. jsdom lays nothing out, so the container's
 * scrollTop is driven by hand and scroll/pointer events dispatched
 * directly (the same geometry-scripting pattern as useScrollFades).
 */
import { describe, expect, it } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { mount } from '@vue/test-utils'
import { useLiveList, type UseLiveList } from '@/composables/useLiveList'

interface Row {
  id: string
  n: number
}

const keyOf = (r: Row) => r.id

function makeScroller(): HTMLElement {
  const el = document.createElement('div')
  return el
}

/** mount the composable inside a host so lifecycle hooks run */
function mountList(opts: { newestFirst?: () => boolean } = {}) {
  const el = makeScroller()
  let live!: UseLiveList<Row>
  const Host = defineComponent({
    setup() {
      live = useLiveList<Row>({ keyOf, newestFirst: opts.newestFirst })
      live.container.value = el
      return () => h('div')
    },
  })
  mount(Host, { attachTo: document.body })
  return { el, live }
}

/** drive the user's position: scrollTop + a real scroll event */
function scrollTo(el: HTMLElement, top: number): void {
  el.scrollTop = top
  el.dispatchEvent(new Event('scroll'))
}

function hover(el: HTMLElement, on: boolean): void {
  el.dispatchEvent(new Event(on ? 'pointerenter' : 'pointerleave'))
}

describe('useLiveList (§8.5: arrivals never shift rows)', () => {
  it('user at top, pointer clear, newest-first: arrivals LAND (§8.5 insert case)', () => {
    const { el, live } = mountList()
    const current: Row[] = [{ id: 'a', n: 1 }]
    const page: Row[] = [
      { id: 'a', n: 2 }, // an update to a rendered row
      { id: 'b', n: 1 }, // a new row
    ]
    const v = live.classify(page, current)
    expect(v.updates.map((r) => r.id)).toEqual(['a'])
    expect(v.land.map((r) => r.id)).toEqual(['b'])
    expect(live.pendingCount.value).toBe(0)
    expect(el.scrollTop).toBe(0) // nothing was scrolled
  })

  it('THE NEVER-SHIFT PROOF: user scrolled in — new rows NEVER land, they wait in the pill', () => {
    const { el, live } = mountList()
    scrollTo(el, 600)
    const current: Row[] = [{ id: 'a', n: 1 }]
    const page: Row[] = [
      { id: 'b', n: 1 },
      { id: 'c', n: 1 },
    ]
    const v = live.classify(page, current)
    expect(v.land).toEqual([]) // nothing inserts — the view never shifts
    expect(live.pendingCount.value).toBe(2)
    expect(v.updates).toEqual([])
  })

  it('hovering the list holds arrivals too (a row under the cursor never moves)', () => {
    const { el, live } = mountList()
    hover(el, true)
    const v = live.classify([{ id: 'b', n: 1 }], [{ id: 'a', n: 1 }])
    expect(v.land).toEqual([])
    expect(live.pendingCount.value).toBe(1)
    hover(el, false)
    // pointer clear + still at top: the NEXT arrival may land
    const v2 = live.classify([{ id: 'c', n: 1 }], [{ id: 'a', n: 1 }])
    expect(v2.land.map((r) => r.id)).toEqual(['c'])
  })

  it('an asc list holds arrivals even at top (they land at the far end)', () => {
    const { el, live } = mountList({ newestFirst: () => false })
    scrollTo(el, 0)
    const v = live.classify([{ id: 'b', n: 1 }], [{ id: 'a', n: 1 }])
    expect(v.land).toEqual([])
    expect(live.pendingCount.value).toBe(1)
  })

  it('updates settle in place EVERYWHERE (a visible row changing state is never held)', () => {
    const { el, live } = mountList()
    scrollTo(el, 900)
    hover(el, true)
    const v = live.classify([{ id: 'a', n: 7 }], [{ id: 'a', n: 1 }])
    expect(v.updates.map((r) => r.n)).toEqual([7])
    expect(v.land).toEqual([])
    expect(live.pendingCount.value).toBe(0)
  })

  it('a held row keeps ONE pending slot with its FRESHEST snapshot (no double count)', () => {
    const { el, live } = mountList()
    scrollTo(el, 300)
    live.classify([{ id: 'b', n: 1 }], [{ id: 'a', n: 1 }])
    live.classify([{ id: 'b', n: 5 }], [{ id: 'a', n: 1 }])
    live.classify([{ id: 'c', n: 1 }], [{ id: 'a', n: 1 }])
    expect(live.pendingCount.value).toBe(2)
    expect(live.pending.value.map((r) => [r.id, r.n])).toEqual([
      ['b', 5],
      ['c', 1],
    ])
  })

  it('reveal() drains the pill and scrolls to the arrival anchor (top, newest-first)', async () => {
    const { el, live } = mountList()
    scrollTo(el, 500)
    live.classify(
      [
        { id: 'b', n: 1 },
        { id: 'c', n: 1 },
      ],
      [{ id: 'a', n: 1 }],
    )
    const rows = live.reveal()
    expect(rows.map((r) => r.id)).toEqual(['b', 'c'])
    expect(live.pendingCount.value).toBe(0)
    await nextTick()
    expect(el.scrollTop).toBe(0)
  })

  it('reveal() scrolls to the BOTTOM on an asc list (arrivals append at the end)', async () => {
    const { el, live } = mountList({ newestFirst: () => false })
    scrollTo(el, 10)
    live.classify([{ id: 'b', n: 1 }], [{ id: 'a', n: 1 }])
    live.reveal()
    await nextTick()
    expect(el.scrollTop).toBe(el.scrollHeight)
  })

  it('NEVER AUTO-REVEAL: scrolling back to top keeps the HELD rows armed (the click is the only drain)', () => {
    const { el, live } = mountList()
    scrollTo(el, 500)
    live.classify([{ id: 'b', n: 1 }], [{ id: 'a', n: 1 }])
    scrollTo(el, 0) // the user scrolls back to the top
    expect(live.atTop.value).toBe(true)
    expect(live.pendingCount.value).toBe(1) // 'b' still held — only the click reveals
    // a LATER arrival while the user sits at top lands directly (the
    // §8.5 insert case — at top, pointer clear); the pill's held 'b'
    // is NOT revealed by it and does not merge into it
    const v = live.classify([{ id: 'c', n: 1 }], [{ id: 'a', n: 1 }])
    expect(v.land.map((r) => r.id)).toEqual(['c'])
    expect(live.pendingCount.value).toBe(1) // exactly 'b'
    expect(live.pending.value.map((r) => r.id)).toEqual(['b'])
  })

  it('clear() forgets held rows (a scope switch invalidated them)', () => {
    const { el, live } = mountList()
    scrollTo(el, 400)
    live.classify([{ id: 'b', n: 1 }], [{ id: 'a', n: 1 }])
    live.clear()
    expect(live.pendingCount.value).toBe(0)
    // the cleared row is unknown again: a later refresh (user back at
    // top) treats it as a fresh arrival — it lands, it is not a ghost
    scrollTo(el, 0)
    const v = live.classify([{ id: 'b', n: 2 }], [{ id: 'a', n: 1 }])
    expect(v.land.map((r) => r.id)).toEqual(['b'])
  })

  it('a PROGRAMMATIC scroll (no event) is honored at decide time — the stale-atTop regression', () => {
    const { el, live } = mountList()
    // scrollTop moves with NO scroll event (scroll restoration, an
    // anchor jump): the next classify must not land under the user
    el.scrollTop = 400
    const v = live.classify([{ id: 'b', n: 1 }], [{ id: 'a', n: 1 }])
    expect(v.land).toEqual([])
    expect(live.pendingCount.value).toBe(1)
    expect(live.atTop.value).toBe(false) // refreshed by the decide
    el.scrollTop = 0 // back to top, still no event
    const v2 = live.classify([{ id: 'c', n: 1 }], [{ id: 'a', n: 1 }])
    expect(v2.land.map((r) => r.id)).toEqual(['c'])
  })

  it('a landed row becomes known: the next refresh settles it as an update, not an arrival', () => {
    const { live } = mountList()
    const v1 = live.classify([{ id: 'b', n: 1 }], [{ id: 'a', n: 1 }])
    expect(v1.land.map((r) => r.id)).toEqual(['b'])
    // the host inserted it — the next page one settles in place
    const v2 = live.classify([{ id: 'b', n: 3 }], [{ id: 'a', n: 1 }, { id: 'b', n: 1 }])
    expect(v2.updates.map((r) => r.n)).toEqual([3])
    expect(v2.land).toEqual([])
    expect(live.pendingCount.value).toBe(0)
  })
})
