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
import { runNameTail, shortRunId } from '@/lib/runIdentity'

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

/** collapse history attempts to one cell per run, ordered oldest →
 *  newest, keeping the last `max` runs (default 10). Rows without a
 *  run identity (no testrun id) cannot link anywhere and are skipped. */
export function lastRunCells(history: HistoryItem[], opts: { currentRunId?: string; max?: number } = {}): LastRunCell[] {
  const max = opts.max ?? 10
  const byRun = new Map<string, HistoryItem[]>()
  for (const h of history) {
    const rid = h.testrun?.id ?? ''
    if (!rid) continue
    const list = byRun.get(rid)
    if (list) list.push(h)
    else byRun.set(rid, [h])
  }
  const cells: LastRunCell[] = []
  for (const attempts of byRun.values()) {
    let last = attempts[0]
    for (const a of attempts) {
      if (last === undefined || a.startMs > last.startMs || (a.startMs === last.startMs && a.seq > last.seq)) last = a
    }
    if (!last) continue
    cells.push({
      entry: last,
      isCurrent: Boolean(opts.currentRunId) && opts.currentRunId === last.testrun?.id,
      retries: attempts.length - 1,
    })
  }
  cells.sort((a, b) => (entryTime(a.entry) ?? 0) - (entryTime(b.entry) ?? 0))
  return cells.slice(Math.max(0, cells.length - max))
}

const fmtDayTime = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false })
const fmtTime = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit', hour12: false })

/** the honest date form for a run window: time-only when every run
 *  shares a day, day+time once the window spans more (B1A-03: the
 *  label is the compact date-time — "Nov 9, 21:05" — never a bare day
 *  that cannot tell two runs apart) */
function dateFormatFor(days: string[]): Intl.DateTimeFormat {
  if (new Set(days).size === 1) return fmtTime
  return fmtDayTime
}

/** the cell identity: the run's "#N" tail when the title carries one,
 *  else the short run id (the "short name" law). */
export function runIdentityOf(entry: HistoryItem): string {
  const t = entry.testrun
  return runNameTail(t?.title) ?? shortRunId(t?.id) ?? ''
}

/** the under-cell labels, one per cell: the compact DATE-TIME alone
 *  (B1A-03: the identity tail — eight cells reading "#1 · Nov 9" —
 *  carried no signal; the run's ref/title rides the cell's tooltip,
 *  which lastRunTitle already carries first). The date degrades
 *  honestly (the chart-label model): time-only when every run shares
 *  a day, day+time when two runs share a day but the window spans
 *  more, the bare day otherwise. No time at all yields 'unknown run'. */
export function lastRunLabels(cells: LastRunCell[]): string[] {
  const times = cells.map((c) => entryTime(c.entry))
  const fmt = dateFormatFor(times.map((t) => (t === null ? '' : new Date(t).toDateString())))
  return cells.map((_c, i) => {
    const t = times[i]
    return (t === null ? '' : fmt.format(new Date(t))) || 'unknown run'
  })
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

/** the honest count line: "10 runs · oldest to newest" when the strip
 *  is full, "3 runs so far · oldest to newest" when the history is
 *  thinner than the window (never a padded, fake-full strip). */
export function lastRunCountLine(cells: LastRunCell[], max: number): string {
  const n = cells.length
  const head = n >= max ? `${n} runs` : `${n} run${n === 1 ? '' : 's'} so far`
  return `${head} · oldest to newest`
}

/** the hover/accessible title for one cell: the run's ref, the status,
 *  the absolute time, the duration, the retry count, and the "this run"
 *  mark when the cell belongs to the viewed run. */
export function lastRunTitle(cell: LastRunCell, absTime: (ms: number) => string, humanDuration: (ms: number) => string): string {
  const e = cell.entry
  const t = e.testrun
  const ref = t?.externalRef || t?.title || shortRunId(t?.id) || t?.id || ''
  const time = entryTime(e)
  const parts = [ref, e.status, time === null ? 'time unknown' : absTime(time), Number.isFinite(e.duration) ? humanDuration(e.duration) : '']
  if (cell.retries > 0) parts.push(`${cell.retries} retr${cell.retries === 1 ? 'y' : 'ies'} before`)
  if (cell.isCurrent) parts.push('this run')
  return parts.filter(Boolean).join(' · ')
}
