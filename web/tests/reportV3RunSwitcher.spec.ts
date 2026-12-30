/**
 * report-v3 L4 spec (openspec add-report-v3, item 6): the run context.
 *
 *   the breadcrumb — the BARE mount (?nav=0) trail shows it inside
 *           the report (Projects › project › RunSwitcher); with the
 *           app shell present the trail lives in the TOP BAR instead
 *           (fix-one-shell M4 — the shell contract is oneShell.spec;
 *           the run list stays LAZY either way)
 *   the RunSwitcher — the run dropdown (like the project switcher):
 *           status + labels + dates per row, a quick filter, the
 *           same-ref lineage first (the history-adjacent navigation,
 *           server-scoped via the run list's RSQL filter), keyboard-
 *           complete (the WAI-ARIA combobox: ↓/↑/Home/End/Enter/Esc)
 *   the C4 contract — role=base + exclude + the C3 hint
 *           (base.resolved/policy) mark the resolved compare base
 *
 * Mount economy: only the two breadcrumb tests mount the full report
 * view (the wiring proofs); the switcher's own behavior mounts the
 * standalone component — it never routes, it emits.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, DOMWrapper } from '@vue/test-utils'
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
  // reportCache (fetchRun/fetchResults ride swrApi) keys through
  // buildUrl — the same minimal same-origin resolver
  // reportBackNavigation's mock carries (the boot fetch moved onto
  // swrApi in a landed change; this spec's mock never widened with
  // it, so every view-mount test died in rp-boot-error — the S6 fix
  // round's catch)
  buildUrl: (path: string, params?: Record<string, unknown>) => {
    const u = new URL(path, 'http://x')
    for (const [k, v] of Object.entries(params ?? {})) {
      if (Array.isArray(v)) for (const it of v) u.searchParams.append(k, String(it))
      else if (v !== undefined) u.searchParams.set(k, String(v))
    }
    return u
  },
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

import type { ResultItem, TestRunDetail, TestRunItem, TreeNode } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')
const RunSwitcher = (await import('@/components/report/RunSwitcher.vue')).default
const { relTime } = await import('@/lib/format')
const { default: View } = await import('@/views/TestRunReportView.vue')

const PROJECT = 'demo'
const TESTRUN = 'l4'
const REF = 'l4-1'

const now = Date.now()
const run: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: REF, title: 'L4 suite',
  createdAt: now - 60_000, startedAt: now - 60_000, endedAt: now - 30_000, resultSeq: 6,
  counters: { passed: 2, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 4, flaky: 0, newFails: 0 },
  properties: { branch: 'main', 'env.browser': 'chromium' },
}

/** the lineage + the noise: r-prev/r-old share the ref, r-foreign does
 * not (the scope toggle's proof); R_OLD carries a wire properties map
 * (the wire-gap note: rows light up the moment the list ships one) */
const listRun = (over: Partial<TestRunItem> & { properties?: Record<string, string> }): TestRunItem => ({
  id: 'x', projectId: PROJECT, lifecycle: 'finished', verdict: 'passed',
  createdAt: now - 1000, resultSeq: 1,
  counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 },
  ...over,
})
const R_PREV = listRun({ id: 'r-prev', title: 'Nightly #141', externalRef: REF, verdict: 'passed', createdAt: now - 3_600_000, startedAt: now - 3_600_000 })
const R_OLD = listRun({ id: 'r-old', title: 'Nightly #140', externalRef: REF, verdict: 'failed', createdAt: now - 86_400_000, startedAt: now - 86_400_000, properties: { branch: 'main', 'env.browser': 'firefox' } })
const R_FOREIGN = listRun({ id: 'r-foreign', title: 'Feature CI #9', externalRef: 'feature-9', verdict: 'failed', createdAt: now - 7200_000 })
const CURRENT_LISTED = listRun({ id: TESTRUN, title: 'L4 suite', externalRef: REF, verdict: 'failed', createdAt: now - 60_000, startedAt: now - 60_000, counters: run.counters })
const ALL_RUNS = [CURRENT_LISTED, R_PREV, R_FOREIGN, R_OLD]
const REF_RUNS = ALL_RUNS.filter((r) => r.externalRef === REF)

/** per-test mock behavior knobs (holdList parks the list response on a
 * manual gate — the mid-fetch race tests) */
let mockBehavior: { failList?: boolean; page2?: boolean; holdList?: boolean } = {}
let listGate: { resolve: (v: unknown) => void } | null = null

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
    const rid = (u.match(/\/testruns\/([^/?]+)/) ?? [])[1] ?? TESTRUN
    if (u.includes('/hide') || u.includes('/unhide')) return { data: {} }
    if (u.includes('/props')) return { data: [] }
    if (u.includes('/document')) {
      const did = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      return { id: did, name: '', status: 'passed', labels: [], groupedLabels: {}, parameters: [], links: [] }
    }
    if (u.includes('/results/tree')) {
      // node expansions return LEAVES (the sidebar auto-expands to the
      // first failure — an always-expandable mock recurses forever)
      const node = eff.searchParams.get('node') ?? ''
      const leaf = (r: ResultItem): TreeNode => ({
        type: 'result', key: r.id, name: r.name ?? '', path: `${node}/${r.id}`,
        counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 },
        expandable: false, result: r,
      })
      return {
        data: {
          groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: node,
          children: node ? viewRows.map(leaf) : [groupNode()], truncated: false, totalChildren: 1, results: viewRows.length,
        },
      }
    }
    if (u.includes('search-index.json')) return viewRows.map((r) => ({ id: r.id, name: r.name, fullName: r.fullName, labels: '' }))
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/testcases/') && u.includes('/results')) return { data: [{ id: 'h1', status: 'passed', testrun: { id: rid } }], page: { total: 1 } }
    if (u.includes('/results/groupings')) return { data: [{ key: 'suite', label: 'Suites' }] }
    if (u.includes('/report/settings')) return { data: {} }
    if (u.includes('/results') && u.includes('api')) return { data: viewRows, page: { limit: 500, offset: 0, total: viewRows.length } }
    if (u.includes('/report') && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    // the RUN LIST (the switcher's source): the server-side ref filter
    // AND the keyset cursor both honored ("the run-list source supports
    // filter")
    if (/\/testruns(\?|$)/.test(u.replace('http://x', '')) || u.endsWith('/testruns')) {
      if (mockBehavior.holdList) return new Promise((resolve) => { listGate = { resolve } })
      if (mockBehavior.failList) throw new Error('boom')
      const filter = eff.searchParams.get('filter') ?? ''
      const wantRef = (filter.match(/external_ref==(.+)$/) ?? [])[1]
      const after = eff.searchParams.get('after') ?? ''
      let data = wantRef ? ALL_RUNS.filter((r) => r.externalRef === wantRef) : ALL_RUNS
      if (after) data = mockBehavior.page2 ? [listRun({ id: 'r-ancient', title: 'Nightly #139', externalRef: REF, createdAt: now - 172_800_000 })] : []
      const next = after ? '' : `http://x/api/v1/projects/${PROJECT}/testruns?limit=50&order=created:desc&after=CURSOR`
      return { data, page: { total: data.length }, links: { next } }
    }
    if (u.includes('/testruns/') && u.includes('api')) return { data: rid === TESTRUN ? run : { ...run, id: rid, title: 'Nightly #141', externalRef: REF } }
    return { data: {} }
  })
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})
const viewRows = [mk({ id: 'rx1', caseId: 'case-x', name: 'test_one', fullName: 'demo#test_one', status: 'failed', seq: 1 })]
const groupNode = (): TreeNode => ({
  type: 'group', key: 'Suite', name: 'Suite', path: 'g:Suite',
  counters: { total: 1, passed: 0, failed: 1, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})

async function mountReport(path = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

/** the standalone switcher, opened (the component owns its fetch) */
async function mountSwitcher(props: Record<string, unknown> = {}) {
  const w = mount(RunSwitcher, {
    props: { project: PROJECT, current: TESTRUN, refScope: REF, currentDetail: run, ...props },
    attachTo: document.body,
  })
  await w.find('[data-testid="run-switcher"]').trigger('click')
  await flushPromises()
  return w
}

const listCalls = () =>
  apiMock.mock.calls.filter(([u]) => /\/testruns(\?|$)|\/testruns$/.test(String(u).replace('http://x', '')) && String(u).includes('/api/'))

// ── THE TORPOPOVER READ (the S6 fix round's port): RunSwitcher's
// panel rides TorPopover, which TELEPORTS it into the layer stack's
// own container on <body> — `w.find` (the component tree) can never
// see it. Every panel assertion reads the DOCUMENT; the trigger (not
// teleported) still reads through `w`. Closes that go through the
// layer stack (Esc on the footer, outside pointerdown) ride the
// engine's 120ms exit fade before the content unmounts.
const bodyHas = (sel: string) => document.querySelector(sel) !== null
const bodyFind = (sel: string) => {
  const el = document.querySelector<HTMLElement>(sel)
  return el ? new DOMWrapper(el) : undefined
}
const bodyText = (sel: string) => document.querySelector(sel)?.textContent ?? ''
/** the exit fade (TorPopover's 120ms opacity fade) + slack */
const fadeSettled = () => new Promise((r) => setTimeout(r, 170))
/** the panel rows, from the document (see bodyHas) */
const rowIds = () =>
  [...document.querySelectorAll('[data-testid^="run-switcher-opt-"]')].map((o) => o.getAttribute('data-testid'))

beforeEach(() => {
  setActivePinia(createPinia())
  mockBehavior = {}
  listGate = null
  mockApi()
  try {
    sessionStorage.clear()
  } catch {
    /* storage unavailable — defaults stand */
  }
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('item 6 — the breadcrumb shows the report (view wiring)', () => {
  it('renders the trail: Projects › project NAME › the run switcher, the trigger carrying the current run; the list is LAZY', async () => {
    // fix-one-shell M4: the in-pane trail is the BARE mount's (no app
    // shell — ?nav=0); ux-overhaul #7: the trail renders through the
    // ONE crumb component and the project segment reads the NAME
    // — seed the listing first
    const { useProjectsStore } = await import('@/stores/projects')
    useProjectsStore().items = [{ id: PROJECT, name: 'Project demo', createdAt: 1, testruns: 1 }] as never
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report?nav=0`)
    const nav = w.find('[data-testid="report-breadcrumb"]')
    expect(nav.exists()).toBe(true)
    expect(nav.attributes('aria-label')).toBe('Breadcrumb')
    expect(nav.find('.bc-crumb.root').text()).toContain('Projects')
    // the project segment: the NAME (never the raw id) when the
    // listing has loaded; the id only as the pre-load fallback
    expect(w.find('[data-testid="report-crumb-project"]').text()).toBe('Project demo')
    expect(w.find('[data-testid="report-crumb-project"]').attributes('title')).toBe('Test runs of Project demo')
    // the trigger: the CURRENT run's title, collapsed, labeled for SRs
    const trigger = w.find('[data-testid="run-switcher"]')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(trigger.attributes('aria-haspopup')).toBe('dialog')
    expect(trigger.text()).toContain('L4 suite')
    expect(trigger.attributes('aria-label')).toContain('Switch to another test run')
    // opening the report fetches no run list (the popover is on-demand)
    expect(listCalls()).toHaveLength(0)
    w.unmount()
  })

  it('before the listing loads the project segment degrades to the id (never an empty label)', async () => {
    const { w } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report?nav=0`)
    expect(w.find('[data-testid="report-crumb-project"]').text()).toBe(PROJECT)
    w.unmount()
  })

  it('the project crumb links to the project runs', async () => {
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report?nav=0`)
    await w.find('[data-testid="report-crumb-project"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(router.currentRoute.value.params.project).toBe(PROJECT)
    w.unmount()
  })

  it('a switch is ONE route navigation: the view re-boots onto the new run', { timeout: 15000 }, async () => {
    const { w, router } = await mountReport(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report?nav=0`)
    await w.find('[data-testid="run-switcher"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="run-switcher-opt-r-prev"]') as HTMLElement).click()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.params.testrunId).toBe('r-prev')
    // the popover closed; the boot watcher re-fetched the new run and
    // the trigger re-labels onto it (the panel is teleported — the
    // document, never the component tree)
    await new Promise((r) => setTimeout(r, 20))
    await flushPromises()
    expect(bodyHas('[data-testid="run-switcher-pop"]')).toBe(false)
    // the trigger re-labels onto the NEW run: its detail (openspec
    // fix-late-answers-and-order, item 3: the switcher's ref scope dips to
    // '' while the new run is read, and its own rescope law drops the
    // cached rows; the next open fetches the lineage again)
    expect(w.find('[data-testid="run-switcher"]').text()).toContain('Nightly #141')
    expect(w.find('[data-testid="run-switcher"]').attributes('aria-expanded')).toBe('false')
    w.unmount()
  })
})

describe('item 6 — the RunSwitcher: status + labels + quick filter', () => {
  it('opens the SAME-REF lineage (server-scoped) with status, labels, dates and the this-run mark', async () => {
    const w = await mountSwitcher()
    // the lineage rode the run list's RSQL filter
    const scoped = listCalls().find(([, o]) => (o?.params?.filter as string)?.includes(`external_ref==${REF}`))
    expect(scoped).toBeTruthy()
    expect(rowIds()).toEqual([`run-switcher-opt-${TESTRUN}`, 'run-switcher-opt-r-prev', 'run-switcher-opt-r-old'])
    // row anatomy: the status word (color never alone), the relative
    // date, the label chips (the current run merges its detail
    // properties), and the this-run mark
    const nowRow = bodyFind(`[data-testid="run-switcher-opt-${TESTRUN}"]`)!
    expect(nowRow.text()).toContain('failed')
    expect(nowRow.text()).toContain('this run')
    expect(nowRow.find('[data-testid="run-switcher-label-branch"]').text()).toBe('branch:main')
    expect(nowRow.find('[data-testid="run-switcher-label-env.browser"]').exists()).toBe(true)
    // a wire-carried properties map renders its chips too
    expect(bodyFind('[data-testid="run-switcher-opt-r-old"]')!.find('[data-testid="run-switcher-label-env.browser"]').text()).toBe('env.browser:firefox')
    expect(bodyFind('[data-testid="run-switcher-opt-r-prev"]')!.text()).toContain('passed')
    expect(bodyFind('[data-testid="run-switcher-opt-r-prev"]')!.text()).toContain('1h ago')
    // aria: listbox + options + the combobox wiring on the filter input
    const input = bodyFind('[data-testid="run-switcher-filter"]')!
    expect(input.attributes('role')).toBe('combobox')
    expect(input.attributes('aria-controls')).toBeTruthy()
    expect(nowRow.attributes('aria-selected')).toBe('true') // parked on the current run
    w.unmount()
  })

  it('the quick filter narrows client-side; no-match is honest with a clear button', async () => {
    const w = await mountSwitcher()
    const input = bodyFind('[data-testid="run-switcher-filter"]')!
    await input.setValue('141')
    expect(rowIds()).toEqual(['run-switcher-opt-r-prev'])
    // labels are searchable too
    await input.setValue('firefox')
    expect(rowIds()).toEqual(['run-switcher-opt-r-old'])
    await input.setValue('zzz-nothing')
    expect(rowIds()).toEqual([])
    expect(bodyText('[data-testid="run-switcher-pop"]')).toContain('No runs match')
    await bodyFind('[data-testid="run-switcher-clear"]')!.trigger('click')
    expect(rowIds().length).toBe(3)
    w.unmount()
  })

  it('the scope toggle widens to every run of the project (a second, unscoped fetch)', async () => {
    const w = await mountSwitcher()
    await bodyFind('[data-testid="run-switcher-scope"]')!.trigger('click')
    await flushPromises()
    expect(listCalls().some(([, o]) => !o?.params?.filter)).toBe(true)
    const ids = rowIds()
    expect(ids).toContain('run-switcher-opt-r-foreign')
    expect(ids.length).toBe(4)
    w.unmount()
  })

  it('keyboard-complete: ↓ walks (aria-activedescendant follows), Home/End jump, Enter selects, Escape returns focus', async () => {
    const w = await mountSwitcher()
    const input = bodyFind('[data-testid="run-switcher-filter"]')!
    // active parked on the current run (opt 0); one ↓ walks to r-prev
    await input.trigger('keydown', { key: 'ArrowDown' })
    const activeId = input.attributes('aria-activedescendant')
    expect(activeId).toMatch(/-opt-1$/)
    const activeOpt = [...document.querySelectorAll('[data-testid^="run-switcher-opt-"]')].find((o) => o.getAttribute('id') === activeId)
    expect(activeOpt!.getAttribute('aria-selected')).toBe('true')
    expect(activeOpt!.textContent).toContain('Nightly #141')
    await input.trigger('keydown', { key: 'End' })
    expect(input.attributes('aria-activedescendant')).toMatch(/-opt-2$/)
    await input.trigger('keydown', { key: 'Home' })
    expect(input.attributes('aria-activedescendant')).toMatch(/-opt-0$/)
    // Enter picks: the component EMITS (it never routes); picking the
    // current run stays quiet
    await input.trigger('keydown', { key: 'ArrowDown' })
    await input.trigger('keydown', { key: 'Enter' })
    expect(w.emitted('select')![0]![0]).toMatchObject({ id: 'r-prev' })
    expect(bodyHas('[data-testid="run-switcher-pop"]')).toBe(false)
    w.unmount()
    // Escape path: a FRESH closed switcher — focus the trigger, open,
    // Escape closes and focus returns to the trigger (through the
    // layer stack's Esc + the exit fade's focus return)
    const w2 = mount(RunSwitcher, {
      props: { project: PROJECT, current: TESTRUN, refScope: REF, currentDetail: run },
      attachTo: document.body,
    })
    await flushPromises()
    const t2 = w2.find('[data-testid="run-switcher"]')
    ;(t2.element as HTMLElement).focus()
    await t2.trigger('click')
    await flushPromises()
    const i2 = bodyFind('[data-testid="run-switcher-filter"]')!
    expect(document.activeElement).toBe(i2.element)
    await i2.trigger('keydown', { key: 'Escape' })
    await fadeSettled()
    expect(bodyHas('[data-testid="run-switcher-pop"]')).toBe(false)
    expect(document.activeElement).toBe(t2.element)
    w2.unmount()
  })

  it('the trigger opens on ↓ too (menu posture)', async () => {
    const w = mount(RunSwitcher, {
      props: { project: PROJECT, current: TESTRUN, refScope: REF, currentDetail: run },
      attachTo: document.body,
    })
    await w.find('[data-testid="run-switcher"]').trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    expect(bodyHas('[data-testid="run-switcher-pop"]')).toBe(true)
    w.unmount()
  })

  it('paging: Load older runs follows the keyset cursor and appends', async () => {
    mockBehavior.page2 = true
    const w = await mountSwitcher()
    // the pager is TorLoadMore (S6) — the shared component's own
    // `tor-more` testid, scoped to THIS panel
    const more = bodyFind('[data-testid="run-switcher-pop"] [data-testid="tor-more"]')
    expect(more).toBeTruthy()
    await more!.trigger('click')
    await flushPromises()
    expect(listCalls().some(([, o]) => o?.params?.after === 'CURSOR')).toBe(true)
    expect(bodyHas('[data-testid="run-switcher-opt-r-ancient"]')).toBe(true)
    w.unmount()
  })

  it('a failed list load is honest: the error + Retry recover, the current run never disappears', async () => {
    const w = await mountSwitcher()
    mockBehavior.failList = false
    // fail the NEXT load (the scope toggle's re-query)
    mockBehavior.failList = true
    await bodyFind('[data-testid="run-switcher-scope"]')!.trigger('click')
    await flushPromises()
    const state = bodyFind('[data-testid="run-switcher-pop"] p[role="alert"]')
    expect(state).toBeTruthy()
    expect(state!.text()).toContain('Could not load runs')
    // the current run never disappears (its detail merges in)
    expect(bodyHas(`[data-testid="run-switcher-opt-${TESTRUN}"]`)).toBe(true)
    mockBehavior.failList = false
    await bodyFind('[data-testid="run-switcher-retry"]')!.trigger('click')
    await flushPromises()
    expect(bodyHas('[data-testid="run-switcher-opt-r-prev"]')).toBe(true)
    w.unmount()
  })

  it('a hidden current run still lists (the detail merge) and carries the hidden mark', async () => {
    const hiddenRun: TestRunDetail = { ...run, hidden: { hidden: true, hiddenBy: 'alice' } }
    apiMock.mockReset()
    apiMock.mockImplementation(async () => ({ data: REF_RUNS.filter((r) => r.id !== TESTRUN), page: { total: 2 } }))
    const w = mount(RunSwitcher, {
      props: { project: PROJECT, current: TESTRUN, refScope: REF, currentDetail: hiddenRun },
      attachTo: document.body,
    })
    await w.find('[data-testid="run-switcher"]').trigger('click')
    await flushPromises()
    const cur = bodyFind(`[data-testid="run-switcher-opt-${TESTRUN}"]`)
    expect(cur).toBeTruthy() // merged from the detail, not the list
    expect(cur!.text()).toContain('hidden')
    expect(cur!.text()).toContain('this run')
    w.unmount()
  })
})

describe('the C4 contract — role / exclude / hint', () => {
  it('a run without a name is found by the short id its row shows', async () => {
    const id = 'run_01hzy0000000000000004abcdef'
    const w = await mountSwitcher({ current: id, refScope: '', currentDetail: { ...run, id, title: '', externalRef: '' } })
    expect(bodyFind(`[data-testid="run-switcher-opt-${id}"]`)!.text()).toContain('RUN-4ABCDEF')
    await bodyFind('[data-testid="run-switcher-filter"]')!.setValue('RUN-4ABCDEF')
    await flushPromises()
    expect(rowIds()).toEqual([`run-switcher-opt-${id}`])
    w.unmount()
  })

  // a compare with no base chosen: no run is unread here, so the trigger
  // is not dressed as one (openspec fix-loading-states R5)
  it('with no run chosen the trigger keeps its neutral dot and holds no room', async () => {
    const w = mount(RunSwitcher, {
      props: { project: PROJECT, current: '', role: 'base', currentDetail: null },
      attachTo: document.body,
    })
    await flushPromises()
    const trigger = w.find('[data-testid="run-switcher"]')
    expect(trigger.find('.rs-dot').attributes('data-status')).toBe('unknown')
    expect(trigger.classes()).not.toContain('unnamed')
    expect(trigger.attributes('title')).toBe('Choose the compare base run')
    w.unmount()
  })

  it('role=base relabels, exclude leaves the other side out, the C3 hint marks the resolved base', async () => {
    const w = await mountSwitcher({ current: 'r-prev', role: 'base', exclude: TESTRUN, hint: { id: 'r-old', resolved: 'default', policy: 'branch' } })
    const trigger = w.find('[data-testid="run-switcher"]')
    expect(trigger.attributes('aria-label')).toContain('Choose the compare base run')
    expect(trigger.text()).toContain('Nightly #141')
    const ids = rowIds()
    expect(ids).not.toContain(`run-switcher-opt-${TESTRUN}`) // the excluded side is gone
    expect(ids).toContain('run-switcher-opt-r-old')
    expect(bodyFind('[data-testid="run-switcher-opt-r-old"]')!.text()).toContain('compare base · branch')
    w.unmount()
  })

  it('the resolved-base mark is for DEFAULT resolutions only: an explicit base carries no chip (the review ruling)', async () => {
    const w = await mountSwitcher({ hint: { id: 'r-old', resolved: 'explicit' } })
    const hinted = bodyFind('[data-testid="run-switcher-opt-r-old"]')
    expect(hinted).toBeTruthy()
    expect(hinted!.text()).not.toContain('compare base')
    w.unmount()
  })
})

describe('the review round — scope ownership under change', () => {
  it('cold-open before the detail lands: a late refScope drops the unscoped cache and re-queries the lineage (BLOCKING)', async () => {
    // mount WITHOUT refScope (the run detail has not landed): the open
    // fetch is unscoped — the whole project
    const w = mount(RunSwitcher, {
      props: { project: PROJECT, current: TESTRUN, refScope: '', currentDetail: null },
      attachTo: document.body,
    })
    await w.find('[data-testid="run-switcher"]').trigger('click')
    await flushPromises()
    expect(rowIds()).toContain('run-switcher-opt-r-foreign')
    // the detail lands: refScope arrives under the OPEN popover
    await w.setProps({ refScope: REF } as never)
    await flushPromises()
    expect(listCalls().some(([, o]) => (o?.params?.filter as string)?.includes(`external_ref==${REF}`))).toBe(true)
    // the stale whole-project rows are GONE; the toggle's pressed state
    // now tells the truth over the lineage
    expect(rowIds()).not.toContain('run-switcher-opt-r-foreign')
    expect(bodyFind('[data-testid="run-switcher-scope"]')!.attributes('aria-pressed')).toBe('true')
    w.unmount()
  })

  it('a run switch landing on another ref keeps nothing of the old lineage (the cache resets)', async () => {
    const w = await mountSwitcher()
    expect(bodyHas('[data-testid="run-switcher-opt-r-prev"]')).toBe(true)
    await w.setProps({ refScope: 'feature-9' } as never)
    await flushPromises()
    // the old ref's rows dropped; the new lineage (scoped server-side)
    // is what renders
    expect(bodyHas('[data-testid="run-switcher-opt-r-prev"]')).toBe(false)
    expect(bodyHas('[data-testid="run-switcher-opt-r-foreign"]')).toBe(true)
    expect(listCalls().some(([, o]) => (o?.params?.filter as string)?.includes('external_ref==feature-9'))).toBe(true)
    w.unmount()
  })

  it('a showHidden flip drops the cached list and re-queries under the maintainer view', async () => {
    const w = mount(RunSwitcher, {
      props: { project: PROJECT, current: TESTRUN, refScope: REF, currentDetail: run, showHidden: false },
      attachTo: document.body,
    })
    await w.find('[data-testid="run-switcher"]').trigger('click')
    await flushPromises()
    expect(listCalls().every(([, o]) => o?.params?.show === undefined)).toBe(true)
    await w.setProps({ showHidden: true } as never)
    await flushPromises()
    expect(listCalls().some(([, o]) => o?.params?.show === 'hidden')).toBe(true)
    w.unmount()
  })

  it('a run switch mid-fetch: the stale response loses (seq guard) — the NEW ref owns the rows', async () => {
    mockBehavior.holdList = true
    const w = mount(RunSwitcher, {
      props: { project: PROJECT, current: TESTRUN, refScope: '' },
      attachTo: document.body,
    })
    await w.find('[data-testid="run-switcher"]').trigger('click')
    await flushPromises()
    expect(listGate).toBeTruthy() // the unscoped first fetch is in flight
    mockBehavior.holdList = false
    await w.setProps({ refScope: REF } as never)
    await flushPromises() // the scoped re-query lands (the newer seq owns the list)
    expect(rowIds()).not.toContain('run-switcher-opt-r-foreign')
    // the STALE response resolves LAST — the seq guard must drop it
    listGate!.resolve({ data: ALL_RUNS, page: { total: ALL_RUNS.length }, links: { next: '' } })
    await flushPromises()
    expect(rowIds()).not.toContain('run-switcher-opt-r-foreign')
    expect(bodyHas('[data-testid="run-switcher-opt-r-prev"]')).toBe(true)
    w.unmount()
  })

  it('the scope toggle shows the honest Loading state: rows dropped, never a stale lineage under a flipped label', async () => {
    mockBehavior.holdList = true
    const w = await mountSwitcher()
    expect(listGate).toBeTruthy()
    await bodyFind('[data-testid="run-switcher-scope"]')!.trigger('click')
    await flushPromises()
    expect(bodyText('[data-testid="run-switcher-pop"]')).toContain('Loading runs…')
    // only the merged current row survives the drop (its detail law)
    expect(rowIds()).toEqual([`run-switcher-opt-${TESTRUN}`])
    listGate!.resolve({ data: ALL_RUNS, page: { total: ALL_RUNS.length }, links: { next: '' } })
    await flushPromises()
    expect(rowIds().length).toBe(4)
    w.unmount()
  })

  it('Escape closes from the FOOTER too (scope/Load-older focus), and focus leaving the popover closes it', async () => {
    const w = await mountSwitcher()
    // the footer's Escape goes through the LAYER STACK's one Esc
    // owner — the panel rides its 120ms exit fade before leaving
    await bodyFind('[data-testid="run-switcher-scope"]')!.trigger('keydown', { key: 'Escape' })
    await fadeSettled()
    expect(bodyHas('[data-testid="run-switcher-pop"]')).toBe(false)
    w.unmount()

    // focusout: focus moves from the filter input to an element OUTSIDE
    // (the ENGINE owns it since fix-a11y-floors-and-popovers — TorPopover's
    // K6 on the panel element, never a document listener; the component's
    // own relay is retired). The close rides the engine's 120ms exit fade
    // before the content unmounts, like every stack close
    const outside = document.createElement('button')
    document.body.appendChild(outside)
    const w2 = await mountSwitcher()
    const input = bodyFind('[data-testid="run-switcher-filter"]')!
    await input.trigger('focusout', { relatedTarget: outside })
    await fadeSettled()
    expect(bodyHas('[data-testid="run-switcher-pop"]')).toBe(false)
    // focus landing on the TRIGGER does not double-close (its click owns the toggle)
    const w3 = await mountSwitcher()
    const t3 = w3.find('[data-testid="run-switcher"]')
    await bodyFind('[data-testid="run-switcher-filter"]')!.trigger('focusout', { relatedTarget: t3.element })
    expect(bodyHas('[data-testid="run-switcher-pop"]')).toBe(true)
    w3.unmount()
    w2.unmount()
    outside.remove()
  })
})

// ── fix-run-switcher-popover-390 (F1): the host passes the engine's
// shiftIntoView, so a panel the follower flipped past the LEFT edge at
// 390 is lifted into the 8px gutter. The REAL engine runs under
// mountSwitcher; the card's rect is stubbed to follow the wrapper's
// translate (the engine spec's stubBox) and clientWidth reads 390.
describe('fix-run-switcher-popover-390 — the switcher’s panel is shifted into the viewport', () => {
  const rafTick = () => new Promise((r) => requestAnimationFrame(() => r(null)))
  const wrapperOf = (card: HTMLElement): HTMLElement => card.closest<HTMLElement>('.v-binder-follower-content')!
  function stubBox(card: HTMLElement, left: number, right: number): void {
    vi.spyOn(card, 'getBoundingClientRect').mockImplementation(() => {
      const t = parseFloat(wrapperOf(card).style.translate) || 0
      return { left: left + t, right: right + t, top: 0, bottom: 40, width: right - left, height: 40, x: left + t, y: 0 } as DOMRect
    })
  }

  // THE GUARD (the eighth law of a test, L8: a cell restores what it stubs). The
  // viewport getter is each cell's alone; this hook reads it after every cell of
  // the describe, so a leaked stub reds AT its own cell, in every cell order (a
  // cell's finally waits for a timed-out body to settle; the hook does not).
  afterEach(() => {
    expect(document.documentElement.clientWidth, 'the viewport stub dies with its cell: the getter reads 0 after it').toBe(0)
  })

  it.each([
    ['the finding’s box [-92, 282] (the follower flipped to bottom-end)', -92, 282, '100px 0'],
    ['the engine’s standing box [100, 474]', 100, 474, '-92px 0'],
  ])('%s → the wrapper’s translate %s', async (_name, left, right, want) => {
    // The viewport getter is this cell's alone: a stub that outlives it reaches
    // every later cell's tabbable walk, so the finally releases it on a green
    // or on a red (the describe's afterEach above reads 0 once this cell ends).
    const clientWidth = vi.spyOn(document.documentElement, 'clientWidth', 'get').mockReturnValue(390)
    try {
      const w = await mountSwitcher()
      expect(w.findComponent({ name: 'TorPopover' }).props('shiftIntoView'), 'the host passes the prop').toBe(true)
      const card = document.querySelector<HTMLElement>('.tor-pop')!
      stubBox(card, left, right)
      await rafTick()
      await rafTick()
      expect(wrapperOf(card).style.translate).toBe(want)
      expect(card.style.translate, 'the card carries none of its own').toBe('')
      w.unmount()
    } finally {
      clientWidth.mockRestore()
    }
  })
})

// ── fix-run-switcher-row-semantics (U2, U3): the panel is a dialog
// holding ONE listbox; the options are named by their rows.
describe('fix-run-switcher-row-semantics — the panel is a dialog, the list the one listbox', () => {
  it('U2: the panel reads role=dialog with its name, the trigger aria-haspopup=dialog, ONE listbox under the panel (named, the filter\'s aria-controls)', async () => {
    const w = await mountSwitcher()
    const panel = document.querySelector<HTMLElement>('.tor-pop')!
    expect(panel.getAttribute('role')).toBe('dialog')
    expect(panel.getAttribute('aria-label')).toBe('Test runs of this project')
    expect(w.find('[data-testid="run-switcher"]').attributes('aria-haspopup')).toBe('dialog')
    const lists = panel.querySelectorAll('[role="listbox"]')
    expect(lists).toHaveLength(1)
    expect(lists[0]!.getAttribute('aria-label')).toBe('Test runs of this project')
    expect(lists[0]!.id).toBe(bodyFind('[data-testid="run-switcher-filter"]')!.attributes('aria-controls'))
    w.unmount()
  })

  it('U2 (K5): a Tab on the focused trigger is intercepted and lands on the quick filter', async () => {
    const w = await mountSwitcher()
    const trigger = w.find('[data-testid="run-switcher"]').element as HTMLElement
    trigger.focus()
    const ev = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })
    trigger.dispatchEvent(ev)
    await flushPromises()
    expect(ev.defaultPrevented, 'the engine intercepts the Tab').toBe(true)
    expect(document.activeElement).toBe(bodyFind('[data-testid="run-switcher-filter"]')!.element)
    w.unmount()
  })

  // U3 (design 4, pin 5): the row's PARTS, the picker's `parts` law one
  // flex level deeper. The option's two row spans hold the words as flex
  // items, and a flex item is the unit Chromium's name space-joins (the
  // adjacent inline spans it would glue never share one). jsdom computes
  // no accessible name (design 4's hazard 4): the unit reads the parts'
  // order and the naming attributes; Chromium's join is the journey's.
  /** every element child of each row (the row's flex items), in DOM order */
  const rowItems = (o: HTMLElement): HTMLElement[] => [...o.children].flatMap((row) => [...row.children] as HTMLElement[])
  /** their texts, trimmed; the counters stand as ONE part (an img named by
   *  its own summary, read as that element at `countersAt`: never its figures) */
  const COUNTERS = '<the counters img>'
  const rowParts = (o: HTMLElement): string[] => rowItems(o).map((el) => (el.getAttribute('role') === 'img' ? COUNTERS : (el.textContent ?? '').trim()))
  /** the counters at `at`: an img named by its own summary (the whole
   *  counts sentence, never its figures) */
  const countersAt = (o: HTMLElement, at: number) => {
    const el = rowItems(o)[at]
    expect(el?.getAttribute('role'), `${o.dataset.testid}: part ${at} is the counters img`).toBe('img')
    expect(el?.getAttribute('aria-label') ?? '', `${o.dataset.testid}: the counters carry their summary`).toMatch(/^Run totals: \d+ total(, \d+ \w+)*$/)
  }
  /** the label chips as the row prints them; for these fixtures the
   *  component's rank order (branch, then env.*) is the alphabetical one */
  const chipsOf = (properties: Record<string, string> | undefined): string[] =>
    Object.entries(properties ?? {})
      .filter(([, v]) => v !== '')
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([k, v]) => `${k}:${v}`)
  const options = () => [...document.querySelectorAll<HTMLElement>('[role="option"]')]
  const expectNoNamingAttribute = (opts: HTMLElement[]) => {
    expect(opts.length, 'the options render').toBeGreaterThan(0)
    for (const o of opts) {
      expect(o.hasAttribute('aria-label'), `${o.dataset.testid}: an option is named by its content alone (no aria-label)`).toBe(false)
      expect(o.hasAttribute('aria-labelledby'), `${o.dataset.testid}: no aria-labelledby`).toBe(false)
    }
  }

  it('U3: no option carries aria-label or aria-labelledby; every row\'s parts read in the row\'s order (the status, the title, the time, the counters, the chips, the this-run mark)', async () => {
    const w = await mountSwitcher()
    const opts = options()
    expect(opts.map((o) => o.dataset.testid)).toEqual([`run-switcher-opt-${TESTRUN}`, 'run-switcher-opt-r-prev', 'run-switcher-opt-r-old'])
    expectNoNamingAttribute(opts)
    // the expectation from the rows the mock served (the current row
    // merges its detail's properties: the component's own law)
    const expected = (r: (typeof REF_RUNS)[number], properties: Record<string, string> | undefined): string[] => [
      r.verdict!,
      r.title!,
      relTime(r.startedAt || r.createdAt),
      COUNTERS,
      ...chipsOf(properties),
      ...(r.id === TESTRUN ? ['this run'] : []),
    ]
    // R_OLD's wire properties (the fixture builder's own optional map)
    const rOldProperties = (R_OLD as TestRunItem & { properties?: Record<string, string> }).properties
    const served = [
      [REF_RUNS[0]!, run.properties],
      [REF_RUNS[1]!, undefined],
      [REF_RUNS[2]!, rOldProperties],
    ] as const
    for (const [i, o] of opts.entries()) {
      const [r, properties] = served[i]!
      expect(rowParts(o), `${o.dataset.testid}: the row's parts in the row's order`).toEqual(expected(r, properties))
      countersAt(o, 3)
    }
    w.unmount()
  })

  it('U3: a live row (the active one), a hidden row and the compare base mark: no naming attribute, every part in the row\'s order', async () => {
    const started = Date.now() - 5_000
    const live = listRun({ id: TESTRUN, title: 'L4 suite', externalRef: REF, verdict: 'failed', lifecycle: 'live', createdAt: started, startedAt: started, counters: run.counters })
    const hidden = listRun({ id: 'r-hid', title: 'Hidden CI #7', externalRef: REF, verdict: 'passed', createdAt: now - 7_200_000, startedAt: now - 7_200_000, hidden: { hidden: true, hiddenBy: 'alice' } })
    const base = listRun({ id: 'r-base', title: 'Nightly #140', externalRef: REF, verdict: 'failed', createdAt: now - 86_400_000, startedAt: now - 86_400_000, properties: { branch: 'main' } })
    apiMock.mockReset()
    apiMock.mockResolvedValue({ data: [live, hidden, base], page: { total: 3 }, links: { next: '' } })
    const w = await mountSwitcher({ hint: { id: 'r-base', resolved: 'default', policy: 'branch' } })
    const opts = options()
    expect(opts.map((o) => o.dataset.testid)).toEqual([`run-switcher-opt-${TESTRUN}`, 'run-switcher-opt-r-hid', 'run-switcher-opt-r-base'])
    expectNoNamingAttribute(opts)
    expect(opts[0]!.getAttribute('aria-selected'), 'the live current row is the active option').toBe('true')
    // the current row merges its detail's properties (mountSwitcher passes
    // the finished detail; the list row's lifecycle wins: the live word)
    expect(rowParts(opts[0]!), 'the live active row').toEqual(['failed', 'live', 'L4 suite', relTime(started), COUNTERS, ...chipsOf(run.properties), 'this run'])
    expect(rowParts(opts[1]!), 'the hidden row').toEqual(['passed', 'Hidden CI #7', relTime(now - 7_200_000), COUNTERS, 'hidden'])
    expect(rowParts(opts[2]!), 'the hinted base row').toEqual(['failed', 'Nightly #140', relTime(now - 86_400_000), COUNTERS, 'branch:main', 'compare base · branch'])
    for (const o of opts) countersAt(o, o === opts[0] ? 4 : 3)
    w.unmount()
  })
})

// ── fix-switcher-cursor-after-filter (design 3, pins 6 to 8): THE CURSOR
// BELONGS TO A TESTRUN, NEVER TO A POSITION. The state is the testrun
// under the cursor (`activeRunId`); the open hands it the current testrun
// and every change of the listed rows rests it on that testrun wherever it
// is still listed, else on the first match. THE WORLD: five testruns, EVERY
// ROW ITS OWN REF (one testrun per project and external ref is the
// product's law: the scoped list is the current testrun alone), newest
// first as the list serves them; the current testrun third and failed.
// "kept" keeps four testruns and removes the newest; "passed" removes the
// current testrun and keeps four. No ref or id carries a filter's text as a
// substring, nor the one letter the typed roads type alone ("k"): the quick
// filter matches the id and the ref too. THE
// ROAD to every testrun is the journey's own: the scope toggle, a close
// through the engine's exit fade, a reopen (a filter typed right after the
// toggle would read the toggle's defect, not the filter's).
describe('fix-switcher-cursor-after-filter — the cursor belongs to a testrun, never to a position', () => {
  type Row = TestRunItem & { properties?: Record<string, string> }
  const W = (over: Partial<Row>): Row => listRun({ projectId: PROJECT, ...over })
  // newest first, the order the list serves (created:desc)
  const SEVEN = W({ id: 'row-7', title: 'Dropped seven', externalRef: 'cr-7', verdict: 'passed', createdAt: now - 5_000, startedAt: now - 5_000 })
  const SIX = W({ id: 'row-6', title: 'Kept six', externalRef: 'cr-6', verdict: 'passed', createdAt: now - 10_000, startedAt: now - 10_000 })
  const THREE = W({ id: TESTRUN, title: 'Kept three', externalRef: REF, verdict: 'failed', createdAt: now - 60_000, startedAt: now - 60_000, counters: run.counters })
  const TWO = W({ id: 'row-2', title: 'Kept two', externalRef: 'cr-2', verdict: 'passed', createdAt: now - 120_000, startedAt: now - 120_000 })
  const ONE = W({ id: 'row-1', title: 'Kept one', externalRef: 'cr-1', verdict: 'passed', createdAt: now - 180_000, startedAt: now - 180_000 })
  const EVERY_RUN = [SEVEN, SIX, THREE, TWO, ONE]
  const opt = (id: string) => `run-switcher-opt-${id}`
  const EVERY_IDS = EVERY_RUN.map((r) => opt(r.id))
  const KEPT_IDS = [SIX, THREE, TWO, ONE].map((r) => opt(r.id))
  const PASSED_IDS = [SEVEN, SIX, TWO, ONE].map((r) => opt(r.id))
  /** the current testrun's loaded detail (the title its list row carries) */
  const detail: TestRunDetail = { ...run, title: 'Kept three' }
  /** the list wire over this world: the scoped query (the RSQL ref filter)
   *  answers that ref's testrun alone, the unscoped one every testrun */
  const serve = () => {
    apiMock.mockReset()
    apiMock.mockImplementation(async (_url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
      const wantRef = ((opts?.params?.filter as string | undefined) ?? '').match(/external_ref==(.+)$/)?.[1]?.replace(/^'|'$/g, '')
      const data = wantRef ? EVERY_RUN.filter((r) => r.externalRef === wantRef) : EVERY_RUN
      return { data, page: { total: data.length }, links: { next: '' } }
    })
  }

  type Switcher = Awaited<ReturnType<typeof mountSwitcher>>

  // ── the reader: the cursor's testrun by the three faces its row shows ──
  const filter = () => bodyFind('[data-testid="run-switcher-filter"]')!
  const descendant = () => filter().attributes('aria-activedescendant') ?? ''
  const idOf = (el: Element | null) => (el?.getAttribute('data-testid') ?? '').replace('run-switcher-opt-', '')
  const descendantRow = () => idOf(document.getElementById(descendant()))
  const selectedRows = () => [...document.querySelectorAll('[role="option"][aria-selected="true"]')].map(idOf)
  const activeRows = () => [...document.querySelectorAll('.rs-opt.active')].map(idOf)
  /** the cursor rests on `id`, alone, at index `at` where one is named: the
   *  descendant names its option, ONE option is selected and ONE row wears
   *  the active class, and the testrun is listed */
  const expectCursorOn = (id: string, note: string, at?: number) => {
    expect(rowIds(), `${note}: the testrun is listed`).toContain(opt(id))
    expect(selectedRows(), `${note}: exactly one option is selected`).toEqual([id])
    expect(activeRows(), `${note}: exactly one row wears the active class`).toEqual([id])
    expect(descendantRow(), `${note}: the descendant names the cursor's testrun`).toBe(id)
    if (at !== undefined) expect(descendant(), `${note}: at index ${at}`).toMatch(new RegExp(`-opt-${at}$`))
  }
  /** THE INVARIANT (the guard the tip already kept): with rows exactly one
   *  selected option and the descendant naming it, a listed one; none with
   *  no rows. It says WHICH row is consistent, never which testrun */
  const expectCursorHolds = (note: string) => {
    const selected = selectedRows()
    const active = activeRows()
    const named = descendantRow()
    expect(selected.length, `${note}: at most one option is selected`).toBeLessThanOrEqual(1)
    expect(active, `${note}: the selected row is the active row`).toEqual(selected)
    if (selected.length) {
      expect(named, `${note}: the descendant names the selected option`).toBe(selected[0])
      expect(rowIds(), `${note}: the descendant names a LISTED option`).toContain(opt(named!))
    } else {
      expect(descendant(), `${note}: no descendant`).toBe('')
    }
  }
  const expectNoCursor = (note: string) => {
    expect(rowIds(), `${note}: no row is listed`).toEqual([])
    expect(descendant(), `${note}: no descendant`).toBe('')
    expect(selectedRows(), `${note}: no selected option`).toEqual([])
    expect(activeRows(), `${note}: no active row`).toEqual([])
  }

  // ── the hands ──
  /** Enter on the filter: the testruns the component emitted (`select`);
   *  nothing on the current testrun */
  const enter = async (w: Switcher): Promise<string[]> => {
    await filter().trigger('keydown', { key: 'Enter' })
    await flushPromises()
    return (w.emitted('select') ?? []).map((args) => (args[0] as { id: string }).id)
  }
  const key = async (k: string) => {
    await filter().trigger('keydown', { key: k })
    await flushPromises()
  }
  /** jsdom fires ONE input event per setValue: a typed road is a sequence */
  const type = async (q: string) => {
    await filter().setValue(q)
    await flushPromises()
  }
  const toggle = async () => {
    await bodyFind('[data-testid="run-switcher-scope"]')!.trigger('click')
    await flushPromises()
  }
  /** the scope toggle to every testrun, then a close through the engine's
   *  exit fade */
  const toggleEveryRun = async () => {
    await toggle()
    await key('Escape')
    await fadeSettled()
    expect(bodyHas('[data-testid="run-switcher-pop"]'), 'the panel closed through the engine').toBe(false)
  }
  /** THE ROAD to every testrun of the project (the journey's own): the
   *  toggle, a close, a reopen (the scope sticks; the open finds the current
   *  testrun in the cached rows). It states the rows; the cursor at the
   *  reopen is the first cell's own to read */
  const openEveryRun = async (): Promise<Switcher> => {
    serve()
    const w = await mountSwitcher({ currentDetail: detail })
    expect(rowIds(), 'scoped at the open: the current testrun alone').toEqual([opt(TESTRUN)])
    expectCursorOn(TESTRUN, 'scoped, at the open', 0)
    await toggleEveryRun()
    await w.find('[data-testid="run-switcher"]').trigger('click')
    await flushPromises()
    expect(rowIds(), 'reopened over every testrun, newest first').toEqual(EVERY_IDS)
    return w
  }

  // ── pin 6: the law on a quick filter ──

  it('a filter that keeps the current testrun and removes a row above it rests the cursor on the current testrun at its new place; Enter stays quiet', async () => {
    const w = await openEveryRun()
    expectCursorOn(TESTRUN, 'reopened over every testrun: the open parks the cursor on the current testrun', 2)
    await type('kept')
    expect(rowIds(), '"kept" keeps four testruns and removes the newest').toEqual(KEPT_IDS)
    expectCursorOn(TESTRUN, 'after "kept": the current testrun at its place in the narrowed list', 1)
    expect(await enter(w), 'Enter on the current testrun emits nothing').toEqual([])
    w.unmount()
  })

  it('typed a letter at a time the cursor never leaves the current testrun; the typo\'s road (through a state that matched nothing) rests it on the same testrun', async () => {
    const w = await openEveryRun()
    for (const q of ['k', 'ke', 'kep', 'kept']) {
      await type(q)
      expectCursorOn(TESTRUN, `typed to "${q}"`)
    }
    // the typo: "kee" matches nothing (the cursor rests nowhere and its
    // testrun is remembered), corrected a letter at a time back to "kept"
    for (const q of ['kee', 'ke', 'k', '', 'k', 'ke', 'kep', 'kept']) {
      await type(q)
      if (q === 'kee') expectNoCursor('typed to "kee"')
      else expectCursorOn(TESTRUN, `the typo corrected to "${q}"`)
    }
    expect(await enter(w), 'Enter on the current testrun emits nothing').toEqual([])
    w.unmount()
  })

  it('a filter that leaves the cursor\'s testrun out rests the cursor on the FIRST match, never the one at the old index; Enter opens the first match', async () => {
    const w = await openEveryRun()
    await type('passed')
    expect(rowIds(), '"passed" removes the current testrun and keeps four').toEqual(PASSED_IDS)
    expectCursorOn('row-7', 'after "passed": the first listed testrun', 0)
    expect(await enter(w), 'Enter opens the first match').toEqual(['row-7'])
    w.unmount()
  })

  it('the cursor\'s testrun, not the page\'s: a walk off the current testrun, then a filter that keeps the walked testrun, rests the cursor on it; Enter opens it', async () => {
    const w = await openEveryRun()
    await key('ArrowDown')
    expectCursorOn('row-2', 'ArrowDown onto Kept two', 3)
    await type('kept')
    expect(rowIds()).toEqual(KEPT_IDS)
    expectCursorOn('row-2', 'after "kept": the walked testrun at its new place', 2)
    expect(await enter(w), 'Enter opens the walked testrun').toEqual(['row-2'])
    w.unmount()
  })

  it('a walk to the FIRST row, then a filter that drops it: the cursor rests on the first match, never back on the page\'s testrun; Enter opens it', async () => {
    const w = await openEveryRun()
    await key('Home')
    expectCursorOn('row-7', 'Home: the FIRST option', 0)
    await type('kept')
    expect(rowIds()).toEqual(KEPT_IDS)
    // the page's testrun sits at index 1: a fallback that re-finds it first rests there
    expectCursorOn('row-6', 'after "kept": the first match', 0)
    expect(await enter(w), 'Enter opens the first match').toEqual(['row-6'])
    w.unmount()
  })

  it('the empty road: through a filter that matches nothing (the cursor rests nowhere) the cursor finds its testrun again; Enter stays quiet', async () => {
    const w = await openEveryRun()
    await type('zzz-nothing')
    expectNoCursor('with no rows')
    expect(bodyText('[data-testid="run-switcher-pop"]')).toContain('No runs match')
    await type('kept')
    expectCursorOn(TESTRUN, 'after the empty state: the testrun the cursor rested on', 1)
    expect(await enter(w)).toEqual([])
    w.unmount()
  })

  it('the filter cleared rests the cursor where it rested before the filter: the walked testrun, back at its old index; Enter opens it', async () => {
    const w = await openEveryRun()
    await key('ArrowDown')
    await type('kept')
    expectCursorOn('row-2', 'narrowed: the walked testrun', 2)
    await type('')
    expect(rowIds(), 'cleared: the whole list').toEqual(EVERY_IDS)
    expectCursorOn('row-2', 'cleared: the walked testrun back at its old index', 3)
    expect(await enter(w)).toEqual(['row-2'])
    w.unmount()
  })

  // ── pin 7: the toggle and the cold open ──

  it('the scope toggle parks the cursor on the current testrun at its place (the detail known); Enter stays quiet', async () => {
    serve()
    const w = await mountSwitcher({ currentDetail: detail })
    expectCursorOn(TESTRUN, 'scoped, at the open', 0)
    await toggle()
    expect(rowIds(), 'the toggle lists every testrun').toEqual(EVERY_IDS)
    expectCursorOn(TESTRUN, 'after the toggle: the current testrun at its place', 2)
    expect(await enter(w), 'Enter after the toggle stays quiet').toEqual([])
    w.unmount()
  })

  it('the same with the detail unknown (the list empties under the reload)', async () => {
    serve()
    const w = await mountSwitcher({ currentDetail: null })
    expectCursorOn(TESTRUN, 'scoped, at the open', 0)
    await toggle()
    expect(rowIds(), 'the toggle lists every testrun').toEqual(EVERY_IDS)
    expectCursorOn(TESTRUN, 'after the toggle: the current testrun at its place', 2)
    expect(await enter(w), 'Enter after the toggle stays quiet').toEqual([])
    w.unmount()
  })

  it('a cold open onto every testrun of the project (no ref scope, the detail known) parks the cursor on the current testrun, wherever it sits', async () => {
    serve()
    const w = await mountSwitcher({ refScope: '', currentDetail: detail })
    expect(rowIds()).toEqual(EVERY_IDS)
    expectCursorOn(TESTRUN, 'the cold open', 2)
    w.unmount()
  })

  it('a cold open with no ref scope, no detail and a current testrun named (the compare page\'s guidance-row Base selector) parks the cursor on that testrun', async () => {
    serve()
    const w = await mountSwitcher({ refScope: '', currentDetail: null })
    expect(rowIds()).toEqual(EVERY_IDS)
    expectCursorOn(TESTRUN, 'the cold open: the named current testrun', 2)
    w.unmount()
  })

  // ── pin 8: the pointer and the invariant ──

  it('the pointer hands a row the cursor (a mousemove on it) and the keys read from there: ArrowDown, End, Home on the FIRST option, Enter', async () => {
    const w = await openEveryRun()
    await bodyFind('[data-testid="run-switcher-opt-row-6"]')!.trigger('mousemove')
    await flushPromises()
    expectCursorOn('row-6', 'after the mousemove on Kept six', 1)
    await key('ArrowDown')
    expectCursorOn(TESTRUN, 'ArrowDown reads from the pointer\'s row', 2)
    await key('End')
    expectCursorOn('row-1', 'End: the last option', 4)
    await key('Home')
    expectCursorOn('row-7', 'Home: the FIRST option, never the current testrun', 0)
    expect(await enter(w), 'Enter opens the first option').toEqual(['row-7'])
    w.unmount()
  })

  it('the invariant over a road of filters, clears, empty states and toggles: one selected option and the descendant naming it, or none with no rows', async () => {
    const w = await openEveryRun()
    for (const q of ['kept', 'passed', 'zzz', 'six', '', 'three', 'k', '']) {
      await type(q)
      if (q === 'zzz') expectNoCursor('after "zzz"')
      else expectCursorHolds(`after "${q}"`)
    }
    await toggle()
    expectCursorHolds('after the toggle to the scoped list')
    await toggle()
    expect(rowIds()).toEqual(EVERY_IDS)
    expectCursorHolds('after the toggle back to every testrun')
    // where the road ends the law's testrun: "three" keeps the current one
    // alone, and a cursor with rows always rests on a listed testrun
    await type('three')
    expectCursorOn(TESTRUN, 'the road\'s end', 0)
    w.unmount()
  })
})

// ── fix-house-picker-models-2 in the run switcher (design 3 and 4; pins 6, 9, 15): ESCAPE IS THE ENGINE's ALONE
// (the two local branches that stood in `onFilterKey` closed the switcher under an IME's key: the stack's own guard
// leaves `isComposing` to the IME; RED on the tip) and THE SETTLE's SCROLL (the cursor's row is scrolled into view
// wherever the cursor comes to rest by the switcher's own hand: the scope toggle and a cleared search; the scroll
// runs in the `visible` watcher AFTER `settleCursor`, whatever it returned, since the toggle keeps the cursor's
// testrun listed and `settleCursor` returns early there: a scroll inside its late branch alone never fires on the
// toggle; RED on the tip, which scrolled under the arrows alone). jsdom lays nothing out: the scroll is read as the
// stubbed `scrollIntoView`'s call on the cursor's row.
describe('fix-house-picker-models-2: Escape is the engine\'s alone; the settle scrolls (pins 6, 9, 15)', () => {
  const filterEl = () => bodyFind('[data-testid="run-switcher-filter"]')!
  /** the cursor's testrun, read off the selected option's testid */
  const cursorId = () => document.querySelector<HTMLElement>('[role="option"][aria-selected="true"]')?.dataset.testid ?? ''
  const scrollIntoView0 = Element.prototype.scrollIntoView
  let scrolled: Element[]
  beforeEach(() => {
    scrolled = []
    Element.prototype.scrollIntoView = function (this: Element) {
      scrolled.push(this)
    }
  })
  afterEach(() => {
    Element.prototype.scrollIntoView = scrollIntoView0
  })
  const settle = async (ms = 320) => {
    await flushPromises()
    await new Promise<void>((r) => setTimeout(r, ms))
    await flushPromises()
  }

  it('PIN 6 (unit): an isComposing Escape dispatched on the quick filter leaves the switcher OPEN, its typed text kept and its cursor unmoved, with rows listed and with none (the empty-list arm struck too); a REAL Escape still closes it (RED on the tip: both branches closed it under the IME\'s key)', async () => {
    const w = await mountSwitcher()
    await filterEl().setValue('night')
    await flushPromises()
    expect(rowIds().length, 'the quick filter lists rows (a fact)').toBeGreaterThan(0)
    const before = { value: (filterEl().element as HTMLInputElement).value, cursor: cursorId() }
    filterEl().element.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true }))
    await settle()
    expect(bodyHas('[data-testid="run-switcher-pop"]'), 'the switcher stands under the IME\'s Escape, past the fade (a local Escape handler restored in the main arm reds here)').toBe(true)
    expect((filterEl().element as HTMLInputElement).value, 'its typed text kept').toBe('night')
    expect(cursorId(), 'its cursor unmoved').toBe(before.cursor)
    // the empty-list arm: a search matching nothing
    await filterEl().setValue('zzzzqq')
    await flushPromises()
    expect(rowIds(), 'no row is listed (a fact)').toEqual([])
    filterEl().element.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true }))
    await settle()
    expect(bodyHas('[data-testid="run-switcher-pop"]'), 'the switcher stands with no row listed under the IME\'s key (the empty-list arm restored reds here)').toBe(true)
    // the guard (tip-green): a REAL Escape closes through the stack and returns focus to the trigger
    filterEl().element.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await settle()
    expect(bodyHas('[data-testid="run-switcher-pop"]'), 'a REAL Escape closes the switcher').toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="run-switcher"]').element)
    w.unmount()
  })

  it('PIN 15 (unit): the settle\'s scroll on the scope toggle: scrollIntoView is called on the CURSOR\'s row (the current testrun, kept listed) once the widened page lands (RED on the tip: the scroll under the arrows alone; RED with the scroll inside settleCursor\'s late branch alone: the toggle returns early there)', async () => {
    const w = await mountSwitcher()
    expect(rowIds(), 'scoped at the open: the lineage of the ref (a fact)').toEqual(['run-switcher-opt-l4', 'run-switcher-opt-r-prev', 'run-switcher-opt-r-old'])
    await settle()
    scrolled.length = 0
    await bodyFind('[data-testid="run-switcher-scope"]')!.trigger('click')
    await flushPromises()
    expect(rowIds(), 'the scope widened: every testrun of the project listed, the current at the third row (a fact)').toEqual(['run-switcher-opt-l4', 'run-switcher-opt-r-prev', 'run-switcher-opt-r-foreign', 'run-switcher-opt-r-old'])
    await settle()
    expect(cursorId(), 'the cursor rests on the current testrun after the toggle').toBe('run-switcher-opt-l4')
    expect(scrolled.length, 'the toggle settled the list: the cursor\'s row was scrolled into view').toBeGreaterThan(0)
    for (const el of scrolled) expect((el as HTMLElement).dataset.testid, 'every call on the cursor\'s row (the current testrun\'s option)').toBe('run-switcher-opt-l4')
    expect(scrolled.at(-1), 'the last call, after the page landed, on the rendered row').toBe(document.querySelector('[data-testid="run-switcher-opt-l4"]'))
    // the arrows keep their scroll
    scrolled.length = 0
    await filterEl().trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    expect(scrolled.length, 'an arrow scrolls the row it reaches').toBe(1)
    expect((scrolled[0] as HTMLElement | undefined)?.dataset.testid).toBe(cursorId())
    w.unmount()
  })

  it('PIN 15 (unit): the settle\'s scroll on a cleared search: the cursor rests on the testrun it walked onto and its row is scrolled into view once (RED on the tip: the settle never scrolled)', async () => {
    const w = await mountSwitcher()
    await settle()
    expect(rowIds(), 'scoped at the open: the lineage (a fact)').toEqual(['run-switcher-opt-l4', 'run-switcher-opt-r-prev', 'run-switcher-opt-r-old'])
    scrolled.length = 0
    await filterEl().setValue('night')
    await flushPromises()
    expect(rowIds(), '"night" lists the two Nightly rows (a fact)').toEqual(['run-switcher-opt-r-prev', 'run-switcher-opt-r-old'])
    await filterEl().trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    expect(cursorId(), 'the walk reached Nightly #140').toBe('run-switcher-opt-r-old')
    scrolled.length = 0
    await filterEl().setValue('')
    await flushPromises()
    await settle()
    expect(rowIds(), 'the cleared search lists the lineage again').toContain('run-switcher-opt-r-old')
    expect(cursorId(), 'the cursor rests on the testrun it walked onto').toBe('run-switcher-opt-r-old')
    expect(scrolled.length, 'the cleared search settled the list: one call (the settle\'s scroll dropped reds here)').toBe(1)
    expect(scrolled[0], 'on the cursor\'s row, rendered').toBe(document.querySelector('[data-testid="run-switcher-opt-r-old"]'))
    w.unmount()
  })
})

// ── THE FIX ROUND (the code review's F2, measured on the landing): THE OPEN ON CACHED ROWS DID NOT SCROLL. The scroll's
// only settle was `watch(visible)`, and `visible` reads the rows and the quick filter, never `open`: the open's watcher
// handed the cursor its home and settled, and nothing scrolled, though the panel's DOM is re-created at each open (the
// list at scroll top 0). REACHABLE: the scope widened in an earlier open (never reset at the open), the current testrun
// deep in the full list (measured in Chromium: 607 px under the fold at the reopen). THE FIX: the open's watcher scrolls
// too, a tick after the flush; a no-op on the lazy first open (no element until the rows land, whose landing scrolls
// through `watch(visible)`: still ONE call in all).
describe('the fix round: the run switcher\'s open on cached rows scrolls the cursor\'s row (the code review\'s F2)', () => {
  const scrollIntoView0 = Element.prototype.scrollIntoView
  let scrolled: Element[]
  beforeEach(() => {
    scrolled = []
    Element.prototype.scrollIntoView = function (this: Element) {
      scrolled.push(this)
    }
  })
  afterEach(() => {
    Element.prototype.scrollIntoView = scrollIntoView0
  })
  const settle = async (ms = 320) => {
    await flushPromises()
    await new Promise<void>((r) => setTimeout(r, ms))
    await flushPromises()
  }

  it('F2: the scope widened in an earlier open, a close through the fade, a REOPEN: one call on the cursor\'s row at the open (the current testrun, deep in the full list); the lazy first open still one call in all (RED on the landing: no call at the reopen)', async () => {
    // the page's testrun is the OLDEST of the mock's world: the last row of the full list (created:desc), deep under the fold in a browser
    const w = await mountSwitcher({ current: 'r-old' })
    await settle()
    const firstOpen = [...scrolled]
    expect(firstOpen.length, 'the lazy first open: one call in all (the rows landing)').toBe(1)
    expect(firstOpen[0], '... on the cursor\'s row').toBe(document.querySelector('[data-testid="run-switcher-opt-r-old"]'))
    await bodyFind('[data-testid="run-switcher-scope"]')!.trigger('click')
    await flushPromises()
    await settle()
    expect(rowIds().at(-1), 'the scope widened: the current testrun is the last row of the full list (a fact)').toBe('run-switcher-opt-r-old')
    // a close through the engine's exit fade, then the reopen on the CACHED rows (no refetch)
    const callsBefore = listCalls().length
    await bodyFind('[data-testid="run-switcher-filter"]')!.trigger('keydown', { key: 'Escape' })
    await fadeSettled()
    expect(bodyHas('[data-testid="run-switcher-pop"]'), 'the panel closed').toBe(false)
    scrolled.length = 0
    await w.find('[data-testid="run-switcher"]').trigger('click')
    await flushPromises()
    await settle()
    expect(listCalls().length, 'no refetch at the reopen: the rows cached (a fact)').toBe(callsBefore)
    const sel = document.querySelector<HTMLElement>('[role="option"][aria-selected="true"]')
    console.log(`F2: the reopen: ${scrolled.length} call(s), on ${scrolled.map((el) => (el as HTMLElement).dataset.testid).join(', ')}; the cursor on ${sel?.dataset.testid}`)
    expect(scrolled.length, 'ONE call at the open').toBe(1)
    expect(scrolled[0], 'on the cursor\'s row (the current testrun, kept as the open\'s home)').toBe(document.querySelector('[data-testid="run-switcher-opt-r-old"]'))
    expect(sel?.dataset.testid, 'the cursor rests on the current testrun').toBe('run-switcher-opt-r-old')
    w.unmount()
  })
})

describe('fix-codeql-spa-sweep M4 — RunSwitcher uses deterministic Vue useId()', () => {
  it('two sibling RunSwitcher instances inside one Vue app get distinct CSS-selector-safe ids with zero Math.random calls', async () => {
    const { defineComponent, h } = await import('vue')
    const randSpy = vi.spyOn(Math, 'random')
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/testruns')) {
        return {
          data: [
            {
              id: 'r-1', projectId: PROJECT, lifecycle: 'finished', verdict: 'passed',
              externalRef: REF, title: 'Run 1', createdAt: now - 10_000, resultSeq: 1,
              counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0, newFails: 0 },
            },
          ],
          page: { total: 1 },
        }
      }
      return { data: [] }
    })

    try {
      const Pair = defineComponent({
        setup: () => () => h('div', [
          h(RunSwitcher, { project: PROJECT, current: 'r-1' }),
          h(RunSwitcher, { project: PROJECT, current: 'r-1' }),
        ]),
      })
      const w = mount(Pair, { attachTo: document.body })
      expect(randSpy).not.toHaveBeenCalled()

      const triggers = w.findAll('[data-testid="run-switcher"]')
      expect(triggers).toHaveLength(2)

      // open first sibling -> record its ARIA ids and verify active-option querySelector matches
      await triggers[0]!.trigger('click')
      await flushPromises()
      const filter1 = document.querySelector<HTMLInputElement>('[data-testid="run-switcher-filter"]')!
      const ctrl1 = filter1.getAttribute('aria-controls') ?? ''
      const list1 = document.querySelector(`#${ctrl1}`)
      const desc1 = filter1.getAttribute('aria-activedescendant') ?? ''
      expect(ctrl1).toMatch(/^rs-[a-zA-Z0-9-]+-list$/)
      expect(list1).toBeTruthy()
      expect(desc1).toMatch(/^rs-[a-zA-Z0-9-]+-opt-0$/)
      expect(document.querySelector(`#${desc1}`)).toBeTruthy()
      await triggers[0]!.trigger('click')
      await fadeSettled()

      // open second sibling -> distinct CSS-selector-safe ids in the same Vue app
      await triggers[1]!.trigger('click')
      await flushPromises()
      const filter2 = document.querySelector<HTMLInputElement>('[data-testid="run-switcher-filter"]')!
      const ctrl2 = filter2.getAttribute('aria-controls') ?? ''
      const desc2 = filter2.getAttribute('aria-activedescendant') ?? ''
      expect(ctrl2).toMatch(/^rs-[a-zA-Z0-9-]+-list$/)
      expect(ctrl2).not.toBe(ctrl1)
      expect(desc2).not.toBe(desc1)
      expect(document.querySelector(`#${ctrl2}`)).toBeTruthy()
      expect(document.querySelector(`#${desc2}`)).toBeTruthy()
      expect(randSpy).not.toHaveBeenCalled()
      w.unmount()
    } finally {
      randSpy.mockRestore()
    }
  })
})
