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
 *
 * THE FORMS (improve-dashboards design 3): every builder renders the
 * RESOLVED form ctx.form names (lib/chartForms.ts owns which forms a
 * family offers and which one resolves; absent = the family default,
 * the shape every earlier call relied on). Bars stack natively; lines,
 * steps and area give each series a distinct always-shown symbol (status
 * is never color-alone); 100% stacked normalises every x to 100;
 * horizontal bars swap the axes (long category labels read flat instead
 * of rotated). The table form is not an option: widgetTable() derives
 * the rows the renderer prints as a real <table>. Series carry STABLE
 * IDS so a switch morphs (UniversalTransition) instead of redrawing.
 *
 * THE GROUP AXIS UNDER LEVELS (design 1): buckets carrying `parts`
 * (two or more group_by levels) render a NESTED category axis — the
 * level-2 (and joined level-3) labels inside their level-1 band, the
 * bands in level 1's order, a 1px --color-border-subtle rule between
 * bands (a second category axis places each band's label at its centre;
 * its splitLine draws the rules). A counts bar takes level 2 as SERIES
 * (stacked, categorical hues); a grouped pie keeps one slice per bucket.
 * THE TWO TIERS NEVER SHARE A LINE (fix-dashboards-band-row, ruling
 * A1): on a vertical plot the band axis takes an `offset` equal to the
 * leaf labels' drawn extent below their axis line, at the rotation the
 * leaf axis RESOLVES (leafLabelExtent: the label margin plus one line
 * flat; plus the truncation cap's projection at 45 and 90), so the band
 * words print one label margin UNDER the leaf row; the grid's label
 * containment pays the row (the plot's bottom rises by it and nothing
 * leaves the canvas). The horizontal form keeps its band axis on the
 * right, beside the leaf labels, with no offset.
 */
import { api } from '@/api/client'
import { CHART_LANGUAGE, MOTION, SERIES_EMPHASIS, chartAnim, chartVar } from '@/lib/echartsCore'
import { shortId } from '@/lib/entityId'
import { EMPTY_VALUE, absTime, ratioPctTenth, relTime, runNameTail } from '@/lib/format'
import { isBucketData } from '@/lib/chartForms'
import { groupValueStatus } from '@/lib/groupDims'
import { pluralize } from '@/lib/plural'

import { CATEGORICAL_PALETTE, CHART_STATUS_PALETTE, STATUS_PALETTE, type Scheme, type StatusPalette } from '@/styles/statusPalette'
import type {
  ChartForm,
  CountBucket,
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
  /** the RESOLVED chart form (improve-dashboards design 3; the caller
   *  resolves it through lib/chartForms.ts). Absent = the family
   *  default — the shape every earlier call relied on. `table` never
   *  reaches a builder: the renderer prints widgetTable() instead. */
  form?: ChartForm
  /** the board grouping's level names, level 1 first (the table form's
   *  level columns read them — the same names the chips and the
   *  "grouped by" mark read) */
  levelLabels?: string[]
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

/** THE MORPH'S FLAG (fix-chart-hover-after-form-switch design 4, guard 2):
 *  the universal transition runs only at a NON-ZERO update duration —
 *  read per build, as ANIM() is. WHY: under reduced motion `MOTION.update`
 *  is 0 and the morph's `animateFrom` is one keyframe at time 0, already
 *  instant, so switching it off there drops no visible morph; and the
 *  path it opens is the defect's — `installUniversalTransition` admits an
 *  updated series into a transition batch only when the flag is set, and
 *  the batch's `animateElementStyles` (the one caller of `animateFrom({
 *  style: oldStyle })`) has no zero-duration guard: a one-keyframe colour
 *  track that starts from a fill unlike the datum's — one a hover's state
 *  transition rewrote in the engine's `rgba(...)` string form, or one an
 *  index-keyed hue shift replaced on an update — writes `rgba(0,0,0,NaN)`,
 *  a fill the canvas cannot parse, which it then paints in the colour
 *  before it. At the default motion (200ms) the flag stays true and the
 *  morph is the ruled one (improve-dashboards design 3). */
const MORPH = (): boolean => MOTION.update > 0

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
function stackTopData(
  columns: number[][],
  s: number,
  horizontal = false,
  colors?: (string | undefined)[],
): (number | { value: number; itemStyle: { borderRadius?: number[]; color?: string } })[] {
  const xCount = columns[0]?.length ?? 0
  const out: (number | { value: number; itemStyle: { borderRadius?: number[]; color?: string } })[] = []
  const r = CHART_LANGUAGE.barTopRadius
  // the radius belongs to the stack's OUTER edge: the top for vertical
  // bars, the far end for horizontal ones
  const radius = horizontal ? [0, r, r, 0] : [r, r, 0, 0]
  for (let i = 0; i < xCount; i++) {
    let top = -1
    for (let t = columns.length - 1; t >= 0; t--) {
      if ((columns[t]?.[i] ?? 0) > 0) {
        top = t
        break
      }
    }
    const value = columns[s]?.[i] ?? 0
    const color = colors?.[i]
    out.push(
      top === s
        ? { value, itemStyle: color ? { color, borderRadius: radius } : { borderRadius: radius } }
        : color
          ? { value, itemStyle: { color } }
          : value,
    )
  }
  return out
}

/** THE CHART-STATUS FILLS (improve-dashboards-2 design 4; the ruling of
 *  2026-11-22 re-opened): a status series paints its SCHEME's entry of
 *  CHART_STATUS_PALETTE — the map is keyed by scheme, each tuned as a
 *  mark on its own card (styles/statusPalette.ts: the four laws) — through
 *  the scheme the chart renders in (`scheme`, the builders' ctx input, so
 *  a theme flip recolors), else the active one (canvas cannot read CSS
 *  vars). unstable stays the chart amber in both. SAFETY: the map covers
 *  every status key the builders pass — the cast only widens the literal
 *  key union for lookups by status string. */
export function statusColor(status: string, scheme: Scheme = activeScheme()): string {
  return CHART_STATUS_PALETTE[scheme][status as keyof StatusPalette] ?? '#999'
}

/** the scheme a builder paints in: its context's, else the active one */
function schemeOf(ctx: ChartContext): Scheme {
  return ctx.scheme ?? activeScheme()
}

// ── the label's mark (improve-stacked-bars-axis-mark design 2) ─────────────

/** THE LABEL'S MARK: the house's status dot ON CANVAS — `TorStatusLabel`'s
 *  8px, the status TEXT hue of the scheme the chart renders in, never a
 *  chart fill (the fills are tuned as AREAS: on the light card passed's
 *  fill measures 1.28:1 where its text hue clears 5.95:1 — design 2), and
 *  `no-results` the house's HOLLOW RING (`.tor-status-dot.no-results`).
 *  A FILL IS AN AREA, A DOT IS A MARK: the ring's style carries its border
 *  and NO `backgroundColor` key — the engine doubles a bordered box's
 *  stroke when its style also has a fill ('transparent' counted), so a
 *  literal transparent fill would draw a 3px ring. THE PROBE pinned it
 *  first (dashboardCharts.spec.ts, the installed zrender 6.1.0). */
export const STATUS_MARK = 8
/** the gap between a label's mark and its word (the house's `--tor-space-1`) */
export const STATUS_MARK_GAP = 4
/** the rich style of a status word's mark (`{m_failed|}`); the engine's
 *  style names are letters, digits and underscores */
const MARK_STYLE = (status: string): string => `m_${status.replace(/[^a-zA-Z0-9_]/g, '_')}`
/** the rich style of the gap before the word (`{m_gap|}`) */
const MARK_GAP_STYLE = 'm_gap'

/** the status TEXT hue of the scheme: the live token first (`--color-status-<word>-text`,
 *  unstable `--tor-status-unstable-text`; read through chartVar as
 *  noValueColor reads the muted token), the status text map's hex the
 *  fallback — a host without the stylesheet (the unit pins'). The ONE
 *  chart-side reader of the text map: the label's dot. */
function statusTextHue(status: string, scheme: Scheme): string {
  const fallback = STATUS_PALETTE[scheme]
  if (status === 'unstable') return chartVar('--tor-status-unstable-text', fallback.unstable)
  return chartVar(`--color-status-${status}-text`, fallback[status as keyof StatusPalette] ?? '#999')
}

/** the mark's rich style for a status word: the solid dot (its fill the
 *  text hue, no stroke), or `no-results`' hollow ring (the muted token's
 *  1.5px stroke, NO `backgroundColor`) */
function markStyle(status: string, scheme: Scheme): Record<string, unknown> {
  const box = { width: STATUS_MARK, height: STATUS_MARK, borderRadius: STATUS_MARK / 2 }
  if (status === 'no-results') return { ...box, borderWidth: 1.5, borderColor: noValueColor() }
  return { ...box, backgroundColor: statusTextHue(status, scheme) }
}

/** the mark's rich styles for an axis: one per status word its labels
 *  wear, and the gap's */
function markRich(statuses: (string | null | undefined)[], scheme: Scheme): Record<string, Record<string, unknown>> {
  const rich: Record<string, Record<string, unknown>> = { [MARK_GAP_STYLE]: { width: STATUS_MARK_GAP } }
  for (const status of new Set(statuses.filter((s): s is string => !!s))) rich[MARK_STYLE(status)] = markStyle(status, scheme)
  return rich
}

/** a label wearing its mark: the printed word with the mark's token and the
 *  gap's inserted at `at` (the mark LEADS the label at 0) — a DRAWN shape,
 *  never a glyph (the house's law), and the word rides richSafe's law once
 *  the label is markup (a brace never opens a style) */
function markedLabel(status: string, label: string, at = 0): string {
  const cut = Math.max(0, Math.min(at, label.length))
  const mark = `{${MARK_STYLE(status)}|}{${MARK_GAP_STYLE}|}`
  return `${richSafe(label.slice(0, cut))}${mark}${richSafe(label.slice(cut))}`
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

/** THE LEAF LABELS' EXTENT (fix-dashboards-band-row, ruling A1): how far
 *  below their axis line the leaf labels reach as the leaf axis draws
 *  them — the label margin plus the label block's height at the RESOLVED
 *  rotation. The block is the truncation `width` × one line (`h`): flat,
 *  one line (`h`); at 45 degrees the box turned (`w · sin 45° + h · cos
 *  45°` = 101 at the 120 cap); at 90 the box on end (`w` = 128). `w` is
 *  the leaf label's truncation width, never a measured string: no
 *  printed leaf is wider, so the measure is an upper bound by
 *  construction (the cap's surplus at a rotated tier: about 7 px on the
 *  demo's refs). READ FROM THE LEAF BLOCK categoryAxisBlock builds (its
 *  `rotate` and `width`, through categoryAxisLabel), so the band axis
 *  and the leaf axis can never disagree: the compact tier's flat slot
 *  measures one line like the wide tier's. */
export const AXIS_LABEL_MARGIN = 8 // ECharts' axisLabel.margin default: the gap between an axis line and its labels
const AXIS_LABEL_LINE = 12 // the category label's line height (the chart theme's label size)

export function leafLabelExtent(leaf: Record<string, unknown>): number {
  const label = (leaf.axisLabel ?? {}) as { rotate?: number; width?: number }
  const rad = ((label.rotate ?? 0) * Math.PI) / 180
  const w = label.width ?? 120
  return Math.round(AXIS_LABEL_MARGIN + w * Math.abs(Math.sin(rad)) + AXIS_LABEL_LINE * Math.abs(Math.cos(rad)))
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
  /** plain axis data — tooltip-safe (no rich markup leaks into
   *  tooltips); the FULL titles under the neighbour law, so the axis
   *  tooltip names the run even when the label shows less (R4.2) */
  data: string[]
  /** what the axis labels show: `data`, or the text after the titles'
   *  common prefix when they share one longer than 12 characters */
  display: string[]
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

/** LABELS TELL NEIGHBOURS APART (improve-dashboards R4.2; THE OUTLIER
 *  GUARD since improve-dashboards-2 design 5, Q7): when the titles share
 *  a longest common prefix longer than 12 characters, a label is the
 *  text after it, a common suffix dropped too — both cuts at word
 *  boundaries: the prefix ends BEFORE its last whole word (so "…, run
 *  1/10 (series daily)" keeps its noun and reads "run 1/10"), the suffix
 *  begins at a word start. A cut that would empty any label keeps the
 *  titles; a prefix that is one token (no word boundary to cut at)
 *  keeps them too — a cut mid-word is never made.
 *
 *  THE GUARD: when the WHOLE set's common prefix is 12 characters or
 *  less, ONE title may be set aside — the one whose removal leaves the
 *  longest common prefix on the REST, when that exceeds 12 and the rest
 *  are two or more; the rest strip as above and the set-aside title
 *  keeps its whole title (truncated at the axis slot, whole in the
 *  tooltip). Before the guard one unlike title emptied the prefix of
 *  ten alike (DSH-9). Two unlike titles leave no single rest to strip:
 *  every title stays. A rest that cannot strip (no boundary, or a cut
 *  that would empty a label) keeps the titles too. */
export const NEIGHBOUR_PREFIX_MIN = 12

function commonPrefix(a: string, b: string): string {
  let i = 0
  while (i < a.length && i < b.length && a[i] === b[i]) i++
  return a.slice(0, i)
}

function commonSuffix(a: string, b: string): string {
  let i = 0
  while (i < a.length && i < b.length && a[a.length - 1 - i] === b[b.length - 1 - i]) i++
  return a.slice(a.length - i)
}

/** the neighbour law's labels beside its CUTS (improve-stacked-bars-axis-mark
 *  design 3): per title, the characters the law took off its head and off
 *  its tail (0 and 0 for a title kept whole). A label's mark is placed on
 *  the PRINTED word by this structure — never by a search of the text. */
interface NeighbourCuts {
  labels: string[]
  head: number[]
  tail: number[]
}

const keptWhole = (titles: string[]): NeighbourCuts => ({ labels: titles, head: titles.map(() => 0), tail: titles.map(() => 0) })

export function neighbourLabels(titles: string[]): string[] {
  return neighbourCuts(titles).labels
}

/** the neighbour law (the comment above) with its cuts: the SAME labels
 *  array when nothing changes */
function neighbourCuts(titles: string[]): NeighbourCuts {
  if (titles.length < 2 || titles.some((t) => !t)) return keptWhole(titles)
  if (wholePrefix(titles).length > NEIGHBOUR_PREFIX_MIN) return stripPrefix(titles)
  // THE OUTLIER GUARD: the whole set shares 12 characters or less — one
  // title may be the unlike one; the longest prefix the REST shares wins
  let aside = -1
  let restPrefix = ''
  for (let i = 0; i < titles.length; i++) {
    const rest = titles.filter((_, j) => j !== i)
    if (rest.length < 2) continue
    const p = wholePrefix(rest)
    if (p.length > NEIGHBOUR_PREFIX_MIN && p.length > restPrefix.length) {
      aside = i
      restPrefix = p
    }
  }
  if (aside === -1) return keptWhole(titles)
  const rest = titles.filter((_, j) => j !== aside)
  const stripped = stripPrefix(rest)
  if (stripped.labels === rest) return keptWhole(titles) // the rest could not strip: no label changes
  const out = [...titles]
  const { head, tail } = keptWhole(titles)
  stripped.labels.forEach((label, i) => {
    const at = i < aside ? i : i + 1
    out[at] = label
    head[at] = stripped.head[i]!
    tail[at] = stripped.tail[i]!
  })
  return { labels: out, head, tail } // the set-aside title keeps its whole title
}

/** the longest common prefix of the whole set */
function wholePrefix(titles: string[]): string {
  let prefix = titles[0]!
  for (const t of titles.slice(1)) prefix = commonPrefix(prefix, t)
  return prefix
}

/** the neighbour law on a set whose common prefix exceeds the minimum:
 *  the text after the prefix, a common suffix dropped, both at word
 *  boundaries; the SAME array when no cut can be made. The cuts ride
 *  along: the prefix's length off every head, the suffix's off every tail */
function stripPrefix(titles: string[]): NeighbourCuts {
  let prefix = titles[0]!
  for (const t of titles.slice(1)) prefix = commonPrefix(prefix, t)
  if (prefix.length <= NEIGHBOUR_PREFIX_MIN) return keptWhole(titles) // a short prefix keeps the title
  // the prefix ends before a whole word: cut at the start of its last word
  // THE CUT at a word boundary — or, for ONE-TOKEN labels (the UI
  // review's F5: the demo's run refs "huge-4000-20261203204444-r1" carry
  // no space), at the last separator inside the prefix (`-`, `_`, `/`,
  // `:`): the refs' differing tails then read ("20261203204444-r1")
  const core = prefix.trimEnd()
  let cut = core.lastIndexOf(' ') + 1
  if (cut === 0) cut = Math.max(core.lastIndexOf('-'), core.lastIndexOf('_'), core.lastIndexOf('/'), core.lastIndexOf(':')) + 1
  if (cut === 0) return keptWhole(titles) // no boundary of any kind to cut at
  const bodies = titles.map((t) => t.slice(cut))
  let suffix = bodies.reduce((acc, b) => commonSuffix(acc, b))
  if (suffix && !/^\s/.test(suffix)) {
    // the suffix begins at a WORD (a space only: a separator inside a
    // token is no boundary — "run 1/10 (series daily)" must keep its
    // "/10", the common suffix "/10 (series daily)" backs off to the
    // space)
    const at = suffix.search(/\s/)
    suffix = at === -1 ? '' : suffix.slice(at)
  }
  const labels = suffix ? bodies.map((b) => b.slice(0, b.length - suffix.length).trimEnd()) : bodies
  return labels.some((l) => !l) ? keptWhole(titles) : { labels, head: titles.map(() => cut), tail: titles.map(() => suffix.length) } // an empty remainder keeps the titles
}

/** name + date as two-line rich text (§6.4): a full title is long — the
 *  date gets its own muted row instead of an inline join. `data` is
 *  what the axis (and its tooltip) names; `shown` is the title row
 *  (the neighbour law may have stripped it) */
function nameRich(data: string[], shown: string[], dates: string[]): RunLabelRender {
  const byLabel = new Map<string, string>()
  data.forEach((t, i) => byLabel.set(t, `{t|${richSafe(shown[i] ?? t)}}\n{d|${dates[i]}}`))
  return {
    data,
    display: shown,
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
  // THE SAME RENDER FOR THE SAME INPUT (the run overview's pin: its wide
  // and compact tiers build the same trend twice and must stay
  // structurally equal): the neighbour law's formatter is a closure, and
  // a fresh closure per build would differ by reference under toEqual —
  // so an equal input returns the identical render, closure included.
  // THE THEME IS AN INPUT (the code review's F5): the name+date
  // composition resolves its two text colors at build, so a cached RICH
  // render is reused only while those colors hold — a theme flip rebuilds
  // it (a plain render depends on no color and is reused as is)
  const key = JSON.stringify([spec, points.map((p) => [p.title ?? '', p.createdAt, p.testrunId ?? '', p.buildOrder ?? null])])
  const hit = LABEL_CACHE.get(key)
  if (hit && (!hit.rich || sameColors(hit.rich))) return hit.render
  const out = runLabelsUncached(points, spec)
  const rich = out.rich ? richColors() : undefined
  if (LABEL_CACHE.size >= 64) LABEL_CACHE.clear()
  LABEL_CACHE.set(key, { render: out, rich })
  return out
}

interface CachedLabels {
  render: RunLabelRender
  /** the two text colors a rich render resolved at build; absent for a plain one */
  rich?: [string, string]
}

/** the last label renders by input (bounded: cleared at 64) */
const LABEL_CACHE = new Map<string, CachedLabels>()

/** the rich text colors the name+date composition resolves AT BUILD (the
 *  two vars nameRich reads — a theme flip changes them) */
function richColors(): [string, string] {
  return [chartVar('--color-text-secondary', '#46514f'), chartVar('--color-text-muted', '#5f6b6a')]
}

function sameColors(recorded: [string, string]): boolean {
  const now = richColors()
  return now[0] === recorded[0] && now[1] === recorded[1]
}

function runLabelsUncached(
  points: { title?: string; createdAt: number; testrunId?: string; buildOrder?: number }[],
  spec: RunLabelSpec | null,
): RunLabelRender {
  const titles = points.map((p) => p.title ?? '')
  const haveTitles = titles.some((t) => t !== '')
  const allIdentical = haveTitles && new Set(titles).size === 1
  const dates = dateLabel(points)
  const spansDays =
    points.length > 1 && new Set(points.map((p) => new Date(p.createdAt).toDateString())).size > 1

  if (!spec) {
    if (!haveTitles || allIdentical) return { data: dates, display: dates }
    // R4.2: the axis DATA stays the full titles (the tooltip names the
    // run); the label shows the text after their common prefix
    const data = points.map((p, i) => p.title || dates[i])
    const shown = neighbourLabels(data)
    if (spansDays) return nameRich(data, shown, dates)
    if (shown === data) return { data, display: data } // no redundant date row
    const byTitle = new Map(data.map((t, i) => [t, shown[i]!]))
    return { data, display: shown, formatter: (value: string) => byTitle.get(value) ?? value }
  }

  if (spec.identity === 'date') return { data: dates, display: dates }

  if (spec.identity === 'name') {
    const data = points.map((p, i) => p.title || dates[i])
    if (!spec.withDate) return { data, display: data }
    return nameRich(data, data, dates)
  }

  const identity = (p: (typeof points)[number], i: number) => identityLabel(spec.identity, p, dates[i])
  if (!spec.withDate) {
    const data = points.map(identity)
    return { data, display: data }
  }

  // short identity + date: ONE line, " · " join ("#25 · Nov 8",
  // "RUN-STV7QT7 · 14:02"); a one-day window drops the redundant day
  // and keeps the time
  const oneDay = new Set(points.map((p) => new Date(p.createdAt).toDateString())).size === 1
  const comboDates = oneDay ? points.map((p) => fmtTime.format(new Date(p.createdAt))) : dates
  const data = points.map((p, i) => `${identity(p, i)} · ${comboDates[i]}`)
  return { data, display: data }
}

/** THE LEGEND'S MARK (improve-dashboards-2 R3.3; the icon ladder's 12):
 *  every status legend's swatch is a 12px mark, `itemWidth` and
 *  `itemHeight` both — never an 8px dot (the review measured about 5 px
 *  drawn); the line forms keep their symbols in the same 12px box. */
export const LEGEND_MARK = 12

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
  if (mode === 'show') return natural ?? { top: 0, icon: 'circle', itemWidth: LEGEND_MARK, itemHeight: LEGEND_MARK }
  if (budget) return undefined
  return natural
}

// ── the forms (improve-dashboards design 3) ─────────────────────────────

/** the line forms' symbols, in series order (repeating beyond five — a
 *  metric family's groups): status is never color-alone in a line chart,
 *  so every series wears its own shape, always shown (failed triangle,
 *  broken diamond, passed circle, skipped rect, unknown pin) */
export const LINE_SYMBOLS = ['triangle', 'diamond', 'circle', 'rect', 'pin'] as const

/** THE NO VALUE GROUP (add-no-value-groups L3, L5, D5): the engine
 *  answers a run without a value at a level under the reserved key, the
 *  empty string. Every print of a level value reads it "no value" (the
 *  list's own word), in the muted text token, and its mark takes the muted
 *  neutral, never a scheme-keyed fill and never a status hue: membership
 *  is the label, never colour alone. */
const NO_VALUE_KEY = ''
const NO_VALUE_LABEL = 'no value'
const valueLabel = (v: string): string => (v === NO_VALUE_KEY ? NO_VALUE_LABEL : v)
const noValueColor = (): string => chartVar('--color-text-muted', '#596463')

/** THE SERIES' RAW KEY (fix-counts-bar-raw-key design 3): a stacked counts
 *  bar's series is the deeper levels' path, and its IDENTITY — the key its
 *  cells are summed under and the name the engine binds its id, its legend
 *  entry, the legend's toggle and the tooltip's line by — is the path's RAW
 *  values joined by NUL. WHY RAW: the model once keyed its columns, series
 *  and cells by the PRINTED label, and the reserved key and a genuine user
 *  value literally reading "no value" print alike: one column of 10 for
 *  1 + 9, one series of 5 for 1 + 4, the reserved runs unmuted (F-OP-5). WHY
 *  THIS SHAPE: the key must split back into its parts for the print, so it
 *  is reversible (no value carries a NUL — the house's own label separator
 *  ` · ` is a value's ordinary text), two paths never share it, and a
 *  ONE-PART path is keyed as the part itself (the standing pins read a
 *  one-level series' name as the bare value). */
const SERIES_KEY = '\u0000'
const seriesKey = (parts: readonly string[]): string => parts.join(SERIES_KEY)

/** THE SERIES' PRINT: the raw key split back into its parts, each printed
 *  through valueLabel (the reserved key reads "no value"), joined by the
 *  house's ` · ` — the ONE reader of a counts plot's series name (the
 *  legend's formatter and the tooltip's line share it): a reader meets the
 *  printed label alone, never the key. A one-part key prints as its part. */
const seriesLabel = (key: string): string => key.split(SERIES_KEY).map(valueLabel).join(' · ')

/** one plotted series of the generic model */
interface PlotSeries {
  /** the series' name AS THE ENGINE READS IT: the status word, the stack's
   *  word or the metric group for the other families; a COUNTS plot's
   *  deeper path as its RAW key (`seriesKey`, fix-counts-bar-raw-key) — the
   *  identity its `id` (seriesId), its legend entry, the legend's toggle and
   *  the tooltip's line bind by, so two series printing the same label stay
   *  two series. A reader meets the PRINTED label alone: the legend's
   *  formatter and the tooltip's line print the name through seriesLabel */
  name: string
  color: string
  values: number[]
  /** per-point colors (a status mix drawn as bars; under a stack the
   *  no value band's whole column takes the muted neutral through the
   *  same array, undefined = the series colour at that point); absent =
   *  the series color */
  colors?: (string | undefined)[]
}

/** a level-1 band over the leaf indexes [from, to) of the category axis */
interface PlotBand {
  /** the band's RAW level-1 value: the identity every pie surface keys
   *  by (the inner slice's name, the legend entry, the tooltip's
   *  fallback) — the label prints through valueLabel */
  key: string
  label: string
  from: number
  to: number
  /** the no value band: its label prints muted */
  noValue?: boolean
  /** the band word's status word (improve-stacked-bars-axis-mark design 3):
   *  the value at the verdict level when level 1 IS the verdict level and
   *  the band's own key is not the reserved one; absent = no mark */
  mark?: string
}

/** a label's mark as the axis prints it (improve-stacked-bars-axis-mark
 *  design 3): the status word its dot wears and the offset of the dot in
 *  the PRINTED label — beside the verdict's own part, or 0 where the
 *  neighbour law stripped that part (the mark leading the label) */
export interface LabelMark {
  status: string
  at: number
}

/** the model every cartesian form renders from */
interface PlotModel {
  /** the category axis' data — what the axis tooltip names */
  cats: string[]
  /** what the axis labels show (the neighbour law may strip them) */
  leafLabels: string[]
  /** the leaves whose label prints muted (the no value group), by index */
  muted?: boolean[]
  /** each leaf label's mark, by index (null = none): a `verdict` level's
   *  own value wears the house's status dot beside its word; absent when
   *  no leaf carries one */
  marks?: (LabelMark | null)[]
  series: PlotSeries[]
  /** the level-1 bands (two or more levels); null = a flat axis */
  bands: PlotBand[] | null
  /** the stack name when the series stack (run trends); '' = single series */
  stack: string
}

/** a built series, typed for the specs and the renderer (every field the
 *  builders set; ECharts reads the option as its own loose shape) */
export interface BuiltSeries {
  id: string
  name: string
  type: string
  cursor?: 'pointer' | 'default'
  universalTransition?: boolean
  stack?: string
  step?: string
  areaStyle?: unknown
  showSymbol?: boolean
  symbol?: string
  symbolSize?: number
  itemStyle?: { color?: string; borderRadius?: number[] }
  lineStyle?: unknown
  data: unknown[]
  markLine?: unknown
  emphasis?: unknown
  blur?: unknown
  radius?: unknown
  center?: unknown
  label?: unknown
}

/** a built option: the generic record plus its typed series list */
export interface BuiltOption extends Record<string, unknown> {
  series: BuiltSeries[]
}

/** STABLE SERIES IDS (design 3): the same logical series wears the same
 *  id in every form, so a switch morphs through UniversalTransition
 *  instead of redrawing */
const seriesId = (name: string): string => `s:${name}`

/** the y category axis' label room (horizontal bars): a measured share
 *  of the body width, clamped — each label owns a row, so nothing
 *  rotates; it truncates instead */
function sideLabelRoom(widthPx: number | undefined): number {
  if (!widthPx) return 140
  return Math.max(56, Math.min(180, Math.round(widthPx * 0.3)))
}

/** the no value leaves' label colour: the muted token there, the chart
 *  theme's axis colour (text-secondary) everywhere else */
function mutedLeafColor(m: PlotModel): Record<string, unknown> {
  const muted = m.muted
  if (!muted?.some(Boolean)) return {}
  const base = chartVar('--color-text-secondary', '#46514f')
  const quiet = noValueColor()
  return { color: (_v: unknown, i: number) => (muted[i] ? quiet : base) }
}

/** the category axis of a cartesian form: the vertical labels follow
 *  the 0/45/90 escalation and the compact law (the run-trend forms add
 *  their rich/formatter block); a y category axis (horizontal bars)
 *  never rotates and truncates in its measured room.
 *
 *  THE MARK (improve-stacked-bars-axis-mark design 7): a leaf whose model
 *  carries a mark composes the house's status dot before its word — a rich
 *  fragment with its own box and no glyph (the `nameRich` precedent on
 *  this block), the word still the model's bare string, the slot as wide
 *  as it was (a word gives up the mark's width at the most) and the mute
 *  (`mutedLeafColor`) untouched. A run render carries no status word and
 *  wins as before. */
function categoryAxisBlock(m: PlotModel, ctx: ChartContext, horizontal: boolean, run?: RunLabelRender): Record<string, unknown> {
  const marks = !run && m.marks?.some(Boolean) ? m.marks : undefined
  // the axis PRINTS the leaf labels (the neighbour law, band by band) —
  // the categories stay the bucket keys so the scale and the series
  // align; without a run render the labels reach the canvas through this
  // formatter alone (the fix round's re-check: the grouped axis printed
  // the raw keys, "huge-4000-202612…" ten times)
  const stripped = !run && m.leafLabels.some((l, i) => l !== m.cats[i])
  // THE MARK: one formatter over the whole axis (an unmarked leaf on a
  // marked axis prints its bare word through richSafe too — the axis is
  // markup now, and a brace in a value must never open a style)
  const rich = run?.rich ? run.rich : marks ? markRich(marks.map((mk) => mk?.status), schemeOf(ctx)) : undefined
  let formatter: ((v: string, i: number) => string) | undefined = run?.formatter
  if (!formatter && marks) {
    formatter = (v: string, i: number) => {
      const label = m.leafLabels[i] ?? v
      const mark = marks[i]
      return mark ? markedLabel(mark.status, label, mark.at) : richSafe(label)
    }
  }
  if (!formatter && stripped) formatter = (v: string, i: number) => m.leafLabels[i] ?? v
  const extra = { ...(rich ? { rich } : {}), ...(formatter ? { formatter } : {}), ...mutedLeafColor(m) }
  if (!horizontal) {
    const axisLabel = { ...categoryAxisLabel(run ? run.display : m.leafLabels, ctx.widthPx, ctx.display?.xLabels, tileBudget(ctx)), ...extra }
    // THE INTERVAL (improve-stacked-bars-axis-mark design 7, the overlap law
    // reads the DRAWN label): ECharts' `interval: 'auto'` estimates a label
    // from its formatter's output measured as PLAIN text — the mark's markup
    // would read four times the word's drawn width and hide every other
    // verdict label on the shipped tile. A marked axis takes every label as a
    // candidate (`interval: 0`; the ticks follow the labels' interval by
    // ECharts' own law) and leaves the thinning to `hideOverlap`, which
    // intersects the drawn rects — the first-and-last tier of the compact
    // law stands as it is
    return { type: 'category', data: m.cats, axisLabel: marks && (axisLabel as Record<string, unknown>).interval === 'auto' ? { ...axisLabel, interval: 0 } : axisLabel }
  }
  return {
    type: 'category',
    data: m.cats,
    inverse: true, // the first category on top, as the vertical form reads left to right
    axisTick: { show: false },
    axisLabel: { rotate: 0, width: sideLabelRoom(ctx.widthPx), overflow: 'truncate', interval: 0, hideOverlap: true, ...extra },
  }
}

/** THE NESTED AXIS (design 1): a second category axis with the leaf
 *  axis' own data (so its scale matches to the pixel) whose labels print
 *  each level-1 band's name at the band's centre leaf only — the band
 *  header UNDER its leaves (or beside them, on the horizontal form). */
function bandAxisBlock(m: PlotModel, ctx: ChartContext, horizontal: boolean, leaf: Record<string, unknown>): Record<string, unknown> | null {
  if (!m.bands?.length) return null
  const centers = new Map<number, string>()
  const quietBands = new Set<number>()
  // THE MARK (improve-stacked-bars-axis-mark design 1): a band whose level
  // is the verdict wears the house's dot before its word, at the band's
  // centre leaf; the word's weight and colors stay as they are
  const bandMarks = new Map<number, string>()
  for (const b of m.bands) {
    const at = b.from + Math.floor((b.to - b.from - 1) / 2)
    centers.set(at, b.label)
    if (b.noValue) quietBands.add(at)
    if (b.mark) bandMarks.set(at, b.mark)
  }
  const marked = bandMarks.size > 0
  const formatter = (_value: unknown, i: number) => {
    const label = centers.get(i)
    if (label === undefined) return ''
    const status = bandMarks.get(i)
    return status ? markedLabel(status, label) : marked ? richSafe(label) : label
  }
  const width = horizontal
    ? sideLabelRoom(ctx.widthPx)
    : Math.max(40, Math.min(200, Math.floor((ctx.widthPx ?? 600) / Math.max(m.cats.length, 1)) * 3))
  const common = {
    type: 'category' as const,
    data: m.cats,
    axisLine: { show: false },
    axisTick: { show: false },
    splitLine: bandRule(m),
    axisLabel: {
      interval: 0,
      formatter,
      ...(marked ? { rich: markRich([...bandMarks.values()], schemeOf(ctx)) } : {}),
      hideOverlap: true,
      overflow: 'truncate',
      rotate: 0,
      width,
      color: (_v: unknown, i: number) => (quietBands.has(i) ? noValueColor() : chartVar('--color-text-primary', '#15201f')),
      fontWeight: 600,
    },
  }
  // THE ROW LAW (ruling A1): ECharts lays a bottom axis on the grid's
  // bottom edge plus its `offset` and prints its labels one label margin
  // under that; at offset 0 both axes stood on one line and the band
  // word printed over its band's centre leaf. The band axis stands below
  // the leaf labels' drawn extent; the band rules do not move with it
  // (they ride the splitLine, drawn over the grid's rect — bandRule). The
  // horizontal form keeps its band axis on the right, beside the leaf
  // labels on the left: no offset there.
  return horizontal ? { ...common, inverse: true, position: 'right' } : { ...common, position: 'bottom', offset: leafLabelExtent(leaf) }
}

/** THE BAND RULES (design 1: "a 1px --color-border-subtle rule between
 *  bands"). They ride the BAND AXIS's own splitLine (the UI review's F4):
 *  a category axis draws its split lines on the band boundaries by
 *  construction, and the `interval` callback names the band starts alone.
 *  (A markLine at a raw ordinal landed mid-bar: ECharts reads a number on
 *  a category axis as a data value, a half band off the edge.) */
function bandRule(m: PlotModel): Record<string, unknown> {
  const starts = new Set((m.bands ?? []).filter((b) => b.from > 0).map((b) => b.from))
  return {
    show: starts.size > 0,
    // ECharts calls a category interval as (INDEX, label) —
    // axisTickLabelBuilder's categoryInterval(tickObj.value, tickLabel):
    // the index comes FIRST (the fix round's re-check: a (label, index)
    // reading matched nothing and no rule drew)
    interval: (i: number) => starts.has(i),
    // the rules sit BETWEEN bands: ECharts frames the plot's two edges
    // whatever the interval says, unless told not to
    showMinLine: false,
    showMaxLine: false,
    lineStyle: { color: chartVar('--color-border-subtle', '#e3e8e8'), width: 1, type: 'solid' },
  }
}

/** a share's text: the pie's expression, ONCE (one decimal, trailing zero
 *  dropped: "9.2%", "50%"), never `toFixed(1)` (the tables' "50.0%") */
function shareText(v: number): string {
  return `${Math.round(v * 10) / 10}%`
}

/** THE GROUPED COUNTS PLOT'S BOUND (the master's ruling on M1: the same bound as
 *  the pie's). A counts bar under a grouping lists its leaves as SERIES, and
 *  its natural legend — twelve names of about 200 px on the demo — wrapped
 *  into twelve rows over the bars. With a `measure` the plot takes its bound:
 *  the legend is ONE scroll row (`type: 'scroll'`, the metric chart's
 *  precedent), still through legendBlock, and the tooltip names what the row
 *  pages out — every series with a segment at the hovered category, its
 *  colour marker beside it and its count in the house grammar (a single-series
 *  plot names the count alone). richText and confined, the pie tooltip's
 *  shape: the names are data, and canvas text is no HTML sink. The default
 *  axis tooltip listed the zero segments too, unconfined, past the tile.
 *  UNDER `percent` the values are the shares (renderPlot normalises them):
 *  a line prints the share ("9.2%"), never the quotient as a count
 *  ("9.167 test runs"). The series' name prints through seriesLabel since
 *  fix-counts-bar-raw-key: a counts plot's series are named by their RAW
 *  key (design 4), and the reader meets the printed label alone. */
function plotTooltip(unit: string, percent = false): Record<string, unknown> {
  type P = { axisValueLabel?: string; seriesName?: string; value?: number | number[]; marker?: string }
  const value = (p: P): number => (Array.isArray(p.value) ? (p.value[0] ?? 0) : (p.value ?? 0))
  return {
    trigger: 'axis',
    renderMode: 'richText',
    confine: true,
    axisPointer: { type: 'shadow' },
    formatter: (params: P | P[]) => {
      const list = Array.isArray(params) ? params : [params]
      // stack order; a series with no segment on this bar has nothing to name
      const lines = list
        .filter((p) => value(p) !== 0)
        .map((p) => {
          const text = percent ? shareText(value(p)) : pluralize(value(p), unit)
          return list.length > 1 ? `${p.marker ?? ''}${seriesLabel(p.seriesName ?? '')}: ${text}` : `${p.marker ?? ''}${text}`
        })
      return [list[0]?.axisValueLabel ?? '', ...lines].join('\n')
    },
  }
}

/** THE GENERIC RENDER: every cartesian form of every family from one
 *  model. `links` = the categories are runs (pointer cursor; the
 *  renderer maps the click); `run` = the run-trend label render;
 *  `measure` = what the values count (a COUNTS plot): the legend bound and
 *  the built tooltip above. */
function renderPlot(
  m: PlotModel,
  form: ChartForm,
  ctx: ChartContext,
  opts: { links: boolean; run?: RunLabelRender; measure?: string },
): BuiltOption {
  const horizontal = form === 'horizontal-bars'
  const percent = form === 'percent'
  const lineForm = form === 'lines' || form === 'area' || form === 'steps'
  const budget = tileBudget(ctx)
  const n = m.cats.length

  // 100% stacked (design 3; Allure's percent mode): every x normalises
  // to 100 whatever its total
  const totals = Array.from({ length: n }, (_, i) => m.series.reduce((a, s) => a + (s.values[i] ?? 0), 0))
  const val = (s: PlotSeries, i: number): number => {
    const v = s.values[i] ?? 0
    return percent && totals[i] ? (v / totals[i]) * 100 : v
  }
  const columns = m.series.map((s) => Array.from({ length: n }, (_, i) => val(s, i)))

  const cat = categoryAxisBlock(m, ctx, horizontal, opts.run)
  const band = bandAxisBlock(m, ctx, horizontal, cat)
  const value = { type: 'value' as const, ...(percent ? { max: 100, axisLabel: { formatter: '{value}%' } } : {}) }
  const [xAxis, yAxis] = horizontal ? [value, band ? [cat, band] : cat] : [band ? [cat, band] : cat, value]

  const cursor = opts.links ? 'pointer' : 'default'
  const r = CHART_LANGUAGE.barTopRadius
  const radius = horizontal ? [0, r, r, 0] : [r, r, 0, 0]
  const series: BuiltSeries[] = m.series.map((s, i) => {
    const base = {
      id: seriesId(s.name),
      name: s.name,
      cursor: cursor as 'pointer' | 'default',
      // the morph only at a non-zero update duration (MORPH, above)
      universalTransition: MORPH(),
      ...SERIES_EMPHASIS,
    }
    const tail = {}
    if (lineForm) {
      return {
        ...base,
        ...tail,
        type: 'line',
        showSymbol: true,
        symbol: LINE_SYMBOLS[i % LINE_SYMBOLS.length],
        symbolSize: 6,
        step: form === 'steps' ? ('end' as const) : undefined,
        stack: form === 'area' ? `${m.stack || 'series'}-area` : undefined,
        areaStyle: form === 'area' ? { opacity: CHART_LANGUAGE.areaFillOpacity, color: s.color } : undefined,
        itemStyle: { color: s.color },
        lineStyle: { width: CHART_LANGUAGE.lineWidth, color: s.color },
        data: columns[i],
      } as BuiltSeries
    }
    const plain = s.colors
      ? columns[i].map((v, x) => ({ value: v, itemStyle: { color: s.colors?.[x], borderRadius: radius } }))
      : columns[i].map((v) => ({ value: v, itemStyle: { borderRadius: radius } }))
    return {
      ...base,
      ...tail,
      type: 'bar',
      stack: m.stack || undefined,
      itemStyle: { color: s.color },
      data: m.stack ? stackTopData(columns, i, horizontal, s.colors) : plain,
    } as BuiltSeries
  })

  // the legend: the line forms print each series' own symbol (status is
  // never color-alone, legend included); a single-series plot wears no
  // natural legend (the counts bar never had one — its one hue names
  // nothing); a forced display.legend='show' still wins. A COUNTS plot's
  // block is one scroll row (its bound, above) that NAMES ITS DATA
  // (fix-counts-bar-raw-key design 4): a counts plot's series are named by
  // their RAW key, and the vendored legend drops a duplicate NAME and
  // toggles by name — two series printing one label stay two entries, each
  // bound to its own series' colour, only under two raw names; the block
  // carries `data` of those names (an empty-named series reaches the legend
  // through data alone) and a formatter printing each through seriesLabel
  // (pieLegend's shape; scroll alone carries an empty-named entry — a plain
  // legend reads it as a line break). The other families' blocks are
  // untouched: their names are status words and metric names. At ONE series
  // there is no natural block, and legendBlock's forced 'show' would answer
  // its bare fallback (no data, no formatter: the key would print unsplit,
  // an empty name would draw no entry) — so the forced block of a counts
  // plot is composed HERE, the same shape; legendBlock itself stays as it is
  const bound = opts.measure ? { type: 'scroll' } : {}
  const names = m.series.map((s) => s.name)
  const print = opts.measure ? { formatter: (name: string) => seriesLabel(name) } : {}
  const counted = opts.measure ? { data: names, ...print } : {}
  const natural =
    m.series.length < 2
      ? undefined
      : lineForm
        ? { top: 0, ...bound, itemWidth: LEGEND_MARK, itemHeight: LEGEND_MARK, data: m.series.map((s, i) => ({ name: s.name, icon: LINE_SYMBOLS[i % LINE_SYMBOLS.length] })), ...print }
        : { top: 0, ...bound, icon: 'circle', itemWidth: LEGEND_MARK, itemHeight: LEGEND_MARK, ...counted }
  const legend = opts.measure && !natural && ctx.display?.legend === 'show' ? { top: 0, ...bound, icon: 'circle', itemWidth: LEGEND_MARK, itemHeight: LEGEND_MARK, ...counted } : natural
  return {
    ...ANIM(),
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    // the default axis tooltip prints the percent form's quotient raw
    // ("9.1666…"): its `valueFormatter` (read off the built axis model by
    // the vendored echarts' default markup; a function `formatter` bypasses
    // it) prints the share. RULING (hard rule 6): the oracle carries no
    // percent-form trend, ours prints the share alone, the pie's grammar
    tooltip: opts.measure
      ? plotTooltip(opts.measure, percent)
      : {
          trigger: 'axis' as const,
          axisPointer: { type: (lineForm ? 'line' : 'shadow') as 'line' | 'shadow' },
          ...(percent ? { valueFormatter: (v: unknown) => (typeof v === 'number' ? shareText(v) : String(v ?? '')) } : {}),
        },
    legend: legendBlock(legend, ctx.display?.legend, budget),
    xAxis,
    yAxis,
    series,
  }
}

/** THE PIE'S LEGEND AND TOOLTIP (the re-check's N2: a fifteen-row
 *  legend printed over the rings of a half tile). Both pie builders go
 *  through legendBlock like every line form: 'hide' drops the legend, the
 *  tile budget drops it in Auto (the tooltip then names every slice), a
 *  forced 'show' wins. The block is BOUNDED to one row: `type: 'scroll'`
 *  (the metric chart's precedent), so a pie of many slices pages its
 *  legend instead of wrapping it up across the rings. A regular legend
 *  reads a plain `''` entry as a LINE BREAK (only ScrollableLegendView
 *  disables that) — with slices keyed by the raw key the reserved `''`
 *  entry makes 'scroll' load-bearing, not a preference. Entries come in
 *  as RAW keys (the slice identity, never a printed label): the
 *  formatter prints each through valueLabel, and the reserved entry
 *  carries its own textStyle — the muted token (the swatch already
 *  mutes). The two-ring donut lists its BANDS' raw keys alone (level 1:
 *  the categorical hues the inner ring wears and every leaf shades); a
 *  leaf is named by the tooltip, under its band. */
function pieLegend(names: string[]): Record<string, unknown> {
  return {
    bottom: 0,
    type: 'scroll',
    icon: 'circle',
    itemWidth: LEGEND_MARK,
    itemHeight: LEGEND_MARK,
    formatter: (name: string) => valueLabel(name),
    data: names.map((name) => (name === NO_VALUE_KEY ? { name, textStyle: { color: noValueColor() } } : { name })),
  }
}

/** the pie's tooltip: a slice names its WHOLE path, its count and its share
 *  ("darwin › huge-4000-20261203204444-r1", "3 test runs · 12.5%"), a band its
 *  name alone; under the tile budget it is the legend's whole information.
 *  The count is the one count-line helper's ("1 test run", "7 test runs",
 *  `pluralize`) and the share carries the tables' one decimal. The default
 *  item tooltip headed every slice with the series id. richText and
 *  confined, the metricCharts hardening: the names are DATA (run refs, env
 *  values) and canvas text is no HTML sink. `unit` is the SINGULAR noun.
 *  The fallback heading prints through valueLabel: slices are named by
 *  their RAW key, and the reserved key is the empty string — its heading
 *  must read "no value", never print nothing. */
function pieTooltip(unit: string): Record<string, unknown> {
  return {
    trigger: 'item',
    renderMode: 'richText',
    confine: true,
    formatter: (p: { name?: string; value?: number | number[]; percent?: number; data?: { band?: string; leaf?: string } }) => {
      const d = p.data
      const path = d?.band && d.leaf ? `${d.band} › ${d.leaf}` : valueLabel(p.name ?? '')
      const value = Array.isArray(p.value) ? (p.value[0] ?? 0) : (p.value ?? 0)
      const share = typeof p.percent === 'number' ? ` · ${shareText(p.percent)}` : ''
      return `${path}\n${pluralize(value, unit)}${share}`
    },
  }
}

/** the pie form: one slice per item, its own color, a stable series id
 *  (the family's stack name) so the donut morphs into the bars. Slices
 *  are named by their RAW key; the reserved slice carries its own
 *  tooltip model — the item's option layers over the chart's and keeps
 *  the chart's formatter and renderMode, so the slice's WHOLE tooltip
 *  reads in the muted token (heading and count), the label law for
 *  every print of "no value". */
function pieOption(
  slices: { name: string; value: number; color: string; noValue?: boolean }[],
  opts: { cursor: 'pointer' | 'default'; id: string; unit: string },
  ctx: ChartContext = {},
): BuiltOption {
  return {
    ...ANIM(),
    tooltip: pieTooltip(opts.unit),
    legend: legendBlock(pieLegend(slices.map((s) => s.name)), ctx.display?.legend, tileBudget(ctx)),
    series: [
      {
        id: opts.id,
        name: opts.id,
        type: 'pie',
        cursor: opts.cursor,
        // the morph only at a non-zero update duration (MORPH, above)
        universalTransition: MORPH(),
        radius: ['45%', '72%'],
        center: ['50%', '44%'],
        itemStyle: { borderColor: 'transparent', borderWidth: 1 },
        label: { show: false },
        emphasis: { scale: true, scaleSize: 4 },
        blur: { itemStyle: { opacity: 0.55 } },
        data: slices.map((s) => ({
          name: s.name,
          value: s.value,
          itemStyle: { color: s.color },
          ...(s.noValue ? { tooltip: { textStyle: { color: noValueColor() } } } : {}),
        })),
      } as BuiltSeries,
    ],
  }
}

/** the buckets' levels: under `parts` (two or more levels) the leaves
 *  regroup by level-1 band in level 1's order (first appearance — the
 *  server answers by size, so a band's leaves may sit apart in that
 *  order) and the leaf label joins the deeper levels; a flat answer is
 *  its own category. The leaf labels obey the neighbour law within
 *  their band (R4.2). Each band carries its RAW level-1 key beside the
 *  label: the key is the identity the pie builders name slices and
 *  legend entries by, and [from, to) are bucketLeaves' OWN grouping, so
 *  the inner ring sums over that range — a bucket without `parts` stays
 *  in the band its key split into, never dropped into the reserved one.
 *
 *  THE MARK'S WORD (improve-stacked-bars-axis-mark design 3): `groupBy`
 *  names the level keys, level 1 first (as leafColors and leveledPieOption
 *  take it). Each leaf's own parts are the DEEPER levels (the band prints
 *  level 1), so `verdicts` carries, per leaf, the verdict level's own
 *  value among those parts and its range in the leaf's own label — null
 *  where no verdict level sits among them, where the leaf is the no value
 *  group's (the mute first) or where the value is no status word; a band
 *  wears the mark when level 1 IS the verdict level (`mark`). A flat
 *  answer's labels are level 1's own values. */
function bucketLeaves(buckets: CountBucket[], groupBy?: string): { cats: string[]; bands: PlotBand[] | null; ordered: CountBucket[]; muted: boolean[]; verdicts: (LeafStatus | null)[] } {
  const levels = levelKeys(groupBy)
  const leveled = buckets.some((b) => Array.isArray(b.parts) && b.parts.length >= 2)
  if (!leveled) {
    const cats = buckets.map((b) => valueLabel(b.key))
    return { cats, bands: null, ordered: buckets, muted: buckets.map((b) => pathNoValue([b.key])), verdicts: buckets.map((b) => leafStatus(levels.slice(0, 1), [b.key])) }
  }
  const parts = buckets.map((b) => (Array.isArray(b.parts) && b.parts.length >= 2 ? b.parts : b.key.split(' · ')))
  const deeper = levels.slice(1)
  const order: string[] = []
  for (const p of parts) if (!order.includes(p[0]!)) order.push(p[0]!)
  const ordered: CountBucket[] = []
  const cats: string[] = []
  const muted: boolean[] = []
  const verdicts: (LeafStatus | null)[] = []
  const bands: PlotBand[] = []
  for (const band of order) {
    const from = cats.length
    parts.forEach((p, i) => {
      if (p[0] !== band) return
      ordered.push(buckets[i]!)
      const own = p.slice(1)
      cats.push(own.map(valueLabel).join(' · '))
      // the leaf label prints the DEEPER levels: it mutes when its own text
      // prints "no value" at any of them (fix round 6: the last part alone
      // left "no value · b1" unmuted); the band's own label mutes by its key
      muted.push(pathNoValue(own))
      verdicts.push(leafStatus(deeper, own))
    })
    if (cats.length > from) {
      const mark = labelStatus(levels.slice(0, 1), [band])
      bands.push({ key: band, label: valueLabel(band), from, to: cats.length, ...(pathNoValue([band]) ? { noValue: true } : {}), ...(mark ? { mark } : {}) })
    }
  }
  return { cats, bands, ordered, muted, verdicts }
}

/** the leaf labels with the neighbour law applied inside each band, and
 *  each marked leaf's dot PLACED on its printed label (improve-stacked-
 *  bars-axis-mark design 3): beside the verdict's own part where the law
 *  left that part whole (the part's offset less the law's head cut),
 *  LEADING the label where the law stripped it — read off the law's own
 *  cuts, never off a search of the printed text. `marks` is absent when
 *  no leaf carries a mark. */
function leafLabels(cats: string[], bands: PlotBand[] | null, verdicts?: (LeafStatus | null)[]): { labels: string[]; marks?: (LabelMark | null)[] } {
  const place = (v: LeafStatus | null, label: string, head: number, tail: number): LabelMark | null =>
    v ? { status: v.status, at: head <= v.from && v.to <= label.length - tail ? v.from - head : 0 } : null
  const some = !!verdicts?.some(Boolean)
  if (!bands) {
    const cut = neighbourCuts(cats)
    return { labels: cut.labels, marks: some ? verdicts!.map((v, i) => place(v, cats[i]!, cut.head[i]!, cut.tail[i]!)) : undefined }
  }
  const labels = [...cats]
  const marks: (LabelMark | null)[] = verdicts ? verdicts.map(() => null) : []
  for (const b of bands) {
    const cut = neighbourCuts(cats.slice(b.from, b.to))
    cut.labels.forEach((l, i) => (labels[b.from + i] = l))
    if (some) cut.labels.forEach((_, i) => (marks[b.from + i] = place(verdicts![b.from + i]!, cats[b.from + i]!, cut.head[i]!, cut.tail[i]!)))
  }
  return { labels, marks: some ? marks : undefined }
}

/** verdict-trend: the run trend's forms over the time axis. Stacked bars
 *  (the default) are RUN LINKS (owner round 3, item 9: "In the dashboard
 *  and everywhere else where we have trends I want them linked to the
 *  actual test run"): every point carries its run's id, the renderer
 *  binds the echarts click to the run report route, and the cursor says
 *  so (pointer) — aggregates render cursor default instead, never a
 *  false affordance. Lines, area, steps, 100%, horizontal bars and the
 *  table keep the links (points and rows open the run). */
export function verdictTrendOption(points: TrendPoint[], ctx: ChartContext = {}) {
  const labels = runLabels(points, runLabelSelection(ctx.display))
  const scheme = schemeOf(ctx)
  return renderPlot(
    {
      cats: labels.data,
      leafLabels: labels.display,
      series: STACK_STATUSES.map((s) => ({ name: s, color: statusColor(s, scheme), values: points.map((p) => p.counts?.[s] ?? 0) })),
      bands: null,
      stack: 'verdicts',
    },
    ctx.form ?? 'bars',
    ctx,
    { links: true, run: labels },
  )
}

/** quality-stack's three columns and their fills, resolved in the scheme
 *  the chart renders in: known fails wear skipped's fill, new fails
 *  failed's, flaky the chart amber */
function qualityFields(scheme: Scheme) {
  return [
    { key: 'knownFails', name: 'known fails', color: statusColor('skipped', scheme) },
    { key: 'newFails', name: 'new fails', color: statusColor('failed', scheme) },
    { key: 'flaky', name: 'flaky', color: statusColor('unstable', scheme) },
  ] as const
}

/** quality-stack: known/new/flaky per run — a run-linked trend like
 *  verdict-trend (item 9): each x position is one run, clickable. */
export function qualityStackOption(points: QualityPoint[], ctx: ChartContext = {}) {
  const labels = runLabels(points, runLabelSelection(ctx.display))
  const scheme = schemeOf(ctx)
  return renderPlot(
    {
      cats: labels.data,
      leafLabels: labels.display,
      series: qualityFields(scheme).map((f) => ({ name: f.name, color: f.color, values: points.map((p) => p[f.key] ?? 0) })),
      bands: null,
      stack: 'quality',
    },
    ctx.form ?? 'bars',
    ctx,
    { links: true, run: labels },
  )
}

/** the grouped-mode detector (fix-dashboards-grouping B1): a
 *  grouped trend/stack/pie answers BUCKETS (the CountsBarData shape)
 *  while the per-run mode answers an array of points or a LatestRun —
 *  an object with a buckets array is the grouped wire shape, nothing
 *  else the widget family answers looks like it. */
export function isGroupedWidgetData(d: unknown): d is CountsBarData {
  return isBucketData(d)
}

/** grouped trend (fix-dashboards-grouping): the board dimension's
 *  buckets on the axis, the SAME stacked status columns summed per
 *  group — the time axis becomes the group axis ("verdicts by
 *  platform"). Buckets are aggregates over many runs: no run links,
 *  cursor default (the honest-affordance law). Under levels the axis
 *  nests (design 1): bands in level 1's order, the deeper labels inside
 *  their band. */
export function groupedTrendOption(data: CountsBarData, ctx: ChartContext = {}) {
  const { cats, bands, ordered, muted, verdicts } = bucketLeaves(data.buckets ?? [], data.groupBy)
  const { labels, marks } = leafLabels(cats, bands, verdicts)
  const scheme = schemeOf(ctx)
  return renderPlot(
    {
      cats,
      leafLabels: labels,
      marks,
      muted,
      series: STACK_STATUSES.map((s) => ({ name: s, color: statusColor(s, scheme), values: ordered.map((b) => b.counts?.[s] ?? 0) })),
      bands,
      stack: 'verdicts',
    },
    ctx.form ?? 'bars',
    ctx,
    { links: false },
  )
}

/** grouped quality-stack: known/new/flaky summed per group value —
 *  the same three-column stack, the group axis underneath. */
export function groupedQualityOption(data: CountsBarData, ctx: ChartContext = {}) {
  const { cats, bands, ordered, muted, verdicts } = bucketLeaves(data.buckets ?? [], data.groupBy)
  const { labels, marks } = leafLabels(cats, bands, verdicts)
  const scheme = schemeOf(ctx)
  return renderPlot(
    {
      cats,
      leafLabels: labels,
      marks,
      muted,
      series: qualityFields(scheme).map((f) => ({ name: f.name, color: f.color, values: ordered.map((b) => b.counts?.[f.key] ?? 0) })),
      bands,
      stack: 'quality',
    },
    ctx.form ?? 'bars',
    ctx,
    { links: false },
  )
}

/** grouped verdict-pie: one slice per group value, run counts — the
 *  pie of the same buckets a counts-bar would show. A `verdict` level's
 *  values ARE statuses (the re-check's O3): its slices paint through
 *  the scheme's chart-status law like the status stacks — failed never
 *  the categorical green, `no-results` the unknown hue; every other
 *  level keeps CATEGORICAL hues (the color-semantics law — never a
 *  status hue for non-status data). */
export function groupedPieOption(data: CountsBarData, ctx: ChartContext = {}) {
  const buckets = data.buckets ?? []
  const pal = categorical(ctx)
  const form = ctx.form ?? 'donut'
  if (form === 'horizontal-bars') {
    const { cats, bands, ordered, muted, verdicts } = bucketLeaves(buckets, data.groupBy)
    const { labels, marks } = leafLabels(cats, bands, verdicts)
    return renderPlot(
      { cats, leafLabels: labels, marks, muted, series: [{ name: 'test runs', color: pal[0]!, values: ordered.map((b) => b.testRuns ?? 0), colors: leafColors(ordered, pal[0]!, data.groupBy, schemeOf(ctx)) }], bands, stack: '' },
      form,
      ctx,
      { links: false },
    )
  }
  return leveledPieOption(buckets, (b) => b.testRuns ?? 0, ctx, { cursor: 'default', id: seriesId('test runs'), unit: 'test run', groupBy: data.groupBy })
}

/** O3 (the landed re-confirmation's older bug): a `verdict` LEVEL's
 *  values ARE statuses (the palette words, groupValueStatus), so a pie
 *  grouped by verdict paints them through the SCHEME'S status law
 *  (statusColor), never the categorical ramp, whose first hue is the
 *  brand green and landed "failed" on it whenever failed led the size
 *  order. A word the palette does not carry (no-results) rides the
 *  unknown hue; any other level keeps the categorical ramp. */
function levelHue(levelKey: string | undefined, value: string, fallback: string, scheme: Scheme): string {
  const status = groupValueStatus(levelKey, value)
  if (!status) return fallback
  return statusColor(status === 'no-results' ? 'unknown' : status, scheme)
}

/** THE LEVEL'S OWN VALUE (fix round 5, the spot check's F-SPOT-1 and
 *  F-SPOT-2): a mark that stands for a PATH of level values (a deeper
 *  level's series, a leaf, a ring's slice) routes through the status law
 *  by the value AT the verdict level among the path's own levels, wherever
 *  that level sits (first, middle or last), never by the levels' JOINED
 *  label: the label is no palette entry, so under three levels every
 *  series painted statusColor's fallback grey (the regression 7f68eb9b
 *  carried). `levels` and `values` are parallel: the keys the values
 *  belong to, one value per level. No verdict level among them, or no
 *  value at it: null, and pathHue answers the categorical fallback. */
const VERDICT_LEVEL = 'verdict'
/** the grouping's level keys, level 1 first */
const levelKeys = (groupBy?: string): string[] => (groupBy ?? '').split(',').map((k) => k.trim())
function pathStatus(levels: readonly string[], values: readonly string[]): string | null {
  const at = levels.indexOf(VERDICT_LEVEL)
  return at < 0 || at >= values.length ? null : groupValueStatus(VERDICT_LEVEL, values[at] ?? '')
}
function pathHue(levels: readonly string[], values: readonly string[], fallback: string, scheme: Scheme): string {
  const status = pathStatus(levels, values)
  return status ? levelHue(VERDICT_LEVEL, status, fallback, scheme) : fallback
}

/** A LABEL'S STATUS WORD (improve-stacked-bars-axis-mark design 3 and 4;
 *  beside pathStatus, the fill's route): the value at the verdict level
 *  among the label's OWN parts — THE LEVEL KEY DECIDES (the same words
 *  under a level that is not the verdict level are categorical data and
 *  wear nothing). Null without a verdict level among them; null when the
 *  path's own parts carry the reserved key at ANY level (THE MUTE FIRST:
 *  the no value group's label wears no status dot, even beside a verdict
 *  value — "no value · failed"); null for a value the house's dot does
 *  not carry (the status text map's words, and `no-results`). */
function labelStatus(levels: readonly string[], parts: readonly string[]): string | null {
  if (pathNoValue(parts)) return null
  const status = pathStatus(levels, parts)
  return status && statusVocabulary.has(status) ? status : null
}

/** the words the house's status dot knows: the status text map's (solid
 *  dots) and `no-results` (the hollow ring) */
const statusVocabulary = new Set<string>([...Object.keys(STATUS_PALETTE.light), 'no-results'])

/** a leaf's verdict part BEFORE the neighbour law: the status word its mark
 *  wears and the part's range [from, to) in the leaf's own label — where
 *  the dot goes once the law has run */
interface LeafStatus {
  status: string
  from: number
  to: number
}

function leafStatus(levels: readonly string[], parts: readonly string[]): LeafStatus | null {
  const status = labelStatus(levels, parts)
  if (!status) return null
  const at = levels.indexOf(VERDICT_LEVEL)
  const words = parts.map(valueLabel)
  const from = words.slice(0, at).join(' · ').length + (at > 0 ? 3 : 0)
  return { status, from, to: from + (words[at]?.length ?? 0) }
}

/** THE NO VALUE GROUP'S OWN LEVEL (fix round 6, the previous lane's R-1:
 *  the same regression class as F-SPOT-1): a mark or a label that stands
 *  for a PATH of level values belongs to the no value group when the
 *  reserved key sits in the path's OWN part at ANY level — the level the
 *  runs carry no value at, first, middle or last — never when the levels'
 *  JOINED label equals the reserved key. The joined test held at two
 *  levels (`''` is its own label) and failed at three: a run with no
 *  verdict (`verdict` is nullable) under `lifecycle,verdict,build` forms
 *  the series `" · b1"`, no reserved key and no palette entry either, and
 *  painted the ramp unmuted. `values` are the path's parts, one per level,
 *  RAW (never the printed label: a genuine user value "no value" is a
 *  value, R3) — the complement of pathStatus, which reads ONE named
 *  level's own part; this asks whether ANY level's own part is the key. */
function pathNoValue(values: readonly string[]): boolean {
  return values.includes(NO_VALUE_KEY)
}

/** THE GROUPED PIE'S TWO RINGS (design 1: level 2 splits "a grouped pie
 *  into an outer ring"; nested rings for the donut — the code review's
 *  F6): the inner ring is level 1, one slice per band in its categorical
 *  hue; the outer ring the leaves (level 2, level 3 joined) in shades of
 *  their band's hue, so a leaf reads as its band's child, never as an
 *  unrelated color. A slice that carries the verdict level (the band
 *  when the verdict is level 1; the leaf when it sits deeper, fix round 5)
 *  paints the scheme's status entry SOLID: the shades are the categorical
 *  bands' own, and a shaded status hue lands on another status's (failed
 *  at 0.66 measures 1.55:1 and 13 L* from broken on the light card, where
 *  the palette's law L-A holds 2.5:1 and 25 L*). A flat answer stays one
 *  ring, one slice per bucket. Both rings share the center; the outer
 *  keeps the family's series id (the morph partner of the bars). */
const RING_SHADES = [1, 0.66, 0.44, 0.3, 0.2] as const

function leveledPieOption(
  buckets: CountBucket[],
  valueOf: (b: CountBucket) => number,
  ctx: ChartContext,
  opts: { cursor: 'pointer' | 'default'; id: string; unit: string; groupBy?: string },
): BuiltOption {
  const pal = categorical(ctx)
  const scheme = schemeOf(ctx)
  // the grouping's level keys, level 1 first: every slice routes by the
  // verdict level's own value among them (pathHue, fix round 5)
  const levels = (opts.groupBy ?? '').split(',').map((k) => k.trim())
  const { bands, ordered } = bucketLeaves(buckets)
  if (!bands) {
    return pieOption(
      buckets.map((b, i) => ({
        name: b.key,
        value: valueOf(b),
        color: pathNoValue([b.key]) ? noValueColor() : pathHue(levels, [b.key], pal[i % pal.length]!, scheme),
        noValue: pathNoValue([b.key]),
      })),
      opts,
      ctx,
    )
  }
  const seen = new Map<number, number>()
  const outer = ordered.map((b, i) => {
    const p = b.parts && b.parts.length >= 2 ? b.parts : b.key.split(' · ')
    // the leaf's band index: the band whose range holds the leaf's own
    // index in `ordered` (bucketLeaves' grouping) — never a label lookup,
    // which two "no value"s would collide
    const found = bands.findIndex((band) => i >= band.from && i < band.to)
    const bi = found < 0 ? 0 : found
    const n = seen.get(bi) ?? 0
    seen.set(bi, n + 1)
    // a leaf carries its band and its own label beside its name: the
    // tooltip names the path (the legend lists the bands alone). The NAME
    // is the raw path (the identity); a leaf of the no value group (the
    // reserved key in its own part at ANY level, fix round 6: the band's
    // key alone left a no-verdict leaf in its band's shade) mutes its mark
    // SOLID and its whole tooltip — the muted token is one colour (D5),
    // never a shade of a band's hue. Its colour otherwise routes by the
    // verdict level's own value wherever it sits in the path; a status
    // entry paints SOLID, a categorical band's leaf in its shade (fix
    // round 5)
    const status = pathStatus(levels, p)
    const quiet = pathNoValue(p)
    return {
      name: b.key,
      value: valueOf(b),
      band: valueLabel(p[0] ?? ''),
      leaf: p.slice(1).map(valueLabel).join(' · '),
      itemStyle: { color: quiet ? noValueColor() : pathHue(levels, p, pal[bi % pal.length]!, scheme), opacity: status || quiet ? 1 : RING_SHADES[n % RING_SHADES.length]! },
      ...(quiet ? { tooltip: { textStyle: { color: noValueColor() } } } : {}),
    }
  })
  const inner = bands.map((b, i) => ({
    name: b.key,
    value: ordered.slice(b.from, b.to).reduce((a, x) => a + valueOf(x), 0),
    itemStyle: { color: b.noValue ? noValueColor() : pathHue(levels, [b.key], pal[i % pal.length]!, scheme) },
    ...(b.noValue ? { tooltip: { textStyle: { color: noValueColor() } } } : {}),
  }))
  const ring = (radius: [string, string], data: unknown[], id: string): BuiltSeries =>
    ({
      id,
      name: id,
      type: 'pie',
      cursor: opts.cursor,
      // the morph only at a non-zero update duration (MORPH, above)
      universalTransition: MORPH(),
      radius,
      center: ['50%', '44%'],
      itemStyle: { borderColor: 'transparent', borderWidth: 1 },
      label: { show: false },
      emphasis: { scale: true, scaleSize: 4 },
      blur: { itemStyle: { opacity: 0.55 } },
      data,
    }) as BuiltSeries
  return {
    ...ANIM(),
    tooltip: pieTooltip(opts.unit),
    legend: legendBlock(pieLegend(bands.map((b) => b.key)), ctx.display?.legend, tileBudget(ctx)),
    series: [ring(['52%', '74%'], outer, opts.id), ring(['32%', '48%'], inner, `${opts.id}:bands`)],
  }
}

/** verdict-pie: the latest run's status mix. Not a trend, but it
 *  plots ONE run's data — the whole chart links to that run's report
 *  (any segment opens it; the renderer maps single-link charts to
 *  link 0 regardless of dataIndex). Horizontal bars draw the same mix
 *  as one bar per status, each in its status hue. */
export function verdictPieOption(run: LatestRun, ctx: ChartContext = {}) {
  const c = run.counts ?? ({} as LatestRun['counts'])
  const form = ctx.form ?? 'donut'
  const scheme = schemeOf(ctx)
  if (form === 'horizontal-bars') {
    return renderPlot(
      {
        cats: [...STACK_STATUSES],
        leafLabels: [...STACK_STATUSES],
        series: [{ name: 'results', color: statusColor('passed', scheme), values: STACK_STATUSES.map((s) => c[s] ?? 0), colors: STACK_STATUSES.map((s) => statusColor(s, scheme)) }],
        bands: null,
        stack: '',
      },
      form,
      ctx,
      { links: false },
    )
  }
  return pieOption(
    STACK_STATUSES.filter((s) => (c[s] ?? 0) > 0).map((s) => ({ name: s, value: c[s] ?? 0, color: statusColor(s, scheme) })),
    { cursor: 'pointer', id: seriesId('verdicts'), unit: 'result' },
    ctx,
  )
}

/** a flat series' per-point colours: the no value bucket's mark takes the
 *  muted neutral (D5) — a leaf of the no value group at any of its own
 *  levels, by its own parts (fix round 6) — every other point the series
 *  colour, or, where a verdict level's value sits on the point's path, the
 *  scheme's status entry for it (O3-B; fix round 5: by the level's OWN
 *  value, at any depth) */
function leafColors(ordered: CountBucket[], color: string, groupBy?: string, scheme?: Scheme): string[] | undefined {
  const levels = (groupBy ?? '').split(',').map((k) => k.trim())
  const banded = ordered.some((b) => Array.isArray(b.parts) && b.parts.length >= 2)
  // O3-B: a verdict level's values ARE statuses: each bar routes through
  // pathHue (the scheme's status law, by the verdict level's OWN value at
  // any depth of its path), every other level keeps `color`
  const hueOf = (b: CountBucket): string => {
    // the no value group at ANY level of the point's own path (fix round 6:
    // the joined key alone left a no-verdict leaf in the series colour)
    const path = banded ? (b.parts ?? b.key.split(' · ')) : [b.key]
    if (pathNoValue(path)) return noValueColor()
    if (!scheme) return color
    return pathHue(levels, path, color, scheme)
  }
  const out = ordered.map(hueOf)
  return out.some((c) => c !== color) ? out : undefined
}

/** the counts bar's model: flat, one series; under levels (parts) level
 *  1 is the category and level 2 (level 3 joined) the SERIES — stacked
 *  bars in categorical hues (design 1); a series that carries the verdict
 *  level among its own (the deeper ones) in its status hue (O3-B; fix
 *  round 5: by the value AT that level, never by the joined name). The no
 *  value band's whole column takes the muted neutral at every level, and
 *  a series of the no value group at any of its own levels mutes too (fix
 *  round 6: by its own parts, never the joined name;
 *  add-no-value-groups: the mark law is unconditional — this builder
 *  stacks CATEGORICAL hues, so its band mutes; a stacked-STATUS form keeps
 *  its hues and carries the group through the muted label, R2's reading).
 *  THE LABEL'S MARK (improve-stacked-bars-axis-mark design 1): the axis
 *  labels are level 1's own values (the flat answer's keys, or the RAW
 *  level-1 values under levels), so each wears the house's dot when the
 *  grouping's FIRST key is the verdict level and the value is a status
 *  word — the no value band's label never (the mute first)
 *  THE IDENTITY IS RAW (fix-counts-bar-raw-key design 3): a column is its
 *  raw level-1 value, a series its raw deeper path (seriesKey) and a cell
 *  the two, so the reserved key and a genuine value literally reading "no
 *  value" are two columns, two series and two cells (F-OP-5: the printed
 *  label merged them, their counts summed, the reserved runs unmuted); the
 *  printed labels ride beside as the display alone — the axis data and the
 *  leaf labels, duplicates kept (two columns may print alike: the ordinal
 *  scale takes the axis data as given) — and the engine's order is kept
 *  (the reserved group last, as the server orders it). */
function countsModel(data: CountsBarData, ctx: ChartContext): PlotModel {
  const valueKey = data.source === 'results' ? 'results' : 'testRuns'
  const buckets = data.buckets ?? []
  const levels = levelKeys(data.groupBy)
  const { cats, bands, ordered, muted, verdicts } = bucketLeaves(buckets, data.groupBy)
  if (!bands) {
    const { labels, marks } = leafLabels(cats, null, verdicts)
    const color = categorical(ctx)[0]!
    return { cats, leafLabels: labels, marks, muted, series: [{ name: valueKey === 'results' ? 'results' : 'test runs', color, values: ordered.map((b) => b[valueKey] ?? 0), colors: leafColors(ordered, color, data.groupBy, schemeOf(ctx)) }], bands: null, stack: '' }
  }
  // level 1 = the category, the deeper levels = the series. THE KEYS ARE
  // RAW: `level1` the raw level-1 values (first appearance each) with their
  // printed labels beside (`printed`: the axis data and the leaf labels,
  // duplicates kept), and each series' raw deeper path (`names`, the
  // series' engine name) with its own level values beside (`parts2`): the
  // status law and the mute route by those parts, never the name
  const pal = categorical(ctx)
  const seriesLevels = (data.groupBy ?? '').split(',').map((k) => k.trim()).slice(1)
  const level1: string[] = []
  const printed: string[] = []
  const names: string[] = []
  const parts2: string[][] = []
  const cells = new Map<string, number>()
  for (const b of ordered) {
    const p = b.parts ?? b.key.split(' · ')
    const rawC = p[0]!
    if (!level1.includes(rawC)) {
      level1.push(rawC)
      printed.push(valueLabel(rawC))
    }
    const own = p.slice(1)
    const s = seriesKey(own)
    if (!names.includes(s)) {
      names.push(s)
      parts2.push(own)
    }
    const k = `${rawC}\u0000${s}`
    cells.set(k, (cells.get(k) ?? 0) + (b[valueKey] ?? 0))
  }
  // the no-value detection reads the RAW reserved key, never the printed
  // label (R3): a genuine user value "no value" stays unmuted, in the
  // engine's order
  const bandMuted = level1.map((r) => pathNoValue([r]))
  const bandColors = bandMuted.some(Boolean) ? bandMuted.map((m) => (m ? noValueColor() : undefined)) : undefined
  const { labels, marks } = leafLabels(printed, null, level1.map((r) => leafStatus(levels.slice(0, 1), [r])))
  return {
    cats: printed,
    leafLabels: labels,
    marks,
    muted: bandMuted,
    series: names.map((s, i) => ({ name: s, color: pathNoValue(parts2[i] ?? []) ? noValueColor() : pathHue(seriesLevels, parts2[i] ?? [], pal[i % pal.length]!, schemeOf(ctx)), values: level1.map((c) => cells.get(`${c}\u0000${s}`) ?? 0), colors: bandColors })),
    bands: null,
    stack: 'counts',
  }
}

/** counts-bar: run or result counts by a registry key / label kind.
 *  Bars (the default), horizontal bars, a donut of the same buckets, or
 *  the table. Buckets are AGGREGATES over many runs — no one run to
 *  open, so nothing is clickable and the cursor stays default (item 9's
 *  honest-affordance half). */
export function countsBarOption(data: CountsBarData, ctx: ChartContext = {}) {
  const form = ctx.form ?? 'bars'
  if (form === 'donut') {
    const buckets = data.buckets ?? []
    const valueKey = data.source === 'results' ? 'results' : 'testRuns'
    return leveledPieOption(buckets, (b) => b[valueKey] ?? 0, ctx, { cursor: 'default', id: seriesId(valueKey === 'results' ? 'results' : 'test runs'), unit: valueKey === 'results' ? 'result' : 'test run', groupBy: data.groupBy })
  }
  // the bars of the same buckets take the pie's bound: one legend row and
  // the built, confined tooltip (the master's ruling on M1)
  const measure = data.source === 'results' ? 'result' : 'test run'
  return renderPlot(countsModel(data, ctx), form, ctx, { links: false, measure })
}

/** metric-line: the metric series surface (grouped numeric series) on
 *  a TIME axis — lines (the default), steps, bars, area, or the table.
 *  Points are metric captures, not runs — nothing to link (the
 *  metric-history surfaces own per-point navigation). */
export function metricLineOption(
  data: { series?: { group?: string; points?: { capturedAt: number; value?: number }[] }[] },
  ctx: ChartContext = {},
): BuiltOption {
  const series = data.series ?? []
  const form = ctx.form ?? 'lines'
  const lineForm = form === 'lines' || form === 'steps' || form === 'area'
  return {
    ...ANIM(),
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const },
    legend: legendBlock(
      series.length > 1
        ? { top: 0, itemWidth: 12, itemHeight: 8, data: series.map((s, i) => ({ name: s.group ?? '', ...(lineForm ? { icon: LINE_SYMBOLS[i % LINE_SYMBOLS.length] } : {}) })) }
        : undefined,
      ctx.display?.legend,
      tileBudget(ctx),
    ),
    xAxis: { type: 'time' as const, axisLabel: { hideOverlap: true } },
    yAxis: { type: 'value' as const },
    series: series.map((s, i): BuiltSeries => ({
      id: seriesId(s.group ?? ''),
      name: s.group ?? '',
      type: form === 'bars' ? ('bar' as const) : ('line' as const),
      showSymbol: lineForm,
      symbol: LINE_SYMBOLS[i % LINE_SYMBOLS.length],
      symbolSize: 6,
      step: form === 'steps' ? ('end' as const) : undefined,
      stack: form === 'area' ? 'metric-area' : undefined,
      areaStyle: form === 'area' ? { opacity: CHART_LANGUAGE.areaFillOpacity } : undefined,
      cursor: 'default' as const,
      // the morph only at a non-zero update duration (MORPH, above)
      universalTransition: MORPH(),
      ...SERIES_EMPHASIS,
      data: (s.points ?? []).map((p) => [p.capturedAt, p.value]),
    })),
  }
}

/** the active scheme (canvas cannot read CSS vars) */
function activeScheme(): 'light' | 'dark' {
  return document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light'
}

/** the categorical palette of the context's (or the active) scheme */
function categorical(ctx: ChartContext): string[] {
  return CATEGORICAL_PALETTE[schemeOf(ctx)]
}

// ── the table form (design 3) ────────────────────────────────────────────

/** one column of the table form; `keep` = the three columns a phone
 *  (below 640) keeps: the key, the total, the rate */
export interface WidgetTableColumn {
  key: string
  label: string
  keep?: boolean
}

/** one row: the cells in column order; a run-trend row links its run */
export interface WidgetTableRow {
  cells: string[]
  testrunId?: string
  /** the first cell's title (the run's full id — the ULID display law;
   *  the compact key's whole path under levels) */
  cellTitle?: string
  /** the cells that print muted: the no value group's key cell
   *  (add-no-value-groups L5; the renderer reads it) */
  mutedCells?: number[]
  /** per LEVEL cell (the leading cells, one per grouping level; the one
   *  compact key): the palette word a `verdict` level's value prints
   *  through — TorStatusLabel's dot and lowercase word, never a plain
   *  value — null where the cell is text (improve-dashboards-2 R6.4).
   *  Absent when no level is a verdict. */
  statuses?: (string | null)[]
  /** the first cell's second, muted line (improve-dashboards-2 R6.5): on
   *  the compact table, the levels ABOVE a last-level value that appears
   *  on more than one row, joined " › "; absent when the value is unique */
  cellSub?: string
  /** the second line's PARTS (improve-stacked-bars-axis-mark design 5), in
   *  order: each level above the key with its own level's status word — a
   *  `verdict` level's value (the house's dot before its muted word), null
   *  where the part is text. THE SECOND LINE IS ITS OWN LABEL (design 4):
   *  it stands for the levels above the key alone, so a verdict part keeps
   *  its word beside a muted key cell (the key's own value the reserved
   *  key), and a reserved part among THOSE levels mutes the line whole (no
   *  part wears a word). Absent when no part carries a word. */
  cellSubParts?: { label: string; status: string | null }[]
}

export interface WidgetTableModel {
  columns: WidgetTableColumn[]
  rows: WidgetTableRow[]
}

const isBuckets = (d: unknown): d is CountsBarData => isBucketData(d)
const pct = (num: number, den: number): string => (den ? `${((num / den) * 100).toFixed(1)}%` : EMPTY_VALUE)
/** a pass rate's cell: one decimal, ROUNDED DOWN (openspec
 *  fix-pass-rate-rounding): "100.0%" only when every test passed */
const passCell = (passed: number, total: number): string => (total ? `${ratioPctTenth(passed / total)}%` : EMPTY_VALUE)
const num = (v: number | undefined): string => String(v ?? 0)

/** widgetTable: the TABLE form's rows for one widget's answer — a real
 *  table the renderer prints (a <th scope> per header; status columns
 *  carry the status word, never color alone). One column per grouping
 *  level; below 640 the renderer keeps the key, the total and the rate.
 *  A `verdict` level's cells print through the status anatomy (R6.4:
 *  `statuses` on the row); the compact key of a repeating last-level
 *  value names its parents on a second line (R6.5: `cellSub`).
 *  Null for a family without a table (the KPI) or a malformed answer. */
export function widgetTable(type: Widget['type'], data: unknown, ctx: ChartContext = {}): WidgetTableModel | null {
  switch (type) {
    case 'verdict-trend': {
      // under a board grouping the answer is BUCKETS (the group axis
      // offers the Table form — the code review's F2: a null here was a
      // blank widget)
      if (isBuckets(data)) return bucketTable(data, ctx, 'verdict')
      if (!Array.isArray(data)) return null
      return {
        columns: [
          { key: 'run', label: 'Run', keep: true },
          ...STACK_STATUSES.map((s) => ({ key: s, label: s })),
          { key: 'total', label: 'Total', keep: true },
          { key: 'rate', label: 'Pass rate', keep: true },
        ],
        rows: data.map((p) => {
          const c = p.counts ?? {}
          return {
            cells: [runReference(p), ...STACK_STATUSES.map((s) => num(c[s])), num(c.total), passCell(c.passed ?? 0, c.total ?? 0)],
            testrunId: p.testrunId,
            cellTitle: p.testrunId,
          }
        }),
      }
    }
    case 'quality-stack': {
      if (isBuckets(data)) return bucketTable(data, ctx, 'quality')
      if (!Array.isArray(data)) return null
      return {
        columns: [
          { key: 'run', label: 'Run', keep: true },
          { key: 'knownFails', label: 'known fails' },
          { key: 'newFails', label: 'new fails' },
          { key: 'flaky', label: 'flaky' },
          { key: 'total', label: 'Total', keep: true },
          { key: 'rate', label: 'New fail rate', keep: true },
        ],
        rows: data.map((p) => {
          const total = (p.knownFails ?? 0) + (p.newFails ?? 0) + (p.flaky ?? 0)
          return {
            cells: [runReference(p), num(p.knownFails), num(p.newFails), num(p.flaky), num(total), pct(p.newFails ?? 0, total)],
            testrunId: p.testrunId,
            cellTitle: p.testrunId,
          }
        }),
      }
    }
    case 'verdict-pie': {
      if (isBuckets(data)) return bucketTable(data, ctx)
      const run = data as LatestRun
      if (!run || typeof run !== 'object' || !run.counts) return null
      const c = run.counts
      return {
        columns: [
          { key: 'run', label: 'Run', keep: true },
          ...STACK_STATUSES.map((s) => ({ key: s, label: s })),
          { key: 'total', label: 'Total', keep: true },
          { key: 'rate', label: 'Pass rate', keep: true },
        ],
        rows: [
          {
            cells: [runReference(run), ...STACK_STATUSES.map((s) => num(c[s])), num(c.total), passCell(c.passed ?? 0, c.total ?? 0)],
            testrunId: run.testrunId,
            cellTitle: run.testrunId,
          },
        ],
      }
    }
    case 'counts-bar':
      return isBuckets(data) ? bucketTable(data, ctx) : null
    case 'metric-line': {
      const series = (data as { series?: { group?: string; points?: { capturedAt: number; value?: number }[] }[] })?.series ?? []
      if (!series.length) return null
      const stamps = [...new Set(series.flatMap((s) => (s.points ?? []).map((p) => p.capturedAt)))].sort((a, b) => a - b)
      const at = (s: (typeof series)[number], t: number): string => {
        const hit = (s.points ?? []).find((p) => p.capturedAt === t)
        return hit ? String(hit.value ?? EMPTY_VALUE) : EMPTY_VALUE
      }
      // R4.3's house absolute time (never a second time grammar — the
      // code review's F13)
      return {
        columns: [
          { key: 'time', label: 'Captured', keep: true },
          ...series.map((s, i) => ({ key: `s${i}`, label: s.group || `series ${i + 1}`, keep: i === 0 })),
        ],
        rows: stamps.map((t) => ({ cells: [absTime(t), ...series.map((s) => at(s, t))] })),
      }
    }
    default:
      return null
  }
}

/** the buckets' table: one column per grouping level (the groupBy
 *  keys), the value, and the row's share of the whole */
function bucketTable(
  data: CountsBarData,
  ctx: ChartContext = {},
  kind: 'counts' | 'verdict' | 'quality' = 'counts',
): WidgetTableModel | null {
  const buckets = data.buckets ?? []
  if (!buckets.length) return null
  const valueKey = data.source === 'results' ? 'results' : 'testRuns'
  const keys = (data.groupBy ?? '').split(',').map((k) => k.trim()).filter(Boolean)
  // the level columns read the dimension LABELS the chips and the
  // "grouped by" mark read (ctx.levelLabels, the board's grouping names —
  // the code review's F13), the raw keys when none were handed in
  const levelName = (i: number): string => ctx.levelLabels?.[i] || keys[i] || `level ${i + 1}`
  const leveled = buckets.some((b) => Array.isArray(b.parts) && b.parts.length >= 2)
  // THE COMPACT TIER'S KEY (the re-check's N3): below 640 the table keeps
  // three columns, the key, the total and the rate, and under levels the
  // key is the LAST level, the one that tells the rows apart (level 1
  // alone read "darwin" on twelve rows that differed in nothing visible);
  // the whole path rides the key cell's title
  const width = leveled ? (buckets[0]!.parts ?? []).length : 1
  const compactKey = !!ctx.compact && leveled
  const levelCols: WidgetTableColumn[] = leveled
    ? compactKey
      ? [{ key: `l${width - 1}`, label: levelName(width - 1), keep: true }]
      : (buckets[0]!.parts ?? []).map((_, i) => ({ key: `l${i}`, label: levelName(i), keep: i === 0 }))
    : [{ key: 'key', label: levelName(0) === `level 1` ? 'group' : levelName(0), keep: true }]
  const count = (b: CountBucket): number => b[valueKey] ?? 0
  const partsOf = (b: CountBucket): string[] => (leveled ? (b.parts ?? b.key.split(' · ')) : [b.key])
  const keyCellsOf = (b: CountBucket): string[] => {
    const parts = partsOf(b).map(valueLabel)
    return compactKey ? [parts[parts.length - 1] ?? valueLabel(b.key)] : parts
  }
  /** the key cells that are the no value group (muted, never colour alone: the cell reads "no value") */
  const mutedOf = (b: CountBucket): { mutedCells?: number[] } => {
    const raw = compactKey ? [partsOf(b)[partsOf(b).length - 1] ?? b.key] : partsOf(b)
    const cells = raw.flatMap((v, i) => (v === NO_VALUE_KEY ? [i] : []))
    return cells.length ? { mutedCells: cells } : {}
  }
  // THE STATUS-VALUED LEVEL (R6.4): a verdict level's cell carries its
  // palette word for the renderer's status anatomy; every other level's
  // is text. The compact key is the LAST level, so it answers the last key.
  const levelStatus = (i: number, value: string | undefined): string | null => groupValueStatus(keys[i], value)
  const statusesOf = (b: CountBucket): (string | null)[] | undefined => {
    const parts = partsOf(b)
    const out = compactKey ? [levelStatus(width - 1, parts[parts.length - 1])] : parts.map((v, i) => levelStatus(i, v))
    return out.some((w) => w !== null) ? out : undefined
  }
  // THE COMPACT KEY'S PARENT LINE (R6.5, deferred 12): a last-level value
  // on more than one row ("failed" under every platform) carries the
  // levels above it, joined " › "; a unique one carries none
  const lastCounts = new Map<string, number>()
  if (compactKey) {
    for (const b of buckets) {
      const last = partsOf(b).at(-1) ?? b.key
      lastCounts.set(last, (lastCounts.get(last) ?? 0) + 1)
    }
  }
  const keySub = (b: CountBucket): { cellSub?: string; cellSubParts?: { label: string; status: string | null }[] } => {
    if (!compactKey) return {}
    const parts = partsOf(b)
    if ((lastCounts.get(parts.at(-1) ?? b.key) ?? 0) <= 1) return {}
    const above = parts.slice(0, -1)
    // each part's status word from ITS OWN level among the levels above the
    // key (design 5); a reserved part among them mutes the line whole (design 4)
    const quiet = pathNoValue(above)
    const cellSubParts = above.map((v, i) => ({ label: valueLabel(v), status: quiet ? null : labelStatus([keys[i] ?? ''], [v]) }))
    return { cellSub: above.map(valueLabel).join(' › '), ...(cellSubParts.some((p) => p.status) ? { cellSubParts } : {}) }
  }
  /** the key cell's extras: the compact key's whole path in its title
   *  (no key at the wide tiers: a row's title stays the caller's to
   *  set), its parent line when the value repeats (with its parts' status
   *  words), its status word when the level is a verdict */
  const keyTitle = (b: CountBucket): Pick<WidgetTableRow, 'cellTitle' | 'cellSub' | 'cellSubParts' | 'statuses'> => {
    const title = compactKey ? partsOf(b).map(valueLabel).join(' › ') : ''
    return { ...(title ? { cellTitle: title } : {}), ...keySub(b), ...(statusesOf(b) ? { statuses: statusesOf(b) } : {}) }
  }
  if (kind === 'verdict' || kind === 'quality') {
    // a grouped run trend / quality stack as a table: one row per
    // bucket, the reconciled counters, the run count, the group's rate
    const quality = kind === 'quality'
    const valueCols: WidgetTableColumn[] = quality
      ? [{ key: 'knownFails', label: 'known fails' }, { key: 'newFails', label: 'new fails' }, { key: 'flaky', label: 'flaky' }]
      : STACK_STATUSES.map((s) => ({ key: s, label: s }))
    const rateLabel = quality ? 'New fail rate' : 'Pass rate'
    return {
      columns: [...levelCols, ...valueCols, { key: 'value', label: 'Test runs', keep: true }, { key: 'rate', label: rateLabel, keep: true }],
      rows: buckets.map((b) => {
        const c = b.counts ?? ({} as NonNullable<CountBucket['counts']>)
        const cells = quality
          ? [num(c.knownFails), num(c.newFails), num(c.flaky)]
          : STACK_STATUSES.map((s) => num(c[s]))
        const rate = quality
          ? pct(c.newFails ?? 0, (c.knownFails ?? 0) + (c.newFails ?? 0) + (c.flaky ?? 0))
          : passCell(c.passed ?? 0, c.total ?? 0)
        return { cells: [...keyCellsOf(b), ...cells, num(count(b)), rate], ...keyTitle(b), ...mutedOf(b) }
      }),
    }
  }
  const trend = valueKey === 'testRuns' && buckets.some((b) => b.counts && b.counts.total > 0)
  const sum = buckets.reduce((a, b) => a + count(b), 0)
  return {
    columns: [
      ...levelCols,
      ...(trend ? STACK_STATUSES.map((s) => ({ key: s, label: s })) : []),
      { key: 'value', label: valueKey === 'results' ? 'Results' : 'Test runs', keep: true },
      { key: 'share', label: 'Share', keep: true },
    ],
    rows: buckets.map((b) => {
      return {
        cells: [
          ...keyCellsOf(b),
          ...(trend ? STACK_STATUSES.map((s) => num(b.counts?.[s])) : []),
          num(count(b)),
          pct(count(b), sum),
        ],
        ...keyTitle(b),
        ...mutedOf(b),
      }
    }),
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

/** THE RUN REFERENCE (the list row's own grammar, TestRunTable's
 *  testrunRef; opus's G3): the external ref, else the title, else the
 *  RUN- short id (the ULID display law; the full id rides the title) */
export function runReference(r: { externalRef?: unknown; title?: unknown; testrunId?: unknown }): string {
  if (typeof r.externalRef === 'string' && r.externalRef) return r.externalRef
  if (typeof r.title === 'string' && r.title) return r.title
  return typeof r.testrunId === 'string' && r.testrunId ? shortId('run', r.testrunId) : ''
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
    const r = p as { testrunId?: unknown; title?: unknown; externalRef?: unknown }
    if (!r || typeof r.testrunId !== 'string' || !r.testrunId) return null
    return { testrunId: r.testrunId, label: runReference(r) }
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

/** kpi: a big number tile (no chart). THE AS-OF LINE (improve-dashboards-2
 *  R7.1, which reverses improve-dashboards R4.3 with its why): the scope
 *  and the RELATIVE time in the copy law's grammar — "Latest run · 10h
 *  ago" (every KPI metric is the latest run's; five identical absolute
 *  stamps on one board were noise, and the relative form is the house
 *  grammar) — never a bare toLocaleString(); the house absolute time
 *  (absTime — "Dec 03, 2026, 09:10 PM", the STARTED column's grammar)
 *  rides the line's title. With no run behind the value (createdAt 0)
 *  the line is empty and carries no title. The count prints through
 *  toLocaleString() ("4,000"); a ratio keeps one decimal and its percent
 *  sign, rounded down (the only ratio is the pass rate). */
export function kpiDisplay(k: KpiValue): { text: string; sub: string; title: string } {
  const text = k.unit === 'ratio' ? `${ratioPctTenth(k.value)}%` : Math.round(k.value).toLocaleString()
  if (!k.createdAt) return { text, sub: '', title: '' }
  return { text, sub: `Latest run · ${relTime(k.createdAt)}`, title: absTime(k.createdAt) }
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
