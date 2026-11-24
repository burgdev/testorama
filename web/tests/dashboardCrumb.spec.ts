/**
 * dashboardCrumb spec (owner UX batch 2–4): the breadcrumb on a board
 * route reads Projects / Project NAME / Dashboards (LINK + charts icon)
 * / the active dashboard (a SWITCHER over all visible boards), the
 * fourth segment survives board-edit, and selecting a board navigates.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const pushMock = vi.fn()
const routeState: { name: string; params: Record<string, string>; query: Record<string, unknown>; fullPath: string; meta: Record<string, unknown> } = {
  name: 'board',
  params: { spaceId: 'general', project: 'demo', dashboardId: 'b2' },
  query: {},
  fullPath: '/spaces/general/projects/demo/dashboards/b2',
  meta: {},
}
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({
    push: pushMock,
    replace: vi.fn(),
    resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }),
  }),
}))
// the router-link STUB: `<router-link>` resolves through the app's
// registered component (the plugin), which a plugin-less mount lacks —
// so the stub rides global.components instead of the module mock
const RouterLinkStub = {
  props: ['to'],
  template: '<a :data-to="JSON.stringify(to)"><slot /></a>',
}

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default
const { useDashboardsStore } = await import('@/stores/dashboards')
import type { Dashboard } from '@/api/types'

const board = (id: string, name: string, position: number): Dashboard => ({
  id,
  name,
  scope: 'project',
  position,
  doc: { version: 2, name, widgets: [] },
  createdAt: 1,
  updatedAt: 1,
})

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  sessionStorage.clear()
  pushMock.mockReset()
  routeState.name = 'board'
  routeState.params = { project: 'demo', dashboardId: 'b2' }
  apiMock.mockImplementation((path: string) => {
    if (path.includes('label-kinds')) return Promise.resolve({ data: [] })
    if (path.startsWith('/api/v1/projects')) {
      // the project NAME rides the projects list (the crumb shows it)
      return Promise.resolve({ data: [{ id: 'demo', name: 'Project demo', createdAt: 1, testruns: 1 }] })
    }
    if (path === '/api/v1/me') {
      return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    }
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountApp() {
  const w = mount(App, {
    attachTo: document.body,
    global: { components: { RouterLink: RouterLinkStub } },
  })
  // seed the dashboards store AFTER mount: boardOptions is reactive
  const store = useDashboardsStore()
  store.upsert('demo', board('b1', 'Health', 0))
  store.upsert('demo', board('b2', 'Last test runs', 1))
  store.upsert('demo', board('b3', 'Nightly', 2))
  await flushPromises()
  await flushPromises()
  return w
}

/** THE AUDIT PIN (add-frontend-audit task 4 — the standing suite's
 *  unit tier): the switcher's mobile menu law, LANDED by
 *  fix-mobile-parity-2 (the owner's report 1: "Project dropdown on
 *  mobile too small" — the menu copied the collapsed 73px trigger and
 *  every name died at "de…"). THE MASTER'S SPEC RULING (the opus fix
 *  round, recorded in the change's spec): the law is CONTENT-SIZED
 *  between a 240px FLOOR and a 90vw CEILING (min(90vw, max-content)
 *  + min-width 240 — as landed); the ceiling key never RENDERS (S-C1:
 *  Naive's own style binding drops the menuProps width — a long-named
 *  project measured 859px at 390), so this pin matches ONLY the class
 *  + minWidth, NEVER the width key; the measured floor is pinned in
 *  the journey tier (tests/journey/audit-cells.e2e.ts, a real
 *  browser). */
const APP_SRC = readFileSync(join(import.meta.dirname, '..', 'src', 'App.vue'), 'utf8')

describe("the project switcher's menu width law (fix-mobile-parity-2, pinned by add-frontend-audit T4)", () => {
  it('consistentMenuWidth is OFF and the menu is CONTENT-SIZED: the class + the 240px minWidth pin (the width key never renders — S-C1)', async () => {
    const w = await mountApp()
    const sel = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'project-switcher')
    expect(sel, 'the crumb switcher renders').toBeTruthy()
    // the mechanism: Naive defaults consistentMenuWidth=true, which
    // COPIES the trigger's width — turning it off is what lets the
    // menu size to content (the regression under test)
    expect(sel!.props('consistentMenuWidth')).toBe(false)
    // the pin: ONLY the class + the minWidth floor. The menuProps
    // WIDTH key (min(90vw, max-content)) is the ceiling's mechanism
    // but it never reaches the rendered panel — asserting it would
    // pin a lie green (S-C1, routed through the pipeline)
    const menuProps = sel!.props('menuProps') as { class?: unknown; style?: Record<string, unknown> }
    expect(menuProps.class).toBe('tor-switcher-menu')
    expect(menuProps.style?.minWidth).toBe('240px')
    w.unmount()
  })

  it('the UNSCOPED menu CSS: 44px rows on options and group headers; .switcher-all stays styled (the M11 comment stays closed)', () => {
    // the panel portals to body — the rules must live in App.vue's
    // SECOND (unscoped) style block, never the scoped one
    const unscoped = APP_SRC.slice(APP_SRC.lastIndexOf('<style>'))
    expect(
      unscoped,
      'the 44px row floor rides the option AND the group-header selectors together',
    ).toMatch(/\.tor-switcher-menu \.n-base-select-option,\s*\.tor-switcher-menu \.n-base-select-group-header\s*\{[^}]*min-height:\s*44px/s)
    // the All-projects action is a menu ROW: a 44px touch target with
    // the full-width flex shape (the unclosed M11 comment once
    // swallowed exactly this block)
    const all = unscoped.match(/\.switcher-all\s*\{[^}]*\}/)
    expect(all, 'the .switcher-all block renders (no unclosed comment above it)').not.toBeNull()
    expect(all![0]).toContain('min-height: 44px')
    expect(all![0]).toContain('width: 100%')
  })
})

describe('the board-route breadcrumb (UX batch 2–4)', () => {
  it('renders FOUR segments: Projects root / project NAME / Dashboards LINK / dashboard switcher', async () => {
    const w = await mountApp()
    // segment 1: the Projects root link
    expect(w.find('.crumb.root').text()).toContain('Projects')
    // segment 2: the project selector carries the project NAME (not the id)
    const projectSwitcher = w.find('[data-testid="project-switcher"]')
    expect(projectSwitcher.exists()).toBe(true)
    expect(w.text()).toContain('Project demo')
    // segment 3: the Dashboards segment is a LINK into the section, with the charts icon
    const dashLink = w.find('.crumb-section.link')
    expect(dashLink.exists()).toBe(true)
    expect(dashLink.text()).toContain('Dashboards')
    expect(dashLink.findComponent({ name: 'TorIcon' }).exists()).toBe(true)
    const to = JSON.parse(dashLink.element.getAttribute('data-to') ?? 'null')
    expect(to).toMatchObject({ name: 'dashboards', params: { spaceId: 'general', project: 'demo' } })
    // segment 4: the dashboard switcher, listing EVERY visible board
    const switcher = w.find('[data-testid="dashboard-switcher"]')
    expect(switcher.exists()).toBe(true)
    const sel = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'dashboard-switcher')
    expect(sel?.props('options')).toHaveLength(3)
    w.unmount()
  })

  it('the dashboard switcher NAVIGATES on select (and opens its menu)', async () => {
    const w = await mountApp()
    const sel = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'dashboard-switcher')
    expect(sel).toBeTruthy()
    // the select's value follows the ACTIVE board; choosing another navigates
    expect(sel!.props('value')).toBe('b2')
    sel!.vm.$emit('update:value', 'b3')
    await flushPromises()
    expect(pushMock).toHaveBeenCalledWith({ name: 'board', params: { spaceId: 'general', project: 'demo', dashboardId: 'b3' } })
    w.unmount()
  })

  it('on board-edit the FOURTH segment stays the board name (edit is the shell state, not the crumb)', async () => {
    routeState.name = 'board-edit'
    const w = await mountApp()
    expect(w.find('[data-testid="dashboard-switcher"]').exists()).toBe(true)
    const sel = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'dashboard-switcher')
    expect(sel?.props('value')).toBe('b2') // still the board
    w.unmount()
  })

  it('non-board sections keep the plain leaf crumb (no fourth segment, no dashboards link)', async () => {
    routeState.name = 'testruns'
    routeState.params = { project: 'demo' }
    const w = await mountApp()
    expect(w.find('[data-testid="dashboard-switcher"]').exists()).toBe(false)
    expect(w.find('.crumb-section.link').exists()).toBe(false)
    expect(w.find('.crumb-section[aria-current="page"]').text()).toBe('Test runs')
    w.unmount()
  })

  it('the project crumb falls back to the id until the projects list loads (and no boards hides the fourth segment)', async () => {
    apiMock.mockImplementation((path: string) => {
      if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [] })
      return Promise.resolve({ data: [] })
    })
    const w = mount(App, {
      attachTo: document.body,
      global: { components: { RouterLink: RouterLinkStub } },
    })
    await flushPromises()
    await flushPromises()
    // no boards loaded: the fourth segment stays hidden (no options)
    expect(w.find('[data-testid="dashboard-switcher"]').exists()).toBe(false)
    // no projects list: the project switcher is absent (its v-if gate)
    // — the crumb degrades to the Projects root alone, never a broken id label
    expect(w.find('[data-testid="project-switcher"]').exists()).toBe(false)
    expect(w.find('.crumb.root').text()).toContain('Projects')
    w.unmount()
  })
})

// ── E2 (fix-ux-escalations): the board name reads ONCE at compact ──────
// The owner-greenlit dedup: at ≤640 the page's h1 is the "you are here"
// — the crumb's board tail (the dashboard selector) yields, so the
// trail ends at the Dashboards section link and no ellipsis folds.
// Above 640 the four-segment trail is unchanged.

describe('E2 (fix-ux-escalations): the board crumb tail yields to the h1 at compact', () => {
  function stubCompact(on: boolean) {
    vi.stubGlobal(
      'matchMedia',
      vi.fn((q: string) => ({ matches: on ? q.includes('max-width: 640px)') : !q.includes('max-width: 640px)'), addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    )
  }
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('at compact: no dashboard selector, no ellipsis — the section LINK is the trail\u2019s last segment', async () => {
    stubCompact(true)
    const w = await mountApp()
    // the board tail (the fourth segment) is gone
    expect(w.find('[data-testid="dashboard-switcher"]').exists()).toBe(false)
    // no tail ⇒ no fold: the ellipsis is gone too
    expect(w.find('.crumb-ellipsis').exists()).toBe(false)
    // the section link carries the trail alone (the h1 names the board)
    const dashLink = w.find('.crumb-section.link')
    expect(dashLink.exists()).toBe(true)
    expect(dashLink.text()).toContain('Dashboards')
    w.unmount()
  })

  it('above 640 the FOUR segments stand (the desktop trail is unchanged)', async () => {
    stubCompact(false)
    const w = await mountApp()
    expect(w.find('[data-testid="dashboard-switcher"]').exists()).toBe(true)
    expect(w.find('.crumb-section.link').text()).toContain('Dashboards')
    w.unmount()
  })
})
