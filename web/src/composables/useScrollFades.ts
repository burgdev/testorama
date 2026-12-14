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
 */
import { onBeforeUnmount, ref, watch, type Ref } from 'vue'

export type ScrollFadeState = 'none' | 'start' | 'middle' | 'end'

export function useScrollFades(el: Ref<HTMLElement | null>): Ref<ScrollFadeState> {
  const state = ref<ScrollFadeState>('none')
  let ro: ResizeObserver | undefined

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

  // the strip may mount late (a loading branch owns the pane first), so
  // the listeners ride the ref itself, not onMounted
  watch(
    el,
    (node, prev) => {
      prev?.removeEventListener('scroll', read)
      ro?.disconnect()
      if (!node) return
      node.addEventListener('scroll', read, { passive: true })
      if (typeof ResizeObserver !== 'undefined') {
        ro = new ResizeObserver(read)
        ro.observe(node)
        for (const t of node.children) ro.observe(t as Element)
      }
      read()
    },
    { immediate: true },
  )

  onBeforeUnmount(() => {
    el.value?.removeEventListener('scroll', read)
    ro?.disconnect()
  })

  return state
}
