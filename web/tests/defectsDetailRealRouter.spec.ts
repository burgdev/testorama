/**
 * Detail v2, REAL router (review finding 1): the F3 tab-persistence law
 * and Q9's "the tab is kept" must hold through the actual vue-router
 * round trip. defectsDetailV2.spec.ts mocks useRoute as a static
 * object, so a route that DROPS ?tab= (or a view that rewrites it)
 * could never fail there.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import DefectsView from '@/views/DefectsView.vue'
import { useLiveStore } from '@/stores/live'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))
const now = Date.now()
const D1: Record<string, unknown> = { id: 'd1', projectId: 'p1', title: 'login 500s', state: 'known', category: 'product', createdBy: 't', createdAt: now - 1e5, updatedAt: now - 1e4, occurrences: 4, lastOccurrenceAt: now - 2e4, caseCount: 2, fingerprint: 'fp_abc', signature: { status: 'failed', message: ['x'], trace: ['a:1 f'] } }
const D9 = { ...D1, id: 'd9', title: 'old defect' }
const SUG: Record<string, unknown> = { id: 'sug-new', projectId: 'p1', kind: 'fingerprint', caseId: 'case-9', resultId: 'rid', category: 'product', state: 'open', sampleMessage: 'boom', occurrences: 14, firstSeenAt: now - 9e4, lastSeenAt: now - 5e3, signature: { status: 'failed', message: ['boom'], trace: ['t'] } }
const detail = { data: { defect: D1, links: [{ caseId: 'c1', fullName: 'Login', createdAt: now }], occurrences: [{ resultId: 'r', caseId: 'c1', testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', status: 'failed', createdAt: now }], mutes: [] } }

beforeEach(() => {
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve({ data: [SUG], page: { limit: 25, offset: 0, total: 1 } })
    if (path.endsWith('/defects') && method === 'GET') return Promise.resolve({ data: [D1, D9], page: { limit: 30, offset: 0, total: 2 } })
    if (path.endsWith('/mutes')) return Promise.resolve({ data: [], page: { total: 0 } })
    if (path.endsWith('/defects/timeline')) return Promise.resolve({ data: {} })
    if (/\/defects\/d\d+$/.test(path)) return Promise.resolve(detail)
    if (path.endsWith('/extlinks')) return Promise.resolve({ data: { links: [], types: [] } })
    if (path.endsWith('/timeline')) return Promise.resolve({ data: [] })
    if (path.endsWith('/trackers')) return Promise.resolve({ data: { trackers: [] } })
    if (path.endsWith('/occurrences')) return Promise.resolve({ data: [], links: { next: '' } })
    if (path.endsWith('/activity')) return Promise.resolve({ data: [], page: { total: 0 } })
    if (path.endsWith('/triage/queue/sug-new/confirm')) return Promise.resolve({ data: { suggestionId: 'sug-new', defectId: 'd1', defect: D1, attached: true } })
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
})
afterEach(() => { document.body.innerHTML = ''; sessionStorage.clear() })

async function boot(url: string) {
  const pinia = createPinia(); setActivePinia(pinia)
  const router = createRouter({ history: createMemoryHistory(), routes: [
    // the crumb row's link targets exist in the real route table
    // (the pane head's Breadcrumbs routes to them); mirror them so the
    // pane renders exactly as in the app
    { path: '/', name: 'dashboard', component: { template: '<i />' } },
    { path: '/projects/:project/testruns', name: 'testruns', component: { template: '<i />' } },
    { path: '/projects/:project/defects', name: 'defects', component: DefectsView },
    { path: '/projects/:project/defects/:defectId', name: 'defect-detail', component: DefectsView },
    { path: '/projects/:project/defects/:defectId/compare', name: 'defect-compare', component: { template: '<i/>' } },
    { path: '/projects/:project/testcases/:caseId', name: 'case-detail', component: { template: '<i/>' } },
    { path: '/projects/:project/:rest(.*)*', name: 'other', component: { template: '<i/>' } },
  ] })
  router.push(url); await router.isReady()
  const w = mount({ template: '<RouterView />' }, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await flushPromises(); await flushPromises()
  return { w, router }
}

function tabOf(w: ReturnType<typeof mount>) {
  return w.find('[role=tab][aria-selected=true]').attributes('data-testid')
}

describe('detail v2 through the real router: ?tab= is a preference that outlives kinds', () => {
  it('Q9: confirming a suggestion keeps the selected tab on the new defect', async () => {
    const { w, router } = await boot('/projects/p1/defects?s=sug-new&tab=signature')
    expect(tabOf(w)).toBe('detail-tab-signature')
    await w.find('[data-testid="triage-confirm"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="queue-confirm-strip-ok"]').trigger('click')
    await flushPromises(); await flushPromises(); await flushPromises()
    expect(router.currentRoute.value.name).toBe('defect-detail')
    expect(w.find('[data-testid="defect-view"]').attributes('data-kind')).toBe('defect')
    expect(tabOf(w)).toBe('detail-tab-signature')
    expect(router.currentRoute.value.query.tab).toBe('signature')
  })

  it('a hop defect -> suggestion (Signature available) -> defect keeps Signature', async () => {
    const { w } = await boot('/projects/p1/defects/d1?tab=signature')
    expect(tabOf(w)).toBe('detail-tab-signature')
    await w.find('[data-suggestion="sug-new"] .dopen').trigger('click')
    await flushPromises(); await flushPromises()
    expect(w.find('[data-testid="defect-view"]').attributes('data-kind')).toBe('suggestion')
    await w.find('[data-defect="d9"] .dopen').trigger('click')
    await flushPromises(); await flushPromises()
    expect(tabOf(w)).toBe('detail-tab-signature')
  })

  it('a kind that lacks the tab falls back to Overview WITHOUT forgetting it (Links: defect -> suggestion -> defect)', async () => {
    const { w, router } = await boot('/projects/p1/defects/d1?tab=links')
    expect(tabOf(w)).toBe('detail-tab-links')
    await w.find('[data-suggestion="sug-new"] .dopen').trigger('click')
    await flushPromises(); await flushPromises()
    expect(tabOf(w)).toBe('detail-tab-overview')
    expect(router.currentRoute.value.query.tab).toBe('links')
    await w.find('[data-defect="d9"] .dopen').trigger('click')
    await flushPromises(); await flushPromises()
    expect(tabOf(w)).toBe('detail-tab-links')
  })

  it('Q9: the view stays the suggestion during the confirm round trip (never blanks to "Nothing selected")', async () => {
    const { w } = await boot('/projects/p1/defects?s=sug-new&tab=signature')
    const base = apiMock.getMockImplementation()!
    let release: () => void = () => {}
    apiMock.mockImplementation((path: string, opts?: unknown) => {
      if (path.endsWith('/confirm'))
        return new Promise((r) => {
          release = () => r({ data: { suggestionId: 'sug-new', defectId: 'd1', defect: D1, attached: true } })
        })
      return base(path, opts)
    })
    await w.find('[data-testid="triage-confirm"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="queue-confirm-strip-ok"]').trigger('click')
    await flushPromises()
    // in flight: still the suggestion, same tab, no blank pane
    expect(w.find('[data-testid="defect-view"]').attributes('data-kind')).toBe('suggestion')
    expect(w.text()).not.toContain('Nothing selected')
    release()
    await flushPromises(); await flushPromises(); await flushPromises()
    expect(w.find('[data-testid="defect-view"]').attributes('data-kind')).toBe('defect')
  })
})

// ── defect deep links stay open beyond the registry's pages ──────────
// (overhaul-test-detail, the owner: "The defect links do not work" —
// the report's Defects tab links to /defects/{id}; the view's load()
// used to CLEAR the selection when the defect was not among the feed's
// loaded rows, so a link past the registry's first pages landed on the
// bare registry with the URL still naming the defect)
describe('defect deep links beyond the registry page caps (overhaul-test-detail)', () => {
  const D99 = { ...D1, id: 'd99', title: 'deep defect' }
  const detail99 = { data: { defect: D99, links: [], occurrences: [], mutes: [] } }

  it('a defect NOT in the loaded registry rows still opens its detail pane (the URL is the truth)', async () => {
    const base = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (/\/defects\/d99$/.test(path)) return Promise.resolve(detail99)
      return base(path, opts)
    })
    // the registry feed serves its first page WITHOUT d99 — the deep
    // link's defect lives past the caps (any page shape: >30 open,
    // >60 closed, an active filter, a stale search)
    const { w } = await boot('/projects/p1/defects/d99')
    await flushPromises(); await flushPromises()
    const view = w.find('[data-testid="defect-view"]')
    expect(view.exists()).toBe(true)
    expect(view.attributes('data-kind')).toBe('defect')
    expect(w.text()).toContain('deep defect')
  })

  // fix-suggestions-surface: the owner's report — a pasted defect URL
  // whose id was never minted (a dfc_… id on their instance) must
  // answer the honest not-found pane, never the "Nothing selected"
  // empty state (an outage used to disguise itself as that)
  it("a defect-detail URL for an id that never existed answers the honest not-found pane (the owner's stale-link report)", async () => {
    const base = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (/\/defects\/dfc_missing$/.test(path))
        return Promise.reject(Object.assign(new Error('no such defect: dfc_missing'), { status: 404 }))
      return base(path, opts)
    })
    const { w } = await boot('/projects/p1/defects/dfc_missing')
    await flushPromises(); await flushPromises()
    const pane = w.find('.dv-detail-error')
    expect(pane.exists()).toBe(true)
    expect(pane.attributes('data-not-found')).toBe('true')
    expect(w.text()).toContain('Defect not found')
    expect(w.text()).toContain('Back to Defects')
    // NEVER the "pick a defect" empty state over a URL that names one
    expect(w.text()).not.toContain('Nothing selected')
  })

  // fix-suggestions-surface: the pending suggestion's OWN surface — a
  // cold ?s= deep link renders its detail with the confirm action
  // available (the run tab's pending rows link here)
  it('a suggestion ?s= deep link renders its detail with the confirm action on a cold load', async () => {
    const { w } = await boot('/projects/p1/defects?s=sug-new')
    await flushPromises(); await flushPromises()
    const view = w.find('[data-testid="defect-view"]')
    expect(view.exists()).toBe(true)
    expect(view.attributes('data-kind')).toBe('suggestion')
    expect(w.text()).toContain('boom')
    expect(w.find('[data-testid="triage-confirm"]').exists()).toBe(true)
  })
})

// ── a project switch (openspec fix-small-2026-12-28-late-answers-and-rows,
// item 2): the view keeps its instance through the switcher's navigation
describe('the registry across a project switch', () => {
  it('the pill drops the former project\'s count, and the new project\'s rows land once its read answers', async () => {
    const base = apiMock.getMockImplementation()!
    let arrived = false
    let release: () => void = () => {}
    const held = new Promise<void>((r) => { release = r })
    const D7 = { ...D1, id: 'd7', title: 'an arrival' }
    const Q1 = { ...D1, id: 'd5', projectId: 'p2', title: 'the other project\'s defect' }
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: { state?: string } }) => {
      if (path.includes('/projects/p2/')) {
        const rows = path.endsWith('/defects') && opts?.params?.state !== 'closed' ? [Q1] : []
        return held.then(() => ({ data: path.endsWith('/defects/timeline') ? {} : rows, page: { total: rows.length } }))
      }
      if (arrived && path.endsWith('/defects') && opts?.params?.state === 'open')
        return Promise.resolve({ data: [D7, D1, D9], page: { total: 3 } })
      return base(path, opts)
    })
    // the stream is parked: the test sends its one frame by hand
    const pinia = createPinia(); setActivePinia(pinia)
    const live = useLiveStore(pinia)
    live.connect = () => Promise.resolve()
    live._startPolling = () => {}
    const router = createRouter({ history: createMemoryHistory(), routes: [
      { path: '/projects/:project/defects', name: 'defects', component: DefectsView },
      { path: '/:rest(.*)*', name: 'other', component: { template: '<i/>' } },
    ] })
    router.push('/projects/p1/defects'); await router.isReady()
    const w = mount({ template: '<RouterView />' }, { global: { plugins: [pinia, router] }, attachTo: document.body })
    await flushPromises(); await flushPromises()

    // a row arrives under the pointer: the pill holds it
    await w.find('.lane-scroll').trigger('pointerenter')
    arrived = true
    live._dispatch({ id: '1', event: 'defect.created', data: [JSON.stringify({ project: 'p1' })] })
    live._consumers.forEach((c) => c.onResume?.())
    await new Promise((r) => setTimeout(r, 500))
    await flushPromises()
    const pill = () => w.find('[data-testid="registry-new-items"]')
    expect(pill().text()).toContain('1')

    await router.push('/projects/p2/defects')
    await flushPromises()
    expect(pill().exists(), 'no number of the former project').toBe(false)
    expect(w.find('[data-defect="d1"]').exists(), 'no row of the former project').toBe(false)
    expect(w.find('.skel').exists(), 'the placeholder stands').toBe(true)

    release()
    await flushPromises(); await flushPromises(); await flushPromises()
    expect(w.find('[data-defect="d5"]').exists(), 'the new project\'s row').toBe(true)
    expect(w.find('.lane-wait').exists(), 'the placeholder is gone').toBe(false)
    expect(pill().exists()).toBe(false)
    w.unmount()
  })
})
