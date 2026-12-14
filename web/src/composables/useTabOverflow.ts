/**
 * useTabOverflow (openspec unify-defects-runs-anatomy, Q4 / M12): THE
 * TABS LAW on a phone. Below 1024 a tab strip renders the tabs that fit
 * its measured width, in their order, and the rest collapse into ONE
 * More menu (DESIGN.md's tabs law; the precedent by symbol is
 * `DashboardTabs.vue`'s `recomputeOverflow`). From 1024 (or with no
 * layout: jsdom, a pre-paint mount) every tab renders and the strip
 * keeps its own scroll and fade.
 *
 * The composable owns only the measuring: the host renders
 * `tabs.slice(0, visibleCount)` in the strip and the rest in its menu.
 * Measuring a tab needs the tab on screen, so a MEASURE renders every
 * tab once (visibleCount = Infinity), caches each tab's width, and fits
 * from the cache; a resize (the `ResizeObserver` on the row) re-fits
 * from the cache with no re-render, and a change of the host's `signature`
 * (a label, a count badge, a tab gained or lost) re-measures.
 *
 *   row         the element whose content box the strip and the More
 *               trigger share (its clientWidth less its padding)
 *   enabled     the tier gate (below 1024): false renders every tab
 *   signature   any string that changes when a tab's width may change
 *
 * Two sites stand (the dashboards' strip and the defect detail's): the
 * extraction threshold for a `ui/` primitive is three, so this is a
 * composable, not a component (design 1, Q4).
 */
import { nextTick, onBeforeUnmount, ref, watch, type Ref } from 'vue'

export interface TabOverflowOptions {
  /** the tier gate: the measured prefix exists only while true */
  enabled: Ref<boolean>
  /** changes whenever a tab's rendered width may change */
  signature: () => string
  /** the strip's tab selector inside `row` (default `[role="tab"]`) */
  tabSelector?: string
  /** the More trigger's selector inside `row` (default `.tabs-more`) */
  moreSelector?: string
  /** the More trigger's width before it has rendered once (px) */
  moreReserve?: number
}

/** the fit itself, pure (the spec pins it without a layout): how many
 *  leading tabs of `widths` fit `avail`, the gap between each pair,
 *  reserving `more` (plus a gap) once anything is left over. Every tab
 *  fitting needs no reserve; at least one tab always stays */
export function fitTabs(widths: number[], avail: number, gap: number, more: number): number {
  const total = widths.reduce((s, w, i) => s + w + (i ? gap : 0), 0)
  if (total <= avail) return widths.length
  const room = avail - more - gap
  let acc = 0
  let n = 0
  for (const w of widths) {
    const next = acc + (n ? gap : 0) + w
    if (n > 0 && next > room) break
    acc = next
    n++
  }
  return Math.max(1, Math.min(n, widths.length))
}

export function useTabOverflow(row: Ref<HTMLElement | null>, opts: TabOverflowOptions) {
  const tabSel = opts.tabSelector ?? '[role="tab"]'
  const moreSel = opts.moreSelector ?? '.tabs-more'
  /** how many leading tabs the strip renders (Infinity: every tab) */
  const visibleCount = ref(Number.POSITIVE_INFINITY)
  /** the cached widths of every tab, measured with all of them on screen */
  let widths: number[] = []
  let gap = 2
  let moreW = opts.moreReserve ?? 96

  function contentWidth(el: HTMLElement): number {
    const cs = getComputedStyle(el)
    const pad = (parseFloat(cs.paddingLeft) || 0) + (parseFloat(cs.paddingRight) || 0)
    return el.clientWidth - pad
  }

  /** fit from the cache (a resize: no re-render) */
  function fit() {
    const el = row.value
    if (!opts.enabled.value || !el || !widths.length) {
      visibleCount.value = Number.POSITIVE_INFINITY
      return
    }
    const trig = el.querySelector<HTMLElement>(moreSel)
    if (trig?.offsetWidth) moreW = Math.max(moreW, trig.offsetWidth)
    visibleCount.value = fitTabs(widths, contentWidth(el), gap, moreW)
  }

  /** render every tab, read their widths, fit */
  async function measure() {
    visibleCount.value = Number.POSITIVE_INFINITY
    widths = []
    if (!opts.enabled.value) return
    await nextTick()
    const el = row.value
    // no layout (jsdom, a pre-paint mount): every tab renders, nothing
    // is ever hidden behind a measurement of zero
    if (!el || !el.clientWidth) return
    const tabs = [...el.querySelectorAll<HTMLElement>(tabSel)]
    const strip = tabs[0]?.parentElement
    if (strip) gap = parseFloat(getComputedStyle(strip).columnGap) || gap
    widths = tabs.map((t) => t.offsetWidth)
    fit()
  }

  let ro: ResizeObserver | null = null
  // the observer rides the REF (the strip mounts after the host's loading
  // branch and may remount), never onMounted
  watch(
    row,
    (node) => {
      ro?.disconnect()
      ro = null
      if (!node) return
      if (typeof ResizeObserver !== 'undefined') {
        ro = new ResizeObserver(() => fit())
        ro.observe(node)
      }
      void measure()
    },
    { immediate: true },
  )
  watch([opts.enabled, opts.signature], () => void measure())
  onBeforeUnmount(() => ro?.disconnect())

  return { visibleCount, measure }
}
