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
 *     alone, so the wheel moves the scroll container under the pointer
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
 * that target — only while the target itself can scroll, clamped at its
 * ends, by the wheel's own pixels (never animated).
 *
 * THE CONTAINER UNDER THE POINTER (openspec
 * fix-grouping-control-and-defect-head, F2, the implementer's measure):
 * a target that cannot scroll (the lane's scroller at the phone tiers,
 * where the list sits in the page's own container) hands the wheel to
 * the first ancestor of the strip that can still scroll the wheel's way
 * — the page's own scroll chain, read once per wheel — by the wheel's
 * pixels, and prevents it there. Released alone (no preventDefault, the
 * browser's default scroll) loses ONE wheel on this strip at a touch
 * tier: measured in Chromium 156 at 390 coarse (code review round 2,
 * Playwright 1.64.1), the FIRST wheel over the strip after the page
 * loads moves nothing, the snap on or off alike, where every later wheel
 * scrolls the container under the pointer natively and a fine pointer's
 * first wheel does too. That first wheel IS PINNED: the coarse journey's
 * first step (`ds-defects-look`, F2 (b)) reds when this fallback is
 * removed (the release target's forward kept) and stays green with it.
 * Forwarded by the composable, the wheel always moves what can move: the
 * page never traps. Where nothing under the pointer can move the wheel's
 * way, the wheel is released (never prevented): the behaviour is the
 * guardrail's own.
 *
 * THE WRITE FIRST, THEN THE READ-BACK (openspec
 * fix-grouping-control-and-defect-head, design 2; the opus UI
 * re-confirmation's F2): the handler decides "at its end" from a read
 * AFTER its own write, never from the prevent alone. At the touch tier a
 * snap container rounds a short step back in the write itself (Chromium
 * re-snaps on a programmatic scroll: a write of 4 read back as 0), and a
 * handler that prevented first and read `scrollLeft` before the write
 * swallowed every wheel while the strip sat short of its end: the page
 * traps, against the N1 guardrail. A write that does not move the strip
 * (less than half a pixel THE WHEEL'S WAY) IS the
 * strip's end: that wheel takes the at-end branch (`forward`) and is
 * never prevented by the strip. `preventDefault` follows a write that
 * moved, and only then. The strip's snap is a touch-tier property now
 * (the lane's two rules scope to `(pointer: coarse)` alone): at a fine
 * pointer a wheel step moves the strip by its own pixels at every width.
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

/** can `el` still scroll the wheel's way? (an element with room to move,
 *  and not already at the end the wheel points to) */
function canMove(el: HTMLElement, toEnd: boolean): boolean {
  const max = el.scrollHeight - el.clientHeight
  if (max <= 1) return false
  return toEnd ? el.scrollTop < max - 1 : el.scrollTop > 0
}

/** the scroll container under the pointer: the first of the strip's
 *  ancestors that scrolls (overflow-y auto or scroll) and can still move
 *  the wheel's way, else the page's own scroller — the browser's scroll
 *  chain in DOM order, a scroller at its own end passing the wheel up */
function containerUnder(node: HTMLElement, toEnd: boolean): HTMLElement | null {
  for (let n = node.parentElement; n; n = n.parentElement) {
    if (/(auto|scroll)/.test(getComputedStyle(n).overflowY) && canMove(n, toEnd)) return n
  }
  const page = document.scrollingElement as HTMLElement | null
  return page && page !== node && canMove(page, toEnd) ? page : null
}

export function useWheelSideways(el: Ref<HTMLElement | null>, release?: Ref<HTMLElement | null>): void {
  /** THE AT-END BRANCH (the fix round's F-R1, extracted): FORWARD the
   *  wheel to the host's release target while that target can scroll — the
   *  list scrolls on under the pointer; else to the container under the
   *  pointer (fix-grouping-control-and-defect-head, F2: a released wheel
   *  is absorbed over a snap strip at a touch tier); where nothing can
   *  move, pass it on (no preventDefault) */
  function forward(e: WheelEvent, toEnd: boolean): void {
    const node = el.value
    if (!node) return
    const target = release?.value
    // gate by DIRECTION (the pre-review's F6): the forward applies only
    // while the target can still move THE WHEEL'S WAY
    const dest = target && canMove(target, toEnd) ? target : containerUnder(node, toEnd)
    if (!dest) return // nothing under the pointer can move: released, never prevented
    e.preventDefault()
    const max = dest.scrollHeight - dest.clientHeight
    // the wheel's MAGNITUDE in its own direction (`pixels` is signed: a wheel
    // up already reads negative, so the sign is never applied twice)
    const d = Math.abs(pixels(e, dest, true))
    dest.scrollTop = Math.max(0, Math.min(max, dest.scrollTop + (toEnd ? d : -d)))
  }

  function onWheel(e: WheelEvent): void {
    const node = el.value
    if (!node || e.defaultPrevented || e.ctrlKey) return
    // a horizontal wheel (or a diagonal one that leans sideways) is the
    // browser's own; only a vertical wheel is borrowed
    if (e.deltaY === 0 || Math.abs(e.deltaX) >= Math.abs(e.deltaY)) return
    const max = node.scrollWidth - node.clientWidth
    if (max <= 1) return // the strip fits: nothing to scroll
    const toEnd = e.deltaY > 0
    const before = node.scrollLeft
    // a strip ALREADY at the end the wheel points to writes nothing: forward
    if (toEnd ? before >= max - 1 : before <= 0) {
      forward(e, toEnd)
      return
    }
    // THE WRITE FIRST, THEN THE READ-BACK (fix-grouping-control-and-defect-head,
    // F2): a write that leaves the strip where it sat (under half a pixel
    // the wheel's way) IS the strip's end — at the
    // touch tier a snap container rounds the step back in the write itself.
    // That wheel takes the at-end branch: forwarded or released, never
    // prevented by the strip (the page never traps)
    node.scrollLeft = Math.max(0, Math.min(max, before + pixels(e, node)))
    // moved at least half a pixel THE WHEEL'S WAY: a 1 px step on a free
    // strip is a move (the container must not scroll with it), and a snap
    // that rounds the write the wrong way is not
    const moved = (node.scrollLeft - before) * (toEnd ? 1 : -1)
    if (moved < 0.5) {
      forward(e, toEnd)
      return
    }
    // the write MOVED the strip: the wheel is the strip's own, prevented
    // now and only now (never before the write)
    e.preventDefault()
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
