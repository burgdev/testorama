/**
 * reportCache unit tests (the retro review's fixes 2 + 3 for
 * fix-report-overview item 6):
 *
 *   - THE SPLIT-DEPLOYMENT LAW (fix 2): the SWR revalidation must call
 *     api() with the ORIGINAL path + params; the absolute URL stays the
 *     cache key ONLY. The landed code revalidated with the absolute url,
 *     so request() re-prepended apiBase() ('https://api.xhttps://…') in
 *     a split deployment — every revalidation rejected, the rejection
 *     was swallowed, and the stale entry lived forever.
 *   - THE SESSION LIFETIME LAW (fix 3): a tor:keychange (login, logout,
 *     key swap) wipes both cache tiers — the next principal in the tab
 *     never sees the previous one's frozen projections.
 *   - the freshness law stays: only max-age answers are ever stored;
 *     live (no-store) answers are never cached, and every query
 *     variation owns its entry.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { __resetReportCache, swrApi } from '@/lib/reportCache'

const PATH = '/api/v1/projects/demo/testruns/run_1/results'
const FINISHED_CC = 'private, max-age=300'

/** a frozen-run answer (the server stamps max-age only on frozen data) */
function frozenFetch() {
  return vi.fn(
    async (_input: RequestInfo | URL, _init?: RequestInit) =>
      new Response(JSON.stringify({ data: [{ id: 'r1' }] }), {
        status: 200,
        headers: { 'content-type': 'application/json', 'cache-control': FINISHED_CC },
      }),
  )
}

beforeEach(() => {
  __resetReportCache()
  sessionStorage.clear()
  window.__TESTORAMA_RUNTIME_ENV__ = undefined
})

afterEach(() => {
  vi.restoreAllMocks()
  window.__TESTORAMA_RUNTIME_ENV__ = undefined
})

describe('swrApi — the split-deployment law (fix 2)', () => {
  it('revalidates with path+params, never the double-prepended absolute url', async () => {
    window.__TESTORAMA_RUNTIME_ENV__ = { apiUrl: 'https://api.example.test' }
    const fetchMock = frozenFetch()
    vi.stubGlobal('fetch', fetchMock)

    // the miss: fetches through apiBase() and stores under the
    // absolute url (the cache key)
    await swrApi(PATH, { params: { limit: 100 } })
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(String(fetchMock.mock.calls[0][0])).toBe(
      'https://api.example.test' + PATH + '?limit=100',
    )

    // the hit: served instantly from the store, then revalidated in
    // the background — with the ORIGINAL path + params, resolving to
    // the exact same absolute url (the landed code fetched
    // 'https://api.example.testhttps://api.example.test/…' here)
    const body = await swrApi(PATH, { params: { limit: 100 } })
    expect(body).toEqual({ data: [{ id: 'r1' }] })
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2))
    expect(String(fetchMock.mock.calls[1][0])).toBe(
      'https://api.example.test' + PATH + '?limit=100',
    )
  })

  it('keeps the absolute url as the sessionStorage key in a split deployment', async () => {
    window.__TESTORAMA_RUNTIME_ENV__ = { apiUrl: 'https://api.example.test' }
    vi.stubGlobal('fetch', frozenFetch())
    await swrApi(PATH, { params: { limit: 100 } })
    expect(Object.keys(sessionStorage)).toEqual([
      'tor.rc.https://api.example.test' + PATH + '?limit=100',
    ])
  })

  it('same-origin default still keys and revalidates by path (no regression)', async () => {
    const fetchMock = frozenFetch()
    vi.stubGlobal('fetch', fetchMock)
    await swrApi(PATH)
    const first = String(fetchMock.mock.calls[0][0])
    await swrApi(PATH)
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2))
    expect(String(fetchMock.mock.calls[1][0])).toBe(first)
  })
})

describe('swrApi — the session lifetime law (fix 3)', () => {
  it('tor:keychange wipes the store: the next read is a miss', async () => {
    const fetchMock = frozenFetch()
    vi.stubGlobal('fetch', fetchMock)
    await swrApi(PATH, { params: { limit: 5 } })
    expect(Object.keys(sessionStorage).length).toBe(1)

    // the auth store dispatches tor:keychange on login, logout and
    // every key swap — the listener must clear both tiers
    window.dispatchEvent(new CustomEvent('tor:keychange'))
    expect(Object.keys(sessionStorage).length).toBe(0)

    // and the next read goes back to the network
    await swrApi(PATH, { params: { limit: 5 } })
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })
})

describe('swrApi — the freshness law (unchanged)', () => {
  it('never stores or serves a live (no-store) answer', async () => {
    const live = vi.fn(
      async (_input: RequestInfo | URL, _init?: RequestInit) =>
        new Response(JSON.stringify({ data: [] }), {
          status: 200,
          headers: { 'content-type': 'application/json', 'cache-control': 'private, no-store' },
        }),
    )
    vi.stubGlobal('fetch', live)
    await swrApi(PATH)
    await swrApi(PATH)
    // two misses: live data is never cached (the SSE law)
    expect(live).toHaveBeenCalledTimes(2)
    expect(Object.keys(sessionStorage).length).toBe(0)
  })

  it('varies the entry per query', async () => {
    const fetchMock = frozenFetch()
    vi.stubGlobal('fetch', fetchMock)
    await swrApi(PATH, { params: { limit: 5 } })
    await swrApi(PATH, { params: { limit: 10 } })
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expect(Object.keys(sessionStorage).length).toBe(2)
  })
})
