/**
 * The case view's master-detail (openspec fix-case-view task 3): the
 * left list (server-paged, the case-filter pills over the RSQL
 * grammar, the flat/hierarchy toggle), the ?case= selection, and the
 * split with the detail panel on wide screens (narrow navigates to the
 * standalone route instead).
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
// spec's own pattern) and keep the assertions on the DOM around it
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup() {
      return () => h('div', { class: 'chart-stub', 'data-testid': 'case-overview-donut' })
    },
  })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme: () => ({ chartTheme: ref('tor-light') }), CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' } } }
})

const { routeState, replaceMock, pushMock } = vi.hoisted(() => ({
  routeState: {
    params: { project: 'p1' } as Record<string, string>,
    query: {} as Record<string, string>,
  },
  replaceMock: vi.fn(),
  pushMock: vi.fn(),
}))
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
  const call = [...apiMock.mock.calls].reverse().find((c) => String(c[0]).includes('/testcases?') || String(c[0]).endsWith('/testcases'))
  return (call?.[1] as { params?: { filter?: string } } | undefined)?.params?.filter
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  routeState.query = {}
  routeState.params = { project: 'p1' }
  replaceMock.mockClear()
  pushMock.mockClear()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('the left list', () => {
  it('renders the fetch-all walk: pages append, the Load-more button is dead', async () => {
    // THE WALK (add-web-scale): page 1 lands, the cursor pulls page 2,
    // rows append — the scrollbar is the interface, no button anywhere
    apiMock.mockImplementation((url: string, opts?: { params?: { after?: string } }) => {
      if (/\/testcases(\?|$)/.test(String(url))) {
        const after = opts?.params?.after
        if (!after)
          return Promise.resolve({
            ...envelope([caseItem('c1', 'login'), caseItem('c2', 'logout', { muted: true })], 9_000),
            links: { next: '/api/v1/projects/p1/testcases?limit=1000&after=CUR1' },
          })
        return Promise.resolve(envelope([caseItem('c3', 'signup')], 9_000))
      }
      return Promise.resolve({ data: [], page: { total: 0 } })
    })
    const w = mount(CasesView)
    await flushPromises()
    expect(w.find('[data-testid="cases-list"]').exists()).toBe(true)
    // the walk appended page 2's row
    expect(w.findAll('[data-case-row]')).toHaveLength(3)
    // the meta line carries the honest N-of-M while pages land, the
    // plain total once the walk is done (2+1 < 9000 here, but the mock's
    // page 2 carries no cursor — a dead cursor ends the walk)
    expect(w.find('[data-testid="cases-load-more"]').exists()).toBe(false)
    const rows = w.findAll('[data-case-row]')
    expect(rows[0].attributes('title')).toContain('login')
    // the muted badge rides the row
    expect(w.find('.row-badge').text()).toBe('muted')
    w.unmount()
  })

  it('the pills are structured terms ANDed onto the base filter (fix 6)', async () => {
    routeApi(/\/testcases$/, envelope([]))
    const w = mount(CasesView)
    await flushPromises()
    await w.find('[data-testid="pill-failing"]').trigger('click')
    await flushPromises()
    // the pill writes ITS OWN query key — ?filter= is never touched
    const q = replaceMock.mock.calls.at(-1)![0].query
    expect(q.failing).toBe('1')
    expect(q.filter).toBeUndefined()
    w.unmount()

    // the FETCH composes: base filter + pill terms ANDed, parens intact
    routeState.query = { failing: '1' }
    const w2 = mount(CasesView)
    await flushPromises()
    expect(fetchedFilter()).toBe('current_status=in=(failed,broken)')
    w2.unmount()

    // the review's repro: base + failing, add flaky, DROP failing — the
    // composed filter must stay valid RSQL with the base intact
    routeState.query = { filter: 'name==Login', failing: '1' }
    const w3 = mount(CasesView)
    await flushPromises()
    expect(fetchedFilter()).toBe('(name==Login);current_status=in=(failed,broken)')
    w3.unmount()

    // the review's repro sequence: add flaky, then DROP failing — the
    // base filter stays intact and the RSQL stays valid (no '();' dust)
    routeState.query = { filter: 'name==Login', failing: '1', flaky: '1' }
    const w4 = mount(CasesView)
    await flushPromises()
    expect(fetchedFilter()).toBe('(name==Login);current_status=in=(failed,broken);flaky==true')
    w4.unmount()
    routeState.query = { filter: 'name==Login', flaky: '1' }
    const w5 = mount(CasesView)
    await flushPromises()
    expect(fetchedFilter()).toBe('(name==Login);flaky==true')
    w5.unmount()

    // a typed OR chain in the base survives the composition untouched
    routeState.query = { filter: 'name==Login or name==Checkout', muted: '1' }
    const w6 = mount(CasesView)
    await flushPromises()
    expect(fetchedFilter()).toBe('(name==Login or name==Checkout);muted==true')
    w6.unmount()
  })

  it('parameterized cases sharing a fullName ALL render (fix 7: no dropped twins)', async () => {
    routeApi(
      /\/testcases$/,
      envelope([
        caseItem('c1', 'login', { fullName: 'com.shop.LoginTest.canLogin' }),
        caseItem('c2', 'login', { fullName: 'com.shop.LoginTest.canLogin', stableKey: 'sk-c2' }),
        caseItem('c3', 'login', { fullName: 'com.shop.LoginTest.canLogin', stableKey: 'sk-c3' }),
      ]),
    )
    routeState.query = { view: 'tree' }
    const w = mount(CasesView)
    await flushPromises()
    const rows = w.findAll('[data-case-row]')
    // THREE case rows under the shared node — one leaf slot would have
    // dropped two of them
    expect(rows.map((r) => r.attributes('data-case-row'))).toEqual(['c1', 'c2', 'c3'])
    w.unmount()
  })

  it('the hierarchy view groups by the package path (P1-7: leaves keep flat mode\'s label)', async () => {
    routeApi(
      /\/testcases$/,
      envelope([
        caseItem('c1', 'login'),
        caseItem('c2', 'logout'),
        // a dotted NAME is the host's own label, never a path: no bogus
        // groups may grow from its dots
        caseItem('c4', 'v1.2 renders ok', { fullName: '' }),
        caseItem('c3', 'edge', { fullName: 'com.other.Edge' }),
      ]),
    )
    routeState.query = { view: 'tree' }
    const w = mount(CasesView)
    await flushPromises()
    const tree = w.find('[data-testid="cases-tree"]')
    expect(tree.exists()).toBe(true)
    // single-child chains collapse: com.example.Suite is ONE group
    const groups = w.findAll('.crow.group')
    expect(groups.map((g) => g.text())).toEqual(['com', 'example.Suite'])
    // the leaf keeps FLAT MODE'S LABEL SOURCE: its own name (edge),
    // the mono subtitle carrying the full identity — never the path's
    // last segment (the old 'other.Edge')
    const edge = w.find('[data-case-row="c3"]')
    expect(edge.text()).toContain('edge')
    expect(edge.find('.crow-sub').text()).toBe('com.other.Edge')
    expect(edge.attributes('title')).toBe('com.other.Edge')
    // the dotted label rides as ONE segment — no groups from its dots
    expect(tree.text()).toContain('v1.2 renders ok')
    expect(w.findAll('[data-case-row]')).toHaveLength(4)
    // folding com hides every leaf under it (all the path cases share
    // the root; the dotted-label case rides at the top level)
    await groups[0].trigger('click')
    expect(w.findAll('[data-case-row]').length).toBe(1)
    w.unmount()
  })
})

describe('the selection', () => {
  it('wide: ?case= opens the detail panel in the split (replace)', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    await w.find('[data-case-row="c1"]').trigger('click')
    expect(replaceMock).toHaveBeenCalled()
    expect(replaceMock.mock.calls.at(-1)![0].query.case).toBe('c1')
    expect(pushMock).not.toHaveBeenCalled()
    w.unmount()
  })

  it('the selected row wears the one-style activation law', async () => {
    routeState.query = { case: 'c1' }
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login'), caseItem('c2', 'logout')]))
    const w = mount(CasesView)
    await flushPromises()
    const sel = w.find('[data-case-row="c1"]')
    expect(sel.classes()).toContain('tor-row-on')
    // the accent is the row's own status hue (the tree-selection law)
    expect(sel.attributes('style')).toContain('--tor-row-accent')
    w.unmount()
  })
})

describe('fix-codeql-spa-sweep M3 — CasesView patchQuery omits prototype-chain keys', () => {
  it('a patch keeps legitimate query keys verbatim and drops constructor/prototype', async () => {
    routeState.query = JSON.parse('{"status":"failed","constructor":"x","prototype":"y"}')
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    await w.find('[data-case-row="c1"]').trigger('click')
    expect(replaceMock).toHaveBeenCalled()
    const q = replaceMock.mock.calls.at(-1)![0].query as Record<string, string>
    expect(q.case).toBe('c1')
    expect(q.status).toBe('failed')
    expect(Object.hasOwn(q, 'constructor')).toBe(false)
    expect(Object.hasOwn(q, 'prototype')).toBe(false)
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })
})

// openspec fix-touch-rest, R7 (C8): an unmounted row counts at the height it
// has under the reader's pointer, so the list's length holds as rows mount
describe('Test cases, the window\'s estimate follows the pointer', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    delete (document.documentElement as { clientHeight?: number }).clientHeight
  })

  it.each([
    { pointer: 'coarse', row: 45 },
    { pointer: 'fine', row: 44 },
  ])('a $pointer pointer: the spacer counts each unmeasured row at $row', async ({ pointer, row }) => {
    // jsdom lays nothing out: a viewport of 720 lets the window bound the
    // rows, and each row stays unmeasured (its offsetHeight reads 0)
    Object.defineProperty(document.documentElement, 'clientHeight', { value: 720, configurable: true })
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query === '(pointer: coarse)' && pointer === 'coarse',
      addEventListener: () => {},
      removeEventListener: () => {},
    }))
    const ROWS = 100
    routeApi(/\/testcases$/, envelope(Array.from({ length: ROWS }, (_, i) => caseItem(`c${i}`, `case ${i}`))))
    const w = mount(CasesView)
    await flushPromises()
    const list = w.find('[data-testid="cases-list"]')
    expect(list.attributes('data-loaded'), 'the whole list is loaded').toBe(String(ROWS))
    const end = Number(list.attributes('data-vend'))
    expect(end, 'more rows than the window').toBeGreaterThan(0)
    expect(end, 'more rows than the window').toBeLessThan(ROWS)
    const below = list.findAll('.vpad')[1]!
    expect((below.element as HTMLElement).style.height).toBe(`${(ROWS - end) * row}px`)
    w.unmount()
  })
})
