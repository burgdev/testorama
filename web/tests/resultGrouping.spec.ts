/**
 * Result grouping v2 → THE GROUPED GRID (overhaul-grouping):
 * - single-key group_by renders COLLAPSIBLE group headers with
 *   per-group counts + aggregate counters, rows fetched on expand via
 *   the composed filter (active filter parenthesized so its top-level
 *   OR chains keep their grouping);
 * - latest_per_group=1 collapses every group to its newest row
 *   (limit=1, created:desc per group), CSV export carries the flag;
 * - THE REDESIGN CONTRACT (spec ui-shell "grouped views align and
 *   reconcile"): the group header is a ROW OF THE SAME TABLE as its
 *   runs (columns shared by construction), its rate is passed/total
 *   of the SUMMED counters — never the wire's successRatio average
 *   (the fixture where the old gray pill was wrong);
 * - the grouping picker offers the project's label kinds through the
 *   registries (label.serial & co — "one row per device serial").
 *
 * TestRunsView mounts the live store's SSE consumer; global fetch is
 * stubbed to reject so the transport fails fast and quietly.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import type { TestRunGroup, TestRunItem } from '@/api/types'
import { clearFieldRegistries } from '@/lib/filterContexts'

const apiMock = vi.fn()
const downloadMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  downloadUrl: (...a: unknown[]) => downloadMock(...a),
  storedKey: () => '',
}))

const now = Date.now()
const run = (over: Partial<TestRunItem>): TestRunItem => ({
  id: 'x', projectId: 'demo', lifecycle: 'finished', verdict: 'passed',
  createdAt: now - 1000, resultSeq: 1,
  counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 },
  ...over,
})
const MAIN_NEW = run({ id: 'm-new', externalRef: 'main#2', createdAt: now - 1000, startedAt: now - 1000 })
const MAIN_OLD = run({ id: 'm-old', externalRef: 'main#1', createdAt: now - 9000, startedAt: now - 9000 })
const DEV_NEW = run({ id: 'd-new', externalRef: 'dev#9', createdAt: now - 2000, startedAt: now - 2000 })

/** THE RED FIXTURE (the 2nd image's wrong sums): the group's SUMMED
 *  counters reconcile (1 passed + 1 failed of 2) while the wire's
 *  successRatio average claims 0.92 — the old header printed 92%
 *  beside counts that say 50%. */
const GROUPS: TestRunGroup[] = [
  { group: { branch: 'main' }, testruns: 2, counters: { passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 0 }, successRatio: 0.92 },
  { group: { branch: 'dev' }, testruns: 1, counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 }, successRatio: 1 },
]

let router: Router

/** route the memory router at the REAL view (query params drive state);
 *  navigation lands BEFORE mount so route.params resolve in links */
async function mountReal(query: Record<string, string>) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const { default: TestRunsView } = await import('@/views/TestRunsView.vue')
  router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/projects/:project/testruns', name: 'testruns', component: TestRunsView },
      { path: '/projects/:project/testruns/:testrunId', name: 'testrun-detail', component: { template: '<div />' } },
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
  clearFieldRegistries()
  vi.stubGlobal('fetch', () => Promise.reject(new Error('no transport in tests')))
  window.history.replaceState({}, '', '/')
  apiMock.mockReset()
  downloadMock.mockReset()
  downloadMock.mockResolvedValue(undefined)
  apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
    const p = String(path)
    const params = opts?.params ?? {}
    if (p.includes('/settings/label-kinds'))
      return { data: [{ kind: 'serial', displayName: 'Serial', hidden: false, status: 'confirmed' }] }
    if (p.includes('/property-keys')) return { data: [] }
    if (p.includes('/settings/filter-groups')) return { data: [] }
    if (p.endsWith('/filters')) return { data: [] }
    if (p.endsWith('/properties')) return { data: [] }
    if (p.endsWith('/testruns') && params.group_by) {
      return { data: GROUPS, groupBy: [String(params.group_by)], page: { total: GROUPS.length } }
    }
    if (p.endsWith('/testruns')) {
      // rows for one group's expand/latest fetch
      const filter = String(params.filter ?? '')
      if (filter.includes('dev')) return { data: [DEV_NEW], page: { total: 1 } }
      if (params.limit === 1) return { data: [MAIN_NEW], page: { total: 1 } } // latest
      return { data: [MAIN_NEW, MAIN_OLD], page: { total: 2 } }
    }
    return { data: [] }
  })
})

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('result grouping v2 (collapsible headers + expand fetch)', () => {
  it('single-key group_by renders collapsible group headers with counts; expanding fetches the composed filter', async () => {
    const wrapper = await mountReal({ group_by: 'branch' })
    const list = wrapper.find('[data-testid="grouped-runs"]')
    expect(list.exists()).toBe(true)
    const heads = wrapper.findAll('.ghead')
    expect(heads).toHaveLength(2)
    expect(heads[0]!.text()).toContain('main')
    expect(heads[0]!.text()).toContain('2 test runs')
    expect(heads[0]!.findComponent({ name: 'TorCounterBar' }).exists()).toBe(true) // aggregate counters

    // collapsed by default: no rows, no fetch yet
    expect(wrapper.findAll('.grow')).toHaveLength(0)

    // expand main → one fetch with the group predicate composed
    await wrapper.find('[data-testid="group-toggle-main"]').trigger('click')
    await flushPromises()
    const rowCalls = apiMock.mock.calls.filter(
      (c) => String(c[0]).endsWith('/testruns') && (c[1] as { params?: { group_by?: string } })?.params?.group_by === undefined,
    )
    expect(rowCalls.length).toBeGreaterThanOrEqual(1)
    const expand = rowCalls.at(-1)!
    expect((expand[1] as { params?: { filter?: string } }).params?.filter).toBe('branch==main')
    expect(wrapper.findAll('.grow')).toHaveLength(2)
    expect(wrapper.find('.grow').text()).toContain('main#2')
    wrapper.unmount()
  })

  it('THE ALIGNMENT CONTRACT: the group header is a row of the same table as its runs (shared columns)', async () => {
    const wrapper = await mountReal({ group_by: 'branch' })
    const table = wrapper.find('[data-testid="grouped-runs"] table')
    expect(table.exists()).toBe(true)
    // labeled columns (the numbers are named)
    const headers = table.findAll('thead th').map((th) => th.text())
    for (const label of ['TestRun', 'Triage', 'Started', 'Duration', 'Run totals', 'Pass']) {
      expect(headers.join(' | ')).toContain(label)
    }
    // the group header row and (after expand) the run rows are rows of
    // the ONE table — column positions shared by construction
    await wrapper.find('[data-testid="group-toggle-main"]').trigger('click')
    await flushPromises()
    expect(table.find('tr.ghead').exists()).toBe(true)
    expect(table.find('tr.grow').exists()).toBe(true)
    // and the header carries its data in the SAME cells (7 columns:
    // chevron, identity, triage, started, duration, totals, rate)
    expect(table.find('tr.ghead').findAll('td')).toHaveLength(7)
    expect(table.find('tr.grow').findAll('td')).toHaveLength(7)
    wrapper.unmount()
  })

  it('THE SUMS RECONCILE: the group rate is passed/total of the summed counters, never the wire average', async () => {
    const wrapper = await mountReal({ group_by: 'branch' })
    const rate = wrapper.find('[data-testid="group-rate"]')
    expect(rate.exists()).toBe(true)
    // GROUPS[0]: counters say 1 passed of 2 (50%); successRatio LIES (0.92)
    expect(rate.text()).toBe('50%')
    expect(rate.text()).not.toBe('92%')
    wrapper.unmount()
  })

  it('the composed filter wraps an OR-chain filter in parens (grouping preserved)', async () => {
    const wrapper = await mountReal({ group_by: 'branch', filter: 'verdict==failed,verdict==broken' })
    await wrapper.find('[data-testid="group-toggle-dev"]').trigger('click') // dev group
    await flushPromises()
    const dev = apiMock.mock.calls
      .filter((c) => String(c[0]).endsWith('/testruns') && !(c[1] as { params?: { group_by?: string } })?.params?.group_by)
      .at(-1)!
    expect((dev[1] as { params?: { filter?: string } }).params?.filter).toBe('(verdict==failed,verdict==broken);branch==dev')
    wrapper.unmount()
  })

  it('a group with no value reads as "no value" and queries the empty predicate', async () => {
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const p = String(path)
      const params = opts?.params ?? {}
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.includes('/property-keys')) return { data: [] }
      if (p.includes('/settings/filter-groups')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      if (p.endsWith('/testruns') && params.group_by) {
        return { data: [{ group: { branch: '' }, testruns: 1, counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 }, successRatio: 1 }], groupBy: ['branch'], page: { total: 1 } }
      }
      if (p.endsWith('/testruns')) return { data: [], page: { total: 0 } }
      return { data: [] }
    })
    const wrapper = await mountReal({ group_by: 'branch' })
    const head = wrapper.find('.ghead')
    expect(head.text()).toContain('no value')
    await head.find('[data-testid="group-toggle-"]').trigger('click')
    await flushPromises()
    const expand = apiMock.mock.calls
      .filter((c) => String(c[0]).endsWith('/testruns') && !(c[1] as { params?: { group_by?: string } })?.params?.group_by)
      .at(-1)!
    expect((expand[1] as { params?: { filter?: string } }).params?.filter).toBe("branch==''")
    wrapper.unmount()
  })
})

describe('latest-per-group (the "just the last for each group" ask)', () => {
  it('latest_per_group=1 auto-fetches each group\u2019s newest row (limit=1, created:desc) and shows it', async () => {
    const wrapper = await mountReal({ group_by: 'branch', latest_per_group: '1' })
    await flushPromises()
    // both groups show their newest row without any click
    const rows = wrapper.findAll('.grow')
    expect(rows.length).toBeGreaterThanOrEqual(2)
    expect(rows[0]!.text()).toContain('main#2')
    const latestCalls = apiMock.mock.calls.filter((c) => {
      const params = (c[1] as { params?: { limit?: number; order?: string } })?.params
      return String(c[0]).endsWith('/testruns') && params?.limit === 1 && params?.order === 'created:desc'
    })
    expect(latestCalls.length).toBe(2) // one per group, eager
    // the bigger group offers the full list behind one verb link
    expect(wrapper.find('.gnote.more').text()).toContain('Show all 2')
    wrapper.unmount()
  })

  it('LATEST-PER-GROUP STATISTICS: the group summary describes the newest run (scope + counters + recency), and the subtitle counts runs never groups', async () => {
    const wrapper = await mountReal({ group_by: 'branch', latest_per_group: '1' })
    await flushPromises()
    const section = wrapper.findAll('.gsection')[0]!
    // the scope label names WHAT the numbers describe
    expect(section.find('.gscope').text()).toBe('latest')
    // the rate is the NEWEST run's (100%), not the group's average (92%)
    expect(section.find('[data-testid="group-rate"]').text()).toBe('100%')
    // the recency surface: the header names when the last run was
    expect(section.text()).toContain('last run')
    // the subtitle counts RUNS (one per group = 2 selected), with the
    // latest-per-group scope + the global last-run recency
    const subtitle = wrapper.find('[data-testid="testruns-subtitle"]').text()
    expect(subtitle).toContain('2 test runs')
    expect(subtitle).toContain('latest per group')
    expect(subtitle).toContain('last run')
    wrapper.unmount()
  })

  it('the subtitle counts RUNS in groups (never groups as runs)', async () => {
    const wrapper = await mountReal({ group_by: 'branch' })
    const subtitle = wrapper.find('[data-testid="testruns-subtitle"]').text()
    // 3 runs in 2 groups — the old bug printed "2 test runs" (the group count)
    expect(subtitle).toContain('3 test runs')
    expect(subtitle).toContain('2 groups')
    wrapper.unmount()
  })

  it('the toolbar toggle writes latest_per_group and CSV export carries it', async () => {
    const wrapper = await mountReal({ group_by: 'branch' })
    const toggle = wrapper.find('[data-testid="latest-per-group"]')
    expect(toggle.exists()).toBe(true)
    expect(toggle.attributes('aria-pressed')).toBe('false')
    await toggle.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.latest_per_group).toBe('1')

    // CSV: the flag rides the export URL together with group_by/top
    await wrapper.find('.csv').trigger('click')
    await flushPromises()
    expect(downloadMock).toHaveBeenCalled()
    const url = String(downloadMock.mock.calls[0]![0])
    expect(url).toContain('group_by=branch')
    expect(url).toContain('latest_per_group=1')
    wrapper.unmount()
  })
})

describe('the grouping picker (the TorFilter way)', () => {
  // S6b: the picker rides TorPopover — the panel TELEPORTS to the
  // layer container (a body child), so the popover reads go through
  // the document, never wrapper.find (the RunSwitcher precedent)
  const bodyQ = <T extends HTMLElement>(sel: string): T => document.querySelector<T>(sel)!
  const bodyHas = (sel: string): boolean => !!document.querySelector(sel)

  it('offers the project label kinds through the registries (one row per device serial)', async () => {
    const wrapper = await mountReal({})
    await wrapper.find('[data-testid="group-by"]').trigger('click')
    await flushPromises()
    expect(bodyHas('[data-testid="group-by-popover"]')).toBe(true)
    // the Label group is reachable in the nav...
    bodyQ('[data-testid="group-by-nav-label"]').click()
    await flushPromises()
    // ...and label.serial is offered
    const field = bodyQ('[data-testid="group-by-field-label.serial"]')
    expect(field.textContent).toContain('serial')
    // picking it writes the URL
    field.click()
    await flushPromises()
    expect(router.currentRoute.value.query.group_by).toBe('label.serial')
    wrapper.unmount()
  })

  it('typed autocomplete search flattens the groups into one ranked list', async () => {
    const wrapper = await mountReal({})
    await wrapper.find('[data-testid="group-by"]').trigger('click')
    await flushPromises()
    const setSearch = (v: string) => {
      const el = bodyQ<HTMLInputElement>('[data-testid="group-by-search"]')
      el.value = v
      el.dispatchEvent(new Event('input'))
    }
    setSearch('seri')
    await flushPromises()
    expect(bodyQ('[data-testid="group-by-list"]').textContent).toContain('label.serial')
    // a miss answers honestly
    setSearch('zzznothing')
    await flushPromises()
    expect(bodyQ('[data-testid="group-by-list"]').textContent).toContain('No matching field')
    wrapper.unmount()
  })
})

describe('latest-per-group view states (review fixes)', () => {
  it('collapsing after Show-all truncates the VIEW to the newest row (cache keeps the full list)', async () => {
    const wrapper = await mountReal({ group_by: 'branch', latest_per_group: '1' })
    await flushPromises()
    const head = wrapper.find('[data-testid="group-toggle-main"]') // main: 2 runs
    expect(wrapper.findAll('.grow')).toHaveLength(2) // one per group, newest each

    // Show all 2 → the full list for main (2 rows), dev keeps its 1
    await wrapper.find('.gnote.more .tor-verb').trigger('click')
    await flushPromises()
    expect(head.attributes('aria-expanded')).toBe('true')
    expect(wrapper.findAll('.grow')).toHaveLength(3) // main 2 + dev 1

    // collapse main: aria-expanded false and ONLY the newest row shows
    await head.trigger('click')
    await flushPromises()
    expect(head.attributes('aria-expanded')).toBe('false')
    expect(wrapper.findAll('.grow')).toHaveLength(2) // main 1 (newest) + dev 1
    expect(wrapper.findAll('.gsection')[0]!.text()).toContain('main#2')
    wrapper.unmount()
  })

  it('groups past the eager cap (30) render NO empty state and load on activation', async () => {
    // 31 single-run groups: only the first 30 fetch eagerly in latest mode
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const p = String(path)
      const params = opts?.params ?? {}
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.includes('/property-keys')) return { data: [] }
      if (p.includes('/settings/filter-groups')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      if (p.endsWith('/testruns') && params.group_by) {
        const groups = Array.from({ length: 31 }, (_, i) => ({
          group: { branch: `g${i + 1}` },
          testruns: 1,
          counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 },
          successRatio: 1,
        }))
        return { data: groups, groupBy: ['branch'], page: { total: 31 } }
      }
      if (p.endsWith('/testruns')) {
        return { data: [run({ id: `row-${params.filter}`, externalRef: String(params.filter ?? '') })], page: { total: 1 } }
      }
      return { data: [] }
    })
    const wrapper = await mountReal({ group_by: 'branch', latest_per_group: '1' })
    await flushPromises()

    const eager = apiMock.mock.calls.filter((c) => {
      const prm = (c[1] as { params?: { limit?: number } })?.params
      return String(c[0]).endsWith('/testruns') && prm?.limit === 1
    })
    expect(eager).toHaveLength(30) // the cap, not 31

    // group 31: header renders, but NO rows and NO "no testruns match"
    // lie — not-loaded is not no-match
    const last = wrapper.findAll('.gsection')[30]!
    expect(last.text()).toContain('g31')
    expect(last.findAll('.grow')).toHaveLength(0)
    expect(last.text()).not.toContain('no testruns match')

    // activation loads it: clicking the header fetches and shows the row
    await last.find('[data-testid="group-toggle-g31"]').trigger('click')
    await flushPromises()
    const rows = wrapper.findAll('.gsection')[30]!.findAll('.grow')
    expect(rows).toHaveLength(1)
    wrapper.unmount()
  })
})
