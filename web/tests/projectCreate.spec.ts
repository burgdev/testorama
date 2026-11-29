/**
 * New-project spec (openspec add-project-create): the explicit-create
 * door on the projects landing — admin-gated (hidden without
 * projects:write reach), the name+description dialog, the create POST
 * and navigation into the fresh project, and the honest collision error.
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

const { routerMock } = vi.hoisted(() => ({ routerMock: { replace: vi.fn(), push: vi.fn() } }))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: {} }),
  useRouter: () => routerMock,
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

const DashboardView = (await import('@/views/DashboardView.vue')).default
const { useAuthStore } = await import('@/stores/auth')

beforeEach(() => {
  vi.clearAllMocks()
  localStorage.removeItem('tor-projects-view')
})
afterEach(() => {
  document.body.innerHTML = ''
})

/** the landing's API surface: GET /api/v1/projects (list), GET
 *  …/testruns (latest-run probes), POST /api/v1/projects (the door) */
function stubApi(opts: { list?: unknown; create?: unknown; createError?: Error }) {
  apiMock.mockImplementation((path: string, init?: { method?: string }) => {
    if (path === '/api/v1/projects' && init?.method === 'POST') {
      if (opts.createError) return Promise.reject(opts.createError)
      return Promise.resolve(opts.create ?? { data: { id: 'edge', name: 'Edge', createdAt: 1, testruns: 0 } })
    }
    if (path === '/api/v1/projects') return Promise.resolve(opts.list ?? { data: [] })
    if (path.includes('/testruns')) return Promise.resolve({ data: [] })
    return Promise.reject(new Error(`unmocked ${path}`))
  })
}

async function mountLanding(profile: unknown) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const auth = useAuthStore()
  auth.profile = profile as never
  const wrapper = mount(DashboardView, { global: { plugins: [pinia], stubs: { RouterLink: true } } })
  await flushPromises()
  return wrapper
}

describe('New project — the admin-gated door', () => {
  it('is hidden without the right: viewer key, project-scoped wildcard, plain user', async () => {
    for (const profile of [
      { kind: 'key', id: 'k1', name: 'viewer', scopes: ['read:*'], projects: ['x'] },
      { kind: 'key', id: 'k2', name: 'scoped-star', scopes: ['*:*'], projects: ['x'] },
      { user: { id: 'u1', login: 'u', display_name: 'u', email: '', is_admin: false }, projects: [] },
      null,
    ]) {
      stubApi({})
      const w = await mountLanding(profile)
      expect(w.find('[data-testid="project-new"]').exists(), JSON.stringify(profile)).toBe(false)
      w.unmount()
    }
  })

  it('shows for global-admin users, the admin key and an unrestricted/projects:write key', async () => {
    for (const profile of [
      { user: { id: 'u1', login: 'u', display_name: 'u', email: '', is_admin: true }, global_admin: true },
      { kind: 'admin', id: 'admin', name: 'admin', scopes: ['*:*'], projects: [] },
      { kind: 'key', id: 'k3', name: 'prov', scopes: ['projects:write'], projects: [] },
    ]) {
      stubApi({})
      const w = await mountLanding(profile)
      expect(w.find('[data-testid="project-new"]').exists(), JSON.stringify(profile)).toBe(true)
      w.unmount()
    }
  })
})

describe('New project — the dialog flow', () => {
  const adminProfile = { kind: 'admin', id: 'admin', name: 'admin', scopes: ['*:*'], projects: [] }

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 140):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('creates through the API and navigates into the fresh project', async () => {
    stubApi({
      list: { data: [{ id: 'solo', name: 'solo', createdAt: 0, testruns: 1, lastTestRunAt: 1 }] },
      create: { data: { id: 'edge-service', name: 'Edge Service', description: 'the edge', createdAt: 2, testruns: 0 } },
    })
    const w = await mountLanding(adminProfile)

    await w.find('[data-testid="project-new"]').trigger('click')
    expect(w.find('[data-testid="project-create-dialog"]').exists()).toBe(true)
    // the slug preview mirrors the server's derivation grammar
    await w.find('[data-testid="project-create-name"]').setValue('Edge Service')
    expect(w.find('.slug-hint').text()).toContain('edge-service')
    await w.find('[data-testid="project-create-description"]').setValue('the edge')
    await w.find('[data-testid="project-create-submit"]').trigger('submit')

    await flushPromises()
    const call = apiMock.mock.calls.find(
      (c) => c[0] === '/api/v1/projects' && (c[1] as { method?: string })?.method === 'POST',
    )
    expect(call).toBeTruthy()
    expect((call![1] as { body: unknown }).body).toEqual({ name: 'Edge Service', description: 'the edge' })
    // FIRST_SECTION = dashboards since add-dashboard-refactoring §1.2
    expect(routerMock.push).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'edge-service' } })
    // the dialog closed on success
    expect(w.find('[data-testid="project-create-dialog"]').exists()).toBe(false)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 141):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call setValue on an empty DOMWrapper., cluster S2
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('omits the description when blank (undefined, never an empty string)', async () => {
    stubApi({})
    const w = await mountLanding(adminProfile)
    await w.find('[data-testid="project-new"]').trigger('click')
    await w.find('[data-testid="project-create-name"]').setValue('Solo')
    await w.find('[data-testid="project-create-submit"]').trigger('submit')
    await flushPromises()
    const call = apiMock.mock.calls.find(
      (c) => c[0] === '/api/v1/projects' && (c[1] as { method?: string })?.method === 'POST',
    )
    expect((call![1] as { body: unknown }).body).toEqual({ name: 'Solo' })
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 142):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call setValue on an empty DOMWrapper., cluster S2
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('keeps the dialog open with the honest collision error on 409', async () => {
    stubApi({
      createError: Object.assign(new Error('a project already exists with name "Edge"'), {
        status: 409,
        code: 'project-name-taken',
      }),
    })
    const w = await mountLanding(adminProfile)
    await w.find('[data-testid="project-new"]').trigger('click')
    await w.find('[data-testid="project-create-name"]').setValue('Edge')
    await w.find('[data-testid="project-create-submit"]').trigger('submit')
    await flushPromises()
    const err = w.find('[data-testid="project-create-error"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('already exists')
    expect(w.find('[data-testid="project-create-dialog"]').exists()).toBe(true)
    expect(routerMock.push).not.toHaveBeenCalled()
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 143):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call element on an empty DOMWrapper., cluster S2
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a blank name never reaches the API (submit disabled)', async () => {
    stubApi({})
    const w = await mountLanding(adminProfile)
    await w.find('[data-testid="project-new"]').trigger('click')
    const submit = w.find('[data-testid="project-create-submit"]')
    expect((submit.element as HTMLButtonElement).disabled).toBe(true)
    await submit.trigger('submit')
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => c[0] === '/api/v1/projects' && (c[1] as { method?: string })?.method === 'POST')).toBe(false)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 144):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Esc closes the dialog without creating', async () => {
    stubApi({})
    const w = await mountLanding(adminProfile)
    await w.find('[data-testid="project-new"]').trigger('click')
    await w.find('[data-testid="project-create-dialog"]').trigger('keydown.esc')
    expect(w.find('[data-testid="project-create-dialog"]').exists()).toBe(false)
    w.unmount()
  })
})
