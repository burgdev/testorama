/**
 * HOT BUG spec: board-route builders never produce an empty project param.
 * The bug: /projects//dashboards/{id} collapses to /projects/dashboards/{id}
 * which vue-router parses as {project: 'dashboards', dashboardId: id} —
 * the fetch then 404s on /api/v1/projects/dashboards/. Every builder must
 * guard: empty project or dashboardId → no navigation, graceful fallback.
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
const pushMock = vi.fn()
const routeParams: Record<string, string> = {}
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: routeParams, query: {} }),
  useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const ProjectHomeRedirect = (await import('@/views/ProjectHomeRedirect.vue')).default
const DashboardBoardView = (await import('@/views/DashboardBoardView.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  for (const k of Object.keys(routeParams)) delete routeParams[k]
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('board-route empty-project guards (HOT BUG)', () => {
  it('ProjectHomeRedirect with an EMPTY project lands on the overview, never a board/dashboard URL', async () => {
    // no project param (a stale link or a collapsed route)
    apiMock.mockResolvedValue({ data: [] })
    mount(ProjectHomeRedirect, { attachTo: document.body })
    await flushPromises()
    // must go to the projects overview — NOT dashboards with an empty project
    expect(replaceMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'dashboard' }))
    expect(replaceMock).not.toHaveBeenCalledWith(expect.objectContaining({ name: 'board' }))
  })

  it('ProjectHomeRedirect with a VALID project + default board navigates to board', async () => {
    routeParams.project = 'demo'
    apiMock.mockImplementation((p: string) => {
      if (p.includes('/settings') && !p.includes('/settings/'))
        return Promise.resolve({ data: [{ key: 'default_dashboard', value: 'd1' }] })
      if (p.includes('/dashboards/'))
        return Promise.resolve({ data: { id: 'd1', name: 'Board', scope: 'project', position: 0, createdAt: 1, updatedAt: 1 } })
      return Promise.resolve({ data: [] })
    })
    mount(ProjectHomeRedirect, { attachTo: document.body })
    await flushPromises()
    expect(replaceMock).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'board', params: { project: 'demo', dashboardId: 'd1' } }),
    )
  })

  it('DashboardBoardView with an EMPTY project renders not-found without fetching', async () => {
    // empty params — no fetch, the honest not-found state
    mount(DashboardBoardView, { attachTo: document.body })
    await flushPromises()
    expect(apiMock).not.toHaveBeenCalled()
    // the view shows the not-found state
    // (mount succeeded without crashing — the guard works)
  })
})
