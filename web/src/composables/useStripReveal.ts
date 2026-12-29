/**
 * useStripReveal (openspec simplify-settings-sections, R9, lot 2): the part
 * of a strip that brings its OPEN ENTRY into view, in one composable every
 * strip of the house shares: the report's tab strip (PaneTabStrip, where it
 * lived first), Settings' section strip and Preferences'.
 *
 * The open entry stands whole inside the strip, clear of the fade mask
 * (`useScrollFades`, FADE_PX wide at an edge that holds more), on arrival,
 * after a pick (the `sources`: the open key, and the list it stands in),
 * after a scope switch, and when the strip's width or its entries change (a
 * ResizeObserver on the strip and on what stands in it; a MutationObserver
 * on the entries that come and go).
 *
 * TWO LAWS, from PaneTabStrip's own: ONLY THE STRIP MOVES (scrollIntoView
 * would move every scrolling ancestor too, and a pick never moves the page),
 * and IT MOVES AT ONCE (`behavior: 'instant'`, whatever the strip's
 * scroll-behavior): no animation, so nothing is owed to reduced motion.
 *
 * jsdom lays nothing out: scrollWidth and clientWidth read 0 there, and the
 * composable stands down (the cells script a strip's geometry by hand).
 */
import { onBeforeUnmount, watch, type Ref, type WatchSource } from 'vue'

/** the fade mask's width (each strip's CSS writes the same 24px): the open
 *  entry stands clear of it */
const FADE_PX = 24

/**
 * @param strip the scrolling strip (the ref may be set late: a loading
 *  branch can own the pane first, so the watchers ride the ref itself)
 * @param find the open entry inside the strip, read at each reveal
 * @param sources what names the open entry and its list (flushed after the
 *  DOM: the entry the key names is the one the patch drew)
 */
export function useStripReveal(
  strip: Ref<HTMLElement | null>,
  find: () => HTMLElement | null | undefined,
  sources: WatchSource[] = [],
): void {
  /** bring the open entry inside the visible part of a strip wider than its
   *  pane: clear of the fade at either edge; an entry already clear, or a
   *  strip that fits, moves nothing */
  function reveal() {
    const node = strip.value
    const target = find()
    if (!node || !target || node.scrollWidth <= node.clientWidth) return
    const box = node.getBoundingClientRect()
    const at = target.getBoundingClientRect()
    const past = at.left < box.left + FADE_PX
      ? at.left - box.left - FADE_PX
      : Math.max(0, at.right - box.right + FADE_PX)
    if (past !== 0) node.scrollBy?.({ left: past, behavior: 'instant' })
  }

  let resizes: ResizeObserver | undefined
  let entries: MutationObserver | undefined
  const watched = new Set<Element>()

  /** the strip and everything in it: a label or a count that lands widens
   *  its entry, and a late entry is watched from the moment it stands there */
  function watchSizes(node: HTMLElement) {
    if (typeof ResizeObserver === 'undefined') return
    resizes ??= new ResizeObserver(reveal)
    for (const el of [node, ...node.querySelectorAll('*')]) {
      if (watched.has(el)) continue
      watched.add(el)
      resizes.observe(el)
    }
  }

  watch(
    strip,
    (node) => {
      resizes?.disconnect()
      entries?.disconnect()
      resizes = undefined
      entries = undefined
      watched.clear()
      if (!node) return
      watchSizes(node)
      if (typeof MutationObserver !== 'undefined') {
        // the entries that come and go (Preferences' account group after the
        // sign-in probe; a scope's list under its open section)
        entries = new MutationObserver(() => {
          watchSizes(node)
          reveal()
        })
        entries.observe(node, { childList: true, subtree: true })
      }
      reveal()
    },
    { immediate: true },
  )
  // the open entry and its list, after the DOM is patched
  if (sources.length > 0) watch(sources, reveal, { flush: 'post' })

  onBeforeUnmount(() => {
    resizes?.disconnect()
    entries?.disconnect()
  })
}
