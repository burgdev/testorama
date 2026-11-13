/**
 * The topbar coalescer law (review MUST 1): a filter-only edit must
 * NOT drop a still-matching ?saved= annotation. TorFilter emits
 * update:filter alone when the user edits plain tokens next to a
 * named token; the App.vue flush rebuilds the query and must carry
 * the annotation forward (the TestRunsView/CasesView pattern).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => 'test-key',
}))

const routeState = reactive({
  name: 'testruns',
  path: '/spaces/testing/projects/demo/testruns',
  params: {},
  query: {} as Record<string, string>,
  meta: { filterable: true, filterContext: 'testruns' },
})
const replaceSpy = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: replaceSpy, push: replaceSpy, resolve: () => ({ href: '/' }) }),
  RouterLink: { template: '<a><slot /></a>' },
  RouterView: { template: '<div />' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  localStorage.clear()
  replaceSpy.mockClear()
  apiMock.mockImplementation((path: string) => {
    if (path.includes('label-kinds'))
      return Promise.resolve({ data: [
        { kind: 'platform', useFacet: true, hidden: false, status: 'confirmed' },
      ] })
    if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
    if (path === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    if (path === '/api/v1/me/nav-badges') return Promise.resolve({ data: { new_testruns: 0, new_testcases: 0, open_defects: 0, storage: null } })
    if (path.includes('/filters')) return Promise.resolve({ data: [] })
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

describe('the topbar filter coalescer (the saved-annotation law)', () => {
  it('a filter-only edit keeps a still-matching ?saved= annotation', async () => {
    routeState.query = { filter: 'os==linux', saved: 'sf-1' }
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()

    const bar = w.findComponent({ name: 'TorFilter' })
    expect(bar.exists()).toBe(true)
    // a plain token edit: update:filter only, no update:saved
    bar.vm.$emit('update:filter', 'os==linux;verdict==failed')
    await flushPromises()
    // the coalescer flushes on setTimeout(0)
    await new Promise((r) => setTimeout(r, 10))

    expect(replaceSpy).toHaveBeenCalled()
    const q = replaceSpy.mock.lastCall?.[0]?.query ?? {}
    expect(q.filter).toBe('os==linux;verdict==failed')
    expect(q.saved).toBe('sf-1')
  })

  it('THE MIRROR LAW (fix-filter-round-2): a saved-only edit keeps the still-active ?filter=', async () => {
    // an annotation dying because the query drifted emits update:saved
    // alone; the flush must carry the filter forward — dropping it
    // emptied the URL and the owner's whole filter vanished mid-combine
    routeState.query = { filter: 'os==linux;verdict==failed', saved: 'sf-1' }
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()

    const bar = w.findComponent({ name: 'TorFilter' })
    bar.vm.$emit('update:saved', '')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 10))

    expect(replaceSpy).toHaveBeenCalled()
    const q = replaceSpy.mock.lastCall?.[0]?.query ?? {}
    expect(q.filter).toBe('os==linux;verdict==failed')
    expect(q.saved).toBeUndefined()
    w.unmount()
  })
})
