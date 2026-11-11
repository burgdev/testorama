/**
 * The compare shell contract (fix-one-shell M4, supersedes the Opus
 * review's D4): ONE shell grammar — the app-shell breadcrumb renders
 * on the compare route TOO (the trail's run tail lives in the top
 * bar; the page's own breadcrumb is gone). The rest of the topbar
 * (theme toggle, identity chip) stays as ever.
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

describe('ONE SHELL (M4): the trail renders on the compare route too', () => {
  it('the shell breadcrumb renders on an ordinary route AND on testrun-compare', async () => {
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
    // the trail stays (the run tail + Compare leaf ride in the topbar
    // — the page's own in-pane breadcrumb is gone)
    expect(w2.find('.crumbs').exists()).toBe(true)
    // the topbar itself stays: theme toggle + identity chip remain
    expect(w2.find('.topbar').exists()).toBe(true)
    expect(w2.find('[data-testid="user-chip"], [data-testid="identity-chip"], [data-testid="signin-chip"]').exists()).toBe(true)
    w2.unmount()
  })
})
