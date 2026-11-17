/**
 * TestRunReportView spec (openspec add-report-redesign): THE two-panel
 * report — the URL law, the layout contract, the filter cluster, the
 * hide confirmation, and the legacy redirect.
 *
 *   URL law    /projects/{p}/testruns/{id}/report renders the report
 *              bare (own viewport); a #<hash> selects that result
 *              (local hit + fetch-by-id); selecting writes the hash via
 *              replaceState (no history spam).
 *   layout     left-only header (Overview button + 3-dot menu), the
 *              big "Select a test" empty state, prev/next pager over
 *              the browse set, full-size/external disabled until a
 *              selection exists.
 *   filters    status counts + Retry/Flaky compose the tree's
 *              server-side filter; search switches to the flat list;
 *              tag tokens render as chips IN the bar; the Transition
 *              dropdown derives kinds from case history (bounded).
 *   hide       the 3-dot menu holds Hide (NEVER delete); hiding ALWAYS
 *              confirms, then navigates back to the run overview.
 *   redirect   the legacy /testruns/{id}/report SPA mount resolves the
 *              project and lands on the project-scoped URL (hash
 *              preserved; ?layout=single maps to the external view).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
// jsdom has no canvas — the composed overview pane's VChart stubs out
// (report-ux-refinements item 2: the overview now mounts inside the
// report view, so every report-mounting spec needs the stub)
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import("vue")
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref("tor-light") })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: "test-font" }, useChartTheme, SERIES_EMPHASIS: { emphasis: { focus: "series" }, blur: { itemStyle: { opacity: 0.55 } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultItem, RunGlobalsSection, TestRunDetail, TreeNode, TreeResult } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
// PRE-LOAD the lazy route targets: navigating onto a lazy route from a
// click needs the module chain resolved (cached = instant navigation)
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')

const TESTRUN = 'l1'
const PROJECT = 'demo'

const run: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 2, failed: 1, broken: 1, skipped: 0, unknown: 0, total: 4, flaky: 1, newFails: 1 },
  properties: { 'executor.name': 'demo', 'env.browser': 'chromium' },
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})

const rows: ResultItem[] = [
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed', isLatest: true, message: 'Connection timeout after 30s' }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed', isLatest: true }),
  mk({ id: 'rc', caseId: 'case-c', name: 'test_flaky', status: 'passed', flaky: true }),
  mk({ id: 'rd', caseId: 'case-d', name: 'test_broken', status: 'broken', retryOf: 'rz', message: 'assertion failed: expected 4 got 5' }),
]

/** a two-root tree: one failing group (leaf level = results), one passing */
const groupNode = (name: string, failed: number, passed: number): TreeNode => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: failed + passed, passed, failed, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const treeRoot = (): { data: TreeResult } => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
    children: [groupNode('Failing suite', 1, 0), groupNode('Passing suite', 0, 2)],
    truncated: false, totalChildren: 2, results: 4,
  },
})
const treeChildren = (node: string): { data: TreeResult } => {
  const name = decodeURIComponent(node.replace(/^g:/, ''))
  const kids: TreeNode[] =
    name === 'Failing suite'
      ? [rows[0]!, rows[1]!].map((r) => ({ type: 'result' as const, key: r.id, name: r.name ?? '', path: `${node}/${r.id}`, counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: r }))
      : [rows[2]!, rows[3]!].map((r) => ({ type: 'result' as const, key: r.id, name: r.name ?? '', path: `${node}/${r.id}`, counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: r }))
  return { data: { groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: name, children: kids, truncated: false, totalChildren: kids.length, results: kids.length } }
}

const searchIndex = [
  { id: 'ra', name: 'test_login', fullName: 'test_demo#test_login', labels: 'env:staging staging tag:smoke smoke' },
  { id: 'rb', name: 'test_cart', fullName: 'test_demo#test_cart', labels: 'env:staging staging' },
]

/** the synthesized per-result doc (the detail pane's one fetch) — enough
 *  shape for the tag chips: the item-11 popup wiring test reads it */
const detailDoc = {
  id: 'ra',
  name: 'test_login',
  fullName: 'test_demo#test_login',
  status: 'failed',
  start: 100,
  stop: 105,
  duration: 5,
  historyId: 'h1',
  labels: [{ name: 'tag', value: 'smoke' }],
  groupedLabels: { tag: ['smoke'] },
  parameters: [],
  links: [],
}

/** the run detail envelope's globals section (add-run-artifacts): a
 *  per-test override; null keeps the key ABSENT from the envelope
 *  (the clean-run case the fold must not render for) */
let runGlobalsSection: RunGlobalsSection | null = null

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      // arrays serialize as REPEATED params (the order chain) — same
      // shape the real client builds (ux-overhaul P1-9)
      if (Array.isArray(v)) {
        for (const item of v) eff.searchParams.append(k, String(item))
      } else if (v !== undefined) {
        eff.searchParams.set(k, String(v))
      }
    }
    const u = eff.toString()
    if (u.includes('/document')) {
      // per-result: only ra carries the tag (the popup wiring test);
      // every other result gets its own name (the pager/name tests)
      const rid = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      if (rid === 'ra') return detailDoc
      const row = rows.find((r) => r.id === rid)
      return { ...detailDoc, id: rid, name: row?.name ?? '', labels: [], groupedLabels: {} }
    }
    if (u.includes('/results/tree') && eff.searchParams.get('node')) return treeChildren(eff.searchParams.get('node')!)
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return searchIndex
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/testcases/') && u.includes('/results')) {
      // case history: this run's attempt first, a prior run's second
      const caseId = u.split('/testcases/')[1]?.split('/results')[0] ?? ''
      const mine = rows.find((r) => r.caseId === caseId) ?? rows[0]!
      return {
        data: [
          { id: mine.id, status: mine.status, testrun: { id: TESTRUN } },
          { id: `prior-${caseId}`, status: 'passed', testrun: { id: 'lprior' } },
        ],
        page: { total: 2 },
      }
    }
    if (u.includes(`/testruns/${TESTRUN}/results`) && u.includes('api')) {
      const flt = eff.searchParams.get('filter') ?? ''
      if (flt.startsWith('id==')) {
        const rid = decodeURIComponent(flt.slice(4))
        return { data: rows.filter((r) => r.id === rid), page: { total: 1 } }
      }
      if (flt.startsWith("message~='")) {
        // the server's FTS word-prefix contains, approximated by the
        // mock: every whitespace term of the phrase appears in the
        // message text (case-insensitive)
        const term = flt.slice("message~='".length, -1).replace(/\\'/g, "'").replace(/\\\\/g, '\\')
        const toks = term.toLowerCase().split(/\s+/).filter(Boolean)
        const hit = rows.filter((r) => {
          const m = (r.message ?? '').toLowerCase()
          return m !== '' && toks.every((t) => m.includes(t))
        })
        return { data: hit, page: { limit: 500, offset: 0, total: hit.length } }
      }
      return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) {
      // the detail envelope: the run under `data`, the globals section
      // under its own key ONLY when the run carries one
      return runGlobalsSection ? { data: run, globals: runGlobalsSection } : { data: run }
    }
    return { data: {} }
  })
}

async function mountReport(path = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  // the view's hash semantics read the ROUTE (review fix 1) — pushing
  // the full path (hash included) is all the harness needs now
  await router.push(path)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

beforeEach(() => {
  setActivePinia(createPinia())
  runGlobalsSection = null
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the Failures tab (failures-by-reason over the projection, add-analytics-foundations §4)', () => {
  /** route the failure-groups fetch through the standard mock with a
   *  per-test answer (the catch-all would swallow the endpoint) */
  function mockFailureGroups(answer: () => unknown) {
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/failure-groups')) return answer()
      return inner(u, opts as never)
    })
  }

  /** the tab data lands through the view's 250ms debounced watcher —
   *  wait it out on the real clock (the harness has no fake timers) */
  const settleTabData = () => new Promise((r) => setTimeout(r, 320))

  // the pane-tab pick persists in sessionStorage per project; leaving
  // 'failures' behind flips every LATER test's default panel away from
  // Summary (order pollution — this describe owns its cleanup)
  afterEach(() => sessionStorage.clear())

  it('degrades honestly on 404: the not-mounted copy, no error banner, the tab stays navigable', async () => {
    mockFailureGroups(() => {
      throw Object.assign(new Error('not found'), { status: 404 })
    })
    const { w } = await mountReport()
    const tab = w.find('[data-testid="pane-tab-failures"]')
    expect(tab.exists()).toBe(true)
    await tab.trigger('click')
    await settleTabData()
    const panel = w.find('[data-testid="pane-panel-failures"]')
    expect(panel.find('[data-testid="failures-not-mounted"]').exists()).toBe(true)
    expect(panel.text()).toContain('not mounted')
    // honest degrade, never an alarm: no failed-family error state
    expect(panel.find('[data-testid="failures-error"]').exists()).toBe(false)
    w.unmount()
  })

  it('serves groups when the route answers: representative message, count, since, and the counter badge', async () => {
    mockFailureGroups(() => ({
      data: [
        {
          messageKey: 'aaaa1111', status: 'failed', message: 'Connection refused: 127.0.0.1:5432',
          count: 4, since: 100, sinceRun: 'l0', resultIds: ['ra', 'rb'],
        },
        {
          messageKey: 'bbbb2222', status: 'broken', message: 'element not found: #checkout',
          count: 1, since: 150, defectId: 'def_1', resultIds: ['rd'],
        },
      ],
    }))
    const { w } = await mountReport()
    // the fetch is LAZY (fix round): opening the tab is what fires it —
    // only then does the Counter island know the group count
    await w.find('[data-testid="pane-tab-failures"]').trigger('click')
    await settleTabData()
    const tab = w.find('[data-testid="pane-tab-failures"]')
    // the Counter island carries the group count (TrTabs parity)
    expect(tab.text()).toContain('2')
    const rowsEls = w.findAll('[data-testid^="failure-group-"]')
    expect(rowsEls).toHaveLength(2)
    expect(rowsEls[0].text()).toContain('Connection refused')
    expect(rowsEls[0].text()).toContain('4×')
    expect(rowsEls[0].text()).toContain('since')
    // the title carries the full story: first-seen run + the defect link
    expect(rowsEls[0].attributes('title')).toContain('run l0')
    expect(rowsEls[1].attributes('title')).toContain('linked defect def_1')
    w.unmount()
  })

  it('the drill-down opens the representative result as a shareable hash selection', async () => {
    mockFailureGroups(() => ({
      data: [
        { messageKey: 'aaaa1111', status: 'failed', message: 'boom', count: 2, since: 100, resultIds: ['rd'] },
      ],
    }))
    const { w, router } = await mountReport()
    await w.find('[data-testid="pane-tab-failures"]').trigger('click')
    await settleTabData()
    await w.find('[data-testid="failure-group-aaaa1111"]').trigger('click')
    await flushPromises()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#rd')
    w.unmount()
  })

  it('a run without failures serves the honest empty copy (no fetch spin, no groups)', async () => {
    mockFailureGroups(() => {
      throw new Error('must not be called: no failures to group')
    })
    const clean: TestRunDetail = {
      ...run,
      verdict: 'passed',
      counters: { passed: 4, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 4, flaky: 0 },
    }
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api') && !u.includes('/results') && !u.includes('/report')) {
        return { data: clean }
      }
      return inner(u, opts as never)
    })
    const { w } = await mountReport()
    await settleTabData()
    await w.find('[data-testid="pane-tab-failures"]').trigger('click')
    const panel = w.find('[data-testid="pane-panel-failures"]')
    expect(panel.text()).toContain('No failures in this run')
    w.unmount()
  })

  it('the fetch is LAZY: nothing fires until the tab is first opened (fix round — no 404 per view on route-less servers)', async () => {
    // the journey suite asserts ZERO failed fetches on every page — an
    // eager fetch against a server without the read route would 404 on
    // every run-with-failures view. Pin the laziness at unit level.
    let calls = 0
    mockFailureGroups(() => {
      calls++
      return { data: [] }
    })
    const { w } = await mountReport()
    await settleTabData()
    // boot + the full [run, results] fan-out settle: the Failures tab
    // was never opened — the endpoint must stay untouched
    expect(calls).toBe(0)
    await w.find('[data-testid="pane-tab-failures"]').trigger('click')
    await settleTabData()
    expect(calls).toBeGreaterThan(0)
    w.unmount()
  })

  it('a non-404 failure surfaces the inline error with a Retry that refetches (fix round: the 500 path)', async () => {
    let broken = true
    mockFailureGroups(() => {
      if (broken) throw Object.assign(new Error('upstream exploded'), { status: 500 })
      return { data: [{ messageKey: 'cccc3333', status: 'failed', message: 'boom', count: 1, since: 100, resultIds: ['ra'] }] }
    })
    const { w } = await mountReport()
    await w.find('[data-testid="pane-tab-failures"]').trigger('click')
    await settleTabData()
    const panel = w.find('[data-testid="pane-panel-failures"]')
    const err = panel.find('[data-testid="failures-error"]')
    // the inline error block: role=alert, the server's message — and
    // NOT the 404 not-mounted copy (a 500 is a runtime failure)
    expect(err.exists()).toBe(true)
    expect(err.attributes('role')).toBe('alert')
    expect(err.text()).toContain('upstream exploded')
    expect(panel.find('[data-testid="failures-not-mounted"]').exists()).toBe(false)
    // Retry refetches: the server heals → the rows land, the error clears
    broken = false
    await err.find('button.rp-inline-retry').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="failures-error"]').exists()).toBe(false)
    expect(w.findAll('[data-testid^="failure-group-"]')).toHaveLength(1)
    expect(w.find('[data-testid="failure-group-cccc3333"]').text()).toContain('boom')
    w.unmount()
  })
})

describe('the URL law', () => {
  it('the report route renders WITHOUT meta.bare — the shell is derived: default ON, ?nav=0 bare (item 2)', async () => {
    // meta.bare is OFF the route (add-report-refinements item 2): the
    // app shell stays on by default; ?nav=0 derives bare in App.vue
    // (the ?embed=1 pattern — pinned in reportCompareView.spec)
    expect(routes.find((r) => r.name === 'testrun-report')?.meta?.bare).toBeUndefined()
    const { w } = await mountReport()
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true)
    w.unmount()
  })

  it('item 4 hand-off: the report route is UNCAPPED under the shell (meta.uncapped — no 1440 column cap)', async () => {
    // the shell's .content column caps at 1440 (wide: 1920) — the
    // two-panel report spans the FULL content width at any viewport
    // (item 4's absolute no-cap law at 1920 AND 2560)
    expect(routes.find((r) => r.name === 'testrun-report')?.meta?.uncapped).toBe(true)
    // the shell honors it (jsdom runs no styles — pin the class binding
    // + the rule at their source, the scrollLaw pattern)
    const appVue = readFileSync(resolve(process.cwd(), 'src/App.vue'), 'utf8')
    expect(appVue).toContain("uncapped: route.meta.uncapped === true")
    expect(appVue).toMatch(/\.content\.uncapped\s*\{[^}]*max-width:\s*none/s)
  })

  it('item 2 shell coupling: default suppresses the view ThemeToggle; the back/Overview pair is SELECTION chrome and stays in bare too', async () => {
    // DEFAULT (shell present): the topbar carries the one theme toggle
    // — the view's own ThemeToggle is SUPPRESSED, never a duplicate
    const { w } = await mountReport()
    expect(w.find('[data-testid="report-back-btn"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-overview-btn"]').exists()).toBe(true)
    expect(w.findComponent({ name: 'ThemeToggle' }).exists()).toBe(false)
    w.unmount()

    // ?nav=0 (bare): no shell — the view renders its own ThemeToggle,
    // and the back/Overview pair STAYS (report-ux-refinements item 2:
    // they close a selection / target the overview pane — report
    // controls, no longer navigation to the retired detail route)
    const bare = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report?nav=0`)
    expect(bare.w.find('[data-testid="report-back-btn"]').exists()).toBe(true)
    expect(bare.w.find('[data-testid="report-overview-btn"]').exists()).toBe(true)
    expect(bare.w.findComponent({ name: 'ThemeToggle' }).exists()).toBe(true)
    bare.w.unmount()
  })

  it('the bare /testruns/{id}/report SPA route is GONE — the legacy mounts redirect instead', () => {
    const legacy = routes.filter((r) => String(r.path).startsWith('/testruns/') && String(r.path).includes('/report'))
    // the compare harness stays; the report-style VIEW routes are gone
    expect(legacy.map((r) => r.name)).toEqual(
      expect.arrayContaining(['report-legacy', 'report-legacy-testorama', 'report-compare']),
    )
    expect(legacy.some((r) => r.name === 'report-style')).toBe(false)
    expect(legacy.some((r) => r.name === 'report-style-testorama')).toBe(false)
  })

  it('no hash: nothing selected — the OVERVIEW dashboard is the pane (item 2); the pager hides until a test is picked (P3)', async () => {
    const { w } = await mountReport()
    // P3: "N tests" next to dead arrows was noise — the pager context
    // (pos + prev/next + separator) renders only with a selection
    expect(w.find('[data-testid="report-pager-pos"]').exists()).toBe(false)
    expect(w.find('[data-testid="report-prev"]').exists()).toBe(false)
    // report-ux-refinements item 2: the overview dashboard replaces the
    // old "Select a test" empty state (Allure parity: awesome opens on
    // its overview) — the composed component, embedded
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    expect(w.find('[data-testid="show-report"]').exists()).toBe(false)
    // full-size / external stay disabled without a selection
    expect(w.find('[data-testid="report-fullsize"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-testid="report-external"]').attributes('disabled')).toBeDefined()
    w.unmount()
  })

  it('a #<hash> deep link selects that result (fetch-by-id beyond the list is the same path)', async () => {
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#rb`)
    expect(w.find('[data-testid="composed-result-detail"], [data-testid^="detail-panel"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-pager-pos"]').text()).toContain('2 / 4')
    w.unmount()
  })

  it('selecting from the tree writes the hash via router.replace (no history spam, router state intact)', async () => {
    const { w, router } = await mountReport()
    const leaf = w.findAll('.trow').find((r) => r.text().includes('test_login'))
    expect(leaf).toBeTruthy()
    await leaf!.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#ra')
    // router.replace keeps the router's own history state (review fix 2):
    // the selection wrote the hash through the ROUTER, never raw
    // history.replaceState
    expect(router.currentRoute.value.name).toBe('testrun-report')
    w.unmount()
  })

  it('a SAME-RUN hash push changes the selection (review fix 1: route.hash drives it)', async () => {
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#ra`)
    expect(w.find('[data-testid="report-pager-pos"]').text()).toContain('1 / 4')
    // exactly what a history dot / same-run history row does: same route,
    // new hash — pushState fires NO hashchange, so only a route.hash
    // watcher can see it
    await router.push({ name: 'testrun-report', params: { spaceId: 'general', project: PROJECT, testrunId: TESTRUN }, hash: '#rb' })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(w.find('[data-testid="report-pager-pos"]').text()).toContain('2 / 4')
    expect(w.find('.rp-detail-body').text()).toContain('test_cart')
    // and back: the hash emptying clears the selection — the overview
    // pane returns (the retired "Select a test" card never comes back)
    await router.push({ name: 'testrun-report', params: { spaceId: 'general', project: PROJECT, testrunId: TESTRUN }, hash: '' })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    w.unmount()
  })

  it('prev/next walk the browse set and move the selection', async () => {
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#ra`)
    expect(w.find('[data-testid="report-pager-pos"]').text()).toContain('1 / 4')
    await w.find('[data-testid="report-next"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#rb')
    await w.find('[data-testid="report-prev"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#ra')
    // keyboard: ArrowRight/ArrowLeft do the same on the right panel
    w.find('.rp-right').element.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#rb')
    w.unmount()
  })
})

describe('the run globals fold (add-run-artifacts task 5: the envelope wiring)', () => {
  it('the envelope\'s globals key renders the fold in the Summary panel: errors first, collapsed, from the detail response', async () => {
    runGlobalsSection = {
      counts: { errors: 2, attachments: 1, stdout: 1, stderr: 0, total: 4 },
      artifacts: [
        { id: 'ge1', kind: 'error', name: 'environment bootstrap failed', body: 'RuntimeError: DB unreachable', size: 31, source: 'ingested', createdAt: 1 },
        { id: 'ge2', kind: 'error', name: 'exit code 139', body: 'segfault', size: 7, source: 'cli', createdAt: 2 },
        { id: 'ga3', kind: 'attachment', name: 'ci-stdout.log', mime: 'text/plain', size: 2048, hash: 'ab12', source: 'ingested', createdAt: 3 },
        { id: 'gs4', kind: 'stdout', name: 'stdout', mime: 'text/plain; charset=utf-8', size: 96, body: 'running', source: 'cli', createdAt: 4 },
      ],
    }
    const { w } = await mountReport()
    // the Summary panel carries the fold; errors lead; both collapsed
    const fold = w.find('[data-testid="run-globals-fold"]')
    expect(fold.exists()).toBe(true)
    const heads = w.findAll('button.csec-head')
    expect(heads.length).toBe(2)
    expect(heads[0]!.text()).toContain('Global errors')
    expect(heads[0]!.attributes('aria-expanded')).toBe('false')
    expect(heads[1]!.text()).toContain('Global attachments')
    expect(heads[1]!.attributes('aria-expanded')).toBe('false')
    // the preview rides the detail response (rendered inside the
    // closed fold, no extra fetch needed to open it)
    await heads[0]!.trigger('click')
    expect(w.find('[data-testid="global-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="global-error-preview"]').text()).toContain('DB unreachable')
    w.unmount()
  })

  it('a clean run (no globals key on the envelope) renders NO fold', async () => {
    const { w } = await mountReport()
    expect(w.find('[data-testid="run-globals-fold"]').exists()).toBe(false)
    expect(w.findAll('button.csec-head').length).toBe(0)
    w.unmount()
  })
})

describe('the build chip (add-run-identity-labels fix round: build.url is INGESTED executor data)', () => {
  // build.order / build.url ride the run envelope's properties — the
  // header chip binds the url through safeHref like every other href
  // in this view (review finding 1; AGENTS rule 4: adversarial, not
  // happy path — the payloads below are run data an ATTACKER controls)
  const BASE_PROPS = { ...run.properties }

  beforeEach(() => {
    run.properties = { ...BASE_PROPS }
  })

  it('a safe https build.url renders the CI link (positive control)', async () => {
    run.properties = { ...BASE_PROPS, 'build.order': '25', 'build.url': 'https://ci.example.com/job/demo/25' }
    const { w } = await mountReport()
    const link = w.find('a.rp-build')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toBe('https://ci.example.com/job/demo/25')
    expect(link.attributes('target')).toBe('_blank')
    expect(link.text()).toContain('build 25')
    w.unmount()
  })

  it.each([
    ['javascript:alert(document.domain)', 'javascript: scheme'],
    ['data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg==', 'data: scheme'],
    [' jav\tascript:alert(1)', 'scheme hidden behind a stripped control char'],
  ])('%s (%s) renders NO anchor — the inert span chip', async (payload) => {
    run.properties = { ...BASE_PROPS, 'build.order': '25', 'build.url': payload }
    const { w } = await mountReport()
    // the payload never reaches an href: no build anchor at all
    expect(w.find('a.rp-build').exists()).toBe(false)
    expect(w.find('p.rp-meta a[href]').exists()).toBe(false)
    // the "build N ·" chip still reads — as a harmless span, no href
    const chip = w.findAll('p.rp-meta > span').find((s) => s.text().includes('build 25'))
    expect(chip).toBeTruthy()
    expect(chip!.text()).toContain('build 25 ·')
    expect(chip!.attributes('href')).toBeUndefined()
    expect(chip!.attributes('title')).toContain('build.order 25')
    w.unmount()
  })
})

describe('the left panel contract', () => {
  it('left-only header: Overview button + 3-dot menu; the run title + verdict render in the LEFT panel', async () => {
    const { w } = await mountReport()
    expect(w.find('[data-testid="report-overview-btn"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-menu"]').exists()).toBe(true)
    expect(w.find('.rp-left .rp-title').text()).toContain('Demo suite')
    w.unmount()
  })

  it('3-DOT MENU KEYBOARD + ARIA (P1-6): haspopup/expanded, menuitem roles, danger Hide, Escape closes', async () => {
    const { w } = await mountReport()
    const trigger = w.find('[data-testid="report-menu"]')
    // the trigger announces its popup and its state
    expect(trigger.attributes('aria-haspopup')).toBe('menu')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    // ArrowDown opens straight from the trigger (the WAI-ARIA menu entry)
    await trigger.trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('true')
    const items = w.findAll('.rp-menu-item')
    expect(items.length).toBe(4) // awesome / fullsize / external / hide
    expect(items.every((i) => i.attributes('role') === 'menuitem')).toBe(true)
    expect(w.find('[role="menu"][aria-label="Report actions"]').exists()).toBe(true)
    // no selection → the selection-dependent items disable
    expect(w.find('[data-testid="menu-fullsize"]').attributes('disabled')).toBeDefined()
    // Hide reads danger (destructive) — the audit's demand
    expect(w.find('[data-testid="menu-hide"]').classes()).toContain('danger')
    // Escape closes and returns focus to the trigger
    await w.find('.rp-menu').trigger('keydown', { key: 'Escape' })
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    // selecting via the real button: Hide opens the confirm dialog
    await trigger.trigger('click')
    await flushPromises()
    await w.find('[data-testid="menu-hide"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[data-testid="hide-confirm"]')).not.toBeNull()
    ;(document.body.querySelector('[data-testid="hide-cancel"]') as HTMLElement).click()
    w.unmount()
  })

  it('LEAF-ONLY SELECTION (P1-5): a tree click selects exactly ONE row — ancestors get .has-selected, never aria-selected', async () => {
    const { w } = await mountReport()
    const leaf = w.findAll('.trow').find((r) => r.text().includes('test_login'))!
    await leaf.trigger('click')
    await flushPromises()
    const selected = w.findAll('.trow').filter((r) => r.attributes('aria-selected') === 'true')
    // exactly one selected row: the leaf (the parent group used to
    // inherit aria-selected + the outline — audit S6/S11)
    expect(selected.length).toBe(1)
    expect(selected[0]!.text()).toContain('test_login')
    expect(selected[0]!.classes()).toContain('leaf')
    // the enclosing group carries the muted context treatment instead
    const group = w.findAll('.trow').find((r) => r.text().includes('Failing suite'))!
    expect(group.classes()).toContain('has-selected')
    expect(group.attributes('aria-selected')).not.toBe('true')
    expect(group.classes()).not.toContain('selected')
    w.unmount()
  })

  it('report-v3 item 2: the run-summary TABS replace v2’s collapsibles (no result tab; Summary default; panels switch)', async () => {
    const { w } = await mountReport()
    // the strip: exactly the five tabs, real tab semantics (Failures
    // = failures-by-reason over the message_key projection, §4)
    const tabs = w.findAll('[data-testid^="pane-tab-"]')
    expect(tabs.map((t) => t.attributes('data-testid'))).toEqual([
      'pane-tab-summary',
      'pane-tab-meta',
      'pane-tab-failures',
      'pane-tab-defects',
      'pane-tab-attachments',
    ])
    expect(tabs[0]!.attributes('role')).toBe('tab')
    // Summary is the DEFAULT for a run WITH results (the spec
    // scenario; a resultless run opens on Meta — the fresh-run law’s
    // own test below) and its panel shows the pass-rate story; the
    // dropped Result section’s links live here too
    expect(tabs[0]!.attributes('aria-selected')).toBe('true')
    expect(w.find('[data-testid="pane-panel-summary"]').exists()).toBe(true)
    expect(w.find('[data-testid="pane-panel-summary"]').text()).toContain('passed')
    // NO result tab and NO v2 collapsibles anywhere
    expect(w.find('[data-testid="summary-section-result"]').exists()).toBe(false)
    expect(w.findAll('[data-testid^="summary-section-"]').length).toBe(0)
    // switching tabs swaps the panel: Meta carries the run properties
    // (the MetadataSection anatomy — env.* prefix-stripped first)
    await tabs[1]!.trigger('click')
    expect(w.find('[data-testid="pane-panel-meta"]').exists()).toBe(true)
    expect(w.find('[data-testid="run-meta-section"]').exists()).toBe(true)
    expect(w.find('[data-testid="pane-panel-meta"]').text()).toContain('chromium')
    expect(w.find('[data-testid="pane-panel-meta"]').text()).toContain('executor.name')
    expect(tabs[1]!.attributes('aria-selected')).toBe('true')
    expect(tabs[0]!.attributes('aria-selected')).toBe('false')
    w.unmount()
  })

  it('report-v3 review: the tab strip is the FULL WAI-ARIA pattern — roving tabindex, ←/→/Home/End, panel linkage', async () => {
    // isolation: the previous test's tab pick persists in sessionStorage
    // (the session law) — this test pins the keyboard walk from Summary
    try {
      sessionStorage.clear()
    } catch {
      /* storage unavailable — the default stands */
    }
    const { w } = await mountReport()
    const strip = w.find('.rp-pane-tabs')
    const tab = (key: string) => w.find(`[data-testid="pane-tab-${key}"]`)
    // ROVING tabindex: the selected tab is the strip’s tab stop
    expect(tab('summary').attributes('tabindex')).toBe('0')
    expect(tab('meta').attributes('tabindex')).toBe('-1')
    // the panel is labelled by the selected tab (real id linkage)
    expect(w.find('[data-testid="pane-panel-summary"]').attributes('aria-labelledby')).toBe('pane-tab-summary')
    expect(tab('summary').attributes('id')).toBe('pane-tab-summary')
    // → moves selection + focus to Meta (automatic activation)
    await strip.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(tab('meta').attributes('aria-selected')).toBe('true')
    expect(tab('summary').attributes('aria-selected')).toBe('false')
    expect(tab('meta').attributes('tabindex')).toBe('0')
    expect(tab('summary').attributes('tabindex')).toBe('-1')
    expect(document.activeElement?.id).toBe('pane-tab-meta')
    expect(w.find('[data-testid="pane-panel-meta"]').attributes('aria-labelledby')).toBe('pane-tab-meta')
    // ← steps back to Summary; ← AGAIN wraps to the LAST tab
    await strip.trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(tab('summary').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.id).toBe('pane-tab-summary')
    await strip.trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(tab('attachments').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.id).toBe('pane-tab-attachments')
    await strip.trigger('keydown', { key: 'Home' })
    await flushPromises()
    expect(tab('summary').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.id).toBe('pane-tab-summary')
    // End lands on the last tab again
    await strip.trigger('keydown', { key: 'End' })
    await flushPromises()
    expect(tab('attachments').attributes('aria-selected')).toBe('true')
    w.unmount()
  })

  // fix-meta-tab: the fresh-run law — the owner’s "I still dont see the
  // info first when I start an upload" report. The fixtures: the shared
  // `run` (4 results) is the run-WITH-results side; these tests flip it
  // to the upload-start state (live, zero results, properties landed —
  // the never-blank-mid-flight law) and restore it after.
  const FULL_COUNTERS = { ...run.counters! }
  const asFreshLiveRun = () => {
    run.lifecycle = 'live'
    run.verdict = undefined
    run.endedAt = undefined
    run.counters = { passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0, newFails: 0, knownFails: 0 }
  }
  const asFullRun = () => {
    run.lifecycle = 'finished'
    run.verdict = 'failed'
    run.endedAt = 200
    run.counters = { ...FULL_COUNTERS }
  }

  it('fix-meta-tab: a resultless live run opens on META — the law overrides a stale session pick and never persists itself', async () => {
    try {
      sessionStorage.clear()
      // the owner’s exact scenario: an earlier run’s pick sits in the
      // session store (Summary) — the fresh run must STILL open on Meta
      sessionStorage.setItem('tor.report.paneTab:demo', 'summary')
    } catch {
      /* storage unavailable — the law still applies for this view */
    }
    asFreshLiveRun()
    const { w } = await mountReport()
    const tab = (key: string) => w.find(`[data-testid="pane-tab-${key}"]`)
    expect(tab('meta').attributes('aria-selected')).toBe('true')
    expect(w.find('[data-testid="run-meta-section"]').exists()).toBe(true)
    // the properties ARE the panel’s content: executor + env rows
    expect(w.find('[data-testid="pane-panel-meta"]').text()).toContain('executor.name')
    expect(w.find('[data-testid="pane-panel-meta"]').text()).toContain('chromium')
    // the auto-pick is not a preference: the session store keeps the
    // viewer’s own earlier pick untouched
    expect(sessionStorage.getItem('tor.report.paneTab:demo')).toBe('summary')
    w.unmount()
    asFullRun()
  })

  it('fix-meta-tab: the viewer’s click is sovereign on a fresh run — it sticks and persists', async () => {
    try {
      sessionStorage.clear()
    } catch {
      /* storage unavailable */
    }
    asFreshLiveRun()
    const { w } = await mountReport()
    await w.find('[data-testid="pane-tab-summary"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="pane-tab-summary"]').attributes('aria-selected')).toBe('true')
    expect(sessionStorage.getItem('tor.report.paneTab:demo')).toBe('summary')
    w.unmount()
    asFullRun()
  })

  it('status count toggles + Retry/Flaky compose the TREE filter server-side', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="status-failed"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="quick-retry"]').trigger('click')
    await w.find('[data-testid="quick-flaky"]').trigger('click')
    await flushPromises()
    const treeCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree'))
    const last = treeCalls.at(-1)!
    const params = (last[1] as { params?: Record<string, string | undefined> })?.params
    expect(params?.filter).toBe('status==failed;retry==true;flaky==true')
    // Clear resets every quick filter + the status row
    await w.find('[data-testid="quick-clear"]').trigger('click')
    await flushPromises()
    const after = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).at(-1)!
    expect(((after[1] as { params?: Record<string, string | undefined> })?.params)?.filter).toBeUndefined()
    w.unmount()
  })

  it('RUN ORDER = EXECUTION ORDER: the list request chains start:asc + seq tiebreak (the sort DATA BUG fix)', async () => {
    const { w } = await mountReport()
    const listCalls = apiMock.mock.calls.filter(([u]) =>
      String(u).includes(`/testruns/${TESTRUN}/results`) && !String(u).includes('/tree') && !String(u).includes('/attachments'))
    const params = (listCalls[0]![1] as { params?: { order?: string[] } })?.params
    // never bare seq (ingest order): the watcher's upload batches land
    // files out of execution order — start is the true source, seq the
    // tiebreak (awesome's orderedLatest, demo run #20 pin)
    expect(params?.order).toEqual(['start:asc', 'seq:asc'])
    w.unmount()
  })

  it('the status row: ONE control with FILLED count badges + the inline Sort-by trigger (P1-9)', async () => {
    const { w } = await mountReport()
    // badges carry the status color (no dot spans anymore)
    const badges = w.findAll('.rp-badge')
    expect(badges.length).toBe(5) // Total Failed Broken Passed Skipped
    expect(badges[0]!.classes()).toContain('total')
    expect(badges[1]!.classes()).toContain('failed')
    // badges carry the status color — no dot spans in the status row
    // (the verdict chip elsewhere in the header keeps its own dot)
    expect(w.find('.rp-statusrow .tor-status-dot').exists()).toBe(false)
    // the Sort-by trigger rides INLINE at the quick-row's right end (the
    // full-width Order row is gone)
    const sort = w.find('[data-testid="report-order"]')
    expect(sort.exists()).toBe(true)
    expect(sort.element.closest('.rp-quick')).not.toBeNull()
    expect(w.find('.rp-orderrow').exists()).toBe(false)
    // its menu flips the order and refetches with the new key
    await sort.trigger('click')
    await flushPromises()
    const nameAsc = w.find('[data-testid="order-name:asc"]')
    expect(nameAsc.exists()).toBe(true)
    await nameAsc.trigger('click')
    await flushPromises()
    const listCalls = apiMock.mock.calls.filter(([u]) =>
      String(u).includes(`/testruns/${TESTRUN}/results`) && !String(u).includes('/tree') && !String(u).includes('/attachments'))
    const params = (listCalls.at(-1)![1] as { params?: { order?: string[] } })?.params
    expect(params?.order).toEqual(['name:asc'])
    w.unmount()
  })

  it('search switches to the flat list and matches names; tag tokens render as chips IN the bar', async () => {
    const { w } = await mountReport()
    const input = w.find('[data-testid="filter-input"]')
    await input.setValue('login')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    // flat mode: the tree hides, the flat rows carry the matches
    expect(w.find('.rp-flat').exists()).toBe(true)
    expect(w.findAll('.rp-flat .trow').length).toBe(1)
    expect(w.find('.rp-flat').text()).toContain('test_login')

    // typed terms ACCUMULATE (the bar's combine law): drop the word
    // chip first, then the tag token becomes a label.<kind> chip pair
    await w.findAll('.tok.value').find((t) => t.text().includes('login'))!.find('.tok-xbtn').trigger('click')
    await flushPromises()
    await input.setValue('env:staging')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    const field = w.findAll('.tok.field').find((t) => t.text().includes('label.env'))
    expect(field).toBeTruthy()
    const value = w.findAll('.tok.value').find((t) => t.text().includes('staging'))
    expect(value).toBeTruthy()
    expect(w.findAll('.rp-flat .trow').length).toBe(2) // both carry env:staging
    // the value chip × removes the condition
    await value!.find('.tok-xbtn').trigger('click')
    await flushPromises()
    expect(w.findAll('.tok.value').some((t) => t.text().includes('staging'))).toBe(false)
    w.unmount()
  })

  it('the tags menu lists the run’s label vocabulary and adds a chip', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="report-tags-btn"]').trigger('click')
    await flushPromises()
    const items = w.findAll('.rp-search .rp-pop-item')
    expect(items.length).toBeGreaterThan(0)
    expect(items[0]!.text()).toContain('env:staging')
    await items[0]!.trigger('click')
    await flushPromises()
    const field = w.findAll('.tok.field').find((t) => t.text().includes('label.env'))
    expect(field).toBeTruthy()
    expect(w.findAll('.tok.value').some((t) => t.text().includes('staging'))).toBe(true)
    w.unmount()
  })

  it('the message dimension rides the WIRE: message: terms filter server-side and render as chips', async () => {
    const { w } = await mountReport()
    const input = w.find('[data-testid="filter-input"]')
    // a bare term: chip + the flat fetch carries the message~= predicate
    await input.setValue('message:timeout')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(w.findAll('.tok.field').some((t) => t.text().includes('message'))).toBe(true)
    expect(w.findAll('.tok.value').some((t) => t.text().includes('timeout'))).toBe(true)
    const listCalls = apiMock.mock.calls.filter(([u]) =>
      String(u).includes(`/testruns/${TESTRUN}/results`) && !String(u).includes('/tree') && !String(u).includes('/attachments') && !String(u).includes('/document'))
    const params = (listCalls.at(-1)![1] as { params?: { filter?: string } })?.params
    expect(params?.filter).toBe("message~='timeout'")
    // the WIRE resolved the match (the mock answers the filter): the
    // failed timeout row is in, the assertion row and message-less rows out
    expect(w.findAll('.rp-flat .trow').length).toBe(1)
    expect(w.find('.rp-flat').text()).toContain('test_login')
    // the value chip × clears the token (and the wire filter with it)
    await w.findAll('.tok.value').find((t) => t.text().includes('timeout'))!.find('.tok-xbtn').trigger('click')
    await flushPromises()
    expect(w.findAll('.tok.value').some((t) => t.text().includes('timeout'))).toBe(false)
    w.unmount()
  })

  it('a quoted message phrase is ONE token: message:"connection timeout" chips once, filters on the phrase', async () => {
    const { w } = await mountReport()
    const input = w.find('[data-testid="filter-input"]')
    await input.setValue('message:"connection timeout" login-word')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    // one message chip (the phrase), the free word beside it
    const msgChips = w.findAll('.tok.value').filter((t) => t.text().includes('connection timeout'))
    expect(msgChips.length).toBe(1)
    expect(w.findAll('.tok.field').some((t) => t.text().includes('name'))).toBe(true)
    const listCalls = apiMock.mock.calls.filter(([u]) =>
      String(u).includes(`/testruns/${TESTRUN}/results`) && !String(u).includes('/tree') && !String(u).includes('/attachments') && !String(u).includes('/document'))
    const params = (listCalls.at(-1)![1] as { params?: { filter?: string } })?.params
    expect(params?.filter).toBe("message~='connection timeout'")
    w.unmount()
  })

  it('the suggestion menu’s message lane lists the failure census and adds a quoted chip', async () => {
    // route failure-groups through the standard mock (the catch-all
    // would swallow the endpoint) — two groups, count-ordered
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/failure-groups'))
        return {
          data: [
            { messageKey: 'k1', status: 'failed', message: 'Connection timeout after 30s', count: 7, since: 1, resultIds: [] },
            { messageKey: 'k2', status: 'failed', message: 'assertion failed: expected 4 got 5', count: 2, since: 1, resultIds: [] },
          ],
        }
      return inner(u, opts as never)
    })
    const { w } = await mountReport()
    await w.find('[data-testid="report-tags-btn"]').trigger('click')
    await flushPromises()
    // the message lane renders under its own header, count-ordered
    const pop = w.find('.rp-search .rp-pop')
    expect(pop.text()).toContain('failure messages')
    const msgItems = pop.findAll('.rp-pop-item').filter((el) => el.text().includes('timeout'))
    expect(msgItems.length).toBe(1)
    expect(msgItems[0]!.text()).toContain('7')
    // click adds the quoted phrase chip + the wire predicate
    await msgItems[0]!.trigger('click')
    await flushPromises()
    expect(w.findAll('.tok.field').some((t) => t.text().includes('message'))).toBe(true)
    expect(w.findAll('.tok.value').some((t) => t.text().includes('Connection timeout'))).toBe(true)
    const listCalls = apiMock.mock.calls.filter(([u]) =>
      String(u).includes(`/testruns/${TESTRUN}/results`) && !String(u).includes('/tree') && !String(u).includes('/attachments') && !String(u).includes('/document'))
    const params = (listCalls.at(-1)![1] as { params?: { filter?: string } })?.params
    expect(params?.filter).toBe("message~='Connection timeout after 30s'")
    w.unmount()
  })

  it('the Transition dropdown derives kinds from case history and filters the flat list', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="quick-transition"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="transition-regressed"]').trigger('click')
    await flushPromises()
    // case history was consulted (bounded fan-out over the results' cases)
    const histCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/testcases/') && String(u).includes('/results'))
    expect(histCalls.length).toBeGreaterThan(0)
    // ra (failed now, prior passed) is the regressed one
    expect(w.findAll('.rp-flat .trow').length).toBe(1)
    expect(w.find('.rp-flat').text()).toContain('test_login')
    w.unmount()
  })
})

describe('hide — 3-dot menu, ALWAYS a confirmation, navigate to the overview', () => {
  it('the menu holds Hide and NEVER delete; hiding confirms then lands on the run overview', { timeout: 90_000 }, async () => {
    const { w, router } = await mountReport()
    // the menu options: awesome/fullsize/external/hide — no delete
    const text = w.text()
    expect(text).not.toContain('Delete run')

    // open the menu → Hide → the confirmation dialog appears FIRST
    await w.find('[data-testid="report-menu"]').trigger('click')
    await flushPromises()
    // NDropdown portals its options; drive the handler via the menu API
    // (the menu item is a portal node — assert the dialog contract after
    // the store-level action instead of clicking portaled DOM)
    const view = w.vm as unknown as { onMenu?: (k: string) => void }
    expect(typeof view.onMenu).toBe('function')
    ;(view as { onMenu: (k: string) => void }).onMenu('hide')
    await flushPromises()
    // NModal teleports to body — the dialog lives OUTSIDE w's subtree
    expect(document.body.querySelector('[data-testid="hide-confirm"]')).not.toBeNull()
    expect(document.body.querySelector('[data-testid="hide-cancel"]')).not.toBeNull()

    // cancel first: nothing happened (the dialog lives at body level)
    ;(document.body.querySelector('[data-testid="hide-cancel"]') as HTMLElement).click()
    await flushPromises()
    expect(document.body.querySelector('[data-testid="hide-confirm"]')).toBeNull()
    expect(apiMock.mock.calls.some(([u, o]) => String(u).includes('/hide') && !!o)).toBe(false)

    // again → confirm: the POST fires, then the overview route
    ;(view as { onMenu: (k: string) => void }).onMenu('hide')
    await flushPromises()
    ;(document.body.querySelector('[data-testid="hide-confirm"]') as HTMLElement).click()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const hideCall = apiMock.mock.calls.find(([u, o]) => String(u).endsWith(`/testruns/${TESTRUN}/hide`) && !!o)
    expect(hideCall).toBeTruthy()
    expect((hideCall![1] as { method?: string })?.method).toBe('POST')
    // review fix 3: land on the TEST RUNS LIST (never the hidden run's
    // maintainer-gated detail page), via replace — Back must not return
    // to the hidden report
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(router.currentRoute.value.path).toBe(`/spaces/general/projects/${PROJECT}/testruns`)
    w.unmount()
  })
})

describe('beyond-Allure views', () => {
  it('full-size opens a centered dialog with ONLY the details', async () => {
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#rb`)
    await w.find('[data-testid="report-fullsize"]').trigger('click')
    await flushPromises()
    // teleported to body (NModal)
    const dialog = document.body.querySelector('.rp-fullsize')
    expect(dialog).not.toBeNull()
    expect(dialog?.querySelector('[data-testid="fullsize-close"]')).not.toBeNull()
    ;(dialog?.querySelector('[data-testid="fullsize-close"]') as HTMLElement).click()
    await flushPromises()
    expect(document.body.querySelector('.rp-fullsize')).toBeNull()
    w.unmount()
  })

  it('open-external navigates to the chrome-free route', async () => {
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#rb`)
    await w.find('[data-testid="report-external"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('report-external')
    expect(router.currentRoute.value.params.resultId).toBe('rb')
    w.unmount()
  })
})

describe('the legacy redirect', () => {
  it('/testruns/{id}/report resolves the project then replaces onto the project-scoped URL (hash preserved)', async () => {
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/report/testorama/summary.json')) return { testorama: { project: PROJECT } }
      // the projects listing (the redirect's space resolution) reads
      // env.data as an ARRAY — the generic fallback answers the empty one
      return { data: [] }
    })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`/testruns/${TESTRUN}/report/testorama/#rb`)
    const Redirect = (await import('@/views/ReportRedirectView.vue')).default
    const w = mount(Redirect, { global: { plugins: [router] } })
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.path).toBe(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
    expect(router.currentRoute.value.hash).toBe('#rb')
    w.unmount()
  })

  it('?layout=single#rid maps onto the chrome-free external view', async () => {
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/report/testorama/summary.json')) return { testorama: { project: PROJECT } }
      return { data: [] }
    })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push({ path: `/testruns/${TESTRUN}/report/`, query: { layout: 'single' }, hash: '#rb' })
    const Redirect = (await import('@/views/ReportRedirectView.vue')).default
    const w = mount(Redirect, { global: { plugins: [router] } })
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('report-external')
    expect(router.currentRoute.value.params.resultId).toBe('rb')
    w.unmount()
  })
})

describe('the draggable split + pane fill (add-report-refinements items 3+4; separator unified add-report-ux-refinements item 1)', () => {
  it('the divider is the SHARED separator (WAI-ARIA, live values); ←/→ resize ±32px and persist; double-click resets', async () => {
    localStorage.removeItem('tor.report.treeWidth')
    const { w } = await mountReport()
    const div = w.find('[data-testid="report-split"]')
    expect(div.exists()).toBe(true)
    expect(div.attributes('role')).toBe('separator')
    expect(div.attributes('aria-orientation')).toBe('vertical')
    // item 1.2: the min width LOWERED (300 → 240) on both panes
    expect(Number(div.attributes('aria-valuemin'))).toBe(240)
    expect(Number(div.attributes('aria-valuemax'))).toBeGreaterThanOrEqual(Number(div.attributes('aria-valuemin')))
    const start = Number(div.attributes('aria-valuenow'))
    expect(start).toBeGreaterThanOrEqual(240)
    await div.trigger('keydown', { key: 'ArrowRight' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(start + 32)
    await div.trigger('keydown', { key: 'ArrowLeft' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(start)
    // persistence: the keyboard resize landed in localStorage
    expect(localStorage.getItem('tor.report.treeWidth')).toBe(String(start))
    await div.trigger('keydown', { key: 'Home' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(240)
    await div.trigger('dblclick')
    expect(Number(div.attributes('aria-valuenow'))).toBe(start)
    // fix round: reset FORGETS the stored pick — the key is gone (the
    // old behavior persisted the numeric default, pinning it forever)
    expect(localStorage.getItem('tor.report.treeWidth')).toBeNull()
    // unwritten, the default follows the pane: widen the window, reset
    // again → the default recomputes from the new width (460 at 1600)
    const vw = window.innerWidth
    window.innerWidth = 1600
    window.dispatchEvent(new Event('resize'))
    await div.trigger('dblclick')
    expect(Number(div.attributes('aria-valuenow'))).toBe(460)
    expect(localStorage.getItem('tor.report.treeWidth')).toBeNull()
    window.innerWidth = vw
    window.dispatchEvent(new Event('resize'))
    w.unmount()
  })

  it('a pointer drag resizes the LEFT pane; persistence lands on release and survives a remount', async () => {
    localStorage.removeItem('tor.report.treeWidth')
    const { w } = await mountReport()
    const el = w.find('[data-testid="report-split"]').element
    el.dispatchEvent(new MouseEvent('pointerdown', { clientX: 340, bubbles: true }))
    await flushPromises()
    expect(el.getAttribute('data-dragging')).toBeDefined()
    el.dispatchEvent(new MouseEvent('pointermove', { clientX: 500, bubbles: true }))
    await flushPromises()
    expect(el.getAttribute('aria-valuenow')).toBe('500')
    // persists on RELEASE, never per move
    expect(localStorage.getItem('tor.report.treeWidth')).toBeNull()
    el.dispatchEvent(new MouseEvent('pointerup', { bubbles: true }))
    await flushPromises()
    expect(el.getAttribute('data-dragging')).toBeNull()
    expect(localStorage.getItem('tor.report.treeWidth')).toBe('500')
    w.unmount()
    const { w: w2 } = await mountReport()
    expect(w2.find('[data-testid="report-split"]').attributes('aria-valuenow')).toBe('500')
    w2.unmount()
  })

  it('the drag clamps pane-relative: never below 240px, never above min(560px, pane − 280px)', async () => {
    localStorage.removeItem('tor.report.treeWidth')
    const { w } = await mountReport()
    const el = w.find('[data-testid="report-split"]').element
    el.dispatchEvent(new MouseEvent('pointerdown', { clientX: 340, bubbles: true }))
    el.dispatchEvent(new MouseEvent('pointermove', { clientX: 20, bubbles: true }))
    await flushPromises()
    expect(el.getAttribute('aria-valuenow')).toBe('240')
    el.dispatchEvent(new MouseEvent('pointermove', { clientX: 5000, bubbles: true }))
    await flushPromises()
    // jsdom's viewport is 1024 (no ResizeObserver, no layout — the
    // window stands in for the pane) → the LEFT-MAX CAP binds first:
    // min(560, 1024 − 280 = 744) = 560 (item 1.2: the 500–600px band)
    expect(el.getAttribute('aria-valuenow')).toBe('560')
    el.dispatchEvent(new MouseEvent('pointerup', { bubbles: true }))

    // the bounds track the PANE, not the window — shrink to 800px: the
    // detail floor binds (800 − 280 = 520) so the pair pane stays
    // livable, and the 560 cap no longer binds
    const vw = window.innerWidth
    window.innerWidth = 800
    window.dispatchEvent(new Event('resize'))
    await flushPromises()
    expect(w.find('[data-testid="report-split"]').attributes('aria-valuemax')).toBe('520')
    el.dispatchEvent(new MouseEvent('pointerdown', { clientX: 340, bubbles: true }))
    el.dispatchEvent(new MouseEvent('pointermove', { clientX: 5000, bubbles: true }))
    await flushPromises()
    expect(el.getAttribute('aria-valuenow')).toBe('520')
    el.dispatchEvent(new MouseEvent('pointerup', { bubbles: true }))
    window.innerWidth = vw
    window.dispatchEvent(new Event('resize'))
    w.unmount()
  })

  it('no record: a stale link keeps the CARD; nothing selected is the OVERVIEW pane', async () => {
    const { w } = await mountReport()
    // item 2: the empty card is GONE — the overview dashboard is the
    // default pane (see runViewAndMarkers.spec for its full contract)
    expect(w.find('[data-testid="report-empty-card"]').exists()).toBe(false)
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    w.unmount()
    const { w: wm } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#nope`)
    await flushPromises()
    expect(wm.find('[data-testid="report-select-missing"]').classes()).toContain('rp-detail-card')
    wm.unmount()
  })
})

describe('multi-status filter (add-report-refinements item 10)', () => {
  it('statuses toggle as a SET: failed+broken compose status=in=(failed,broken) on the wire, in canonical order', async () => {
    const { w } = await mountReport()
    // click order deliberately NOT canonical — the composition is
    await w.find('[data-testid="status-broken"]').trigger('click')
    await w.find('[data-testid="status-failed"]').trigger('click')
    await flushPromises()
    const last = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).at(-1)!
    const params = (last[1] as { params?: Record<string, string | undefined> })?.params
    expect(params?.filter).toBe('status=in=(failed,broken)')
    // both pressed; Total is not — per-button on-states, no sliding thumb
    expect(w.find('[data-testid="status-failed"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="status-broken"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="status-total"]').attributes('aria-pressed')).toBe('false')
    expect(w.find('[data-testid="status-failed"]').classes()).toContain('on')
    expect(w.find('.rp-seg-thumb').exists()).toBe(false)
    w.unmount()
  })

  it('the CLIENT side carries the set semantics too (flat mode shows failed AND broken rows)', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="status-broken"]').trigger('click')
    await w.find('[data-testid="status-failed"]').trigger('click')
    await w.find('[data-testid="filter-input"]').setValue('test')
    await w.find('[data-testid="filter-input"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
    const names = w.findAll('.rp-flat .trow').map((r) => r.text())
    expect(names.some((t) => t.includes('test_login'))).toBe(true) // failed
    expect(names.some((t) => t.includes('test_broken'))).toBe(true) // broken
    expect(names.some((t) => t.includes('test_cart'))).toBe(false) // passed
    w.unmount()
  })

  it('the LAST untoggle falls back to Total; a Total click clears every other status', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="status-failed"]').trigger('click')
    await w.find('[data-testid="status-failed"]').trigger('click')
    await flushPromises()
    let last = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).at(-1)!
    expect(((last[1] as { params?: Record<string, string | undefined> })?.params)?.filter).toBeUndefined()
    expect(w.find('[data-testid="status-total"]').attributes('aria-pressed')).toBe('true')
    // two picks again, then Total clears BOTH
    await w.find('[data-testid="status-failed"]').trigger('click')
    await w.find('[data-testid="status-broken"]').trigger('click')
    await w.find('[data-testid="status-total"]').trigger('click')
    await flushPromises()
    last = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).at(-1)!
    expect(((last[1] as { params?: Record<string, string | undefined> })?.params)?.filter).toBeUndefined()
    expect(w.find('[data-testid="status-failed"]').attributes('aria-pressed')).toBe('false')
    expect(w.find('[data-testid="status-broken"]').attributes('aria-pressed')).toBe('false')
    w.unmount()
  })

  it('the set composes with retry/flaky on the wire (; ANDs the constraints)', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="status-failed"]').trigger('click')
    await w.find('[data-testid="status-broken"]').trigger('click')
    await w.find('[data-testid="quick-retry"]').trigger('click')
    await flushPromises()
    const last = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).at(-1)!
    const params = (last[1] as { params?: Record<string, string | undefined> })?.params
    expect(params?.filter).toBe('status=in=(failed,broken);retry==true')
    w.unmount()
  })
})

describe('the tag/label popup → the search bar (add-report-refinements item 11, view wiring)', () => {
  it('a tag chip Filter composes tag:<value> into the search bar and narrows the flat list', async () => {
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#ra`)
    await flushPromises()
    const chip = w.find('[data-testid="result-tag-smoke"]')
    expect(chip.exists()).toBe(true)
    expect(chip.element.tagName).toBe('BUTTON')
    await chip.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="tlp-filter"]').exists()).toBe(true)
    await w.find('[data-testid="tlp-filter"]').trigger('click')
    await flushPromises()
    // the token landed as a label.tag chip in the bar (the unified
    // filter's grammar) and the flat list filtered to the tagged result
    expect(w.findAll('.tok.field').some((t) => t.text().includes('label.tag'))).toBe(true)
    expect(w.findAll('.tok.value').some((t) => t.text().includes('smoke'))).toBe(true)
    expect(w.findAll('.rp-flat .trow').length).toBe(1)
    expect(w.find('.rp-flat').text()).toContain('test_login')
    w.unmount()
  })
})

describe('tree initial expansion (task 4.1)', () => {
  it('level 1 groups open; with failures present the tree auto-opens down to the first failure', async () => {
    const { w } = await mountReport()
    await flushPromises()
    // both root groups requested their children (level 1 open)
    const childCalls = apiMock.mock.calls.filter(([u, o]) => {
      const params = (o as { params?: Record<string, string | undefined> } | undefined)?.params
      return String(u).includes('/results/tree') && !!params?.node
    })
    expect(childCalls.length).toBeGreaterThanOrEqual(2)
    // the failing suite's leaves render (the tree opened to them)
    expect(w.find('[data-testid="tree-node-test_login"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('the external-report chip (fix-link-mode-default)', () => {
  // fix-link-mode-default: embedded mode WINS when results exist; the
  // executor's self-hosted url rides as a quiet chip in the header —
  // never a takeover (that is link mode's card)

  /** re-mock JUST the report-status response, delegate the rest */
  function withStatus(status: Record<string, unknown>) {
    const base = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
      const u = new URL(typeof url === 'string' ? url : url.toString(), 'http://x').toString()
      if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) {
        return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok', ...status } }
      }
      return base(typeof url === 'string' ? url : url.toString(), opts)
    })
  }

  it('embedded mode + executor url → the chip renders (href, rel, new tab)', async () => {
    withStatus({ url: 'https://ci.example.com/job/42/allure/' })
    const { w } = await mountReport()
    const chip = w.find('[data-testid="report-external-chip"]')
    expect(chip.exists()).toBe(true)
    expect(chip.attributes('href')).toBe('https://ci.example.com/job/42/allure/')
    expect(chip.attributes('rel')).toBe('noopener noreferrer')
    expect(chip.attributes('target')).toBe('_blank')
    expect(chip.text()).toContain('External report')
    w.unmount()
  })

  it('embedded mode WITHOUT a url → no chip', async () => {
    // the default mock's report-status has no url — nothing to link
    const { w } = await mountReport()
    expect(w.find('[data-testid="report-external-chip"]').exists()).toBe(false)
    w.unmount()
  })

  it('artifact mode with a url → no chip (the artifact url is the internal viewer)', async () => {
    withStatus({ mode: 'artifact', url: `/testruns/${TESTRUN}/report/` })
    const { w } = await mountReport()
    expect(w.find('[data-testid="report-external-chip"]').exists()).toBe(false)
    w.unmount()
  })
})

// run-5 rider (testrunreport-unvalidated-link-href-scheme): report.url
// and report.links are INGESTOR-CONTROLLED opaque strings (synthesize.go
// applies only TrimSpace) — the three href sinks in this view get the
// same isHttpUrl guard ComposedResultDetail applies to the data class.
// Non-http(s) schemes render INERT (a span, never an anchor): a
// javascript:/data: URL must never bind to href.
describe('href scheme guard (run-5 rider, isHttpUrl parity)', () => {
  function withStatus(status: Record<string, unknown>) {
    const base = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
      const u = new URL(typeof url === 'string' ? url : url.toString(), 'http://x').toString()
      if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) {
        return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok', ...status } }
      }
      return base(typeof url === 'string' ? url : url.toString(), opts)
    })
  }

  it('javascript:/data: report.url → the embedded chip renders INERT (a span, never an anchor)', async () => {
    for (const hostile of ['javascript:alert(1)', 'data:text/html,<script>alert(1)</script>']) {
      withStatus({ url: hostile })
      const { w } = await mountReport()
      const chip = w.find('[data-testid="report-external-chip"]')
      expect(chip.exists()).toBe(true)
      expect(chip.element.tagName).toBe('SPAN') // inert — never an <a>
      expect(chip.attributes('href')).toBeUndefined()
      expect(chip.attributes('title')).toBe('non-http link not made clickable')
      expect(chip.text()).toContain('External report')
      w.unmount()
    }
  })

  it('https report.url → the chip stays a real anchor (the guard never bites legit links)', async () => {
    withStatus({ url: 'https://ci.example.com/job/42/allure/' })
    const { w } = await mountReport()
    const chip = w.find('[data-testid="report-external-chip"]')
    expect(chip.element.tagName).toBe('A')
    expect(chip.attributes('href')).toBe('https://ci.example.com/job/42/allure/')
    w.unmount()
  })

  it('link-mode card: a javascript: url renders the open-link INERT; https stays an anchor', async () => {
    withStatus({ mode: 'link', url: 'javascript:throw 1' })
    const { w } = await mountReport()
    expect(w.find('a.rp-linkcard-open').exists()).toBe(false)
    const inert = w.find('span.rp-linkcard-open')
    expect(inert.exists()).toBe(true)
    expect(inert.attributes('href')).toBeUndefined()
    w.unmount()

    withStatus({ mode: 'link', url: 'https://reports.example.com/42' })
    const second = await mountReport()
    const anchor = second.w.find('a.rp-linkcard-open')
    expect(anchor.exists()).toBe(true)
    expect(anchor.attributes('href')).toBe('https://reports.example.com/42')
    second.w.unmount()
  })

  it('resultLinks: javascript:/data: entries render inert spans, https entries anchor', async () => {
    // the pane tab persists per session (the session law) — reset to
    // the Summary default so the links list is in the DOM
    try {
      sessionStorage.clear()
    } catch {
      /* storage unavailable — the default stands */
    }
    withStatus({
      links: [
        { name: 'commit', url: 'https://git.example/c/abc123' },
        { name: 'evil', url: 'javascript:alert(1)' },
        { name: 'payload', url: 'data:text/html,boom' },
      ],
    })
    const { w } = await mountReport()
    // the summary pane's links list: one real anchor, two inert spans
    const anchors = w.findAll('.rp-links a')
    expect(anchors).toHaveLength(1)
    expect(anchors[0]!.attributes('href')).toBe('https://git.example/c/abc123')
    const inert = w.findAll('.rp-links span.inert')
    expect(inert).toHaveLength(2)
    expect(inert[0]!.attributes('href')).toBeUndefined()
    expect(inert[0]!.text()).toContain('evil')
    expect(inert[1]!.text()).toContain('payload')
    w.unmount()
  })
})

describe('the report search case law (fix-filter-round-2 review MUST)', () => {
  it('a mixed-case word still matches (typed Login finds test_login)', async () => {
    const { w } = await mountReport()
    // the TorFilter bar input (the report search adoption)
    const input = w.find('input[aria-label*="Search"], input[placeholder*="Search"]').element as HTMLInputElement
    expect(input).toBeTruthy()
    input.value = 'Login'
    input.dispatchEvent(new Event('input'))
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // the client pass must match case-insensitively: the row survives
    expect(w.text()).toContain('test_login')
  })

  it('a mixed-case tag still matches (env:Staging finds the staging label)', async () => {
    const { w } = await mountReport()
    const input = w.find('input[aria-label*="Search"], input[placeholder*="Search"]').element as HTMLInputElement
    input.value = 'env:Staging'
    input.dispatchEvent(new Event('input'))
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // both staging-labeled rows survive; the flaky row (no env) does not gate this assertion
    expect(w.text()).toContain('test_login')
  })
})
