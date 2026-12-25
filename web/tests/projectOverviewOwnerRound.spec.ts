/**
 * projectOverviewOwnerRound spec (add-ux-overhaul, owner round
 * 2026-11-09): the owner's project-overview asks, verbatim —
 *
 *   'In the project overview I just wanna see the project cards, not
 *    recent run cards. The project name is the most important, maybe add
 *    a small tren graph or dots (I prefer graph with pas courve ..)
 *    And the circle with the latest number'
 *
 * What this spec pins:
 *   1. the recent-runs rail is GONE (multi-project installs included)
 *   2. the card's anatomy: NAME hero, pass-rate CURVE (polyline; a lone
 *      dot when one run plots; nothing before the first run), and the
 *      CIRCLE — an SVG ring whose arc is the latest pass rate and whose
 *      hue class is the latest run's verdict, number in the middle
 *   3. the trend derives from the runs list (limit 12, newest first —
 *      the /testruns probe widened from limit 1), oldest → newest plot
 *   4. the LIST view keeps its columns (the toggle still works)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const { routerMock } = vi.hoisted(() => ({ routerMock: { replace: vi.fn(), push: vi.fn() } }))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: {} }),
  useRouter: () => routerMock,
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

const DashboardView = (await import('@/views/DashboardView.vue')).default

/** counters at a pass rate (passed of total; the rest failed) */
const counts = (passed: number, total: number) => ({
  passed,
  failed: total - passed,
  broken: 0,
  skipped: 0,
  unknown: 0,
  flaky: 0,
  knownFails: 0,
  newFails: 0,
  total,
})

/** a run at t (ms), newest-first ordering is the CALLER's business */
const run = (id: string, t: number, c: { passed: number; total: number }, verdict = 'passed') => ({
  id,
  title: `run ${id}`,
  createdAt: t,
  verdict,
  counters: counts(c.passed, c.total),
})

/** the projects + their runs for this case */
function stubApi(opts: { projects?: unknown[]; runs?: Record<string, unknown[]> } = {}) {
  const projects = opts.projects ?? [
    { id: 'alpha', name: 'Alpha', createdAt: 1, testruns: 5, lastTestRunAt: 500 },
    { id: 'beta', name: 'Beta', createdAt: 2, testruns: 0 },
    { id: 'gamma', name: 'Gamma', createdAt: 3, testruns: 1, lastTestRunAt: 300 },
  ]
  const runs = opts.runs ?? {
    // newest first (created:desc): latest = 90% passed/failed verdict;
    // plotted oldest → newest the curve rises 50 → 90
    alpha: [
      run('r5', 500, { passed: 9, total: 10 }, 'failed'),
      run('r4', 400, { passed: 8, total: 10 }),
      run('r3', 300, { passed: 7, total: 10 }),
      run('r2', 200, { passed: 6, total: 10 }),
      run('r1', 100, { passed: 5, total: 10 }),
    ],
    gamma: [run('g1', 300, { passed: 10, total: 10 })],
  }
  apiMock.mockImplementation((path: string) => {
    if (path === '/api/v1/projects') return Promise.resolve({ data: projects })
    if (path.includes('/testruns')) {
      const id = path.split('/')[4]
      return Promise.resolve({ data: runs[id] ?? [] })
    }
    return Promise.reject(new Error(`unmocked ${path}`))
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  localStorage.removeItem('tor-projects-view')
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountLanding() {
  setActivePinia(createPinia())
  const w = mount(DashboardView, { attachTo: document.body })
  await flushPromises()
  await flushPromises()
  return w
}

describe('the recent-runs rail is gone (owner: "just the project cards")', () => {
  it('no recent-run cards render even with multiple projects that have runs', async () => {
    stubApi()
    const w = await mountLanding()
    expect(w.find('.recent-runs').exists()).toBe(false)
    expect(w.find('.recent-card').exists()).toBe(false)
    expect(w.text()).not.toContain('Recent runs')
    w.unmount()
  })

  it('the per-project probe widened to the trend length (limit 12, newest first)', async () => {
    stubApi()
    const w = await mountLanding()
    const call = apiMock.mock.calls.find(([p]) => p.includes('/testruns'))
    expect((call?.[1] as { params?: Record<string, unknown> })?.params).toEqual({ limit: 12, order: 'created:desc' })
    w.unmount()
  })
})

describe('the card: name hero + pass curve + the circle with the latest number', () => {
  it('the name is the hero and every card carries a ring', async () => {
    stubApi()
    const w = await mountLanding()
    const cards = w.findAll('[data-testid="projects-cards"] .pcard')
    expect(cards.length).toBe(3)
    const alpha = cards[0]
    expect(alpha.find('.pc-name').text()).toBe('Alpha')
    // the ring: verdict hue class + the number + the honest aria (color
    // is never the only signal)
    const ring = alpha.find('[data-testid="project-card-ring"]')
    expect(ring.classes()).toContain('v-failed')
    expect(ring.attributes('aria-label')).toBe('latest run failed: 90% pass')
    expect(ring.find('.ring-num').text()).toBe('90')
    const arc = ring.find('.ring-arc')
    expect(arc.attributes('stroke-dasharray')).toBe(`${(90 / 100) * (2 * Math.PI * 18)} ${2 * Math.PI * 18}`)
    // the most recently active project keeps the raised emphasis
    expect(alpha.classes()).toContain('is-recent')
    w.unmount()
  })

  it('the curve plots one point per run, oldest → newest (a rising pass rate renders rising points)', async () => {
    stubApi()
    const w = await mountLanding()
    const trend = w.findAll('.pcard')[0].find('[data-testid="project-card-trend"]')
    expect(trend.exists()).toBe(true)
    // the trend svg is the LINK's visual now (owner round 3, item 9):
    // aria-hidden inside the anchor, whose own aria-label carries the
    // trend fact + the destination
    expect(trend.attributes('aria-label')).toBeUndefined()
    expect(trend.attributes('aria-hidden')).toBe('true')
    const pts = (trend.find('polyline')?.attributes('points') ?? '').split(' ')
    expect(pts.length).toBe(5)
    // 50 → 90 rises: the first point sits LOWER (bigger y) than the last
    const y = (p: string) => Number(p.split(',')[1])
    expect(y(pts[0])).toBeGreaterThan(y(pts[4]))
    w.unmount()
  })

  it('one run plots a lone dot (owner: "or dots"), none renders the honest empty ring', async () => {
    stubApi()
    const w = await mountLanding()
    const cards = w.findAll('.pcard')
    // gamma: exactly one run → dot, no polyline
    const gammaTrend = cards[2].find('[data-testid="project-card-trend"]')
    expect(gammaTrend.exists()).toBe(true)
    expect(gammaTrend.find('polyline').exists()).toBe(false)
    expect(gammaTrend.find('circle').exists()).toBe(true)
    expect(cards[2].find('.ring-num').text()).toBe('100')
    // beta: no runs → empty ring + no curve + honest meta
    const betaRing = cards[1].find('[data-testid="project-card-ring"]')
    expect(betaRing.attributes('aria-label')).toBe('no runs yet')
    expect(betaRing.find('.ring-arc').exists()).toBe(false)
    expect(cards[1].find('[data-testid="project-card-trend"]').exists()).toBe(false)
    expect(cards[1].find('.pc-notrend').text()).toBe('no runs yet')
    expect(cards[1].find('.pc-meta').text()).toContain('0 runs')
    expect(cards[1].find('.pc-meta').text()).not.toContain('Latest run')
    w.unmount()
  })
})

describe('the pass curve links to the latest run (owner round 3, item 9: trends linked to the actual test run)', () => {
  it('the curve is one anchor to the latest run\'s report: safe href, honest aria, title names the run', async () => {
    stubApi()
    const w = await mountLanding()
    const link = w.findAll('.pcard')[0].find('[data-testid="project-card-trend-link"]')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toBe('/spaces/general/projects/alpha/testruns/r5/report')
    // the accessible name carries BOTH the trend fact and the destination
    expect(link.attributes('aria-label')).toBe('pass rate over the last 5 runs, latest 90%, opens the latest run\'s report')
    expect(link.attributes('title')).toContain("Open the latest run's report")
    w.unmount()
  })

  it('clicking the curve opens the run report (not the project); the card click still opens the project', async () => {
    stubApi()
    const w = await mountLanding()
    const card = w.findAll('.pcard')[0]
    await card.find('[data-testid="project-card-trend-link"]').trigger('click')
    expect(routerMock.push).toHaveBeenCalledWith({
      name: 'testrun-report',
      params: { spaceId: 'general', project: 'alpha', testrunId: 'r5' },
    })
    routerMock.push.mockClear()
    // the card's own affordance is unchanged: the card opens the project
    // (its opening section). On the List anatomy (add-ui-page-anatomy task
    // 3.C) the card is a TorListRow whose LINK is the row: the RouterLink
    // carries the project's route (the curve stays its own control above it)
    // (a DOMWrapper's findComponent is typed WrapperLike; the selector
    // matches the stub's root <a>, so the wrapper is a VueWrapper at runtime)
    const rowLink = card.findComponent('a.tor-list-row-link') as unknown as { exists: () => boolean; props: (key: string) => unknown }
    expect(rowLink.exists()).toBe(true)
    expect(rowLink.props('to')).toEqual({ name: 'dashboards', params: { spaceId: 'general', project: 'alpha' } })
    w.unmount()
  })

  it('a card with no runs renders no curve link (nothing to link)', async () => {
    stubApi()
    const w = await mountLanding()
    expect(w.findAll('.pcard')[1].find('[data-testid="project-card-trend-link"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('a run with a few failures in a thousand never reads 100 (openspec fix-pass-rate-rounding)', () => {
  const stubNearly = () =>
    stubApi({
      projects: [{ id: 'alpha', name: 'Alpha', createdAt: 1, testruns: 2, lastTestRunAt: 500 }],
      runs: { alpha: [run('r2', 500, { passed: 996, total: 1000 }, 'failed'), run('r1', 100, { passed: 10, total: 10 })] },
    })

  it('the ring, its arc, its name, the curve’s name and the card’s foot read 99', async () => {
    stubNearly()
    const w = await mountLanding()
    const card = w.find('.pcard')
    const ring = card.find('[data-testid="project-card-ring"]')
    expect(ring.find('.ring-num').text()).toBe('99')
    expect(ring.attributes('aria-label')).toBe('latest run failed: 99% pass')
    expect(ring.find('.ring-arc').attributes('stroke-dasharray')).toBe(`${(99 / 100) * (2 * Math.PI * 18)} ${2 * Math.PI * 18}`)
    expect(card.find('[data-testid="project-card-trend-link"]').attributes('aria-label')).toBe(
      'pass rate over the last 2 runs, latest 99%, opens the latest run\'s report',
    )
    expect(card.find('.pc-meta').text()).toContain('Latest run 99% (1,000 tests)')
    w.unmount()
  })

  it('the table’s cell reads 99%', async () => {
    stubNearly()
    const w = await mountLanding()
    await w.find('[data-testid="projects-view-list"]').trigger('click')
    const row = w.findAll('.ptable tbody tr')[0]
    expect(row.text()).toContain('99%')
    expect(row.text()).not.toContain('100%')
    w.unmount()
  })
})

describe('the list view keeps its columns (the toggle still works)', () => {
  it('list mode renders the projects table with verdict + pass rate', async () => {
    stubApi()
    const w = await mountLanding()
    await w.find('[data-testid="projects-view-list"]').trigger('click')
    expect(w.find('.ptable').exists()).toBe(true)
    const row = w.findAll('.ptable tbody tr')[0]
    expect(row.text()).toContain('Alpha')
    expect(row.find('.tor-status-label').exists()).toBe(true)
    expect(row.text()).toContain('90%')
    w.unmount()
  })
})
