/**
 * useWheelSideways (openspec unify-defects-runs-look, design 4, the
 * registry's strips): ON A FINE POINTER an OVERFLOWING one-line strip
 * takes a VERTICAL wheel as its sideways scroll, so a mouse without a
 * horizontal wheel reaches the strip's tail. (On a coarse pointer there
 * are no wheel events to borrow: a finger swipes the strip itself.) One
 * composable serves both of the registry's strips (the quick row and the
 * status chips).
 *
 * THE GUARDRAILS (N1):
 *   - it acts only while the strip can scroll the wheel's way: a strip
 *     that fits, or one already at the end the wheel points to, is left
 *     alone, so the wheel passes to the scroll container under the pointer
 *     (the lane's `.lane-scroll` at the wide tiers, the page at 390: the
 *     page never traps);
 *   - a horizontal wheel (a trackpad's deltaX, Shift+wheel as the browser
 *     reports it) is never touched: the browser scrolls the strip itself;
 *   - a pinch-zoom wheel (ctrlKey) is never touched;
 *   - no smooth scroll: the scroll position moves by the wheel's own
 *     pixels, never animated;
 *   - a focused control inside the strip scrolls into view by the
 *     browser's own focus scroll, so the tail is reachable without a
 *     pointer.
 *
 * THE RELEASE TARGET (openspec unify-defects-runs-look, design 4, the fix
 * round's F-R1, the master's ruling): the strip sits OUTSIDE the lane's
 * list scroller (siblings under the lane root), so at the wide tiers no
 * scroll container sits under the pointer and the released wheel would
 * move nothing. The host may pass a `release` ref (the lane's
 * `.lane-scroll`): at the strip's end the wheel's delta is FORWARDED to
 * that target — only while the target itself can scroll (else the
 * pointer's container as today), clamped at its ends, by the wheel's own
 * pixels (never animated). Without a release target, or with one that
 * cannot scroll, the behaviour is the guardrail's own: released, never
 * prevented, never trapping.
 */
import { onBeforeUnmount, watch, type Ref } from 'vue'

/** one wheel step in px: a line wheel reads 16px a line, a page wheel the
 *  scrolled axis's own length (the strip scrolls its WIDTH, the vertical
 *  release target its HEIGHT — the pre-review's F6) */
function pixels(e: WheelEvent, node: HTMLElement, vertical = false): number {
  if (e.deltaMode === 1) return e.deltaY * 16
  if (e.deltaMode === 2) return e.deltaY * (vertical ? node.clientHeight : node.clientWidth)
  return e.deltaY
}

export function useWheelSideways(el: Ref<HTMLElement | null>, release?: Ref<HTMLElement | null>): void {
  function onWheel(e: WheelEvent): void {
    const node = el.value
    if (!node || e.defaultPrevented || e.ctrlKey) return
    // a horizontal wheel (or a diagonal one that leans sideways) is the
    // browser's own; only a vertical wheel is borrowed
    if (e.deltaY === 0 || Math.abs(e.deltaX) >= Math.abs(e.deltaY)) return
    const max = node.scrollWidth - node.clientWidth
    if (max <= 1) return // the strip fits: nothing to scroll
    const toEnd = e.deltaY > 0
    // at the end the wheel points to: FORWARD it (the fix round's F-R1)
    // to the host's release target while that target can scroll — the
    // list scrolls on under the pointer; else pass it on (no
    // preventDefault), the scroll container under the pointer takes it
    if (toEnd ? node.scrollLeft >= max - 1 : node.scrollLeft <= 0) {
      const target = release?.value
      const targetMax = target ? target.scrollHeight - target.clientHeight : 0
      // gate by DIRECTION (the pre-review's F6): the forward applies only
      // while the target can still move THE WHEEL'S WAY — at the target's
      // own end the wheel is released (never prevented), so the page takes
      // over and nothing swallows it
      const targetCanMove = target && (toEnd ? target.scrollTop < targetMax - 1 : target.scrollTop > 0)
      if (target && targetCanMove && targetMax > 1) {
        e.preventDefault()
        const d = pixels(e, target, true)
        target.scrollTop = Math.max(0, Math.min(targetMax, target.scrollTop + (toEnd ? d : -d)))
      }
      return
    }
    e.preventDefault()
    node.scrollLeft = Math.max(0, Math.min(max, node.scrollLeft + pixels(e, node)))
  }

  // the strip may mount late (a branch owns the pane first): the listener
  // rides the ref itself; non-passive, since it may cancel the page scroll
  watch(
    el,
    (node, prev) => {
      prev?.removeEventListener('wheel', onWheel)
      node?.addEventListener('wheel', onWheel, { passive: false })
    },
    { immediate: true },
  )
  onBeforeUnmount(() => el.value?.removeEventListener('wheel', onWheel))
}
