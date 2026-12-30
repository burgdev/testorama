/**
 * The last-10 history strip view-model (openspec add-analytics-
 * foundations §4 item 7: "the most-copied per-test surface across the
 * rivals"): collapse a testcase's history attempts to one cell per RUN
 * (retries collapse to the latest attempt, the start-time rule) and
 * label each cell by the composed run-identity law (add-run-identity-
 * labels: "#25 · Nov 8", "RUN-STV7QT7 · 14:02"). PURE by law: no
 * fetches, no stores; the specs import these directly.
 *
 * Honest degradation when data is thin (the chart-label model from
 * add-run-identity-labels): the identity falls back to the date when
 * there is nothing to show, a one-day window drops the redundant day
 * and keeps the time, and the count line says what exists ("3 runs so
 * far"), never a fake full strip.
 */
import type { HistoryItem } from '@/api/types'
import { shortId } from '@/lib/entityId'
import { runNameTail } from '@/lib/format'

export interface LastRunCell {
  /** the run's LATEST attempt (start-time rule: max startMs, ties by
   *  ingest seq — the same truth the report's flat view uses) */
  entry: HistoryItem
  /** the cell's run is the run being viewed (the "you are here" mark) */
  isCurrent: boolean
  /** attempts this run made before the latest (the retry count) */
  retries: number
}

/** the sort/label time: createdAt first, startMs as the fallback; null
 *  when neither is finite (a partial row renders without a date rather
 *  than crashing — the wire always carries createdAt, stubs may not) */
export function entryTime(e: HistoryItem): number | null {
  if (Number.isFinite(e.createdAt)) return e.createdAt
  if (Number.isFinite(e.startMs)) return e.startMs
  return null
}

/** THE START-TIME RULE, the one rule that decides a run's latest attempt
 *  (add-analytics-foundations §4 item 7; fix-late-answers-and-order item
 *  1: exported beside `runAttempts` so every reader of a run's latest
 *  attempt stands on it). The attempt that started last is the latest; two
 *  that started at one instant tie by the greater ingest seq. The wire's
 *  order is never read: a feed may answer a run's attempts in any order. */
export function newerAttempt(a: HistoryItem, b: HistoryItem): boolean {
  return a.startMs > b.startMs || (a.startMs === b.startMs && a.seq > b.seq)
}

/** the rule as a sort comparator: newest first, so a sorted list carries
 *  its latest attempt at [0] */
export function newestFirst(a: HistoryItem, b: HistoryItem): number {
  return b.startMs - a.startMs || b.seq - a.seq
}

/** a list's latest attempt by the start-time rule, whatever order the rows
 *  arrive in; undefined on an empty list. Two rows that tie on both keys
 *  keep the wire's first (the rule decides nothing between them). */
export function latestAttempt(list: readonly HistoryItem[]): HistoryItem | undefined {
  let last: HistoryItem | undefined
  for (const a of list) {
    if (last === undefined || newerAttempt(a, last)) last = a
  }
  return last
}

/** one run's attempts, split by the strip's own rule */
export interface RunAttempts {
  /** the run's LATEST attempt (start-time rule: max startMs, ties by
   *  ingest seq — the same truth the report's flat view uses) */
  latest: HistoryItem
  /** the attempts before it, newest first */
  earlier: HistoryItem[]
}

/** group history attempts by run, ordered oldest → newest by the latest
 *  attempt. The ONE grouping of the strip and of the test case page's
 *  list, so the two cannot disagree about a run (simplify-testcase-page
 *  R3). Rows without a run identity (no testrun id) cannot link
 *  anywhere and are skipped. */
export function runAttempts(history: HistoryItem[]): RunAttempts[] {
  const byRun = new Map<string, HistoryItem[]>()
  for (const h of history) {
    const rid = h.testrun?.id ?? ''
    if (!rid) continue
    const list = byRun.get(rid)
    if (list) list.push(h)
    else byRun.set(rid, [h])
  }
  const runs: RunAttempts[] = []
  for (const attempts of byRun.values()) {
    const last = latestAttempt(attempts)
    if (!last) continue
    runs.push({
      latest: last,
      earlier: attempts.filter((a) => a !== last).sort(newestFirst),
    })
  }
  return runs.sort((a, b) => (entryTime(a.latest) ?? 0) - (entryTime(b.latest) ?? 0))
}

/** collapse history attempts to one cell per run, ordered oldest →
 *  newest, keeping the last `max` runs (default 10). */
export function lastRunCells(history: HistoryItem[], opts: { currentRunId?: string; max?: number } = {}): LastRunCell[] {
  const max = opts.max ?? 10
  const cells: LastRunCell[] = runAttempts(history).map(({ latest, earlier }) => ({
    entry: latest,
    isCurrent: Boolean(opts.currentRunId) && opts.currentRunId === latest.testrun?.id,
    retries: earlier.length,
  }))
  return cells.slice(Math.max(0, cells.length - max))
}

const fmtDay = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' })
const fmtTime = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit', hour12: false })

/** the cell identity: the run's "#N" tail when the title carries one,
 *  else the short run id (the "short name" law). */
export function runIdentityOf(entry: HistoryItem): string {
  const t = entry.testrun
  return runNameTail(t?.title) ?? shortId('run', t?.id) ?? ''
}

/** the under-cell labels, one per cell: the DAY on the first cell of
 *  each day ("Dec 17"), the TIME on the cells that follow it on that day
 *  ("21:37"). No identity tail (B1A-03: eight cells reading "#1 · Nov 9"
 *  carried no signal; the run's ref/title rides the cell's tooltip,
 *  which lastRunTitle already carries first), and no day and time in one
 *  label: that needed 85px of the 76px cell and was cut every time
 *  (simplify-testcase-page R4); the full date and time stand in the
 *  title and the accessible name. No time at all yields 'unknown run',
 *  and no two labels under one day read identical (two runs inside one
 *  minute disambiguate by the run-identity tail; a time that recurs on
 *  another day stays the time). */
export function lastRunLabels(cells: LastRunCell[]): string[] {
  const times = cells.map((c) => entryTime(c.entry))
  const days = times.map((t) => (t === null ? '' : new Date(t).toDateString()))
  const used = new Set<string>()
  const out: string[] = []
  for (let i = 0; i < cells.length; i++) {
    const cell = cells[i]
    if (!cell) continue
    const t = times[i] ?? null
    if (t === null) {
      out.push('unknown run')
      continue
    }
    const day = days[i] ?? ''
    // the FIRST cell of each day carries the date (review fix): a
    // day-change cell whose NEXT neighbour shares its day still needs
    // the date — the old sharesPrev||sharesNext gave four time-only
    // labels for two-runs-Nov-8 + two-runs-Nov-9 with no date anywhere
    const sharesPrev = i > 0 && day === (days[i - 1] ?? '')
    const fmt = sharesPrev ? fmtTime : fmtDay
    let label = fmt.format(new Date(t))
    // a time is read under its day's cell: it repeats only within one day
    const key = `${day} ${label}`
    if (used.has(key)) label = `${runIdentityOf(cell.entry)} · ${label}`
    used.add(key)
    out.push(label)
  }
  return out
}

// ── the B1A-03 fit law: the strip fits its pane, the current run
// always visible ─────────────────────────────────────────────────

/** the cell + gap geometry the strip renders (LastRunsStrip's .cell
 *  width and .cells gap — kept here so fittedCount and the CSS move
 *  together) */
export const LRS_CELL_MIN = 76
export const LRS_GAP = 8

/** how many cells FIT a pane of `px` pixels: n cells need n·cellMin +
 *  (n-1)·gap ≤ px, so n ≤ (px+gap)/(cellMin+gap); clamped to at least
 *  1 (a pane always shows one cell — the current run) and at most
 *  `max` (the strip's own limit). */
export function fittedCount(px: number, max = 10, cellMin = LRS_CELL_MIN, gap = LRS_GAP): number {
  if (!Number.isFinite(px) || px <= 0) return max
  const n = Math.floor((px + gap) / (cellMin + gap))
  return Math.min(max, Math.max(1, n))
}

/** the visible window of `n` cells from the collapsed set: the NEWEST
 *  n (the oldest drops first — the current run, usually the newest,
 *  always survives); when the viewed run is OLDER than the newest n
 *  (an old run opened from history), the window ENDS AT the current
 *  run so the you-are-here cell never falls off the pane (B1A-03's
 *  clipped-cell finding). */
export function lastRunWindow(cells: LastRunCell[], n: number): LastRunCell[] {
  if (cells.length <= n) return cells
  const curIdx = cells.findIndex((c) => c.isCurrent)
  if (curIdx < 0 || curIdx >= cells.length - n) return cells.slice(cells.length - n)
  // the current run sits before the newest-n window: end at it
  return cells.slice(Math.max(0, curIdx - n + 1), curIdx + 1)
}

/** the strip's direction, said by its count line; alone under a heading
 *  that already carries the count (the test case page) */
export const RUN_ORDER = 'oldest to newest'

/** the honest count line (B1AR2-01: the count names the TRUE history
 *  depth, never the fitted window): "9 of 12 runs · oldest to newest"
 *  when the pane clips a deeper history ("so far" would claim 9 is all
 *  there is — the round-2 capture read "9 runs so far" two lines above
 *  "History 12"), "N runs so far" ONLY when the whole history is
 *  thinner than the limit (a young case, never a clipped pane), and
 *  the bare "N runs" when the strip shows everything the limit allows. */
export function lastRunCountLine(shown: LastRunCell[], total: number, limit: number): string {
  const tail = ` · ${RUN_ORDER}`
  if (shown.length < total) return `${shown.length} of ${total} runs${tail}`
  if (total < limit) return `${total} run${total === 1 ? '' : 's'} so far${tail}`
  return `${total} runs${tail}`
}

/** the hover/accessible title for one cell: the run's ref, the status,
 *  the absolute time, the duration, the retry count, and the "this run"
 *  mark when the cell belongs to the viewed run. */
export function lastRunTitle(cell: LastRunCell, absTime: (ms: number) => string, humanDuration: (ms: number) => string): string {
  const e = cell.entry
  const t = e.testrun
  const ref = t?.externalRef || t?.title || shortId('run', t?.id) || t?.id || ''
  const time = entryTime(e)
  const parts = [ref, e.status, time === null ? 'time unknown' : absTime(time), Number.isFinite(e.duration) ? humanDuration(e.duration) : '']
  if (cell.retries > 0) parts.push(`${cell.retries} retr${cell.retries === 1 ? 'y' : 'ies'} before`)
  if (cell.isCurrent) parts.push('this run')
  return parts.filter(Boolean).join(' · ')
}
