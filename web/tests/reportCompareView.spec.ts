/**
 * ReportCompareView spec (openspec add-ui-refactor D0.4, rebuild): the
 * dev-only parity harness — BARE (no app chrome: route meta.bare, honored
 * by App.vue's embed shell), three columns [NAV | TESTORAMA | AWESOME],
 * one selection driving both panes:
 *   - nav tree-leaf / list-row click → the composed detail renders INLINE
 *     (no iframe — the embeddable surface) + the awesome frame re-boots
 *     on the same #rid + replaceState mirrors the deep link;
 *   - address-bar hashchange re-resolves + re-syncs (back/forward works);
 *   - a run switch is ONE route navigation that resets selection (the old
 *     #rid belongs to the old run).
 * The honest limitation is structural and stays: the vendored awesome app
 * cannot post back (never forked) — clicks inside it never sync out.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<object>()), // the real buildUrl rides the report cache

  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultItem, TestRunItem, TreeResult } from '@/api/types'

const apiMock = vi.mocked((await import('@/api/client')).api)

const TESTRUN = 'lcmp1'
const RUN2 = 'lcmp2'

const result: ResultItem = {
  id: 'r9f1', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 3, startMs: 100, stopMs: 103, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'test_cart_export_csv',
}

const run: TestRunItem = {
  id: TESTRUN, projectId: 'demo', lifecycle: 'finished', verdict: 'failed',
  createdAt: 1000, counters: { passed: 9, failed: 2, broken: 1, skipped: 1, unknown: 0, total: 13, flaky: 0 }, resultSeq: 13,
}
const run2: TestRunItem = { ...run, id: RUN2, createdAt: 2000 }

const docJson = {
  status: 'passed', name: result.name!, duration: 3, start: 100, stop: 103,
  labels: [], parameters: [], links: [], steps: [], setup: [], teardown: [],
  attachments: [], retries: [],
  testorama: { project: 'demo', caseId: 'case-1', metrics: [] },
}

const treeEnv = (): { data: TreeResult } => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
    children: [
      { type: 'group', key: 'Demo', name: 'Demo', path: 'g:Demo', counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: true },
    ],
    truncated: false, totalChildren: 1, results: 1,
  },
})

const leafEnv = (): { data: TreeResult } => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: 'g:Demo', nodeName: 'Demo',
    children: [
      { type: 'result', key: result.id, name: result.name!, path: `g:Demo/${result.id}`, counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result },
    ],
    truncated: false, totalChildren: 1, results: 1,
  },
})

beforeEach(() => {
  // the detail pane's stores (historyPrefs since L2) require an active
  // pinia — the same bootstrap every other spec carries
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/report/testorama/summary.json')) return { testorama: { project: 'demo' } }
    if (u.includes('/document')) return docJson
    // ORDER MATTERS: the tree/results URLs sit UNDER /testruns/{id}/ — the
    // runs-list branch must not swallow them (it matches by substring)
    if (u.includes('/results/tree') && u.includes('node=g%3ADemo')) return leafEnv()
    if (u.includes('/results/tree')) return treeEnv()
    if (u.includes('/results') && u.includes('id%3D%3D')) return { data: [result] }
    if (u.includes('/api/v1/projects/demo/testruns')) return { data: [run2, run] }
    return { data: {} }
  })
})
afterEach(() => {
  document.body.innerHTML = ''
  window.location.hash = ''
})

const { createRouter, createMemoryHistory } = await import('vue-router')
const { default: ResultsTreeSidebar } = await import('@/components/report/ResultsTreeSidebar.vue')
const { routes } = await import('@/router/routes')

async function mountCompare(path: string) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const Compare = (await import('@/views/ReportCompareView.vue')).default
  const w = mount(Compare, { global: { plugins: [router] } })
  await flushPromises()
  return { w, router }
}

function awesomeFrame(w: ReturnType<typeof mount>) {
  return w.findAll('iframe').find((f) => f.attributes('src')?.includes('/report/awesome/'))
}

describe('the bare-route contract', () => {
  it('report-compare carries meta.bare (the fullscreen harness); the report route is DERIVED bare (?nav=0, item 2)', () => {
    const r = routes.find((x) => x.name === 'report-compare')
    expect(r?.meta?.bare).toBe(true)
    // the legacy style mounts redirect (add-report-redesign URL law) —
    // they are NOT bare (the redirect view renders in the app shell
    // until it lands on the bare report route)
    expect(routes.find((x) => x.name === 'report-legacy-testorama')?.meta?.bare).toBeUndefined()
    // the report route itself carries NO meta.bare anymore
    // (add-report-refinements item 2): the shell stays ON by default and
    // ?nav=0 derives bare in App.vue — the ?embed=1 pattern, per-URL
    expect(routes.find((x) => x.name === 'testrun-report')?.meta?.bare).toBeUndefined()
    expect(routes.find((x) => x.name === 'report-external')?.meta?.bare).toBe(true)
  })

  it('the embed shell serves bare routes AND the report ?nav=0 (no sidenav/topbar)', () => {
    // jsdom does not run SFC styles, so pin the contract at its source
    // (scrollLaw's rule-pinning pattern): the bare check must include
    // route.meta.bare AND the derived report ?nav=0 (vitest's cwd is web/).
    // The S-N chrome-flag table (§7.4) moved the clauses from App.vue
    // into lib/chromeFlags.ts — pin them there, and App.vue's read of
    // the table (chromeOf)
    const flags = readFileSync(resolve(process.cwd(), 'src/lib/chromeFlags.ts'), 'utf8')
    expect(flags).toContain("q(route, 'embed') === '1'")
    expect(flags).toContain('route.meta?.bare === true')
    expect(flags).toContain("name === 'testrun-report' && q(route, 'nav') === '0'")
    const appVue = readFileSync(resolve(process.cwd(), 'src/App.vue'), 'utf8')
    expect(appVue).toContain('chromeOf(route)')
  })
})

describe('ReportCompareView — the three-column harness', () => {
  it('renders NAV (run selector + tree + list), the inline TESTORAMA detail, the AWESOME frame', { timeout: 30000 }, async () => {
    const { w } = await mountCompare(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
    expect(w.find('[data-testid="compare-nav"]').exists()).toBe(true)
    expect(w.find('[data-testid="results-tree-sidebar"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-run-select"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-nav-list"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-pane-testorama"]').exists()).toBe(true)
    // the composed detail is INLINE — the tor pane holds NO iframe
    expect(w.find('[data-testid="compare-pane-testorama"] iframe').exists()).toBe(false)
    expect(awesomeFrame(w)).toBeTruthy()
    w.unmount()
  })

  it('boot #rid: resolves by-id (project boot first) and boots both panes onto it', async () => {
    window.location.hash = `#${result.id}`
    const { w } = await mountCompare(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
    // the one-row fetch ran (id== filter — beyond the loaded list)
    const idFetch = apiMock.mock.calls.filter(
      ([, o]) => (o as { params?: { filter?: string } })?.params?.filter === `id==${result.id}`,
    )
    expect(idFetch.length).toBeGreaterThan(0)
    // tor pane: the detail INLINE; awesome pane: same #rid
    expect(w.find('[data-testid="compare-pane-testorama"] [data-testid="composed-result-detail"]').exists()).toBe(true)
    expect(awesomeFrame(w)?.attributes('src')).toBe(`/testruns/${TESTRUN}/report/awesome/#${result.id}`)
    w.unmount()
  })

  it('a nav list click selects: detail inline + awesome re-booted on #rid + replaceState mirror', async () => {
    const replace = vi.spyOn(window.history, 'replaceState').mockImplementation(() => {})
    const { w } = await mountCompare(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
    // drill: group node → list row
    await w.find('[data-testid="tree-node-Demo"] .tnode-name').trigger('click')
    await flushPromises()
    await w.find(`[data-testid="cmp-result-${result.id}"]`).trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="compare-pane-testorama"] [data-testid="composed-result-detail"]').exists()).toBe(true)
    expect(awesomeFrame(w)?.attributes('src')).toBe(`/testruns/${TESTRUN}/report/awesome/#${result.id}`)
    expect(String(replace.mock.calls.at(-1)?.[2])).toBe(`#${result.id}`)
    replace.mockRestore()
    w.unmount()
  })

  it('a tree RESULT leaf selects too (the tree alone can drive both panes)', async () => {
    const replace = vi.spyOn(window.history, 'replaceState').mockImplementation(() => {})
    const { w } = await mountCompare(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
    // the sidebar auto-opens a single root group — the result leaf sits
    // expanded under it; clicking ITS name selects the result directly
    const leaf = w.find(`[data-testid="tree-node-${result.name}"] .tnode-name`)
    expect(leaf.exists()).toBe(true)
    await leaf.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="compare-pane-testorama"] [data-testid="composed-result-detail"]').exists()).toBe(true)
    expect(awesomeFrame(w)?.attributes('src')).toBe(`/testruns/${TESTRUN}/report/awesome/#${result.id}`)
    expect(String(replace.mock.calls.at(-1)?.[2])).toBe(`#${result.id}`)
    replace.mockRestore()
    w.unmount()
  })

  it('an address-bar hashchange re-syncs both panes (back/forward channel)', async () => {
    const { w } = await mountCompare(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
    expect(awesomeFrame(w)?.attributes('src')).not.toContain('#')
    window.location.hash = `#${result.id}`
    window.dispatchEvent(new HashChangeEvent('hashchange'))
    await flushPromises()
    expect(w.find('[data-testid="compare-pane-testorama"] [data-testid="composed-result-detail"]').exists()).toBe(true)
    expect(awesomeFrame(w)?.attributes('src')).toBe(`/testruns/${TESTRUN}/report/awesome/#${result.id}`)
    w.unmount()
  })

  it('a run switch is one route navigation: selection cleared, panes re-booted for the new run', async () => {
    const { w, router } = await mountCompare(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
    // select first
    await w.find('[data-testid="tree-node-Demo"] .tnode-name').trigger('click')
    await flushPromises()
    await w.find(`[data-testid="cmp-result-${result.id}"]`).trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="composed-result-detail"]').exists()).toBe(true)
    // the selector's navigation (switchRun does exactly this push)
    await router.push({ name: 'report-compare', params: { testrunId: RUN2 } })
    await flushPromises()
    expect(w.find('[data-testid="composed-result-detail"]').exists()).toBe(false)
    expect(awesomeFrame(w)?.attributes('src')).toBe(`/testruns/${RUN2}/report/awesome/`)
    // the new run's boot ran (its own summary fetch)
    expect(apiMock.mock.calls.some(([u]) => String(u).includes(`/testruns/${RUN2}/report/testorama/summary.json`))).toBe(true)
    w.unmount()
  })
})

describe('the list head’s count (fix-loading-states R1)', () => {
  it('a group reached from a test states no "0" while its read is out, or after it failed', async () => {
    const { w } = await mountCompare(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
    let fail!: (e: Error) => void
    const read = new Promise<never>((_, reject) => (fail = reject))
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((url, opts) =>
      String(url).includes('/results/tree') && opts?.params?.limit === 200 ? read : healthy(url, opts),
    )
    // the synthetic parent a selected test announces carries zero counters
    w.findComponent(ResultsTreeSidebar).vm.$emit('select-parent', {
      type: 'group', key: 'Demo', name: 'Demo', path: 'g:Demo', expandable: true,
      counters: { total: 0, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 },
    })
    await flushPromises()
    expect(w.find('.nav-list-count').exists()).toBe(false)
    fail(new Error('down'))
    await flushPromises()
    expect(w.find('[data-testid="compare-nav-list"]').text()).toContain('down')
    expect(w.find('.nav-list-count').exists()).toBe(false)
    w.unmount()
  })
})
