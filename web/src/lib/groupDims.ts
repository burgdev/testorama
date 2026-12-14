/**
 * groupDims (overhaul-grouping): the GROUPABLE-dimension model — the
 * grouping picker's vocabulary, derived from the SAME registries the
 * filter picker reads (lib/filterContexts, the settings-defined-fields
 * law). Grouping is not filtering: a dimension must be CATEGORICAL
 * (one bucket per value), so the built-in set is a deliberate subset
 * of the filter fields — counters, dates and booleans never bucket.
 *
 * The laws baked in:
 *  - SETTINGS-DEFINED ONLY for env/build/executor/label: the property
 *    registry and the label-kind registry answer; nothing is invented.
 *  - The server's group_by grammar resolves: built-in column fields,
 *    or any property key (bare env key, build.*, executor.*,
 *    label.<kind> — run properties all).
 *  - ONE definition of the reconciled group rate: passed/total of the
 *    SUMMED counters (the wire's successRatio is a per-run AVERAGE —
 *    the 2nd image's 92% vs its own counts defect; the group header
 *    must reconcile with the rows it shows, spec ui-shell).
 */
import { passRatePct } from '@/lib/format'
import type { Counts, TestRunGroup } from '@/api/types'
import {
  pickerGroups,
  type FieldRegistries,
  type FilterContext,
  type PickerField,
  type PickerGroup,
} from '@/lib/filterContexts'

/**
 * built-in run dimensions (categorical, server-resolved as columns).
 * `branch` is deliberately NOT here: it is a property, not a column —
 * it appears when the project's registry carries it (the honest form;
 * the old hardcoded option offered a silent-empty trap on projects
 * with no branch property).
 */
const BUILTIN_RUN_DIMS: Record<string, { name: string; note: string }> = {
  verdict: { name: 'Verdict', note: 'failed | unstable | passed | no-results' },
  lifecycle: { name: 'Lifecycle', note: 'live | finished | closed' },
  external_ref: { name: 'Run ref', note: 'one group per external ref (CI lane)' },
}

/** which filter-picker groups keep their registry fields verbatim
 *  (the LABEL group is built here directly: the filter context law
 *  hides it on testruns because no "any result with label" predicate
 *  exists — but GROUPING runs by a label.<kind> run property is a
 *  different server path and exactly the owner's "easy access to env
 *  and labels" ask, the old select's offer preserved). EXPORTED for the
 *  picker's row law (improve-dashboards-2 R6.2): a row prints its key
 *  in mono ONLY for a registry field — a property path a viewer may
 *  type (`env.os`) — a built-in reads its name alone. */
export const REGISTRY_GROUPS = new Set(['build', 'executor', 'env', 'label'])

/**
 * the groupable dimension groups for a context: the categorical
 * built-ins under Run, the registry fields under their own groups.
 * Returns a FRESH list (the picker owns ordering: Run first — the
 * everyday dimensions lead).
 */
export function groupDims(context: FilterContext, registries: FieldRegistries): PickerGroup[] {
  const fromPicker = pickerGroups(context, registries)
  const runFields: PickerField[] = Object.entries(BUILTIN_RUN_DIMS).map(([key, d]) => ({
    key,
    name: d.name,
    kind: 'enum' as const,
  }))
  const out: PickerGroup[] = [{ key: 'run', label: 'Run', fields: runFields }]
  for (const g of fromPicker) {
    if (!REGISTRY_GROUPS.has(g.key)) continue
    out.push(g)
  }
  // the Label group, built from the registry even where the FILTER
  // picker hides it (the grouping vocabulary is deliberately wider);
  // hidden kinds never build a dimension (fix-dashboards-grouping:
  // picker visibility only — the data stays groupable by typed URL)
  if (!out.some((g) => g.key === 'label') && registries.labelKinds.some((k) => !k.hidden)) {
    out.push({
      key: 'label',
      label: 'Label',
      fields: registries.labelKinds.filter((k) => !k.hidden).map((k) => ({
        key: `label.${k.kind}`,
        name: k.displayName || k.kind,
        kind: k.type === 'enum' ? ('enum' as const) : ('text' as const),
        ...(k.status === 'draft' ? { draft: true } : {}),
        prefix: 'label.',
      })),
    })
  }
  return out
}

// ── levels (improve-dashboards design 1): the ?group_by=a,b,c grammar ──

/** the server's own law (runGroupsCore refuses a fourth key) */
export const MAX_GROUP_LEVELS = 3

/** the grammar → the ordered levels (each trimmed; empty segments drop;
 *  a REPEATED level keeps its first occurrence alone — a typed
 *  `?group_by=verdict,verdict` is legal and must not render two chips
 *  under one key, the code review's F11) */
export function parseLevels(groupBy: string | undefined | null): string[] {
  const out: string[] = []
  for (const level of (groupBy ?? '').split(',').map((l) => l.trim()).filter(Boolean)) {
    if (!out.includes(level)) out.push(level)
  }
  return out
}

/** the levels → the grammar (one comma between levels; '' = none) */
export function serializeLevels(levels: readonly string[]): string {
  return levels.join(',')
}

/** the grammar normalized (a round trip changes a well-formed value nothing) */
export function normalizeGroupBy(groupBy: string): string {
  return serializeLevels(parseLevels(groupBy))
}

/** a dimension joins as the NEXT level. A dimension appears ONCE: one
 *  already in the list MOVES to the new position (picking it again is
 *  the pointer's reorder). A fourth level is refused — the list comes
 *  back unchanged (at most three, the server's law). */
export function appendLevel(levels: readonly string[], dim: string): string[] {
  const key = dim.trim()
  if (!key) return [...levels]
  const next = levels.filter((l) => l !== key)
  if (next.length >= MAX_GROUP_LEVELS) return [...levels]
  next.push(key)
  return next
}

/** the keyboard reorder (Alt+Left/Right on a focused chip): a level
 *  moves; an out-of-range move changes nothing */
export function moveLevel(levels: readonly string[], from: number, to: number): string[] {
  if (from === to || from < 0 || from >= levels.length || to < 0 || to >= levels.length) return [...levels]
  const next = [...levels]
  const [moved] = next.splice(from, 1)
  next.splice(to, 0, moved!)
  return next
}

/** one level leaves (the chip's x) */
export function removeLevel(levels: readonly string[], index: number): string[] {
  return levels.filter((_, i) => i !== index)
}

/** the levels' display names joined " › " (a level the registry no
 *  longer lists still reads its key) */
export function levelsLabel(groups: PickerGroup[], groupBy: string | undefined | null): string {
  return parseLevels(groupBy).map((k) => dimLabel(groups, k)).join(' › ')
}

/** THE STATUS-VALUED LEVEL (improve-dashboards-2 R6.4): a `verdict`
 *  level's VALUE is a palette word (failed, unstable, passed,
 *  no-results) — a surface that renders a level's value in DOM (the
 *  dashboards' table key cell, the Test runs list's group head) prints
 *  it through the status anatomy (TorStatusLabel: the dot and the
 *  lowercase word), never a bold mono value. Every other level's value
 *  is plain text: null. An empty value is no status. The KEY stays raw
 *  everywhere it is data (the URL grammar, data-group, aria-controls). */
export function groupValueStatus(levelKey: string | undefined, value: string | undefined): string | null {
  return levelKey === 'verdict' && value ? value : null
}

/** display model for one picked dimension (the trigger's label) */
export function dimLabel(groups: PickerGroup[], key: string): string {
  if (!key) return ''
  for (const g of groups) {
    const f = g.fields.find((x) => x.key === key)
    if (f) return f.name || f.key
  }
  return key // a dimension the registry no longer lists still renders its key
}

/** contextual note for the picked dimension (the popover's hint) */
export function dimNote(key: string): string {
  if (!key) return 'One flat list, no groups'
  if (BUILTIN_RUN_DIMS[key]) return BUILTIN_RUN_DIMS[key].note
  return 'one group per value of this field'
}

/**
 * THE RECONCILED GROUP RATE: passed/total over the group's SUMMED
 * counters — the number that reconciles with the rows shown under the
 * header. The wire's successRatio is AVG(per-run ratio) and can
 * disagree with its own counts (the measured defect); every group
 * summary surface renders THIS instead.
 */
export function groupRatePct(counters: Counts): number | null {
  return passRatePct(counters)
}

/** sum the counters of a group's loaded rows (the reconciliation
 *  source when the header must describe only the SELECTED runs) */
export function sumCounters(rows: { counters: Counts }[]): Counts {
  const out: Counts = { passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0 }
  for (const r of rows) {
    out.passed += r.counters.passed
    out.failed += r.counters.failed
    out.broken += r.counters.broken
    out.skipped += r.counters.skipped
    out.unknown += r.counters.unknown
    out.total += r.counters.total
    out.flaky += r.counters.flaky
  }
  return out
}

/** a group's aggregate model for rendering: which counters describe it
 *  (the LATEST run's under latest-per-group, the SUMS otherwise) + the
 *  honest label for what the numbers describe */
export interface GroupSummary {
  counters: Counts
  rate: number | null
  /** '' = the aggregate of all the group's runs */
  scope: '' | 'latest'
  /** the newest run's start (ms) when known — the recency surface */
  lastStart?: number
}

/** one row's minimal shape the summary reads (TestRunItem satisfies it) */
export interface SummaryRow {
  counters: Counts
  startedAt?: number
}

export function groupSummary(g: TestRunGroup, rows: SummaryRow[] | null, latest: boolean): GroupSummary {
  if (latest && rows && rows.length) {
    const newest = rows.reduce((a, b) => ((b.startedAt ?? 0) >= (a.startedAt ?? 0) ? b : a))
    return {
      counters: newest.counters,
      rate: groupRatePct(newest.counters),
      scope: 'latest',
      lastStart: newest.startedAt,
    }
  }
  return { counters: g.counters, rate: groupRatePct(g.counters), scope: '' }
}
