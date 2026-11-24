/**
 * caseRunsView (openspec add-defect-view-refactoring, redesign B1–B2 /
 * D4): the pure layer of the defect compare rail — the B1 chip model
 * (Only matches ANDs with the status ORs, counts over the WHOLE set),
 * the text filter (case name + run title or short id), group
 * visibility, the worst-status rollup, the tri-state checkbox math,
 * the default-expansion law (groups with matches expand, up to the
 * first 5), and the pair-header transition derivation for the right
 * pane. No fetching, no routing, no DOM — trivially testable.
 */
import type { CaseRunDelta, CaseRunGroup, CaseRunRow } from '@/api/types'

import type { TransitionClass } from '@/components/report/compare/comparePage'
import { shortId } from '@/lib/entityId'
import { runNameTail } from '@/lib/format'

// --- the filter state + chip model (B1) -------------------------------------------

export type CaseRunStatusKey = 'failed' | 'broken' | 'passed' | 'skipped'

export interface CaseRunFilterState {
  /** Only matches (default-on when opened from a defect) */
  onlyMatches: boolean
  /** the active status chips — OR among themselves, AND with Only matches */
  statuses: Set<CaseRunStatusKey>
  /** the header's filter text (case name + run title or short id) */
  q: string
}

export function defaultFilterState(): CaseRunFilterState {
  return { onlyMatches: true, statuses: new Set(), q: '' }
}

export interface CaseRunChip {
  key: 'matches' | CaseRunStatusKey
  label: string
  /** over the WHOLE set, never the page */
  count: number
  /** the Counter island's status tint ('' = the neutral aggregate) */
  tone: CaseRunStatusKey | ''
}

/**
 * The B1 chip list from the envelope's delta: Only matches + Failed +
 * Broken always render (a zero count DISABLES the chip), Passed and
 * Skipped appear only when present (their zero state is absence, not a
 * disabled chip — the sketch's "run 1 pass" should be filterable the
 * moment it exists).
 */
export function caseRunChips(delta: CaseRunDelta | null): CaseRunChip[] {
  const d = delta ?? {
    matches: 0, failed: 0, broken: 0, passed: 0, skipped: 0, unknown: 0, cases: 0, runs: 0,
  }
  const chips: CaseRunChip[] = [
    { key: 'matches', label: 'Only matches', count: d.matches, tone: '' },
    { key: 'failed', label: 'Failed', count: d.failed, tone: 'failed' },
    { key: 'broken', label: 'Broken', count: d.broken, tone: 'broken' },
  ]
  if (d.passed > 0) chips.push({ key: 'passed', label: 'Passed', count: d.passed, tone: 'passed' })
  if (d.skipped > 0) chips.push({ key: 'skipped', label: 'Skipped', count: d.skipped, tone: 'skipped' })
  return chips
}

/** a chip toggles its flag; the Only-matches chip is a plain on/off */
export function toggleChip(state: CaseRunFilterState, key: CaseRunChip['key']): CaseRunFilterState {
  if (key === 'matches') return { ...state, onlyMatches: !state.onlyMatches }
  const statuses = new Set(state.statuses)
  if (statuses.has(key)) statuses.delete(key)
  else statuses.add(key)
  return { ...state, statuses }
}

// --- row + group predicates --------------------------------------------------------

/** does a row match a lowercase needle: run title, RUN- short id or its
 * lowercase form, and the #N tail (B1: case name + run title or short
 * id — the case name rides the group test) */
export function rowTextHits(row: CaseRunRow, q: string): boolean {
  const needle = q.trim().toLowerCase()
  if (!needle) return true
  const short = shortId('run', row.testrunId).toLowerCase()
  const tail = (runNameTail(row.runTitle) ?? '').toLowerCase()
  return row.runTitle.toLowerCase().includes(needle) || short.includes(needle) || tail.includes(needle)
}

/** the case name test (a hit opens the whole group) */
export function caseTextHits(caseName: string, q: string): boolean {
  if (!q) return true
  return caseName.toLowerCase().includes(q.trim().toLowerCase())
}

/** the B1 chip predicate: statuses OR among themselves, AND with Only
 * matches; no status chips active means every status passes */
export function rowPassesChips(row: CaseRunRow, state: CaseRunFilterState): boolean {
  if (state.onlyMatches && !row.match) return false
  if (state.statuses.size > 0 && !state.statuses.has(row.status as CaseRunStatusKey)) return false
  return true
}

export interface ViewGroup {
  group: CaseRunGroup
  /** the rows visible under the active filter (chips + text) */
  rows: CaseRunRow[]
}

/** the filtered rail: a group shows its passing rows; a case-name text
 * hit keeps ALL its (chip-passing) rows, a run-level hit keeps just
 * the hitting rows; a group with no rows hides — unless NO filter is
 * active at all, when a linked case that never ran recently still
 * renders as an honest empty group. */
export function viewGroups(groups: CaseRunGroup[], state: CaseRunFilterState): ViewGroup[] {
  const noFilter = !state.onlyMatches && state.statuses.size === 0 && !state.q.trim()
  const out: ViewGroup[] = []
  for (const group of groups) {
    const chipRows = group.runs.filter((r) => rowPassesChips(r, state))
    const rows = caseTextHits(group.caseName, state.q)
      ? chipRows
      : chipRows.filter((r) => rowTextHits(r, state.q))
    if (rows.length > 0 || (noFilter && group.runs.length === 0)) {
      out.push({ group, rows })
    }
  }
  return out
}

// --- status helpers ----------------------------------------------------------------

const WORST_RANK: Record<string, number> = { failed: 0, broken: 1, unknown: 2, passed: 3, skipped: 4 }

/** the group row's TreeItemIcon status: the worst of the case's runs in
 * the window (failed > broken > unknown > passed > skipped — Allure's
 * severity order; unknown sits below broken so an unparsed status can
 * never mask a real failure) */
export function worstStatus(rows: CaseRunRow[]): string {
  let worst = 'unknown'
  let rank = WORST_RANK.unknown ?? 2
  for (const r of rows) {
    const w = WORST_RANK[r.status] ?? 2
    if (w < rank) {
      worst = r.status
      rank = w
    }
  }
  return worst
}

export type TriState = 'none' | 'some' | 'all'

/** the group checkbox's state over the group's VISIBLE rows (a hidden
 * row cannot be bulk-acted on — the bar says what it sees) */
export function groupCheckState(rows: CaseRunRow[], selected: ReadonlySet<string>): TriState {
  if (rows.length === 0) return 'none'
  let hits = 0
  for (const r of rows) if (selected.has(r.rid)) hits++
  if (hits === 0) return 'none'
  return hits === rows.length ? 'all' : 'some'
}

// --- the expansion + walking laws ---------------------------------------------------

/**
 * The default expansion (B2): groups WITH matches expand by default,
 * up to the first 5; everything after stays collapsed until opened.
 * Pure over the group list so the view can diff it into its Set once
 * per (defect, base) load — user toggles after that are the user's.
 */
export function defaultExpanded(groups: CaseRunGroup[]): Set<string> {
  const out = new Set<string>()
  for (const g of groups) {
    if (g.matches > 0) {
      out.add(g.caseId)
      if (out.size >= 5) break
    }
  }
  return out
}

/** the flat walk over VISIBLE items: group headers + their visible run
 * rows in DOM order — the arrow-key walk and the pair pager's list */
export interface WalkItem {
  kind: 'group' | 'row'
  key: string
  group: ViewGroup
  row?: CaseRunRow
}

export function walkItems(vgroups: ViewGroup[]): WalkItem[] {
  const out: WalkItem[] = []
  for (const g of vgroups) {
    out.push({ kind: 'group', key: g.group.caseId, group: g })
    for (const r of g.rows) out.push({ kind: 'row', key: r.rid, group: g, row: r })
  }
  return out
}

// --- the right pane's pair adapter --------------------------------------------------

/**
 * The transition label for the PairHeader's base → selected line. The
 * wire's body class decides still-failing vs content-changed between
 * two matches; statuses carry the fixed / newly-failing story; a null
 * body falls back to status equality (a non-match row is not an
 * occurrence, but its status still tells the pass/fail story).
 */
export function defectTransition(
  baseStatus: string | undefined,
  row: CaseRunRow,
): TransitionClass {
  const failing = (s: string | undefined) => s === 'failed' || s === 'broken'
  if (baseStatus === undefined) return row.match ? 'still-failing' : 'unchanged'
  if (failing(baseStatus) && failing(row.status)) {
    return row.body && row.body !== 'same' ? 'content-changed' : 'still-failing'
  }
  if (failing(baseStatus) && !failing(row.status)) return 'fixed'
  if (!failing(baseStatus) && failing(row.status)) return 'newly-failing'
  return 'unchanged'
}

/** the body-difference tooltip sentence for the amber changed tag */
export function bodyDiffSentence(body: NonNullable<CaseRunRow['body']>): string {
  switch (body) {
    case 'message':
      return 'The message differs from the base.'
    case 'trace':
      return 'The trace differs from the base.'
    case 'other':
      return 'Other details differ from the base.'
    default:
      return 'Identical to the base.'
  }
}
