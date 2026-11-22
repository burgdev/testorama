/**
 * defectBarsGeometry — the pure pixel-space geometry for DefectBars'
 * interactive plot (fix-mobile-defects-comments: the owner's report —
 * "the occurrences chart renders no axis/value labels"; a touch
 * finger has no hover, so the plot's numbers must be ON it).
 *
 * Extracted beside the component (the jsdom-testable law: derivation
 * is pure and unit-tested; the SFC renders it). The MEASURED width is
 * the input — the component feeds the svg's clientWidth; tests feed
 * literals.
 */
export interface BarPoint {
  /** occurrence count; 0 renders no bar */
  v: number
  /** tooltip + aria text (run label) */
  label?: string
}

/** a rendered bar in pixel space (the interactive plot) */
export interface PlotBar extends BarPoint {
  x: number
  w: number
  h: number
  y: number
  /** the value label's baseline y (only read when values are on) */
  valueY: number
}

/** the plot's pixel-space layout.
 *
 * `w`  the MEASURED rendered width in px
 * `h`  the strip's height in px
 *
 * THE LABEL-SLOT LAW (the review's must-fix 3: the values rule checked
 * only `slot >= 24` and ignored DIGIT COUNT — a 4-digit count is ~28px
 * at the 12px floor, overruns its slot, collides with neighbors and
 * clips at the svg edge): a slot carries labels only when it fits BOTH
 * the 24px minimum AND the widest value at ~7px/digit + 6px breathing
 * (2px pad a side + slack). Narrower slots (many runs, or big counts)
 * keep the full bar height and render no labels — the per-bar titles +
 * aria stay the honest channel there.
 */
export function plotBars(points: BarPoint[], w: number, h: number): { bars: PlotBar[]; values: boolean } {
  const n = points.length
  if (!n || w <= 0) return { bars: [], values: false }
  const slot = w / n
  const max = Math.max(...points.map((p) => p.v), 1)
  const need = String(max).length * 7 + 6
  const values = slot >= 24 && slot >= need
  const gap = n > 30 ? 0.4 : n > 12 ? 0.8 : 1.2
  const bw = Math.max(0.6, slot - gap)
  const plotH = values ? Math.max(8, h - 14) : h
  const bars = points.map((p, i) => {
    // a firing run always reads, however small against the max
    const bh = p.v > 0 ? Math.max(1.2, (p.v / max) * plotH) : 0
    return { ...p, x: i * slot, w: bw, h: bh, y: h - bh, valueY: h - bh - 3 }
  })
  return { bars, values }
}
