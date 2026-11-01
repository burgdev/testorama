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
 * Pause/resume: while paused, frames are tracked (lastEventId advances)
 * but not applied; resume triggers a state refetch through the registered
 * callback so the view true-ups instead of replaying a backlog.
 */
import { defineStore } from 'pinia'
import type { LiveEvent } from '@/api/types'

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

export interface ArrivalLine {
  at: number
  event: string
  launch: string
  name?: string
  status?: string
}

const MAX_ARRIVALS = 200
const SSE_FAILURES_BEFORE_POLLING = 4
const POLL_INTERVAL_MS = 3000
/** while polling, re-probe SSE every Nth tick: a proxy that broke the
 *  stream mid-session (or came back up) should not strand us in polling
 *  until the next full page load — the fallback must be a door that
 *  swings both ways (review R6). */
const SSE_REPROBE_EVERY_POLLS = 5

interface LiveOptions {
  fetcher?: Fetcher
  /** key auth header value ('' = anonymous demo mode) */
  apiKey?: () => string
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
    _onResume: null as null | (() => void),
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
     * Start (or restart) the stream for a set of topics. Calls
     * onResume(trueUp) whenever a refetch is advisable: initial connect,
     * polling fallback engagement, and manual resume.
     */
    start(topics: string[], onResume: () => void, opts: LiveOptions = {}) {
      this.stop()
      this._running = true
      this._topics = topics
      this._onResume = onResume
      this._fetcher = opts.fetcher ?? ((i, init) => fetch(i, init))
      this._apiKey = opts.apiKey ?? null
      this.conn = 'connecting'
      void this.connect()
    },

    stop() {
      this._running = false
      if (this._stop) this._stop()
      this._stop = null
      if (this._pollTimer) clearInterval(this._pollTimer)
      this._pollTimer = null
      this._failStreak = 0
      this.conn = 'idle'
    },

    setPaused(p: boolean) {
      this.paused = p
      if (!p && this._onResume) {
        // State may have moved under the pause: true-up, don't replay.
        this._onResume()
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
        this._onResume?.()
        return
      }
      if (this.paused) {
        if (frame.event !== 'launch.progress') this.arrivalsDropped++
        return
      }
      this._apply(ev)
    },

    _apply(ev: LiveEvent) {
      const launch = typeof ev.data.launch === 'string' ? ev.data.launch : ''
      switch (ev.event) {
        case 'result.ingested':
          this.arrivals.unshift({
            at: Date.now(),
            event: ev.event,
            launch,
            name: typeof ev.data.name === 'string' ? ev.data.name : undefined,
            status: typeof ev.data.status === 'string' ? ev.data.status : undefined,
          })
          if (this.arrivals.length > MAX_ARRIVALS) this.arrivals.length = MAX_ARRIVALS
          break
        case 'launch.started':
        case 'launch.finished':
        case 'project.activity':
          this.arrivals.unshift({
            at: Date.now(),
            event: ev.event === 'project.activity' ? String(ev.data.kind ?? 'activity') : ev.event,
            launch: launch || (typeof ev.data.launchId === 'string' ? (ev.data.launchId as string) : ''),
            name: typeof ev.data.title === 'string' ? ev.data.title : undefined,
          })
          if (this.arrivals.length > MAX_ARRIVALS) this.arrivals.length = MAX_ARRIVALS
          // lifecycle transitions need a fresh fetch (counters, cards)
          this._onResume?.()
          break
        case 'launch.progress':
          // counters moved (server coalesces ≤1/s per launch): ask the view
          // for a debounced true-up so live cards tick; no feed line.
          this._onResume?.()
          break
        default:
          break
      }
    },

    async connect() {
      if (!this._running) return
      const ac = new AbortController()
      this._stop = () => ac.abort()
      const url = `/api/v1/events?topics=${encodeURIComponent(this._topics.join(','))}`
      const headers: Record<string, string> = { Accept: 'text/event-stream' }
      if (this.lastEventId) headers['Last-Event-ID'] = this.lastEventId
      const key = this._apiKey?.()
      if (key) headers['Authorization'] = `Bearer ${key}`

      try {
        const resp = await this._fetcher!(url, { headers, signal: ac.signal })
        if (!resp.ok || !resp.body) throw new Error(`events HTTP ${resp.status}`)
        this.conn = 'live'
        this._failStreak = 0
        if (this._pollTimer) {
          clearInterval(this._pollTimer)
          this._pollTimer = null
        }
        this._onResume?.()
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
      this._onResume?.()
      this._pollTimer = setInterval(() => {
        if (!this.paused) this._onResume?.()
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
