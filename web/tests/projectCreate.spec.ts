/**
 * New-project spec (openspec add-project-create): the explicit-create
 * door on the projects landing — admin-gated (hidden without
 * projects:write reach), the name+description dialog, the create POST
 * and navigation into the fresh project, and the honest collision error.
 *
 * THE DIALOG (openspec fix-web-red-set task 5; the quarantine rows 140 to
 * 144): TorDialog is the layer stack's rung (S6b): its panel teleports
 * into the stack's layer container under the document, not into the
 * wrapper's subtree, so the dialog's fields are read through the
 * document, the mount attaches to the body, the dialog's LEAVE is a fact
 * awaited (the stable-fact wait), and the stack's capture-phase Esc owner
 * is the key registry (App.vue installs it once; the spec does the same).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { waitForFact } from './helpers/stableFact'
import { installKeyRegistry } from '@/components/ui/keys'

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
// the stack's capture-phase Esc owner is the key registry (App.vue's call)
installKeyRegistry()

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
  const wrapper = mount(DashboardView, { global: { plugins: [pinia], stubs: { RouterLink: true } }, attachTo: document.body })
  await flushPromises()
  return wrapper
}

/** the dialog's fields, read through the document (TorDialog teleports
 *  its panel into the layer container under the body) */
const q = (sel: string) => document.querySelector<HTMLElement>(sel)
const qForm = () => q('[data-testid="project-create-dialog"] form') as HTMLFormElement
/** a text field's value, set the way a typing user does (input event) */
function type(sel: string, value: string) {
  const el = q(sel) as HTMLInputElement
  el.value = value
  el.dispatchEvent(new Event('input'))
}
const submit = () => qForm().dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
const dialog = () => q('[data-testid="project-create-dialog"]')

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

  it('creates through the API and navigates into the fresh project', async () => {
    stubApi({
      list: { data: [{ id: 'solo', name: 'solo', createdAt: 0, testruns: 1, lastTestRunAt: 1 }] },
      create: { data: { id: 'edge-service', name: 'Edge Service', description: 'the edge', createdAt: 2, testruns: 0 } },
    })
    const w = await mountLanding(adminProfile)

    await w.find('[data-testid="project-new"]').trigger('click')
    await flushPromises()
    expect(dialog()).not.toBeNull()
    // the slug preview mirrors the server's derivation grammar
    type('[data-testid="project-create-name"]', 'Edge Service')
    await flushPromises()
    expect(q('.slug-hint')?.textContent).toContain('edge-service')
    type('[data-testid="project-create-description"]', 'the edge')
    await flushPromises()
    submit()
    await flushPromises()
    const call = apiMock.mock.calls.find(
      (c) => c[0] === '/api/v1/projects' && (c[1] as { method?: string })?.method === 'POST',
    )
    expect(call).toBeTruthy()
    expect((call![1] as { body: unknown }).body).toEqual({ name: 'Edge Service', description: 'the edge' })
    // FIRST_SECTION = dashboards since add-dashboard-refactoring §1.2
    expect(routerMock.push).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'edge-service' } })
    // the dialog closed on success (its leave is a fact awaited)
    await waitForFact('the dialog left the document after the create', () => expect(dialog()).toBeNull())
    w.unmount()
  })

  it('omits the description when blank (undefined, never an empty string)', async () => {
    stubApi({})
    const w = await mountLanding(adminProfile)
    await w.find('[data-testid="project-new"]').trigger('click')
    await flushPromises()
    type('[data-testid="project-create-name"]', 'Solo')
    await flushPromises()
    submit()
    await flushPromises()
    const call = apiMock.mock.calls.find(
      (c) => c[0] === '/api/v1/projects' && (c[1] as { method?: string })?.method === 'POST',
    )
    expect((call![1] as { body: unknown }).body).toEqual({ name: 'Solo' })
    w.unmount()
  })

  it('keeps the dialog open with the honest collision error on 409', async () => {
    stubApi({
      createError: Object.assign(new Error('a project already exists with name "Edge"'), {
        status: 409,
        code: 'project-name-taken',
      }),
    })
    const w = await mountLanding(adminProfile)
    await w.find('[data-testid="project-new"]').trigger('click')
    await flushPromises()
    type('[data-testid="project-create-name"]', 'Edge')
    await flushPromises()
    submit()
    await flushPromises()
    const err = q('[data-testid="project-create-error"]')
    expect(err).not.toBeNull()
    expect(err?.textContent).toContain('already exists')
    expect(dialog()).not.toBeNull()
    expect(routerMock.push).not.toHaveBeenCalled()
    w.unmount()
  })

  it('a blank name never reaches the API (submit disabled)', async () => {
    stubApi({})
    const w = await mountLanding(adminProfile)
    await w.find('[data-testid="project-new"]').trigger('click')
    await flushPromises()
    const submitBtn = q('[data-testid="project-create-submit"]') as HTMLButtonElement
    expect(submitBtn.disabled).toBe(true)
    submit()
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => c[0] === '/api/v1/projects' && (c[1] as { method?: string })?.method === 'POST')).toBe(false)
    w.unmount()
  })

  it('Esc closes the dialog without creating', async () => {
    stubApi({})
    const w = await mountLanding(adminProfile)
    await w.find('[data-testid="project-new"]').trigger('click')
    await flushPromises()
    dialog()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await waitForFact('the dialog left the document after Esc', () => expect(dialog()).toBeNull())
    w.unmount()
  })
})
