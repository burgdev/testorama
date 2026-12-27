/**
 * virtualList — the house windowed-list pattern (openspec add-web-scale).
 *
 * WHY: the flat case list and the flat runs list load EVERYTHING (the
 * owner's 2026-11-22 ask: "Is it not possible to load it virtual, maybe
 * even all?" — the fully-expanded 10k tree proved the data envelope, the
 * scrollbar is the interface); rendering 10k rows of DOM to browse ~30
 * is the remaining cost. This util keeps the DOM at O(viewport): two
 * spacer elements stand in for everything above and below the window,
 * and rows mount only inside [start, end).
 *
 * HEIGHT MODEL — measured, not assumed. Rows are *mostly* uniform (the
 * case rows are 36px flat; the runs table grows a taller two-line row
 * when title≠ref), so the window math runs on a per-index measurement
 * cache with an `estimate` fallback: a row measures once as it mounts,
 * the cumulative offsets rebuild lazily, and unmeasured ranges use the
 * estimate. Scroll drift (the classic virtualization artifact) decays
 * to zero as the cache fills — the geometry is eventually exact.
 *
 * THE FRAME BUDGET (measured, the first probe round): a spacer-height
 * write followed by ANY layout read (scrollTop, offsetHeight,
 * getBoundingClientRect) costs a forced synchronous layout of the pane
 * — ~1.4ms real / ~5.7ms at 4x throttle on the 10k case view, and the
 * interleaving multiplies: scroll → apply → patch → per-row measure
 → read → … So the binding layer is WRITE/READ DISCIPLINED:
 *   - scroll events coalesce to ONE apply per animation frame;
 *   - row measurements batch into ONE rAF pass that reads every pending
 *     row's offsetHeight together (the first read flushes layout, the
 *     rest ride it);
 *   - the container-vs-scroller rect offset caches per refresh cycle —
 *     per scroll we read only scrollTop (no rects).
 *
 * SCROLLPORT — self or ancestor. The case list owns its scroller; the
 * runs table rides the app shell's per-pane scroll law (main.content
 * scrolls, the table sits in the flow). The scrollport resolves by
 * walking up to the first element that actually scrolls vertically,
 * and self-corrects once rows land (an empty container at bind time
 * overflows nothing).
 *
 * NEVER THE WHOLE SET (openspec improve-web-performance, ruling R3): a
 * list mounts a bounded window in every state a reader can reach —
 * before the scroller is known (the window stands at the list's top,
 * one viewport of the document), and while the container has no box (a
 * filter hides it: the window it had stays). Only a list whose rows all
 * fit that viewport mounts whole. A world that lays nothing out (jsdom:
 * the document's viewport has no height) keeps the old answer, every
 * row; a browser never gets it.
 *
 * THE CONTENT OFFSET (the opus fix round): a bounding rect already
 * rides the scroll, so `elRect.top − scrollerRect.top` is the
 * container's content offset only while the scroller sits at its top.
 * The true offset — px from the scroller's content top to the
 * container's top, scroll-INVARIANT — adds scroller.scrollTop and
 * subtracts scroller.clientTop. Omitting the scrollTop term doubled
 * the container-local scroll top on every mid-scroll refresh (header
 * 200px, scroller at row 5000 → window jumped to row 10000, empty),
 * and the same flaw in scrollToIndex parked arrow-roving at the pane
 * top. Both places read the one formula below.
 *
 * BINDING LIFECYCLE (the opus fix round): a re-created container (the
 * v-else flip after a zero-result filter, the table↔cards switch)
 * takes the binding over — the dead element's listener and observer
 * are torn down, never orphaned; and the whole binding dies with its
 * scope (onScopeDispose) — the runs table's scroller is the app
 * shell's main.content, which OUTLIVES the page, so a missing teardown
 * leaked a listener, an observer and the walked-list closure per visit.
 *
 * WHAT A ROW HOLDS (ruling R2): heights are cached by the caller's row
 * key where one is given (rows inserted above keep their measures); a
 * row the reader holds can stay mounted outside the window (slots'
 * `pinned`); `keepPlace` keeps the row at the top of the scrollport
 * where it is when rows land above it; `followsPlace` reads the list's
 * place in its scroller again on every scroll, for content above it that
 * grows and leaves without the list changing size.
 *
 * STRUCTURE the caller renders (spacers OUTSIDE the <ul>/<tbody>, which
 * only accept their own children):
 *
 *   <div ref=container>                            ← anywhere in the flow
 *     <div :style="{height: padTop+'px'}" />        ← spacer above
 *     …rows [start, end)…
 *     <div :style="{height: padBottom+'px'}" />     ← spacer below
 *   </div>
 *
 * The list surface keeps its own anatomy (selection, markers, sticky
 * cells) — this util owns only the window. Reused by CasesView's flat
 * list, TestRunTable's rows, the runs card grid (via row-units) and the
 * report's tree and flat list.
 */
import { getCurrentScope, nextTick, onScopeDispose, ref, watch, type Ref } from 'vue'

/** the visible window plus the spacer heights that keep the scrollbar true */
export interface VirtualWindow {
  start: number
  end: number
  padTop: number
  padBottom: number
}

/** one child of the list's container: a mounted row, or the spacer that
 *  stands for the rows left out before the next one */
export type VirtualSlot =
  | { index: number; pad?: undefined; height?: undefined }
  | { pad: string; height: number; index?: undefined }

/**
 * slotsFor — the window [start, end) and the pinned rows outside it, in
 * the list's own order, a spacer standing for every run of rows left
 * out: what the caller renders, top to bottom. The spacers and the rows
 * together stand the full height. Pure.
 */
export function slotsFor(
  offsets: number[],
  start: number,
  end: number,
  pinned: readonly number[],
): VirtualSlot[] {
  const count = offsets.length - 1
  const outside = pinned.filter((i) => i >= 0 && i < count && (i < start || i >= end))
  const above = [...new Set(outside.filter((i) => i < start))].sort((a, b) => a - b)
  const below = [...new Set(outside.filter((i) => i >= end))].sort((a, b) => a - b)
  const rows = [...above]
  for (let i = start; i < Math.min(end, count); i++) rows.push(i)
  rows.push(...below)
  const slots: VirtualSlot[] = []
  let next = 0 // the first row not yet stood for
  for (const i of rows) {
    if (i > next) slots.push({ pad: `before:${i}`, height: offsets[i]! - offsets[next]! })
    slots.push({ index: i })
    next = i + 1
  }
  if (count > next) slots.push({ pad: 'tail', height: offsets[count]! - offsets[next]! })
  return slots
}

/**
 * buildOffsets — the cumulative index→px table (length count+1; entry i
 * is the px offset of row i's top; entry count is the full height).
 * Measured rows use their cache entry, unmeasured ones the estimate.
 */
export function buildOffsets(
  count: number,
  heights: { get(index: number): number | undefined },
  estimate: number | ((index: number) => number),
): number[] {
  const out = new Array<number>(count + 1)
  out[0] = 0
  for (let i = 0; i < count; i++) {
    const h = heights.get(i)
    out[i + 1] = out[i]! + (h !== undefined && h > 0 ? h : typeof estimate === 'number' ? estimate : estimate(i))
  }
  return out
}

/**
 * windowFor — the [start, end) row range covering scrollTop..scrollTop+
 * viewport (BOTH in container-local px — a negative scrollTop means the
 * container's top is below the scroller's viewport top), padded by
 * `overscan` rows so fast scrolls and hover/focus just outside the edge
 * stay painted. Pure; the tests pin the math.
 */
export function windowFor(
  offsets: number[],
  scrollTop: number,
  viewport: number,
  count: number,
  overscan: number,
): VirtualWindow {
  const total = offsets.length ? offsets[offsets.length - 1]! : 0
  // binary search: the last index whose top is <= scrollTop
  let lo = 0
  let hi = count
  while (lo < hi) {
    const mid = (lo + hi) >> 1
    if ((offsets[mid + 1] ?? 0) <= scrollTop) lo = mid + 1
    else hi = mid
  }
  const start = Math.max(0, lo - overscan)
  // end: first index whose top is >= scrollTop+viewport
  let elo = start
  let ehi = count
  const bottom = scrollTop + viewport
  while (elo < ehi) {
    const mid = (elo + ehi) >> 1
    if ((offsets[mid] ?? 0) < bottom) elo = mid + 1
    else ehi = mid
  }
  const end = Math.min(count, elo + overscan)
  return {
    start,
    end,
    padTop: offsets[start] ?? 0,
    padBottom: Math.max(0, total - (offsets[end] ?? total)),
  }
}

/**
 * isTailAppend — true when `next` extends `prev` with tail appends only
 * (every existing slot keeps its key): the per-index height cache stays
 * honest, no reset needed. Any mid-list insert, reorder or removal
 * returns false and the caller resets the vlist. The walk's page
 * appends are tail appends; a client-side re-sort (the case list's
 * health order), a live merge that prepends, or a filter change is not
 * (the opus review's stale-heights minor: indexes shifted under the
 * cache while the heights stayed).
 */
export function isTailAppend<T>(
  prev: readonly T[],
  next: readonly T[],
  keyOf: (item: T) => string,
): boolean {
  if (next.length < prev.length) return false
  for (let i = 0; i < prev.length; i++) {
    if (keyOf(prev[i]!) !== keyOf(next[i]!)) return false
  }
  return true
}

export interface UseVirtualListOptions {
  /** the row-container element — anywhere in the flow (its scroller resolves up the tree) */
  container: Ref<HTMLElement | null>
  /** total item count (the WHOLE loaded set, not the window) */
  count: Ref<number>
  /** fallback row pitch in px, used until a row measures (and for
   *  unmeasured ranges) — for a gapped grid, pass the resting PITCH
   *  (card height + gap). A list of rows of several kinds answers by
   *  index */
  estimate: number | ((index: number) => number)
  /** rows mounted beyond the viewport edge (default 8) */
  overscan?: number
  /**
   * the item-index stride of one rendered row — 1 for lists/tables,
   * cards-per-row for a virtualized grid (the grid window is computed
   * in row units and mapped back by the caller)
   */
  unitSize?: number
  /**
   * the grid's row gap in px: a measured row's stored pitch is its
   * offsetHeight + gap (the cards grid drifted 12px per row without
   * it — the real pitch includes the gap, the spacer math must too).
   * Lists/tables pass nothing (gap 0)
   */
  gap?: number
  /** the row's own identity: measured heights follow it when rows are
   *  inserted, removed or re-ordered (absent: by index, and the caller
   *  `reset`s on a replaced list) */
  keyAt?: (index: number) => string
  /** true while rows are landing that must not move the reader (a live
   *  wave): the row at the top of the scrollport keeps its place */
  keepPlace?: () => boolean
  /** read the container's place in its scroller again on every scroll:
   *  for a list with content above it in the same scroller */
  followsPlace?: boolean
}

export interface VirtualListHandle {
  start: Ref<number>
  end: Ref<number>
  padTop: Ref<number>
  padBottom: Ref<number>
  /**
   * row measurement hook — bind to every mounted row element:
   * `:ref="(el) => vlist.measure(i, el as HTMLElement | null)"`.
   * Reads batch into one rAF pass (all pending rows' heights after one
   * layout flush); the cache updates only on real changes.
   */
  measure: (index: number, el: HTMLElement | null) => void
  /**
   * drop the measurement cache and re-window (call when the underlying
   * array is REPLACED — a filter change reindexes everything, so stale
   * per-index heights would misplace the window; appends keep indexes
   * stable and do NOT need this)
   */
  reset: () => void
  /** recompute the window from the current scroll position */
  refresh: () => void
  /** scroll so row `index`'s top sits at the viewport's top edge (clamped) */
  scrollToIndex: (index: number) => void
  /** true while the row at `index` is inside the mounted window */
  isVisible: (index: number) => boolean
  /** what to render, top to bottom: the window's rows, the `pinned` rows
   *  outside it, and the spacers between (reactive) */
  slots: (pinned?: readonly number[]) => VirtualSlot[]
}

/**
 * resolveScroller — the element that will actually scroll this
 * container's content: the container itself when it scrolls, else the
 * nearest ancestor whose content overflows it. scrollHeight vs
 * clientHeight is the honest test (overflow-y:auto with an uncapped
 * height — e.g. the runs table's own wrap — never scrolls and must be
 * skipped in favor of the pane above it), of an element a reader can
 * scroll: content that runs out of a box visibly (a flex item squeezed
 * under its pane) scrolls nothing.
 */
export function resolveScroller(el: HTMLElement): HTMLElement {
  let p: HTMLElement | null = el
  while (p) {
    if (scrolls(p)) return p
    p = p.parentElement
  }
  return el
}

/** does this element scroll its content now? The document's own element
 *  scrolls whatever its overflow says */
function scrolls(p: HTMLElement): boolean {
  if (p.clientHeight <= 0 || p.scrollHeight <= p.clientHeight + 1) return false
  if (p === p.ownerDocument.documentElement) return true
  const overflow = getComputedStyle(p).overflowY
  return overflow !== 'visible' && overflow !== 'hidden' && overflow !== 'clip'
}

/** does this world lay out? A browser's viewport has a height; a world
 *  without layout (jsdom) answers 0, and keeps the whole set */
function viewportHeight(): number {
  return typeof document === 'undefined' ? 0 : document.documentElement.clientHeight
}

/** does the element have a box? Hidden (display: none, itself or an
 *  ancestor) has none */
function hasBox(el: HTMLElement): boolean {
  return el.getClientRects().length > 0
}

/**
 * useVirtualList — the composable binding the window math to one
 * container. See the FRAME BUDGET note in the header: scroll and
 * measure both coalesce to one pass per animation frame, and layout
 * reads are minimized (scrollTop per frame; rects only per refresh).
 */
export function useVirtualList(opts: UseVirtualListOptions): VirtualListHandle {
  const overscan = opts.overscan ?? 8
  const stride = opts.unitSize ?? 1
  const gap = opts.gap ?? 0
  const unitCount = ref(0) // rows in ROW units (items / stride)
  /** measured heights, by the row's key (its index without `keyAt`) */
  const heights = new Map<string | number, number>()
  let offsets: number[] = [0]
  /** the keys the offsets were built with: the place a live wave keeps
   *  is named by one */
  let keys: string[] = []
  /** the scrollTop a held place is about to write (the window is placed
   *  for it before the DOM has grown) */
  let pendingTop: number | null = null
  /** bumped when the offsets are rebuilt: `slots` reads them */
  const revision = ref(0)
  let scroller: HTMLElement | null = null
  let scrollerWidth = 0
  /** the container's top offset inside the scroller's CONTENT (px,
   *  scroll-invariant — see THE CONTENT OFFSET in the header; cached
   *  per refresh because rect reads cost a forced layout) */
  let scrollerOffset = 0

  const start = ref(0)
  const end = ref(0)
  const padTop = ref(0)
  const padBottom = ref(0)

  function keyOfUnit(unit: number): string | number {
    return opts.keyAt ? keys[unit]! : unit
  }

  function recomputeUnits() {
    const units = Math.ceil(opts.count.value / stride)
    unitCount.value = units
    if (opts.keyAt) keys = Array.from({ length: units }, (_, i) => opts.keyAt!(i))
    offsets = buildOffsets(units, { get: (i) => heights.get(keyOfUnit(i)) }, opts.estimate)
    revision.value++
  }

  /** the scrollport's own content offset — the px from the scroller's
   *  content top to the container's top. Both rects ride the scroll, so
   *  their difference alone is only right at scrollTop 0; adding
   *  scroller.scrollTop (subtracting its border) pins it. THE ONE
   *  FORMULA, shared by geometry() and scrollToIndex() */
  function contentOffset(el: HTMLElement, sp: HTMLElement): number {
    return (
      el.getBoundingClientRect().top -
      sp.getBoundingClientRect().top +
      sp.scrollTop -
      sp.clientTop
    )
  }

  /** the scroller-relative scroll geometry: [localScrollTop, viewport]
   *  in container-local px (negative top = container starts below the
   *  scroller's viewport), or null when nothing actually scrolls (yet).
   *  Only CHEAP reads here (scrollTop/clientHeight + the cached offset)
   *  — no rects. */
  function geometry(): { top: number; viewport: number } | null {
    const el = opts.container.value
    if (!el || !scroller) return null
    const sp = scroller
    if (sp.scrollHeight <= sp.clientHeight) return null
    const scrollTop = pendingTop ?? sp.scrollTop
    if (sp === el) return { top: scrollTop, viewport: el.clientHeight }
    return { top: scrollTop - scrollerOffset, viewport: sp.clientHeight }
  }

  function place(w: VirtualWindow) {
    start.value = w.start
    end.value = w.end
    padTop.value = w.padTop
    padBottom.value = w.padBottom
  }

  function whole() {
    place({ start: 0, end: unitCount.value, padTop: 0, padBottom: 0 })
  }

  /** no geometry to window by: the list's top, one document viewport of
   *  it — or all of it, where all of it fits */
  function bounded(viewport: number) {
    if ((offsets[unitCount.value] ?? 0) <= viewport) return whole()
    place(windowFor(offsets, 0, viewport, unitCount.value, overscan))
  }

  /** the container has no box: the window it had stays, as large as it
   *  was, pulled back only as far as a shorter list ends */
  function hold(viewport: number) {
    const size = end.value - start.value
    if (size <= 0) return bounded(viewport)
    const e = Math.min(start.value + size, unitCount.value)
    const s = Math.max(0, e - size)
    place({
      start: s,
      end: e,
      padTop: offsets[s] ?? 0,
      padBottom: Math.max(0, (offsets[unitCount.value] ?? 0) - (offsets[e] ?? 0)),
    })
  }

  function apply() {
    const viewport = viewportHeight()
    const el = opts.container.value
    if (viewport > 0 && el && !hasBox(el)) return hold(viewport)
    if (opts.followsPlace && el && scroller && scroller !== el) {
      scrollerOffset = contentOffset(el, scroller)
    }
    const g = geometry()
    if (g) return place(windowFor(offsets, g.top, g.viewport, unitCount.value, overscan))
    // a world without layout (jsdom) keeps the whole set
    if (viewport <= 0) return whole()
    bounded(viewport)
  }

  function listenTo(next: HTMLElement) {
    const el = opts.container.value
    if (scroller) {
      scroller.removeEventListener('scroll', onScroll)
      if (scroller !== el) ro?.unobserve(scroller)
    }
    scroller = next
    scroller.addEventListener('scroll', onScroll, { passive: true })
    if (next !== el) ro?.observe(next)
  }

  /** re-derive the cached scroller geometry (the one place rects are
   *  read — refresh runs on count/resize/reset, never per scroll, save
   *  for a list that `followsPlace`) */
  function syncScrollerGeometry() {
    const el = opts.container.value
    if (!el || !scroller) return
    const lays = viewportHeight() > 0
    // a hidden container has no geometry to read
    if (lays && !hasBox(el)) return
    // SELF-CORRECTING SCROLLPORT: at bind time a container can be empty
    // (loading state — nothing overflows) so resolveScroller walked past
    // it to the pane above; once rows land and the container overflows,
    // it IS the scrollport — rebind (the runs-table shape never flips:
    // an uncapped auto-height element never scrolls itself). And a
    // scroller that scrolls nothing is asked for again: the spacers may
    // have made a pane scroll that did not at bind time
    if (scroller !== el && el.scrollHeight > el.clientHeight + 1) listenTo(el)
    else if (lays && !scrolls(scroller)) {
      const next = resolveScroller(el)
      if (next !== scroller) listenTo(next)
    }
    if (scroller && scroller !== el) {
      scrollerOffset = contentOffset(el, scroller)
    }
  }

  /** the row at the top of the scrollport and how far into it the reader
   *  is — null at the list's top (new rows are then seen), and wherever
   *  there is no geometry to hold */
  function anchor(): { key: string; within: number } | null {
    const el = opts.container.value
    if (!el || !scroller || viewportHeight() <= 0 || !hasBox(el)) return null
    const local = scroller === el ? el.scrollTop : scroller.scrollTop - contentOffset(el, scroller)
    if (local <= 0) return null
    let lo = 0
    while (lo < keys.length && (offsets[lo + 1] ?? 0) <= local) lo++
    const key = keys[lo]
    return key === undefined ? null : { key, within: local - offsets[lo]! }
  }

  /** put the held row back where the reader had it: the window is placed
   *  for the new offset now, the scroll is written once the rows are in */
  function keep(held: { key: string; within: number }) {
    const el = opts.container.value
    const index = keys.indexOf(held.key)
    if (index < 0 || !el || !scroller) return
    const local = offsets[index]! + held.within
    pendingTop = scroller === el ? local : scrollerOffset + local
    void nextTick(() => {
      const box = opts.container.value
      pendingTop = null
      if (!box || !scroller) return
      scroller.scrollTop = scroller === box ? local : contentOffset(box, scroller) + local
      apply()
    })
  }

  function refresh() {
    const held = pendingTop === null && opts.keepPlace?.() ? anchor() : null
    syncScrollerGeometry()
    recomputeUnits()
    if (held) keep(held)
    apply()
  }

  /** one apply per animation frame: a scroll burst (wheel fling) costs
   *  one window patch per frame, not one per scroll event */
  let scrollRaf = 0
  function onScroll() {
    if (scrollRaf) return
    scrollRaf = requestAnimationFrame(() => {
      scrollRaf = 0
      apply()
    })
  }

  /** pending row measurements batch into ONE rAF: the pass reads every
   *  pending row's offsetHeight together — the first read flushes
   *  layout once, the rest ride the clean tree */
  const pending = new Map<string | number, HTMLElement>()
  let measureRaf = 0
  function measure(index: number, el: HTMLElement | null) {
    if (!el) return
    const unit = Math.floor(index / stride)
    if (opts.keyAt && keys[unit] === undefined) return
    pending.set(keyOfUnit(unit), el)
    if (measureRaf) return
    measureRaf = requestAnimationFrame(() => {
      measureRaf = 0
      let changed = false
      for (const [unit, row] of pending) {
        // the stored pitch includes the grid gap — the real row-to-row
        // distance a spacer must stand in for (offsetHeight alone
        // drifted one gap per row on the cards grid)
        // (a hidden row reads 0: no measure at all)
        const h = row.offsetHeight + gap
        if (row.offsetHeight > 0 && Math.abs((heights.get(unit) ?? 0) - h) > 0.5) {
          heights.set(unit, h)
          changed = true
        }
      }
      pending.clear()
      if (changed) refresh()
    })
  }

  let ro: ResizeObserver | null = null
  let boundEl: HTMLElement | null = null

  /** tear the binding down — listener off, observer dead, rAFs canceled.
   *  Runs on container re-create (the old element is gone; its binding
   *  must not outlive it) and on scope dispose (the runs table's
   *  scroller outlives the page — a missing teardown leaked a listener,
   *  an observer and the walked-list closure per visit) */
  function unbind() {
    if (scrollRaf) {
      cancelAnimationFrame(scrollRaf)
      scrollRaf = 0
    }
    if (measureRaf) {
      cancelAnimationFrame(measureRaf)
      measureRaf = 0
    }
    pending.clear()
    pendingTop = null
    if (scroller) scroller.removeEventListener('scroll', onScroll)
    scroller = null
    ro?.disconnect()
    ro = null
    boundEl = null
  }

  function bind() {
    const el = opts.container.value
    if (!el) return
    // A RE-CREATED CONTAINER: the v-else flip after a zero-result
    // filter, the table↔cards switch — the new element takes the
    // binding over (`if (!el || ro) return` left the second element
    // inert: the listener + observer stayed on the detached one)
    if (ro && boundEl !== el) unbind()
    if (ro) return
    boundEl = el
    scroller = resolveScroller(el)
    scroller.addEventListener('scroll', onScroll, { passive: true })
    ro = new ResizeObserver(() => {
      // a width change re-flows every row (and may change WHO scrolls):
      // drop the cache so heights re-measure and re-resolve the scroller.
      // The compared width is the CONTAINER's own clientWidth — the
      // observer watches two targets (container + scroller) and an
      // entry can be either; reading entries[0] flip-flopped the clear
      // on alternate callbacks when the two widths differ
      // hidden: the window, the measures and the scroller stay as they
      // are for the list's return
      if (viewportHeight() > 0 && !hasBox(el)) return apply()
      const w = el.clientWidth
      if (w !== scrollerWidth) {
        scrollerWidth = w
        heights.clear()
        if (scroller) scroller.removeEventListener('scroll', onScroll)
        scroller = resolveScroller(el)
        scroller.addEventListener('scroll', onScroll, { passive: true })
      }
      refresh()
    })
    ro.observe(el)
    if (scroller !== el) ro.observe(scroller)
    scrollerWidth = el.clientWidth
    refresh()
  }

  function reset() {
    heights.clear()
    refresh()
  }

  function scrollToIndex(index: number) {
    const el = opts.container.value
    if (!el || !scroller) return
    recomputeUnits()
    const unit = Math.floor(index / stride)
    const top = offsets[Math.max(0, Math.min(unit, unitCount.value))] ?? 0
    if (scroller === el) el.scrollTop = top
    else {
      // the same scroll-invariant content offset as geometry(): read
      // BEFORE the scroll (it is invariant, but the read is honest
      // against the CURRENT scroll either way)
      const off = contentOffset(el, scroller)
      scroller.scrollTop = top + off
    }
    apply()
  }

  function isVisible(index: number): boolean {
    const unit = Math.floor(index / stride)
    return unit >= start.value && unit < end.value
  }

  function slots(pinned: readonly number[] = []): VirtualSlot[] {
    void revision.value
    return slotsFor(offsets, start.value, end.value, pinned)
  }

  watch(opts.container, bind, { immediate: true })
  watch(opts.count, refresh, { immediate: true })
  if (getCurrentScope()) onScopeDispose(unbind)

  return { start, end, padTop, padBottom, measure, reset, refresh, scrollToIndex, isVisible, slots }
}
