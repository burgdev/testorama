/**
 * Stage/step timing helpers (fix-report-steps).
 *
 * THE DATA ANSWER (verified against real allure-pytest output — the
 * demo suite's .allure-results, examples/demo/tests/python, plus the
 * adapter source allure_pytest/listener.py):
 *   - EVERY step node the synthesis emits can carry `start`/`stop`/
 *     `duration` (synthesize.go stepTimes carries the raw allure2
 *     timing onto the node; allure-pytest writes bare top-level
 *     start/stop on steps and fixture stages).
 *   - pytest fixture stages carry their REAL one-time window: a
 *     session/class fixture's before-stage is written ONCE (when it
 *     actually ran) and re-listed VERBATIM for every child test.
 *   - function-scoped fixtures re-run per test — but their windows sit
 *     only ADJACENT to the result window (setup ends ms before the
 *     result's start; teardown starts ms after its stop), so a NAIVE
 *     "window outside the result" comparison OVER-MARKS them. The
 *     honest discriminator is CROSS-RESULT: the same window re-listed
 *     by ≥2 results of the run = shared. That detection lives in the
 *     SYNTHESIS (synthesize.go isSharedStageWindow — it sees the whole
 *     run) and rides the doc as `shared: true` on the stage node; the
 *     client only renders the flag (StepRows fades it).
 *
 * THE CLIENT RULES (this file):
 *   stage span     the WINDOW across a subtree (max stop - min start),
 *                 never a recursive duration SUM (nested children sit
 *                 inside the parent's window; summing double-counts
 *                 them). Sequential stages' spans add up to the run.
 *                 SHARED stage roots are excluded (see stageSpanMs'
 *                 non-shared law).
 */
import type { ViewerStep } from '@/api/types'

export interface TimeWindow {
  start: number
  stop: number
}

/** a node's own window when BOTH timestamps exist (else null — honest) */
export function ownWindow(step: ViewerStep): TimeWindow | null {
  const { start, stop } = step
  if (typeof start === 'number' && typeof stop === 'number') return { start, stop }
  return null
}

/** the window spanned by a whole subtree (the node itself included):
 * min start → max stop over every node that carries both timestamps.
 * Null when NOTHING in the subtree is timed. */
export function subtreeWindow(steps: ViewerStep[]): TimeWindow | null {
  let start = Infinity
  let stop = -Infinity
  const walk = (list: ViewerStep[]) => {
    for (const s of list) {
      const w = ownWindow(s)
      if (w) {
        if (w.start < start) start = w.start
        if (w.stop > stop) stop = w.stop
      }
      walk(s.steps ?? [])
    }
  }
  walk(steps)
  return Number.isFinite(start) && Number.isFinite(stop) ? { start, stop } : null
}

/** the span a stage covers in wall-clock ms (0 when untimed) — the
 * stage headers' + the header duration row's value.
 *
 * THE NON-SHARED LAW (fix round, a ruling): shared stages are
 * EXCLUDED — always, regardless of the eye toggle. A shared stage's
 * one-time window (a session fixture that ran around some OTHER
 * result) is not this result's stage cost; counting it inflated the
 * spans absurdly (the deep-hierarchy specimen's teardown read ~168ms
 * when its real teardown was ~1ms — the fleet_session window polluted
 * it). The toggle is a VISIBILITY choice over the rows, never a
 * redefinition of the stage's own cost — so the span never flips with
 * it. Shared marks only ever ride top-level stage roots (the
 * synthesis marks stage nodes, not body steps), so the filter sits at
 * the ROOTS of the walk. */
export function stageSpanMs(steps: ViewerStep[]): number {
  const w = subtreeWindow(steps.filter((s) => s.shared !== true))
  return w ? Math.max(0, w.stop - w.start) : 0
}

/** document-order scan for a failed/broken step in a stage subtree
 * (attachments never count) */
export function stageHasFailure(steps: ViewerStep[]): boolean {
  return steps.some(
    (s) =>
      (s.type !== 'attachment' && (s.status === 'failed' || s.status === 'broken')) ||
      stageHasFailure(s.steps ?? []),
  )
}
