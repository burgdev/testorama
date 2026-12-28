/**
 * THE REPORT'S DEFECTS TAB: THE PICK IS URL STATE AND THE DETAIL IS THE
 * SHEET BELOW 1024 (openspec fix-defects-tab-390-no-detail, design 3's
 * WRITERS' TABLE and design 5's pins 5–9, plus task 3.6's ladder cell).
 *
 * THE FINDING: at 820 and 390 a pick in the tab registered (the row banded)
 * and painted NOTHING — the detail lived on the report's right plane alone,
 * wide-only. The ruling: below 1024 a picked row opens the detail SHEET (the
 * registry's own sheet shape: Back "Defects", no title, the pager cluster,
 * this run's tests above the row's defect view); the pick rides the hash
 * (`#tab=defects&pick=<id>`) at every tier.
 *
 *   pin 5  the tier branch: the pick opens the SHEET with the payload below
 *          wide; wide opens the pane and pushes; the flips
 *   pin 6  the writers' table, row by row, the history's length read at each
 *          write (push / replace / keep / drop), and the unshown pick's cells
 *   pin 7  the grammar (lib/reportHash): the segment, the canonical order,
 *          the missing tab, the undecodable value
 *   pin 8  the hand-off over BOTH feeds; the picked suggestion survives a
 *          refetch; a deep link to a suggestion survives the defect feed
 *          landing first
 *   pin 9  the auto-pick at wide only; the flips
 *
 * THE WORLD: run l1, two defects (dfc_1 the newest, its one test ra; dfc_2,
 * rc) and one pending suggestion (sug_1, rc). The unified list is
 * [dfc_1, dfc_2, sug_1] (the hand-off's and the auto-pick's "first row" is
 * dfc_1); the displayed list sorts Updated-desc: [dfc_1, sug_1, dfc_2].
 *
 * jsdom computes no media queries — the tiers are driven by stubbed
 * MediaQueryLists (reportDetailSheet.spec.ts's pattern). jsdom cannot draw
 * the drawer and does not honour `inert` for a dispatched click: the sheet's
 * geometry is the journey's, and the summary row's "never fires" cell reads
 * the sheet's OPEN and the inert attribute, never a click's refusal.
 */
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// the report's tree and detail reads go through swrApi (lib/reportCache.ts),
// which builds its cache key with the client's own buildUrl: the mock keeps
// the real one
vi.mock('@/api/client', async () => ({
  buildUrl: (await vi.importActual<typeof import('@/api/client')>('@/api/client')).buildUrl,
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
// jsdom has no canvas — the overview pane's VChart stubs out
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumber: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

vi.spyOn(console, 'error').mockImplementation(() => {})

import { createMemoryHistory, createRouter, type RouterHistory } from 'vue-router'
import { dropPickHash, parseReportHash, pickReportHash, selectionReportHash, summaryReportHash, tabReportHash } from '@/lib/reportHash'
import { routes } from '@/router/routes'
import { LateDefectView, LateRegistryLane } from '@/components/late/parts'

// these cells read the part as a second visit does, its code already here
// (the held and failed frames are latePart.spec's and the journey's)
beforeAll(async () => {
  await LateDefectView.preload()
  await LateRegistryLane.preload()
})
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')

const TESTRUN = 'l1'
const PROJECT = 'demo'
const RUNS_LIST = `/spaces/general/projects/${PROJECT}/testruns`
const REPORT = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`

const run = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 1, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0, newFails: 2 },
  properties: {},
}

const mk = (over: Record<string, unknown>): Record<string, unknown> => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})
const rows = [
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed' }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed' }),
  mk({ id: 'rc', caseId: 'case-c', name: 'test_payment', status: 'failed' }),
]

const groupNode = (name: string, failed: number, passed: number) => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: failed + passed, passed, failed, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const treeRoot = () => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
    children: [groupNode('S', 2, 1)], truncated: false, totalChildren: 1, results: 3,
  },
})
const treeChildren = (node: string) => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: 'S',
    children: rows.map((r) => ({ type: 'result' as const, key: r.id as string, name: r.name as string, path: `${node}/${r.id as string}`, counters: { total: 1, passed: r.status === 'passed' ? 1 : 0, failed: r.status === 'failed' ? 1 : 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: r })),
    truncated: false, totalChildren: rows.length, results: rows.length,
  },
})

/** THE WORLD's two feeds (mutable: the hand-off probes re-land them) */
interface DefectRow { id: string; title: string; state: string; category: string; updatedAt: number; occurrences: number }
const defect = (id: string, title: string, updatedAt: number, occurrences: number): DefectRow =>
  ({ id, title, state: 'known', category: 'product', updatedAt, occurrences })
/** the defect ids wear the WIRE prefix `dfc_` (entityId): the pick's KIND
 *  is the id's own grammar (fix-phone-tier-report-and-picker-defects, design
 *  1) — a fixture spelt otherwise reads as an attachments pick and is
 *  cleared by the Defects reader */
const DFX_1 = defect('dfc_1', 'Failed: login matrix', 40, 5)
const DFX_2 = defect('dfc_2', 'Broken: payment rail', 20, 3)
const OCCURRENCES: Record<string, string[]> = { dfc_1: ['ra'], dfc_2: ['rc'], dfc_9: ['rc'] }
const SUG_1 = {
  id: 'sug_1', projectId: PROJECT, kind: 'fingerprint', caseId: 'case-c', resultId: 'rc', category: 'product', state: 'open',
  sampleStatus: 'failed', sampleMessage: 'cart voucher ignored', occurrences: 1, runOccurrences: 1, firstSeenAt: 1, lastSeenAt: 30,
}
let defectRows: DefectRow[]
let queueRows: Record<string, unknown>[]

/** deferred landings: when a gate is set, that feed's response waits on a
 *  promise the probe controls (the two feeds land apart) */
let gateDefects: Promise<void> | null = null
let gateQueue: Promise<void> | null = null

const apiMock = vi.mocked((await import('@/api/client')).api)

function mockApi() {
  apiMock.mockReset()
  defectRows = [DFX_1, DFX_2]
  queueRows = [SUG_1]
  gateDefects = null
  gateQueue = null
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (Array.isArray(v)) for (const item of v) eff.searchParams.append(k, String(item))
      else if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/document')) {
      const rid = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      const row = rows.find((r) => r.id === rid)
      return { id: rid, name: row?.name ?? '', fullName: `test_demo#${row?.name ?? ''}`, status: row?.status ?? 'passed', start: 100, stop: 105, duration: 5, historyId: 'h1', labels: [], groupedLabels: {}, parameters: [], links: [] }
    }
    if (u.includes('/results/tree') && eff.searchParams.get('node')) return treeChildren(eff.searchParams.get('node')!)
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return []
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/triage/queue/') && u.includes('/confirm')) {
      // the confirm creates the fresh defect: the queue row leaves, the
      // defect feed carries it (both feeds refetch after the POST)
      defectRows = [...defectRows, defect('dfc_9', 'Confirmed: cart voucher', 50, 1)]
      queueRows = []
      return { data: { suggestionId: SUG_1.id, defectId: 'dfc_9', attached: true, defect: { title: 'Confirmed: cart voucher' } } }
    }
    if (u.includes('/defects/') && u.includes('/occurrences')) {
      const id = u.split('/defects/')[1]!.split('/')[0]
      return { data: (OCCURRENCES[id] ?? []).map((rid, i) => ({ resultId: rid, caseId: `case-${i}`, testrunId: TESTRUN, status: 'failed', createdAt: 10 + i })) }
    }
    // the DETAIL fetch (the full DefectView): the row reshaped as the envelope
    const dm = /\/defects\/(dfc_\w+)$/.exec(eff.pathname)
    if (dm) {
      const d = defectRows.find((x) => x.id === dm[1]) ?? { ...DFX_2, id: dm[1]! }
      return { data: { defect: { ...d, projectId: PROJECT, createdBy: 't', createdAt: 1 }, links: [], occurrences: [], mutes: [] } }
    }
    if (eff.pathname.endsWith('/defects')) {
      if (gateDefects) await gateDefects
      return { data: defectRows, page: { total: defectRows.length } }
    }
    if (u.includes('/triage/queue')) {
      if (!eff.searchParams.get('testrun')) return { data: [], page: { total: 0 } }
      if (gateQueue) await gateQueue
      return { data: queueRows, page: { total: queueRows.length } }
    }
    if (u.includes('/testcases/') && u.includes('/results')) return { data: [], page: { total: 0 } }
    if (u.includes(`/testruns/${TESTRUN}/results`) && u.includes('api')) {
      const flt = eff.searchParams.get('filter') ?? ''
      if (flt.startsWith('id==')) {
        const rid = flt.slice(4)
        const hit = rows.filter((r) => r.id === rid)
        return { data: hit, page: { total: hit.length } }
      }
      return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    }
    if (eff.pathname.endsWith('/testruns')) return { data: [run], page: { total: 1 } }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: run }
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', data: [] }] } }
    return { data: [] }
  })
}

/** steerable MediaQueryList stubs (the viewport.spec pattern): the tier is
 *  set BEFORE the mount and flips live with fire() */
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

function stubTiers(compact: boolean, narrow: boolean) {
  const c = makeMql(compact)
  const n = makeMql(narrow)
  vi.stubGlobal('matchMedia', vi.fn((query: string) => (query.includes('max-width: 640px)') ? c : n)))
  return { compact: c, narrow: n }
}

/** THE HISTORY, READ: vue-router keeps its memory queue private, so the
 *  probe models the stack from the history's own three verbs (push appends,
 *  replace swaps the top, go moves the cursor). The writers' table is pinned
 *  on lengths: a push adds one, a replace adds none. */
function trackedHistory() {
  const history: RouterHistory = createMemoryHistory()
  const stack: string[] = []
  let at = -1
  let pushes = 0
  let replaces = 0
  const push = history.push.bind(history)
  const replace = history.replace.bind(history)
  const go = history.go.bind(history)
  history.push = (to, state) => {
    at += 1
    stack.splice(at)
    stack.push(to)
    pushes += 1
    push(to, state)
  }
  history.replace = (to, state) => {
    if (at < 0) at = 0
    stack[at] = to
    replaces += 1
    replace(to, state)
  }
  history.go = (delta, shouldTrigger = true) => {
    at = Math.max(0, Math.min(at + delta, stack.length - 1))
    go(delta, shouldTrigger)
  }
  return {
    history,
    len: () => stack.length,
    pushes: () => pushes,
    replaces: () => replaces,
    /** the probe's own two entries are not the view's writes: count from the mount */
    reset: () => {
      pushes = 0
      replaces = 0
    },
  }
}

let wrapper: VueWrapper | null = null
async function mountReport(path = REPORT, tracked = trackedHistory()) {
  const router = createRouter({ history: tracked.history, routes })
  await router.push(RUNS_LIST)
  await router.push(path)
  tracked.reset()
  const View = (await import('@/views/TestRunReportView.vue')).default
  wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await settle()
  return { w: wrapper, router, tracked }
}

const settle = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

/** the tab's rows land behind a trailing 250ms debounce after run+results
 *  (or at once on the tab click): wait for the WORLD, never a fixed clock */
const waitRows = (w: VueWrapper) =>
  vi.waitFor(
    () => {
      expect(w.find('[data-row-id="dfc_1"]').exists(), 'the defect feed landed').toBe(true)
      expect(w.find('[data-row-id="sug_1"]').exists(), 'the queue feed landed').toBe(true)
    },
    { timeout: 4000, interval: 20 },
  )

/** under ANOTHER tab no body shows the rows: the tab's data still fires
 *  behind its trailing debounce — wait for the RUN-SCOPED queue feed's
 *  request (the fan-out fires both feeds together; a selected test's own
 *  Defects tab reads the queue without the run), then let the answers land */
const waitFeedsFired = async (from = 0) => {
  await vi.waitFor(
    () =>
      expect(
        apiMock.mock.calls.slice(from).some(
          ([u, o]) => String(u).includes('/triage/queue') && (o as { params?: { testrun?: string } } | undefined)?.params?.testrun === TESTRUN,
        ),
      ).toBe(true),
    { timeout: 4000, interval: 20 },
  )
  await settle()
}
/** the call count a mount starts from: its own feeds are the calls after it */
const mark = () => apiMock.mock.calls.length

/** the compact/narrow sheet, portaled to body */
const sheet = () => document.querySelector<HTMLElement>('[data-testid="detail-sheet"]')
const closed = () => {
  const el = sheet()
  return el === null || el.style.display === 'none'
}
const q = (sel: string) => sheet()?.querySelector(sel) ?? null
const rowOf = (w: VueWrapper, id: string) => w.find(`[data-row-id="${id}"]`)
const banded = (w: VueWrapper, id: string) => rowOf(w, id).attributes('aria-selected') === 'true'
const pick = async (w: VueWrapper, id: string) => {
  await rowOf(w, id).find('.dopen').trigger('click')
  await settle()
}
const clickTab = async (w: VueWrapper, key: string) => {
  await w.find(`[data-testid="pane-tab-${key}"]`).trigger('click')
  await settle()
}

/** the view's own feeds, re-landed by hand (the mechanics are the
 *  implementer's: the product re-lands them after a confirm, a dismiss, a
 *  filter change or a live settle) */
interface Feeds { fetchDefects: () => Promise<void>; fetchRunSuggestions: () => Promise<void> }
const feeds = (w: VueWrapper) => w.vm as unknown as Feeds
const refetch = async (w: VueWrapper, which: 'defects' | 'queue' | 'both' = 'both') => {
  if (which !== 'queue') await feeds(w).fetchDefects()
  if (which !== 'defects') await feeds(w).fetchRunSuggestions()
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

describe('pin 7: the grammar (lib/reportHash) — the pick segment, the canonical order, the missing tab, the undecodable value', () => {
  const KEYS = ['tests', 'meta', 'defects', 'attachments']

  it('parses `pick=<id>` beside its tab; a pick with no tab segment reads on the Defects tab (tab null, the view\'s own fold)', () => {
    expect(parseReportHash('#tab=defects&pick=dfc_1', KEYS)).toEqual({ rid: '', tab: 'defects', pick: 'dfc_1', summary: false })
    expect(parseReportHash('#sug_9&pick=sug_1', KEYS)).toMatchObject({ rid: 'sug_9', tab: null, pick: 'sug_1' })
    expect(parseReportHash('#tab=defects', KEYS).pick).toBeUndefined()
  })

  it('the canonical order is rid, tab, pick, summary — and the pick\'s write carries tab=defects and drops the summary segment', () => {
    expect(pickReportHash('dfc_1', parseReportHash('#ra&summary', KEYS))).toBe('#ra&tab=defects&pick=dfc_1')
    expect(pickReportHash('dfc_1', parseReportHash('#tab=meta', KEYS))).toBe('#tab=defects&pick=dfc_1')
    expect(dropPickHash(parseReportHash('#ra&tab=meta&pick=dfc_1', KEYS))).toBe('#ra&tab=meta')
    expect(dropPickHash(parseReportHash('#tab=defects&pick=dfc_1', KEYS))).toBe('#tab=defects')
    expect(tabReportHash('meta', 'ra', 'dfc_1')).toBe('#ra&tab=meta&pick=dfc_1')
    expect(tabReportHash('tests', '', 'dfc_1')).toBe('#tab=tests&pick=dfc_1')
    expect(selectionReportHash('ra', 'defects', 'dfc_1')).toBe('#ra&tab=defects&pick=dfc_1')
    expect(selectionReportHash('', 'defects', 'dfc_1')).toBe('#tab=defects&pick=dfc_1')
    expect(selectionReportHash('ra', 'defects')).toBe('#ra&tab=defects')
  })

  it('the summary rung NEVER carries the pick (the Overview push over an unshown pick drops it by construction)', () => {
    expect(summaryReportHash(true, parseReportHash('#ra&tab=meta&pick=dfc_1', KEYS))).toBe('#ra&tab=meta&summary')
    expect(summaryReportHash(true, parseReportHash('#pick=dfc_1', KEYS))).toBe('#summary')
  })

  it('an undecodable or empty pick reads as absent — no key at all, the standing readers compare the parsed state whole (the tolerance law); the first valid value wins; an escaped id round-trips', () => {
    expect(parseReportHash('#tab=defects&pick=%E0%A4%A', KEYS)).toEqual({ rid: '', tab: 'defects', summary: false })
    expect(parseReportHash('#tab=defects&pick=%E0%A4%A', KEYS).pick).toBeUndefined()
    expect(parseReportHash('#tab=defects&pick=', KEYS).pick).toBeUndefined()
    expect(parseReportHash('#tab=defects&pick=%&pick=dfc_2', KEYS).pick).toBe('dfc_2')
    expect(parseReportHash('#tab=defects&pick=dfc_1&pick=dfc_2', KEYS).pick).toBe('dfc_1')
    expect(parseReportHash('#tab=defects&pick=a%26b%3Dc', KEYS).pick).toBe('a&b=c')
    // the segment alone (a hand-edited `#pick=` with nothing else) is no rid
    expect(parseReportHash('#pick=dfc_1', KEYS).rid).toBe('')
  })
})

describe('pin 9: the auto-pick is the wide pane\'s own (design 4)', () => {
  it('WIDE: the rows land with no pick in the URL — the first row of the unified list is the pane\'s content, banded, and the URL is not written (as today)', async () => {
    const tracked = trackedHistory()
    const { w, router } = await mountReport(`${REPORT}#tab=defects`, tracked)
    await waitRows(w)
    expect(banded(w, 'dfc_1')).toBe(true)
    expect(w.find('[data-testid="run-defect-detail"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-view"]').text()).toContain('Failed: login matrix')
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.pushes(), 'the auto-pick pushes nothing').toBe(0)
    expect(tracked.replaces(), 'the auto-pick replaces nothing').toBe(0)
  })

  it('below wide, a test open with no shown pick: the word "Tests" leads the back verb\'s name (fix-result-a11y C5)', async () => {
    stubTiers(true, false)
    const { w } = await mountReport(`${REPORT}#ra`, trackedHistory())
    await settle()
    const back = w.find('[data-testid="report-back-btn"]')
    expect(back.text()).toBe('Tests')
    expect(back.attributes('aria-label')).toBe('Tests: Back to the test list')
  })

  it('COMPACT and NARROW: nothing is picked by default — an unbanded list, no sheet, no write', async () => {
    for (const [compact, narrow] of [[true, false], [false, true]] as const) {
      stubTiers(compact, narrow)
      const tracked = trackedHistory()
      const { w, router } = await mountReport(`${REPORT}#tab=defects`, tracked)
      await waitRows(w)
      expect(w.find('[data-testid="run-defects-body"] [aria-selected="true"]').exists(), `${compact ? 'compact' : 'narrow'}: no row is banded`).toBe(false)
      expect(sheet(), 'no sheet unasked').toBeNull()
      expect(router.currentRoute.value.hash).toBe('#tab=defects')
      expect(tracked.pushes()).toBe(0)
      w.unmount()
      wrapper = null
      document.body.innerHTML = ''
    }
  })

  it('a flip away from wide DROPS the auto-pick (no band, no sheet); a URL pick stays and opens the sheet below wide', async () => {
    const tiers = stubTiers(false, false) // jsdom's default is wide
    const { w, router } = await mountReport(`${REPORT}#tab=defects`)
    await waitRows(w)
    expect(banded(w, 'dfc_1')).toBe(true)
    tiers.narrow.fire(true)
    await settle()
    await vi.waitFor(() => expect(closed(), 'no sheet for the auto-pick').toBe(true))
    expect(banded(w, 'dfc_1'), 'the auto-pick is dropped below wide').toBe(false)
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    // a pick at the narrow tier is URL state: the sheet opens
    await pick(w, 'dfc_2')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_2')
    expect(q('[data-testid="defect-view"]')).toBeTruthy()
    expect(banded(w, 'dfc_2'), 'the band is the URL\'s pick').toBe(true)
    // back to wide: the pane carries it; the URL is untouched
    tiers.narrow.fire(false)
    await settle()
    await vi.waitFor(() => expect(closed(), 'the sheet folds at wide').toBe(true))
    expect(w.find('.rp-right [data-testid="run-defect-detail"]').exists()).toBe(true)
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_2')
  })
})

describe('pin 5: the tier branch — the pick opens the SHEET with the payload below wide; wide opens the pane and pushes', () => {
  it('COMPACT (390): a row tapped opens the detail sheet over the mounted list, the wide plane\'s payload whole, and pushes the pick', async () => {
    stubTiers(true, false)
    const tracked = trackedHistory()
    const { w, router } = await mountReport(`${REPORT}#tab=defects`, tracked)
    await waitRows(w)
    const len0 = tracked.len()
    await pick(w, 'dfc_1')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len(), 'a pick pushes').toBe(len0 + 1)
    const dialog = sheet()
    expect(dialog, 'the sheet is on the page').toBeTruthy()
    expect(dialog?.getAttribute('aria-label')).toBe('Defect details')
    // the registry's own sheet shape: Back "Defects", NO title (M11), the pager cluster
    expect(q('[data-testid="detail-sheet-back"]')?.textContent?.trim()).toBe('Defects')
    expect(q('.tor-sheet-title')).toBeNull()
    expect(q('[data-testid="defect-pager-pos"]')?.textContent?.trim()).toBe('1 / 3')
    expect(q('[data-testid="defect-prev"]')).toBeTruthy()
    expect(q('[data-testid="defect-next"]')).toBeTruthy()
    expect(q('[data-testid="defect-standalone"]')).toBeTruthy()
    // the wide plane's payload whole: this run's tests above the row's own defect view
    expect(q('[data-testid="run-defect-detail"]')).toBeTruthy()
    expect(q('[data-testid="run-defect-tests"]')?.textContent).toContain('test_login')
    expect(q('[data-testid="run-defect-test-ra"]')).toBeTruthy()
    expect(q('[data-testid="defect-view"] [data-testid="defect-title"]')?.textContent?.trim()).toBe('Failed: login matrix')
    // the list stays mounted under the overlay; below wide there is no right plane
    expect(w.find('[data-testid="run-defects-body"]').exists()).toBe(true)
    expect(w.find('.rp-right').exists()).toBe(false)
    expect(banded(w, 'dfc_1')).toBe(true)
  })

  it('NARROW (820): the same sheet, a queue row picked', async () => {
    stubTiers(false, true)
    const { w, router } = await mountReport(`${REPORT}#tab=defects`)
    await waitRows(w)
    await pick(w, 'sug_1')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=sug_1')
    expect(sheet()?.getAttribute('aria-label')).toBe('Defect details')
    expect(q('[data-testid="defect-view"]')?.textContent).toContain('cart voucher ignored')
    expect(w.find('.rp-right').exists()).toBe(false)
  })

  it('WIDE (1024+): the pick opens the right plane and pushes; no sheet exists', async () => {
    const tracked = trackedHistory()
    const { w, router } = await mountReport(`${REPORT}#tab=defects`, tracked)
    await waitRows(w)
    // the wide pane's own auto-pick banded the first row; a fresh pick of
    // another row is the URL's now
    const len0 = tracked.len()
    await pick(w, 'dfc_2')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_2')
    expect(tracked.len()).toBe(len0 + 1)
    expect(w.find('.rp-right [data-testid="run-defect-detail"]').exists()).toBe(true)
    expect(w.find('[data-testid="run-defect-detail"]').text()).toContain('test_payment')
    expect(sheet()).toBeNull()
  })
})

describe('pin 6: the writers\' table, row by row (the history\'s length read at every write)', () => {
  it('row 1 + row 3: a pick PUSHES; a step (the pager) REPLACES — a walk of rows leaves Back on the list', async () => {
    stubTiers(true, false)
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects`)
    await waitRows(w)
    const len0 = tracked.len()
    await pick(w, 'dfc_1')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len()).toBe(len0 + 1)
    // the sheet's cluster: next through the DISPLAYED list (dfc_1, sug_1, dfc_2)
    const next = () => q('[data-testid="defect-next"]') as HTMLButtonElement
    ;(next()).click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=sug_1')
    expect(q('[data-testid="defect-view"]')?.textContent).toContain('cart voucher ignored')
    next()!.click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_2')
    expect(tracked.len(), 'the steps replaced: no entry per step').toBe(len0 + 1)
    expect(tracked.pushes(), 'one push: the pick').toBe(1)
    // browser Back lands on the list, never on an intermediate row
    router.back()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    await vi.waitFor(() => expect(closed()).toBe(true))
    router.forward()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_2')
  })

  it('row 3, the keyboard in the sheet: ← and → step the pick (replacing) with the registry\'s guard — never in a field', async () => {
    stubTiers(true, false)
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects`)
    await waitRows(w)
    await pick(w, 'dfc_1')
    const len0 = tracked.len()
    // the arrows ride the sheet's FRAME keydown (TorSheet's pane-keydown): dispatch inside it
    const frame = () => q('.tor-sheet-body')!
    frame().dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }))
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=sug_1')
    frame().dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft', bubbles: true }))
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    // the guard: an arrow inside a field is the field's own
    const field = document.createElement('input')
    q('[data-testid="defect-view"]')!.append(field)
    field.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }))
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len(), 'the arrows replaced').toBe(len0)
  })

  it('row 2: a pick while a test is open REPLACES; the open test keeps the detail location; the picked row\'s detail shows once the test closes', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects`)
    await waitRows(w)
    await w.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra&tab=defects')
    const len0 = tracked.len()
    await pick(w, 'dfc_2')
    expect(router.currentRoute.value.hash).toBe('#ra&tab=defects&pick=dfc_2')
    expect(tracked.len(), 'a pick under a test adds no entry').toBe(len0)
    expect(tracked.pushes()).toBe(1) // the test's own open
    expect(w.find('.rp-detail-body').exists(), 'the open test keeps the plane').toBe(true)
    expect(w.find('[data-testid="run-defect-detail"]').exists()).toBe(false)
    expect(banded(w, 'dfc_2'), 'the band moved').toBe(true)
    await w.find('[data-testid="report-close-selection"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_2')
    expect(tracked.len(), 'the close replaced').toBe(len0)
    expect(w.find('[data-testid="run-defect-detail"]').text()).toContain('test_payment')
  })

  it('row 4: the picked row itself changed (a confirm\'s fresh defect, a merge\'s survivor) REPLACES', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=sug_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(w.find('[data-testid="defect-view"]').exists()).toBe(true))
    const len0 = tracked.len()
    // DefectView's confirm verb emits `confirm` with the suggestion: the view
    // POSTs, both feeds refetch, and the fresh defect takes the pick
    ;(w.findComponent({ name: 'DefectView' }).vm as unknown as { $emit: (e: 'confirm', s: unknown) => void }).$emit('confirm', SUG_1)
    await settle()
    await vi.waitFor(() => expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_9'))
    expect(tracked.len(), 'the fresh defect replaced the pick').toBe(len0)
    expect(w.find('[data-testid="run-defect-detail"]').text()).toContain('Confirmed: cart voucher')
    expect(w.find('[data-row-id="sug_1"]').exists(), 'the queue row left the list').toBe(false)
    // a merge's survivor (DefectView's open-defect): the same replace
    ;(w.findComponent({ name: 'DefectView' }).vm as unknown as { $emit: (e: 'open-defect', id: string) => void }).$emit('open-defect', 'dfc_1')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len()).toBe(len0)
  })

  it('row 5, below wide: every dismissal REPLACES the segment away — the sheet\'s Back row, Escape, the backdrop — and browser Back never re-opens it', async () => {
    stubTiers(true, false)
    const { w, router, tracked } = await mountReport(REPORT)
    await clickTab(w, 'defects')
    await waitRows(w)
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    await pick(w, 'dfc_1')
    let len0 = tracked.len()
    // the Back row
    ;(q('[data-testid="detail-sheet-back"]') as HTMLButtonElement).click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len(), 'the dismissal is not a navigation').toBe(len0)
    await vi.waitFor(() => expect(closed()).toBe(true))
    // Escape
    await pick(w, 'dfc_2')
    len0 = tracked.len()
    sheet()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }))
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len()).toBe(len0)
    await vi.waitFor(() => expect(closed()).toBe(true))
    // the backdrop (NDrawer's mask-click)
    await pick(w, 'sug_1')
    len0 = tracked.len()
    const { NDrawer } = await import('naive-ui')
    const mask = document.querySelector('.n-drawer-mask')
    w.findComponent(NDrawer).vm.$emit('mask-click', { target: mask ?? document.body })
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len()).toBe(len0)
    await vi.waitFor(() => expect(closed()).toBe(true))
    // browser Back from the dismissed list lands on the entry beneath the
    // pick's — the list, never the dismissed pick
    router.back()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(closed()).toBe(true)
    expect(banded(w, 'sug_1'), 'the dismissed pick stays dismissed').toBe(false)
  })

  it('row 5, wide: the pane\'s close verb, the Overview verb and the header back each REPLACE the pick away and the report stays', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects`)
    await waitRows(w)
    await pick(w, 'dfc_2')
    let len0 = tracked.len()
    await w.find('[data-testid="defect-close"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len()).toBe(len0)
    expect(w.find('[data-testid="run-defect-detail"]').exists()).toBe(false)

    await pick(w, 'dfc_2')
    len0 = tracked.len()
    await w.find('[data-testid="report-overview-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len()).toBe(len0)
    expect(w.find('[data-testid="report-overview-pane"]').exists(), 'the pane is the overview again').toBe(true)

    await pick(w, 'sug_1')
    len0 = tracked.len()
    await w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len()).toBe(len0)
    expect(router.currentRoute.value.path).toBe(REPORT)
  })

  it('row 7: the selection writes KEEP the pick — the open pushes, the step and the dismissal replace — and the fold keeps it', async () => {
    stubTiers(true, false)
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(q('[data-testid="run-defect-test-ra"]')).toBeTruthy())
    // a test of the list: its open PUSHES with the pick beside the rid
    const len0 = tracked.len()
    ;(q('[data-testid="run-defect-test-ra"]') as HTMLButtonElement).click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra&tab=defects&pick=dfc_1')
    expect(tracked.len()).toBe(len0 + 1)
    expect(sheet()?.getAttribute('aria-label')).toBe('Test details')
    expect(q('[data-testid="detail-sheet-back"]')?.textContent?.trim(), 'the test sheet\'s Back names where it goes').toBe('Defects')
    // the test's step replaces, the pick kept
    ;(q('[data-testid="report-next"]') as HTMLButtonElement).click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rb&tab=defects&pick=dfc_1')
    expect(tracked.len()).toBe(len0 + 1)
    // the test's dismissal replaces, the pick kept: the pick's sheet returns
    ;(q('[data-testid="detail-sheet-back"]') as HTMLButtonElement).click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len()).toBe(len0 + 1)
    expect(sheet()?.getAttribute('aria-label')).toBe('Defect details')
  })

  it('row 7, the fold: the selection\'s canonical hash keeps the pick (a hand-made summary beside a selection and a pick settles with the pick standing)', async () => {
    stubTiers(true, false)
    const tracked = trackedHistory()
    const { router } = await mountReport(`${REPORT}#rb&tab=defects&pick=dfc_1&summary`, tracked)
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rb&tab=defects&pick=dfc_1')
    expect(sheet()?.getAttribute('aria-label')).toBe('Test details')
    expect(q('[data-testid="detail-sheet-back"]')?.textContent?.trim()).toBe('Defects')
    expect(tracked.replaces()).toBe(1)
    expect(tracked.pushes()).toBe(0)
  })

  it('THE PICK\'S FOLD: a hand-made pick without its tab segment, or beside the summary segment, settles by ONE replace on the canonical order', async () => {
    stubTiers(true, false)
    for (const [handMade, settled, opens] of [
      ['pick=dfc_1', '#tab=defects&pick=dfc_1', 'pick'],
      ['pick=sug_1&summary', '#tab=defects&pick=sug_1', 'pick'],
      ['tab=defects&pick=dfc_1&summary', '#tab=defects&pick=dfc_1', 'pick'],
      ['ra&pick=dfc_1&summary', '#ra&tab=defects&pick=dfc_1', 'test'],
      // a pick under ANOTHER tab is lawful (unshown): only its summary segment folds away, the tab kept
      ['tab=meta&pick=dfc_1&summary', '#tab=meta&pick=dfc_1', 'none'],
    ] as const) {
      const tracked = trackedHistory()
      const from = mark()
      const { w, router } = await mountReport(`${REPORT}#${handMade}`, tracked)
      if (opens === 'none') await waitFeedsFired(from)
      else await waitRows(w)
      await vi.waitFor(() => expect(router.currentRoute.value.hash).toBe(settled))
      expect(tracked.replaces(), `${handMade}: one replace`).toBe(1)
      expect(tracked.pushes(), `${handMade}: no push`).toBe(0)
      if (opens === 'pick') {
        await vi.waitFor(() => expect(q('[data-testid="run-defect-detail"]'), `${handMade}: the pick's sheet is open`).toBeTruthy())
        expect(sheet()?.getAttribute('aria-label')).toBe('Defect details')
      } else if (opens === 'test') {
        // the selection has the sheet; the pick stands beneath it
        expect(sheet()?.getAttribute('aria-label')).toBe('Test details')
        expect(q('[data-testid="detail-sheet-back"]')?.textContent?.trim()).toBe('Defects')
      } else {
        // the fold's replace closes the summary sheet the hand-made link
        // opened for a tick (jsdom never fires the leave's end)
        await vi.waitFor(() => expect(closed(), `${handMade}: an unshown pick opens no sheet`).toBe(true))
      }
      w.unmount()
      wrapper = null
      document.body.innerHTML = ''
    }
  })

  it('row 8: a tab click PUSHES and KEEPS the pick under another tab — there it stands UNSHOWN (nothing opens below 1024, the plane is the tab\'s own at wide) and its detail returns with the tab', async () => {
    // wide: the strip is live over the pick's pane
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(w.find('[data-testid="run-defect-detail"]').exists()).toBe(true))
    const len0 = tracked.len()
    await clickTab(w, 'meta')
    expect(router.currentRoute.value.hash).toBe('#tab=meta&pick=dfc_1')
    expect(tracked.len(), 'the tab click pushed').toBe(len0 + 1)
    expect(w.find('[data-testid="run-defect-detail"]').exists(), 'unshown: the plane is the Meta tab\'s own').toBe(false)
    expect(w.find('[data-testid="run-meta-body"]').exists()).toBe(true)
    await clickTab(w, 'defects')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len()).toBe(len0 + 2)
    expect(w.find('[data-testid="run-defect-detail"]').exists(), 'its detail returns with the tab').toBe(true)
    w.unmount()
    wrapper = null
    document.body.innerHTML = ''

    // compact: the unshown pick opens no sheet; the tab click back opens it
    stubTiers(true, false)
    const from = mark()
    const c = await mountReport(`${REPORT}#tab=meta&pick=dfc_1`)
    // the rows land and NAME the pick while another tab is active: the
    // refs take it, and still nothing opens (the sheet is its own tab's)
    await waitFeedsFired(from)
    await settle()
    expect(sheet(), 'no sheet under another tab').toBeNull()
    expect(c.w.element.hasAttribute('inert'), 'the page beneath is not inert').toBe(false)
    await clickTab(c.w, 'defects')
    await waitRows(c.w)
    await vi.waitFor(() => expect(q('[data-testid="run-defect-detail"]')).toBeTruthy())
    expect(c.router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(sheet()?.getAttribute('aria-label')).toBe('Defect details')
  })

  it('row 9: over an UNSHOWN pick below wide the Overview verb fires and PUSHES the run-summary sheet, the pick dropped; Back returns to the tab with the pick standing unshown', async () => {
    stubTiers(true, false)
    const fromUnshown = mark()
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=meta&pick=dfc_1`)
    await waitFeedsFired(fromUnshown)
    expect(sheet(), 'no sheet under another tab, the rows landed').toBeNull()
    const len0 = tracked.len()
    await w.find('[data-testid="report-overview-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=meta&summary')
    expect(tracked.len(), 'a push, never a replace').toBe(len0 + 1)
    expect(sheet()?.getAttribute('aria-label')).toBe('Run overview')
    router.back()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=meta&pick=dfc_1')
    await vi.waitFor(() => expect(closed(), 'the pick stands unshown: nothing opens').toBe(true))
    expect(w.find('[data-testid="run-meta-body"]').exists()).toBe(true)
  })

  it('row 9: over a SHOWN pick below wide the sheet is open and the page beneath is inert — the summary push never fires (the oracle is the sheet\'s open; jsdom does not honour inert for a dispatched click)', async () => {
    stubTiers(true, false)
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(q('[data-testid="run-defect-detail"]')).toBeTruthy())
    expect(sheet()?.getAttribute('aria-label')).toBe('Defect details')
    expect(w.element.hasAttribute('inert'), 'the page beneath the sheet is inert (the Overview verb with it)').toBe(true)
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.pushes(), 'nothing pushed over the shown pick').toBe(0)
  })

  it('task 3.6, the header back\'s ladder reads the pick the Defects tab SHOWS: a URL-picked suggestion is a rung (one click clears it by a replace); the same pick under another tab is no rung; the wide auto-pick is a rung as today (cleared, no write)', async () => {
    // a URL-picked SUGGESTION (the tip read the defect ref alone: "Back to test runs")
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=sug_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(w.find('[data-testid="run-defect-detail"]').exists()).toBe(true))
    const back = w.find('[data-testid="report-back-btn"]')
    expect(back.attributes('title')).toBe('Back to the defects list')
    expect(back.text()).toContain('Defects')
    const len0 = tracked.len()
    await back.trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len(), 'the pop is a replace').toBe(len0)
    expect(router.currentRoute.value.path).toBe(REPORT)
    w.unmount()
    wrapper = null
    document.body.innerHTML = ''

    // the same pick kept under another tab: no rung — the button reads the runs list
    const m = await mountReport(`${REPORT}#tab=meta&pick=sug_1`)
    await settle()
    expect(m.w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to test runs')
    m.w.unmount()
    wrapper = null
    document.body.innerHTML = ''

    // the wide auto-pick: a rung as today, cleared with NO write
    const a = await mountReport(`${REPORT}#tab=defects`, trackedHistory())
    await waitRows(a.w)
    expect(a.w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to the defects list')
    await a.w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(a.router.currentRoute.value.hash).toBe('#tab=defects')
    expect(a.w.find('[data-testid="run-defect-detail"]').exists()).toBe(false)
    expect(a.w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
  })

  it('A DEEP LINK\'s pick dismisses too (fix-phone-tier-report-and-picker-defects, found on the way): opened at #tab=defects&pick=<id>, the pane\'s close verb replaces the pick away AND clears the image — the tip dropped the hash and left the detail standing (the reader\'s held flag was never set at mount)', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(w.find('[data-testid="run-defect-detail"]').exists()).toBe(true))
    expect(banded(w, 'dfc_1')).toBe(true)
    const len0 = tracked.len()
    await w.find('[data-testid="defect-close"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len(), 'the pop is a replace').toBe(len0)
    expect(w.find('[data-testid="run-defect-detail"]').exists(), 'the image cleared with the URL pick').toBe(false)
    expect(banded(w, 'dfc_1'), 'the band cleared').toBe(false)
    expect(w.find('[data-testid="report-overview-pane"]').exists(), 'the plane is the overview\'s').toBe(true)
  })

  it('the ladder under a test over a SHOWN pick names where Back goes — the pick\'s detail, for a URL pick and for the wide auto-pick alike (the owner: "Name where back goes")', async () => {
    // the wide auto-pick beneath: view state, no URL write at any step
    const a = await mountReport(`${REPORT}#tab=defects`)
    await waitRows(a.w)
    await a.w.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    expect(a.router.currentRoute.value.hash).toBe('#ra&tab=defects')
    expect(a.w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to the defect details')
    // label in name (fix-result-a11y C5): the sentence lacks the shown word,
    // so the word leads the name
    expect(a.w.find('[data-testid="report-back-btn"]').text()).toBe('Defects')
    expect(a.w.find('[data-testid="report-back-btn"]').attributes('aria-label')).toBe('Defects: Back to the defect details')
    await a.w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(a.router.currentRoute.value.hash).toBe('#tab=defects')
    expect(a.w.find('[data-testid="run-defect-detail"]').exists(), 'the auto-pick\'s detail returns').toBe(true)
    expect(a.w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to the defects list')
    // where the sentence holds the word, the name is the sentence
    expect(a.w.find('[data-testid="report-back-btn"]').attributes('aria-label')).toBe('Back to the defects list')
    a.w.unmount()
    wrapper = null
    document.body.innerHTML = ''
    // a URL pick beneath
    const u = await mountReport(`${REPORT}#tab=defects&pick=dfc_2`)
    await waitRows(u.w)
    await u.w.find('[data-testid="run-defect-test-rc"]').trigger('click')
    await settle()
    expect(u.router.currentRoute.value.hash).toBe('#rc&tab=defects&pick=dfc_2')
    expect(u.w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to the defect details')
  })
})

describe('pin 8: the hand-off over BOTH feeds (design 4)', () => {
  it('a picked DEFECT whose row left the defect feed hands itself BY A REPLACE to the first row of the unified list; with no row left it clears by a replace', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_2`)
    await waitRows(w)
    const len0 = tracked.len()
    const pushes0 = tracked.pushes()
    defectRows = [DFX_1]
    await refetch(w, 'defects')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len(), 'the hand-off replaced').toBe(len0)
    expect(w.find('[data-testid="run-defect-detail"]').text()).toContain('test_login')
    defectRows = []
    queueRows = []
    await refetch(w)
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len(), 'the clear replaced').toBe(len0)
    expect(tracked.pushes()).toBe(pushes0)
  })

  it('under ANOTHER tab the hand-off keeps the hash\'s other segments', async () => {
    const from = mark()
    const { w, router, tracked } = await mountReport(`${REPORT}#ra&tab=meta&pick=dfc_2`)
    await waitFeedsFired(from)
    const len0 = tracked.len()
    defectRows = [DFX_1]
    await refetch(w, 'defects')
    expect(router.currentRoute.value.hash).toBe('#ra&tab=meta&pick=dfc_1')
    expect(tracked.len()).toBe(len0)
  })

  it('a picked SUGGESTION survives a refetch of the defect feed (the measured jump, closed)', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=sug_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(w.find('[data-testid="defect-view"]').exists()).toBe(true))
    await refetch(w, 'defects')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=sug_1')
    expect(banded(w, 'sug_1')).toBe(true)
    expect(w.find('[data-testid="defect-view"]').text()).toContain('cart voucher ignored')
    expect(tracked.replaces(), 'no hand-off for a row the queue still lists').toBe(0)
  })

  it('a picked suggestion whose row left the QUEUE feed (a dismiss) hands on by a replace', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=sug_1`)
    await waitRows(w)
    const len0 = tracked.len()
    queueRows = []
    await refetch(w, 'queue')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len()).toBe(len0)
  })

  it('a deep link to a SUGGESTION stays picked through the DEFECT feed\'s landing first (hazard 6: a departure is judged only from feeds that have landed)', async () => {
    stubTiers(true, false)
    let release!: () => void
    gateQueue = new Promise<void>((res) => (release = res))
    const tracked = trackedHistory()
    const { w, router } = await mountReport(`${REPORT}#tab=defects&pick=sug_1`, tracked)
    // the tab's placeholder stands until both feeds are read, so the landing
    // is read from the tab's number (openspec fix-loading-states, R1)
    await vi.waitFor(() => expect(w.find('[data-testid="pane-tab-defects"]').text(), 'the defect feed landed first').toMatch(/\d/))
    await settle()
    // the defect rows alone do not name the pick: it is NOT "left" yet
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=sug_1')
    expect(tracked.replaces(), 'no hand-off before the pick\'s own feed lands').toBe(0)
    expect(sheet(), 'nothing opens before the rows name the pick').toBeNull()
    release()
    await vi.waitFor(() => expect(q('[data-testid="run-defect-detail"]'), 'the pick\'s sheet opens when its row lands').toBeTruthy())
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=sug_1')
    expect(tracked.replaces(), 'still one replace at most (none: the link was canonical)').toBe(0)
    expect(q('[data-testid="defect-view"]')?.textContent).toContain('cart voucher ignored')
  })
})
