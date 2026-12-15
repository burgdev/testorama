import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { SSEParser, parseSSEChunk, useLiveStore } from '@/stores/live'

/** Build a fetch Response whose body streams the given chunks. The
 *  optional signal mirrors native fetch semantics: abort errors the body
 *  with an AbortError (the store's widening teardown relies on it). */
function sseResponse(chunks: string[], init?: { status?: number; delayMs?: number; signal?: AbortSignal }) {
  const encoder = new TextEncoder()
  const stream = new ReadableStream<Uint8Array>({
    async start(controller) {
      if (init?.signal) {
        const aborted = () => controller.error(Object.assign(new Error('aborted'), { name: 'AbortError' }))
        if (init.signal.aborted) {
          aborted()
          return
        }
        init.signal.addEventListener('abort', aborted, { once: true })
      }
      for (const c of chunks) {
        if (init?.delayMs) await new Promise((r) => setTimeout(r, init.delayMs))
        controller.enqueue(encoder.encode(c))
      }
      controller.close()
    },
  })
  return new Response(stream, { status: init?.status ?? 200, headers: { 'Content-Type': 'text/event-stream' } })
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

describe('SSE wire parsing', () => {
  it('parses complete frames', () => {
    const frames = parseSSEChunk('id: 7\nevent: testrun.progress\ndata: {"testrun":"x","total":3}\n\n')
    expect(frames).toEqual([{ id: '7', event: 'testrun.progress', data: ['{"testrun":"x","total":3}'] }])
  })

  it('ignores comments and blank tails', () => {
    const frames = parseSSEChunk(': keepalive\n\nevent: ping\ndata: {}\n\n')
    expect(frames).toEqual([{ event: 'ping', data: ['{}'] }])
  })

  it('joins multi-line data', () => {
    const frames = parseSSEChunk('event: x\ndata: {"a":\ndata: 1}\n\n')
    expect(frames[0].data).toEqual(['{"a":', '1}'])
  })

  it('handles CRLF framing', () => {
    const frames = parseSSEChunk('id: 2\r\nevent: y\r\ndata: {"k":1}\r\n\r\n')
    expect(frames).toEqual([{ id: '2', event: 'y', data: ['{"k":1}'] }])
  })

  it('strips exactly ONE leading space from data (SSE spec)', () => {
    // data:<SP><SP>x — the second space is payload, not framing
    const frames = parseSSEChunk('data:  two spaces kept\n\n')
    expect(frames[0].data).toEqual([' two spaces kept'])
    // and no space after the colon leaves the payload untouched
    expect(parseSSEChunk('data:none\n\n')[0].data).toEqual(['none'])
  })
})

describe('SSEParser buffering', () => {
  it('reassembles frames split across chunk boundaries', () => {
    const p = new SSEParser()
    expect(p.feed('id: 1\nevent: a\nda')).toEqual([])
    expect(p.feed('ta: {"x":1}\n\nid: 2\neven')).toEqual([
      { id: '1', event: 'a', data: ['{"x":1}'] },
    ])
    expect(p.feed('t: b\ndata: {"y":2}\n\n')).toEqual([{ id: '2', event: 'b', data: ['{"y":2}'] }])
    expect(p.flush()).toEqual([])
  })

  it('flushes a trailing frame without blank line', () => {
    const p = new SSEParser()
    p.feed('event: tail\ndata: {}\n')
    expect(p.flush()).toEqual([{ event: 'tail', data: ['{}'] }])
    expect(p.flush()).toEqual([])
  })
})

describe('live store over a mock stream', () => {
  it('applies arrivals and lifecycle callbacks', async () => {
    const store = useLiveStore()
    const trueUp = vi.fn()
    const stream = [
      // the coalesced wire (fix-b5-tier3): ONE batch.ingested summary
      // per committed batch — per-result frames never ride SSE
      'id: 10\nevent: batch.ingested\ndata: {"testrun":"L1","project":"acme","batch":"b3","files":2,"results":5,"live":true,"counters":{"passed":4,"failed":1,"broken":0,"skipped":0,"unknown":0,"total":5,"flaky":0,"knownFails":0,"newFails":1}}\n\n',
      'id: 11\nevent: testrun.started\ndata: {"testrun":"L2","project":"acme","title":"nightly"}\n\n',
    ]
    store.subscribe({ topics: ['project.acme'], onResume: trueUp }, {
      fetcher: async () => sseResponse(stream),
    })
    await vi.advanceTimersByTimeAsync(50)
    // stream consumed and ended cleanly: arrivals applied, resume marker set
    expect(['live', 'reconnecting']).toContain(store.conn)
    expect(store.lastEventId).toBe('11')
    expect(store.arrivals.map((a) => a.event)).toEqual(['testrun.started', 'batch.ingested'])
    expect(store.arrivals[0]!.name).toBe('nightly')
    const batch = store.arrivals[1]!
    expect(batch.results).toBe(5)
    expect(batch.files).toBe(2)
    expect(batch.counters).toEqual({ total: 5, passed: 4, failed: 1, broken: 0, skipped: 0, unknown: 0, flaky: 0 })
    // lifecycle transitions request a state true-up
    expect(trueUp).toHaveBeenCalled()
    store.stop()
  })

  it("acts on the server's reset frame — the refetch advisory fires beyond the connect one, and the live frame after it applies (fix-live-stream-resume-reset, W1)", async () => {
    const store = useLiveStore()
    const onResume = vi.fn()
    const onEvent = vi.fn()
    // The server's reset frame EXACTLY as it rides the wire (captured on
    // the lane's probe; the server IT pins the same bytes — S1/S2 in
    // internal/server/it_live_test.go, and S3 pins that the store's name
    // is the server's). The store fires every consumer's onResume at
    // EVERY (re)connect — that one is the baseline; the FRAME's advisory
    // is the one beyond it.
    const serverResetFrame =
      'event: resume:reset\ndata: {"action":"reset","reason":"Last-Event-ID predates the retained event window; refetch state"}\n\n'
    store.lastEventId = 'stale-1' // a reconnecting tab carries its cursor
    store.subscribe({ topics: ['project.acme'], onResume, onEvent }, {
      fetcher: async () =>
        sseResponse([
          ': connected\n\n',
          serverResetFrame,
          // the live frame AFTER the reset still applies (an id'd batch
          // summary: no lifecycle advisory of its own)
          'id: 20\nevent: batch.ingested\ndata: {"testrun":"L9","project":"acme","batch":"b1","files":1,"results":2,"counters":{"passed":2,"failed":0,"broken":0,"skipped":0,"unknown":0,"total":2,"flaky":0}}\n\n',
        ]),
    })
    await vi.advanceTimersByTimeAsync(50)
    expect(onResume.mock.calls.length).toBe(2) // the connect one + the frame's
    expect(onEvent).toHaveBeenCalledWith(
      expect.objectContaining({ event: 'batch.ingested', id: '20' }),
    )
    expect(store.lastEventId).toBe('20')
    expect(store.arrivals.map((a) => a.event)).toEqual(['batch.ingested'])
    store.stop()
  })

  it('a batch.ingested frame updates the arrivals feed with the batch summary (the coalesced wire)', async () => {
    const store = useLiveStore()
    store.subscribe({ topics: ['project.acme'] }, {
      fetcher: async () =>
        sseResponse([
          'id: 40\nevent: batch.ingested\ndata: {"testrun":"L1","project":"acme","type":"batch.ingested","batch":"b7","files":3,"results":12,"live":true,"counters":{"passed":10,"failed":2,"broken":0,"skipped":0,"unknown":0,"total":12,"flaky":0,"knownFails":1,"newFails":1}}\n\n',
        ]),
    })
    await vi.advanceTimersByTimeAsync(50)
    // ONE frame per committed batch: the feed line IS the summary —
    // the batch's result/file counts and the run's post-batch counters
    expect(store.arrivals).toHaveLength(1)
    const line = store.arrivals[0]!
    expect(line.event).toBe('batch.ingested')
    expect(line.testrun).toBe('L1')
    expect(line.batch).toBe('b7')
    expect(line.files).toBe(3)
    expect(line.results).toBe(12)
    expect(line.counters).toEqual({ total: 12, passed: 10, failed: 2, broken: 0, skipped: 0, unknown: 0, flaky: 0 })
    // …and the wire never carries per-result frames: a result.ingested
    // dispatch lands NO arrivals line (result.ingested is outbox-only —
    // direct tailers keep it, SSE consumers never see it)
    store.clearArrivals()
    store._dispatch({
      event: 'result.ingested',
      data: [JSON.stringify({ testrun: 'L1', project: 'acme', name: 'test_login', status: 'failed' })],
    })
    expect(store.arrivals).toHaveLength(0)
    store.stop()
  })

  it('garbled counters on batch.ingested never poison the feed (the SSE arrivals review gap, fix-ledger-web)', () => {
    const store = useLiveStore()
    const feed = (data: unknown) =>
      store._dispatch({ event: 'batch.ingested', data: [typeof data === 'string' ? data : JSON.stringify(data)] })

    // a counters object WITHOUT a numeric total is dropped wholesale —
    // a missing total is not a counters object, the feed line still lands
    feed({ testrun: 'G1', batch: 'b1', files: 1, results: 2, counters: { passed: 3, failed: 1 } })
    expect(store.arrivals[0]!.counters).toBeUndefined()
    // a STRING total is just as total-less
    feed({ testrun: 'G2', batch: 'b2', counters: { total: '12', passed: 9 } })
    expect(store.arrivals[0]!.counters).toBeUndefined()

    // with a numeric total, every field runs the finiteNumber chain:
    // a string value and a null floor to 0, never NaN, never '9'
    feed({ testrun: 'G3', batch: 'b3', counters: { total: 12, passed: '9', failed: null, broken: 2 } })
    expect(store.arrivals[0]!.counters).toEqual({
      total: 12, passed: 0, failed: 0, broken: 2, skipped: 0, unknown: 0, flaky: 0,
    })

    // counters: null / a bare string / absent — all read as no counters
    feed({ testrun: 'G4', batch: 'b4', counters: null })
    expect(store.arrivals[0]!.counters).toBeUndefined()
    feed({ testrun: 'G5', batch: 'b5', counters: 'nope' })
    expect(store.arrivals[0]!.counters).toBeUndefined()
    feed({ testrun: 'G6', batch: 'b6' })
    expect(store.arrivals[0]!.counters).toBeUndefined()

    // the garble never kills the line itself: files/results run the
    // same chain, and a NON-JSON payload degrades to a bare line
    feed({ testrun: 'G7', batch: 'b7', files: 'x', results: null })
    const g7 = store.arrivals[0]!
    expect(g7.files).toBeUndefined()
    expect(g7.results).toBeUndefined()
    feed('{not json')
    expect(store.arrivals[0]!.event).toBe('batch.ingested')
    expect(store.arrivals[0]!.counters).toBeUndefined()
    expect(store.arrivals[0]!.testrun).toBe('')
    store.stop()
  })

  it('one connection, many consumers: frames fan out by topic scope', async () => {
    const store = useLiveStore()
    let connects = 0
    const frames = [
      'id: 1\nevent: testrun.progress\ndata: {"testrun":"L1","project":"acme","total":3}\n\n',
      'id: 2\nevent: testrun.progress\ndata: {"testrun":"L9","project":"other","total":7}\n\n',
      'id: 3\nevent: testrun.started\ndata: {"testrun":"L2","project":"acme","title":"t"}\n\n',
    ].join('')
    const fetcher = async (_u: string, init?: RequestInit) => {
      connects++
      // the FIRST connection is torn down by the widen (frames it buffered
      // die with the abort — the real server's Last-Event-ID replay is what
      // makes widening lossless); the WIDENED second connect carries frames
      return sseResponse(connects === 2 ? [frames] : [], { signal: init?.signal ?? undefined })
    }
    const acme: string[] = []
    const other: string[] = []
    const unsubA = store.subscribe(
      { topics: ['project.acme'], onEvent: (ev) => acme.push(String(ev.data.testrun)) },
      { fetcher },
    )
    // A second consumer on the same project widens the connection's topic
    // union (one reconnect) — never a second connection per consumer.
    const unsubB = store.subscribe({ topics: ['project.other'], onEvent: (ev) => other.push(String(ev.data.testrun)) })
    await vi.advanceTimersByTimeAsync(50)
    expect(connects).toBeGreaterThanOrEqual(2)
    // the project-scoped consumer saw ONLY its frames…
    expect(acme).toEqual(['L1', 'L2'])
    // …and the other consumer only the other project's
    expect(other).toEqual(['L9'])
    unsubA()
    unsubB()
    expect(store.conn).toBe('idle') // last consumer out drops the connection
  })

  it('connects with the platform fetch when no fetcher is injected (fix-list-performance F1)', async () => {
    const store = useLiveStore()
    // Production callers pass only an apiKey — before the platform-fetch
    // default this threw synchronously (fetcher null), four "failures"
    // tripped the poll fallback in ~2s, and every consumer refetched its
    // full view every 3s forever. The stub stands in for the browser's
    // native fetch; the URL must survive the new URL(input, origin)
    // normalization seam.
    const realFetch = globalThis.fetch
    const calls: string[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: string | URL | Request, init?: RequestInit) => {
        calls.push(String(input))
        return sseResponse(
          ['id: 1\nevent: testrun.progress\ndata: {"testrun":"L1","project":"acme","total":3}\n\n'],
          { signal: init?.signal ?? undefined },
        )
      }),
    )
    const onResume = vi.fn()
    store.subscribe({ topics: ['project.acme'], onResume }, { apiKey: () => '' })
    await vi.advanceTimersByTimeAsync(50)
    // the stub stream EOFs after its frame → 'reconnecting' is the honest
    // post-live state (same as the mock-stream test above); what the seam
    // pins: the PLATFORM fetch dialed, zero failures, no poll loop.
    expect(['live', 'reconnecting']).toContain(store.conn)
    expect(store._failStreak).toBe(0)
    expect(store._pollTimer).toBeNull()
    expect(calls[0]).toContain('/api/v1/events?topics=project.acme')
    expect(onResume).toHaveBeenCalled() // connect established → true-up
    vi.unstubAllGlobals()
    expect(globalThis.fetch).toBe(realFetch)
    store.stop()
  })

  it('sends Last-Event-ID on reconnect after a clean server EOF', async () => {
    const store = useLiveStore()
    const seenHeaders: (string | undefined)[] = []
    let calls = 0
    store.subscribe({ topics: ['project.acme'] }, {
      fetcher: async (_url, init) => {
        calls++
        seenHeaders.push((init?.headers as Record<string, string> | undefined)?.['Last-Event-ID'])
        return sseResponse(calls === 1 ? ['id: 5\nevent: testrun.progress\ndata: {"testrun":"L1"}\n\n'] : [])
      },
    })
    await vi.advanceTimersByTimeAsync(50) // first stream ends cleanly
    await vi.advanceTimersByTimeAsync(600) // reconnect window
    expect(calls).toBeGreaterThanOrEqual(2)
    expect(seenHeaders[1]).toBe('5')
    store.stop()
  })

  it('drops frames while paused but advances the resume marker', async () => {
    const store = useLiveStore()
    store.setPaused(true)
    store.subscribe({ topics: ['project.acme'] }, {
      fetcher: async () =>
        sseResponse(['id: 20\nevent: batch.ingested\ndata: {"testrun":"L1","project":"acme","batch":"b1","files":1,"results":2,"counters":{"total":2,"passed":2,"failed":0,"broken":0,"skipped":0,"unknown":0,"flaky":0}}\n\n']),
    })
    await vi.advanceTimersByTimeAsync(50)
    expect(store.arrivals).toHaveLength(0)
    expect(store.arrivalsDropped).toBe(1)
    expect(store.lastEventId).toBe('20')
    store.stop()
  })

  it('falls back to polling after repeated connection failures', async () => {
    const store = useLiveStore()
    let failures = 0
    store.subscribe({ topics: ['project.acme'] }, {
      fetcher: async () => {
        failures++
        throw new Error('connection refused')
      },
    })
    // burn through the reconnect backoff ladder (4 failures → polling)
    await vi.advanceTimersByTimeAsync(20000)
    expect(failures).toBeGreaterThanOrEqual(4)
    expect(store.conn).toBe('polling')
    store.stop()
  })

  it('re-probes SSE while polling and recovers when the stream works again', async () => {
    const store = useLiveStore()
    let attempts = 0
    const enc = new TextEncoder()
    // a stream that stays OPEN after its one frame, so 'live' is the
    // steady state once the re-probe connects
    const stream = () =>
      new Response(
        new ReadableStream({
          start(c) {
            c.enqueue(enc.encode('id: 30\nevent: testrun.progress\ndata: {"testrun":"L1"}\n\n'))
          },
        }),
        { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
      )
    store.subscribe({ topics: ['project.acme'] }, {
      fetcher: async () => {
        attempts++
        // first 4 attempts fail (→ polling); the 5th is the re-probe hit
        if (attempts <= 4) throw new Error('proxy strips the stream')
        return stream()
      },
    })
    await vi.advanceTimersByTimeAsync(8000) // backoff ladder → polling
    expect(store.conn).toBe('polling')
    // every 5th poll tick fires a re-probe; the 5th attempt succeeds and
    // the store flips back to 'live' (polling is not a one-way door)
    await vi.advanceTimersByTimeAsync(20000)
    expect(attempts).toBeGreaterThanOrEqual(5)
    expect(store.conn).toBe('live')
    expect(store.lastEventId).toBe('30')
    store.stop()
  })
})
