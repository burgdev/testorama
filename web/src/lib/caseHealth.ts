/**
 * Case-view helpers (add-ui-complete review D3/D6).
 *
 * healthRank: the Cases view's default sort — unhealthy first (failing,
 * then flaky, then indeterminate, then clean), newest activity breaking
 * ties. Lower rank sorts earlier.
 *
 * runStripPoints: the Case detail's run strip — dots in RUN ORDER, one per
 * retained attempt, positioned by time fraction CLAMPED TO THE DATA
 * (first run at 0, last run at 1 — never padded into the future).
 */

export interface HealthLike {
  currentStatus?: string
  flaky: boolean
  flakyPct?: number
  lastSeen?: number
}

/** 0 = failing · 1 = flaky · 2 = indeterminate · 3 = clean. */
export function healthRank(c: HealthLike): number {
  if (c.currentStatus === 'failed' || c.currentStatus === 'broken') return 0
  if (c.flaky || (c.flakyPct ?? 0) > 0) return 1
  if (c.currentStatus === 'passed') return 3
  return 2 // skipped, unknown, or no status yet
}

export interface RunLike {
  status: string
  createdAt: number
}

export interface StripPoint<T extends RunLike> {
  run: T
  /** 0..1 within [first, last] run time; 0.5 when only one run exists. */
  frac: number
}

/** Chronological run-order points with time fractions clamped to the data. */
export function runStripPoints<T extends RunLike>(runs: T[]): StripPoint<T>[] {
  const chrono = [...runs].sort((a, b) => a.createdAt - b.createdAt)
  if (chrono.length === 0) return []
  const last = chrono.at(-1)
  if (!last) return []
  const t0 = chrono[0].createdAt
  const tN = last.createdAt
  const span = tN - t0
  return chrono.map((run) => {
    let frac = 0
    if (span > 0) frac = (run.createdAt - t0) / span
    else if (chrono.length === 1) frac = 0.5
    return { run, frac }
  })
}

/** Flaky share 0..1 for the Cases micro-bar — always a value (0 when the
 * case never disagreed). */
export function flakyShare(c: { flaky: boolean; flakyPct?: number }): number {
  if (c.flakyPct !== undefined) return Math.min(1, Math.max(0, c.flakyPct))
  return c.flaky ? 1 : 0
}
