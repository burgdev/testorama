/**
 * fix-compare-unified spec (items 1-3, the immediate owner asks):
 *
 *   M5  the Matrix tab carries its variant count BEFORE it is ever
 *       opened (the fetch rides the doc load, one per selection) and a
 *       zero-variant test renders the tab disabled with the 'No
 *       parameter variants' tooltip
 *   M6  ONE CompareButton everywhere: a real router-link carrying the
 *       compare icon as the FIRST cell of the row (24px), the fixed
 *       per-surface labels, the Base glyph on the current/base row,
 *       the honest muted glyph when no pair can be built — the 'vs'
 *       text is gone from every surface
 *   M7  the active tab rides ?tab= in the URL: router.REPLACE on
 *       switches (a tab switch is not a history entry), Results = the
 *       absent param, a newly selected test starts on Results, and the
 *       compare round trip
 *       (entry link + the compare view's deterministic Back) returns
 *       to the SAME tab on the SAME test
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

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
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultDetail, ResultItem } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')

const CompareButton = (await import('@/components/report/compare/CompareButton.vue')).default
const ComposedResultDetail = (await import('@/components/report/ComposedResultDetail.vue')).default
// PRE-LOAD the lazy report route target (the detail pushes onto it)
await import('@/views/TestRunReportView.vue')

const result: ResultItem = {
  id: 'rA', caseId: 'case-9', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100,
  name: 'test_login_matrix[chromium-alice]', fullName: 'test_demo#test_login_matrix',
}

const baseDoc: ResultDetail = {
  id: 'rA',
  name: 'test_login_matrix[chromium-alice]',
  fullName: 'test_demo#test_login_matrix',
  status: 'failed',
  start: 100, stop: 105, duration: 5,
  labels: [{ name: 'platform', value: 'linux' }],
  groupedLabels: { platform: ['linux'] },
  parameters: [{ name: 'browser', value: 'chromium' }, { name: 'user', value: 'alice' }],
  links: [], steps: [], setup: [], teardown: [],
  error: {},
  history: [{ id: 'l1', status: 'failed', timestamp: 100, duration: 5 }],
  retries: [{ id: 'rA-1', name: 'attempt', status: 'failed', start: 90, duration: 4 }], breadcrumbs: [],
  attachments: [],
  testCase: { id: 'case-9' },
  testorama: { project: 'demo', caseId: 'case-9', metrics: [] },
}

/** the sibling envelope: 2 siblings (self + one retry excluded by the
 *  client-side filter) */
const siblingEnv = (rows: ResultItem[]) => ({ data: rows, page: { limit: 100, total: rows.length } })

const sibling = (id: string, over: Partial<ResultItem> = {}): ResultItem => ({
  ...result, id, status: 'passed', ...over,
})

/** per-url mock: the doc, the sibling list, the case history, series */
function mockApi(over: {
  doc?: ResultDetail
  siblings?: ResultItem[]
  history?: unknown[]
} = {}) {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/document')) {
      const rid = (u.match(/\/results\/([^/]+)\/document/) ?? [])[1]
      if (rid && rid !== 'rA')
        return { ...baseDoc, id: rid, parameters: [{ name: 'browser', value: rid }] }
      return over.doc ?? baseDoc
    }
    if (u.includes('/testruns/l1/results')) return siblingEnv(over.siblings ?? [])
    if (u.includes('/testcases/case-9/results'))
      return { data: over.history ?? [{ ...result, id: 'rA', testrun: { id: 'l1', lifecycle: 'finished', createdAt: 100 } }] }
    if (u.includes('/metrics/series')) return { data: { series: [] } }
    return { data: {} }
  })
}

async function mountDetail(path = '/spaces/general/projects/demo/testruns/l1', props: Record<string, unknown> = {}) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(ComposedResultDetail, {
    props: { project: 'demo', testrunId: 'l1', result, ...props },
    global: { plugins: [createPinia(), router] },
  })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
})

// ── M6: the ONE CompareButton ───────────────────────────────────────────────

describe('CompareButton — one affordance, the whole grammar', () => {
  it('the link variant: a real router-link whose whole surface is the label', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/spaces/general/projects/demo/testruns/l1')
    const w = mount(CompareButton, {
      props: {
        to: { name: 'compare-results', params: { spaceId: 'general', project: 'demo' }, query: { left: 'rA', right: 'rB', run: 'l1' } },
        label: 'Compare with this variant',
      },
      attrs: { 'data-testid': 'matrix-compare-rB' },
      global: { plugins: [router] },
    })
    const a = w.find('a[data-testid="matrix-compare-rB"]')
    expect(a.exists()).toBe(true)
    expect(a.attributes('aria-label')).toBe('Compare with this variant')
    expect(a.attributes('title')).toBe('Compare with this variant')
    expect(a.classes()).toContain('cmp-btn')
    expect(a.attributes('href')).toContain('/spaces/general/projects/demo/compare')
    // middle-click = new tab: a real anchor, no click handler required
    expect(a.attributes('href')).toContain('left=rA')
    w.unmount()
  })

  it('the base variant: the muted anchor glyph, never a link', () => {
    const w = mount(CompareButton, { props: { base: true } })
    const span = w.find('span.cmp-base')
    expect(span.exists()).toBe(true)
    expect(span.find('a').exists()).toBe(false)
    expect(span.attributes('title')).toContain('Comparison base')
    w.unmount()
  })

  it('the unavailable variant: the muted glyph carries the honest reason', () => {
    const w = mount(CompareButton, { props: { unavailable: 'No older run is loaded.' } })
    const span = w.find('span.cmp-off')
    expect(span.exists()).toBe(true)
    expect(span.attributes('role')).toBe('img')
    expect(span.attributes('title')).toBe('No older run is loaded.')
    expect(span.attributes('aria-label')).toBe('No older run is loaded.')
    w.unmount()
  })

  it('renders nothing when there is no variant at all (the parent reserves the cell)', () => {
    const w = mount(CompareButton, { props: {} })
    expect(w.find('a').exists()).toBe(false)
    expect(w.find('span').exists()).toBe(false)
    w.unmount()
  })

  it('the muted-no-opacity law lives here (never opacity — the dead-vs law, fix-ui-polish item 7)', () => {
    const src = readFileSync(join(process.cwd(), 'src/components/report/compare/CompareButton.vue'), 'utf8')
    const i = src.indexOf('.cmp-off {')
    const block = src.slice(i, src.indexOf('}', i))
    expect(block).toContain('var(--color-text-muted)')
    expect(block).not.toContain('opacity')
  })
})

// ── M5: the count before the click ─────────────────────────────────────────

describe('the Matrix tab surface (M5)', () => {
  it('the variant count rides the tab the moment the doc loads — never behind a click', async () => {
    mockApi({ siblings: [sibling('rB'), sibling('rC'), { ...sibling('rR'), retryOf: 'rA' }] })
    const { w } = await mountDetail()
    const tab = w.find('[data-testid="detail-tab-matrix"]')
    expect(tab.attributes('disabled')).toBeUndefined()
    // 2 siblings (self + the retry excluded) on the Counter badge
    expect(tab.text()).toContain('2')
    // exactly ONE sibling fetch per selection (the upfront trigger +
    // the fetched-key guard — the old lazy fetch on click is gone; the
    // doc mount /results/{rid}/document is not the sibling list)
    const calls = apiMock.mock.calls
      .filter(([u]) => String(u).includes('/testruns/l1/results') && !String(u).includes('/document'))
    expect(calls).toHaveLength(1)
    w.unmount()
  })

  it('a zero-variant test dims Matrix on load: disabled, aria-disabled, the tooltip', async () => {
    mockApi({ siblings: [] })
    const { w } = await mountDetail()
    const tab = w.find('[data-testid="detail-tab-matrix"]')
    expect(tab.attributes('disabled')).toBeDefined()
    expect(tab.attributes('aria-disabled')).toBe('true')
    expect(tab.attributes('title')).toBe('No parameter variants')
    w.unmount()
  })

  it('the Matrix tab carries its OWN glyph (grid-3x3 via TorIcon — switch-vertical stays the sort concept)', () => {
    const src = readFileSync(join(process.cwd(), 'src/components/report/ComposedResultDetail.vue'), 'utf8')
    // fix-icon-consistency 2.5: the tab table carries TorIcon registry
    // NAMES on one path (`icon:` — the old `torIcon:` spelling and the raw
    // allureIcons id are gone); Matrix wears `matrix-grid`, never the
    // switch-vertical that is the SORT concept
    expect(src).toContain("{ key: 'matrix', label: 'Matrix', icon: 'matrix-grid' }")
    expect(src).not.toMatch(/label: 'Matrix', icon: '(sort|lineArrowsSwitchVertical1)'/)
  })
})

// ── M7: ?tab= in the URL ───────────────────────────────────────────────────

describe('the tab in the URL (M7)', () => {
  it('a tab switch REPLACEs (never pushes): Back after a switch skips the tab state', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/somewhere-first')
    await router.push('/spaces/general/projects/demo/testruns/l1')
    const w = mount(ComposedResultDetail, {
      props: { project: 'demo', testrunId: 'l1', result },
      global: { plugins: [createPinia(), router] },
    })
    await flushPromises()
    await w.find('[data-testid="detail-tab-retries"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBe('retries')
    // REPLACE semantics: Back leaves the report entirely (a push would
    // land on the pre-switch report entry)
    router.back()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/somewhere-first')
    w.unmount()
  })

  it('Results is the ABSENT param (clean URLs): returning to Results strips ?tab=', async () => {
    mockApi({ siblings: [sibling('rB')] })
    const { w, router } = await mountDetail('/spaces/general/projects/demo/testruns/l1?tab=matrix')
    expect(router.currentRoute.value.query.tab).toBe('matrix')
    await w.find('[data-testid="detail-tab-results"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBeUndefined()
    w.unmount()
  })

  it('a deep link with ?tab= opens on that tab; an unknown value means Results', async () => {
    mockApi({ siblings: [sibling('rB')] })
    const landed = await mountDetail('/spaces/general/projects/demo/testruns/l1?tab=matrix')
    expect(landed.w.find('[data-testid="detail-panel-matrix"]').exists()).toBe(true)
    landed.w.unmount()

    const bogus = await mountDetail('/spaces/general/projects/demo/testruns/l1?tab=nonsense')
    expect(bogus.w.find('[data-testid="detail-panel-results"]').exists()).toBe(true)
    bogus.w.unmount()
  })

  it('a selection change ALWAYS resets to Results (owner ruling: forward navigation lands on Results; back preserves the tab)', async () => {
    const next: ResultItem = { ...result, id: 'rNEXT', caseId: 'case-10' }
    const { w, router } = await mountDetail('/spaces/general/projects/demo/testruns/l1?tab=history')
    expect(w.find('[data-testid="detail-panel-history"]').exists()).toBe(true)
    // the owner ruled: clicking a new test always starts on Results —
    // even if the new test also has history, the tab does NOT persist
    await w.setProps({ result: next } as never)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // fix-report-defects-ux task 2: the visited History pane STAYS
    // MOUNTED (the persistence law) — healed away from, so hidden
    expect(w.find('[data-testid="detail-panel-history"]').isVisible()).toBe(false)
    expect(router.currentRoute.value.query.tab).toBeUndefined()
    w.unmount()
  })

  it('the compare round trip returns to the SAME tab: the entry link carries ?tab=, the unified shell keeps it and its Back re-selects the test', async () => {
    mockApi({ siblings: [sibling('rB')] })
    const { w, router } = await mountDetail('/spaces/general/projects/demo/testruns/l1?tab=matrix')
    // the matrix compare entry: the unified shell's matrix mode —
    // anchor+base = the viewed result, target = the sibling (#rid),
    // and the ORIGINATING TAB rides the query
    const cmp = w.find('[data-testid="matrix-compare-rB"]')
    expect(cmp.exists()).toBe(true)
    const href = cmp.attributes('href')!
    expect(href).toContain('tab=matrix')
    expect(href).toContain('run=l1')
    expect(href).toContain('result=rA')
    expect(href.endsWith('#rB')).toBe(true)
    // push it (a real navigation) onto the unified shell, then follow
    // its deterministic Back: the report re-opens on ?tab=matrix AND
    // the viewed test (#rA — the anchor), never the overview
    await router.push(href)
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('compare-mode')
    expect(router.currentRoute.value.params.mode).toBe('matrix')
    const CompareModeView = (await import('@/views/CompareModeView.vue')).default
    const cw = mount(CompareModeView, { global: { plugins: [createPinia(), router] } })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // the back link is TorPaneHeader's own (add-ui-page-anatomy task
    // 4.D): "‹ Run report" on the compare modes' head
    const back = cw.find('a.tor-pane-header-verb')
    expect(back.exists()).toBe(true)
    const backHref = back.attributes('href')!
    expect(backHref).toContain('/spaces/general/projects/demo/testruns/l1/report')
    expect(backHref).toContain('tab=matrix')
    expect(backHref.endsWith('#rA')).toBe(true)
    cw.unmount()
    w.unmount()
  })
})

describe('fix-codeql-spa-sweep M3 — ComposedResultDetail tab-sync omits prototype-chain keys', () => {
  it('a tab switch keeps legitimate query flags verbatim and drops constructor/prototype', async () => {
    mockApi()
    const { w, router } = await mountDetail(
      '/spaces/general/projects/demo/testruns/l1?constructor=x&prototype=y&nav=0&show=hidden',
    )
    // guard: mount itself must NOT strip constructor/prototype before the tab switch
    expect(Object.hasOwn(router.currentRoute.value.query, 'constructor')).toBe(true)
    expect(Object.hasOwn(router.currentRoute.value.query, 'prototype')).toBe(true)
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    const q = router.currentRoute.value.query
    expect(q.tab).toBe('history')
    expect(q.nav).toBe('0')
    expect(q.show).toBe('hidden')
    expect(Object.hasOwn(q, 'constructor')).toBe(false)
    expect(Object.hasOwn(q, 'prototype')).toBe(false)
    expect(router.currentRoute.value.fullPath).not.toContain('function+')
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })
})

// ── improve-test-view-results-first: two details on one page (P8) ───

describe('two details side by side own their tabs (P8)', () => {
  it('no duplicate id; a click and a key change one detail; the URL tab stays as it came', async () => {
    const DualReport = (await import('@/components/report/compare/DualReport.vue')).default
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/spaces/general/projects/demo/compare/history?run=l1&result=rA&mode=dual&tab=retries')
    const w = mount(DualReport, {
      props: {
        project: 'demo', baseRunId: 'l1', currentRunId: 'l1', pair: null,
        baseResult: sibling('rB'), currentResult: result,
      },
      attachTo: document.body,
      global: { plugins: [createPinia(), router] },
    })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const side = (s: 'base' | 'current') => w.find(`[data-testid="dual-col-${s}"]`)
    const selected = (s: 'base' | 'current') =>
      side(s).find('[role="tab"][aria-selected="true"]')
    const first = side('base').findAll('[role="tab"]')[0]!.attributes('data-testid')
    // neither detail reads the page's tab
    expect(selected('base').attributes('data-testid')).toBe(first)
    expect(selected('current').attributes('data-testid')).toBe(first)

    const ids = [...document.querySelectorAll('[id]')].map((e) => e.id)
    expect(ids.filter((id, i) => ids.indexOf(id) !== i)).toEqual([])
    for (const t of w.findAll('[role="tab"]')) expect(t.attributes('id')).toBeTruthy()

    await side('base').find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    expect(selected('base').attributes('data-testid')).toBe('detail-tab-history')
    expect(selected('current').attributes('data-testid')).toBe(first)

    await selected('current').trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(selected('current').attributes('data-testid')).not.toBe(first)
    expect(selected('base').attributes('data-testid')).toBe('detail-tab-history')
    expect(router.currentRoute.value.query.tab).toBe('retries')
    w.unmount()
  })

  it('a history link carries the tab open HERE, not the URL\'s: both rows and the dot', async () => {
    const run = (id: string, createdAt: number) => ({ id, lifecycle: 'finished', createdAt })
    mockApi({
      doc: {
        ...baseDoc,
        history: [
          { id: 'l0', status: 'failed', timestamp: 90, duration: 5 },
          { id: 'l1', status: 'failed', timestamp: 100, duration: 5 },
        ],
      },
      history: [
        { ...result, id: 'rA', testrun: run('l1', 100) },
        { ...result, id: 'r0-last', createdAt: 91, testrun: run('l0', 90) },
        { ...result, id: 'r0-first', createdAt: 90, isLatest: false, testrun: run('l0', 90) },
      ],
    })
    // the URL's tab is the way back's: a detail side by side never reads it
    const { w, router } = await mountDetail(
      '/spaces/general/projects/demo/testruns/l1?tab=retries&nav=0', { sideBySide: true })
    await w.find('[data-testid="detail-tab-history"]').trigger('click')
    await flushPromises()
    for (const b of w.findAll('button').filter((x) => /earlier attempts/.test(x.attributes('aria-label') ?? x.text())))
      await b.trigger('click')
    await flushPromises()
    const links = w.findAll('a.row-link').map((a) => new URL(a.attributes('href')!, 'http://x'))
    expect(links.map((u) => u.hash).sort(), 'the run\'s row and its earlier attempt').toEqual(['#r0-first', '#r0-last'])
    for (const u of links) {
      expect(u.searchParams.get('tab'), u.hash).toBe('history')
      expect(u.searchParams.get('nav'), u.hash).toBe('0')
    }
    const push = vi.spyOn(router, 'push')
    await w.findAll('.info-history-item')[0]!.trigger('click')
    await flushPromises()
    expect(push).toHaveBeenCalledWith(expect.objectContaining({
      query: expect.objectContaining({ tab: 'history', nav: '0' }),
    }))
    w.unmount()
  })
})
