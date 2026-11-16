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
}))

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

describe('the filter bar carries the same picker', () => {
  async function mountBar(query: Record<string, string> = {}) {
    const pinia = createPinia()
    setActivePinia(pinia)
    const { default: DashboardFilterBar } = await import('@/components/dashboards/DashboardFilterBar.vue')
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/projects/:project/dashboards/:dashboardId', name: 'board', component: { template: '<div />' } }],
    })
    await router.push({ path: '/projects/demo/dashboards/d1', query })
    await router.isReady()
    const wrapper = mount(DashboardFilterBar, {
      attachTo: document.body,
      global: { plugins: [pinia, router] },
      props: { project: 'demo', doc: DOC },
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

  it('the picker writes ?group_by= and shows the picked dimension', async () => {
    const { wrapper, router } = await mountBar()
    const trigger = wrapper.find('[data-testid="board-group-by"]')
    expect(trigger.exists()).toBe(true)
    expect(trigger.text()).toContain('nothing')

    await trigger.trigger('click')
    await flushPromises()
    // the Run group's verdict dimension
    await wrapper.find('[data-testid="board-group-by-field-verdict"]').trigger('click')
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
})
