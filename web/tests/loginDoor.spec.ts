/**
 * The SSO front door, SPA half (add-sso-onboarding task 4).
 *
 * The server 302s full-page GET /login into the OIDC flow when single
 * sign-on is configured; the gap was client-side navigation (the
 * auth-guard bounce, the sign-in chip, sign-out), which rendered the
 * local form without a server round-trip. These specs pin the mirror:
 * a plain SPA hop to /login passes through the server door, the
 * ?sso=… landing and the ?local=1 hatch keep the SPA surface, the
 * ?next= resume path rides sanitized (open-redirect table), and a
 * failed probe fails open so the password door never blocks.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const { ssoStatus, loginDoorUrl, resetSsoStatusCache } = await import('@/lib/ssoDoor')
const { installLoginDoorGuard } = await import('@/router/loginDoor')

const replaceSpy = vi.fn()

function mockSso(answer: unknown) {
  apiMock.mockImplementation((p: string) => {
    if (p === '/api/v1/auth/oidc/status') return typeof answer === 'function' ? answer() : Promise.resolve(answer)
    return Promise.reject(new Error(`unexpected call ${p}`))
  })
}

beforeEach(() => {
  resetSsoStatusCache()
  vi.clearAllMocks()
  // jsdom's location cannot navigate; a value override gives the guard
  // a replace() to land on (the auth.spec sso-button precedent)
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: {
      origin: 'http://localhost:5173',
      href: 'http://localhost:5173/',
      assign: vi.fn(),
      replace: replaceSpy,
    },
  })
})

/** a real router over a minimal table: the guard keys on the route
 *  NAME, so home + login is the whole world it needs */
async function buildRouter() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: { render: () => null } },
      { path: '/login', name: 'login', component: { render: () => null }, meta: { bare: true } },
    ],
  })
  installLoginDoorGuard(router)
  await router.push('/')
  await router.isReady()
  return router
}

describe('the shared SSO signal (lib/ssoDoor)', () => {
  it('caches one probe for the page session: two reads, one request', async () => {
    mockSso({ configured: false })
    const a = await ssoStatus()
    const b = await ssoStatus()
    expect(a.configured).toBe(false)
    expect(b.configured).toBe(false)
    expect(apiMock).toHaveBeenCalledTimes(1)
  })

  it('a failed probe fails open (configured=false) and is NOT cached: the next read re-probes', async () => {
    let calls = 0
    apiMock.mockImplementation((p: string) => {
      if (p !== '/api/v1/auth/oidc/status') return Promise.reject(new Error(`unexpected call ${p}`))
      calls += 1
      return calls === 1
        ? Promise.reject(new Error('Testorama is unreachable'))
        : Promise.resolve({ configured: true, issuer: 'https://sso.example.com' })
    })
    const first = await ssoStatus()
    expect(first.configured).toBe(false)
    const second = await ssoStatus()
    expect(second.configured).toBe(true)
    expect(second.issuer).toBe('https://sso.example.com')
    expect(apiMock).toHaveBeenCalledTimes(2)
  })
})

describe('loginDoorUrl (the full-page door address)', () => {
  it('a same-origin resume path rides encoded', () => {
    expect(loginDoorUrl('/projects/demo/testruns')).toBe('/login?next=%2Fprojects%2Fdemo%2Ftestruns')
    expect(loginDoorUrl('/login?next=/runs%2F1')).toBe('/login?next=%2Flogin%3Fnext%3D%2Fruns%252F1')
  })

  it('the landing default and empty next drop the param: the bare door', () => {
    expect(loginDoorUrl('/')).toBe('/login')
    expect(loginDoorUrl('')).toBe('/login')
    expect(loginDoorUrl(undefined)).toBe('/login')
    expect(loginDoorUrl(['/runs/1', '/evil'])).toBe('/login?next=%2Fruns%2F1')
  })

  it('the open-redirect table never rides (scheme-relative, backslash, absolute, scheme)', () => {
    for (const hostile of ['//evil.example/x', '/\\evil.example', '\\evil', 'https://evil.example', 'javascript:alert(1)', '/\t/evil']) {
      expect(loginDoorUrl(hostile)).toBe('/login')
    }
  })
})

describe('the login door guard (router/loginDoor)', () => {
  it('SSO on: a plain SPA hop to /login passes through the server door instead of rendering the form', async () => {
    mockSso({ configured: true, issuer: 'https://sso.example.com' })
    const router = await buildRouter()
    await router.push('/login')
    // navigation canceled: the SPA route never mounts the local form
    expect(router.currentRoute.value.name).toBe('home')
    expect(replaceSpy).toHaveBeenCalledTimes(1)
    expect(replaceSpy).toHaveBeenCalledWith('/login')
  })

  it('the bounce carries its sanitized ?next= through the door', async () => {
    mockSso({ configured: true, issuer: 'https://sso.example.com' })
    const router = await buildRouter()
    // the App.vue onUnauthorized shape: router.push({name:'login', query:{next}})
    await router.push({ name: 'login', query: { next: '/projects/demo/testruns' } })
    expect(router.currentRoute.value.name).toBe('home')
    expect(replaceSpy).toHaveBeenCalledWith('/login?next=%2Fprojects%2Fdemo%2Ftestruns')
  })

  it('an open-redirect ?next= never rides: the bare door, the issuer chain stays config-only', async () => {
    mockSso({ configured: true, issuer: 'https://sso.example.com' })
    const router = await buildRouter()
    await router.push({ name: 'login', query: { next: '//evil.example/x' } })
    expect(replaceSpy).toHaveBeenCalledWith('/login')
  })

  it('?sso=ok (the callback landing) renders the SPA surface, never bounces back to the issuer, and probes nothing', async () => {
    mockSso({ configured: true, issuer: 'https://sso.example.com' })
    const router = await buildRouter()
    await router.push('/login?sso=ok')
    expect(router.currentRoute.value.name).toBe('login')
    expect(replaceSpy).not.toHaveBeenCalled()
    expect(apiMock).not.toHaveBeenCalled()
  })

  it('?local=1 (the hatch) renders the SPA surface without a probe', async () => {
    mockSso({ configured: true, issuer: 'https://sso.example.com' })
    const router = await buildRouter()
    await router.push('/login?local=1')
    expect(router.currentRoute.value.name).toBe('login')
    expect(replaceSpy).not.toHaveBeenCalled()
    expect(apiMock).not.toHaveBeenCalled()
  })

  it('a non-1 local param is not the hatch (the server reads local == "1" only)', async () => {
    mockSso({ configured: true, issuer: 'https://sso.example.com' })
    const router = await buildRouter()
    await router.push('/login?local=yes')
    expect(router.currentRoute.value.name).toBe('home')
    expect(replaceSpy).toHaveBeenCalledWith('/login')
  })

  it('SSO off: the SPA surface renders as before, no full-page redirect', async () => {
    mockSso({ configured: false })
    const router = await buildRouter()
    await router.push('/login')
    expect(router.currentRoute.value.name).toBe('login')
    expect(replaceSpy).not.toHaveBeenCalled()
  })

  it('a failed probe fails open: the password door renders (never blocked by a broken probe)', async () => {
    apiMock.mockRejectedValue(new Error('Testorama is unreachable'))
    const router = await buildRouter()
    await router.push('/login')
    expect(router.currentRoute.value.name).toBe('login')
    expect(replaceSpy).not.toHaveBeenCalled()
  })

  it('one probe serves every hop: the second navigation rides the page-session cache', async () => {
    mockSso({ configured: false })
    const router = await buildRouter()
    await router.push('/login')
    await router.push('/')
    await router.push('/login')
    expect(router.currentRoute.value.name).toBe('login')
    expect(apiMock).toHaveBeenCalledTimes(1)
    expect(replaceSpy).not.toHaveBeenCalled()
  })
})
