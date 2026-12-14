/**
 * THE live-list composable (add-design-system S-L, DESIGN.md §8.5,
 * the NEW-ITEMS rule): rows arriving from background refreshes NEVER
 * shift the user's view. A list the user is watching top-of (scroll
 * at top, pointer not over it, newest-first order) may take arrivals
 * straight in — with the one-time accent flash (§6.2 data tier, the
 * host keys its row flash like every other changed count). Any other
 * position holds arrivals in the `TorNewItemsPill` buffer ("3 new
 * testruns · Show") until the user reveals them. Revealing NEVER
 * happens on its own — scrolling back to top does not auto-reveal;
 * only the pill's click does.
 *
 * WHAT THIS OWNS vs THE HOST: the host owns the list itself (its
 * fetch, its sort, its rows). On every background refresh it calls
 * `classify(page, current)` and acts on the verdict:
 *  - `updates` — ids the list already renders: settle in place
 *    (§8.5 row 1 — a run finishing in view updates its row; the
 *    status capsule crossfades, counts flash; NO toast, NO pill);
 *  - `land` — new ids the user may see arrive: insert now (top of a
 *    newest-first list), flash once;
 *  - everything else joins the pill buffer (`pending`), merged by id
 *    so a row seen twice holds ONE pending slot with the FRESHEST
 *    snapshot.
 * `reveal()` drains the buffer (the host merges the rows) and scrolls
 * to the arrival anchor — top for newest-first, bottom for asc lists
 * (arrivals append at the end there, and the anchor must face them).
 *
 * TRANSPORT-AGNOSTIC BY DESIGN: this composable never touches
 * `stores/live.ts`. The SSE/polling wiring stays the host's (its
 * topics, its refetch cadence — TestRunsView already merges page one
 * against the walked list); this is the one shared home of the
 * where-is-the-user decision so the runs list, the defects registry,
 * the cases list and the report (§8.5's four surfaces) cannot drift.
 *
 * A11Y: the pill announces the pending count into `#tor-live`
 * (TorNewItemsPill's job — the composable stays DOM-quiet).
 */
import { computed, nextTick, onBeforeUnmount, ref, watch, type ComputedRef, type Ref } from 'vue'

/** what one background refresh produced, classified (§8.5 rows 1–2) */
export interface LiveListVerdict<T> {
  /** ids the list already renders — settle in place, never held */
  updates: T[]
  /** NEW ids the user may see arrive — insert now, flash once */
  land: T[]
}

export interface UseLiveListOptions<T> {
  /** the row identity (the entity id) */
  keyOf: (row: T) => string
  /** is the list newest-first (arrivals land at the TOP)? Default
   *  true — an asc list holds arrivals (they land at the far end the
   *  user is not watching) and reveals to the BOTTOM anchor */
  newestFirst?: () => boolean
  /** scroll-top tolerance in px (default 8 — a hair above the fold
   *  still counts as "at top"; the pill is for real distance) */
  topTolerancePx?: number
}

export interface UseLiveList<T> {
  /** bind to the list's SCROLL CONTAINER (the element that scrolls) */
  container: Ref<HTMLElement | null>
  /** the user's scroll is at the list top (within tolerance) */
  atTop: Ref<boolean>
  /** the pointer is over the list (a row under the cursor never moves) */
  hovering: Ref<boolean>
  /** rows held by the pill, arrival order, freshest snapshot per key */
  pending: Ref<T[]>
  pendingCount: ComputedRef<number>
  /** classify a background refresh's page against the rendered list */
  classify: (page: readonly T[], current: readonly T[]) => LiveListVerdict<T>
  /** the pill's click: drain the buffer (merge the rows), scroll to
   *  the arrival anchor on the next tick — never called implicitly */
  reveal: () => T[]
  /** forget held rows (a filter/scope switch invalidated them) */
  clear: () => void
}

export function useLiveList<T>(opts: UseLiveListOptions<T>): UseLiveList<T> {
  const container = ref<HTMLElement | null>(null)
  const atTop = ref(true)
  const hovering = ref(false)
  const pending = ref([]) as Ref<T[]>
  const tolerance = opts.topTolerancePx ?? 8
  const newestFirst = opts.newestFirst ?? (() => true)

  // ── the scroll/hover probes (ELEMENT listeners only — the outside-
  //    click law L4 governs document/window pointer listeners; a
  //    scroll container's own scroll/pointer events are its own) ────
  let bound: HTMLElement | null = null

  function readTop(): void {
    if (bound) atTop.value = bound.scrollTop <= tolerance
  }

  function bind(el: HTMLElement | null): void {
    if (bound === el) return
    if (bound) {
      bound.removeEventListener('scroll', readTop)
      bound.removeEventListener('pointerenter', onEnter)
      bound.removeEventListener('pointerleave', onLeave)
    }
    bound = el
    if (el) {
      el.addEventListener('scroll', readTop, { passive: true })
      el.addEventListener('pointerenter', onEnter)
      el.addEventListener('pointerleave', onLeave)
      readTop()
    } else {
      atTop.value = true
    }
  }

  function onEnter(): void {
    hovering.value = true
  }
  function onLeave(): void {
    hovering.value = false
  }

  watch(container, (el) => bind(el), { immediate: true })
  onBeforeUnmount(() => bind(null))

  const pendingCount = computed(() => pending.value.length)

  /** held keys, for O(1) arrival checks */
  function heldKeys(): Set<string> {
    return new Set(pending.value.map(opts.keyOf))
  }

  function classify(page: readonly T[], current: readonly T[]): LiveListVerdict<T> {
    // refresh the scroll probe FIRST: a programmatic scroll (scroll
    // restoration, an anchor jump, the demo pane's mounted position)
    // fires NO scroll event, and a stale atTop would let arrivals land
    // under a user who scrolled away — the exact bug the pill exists
    // to prevent. The listener keeps atTop reactive BETWEEN decides.
    readTop()
    const known = new Set(current.map(opts.keyOf))
    const held = heldKeys()
    const updates: T[] = []
    const arrivals: T[] = []
    for (const row of page) {
      const k = opts.keyOf(row)
      if (known.has(k)) updates.push(row)
      // a row already HELD takes the fresh snapshot in place — one
      // pending slot per id, never a duplicate count
      else if (held.has(k)) {
        const i = pending.value.findIndex((r) => opts.keyOf(r) === k)
        if (i !== -1) pending.value.splice(i, 1, row)
      } else arrivals.push(row)
    }
    // §8.5 row 2: land only at top of a newest-first list with the
    // pointer clear — everything else is the pill
    const land = atTop.value && !hovering.value && newestFirst() ? arrivals : []
    if (land !== arrivals) pending.value = [...pending.value, ...arrivals]
    return { updates, land }
  }

  function reveal(): T[] {
    const rows = pending.value
    pending.value = []
    // the host merges synchronously in the reveal handler; the scroll
    // must land AFTER the new rows are in the DOM
    void nextTick(() => {
      const el = bound
      if (!el) return
      el.scrollTop = newestFirst() ? 0 : el.scrollHeight
    })
    return rows
  }

  function clear(): void {
    pending.value = []
  }

  return { container, atTop, hovering, pending, pendingCount, classify, reveal, clear }
}
