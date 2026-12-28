/**
 * oneShell spec (fix-one-shell): the four laws of the one-shell
 * change, unit-pinned here (the full-route sweep against the scratch
 * server is the lane's acceptance evidence, not this file):
 *
 *   1. TRAIL VISIBILITY (M4): the breadcrumb lives in the top bar on
 *      EVERY app route. On the report route the trail ends in the
 *      RunSwitcher (fed by the id-keyed runContext store — a stale
 *      detail never renders under another run's URL; a failed fetch
 *      honestly leaves the raw id). On the compare route it ends in
 *      the run link (into the report) + the Compare leaf.
 *   2. THE H1 LAW (M4): exactly one h1 per page. The split views'
 *      RIGHT pane titles are h2 (the run overview), TorResourceState's
 *      title is the h1 of a page it replaces, and the router 404
 *      adopts it.
 *   3. THE GLOBAL SELECT RULE (M10): the project select exists only
 *      where a project is in scope; global pages read
 *      Projects › <section leaf> with no fake placeholder.
 *   4. RESOURCE STATE (C2): TorResourceState derives its mode from
 *      errorStatus — 404 renders "<Kind> not found" + the way back
 *      and NO retry; other errors keep Retry beside the back link.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'
import type { TestRunDetail } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
  ApiError: class extends Error {
    status: number
    code: string
    guidance?: string
    constructor(status: number, code: string, message: string, guidance?: string) {
      super(message)
      this.status = status
      this.code = code
      this.guidance = guidance
    }
  },
}))

/** the mutable route the App reads (one shape, swapped per case) */
const routeState: {
  name: string
  params: Record<string, string>
  query: Record<string, unknown>
  fullPath: string
  meta: Record<string, unknown>
} = {
  name: 'testruns',
  params: { project: 'demo' },
  query: {},
  fullPath: '/projects/demo/testruns',
  meta: {},
}
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({
    push: pushMock,
    replace: vi.fn(),
    resolve: (r: { name?: string; params?: Record<string, string>; query?: Record<string, string> }) => ({
      href: `/${r.name ?? ''}${r.params?.project ? `/p/${r.params.project}` : ''}${r.query ? `?${new URLSearchParams(r.query).toString()}` : ''}`,
    }),
  }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// jsdom has no canvas — the overview pane's VChart stubs out
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme: () => ({ chartTheme: ref('tor-light') }), CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: {} }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

const App = (await import('@/App.vue')).default
const TorResourceState = (await import('@/components/ui/TorResourceState.vue')).default
const NotFoundView = (await import('@/views/NotFoundView.vue')).default
const RunOverviewView = (await import('@/components/report/RunOverviewView.vue')).default
const { useRunContextStore } = await import('@/stores/runContext')
const { useProjectsStore } = await import('@/stores/projects')
const { usePrefsStore } = await import('@/stores/prefs')
const { ApiError } = await import('@/api/client')

/** a run whose detail is never loaded: a whole wire id, so it has a short one */
const UNREAD = 'run_01hzy0000000000000004abcdef'
const RUN: { id: string; title: string; externalRef: string; [k: string]: unknown } = {
  id: 'r1',
  projectId: 'demo',
  lifecycle: 'finished',
  verdict: 'failed',
  title: 'Nightly #141',
  externalRef: 'demo-1',
  createdAt: 1,
  counters: { passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 0, newFails: 0 },
}

function setRoute(name: string, params: Record<string, string> = { project: 'demo' }) {
  routeState.name = name
  routeState.params = params
  routeState.fullPath = `/projects/${params.project ?? ''}/${name}`
}

async function mountApp() {
  const w = mount(App, { attachTo: document.body })
  await flushPromises()
  await flushPromises()
  return w
}

beforeEach(() => {
  setActivePinia(createPinia())
  pushMock.mockReset()
  apiMock.mockImplementation(async (path: string) => {
    if (path.startsWith('/api/v1/projects') && !path.includes('/test')) return { data: [{ id: 'demo', name: 'Project demo', createdAt: 1, testruns: 1 }] }
    if (path === '/api/v1/me') return { data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } }
    if (path === '/api/v1/me/nav-badges') return { data: { new_testruns: 0, new_testcases: 0, open_defects: 0, storage: null } }
    if (path === '/api/v1/me/prefs') return { data: [] }
    if (path.includes('label-kinds')) return { data: [] }
    return { data: [] }
  })
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

// ── 1. the trail-visibility law (M4) ─────────────────────────────────────────

describe('ONE SHELL (M4) — the top-bar trail on run-scoped routes', () => {
  it('the report trail ends in the RunSwitcher, labeled with the runContext detail', async () => {
    useRunContextStore().setRun(RUN as never)
    setRoute('testrun-report', { project: 'demo', testrunId: 'r1' })
    const w = await mountApp()
    const trail = w.find('.crumbs')
    expect(trail.exists()).toBe(true)
    const trigger = trail.find('[data-testid="run-switcher"]')
    expect(trigger.exists()).toBe(true)
    expect(trigger.text()).toContain('Nightly #141')
    w.unmount()
  })

  it('the badrun case: with no loaded detail the switcher shows the short id, the full one in its title, and no dot (a stale detail never renders under another URL)', async () => {
    useRunContextStore().setRun(RUN as never) // a DIFFERENT run's detail
    setRoute('testrun-report', { project: 'demo', testrunId: UNREAD })
    const w = await mountApp()
    const trigger = w.find('.crumbs [data-testid="run-switcher"]')
    expect(trigger.text()).toBe('RUN-4ABCDEF')
    expect(trigger.attributes('aria-label')).toBe('Switch to another test run: RUN-4ABCDEF')
    expect(trigger.attributes('title')).toContain(UNREAD)
    expect(trigger.find('.rs-dot').exists(), 'no verdict of a run not read').toBe(false)
    w.unmount()
  })

  it('the compare trail: the run as a link into its report, then the Compare leaf', async () => {
    useRunContextStore().setRun(RUN as never)
    setRoute('testrun-compare', { project: 'demo', testrunId: 'r1' })
    const w = await mountApp()
    const trail = w.find('.crumbs')
    const runLink = trail.find('[data-testid="crumb-compare-run"]')
    expect(runLink.exists()).toBe(true)
    expect(runLink.text()).toBe('Nightly #141')
    // the section leaf stays aria-current (Test runs), then the Compare
    // leaf closes the trail aria-current too — assert the LAST one
    const leaves = trail.findAll('[aria-current="page"]')
    expect(leaves.at(-1)!.text()).toBe('Compare')
    w.unmount()
  })

  it('the compare trail names the run by its short id before the detail lands, the full id in its title', async () => {
    setRoute('testrun-compare', { project: 'demo', testrunId: UNREAD })
    const w = await mountApp()
    const link = w.find('.crumbs [data-testid="crumb-compare-run"]')
    expect(link.text()).toBe('RUN-4ABCDEF')
    expect(link.attributes('title')).toBe(`Open the report of RUN-4ABCDEF (${UNREAD})`)
    w.unmount()
  })
})

// ── the compact tier (Block 0 R2): the compressed trail ────────────────────

describe('ONE SHELL at compact (Block 0 R2) — the crumb compression', () => {
  /** jsdom computes no media queries — the compact query answers true,
   *  the narrow one false (a real 390px viewport); the tier law is
   *  lib/viewport.ts's */
  function stubCompact() {
    const mk = (matches: boolean) => ({ matches, addEventListener: vi.fn(), removeEventListener: vi.fn() })
    vi.stubGlobal('matchMedia', vi.fn((q: string) => (q.includes('max-width: 640px)') ? mk(true) : mk(false))))
  }

  it('a section route keeps root + project + leaf — nothing folds, the root is icon-only', async () => {
    stubCompact()
    setRoute('testruns')
    const w = await mountApp()
    const trail = w.find('.crumbs')
    expect(trail.exists()).toBe(true)
    expect(trail.find('.crumb-ellipsis').exists()).toBe(false)
    // the section leaf IS the last segment on a list route — it stays
    expect(trail.find('.crumb-section').text()).toBe('Test runs')
    // the root folds to its icon; the title AND the aria-label keep it
    // named (an icon-only link never goes anonymous)
    const root = trail.find('.crumb.root')
    expect(root.text()).not.toContain('Projects')
    expect(root.attributes('aria-label')).toBe('All projects')
    expect(root.attributes('title')).toBe('All projects')
    // the project select STAYS (§2.5 must-stay-visible: the selectors)
    expect(w.findAllComponents(NSelect).some((c) => c.attributes('data-testid') === 'project-switcher')).toBe(true)
    w.unmount()
  })

  it('the report trail compresses to [icon] [project] … [run switcher]; the ellipsis titles the fold', async () => {
    stubCompact()
    useRunContextStore().setRun(RUN as never)
    setRoute('testrun-report', { project: 'demo', testrunId: 'r1' })
    const w = await mountApp()
    const trail = w.find('.crumbs')
    // the folded middle: the section leaf is gone behind the ellipsis
    const ell = trail.find('.crumb-ellipsis')
    expect(ell.exists()).toBe(true)
    expect(ell.attributes('title')).toBe('Test runs')
    expect(trail.find('.crumb-section').exists()).toBe(false)
    // the LAST segment stays: the run switcher carries the run's title
    expect(trail.find('[data-testid="run-switcher"]').exists()).toBe(true)
    expect(trail.find('[data-testid="run-switcher"]').text()).toContain('Nightly #141')
    // and the project select rides beside the root as always
    expect(w.findAllComponents(NSelect).some((c) => c.attributes('data-testid') === 'project-switcher')).toBe(true)
    w.unmount()
  })

  it('the compare trail folds the run link; the Compare leaf stays the last segment', async () => {
    stubCompact()
    useRunContextStore().setRun(RUN as never)
    setRoute('testrun-compare', { project: 'demo', testrunId: 'r1' })
    const w = await mountApp()
    const trail = w.find('.crumbs')
    expect(trail.find('[data-testid="crumb-compare-run"]').exists()).toBe(false)
    const ell = trail.find('.crumb-ellipsis')
    expect(ell.attributes('title')).toBe('Test runs / Nightly #141')
    const leaves = trail.findAll('[aria-current="page"]')
    expect(leaves.at(-1)!.text()).toBe('Compare')
    w.unmount()
  })
})

// ── 3. the global select rule (M10) ─────────────────────────────────────────

describe('ONE SHELL (M10) — the project select exists only in project scope', () => {
  it('a project-scoped route carries the select', async () => {
    setRoute('testruns')
    const w = await mountApp()
    expect(w.findAllComponents(NSelect).some((c) => c.attributes('data-testid') === 'project-switcher')).toBe(true)
    w.unmount()
  })

  it.each([
    ['settings', 'Settings'],
    ['storage', 'Storage'],
  ] as const)('the %s route carries NO select and reads Projects › %s (no fake placeholder)', async (name, leaf) => {
    setRoute(name, {})
    const w = await mountApp()
    expect(w.findAllComponents(NSelect).some((c) => c.attributes('data-testid') === 'project-switcher')).toBe(false)
    const crumbs = w.find('.crumbs')
    expect(crumbs.text()).not.toContain('Select project')
    expect(crumbs.find('[aria-current="page"]').text()).toBe(leaf)
    w.unmount()
  })

  // openspec add-page-titles R9: the Preferences trail ends in its own
  // leaf, at both tiers
  it.each([
    ['wide', false],
    ['compact', true],
  ] as const)('the Preferences trail ends in "Preferences", marked current (%s)', async (_tier, compact) => {
    const mk = (matches: boolean) => ({ matches, addEventListener: vi.fn(), removeEventListener: vi.fn() })
    vi.stubGlobal('matchMedia', vi.fn((q: string) => mk(compact && q.includes('max-width: 640px)'))))
    setRoute('preferences', { section: 'appearance' })
    const w = await mountApp()
    const current = w.find('.crumbs [aria-current="page"]')
    expect(current.exists()).toBe(true)
    expect(current.text()).toBe('Preferences')
    w.unmount()
  })
})

// ── 2. the h1 law (M4) ───────────────────────────────────────────────────────

describe('ONE SHELL (M4) — the h1 law', () => {
  it('the run overview (a split RIGHT pane) titles at h2, never h1', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/testruns/r1')) return { data: RUN }
      if (path.includes('/dashboards/data')) return { data: { results: [] } }
      return { data: {} }
    })
    const w = mount(RunOverviewView, { props: { project: 'demo', testrunId: 'r1', testrun: RUN as unknown as TestRunDetail, embedded: true }, attachTo: document.body })
    await flushPromises()
    // openspec improve-run-view: the pane is headed "Overview"; the run's
    // title and verdict stand in the left pane alone
    const title = w.find('.ov-head h2')
    expect(title.exists()).toBe(true)
    expect(title.text()).toBe('Overview')
    expect(w.text()).not.toContain('Nightly #141')
    expect(w.find('h1').exists()).toBe(false)
    w.unmount()
  })

  it('the router 404 adopts TorResourceState and carries an h1', async () => {
    const w = mount(NotFoundView, { attachTo: document.body })
    await flushPromises()
    expect(w.findComponent(TorResourceState).exists()).toBe(true)
    const h1 = w.find('h1')
    expect(h1.exists()).toBe(true)
    expect(h1.text()).toBe('Nothing at this address')
    expect(w.text()).toContain('Go to projects')
    w.unmount()
  })
})

// ── the unknown address inside the app (openspec add-page-titles R10, R11) ──

describe('the unknown address: what happened, what to do next, two ways out', () => {
  const LINK = { props: ['to'], template: '<a :data-to="JSON.stringify(to)"><slot /></a>' }

  /** the page with a remembered last project and a listing */
  async function mountNotFound(last: string, listed: { id: string; name: string }[]) {
    localStorage.clear()
    setActivePinia(createPinia())
    if (last) usePrefsStore().setLastProject(last)
    useProjectsStore().items = listed.map((p) => ({ ...p, createdAt: 1, testruns: 1 }))
    const w = mount(NotFoundView, { attachTo: document.body, global: { components: { RouterLink: LINK } } })
    await flushPromises()
    return w
  }
  const links = (w: Awaited<ReturnType<typeof mountNotFound>>) =>
    w.findAll('a').map((a) => [a.text(), JSON.parse(a.attributes('data-to') ?? 'null')])

  it('says what happened and what to do, without explaining the router', async () => {
    const w = await mountNotFound('', [])
    expect(w.find('h1').text()).toBe('Nothing at this address')
    expect(w.find('.rstate-hint').text()).toBe(
      'The link may be old or mistyped. Check the address, or go to your projects.',
    )
    w.unmount()
  })

  it('links the projects and the last project, opened on its dashboards', async () => {
    const w = await mountNotFound('demo', [{ id: 'demo', name: 'Project demo' }])
    expect(links(w)).toEqual([
      ['Go to projects', { name: 'dashboard' }],
      ['Go to Project demo', { name: 'dashboards', params: { spaceId: 'general', project: 'demo' } }],
    ])
    w.unmount()
  })

  it.each([
    ['the last project is gone from the listing', 'gone', [{ id: 'demo', name: 'Project demo' }]],
    ['the listing is not loaded', 'demo', []],
    ['this browser has visited none', '', [{ id: 'demo', name: 'Project demo' }]],
  ])('shows the projects link alone when %s', async (_case, last, listed) => {
    const w = await mountNotFound(last, listed)
    expect(links(w)).toEqual([['Go to projects', { name: 'dashboard' }]])
    w.unmount()
  })
})

// ── 4. TorResourceState, one grammar two modes (C2) ────────────────────────────

describe('TorResourceState (C2) — the ONE missing-resource / failed-load state', () => {
  const back = { label: 'Back to test runs', to: { name: 'testruns', params: { project: 'demo' } } }

  it('a 404 renders the not-found mode: kind words, honest hint, the way back, NO retry', async () => {
    const w = mount(TorResourceState, {
      props: {
        kind: 'Test run',
        error: new ApiError(404, 'not-found', 'no such test run: run_bogus'),
        backLabel: back.label,
        backTo: back.to,
      },
      attachTo: document.body,
    })
    await flushPromises()
    expect(w.attributes('data-not-found')).toBe('true')
    expect(w.find('h1').text()).toBe('Test run not found')
    expect(w.find('.rstate-hint').text()).toContain('deleted or hidden')
    expect(w.find('[data-testid="rstate-retry"]').exists()).toBe(false) // retrying a 404 is pointless
    expect(w.text()).toContain(back.label)
    w.unmount()
  })

  it('any other error keeps the error mode: h1 + message/guidance + Retry AND the way back', async () => {
    const w = mount(TorResourceState, {
      props: {
        kind: 'Test run',
        error: new ApiError(0, 'network', 'Testorama is unreachable', 'Check the server is running and reload.'),
        backLabel: back.label,
        backTo: back.to,
      },
      attachTo: document.body,
    })
    await flushPromises()
    expect(w.attributes('data-not-found')).toBeUndefined()
    expect(w.find('h1').text()).toBe('Test run did not load')
    expect(w.find('.rstate-hint').text()).toContain('Testorama is unreachable')
    expect(w.find('.rstate-hint').text()).toContain('Check the server is running and reload.')
    expect(w.text()).toContain(back.label)
    await w.find('[data-testid="rstate-retry"]').trigger('click')
    expect(w.emitted('retry')).toHaveLength(1)
    w.unmount()
  })

  it('an explicit title/hint overrides the derived copy (the router 404 case)', async () => {
    const w = mount(TorResourceState, {
      props: {
        title: 'Nothing at this address',
        hint: 'The link may be stale.',
        backLabel: 'Go to projects',
        backTo: { name: 'dashboard' },
      },
      attachTo: document.body,
    })
    await flushPromises()
    // no error object: the not-found posture (an address that matches
    // nothing), still no retry button
    expect(w.attributes('data-not-found')).toBe('true')
    expect(w.find('h1').text()).toBe('Nothing at this address')
    expect(w.find('.rstate-hint').text()).toBe('The link may be stale.')
    w.unmount()
  })
})
