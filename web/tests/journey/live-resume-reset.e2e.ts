/**
 * Journey: the live stream's reset frame reaches an open tab
 * (openspec fix-live-stream-resume-reset, pin W2).
 *
 * A tab that reconnects with a Last-Event-ID the outbox cannot resume is
 * sent ONE frame, `event: resume:reset`, and must refetch BECAUSE of that
 * frame. The frame is easy to fake-green: every (re)connect already fires
 * the store's refetch advisory, and the runs list COALESCES advisories
 * that land inside its pending 1.5 s timer — a frame delivered together
 * with the connect comment produces no second request at all. So the
 * stream here is a stub THIS CELL DRIVES, and the frame is delivered
 * only after the connect advisory's own list request has been observed
 * and finished:
 *
 *   connect comment  → the tab's true-up request observed, then quiet
 *   one run created   → through the public API, NEVER announced on the
 *                       stubbed stream: the tab cannot know it yet
 *   the frame alone   → a list request made after it, and the run's row
 *                       rendered
 *
 * The control leg sends a comment in place of the frame: no list request
 * beyond the connect one inside an observation floor, and the row stays
 * absent. The stub holds its ONE stream open for the whole cell (it
 * never ends: no reconnect, no second connect advisory); the page's
 * client-close at teardown is the fetch guard's designed abort.
 *
 * The run each cell makes is REMOVED before the cell ends, on a green
 * or a red (openspec fix-micro-2026-12-15-c, hygiene: the listing's
 * window is every later journey's — this file's two empty runs at the
 * top of it are one more way a journey that reads position 0 goes
 * wrong), and the cell's LAST step finds none of its runs left in the
 * fifty newest. Mutant (the change's M3): the cleanup dropped reds that
 * last step.
 *
 * Mutant: the store's `resume:reset` branch removed or renamed (M-c2)
 * reds both legs' oracles — the frame stops being a signal.
 */
import { test, expect, appReady } from './helpers'
import http from 'node:http'
import type { AddressInfo } from 'node:net'
import type { APIRequestContext, Page, Request } from '@playwright/test'

const PROJECT = 'demo'
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const LIST_PATH = `/api/v1/projects/${PROJECT}/testruns`
/** What the cell's own runs are titled (and the marker the last step
 *  finds them by). */
const OWN_RUN_TITLE = 'W2 reset journey (unannounced run)'
const OWN_RUN_MARKER = 'W2 reset journey'

/** The server's reset frame EXACTLY as it rides the wire — the lane's
 *  probe captured it and the server IT pins the same bytes (S1/S2 in
 *  internal/server/it_live_test.go; S3 pins the store's name to it). */
const SERVER_RESET_FRAME =
  'event: resume:reset\ndata: {"action":"reset","reason":"Last-Event-ID predates the retained event window; refetch state"}\n\n'

/** The runs list's coalescing window (TestRunsView's scheduleRefetch):
 *  an advisory inside a pending timer is dropped; the connect advisory's
 *  request therefore cannot start before this many ms after connect. */
const COALESCE_MS = 1500
/** Observation floors — the wall-clock law's sanctioned NEGATIVES (the Go
 *  ITs' `drain(d)`): bounded waits inside which nothing may happen, never
 *  used to await a positive. */
const QUIET_MS = 2000 // the list quiet after the connect advisory's request
const CONTROL_MS = COALESCE_MS + 1000 // the control: no request after the comment
/** The bounded-poll ceiling for a POSITIVE (an event the cell waits on). */
const WAIT_MS = 15_000

interface Stub {
  origin: string
  /** resolves when the tab's events request reaches the stub */
  connected: Promise<{ at: number }>
  write: (chunk: string) => void
  ended: () => boolean
  close: () => Promise<void>
}

/** startStub serves the tab's live stream: the connect comment at once,
 *  then whatever the cell writes; the response is held open. */
async function startStub(): Promise<Stub> {
  let connect!: (v: { at: number }) => void
  const connected = new Promise<{ at: number }>((resolve) => {
    connect = resolve
  })
  let stream: http.ServerResponse | null = null
  const server = http.createServer((req, res) => {
    if ((req.url ?? '').startsWith('/api/v1/events')) {
      res.writeHead(200, {
        'Content-Type': 'text/event-stream; charset=utf-8',
        'Cache-Control': 'no-store',
      })
      res.write(': connected\n\n')
      stream = res
      connect({ at: Date.now() })
      return // held open: the cell drives it
    }
    res.writeHead(404).end()
  })
  return new Promise<Stub>((resolve, reject) => {
    server.once('error', reject)
    server.listen(0, '127.0.0.1', () => {
      const { port } = server.address() as AddressInfo
      resolve({
        origin: `http://127.0.0.1:${port}`,
        connected,
        write: (chunk) => {
          if (!stream || stream.writableEnded) throw new Error('the stub has no open stream to write to')
          stream.write(chunk)
        },
        ended: () => stream === null || stream.writableEnded || stream.destroyed,
        close: () =>
          new Promise<void>((done) => {
            server.closeAllConnections()
            server.close(() => done())
          }),
      })
    })
  })
}

/** ListRequests tracks the runs-list endpoint: every request's start
 *  time, how many are in flight, and an event wait for the next start. */
function trackListRequests(page: Page) {
  const starts: Array<{ at: number; req: Request }> = []
  const isList = (u: string) => {
    try {
      return new URL(u).pathname === LIST_PATH
    } catch {
      return false
    }
  }
  let inFlight = 0
  page.on('request', (r) => {
    if (!isList(r.url())) return
    starts.push({ at: Date.now(), req: r })
    inFlight++
  })
  page.on('requestfinished', (r) => {
    if (isList(r.url())) inFlight--
  })
  page.on('requestfailed', (r) => {
    if (isList(r.url())) inFlight--
  })
  return {
    starts,
    inFlight: () => inFlight,
    /** the next list request starting at or after `notBefore` */
    async nextStart(notBefore: number): Promise<{ at: number; req: Request }> {
      const begun = Date.now()
      for (;;) {
        const hit = starts.find((s) => s.at >= notBefore)
        if (hit) return hit
        if (Date.now() - begun > WAIT_MS)
          throw new Error(`no runs-list request started within ${WAIT_MS} ms (seen ${starts.length})`)
        await new Promise((r) => setTimeout(r, 50)) // the bounded poll's cadence
      }
    },
    /** the list quiet: none in flight and no start for `floorMs` */
    async quiet(floorMs: number): Promise<void> {
      const begun = Date.now()
      for (;;) {
        const idle = Date.now() - (starts.at(-1)?.at ?? 0)
        if (inFlight === 0 && idle >= floorMs) return
        if (Date.now() - begun > WAIT_MS)
          throw new Error(`the runs list never went quiet (${starts.length} requests, ${inFlight} in flight)`)
        await new Promise((r) => setTimeout(r, Math.min(100, floorMs - idle)))
      }
    },
  }
}

async function finished(req: Request): Promise<void> {
  const resp = await req.response()
  if (!resp || !resp.ok()) throw new Error(`runs-list request answered ${resp?.status() ?? 'nothing'}`)
  // Response.finished(): null once the response finished, an Error if it failed
  const failure = await resp.finished()
  if (failure) throw failure
}

/** The one run created through the public API AFTER the tab's connect
 *  true-up — never announced on the stubbed stream. Answers the ref the
 *  cell finds the row by and the id the cleanup removes it by. */
async function createUnannouncedRun(page: Page): Promise<{ ref: string; id: string }> {
  const ref = `w2-reset-${Date.now()}-${Math.floor(performance.now() % 1000)}`
  const create = await page.request.post(`${BASE}/api/v1/projects/${PROJECT}/testruns`, {
    data: { external_ref: ref, title: OWN_RUN_TITLE },
  })
  expect(create.status(), 'the run is created through the public API').toBe(201)
  // create answers the testrun view, bare or under `data` (the seed's reading)
  const body = (await create.json()) as { data?: { id?: string }; id?: string }
  const id = (body.data ?? body)?.id
  expect(id, 'the created testrun carries its id').toBeTruthy()
  return { ref, id: id! }
}

/** The newest testruns through the public listing (`created:desc`). */
async function newestRuns(request: APIRequestContext, limit = 50): Promise<Array<{ id: string; title?: string }>> {
  const res = await request.get(`${LIST_PATH}?limit=${limit}`)
  expect(res.ok(), 'the runs listing answers').toBe(true)
  return ((await res.json()) as { data?: Array<{ id: string; title?: string }> }).data ?? []
}

/** Remove a testrun through the public API: `DELETE
 *  /projects/{p}/testruns/{id}` — the delete the sibling journeys use
 *  for their own runs (`live-merge`, `milestone-picker-keyboard-model`;
 *  `internal/server/routes_hiding.go`: hide with purge intent, 202 — the
 *  run leaves the default listing at once, the retention GC frees it
 *  later). Answers the status and never throws: a cleanup must not
 *  cover the cell's own verdict — the cell's last step is the oracle. */
async function removeRun(request: APIRequestContext, id: string): Promise<number> {
  const del = await request.delete(`${LIST_PATH}/${encodeURIComponent(id)}`)
  return del.status()
}

/** Opens the runs list with its live stream served by the stub, waits for
 *  the connect advisory's list request to be observed and finished and
 *  the list to go quiet, then creates the unannounced run, hands its id
 *  to `onRunCreated` (the cleanup owns it from here, whatever happens
 *  next) and proves the tab does not know it yet. */
async function tabConnectedAndQuiet(
  page: Page,
  stub: Stub,
  list: ReturnType<typeof trackListRequests>,
  onRunCreated: (runId: string) => void,
) {
  // the tab's events requests are answered by the stub (the URL override is
  // not observable by the page: no CORS, the store sees its own origin)
  await page.route('**/api/v1/events*', (route) =>
    route.continue({ url: route.request().url().replace(BASE, stub.origin) }),
  )
  await page.goto(`/projects/${PROJECT}/testruns`)
  await appReady(page)
  const { at: connectAt } = await Promise.race([
    stub.connected,
    new Promise<never>((_, reject) => setTimeout(() => reject(new Error('the tab never opened its live stream')), WAIT_MS)),
  ])
  // THE CONNECT TRUE-UP: the advisory fires at (re)connect and the runs
  // list answers it 1.5 s later — the request cannot start before then.
  const advisory = await list.nextStart(connectAt + COALESCE_MS)
  await finished(advisory.req)
  await list.quiet(QUIET_MS)
  const { ref, id } = await createUnannouncedRun(page)
  onRunCreated(id)
  const refLink = page.getByRole('link', { name: ref, exact: true })
  await expect(refLink, 'the unannounced run is not on the page yet').toHaveCount(0)
  return { ref, refLink, requestsSoFar: list.starts.length }
}

test.beforeAll(async ({ request }) => {
  // a kept scratch server (the recipe reuses a live one by design) may
  // still carry this cell's runs from a battery run before the cleanup
  // existed; they go first, so each cell's last step reads ITS OWN cleanup
  for (const r of await newestRuns(request)) {
    if ((r.title ?? '').includes(OWN_RUN_MARKER)) await removeRun(request, r.id)
  }
})

/** THE LAST STEP of each cell: none of its runs remains in the fifty
 *  newest. */
async function expectNoOwnRunLeft(request: APIRequestContext, where: string): Promise<void> {
  const left = (await newestRuns(request)).filter((r) => (r.title ?? '').includes(OWN_RUN_MARKER))
  expect(left, `${where}: no run titled "${OWN_RUN_MARKER}" remains in the fifty newest`).toEqual([])
}

test.afterEach(async ({ page }) => {
  // the page closes first: the held stream's client-close is the guard's
  // designed abort; then the stub lets its connection go
  await page.close()
})

test('W2: the reset frame alone makes an open tab refetch — a list request after it, and the unannounced run rendered', async ({ page, request, clean }) => {
  const stub = await startStub()
  let runId: string | null = null
  try {
    const list = trackListRequests(page)
    const { refLink, requestsSoFar } = await tabConnectedAndQuiet(page, stub, list, (id) => {
      runId = id
    })
    expect(list.starts.length, 'no list request between the quiet and the frame').toBe(requestsSoFar)

    // THEN the reset frame alone
    const frameAt = Date.now()
    stub.write(SERVER_RESET_FRAME)

    // a list request made AFTER the frame, and finished
    const afterFrame = await list.nextStart(frameAt)
    await finished(afterFrame.req)
    // and the run's row rendered (the merge lands it at the top of the
    // newest-first list: the tab is at the top, the pointer clear)
    await expect(refLink, 'the run created after the connect true-up renders after the frame').toBeVisible()
    expect(stub.ended(), 'the stub stream never ends inside the cell').toBe(false)
    await clean('after the reset frame')
  } finally {
    // the run goes on every path (its status is logged, never asserted
    // here: a cleanup must not cover the cell's own verdict); then the
    // stub lets its connection go
    if (runId) console.log(`W2: removed ${runId}: DELETE answered ${await removeRun(request, runId)}`)
    await stub.close()
  }
  await expectNoOwnRunLeft(request, 'W2 after the reset frame')
})

test('W2 control: a comment in place of the frame — no list request beyond the connect one, the run stays absent', async ({ page, request, clean }) => {
  const stub = await startStub()
  let runId: string | null = null
  try {
    const list = trackListRequests(page)
    const { refLink } = await tabConnectedAndQuiet(page, stub, list, (id) => {
      runId = id
    })

    // a comment in place of the frame, then the observation floor
    const commentAt = Date.now()
    stub.write(': ping\n\n')
    await page.waitForTimeout(CONTROL_MS)

    expect(
      list.starts.filter((s) => s.at >= commentAt),
      'no list request beyond the connect one inside the floor',
    ).toHaveLength(0)
    await expect(refLink, 'the unannounced run is still not on the page').toHaveCount(0)
    expect(stub.ended(), 'the stub stream never ends inside the cell').toBe(false)
    await clean('after the comment')
  } finally {
    if (runId) console.log(`W2: removed ${runId}: DELETE answered ${await removeRun(request, runId)}`)
    await stub.close()
  }
  await expectNoOwnRunLeft(request, 'W2 control after the comment')
})
