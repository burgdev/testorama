/**
 * Compare entry points spec (openspec add-result-compare, review fix
 * round): the two selection sources beyond the deep link —
 *   - finding 3b: the detail pane's MATRIX tab pairs same-testrun
 *     parameter siblings (shared fullName inside one run; retries stay
 *     in the Retries tab), each row a vs-link carrying the single
 *     ?run= param
 *   - finding 3c: the runs results list picks TWO rows (checkbox
 *     column) and Compare navigates to the side-by-side view — FIFO
 *     beyond two, the pick never opens the report pane, and a testrun
 *     switch clears the picks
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
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultDetail, ResultItem } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')

const result: ResultItem = {
  id: 'r1', caseId: 'case-9', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100,
  name: 'test_login_matrix[chromium-alice]', fullName: 'test_demo#test_login_matrix',
}

const doc: ResultDetail = {
  id: 'r1',
  name: 'test_login_matrix[chromium-alice]',
  fullName: 'test_demo#test_login_matrix',
  status: 'failed',
  start: 100, stop: 105, duration: 5,
  labels: [], groupedLabels: {},
  parameters: [{ name: 'browser', value: 'chromium' }, { name: 'user', value: 'alice' }],
  links: [], steps: [], setup: [], teardown: [],
  error: { message: 'boom' },
  history: [], retries: [], breadcrumbs: [],
  attachments: [],
  testCase: { id: 'case-9' },
  testorama: { project: 'demo', caseId: 'case-9', metrics: [] },
}

afterEach(() => {
  document.body.innerHTML = ''
})

describe('ComposedResultDetail — Matrix tab (same-run param siblings)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      for (const [k, v] of Object.entries(opts?.params ?? {})) {
        if (v !== undefined) eff.searchParams.set(k, String(v))
      }
      const u = eff.toString()
      if (u.includes('/data/test-results/')) return doc
      if (u.includes('/testruns/l1/results')) {
        // the matrix fetch: same fullName inside the run
        expect(u).toContain('filter=full_name%3D%3D%27test_demo%23test_login_matrix%27')
        const sibling = (id: string, name: string, retryOf = '', status: 'passed' | 'failed' = 'passed'): ResultItem =>
          ({ ...result, id, name, retryOf, status })
        return {
          data: [
            result, // the current result — excluded
            sibling('r9', 'test_login_matrix[chromium-bob]'),
            sibling('r10', 'test_login_matrix[chromium-carol]'),
            { ...result, id: 'r-retry', retryOf: 'r1' }, // retry — excluded (Retries tab owns it)
            sibling('r11', 'test_login_matrix[firefox-bob]', '', 'failed'),
          ],
        }
      }
      if (u.includes('/testcases/case-9/results')) return { data: [] }
      if (u.includes('/metrics/series')) return { data: { series: [] } }
      return { data: {} }
    })
  })

  it('lists same-run siblings (not self, not retries) with vs-links carrying ?run=', { timeout: 90_000 }, async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects/demo/testruns/l1')
    const ComposedResultDetail = (await import('@/components/report/ComposedResultDetail.vue')).default
    const w = mount(ComposedResultDetail, {
      props: { project: 'demo', testrunId: 'l1', result },
      global: { plugins: [router] },
    })
    await flushPromises()

    await w.find('[data-testid="detail-tab-matrix"]').trigger('click')
    await flushPromises()

    const matrix = w.find('[data-testid="composed-matrix"]')
    expect(matrix.exists()).toBe(true)
    const rows = matrix.findAll('li')
    expect(rows.length).toBe(3) // bob, carol, firefox-bob — self + retry excluded
    expect(matrix.text()).toContain('test_login_matrix[chromium-bob]')
    expect(matrix.text()).toContain('test_login_matrix[firefox-bob]')
    expect(matrix.text()).not.toContain('test_login_matrix[chromium-alice]')

    // the vs link: left = current result, right = sibling, single ?run=
    const vs = w.find('[data-testid="matrix-vs-r9"]')
    expect(vs.exists()).toBe(true)
    const href = vs.attributes('href')!
    expect(href).toContain('/projects/demo/compare')
    expect(href).toContain(`left=${encodeURIComponent(result.id)}`)
    expect(href).toContain('right=r9')
    expect(href).toContain('run=l1')
    w.unmount()
  })
})

describe('TestRunDetailView — two-row compare selection in the results list', () => {
  const r = (id: string, name: string, status: 'passed' | 'failed' = 'passed'): ResultItem =>
    ({ ...result, id, name, fullName: name, status })

  beforeEach(() => {
    setActivePinia(createPinia())
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/testruns/l1/results')) {
        return { data: [r('ra', 'test_a'), r('rb', 'test_b', 'failed'), r('rc', 'test_c')], page: { total: 3 } }
      }
      if (u.endsWith('/testruns/l1') || u.includes('/testruns/l1?')) {
        return {
          data: {
            id: 'l1', projectId: 'demo', lifecycle: 'finished', verdict: 'failed',
            createdAt: 1000, properties: {}, counters: { passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 3 }, resultSeq: 3,
          },
        }
      }
      if (u.includes('/report') && !u.includes('/report/')) {
        return { data: { mode: 'embedded', available: true } }
      }
      return { data: {} }
    })
  })

  async function mountRuns() {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects/demo/testruns/l1')
    // NOTE: we do not assert on currentRoute after the Compare click —
    // resolving the compare route's LAZY component from inside a
    // dispatched event stalls in jsdom/vite-node (verified with a
    // minimal inline component). Spying push proves the navigation
    // TARGET — the route name + the left/right/run query — which is the
    // button's contract; the deep link itself is covered by the
    // CompareResultsView spec.
    const pushSpy = vi.fn()
    router.push = pushSpy as unknown as typeof router.push
    const TestRunDetailView = (await import('@/views/TestRunDetailView.vue')).default
    const w = mount(TestRunDetailView, { global: { plugins: [router] } })
    await flushPromises()
    return { w, router, pushSpy }
  }

  it('picking two rows enables Compare, which navigates with left/right/run', async () => {
    const { w, router, pushSpy } = await mountRuns()
    // no pick UI until a row is checked
    expect(w.find('[data-testid="compare-pick"]').exists()).toBe(false)

    // one pick: visible but not ready
    await w.find('[data-testid="cmp-check-ra"]').setValue(true)
    expect(w.find('[data-testid="compare-pick"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-go"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-testid="compare-pick"]').text()).toContain('1/2')
    // checking a box must NOT open the report pane (click is stopped)
    expect(router.currentRoute.value.query.r).toBeUndefined()

    // second pick: ready → Compare navigates to the side-by-side route
    await w.find('[data-testid="cmp-check-rb"]').setValue(true)
    expect(w.find('[data-testid="compare-go"]').attributes('disabled')).toBeUndefined()
    expect(w.find('[data-testid="compare-pick"]').text()).toContain('2/2')

    await w.find('[data-testid="compare-go"]').trigger('click')
    expect(pushSpy).toHaveBeenCalledTimes(1)
    expect(pushSpy).toHaveBeenCalledWith({
      name: 'compare-results',
      params: { project: 'demo' },
      query: { left: 'ra', right: 'rb', run: 'l1' },
    })
    w.unmount()
  })

  it('is FIFO beyond two — the third pick drops the first', async () => {
    const { w, pushSpy } = await mountRuns()
    await w.find('[data-testid="cmp-check-ra"]').setValue(true)
    await w.find('[data-testid="cmp-check-rb"]').setValue(true)
    await w.find('[data-testid="cmp-check-rc"]').setValue(true)
    expect(w.find('[data-testid="compare-pick"]').text()).toContain('2/2')
    await w.find('[data-testid="compare-go"]').trigger('click')
    expect(pushSpy).toHaveBeenCalledWith({
      name: 'compare-results',
      params: { project: 'demo' },
      query: { left: 'rb', right: 'rc', run: 'l1' },
    })
    w.unmount()
  })

  it('Clear empties the pick; unchecking a row removes just that row', async () => {
    const { w } = await mountRuns()
    await w.find('[data-testid="cmp-check-ra"]').setValue(true)
    await w.find('[data-testid="cmp-check-rb"]').setValue(true)
    await w.find('[data-testid="cmp-check-ra"]').setValue(false)
    expect(w.find('[data-testid="compare-pick"]').text()).toContain('1/2')
    await w.find('[data-testid="compare-clear"]').trigger('click')
    expect(w.find('[data-testid="compare-pick"]').exists()).toBe(false)
    w.unmount()
  })
})
