/**
 * TestRunReportView spec (openspec add-report-redesign): THE two-panel
 * report — the URL law, the layout contract, the filter cluster, the
 * hide confirmation, and the legacy redirect.
 *
 *   URL law    /projects/{p}/testruns/{id}/report renders the report
 *              bare (own viewport); a #<hash> selects that result
 *              (local hit + fetch-by-id); selecting writes the hash via
 *              replaceState (no history spam).
 *   layout     left-only header (Overview button + 3-dot menu), the
 *              big "Select a test" empty state, prev/next pager over
 *              the browse set, full-size/external disabled until a
 *              selection exists.
 *   filters    status counts + Retry/Flaky compose the tree's
 *              server-side filter; search switches to the flat list;
 *              tag tokens render as chips IN the bar; the Transition
 *              dropdown derives kinds from case history (bounded).
 *   hide       the 3-dot menu holds Hide (NEVER delete); hiding ALWAYS
 *              confirms, then navigates back to the run overview.
 *   redirect   the legacy /testruns/{id}/report SPA mount resolves the
 *              project and lands on the project-scoped URL (hash
 *              preserved; ?layout=single maps to the external view).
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
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultItem, TestRunDetail, TreeNode, TreeResult } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
// PRE-LOAD the lazy route targets: navigating onto a lazy route from a
// click needs the module chain resolved (cached = instant navigation)
await import('@/views/TestRunDetailView.vue')
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')

const TESTRUN = 'l1'
const PROJECT = 'demo'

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
  mk({ id: 'rc', caseId: 'case-c', name: 'test_flaky', status: 'passed', flaky: true }),
  mk({ id: 'rd', caseId: 'case-d', name: 'test_broken', status: 'broken', retryOf: 'rz' }),
]

/** a two-root tree: one failing group (leaf level = results), one passing */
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
  { id: 'ra', name: 'test_login', fullName: 'test_demo#test_login', labels: 'env:staging staging tag:smoke smoke' },
  { id: 'rb', name: 'test_cart', fullName: 'test_demo#test_cart', labels: 'env:staging staging' },
]

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      // arrays serialize as REPEATED params (the order chain) — same
      // shape the real client builds (ux-overhaul P1-9)
      if (Array.isArray(v)) {
        for (const item of v) eff.searchParams.append(k, String(item))
      } else if (v !== undefined) {
        eff.searchParams.set(k, String(v))
      }
    }
    const u = eff.toString()
    if (u.includes('/results/tree') && eff.searchParams.get('node')) return treeChildren(eff.searchParams.get('node')!)
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return searchIndex
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/testcases/') && u.includes('/results')) {
      // case history: this run's attempt first, a prior run's second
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
      return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: run }
    return { data: {} }
  })
}

async function mountReport(path = `/projects/${PROJECT}/testruns/${TESTRUN}/report`) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  // the view's hash semantics read the ROUTE (review fix 1) — pushing
  // the full path (hash included) is all the harness needs now
  await router.push(path)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the URL law', () => {
  it('the report route is BARE (own viewport — no spanning app chrome) and resolves', async () => {
    expect(routes.find((r) => r.name === 'testrun-report')?.meta?.bare).toBe(true)
    const { w } = await mountReport()
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true)
    w.unmount()
  })

  it('the bare /testruns/{id}/report SPA route is GONE — the legacy mounts redirect instead', () => {
    const legacy = routes.filter((r) => String(r.path).startsWith('/testruns/') && String(r.path).includes('/report'))
    // the compare harness stays; the report-style VIEW routes are gone
    expect(legacy.map((r) => r.name)).toEqual(
      expect.arrayContaining(['report-legacy', 'report-legacy-testorama', 'report-compare']),
    )
    expect(legacy.some((r) => r.name === 'report-style')).toBe(false)
    expect(legacy.some((r) => r.name === 'report-style-testorama')).toBe(false)
  })

  it('no hash: nothing selected — the big "Select a test" empty state; the pager hides until a test is picked (P3)', async () => {
    const { w } = await mountReport()
    // P3: "N tests" next to dead arrows was noise — the pager context
    // (pos + prev/next + separator) renders only with a selection
    expect(w.find('[data-testid="report-pager-pos"]').exists()).toBe(false)
    expect(w.find('[data-testid="report-prev"]').exists()).toBe(false)
    expect(w.text()).toContain('Select a test')
    // full-size / external stay disabled without a selection
    expect(w.find('[data-testid="report-fullsize"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-testid="report-external"]').attributes('disabled')).toBeDefined()
    w.unmount()
  })

  it('a #<hash> deep link selects that result (fetch-by-id beyond the list is the same path)', async () => {
    const { w } = await mountReport(`/projects/${PROJECT}/testruns/${TESTRUN}/report/#rb`)
    expect(w.find('[data-testid="composed-result-detail"], [data-testid^="detail-panel"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-pager-pos"]').text()).toContain('2 / 4')
    w.unmount()
  })

  it('selecting from the tree writes the hash via router.replace (no history spam, router state intact)', async () => {
    const { w, router } = await mountReport()
    const leaf = w.findAll('.trow').find((r) => r.text().includes('test_login'))
    expect(leaf).toBeTruthy()
    await leaf!.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#ra')
    // router.replace keeps the router's own history state (review fix 2):
    // the selection wrote the hash through the ROUTER, never raw
    // history.replaceState
    expect(router.currentRoute.value.name).toBe('testrun-report')
    w.unmount()
  })

  it('a SAME-RUN hash push changes the selection (review fix 1: route.hash drives it)', async () => {
    const { w, router } = await mountReport(`/projects/${PROJECT}/testruns/${TESTRUN}/report/#ra`)
    expect(w.find('[data-testid="report-pager-pos"]').text()).toContain('1 / 4')
    // exactly what a history dot / same-run history row does: same route,
    // new hash — pushState fires NO hashchange, so only a route.hash
    // watcher can see it
    await router.push({ name: 'testrun-report', params: { project: PROJECT, testrunId: TESTRUN }, hash: '#rb' })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(w.find('[data-testid="report-pager-pos"]').text()).toContain('2 / 4')
    expect(w.find('.rp-detail-body').text()).toContain('test_cart')
    // and back: the hash emptying clears the selection
    await router.push({ name: 'testrun-report', params: { project: PROJECT, testrunId: TESTRUN }, hash: '' })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(w.text()).toContain('Select a test')
    w.unmount()
  })

  it('prev/next walk the browse set and move the selection', async () => {
    const { w, router } = await mountReport(`/projects/${PROJECT}/testruns/${TESTRUN}/report/#ra`)
    expect(w.find('[data-testid="report-pager-pos"]').text()).toContain('1 / 4')
    await w.find('[data-testid="report-next"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#rb')
    await w.find('[data-testid="report-prev"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#ra')
    // keyboard: ArrowRight/ArrowLeft do the same on the right panel
    w.find('.rp-right').element.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#rb')
    w.unmount()
  })
})

describe('the left panel contract', () => {
  it('left-only header: Overview button + 3-dot menu; the run title + verdict render in the LEFT panel', async () => {
    const { w } = await mountReport()
    expect(w.find('[data-testid="report-overview-btn"]').exists()).toBe(true)
    expect(w.find('[data-testid="report-menu"]').exists()).toBe(true)
    expect(w.find('.rp-left .rp-title').text()).toContain('Demo suite')
    w.unmount()
  })

  it('3-DOT MENU KEYBOARD + ARIA (P1-6): haspopup/expanded, menuitem roles, danger Hide, Escape closes', async () => {
    const { w } = await mountReport()
    const trigger = w.find('[data-testid="report-menu"]')
    // the trigger announces its popup and its state
    expect(trigger.attributes('aria-haspopup')).toBe('menu')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    // ArrowDown opens straight from the trigger (the WAI-ARIA menu entry)
    await trigger.trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('true')
    const items = w.findAll('.rp-menu-item')
    expect(items.length).toBe(4) // awesome / fullsize / external / hide
    expect(items.every((i) => i.attributes('role') === 'menuitem')).toBe(true)
    expect(w.find('[role="menu"][aria-label="Report actions"]').exists()).toBe(true)
    // no selection → the selection-dependent items disable
    expect(w.find('[data-testid="menu-fullsize"]').attributes('disabled')).toBeDefined()
    // Hide reads danger (destructive) — the audit's demand
    expect(w.find('[data-testid="menu-hide"]').classes()).toContain('danger')
    // Escape closes and returns focus to the trigger
    await w.find('.rp-menu').trigger('keydown', { key: 'Escape' })
    await flushPromises()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    // selecting via the real button: Hide opens the confirm dialog
    await trigger.trigger('click')
    await flushPromises()
    await w.find('[data-testid="menu-hide"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[data-testid="hide-confirm"]')).not.toBeNull()
    ;(document.body.querySelector('[data-testid="hide-cancel"]') as HTMLElement).click()
    w.unmount()
  })

  it('LEAF-ONLY SELECTION (P1-5): a tree click selects exactly ONE row — ancestors get .has-selected, never aria-selected', async () => {
    const { w } = await mountReport()
    const leaf = w.findAll('.trow').find((r) => r.text().includes('test_login'))!
    await leaf.trigger('click')
    await flushPromises()
    const selected = w.findAll('.trow').filter((r) => r.attributes('aria-selected') === 'true')
    // exactly one selected row: the leaf (the parent group used to
    // inherit aria-selected + the outline — audit S6/S11)
    expect(selected.length).toBe(1)
    expect(selected[0]!.text()).toContain('test_login')
    expect(selected[0]!.classes()).toContain('leaf')
    // the enclosing group carries the muted context treatment instead
    const group = w.findAll('.trow').find((r) => r.text().includes('Failing suite'))!
    expect(group.classes()).toContain('has-selected')
    expect(group.attributes('aria-selected')).not.toBe('true')
    expect(group.classes()).not.toContain('selected')
    w.unmount()
  })

  it('the collapsible summary sections ride the left stack', async () => {
    const { w } = await mountReport()
    expect(w.find('[data-testid="summary-section-test-summary"]').exists()).toBe(true)
    expect(w.find('[data-testid="summary-section-global-infos"]').exists()).toBe(true)
    expect(w.find('[data-testid="summary-section-result"]').exists()).toBe(true)
    expect(w.find('[data-testid="summary-section-defects"]').exists()).toBe(true)
    expect(w.find('[data-testid="summary-section-attachments"]').exists()).toBe(true)
    // open state is a real button with aria-expanded (interaction law)
    const btn = w.find('[data-testid="summary-section-global-infos"] button')
    expect(btn.attributes('aria-expanded')).toBeDefined()
    await btn.trigger('click')
    expect(btn.attributes('aria-expanded')).toBe('true')
    w.unmount()
  })

  it('status count toggles + Retry/Flaky compose the TREE filter server-side', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="status-failed"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="quick-retry"]').trigger('click')
    await w.find('[data-testid="quick-flaky"]').trigger('click')
    await flushPromises()
    const treeCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree'))
    const last = treeCalls.at(-1)!
    const params = (last[1] as { params?: Record<string, string | undefined> })?.params
    expect(params?.filter).toBe('status==failed;retry==true;flaky==true')
    // Clear resets every quick filter + the status row
    await w.find('[data-testid="quick-clear"]').trigger('click')
    await flushPromises()
    const after = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).at(-1)!
    expect(((after[1] as { params?: Record<string, string | undefined> })?.params)?.filter).toBeUndefined()
    w.unmount()
  })

  it('RUN ORDER = EXECUTION ORDER: the list request chains start:asc + seq tiebreak (the sort DATA BUG fix)', async () => {
    const { w } = await mountReport()
    const listCalls = apiMock.mock.calls.filter(([u]) =>
      String(u).includes(`/testruns/${TESTRUN}/results`) && !String(u).includes('/tree') && !String(u).includes('/attachments'))
    const params = (listCalls[0]![1] as { params?: { order?: string[] } })?.params
    // never bare seq (ingest order): the watcher's upload batches land
    // files out of execution order — start is the true source, seq the
    // tiebreak (awesome's orderedLatest, demo run #20 pin)
    expect(params?.order).toEqual(['start:asc', 'seq:asc'])
    w.unmount()
  })

  it('the status row: ONE control with FILLED count badges + the inline Sort-by trigger (P1-9)', async () => {
    const { w } = await mountReport()
    // badges carry the status color (no dot spans anymore)
    const badges = w.findAll('.rp-badge')
    expect(badges.length).toBe(5) // Total Failed Broken Passed Skipped
    expect(badges[0]!.classes()).toContain('total')
    expect(badges[1]!.classes()).toContain('failed')
    // badges carry the status color — no dot spans in the status row
    // (the verdict chip elsewhere in the header keeps its own dot)
    expect(w.find('.rp-statusrow .tor-status-dot').exists()).toBe(false)
    // the Sort-by trigger rides INLINE at the quick-row's right end (the
    // full-width Order row is gone)
    const sort = w.find('[data-testid="report-order"]')
    expect(sort.exists()).toBe(true)
    expect(sort.element.closest('.rp-quick')).not.toBeNull()
    expect(w.find('.rp-orderrow').exists()).toBe(false)
    // its menu flips the order and refetches with the new key
    await sort.trigger('click')
    await flushPromises()
    const nameAsc = w.find('[data-testid="order-name:asc"]')
    expect(nameAsc.exists()).toBe(true)
    await nameAsc.trigger('click')
    await flushPromises()
    const listCalls = apiMock.mock.calls.filter(([u]) =>
      String(u).includes(`/testruns/${TESTRUN}/results`) && !String(u).includes('/tree') && !String(u).includes('/attachments'))
    const params = (listCalls.at(-1)![1] as { params?: { order?: string[] } })?.params
    expect(params?.order).toEqual(['name:asc'])
    w.unmount()
  })

  it('search switches to the flat list and matches names; tag tokens render as chips IN the bar', async () => {
    const { w } = await mountReport()
    const input = w.find('[data-testid="report-search"]')
    await input.setValue('login')
    await flushPromises()
    // flat mode: the tree hides, the flat rows carry the matches
    expect(w.find('.rp-flat').exists()).toBe(true)
    expect(w.findAll('.rp-flat .trow').length).toBe(1)
    expect(w.find('.rp-flat').text()).toContain('test_login')

    // a tag token becomes a chip inside the bar; it filters by label
    await input.setValue('env:staging')
    await flushPromises()
    expect(w.find('.rp-tagchip').exists()).toBe(true)
    expect(w.findAll('.rp-flat .trow').length).toBe(2) // both carry env:staging
    // the chip × removes the token
    await w.find('.rp-tagchip-x').trigger('click')
    await flushPromises()
    expect(w.find('.rp-tagchip').exists()).toBe(false)
    w.unmount()
  })

  it('the tags menu lists the run’s label vocabulary and adds a chip', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="report-tags-btn"]').trigger('click')
    await flushPromises()
    const items = w.findAll('.rp-search .rp-pop-item')
    expect(items.length).toBeGreaterThan(0)
    expect(items[0]!.text()).toContain('env:staging')
    await items[0]!.trigger('click')
    await flushPromises()
    expect(w.find('.rp-tagchip').text()).toContain('env:staging')
    w.unmount()
  })

  it('the Transition dropdown derives kinds from case history and filters the flat list', async () => {
    const { w } = await mountReport()
    await w.find('[data-testid="quick-transition"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="transition-regressed"]').trigger('click')
    await flushPromises()
    // case history was consulted (bounded fan-out over the results' cases)
    const histCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/testcases/') && String(u).includes('/results'))
    expect(histCalls.length).toBeGreaterThan(0)
    // ra (failed now, prior passed) is the regressed one
    expect(w.findAll('.rp-flat .trow').length).toBe(1)
    expect(w.find('.rp-flat').text()).toContain('test_login')
    w.unmount()
  })
})

describe('hide — 3-dot menu, ALWAYS a confirmation, navigate to the overview', () => {
  it('the menu holds Hide and NEVER delete; hiding confirms then lands on the run overview', { timeout: 90_000 }, async () => {
    const { w, router } = await mountReport()
    // the menu options: awesome/fullsize/external/hide — no delete
    const text = w.text()
    expect(text).not.toContain('Delete run')

    // open the menu → Hide → the confirmation dialog appears FIRST
    await w.find('[data-testid="report-menu"]').trigger('click')
    await flushPromises()
    // NDropdown portals its options; drive the handler via the menu API
    // (the menu item is a portal node — assert the dialog contract after
    // the store-level action instead of clicking portaled DOM)
    const view = w.vm as unknown as { onMenu?: (k: string) => void }
    expect(typeof view.onMenu).toBe('function')
    ;(view as { onMenu: (k: string) => void }).onMenu('hide')
    await flushPromises()
    // NModal teleports to body — the dialog lives OUTSIDE w's subtree
    expect(document.body.querySelector('[data-testid="hide-confirm"]')).not.toBeNull()
    expect(document.body.querySelector('[data-testid="hide-cancel"]')).not.toBeNull()

    // cancel first: nothing happened (the dialog lives at body level)
    ;(document.body.querySelector('[data-testid="hide-cancel"]') as HTMLElement).click()
    await flushPromises()
    expect(document.body.querySelector('[data-testid="hide-confirm"]')).toBeNull()
    expect(apiMock.mock.calls.some(([u, o]) => String(u).includes('/hide') && !!o)).toBe(false)

    // again → confirm: the POST fires, then the overview route
    ;(view as { onMenu: (k: string) => void }).onMenu('hide')
    await flushPromises()
    ;(document.body.querySelector('[data-testid="hide-confirm"]') as HTMLElement).click()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const hideCall = apiMock.mock.calls.find(([u, o]) => String(u).endsWith(`/testruns/${TESTRUN}/hide`) && !!o)
    expect(hideCall).toBeTruthy()
    expect((hideCall![1] as { method?: string })?.method).toBe('POST')
    // review fix 3: land on the TEST RUNS LIST (never the hidden run's
    // maintainer-gated detail page), via replace — Back must not return
    // to the hidden report
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(router.currentRoute.value.path).toBe(`/projects/${PROJECT}/testruns`)
    w.unmount()
  })
})

describe('beyond-Allure views', () => {
  it('full-size opens a centered dialog with ONLY the details', async () => {
    const { w } = await mountReport(`/projects/${PROJECT}/testruns/${TESTRUN}/report/#rb`)
    await w.find('[data-testid="report-fullsize"]').trigger('click')
    await flushPromises()
    // teleported to body (NModal)
    const dialog = document.body.querySelector('.rp-fullsize')
    expect(dialog).not.toBeNull()
    expect(dialog?.querySelector('[data-testid="fullsize-close"]')).not.toBeNull()
    ;(dialog?.querySelector('[data-testid="fullsize-close"]') as HTMLElement).click()
    await flushPromises()
    expect(document.body.querySelector('.rp-fullsize')).toBeNull()
    w.unmount()
  })

  it('open-external navigates to the chrome-free route', async () => {
    const { w, router } = await mountReport(`/projects/${PROJECT}/testruns/${TESTRUN}/report/#rb`)
    await w.find('[data-testid="report-external"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('report-external')
    expect(router.currentRoute.value.params.resultId).toBe('rb')
    w.unmount()
  })
})

describe('the legacy redirect', () => {
  it('/testruns/{id}/report resolves the project then replaces onto the project-scoped URL (hash preserved)', async () => {
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/report/testorama/summary.json')) return { testorama: { project: PROJECT } }
      return { data: {} }
    })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`/testruns/${TESTRUN}/report/testorama/#rb`)
    const Redirect = (await import('@/views/ReportRedirectView.vue')).default
    const w = mount(Redirect, { global: { plugins: [router] } })
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.path).toBe(`/projects/${PROJECT}/testruns/${TESTRUN}/report`)
    expect(router.currentRoute.value.hash).toBe('#rb')
    w.unmount()
  })

  it('?layout=single#rid maps onto the chrome-free external view', async () => {
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/report/testorama/summary.json')) return { testorama: { project: PROJECT } }
      return { data: {} }
    })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push({ path: `/testruns/${TESTRUN}/report/`, query: { layout: 'single' }, hash: '#rb' })
    const Redirect = (await import('@/views/ReportRedirectView.vue')).default
    const w = mount(Redirect, { global: { plugins: [router] } })
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('report-external')
    expect(router.currentRoute.value.params.resultId).toBe('rb')
    w.unmount()
  })
})

describe('tree initial expansion (task 4.1)', () => {
  it('level 1 groups open; with failures present the tree auto-opens down to the first failure', async () => {
    const { w } = await mountReport()
    await flushPromises()
    // both root groups requested their children (level 1 open)
    const childCalls = apiMock.mock.calls.filter(([u, o]) => {
      const params = (o as { params?: Record<string, string | undefined> } | undefined)?.params
      return String(u).includes('/results/tree') && !!params?.node
    })
    expect(childCalls.length).toBeGreaterThanOrEqual(2)
    // the failing suite's leaves render (the tree opened to them)
    expect(w.find('[data-testid="tree-node-test_login"]').exists()).toBe(true)
    w.unmount()
  })
})
