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

const fmtDay = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' })
const fmtDayTime = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
const fmtTime = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' })

/** the honest date form for a run window: time-only when every run
 *  shares a day, day+time when two runs share a day but the window
 *  spans more, the bare day otherwise (the chart-label degradation) */
function dateFormatFor(days: string[]): Intl.DateTimeFormat {
  if (new Set(days).size === 1) return fmtTime
  if (days.some((d, i) => days.indexOf(d) !== i)) return fmtDayTime
  return fmtDay
}

/** the cell identity: the run's "#N" tail when the title carries one,
 *  else the short run id (the "short name" law). */
export function runIdentityOf(entry: HistoryItem): string {
  const t = entry.testrun
  return runNameTail(t?.title) ?? shortRunId(t?.id) ?? ''
}

/** the under-cell labels, one per cell: identity + " · " + date. The
 *  date degrades honestly (the chart-label model): time-only when every
 *  run shares a day, day+time when two runs share a day but the window
 *  spans more, the bare day otherwise. An identity with nothing to show
 *  yields the date alone. */
export function lastRunLabels(cells: LastRunCell[]): string[] {
  const times = cells.map((c) => entryTime(c.entry))
  const fmt = dateFormatFor(times.map((t) => (t === null ? '' : new Date(t).toDateString())))
  return cells.map((c, i) => {
    const t = times[i]
    const when = t === null ? '' : fmt.format(new Date(t))
    const id = runIdentityOf(c.entry)
    if (id && when) return `${id} · ${when}`
    return id || when || 'unknown run'
  })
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
