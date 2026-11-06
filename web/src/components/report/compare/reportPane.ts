/**
 * reportPane (openspec add-report-v3, C5): the pure layer of the
 * reusable one-run report pane — the state shape the dual compare
 * composition shares across its two panes (grouping / order / search /
 * status-retry-flaky quick filters), the derivations the pane renders
 * (the server-side RSQL the tree API accepts, the per-case flat rows
 * of report-v3 item 8), and the small laws the pane and its tests
 * share. No fetching, no routing — the pane component owns those.
 *
 * The laws mirrored here are the report view's own (TestRunReportView):
 *   status set  a SET, not a slider — Total IS the empty set; one
 *               status stays on the bare == form, many compose `in=`
 *               (one status per result means members OR, never AND)
 *   flat rows   ONE row per CASE: the last attempt by start-time
 *               (ingest seq breaks ties), the full-ID subtitle, the
 *               retry count from the loaded set (item 8's anatomy)
 *   search      free words match name/fullName; `key:value` tokens
 *               match labels — the same grammar the report bar parses
 *   order       run order chains the ingest-seq tiebreak after start
 *               (orderedLatest semantics, awesome parity)
 */
import type { ResultItem } from '@/api/types'

/** the pane's shared browsing state — CONTROLLED from the dual
 * composition: while the chain is on, ONE state object drives both
 * panes; unlinked, each pane keeps its own */
export interface PaneBrowserState {
  /** the active hierarchy (the sidebar's dropdown vocabulary; 'flat'
   *  is a MODE the pane renders itself, never a grouper) */
  groupBy: string
  /** the active sort key (the report's ORDERS vocabulary) */
  order: string
  /** the raw search bar text (words + key:value tokens) */
  search: string
  /** the status quick-filter set (empty = Total/all) */
  statuses: string[]
  retryOnly: boolean
  flakyOnly: boolean
}

export const STATUS_KEYS: readonly string[] = ['failed', 'broken', 'passed', 'skipped']

export const PANE_ORDERS: readonly { value: string; label: string }[] = [
  { value: 'start:asc', label: 'Run order' },
  { value: 'start:desc', label: 'Newest first' },
  { value: 'name:asc', label: 'Name A→Z' },
  { value: 'name:desc', label: 'Name Z→A' },
  { value: 'duration:desc', label: 'Slowest first' },
  { value: 'duration:asc', label: 'Fastest first' },
]

export function defaultBrowserState(): PaneBrowserState {
  return { groupBy: '', order: 'start:asc', search: '', statuses: [], retryOnly: false, flakyOnly: false }
}

// --- the server-side tree filter ----------------------------------------------------

/** the wire-filterable quick filters (the report's treeFilter law):
 * status set + retry + flaky compose into ONE RSQL string for the tree
 * API; search stays client-side (the flat list owns it) */
export function paneRsql(s: Pick<PaneBrowserState, 'statuses' | 'retryOnly' | 'flakyOnly'>): string {
  // canonical STATUS_KEYS order on every composition (the set law: a
  // hand-built or reordered array composes identically to a toggled one)
  const picked = STATUS_KEYS.filter((k) => s.statuses.includes(k))
  const status = picked.length === 1 ? `status==${picked[0]}` : picked.length > 1 ? `status=in=(${picked.join(',')})` : ''
  return [status, s.retryOnly ? 'retry==true' : '', s.flakyOnly ? 'flaky==true' : '']
    .filter(Boolean)
    .join(';')
}

/** the status set after one toggle (the report's set law: Total IS the
 * empty set; canonical STATUS_KEYS order on every write) */
export function toggleStatusKeys(set: readonly string[], key: string): string[] {
  if (key === '') return []
  const next = new Set(set)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  return STATUS_KEYS.filter((k) => next.has(k))
}

// --- the order law -------------------------------------------------------------------

/** the wire params for an order key: run-order/newest-first chain the
 * ingest-seq tiebreak after start (the report's orderParams law) */
export function orderParamsOf(order: string): string[] {
  return order.startsWith('start:') ? [order, 'seq:asc'] : [order]
}

// --- search (the report bar's grammar, mirrored) ---------------------------------------

export interface SearchTokens {
  words: string[]
  tags: string[]
}

export function parseSearchTokens(input: string): SearchTokens {
  const words: string[] = []
  const tags: string[] = []
  for (const raw of input.split(/\s+/)) {
    const t = raw.trim()
    if (!t) continue
    if (t.includes(':')) tags.push(t.toLowerCase())
    else words.push(t.toLowerCase())
  }
  return { words, tags }
}

export function searchActive(tokens: SearchTokens): boolean {
  return tokens.words.length > 0 || tokens.tags.length > 0
}

/** the label/name join the search needs: per result id, the labels
 * string + fullName (the synthesizer's search-index contract) */
export interface PaneSearchIndexEntry {
  labels: string
  fullName: string
}

export function matchesSearch(
  r: ResultItem,
  tokens: SearchTokens,
  index: Map<string, PaneSearchIndexEntry>,
): boolean {
  const entry = index.get(r.id)
  if (tokens.words.length) {
    const name = (r.name ?? '').toLowerCase()
    const full = (r.fullName ?? entry?.fullName ?? '').toLowerCase()
    for (const w of tokens.words) {
      if (!name.includes(w) && !full.includes(w)) return false
    }
  }
  if (tokens.tags.length) {
    const labels = (entry?.labels ?? '').toLowerCase()
    for (const t of tokens.tags) {
      if (!labels.includes(t)) return false
    }
  }
  return true
}

// --- the flat case rows (report-v3 item 8) ---------------------------------------------

export interface FlatCaseRow {
  result: ResultItem
  /** the full-ID subtitle (fullName, else the stable key) */
  subtitle: string
  /** attempts before the last one (the loaded set's truth) */
  retries: number
}

/** one row per CASE: the LAST attempt by start-time (ingest seq breaks
 * ties), full-ID subtitle, retry count — the report's flatRows law,
 * extracted so the pane renders the identical anatomy */
export function flatCaseRows(results: readonly ResultItem[]): FlatCaseRow[] {
  const byCase = new Map<string, ResultItem[]>()
  for (const r of results) {
    const key = r.caseId || r.id
    const list = byCase.get(key)
    if (list) list.push(r)
    else byCase.set(key, [r])
  }
  const rows: FlatCaseRow[] = []
  for (const attempts of byCase.values()) {
    let last = attempts[0]!
    for (const r of attempts) {
      if (r.startMs > last.startMs || (r.startMs === last.startMs && r.seq > last.seq)) last = r
    }
    rows.push({ result: last, subtitle: last.fullName || last.stableKey, retries: attempts.length - 1 })
  }
  return rows
}

// --- scroll sync -----------------------------------------------------------------------

/** the pane list's scroll position as a 0..1 ratio of its scrollable
 * range (null when there is nothing to scroll): the dual composition
 * syncs the two panes proportionally — the runs' trees differ, so an
 * absolute scrollTop would lie; the ratio keeps the reading anchors
 * (top / middle / bottom) aligned */
export function scrollRatio(el: HTMLElement | null): number | null {
  if (!el) return null
  const range = el.scrollHeight - el.clientHeight
  if (range <= 0) return null
  return Math.min(1, Math.max(0, el.scrollTop / range))
}

export function applyScrollRatio(el: HTMLElement | null, ratio: number): void {
  if (!el) return
  const range = el.scrollHeight - el.clientHeight
  if (range <= 0) return
  el.scrollTop = Math.round(ratio * range)
}
