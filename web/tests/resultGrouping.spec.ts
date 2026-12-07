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
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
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
/** the group's newer run, with a DISTINCT human title: the narrow row's
 *  second line is the title's (a run without one has no title part,
 *  RunListRow's recipe) */
const MAIN_NEW = run({ id: 'm-new', externalRef: 'main#2', title: 'Mainline battery', createdAt: now - 1000, startedAt: now - 1000 })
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

/** source text of a workspace file (vitest stubs CSS: read the bytes) */
function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}
const groupedVue = src('../src/components/runs/TestRunGroupedList.vue')

/** one CSS rule's body (the declarations between its braces), or '' */
function ruleBody(source: string, selector: string): string {
  const esc = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const m = new RegExp(`(^|[{};\\n])[ \\t]*${esc}\\s*(,[^{]*)?\\{([^}]*)\\}`).exec(source)
  return m?.[3] ?? ''
}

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
    // the fix round's P1-4: the column reads "Test run" in two words
    for (const label of ['Test run', 'Triage', 'Started', 'Duration', 'Run totals', 'Pass']) {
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

  it('EVERY CELL IS A TABLE CELL (the second fix round\'s P1-A): the identity and triage cells stay table-cell with the flex layout on an INNER wrapper; no td rule sets display: flex (two adjacent flex tds are wrapped into one anonymous cell, every value after one column left, the rows 68 against the flat table\'s 45)', async () => {
    const wrapper = await mountReal({ group_by: 'branch' })
    await wrapper.find('[data-testid="group-toggle-main"]').trigger('click')
    await flushPromises()
    const row = wrapper.find('table tr.grow')
    const tds = row.findAll('td')
    // the run row's cells in the header's order: the chevron cell, the
    // identity, the triage, the started, the duration, the totals, the rate
    // (the first two classes of each; the rate may wear `ok`)
    expect(tds.map((td) => td.classes().slice(0, 2))).toEqual([
      ['gexp'],
      ['idcell'],
      ['triage'],
      ['muted', 'tor-nums'],
      ['muted', 'tor-mono'],
      ['countercell'],
      ['tor-nums', 'num'],
    ])
    // the flex layout lives on the INNER wrappers, one per cell
    expect(tds[1]!.find('.idcell-in > .tor-status-label').exists(), 'the identity cell: the wrapper holds the verdict and the ref stack').toBe(true)
    expect(tds[1]!.find('.idcell-in > .idstack a.ref').exists()).toBe(true)
    expect(tds[2]!.find('.triage-in > .run-triage').exists(), 'the triage cell: the wrapper holds the chips').toBe(true)
    // at source: no td rule sets display: flex; the wrappers do; the
    // identity cell reads the flat table's refcell rhythm (4px vertical)
    for (const sel of ['.idcell', '.triage', 'td', '.gexp', '.countercell']) {
      expect(ruleBody(groupedVue, sel).includes('display: flex'), `${sel} is no flex container`).toBe(false)
    }
    expect(/\.idcell\s*\{[^}]*display:\s*flex/.test(groupedVue), 'no flex on the identity cell, wherever the rule sits').toBe(false)
    expect(/\.triage\s*\{[^}]*display:\s*flex/.test(groupedVue), 'no flex on the triage cell, wherever the rule sits').toBe(false)
    expect(ruleBody(groupedVue, '.idcell-in').includes('display: flex'), 'the identity wrapper is the flex container').toBe(true)
    expect(ruleBody(groupedVue, '.triage-in').includes('display: flex'), 'the triage wrapper is the flex container').toBe(true)
    expect(ruleBody(groupedVue, '.triage-in').includes('flex-wrap: wrap'), 'the chips wrap inside the wrapper, never the cell').toBe(true)
    expect(ruleBody(groupedVue, '.idcell').includes('padding-top: 4px'), 'the identity cell reads the flat table\'s refcell rhythm').toBe(true)
    wrapper.unmount()
  })

  it('THE MULTI-KEY COUNT IS THE RUNS (the second fix round\'s P1-B): over 16 runs in 4 groups the header reads "16 test runs · in 4 groups", never the group total as test runs; the multi-key rows read the palette\'s word', async () => {
    // the wire under group_by: page.total is the GROUP count (the top-N
    // window's denominator), for one key or many
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const p = String(path)
      const params = opts?.params ?? {}
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.includes('/property-keys')) return { data: [] }
      if (p.includes('/settings/filter-groups')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      if (p.endsWith('/testruns') && params.group_by) {
        const c = (passed: number, failed: number) => ({ passed, failed, broken: 0, skipped: 0, unknown: 0, total: passed + failed, flaky: 0 })
        return {
          data: [
            { group: { verdict: 'failed', lifecycle: 'finished' }, testruns: 8, counters: c(0, 8), successRatio: 0 },
            { group: { verdict: 'passed', lifecycle: 'finished' }, testruns: 5, counters: c(5, 0), successRatio: 1 },
            { group: { verdict: 'failed', lifecycle: 'live' }, testruns: 2, counters: c(0, 2), successRatio: 0 },
            { group: { verdict: 'no-results', lifecycle: 'finished' }, testruns: 1, counters: c(0, 0), successRatio: null },
          ],
          groupBy: ['verdict', 'lifecycle'],
          page: { total: 4 },
        }
      }
      return { data: [] }
    })
    const wrapper = await mountReal({ group_by: 'verdict,lifecycle' })
    const header = wrapper.find('[data-testid="tor-page-header-count"]').text()
    expect(header).toContain('16 test runs')
    expect(header).not.toMatch(/\b4 test runs/)
    expect(header).toContain('in 4 groups')
    // THE NESTED LEVELS (improve-dashboards design 1): one collapsible
    // header per level — the level-1 headers in the server's order, each
    // naming the group through the palette's word for the verdict key
    // (the opus UI review's P2: never the raw key)
    const bands = wrapper.findAll('.ghead[data-level="1"] .gval').map((e) => e.text())
    expect(bands).toEqual(['failed', 'passed', 'no results'])
    expect(bands.join(' | ')).not.toContain('no-results')
    // the level-2 headers sit under their band (collapsed until it opens)
    expect(wrapper.findAll('.ghead[data-level="2"]')).toHaveLength(0)
    wrapper.unmount()
  })

  it('THE GROUP VALUE READS AS THE PALETTE\'S WORD (the second fix round\'s P2): a verdict group shows "no results", never the raw key; the KEY stays raw (data-group, the toggle\'s test id)', async () => {
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const p = String(path)
      const params = opts?.params ?? {}
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.includes('/property-keys')) return { data: [] }
      if (p.includes('/settings/filter-groups')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      if (p.endsWith('/testruns') && params.group_by)
        return { data: [{ group: { verdict: 'no-results' }, testruns: 1, counters: { passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0 }, successRatio: null }], groupBy: ['verdict'], page: { total: 1 } }
      if (p.endsWith('/testruns')) return { data: [], page: { total: 0 } }
      return { data: [] }
    })
    const wrapper = await mountReal({ group_by: 'verdict' })
    expect(wrapper.find('.ghead .gval').text()).toBe('no results')
    expect(wrapper.find('tbody.gsection').attributes('data-group'), 'the key stays raw').toBe('no-results')
    expect(wrapper.find('[data-testid="group-toggle-no-results"]').exists(), 'the toggle\'s test id stays raw').toBe(true)
    expect(wrapper.find('.ghead').text()).not.toContain('no-results')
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
    // the no value leaf fetch queries the reserved key's membership OR-form
    // (a missing and a stored empty are ONE group — add-no-value-groups D2)
    expect((expand[1] as { params?: { filter?: string } }).params?.filter).toBe("(branch=='',branch=isnull=true)")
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
    const subtitle = wrapper.find('[data-testid="tor-page-header-count"]').text()
    expect(subtitle).toContain('2 test runs')
    expect(subtitle).toContain('latest per group')
    expect(subtitle).toContain('last run')
    wrapper.unmount()
  })

  it('the subtitle counts RUNS in groups (never groups as runs)', async () => {
    const wrapper = await mountReal({ group_by: 'branch' })
    const subtitle = wrapper.find('[data-testid="tor-page-header-count"]').text()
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

  // since improve-dashboards design 1 the control is TorGroupLevels: the
  // + picker (testid `group-by-add`) is the TorFilter-way picker below
  it('offers the project label kinds through the registries (one row per device serial)', async () => {
    const wrapper = await mountReal({})
    await wrapper.find('[data-testid="group-by-add"]').trigger('click')
    await flushPromises()
    expect(bodyHas('[data-testid="group-by-add-popover"]')).toBe(true)
    // the Label group is reachable in the nav...
    bodyQ('[data-testid="group-by-add-nav-label"]').click()
    await flushPromises()
    // ...and label.serial is offered
    const field = bodyQ('[data-testid="group-by-add-field-label.serial"]')
    expect(field.textContent).toContain('serial')
    // picking it writes the URL
    field.click()
    await flushPromises()
    expect(router.currentRoute.value.query.group_by).toBe('label.serial')
    wrapper.unmount()
  })

  it('typed autocomplete search flattens the groups into one ranked list', async () => {
    const wrapper = await mountReal({})
    await wrapper.find('[data-testid="group-by-add"]').trigger('click')
    await flushPromises()
    const setSearch = (v: string) => {
      const el = bodyQ<HTMLInputElement>('[data-testid="group-by-add-search"]')
      el.value = v
      el.dispatchEvent(new Event('input'))
    }
    setSearch('seri')
    await flushPromises()
    expect(bodyQ('[data-testid="group-by-add-list"]').textContent).toContain('label.serial')
    // a miss answers honestly
    setSearch('zzznothing')
    await flushPromises()
    expect(bodyQ('[data-testid="group-by-add-list"]').textContent).toContain('No matching field')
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

  it('the wide grid\'s group headers count runs through the one helper (the fix round\'s P2): "2 test runs" and "1 test run"; the column reads "Test run" (P1-4)', async () => {
    const wrapper = await mountReal({ group_by: 'branch' })
    const counts = wrapper.findAll('.gcount').map((c) => c.text())
    expect(counts).toEqual(['2 test runs', '1 test run'])
    // the helper, at source: no inline plural left in the grouped list
    // (the fix round's P2), the wide header and the narrow meta alike
    expect(groupedVue.includes("test run{{"), 'no inline plural in the grouped list').toBe(false)
    expect(groupedVue.includes('pluralize('), 'the helper spells the count').toBe(true)
    expect((groupedVue.match(/runCount\(node\.testruns\)/g) ?? []).length, 'both group headers (the wide cell and the narrow meta) call it').toBe(2)
    expect(wrapper.findAll('thead th').map((h) => h.text())).toContain('Test run')
    expect(wrapper.findAll('thead th').map((h) => h.text()).some((t) => /testrun/i.test(t)), 'no "TestRun" in a header').toBe(false)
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

describe('the grouped list below 1024 (add-ui-page-anatomy task 2.A1, D4 / R-U6): two-line rows, never a sideways table', () => {
  /** the narrow tier through a steered MediaQueryList (the viewport.spec
   *  pattern: one mql per query) */
  function stubNarrow() {
    const mql = (matches: boolean) => ({
      matches,
      addEventListener: () => {},
      removeEventListener: () => {},
    })
    vi.stubGlobal('matchMedia', vi.fn((query: string) => (query.includes('max-width: 640px)') ? mql(false) : mql(true))))
  }

  it('each group is a two-line header row (the group as the title, its run count as the meta); expanding mounts two-line run rows', async () => {
    stubNarrow()
    const wrapper = await mountReal({ group_by: 'branch' })
    expect(wrapper.find('table').exists()).toBe(false)
    const list = wrapper.find('ul[data-testid="grouped-rows"]')
    expect(list.exists()).toBe(true)
    const heads = list.findAll('li.ghead-li')
    expect(heads).toHaveLength(2)
    expect(heads[0]!.find('.tor-list-row-title').text()).toContain('main')
    expect(heads[0]!.find('.tor-list-row-meta').text()).toBe('2 test runs')
    expect(heads[0]!.find('.tor-list-row-counts .counters').exists()).toBe(true)
    expect(heads[0]!.find('[data-testid="group-rate"]').exists()).toBe(true)
    expect(heads[0]!.findAll('.tor-list-row-line')).toHaveLength(2)
    // collapsed: no run rows yet
    expect(list.findAll('li.tor-list-row[data-testrun]')).toHaveLength(0)
    // expand the first group: its two runs mount as the shared two-line row
    await heads[0]!.find('[data-testid="group-toggle-main"]').trigger('click')
    await flushPromises()
    const rows = list.findAll('li.tor-list-row[data-testrun]')
    expect(rows).toHaveLength(2)
    expect(rows[0]!.classes()).toContain('is-two-line')
    // the shared row's recipe (the fix round's P1-1): the ref on line 1
    // (the id part), the human title's slot on line 2 with the counts
    expect(rows[0]!.findAll('.tor-list-row-line')[0]!.find('.tor-list-row-id a.ref').exists()).toBe(true)
    expect(rows[0]!.findAll('.tor-list-row-line')[0]!.find('.tor-list-row-title').exists()).toBe(false)
    expect(rows[0]!.findAll('.tor-list-row-line')[1]!.find('.tor-list-row-title').exists()).toBe(true)
    expect(rows[0]!.find('.tor-list-row-counts .counters').exists()).toBe(true)
    // the triage chips are the one family (RunTriage), inside the row's second line
    expect(rows[0]!.find('.tor-list-row-counts .run-triage').exists()).toBe(true)
    // the group headers' run count through the one helper (the fix
    // round's P2): the two-run group and the one-run group
    expect(heads[0]!.find('.tor-list-row-meta').text()).toBe('2 test runs')
    expect(heads[1]!.find('.tor-list-row-meta').text()).toBe('1 test run')
    wrapper.unmount()
  })

  it('a grouped narrow row OPENS its report like the flat list\'s (the fix round\'s P1-6): Enter or Space on the focused row, a click on its body', async () => {
    stubNarrow()
    const wrapper = await mountReal({ group_by: 'branch' })
    const list = wrapper.find('ul[data-testid="grouped-rows"]')
    await list.find('[data-testid="group-toggle-main"]').trigger('click')
    await flushPromises()
    const rows = list.findAll('li.tor-list-row[data-testrun]')
    expect(rows.length).toBeGreaterThan(0)
    // the row is a tab stop that DOES something: Enter routes to the report
    ;(rows[0]!.element as HTMLElement).focus()
    await rows[0]!.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.params.testrunId).toBe(rows[0]!.attributes('data-testrun'))
    expect(router.currentRoute.value.path).toBe('/projects/demo/testruns/m-new/report')
    // back on the list (a fresh mount: the group is collapsed again): a
    // click on the row body opens too
    await router.push('/projects/demo/testruns?group_by=branch')
    await flushPromises()
    const list2 = wrapper.find('ul[data-testid="grouped-rows"]')
    await list2.find('[data-testid="group-toggle-main"]').trigger('click')
    await flushPromises()
    const again = list2.findAll('li.tor-list-row[data-testrun]')
    expect(again.length).toBeGreaterThan(0)
    await again[0]!.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/projects/demo/testruns/m-new/report')
    wrapper.unmount()
  })

  it('UNDER LATEST-PER-GROUP the header\'s second line is the recency ALONE (the second fix round\'s P2): the newest run\'s counters and rate are the row beneath, never repeated above it; the notes start at the ref x through the same sizer the rows\' status part takes; the group value is the palette\'s word', async () => {
    stubNarrow()
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const p = String(path)
      const params = opts?.params ?? {}
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.includes('/property-keys')) return { data: [] }
      if (p.includes('/settings/filter-groups')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      if (p.endsWith('/testruns') && params.group_by)
        return { data: [{ group: { verdict: 'no-results' }, testruns: 2, counters: { passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0 }, successRatio: null }], groupBy: ['verdict'], page: { total: 1 } }
      if (p.endsWith('/testruns')) return { data: [MAIN_NEW], page: { total: 1 } }
      return { data: [] }
    })
    const wrapper = await mountReal({ group_by: 'verdict', latest_per_group: '1' })
    await flushPromises()
    const head = wrapper.find('li.ghead-li')
    // the group value: the palette\'s word (mono kept), the key raw
    expect(head.find('.gval').text()).toBe('no results')
    expect(head.attributes('data-group')).toBe('no-results')
    // the second line is the recency alone: no aggregate bar, no rate
    // (the row beneath carries the newest run\'s own)
    const second = head.find('.tor-list-row-counts')
    expect(second.text()).toMatch(/^last run /)
    expect(second.find('.counters').exists(), 'no counter bar repeated above the row').toBe(false)
    expect(second.find('[data-testid="group-rate"]').exists(), 'no rate repeated above the row').toBe(false)
    expect(head.findAll('.tor-list-row-line')).toHaveLength(2)
    // the row beneath keeps its counters and its rate
    const row = wrapper.find('li.tor-list-row[data-testrun]')
    expect(row.find('.rl-counts .counters').exists()).toBe(true)
    expect(row.find('.rl-rate').exists()).toBe(true)
    // the note starts at the ref x: the same widest-verdict sizer the rows'
    // status part takes, laid invisibly before the note\'s text
    const note = wrapper.find('li.gnote-li.more')
    expect(note.exists(), 'the Show-all note renders for a multi-run group').toBe(true)
    const fit = note.find('.gnote-fit')
    expect(fit.exists(), 'the sizer leads the note').toBe(true)
    expect(fit.attributes('aria-hidden')).toBe('true')
    expect(fit.find('.tor-status-label').text()).toBe('no results')
    expect(note.find('.gnote-fit + .gnote [data-testid="group-show-all"]').exists(), 'the verb follows the sizer').toBe(true)
    // at source: the sizer is the rows' one definition, the note li is a
    // flex row at the row's leading with the row's line gap
    expect(groupedVue.includes("from './widestVerdict'"), 'the notes share the rows\' sizer').toBe(true)
    expect(ruleBody(groupedVue, '.gnote-li').includes('display: flex'), 'the note li is a flex row').toBe(true)
    expect(ruleBody(groupedVue, '.gnote-li').includes('padding: 6px var(--tor-space-3) 6px var(--tor-space-2)'), 'the note li leads at the row\'s leading (the space-2 token)').toBe(true)
    expect(ruleBody(groupedVue, '.gnote-li .gnote-fit').includes('visibility: hidden'), 'the sizer is invisible, its width kept').toBe(true)
    wrapper.unmount()
  })

  it('the empty group\'s note reads "no test runs match in this group" (two words: the copy ruling, design 5, at this tier too)', async () => {
    stubNarrow()
    // the dev group's rows fetch answers empty: the honest note, never the lie
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const p = String(path)
      const params = opts?.params ?? {}
      if (p.includes('/settings/label-kinds'))
        return { data: [{ kind: 'serial', displayName: 'Serial', hidden: false, status: 'confirmed' }] }
      if (p.endsWith('/testruns') && params.group_by)
        return { data: GROUPS, groupBy: [String(params.group_by)], page: { total: GROUPS.length } }
      if (p.endsWith('/testruns') && String(params.filter ?? '').includes('dev')) return { data: [], page: { total: 0 } }
      if (p.endsWith('/testruns')) return { data: [MAIN_NEW], page: { total: 1 } }
      return { data: [] }
    })
    const wrapper = await mountReal({ group_by: 'branch' })
    const dev = wrapper.find('li.ghead-li[data-group="dev"]')
    expect(dev.exists()).toBe(true)
    await dev.find('[data-testid="group-toggle-dev"]').trigger('click')
    await flushPromises()
    const note = wrapper.find('ul[data-testid="grouped-rows"] > li.gnote-li .gnote')
    expect(note.exists(), 'the empty group renders its note as a list item').toBe(true)
    expect(note.text()).toBe('no test runs match in this group')
    wrapper.unmount()
  })
})
