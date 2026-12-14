/**
 * THE DASHBOARD GROUPING (overhaul-grouping task 5): the same dimension
 * picker on the dashboards; the widgets' data grouped.
 *
 *  - the selection: ?group_by= rides the URL like every board state;
 *    Reset clears it; a deviation from defaults shows Reset
 *  - the composition: a runs-source counts-bar's groupBy is RE-POINTED
 *    to the board dimension (its buckets follow the viewer); a
 *    results-source counts-bar (label-kind grouping) and metric
 *    widgets keep their authored grouping — never silently broken
 *  - the add picker's "No grouping" row clears every level through the
 *    same write law (fix-dashboards-band-row, ruling A2: P5)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { composeWidgetQuery, defaultSelection, deviatesFromDefault, selectionFromQuery } from '@/lib/dashboardFilters'
import type { DashboardDoc, Widget } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div (the
// boardFullscreen.spec pattern; the real chart options have their own
// builder specs above)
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
    // MOTION (add-design-system S1b): the §6.1 token-table literals
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } },
  }
})

const DOC: DashboardDoc = {
  version: 2,
  name: 'Board',
  widgets: [],
  filters: {},
}

const widget = (over: Partial<Widget>): Widget =>
  ({ id: 'w1', type: 'counts-bar', title: 'Verdicts', gridPos: { x: 0, y: 0, w: 6, h: 4 }, query: { source: 'runs', groupBy: 'verdict' }, ...over }) as Widget

describe('the board grouping selection (the URL plane)', () => {
  it('selectionFromQuery reads ?group_by= over the defaults', () => {
    const sel = selectionFromQuery({ group_by: 'env' }, DOC)
    expect(sel.groupBy).toBe('env')
    expect(selectionFromQuery({}, DOC).groupBy).toBeUndefined()
  })

  it('a grouped board deviates from the defaults (Reset shows)', () => {
    const base = defaultSelection(DOC)
    expect(deviatesFromDefault({ ...base, groupBy: 'branch' }, DOC)).toBe(true)
    expect(deviatesFromDefault(base, DOC)).toBe(false)
  })
})

describe('composeWidgetQuery: the widgets\u2019 data grouped', () => {
  it('a runs-source counts-bar follows the board dimension', () => {
    const q = composeWidgetQuery(widget({}), DOC, { ...defaultSelection(DOC), groupBy: 'branch' })
    expect(q.groupBy).toBe('branch')
  })

  it('a results-source counts-bar keeps its authored label-kind grouping', () => {
    const w = widget({ query: { source: 'results', groupBy: 'severity' } })
    const q = composeWidgetQuery(w, DOC, { ...defaultSelection(DOC), groupBy: 'branch' })
    expect(q.groupBy).toBe('severity')
  })

  it('metric widgets keep their own dims (the metric registry grammar)', () => {
    const w = widget({ type: 'metric-line', query: { source: 'metrics', metric: 'pass_rate', groupBy: 'device' } })
    const q = composeWidgetQuery(w, DOC, { ...defaultSelection(DOC), groupBy: 'env' })
    expect(q.groupBy).toBe('device')
  })

  it('no board dimension: every widget keeps its authored grouping', () => {
    const q = composeWidgetQuery(widget({}), DOC, defaultSelection(DOC))
    expect(q.groupBy).toBe('verdict')
  })
})

describe('the filter bar carries the level control', () => {
  async function mountBar(query: Record<string, string> = {}, doc: DashboardDoc = DOC, at = '/projects/demo/dashboards/d1') {
    const pinia = createPinia()
    setActivePinia(pinia)
    const { default: DashboardFilterBar } = await import('@/components/dashboards/DashboardFilterBar.vue')
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/projects/:project/dashboards/:dashboardId', name: 'board', component: { template: '<div />' } }],
    })
    await router.push({ path: at, query })
    await router.isReady()
    const wrapper = mount(DashboardFilterBar, {
      attachTo: document.body,
      global: { plugins: [pinia, router] },
      props: { project: 'demo', doc },
    })
    await flushPromises()
    return { wrapper, router }
  }

  beforeEach(() => {
    Element.prototype.scrollTo = () => {}
    vi.stubGlobal('fetch', () => Promise.reject(new Error('no transport in tests')))
    window.history.replaceState({}, '', '/')
    apiMock.mockReset()
    apiMock.mockImplementation(async () => ({ data: [] }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    document.body.innerHTML = ''
  })

  it('the level control writes ?group_by= and shows the picked dimension (the + picker appends)', async () => {
    const { wrapper, router } = await mountBar()
    const control = wrapper.find('[data-testid="board-group-by"]')
    expect(control.exists()).toBe(true)
    expect(control.attributes('role')).toBe('group')
    expect(control.text()).toContain('Group by:')
    expect(control.attributes('aria-label')).toBe('Group by: None')
    // the + is always rendered, even at zero levels
    const add = wrapper.find('[data-testid="board-group-by-add"]')
    expect(add.exists()).toBe(true)
    expect(add.attributes('aria-label')).toBe('Add a grouping level')

    await add.trigger('click')
    await flushPromises()
    // the Run group's verdict dimension (S6b: the picker rides
    // TorPopover — the panel teleports, so the field reads through the
    // document)
    document.querySelector<HTMLElement>('[data-testid="board-group-by-add-field-verdict"]')!.click()
    await flushPromises()
    expect(router.currentRoute.value.query.group_by).toBe('verdict')
    wrapper.unmount()
  })

  it('Reset clears the board grouping with the rest', async () => {
    const { wrapper, router } = await mountBar({ group_by: 'verdict', filter: 'lifecycle==live' })
    expect(wrapper.find('[data-testid="filter-reset"]').exists()).toBe(true)
    await wrapper.find('[data-testid="filter-reset"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.group_by).toBeUndefined()
    expect(router.currentRoute.value.query.filter).toBeUndefined()
    wrapper.unmount()
  })

  // ── improve-dashboards design 1: the board's own grouping (pin 8) ────
  it('pin 8 — the author’s grouping is the default; Reset returns to it; an explicit clear is a deviation', async () => {
    const authored: DashboardDoc = { ...DOC, groupBy: 'env.os' }
    // the pure law
    expect(defaultSelection(authored).groupBy).toBe('env.os')
    expect(deviatesFromDefault(defaultSelection(authored), authored)).toBe(false) // the author's default is not a deviation
    expect(deviatesFromDefault({ ...defaultSelection(authored), groupBy: '' }, authored)).toBe(true) // an empty ?group_by= over a doc that declares one
    expect(deviatesFromDefault({ ...defaultSelection(authored), groupBy: 'verdict' }, authored)).toBe(true) // another grouping
    expect(deviatesFromDefault({ ...defaultSelection(DOC), groupBy: '' }, DOC)).toBe(false) // '' equals '' over a doc without one
    expect(selectionFromQuery({ group_by: '' }, authored).groupBy).toBe('') // the empty URL value is read as the explicit clear

    // Reset returns to the author's grouping: viewed with ?group_by=verdict
    const viewed = await mountBar({ group_by: 'verdict' }, authored)
    expect(viewed.wrapper.find('[data-testid="filter-reset"]').exists()).toBe(true)
    await viewed.wrapper.find('[data-testid="filter-reset"]').trigger('click')
    await flushPromises()
    expect(viewed.router.currentRoute.value.query.group_by).toBeUndefined()
    expect(viewed.wrapper.text()).toContain('env.os') // the board groups by env.os again (the registries mock lists nothing: the key reads raw)
    expect(viewed.wrapper.find('[data-testid="filter-reset"]').exists()).toBe(false)
    viewed.wrapper.unmount()

    // Clearing the author's grouping: opened without ?group_by, the
    // viewer removes that level → the URL carries an EMPTY group_by and
    // Reset shows
    const cleared = await mountBar({}, authored)
    expect(cleared.wrapper.find('[data-testid="filter-reset"]').exists()).toBe(false)
    await cleared.wrapper.find('[data-testid="board-group-by-remove-0"]').trigger('click')
    await flushPromises()
    expect(cleared.router.currentRoute.value.query.group_by).toBe('')
    expect(cleared.wrapper.find('[data-testid="filter-reset"]').exists()).toBe(true)
    cleared.wrapper.unmount()
  })

  // ── fix-dashboards-band-row, ruling A2 (P5): the add picker's "No grouping"
  // row writes the empty grammar; the host's write law does the rest
  it('P5 — the add picker’s "No grouping" drops the key on a board that declares no grouping (Reset hides)', async () => {
    const { wrapper, router } = await mountBar({ group_by: 'verdict,PLATFORM' })
    expect(wrapper.find('[data-testid="board-group-by-chip-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="filter-reset"]').exists()).toBe(true)
    await wrapper.find('[data-testid="board-group-by-add"]').trigger('click')
    await flushPromises()
    const row = document.querySelector<HTMLElement>('[data-testid="board-group-by-add-field-"]')!
    expect((row.textContent || '').replace(/\s+/g, ' ').trim()).toBe('No groupingOne flat list, no groups')
    row.click()
    await flushPromises()
    expect(router.currentRoute.value.query.group_by).toBeUndefined()
    expect(wrapper.findAll('[data-testid^="board-group-by-chip-"]')).toHaveLength(0)
    expect(wrapper.find('[data-testid="board-group-by"]').attributes('aria-label')).toBe('Group by: None')
    expect(wrapper.find('[data-testid="filter-reset"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('P5 — the add picker’s "No grouping" leaves an EMPTY group_by on a board that declares a grouping (Reset shows)', async () => {
    const authored: DashboardDoc = { ...DOC, groupBy: 'env.os' }
    const { wrapper, router } = await mountBar({ group_by: 'verdict,PLATFORM' }, authored)
    await wrapper.find('[data-testid="board-group-by-add"]').trigger('click')
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="board-group-by-add-field-"]')!.click()
    await flushPromises()
    expect(router.currentRoute.value.query.group_by).toBe('')
    expect(wrapper.find('[data-testid="board-group-by"]').attributes('aria-label')).toBe('Group by: None')
    expect(wrapper.find('[data-testid="filter-reset"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('pin 6 — Reset clears THIS board’s chart forms and no other board’s', async () => {
    const { usePref } = await import('@/stores/prefs')
    const { wrapper } = await mountBar({ group_by: 'verdict' })
    // written through the bar's own Pinia (the active one after mountBar):
    // a fresh store boots from the import-time bucket snapshot while the
    // auth store sits at its cold-boot 'loading'
    usePref('chart_forms').set({ demo: { 'd1/w1': 'lines', 'd2/w1': 'steps' } })
    await flushPromises()
    await wrapper.find('[data-testid="filter-reset"]').trigger('click')
    await flushPromises()
    const values = (JSON.parse(localStorage.getItem('testorama.prefs.v1:local') ?? '{}').values ?? {}) as { chart_forms?: Record<string, Record<string, string>> }
    expect(values.chart_forms).toEqual({ demo: { 'd2/w1': 'steps' } })
    wrapper.unmount()
  })

  it('opus’s G5 — Reset SHOWS while a widget wears the "your view" mark (no filter deviation) and clears that board’s forms', async () => {
    const { usePref } = await import('@/stores/prefs')
    const { default: DashboardRuntime } = await import('@/components/dashboards/DashboardRuntime.vue')
    const docWithWidget: DashboardDoc = { ...DOC, widgets: [{ id: 'w1', type: 'verdict-trend', gridPos: { x: 0, y: 0, w: 6, h: 4 }, query: { source: 'runs' } }] }
    // no stored form: nothing deviates, no Reset
    const plain = await mountBar({}, docWithWidget)
    expect(plain.wrapper.find('[data-testid="filter-reset"]').exists()).toBe(false)
    plain.wrapper.unmount()
    // the viewer stored Lines for the board's trend while the document
    // says nothing: the widget wears the mark, and Reset shows (the
    // preference is written through the bar's own Pinia — the active one
    // after mountBar; a fresh store boots from the import-time snapshot)
    const marked = await mountBar({}, docWithWidget)
    usePref('chart_forms').set({ demo: { 'd1/w1': 'lines' } })
    await flushPromises()
    expect(marked.wrapper.find('[data-testid="filter-reset"]').exists()).toBe(true)
    expect(marked.wrapper.classes()).not.toContain('collapsed')
    // the runtime agrees: the widget wears the mark
    apiMock.mockImplementation(async () => ({ data: { results: [{ ref: 'w1', type: 'verdict-trend', data: [] }] } }))
    // (the runtime mounts on the same active Pinia the bar's store uses)
    const runtime = mount(DashboardRuntime, { attachTo: document.body, props: { project: 'demo', doc: docWithWidget, dashboardId: 'd1' } })
    await flushPromises()
    expect(runtime.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())).toEqual(['your view: Lines'])
    runtime.unmount()
    // Reset clears the forms and goes
    await marked.wrapper.find('[data-testid="filter-reset"]').trigger('click')
    await flushPromises()
    const values = (JSON.parse(localStorage.getItem('testorama.prefs.v1:local') ?? '{}').values ?? {}) as { chart_forms?: Record<string, Record<string, string>> }
    expect(values.chart_forms).toEqual({})
    expect(marked.wrapper.find('[data-testid="filter-reset"]').exists()).toBe(false)
    marked.wrapper.unmount()
  })

  it('the builder’s settings panel sets the default grouping through the same level chips', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const { default: DashboardSettingsPanel } = await import('@/components/dashboards/DashboardSettingsPanel.vue')
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/projects/:project/dashboards/:dashboardId/edit', name: 'board-edit', component: { template: '<div />' } }],
    })
    await router.push('/projects/demo/dashboards/d1/edit')
    await router.isReady()
    const doc: DashboardDoc = { ...DOC }
    const wrapper = mount(DashboardSettingsPanel, {
      attachTo: document.body,
      global: { plugins: [pinia, router] },
      props: { modelValue: doc, scope: 'personal', canMaintain: false, isProjectDefault: false, 'onUpdate:modelValue': (d: DashboardDoc) => void Object.assign(doc, d) },
    })
    await flushPromises()
    const row = wrapper.find('[data-testid="settings-grouping"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('Default grouping')
    await row.find('[data-testid="settings-group-levels-add"]').trigger('click')
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="settings-group-levels-add-field-verdict"]')!.click()
    await flushPromises()
    expect(doc.groupBy).toBe('verdict')
    wrapper.unmount()
  })
})

// ── B1 (fix-dashboards-grouping): EVERY groupable runs-source widget
// follows the board dimension — the shipped boards are trend/stack/
// pie boards, and a grouping that only re-points counts-bars visibly
// does nothing on them (the reproduced "grouping does not really work")
describe('composeWidgetQuery: every groupable widget follows the board dimension', () => {
  const boardSel = { ...defaultSelection(DOC), groupBy: 'platform' }

  it('a verdict-trend (runs) is re-pointed', () => {
    const w = widget({ type: 'verdict-trend', query: { source: 'runs', window: { limit: 30 } } })
    expect(composeWidgetQuery(w, DOC, boardSel).groupBy).toBe('platform')
  })

  it('a quality-stack (runs) is re-pointed', () => {
    const w = widget({ type: 'quality-stack', query: { source: 'runs', window: { limit: 30 } } })
    expect(composeWidgetQuery(w, DOC, boardSel).groupBy).toBe('platform')
  })

  it('a verdict-pie (runs) is re-pointed', () => {
    const w = widget({ type: 'verdict-pie', query: { source: 'runs' } })
    expect(composeWidgetQuery(w, DOC, boardSel).groupBy).toBe('platform')
  })

  it('a kpi keeps its own metric (scalars never re-bucket)', () => {
    const w = widget({ type: 'kpi', query: { source: 'runs', metric: 'pass_rate' } })
    expect(composeWidgetQuery(w, DOC, boardSel).groupBy).toBeUndefined()
  })

  it('no board dimension: trend keeps its authored per-run answer', () => {
    const w = widget({ type: 'verdict-trend', query: { source: 'runs', window: { limit: 30 } } })
    expect(composeWidgetQuery(w, DOC, defaultSelection(DOC)).groupBy).toBeUndefined()
  })
})

// ── B1 (the shipped answer shape): a grouped trend/stack/pie answers
// BUCKETS (the CountsBarData shape) — the renderer routes bucket data
// to the grouped builders, so a bucket answer never renders as a
// per-run trend (the silent-nothing defect from the other side)
describe('dashboardCharts: the grouped builders', () => {
  const BUCKETS = {
    source: 'runs',
    groupBy: 'platform',
    buckets: [
      { key: 'im910', testRuns: 12, counts: { passed: 100, failed: 8, broken: 2, skipped: 4, unknown: 0, total: 114, flaky: 1, knownFails: 3, newFails: 5 } },
      { key: 'elara', testRuns: 8, counts: { passed: 60, failed: 1, broken: 0, skipped: 1, unknown: 0, total: 62, flaky: 0, knownFails: 1, newFails: 0 } },
    ],
  } as never

  it('groupedTrendOption: one stacked status column per group value', async () => {
    const { groupedTrendOption } = await import('@/lib/dashboardCharts')
    const opt = groupedTrendOption(BUCKETS, {})
    const xAxis = opt.xAxis as { data: string[] }
    expect(xAxis.data).toEqual(['im910', 'elara'])
    const failed = (opt.series as { name: string; data: number[] }[]).find((s) => s.name === 'failed')
    expect(failed?.data).toEqual([8, 1])
    // aggregates are not run links: no pointer affordance
    expect((opt.series as { cursor?: string }[])[0].cursor).toBe('default')
  })

  it('groupedQualityOption: known/new/flaky summed per group', async () => {
    const { groupedQualityOption } = await import('@/lib/dashboardCharts')
    const opt = groupedQualityOption(BUCKETS, {})
    const known = (opt.series as { name: string; data: (number | { value: number })[] }[]).find((s) => s.name === 'known fails')
    // S1b fix round (review finding 5): stack data may carry object
    // items on the points that top their stack (the 2px bar radius);
    // the VALUES are the sums either way
    expect(known?.data.map((d) => (typeof d === 'number' ? d : d.value))).toEqual([3, 1])
    expect((opt.xAxis as { data: string[] }).data).toEqual(['im910', 'elara'])
  })

  it('groupedPieOption: one slice per group, run counts, categorical hues', async () => {
    const { groupedPieOption } = await import('@/lib/dashboardCharts')
    const opt = groupedPieOption(BUCKETS, {})
    const slices = (opt.series as { data: { name: string; value: number }[] }[])[0].data
    expect(slices.map((s) => [s.name, s.value])).toEqual([
      ['im910', 12],
      ['elara', 8],
    ])
  })

  it('isGroupedWidgetData separates bucket answers from per-run arrays', async () => {
    const { isGroupedWidgetData } = await import('@/lib/dashboardCharts')
    expect(isGroupedWidgetData(BUCKETS)).toBe(true)
    expect(isGroupedWidgetData([{ testrunId: 'r1' }])).toBe(false)
    expect(isGroupedWidgetData({ testrunId: 'r1', counts: {} })).toBe(false)
    expect(isGroupedWidgetData(null)).toBe(false)
  })
})

// the renderer routes a bucket answer to the grouped builder (B1's
// render half: the server answers buckets, the chart must follow)
describe('WidgetRenderer: a grouped trend renders group values on the axis', () => {
  it('verdict-trend with bucket data plots the bucket keys', async () => {
    setActivePinia(createPinia())
    window.history.replaceState({}, '', '/')
    apiMock.mockImplementation(async () => ({ data: { results: [] } }))
    const { default: WidgetRenderer } = await import('@/components/dashboards/WidgetRenderer.vue')
    const w = { id: 't1', type: 'verdict-trend', title: 'T', gridPos: { x: 0, y: 0, w: 12, h: 6 }, query: { source: 'runs' } } as never
    const result = {
      ref: 't1',
      type: 'verdict-trend',
      data: { source: 'runs', groupBy: 'platform', buckets: [
        { key: 'im910', testRuns: 3, counts: { passed: 5, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 6, flaky: 0, knownFails: 0, newFails: 1 } },
        { key: 'elara', testRuns: 2, counts: { passed: 4, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 4, flaky: 0, knownFails: 0, newFails: 0 } },
      ] },
    } as never
    const wrapper = mount(WidgetRenderer, {
      attachTo: document.body,
      props: { widget: w, result, mark: 'grouped by platform' },
    })
    await flushPromises()
    expect(wrapper.text()).toContain('grouped by platform')
    wrapper.unmount()
  })
})

// ── B3: the mark — a re-pointed widget SAYS so; the authored grouping
// visibly steps aside, never silently
describe('DashboardRuntime: the grouped-by mark on re-pointed widgets', () => {
  const TREND_DOC: DashboardDoc = {
    version: 2,
    name: 'Trends',
    widgets: [
      { id: 't1', type: 'verdict-trend', title: 'Verdict trend', gridPos: { x: 0, y: 0, w: 24, h: 9 }, query: { source: 'runs', window: { limit: 60 } } },
      { id: 'k1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 9, w: 6, h: 3 }, query: { source: 'runs', metric: 'pass_rate' } },
    ],
    filters: {},
  }

  it('a trend widget carries "grouped by <dim>"; a kpi does not', async () => {
    setActivePinia(createPinia())
    window.history.replaceState({}, '', '/')
    apiMock.mockImplementation(async () => ({ data: { results: [] } }))
    const { default: DashboardRuntime } = await import('@/components/dashboards/DashboardRuntime.vue')
    const wrapper = mount(DashboardRuntime, {
      attachTo: document.body,
      props: {
        project: 'demo',
        doc: TREND_DOC,
        selection: { ...defaultSelection(TREND_DOC), groupBy: 'platform' },
      },
    })
    await flushPromises()
    const cells = wrapper.findAll('.cell')
    expect(cells.length).toBe(2)
    // WidgetRenderer renders the mark in the widget header
    expect(cells[0].text()).toContain('grouped by')
    expect(cells[1].text()).not.toContain('grouped by')
    wrapper.unmount()
  })

  it('the composed batch carries the groupBy on trend queries (the wire pin)', async () => {
    setActivePinia(createPinia())
    window.history.replaceState({}, '', '/')
    const calls: unknown[] = []
    apiMock.mockImplementation(async (_p: string, init?: { body?: unknown }) => {
      calls.push(init?.body)
      return { data: { results: [] } }
    })
    const { default: DashboardRuntime } = await import('@/components/dashboards/DashboardRuntime.vue')
    const wrapper = mount(DashboardRuntime, {
      attachTo: document.body,
      props: {
        project: 'demo',
        doc: TREND_DOC,
        selection: { ...defaultSelection(TREND_DOC), groupBy: 'platform' },
      },
    })
    await flushPromises()
    const body = calls.at(-1) as { queries: { ref: string; query: { groupBy?: string } }[] }
    expect(body.queries.find((q) => q.ref === 't1')?.query.groupBy).toBe('platform')
    expect(body.queries.find((q) => q.ref === 'k1')?.query.groupBy).toBeUndefined()
    wrapper.unmount()
  })
})
