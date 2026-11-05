/**
 * SettingsView IA spec (add-settings-ux P2 — the GitHub-model rework):
 * the LEFT settings navbar groups sections by plane (project > user >
 * global — a LIST, space slots in without redesign), ?section=
 * deep-links, the legacy ?tab= redirects, placeholders render honest
 * "soon" cards (no dead links), and the project selector rides the
 * project-plane sections.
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
  useRouter: () => ({ replace: replaceMock, push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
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
    if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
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

describe('SettingsView — the GitHub-model section IA', () => {
  it('renders the left nav grouped by plane with the space group', async () => {
    const w = await mountView()
    const groups = w.findAll('.nav-group').map((g) => g.text().replace(/no project|demo/, '').trim())
    expect(groups).toEqual(['Project', 'User', 'Space', 'Global'])
    const labels = w.findAll('.nav-item-label').map((l) => l.text())
    expect(labels).toEqual([
      'General', 'Labels and properties', 'Filters', 'Requirements',
      'My preferences', 'My tokens',
      'Spaces',
      'Runtime settings', 'Integrations', 'Members', 'Notifications', 'Gates', 'Danger zone',
    ])
    // the growth sections carry an honest soon-chip, no dead links
    const soon = w.findAll('.nav-soon')
    expect(soon.length).toBe(3)  // Members, Gates, Danger zone (Notifications went live in M6)
    expect(w.find('a[href*="admin"]').exists()).toBe(false)
  })

  it('General (default) shows the project selector + the general sections', async () => {
    const w = await mountView()
    expect(w.find('[data-testid="settings-project-select"]').exists()).toBe(true)
    expect(w.text()).toContain('Project defaults')
    expect(w.text()).toContain('Report defaults')
    expect(w.text()).toContain('Metrics extraction')
  })

  it('?section=labels deep-links and switches the pane', async () => {
    routeQuery.section = 'labels'
    const w = await mountView()
    expect(w.find('[data-testid="settings-nav-labels"]').attributes('aria-current')).toBe('page')
    expect(w.text()).toContain('Label kinds')
    expect(w.text()).not.toContain('Project defaults')
  })

  it('the legacy ?tab= redirects to a representative section', async () => {
    routeQuery.tab = 'admin'
    const w = await mountView()
    expect(w.find('[data-testid="settings-nav-runtime"]').attributes('aria-current')).toBe('page')
    expect(w.text()).toContain('Runtime settings')
  })

  it('user sections render without the project selector', async () => {
    routeQuery.section = 'preferences'
    const w = await mountView()
    expect(w.text()).toContain('My preferences')
    expect(w.find('[data-testid="settings-project-select"]').exists()).toBe(false)
  })

  it('the space plane renders the Spaces section (deep-link)', async () => {
    routeQuery.section = 'spaces'
    const w = await mountView()
    expect(w.find('[data-testid="settings-nav-spaces"]').attributes('aria-current')).toBe('page')
    expect(w.find('[data-testid="spaces-section"]').exists()).toBe(true)
    expect(w.find('[data-testid="settings-project-select"]').exists()).toBe(false)
  })

  it('placeholder sections render their honest soon-card', async () => {
    routeQuery.section = 'members'
    const w = await mountView()
    expect(w.find('[data-testid="settings-soon-members"]').exists()).toBe(true)
    expect(w.text()).toContain('users & groups land with the admin milestone')
  })

  it('section switches write ?section= to the URL', async () => {
    const w = await mountView()
    await w.find('[data-testid="settings-nav-filters"]').trigger('click')
    await flushPromises()
    const lastCall = replaceMock.mock.calls[replaceMock.mock.calls.length - 1][0]
    expect(lastCall.query.section).toBe('filters')
    // ?project= survives the section switch (project context kept)
    routeQuery.project = 'demo'
    await w.find('[data-testid="settings-nav-general"]').trigger('click')
    const final = replaceMock.mock.calls[replaceMock.mock.calls.length - 1][0]
    expect(final.query.project).toBe('demo')
  })
})
