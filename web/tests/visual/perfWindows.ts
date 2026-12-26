/**
 * WHAT THE MOTION PROBE JUDGES (openspec improve-web-performance, ruling
 * R12; journey-battery "The motion probe reads its own windows"): the
 * frames that begin inside an interaction, and no other. Pure, so the unit
 * cell (tests/perfProbeWindows.spec.ts) stages the frames.
 */

/** one interaction, in the page's own clock (ms) */
export interface Interaction {
  label: string
  start: number
  end: number
}

/** one animation frame by rAF: the tick before it and the wall time to the
 *  next */
export interface Frame {
  start: number
  dur: number
}

/** one Long Animation Frame entry, wall ms; `sl` is its style and layout */
export interface Loaf {
  start: number
  dur: number
  sl: number
}

/** the three readings of an interaction, each its worst frame */
export const READINGS = {
  frame: 'frame, budget ms',
  styleAndLayout: 'style and layout, budget ms',
  dropped: 'dropped frame, wall ms',
} as const

export const metricOf = (label: string, reading: keyof typeof READINGS) => `${label} ${READINGS[reading]}`

/** the worst frame of each reading inside each interaction. A frame and its
 *  limit are both wall time (the rAF reading) or both budget time, wall over
 *  the slow-down (the two LoAF readings). An interaction without a long
 *  frame reads 0. */
export function readWindows(
  interactions: Interaction[],
  frames: Frame[],
  loaf: Loaf[],
  slowDown: number,
): Record<string, number> {
  const read: Record<string, number> = {}
  for (const w of interactions) {
    const inside = (e: { start: number }) => e.start >= w.start && e.start <= w.end
    const long = loaf.filter(inside)
    read[metricOf(w.label, 'frame')] = Math.max(0, ...long.map((e) => e.dur / slowDown))
    read[metricOf(w.label, 'styleAndLayout')] = Math.max(0, ...long.map((e) => e.sl / slowDown))
    read[metricOf(w.label, 'dropped')] = Math.max(0, ...frames.filter(inside).map((e) => e.dur))
  }
  return read
}
