/**
 * navBadges store spec (add-ux-overhaul lane G6): the badge SEMANTICS —
 * the three levels' lifecycles, verbatim from the user's wording:
 *   "Some should go away as soon the user visited it (e.g. new
 *    testruns), other stay until 'fixed' (e.g. defects). Might have
 *    warning and error level (e.g. storage)."
 * Plus the client-owned machinery: per-user localStorage stamps, the
 * first-visit baseline, the in-flight visit race, and the poll params.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const { useNavBadgesStore, badgeUserId, STORAGE_WARN_PCT, STORAGE_ERROR_PCT } = await import(
  '@/stores/navBadges'
)

function mockCounts(over: Record<string, unknown> = {}) {
  apiMock.mockImplementation((path: string) => {
    if (path === '/api/v1/me/nav-badges')
      return Promise.resolve({
        data: { new_testruns: 0, new_testcases: 0, open_defects: 0, suggested_defects: 0, storage: null, ...over },
      })
    return Promise.resolve({ data: [] })
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  vi.clearAllMocks()
  mockCounts()
})
afterEach(() => {
  localStorage.clear()
})

describe('levels', () => {
  it('new: counts arrive, the badge renders; zero renders none', async () => {
    mockCounts({ new_testruns: 3 })
    const s = useNavBadgesStore()
    s.setUser('u1')
    await s.load('demo')
    expect(s.badgesFor('testruns')).toEqual([{ level: 'new', count: 3, aria: '3 new test runs' }])
    expect(s.badgesFor('cases')).toEqual([])
    // singular grammar rides the aria text
    mockCounts({ new_testcases: 1 })
    await s.load('demo')
    expect(s.badgesFor('cases')[0]?.aria).toBe('1 new test case')
  })

  it('the defect lanes: BOTH sticky badges render, open first; only the counts change them', async () => {
    // fix-defect-icon-system §2c: Defects carries the defect view's OWN
    // lane pair — open red, suggested violet — in that order (the
    // urgent lane first), each only while its count is live
    mockCounts({ open_defects: 1, suggested_defects: 1211 })
    const s = useNavBadgesStore()
    s.setUser('u1')
    await s.load('demo')
    expect(s.badgesFor('defects')).toEqual([
      { level: 'defect-open', count: 1, aria: '1 open defect' },
      { level: 'defect-suggested', count: 1211, aria: '1211 suggestions' },
    ])
    // visiting surfaces does NOT clear them (no stamp for defects)
    s.markVisited('testruns')
    s.markVisited('cases')
    expect(s.badgesFor('defects').map((b) => b.count)).toEqual([1, 1211])
    // the underlying state changes → the next poll updates
    mockCounts({ open_defects: 0, suggested_defects: 1211 })
    await s.load('demo')
    expect(s.badgesFor('defects')).toEqual([
      { level: 'defect-suggested', count: 1211, aria: '1211 suggestions' },
    ])
    mockCounts({ open_defects: 0, suggested_defects: 0 })
    await s.load('demo')
    expect(s.badgesFor('defects')).toEqual([])
  })

  it('warning + error: storage thresholds over pct (UI-owned levels)', async () => {
    const s = useNavBadgesStore()
    s.setUser('u1')
    mockCounts({ storage: { used_bytes: 850, cap_bytes: 1000, pct: 0.85 } })
    await s.load('demo')
    expect(s.badgesFor('storage')).toEqual([{
      level: 'warning',
      count: 85,
      aria: 'storage at 85% of quota cap (warning)',
    }])
    mockCounts({ storage: { used_bytes: 960, cap_bytes: 1000, pct: 0.96 } })
    await s.load('demo')
    expect(s.badgesFor('storage')[0]?.level).toBe('error')
    // under the warn threshold: no badge at all
    mockCounts({ storage: { used_bytes: 400, cap_bytes: 1000, pct: 0.4 } })
    await s.load('demo')
    expect(s.badgesFor('storage')).toEqual([])
    // no cap configured (quota off): never a badge
    mockCounts({ storage: null })
    await s.load('demo')
    expect(s.badgesFor('storage')).toEqual([])
    // the thresholds are the decided constants (0.8 mirrors the server's
    // soft-limit default; 0.95 is the error line)
    expect(STORAGE_WARN_PCT).toBe(0.8)
    expect(STORAGE_ERROR_PCT).toBe(0.95)
  })
})

describe('visit stamps (client-owned, per user)', () => {
  it('markVisited clears the surface immediately and stamps localStorage', async () => {
    mockCounts({ new_testruns: 3, new_testcases: 2 })
    const s = useNavBadgesStore()
    s.setUser('u1')
    await s.load('demo')
    expect(s.badgesFor('testruns')[0]?.count).toBe(3)
    s.markVisited('testruns')
    // CLEARED NOW — not on the next poll (the user just SAW the surface)
    expect(s.badgesFor('testruns')).toEqual([])
    // the other surface keeps its badge
    expect(s.badgesFor('cases')[0]?.count).toBe(2)
    // the stamp landed per-user
    const raw = localStorage.getItem('testorama.navbadges.visits.u1')
    expect(raw).toBeTruthy()
    const stamps = JSON.parse(raw as string) as { testruns?: number }
    expect(typeof stamps.testruns).toBe('number')
  })

  it('the next poll sends the new stamp as its since param', async () => {
    const s = useNavBadgesStore()
    s.setUser('u1')
    s.markVisited('testruns')
    const stamp = s.stamps.testruns ?? 0
    await s.load('demo')
    const call = apiMock.mock.calls.find(([p]) => p === '/api/v1/me/nav-badges')
    const params = (call?.[1] as { params?: Record<string, number> })?.params
    expect(params?.project).toBe('demo')
    expect(params?.since_runs).toBe(stamp)
    expect(params?.since_cases).toBeGreaterThan(0)
  })

  it('stamps are per-user: switching users starts a fresh baseline', async () => {
    const s = useNavBadgesStore()
    s.setUser('u1')
    s.markVisited('testruns')
    // pre-seed u2's OWN entry with known stamps: the switch must read
    // THOSE, never u1's (clock-free — same-ms baselines look identical)
    localStorage.setItem(
      'testorama.navbadges.visits.u2',
      JSON.stringify({ testruns: 111, cases: 222 }),
    )
    s.setUser('u2')
    expect(s.userId).toBe('u2')
    expect(s.stamps).toEqual({ testruns: 111, cases: 222 })
    // both users' entries persist independently
    expect(localStorage.getItem('testorama.navbadges.visits.u1')).toBeTruthy()
    expect(localStorage.getItem('testorama.navbadges.visits.u2')).toBeTruthy()
  })

  it('first visit baselines to now: nothing is "new" from before the app was opened', async () => {
    const s = useNavBadgesStore()
    const before = Date.now()
    s.setUser('fresh-user')
    expect(s.stamps.testruns).toBeGreaterThanOrEqual(before)
    expect(s.stamps.cases).toBeGreaterThanOrEqual(before)
    // and the baseline persists for the next session
    const raw = localStorage.getItem('testorama.navbadges.visits.fresh-user')
    expect(raw).toBeTruthy()
  })

  it('an in-flight load never resurrects a visit that landed mid-fetch', async () => {
    // the race: fetch starts (server counts 3), the user visits testruns
    // BEFORE the response applies — the visit owns the surface
    let resolveFetch: ((v: { data: Record<string, unknown> }) => void) | undefined
    apiMock.mockImplementation(
      (path: string) =>
        path === '/api/v1/me/nav-badges' &&
        new Promise<{ data: Record<string, unknown> }>((res) => {
          resolveFetch = res
        }),
    )
    const s = useNavBadgesStore()
    s.setUser('u1')
    // known fixed stamps: the mid-flight visit changes them observably
    // (same-ms Date.now() values would look unchanged)
    s.stamps = { testruns: 111, cases: 222 }
    const pending = s.load('demo')
    s.markVisited('testruns') // the visit lands mid-flight (stamp moves)
    resolveFetch?.({ data: { new_testruns: 3, new_testcases: 0, open_defects: 0, suggested_defects: 0, storage: null } })
    await pending
    expect(s.badgesFor('testruns')).toEqual([]) // the visit wins
  })
})

describe('badgeUserId', () => {
  it('login session id, flat principal id, else the shared anon slot', () => {
    expect(badgeUserId({ user: { id: 'u-9' } } as never)).toBe('u-9')
    expect(badgeUserId({ kind: 'key', id: 'k-1' } as never)).toBe('k-1')
    expect(badgeUserId(null)).toBe('anon')
  })
})

describe('quiet failures', () => {
  it('a failed poll keeps the last counts (badges never surface as errors)', async () => {
    mockCounts({ new_testruns: 3 })
    const s = useNavBadgesStore()
    s.setUser('u1')
    await s.load('demo')
    expect(s.badgesFor('testruns')[0]?.count).toBe(3)
    apiMock.mockImplementation(() => Promise.reject(new Error('offline')))
    await s.load('demo')
    expect(s.badgesFor('testruns')[0]?.count).toBe(3)
  })
})

describe('counts belong to a project (refine-shell-and-tables R2)', () => {
  const STORAGE = { used_bytes: 960, cap_bytes: 1000, pct: 0.96 }
  const answer = (n: number) => ({
    data: { new_testruns: n, new_testcases: n, open_defects: n, suggested_defects: n, storage: STORAGE },
  })
  /** the four project surfaces' counts, in one reading */
  const shown = (s: ReturnType<typeof useNavBadgesStore>) =>
    ['testruns', 'cases', 'defects'].flatMap((name) => s.badgesFor(name).map((b) => b.count))

  async function loaded(n: number) {
    apiMock.mockImplementation(() => Promise.resolve(answer(n)))
    const s = useNavBadgesStore()
    s.setUser('u1')
    await s.load('demo')
    expect(shown(s)).toEqual([n, n, n, n])
    return s
  }

  it('a switch clears the project counts at once, before the new answer; the storage badge stays', async () => {
    const s = await loaded(3)
    apiMock.mockImplementation(() => new Promise(() => {}))
    void s.load('mobile')
    expect(shown(s)).toEqual([])
    expect(s.badgesFor('storage')[0]?.count).toBe(96)
  })

  it('an answer for the project just left is dropped, however late it comes', async () => {
    const s = await loaded(3)
    let late: ((v: unknown) => void) | undefined
    apiMock.mockImplementation(() => new Promise((res) => (late = res)))
    const slow = s.load('demo')
    apiMock.mockImplementation(() => Promise.resolve(answer(5)))
    await s.load('mobile')
    late?.(answer(7))
    await slow
    expect(shown(s)).toEqual([5, 5, 5, 5])
  })

  it('a failed read after a switch shows no number', async () => {
    const s = await loaded(3)
    apiMock.mockImplementation(() => Promise.reject(new Error('offline')))
    await s.load('mobile')
    expect(shown(s)).toEqual([])
    expect(s.badgesFor('storage')[0]?.count).toBe(96)
  })

  it('a switch to no project at all clears them too', async () => {
    const s = await loaded(3)
    await s.load('')
    expect(shown(s)).toEqual([])
    expect(s.badgesFor('storage')[0]?.count).toBe(96)
  })
})
