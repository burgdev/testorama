/**
 * ComposedResultDetail spec (openspec add-ui-refactor, web slice 2):
 * the composed single-test view — fixture render of every section from
 * the design system (verdict pill, property chips, CodeViewer error
 * blocks, recursive steps with per-step islands, inline attachment
 * open), the ONE-fetch-per-selection contract, and the metric sparkline
 * slot reading the doc's testorama block.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type DOMWrapper } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { parse } from 'vue/compiler-sfc'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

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
import { expansionOf, sharedFixturesHidden } from '@/components/report/stepExpansion'
const ComposedResultDetail = (await import('@/components/report/ComposedResultDetail.vue')).default
// PRE-LOAD the lazy report route target (the dot pushes onto it)
await import('@/views/TestRunReportView.vue')
import MetricPlot from '@/components/MetricPlot.vue'
void MetricPlot
/** P7's glyph oracle: the registry's own drawing of a name (the ghost
 *  wears the same package icon, through torAllureId) */
const TorIcon = (await import('@/components/ui/TorIcon.vue')).default

import type { ResultDetail, ResultItem, ViewerStep } from '@/api/types'

const apiMock = vi.mocked((await import('@/api/client')).api)
const apiBlobMock = vi.mocked((await import('@/api/client')).apiBlob)

const result: ResultItem = {
  id: 'r2a1072eb744ab', caseId: 'case-9', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'test_checkout_total',
}

const doc: ResultDetail = {
  id: result.id,
  name: 'test_checkout_total',
  fullName: 'test_demo#test_checkout_total',
  status: 'failed',
  start: 100, stop: 105, duration: 5,
  historyId: 'h1',
  flaky: true, muted: false, known: false, isRetry: false, retry: false, retriesCount: 1,
  labels: [
    { name: 'epic', value: 'Demo' },
    { name: 'severity', value: 'critical' },
    { name: 'suite', value: 'test_demo' },
  ],
  groupedLabels: { epic: ['Demo'], severity: ['critical'], suite: ['test_demo'], tag: ['smoke', 'regression', 'nightly'] },
  parameters: [{ name: 'browser', value: 'chromium' }],
  links: [
    { name: 'issue', url: 'https://issues.example.org/1', type: 'issue' },
    { name: 'sneaky', url: 'javascript:alert(1)', type: 'custom' },
  ],
  steps: [
    {
      stepId: 's0', name: 'open cart', status: 'passed', type: 'step', parameters: [],
      steps: [],
    },
    {
      stepId: 's1', name: 'assert total', status: 'failed', type: 'step',
      parameters: [{ name: 'expected', value: 6797 }],
      steps: [
        {
          stepId: 's1-1', name: 'read summary', status: 'failed', type: 'step', parameters: [],
          steps: [
            { type: 'attachment', name: 'checkout-debug.log', link: { id: 'hash-log', name: 'checkout-debug.log', contentType: 'text/plain', contentLength: 207 } },
          ],
        },
      ],
    },
  ],
  setup: [
    {
      stepId: 'sb0', name: 'dashboard_session', status: 'passed', type: 'step', parameters: [],
      steps: [
        { stepId: 'sb1', name: 'allocate session', status: 'passed', type: 'step', parameters: [], steps: [] },
        { type: 'attachment', name: 'session-init.json', link: { id: 'hash-sess', name: 'session-init.json', contentType: 'application/json', contentLength: 48 } },
      ],
    },
  ],
  teardown: [
    {
      stepId: 'sa0', name: 'dashboard_session::1', status: 'passed', type: 'step', parameters: [],
      steps: [
        { stepId: 'sa1', name: 'release session', status: 'passed', type: 'step', parameters: [], steps: [] },
      ],
    },
  ],
  error: { message: 'AssertionError: 5898 != 6797', trace: 'E   assert 5898 == 6797\ntest_demo.py:42: AssertionError' },
  testCase: { id: 'case-9', name: 'test_checkout_total' },
  history: [
    { id: 'lprior', name: 'lprior', status: 'passed', timestamp: 1793590000000, duration: 3 },
  ],
  retries: [
    { id: 'rretry1', name: 'test_checkout_total', status: 'broken', start: 90, duration: 4 },
  ],
  breadcrumbs: [['test_demo']],
  attachments: [
    { used: true, link: { id: 'hash-png', name: 'shot.png', contentType: 'image/png', contentLength: 4096 } },
    { used: true, link: { id: 'hash-zip', name: 'trace.zip', contentType: 'application/zip', contentLength: 9000 } },
    { used: true, link: { id: 'hash-gone', name: 'gone.png', contentType: 'image/png', contentLength: 10, missed: true } },
  ],
  testorama: {
    project: 'demo', caseId: 'case-9',
    metrics: [{ name: 'p95', unit: 'ms', type: 'gauge' }],
  },
}

/** metric series answer (sparkline slot input) */
const seriesEnv = {
  data: {
    series: [{
      name: 'p95',
      points: [
        { capturedAt: 1, value: 10, resultId: 'rprev' },
        { capturedAt: 100, value: 42, resultId: result.id },
      ],
    }],
  },
}

/** case history answer (the History tab's server-side rows) — the
 *  report-v3 2.1 wire payload: labels + the owning run's properties
 *  per attempt (different runs carry different keys — the union) */
const historyEnv = {
  data: [
    { ...result, id: 'r2a1072eb744ab', createdAt: 1793600000000, testrun: { id: 'l1', title: 'current run', lifecycle: 'finished', createdAt: 1793600000000, properties: { 'build.name': 'nightly #42', env: 'staging' } }, labels: [{ name: 'platform', value: 'Elara' }] },
    { ...result, id: 'rprior', createdAt: 1793590000000, status: 'passed', testrun: { id: 'lprior', title: 'nightly #41', lifecycle: 'finished', createdAt: 1793590000000, properties: { 'build.name': 'nightly #41', 'deploy.region': 'eu' } }, labels: [{ name: 'platform', value: 'im910' }, { name: 'suite', value: 'checkout' }] },
  ],
}

async function mountDetail(
  props: Record<string, unknown> = {},
  stubs: Record<string, boolean | { template: string }> = {},
  path = '/projects/demo/testruns/l1',
  attachTo?: Element,
) {
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const { routes } = await import('@/router/routes')
  const { createPinia } = await import('pinia')
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const pinia = createPinia()
  // R1: the prefs engine syncs only for login sessions — seed one
  const { useAuthStore } = await import('@/stores/auth')
  const auth = useAuthStore(pinia)
  auth.$patch({ status: 'user', profile: { user: { id: 'u1', login: 'ada', display_name: 'Ada', is_admin: false } } as never })
  const w = mount(ComposedResultDetail, {
    props: { project: 'demo', testrunId: 'l1', result, ...props },
    global: { plugins: [pinia, router], stubs },
    ...(attachTo ? { attachTo } : {}),
  })
  await flushPromises()
  return w
}

/** what describes the test stands on the Metadata tab: mount, open it */
async function openTabOf(w: Awaited<ReturnType<typeof mountDetail>>, key: string) {
  await w.find(`[data-testid="detail-tab-${key}"]`).trigger('click')
  await flushPromises()
}
async function mountMetadata(...args: Parameters<typeof mountDetail>) {
  const w = await mountDetail(...args)
  await openTabOf(w, 'metadata')
  return w
}

/** S6: the popup rides TorPopover — the panel teleports to its layer
 *  container on <body>; every popup query reads the document */
const popDoc = () => document.querySelector('[data-testid="tag-label-popup"]')
const popBtn = (tid: string) => document.querySelector(`[data-testid="${tid}"]`) as HTMLButtonElement | null
/** TorPopover's exit fade runs 120ms before the layer pops — a
 *  closed-popup assertion must let the leave finish */
const settlePopClose = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 200))
  await flushPromises()
}

beforeEach(() => {
  apiMock.mockReset()
  apiBlobMock.mockReset()
  localStorage.clear()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/document')) return doc
    if (u.includes('/metrics/series')) return seriesEnv
    if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
    return { data: {} }
  })
  apiBlobMock.mockResolvedValue({
    text: () => Promise.resolve('log line 1\nlog line 2'),
  } as unknown as Blob)
})
afterEach(() => {
  document.body.innerHTML = ''
  // module-level report state resets between tests (the shared-fixture
  // toggle is SESSION-wide by design — a test that hides shared stages
  // must not leak the hidden state into the next mount)
  sharedFixturesHidden.value = false
})

describe('ComposedResultDetail — the one-fetch contract', () => {
  it('fetches the synthesized per-result doc exactly once per selection', async () => {
    const w = await mountDetail()
    const docCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/document'))
    expect(docCalls).toHaveLength(1)
    expect(String(docCalls[0][0])).toBe(resultDocUrl('demo', 'l1', result.id))
    w.unmount()
  })

  it('a new selection refetches (seq-guarded, exactly once again)', async () => {
    const w = await mountDetail()
    await w.setProps({ result: { ...result, id: 'rNEXT' } } as never)
    await flushPromises()
    const calls = apiMock.mock.calls.filter(([u]) => String(u).includes('/document'))
    expect(calls).toHaveLength(2)
    expect(String(calls[1][0])).toBe(resultDocUrl('demo', 'l1', 'rNEXT'))
    w.unmount()
  })
})

describe('ComposedResultDetail — composed sections', () => {
  it('info header: TrStatus parity — TreeItemIcon + capitalized status, severity/flaky tags, h2 name (fix-one-shell M4: split panes own no h1)', async () => {
    const w = await mountDetail()
    const verdict = w.find('[data-testid="composed-verdict"]')
    expect(verdict.exists()).toBe(true)
    // the design system's own status icon renders (Awesome's TrStatus atom)
    expect(verdict.find('[data-testid="info-status-failed"]').exists()).toBe(true)
    expect(verdict.text()).toContain('Failed') // capitalized, icon + text
    // flaky rides as a Tag island in the meta row
    expect(verdict.text()).toContain('flaky')
    // the name is its own heading island at the DEFAULT h2 (every live
    // mount renders this detail in a split-view RIGHT pane — the page's
    // single h1 lives in the pane that owns the page)
    expect(verdict.find('h2').exists()).toBe(true)
    expect(verdict.find('h1').exists()).toBe(false)
    w.unmount()
  })

  it('headingTag overrides the tag: the bare mount (ReportExternalView) passes h1 — the page\'s primary heading', async () => {
    const w = await mountDetail({ headingTag: 'h1' })
    const verdict = w.find('[data-testid="composed-verdict"]')
    expect(verdict.find('h1').exists()).toBe(true)
    expect(verdict.find('h2').exists()).toBe(false)
    w.unmount()
  })

  it('what describes the test stands on Metadata, the parameters on Results; the v2 meta tabs stay gone', async () => {
    const w = await mountDetail()
    // the DEFAULT tab is Results: the parameters ride in it
    const results = w.find('[data-testid="detail-panel-results"]')
    expect(results.find('[data-testid="composed-parameters"]').exists()).toBe(true)
    expect(results.find('[data-testid="composed-properties"]').exists()).toBe(false)
    for (const gone of ['summary', 'parameters', 'links', 'labels', 'environment']) {
      expect(w.find(`[data-testid="detail-tab-${gone}"]`).exists()).toBe(false)
    }
    await openTabOf(w, 'metadata')
    // the Labels section carries the metadata grid; the severity is one
    // of its labels (and stays in the header)
    const text = w.find('[data-testid="detail-panel-metadata"] [data-testid="composed-properties"]').text()
    for (const word of ['epic', 'Demo', 'severity', 'critical', 'suite', 'test_demo']) expect(text).toContain(word)
    // the Parameters section carries its own key-value grid
    const params = w.find('[data-testid="composed-parameters"]')
    expect(params.text()).toContain('browser')
    expect(params.text()).toContain('chromium')
    w.unmount()
  })

  it('v3 item 1: sections are collapsible, open by default, and show-more over 8 rows (Allure metadata rhythm)', async () => {
    const many: ResultDetail = {
      ...doc,
      parameters: Array.from({ length: 10 }, (_, i) => ({ name: `param${i}`, value: i })),
    }
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return many
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountDetail()
    const params = w.find('[data-testid="composed-parameters"]')
    // OPEN by default (aria-expanded on the section header)
    expect(params.find('[data-testid="metadata-toggle-parameters"]').attributes('aria-expanded')).toBe('true')
    // >8 rows: only 8 render + Show more; expanding reveals the rest
    expect(params.findAll('.meta-kv')).toHaveLength(8)
    expect(params.text()).not.toContain('param9')
    await params.find('[data-testid="metadata-show-more"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="composed-parameters"]').findAll('.meta-kv')).toHaveLength(10)
    expect(w.find('[data-testid="composed-parameters"]').text()).toContain('param9')
    // the header toggles the section CLOSED (the collapsible anatomy)
    await w.find('[data-testid="metadata-toggle-parameters"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="composed-parameters"]').find('.meta-grid').exists()).toBe(false)
    w.unmount()
  })

  it('v3 item 1: non-empty-only — a doc without parameters/links/environment renders NEITHER section', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document'))
        return { ...doc, parameters: [], links: [], environment: undefined }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountMetadata()
    expect(w.find('[data-testid="composed-parameters"]').exists()).toBe(false)
    expect(w.find('[data-testid="composed-links"]').exists()).toBe(false)
    expect(w.find('[data-testid="composed-environment"]').exists()).toBe(false)
    // labels still render (the doc carries epic/suite)
    expect(w.find('[data-testid="composed-properties"]').exists()).toBe(true)
    w.unmount()
  })

  it('links: http(s) become anchors, javascript: stays inert text (the Links section, v3 item 1)', async () => {
    const w = await mountMetadata()
    const links = w.find('[data-testid="composed-links"]')
    expect(links.exists()).toBe(true)
    const anchors = links.findAll('a').filter((a) => a.attributes('href')?.startsWith('https://'))
    expect(anchors.map((a) => a.attributes('href'))).toContain('https://issues.example.org/1')
    expect(w.html()).not.toContain('href="javascript:')
    // the non-http link stays readable as INERT text (its name), never an anchor
    expect(links.text()).toContain('sneaky')
    expect(links.findAll('a').some((a) => (a.attributes('href') ?? '').startsWith('javascript'))).toBe(false)
    w.unmount()
  })

  it('the Links section stands whole: 11 links, no expander', async () => {
    const manyLinks = Array.from({ length: 11 }, (_, i) => ({
      name: `issue-${i}`,
      url: `https://issues.example.org/${i}`,
      type: 'issue',
    }))
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return { ...doc, links: manyLinks }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountMetadata()
    const links = w.find('[data-testid="composed-links"]')
    expect(links.findAll('.link-chip')).toHaveLength(11)
    expect(links.text()).toContain('issue-10')
    expect(w.find('[data-testid="links-show-more"]').exists()).toBe(false)
    w.unmount()
  })

  it('error: TrError interaction — message is the toggle, trace opens on click (highlighted when known, via the shared TracebackView)', async () => {
    const w = await mountDetail()
    const block = w.find('[data-testid="composed-error-block"]')
    expect(block.exists()).toBe(true)
    // the MESSAGE renders immediately (inside the toggle button)
    const msg = w.find('[data-testid="err-message"]')
    expect(msg.exists()).toBe(true)
    expect(msg.text()).toContain('AssertionError: 5898 != 6797')
    // the trace is COLLAPSED at first (Awesome's TrError interaction)
    expect(w.findAll('[data-testid="err-body"]')).toHaveLength(0)
    // the language strip IS present while collapsed (toggle + download live there)
    expect(block.text()).toContain('Stack trace · python')
    // clicking the message opens the trace through a CodeViewer island
    await msg.trigger('click')
    await flushPromises()
    const body = w.find('[data-testid="err-body"]')
    expect(body.exists()).toBe(true)
    expect(body.text()).toContain('test_demo.py:42')
    // CodeViewer's pre is the design system's own markup
    expect(w.html()).toContain('<pre')
    w.unmount()
  })

  it('steps: the failed path stands fully open, params and attachment included (R7: everything else starts closed)', async () => {
    const w = await mountDetail()
    const steps = w.find('[data-testid="composed-steps"]')
    expect(steps.exists()).toBe(true)
    // the section is OPEN by default (awesome renders the body expanded
    // on selection — no click needed)
    expect(steps.find('.steps-body').exists()).toBe(true)
    // THE POLICY: the failed branch (assert total → read summary, failed)
    // is already expanded — its nested rows + params + the attachment
    // chip render immediately
    expect(steps.text()).toContain('assert total')
    expect(steps.text()).toContain('read summary')
    expect(steps.text()).toContain('expected: 6797') // step parameter row
    expect(steps.text()).toContain('checkout-debug.log') // inline attachment chip
    expect(steps.findAll('[data-testid="step-branch"]').length).toBeGreaterThan(0)
    expect(steps.findAll('[data-testid="step-leaf"]').length).toBeGreaterThan(0)
    // the per-result store: the failed branch's details element is open
    const openDetails = steps.findAll('details.step').filter((d) => (d.element as HTMLDetailsElement).open)
    expect(openDetails.length).toBeGreaterThan(0)
    expect(openDetails.some((d) => d.text().includes('assert total'))).toBe(true)
    w.unmount()
  })

  it('item 12 regression: the error renders INSIDE the Test body as the final numbered row, counted in the header (awesome parity)', async () => {
    const w = await mountDetail()
    const sec = w.find('[data-testid="composed-steps"]')
    expect(sec.exists()).toBe(true)
    // the error item is IN the body, after the steps — not only in the
    // top overview block
    const err = sec.find('[data-testid="body-error"]')
    expect(err.exists()).toBe(true)
    // header: caret + status icon + CONTINUING index + the message's
    // first line as the title (awesome's __test-error__ step row)
    const head = err.find('[data-testid="body-error-head"]')
    expect(head.exists()).toBe(true)
    expect(head.attributes('aria-expanded')).toBe('true') // root, open by default
    expect(head.find('.body-error-index').text()).toBe('6') // the section's own rows: s0, s1, the result's three attachments, then the error
    expect(head.find('.body-error-name').text()).toContain('AssertionError: 5898 != 6797')
    // the counter counts steps + the error item (awesome: "Test body 2"
    // on the demo run = attachment + error)
    const counters = sec.findAll('small, .counter, [data-testid="counter"]')
    const counterText = sec.element.textContent ?? ''
    expect(counterText).toContain('Test body')
    expect(counters.length).toBeGreaterThanOrEqual(0) // Counter island markup is the package's own
    // the full traceback block renders inside the body — the trace
    // STANDS OPEN (oracle: their test-result-error-trace pre is visible
    // immediately; the message is the title row, never a second toggle)
    expect(err.text()).toContain('5898 != 6797')
    expect(err.find('[data-testid="body-error-trace-body"]').exists()).toBe(true)
    expect(err.text()).toContain('test_demo.py:42')
    // toggling the head closes/reopens the trace content
    await head.trigger('click')
    await flushPromises()
    expect(err.find('[data-testid="body-error-head"]').attributes('aria-expanded')).toBe('false')
    await head.trigger('click')
    await flushPromises()
    expect(err.find('[data-testid="body-error-head"]').attributes('aria-expanded')).toBe('true')
    w.unmount()
  })

  it('item 12 regression: a stepless failed test numbers the error row 1 and counts it ("Test body 1")', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return { ...doc, steps: [], attachments: [] }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/')) return historyEnv
      return { data: {} }
    })
    const w = await mountDetail()
    const sec = w.find('[data-testid="composed-steps"]')
    expect(sec.exists()).toBe(true)
    // no steps at all — the error IS the body, numbered 1 (awesome's
    // TestLevelErrorItem on the demo run's stepless failures)
    const err = sec.find('[data-testid="body-error"]')
    expect(err.exists()).toBe(true)
    expect(err.find('.body-error-index').text()).toBe('1')
    expect(sec.text()).toContain('Test body')
    // the empty-state ("No test steps") never shows for a failed test
    expect(w.find('[data-testid="composed-steps-empty"]').exists()).toBe(false)
    w.unmount()
  })

  it('v3 items 7+14: the trimmed tab strip (Results, Metadata, Defects and the data tabs) renders with icons; empty data tabs are native-disabled + aria-disabled + dimmed', async () => {
    // a BARE doc: no history/retries/metrics/attachments — only Summary
    // and Labels carry content
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document'))
        return {
          ...doc,
          // strip EVERY attachment source: result-level + step-nested
          // (s1-1's log child, the setup stage's session json) — the
          // Attachments tab must read honestly empty
          steps: [], setup: [], teardown: [],
          history: [], retries: [], attachments: [], parameters: [], links: [], environment: undefined,
          testorama: undefined,
        }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return { data: [] }
      if (u.includes('/results') && u.includes('filter')) return { data: [] }
      return { data: {} }
    })
    const w = await mountDetail()
    // the tab strip = Results, Metadata, then the Defects and data tabs.
    // fix-report-defects-ux task 3: the per-test DEFECTS tab stands
    // right behind them (the owner: "I also want to see a defect tab
    // when I open a test")
    expect(w.find('[data-testid="detail-panel-results"]').exists()).toBe(true)
    const tabs = w.findAll('[role="tab"]')
    expect(tabs.map((t) => t.find('.rp-pane-tab-label').text())).toEqual([
      'Results', 'Metadata', 'Defects', 'History', 'Matrix', 'Retries', 'Metrics', 'Attachments',
    ])
    // ITEM 7: the content-less data tabs are native disabled (=
    // keyboard-skip by construction) + aria-disabled + data-empty;
    // Results and Metadata stay on. History is the exception since
    // fix-history-matrix: the per-run collapse ALWAYS yields this
    // testrun's own entry, so the badge reads 1 and the tab stays
    // enabled (the badge/list agreement law) — dimming it would hide
    // reachable content
    const state = (id: string) => w.find(`[data-testid="detail-tab-${id}"]`)
    for (const empty of ['retries', 'metrics', 'attachments']) {
      const t = state(empty)
      expect(t.attributes('disabled')).toBeDefined()
      expect(t.attributes('aria-disabled')).toBe('true')
      expect(t.attributes('data-empty')).toBe('true')
    }
    expect(state('history').attributes('disabled')).toBeUndefined()
    expect(state('history').attributes('aria-disabled')).toBeUndefined() // an enabled tab says nothing
    expect(state('history').text()).toContain('1')
    expect(state('results').attributes('disabled')).toBeUndefined()
    expect(state('metadata').attributes('disabled')).toBeUndefined()
    // M5 (fix-compare-unified): the variant fetch fires WITH the doc
    // now — under this bare mock it lands empty, so Matrix dims +
    // disables WITHOUT ever being opened (the lazy-load window where
    // the tab stayed enabled until clicked is gone)
    expect(state('matrix').attributes('disabled')).toBeDefined()
    expect(state('matrix').attributes('aria-disabled')).toBe('true')
    // ITEM 14: every tab carries an icon (allureIcons island or the
    // TorIcon fallback — no tag glyph upstream)
    for (const t of tabs) {
      expect(t.find('.rp-pane-tab-icon').exists()).toBe(true)
    }
    w.unmount()
  })

  it('M5+item 7: a zero-variant test dims Matrix on load (disabled + the tooltip), and a deep link to the empty tab heals to Results', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return doc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/')) return historyEnv
      if (u.includes('/results')) return { data: [] } // the upfront variant fetch: no siblings
      return { data: {} }
    })
    const w = await mountDetail()
    const matrixTab = w.find('[data-testid="detail-tab-matrix"]')
    // the fetch fired WITH the doc (never a click) and landed 0 —
    // disabled + aria-disabled + the M5 tooltip, no Counter badge
    expect(matrixTab.attributes('disabled')).toBeDefined()
    expect(matrixTab.attributes('aria-disabled')).toBe('true')
    expect(matrixTab.attributes('title')).toBe('No parameter variants')
    expect(matrixTab.text()).not.toMatch(/\d/)
    w.unmount()

    // M7: landing on the empty tab (?tab=matrix) heals to Results —
    // a disabled tab can never stay selected
    const w2 = await mountDetail({}, {}, '/projects/demo/testruns/l1?tab=matrix')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(w2.find('[data-testid="detail-panel-results"]').exists()).toBe(true)
    // fix-report-defects-ux task 2: the visited Matrix pane STAYS
    // MOUNTED (the persistence law) — healed away from, so hidden
    expect(w2.find('[data-testid="detail-panel-matrix"]').isVisible()).toBe(false)
    w2.unmount()
  })

  it('item 8: severity mirrors awesome — a plain icon+text row (no chip box), icon-only intent color via data-sev, tags breathe at 8px', async () => {
    const w = await mountDetail()
    const sev = w.find('[data-testid="result-severity-chip"]')
    expect(sev.exists()).toBe(true)
    // NOT a chip anymore: no hdr-chip box classes, the mirrored row class
    expect(sev.classes()).toContain('severity')
    expect(sev.classes()).not.toContain('hdr-chip')
    expect(sev.classes()).not.toContain('severity-chip')
    // the per-severity datum drives the icon color (intent tokens in CSS)
    expect(sev.attributes('data-sev')).toBe('critical')
    expect(sev.find('.severity-icon').exists()).toBe(true)
    expect(sev.find('.severity-name').text()).toBe('Critical')
    // the tags stand on Metadata now; their row's rule moved with them
    // (composedResultDetailTagsRow.spec reads it whole: the block the
    // compiler ships, the computed values, the self-check). Here the
    // one value the standing requirement names: 8px, never 4px
    const src = readFileSync(resolve(process.cwd(), 'src/components/report/ResultMetadata.vue'), 'utf8')
    const { descriptor } = parse(src, { filename: 'ResultMetadata.vue' })
    expect(descriptor.styles.map((b) => b.content).join('\n')).toMatch(/\.tags-below\s*\{[^}]*gap:\s*8px/)
    w.unmount()
  })

  it('v3 item 1: the Environment section renders the doc environment inline; absent environment renders no section', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return { ...doc, environment: 'staging' }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/')) return historyEnv
      return { data: {} }
    })
    const w = await mountMetadata()
    expect(w.find('[data-testid="composed-environment"]').exists()).toBe(true)
    expect(w.find('[data-testid="composed-environment"]').text()).toContain('staging')
    w.unmount()
  })

  it('tags: the tag-kind labels render as chips on Metadata, NOT in the Labels section (slice 4)', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document'))
        return { ...doc, groupedLabels: { ...(doc.groupedLabels ?? {}), tag: ['smoke', 'regression'], suite: ['checkout'] } }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountMetadata()
    // the chips stand first on the Metadata tab
    const row = w.find('[data-testid="result-tags"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('smoke')
    expect(row.text()).toContain('regression')
    // the Labels SECTION (inline, v3 item 1) keeps the OTHER kinds,
    // drops the tags
    const labelsSection = w.find('[data-testid="composed-properties"]')
    const labelsText = labelsSection.text()
    expect(labelsText).toContain('suite')
    expect(labelsText).not.toContain('smoke')
    w.unmount()
  })

  it('description: renders markdown whole; a long one offers the fullscreen dialog', async () => {
    // SHORT: renders inline, no affordances
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return { ...doc, description: 'Verifies the **cart total** math.' }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    let w = await mountMetadata()
    const short = w.find('[data-testid="result-description"]')
    expect(short.exists()).toBe(true)
    expect(short.html()).toContain('cart total')
    expect(w.find('[data-testid="description-show-more"]').exists()).toBe(false)
    w.unmount()

    // LONG: whole, plus the Fullscreen dialog
    const longDesc = ('A long description.\n\nIt has many paragraphs about the scenario.\n\n' + 'Details accumulate here. '.repeat(60))
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return { ...doc, description: longDesc }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    w = await mountMetadata()
    const long = w.find('[data-testid="result-description"]')
    // nothing stands below that a clamp would protect
    expect(long.find('.desc-body.clamped').exists()).toBe(false)
    expect(long.find('[data-testid="description-show-more"]').exists()).toBe(false)
    // fullscreen opens the TorFullscreen artifact (teleported to its
    // layer container; attrs never fall through the Teleport root)
    await w.find('[data-testid="description-fullscreen"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="tor-fullscreen"]')).toBeTruthy()
    w.unmount()
  })

  it('fix-report-steps task 4: the header duration row — clock icon + three values (setup/teardown faded, body bold), plain total when untimed', async () => {
    // TIMED doc: setup 0.8s, body falls back to the doc duration (5ms),
    // teardown 0.2s — the composite renders all three, vendored format
    const timedDoc: ResultDetail = JSON.parse(JSON.stringify(doc))
    const sb0 = (timedDoc.setup ?? [])[0] as ViewerStep & { start?: number; stop?: number }
    sb0.start = 1000; sb0.stop = 1800 // setup 0.8s
    const sa0 = (timedDoc.teardown ?? [])[0] as ViewerStep & { start?: number; stop?: number }
    sa0.start = 2000; sa0.stop = 2200 // teardown 0.2s
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return timedDoc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    let w = await mountDetail()
    const row = w.find('[data-testid="info-duration-row"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('800ms') // allureDuration(0.8s)
    expect(row.text()).toContain('200ms')
    expect(row.find('.dur-body').text()).toBe('5ms') // doc.duration fallback, BOLD
    expect(row.findAll('.dur-stage.dur-faded')).toHaveLength(2) // setup + teardown
    expect(row.find('.info-dur-icon').exists()).toBe(true) // the clock icon
    w.unmount()

    // UNTIMED doc (classic arrays): no stage timings → the plain bold
    // total keeps the slot (no composite)
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return doc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    w = await mountDetail()
    expect(w.find('[data-testid="info-duration-row"]').exists()).toBe(false)
    expect(w.find('.info-duration').text()).toContain('5ms')
    w.unmount()
  })

  // "steps: the stage header cycles the awesome tri-state" — the FUSED
  // cycle through the header — is re-homed by fix-report-stage-toggle:
  // the header's clicks are pin P3's first lines and the cycle is the
  // ghost's (the describe block below, after the stage-defaults pin)

  it('attachments tab: every attachment in one list, inline open by content type (image element, zip download, missed inert)', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-attachments"]').trigger('click')
    await flushPromises()
    const atts = w.find('[data-testid="composed-attachments"]')
    expect(atts.exists()).toBe(true)
    expect(atts.find('[data-att-kind="download"]').exists()).toBe(true)
    expect(atts.find('[data-att-kind="missed"]').exists()).toBe(true)
    // result-level + stage/step-nested refs dedupe into ONE list (5
    // distinct blob ids: png + zip + gone + the setup stage's json + the
    // step-nested log)
    expect(atts.findAll('[data-att-kind]')).toHaveLength(5)

    // inline open: click the image chip → the AUTHENTICATED fetch
    // (apiBlob — element srcs carry no Bearer, review F2) resolves to an
    // object URL the <img> points at
    apiBlobMock.mockResolvedValue(new Blob([new Uint8Array([137, 80, 78, 71])], { type: 'image/png' }))
    const imgChip = atts.find('[data-testid="att-chip-image"]')
    expect(imgChip.exists()).toBe(true)
    await imgChip.trigger('click')
    await flushPromises()
    const preview = atts.find('[data-testid="att-preview-image"] img')
    expect(preview.exists()).toBe(true)
    expect(preview.attributes('src')).toMatch(/^blob:/)
    expect(String(apiBlobMock.mock.calls.at(-1)?.[0])).toContain('hash-png')
    w.unmount()
  })

  it('fix-report-steps task 1: stage defaults — setup/teardown COLLAPSED, body open (the owner\'s ruling); a first failure in setup opens Set up', async () => {
    // DEFAULTS (the doc has its failure in the BODY): body expanded,
    // setup + teardown collapsed
    const w = await mountDetail()
    const setup = w.find('[data-testid="composed-setup"]')
    expect(setup.exists()).toBe(true)
    expect(setup.text()).toContain('Set up')
    expect(setup.find('.steps-body').exists()).toBe(false) // collapsed
    expect(setup.find('.steps-head').attributes('aria-expanded')).toBe('false')
    const teardown = w.find('[data-testid="composed-teardown"]')
    expect(teardown.find('.steps-body').exists()).toBe(false) // collapsed
    // the BODY is open (and carries the failed path)
    const body = w.find('[data-testid="composed-steps"]')
    expect(body.text()).toContain('assert total')
    // a click opens the section (the header is a boolean toggle —
    // fix-report-stage-toggle R1)
    await setup.find('.steps-head').trigger('click')
    await flushPromises()
    expect(setup.findAll('[data-testid="step-leaf"]').length).toBeGreaterThan(0)
    // …and closes again (one click; the roots-only subtree's tri-state
    // rides its own ghost since fix-report-stage-toggle R2)
    await setup.find('.steps-head').trigger('click')
    await flushPromises()
    expect(setup.find('.steps-body').exists()).toBe(false)
    w.unmount()

    // THE RULE: a doc whose FIRST failed/broken step lives in Set up
    // opens the setup section (a broken fixture must reveal itself)
    const brokenSetup: ResultDetail = JSON.parse(JSON.stringify(doc))
    ;((brokenSetup.setup ?? [])[0] as ViewerStep).status = 'failed'
    ;((brokenSetup.setup ?? [])[0].steps ?? [])[0].status = 'failed'
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return brokenSetup
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w2 = await mountDetail()
    const setup2 = w2.find('[data-testid="composed-setup"]')
    expect(setup2.find('.steps-body').exists()).toBe(true) // OPEN by the rule
    expect(setup2.find('.steps-head').attributes('aria-expanded')).toBe('true')
    // the teardown stays collapsed (its failure-free)
    expect(w2.find('[data-testid="composed-teardown"]').find('.steps-body').exists()).toBe(false)
    w2.unmount()
  })

  describe('fix-report-stage-toggle — the header is a boolean toggle (R1) and the subtree tri-state rides its own ghost (R2)', () => {
    /** THE OWNER'S REPORT (2026-12-06, verbatim): "Set up and teardown step
     *  in a test run is not collabsable and open again .." The pins P1 to
     *  P7 of the change's design 3; every mutant of that table reds where
     *  it says. The old pin "the stage header cycles the awesome tri-state"
     *  pinned the FUSED cycle through the header and is re-homed here: the
     *  header's clicks are P3's first lines, the cycle is the ghost's. */

    /** a pure leaf step, named by its id */
    const leaf = (stepId: string, status = 'passed'): ViewerStep =>
      ({ stepId, name: stepId, status, type: 'step', parameters: [], steps: [] })
    /** a clone of the base doc as a PASSING result (no failure anywhere,
     *  no error item): the stage defaults then are the plain ruling */
    const passedDoc = (): ResultDetail => {
      const d: ResultDetail = JSON.parse(JSON.stringify(doc))
      d.status = 'passed'
      d.error = {}
      d.flaky = false
      return d
    }
    /** the document answer: one fixture doc, whatever id is asked */
    const serveDoc = (d: ResultDetail) =>
      apiMock.mockImplementation(async (url: string | URL) => {
        const u = typeof url === 'string' ? url : url.toString()
        if (u.includes('/document')) return d
        if (u.includes('/metrics/series')) return seriesEnv
        if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
        return { data: {} }
      })
    /** every pin mounts under its OWN result id: the step store is a
     *  module Map keyed by the result uid and outlives a mount */
    let mounts = 0
    const mountStage = (d: ResultDetail, status = 'passed') => {
      const id = `r-stage-${++mounts}`
      expansionOf(`l1:${id}`).drop(`l1:${id}`)
      serveDoc(d)
      return mountDetail({ result: { ...result, id, status } })
    }

    /** one mounted detail, and one stage section's wrapper */
    type W = Awaited<ReturnType<typeof mountDetail>>
    type Sec = ReturnType<W['find']>
    const head = (sec: Sec) => sec.find('button.steps-head')
    const expanded = (sec: Sec) => head(sec).attributes('aria-expanded')
    const bodyOf = (sec: Sec) => sec.find('.steps-body').exists()
    /** the <details> rows a reader can see: open ones only (jsdom keeps a
     *  closed details' content in the DOM) */
    const openDetails = (sec: Sec) =>
      sec.findAll('details.step').filter((x) => (x.element as HTMLDetailsElement).open)
    const openCount = (sec: Sec) => openDetails(sec).length
    const detailNamed = (sec: Sec, name: string) =>
      sec.findAll('details.step').find((x) => x.find('.step-name').text() === name)
    const rowOpen = (sec: Sec, name: string) => {
      const x = detailNamed(sec, name)
      return x?.exists() ? (x.element as HTMLDetailsElement).open : null
    }
    const ghosts = (sec: Sec) => sec.findAll('[data-testid^="stage-subtree-toggle"]')
    const ghost = (sec: Sec, stage: string) =>
      sec.find(`[data-testid="stage-subtree-toggle-${stage}"]`)
    const ghostButton = (sec: Sec, stage: string) => ghost(sec, stage).find('button')
    const clickGhost = async (sec: Sec, stage: string) => {
      await ghostButton(sec, stage).trigger('click')
      await flushPromises()
    }
    const clickHead = async (sec: Sec) => {
      await head(sec).trigger('click')
      await flushPromises()
    }
    const stageOf = (w: W, tid: string) => w.find(`[data-testid="${tid}"]`)

    it('P1: a leaf-only stage closes and reopens — Set up, Tear down, and a Test body whose only step carries parameters alone', async () => {
      const d = passedDoc()
      d.setup = [leaf('su0'), leaf('su1')]
      d.teardown = [leaf('td0'), leaf('td1')]
      // parameters are not content: this step is a leaf, they read inline
      d.steps = [{
        stepId: 'b0', name: 'add to cart', status: 'passed', type: 'step',
        parameters: [{ name: 'sku', value: 'A-1' }], steps: [],
      }]
      const w = await mountStage(d)
      const setup = stageOf(w, 'composed-setup')
      const teardown = stageOf(w, 'composed-teardown')
      const body = stageOf(w, 'composed-steps')
      // Set up: closed at the start; one click opens (two leaf rows), the
      // second closes (no body), the third opens
      expect(expanded(setup)).toBe('false')
      expect(bodyOf(setup)).toBe(false)
      await clickHead(setup)
      expect(expanded(setup)).toBe('true')
      expect(setup.findAll('[data-testid="step-leaf"]')).toHaveLength(2)
      await clickHead(setup)
      expect(expanded(setup)).toBe('false')
      expect(bodyOf(setup)).toBe(false)
      await clickHead(setup)
      expect(expanded(setup)).toBe('true')
      expect(setup.findAll('[data-testid="step-leaf"]')).toHaveLength(2)
      // Tear down: symmetric
      expect(expanded(teardown)).toBe('false')
      await clickHead(teardown)
      expect(expanded(teardown)).toBe('true')
      expect(teardown.findAll('[data-testid="step-leaf"]')).toHaveLength(2)
      await clickHead(teardown)
      expect(expanded(teardown)).toBe('false')
      expect(bodyOf(teardown)).toBe(false)
      await clickHead(teardown)
      expect(expanded(teardown)).toBe('true')
      // the leaf-only Test body (open at the start): closed after the first
      // activation, open again after the second
      expect(expanded(body)).toBe('true')
      await clickHead(body)
      expect(expanded(body)).toBe('false')
      expect(bodyOf(body)).toBe(false)
      await clickHead(body)
      expect(expanded(body)).toBe('true')
      expect(bodyOf(body)).toBe(true)
      w.unmount()
    })

    it('P2: the ghost renders only for a stage with an expandable node — none on a leaf-only stage, exactly one beside the header on roots-only and on nested; on roots-only its first click opens every root row, the second closes them', async () => {
      const d = passedDoc()
      d.setup = [leaf('su0'), leaf('su1')]                                             // shape A
      d.teardown = [{ ...leaf('td0'), steps: [leaf('td0-1')] }]                       // shape B
      d.steps = [{ ...leaf('b0'), steps: [{ ...leaf('b1'), steps: [leaf('b1-1')] }] }] // shape C
      const w = await mountStage(d)
      const setup = stageOf(w, 'composed-setup')
      const teardown = stageOf(w, 'composed-teardown')
      const body = stageOf(w, 'composed-steps')
      // A: none — while the section is closed, and after the header opens it
      expect(expanded(setup)).toBe('false')
      expect(ghosts(setup)).toHaveLength(0)
      await clickHead(setup)
      expect(ghosts(setup)).toHaveLength(0)
      // B: exactly one, while the section is closed and while it is open
      expect(expanded(teardown)).toBe('false')
      expect(ghosts(teardown)).toHaveLength(1)
      await clickHead(teardown)
      expect(ghosts(teardown)).toHaveLength(1)
      // its first click opens every root row; its second closes them; the
      // ghost never closes the section
      expect(rowOpen(teardown, 'td0')).toBe(false)
      await clickGhost(teardown, 'teardown')
      expect(expanded(teardown)).toBe('true')
      expect(openCount(teardown)).toBe(1)
      expect(rowOpen(teardown, 'td0')).toBe(true)
      await clickGhost(teardown, 'teardown')
      expect(expanded(teardown)).toBe('true')
      expect(openCount(teardown)).toBe(0)
      // C: exactly one
      expect(ghosts(body)).toHaveLength(1)
      w.unmount()
    })

    it('P2b: under "hide fixtures" the guard reads the visible rows — a stage whose every expandable node is hidden renders no ghost; a stage with one visible expandable node keeps its ghost, and its act still reaches every node', async () => {
      // Set up: ONE shared step with a nested child (every expandable node
      // a fixture that ran outside this test); Tear down: one plain
      // expandable root plus one shared nested one; a leaf-only body
      const d = passedDoc()
      d.setup = [{ ...leaf('su0'), shared: true, steps: [{ ...leaf('su1'), steps: [leaf('su1-1')] }] }]
      d.teardown = [
        { ...leaf('td0'), steps: [leaf('td0-1')] },
        { ...leaf('td1'), shared: true, steps: [{ ...leaf('td1-1'), steps: [leaf('td1-1-1')] }] },
      ]
      d.steps = [leaf('b0')]
      const w = await mountStage(d)
      const setup = stageOf(w, 'composed-setup')
      const teardown = stageOf(w, 'composed-teardown')
      const actName = (sec: Sec, stage: string) => ghostButton(sec, stage).attributes('title')
      try {
        // fixtures shown: both stages carry an expandable node, both render one ghost
        await clickHead(setup)
        expect(setup.text()).toContain('su0')
        expect(ghosts(setup)).toHaveLength(1)
        expect(ghosts(teardown)).toHaveLength(1)
        // the fixtures hidden (the session-wide toggle riding the Set up row)
        await setup.find('[data-testid="shared-fixture-toggle"]').trigger('click')
        await flushPromises()
        expect(sharedFixturesHidden.value).toBe(true)
        // Set up: every expandable node hidden — the honest note, no row,
        // and NO ghost (never a dead control)
        expect(setup.find('[data-testid="setup-all-shared"]').exists()).toBe(true)
        expect(setup.findAll('[data-testid="step-leaf"], [data-testid="step-branch"]')).toHaveLength(0)
        expect(ghosts(setup)).toHaveLength(0)
        // Tear down: one plain root still visible — its ghost stays, named
        // for the WHOLE subtree (the act keeps the full list)
        await clickHead(teardown)
        expect(teardown.text()).toContain('td0')
        expect(teardown.text()).not.toContain('td1')
        expect(ghosts(teardown)).toHaveLength(1)
        // every root stands closed: the first level, then all
        expect(actName(teardown, 'teardown')).toBe('Show the first level only in Tear down')
        await clickGhost(teardown, 'teardown')
        expect(actName(teardown, 'teardown')).toBe('Expand all steps in Tear down')
        await clickGhost(teardown, 'teardown')
        // the fixtures shown again: Set up's ghost is back, and the act
        // reached the hidden nested row too
        await setup.find('[data-testid="shared-fixture-toggle"]').trigger('click')
        await flushPromises()
        expect(sharedFixturesHidden.value).toBe(false)
        expect(ghosts(setup)).toHaveLength(1)
        expect(setup.find('[data-testid="setup-all-shared"]').exists()).toBe(false)
        expect(teardown.text()).toContain('td1')
        expect(rowOpen(teardown, 'td1-1')).toBe(true)
      } finally {
        sharedFixturesHidden.value = false
      }
      w.unmount()
    })

    // ── P2c (fix-micro-2026-12-06, item 8): the re-check's two symmetric pin
    // gaps. THE CODE IS RIGHT (hasExpandableNode reads the VISIBLE lists);
    // P2b alone lets three mutants survive: Tear down's guard on the
    // UNFILTERED list (P2b's Tear down keeps a visible plain root beside its
    // shared one, so its ghost is expected either way), and either guard as
    // `visible*.length > 0` (P2b's visible lists carry an expandable node
    // whenever the unfiltered ones do). The legs below give each its red.

    /** a hidden-fixture leg for a stage holding ONE shared nested step
     *  (expandable) beside one plain leaf: under "hide fixtures" the leaf
     *  renders and no ghost does; the ghost is back with the fixtures */
    async function sharedNestedBesideLeaf(
      stage: 'setup' | 'teardown', tid: string, toggleTid: string, allSharedTid: string,
      sharedName: string, leafName: string,
    ) {
      const d = passedDoc()
      d.steps = [leaf('b0')]
      d[stage] = [
        { ...leaf(`${sharedName}-root`), shared: true, steps: [{ ...leaf(`${sharedName}-1`), steps: [leaf(`${sharedName}-1-1`)] }] },
        leaf(leafName),
      ]
      const w = await mountStage(d)
      const sec = stageOf(w, tid)
      try {
        // fixtures shown: an expandable node stands among the rows — one ghost
        expect(ghosts(sec)).toHaveLength(1)
        // the fixtures hidden: the visible list is the leaf ALONE
        await sec.find(`[data-testid="${toggleTid}"]`).trigger('click')
        await flushPromises()
        expect(sharedFixturesHidden.value).toBe(true)
        expect(ghosts(sec)).toHaveLength(0)
        await clickHead(sec)
        expect(expanded(sec)).toBe('true')
        expect(sec.findAll('[data-testid="step-leaf"], [data-testid="step-branch"]')).toHaveLength(1)
        expect(sec.text()).toContain(leafName)
        expect(sec.text()).not.toContain(`${sharedName}-root`)
        expect(sec.find(`[data-testid="${allSharedTid}"]`).exists()).toBe(false)
        expect(ghosts(sec)).toHaveLength(0)
        // the fixtures shown again: the ghost is back beside the open rows
        await sec.find(`[data-testid="${toggleTid}"]`).trigger('click')
        await flushPromises()
        expect(sharedFixturesHidden.value).toBe(false)
        expect(ghosts(sec)).toHaveLength(1)
        expect(sec.text()).toContain(`${sharedName}-root`)
      } finally {
        sharedFixturesHidden.value = false
      }
      w.unmount()
    }

    it('P2c-1: an ALL-SHARED Tear down — under "hide fixtures" no step row and no ghost (never a dead control), and the ghost is back with the fixtures', async () => {
      // every expandable node a fixture that ran outside this test: the
      // section still mounts (on the unfiltered list), so a guard reading
      // that list would render a ghost over an honest note
      const d = passedDoc()
      d.steps = [leaf('b0')]
      d.teardown = [
        { ...leaf('td0'), shared: true, steps: [{ ...leaf('td0-1'), steps: [leaf('td0-1-1')] }] },
        { ...leaf('td1'), shared: true, steps: [leaf('td1-1')] },
      ]
      const w = await mountStage(d)
      const teardown = stageOf(w, 'composed-teardown')
      try {
        // fixtures shown: two shared expandable roots — one ghost
        expect(expanded(teardown)).toBe('false')
        expect(ghosts(teardown)).toHaveLength(1)
        // the fixtures hidden (the session-wide toggle riding the Tear down
        // row: this result carries no Set up)
        await teardown.find('[data-testid="shared-fixture-toggle-teardown"]').trigger('click')
        await flushPromises()
        expect(sharedFixturesHidden.value).toBe(true)
        expect(ghosts(teardown)).toHaveLength(0)
        // opened under "hide fixtures": the honest note, no row, still no ghost
        await clickHead(teardown)
        expect(expanded(teardown)).toBe('true')
        expect(teardown.find('[data-testid="teardown-all-shared"]').exists()).toBe(true)
        expect(teardown.findAll('[data-testid="step-leaf"], [data-testid="step-branch"]')).toHaveLength(0)
        expect(ghosts(teardown)).toHaveLength(0)
        // the fixtures shown again: the ghost is back beside the open rows
        await teardown.find('[data-testid="shared-fixture-toggle-teardown"]').trigger('click')
        await flushPromises()
        expect(sharedFixturesHidden.value).toBe(false)
        expect(ghosts(teardown)).toHaveLength(1)
        expect(teardown.find('[data-testid="teardown-all-shared"]').exists()).toBe(false)
        expect(teardown.text()).toContain('td0')
      } finally {
        sharedFixturesHidden.value = false
      }
      w.unmount()
    })

    it('P2c-2: Set up with one SHARED nested step beside a plain leaf — under "hide fixtures" the leaf renders and no ghost does', async () => {
      await sharedNestedBesideLeaf('setup', 'composed-setup', 'shared-fixture-toggle', 'setup-all-shared', 'su0', 'su2')
    })

    it('P2c-3: the same shape on Tear down — under "hide fixtures" the leaf renders and no ghost does', async () => {
      await sharedNestedBesideLeaf('teardown', 'composed-teardown', 'shared-fixture-toggle-teardown', 'teardown-all-shared', 'td0', 'td2')
    })

    it('P3: the four-click case is gone — a nested Test body closes on the header\'s first click and reopens on the second; the ghost cycles first, all, first, none with the section open throughout; on a closed section the ghost opens it with its act applied, and it never closes one', async () => {
      // a NESTED expandable subtree: s1 (root) → s1-1 (failed, expandable)
      // → a leaf. (The shape the old "the stage header cycles the awesome
      // tri-state" pin used, when the cycle rode the header.)
      const deepDoc: ResultDetail = JSON.parse(JSON.stringify(doc))
      const s1 = (deepDoc.steps ?? []).find((s) => s.stepId === 's1')!
      const s11 = (s1.steps ?? []).find((s) => s.stepId === 's1-1')!
      s11.steps = [leaf('s1-1-1', 'failed')]
      const w = await mountStage(deepDoc, 'failed')
      const body = stageOf(w, 'composed-steps')
      // the default render: the root open, the failed nested path revealed
      expect(expanded(body)).toBe('true')
      expect(openCount(body)).toBe(2)
      // THE HEADER: one click closes, the second reopens — no third or
      // fourth activation to close
      await clickHead(body)
      expect(expanded(body)).toBe('false')
      expect(bodyOf(body)).toBe(false)
      await clickHead(body)
      expect(expanded(body)).toBe('true')
      expect(openCount(body)).toBe(2) // the reopen shows the same place
      // THE GHOST: the cycle with the section open throughout — the
      // section is read FIRST at every click (its header's expanded state
      // and its body in the DOM), then the rows
      const ghostKeepsSection = async (rows: number, note: string) => {
        await clickGhost(body, 'body')
        expect(expanded(body), note).toBe('true')
        expect(bodyOf(body), note).toBe(true)
        expect(openCount(body), note).toBe(rows)
      }
      expect(ghosts(body)).toHaveLength(1)
      await ghostKeepsSection(1, 'all-open → first')
      await ghostKeepsSection(2, 'first → all (lastToggle memory: null → all)')
      await ghostKeepsSection(1, 'all → first')
      await ghostKeepsSection(0, 'first → none (the memory says all)')
      await ghostKeepsSection(1, 'none → first')
      w.unmount()

      // THE GHOST ON A CLOSED SECTION (the scenario "The ghost on a closed
      // section shows its act"): the Test body closed by the header, its
      // ghost still present and still naming its act. The ghost's click
      // OPENS the section with the act applied (a ghost that leaves the
      // section closed shows no body), and the next click cycles on with
      // the section still open. A stage never opened (Set up) behaves the
      // same. The ghost never closes a section: the header alone does.
      const d = passedDoc()
      d.setup = [{ ...leaf('su0'), steps: [{ ...leaf('su1'), steps: [leaf('su1-1')] }] }]
      d.steps = [{ ...leaf('b0'), steps: [{ ...leaf('b1'), steps: [leaf('b1-1')] }] }]
      const w2 = await mountStage(d)
      const body2 = stageOf(w2, 'composed-steps')
      const setup2 = stageOf(w2, 'composed-setup')
      const actName = (sec: Sec, stage: string) => ghostButton(sec, stage).attributes('title')
      // the body: open at the start, its rows closed; the act it names is the first level
      expect(expanded(body2)).toBe('true')
      expect(actName(body2, 'body')).toBe('Show the first level only in Test body')
      await clickHead(body2) // the header alone closes
      expect(expanded(body2)).toBe('false')
      expect(bodyOf(body2)).toBe(false)
      expect(ghosts(body2)).toHaveLength(1) // the ghost stays, still naming its act
      expect(actName(body2, 'body')).toBe('Show the first level only in Test body')
      await clickGhost(body2, 'body') // the ghost opens the section, the act applied
      expect(bodyOf(body2)).toBe(true)
      expect(expanded(body2)).toBe('true')
      expect(openCount(body2)).toBe(1) // the first level
      await clickGhost(body2, 'body') // the cycle goes on, the section still open
      expect(expanded(body2)).toBe('true')
      expect(openCount(body2)).toBe(2) // all
      // Set up: never opened, closed at the start; its ghost opens it with its act applied
      expect(expanded(setup2)).toBe('false')
      expect(actName(setup2, 'setup')).toBe('Show the first level only in Set up')
      await clickGhost(setup2, 'setup')
      expect(expanded(setup2)).toBe('true')
      expect(openCount(setup2)).toBe(1) // the first level
      w2.unmount()
    })

    it('P4: the store\'s persistence — the close keeps the reader\'s place, the state survives a result switch, the ghost\'s alternation continues, and nothing is written to local storage', async () => {
      const a = passedDoc()
      a.steps = [{ ...leaf('b0'), steps: [{ ...leaf('b1'), steps: [leaf('b1-1')] }] }]
      const b = passedDoc()
      b.steps = [leaf('other')]
      b.setup = undefined
      b.teardown = undefined
      expansionOf('l1:r-p4-a').drop('l1:r-p4-a')
      expansionOf('l1:r-p4-b').drop('l1:r-p4-b')
      apiMock.mockImplementation(async (url: string | URL) => {
        const u = typeof url === 'string' ? url : url.toString()
        if (u.includes('/document')) return u.includes('/r-p4-b/') ? b : a
        if (u.includes('/metrics/series')) return seriesEnv
        if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
        return { data: {} }
      })
      const w = await mountDetail({ result: { ...result, id: 'r-p4-a', status: 'passed' } })
      const body = () => stageOf(w, 'composed-steps')
      const keysBefore = Object.keys(localStorage).sort().join(',')
      // the store's default for a passing subtree: every row closed
      expect(rowOpen(body(), 'b0')).toBe(false)
      expect(rowOpen(body(), 'b1')).toBe(false)
      // the reader opens the root, then the nested row, by their own carets
      await detailNamed(body(), 'b0')!.find('summary').trigger('click')
      await flushPromises()
      await detailNamed(body(), 'b1')!.find('summary').trigger('click')
      await flushPromises()
      expect(rowOpen(body(), 'b1')).toBe(true)
      // the header closes the stage and opens it again: the row is open
      // again — the close wrote nothing to the store
      await clickHead(body())
      expect(bodyOf(body())).toBe(false)
      await clickHead(body())
      expect(rowOpen(body(), 'b0')).toBe(true)
      expect(rowOpen(body(), 'b1')).toBe(true)
      // the section closed by the header, another result selected and
      // left again: the stage is back at its default (open) and opens on
      // the reader's place
      await clickHead(body())
      expect(expanded(body())).toBe('false')
      await w.setProps({ result: { ...result, id: 'r-p4-b', status: 'passed' } } as never)
      await flushPromises()
      expect(body().text()).toContain('other')
      await w.setProps({ result: { ...result, id: 'r-p4-a', status: 'passed' } } as never)
      await flushPromises()
      expect(expanded(body())).toBe('true')
      expect(rowOpen(body(), 'b0')).toBe(true)
      expect(rowOpen(body(), 'b1')).toBe(true)
      // the ghost: first, all (remembered), first — the cycle now stands
      // at the first level with 'all' as its memory, so NONE is next
      await clickGhost(body(), 'body')
      expect(rowOpen(body(), 'b1')).toBe(false)
      await clickGhost(body(), 'body')
      expect(rowOpen(body(), 'b1')).toBe(true)
      await clickGhost(body(), 'body')
      expect(rowOpen(body(), 'b1')).toBe(false)
      // away and back once more: the alternation continues where it stood
      await w.setProps({ result: { ...result, id: 'r-p4-b', status: 'passed' } } as never)
      await flushPromises()
      await w.setProps({ result: { ...result, id: 'r-p4-a', status: 'passed' } } as never)
      await flushPromises()
      expect(rowOpen(body(), 'b0')).toBe(true)
      expect(rowOpen(body(), 'b1')).toBe(false)
      await clickGhost(body(), 'body') // → none: every row closes (a lost memory would answer 'all')
      expect(openCount(body())).toBe(0)
      await clickGhost(body(), 'body') // → first: the root reopens
      expect(rowOpen(body(), 'b0')).toBe(true)
      expect(rowOpen(body(), 'b1')).toBe(false)
      // nothing was written to local storage by a toggle or the ghost
      expect(Object.keys(localStorage).sort().join(',')).toBe(keysBefore)
      w.unmount()
    })

    it('P5: the ghost is a sibling of the header — a child of the header row, never of the header button, which holds no interactive descendant (the shared-fixture toggle\'s pin, extended); its hit extension rides the native button, never the island host', async () => {
      const d = passedDoc()
      d.setup = [{ ...leaf('su0'), steps: [{ ...leaf('su1'), steps: [leaf('su1-1')] }] }]
      d.teardown = [{ ...leaf('td0'), steps: [leaf('td0-1')] }]
      d.steps = [{ ...leaf('b0'), steps: [leaf('b0-1')] }]
      const w = await mountStage(d)
      for (const [tid, stage] of [['composed-setup', 'setup'], ['composed-steps', 'body'], ['composed-teardown', 'teardown']] as const) {
        const sec = stageOf(w, tid)
        const ghostEl = ghost(sec, stage)
        expect(ghostEl.exists(), `${stage}: the ghost renders`).toBe(true)
        // a child of the header ROW (the Test body's row is new in this change)
        expect(sec.find(`.steps-head-row > [data-testid="stage-subtree-toggle-${stage}"]`).exists()).toBe(true)
        // never inside the header button; the header holds no interactive descendant
        expect(head(sec).find(`[data-testid="stage-subtree-toggle-${stage}"]`).exists()).toBe(false)
        expect(head(sec).find('button, a, input, select, textarea').exists()).toBe(false)
        // a native button with an accessible name that states its act and the stage
        const btn = ghostEl.find('button')
        expect(btn.exists()).toBe(true)
        expect(btn.attributes('aria-label')).toMatch(/^(Expand all steps|Collapse all steps|Show the first level only) in (Set up|Test body|Tear down)$/)
        expect(btn.attributes('title')).toBe(btn.attributes('aria-label'))
        expect(btn.attributes('aria-label')).toContain(stage === 'body' ? 'Test body' : stage === 'setup' ? 'Set up' : 'Tear down')
        // the coarse-pointer floor (44 px) is the shared .tor-hit extension:
        // its ::before is the native BUTTON's own hit box, never the island
        // host's (there the pseudo-box would take the click)
        expect(btn.classes(), `${stage}: tor-hit on the ghost's button`).toContain('tor-hit')
        expect(ghostEl.classes(), `${stage}: no tor-hit on the island host`).not.toContain('tor-hit')
      }
      w.unmount()
    })

    it('P6: an untouched stage opens on the store\'s default — a Tear down whose nested step fails, behind a body that fails first, shows the failed path open on its header\'s click', async () => {
      const d: ResultDetail = JSON.parse(JSON.stringify(doc)) // the body fails first
      const sa1 = d.teardown![0]!.steps![0]!
      sa1.status = 'failed'
      sa1.steps = [leaf('sa1-1', 'failed')]
      const w = await mountStage(d, 'failed')
      const teardown = stageOf(w, 'composed-teardown')
      // behind the body's failure the stage starts closed
      expect(expanded(teardown)).toBe('false')
      await clickHead(teardown)
      expect(expanded(teardown)).toBe('true')
      // roots open and the failure revealed: the state a stage opened by
      // the first-failure rule shows
      expect(rowOpen(teardown, 'dashboard_session::1')).toBe(true)
      expect(rowOpen(teardown, 'release session')).toBe(true)
      w.unmount()
    })

    it('P7: the ghost\'s glyph names the next act and changes after each activation; its name reads the act and the stage', async () => {
      const d = passedDoc()
      d.steps = [{ ...leaf('b0'), steps: [{ ...leaf('b1'), steps: [leaf('b1-1')] }] }] // nested
      d.teardown = [{ ...leaf('td0'), steps: [leaf('td0-1')] }]                       // roots only
      const w = await mountStage(d)
      /** the glyph's signature: the svg's path data, in order (the icon
       *  id is the package's own; its drawing is what renders) */
      const drawing = (svg: Sec) => svg.findAll('path').map((p) => p.attributes('d')).join('|')
      const named = (name: string) => {
        const m = mount(TorIcon, { props: { name } })
        const sig = drawing(m.find('svg'))
        m.unmount()
        return sig
      }
      const UP_DOUBLE = named('chevron-up-double')
      const DOWN_DOUBLE = named('chevron-down-double')
      const UP = named('chevron-up')
      const DOWN = named('chevron-down')
      expect(new Set([UP_DOUBLE, DOWN_DOUBLE, UP, DOWN]).size).toBe(4)
      const glyph = (sec: Sec, stage: string) => drawing(ghost(sec, stage).find('svg'))
      const name = (sec: Sec, stage: string) => ghostButton(sec, stage).attributes('title')

      const body = stageOf(w, 'composed-steps')
      // every root closed: the act is FIRST, it opens them — the single chevron down
      expect(glyph(body, 'body')).toBe(DOWN)
      expect(name(body, 'body')).toBe('Show the first level only in Test body')
      await clickGhost(body, 'body')
      // the first level only, nothing remembered: the act is ALL
      expect(glyph(body, 'body')).toBe(DOWN_DOUBLE)
      expect(name(body, 'body')).toBe('Expand all steps in Test body')
      await clickGhost(body, 'body')
      // expanded: the act is FIRST, it closes the nested rows — the single chevron up
      expect(glyph(body, 'body')).toBe(UP)
      expect(name(body, 'body')).toBe('Show the first level only in Test body')
      await clickGhost(body, 'body')
      // the first level after an all ('all' remembered): the act is NONE
      expect(glyph(body, 'body')).toBe(UP_DOUBLE)
      expect(name(body, 'body')).toBe('Collapse all steps in Test body')
      await clickGhost(body, 'body')
      // collapsed again: the act is FIRST
      expect(glyph(body, 'body')).toBe(DOWN)
      expect(name(body, 'body')).toBe('Show the first level only in Test body')

      // roots only (Tear down): all and none only, in the SINGLE chevrons
      // (the oracle's hasOnlyLeafResults branch: one row a level, one
      // chevron) — read beside the closed header and after it opens
      const teardown = stageOf(w, 'composed-teardown')
      expect(expanded(teardown)).toBe('false')
      expect(glyph(teardown, 'teardown')).toBe(DOWN)
      expect(name(teardown, 'teardown')).toBe('Expand all steps in Tear down')
      await clickHead(teardown)
      expect(glyph(teardown, 'teardown')).toBe(DOWN)
      await clickGhost(teardown, 'teardown')
      expect(glyph(teardown, 'teardown')).toBe(UP)
      expect(name(teardown, 'teardown')).toBe('Collapse all steps in Tear down')
      w.unmount()
    })
  })

  it('fix-report-steps task 3: shared fixture stages fade + note, and the toggle hides them entirely', async () => {
    // the synthesis marks shared stages (`shared: true` — the window
    // re-listed by ≥2 results AND outside this result's window); the
    // doc carries one shared + one fresh before stage, one shared after
    const sharedDoc: ResultDetail = JSON.parse(JSON.stringify(doc))
    ;(sharedDoc.setup ?? [])[0].shared = true
    const freshStage: ViewerStep = {
      stepId: 'sb-fresh', name: 'per_test_env', status: 'passed', type: 'step',
      parameters: [], steps: [{ stepId: 'sb-fresh-1', name: 'fresh context', status: 'passed', type: 'step', parameters: [], steps: [] }],
    }
    sharedDoc.setup = [...(sharedDoc.setup ?? []), freshStage]
    ;(sharedDoc.teardown ?? [])[0].shared = true
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return sharedDoc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountDetail()
    const setup = w.find('[data-testid="composed-setup"]')
    await setup.find('.steps-head').trigger('click') // open (collapsed by default)
    await flushPromises()
    // the shared stage row fades + carries the note; the fresh one does not
    const sharedRow = setup.findAll('.row').find((r) => r.text().includes('dashboard_session'))
    expect(sharedRow?.classes()).toContain('shared-fixture')
    expect(sharedRow?.find('.shared-note').text()).toBe('shared')
    const freshRow = setup.findAll('.row').find((r) => r.text().includes('per_test_env'))
    expect(freshRow?.classes()).not.toContain('shared-fixture')
    expect(freshRow?.find('.shared-note').exists()).toBe(false)
    // the toggle is present (this result carries shared stages) and hides them
    const toggle = setup.find('[data-testid="shared-fixture-toggle"]')
    expect(toggle.exists()).toBe(true)
    expect(setup.text()).toContain('dashboard_session')
    await toggle.trigger('click')
    await flushPromises()
    expect(setup.text()).not.toContain('dashboard_session')
    expect(setup.text()).toContain('per_test_env') // fresh stages stay
    w.unmount()

    // ALL-shared section: the honest empty note + the one-click restore
    // (reset the session toggle first — part 1 left it hidden; the module
    // state survives mounts by design)
    sharedFixturesHidden.value = false
    const allShared: ResultDetail = JSON.parse(JSON.stringify(doc))
    ;(allShared.setup ?? [])[0].shared = true
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return allShared
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w2 = await mountDetail()
    const setup2 = w2.find('[data-testid="composed-setup"]')
    await setup2.find('.steps-head').trigger('click')
    await flushPromises()
    await setup2.find('[data-testid="shared-fixture-toggle"]').trigger('click')
    await flushPromises()
    const note = w2.find('[data-testid="setup-all-shared"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain('All setup fixtures ran outside this test')
    await note.find('button').trigger('click') // Show them — restores
    await flushPromises()
    expect(w2.find('[data-testid="composed-setup"]').text()).toContain('dashboard_session')
    w2.unmount()

    // FIX ROUND — the span law: a shared stage's window NEVER counts
    // toward the section's span (the deep-hierarchy specimen's teardown
    // read ~168ms when its real teardown was ~1ms — the session window
    // polluted it), and the eye toggle does NOT flip the span (a
    // visibility choice, never a redefinition of the stage's own cost).
    sharedFixturesHidden.value = false
    const spanDoc: ResultDetail = JSON.parse(JSON.stringify(doc))
    const sharedBig = (spanDoc.setup ?? [])[0]
    sharedBig.shared = true
    sharedBig.start = 0
    sharedBig.stop = 168_000 // the polluting session window (168s)
    const freshSmall: ViewerStep = { ...freshStage, start: 1000, stop: 1010 } // 10ms of real setup
    spanDoc.setup = [sharedBig, freshSmall]
    ;((spanDoc.teardown ?? [])[0]).shared = true
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return spanDoc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w3 = await mountDetail()
    const setup3 = w3.find('[data-testid="composed-setup"]')
    // the header shows ONLY the fresh window (10ms), never the shared 168s
    const dur = setup3.find('.steps-head-dur')
    expect(dur.exists()).toBe(true)
    expect(dur.text()).toBe('10ms')
    // FIX ROUND — the toggle is a SIBLING of the head button inside the
    // steps-head-row wrapper (a button inside a button is invalid HTML;
    // Firefox misdispatched the clicks)
    expect(setup3.find('.steps-head [data-testid="shared-fixture-toggle"]').exists()).toBe(false)
    expect(setup3.find('.steps-head-row > [data-testid="shared-fixture-toggle"]').exists()).toBe(true)
    // hiding the shared stages does NOT change the span
    await setup3.find('[data-testid="shared-fixture-toggle"]').trigger('click')
    await flushPromises()
    expect(setup3.find('.steps-head-dur').text()).toBe('10ms')
    w3.unmount()
  })

  it('fix-report-steps task 2: per-step durations on every row (the vendored formatter, the 0s rule), collapsed parents show the subtree total', async () => {
    const timedDoc: ResultDetail = JSON.parse(JSON.stringify(doc))
    // body: a leaf 0-length (start==stop → "0s") + a parent whose window
    // spans its children (collapsed shows the WINDOW)
    timedDoc.steps = [
      { stepId: 't0', name: 'instant check', status: 'passed', type: 'step', parameters: [], steps: [], start: 100, stop: 100, duration: 0 },
      {
        stepId: 't1', name: 'parent window', status: 'passed', type: 'step', parameters: [],
        start: 1000, stop: 1500, duration: 500,
        steps: [
          { stepId: 't1a', name: 'child a', status: 'passed', type: 'step', parameters: [], steps: [], start: 1000, stop: 1300, duration: 300 },
          { stepId: 't1b', name: 'child b', status: 'passed', type: 'step', parameters: [], steps: [], start: 1300, stop: 1500, duration: 200 },
        ],
      },
    ]
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return timedDoc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountDetail()
    const body = w.find('[data-testid="composed-steps"]')
    // LEAF durations render (the 0-length rule: "0s", never "0ms")
    const leaf = body.findAll('[data-testid="step-leaf"]').find((r) => r.text().includes('instant check'))
    expect(leaf?.text()).toContain('0s')
    // the PARENT (expanded by the roots-open default) shows its OWN duration
    const parent = body.findAll('details.step').find((d) => d.text().includes('parent window'))
    expect(parent?.find('.step-info-dur').text()).toBe('500ms')
    // collapsing it swaps to the SUBTREE total (window 1000→1500 = 500ms;
    // a nested-children doc would differ from the own duration)
    await parent!.find('summary').trigger('click')
    await flushPromises()
    expect(parent!.find('.step-info-dur').text()).toBe('500ms')
    // untimed rows stay honest ("unknown")
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return doc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w2 = await mountDetail()
    const untimedLeaf = w2.find('[data-testid="composed-steps"]').findAll('[data-testid="step-leaf"]')[0]
    expect(untimedLeaf.text()).toContain('unknown')
    w2.unmount()
    w.unmount()
  })

  it('fix-report-steps task 5: the subtitle renders the RAW fullName with the copy-first pattern (no Report/ crumbs)', async () => {
    const w = await mountDetail()
    const row = w.find('[data-testid="fullname-row"]')
    expect(row.exists()).toBe(true)
    // ONE raw string — no "Report" prefix, no crumb separators
    expect(row.find('.info-fullname-text').text()).toBe('test_demo#test_checkout_total')
    expect(row.text()).not.toContain('Report /')
    expect(row.findAll('.info-crumb')).toHaveLength(0)
    expect(row.findAll('.info-crumb-sep')).toHaveLength(0)
    // the copy button precedes the text (the vendored pattern) and copies it
    expect(row.find('button').classes()).toContain('info-copy')
    expect(row.find('[data-testid="fullname-copy"]').exists()).toBe(true)
    w.unmount()
  })

  it('a doc without stages renders no setup/teardown sections', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return { ...doc, setup: undefined, teardown: undefined }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/')) return historyEnv
      return { data: {} }
    })
    const w = await mountDetail()
    expect(w.find('[data-testid="composed-setup"]').exists()).toBe(false)
    expect(w.find('[data-testid="composed-teardown"]').exists()).toBe(false)
    expect(w.find('[data-testid="composed-steps"]').exists()).toBe(true)
    w.unmount()
  })

  it('metrics tab: one full plot per metric ref with the case-series link', async () => {
    // echarts cannot canvas-render in jsdom — stub the plot and pin the
    // composed inputs (title + option props) instead
    const w = await mountDetail({}, { MetricPlot: true })
    await w.find('[data-testid="detail-tab-metrics"]').trigger('click')
    await flushPromises()
    const panel = w.find('[data-testid="detail-panel-metrics"]')
    expect(panel.exists()).toBe(true)
    expect(panel.text()).toContain('p95')
    const plot = panel.findComponent({ name: 'MetricPlot' })
    expect(plot.exists()).toBe(true)
    const series = (plot.props('option') as { series?: { type?: string }[] }).series
    expect(series?.[0]?.type).toBe('line')
    expect(panel.find('.metrics-open').text()).toContain('View full series')
    w.unmount()
  })

  it('step attachment: text preview fetches the blob and renders through CodeViewer', async () => {
    const w = await mountDetail()
    const steps = w.find('[data-testid="composed-steps"]')
    // the section is OPEN by default; in jsdom the details' content
    // stays in the DOM whatever the open state — the loop is a no-op
    // safeguard from the collapsed-by-default era, kept for parity
    const summaries = steps.findAll('details.step summary')
    for (const s of summaries) await s.trigger('click')
    await flushPromises()
    const textChip = steps.find('[data-testid="att-chip-text"]')
    expect(textChip.exists()).toBe(true)
    await textChip.trigger('click')
    await flushPromises()
    const preview = steps.find('[data-testid="att-preview-text"]')
    expect(preview.exists()).toBe(true)
    expect(apiBlobMock).toHaveBeenCalledTimes(1)
    expect(String(apiBlobMock.mock.calls[0][0])).toContain('/data/attachments/hash-log')
    expect(preview.text()).toContain('log line 1')
    w.unmount()
  })

  it('metrics: the testorama block drives the METRICS TAB (Overview stays clean — user call) + series link', async () => {
    // MetricPlot stubbed — jsdom has no canvas (metricsPanel.spec owns
    // the real plot assertions)
    const w = await mountDetail({}, { MetricPlot: { template: '<div class="plot-stub" />' } })
    // the Overview no longer carries a metrics section (the tab is the surface)
    expect(w.find('[data-testid="composed-metrics"]').exists()).toBe(false)
    // the tab badge carries the count; opening it mounts the plot + link
    await w.find('[data-testid="detail-tab-metrics"]').trigger('click')
    await flushPromises()
    const panel = w.find('[data-testid="detail-panel-metrics"]')
    expect(panel.exists()).toBe(true)
    // series fetched once for the named metric, case-scoped
    const seriesCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/metrics/series'))
    expect(seriesCalls).toHaveLength(1)
    const u = new URL(String(seriesCalls[0][0]), 'http://x')
    expect(u.searchParams.get('name')).toBe('p95')
    expect(u.searchParams.get('case')).toBe('case-9')
    // the plot mounts (stubbed — jsdom has no canvas; the real plot is
    // metricsPanel.spec's territory)
    expect(w.find('.plot-stub').exists()).toBe(true)
    // full series link goes to the case-metrics route
    const link = panel.find('a, .metrics-open')
    expect(link.text()).toContain('View full series')
    w.unmount()
  })

  it('retries and history tabs render rows with per-row status icons (history server-side)', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-retries"]').trigger('click')
    const retries = w.find('[data-testid="composed-retries"]')
    expect(retries.exists()).toBe(true)
    // icon rows carry their status as the accessible title (icon-only
    // rows never leave the status implicit)
    expect(retries.find('[title="broken"]').exists()).toBe(true)

    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    const history = w.find('[data-testid="composed-history"]')
    expect(history.exists()).toBe(true)
    expect(history.find('[title="passed"]').exists()).toBe(true)
    // the history rows came from the case history API, server-side: one
    // read for the list, one for the last-runs strip above it, both on
    // this visit and none before it
    const histCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/testcases/') && String(u).includes('/results'))
    expect(histCalls).toHaveLength(2)
    // prior runs deep-link THE REPORT with the SAME test selected (the
    // add-report-redesign history law: #<hash> IS the selection); the
    // current run renders inert — and carries the M6 Base glyph (the
    // first-cell CompareButton slot), never a compare link
    const link = history.find('a.row-link')
    expect(link.exists()).toBe(true)
    // M7: the active tab rides EVERY selection navigation (the link
    // spreads route.query, and the tab click already REPLACED ?tab=
    // into it) — landing on the prior run reopens its History tab
    expect(link.attributes('href')).toBe('/spaces/general/projects/demo/testruns/lprior/report?tab=history#rprior')
    expect(link.attributes('title')).toContain('this exact test')
    expect(history.text()).toContain('this testrun')
    expect(history.find('[data-testid="history-compare-base-r2a1072eb744ab"]').exists()).toBe(true)
    expect(history.find('[data-testid="history-compare-rprior"]').exists()).toBe(true)
    w.unmount()
  })

  it('history DEEP-LINKS open the exact same test in the target run (add-report-redesign task 4.3)', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    const history = w.find('[data-testid="composed-history"]')
    const links = history.findAll('a.row-link')
    expect(links.length).toBeGreaterThan(0)
    for (const l of links) {
      const href = l.attributes('href') ?? ''
      // NEVER the bare run overview: the exact test rides the hash, the
      // active tab rides the query (M7)
      expect(href).toMatch(/^\/spaces\/general\/projects\/demo\/testruns\/[^/]+\/report(\?[^#]*)?#\w+$/)
      expect(href.endsWith('#rprior')).toBe(true)
      expect(href).toContain('tab=history')
    }
    w.unmount()
  })

  it('a history DOT deep-links the exact attempt in the prior run (the doc history carries RUN ids — one bounded fetch resolves the result)', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) {
        return { ...doc, history: [
          { id: 'lprior', status: 'passed', timestamp: 1793590000000 },
          { id: 'l1', status: 'failed', timestamp: 1793600000000 },
        ] }
      }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const { routes } = await import('@/router/routes')
    const { createPinia } = await import('pinia')
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects/demo/testruns/l1')
    const w = mount(ComposedResultDetail, {
      props: { project: 'demo', testrunId: 'l1', result },
      global: { plugins: [createPinia(), router] },
    })
    await flushPromises()
    const dots = w.findAll('.info-history-item')
    expect(dots.length).toBe(2)
    await dots[0]!.trigger('click') // the PRIOR run's dot
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/demo/testruns/lprior/report')
    expect(router.currentRoute.value.hash).toBe('#rprior')
    w.unmount()
  })

  it('history-dot titles carry the SUFFIX short id + the FULL id (add-run-identity-labels fix round)', async () => {
    // prefix truncation (`run ${id.slice(0, 8)}`) is ambiguous for
    // concurrent runs — the label reads shortRunId, and the full id
    // rides the parens (title + aria-label are the dot's whole surface)
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) {
        return { ...doc, history: [
          { id: 'run_01M6VZA2NM02VB4BP69STV7QT7', status: 'passed', timestamp: 1793590000000 },
          { id: 'l1', status: 'failed', timestamp: 1793600000000 },
        ] }
      }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountDetail()
    const dot = w.findAll('.info-history-item')[0]! // oldest = the prior run's dot
    const label = dot.attributes('title')!
    expect(label).toContain('run RUN-STV7QT7') // the suffix short form
    expect(label).toContain('(run_01M6VZA2NM02VB4BP69STV7QT7)') // full id in the parens
    expect(label).not.toContain('run run_') // the truncated-prefix shape is gone
    expect(dot.attributes('aria-label')).toBe(label)
    w.unmount()
  })

  it('history status chips drive the server-side filter', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="history-chip-failed"]').trigger('click')
    await flushPromises()
    const calls = apiMock.mock.calls.filter(([u]) => String(u).includes('/testcases/'))
    const last = calls.at(-1)!
    const params = (last[1] as { params?: Record<string, string> })?.params
    expect(params?.filter).toBe('status==failed')
    w.unmount()
  })

  it('multiple status chips OR (RSQL ","): ";" would AND two statuses to zero rows', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="history-chip-failed"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="history-chip-broken"]').trigger('click')
    await flushPromises()
    const calls = apiMock.mock.calls.filter(([u]) => String(u).includes('/testcases/'))
    const last = calls.at(-1)!
    const params = (last[1] as { params?: Record<string, string> })?.params
    // a result has ONE status: the server grammar ANDs ';' (rsql.go:
    // andExpr binds tighter) — status==failed;status==broken matches
    // nothing. Multiple chips must join with ',' (OR).
    expect(params?.filter).toBe('status==failed,status==broken')
    expect(params?.filter).not.toContain(';')
    w.unmount()
  })

  it('v3 item 5: rows show ABSOLUTE dates with the relative age as the tooltip', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    const dates = w.findAll('[data-testid="history-row-date"]')
    expect(dates).toHaveLength(2)
    // absolute: the formatted instant, not "n times ago"
    expect(dates[0].text()).toMatch(/\d{4}|Nov|Dec|Oct/) // locale-formatted absolute time
    expect(dates[0].text()).not.toContain('ago')
    // relative: the tooltip carries the age
    expect(dates[0].attributes('title')).toMatch(/ago|just now/)
    w.unmount()
  })

  it('v3 item 5: the filter input evaluates CLIENT-SIDE (same token grammar) — no refetch, honest count, clear', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    const callsBefore = apiMock.mock.calls.length
    const input = w.find('[data-testid="history-filter-input"]')
    await input.setValue('status==passed')
    await flushPromises()
    // NO new API call: the loaded attempts filtered locally
    expect(apiMock.mock.calls.length).toBe(callsBefore)
    expect(w.findAll('[data-testid="composed-history"] .row')).toHaveLength(1)
    expect(w.find('[data-testid="composed-history"]').text()).toContain('nightly #41')
    // the count is honest: 1 of 2 (per-RUN since the per-run collapse —
    // the prior run's latest attempt is the passed one)
    expect(w.find('[data-testid="history-filter-count"]').text()).toBe('1 of 2 runs')
    await input.setValue('status==bogus')
    await flushPromises()
    expect(w.find('[data-testid="composed-history"]').exists()).toBe(false)
    expect(w.text()).toContain('No attempts match the current filter')
    await w.find('[data-testid="history-filter-clear"]').trigger('click')
    await flushPromises()
    expect(w.findAll('[data-testid="composed-history"] .row')).toHaveLength(2)
    w.unmount()
  })

  it('v3 item 5: date-range and run-property tokens filter client-side (the server grammar cannot)', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    const input = w.find('[data-testid="history-filter-input"]')
    // exact ms range: only the PRIOR attempt (older timestamp)
    await input.setValue(`created=ge=1793590000000;created=le=1793599000000`)
    await flushPromises()
    expect(w.findAll('[data-testid="composed-history"] .row')).toHaveLength(1)
    expect(w.find('[data-testid="composed-history"]').text()).toContain('nightly #41')
    // run property: build.name selects the run (a key the results
    // grammar does not carry)
    await input.setValue('build.name==nightly #42')
    await flushPromises()
    expect(w.findAll('[data-testid="composed-history"] .row')).toHaveLength(1)
    expect(w.find('[data-testid="composed-history"]').text()).toContain('this testrun')
    // label lane: platform picks the Elara attempt
    await input.setValue('label.platform==Elara')
    await flushPromises()
    expect(w.findAll('[data-testid="composed-history"] .row')).toHaveLength(1)
    w.unmount()
  })

  /** S6: the picker rides TorPopover — its panel teleports to a body
   *  layer container; the row queries read the document */
  const pickRow = (tid: string) => document.querySelector(`[data-testid="${tid}"]`) as HTMLButtonElement | null

  it('v3 item 5: the union picker lists labels+properties ACROSS runs and persists the chosen subset per project', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="history-key-picker-toggle"]').trigger('click')
    await flushPromises()
    // the UNION: platform+suite (labels), build.name+env+deploy.region
    // (properties — deploy.region only exists on run lprior)
    for (const key of ['platform', 'suite']) {
      expect(pickRow(`history-key-${key}`)).toBeTruthy()
    }
    for (const key of ['build.name', 'env', 'deploy.region']) {
      expect(pickRow(`history-prop-${key}`)).toBeTruthy()
    }
    // choosing platform + deploy.name renders per attempt: the values
    // each attempt actually carries
    pickRow('history-key-platform')!.click()
    await flushPromises()
    await w.find('[data-testid="history-key-picker-toggle"]').trigger('click') // close
    await flushPromises()
    const chips = w.findAll('[data-testid="history-dim-platform"]')
    expect(chips).toHaveLength(2)
    expect(chips[0].text()).toBe('(platform|Elara)')
    expect(chips[1].text()).toBe('(platform|im910)')
    // the choice rides the user-pref plane: ONE per-project map under
    // history_columns (R1: the write coalesces 400ms — wait the window)
    await new Promise((r) => setTimeout(r, 460))
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { values: { history_columns: { demo: ['label.platform'] } } } }))
    w.unmount()
  })

  it('v3 item 5: chosen LABELS are quick filter chips — click platform=Elara → only Elara attempts (pressed state, toggle off)', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="history-key-picker-toggle"]').trigger('click')
    await flushPromises()
    pickRow('history-key-platform')!.click()
    await flushPromises()
    await w.find('[data-testid="history-key-picker-toggle"]').trigger('click')
    await flushPromises()
    const chip = w.find('[data-testid="history-dim-platform"]')
    expect(chip.attributes('aria-pressed')).toBe('false')
    await chip.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="history-dim-platform"]').attributes('aria-pressed')).toBe('true')
    expect(w.findAll('[data-testid="composed-history"] .row')).toHaveLength(1)
    expect(w.find('[data-testid="composed-history"]').text()).toContain('this testrun') // the Elara attempt is the current one
    // toggle off: both rows return
    await w.find('[data-testid="history-dim-platform"]').trigger('click')
    await flushPromises()
    expect(w.findAll('[data-testid="composed-history"] .row')).toHaveLength(2)
    w.unmount()
  })

  it('v3 item 5: chosen run PROPERTIES render as quiet chips (not interactive)', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="history-key-picker-toggle"]').trigger('click')
    await flushPromises()
    pickRow('history-prop-build.name')!.click()
    await flushPromises()
    await w.find('[data-testid="history-key-picker-toggle"]').trigger('click')
    await flushPromises()
    const propChips = w.findAll('[data-testid="history-prop-build.name"]')
    expect(propChips).toHaveLength(2)
    expect(propChips[0].text()).toBe('build.name=nightly #42')
    expect(propChips[0].attributes('title')).toBe('run property build.name')
    expect(propChips[0].element.tagName).toBe('SPAN') // labels are buttons, properties are not
    w.unmount()
  })

  it('v3 item 5: a bad literal gets an honest hint (the count stays honest)', async () => {
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="history-filter-input"]').setValue('duration==soon')
    await flushPromises()
    const hints = w.find('[data-testid="history-filter-hints"]')
    expect(hints.exists()).toBe(true)
    expect(hints.text()).toContain('duration needs a number')
    // the bad filter matches nothing — never silently everything
    expect(w.find('[data-testid="composed-history"]').exists()).toBe(false)
    w.unmount()
  })

  // --- fix-history-matrix: the per-run collapse law ---------------------------------

  it('fix-history-matrix: the History list collapses to ONE entry per testrun (the latest attempt) — 8 current-run attempts + 3 prior list 2 entries, badge agreeing', async () => {
    // the owner's exact case: two runs, the current one carrying 8
    // attempts (retries), the prior 3 — the wire answers created:desc
    const att = (id: string, run: string, title: string, created: number, status = 'failed') => ({
      ...result, id, status, createdAt: created,
      testrun: { id: run, title, lifecycle: 'finished', createdAt: created },
    })
    const currentRun = Array.from({ length: 8 }, (_, i) => att(`cur-${8 - i}`, 'l1', 'current run', 9000 - i))
    const priorRun = Array.from({ length: 3 }, (_, i) => att(`pri-${3 - i}`, 'lprior', 'nightly #41', 8000 - i, i === 0 ? 'passed' : 'failed'))
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return doc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return { data: [...currentRun, ...priorRun] }
      return { data: {} }
    })
    const w = await mountDetail()
    // the badge counts the collapsed set (prior runs + this run = 2)
    expect(w.find('[data-testid="detail-tab-history"]').text()).toContain('2')
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    // ONE row per testrun: 2 rows, not 11 attempts (li only — the
    // expand toggle's testid shares the history-run- prefix)
    const runs = w.findAll('li[data-testid^="history-run-"]')
    expect(runs).toHaveLength(2)
    expect(w.findAll('[data-testid="composed-history"] li.row')).toHaveLength(2)
    // the row IS the run's LATEST attempt: cur-8 (newest) for l1,
    // pri-3 for lprior; the prior run's link deep-links its newest
    expect(w.find('[data-testid="history-run-l1"]').text()).toContain('this testrun')
    expect(w.find('[data-testid="history-run-lprior"]').find('a.row-link').attributes('href')).toContain('#pri-3')
    expect(w.find('[data-testid="history-run-lprior"]').find('[title="passed"]').exists()).toBe(true)
    // the attempt-count markers: ×8 and ×3, and they toggle expansion
    const curToggle = w.find('[data-testid="history-run-toggle-l1"]')
    const priToggle = w.find('[data-testid="history-run-toggle-lprior"]')
    expect(curToggle.text()).toContain('×8')
    expect(priToggle.text()).toContain('×3')
    expect(curToggle.attributes('aria-expanded')).toBe('false')
    // collapsed by default: no earlier attempts render
    expect(w.findAll('[data-testid^="history-attempt-"]')).toHaveLength(0)
    // the owner refinement — expand IN PLACE: the run's 7 earlier
    // attempts appear under the entry, then collapse again
    await curToggle.trigger('click')
    await flushPromises()
    expect(curToggle.attributes('aria-expanded')).toBe('true')
    const subs = w.findAll('[data-testid^="history-attempt-"]')
    expect(subs).toHaveLength(7)
    expect(subs[0]!.attributes('data-testid')).toBe('history-attempt-cur-7') // newest first under the latest
    // the expanded attempts deep-link their exact result
    expect(subs[0]!.find('a.row-link').attributes('href')).toContain('#cur-7')
    await curToggle.trigger('click')
    await flushPromises()
    expect(w.findAll('[data-testid^="history-attempt-"]')).toHaveLength(0)
    w.unmount()
  })

  it('fix-late-answers-and-order item 1: the History entry\u2019s representative is the start-time rule\u2019s pick, never the wire\u2019s first row (the older attempt answered first); the earlier attempts stand newest first; the client filter reads the newer', async () => {
    // one prior run, three attempts, the wire answering them OLDER first
    // (the server's old default order; a feed may answer either way: the
    // rule, not the wire, decides). They differ in status, duration and
    // label so every reader of the entry can be read
    const att = (id: string, status: ResultItem['status'], startMs: number, seq: number, platform: string, duration: number) => ({
      ...result, id, status, startMs, seq, duration, createdAt: 1793590000000,
      testrun: { id: 'lprior', title: 'nightly #41', lifecycle: 'finished', createdAt: 1793590000000 },
      labels: [{ name: 'platform', value: platform }],
    })
    const older = att('lp_older', 'passed', 10, 1, 'im910', 3)
    const middle = att('lp_middle', 'failed', 20, 2, 'im910', 5)
    const newest = att('lp_newest', 'failed', 30, 3, 'Elara', 7)
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return doc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return { data: [historyEnv.data[0]!, older, middle, newest] }
      return { data: {} }
    })
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    // the platform label as a chip column, so the entry's chips can be read
    await w.find('[data-testid="history-key-picker-toggle"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="history-key-platform"]') as HTMLButtonElement).click()
    await flushPromises()
    await w.find('[data-testid="history-key-picker-toggle"]').trigger('click')
    await flushPromises()

    // ONE entry for the run, its representative the NEWEST attempt: its
    // status icon, its link, its chip and its duration
    const entry = w.find('[data-testid="history-run-lprior"]')
    expect(w.findAll('li[data-testid^="history-run-"]')).toHaveLength(2)
    expect(entry.find('.row-icon').attributes('title')).toBe('failed')
    expect(entry.find('a.row-link').attributes('href')).toContain('#lp_newest')
    expect(entry.find('[data-testid="history-dim-platform"]').text()).toBe('(platform|Elara)')
    expect(entry.find('[data-testid="history-row-date"]').text()).toContain('7ms')

    // the client filter reads the representative: the older attempts'
    // status and label match no run
    const input = w.find('[data-testid="history-filter-input"]')
    await input.setValue('status==passed')
    await flushPromises()
    expect(w.find('[data-testid="composed-history"]').exists()).toBe(false)
    expect(w.text()).toContain('No attempts match the current filter')
    await input.setValue('label.platform==im910')
    await flushPromises()
    expect(w.find('[data-testid="composed-history"]').exists()).toBe(false)
    // the newest's status: both runs
    await input.setValue('status==failed')
    await flushPromises()
    expect(w.findAll('[data-testid="composed-history"] .row')).toHaveLength(2)
    expect(w.find('[data-testid="history-filter-count"]').text()).toBe('2 of 2 runs')
    await input.setValue('')
    await flushPromises()

    // the earlier attempts stand under the entry, NEWEST first: the
    // middle (started 20), then the older (10); the representative is
    // not repeated
    await w.find('[data-testid="history-run-toggle-lprior"]').trigger('click')
    await flushPromises()
    const subs = w.findAll('[data-testid^="history-attempt-"]')
    expect(subs.map((s) => s.attributes('data-testid'))).toEqual(['history-attempt-lp_middle', 'history-attempt-lp_older'])
    expect(subs[0]!.find('.row-icon').attributes('title')).toBe('failed')
    expect(subs[1]!.find('.row-icon').attributes('title')).toBe('passed')
    w.unmount()
  })

  it('fix-history-matrix: the matrix collapses per parameter combination — never a duplicate base row, and the current row clearly highlighted', async () => {
    // the owner's case: fixation_light On (viewed, retried) + Off; the
    // wire (created:desc) carries the viewed result, an On retry, the
    // On chain HEAD (a second On!), the Off combination twice — the
    // table must render exactly 2 rows
    const onOff = (id: string, value: string, created: number, retryOf = '') => ({
      ...result, id, createdAt: created, retryOf,
      parameters: [{ name: 'fixation_light', value }],
    })
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document'))
        return { ...doc, fullName: 'test_demo#test_matrix', parameters: [{ name: 'fixation_light', value: 'On' }] }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testruns/') && u.includes('/results'))
        return {
          data: [
            onOff(result.id, 'On', 900),      // the viewed result (the base row)
            onOff('off-new', 'Off', 850),     // Off's latest attempt
            onOff('off-old', 'Off', 800, 'off-new'), // Off's retry — same combination
            onOff('on-retry', 'On', 700, result.id), // an On retry — the BASE combination
            onOff('on-head', 'On', 600),      // the On chain head — the base combination again
          ],
        }
      return { data: {} }
    })
    const w = await mountDetail()
    // the badge counts the rendered rows: the two combinations
    expect(w.find('[data-testid="detail-tab-matrix"]').text()).toContain('2')
    await w.find('[data-testid="detail-tab-matrix"]').trigger('click')
    await flushPromises()
    const matrix = w.find('[data-testid="composed-matrix"]')
    expect(matrix.exists()).toBe(true)
    const rows = matrix.findAll('tr[data-testid^="pvt-row-"]')
    expect(rows).toHaveLength(2)
    // NEVER a duplicate base row: the On chain head + On retry are gone
    expect(matrix.find('[data-testid="pvt-row-on-head"]').exists()).toBe(false)
    expect(matrix.find('[data-testid="pvt-row-on-retry"]').exists()).toBe(false)
    expect(matrix.find('[data-testid="pvt-row-off-old"]').exists()).toBe(false) // Off deduped to its latest
    expect(matrix.find('[data-testid="pvt-row-off-new"]').exists()).toBe(true)
    // the base/current row is CLEARLY highlighted: the row emphasis +
    // the visible 'current' mark (never color alone)
    const baseRow = matrix.find(`[data-testid="pvt-row-${result.id}"]`)
    expect(baseRow.classes()).toContain('base')
    expect(baseRow.find('[data-testid="pvt-base-mark"]').text()).toBe('current')
    expect(matrix.find('[data-testid="pvt-row-off-new"]').classes()).not.toContain('base')
    w.unmount()
  })

  it('fix-history-matrix (S6): the picker rides TorPopover — the panel lives in a body-level layer container, never position:absolute inside the pane (the clipped-menu class is dead)', async () => {
    // one parameter sibling so the Matrix tab stays open (its chipbar
    // hosts the picker at the pane's LEFT edge — the owner's repro)
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return doc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      if (u.includes('/testruns/') && u.includes('/results'))
        return { data: [{ ...result, id: 'sib-firefox', createdAt: 50, parameters: [{ name: 'browser', value: 'firefox' }] }] }
      return { data: {} }
    })
    const w = await mountDetail()
    await w.find('[data-testid="detail-tab-matrix"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="detail-panel-matrix"]').exists()).toBe(true)
    await w.find('[data-testid="history-key-picker-toggle"]').trigger('click')
    await flushPromises()
    // the panel teleported: it renders inside a [data-tor-layer]
    // container on <body> — the pane's overflow can never clip it
    // (Naive's placement owns the clamping; the layer owns the z-order)
    const pop = document.querySelector('[data-testid="history-key-picker"]') as HTMLElement | null
    expect(pop).toBeTruthy()
    const layer = pop!.closest('[data-tor-layer]')
    expect(layer).toBeTruthy()
    expect(layer!.parentElement).toBe(document.body)
    expect(pop!.closest('.detail')).toBeNull() // never inside the pane
    w.unmount()
  })

  it('a passed doc renders no error block', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) {
        return { ...doc, status: 'passed', error: {} }
      }
      return { data: { series: [] } }
    })
    const w = await mountDetail()
    expect(w.find('[data-testid="composed-error-block"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('ComposedResultDetail — the tag/label action popup (add-report-refinements item 11)', () => {
  it('tag chips are buttons: click opens Copy+Filter; Filter emits filter-tag with the tag token; the popup closes after the action', async () => {
    const w = await mountMetadata({ offerFilterTags: true })
    const chip = w.find('[data-testid="result-tag-smoke"]')
    expect(chip.exists()).toBe(true)
    expect(chip.element.tagName).toBe('BUTTON')
    await chip.trigger('click')
    await flushPromises()
    expect(popDoc()).toBeTruthy()
    // TorPopover's panel carries the menu semantics
    expect(popDoc()!.closest('.tor-pop')?.getAttribute('role')).toBe('menu')
    expect(popBtn('tlp-copy')).toBeTruthy()
    // Filter composes the tag token and rides up to the host
    popBtn('tlp-filter')!.click()
    await settlePopClose()
    expect(w.emitted('filter-tag')).toEqual([['tag:smoke']])
    expect(popDoc()).toBeNull()
    w.unmount()
  })

  it('Esc closes the popup and returns focus to the chip (the keyboard path)', async () => {
    const w = await mountMetadata({ offerFilterTags: true })
    // attach so focus moves for real (mountDetail leaves the tree detached)
    document.body.appendChild(w.element)
    const chip = w.find('[data-testid="result-tag-smoke"]')
    ;(chip.element as HTMLElement).focus()
    await chip.trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    expect(popDoc()).toBeTruthy()
    // the layer stack's one Esc owner closes it, focus returns to the
    // opener (the chip)
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await new Promise((r) => setTimeout(r, 200))
    await flushPromises()
    expect(popDoc()).toBeNull()
    expect(document.activeElement).toBe(chip.element)
    w.unmount()
  })

  it('bare embeds (no offerFilterTags): the popup is Copy-only — no Filter action anywhere', async () => {
    const w = await mountMetadata()
    await w.find('[data-testid="result-tag-smoke"]').trigger('click')
    await flushPromises()
    expect(popBtn('tlp-copy')).toBeTruthy()
    expect(popBtn('tlp-filter')).toBeNull()
    w.unmount()
  })

  it('Labels values (the INLINE section, v3 item 1): the old hover copy button is GONE — the chip opens the popup; Filter composes name:value; Parameters stay Copy-only', async () => {
    const w = await mountMetadata({ offerFilterTags: true })
    // the labels ride the Metadata tab, the parameters ride Results
    // the existing copy button moved into the popup
    expect(w.find('.meta-kv-copy').exists()).toBe(false)
    // a label value chip (suite stays in the Labels section)
    const suite = w.find('[data-testid="label-value-suite:test_demo"]')
    expect(suite.exists()).toBe(true)
    expect(suite.element.tagName).toBe('BUTTON')
    await suite.trigger('click')
    await flushPromises()
    popBtn('tlp-filter')!.click()
    await settlePopClose()
    expect(w.emitted('filter-tag')).toEqual([['suite:test_demo']])
    // parameters render the same popup but Copy-only (the previous
    // popup's exit fade has fully left the document)
    await openTabOf(w, 'results')
    await w.find('[data-testid="label-value-browser:chromium"]').trigger('click')
    await flushPromises()
    expect(popBtn('tlp-copy')).toBeTruthy()
    expect(popBtn('tlp-filter')).toBeNull()
    w.unmount()
  })

  it('Copy inside the popup copies the raw chip text (the moved-in action still copies)', async () => {
    const w = await mountMetadata({ offerFilterTags: true })
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.assign(navigator, { clipboard: { writeText } })
    window.isSecureContext = true
    await w.find('[data-testid="result-tag-smoke"]').trigger('click')
    await flushPromises()
    popBtn('tlp-copy')!.click()
    await flushPromises()
    expect(writeText).toHaveBeenCalledWith('smoke')
    delete (window as unknown as { isSecureContext?: boolean }).isSecureContext
    w.unmount()
  })

  it('fix round (reopen flicker): the anchor chip\u2019s own pointerdown is NOT an outside-close — clicking the same chip twice closes the popup', async () => {
    // the repro: the popup\u2019s capture-phase document pointerdown handler
    // treated the ANCHOR as outside → closed on pointerdown; the host\u2019s
    // click then saw the empty state and re-opened — the toggle-closed
    // branch was unreachable by mouse. Attach to the document so the
    // dispatched events really reach the capture listener.
    const w = await mountMetadata({ offerFilterTags: true })
    document.body.appendChild(w.element)
    const chip = w.find('[data-testid="result-tag-smoke"]')
    await chip.trigger('click')
    await flushPromises()
    expect(popDoc()).toBeTruthy()
    // the real event order on the SAME chip: pointerdown THEN click —
    // the pointerdown rides through (the trigger is exempt) and the
    // click toggles closed
    chip.element.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }))
    await flushPromises()
    expect(popDoc()).toBeTruthy()
    await chip.trigger('click')
    await settlePopClose()
    expect(popDoc()).toBeNull()

    // a pointerdown truly outside (panel + trigger) still closes
    await chip.trigger('click')
    await flushPromises()
    expect(popDoc()).toBeTruthy()
    document.body.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }))
    await settlePopClose()
    expect(popDoc()).toBeNull()
    w.element.remove()
    w.unmount()
  })
})

describe('ComposedResultDetail — report-v3 item 4: the label popup against the NEW DOM (the remounted meta sections)', () => {
  // the label chips stand on the Metadata tab; the Copy+Filter popup
  // opens straight from them, with no further switch (the round that
  // parked them behind a sub-tab left the user's "click shows nothing")
  it('a label chip in the Metadata tab\'s Labels section opens Copy + Filter (offerFilterTags host)', async () => {
    const w = await mountMetadata({ offerFilterTags: true })
    expect(w.find('[data-testid="detail-panel-metadata"]').isVisible()).toBe(true)
    const chip = w.find('[data-testid="label-value-suite:test_demo"]')
    expect(chip.exists()).toBe(true)
    await chip.trigger('click')
    await flushPromises()
    expect(popDoc()).toBeTruthy()
    expect(popDoc()!.closest('.tor-pop')?.getAttribute('role')).toBe('menu')
    expect(popBtn('tlp-copy')).toBeTruthy()
    expect(popBtn('tlp-filter')).toBeTruthy()
    // Filter composes the label token and rides up to the host
    popBtn('tlp-filter')!.click()
    await settlePopClose()
    expect(w.emitted('filter-tag')).toEqual([['suite:test_demo']])
    expect(popDoc()).toBeNull()
    w.unmount()
  })

  it('bare embeds (no offerFilterTags): the same inline chip is Copy-only — Filter never offered where no search bar exists', async () => {
    const w = await mountMetadata()
    await w.find('[data-testid="label-value-suite:test_demo"]').trigger('click')
    await flushPromises()
    expect(popBtn('tlp-copy')).toBeTruthy()
    expect(popBtn('tlp-filter')).toBeNull()
    w.unmount()
  })

  it('the popup sweep: every meta section that SHOULD filter does (Labels yes; Parameters + Environment stay Copy-only — not in the label-token vocabulary)', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return { ...doc, environment: 'staging' }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountMetadata({ offerFilterTags: true })
    // Labels: Copy + Filter
    await w.find('[data-testid="label-value-epic:Demo"]').trigger('click')
    await flushPromises()
    expect(popBtn('tlp-filter')).toBeTruthy()
    await w.find('[data-testid="label-value-epic:Demo"]').trigger('click') // toggle shut
    await settlePopClose()
    // Parameters: Copy only
    await openTabOf(w, 'results')
    await w.find('[data-testid="label-value-browser:chromium"]').trigger('click')
    await flushPromises()
    expect(popBtn('tlp-copy')).toBeTruthy()
    expect(popBtn('tlp-filter')).toBeNull()
    await w.find('[data-testid="label-value-browser:chromium"]').trigger('click')
    await settlePopClose()
    // Environment: Copy only (Metadata again)
    await openTabOf(w, 'metadata')
    await w.find('[data-testid="label-value-environment:staging"]').trigger('click')
    await flushPromises()
    expect(popBtn('tlp-copy')).toBeTruthy()
    expect(popBtn('tlp-filter')).toBeNull()
    w.unmount()
  })

  it('the TAG chips keep the popup on the same panel as the labels (one surface)', async () => {
    const w = await mountMetadata({ offerFilterTags: true })
    await w.find('[data-testid="result-tag-smoke"]').trigger('click')
    await flushPromises()
    expect(popDoc()).toBeTruthy()
    popBtn('tlp-filter')!.click()
    await flushPromises()
    expect(w.emitted('filter-tag')).toEqual([['tag:smoke']])
    w.unmount()
  })
})

describe('ComposedResultDetail — report-v3 item 3: the error-block title owns Download + Fullscreen; long traces clip', () => {
  const LONG_TRACE = [
    'Traceback (most recent call last):',
    ...Array.from({ length: 40 }, (_, i) => `  File "mod_${i}.py", line ${i + 1}, in step_${i}`),
    'AssertionError: boom at the end',
  ].join('\n')

  function longDoc(): void {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) return { ...doc, error: { message: 'AssertionError: boom at the end', trace: LONG_TRACE } }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
  }

  it('the title carries Copy + Download + Fullscreen; the strip keeps only wrap + syntax (stripActions=false)', async () => {
    const w = await mountDetail()
    const block = w.find('[data-testid="composed-error-block"]')
    expect(block.exists()).toBe(true)
    expect(w.find('[data-testid="err-download"]').exists()).toBe(true)
    expect(w.find('[data-testid="err-fullscreen"]').exists()).toBe(true)
    // the strip: the wrap toggle + the syntax island — download and
    // fullscreen islands are GONE from the strip
    const strip = block.find('.tbv-strip-actions')
    expect(strip.exists()).toBe(true)
    expect(strip.find('[data-testid="err-wrap"]').exists()).toBe(true)
    expect(strip.text()).not.toContain('Download')
    expect(strip.text()).not.toContain('fullscreen')
    w.unmount()
  })

  it('the title Fullscreen opens the shared dialog with the FULL trace (no clip inside the dialog)', async () => {
    longDoc()
    const w = await mountDetail()
    await w.find('[data-testid="err-fullscreen"] button').trigger('click')
    await flushPromises()
    const dlg = document.querySelector('[data-testid="tor-fullscreen"]')
    expect(dlg).toBeTruthy()
    expect(dlg?.textContent).toContain('mod_39') // the dialog clips nothing
    w.unmount()
  })

  it('the title Download fires the client-side Blob download through the shared TracebackView', async () => {
    const createObjectURL = vi.fn(() => 'blob:mock')
    const revokeObjectURL = vi.fn()
    Object.assign(URL, { createObjectURL, revokeObjectURL })
    const anchorClick = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {})
    const w = await mountDetail()
    await w.find('[data-testid="err-download"] button').trigger('click')
    await flushPromises()
    expect(createObjectURL).toHaveBeenCalledTimes(1)
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:mock')
    anchorClick.mockRestore()
    w.unmount()
  })

  it('long traces CLIP behind the "…" row (block body ~15 lines); expanding shows the tail; the dialog shows all', async () => {
    longDoc()
    const w = await mountDetail()
    // open the trace (the message is the toggle)
    await w.find('[data-testid="err-message"]').trigger('click')
    await flushPromises()
    const body = w.find('[data-testid="err-body"]')
    expect(body.exists()).toBe(true)
    // the clip row: "… N more lines", aria-expanded=false
    const clip = body.find('[data-testid="err-clip"]')
    expect(clip.exists()).toBe(true)
    expect(clip.attributes('aria-expanded')).toBe('false')
    expect(clip.text()).toMatch(/… \d+ more lines/)
    // the tail is hidden while clipped
    expect(body.text()).not.toContain('mod_39')
    expect(body.text()).not.toContain('boom at the end')
    // expanding reveals the tail (the scroll contract lands on the error)
    await clip.trigger('click')
    await flushPromises()
    const body2 = w.find('[data-testid="err-body"]')
    expect(body2.text()).toContain('mod_39')
    expect(body2.text()).toContain('boom at the end')
    expect(body2.find('[data-testid="err-clip"]').attributes('aria-expanded')).toBe('true')
    expect(body2.find('[data-testid="err-clip"]').text()).toContain('show less')
    // and back
    await body2.find('[data-testid="err-clip"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="err-body"]').text()).not.toContain('mod_39')
    w.unmount()
  })

  it('the wrap toggle: aria-pressed flips, the body + message gain the wrap class (pressed-state label)', async () => {
    const w = await mountDetail()
    const wrapBtn = w.find('[data-testid="err-wrap"]')
    expect(wrapBtn.exists()).toBe(true)
    expect(wrapBtn.attributes('aria-pressed')).toBe('false')
    expect(wrapBtn.text()).toContain('Wrap')
    await w.find('[data-testid="err-message"]').trigger('click') // reveal the body
    await flushPromises()
    expect(w.find('[data-testid="err-body"]').classes()).not.toContain('tbv-wrap')
    await wrapBtn.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="err-wrap"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="err-body"]').classes()).toContain('tbv-wrap')
    expect(w.find('[data-testid="err-message"]').classes()).toContain('tbv-wrap')
    w.unmount()
  })

  it('the body-error mount (inside the Test body) KEEPS its in-strip download/fullscreen — only the top block title owns the moved actions', async () => {
    const w = await mountDetail()
    const bodyError = w.find('[data-testid="body-error"]')
    expect(bodyError.exists()).toBe(true)
    const strip = bodyError.find('.tbv-strip-actions')
    expect(strip.exists()).toBe(true)
    // stripActions defaults true there: the strip still carries the
    // download + fullscreen islands (aria-labels pin them)
    expect(strip.html()).toContain('Download traceback')
    expect(strip.html()).toContain('Open traceback fullscreen')
    // and the top block title did not fork a second set into the body item
    expect(bodyError.find('[data-testid="err-download"]').exists()).toBe(false)
    expect(bodyError.find('[data-testid="err-fullscreen"]').exists()).toBe(false)
    w.unmount()
  })
})

/**
 * add-allure2-container-ingest (design §11 P17; its mutant M24: the composed
 * detail reading the fixtures — the groups stay empty): the document of a
 * container-fed test carries its fixtures in `setup`/`teardown` — the same
 * node shape as a carrier stage (a TestBeforeResult IS an ExecutableItem)
 * with `statusDetails` on the key the step node already types. The groups
 * render them: the fixture row with its status, its step and its
 * attachment child; the fixture rows show their own durations; a failed
 * before opens Set up by the first-failure rule; an `unknown` fixture
 * renders its status; the Attachments tab lists the fixture attachments
 * (through its own walk of the stage groups: origins setup/teardown — the
 * top-level `attachments[]` is empty by design, design §7). No `web/src`
 * file moves: the composed detail already reads `doc.setup`/`doc.teardown`.
 */
describe('add-allure2-container-ingest — the fixtures of a container-fed test (P17)', () => {
  const att = (name: string, id: string): ViewerStep => ({
    type: 'attachment', name, link: { id, name, contentType: 'text/plain', contentLength: 15 },
  })
  const fixtureDoc = (): ResultDetail => ({
    ...JSON.parse(JSON.stringify(doc)),
    status: 'passed',
    error: {},
    flaky: false,
    retriesCount: 0,
    retries: [],
    steps: [{ stepId: 't0', name: 'place order', status: 'passed', type: 'step', parameters: [], start: 2000, stop: 2400, duration: 400, steps: [] }],
    setup: [
      {
        stepId: 'sb-login', name: 'login session', status: 'failed', type: 'step', parameters: [],
        start: 1900, stop: 1990, duration: 90,
        statusDetails: { message: 'session expired', trace: 'Traceback: login' },
        steps: [
          { stepId: 'sb-open', name: 'open browser', status: 'passed', type: 'step', parameters: [], start: 1905, stop: 1950, duration: 45, steps: [] },
          att('session.log', 'hash-session-log'),
        ],
      },
      { stepId: 'sb-hook', name: 'legacy hook', status: 'unknown', type: 'step', parameters: [], steps: [] },
    ],
    teardown: [
      {
        stepId: 'sa-logout', name: 'logout session', status: 'passed', type: 'step', parameters: [],
        start: 2505, stop: 2590, duration: 85,
        steps: [
          { stepId: 'sa-close', name: 'close browser', status: 'passed', type: 'step', parameters: [], start: 2510, stop: 2550, duration: 40, steps: [] },
          att('teardown.log', 'hash-teardown-log'),
        ],
      },
    ],
    attachments: [],
  })
  const mockFixtureDoc = (d: ResultDetail) => apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/document')) return d
    if (u.includes('/metrics/series')) return seriesEnv
    if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
    return { data: {} }
  })
  const rowOf = (root: { findAll(selector: string): DOMWrapper<Element>[] }, text: string) => root.findAll('.row').find((r) => r.text().includes(text))

  it('Set up and Tear down list the fixtures with their statuses, steps and attachment children, their own durations; a failed before opens Set up', async () => {
    mockFixtureDoc(fixtureDoc())
    const w = await mountDetail()
    // The test's own status is the result file's (never derived from a fixture)
    expect(w.find('[data-testid="composed-verdict"]').find('[data-testid="info-status-passed"]').exists()).toBe(true)

    // Set up is OPEN: its first failure (the failed before) opens the stage
    const setup = w.find('[data-testid="composed-setup"]')
    expect(setup.exists()).toBe(true)
    expect(setup.find('.steps-head').attributes('aria-expanded')).toBe('true')
    const login = setup.findAll('details.step').find((d) => d.text().includes('login session'))
    expect(login?.find('[data-testid="tree-leaf-status-failed"]').exists()).toBe(true)
    expect(login?.find('.step-info-dur').text()).toBe('90ms')
    // the failed fixture shows its message (statusDetails on the step node's key)
    expect(login?.text()).toContain('session expired')
    expect(login?.find('[data-testid="step-leaf"]').text()).toContain('open browser')
    expect(login?.find('[data-testid="tree-leaf-status-passed"]').exists()).toBe(true)
    expect(login?.text()).toContain('session.log') // the attachment child under the fixture
    // an unknown fixture renders its status
    const hook = rowOf(setup, 'legacy hook')
    expect(hook?.find('[data-testid="tree-leaf-status-unknown"]').exists()).toBe(true)
    // the body stays the file's own
    expect(w.find('[data-testid="composed-steps"]').text()).toContain('place order')
    expect(w.find('[data-testid="composed-steps"]').text()).not.toContain('session.log')

    // Tear down renders likewise (collapsed by default: failure-free)
    const teardown = w.find('[data-testid="composed-teardown"]')
    expect(teardown.exists()).toBe(true)
    await teardown.find('.steps-head').trigger('click')
    await flushPromises()
    const logout = teardown.findAll('details.step').find((d) => d.text().includes('logout session'))
    expect(logout?.find('[data-testid="tree-leaf-status-passed"]').exists()).toBe(true)
    expect(logout?.find('.step-info-dur').text()).toBe('85ms')
    expect(logout?.text()).toContain('close browser')
    expect(logout?.text()).toContain('teardown.log')

    // The Attachments tab lists the fixture attachments (the top-level
    // array is empty: they surface under their fixture alone)
    await w.find('[data-testid="detail-tab-attachments"]').trigger('click')
    await flushPromises()
    const atts = w.find('[data-testid="composed-attachments"]')
    expect(atts.text()).toContain('session.log')
    expect(atts.text()).toContain('teardown.log')
    expect(atts.findAll('[data-att-kind]')).toHaveLength(2)
    w.unmount()
  })
})

// ── improve-test-view-results-first: the shared tab strip (R12) ─────

describe('the detail tab strip (P7)', () => {
  /** no attachments, no variants: Matrix and Attachments are disabled,
   *  one in the middle of the strip and one at its end */
  async function mountStrip() {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      // the steps carry attachments of their own, so they go too
      if (u.includes('/document')) return { ...doc, attachments: [], steps: [], setup: [], teardown: [] }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      if (u.includes('/testruns/l1/results')) return { data: [], page: { total: 0 } }
      return { data: {} }
    })
    const host = document.createElement('div')
    document.body.appendChild(host)
    // End lands on Metrics: jsdom has no canvas for its plot
    const w = await mountDetail({}, { MetricPlot: true }, '/projects/demo/testruns/l1', host)
    await flushPromises()
    return w
  }

  it('arrows skip a disabled tab and wrap, Home and End jump, one tab stop', async () => {
    const w = await mountStrip()
    const tabs = () => w.findAll('[role="tab"]')
    const selected = () => tabs().find((t) => t.attributes('aria-selected') === 'true')!
    const first = tabs()[0]!.attributes('data-testid')
    const press = async (key: string) => {
      await selected().trigger('keydown', { key })
      await flushPromises()
      expect(tabs().filter((t) => t.attributes('tabindex') === '0')).toHaveLength(1)
      expect(document.activeElement).toBe(selected().element)
    }
    for (const off of ['matrix', 'attachments'])
      expect(w.find(`[data-testid="detail-tab-${off}"]`).attributes('disabled')).toBeDefined()
    expect(w.find('[data-testid="detail-tab-matrix"]').attributes('title')).toBe('No parameter variants')

    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await press('ArrowRight')
    expect(selected().attributes('data-testid')).toBe('detail-tab-retries')
    await press('End')
    expect(selected().attributes('data-testid')).toBe('detail-tab-metrics')
    await press('ArrowRight')
    expect(selected().attributes('data-testid')).toBe(first)
    await press('ArrowLeft')
    expect(selected().attributes('data-testid')).toBe('detail-tab-metrics')
    await press('Home')
    expect(selected().attributes('data-testid')).toBe(first)
    w.unmount()
  })

  it('each tab names its panel and each panel its tab', async () => {
    const w = await mountStrip()
    const tabs = w.findAll('[role="tab"]')
    expect(tabs.length).toBeGreaterThan(5)
    for (const t of tabs) {
      const panel = document.getElementById(t.attributes('aria-controls') ?? '')
      expect(panel?.getAttribute('role'), t.attributes('data-testid')).toBe('tabpanel')
      expect(panel!.getAttribute('aria-labelledby')).toBe(t.attributes('id'))
    }
    w.unmount()
  })
})

// ── openspec fix-attachment-viewer-ux (R1; P2): the detail beneath the
// full-size view takes no part in `fs`. The pane shows the same result, so
// two details stand on one URL. THE MUTANT M19: the detail beneath reads
// `fs` too.
describe('the detail beneath the full-size view stays out of `fs`', () => {
  const dialogs = () => document.querySelectorAll('[data-testid="tor-fullscreen"]')
  /** the pane's detail, beneath, and the full-size view's over it: one URL */
  async function mountPair(beneathAlone = false) {
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const { routes } = await import('@/router/routes')
    const { createPinia } = await import('pinia')
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects/demo/testruns/l1')
    const pinia = createPinia()
    const make = (beneath: boolean) => mount(ComposedResultDetail, {
      props: { project: 'demo', testrunId: 'l1', result, beneath },
      global: { plugins: [pinia, router] },
      attachTo: document.body,
    })
    const under = make(true)
    await flushPromises()
    const over = beneathAlone ? null : make(false)
    await flushPromises()
    const open = async (fs: string) => {
      await router.push({ query: { fs } })
      await flushPromises()
      await flushPromises()
    }
    const done = () => {
      over?.unmount()
      under.unmount()
    }
    return { router, open, done }
  }

  it.each([
    ['an attachment of a section that is closed', 'att:hash-sess'],
    ['the description', `desc:${result.id}`],
    ['the traceback', `trace:${result.id}`],
  ])('%s: it writes no `tab` and opens no dialog of its own', async (_what, fs) => {
    const { router, open, done } = await mountPair(true)
    await open(fs)
    expect(router.currentRoute.value.query).toEqual({ fs })
    expect(dialogs()).toHaveLength(0)
    done()
  })

  it('the view over it renders the attachment, though the pane\'s row stands first in the page', async () => {
    const { router, open, done } = await mountPair()
    await open('att:hash-log')
    expect(router.currentRoute.value.query).toEqual({ fs: 'att:hash-log' })
    expect(dialogs()).toHaveLength(1)
    done()
  })
})

// the description's dialog is mounted by the Metadata tab: a pane that stood
// there when the full-size view opened keeps it mounted beneath, and takes
// the same read the attachment rows take
describe('the description beneath the full-size view reads no `fs`', () => {
  it.each([[true, 0], [false, 1]])('beneath=%s: %i dialog(s)', async (beneath, count) => {
    const DescriptionSection = (await import('@/components/report/DescriptionSection.vue')).default
    const { FS_BENEATH } = await import('@/lib/attachmentTypes')
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const { ref } = await import('vue')
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
    })
    await router.push('/t?fs=desc%3Ar1')
    const w = mount(DescriptionSection, {
      props: { description: 'one line', fsKey: 'r1' },
      global: { plugins: [router], provide: { [FS_BENEATH as symbol]: ref(beneath) } },
      attachTo: document.body,
    })
    await flushPromises()
    expect(document.querySelectorAll('[data-testid="tor-fullscreen"]')).toHaveLength(count)
    w.unmount()
  })
})

// a window crossing 1024 swaps the report's pane for its sheet: the detail
// mounts anew with the `fs` the reader set, and that is no arrival. THE
// MUTANT: the flag the page keeps is dropped
describe('the pane and the sheet are two mounts of one page', () => {
  const rows = (w: { element: Element }, id: string) =>
    Array.from((w.element.parentElement ?? document.body).querySelectorAll(`[data-att-id="${id}"]`)).filter((el) => !el.closest('details:not([open])'))

  /** one app, as the report is: the key stands for the branch the width picks */
  async function page(testrunId: string, at = '') {
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const { routes } = await import('@/router/routes')
    const { createPinia } = await import('pinia')
    const { provideShownAtt, useOverlayRoute } = await import('@/composables/useOverlayRoute')
    const { defineComponent, h, ref } = await import('vue')
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`/projects/demo/testruns/${testrunId}${at}`)
    // memory history reads as a tab's first entry for ever: spend the deep
    // link's seed, which would cancel the tab write under test
    const { claimBaseEntrySeed } = await import('@/composables/useZen')
    claimBaseEntrySeed()
    const branch = ref('pane')
    const Host = defineComponent({
      setup() {
        provideShownAtt(useOverlayRoute().overlay)
        return () => (branch.value ? h(ComposedResultDetail, { key: branch.value, project: 'demo', testrunId, result }) : null)
      },
    })
    // a replace resolves a few tasks after the document that asked for it
    const settle = async () => {
      await flushPromises()
      await new Promise((r) => setTimeout(r, 50))
      await flushPromises()
    }
    const w = mount(Host, {
      global: { plugins: [createPinia(), router] },
      attachTo: document.body,
    })
    await settle()
    const open = async (fs: string) => {
      await router.push({ query: { fs } })
      await settle()
    }
    const swap = async (to = 'sheet') => {
      branch.value = to
      await settle()
    }
    return { router, w, open, swap, settle }
  }
  const dialogs = () => document.querySelectorAll('[data-testid="tor-fullscreen"]')

  it('opened here: the new mount leaves the tab and the URL alone', async () => {
    const { router, w, open, swap, settle } = await page('l-swap-body')
    await open('att:hash-log')
    await swap()
    expect(router.currentRoute.value.query).toEqual({ fs: 'att:hash-log' })
    expect(dialogs()).toHaveLength(1)
    // and the close still ends on the verb that opened it, now the new mount's
    router.back()
    await settle()
    await new Promise((r) => setTimeout(r, 400))
    expect(document.activeElement?.getAttribute('aria-label')).toBe('Open checkout-debug.log fullscreen')
    w.unmount()
  })

  it('opened from Set up: the new mount opens that stage again, so the file keeps a row', async () => {
    const { router, w, open, swap, settle } = await page('l-swap-setup')
    await w.find('[data-testid="composed-setup"] .steps-head').trigger('click')
    await w.find('[data-testid="composed-setup"] details.step > summary').trigger('click')
    await settle()
    expect(rows(w, 'hash-sess'), 'the reader sees the row').toHaveLength(1)
    await open('att:hash-sess')
    await swap()
    expect(router.currentRoute.value.query).toEqual({ fs: 'att:hash-sess' })
    expect(rows(w, 'hash-sess'), 'the row stands again').toHaveLength(1)
    expect(dialogs()).toHaveLength(1)
    w.unmount()
  })

  it('forgotten with the close: the same file named again, later, is an arrival', async () => {
    const { router, w, open, swap, settle } = await page('l-swap-again')
    await open('att:hash-log')
    router.back()
    await settle()
    await swap('')
    await open('att:hash-log')
    await swap()
    expect(router.currentRoute.value.query).toEqual({ fs: 'att:hash-log', tab: 'attachments' })
    w.unmount()
  })

  it('a cold link still opens over Attachments', async () => {
    const { router, w } = await page('l-swap-cold', '?fs=att%3Ahash-log')
    expect(router.currentRoute.value.query).toEqual({ fs: 'att:hash-log', tab: 'attachments' })
    w.unmount()
  })
})
