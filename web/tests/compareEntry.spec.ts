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
 *
 * add-report-v3 C7: the legacy-redirect ruling for the front door
 * (CompareEntryView — the compare spec's "the old ?left&right
 * redirects in", refined per the C5+C6 critic's F3): cross-run links
 * redirect INTO the run-pairing page; same-run pairs keep the direct
 * view (base==current is refused server-side); a failed lookup falls
 * back to the direct view.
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
      if (u.includes('/document')) {
        // the viewed doc + the SIBLINGS' docs (fix-compare-unified 1b:
        // the matrix rows hydrate parameters + labels from the docs —
        // the list wire carries neither)
        const rid = (u.match(/\/results\/([^/]+)\/document/) ?? [])[1]
        if (rid === 'r9')
          return { ...doc, id: 'r9', name: 'test_login_matrix[chromium-bob]', parameters: [{ name: 'browser', value: 'chromium' }, { name: 'user', value: 'bob' }], labels: [{ name: 'platform', value: 'linux' }], groupedLabels: {} }
        if (rid === 'r10')
          return { ...doc, id: 'r10', name: 'test_login_matrix[chromium-carol]', parameters: [{ name: 'browser', value: 'chromium' }, { name: 'user', value: 'carol' }] }
        if (rid === 'r11')
          return { ...doc, id: 'r11', name: 'test_login_matrix[firefox-bob]', parameters: [{ name: 'browser', value: 'firefox' }, { name: 'user', value: 'bob' }] }
        return doc
      }
      if (u.includes('/testruns/l1/results')) {
        // the matrix fetch: same fullName inside the run — the rows
        // carry the parameters FIELD now (M3's backend field: the
        // table reads the wire, never per-sibling docs)
        expect(u).toContain('filter=full_name%3D%3D%27test_demo%23test_login_matrix%27')
        const sibling = (id: string, name: string, params: { name: string; value: string }[], retryOf = '', status: 'passed' | 'failed' = 'passed'): ResultItem =>
          ({ ...result, id, name, retryOf, status, parameters: params })
        return {
          data: [
            { ...result, parameters: [{ name: 'browser', value: 'chromium' }, { name: 'user', value: 'alice' }] }, // the current result — included as Base
            sibling('r9', 'test_login_matrix[chromium-bob]', [{ name: 'browser', value: 'chromium' }, { name: 'user', value: 'bob' }]),
            sibling('r10', 'test_login_matrix[chromium-carol]', [{ name: 'browser', value: 'chromium' }, { name: 'user', value: 'carol' }]),
            { ...result, id: 'r-retry', retryOf: 'r1' }, // retry — excluded (Retries tab owns it)
            sibling('r11', 'test_login_matrix[firefox-bob]', [{ name: 'browser', value: 'firefox' }, { name: 'user', value: 'bob' }], '', 'failed'),
          ],
        }
      }
      if (u.includes('/testcases/case-9/results')) return { data: [] }
      if (u.includes('/metrics/series')) return { data: { series: [] } }
      return { data: {} }
    })
  })

  it('lists same-run siblings (self included as base, retries out) in the parameter table, links carrying ?run=', { timeout: 90_000 }, async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/spaces/general/projects/demo/testruns/l1')
    const ComposedResultDetail = (await import('@/components/report/ComposedResultDetail.vue')).default
    const w = mount(ComposedResultDetail, {
      props: { project: 'demo', testrunId: 'l1', result },
      global: { plugins: [router] },
    })
    await flushPromises()

    // M5: the variant fetch fired WITH the doc — the count badge rides
    // the tab strip before any click. fix-history-matrix: the badge
    // counts the RENDERED rows (the deduped combinations with the
    // current variant included — 3 siblings + self = 4)
    const matrixTab = w.find('[data-testid="detail-tab-matrix"]')
    expect(matrixTab.attributes('disabled')).toBeUndefined()
    expect(matrixTab.text()).toContain('4')
    // the fetch happened exactly once (the upfront trigger + the
    // fetched-key guard — never once per click; the DOC mount route
    // /results/{rid}/document is not the sibling list) — and it opts
    // into the parameters field (M3's backend field)
    const siblingCalls = apiMock.mock.calls
      .filter(([u]) => String(u).includes('/testruns/l1/results') && !String(u).includes('/document'))
    expect(siblingCalls).toHaveLength(1)
    expect(String(siblingCalls[0]?.[1]?.params?.fields ?? '')).toBe('parameters')

    await w.find('[data-testid="detail-tab-matrix"]').trigger('click')
    await flushPromises()

    // S5: the SAME ParamVariantTable the shell's matrix mode renders —
    // the CURRENT variant included and marked base (4 rows: self +
    // bob + carol + firefox-bob; the retry never renders)
    const matrix = w.find('[data-testid="composed-matrix"]')
    expect(matrix.exists()).toBe(true)
    const rows = matrix.findAll('tr[data-testid^="pvt-row-"]')
    expect(rows.length).toBe(4)
    // the varying param is the column; the constant collapses to the
    // Shared caption (M3: browser varies, user does not on chromium
    // rows — user=bob/carol varies too, so both vary here)
    expect(matrix.text()).toContain('browser')
    expect(matrix.text()).toContain('firefox')
    // item 1b + S5: the test NAME is never repeated — the parameter
    // values ARE the row
    expect(matrix.text()).not.toContain('test_login_matrix[chromium-bob]')
    // the current row carries the CURRENT mark (fix-history-matrix:
    // the tab names the base 'current' — the viewed variant), never a
    // compare link
    expect(matrix.find('[data-testid="pvt-row-r1"]').text()).toContain('current')
    expect(matrix.find('[data-testid="pvt-row-r1"]').classes()).toContain('base')
    expect(matrix.find('[data-testid="matrix-compare-r1"]').exists()).toBe(false)

    // M6+M7 (retargeted by M1): the compare entry is the first-cell
    // icon button (a real router-link) into the UNIFIED SHELL's matrix
    // mode — anchor = the current result (the base by default), target
    // = the sibling (#rid), and the ORIGINATING TAB rides the query
    const cmp = w.find('[data-testid="matrix-compare-r9"]')
    expect(cmp.exists()).toBe(true)
    expect(cmp.element.tagName).toBe('A')
    expect(cmp.attributes('aria-label')).toBe('Compare with this variant')
    const href = cmp.attributes('href')!
    expect(href).toContain('/spaces/general/projects/demo/compare/matrix')
    expect(href).toContain(`result=${encodeURIComponent(result.id)}`)
    expect(href).toContain('run=l1')
    expect(href).toContain('tab=matrix')
    expect(href.endsWith('#r9')).toBe(true)
    w.unmount()
  })
})

describe('CompareEntryView — the legacy front door routes into the unified shell (/projects/:p/compare?left&right)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return doc
      return { data: [] }
    })
  })

  async function mountEntry(path: string, warmRoute?: string) {
    const router = createRouter({ history: createMemoryHistory(), routes })
    // warm the LAZY route record when the rail navigates onto one: jsdom
    // + vite-node stall resolving a lazy component from inside a
    // component's mounted flow (the spec's standing NOTE) — resolving
    // the record once up front caches it; the redirect itself then
    // navigates for real
    if (warmRoute) {
      await router.push(warmRoute)
      await router.push('/spaces/general/projects/demo/compare')
    }
    await router.push(path)
    const CompareEntryView = (await import('@/views/CompareEntryView.vue')).default
    const w = mount(CompareEntryView, { global: { plugins: [router] } })
    await flushPromises()
    await flushPromises()
    return { w, router }
  }

  it('a cross-run pair routes into HISTORY mode (opus M2): anchor+base = left (the viewed run), target = right (#rid)', async () => {
    const { w, router } = await mountEntry(
      '/spaces/general/projects/demo/compare?left=rA&right=rB&leftRun=l1&rightRun=l2',
      '/spaces/general/projects/demo/compare/history',
    )
    const r = router.currentRoute.value
    expect(r.name).toBe('compare-mode')
    expect(r.params.mode).toBe('history')
    expect(r.query.run).toBe('l1')
    expect(r.query.result).toBe('rA')
    expect(r.query.base).toBe('rA')
    expect(r.hash).toBe('#rB')
    w.unmount()
  })

  it('a same-run pair (?run=) routes into MATRIX mode: anchor+base = left, target = right', async () => {
    const { w, router } = await mountEntry('/spaces/general/projects/demo/compare?left=rA&right=rB&run=l1', '/spaces/general/projects/demo/compare/matrix')
    const r = router.currentRoute.value
    expect(r.name).toBe('compare-mode')
    expect(r.params.mode).toBe('matrix')
    expect(r.query.run).toBe('l1')
    expect(r.query.result).toBe('rA')
    expect(r.hash).toBe('#rB')
    w.unmount()
  })

  it('a same-run pair via leftRun/rightRun (A===B) routes into matrix mode too', async () => {
    const { w, router } = await mountEntry('/spaces/general/projects/demo/compare?left=rA&right=rB&leftRun=l1&rightRun=l1', '/spaces/general/projects/demo/compare/matrix')
    expect(router.currentRoute.value.params.mode).toBe('matrix')
    expect(router.currentRoute.value.query.run).toBe('l1')
    w.unmount()
  })

  it('one-sided and context-free links keep the direct view — the honest fallback (opus M1)', async () => {
    const { w, router } = await mountEntry('/spaces/general/projects/demo/compare?left=rA')
    expect(router.currentRoute.value.name).toBe('compare-results')
    expect(w.find('[data-testid="compare-results"]').exists()).toBe(true)
    w.unmount()

    const empty = await mountEntry('/spaces/general/projects/demo/compare?case=case-9')
    expect(empty.router.currentRoute.value.name).toBe('compare-results')
    expect(empty.w.find('[data-testid="compare-results"]').exists()).toBe(true)
    empty.w.unmount()
  })
})
