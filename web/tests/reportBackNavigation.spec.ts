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
 * RE-VERIFIED AT 3.34.1 (openspec update-vendored-allure-report, task
 * 6.3), by measurement on the real 3.34.1 report (the matching CLI's
 * output over the fixture corpus, served whole): opening a result
 * pushes (history.length 2 → 3, the hash #<resultId>); the in-detail tab
 * switches replace (3 → 3 for History and Attachments, the hash
 * #<resultId>/history and #<resultId>/attachments at the same length);
 * browser Back returns to #results with the tree on screen. The bundle's
 * result-open helper takes `replace` with a false default and the
 * in-detail switches pass true — the 3.16.0 law, unchanged.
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
  // reportCache (the SWR data plane) mints its cache keys through
  // buildUrl — the mock mirrors the real law (arrays append, scalars
  // set, undefined/empty skip) so distinct fetches keep distinct keys
  buildUrl: (path: string, params?: Record<string, string | number | undefined | (string | number)[]>) => {
    const url = new URL(path, 'http://x')
    if (params) {
      for (const [k, v] of Object.entries(params)) {
        if (Array.isArray(v)) {
          for (const item of v) if (item !== undefined && item !== '') url.searchParams.append(k, String(item))
        } else if (v !== undefined && v !== '') url.searchParams.set(k, String(v))
      }
    }
    return url
  },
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
// S6: the rungs are the `?fs=` query grammar (useOverlayRoute) and
// the deep-link seed is ONCE-PER-LOAD module state — the reset hook
// keeps every probe below seeding its own base entry
const { __resetOverlaySeed } = await import('@/composables/useOverlayRoute')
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
    // the runs LIST (the honest back's deterministic destination —
    // TestRunsView mounts on the route-away and its row walk iterates
    // the envelope; the old generic {data:{}} starved it and the
    // iteration throw corrupted the tree, crashing the unmount)
    if (eff.pathname.endsWith('/testruns')) return { data: [run], page: { total: 1 } }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: run }
    // the generic fallback answers the project's many list-ish reads
    // (filters, properties, label-kinds, groupings…) — an ARRAY, never
    // a bare object: every consumer iterates or .finds, and a {}
    // payload throws inside the render that eats it
    return { data: [] }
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

/** TorFullscreen's exit SHRINK runs 320ms before its layer pops — a
 *  close assertion must let the leave finish (the real browser waits
 *  for hidden; jsdom needs the wall clock — mirrors attachmentBack) */
const settleClose = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 400))
  await flushPromises()
}

/** bounded poll — the deterministic replacement for fixed sleeps on
 *  multi-hop async chains (fetch → auto-pick → detail fetch → render):
 *  a fixed ms wait is exactly what made the drill-down flaky (the
 *  chain's length varies with the mock's resolution order, so any
 *  fixed number is wrong once in a while; waiting for the WORLD to
 *  be in the asserted state never is) */
const waitFor = async (pred: () => boolean, what: string, ms = 2000) => {
  const t0 = Date.now()
  while (!pred()) {
    if (Date.now() - t0 > ms) throw new Error(`waitFor timeout: ${what}`)
    await new Promise((r) => setTimeout(r, 10))
  }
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
  // the composable-level seed (useOverlayRoute) is once-per-load
  // module state — reset it or only the FIRST deep-link probe of the
  // file would plant its base entry
  __resetOverlaySeed()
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
      // THE MOCK FIX this test pins: the single-defect GET (DefectView's
      // fetchDetail) is an EXACT /defects/{id} path and must answer the
      // DETAIL shape — the old list branch (u.includes('/defects'))
      // caught it too, the list shape came back, detail.defect stayed
      // undefined and the Overview tab threw on props.defect.id (the
      // unmount crash behind the 1-in-5 flake). Reserved id-less
      // collection literals (/defects/timeline is the BATCHED feed,
      // /defects/resolution-policy the project policy) are excluded;
      // the id SUB-paths (/timeline, /extlinks, /activity) fall through
      // to `inner`, whose defects branch answers array shapes.
      const path = new URL(u, 'http://x').pathname
      if (/\/defects\/(?!timeline$|resolution-policy$)[^/]+$/.test(path))
        return { data: { defect: { id: 'dfc_1', projectId: PROJECT, title: 'boom group', state: 'known', category: 'product', createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 2 }, links: [], occurrences: [] } }
      if (path.endsWith('/defects'))
        return { data: [{ id: 'dfc_1', projectId: PROJECT, title: 'boom group', state: 'known', category: 'product', createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 2 }], page: { total: 1 } }
      return inner(u, opts as never)
    })
    const { w, router } = await mountReport(RUNS_LIST)
    // the tab CLICK itself flushes the tab-data debounce (the feed
    // answers in single-digit ms — the wait was the pause, not the
    // fetch); no fixed 400ms sleep anymore
    await w.find('[data-testid="pane-tab-defects"]').trigger('click')
    await settle()
    // fix-report-tab-hash: the tab click PUSHED its own hash entry
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    // the registry's flat list (the picker is gone) renders the row;
    // a click picks it — the landing's auto-pick may already have
    // (the manual re-pick is the list's own law, pinned here)
    // the open verb is the row's stretched EMPTY button (RegistryRow.vue `.dopen`: its name rides
    // the title and aria-label, never its text), so the row is found by its id and its title
    const row = () => {
      // the fixture id wears the WIRE prefix dfc_ (entityId): the report's
      // pick kind is the id's own grammar (a bare id reads as an
      // attachments pick: fix-phone-tier-report-and-picker-defects)
      const r = w.find('[data-row-id="dfc_1"]')
      return r.exists() && r.text().includes('boom group') ? r.find('button.dopen') : undefined
    }
    await waitFor(() => !!row()?.exists(), 'the defect row to render')
    await row()!.trigger('click')
    // fix-defects-tab-390-no-detail: the pick is URL state — the row's
    // open pushed its own entry, and it lands before the test's click
    await settle()
    // the pick owns the report's detail plane: the run-scoped tests
    // list above the FULL DefectView, whose single-defect fetch now
    // gets the DETAIL shape (the fix above)
    await waitFor(() => w.find('[data-testid="run-defect-tests"]').exists(), 'the run-scoped tests list')
    await w.find('[data-testid="run-defect-test-rd"]').trigger('click')
    await settle()
    // the open COMPOSES: the rid, the tab and the KEPT pick ride the
    // hash (the legacy #<rid> stays the canonical Tests-tab form)
    expect(router.currentRoute.value.hash).toBe('#rd&tab=defects&pick=dfc_1')
    // Back returns INSIDE the report (to the defect's test list — the
    // tab hash is its entry), and Forward re-opens the detail — the
    // deep-link law
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(w.find('[data-testid="run-defect-tests"]').exists()).toBe(true)
    router.forward()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rd&tab=defects&pick=dfc_1')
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

describe('the overlay rungs (fix-attachment-back → S6, the owner: "In mobile when i open an attachment i want to use back button to close it")', () => {
  /** TorFullscreen teleports its panel into the layer root under
   *  <body> — the assertions read the document, not the component
   *  tree. S6 moved the rungs onto the `?fs=<kind>:<key>` QUERY
   *  grammar (useOverlayRoute, DESIGN §7.4/§7.8): the hash keeps the
   *  #<rid> selection, the query carries the artifact — the hash
   *  assertions below read both (mirrors attachmentBack.spec.ts) */
  const fullsizeInBody = () => document.body.querySelector('[data-testid="tor-fullscreen"] .rp-fullsize-body')

  it('the full-size details dialog PUSHES ?fs=result:<rid>: Back closes it STAYING on the report, selection intact', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    expect(router.currentRoute.value.hash).toBe('#ra')
    await w.find('[data-testid="report-fullsize"]').trigger('click')
    await settle()
    // S6: the rung is the `?fs=` query now — the hash keeps the
    // selection beneath it (useOverlayRoute's hash-rides law)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBe('result:ra')
    expect(fullsizeInBody()).toBeTruthy()
    // BACK: the rung pops — the dialog closes, the report beneath is
    // the SAME page (the selection survived, never left the report)
    router.back()
    await settleClose()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBeUndefined()
    expect(fullsizeInBody()).toBeNull()
    expect(w.find('.rp-detail-body').exists()).toBe(true)
    w.unmount()
  })

  it('the full-size dialog\'s X close REPLACES (no history litter): the dismissal never pushes — Back after it lands on the selection, never on a reopened dialog', async () => {
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    // THE no-litter pin, directly: the dismissal NEVER pushes (a
    // pushed close would plant an entry Back must walk through — here
    // the URL-walk alone cannot tell, the close target EQUALS the
    // pre-open base, so the router method itself is the evidence).
    // closeOverlay picks its branch by history.state: memory history
    // carries none, so the X lands on the REPLACE branch (the flag
    // dropped); a real browser's pushed-open case reads state.back
    // and pops with back() — never a push in either branch
    const replaceSpy = vi.spyOn(router, 'replace')
    const pushSpy = vi.spyOn(router, 'push')
    await w.find('[data-testid="report-fullsize"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBe('result:ra')
    expect(pushSpy).toHaveBeenCalled()
    pushSpy.mockClear()
    replaceSpy.mockClear()
    const x = document.body.querySelector('[data-testid="tor-fullscreen-close"]')
    expect(x).toBeTruthy()
    x!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await settleClose()
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBeUndefined()
    expect(fullsizeInBody()).toBeNull()
    expect(replaceSpy, 'the X close replaces').toHaveBeenCalled()
    expect(pushSpy, 'the X close never pushes').not.toHaveBeenCalled()
    // and Back lands on the pre-open base (the selection), still
    // inside the report — a pushed close would plant an extra entry
    // the walk must first climb (the spy above already pinned the law)
    router.back()
    await settleClose()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(fullsizeInBody()).toBeNull()
    w.unmount()
  })

  it('a deep-linked rung SEEDS its base entry: Back from the opened dialog lands ON the report, never off the page', async () => {
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}?fs=result:ra#ra`)
    // the selection restore (hash → filtered fetch → selected) gates
    // the dialog's open — wait for the WORLD, not a fixed sleep
    await waitFor(() => !!fullsizeInBody(), 'the deep-linked full-size dialog to open')
    // the seed kept the shareable URL intact (replace stripped, push
    // re-added) while planting a base entry BENEATH it
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBe('result:ra')
    expect(fullsizeInBody()).toBeTruthy()
    router.back()
    await settleClose()
    // THE deep-link law: Back stays inside the report (the unseeded
    // first entry would leave the page entirely)
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBeUndefined()
    expect(fullsizeInBody()).toBeNull()
    w.unmount()
  })

  it('a deep-linked attachment preview (?fs=att:) reopens on load — the reveal mounts its chip under the Attachments tab, Back closes the preview and keeps the selection', async () => {
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}?fs=att:ha1#ra`)
    // the doc lands async; the reveal waits for it, then the chip's
    // immediate rung watcher opens the preview — wait for the WORLD
    await waitFor(() => !!document.body.querySelector('[data-testid="att-modal"]'), 'the deep-linked preview to open')
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBe('att:ha1')
    // the name rides the TorFullscreen header now (S6: the primitive's
    // title bar); the att-modal body is the artifact itself
    expect(document.body.querySelector('[data-testid="tor-fullscreen"]')!.textContent).toContain('note.txt')
    // BACK: the preview closes; the report keeps the selection and the
    // revealed tab (the reader stays where the preview left them)
    router.back()
    await settleClose()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBeUndefined()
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
    await router.push(`${REPORT}?fs=att:ha1#ra`)
    const View = (await import('@/views/TestRunReportView.vue')).default
    const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    // THE concurrent boot write (the att reveal's tab replace shape —
    // ComposedResultDetail's tab→URL writer keeps the `?fs=` rung and
    // rides the hash) cancels the seed's pending replace — vue-router
    // RESOLVES it with a NavigationFailure instead of rejecting (the
    // pre-fix catch was dead code: the loop ran once, the base never
    // landed)
    void router.replace({ query: { fs: 'att:ha1', tab: 'attachments' }, hash: '#ra' })
    await waitFor(() => !!document.body.querySelector('[data-testid="att-modal"]'), 'the deep-linked preview to open')
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBe('att:ha1')
    // THE pin: the RETRY planted the rung-stripped base beneath — Back
    // lands on the bare #ra selection; the dead-catch bug left the
    // competitor's tab entry there instead
    router.back()
    await settleClose()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBeUndefined()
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
    await router.push(`${REPORT}?fs=att:ha1#ra`)
    const App = defineComponent({ render: () => h(RouterView) })
    const app = mount(App, { global: { plugins: [router] }, attachTo: document.body })
    await settle()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBe('att:ha1')
    // away-and-Back remounts the view on the SAME rung entry; in a
    // real browser vue-router has written history.state.back on it by
    // then (memory history keeps no window.state — the test plants
    // exactly what the seed's gate reads: the base beneath the rung
    // is the fs-stripped selection entry)
    window.history.replaceState({ back: `${REPORT}#ra` }, '')
    await router.push('/away')
    await settle()
    router.back()
    await settle()
    await settle()
    // THE pin (ONE dance only): Back pops the rung onto the single
    // base entry, the next Back LEAVES the report — the re-seeding
    // bug stacked [R, R, R?fs=att] and needed a third
    router.back()
    await settle()
    expect(router.currentRoute.value.path).toBe(REPORT)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(router.currentRoute.value.query.fs).toBeUndefined()
    router.back()
    await settle()
    expect(router.currentRoute.value.name).toBe('testruns')
    app.unmount()
  })
})

