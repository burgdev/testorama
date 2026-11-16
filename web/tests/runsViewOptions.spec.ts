/**
 * THE VIEW OPTIONS (overhaul-grouping task 3): card + table views on
 * the test runs list, persisted per user on the user-pref seam.
 *
 *  - the toggle: a segmented control (rows/grid) on the toolbar; the
 *    choice rides PUT /me/prefs { testruns_view } and rehydrates
 *  - the card view: the runs render as summary tiles (TestRunCard)
 *    with the load-more row; the table stays the default
 *  - the grouped mode ignores the view choice (the grouped grid is
 *    its own presentation)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { TestRunItem } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  downloadUrl: () => Promise.resolve(),
  storedKey: () => '',
}))

const now = Date.now()
const ITEMS: TestRunItem[] = [1, 2, 3].map((n) => ({
  id: `r${n}`, projectId: 'demo', lifecycle: 'finished', verdict: n === 3 ? 'failed' : 'passed',
  createdAt: now - n * 1000, resultSeq: 1, externalRef: `ci#${n}`, title: `Run ${n}`,
  counters: { passed: n, failed: n === 3 ? 1 : 0, broken: 0, skipped: 0, unknown: 0, total: n, flaky: 0 },
}))

async function mountView(query: Record<string, string> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const { default: TestRunsView } = await import('@/views/TestRunsView.vue')
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/projects/:project/testruns', name: 'testruns', component: TestRunsView },
      { path: '/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
    ],
  })
  await router.push({ path: '/projects/demo/testruns', query })
  await router.isReady()
  const wrapper = mount(TestRunsView, {
    attachTo: document.body,
    global: { plugins: [pinia, router] },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  // useUserPref's cache is module-level: a fresh module registry per
  // test keeps the pref state deterministic (the first test starts
  // with NO stored view — the table default)
  vi.resetModules()
  vi.stubGlobal('fetch', () => Promise.reject(new Error('no transport in tests')))
  window.history.replaceState({}, '', '/')
  apiMock.mockReset()
  apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
    const p = String(path)
    const params = opts?.params ?? {}
    void params
    if (p === '/api/v1/me/prefs') return { data: [] }
    if (p.includes('/settings/label-kinds')) return { data: [] }
    if (p.includes('/property-keys')) return { data: [] }
    if (p.includes('/settings/filter-groups')) return { data: [] }
    if (p.endsWith('/filters')) return { data: [] }
    if (p.endsWith('/properties')) return { data: [] }
    if (p.endsWith('/testruns')) return { data: ITEMS, page: { total: 3 } }
    return { data: [] }
  })
})

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('the view options (cards + table, persisted per user)', () => {
  it('the table is the default; the toggle swaps to the card tiles and back', async () => {
    const wrapper = await mountView()
    expect(wrapper.find('[data-testid="testrun-table"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="runs-cards"]').exists()).toBe(false)

    await wrapper.find('[data-testid="runs-view-cards"]').trigger('click')
    await flushPromises()
    const cards = wrapper.find('[data-testid="runs-cards"]')
    expect(cards.exists()).toBe(true)
    expect(wrapper.findAll('.runcards > li')).toHaveLength(3)
    // the tile carries the run identity (the summary tile contract)
    expect(cards.text()).toContain('ci#1')
    // the table is gone while cards are on
    expect(wrapper.find('[data-testid="testrun-table"]').exists()).toBe(false)

    // and back: one click restores the table
    await wrapper.find('[data-testid="runs-view-table"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="testrun-table"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('the choice persists on the user-pref seam (PUT /me/prefs)', async () => {
    const wrapper = await mountView()
    await wrapper.find('[data-testid="runs-view-cards"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find(
      (c) => String(c[0]) === '/api/v1/me/prefs' && (c[1] as { method?: string })?.method === 'PUT',
    )
    expect(put).toBeTruthy()
    expect((put![1] as { body?: unknown }).body).toEqual({ values: { testruns_view: 'cards' } })
    wrapper.unmount()
  })

  it('a stored pref rehydrates: cards first, no table', async () => {
    apiMock.mockImplementation(async (path: string) => {
      const p = String(path)
      if (p === '/api/v1/me/prefs') return { data: [{ key: 'testruns_view', value: 'cards' }] }
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.includes('/property-keys')) return { data: [] }
      if (p.includes('/settings/filter-groups')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      if (p.endsWith('/testruns')) return { data: ITEMS, page: { total: 3 } }
      return { data: [] }
    })
    const wrapper = await mountView()
    await flushPromises()
    expect(wrapper.find('[data-testid="runs-cards"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="testrun-table"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('cards carry their own load-more (the table grammar, not silence)', async () => {
    apiMock.mockImplementation(async (path: string) => {
      const p = String(path)
      if (p === '/api/v1/me/prefs') return { data: [{ key: 'testruns_view', value: 'cards' }] }
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.includes('/property-keys')) return { data: [] }
      if (p.includes('/settings/filter-groups')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      if (p.endsWith('/testruns')) return { data: ITEMS.slice(0, 2), page: { total: 3 } }
      return { data: [] }
    })
    const wrapper = await mountView()
    await flushPromises()
    const more = wrapper.find('[data-testid="cards-load-more"]')
    expect(more.exists()).toBe(true)
    expect(more.text()).toContain('2 of 3')
    wrapper.unmount()
  })

  it('the grouped mode renders the grouped grid regardless of the stored view', async () => {
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const p = String(path)
      const params = opts?.params ?? {}
      if (p === '/api/v1/me/prefs') return { data: [{ key: 'testruns_view', value: 'cards' }] }
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.includes('/property-keys')) return { data: [] }
      if (p.includes('/settings/filter-groups')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      if (p.endsWith('/testruns') && params.group_by) {
        return {
          data: [{ group: { verdict: 'passed' }, testruns: 3, counters: { passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0 }, successRatio: 0.9 }],
          groupBy: [String(params.group_by)],
          page: { total: 1 },
        }
      }
      if (p.endsWith('/testruns')) return { data: ITEMS, page: { total: 3 } }
      return { data: [] }
    })
    const wrapper = await mountView({ group_by: 'verdict' })
    await flushPromises()
    expect(wrapper.find('[data-testid="grouped-runs"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="runs-cards"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
