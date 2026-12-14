/**
 * dashboardDisplay spec (U1, fix-first round): the DISPLAY preferences
 * (doc v2 §3.4 — widget.display) actually CHANGE the built chart
 * option. The severed pipe was the review's user-law bug #1: the
 * renderer never passed display into the builders, so every override
 * silently ran in Auto. These tests pin the full pipe — builder-level
 * AND through the mounted WidgetRenderer (the option the chart gets).
 */
import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div that RECORDS its option
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, required: false, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return {
    VChart: VChartStub,
    REGISTERED: [],
    CHART_TEXT_STYLE: { fontFamily: 'test-font' },
    useChartTheme,
    chartVar: (_name: string, fallback: string) => fallback,
    // MOTION (add-design-system S1b): the §6.1 token-table literals
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } },
  }
})

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { spaceId: 'general', project: 'demo' }, query: {}, name: 'board' }),
  useRouter: () => ({ replace: vi.fn(), push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const WidgetRenderer = (await import('@/components/dashboards/WidgetRenderer.vue')).default
const { VChart } = await import('@/lib/echartsCore')
const {
  categoryAxisLabel,
  countsBarOption,
  metricLineOption,
  runLabels,
  verdictTrendOption,
} = await import('@/lib/dashboardCharts')
import type { TrendPoint, Widget, WidgetDataResult } from '@/api/types'

const POINTS: TrendPoint[] = [
  { testrunId: 'r1', title: 'Nightly #1', createdAt: new Date('2026-11-01T10:00:00Z').getTime(), counts: { passed: 5, failed: 1, broken: 0, skipped: 0, unknown: 0, flaky: 0, knownFails: 0, newFails: 0, total: 6 } },
  { testrunId: 'r2', title: 'Nightly #2', createdAt: new Date('2026-11-02T10:00:00Z').getTime(), counts: { passed: 6, failed: 0, broken: 0, skipped: 0, unknown: 0, flaky: 0, knownFails: 0, newFails: 0, total: 6 } },
]

describe('the builder-level display overrides (U1)', () => {
  it('xLabels vertical FORCES rotate 90 where auto would stay flat', () => {
    // two short labels on a wide chart: auto = 0
    expect(categoryAxisLabel(['a', 'b'], 1200)).toMatchObject({ rotate: 0 })
    // the display override wins over auto
    expect(categoryAxisLabel(['a', 'b'], 1200, 'vertical')).toMatchObject({ rotate: 90 })
    expect(categoryAxisLabel(['a', 'b'], 1200, 'angled')).toMatchObject({ rotate: 45 })
    expect(categoryAxisLabel(['a', 'b'], 1200, 'horizontal')).toMatchObject({ rotate: 0 })
    // auto escalates by width when no override is set (11-char labels
    // on a 100px body: need 170px ≤ 2.2×100 → angled 45)
    expect(categoryAxisLabel(['alonglabel1', 'alonglabel2'], 100, 'auto')).toMatchObject({ rotate: 45 })
  })

  it('runLabel title+date forces the two-line rich render where auto would show title', () => {
    // both points share a day → auto resolves to title; the override forces title+date
    const sameDay = [
      { title: 'N1', createdAt: new Date('2026-11-01T10:00:00Z').getTime() },
      { title: 'N2', createdAt: new Date('2026-11-01T11:00:00Z').getTime() },
    ]
    expect(runLabels(sameDay).rich).toBeUndefined() // auto → title (no rich)
    const forced = runLabels(sameDay, 'title+date')
    expect(forced.rich).toBeTruthy()
    expect(forced.rich!.t).toBeTruthy()
    expect(forced.rich!.d).toBeTruthy()
    expect(runLabels(sameDay, 'date').data[0]).not.toContain('N1') // date-only
  })

  it('legend hide drops it, show forces it (even where the builder would not add one)', () => {
    const trend = verdictTrendOption(POINTS, { display: { legend: 'hide' } }) as { legend?: unknown }
    expect(trend.legend).toBeUndefined()
    const shown = verdictTrendOption(POINTS, { display: { legend: 'show' } }) as { legend?: unknown }
    expect(shown.legend).toBeTruthy()
    // metric-line with ONE series has no natural legend; show forces it
    const one = metricLineOption({ series: [{ group: 'a', points: [{ capturedAt: 1, value: 2 }] }] }, { display: { legend: 'hide' } }) as { legend?: unknown }
    expect(one.legend).toBeUndefined()
    const forced = metricLineOption({ series: [{ group: 'a', points: [{ capturedAt: 1, value: 2 }] }] }, { display: { legend: 'show' } }) as { legend?: unknown }
    expect(forced.legend).toBeTruthy()
  })

  it('counts-bar x-labels read the override', () => {
    const data = {
      source: 'runs' as const,
      groupBy: 'verdict',
      buckets: [{ key: 'failed', testRuns: 3, counts: { passed: 0, failed: 3, broken: 0, skipped: 0, unknown: 0, flaky: 0, knownFails: 0, newFails: 0, total: 3 } }],
    }
    const auto = countsBarOption(data, { widthPx: 1200 }) as unknown as { xAxis: { axisLabel: { rotate: number } } }
    expect(auto.xAxis.axisLabel.rotate).toBe(0)
    const vertical = countsBarOption(data, { widthPx: 1200, display: { xLabels: 'vertical' } }) as unknown as { xAxis: { axisLabel: { rotate: number } } }
    expect(vertical.xAxis.axisLabel.rotate).toBe(90)
  })
})

describe('the RENDERER passes widget.display through (the severed pipe, U1)', () => {
  const WIDGET = (display?: Widget['display']): Widget => ({
    id: 't1',
    type: 'verdict-trend',
    title: 'Trend',
    gridPos: { x: 0, y: 0, w: 24, h: 7 },
    query: { source: 'runs' },
    display,
  })
  const RESULT: WidgetDataResult = { ref: 't1', type: 'verdict-trend', data: POINTS }

  const chartOption = (widget: Widget): Record<string, unknown> | undefined => {
    const w = mount(WidgetRenderer, { props: { widget, result: RESULT }, attachTo: document.body })
    const chart = w.findComponent(VChart) // the stub records :option
    const opt = chart.props('option') as Record<string, unknown>
    w.unmount()
    return opt
  }

  it('a display override changes the OPTION the chart receives (the user-law repro)', () => {
    const auto = chartOption(WIDGET()) as { xAxis: { axisLabel: { rotate: number } }; legend?: unknown }
    expect(auto.xAxis.axisLabel.rotate).toBe(0) // short-ish labels, wide body → flat
    expect(auto.legend).toBeTruthy() // trend legend is natural
    const overridden = chartOption(WIDGET({ xLabels: 'vertical', legend: 'hide' })) as { xAxis: { axisLabel: { rotate: number } }; legend?: unknown }
    expect(overridden.xAxis.axisLabel.rotate).toBe(90) // the override reached the builder
    expect(overridden.legend).toBeUndefined()
  })
})
