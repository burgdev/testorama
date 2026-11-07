/**
 * comparePage (openspec add-report-v3, C4): the pure layer of the
 * compare PAGE — wire types for C3's pairing envelope, the transition
 * metadata (display order, labels, which coarse tab owns which class),
 * and the small pure derivations the page and its panes share
 * (pair keys, signed + visible duration deltas, the name join). No
 * fetching, no routing — those live in the view; this module stays
 * trivially testable.
 */
import type { ResultItem } from '@/api/types'

// --- the C3 wire (internal/query compare.go — camelCase JSON) ------------------

export interface CompareSideW {
  rid: string
  status: string
  /** ms */
  duration: number
}

/** pairing transition classes (specs/compare); failing = failed|broken */
export type TransitionClass =
  | 'newly-failing'
  | 'fixed'
  | 'still-failing'
  | 'content-changed'
  | 'unchanged'
  | 'added'
  | 'removed'

export interface ComparePairW {
  caseId: string
  stableKey: string
  base?: CompareSideW
  current?: CompareSideW
  transition: TransitionClass
  changed: boolean
}

/** delta counts over the WHOLE pairing (never just the page) */
export interface CompareDeltaW {
  newlyFailing: number
  fixed: number
  stillFailing: number
  contentChanged: number
  unchanged: number
  added: number
  removed: number
}

/**
 * The compare envelope (routes_compare.go): data + page.total (PAIRS
 * under the current view) + links.next (pins a default-resolved base
 * as ?base=) + delta + the base block. base.policy appears ONLY when
 * the base was default-resolved; its absence means the base was
 * explicit — the same rule RunSwitcher's hint mark reads.
 */
export interface CompareEnvelope {
  data: ComparePairW[]
  page?: { limit: number; total: number }
  links?: { next?: string }
  delta: CompareDeltaW
  base: { id: string; resolved?: string; policy?: string }
  current: { id: string }
}

// --- transition metadata --------------------------------------------------------

/** the UI grouping law (design.md): signal first, unchanged last — the
 * same total order the API ranks pages by (transRank), so groups and
 * cursor pages always agree. */
export const TRANSITION_ORDER: TransitionClass[] = [
  'newly-failing',
  'fixed',
  'still-failing',
  'content-changed',
  'added',
  'removed',
  'unchanged',
]

export interface TransitionMeta {
  key: TransitionClass
  label: string
  deltaKey: keyof CompareDeltaW
  /** the coarse list tab that owns the class */
  tab: CompareTab
}

export const TRANSITIONS: Record<TransitionClass, TransitionMeta> = {
  'newly-failing': { key: 'newly-failing', label: 'Newly failing', deltaKey: 'newlyFailing', tab: 'changed' },
  fixed: { key: 'fixed', label: 'Fixed', deltaKey: 'fixed', tab: 'changed' },
  'still-failing': { key: 'still-failing', label: 'Still failing', deltaKey: 'stillFailing', tab: 'changed' },
  'content-changed': { key: 'content-changed', label: 'Content changed', deltaKey: 'contentChanged', tab: 'changed' },
  added: { key: 'added', label: 'Added', deltaKey: 'added', tab: 'added' },
  removed: { key: 'removed', label: 'Removed', deltaKey: 'removed', tab: 'removed' },
  unchanged: { key: 'unchanged', label: 'Unchanged', deltaKey: 'unchanged', tab: 'all' },
}

export type CompareTab = 'changed' | 'all' | 'added' | 'removed'

export const COMPARE_TABS: { key: CompareTab; label: string }[] = [
  { key: 'changed', label: 'Changed' },
  { key: 'all', label: 'All' },
  { key: 'added', label: 'Added' },
  { key: 'removed', label: 'Removed' },
]

/** the classes a tab shows (Changed = the four real transitions;
 * Added/Removed = the one-sided pairs; All = everything) */
export function tabClasses(tab: CompareTab): TransitionClass[] {
  switch (tab) {
    case 'changed':
      return ['newly-failing', 'fixed', 'still-failing', 'content-changed']
    case 'added':
      return ['added']
    case 'removed':
      return ['removed']
    case 'all':
      return TRANSITION_ORDER
  }
}

/** a tab's honest count: the delta is the WHOLE pairing's truth, so tab
 * badges never depend on how far the cursor walk has come */
export function tabCount(tab: CompareTab, delta: CompareDeltaW, total: number): number {
  if (tab === 'all') return total
  return tabClasses(tab).reduce((n, c) => n + (delta[TRANSITIONS[c].deltaKey] ?? 0), 0)
}

// --- pair keys + display helpers --------------------------------------------------

/** the pair's identity: caseId, stableKey fallback — the SAME key the
 * API pairs on and the #hash deep link carries */
export function pairKey(p: ComparePairW): string {
  return p.caseId || p.stableKey
}

/** the row title: the joined name when the results index has it, else
 * the stable key (never blank) */
export function pairName(p: ComparePairW, names: Map<string, ResultItem>): string {
  const hit = p.caseId ? names.get(p.caseId) : undefined
  return hit?.name || hit?.fullName || p.stableKey || p.caseId
}

/** the full-ID subtitle (item 8's anatomy): fullName when known, else
 * the case's stable key */
export function pairSubtitle(p: ComparePairW, names: Map<string, ResultItem>): string {
  const hit = p.caseId ? names.get(p.caseId) : undefined
  return hit?.fullName || p.stableKey || ''
}

/**
 * Duration delta (current minus base, ms): '' when a side is missing
 * (nothing to subtract), 0 rendered as '0ms' (the honest "did not
 * move"), otherwise signed (+ slower, - faster).
 */
export function signedDuration(ms: number): string {
  if (ms === 0) return '0ms'
  const sign = ms > 0 ? '+' : '\u2212' // true minus sign, matches tabular figures
  return sign + humanUnsigned(Math.abs(ms))
}

/**
 * The VISIBLE duration delta (the Opus review S2): 0ms and tiny moves
 * (under 50ms, or under 10% of the base) read as noise, so the pair
 * header and the list rows hide them — sameness is not a signal. The
 * raw numbers stay in tooltips.
 */
export function durationDeltaText(baseMs: number | undefined, currentMs: number | undefined): string {
  if (baseMs === undefined || currentMs === undefined) return ''
  const d = currentMs - baseMs
  if (d === 0) return ''
  if (Math.abs(d) < 50) return ''
  if (baseMs > 0 && Math.abs(d) / baseMs < 0.1) return ''
  return signedDuration(d)
}

function humanUnsigned(ms: number): string {
  if (ms < 1000) return `${Math.round(ms)}ms`
  const s = ms / 1000
  if (s < 60) return `${s < 10 ? s.toFixed(1) : Math.round(s)}s`
  const m = Math.floor(s / 60)
  if (m < 60) {
    const rs = Math.round(s % 60)
    return rs ? `${m}m ${String(rs).padStart(2, '0')}s` : `${m}m`
  }
  return `${Math.floor(m / 60)}h ${String(m % 60).padStart(2, '0')}m`
}

// --- the name join ---------------------------------------------------------------

/**
 * Index one run's FINAL attempts by caseId for the change list's
 * names. The pairing wire (C3's ComparePair) carries caseId/stableKey
 * but not the case's display name — the opportunistic join: one
 * latest-attempts fetch per side fills names for the common case
 * (runs within the list page); rows past it fall back to the stable
 * key. The durable fix is the field on the wire (reported to C3).
 */
export function buildNameIndex(rows: ResultItem[]): Map<string, ResultItem> {
  const out = new Map<string, ResultItem>()
  for (const r of rows) {
    if (!r.caseId) continue
    if (!r.isLatest) continue
    const prev = out.get(r.caseId)
    if (!prev || r.seq > prev.seq) out.set(r.caseId, r)
  }
  return out
}

// --- the name join ---------------------------------------------------------------
