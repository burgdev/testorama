/**
 * ComposedResultDetail spec (openspec add-ui-refactor, web slice 2):
 * the composed single-test view — fixture render of every section from
 * the design system (verdict pill, property chips, CodeViewer error
 * blocks, recursive steps with per-step islands, inline attachment
 * open), the ONE-fetch-per-selection contract, and the metric sparkline
 * slot reading the doc's testorama block.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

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
const ComposedResultDetail = (await import('@/components/report/ComposedResultDetail.vue')).default
// PRE-LOAD the lazy report route target (the dot pushes onto it)
await import('@/views/TestRunReportView.vue')
import MetricPlot from '@/components/MetricPlot.vue'
void MetricPlot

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

/** case history answer (the History tab's server-side rows) */
const historyEnv = {
  data: [
    { ...result, id: 'r2a1072eb744ab', createdAt: 1793600000000, testrun: { id: 'l1', title: 'current run', lifecycle: 'finished', createdAt: 1793600000000 } },
    { ...result, id: 'rprior', createdAt: 1793590000000, status: 'passed', testrun: { id: 'lprior', title: 'nightly #41', lifecycle: 'finished', createdAt: 1793590000000 } },
  ],
}

async function mountDetail(
  props: Record<string, unknown> = {},
  stubs: Record<string, boolean | { template: string }> = {},
) {
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const { routes } = await import('@/router/routes')
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/projects/demo/testruns/l1')
  const w = mount(ComposedResultDetail, {
    props: { project: 'demo', testrunId: 'l1', result, ...props },
    global: { plugins: [router], stubs },
  })
  await flushPromises()
  return w
}

beforeEach(() => {
  apiMock.mockReset()
  apiBlobMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/data/test-results/')) return doc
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
})

describe('ComposedResultDetail — the one-fetch contract', () => {
  it('fetches the synthesized per-result doc exactly once per selection', async () => {
    const w = await mountDetail()
    const docCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/data/test-results/'))
    expect(docCalls).toHaveLength(1)
    expect(String(docCalls[0][0])).toBe(resultDocUrl('l1', result.id))
    w.unmount()
  })

  it('a new selection refetches (seq-guarded, exactly once again)', async () => {
    const w = await mountDetail()
    await w.setProps({ result: { ...result, id: 'rNEXT' } } as never)
    await flushPromises()
    const calls = apiMock.mock.calls.filter(([u]) => String(u).includes('/data/test-results/'))
    expect(calls).toHaveLength(2)
    expect(String(calls[1][0])).toBe(resultDocUrl('l1', 'rNEXT'))
    w.unmount()
  })
})

describe('ComposedResultDetail — composed sections', () => {
  it('info header: TrStatus parity — TreeItemIcon + capitalized status, severity/flaky tags, h1 name', async () => {
    const w = await mountDetail()
    const verdict = w.find('[data-testid="composed-verdict"]')
    expect(verdict.exists()).toBe(true)
    // the design system's own status icon renders (Awesome's TrStatus atom)
    expect(verdict.find('[data-testid="info-status-failed"]').exists()).toBe(true)
    expect(verdict.text()).toContain('Failed') // capitalized, icon + text
    // flaky rides as a Tag island in the meta row
    expect(verdict.text()).toContain('flaky')
    // the name is its own h1 heading island
    expect(verdict.find('h1').exists()).toBe(true)
    w.unmount()
  })

  it('labels + parameters: collapsible key-value sections (TrMetadata parity), not chips', async () => {
    const w = await mountDetail()
    const props = w.find('[data-testid="composed-properties"]')
    expect(props.exists()).toBe(true)
    const text = props.text()
    expect(text).toContain('epic')
    expect(text).toContain('Demo')
    // severity + tag are PROMOTED out of the metadata list (slice 4 /
    // awesome parity): severity renders in the header, tags as chips
    expect(text).not.toContain('severity')
    expect(text).not.toContain('critical')
    expect(text).toContain('suite')
    expect(text).toContain('test_demo')
    // parameters render as their own key-value section
    const params = w.find('[data-testid="composed-parameters"]')
    expect(params.exists()).toBe(true)
    expect(params.text()).toContain('browser')
    expect(params.text()).toContain('chromium')
    w.unmount()
  })

  it('links: http(s) become anchors, javascript: stays inert text', async () => {
    const w = await mountDetail()
    const anchors = w.findAll('a').filter((a) => a.attributes('href')?.startsWith('https://'))
    expect(anchors.map((a) => a.attributes('href'))).toContain('https://issues.example.org/1')
    expect(w.html()).not.toContain('href="javascript:')
    // the non-http link stays readable as INERT text (its name), never an anchor
    expect(w.text()).toContain('sneaky')
    expect(w.findAll('a').some((a) => (a.attributes('href') ?? '').startsWith('javascript'))).toBe(false)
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

  it('steps: the awesome expand_failed_only policy — the failed path starts OPEN, passed branches closed (user order: steps open exactly as in allure awesome)', async () => {
    const w = await mountDetail()
    const steps = w.find('[data-testid="composed-steps"]')
    expect(steps.exists()).toBe(true)
    // open the stage section (tri-state: collapsed → first-level)
    await steps.find('.steps-head').trigger('click')
    await flushPromises()
    // THE POLICY: the failed branch (assert total → read summary, failed)
    // is already expanded — no click needed; its nested rows + params +
    // the attachment chip render immediately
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

  it('tags: the tag-kind labels render as chips near the title, NOT under Labels (slice 4)', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/data/test-results/'))
        return { ...doc, groupedLabels: { ...(doc.groupedLabels ?? {}), tag: ['smoke', 'regression'], suite: ['checkout'] } }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountDetail()
    // the chips exist near the title
    const row = w.find('[data-testid="result-tags"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('smoke')
    expect(row.text()).toContain('regression')
    // the Labels metadata section keeps the OTHER kinds, drops tag + severity
    const labelsSection = w.find('[data-testid="composed-properties"]')
    const labelsText = labelsSection.text()
    expect(labelsText).toContain('suite')
    expect(labelsText).not.toContain('smoke')
    w.unmount()
  })

  it('description: renders markdown; long docs clamp with Show more + open the fullscreen dialog', async () => {
    // SHORT: renders inline, no clamp affordances
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/data/test-results/')) return { ...doc, description: 'Verifies the **cart total** math.' }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    let w = await mountDetail()
    const short = w.find('[data-testid="result-description"]')
    expect(short.exists()).toBe(true)
    expect(short.html()).toContain('cart total')
    expect(w.find('[data-testid="description-show-more"]').exists()).toBe(false)
    w.unmount()

    // LONG: clamp + Show more + Fullscreen dialog
    const longDesc = ('A long description.\n\nIt has many paragraphs about the scenario.\n\n' + 'Details accumulate here. '.repeat(60))
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/data/test-results/')) return { ...doc, description: longDesc }
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    w = await mountDetail()
    const long = w.find('[data-testid="result-description"]')
    expect(long.find('.desc-body.clamped').exists()).toBe(true)
    expect(long.find('[data-testid="description-show-more"]').exists()).toBe(true)
    // show more unclamps
    await long.find('[data-testid="description-show-more"]').trigger('click')
    await flushPromises()
    expect(w.find('.desc-body.clamped').exists()).toBe(false)
    // fullscreen opens the dialog (teleported to body)
    await w.find('[data-testid="description-fullscreen"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="description-dialog"]')).toBeTruthy()
    w.unmount()
  })

  it('stage durations render compactly next to the total when the doc carries step timings (only non-zero stages)', async () => {
    // the synthesized doc drops step timings today (server pickup in
    // flight); when convStepList carries start/stop, the header lights up —
    // pin the render path with a timed doc
    const timedDoc: ResultDetail = JSON.parse(JSON.stringify(doc))
    const sb0 = (timedDoc.setup ?? [])[0] as ViewerStep & { start?: number; stop?: number }
    sb0.start = 1000; sb0.stop = 1800 // setup 0.8s
    const sa0 = (timedDoc.teardown ?? [])[0] as ViewerStep & { start?: number; stop?: number }
    sa0.start = 2000; sa0.stop = 2200 // teardown 0.2s
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/data/test-results/')) return timedDoc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountDetail()
    const header = w.find('.info')
    expect(header.text()).toContain('800ms') // humanDuration(0.8s) sub-second form
    expect(header.text()).toContain('200ms')
    const stages = w.findAll('.info-stage')
    expect(stages).toHaveLength(2)
    w.unmount()
  })

  it('steps: the stage header cycles the awesome tri-state (collapsed → first → all → first → …)', async () => {
    // a NESTED expandable subtree (the shared fixture's branches are all
    // single-node — onlyLeaves subtrees just toggle all↔none)
    const deepDoc: ResultDetail = JSON.parse(JSON.stringify(doc))
    const s1 = (deepDoc.steps ?? []).find((s) => s.stepId === 's1')!
    const s11 = (s1.steps ?? []).find((s) => s.stepId === 's1-1')!
    s11.steps = [{ stepId: 's1-1-1', name: 'inner leaf', status: 'passed', type: 'step', parameters: [], steps: [] }]
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/data/test-results/')) return deepDoc
      if (u.includes('/metrics/series')) return seriesEnv
      if (u.includes('/testcases/') && u.includes('/results')) return historyEnv
      return { data: {} }
    })
    const w = await mountDetail()
    const sec = w.find('[data-testid="composed-steps"]')
    expect(sec.exists()).toBe(true)
    const openCount = () => sec.findAll('details.step').filter((d) => (d.element as HTMLDetailsElement).open).length
    await sec.find('.steps-head').trigger('click') // collapsed → first
    await flushPromises()
    const afterFirst = openCount()
    expect(afterFirst).toBeGreaterThanOrEqual(1) // roots open (s1's failed default), nested closed
    await sec.find('.steps-head').trigger('click') // first → all (lastToggle memory: null → 'all')
    await flushPromises()
    expect(openCount()).toBeGreaterThan(afterFirst)
    await sec.find('.steps-head').trigger('click') // all → first
    await flushPromises()
    expect(openCount()).toBe(afterFirst)
    w.unmount()
  })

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

  it('D0.4 stage groups: collapsed by default, expandable sections', async () => {
    const w = await mountDetail()
    const setup = w.find('[data-testid="composed-setup"]')
    expect(setup.exists()).toBe(true)
    expect(setup.text()).toContain('Set up')
    // collapsed by default — expand to see steps
    await setup.find('.steps-head').trigger('click')
    await flushPromises()
    expect(setup.text()).toContain('Set up')
    expect(setup.findAll('[data-testid="step-leaf"]').length).toBeGreaterThan(0)

    const teardown = w.find('[data-testid="composed-teardown"]')
    expect(teardown.exists()).toBe(true)
    expect(teardown.text()).toContain('Tear down')
    // collapsed by default — expand to see teardown steps
    await teardown.find('.steps-head').trigger('click')
    await flushPromises()
    expect(teardown.text()).toContain('release session')

    // the test body section carries its own (distinct) recursion — all
    // three groups coexist on Overview
    const body = w.find('[data-testid="composed-steps"]')
    expect(body.text()).toContain('Test body')
    // expand test body too
    await body.find('.steps-head').trigger('click')
    await flushPromises()
    const branch = body.find('details.step summary')
    if (branch.exists()) await branch.trigger('click')
    await flushPromises()
    expect(body.text()).toContain('assert total')
    w.unmount()
  })

  it('a doc without stages renders no setup/teardown sections', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/data/test-results/')) return { ...doc, setup: undefined, teardown: undefined }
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
    // open the section, then expand steps to reveal the attachment chip
    await steps.find('.steps-head').trigger('click')
    await flushPromises()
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
    // the history rows came from the case history API, server-side
    const histCalls = apiMock.mock.calls.filter(([u]) => String(u).includes('/testcases/') && String(u).includes('/results'))
    expect(histCalls).toHaveLength(1)
    // prior runs deep-link THE REPORT with the SAME test selected (the
    // add-report-redesign history law: #<hash> IS the selection); the
    // current run renders inert
    const link = history.find('a')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toBe('/projects/demo/testruns/lprior/report#rprior')
    expect(link.attributes('title')).toContain('this exact test')
    expect(history.text()).toContain('this testrun')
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
      expect(href).toMatch(/^\/projects\/demo\/testruns\/[^/]+\/report#.+$/)
      // NEVER the bare run overview: the exact test rides the hash
      expect(href.endsWith('/report#rprior')).toBe(true)
    }
    w.unmount()
  })

  it('a history DOT deep-links the exact attempt in the prior run (the doc history carries RUN ids — one bounded fetch resolves the result)', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/data/test-results/')) {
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
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects/demo/testruns/l1')
    const w = mount(ComposedResultDetail, {
      props: { project: 'demo', testrunId: 'l1', result },
      global: { plugins: [router] },
    })
    await flushPromises()
    const dots = w.findAll('.info-history-item')
    expect(dots.length).toBe(2)
    await dots[0]!.trigger('click') // the PRIOR run's dot
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/projects/demo/testruns/lprior/report')
    expect(router.currentRoute.value.hash).toBe('#rprior')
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

  it('a passed doc renders no error block', async () => {
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/data/test-results/')) {
        return { ...doc, status: 'passed', error: {} }
      }
      return { data: { series: [] } }
    })
    const w = await mountDetail()
    expect(w.find('[data-testid="composed-error-block"]').exists()).toBe(false)
    w.unmount()
  })
})
