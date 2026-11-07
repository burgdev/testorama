/**
 * Items 4+5 spec: the collapsible main navbar (mini view = logo + icons,
 * per-user nav_collapsed pref, keyboard-accessible toggle). The v2
 * LabelBadges block is retired with the component — report-v3 task 2.2
 * replaced it with the history tab's union picker (HistoryKeyPicker +
 * the history_columns pref, covered in composedResultDetail.spec.ts).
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

const replaceMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'demo' }, query: {}, name: 'testruns', meta: {}, fullPath: '/projects/demo/testruns' }),
  useRouter: () => ({ replace: replaceMock, push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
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
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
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
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { values: { nav_collapsed: true } } }))
    w.unmount()
  })
})
