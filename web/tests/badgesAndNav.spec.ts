/**
 * Items 4+5 spec: label badges in history (only picked kinds, only labels
 * present on the entry, user-scoped selection via the /me/prefs seam) and
 * the collapsible main navbar (mini view = logo + icons, per-user
 * nav_collapsed pref, keyboard-accessible toggle).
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

const LabelBadges = (await import('@/components/report/LabelBadges.vue')).default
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

describe('LabelBadges (item 4)', () => {
  async function mountBadges(labels?: { name: string; value: string }[]) {
    const w = mount(LabelBadges, { props: { labels, project: 'demo' }, attachTo: document.body })
    await flushPromises()
    await flushPromises() // pref load resolves async
    return w
  }

  it('renders only the PICKED kinds, only when present on the entry', async () => {
    const w = await mountBadges([
      { name: 'platform', value: 'Elara900' },
      { name: 'tag', value: 'smoke' }, // present but NOT picked
    ])
    expect(w.find('[data-testid="label-badge-platform"]').text()).toBe('(platform|Elara900)')
    expect(w.find('[data-testid="label-badge-tag"]').exists()).toBe(false)
    w.unmount()
  })

  it('an entry without labels renders only the picker (badges absent by design)', async () => {
    const w = await mountBadges(undefined)
    expect(w.findAll('.badge')).toHaveLength(0)
    expect(w.find('[data-testid="badge-picker-toggle"]').exists()).toBe(true)
    w.unmount()
  })

  it('the picker lists non-hidden registry kinds and commits the user-scoped pref', async () => {
    const w = await mountBadges(undefined)
    await w.find('[data-testid="badge-picker-toggle"]').trigger('click')
    await flushPromises()
    const rows = w.findAll('.pick-row')
    expect(rows.length).toBe(2) // hidden kinds never list
    expect(rows[0].text()).toContain('platform')
    await rows[1].trigger('click') // pick 'tag'
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { values: { badge_labels: ['platform', 'tag'] } } }))
    w.unmount()
  })
})

describe('the collapsible main navbar (item 5)', () => {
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
