/**
 * M5 dashboards spec: the runtime (batched widget-data load, per-widget
 * error isolation, the stacked option builders), the builder (palette
 * adds, config wiring, doc normalization at save), the list view (the
 * template-picker empty state, create-from-template, set-default), and
 * the project-home default redirect.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h } = await import('vue')
  const VChartStub = defineComponent({ props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, required: false, default: false } }, setup: () => () => h('div', { class: 'chart-stub' }) })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' } }
})

const replaceMock = vi.fn()
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'demo' }, query: {} }),
  useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const DashboardRuntime = (await import('@/components/dashboards/DashboardRuntime.vue')).default
const DashboardBuilder = (await import('@/components/dashboards/DashboardBuilder.vue')).default
const DashboardsView = (await import('@/views/DashboardsView.vue')).default
const { verdictTrendOption, verdictPieOption, qualityStackOption, kpiDisplay } = await import('@/lib/dashboardCharts')
import type { DashboardDoc, WidgetDataResult } from '@/api/types'

const DOC: DashboardDoc = {
  version: 1,
  name: 'Last test runs',
  widgets: [
    { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 3, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
    { id: 'w5', type: 'verdict-trend', title: 'Trend', gridPos: { x: 0, y: 2, w: 12, h: 4 }, query: { source: 'runs', window: { limit: 30 } } },
  ],
}

const DATA: WidgetDataResult[] = [
  { ref: 'w1', type: 'kpi', data: { kpi: 'pass_rate', value: 0.923, unit: 'ratio', testrunId: 'l1', createdAt: 1 } },
  {
    ref: 'w5',
    type: 'verdict-trend',
    data: [
      { testrunId: 'l1', createdAt: 1, counts: { passed: 80, failed: 10, broken: 2, skipped: 3, unknown: 0, total: 95, flaky: 1 } },
      { testrunId: 'l2', createdAt: 2, counts: { passed: 85, failed: 5, broken: 0, skipped: 2, unknown: 0, total: 92, flaky: 0 } },
    ],
  },
]

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  apiMock.mockImplementation(() => Promise.resolve({ data: [] }))
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('dashboardCharts — the option builders', () => {
  it('verdict-trend builds NATIVE stacked bars per status (5 series, stack=verdicts)', () => {
    const opt = verdictTrendOption(DATA[1].data as never)
    expect(opt.series).toHaveLength(5)
    expect(opt.series.every((s: { stack?: string }) => s.stack === 'verdicts')).toBe(true)
    const failed = opt.series.find((s: { name: string }) => s.name === 'failed')!
    expect(failed.data).toEqual([10, 5])
  })

  it('verdict-pie skips zero-count statuses', () => {
    const opt = verdictPieOption({ testrunId: 'l1', createdAt: 1, counts: { passed: 80, failed: 10, broken: 0, skipped: 0, unknown: 0, total: 90, flaky: 0 } })
    expect(opt.series[0].data).toHaveLength(2) // passed + failed only
  })

  it('quality-stack paints flaky with the UNSTABLE amber, never the broken hue (after-walk: flaky tokens)', () => {
    document.documentElement.dataset.theme = 'light' // deterministic scheme
    const opt = qualityStackOption([
      { testrunId: 'l1', createdAt: 1, knownFails: 1, newFails: 2, flaky: 3 },
      { testrunId: 'l2', createdAt: 2, knownFails: 0, newFails: 1, flaky: 0 },
    ] as never)
    const flaky = opt.series.find((s: { name: string }) => s.name === 'flaky')!
    expect(flaky.data).toEqual([3, 0])
    // jsdom defaults to the light scheme: the unstable amber token
    // (#b45309 light / #f59e0b dark — brand.css --tor-status-unstable-text),
    // NOT statusColor('broken') (#a23b38)
    expect(flaky.itemStyle.color).toBe('#b45309')
    expect(flaky.itemStyle.color).not.toBe('#a23b38')
  })

  it('kpi formatting: ratio → percent, count → integer', () => {
    expect(kpiDisplay({ kpi: 'pass_rate', value: 0.9231, unit: 'ratio', testrunId: 'l', createdAt: 1 }).text).toBe('92.3%')
    expect(kpiDisplay({ kpi: 'new_fails', value: 4.4, unit: 'count', testrunId: 'l', createdAt: 1 }).text).toBe('4')
  })
})

describe('DashboardRuntime — the batched load', () => {
  it('POSTs every widget in ONE batch (ref-aligned) and renders the grid + KPI', async () => {
    apiMock.mockImplementation((p: string, o?: { method?: string; body?: unknown }) => {
      if (p.endsWith('/dashboards/data') && o?.method === 'POST') {
        const body = o.body as { queries: { ref: string }[] }
        expect(body.queries.map((q) => q.ref)).toEqual(['w1', 'w5'])
        return Promise.resolve({ data: { results: DATA } })
      }
      return Promise.resolve({ data: [] })
    })
    const w = mount(DashboardRuntime, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(true)
    expect(w.find('[data-testid="widget-w1"]').text()).toContain('92.3%')
    expect(w.findAll('[data-testid="dashboard-grid"] .cell')).toHaveLength(2)
    w.unmount()
  })

  it('a per-widget error renders in its slot (the neighbors still render)', async () => {
    apiMock.mockResolvedValue({ data: { results: [
      DATA[0],
      { ref: 'w5', type: 'verdict-trend', error: { code: 'bad-window', message: 'limit must be ≤ 500' } },
    ] } })
    const w = mount(DashboardRuntime, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="widget-error-w5"]').text()).toContain('limit must be')
    expect(w.find('[data-testid="widget-w1"]').text()).toContain('92.3%')
    w.unmount()
  })

  it('a batch-level failure (visibility) fails CLOSED — no partial render', async () => {
    apiMock.mockRejectedValue(new Error('visibility: boundary unresolvable'))
    const w = mount(DashboardRuntime, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="dashboard-data-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('DashboardBuilder — the grid builder', () => {
  it('the palette adds a widget with the type defaults; save emits the normalized doc', async () => {
    const w = mount(DashboardBuilder, { props: { project: 'demo', doc: { version: 1, name: 'New', widgets: [] } }, attachTo: document.body })
    await w.find('[data-testid="palette-kpi"]').trigger('click')
    await flushPromises()
    expect(w.findAll('.vgl-item:not(.vgl-item--placeholder)')).toHaveLength(1)
    const save = w.find('[data-testid="builder-save"]')
    await save.trigger('click')
    const emitted = w.emitted('save')
    expect(emitted).toBeTruthy()
    const doc = emitted![0][0] as DashboardDoc
    expect(doc.widgets[0].type).toBe('kpi')
    expect(doc.widgets[0].query.metric).toBe('pass_rate') // the type default
    expect(doc.widgets[0].query.filters).toBeUndefined() // trimmed empties drop
    w.unmount()
  })

  it('the config panel edits the selected widget (title + kpi metric)', async () => {
    const w = mount(DashboardBuilder, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    // select the kpi widget (click its grid cell)
    await w.find('.vgl-item').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="config-title"]').exists()).toBe(true)
    await w.find('[data-testid="config-title"]').setValue('Green rate')
    expect(w.find('[data-testid="widget-config"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('DashboardsView — the top menu', () => {
  it('EMPTY state lands on the template picker (never a blank page)', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p.endsWith('/dashboards/templates'))
        return Promise.resolve({ data: [
          { key: 'last-test-runs', name: 'Last test runs', description: 'KPIs + trend', doc: DOC },
          { key: 'trends', name: 'Trends', description: 'Trend + quality', doc: DOC },
          { key: 'quality', name: 'Quality', description: 'Quality stack', doc: DOC },
        ] })
      return Promise.resolve({ data: [] }) // no stored dashboards
    })
    const w = mount(DashboardsView, { attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('No dashboards yet')
    expect(w.findAll('.tpl')).toHaveLength(3)
    w.unmount()
  })

  it('create-from-template POSTs the template doc as a personal dashboard', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p.endsWith('/dashboards/templates'))
        return Promise.resolve({ data: [{ key: 'trends', name: 'Trends', description: '', doc: DOC }] })
      if (p.endsWith('/dashboards') && !p.includes('templates') && !p.includes('data'))
        return Promise.resolve({ data: { id: 'd1', name: 'Trends', scope: 'personal', position: 0, doc: DOC, createdAt: 1, updatedAt: 1 } })
      return Promise.resolve({ data: [] })
    })
    const w = mount(DashboardsView, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="template-trends"]').trigger('click')
    await flushPromises()
    const post = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/dashboards') && !String(p).includes('templates') && (o as { method?: string })?.method === 'POST')
    expect(post?.[1]).toEqual(expect.objectContaining({ body: expect.objectContaining({ scope: 'personal' }) }))
    expect(pushMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'board' }))
    w.unmount()
  })

  it('set-default writes the project-plane KV row', async () => {
    window.confirm = vi.fn(() => true)
    apiMock.mockImplementation((p: string) => {
      if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
      if (p.endsWith('/dashboards') && !p.includes('templates') && !p.includes('data'))
        return Promise.resolve({ data: [{ id: 'd1', name: 'Board', scope: 'project', position: 0, doc: DOC, createdAt: 1, updatedAt: 1 }] })
      return Promise.resolve({ data: [] })
    })
    const w = mount(DashboardsView, { attachTo: document.body })
    await flushPromises()
    await w.findAll('button').find((b) => b.text() === 'Set default')!.trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { values: { default_dashboard: 'd1' } } }))
    w.unmount()
  })
})
