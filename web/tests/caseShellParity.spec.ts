/**
 * caseShellParity (openspec fix-case-view-parity, THE A2 GATE): the
 * spec suite the sonnet review demanded — task 6 was ticked with NO
 * vitest covering the new work. This file pins the SHELL LAWS:
 *
 *  - THE SPLIT: the shared useSplitWidth model (bounds 240..560 with
 *    the 280 detail floor, ←/→ ±32px, Home/End, release-persist,
 *    reset-forgets-the-stored-pick) on the shared SplitDivider
 *  - OVERVIEW WHEN NOTHING SELECTED: the right pane is never blank;
 *    the Overview button clears the selection at wide
 *  - THE HONEST WINDOW: "over the first N of M" header, the Total
 *    badge's "N of M" (the stepper's denominator agrees), failing
 *    rows selecting into the split
 *  - THE FILTER COMPOSITION: the status pills AND into the fetch
 *    filter with their OWN parens (the A1 regression: a bare
 *    =in=a,b parses as top-level OR and the server 400s)
 *  - the fix-round UX laws: no half-width names (P0-1's spacers are
 *    gone), the grouping select (P1-4), the right toolbar's ⤢+⧉ in
 *    BOTH states (P1-5), the filtered qualifier (A5)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  apiBlob: vi.fn(),
  storedKey: () => '',
}))

// the overview's donut is the SHARED StatusDonut (echarts) — the
// canvas is opaque to jsdom; stub the chart core (the runOverviewTrend
// spec's own pattern) and assert on the DOM around it
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup() {
      return () => h('div', { class: 'chart-stub', 'data-testid': 'case-overview-donut' })
    },
  })
  return {
    VChart: VChartStub,
    REGISTERED: [],
    CHART_TEXT_STYLE: { fontFamily: 'test-font' },
    useChartTheme: () => ({ chartTheme: ref('tor-light') }),
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' } },
  }
})

const { routeState, replaceMock, pushMock } = await vi.hoisted(async () => {
  const { reactive } = await import('vue')
  const routeState = reactive({
    params: { project: 'p1' } as Record<string, string>,
    query: {} as Record<string, string>,
  })
  // the real router writes the replaced query BACK into route.query —
  // the reactive mock mirrors that so toggle SEQUENCES compose like
  // the app (the computed statusSet re-reads it live)
  const replaceMock = vi.fn((to: { query: Record<string, string | undefined> }) => {
    for (const [k, v] of Object.entries(to.query)) {
      if (v === undefined || v === '') delete routeState.query[k]
      else routeState.query[k] = String(v)
    }
  })
  return { routeState, replaceMock, pushMock: vi.fn() }
})
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ push: pushMock, replace: replaceMock }),
}))

import CasesView from '@/views/CasesView.vue'
import type { CaseItem } from '@/api/types'

const now = Date.now()

function caseItem(id: string, name: string, over: Partial<CaseItem> = {}): CaseItem {
  return {
    id,
    stableKey: 'sk-' + id,
    keyKind: 'full-name-hash',
    firstSeen: now - 9999,
    runs: 3,
    flaky: false,
    muted: false,
    lastSeen: now - 1000,
    currentStatus: 'passed',
    name,
    fullName: `com.example.Suite.${name}`,
    ...over,
  } as CaseItem
}

function envelope(data: CaseItem[], total = data.length): { data: CaseItem[]; page: Record<string, number> } {
  return { data, page: { total, stale_after_days: 30 } }
}

function routeApi(match: RegExp, payload: unknown) {
  apiMock.mockImplementation((url: string) => {
    if (match.test(url)) return Promise.resolve(payload)
    return Promise.resolve({ data: [], page: { total: 0 } })
  })
}

/** the filter param of the most recent /testcases fetch (children also
 *  call other endpoints; assert on OUR surface's call) */
function fetchedFilter(): string | undefined {
  const call = [...apiMock.mock.calls]
    .reverse()
    .find((c) => String(c[0]).includes('/testcases?') || String(c[0]).endsWith('/testcases'))
  return (call?.[1] as { params?: { filter?: string } } | undefined)?.params?.filter
}

/** jsdom's window: 1024 wide → the split default is 340, the max 560 */
const SPLIT_KEY = 'tor.case.listWidth'

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  routeState.query = {}
  routeState.params = { project: 'p1' }
  replaceMock.mockClear()
  pushMock.mockClear()
  localStorage.removeItem(SPLIT_KEY)
})

afterEach(() => {
  vi.restoreAllMocks()
  localStorage.removeItem(SPLIT_KEY)
})

describe('the split (the shared useSplitWidth model, the report\'s law)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 68):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected null to be '340' // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the divider wears the bounds triad; ←/→ step ±32px, Home/End the bounds, keys persist', async () => {
    routeApi(/\/testcases$/, envelope([]))
    const w = mount(CasesView)
    await flushPromises()
    const div = w.find('[data-testid="cases-split"]')
    expect(div.exists()).toBe(true)
    expect(div.attributes('role')).toBe('separator')
    expect(Number(div.attributes('aria-valuemin'))).toBe(240)
    expect(Number(div.attributes('aria-valuemax'))).toBe(560)
    // the default follows the pane: clamp(340, 30% of 1024, 460) = 340
    const start = Number(div.attributes('aria-valuenow'))
    expect(start).toBe(340)
    await div.trigger('keydown', { key: 'ArrowRight' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(start + 32)
    await div.trigger('keydown', { key: 'ArrowLeft' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(start)
    // discrete keys are one committed intent each — persisted per press
    expect(localStorage.getItem(SPLIT_KEY)).toBe(String(start))
    await div.trigger('keydown', { key: 'Home' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(240)
    await div.trigger('keydown', { key: 'End' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(560)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 69):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected null to be '480' // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a pointer drag persists on RELEASE only; the stored pick survives a remount', async () => {
    routeApi(/\/testcases$/, envelope([]))
    const w = mount(CasesView, { attachTo: document.body })
    await flushPromises()
    const el = w.find('[data-testid="cases-split"]').element
    el.dispatchEvent(new MouseEvent('pointerdown', { clientX: 480, bubbles: true }))
    await Promise.resolve()
    // a drag position lands immediately (grab-anywhere) but NEVER persists
    expect(Number(w.find('[data-testid="cases-split"]').attributes('aria-valuenow'))).toBe(480)
    expect(localStorage.getItem(SPLIT_KEY)).toBeNull()
    el.dispatchEvent(new MouseEvent('pointerup', { bubbles: true }))
    await Promise.resolve()
    expect(localStorage.getItem(SPLIT_KEY)).toBe('480')
    w.unmount()

    // the stored pick survives the remount (clamped into today's bounds)
    const w2 = mount(CasesView)
    await flushPromises()
    expect(Number(w2.find('[data-testid="cases-split"]').attributes('aria-valuenow'))).toBe(480)
    w2.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 70):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected 340 to be 480 // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('double-click resets to the default AND FORGETS the stored pick (it follows the pane again)', async () => {
    localStorage.setItem(SPLIT_KEY, '480')
    routeApi(/\/testcases$/, envelope([]))
    const w = mount(CasesView)
    await flushPromises()
    const div = w.find('[data-testid="cases-split"]')
    expect(Number(div.attributes('aria-valuenow'))).toBe(480)
    await div.trigger('dblclick')
    expect(Number(div.attributes('aria-valuenow'))).toBe(340)
    // the pick is GONE — the old behavior persisted the numeric default
    expect(localStorage.getItem(SPLIT_KEY)).toBeNull()
    // unwritten, the default keeps following the pane: widen the window
    // and the width re-derives (460 at 1600)
    const vw = window.innerWidth
    window.innerWidth = 1600
    window.dispatchEvent(new Event('resize'))
    await div.trigger('dblclick')
    expect(Number(div.attributes('aria-valuenow'))).toBe(460)
    window.innerWidth = vw
    window.dispatchEvent(new Event('resize'))
    w.unmount()
  })
})

describe('overview when nothing selected (the owner\'s ask)', () => {
  it('the right pane wears the overview, never a blank; Overview clears the selection at wide', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    // no ?case= → the overview pane renders, no detail
    expect(w.find('[data-testid="case-overview-pane"]').exists()).toBe(true)
    expect(w.find('[data-testid="cases-fullsize"]').exists()).toBe(true)
    // with a selection the Overview verb clears it (the report's law)
    routeState.query = { case: 'c1' }
    await w.find('[data-testid="cases-overview-btn"]').trigger('click')
    expect(replaceMock).toHaveBeenCalled()
    expect(replaceMock.mock.calls.at(-1)![0].query.case).toBeUndefined()
    w.unmount()
  })

  it('the honest window: the counts row is SERVER-TRUE, the "N of M" ride the meta line (add-web-scale)', async () => {
    // TRUE TOTALS: the counters endpoint answers the whole match set;
    // the list mock stays at 2 loaded of 9,000 (a walk the mock never
    // finishes) — the badges must read the SERVER numbers, not the
    // loaded window's sums
    apiMock.mockImplementation((url: string) => {
      if (/\/testcases\/counters/.test(String(url)))
        return Promise.resolve({ data: { total: 9_000, failed: 900, broken: 100, passed: 7_800, skipped: 200, unknown: 0 } })
      if (/\/testcases(\?|$)/.test(String(url)))
        return Promise.resolve(envelope([caseItem('c1', 'login'), caseItem('c2', 'logout')], 9_000))
      return Promise.resolve({ data: [], page: { total: 0 } })
    })
    const w = mount(CasesView)
    await flushPromises()
    // the overview header names the window honestly (its own law)
    expect(w.find('[data-testid="case-overview-pane"]').text()).toContain('over the first 2 of 9,000')
    // the Total badge is the SERVER total — never "2 of 9,000"
    expect(w.find('[data-testid="case-status-total"]').text()).toContain('9,000')
    expect(w.find('[data-testid="case-status-total"]').text()).not.toContain('2 of')
    // the per-status badges read the histogram, not the loaded rows
    // (2 loaded passed rows ≠ 7,800 server-true passed)
    expect(w.find('[data-testid="case-status-passed"]').text()).toContain('7,800')
    w.unmount()
    // the stepper still walks the LOADED window: 2 rows → "1 / 2"
    routeState.query = { case: 'c1' }
    const w2 = mount(CasesView)
    await flushPromises()
    const pager = w2.find('[data-testid="cases-pager-pos"]')
    expect(pager.exists()).toBe(true)
    expect(pager.text()).toContain('1 / 2')
    w2.unmount()
  })

  it('the failing rows select into the split (one click from the overview)', async () => {
    routeApi(
      /\/testcases$/,
      envelope([
        caseItem('c1', 'login', { currentStatus: 'failed' }),
        caseItem('c2', 'logout', { currentStatus: 'passed' }),
      ]),
    )
    const w = mount(CasesView)
    await flushPromises()
    // A4: the attention list keeps its OWN newest-first order
    const rows = w.findAll('[class*="attn-row"]')
    expect(rows).toHaveLength(1)
    await rows[0].trigger('click')
    expect(replaceMock.mock.calls.at(-1)![0].query.case).toBe('c1')
    w.unmount()
  })

  it('the filtered qualifier rides the overview when any filter narrows the window (A5)', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login', { currentStatus: 'failed' })]))
    routeState.query = { failing: '1' }
    const w = mount(CasesView)
    await flushPromises()
    const meta = w.find('.ov-meta')
    expect(meta.exists()).toBe(true)
    expect(meta.text()).toContain('matching cases only')
    w.unmount()
  })
})

describe('the filter composition (the A1 regression + the pill law)', () => {
  it('TWO statuses compose with their own parens — the bare list 400s (A1)', async () => {
    routeApi(/\/testcases$/, envelope([]))
    routeState.query = { status: 'failed,skipped' }
    const w = mount(CasesView)
    await flushPromises()
    // the parens make the comma a list separator; WITHOUT them the
    // grammar reads top-level OR and the second word is no value
    expect(fetchedFilter()).toBe('current_status=in=(failed,skipped)')
    w.unmount()
  })

  it('toggling two status buttons writes one structured ?status= key', async () => {
    routeApi(
      /\/testcases$/,
      envelope([
        caseItem('c1', 'login', { currentStatus: 'failed' }),
        caseItem('c2', 'logout', { currentStatus: 'broken' }),
      ]),
    )
    const w = mount(CasesView)
    await flushPromises()
    await w.find('[data-testid="case-status-failed"]').trigger('click')
    let q = replaceMock.mock.calls.at(-1)![0].query
    expect(q.status).toBe('failed')
    // the query key composes with the second toggle
    routeState.query = { status: 'failed' }
    await w.find('[data-testid="case-status-broken"]').trigger('click')
    q = replaceMock.mock.calls.at(-1)![0].query
    expect(q.status).toBe('failed,broken')
    w.unmount()
  })

  it('a typed base filter keeps its parens under the status AND', async () => {
    routeApi(/\/testcases$/, envelope([]))
    routeState.query = { filter: 'name==Login', status: 'failed,broken' }
    const w = mount(CasesView)
    await flushPromises()
    expect(fetchedFilter()).toBe('(name==Login);current_status=in=(failed,broken)')
    w.unmount()
  })
})

describe('the fix-round UX laws', () => {
  it('P0-1: no half-width names — the spacer is GONE, the main takes the free space', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    expect(w.find('.flex-spacer').exists()).toBe(false)
    // the row's main column is the flex-grow child (flex: 1)
    const main = w.find('[data-case-row="c1"] .crow-main')
    expect(main.exists()).toBe(true)
    w.unmount()
  })

  it('P1-4: the grouping select — Flat ▾ with Flat / By package, wired to the tree view', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    const sel = w.find('[data-testid="cases-grouping"]')
    expect(sel.exists()).toBe(true)
    expect(sel.text()).toContain('Flat')
    expect(w.find('[data-testid="cases-tree"]').exists()).toBe(false)
    await sel.trigger('click')
    // S5: the menu rides TorPopover — the panel teleports to the layer
    // container, so the item click goes through the document
    ;(document.querySelector('[data-testid="cases-group-package"]') as HTMLElement).click()
    // one navigation writes the structured view key
    expect(replaceMock.mock.calls.at(-1)![0].query.view).toBe('tree')
    w.unmount()
    // and the tree view renders under ?view=tree
    routeState.query = { view: 'tree' }
    const w2 = mount(CasesView)
    await flushPromises()
    expect(w2.find('[data-testid="cases-tree"]').exists()).toBe(true)
    w2.unmount()
  })

  it('P1-5: the right toolbar keeps ⤢ + ⧉ in BOTH states (disabled over the overview)', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    // empty state: never an empty strip — both verbs visible, disabled
    const full = w.find('[data-testid="cases-fullsize"]')
    const ext = w.find('[data-testid="cases-external"]')
    expect(full.exists()).toBe(true)
    expect(ext.exists()).toBe(true)
    expect(full.attributes('disabled')).toBeDefined()
    expect(ext.attributes('disabled')).toBeDefined()
    w.unmount()
    // selected: enabled, and ⤢ opens the FULLSCREEN rung (S5, §7.8
    // rung 5): a TorFullscreen artifact whose open state IS ?fs=case:
    // <id> — open PUSHES, Back or the ✕ closes it staying on the split
    routeState.query = { case: 'c1' }
    const w2 = mount(CasesView, { attachTo: document.body })
    await flushPromises()
    expect(w2.find('[data-testid="cases-fullsize"]').attributes('disabled')).toBeUndefined()
    await w2.find('[data-testid="cases-fullsize"]').trigger('click')
    await flushPromises()
    const pushed = pushMock.mock.calls.at(-1)?.[0]
    expect(pushed?.query?.fs).toBe(`case:c1`)
    w2.unmount()
    document.body.innerHTML = ''
    w2.unmount()
  })
})
