/**
 * fix-report-defects-ux — the lane's own battery: the owner's ten asks
 * as pinned behavior. Each test names the ask it carries.
 *
 *  task 5  quick filters are REAL TOKENS in the filter model
 *  task 6  the OR group matches the UNION (the owner's live bug) and
 *          the +N overflow only appears when space truly lacks
 *  task 1  the level rail opens the tree to a level
 *  task 2  panes persist across tab switches (no remount)
 *  task 5b the value step PREFILLS the current value
 *  task 7  the dialog hides its nested expand/help actions
 *  task 3  the per-test defect surface (master rows, inline confirm,
 *          the run-history rail)
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { ResultItem, TestRunDetail, TreeNode, TreeResult } from '@/api/types'

const apiMock = vi.mocked((await import('@/api/client')).api)
// the report's tree and detail reads go through swrApi (lib/reportCache.ts:98),
// which builds its cache key with the client's own buildUrl: the mock keeps the
// real one
vi.mock('@/api/client', async () => ({
  buildUrl: (await vi.importActual<typeof import('@/api/client')>('@/api/client')).buildUrl,
  api: vi.fn(),
  storedKey: () => '',
}))
vi.mock('@/composables/useTheme', async () => ({
  useTheme: () => ({ theme: { value: 'light' }, setTheme: () => {} }),
  reapplyTheme: () => {},
}))
// the overview's VChart and useChartTheme stub out (jsdom has no canvas); the same stub as reportDefectsTabLink.spec
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { initChart: () => ({ dispose: () => {}, setOption: () => {}, resize: () => {} }), VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

const { routes } = await import('@/router/routes')
const { default: TestRunReportView } = await import('@/views/TestRunReportView.vue')
// pre-load the registry route target (the tiered row pushes onto it; a cold
// lazy chunk would still be loading when the assertion runs)
await import('@/views/DefectsView.vue')
const { default: ResultsTreeSidebar } = await import('@/components/report/ResultsTreeSidebar.vue')
const { default: ResultDefectsTab } = await import('@/components/report/ResultDefectsTab.vue')
const { default: TorFilter } = await import('@/components/filter/TorFilter.vue')
const { default: TorFilterValueStep } = await import('@/components/filter/TorFilterValueStep.vue')
const { useTreeStateStore } = await import('@/stores/treeState')
const { treeScopeKey } = await import('@/stores/treeState')

const TESTRUN = 'l1'
const PROJECT = 'demo'

const run: TestRunDetail = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 1, failed: 1, broken: 1, skipped: 0, unknown: 0, total: 3, flaky: 0, newFails: 1 },
  properties: { 'env.browser': 'chromium' },
}

const mk = (over: Partial<ResultItem>): ResultItem => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})

const rows: ResultItem[] = [
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login_ready', status: 'failed' }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed' }),
  mk({ id: 'rc', caseId: 'case-c', name: 'test_broken', status: 'broken' }),
]

const groupNode = (name: string, failed: number, passed: number): TreeNode => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: failed + passed, passed, failed, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const leaf = (r: ResultItem, node: string): TreeNode => ({
  type: 'result', key: r.id, name: r.name ?? '', path: `${node}/${r.id}`,
  counters: { total: 1, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 },
  expandable: false, result: r,
})
const treeEnv = (node: string): { data: TreeResult } => {
  if (!node)
    return {
      data: {
        groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
        children: [groupNode('Failing suite', 1, 1), groupNode('Passing suite', 1, 0)],
        truncated: false, totalChildren: 2, results: 3,
      },
    }
  const name = decodeURIComponent(node.replace(/^g:/, ''))
  const kids = name === 'Failing suite' ? [leaf(rows[0]!, node), leaf(rows[1]!, node)] : [leaf(rows[2]!, node)]
  return { data: { groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: name, children: kids, truncated: false, totalChildren: kids.length, results: kids.length } }
}

const runEnvelope = { data: run }

function mockApi(extra?: (u: string, eff: URL) => unknown | undefined) {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (Array.isArray(v)) for (const item of v) eff.searchParams.append(k, String(item))
      else if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    const custom = extra?.(u, eff)
    if (custom !== undefined) return custom
    if (u.includes('/document')) return { id: 'ra', name: 'test_login_ready', fullName: 'demo#test_login_ready', status: 'failed', labels: [], groupedLabels: {}, parameters: [], links: [] }
    if (u.includes('/results/tree') && eff.searchParams.get('node')) return treeEnv(eff.searchParams.get('node')!)
    if (u.includes('/results/tree')) return treeEnv('')
    if (u.includes('search-index.json')) return []
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/triage/queue')) return { data: [] }
    if (u.includes('/testcases/') && u.includes('/results')) return { data: [], page: { total: 0 } }
    if (u.includes(`/testruns/${TESTRUN}/results`) && u.includes('api')) {
      const flt = eff.searchParams.get('filter') ?? ''
      // honest minimal wire eval: bare ==/in= on status + retry
      const hit = rows.filter((r) => {
        if (!flt) return true
        const chains = flt.split(',')
        return chains.some((chain) =>
          chain.split(';').every((pred) => {
            const m = /^(status|retry)(==|!=|=in=|=out=)(.+)$/.exec(pred.trim())
            if (!m) return true // name/message preds: client side
            const [, key, op, raw] = m
            if (key === 'retry') return (raw === 'true') === !!r.retryOf
            const vals = op === '=in=' ? raw.replace(/[()]/g, '').split(',') : [raw]
            return op === '!=' || op === '=out=' ? !vals.includes(r.status) : vals.includes(r.status)
          }),
        )
      })
      return { data: hit, page: { limit: 500, offset: 0, total: hit.length } }
    }
    if (u.includes(`/testruns/${TESTRUN}/report`)) return { data: { mode: 'embedded', available: true } }
    if (u.includes(`/testruns/${TESTRUN}`)) return runEnvelope
    return { data: {} }
  })
}

async function mountReport() {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
  const w = mount(TestRunReportView, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return w
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
  localStorage.clear()
})

describe('task 6: the OR group matches the UNION (the owner: "clearly the first should show something as well since it is ORed")', () => {
  it('name ~ a or name ~ b shows BOTH terms matches, never the intersection', async () => {
    const w = await mountReport()
    const bar = w.findComponent(TorFilter)
    bar.vm.$emit('update:filter', "name~='login',name~='cart'")
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // flat mode carries the client-side dims; the union shows BOTH
    const flat = w.find('[data-testid="report-browser"]').text()
    expect(flat).toContain('test_login_ready')
    expect(flat).toContain('test_cart')
    w.unmount()
  })

  it('FIX ROUND 1 — a MIXED chain (name | status) sends NO wire: the fetch stays a superset of the union, the client narrows per chain', async () => {
    const w = await mountReport()
    const bar = w.findComponent(TorFilter)
    const filterOf = (o: unknown) =>
      (o as { params?: { filter?: string } })?.params?.filter ?? ''
    // step 1: a PURE wire filter — the fetch narrows (sanity)
    bar.vm.$emit('update:filter', 'status==failed')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const before = apiMock.mock.calls.length
    // step 2: add the client-only chain — the wire CHANGES
    // ('status==failed' -> '') so a refetch fires; it must carry NO
    // filter: joining only status==failed would narrow below the
    // union (the name chain is client-only)
    bar.vm.$emit('update:filter', "name~='login',status==broken")
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const flatFetches = apiMock.mock.calls
      .slice(before)
      .filter(([u]) => String(u).includes(`/testruns/${TESTRUN}/results`))
    expect(flatFetches.length).toBeGreaterThan(0)
    for (const [, o] of flatFetches) expect(filterOf(o)).toBe('')
    // the TREE filter is empty for the same reason
    const treeFetches = apiMock.mock.calls
      .slice(before)
      .filter(([u]) => String(u).includes('/results/tree'))
    for (const [, o] of treeFetches) expect(filterOf(o)).toBe('')
    // the client union: the name match OR the failed/broken rows,
    // never the passed rest (scope to the flat LIST — the hidden
    // tree's text rides the same browser element in the DOM)
    const flat = w.find('[data-testid="report-browser"] .rp-flatwrap').text()
    expect(flat).toContain('test_login_ready')
    expect(flat).toContain('test_broken')
    expect(flat).not.toContain('test_cart')
    w.unmount()
  })

  it('a quick status token rides the wire in the tree filter, grouped only when a top-level OR exists', async () => {
    const w = await mountReport()
    const before = apiMock.mock.calls.length
    await w.find('[data-testid="status-failed"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const treeCalls = apiMock.mock.calls
      .slice(before)
      .filter(([u]) => String(u).includes('/results/tree'))
    const filters = treeCalls.map(
      ([, o]) => ((o as { params?: { filter?: string } })?.params?.filter ?? null),
    )
    expect(filters).toContain('status==failed')
    // the in= list stays UNWRAPPED (no top-level comma)
    const before2 = apiMock.mock.calls.length
    await w.find('[data-testid="status-broken"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const filters2 = apiMock.mock.calls
      .slice(before2)
      .filter(([u]) => String(u).includes('/results/tree'))
      .map(([, o]) => ((o as { params?: { filter?: string } })?.params?.filter ?? null))
    expect(filters2).toContain('status=in=(failed,broken)')
    w.unmount()
  })
})

describe('task 5: the quick filters are REAL TOKENS (the owner: "add them as proper filter into the filter input")', () => {
  it('the status row writes/removes status tokens in the bar; Failures writes the in= form', async () => {
    const w = await mountReport()
    await w.find('[data-testid="status-failed"]').trigger('click')
    await flushPromises()
    const bar = w.findComponent(TorFilter)
    expect(String((bar.props() as { filter?: string }).filter)).toBe('status==failed')
    // the Failures quick filter: the exact {failed, broken} set
    await w.find('[data-testid="quick-failures"]').trigger('click')
    await flushPromises()
    expect(String((bar.props() as { filter?: string }).filter)).toBe('status=in=(failed,broken)')
    expect(w.find('[data-testid="quick-failures"]').attributes('aria-pressed')).toBe('true')
    // Total clears the tokens
    await w.find('[data-testid="status-total"]').trigger('click')
    await flushPromises()
    expect(String((bar.props() as { filter?: string }).filter)).toBe('')
    w.unmount()
  })

  it('Retry and Flaky write their own tokens and derive their on-state back from the model', async () => {
    const w = await mountReport()
    const bar = w.findComponent(TorFilter)
    await w.find('[data-testid="quick-retry"]').trigger('click')
    await flushPromises()
    expect(String((bar.props() as { filter?: string }).filter)).toContain('retry==true')
    expect(w.find('[data-testid="quick-retry"]').attributes('aria-pressed')).toBe('true')
    await w.find('[data-testid="quick-flaky"]').trigger('click')
    await flushPromises()
    expect(String((bar.props() as { filter?: string }).filter)).toContain('flaky==true')
    w.unmount()
  })
})

describe('task 2: panes persist across tab switches (the owner: "it should stay as it is")', () => {
  it('a Tests -> Meta -> Tests round trip never remounts the tree sidebar', async () => {
    const w = await mountReport()
    const before = w.findComponent(ResultsTreeSidebar)
    const beforeUid = before.vm.$.uid
    const treeFetchesBefore = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).length
    await w.find('[data-testid="pane-tab-meta"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="pane-tab-tests"]').trigger('click')
    await flushPromises()
    const after = w.findComponent(ResultsTreeSidebar)
    // SAME component instance: v-show kept the DOM, no remount, no refetch
    expect(after.vm.$.uid).toBe(beforeUid)
    const treeFetchesAfter = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).length
    expect(treeFetchesAfter).toBe(treeFetchesBefore)
    w.unmount()
  })
})

describe('task 1: the level rail beside the hierarchy selector (the owner: "Open the different levels")', () => {
  it('renders one button per named level plus the grouping button, and opens the tree TO the clicked level', async () => {
    const w = await mountReport()
    await flushPromises()
    const rail = w.find('[data-testid="tree-rail"]')
    expect(rail.exists()).toBe(true)
    const labels = rail.findAll('.tree-rail-btn').map((b) => b.text())
    // REFINEMENT 3e: coarse-to-fine, the all-open Suites position LAST
    expect(labels).toEqual(['Parent', 'Suite', 'Sub-suite', 'Suites'])
    // (the mount auto-expanded to the first failure — the marks may
    // honestly reflect that; the re-derivation law is asserted below)
    // open to the Suite level (depth 2): both root groups expand
    const store = useTreeStateStore()
    await rail.find('[data-testid="tree-rail-2"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const scope = treeScopeKey(PROJECT, TESTRUN, 'suite')
    const open = store.setFor(scope)
    expect(open.has('g:Failing suite')).toBe(true)
    expect(open.has('g:Passing suite')).toBe(true)
    // the contained level buttons mark active (openDepth >= their level)
    expect(rail.find('[data-testid="tree-rail-1"]').classes()).toContain('on')
    expect(rail.find('[data-testid="tree-rail-2"]').classes()).toContain('on')
    // REFINEMENT 3e: manually closing everything CLEARS the marks (the
    // state re-derives from the actual open set, not the rail pick)
    store.collapse(scope, 'g:Failing suite')
    store.collapse(scope, 'g:Passing suite')
    await flushPromises()
    expect(rail.findAll('.tree-rail-btn.on')).toHaveLength(0)
    w.unmount()
  })
})

describe('task 5b: the value step PREFILLS the current token value (the owner: "the current selected input should be prefilled")', () => {
  it('a single selected value seeds the search input and renders as a checked row even when the vocabulary does not know it', () => {
    const w = mount(TorFilterValueStep, {
      props: {
        fieldKey: 'name', values: [], loading: false, scalar: false,
        op: '~=', selected: ['test_is_ready'], noValue: false, freeform: true,
      },
    })
    expect((w.find('[data-testid="filter-value-search"]').element as HTMLInputElement).value).toBe('test_is_ready')
    expect(w.find('[data-testid="filter-value-extra"]').exists()).toBe(true)
    expect(w.find('[data-testid="filter-value-extra"]').element.closest('li')?.textContent ?? '').toContain('test_is_ready')
    w.unmount()
  })
})

describe('task 7: the expand dialog in embedded mode (the owner: "In dialog mode don\'t show the fullscreen icon and question mark")', () => {
  it('an embedded bar hides its own expand action and syntax verb (the dialog footer carries Help)', async () => {
    const w = mount(TorFilter, {
      props: { filter: 'status==failed', context: 'defects', layout: 'block', embedded: true, pickersInline: true },
      global: { plugins: [createRouter({ history: createMemoryHistory(), routes })] },
    })
    expect(w.find('[data-testid="filter-expand"]').exists()).toBe(false)
    await w.get('[data-testid="filter-add"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="filter-picker-search"]').exists()).toBe(true)
    expect(w.find('[data-testid="filter-picker-help"]').exists()).toBe(false)
    // a plain bar keeps them: Expand in the bar, the syntax verb in its picker's foot
    const w2 = mount(TorFilter, {
      props: { filter: 'status==failed', context: 'defects' },
      global: { plugins: [createRouter({ history: createMemoryHistory(), routes })] },
    })
    expect(w2.find('[data-testid="filter-expand"]').exists()).toBe(true)
    await w2.get('[data-testid="filter-add"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="filter-picker-help"]')).not.toBeNull()
    w.unmount()
    w2.unmount()
  })
})

describe('task 3: the per-test defect surface — the FLAT LIST (fix-defect-surfaces-2 A + refinement 3a)', () => {
  const result = rows[0]!
  function mockDefectFeeds() {
    mockApi((u) => {
      if (u.includes('/defects') && new URL(u, 'http://x').searchParams.get('filter')?.startsWith('testcase=='))
        return {
          data: [
            { id: 'dfc_01M7TMLOGINMATRIX00000A', projectId: PROJECT, title: 'login 500s', state: 'known', category: 'product', createdBy: 'x', createdAt: 1, updatedAt: 2, occurrences: 7 },
          ],
          page: { total: 1 },
        }
      if (u.includes('/triage/queue'))
        return {
          data: [
            { id: 'sug-1', projectId: PROJECT, kind: 'fingerprint', caseId: 'case-a', resultId: 'ra', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'Connection refused', occurrences: 1, firstSeenAt: 1, lastSeenAt: 2 },
          ],
        }
      return undefined
    })
  }

  async function mountTab(props: Record<string, unknown> = {}) {
    const w = mount(ResultDefectsTab, {
      props: { project: PROJECT, testrunId: TESTRUN, result, ...props },
      global: { plugins: [createRouter({ history: createMemoryHistory(), routes })] },
    })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    return w
  }

  it('the FULL FLAT list renders immediately (refinement 3a: no collapsed sections): two-line rows, the drops stay dropped', async () => {
    mockDefectFeeds()
    const w = await mountTab()
    // the defect row and the suggestion row render with NO section
    // expansion gesture (the owner: "no collapsed lists")
    const row = w.find('[data-testid="result-defects-row-dfc_01M7TMLOGINMATRIX00000A"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('DFC-X00000A') // the ULID display law
    expect(row.text()).toContain('login 500s')
    // line 2 carries the facts (state · occurrences · category)
    expect(row.find('.rdt-line2').text()).toContain('Open')
    expect(row.find('.rdt-line2').text()).toContain('7×')
    expect(row.find('.rdt-line2').text()).toContain('product')
    expect(w.find('[data-testid="result-defects-row-sug-1"]').exists()).toBe(true)
    // THE DROPS: no run-history rail, no occurrence walk, no sample failure
    expect(w.find('[data-testid="result-defects-runs"]').exists()).toBe(false)
    expect(w.find('[data-testid="result-defects-tests"]').exists()).toBe(false)
    expect(w.text()).not.toContain('Sample failure')
    // ≤10 defects: NO filter lane
    expect(w.find('[data-testid="result-defects-filter"]').exists()).toBe(false)
    // the count emit still feeds the tab badge
    expect(w.emitted('count')?.at(-1)).toEqual([2])
    w.unmount()
  })

  it('a row expands inline: the actions (Add issue, Open in Defects) and the id chip', async () => {
    mockDefectFeeds()
    const w = await mountTab()
    await w.find('[data-testid="result-defects-row-dfc_01M7TMLOGINMATRIX00000A"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="result-defects-detail"]').exists()).toBe(true)
    expect(w.find('[data-testid="result-defects-add-issue"]').exists()).toBe(true)
    expect(w.find('[data-testid="result-defects-open-dfc_01M7TMLOGINMATRIX00000A"]').exists()).toBe(true)
    w.unmount()
  })

  it('a T0 suggestion confirms IN PLACE from the row (one click) and notifies the host', async () => {
    mockDefectFeeds()
    const w = await mountTab()
    const confirm = w.find('[data-testid="result-defects-confirm"]')
    expect(confirm.exists()).toBe(true)
    await confirm.trigger('click')
    await flushPromises()
    const post = apiMock.mock.calls.find(([u, o]) => String(u).includes('/triage/queue/sug-1/confirm') && (o as { method?: string })?.method === 'POST')
    expect(post).toBeTruthy()
    expect(w.emitted('defects-changed')).toBeTruthy()
    w.unmount()
  })

  it('a TIERED suggestion never confirms inline — the registry owns the strip (the tier law unchanged)', async () => {
    mockApi((u) => {
      if (u.includes('/defects') && new URL(u, 'http://x').searchParams.get('filter')?.startsWith('testcase=='))
        return { data: [], page: { total: 0 } }
      if (u.includes('/triage/queue'))
        return {
          data: [
            { id: 'sug-tier', projectId: PROJECT, kind: 'fingerprint', caseId: 'case-a', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'Flaky rail', occurrences: 9, firstSeenAt: 1, lastSeenAt: 2 },
          ],
        }
      return undefined
    })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/spaces/general/projects/demo/testruns/l1/report')
    const w = mount(ResultDefectsTab, {
      props: { project: PROJECT, testrunId: TESTRUN, result },
      global: { plugins: [router] },
    })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    await w.find('[data-testid="result-defects-confirm"]').trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.some(([u, o]) => String(u).includes('/confirm') && (o as { method?: string })?.method === 'POST')).toBe(false)
    expect(router.currentRoute.value.name).toBe('defects')
    expect(router.currentRoute.value.query).toMatchObject({ status: 'queue', s: 'sug-tier' })
    w.unmount()
  })
})

// ── fix-l21-muted-words-on-class-fills: the muted-on-fill law (design-system's
// L21) at a site its landed scanner cannot see (the row's fill arrives through a
// :class binding, beyond its template arm). THE SOURCE LAW, the contrast gate's
// `ruleDecl` reading of the file's own style: the step-up names the secondary
// token, the plain rule keeps the muted one ───────────────────────────────────

/** the file's style text: every <style> block, comments blanked (a token
 *  quoted in a comment is never read as a declaration) */
function styleText(rel: string): string {
  return [...readFileSync(join(import.meta.dirname, '..', rel), 'utf8').matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
    .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
    .join('\n')
}

/** the LAST `color` of the rule `selector { … }`: the selector stands alone
 *  or on its own line of a comma group (the first and the last line too); a
 *  later rule of the same selector wins, as in the cascade; null when no rule
 *  of that selector declares the property */
function ruleColor(style: string, selector: string): string | null {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const ruleRe = new RegExp(`(^|[{};\\n])[ \\t]*${esc(selector)}\\s*(,[^{]*)?\\{([^}]*)\\}`, 'g')
  let value: string | null = null
  for (const rule of style.matchAll(ruleRe)) {
    for (const d of rule[3]!.matchAll(/(?:^|[;\n])\s*color\s*:\s*([^;\n]+)/g)) value = d[1]!.trim()
  }
  return value
}

describe('the expanded defect\'s fact line steps with its words (fix-l21-muted-words-on-class-fills, the muted-on-fill law L21)', () => {
  const FILE = 'src/components/report/ResultDefectsTab.vue'
  it('the step-up rule names --color-text-secondary for .rdt-row.sel .rdt-line2, its hover part and its keyboard-focus twin; .rdt-line2 keeps --color-text-muted; .rdt-row.sel .rdt-fact still names the secondary token', () => {
    const css = styleText(FILE)
    expect(ruleColor(css, '.rdt-row.sel .rdt-line2'), 'the expanded defect\'s row (at rest)').toBe('var(--color-text-secondary)')
    expect(ruleColor(css, '.rdt-row:hover .rdt-line2'), 'the hovered row').toBe('var(--color-text-secondary)')
    expect(ruleColor(css, '.rdt-row:focus-visible .rdt-line2'), 'the keyboard-focused row (the row paints its hover fill there too)').toBe('var(--color-text-secondary)')
    expect(ruleColor(css, '.rdt-line2'), 'a plain row keeps the muted token').toBe('var(--color-text-muted)')
    expect(ruleColor(css, '.rdt-row.sel .rdt-fact'), 'the words\' own step stays').toBe('var(--color-text-secondary)')
  })
  it('the step-up is ONE rule: the hover part leads on its own line, the keyboard-focus twin follows it, the at-rest part closes the group', () => {
    const raw = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')
    expect(raw).toMatch(/^\.rdt-row:hover \.rdt-line2,\n\.rdt-row:focus-visible \.rdt-line2,\n\.rdt-row\.sel \.rdt-line2 \{/m)
  })
})
