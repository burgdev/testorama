/**
 * useEntityFetch's law tests (add-design-system S3, DESIGN.md §3.5):
 * the endpoint map per kind, the seq guard (a slow stale answer never
 * lands), the 50-entry / 60s LRU (the hover-sweep no-refetch proof),
 * the eviction and TTL edges, the failed fetch (which never caches),
 * the link ruling (no single-link endpoint) and the provided-data
 * short-circuit (the card contract's `data`).
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import {
  resetEntityFetchCacheForTests,
  useEntityFetch,
  type EntityCardKind,
} from '@/components/entity/useEntityFetch'
import type { CaseItem, Defect, TestRunItem, TriageSuggestion } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...(a as [string, unknown?])),
}))

beforeEach(() => {
  apiMock.mockReset()
  resetEntityFetchCacheForTests()
})

/** a tiny host: the composable's refs, driven like a card's props */
function hostCall(kind: EntityCardKind, id: string, project = 'demo', provided?: unknown) {
  const idRef = ref(id)
  const projectRef = ref(project)
  const providedRef = ref(provided)
  const state = useEntityFetch(
    kind,
    () => idRef.value,
    () => projectRef.value,
    provided ? ((() => providedRef.value) as never) : undefined,
  )
  return { state, idRef, projectRef }
}

const DEFECT: Defect = {
  id: 'dfc_01M6VZA2NM02VB4BP69DFC39A', projectId: 'demo', title: 'boom', state: 'known',
  category: 'api', createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 7,
}
const RUN: TestRunItem = {
  id: 'run_01M6VZA2NM02VB4BP69STV7QT7', projectId: 'demo', lifecycle: 'finished',
  verdict: 'failed', createdAt: 100, counters: { total: 10, failed: 1, broken: 0, passed: 9, skipped: 0, unknown: 0, flaky: 0 }, resultSeq: 1,
}
const CASE: CaseItem = {
  id: '9f2c8e31a77b0d54c4b1d2c3', stableKey: 'sk', keyKind: 'name', firstSeen: 1, runs: 4, flaky: false, muted: false,
}
const SUGGESTION: TriageSuggestion = {
  id: 'sug_01M6VZA2NM02VB4BP69SUG5A1', projectId: 'demo', kind: 'fingerprint', caseId: 'c', resultId: 'r',
  category: 'api', state: 'open', occurrences: 3, firstSeenAt: 1, lastSeenAt: 2,
}

function apiFor(kind: EntityCardKind, delayed = false): Promise<unknown> {
  const body =
    kind === 'defect'
      ? { data: { defect: DEFECT } }
      : kind === 'run'
        ? { data: RUN }
        : kind === 'case'
          ? { data: [CASE] }
          : { data: SUGGESTION }
  return delayed ? new Promise((resolve) => setTimeout(() => resolve(body), 50)) : Promise.resolve(body)
}

describe('useEntityFetch — the endpoint map', () => {
  it.for([
    ['defect', '/defects/'],
    ['run', '/testruns/'],
    ['case', '/testcases'],
    ['suggestion', '/triage/queue/'],
  ] as const)('%s fetches through its wire endpoint', async ([kind, urlPart]) => {
    apiMock.mockImplementation(() => apiFor(kind))
    const { state } = hostCall(kind, kind === 'case' ? CASE.id! : kind === 'defect' ? DEFECT.id : kind === 'run' ? RUN.id : SUGGESTION.id)
    expect(state.loading.value).toBe(true)
    await vi.waitFor(() => expect(state.loading.value).toBe(false))
    expect(state.error.value).toBe(false)
    expect(apiMock.mock.calls[0]![0]).toContain(urlPart)
    expect(state.data.value).toBeTruthy()
  })

  it('case fetches the list ADDRESSED by id (filter=id==…, limit 1, show=hidden)', async () => {
    apiMock.mockImplementation(() => apiFor('case'))
    hostCall('case', CASE.id!)
    await vi.waitFor(() => expect(apiMock).toHaveBeenCalled())
    const [url, opts] = apiMock.mock.calls[0]! as [string, { params: Record<string, string> }]
    expect(url).toContain('/testcases')
    expect(opts.params.filter).toBe(`id==${CASE.id}`)
    expect(opts.params.limit).toBe(1)
    expect(opts.params.show).toBe('hidden')
  })

  it('run fetches with show=hidden (the maintainer-peek ruling — the server role-gates the flag; recorded in EntityCard.md)', async () => {
    apiMock.mockImplementation(() => apiFor('run'))
    hostCall('run', RUN.id)
    await vi.waitFor(() => expect(apiMock).toHaveBeenCalled())
    const [url, opts] = apiMock.mock.calls[0]! as [string, { params: Record<string, string> }]
    expect(url).toContain(`/testruns/${RUN.id}`)
    expect(opts.params.show).toBe('hidden')
  })

  it('a case the filter misses (hidden + not visible) is an honest error, not empty data', async () => {
    apiMock.mockResolvedValue({ data: [] })
    const { state } = hostCall('case', '9f2c8e31a77b0d54c4b1d2c3')
    await vi.waitFor(() => expect(state.error.value).toBe(true))
    expect(state.data.value).toBeNull()
  })
})

describe('useEntityFetch — the seq guard', () => {
  it('a slow stale answer never lands over the fresh one', async () => {
    let releaseFirst: (v: unknown) => void = () => {}
    const first = new Promise((resolve) => (releaseFirst = resolve))
    apiMock.mockImplementationOnce(() => first).mockImplementationOnce(() => apiFor('defect'))
    const { state, idRef } = hostCall('defect', 'dfc_01M6VZA2NM02VB4BP69DFC39A')
    idRef.value = 'dfc_01M6OTHER7CHARS4BP69DFC39A' // the id changed mid-flight
    await vi.waitFor(() => expect(state.data.value).toEqual(DEFECT))
    releaseFirst({ data: { defect: { ...DEFECT, title: 'STALE' } } }) // the old answer lands late
    await new Promise((r) => setTimeout(r, 10))
    expect(state.data.value).toEqual(DEFECT) // unchanged: the stale answer was seq-rejected
  })

  it('an id going EMPTY mid-flight never lands the stale answer (the review fix round: the early return must bump the seq)', async () => {
    let release: (v: unknown) => void = () => {}
    const inFlight = new Promise((resolve) => (release = resolve))
    apiMock.mockImplementationOnce(() => inFlight)
    const { state, idRef } = hostCall('defect', 'dfc_01M6VZA2NM02VB4BP69DFC39A')
    expect(state.loading.value).toBe(true)
    idRef.value = '' // the id empties while the fetch is aloft
    await new Promise((r) => setTimeout(r, 0))
    expect(state.loading.value).toBe(false) // settled, not stuck loading
    release({ data: { defect: { ...DEFECT, title: 'STALE' } } }) // lands after the empty
    await new Promise((r) => setTimeout(r, 10))
    expect(state.data.value).toBeNull() // RED before the fix: the stale row landed
    expect(state.error.value).toBe(false)
  })
})

describe('useEntityFetch — the LRU (50 entries / 60s)', () => {
  it('THE HOVER-SWEEP PROOF: reopening within the TTL does not refetch', async () => {
    apiMock.mockImplementation(() => apiFor('defect'))
    const a = hostCall('defect', DEFECT.id!)
    await vi.waitFor(() => expect(a.state.data.value).toBeTruthy())
    const b = hostCall('defect', DEFECT.id!) // a second card, same id — the sweep back down the list
    await vi.waitFor(() => expect(b.state.data.value).toBeTruthy())
    const defectCalls = apiMock.mock.calls.filter(([u]) => String(u).includes(`/defects/${DEFECT.id}`))
    expect(defectCalls).toHaveLength(1) // ONE fetch served both opens
  })

  it('the 51st distinct id evicts the least-recently-used entry', async () => {
    apiMock.mockImplementation(() => apiFor('defect'))
    for (let i = 0; i < 51; i++) {
      const n = String(i).padStart(2, '0')
      const h = hostCall('defect', `dfc_01M6VZA2NM02VB4BP69DFC${n}A`)
      await vi.waitFor(() => expect(h.state.data.value).toBeTruthy())
    }
    apiMock.mockClear()
    const again = hostCall('defect', 'dfc_01M6VZA2NM02VB4BP69DFC00A') // the LRU victim
    await vi.waitFor(() => expect(again.state.data.value).toBeTruthy())
    expect(apiMock).toHaveBeenCalled() // evicted → refetched
  })

  it('a cache hit refreshes recency (the oldest STAYS the victim)', async () => {
    apiMock.mockImplementation(() => apiFor('defect'))
    const mk = (n: string) => `dfc_01M6VZA2NM02VB4BP69DFC${n}A`
    // fill exactly 50 entries (id00..id49) — all resident
    for (let i = 0; i < 50; i++) {
      const h = hostCall('defect', mk(String(i).padStart(2, '0')))
      await vi.waitFor(() => expect(h.state.data.value).toBeTruthy())
    }
    apiMock.mockClear()
    // touch id00 (the LRU): the hit must REFRESH its recency — no call
    const touch = hostCall('defect', mk('00'))
    await vi.waitFor(() => expect(touch.state.data.value).toBeTruthy())
    expect(apiMock).not.toHaveBeenCalled()
    // the 51st distinct id evicts the TRUE lru (id01 now), NOT id00
    const overflow = hostCall('defect', mk('99'))
    await vi.waitFor(() => expect(overflow.state.data.value).toBeTruthy())
    const reTouch = hostCall('defect', mk('01')) // evicted
    await vi.waitFor(() => expect(reTouch.state.data.value).toBeTruthy())
    const stayed = hostCall('defect', mk('00')) // still resident
    await vi.waitFor(() => expect(stayed.state.data.value).toBeTruthy())
    // two fetches after the clear: the id99 overflow + the evicted
    // id01 — id00 was served BOTH times from the refreshed cache
    expect(apiMock).toHaveBeenCalledTimes(2)
    expect(apiMock.mock.calls.some(([u]) => String(u).includes(mk('00')))).toBe(false)
  })

  it('past the TTL the entry refetches', async () => {
    vi.useFakeTimers({ now: Date.now() })
    try {
      apiMock.mockImplementation(() => apiFor('defect'))
      const a = hostCall('defect', DEFECT.id!)
      await vi.advanceTimersByTimeAsync(10)
      await vi.waitFor(() => expect(a.state.data.value).toBeTruthy())
      vi.setSystemTime(Date.now() + 60_001) // the TTL lapses
      const b = hostCall('defect', DEFECT.id!)
      await vi.waitFor(() => expect(b.state.data.value).toBeTruthy())
      expect(apiMock).toHaveBeenCalledTimes(2)
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('useEntityFetch — failures', () => {
  it('a rejected fetch sets error (never partial data) and does not cache', async () => {
    apiMock.mockRejectedValueOnce(new Error('boom')).mockImplementation(() => apiFor('defect'))
    const a = hostCall('defect', DEFECT.id!)
    await vi.waitFor(() => expect(a.state.error.value).toBe(true))
    expect(a.state.data.value).toBeNull()
    const b = hostCall('defect', DEFECT.id!) // the retry (no cache entry for a rejection)
    await vi.waitFor(() => expect(b.state.data.value).toBeTruthy())
    expect(apiMock).toHaveBeenCalledTimes(2)
  })

  it('THE LINK RULING: no single-link endpoint — the fetcher rejects, the api is never called', async () => {
    const { state } = hostCall('link', 'lnk_01M6VZA2NM02VB4BP69LNK83D')
    await vi.waitFor(() => expect(state.error.value).toBe(true))
    expect(state.data.value).toBeNull()
    expect(apiMock).not.toHaveBeenCalled()
  })
})

describe('useEntityFetch — the provided-data short-circuit (the card contract)', () => {
  it('data in hand never fetches', async () => {
    const { state } = hostCall('defect', DEFECT.id!, 'demo', DEFECT)
    expect(state.data.value).toEqual(DEFECT)
    expect(state.loading.value).toBe(false)
    await new Promise((r) => setTimeout(r, 10))
    expect(apiMock).not.toHaveBeenCalled()
  })
})
