/**
 * SettingsView tab shell spec (M1): the three-plane surface — tabs
 * Project · User · Admin deep-link via ?tab=, switching swaps the plane
 * component (each plane's data specs live in their own files), and the
 * About footer stays plane-independent.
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

const routeQuery: Record<string, string> = {}
const replaceMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: routeQuery }),
  useRouter: () => ({ replace: replaceMock, push: vi.fn(), resolve: vi.fn() }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const SettingsView = (await import('@/views/SettingsView.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  for (const k of Object.keys(routeQuery)) delete routeQuery[k]
  apiMock.mockImplementation((path: string) => {
    if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [] })
    if (path === '/api/v1/status') return Promise.resolve({ data: { version: 'v1.2.3' } })
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountView() {
  const w = mount(SettingsView, { attachTo: document.body })
  await flushPromises()
  return w
}

describe('SettingsView — three-plane tab shell', () => {
  it('renders the three plane tabs with Project active by default', async () => {
    const w = await mountView()
    const tabs = w.findAll('[role="tab"]')
    expect(tabs.map((t) => t.text())).toEqual(['Project', 'User', 'Admin'])
    expect(tabs[0].attributes('aria-selected')).toBe('true')
    expect(w.find('[data-testid="settings-project-select"]').exists()).toBe(true)
  })

  it('deep-links via ?tab=admin', async () => {
    routeQuery.tab = 'admin'
    const w = await mountView()
    const adminTab = w.findAll('[role="tab"]')[2]
    expect(adminTab.attributes('aria-selected')).toBe('true')
    expect(w.text()).toContain('Runtime settings')
    expect(w.text()).toContain('Template variables')
  })

  it('switching to User renders the user plane (prefs + tokens) and syncs ?tab=', async () => {
    const w = await mountView()
    await w.findAll('[role="tab"]')[1].trigger('click')
    await flushPromises()
    expect(w.text()).toContain('My preferences')
    expect(w.text()).toContain('My tokens')
    expect(w.text()).toContain('Appearance')
    // user is not the default → the tab lands in the query
    expect(replaceMock).toHaveBeenCalled()
    const lastCall = replaceMock.mock.calls[replaceMock.mock.calls.length - 1][0]
    expect(lastCall.query.tab).toBe('user')
  })

  it('keeps ?project= when the Project tab rewrites ?tab (arriving from a project keeps context)', async () => {
    routeQuery.project = 'alpha'
    const w = await mountView()
    await w.findAll('[role="tab"]')[1].trigger('click')
    const lastCall = replaceMock.mock.calls[replaceMock.mock.calls.length - 1][0]
    expect(lastCall.query.project).toBe('alpha')
    expect(lastCall.query.tab).toBe('user')
  })

  it('the About footer shows the server version independent of the tab', async () => {
    const w = await mountView()
    expect(w.text()).toContain('v1.2.3')
    await w.findAll('[role="tab"]')[2].trigger('click')
    await flushPromises()
    expect(w.text()).toContain('v1.2.3')
  })

  it('an invalid ?tab falls back to Project', async () => {
    routeQuery.tab = 'nonsense'
    const w = await mountView()
    expect(w.findAll('[role="tab"]')[0].attributes('aria-selected')).toBe('true')
  })
})
