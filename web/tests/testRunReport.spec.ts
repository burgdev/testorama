/**
 * TestRunReportView spec (openspec add-report-redesign): THE two-panel
 * report — the URL law, the layout contract, the filter cluster, the
 * hide confirmation, and the legacy redirect.
 *
 *   URL law    /projects/{p}/testruns/{id}/report renders the report
 *              bare (own viewport); a #<hash> selects that result
 *              (local hit + fetch-by-id); an open PUSHES the hash, a
 *              step replaces, and fix-report-tab-hash composes the
 *              tab into the same grammar (#tab=<key> alone, or beside
 *              a rid: #<rid>&tab=<key>).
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
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount, flushPromises } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { waitForFact } from './helpers/stableFact'
import { usePrefsStore } from '@/stores/prefs'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  // reportCache (swrApi) imports buildUrl — the tree/level fetches
  // resolve their cache keys through it. PRE-EXISTING SUITE DEBT,
  // proven at HEAD-archive (59/66 here failed with "Test run did not
  // load" the moment swrApi grew the buildUrl import): without this
  // export the whole module mock throws at import time and every
  // mount lands in the error state. Minimal fixture, restored by
  // fix-ux-escalations so this zone's suite can gate again.
  buildUrl: (p: string) => new URL(`http://test${p}`),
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
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: "test-font" }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: "series" }, blur: { itemStyle: { opacity: 0.55 } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultItem, RunGlobalsSection, TestRunDetail, TreeNode, TreeResult } from '@/api/types'
import { useLiveStore } from '@/stores/live'
import { absTime, relTime } from '@/lib/format'
import { shortId } from '@/lib/entityId'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const parts = await import('@/components/late/parts')
const RegistryLane = (await import('@/components/defects/RegistryLane.vue')).default
const { useAuthStore } = await import('@/stores/auth')
// these cells read a late part as a second visit does, its code already here
// (the held and failed frames are latePart.spec's and the journey's)
beforeAll(async () => {
  for (const part of Object.values(parts)) await part.preload()
}, 60_000)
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
    // a run-scoped LIST endpoint answers a list (the hide test's view outlives its
    // navigation without a RouterView, so it refetches under the new route's params:
    // `{ data: {} }` is no list envelope, and resultsTotal took env.data.length of it)
    if (/\/testruns\/[^/]*\/results(\?|$)/.test(u)) return { data: [], page: { total: 0 } }
    return { data: {} }
  })
}

/** the viewport tiers as lib/viewport.ts reads them (two media queries) */
function stubTiers(compact: boolean, narrow: boolean) {
  const mql = (matches: boolean) => ({ matches, addEventListener: () => {}, removeEventListener: () => {} })
  const c = mql(compact)
  const n = mql(narrow)
  vi.stubGlobal('matchMedia', (query: string) => (query.includes('max-width: 640px)') ? c : n))
}

/** `pinia` is for a test that poses a store's state: every store action makes
 *  its own pinia the active one, so a late action of an earlier test's view
 *  can part the component's store from the test's unless the app carries it */
async function mountReport(path = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`, pinia?: Pinia) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  // the view's hash semantics read the ROUTE (review fix 1) — pushing
  // the full path (hash included) is all the harness needs now
  await router.push(path)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: pinia ? [pinia, router] : [router] }, attachTo: document.body })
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
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
  // fix-report-tab-hash: the tab is URL state now (one router per
  // mount) — the clear() only keeps the RETIRED session key from
  // leaking into the few legacy-scenario tests that still set it
  sessionStorage.clear()
})
// a view left mounted (a cell that returns or fails before its own unmount)
// keeps the live store's poll and the finished run's 45s cadence ticking, to
// fire after jsdom is gone ("document is not defined" in onLiveResume).
// Registered after the hook above, so it runs before it (hooks unwind).
enableAutoUnmount(afterEach)

describe('the Failures quick filter (overhaul-test-detail: the tab retired, the owner’s one-gesture equivalent)', () => {
  /** the census fetch still routes through the standard mock (the
   *  tags menu's message lane reads it — LAZY, on menu open) */
  function mockFailureGroups(answer: () => unknown) {
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/failure-groups')) return answer()
      return inner(u, opts as never)
    })
  }

  it('the tab is RETIRED: the strip carries no Failures tab (the oracle’s sections: Tests/Meta/Defects/Attachments)', async () => {
    const { w } = await mountReport()
    expect(w.find('[data-testid="pane-tab-failures"]').exists()).toBe(false)
    expect(w.findAll('[data-testid^="pane-tab-"]').length).toBe(4)
    w.unmount()
  })

  it('the ONE-GESTURE equivalent: Failures sets exactly {failed, broken} AND the flat per-case view (the owner: "we can just filter (and use flat view)")', async () => {
    const { w } = await mountReport()
    const btn = w.find('[data-testid="quick-failures"]')
    expect(btn.exists()).toBe(true)
    expect(btn.attributes('aria-pressed')).toBe('false')
    await btn.trigger('click')
    await flushPromises()
    // the exact two-status set — the Failed/Broken buttons carry their
    // own on-states beside it
    expect(btn.attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="status-failed"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="status-broken"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="status-passed"]').attributes('aria-pressed')).toBe('false')
    // the flat per-case list is ON
    expect(w.find('[data-testid="flat-empty"], ul.rp-flat').exists()).toBe(true)
    // untoggling returns to Total (the empty set)
    await btn.trigger('click')
    await flushPromises()
    expect(btn.attributes('aria-pressed')).toBe('false')
    expect(w.find('[data-testid="status-failed"]').attributes('aria-pressed')).toBe('false')
    expect(w.find('[data-testid="status-total"]').attributes('aria-pressed')).toBe('true')
    w.unmount()
  })

  it('the tags menu’s message lane keeps its LAZY census feed (no fetch until the menu opens — the zero-failed-fetches law)', async () => {
    let censusCalls = 0
    mockFailureGroups(() => {
      censusCalls++
      return { data: [{ messageKey: 'cccc3333', status: 'failed', message: 'boom boom', count: 1, since: 1, resultIds: ['ra'] }] }
    })
    const { w } = await mountReport()
    await new Promise((r) => setTimeout(r, 60))
    expect(censusCalls).toBe(0) // never at boot — the tab is gone
    await w.find('[data-testid="report-tags-btn"]').trigger('click')
    await flushPromises()
    expect(censusCalls).toBe(1)
    const lane = w.findAll('[data-testid^="failure-"]')
    // the tags menu rides TorPopover: its panel TELEPORTS to the layer root on <body>
    expect(document.querySelector('.rp-pop-tags')!.textContent).toContain('boom boom')
    expect(lane.length).toBe(0) // the old tab rows are gone with the tab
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

  it('item 2 shell coupling: default suppresses the view ThemeToggle; the back verb is SELECTION chrome and stays in bare too', async () => {
    // DEFAULT (shell present): the topbar carries the one theme toggle
    // — the view's own ThemeToggle is SUPPRESSED, never a duplicate
    const { w } = await mountReport()
    expect(w.find('[data-testid="report-back-btn"]').exists()).toBe(true)
    // nothing selected from 1024: the overview stands, no verb leads to it
    expect(w.find('[data-testid="report-overview-btn"]').exists()).toBe(false)
    expect(w.findComponent({ name: 'ThemeToggle' }).exists()).toBe(false)
    w.unmount()

    // ?nav=0 (bare): no shell — the view renders its own ThemeToggle,
    // and the back verb STAYS (report-ux-refinements item 2: it closes a
    // selection — a report control, no longer navigation to the retired
    // detail route)
    const bare = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report?nav=0`)
    expect(bare.w.find('[data-testid="report-back-btn"]').exists()).toBe(true)
    expect(bare.w.find('[data-testid="report-overview-btn"]').exists()).toBe(false)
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

  it('P6: selecting, stepping to and dismissing a test drop its tab and keep the session flags', async () => {
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report?nav=0&show=hidden&tab=metadata#ra`)
    const flags = { nav: '0', show: 'hidden' }
    const at = () => ({ hash: router.currentRoute.value.hash, query: router.currentRoute.value.query })
    const settle = async () => {
      await flushPromises()
      await new Promise((r) => setTimeout(r, 0))
      await flushPromises()
    }
    const openMetadata = async () => {
      await w.find('[data-testid="detail-tab-metadata"]').trigger('click')
      await settle()
      expect(at().query.tab).toBe('metadata')
    }
    // the link that names both opens that test on that tab
    expect(at()).toEqual({ hash: '#ra', query: { ...flags, tab: 'metadata' } })
    // the pager
    await w.find('[data-testid="report-next"]').trigger('click')
    await settle()
    expect(at()).toEqual({ hash: '#rb', query: flags })
    expect(w.find('[data-testid="detail-tab-results"]').attributes('aria-selected')).toBe('true')
    // the arrow keys
    await openMetadata()
    w.find('.rp-right').element.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft', bubbles: true }))
    await settle()
    expect(at()).toEqual({ hash: '#ra', query: flags })
    // Back after the pick from the tree: the entry of its own
    await openMetadata()
    await w.findAll('.trow').find((r) => r.text().includes('test_cart'))!.trigger('click')
    await settle()
    expect(at().hash).not.toBe('#ra')
    expect(at().query).toEqual(flags)
    router.back()
    await settle()
    expect(at()).toEqual({ hash: '#ra', query: { ...flags, tab: 'metadata' } })
    expect(w.find('[data-testid="detail-tab-metadata"]').attributes('aria-selected')).toBe('true')
    // dismissing
    await w.find('[data-testid="report-close-selection"]').trigger('click')
    await settle()
    expect(at()).toEqual({ hash: '', query: flags })
    w.unmount()
  })

  it('P9: the last-runs strip stands at the top of History, not above the header', async () => {
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#ra`)
    const strips = () => w.findAll('[data-testid="report-lastruns"]')
    expect(strips(), 'no strip on arrival').toHaveLength(0)
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(strips(), 'one strip on History').toHaveLength(1)
    const panel = w.find('[data-testid="detail-panel-history"]').element
    expect(panel.firstElementChild).toBe(strips()[0]!.element)
    w.unmount()
  })

  it('an arrow in the detail strip moves the tab, never the selected test (P7)', async () => {
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#ra`)
    const selected = () => w.find('[role="tab"][data-testid^="detail-tab-"][aria-selected="true"]')
    const first = selected().attributes('data-testid')
    await selected().trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(selected().attributes('data-testid')).not.toBe(first)
    expect(router.currentRoute.value.hash).toBe('#ra')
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

describe('the Attachments tab (overhaul-test-detail: globals only, the master-detail)', () => {
  const globalsWith = (): RunGlobalsSection => ({
    counts: { errors: 2, attachments: 1, stdout: 1, stderr: 0, total: 4 },
    artifacts: [
      { id: 'ge1', kind: 'error', name: 'environment bootstrap failed', body: 'RuntimeError: DB unreachable', size: 31, source: 'ingested', createdAt: 1 },
      { id: 'ge2', kind: 'error', name: 'exit code 139', body: 'segfault', size: 7, source: 'cli', createdAt: 2 },
      { id: 'ga3', kind: 'attachment', name: 'ci-stdout.log', mime: 'text/plain', size: 2048, hash: 'ab12', source: 'ingested', createdAt: 3 },
      { id: 'gs4', kind: 'stdout', name: 'stdout', mime: 'text/plain; charset=utf-8', size: 96, body: 'running', source: 'cli', createdAt: 4 },
    ],
  })

  it('globals only: the tab lists the run’s attachments + captures, the errors keep their fold, and NO per-result attachment fetch runs', async () => {
    runGlobalsSection = globalsWith()
    const perResultCalls: string[] = []
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/results/') && u.includes('/attachments')) perResultCalls.push(u)
      return inner(u, opts as never)
    })
    const { w } = await mountReport()
    await w.find('[data-testid="pane-tab-attachments"]').trigger('click')
    await flushPromises()
    const body = w.find('[data-testid="run-attachments-body"]')
    expect(body.exists()).toBe(true)
    // the master list: the blob attachment + the capture (the owner:
    // "only show Global Attachments")
    expect(w.find('[data-testid="run-global-row-ga3"]').exists()).toBe(true)
    expect(w.find('[data-testid="run-global-row-gs4"]').exists()).toBe(true)
    expect(body.text()).toContain('ci-stdout.log')
    // the errors keep their collapsed fold below (the C2 grammar)
    const heads = w.findAll('button.csec-head')
    expect(heads.length).toBe(1)
    expect(heads[0]!.text()).toContain('Global errors')
    await heads[0]!.trigger('click')
    expect(w.find('[data-testid="global-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="global-error-preview"]').text()).toContain('DB unreachable')
    // the retired per-result fan-out NEVER ran (the old tab’s feed)
    await new Promise((r) => setTimeout(r, 400))
    expect(perResultCalls).toEqual([])
    w.unmount()
  })

  it('clicking a global attachment previews it in the RIGHT plane (the shared chip, expanded posture)', async () => {
    runGlobalsSection = globalsWith()
    const { w } = await mountReport()
    await w.find('[data-testid="pane-tab-attachments"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="run-attachment-preview"]').exists()).toBe(false)
    await w.find('[data-testid="run-global-row-ga3"]').trigger('click')
    await flushPromises()
    const pane = w.find('[data-testid="run-attachment-preview"]')
    expect(pane.exists()).toBe(true)
    // the same preview implementation the detail’s chips use — the
    // text kind fetches its body and renders (expanded, no click)
    expect(pane.find('.att').attributes('data-att-kind')).toBe('text')
    expect(pane.find('[data-testid="att-chip-text"]').exists()).toBe(true)
    // the row carries its selected state; another click folds it back
    expect(w.find('[data-testid="run-global-row-ga3"]').attributes('aria-pressed')).toBe('true')
    await w.find('[data-testid="run-global-row-ga3"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="run-attachment-preview"]').exists()).toBe(false)
    w.unmount()
  })

  it('a clean run (no globals key on the envelope) renders the honest empty state, no fold', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="pane-tab-attachments"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="run-globals-fold"]').exists()).toBe(false)
    expect(w.find('[data-testid="run-attachments-body"]').text()).toContain('No global attachments on this run.')
    w.unmount()
  })
})

describe('the report head’s reference fact (the external ref, never the title’s twin)', () => {
  // a rich item of the ONE TorMetaLine: after the build and commit chips,
  // ahead of the time
  const TITLE = run.title

  afterEach(() => {
    run.title = TITLE
  })

  it('differs from the title: the first fact of a run with no chip, its full text in a title', async () => {
    const { w } = await mountReport()
    const facts = w.findAll('p.rp-meta .tor-meta-fact')
    const ref = facts[0]!.find('.rp-xref')
    expect(ref.text()).toBe('demo-1')
    expect(ref.attributes('title')).toBe('demo-1')
    expect(facts[1]!.find('[data-testid="run-time-fact"]').exists()).toBe(true)
    w.unmount()
  })

  it.each([
    ['equals the title', 'demo-1'],
    ['already heads a run with no title', ''],
  ])('the ref %s: no reference fact', async (_, title) => {
    run.title = title
    const { w } = await mountReport()
    // the fact line stands, without the ref
    expect(w.find('p.rp-meta [data-testid="run-time-fact"]').exists()).toBe(true)
    expect(w.find('p.rp-meta .rp-xref').exists()).toBe(false)
    expect(w.find('p.rp-meta').text()).not.toContain('demo-1')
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

  it('javascript:alert(document.domain) (javascript: scheme) renders NO anchor — the inert span chip', async () => {
    const payload = 'javascript:alert(document.domain)' // the each's row 1, the payload named in the title
    run.properties = { ...BASE_PROPS, 'build.order': '25', 'build.url': payload }
    const { w } = await mountReport()
    // the payload never reaches an href: no build anchor at all
    expect(w.find('a.rp-build').exists()).toBe(false)
    expect(w.find('p.rp-meta a[href]').exists()).toBe(false)
    // the "build N" chip still reads — as a harmless span, no href (the "·" separator
    // is TorMetaLine's own since the head's sub row: it no longer rides the chip's text)
    const chip = w.findAll('p.rp-meta span.rp-ref').find((s) => s.text().includes('build 25'))
    expect(chip).toBeTruthy()
    expect(chip!.text()).toBe('build 25')
    expect(chip!.attributes('href')).toBeUndefined()
    expect(chip!.attributes('title')).toContain('build.order 25')
    w.unmount()
  })
  it('data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg== (data: scheme) renders NO anchor — the inert span chip', async () => {
    const payload = 'data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg==' // the each's row 2, the payload named in the title
    run.properties = { ...BASE_PROPS, 'build.order': '25', 'build.url': payload }
    const { w } = await mountReport()
    // the payload never reaches an href: no build anchor at all
    expect(w.find('a.rp-build').exists()).toBe(false)
    expect(w.find('p.rp-meta a[href]').exists()).toBe(false)
    // the "build N ·" chip still reads — as a harmless span, no href
    const chip = w.findAll('p.rp-meta span.rp-ref').find((s) => s.text().includes('build 25'))
    expect(chip).toBeTruthy()
    expect(chip!.text()).toBe('build 25')
    expect(chip!.attributes('href')).toBeUndefined()
    expect(chip!.attributes('title')).toContain('build.order 25')
    w.unmount()
  })
  it(' jav\tascript:alert(1) (scheme hidden behind a stripped control char) renders NO anchor — the inert span chip', async () => {
    const payload = ' jav\tascript:alert(1)' // the each's row 3, the payload named in the title
    run.properties = { ...BASE_PROPS, 'build.order': '25', 'build.url': payload }
    const { w } = await mountReport()
    // the payload never reaches an href: no build anchor at all
    expect(w.find('a.rp-build').exists()).toBe(false)
    expect(w.find('p.rp-meta a[href]').exists()).toBe(false)
    // the "build N ·" chip still reads — as a harmless span, no href
    const chip = w.findAll('p.rp-meta span.rp-ref').find((s) => s.text().includes('build 25'))
    expect(chip).toBeTruthy()
    expect(chip!.text()).toBe('build 25')
    expect(chip!.attributes('href')).toBeUndefined()
    expect(chip!.attributes('title')).toContain('build.order 25')
    w.unmount()
  })
})

describe('the report head commit chip (add-project-git-link, W5/W6/W7)', () => {
  // the commit chip reads the run detail's `commit` link THE PROJECT'S
  // REPOSITORY BUILT — `value` is the builder's (a deployment template
  // of that name wins the link and carries none, so then NO chip); a
  // sha without a destination is a property row on the Meta tab, never
  // a head fact. The chip rides the ONE TorMetaLine as a rich item,
  // build before commit, under the primitive's separator law.
  const COMMIT_URL = 'https://git.example.com/team/tool/-/commit/7edf5920abcdef0123456789abcdef0123456789'
  const commitLink = {
    name: 'commit', label: 'Commit', url: COMMIT_URL, value: '7edf5920abcdef0123456789abcdef0123456789',
  }

  beforeEach(() => {
    // the detail's links are ADDITIVE on the wire (absent until the
    // server carries them); the cast keeps the red run compilable on
    // the base types
    delete (run as { links?: unknown[] }).links
  })

  /** the report status override (the withStatus shape the later
   *  describes carry; local here — this describe runs before those) */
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

  it('W5: the commit link with its value renders the seven-character chip with href, accessible name and title', async () => {
    ;(run as { links?: unknown[] }).links = [commitLink]
    const { w } = await mountReport()
    const chip = w.find('[data-testid="run-commit-chip"]')
    expect(chip.exists()).toBe(true)
    expect(chip.classes()).toContain('tor-mono')
    expect(chip.classes()).toContain('rp-commit')
    // W5a: the FIRST SEVEN characters, never the whole sha
    expect(chip.text()).toBe('7edf592')
    expect(chip.attributes('href')).toBe(COMMIT_URL)
    expect(chip.attributes('target')).toBe('_blank')
    expect(chip.attributes('rel')).toBe('noopener noreferrer')
    // W5e: a bare hash is no accessible name — the anchor names itself
    expect(chip.attributes('aria-label')).toBe('Commit 7edf5920abcdef0123456789abcdef0123456789')
    expect(chip.attributes('title')).toBe('Commit 7edf5920abcdef0123456789abcdef0123456789 on git.example.com; opens the commit')
    w.unmount()
  })

  it('W5b: a javascript: commit url renders NO chip (the safe-href gate decides)', async () => {
    ;(run as { links?: unknown[] }).links = [{ ...commitLink, url: 'javascript:alert(document.domain)' }]
    const { w } = await mountReport()
    expect(w.find('[data-testid="run-commit-chip"]').exists()).toBe(false)
    expect(w.find('p.rp-meta a[href]').exists()).toBe(false)
    w.unmount()
  })

  it('W5c: the sha as a PROPERTY alone (git.commit) builds no chip', async () => {
    run.properties = { ...run.properties, 'git.commit': '7edf5920abcdef' }
    const { w } = await mountReport()
    expect(w.find('[data-testid="run-commit-chip"]').exists()).toBe(false)
    w.unmount()
  })

  it('W5d: a commit link WITHOUT a value (a deployment template\'s) renders no chip', async () => {
    ;(run as { links?: unknown[] }).links = [{ name: 'commit', label: 'Commit', url: 'https://deploys.example.com/x' }]
    const { w } = await mountReport()
    expect(w.find('[data-testid="run-commit-chip"]').exists()).toBe(false)
    w.unmount()
  })

  it('W6: both chips ride the ONE TorMetaLine, build before commit, separators between the facts', async () => {
    ;(run as { links?: unknown[] }).links = [commitLink]
    run.properties = { ...run.properties, 'build.order': '25', 'build.url': 'https://ci.example.com/job/demo/25' }
    const { w } = await mountReport()
    const line = w.find('[data-testid="tor-meta"]')
    expect(line.exists()).toBe(true)
    const build = line.find('a.rp-build')
    const commit = line.find('[data-testid="run-commit-chip"]')
    expect(build.exists()).toBe(true)
    expect(commit.exists()).toBe(true)
    // build before commit (W6a: a chip outside the line would fail the containment)
    expect(line.html().indexOf('rp-build')).toBeGreaterThan(-1)
    const facts = line.findAll('.tor-meta-fact')
    expect(facts.length).toBeGreaterThanOrEqual(2)
    expect(facts[0]!.find('a.rp-build').exists()).toBe(true)
    expect(facts[1]!.find('[data-testid="run-commit-chip"]').exists()).toBe(true)
    // the primitive's separator stands between them and the facts
    expect(facts[0]!.find('.tor-meta-sep').exists()).toBe(true)
    expect(facts[1]!.find('.tor-meta-sep').exists()).toBe(true)
    w.unmount()
  })

  it('W7: the Links section prints the server\'s label (and an unsafe url renders its label inert)', async () => {
    withStatus({
      links: [
        { label: 'Commit', url: 'https://git.example.com/team/tool/-/commit/abc' },
        { label: 'Branch', url: 'javascript:alert(1)' },
      ],
    })
    const { w } = await mountReport()
    await w.find('[data-testid="pane-tab-meta"]').trigger('click')
    await flushPromises()
    const section = w.find('[data-testid="run-meta-links"]')
    expect(section.exists()).toBe(true)
    // W7a: `name` read again would print empty text — the label is read
    expect(section.find('.rp-links a').text()).toContain('Commit')
    const inert = section.find('.rp-links span.inert')
    expect(inert.exists()).toBe(true)
    expect(inert.text()).toContain('Branch')
    w.unmount()
  })
})

describe('the left panel contract', () => {
  it('left-only header: back verb + 3-dot menu; the run title renders once, in the LEFT panel', async () => {
    const { w } = await mountReport()
    expect(w.find('[data-testid="report-back-btn"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-menu"]').exists()).toBe(true)
    expect(w.find('.rp-left .tor-pane-header-title').text()).toContain('Demo suite')
    // the right pane is headed "Overview" (level 2): never the title again,
    // never a second verdict (openspec improve-run-view R3)
    const right = w.find('[data-testid="report-overview-pane"]')
    // the overview is a lazy chunk: cold, it lands after the first flush
    await vi.waitFor(() => expect(right.find('.ov-card h3').exists()).toBe(true))
    expect(right.find('h2').text()).toBe('Overview')
    expect(w.findAll('h2').filter((h) => h.text() === 'Overview')).toHaveLength(1)
    expect(right.find('.ov-title, .ov-verdict').exists()).toBe(false)
    expect(right.text()).not.toContain('Demo suite')
    expect(right.findAll('.ov-card h3').length).toBeGreaterThan(0)
    expect(right.findAll('.ov-card h2').length).toBe(0)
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
    // the ⋮ menu rides TorPopover (TestRunReportView.vue the 3-DOT MENU, S6): its
    // panel TELEPORTS to the layer root on <body>, outside the wrapper
    const items = [...document.querySelectorAll('.rp-menu-item')]
    expect(items.length).toBe(5) // compare / awesome / fullsize / external / hide
    expect(items[0]!.textContent!.trim()).toBe('Compare with previous run')
    expect(items.every((i) => i.getAttribute('role') === 'menuitem')).toBe(true)
    expect(document.querySelector('[role="menu"][aria-label="Report actions"]')).not.toBeNull()
    // no selection → the selection-dependent items disable
    expect(document.querySelector('[data-testid="menu-fullsize"]')!.hasAttribute('disabled')).toBe(true)
    // Hide reads danger (destructive) — the audit's demand
    expect(document.querySelector('[data-testid="menu-hide"]')!.classList.contains('danger')).toBe(true)
    // Escape closes and returns focus to the trigger
    // (the layer stack's ONE Esc owner, layers.ts onEsc on window; the close runs
    // the popover's exit fade, so the trigger's state is WAITED for)
    document.querySelector('.rp-menu')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await waitForFact('the menu trigger reads closed after Escape', () => {
      expect(trigger.attributes('aria-expanded')).toBe('false')
    })
    // selecting via the real button: Hide opens the confirm dialog
    await trigger.trigger('click')
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="menu-hide"]')!.click()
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

  it('overhaul-test-detail: the tab layout law — the strip reads Tests/Meta/Defects/Attachments, the tree+filters render ONLY under Tests', async () => {
    const { w } = await mountReport()
    const tabs = w.findAll('[data-testid^="pane-tab-"]')
    expect(tabs.map((t) => t.attributes('data-testid'))).toEqual([
      'pane-tab-tests',
      'pane-tab-meta',
      'pane-tab-defects',
      'pane-tab-attachments',
    ])
    expect(tabs[0]!.attributes('role')).toBe('tab')
    // Tests is the DEFAULT for a run WITH results: its panel carries
    // the filter cluster + the tree (the owner: "Only under Summary
    // (rename to Tests)")
    expect(tabs[0]!.attributes('aria-selected')).toBe('true')
    expect(w.find('[data-testid="pane-panel-tests"]').exists()).toBe(true)
    expect(w.find('.rp-controls').exists()).toBe(true)
    expect(w.find('[data-testid="report-browser"]').exists()).toBe(true)
    // switching to Meta swaps the VISIBLE pane. fix-report-defects-ux
    // task 2 (the spec's persistence law: "the tree renders identically
    // to before the switch"): the Tests pane STAYS MOUNTED (v-show) —
    // the tree never refetches on a return — so the contract is
    // VISIBILITY, not existence
    await tabs[1]!.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="pane-panel-meta"]').exists()).toBe(true)
    expect(w.find('.rp-controls').isVisible()).toBe(false)
    expect(w.find('[data-testid="report-browser"]').isVisible()).toBe(false)
    expect(w.find('[data-testid="run-meta-env"]').exists()).toBe(true)
    expect(w.find('[data-testid="pane-panel-meta"]').text()).toContain('chromium')
    // returning to Tests re-reveals the SAME mounted pane (no rerender)
    await tabs[0]!.trigger('click')
    await flushPromises()
    expect(w.find('.rp-controls').isVisible()).toBe(true)
    expect(w.find('[data-testid="report-browser"]').isVisible()).toBe(true)
    // Defects and Attachments own their panes the same way
    await tabs[2]!.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="report-browser"]').isVisible()).toBe(false)
    expect(w.find('[data-testid="run-defects-body"]').exists()).toBe(true)
    await tabs[3]!.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="run-attachments-body"]').exists()).toBe(true)
    expect(w.find('.rp-controls').isVisible()).toBe(false)
    w.unmount()
  })

  it('report-v3 review: the tab strip is the FULL WAI-ARIA pattern — roving tabindex, ←/→/Home/End, panel linkage', async () => {
    // fix-report-tab-hash: the tab is URL state now (one router per
    // mount) — the clear() only keeps the RETIRED session key from
    // leaking between older tests that still set it
    try {
      sessionStorage.clear()
    } catch {
      /* storage unavailable — the default stands */
    }
    const { w } = await mountReport()
    const strip = w.find('.rp-pane-tabs')
    const tab = (key: string) => w.find(`[data-testid="pane-tab-${key}"]`)
    // ROVING tabindex: the selected tab is the strip’s tab stop
    expect(tab('tests').attributes('tabindex')).toBe('0')
    expect(tab('meta').attributes('tabindex')).toBe('-1')
    // the panel is labelled by the selected tab (real id linkage)
    expect(w.find('[data-testid="pane-panel-tests"]').attributes('aria-labelledby')).toBe('pane-tab-tests')
    expect(tab('tests').attributes('id')).toBe('pane-tab-tests')
    // → moves selection + focus to Meta (automatic activation)
    await strip.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(tab('meta').attributes('aria-selected')).toBe('true')
    expect(tab('tests').attributes('aria-selected')).toBe('false')
    expect(tab('meta').attributes('tabindex')).toBe('0')
    expect(tab('tests').attributes('tabindex')).toBe('-1')
    expect(document.activeElement?.id).toBe('pane-tab-meta')
    expect(w.find('[data-testid="pane-panel-meta"]').attributes('aria-labelledby')).toBe('pane-tab-meta')
    // ← steps back to Tests; ← AGAIN wraps to the LAST tab
    await strip.trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(tab('tests').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.id).toBe('pane-tab-tests')
    await strip.trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(tab('attachments').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.id).toBe('pane-tab-attachments')
    await strip.trigger('keydown', { key: 'Home' })
    await flushPromises()
    expect(tab('tests').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.id).toBe('pane-tab-tests')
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
    // the properties ARE the panel’s content: the sectioned anatomy
    // (Executor first — the oracle’s order — then Environments)
    expect(w.find('[data-testid="run-meta-executor"]').exists()).toBe(true)
    expect(w.find('[data-testid="run-meta-env"]').exists()).toBe(true)
    expect(w.find('[data-testid="pane-panel-meta"]').text()).toContain('executor.name')
    expect(w.find('[data-testid="pane-panel-meta"]').text()).toContain('chromium')
    // the auto-pick never touches storage — and under fix-report-tab-hash
    // the session key is RETIRED outright: never read back (the stale
    // legacy value sits untouched), never written
    expect(sessionStorage.getItem('tor.report.paneTab:demo')).toBe('summary')
    w.unmount()
    asFullRun()
  })

  it('fix-meta-tab: the viewer’s click is sovereign on a fresh run — it sticks via the hash (the session pick is retired)', async () => {
    try {
      sessionStorage.clear()
    } catch {
      /* storage unavailable */
    }
    asFreshLiveRun()
    const { w } = await mountReport()
    await w.find('[data-testid="pane-tab-tests"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="pane-tab-tests"]').attributes('aria-selected')).toBe('true')
    w.unmount()
    asFullRun()
  })

  // fix-report-tab-hash: the tab rides the URL HASH (the owner:
  // "Maybe use #hash for tabs? (so I can send it also to someone)") —
  // the per-project session pick is RETIRED; the hash is the single
  // truth, composing with the #<rid> selection grammar
  describe('the #tab hash law (fix-report-tab-hash)', () => {
    const RP = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`
    const settle = async () => {
      await flushPromises()
      await new Promise((r) => setTimeout(r, 0))
      await flushPromises()
    }

    it('no tab hash → TESTS, never the session pick (the session law is RETIRED)', async () => {
      try {
        sessionStorage.clear()
        // the owner’s exact complaint: an earlier run’s pick sits in
        // the session store — the fresh visit must NOT restore it
        sessionStorage.setItem('tor.report.paneTab:demo', 'attachments')
      } catch {
        /* storage unavailable — the default stands regardless */
      }
      const { w, router } = await mountReport()
      expect(w.find('[data-testid="pane-tab-tests"]').attributes('aria-selected')).toBe('true')
      expect(w.find('[data-testid="pane-panel-tests"]').exists()).toBe(true)
      expect(router.currentRoute.value.hash).toBe('')
      // the retired key is never read back and never rewritten
      expect(sessionStorage.getItem('tor.report.paneTab:demo')).toBe('attachments')
      w.unmount()
    })

    it("P17 (unify-defects-runs-look 4.4): the Defects tab holds no 'Defects' heading, its count line renders, and it carries the Select mode (F1)", async () => {
      // the Select verb's own condition reads the viewport (below 1024):
      // the tier stub answers compact, as a phone does
      const original = window.matchMedia
      window.matchMedia = ((query: string) => ({
        matches: query === '(max-width: 640px)',
        media: query,
        onchange: null,
        addListener: () => {},
        removeListener: () => {},
        addEventListener: () => {},
        removeEventListener: () => {},
        dispatchEvent: () => false,
      })) as unknown as typeof window.matchMedia
      const b = await mountReport(`${RP}/#tab=defects`)
      const body = b.w.find('[data-testid="run-defects-body"]')
      expect(body.exists()).toBe(true)
      // the lane stands once both feeds are read for this run
      await waitForFact('the Defects lane stands', () => {
        expect(body.find('[data-testid="run-defects-loading"]').exists()).toBe(false)
      })
      // the tab IS the title: the lane's h1 reads none (the host passes
      // titled=false; the mutant restores it and this reds)
      const headings = body.findAll('h1, h2').filter((h) => h.text().trim() === 'Defects')
      expect(headings.length, 'no heading reads Defects under the Defects tab').toBe(0)
      expect(body.find('[data-testid="tor-pane-header-count"]').exists(), 'the count line renders').toBe(true)
      // F1: the Select mode — the verb renders (the vitest viewport is
      // below 1024: the verb's own condition) and pressing it opens the bar
      const verb = body.find('[data-testid="registry-select"]')
      expect(verb.exists(), 'the tab carries the Select verb (F1)').toBe(true)
      await verb.trigger('click')
      await flushPromises()
      expect(body.find('[data-testid="bulk-bar"]').exists(), 'the Select mode opens its bar').toBe(true)
      b.w.unmount()
      window.matchMedia = original
    })

    it('#tab=meta opens Meta — the shareable tab link (every tab key answers the same)', async () => {
      const { w, router } = await mountReport(`${RP}/#tab=meta`)
      expect(w.find('[data-testid="pane-tab-meta"]').attributes('aria-selected')).toBe('true')
      expect(w.find('[data-testid="run-meta-body"]').exists()).toBe(true)
      expect(w.find('[data-testid="pane-panel-tests"]').exists()).toBe(false)
      expect(router.currentRoute.value.hash).toBe('#tab=meta')
      w.unmount()
      const b = await mountReport(`${RP}/#tab=defects`)
      expect(b.w.find('[data-testid="run-defects-body"]').exists()).toBe(true)
      b.w.unmount()
    })

    it('a tab click PUSHES a history entry: browser Back restores the prior tab (the owner’s back-button exception)', async () => {
      const { w, router } = await mountReport()
      await w.find('[data-testid="pane-tab-meta"]').trigger('click')
      await settle()
      expect(router.currentRoute.value.hash).toBe('#tab=meta')
      expect(w.find('[data-testid="pane-tab-meta"]').attributes('aria-selected')).toBe('true')
      // Back pops the pushed tab entry INSIDE the report — the prior
      // tab (the no-hash default: Tests) returns, never a session pick
      router.back()
      await settle()
      expect(router.currentRoute.value.path).toBe(RP)
      expect(router.currentRoute.value.hash).toBe('')
      expect(w.find('[data-testid="pane-tab-tests"]').attributes('aria-selected')).toBe('true')
      expect(w.find('[data-testid="pane-panel-tests"]').exists()).toBe(true)
      // Forward pops back to Meta (the shared-link direction)
      router.forward()
      await settle()
      expect(w.find('[data-testid="pane-tab-meta"]').attributes('aria-selected')).toBe('true')
      w.unmount()
    })

    it('the fresh-run Meta law stays — the auto-pick NEVER writes the hash; an explicit pick pins', async () => {
      try {
        sessionStorage.clear()
      } catch {
        /* storage unavailable */
      }
      asFreshLiveRun()
      const { w, router } = await mountReport()
      expect(w.find('[data-testid="pane-tab-meta"]').attributes('aria-selected')).toBe('true')
      expect(router.currentRoute.value.hash).toBe('') // the law’s auto-pick is not a navigation
      // the viewer’s explicit Tests pins against the law — results
      // landing later must not yank the tab back to Meta
      await w.find('[data-testid="pane-tab-tests"]').trigger('click')
      await settle()
      expect(router.currentRoute.value.hash).toBe('#tab=tests')
      expect(w.find('[data-testid="pane-tab-tests"]').attributes('aria-selected')).toBe('true')
      w.unmount()
      asFullRun()
    })

    it('the hash COMPOSES: a test selected under Meta keeps both facts, and a reload restores both', async () => {
      const { w, router } = await mountReport()
      const leaf = w.findAll('.trow').find((r) => r.text().includes('test_login'))
      expect(leaf).toBeTruthy()
      await leaf!.trigger('click')
      await settle()
      expect(router.currentRoute.value.hash).toBe('#ra')
      // the tab switch keeps the open selection beside the tab fact
      await w.find('[data-testid="pane-tab-meta"]').trigger('click')
      await settle()
      expect(router.currentRoute.value.hash).toBe('#ra&tab=meta')
      expect(w.find('[data-testid="run-meta-body"]').exists()).toBe(true)
      expect(w.find('.rp-detail-body').exists()).toBe(true)
      // the shared/reloaded link re-opens exactly this posture: BOTH facts
      w.unmount()
      const b = await mountReport(`${RP}/#ra&tab=meta`)
      expect(b.w.find('[data-testid="pane-tab-meta"]').attributes('aria-selected')).toBe('true')
      expect(b.w.find('[data-testid="run-meta-body"]').exists()).toBe(true)
      expect(b.w.find('.rp-detail-body').exists()).toBe(true)
      b.w.unmount()
    })

    it('an unknown tab value falls back to the no-param default (Tests)', async () => {
      const { w } = await mountReport(`${RP}/#tab=bogus`)
      expect(w.find('[data-testid="pane-tab-tests"]').attributes('aria-selected')).toBe('true')
      expect(w.find('[data-testid="pane-panel-tests"]').exists()).toBe(true)
      w.unmount()
    })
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
    // the row is a TorStatusCounts group of five .rp-sbtn buttons (TestRunReportView.vue
    // `#status`, fix-report-overview §5.3), each hosting a TorStatusCount chip whose
    // capsule (.pill) carries the status fill: no .rp-badge any more
    const buttons = w.findAll('.rp-statusrow .rp-sbtn')
    expect(buttons.length).toBe(5) // Total Failed Broken Passed Skipped
    expect(buttons[0]!.classes()).toContain('rp-sbtn-total')
    expect(buttons[1]!.classes()).toContain('failed')
    const pills = buttons.map((b) => b.find('.tsc-chip .pill'))
    expect(pills.every((p) => p.exists())).toBe(true)
    expect(pills[0]!.classes()).toContain('total')
    expect(pills[1]!.classes()).toContain('failed')
    // badges carry the status color — no dot spans in the status row
    // (the verdict chip elsewhere in the header keeps its own dot)
    expect(w.find('.rp-statusrow .tor-status-dot').exists()).toBe(false)
    // the Sort-by trigger rides the HIERARCHY row's right end as an icon-only control
    // (fix-report-overview item 4: the sidebar's `head-tools` slot,
    // ResultsTreeSidebar.vue .tree-head-tools); the full-width Order row is gone
    const sort = w.find('[data-testid="report-order"]')
    expect(sort.exists()).toBe(true)
    expect(sort.element.closest('.tree-head-tools')).not.toBeNull()
    expect(w.find('.rp-orderrow').exists()).toBe(false)
    // its menu flips the order and refetches with the new key
    await sort.trigger('click')
    await flushPromises()
    // the Sort-by menu rides TorPopover: its items teleport to the layer root on <body>
    await waitForFact('the Sort-by menu lists Name A→Z', () => {
      expect(document.querySelector('[data-testid="order-name:asc"]')).not.toBeNull()
    })
    document.querySelector<HTMLElement>('[data-testid="order-name:asc"]')!.click()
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
    // the menu's items teleport (TorPopover): read from the document
    const items = [...document.querySelectorAll<HTMLElement>('.rp-pop-tags .rp-pop-item')]
    expect(items.length).toBeGreaterThan(0)
    expect(items[0]!.textContent).toContain('env:staging')
    items[0]!.click()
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
    const pop = document.querySelector<HTMLElement>('.rp-pop-tags')!
    expect(pop.textContent).toContain('failure messages')
    const msgItems = [...pop.querySelectorAll<HTMLElement>('.rp-pop-item')].filter((el) => el.textContent!.includes('timeout'))
    expect(msgItems.length).toBe(1)
    expect(msgItems[0]!.textContent).toContain('7')
    // click adds the quoted phrase chip + the wire predicate
    msgItems[0]!.click()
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
    // the dropdown rides TorPopover: its options teleport to the layer root on <body>
    document.querySelector<HTMLElement>('[data-testid="transition-regressed"]')!.click()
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
    // the dialog leaves through its exit transition: the spec WAITS for it
    await waitForFact('the hide confirm dialog is gone after Cancel', () => {
      expect(document.body.querySelector('[data-testid="hide-confirm"]')).toBeNull()
    })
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
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#rb`)
    await w.find('[data-testid="report-fullsize"]').trigger('click')
    // the dialog is a TorFullscreen ARTIFACT over the `?fs=result:<rid>` rung
    // (TestRunReportView.vue full size, S6 §7.8): the click PUSHES the rung and the
    // panel TELEPORTS to the layer root on <body>, with the details alone in it
    await waitForFact('the full-size panel opens over the fs=result:rb rung', () => {
      expect(router.currentRoute.value.query.fs).toBe('result:rb')
      expect(document.body.querySelector('[data-testid="tor-fullscreen"] .rp-fullsize-body')).not.toBeNull()
    })
    const dialog = document.body.querySelector('[data-testid="tor-fullscreen"]')!
    ;(dialog.querySelector('[data-testid="tor-fullscreen-close"]') as HTMLElement).click()
    await waitForFact('the full-size panel closes and drops the rung', () => {
      expect(document.body.querySelector('[data-testid="tor-fullscreen"]')).toBeNull()
      expect(router.currentRoute.value.query.fs).toBeUndefined()
    })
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

  it('fix-report-tab-hash: the redirect parses the grammar — a composed hash yields its RID to the external view, a tab-only hash rides verbatim', async () => {
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/report/testorama/summary.json')) return { testorama: { project: PROJECT } }
      return { data: [] }
    })
    // composed: the rid beside the tab segment — the external view gets
    // the RID ('rb'), never the raw 'rb&tab=meta' as a result id
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push({ path: `/testruns/${TESTRUN}/report/`, query: { layout: 'single' }, hash: '#rb&tab=meta' })
    const Redirect = (await import('@/views/ReportRedirectView.vue')).default
    const w = mount(Redirect, { global: { plugins: [router] } })
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('report-external')
    expect(router.currentRoute.value.params.resultId).toBe('rb')
    w.unmount()
    // tab-only: no result to show standalone — the report redirect
    // keeps the hash (the report opens on that tab)
    const router2 = createRouter({ history: createMemoryHistory(), routes })
    await router2.push({ path: `/testruns/${TESTRUN}/report/`, query: { layout: 'single' }, hash: '#tab=meta' })
    const w2 = mount(Redirect, { global: { plugins: [router2] } })
    await flushPromises()
    expect(router2.currentRoute.value.name).toBe('testrun-report')
    expect(router2.currentRoute.value.hash).toBe('#tab=meta')
    w2.unmount()
  })
})

/** the report tree's stored split: a DEVICE PREF `split.report` in the prefs store
 *  since the prefs plane (useSplitWidth.ts SPLIT_PREF_KEYS maps the historical
 *  `tor.report.treeWidth` key onto it; lib/prefs/registry.ts splitReport): null is
 *  "follow the pane" (nothing picked) */
const splitStored = () => usePrefsStore().get('split.report') as number | null
const resetSplit = () => usePrefsStore().resetKey('split.report')

describe('the draggable split + pane fill (add-report-refinements items 3+4; separator unified add-report-ux-refinements item 1)', () => {
  it('the divider is the SHARED separator (WAI-ARIA, live values); ←/→ resize ±32px and persist; double-click resets', async () => {
    resetSplit()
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
    expect(splitStored()).toBe(start)
    await div.trigger('keydown', { key: 'Home' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(240)
    await div.trigger('dblclick')
    expect(Number(div.attributes('aria-valuenow'))).toBe(start)
    // fix round: reset FORGETS the stored pick — the key is gone (the
    // old behavior persisted the numeric default, pinning it forever)
    expect(splitStored()).toBeNull()
    // unwritten, the default follows the pane: widen the window, reset
    // again → the default recomputes from the new width (460 at 1600)
    const vw = window.innerWidth
    window.innerWidth = 1600
    window.dispatchEvent(new Event('resize'))
    await div.trigger('dblclick')
    expect(Number(div.attributes('aria-valuenow'))).toBe(460)
    expect(splitStored()).toBeNull()
    window.innerWidth = vw
    window.dispatchEvent(new Event('resize'))
    w.unmount()
  })

  it('a pointer drag resizes the LEFT pane; persistence lands on release and survives a remount', async () => {
    resetSplit()
    const { w } = await mountReport()
    const el = w.find('[data-testid="report-split"]').element
    el.dispatchEvent(new MouseEvent('pointerdown', { clientX: 340, bubbles: true }))
    await flushPromises()
    expect(el.getAttribute('data-dragging')).toBeDefined()
    el.dispatchEvent(new MouseEvent('pointermove', { clientX: 500, bubbles: true }))
    await flushPromises()
    expect(el.getAttribute('aria-valuenow')).toBe('500')
    // persists on RELEASE, never per move
    expect(splitStored()).toBeNull()
    el.dispatchEvent(new MouseEvent('pointerup', { bubbles: true }))
    await flushPromises()
    expect(el.getAttribute('data-dragging')).toBeNull()
    expect(splitStored()).toBe(500)
    w.unmount()
    const { w: w2 } = await mountReport()
    expect(w2.find('[data-testid="report-split"]').attributes('aria-valuenow')).toBe('500')
    w2.unmount()
  })

  it('the drag clamps pane-relative: never below 240px, never above min(560px, pane − 280px)', async () => {
    resetSplit()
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
    await w.find('[data-testid="detail-tab-metadata"]').trigger('click')
    await flushPromises()
    const chip = w.find('[data-testid="result-tag-smoke"]')
    expect(chip.exists()).toBe(true)
    expect(chip.element.tagName).toBe('BUTTON')
    await chip.trigger('click')
    await flushPromises()
    // the tag popup rides TorPopover (TagLabelPopup): its panel teleports to the layer root
    const filterBtn = document.querySelector<HTMLElement>('[data-testid="tlp-filter"]')
    expect(filterBtn).not.toBeNull()
    filterBtn!.click()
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

describe('the executor’s report is a menu entry (openspec improve-run-view R1)', () => {
  // fix-link-mode-default: embedded mode WINS when results exist; the
  // executor's self-hosted url is offered beside it — never a takeover
  // (that is link mode's card). Since improve-run-view it is an entry of
  // the run's menu at every width: a head link could cut the menu off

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

  async function openMenu(w: Awaited<ReturnType<typeof mountReport>>['w']) {
    await w.find('[data-testid="report-menu"]').trigger('click')
    await flushPromises()
  }
  const entry = () => document.querySelector<HTMLElement>('[data-testid="menu-reporturl"]')
  const WIDTHS = [
    ['wide', false, false],
    ['narrow', false, true],
    ['compact', true, false],
  ] as const

  it.each(WIDTHS)('embedded mode + executor url at %s → an entry, no head link; it opens the url in a new tab', async (_name, compact, narrow) => {
    stubTiers(compact, narrow)
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    withStatus({ url: 'https://ci.example.com/job/42/allure/' })
    const { w } = await mountReport()
    expect(w.find('[data-testid="report-external-chip"]').exists()).toBe(false)
    expect(w.findAll('a').some((l) => l.attributes('href') === 'https://ci.example.com/job/42/allure/')).toBe(false)
    await openMenu(w)
    expect(entry()!.textContent!.trim()).toBe('External report')
    entry()!.click()
    await flushPromises()
    expect(open).toHaveBeenCalledWith('https://ci.example.com/job/42/allure/', '_blank', 'noopener,noreferrer')
    open.mockRestore()
    w.unmount()
  })

  it('embedded mode WITHOUT a url → no entry', async () => {
    // the default mock's report-status has no url — nothing to link
    const { w } = await mountReport()
    await openMenu(w)
    expect(document.querySelector('[data-testid="menu-compare"]')).not.toBeNull()
    expect(entry()).toBeNull()
    w.unmount()
  })

  it('artifact mode with a url → no entry (the artifact url is the internal viewer)', async () => {
    withStatus({ mode: 'artifact', url: `/testruns/${TESTRUN}/report/` })
    const { w } = await mountReport()
    await openMenu(w)
    expect(entry()).toBeNull()
    w.unmount()
  })

  it.each(['javascript:alert(1)', 'data:text/html,<script>alert(1)</script>'])('an unsafe address (%s) is a DISABLED entry and binds no anchor', async (hostile) => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    withStatus({ url: hostile })
    const { w } = await mountReport()
    await openMenu(w)
    expect(entry()!.hasAttribute('disabled')).toBe(true)
    entry()!.click()
    await flushPromises()
    expect(open).not.toHaveBeenCalled()
    expect([...document.querySelectorAll('a')].some((a) => a.getAttribute('href') === hostile)).toBe(false)
    open.mockRestore()
    w.unmount()
  })
})

// run-5 rider (testrunreport-unvalidated-link-href-scheme): report.url
// and report.links are INGESTOR-CONTROLLED opaque strings (synthesize.go
// applies only TrimSpace) — the three href sinks in this view get the
// same isHttpUrl guard ComposedResultDetail applies to the data class.
// Non-http(s) schemes render INERT (a span, never an anchor, or a
// disabled menu entry): a javascript:/data: URL must never bind to href.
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
        // the server's key is `label` (add-project-git-link W7: the
        // report status's links read {label, url} — `name` was
        // today's defect, an empty list label)
        { label: 'Commit', url: 'https://git.example/c/abc123' },
        { label: 'evil', url: 'javascript:alert(1)' },
        { label: 'payload', url: 'data:text/html,boom' },
      ],
    })
    const { w } = await mountReport()
    // the links list rides the META tab now (the summary panel retired)
    await w.find('[data-testid="pane-tab-meta"]').trigger('click')
    await flushPromises()
    // the meta pane's links list: one real anchor, two inert spans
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

// ── fix-mobile-report-regressions task 3: Group + Sort ride the filter ──
// The owner's override of E1 ("The order and groupby menu should move
// down next to the filter"): at the compact tier the grouping row and its
// sort twin leave the tree head and the toolbar and come back as two
// compact LABELED dropdowns beside the filter (name + current value +
// caret); the ⋯ menu carries NO drills. Above 640 nothing changes.

describe('fix-mobile-report-regressions: compact Group and Sort dropdowns next to the filter', () => {
  /** the compact tier rides the tier law's own source: matchMedia says
   *  ≤640 BEFORE the mount (useViewport reads it on mount) */
  function stubCompact(on: boolean) {
    vi.stubGlobal(
      'matchMedia',
      vi.fn((q: string) => ({ matches: on ? q.includes('max-width: 640px)') : !q.includes('max-width: 640px)'), addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    )
  }

  /** TorPopover panels teleport to their own body layer (M3a) — the
   *  hide-confirm precedent: query document.body, never w.find */
  const body = (sel: string) => document.body.querySelector(sel) as HTMLElement | null

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('at compact Group and Sort are labeled dropdowns beside the filter with their CURRENT values; a pick lands and closes', async () => {
    stubCompact(true)
    const { w } = await mountReport()
    // the old rows folded: no tree-head grouping dropdown, no wide sort trigger
    expect(w.find('[data-testid="tree-group-by"]').exists()).toBe(false)
    expect(w.find('[data-testid="report-order"]').exists()).toBe(false)
    expect(w.find('[data-testid="results-tree-sidebar"]').exists()).toBe(true)

    const group = w.find('[data-testid="report-group"]')
    expect(group.exists(), 'the Group dropdown rides the filter cluster').toBe(true)
    expect(group.text()).toContain('Group')
    expect(group.text()).toContain('Suites') // the current value shown
    const sort = w.find('[data-testid="report-order-compact"]')
    expect(sort.text()).toContain('Sort')
    expect(sort.text()).toContain('Run order')

    await group.trigger('click')
    await flushPromises()
    expect(body('[data-testid="group-suite"]')).not.toBeNull()
    expect(body('[data-testid="group-flat"]')).not.toBeNull()
    // the SEAM pick (not a lifted copy) — flat is the sidebar's own mode
    body('[data-testid="group-flat"]')!.click()
    await flushPromises()
    expect(w.find('[data-testid="report-group"]').attributes('aria-expanded')).toBe('false') // a pick closes
    expect(w.find('[data-testid="report-group"]').text()).toContain('Flat')
    // and the ⋯ menu carries no drills (E1 is reverted)
    await w.find('[data-testid="report-menu"]').trigger('click')
    await flushPromises()
    expect(body('[data-testid="menu-group"]')).toBeNull()
    expect(body('[data-testid="menu-sort"]')).toBeNull()
    w.unmount()
  })

  it('the Sort dropdown picks the order and the list refetches under the new key', async () => {
    stubCompact(true)
    const { w } = await mountReport()
    await w.find('[data-testid="report-order-compact"]').trigger('click')
    await flushPromises()
    expect(body('[data-testid="order-compact-name:asc"]')).not.toBeNull()
    body('[data-testid="order-compact-name:asc"]')!.click()
    await flushPromises()
    const listCalls = apiMock.mock.calls.filter(([u]) =>
      String(u).includes(`/testruns/${TESTRUN}/results`) && !String(u).includes('/tree') && !String(u).includes('/attachments'))
    const params = (listCalls.at(-1)![1] as { params?: { order?: string[] } })?.params
    expect(params?.order).toContain('name:asc')
    expect(w.find('[data-testid="report-order-compact"]').text()).toContain('Name')
    w.unmount()
  })

  it('above 640 there are NO compact dropdowns and the toolbar rows stay in place (the desktop is unchanged)', async () => {
    stubCompact(false)
    const { w } = await mountReport()
    expect(w.find('[data-testid="tree-group-by"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-order"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-group"]').exists()).toBe(false)
    await w.find('[data-testid="report-menu"]').trigger('click')
    await flushPromises()
    expect(body('[data-testid="menu-group"]')).toBeNull()
    expect(body('[data-testid="menu-sort"]')).toBeNull()
    w.unmount()
  })
})

// ── fix-l21-muted-words-on-class-fills: the muted-on-fill law (design-system's
// L21) at a site its landed scanner cannot see (the row's fill arrives through a
// :class binding, beyond its template arm). THE SOURCE LAW, the contrast gate's
// `ruleDecl` reading of the file's own style: the step-up names the secondary
// token, the plain rule keeps the muted one ───────────────────────────────────

/** the file's style text: every <style> block, comments blanked (a token
 *  quoted in a comment is never read as a declaration) */
function styleText(rel: string): string {
  return [...readFileSync(join(import.meta.dirname, '..', rel), 'utf8').matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
    .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
    .join('\n')
}

/** the LAST `color` of the rule `selector { … }`: the selector stands alone
 *  or on its own line of a comma group (the first and the last line too); a
 *  later rule of the same selector wins, as in the cascade; null when no rule
 *  of that selector declares the property */
function ruleColor(style: string, selector: string): string | null {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const ruleRe = new RegExp(`(^|[{};\\n])[ \\t]*${esc(selector)}\\s*(,[^{]*)?\\{([^}]*)\\}`, 'g')
  let value: string | null = null
  for (const rule of style.matchAll(ruleRe)) {
    for (const d of rule[3]!.matchAll(/(?:^|[;\n])\s*color\s*:\s*([^;\n]+)/g)) value = d[1]!.trim()
  }
  return value
}

describe('the report\'s quiet .rp-dim words step on their filled rows (fix-l21-muted-words-on-class-fills, the muted-on-fill law L21)', () => {
  const FILE = 'src/views/TestRunReportView.vue'
  const FILLED = ['.rp-pop-item', '.rp-global-row', '.rp-dt-row']
  const AT_REST = ['.rp-pop-item.active', '.rp-global-row.sel', '.rp-dt-row.sel']
  const STEP = [
    '.rp-pop-item:hover .rp-dim',
    '.rp-global-row:hover .rp-dim',
    '.rp-dt-row:hover .rp-dim',
    '.rp-global-row:focus-visible .rp-dim',
    '.rp-dt-row:focus-visible .rp-dim',
    ...AT_REST.map((sel) => `${sel} .rp-dim`),
  ]
  it('the three step-up selectors each name --color-text-secondary, their hover parts and their keyboard-focus twins beside them; the plain .rp-dim keeps --color-text-muted', () => {
    const css = styleText(FILE)
    for (const sel of AT_REST) {
      expect(ruleColor(css, `${sel} .rp-dim`), `${sel} (at rest)`).toBe('var(--color-text-secondary)')
    }
    for (const sel of FILLED) {
      expect(ruleColor(css, `${sel}:hover .rp-dim`), `${sel} (hover)`).toBe('var(--color-text-secondary)')
    }
    // the two rows that paint their hover fill on keyboard focus too (their
    // :focus-visible twin of the hover rule) step their word there as well
    for (const sel of ['.rp-global-row', '.rp-dt-row']) {
      expect(ruleColor(css, `${sel}:focus-visible .rp-dim`), `${sel} (keyboard focus)`).toBe('var(--color-text-secondary)')
    }
    expect(ruleColor(css, '.rp-dim'), 'the plain rule keeps the muted token').toBe('var(--color-text-muted)')
  })
  it('the step-up is ONE rule, every selector leading its own line: the hover parts, then the keyboard-focus twins, then the at-rest parts (as .rp-defect-row.sel .rp-dim stands)', () => {
    const raw = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')
    const group = raw.match(/^((?:\.rp-(?:pop-item|global-row|dt-row)(?::hover|:focus-visible|\.active|\.sel) \.rp-dim\n?,\n)+\.rp-dt-row\.sel \.rp-dim \{)/m)
    expect(group, 'the grouped rule').not.toBeNull()
    expect(group![1]!.split('\n').map((l) => l.replace(/[,{}]$/, '').trim()).filter(Boolean)).toEqual(STEP)
  })
})

// openspec improve-run-view: the head says one thing once
describe('the run view head (openspec improve-run-view)', () => {
  const at = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`

  it('the Overview verb: from 1024 absent with nothing selected and with a test selected (the back verb reads "Overview")', async () => {
    const bare = await mountReport()
    expect(bare.w.find('[data-testid="report-overview-btn"]').exists()).toBe(false)
    bare.w.unmount()
    const picked = await mountReport(`${at}#ra`)
    expect(picked.w.find('[data-testid="report-back-btn"]').text()).toContain('Overview')
    expect(picked.w.find('[data-testid="report-overview-btn"]').exists()).toBe(false)
    picked.w.unmount()
  })

  it.each([
    ['narrow', false, true],
    ['compact', true, false],
  ] as const)('the Overview verb at %s stands: it is the one way to the sheet', async (_name, compact, narrow) => {
    stubTiers(compact, narrow)
    const { w, router } = await mountReport()
    await w.find('[data-testid="report-overview-btn"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#summary')
    w.unmount()
  })

  it('the fact line reads the start relative, the absolute time in its title', async () => {
    const { w } = await mountReport()
    const fact = w.find('[data-testid="run-time-fact"]')
    expect(fact.text()).toBe(`started ${relTime(90)}`)
    expect(fact.attributes('title')).toBe(absTime(90))
    expect(w.find('.rp-left').text()).not.toContain(absTime(90))
    w.unmount()
  })

  it.each([
    ['idle', false],
    ['connecting', false],
    ['live', false],
    ['reconnecting', true],
    ['polling', true],
  ] as const)('the dot on a finished run while the connection is %s: %s', async (conn, shown) => {
    // the state is posed: no stream of the test's own moves it
    const pinia = createPinia()
    const store = useLiveStore(pinia)
    vi.spyOn(store, 'subscribe').mockImplementation(() => () => {})
    const { w } = await mountReport(undefined, pinia)
    // the report is read before the state is posed: the dot's absence is
    // then a fact about the run, not about an empty head
    await vi.waitFor(() => expect(w.find('.rp-left').text()).toContain('Demo suite'))
    store.conn = conn
    await flushPromises()
    expect(w.find('[data-testid="report-live-dot"]').exists()).toBe(shown)
    w.unmount()
  })

  it('a live run wears the dot; the dot leaves when the run finishes, the stream stays subscribed', async () => {
    const pinia = createPinia()
    const store = useLiveStore(pinia)
    const unsubscribe = vi.fn()
    const subscribe = vi.spyOn(store, 'subscribe').mockImplementation(() => unsubscribe)
    const base = apiMock.getMockImplementation()!
    let lifecycle: TestRunDetail['lifecycle'] = 'live'
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
      const u = new URL(typeof url === 'string' ? url : url.toString(), 'http://x').toString()
      if (u.endsWith(`/testruns/${TESTRUN}`)) return { data: { ...run, lifecycle } }
      return base(typeof url === 'string' ? url : url.toString(), opts)
    })
    const { w } = await mountReport(undefined, pinia)
    store.conn = 'live'
    await flushPromises()
    expect(w.find('[data-testid="report-live-dot"]').exists()).toBe(true)
    lifecycle = 'finished'
    // the stream's own event, as a finishing run's last batch sends it
    subscribe.mock.calls[0]![0].onEvent!({ event: 'batch.ingested' } as never)
    await vi.waitFor(() => expect(w.find('[data-testid="report-live-dot"]').exists()).toBe(false), { timeout: 3000 })
    expect(subscribe).toHaveBeenCalled()
    expect(unsubscribe).not.toHaveBeenCalled()
    w.unmount()
  })

  it('Compare with previous run: no base, the session flags ride, the tab stays behind, one history entry', async () => {
    // the lazy route target, loaded before the click: the navigation is then immediate
    await import('@/views/TestRunCompareView.vue')
    const { w, router } = await mountReport(`${at}?show=hidden&tab=history#ra`)
    const push = vi.spyOn(router, 'push')
    const replace = vi.spyOn(router, 'replace')
    await w.find('[data-testid="report-menu"]').trigger('click')
    await flushPromises()
    document.querySelector<HTMLElement>('[data-testid="menu-compare"]')!.click()
    await flushPromises()
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('testrun-compare'))
    expect(router.currentRoute.value.params.testrunId).toBe(TESTRUN)
    expect(router.currentRoute.value.query).toEqual({ show: 'hidden' })
    expect(push).toHaveBeenCalledTimes(1)
    expect(replace).not.toHaveBeenCalled()
    w.unmount()
  })

  // R7: one home per width for the list of failed tests
  const lists = (w: Awaited<ReturnType<typeof mountReport>>['w']) => w.findAll('[data-testid="run-attention"]')

  it('from 1024 the failed tests stand in the overview alone, first in its grid', async () => {
    const { w } = await mountReport()
    await vi.waitFor(() => expect(lists(w)).toHaveLength(1))
    expect(w.find('[data-testid="pane-panel-tests"] [data-testid="run-attention"]').exists()).toBe(false)
    expect(w.find('.ov-grid').element.firstElementChild).toBe(lists(w)[0]!.element)
    w.unmount()
  })

  it.each([
    ['narrow', false, true],
    ['compact', true, false],
  ] as const)('at %s they stand above the filter, leave under one, and the sheet does not repeat them', async (_name, compact, narrow) => {
    stubTiers(compact, narrow)
    const { w, router } = await mountReport()
    await vi.waitFor(() => expect(lists(w)).toHaveLength(1))
    const panel = w.find('[data-testid="pane-panel-tests"]')
    expect(panel.find('[data-testid="run-attention"]').element.nextElementSibling?.classList.contains('rp-controls')).toBe(true)
    await w.find('[data-testid="quick-failures"]').trigger('click')
    await flushPromises()
    expect(lists(w)[0]!.isVisible()).toBe(false)
    await w.find('[data-testid="quick-failures"]').trigger('click')
    await flushPromises()
    expect(lists(w)[0]!.isVisible()).toBe(true)
    // the Defect quick filter is no RSQL chip (client-derived): pinned apart
    await w.find('[data-testid="quick-defect"]').trigger('click')
    await flushPromises()
    expect(lists(w)[0]!.isVisible()).toBe(false)
    await w.find('[data-testid="quick-defect"]').trigger('click')
    await flushPromises()
    expect(lists(w)[0]!.isVisible()).toBe(true)
    // Transition is client-derived too; picking the active kind again clears it
    const pickRegressed = async () => {
      await w.find('[data-testid="quick-transition"]').trigger('click')
      await flushPromises()
      document.querySelector<HTMLElement>('[data-testid="transition-regressed"]')!.click()
      await flushPromises()
    }
    await pickRegressed()
    expect(lists(w)[0]!.isVisible()).toBe(false)
    await pickRegressed()
    expect(lists(w)[0]!.isVisible()).toBe(true)
    await router.push(`${at}#summary`)
    await vi.waitFor(() => expect(document.querySelector('[data-testid="detail-sheet"] .overview .ov-meta')).not.toBeNull())
    expect(document.querySelector('[data-testid="detail-sheet"] [data-testid="run-attention"]')).toBeNull()
    expect(document.querySelectorAll('[data-testid="detail-sheet"] .ov-head h2')).toHaveLength(0)
    w.unmount()
  })
})

/**
 * openspec fix-loading-states, lot 2 (R1, R6): the status pills state nothing
 * of a run that has not answered, and a test the address names stands as its
 * skeleton until it is known.
 */
describe('the report’s first reads (fix-loading-states)', () => {
  const PILLS = ['total', 'failed', 'broken', 'passed', 'skipped']
  const pill = (w: Awaited<ReturnType<typeof mountReport>>['w'], key: string) => w.find(`[data-testid="status-${key}"]`)
  const settle = async () => {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
  }

  /** the reads `held` names wait until the returned release() */
  function holdReads(held: (url: URL) => boolean): () => void {
    let open!: () => void
    const gate = new Promise<void>((r) => (open = r))
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url, opts) => {
      if (held(new URL(String(url), 'http://x'))) await gate
      return inner(url, opts)
    })
    return open
  }
  const runRead = (id: string) => (u: URL) => u.pathname.endsWith(`/testruns/${id}`)
  const resultsRead = (id: string) => (u: URL) => u.pathname.endsWith(`/testruns/${id}/results`)

  it('both reads held: no pill holds a number, each says it is loading and takes no click', async () => {
    holdReads((u) => runRead(TESTRUN)(u) || resultsRead(TESTRUN)(u))
    const { w } = await mountReport()
    for (const key of PILLS) {
      expect(pill(w, key).attributes('disabled'), key).toBeDefined()
      expect(pill(w, key).text(), key).not.toMatch(/\d/)
      expect(pill(w, key).text(), key).toContain('loading')
    }
    w.unmount()
  })

  // the results' answer counts attempts, the run's counters count tests
  // (fix-false-facts R8): a run with a retry shows its N, never N+1 first
  it('the run’s read held, the results answered: no pill holds a number, then the run’s own total', async () => {
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url, opts) => {
      const answer = await inner(url, opts)
      return resultsRead(TESTRUN)(new URL(String(url), 'http://x')) ? { ...(answer as object), page: { total: run.counters.total + 1 } } : answer
    })
    const release = holdReads(runRead(TESTRUN))
    const { w } = await mountReport()
    for (const key of PILLS) {
      expect(pill(w, key).attributes('disabled'), key).toBeDefined()
      expect(pill(w, key).text(), key).not.toMatch(/\d/)
    }
    release()
    await settle()
    expect(pill(w, 'total').text()).toContain(String(run.counters.total))
    expect(pill(w, 'total').text()).not.toContain(String(run.counters.total + 1))
    w.unmount()
  })

  it('a switch to a run not yet read: no number of the former run stands', async () => {
    const { w, router } = await mountReport()
    const badge = () => w.find('[data-testid="pane-tab-tests"]').text()
    expect(pill(w, 'total').text()).toMatch(/\d/)
    expect(badge()).toContain(String(run.counters.total))
    holdReads((u) => runRead('other')(u) || resultsRead('other')(u))
    await router.push({ name: 'testrun-report', params: { spaceId: 'general', project: PROJECT, testrunId: 'other' } })
    await settle()
    for (const key of PILLS) {
      expect(pill(w, key).text(), key).not.toMatch(/\d/)
      expect(pill(w, key).attributes('disabled'), key).toBeDefined()
    }
    expect(badge(), 'the Tests badge').not.toMatch(/\d/)
    w.unmount()
  })

  it('a switch to a run not yet read: the Defects badge holds no number of the former run', async () => {
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url, opts) =>
      new URL(String(url), 'http://x').pathname.endsWith('/defects') ? { data: [], page: { total: 3 } } : inner(url, opts),
    )
    const { w, router } = await mountReport()
    // past the tab data's trailing 250 ms: the feeds are read
    await new Promise((r) => setTimeout(r, 320))
    await flushPromises()
    const badge = () => w.find('[data-testid="pane-tab-defects"]').text()
    expect(badge(), 'the former run is read').toContain('3')
    holdReads((u) => runRead('other')(u) || resultsRead('other')(u))
    await router.push({ name: 'testrun-report', params: { spaceId: 'general', project: PROJECT, testrunId: 'other' } })
    await settle()
    expect(badge(), 'the Defects badge').not.toMatch(/\d/)
    w.unmount()
  })

  it('a test the address names: its skeleton, never a sentence, then its body in the same place', async () => {
    const release = holdReads(resultsRead(TESTRUN))
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#ra`)
    const skeleton = w.find('[data-testid="composed-loading"]')
    expect(skeleton.exists()).toBe(true)
    // busy, and said in words: a label on a role-less box is not read
    expect(skeleton.attributes('aria-busy')).toBe('true')
    expect(skeleton.attributes('aria-label')).toBeUndefined()
    expect(skeleton.find('.tor-sr').text()).toBe('Loading the test detail…')
    expect(w.text()).not.toContain('resolving')
    release()
    await settle()
    expect(w.find('[data-testid="composed-result-detail"]').exists()).toBe(true)
    // no second entrance over the skeleton that already stood there
    expect(w.find('.rp-detail-body').classes()).toContain('rp-detail-still')
    // a test picked afterwards enters as ever
    await router.push({ name: 'testrun-report', params: { spaceId: 'general', project: PROJECT, testrunId: TESTRUN }, hash: '#rb' })
    await settle()
    expect(w.find('.rp-detail-body').classes()).not.toContain('rp-detail-still')
    w.unmount()
  })

  // ── the Defects tab: no "none" and no chip before the run and both feeds
  //    are read for this run ────────────────────────────────────────────
  const DEFECTS_TAB = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report/#tab=defects`
  const feedsRead = (u: URL) => u.pathname.endsWith('/defects') || u.pathname.endsWith('/triage/queue')
  type W = Awaited<ReturnType<typeof mountReport>>['w']
  const holding = (w: W) => w.find('[data-testid="run-defects-loading"]').exists()
  /** past the tab data's trailing 250 ms */
  const fanOut = async () => {
    await new Promise((r) => setTimeout(r, 320))
    await flushPromises()
  }
  const claimsNothing = (w: W, when: string) => {
    expect(holding(w), `${when}: the placeholder`).toBe(true)
    expect(w.find('[data-testid="pane-panel-defects"]').text(), when).not.toMatch(/No defects|linked to a defect|No failures/)
    expect(w.find('[data-testid="registry-chips"]').exists(), `${when}: no chips`).toBe(false)
  }

  it('the Defects tab holds its placeholder while the run is unread, then while the results and the feeds are', async () => {
    const releaseRun = holdReads(runRead(TESTRUN))
    const releaseResults = holdReads(resultsRead(TESTRUN))
    const releaseFeeds = holdReads(feedsRead)
    const { w } = await mountReport(DEFECTS_TAB)
    await fanOut()
    claimsNothing(w, 'all held')
    releaseRun()
    await fanOut()
    claimsNothing(w, 'the run answered, the results held')
    releaseResults()
    await fanOut()
    claimsNothing(w, 'the feeds held')
    releaseFeeds()
    await fanOut()
    expect(holding(w)).toBe(false)
    expect(w.text()).toContain('None of its failures is linked to a defect.')
    w.unmount()
  })

  it('a failed results read on the Defects tab: its error with Retry, never a placeholder without end', async () => {
    let refuse = true
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url, opts) => {
      if (refuse && resultsRead(TESTRUN)(new URL(String(url), 'http://x'))) throw new Error('results refused')
      return inner(url, opts)
    })
    const { w } = await mountReport(DEFECTS_TAB)
    await fanOut()
    const pane = () => w.find('[data-testid="pane-panel-defects"]')
    expect(holding(w)).toBe(false)
    expect(pane().text()).toContain('results refused')
    expect(pane().text()).not.toContain('No defects')
    refuse = false
    await pane().findAll('button').find((b) => b.text().includes('Retry'))!.trigger('click')
    await fanOut()
    expect(pane().text()).not.toContain('results refused')
    expect(pane().text()).toContain('None of its failures is linked to a defect.')
    w.unmount()
  })

  // nothing matches: the flat set answers empty, so no array changes, and
  // the set's ownership alone says that the feeds can be asked
  it('a flat set that answers empty still asks the feeds: the placeholder ends', async () => {
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url, opts) => {
      if (resultsRead(TESTRUN)(new URL(String(url), 'http://x'))) return { data: [], page: { total: 0 } }
      return inner(url, opts)
    })
    const release = holdReads(resultsRead(TESTRUN))
    const { w } = await mountReport(DEFECTS_TAB)
    await fanOut()
    claimsNothing(w, 'the results held')
    release()
    await fanOut()
    expect(holding(w)).toBe(false)
    w.unmount()
  })

  it('a switch away and back before the other run is read asks this run’s feeds again', async () => {
    const { w, router } = await mountReport(DEFECTS_TAB)
    await fanOut()
    expect(holding(w)).toBe(false)
    const asked = () => apiMock.mock.calls.filter(([u]) => String(u).includes('/triage/queue')).length
    const before = asked()
    const release = holdReads((u) => runRead('other')(u) || resultsRead('other')(u))
    const to = (testrunId: string) =>
      router.push({ name: 'testrun-report', params: { spaceId: 'general', project: PROJECT, testrunId }, hash: '#tab=defects' })
    await to('other')
    await settle()
    claimsNothing(w, 'the other run unread')
    await to(TESTRUN)
    await settle()
    claimsNothing(w, 'back, the feeds not asked again yet')
    await fanOut()
    expect(asked(), 'the queue is asked again').toBeGreaterThan(before)
    expect(holding(w)).toBe(false)
    release()
    w.unmount()
  })

  // one feed late: a row of the queue is no whole answer, so neither the
  // row nor a chip stands before the defects are read too
  it('the queue answered and the defects held: the placeholder stands, no chip', async () => {
    const suggestion = {
      id: 's1', projectId: PROJECT, kind: 'fingerprint', caseId: 'case-a', resultId: 'ra', category: 'product',
      state: 'open', sampleMessage: 'boom in the queue', occurrences: 1, firstSeenAt: 1, lastSeenAt: 2,
    }
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url, opts) =>
      new URL(String(url), 'http://x').pathname.endsWith('/triage/queue') ? { data: [suggestion], page: { total: 1 } } : inner(url, opts),
    )
    const release = holdReads((u) => u.pathname.endsWith('/defects'))
    const { w } = await mountReport(DEFECTS_TAB)
    await fanOut()
    claimsNothing(w, 'the defects held')
    release()
    await fanOut()
    expect(holding(w)).toBe(false)
    expect(w.find('[data-testid="pane-panel-defects"]').text()).toContain('boom in the queue')
    expect(w.find('[data-testid="registry-chips"]').exists()).toBe(true)
    w.unmount()
  })

  /**
   * openspec fix-late-answers-and-order, lot 2 (items 3, 4, 5): the head names
   * the run of the address alone; the defect pager waits for both feeds; a
   * failed feed is never an empty one.
   */
  describe('late answers and order (fix-late-answers-and-order)', () => {
    type Inner = (url: string | URL, opts?: { params?: Record<string, unknown> }) => Promise<unknown>
    const OTHER = 'other'
    const toRun = (router: Awaited<ReturnType<typeof mountReport>>['router'], testrunId: string, hash = '') =>
      router.push({ name: 'testrun-report', params: { spaceId: 'general', project: PROJECT, testrunId }, hash })
    /** `answer` returns undefined for the reads it leaves to the world */
    function world(answer: (u: URL) => unknown) {
      const inner = apiMock.getMockImplementation() as Inner
      apiMock.mockImplementation((async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
        const own = await answer(new URL(String(url), 'http://x'))
        return own === undefined ? inner(url, opts) : own
      }) as never)
    }
    const statusRead = (id: string) => (u: URL) => u.pathname.endsWith(`/testruns/${id}/report`)
    const failed500 = () => {
      throw Object.assign(new Error('internal error'), { status: 500 })
    }
    const head = (w: W) => w.find('.rp-panehead h1').text()
    const inDocument = (testid: string) => document.querySelector(`[data-testid="${testid}"]`)

    /** a run that has something to say in every place the head names one */
    const rich: TestRunDetail = {
      ...run,
      title: 'Former suite',
      lifecycle: 'live',
      hidden: { hidden: true, hiddenBy: 'ann' },
      pinned: true,
      finishReason: 'timeout',
      milestone: { id: 'ms_1', name: 'Release 9' } as never,
      properties: { 'env.browser': 'firefox', 'executor.name': 'former-ci', 'build.order': '41', 'build.url': 'https://ci.example.test/41' },
      links: [{ name: 'commit', label: 'commit', url: 'https://git.example.test/c/abc1234', value: 'abc1234def' }],
    }

    it('a switch with the new run’s read held: the head, the Meta tab and the menu name no fact of the former run; a failed read is the error state', async () => {
      let refuse = false
      let open!: () => void
      const gate = new Promise<void>((r) => (open = r))
      world(async (u) => {
        if (runRead(TESTRUN)(u)) return { data: rich }
        if (statusRead(TESTRUN)(u)) {
          return { data: { mode: 'embedded', available: true, url: 'https://ci.example.test/report', links: [{ label: 'Former ticket', url: 'https://t.example.test/1' }] } }
        }
        if (runRead(OTHER)(u)) {
          await gate
          if (refuse) failed500()
        }
        return undefined
      })
      const { w, router } = await mountReport()
      useAuthStore().profile = { kind: 'anonymous' } as never
      useLiveStore().conn = 'live'
      await settle()
      const sub = () => w.find('.rp-sub').text()
      // the former run stands in every place first
      expect(head(w)).toBe('Former suite')
      expect(sub()).toContain('live now')
      expect(w.find('.rp-hidden-tag').exists()).toBe(true)
      expect(w.find('[data-testid="rp-pinned-tag"]').exists()).toBe(true)
      expect(w.find('[data-testid="report-live-dot"]').exists()).toBe(true)
      expect(w.find('[data-testid="run-commit-chip"]').exists()).toBe(true)
      expect(w.find('[data-testid="quick-failures"]').exists()).toBe(true)
      const metaText = () => w.find('[data-testid="run-meta-body"]').text()
      await toRun(router, TESTRUN, '#tab=meta')
      await settle()
      expect(metaText()).toContain('Environments')
      expect(metaText()).toContain('browser')
      expect(metaText()).toContain('firefox')
      expect(metaText()).toContain('former-ci')
      expect(metaText()).toContain('Former ticket')
      await toRun(router, TESTRUN)
      await settle()
      // its unpin dialog stands open when the reader leaves
      await w.find('[data-testid="report-menu"]').trigger('click')
      await settle()
      ;(inDocument('menu-pin') as HTMLButtonElement).click()
      await settle()
      expect(inDocument('pin-confirm'), 'the dialog is open').not.toBeNull()

      await toRun(router, OTHER)
      await settle()
      useLiveStore().conn = 'live'
      await settle()
      expect(head(w)).toBe(shortId('run', OTHER))
      expect(sub(), 'no chip, word, tag or milestone').toBe(shortId('run', OTHER))
      expect(w.find('[data-testid="report-live-dot"]').exists()).toBe(false)
      expect(w.find('.rp-meta-held').exists(), 'the fact line holds its room').toBe(true)
      expect(w.find('.rp-build-fact').exists()).toBe(false)
      expect(w.find('[data-testid="run-commit-chip"]').exists()).toBe(false)
      expect(w.find('[data-testid="run-time-fact"]').exists()).toBe(false)
      expect(w.find('[data-testid="quick-failures"]').exists(), 'the former run’s failures').toBe(false)
      expect(w.find('[data-testid="pane-panel-tests"]').classes()).toContain('rp-tests-held')
      await vi.waitFor(() => expect(inDocument('pin-confirm'), 'the former run’s dialog').toBeNull())
      await w.find('[data-testid="report-menu"]').trigger('click')
      await settle()
      expect(inDocument('menu-compare'), 'the menu is open').not.toBeNull()
      expect(inDocument('menu-pin')).toBeNull()
      expect(inDocument('menu-hide')).toBeNull()
      expect(inDocument('menu-reporturl')).toBeNull()
      await w.find('[data-testid="report-menu"]').trigger('click')

      await toRun(router, OTHER, '#tab=meta')
      await settle()
      const meta = w.find('[data-testid="run-meta-body"]')
      expect(meta.text(), 'no property of the former run, by name or value').not.toMatch(/Environments|browser|firefox|former-ci|Former ticket/)
      expect(meta.text(), 'nothing is said of an unread run').not.toContain('No metadata')
      expect(w.find('[data-testid="run-meta-loading"]').exists()).toBe(true)
      expect(w.find('[data-testid="run-meta-links"]').exists()).toBe(false)

      refuse = true
      open()
      await settle()
      expect(w.find('[data-testid="rp-boot-error"]').exists()).toBe(true)
      expect(w.text()).not.toContain('Former suite')
      w.unmount()
    })

    it('a switch from a link-mode run: no external report card while the new run is read, nor after its status read fails', async () => {
      let openRun!: () => void
      const gate = new Promise<void>((r) => (openRun = r))
      let refused = 0
      world(async (u) => {
        if (statusRead(TESTRUN)(u)) return { data: { mode: 'link', available: true, url: 'https://ci.example.test/report' } }
        if (runRead(OTHER)(u)) {
          await gate
          return { data: { ...run, id: OTHER, title: 'Run B' } }
        }
        if (statusRead(OTHER)(u)) {
          refused++
          failed500()
        }
        return undefined
      })
      const { w, router } = await mountReport()
      expect(w.find('.rp-linkcard').exists()).toBe(true)
      await toRun(router, OTHER)
      await settle()
      expect(w.find('.rp-linkcard').exists(), 'held').toBe(false)
      openRun()
      await settle()
      expect(refused, 'the status read was asked and failed').toBeGreaterThan(0)
      expect(head(w)).toBe('Run B')
      expect(w.find('.rp-linkcard').exists(), 'failed').toBe(false)
      w.unmount()
    })

    it('the former run’s background check, let in after the new run landed, writes nothing', async () => {
      let holdCheck = false
      let open!: () => void
      const gate = new Promise<void>((r) => (open = r))
      let held = 0
      world(async (u) => {
        if (runRead(TESTRUN)(u) && holdCheck) {
          held++
          await gate
          // moved, so the check would write it
          return { data: { ...run, resultSeq: 9 } }
        }
        if (runRead(OTHER)(u)) return { data: { ...run, id: OTHER, title: 'Run B' } }
        return undefined
      })
      const { w, router } = await mountReport()
      expect(head(w)).toBe('Demo suite')
      holdCheck = true
      document.dispatchEvent(new Event('visibilitychange'))
      await settle()
      expect(held, 'the check is out').toBe(1)
      await toRun(router, OTHER)
      await settle()
      expect(head(w)).toBe('Run B')
      // the refresh a check asks for would read B again and heal the write
      holdReads(runRead(OTHER))
      open()
      await settle()
      expect(head(w)).toBe('Run B')
      w.unmount()
    })

    // ── the Defects tab ──────────────────────────────────────────────────
    const dfc = (id: string, updatedAt: number) => ({
      id, projectId: PROJECT, title: `Defect ${id}`, state: 'known', category: 'product', updatedAt, createdAt: 1, createdBy: 't', occurrences: 1,
    })
    const sug = (id: string) => ({
      id, projectId: PROJECT, kind: 'fingerprint', caseId: 'case-a', resultId: 'ra', category: 'product',
      state: 'open', sampleMessage: `boom ${id}`, occurrences: 1, firstSeenAt: 1, lastSeenAt: 2,
    })
    const listed = (rows: unknown[]) => ({ data: rows, page: { total: rows.length } })
    /** `defects` and `queue` answer each read of their feed */
    function feeds(o: { defects: (u: URL) => unknown; queue: (u: URL) => unknown }) {
      world(async (u) => {
        const one = /\/defects\/(dfc_\w+)$/.exec(u.pathname)
        if (one) return { data: { defect: dfc(one[1]!, 1), links: [], occurrences: [], mutes: [] } }
        if (u.pathname.endsWith('/defects')) return o.defects(u)
        if (u.pathname.endsWith('/occurrences')) return { data: [] }
        if (u.pathname.endsWith('/triage/queue')) return o.queue(u)
        return undefined
      })
    }
    const pane = (w: W) => w.find('[data-testid="pane-panel-defects"]')
    const pager = (w: W) => w.find('[data-testid="defect-pager-pos"]')
    const next = (w: W) => w.find('[data-testid="defect-next"]').attributes('disabled')
    const note = (w: W) => w.find('[data-testid="run-defects-note"]')
    const errorRetry = (w: W) => pane(w).find('[role="alert"]').findAll('button').find((b) => b.text().includes('Retry'))
    const lane = (w: W) => w.findComponent(RegistryLane)

    it('the queue held: the pager states no number and takes no step, then reads the whole list', async () => {
      feeds({
        defects: () => listed([dfc('dfc_1', 40)]),
        queue: () => listed([sug('sug_1'), sug('sug_2'), sug('sug_3'), sug('sug_4')]),
      })
      const release = holdReads((u) => u.pathname.endsWith('/triage/queue'))
      const { w } = await mountReport(DEFECTS_TAB)
      await fanOut()
      await vi.waitFor(() => expect(pager(w).exists()).toBe(true))
      expect(pager(w).text()).toBe('')
      expect(pager(w).classes(), 'the place of the position is held').toContain('is-held')
      expect(next(w)).toBeDefined()
      release()
      await fanOut()
      expect(pager(w).text()).toBe('1 / 5')
      expect(pager(w).classes()).not.toContain('is-held')
      expect(next(w)).toBeUndefined()
      w.unmount()
    })

    it('a former run’s queue answer let in after the switch lands nothing', async () => {
      feeds({ defects: () => listed([]), queue: () => listed([sug('sug_1'), sug('sug_2'), sug('sug_3')]) })
      const release = holdReads((u) => u.pathname.endsWith('/triage/queue'))
      const { w, router } = await mountReport(DEFECTS_TAB)
      await fanOut()
      holdReads((u) => runRead(OTHER)(u) || resultsRead(OTHER)(u))
      await toRun(router, OTHER, '#tab=defects')
      // inside the new run's debounce: nothing has asked its queue yet
      release()
      await settle()
      expect(w.find('[data-testid="pane-tab-defects"]').text(), 'the former run’s count').not.toMatch(/\d/)
      w.unmount()
    })

    it('another project under the same run id: the former project’s feed answers land nothing', async () => {
      feeds({ defects: () => listed([dfc('dfc_1', 40)]), queue: () => listed([sug('sug_1'), sug('sug_2')]) })
      const release = holdReads((u) => u.pathname.includes('/projects/demo/') && feedsRead(u))
      const { w, router } = await mountReport(DEFECTS_TAB)
      await fanOut()
      holdReads((u) => u.pathname.includes('/projects/elsewhere/'))
      await router.push({ name: 'testrun-report', params: { spaceId: 'general', project: 'elsewhere', testrunId: TESTRUN }, hash: '#tab=defects' })
      await settle()
      release()
      await settle()
      const badge = w.find('[data-testid="pane-tab-defects"]').text()
      expect(badge, 'the former project’s counts').not.toMatch(/\d/)
      w.unmount()
    })

    it('the queue fails under a landed defect: the row and one note, the pager over the landed list; Retry asks again', async () => {
      let down = true
      feeds({ defects: () => listed([dfc('dfc_1', 40)]), queue: () => (down ? failed500() : listed([sug('sug_1')])) })
      const { w } = await mountReport(DEFECTS_TAB)
      await fanOut()
      await vi.waitFor(() => expect(pager(w).exists()).toBe(true))
      expect(pane(w).text()).toContain('Defect dfc_1')
      expect(note(w).text()).toContain('Suggestions unavailable: server error (500).')
      expect(pane(w).text()).not.toContain('No defects')
      expect(pager(w).text()).toBe('1 / 1')
      // a feed that holds no row states no number
      expect(w.find('[data-testid="status-queue"]').text()).not.toMatch(/\d/)
      down = false
      await note(w).find('button').trigger('click')
      await fanOut()
      expect(note(w).exists()).toBe(false)
      expect(pane(w).text()).toContain('boom sug_1')
      expect(pager(w).text()).toBe('1 / 2')
      w.unmount()
    })

    it('the queue fails under two landed defects: the pager steps', async () => {
      feeds({ defects: () => listed([dfc('dfc_1', 40), dfc('dfc_2', 20)]), queue: failed500 })
      const { w } = await mountReport(DEFECTS_TAB)
      await fanOut()
      await vi.waitFor(() => expect(pager(w).exists()).toBe(true))
      expect(pager(w).text()).toBe('1 / 2')
      expect(next(w)).toBeUndefined()
      w.unmount()
    })

    it('the defects feed fails and the queue is empty: the error with Retry, never "none"; Retry waits, then the rows land', async () => {
      let down = true
      feeds({ defects: () => (down ? failed500() : listed([dfc('dfc_1', 40)])), queue: () => listed([]) })
      const { w } = await mountReport(DEFECTS_TAB)
      await fanOut()
      expect(holding(w)).toBe(false)
      expect(pane(w).text()).toContain('Defects unavailable: server error (500)')
      expect(pane(w).text()).not.toContain('No defects')
      expect(w.find('[data-testid="status-total"]').text(), 'no number over a failed read').not.toMatch(/\d/)
      expect(note(w).exists()).toBe(false)
      down = false
      const release = holdReads((u) => u.pathname.endsWith('/defects'))
      await errorRetry(w)!.trigger('click')
      await settle()
      expect(holding(w), 'asked again').toBe(true)
      expect(pane(w).text()).not.toContain('No defects')
      release()
      await fanOut()
      expect(pane(w).text()).toContain('Defect dfc_1')
      expect(pane(w).text()).not.toContain('unavailable')
      w.unmount()
    })

    it('a failed read keeps the rows of its own filter alone; a refused filter is the bar’s, not a failed feed', async () => {
      let answer: 'rows' | 'down' | 'refused' = 'rows'
      feeds({
        defects: () => {
          if (answer === 'down') failed500()
          if (answer === 'refused') throw Object.assign(new Error('unknown filter field "x"'), { status: 400 })
          return listed([dfc('dfc_1', 40)])
        },
        // a suggestion no filter can list: its row must not count as one here
        queue: () => listed([sug('sug_1')]),
      })
      const { w } = await mountReport(DEFECTS_TAB)
      await fanOut()
      expect(pane(w).text()).toContain('Defect dfc_1')
      // a true-up that fails: the same filter and search, the row stands
      answer = 'down'
      lane(w).vm.$emit('retry')
      await fanOut()
      expect(pane(w).text()).toContain('Defect dfc_1')
      expect(note(w).text()).toContain('Defects unavailable')
      // another filter whose read fails: the former filter's rows go
      lane(w).vm.$emit('update:filter', 'category==product')
      await fanOut()
      expect(pane(w).text()).not.toContain('Defect dfc_1')
      expect(pane(w).text()).toContain('Defects unavailable: server error (500)')
      expect(pane(w).text()).not.toMatch(/No defects/)
      // the server refuses the filter: its words in the bar, the tab up
      answer = 'refused'
      lane(w).vm.$emit('update:filter', 'x==1')
      await fanOut()
      expect(pane(w).text()).not.toContain('Defects unavailable')
      expect(note(w).exists()).toBe(false)
      expect(pane(w).text()).toContain('No list for this filter')
      w.unmount()
    })
  })
})
