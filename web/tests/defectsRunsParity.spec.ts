/**
 * The runs-surface parity spec (openspec fix-defect-runs-parity, tasks
 * 1+4): a suggestion and a confirmed defect render EXACTLY the same
 * runs surface — one component family (RunsSurface), the same Group-by
 * segmented control (labels per the 2026-11-11 owner ruling: 'By test
 * run' | 'By test name'), the same persisted preference, the same row
 * grammar (run identity, match-state chips, retry law, properties),
 * testid for testid. The mute mounts the same family through the
 * query-plane case history (the bell-off muted chip replaces the match
 * chip; the match chips hide).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import RunsSurface from '@/components/defects/runs/RunsSurface.vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

/** THE MOUNT INSTALLS A ROUTER (fix-web-red-set design 3, error 8):
 *  RunsSurface renders TracebackView, whose setup calls useOverlayRoute
 *  and reads route.query at once; useRoute() is undefined under a mount
 *  with no router. A memory router with one catch-all route is the
 *  product's truth (the app always installs a router); the product is
 *  untouched. The RouterLink stub stays the test's own (its data-to). */
function testRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', name: 'test', component: { template: '<i />' } }],
  })
}

const now = Date.now()
const RUN_B = 'run_01M6VZA2NM02VB4BP69STV7QT7'
const RUN_A = 'run_01M6VZA2NM02VB4BP69AAAAAAA'

/** the SAME wire rows for both subjects — parity is measured on one
 *  dataset rendered through the two feeds */
function runsRow(over: Record<string, unknown>) {
  return {
    resultId: '',
    testrunId: RUN_B,
    caseId: 'case-1',
    caseName: 'test_login_fails',
    caseFullName: 'tests.LoginTests.test_login_fails',
    runTitle: 'Python demo suite #31',
    branch: 'main',
    status: 'failed',
    messageFirstLine: 'expected 200, got 500',
    bodyDiffers: false,
    durationMs: 900,
    createdAt: now - 10_000,
    runTotal: 412,
    matchState: 'matched',
    retries: 0,
    attempts: [],
    runProperties: { env: 'prod' },
    ...over,
  }
}

const ROWS = [
  runsRow({ resultId: 'res_b1matched0000000000000000', retries: 1, attempts: [
    { resultId: 'res_b1first00000000000000000', status: 'failed', matched: true, durationMs: 10, at: now - 12_000, attemptNo: 1 },
    { resultId: 'res_b1matched0000000000000000', status: 'failed', matched: true, durationMs: 900, at: now - 10_000, attemptNo: 2 },
  ] }),
  runsRow({
    resultId: 'res_b2ran0000000000000000000',
    caseId: 'case-2',
    caseName: 'test_checkout_total',
    caseFullName: 'tests.CheckoutTests.test_checkout_total',
    matchState: 'ran',
    messageFirstLine: 'timeout waiting for the card form',
  }),
  runsRow({
    resultId: 'res_a1passed00000000000000000',
    testrunId: RUN_A,
    runTitle: 'Python demo suite #25',
    status: 'passed',
    matchState: 'passed',
    messageFirstLine: '',
    createdAt: now - 300_000,
  }),
]

function mountSurface(
  subjectKind: 'defect' | 'suggestion' | 'mute',
  page: unknown = { data: ROWS, links: { next: '' } },
) {
  apiMock.mockReset()
  apiMock.mockImplementation(() => Promise.resolve(page))
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(RunsSurface, {
    props: {
      project: 'p1',
      subjectKind,
      subjectId: subjectKind === 'defect' ? 'd1' : subjectKind === 'suggestion' ? 'sg1' : 'm1',
      ...(subjectKind === 'mute' ? { subjectCaseId: 'case-9' } : {}),
    },
    global: {
      plugins: [pinia, testRouter()],
      components: {
        RouterLink: {
          props: ['to'],
          template:
            '<a href="#" :data-to="typeof to === \'string\' ? to : \'#\'"><slot /></a>',
        },
      },
    },
    attachTo: document.body,
  })
  return flushPromises().then(() => wrapper)
}

beforeEach(() => {
  vi.clearAllMocks()
  sessionStorage.clear()
})

afterEach(() => {
  document.body.innerHTML = ''
})

const byTid = (w: Awaited<ReturnType<typeof mountSurface>>, tid: string) =>
  w.find(`[data-testid="${tid}"]`)

/** the shared grammar fingerprint: the testids + classes both states
 *  must answer identically (same component family, by construction) */
function grammarFingerprint(w: Awaited<ReturnType<typeof mountSurface>>): string {
  const parts: string[] = []
  parts.push(`toggle:${byTid(w, 'runs-groupby-runs').attributes('aria-checked')}/${byTid(w, 'runs-groupby-tests').attributes('aria-checked')}`)
  parts.push(`seg:${byTid(w, 'runs-groupby').find('[role="radiogroup"]').exists()}`)
  parts.push(`labels:${byTid(w, 'runs-groupby-runs').text()}|${byTid(w, 'runs-groupby-tests').text()}`)
  parts.push(`summary:${byTid(w, 'runs-summary').exists()}`)
  parts.push(`group:${byTid(w, `runs-group-${RUN_B}`).exists()}`)
  // the count sentence names its subject honestly — normalize the noun
  // (the NOUN parity is its own test below; the grammar here is the rest)
  const sentence = byTid(w, `runs-count-${RUN_B}`).attributes('title') ?? ''
  parts.push(`count:${sentence.replace(/failed (with|matching|in) (this defect|this suggestion|the muted case)/, 'failed <subject>')}`)
  parts.push(`props:${byTid(w, `runs-props-${RUN_B}`).exists()}`)
  for (const rid of ['res_b1matched0000000000000000', 'res_b2ran0000000000000000000', 'res_a1passed00000000000000000']) {
    const row = byTid(w, `runs-row-${rid}`)
    parts.push(`row:${row.exists()}`)
    const match = byTid(w, `runs-match-${rid}`)
    parts.push(`match:${match.exists()}:${match.classes().join(',')}`)
    parts.push(`rid:${byTid(w, `runs-rid-${rid}`).exists()}`)
    parts.push(`retry:${byTid(w, `runs-retry-${rid}`).exists()}`)
  }
  parts.push(`chips:${w.findAll('[data-testid^="runs-chip-"]').map((c) => `${c.attributes('data-testid')}=${c.text()}`).join(';')}`)
  return parts.join('\n')
}

describe('the ONE runs surface: suggestion-vs-confirmed DOM parity', () => {
  it('the suggestion feed mounts the same wire (queue occurrences, runs scope)', async () => {
    await mountSurface('defect')
    expect(apiMock.mock.calls[0]![0]).toBe('/api/v1/projects/p1/defects/d1/occurrences')
    expect(apiMock.mock.calls[0]![1]).toMatchObject({ params: { scope: 'runs' } })
    const w2 = await mountSurface('suggestion')
    expect(apiMock.mock.calls[0]![0]).toBe('/api/v1/projects/p1/triage/queue/sg1/occurrences')
    expect(apiMock.mock.calls[0]![1]).toMatchObject({ params: { scope: 'runs' } })
    w2.unmount()
  })

  it('the grammar fingerprint is IDENTICAL: toggle, groups, rows, chips, testids', async () => {
    const wd = await mountSurface('defect')
    const fpDefect = grammarFingerprint(wd)
    const ws = await mountSurface('suggestion')
    const fpSuggestion = grammarFingerprint(ws)
    expect(fpSuggestion).toBe(fpDefect)
    // and the fingerprint actually pinned the anatomy (never vacuous)
    expect(fpDefect).toContain('By test run')
    expect(fpDefect).toContain('By test name')
    expect(fpDefect).toContain('count:1 of 412 failed <subject>')
    expect(fpDefect).toContain('match:true:r-match,matched')
    expect(fpDefect).toContain('runs-chip-passed=Passed1')
    wd.unmount()
    ws.unmount()
  })

  it('the grouping preference is SHARED: a pick on the suggestion restores on the defect', async () => {
    const ws = await mountSurface('suggestion')
    await byTid(ws, 'runs-groupby-tests').trigger('click')
    expect(sessionStorage.getItem('tor.defects.runsGroupBy')).toBe('tests')
    ws.unmount()
    const wd = await mountSurface('defect')
    expect(byTid(wd, 'runs-groupby-tests').attributes('aria-checked')).toBe('true')
    expect(byTid(wd, 'runs-case-case-1').exists()).toBe(true)
    wd.unmount()
  })

  it('the subject noun rides the copy: the count sentence names its subject honestly', async () => {
    const wd = await mountSurface('defect')
    expect(byTid(wd, `runs-count-${RUN_B}`).attributes('title')).toBe('1 of 412 failed with this defect')
    wd.unmount()
    const ws = await mountSurface('suggestion')
    expect(byTid(ws, `runs-count-${RUN_B}`).attributes('title')).toBe('1 of 412 failed matching this suggestion')
    ws.unmount()
  })

  it('the retry law renders identically: the attempt list carries per-attempt match flags', async () => {
    for (const kind of ['defect', 'suggestion'] as const) {
      const w = await mountSurface(kind)
      await byTid(w, 'runs-retry-res_b1matched0000000000000000').trigger('click')
      await flushPromises()
      const att = byTid(w, 'runs-attempts-res_b1matched0000000000000000')
      expect(att.exists()).toBe(true)
      expect(att.text()).toContain('attempt 1')
      expect(att.text()).toContain('latest')
      expect(att.text()).toContain('match')
      w.unmount()
    }
  })
})

/** the mute's case-history adapter: HistoryItem rows folded into the
 *  shared grammar — failures carry the bell-off muted chip, the match
 *  chips hide, the same toggle mounts */
function historyItem(over: Record<string, unknown>) {
  return {
    id: 'res_m1failed0000000000000000',
    caseId: 'case-9',
    stableKey: 'sk',
    status: 'failed',
    fullName: 'tests.MutedTests.test_slow_banner',
    message: 'banner never settles',
    duration: 250,
    startMs: now - 5_000,
    stopMs: now - 4_000,
    createdAt: now - 5_000,
    retryOf: undefined,
    isLatest: true,
    flaky: false,
    flakyHint: false,
    testrun: {
      id: RUN_B,
      title: 'Python demo suite #31',
      lifecycle: 'finished',
      createdAt: now - 10_000,
      properties: { env: 'prod' },
    },
    ...over,
  }
}

describe('the mute mounts the same family through the case history', () => {
  it('renders the shared grammar: groups, toggle, rows; failures carry the muted chip, match chips hide', async () => {
    const w = await mountSurface('mute', {
      data: [
        historyItem({}),
        historyItem({
          id: 'res_m2passed00000000000000000',
          status: 'passed',
          message: '',
          isLatest: true,
          startMs: now - 60_000,
          createdAt: now - 60_000,
          testrun: {
            id: RUN_A,
            title: 'Python demo suite #25',
            lifecycle: 'finished',
            createdAt: now - 300_000,
            properties: {},
          },
        }),
      ],
    })
    // the feed rode the query plane's case history
    expect(apiMock.mock.calls[0]![0]).toBe('/api/v1/projects/p1/testcases/case-9/results')
    // the same surface anatomy
    expect(byTid(w, 'runs-groupby-runs').exists()).toBe(true)
    expect(byTid(w, `runs-group-${RUN_B}`).exists()).toBe(true)
    expect(byTid(w, 'runs-row-res_m1failed0000000000000000').exists()).toBe(true)
    // the failure carries the bell-off MUTED chip, not a match chip
    const muted = byTid(w, 'runs-match-res_m1failed0000000000000000')
    expect(muted.classes()).toContain('muted')
    expect(muted.text()).toContain('muted')
    // the passed row keeps the passed chip (a status fact)
    expect(byTid(w, 'runs-match-res_m2passed00000000000000000').classes()).toContain('passed')
    // the match dimension hides for a mute (its dimension IS the mute)
    expect(byTid(w, 'runs-chip-match').exists()).toBe(false)
    expect(byTid(w, 'runs-chip-nomatch').exists()).toBe(false)
    // the count sentence names the mute honestly
    expect(byTid(w, `runs-count-${RUN_B}`).attributes('title')).toContain('failed in the muted case')
    w.unmount()
  })
})
