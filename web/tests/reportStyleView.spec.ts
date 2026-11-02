/**
 * ReportStyleView + report styles lib spec (openspec add-ui-refactor
 * D0.4): the composed style's hash semantics (no hash → full report,
 * nothing selected; #rid → full report with that test selected;
 * ?layout=single#rid → detail-only), the style URL helpers (single
 * source of truth for the namespace), truncated-level caps + load-more
 * (both surfaces), the grouper-switch/debounce contract, and the compare
 * page's frame contract (two frames; sync via postMessage — a frame's
 * hashchange never reaches the parent).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import { awesomeStyleUrl, compareStyleUrl, styleMount, testoramaStyleUrl } from '@/lib/reportStyles'
import type { ResultItem, TreeNode, TreeResult } from '@/api/types'

const apiMock = vi.mocked((await import('@/api/client')).api)

const TESTRUN = 'lstyles1'
const result: ResultItem = {
  id: 'r9f1', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 3, startMs: 100, stopMs: 103, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'test_cart_export_csv',
}

const treeEnv = (name: string): { data: TreeResult } => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
    children: [
      { type: 'group', key: name, name, path: `g:${name}`, counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: true },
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
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined> }) => {
    // serialize params the way the real client does, so path+param matching
    // sees the effective URL
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/report/testorama/summary.json')) {
      return { testorama: { project: 'demo' } }
    }
    if (u.includes('/report') && !u.includes('/report/')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes('/results/tree') && u.includes('node=g%3ADemo')) return leafEnv()
    if (u.includes('/results/tree')) return treeEnv('Demo')
    if (u.includes('/results') && u.includes('id%3D%3D')) {
      return { data: [result], page: { total: 1 } }
    }
    return { data: {} }
  })
})
afterEach(() => {
  document.body.innerHTML = ''
  window.location.hash = ''
})

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')

async function mountStyle(path: string, props: Record<string, unknown> = {}) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const ReportStyleView = (await import('@/views/ReportStyleView.vue')).default
  const w = mount(ReportStyleView, { props, global: { plugins: [router] } })
  await flushPromises()
  return w
}

describe('report styles URL lib', () => {
  it('builds the namespace from one source', () => {
    expect(styleMount(TESTRUN, 'testorama')).toBe(`/testruns/${TESTRUN}/report/testorama/`)
    expect(styleMount(TESTRUN, 'awesome')).toBe(`/testruns/${TESTRUN}/report/awesome/`)
    expect(testoramaStyleUrl(TESTRUN)).toBe(`/testruns/${TESTRUN}/report/testorama/`)
    expect(awesomeStyleUrl(TESTRUN)).toBe(`/testruns/${TESTRUN}/report/awesome/`)
    // 'compare' alone is RESERVED (future comparison features): the dev
    // parity page answers only at its full name
    expect(compareStyleUrl(TESTRUN, 'r1')).toBe(`/testruns/${TESTRUN}/report/compare-awesome-testorama/#r1`)
    expect(compareStyleUrl(TESTRUN)).toBe(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
  })
})

describe('ReportStyleView — hash semantics', () => {
  it('no hash: full report, nothing selected (tree + list render, no detail)', async () => {
    const w = await mountStyle(`/testruns/${TESTRUN}/report/testorama/`)
    expect(w.find('[data-testid="report-style-view"]').exists()).toBe(true)
    expect(w.find('[data-testid="results-tree-sidebar"]').exists()).toBe(true)
    expect(w.find('[data-testid="tree-node-Demo"]').exists()).toBe(true)
    // selecting a tree node loads its leaf list
    await w.find('[data-testid="tree-node-Demo"] .tnode-name').trigger('click')
    await flushPromises()
    expect(w.find(`[data-testid="style-result-${result.id}"]`).exists()).toBe(true)
    // nothing selected: the detail pane shows the hint
    expect(w.find('[data-testid="composed-result-detail"]').exists()).toBe(false)
    w.unmount()
  })

  it('#rid: full report WITH that test selected (fetch-by-id when beyond the list)', async () => {
    window.location.hash = `#${result.id}`
    const w = await mountStyle(`/testruns/${TESTRUN}/report/testorama/`)
    await flushPromises()
    // resolveRid ran the one-row fetch (id== filter, the pane's pattern)
    const idFetch = apiMock.mock.calls.filter(
      ([, o]) => (o as { params?: { filter?: string } })?.params?.filter === `id==${result.id}`,
    )
    expect(idFetch.length).toBeGreaterThan(0)
    expect(w.find('[data-testid="composed-result-detail"]').exists()).toBe(true)
    // selecting from the list updates the hash (deep-linkable, no spam)
    w.unmount()
  })

  it('clicking a result selects it and writes the hash via replaceState', async () => {
    const replace = vi.spyOn(window.history, 'replaceState').mockImplementation(() => {})
    const w = await mountStyle(`/testruns/${TESTRUN}/report/testorama/`)
    await w.find('[data-testid="tree-node-Demo"] .tnode-name').trigger('click')
    await flushPromises()
    await w.find(`[data-testid="style-result-${result.id}"]`).trigger('click')
    expect(w.find('[data-testid="composed-result-detail"]').exists()).toBe(true)
    expect(replace).toHaveBeenCalled()
    expect(String(replace.mock.calls.at(-1)?.[2])).toBe(`#${result.id}`)
    replace.mockRestore()
    w.unmount()
  })

  it('?layout=single#rid: detail-only (the detail standalone, full width)', async () => {
    window.location.hash = `#${result.id}`
    const w = await mountStyle(`/testruns/${TESTRUN}/report/testorama/?layout=single`)
    await flushPromises()
    expect(w.find('[data-testid="report-style-view"]').exists()).toBe(true)
    // single layout: no tree/list chrome, the detail IS the surface
    expect(w.find('[data-testid="results-tree-sidebar"]').exists()).toBe(false)
    expect(w.find('[data-testid="composed-result-detail"]').exists()).toBe(true)
    w.unmount()
  })

  it('embedded (dialog) props override the URL: single layout + resultId, no location writes', async () => {
    const replace = vi.spyOn(window.history, 'replaceState').mockImplementation(() => {})
    const w = await mountStyle('/projects/demo/testruns/l1', { layout: 'single', resultId: result.id })
    await flushPromises()
    expect(w.find('[data-testid="composed-result-detail"]').exists()).toBe(true)
    expect(replace).not.toHaveBeenCalled()
    replace.mockRestore()
    w.unmount()
  })

  it('declares the dialog\u2019s testrun-id prop (route fallback; never a leaked DOM attr)', async () => {
    // a route WITHOUT :testrunId — the prop alone must drive every fetch
    const w = await mountStyle('/projects/demo/testruns/l1', {
      layout: 'full',
      resultId: undefined,
      testrunId: TESTRUN,
    })
    await flushPromises()
    const summary = apiMock.mock.calls.find(([u]) => String(u).includes('/report/testorama/summary.json'))
    expect(summary).toBeTruthy()
    expect(String(summary![0])).toBe(`/testruns/${TESTRUN}/report/testorama/summary.json`)
    // the undeclared-prop leak: an attr on the root element (review F4)
    expect(w.find('[data-testid="report-style-view"]').attributes()).not.toHaveProperty('testrunid')
    w.unmount()
  })
})

describe('ReportStyleView — truncated tree levels', () => {
  const result2: ResultItem = { ...result, id: 'r9f2', name: 'test_other' }
  const leafNode = (r: ResultItem): TreeNode => ({
    type: 'result', key: r.id, name: r.name!, path: `g:Demo/${r.id}`,
    counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
    expandable: false, result: r,
  })

  /** limit-aware tree mock: 200 → truncated (1 of 2), 1000 → complete */
  function mockTruncating() {
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined> }) => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      for (const [k, v] of Object.entries(opts?.params ?? {})) {
        if (v !== undefined) eff.searchParams.set(k, String(v))
      }
      const u = eff.toString()
      if (u.includes('/report/testorama/summary.json')) return { testorama: { project: 'demo' } }
      if (u.includes('/results/tree')) {
        const big = u.includes('limit=1000')
        if (u.includes('node=g%3ADemo')) {
          return {
            data: {
              groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: 'g:Demo', nodeName: 'Demo',
              children: big ? [leafNode(result), leafNode(result2)] : [leafNode(result)],
              truncated: !big, totalChildren: 2, results: 2,
            },
          }
        }
        return {
          data: {
            groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
            children: [
              { type: 'group', key: 'Demo', name: 'Demo', path: 'g:Demo', counters: { total: 2, passed: 2, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: true },
              ...(big
                ? [{ type: 'group' as const, key: 'Other', name: 'Other', path: 'g:Other', counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: true }] 
                : []),
            ],
            truncated: !big, totalChildren: 2, results: big ? 3 : 2,
          },
        }
      }
      return { data: {} }
    })
  }

  it('the sidebar surfaces showing-N-of-M + load-more (root and expanded levels)', async () => {
    mockTruncating()
    const w = await mountStyle(`/testruns/${TESTRUN}/report/testorama/`)
    // root level truncated (1 of 2); the single child auto-opened, so its
    // level truncated too — both carry the honest indicator
    const cap = w.find('[data-testid="tree-cap"]')
    expect(cap.exists()).toBe(true)
    expect(cap.text()).toContain('showing 1 of 2')
    expect(w.find('[data-testid="tree-node-cap-0"]').exists()).toBe(true)
    // load-more refetches the ROOT at the higher limit (server max 1000)
    await w.find('[data-testid="tree-cap-more"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="tree-cap"]').exists()).toBe(false)
    expect(w.find('[data-testid="tree-node-Other"]').exists()).toBe(true)
    w.unmount()
  })

  it('the results list surfaces the cap + load-more of the selected node', async () => {
    mockTruncating()
    const w = await mountStyle(`/testruns/${TESTRUN}/report/testorama/`)
    await w.find('[data-testid="tree-node-Demo"] .tnode-name').trigger('click')
    await flushPromises()
    const cap = w.find('[data-testid="style-list-cap"]')
    expect(cap.exists()).toBe(true)
    expect(cap.text()).toContain('showing 1 of 2')
    await w.find('[data-testid="style-list-more"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="style-list-cap"]').exists()).toBe(false)
    expect(w.find(`[data-testid="style-result-${result2.id}"]`).exists()).toBe(true)
    w.unmount()
  })
})

describe('ReportStyleView — grouper moves', () => {
  it('a custom-label switch drops the stale list immediately; the refetch debounces (~300ms)', async () => {
    const w = await mountStyle(`/testruns/${TESTRUN}/report/testorama/`)
    await w.find('[data-testid="tree-node-Demo"] .tnode-name').trigger('click')
    await flushPromises()
    expect(w.find(`[data-testid="style-result-${result.id}"]`).exists()).toBe(true)

    vi.useFakeTimers()
    try {
      const input = w.find('[data-testid="tree-custom-label"]')
      await input.setValue('env')
      await input.setValue('envx')
      await input.setValue('env')
      // the stale list is GONE the moment the grouper moves (select(null))
      expect(w.find(`[data-testid="style-result-${result.id}"]`).exists()).toBe(false)
      expect(w.text()).toContain('Pick a group')
      // …and the refetch fires ONCE per typing pause, not per keystroke
      // (the root load's auto-open of a single group may add its one
      // child-level fetch — only the ROOT loads are debounced)
      await vi.advanceTimersByTimeAsync(400)
      const treeCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree'))
      const labelRootLoads = treeCalls.filter(([, o]) => {
        const p = (o as { params?: Record<string, string | undefined> })?.params
        return p?.group_by === 'label.env' && p?.node === undefined
      })
      expect(labelRootLoads).toHaveLength(1)
      const params = (treeCalls.at(-1)![1] as { params?: Record<string, string> })?.params
      expect(params?.group_by).toBe('label.env')
    } finally {
      vi.useRealTimers()
    }
    w.unmount()
  })
})

describe('ReportStyleView — frame sync (compare page embed)', () => {
  it('selecting inside a frame posts the rid to the parent (hashchange never crosses frames)', async () => {
    const replace = vi.spyOn(window.history, 'replaceState').mockImplementation(() => {})
    const postMessage = vi.fn()
    const ownParent = Object.getOwnPropertyDescriptor(window, 'parent')
    Object.defineProperty(window, 'parent', { value: { postMessage }, configurable: true })
    try {
      const w = await mountStyle(`/testruns/${TESTRUN}/report/testorama/`)
      await w.find('[data-testid="tree-node-Demo"] .tnode-name').trigger('click')
      await flushPromises()
      await w.find(`[data-testid="style-result-${result.id}"]`).trigger('click')
      expect(postMessage).toHaveBeenCalledTimes(1)
      expect(postMessage.mock.calls[0]![0]).toEqual({ type: 'testorama-report-selection', rid: result.id })
      expect(postMessage.mock.calls[0]![1]).toBe(window.location.origin)
      w.unmount()
    } finally {
      if (ownParent) Object.defineProperty(window, 'parent', ownParent)
      replace.mockRestore()
    }
  })
})

describe('ReportCompareView — the dev parity page', () => {
  it('renders both styles side-by-side with the same hash', async () => {
    window.location.hash = '#r9f1'
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
    const Compare = (await import('@/views/ReportCompareView.vue')).default
    const w = mount(Compare, { global: { plugins: [router] } })
    await flushPromises()
    const awesome = w.findAll('iframe').find((f) => f.attributes('src')?.includes('/report/awesome/'))
    const tor = w.find('[data-testid="compare-frame-testorama"]')
    expect(awesome?.attributes('src')).toBe(`/testruns/${TESTRUN}/report/awesome/#r9f1`)
    expect(tor.attributes('src')).toBe(`/testruns/${TESTRUN}/report/testorama/#r9f1`)
    w.unmount()
  })

  it('a selection message from the testorama frame re-syncs the awesome frame (replaceState never crosses frames)', async () => {
    window.location.hash = '#r9f1'
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`/testruns/${TESTRUN}/report/compare-awesome-testorama/`)
    const Compare = (await import('@/views/ReportCompareView.vue')).default
    const w = mount(Compare, { global: { plugins: [router] } })
    await flushPromises()
    const tor = w.find('[data-testid="compare-frame-testorama"]')
    const torBefore = tor.attributes('src')
    // our style view posts its selection to the parent (the only real
    // frame→parent channel: replaceState/hashchange inside the iframe
    // never fires the parent's hashchange)
    window.dispatchEvent(
      new MessageEvent('message', {
        origin: window.location.origin,
        data: { type: 'testorama-report-selection', rid: 'r2' },
      }),
    )
    await flushPromises()
    const awesome = w.findAll('iframe').find((f) => f.attributes('src')?.includes('/report/awesome/'))
    expect(awesome?.attributes('src')).toBe(`/testruns/${TESTRUN}/report/awesome/#r2`)
    // the frame that ORIGINATED the selection is not rebooted by it
    expect(tor.attributes('src')).toBe(torBefore)
    w.unmount()
  })
})
