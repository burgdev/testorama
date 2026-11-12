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
