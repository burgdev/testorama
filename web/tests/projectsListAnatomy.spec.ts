/**
 * The Projects list on the page anatomy (openspec add-ui-page-anatomy,
 * task 3.C; DESIGN.md "Page anatomy", List; the member "Projects
 * (`dashboard`, `DashboardView.vue`)").
 *
 * TorPageHeader (the page name; the count "4 projects" / "0 projects"
 * through `count`; the view toggle and the primary "New project" in
 * `actions`), then the body: at 1024 and up the pref's form (the cards,
 * each a TorListRow whose slots carry the card's parts and whose `href`
 * makes the row the link; or the table, each row a TorListRow as="tr"),
 * and below 1024 the two-line TorListRow rows (R-U6: never a
 * sideways-scrolled table). The `projects_view` pref is the prefs
 * store's registered key (add-settings-redesign R1: the legacy
 * localStorage key was migrated once, so a spec reading that key reads
 * a storage nobody writes: quarantine row 139's cause).
 *
 * The mount is a REAL router over the real routes (TorListRow's href is
 * a RouterLink) with a settled PRINCIPAL auth (the prefs engine parks
 * every waiter while the auth store sits at its cold-boot 'loading').
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))
const { useViewportMock } = vi.hoisted(() => ({ useViewportMock: { wide: true } }))
vi.mock('@/lib/viewport', async () => {
  const { computed } = await import('vue')
  return { useViewport: () => ({ wide: computed(() => useViewportMock.wide), compact: computed(() => !useViewportMock.wide) }) }
})

const { routes } = await import('@/router/routes')
const DashboardView = (await import('@/views/DashboardView.vue')).default
import { useAuthStore } from '@/stores/auth'
import { usePrefsStore } from '@/stores/prefs'
import { piniaOf, waitForFact } from './helpers/stableFact'
import type { ProjectItem } from '@/api/types'

const admin = { kind: 'admin', id: 'admin', name: 'admin', scopes: ['*:*'], projects: [] }

function proj(id: string, extra: Partial<ProjectItem> = {}): ProjectItem {
  return { id, name: id, createdAt: 0, testruns: 1, lastTestRunAt: 1, ...extra } as ProjectItem
}

/** a thrown value the listing answers instead of `list` (the error-state
 *  cells below set it; reset before every test) */
let projectsFailure: Error | null = null

/** the listing answers `list` (or rejects with `projectsFailure`); a
 *  project in `runs` has that latest-run window (runs[0] is the latest
 *  verdict/counters the view reads) */
function stubApi(list: ProjectItem[], runs: Record<string, unknown[]> = {}) {
  apiMock.mockImplementation((path: string) => {
    if (path === '/api/v1/projects') return projectsFailure ? Promise.reject(projectsFailure) : Promise.resolve({ data: list })
    if (path.includes('/testruns')) {
      const id = path.split('/testruns')[0]?.split('/').pop() ?? ''
      return Promise.resolve({ data: runs[id] ?? [] })
    }
    return Promise.resolve({ data: [] })
  })
}

beforeEach(() => {
  apiMock.mockReset()
  projectsFailure = null
  localStorage.clear()
  useViewportMock.wide = true
})
afterEach(() => {
  document.body.innerHTML = ''
})

/** the mount: a real router over the real routes, the view at /projects,
 *  the listing answering `list` */
async function mountLanding(list: ProjectItem[], profile: unknown = admin, runs: Record<string, unknown[]> = {}) {
  stubApi(list, runs)
  const pinia = createPinia()
  setActivePinia(pinia)
  const auth = useAuthStore()
  auth.$patch({ status: profile ? 'principal' : 'signed-out', profile: profile as never })
  const prefs = usePrefsStore()
  prefs.reboot()
  prefs.ensureStarted()
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/projects')
  await router.isReady()
  const harness = defineComponent({ template: '<DashboardView />' })
  const w = mount(harness, { global: { plugins: [pinia, router], components: { DashboardView } }, attachTo: document.body })
  await flushPromises()
  await nextTick()
  await flushPromises()
  return { w, router }
}

describe('the header: TorPageHeader with the count and the actions', () => {
  it('one h1 "Projects" on TorPageHeader; the count "4 projects" under it (through the count prop)', async () => {
    const { w } = await mountLanding([proj('alpha'), proj('beta'), proj('gamma'), proj('delta')])
    const header = w.find('header.tor-page-header')
    expect(header.exists()).toBe(true)
    expect(w.findAll('h1')).toHaveLength(1)
    expect(header.find('h1').text()).toBe('Projects')
    expect(header.find('[data-testid="tor-page-header-count"]').text()).toBe('4 projects')
    // no hand header, no hand title or subtitle rule (L27, L34)
    expect(w.find('header.head').exists()).toBe(false)
    expect(w.find('.subtitle').exists()).toBe(false)
    w.unmount()
  })

  it('"1 project" pluralizes; the count reads "0 projects" over the empty state', async () => {
    const { w } = await mountLanding([proj('solo')])
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toBe('1 project')
    w.unmount()
    const { w: w0 } = await mountLanding([])
    expect(w0.find('[data-testid="tor-page-header-count"]').text()).toBe('0 projects')
    expect(w0.text()).toContain('No projects yet')
    w0.unmount()
  })

  it('"New project" is the primary in the actions (a tor-btn, admin-gated); the view toggle rides the actions too', async () => {
    const { w } = await mountLanding([proj('alpha')])
    const actions = w.find('.tor-page-header-actions')
    expect(actions.exists()).toBe(true)
    const primary = actions.find('[data-testid="project-new"]')
    expect(primary.exists()).toBe(true)
    expect(primary.classes()).toContain('tor-btn')
    expect(primary.classes()).toContain('primary')
    expect(actions.find('[data-testid="projects-view-toggle"]').exists()).toBe(true)
    // the toggle comes first, the primary last (the List's recorded order)
    const order = actions.findAll(':scope > *').map((c) => c.attributes('data-testid'))
    expect(order[order.length - 1]).toBe('project-new')
    w.unmount()
    // a viewer never sees a dead button
    const { w: wv } = await mountLanding([proj('alpha')], { kind: 'key', id: 'k1', name: 'viewer', scopes: ['read:*'], projects: ['x'] })
    expect(wv.find('[data-testid="project-new"]').exists()).toBe(false)
    wv.unmount()
  })
})

describe('the body at the wide tier: the Cards form and the table, every row a TorListRow', () => {
  it('cards by default: each card is a TorListRow (li) whose slots carry the parts, and the row is the link', async () => {
    const { w, router } = await mountLanding([proj('alpha'), proj('beta')])
    const cards = w.find('[data-testid="projects-cards"]')
    expect(cards.exists()).toBe(true)
    expect(cards.element.tagName).toBe('UL')
    const rows = cards.findAll(':scope > li')
    expect(rows).toHaveLength(2)
    for (const r of rows) expect(r.classes()).toContain('tor-list-row')
    // no hand row (L30): the li IS the primitive, and the link is the row's
    expect(cards.find('li.pcard:not(.tor-list-row)').exists()).toBe(false)
    expect(rows[0]!.find('a.tor-list-row-link').exists()).toBe(true)
    // the hero name in the title slot, the ring in counts, the foot in meta
    expect(rows[0]!.find('.tor-list-row-title .pc-name').text()).toBe('alpha')
    expect(rows[0]!.find('.tor-list-row-counts [data-testid="project-card-ring"]').exists()).toBe(true)
    expect(rows[0]!.find('.tor-list-row-meta .pc-meta').exists()).toBe(true)
    // the row is the link: the click navigates into the project (the stretched anchor)
    await rows[0]!.find('a.tor-list-row-link').trigger('click')
    // the lazy child route awaits its dynamic import: wait for the fact
    await waitForFact('the project\'s dashboards route after the card click', () => {
      expect(router.currentRoute.value.params).toMatchObject({ project: 'alpha' })
      expect(router.currentRoute.value.name).toBe('dashboards')
    })
    w.unmount()
  })

  it('the list pref swaps to the table: each row a TorListRow as="tr" (no hand <tr>), the click opens the project', async () => {
    stubApi([proj('alpha'), proj('beta')])
    const { w, router } = await mountLanding([proj('alpha'), proj('beta')])
    await w.find('[data-testid="projects-view-list"]').trigger('click')
    await flushPromises()
    const table = w.find('.ptable')
    expect(table.exists()).toBe(true)
    expect(w.find('[data-testid="projects-cards"]').exists()).toBe(false)
    const trs = table.findAll('tbody tr')
    expect(trs).toHaveLength(2)
    for (const tr of trs) expect(tr.classes()).toContain('tor-list-row')
    expect(table.find('tbody tr:not(.tor-list-row)').exists()).toBe(false)
    await trs[1]!.trigger('click')
    await waitForFact('the project\'s dashboards route after the row click', () => {
      expect(router.currentRoute.value.params).toMatchObject({ project: 'beta' })
    })
    w.unmount()
  })
})

describe('the pref through the prefs store (add-settings-redesign R1), and the narrow tier', () => {
  it('the toggle writes the registered projects_view pref through the mount\'s own Pinia; a fresh mount re-reads it (reboot)', async () => {
    const { w } = await mountLanding([proj('alpha')])
    expect(usePrefsStore(piniaOf(w)).get('projects_view')).toBe('cards')
    await w.find('[data-testid="projects-view-list"]').trigger('click')
    await flushPromises()
    const prefs = usePrefsStore(piniaOf(w))
    expect(prefs.get('projects_view')).toBe('list')
    w.unmount()
    // the choice reloads: a fresh mount (its own Pinia, re-booted from the bucket) starts on the list
    const { w: second } = await mountLanding([proj('alpha')])
    expect(second.find('.ptable').exists()).toBe(true)
    expect(second.find('[data-testid="projects-cards"]').exists()).toBe(false)
    second.unmount()
  })

  it('below 1024 the body is the two-line TorListRow rows whatever the pref says: no table, no scroller, hairlines', async () => {
    stubApi([proj('alpha'), proj('beta')])
    useViewportMock.wide = false
    const { w } = await mountLanding([proj('alpha'), proj('beta')])
    expect(w.find('.ptable').exists()).toBe(false)
    expect(w.find('.tablewrap').exists()).toBe(false)
    expect(w.find('[data-testid="projects-cards"]').exists()).toBe(false)
    // the view toggle is the wide tiers' only (no dead control on a phone)
    expect(w.find('[data-testid="projects-view-toggle"]').exists()).toBe(false)
    const list = w.find('[data-testid="projects-rows"]')
    expect(list.exists()).toBe(true)
    const rows = list.findAll(':scope > li.tor-list-row')
    expect(rows).toHaveLength(2)
    for (const r of rows) expect(r.classes()).toContain('tor-list-row-sep')
    // two lines: the verdict and the name on the first, the figures on the second
    expect(rows[0]!.findAll('.tor-list-row-line')).toHaveLength(2)
    expect(rows[0]!.find('.tor-list-row-line .tor-list-row-title .pname-main').text()).toBe('alpha')
    expect(rows[0]!.find('a.tor-list-row-link').exists()).toBe(true)
    w.unmount()
  })

  it('the narrow second line reads left to right: the runs and the relative time in meta (never a lone right-aligned count), the pass rate the one figure in counts; a description rides meta first', async () => {
    // alpha has a latest run (3 of 3 passed) and no description; beta has
    // a description and no run
    useViewportMock.wide = false
    const { w } = await mountLanding(
      [proj('alpha', { testruns: 22, lastTestRunAt: Date.now() - 3_600_000 }), proj('beta', { description: 'A phone app', testruns: 0, lastTestRunAt: 0 })],
      admin,
      { alpha: [{ id: 'r1', verdict: 'passed', counters: { passed: 3, total: 3 } }] },
    )
    const alpha = w.find('[data-testid="project-row-alpha"]')
    const beta = w.find('[data-testid="project-row-beta"]')
    // line 2 is [meta, counts]: meta holds the runs and the time, counts the figure
    expect(alpha.find('.tor-list-row-line:last-child .tor-list-row-meta').text()).toContain('22 runs')
    expect(alpha.find('.tor-list-row-line:last-child .tor-list-row-meta').text()).toContain('1h ago')
    // the meta is the line's FIRST part (the left), counts its last (the right end)
    const parts = alpha.find('.tor-list-row-line:last-child').findAll(':scope > .tor-list-row-part')
    expect(parts.map((p) => p.classes().filter((c) => c.startsWith('tor-list-row-') && c !== 'tor-list-row-part'))).toEqual([['tor-list-row-meta'], ['tor-list-row-counts']])
    // the pass rate the card and the table carry, in the card foot's words
    expect(alpha.find('.tor-list-row-counts').text()).toBe('Latest run 100% (3 tests)')
    // a description rides meta before the figures, the separator TorMetaLine's
    const betaMeta = beta.find('.tor-list-row-line:last-child .tor-list-row-meta')
    expect(betaMeta.text()).toBe('A phone app·0 runs')
    expect(betaMeta.find('.prow-sep[aria-hidden="true"]').exists()).toBe(true)
    // no run, no figure: the status slot already says "no runs yet"
    expect(beta.find('.tor-list-row-counts').text()).toBe('')
    expect(beta.find('.tor-list-row-status').text()).toBe('no runs yet')
    w.unmount()
  })
})

// --- the error state's copy by failure kind (fix-alpha3-key-and-error-contract, P9) ---
// The projects list wore ONE literal hint whatever the failure; the copy is
// derived from the thrown value now (`useProjectsStore.errorCopy` through
// `loadFailureCopy`): a 5xx reads "server error (<status>)" with the
// correlation id whole and no API key hint; a 403 and a network failure
// keep the reachability hint. The api module is this spec's stub, so the
// thrown values are duck-typed ({ status, code, message, guidance }), the
// shape `errorText.ts` reads.
import TorErrorState from '@/components/ui/TorErrorState.vue'

const REACHABILITY_HINT = 'Check the server is reachable and your API key is valid (Settings).'
const SENTENCE = 'internal error; quote correlation id 4895250ed57b when reporting this'

function apiError(status: number, code: string, message: string, guidance?: string): Error {
  return Object.assign(new Error(message), { status, code, guidance })
}

/** the listing fails with `err`; every other call keeps the stub's answer */
function failProjects(err: Error) {
  projectsFailure = err
}

describe('the error state: the copy by failure kind', () => {
  it('P9: a 500 reads "server error (500)", the correlation id whole between the title and the hint, the quote hint, and no API key hint', async () => {
    failProjects(apiError(500, 'internal', SENTENCE))
    const { w } = await mountLanding([proj('alpha')])
    const state = w.findComponent(TorErrorState)
    expect(state.exists(), 'the error state').toBe(true)
    expect(state.props('message')).toBe('Projects unavailable: server error (500)')
    expect(state.props('correlationId')).toBe('4895250ed57b')
    expect(state.props('guidance')).toBe('Quote the correlation id when reporting this.')
    const alert = w.get('[role="alert"]')
    expect(alert.text()).not.toContain('API key')
    expect(alert.text()).not.toContain('quote correlation id 4895250ed57b when reporting') // the sentence is not echoed
    const id = alert.get('code.state-id')
    expect(id.text()).toBe('4895250ed57b')
    expect(id.attributes('title')).toBe('4895250ed57b')
    w.unmount()
  })

  it('P9: a 403 keeps the reachability hint over the server\'s message; a network failure keeps it too', async () => {
    failProjects(apiError(403, 'forbidden', 'missing scope results:write', 'ask an admin'))
    const { w } = await mountLanding([proj('alpha')])
    const state = w.findComponent(TorErrorState)
    expect(state.props('message')).toBe('Projects unavailable: missing scope results:write')
    expect(state.props('guidance')).toBe(REACHABILITY_HINT)
    expect(state.props('correlationId')).toBeUndefined()
    expect(w.find('code.state-id').exists()).toBe(false)
    w.unmount()
    failProjects(apiError(0, 'network', 'Testorama is unreachable'))
    const { w: wn } = await mountLanding([proj('alpha')])
    const net = wn.findComponent(TorErrorState)
    expect(net.props('message')).toBe('Projects unavailable: Testorama is unreachable')
    expect(net.props('guidance')).toBe(REACHABILITY_HINT)
    wn.unmount()
  })

  it('P9: the retry verb reloads the list — with the listing answering again the cards render', async () => {
    failProjects(apiError(500, 'internal', SENTENCE))
    const { w } = await mountLanding([proj('alpha')])
    expect(w.findComponent(TorErrorState).exists()).toBe(true)
    projectsFailure = null
    await w.findComponent(TorErrorState).vm.$emit('retry')
    await flushPromises()
    await nextTick()
    expect(w.findComponent(TorErrorState).exists()).toBe(false)
    expect(w.find('[data-testid="projects-cards"]').exists()).toBe(true)
    w.unmount()
  })

  // openspec fix-loading-states R1: the retry of a failed first read is
  // still before the first answer
  it('a retry after a failed first read, the listing held: the placeholder and the held count line, never "No projects yet"', async () => {
    failProjects(apiError(500, 'internal', SENTENCE))
    const { w } = await mountLanding([proj('alpha')])
    expect(w.findComponent(TorErrorState).exists()).toBe(true)
    apiMock.mockImplementation(() => new Promise(() => {}))
    await w.findComponent(TorErrorState).vm.$emit('retry')
    await flushPromises()
    await nextTick()
    expect(w.text()).not.toContain('No projects yet')
    expect(w.find('.skel').exists(), 'the placeholder stands').toBe(true)
    expect(w.find('[data-testid="tor-page-header-counting"] .tor-shimmer').exists(), 'the count line is held').toBe(true)
    w.unmount()
  })
})

// ── openspec fix-false-facts R10 and R11: a rate names its run, and "no
// runs" comes from a known none ─────────────────────────────────────────

describe('the health wording (fix-false-facts)', () => {
  const counters = (passed: number, total: number) => ({ passed, failed: total - passed, broken: 0, skipped: 0, unknown: 0, total, flaky: 0 })
  const latestRun = (passed: number, total: number) => ({ id: 'r1', verdict: passed === total ? 'passed' : 'failed', createdAt: 1, counters: counters(passed, total) })
  const virtual = (id: string) => proj(id, { kind: 'virtual', testruns: 0, lastTestRunAt: 0, members: 2 })

  /** the run reads of the projects in `held` never answer; of `failed`, reject */
  async function mountHealth(list: ProjectItem[], runs: Record<string, unknown[]>, opts: { held?: string[]; failed?: string[] } = {}) {
    stubApi(list, runs)
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string) => {
      const id = String(path).includes('/testruns') ? String(path).split('/testruns')[0]!.split('/').pop()! : ''
      if (opts.held?.includes(id)) return new Promise(() => {})
      if (opts.failed?.includes(id)) return Promise.reject(new Error('down'))
      return healthy(path)
    })
    const pinia = createPinia()
    setActivePinia(pinia)
    useAuthStore().$patch({ status: 'principal', profile: admin as never })
    const prefs = usePrefsStore()
    prefs.reboot()
    prefs.ensureStarted()
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects')
    await router.isReady()
    const w = mount(DashboardView, { global: { plugins: [pinia, router] }, attachTo: document.body })
    await flushPromises()
    await nextTick()
    await flushPromises()
    return w
  }
  type W = Awaited<ReturnType<typeof mountHealth>>
  const card = (w: W, id: string) => w.find(`[data-testid="project-card-${id}"]`)
  const ring = (w: W, id: string) => card(w, id).find('[data-testid="project-card-ring"]')
  const foot = (w: W, id: string) => card(w, id).find('.pc-meta').text().replace(/\s*·\s*/g, ' · ')
  const row = (w: W, id: string) => w.find(`[data-testid="project-row-${id}"]`)

  it('the card’s foot names the latest run and its tests, then the runs', async () => {
    const w = await mountHealth([proj('alpha', { testruns: 18 })], { alpha: [latestRun(4, 4)] })
    expect(foot(w, 'alpha')).toContain('Latest run 100% (4 tests) · 18 runs · ')
    expect(card(w, 'alpha').text()).not.toContain('% pass')
    w.unmount()
  })

  it('one test reads "(1 test)", one run "1 run"', async () => {
    const w = await mountHealth([proj('alpha')], { alpha: [latestRun(1, 1)] })
    expect(foot(w, 'alpha')).toContain('Latest run 100% (1 test) · 1 run · ')
    w.unmount()
  })

  it('a latest run without results says so; the curve’s place reads "no results yet"', async () => {
    const w = await mountHealth([proj('alpha')], { alpha: [latestRun(0, 0)] })
    expect(foot(w, 'alpha')).toContain('Latest run has no results')
    expect(card(w, 'alpha').find('.pc-notrend').text()).toBe('no results yet')
    w.unmount()
  })

  it.each([['held'], ['failed']] as const)('the latest run %s: the number of runs and no statement', async (how) => {
    const w = await mountHealth([proj('alpha', { testruns: 19 })], {}, { [how]: ['alpha'] })
    expect(foot(w, 'alpha')).toContain('19 runs')
    expect(card(w, 'alpha').text()).not.toContain('no runs')
    expect(card(w, 'alpha').text()).not.toContain('Latest run')
    expect(card(w, 'alpha').find('.pc-notrend').text()).toBe('')
    expect(ring(w, 'alpha').attributes('aria-label')).toBe('latest run not loaded')
    w.unmount()
  })

  it('a real project whose runs are all hidden: its number, "no visible run", no statement', async () => {
    const w = await mountHealth([proj('alpha', { testruns: 19 })], {})
    expect(foot(w, 'alpha')).toContain('19 runs')
    expect(card(w, 'alpha').text()).not.toContain('no runs')
    expect(ring(w, 'alpha').attributes('aria-label')).toBe('no visible run')
    w.unmount()
  })

  it('a project that counts no run reads "no runs yet", with no rate and no verdict word', async () => {
    const w = await mountHealth([proj('alpha', { testruns: 0, lastTestRunAt: 0 })], {})
    expect(card(w, 'alpha').find('.pc-notrend').text()).toBe('no runs yet')
    expect(ring(w, 'alpha').attributes('aria-label')).toBe('no runs yet')
    expect(card(w, 'alpha').text()).not.toContain('Latest run')
    w.unmount()
  })

  it('a virtual project with runs: the sentence, and neither "no runs" nor "0 runs"', async () => {
    const w = await mountHealth([virtual('view')], { view: [latestRun(9, 10)] })
    expect(foot(w, 'view')).toContain('Latest run 90% (10 tests)')
    expect(ring(w, 'view').text()).toBe('90')
    expect(card(w, 'view').text()).not.toContain('no runs')
    expect(card(w, 'view').text()).not.toContain('0 runs')
    w.unmount()
  })

  it('a virtual project whose read answers none reads "no runs yet", with no number', async () => {
    const w = await mountHealth([virtual('view')], {})
    expect(card(w, 'view').find('.pc-notrend').text()).toBe('no runs yet')
    expect(card(w, 'view').text()).not.toContain('0 runs')
    w.unmount()
  })

  it('a virtual project unread: no "no runs", no number', async () => {
    const w = await mountHealth([virtual('view')], {}, { held: ['view'] })
    expect(card(w, 'view').text()).not.toContain('no runs')
    expect(card(w, 'view').text()).not.toContain('0 runs')
    expect(ring(w, 'view').attributes('aria-label')).toBe('latest run not loaded')
    w.unmount()
  })

  it('the phone row carries the sentence as its figure; unread, it states nothing', async () => {
    useViewportMock.wide = false
    const w = await mountHealth([proj('alpha', { testruns: 18 }), proj('beta', { testruns: 19 }), virtual('view')], { alpha: [latestRun(4, 4)], view: [latestRun(9, 10)] }, { held: ['beta'] })
    expect(row(w, 'alpha').find('.tor-list-row-counts').text()).toBe('Latest run 100% (4 tests)')
    expect(row(w, 'beta').text()).toContain('19 runs')
    expect(row(w, 'beta').text()).not.toContain('no runs')
    expect(row(w, 'beta').text()).not.toContain('unknown')
    expect(row(w, 'view').text()).toContain('Latest run 90% (10 tests)')
    expect(row(w, 'view').text()).not.toContain('0 runs')
    w.unmount()
  })

  it('the table: "Latest pass rate", and a virtual project’s number reads the empty mark', async () => {
    localStorage.setItem('tor-projects-view', 'list')
    const w = await mountHealth([proj('alpha', { testruns: 18 }), virtual('view')], { alpha: [latestRun(4, 4)], view: [latestRun(9, 10)] })
    await w.find('[data-testid="projects-view-list"]').trigger('click')
    await flushPromises()
    expect(w.findAll('table.ptable th').map((h) => h.text())).toContain('Latest pass rate')
    expect(row(w, 'view').findAll('td').at(-2)!.text()).toBe('—')
    expect(row(w, 'alpha').findAll('td').at(-2)!.text()).toBe('18')
    w.unmount()
  })
})
