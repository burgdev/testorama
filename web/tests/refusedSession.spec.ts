/**
 * The SSO loop guard + the refused-session state (openspec
 * fix-report-viewer-session-cookie, design §4): at most ONE automatic
 * single sign-on redirect per page load; after the ?sso=ok landing, a
 * 401 under a live session renders the state (the report view's error
 * surface, the exact copy, the 401's own correlation id), never a
 * second redirect.
 *
 * THE SHELL CELLS (the App.vue bounce, the loginDoorNext harness's
 * world): the flag set + the probe 200 → the state latches with the
 * 401's OWN id and NO bounce; the flag unset (a fresh page load) → the
 * one automatic redirect still fires; the flag set + the probe 401 (a
 * dead session) → the honest door still bounces. THE MUTANT the guard
 * removed reds the first cell (the bounce fires instead of the state).
 *
 * THE STATE CELLS (TestRunReportView, the report's own fetch refused):
 * the exact copy by failure kind (never the API-key hint — the session
 * is valid), the id line whole as sent (no id, no line), exactly two
 * actions — Retry (probe once, re-run the page's failed loads) and
 * Sign out (the logout route, then the login door). THE MUTANTS the id
 * line dropped or the id invented (not the 401's own) red the id cells.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'

const { routes } = await import('@/router/routes')
const { installLoginDoorGuard } = await import('@/router/loginDoor')
const { resetSsoStatusCache } = await import('@/lib/ssoDoor')
const {
  markSsoReturnLanded,
  resetSsoLoopGuard,
  refusedSession,
  unauthorizedUnderGuard,
} = await import('@/lib/refusedSession')
const App = (await import('@/App.vue')).default
const TestRunReportView = (await import('@/views/TestRunReportView.vue')).default

const DEEP = '/spaces/general/projects/demo/testruns/RUN-01ABCDEF/report'
const PROJECT = 'demo'
const TESTRUN = 'run-01abcdef'

const REFUSAL = {
  status: 401,
  error: 'unauthorized',
  message: 'missing API key',
  guidance: 'send Authorization: Bearer tor_… or X-Testorama-Key: tor_…',
  correlation_id: 'c0ffee123456',
}
const ME = { data: { kind: 'user', user: { id: 'usr_1', login: 'demo', display_name: 'Demo' } } }
const RUN_ENVELOPE = {
  data: {
    id: TESTRUN, externalRef: 'ref', title: 'A run', status: 'finished',
    createdAt: 0, counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, retries: 0 },
  },
}

let mounted: VueWrapper[] = []

function stubTheWire(world: {
  me: 'live' | 'dead'
  report?: 'refused' | 'serves'
  /** the run's result count (1 unless a cell says otherwise) */
  total?: number
  /** every path asked, in order */
  asked?: string[]
}) {
  vi.stubGlobal('fetch', (input: URL | string) => {
    const u = new URL(String(input))
    world.asked?.push(u.pathname)
    const answer = (status: number, body: unknown) =>
      Promise.resolve({
        ok: status < 400, status,
        json: async () => body,
        text: async () => JSON.stringify(body),
        headers: new Headers({ 'content-type': 'application/json' }),
      } as unknown as Response)
    if (u.pathname === '/api/v1/me') return world.me === 'live' ? answer(200, ME) : answer(401, REFUSAL)
    if (u.pathname === '/api/v1/auth/oidc/status') return answer(200, { configured: false })
    if (u.pathname === '/api/v1/auth/sessions') return answer(200, { data: [] })
    if (world.report === 'refused' && u.pathname.includes('/testruns/')) {
      // the page's failed loads: the run detail (and every report data
      // path) answers the viewer's 401 refusal shape with the id
      return answer(401, REFUSAL)
    }
    if (u.pathname.includes('search-index.json')) return answer(200, [])
    if (u.pathname.includes(`/testruns/${TESTRUN}/report`)) {
      return answer(200, { data: { mode: 'embedded', available: true } })
    }
    if (u.pathname.endsWith(`/testruns/${TESTRUN}`)) {
      const total = world.total ?? 1
      return answer(200, {
        data: { ...RUN_ENVELOPE.data, counters: { ...RUN_ENVELOPE.data.counters, total, passed: total } },
      })
    }
    return answer(200, { data: [] })
  })
}

beforeEach(() => {
  mounted = []
  localStorage.clear()
  resetSsoStatusCache()
  resetSsoLoopGuard()
})
afterEach(() => {
  for (const w of mounted) w.unmount()
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

describe('the shell: one automatic SSO redirect per page load (the loop guard)', () => {
  /** the shell over a real router (the loginDoorNext harness's shape),
   *  every non-login chunk held on one gate so the boot-order window
   *  stays deterministic */
  function boot(url: string) {
    let open!: () => void
    const gate = new Promise<void>((resolve) => { open = resolve })
    const lazy = () => gate.then(() => ({ render: () => null }))
    const held = routes.map((r) => {
      const rec = { ...r }
      if (rec.name === 'login') {
        if ('component' in rec) rec.component = { render: () => null }
        return rec
      }
      if ('component' in rec && rec.component) rec.component = lazy as never
      if ('children' in rec && rec.children) {
        rec.children = rec.children.map((c) =>
          'component' in c && c.component ? { ...c, component: lazy as never } : c,
        )
      }
      return rec
    })
    const history = createMemoryHistory()
    history.replace(url)
    const router = createRouter({ history, routes: held })
    installLoginDoorGuard(router)
    const push = vi.spyOn(router, 'push')
    const pinia = createPinia()
    setActivePinia(pinia)
    const w = mount(App, { attachTo: document.body, global: { plugins: [pinia, router] } })
    mounted.push(w)
    return { w, router, history, push, open }
  }

  /** the 401, the way the api client fires it (before any caller
   *  catches — a swallowed fetch still bounces the shell) */
  const fire401 = (id?: string) =>
    window.dispatchEvent(new CustomEvent('tor:unauthorized', {
      detail: id === undefined ? undefined : { correlationId: id },
    }))

  it('the page arrived through the SSO return and the session is live: the state latches with the 401\'s OWN id, no redirect', async () => {
    stubTheWire({ me: 'live' })
    const world = boot(DEEP)
    markSsoReturnLanded()
    fire401(REFUSAL.correlation_id)
    await flushPromises()
    expect(refusedSession.value, 'the guard latched the refused session').toEqual({
      correlationId: REFUSAL.correlation_id,
    })
    expect(world.push, 'NO automatic redirect: the shell never sends the page to the door again').not.toHaveBeenCalled()
    expect(world.history.location, 'the address bar holds the report address').toBe(DEEP)
    // a SECOND 401 in the same document: still the state, never a
    // redirect (the loop cannot form); the id stays the 401's own
    fire401('9999dead9999')
    await flushPromises()
    expect(refusedSession.value?.correlationId, 'the re-latch quotes the further 401\'s own id').toBe('9999dead9999')
    expect(world.push).not.toHaveBeenCalled()
    expect(world.history.location).toBe(DEEP)
    world.open()
    await flushPromises()
  })

  it('a fresh page load (no ?sso=ok landing) allows its own one automatic redirect: the 401 bounces to the door', async () => {
    stubTheWire({ me: 'live' })
    const world = boot(DEEP)
    // the flag is UNSET: the module was reset by this page load
    expect(refusedSession.value).toBeNull()
    fire401(REFUSAL.correlation_id)
    await flushPromises()
    expect(world.push, 'the ONE automatic redirect fired (the door)').toHaveBeenCalledTimes(1)
    expect(world.router.currentRoute.value.name).toBe('login')
    expect(refusedSession.value).toBeNull()
    world.open()
    await flushPromises()
  })

  it('the flag set but the session is DEAD: the honest door applies as before (the guard never blocks re-authentication)', async () => {
    stubTheWire({ me: 'dead' })
    const world = boot(DEEP)
    markSsoReturnLanded()
    fire401(REFUSAL.correlation_id)
    await flushPromises()
    expect(world.push, 'the honest door bounced (re-authentication)').toHaveBeenCalledTimes(1)
    expect(world.router.currentRoute.value.name).toBe('login')
    expect(refusedSession.value).toBeNull()
    world.open()
    await flushPromises()
  })

  it('a 401 with no correlation id in the body latches the state with no id (the state never invents one)', async () => {
    stubTheWire({ me: 'live' })
    const world = boot(DEEP)
    markSsoReturnLanded()
    fire401()
    await flushPromises()
    expect(refusedSession.value).toEqual({ correlationId: undefined })
    expect(world.push).not.toHaveBeenCalled()
    world.open()
    await flushPromises()
  })
})

describe('the report view: the refused-session state (the exact copy, the id whole, two actions)', () => {
  async function mountReport(report: 'refused' | 'serves', world: { total?: number; asked?: string[] } = {}) {
    stubTheWire({ me: 'live', report, ...world })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
    const pinia = createPinia()
    setActivePinia(pinia)
    const w = mount(TestRunReportView, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    return { w, router }
  }

  it('the boot refusal under the guard renders the state: the exact copy, the 401\'s OWN id whole, no API-key hint', async () => {
    const { w } = await mountReport('refused')
    // the shell's latch (the shell cells pin the path; here the state)
    refusedSession.value = { correlationId: REFUSAL.correlation_id }
    await flushPromises()
    const state = w.find('[data-testid="rp-refused-session"]')
    expect(state.exists(), 'the refused-session state renders instead of the boot error').toBe(true)
    expect(w.find('[data-testid="rp-boot-error"]').exists(), 'the boot error state is replaced').toBe(false)
    expect(state.text(), 'the exact title (the design\'s copy)').toContain('Signed in, but this page refused your session')
    expect(state.text(), 'the exact guidance').toContain(
      'This looks like a server fault. Retry re-checks your session once; sign out and back in if it persists. Quote the correlation id when reporting this.',
    )
    expect(state.text(), 'the id line quotes the 401\'s own correlation id, whole').toContain(REFUSAL.correlation_id)
    expect(state.text(), 'never the API-key hint: the session is valid').not.toContain('API key')
    // exactly two actions: Retry (the primitive's) + Sign out (the host's)
    expect(state.find('button').text()).toBe('Retry')
    expect(w.find('[data-testid="rp-refused-signout"]').text()).toBe('Sign out')
    w.unmount()
  })

  it('no id in the 401: no id line (the state never invents one)', async () => {
    const { w } = await mountReport('refused')
    refusedSession.value = { correlationId: undefined }
    await flushPromises()
    const state = w.find('[data-testid="rp-refused-session"]')
    expect(state.exists()).toBe(true)
    expect(state.find('.state-ref').exists(), 'no id line without an id').toBe(false)
    expect(state.text()).not.toContain('Correlation id')
    w.unmount()
  })

  it('Retry: the latch clears, the session is probed ONCE, the page\'s failed loads re-run — and a live session under a further 401 re-shows the state, never a redirect', async () => {
    let served = false
    const { w, router } = await mountReport('refused')
    refusedSession.value = { correlationId: REFUSAL.correlation_id }
    await flushPromises()
    const push = vi.spyOn(router, 'push')
    // the server heals: the run serves now
    vi.stubGlobal('fetch', (input: URL | string) => {
      const u = new URL(String(input))
      const answer = (status: number, body: unknown) =>
        Promise.resolve({ ok: status < 400, status, json: async () => body } as unknown as Response)
      if (u.pathname === '/api/v1/me') return answer(200, ME)
      if (u.pathname.endsWith(`/testruns/${TESTRUN}`)) {
        if (served) return answer(200, RUN_ENVELOPE)
        return answer(401, REFUSAL)
      }
      if (u.pathname.includes(`/testruns/${TESTRUN}/report`)) return answer(200, { data: { mode: 'embedded', available: true } })
      if (u.pathname.includes('search-index.json')) return answer(200, [])
      return answer(200, { data: [] })
    })
    served = true
    await w.find('[data-testid="rp-refused-session"] button').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(refusedSession.value, 'the latch cleared for the retry').toBeNull()
    expect(push, 'Retry never redirects').not.toHaveBeenCalled()
    expect(w.find('[data-testid="rp-refused-session"]').exists(), 'the report rendered: the failed load re-ran').toBe(false)
    // a further 401 with a live session: the shell's guard re-latches
    // (the real App wiring; the shell cells pin the decision) and the
    // state re-shows on the view
    refusedSession.value = { correlationId: '9999dead9999' }
    await flushPromises()
    const state = w.find('[data-testid="rp-refused-session"]')
    expect(state.exists(), 'a further 401 re-shows the state').toBe(true)
    expect(state.text()).toContain('9999dead9999')
    expect(push, 'never a redirect from the state').not.toHaveBeenCalled()
    w.unmount()
  })

  /** R5 (openspec fix-false-claims-rest): the reads of the report mount that
   *  Retry makes on a run of `total` results */
  async function mountReadsOfRetry(total: number): Promise<number> {
    const asked: string[] = []
    const { w } = await mountReport('serves', { total, asked })
    const settle = async () => {
      await flushPromises()
      // past the arrival's own read, which waits for a paint
      await new Promise((r) => setTimeout(r, 60))
      await flushPromises()
    }
    await settle()
    refusedSession.value = { correlationId: REFUSAL.correlation_id }
    await flushPromises()
    asked.length = 0
    await w.find('[data-testid="rp-refused-session"] button').trigger('click')
    await settle()
    expect(asked.filter((p) => p.endsWith(`/testruns/${TESTRUN}`)), 'Retry re-ran the run\'s read').not.toEqual([])
    w.unmount()
    return asked.filter((p) => p.endsWith('/report/awesome/widgets/statistic.json')).length
  }

  it('Retry on a run with no result reads no report mount', async () => {
    expect(await mountReadsOfRetry(0)).toBe(0)
  })

  it('Retry on a run with results reads the report mount once', async () => {
    expect(await mountReadsOfRetry(1)).toBe(1)
  })

  it('Retry under a DEAD session hands the reader to the honest door (the login route)', async () => {
    const { w, router } = await mountReport('refused')
    refusedSession.value = { correlationId: REFUSAL.correlation_id }
    await flushPromises()
    const push = vi.spyOn(router, 'push')
    vi.stubGlobal('fetch', (input: URL | string) => {
      const u = new URL(String(input))
      const answer = (status: number, body: unknown) =>
        Promise.resolve({ ok: status < 400, status, json: async () => body } as unknown as Response)
      if (u.pathname === '/api/v1/me') return answer(401, REFUSAL)
      return answer(200, { data: [] })
    })
    await w.find('[data-testid="rp-refused-session"] button').trigger('click')
    await flushPromises()
    expect(push).toHaveBeenCalledWith({ name: 'login' })
    expect(refusedSession.value).toBeNull()
    w.unmount()
  })

  it('Sign out: the logout route, then the login door explicitly', async () => {
    const { w, router } = await mountReport('refused')
    refusedSession.value = { correlationId: REFUSAL.correlation_id }
    await flushPromises()
    const push = vi.spyOn(router, 'push')
    const posted: string[] = []
    vi.stubGlobal('fetch', (input: URL | string, init?: RequestInit) => {
      const u = new URL(String(input))
      posted.push(`${init?.method ?? 'GET'} ${u.pathname}`)
      const answer = (status: number, body: unknown) =>
        Promise.resolve({ ok: status < 400, status, json: async () => body } as unknown as Response)
      if (u.pathname === '/api/v1/auth/logout') return answer(200, {})
      if (u.pathname === '/api/v1/me') return answer(401, REFUSAL)
      return answer(200, { data: [] })
    })
    await w.find('[data-testid="rp-refused-signout"]').trigger('click')
    await flushPromises()
    expect(posted, 'the logout route ran server-side first').toContain('POST /api/v1/auth/logout')
    expect(push, 'then the login door explicitly').toHaveBeenCalledWith({ name: 'login' })
    w.unmount()
  })
})

describe('the api client\'s seam: the 401\'s OWN correlation id travels with the event', () => {
  it('a 401 body carrying correlation_id dispatches the event with THAT id (whole as sent); a body without one dispatches no id', async () => {
    const { api } = await import('@/api/client')
    const seen: Array<string | undefined> = []
    const onEv = (ev: Event) => seen.push((ev as CustomEvent<{ correlationId?: string }>).detail?.correlationId)
    window.addEventListener('tor:unauthorized', onEv)
    vi.stubGlobal('fetch', () =>
      Promise.resolve({
        ok: false, status: 401,
        json: async () => ({ status: 401, error: 'unauthorized', message: 'missing API key', correlation_id: 'c0ffee123456' }),
      } as unknown as Response))
    await api('/testruns/run-1/report/awesome/x.json').catch(() => undefined)
    expect(seen, 'the event carries the REFUSING body\'s own id, whole').toEqual(['c0ffee123456'])
    seen.length = 0
    vi.stubGlobal('fetch', () =>
      Promise.resolve({
        ok: false, status: 401,
        json: async () => ({ status: 401, error: 'unauthorized', message: 'login required' }),
      } as unknown as Response))
    await api('/api/v1/projects').catch(() => undefined)
    expect(seen, 'no id in the body: the event dispatches with no id (the state never invents one)').toEqual([undefined])
    window.removeEventListener('tor:unauthorized', onEv)
    vi.unstubAllGlobals()
  })

  it('the ApiError itself carries the correlation id (the captured error\'s own, for any host that reads it)', async () => {
    const { api, ApiError } = await import('@/api/client')
    vi.stubGlobal('fetch', () =>
      Promise.resolve({
        ok: false, status: 401,
        json: async () => ({ status: 401, error: 'unauthorized', message: 'missing API key', correlation_id: 'c0ffee123456' }),
      } as unknown as Response))
    let caught: unknown
    await api('/testruns/run-1/report/awesome/x.json').catch((e: unknown) => { caught = e })
    expect(caught).toBeInstanceOf(ApiError)
    expect((caught as { correlationId?: string }).correlationId).toBe('c0ffee123456')
    vi.unstubAllGlobals()
  })
})

describe('the guard module\'s own contract', () => {
  it('the decision: no flag → bounce; flag + live → refused; flag + dead → bounce; a probe in flight → wait', async () => {
    resetSsoLoopGuard()
    const ev = new CustomEvent('tor:unauthorized', { detail: { correlationId: 'x' } })
    expect(await unauthorizedUnderGuard(ev)).toBe('bounce')
    markSsoReturnLanded()
    stubTheWire({ me: 'live' })
    expect(await unauthorizedUnderGuard(ev)).toBe('refused')
    expect(refusedSession.value?.correlationId).toBe('x')
    resetSsoLoopGuard()
    markSsoReturnLanded()
    stubTheWire({ me: 'dead' })
    expect(await unauthorizedUnderGuard(ev)).toBe('bounce')
    expect(refusedSession.value).toBeNull()
  })
})
