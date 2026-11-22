/**
 * The back-navigation law of the report's test-detail selection
 * (owner report 2026-11-09, verbatim: "On a test detail the < back
 * button does not work" — recorded in add-defect-view-refactoring's
 * proposal; this spec pins the actual broken navigation, measured
 * against the parity oracle first).
 *
 * The oracle (vendored awesome dist, internal/reports/vendor/awesome):
 * opening a test result PUSHES a history entry (its result-open
 * navigation passes no `replace`; only in-detail tab switches use
 * `replace:!0`). Browser Back from an open test therefore deselects
 * and returns to the overview INSIDE the report.
 *
 * Testorama's #<resultId> selection wrote the hash with REPLACE-only,
 * hash-only locations — two broken affordances:
 *   1. Back from a test detail EXITS the report (no entry to return
 *      to) — the owner's "< back button does not work".
 *   2. vue-router re-derives the query from the given location alone:
 *      a `{hash}`-only location drops ?nav=0 / ?show=hidden — a bare
 *      embed spontaneously grows the app shell on select, a hidden-run
 *      deep link loses its maintainer flag mid-session.
 *
 *   back-push      tree/failure-group opens PUSH (Back → overview);
 *                  prev/next stepping REPLACES (arrows never spam)
 *   query-kept     every selection hash write carries route.query
 *   in-app back    `(< back)` still clears (regression guard)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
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
// jsdom has no canvas — the overview pane's VChart stubs out (the
// overview mounts inside the report view whenever nothing is selected)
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

import type { ResultItem, TestRunDetail, TreeNode, TreeResult } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory, RouterView } = await import('vue-router')
const { defineComponent, h } = await import('vue')
const { routes } = await import('@/router/routes')
// PRE-LOAD the lazy route targets the probes navigate through
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')

const TESTRUN = 'l1'
const PROJECT = 'demo'
const RUNS_LIST = `/spaces/general/projects/${PROJECT}/testruns`
const REPORT = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`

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
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed', isLatest: true }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed', isLatest: true }),
  mk({ id: 'rc', caseId: 'case-c', name: 'test_flaky', status: 'passed', flaky: true }),
  mk({ id: 'rd', caseId: 'case-d', name: 'test_broken', status: 'broken', retryOf: 'rz' }),
]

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

const detailDoc = {
  id: 'ra', name: 'test_login', fullName: 'test_demo#test_login',
  status: 'failed', start: 100, stop: 105, duration: 5, historyId: 'h1',
  labels: [], groupedLabels: {}, parameters: [], links: [],
  // fix-attachment-back: the deep-link rung needs one attachment on
  // the selected result (the reveal mounts its chip under the
  // Attachments tab)
  attachments: [{ used: true, link: { id: 'ha1', name: 'note.txt', originalFileName: 'note.txt', ext: '.txt', contentType: 'text/plain', contentLength: 5 } }],
}

/** same mock surface as testRunReport.spec.ts: run envelope, flat list,
 *  tree (+children), per-result document, search index — minimal here,
 *  the back law never reads the heavy endpoints */
function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (Array.isArray(v)) {
        for (const item of v) eff.searchParams.append(k, String(item))
      } else if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/document')) {
      const rid = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      const row = rows.find((r) => r.id === rid)
      return { ...detailDoc, id: rid, name: row?.name ?? '' }
    }
    if (u.includes('/results/tree') && eff.searchParams.get('node')) return treeChildren(eff.searchParams.get('node')!)
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return []
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/testcases/') && u.includes('/results')) {
      return { data: [{ id: 'ra', status: 'failed', testrun: { id: TESTRUN } }], page: { total: 1 } }
    }
    if (u.includes(`/testruns/${TESTRUN}/results`) && u.includes('api')) {
      const flt = eff.searchParams.get('filter') ?? ''
      if (flt.startsWith('id==')) {
        const rid = decodeURIComponent(flt.slice(4))
        return { data: rows.filter((r) => r.id === rid), page: { total: 1 } }
      }
      return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: run }
    return { data: {} }
  })
}

/** mount with a REAL prior page behind the report (the back probes
 *  need a second history entry to prove Back stays INSIDE the report) */
async function mountReport(priorPage: string, path = REPORT) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(priorPage)
  await router.push(path)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

const settle = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

/** click the Failing suite's auto-expanded first leaf (test_login) */
async function clickFirstLeaf(w: Awaited<ReturnType<typeof mountReport>>['w']) {
  const leaf = w.findAll('.trow').find((r) => r.text().includes('test_login'))
  expect(leaf).toBeTruthy()
  await leaf!.trigger('click')
  await settle()
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
  // the remount probe plants jsdom history state (what a real
  // Back-restore carries); never let it leak into the next test
  window.history.replaceState(null, '')
})

describe('the back law of the #<resultId> selection (owner report: "< back does not work")', () => {
  it('opening a test PUSHES: browser Back from the detail returns to the report overview (awesome parity), never out of the report', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(false)
    // THE pin: Back lands on the SAME report, selection cleared —
    // with a replace-written hash there is no entry to return to and
    // Back exits to the runs list instead
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    // and Forward re-opens the detail (the hash watcher's deep-link law)
    router.forward()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(w.find('.rp-detail-body').exists()).toBe(true)
    w.unmount()
  })

  it('every selection hash write KEEPS the URL query (?nav=0 bare embed, ?show=hidden maintainer deep link)', async () => {
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}?nav=0&show=hidden`)
    await clickFirstLeaf(w)
    expect(router.currentRoute.value.hash).toBe('#ra')
    // vue-router re-derives the query from the given location alone —
    // a `{hash}`-only location silently drops both flags
    expect(router.currentRoute.value.query.nav).toBe('0')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    // the in-app (< back) keeps them too: dismissal is not a query reset
    await w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('')
    expect(router.currentRoute.value.query.nav).toBe('0')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    w.unmount()
  })

  it('prev/next stepping REPLACES (arrows never pile history entries): Back after a walk lands on the overview', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w) // a real OPEN: its push is the walk's base entry
    expect(router.currentRoute.value.hash).toBe('#ra')
    await w.find('[data-testid="report-next"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rb')
    await w.find('[data-testid="report-next"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rc')
    // one entry per OPEN, none per STEP: Back returns to the unselected
    // report, not through every stepped selection
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    w.unmount()
  })

  it('the DEFECT-TEST drill-down opens as its own history entry (Back returns inside the report)', async () => {
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, unknown> }) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/defects/') && u.includes('/occurrences'))
        return { data: [{ resultId: 'rd', caseId: 'case-d', testrunId: TESTRUN, status: 'broken', createdAt: 5 }] }
      if (u.includes('/defects') && u.includes('api'))
        return { data: [{ id: 'dfx1', projectId: 'demo', title: 'boom group', state: 'known', category: 'product', createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 2 }], page: { total: 1 } }
      return inner(u, opts as never)
    })
    const { w, router } = await mountReport(RUNS_LIST)
    await new Promise((r) => setTimeout(r, 400)) // the debounced tab data
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await new Promise((r) => setTimeout(r, 60))
    // fix-report-tab-hash: the tab click PUSHED its own hash entry
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    // fix-defect-tab-ux: the feed's landing auto-picked dfx1 — its
    // tests list LEFT under the picker; the picker opens for a MANUAL
    // re-pick (the popup is where the rows live now)
    await w.find('[data-testid="run-defect-picker"]').trigger('click')
    await new Promise((r) => setTimeout(r, 30))
    await w.find('[data-testid="run-defect-row-dfx1"]').trigger('click')
    await new Promise((r) => setTimeout(r, 60))
    expect(w.find('[data-testid="run-defect-tests"]').exists()).toBe(true)
    await w.find('[data-testid="run-defect-test-rd"]').trigger('click')
    await settle()
    // the open COMPOSES: the rid and the tab both ride the hash (the
    // legacy #<rid> stays the canonical Tests-tab form)
    expect(router.currentRoute.value.hash).toBe('#rd&tab=defects')
    // Back returns INSIDE the report (to the defect's test list — the
    // tab hash is its entry), and Forward re-opens the detail — the
    // deep-link law
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(w.find('[data-testid="run-defect-tests"]').exists()).toBe(true)
    router.forward()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rd&tab=defects')
    w.unmount()
  })

  it('a TAB click pushes its own history entry (fix-report-tab-hash): Back walks the tab history inside the report', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    await w.find('[data-testid="pane-tab-meta"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=meta')
    // Back pops the Meta entry INSIDE the report — the prior tab
    // returns (the owner: "...I was in another tab, moved somewhere
    // else with a link and use the back button"), never out of it
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(w.find('[data-testid="pane-tab-defects"]').attributes('aria-selected')).toBe('true')
    expect(w.find('[data-testid="run-defects-body"]').exists()).toBe(true)
    w.unmount()
  })

  it('REGRESSION GUARD: the in-app (< back) closes the selection to the overview — and NEVER disables (the honest back)', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    const back = w.find('[data-testid="report-back-btn"]')
    expect(back.attributes('disabled')).toBeUndefined()
    await back.trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('')
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    // THE OVERHAUL PIN (the owner: "The back button does not work in a
    // test run" — the entry posture URL has no hash): still enabled,
    // and the click goes DETERMINISTICALLY to the project's runs list
    expect(w.find('[data-testid="report-back-btn"]').attributes('disabled')).toBeUndefined()
    expect(w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to test runs')
    await w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(router.currentRoute.value.params.project).toBe(PROJECT)
    w.unmount()
  })

  it('the honest back keeps the maintainer flag (?show=hidden rides to the runs list)', async () => {
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}?show=hidden`)
    await w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    w.unmount()
  })
})

describe('the overlay rungs (fix-attachment-back, the owner: "In mobile when i open an attachment i want to use back button to close it")', () => {
  /** NModal teleports its panel to <body> — the assertions read the
   *  document, not the component tree */
  const fullsizeInBody = () => document.body.querySelector('.rp-fullsize')

  it('the full-size details dialog PUSHES full=result: Back closes it STAYING on the report, selection intact', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    expect(router.currentRoute.value.hash).toBe('#ra')
    await w.find('[data-testid="report-fullsize"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra&full=result')
    expect(fullsizeInBody()).toBeTruthy()
    // BACK: the rung pops — the dialog closes, the report beneath is
    // the SAME page (the selection survived, never left the report)
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(fullsizeInBody()).toBeNull()
    expect(w.find('.rp-detail-body').exists()).toBe(true)
    w.unmount()
  })

  it('the full-size dialog\'s X close REPLACES (no history litter): the dismissal never pushes — Back after it lands on the selection, never on a reopened dialog', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    // THE no-litter pin, directly: the dismissal goes through REPLACE
    // (a pushed close would plant an entry Back must walk through —
    // here the URL-walk alone cannot tell, the close target EQUALS the
    // pre-open base, so the router method itself is the evidence)
    const replaceSpy = vi.spyOn(router, 'replace')
    const pushSpy = vi.spyOn(router, 'push')
    await w.find('[data-testid="report-fullsize"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra&full=result')
    expect(pushSpy).toHaveBeenCalled()
    pushSpy.mockClear()
    replaceSpy.mockClear()
    const x = document.body.querySelector('[data-testid="fullsize-close"]')
    expect(x).toBeTruthy()
    x!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(fullsizeInBody()).toBeNull()
    expect(replaceSpy, 'the X close replaces').toHaveBeenCalled()
    expect(pushSpy, 'the X close never pushes').not.toHaveBeenCalled()
    // and Back lands on the pre-open base (the selection), still
    // inside the report — a pushed close would plant an extra entry
    // the walk must first climb (the spy above already pinned the law)
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(fullsizeInBody()).toBeNull()
    w.unmount()
  })

  it('a deep-linked rung SEEDS its base entry: Back from the opened dialog lands ON the report, never off the page', async () => {
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}#ra&full=result`)
    await settle()
    await settle()
    // the seed kept the shareable URL intact (replace stripped, push
    // re-added) while planting a base entry BENEATH it
    expect(router.currentRoute.value.hash).toBe('#ra&full=result')
    expect(fullsizeInBody()).toBeTruthy()
    router.back()
    await settle()
    // THE deep-link law: Back stays inside the report (the unseeded
    // first entry would leave the page entirely)
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(fullsizeInBody()).toBeNull()
    w.unmount()
  })

  it('a deep-linked attachment preview (#att=) reopens on load — the reveal mounts its chip under the Attachments tab, Back closes the preview and keeps the selection', async () => {
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}#ra&att=ha1`)
    // the doc lands async; the reveal waits for it, then the chip's
    // immediate rung watcher opens the preview
    await settle()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra&att=ha1')
    const modal = document.body.querySelector('[data-testid="att-modal"]')
    expect(modal).toBeTruthy()
    expect(modal!.textContent).toContain('note.txt')
    // BACK: the preview closes; the report keeps the selection and the
    // revealed tab (the reader stays where the preview left them)
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(document.body.querySelector('[data-testid="att-modal"]')).toBeNull()
    expect(w.find('.rp-detail-body').exists()).toBe(true)
    w.unmount()
  })
})

describe('the deep-link seed\'s race and remount laws (the fix-round review\'s must-fixes 2+3)', () => {
  it('a CANCELLED boot replace is retried (vue-router resolves cancellations, never rejects): the rung-stripped base still lands beneath the rung', async () => {
    // inline mount (not mountReport): the competitor navigation must
    // fire in the SAME tick as the mount, while the seed's first
    // replace is still pending
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(RUNS_LIST)
    await router.push(`${REPORT}#ra&att=ha1`)
    const View = (await import('@/views/TestRunReportView.vue')).default
    const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    // THE concurrent boot write (the att reveal's tab replace shape)
    // cancels the seed's pending replace — vue-router RESOLVES it with
    // a NavigationFailure instead of rejecting (the pre-fix catch was
    // dead code: the loop ran once, the base never landed)
    void router.replace({ hash: '#ra&tab=attachments' })
    await settle()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra&att=ha1')
    expect(document.body.querySelector('[data-testid="att-modal"]')).toBeTruthy()
    // THE pin: the RETRY planted the rung-stripped base beneath — Back
    // lands on #ra; the dead-catch bug left the competitor's
    // #ra&tab=attachments entry there instead
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(document.body.querySelector('[data-testid="att-modal"]')).toBeNull()
    w.unmount()
  })

  it('a remount on the restored rung entry does NOT re-seed (the base is already beneath): Back walks out in two, never three', async () => {
    // ONE app for the whole dance (a RouterView host): unmounting the
    // LAST app that holds the router resets currentRoute to START
    // ('/') — vue-router's teardown behavior — and boots the remount
    // against empty params; routing through RouterView keeps the app
    // alive across the away-and-Back, exactly like the app shell
    const router = createRouter({ history: createMemoryHistory(), routes })
    router.addRoute({ path: '/away', component: defineComponent({ render: () => h('div', 'away') }) })
    await router.push(RUNS_LIST)
    await router.push(`${REPORT}#ra&att=ha1`)
    const App = defineComponent({ render: () => h(RouterView) })
    const app = mount(App, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra&att=ha1')
    // away-and-Back remounts the view on the SAME rung entry; in a
    // real browser vue-router has written history.state.back on it by
    // then (memory history keeps no window.state — the test plants
    // exactly what the seed's gate reads)
    window.history.replaceState({ back: `${REPORT}#ra` }, '')
    await router.push('/away')
    await settle()
    await router.back()
    await settle()
    await settle()
    // THE pin (ONE dance only): Back pops the rung onto the single
    // base entry, the next Back LEAVES the report — the re-seeding
    // bug stacked [R, R, R#att] and needed a third
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    router.back()
    await settle()
    expect(router.currentRoute.value.name).toBe('testruns')
    app.unmount()
  })
})

