/**
 * THE TEST VIEW LEADS WITH RESULTS (openspec
 * improve-test-view-results-first): the tab order, what Results holds,
 * what the Metadata tab holds and in which order, a result without
 * metadata, and where the description comes from. Pins P1 to P5; the
 * cells mount the detail, so a move that loses a block on the way reds.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'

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
  ApiError: class extends Error {
    constructor(readonly status: number, readonly code: string, message: string) {
      super(message)
    }
  },
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultDetail, ResultItem } from '@/api/types'

const client = await import('@/api/client')
const apiMock = vi.mocked(client.api)
const { createRouter, createMemoryHistory } = await import('vue-router')
const { createPinia } = await import('pinia')
const { routes } = await import('@/router/routes')
const ComposedResultDetail = (await import('@/components/report/ComposedResultDetail.vue')).default
const TorIcon = (await import('@/components/ui/TorIcon.vue')).default
const TorEntityId = (await import('@/components/ui/TorEntityId.vue')).default
await import('@/views/TestRunReportView.vue')

const FULL_NAME = 'com.shop.checkout.pricing.DiscountServiceTest.appliesThePercentageDiscountBeforeTaxes'
const LONG_TEXT = `${'A gold customer pays with a percentage discount. '.repeat(20)}Last line of the description.`

const result: ResultItem = {
  id: 'r-failed', caseId: 'case-9', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'applies the discount',
}

/** 14 visible label names (tag aside), one of them of a hidden kind */
const GROUPED: Record<string, string[]> = {
  testMethod: ['applies'], story: ['Percentage'], framework: ['junit'], subSuite: ['Discounts'],
  layer: ['e2e'], epic: ['Checkout'], seedsecret: ['never-shown'], package: ['com.shop'],
  severity: ['critical'], language: ['java'], feature: ['Pricing'], suite: ['Pricing'],
  testClass: ['DiscountServiceTest'], owner: ['ada'], parentSuite: ['Checkout'],
  tag: ['smoke', 'regression', 'nightly', 'pricing', 'gold'],
}
const LABEL_ORDER = [
  'severity', 'owner', 'layer', 'epic', 'feature', 'story', 'parentSuite', 'suite', 'subSuite',
  'framework', 'language', 'package', 'testClass', 'testMethod',
]

const full: ResultDetail = {
  id: result.id,
  name: 'applies the discount',
  fullName: FULL_NAME,
  status: 'failed',
  start: 100, stop: 105, duration: 5,
  labels: Object.entries(GROUPED).flatMap(([name, values]) => values.map((value) => ({ name, value }))),
  groupedLabels: GROUPED,
  parameters: [{ name: 'customer', value: 'gold' }],
  links: [
    { name: 'SHOP-142', url: 'https://issues.example.org/142', type: 'issue' },
    { name: 'TC-88', url: 'https://tms.example.org/88', type: 'tms' },
    { name: 'discount rules', url: 'https://wiki.example.org/discounts', type: 'link' },
  ],
  steps: [{ stepId: 's1', name: 'assert total', status: 'failed', type: 'step', parameters: [], steps: [] }],
  setup: [{ stepId: 'b1', name: 'browser session', status: 'passed', type: 'step', parameters: [], steps: [] }],
  teardown: [{ stepId: 'a1', name: 'release session', status: 'passed', type: 'step', parameters: [], steps: [] }],
  error: { message: 'AssertionError: expected 81.00', trace: 'AssertionError: expected 81.00\n\tat Discount' },
  environment: 'staging',
  testCase: { id: 'case-9', name: result.name },
  history: [], retries: [], attachments: [],
  breadcrumbs: [['Checkout', 'Pricing', 'Discounts']],
  testorama: { project: 'demo', caseId: 'case-9', metrics: [] },
}

/** a result with nothing to describe it */
const bare: ResultDetail = {
  ...full,
  labels: [], groupedLabels: {}, parameters: [], links: [], environment: undefined,
  breadcrumbs: [], error: {},
}

type CaseAnswer = () => unknown
const answers = (description: string): CaseAnswer => () => ({
  data: { caseId: 'case-9', description, pinned: false, revisionCount: 1 },
})
const refuses = (status: number): CaseAnswer => () => {
  throw new client.ApiError(status, 'x', `status ${status}`)
}

let caseAnswer: CaseAnswer = answers('')

function serve(doc: ResultDetail) {
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = String(url)
    if (u.includes('/document')) return doc
    if (u.includes('/testcases/case-9/description')) return caseAnswer()
    if (u.includes('/settings/label-kinds')) return { data: [{ kind: 'seedsecret', hidden: true }] }
    if (u.includes('/results')) return { data: [], page: { total: 0 } }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    return { data: {} }
  })
}

const descriptionReads = () =>
  apiMock.mock.calls.filter(([u]) => String(u).includes('/testcases/case-9/description')).length

const REPORT = '/spaces/general/projects/demo/testruns/run-1/report'

async function open(doc: ResultDetail = full, path = `${REPORT}#r-failed`) {
  serve(doc)
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(ComposedResultDetail, {
    props: { project: 'demo', testrunId: 'run-1', result },
    global: { plugins: [createPinia(), router] },
    attachTo: document.body,
  })
  await settle()
  return { w, router }
}

async function settle() {
  for (let i = 0; i < 3; i++) {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
  }
}

const byId = (w: VueWrapper, id: string) => w.find(`[data-testid="${id}"]`)
const click = async (w: VueWrapper, key: string) => {
  await byId(w, `detail-tab-${key}`).trigger('click')
  await settle()
}
const selected = (w: VueWrapper) =>
  w.find('[role="tab"][aria-selected="true"]').attributes('data-testid')

/** the description renders into the markdown island's frame: its text
 *  is in the markup, not in the text content */
const described = (w: VueWrapper) => byId(w, 'result-description').html()

/** the testids under `root`, in document order, of those asked for */
const inOrder = (root: Element, ids: string[]) =>
  [...root.querySelectorAll('[data-testid]')]
    .map((e) => e.getAttribute('data-testid')!)
    .filter((id) => ids.includes(id))

beforeEach(() => {
  apiMock.mockReset()
  localStorage.clear()
  caseAnswer = answers(LONG_TEXT)
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the tabs: results first, metadata second (P1)', () => {
  it('eight tabs in this order, Results open, no tab in the URL', async () => {
    const { w, router } = await open()
    expect(w.findAll('[role="tab"]').map((t) => t.find('.rp-pane-tab-label').text())).toEqual([
      'Results', 'Metadata', 'Defects', 'History', 'Matrix', 'Retries', 'Metrics', 'Attachments',
    ])
    expect(selected(w)).toBe('detail-tab-results')
    expect(router.currentRoute.value.query.tab).toBeUndefined()
    await click(w, 'metadata')
    expect(router.currentRoute.value.query.tab).toBe('metadata')
    await click(w, 'results')
    expect(router.currentRoute.value.query.tab).toBeUndefined()
    w.unmount()
  })

  it('Defects is enabled at zero and its link is held', async () => {
    const { w } = await open(full, `${REPORT}?tab=defects#r-failed`)
    expect(byId(w, 'detail-tab-defects').attributes('disabled')).toBeUndefined()
    expect(selected(w)).toBe('detail-tab-defects')
    w.unmount()
  })

  it.each(['summary', 'bogus'])('?tab=%s reads as Results', async (key) => {
    const { w } = await open(full, `${REPORT}?tab=${key}#r-failed`)
    expect(selected(w)).toBe('detail-tab-results')
    expect(byId(w, 'detail-panel-results').isVisible()).toBe(true)
    w.unmount()
  })
})

describe('Results holds the outcome and nothing else (P2)', () => {
  it('the error, then Set up, Test body, Tear down, then Parameters', async () => {
    const { w } = await open()
    const panel = byId(w, 'detail-panel-results').element
    const parts = ['composed-error-block', 'composed-setup', 'composed-steps', 'composed-teardown', 'composed-parameters']
    expect(inOrder(panel, parts)).toEqual(parts)
    for (const id of ['result-tags', 'result-description', 'composed-properties', 'composed-links', 'composed-identity', 'composed-environment'])
      expect(byId(w, id).exists(), id).toBe(false)
    w.unmount()
  })
})

describe('the Metadata tab holds what describes the test, whole (P3)', () => {
  const PARTS = ['result-tags', 'result-description', 'composed-properties', 'composed-links', 'composed-identity', 'composed-environment']

  it('six parts in order; every tag, label and link with no further activation', async () => {
    const { w } = await open()
    await click(w, 'metadata')
    const panel = byId(w, 'detail-panel-metadata')
    expect(inOrder(panel.element, PARTS)).toEqual(PARTS)
    expect(panel.findAll('button.tag-chip')).toHaveLength(5)
    const names = byId(w, 'composed-properties').findAll('.meta-kv-name').map((n) => n.text())
    expect(names).toEqual(LABEL_ORDER)
    expect(panel.text()).not.toContain('never-shown')
    expect(panel.findAll('a.link-chip')).toHaveLength(3)
    for (const cap of ['metadata-show-more', 'links-show-more', 'tags-more', 'description-show-more'])
      expect(byId(w, cap).exists(), cap).toBe(false)
    expect(described(w)).toContain('Last line of the description.')
    // the severity stays in the header too
    expect(w.find('header .severity').text()).toContain('Critical')
    w.unmount()
  })

  it('nine links all stand: no cap', async () => {
    const links = Array.from({ length: 9 }, (_, i) => ({ name: `L-${i}`, url: `https://example.org/${i}`, type: 'link' }))
    const { w } = await open({ ...full, links })
    await click(w, 'metadata')
    expect(byId(w, 'composed-links').findAll('a.link-chip')).toHaveLength(9)
    w.unmount()
  })

  it('each link carries the glyph of its type: issue, test case, other', async () => {
    const { w } = await open()
    await click(w, 'metadata')
    const glyphs = byId(w, 'composed-links')
      .findAll('a.link-chip')
      .map((a) => w.findAllComponents(TorIcon).find((i) => a.element.contains(i.element as Node))?.props('name'))
    expect(glyphs).toEqual(['bug', 'list', 'link'])
    w.unmount()
  })

  it('Identity: the full name with its copy control, the suite path, the three ids', async () => {
    const { w } = await open()
    await click(w, 'metadata')
    expect(byId(w, 'identity-fullname').text()).toBe(FULL_NAME)
    expect(byId(w, 'identity-fullname-copy').attributes('aria-label')).toBeTruthy()
    expect(byId(w, 'composed-identity').text()).toContain('Checkout / Pricing / Discounts')
    const ids = w
      .findAllComponents(TorEntityId)
      .filter((c) => byId(w, 'composed-identity').element.contains(c.element as Node))
      .map((c) => [c.props('kind'), c.props('id')])
    expect(ids).toEqual([['result', 'r-failed'], ['case', 'case-9'], ['run', 'run-1']])
    w.unmount()
  })
})

describe('a result without metadata (P4)', () => {
  it('the Metadata tab is enabled and shows the IDs', async () => {
    caseAnswer = refuses(404)
    const { w } = await open(bare)
    expect(byId(w, 'detail-tab-metadata').attributes('disabled')).toBeUndefined()
    await click(w, 'metadata')
    expect(byId(w, 'composed-identity').text()).toContain('r-failed')
    for (const id of ['result-tags', 'result-description', 'composed-properties', 'composed-links', 'composed-environment'])
      expect(byId(w, id).exists(), id).toBe(false)
    w.unmount()
  })
})

describe('where the description comes from (P5)', () => {
  it('the result\'s own wins: the test case is never asked, no mark', async () => {
    const { w } = await open({ ...full, description: 'The result\'s own words.' })
    await click(w, 'metadata')
    expect(described(w)).toContain('The result\'s own words.')
    expect(byId(w, 'result-description').text()).not.toContain('From the test case')
    expect(descriptionReads()).toBe(0)
    w.unmount()
  })

  it('the test case\'s is read on the first visit only, and marked', async () => {
    const { w } = await open()
    expect(descriptionReads()).toBe(0)
    await click(w, 'metadata')
    expect(descriptionReads()).toBe(1)
    expect(byId(w, 'result-description').text()).toContain('From the test case')
    await click(w, 'results')
    await click(w, 'metadata')
    expect(descriptionReads()).toBe(1)
    w.unmount()
  })

  it('the next result on the same instance leaves Metadata unvisited', async () => {
    const { w } = await open()
    await click(w, 'metadata')
    expect(descriptionReads()).toBe(1)
    // a host that does not key the detail hands it the next result
    await w.setProps({ result: { ...result, id: 'r-next' } })
    await settle()
    expect(selected(w)).toBe('detail-tab-results')
    expect(byId(w, 'composed-identity').exists(), 'Metadata is not mounted').toBe(false)
    expect(descriptionReads(), 'its test case is not asked').toBe(1)
    await click(w, 'metadata')
    expect(descriptionReads()).toBe(2)
    w.unmount()
  })

  it('a 404 renders no part and no error', async () => {
    caseAnswer = refuses(404)
    const { w } = await open()
    await click(w, 'metadata')
    expect(descriptionReads()).toBe(1)
    expect(byId(w, 'result-description').exists()).toBe(false)
    expect(byId(w, 'detail-panel-metadata').text()).not.toContain('did not load')
    w.unmount()
  })

  it('a 503 names the failure with Retry; the rest of the tab stands', async () => {
    caseAnswer = refuses(503)
    const { w } = await open()
    await click(w, 'metadata')
    const part = byId(w, 'result-description')
    expect(part.text()).toContain('The description did not load')
    expect(byId(w, 'composed-properties').exists()).toBe(true)
    caseAnswer = answers('Here after all.')
    await byId(w, 'result-description-retry').trigger('click')
    await settle()
    expect(described(w)).toContain('Here after all.')
    w.unmount()
  })

  it('a long text keeps Fullscreen, measured when it arrives late', async () => {
    const { w } = await open()
    await click(w, 'metadata')
    expect(byId(w, 'description-fullscreen').exists()).toBe(true)
    w.unmount()
  })

  it('a cold fullscreen link opens over Metadata', async () => {
    const { w } = await open(full, `${REPORT}?fs=desc:r-failed#r-failed`)
    expect(selected(w)).toBe('detail-tab-metadata')
    expect(document.querySelector('[data-testid="tor-fullscreen"]')?.innerHTML).toContain('Last line')
    w.unmount()
  })
})
