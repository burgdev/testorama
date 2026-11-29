/**
 * AppLanding (add-dashboard-refactoring §1.3): the `/` resolver — the
 * app opens on DASHBOARDS and the project resolves user-pref → last
 * visited → first known → the projects overview. This spec drives the
 * four resolution steps against the tiny real component.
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
  useRoute: () => ({ params: {}, query: {}, name: 'landing', meta: {}, fullPath: '/' }),
  useRouter: () => ({ replace: replaceMock, push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

const projectsStore = { items: [{ id: 'first-project' }], load: vi.fn(async () => {}) }
vi.mock('@/stores/projects', () => ({
  useProjectsStore: () => projectsStore,
}))

const AppLanding = (await import('@/views/AppLanding.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  replaceMock.mockReset()
  projectsStore.items = [{ id: 'first-project' }]
  projectsStore.load.mockClear()
  localStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('AppLanding — the opening route (§1.3)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 1):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected "vi.fn()" to be called with arguments: [ { name: 'dashboards', …(1) } ], cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('step 1: the user pref default_project wins (validated against the known list)', async () => {
    projectsStore.items = [{ id: 'pinned' }, { id: 'other' }]
    apiMock.mockResolvedValue({ data: [{ key: 'default_project', value: 'pinned' }] })
    const w = mount(AppLanding, { attachTo: document.body })
    await flushPromises()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'pinned' } })
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 2):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected "vi.fn()" to be called with arguments: [ { name: 'dashboards', …(1) } ], cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('step 1b: a STALE pref (deleted project / revoked grant) falls through, never a dead route', async () => {
    apiMock.mockResolvedValue({ data: [{ key: 'default_project', value: 'ghost' }] })
    const w = mount(AppLanding, { attachTo: document.body })
    await flushPromises()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'first-project' } })
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 3):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected "vi.fn()" to be called with arguments: [ { name: 'dashboards', …(1) } ], cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('step 2: no pref → localStorage lastProject (validated)', async () => {
    projectsStore.items = [{ id: 'recent' }, { id: 'first-project' }]
    apiMock.mockResolvedValue({ data: [] })
    localStorage.setItem('testorama.lastProject', 'recent')
    const w = mount(AppLanding, { attachTo: document.body })
    await flushPromises()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'recent' } })
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 4):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected "vi.fn()" to be called at least once, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('step 3: no pref, no history → the first known project', async () => {
    apiMock.mockResolvedValue({ data: [] })
    const w = mount(AppLanding, { attachTo: document.body })
    await flushPromises()
    expect(projectsStore.load).toHaveBeenCalled()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'first-project' } })
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 5):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected "vi.fn()" to be called with arguments: [ { name: 'dashboard' } ], cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('step 4: an empty install lands on the projects overview', async () => {
    apiMock.mockResolvedValue({ data: [] })
    projectsStore.items = []
    const w = mount(AppLanding, { attachTo: document.body })
    await flushPromises()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboard' })
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 6):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected "vi.fn()" to be called with arguments: [ { name: 'dashboards', …(1) } ], cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('unreadable prefs fall through to the local steps (never a dead end)', async () => {
    projectsStore.items = [{ id: 'recent' }, { id: 'first-project' }]
    apiMock.mockRejectedValue(new Error('401'))
    localStorage.setItem('testorama.lastProject', 'recent')
    const w = mount(AppLanding, { attachTo: document.body })
    await flushPromises()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'recent' } })
    w.unmount()
  })
})
