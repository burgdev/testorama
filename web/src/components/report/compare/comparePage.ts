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
}

export const TRANSITIONS: Record<TransitionClass, TransitionMeta> = {
  'newly-failing': { key: 'newly-failing', label: 'Newly failing', deltaKey: 'newlyFailing' },
  fixed: { key: 'fixed', label: 'Fixed', deltaKey: 'fixed' },
  'still-failing': { key: 'still-failing', label: 'Still failing', deltaKey: 'stillFailing' },
  'content-changed': { key: 'content-changed', label: 'Content changed', deltaKey: 'contentChanged' },
  added: { key: 'added', label: 'Added', deltaKey: 'added' },
  removed: { key: 'removed', label: 'Removed', deltaKey: 'removed' },
  unchanged: { key: 'unchanged', label: 'Unchanged', deltaKey: 'unchanged' },
}

export type CompareFilter = 'changed' | 'all' | TransitionClass
// --- the single filter row (add-compare-structure S1: the delta strip
//     absorbed the list tabs — Added/Removed used to be BOTH a strip
//     button and a tab; the strip is now the ONE filter) -------------------------

/** the four real transitions — the "Changed" union, pressed by default */
export const CHANGED_CLASSES: TransitionClass[] = ['newly-failing', 'fixed', 'still-failing', 'content-changed']

/** the classes a filter shows (Changed = the four transitions; a class
 *  chip narrows to itself; All = everything) */
export function filterClasses(filter: CompareFilter): TransitionClass[] {
  if (filter === 'changed') return CHANGED_CLASSES
  if (filter === 'all') return TRANSITION_ORDER
  return [filter]
}

/** a filter chip's honest count: the delta is the WHOLE pairing's
 *  truth, so chip counts never depend on how far the cursor walk has
 *  come */
export function filterCount(filter: CompareFilter, delta: CompareDeltaW, total: number): number {
  if (filter === 'all') return total
  return filterClasses(filter).reduce((n, c) => n + (delta[TRANSITIONS[c].deltaKey] ?? 0), 0)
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

// --- step-name normalization (add-compare-structure 3: fuzzy pairing) ----------

/** volatile token runs in STEP NAMES: hex literals (session ids,
 *  content hashes, addresses — the demo's `sess-10c6` → `sess-1edf`)
 *  and plain number runs (ports, pids, loop indices). Two names that
 *  differ ONLY in volatile tokens are one renamed step, not a
 *  removed+added pair. A `0x` prefix is unambiguous hex: it masks
 *  even with no digit in the body (`0xdeadbeef` ↔ `0xcafebabe`).
 *  A BARE hex-letter run must carry a digit — `added`/`faded`/
 *  `decade` are plain words and must never false-pair. */
const HEX_RUN = /0x[0-9a-f]{4,}|(?=[0-9a-f]*\d)[0-9a-f]{4,}/gi
const NUMBER_RUN = /\d+/g

/** the name with volatile runs masked to `~` */
export function normalizeStepName(name: string): string {
  return name.replace(HEX_RUN, '~').replace(NUMBER_RUN, '~')
}

/** whether two non-identical names are volatile-equal — the fuzzy
 *  fallback's pairing test (same parent, order-preserving; the caller
 *  owns those rules). Names whose EVERY character is volatile (a bare
 *  `10c6` vs `1edf`) never fuzzy-pair: with nothing stable left the
 *  match is a coin flip, and two one-sided rows stay honest. */
export function volatileNameMatch(a: string, b: string): boolean {
  if (a === b) return false
  const na = normalizeStepName(a)
  if (na !== normalizeStepName(b)) return false
  return na.replace(/~/g, '') !== ''
}

/** the inline name diff for a renamed step: the shared prefix and
 *  suffix render quiet, the changed middle carries the diff hue —
 * `allocate session sess-10c6` → `…sess-1edf` reads as ONE moved
 * token, not two walls of mono text */
export interface NameDiffSegments {
  pre: string
  midLeft: string
  midRight: string
  post: string
}

export function nameDiffSegments(left: string, right: string): NameDiffSegments {
  let pre = 0
  const maxPre = Math.min(left.length, right.length)
  while (pre < maxPre && left[pre] === right[pre]) pre++
  let post = 0
  const maxPost = Math.min(left.length - pre, right.length - pre)
  while (post < maxPost && left[left.length - 1 - post] === right[right.length - 1 - post]) post++
  return {
    pre: left.slice(0, pre),
    midLeft: left.slice(pre, left.length - post),
    midRight: right.slice(pre, right.length - post),
    post: left.slice(left.length - post),
  }
}

// --- step-parameter diff (add-compare-structure 4: the truth gap) ---------------

export interface ParamLike {
  name: string
  value: unknown
}

/** step parameters differ — ORDER-SENSITIVE over the full arrays
 *  (JSON-canonical), matching the server's body digest so a pair the
 *  API calls "content changed" can never render with every section
 *  identical. The DISPLAY diff (paramDiffRows) reads by name. */
export function paramsDiffer(left: ParamLike[] | undefined, right: ParamLike[] | undefined): boolean {
  return JSON.stringify(left ?? []) !== JSON.stringify(right ?? [])
}

/** one parameter's two sides, as display rows keyed by name (values
 *  stringified: objects JSON, scalars toString) */
export interface ParamDiffRow {
  name: string
  leftValues: string[]
  rightValues: string[]
  onlyLeft: boolean
  onlyRight: boolean
  changed: boolean
}

function paramText(p: ParamLike): string {
  if (p.value === null || p.value === undefined) return ''
  if (typeof p.value === 'object') return JSON.stringify(p.value)
  return String(p.value)
}

export function paramDiffRows(left: ParamLike[] | undefined, right: ParamLike[] | undefined): ParamDiffRow[] {
  const byName = (params: ParamLike[] | undefined) => {
    const m = new Map<string, string[]>()
    for (const p of params ?? []) {
      const list = m.get(p.name) ?? []
      list.push(paramText(p))
      m.set(p.name, list)
    }
    return m
  }
  const l = byName(left)
  const r = byName(right)
  const rows: ParamDiffRow[] = []
  for (const name of new Set([...l.keys(), ...r.keys()])) {
    const leftValues = l.get(name) ?? []
    const rightValues = r.get(name) ?? []
    rows.push({
      name,
      leftValues,
      rightValues,
      onlyLeft: rightValues.length === 0,
      onlyRight: leftValues.length === 0,
      changed:
        leftValues.length !== rightValues.length || leftValues.some((v, i) => v !== rightValues[i]),
    })
  }
  return rows.sort((a, b) => a.name.localeCompare(b.name))
}

