/**
 * Dashboard chart plumbing (M5): the widget-data fetch (batched, ≤16,
 * ref-aligned) and the per-type ECharts option builders — NATIVE stacking
 * through the vendored echartsCore (Bar/Pie extended onto the frozen set,
 * no second charts dependency).
 *
 * Option builders are pure (widget + data → option) so the runtime renders
 * and tests assert without a live chart.
 */
import { api } from '@/api/client'
import { STATUS_PALETTE } from '@/styles/statusPalette'
import type {
  CountsBarData,
  KpiValue,
  LatestRun,
  QualityPoint,
  TrendPoint,
  Widget,
  WidgetDataResult,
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

// STATUS_PALETTE is the two-scheme status hex map keyed [scheme][status]
// (statusPalette.ts, sourced from @allurereport/web-components).
function palette(): Record<'light' | 'dark', Record<string, string>> {
  // SAFETY: the runtime shape matches this Record exactly — the cast only
  // widens the literal key union for lookups by status string.
  return STATUS_PALETTE as unknown as Record<'light' | 'dark', Record<string, string>>
}

// --- option builders --------------------------------------------------------

function statusColor(status: string): string {
  return palette()[theme()]?.[status] ?? '#999'
}

function runLabels(points: { title?: string; createdAt: number }[]): string[] {
  return points.map((p) => p.title || new Date(p.createdAt).toLocaleDateString())
}

/** verdict-trend: native stacked bars per status over runs */
export function verdictTrendOption(points: TrendPoint[]) {
  const labels = runLabels(points)
  return {
    animationDurationUpdate: 200,
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const, axisPointer: { type: 'shadow' as const } },
    legend: { top: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 },
    xAxis: { type: 'category' as const, data: labels, axisLabel: { hideOverlap: true } },
    yAxis: { type: 'value' as const },
    series: STACK_STATUSES.map((s) => ({
      name: s,
      type: 'bar' as const,
      stack: 'verdicts',
      itemStyle: { color: statusColor(s) },
      emphasis: { focus: 'series' as const },
      data: points.map((p) => p.counts?.[s] ?? 0),
    })),
  }
}

/** quality-stack: known/new/flaky per run */
export function qualityStackOption(points: QualityPoint[]) {
  const labels = runLabels(points)
  const fields = [
    { key: 'knownFails', name: 'known fails', color: statusColor('skipped') },
    { key: 'newFails', name: 'new fails', color: statusColor('failed') },
    { key: 'flaky', name: 'flaky', color: statusColor('unstable') },
  ] as const
  return {
    animationDurationUpdate: 200,
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const, axisPointer: { type: 'shadow' as const } },
    legend: { top: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 },
    xAxis: { type: 'category' as const, data: labels, axisLabel: { hideOverlap: true } },
    yAxis: { type: 'value' as const },
    series: fields.map((f) => ({
      name: f.name,
      type: 'bar' as const,
      stack: 'quality',
      itemStyle: { color: f.color },
      data: points.map((p) => p[f.key] ?? 0),
    })),
  }
}

/** verdict-pie: the latest run's status mix */
export function verdictPieOption(run: LatestRun) {
  const c = run.counts ?? ({} as LatestRun['counts'])
  return {
    animationDurationUpdate: 200,
    tooltip: { trigger: 'item' as const },
    legend: { bottom: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 },
    series: [
      {
        type: 'pie' as const,
        radius: ['45%', '72%'],
        center: ['50%', '44%'],
        itemStyle: { borderColor: 'transparent', borderWidth: 1 },
        label: { show: false },
        data: STACK_STATUSES.filter((s) => (c[s] ?? 0) > 0).map((s) => ({
          name: s,
          value: c[s],
          itemStyle: { color: statusColor(s) },
        })),
      },
    ],
  }
}

/** counts-bar: run or result counts by a registry key / label kind */
export function countsBarOption(data: CountsBarData) {
  const buckets = data.buckets ?? []
  const valueKey = data.source === 'results' ? 'results' : 'testRuns'
  return {
    animationDurationUpdate: 200,
    grid: { left: 8, right: 8, top: 8, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const, axisPointer: { type: 'shadow' as const } },
    xAxis: { type: 'category' as const, data: buckets.map((b) => b.key), axisLabel: { hideOverlap: true } },
    yAxis: { type: 'value' as const },
    series: [
      {
        type: 'bar' as const,
        itemStyle: { color: statusColor('unknown') },
        data: buckets.map((b) => (b[valueKey] ?? 0) as number),
      },
    ],
  }
}

/** metric-line: the metric series surface (grouped numeric series) */
export function metricLineOption(data: { series?: { group?: string; points?: { capturedAt: number; value?: number }[] }[] }) {
  const series = data.series ?? []
  return {
    animationDurationUpdate: 200,
    grid: { left: 8, right: 8, top: 24, bottom: 0, containLabel: true },
    tooltip: { trigger: 'axis' as const },
    legend: series.length > 1 ? { top: 0, icon: 'circle', itemWidth: 8, itemHeight: 8 } : undefined,
    xAxis: { type: 'time' as const },
    yAxis: { type: 'value' as const },
    series: series.map((s) => ({
      name: s.group ?? '',
      type: 'line' as const,
      showSymbol: false,
      data: (s.points ?? []).map((p) => [p.capturedAt, p.value]),
    })),
  }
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
