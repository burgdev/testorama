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
      'id: 10\nevent: result.ingested\ndata: {"testrun":"L1","status":"failed","name":"test_login"}\n\n',
      'id: 11\nevent: testrun.started\ndata: {"testrun":"L2","project":"acme","title":"nightly"}\n\n',
    ]
    store.subscribe({ topics: ['project.acme'], onResume: trueUp }, {
      fetcher: async () => sseResponse(stream),
    })
    await vi.advanceTimersByTimeAsync(50)
    // stream consumed and ended cleanly: arrivals applied, resume marker set
    expect(['live', 'reconnecting']).toContain(store.conn)
    expect(store.lastEventId).toBe('11')
    expect(store.arrivals.map((a) => a.name)).toEqual(['nightly', 'test_login'])
    // lifecycle transitions request a state true-up
    expect(trueUp).toHaveBeenCalled()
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
        sseResponse(['id: 20\nevent: result.ingested\ndata: {"testrun":"L1","name":"p"}\n\n']),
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
