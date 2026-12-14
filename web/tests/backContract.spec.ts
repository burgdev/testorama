/**
 * The back-navigation contract of the test-detail surfaces (owner bug
 * report, round 2 — 2026-11-12: "On a test detail the < back button
 * does not work"; round 1 was the report's #rid law, pinned by
 * reportBackNavigation.spec.ts after 85a3f48).
 *
 * WHAT ROUND 1 PINNED (still green, unchanged here): on the REPORT,
 * tree/search/failure-group opens PUSH (browser Back deselects inside
 * the report), prev/next stepping REPLACES, dismissal (`(< back)`,
 * Overview) replaces to the overview, and every hash write keeps
 * route.query. This spec re-verified those flows LIVE against the
 * seeded demo (tree, search, deep link, ?nav=0, run switch, compare
 * crumb, back/forward cycling) before pinning the round-2 breaks.
 *
 * WHAT ROUND 2 BROKE AND THIS PINNS:
 *
 *   back-is-deterministic   the DIRECT-COMPARE test-detail surface
 *      (CompareResultsView — the detail pane's vs links, the two-row
 *      pick, SHAREABLE deep links) had `< Back` = router.back():
 *      history roulette. Opened directly (a pasted link, a new tab, a
 *      bookmark — this URL exists to be shared) the stack behind it is
 *      empty and the click did NOTHING: the literal owner report. The
 *      back-link law (fix-one-shell: "a back link to the section
 *      list") and every sibling (ResourceState → the section list,
 *      DefectCompareView → the defect, the report → its overview) go
 *      to a DETERMINISTIC destination; now this one does too: the
 *      pair's run report, falling back to the runs list when no run is
 *      resolvable.
 *
 *   flags-ride-along        the deterministic back KEEPS the session
 *      flags (?nav=0 keeps a bare report bare across the compare
 *      round trip; ?show=hidden keeps the maintainer flag) and DROPS
 *      the compare's own pair params (left/right/leftRun/rightRun/
 *      run/case) — they belong to the compare page, not the report.
 *
 *   query-keep-on-deep-links   the report-bound deep links added
 *      after 85a3f48 violated its query-keep law (a hash-only
 *      location makes vue-router re-derive the query from the location
 *      alone, silently dropping the flags): the report's own
 *      last-runs strip cells, the case detail's history rows, and the
 *      detail pane's vs links. All carry the flags now.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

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

import type { Component } from 'vue'
import type { CaseItem, HistoryItem, ListEnvelope, Mute, ResultDetail, ResultItem } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const { createPinia, setActivePinia } = await import('pinia')
const CompareResultsView = (await import('@/views/CompareResultsView.vue')).default
const LastRunsStrip = (await import('@/components/analytics/LastRunsStrip.vue')).default
const CaseDetailView = (await import('@/views/CaseDetailView.vue')).default
// PRE-LOAD the lazy route targets the probes navigate through
await import('@/views/TestRunReportView.vue')
await import('@/views/TestRunsView.vue')

// ── fixtures ──────────────────────────────────────────────────────────────────

const doc = (id: string, name: string, over: Partial<ResultDetail> = {}): ResultDetail => ({
  id,
  name,
  fullName: `test_demo#${name}`,
  status: 'passed',
  start: 1793600000000, stop: 1793600000500, duration: 500,
  labels: [], groupedLabels: {}, parameters: [], links: [],
  steps: [], setup: [], teardown: [], attachments: [], error: {},
  history: [], retries: [], breadcrumbs: [],
  ...over,
})

const hist = (id: string, run: string, over: Partial<HistoryItem> = {}): HistoryItem =>
  ({
    id, caseId: 'case-9', stableKey: 'sk', status: 'passed', duration: 3,
    startMs: 100, stopMs: 103, retryOf: '', isLatest: true, flaky: false,
    flakyHint: false, seq: 1, createdAt: 100, name: 'test_x',
    testrun: { id: run, externalRef: `ref-${run}`, title: `Run ${run}` },
    ...over,
  }) as HistoryItem

/** the pair the compare mocks resolve: rA in l1 (left = the viewed
 *  run), rB in l1 too (a same-run parameter sibling — the ?run= form).
 *  leftDoc carries a doc-level history (the dots' prior-run entries)
 *  so the detail's History tab is enabled; the tab's ROWS come from
 *  the case-history endpoint. */
const leftDoc = doc('rA', 'test_cart', {
  status: 'passed',
  history: [{ id: 'l0', timestamp: 1793590000000, status: 'passed', duration: 3 }],
})
const rightDoc = doc('rB', 'test_cart', { status: 'failed', duration: 900 })

const caseItem: CaseItem = {
  id: 'case-9', stableKey: 'sk', name: 'test_x',
  currentStatus: 'failed', firstSeen: 100, lastSeen: 200, muted: false,
  keyKind: 'stable', runs: 2, flaky: false,
}

/** the api surface the three views read (compare docs, case detail,
 *  case history, mutes, case-by-id) */
function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = typeof url === 'string' ? url : url.toString()
    if (u.includes('/testruns/l1/results/rA/')) return leftDoc
    if (u.includes('/testruns/l1/results/rB/')) return rightDoc
    if (u.includes('/testruns/l2/results/rB/')) return rightDoc
    if (u.includes('/testcases/case-9/results')) return { data: [hist('h1', 'l2'), hist('h0', 'l1')] } satisfies ListEnvelope<HistoryItem>
    if (u.includes('/mutes')) return { data: [] satisfies Mute[] }
    if (u.includes('/testcases')) return { data: [caseItem] } satisfies ListEnvelope<CaseItem>
    return { data: {} }
  })
}

async function mountAt(path: string, component: Component, props: Record<string, unknown> = {}) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path) // ONE history entry: the direct-open posture
  const w = mount(component, { props, global: { plugins: [createPinia(), router] } })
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

// ── the owner's literal bug: the compare surface's < Back ─────────────────────

describe('the deterministic back of the direct-compare test detail (owner report: "< back does not work")', () => {
  it('a DIRECTLY OPENED compare (one history entry, the shared-link posture) backs to the pair\'s run report — never a history no-op', async () => {
    const { w, router } = await mountAt('/spaces/general/projects/demo/compare?left=rA&right=rB&run=l1', CompareResultsView)
    expect(w.find('[data-testid="compare-results"]').exists()).toBe(true)
    // the back link is TorPaneHeader's own (add-ui-page-anatomy task
    // 4.D): "‹ Run report", named "Back to Run report" (design 5: the
    // parent page's name)
    const back = w.find('a.tor-pane-header-verb')
    expect(back.exists()).toBe(true)
    expect(back.text()).toBe('‹Run report')
    expect(back.attributes('aria-label')).toBe('Back to Run report')
    // THE pin: with router.back() the click left the route untouched
    // (nothing behind the entry) — the button "did not work"
    await back.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.params.testrunId).toBe('l1')
    w.unmount()
  })

  it('the back keeps the session flags (?nav=0, ?show=hidden) and drops the compare\'s own pair params', async () => {
    const { w, router } = await mountAt(
      '/spaces/general/projects/demo/compare?left=rA&right=rB&run=l1&nav=0&show=hidden',
      CompareResultsView,
    )
    await w.find('a.tor-pane-header-verb').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.query.nav).toBe('0')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    // the pair params are the compare page's own — never the report's
    expect(router.currentRoute.value.query.left).toBeUndefined()
    expect(router.currentRoute.value.query.right).toBeUndefined()
    expect(router.currentRoute.value.query.run).toBeUndefined()
    w.unmount()
  })

  it('a compare with NO run context (the guidance state) backs to the runs list — the section-list law', async () => {
    const { w, router } = await mountAt('/spaces/general/projects/demo/compare', CompareResultsView)
    // "‹ Test runs": the section list is the parent when no run resolves
    const back = w.find('a.tor-pane-header-verb')
    expect(back.text()).toBe('‹Test runs')
    expect(back.attributes('aria-label')).toBe('Back to Test runs')
    await back.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testruns')
    w.unmount()
  })

  it('a vs-link entry (leftRun/rightRun form) backs to the VIEWED run (left), resolvable before the docs land', async () => {
    const { w, router } = await mountAt(
      '/spaces/general/projects/demo/compare?left=rA&right=rB&leftRun=l1&rightRun=l2&show=hidden',
      CompareResultsView,
    )
    await w.find('a.tor-pane-header-verb').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.params.testrunId).toBe('l1')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    w.unmount()
  })
})

// ── the query-keep law on report deep links (85a3f48) ─────────────────────────

describe('report deep links keep the session flags (the 85a3f48 query-keep law)', () => {
  it('the report\'s last-runs strip cells carry ?nav=0/?show=hidden alongside the #rid hash', async () => {
    const { w } = await mountAt('/spaces/general/projects/demo/testruns/l1/report?nav=0&show=hidden', LastRunsStrip, {
      project: 'demo',
      caseId: 'case-9',
      currentRunId: 'l1',
      // data-in mode: no fetch needed, the two-run fixture renders two cells
      history: [hist('h1', 'l2'), hist('h0', 'l1')],
    })
    const links = w.findAll('[data-testid^="lrs-cell-"]')
    expect(links.length).toBe(2)
    for (const a of links) {
      const href = a.attributes('href') ?? ''
      expect(href).toContain('nav=0')
      expect(href).toContain('show=hidden')
      expect(href).toMatch(/#\w+/)
      expect(href).toContain('/report')
    }
    w.unmount()
  })

  it('the case detail\'s history rows deep-link into the report KEEPING ?show=hidden', async () => {
    const { w } = await mountAt('/spaces/general/projects/demo/testcases/case-9?show=hidden', CaseDetailView)
    await flushPromises()
    const rows = w.findAll('[data-testid="case-history"] .ttestrun')
    expect(rows.length).toBeGreaterThan(0)
    for (const a of rows) {
      const href = a.attributes('href') ?? ''
      // the query rides BEFORE the hash in a serialized URL
      expect(href).toMatch(/\/report\?show=hidden#\w+/)
    }
    w.unmount()
  })

  it('the detail pane\'s vs links carry the session flags (the flags survive the compare round trip)', async () => {
    const ComposedResultDetail = (await import('@/components/report/ComposedResultDetail.vue')).default
    const result: ResultItem = {
      id: 'rA', caseId: 'case-9', stableKey: 'sk', status: 'failed',
      duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
      flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'test_cart',
    }
    const { w } = await mountAt('/spaces/general/projects/demo/testruns/l1/report?nav=0&show=hidden', ComposedResultDetail, {
      project: 'demo',
      testrunId: 'l1',
      result,
    })
    await flushPromises()
    // the History tab carries the compare entries (M6: the first-cell
    // icon buttons — rows fetched on activation)
    const tab = w.find('[data-testid="detail-tab-history"]')
    expect(tab.exists()).toBe(true)
    expect(tab.attributes('disabled')).toBeUndefined()
    await tab.trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const vs = w.findAll('[data-testid^="history-compare-"]').filter((n) => n.element.tagName === 'A')
    expect(vs.length).toBeGreaterThan(0)
    for (const a of vs) {
      const href = a.attributes('href') ?? ''
      expect(href).toContain('nav=0')
      expect(href).toContain('show=hidden')
      // fix-compare-unified M1/M2: the vs link rides the unified
      // shell's history mode (anchor result + run; the flags AND the
      // originating tab ride along)
      expect(href).toContain('/compare/history')
      expect(href).toContain('result=rA')
      expect(href).toContain('run=l1')
    }
    w.unmount()
  })
})
