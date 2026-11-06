/**
 * report-v3 C5+C6 spec (openspec add-report-v3, tasks 5.C5 + 5.C6):
 *
 *   C5  ReportPane — the reusable one-run report pane extracted for
 *       compare surfaces: the controlled browsing state (every user
 *       action is a PATCH, never a local write), the server-side RSQL
 *       the tree API accepts, the per-case flat rows of item 8 (last
 *       attempt, full-ID subtitle, retry count), search over the flat
 *       set, the controlled selection, and the counterpart empty state
 *
 *   C6  Dual mode — the side-by-side pair of panes on the compare page:
 *       the chain toggle (caseId-LINKED selection while on, independent
 *       panes while off), shared grouping/filter/sort while linked,
 *       counterpart empty states for one-sided pairs, the pair pager,
 *       the Base/Current tabs below 1280px, and the page wiring (the
 *       ?mode= control, the strip's jump-to-diff, the #caseId channel
 *       shared with Diff mode)
 *
 * Plus the pure reportPane helpers (RSQL composition, the status-set
 * law, order params, the flat-case collapse, scroll ratios).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob(['x'])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {
    status: number
    code: string
    guidance?: string
    constructor(status: number, code: string, message: string, guidance?: string) {
      super(message)
      this.status = status
      this.code = code
      this.guidance = guidance
    }
  },
}))

// the pane's two heavy children are stubbed at module level: the tree
// sidebar's lazy level fetches and the detail's document machinery are
// covered by their own specs — here they are boundaries
vi.mock('@/components/report/ResultsTreeSidebar.vue', () => ({
  default: { name: 'ResultsTreeSidebar', template: '<div data-testid="tree-stub" />' },
}))
vi.mock('@/components/report/ComposedResultDetail.vue', () => ({
  default: {
    name: 'ComposedResultDetail',
    props: { project: String, testrunId: String, result: Object, offerFilterTags: Boolean, neighbors: Object },
    template: '<div data-testid="detail-stub" class="detail-stub">{{ result ? result.id : "?" }}</div>',
  },
}))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { CompareEnvelope, ComparePairW } from '@/components/report/compare/comparePage'
import DualReport from '@/components/report/compare/DualReport.vue'
import ReportPane from '@/components/report/compare/ReportPane.vue'
import {
  defaultBrowserState,
  flatCaseRows,
  matchesSearch,
  orderParamsOf,
  paneRsql,
  parseSearchTokens,
  scrollRatio,
  toggleStatusKeys,
} from '@/components/report/compare/reportPane'
import type { ResultItem, TestRunDetail } from '@/api/types'
const { api: apiFn } = await import('@/api/client')
const apiMock = vi.mocked(apiFn)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const { default: View } = await import('@/views/TestRunCompareView.vue')

const PROJECT = 'demo'
const CUR = 'r-cur'
const BASE = 'r-prev'
const now = Date.now()

// --- fixtures -------------------------------------------------------------------

const mkRun = (id: string, title: string): TestRunDetail => ({
  id,
  projectId: PROJECT,
  lifecycle: 'finished',
  verdict: 'passed',
  title,
  externalRef: 'nightly',
  createdAt: now - 60_000,
  startedAt: now - 60_000,
  resultSeq: 9,
  counters: { passed: 3, failed: 2, broken: 1, skipped: 0, unknown: 0, total: 6, flaky: 0 },
  properties: { branch: 'main' },
})

const side = (rid: string, status: string, duration: number) => ({ rid, status, duration })
const pair = (
  caseId: string,
  transition: ComparePairW['transition'],
  base: ReturnType<typeof side> | undefined,
  current: ReturnType<typeof side> | undefined,
): ComparePairW => ({ caseId, stableKey: `sk-${caseId}`, base, current, transition, changed: transition !== 'unchanged' })

const PAIRS: ComparePairW[] = [
  pair('case-nf', 'newly-failing', side('b-nf', 'passed', 400), side('c-nf', 'failed', 900)),
  pair('case-cc', 'content-changed', side('b-cc', 'passed', 500), side('c-cc', 'passed', 520)),
  pair('case-add', 'added', undefined, side('c-add', 'passed', 100)),
  pair('case-rem', 'removed', side('b-rem', 'skipped', 80), undefined),
  pair('case-uc1', 'unchanged', side('b-uc1', 'passed', 250), side('c-uc1', 'passed', 250)),
]
const DELTA = { newlyFailing: 1, fixed: 0, stillFailing: 0, contentChanged: 1, unchanged: 1, added: 1, removed: 1 }

const nameRow = (id: string, caseId: string, name: string, fullName: string, over: Partial<ResultItem> = {}): ResultItem => ({
  id,
  caseId,
  stableKey: `sk-${caseId}`,
  status: 'passed',
  duration: 10,
  startMs: 1,
  stopMs: 11,
  retryOf: '',
  isLatest: true,
  flaky: false,
  flakyHint: false,
  seq: 1,
  createdAt: 1,
  name,
  fullName,
  ...over,
})

const CUR_NAMES = PAIRS.filter((p) => p.current).map((p) => nameRow(p.current!.rid, p.caseId, `test ${p.caseId}`, `demo#${p.caseId}`))
const BASE_NAMES = PAIRS.filter((p) => p.base).map((p) => nameRow(p.base!.rid, p.caseId, `test ${p.caseId}`, `demo#${p.caseId}`))

// --- the api mock -----------------------------------------------------------------

interface MockOpts {
  params?: Record<string, string | number | (string | number)[] | undefined>
}

function mockApi(over: { flat?: ResultItem[] } = {}) {
  apiMock.mockReset()
  apiMock.mockImplementation(
    async (url: string | URL, opts?: MockOpts): Promise<unknown> => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      for (const [k, v] of Object.entries(opts?.params ?? {})) {
        if (v !== undefined) eff.searchParams.set(k, String(v))
      }
      const u = eff.toString()
      if (u.includes('/compare')) {
        const env: CompareEnvelope = {
          data: PAIRS,
          page: { limit: 200, total: PAIRS.length },
          links: { next: '' },
          delta: DELTA,
          base: { id: BASE, resolved: 'default', policy: 'branch' },
          current: { id: CUR },
        }
        return env
      }
      if (u.includes('/document')) {
        const rid = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
        return { id: rid, name: `test ${rid}`, status: 'passed', start: 0, stop: 0, duration: 1, labels: [], steps: [], error: {}, attachments: [] }
      }
      if (u.includes('/results')) {
        const rid = (u.match(/\/testruns\/([^/?]+)/) ?? [])[1] ?? CUR
        const data = over.flat ?? (rid === BASE ? BASE_NAMES : CUR_NAMES)
        return { data, page: { limit: 500, total: data.length } }
      }
      if (u.includes('search-index.json')) {
        return CUR_NAMES.map((r) => ({ id: r.id, labels: 'env:staging', fullName: r.fullName ?? '' }))
      }
      if (/\/testruns(\?|$)/.test(u.replace('http://x', ''))) {
        return { data: [mkRun(CUR, 'Nightly #142'), mkRun(BASE, 'Nightly #141')], page: { total: 2 }, links: {} }
      }
      const rid = (u.match(/\/testruns\/([^/?]+)/) ?? [])[1] ?? ''
      if (rid) return { data: rid === BASE ? mkRun(BASE, 'Nightly #141') : mkRun(CUR, 'Nightly #142') }
      return { data: {} }
    },
  )
}

async function mountView(path = `/projects/${PROJECT}/testruns/${CUR}/compare`) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

const paneAt = (w: VueWrapper, side: 'base' | 'current') => w.findAllComponents(ReportPane).find((p) => paneProps(p).side === side)

/** prop reads ride one typed accessor: the strict checker dislikes
 * string-keyed props() on untyped wrappers */
interface PanePropsOf {
  side: 'base' | 'current'
  testrunId: string
  run: TestRunDetail | null
  browser: ReturnType<typeof defaultBrowserState>
  selected: ResultItem | null
  counterpartNote: string
}
const paneProps = (p: VueWrapper): PanePropsOf => p.props() as unknown as PanePropsOf

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
  try {
    sessionStorage.clear()
    localStorage.removeItem('tor.compare-split')
  } catch {
    /* storage unavailable */
  }
})
afterEach(() => {
  document.body.innerHTML = ''
})

// --- the pure helpers ---------------------------------------------------------------

describe('reportPane helpers', () => {
  it('composes the server-side RSQL exactly when a part is active', () => {
    expect(paneRsql(defaultBrowserState())).toBe('')
    expect(paneRsql({ ...defaultBrowserState(), statuses: ['failed'] })).toBe('status==failed')
    expect(paneRsql({ ...defaultBrowserState(), statuses: ['broken', 'failed'] })).toBe('status=in=(failed,broken)')
    expect(paneRsql({ ...defaultBrowserState(), retryOnly: true })).toBe('retry==true')
    expect(paneRsql({ ...defaultBrowserState(), statuses: ['failed'], flakyOnly: true })).toBe('status==failed;flaky==true')
  })

  it('the status set is a SET: toggles compose, Total clears, writes canonicalize', () => {
    expect(toggleStatusKeys([], 'failed')).toEqual(['failed'])
    expect(toggleStatusKeys(['failed'], 'broken')).toEqual(['failed', 'broken'])
    expect(toggleStatusKeys(['failed', 'broken'], 'failed')).toEqual(['broken'])
    expect(toggleStatusKeys(['failed', 'broken'], '')).toEqual([])
  })

  it('order params chain the seq tiebreak only for start-based orders', () => {
    expect(orderParamsOf('start:asc')).toEqual(['start:asc', 'seq:asc'])
    expect(orderParamsOf('start:desc')).toEqual(['start:desc', 'seq:asc'])
    expect(orderParamsOf('name:asc')).toEqual(['name:asc'])
  })

  it('search: words over name/fullName, key:value tokens over labels', () => {
    const r = nameRow('r1', 'c1', 'Login flow', 'demo#auth#Login flow')
    const idx = new Map([['r1', { labels: 'env:staging severity:critical', fullName: 'demo#auth#Login flow' }]])
    expect(matchesSearch(r, parseSearchTokens('login'), idx)).toBe(true)
    expect(matchesSearch(r, parseSearchTokens('LOGIN'), idx)).toBe(true)
    expect(matchesSearch(r, parseSearchTokens('logout'), idx)).toBe(false)
    expect(matchesSearch(r, parseSearchTokens('env:staging'), idx)).toBe(true)
    expect(matchesSearch(r, parseSearchTokens('env:prod'), idx)).toBe(false)
    expect(parseSearchTokens('cart env:staging two:3')).toEqual({ words: ['cart'], tags: ['env:staging', 'two:3'] })
  })

  it('flat case rows collapse retries to the LAST attempt (start-time rule, seq tiebreak)', () => {
    const rows = flatCaseRows([
      nameRow('r1', 'c1', 'old', 'f-old', { startMs: 10, seq: 1 }),
      nameRow('r2', 'c1', 'new', 'f-new', { startMs: 20, seq: 2 }),
      nameRow('r3', 'c1', 'late-seq', 'f-late', { startMs: 20, seq: 3 }),
      nameRow('r4', 'c2', 'solo', 'f-solo'),
    ])
    expect(rows).toHaveLength(2)
    const c1 = rows.find((x) => x.result.caseId === 'c1')!
    expect(c1.result.id).toBe('r3') // equal starts break by ingest seq
    expect(c1.retries).toBe(2)
    expect(c1.subtitle).toBe('f-late')
    expect(rows.find((x) => x.result.caseId === 'c2')!.retries).toBe(0)
  })

  it('scroll ratios: proportional sync, null when nothing to scroll', () => {
    const tall = { scrollTop: 150, scrollHeight: 400, clientHeight: 100 } as unknown as HTMLElement
    expect(scrollRatio(tall)).toBe(0.5)
    expect(scrollRatio({ scrollTop: 0, scrollHeight: 100, clientHeight: 100 } as unknown as HTMLElement)).toBeNull()
    expect(scrollRatio(null)).toBeNull()
  })
})

// --- C5: the ReportPane ----------------------------------------------------------------

describe('ReportPane (C5)', () => {
  const mountPane = (over: { side?: 'base' | 'current'; selected?: ResultItem | null; counterpartNote?: string; browser?: Partial<ReturnType<typeof defaultBrowserState>> } = {}) =>
    mount(ReportPane, {
      props: {
        project: PROJECT,
        testrunId: BASE,
        side: over.side ?? 'base',
        run: mkRun(BASE, 'Nightly #141'),
        browser: { ...defaultBrowserState(), ...over.browser },
        selected: over.selected ?? null,
        counterpartNote: over.counterpartNote ?? '',
      },
      attachTo: document.body,
    })

  /** the pane is CONTROLLED: a test host echoes every emitted patch back
 * into the browser prop, exactly like DualReport does in production */
  const echoBrowser = async (w: VueWrapper) => {
    const patches = (w.emitted('update:browser') ?? []) as unknown as [Partial<ReturnType<typeof defaultBrowserState>>][]
    const state = patches.reduce((acc, [p]) => ({ ...acc, ...p }), defaultBrowserState())
    await (w as unknown as { setProps: (props: { browser?: ReturnType<typeof defaultBrowserState> }) => Promise<void> }).setProps({ browser: state })
  }

  const setPaneProps = (w: VueWrapper, p: Record<string, unknown>) =>
    (w as unknown as { setProps: (props: Record<string, unknown>) => Promise<void> }).setProps(p)
  const settle = async () => {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
  }
  const flatCalls = () => apiMock.mock.calls.filter(([u]) => String(u).includes('/results')) as unknown as [string | URL, { params?: Record<string, unknown> } | undefined][]

  it('renders the run header (side chip, title, verdict) and the select-a-test state', () => {
    const w = mountPane()
    expect(w.find('[data-testid="report-pane"]').attributes('data-side')).toBe('base')
    expect(w.find('.rpn-side').text()).toBe('Base')
    expect(w.find('.rpn-title').text()).toBe('Nightly #141')
    expect(w.find('[data-testid="pane-empty-base"]').exists()).toBe(true)
  })

  it('is CONTROLLED: status, quick and sort actions emit patches, never local writes', async () => {
    const w = mountPane()
    await w.find('[data-testid="pane-status-failed-base"]').trigger('click')
    await w.find('[data-testid="pane-quick-retry-base"]').trigger('click')
    await w.find('[data-testid="pane-order-base"]').trigger('click')
    await w.findAll('[data-testid^="pane-order-base-"]').find((b) => b.attributes('data-testid') === 'pane-order-base-duration:desc')!.trigger('click')
    const patches = w.emitted('update:browser') as unknown as { statuses: string[] }[][]
    expect(patches!.map((p) => p[0])).toEqual([
      { statuses: ['failed'] },
      { retryOnly: true },
      { order: 'duration:desc' },
    ])
  })

  it('search flips to the flat per-case list and a row click emits select', async () => {
    const flat = [
      nameRow('b-uc1', 'case-uc1', 'test case-uc1', 'demo#case-uc1'),
      nameRow('b-rem', 'case-rem', 'test case-rem', 'demo#case-rem'),
    ]
    mockApi({ flat })
    const w = mountPane()
    expect(w.find('[data-testid="tree-stub"]').isVisible()).toBe(true)
    await w.find('[data-testid="pane-search-base"]').setValue('case')
    await echoBrowser(w)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // the flat fetch rode the pane's own run id
    const resultsCall = apiMock.mock.calls.find(([u]) => String(u).includes('/results') && !String(u).includes('document'))!
    expect(String(resultsCall[0])).toContain(BASE)
    expect(w.findAll('.rpn-flat li').length).toBe(2)
    await w.findAll('.rpn-flat li')[0]!.find('[data-testid^="tree-node-"]').trigger('click')
    expect((w.emitted('select')![0]![0] as ResultItem).id).toBe('b-uc1')
  })

  it('the flat list narrows by the search words and reports the honest empty state', async () => {
    const flat = [
      nameRow('b-uc1', 'case-uc1', 'Login flow', 'demo#case-uc1'),
      nameRow('b-rem', 'case-rem', 'Cart total', 'demo#case-rem'),
    ]
    mockApi({ flat })
    const w = mountPane()
    await w.find('[data-testid="pane-search-base"]').setValue('cart')
    await echoBrowser(w)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(w.findAll('.rpn-flat li').length).toBe(1)
    await w.find('[data-testid="pane-search-base"]').setValue('nothing-matches-this')
    await echoBrowser(w)
    await flushPromises()
    expect(w.find('[data-testid="pane-flat-empty-base"]').exists()).toBe(true)
  })

  it('renders the CONTROLLED selection in the detail column', () => {
    const w = mountPane({ selected: nameRow('b-uc1', 'case-uc1', 'test case-uc1', 'demo#case-uc1') })
    const detail = w.findComponent({ name: 'ComposedResultDetail' })
    expect(detail.exists()).toBe(true)
    const dprops = detail.props() as unknown as { result: { id: string }; testrunId: string }
    expect(dprops.result.id).toBe('b-uc1')
    expect(dprops.testrunId).toBe(BASE)
  })

  it('the counterpart empty state wins over select-a-test for one-sided pairs', () => {
    const w = mountPane({ counterpartNote: 'This case has no result in the base run: it lives on the current side only.' })
    expect(w.find('[data-testid="pane-counterpart-base"]').exists()).toBe(true)
    expect(w.find('[data-testid="pane-counterpart-base"]').text()).toContain('Not in this run')
    expect(w.findComponent({ name: 'ComposedResultDetail' }).exists()).toBe(false)
  })

  it('a STALE flat fetch loses: the run switch bumps the guards and refetches', async () => {
    let releaseA: (v: unknown) => void = () => {}
    const gateA = new Promise<unknown>((r) => {
      releaseA = r
    })
    let phase = 'A'
    apiMock.mockImplementation(async (url: string | URL): Promise<unknown> => {
      const u = String(url)
      if (u.includes('search-index.json')) return []
      if (u.includes('/results')) {
        if (phase === 'A') {
          await gateA // the OLD run's fetch hangs until released
          return { data: [nameRow('a-stale', 'case-a', 'STALE ROW', 'demo#case-a')], page: { limit: 500, total: 1 } }
        }
        return { data: [nameRow('c2-1', 'case-c2', 'Fresh row', 'demo#case-c2')], page: { limit: 500, total: 1 } }
      }
      return { data: {} }
    })
    const w = mountPane()
    await w.find('[data-testid="pane-search-base"]').setValue('row')
    await echoBrowser(w)
    await flushPromises() // A's fetch is in flight (gated)
    phase = 'B'
    await setPaneProps(w, { testrunId: 'r-other' })
    await settle()
    // flat mode stayed ON through the switch: the refetch fired for the
    // NEW run id and landed
    expect(w.findAll('.rpn-flat li').length).toBe(1)
    expect(w.find('.rpn-flat').text()).toContain('Fresh row')
    expect(flatCalls().some(([u]) => String(u).includes('r-other'))).toBe(true)
    releaseA(null) // the old run's response finally arrives
    await settle()
    // its stale write is discarded — the new run's rows stand
    expect(w.findAll('.rpn-flat li').length).toBe(1)
    expect(w.find('.rpn-flat').text()).toContain('Fresh row')
    expect(w.find('.rpn-flat').text()).not.toContain('STALE')
  })

  it('a showHidden toggle refetches the flat set WITH the flag', async () => {
    const w = mountPane()
    await w.find('[data-testid="pane-search-base"]').setValue('case')
    await echoBrowser(w)
    await settle()
    expect(flatCalls()).toHaveLength(1)
    await setPaneProps(w, { showHidden: true })
    await settle()
    const calls = flatCalls()
    expect(calls).toHaveLength(2)
    expect(String(calls[1]![0])).toContain(BASE)
    expect(calls[1]![1]?.params?.show).toBe('hidden')
  })
})

// --- C6: DualReport ----------------------------------------------------------------------

describe('DualReport (C6)', () => {
  /** setProps through a typed shim: the strict checker resolves the SFC's
 * instance without its props (vue-tsc itself is fine) */
  const setDualProps = (w: VueWrapper, p: Record<string, unknown>) =>
    (w as unknown as { setProps: (props: Record<string, unknown>) => Promise<void> }).setProps(p)
  const setDualPair = (w: VueWrapper, p: ComparePairW | null) => setDualProps(w, { pair: p })
  const setDualRuns = (w: VueWrapper, ids: { baseRunId?: string; currentRunId?: string }) => setDualProps(w, ids)

  const mountDual = (over: { pair?: ComparePairW | null; neighbors?: { index: number; total: number }; baseResult?: ResultItem | null; currentResult?: ResultItem | null } = {}): VueWrapper<InstanceType<typeof DualReport>> =>
    mount(DualReport, {
      props: {
        project: PROJECT,
        baseRunId: BASE,
        currentRunId: CUR,
        baseRun: mkRun(BASE, 'Nightly #141'),
        currentRun: mkRun(CUR, 'Nightly #142'),
        pair: over.pair ?? null,
        baseResult: over.baseResult ?? null,
        currentResult: over.currentResult ?? null,
        neighbors: over.neighbors,
      },
      attachTo: document.body,
    })

  it('renders two report panes (base left, current right) with the chain ON by default', () => {
    const w = mountDual()
    const panes = w.findAllComponents(ReportPane)
    expect(panes).toHaveLength(2)
    expect(paneProps(panes[0]!).side).toBe('base')
    expect(paneProps(panes[1]!).side).toBe('current')
    const chain = w.find('[data-testid="dual-chain"]')
    expect(chain.attributes('aria-pressed')).toBe('true')
  })

  it('LINKED: a pane pick becomes the pair selection (select-case with the case key)', async () => {
    const w = mountDual()
    const base = paneAt(w, 'base')!
    base.vm.$emit('select', nameRow('b-uc1', 'case-uc1', 'test case-uc1', 'demo#case-uc1'))
    expect(w.emitted('select-case')![0]).toEqual(['case-uc1'])
  })

  it('LINKED: browser patches mirror to BOTH panes (shared grouping/filter/sort)', async () => {
    const w = mountDual()
    paneAt(w, 'current')!.vm.$emit('update:browser', { statuses: ['failed'], order: 'name:asc' })
    await flushPromises()
    for (const p of w.findAllComponents(ReportPane)) {
      expect(paneProps(p).browser.statuses).toEqual(['failed'])
      expect(paneProps(p).browser.order).toBe('name:asc')
    }
  })

  it('UNCHAINED: patches and picks stay pane-local, the pager hides', async () => {
    const w = mountDual()
    await w.find('[data-testid="dual-chain"]').trigger('click')
    expect(w.find('[data-testid="dual-chain"]').attributes('aria-pressed')).toBe('false')
    paneAt(w, 'base')!.vm.$emit('update:browser', { statuses: ['failed'] })
    paneAt(w, 'base')!.vm.$emit('select', nameRow('b-uc1', 'case-uc1', 'test case-uc1', 'demo#case-uc1'))
    await flushPromises()
    expect(w.emitted('select-case')).toBeUndefined()
    expect(paneProps(paneAt(w, 'base')!).browser.statuses).toEqual(['failed'])
    expect(paneProps(paneAt(w, 'current')!).browser.statuses).toEqual([])
    expect(paneProps(paneAt(w, 'base')!).selected?.id).toBe('b-uc1')
    expect(w.find('[data-testid="dual-pager-pos"]').exists()).toBe(false)
  })

  it('re-chaining adopts the LAST TOUCHED side as the shared state', async () => {
    const w = mountDual()
    await w.find('[data-testid="dual-chain"]').trigger('click')
    paneAt(w, 'base')!.vm.$emit('update:browser', { order: 'duration:desc' })
    // a PICK is a touch too: the current side's later pick outranks the
    // base side's filter change for the shared state
    paneAt(w, 'current')!.vm.$emit('select', nameRow('c-cc', 'case-cc', 'test case-cc', 'demo#case-cc'))
    await w.find('[data-testid="dual-chain"]').trigger('click')
    for (const p of w.findAllComponents(ReportPane)) {
      expect(paneProps(p).browser.order).toBe('start:asc') // current's state won
    }
  })

  it('UNCHAINING seeds the picks from the live selection: the details never blank', async () => {
    const w = mountDual({
      pair: PAIRS[0],
      baseResult: nameRow('b-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
      currentResult: nameRow('c-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
    })
    expect(paneProps(paneAt(w, 'base')!).selected?.id).toBe('b-nf')
    await w.find('[data-testid="dual-chain"]').trigger('click')
    await flushPromises()
    // the picks were NULL (the pair drove the panes) — unchaining seeds
    // them, so both detail columns keep what was on screen
    expect(paneProps(paneAt(w, 'base')!).selected?.id).toBe('b-nf')
    expect(paneProps(paneAt(w, 'current')!).selected?.id).toBe('c-nf')
  })

  it('RE-CHAINING snaps the selection back to the pair (the #caseId truth stands)', async () => {
    const w = mountDual({
      pair: PAIRS[0],
      baseResult: nameRow('b-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
      currentResult: nameRow('c-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
    })
    await w.find('[data-testid="dual-chain"]').trigger('click') // seeds b-nf/c-nf
    // the sides drift onto DIFFERENT cases while unchained
    paneAt(w, 'base')!.vm.$emit('select', nameRow('b-cc', 'case-cc', 'test case-cc', 'demo#case-cc'))
    paneAt(w, 'current')!.vm.$emit('select', nameRow('c-add', 'case-add', 'test case-add', 'demo#case-add'))
    await flushPromises()
    expect(w.emitted('select-case')).toBeUndefined() // unlinked picks never touch the URL
    await w.find('[data-testid="dual-chain"]').trigger('click')
    await flushPromises()
    // one side must win for both: the PAIR does, and no re-route fired
    expect(paneProps(paneAt(w, 'base')!).selected?.id).toBe('b-nf')
    expect(paneProps(paneAt(w, 'current')!).selected?.id).toBe('c-nf')
    expect(w.emitted('select-case')).toBeUndefined()
  })

  it('a run switch clears the picks (their result ids belong to the OLD runs)', async () => {
    const w = mountDual({
      pair: PAIRS[0],
      baseResult: nameRow('b-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
    })
    paneAt(w, 'base')!.vm.$emit('select', nameRow('b-nf-retry', 'case-nf', 'test case-nf', 'demo#case-nf'))
    await flushPromises()
    expect(paneProps(paneAt(w, 'base')!).selected?.id).toBe('b-nf-retry')
    // a base-side run switch: even a SAME-case pair on the new runs must
    // not keep the old run's attempt alive through the case match
    await setDualRuns(w, { baseRunId: 'r-other-base' })
    await flushPromises()
    expect(paneProps(paneAt(w, 'base')!).selected?.id).toBe('b-nf')
    expect(paneProps(paneAt(w, 'current')!).selected).toBeNull()
  })

  it('while UNCHAINED a hash-driven pair change never yanks the panes', async () => {
    const w = mountDual()
    await w.find('[data-testid="dual-chain"]').trigger('click')
    paneAt(w, 'base')!.vm.$emit('select', nameRow('b-uc1', 'case-uc1', 'test case-uc1', 'demo#case-uc1'))
    await flushPromises()
    await setDualPair(w, PAIRS[1]) // e.g. the back button moving the hash
    await flushPromises()
    expect(paneProps(paneAt(w, 'base')!).selected?.id).toBe('b-uc1')
  })

  it('one-sided pairs carry the counterpart note on the missing side only', () => {
    const w = mountDual({ pair: pair('case-add', 'added', undefined, side('c-add', 'passed', 100)) })
    expect(paneProps(paneAt(w, 'base')!).counterpartNote).toContain('no result in the base run')
    expect(paneProps(paneAt(w, 'current')!).counterpartNote).toBe('')
  })

  it('the pair pager steps and the exact picked attempt shows until the pair moves', async () => {
    const w = mountDual({ pair: PAIRS[0], neighbors: { index: 1, total: 5 } })
    expect(w.find('[data-testid="dual-pager-pos"]').text()).toBe('1 / 5')
    expect(w.find('[data-testid="dual-prev"]').attributes('disabled')).toBeDefined()
    await w.find('[data-testid="dual-next"]').trigger('click')
    expect(w.emitted('step')![0]).toEqual([1])
    // a retry-leaf pick (same case, own attempt id) keeps showing while
    // the pair stays on its case
    paneAt(w, 'base')!.vm.$emit('select', nameRow('b-nf-retry', 'case-nf', 'test case-nf', 'demo#case-nf'))
    await flushPromises()
    expect(paneProps(paneAt(w, 'base')!).selected?.id).toBe('b-nf-retry')
    // the pair moving OFF the case clears the pick
    await setDualPair(w, PAIRS[1])
    await flushPromises()
    expect(paneProps(paneAt(w, 'base')!).selected).toBeNull()
  })

  it('below 1280px: Base/Current tabs show one pane at a time', async () => {
    const real = window.matchMedia
    window.matchMedia = vi.fn().mockReturnValue({
      matches: true,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })
    try {
      const w = mountDual()
      await flushPromises()
      expect(w.find('[data-testid="dual-tabs"]').exists()).toBe(true)
      expect(paneAt(w, 'base')!.classes()).not.toContain('dr-pane-hidden')
      expect(paneAt(w, 'current')!.classes()).toContain('dr-pane-hidden')
      await w.find('[data-testid="dual-tab-current"]').trigger('click')
      expect(paneAt(w, 'base')!.classes()).toContain('dr-pane-hidden')
      expect(paneAt(w, 'current')!.classes()).not.toContain('dr-pane-hidden')
    } finally {
      window.matchMedia = real
    }
  })
})

// --- C6: the page wiring -------------------------------------------------------------------

describe('the compare page dual mode (C6 wiring)', () => {
  it('diff stays the default; Side by side is one ?mode= switch away', async () => {
    const { w, router } = await mountView()
    expect(w.find('[data-testid="compare-split"]').exists()).toBe(true)
    expect(w.find('[data-testid="dual-report"]').exists()).toBe(false)
    await w.find('[data-testid="compare-mode-dual"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.mode).toBe('dual')
    expect(w.find('[data-testid="dual-report"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-split"]').exists()).toBe(false)
    await w.find('[data-testid="compare-mode-diff"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.mode).toBeUndefined()
    expect(w.find('[data-testid="dual-report"]').exists()).toBe(false)
  })

  it('?mode=dual boots straight into the two panes over the pairing runs', async () => {
    const { w } = await mountView(`/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual`)
    const panes = w.findAllComponents(ReportPane)
    expect(panes).toHaveLength(2)
    expect(paneProps(panes[0]!).testrunId).toBe(BASE)
    expect(paneProps(panes[0]!).run?.title).toBe('Nightly #141')
    expect(paneProps(panes[1]!).testrunId).toBe(CUR)
    expect(paneProps(panes[1]!).run?.title).toBe('Nightly #142')
  })

  it('a pane pick lands through the #caseId channel: hash pinned, both sides selected', async () => {
    const { w, router } = await mountView(`/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual`)
    const base = paneAt(w, 'base')!
    base.vm.$emit('select', nameRow('b-nf', 'case-nf', 'test case-nf', 'demo#case-nf'))
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-nf')
    const basePane = paneAt(w, 'base')!
    const curPane = paneAt(w, 'current')!
    expect(paneProps(basePane).selected?.id).toBe('b-nf')
    expect(paneProps(curPane).selected?.id).toBe('c-nf')
    // the dual body does NOT fetch the pair docs for the diff pane (the
    // panes own their fetches there)
    expect(apiMock.mock.calls.some(([u]) => String(u).includes('/document') && String(u).includes('b-nf'))).toBe(false)
  })

  it('a one-sided pair renders the counterpart empty state on the missing side', async () => {
    const { w, router } = await mountView(`/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual#case-add`)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-add')
    expect(w.find('[data-testid="pane-counterpart-base"]').exists()).toBe(true)
    const curPane = paneAt(w, 'current')!
    expect(paneProps(curPane).selected?.id).toBe('c-add')
    // back to Diff mode: the same pair's docs load for the diff pane
    await w.find('[data-testid="compare-mode-diff"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(apiMock.mock.calls.some(([u]) => String(u).includes('/document') && String(u).includes('c-add'))).toBe(true)
  })

  it('the delta strip in dual mode lands in Diff mode with the class applied (every count a filter button)', async () => {
    const { w, router } = await mountView(`/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual`)
    await w.find('[data-testid="cmp-delta-added"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.mode).toBeUndefined()
    expect(w.find('[data-testid="cmp-delta-added"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="dual-report"]').exists()).toBe(false)
  })

  it('keyboard: ←/→ step the pair list from the rail and the lists, never the detail columns', async () => {
    const { w, router } = await mountView(`/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual#case-nf`)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(w.find('[data-testid="dual-pager-pos"]').text()).toBe('1 / 2')
    // from the DETAIL column: arrows are not ours there (tab strips own
    // theirs) — nothing steps
    w.find('[data-testid="report-pane"][data-side="base"] .rpn-detail').element.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }),
    )
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-nf')
    // from the RAIL (the pager's home): the next pair lands
    w.find('.dr-rail').element.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }),
    )
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-cc')
    // and from a LIST column: same pair-walk
    w.find('[data-testid="report-pane"][data-side="base"] .rpn-list').element.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'ArrowLeft', bubbles: true }),
    )
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-nf')
  })
})
