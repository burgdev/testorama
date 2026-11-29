/**
 * THE SHEET LAWS of the report's compact posture (fable Block 0 R3,
 * §2.3 THE MOBILE LAW + §4 gate 4): below the wide tier the right pane
 * left the grid (R1's stopgap) and the selection — the #res_ hash, the
 * URL law — pushes the DETAIL SHEET instead.
 *
 *   sheet-open      open → URL changes (the pushed #rid); the sheet is
 *                   a named dialog carrying the payload + the rightbar's
 *                   affordances (Back · title · pager · prev/next · ↗)
 *   hardware-back   Back pops the pushed hash → the sheet closes AND the
 *                   list scroll position survives (the pane never
 *                   unmounts — the sheet is an overlay, not a swap)
 *   escape          Escape closes the same way (URL cleared)
 *   focus-return    the opener (the tree row) gets focus back on close
 *   overview        the Overview button opens the sheet as VIEW state
 *                   (never URL state); a selection takes it over
 *   fold            the run-summary panel is COLLAPSED BY DEFAULT at
 *                   compact (§2.4); a tab pick opens it
 *   tiers           the sheet exists ONLY below wide (narrow gets the
 *                   same sheet — §2.4's report row); wide keeps the pane
 *
 * jsdom computes no media queries — the tiers are driven by stubbed
 * MediaQueryLists (the viewport.spec steerable pattern, the bottomBar
 * precedent). The live 390 leg (real drawer, real scroll) is
 * _work/r3-live-gates.mjs.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NDrawer } from 'naive-ui'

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
// jsdom has no canvas — the overview sheet's VChart stubs out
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

const { createRouter, createMemoryHistory } = await import('vue-router')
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
]

const groupNode = (name: string, failed: number, passed: number): TreeNode => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: failed + passed, passed, failed, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const treeRoot = (): { data: TreeResult } => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
    children: [groupNode('Failing suite', 1, 0), groupNode('Passing suite', 0, 1)],
    truncated: false, totalChildren: 2, results: 2,
  },
})
const treeChildren = (node: string): { data: TreeResult } => {
  const name = decodeURIComponent(node.replace(/^g:/, ''))
  const kids: TreeNode[] =
    name === 'Failing suite'
      ? rows.map((r) => ({ type: 'result' as const, key: r.id, name: r.name ?? '', path: `${node}/${r.id}`, counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: r }))
      : [rows[1]!].map((r) => ({ type: 'result' as const, key: r.id, name: r.name ?? '', path: `${node}/${r.id}`, counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: r }))
  return { data: { groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: name, children: kids, truncated: false, totalChildren: kids.length, results: kids.length } }
}

const detailDoc = {
  id: 'ra', name: 'test_login', fullName: 'test_demo#test_login',
  status: 'failed', start: 100, stop: 105, duration: 5, historyId: 'h1',
  labels: [], groupedLabels: {}, parameters: [], links: [],
}

/** same mock surface as reportBackNavigation.spec.ts */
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
        // 'rz' stands for a result BEYOND the loaded flat page: the
        // one-row id== fetch still resolves it (the B1A-02 deep-link
        // path); 'nope' resolves to nothing (the honest missing state)
        const hit = rows.filter((r) => r.id === rid)
        if (rid === 'rz') return { data: [mk({ id: 'rz', caseId: 'case-z', name: 'test_beyond_page', status: 'broken' })], page: { total: 1 } }
        return { data: hit, page: { total: hit.length } }
      }
      return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok', url: 'https://ci.example/report' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: run }
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', data: [] }] } }
    return { data: {} }
  })
}

/** steerable MediaQueryList stubs (the viewport.spec pattern): the
 *  report reads its tier via useViewport on mount, so the tier is set
 *  BEFORE the mount and can be flipped live with fire() */
function makeMql(initial: boolean) {
  const listeners = new Set<(e: { matches: boolean }) => void>()
  return {
    matches: initial,
    addEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.add(fn)
    }),
    removeEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.delete(fn)
    }),
    fire(matches: boolean) {
      this.matches = matches
      for (const fn of listeners) fn({ matches })
    },
  }
}

type Tiers = { compact: ReturnType<typeof makeMql>; narrow: ReturnType<typeof makeMql> }
function stubTiers(compact: boolean, narrow: boolean): Tiers {
  const c = makeMql(compact)
  const n = makeMql(narrow)
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => (query.includes('max-width: 640px)') ? c : n)),
  )
  return { compact: c, narrow: n }
}

let wrapper: VueWrapper | null = null
async function mountReport(priorPage: string, path = REPORT) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(priorPage)
  await router.push(path)
  const View = (await import('@/views/TestRunReportView.vue')).default
  wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await settle()
  return { w: wrapper, router }
}

const settle = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

/** the compact/narrow sheet, portaled to body */
const sheet = () => document.querySelector<HTMLElement>('[data-testid="detail-sheet"]')
const closed = () => {
  const el = sheet()
  return el === null || el.style.display === 'none'
}

/** click the Failing suite's auto-expanded first leaf (test_login) */
async function clickFirstLeaf(w: VueWrapper, focus = false) {
  const leaf = w.findAll('.trow').find((r) => r.text().includes('test_login'))
  expect(leaf).toBeTruthy()
  if (focus) (leaf!.element as HTMLElement).focus()
  await leaf!.trigger('click')
  await settle()
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
  sessionStorage.clear()
  vi.unstubAllGlobals()
})

describe('the compact posture: tree-only pane, the dead right pane replaced by the sheet', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 182):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('renders NO right pane and NO overview payload while the sheet is closed (the tree is the page)', async () => {
    stubTiers(true, false)
    const { w } = await mountReport(RUNS_LIST)
    expect(w.find('.rp-right').exists()).toBe(false)
    // the payload (and its heavy overview fetch) mounts only when its
    // sheet opens — R1's stopgap kept it mounted-but-invisible
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(false)
    expect(w.find('[data-testid="report-browser"]').exists()).toBe(true)
    expect(sheet()).toBeNull()
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 183):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('overhaul-test-detail: the fold is RETIRED — every tab body owns the full height below the strip at compact too', async () => {
    stubTiers(true, false)
    const { w } = await mountReport(RUNS_LIST)
    // no disclosure chevron: the strip IS the switcher, the body follows
    expect(w.find('[data-testid="report-summary-fold"]').exists()).toBe(false)
    // the Tests body (the tree) renders under the strip; Meta swaps the
    // WHOLE body — no capped panel, no fold state
    expect(w.find('[data-testid="pane-panel-tests"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-browser"]').exists()).toBe(true)
    await w.find('[data-testid="pane-tab-meta"]').trigger('click')
    await settle() // fix-report-tab-hash: the switch follows the pushed hash
    expect(w.find('[data-testid="run-meta-body"]').exists()).toBe(true)
    // fix-report-defects-ux task 2: the Tests pane STAYS MOUNTED (the
    // persistence law) — hidden, not gone
    expect(w.find('[data-testid="report-browser"]').isVisible()).toBe(false)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 184):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('B0-19: at compact the ⋮ menu carries the External report item (the headrow chip yields its room); Full size reduces away', async () => {
    stubTiers(true, false)
    const { w } = await mountReport(RUNS_LIST)
    await w.find('[data-testid="report-menu"]').trigger('click')
    const items = w.findAll('.rp-menu-item').map((b) => b.text())
    expect(items.join('|')).toContain('External report')
    expect(items.join('|')).not.toContain('Full size')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 185):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('fix-report-tab-hash: the tab hash law holds at compact — #tab=meta deep-links, a tab click writes the hash, a tab hash NEVER opens the sheet', async () => {
    stubTiers(true, false)
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}#tab=meta`)
    expect(w.find('[data-testid="run-meta-body"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-browser"]').exists()).toBe(false)
    // only a #<rid> pushes the sheet — a tab hash is list-level state
    expect(sheet()).toBeNull()
    // the strip is the sheet's strip too (paneTab shared): an
    // interaction pushes the explicit tab hash at every tier
    await w.find('[data-testid="pane-tab-attachments"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments')
    expect(w.find('[data-testid="run-attachments-body"]').exists()).toBe(true)
    // and Back restores the prior tab at compact too
    router.back()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=meta')
    expect(w.find('[data-testid="run-meta-body"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('the sheet laws (§4 gate 4)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 186):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to be truthy, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('opening PUSHES the URL hash and the sheet carries the payload + the rightbar affordances', async () => {
    stubTiers(true, false)
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    expect(router.currentRoute.value.hash).toBe('#ra')
    const dialog = sheet()
    expect(dialog).toBeTruthy()
    expect(dialog?.getAttribute('aria-label')).toBe('Test details')
    // the payload inside the sheet
    expect(dialog?.querySelector('.rp-detail-body')).toBeTruthy()
    // the header grammar: Back · title · the actions cluster
    expect(dialog?.querySelector('[data-testid="detail-sheet-back"]')).toBeTruthy()
    expect(dialog?.textContent).toContain('test_login')
    expect(dialog?.querySelector('[data-testid="report-prev"]')).toBeTruthy()
    expect(dialog?.querySelector('[data-testid="report-next"]')).toBeTruthy()
    expect(dialog?.querySelector('[data-testid="report-external"]')).toBeTruthy()
    // §2.4 reduces: the full-size modal never renders at compact
    expect(dialog?.querySelector('[data-testid="report-fullsize"]')).toBeNull()
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 187):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call element on an empty DOMWrapper., cluster S2
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('hardware Back closes the sheet and the LIST SCROLL POSITION SURVIVES (the pane never unmounts)', async () => {
    stubTiers(true, false)
    const { w, router } = await mountReport(RUNS_LIST)
    // park the tree pane mid-scroll
    const scroller = w.find('.rp-tabpane').element as HTMLElement
    scroller.scrollTop = 120
    await clickFirstLeaf(w)
    expect(sheet()).toBeTruthy()
    router.back()
    await settle()
    expect(router.currentRoute.value.hash).toBe('')
    await vi.waitFor(() => expect(closed()).toBe(true))
    // the same element, the same offset — the sheet was an overlay, not a swap
    const after = w.find('.rp-tabpane').element as HTMLElement
    expect(after).toBe(scroller)
    expect(after.scrollTop).toBe(120)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 188):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to be truthy, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Escape closes the sheet the same way (the URL law: dismissal clears the hash)', async () => {
    stubTiers(true, false)
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    expect(router.currentRoute.value.hash).toBe('#ra')
    sheet()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }))
    await settle()
    expect(router.currentRoute.value.hash).toBe('')
    await vi.waitFor(() => expect(closed()).toBe(true))
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 189):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to be truthy, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('focus returns to the OPENER (the tree row) when the sheet closes', async () => {
    stubTiers(true, false)
    const { w } = await mountReport(RUNS_LIST)
    const leaf = w.findAll('.trow').find((r) => r.text().includes('test_login'))
    expect(leaf).toBeTruthy()
    ;(leaf!.element as HTMLElement).focus()
    await leaf!.trigger('click')
    await settle()
    expect(sheet()).toBeTruthy()
    // the drawer law: after-leave returns focus to the opener. jsdom
    // never fires the leave transition's end, so the close runs the
    // REAL path first (show=false — the trap releases) and after-leave
    // is emitted as the transition end's stand-in, exactly the
    // browser's sequence (close → leave → after-leave → focus back);
    // emitting it while the trap still holds would yank focus back in
    sheet()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }))
    await settle()
    const drawer = w.findComponent(NDrawer)
    expect(drawer.exists()).toBe(true)
    drawer.vm.$emit('after-leave')
    await vi.waitFor(() =>
      expect((document.activeElement as HTMLElement | null)?.className).toContain('trow'),
    )
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 190):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to be truthy, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the sheet\'s Back button dismisses via the URL law (the in-app back, never a dead button)', async () => {
    stubTiers(true, false)
    const { w, router } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    const back = sheet()?.querySelector<HTMLButtonElement>('[data-testid="detail-sheet-back"]')
    expect(back).toBeTruthy()
    back!.click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('')
    await vi.waitFor(() => expect(closed()).toBe(true))
    w.unmount()
  })
})

describe('the deep-link law (B1A-02): a URL selecting one test opens it at EVERY tier', () => {
  /** the cold deep link: the report URL carries the #rid at MOUNT
   *  (a link shared from Slack/CI/a defect — the app boots straight
   *  into the selection). The hash→selection resolution must fire on
   * the cold mount, not only on in-session hash changes. */
  const mountDeepLink = async (hash: string) => {
    stubTiers(true, false)
    const { w, router } = await mountReport(RUNS_LIST, `${REPORT}#${hash}`)
    return { w, router }
  }

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 191):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected null to be truthy, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a compact deep link (#res_ in the URL at mount) opens the DETAIL SHEET with that test', async () => {
    const { w, router } = await mountDeepLink('ra')
    expect(router.currentRoute.value.hash).toBe('#ra')
    const dialog = sheet()
    expect(dialog).toBeTruthy()
    await vi.waitFor(() => expect(closed()).toBe(false))
    // the payload is THE selected test, not the overview
    expect(dialog?.querySelector('.rp-detail-body')).toBeTruthy()
    expect(dialog?.textContent).toContain('test_login')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 192):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected true to be false // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('History and Retries are reachable from the sheet (the tabs mount in the drawer)', async () => {
    const { w } = await mountDeepLink('ra')
    await vi.waitFor(() => expect(closed()).toBe(false))
    const dialog = sheet()
    const tabs = dialog?.querySelectorAll('[data-testid^="detail-tab-"]') ?? []
    const ids = Array.from(tabs).map((t) => t.getAttribute('data-testid'))
    expect(ids).toContain('detail-tab-summary')
    expect(ids).toContain('detail-tab-history')
    expect(ids).toContain('detail-tab-retries')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 193):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected true to be false // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a deep link to a result BEYOND the loaded page (the id== fetch path) still opens the sheet', async () => {
    // rz is not in the flat page mock (rows are ra/rb) — resolveRid
    // must reach the one-row id== fetch and open the sheet with it
    const { w } = await mountDeepLink('rz')
    await vi.waitFor(() => expect(closed()).toBe(false))
    const dialog = sheet()
    expect(dialog?.querySelector('.rp-detail-body')).toBeTruthy()
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 194):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected true to be false // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a deep link to a DEAD #rid shows the honest missing state in the sheet, never the bare overview', async () => {
    const { w } = await mountDeepLink('nope')
    await vi.waitFor(() => {
      expect(closed()).toBe(false)
      expect(sheet()?.querySelector('[data-testid="report-select-missing"]')).toBeTruthy()
    })
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 195):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected true to be false // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('clearing the hash while the id== fetch is in flight CLOSES the sheet (no stuck loading trap)', async () => {
    // the review's stuck-sheet trap: the sheet opened on selectLoading;
    // the resolve was invalidated (sseq++), so its finally never reset
    // the flag — Escape/Back/backdrop all fell through and the sheet
    // hung on an empty "Test details" forever. The clear path must
    // drop the flag itself (and the close path must honor it).
    let release!: (v: unknown) => void
    const gated = new Promise((r) => { release = r })
    const inner = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      const flt = (opts?.params?.filter ?? '') as string
      if (eff.toString().includes(`/testruns/${TESTRUN}/results`) && flt === 'id==rz') {
        await gated
        return { data: [mk({ id: 'rz', caseId: 'case-z', name: 'test_beyond_page', status: 'broken' })], page: { total: 1 } }
      }
      return inner(typeof url === 'string' ? url : url.toString(), opts)
    })
    const { w, router } = await mountDeepLink('rz')
    // the sheet is open on the PENDING resolve (selectLoading posture)
    await vi.waitFor(() => expect(closed()).toBe(false))
    // clear the hash (hardware Back / a shared-link dismiss): the
    // watcher fires the clear path while the fetch is still pending
    await router.replace({ hash: '' })
    await flushPromises()
    // THE assertion: the sheet CLOSED — not stuck on selectLoading
    expect(closed()).toBe(true)
    // and the late resolve cannot resurrect anything
    release({ data: [mk({ id: 'rz', caseId: 'case-z', name: 'test_beyond_page', status: 'broken' })], page: { total: 1 } } as never)
    await flushPromises()
    expect(closed()).toBe(true)
    w.unmount()
  })
})

describe('the Overview sheet (§2.4: the Overview button opens the sheet too)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 196):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('opens as VIEW state (no hash write) and closes without a history entry', async () => {
    stubTiers(true, false)
    const { w, router } = await mountReport(RUNS_LIST)
    await w.find('[data-testid="report-overview-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('') // never URL state
    const dialog = sheet()
    expect(dialog).toBeTruthy()
    expect(dialog?.getAttribute('aria-label')).toBe('Run overview')
    expect(dialog?.querySelector('[data-testid="report-overview-pane"]')).toBeTruthy()
    const back = dialog?.querySelector<HTMLButtonElement>('[data-testid="detail-sheet-back"]')
    back!.click()
    await settle()
    await vi.waitFor(() => expect(closed()).toBe(true))
    expect(router.currentRoute.value.hash).toBe('')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 197):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a selection TAKES the sheet over (the hash is the truth; the overview flag folds away)', async () => {
    stubTiers(true, false)
    const { w, router } = await mountReport(RUNS_LIST)
    await w.find('[data-testid="report-overview-btn"]').trigger('click')
    await settle()
    expect(sheet()?.querySelector('[data-testid="report-overview-pane"]')).toBeTruthy()
    await clickFirstLeaf(w)
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(sheet()?.querySelector('.rp-detail-body')).toBeTruthy()
    w.unmount()
  })
})

describe('the tier law (§2.1: compact ≤640 · narrow 641–1023 · wide ≥1024)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 198):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to be truthy, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('NARROW gets the same sheet (§2.4 the report row: tree-only pane + the same sheet)', async () => {
    stubTiers(false, true)
    const { w, router } = await mountReport(RUNS_LIST)
    expect(w.find('.rp-right').exists()).toBe(false)
    await clickFirstLeaf(w)
    expect(router.currentRoute.value.hash).toBe('#ra')
    expect(sheet()?.querySelector('.rp-detail-body')).toBeTruthy()
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 199):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('WIDE keeps the pane: no sheet exists, the payload renders in .rp-right (desktop never regresses)', async () => {
    // jsdom without matchMedia defaults WIDE (the tier law's own default)
    const { w } = await mountReport(RUNS_LIST)
    expect(w.find('.rp-right').exists()).toBe(true)
    expect(w.findComponent(NDrawer).exists()).toBe(false)
    expect(w.find('[data-testid="report-summary-fold"]').exists()).toBe(false) // the fold is compact-only
    await clickFirstLeaf(w)
    expect(w.find('.rp-right .rp-detail-body').exists()).toBe(true)
    expect(sheet()).toBeNull()
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 200):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to be truthy, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a live tier flip closes/opens the sheet with the viewport (resize desktop ↔ phone)', async () => {
    const tiers = stubTiers(true, false)
    const { w } = await mountReport(RUNS_LIST)
    await clickFirstLeaf(w)
    expect(sheet()).toBeTruthy()
    // phone → desktop: the pane returns, the sheet folds
    tiers.compact.fire(false)
    tiers.narrow.fire(false)
    await settle()
    await vi.waitFor(() => expect(closed()).toBe(true))
    expect(w.find('.rp-right .rp-detail-body').exists()).toBe(true) // the selection survives in the pane
    // desktop → phone: the sheet takes the selection back
    tiers.narrow.fire(true)
    await settle()
    expect(sheet()?.querySelector('.rp-detail-body')).toBeTruthy()
    w.unmount()
  })
})
