/**
 * useStickyColumns (fable Block 0 R5, §2.3 scroll-fade + §2.6 "a table
 * that scrolls also pins its identifying column"): auto table layout
 * owns every column's width, so a SECOND pinned column's left offset
 * must track the first column's real rendered width — a hardcoded px
 * drifts the moment a chip, a font or a dataset changes it. The
 * composable measures the header row's leading cell and publishes it
 * as the --pin-1 property on the scroll container; the CSS then pins:
 *
 *   .pin-1 { position: sticky; left: 0 }
 *   .pin-2 { position: sticky; left: var(--pin-1, 0px) }
 *
 * (the pair is the testruns narrow law, §2.4: verdict + testrun both
 * stay visible while the rest of the row scrolls away).
 *
 * The re-reads ride the same observers as useScrollFades (a passive
 * ResizeObserver on the scroller and its content — a wider chip
 * redistributes the table's auto columns without any scroll event),
 * and the listeners ride the ref itself so a late-mounting table
 * (a loading branch owns the pane first) is measured too.
 */
import { onBeforeUnmount, watch, type Ref } from 'vue'

export function useStickyColumns(el: Ref<HTMLElement | null>): void {
  let ro: ResizeObserver | undefined

  function read() {
    const node = el.value
    if (!node) return
    // the header row's first cell is the column's widest honest proxy
    // (auto layout sizes the column to its widest cell; the header is
    // stable across data refreshes, present in every mode)
    const cell = node.querySelector('thead tr:first-child > th')
    if (cell instanceof HTMLElement) {
      node.style.setProperty('--pin-1', `${cell.offsetWidth}px`)
    }
  }

  watch(
    el,
    (node) => {
      ro?.disconnect()
      if (!node) return
      if (typeof ResizeObserver !== 'undefined') {
        ro = new ResizeObserver(read)
        ro.observe(node)
        // the table (and any other direct child) resizes when the data
        // does — the trigger to re-measure the column
        for (const t of node.children) ro.observe(t as Element)
      }
      read()
    },
    { immediate: true },
  )

  onBeforeUnmount(() => ro?.disconnect())
}
