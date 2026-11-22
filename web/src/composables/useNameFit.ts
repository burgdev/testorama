/**
 * useNameFit (fix-report-overview DESIGN §2a): the measured name-fit
 * ladder for TorStatusCounts — WHY MEASURED and not a container query
 * or the 640/1023 media law (the ruling, verbatim in intent): the
 * point where names stop fitting depends on the CONTENT (digit count,
 * which statuses are non-zero, the font) and on the HOST width, not
 * the viewport. A container query cannot see its own content's width,
 * so any threshold would be a guess that breaks at 12,480 results.
 *
 * THE LADDER (one step down per fit failure, all-or-nothing per step):
 *   rung 0  names on, full numerals
 *   rung 1  names off — ALL of them together (a row with some names
 *           shown and others hidden reads broken)
 *   rung 2  compact numerals (5+ digits → the truncated 3-sig-fig
 *           figure, compactCount — truncate, never round)
 *   rung 3  wrap (the CSS turns the row into a grid/flow; it always
 *           "fits" — hosts with overflow='scroll' never take it)
 *
 * How: a ResizeObserver on the group; its callback (after layout,
 * before paint — no flash) probes the rungs by writing data-rung on
 * the element and reading scrollWidth vs clientWidth, then writes the
 * FINAL rung once (also to the reactive ref, so Vue's binding agrees
 * with the DOM). Content changes re-run the ladder (the caller's
 * watch), resizes re-run it through the observer. No rAF loops, no
 * timers. The probe writes are all within one JS task, so nothing
 * intermediate ever paints.
 */
import { onBeforeUnmount, ref, watch, type Ref } from 'vue'

export type NameFitRung = 0 | 1 | 2 | 3

export interface UseNameFitOptions {
  /** the ladder's allowed rungs in order (e.g. name='hide' starts at
   * 1; overflow='scroll' ends before the wrap rung) */
  rungs: NameFitRung[]
  /** a key that changes when the CONTENT changes (the counts string) —
   * same-key recompute is skipped (the cached rung is still correct) */
  key: () => string
}

export function useNameFit(el: Ref<HTMLElement | null>, opts: UseNameFitOptions) {
  const rung = ref<NameFitRung>(opts.rungs[0] ?? 0)
  let ro: ResizeObserver | undefined
  let lastKey = ''

  /** probe the ladder once; writes the final rung to the DOM and the
   *  ref. Synchronous, forces layout per probe (bounded: ≤3 reads). */
  function measure() {
    const node = el.value
    if (!node) return
    const last = opts.rungs[opts.rungs.length - 1] ?? 0
    for (const r of opts.rungs) {
      node.dataset.rung = String(r)
      // the wrap rung always fits by construction (it wraps); the
      // scroll hosts never include it
      if (r === last || node.scrollWidth - node.clientWidth <= 1) {
        rung.value = r
        return
      }
    }
    node.dataset.rung = String(rung.value)
  }

  // the row may mount late (loading branches own the pane first), so
  // the observers ride the ref itself, not onMounted
  watch(
    el,
    (node) => {
      ro?.disconnect()
      if (!node) return
      if (typeof ResizeObserver !== 'undefined') {
        ro = new ResizeObserver(() => measure())
        ro.observe(node)
        // children resizing (a count ticking, a font loading) change
        // the fit without the group's own box moving
        for (const t of Array.from(node.children ?? [])) ro.observe(t as Element)
      }
      measure()
    },
    { immediate: true },
  )

  // content changes: same key → the cached rung stands; new key →
  // re-climb the ladder from the top
  watch(
    opts.key,
    (k) => {
      if (k === lastKey) return
      lastKey = k
      measure()
    },
    { immediate: true },
  )

  onBeforeUnmount(() => ro?.disconnect())

  return rung
}
