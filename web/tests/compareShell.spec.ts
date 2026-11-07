/**
 * The compare shell hook (openspec add-compare-structure, task 2 —
 * the Opus review's D4): the app-shell breadcrumb HIDES on the
 * run-compare route because the page carries its own richer crumb
 * (projects → run → Compare) — two stacked breadcrumbs read as
 * duplicated chrome. The rest of the topbar (theme toggle, identity
 * chip) stays; other routes keep the shell crumb.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
}))

let routeName = 'testruns'
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'demo' }, query: {}, name: routeName, meta: {}, fullPath: `/projects/demo/${routeName}` }),
  useRouter: () => ({ replace: vi.fn(), push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockImplementation(async (path: string) => {
    if (path.startsWith('/api/v1/projects')) return { data: [{ id: 'demo', createdAt: 1, testruns: 1 }] }
    if (path === '/api/v1/me') return { data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } }
    return { data: [] }
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('D4 — one breadcrumb: the shell hides its crumb on the compare route', () => {
  it('the shell breadcrumb renders on an ordinary route and HIDES on testrun-compare', async () => {
    routeName = 'testruns'
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    expect(w.find('.crumbs').exists()).toBe(true)
    w.unmount()

    routeName = 'testrun-compare'
    const w2 = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    // the shell crumb is gone (the page's own richer breadcrumb stands)
    expect(w2.find('.crumbs').exists()).toBe(false)
    // the topbar itself stays: theme toggle + identity chip remain
    expect(w2.find('.topbar').exists()).toBe(true)
    expect(w2.find('[data-testid="user-chip"], [data-testid="identity-chip"], [data-testid="signin-chip"]').exists()).toBe(true)
    w2.unmount()
  })
})
