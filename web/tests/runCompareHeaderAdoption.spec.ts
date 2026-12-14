/**
 * The B1 header adoption in run compare (openspec
 * add-defect-view-refactoring, redesign B2/D4): TestRunCompareView's
 * filter row IS the shared CompareFilterBar now — the filter field
 * (`/` focuses; filters pairs by case name / full id / stable key) +
 * the delta chips with Counter counts. The chip SEMANTICS stay the
 * page's own single-select (Changed = the four transitions' union,
 * pressed by default; class chips narrow; All resets) — one shared
 * presentation, two interaction models (the defect rail's is the
 * multi-toggle).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'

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
}))

import type { CompareEnvelope, ComparePairW } from '@/components/report/compare/comparePage'
import type { ResultDetail, ResultItem, TestRunDetail } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const routerPush = vi.fn()
const routerReplace = vi.fn()
const route = reactive({
  name: 'testrun-compare',
  params: { project: 'demo', testrunId: 'r-cur' },
  query: { base: 'r-prev' },
  hash: '',
  meta: {},
  fullPath: '/projects/demo/testruns/r-cur/compare',
})
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => route,
    useRouter: () => ({ push: routerPush, replace: routerReplace, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  }
})

const { default: View } = await import('@/views/TestRunCompareView.vue')

const now = Date.now()
const pair = (caseId: string, transition: ComparePairW['transition']): ComparePairW => ({
  caseId,
  stableKey: `sk-${caseId}`,
  base: { rid: `b-${caseId}`, status: 'passed', duration: 400 },
  current: { rid: `c-${caseId}`, status: 'failed', duration: 900 },
  transition,
  changed: transition !== 'unchanged',
})

const PAGE: ComparePairW[] = [
  pair('case-login', 'newly-failing'),
  pair('case-checkout', 'still-failing'),
  pair('case-search', 'fixed'),
  pair('case-quiescent', 'unchanged'),
]

const NAMES_OF: Record<string, string> = {
  'case-login': 'test_login_fails',
  'case-checkout': 'test_checkout_total',
  'case-search': 'test_search_box',
  'case-quiescent': 'test_no_change_here',
}

const env: CompareEnvelope = {
  data: PAGE,
  delta: { newlyFailing: 1, fixed: 1, stillFailing: 1, contentChanged: 0, unchanged: 1, added: 0, removed: 0 },
  page: { limit: 200, total: PAGE.length },
  links: {},
  base: { id: 'r-prev', resolved: 'explicit' },
  current: { id: 'r-cur' },
}

const mkRun = (id: string): TestRunDetail => ({
  id,
  projectId: 'demo',
  lifecycle: 'finished',
  verdict: 'passed',
  title: `nightly #${id}`,
  externalRef: 'nightly',
  createdAt: now - 60_000,
  startedAt: now - 60_000,
  resultSeq: 9,
  counters: { passed: 5, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 7, flaky: 0 },
  properties: {},
})

/** the name join (latest==true): per-run final attempts carrying names */
const nameRow = (id: string, caseId: string, name: string): ResultItem => ({
  id,
  caseId,
  stableKey: `sk-${caseId}`,
  status: 'failed',
  name,
  fullName: `demo#${caseId}`,
  duration: 10,
  startMs: 1,
  stopMs: 11,
  retryOf: '',
  isLatest: true,
  flaky: false,
  flakyHint: false,
  seq: 0,
  createdAt: now,
})

const NAMES = PAGE.map((p) => nameRow(`c-${p.caseId}`, p.caseId, NAMES_OF[p.caseId] ?? p.caseId))

const docOf = (rid: string): ResultDetail => ({
  id: rid,
  name: rid,
  status: 'failed',
  start: 0,
  stop: 10,
  duration: 10,
  labels: [],
  groupedLabels: {},
  steps: [],
  error: { message: 'boom' },
  history: [],
  retries: [],
  breadcrumbs: [],
  attachments: [],
})

beforeEach(() => {
  setActivePinia(createPinia())
  route.hash = ''
  routerPush.mockClear()
  routerReplace.mockClear()
  apiMock.mockImplementation((path: string) => {
    if (path.endsWith('/compare')) return Promise.resolve(env)
    if (/results\/[^/]+\/document$/.test(path)) return Promise.resolve(docOf(path.split('/').at(-2) ?? ''))
    if (path.endsWith('/results')) return Promise.resolve({ data: NAMES, page: { limit: 500, total: NAMES.length } })
    if (/\/testruns(\?|$)/.test(path))
      return Promise.resolve({ data: [mkRun('r-cur'), mkRun('r-prev')], page: { total: 2 }, links: {} })
    if (/\/testruns\/[^/]+$/.test(path)) {
      const id = path.split('/').at(-1) ?? ''
      return Promise.resolve({ data: mkRun(id) })
    }
    return Promise.reject(new Error(`unmocked ${path}`))
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountView() {
  const w = mount(View, { attachTo: document.body })
  await flushPromises()
  await flushPromises()
  return w
}

describe('B1/D4 — run compare adopts the shared filter bar', () => {
  it('the shared bar renders: the filter field + the delta chips with their counts', async () => {
    const w = await mountView()
    expect(w.find('[data-testid="compare-filter-bar"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-filter-input"]').exists()).toBe(true)
    expect(w.find('[data-testid="cmp-delta-changed"]').text()).toContain('3')
    expect(w.find('[data-testid="cmp-delta-newly-failing"]').text()).toContain('1')
    expect(w.find('[data-testid="cmp-delta-all"]').text()).toContain('4')
    w.unmount()
  })

  it('the text filter narrows the change list (case name + stable key)', async () => {
    const w = await mountView()
    await w.find('[data-testid="cmp-delta-all"]').trigger('click')
    await flushPromises()
    const list = w.find('.cv-list')
    const input = w.find('[data-testid="compare-filter-input"]')
    await input.setValue('checkout')
    await flushPromises()
    expect(list.text()).toContain('test_checkout_total')
    expect(list.text()).not.toContain('test_login_fails')
    // the stable key hits too
    await input.setValue('sk-case-search')
    await flushPromises()
    expect(list.text()).toContain('test_search_box')
    expect(list.text()).not.toContain('test_checkout_total')
    w.unmount()
  })

  it('`/` focuses the filter field from anywhere on the page', async () => {
    const w = await mountView()
    const input = w.find('[data-testid="compare-filter-input"]')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: '/', bubbles: true }))
    expect(document.activeElement).toBe(input.element)
    w.unmount()
  })

  it("the chips stay SINGLE-select (the page's own semantics on the shared bar)", async () => {
    const w = await mountView()
    await w.find('[data-testid="cmp-delta-newly-failing"]').trigger('click')
    expect(w.find('[data-testid="cmp-delta-newly-failing"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="cmp-delta-changed"]').attributes('aria-pressed')).toBe('false')
    // toggling the class chip back returns to Changed
    await w.find('[data-testid="cmp-delta-newly-failing"]').trigger('click')
    expect(w.find('[data-testid="cmp-delta-changed"]').attributes('aria-pressed')).toBe('true')
    w.unmount()
  })
})
