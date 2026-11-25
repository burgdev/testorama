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
 *   SNAP, never animate — the caller's CSS snaps the height; the
 *   motion the reader sees is the caller's (the report slides the
 *   content below the head through a transform — layout never
 *   animates, L11); nothing here animates.
 *
 * THE UNFOLDED-GEOMETRY REPAIR (fix-mobile-report-regressions task 8,
 * the owner's report 3: "it jumps between this two states"): the guard
 * used to read the LIVE range — but a folded surface has already grown
 * by exactly what the fold freed, so its live range is one head-height
 * shorter than the list it judges. Comparing that against a threshold
 * meant for the unfolded list un-folded every list whose range sat
 * within one head-height of the line, and the very next scroll event
 * folded it again: a two-state jump on each scroll event. The guard now
 * always judges the UNFOLDED range (the live range plus what the fold
 * freed), which is fold's own invariant: after a legal fold the range
 * that remains still exceeds the fold line, so no clamp can ever
 * reach the unfold line.
 *
 * The freed height is MEASURED (`frees`, the head block's own height
 * while it shows) when the caller offers it — a constant guess is
 * wrong by however much the head really measures (the report freed
 * 103px at 390 against the old 96 default: the 7px band between the
 * two was the repro) and the head changes height with the viewport.
 */
import { ref, type Ref } from 'vue'

export interface ScrollFoldOptions {
  /** fold once scrollTop passes this (default 32) */
  foldAt?: number
  /** unfold only once scrollTop falls back under this (default 8) */
  unfoldAt?: number
  /** the height the fold frees, for the range guard (default 96) — the
   *  constant fallback when no `frees` resolver is given */
  freesPx?: number
  /** the fold's freed height, MEASURED: the head block's border-box
   *  height while it is showing (read before every fold; the fold
   *  collapses the thing measured, so the last showing value sticks) */
  frees?: () => number
}

export function useScrollFold(el: Ref<HTMLElement | null>, opts: ScrollFoldOptions = {}) {
  const foldAt = opts.foldAt ?? 32
  const unfoldAt = opts.unfoldAt ?? 8
  const freesPx = opts.freesPx ?? 96

  const folded = ref(false)
  /** what the fold frees: the constant until a showing head is measured */
  let freed = freesPx

  /** bind to the scroll surface's @scroll.passive — reads position,
   *  writes the one flag */
  function onScroll() {
    const node = el.value
    if (!node) return
    // measure the head while it SHOWS (a folded head has no height)
    if (!folded.value && opts.frees) {
      const live = opts.frees()
      if (live > 0) freed = live
    }
    // RANGE GUARD on the UNFOLDED geometry: the live range plus what the
    // fold already freed (the folded pane is exactly that much taller)
    const range = node.scrollHeight - node.clientHeight + (folded.value ? freed : 0)
    if (range <= freed + foldAt) {
      if (folded.value) folded.value = false
      return
    }
    // HYSTERESIS: the unfold line sits below the fold line
    const next = node.scrollTop > (folded.value ? unfoldAt : foldAt)
    if (next !== folded.value) folded.value = next
  }

  return { folded, onScroll }
}
