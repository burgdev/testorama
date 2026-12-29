/**
 * Items 4+5 spec + lane G6 badges: the collapsible main navbar (mini
 * view = logo + icons, per-user nav_collapsed pref, keyboard-accessible
 * toggle STRADDLING the rail/content divider) and the badge rendering
 * on the nav items (dot-only in mini per the user ruling 2026-11-08,
 * count chip when expanded, aria-label carrying the meaning).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import PaneTabStrip from '../src/components/report/PaneTabStrip.vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// reactive: the G6 visit test flips routeState.name and the App's
// visit watcher must see it (a plain object would never trigger)
const routeState = reactive({
  name: 'dashboard',
  params: { project: 'demo' } as Record<string, string>,
  query: {} as Record<string, unknown>,
  fullPath: '/projects/demo',
  meta: {} as Record<string, unknown>,
})
const replaceMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: replaceMock, push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default
const { usePrefsStore } = await import('@/stores/prefs')

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  localStorage.clear()
  routeState.name = 'dashboard'
  apiMock.mockImplementation((path: string) => {
    if (path.includes('label-kinds'))
      return Promise.resolve({ data: [
        { kind: 'platform', useFacet: true, hidden: false, status: 'confirmed' },
        { kind: 'tag', useFacet: true, hidden: false, status: 'default' },
        { kind: 'secretkind', useFacet: false, hidden: true },
      ] })
    if (path === '/api/v1/me/prefs') return Promise.resolve({ data: [{ key: 'badge_labels', value: ['platform'] }] })
    if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
    if (path === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    if (path === '/api/v1/me/nav-badges')
      return Promise.resolve({ data: { new_testruns: 3, new_testcases: 1, open_defects: 7, suggested_defects: 0, storage: null } })
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

describe('the collapsible main navbar (item 5)', () => {
  it('the toggle sits next-to-logo, before Projects (one toggle, one place)', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    // one toggle, one place: the bottom slot is gone
    const toggles = w.findAll('[data-testid="nav-collapse-toggle"]')
    expect(toggles.length).toBe(1)
    // next-to-logo: the header row mates the brand with the toggle
    const head = w.find('.nav-head')
    expect(head.exists()).toBe(true)
    expect(head.find('.brand').exists()).toBe(true)
    expect(head.find('[data-testid="nav-collapse-toggle"]').exists()).toBe(true)
    // before the first item: the header row precedes the first nav item
    // (Dashboards leads since add-dashboard-refactoring §1.1)
    const first = w.findAll('.sidenav ul li .nav-item')[0]
    expect(first.text()).toContain('Dashboards')
    expect(
      head.element.compareDocumentPosition(first.element) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy()
    // tooltip AND accessible name follow the state (icon-only button)
    const btn = head.find('[data-testid="nav-collapse-toggle"]')
    expect(btn.attributes('aria-label')).toBe('Collapse to icons')
    expect(btn.attributes('title')).toBe('Collapse to icons')
    await btn.trigger('click')
    await flushPromises()
    const btn2 = w.find('[data-testid="nav-collapse-toggle"]')
    expect(btn2.attributes('aria-expanded')).toBe('false')
    expect(btn2.attributes('aria-label')).toBe('Expand the navigation')
    expect(btn2.attributes('title')).toBe('Expand the navigation')
    // round-trip back to expanded: the pref cache is module-level and
    // leaks across tests in this file (the next mount must start open)
    await btn2.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="nav-collapse-toggle"]').attributes('aria-expanded')).toBe('true')
    w.unmount()
  })

  it('the keyboard-accessible toggle flips the mini state and persists nav_collapsed', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    const shell = w.find('.shell')
    expect(shell.classes()).not.toContain('mini-nav')
    const btn = w.find('[data-testid="nav-collapse-toggle"]')
    expect(btn.attributes('aria-expanded')).toBe('true')
    await btn.trigger('click')
    await flushPromises()
    expect(w.find('.shell').classes()).toContain('mini-nav')
    expect(w.find('.sidenav').classes()).toContain('mini')
    expect(w.find('[data-testid="nav-collapse-toggle"]').attributes('aria-expanded')).toBe('false')
    // R1 (owner call §8.3): nav_collapsed is a DEVICE pref — persisted
    // to the device bucket, never synced (no /me/prefs PUT at all)
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    expect(put).toBeUndefined()
    const bucket = JSON.parse(localStorage.getItem('testorama.prefs.v1:device') ?? '{}')
    expect(bucket.values.nav_collapsed).toBe(true)
    // round-trip back to expanded: the bucket is shared across mounts in
    // this file (every later mount must start open)
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    w.unmount()
  })
})

describe('nav badges on the rail (lane G6)', () => {
  it('the poll asks for the effective project with the visit stamps', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    const call = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/nav-badges' && !(o as { method?: string })?.method)
    expect(call).toBeTruthy()
    const params = (call?.[1] as { params?: Record<string, number> })?.params
    expect(params?.project).toBe('demo')
    expect(typeof params?.since_runs).toBe('number')
    expect(typeof params?.since_cases).toBe('number')
    w.unmount()
  })

  it('expanded: the count chip rides beside the label; the link aria-label carries the meaning', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    const chips = w.findAll('[data-testid="nav-badge-chip"]')
    expect(chips.length).toBe(3) // testruns (3 new), cases (1 new), defects (7 open)
    const runs = w.findAll('ul li .nav-item').find((it) => it.text().includes('Test runs'))
    expect(runs?.attributes('aria-label')).toBe('Test runs 3: 3 new test runs')
    expect(runs?.attributes('title')).toBe('Test runs, 3 new test runs') // the WORDS ONLY: the tooltip is for humans (R2-F2)
    const defects = w.findAll('ul li .nav-item').find((it) => it.text().includes('Defects'))
    expect(defects?.attributes('aria-label')).toBe('Defects 7: 7 open defects')
    // the chips are aria-hidden (the link carries the meaning; no focus
    // traps inside the link); each carries a title for mouse users
    for (const chip of chips) {
      expect(chip.attributes('aria-hidden')).toBe('true')
      expect(chip.attributes('title')).toBeTruthy()
    }
    w.unmount()
  })

  it('the defect rail carries BOTH lanes (the owner\'s steer of 2026-12-07): ONE badge, two numbers in the lanes\' colours, open first, no glyph; the link aria joins them, the badge carries a title', async () => {
    apiMock.mockImplementation((path: string) => {
      if (path.includes('label-kinds')) return Promise.resolve({ data: [] })
      if (path === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
      if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
      if (path === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
      if (path === '/api/v1/me/nav-badges')
        return Promise.resolve({ data: { new_testruns: 0, new_testcases: 0, open_defects: 150, suggested_defects: 1211, storage: null } })
      return Promise.resolve({ data: [] })
    })
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    const defects = w.findAll('ul li .nav-item').find((it) => it.text().includes('Defects'))
    expect(defects?.attributes('aria-label')).toBe('Defects 99+ 99+: 150 open defects, 1211 suggestions')
    // ONE badge (never the two-chip form), two numbers in the lane order
    // (open first, then suggested), each in its lane's class, the cap
    // holding at 99+ and 99+, and NO glyph anywhere in it
    const badges = defects?.findAll('[data-testid="nav-badge-chip"]') ?? []
    expect(badges.length).toBe(1)
    const nums = badges[0].findAll('.nav-badge-num')
    expect(nums.map((n) => n.text())).toEqual(['99+', '99+'])
    // ONE whitespace text node between the numbers (fix round 2, R2-F1):
    // without it the row's visible text glues to "99+99+"/"312" and the
    // mismatch survives every uncapped pair
    expect(badges[0].text()).toBe('99+ 99+')
    expect(nums[0].classes()).toContain('defect-open')
    expect(nums[1].classes()).toContain('defect-suggested')
    expect(badges[0].find('svg, .nav-badge-glyph, [data-icon]').exists(), 'no lane glyph in the badge').toBe(false)
    expect(badges[0].attributes('aria-hidden')).toBe('true')
    expect(badges[0].attributes('title')).toBe('150 open defects, 1211 suggestions')
    // mini: the two dots split corners (open top-right, suggestions
    // bottom-right — the non-hue cue)
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    const dots = defects?.findAll('[data-testid="nav-badge-dot"]') ?? []
    expect(dots.length).toBe(2)
    expect(dots[0].classes()).toContain('defect-open')
    expect(dots[0].classes()).not.toContain('bottom')
    expect(dots[1].classes()).toContain('defect-suggested')
    expect(dots[1].classes()).toContain('bottom')
    w.unmount()
  })

  it('mini: a DOT ONLY on the icon (user ruling) — no count text anywhere in the rail', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    const dots = w.findAll('[data-testid="nav-badge-dot"]')
    expect(dots.length).toBe(3)
    expect(w.findAll('[data-testid="nav-badge-chip"]').length).toBe(0)
    // the dot carries the LEVEL (intent class), never the magnitude text
    const runsDot = dots.find((d) =>
      d.element.closest('.nav-item')?.textContent?.includes('Test runs'),
    )
    expect(runsDot?.classes()).toContain('new')
    // the accessible name still carries the full meaning
    const runs = w.findAll('ul li .nav-item').find((it) => it.text().includes('Test runs'))
    expect(runs?.attributes('aria-label')).toBe('Test runs 3: 3 new test runs')
    w.unmount()
  })

  it('visiting the surface clears its new badge (the visit-clears semantics)', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    // mounted on the projects overview: NO surface visited, both new
    // badges + the sticky defects badge render
    let runs = w.findAll('ul li .nav-item').find((it) => it.text().includes('Test runs'))
    expect(runs?.attributes('aria-label')).toBe('Test runs 3: 3 new test runs')
    // landing on the testruns section: the visit watcher stamps the
    // surface and the badge clears IMMEDIATELY (client-side)
    routeState.name = 'testruns'
    routeState.fullPath = '/projects/demo/testruns'
    await flushPromises()
    runs = w.findAll('ul li .nav-item').find((it) => it.text().includes('Test runs'))
    expect(runs?.attributes('aria-label')).toBe('Test runs')
    // the OTHER surfaces keep theirs (cases not visited, defects sticky)
    const cases = w.findAll('ul li .nav-item').find((it) => it.text().includes('Test cases'))
    expect(cases?.attributes('aria-label')).toBe('Test cases 1: 1 new test case')
    const defects = w.findAll('ul li .nav-item').find((it) => it.text().includes('Defects'))
    expect(defects?.attributes('aria-label')).toBe('Defects 7: 7 open defects')
    w.unmount()
  })

  it('deep link + reload on /testruns clears the badge AFTER auth settles (fix round)', async () => {
    // the reload repro: the route watcher's markVisited runs at setup,
    // BEFORE the profile exists (userId '' → dropped); the identity
    // settles only when /me answers — the fix re-stamps the CURRENT
    // surface at that bind, so the badge the reload should clear clears
    const SEED_TS = 1_730_000_000_000
    // the anonymous principal 'a' has OLD stamps: setUser keeps them
    // (no baseline), so the server-side since-count is live and honest
    localStorage.setItem(
      'testorama.navbadges.visits.a',
      JSON.stringify({ testruns: 1, cases: 1 }),
    )
    // the mock acts like the SERVER: counts only what is newer than
    // the since stamp it was asked about (the static mock would
    // resurrect the badge no matter what the client stamped)
    apiMock.mockImplementation((path: string, opts?: { params?: Record<string, number> }) => {
      if (path.includes('label-kinds')) return Promise.resolve({ data: [] })
      if (path === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
      if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
      if (path === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
      if (path === '/api/v1/me/nav-badges') {
        const p = opts?.params ?? {}
        return Promise.resolve({
          data: {
            new_testruns: (p.since_runs ?? 0) < SEED_TS ? 3 : 0,
            new_testcases: (p.since_cases ?? 0) < SEED_TS ? 1 : 0,
            open_defects: 7,
            suggested_defects: 0,
            storage: null,
          },
        })
      }
      return Promise.resolve({ data: [] })
    })
    // mount straight onto the testruns surface (the deep-linked reload)
    routeState.name = 'testruns'
    routeState.fullPath = '/projects/demo/testruns'
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    await flushPromises()
    const runs = w.findAll('ul li .nav-item').find((it) => it.text().includes('Test runs'))
    expect(runs?.attributes('aria-label')).toBe('Test runs') // CLEARED
    // the other surfaces keep theirs (cases not visited, defects sticky)
    const cases = w.findAll('ul li .nav-item').find((it) => it.text().includes('Test cases'))
    expect(cases?.attributes('aria-label')).toBe('Test cases 1: 1 new test case')
    // and the poll that answered used the REFRESHED stamp (else the
    // server-honest mock would have re-counted 3)
    const call = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/nav-badges' && !(o as { method?: string })?.method)
    const since = (call?.[1] as { params?: { since_runs?: number } })?.params?.since_runs
    expect(since).toBeGreaterThan(SEED_TS)
    w.unmount()
  })

  it('narrow viewport = mini COMPONENTS (fix round): matchMedia drives the same rail law as the pref', async () => {
    // the blocking repro: at <=860px the CSS forced a 56px rail, but the
    // badge rendered the CHIP and the info row stayed inline TEXT —
    // railMini is the union (pref OR breakpoint) the components follow.
    // R2: the stub is QUERY-ROUTED (a real 800px viewport matches the
    // narrow query and NOT the compact one) — App consumes `compact`
    // now (the bottom bar), and the old blanket matches:true stub would
    // assert two tiers at once (viewport.ts's own law)
    const mkMql = (matches: boolean) => ({ matches, addEventListener: vi.fn(), removeEventListener: vi.fn() })
    const compactMql = mkMql(false)
    const narrowMql = mkMql(true)
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => (query.includes('max-width: 640px)') ? compactMql : narrowMql)),
    )
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    // normalize the pref (the module-level cache leaks collapsed from
    // earlier tests): expand it, so the MINI state below can only come
    // from the breakpoint — the exact contract under test
    const toggle = w.find('[data-testid="nav-collapse-toggle"]')
    if (toggle.attributes('aria-expanded') === 'false') {
      await toggle.trigger('click')
      await flushPromises()
    }
    expect(toggle.attributes('aria-expanded')).toBe('true') // pref: expanded
    // the rail is mini WITHOUT any pref flip (the breakpoint owns it)
    expect(w.find('.sidenav').classes()).toContain('mini')
    expect(w.find('.shell').classes()).toContain('mini-nav')
    // the components followed: DOT form in the icon slot, no chip
    expect(w.findAll('[data-testid="nav-badge-dot"]').length).toBe(3)
    expect(w.findAll('[data-testid="nav-badge-chip"]').length).toBe(0)
    // the info row is the button form (never the expanded inline text)
    expect(w.find('[data-testid="nav-info-btn"]').exists()).toBe(true)
    expect(w.find('[data-testid="nav-info-text"]').exists()).toBe(false)
    // NARROW, not compact: no bottom bar (that is the ≤640 law, R2)
    expect(w.find('[data-testid="bottom-bar"]').exists()).toBe(false)
    // and the media query is wired to re-evaluate on resize
    expect(narrowMql.addEventListener).toHaveBeenCalledWith('change', expect.any(Function))
    w.unmount()
  })
  it('compact: the BOTTOM BAR carries the badge grammar — dots on the tab icons, the meaning in the aria-label (R2, D1)', async () => {
    // the compact tier: the same badge law on the fourth rail trigger —
    // the bottom tab bar. Dots ride the tab icons (the mini grammar),
    // the link's aria-label carries the full sense
    const mk = (matches: boolean) => ({ matches, addEventListener: vi.fn(), removeEventListener: vi.fn() })
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => (query.includes('max-width: 640px)') ? mk(true) : mk(false))),
    )
    // mount on a NON-visiting surface (milestones stamps nothing —
    // VISIT_SECTIONS clears testruns/cases only), so the Test runs
    // badge survives to ride the tab
    routeState.name = 'milestones'
    routeState.fullPath = '/projects/demo/milestones'
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    const bar = w.find('[data-testid="bottom-bar"]')
    expect(bar.exists()).toBe(true)
    const runs = bar.findAll('.bar-tab').find((t) => t.text().includes('Test runs'))
    expect(runs?.attributes('aria-label')).toBe('Test runs 3: 3 new test runs')
    expect(runs?.find('[data-testid="nav-badge-dot"]').exists()).toBe(true)
    // the mounted surface's own tab carries the active grammar — under
    // the five-item rule (B0R2-01, fix-nav-selectors) Milestones lives
    // in the More sheet, so the page's one highlighted TAB is More
    // (the same tint pill + aria-current; the sheet's row carries it
    // too while open)
    const active = bar.find('.bar-tab.active')
    expect(active.text()).toContain('More')
    expect(active.attributes('aria-current')).toBe('page')
    w.unmount()
  })
})

// THE RAIL NAMES THE PROJECT ITS ENTRIES OPEN (refine-shell-and-tables
// R1, R3, R4): on a page without a project in its address
describe("the rail's project line (refine-shell-and-tables)", () => {
  /** the listing this cell serves; 'unread' never answers */
  function listing(projects: { id: string; name: string }[] | 'unread') {
    const base = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: unknown) =>
      path === '/api/v1/projects'
        ? projects === 'unread'
          ? new Promise(() => {})
          : Promise.resolve({ data: projects.map((p) => ({ createdAt: 1, testruns: 1, ...p })) })
        : base(path, opts),
    )
  }
  const DEMO = { id: 'demo', name: 'Demo project' }
  const OTHER = { id: 'other', name: 'Other project' }

  async function mounted(name: string | undefined, query: Record<string, unknown> = {}) {
    routeState.name = name as string
    routeState.params = {}
    routeState.query = query
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    // normalize the rail's pref (module-level, leaks across cells)
    const toggle = w.find('[data-testid="nav-collapse-toggle"]')
    if (toggle.attributes('aria-expanded') === 'false') {
      await toggle.trigger('click')
      await flushPromises()
    }
    return w
  }
  const line = (w: ReturnType<typeof mount>) => w.find('[data-testid="rail-project"]')
  const entry = (w: ReturnType<typeof mount>, label: string) =>
    w.findAll('ul li .nav-item').find((it) => it.find('.nav-label').text() === label)!

  afterEach(() => {
    routeState.params = { project: 'demo' }
    routeState.query = {}
  })

  it('names it once, above the five entries, on the list and in their titles; the names stay', async () => {
    listing([DEMO, OTHER])
    const w = await mounted('storage')
    expect(line(w).text()).toBe('Demo project')
    expect(line(w).attributes('title')).toBe('Demo project')
    // text, outside the list and before it
    expect(line(w).element.tagName).toBe('P')
    expect(line(w).element.nextElementSibling).toBe(w.find('ul.nav-main').element)
    expect(w.find('ul.nav-main').attributes('aria-label')).toBe('Demo project')
    expect(entry(w, 'Test runs').attributes('title')).toBe('Test runs · Demo project, 3 new test runs')
    expect(entry(w, 'Test runs').attributes('aria-label')).toBe('Test runs 3: 3 new test runs')
    expect(entry(w, 'Milestones').attributes('title')).toBe('Milestones · Demo project')
    expect(entry(w, 'Milestones').attributes('aria-label')).toBe('Milestones')
    // the tail's entries open no project
    for (const label of ['Storage', 'Preferences', 'Settings']) {
      expect(entry(w, label).attributes('title')).toBe(label)
    }
    // the collapsed rail: no line, the list keeps its name
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    expect(line(w).exists()).toBe(false)
    expect(w.find('ul.nav-main').attributes('aria-label')).toBe('Demo project')
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    w.unmount()
  })

  it("a project's own page adds no line, no list name and no name in a title", async () => {
    listing([DEMO])
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    expect(line(w).exists()).toBe(false)
    expect(w.find('ul.nav-main').attributes('aria-label')).toBeUndefined()
    expect(entry(w, 'Milestones').attributes('title')).toBe('Milestones')
    w.unmount()
  })

  it('holds the line empty while the listing is unread', async () => {
    listing('unread')
    const w = await mounted('storage')
    expect(line(w).exists()).toBe(true)
    expect(line(w).text()).toBe('')
    expect(line(w).attributes('title')).toBeUndefined()
    expect(w.find('ul.nav-main').attributes('aria-label')).toBeUndefined()
    w.unmount()
  })

  it('draws no line when there is no project', async () => {
    listing([])
    localStorage.clear()
    const w = await mounted('storage')
    expect(line(w).exists()).toBe(false)
    expect(w.find('ul.nav-main').attributes('aria-label')).toBeUndefined()
    w.unmount()
  })

  it('never shows a raw id: an unlisted ?project= keeps the line empty', async () => {
    listing([DEMO])
    const w = await mounted('settings', { project: 'ghost' })
    expect(line(w).text()).toBe('')
    expect(line(w).attributes('title')).toBeUndefined()
    expect(w.find('ul.nav-main').attributes('aria-label')).toBeUndefined()
    expect(entry(w, 'Milestones').attributes('title')).toBe('Milestones')
    w.unmount()
  })

  it("names Settings' own ?project= before the remembered one", async () => {
    listing([DEMO, OTHER])
    usePrefsStore().setLastProject('demo')
    const w = await mounted('settings', { project: 'other' })
    expect(line(w).text()).toBe('Other project')
    w.unmount()
  })

  it('a remembered project the listing no longer has gives way to the first listed', async () => {
    listing([OTHER, DEMO])
    usePrefsStore().setLastProject('gone')
    const w = await mounted('storage')
    expect(line(w).text()).toBe('Other project')
    w.unmount()
  })

  // a reader never settles on these: before the first navigation the
  // address is not read yet, and a resolver hands on to another one
  it.each([undefined, 'landing', 'project-space-redirect', 'report-legacy'])(
    'draws no line while the route is %s',
    async (name) => {
      listing([DEMO])
      const w = await mounted(name)
      expect(line(w).exists()).toBe(false)
      expect(entry(w, 'Milestones').attributes('title')).toBe('Milestones')
      w.unmount()
    },
  )
})

// where the chip rides (fix round: AFTER the label at the row's end,
// never inside .nav-icon — the row read [icon][3] label; the owner
// round 2026-11-09 re-anchored the row RIGHT: [label][chip][icon]; the
// owner round 2026-11-10 re-anchored it icon-first reading LEFT:
// [icon][label][chip] — the chip still rides at the label's side)
describe('badge chip placement', () => {
  it('expanded rows read [icon] [label] [chip] (owner round 2026-11-10: reading from the left, chip beside the label)', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    // normalize the pref (the module-level cache leaks collapsed from
    // earlier tests in this file): the chip is the EXPANDED form
    const toggle = w.find('[data-testid="nav-collapse-toggle"]')
    if (toggle.attributes('aria-expanded') === 'false') {
      await toggle.trigger('click')
      await flushPromises()
    }
    const runs = w.findAll('ul li .nav-item').find((it) => it.text().includes('Test runs'))
    const row = runs?.element as HTMLElement
    // fix-defect-icon-system §2c: the chips (1..2) ride inside ONE
    // 4px-gap cluster at the label's side
    const slots = [...row.children].map((c) => c.className.split(' ')[0])
    expect(slots).toEqual(['nav-icon', 'nav-label', 'nav-badges'])
    expect(runs?.find('.nav-badges [data-testid="nav-badge-chip"]').exists()).toBe(true)
    // the icon slot holds NO chip in expanded form (the dot does not
    // render at all — badges.badgeFor is truthy, mini false)
    expect(runs?.find('.nav-icon [data-testid="nav-badge-chip"]').exists()).toBe(false)
    expect(runs?.find('.nav-icon [data-testid="nav-badge-dot"]').exists()).toBe(false)
    w.unmount()
  })
})

/** THE AUDIT PIN (add-frontend-audit task 4 — the standing suite's
 *  unit tier): the run's Defects tab TWO-NUMBER BADGE, LANDED by
 *  fix-mobile-parity-2 (the owner's report 3: "show both numbers
 *  .. (similiar to navigation)"). The nav-badge grammar on a tab —
 *  pinned on the strip directly (the presentational law) plus the
 *  view's page.total feeds (the data law). */
const REPORT_SRC = readFileSync(join(import.meta.dirname, '..', 'src', 'views', 'TestRunReportView.vue'), 'utf8')

describe("the run's Defects tab two-number badge (fix-mobile-parity-2, pinned by add-frontend-audit T4)", () => {
  it('lanes render TWO tone-coded stadiums with glyphs and FULL figures; the visible text names the tab (WCAG 2.5.3)', () => {
    const w = mount(PaneTabStrip, {
      props: {
        tabs: [
          { key: 'overview', label: 'Overview' },
          { key: 'defects', label: 'Defects', lanes: { defects: 2, suggestions: 345 } },
        ],
        modelValue: 'overview',
        label: 'Report sections',
        idPrefix: 'pane-tab',
      },
    })
    const lanes = w.find('[data-testid="pane-tab-defects-lanes"]')
    expect(lanes.exists(), 'the lanes cluster renders when either lane is present').toBe(true)
    // audit S-C8 (fix-audit-cluster-1): the chips are PART of the
    // name — an aria-label sentence can never contain the unspaced
    // visible concatenation, so the label died and the visible text
    // names the tab (label-content-name-mismatch, axe-verified)
    expect(lanes.attributes('aria-hidden')).toBeUndefined()
    const chips = lanes.findAll('.rp-tab-lane')
    expect(chips.length).toBe(2) // defects first, then suggestions
    expect(chips[0].classes()).toContain('defects')
    expect(chips[0].text()).toContain('2')
    expect(chips[0].text()).toContain('defects')
    expect(chips[0].find('.rp-tab-lane-glyph').exists()).toBe(true)
    expect(chips[1].classes()).toContain('suggestions')
    // FULL figure — the rail's 99+ cap is a 56px-rail answer, NEVER
    // this surface (the regression under test)
    // the sr-only words ride the accessible name (the cluster review's fix):
    // the visible number plus the meaning, never the bare unspaced pair
    expect(chips[1].text()).toContain('345')
    expect(chips[1].text()).toContain('open suggestions')
    expect(chips[1].find('.rp-tab-lane-glyph').exists()).toBe(true)
    // the grammar law (S-C8): NO aria-label — the tab's accessible
    // name IS its visible content, both numbers riding in it
    const tab = w.find('[data-testid="pane-tab-defects"]')
    expect(tab.attributes('aria-label')).toBeUndefined()
    expect(tab.text()).toContain('Defects')
    expect(tab.text()).toContain('defects')
    expect(tab.text()).toContain('open suggestions')
    w.unmount()
  })

  it('both lanes empty or absent: no lanes cluster; a plain count never grows one (the yield)', () => {
    const w = mount(PaneTabStrip, {
      props: {
        tabs: [
          { key: 'overview', label: 'Overview' },
          { key: 'defects', label: 'Defects', lanes: { defects: 0, suggestions: 0 } },
          { key: 'history', label: 'History', count: 7 },
        ],
        modelValue: 'overview',
        label: 'Report sections',
        idPrefix: 'pane-tab',
      },
    })
    expect(w.find('[data-testid="pane-tab-defects-lanes"]').exists()).toBe(false)
    expect(w.find('[data-testid="pane-tab-history-lanes"]').exists()).toBe(false)
    w.unmount()
  })

  it('the view feeds BOTH figures from the feeds\' page.total (never capped row lengths)', () => {
    // the defects feed's total (TestRunReportView's defectsTotal)
    expect(REPORT_SRC).toMatch(/defectsTotal\.value = res\.page\?\.total \?\? res\.data\.length/)
    // the suggestions queue feed's total (runSuggestionsTotal)
    expect(REPORT_SRC).toMatch(/runSuggestionsTotal\.value = env\.page\?\.total \?\? runSuggestions\.value\.length/)
    // and the lanes prop is built from exactly those two refs
    expect(REPORT_SRC).toMatch(/\{ defects: defectsTotal\.value, suggestions: runSuggestionsTotal\.value \}/)
  })
})
