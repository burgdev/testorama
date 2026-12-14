/**
 * dashboardsStore (add-dashboard-refactoring §2.3–2.4, slice B): the
 * resolution rules, VERBATIM from the design:
 *
 *   tabs      = user.tabs ?? project.dashboard_tabs ?? [project boards by
 *               position, then the caller's personal boards by position],
 *               filtered to visible ids; the default board always leads
 *   defaultId = user.default ?? project.default_dashboard ?? tabs[0] ?? null
 *   landing   = session last-viewed if visible (the within-session
 *               return), else defaultId (a fresh landing is ALWAYS the
 *               default)
 *
 * plus the prefs laws: stale ids skipped at read + pruned on the next
 * write, the local-mirror fallback when /me/prefs is refused, and the
 * LRU eviction under the server's 4 KiB value cap.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'

const apiMock = vi.fn()
// the store now branches on `err instanceof ApiError` for the plane
// policy — the mock must export the SAME class identity the store imports
vi.mock('@/api/client', () => {
  class ApiError extends Error {
    status: number
    constructor(status: number, message: string) {
      super(message)
      this.status = status
    }
  }
  return {
    api: (...a: unknown[]) => apiMock(...a),
    ApiError,
    storedKey: () => '',
    storeKey: () => {},
  }
})

const { useDashboardsStore, USER_PREF_KEY, PROJECT_TABS_KEY } = await import('@/stores/dashboards')
const { ApiError } = await import('@/api/client')
import type { Dashboard, Widget } from '@/api/types'

const WIDGETS: Widget[] = [{ id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 3, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } }]

function board(id: string, scope: 'project' | 'personal', position: number, name = id): Dashboard {
  return { id, name, scope, position, doc: { version: 1, name, widgets: WIDGETS }, createdAt: 1, updatedAt: 1 }
}

const BOARDS = [
  board('p2', 'project', 1, 'Mobile'),
  board('p1', 'project', 0, 'Health'),
  board('me2', 'personal', 1, 'Perf'),
  board('me1', 'personal', 0, 'Nightly'),
]

/** one GET-world: list + templates + settings rows + prefs rows.
 *  R1: the `dashboards` pref rides the prefs STORE — the world seeds a
 *  signed-in auth (the engine GETs /me/prefs itself) unless the test
 *  asks for the anonymous/local plane. */
function world(opts: {
  boards?: Dashboard[]
  projectDefault?: string
  projectTabs?: string[]
  userPrefs?: unknown
  prefsFail?: boolean
  prefsBlip?: boolean
  auth?: 'user' | 'anonymous'
}) {
  localStorage.clear()
  sessionStorage.clear()
  const auth = useAuthStore()
  if (opts.auth === 'anonymous') {
    auth.$patch({ status: 'anonymous', profile: { kind: 'anonymous', id: 'anonymous', name: 'anonymous', scopes: [], projects: [] } as never })
  } else {
    auth.$patch({
      status: 'user',
      profile: { user: { id: 'u1', login: 'ada', display_name: 'Ada', is_admin: false } } as never,
    })
  }
  apiMock.mockImplementation((p: string, o?: { method?: string }) => {
    if (p === '/api/v1/me/prefs' && o?.method === 'PUT') return Promise.resolve({ data: [] })
    if (p === '/api/v1/me/prefs') {
      // a REFUSED read is an auth refusal — under the prefs engine the
      // LOCAL plane is an identity state (anonymous / principal), not
      // an HTTP failure; the 403 shape stays for the none-mode walls
      if (opts.prefsFail) return Promise.reject(new ApiError(403, 'forbidden', 'forbidden'))
      // a transient BLIP (500): the prefs engine keeps the bucket and
      // marks writes pending — the dashboards layer still resolves
      if (opts.prefsBlip) return Promise.reject(new ApiError(500, 'boom', 'internal'))
      return Promise.resolve({ data: opts.userPrefs === undefined ? [] : [{ key: USER_PREF_KEY, value: opts.userPrefs }] })
    }
    if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
    if (p.endsWith('/settings'))
      return Promise.resolve({
        data: [
          ...(opts.projectDefault ? [{ key: 'default_dashboard', value: opts.projectDefault }] : []),
          ...(opts.projectTabs ? [{ key: PROJECT_TABS_KEY, value: opts.projectTabs }] : []),
        ],
      })
    if (p.endsWith('/dashboards')) return Promise.resolve({ data: opts.boards ?? BOARDS })
    if (p.includes('/dashboards/')) return Promise.resolve({ data: opts.boards?.[0] ?? BOARDS[0] })
    return Promise.resolve({ data: [] })
  })
}

/** the prefs engine coalesces writes 400ms — the PUT-assertion tests
 *  wait out one window */
const flushWrites = () => new Promise((r) => setTimeout(r, 460))

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  localStorage.clear()
  sessionStorage.clear()
})

describe('resolution: tabs / defaultId / landing (design 2.4)', () => {
  it('no prefs at all: project boards by position, then personal by position', async () => {
    world({})
    const store = useDashboardsStore()
    await store.load('demo')
    // project boards sorted by position (p1 then p2), then personal (me1, me2)
    expect(store.tabs('demo')).toEqual(['p1', 'p2', 'me1', 'me2'])
  })

  it('project dashboard_tabs override the default order (stale ids skipped)', async () => {
    world({ projectTabs: ['me2', 'p1', 'ghost'] })
    const store = useDashboardsStore()
    await store.load('demo')
    expect(store.tabs('demo')).toEqual(['me2', 'p1'])
  })

  it('user.tabs outrank the project tabs; the default board always leads', async () => {
    world({ projectTabs: ['p1'], userPrefs: { demo: { tabs: ['me1', 'p2'] } }, projectDefault: 'p2' })
    const store = useDashboardsStore()
    await store.load('demo')
    // user order wins over project.dashboard_tabs; the project default
    // (p2) moves to the front (design 2.2: the default is always first)
    expect(store.tabs('demo')).toEqual(['p2', 'me1'])
  })

  it('defaultId = user.default ?? project.default_dashboard ?? tabs[0]', async () => {
    world({ userPrefs: { demo: { default: 'me1' } }, projectDefault: 'p2' })
    const store = useDashboardsStore()
    await store.load('demo')
    expect(store.defaultId('demo')).toBe('me1')
  })

  it('a STALE user default falls through to the project default, then tabs[0]', async () => {
    const store = useDashboardsStore()
    // stale user default
    world({ userPrefs: { demo: { default: 'ghost' } }, projectDefault: 'p2' })
    await store.load('demo')
    expect(store.defaultId('demo')).toBe('p2')
    // both stale → the first tab
    world({ userPrefs: { demo: { default: 'ghost' } }, projectDefault: 'gone' })
    const store2 = useDashboardsStore()
    store2.$reset()
    await store2.load('demo')
    expect(store2.defaultId('demo')).toBe('p1')
    expect(store2.tabs('demo')).toEqual(['p1', 'p2', 'me1', 'me2'])
  })

  it('no boards at all: defaultId null, tabs empty (the shell shows the picker)', async () => {
    world({ boards: [] })
    const store = useDashboardsStore()
    await store.load('demo')
    expect(store.defaultId('demo')).toBeNull()
    expect(store.tabs('demo')).toEqual([])
  })

  it('landing: a fresh session lands on defaultId; the session mirror restores', async () => {
    world({ projectDefault: 'p2' })
    const store = useDashboardsStore()
    await store.load('demo')
    // fresh: no session mirror → the default, always ("default" means it)
    expect(store.landingId('demo')).toBe('p2')
    // within-session return: the mirror restores the last-viewed board
    sessionStorage.setItem('testorama.dash.demo.last', 'me1')
    expect(store.landingId('demo')).toBe('me1')
    // a STALE mirror id (deleted / invisible) never restores
    sessionStorage.setItem('testorama.dash.demo.last', 'ghost')
    expect(store.landingId('demo')).toBe('p2')
  })

  it('landing (user ruling 1, add-ux-overhaul): NO cross-session restore — a fresh session lands on defaultId even when the legacy localStorage mirror names another board', async () => {
    world({ projectDefault: 'p2' })
    const store = useDashboardsStore()
    await store.load('demo')
    // the legacy key an older build wrote is never read again: "Go to
    // default view" — a fresh session is the DEFAULT board, always
    localStorage.setItem('testorama.lastDashboard.demo', 'me1')
    expect(store.landingId('demo')).toBe('p2')
    // the SESSION restore still outranks defaultId (same-tab return)
    sessionStorage.setItem('testorama.dash.demo.last', 'me1')
    expect(store.landingId('demo')).toBe('me1')
    // and a stale session mirror id never restores
    sessionStorage.setItem('testorama.dash.demo.last', 'ghost')
    expect(store.landingId('demo')).toBe('p2')
  })
})

// the shell's WRITE side (which key lands in localStorage on a board
// route) is pinned in dashboardShellRoutes.spec — it boots the real
// shell under a real router there

describe('prefs writes: pin / unpin / reorder / my default', () => {
  it('Set as my default PUTs the dashboards key with the per-project map', async () => {
    world({})
    const store = useDashboardsStore()
    await store.load('demo')
    await store.setMyDefault('demo', 'me2')
    await flushWrites()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(
      expect.objectContaining({ body: { values: { [USER_PREF_KEY]: { demo: { default: 'me2' } } } } }),
    )
  })

  it('reorder materializes user.tabs in the new order', async () => {
    world({})
    const store = useDashboardsStore()
    await store.load('demo')
    await store.reorder('demo', 0, 2) // p1 → slot 2: [p2, me1, p1, me2]... then default-first reorders
    await flushWrites()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    const body = (put?.[1] as { body: { values: Record<string, unknown> } }).body
    expect(body.values[USER_PREF_KEY]).toEqual({ demo: { tabs: ['p2', 'me1', 'p1', 'me2'] } })
    // and the live getter follows (defaultId p2 leads)
    expect(store.tabs('demo')).toEqual(['p2', 'me1', 'p1', 'me2'])
  })

  it('unpin drops the id; pin materializes the effective tabs + the id', async () => {
    world({})
    const store = useDashboardsStore()
    await store.load('demo')
    await store.unpin('demo', 'p2')
    await flushWrites()
    await store.pin('demo', 'p2')
    await flushWrites()
    const last = [...apiMock.mock.calls].reverse().find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    const body = (last?.[1] as { body: { values: Record<string, unknown> } }).body
    // pin MATERIALIZES the explicit list (it was the fallback order) with
    // the pinned board appended (never hijacking the lead)
    expect(body.values[USER_PREF_KEY]).toEqual({ demo: { tabs: ['p1', 'me1', 'me2', 'p2'] } })
  })

  it('stale ids are PRUNED on the next write (they are skipped at read)', async () => {
    world({ userPrefs: { demo: { tabs: ['p1', 'ghost'], default: 'gone' }, other: { default: 'x' } } })
    const store = useDashboardsStore()
    await store.load('demo')
    await store.setMyTabs('demo', ['p1', 'p2'])
    await flushWrites()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    const body = (put?.[1] as { body: { values: Record<string, unknown> } }).body
    const map = body.values[USER_PREF_KEY] as Record<string, { default?: string }>
    // demo pruned (ghost + gone dropped); the unloaded project survives
    expect(map.demo).toEqual({ tabs: ['p1', 'p2'] })
    expect(map.other).toEqual({ default: 'x' })
  })

  it('the user map LRU-evicts under the server 4 KiB value cap', async () => {
    world({})
    const store = useDashboardsStore()
    await store.load('demo')
    // fill with many fat projects (each ~90 bytes serialized)
    store.userPrefs = {}
    for (let i = 0; i < 60; i++) store.userPrefs[`project-with-a-long-name-number-${i}`] = { tabs: ['board-id-0123456789', 'board-id-0123456789b', 'board-id-0123456789c'] }
    await store.setMyDefault('demo', 'p1')
    await flushWrites()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    const body = (put?.[1] as { body: { values: Record<string, string> } }).body
    const serialized = JSON.stringify(body.values[USER_PREF_KEY])
    expect(serialized.length).toBeLessThanOrEqual(3800)
    // the JUST-WRITTEN project survives the eviction (LRU keeps it)
    expect(serialized).toContain('"demo":{"default":"p1"}')
  })

  it('a transient prefs-read BLIP keeps the plane server-side and never wipes: the write carries the real map', async () => {
    world({ prefsBlip: true, userPrefs: { demo: { default: 'me1' } } })
    const store = useDashboardsStore()
    await store.load('demo')
    // the engine kept the bucket; the dashboards layer still resolves
    // (the R1 contract: a blip is OFFLINE, never a plane switch — the
    // LOCAL truth serves until the server answers again)
    expect(store.prefsPlane).not.toBe('local')
    expect(store.prefsLoaded).toBe(true)
    // a pin under the blip: the write goes through the engine — its
    // eventual PUT carries the real per-project map (never a {}-built
    // wipe; the offline-pending law is pinned in prefsStore.spec)
    const ok = await store.pin('demo', 'p1')
    expect(ok).toBe(true)
    await flushWrites()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    const body = (put?.[1] as { body: { values: Record<string, unknown> } }).body
    expect((body.values[USER_PREF_KEY] as Record<string, unknown>).demo).toBeTruthy()
  })

  it('the ANONYMOUS plane is LOCAL: no /me/prefs traffic, writes land in the local bucket', async () => {
    world({ auth: 'anonymous' })
    const store = useDashboardsStore()
    await store.load('demo')
    expect(store.prefsPlane).toBe('local')
    await store.setMyDefault('demo', 'me1')
    // the engine never even READS /me/prefs for a local owner
    expect(apiMock.mock.calls.some(([p]) => p === '/api/v1/me/prefs')).toBe(false)
    // the local bucket carries the entry (the old per-project mirrors
    // are gone — the bucket is the one local plane)
    const bucket = JSON.parse(localStorage.getItem('testorama.prefs.v1:local') ?? '{}')
    expect(bucket.values[USER_PREF_KEY]).toEqual({ demo: { default: 'me1' } })
    // and the resolution reads it
    expect(store.defaultId('demo')).toBe('me1')
  })

  it('the one-time legacy mirror FOLD: per-project mirrors merge into the local bucket, then die', async () => {
    world({ auth: 'anonymous' })
    localStorage.setItem('testorama.dash.demo.prefs', JSON.stringify({ default: 'me1' }))
    localStorage.setItem('testorama.dash.other.prefs', JSON.stringify({ tabs: ['p1'] }))
    const store = useDashboardsStore()
    await store.load('demo')
    // folded into the bucket's dashboards map…
    const bucket = JSON.parse(localStorage.getItem('testorama.prefs.v1:local') ?? '{}')
    expect(bucket.values[USER_PREF_KEY]).toEqual({ demo: { default: 'me1' }, other: { tabs: ['p1'] } })
    // …and the legacy keys are gone
    expect(localStorage.getItem('testorama.dash.demo.prefs')).toBeNull()
    expect(localStorage.getItem('testorama.dash.other.prefs')).toBeNull()
    expect(store.defaultId('demo')).toBe('me1')
  })
})

describe('project-plane writes (maintainers)', () => {
  function maintainer() {
    const auth = useAuthStore()
    auth.$patch({
      status: 'user',
      profile: {
        user: { id: 'u1', login: 'maint', display_name: 'Maint', is_admin: false },
        projects: [{ project: 'demo', roles: ['maintainer'], scopes: ['read:*', 'project-settings:write'], bypasses_standing_filters: false }],
      } as never,
    })
  }

  it('Set as project default writes default_dashboard; the gate mirrors SharedWrite', async () => {
    world({ projectDefault: 'p1' })
    const store = useDashboardsStore()
    await store.load('demo')
    // a non-maintainer is refused client-side (the server's word is final)
    await store.setProjectDefault('demo', 'p2')
    expect(apiMock.mock.calls.some(([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT')).toBe(false)
    maintainer()
    await store.setProjectDefault('demo', 'p2')
    const put = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { values: { default_dashboard: 'p2' } } }))
    expect(store.projects['demo'].projectDefault).toBe('p2')
  })

  it('setProjectTabs writes dashboard_tabs (string[] ≤ 20, stale dropped)', async () => {
    world({})
    maintainer()
    const store = useDashboardsStore()
    await store.load('demo')
    await store.setProjectTabs('demo', ['p2', 'ghost', 'p1'])
    const put = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { values: { [PROJECT_TABS_KEY]: ['p2', 'p1'] } } }))
  })
})

describe('board writes + auto-pin (design 2.5)', () => {
  it('create POSTs and AUTO-PINS the new board to the caller tabs', async () => {
    world({})
    const store = useDashboardsStore()
    await store.load('demo')
    apiMock.mockImplementation((p: string, o?: { method?: string }) => {
      if (p === '/api/v1/me/prefs' && o?.method === 'PUT') return Promise.resolve({ data: [] })
      if (p.endsWith('/dashboards') && o?.method === 'POST')
        return Promise.resolve({ data: board('fresh', 'personal', 9, 'New board') })
      return Promise.resolve({ data: [] })
    })
    const d = await store.create('demo', { name: 'New board', scope: 'personal', doc: { version: 1, name: 'New board', widgets: [] } })
    expect(d?.id).toBe('fresh')
    // the list gained the board and the prefs PUT pinned it first
    expect(store.board('demo', 'fresh')?.name).toBe('New board')
    await flushWrites()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    const body = (put?.[1] as { body: { values: Record<string, unknown> } }).body
    // auto-pin APPENDS the new board (a pin never hijacks the leading
    // default position)
    expect(body.values[USER_PREF_KEY]).toEqual({ demo: { tabs: ['p1', 'p2', 'me1', 'me2', 'fresh'] } })
    expect(store.tabs('demo')[0]).toBe('p1') // the implicit default still leads
  })

  it('remove drops the board; the stale pref ids skip at read, prune on next write', async () => {
    world({ userPrefs: { demo: { default: 'p2', tabs: ['p2', 'p1'] } } })
    const store = useDashboardsStore()
    await store.load('demo')
    apiMock.mockResolvedValue({ data: [] })
    await store.remove('demo', 'p2')
    expect(store.visible('demo', 'p2')).toBe(false)
    // read side: the user's EXPLICIT tab list was ['p2','p1'] — p2 gone
    // leaves ['p1'] (personal boards do not reappear into an explicit
    // list); the stale default falls to rawTabs[0]
    expect(store.tabs('demo')).toEqual(['p1'])
    expect(store.defaultId('demo')).toBe('p1')
  })
})

// ── the fix-first round (slice B review), R1 shape: the prefs engine
//    owns the write plane — offline-pending replaces the old mirror
//    failovers (pinned in prefsStore.spec: a failed PUT stays pending
//    and retries; an auth refusal re-resolves the owner)

describe('the prefs write plane policy (review defect 1, the R1 contract)', () => {
  it('a 500 on the prefs PUT keeps the plane; the value stands and rides the pending flag (offline · will sync)', async () => {
    world({})
    const store = useDashboardsStore()
    await store.load('demo')
    expect(store.prefsPlane).toBe('server')
    apiMock.mockImplementation((p: string, o?: { method?: string }) => {
      if (p === '/api/v1/me/prefs' && o?.method === 'PUT')
        return Promise.reject(new ApiError(500, 'boom', 'server exploded'))
      return Promise.resolve({ data: [] })
    })
    const ok = await store.setMyDefault('demo', 'me1')
    expect(ok).toBe(true) // the write applied locally — the engine retries
    expect(store.prefsPlane).toBe('server') // the plane NEVER flips on a blip
    // the value stands for the session…
    expect(store.prefsFor('demo').default).toBe('me1')
    await flushWrites()
    // …and the bucket carries it PENDING (the offline contract)
    const bucket = JSON.parse(localStorage.getItem('testorama.prefs.v1:user:u1') ?? '{}')
    expect(bucket.values[USER_PREF_KEY].demo.default).toBe('me1')
    expect(bucket.pending[USER_PREF_KEY]).toBe(true)
    // no local mirror was written (that would fork the data silently)
    expect(localStorage.getItem('testorama.dash.demo.prefs')).toBeNull()
  })
})

describe('LRU eviction ORDER (review defect 3: touch A,B,A,C evicts A first — backwards)', () => {
  /** one ~1.35 KiB entry (20 tab ids near the 64-char shape cap) */
  const fatTabs = (name: string) =>
    Array.from({ length: 20 }, (_, i) => `b${i}${name}${'x'.repeat(62 - name.length)}`)

  it('the touched project re-inserts LAST: B is evicted before the re-touched A', async () => {
    world({})
    const store = useDashboardsStore()
    await store.load('demo')
    // foreign projects (not loaded → never pruned), insertion order A, B
    store.userPrefs = { A: { tabs: fatTabs('aaaa') }, B: { tabs: fatTabs('bbbb') } }
    await store.persistUserPrefs('A') // RE-TOUCH A → LRU order [B, A]
    // ...then a third fat entry tips it over the 3800-byte cap
    store.userPrefs.C = { tabs: fatTabs('cccc') }
    await store.persistUserPrefs('C') // → [B, A, C] → evict B (the oldest)
    await flushWrites()
    const final = JSON.stringify(store.userPrefs)
    expect(final).not.toContain('"B"')
    expect(final).toContain('"A"')
    expect(final).toContain('"C"')
    expect(final.length).toBeLessThanOrEqual(3800)
    // and the PUT carried exactly that map
    const put = [...apiMock.mock.calls].reverse().find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    const body = (put?.[1] as { body: { values: Record<string, unknown> } }).body
    const keys = Object.keys(body.values[USER_PREF_KEY] as object)
    expect(keys).toEqual(['A', 'C']) // insertion order = LRU age, C last
  })
})

describe('local-plane hydration (review defect 2: reload must not wipe saved tabs)', () => {
  it('a refused read keeps the ACCOUNT bucket: writes merge into the per-project map, never clobber it', async () => {
    // the R1 shape of the old mirror law: a refused GET is OFFLINE, not
    // a plane switch — writes persist into the account bucket (pending)
    // and the per-project entries MERGE, never clobber each other
    world({ prefsFail: true })
    const s1 = useDashboardsStore()
    await s1.load('demo')
    await s1.setMyTabs('demo', ['me1', 'p2'])
    const bucket1 = JSON.parse(localStorage.getItem('testorama.prefs.v1:user:u1') ?? '{}')
    expect(bucket1.values[USER_PREF_KEY].demo).toEqual({ tabs: ['me1', 'p2'] })

    // session 2 (a reload): a FRESH store + pinia; the read still
    // refused. NO world() — its localStorage.clear() would wipe the
    // bucket this test re-reads
    setActivePinia(createPinia())
    const auth = useAuthStore()
    auth.$patch({ status: 'user', profile: { user: { id: 'u1', login: 'ada', display_name: 'Ada', is_admin: false } } as never })
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me/prefs') return Promise.reject(new ApiError(403, 'forbidden', 'forbidden'))
      if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
      if (p.endsWith('/settings')) return Promise.resolve({ data: [] })
      if (p.endsWith('/dashboards')) return Promise.resolve({ data: BOARDS })
      return Promise.resolve({ data: [] })
    })
    const s2 = useDashboardsStore()
    await s2.load('demo')
    // the bucket hydrated into the REACTIVE map: the resolution still
    // resolves the saved tabs
    expect(s2.prefsFor('demo').tabs).toEqual(['me1', 'p2'])
    expect(s2.tabs('demo')).toEqual(['me1', 'p2'])
    // the data-loss regression: writing a default must keep the tabs
    await s2.setMyDefault('demo', 'p2')
    const bucket2 = JSON.parse(localStorage.getItem('testorama.prefs.v1:user:u1') ?? '{}')
    expect(bucket2.values[USER_PREF_KEY].demo).toEqual({
      default: 'p2',
      tabs: ['me1', 'p2'],
    })
  })

  it('the reactive map serves prefsFor from STATE, never storage', async () => {
    world({ prefsFail: true })
    const store = useDashboardsStore()
    await store.load('demo')
    // a mutation through the store re-renders dependents (the old getter
    // read localStorage, so nothing ever invalidated)
    await store.setMyDefault('demo', 'me1')
    expect(store.prefsFor('demo').default).toBe('me1')
    await store.setMyTabs('demo', ['me1'])
    expect(store.prefsFor('demo')).toEqual({ default: 'me1', tabs: ['me1'] })
  })
})
