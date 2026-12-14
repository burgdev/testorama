/**
 * dashboardFilters (add-dashboard-refactoring §4, slice C): the filter
 * LAYERS and their client-side composition. Every widget request
 * carries the AND of, in order (design 4):
 *
 *   pinned dashboard filter (author-fixed, never opt-out-able)
 *   AND quick filters       (author-declared menus, viewer picks)
 *   AND ad-hoc filter       (viewer-built, URL ?filter=)
 *   AND time range          (mapped onto the widget window, not RSQL)
 *   AND widget filter       (widget.query.filters)
 *
 * The server's standing-filter boundary ANDs on TOP of whatever we send
 * — composition can only NARROW a widget's population, never widen it
 * (spec: "Widget filter cannot widen the boundary"): every layer is a
 * conjunct, and the boundary is applied server-side after ours.
 *
 * RSQL grammar note (internal/query/rsql.go): top-level `,` is OR and
 * `;` binds tighter, so `a,b;c` reads `a OR (b AND c)`. A layer that
 * itself contains top-level OR groups is wrapped in parentheses before
 * the `;` join — the composition is ALWAYS a pure AND of layers.
 */
import { quoteValue } from '@/lib/rsql'
import type { DashboardDoc, DashboardFilterVar, DashboardTimePreset, Widget, WidgetQuery } from '@/api/types'

/** the viewer's filter selections (URL ?v.* / ?filter / ?from / ?to,
 *  and the overhaul-grouping board dimension ?group_by) */
export interface FilterSelection {
  /** selected values per quick-var key (multi vars hold several) */
  vars: Record<string, string[]>
  /** the ad-hoc RSQL ('' = none) */
  adhoc: string
  /** dashboard-wide time range (epoch ms; undefined = no override) */
  from?: number
  to?: number
  /** the board grouping dimension (overhaul-grouping task 5): '' =
   *  none; re-points every runs-source counts-bar widget's groupBy
   *  so the widgets' data follows the viewer's dimension */
  groupBy?: string
}

// ── the milestone quick-filter var (add-analytics-foundations §4) ────────────

/** the var key that switches a quick filter to the milestone token
 *  menu. The RSQL field `milestone` is LIVE server-side (name | alias |
 *  @current | @previous — internal/query/fields.go), so a milestone var
 *  composes like any other var and needs NO degradation. What it cannot
 *  do is load NAME values from the facets endpoint: the `milestone`
 *  field resolves through an EXISTS shape, not a bare column, so the
 *  facet histogram would build broken SQL — the menu offers the two
 *  RELATIVE tokens (resolved per-request server-side) and points name
 *  picks at the pinned/ad-hoc TorFilter, where the same RSQL field
 *  accepts names and aliases verbatim. */
export const MILESTONE_FILTER_KEY = 'milestone'

export interface MilestoneTokenOption {
  /** the wire token — quoteValue keeps it bare (`milestone==@current`),
   *  the form the server's own tests pin */
  value: '@current' | '@previous'
  label: string
  hint: string
}

/** the fixed menu a milestone quick-filter var serves (§4: "a
 *  first-class filter var with @current/@previous relative tokens").
 *  @current = the project's newest OPEN milestone, @previous = the one
 *  before it; both resolve at filter-apply time on the server, so a
 *  saved board re-targets itself as milestones roll — the point of
 *  relative tokens. A missing referent is honest server-side: ==
 *  matches nothing rather than everything. */
export const MILESTONE_TOKEN_OPTIONS: readonly MilestoneTokenOption[] = [
  { value: '@current', label: 'Current milestone', hint: 'the newest open milestone (resolved when the filter applies)' },
  { value: '@previous', label: 'Previous milestone', hint: 'the open milestone before current' },
] as const

/** the board's own default selection: var defaults, no ad-hoc, the
 *  doc's declared time preset resolved as a ROLLING window */
export function defaultSelection(doc: DashboardDoc): FilterSelection {
  const vars: Record<string, string[]> = {}
  for (const v of doc.filters?.vars ?? []) {
    if (v.default) vars[v.key] = [v.default]
  }
  const sel: FilterSelection = { vars, adhoc: '' }
  // THE BOARD'S OWN GROUPING (improve-dashboards design 1): the document's
  // groupBy is the author's default — a non-empty ?group_by= wins, Reset
  // returns to it
  const groupBy = (doc.groupBy ?? '').trim()
  if (groupBy) sel.groupBy = groupBy
  const t = presetRange(doc.filters?.time?.preset)
  if (t) {
    sel.from = t.from
    sel.to = t.to
  }
  const custom = doc.filters?.time
  if (!custom?.preset && custom?.from) sel.from = custom.from
  if (!custom?.preset && custom?.to) sel.to = custom.to
  return sel
}

/** a named preset as a rolling window at read time; 'all'/undefined = none */
export function presetRange(preset?: DashboardTimePreset): { from: number; to: number } | undefined {
  const now = Date.now()
  switch (preset) {
    case '24h': return { from: now - 24 * 3600_000, to: now }
    case '7d': return { from: now - 7 * 24 * 3600_000, to: now }
    case '30d': return { from: now - 30 * 24 * 3600_000, to: now }
    case '90d': return { from: now - 90 * 24 * 3600_000, to: now }
    default: return undefined // 'all' and no default: each widget's own window
  }
}

/** one quick-var's selection rendered as RSQL (== for single, =in= for
 *  multi / multi-value selections); values quoted */
export function varRsql(v: DashboardFilterVar, values: string[]): string {
  if (!values.length) return ''
  const quoted = values.map(quoteValue)
  return values.length > 1 || v.multi
    ? `${v.key}=in=(${quoted.join(',')})`
    : `${v.key}==${quoted[0]}`
}

/** quote-aware balanced-paren check: a layer with unbalanced parens is
 *  malformed input — the composer passes it through VERBATIM (wrapping
 *  garbage makes it worse) and the server answers the per-widget 400
 *  error slot the design specifies (§4.2) */
export function balancedParens(f: string): boolean {
  let depth = 0
  let quote: string | null = null
  for (let i = 0; i < f.length; i++) {
    const c = f[i]
    if (quote) {
      if (c === '\\') i++
      else if (c === quote) quote = null
      continue
    }
    if (c === "'" || c === '"') quote = c
    else if (c === '(') depth++
    else if (c === ')') {
      depth--
      if (depth < 0) return false
    }
  }
  return depth === 0
}

/**
 * AND-compose filter layers into ONE RSQL string ('' when all empty).
 * EVERY layer is parenthesized unconditionally (review should-fix 6:
 * the needsParens heuristic trusted the caller's split; `(a);(b)` is
 * always a pure AND under the grammar `term := '(' expr ')'`, so the
 * parens are never wrong). Layers with unbalanced parens ride verbatim
 * for the server's per-widget rejection.
 */
export function andCompose(parts: (string | undefined)[]): string {
  const clean = parts.map((p) => (p ?? '').trim()).filter(Boolean)
  return clean.map((p) => (balancedParens(p) ? `(${p})` : p)).join(';')
}

/** the opt-out set as a live Set lookup */
function ignores(widget: Widget, layer: 'vars' | 'adhoc' | 'time'): boolean {
  return (widget.query.ignoreDashboardFilters ?? []).includes(layer)
}

/** the widget types that follow the board dimension (fix-dashboards-
 *  grouping B1): every runs-source widget that can re-bucket. The demo
 *  boards are trend/stack/pie/kpi boards — a grouping that only
 *  re-points counts-bars visibly does nothing on them (the reproduced
 *  "grouping does not really work"). kpi scalars never re-bucket;
 *  results-source counts-bars speak label kinds; metric widgets speak
 *  dims — none of them follow a RUN dimension. */
export const GROUPABLE_RUN_WIDGETS: ReadonlySet<string> = new Set([
  'counts-bar',
  'verdict-trend',
  'quality-stack',
  'verdict-pie',
])

/**
 * composeWidgetQuery: the request ONE widget sends (design 4.2). Every
 * applicable layer is a CONJUNCT — a widget's own filter is never
 * dropped or weakened, so the composed population is a subset of both
 * the widget's own and the server boundary's (which ANDs on top).
 *
 * Metric-source widgets take dims, not RSQL (the server refuses RSQL
 * there), so they join the TIME layer only — documented, not silent.
 */
export function composeWidgetQuery(widget: Widget, doc: DashboardDoc, sel: FilterSelection): WidgetQuery {
  const f = doc.filters ?? {}
  const isMetric = widget.query.source === 'metrics'
  const layers: string[] = []
  if (!isMetric) {
    // pinned: never opt-out-able (it defines what the board IS)
    layers.push((f.pinned ?? '').trim())
    if (!ignores(widget, 'vars')) {
      for (const v of f.vars ?? []) {
        const values = sel.vars[v.key] ?? []
        layers.push(varRsql(v, values))
      }
    }
    if (!ignores(widget, 'adhoc')) layers.push(sel.adhoc)
    layers.push(widget.query.filters ?? '')
  }
  const q: WidgetQuery = { ...widget.query, filters: andCompose(layers) || undefined }
  // THE BOARD GROUPING (overhaul-grouping task 5, widened by
  // fix-dashboards-grouping B1): the viewer's dimension re-points EVERY
  // groupable runs-source widget (GROUPABLE_RUN_WIDGETS) — counts-bars,
  // verdict-trends, quality-stacks and verdict-pies all re-bucket to
  // follow the board. Results-source counts-bars group RESULT counts by
  // label kind (a run dimension does not apply), kpis are scalars and
  // metric widgets speak their own dims: all keep their authored
  // grouping, never silently broken.
  if (sel.groupBy && GROUPABLE_RUN_WIDGETS.has(widget.type) && widget.query.source === 'runs') {
    q.groupBy = sel.groupBy
  }
  if (isMetric) delete q.filters
  // the time layer INTERSECTS the widget's own window (review
  // should-fix 7 — the narrow-only law): from = max of the froms, to =
  // min of the tos, so a 7-day widget under a 90-day board stays 7
  // days (a dashboard range can never WIDEN a widget's window; the
  // design's "overrides the window" wording is narrowed to INTERSECT
  // in the spec delta). An empty intersection collapses to a zero-width
  // instant — an honest empty population, never an invalid from > to.
  if (!ignores(widget, 'time') && (sel.from || sel.to)) {
    const wf = widget.query.window?.from || undefined
    const wt = widget.query.window?.to || undefined
    let from = sel.from
    let to = sel.to
    if (wf !== undefined) from = from === undefined ? wf : Math.max(from, wf)
    if (wt !== undefined) to = to === undefined ? wt : Math.min(to, wt)
    if (from !== undefined && to !== undefined && from > to) {
      // empty intersection: collapse to the instant that lies INSIDE the
      // widget's own declared window (never outside it — review
      // follow-up 2: the naive to=from could land past the widget's
      // window.to when the board range starts later)
      const wFrom = wf ?? from
      const wTo = wt ?? to
      from = to = Math.min(Math.max(to, wFrom), wTo)
    }
    q.window = { ...(widget.query.window ?? {}) }
    if (from) q.window.from = from
    if (to) q.window.to = to
  }
  return q
}

/**
 * selectionFromQuery: the URL state → selection (?v.<key>=comma values,
 * ?filter=RSQL, ?from/to=epoch ms). Quick-var keys are prefixed `v.` in
 * the URL so a var named like an existing param never collides. Values
 * absent from the URL fall back to the var's default (deviation from
 * default = explicitly different OR explicitly cleared).
 */
export function selectionFromQuery(
  query: Record<string, unknown>,
  doc: DashboardDoc,
): FilterSelection {
  const sel = defaultSelection(doc)
  for (const v of doc.filters?.vars ?? []) {
    const raw = query[`v.${v.key}`]
    if (typeof raw !== 'string') continue
    sel.vars[v.key] = raw === '' ? [] : raw.split(',').filter(Boolean)
  }
  if (typeof query.filter === 'string' && query.filter.trim()) sel.adhoc = query.filter.trim()
  // an EMPTY ?group_by= is an explicit CLEAR (the quick vars' law): it
  // reads '' and deviates from a document that declares a grouping
  if (typeof query.group_by === 'string') sel.groupBy = query.group_by.trim()
  const from = Number(query.from)
  const to = Number(query.to)
  if (Number.isFinite(from) && from > 0) sel.from = from
  else if ('from' in query) sel.from = undefined
  if (Number.isFinite(to) && to > 0) sel.to = to
  else if ('to' in query) sel.to = undefined
  return sel
}

/**
 * has the viewer DEVIATED from the board's defaults (Reset visibility)?
 * A deviation is any ad-hoc filter, any var whose URL value differs
 * from its default, or a pinned time window the board did not declare.
 */
export function deviatesFromDefault(sel: FilterSelection, doc: DashboardDoc): boolean {
  if (sel.adhoc) return true
  // THE GROUPING (improve-dashboards design 1): the quick vars' law — the
  // empty string equals an absent grouping ('' over a document without
  // one is no deviation), the document's own grouping is the default,
  // another grouping or an explicit empty ?group_by= over a document that
  // declares one deviates
  const def = defaultSelection(doc)
  if ((sel.groupBy ?? '') !== (def.groupBy ?? '')) return true
  for (const v of doc.filters?.vars ?? []) {
    const a = (sel.vars[v.key] ?? []).join(',')
    const b = (def.vars[v.key] ?? []).join(',')
    if (a !== b) return true
  }
  // the time layer: the DEFAULT selection resolves a rolling window at
  // read time, so a from/to equal to the freshly-resolved default (within
  // a minute of jitter) is NOT a deviation — an URL-pinned snapshot of a
  // rolling preset IS (Reset returns to the rolling window)
  if (sel.from !== undefined || sel.to !== undefined) {
    const near = (a: number | undefined, b: number | undefined): boolean =>
      a === undefined ? b === undefined : b !== undefined && Math.abs(a - b) <= 60_000
    if (!near(sel.from, def.from) || !near(sel.to, def.to)) return true
  }
  return false
}
