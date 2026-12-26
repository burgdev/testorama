/**
 * The result view's names and roles (openspec fix-result-a11y): the last-runs
 * cells, a History row's count toggle, the status marks, a suggestion row's
 * Confirm and the error item's head. The report's back verb is pinned with the
 * picked defect it needs, in reportDefectsSheet.spec.
 *
 * THE RULE ENGINE is axe's own (the copy @axe-core/playwright drives in the
 * journeys), run over the mounted nodes for the three rules jsdom can answer:
 * they read roles and the DOM, never layout. Label in Name needs a layout
 * engine, so its cells assert the name itself and the journey asks axe.
 */
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})
vi.mock('@/api/client', () => ({
  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))

import type { HistoryItem, ResultDetail, ResultItem } from '@/api/types'

const apiMock = vi.mocked((await import('@/api/client')).api)
const ComposedResultDetail = (await import('@/components/report/ComposedResultDetail.vue')).default
const ResultDefectsTab = (await import('@/components/report/ResultDefectsTab.vue')).default
const LastRunsStrip = (await import('@/components/analytics/LastRunsStrip.vue')).default

interface Axe {
  run: (node: Element, opts: unknown) => Promise<{ violations: { id: string; nodes: { html: string }[] }[] }>
}
const fromHere = createRequire(import.meta.url)
const axe = createRequire(fromHere.resolve('@axe-core/playwright'))('axe-core') as Axe

/** the findings of the named rules over a mounted node, one line a node */
async function findings(node: Element, ...rules: string[]): Promise<string[]> {
  const res = await axe.run(node, { runOnly: { type: 'rule', values: rules } })
  return res.violations.flatMap((v) => v.nodes.map((n) => `${v.id}: ${n.html.slice(0, 120)}`))
}

const mounted: VueWrapper[] = []
afterEach(() => {
  for (const w of mounted.splice(0)) w.unmount()
  document.body.innerHTML = ''
})

const result: ResultItem = {
  id: 'r-now', caseId: 'case-9', stableKey: 'sk', name: 'test_login', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 2, createdAt: 2000,
}

/** two runs: the viewed one with two attempts, an earlier one with one */
const attempt = (id: string, run: string, title: string, createdAt: number, status: string): HistoryItem =>
  ({ ...result, id, status, createdAt, startMs: createdAt, testrun: { id: run, title, lifecycle: 'finished', createdAt } }) as HistoryItem
const history: HistoryItem[] = [
  attempt('r-now', 'l1', 'nightly #2', 2000, 'failed'),
  attempt('r-first', 'l1', 'nightly #2', 1900, 'broken'),
  attempt('r-prior', 'l0', 'nightly #1', 1000, 'passed'),
]

const doc = {
  id: result.id, name: 'test_login', fullName: 'demo#test_login', status: 'failed',
  start: 100, stop: 105, duration: 5, historyId: 'h1',
  flaky: false, muted: false, known: false, isRetry: false, retry: false, retriesCount: 1,
  labels: [], groupedLabels: {}, parameters: [], links: [], setup: [], teardown: [],
  steps: [{ stepId: 's0', name: 'log in', status: 'failed', type: 'step', parameters: [], steps: [] }],
  error: { message: 'AssertionError: 500 != 200', trace: 'E   assert 500 == 200' },
  testCase: { id: 'case-9', name: 'test_login' },
  history: [],
  retries: [{ id: 'r-first', name: 'test_login', status: 'broken', start: 90, duration: 4 }],
  breadcrumbs: [], attachments: [],
  testorama: { project: 'demo', caseId: 'case-9', metrics: [] },
} as unknown as ResultDetail

const suggestion = {
  id: 'sug-t0', projectId: 'demo', kind: 'fingerprint', caseId: 'case-9', resultId: 'r-now',
  category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'AssertionError: 500 != 200',
  sampleTrace: '', occurrences: 1, firstSeenAt: 1, lastSeenAt: 2,
}

beforeEach(() => {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { method?: string }) => {
    const u = String(url)
    if (opts?.method === 'POST') return { data: { suggestionId: 'sug-t0', defectId: 'dfc_new', attached: false, defect: { id: 'dfc_new' } } }
    if (u.includes('/document')) return doc
    if (u.includes('/metrics/series')) return { data: { series: [] } }
    if (u.includes('/testcases/') && u.includes('/results')) return { data: history }
    if (u.endsWith('/triage/queue')) return { data: [suggestion] }
    if (u.includes('/defects')) return { data: [], page: { limit: 10, offset: 0, total: 0 } }
    return { data: [] }
  })
})

async function mountAt<T>(component: T, props: Record<string, unknown>): Promise<VueWrapper> {
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const { createPinia, setActivePinia } = await import('pinia')
  const { routes } = await import('@/router/routes')
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/spaces/general/projects/demo/testruns/l1/report')
  const pinia = createPinia()
  setActivePinia(pinia)
  const host = document.body.appendChild(document.createElement('div'))
  const w = mount(component as never, { props: props as never, global: { plugins: [pinia, router] }, attachTo: host }) as VueWrapper
  mounted.push(w)
  await flushPromises()
  return w
}

async function openTab(w: VueWrapper, key: string) {
  await w.find(`[data-testid="detail-tab-${key}"]`).trigger('click')
  await flushPromises()
}

const mountDetail = () => mountAt(ComposedResultDetail, { project: 'demo', testrunId: 'l1', result })

describe('a last-runs cell is named from what it shows (C1)', () => {
  it('the name starts with the label, the viewed run adds "this run"; the title stays', async () => {
    const w = await mountAt(LastRunsStrip, { project: 'demo', history, currentRunId: 'l1' })
    const cells = w.findAll('[data-testid^="lrs-cell-"]')
    expect(cells).toHaveLength(2)
    for (const cell of cells) {
      const label = cell.find('.label').text()
      const shown = cell.find('.now').exists() ? `${label} this run` : label
      const name = cell.attributes('aria-label') ?? ''
      expect(name.startsWith(`${shown} · `), `"${name}" starts with "${shown}"`).toBe(true)
      expect(name).toContain(cell.attributes('data-status'))
      // the shown words read as the name has them: parted, not run together
      const painted = cell.element.cloneNode(true) as HTMLElement
      painted.querySelector('.tor-sr')!.remove()
      expect(painted.textContent!.trim().replace(/\s+/g, ' ')).toBe(shown)
    }
    const viewed = cells[1]!
    expect(viewed.attributes('aria-label')!.match(/this run/g), 'said once').toHaveLength(1)
    expect(viewed.attributes('aria-label')).toContain('1 retry before')
    expect(viewed.attributes('title')!.startsWith('nightly #2 · failed')).toBe(true)
    expect(viewed.attributes('title')!.endsWith('this run')).toBe(true)
  })
})

describe('the History and Retries rows (C2, C3)', () => {
  it('the count toggle is named from its shown count, closed and open (C2)', async () => {
    const w = await mountDetail()
    await openTab(w, 'history')
    const toggle = w.find('[data-testid="history-run-toggle-l1"]')
    expect(toggle.text()).toBe('×2')
    expect(toggle.attributes('aria-label')).toBe('×2: Show this testrun\'s 1 earlier attempts (the latest is shown)')
    expect(toggle.attributes('title')).toBe('Show this testrun\'s 1 earlier attempts (the latest is shown)')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-label')).toBe('×2: Hide this testrun\'s 1 earlier attempts')
  })

  it('every status mark is an image named by its status (C3)', async () => {
    const w = await mountDetail()
    await openTab(w, 'history')
    await w.find('[data-testid="history-run-toggle-l1"]').trigger('click')
    await openTab(w, 'retries')
    const marks = w.findAll('.row-icon')
    // two run rows, one earlier attempt, one retry
    expect(marks).toHaveLength(4)
    for (const mark of marks) {
      expect(mark.attributes('role')).toBe('img')
      expect(mark.attributes('aria-label')).toBe(mark.attributes('title'))
    }
    expect(await findings(w.element, 'aria-prohibited-attr')).toEqual([])
  })
})

describe('a suggestion row and its Confirm (C4)', () => {
  it('Confirm stands beside the row\'s button, after it and before the detail, and does not toggle it', async () => {
    const w = await mountAt(ResultDefectsTab, { project: 'demo', testrunId: 'l1', result })
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const row = w.find('[data-testid="result-defects-row-sug-t0"]')
    const confirm = w.find('[data-testid="result-defects-confirm"]')
    expect(row.element.contains(confirm.element), 'Confirm is not inside the row').toBe(false)
    expect(row.element.querySelectorAll('button, a[href], input, [tabindex]')).toHaveLength(0)
    const stops = [...w.element.querySelectorAll('button, a[href]')]
    expect(stops.indexOf(confirm.element)).toBe(stops.indexOf(row.element) + 1)
    expect(await findings(w.element, 'nested-interactive')).toEqual([])

    await confirm.trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.some(([u, o]) => String(u).endsWith('/triage/queue/sug-t0/confirm') && (o as { method?: string })?.method === 'POST')).toBe(true)
    expect(w.find('[data-testid="result-defects-suggestion-detail"]').exists()).toBe(false)
  })
})

describe('the error item\'s head stays one control (C6, a guard)', () => {
  it('no focusable element inside the head, and axe reads the detail clean', async () => {
    const w = await mountDetail()
    const head = w.find('[data-testid="body-error-head"]')
    expect(head.element.tagName).toBe('BUTTON')
    expect(head.element.querySelectorAll('button, a[href], input, [tabindex]')).toHaveLength(0)
    expect(await findings(w.element, 'nested-interactive', 'aria-hidden-focus')).toEqual([])
  })
})

describe('pointing at Confirm is pointing at its row (C4, the hover)', () => {
  it('the row keeps its hover fill and its words their step while the pointer is on the verb', () => {
    const css = readFileSync(join(import.meta.dirname, '../src/components/report/ResultDefectsTab.vue'), 'utf8')
      .replace(/\/\*[\s\S]*?\*\//g, '')
    const hover = '\\.rdt-sug:has\\(> \\.rdt-confirm:hover\\) > \\.rdt-row'
    expect(css).toMatch(new RegExp(`^${hover}:not\\(\\.sel\\) \\{\\s*border-color: var\\(--color-border-subtle\\);\\s*background: var\\(--color-control-bg-hover\\);`, 'm'))
    expect(css).toMatch(new RegExp(`^${hover} \\.rdt-line2,\\n${hover} \\.rdt-fact,\\n${hover} \\.tor-eid \\{\\s*color: var\\(--color-text-secondary\\);`, 'm'))
  })
})
