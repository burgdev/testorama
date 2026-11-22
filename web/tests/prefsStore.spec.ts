/**
 * prefsStore (add-settings-redesign §3.3 — the contract): every
 * hydration rule as its own case, exactly as the design states them:
 *
 *   1. boot reads buckets synchronously (theme before paint)
 *   2. pending wins (pushed, cleared on ack)
 *   3. server wins otherwise
 *   4. first-sync adopt — ONLY until syncedAt is set
 *   5. after the first sync a server-lacking key is a DELETION: the
 *      default returns, nothing re-pushes (reset-not-resurrected)
 *   6. first sign-in seeds from the local bucket (server still wins
 *      every key it holds)
 *   7. signed-out never shows the previous account's prefs
 *   8. auth-unknown keeps the account bucket, writes pending
 *   9. a failed PUT marks pending + offline; online retries
 *  10. writes coalesce 400ms into one PUT
 *  11. two tabs: writes re-read the bucket and MERGE pending; the
 *      storage event keeps the other tab current
 *  12. the legacy migration: keys move into buckets WITHOUT pending,
 *      the ALLURE mirror is spared, legacy keys die
 *  13. unregistered server keys are untouched
 *  14. reset: the bucket clears whole; signed in, the total DELETE
 *  15. device prefs never sync
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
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

const prefsModule = await import('@/stores/prefs')
const authModule = await import('@/stores/auth')

type Bucket = { v: 1; values: Record<string, unknown>; pending: Record<string, boolean>; syncedAt?: number; resetOwed?: boolean }

function putBucket(owner: string, b: Partial<Bucket>) {
  localStorage.setItem(
    `testorama.prefs.v1:${owner}`,
    JSON.stringify({ v: 1, values: {}, pending: {}, ...b }),
  )
}
function getBucket(owner: string): Bucket | null {
  const raw = localStorage.getItem(`testorama.prefs.v1:${owner}`)
  return raw ? (JSON.parse(raw) as Bucket) : null
}

/** a GET /me/prefs world */
function serverRows(rows: Record<string, unknown>) {
  return {
    data: Object.entries(rows).map(([key, value]) => ({ key, value })),
  }
}

/** the PUT bodies the store sent (the coalesced sync traffic) */
function putBodies(): Record<string, unknown>[] {
  return apiMock.mock.calls
    .filter(([path, opts]) => path === '/api/v1/me/prefs' && (opts as { method?: string })?.method === 'PUT')
    .map(([, opts]) => ((opts as { body: { values: Record<string, unknown> } }).body.values))
}

function deleteCalls(): number {
  return apiMock.mock.calls.filter(
    ([path, opts]) => path === '/api/v1/me/prefs' && (opts as { method?: string })?.method === 'DELETE',
  ).length
}

/** boot the world: fresh pinia + auth state + the prefs engine.
 *  reboot() re-points the store at the prepared localStorage (the
 *  module boot snapshot froze at import — before the test seeded it) */
async function boot(status: string, profile?: unknown) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const auth = authModule.useAuthStore()
  auth.status = status as never
  if (profile) auth.profile = profile as never
  const prefs = prefsModule.usePrefsStore()
  prefs.reboot()
  prefs.ensureStarted()
  await prefs.whenSettled()
  return { auth, prefs }
}

const USER = { user: { id: 'u1', login: 'ada', display_name: 'Ada', is_admin: false } }

beforeEach(() => {
  localStorage.clear()
  apiMock.mockReset()
})

describe('prefs store — the §3.3 contract', () => {
  it('1. boot reads the owner bucket synchronously (theme before paint)', async () => {
    putBucket('user:u1', { values: { theme: 'dark' } })
    localStorage.setItem('testorama.prefs.v1.owner', 'user:u1')
    vi.resetModules()
    const fresh = await import('@/stores/prefs')
    expect(fresh.prefBoot.owner).toBe('user:u1')
    expect(fresh.bootPrefValue('theme')).toBe('dark')
    expect(fresh.bootPrefValue('density')).toBe('comfortable') // default fills gaps
  })

  it('2. pending wins: the offline write is pushed, not overwritten', async () => {
    putBucket('user:u1', { values: { theme: 'dark' }, pending: { theme: true } })
    apiMock.mockResolvedValueOnce(serverRows({ theme: 'light' }))
    const { prefs } = await boot('user', USER)
    expect(prefs.get('theme')).toBe('dark') // local wins
    expect(putBodies()).toContainEqual({ theme: 'dark' }) // and it is pushed
  })

  it('3. server wins when nothing is pending', async () => {
    putBucket('user:u1', { values: { theme: 'dark' }, syncedAt: 1 })
    apiMock.mockResolvedValueOnce(serverRows({ theme: 'light' }))
    const { prefs } = await boot('user', USER)
    expect(prefs.get('theme')).toBe('light')
    expect(getBucket('user:u1')?.values.theme).toBe('light')
  })

  it('4. first-sync adopt: a pre-sign-in choice reaches the account ONCE', async () => {
    putBucket('user:u1', { values: { motion: 'reduced' } }) // syncedAt unset
    apiMock.mockResolvedValueOnce(serverRows({}))
    await boot('user', USER)
    expect(putBodies()).toContainEqual({ motion: 'reduced' })
  })

  it('5. reset is not resurrected: a synced bucket takes the default and pushes nothing', async () => {
    putBucket('user:u1', { values: { theme: 'dark', density: 'compact' }, syncedAt: 1 })
    apiMock.mockResolvedValueOnce(serverRows({})) // device A reset: server lacks everything
    const { prefs } = await boot('user', USER)
    expect(prefs.get('theme')).toBe('system') // default returned
    expect(prefs.get('density')).toBe('comfortable')
    expect(putBodies()).toEqual([]) // and NOTHING re-pushed
    expect(getBucket('user:u1')?.values.theme).toBeUndefined()
  })

  it('6. first sign-in seeds from local — the account still wins every key it holds', async () => {
    // the browser picked these while signed out
    putBucket('local', { values: { theme: 'light', density: 'compact' } })
    localStorage.setItem('testorama.prefs.v1.owner', 'local')
    // the account holds theme=dark; density is absent server-side
    apiMock.mockResolvedValueOnce(serverRows({ theme: 'dark' }))
    const { prefs } = await boot('user', USER)
    expect(prefs.get('theme')).toBe('dark') // server wins
    expect(prefs.get('density')).toBe('compact') // seeded from local
    expect(putBodies()).toContainEqual({ density: 'compact' }) // seeded ONCE
    expect(putBodies().some((b) => 'theme' in b)).toBe(false) // never overwrites the account
  })

  it('7. signed-out never shows the previous account prefs', async () => {
    putBucket('user:u1', { values: { theme: 'dark' } })
    putBucket('local', { values: { theme: 'light' } })
    localStorage.setItem('testorama.prefs.v1.owner', 'user:u1')
    const { prefs } = await boot('signed-out')
    expect(prefs.get('theme')).toBe('light') // re-rendered from local
  })

  it('8. auth-unknown keeps the account bucket, writes pending, re-probe pushes them', async () => {
    putBucket('user:u1', { values: { theme: 'dark' }, syncedAt: 1 })
    localStorage.setItem('testorama.prefs.v1.owner', 'user:u1')
    const { auth, prefs } = await boot('unknown')
    expect(prefs.owner).toBe('user:u1') // NEVER the shared local bucket
    prefs.set('density', 'compact') // a write while auth is unknown
    expect(getBucket('user:u1')?.pending.density).toBe(true) // stays pending
    expect(getBucket('user:u1')?.values.density).toBe('compact')
    expect(putBodies()).toEqual([]) // nothing sent yet
    // the probe answers: the pending write rides rule 1 (the auth
    // watcher drives the re-resolve — an explicit second call would
    // race the epoch guard)
    apiMock.mockResolvedValueOnce(serverRows({ theme: 'dark' }))
    auth.status = 'user'
    auth.profile = USER as never
    await vi.advanceTimersByTimeAsync(0) // flush the watcher microtask
    await prefs.whenSettled()
    expect(putBodies()).toContainEqual({ density: 'compact' })
  })

  it('9. a failed PUT marks pending + offline; the online retry pushes it', async () => {
    apiMock.mockResolvedValueOnce(serverRows({}))
    const { ApiError } = await import('@/api/client')
    const { prefs } = await boot('user', USER)
    apiMock.mockRejectedValueOnce(new ApiError(0, 'network', 'Testorama is unreachable'))
    prefs.set('theme', 'dark')
    await vi.advanceTimersByTimeAsync(500) // flush window
    expect(prefs.status).toBe('offline')
    expect(prefs.syncLine).toBe('Offline · will sync')
    expect(getBucket('user:u1')?.pending.theme).toBe(true)
    // connection returns: the retry clears it
    apiMock.mockResolvedValueOnce({ data: [] })
    window.dispatchEvent(new Event('online'))
    await vi.waitFor(() => {
      expect(getBucket('user:u1')?.pending.theme).toBeUndefined()
    })
    expect(prefs.get('theme')).toBe('dark')
  })

  it('10. writes coalesce: two picks inside 400ms are ONE PUT', async () => {
    apiMock.mockResolvedValueOnce(serverRows({}))
    const { prefs } = await boot('user', USER)
    apiMock.mockResolvedValue({ data: [] })
    prefs.set('theme', 'dark')
    prefs.set('density', 'compact')
    await vi.advanceTimersByTimeAsync(500)
    const bodies = putBodies().filter((b) => 'theme' in b || 'density' in b)
    expect(bodies).toHaveLength(1)
    expect(bodies[0]).toEqual({ theme: 'dark', density: 'compact' })
  })

  it('11. two tabs: writes re-read the bucket and MERGE pending; storage events mirror', async () => {
    apiMock.mockResolvedValueOnce(serverRows({}))
    const { prefs } = await boot('user', USER)
    // TAB B writes (it owns the same bucket in its own engine): its key
    // is pending in the shared bucket
    putBucket('user:u1', { values: { theme: 'dark' }, pending: { theme: true }, syncedAt: 1 })
    // TAB A writes a DIFFERENT pref: its write re-reads the bucket —
    // tab B's pending set must SURVIVE the merge
    prefs.set('density', 'compact')
    const b = getBucket('user:u1')
    expect(b?.pending.theme).toBe(true) // merged, not overwritten
    expect(b?.pending.density).toBe(true)
    // TAB B persists again (its own engine's write): TAB A's storage
    // event handler adopts the bucket wholesale
    const newer = { v: 1 as const, values: { theme: 'dark', density: 'compact' }, pending: { theme: true, density: true } }
    localStorage.setItem('testorama.prefs.v1:user:u1', JSON.stringify(newer))
    window.dispatchEvent(new StorageEvent('storage', { key: 'testorama.prefs.v1:user:u1', newValue: JSON.stringify(newer) }))
    expect(prefs.get('density')).toBe('compact')
  })

  it('12. the legacy migration: into buckets WITHOUT pending, mirror spared, keys die', async () => {
    localStorage.setItem('testorama.theme', 'dark')
    localStorage.setItem('tor-projects-view', 'list')
    localStorage.setItem('tor.compare-mode.image', 'overlay')
    localStorage.setItem('tor.compare-mode.text', 'pair') // dead since S5
    localStorage.setItem('testorama.lastProject', 'proj-1')
    localStorage.setItem('theme', 'light') // the LIVE Allure mirror
    vi.resetModules()
    const fresh = await import('@/stores/prefs')
    const ownerBucket = fresh.prefBoot.ownerBucket
    expect(ownerBucket.values.theme).toBe('dark') // migrated, no pending
    expect(ownerBucket.pending.theme).toBeUndefined()
    expect(ownerBucket.values.projects_view).toBe('list')
    expect(ownerBucket.values.compare_mode).toBe('overlay')
    expect('compare_mode.text' in ownerBucket.values || 'tor.compare-mode.text' in ownerBucket.values).toBe(false)
    // navigation memory rides the DEVICE bucket
    expect(fresh.prefBoot.device.values._lastProject).toBe('proj-1')
    // the legacy keys are gone; the ALLURE mirror survives
    expect(localStorage.getItem('testorama.theme')).toBeNull()
    expect(localStorage.getItem('tor-projects-view')).toBeNull()
    expect(localStorage.getItem('tor.compare-mode.image')).toBeNull()
    expect(localStorage.getItem('tor.compare-mode.text')).toBeNull()
    expect(localStorage.getItem('testorama.lastProject')).toBeNull()
    expect(localStorage.getItem('theme')).toBe('light') // the live mirror, spared
  })

  it('12b. migration never overwrites a value the bucket already holds', async () => {
    localStorage.setItem('testorama.theme', 'dark')
    putBucket('local', { values: { theme: 'light' } }) // the account's synced choice
    localStorage.setItem('testorama.prefs.v1.owner', 'local')
    vi.resetModules()
    const fresh = await import('@/stores/prefs')
    expect(fresh.prefBoot.ownerBucket.values.theme).toBe('light') // the bucket wins
  })

  it('13. unregistered server keys are untouched (never read into the bucket, never deleted)', async () => {
    apiMock.mockResolvedValueOnce(serverRows({ 'future.ui.key': 'x', theme: 'dark' }))
    const { prefs } = await boot('user', USER)
    expect(getBucket('user:u1')?.values['future.ui.key']).toBeUndefined()
    expect(prefs.get('theme')).toBe('dark')
    expect(deleteCalls()).toBe(0)
  })

  it('14. reset: the bucket clears whole and the server reset is total', async () => {
    apiMock.mockResolvedValueOnce(serverRows({ theme: 'dark', 'future.ui.key': 'x' }))
    const { prefs } = await boot('user', USER)
    apiMock.mockResolvedValueOnce(undefined)
    await prefs.resetAll()
    expect(deleteCalls()).toBe(1)
    expect(getBucket('user:u1')?.values).toEqual({})
    expect(prefs.get('theme')).toBe('system') // defaults return
  })

  it('15. device prefs never sync (nav_collapsed stays in the device bucket)', async () => {
    apiMock.mockResolvedValueOnce(serverRows({}))
    const { prefs } = await boot('user', USER)
    apiMock.mockClear()
    prefs.set('nav_collapsed', true)
    await vi.advanceTimersByTimeAsync(600)
    expect(getBucket('device')?.values.nav_collapsed).toBe(true)
    expect(putBodies()).toEqual([]) // no PUT ever
  })

  it('resetKey writes the DEFAULT through the sync path (offline-safe, no resurrect)', async () => {
    apiMock.mockResolvedValueOnce(serverRows({ theme: 'dark' }))
    const { prefs } = await boot('user', USER)
    apiMock.mockResolvedValue({ data: [] })
    prefs.resetKey('theme')
    await vi.advanceTimersByTimeAsync(500)
    expect(putBodies()).toContainEqual({ theme: 'system' }) // default written, not DELETEd
    expect(prefs.get('theme')).toBe('system')
  })
})

describe('the R1 fix-round repros (opus review, red-proofed)', () => {
  /** a stateful fake server: writes land immediately, reads answer a
   *  SNAPSHOT captured at issue time (a real read predating our own
   *  in-flight write — the stale window the old code lost) */
  function statefulServer(start: Record<string, unknown>) {
    let server = { ...start }
    apiMock.mockImplementation(async (_p: unknown, opts?: { method?: string; body?: { values: Record<string, unknown> } }) => {
      if (opts?.method === 'DELETE') { server = {}; return undefined }
      if (opts?.method === 'PUT') { server = { ...server, ...opts.body?.values }; return undefined }
      const snapshot = { ...server }
      await new Promise((r) => setTimeout(r, 10)) // the slow network
      return { data: Object.entries(snapshot).map(([key, value]) => ({ key, value })) }
    })
    return {
      state: () => server,
      set: (v: Record<string, unknown>) => { server = { ...v } },
    }
  }

  it('fix 1: an offline reset is OWED — the DELETE replays before any GET, nothing resurrects', async () => {
    apiMock.mockResolvedValueOnce(serverRows({ theme: 'dark', density: 'compact' }))
    const { ApiError } = await import('@/api/client')
    const { prefs } = await boot('user', USER)
    expect(prefs.get('theme')).toBe('dark')
    // offline: the DELETE fails — resetAll REJECTS (the toast cannot
    // claim success) and the status stays Offline
    apiMock.mockRejectedValueOnce(new ApiError(0, 'network', 'unreachable'))
    await expect(prefs.resetAll()).rejects.toThrow()
    expect(prefs.status).toBe('offline')
    expect(prefs.syncLine).toBe('Offline · will sync')
    expect(prefs.get('theme')).toBe('system') // defaults locally
    expect(getBucket('user:u1')?.resetOwed).toBe(true) // the debt is recorded
    // the server still holds the old rows; the wake-up hydrate must
    // replay the DELETE BEFORE the GET — the stale rows never win
    const fake = statefulServer({ theme: 'dark', density: 'compact' })
    await prefs.hydrate(prefs.owner)
    expect(deleteCalls()).toBe(2) // the failed one + the replay
    expect(prefs.get('theme')).toBe('system') // NOT resurrected
    expect(prefs.get('density')).toBe('comfortable')
    expect(prefs.status).toBe('synced') // acked — the debt is paid
    expect(fake.state()).toEqual({})
  })

  it('fix 1b: an owed reset replays on the online retry BEFORE any push', async () => {
    apiMock.mockResolvedValueOnce(serverRows({ theme: 'dark' }))
    const { ApiError } = await import('@/api/client')
    const { prefs } = await boot('user', USER)
    apiMock.mockRejectedValueOnce(new ApiError(0, 'network', 'unreachable'))
    await expect(prefs.resetAll()).rejects.toThrow()
    // a fresh pick lands after the failed reset; connection returns
    prefs.set('theme', 'dark')
    const calls: string[] = []
    apiMock.mockImplementation(async (_p: unknown, opts?: { method?: string }) => {
      calls.push(opts?.method ?? 'GET')
      return undefined
    })
    window.dispatchEvent(new Event('online'))
    await vi.waitFor(() => { expect(prefs.status).toBe('synced') })
    // the wipe outranks the pick: DELETE lands before the PUT
    const replay = calls.slice()
    expect(replay.indexOf('DELETE')).toBeGreaterThanOrEqual(0)
    expect(replay.indexOf('DELETE')).toBeLessThan(replay.lastIndexOf('PUT'))
    expect(putBodies()).toContainEqual({ theme: 'dark' }) // the pick still lands after the wipe
  })

  it('fix 2: the visible-tab re-read cannot revert a fresh pick (retries land before the read)', async () => {
    statefulServer({ theme: 'light' })
    const { prefs } = await boot('user', USER)
    expect(prefs.get('theme')).toBe('light')
    // 61s later the tab is visible again; the user picked dark just
    // before hiding it (still inside the coalesce window)
    vi.setSystemTime(Date.now() + 61_000)
    prefs.set('theme', 'dark')
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(500) // the slow read resolves
    expect(prefs.get('theme')).toBe('dark') // the pick survives the re-read
    expect(getBucket('user:u1')?.values.theme).toBe('dark')
  })

  it('fix 3: whenSettled parks through the auth probe (a cold boot never settles early)', async () => {
    putBucket('user:u1', { values: { start_page: 'proj-9' }, syncedAt: 1 })
    localStorage.setItem('testorama.prefs.v1.owner', 'user:u1')
    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = authModule.useAuthStore() // status 'loading' — App's auth.load() is still out
    const prefs = prefsModule.usePrefsStore()
    prefs.reboot()
    prefs.ensureStarted()
    let settled = false
    void prefs.whenSettled().then(() => { settled = true })
    await vi.advanceTimersByTimeAsync(50)
    expect(settled).toBe(false) // parked — the owner is unknowable
    // the probe answers: signed in, the account pins its start page
    apiMock.mockResolvedValueOnce(serverRows({ start_page: 'proj-9' }))
    auth.status = 'user'
    auth.profile = USER as never
    await vi.advanceTimersByTimeAsync(10) // the watcher round runs + settles
    expect(settled).toBe(true)
    expect(prefs.owner).toBe('user:u1')
    expect(prefs.get('start_page')).toBe('proj-9') // the pin wins — not the local guess
  })

  it('fix 4: a flush acked after an owner switch clears only the owner it pushed for', async () => {
    const U2 = { user: { id: 'u2', login: 'bob', display_name: 'Bob', is_admin: false } }
    apiMock.mockResolvedValueOnce(serverRows({})) // u1 boot
    const { prefs, auth } = await boot('user', USER)
    // u1 queues a pick; its PUT is held in flight
    let resolvePut!: (v: unknown) => void
    apiMock.mockImplementationOnce(() => new Promise((r) => { resolvePut = r }))
    prefs.set('theme', 'dark')
    await vi.advanceTimersByTimeAsync(400) // drain → flush → PUT in flight
    // mid-PUT the key changes to another account: the owner moves
    apiMock.mockResolvedValueOnce(serverRows({})) // u2's hydrate
    auth.status = 'user'
    auth.profile = U2 as never
    window.dispatchEvent(new Event('tor:keychange'))
    await prefs.whenSettled()
    expect(prefs.owner).toBe('user:u2')
    // u2 makes its OWN pending pick (its 400ms window has not fired)
    prefs.set('theme', 'light')
    expect(getBucket('user:u2')?.pending.theme).toBe(true)
    // u1's PUT acks: it may clear u1's pending — NEVER u2's
    resolvePut(undefined)
    await vi.advanceTimersByTimeAsync(0)
    expect(getBucket('user:u2')?.pending.theme).toBe(true) // u2's intent survives
    expect(getBucket('user:u1')?.pending.theme).toBeUndefined() // u1's ack landed on u1
  })
})

describe('usePref — the typed surface', () => {
  it('reads validated values and writes through the store', async () => {
    apiMock.mockResolvedValueOnce(serverRows({ theme: 'junk' })) // invalid server junk
    await boot('user', USER)
    const { usePref } = prefsModule
    const theme = usePref('theme')
    expect(theme.value.value).toBe('system') // invalid → default, never throw
    theme.set('dark')
    expect(getBucket('user:u1')?.values.theme).toBe('dark')
  })
})

afterEach(() => {
  vi.useRealTimers()
})
beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
})
