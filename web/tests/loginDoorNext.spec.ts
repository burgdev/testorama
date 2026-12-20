/**
 * The login door keeps ?next= through the boot-order 401 (openspec
 * fix-login-door-next-lost).
 *
 * THE WINDOW. On a hard load the router's current route is its START
 * location (name undefined, fullPath "/") until the FIRST navigation
 * settles — after the route chunk's import and the guards. The shell
 * (App.vue) mounts before that and probes /api/v1/me at once. A 401
 * answering inside the window reached the shell's unauthorized handler
 * while `route` was still START: the handler's own guards read
 * `name: undefined` ("not the login route → bounce") and `fullPath: "/"`
 * (the landing default → no next), and the reader's deep link was lost —
 * the door opened bare, on single-sign-on servers through the full-page
 * pass-through, on the others through the SPA form.
 *
 * THE LAW. The handler reads the reader's ADDRESS — the router's own
 * history location, resolved through the router, synchronously — the one
 * place it is known before the router has a route: the bounce fires at
 * the 401 (it never waits for a chunk the reader will not see) and
 * carries the address in ?next= through safeNext, exactly as the in-app
 * bounce always has. The login door's own addresses (the callback
 * landing, the hatch, ?next=) are never bounced.
 *
 * THE PIN. The REAL shell over a REAL router whose first navigation is
 * parked on a HELD chunk (the lazy component answers when the test opens
 * the gate), the REAL api client over a stubbed fetch: the race, made
 * deterministic. The address the browser was given is the history's
 * location before the router installs (what `install` navigates to).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type RouteRecordRaw, type Router } from 'vue-router'

const { installLoginDoorGuard } = await import('@/router/loginDoor')
const { routes } = await import('@/router/routes')
const { resetSsoStatusCache } = await import('@/lib/ssoDoor')
const App = (await import('@/App.vue')).default

/** a real deep link (routes.ts: the report route's own path shape) */
const DEEP = '/spaces/general/projects/demo/testruns/RUN-01ABCDEF/report?show=hidden#result-7'
/** the journey's login-door address (error-copy-by-kind.e2e.ts) */
const CALLBACK = '/login?sso=err&reason=no-account'

const REFUSED = { status: 401, error: 'unauthorized', message: 'login required' }
const ANONYMOUS = { data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } }

let mounted: VueWrapper[] = []

/** the REAL api client over a stubbed wire: whoami answers 401 (or 200
 *  anonymous), the SSO probe answers off, everything else an empty list */
function stubTheWire(whoami: 'refused' | 'anonymous') {
  vi.stubGlobal('fetch', (input: URL | string) => {
    const path = new URL(String(input)).pathname
    const answer = (status: number, body: unknown) =>
      Promise.resolve({ ok: status < 400, status, json: async () => body } as unknown as Response)
    if (path === '/api/v1/me') return whoami === 'refused' ? answer(401, REFUSED) : answer(200, ANONYMOUS)
    if (path === '/api/v1/auth/oidc/status') return answer(200, { configured: false })
    return answer(200, { data: [] })
  })
}

/** the real route table with every chunk held on one lazy loader: the
 *  names, paths, redirects and meta the shell resolves against are the
 *  product's; only the components' import answers to the gate. The
 *  login route alone is never held: the door itself must be able to
 *  open (its view is the product's; here a bare component) */
function heldChunks(records: RouteRecordRaw[], lazy: () => Promise<unknown>): RouteRecordRaw[] {
  return records.map((r) => {
    const rec: RouteRecordRaw = { ...r }
    if (rec.name === 'login') {
      if ('component' in rec) rec.component = { render: () => null }
      return rec
    }
    if ('component' in rec && rec.component) rec.component = lazy as never
    if ('components' in rec && rec.components) {
      rec.components = Object.fromEntries(Object.keys(rec.components).map((k) => [k, lazy])) as never
    }
    if (rec.children) rec.children = heldChunks(rec.children, lazy)
    return rec
  })
}

/** the shell over a real router: the history holds the address the
 *  browser was given BEFORE the router installs (the install's own
 *  push reads it), and every route's chunk is held on one gate */
function boot(url: string, whoami: 'refused' | 'anonymous' = 'refused') {
  stubTheWire(whoami)
  let open!: () => void
  let chunkLanded = false
  const gate = new Promise<void>((resolve) => { open = resolve })
  const lazy = () => gate.then(() => { chunkLanded = true; return { render: () => null } })
  const history = createMemoryHistory()
  history.replace(url)
  const router = createRouter({ history, routes: heldChunks(routes, lazy) })
  installLoginDoorGuard(router)
  const push = vi.spyOn(router, 'push')
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(App, { attachTo: document.body, global: { plugins: [pinia, router] } })
  mounted.push(w)
  return { w, router, history, push, open, chunkLanded: () => chunkLanded }
}

beforeEach(() => {
  mounted = []
  localStorage.clear()
  resetSsoStatusCache()
})
afterEach(() => {
  for (const w of mounted) w.unmount()
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

/** the bounce's landing: the route the router settled on */
function landing(router: Router) {
  const route = router.currentRoute.value
  return { name: route.name, fullPath: route.fullPath, next: route.query.next }
}

/** the door with the deep link in ?next= — the router's own spelling of
 *  the address (the query's encoding is the router's, never the pin's) */
function theDoorWith(router: Router, next: string) {
  return router.resolve({ name: 'login', query: { next } }).fullPath
}

describe('the boot-order 401: the door keeps the deep link', () => {
  it('a 401 answering before the first navigation settles bounces to the door WITH the address in ?next= — and never waits for the chunk', async () => {
    const world = boot(DEEP)
    await flushPromises()
    // the chunk is still in flight: the first navigation has not settled
    expect(world.chunkLanded()).toBe(false)
    const door = theDoorWith(world.router, DEEP)
    expect(world.router.currentRoute.value.name).toBe('login')
    expect(world.router.currentRoute.value.query.next).toBe(DEEP)
    expect(world.history.location).toBe(door)
    expect(world.push).toHaveBeenCalledTimes(1)
    // the chunk lands after the bounce: the superseded first navigation
    // changes nothing — the door holds, the deep link rides
    world.open()
    await flushPromises()
    expect(landing(world.router)).toEqual({ name: 'login', fullPath: door, next: DEEP })
    expect(world.history.location).toBe(door)
    expect(world.push).toHaveBeenCalledTimes(1)
  })

  it('a hard load of the login page is never bounced: the 401 there is the door\'s own probe (the callback landing keeps its address)', async () => {
    const world = boot(CALLBACK)
    await flushPromises()
    expect(world.chunkLanded()).toBe(false)
    expect(world.push).not.toHaveBeenCalled()
    world.open()
    await flushPromises()
    expect(world.push).not.toHaveBeenCalled()
    expect(landing(world.router)).toEqual({ name: 'login', fullPath: CALLBACK, next: undefined })
    expect(world.history.location).toBe(CALLBACK)
  })

  it('the hatch and a bare ?next= on the login page are the door\'s own addresses too', async () => {
    for (const url of ['/login?local=1', '/login?next=%2Fspaces%2Fgeneral%2Fprojects%2Fdemo%2Ftestruns']) {
      const world = boot(url)
      await flushPromises()
      world.open()
      await flushPromises()
      expect(world.push, url).not.toHaveBeenCalled()
      expect(world.history.location, url).toBe(url)
      world.w.unmount()
    }
  })

  it('the root (the landing default) still bounces to the bare door: no next=/', async () => {
    const world = boot('/')
    await flushPromises()
    expect(landing(world.router)).toEqual({ name: 'login', fullPath: '/login', next: undefined })
    expect(world.history.location).toBe('/login')
  })

  it('a hostile address never rides: the door opens bare (safeNext stays in the path)', async () => {
    // the forms a URL bar can hand the history (the path of
    // https://host//evil.example/x is //evil.example/x) and the folds
    // safeNext judges anyway
    for (const hostile of ['//evil.example/x', '/\\evil.example', '/\t/evil.example']) {
      const world = boot(hostile)
      await flushPromises()
      expect(world.router.currentRoute.value.name, hostile).toBe('login')
      expect(world.router.currentRoute.value.query.next, hostile).toBeUndefined()
      expect(world.history.location, hostile).toBe('/login')
      world.w.unmount()
    }
  })
})

describe('the in-app bounce (the router ready): unchanged', () => {
  it('a 401 after the first navigation settled carries the route the reader is ON — where they navigated, not where they booted', async () => {
    const world = boot(DEEP, 'anonymous')
    await flushPromises()
    world.open()
    await flushPromises()
    expect(world.router.currentRoute.value.name).toBe('testrun-report')
    // the reader moves on inside the app, then a view's request answers
    // 401 (the real client dispatches the event)
    await world.router.push('/spaces/general/projects/demo/testruns?filter=failed')
    await flushPromises()
    expect(world.push).toHaveBeenCalledTimes(1)
    const where = '/spaces/general/projects/demo/testruns?filter=failed'
    window.dispatchEvent(new CustomEvent('tor:unauthorized'))
    await flushPromises()
    const door = theDoorWith(world.router, where)
    expect(landing(world.router)).toEqual({ name: 'login', fullPath: door, next: where })
    // on the login route the handler is a no-op: no second bounce, no loop
    window.dispatchEvent(new CustomEvent('tor:unauthorized'))
    await flushPromises()
    expect(world.push).toHaveBeenCalledTimes(2)
    expect(world.history.location).toBe(door)
  })
})
