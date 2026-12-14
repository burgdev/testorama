/**
 * Identity chip spec (M2): the app-shell chip renders whoami-driven —
 * login session (avatar + name + dropdown w/ whoami header + Sign out),
 * key bearer (keyed chip → Settings), auth=none anonymous (neutral chip,
 * NO sign-in door), and signed-out (the Sign in door).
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
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'demo' }, query: {}, name: 'testruns', meta: {}, fullPath: '/projects/demo/testruns' }),
  useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/views/../App.vue')).default

const USER_SESSION = {
  data: {
    user: { id: 'u1', login: 'alice', display_name: 'Alice Doe', email: 'a@x', is_admin: false, created_at: 1 },
    global_admin: false,
    groups: [],
    projects: [{ project: 'demo', roles: ['viewer'], scopes: ['read:*'], bypasses_standing_filters: false }],
  },
}

async function mountApp() {
  apiMock.mockImplementation((p: string) => {
    if (p.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
    if (p === '/api/v1/me') return Promise.resolve(USER_SESSION)
    return Promise.resolve({ data: [] })
  })
  const w = mount(App, { attachTo: document.body })
  await flushPromises()
  return w
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the identity chip (App shell)', () => {
  it('a login session renders the avatar chip with initials + name', async () => {
    const w = await mountApp()
    const chip = w.find('[data-testid="identity-chip"]')
    expect(chip.exists()).toBe(true)
    expect(chip.find('.avatar').text()).toBe('AD')
    expect(chip.find('.chip-name').text()).toBe('Alice Doe')
  })

  it('a key bearer renders the keyed chip (identity → Settings)', async () => {
    const w = await mountApp()
    // swap the whoami answer to the flat principal, reload
    const { useAuthStore } = await import('@/stores/auth')
    apiMock.mockImplementation((p: string) => {
      if (p.startsWith('/api/v1/projects')) return Promise.resolve({ data: [] })
      if (p === '/api/v1/me') return Promise.resolve({ data: { kind: 'key', id: 'k1', name: 'ci-laptop', scopes: ['read:*'], projects: ['demo'] } })
      return Promise.resolve({ data: [] })
    })
    const auth = useAuthStore()
    await auth.load()
    await flushPromises()
    expect(auth.status).toBe('principal')
    const keyed = w.find('[data-testid="user-chip"]')
    expect(keyed.exists()).toBe(true)
    expect(w.find('[data-testid="identity-chip"]').exists()).toBe(false)
  })

  it('auth=none renders the neutral anonymous chip — and NO sign-in door', async () => {
    const w = await mountApp()
    apiMock.mockImplementation((p: string) => {
      if (p.startsWith('/api/v1/projects')) return Promise.resolve({ data: [] })
      if (p === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
      return Promise.resolve({ data: [] })
    })
    const { useAuthStore } = await import('@/stores/auth')
    await useAuthStore().load()
    await flushPromises()
    expect(w.find('[data-testid="user-chip"]').exists()).toBe(true)
    expect(w.find('[data-testid="signin-chip"]').exists()).toBe(false)
    expect(w.text()).not.toContain('Sign in')
  })

  it('signed out (401 whoami) renders the Sign in door → /login', async () => {
    const w = await mountApp()
    apiMock.mockImplementation((p: string) => {
      if (p.startsWith('/api/v1/projects')) return Promise.resolve({ data: [] })
      if (p === '/api/v1/me') return Promise.reject(Object.assign(new Error('login required'), { status: 401 }))
      return Promise.resolve({ data: [] })
    })
    const { useAuthStore } = await import('@/stores/auth')
    await useAuthStore().load()
    await flushPromises()
    const signin = w.find('[data-testid="signin-chip"]')
    expect(signin.exists()).toBe(true)
    await signin.trigger('click')
    expect(pushMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'login' }))
  })
})
