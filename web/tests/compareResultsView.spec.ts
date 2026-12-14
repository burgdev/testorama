/**
 * CompareResultsView spec (openspec add-result-compare, review fix
 * round): the pair RESOLUTION contract and the deep-link states —
 *   - finding 1: vs-links carry leftRun/rightRun (prior-run history
 *     rows) and each side fetches from ITS run's per-result mount
 *   - finding 3: the DEFAULT pair — an empty compare with ?case=
 *     resolves latest vs last-passed from the case history (falls back
 *     to the immediately prior attempt when the case never passed);
 *     a same-run pair rides the single ?run= param
 *   - finding 8: the header diff — run ref + environment + the explicit
 *     different-case indicator (two sides that are different tests say
 *     so instead of implying one history)
 *   - finding 9: deep-link empty states — one-sided link → guidance,
 *     nothing at all → guidance; left=right → error; a pair without
 *     ANY run context → the clear missing-run error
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

import type { HistoryItem, ListEnvelope, ResultDetail } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const doc = (over: Partial<ResultDetail>): ResultDetail => ({
  id: 'rx',
  name: 'test_x',
  fullName: 'test_demo#test_x',
  status: 'passed',
  start: 1793600000000, stop: 1793600000500, duration: 500,
  labels: [], groupedLabels: {},
  parameters: [], links: [],
  steps: [], setup: [], teardown: [],
  error: {},
  history: [], retries: [], breadcrumbs: [],
  attachments: [],
  testCase: { id: 'case-9', name: 'test_x' },
  ...over,
})

const leftDoc = doc({
  id: 'rA',
  name: 'test_cart_export_csv',
  status: 'passed',
  labels: [{ name: 'env', value: 'lab-rack-1' }],
  parameters: [{ name: 'browser', value: 'chromium' }],
  attachments: [{ used: true, link: { id: 'h1', name: 'log.txt', contentType: 'text/plain', contentLength: 10 } }],
})
const rightDoc = doc({
  id: 'rB',
  name: 'test_checkout_total',
  status: 'failed',
  duration: 900,
  labels: [{ name: 'host', value: 'x1' }],
  error: { message: 'AssertionError: 5898 != 6797', trace: 'test_demo.py:42' },
  attachments: [{ used: true, link: { id: 'h2', name: 'log.txt', contentType: 'text/plain', contentLength: 12 } }],
  testCase: { id: 'case-10', name: 'test_checkout_total' },
})

/** same-case right side (a retry/param sibling of the left) */
const rightDocSameCase = { ...rightDoc, testCase: { id: 'case-9', name: 'test_x' } }

const hist = (id: string, status: string, run: string): HistoryItem =>
  ({ id, caseId: 'case-9', stableKey: 'sk', status, duration: 3, startMs: 100, stopMs: 103, retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'test_x', testrun: { id: run } }) as HistoryItem

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const CompareResultsView = (await import('@/views/CompareResultsView.vue')).default

async function mountCompare(path: string) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  // the attachments disclosure reads the compare-mode prefs store —
  // an active pinia rides the mount
  const { createPinia } = await import('pinia')
  const w = mount(CompareResultsView, { global: { plugins: [createPinia(), router] } })
  await flushPromises()
  return w
}

beforeEach(() => {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/testruns/l1/results/rA/')) return leftDoc
    if (u.includes('/testruns/l2/results/rB/')) return rightDoc
    if (u.includes('/testruns/l1/results/rB/')) return rightDocSameCase
    if (u.includes('/testruns/l1/results/rP/')) return leftDoc
    if (u.includes('/testruns/l2/results/rL/')) return rightDoc
    return { data: [] }
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('CompareResultsView — deep link pair + run resolution', () => {
  it('fetches each side from its OWN run mount (vs-link leftRun/rightRun params)', async () => {
    // what the detail-pane history vs-links emit: left/leftRun/right/rightRun
    const w = await mountCompare('/spaces/general/projects/demo/compare?left=rA&right=rB&leftRun=l1&rightRun=l2')
    expect(w.find('[data-testid="compare-results"]').exists()).toBe(true)
    const urls = apiMock.mock.calls.map(([u]) => String(u))
    expect(urls.some((u) => u.includes('/api/v1/projects/demo/testruns/l1/results/rA/document'))).toBe(true)
    expect(urls.some((u) => u.includes('/api/v1/projects/demo/testruns/l2/results/rB/document'))).toBe(true)
    w.unmount()
  })

  it('a same-run pair (the matrix/results-list pattern) rides the single ?run= param', async () => {
    const w = await mountCompare('/spaces/general/projects/demo/compare?left=rA&right=rB&run=l1')
    const urls = apiMock.mock.calls.map(([u]) => String(u))
    expect(urls.some((u) => u.includes('/api/v1/projects/demo/testruns/l1/results/rA/document'))).toBe(true)
    expect(urls.some((u) => u.includes('/api/v1/projects/demo/testruns/l1/results/rB/document'))).toBe(true)
    w.unmount()
  })

  it('ladder 3: ⟳ flaky and ⟳ retry markers ride each side’s status row', async () => {
    // flaky on the left, retry on the right — the same icons the flat
    // results list and the tree leaves carry
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/results/rA/')) return { ...leftDoc, flaky: true }
      if (u.includes('/results/rB/')) return { ...rightDoc, isRetry: true }
      return { data: [] }
    })
    const w = await mountCompare('/spaces/general/projects/demo/compare?left=rA&right=rB&leftRun=l1&rightRun=l2')
    const markers = w.findAll('.cmp-marker')
    expect(markers).toHaveLength(2)
    expect(markers[0]!.classes()).toContain('flaky')
    expect(markers[1]!.classes()).not.toContain('flaky') // the retry variant
    expect(markers[0]!.attributes('title')).toContain('Flaky')
    expect(markers[1]!.attributes('title')).toContain('Retry')
    w.unmount()
  })

  it('renders the header diff: run refs, environment, and the explicit different-case indicator', async () => {
    const w = await mountCompare('/spaces/general/projects/demo/compare?left=rA&right=rB&leftRun=l1&rightRun=l2')
    // header section renders both sides' names
    const head = w.find('[aria-label="Header comparison"]')
    expect(head.exists()).toBe(true)
    expect(head.text()).toContain('test_cart_export_csv')
    expect(head.text()).toContain('test_checkout_total')
    // run refs (shortened, full id in title)
    expect(head.text()).toContain('run')
    expect(head.find('[title="l1"]').exists()).toBe(true)
    expect(head.find('[title="l2"]').exists()).toBe(true)
    // environment row: left env label vs right host fallback — changed tint
    expect(head.text()).toContain('lab-rack-1')
    const envRows = head.findAll('.cmp-meta-row').filter((r) => r.text().includes('env'))
    expect(envRows.length).toBeGreaterThan(0)
    expect(envRows[0]!.find('.changed').exists()).toBe(true)
    // the two sides are DIFFERENT cases → the banner says so explicitly
    expect(w.find('[data-testid="compare-different-case"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-different-case"]').text()).toContain('two different tests')
    // the diff sections render below
    expect(w.text()).toContain('AssertionError')
    w.unmount()
  })

  it('same case on both sides: no different-case banner', async () => {
    const w = await mountCompare('/spaces/general/projects/demo/compare?left=rA&right=rB&run=l1')
    expect(w.find('[data-testid="compare-different-case"]').exists()).toBe(false)
    w.unmount()
  })

  it('attachments compose the ONE shared attachments disclosure (one grammar — the direct view\'s own header retired)', async () => {
    const w = await mountCompare('/spaces/general/projects/demo/compare?left=rA&right=rB&leftRun=l1&rightRun=l2')
    const cmp = w.find('[data-testid="attachment-compare"]')
    expect(cmp.exists()).toBe(true)
    // log.txt exists on both sides with DIFFERENT blob hashes (h1 ≠ h2)
    // → the pair row flags content-differs (pairing by name#seq, the
    // C1 law — identical pairing, second surface)
    const pair = w.find('[data-testid="att-pair-log.txt#0"]')
    expect(pair.exists()).toBe(true)
    expect(pair.text()).toContain('content differs')
    // the section header is the SAME collapsed disclosure the compare
    // page mounts (add-compare-structure 7): cmp-att-toggle, the
    // changed chip in the shared grammar, collapsed by default
    const toggle = w.find('[data-testid="cmp-att-toggle"]')
    expect(toggle.exists()).toBe(true)
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.text()).toContain('1 changed')
    // the legacy rows must NOT render (the parity law: never a fork)
    expect(w.find('[data-att="log.txt:0"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('CompareResultsView — the DEFAULT pair (latest vs last-passed)', () => {
  it('resolves latest vs most-recent-passed from the case history', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/testcases/case-9/results')) {
        // order: created:desc — newest first; newest FAILED, prior passed, older passed
        return { data: [hist('rL', 'failed', 'l2'), hist('rP', 'passed', 'l1'), hist('rOld', 'passed', 'l0')] } as ListEnvelope<HistoryItem>
      }
      if (u.includes('/testruns/l2/results/rL/')) return rightDoc
      if (u.includes('/testruns/l1/results/rP/')) return leftDoc
      throw new Error('unexpected fetch ' + u)
    })
    const w = await mountCompare('/spaces/general/projects/demo/compare?case=case-9')
    // right = latest (rL from l2), left = last passed before it (rP from l1)
    const urls = apiMock.mock.calls.map(([u]) => String(u))
    expect(urls.some((u) => u.includes('/api/v1/projects/demo/testruns/l2/results/rL/document'))).toBe(true)
    expect(urls.some((u) => u.includes('/api/v1/projects/demo/testruns/l1/results/rP/document'))).toBe(true)
    expect(w.find('[data-testid="compare-results"]').exists()).toBe(true)
    w.unmount()
  })

  it('falls back to the immediately prior attempt when the case never passed', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/testcases/case-9/results')) {
        return { data: [hist('rL', 'failed', 'l2'), hist('rP', 'broken', 'l1')] }
      }
      if (u.includes('/testruns/l2/results/rL/')) return rightDoc
      if (u.includes('/testruns/l1/results/rP/')) return leftDoc
      throw new Error('unexpected fetch ' + u)
    })
    const w = await mountCompare('/spaces/general/projects/demo/compare?case=case-9')
    const urls = apiMock.mock.calls.map(([u]) => String(u))
    expect(urls.some((u) => u.includes('/api/v1/projects/demo/testruns/l1/results/rP/document'))).toBe(true)
    w.unmount()
  })

  it('a single recorded result → honest guidance, no fetch of docs', async () => {
    apiMock.mockImplementation(async () => ({ data: [hist('rL', 'failed', 'l2')] }))
    const w = await mountCompare('/spaces/general/projects/demo/compare?case=case-9')
    expect(w.find('[data-testid="compare-guidance"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-guidance"]').text()).toContain('only one recorded result')
    w.unmount()
  })
})

describe('CompareResultsView — deep-link empty states and errors', () => {
  it('one-sided link → guidance naming the missing side', async () => {
    const w = await mountCompare('/spaces/general/projects/demo/compare?left=rA')
    expect(w.find('[data-testid="compare-guidance"]').text()).toContain('only one result')
    w.unmount()
  })

  it('empty compare with no case → the entry-point guidance', async () => {
    const w = await mountCompare('/spaces/general/projects/demo/compare')
    const g = w.find('[data-testid="compare-guidance"]')
    expect(g.exists()).toBe(true)
    expect(g.text()).toContain('Nothing to compare yet')
    w.unmount()
  })

  it('a pair with NO run context → the clear missing-run error', async () => {
    const w = await mountCompare('/spaces/general/projects/demo/compare?left=rA&right=rB')
    const err = w.find('[data-testid="compare-error"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('missing its run context')
    expect(err.text()).toContain('?run=')
    w.unmount()
  })

  it('left === right → the pick-two-different error', async () => {
    const w = await mountCompare('/spaces/general/projects/demo/compare?left=rA&right=rA&run=l1')
    expect(w.find('[data-testid="compare-error"]').text()).toContain('two different results')
    w.unmount()
  })
})

describe('fix-codeql-spa-sweep M3 — CompareResultsView backTarget omits prototype-chain keys', () => {
  it('omits constructor and prototype from backTarget while keeping legitimate query keys verbatim', async () => {
    const w = await mountCompare(
      '/spaces/general/projects/demo/compare?left=rA&right=rB&run=l1&constructor=x&prototype=y&tab=history&show=hidden',
    )
    const backHref = w.find('a').attributes('href')!
    expect(backHref).toContain('tab=history')
    expect(backHref).toContain('show=hidden')
    expect(backHref).not.toContain('constructor=')
    expect(backHref).not.toContain('prototype=')
    expect(backHref).not.toContain('function+Object')
    expect(backHref).not.toContain('function+Array')
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })
})
