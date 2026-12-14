/**
 * Primitive component tests (openspec add-ui-nav → add-ui-refactor,
 * relabel + view toggle add-report-refinements item 1):
 * - TorCounterBar renders segments in the severity order (failed first,
 *   worst-never-buried — fix-status-styles) with every count on a
 *   filled capsule; screen-reader order equals visual order and zero
 *   counters drop;
 * - TorStatusLabel falls back to the raw status string when the vocabulary
 *   does not know it (ingested reports can carry anything);
 * - DashboardView (the promoted Projects overview) lists projects with
 *   health, never auto-redirects (it is a nav destination), and offers
 *   the cards/list toggle (localStorage, default cards);
 * - the nav contract: Projects · Dashboards · Test runs · Test cases ·
 *   Defects, no Reports entry — the viewer opens from test runs only.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import DashboardView from '@/views/DashboardView.vue'
import { usePrefsStore } from '@/stores/prefs'
import { NAV_ITEMS, FIRST_SECTION, sectionRouteOf } from '@/lib/nav'
import { routes } from '@/router/routes'
import type { ProjectItem } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

// vue-router PARTIAL mock for ProjectsView — useRoute/useRouter are
// stubbed (the landing only needs route params + a replace/push spy);
// everything else (createRouter, createMemoryHistory, …) passes through
// so the nav-contract test can drive a REAL router from the same module
const { routerMock } = vi.hoisted(() => ({ routerMock: { replace: vi.fn(), push: vi.fn() } }))
vi.mock('vue-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-router')>()
  return {
    ...actual,
    useRoute: () => ({ params: {}, query: {} }),
    useRouter: () => routerMock,
  }
})

beforeEach(() => {
  apiMock.mockReset()
  // the prefs bucket (the registered projects_view pref's home) and every
  // legacy key: a fresh device for every test
  localStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('TorCounterBar order', () => {
  it('renders the chips in the severity order (total first, then failed→unknown, worst first)', () => {
    const wrapper = mount(TorCounterBar, {
      props: {
        counts: { passed: 2, failed: 1, broken: 1, skipped: 0, unknown: 3, total: 7, flaky: 0 },
      },
    })
    const pills = wrapper.findAll('.pill')
    // total leads in the neutral capsule, zero counters drop
    expect(pills.map((p) => classes(p))).toEqual(['total', 'failed', 'broken', 'passed', 'unknown'])
    expect(wrapper.text()).not.toContain('skipped')
    // the section's honest name rides the role=img summary
    expect(wrapper.attributes('aria-label')).toContain('Run totals:')
    expect(wrapper.attributes('aria-label')).toContain('2 passed')
    expect(wrapper.attributes('aria-label')).toContain('7 total')
    wrapper.unmount()
  })

  it('an all-zero counter renders the empty state, not an empty chip row', () => {
    const wrapper = mount(TorCounterBar, {
      props: { counts: { passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0 } },
    })
    expect(wrapper.find('.none').exists()).toBe(true)
    expect(wrapper.findAll('.pill')).toHaveLength(0)
    wrapper.unmount()
  })
})

function classes(el: { classes: () => string[] }): string {
  // 'pill failed glyph' / 'pill total' → the status class
  return el.classes().find((c) => c !== 'pill' && c !== 'glyph') ?? ''
}

describe('TorStatusLabel fallback', () => {
  it('a known status renders the vocabulary label', () => {
    const wrapper = mount(TorStatusLabel, { props: { status: 'failed' } })
    expect(wrapper.text()).toContain('failed')
    expect(wrapper.find('[data-status="failed"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('an unknown status falls back to the raw string, never a blank label', () => {
    const wrapper = mount(TorStatusLabel, { props: { status: 'interrupted' } })
    expect(wrapper.text()).toContain('interrupted')
    expect(wrapper.find('[data-status="interrupted"]').exists()).toBe(true)
    wrapper.unmount()
  })

  // fix-honest-verdicts (audit C1): the derived no-results verdict has
  // its OWN word — not the raw hyphenated wire value, not a fallback.
  it('the no-results verdict renders the spaced word on its neutral class', () => {
    const wrapper = mount(TorStatusLabel, { props: { status: 'no-results' } })
    expect(wrapper.text()).toBe('no results')
    expect(wrapper.find('[data-status="no-results"]').exists()).toBe(true)
    wrapper.unmount()
  })
})

describe('DashboardView (promoted projects overview)', () => {
  const replace = routerMock.replace
  const push = routerMock.push

  async function mountLanding(items: ProjectItem[]) {
    const pinia = createPinia()
    setActivePinia(pinia)
    apiMock.mockImplementation((path: string) => {
      if (path === '/api/v1/projects') return Promise.resolve({ data: items })
      if (path.includes('/testruns')) return Promise.resolve({ data: [] })
      return Promise.reject(new Error(`unmocked ${path}`))
    })
    // the prefs engine (add-settings-redesign R1): the `projects_view` pref
    // is a registered key of the prefs STORE, so a fresh mount re-boots the
    // engine from the device's bucket (the legacy localStorage key was
    // migrated once and is written by nobody)
    usePrefsStore().reboot()
    const wrapper = mount(DashboardView, { global: { plugins: [pinia], stubs: { RouterLink: true } } })
    await flushPromises()
    return wrapper
  }

  const proj = (id: string): ProjectItem => ({
    id,
    name: id,
    createdAt: 0,
    testruns: 1,
    lastTestRunAt: 1,
  })

  it('is a destination, not a stopover: a single-project server stays on the Projects landing', async () => {
    const wrapper = await mountLanding([proj('solo')])
    expect(replace).not.toHaveBeenCalled()
    expect(push).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('solo')
    wrapper.unmount()
  })

  // row 139's old body read the legacy `tor-projects-view` localStorage key
  // and clicked the card itself; the pref is the prefs store's registered
  // `projects_view` (add-settings-redesign R1) and, on the List anatomy
  // (add-ui-page-anatomy task 3.C), the card is a TorListRow whose LINK is
  // the row: both read through their own homes.
  it('item 1: CARDS by default — a card per project; the toggle swaps to the list table and persists (the projects_view pref)', async () => {
    const wrapper = await mountLanding([proj('alpha'), proj('beta')])
    // default view: cards, no table
    expect(wrapper.find('[data-testid="projects-cards"]').exists()).toBe(true)
    expect(wrapper.find('.pcard').exists()).toBe(true)
    expect(wrapper.find('.tablewrap').exists()).toBe(false)
    // a card IS the link to the project's opening section (the row is the
    // link: its RouterLink carries the route)
    const link = wrapper.findAllComponents({ name: 'RouterLink' })[0]
    expect(link).toBeTruthy()
    expect(link!.props('to')).toEqual({ name: FIRST_SECTION, params: { spaceId: 'general', project: 'alpha' } })
    // the toggle swaps to the list table
    await wrapper.find('[data-testid="projects-view-list"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('.tablewrap').exists()).toBe(true)
    expect(wrapper.find('[data-testid="projects-cards"]').exists()).toBe(false)
    // the choice is the prefs store's registered key (read through the mount's own Pinia)
    const pinia = wrapper.vm.$.appContext.config.globalProperties.$pinia as never
    expect(usePrefsStore(pinia).get('projects_view')).toBe('list')
    // the row navigation keeps working in list view
    push.mockClear()
    const row = wrapper.find('tbody tr')
    await row.trigger('click')
    expect(push).toHaveBeenCalledWith({ name: FIRST_SECTION, params: { spaceId: 'general', project: 'alpha' } })
    // the choice reloads: a fresh mount (re-booted from the bucket) starts on the stored view
    wrapper.unmount()
    const second = await mountLanding([proj('alpha'), proj('beta')])
    expect(second.find('.tablewrap').exists()).toBe(true)
    second.unmount()
  })

  it('project cards and rows navigate to the opening section (FIRST_SECTION): the card through its link, the row through its click', async () => {
    replace.mockClear()
    push.mockClear()
    const wrapper = await mountLanding([proj('alpha'), proj('beta')])
    // the card: the row is the link (TorListRow's href)
    const link = wrapper.findAllComponents({ name: 'RouterLink' })[0]
    expect(link!.props('to')).toEqual({ name: FIRST_SECTION, params: { spaceId: 'general', project: 'alpha' } })
    // the list row: the click opens
    await wrapper.find('[data-testid="projects-view-list"]').trigger('click')
    await flushPromises()
    await wrapper.find('tbody tr').trigger('click')
    expect(push).toHaveBeenCalledWith({ name: FIRST_SECTION, params: { spaceId: 'general', project: 'alpha' } })
    wrapper.unmount()
  })
})

describe('nav contract (add-ui-refactor spine; add-dashboard-refactoring §1.1)', () => {
  it('Dashboards leads, Projects is GONE from the menu (navbar-only), Test runs carries the play icon, Milestones is in (M10), Reports is gone', () => {
    expect(NAV_ITEMS.map((i) => i.label)).toEqual([
      'Dashboards',
      'Test runs',
      'Test cases',
      'Defects',
      'Milestones',
      'Storage',
  ])
    expect(NAV_ITEMS[0]).toMatchObject({ name: 'dashboards' })
    // Projects is reachable from the navbar only (breadcrumb root + the
    // switcher footer), never a nav item
    expect(NAV_ITEMS.some((i) => i.name === 'dashboard')).toBe(false)
    expect(NAV_ITEMS.find((i) => i.name === 'testruns')?.icon).toBe('play')
    // Milestones joins the rail (fix-one-shell, the audit's M10): the
    // page existed with no nav entry; a project-scoped section like its
    // siblings, Lucide milestone glyph (allureIcons has no such concept)
    expect(NAV_ITEMS.find((i) => i.name === 'milestones')).toMatchObject({ icon: 'milestone' })
    expect(NAV_ITEMS.find((i) => i.name === 'milestones')?.global).toBeUndefined()
    // storage analytics is org-plane + admin-scoped (add-storage-analytics-
    // retention): global, never project-scoped
    expect(NAV_ITEMS.find((i) => i.name === 'storage')).toMatchObject({ global: true, icon: 'database' })
    // Reports is not a destination: the viewer opens from test runs only
    expect(NAV_ITEMS.some((i) => i.label === 'Reports')).toBe(false)
    expect(NAV_ITEMS.some((i) => i.label === 'Live')).toBe(false)
    // every item carries a router route name (hrefs are built via
    // router.resolve — see the real-router test below)
    for (const item of NAV_ITEMS) {
      expect(item.name).toBeTruthy()
    }
  })

  it('project switches land on the opening section (§1.2): dashboards, not Test runs', () => {
    expect(FIRST_SECTION).toBe('dashboards')
  })
})

describe('nav targets resolve through the REAL router (the hollow-contract hole)', () => {
  // App.vue builds nav hrefs with router.resolve({name, params}) — the
  // router's own truth. This test drives the SAME route table through a
  // real router and navigates by URL: a route NAME that does not match a
  // URL SEGMENT lands on the catch-all NotFound. The previous contract
  // only asserted item.name was truthy — exactly the hole that shipped
  // 'Test cases' → /projects/p/cases → NotFound.
  it('every live NAV_ITEM resolves to its NAMED route, never the catch-all', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects')
    await router.isReady()
    for (const item of NAV_ITEMS) {
      const target = item.global
        ? router.resolve({ name: item.name })
        : router.resolve({ name: item.name, params: { spaceId: 'general', project: 'p1' } })
      await router.push(target.href)
      expect(router.currentRoute.value.name).toBe(item.name)
      expect(router.currentRoute.value.name).not.toBe('not-found')
    }
  })

  it('every detail route is reachable and maps to its section for project switches', () => {
    // detail → section list: switching projects must DROP the entity id
    // (the old testrunId/caseId is not the new project's).
    // testrun-detail is RETIRED (report-ux-refinements 2.3) — the report
    // route is the run's one surface and carries the mapping now
    expect(sectionRouteOf('testrun-report')).toBe('testruns')
    expect(sectionRouteOf('case-detail')).toBe('cases')
    // section routes pass through unchanged
    for (const name of ['dashboard', 'cases', 'testruns', 'defects']) {
      expect(sectionRouteOf(name)).toBe(name)
    }
  })

  it('Reports has no route: the old path is not a destination (alpha — no redirects)', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects')
    await router.isReady()
    await router.push('/spaces/general/projects/p1/reports')
    expect(router.currentRoute.value.name).toBe('not-found')
  })
})

describe('trailing-slash tolerance (add-report-v3 C7 — the trailing-slash 404 ruling)', () => {
  // The C7 audit verified LIVE (journey + demo servers, a real browser)
  // that every user-facing URL renders with a trailing slash — the
  // server cleans the path before the shell allowlist (routes_ui.go)
  // and vue-router's default non-strict matching tolerates the slash.
  // This rail pins the ROUTER half of that contract so it can never
  // quietly regress: no SPA route may resolve its trailing-slash form
  // onto the catch-all 404.
  it('every route resolves its trailing-slash form to the SAME named route, never the catch-all', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects')
    await router.isReady()
    const sample: Record<string, string> = { project: 'p1' }
    const resolveName = async (p: string) => {
      await router.push(p)
      return String(router.currentRoute.value.name)
    }
    for (const r of routes) {
      // the catch-all has no twin; the root record is a nameless redirect
      if (!r.name || r.path.includes(':pathMatch')) continue
      const concrete = r.path
        .split('/')
        .map((seg) =>
          seg.startsWith(':') ? (sample[seg.slice(1).replace(/\(.*\)/, '')] ?? 'x1') : seg,
        )
        .join('/')
      const noSlash = await resolveName(concrete)
      const withSlash = await resolveName(`${concrete}/`)
      expect(withSlash, r.path).toBe(noSlash)
      expect(withSlash, r.path).not.toBe('not-found')
    }
  })
})
