/**
 * STABILITY TAG HELPERS (add-analytics-foundations §4, task: stability
 * badges + smart tags in the run grid) — pure functions shared by BOTH
 * run-grid surfaces: TestRunTable's rows and TestRunsView's grouped
 * rows (the SFC re-exports them for historical importers; new code
 * imports this module directly — fix-honest-verdicts moved them out of
 * the .vue file so every tool resolves them, not just vue-tsc).
 *
 * Data honesty: new-fails and flaky come from the run's OWN counters
 * (snapshot columns, server-owned); the duration-deviation chip is a
 * WINDOW DERIVATION — the median is computed from the finished runs
 * currently in view (this page/group cache), never a server claim, and
 * the chip's title says so. Thresholds: ≥2× the median AND ≥1 minute
 * over it (a 4s-vs-2s jitter is noise, not a signal); no median below
 * 5 finished samples (too little history to judge).
 */
export type StabilityKind = 'new-fails' | 'flaky' | 'slow'

export interface StabilityTag {
  kind: StabilityKind
  /** the chip's visible text (the glyph is the concept; the label carries it) */
  label: string
  /** the full story for the tooltip / title attribute */
  title: string
}

/** a finished run's duration, or null (live runs / missing timestamps
 *  never enter the median) */
export function finishedDurationMs(l: {
  lifecycle?: string
  startedAt?: number
  endedAt?: number
}): number | null {
  if (!l.startedAt || !l.endedAt) return null
  const d = l.endedAt - l.startedAt
  return d > 0 ? d : null
}

/** the run's duration AS IT STANDS (a live run's elapsed so far counts —
 *  a run already past the deviation threshold is signal while running) */
export function currentDurationMs(
  l: { startedAt?: number; endedAt?: number },
  now = Date.now(),
): number | null {
  if (!l.startedAt) return null
  const end = l.endedAt ?? now
  const d = end - l.startedAt
  return d > 0 ? d : null
}

export interface DurationWindow {
  median: number
  samples: number
}

export const MEDIAN_MIN_SAMPLES = 5
export const SLOW_FACTOR = 2
export const SLOW_MIN_GAP_MS = 60_000

/** the median finished duration of the loaded window; null below the
 *  sample floor (the slow chip honestly does not render) */
export function windowMedianMs(items: Array<{ lifecycle?: string; startedAt?: number; endedAt?: number }>): DurationWindow | null {
  const durs = items
    .map(finishedDurationMs)
    .filter((d): d is number => d != null)
    .sort((a, b) => a - b)
  if (durs.length < MEDIAN_MIN_SAMPLES) return null
  const mid = Math.floor(durs.length / 2)
  const median = durs.length % 2 ? durs[mid]! : Math.round((durs[mid - 1]! + durs[mid]!) / 2)
  return { median, samples: durs.length }
}

/** one run's smart tags: new fails (action signal) → flaky (instability)
 *  → slow (duration deviation), ordered by what asks for a look first. */
export function stabilityTags(
  l: {
    lifecycle?: string
    startedAt?: number
    endedAt?: number
    counters?: { newFails?: number; flaky?: number }
  },
  win?: DurationWindow,
): StabilityTag[] {
  const tags: StabilityTag[] = []
  const c = l.counters
  const nf = c?.newFails ?? 0
  if (nf > 0) {
    tags.push({
      kind: 'new-fails',
      // B1A-09 (FABLE-DECIDED, folded into B1A-04): the honest word is
      // UNTRIAGED — these failures have no open-defect link at finish.
      // "new" stays reserved for the transition (new failed vs the
      // previous run), which a reader otherwise assumes this means.
      label: `untriaged ${nf}`,
      title: `${nf} failure${nf === 1 ? '' : 's'} with no open-defect link at finish (the triage signal)`,
    })
  }
  const fl = c?.flaky ?? 0
  if (fl > 0) {
    tags.push({
      kind: 'flaky',
      label: `flaky ${fl}`,
      title: `${fl} case${fl === 1 ? '' : 's'} whose retries disagreed within this run`,
    })
  }
  if (win && win.median > 0) {
    const d = currentDurationMs(l)
    if (d != null && d >= win.median * SLOW_FACTOR && d - win.median >= SLOW_MIN_GAP_MS) {
      const x = (d / win.median).toFixed(1)
      const live = l.lifecycle === 'live'
      tags.push({
        kind: 'slow',
        label: `×${x}`,
        title: `${live ? 'still running at' : 'ran'} ${x}× the median duration of the ${win.samples} finished runs in view (median ${Math.round(win.median / 1000)}s)`,
      })
    }
  }
  return tags
}
