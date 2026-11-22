/**
 * The chart-def layer (add-metric-history slice 2): the stored chart-pref
 * option JSON is the PRESENTATION layer; this module injects the DATA the
 * series API returned and applies the render-sanitize pass.
 *
 * HARD REQUIREMENT (review F5, tasks 2.1): stored prefs are function-safe
 * (slice-1 charts.go validates a JSON-safe subset) but NOT HTML-safe —
 * metric names, dim values and group keys are user input, and ECharts
 * renders tooltips as HTML by default. The sanitize pass therefore:
 *
 *   1. forces tooltip.renderMode 'richText' — on EVERY tooltip in the
 *      option tree (top-level, per-series, axisPointer), the ONLY HTML
 *      sink in an ECharts option tree (functions cannot arrive via JSON,
 *      canvas text is inert), so user-controlled strings can never
 *      execute;
 *   2. strips angle brackets from every string WE inject from API data
 *      (series names, group keys, category values) — defense in depth for
 *      any future html-mode sink;
 *   3. re-runs the server's function-safety check at load (validation may
 *      have evolved since the write — a mismatched pref falls back to the
 *      auto-proposed default exactly like the server's Chart read does).
 *
 * compose() never puts a formatter STRING into an HTML context it does not
 * control; renderItem for state lanes is OUR runtime code (functions are
 * legal in the runtime option — the JSON-safety constraint governs STORED
 * prefs only).
 */
import type { SeriesGroup, SeriesPoint } from '@/api/types'
import { CATEGORICAL_PALETTE } from '@/styles/statusPalette'
import { activeChartScheme, chartAnim } from '@/lib/echartsCore'

/** the JSON-safe subset an option tree may carry after validation */
export type JsonSafe =
  | string
  | number
  | boolean
  | null
  | JsonSafe[]
  | { [key: string]: JsonSafe }

/** strings that could become code at render time — mirrors internal/metrics/charts.go. */
const EVALISH = /\bfunction\b|=>|eval\s*\(|new\s+function\b|javascript:|import\s*\(|require\s*\(/i
/** keys that would overwrite JS built-ins when spread into an option object. */
const UNSAFE_KEYS = /^(__proto__|constructor|prototype)$/

export class OptionUnsafeError extends Error {}

/**
 * sanitizeOption validates a STORED option at load (function-safe subset)
 * and returns the tooltip hardening. Throws OptionUnsafeError when the
 * stored doc no longer passes the subset check.
 */
export function sanitizeOption(stored: unknown): Record<string, unknown> {
  const walked = walk(stored, [])
  if (typeof walked !== 'object' || walked === null || Array.isArray(walked)) {
    throw new OptionUnsafeError('stored option must be a JSON object')
  }
  return hardenTooltip(walked as Record<string, unknown>)
}

function walk(v: unknown, path: string[]): JsonSafe {
  if (typeof v === 'string') {
    if (EVALISH.test(v)) {
      throw new OptionUnsafeError(`option string at ${path.join('.')} is not JSON-safe`)
    }
    return v
  }
  if (Array.isArray(v)) return v.map((el, i) => walk(el, [...path, String(i)]))
  if (typeof v === 'object' && v !== null) {
    const out: Record<string, JsonSafe> = {}
    for (const [k, val] of Object.entries(v)) {
      if (UNSAFE_KEYS.test(k)) {
        throw new OptionUnsafeError(`option key "${k}" is not allowed`)
      }
      out[k] = walk(val, [...path, k])
    }
    return out
  }
  if (typeof v === 'number' && !Number.isFinite(v)) {
    throw new OptionUnsafeError('non-finite numbers are not JSON-safe')
  }
  if (typeof v === 'boolean' || v === null) return v
  if (typeof v === 'number') return v
  if (v === undefined) return null
  throw new OptionUnsafeError(`unsupported option value at ${path.join('.')}`)
}

/**
 * The HTML-sink closure — DEEP (metric-s2 review F1): richText+confine is
 * forced on EVERY tooltip object the walk finds, not just the top-level
 * one. ECharts allows a per-series `tooltip` (and one nested under an
 * `axisPointer` block); resting on the two environment facts — (a) only
 * the registered feature subset can reach an HTML-mode sink, (b) our own
 * templates always emit richText — is no longer load-bearing: any stored
 * pref or future re-vendor that reintroduces a nested HTML tooltip is
 * hardened here anyway. Tooltips render as richText (canvas), never HTML,
 * and are confined to the chart box (embed iframes are small).
 *
 * Returns a rebuilt tree (input is not mutated); JSON-safe trees only —
 * sanitizeOption's walk guarantees that for stored prefs.
 */
export function hardenTooltip(option: Record<string, unknown>): Record<string, unknown> {
  // SAFETY: hardenAll round-trips the tree shape it is given — a JSON
  // object in yields a JSON object out, so the double assertion only
  // re-frames the same value between the public API and JsonSafe types.
  const out = hardenAll(option as unknown as JsonSafe) as unknown as Record<string, unknown>
  if (!out.tooltip) out.tooltip = { renderMode: 'richText', confine: true }
  return out
}

/** every object under a `tooltip` key — at ANY depth — comes back with
 *  renderMode/confine forced; non-object tooltip values are replaced. */
function hardenAll(node: JsonSafe): JsonSafe {
  if (Array.isArray(node)) return node.map(hardenAll)
  if (typeof node !== 'object' || node === null) return node
  const out: Record<string, JsonSafe> = {}
  for (const [k, v] of Object.entries(node)) {
    out[k] = k === 'tooltip' ? hardenedTooltip(v) : hardenAll(v)
  }
  return out
}

function hardenedTooltip(v: JsonSafe): Record<string, JsonSafe> {
  const t: Record<string, JsonSafe> =
    typeof v === 'object' && v !== null && !Array.isArray(v) ? { ...v } : {}
  t.renderMode = 'richText'
  t.confine = true
  return t
}

/** strips HTML-significant chars from strings injected from API data */
export function dataText(s: string): string {
  return s.replace(/[<>]/g, '')
}

/** Group normalization at the API boundary: Go marshals an empty points
 *  slice as null — every consumer downstream iterates points, so null
 *  becomes [] exactly once, here. */
export function normalizeGroups(groups: SeriesGroup[] | null | undefined): SeriesGroup[] {
  return (groups ?? []).map((g) => ({ group: g.group ?? '', points: g.points ?? [] }))
}

// --- composition ---------------------------------------------------------------

export interface ComposeInput {
  /** the effective (stored-or-default) option JSON from the chart API */
  base: unknown
  metric: { name: string; type: string; scalar: boolean; unit?: string }
  groups: SeriesGroup[]
}

/**
 * composeOption merges the presentation base with the queried data:
 *  - gauge (scalar number): latest value into the gauge's data slot;
 *  - state: custom-rendered timeline lanes (the "proper lanes" the
 *    default pref approximates as a stepped line);
 *  - everything else: one line series per group_by bucket, the base's
 *    first series entry as the per-series template (minus its data).
 */
export function composeOption(input: ComposeInput): Record<string, unknown> {
  const option = sanitizeOption(input.base)
  const name = dataText(input.metric.name)
  const groups = input.groups.length ? input.groups : [{ group: '', points: [] as SeriesPoint[] }]
  const baseSeries = Array.isArray(option.series) ? (option.series as unknown[]) : []
  const template =
    typeof baseSeries[0] === 'object' && baseSeries[0] !== null
      ? { ...(baseSeries[0] as Record<string, unknown>) }
      : {}
  delete template.encode
  delete template.data
  delete template.datasetIndex

  const kind = seriesKind(option, input.metric)
  // the §6.1 motion block rides EVERY composed option (S1b fix round,
  // review finding 4): gauges/lanes/lines keep ECharts' 1000ms default
  // without it and animate under reduced motion — MetricPlot re-spreads
  // the same values at its mount; the composed option is motion-correct
  // wherever it renders
  const withAnim = (o: Record<string, unknown>) => ({ ...o, ...chartAnim() })
  if (kind === 'gauge') {
    return withAnim(composeGauge(option, template, name, input.metric.unit, groups))
  }
  if (kind === 'state-lanes') {
    return withAnim(composeStateLanes(option, name, groups))
  }
  return withAnim(composeLines(option, template, name, groups, input.metric.type))
}

function seriesKind(
  option: Record<string, unknown>,
  metric: { type: string; scalar: boolean },
): 'gauge' | 'state-lanes' | 'lines' {
  const series = option.series
  if (
    Array.isArray(series) &&
    series.length === 1 &&
    typeof series[0] === 'object' &&
    series[0] !== null &&
    (series[0] as Record<string, unknown>).type === 'gauge'
  ) {
    return 'gauge'
  }
  // state renders as lanes when the stored option is still the default
  // line shape — a deliberate user override (another chart type) wins
  if (metric.type === 'state' && !hasExplicitChartType(option)) return 'state-lanes'
  return 'lines'
}

function hasExplicitChartType(option: Record<string, unknown>): boolean {
  const series = option.series
  if (!Array.isArray(series) || !series.length) return false
  // the auto-proposed defaults always carry exactly one template series;
  // a single series without a type is the default line shape
  if (series.length !== 1) return true
  const s = series[0] as Record<string, unknown> | undefined
  return typeof s === 'object' && s !== null && typeof s.type === 'string' && s.type !== 'line'
}

function composeGauge(
  option: Record<string, unknown>,
  template: Record<string, unknown>,
  name: string,
  unit: string | undefined,
  groups: SeriesGroup[],
): Record<string, unknown> {
  // latest value of the (single) series drives the gauge
  const points = groups.flatMap((g) => g.points)
  const numeric = points.filter((p) => typeof p.value === 'number')
  const latest = numeric.at(-1)
  const out = { ...option }
  // Axis scaling: the auto-proposed default carries no min/max, so
  // ECharts would pin any value above 100 against a 0–100 dial (a scalar
  // in ms is never ≤100). Scale to the observed magnitude UNLESS the
  // stored pref sets its own domain (user override wins).
  const tmpl = { ...template }
  const maxVal = latest?.value
  if (tmpl.max === undefined && typeof maxVal === 'number' && maxVal > 100) {
    const magnitude = Math.pow(10, Math.floor(Math.log10(maxVal)))
    tmpl.max = Math.ceil((maxVal * 1.2) / magnitude) * magnitude
  }
  out.series = [
    {
      ...tmpl,
      name,
      data: [{ value: latest?.value ?? 0, name }],
      ...(unit ? { unit } : {}),
    },
  ]
  return out
}

function composeLines(
  option: Record<string, unknown>,
  template: Record<string, unknown>,
  name: string,
  groups: SeriesGroup[],
  metricType: string,
): Record<string, unknown> {
  const out = { ...option }
  const categorical = metricType !== 'number'
  const categories = categorical ? distinctCategories(groups) : null

  // axes: time X (forced), value Y for numbers, category Y otherwise
  const xAxis = axisOf(option.xAxis) ?? {}
  out.xAxis = { ...xAxis, type: 'time' }
  const yAxis = axisOf(option.yAxis) ?? {}
  if (categorical) {
    out.yAxis = { ...yAxis, type: 'category', data: categories }
  } else {
    delete (yAxis as Record<string, unknown>).data
    out.yAxis = { type: 'value', ...yAxis }
  }

  const series = groups.map((g, i) => {
    const s: Record<string, unknown> = {
      ...template,
      type: 'line',
      name: dataText(g.group) || name,
      data: g.points.map((p) => [p.capturedAt, pointValue(p, categories)]),
      showSymbol: g.points.length <= 40,
    }
    if (i > 0) delete s.yAxisIndex // template axis binding is for series 0
    return s
  })
  out.series = series
  if (groups.length > 1) out.legend = legendOf(option)
  return withDataZoom(out, totalPoints(groups))
}
function pointValue(p: SeriesPoint, categories: string[] | null): number | string {
  if (categories === null) return p.value ?? 0
  // categorical maps by label (ECharts resolves category names on a
  // category axis); state encodes as the on/off lane label
  const label = p.valueStr ?? String(p.value ?? '')
  return categories.includes(label) ? label : dataText(label)
}

function distinctCategories(groups: SeriesGroup[]): string[] {
  const seen: string[] = []
  for (const g of groups) {
    for (const p of g.points) {
      const label = dataText(p.valueStr ?? String(p.value ?? ''))
      if (label && !seen.includes(label)) seen.push(label)
    }
  }
  return seen.sort()
}

function axisOf(v: unknown): Record<string, unknown> | null {
  if (typeof v === 'object' && v !== null && !Array.isArray(v)) {
    return v as Record<string, unknown>
  }
  if (Array.isArray(v)) {
    const first = v[0]
    if (typeof first === 'object' && first !== null) return first as Record<string, unknown>
  }
  return null
}

function legendOf(option: Record<string, unknown>): Record<string, unknown> {
  if (typeof option.legend === 'object' && option.legend !== null) {
    return option.legend as Record<string, unknown>
  }
  return { top: 0, type: 'scroll' }
}

function totalPoints(groups: SeriesGroup[]): number {
  return groups.reduce((n, g) => n + g.points.length, 0)
}

function withDataZoom(
  option: Record<string, unknown>,
  points: number,
): Record<string, unknown> {
  if (option.dataZoom !== undefined || points < 60) return option
  return {
    ...option,
    dataZoom: [{ type: 'inside' }, { type: 'slider', height: 16, bottom: 4 }],
  }
}

// --- state timeline lanes --------------------------------------------------------

/**
 * State lanes: one horizontal lane per group (ungrouped = two on/off
 * lanes), each state segment drawn as a rect from its capture time to
 * the next point (the last segment extends by the median gap — a state
 * holds until evidence says otherwise). renderItem is runtime code, not
 * stored-pref content (JSON prefs cannot carry it).
 */
export function composeStateLanes(
  option: Record<string, unknown>,
  name: string,
  groups: SeriesGroup[],
): Record<string, unknown> {
  const out = { ...option }
  const grouped = groups.length > 1 || (groups[0]?.group ?? '') !== ''
  const laneLabels = grouped ? groups.map((g) => dataText(g.group) || name) : ['on', 'off']

  const xAxis = axisOf(option.xAxis) ?? {}
  out.xAxis = { ...xAxis, type: 'time' }
  const yAxis = axisOf(option.yAxis) ?? {}
  out.yAxis = { ...yAxis, type: 'category', data: laneLabels, minInterval: 1 }

  const series = groups.map((g, gi) => {
    const pts = [...g.points].sort((a, b) => a.capturedAt - b.capturedAt)
    const gaps: number[] = []
    for (let i = 1; i < pts.length; i++) gaps.push(pts[i].capturedAt - pts[i - 1].capturedAt)
    const medianGap = gaps.length
      ? gaps.sort((a, b) => a - b)[Math.floor(gaps.length / 2)]
      : 60 * 60 * 1000
    const data = pts.map((p, i) => {
      const end = i + 1 < pts.length ? pts[i + 1].capturedAt : p.capturedAt + medianGap
      const lane = grouped ? gi : stateLane(p)
      return [p.capturedAt, lane, end, isOn(p) ? 1 : 0]
    })
    return {
      type: 'custom',
      name: grouped ? dataText(g.group) || name : name,
      renderItem: laneRenderer(laneColor(gi)),
      encode: { x: [0, 2], y: 1 },
      itemStyle: { borderWidth: 0 },
      data,
    }
  })
  out.series = series
  if (grouped) out.legend = legendOf(option)
  return withDataZoom(out, totalPoints(groups))
}

/** lane index for the ungrouped view: on=0, off=1 (matches ['on','off']) */
function stateLane(p: SeriesPoint): number {
  return isOn(p) ? 0 : 1
}

function isOn(p: SeriesPoint): boolean {
  const v = p.valueStr ?? String(p.value ?? '')
  return v === 'on' || v === 'true' || v === '1' || p.value === 1
}

/** lane accent colors — the declared CATEGORICAL ramp (fix-b2-tokens
 *  B2-05: the old hand-rolled teal/violet/amber/green/pink list was
 *  neither the package ramp nor DESIGN.md's; green/pink also sat a
 *  hair from the passed/unknown STATUS hues). Resolved per the ACTIVE
 *  scheme — canvas cannot resolve CSS vars. On-segments take the lane
 *  color, off-segments a fixed muted gray. */
const laneColor = (i: number): string =>
  CATEGORICAL_PALETTE[activeChartScheme()][i % CATEGORICAL_PALETTE[activeChartScheme()].length]

/** runtime renderItem factory (never serialized): one rect per state
 *  segment, colored in the closure — api.visual('color') is unusable
 *  without a visual mapping (the invisible-lanes bug). */
function laneRenderer(color: string) {
  // signature is (params, api) — the factory closure must keep BOTH params
  return function renderItem(
    _params: unknown,
    api: {
      coord: (dims: number[]) => number[]
      value: (idx: number) => number
    },
  ): { type: 'rect'; shape: Record<string, number>; style: { fill: string } } {
    const start = api.coord([api.value(0), api.value(1)])
    const end = api.coord([api.value(2), api.value(1)])
    const half = 5
    const on = api.value(3) === 1
    return {
      type: 'rect',
      shape: {
        x: start[0],
        y: start[1] - half,
        width: Math.max(end[0] - start[0], 2),
        height: half * 2,
      },
      style: { fill: on ? color : 'rgba(128,138,148,0.28)' },
    }
  }
}
