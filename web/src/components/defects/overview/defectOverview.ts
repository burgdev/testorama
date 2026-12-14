/**
 * defectOverview (openspec add-defect-view-refactoring, R2/D1): the data
 * lib behind the Defects OVERVIEW pane (the owner's ruling: "showing an
 * overview, similar to a test run, when nothing is selected… latest
 * defects, plot how often, and so on") plus the registry sparkline's
 * shared shapes.
 *
 * Pure derivation only — the SHELL owns the fetches (one batched
 * GET /defects/timeline?ids=…&runs=30 feeds both the registry rows'
 * 60×14 strips and the overview's aggregate plot). Everything here is
 * jsdom-testable by design: no chart runtime, no DOM.
 */
import type { SignatureDefect } from '@/components/defects/signature'

/** GET /defects/timeline item (S0): one run that exercised a defect's
 *  cases — `occurrences` is hidden-aware, `evidence` marks a linked
 *  case's final attempt passing in that run */
export interface DefectTimelineTick {
  at: number
  branch?: string
  evidence?: boolean
  occurrences: number
  runTitle?: string
  testrunId: string
}

export type DefectTimelines = Record<string, DefectTimelineTick[]>

/** the batched endpoint's caps (S0 contract): 50 ids, 30 runs each */
export const TIMELINE_IDS_CAP = 50
export const SPARK_RUNS = 30

/** the wire states that make a defect "closed" (fixed|verified|invalid);
 *  RegistryRow's local copy retired in favor of this one home */
export const CLOSED_DEFECT_STATES: readonly string[] = ['fixed', 'verified', 'invalid']

export const isClosedDefect = (d: SignatureDefect): boolean => CLOSED_DEFECT_STATES.includes(d.state)

/** "latest" for the OPEN set = most recently SEEN (last occurrence,
 *  falling back to the last touch) — the triager's "what is firing
 *  now". The CLOSED set reads by last touch instead: "recently closed"
 *  is about the closing, and a stale lastOccurrenceAt would sort a
 *  just-closed old defect to the bottom */
export function latestDefects(
  rows: SignatureDefect[],
  n = 8,
  lifecycle: 'open' | 'closed' = 'open',
): SignatureDefect[] {
  const key = (d: SignatureDefect): number =>
    lifecycle === 'open' ? (d.lastOccurrenceAt ?? d.updatedAt) : d.updatedAt
  return [...rows]
    .sort((a, b) => {
      const ka = key(a)
      const kb = key(b)
      if (ka === kb) return a.id < b.id ? -1 : 1
      return kb - ka
    })
    .slice(0, n)
}

/** the oldest still-open defect by createdAt (the debt headline); rows
 *  are already lifecycle-filtered, this stays honest under either */
export function oldestOpenDefect(rows: SignatureDefect[]): SignatureDefect | null {
  let oldest: SignatureDefect | null = null
  for (const d of rows) {
    if (isClosedDefect(d)) continue
    if (!oldest || d.createdAt < oldest.createdAt) oldest = d
  }
  return oldest
}

/** one aggregate point: a run in which the current defect set fired */
export interface RunFrequency {
  testrunId: string
  runTitle: string
  at: number
  occurrences: number
}

/** "how often defects fire": merge every listed defect's ticks into
 *  per-run occurrence totals, oldest → newest. Runs where the set only
 *  ran green (evidence ticks, occurrences 0) never appear — the plot is
 *  about firing, and a zero bar would promise a quiet-run axis it does
 *  not have. Capped to the `cap` most recent firing runs. */
export function runFrequency(
  timelines: DefectTimelines,
  ids: string[],
  cap = 60,
): RunFrequency[] {
  const byRun = new Map<string, RunFrequency>()
  for (const id of ids) {
    for (const t of timelines[id] ?? []) {
      if (!t.testrunId || !(t.occurrences > 0)) continue
      const cur = byRun.get(t.testrunId)
      if (cur) cur.occurrences += t.occurrences
      else
        byRun.set(t.testrunId, {
          testrunId: t.testrunId,
          runTitle: t.runTitle ?? '',
          at: t.at,
          occurrences: t.occurrences,
        })
    }
  }
  return [...byRun.values()]
    .sort((a, b) => b.at - a.at)
    .slice(0, cap)
    .reverse()
}

/** ONE HEAD LAW (openspec fix-grouping-control-and-defect-head, design 4 /
 *  D5; the master's ruling: "one law for both (the Overview head's wording
 *  and count; the lead-in reads from it)"): the timeline strip's meaning in
 *  words, over the WHOLE feed — "Last N runs, H with this defect". N is
 *  the feed's runs, H the runs whose `occurrences` carry this defect (the
 *  two numbers the Overview head and the Test runs badge read: a retried
 *  run counts by its occurrences, never by the dot's hue), a nopass tick
 *  (a linked case failed without matching the defect) counting in N and
 *  never in H; the singular "run" at N of 1. At H of 0 the house's honest
 *  figure reads, "0" (the badge's own): no "none" branch. Both readers call
 *  this one function — the Overview tab's strip head and the detail
 *  header's lead-in fact — so two laws never sit on one feed again (the
 *  header counted its ten dots where the Overview counted its thirty
 *  ticks). Pure derivation only. */
export function timelineHead(ticks: readonly DefectTimelineTick[]): string {
  const n = ticks.length
  const hits = ticks.filter((t) => t.occurrences > 0).length
  return `Last ${n} run${n === 1 ? '' : 's'}, ${hits} with this defect`
}

/** the row sparkline's bar heights: occurrence counts oldest → newest
 *  (the endpoint returns newest first; the strip reads left → right in
 *  time, like every other timeline in the product) */
export function sparkBars(ticks: DefectTimelineTick[] | undefined): number[] {
  if (!ticks?.length) return []
  return [...ticks].sort((a, b) => a.at - b.at).map((t) => t.occurrences)
}
