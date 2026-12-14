/**
 * The case view's defect-links section (openspec fix-caseview-verb,
 * the owner's ruling): the case-level attach acts on the case's
 * LATEST FAILING result — the newest failed/broken row of the
 * created:desc history feed (a superseded retry still counts: a
 * flake's failure is the failure), never the newest result outright.
 * The section names the target run in its header, and stays ABSENT
 * when the case has no failing result — no target, no guess (the
 * verb is result-scoped; attaching to a pass would be wrong).
 */
import { beforeEach, afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  apiBlob: vi.fn(),
  storedKey: () => '',
}))

import CaseDetailView from '@/views/CaseDetailView.vue'
import type { CaseItem, HistoryItem } from '@/api/types'

const { routeState, replaceMock } = vi.hoisted(() => ({
  routeState: {
    params: { project: 'p1', caseId: 'c1' } as Record<string, string>,
    query: {} as Record<string, string>,
  },
  replaceMock: vi.fn(),
}))
// RouterLink: the mock's stub for the ui/ primitives that render a link
// (TorDetailHeader's back link, add-ui-page-anatomy task 3.A2)
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: replaceMock, push: vi.fn() }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

import { useLiveStore } from '@/stores/live'

const now = Date.now()

function caseItem(): CaseItem {
  return {
    id: 'c1',
    stableKey: 'sk-c1',
    keyKind: 'full-name-hash',
    firstSeen: now - 9999,
    runs: 3,
    flaky: false,
    muted: false,
    name: 'Case one',
  } as CaseItem
}

/** one history row: created:desc order is the CALLER's job (newest first) */
function hrow(id: string, status: HistoryItem['status'], runId: string, ref: string, over: Partial<HistoryItem> = {}): HistoryItem {
  return {
    id,
    caseId: 'c1',
    stableKey: 'sk-c1',
    status,
    name: 'Case one',
    fullName: 'pkg / Case one',
    duration: 1200,
    startMs: now - 10_000,
    stopMs: now - 9000,
    isLatest: true,
    flaky: false,
    flakyHint: false,
    seq: 1,
    createdAt: now - 10_000,
    testrun: { id: runId, externalRef: ref, title: ref, lifecycle: 'finished', createdAt: now - 20_000 },
    ...over,
  } as HistoryItem
}

function envelope<T>(data: T[], total = data.length): { data: T[]; page: { total: number } } {
  return { data, page: { total } }
}

type Route = { re: RegExp; resp: unknown; method?: string }
const routes: Route[] = []
function routeApi(re: RegExp, resp: unknown, method?: string) {
  routes.push({ re, resp, method })
}
function installApiRouter() {
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    const r = [...routes].reverse().find((x) => x.re.test(path) && (x.method ?? 'GET') === method)
    if (!r) throw new Error(`unexpected api call: ${method} ${path}`)
    return Promise.resolve(r.resp)
  })
}

/** the newest-failing pick: newest failed/broken row of the feed */
function mountCase(history: HistoryItem[]) {
  routeApi(/\/testcases$/, envelope([caseItem()]))
  routeApi(/\/testcases\/c1\/results$/, envelope(history))
  routeApi(/\/mutes/, envelope([]))
  routeApi(/\/testcases\/c1\/description$/, {
    data: { caseId: 'c1', description: '', pinned: false, revisionCount: 0 },
  })
  return mount(CaseDetailView, {
    global: { stubs: { RouterLink: { template: '<a><slot /></a>' }, routerLink: { template: '<a><slot /></a>' } } },
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  installApiRouter()
  routes.length = 0
  routeState.query = {}
  routeState.params = { project: 'p1', caseId: 'c1' }
  // the live store's transport would spin in jsdom: a dead fetcher
  useLiveStore().subscribe({ topics: [] }, {
    fetcher: () => new Promise<Response>(() => { /* never resolves */ }),
  })()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the case view defect-links section (fix-caseview-verb)', () => {
  it("targets the case's LATEST FAILING result — not the newest result — and names its run in the header", async () => {
    const history = [
      hrow('res_pass', 'passed', 'run_900', 'build-900'), // newest: green
      hrow('res_fail', 'failed', 'run_850', 'nightly-2026-11-24'), // the newest FAILURE
      hrow('res_broken', 'broken', 'run_800', 'nightly-2026-11-17'), // older failure
    ]
    // pushed AFTER the history route so the section's feed wins its path
    routeApi(/\/results\/res_fail\/defects$/, envelope([
      { defectId: 'dfc_01M7XRVC02DRKHN6N2J471Q0NB', title: 'Checkout declines', state: 'known', kind: 'match', createdAt: now - 90_000 },
    ]))
    const w = mountCase(history)
    await flushPromises()
    const section = w.find('[data-testid="case-defect-links"]')
    expect(section.exists()).toBe(true)
    // the header names the target run (the scope is visible before any verb)
    expect(section.text()).toContain('Latest failure in')
    expect(section.text()).toContain('nightly-2026-11-24')
    // the links feed was asked for THE FAILED result's links, no other
    const feed = apiMock.mock.calls.map((c) => String(c[0])).filter((p) => p.endsWith('/defects'))
    expect(feed).toContain('/api/v1/projects/p1/results/res_fail/defects')
    expect(feed).not.toContain('/api/v1/projects/p1/results/res_pass/defects')
    expect(feed).not.toContain('/api/v1/projects/p1/results/res_broken/defects')
    // the match row renders (the section works: THE defect is visible)
    expect(section.find('[data-testid="result-defect-links-primary-dfc_01M7XRVC02DRKHN6N2J471Q0NB"]').exists()).toBe(true)
    w.unmount()
  })

  it('a superseded failed retry IS the latest failure (a flake\u2019s failure is the failure)', async () => {
    const history = [
      hrow('res_retry_pass', 'passed', 'run_900', 'build-900', { retryOf: 'res_fail', isLatest: true }),
      hrow('res_fail', 'failed', 'run_900', 'build-900', { isLatest: false }),
    ]
    routeApi(/\/results\/res_fail\/defects$/, envelope([]))
    const w = mountCase(history)
    await flushPromises()
    const section = w.find('[data-testid="case-defect-links"]')
    expect(section.exists()).toBe(true)
    expect(section.text()).toContain('build-900')
    expect(section.find('[data-testid="result-defect-links-empty"]').text()).toContain('No defect routed to the latest failure in build-900 yet')
    w.unmount()
  })

  it('stays absent when the case has no failing result (no target, no guess)', async () => {
    const w = mountCase([
      hrow('res_pass', 'passed', 'run_900', 'build-900'),
      hrow('res_skip', 'skipped', 'run_850', 'nightly-2026-11-24'),
    ])
    await flushPromises()
    expect(w.find('[data-testid="case-defect-links"]').exists()).toBe(false)
    // and nothing asked for any result's links
    expect(apiMock.mock.calls.map((c) => String(c[0])).some((p) => p.endsWith('/defects'))).toBe(false)
    w.unmount()
  })
})

describe('fix-codeql-spa-sweep M3 — CaseDetailView setTab omits prototype-chain keys', () => {
  it('a tab switch keeps the sibling query keys verbatim and drops constructor/prototype', async () => {
    replaceMock.mockReset()
    const history = [hrow('res_pass', 'passed', 'run_900', 'build-900')]
    routeState.query = JSON.parse('{"case":"c1","constructor":"x","prototype":"y","tab":"runs"}')
    const w = mountCase(history)
    await flushPromises()
    const strip = w.findComponent({ name: 'PaneTabStrip' })
    expect(strip.exists()).toBe(true)
    strip.vm.$emit('update:modelValue', 'description')
    await flushPromises()
    expect(replaceMock).toHaveBeenCalled()
    const q = replaceMock.mock.calls.at(-1)![0].query as Record<string, string>
    expect(q.case).toBe('c1')
    expect(q.tab).toBe('description')
    expect(Object.hasOwn(q, 'constructor')).toBe(false)
    expect(Object.hasOwn(q, 'prototype')).toBe(false)
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })
})
