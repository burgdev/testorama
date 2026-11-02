/**
 * ResultViewerPane spec (openspec add-ui-refactor, web slice 2): the
 * single-test surface is the COMPOSED detail — one fetch per selection of
 * the synthesized per-result doc, rendered from design-system atoms. The
 * container-level toolbar (D0.2) carries identity + chrome; 'open in full
 * report' is reportUrls.resultReportUrl (the canonical mount deep-linked
 * to this result — single source of truth, never drift); link-mode
 * testruns render the external link card, never a viewer (spec 06).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// the doc fetch (+ optional metric series) go through the api client
vi.mock('@/api/client', async () => {
  return {
    api: vi.fn(),
    apiBlob: vi.fn(),
    storedKey: () => '',
    storeKey: () => {},
    downloadUrl: vi.fn(),
    ApiError: class extends Error {},
  }
})
vi.spyOn(console, 'error').mockImplementation(() => {})

import { resultDocUrl } from '@/components/report/resultDoc'

const apiMock = vi.mocked((await import('@/api/client')).api)

const ResultViewerPane = (await import('@/components/report/ResultViewerPane.vue')).default
import type { ResultItem, ResultDetail } from '@/api/types'

const TESTRUN = 'l1a62ea4e3a23c1d172b96ec6'
const result: ResultItem = {
  id: 'r2a1072eb744ab', caseId: 'case-9', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'test_login_succeeds',
}

/** a representative synthesized doc (shape per internal/reports
 * synthesize.go testResult(): convertSteps output, {used,link}
 * attachments, retries/history, the testorama block) */
const doc: ResultDetail = {
  id: result.id,
  name: 'test_login_succeeds',
  fullName: 'tests#test_login_succeeds',
  status: 'failed',
  start: 100, stop: 105, duration: 5,
  historyId: 'h1',
  flaky: false, muted: false, known: false, isRetry: false, retry: false, retriesCount: 0,
  labels: [
    { name: 'epic', value: 'Demo' },
    { name: 'severity', value: 'critical' },
  ],
  groupedLabels: { epic: ['Demo'], severity: ['critical'] },
  parameters: [{ name: 'browser', value: 'chromium' }],
  links: [],
  steps: [
    {
      stepId: 's1', name: 'open login page', status: 'passed', type: 'step',
      parameters: [], steps: [],
    },
    {
      stepId: 's2', name: 'submit credentials', status: 'failed', type: 'step',
      parameters: [{ name: 'user', value: 'alice' }],
      steps: [
        { type: 'attachment', name: 'page.log', link: { id: 'hash-log', name: 'page.log', contentType: 'text/plain', contentLength: 42 } },
      ],
    },
  ],
  error: { message: 'AssertionError: expected 200', trace: 'at test_login (test_login.py:12)' },
  testCase: { id: 'case-9', name: 'test_login_succeeds' },
  history: [],
  retries: [],
  breadcrumbs: [['tests']],
  attachments: [
    { used: true, link: { id: 'hash-png', name: 'shot.png', contentType: 'image/png', contentLength: 100 } },
  ],
  testorama: { project: 'demo', caseId: 'case-9', metrics: [] },
}

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.startsWith(resultDocUrl(TESTRUN, result.id)) || u.includes('/data/test-results/')) {
      return doc
    }
    return { data: { series: [] } }
  })
}

/** mount with a real router (memory history) so router-links resolve */
async function mountPane(props: Record<string, unknown> = {}) {
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const { routes } = await import('@/router/routes')
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(`/projects/demo/testruns/${TESTRUN}`)
  const w = mount(ResultViewerPane, {
    props: {
      project: 'demo',
      testrunId: TESTRUN,
      result,
      reportMode: 'embedded',
      ...props,
    },
    global: { plugins: [router] },
  })
  // let the doc fetch + islands settle
  await new Promise((r) => setTimeout(r, 0))
  await Promise.resolve()
  return w
}

beforeEach(() => {
  mockApi()
})
afterEach(() => {
  vi.restoreAllMocks()
  document.body.innerHTML = ''
})

describe('ResultViewerPane (composed detail, D0.3)', () => {
  it('renders the composed detail: one fetch of the synthesized doc, no viewer boot', async () => {
    const w = await mountPane()
    const docCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/data/test-results/'))
    expect(docCalls).toHaveLength(1)
    expect(String(docCalls[0][0])).toBe(resultDocUrl(TESTRUN, result.id))
    expect(w.find('[data-testid="composed-result-detail"]').exists()).toBe(true)
    expect(w.find('iframe').exists()).toBe(false) // composed, never wrapped
    // identity chrome (D0.2): the toolbar names the test
    expect(w.find('[data-testid="result-viewer-pane"]').text()).toContain('test_login_succeeds')
    w.unmount()
  })

  it('a new selection fetches the doc again — exactly once per selection', async () => {
    const w = await mountPane()
    expect(apiMock.mock.calls.filter(([u]) => String(u).includes('/data/test-results/'))).toHaveLength(1)
    await w.setProps({ result: { ...result, id: 'rOTHER', name: 'test_other' } } as never)
    await new Promise((r) => setTimeout(r, 0))
    const calls = apiMock.mock.calls.filter(([u]) => String(u).includes('/data/test-results/'))
    expect(calls).toHaveLength(2)
    expect(String(calls[1][0])).toBe(resultDocUrl(TESTRUN, 'rOTHER'))
    w.unmount()
  })

  it('the composed detail carries the D0.4 tab bar (Overview/History/Retries/Metrics/Attachments); no custom steps/facts widgets', async () => {
    const w = await mountPane()
    const tabs = w.find('[role="tablist"]')
    expect(tabs.exists()).toBe(true)
    expect(tabs.find('[data-testid="detail-tab-overview"]').exists()).toBe(true)
    expect(w.findComponent({ name: 'StepTree' }).exists()).toBe(false)
    w.unmount()
  })

  it('expand emits the dialog target: single-test layout on the composed style + canonical external link', async () => {
    const w = await mountPane()
    w.find('[data-testid="pane-expand"]').trigger('click')
    const emitted = w.emitted('expand')
    expect(emitted).toHaveLength(1)
    expect(emitted![0][0]).toEqual({
      testrunId: TESTRUN,
      resultId: result.id,
      title: 'test_login_succeeds',
      externalHref: `/testruns/${TESTRUN}/report/`,
    })
    w.unmount()
  })

  it("close emits; 'open in full report' is the reportUrls deep-link in a new tab", async () => {
    const w = await mountPane()
    const full = w.findAll('a').find((a) => a.attributes('target') === '_blank')
    expect(full?.attributes('href')).toBe(`/testruns/${TESTRUN}/report/#${result.id}`)
    expect(full?.attributes('rel')).toContain('noopener')
    await w.find('[data-testid="result-pane-close"]').trigger('click')
    expect(w.emitted('close')).toHaveLength(1)
    w.unmount()
  })

  it('link-mode testruns render the external card — never an embedded viewer', async () => {
    const w = await mountPane({ reportMode: 'link', externalUrl: 'https://ci.example.org/r/1' })
    expect(w.find('[data-testid="result-pane-link-card"]').exists()).toBe(true)
    expect(w.find('iframe').exists()).toBe(false)
    const a = w.find('[data-testid="result-pane-link-card"] a')
    expect(a.attributes('href')).toBe('https://ci.example.org/r/1')
    expect(a.attributes('target')).toBe('_blank')
    w.unmount()
  })

  it('doc fetch failure renders an honest error state with retry (never a silent blank)', async () => {
    apiMock.mockImplementation(async () => {
      throw new Error('boom')
    })
    const w = await mountPane()
    await new Promise((r) => setTimeout(r, 0))
    expect(w.find('[data-testid="composed-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="composed-error"]').text()).toContain('boom')
    w.unmount()
  })
})
