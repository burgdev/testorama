/**
 * useScrollFold (fix-mobile-parity-2, extracted from the report's
 * tests pane — the owner's ask "Defect scroll down needs to hide
 * header on mobile as well, same as tests" made the fold a LAW, not
 * a view-local trick): ONE guarded POSITION fold for scroll surfaces
 * that collapse their head chrome on mobile.
 *
 * The law, verbatim from the tests list (TestRunReportView's fix
 * round, where it was measured):
 *   POSITION, not direction — fold once the surface scrolls past
 *   foldAt (32px), unfold only back under unfoldAt (8px). HYSTERESIS:
 *   the 24px dead band keeps a clamped scrollTop after a fold from
 *   reaching the unfold line.
 *   RANGE GUARD — fold only when the surface's scroll range exceeds
 *   what the fold can free plus margin: folding frees ~freesPx of
 *   scrollHeight; on a short list the range shrank under the
 *   threshold, scrollTop clamped back below it, the head unfolded,
 *   the range returned — three flips on a 73px range (the measured
 *   repro). A short/filtered list never folds; the header stays put.
 *   SNAP, never animate — the caller's CSS snaps the height and
 *   fades the content (§6.2's collapse law, L11); nothing here
 *   animates.
 */
import { ref, type Ref } from 'vue'

export interface ScrollFoldOptions {
  /** fold once scrollTop passes this (default 32) */
  foldAt?: number
  /** unfold only once scrollTop falls back under this (default 8) */
  unfoldAt?: number
  /** the height the fold frees, for the range guard (default 96) */
  freesPx?: number
}

export function useScrollFold(el: Ref<HTMLElement | null>, opts: ScrollFoldOptions = {}) {
  const foldAt = opts.foldAt ?? 32
  const unfoldAt = opts.unfoldAt ?? 8
  const freesPx = opts.freesPx ?? 96

  const folded = ref(false)

  /** bind to the scroll surface's @scroll.passive — reads position,
   *  writes the one flag */
  function onScroll() {
    const node = el.value
    if (!node) return
    // RANGE GUARD: a scroll range the fold itself could exhaust never
    // folds (the flip-flop repro above)
    if (node.scrollHeight - node.clientHeight <= freesPx + foldAt) {
      if (folded.value) folded.value = false
      return
    }
    // HYSTERESIS: the unfold line sits below the fold line
    const next = node.scrollTop > (folded.value ? unfoldAt : foldAt)
    if (next !== folded.value) folded.value = next
  }

  return { folded, onScroll }
}
