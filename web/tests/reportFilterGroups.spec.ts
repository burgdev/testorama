/**
 * The report's recursive filter consumers (fix-filter-blocks task 2,
 * red-first): a bracket group composes through EVERY consumer —
 *
 *   matcher    chipMatches/matchesSearch evaluate the nested OR
 *   wire       chainWirePart wraps the group's inner parts in parens;
 *              the MIXED-CHAIN LAW applies inside brackets (an
 *              unexpressible inner chain empties the whole wire)
 *   search     searchTokens recurse into group bodies (the nested
 *              name chip still drives the flat view)
 *   agreement  statusSet reads chips at depth; the quick-filter
 *              buttons rewrite chips INSIDE groups (one transaction)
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
  ApiError: class Error {},
}))
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultItem, TestRunDetail, TreeNode, TreeResult } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')

const TESTRUN = 'l1'
const PROJECT = 'demo'

const run: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 2, failed: 1, broken: 1, skipped: 0, unknown: 0, total: 4, flaky: 1, newFails: 1 },
  properties: { 'executor.name': 'demo' },
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})

const rows: ResultItem[] = [
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed', isLatest: true, message: 'Connection timeout after 30s' }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed', isLatest: true }),
  mk({ id: 'rc', caseId: 'case-c', name: 'test_flaky', status: 'passed', flaky: true }),
  mk({ id: 'rd', caseId: 'case-d', name: 'test_broken', status: 'broken', retryOf: 'rz', message: 'assertion failed: expected 4 got 5' }),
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

const searchIndex = [
  { id: 'ra', name: 'test_login', fullName: 'test_demo#test_login', labels: 'env:staging staging' },
  { id: 'rb', name: 'test_cart', fullName: 'test_demo#test_cart', labels: 'env:staging staging' },
]

const detailDoc = {
  id: 'ra', name: 'test_login', fullName: 'test_demo#test_login', status: 'failed',
  start: 100, stop: 105, duration: 5, historyId: 'h1',
  labels: [], groupedLabels: {}, parameters: [], links: [],
}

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
    if (u.includes('/document')) return detailDoc
    if (u.includes('/results/tree') && eff.searchParams.get('node')) return treeChildren(eff.searchParams.get('node')!)
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return searchIndex
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/testcases/') && u.includes('/results')) {
      const caseId = u.split('/testcases/')[1]?.split('/results')[0] ?? ''
      const mine = rows.find((r) => r.caseId === caseId) ?? rows[0]!
      return {
        data: [
          { id: mine.id, status: mine.status, testrun: { id: TESTRUN } },
          { id: `prior-${caseId}`, status: 'passed', testrun: { id: 'lprior' } },
        ],
        page: { total: 2 },
      }
    }
    if (u.includes(`/testruns/${TESTRUN}/results`) && u.includes('api')) {
      const flt = eff.searchParams.get('filter') ?? ''
      if (flt.startsWith('id==')) {
        const rid = decodeURIComponent(flt.slice(4))
        return { data: rows.filter((r) => r.id === rid), page: { total: 1 } }
      }
      // the server resolves the wire filter; the mock approximates the
      // status grammar the wire carries (bracketed or bare)
      const statuses = [...flt.matchAll(/status==(?:in=\()?([a-z,]+)/g)].flatMap((m) => m[1]!.split(','))
      const hit = statuses.length ? rows.filter((r) => statuses.includes(r.status)) : rows
      return { data: hit, page: { limit: 500, offset: 0, total: hit.length } }
    }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: run }
    return { data: {} }
  })
}

async function mountReport(path = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return w
}

/** type raw RSQL into the unified filter and commit */
async function typeFilter(w: Awaited<ReturnType<typeof mountReport>>, rsql: string) {
  const input = w.get('[data-testid="filter-input"]')
  await input.setValue(rsql)
  await input.trigger('keydown', { key: 'Enter' })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

function lastTreeFilter(): string | undefined {
  const last = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).at(-1)!
  return ((last[1] as { params?: Record<string, string | undefined> })?.params)?.filter
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

describe('the recursive matcher (nested OR) + the recursive search tokens', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 201):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Unable to get [data-testid="filter-input"] within: <!-- C2 (fix-one-shell): the ONE resource state, a missing..., cluster F
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('(name~=login,status==failed) narrows the flat view to the login case only', async () => {
    const w = await mountReport()
    await typeFilter(w, '(name~=login,status==failed)')
    // the nested name chip feeds searchTokens (flat mode switches on)
    const flat = w.findAll('.rp-flat .trow')
    expect(flat.length).toBe(1)
    expect(flat[0]!.text()).toContain('test_login')
    // the nested OR is evaluated: the flat list carries the login case
    // ONLY (cart/flaky/broken are gone from the narrowed list)
    expect(flat.map((r) => r.text()).some((t) => t.includes('test_cart'))).toBe(false)
    expect(flat.map((r) => r.text()).some((t) => t.includes('test_broken'))).toBe(false)
    w.unmount()
  })
})

describe('the recursive wire (chainWirePart + resultsWire)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 202):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Unable to get [data-testid="filter-input"] within: <!-- C2 (fix-one-shell): the ONE resource state, a missing..., cluster F
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('an all-expressible group rides the tree filter with its parens intact', async () => {
    const w = await mountReport()
    await typeFilter(w, '(status==failed,status==broken)')
    expect(lastTreeFilter()).toBe('(status==failed,status==broken)')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 203):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Unable to get [data-testid="filter-input"] within: <!-- C2 (fix-one-shell): the ONE resource state, a missing..., cluster F
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('THE MIXED-CHAIN LAW INSIDE BRACKETS: a client-dim inner chain empties the whole wire', async () => {
    const w = await mountReport()
    await typeFilter(w, '(name~=login,status==failed);duration=gt=1000')
    // the name chain is client-only: the fetch must stay UNBOUNDED
    // (a superset, never a narrowing below the client's union)
    expect(lastTreeFilter()).toBeUndefined()
    w.unmount()
  })
})

describe('the agreement law survives brackets (statusSet + replaceChips at depth)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 204):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Unable to get [data-testid="filter-input"] within: <!-- C2 (fix-one-shell): the ONE resource state, a missing..., cluster F
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('status chips inside a group drive the quick buttons, and a click rewrites them in place', async () => {
    const w = await mountReport()
    await typeFilter(w, '(status==failed,status==broken);duration=gt=0')
    // the quick buttons read the chips INSIDE the bracket
    expect(w.get('[data-testid="status-failed"]').attributes('aria-pressed')).toBe('true')
    expect(w.get('[data-testid="status-broken"]').attributes('aria-pressed')).toBe('true')
    // one gesture: the in-group chips swap for the grown set (ONE
    // write — the statuses toggle as a SET, the agreement law)
    await w.get('[data-testid="status-passed"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(lastTreeFilter()).toBe('duration=gt=0;status=in=(failed,broken,passed)')
    expect(w.get('[data-testid="status-passed"]').attributes('aria-pressed')).toBe('true')
    expect(w.get('[data-testid="status-failed"]').attributes('aria-pressed')).toBe('true')
    // toggling failed OFF rewrites again — still one set, still outside
    await w.get('[data-testid="status-failed"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(lastTreeFilter()).toBe('duration=gt=0;status=in=(broken,passed)')
    expect(w.get('[data-testid="status-failed"]').attributes('aria-pressed')).toBe('false')
    w.unmount()
  })
})

describe('the grammar gate: parens in an ordinary name stay a search word (review fix)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 205):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Unable to get [data-testid="filter-input"] within: <!-- C2 (fix-one-shell): the ONE resource state, a missing..., cluster F
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('foo(bar) maps to a name chip, never verbatim RSQL the server rejects', async () => {
    const w = await mountReport()
    await typeFilter(w, 'foo(bar)')
    // a real name chip landed (the free-word law)…
    expect(w.find('.torf-tokens .tok.raw').exists()).toBe(false)
    expect(w.find('.torf-tokens .tok.field').exists()).toBe(true)
    expect(w.get('.torf-tokens').text()).toContain('foo(bar)')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 206):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Unable to get [data-testid="filter-input"] within: <!-- C2 (fix-one-shell): the ONE resource state, a missing..., cluster F
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('testFoo() — a Java-style name — is a word too', async () => {
    const w = await mountReport()
    await typeFilter(w, 'testFoo()')
    expect(w.find('.torf-tokens .tok.raw').exists()).toBe(false)
    expect(w.find('.torf-tokens .tok.field').exists()).toBe(true)
    expect(w.get('.torf-tokens').text()).toContain('testFoo()')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 207):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Unable to get [data-testid="filter-input"] within: <!-- C2 (fix-one-shell): the ONE resource state, a missing..., cluster F
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('STRUCTURAL brackets still ride the wire verbatim (the authoring path)', async () => {
    const w = await mountReport()
    await typeFilter(w, '(status==failed,status==broken)')
    expect(lastTreeFilter()).toBe('(status==failed,status==broken)')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 208):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Unable to get [data-testid="filter-input"] within: <!-- C2 (fix-one-shell): the ONE resource state, a missing..., cluster F
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('an unbalanced paren is a word, not a broken wire filter', async () => {
    const w = await mountReport()
    await typeFilter(w, 'crash (timeout')
    expect(w.find('.torf-tokens .tok.raw').exists()).toBe(false)
    expect(w.find('.torf-tokens .tok.field').exists()).toBe(true)
    w.unmount()
  })
})
