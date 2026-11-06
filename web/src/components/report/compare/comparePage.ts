/**
 * comparePage (openspec add-report-v3, C4): the pure layer of the
 * compare PAGE — wire types for C3's pairing envelope, the transition
 * metadata (display order, labels, which coarse tab owns which class),
 * and the small pure derivations the page and its panes share
 * (pair keys, signed duration deltas, the name join, the
 * section-identical checks behind "identical sections collapse to one
 * line"). No fetching, no routing — those live in the view; this
 * module stays trivially testable.
 */
import type { ResultDetail, ResultItem, ViewerStep } from '@/api/types'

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

/** a one-word, glanceable pair title for the diff pane header */
export function docTitle(doc: ResultDetail | null, fallback = ''): string {
  return doc?.name || doc?.fullName || fallback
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

// --- "identical sections collapse to one line" -----------------------------------

/**
 * Section signatures: fold one doc's section payload into a comparable
 * string. Identical signatures both sides = the collapsed one-line
 * state. The signature keeps exactly what the diff reads (names,
 * statuses, parameter values, nesting); volatile per-attempt fields
 * (ids, timestamps, durations) never join it, so a re-run of the same
 * content stays "identical" the way the API's body digest rules it.
 */

function labelSignature(doc: ResultDetail): string {
  const labels = (doc.labels ?? []).map((l) => `${l.name}=${l.value}`).sort((a, b) => a.localeCompare(b))
  const params = (doc.parameters ?? []).map((p) => `${p.name}=${JSON.stringify(p.value) ?? ''}`).sort((a, b) => a.localeCompare(b))
  return JSON.stringify([labels, params])
}

function stepSignature(steps: ViewerStep[] | undefined, depth: number, out: string[]): void {
  for (const s of steps ?? []) {
    if (s.type === 'attachment') continue
    out.push(`${depth}:${s.name}:${s.status ?? ''}:${JSON.stringify(s.parameters ?? [])}`)
    stepSignature(s.steps, depth + 1, out)
  }
}

function stageSignature(doc: ResultDetail, stage: 'setup' | 'steps' | 'teardown'): string {
  const out: string[] = []
  stepSignature(doc[stage], 0, out)
  return JSON.stringify(out)
}

export interface SectionIdentical {
  properties: boolean
  steps: boolean
  error: boolean
  attachments: boolean
}

/** which sections exist on either side (the non-empty-only law) */
export interface SectionPresence {
  properties: boolean
  steps: boolean
  error: boolean
  attachments: boolean
}

export function sectionPresence(base: ResultDetail, cur: ResultDetail): SectionPresence {
  const hasSteps = (d: ResultDetail) =>
    !!(d.steps?.length || d.setup?.length || d.teardown?.length)
  return {
    properties: !!(base.labels?.length || base.parameters?.length || cur.labels?.length || cur.parameters?.length),
    steps: hasSteps(base) || hasSteps(cur),
    error: !!(base.error?.message || base.error?.trace || cur.error?.message || cur.error?.trace),
    attachments: !!(base.attachments?.length || cur.attachments?.length),
  }
}

export function sectionsIdentical(base: ResultDetail, cur: ResultDetail): SectionIdentical {
  const stepsAll = (d: ResultDetail) =>
    ['setup', 'steps', 'teardown'].map((s) => stageSignature(d, s as 'setup' | 'steps' | 'teardown')).join('|')
  return {
    properties: labelSignature(base) === labelSignature(cur),
    steps: stepsAll(base) === stepsAll(cur),
    error: (base.error?.message ?? '') === (cur.error?.message ?? '') &&
      (base.error?.trace ?? '') === (cur.error?.trace ?? ''),
    // attachments fold through the C1 pairing law (name#seq, blob-hash
    // identity) at the pane: identical = every pair identical
    attachments: false,
  }
}
