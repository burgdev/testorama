/**
 * shellNavOverhaul spec (owner: add-ux-overhaul lane A): the shell's
 * nav/crumb wiring over the three audit findings —
 *
 *   blocker #1  Settings opens the CURRENT project: every entry point
 *               (the rail's Settings item, the user menu, the keyed and
 *               anonymous identity chips) carries ?project=, resolved as
 *               route :project → testorama.lastProject → first known.
 *   blocker #4  the project switcher survives the spaces overview
 *               (/spaces/:spaceId opens the new project at its landing
 *               section) and the direct compare (compare-results maps
 *               to the testruns list, never a param-less compare page).
 *   major #7    the nav highlight derives from DETAIL_SECTIONS
 *               (defect-detail, defect-compare, case-metrics and
 *               compare-results keep their section highlight + crumb
 *               leaf) and, since fix-one-shell (M4), the shell trail
 *               renders on EVERY app route (the split views no longer
 *               own a second in-pane trail).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'
import { waitForFact } from './helpers/stableFact'
import { useAuthStore } from '@/stores/auth'
import { usePrefsStore } from '@/stores/prefs'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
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
  params: { spaceId: 'general', project: 'demo' },
  query: {},
  fullPath: '/spaces/general/projects/demo/testruns',
  meta: {},
}
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({
    push: pushMock,
    replace: vi.fn(),
    // query-aware hrefs: the Settings nav item's ?project= rides the
    // resolved href (the contract under test)
    resolve: (r: { name?: string; query?: Record<string, string> }) => ({
      href: `/${r.name ?? ''}${r.query ? `?${new URLSearchParams(r.query).toString()}` : ''}`,
    }),
  }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default

/** the router-link stub: nav `to` targets are already resolved HREF
 *  strings (navTarget), so the anchor carries a real href attribute */
const RouterLinkStub = {
  props: ['to'],
  template: '<a :href="typeof to === \'string\' ? to : \'\'" :data-to="JSON.stringify(to)"><slot /></a>',
}

/** who /api/v1/me answers as (per case); 'signed-out' = /me 401 */
let meKind: 'anonymous' | 'principal' | 'user' | 'signed-out' = 'anonymous'
/** the projects listing (per case) */
let projectRows: Array<{ id: string; name: string; createdAt: number; testruns: number }> = [
  { id: 'demo', name: 'Project demo', createdAt: 1, testruns: 3 },
]

function setRoute(name: string, params: Record<string, string> = { project: 'demo' }) {
  routeState.name = name
  routeState.params = params
  routeState.fullPath = `/spaces/general/projects/${params.project ?? ''}/${name}`
}

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  sessionStorage.clear()
  pushMock.mockReset()
  meKind = 'anonymous'
  projectRows = [{ id: 'demo', name: 'Project demo', createdAt: 1, testruns: 3 }]
  apiMock.mockImplementation((path: string) => {
    if (path.includes('label-kinds')) return Promise.resolve({ data: [] })
    if (path.startsWith('/api/v1/projects') && !path.includes('/test')) return Promise.resolve({ data: projectRows })
    if (path === '/api/v1/me') {
      if (meKind === 'signed-out') return Promise.reject(Object.assign(new Error('Unauthorized'), { status: 401 }))
      if (meKind === 'principal') return Promise.resolve({ data: { kind: 'key', id: 'k1', name: 'ci-bot', scopes: ['*'] } })
      if (meKind === 'user') return Promise.resolve({ data: { kind: 'user', user: { login: 'tobias', display_name: 'Tobias Q' } } })
      return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    }
    if (path === '/api/v1/me/nav-badges') return Promise.resolve({ data: { new_testruns: 0, new_testcases: 0, open_defects: 0, storage: null } })
    if (path === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountApp() {
  const w = mount(App, { attachTo: document.body, global: { components: { RouterLink: RouterLinkStub } } })
  await flushPromises()
  await flushPromises()
  return w
}

/** the rail's settings item href */
const settingsHref = (w: Awaited<ReturnType<typeof mountApp>>) =>
  w.find('[data-testid="nav-tail"] a[href^="/settings"]')

// ── blocker #1: Settings opens the CURRENT project ────────────────────────────

describe('blocker #1 — every Settings entry point carries the current project', () => {
  it('the rail Settings href carries ?project= of the route project', async () => {
    setRoute('testruns', { project: 'demo' })
    const w = await mountApp()
    const href = settingsHref(w)
    expect(href.exists()).toBe(true)
    expect(href.attributes('href')).toBe('/settings?project=demo')
    w.unmount()
  })

  it('no route project: the remembered (known) LAST project rides the href', async () => {
    setRoute('space', { spaceId: 's1' })
    // the memory must be a KNOWN project (a stale one is skipped, below)
    projectRows = [
      { id: 'demo', name: 'Project demo', createdAt: 1, testruns: 3 },
      { id: 'beta', name: 'Beta', createdAt: 2, testruns: 0 },
    ]
    // the memory is the prefs store's device-bucket record (R1, since
    // 01082288: App.vue:268 reads prefsStore.lastProject; the legacy
    // testorama.lastProject key was migrated once at the module's boot
    // and is never read again), written the way App.vue writes it on
    // every project entry
    usePrefsStore().setLastProject('beta')
    const w = await mountApp()
    await waitForFact('the Settings href carries the remembered project', () =>
      expect(settingsHref(w).attributes('href')).toBe('/settings?project=beta'))
    w.unmount()
    // and without a memory (the record gone from the device bucket), the
    // first known project (never a bare push): a fresh store re-points
    // the engine at the prepared world through reboot (prefs.ts)
    setActivePinia(createPinia())
    localStorage.removeItem('testorama.prefs.v1:device')
    usePrefsStore().reboot()
    projectRows = [
      { id: 'alpha', name: 'Alpha', createdAt: 1, testruns: 0 },
      { id: 'beta', name: 'Beta', createdAt: 2, testruns: 0 },
    ]
    // a fresh store: the first mount already loaded (and cached) its list
    const w2 = await mountApp()
    await waitForFact('the Settings href carries the first known project', () =>
      expect(settingsHref(w2).attributes('href')).toBe('/settings?project=alpha'))
    w2.unmount()
  })

  it('a STALE last project (deleted / revoked) is skipped once the listing loaded: the first known project rides instead', async () => {
    setRoute('space', { spaceId: 's1' })
    localStorage.setItem('testorama.lastProject', 'gone')
    projectRows = [{ id: 'alpha', name: 'Alpha', createdAt: 1, testruns: 0 }]
    const w = await mountApp()
    expect(settingsHref(w).attributes('href')).toBe('/settings?project=alpha')
    await w.find('[data-testid="user-chip"]').trigger('click')
    expect(pushMock).toHaveBeenCalledWith({ name: 'settings', query: { project: 'alpha' } })
    w.unmount()
  })

  it('the anonymous identity chip opens Settings WITH the project query', async () => {
    meKind = 'anonymous'
    const w = await mountApp()
    await w.find('[data-testid="user-chip"]').trigger('click')
    expect(pushMock).toHaveBeenCalledWith({ name: 'settings', query: { project: 'demo' } })
    w.unmount()
  })

  it('the keyed identity chip opens Settings WITH the project query', async () => {
    meKind = 'principal'
    const w = await mountApp()
    await w.find('[data-testid="user-chip"]').trigger('click')
    expect(pushMock).toHaveBeenCalledWith({ name: 'settings', query: { project: 'demo' } })
    w.unmount()
  })

  it('the user menu Settings item opens Settings WITH the project query', async () => {
    meKind = 'user'
    // the item exists only with a settings write capability: a global admin
    const base = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string) =>
      path === '/api/v1/me'
        ? Promise.resolve({ data: { user: { login: 'tobias', display_name: 'Tobias Q' }, global_admin: true } })
        : base(path))
    const w = await mountApp()
    await w.find('[data-testid="identity-chip"]').trigger('click')
    const settings = () =>
      Array.from(document.querySelectorAll<HTMLElement>('[role="menu"] [role="menuitem"]')).find((e) => e.textContent?.trim() === 'Settings')
    await waitForFact('the open menu carries the Settings item', () => expect(settings()).toBeDefined())
    settings()!.click()
    await flushPromises()
    expect(pushMock).toHaveBeenCalledWith({ name: 'settings', query: { project: 'demo' } })
    w.unmount()
  })
})

// ── blocker #4 + M10 (fix-one-shell): the project switcher lands on
// legal section lists, and it exists ONLY in project scope ──────────

describe('blocker #4 — the project switch works on every surface', () => {
  const findSwitcher = (w: Awaited<ReturnType<typeof mountApp>>) =>
    w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'project-switcher')

  async function switchTo(id: string) {
    pushMock.mockReset()
    const w = await mountApp()
    const sel = findSwitcher(w)
    expect(sel).toBeTruthy()
    sel!.vm.$emit('update:value', id)
    await flushPromises()
    w.unmount()
    return pushMock.mock.calls.at(-1)?.[0]
  }

  it('on /spaces/:spaceId there is NO project select at all (M10: global pages carry no fake placeholder — the rail and the project cards are the way in)', async () => {
    setRoute('space', { spaceId: 's1' })
    const w = await mountApp()
    expect(findSwitcher(w)).toBeUndefined()
    w.unmount()
  })

  it('on compare-results the switch lands on the testruns list (never an empty compare page)', async () => {
    setRoute('compare-results', { project: 'demo' })
    const push = await switchTo('beta')
    expect(push).toEqual({ name: 'testruns', params: { spaceId: 'general', project: 'beta' }, query: {} })
  })

  it('detail views keep mapping to their section: case-metrics, board', async () => {
    setRoute('case-metrics', { project: 'demo', caseId: 'c1' })
    expect((await switchTo('beta'))?.name).toBe('cases')
    setRoute('board', { project: 'demo', dashboardId: 'b1' })
    expect((await switchTo('beta'))?.name).toBe('dashboards')
  })

  it('project-scoped sections keep their scope (milestones); global pages have NO select (M10), so nothing to scope', async () => {
    setRoute('milestones', { project: 'demo' })
    expect((await switchTo('beta'))?.name).toBe('milestones')
    for (const name of ['settings', 'not-found']) {
      setRoute(name, {})
      const w = await mountApp()
      expect(findSwitcher(w)).toBeUndefined()
      w.unmount()
    }
  })
})

// ── the rail's tail: Preferences above Settings (fix-micro-2026-12-04, the
// owner's ruling of 2026-12-03: "on desktop it is not on the left nav
// bar .. (where settings is as well)") ─────────────────────────────────────
//
// The earlier ruling (fix-mobile-prefs-settings) kept the wide rail's
// shape and let desktop discover Preferences through the identity
// menu, which renders for a signed-in user only (nav/IdentityCluster):
// auth=none servers and signed-out visitors had NO desktop entry. The
// tail now carries both personal items on the wide rail too, every
// auth state, Preferences above Settings (the identity menu's own
// order), the row exactly once.

describe("the rail's tail carries Preferences above Settings on the wide rail, every auth state", () => {
  const PERSONAL = ['Preferences', 'Settings']
  /** the wide rail's tail rows, label by label (data-testid="nav-tail") */
  const tailLabels = (w: Awaited<ReturnType<typeof mountApp>>) =>
    w.findAll('[data-testid="nav-tail"] a.nav-item .nav-label').map((l) => l.text())
  const personalRows = (w: Awaited<ReturnType<typeof mountApp>>) =>
    tailLabels(w).filter((l) => PERSONAL.includes(l))

  it('the wide rail lists Preferences ABOVE Settings as a rail link, not identity-menu-only', async () => {
    setRoute('testruns', { project: 'demo' })
    const w = await mountApp()
    expect(personalRows(w)).toEqual(['Preferences', 'Settings'])
    // a real link to the preferences home (a global page: no ?project=),
    // exactly one row
    const prefs = w.findAll('[data-testid="nav-tail"] a[href="/preferences"]')
    expect(prefs.length).toBe(1)
    expect(prefs[0]?.text()).toContain('Preferences')
    // Settings keeps its project-wired href right below (blocker #1)
    expect(settingsHref(w).attributes('href')).toBe('/settings?project=demo')
    w.unmount()
  })

  it.each(['anonymous', 'signed-out', 'principal', 'user'] as const)(
    'EVERY auth state (%s): the Preferences rail entry is there — the identity menu is a signed-in-only surface',
    async (kind) => {
      meKind = kind
      setRoute('testruns', { project: 'demo' })
      const w = await mountApp()
      // the leg is not vacuous: the store reached the auth state asked
      expect(useAuthStore().status).toBe(kind)
      expect(personalRows(w)).toEqual(['Preferences', 'Settings'])
      w.unmount()
    },
  )
})

// ── the compact tier (Block 0 R2, D1): the bottom bar's tabs ───────────────

describe('the compact tier (Block 0 R2, D1) — the bottom bar tabs land on the same section lists', () => {
  it('the tabs carry the rail hrefs and mark the active section aria-current', async () => {
    const mk = (matches: boolean) => ({ matches, addEventListener: vi.fn(), removeEventListener: vi.fn() })
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => (query.includes('max-width: 640px)') ? mk(true) : mk(false))),
    )
    setRoute('testruns', { project: 'demo' })
    const w = await mountApp()
    const bar = w.find('[data-testid="bottom-bar"]')
    expect(bar.exists()).toBe(true)
    // navTarget's resolved href (the same router.resolve truth the rail
    // reads) rides every tab
    const runs = bar.findAll('a').find((t) => t.text().includes('Test runs'))
    expect(runs?.attributes('href')).toBe('/testruns')
    expect(runs?.attributes('aria-current')).toBe('page')
    // the sections ride the FIVE-ITEM bar (B0R2-01, fix-nav-selectors):
    // four section tabs + More — Milestones opens from the More sheet,
    // so its label never squeezes a tab (the measured “Dashboar…”
    // truncation at 390)
    const text = bar.text()
    for (const label of ['Dashboards', 'Test runs', 'Test cases', 'Defects', 'More']) {
      expect(text).toContain(label)
    }
    expect(text).not.toContain('Milestones')
    w.unmount()
  })
})

// ── major #7: the highlight + the shell trail ─────────────────────────────────

describe('major #7 — nav highlight + crumb section derive from DETAIL_SECTIONS', () => {
  const activeNav = (w: Awaited<ReturnType<typeof mountApp>>) => w.find('a.nav-item.active')
  const sectionLeaf = (w: Awaited<ReturnType<typeof mountApp>>) => w.find('.crumb-section')

  it.each([
    ['defect-compare', { project: 'demo', defectId: 'd1' }, 'Defects'],
    ['case-metrics', { project: 'demo', caseId: 'c1' }, 'Test cases'],
    ['compare-results', { project: 'demo' }, 'Test runs'],
  ] as const)('%s highlights its section and names the crumb leaf', async (name, params, label) => {
    setRoute(name, { ...params })
    const w = await mountApp()
    const active = activeNav(w)
    expect(active.exists()).toBe(true)
    expect(active.text()).toContain(label)
    expect(active.attributes('aria-current')).toBe('page')
    expect(sectionLeaf(w).text()).toBe(label)
    w.unmount()
  })

  it('the report keeps its NAV highlight (the shell trail carries the page now — the pane trail is bare-mount only)', async () => {
    setRoute('testrun-report', { project: 'demo', testrunId: 'r1' })
    const w = await mountApp()
    const active = activeNav(w)
    expect(active.exists()).toBe(true)
    expect(active.text()).toContain('Test runs')
    expect(active.attributes('aria-current')).toBe('page')
    w.unmount()
  })

  it('the defects surfaces keep their NAV highlight too (their pane head owns the crumb - V3-A law)', async () => {
    for (const owner of ['defects', 'defect-detail']) {
      setRoute(owner, { project: 'demo', defectId: 'd1' })
      const w = await mountApp()
      const active = activeNav(w)
      expect(active.exists()).toBe(true)
      expect(active.text()).toContain('Defects')
      expect(active.attributes('aria-current')).toBe('page')
      w.unmount()
    }
  })

  it('the shell trail renders on EVERY app route (ONE SHELL, M4 — the split views no longer own their trail)', async () => {
    setRoute('testruns', { project: 'demo' })
    const w = await mountApp()
    expect(w.find('.crumbs').exists()).toBe(true)
    w.unmount()

    for (const owner of ['testrun-report', 'testrun-compare', 'defects', 'defect-detail']) {
      setRoute(owner, { project: 'demo', testrunId: 'r1', defectId: 'd1' })
      const w2 = await mountApp()
      expect(w2.find('.crumbs').exists()).toBe(true)
      // the topbar itself stays (theme toggle + identity chip)
      expect(w2.find('.topbar').exists()).toBe(true)
      w2.unmount()
    }
  })
})
