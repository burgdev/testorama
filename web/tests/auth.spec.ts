/**
 * M2 auth spec: the whoami state machine (login-session vs flat-summary
 * /me shapes), the login flow (token takes the one Bearer slot +
 * tor:keychange), logout (server-side first), the LoginView's honest
 * failure states (401 no-oracle, 503 auth=none quiet state), and the
 * identity chip's four states in the app shell.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
const storedKeyMock = vi.fn(() => '')
const storeKeyMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => storedKeyMock(),
  storeKey: (k: string) => storeKeyMock(k),
}))

vi.mock('vue-router', () => {
  const query: Record<string, string> = {}
  const replaceMock = vi.fn()
  const pushMock = vi.fn()
  return {
    useRoute: () => ({ params: { project: 'demo' }, query }),
    useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: vi.fn() }),
    _replace: replaceMock,
    _push: pushMock,
    _query: query,
  }
})

const { useAuthStore } = await import('@/stores/auth')
const LoginView = (await import('@/views/LoginView.vue')).default
// the shared SSO probe cache (lib/ssoDoor) is page-session scoped;
// specs reset it so one test's server never answers the next one's
const { resetSsoStatusCache } = await import('@/lib/ssoDoor')
// the router mock's shared query object (set per-test for ?sso=/?next=)
const routerMock = (await import('vue-router')) as unknown as { _query: Record<string, string> }

const USER_SESSION = {
  data: {
    user: { id: 'u1', login: 'alice', display_name: 'Alice Doe', email: 'a@x', is_admin: false, created_at: 1 },
    global_admin: false,
    groups: [],
    projects: [
      { project: 'demo', roles: ['viewer'], scopes: ['read:*'], bypasses_standing_filters: false },
      { project: 'mobile', roles: ['maintainer'], scopes: ['read:*'], bypasses_standing_filters: true },
    ],
  },
}

const ANON = { data: { kind: 'anonymous', id: 'anon', name: 'anonymous', scopes: ['*'], projects: [] } }
const KEY_PRINCIPAL = { data: { kind: 'key', id: 'k1', name: 'ci-laptop', scopes: ['read:*'], projects: ['demo'] } }

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  storedKeyMock.mockReturnValue('')
  resetSsoStatusCache()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('auth store — the whoami state machine', () => {
  it('a login session (the user+projects shape) → status user, name + roles summary', async () => {
    apiMock.mockResolvedValue(USER_SESSION)
    const auth = useAuthStore()
    await auth.load()
    expect(auth.status).toBe('user')
    expect(auth.displayName).toBe('Alice Doe')
    expect(auth.rolesSummary).toBe('Maintainer/viewer on 2 projects')
  })

  it('auth=none (kind=anonymous) → status anonymous', async () => {
    apiMock.mockResolvedValue(ANON)
    const auth = useAuthStore()
    await auth.load()
    expect(auth.status).toBe('anonymous')
    expect(auth.displayName).toBe('anonymous')
  })

  it('a key bearer (the flat summary) → status principal', async () => {
    apiMock.mockResolvedValue(KEY_PRINCIPAL)
    const auth = useAuthStore()
    await auth.load()
    expect(auth.status).toBe('principal')
    expect(auth.displayName).toBe('ci-laptop')
  })

  it('no/invalid credential (401) → status signed-out', async () => {
    apiMock.mockRejectedValue(Object.assign(new Error('login required'), { status: 401 }))
    const auth = useAuthStore()
    await auth.load()
    expect(auth.status).toBe('signed-out')
  })

  it('login stores the once-only token in the one Bearer slot and dispatches tor:keychange', async () => {
    const events: string[] = []
    window.addEventListener('tor:keychange', () => events.push('keychange'))
    apiMock.mockResolvedValueOnce({ token: 'tor_session_secret', expires_at: 99, user: USER_SESSION.data.user })
    apiMock.mockResolvedValueOnce(USER_SESSION)
    const auth = useAuthStore()
    await auth.login('alice', 'pw', 'ci-laptop')
    expect(storeKeyMock).toHaveBeenCalledWith('tor_session_secret')
    expect(events).toHaveLength(1)
    expect(auth.status).toBe('user')
  })

  it('logout invalidates server-side BEFORE clearing the slot', async () => {
    apiMock.mockResolvedValue({}) // POST /auth/logout → 200/204
    const events: string[] = []
    window.addEventListener('tor:keychange', () => events.push('keychange'))
    const auth = useAuthStore()
    auth.status = 'user'
    await auth.logout()
    const calls = apiMock.mock.calls.map(([p]) => p)
    expect(calls).toContain('/api/v1/auth/logout')
    expect(storeKeyMock).toHaveBeenLastCalledWith('')
    expect(auth.status).toBe('signed-out')
    expect(events).toHaveLength(1)
  })

  it('logout still clears locally when the server call fails (session already gone)', async () => {
    apiMock.mockRejectedValue(new Error('gone'))
    const auth = useAuthStore()
    await auth.logout()
    expect(storeKeyMock).toHaveBeenLastCalledWith('')
    expect(auth.status).toBe('signed-out')
  })

  it('an admin flag reads as Admin · all projects in the roles summary', async () => {
    apiMock.mockResolvedValue({ data: { ...USER_SESSION.data, global_admin: true } })
    const auth = useAuthStore()
    await auth.load()
    expect(auth.rolesSummary).toBe('Admin · all projects')
  })

  it('a session without a project role reads "No project roles", in sentence case', async () => {
    apiMock.mockResolvedValue({ data: { ...USER_SESSION.data, projects: [] } })
    const auth = useAuthStore()
    await auth.load()
    expect(auth.rolesSummary).toBe('No project roles')
  })
})

describe('LoginView — the login door', () => {
  async function mountLogin() {
    const w = mount(LoginView, { attachTo: document.body })
    await flushPromises()
    return w
  }

  it('auth=none (sessions probe 503) renders the graceful state, no form', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me') return Promise.resolve(ANON)
      return Promise.reject(Object.assign(new Error('login is not active in auth mode none'), { status: 503, code: 'login-unavailable' }))
    })
    const w = await mountLogin()
    expect(w.text()).toContain('Login is not active on this server')
    expect(w.find('[data-testid="login-handle"]').exists()).toBe(false)
    expect(w.text()).toContain('Continue as anonymous')
  })

  it('auth=none via /me: ONE instruction, no sessions probe, no stray space (LOG-1, fix-micro-2026-12-07)', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me') return Promise.resolve(ANON)
      return Promise.reject(new Error(`unexpected probe ${p}`))
    })
    const w = await mountLogin()
    expect(w.text()).toContain('Login is not active on this server')
    expect(w.find('[data-testid="login-handle"]').exists()).toBe(false)
    // ONE instruction: the restart how-to appears exactly once (the
    // server-guidance hint is gone)
    expect((w.text().match(/single-admin/g) ?? []).length).toBe(1)
    // no stray space before the colon
    expect(w.find('.unavailable').text()).not.toMatch(/\s:/)
    // the sessions probe never fires under auth none (the console 503's source)
    expect(apiMock.mock.calls.some(([u]) => String(u).includes('/auth/sessions'))).toBe(false)
  })

  /** the door with the login plane on and SSO off; then one refused sign-in */
  async function mountDoor() {
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me') return Promise.reject(Object.assign(new Error('login required'), { status: 401 }))
      if (p === '/api/v1/auth/sessions') return Promise.reject(Object.assign(new Error('unauthorized'), { status: 401 }))
      if (p === '/api/v1/auth/oidc/status') return Promise.resolve({ configured: false })
      return Promise.reject(new Error(`unexpected ${p}`))
    })
    return mountLogin()
  }

  async function refuse(w: Awaited<ReturnType<typeof mountLogin>>, err: { message: string; status: number; guidance?: string }) {
    apiMock.mockRejectedValueOnce(Object.assign(new Error(err.message), { status: err.status, guidance: err.guidance }))
    await w.find('[data-testid="login-handle"]').setValue('bob')
    await w.find('[data-testid="login-password"]').setValue('wrong')
    await w.find('[data-testid="login-submit"]').trigger('submit')
    await flushPromises()
  }

  it('the form at rest (probe 401): the fields, the button, and no text below it', async () => {
    const w = await mountDoor()
    expect(w.find('[data-testid="login-handle"]').exists()).toBe(true)
    const name = w.find('[data-testid="login-session-name"]')
    expect(name.element.closest('label')!.querySelector('span')!.textContent).toBe('Device name (optional)')
    expect(name.attributes('placeholder')).toBe('Work laptop')
    expect(w.find('form').element.lastElementChild).toBe(w.find('[data-testid="login-submit"]').element)
    expect(w.text()).not.toMatch(/session token|Bearer|API keys|Device label/)
  })

  // the status chooses the pair, never the server's prose: a 401 with another
  // message reads the same (the server does not say which cause applies)
  for (const message of ['login failed', 'unauthorized']) {
    it(`a 401 ("${message}") shows the page's own two sentences, never the server's`, async () => {
      const w = await mountDoor()
      await refuse(w, { status: 401, message, guidance: 'check the login and password' })
      expect(w.find('[data-testid="login-error"]').text()).toBe('Login or password is wrong')
      expect(w.find('[data-testid="login-error-guidance"]').text()).toBe(
        'If they are right, the account may be disabled or have no password. Ask an admin.',
      )
      expect(w.text()).not.toContain(message)
      expect(w.text()).not.toContain('check the login and password')
    })
  }

  it('another refusal keeps the server\'s message and guidance', async () => {
    const w = await mountDoor()
    await refuse(w, { status: 429, message: 'too many login attempts', guidance: 'retry in 60 seconds' })
    expect(w.find('[data-testid="login-error"]').text()).toBe('too many login attempts')
    expect(w.find('[data-testid="login-error-guidance"]').text()).toBe('retry in 60 seconds')
    expect(w.text()).not.toContain('Login or password is wrong')
  })

  it('a successful login posts {login, password, session_name} and redirects', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/auth/login')
        return Promise.resolve({ token: 'tor_session_secret', user: USER_SESSION.data.user })
      if (p === '/api/v1/me') return Promise.resolve(USER_SESSION)
      if (p === '/api/v1/auth/sessions') return Promise.reject(Object.assign(new Error('unauthorized'), { status: 401 }))
      return Promise.reject(new Error('unexpected'))
    })
    const w = await mountLogin()
    await w.find('[data-testid="login-handle"]').setValue('alice')
    await w.find('[data-testid="login-password"]').setValue('pw')
    await w.find('[data-testid="login-session-name"]').setValue('test-browser')
    await w.find('[data-testid="login-submit"]').trigger('submit')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/auth/login', {
      method: 'POST',
      body: { login: 'alice', password: 'pw', session_name: 'test-browser' },
    })
  })
})

describe('LoginView — the OIDC door (add-mcp-oidc)', () => {
  const { _query } = routerMock

  function mockPlane(opts: { configured?: boolean; issuer?: string } = {}) {
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me') return Promise.reject(Object.assign(new Error('login required'), { status: 401 }))
      if (p === '/api/v1/auth/sessions') return Promise.reject(Object.assign(new Error('unauthorized'), { status: 401 }))
      if (p === '/api/v1/auth/oidc/status')
        return Promise.resolve({ configured: opts.configured ?? true, issuer: opts.issuer ?? 'https://sso.example.com' })
      return Promise.reject(new Error(`unexpected call ${p}`))
    })
  }

  async function mountLogin() {
    const w = mount(LoginView, { attachTo: document.body })
    await flushPromises()
    return w
  }

  it('no issuer configured (status configured=false) renders NO sso button', async () => {
    mockPlane({ configured: false })
    const w = await mountLogin()
    expect(w.find('[data-testid="login-oidc-button"]').exists()).toBe(false)
  })

  it('an issuer configured renders the sso button with the issuer host hint', async () => {
    mockPlane({ issuer: 'https://sso.example.com' })
    const w = await mountLogin()
    expect(w.find('[data-testid="login-oidc-button"]').exists()).toBe(true)
    expect(w.text()).toContain('sso.example.com')
  })

  it('the ?local=1 hatch with SSO on renders the local form AND the live SSO button (both doors on that surface)', async () => {
    mockPlane({ issuer: 'https://sso.example.com' })
    _query.local = '1'
    const w = await mountLogin()
    expect(w.find('[data-testid="login-handle"]').exists()).toBe(true)
    expect(w.find('[data-testid="login-oidc-button"]').exists()).toBe(true)
    delete _query.local
  })

  it('the sso button navigates the browser to /auth/oidc/login (carrying ?next=)', async () => {
    mockPlane()
    _query.next = '/next-path'
    const hrefSpy = vi.fn()
    let href = ''
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: {
        origin: 'http://localhost:5173',
        get href() {
          return href
        },
        set href(v: string) {
          href = v
          hrefSpy(v)
        },
      },
    })
    const w = await mountLogin()
    await w.find('[data-testid="login-oidc-button"]').trigger('click')
    expect(hrefSpy).toHaveBeenCalledWith('http://localhost:5173/api/v1/auth/oidc/login?next=%2Fnext-path')
    delete _query.next
  })

  it('?sso=ok claims the cookie session into the Bearer slot (POST /auth/oidc/session) and routes through', async () => {
    mockPlane()
    _query.sso = 'ok'
    // the FIRST /me is the signed-out probe (no Bearer yet); after the
    // claim stores the token, the reload answers the user profile.
    apiMock.mockImplementationOnce(() => Promise.reject(Object.assign(new Error('login required'), { status: 401 })))
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me') return Promise.resolve(USER_SESSION)
      if (p === '/api/v1/auth/sessions') return Promise.reject(Object.assign(new Error('unauthorized'), { status: 401 }))
      if (p === '/api/v1/auth/oidc/status') return Promise.resolve({ configured: true, issuer: 'https://sso.example.com' })
      if (p === '/api/v1/auth/oidc/session')
        return Promise.resolve({ token: 'tor_sso_secret', expires_at: 99, user: USER_SESSION.data.user })
      return Promise.reject(new Error(`unexpected call ${p}`))
    })
    const events: string[] = []
    window.addEventListener('tor:keychange', () => events.push('keychange'))
    await mountLogin()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/auth/oidc/session', { method: 'POST' })
    expect(storeKeyMock).toHaveBeenCalledWith('tor_sso_secret')
    expect(events).toHaveLength(1)
    delete _query.sso
  })

  // P10 + P11 (openspec fix-error-copy-by-kind-everywhere): the login door's
  // sentence for the one refusal shape is true under every cause that lands
  // `no-account` (auto-creation on or off: the gate, a duplicate email, a
  // disabled account, a failed-closed email lookup or creation, no account,
  // an underivable or taken login, the empty install) and never tells the
  // reader an account is missing where an instance creates accounts itself;
  // the four neighbours keep their own sentences; the map holds the server's
  // five slugs and no other. Mutants: M8 (the old text back) reds the
  // `no-account` cell; M9 (`email-unverified` reading the `no-account`
  // sentence) reds the neighbour cell.
  const EC_SENTENCES: [string, string][] = [
    ['no-account', 'No Testorama account is available for your single sign-on identity. Ask an admin.'],
    ['state', 'The sign-in round-trip could not be verified (state mismatch or replay). Start the sign-in again.'],
    ['exchange', 'The single sign-on issuer refused the sign-in code. Start the sign-in again.'],
    ['email-unverified', 'The issuer reports your email as unverified. Verify it there, then sign in again.'],
    ['idp', 'The single sign-on issuer reported an error. Try again or contact the operator.'],
  ]
  for (const [reason, sentence] of EC_SENTENCES) {
    it(`P10: ?sso=err&reason=${reason} shows its own sentence, whole`, async () => {
      mockPlane()
      _query.sso = 'err'
      _query.reason = reason
      const w = await mountLogin()
      const line = w.find('[data-testid="login-sso-error"]')
      expect(line.text().replace(/\s+/g, ' ').trim()).toBe(sentence)
      if (reason === 'no-account') {
        expect(line.text()).not.toContain('Ask an admin to create one')
        expect(line.text()).not.toContain('No Testorama account matches')
      }
      if (reason === 'email-unverified') expect(line.text()).not.toContain('No Testorama account is available')
      delete _query.sso
      delete _query.reason
    })
  }

  it('P11: the map holds the server\'s five slugs and no other — the keys read from the SFC\'s own literal (a <script setup> const exports nothing, and a render-only leg cannot red a sixth key)', async () => {
    const { readFileSync } = await import('node:fs')
    const { resolve } = await import('node:path')
    const src = readFileSync(resolve(process.cwd(), 'src/views/LoginView.vue'), 'utf8')
    const block = /const SSO_REASONS[^=]*=\s*\{([\s\S]*?)\n\}/.exec(src)?.[1] ?? ''
    const keys = [...block.matchAll(/^\s*(?:'([^']+)'|([a-z-]+)):\s*'/gm)].map((m) => m[1] ?? m[2]).sort()
    expect(keys).toEqual(['email-unverified', 'exchange', 'idp', 'no-account', 'state'])
    // the server's own five, read from the callback's fail calls
    const go = readFileSync(resolve(process.cwd(), '../internal/server/routes_oidc.go'), 'utf8')
    const slugs = new Set([...go.matchAll(/fail\((?:r\.Context\(\), |ctx, )"([a-z-]+)"\)/g)].map((m) => m[1]))
    expect([...slugs].sort()).toEqual(keys)
  })

  it('?sso=err with an unknown reason falls back to the generic issuer message', async () => {
    mockPlane()
    _query.sso = 'err'
    _query.reason = 'mystery'
    const w = await mountLogin()
    expect(w.find('[data-testid="login-sso-error"]').text()).toContain('issuer reported an error')
    delete _query.sso
    delete _query.reason
  })
})

describe('LoginView — P14 (fix-product-follow-ups-batch-3, item 4): Enter composition guard + macrotask imeSubmitGuard', () => {
  it('P14: login, password, and device-label inputs leave composing/229/consumed Enter unprevented and drop trailing <form> submit across microtasks; real Enter submits once and Sign-in button submits once after macrotask', async () => {
    const loginPosts = () =>
      apiMock.mock.calls.filter(([p, init]) => p === '/api/v1/auth/login' && (init as { method?: string } | undefined)?.method === 'POST')

    for (const testid of ['login-handle', 'login-password', 'login-session-name'] as const) {
      apiMock.mockImplementation((p: string) => {
        if (p === '/api/v1/me') return Promise.reject(Object.assign(new Error('login required'), { status: 401 }))
        if (p === '/api/v1/auth/sessions') return Promise.reject(Object.assign(new Error('unauthorized'), { status: 401 }))
        if (p === '/api/v1/auth/oidc/status') return Promise.resolve({ configured: false })
        if (p === '/api/v1/auth/login')
          return Promise.resolve({ token: 'tor_session_secret', user: USER_SESSION.data.user })
        return Promise.reject(new Error(`unexpected ${p}`))
      })
      const w = mount(LoginView, { attachTo: document.body })
      await flushPromises()
      await w.find('[data-testid="login-handle"]').setValue('alice')
      await w.find('[data-testid="login-password"]').setValue('Secret123!')
      await w.find('[data-testid="login-session-name"]').setValue('laptop')
      const el = w.find(`[data-testid="${testid}"]`).element as HTMLInputElement
      const form = w.find('form').element as HTMLFormElement
      apiMock.mockClear()

      // 1. isComposing: true Enter + trailing native <form> submit after microtasks (must stay armed past microtasks -> reds queueMicrotask mutant)
      const imeEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
      el.dispatchEvent(imeEv)
      expect.soft(imeEv.defaultPrevented, `${testid}: isComposing Enter stays unprevented for OS IME`).toBe(false)
      await Promise.resolve()
      await Promise.resolve()
      form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
      await flushPromises()
      expect.soft(loginPosts(), `${testid}: 0 POSTs after isComposing Enter + post-microtask native form submit`).toHaveLength(0)

      // Wait macrotask so guard clears cleanly before next leg
      await new Promise((r) => setTimeout(r, 10))

      // 2. Safari/WebKit keyCode === 229 with isComposing === false + trailing native <form> submit after microtasks
      const wkEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
      Object.defineProperty(wkEv, 'keyCode', { value: 229 })
      el.dispatchEvent(wkEv)
      expect.soft(wkEv.defaultPrevented, `${testid}: keyCode 229 Enter stays unprevented for OS IME`).toBe(false)
      await Promise.resolve()
      form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
      await flushPromises()
      expect.soft(loginPosts(), `${testid}: 0 POSTs after keyCode 229 Enter + native form submit`).toHaveLength(0)

      await new Promise((r) => setTimeout(r, 10))

      // 3. defaultPrevented: true Enter + trailing submit -> 0 POSTs
      const consumedEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      consumedEv.preventDefault()
      el.dispatchEvent(consumedEv)
      await Promise.resolve()
      form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
      await flushPromises()
      expect.soft(loginPosts(), `${testid}: 0 POSTs after consumed Enter`).toHaveLength(0)

      await new Promise((r) => setTimeout(r, 10))

      // 4. Real uncomposed Enter submits once and marks defaultPrevented
      const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      el.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, `${testid}: real Enter marks defaultPrevented`).toBe(true)
      expect(loginPosts(), `${testid}: real Enter submits once`).toHaveLength(1)
      w.unmount()
    }

    // 5. After macrotask clears imeSubmitGuard, plain Sign-in button (form submit) submits once
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me') return Promise.reject(Object.assign(new Error('login required'), { status: 401 }))
      if (p === '/api/v1/auth/sessions') return Promise.reject(Object.assign(new Error('unauthorized'), { status: 401 }))
      if (p === '/api/v1/auth/oidc/status') return Promise.resolve({ configured: false })
      if (p === '/api/v1/auth/login')
        return Promise.resolve({ token: 'tor_session_secret', user: USER_SESSION.data.user })
      return Promise.reject(new Error(`unexpected ${p}`))
    })
    const wBtn = mount(LoginView, { attachTo: document.body })
    await flushPromises()
    await wBtn.find('[data-testid="login-handle"]').setValue('alice')
    await wBtn.find('[data-testid="login-password"]').setValue('Secret123!')
    apiMock.mockClear()
    const el = wBtn.find('[data-testid="login-handle"]').element as HTMLInputElement
    const form = wBtn.find('form').element as HTMLFormElement
    el.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true }))
    await new Promise((r) => setTimeout(r, 10))
    form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
    await flushPromises()
    expect(loginPosts(), 'Sign-in button submit succeeds once after macrotask clears imeSubmitGuard').toHaveLength(1)
    wBtn.unmount()
  })
})
