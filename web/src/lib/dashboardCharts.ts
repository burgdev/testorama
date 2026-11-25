/**
 * Dashboard chart plumbing (M5): the widget-data fetch (batched, ≤16,
 * ref-aligned) and the per-type ECharts option builders — NATIVE stacking
 * through the vendored echartsCore (Bar/Pie extended onto the frozen set,
 * no second charts dependency).
 *
 * Option builders take a ChartContext (add-dashboard-refactoring §6.4):
 * the resolved color SCHEME (reactive — charts must recolor on a theme
 * flip; the builders never read dataset.theme themselves) and the body
 * WIDTH IN PX the caller measured with a ResizeObserver, which drives
 * the category-axis label rotation escalation (0 → 45 → 90).
 */
import { api } from '@/api/client'
import { CHART_LANGUAGE, SERIES_EMPHASIS, chartAnim, chartVar } from '@/lib/echartsCore'
import { shortId } from '@/lib/entityId'
import { runNameTail } from '@/lib/format'

import { CATEGORICAL_PALETTE, CHART_STATUS_PALETTE, type StatusPalette } from '@/styles/statusPalette'
import type {
  CountsBarData,
  KpiValue,
  LatestRun,
  QualityPoint,
  TrendPoint,
  Widget,
  WidgetDataResult,
  WidgetDisplay,
  WidgetQuery,
} from '@/api/types'

/** statuses in canonical stack order (failed on top of the visual stack) */
const STACK_STATUSES = ['failed', 'broken', 'passed', 'skipped', 'unknown'] as const

/** batched fetch (≤16, ref-aligned — the ONE widget-data surface) */
export interface WidgetFetchRequest {
  ref: string
  type: Widget['type']
  query: WidgetQuery
}

export async function fetchWidgetData(
  project: string,
  queries: WidgetFetchRequest[],
): Promise<WidgetDataResult[]> {
  const res = await api<{ data?: { results?: WidgetDataResult[] } }>(`/api/v1/projects/${encodeURIComponent(project)}/dashboards/data`, {
    method: 'POST',
    body: { queries },
  })
  return res.data?.results ?? []
}

// --- option builders --------------------------------------------------------

const theme = (): 'light' | 'dark' =>
  document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light'

/** the context every builder accepts: the resolved scheme (reactive
 *  recolor on theme flips — §6.2), the measured body width (rotation
 *  escalation — §6.4), the measured body HEIGHT (the tile budget,
 *  fix-audit-cluster-3), and the widget's DISPLAY preferences (doc v2,
 *  §3.4: xLabels/runLabel/legend overrides — the renderer passes
 *  widget.display through; absent = Auto everywhere). */
export interface ChartContext {
  scheme?: 'light' | 'dark'
  widthPx?: number
  heightPx?: number
  display?: WidgetDisplay
  /** I2 (audit cluster 2, the compact chart-axis law): the compact
   *  viewport tier (≤ 640, lib/viewport's band) — category labels
   *  never rotate there, whatever the display mode says */
  compact?: boolean
}

/** THE TILE BUDGET (fix-audit-cluster-3, finding 9): rotation spends
 *  HEIGHT — a 90° label stack ~110px tall against a board tile's
 *  ~162px body left the plot a ~6px strip (with the legend colliding
 *  into what was left). The compact law already guards the ≤640
 *  viewport tier; a tile-sized chart on ANY viewport has the same
 *  disease, and the honest signal is the measured body height:
 *  below TILE_MAX_H the axis takes the compact budget (flat,
 *  sampled, truncated at the measured slot) and the legend's natural
 *  block is dropped (the axis tooltip already lists every series
 *  with its color — the legend's whole information; a forced
 *  display.legend='show' still wins — the user asked). Full-height
 *  surfaces (the widget route, tall custom tiles) keep the 0/45/90
 *  escalation + the legend. */
export const TILE_MAX_H = 260

/** does this chart render inside the tile/compact budget? */
export function tileBudget(ctx: ChartContext): boolean {
  return !!ctx.compact || (ctx.heightPx !== undefined && ctx.heightPx < TILE_MAX_H)
}

/** THE MOTION BLOCK (§6.1, add-design-system S1b): first draw 600ms
 *  quartOut (left to right), data updates morph in 200ms — zeroed by
 *  echartsCore's MOTION under prefers-reduced-motion (§6.4: no chart
 *  animation at all there). Spread into every option builder. The
 *  mapping itself is echartsCore's chartAnim (S1b fix round, review
 *  finding 4: ONE mapping shared by every mount — dashboard builders,
 *  the report donut/trend, the metric surfaces — never re-derived).
 *  (The jsdom echartsCore mocks pin the same literals — MOTION and
 *  chartAnim are module surfaces like REGISTERED/CHART_TEXT_STYLE;
 *  the visual suite pins the rendered pixels.) */
const ANIM = chartAnim

/** THE STACK TOP RADIUS (§5.1.3, S1b fix round — review finding 5):
 *  the 2px radius belongs to the BAR — the whole stacked column's
 *  top edge — never to every segment (the retired theme-level radius
 *  notched each stack member). ECharts stacks series[0] at the base
 *  and each later series ABOVE it (dataStack.js: stackOrder
 *  'seriesAsc', each result = own value + the series below), so the
 *  column's top edge at x is the LAST series with a non-zero value
 *  there — this builds each series' data with the radius attached to
 *  exactly those points (as object items; a series-level radius on a
 *  zero-filled top series would round nothing, and a theme-level one
 *  rounds everything). */
function stackTopData(columns: number[][], s: number): (number | { value: number; itemStyle: { borderRadius: number[] } })[] {
  const xCount = columns[0]?.length ?? 0
  const out: (number | { value: number; itemStyle: { borderRadius: number[] } })[] = []
  for (let i = 0; i < xCount; i++) {
    let top = -1
    for (let t = columns.length - 1; t >= 0; t--) {
      if ((columns[t]?.[i] ?? 0) > 0) {
        top = t
        break
      }
    }
    const value = columns[s]?.[i] ?? 0
    out.push(
      top === s
        ? { value, itemStyle: { borderRadius: [CHART_LANGUAGE.barTopRadius, CHART_LANGUAGE.barTopRadius, 0, 0] } }
        : value,
    )
  }
  return out
}

/** THE CHART-STATUS RULING (the owner, 2026-11-22): chart marks paint
 *  the DARK status entries in BOTH schemes — CHART_STATUS_PALETTE is
 *  one fixed map, never scheme-keyed (the light STATUS_PALETTE entries
 *  are the AA text steps, tuned as ink not as marks; the dark entries
 *  hold as marks on light surfaces too). SAFETY: the map covers every
 *  status key the builders pass — the cast only widens the literal key
 *  union for lookups by status string. */
function statusColor(status: string): string {
  return CHART_STATUS_PALETTE[status as keyof StatusPalette] ?? '#999'
}

// ── category axis labels: the 0/45/90 escalation (§6.4) ────────────────────

export type AxisLabelRotation = 0 | 45 | 90

/** Auto rotation: estimate the horizontal room the labels need
 *  (maxLabelChars × 7px glyph width + 8px gap per label) against the
 *  measured chart width. ≤ width → flat; ≤ 2.2× → angled 45 (the default
 *  escalation); beyond → vertical 90. The user's ask: "column names
 *  vertical (or angled), maybe just angled" — angled is the middle
 *  gear, vertical the last resort. */
export function axisLabelRotation(labels: string[], widthPx: number | undefined): AxisLabelRotation {
  if (!widthPx || !labels.length) return 0
  const maxChars = Math.max(...labels.map((l) => l.length))
  const need = labels.length * (maxChars * 7 + 8)
  if (need <= widthPx) return 0
  if (need <= 2.2 * widthPx) return 45
  return 90
}

/** the x-label display mode → the forced rotation (auto = escalate) */
function forcedRotation(mode: WidgetDisplay['xLabels']): AxisLabelRotation | undefined {
  switch (mode) {
    case 'horizontal': return 0
    case 'angled': return 45
    case 'vertical': return 90
    default: return undefined // auto (and unset)
  }
}

/** the category axisLabel block: truncated to 120px, overlap-hiding,
 *  never silently dropped in favor of rotation (the full label rides
 *  the axis tooltip). The display mode (§3.4) FORCES the rotation;
 *  absent/auto escalates 0/45/90 by measured width.
 *
 *  THE COMPACT CHART-AXIS LAW (I2, audit cluster 2): at ≤ 640 labels
 *  NEVER rotate (not even a forced display mode — a phone's plot
 *  spent ~70% of its height on 90° labels and left the data a 2px
 *  sliver); they sample (interval auto) with width + truncate at the
 *  widget's MEASURED slot, and when even one truncated label cannot
 *  fit half a slot the axis keeps FIRST AND LAST ONLY — the tap
 *  tooltip carries the rest (touch has no hover; the tooltip is the
 *  established path).
 *
 *  THE TILE BUDGET (fix-audit-cluster-3, finding 9): the SAME budget
 *  applies to a small chart BODY on any viewport (the builder passes
 *  compact || tileBudget — the law above, verbatim, for board tiles
 *  at 820/1440 whose ~162px bodies the 90° stack collapsed). */
export function categoryAxisLabel(
  labels: string[],
  widthPx: number | undefined,
  mode?: WidgetDisplay['xLabels'],
  compact = false,
): Record<string, unknown> {
  if (compact) {
    const n = Math.max(labels.length, 1)
    // the per-label slot at the measured width, clamped to the 120px
    // desktop cap and a 16px floor (a readable 2-char truncation)
    const slot = widthPx ? Math.max(16, Math.min(120, Math.floor(widthPx / n))) : 120
    // even a truncated label needs ~half a slot of breathing room;
    // below that, first + last only (interval n-1)
    const interval = widthPx && widthPx / n < 32 ? Math.max(0, n - 1) : 'auto'
    return {
      rotate: 0,
      width: slot,
      overflow: 'truncate',
      hideOverlap: true,
      interval,
    }
  }
  const rotate = forcedRotation(mode) ?? axisLabelRotation(labels, widthPx)
  return {
    rotate,
    width: 120,
    overflow: 'truncate',
    hideOverlap: true,
    interval: 'auto',
  }
}

// ── run labels: title + date, rich text (§6.4) ──────────────────────────────

export type RunLabelMode =
  | 'auto'
  // legacy stored values (add-dashboard-refactoring §6.4), normalized at render
  | 'title'
  | 'title+date'
  // identity modes (add-run-identity-labels): what the axis calls each run
  | 'name'
  | 'short-name'
  | 'short-id'
  | 'sequence'
  | 'date'

export type RunLabelIdentity = 'name' | 'short-name' | 'short-id' | 'sequence' | 'date'

/** one resolved label choice: an identity + the optional date composition */
export interface RunLabelSpec {
  identity: RunLabelIdentity
  /** compose with the point's date/time ("#25 · Nov 8") */
  withDate?: boolean
}

export interface RunLabelRender {
  /** plain axis data — tooltip-safe (no rich markup leaks into tooltips) */
  data: string[]
  /** rich-markup formatter for the axis; absent when one-line */
  formatter?: (value: string) => string
  /** ECharts rich styles for the two-line title+date mode */
  rich?: Record<string, Record<string, unknown>>
}

const fmtDay = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' })
const fmtDayTime = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
const fmtTime = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' })

function dateLabel(points: { createdAt: number }[]): string[] {
  // HH:mm precision when any two points share a day (intraday trends)
  const days = points.map((p) => new Date(p.createdAt).toDateString())
  const dupDay = new Set(days).size < days.length
  return points.map((p, i) => (dupDay && days.indexOf(days[i]) === i ? fmtDayTime.format(new Date(p.createdAt)) : fmtDay.format(new Date(p.createdAt))))
}

/** a stored runLabel value (legacy included) → the spec; null = auto */
export function runLabelSpec(mode: RunLabelMode | undefined): RunLabelSpec | null {
  switch (mode) {
    case 'title': return { identity: 'name' }
    case 'title+date': return { identity: 'name', withDate: true }
    case 'name':
    case 'short-name':
    case 'short-id':
    case 'sequence':
    case 'date':
      return { identity: mode }
    default: return null // auto (and unset)
  }
}

/** the runLabel selection from a widget's display prefs: the stored mode
 *  (legacy values normalized) + the date checkbox — what the builders pass */
export function runLabelSelection(display?: WidgetDisplay): RunLabelMode | RunLabelSpec {
  const spec = runLabelSpec(display?.runLabel)
  if (!spec) return 'auto'
  return spec.withDate || display?.runLabelDate ? { identity: spec.identity, withDate: true } : spec
}

/** user text going into rich markup: braces would open/close styles —
 *  strip them (labels stay plain text; the full label rides tooltips) */
function richSafe(s: string): string {
  return s.replace(/[{}]/g, '')
}

/** name + date as two-line rich text (§6.4): a full title is long — the
 *  date gets its own muted row instead of an inline join */
function nameRich(points: { title?: string; createdAt: number }[], dates: string[]): RunLabelRender {
  const byLabel = new Map<string, string>()
  const data: string[] = []
  points.forEach((p, i) => {
    const t = p.title || dates[i] || ''
    data.push(t)
    byLabel.set(t, `{t|${richSafe(t)}}\n{d|${dates[i]}}`)
  })
  return {
    data,
    formatter: (value: string) => byLabel.get(value) ?? richSafe(value),
    rich: {
      t: { color: chartVar('--color-text-secondary', '#46514f'), fontSize: 12, lineHeight: 16 },
      d: { color: chartVar('--color-text-muted', '#5f6b6a'), fontSize: 12, lineHeight: 16 },
    },
  }
}

/** the per-point label for an explicit spec; every short identity
 *  degrades to the date when it has nothing to show (the "short name"
 *  law: #N tail, else short id — "sequence" prefers the executor's
 *  buildOrder when the point carries one) */
function identityLabel(
  identity: RunLabelIdentity,
  p: { title?: string; createdAt: number; testrunId?: string; buildOrder?: number },
  date: string,
): string {
  if (identity === 'date') return date
  if (identity === 'name') return p.title || date
  const fallback = shortId('run', p.testrunId) || date
  if (identity === 'short-id') return fallback
  if (identity === 'sequence' && p.buildOrder != null) return `#${p.buildOrder}`
  return runNameTail(p.title) ?? fallback
}

/** the run x-axis labels: an explicit spec renders its identity (+date
 *  combo — one line " · " for the short identities per the user's
 *  examples, two-line rich under the full name); auto keeps the §6.4
 *  resolution (title+date when titles span days, date when titles are
 *  missing or all identical, title otherwise). */
export function runLabels(
  points: { title?: string; createdAt: number; testrunId?: string; buildOrder?: number }[],
  mode: RunLabelMode | RunLabelSpec = 'auto',
): RunLabelRender {
  const spec = typeof mode === 'object' ? mode : runLabelSpec(mode)
  const titles = points.map((p) => p.title ?? '')
  const haveTitles = titles.some((t) => t !== '')
  const allIdentical = haveTitles && new Set(titles).size === 1
  const dates = dateLabel(points)
  const spansDays =
    points.length > 1 && new Set(points.map((p) => new Date(p.createdAt).toDateString())).size > 1

  if (!spec) {
    if (!haveTitles || allIdentical) return { data: dates }
    if (spansDays) return nameRich(points, dates)
    return { data: points.map((p, i) => p.title || dates[i]) } // no redundant date row
  }

  if (spec.identity === 'date') return { data: dates }

  if (spec.identity === 'name') {
    if (!spec.withDate) return { data: points.map((p, i) => p.title || dates[i]) }
    return nameRich(points, dates)
  }

  const identity = (p: (typeof points)[number], i: number) => identityLabel(spec.identity, p, dates[i])
  if (!spec.withDate) return { data: points.map(identity) }

  // short identity + date: ONE line, " · " join ("#25 · Nov 8",
  // "RUN-STV7QT7 · 14:02"); a one-day window drops the redundant day
  // and keeps the time
  const oneDay = new Set(points.map((p) => new Date(p.createdAt).toDateString())).size === 1
  const comboDates = oneDay ? points.map((p) => fmtTime.format(new Date(p.createdAt))) : dates
  return { data: points.map((p, i) => `${identity(p, i)} · ${comboDates[i]}`) }
}

/** the category axis block shared by the run-over-run builders
 *  (fix-audit-cluster-3: the tile/compact budget rides in — the
 *  compact law's flat/sampled labels apply to small BODIES on any
 *  viewport, not only the ≤640 tier) */
function runAxis(labels: RunLabelRender, widthPx: number | undefined, mode: WidgetDisplay['xLabels'] | undefined, budget: boolean): Record<string, unknown> {
  const axisLabel: Record<string, unknown> = categoryAxisLabel(labels.data, widthPx, mode, budget)
  if (labels.rich) axisLabel.rich = labels.rich
  if (labels.formatter) axisLabel.formatter = labels.formatter
  return { type: 'category' as const, data: labels.data, axisLabel }
}

/** the legend block per the display mode (§3.4): hide drops it, show
 *  forces it, auto keeps the builder's natural choice — EXCEPT under
 *  the tile budget (fix-audit-cluster-3, finding 9): a ~200px tile
 *  cannot hold a five-status legend row (it wrapped into the plot —
 *  the measured collision), and the axis tooltip already lists every
 *  series with its color; auto drops the natural block there. A
 *  forced 'show' still wins — the user asked for it. */
function legendBlock(
  natural: Record<string, unknown> | undefined,
  mode: WidgetDisplay['legend'],
  budget = false,
): Record<string, unknown> | undefined {
  if (mode === 'hide') return undefined
  if (mode === 'show') return natural ?? { top: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 }
  if (budget) return undefined
  return natural
}

/** verdict-trend: native stacked bars per status over runs. The
 *  bars are RUN LINKS (owner round 3, item 9: "In the dashboard and
 *  everywhere else where we have trends I want them linked to the
 *  actual test run"): every point carries its run's id, the renderer
 *  binds the echarts click to the run report route, and the cursor
 *  says so (pointer) — aggregates (counts-bar, metric-line) render
 *  cursor default instead, never a false affordance. */
export function verdictTrendOption(points: TrendPoint[], ctx: ChartContext = {}) {
  const labels = runLabels(points, runLabelSelection(ctx.display))
  // per-stack top radius: the columns in stack order (bottom → top)
  const columns = STACK_STATUSES.map((s) => points.map((p) => p.counts?.[s] ?? 0))
  return {
    ...ANIM(),
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const, axisPointer: { type: 'shadow' as const } },
    legend: legendBlock({ top: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 }, ctx.display?.legend, tileBudget(ctx)),
    xAxis: runAxis(labels, ctx.widthPx, ctx.display?.xLabels, tileBudget(ctx)),
    yAxis: { type: 'value' as const },
    series: STACK_STATUSES.map((s, i) => ({
      name: s,
      type: 'bar' as const,
      stack: 'verdicts',
      cursor: 'pointer' as const,
      itemStyle: { color: statusColor(s) },
      ...SERIES_EMPHASIS,
      data: stackTopData(columns, i),
    })),
  }
}

/** quality-stack: known/new/flaky per run — a run-linked trend like
 *  verdict-trend (item 9): each x position is one run, clickable. */
export function qualityStackOption(points: QualityPoint[], ctx: ChartContext = {}) {
  const labels = runLabels(points, runLabelSelection(ctx.display))
  const fields = [
    { key: 'knownFails', name: 'known fails', color: statusColor('skipped') },
    { key: 'newFails', name: 'new fails', color: statusColor('failed') },
    { key: 'flaky', name: 'flaky', color: statusColor('unstable') },
  ] as const
  // per-stack top radius: the columns in stack order (bottom → top)
  const columns = fields.map((f) => points.map((p) => p[f.key] ?? 0))
  return {
    ...ANIM(),
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const, axisPointer: { type: 'shadow' as const } },
    legend: legendBlock({ top: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 }, ctx.display?.legend, tileBudget(ctx)),
    xAxis: runAxis(labels, ctx.widthPx, ctx.display?.xLabels, tileBudget(ctx)),
    yAxis: { type: 'value' as const },
    series: fields.map((f, i) => ({
      name: f.name,
      type: 'bar' as const,
      stack: 'quality',
      cursor: 'pointer' as const,
      itemStyle: { color: f.color },
      ...SERIES_EMPHASIS,
      data: stackTopData(columns, i),
    })),
  }
}

/** the grouped-mode detector (fix-dashboards-grouping B1): a
 *  grouped trend/stack/pie answers BUCKETS (the CountsBarData shape)
 *  while the per-run mode answers an array of points or a LatestRun —
 *  an object with a buckets array is the grouped wire shape, nothing
 *  else the widget family answers looks like it. */
export function isGroupedWidgetData(d: unknown): d is CountsBarData {
  return !!d && typeof d === 'object' && !Array.isArray(d) && Array.isArray((d as CountsBarData).buckets)
}

/** grouped trend (fix-dashboards-grouping): the board dimension's
 *  buckets on the axis, the SAME stacked status columns summed per
 *  group — the time axis becomes the group axis ("verdicts by
 *  platform"). Buckets are aggregates over many runs: no run links,
 *  cursor default (the honest-affordance law). */
export function groupedTrendOption(data: CountsBarData, ctx: ChartContext = {}) {
  const buckets = data.buckets ?? []
  const keys = buckets.map((b) => b.key)
  // per-stack top radius: the columns in stack order (bottom → top)
  const columns = STACK_STATUSES.map((s) => buckets.map((b) => b.counts?.[s] ?? 0))
  return {
    ...ANIM(),
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const, axisPointer: { type: 'shadow' as const } },
    legend: legendBlock({ top: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 }, ctx.display?.legend, tileBudget(ctx)),
    xAxis: {
      type: 'category' as const,
      data: keys,
      axisLabel: categoryAxisLabel(keys, ctx.widthPx, ctx.display?.xLabels, tileBudget(ctx)),
    },
    yAxis: { type: 'value' as const },
    series: STACK_STATUSES.map((s, i) => ({
      name: s,
      type: 'bar' as const,
      stack: 'verdicts',
      cursor: 'default' as const,
      itemStyle: { color: statusColor(s) },
      ...SERIES_EMPHASIS,
      data: stackTopData(columns, i),
    })),
  }
}

/** grouped quality-stack: known/new/flaky summed per group value —
 *  the same three-column stack, the group axis underneath. */
export function groupedQualityOption(data: CountsBarData, ctx: ChartContext = {}) {
  const buckets = data.buckets ?? []
  const keys = buckets.map((b) => b.key)
  const fields = [
    { key: 'knownFails', name: 'known fails', color: statusColor('skipped') },
    { key: 'newFails', name: 'new fails', color: statusColor('failed') },
    { key: 'flaky', name: 'flaky', color: statusColor('unstable') },
  ] as const
  // per-stack top radius: the columns in stack order (bottom → top)
  const columns = fields.map((f) => buckets.map((b) => b.counts?.[f.key] ?? 0))
  return {
    ...ANIM(),
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const, axisPointer: { type: 'shadow' as const } },
    legend: legendBlock({ top: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 }, ctx.display?.legend, tileBudget(ctx)),
    xAxis: {
      type: 'category' as const,
      data: keys,
      axisLabel: categoryAxisLabel(keys, ctx.widthPx, ctx.display?.xLabels, tileBudget(ctx)),
    },
    yAxis: { type: 'value' as const },
    series: fields.map((f, i) => ({
      name: f.name,
      type: 'bar' as const,
      stack: 'quality',
      cursor: 'default' as const,
      itemStyle: { color: f.color },
      ...SERIES_EMPHASIS,
      data: stackTopData(columns, i),
    })),
  }
}

/** grouped verdict-pie: one slice per group value, run counts — the
 *  pie of the same buckets a counts-bar would show. Group values are
 *  not statuses: CATEGORICAL hues (the color-semantics law — never a
 *  status hue for non-status data). */
export function groupedPieOption(data: CountsBarData, ctx: ChartContext = {}) {
  const buckets = data.buckets ?? []
  const pal = CATEGORICAL_PALETTE[ctx.scheme ?? theme()]
  return {
    ...ANIM(),
    tooltip: { trigger: 'item' as const },
    legend: { bottom: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 },
    series: [
      {
        type: 'pie' as const,
        cursor: 'default' as const,
        radius: ['45%', '72%'],
        center: ['50%', '44%'],
        itemStyle: { borderColor: 'transparent', borderWidth: 1 },
        label: { show: false },
        emphasis: { scale: true, scaleSize: 4 },
        blur: { itemStyle: { opacity: 0.55 } },
        data: buckets.map((b, i) => ({
          name: b.key,
          value: b.testRuns ?? 0,
          itemStyle: { color: pal[i % pal.length] },
        })),
      },
    ],
  }
}

/** verdict-pie: the latest run's status mix. Not a trend, but it
 *  plots ONE run's data — the whole chart links to that run's report
 *  (any segment opens it; the renderer maps single-link charts to
 *  link 0 regardless of dataIndex). ctx keeps the uniform builder
 *  signature (the renderer passes it to every builder); the 2026-11-22
 *  chart-status ruling removed its only read — status marks are
 *  scheme-fixed now. */
export function verdictPieOption(run: LatestRun, _ctx: ChartContext = {}) {
  const c = run.counts ?? ({} as LatestRun['counts'])
  return {
    ...ANIM(),
    tooltip: { trigger: 'item' as const },
    legend: { bottom: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 },
    series: [
      {
        type: 'pie' as const,
        cursor: 'pointer' as const,
        radius: ['45%', '72%'],
        center: ['50%', '44%'],
        itemStyle: { borderColor: 'transparent', borderWidth: 1 },
        label: { show: false },
        emphasis: { scale: true, scaleSize: 4 },
        blur: { itemStyle: { opacity: 0.55 } },
        data: STACK_STATUSES.filter((s) => (c[s] ?? 0) > 0).map((s) => ({
          name: s,
          value: c[s],
          itemStyle: { color: statusColor(s) },
        })),
      },
    ],
  }
}

/** counts-bar: run or result counts by a registry key / label kind.
 *  Buckets are AGGREGATES over many runs — no one run to open, so the
 *  bars are not clickable and the cursor stays default (item 9's
 *  honest-affordance half). */
export function countsBarOption(data: CountsBarData, ctx: ChartContext = {}) {
  const buckets = data.buckets ?? []
  const valueKey = data.source === 'results' ? 'results' : 'testRuns'
  const keys = buckets.map((b) => b.key)
  return {
    ...ANIM(),
    grid: { left: 8, right: 8, top: 8, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const, axisPointer: { type: 'shadow' as const } },
    xAxis: {
      type: 'category' as const,
      data: keys,
      axisLabel: categoryAxisLabel(keys, ctx.widthPx, ctx.display?.xLabels, tileBudget(ctx)),
    },
    yAxis: { type: 'value' as const },
    series: [
      {
        type: 'bar' as const,
        cursor: 'default' as const,
        // non-status counts paint CATEGORICAL-1, never a status hue
        // (fix-b2-tokens B2-05: this was statusColor('unknown') — violet
        // is the unknown STATUS binding; counts by registry key/label
        // kind are not status data — the color-semantics law). The 2px
        // top radius rides the series (a single bar IS its own top —
        // see stackTopData for the stacked builders)
        itemStyle: {
          color: CATEGORICAL_PALETTE[ctx.scheme ?? theme()][0],
          borderRadius: [CHART_LANGUAGE.barTopRadius, CHART_LANGUAGE.barTopRadius, 0, 0],
        },
        ...SERIES_EMPHASIS,
        data: buckets.map((b) => (b[valueKey] ?? 0) as number),
      },
    ],
  }
}

/** metric-line: the metric series surface (grouped numeric series).
 *  Points are metric captures, not runs — nothing to link (the
 *  metric-history surfaces own per-point navigation). */
export function metricLineOption(
  data: { series?: { group?: string; points?: { capturedAt: number; value?: number }[] }[] },
  ctx: ChartContext = {},
) {
  const series = data.series ?? []
  return {
    ...ANIM(),
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const },
    legend: legendBlock(
      series.length > 1 ? { top: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 } : undefined,
      ctx.display?.legend,
      tileBudget(ctx),
    ),
    xAxis: { type: 'time' as const, axisLabel: { hideOverlap: true } },
    yAxis: { type: 'value' as const },
    series: series.map((s) => ({
      name: s.group ?? '',
      type: 'line' as const,
      showSymbol: false,
      cursor: 'default' as const,
      ...SERIES_EMPHASIS,
      data: (s.points ?? []).map((p) => [p.capturedAt, p.value]),
    })),
  }
}

// ── run links: the chart-to-run click map (owner round 3, item 9) ─────────

/** one chart-to-run link: the id for the report route + the label for
 *  the screen-reader fallback list (run title, else the short-id form
 *  per the run-identity law; the full id rides the anchor's title) */
export interface WidgetRunLink {
  testrunId: string
  label: string
}

/** the runs a widget's chart plots, in x-axis order — the renderer's
 *  echarts-click index map AND the a11y fallback list's rows.
 *  verdict-trend and quality-stack carry one run per point (dataIndex
 *  IS the run index, every stacked series shares the axis); the
 *  verdict pie is one run's mix (a single link: any segment opens the
 *  run); the aggregate and metric families plot no run, and neither
 *  does a malformed/absent payload — an empty list renders no links
 *  and no pointer affordance. */
export function widgetRunLinks(type: Widget['type'], data: unknown): WidgetRunLink[] {
  const link = (p: unknown): WidgetRunLink | null => {
    const r = p as { testrunId?: unknown; title?: unknown }
    if (!r || typeof r.testrunId !== 'string' || !r.testrunId) return null
    return { testrunId: r.testrunId, label: typeof r.title === 'string' && r.title ? r.title : shortId('run', r.testrunId) }
  }
  if (type === 'verdict-trend' || type === 'quality-stack') {
    if (!Array.isArray(data)) return []
    return data.map(link).filter((l): l is WidgetRunLink => l !== null)
  }
  if (type === 'verdict-pie') {
    const l = link(data)
    return l ? [l] : []
  }
  return [] // counts-bar buckets are aggregates; metric-line captures and kpis are not run-point charts
}

/** kpi: a big number tile (no chart) */
export function kpiDisplay(k: KpiValue): { text: string; sub: string } {
  const text = k.unit === 'ratio' ? `${(k.value * 100).toFixed(1)}%` : String(Math.round(k.value))
  const sub = new Date(k.createdAt).toLocaleString()
  return { text, sub }
}

export const WIDGET_TYPES: { type: Widget['type']; label: string; hint: string }[] = [
  { type: 'verdict-trend', label: 'Verdict trend', hint: 'stacked status counts over recent runs' },
  { type: 'counts-bar', label: 'Counts bar', hint: 'run or result counts grouped by a key' },
  { type: 'verdict-pie', label: 'Verdict pie', hint: "the latest run's status mix" },
  { type: 'metric-line', label: 'Metric line', hint: 'a metric series over time' },
  { type: 'quality-stack', label: 'Quality stack', hint: 'known / new / flaky per run' },
  { type: 'kpi', label: 'KPI tile', hint: 'one vocabulary metric over the latest run' },
]

export const KPI_METRICS: { value: string; label: string }[] = [
  { value: 'pass_rate', label: 'pass rate' },
  { value: 'new_fails', label: 'new fails' },
  { value: 'known_fails', label: 'known fails' },
  { value: 'flaky', label: 'flaky' },
  { value: 'total', label: 'results' },
  { value: 'passed', label: 'passed' },
  { value: 'failed', label: 'failed' },
]
