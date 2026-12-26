/**
 * THE REPORT'S ATTACHMENTS TAB: THE PICK IS URL STATE AND THE PREVIEW IS THE
 * SHEET BELOW 1024 (openspec fix-phone-tier-report-and-picker-defects,
 * design 1: the Defects tab's landed shape on the sibling tab).
 *
 * THE FINDING (measured on the tip, cont/item1-attachments-preview): at 820
 * and 390 touch, in both themes, 9 of 9 inputs on the tab's rows (a click,
 * Enter, a real tap) opened NOTHING — the row banded, the hash stayed
 * `#tab=attachments`; the pick was view state whose one reader was the wide
 * plane's block. THE RULING: the pick is URL state at every tier (the hash's
 * `pick` segment carrying the artifact's bare id); below 1024 a picked row
 * opens the report's ONE detail sheet carrying the wide plane's payload
 * whole (the shared AttachmentChip expanded; a dialog labelled "Attachment
 * preview" whose Back reads "Attachments"; no title); no auto-pick at any
 * tier; the tab opens unbanded.
 *
 *   the grammar      THE KIND IS THE ID's OWN GRAMMAR (lib/reportHash
 *                    pickKind): a dfc_/sug_ id is the Defects tab's pick, a
 *                    run artifact's bare id the Attachments tab's; the pick's
 *                    write carries its OWN tab
 *   the writers      the writers' table, row by row, the history's length
 *                    read at each write (push / replace / keep / drop)
 *   the tiers        the sheet below wide, the plane from 1024, the flips
 *   the share link   a deep link opens the preview at every tier; a pick with
 *                    no tab segment folds by ONE replace; the clear (a pick
 *                    no landed row names; the pick waits for the envelope)
 *   the kind rule    each Defects reader against an attachments pick, and the
 *                    reverse: the hand-off, the auto-pick, the dismissal, the
 *                    fold, the tab click
 *
 * THE WORLD: run l1 with three results (ra failed, rb passed, rc failed), two
 * defects (dfc_1, dfc_2) and one pending suggestion (sug_1) on the Defects
 * feeds, and a globals section of three rows: the file attachment `ga3`, the
 * stderr capture `ge2` and the stdout capture `gs4` (bare ids: the
 * Attachments kind). jsdom computes no media queries — the tiers are driven
 * by stubbed MediaQueryLists (reportDetailSheet.spec.ts's pattern). jsdom
 * cannot draw the drawer and does not honour `inert` for a dispatched click:
 * the sheet's geometry is the journey's (report-attachments-sheet.e2e.ts).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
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
  apiBlob: vi.fn().mockResolvedValue(new Blob(['ci log body'])),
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
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillRatio: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

vi.spyOn(console, 'error').mockImplementation(() => {})

import { createMemoryHistory, createRouter, type RouterHistory } from 'vue-router'
import { dropPickHash, parseReportHash, pickReportHash, selectionReportHash, summaryReportHash, tabReportHash } from '@/lib/reportHash'
import * as reportHashModule from '@/lib/reportHash'
import { routes } from '@/router/routes'
/** the kind reader, read through the namespace: on the tip (before this
 *  change) the export does not exist, and a static named import would turn
 *  the whole file's before-red into one link error instead of a red per
 *  cell (task 1.2's oracle: the kind reader names no Attachments kind) */
const pickKind = (id: string): string => (reportHashModule as unknown as { pickKind?: (id: string) => string }).pickKind?.(id) ?? '<no kind reader>'
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')

const TESTRUN = 'l1'
const PROJECT = 'demo'
const RUNS_LIST = `/spaces/general/projects/${PROJECT}/testruns`
const REPORT = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`
const KEYS = ['tests', 'meta', 'defects', 'attachments']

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

interface DefectRow { id: string; title: string; state: string; category: string; updatedAt: number; occurrences: number }
const defect = (id: string, title: string, updatedAt: number, occurrences: number): DefectRow =>
  ({ id, title, state: 'known', category: 'product', updatedAt, occurrences })
const DFC_1 = defect('dfc_1', 'Failed: login matrix', 40, 5)
const DFC_2 = defect('dfc_2', 'Broken: payment rail', 20, 3)
const OCCURRENCES: Record<string, string[]> = { dfc_1: ['ra'], dfc_2: ['rc'] }
const SUG_1 = {
  id: 'sug_1', projectId: PROJECT, kind: 'fingerprint', caseId: 'case-c', resultId: 'rc', category: 'product', state: 'open',
  sampleStatus: 'failed', sampleMessage: 'cart voucher ignored', occurrences: 1, runOccurrences: 1, firstSeenAt: 1, lastSeenAt: 30,
}

/** THE WORLD's globals section (mutable: the re-land probes change it): the
 *  detail envelope carries it, so the attachments reader judges a pick only
 *  once THAT has landed — a gate holds the envelope's answer */
const artifact = (id: string, kind: 'attachment' | 'stdout' | 'stderr', name: string, body?: string) =>
  ({ id, kind, name, mime: 'text/plain', size: 12, source: 'cli', createdAt: 1, ...(body ? { body } : {}) })
const GLOBALS = [artifact('ga3', 'attachment', 'ci-stdout.log'), artifact('ge2', 'stderr', 'stderr', 'warning'), artifact('gs4', 'stdout', 'stdout', 'running')]
let globalsRows: Record<string, unknown>[]
let gateEnvelope: Promise<void> | null = null

const apiMock = vi.mocked((await import('@/api/client')).api)

function mockApi() {
  apiMock.mockReset()
  globalsRows = [...GLOBALS]
  gateEnvelope = null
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
    if (u.includes('/defects/') && u.includes('/occurrences')) {
      const id = u.split('/defects/')[1]!.split('/')[0]
      return { data: (OCCURRENCES[id] ?? []).map((rid, i) => ({ resultId: rid, caseId: `case-${i}`, testrunId: TESTRUN, status: 'failed', createdAt: 10 + i })) }
    }
    // the DETAIL fetch (the full DefectView): the row reshaped as the envelope
    const dm = /\/defects\/(dfc_\w+)$/.exec(eff.pathname)
    if (dm) {
      const d = [DFC_1, DFC_2].find((x) => x.id === dm[1]) ?? { ...DFC_2, id: dm[1]! }
      return { data: { defect: { ...d, projectId: PROJECT, createdBy: 't', createdAt: 1 }, links: [], occurrences: [], mutes: [] } }
    }
    if (eff.pathname.endsWith('/defects')) return { data: [DFC_1, DFC_2], page: { total: 2 } }
    if (u.includes('/triage/queue')) {
      if (!eff.searchParams.get('testrun')) return { data: [], page: { total: 0 } }
      return { data: [SUG_1], page: { total: 1 } }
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
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) {
      // THE DETAIL ENVELOPE (add-run-artifacts): the run row under `data`,
      // the globals section under `globals`; the gate holds the whole answer
      if (gateEnvelope) await gateEnvelope
      return { data: run, globals: { counts: { errors: 0, attachments: 1, stdout: 1, stderr: 1, total: globalsRows.length }, artifacts: globalsRows } }
    }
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

/** THE HISTORY, READ (reportDefectsSheet.spec.ts's model): vue-router keeps
 *  its memory queue private, so the probe models the stack from the
 *  history's own three verbs. The writers' table is pinned on lengths: a
 *  push adds one, a replace adds none. */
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

/** the Attachments tab's rows land with the detail envelope: wait for the
 *  WORLD (never a fixed clock) */
const waitRows = (w: VueWrapper) =>
  vi.waitFor(
    () => {
      expect(w.find('[data-testid="run-global-row-ga3"]').exists(), 'the envelope landed with its globals').toBe(true)
      expect(w.find('[data-testid="run-global-row-gs4"]').exists()).toBe(true)
    },
    { timeout: 4000, interval: 20 },
  )
/** the envelope landed though the Attachments tab was never visited (the
 *  pane mounts on its first visit): wait for the detail request's answer */
const waitEnvelope = async (from = 0) => {
  await vi.waitFor(
    () =>
      expect(
        apiMock.mock.calls
          .slice(from)
          .some(([u]) => { const x = String(u); return x.includes(`/testruns/${TESTRUN}`) && !x.includes('/results') && !x.includes('/report') }),
      ).toBe(true),
    { timeout: 4000, interval: 20 },
  )
  await settle()
}
/** the Defects tab's feeds land behind a trailing debounce: wait for the
 *  run-scoped queue feed's request, then let the answers land */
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
const mark = () => apiMock.mock.calls.length

/** the compact/narrow sheet, portaled to body */
const sheet = () => document.querySelector<HTMLElement>('[data-testid="detail-sheet"]')
const closed = () => {
  const el = sheet()
  return el === null || el.style.display === 'none'
}
const q = (sel: string) => sheet()?.querySelector(sel) ?? null
const row = (w: VueWrapper, id: string) => w.find(`[data-testid="run-global-row-${id}"]`)
const banded = (w: VueWrapper, id: string) => row(w, id).attributes('aria-pressed') === 'true'
const pick = async (w: VueWrapper, id: string) => {
  await row(w, id).trigger('click')
  await settle()
}
const clickTab = async (w: VueWrapper, key: string) => {
  await w.find(`[data-testid="pane-tab-${key}"]`).trigger('click')
  await settle()
}
/** the wide plane's preview, and the sheet's (one testid, two hosts) */
const planePreview = (w: VueWrapper) => w.find('.rp-right [data-testid="run-attachment-preview"]')

/** THE SHEET's FACTS at the pick of `id`: labelled "Attachment preview",
 *  no title, Back "Attachments", the expanded chip inside, the list mounted
 *  under the overlay, the row banded, no pager cluster (the tab has no step) */
function expectAttachmentSheet(w: VueWrapper, id: string, name: string) {
  const dialog = sheet()
  expect(dialog, 'the sheet is on the page').toBeTruthy()
  expect(dialog?.getAttribute('aria-label')).toBe('Attachment preview')
  const back = q('[data-testid="detail-sheet-back"]')
  expect(back?.textContent?.trim()).toBe('Attachments')
  expect(back?.getAttribute('aria-label')).toBe('Back to Attachments')
  // M11: no title — the chip's summary row is the one heading
  expect(q('.tor-sheet-title')).toBeNull()
  expect(q('[data-testid="defect-pager-pos"]')).toBeNull()
  expect(q('[data-testid="defect-prev"]')).toBeNull()
  expect(q('[data-testid="run-defect-detail"]')).toBeNull()
  // the wide plane's payload whole: the shared chip in its expanded posture
  const preview = q('[data-testid="run-attachment-preview"]')
  expect(preview, 'the preview inside the sheet').toBeTruthy()
  expect(preview!.querySelector('.att')).toBeTruthy()
  expect(preview!.textContent).toContain(name)
  // below wide there is no right plane; the list stays mounted under the overlay
  expect(w.find('.rp-right').exists()).toBe(false)
  expect(w.find('[data-testid="run-attachments-body"]').exists()).toBe(true)
  expect(row(w, 'ga3').exists()).toBe(true)
  expect(banded(w, id), 'the picked row is banded').toBe(true)
  for (const other of ['ga3', 'ge2', 'gs4'].filter((x) => x !== id)) expect(banded(w, other)).toBe(false)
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

describe('the grammar: THE KIND IS THE ID\'s OWN GRAMMAR (lib/reportHash)', () => {
  it('pickKind: a dfc_ or sug_ id (the wire prefixes, any case) is the Defects tab\'s pick; a run artifact\'s bare id, and any other decodable value, is the Attachments tab\'s', () => {
    expect(pickKind('dfc_01M9GFFDVSE4AHGD78MCS4M0R8')).toBe('defects')
    expect(pickKind('sug_01M9GFFDVSE4AHGD78MCS4M0R8')).toBe('defects')
    expect(pickKind('DFC_9')).toBe('defects')
    // the artifact ids the server mints (the lane's record: 26 lowercase hex chars)
    expect(pickKind('da8f01ea01260d4c9b6e5b1f2a')).toBe('attachments')
    expect(pickKind('ga3')).toBe('attachments')
    expect(pickKind('res_1')).toBe('attachments')
    expect(pickKind('dfx_1')).toBe('attachments') // a foreign prefix is no defect
  })

  it('the pick\'s write carries its OWN tab and drops the summary segment (the Defects kind\'s law unchanged)', () => {
    expect(pickReportHash('ga3', parseReportHash('#ra&summary', KEYS))).toBe('#ra&tab=attachments&pick=ga3')
    expect(pickReportHash('ga3', parseReportHash('#tab=meta', KEYS))).toBe('#tab=attachments&pick=ga3')
    expect(pickReportHash('ga3', parseReportHash('#ra&tab=defects&pick=dfc_1', KEYS))).toBe('#ra&tab=attachments&pick=ga3')
    expect(pickReportHash('dfc_1', parseReportHash('#tab=attachments&pick=ga3', KEYS))).toBe('#tab=defects&pick=dfc_1')
    expect(pickReportHash('dfc_1', parseReportHash('#ra&summary', KEYS))).toBe('#ra&tab=defects&pick=dfc_1')
  })

  it('the drop keeps the hash\'s other segments whatever kind the pick is; the selection and tab writes KEEP a pick of either kind; the summary rung never carries one', () => {
    expect(dropPickHash(parseReportHash('#ra&tab=attachments&pick=ga3', KEYS))).toBe('#ra&tab=attachments')
    expect(dropPickHash(parseReportHash('#tab=attachments&pick=ga3', KEYS))).toBe('#tab=attachments')
    expect(dropPickHash(parseReportHash('#tab=attachments&pick=dfc_1', KEYS))).toBe('#tab=attachments')
    expect(selectionReportHash('ra', 'attachments', 'ga3')).toBe('#ra&tab=attachments&pick=ga3')
    expect(tabReportHash('meta', '', 'ga3')).toBe('#tab=meta&pick=ga3')
    expect(tabReportHash('attachments', 'ra', 'ga3')).toBe('#ra&tab=attachments&pick=ga3')
    expect(summaryReportHash(true, parseReportHash('#ra&tab=meta&pick=ga3', KEYS))).toBe('#ra&tab=meta&summary')
    expect(summaryReportHash(true, parseReportHash('#pick=ga3', KEYS))).toBe('#summary')
  })

  it('parses `pick=<id>` beside its tab; the id is the bare artifact id, escaped like a rid', () => {
    expect(parseReportHash('#tab=attachments&pick=ga3', KEYS)).toEqual({ rid: '', tab: 'attachments', pick: 'ga3', summary: false })
    expect(parseReportHash('#ra&tab=attachments&pick=a%26b', KEYS)).toMatchObject({ rid: 'ra', tab: 'attachments', pick: 'a&b' })
    expect(parseReportHash('#tab=attachments', KEYS).pick).toBeUndefined()
  })
})

describe('the writers\' table, row by row (the history\'s length read at every write)', () => {
  it('row 1: a row picked with no test open PUSHES `tab=attachments&pick=<id>`, drops the summary segment, and opens the sheet below wide', async () => {
    stubTiers(true, false)
    const tracked = trackedHistory()
    const { w, router } = await mountReport(`${REPORT}#tab=attachments`, tracked)
    await waitRows(w)
    const len0 = tracked.len()
    await pick(w, 'ga3')
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
    expect(tracked.len(), 'a pick pushes').toBe(len0 + 1)
    expect(tracked.pushes()).toBe(1)
    expectAttachmentSheet(w, 'ga3', 'ci-stdout.log')
    // the other two rows by the same road: a capture each
    for (const [id, name] of [['ge2', 'stderr'], ['gs4', 'stdout']] as const) {
      await pick(w, id)
      expect(router.currentRoute.value.hash).toBe(`#tab=attachments&pick=${id}`)
      expectAttachmentSheet(w, id, name)
    }
    expect(tracked.len(), 'each row is a fresh pick: one push each (no step exists on this tab)').toBe(len0 + 3)
    w.unmount()
    wrapper = null
    document.body.innerHTML = ''
    // over the run-summary sheet (the Overview push): the pick takes it over
    const over = await mountReport(`${REPORT}#tab=attachments`, tracked)
    await waitRows(over.w)
    await over.w.find('[data-testid="report-overview-btn"]').trigger('click')
    await settle()
    expect(over.router.currentRoute.value.hash).toBe('#tab=attachments&summary')
    const len1 = over.tracked.len()
    await pick(over.w, 'gs4')
    expect(over.router.currentRoute.value.hash, 'the summary segment dropped with the pick').toBe('#tab=attachments&pick=gs4')
    expect(over.tracked.len()).toBe(len1 + 1)
    expect(sheet()?.getAttribute('aria-label')).toBe('Attachment preview')
  })

  it('row 2: a row picked while a test is open REPLACES (the pick beside the rid); the open test keeps the detail location until it closes', async () => {
    stubTiers(true, false)
    const tracked = trackedHistory()
    const { w, router } = await mountReport(`${REPORT}#ra&tab=attachments`, tracked)
    await waitRows(w)
    expect(sheet()?.getAttribute('aria-label')).toBe('Test details')
    const len0 = tracked.len()
    await pick(w, 'ga3')
    expect(router.currentRoute.value.hash).toBe('#ra&tab=attachments&pick=ga3')
    expect(tracked.len(), 'under an open test the pick replaces').toBe(len0)
    expect(tracked.pushes()).toBe(0)
    // the open test keeps the sheet; its Back names where it goes now
    expect(sheet()?.getAttribute('aria-label')).toBe('Test details')
    expect(q('[data-testid="detail-sheet-back"]')?.textContent?.trim()).toBe('Attachments')
    expect(q('[data-testid="run-attachment-preview"]')).toBeNull()
    // the header back's title names the same destination: with a test open over a SHOWN
    // attachments pick the back lands on the preview, not the list (fix round 1, CODE-F6)
    expect(w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to the attachment preview')
    // the test closes: the pick's sheet shows at once, on its own hash
    ;(q('[data-testid="detail-sheet-back"]') as HTMLButtonElement).click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
    expect(tracked.len(), 'the selection\'s dismissal replaced').toBe(len0)
    expectAttachmentSheet(w, 'ga3', 'ci-stdout.log')
  })

  it('row 3: the picked row clicked again is the toggle — the segment REPLACED away, no new entry; browser Back never re-opens it', async () => {
    stubTiers(true, false)
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=attachments`)
    await waitRows(w)
    await pick(w, 'ga3')
    expectAttachmentSheet(w, 'ga3', 'ci-stdout.log')
    const len0 = tracked.len()
    // (jsdom does not honour inert for a dispatched click: the row under the overlay is reachable here)
    await pick(w, 'ga3')
    expect(router.currentRoute.value.hash).toBe('#tab=attachments')
    expect(tracked.len(), 'the toggle replaces').toBe(len0)
    expect(tracked.pushes(), 'and never pushes').toBe(1)
    await vi.waitFor(() => expect(closed(), 'the sheet closed').toBe(true))
    expect(banded(w, 'ga3'), 'unbanded').toBe(false)
    expect(planePreview(w).exists()).toBe(false)
  })

  it('rows 4 and 5: browser Back returns to the list and Forward re-opens; the sheet\'s Back row, Escape and the backdrop REPLACE the segment away (a dismissal is not a navigation)', async () => {
    stubTiers(true, false)
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=attachments`)
    await waitRows(w)
    await pick(w, 'ga3')
    const len0 = tracked.len()
    router.back()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments')
    await vi.waitFor(() => expect(closed(), 'Back closes the preview').toBe(true))
    expect(row(w, 'ga3').exists(), 'the list shows where it was').toBe(true)
    router.forward()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
    await vi.waitFor(() => expect(sheet()?.getAttribute('aria-label')).toBe('Attachment preview'))
    // the sheet's Back row: a replace, the length unchanged
    ;(q('[data-testid="detail-sheet-back"]') as HTMLButtonElement).click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments')
    expect(tracked.len(), 'the dismissal added no entry').toBe(len0)
    await vi.waitFor(() => expect(closed()).toBe(true))
    // browser Back lands on the entry BENEATH the pick's, never on the dismissed pick
    router.back()
    await settle()
    expect(router.currentRoute.value.hash).not.toContain('pick=')
    expect(closed(), 'the dismissed pick never re-opens').toBe(true)
    // Escape and the backdrop route through the same host close (the sheet's
    // every close path emits `close`: the host's one handler is onSheetClose)
    expect(typeof (w.vm as unknown as { onSheetClose: () => void }).onSheetClose).toBe('function')
  })

  it('rows 4 and 5 at WIDE: the Overview verb and the header back\'s rung REPLACE the pick away; the header back names the attachments list while the preview shows', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=attachments`)
    await waitRows(w)
    expect(w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to test runs')
    await pick(w, 'ga3')
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
    expect(planePreview(w).exists()).toBe(true)
    const back = w.find('[data-testid="report-back-btn"]')
    expect(back.attributes('title')).toBe('Back to the attachments list')
    expect(back.text()).toContain('Attachments')
    const len0 = tracked.len()
    await back.trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments')
    expect(tracked.len(), 'the rung replaced').toBe(len0)
    expect(planePreview(w).exists()).toBe(false)
    expect(w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to test runs')
    // the Overview verb over a fresh pick
    await pick(w, 'gs4')
    expect(planePreview(w).exists()).toBe(true)
    await w.find('[data-testid="report-overview-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments')
    expect(tracked.len(), 'the Overview dismissal replaced').toBe(len0 + 1)
    expect(planePreview(w).exists()).toBe(false)
  })

  it('rows 6 and 7: a tab click KEEPS the pick unshown and pushes its own entry; a selection keeps it beside the rid; the pick\'s preview returns with its tab', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=attachments`)
    await waitRows(w)
    await pick(w, 'ga3')
    expect(planePreview(w).exists()).toBe(true)
    const len0 = tracked.len()
    await clickTab(w, 'meta')
    expect(router.currentRoute.value.hash).toBe('#tab=meta&pick=ga3')
    expect(tracked.len(), 'the tab click pushed').toBe(len0 + 1)
    expect(planePreview(w).exists(), 'unshown: the plane is the Meta tab\'s own').toBe(false)
    expect(w.find('[data-testid="report-back-btn"]').attributes('title'), 'no rung while unshown').toBe('Back to test runs')
    // a test opened from the Tests tab: the selection keeps the pick beside the rid
    await clickTab(w, 'tests')
    expect(router.currentRoute.value.hash).toBe('#tab=tests&pick=ga3')
    await w.find('[data-testid="tree-node-test_cart"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#rb&tab=tests&pick=ga3')
    // under the Tests tab the pick stands unshown: the test's Back lands on the overview, as with no pick
    expect(w.find('[data-testid="report-back-btn"]').attributes('title')).toBe('Back to the run overview')
    await clickTab(w, 'attachments')
    expect(router.currentRoute.value.hash).toBe('#rb&tab=attachments&pick=ga3')
    // the open test owns the plane while it is open: the pick waits beside it
    expect(planePreview(w).exists(), 'an open test owns the plane').toBe(false)
    expect(q('[data-testid="run-attachment-preview"]')).toBeNull()
    // the test closes: the pick's preview shows on the Attachments tab, banded
    await w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
    expect(planePreview(w).exists(), 'its preview returns once the test closes').toBe(true)
    expect(banded(w, 'ga3')).toBe(true)
  })
})

describe('the tiers: the sheet below wide, the plane from 1024, the flips; no auto-pick at any tier', () => {
  it('WIDE (1024+): the pick opens the right plane and pushes; no sheet exists; unbanded before any pick', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=attachments`)
    await waitRows(w)
    expect(w.find('[aria-pressed="true"]').exists(), 'no row banded on entry').toBe(false)
    expect(planePreview(w).exists()).toBe(false)
    expect(sheet()).toBeNull()
    const len0 = tracked.len()
    await pick(w, 'ge2')
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ge2')
    expect(tracked.len()).toBe(len0 + 1)
    expect(planePreview(w).exists()).toBe(true)
    expect(planePreview(w).text()).toContain('stderr')
    expect(sheet()).toBeNull()
    expect(banded(w, 'ge2')).toBe(true)
  })

  it('NARROW (820): the sheet, as at compact', async () => {
    stubTiers(false, true)
    const { w, router } = await mountReport(`${REPORT}#tab=attachments`)
    await waitRows(w)
    await pick(w, 'gs4')
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=gs4')
    expectAttachmentSheet(w, 'gs4', 'stdout')
  })

  it('the flips: a pick shown at wide opens the sheet when the tier drops; back at wide the plane carries it; the URL untouched by both', async () => {
    const tiers = stubTiers(false, false) // jsdom's default is wide
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=attachments`)
    await waitRows(w)
    await pick(w, 'ga3')
    expect(planePreview(w).exists()).toBe(true)
    const len0 = tracked.len()
    tiers.narrow.fire(true)
    await settle()
    await vi.waitFor(() => expect(sheet()?.getAttribute('aria-label')).toBe('Attachment preview'))
    expect(w.find('.rp-right').exists()).toBe(false)
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
    tiers.narrow.fire(false)
    await settle()
    await vi.waitFor(() => expect(closed(), 'the sheet folds at wide').toBe(true))
    expect(planePreview(w).exists()).toBe(true)
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
    expect(tracked.len(), 'the flips write nothing').toBe(len0)
  })

  it('the tab opens UNBANDED at every tier with no pick in the URL: no sheet, no preview, no write', async () => {
    for (const [compact, narrow] of [[true, false], [false, true], [false, false]] as const) {
      stubTiers(compact, narrow)
      const tracked = trackedHistory()
      const { w, router } = await mountReport(`${REPORT}#tab=attachments`, tracked)
      await waitRows(w)
      const tier = compact ? 'compact' : narrow ? 'narrow' : 'wide'
      expect(w.find('[data-testid="run-attachments-body"] [aria-pressed="true"]').exists(), `${tier}: no row is banded`).toBe(false)
      expect(w.find('[data-testid="run-attachments-body"] .sel').exists(), `${tier}: no band`).toBe(false)
      expect(sheet(), `${tier}: no sheet`).toBeNull()
      expect(planePreview(w).exists(), `${tier}: no preview`).toBe(false)
      expect(w.find('[data-testid="report-back-btn"]').attributes('title'), `${tier}: the bottom rung`).toBe('Back to test runs')
      expect(router.currentRoute.value.hash).toBe('#tab=attachments')
      expect(tracked.pushes(), `${tier}: nothing pushed`).toBe(0)
      expect(tracked.replaces(), `${tier}: nothing replaced`).toBe(0)
      w.unmount()
      wrapper = null
      document.body.innerHTML = ''
    }
  })
})

describe('the share link: a deep link opens the preview at every tier; the fold; the clear', () => {
  it('`#tab=attachments&pick=<id>` naming a listed row: banded and open at every tier (the plane from 1024, the sheet below), no write', async () => {
    for (const [compact, narrow] of [[true, false], [false, true], [false, false]] as const) {
      stubTiers(compact, narrow)
      const tracked = trackedHistory()
      const { w, router } = await mountReport(`${REPORT}#tab=attachments&pick=ga3`)
      await waitRows(w)
      const tier = compact ? 'compact' : narrow ? 'narrow' : 'wide'
      await vi.waitFor(() => expect(banded(w, 'ga3'), `${tier}: the link's row is banded once the envelope lands`).toBe(true))
      if (compact || narrow) {
        await vi.waitFor(() => expect(sheet()?.getAttribute('aria-label'), `${tier}: the sheet`).toBe('Attachment preview'))
        expectAttachmentSheet(w, 'ga3', 'ci-stdout.log')
      } else {
        expect(planePreview(w).exists(), `${tier}: the plane`).toBe(true)
        expect(sheet()).toBeNull()
      }
      expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
      expect(tracked.pushes(), `${tier}: nothing pushed`).toBe(0)
      expect(tracked.replaces(), `${tier}: nothing replaced`).toBe(0)
      w.unmount()
      wrapper = null
      document.body.innerHTML = ''
    }
  })

  it('THE FOLD: a pick with no tab segment settles, by ONE replace, on its KIND\'s tab (a bare id on the Attachments tab); a pick beside the summary segment drops it; a pick under another tab is lawful', async () => {
    stubTiers(true, false)
    for (const [handMade, settled] of [
      ['pick=ga3', '#tab=attachments&pick=ga3'],
      ['tab=attachments&pick=ga3&summary', '#tab=attachments&pick=ga3'],
      ['ra&pick=ga3&summary', '#ra&tab=attachments&pick=ga3'],
      // the Defects kind folds onto its own tab (the standing law, read through the same kind reader)
      ['pick=sug_1', '#tab=defects&pick=sug_1'],
      // a pick under ANOTHER tab is lawful (unshown): only its summary segment folds away, the tab kept
      ['tab=meta&pick=ga3&summary', '#tab=meta&pick=ga3'],
    ] as const) {
      const tracked = trackedHistory()
      const from = mark()
      const { w, router } = await mountReport(`${REPORT}#${handMade}`, tracked)
      await waitEnvelope(from)
      await vi.waitFor(() => expect(router.currentRoute.value.hash, handMade).toBe(settled))
      expect(tracked.replaces(), `${handMade}: one replace`).toBe(1)
      expect(tracked.pushes(), `${handMade}: no push`).toBe(0)
      if (settled === '#tab=attachments&pick=ga3') {
        await vi.waitFor(() => expect(q('[data-testid="run-attachment-preview"]'), `${handMade}: the pick's sheet is open`).toBeTruthy())
        expect(sheet()?.getAttribute('aria-label')).toBe('Attachment preview')
      }
      w.unmount()
      wrapper = null
      document.body.innerHTML = ''
    }
  })

  it('THE CLEAR: a pick no landed row names clears by ONE replace, the hash\'s other segments kept, at every tier and under another tab; nothing shows meanwhile', async () => {
    stubTiers(true, false)
    for (const [handMade, settled] of [
      ['tab=attachments&pick=gnope', '#tab=attachments'],
      ['ra&tab=attachments&pick=gnope', '#ra&tab=attachments'],
      ['tab=meta&pick=gnope', '#tab=meta'],
      // a Defects id under the Attachments tab is no attachments pick: it stands (unshown), never cleared here
      ['tab=attachments&pick=dfc_1', '#tab=attachments&pick=dfc_1'],
    ] as const) {
      const tracked = trackedHistory()
      const from = mark()
      const { w, router } = await mountReport(`${REPORT}#${handMade}`, tracked)
      await waitEnvelope(from)
      await settle()
      expect(router.currentRoute.value.hash, handMade).toBe(settled)
      expect(tracked.replaces(), `${handMade}: the replace count`).toBe(`#${handMade}` === settled ? 0 : 1)
      expect(w.find('[data-testid="run-attachments-body"] [aria-pressed="true"]').exists(), `${handMade}: nothing banded`).toBe(false)
      expect(q('[data-testid="run-attachment-preview"]'), `${handMade}: no preview`).toBeNull()
      w.unmount()
      wrapper = null
      document.body.innerHTML = ''
    }
  })

  it('the pick WAITS for the envelope: nothing is cleared or shown before the run\'s detail lands; the landing applies it; a re-land that dropped its row clears it by a replace', async () => {
    stubTiers(true, false)
    let release!: () => void
    gateEnvelope = new Promise<void>((res) => (release = res))
    const tracked = trackedHistory()
    const { w, router } = await mountReport(`${REPORT}#tab=attachments&pick=ga3`, tracked)
    await settle()
    expect(tracked.replaces(), 'not "left" before the envelope lands').toBe(0)
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
    expect(q('[data-testid="run-attachment-preview"]')).toBeNull()
    release()
    await waitRows(w)
    await vi.waitFor(() => expect(q('[data-testid="run-attachment-preview"]'), 'applied when the envelope lands').toBeTruthy())
    expect(router.currentRoute.value.hash).toBe('#tab=attachments&pick=ga3')
    expect(tracked.replaces()).toBe(0)
    // a re-land without the row (a retention tombstone): cleared by a replace, the sheet closes
    globalsRows = GLOBALS.filter((a) => a.id !== 'ga3')
    await (w.vm as unknown as { fetchRun: () => Promise<void> }).fetchRun()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments')
    expect(tracked.replaces(), 'the clear replaced').toBe(1)
    await vi.waitFor(() => expect(closed(), 'the preview closed with its pick').toBe(true))
    expect(w.find('[data-testid="run-global-row-ga3"]').exists(), 'the row left the globals').toBe(false)
  })
})

describe('THE KIND RULE: every reader judges the kind (each Defects reader against an attachments pick, and the reverse)', () => {
  it('the Defects hand-off never hands on a bare id: an attachments pick under the Defects tab stands unshown (no hand-off, no clear) while the wide auto-pick fires; closing that auto-pick leaves the hash untouched', async () => {
    const tracked = trackedHistory()
    const { w, router } = await mountReport(`${REPORT}#tab=defects&pick=ga3`)
    await vi.waitFor(() => expect(w.find('[data-row-id="dfc_1"]').exists(), 'the defect feed landed').toBe(true))
    await settle()
    expect(router.currentRoute.value.hash, 'the attachments pick stands').toBe('#tab=defects&pick=ga3')
    expect(tracked.replaces(), 'no hand-off, no clear').toBe(0)
    expect(w.find('[data-row-id="dfc_1"]').attributes('aria-selected'), 'the auto-pick fires under an attachments pick').toBe('true')
    expect(w.find('.rp-right [data-testid="run-defect-detail"]').exists()).toBe(true)
    expect(planePreview(w).exists(), 'and no attachment shows under the Defects tab').toBe(false)
    // closing the auto-pick: the image clears, the hash is untouched
    const len0 = tracked.len()
    await w.find('[data-testid="report-back-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash, 'the auto-pick\'s dismissal leaves the hash untouched').toBe('#tab=defects&pick=ga3')
    expect(tracked.len()).toBe(len0)
    expect(w.find('[data-testid="run-defect-detail"]').exists()).toBe(false)
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
  })

  it('the auto-pick is not suppressed by an attachments pick kept under another tab: entering the Defects tab at wide auto-picks its first row with the pick standing', async () => {
    const from = mark()
    const { w, router } = await mountReport(`${REPORT}#tab=meta&pick=ga3`)
    await waitFeedsFired(from)
    await clickTab(w, 'defects')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=ga3')
    await vi.waitFor(() => expect(w.find('[data-row-id="dfc_1"]').attributes('aria-selected'), 'the auto-pick fires').toBe('true'))
    expect(w.find('.rp-right [data-testid="run-defect-detail"]').exists()).toBe(true)
  })

  it('the Attachments tab never bands or shows a dfc_/sug_ id: a Defects pick under it stands unshown, no sheet, no clear; its own tab shows it', async () => {
    stubTiers(true, false)
    const tracked = trackedHistory()
    const { w, router } = await mountReport(`${REPORT}#tab=attachments&pick=dfc_1`)
    await waitRows(w)
    await settle()
    expect(router.currentRoute.value.hash, 'the Defects pick stands under another tab').toBe('#tab=attachments&pick=dfc_1')
    expect(tracked.replaces()).toBe(0)
    expect(w.find('[data-testid="run-attachments-body"] [aria-pressed="true"]').exists(), 'no attachment row banded').toBe(false)
    expect(sheet(), 'no sheet').toBeNull()
    expect(w.find('[data-testid="report-back-btn"]').attributes('title'), 'no rung while unshown').toBe('Back to test runs')
    // its own tab shows it (the Defects sheet, by the Defects kind's law)
    await clickTab(w, 'defects')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    await vi.waitFor(() => expect(sheet()?.getAttribute('aria-label')).toBe('Defect details'))
    expect(w.find('[data-testid="run-defects-body"] [data-row-id="dfc_1"]').attributes('aria-selected')).toBe('true')
  })

  it('over a shown attachments pick at wide the Overview verb stands; its press closes the pick and focuses the back verb (openspec improve-run-view)', async () => {
    const from = mark()
    const { w, router } = await mountReport(`${REPORT}#tab=attachments&pick=ga3`)
    await waitEnvelope(from)
    const verb = w.find('[data-testid="report-overview-btn"]')
    expect(verb.exists(), 'it skips a level: back reads "Attachments"').toBe(true)
    await verb.trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=attachments')
    expect(w.find('[data-testid="report-overview-btn"]').exists()).toBe(false)
    expect(document.activeElement).toBe(w.find('[data-testid="report-back-btn"]').element)
    w.unmount()
  })

  it('an unshown attachments pick at wide leaves the overview standing: no Overview verb beside it (openspec improve-run-view)', async () => {
    const tracked = trackedHistory()
    const from = mark()
    const { w, router } = await mountReport(`${REPORT}#tab=meta&pick=ga3`)
    await waitEnvelope(from)
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-overview-btn"]').exists()).toBe(false)
    expect(router.currentRoute.value.hash, 'the pick stands for its own tab').toBe('#tab=meta&pick=ga3')
    expect(tracked.replaces()).toBe(0)
  })

  it('over an UNSHOWN attachments pick below wide the Overview verb PUSHES the run-summary sheet and the pick is dropped with it; Back returns to the tab with the pick standing', async () => {
    stubTiers(true, false)
    const from = mark()
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=meta&pick=ga3`)
    await waitEnvelope(from)
    expect(sheet(), 'no sheet under another tab').toBeNull()
    const len0 = tracked.len()
    await w.find('[data-testid="report-overview-btn"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=meta&summary')
    expect(tracked.len(), 'the summary push added its entry').toBe(len0 + 1)
    expect(sheet()?.getAttribute('aria-label')).toBe('Run overview')
    router.back()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=meta&pick=ga3')
    await vi.waitFor(() => expect(closed(), 'the pick stands unshown: nothing opens').toBe(true))
    expect(w.find('[data-testid="run-meta-body"]').exists()).toBe(true)
  })
})
