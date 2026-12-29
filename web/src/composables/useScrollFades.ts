/**
 * useScrollFades (fix-one-shell, the audit's M5 + C3 pattern): the tab-
 * strip overflow affordance. A horizontally scrolling strip with its
 * scrollbar hidden gives no sign more tabs exist - this composable
 * keys `data-scroll` to the strip's live overflow position so CSS mask
 * fades can mark the edge(s) that hold more content:
 *
 *   'none'    everything fits (no fade)
 *   'start'   overflow, scrolled to the start (fade the RIGHT edge)
 *   'end'     overflow, scrolled to the end (fade the LEFT edge)
 *   'middle'  overflow, mid-strip (fade both edges)
 *
 * Semantics extracted byte-for-byte from the defect detail's tab strip
 * (DefectView, the C3 pattern): a passive scroll listener plus a
 * ResizeObserver on the strip AND its children (a label change or a
 * counter island resizing changes the overflow without any scroll).
 *
 * THE ENTRIES THAT COME AND GO (openspec simplify-settings-sections, lot 2):
 * the children were watched as the strip mounted and never again, so an
 * entry that stood there later (Preferences' account group, once the
 * sign-in probe answers) left the fade as it was. A MutationObserver on the
 * strip's child list (its whole subtree: a list inside the strip changes
 * its rows, not the strip's own children) watches the entries again from
 * that moment and reads the overflow once more.
 */
import { onBeforeUnmount, ref, watch, type Ref } from 'vue'

export type ScrollFadeState = 'none' | 'start' | 'middle' | 'end'

export function useScrollFades(el: Ref<HTMLElement | null>): Ref<ScrollFadeState> {
  const state = ref<ScrollFadeState>('none')
  let ro: ResizeObserver | undefined
  let mo: MutationObserver | undefined
  const watched = new Set<Element>()

  function read() {
    const node = el.value
    if (!node) return
    const more = node.scrollWidth - node.clientWidth > 1
    state.value = !more
      ? 'none'
      : node.scrollLeft <= 1
        ? 'start'
        : node.scrollLeft >= node.scrollWidth - node.clientWidth - 1
          ? 'end'
          : 'middle'
  }

  /** the strip's children, each watched once (an entry that came late is
   *  watched from the moment it stands there); the strip itself with them
   *  (observed again is observed no further: the observer's own rule) */
  function watchEntries(node: HTMLElement) {
    if (typeof ResizeObserver === 'undefined') return
    ro ??= new ResizeObserver(read)
    ro.observe(node)
    for (const t of node.children) {
      if (watched.has(t)) continue
      watched.add(t)
      ro.observe(t)
    }
  }

  // the strip may mount late (a loading branch owns the pane first), so
  // the listeners ride the ref itself, not onMounted
  watch(
    el,
    (node, prev) => {
      prev?.removeEventListener('scroll', read)
      ro?.disconnect()
      mo?.disconnect()
      ro = undefined
      mo = undefined
      watched.clear()
      if (!node) return
      node.addEventListener('scroll', read, { passive: true })
      watchEntries(node)
      if (typeof MutationObserver !== 'undefined') {
        mo = new MutationObserver(() => {
          watchEntries(node)
          read()
        })
        mo.observe(node, { childList: true, subtree: true })
      }
      read()
    },
    { immediate: true },
  )

  onBeforeUnmount(() => {
    el.value?.removeEventListener('scroll', read)
    ro?.disconnect()
    mo?.disconnect()
  })

  return state
}
