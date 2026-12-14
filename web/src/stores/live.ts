/**
 * Live stream store (spec 05 UI contract).
 *
 * Transport: fetch-based SSE reading, NOT native EventSource — API keys
 * travel as Authorization headers (spec 08: never query strings, and
 * EventSource cannot set headers). The reader implements the same framing
 * (id/event/data, comment lines) and adds what EventSource would have
 * given us: auto-reconnect with Last-Event-ID resume, and a polling
 * fallback after repeated failures (proxy-stripped SSE is detected
 * automatically — no client config).
 *
 * ONE CONNECTION, MANY CONSUMERS (add-ui-complete): several views can ride
 * the same stream (the live grid and the testruns table both listen to
 * project.<id>) — subscribe() registers a consumer with its own topic
 * scope and callbacks; the connection's topic set is the union of all
 * consumers' topics, and the transport runs only while at least one
 * consumer is subscribed. Frames fan out to the consumers whose topics
 * match (project.<id> matches the frame's project, testrun.<id> its test run,
 * '*' everything); the arrivals feed stays a global, view-agnostic log.
 *
 * Pause/resume: while paused, frames are tracked (lastEventId advances)
 * but not applied; resume triggers a state refetch through every
 * consumer's onResume so views true-up instead of replaying a backlog.
 */
import { defineStore } from 'pinia'
import type { LiveEvent } from '@/api/types'
import { apiBase } from '@/lib/runtimeEnv'

export type ConnState = 'idle' | 'connecting' | 'live' | 'reconnecting' | 'polling'

export type Fetcher = (input: string, init?: RequestInit) => Promise<Response>

/** wire-frame parser result */
interface ParsedFrame {
  id?: string
  event?: string
  data: string[]
}

export function parseSSEChunk(chunk: string): ParsedFrame[] {
  // SSE frames are separated by a blank line; chunk boundaries do not
  // respect that, so the caller buffers (see SSEParser class below).
  const frames: ParsedFrame[] = []
  let cur: ParsedFrame | null = null
  for (const line of chunk.split('\n')) {
    if (line === '' || line === '\r') {
      if (cur) frames.push(cur)
      cur = null
      continue
    }
    const l = line.endsWith('\r') ? line.slice(0, -1) : line
    if (l.startsWith(':')) continue // comment / keepalive
    if (!cur) cur = { data: [] }
    if (l.startsWith('id:')) cur.id = l.slice(3).trim()
    else if (l.startsWith('event:')) cur.event = l.slice(6).trim()
    else if (l.startsWith('data:')) {
      // SSE spec: strip EXACTLY ONE leading U+0020 after the colon — a
      // payload that deliberately starts with a space must keep the rest
      // (trimStart() would eat them all).
      const dv = l.slice(5)
      cur.data.push(dv.startsWith(' ') ? dv.slice(1) : dv)
    }
  }
  if (cur) frames.push(cur)
  return frames
}

/** Incremental SSE parser: feed arbitrary chunks, get complete frames. */
export class SSEParser {
  private buf = ''
  feed(chunk: string): ParsedFrame[] {
    this.buf += chunk
    // split on blank line, keep the last (possibly incomplete) part buffered
    const parts = this.buf.split(/\n\n|\r\n\r\n/)
    this.buf = parts.pop() ?? ''
    const frames: ParsedFrame[] = []
    for (const part of parts) {
      frames.push(...parseSSEChunk(part + '\n\n'))
    }
    return frames
  }
  /** flush trailing frame at stream end */
  flush(): ParsedFrame[] {
    if (!this.buf.trim()) {
      this.buf = ''
      return []
    }
    const rest = this.buf
    this.buf = ''
    return parseSSEChunk(rest + '\n\n')
  }
}

/** The run counters a batch.ingested frame carries post-batch (the
 *  plain per-status set — the coalesced wire's honest progress facts). */
export interface BatchCounters {
  total: number
  passed: number
  failed: number
  broken: number
  skipped: number
  unknown: number
  flaky: number
}

export interface ArrivalLine {
  at: number
  event: string
  testrun: string
  name?: string
  /** batch.ingested summary (the coalesced wire, fix-b5-tier3): one
   *  frame per COMMITTED batch — the feed shows N results + counters,
   *  never per-result lines (result.ingested never rides SSE). */
  batch?: string
  files?: number
  results?: number
  counters?: BatchCounters
}

const MAX_ARRIVALS = 200
const SSE_FAILURES_BEFORE_POLLING = 4
const POLL_INTERVAL_MS = 3000
/** while polling, re-probe SSE every Nth tick: a proxy that broke the
 *  stream mid-session (or came back up) should not strand us in polling
 *  until the next full page load — the fallback must be a door that
 *  swings both ways (review R6). */
const SSE_REPROBE_EVERY_POLLS = 5

/** One subscriber on the shared connection. */
export interface LiveConsumer {
  /** topic scope: project.<id>, testrun.<id>, '*' (frames fan out by match) */
  topics: string[]
  /** every frame whose topic matches this consumer's scope */
  onEvent?: (ev: LiveEvent) => void
  /** refetch advisory: connect established, polling fallback engaged,
   *  pause resumed, or resume:reset — true-up, don't replay */
  onResume?: () => void
}

interface LiveOptions {
  fetcher?: Fetcher
  /** key auth header value ('' = anonymous demo mode) */
  apiKey?: () => string
}

/** The transport default: the platform fetch, normalized through the
 *  same URL seam the API client uses (new URL(input, origin) — relative
 *  bases resolve same-origin, an absolute split-deployment apiBase()
 *  passes through unchanged). Production callers pass only an apiKey —
 *  without this default the shared connection could never dial (the
 *  injected-fetcher seam was test-only in practice), tripped the poll
 *  fallback within ~2s and refetched every consumer's view every 3s
 *  forever (fix-list-performance F1: 38 identical runs-list GETs
 *  measured in 64s on an idle tab). Injected fetchers keep precedence
 *  for tests and sandboxed environments. */
const platformFetch: Fetcher = (input, init) => fetch(new URL(input, window.location.origin), init)

/** topicMatch: does a frame belong to a consumer with these topics?
 *  The server already filtered the stream by the connection's union; this
 *  is the per-consumer scoping so a testruns-table consumer never reacts
 *  to another project's frames. */
export function topicMatch(topics: string[], ev: LiveEvent): boolean {
  if (topics.length === 0 || topics.includes('*')) return true
  const project = typeof ev.data.project === 'string' ? ev.data.project : ''
  const testrun = typeof ev.data.testrun === 'string' ? ev.data.testrun : ''
  return topics.some((t) => {
    if (t === 'project.' + project && project) return true
    if (t === 'testrun.' + testrun && testrun) return true
    return false
  })
}

export const useLiveStore = defineStore('live', {
  state: () => ({
    conn: 'idle' as ConnState,
    paused: false,
    lastEventId: '' as string,
    arrivals: [] as ArrivalLine[],
    arrivalsDropped: 0,
    _stop: null as null | (() => void),
    _topics: [] as string[],
    _failStreak: 0,
    _pollTimer: null as null | ReturnType<typeof setInterval>,
    _pollTicks: 0,
    _consumers: [] as (LiveConsumer & { _id: number })[],
    _nextConsumerId: 1,
    _fetcher: null as null | Fetcher,
    _apiKey: null as null | (() => string),
    /** lifecycle flag: conn is the DISPLAY state, _running owns stop() */
    _running: false,
  }),

  getters: {
    liveCount: (s) => s.arrivals.length,
  },

  actions: {
    /**
     * Subscribe a consumer to the shared stream. Starts the connection on
     * the first consumer; widens the connection's topic set (reconnect,
     * resume marker preserved) when a consumer adds topics. Returns the
     * unsubscribe function — the connection drops with the last consumer.
     */
    subscribe(c: LiveConsumer, opts: LiveOptions = {}): () => void {
      const consumer = { ...c, _id: this._nextConsumerId++ }
      this._consumers.push(consumer)
      if (opts.fetcher && !this._fetcher) this._fetcher = opts.fetcher
      if (opts.apiKey && !this._apiKey) this._apiKey = opts.apiKey
      const union = unionTopics(this._consumers)
      const topicsChanged =
        !this._running || union.length !== this._topics.length || union.some((t, i) => t !== this._topics[i])
      this._topics = union
      if (!this._running) {
        this._running = true
        this.conn = 'connecting'
        void this.connect()
      } else if (topicsChanged) {
        // Widen/narrow the live connection's scope; the resume marker lets
        // the server replay what the new topics produced while we rewire.
        this._haltTransport()
        this.conn = 'connecting'
        void this.connect()
      }
      return () => this._unsubscribe(consumer._id)
    },

    _unsubscribe(id: number) {
      this._consumers = this._consumers.filter((c) => c._id !== id)
      this._topics = unionTopics(this._consumers)
      if (this._consumers.length === 0) {
        this.stop()
        return
      }
      // The connection keeps its (possibly wider) topic set: narrowing
      // would drop other consumers' frames mid-stream for no gain — the
      // per-consumer match already scopes dispatch.
    },

    /** Test/back-compat shim: one anonymous consumer. */
    start(topics: string[], onResume: () => void, opts: LiveOptions = {}): () => void {
      return this.subscribe({ topics, onResume }, opts)
    },

    stop() {
      this._haltTransport()
      this._running = false
      this._failStreak = 0
      this.conn = 'idle'
    },

    /** Transport teardown without touching consumer state. */
    _haltTransport() {
      if (this._stop) this._stop()
      this._stop = null
      if (this._pollTimer) clearInterval(this._pollTimer)
      this._pollTimer = null
    },

    setPaused(p: boolean) {
      this.paused = p
      if (!p) {
        // State may have moved under the pause: true-up, don't replay.
        for (const c of this._consumers) c.onResume?.()
      }
    },

    clearArrivals() {
      this.arrivals = []
      this.arrivalsDropped = 0
    },

    _dispatch(frame: ParsedFrame) {
      if (frame.id) this.lastEventId = frame.id
      if (!frame.event) return
      let data: Record<string, unknown> = {}
      try {
        data = frame.data.length ? (JSON.parse(frame.data.join('\n')) as Record<string, unknown>) : {}
      } catch {
        /* non-JSON data: ignore */
      }
      const ev: LiveEvent = { id: frame.id, event: frame.event, data }
      if (frame.event === 'resume:reset') {
        for (const c of this._consumers) c.onResume?.()
        return
      }
      if (this.paused) {
        if (frame.event !== 'testrun.progress') this.arrivalsDropped++
        return
      }
      this._apply(ev)
    },

    _apply(ev: LiveEvent) {
      const testrun = typeof ev.data.testrun === 'string' ? ev.data.testrun : ''
      switch (ev.event) {
        case 'batch.ingested': {
          // ONE frame per committed batch (fix-b5-tier3's coalescing):
          // the feed line IS the batch summary — result/file counts and
          // the run's post-batch counters. Per-result result.ingested
          // frames never ride the SSE wire (outbox-only for direct
          // tailers), so there is no per-result line to lose.
          const c = ev.data.counters
          const counters =
            c && typeof c === 'object' && typeof (c as Record<string, unknown>).total === 'number'
              ? pickBatchCounters(c as Record<string, unknown>)
              : undefined
          this.arrivals.unshift({
            at: Date.now(),
            event: ev.event,
            testrun,
            batch: typeof ev.data.batch === 'string' ? ev.data.batch : undefined,
            files: finiteNumber(ev.data.files),
            results: finiteNumber(ev.data.results),
            counters,
          })
          if (this.arrivals.length > MAX_ARRIVALS) this.arrivals.length = MAX_ARRIVALS
          break
        }
        case 'testrun.started':
        case 'testrun.finished':
        case 'project.activity':
          this.arrivals.unshift({
            at: Date.now(),
            event: ev.event === 'project.activity' ? String(ev.data.kind ?? 'activity') : ev.event,
            testrun: testrun || (typeof ev.data.testrunId === 'string' ? (ev.data.testrunId as string) : ''),
            name: typeof ev.data.title === 'string' ? ev.data.title : undefined,
          })
          if (this.arrivals.length > MAX_ARRIVALS) this.arrivals.length = MAX_ARRIVALS
          // lifecycle transitions need a fresh fetch (counters, cards)
          for (const c of this._consumers) if (topicMatch(c.topics, ev)) c.onResume?.()
          break
        case 'testrun.progress':
          // counters moved (server coalesces ≤1/s per test run): consumers
          // patch in place or debounce a true-up; no feed line.
          for (const c of this._consumers) if (topicMatch(c.topics, ev)) c.onEvent?.(ev)
          break
        default:
          break
      }
      // Non-lifecycle frames still fan out to matching consumers (the
      // testruns table keys off testrun.started/finished/progress; anything
      // new needs no store change).
      if (ev.event !== 'testrun.progress') {
        for (const c of this._consumers) if (topicMatch(c.topics, ev)) c.onEvent?.(ev)
      }
    },

    async connect() {
      if (!this._running) return
      const ac = new AbortController()
      this._stop = () => ac.abort()
      // apiBase() (add-static-ui): '' = same-origin, the embedded
      // default; split deployments stream from the API origin too —
      // a relative URL here would hit the static host and kill live
      // updates in exactly the deployments that watch them.
      const url = `${apiBase()}/api/v1/events?topics=${encodeURIComponent(this._topics.join(','))}`
      const headers: Record<string, string> = { Accept: 'text/event-stream' }
      if (this.lastEventId) headers['Last-Event-ID'] = this.lastEventId
      const key = this._apiKey?.()
      if (key) headers['Authorization'] = `Bearer ${key}`

      try {
        // Cookie sessions (add-security-gates 8.12): the httpOnly
        // __Host-session cookie rides the stream like every other
        // request — a session-authenticated SPA keeps live updates
        // without any Bearer slot filled.
        const doFetch = this._fetcher ?? platformFetch
        const resp = await doFetch(url, { headers, signal: ac.signal, credentials: 'include' })
        if (!resp.ok || !resp.body) throw new Error(`events HTTP ${resp.status}`)
        this.conn = 'live'
        this._failStreak = 0
        if (this._pollTimer) {
          clearInterval(this._pollTimer)
          this._pollTimer = null
        }
        for (const c of this._consumers) c.onResume?.()
        const parser = new SSEParser()
        const reader = resp.body.getReader()
        const decoder = new TextDecoder()
        for (;;) {
          const { done, value } = await reader.read()
          if (done) break
          for (const frame of parser.feed(decoder.decode(value, { stream: true }))) {
            this._dispatch(frame)
          }
        }
        for (const frame of parser.flush()) this._dispatch(frame)
        // clean server EOF: reconnect with resume (stop() owns the exit)
        if (this._running) this._scheduleReconnect()
      } catch (err) {
        if ((err as Error).name === 'AbortError' || !this._running) return
        this._registerFailure()
      }
    },

    _registerFailure() {
      this._failStreak++
      if (this._failStreak >= SSE_FAILURES_BEFORE_POLLING) {
        this._startPolling()
      } else {
        this._scheduleReconnect()
      }
    },

    _scheduleReconnect() {
      if (!this._running) return
      this.conn = 'reconnecting'
      const wait = Math.min(4000, 300 * 2 ** (this._failStreak - 1)) + Math.random() * 200
      const t = setTimeout(() => {
        if (this._running && this.conn === 'reconnecting') void this.connect()
      }, wait)
      const prevStop = this._stop
      this._stop = () => {
        clearTimeout(t)
        prevStop?.()
      }
    },

    _startPolling() {
      if (!this._running || this._pollTimer) return
      this.conn = 'polling'
      this._pollTicks = 0
      for (const c of this._consumers) c.onResume?.()
      this._pollTimer = setInterval(() => {
        if (!this.paused) for (const c of this._consumers) c.onResume?.()
        // every Nth tick, probe whether SSE works again; on success
        // connect() clears the timer and flips conn to 'live', on failure
        // _registerFailure sees the streak already ≥ threshold and we
        // keep polling (conn stays honest at 'polling' until proven live).
        if (++this._pollTicks % SSE_REPROBE_EVERY_POLLS === 0) {
          this._failStreak = SSE_FAILURES_BEFORE_POLLING
          void this.connect()
        }
      }, POLL_INTERVAL_MS)
    },
  },
})

/** unionTopics: sorted distinct topic list across consumers. */
function unionTopics(consumers: { topics: string[] }[]): string[] {
  const set = new Set<string>()
  for (const c of consumers) for (const t of c.topics) set.add(t)
  return [...set].sort()
}

/** finiteNumber: a wire number we can trust, or undefined. */
function finiteNumber(v: unknown): number | undefined {
  return typeof v === 'number' && Number.isFinite(v) ? v : undefined
}

/** pickBatchCounters: the plain per-status counters off a
 *  batch.ingested frame (a counters object without a numeric total is
 *  dropped upstream; absent fields floor to 0, never NaN). */
function pickBatchCounters(c: Record<string, unknown>): BatchCounters {
  return {
    total: finiteNumber(c.total) ?? 0,
    passed: finiteNumber(c.passed) ?? 0,
    failed: finiteNumber(c.failed) ?? 0,
    broken: finiteNumber(c.broken) ?? 0,
    skipped: finiteNumber(c.skipped) ?? 0,
    unknown: finiteNumber(c.unknown) ?? 0,
    flaky: finiteNumber(c.flaky) ?? 0,
  }
}
