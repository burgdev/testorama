/**
 * Journey: the test case page tells its history once (openspec
 * simplify-testcase-page; design "Acceptance" P1, P2, P9, P12, P14, P15 and
 * "The evidence pair").
 *
 * THE `@pair` CELLS ARE THE EVIDENCE PAIR (A18, the full form): each takes
 * its shot BEFORE it asserts (the base's cell reds on the assertions: a
 * cell that asserts first leaves no picture). Under TOR_TC_PAIRS=<dir>
 * every shot is kept there and the side's manifest.json names the side
 * (TOR_TC_SIDE), the commit the server was built at (TOR_TC_COMMIT), each
 * shot's sha256 and what axe read on that screen. The same file runs twice:
 * against a server built at the change's base, then against the tip.
 *
 * THE FIXTURE is made here, in a project of its own (`casepage`), so no
 * other journey's data and no visual baseline sees it:
 *   deep     14 runs (nightly#196..#209), one a day; #205 failed then
 *            passed, #209 broke then failed (16 attempts); a defect on the
 *            latest failure and two comments, one linking to `three`
 *   three    3 runs (smoke#11..#13) on one day, the oldest failed
 *   failing  1 failing run (err-lane#1), no defect
 *   gone     1 run, then hidden: the case is left without a run
 * Uploads land within one minute, so the history is answered with each
 * run's start as its date: otherwise every label falls on one day.
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import type { APIRequestContext, Locator, Page, Route } from '@playwright/test'
import { test, expect } from './helpers'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const PROJECT = 'casepage'
const API = `/api/v1/projects/${PROJECT}`
const CASES = `/spaces/general/projects/${PROJECT}/testcases`
const RUNS = `/spaces/general/projects/${PROJECT}/testruns`
const DEEP = 'refuses an expired card and keeps the basket'
/** long, as real ones are: the header it wraps into is what the list
 *  stands under (the design's first-row numbers are read on this shape) */
const DEEP_FULL = 'com.example.checkout.regression.payments.CreditCardAuthorisationWithThreeDSecureTest.refusesAnExpiredCardAndKeepsTheBasket'
const THREE = 'login keeps the session'
const FAILING = 'payment declines an expired card'
const GONE = 'legacy export writes the header'
const LONG_MESSAGE =
  'AssertionError: expected 402, got 500 from https://payments.example.com/v2/authorise?card=expired after three attempts against the sandbox'

// ── the fixture ─────────────────────────────────────────────────────────

interface Attempt {
  name: string
  historyId: string
  fullName?: string
  status: 'passed' | 'failed' | 'broken'
  start: number
  message?: string
}

const DAY = 86_400_000
/** yesterday at noon: every run is in the past, on a day of its own */
const anchor = (): number => {
  const now = new Date()
  return new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1, 12, 0).getTime()
}

async function ok<T>(res: Awaited<ReturnType<APIRequestContext['get']>>, what: string): Promise<T> {
  expect(res.ok(), `${what}: ${res.status()}`).toBe(true)
  return (await res.json()) as T
}

/** one finished run with its results; an existing ref is left as it is */
async function upload(request: APIRequestContext, ref: string, attempts: Attempt[]): Promise<string> {
  const res = await request.post(`${API}/testruns`, { data: { external_ref: ref, title: ref } })
  const body = await ok<{ data?: { id: string }; id?: string }>(res, `create ${ref}`)
  const id = body.data?.id ?? body.id ?? ''
  if (res.status() !== 201) return id
  await ok(
    await request.post(`${API}/testruns/${id}/results`, {
      data: attempts.map((a, i) => ({
        uuid: `${ref}-${a.historyId}-${i}`,
        historyId: a.historyId,
        name: a.name,
        fullName: a.fullName ?? `shop.${a.historyId.replaceAll('-', '.')}`,
        status: a.status,
        stage: 'finished',
        start: a.start,
        stop: a.start + 1200,
        ...(a.message ? { statusDetails: { message: a.message } } : {}),
      })),
    }),
    `results of ${ref}`,
  )
  await ok(await request.post(`${API}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } }), `finish ${ref}`)
  return id
}

interface Row {
  id: string
  name: string
  caseId: string
  status: string
  isLatest: boolean
}

const resultsOf = async (request: APIRequestContext, run: string): Promise<Row[]> =>
  (await ok<{ data: Row[] }>(await request.get(`${API}/testruns/${run}/results?limit=50`), 'results')).data

interface World {
  deep: string
  three: string
  failing: string
  gone: string
  /** nightly#209 and its latest attempt of `deep` */
  run209: string
  rid209: string
  /** smoke#13 and its result of `three` */
  run13: string
  rid13: string
  /** err-lane#1 and its failing result */
  runErr: string
  ridErr: string
}

async function seed(request: APIRequestContext): Promise<World> {
  const made = await request.post('/api/v1/projects', { data: { name: PROJECT } })
  expect([200, 201, 409], `create the project: ${made.status()}`).toContain(made.status())
  const at = anchor()
  const smoke: string[] = []
  for (const [i, status] of (['failed', 'passed', 'passed'] as const).entries()) {
    smoke.push(
      await upload(request, `smoke#${11 + i}`, [
        { name: THREE, historyId: 'cp-three', status, start: at - 30 * DAY + (i - 2) * 3_600_000, ...(status === 'failed' ? { message: 'AssertionError: the session expired' } : {}) },
      ]),
    )
  }
  let run209 = ''
  for (let n = 196; n <= 209; n++) {
    const start = at - (209 - n) * DAY
    const one = (status: Attempt['status'], offset = 0, message?: string): Attempt => ({ name: DEEP, fullName: DEEP_FULL, historyId: 'cp-deep', status, start: start + offset, message })
    const attempts =
      n === 209
        ? [one('broken', 0, 'IOError: the sandbox closed the connection'), one('failed', 30_000, LONG_MESSAGE)]
        : n === 205
          ? [one('failed', 0, 'AssertionError: expected 402, got 500'), one('passed', 30_000)]
          : n === 201
            ? [one('failed', 0, 'AssertionError: the basket is empty')]
            : [one('passed')]
    run209 = await upload(request, `nightly#${n}`, attempts)
  }
  const runErr = await upload(request, 'err-lane#1', [
    { name: FAILING, historyId: 'cp-failing', status: 'failed', start: at - 2 * DAY, message: 'AssertionError: expected a decline, got an approval' },
  ])
  const runGone = await upload(request, 'gone#1', [{ name: GONE, historyId: 'cp-gone', status: 'passed', start: at - 40 * DAY }])

  const r209 = await resultsOf(request, run209)
  const latest209 = r209.find((r) => r.name === DEEP && r.isLatest)!
  const r13 = (await resultsOf(request, smoke[2]!)).find((r) => r.name === THREE)!
  const rErr = (await resultsOf(request, runErr)).find((r) => r.name === FAILING)!
  // a hidden run's results are read with the maintainer's flag
  const gone = (await ok<{ data: Row[] }>(await request.get(`${API}/testruns/${runGone}/results?limit=5&show=hidden`), 'results of gone#1')).data[0]!
  await request.post(`${API}/testruns/${runGone}/hide`, { data: { reason: 'the journey needs a case without runs' } })

  const world: World = {
    deep: latest209.caseId,
    three: r13.caseId,
    failing: rErr.caseId,
    gone: gone.caseId,
    run209,
    rid209: latest209.id,
    run13: smoke[2]!,
    rid13: r13.id,
    runErr,
    ridErr: rErr.id,
  }

  // the defect stands on the case's latest failure: the newest failed or
  // broken row of the history, the page's own pick
  const history = (await ok<{ data: { id: string; status: string }[] }>(await request.get(`${API}/testcases/${world.deep}/results?limit=100&order=created:desc`), 'history')).data
  const failure = history.find((h) => h.status === 'failed' || h.status === 'broken')!
  const links = (await ok<{ data: unknown[] }>(await request.get(`${API}/results/${failure.id}/defects`), 'links')).data
  if (!links.length) {
    const defect = await ok<{ data: { id: string } }>(await request.post(`${API}/defects`, { data: { title: 'The payment sandbox answers 500 for an expired card' } }), 'create the defect')
    await ok(await request.post(`${API}/results/${failure.id}/defects`, { data: { defectId: defect.data.id } }), 'attach the defect')
  }
  const comments = await ok<{ page?: { total?: number } }>(await request.get(`${API}/testcases/${world.deep}/comments?limit=1`), 'comments')
  if (!comments.page?.total) {
    // an absolute link onto our own route: the comment routes it in place
    for (const body of ['Fails when the sandbox is down.', `The same session breaks [the login case](${BASE}${CASES}/${world.three}).`]) {
      await ok(await request.post(`${API}/testcases/${world.deep}/comments`, { data: { body } }), 'comment')
    }
  }
  return world
}

let world: World
test.beforeAll(async ({ playwright }) => {
  const request = await playwright.request.newContext({ baseURL: BASE })
  world = await seed(request)
  await request.dispose()
})

// ── the page's reads ────────────────────────────────────────────────────

const HISTORY = new RegExp(`/api/v1/projects/${PROJECT}/testcases/[^/]+/results(\\?|$)`)

/** the history answered with each run's start as its date */
async function dated(page: Page): Promise<void> {
  await page.route(HISTORY, async (route: Route) => {
    const res = await route.fetch()
    const body = (await res.json()) as { data: { createdAt: number; startMs: number }[] }
    for (const h of body.data) h.createdAt = h.startMs
    await route.fulfill({ response: res, json: body })
  })
}

const PROJECT_READS = new RegExp(`/api/v1/projects/${PROJECT}/(testcases|mutes|results)`)
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms))

/** holds the page's reads; registered after `dated`, so it runs first */
async function held(page: Page, ms: (url: string) => number | Promise<unknown>): Promise<void> {
  await page.route(PROJECT_READS, async (route: Route) => {
    const hold = ms(route.request().url())
    await (typeof hold === 'number' ? sleep(hold) : hold)
    await route.fallback()
  })
}

async function theme(page: Page, scheme: 'light' | 'dark'): Promise<void> {
  await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
}

/** the case page, landed: its header, its history or its empty state, and a
 *  beat for the late reads (the defect links, the comment count, the glyphs) */
async function openCase(page: Page, id: string, query = ''): Promise<void> {
  await page.goto(`${CASES}/${id}${query}`)
  await expect(page.getByTestId('case-head')).toBeVisible()
  if (!query) await expect(page.locator('[data-testid="case-history"], .state-title, [data-testid="case-runs"]').first()).toBeVisible()
  await page.waitForTimeout(600)
}

const rows = (page: Page): Locator => page.locator('[data-testid="case-history"] > li')

// ── the shots ───────────────────────────────────────────────────────────

const PAIRS = process.env.TOR_TC_PAIRS ?? ''
const sha256 = (buf: Buffer): string => createHash('sha256').update(buf).digest('hex')

/** every violation axe reads on the screen, as "impact:id(nodes)" */
async function axeRead(page: Page): Promise<string[]> {
  const res = await new AxeBuilder({ page }).analyze()
  return res.violations.map((v) => `${v.impact}:${v.id}(${v.nodes.length})`)
}

interface Manifest {
  side: string
  commit: string
  base: string
  shots: { name: string; bytes: number; sha256: string; axe: string[] }[]
}

/** one shot, two copies: the test's own output and, under TOR_TC_PAIRS, the
 *  pair's directory with the side's manifest (read back and merged: a red
 *  cell restarts the worker, and the base's cells red) */
async function shot(page: Page, name: string, readAxe = true): Promise<void> {
  const bytes = await page.screenshot({ path: test.info().outputPath(`${name}.png`), animations: 'disabled' })
  const axe = readAxe ? await axeRead(page) : []
  console.log(`shot ${name}.png: sha256 ${sha256(bytes)}; axe ${axe.join(' ') || 'clean'}`)
  if (!PAIRS) return
  mkdirSync(PAIRS, { recursive: true })
  writeFileSync(join(PAIRS, `${name}.png`), bytes)
  const file = join(PAIRS, 'manifest.json')
  const manifest: Manifest = existsSync(file)
    ? (JSON.parse(readFileSync(file, 'utf8')) as Manifest)
    : { side: process.env.TOR_TC_SIDE ?? '', commit: process.env.TOR_TC_COMMIT ?? '', base: BASE, shots: [] }
  manifest.shots = [...manifest.shots.filter((s) => s.name !== name), { name, bytes: bytes.length, sha256: sha256(bytes), axe }]
  writeFileSync(file, JSON.stringify(manifest, null, 2) + '\n')
}

const SIZES = [
  { width: 1440, height: 900, firstRowAt: 500 },
  { width: 390, height: 844, firstRowAt: 670 },
]

/** the first row's top, and the rows that stand whole above the fold */
async function firstScreen(page: Page): Promise<{ top: number; whole: number }> {
  return page.evaluate(() => {
    const items = [...document.querySelectorAll('[data-testid="case-history"] > li')]
    const bar = document.querySelector('.shell-bottombar')?.getBoundingClientRect()
    const fold = bar && bar.height > 0 ? bar.top : window.innerHeight
    return { top: Math.round(items[0]?.getBoundingClientRect().top ?? -1), whole: items.filter((li) => li.getBoundingClientRect().bottom <= fold).length }
  })
}

/** the labels of the strip in `host` that are cut, as "label scroll>client" */
async function cutLabels(host: Locator): Promise<{ labels: string[]; cut: string[]; unnamed: string[] }> {
  return host.evaluate((strip) => {
    const labels: string[] = []
    const cut: string[] = []
    const unnamed: string[] = []
    for (const a of strip.querySelectorAll('[data-testid^="lrs-cell-"]')) {
      const label = a.querySelector<HTMLElement>('.label')!
      const text = label.textContent!.trim()
      labels.push(text)
      if (label.scrollWidth > label.clientWidth) cut.push(`${text} ${label.scrollWidth}>${label.clientWidth}`)
      const name = a.getAttribute('aria-label') ?? ''
      if (!name.startsWith(text) || !/\d{1,2}:\d{2}/.test(name.slice(text.length))) unnamed.push(name)
    }
    return { labels, cut, unnamed }
  })
}

// ── P1, P2: one history, on the first screen ────────────────────────────

test.describe('@pair', () => {
  for (const size of SIZES) {
    for (const scheme of ['light', 'dark'] as const) {
      test(`14 runs, one history ${size.width} ${scheme}`, async ({ page, clean }) => {
        await page.setViewportSize(size)
        await theme(page, scheme)
        await dated(page)
        await openCase(page, world.deep)
        await expect(page.getByTestId('result-defect-links-evidence')).toBeVisible()
        await shot(page, `deep-${size.width}-${scheme}`)
        const screen = await firstScreen(page)
        console.log(`deep ${size.width} ${scheme}: first row top ${screen.top}, ${screen.whole} whole rows`)

        const toggle = page.locator('[data-testid="case-run-toggle"]').first()
        if (await toggle.count()) await toggle.click()
        await shot(page, `deep-open-${size.width}-${scheme}`)

        // P1
        await expect(page.getByRole('heading', { level: 3, name: /^Runs/ })).toHaveCount(1)
        await expect(page.getByRole('heading', { level: 3, name: /^History/ })).toHaveCount(0)
        await expect(page.getByText('Runs over time')).toHaveCount(0)
        await expect(page.locator('.run-dot')).toHaveCount(0)
        const strip = (await page.getByTestId('case-lastruns').boundingBox())!
        const first = (await rows(page).first().boundingBox())!
        expect(strip.y + strip.height, 'the strip stands before the first row').toBeLessThanOrEqual(first.y)
        await expect(page.getByTestId('case-runs').getByTestId('case-history'), 'the list stands in the section').toHaveCount(1)
        // P2
        expect(screen.top, `the first row's top at ${size.width}`).toBeGreaterThan(0)
        expect(screen.top, `the first row's top at ${size.width}`).toBeLessThanOrEqual(size.firstRowAt)
        clean('the deep case')
      })
    }

    test(`3 runs ${size.width}`, async ({ page, clean }) => {
      await page.setViewportSize(size)
      await theme(page, 'light')
      await dated(page)
      await openCase(page, world.three)
      await shot(page, `three-${size.width}-light`)
      const screen = await firstScreen(page)
      console.log(`three ${size.width}: first row top ${screen.top}`)
      await expect(rows(page)).toHaveCount(3)
      await expect(page.getByTestId('case-runs')).toBeVisible()
      clean('the 3-run case')
    })

    for (const scheme of size.width === 390 ? (['light', 'dark'] as const) : (['light'] as const)) {
      test(`1 failing run ${size.width} ${scheme}`, async ({ page, clean }) => {
        await page.setViewportSize(size)
        await theme(page, scheme)
        await dated(page)
        await openCase(page, world.failing)
        await expect(page.getByTestId('result-defect-links-empty')).toBeVisible()
        await shot(page, `failing-${size.width}-${scheme}`)
        const screen = await firstScreen(page)
        console.log(`failing ${size.width} ${scheme}: first row top ${screen.top}`)
        await expect(page.getByTestId('result-defect-links-attach')).toHaveText('Attach a defect')
        await expect(page.getByTestId('result-defect-links-empty')).toHaveText('No defect linked yet.')
        await expect(page.getByTestId('case-lastruns')).toHaveCount(0)
        clean('the failing case')
      })
    }

    test(`no runs ${size.width}`, async ({ page, clean }) => {
      await page.setViewportSize(size)
      await theme(page, 'light')
      await dated(page)
      await openCase(page, world.gone)
      await shot(page, `gone-${size.width}-light`)
      await expect(page.getByText('No runs to show')).toHaveCount(1)
      await expect(page.getByTestId('case-lastruns')).toHaveCount(0)
      await expect(page.getByTestId('case-head')).not.toContainText(/p50|p95/)
      clean('the case without runs')
    })

    test(`comments ${size.width}`, async ({ page, clean }) => {
      await page.setViewportSize(size)
      await theme(page, 'light')
      await dated(page)
      await openCase(page, world.deep, '?tab=comments')
      await expect(page.getByTestId('case-comments')).toContainText('Fails when the sandbox is down.')
      await shot(page, `comments-${size.width}-light`)
      const axe = await axeRead(page)
      expect(axe.filter((v) => v.includes(':label(')), 'no `label` finding on Comments').toEqual([])
      clean('the comments tab')
    })

    test(`the result view's History and Defects tabs ${size.width}`, async ({ page, clean }) => {
      await page.setViewportSize(size)
      await theme(page, 'light')
      await dated(page)
      await page.goto(`${RUNS}/${world.run209}/report?tab=history#${world.rid209}`)
      const strip = page.getByTestId('report-lastruns')
      await expect(strip.locator('[data-testid^="lrs-cell-"]').first()).toBeVisible()
      await page.waitForTimeout(800)
      await strip.scrollIntoViewIfNeeded()
      await shot(page, `result-history-${size.width}-light`, false)
      const ten = await cutLabels(strip)
      await expect(strip.getByTestId('lrs-count')).toContainText('of 14 runs')
      await page.goto(`${RUNS}/${world.runErr}/report?tab=defects#${world.ridErr}`)
      await expect(page.getByTestId('result-defect-links-empty')).toBeVisible()
      await page.waitForTimeout(600)
      await shot(page, `result-defects-${size.width}-light`, false)
      // P10's verb, on the result's Defects tab
      await expect(page.getByTestId('result-defect-links-attach')).toHaveText('Attach a defect')
      // P9, the result view's host
      expect(ten.cut, `cut labels in ${ten.labels.join(' | ')}`).toEqual([])
      expect(ten.unnamed, 'each name starts with its label and says the time').toEqual([])
      clean('the result view')
    })
  }

  for (const scheme of ['light', 'dark'] as const) {
    test(`14 runs in the split's right pane ${scheme}`, async ({ page, clean }) => {
      await theme(page, scheme)
      await dated(page)
      await page.goto(`${CASES}?case=${world.deep}`)
      await expect(page.getByTestId('case-head')).toBeVisible()
      await expect(page.getByTestId('result-defect-links-evidence')).toBeVisible()
      await page.waitForTimeout(600)
      await shot(page, `pane-1440-${scheme}`)
      await expect(page.getByTestId('case-runs')).toBeVisible()
      await expect(page.getByTestId('case-lastruns')).toBeVisible()
      clean('the split pane')
    })
  }

  test('the first paint with the case read held, 390', async ({ page, clean }) => {
    await page.setViewportSize(SIZES[1]!)
    await theme(page, 'light')
    await dated(page)
    // the history and the mutes answer; the case's own read is still out
    await held(page, (url) => (url.includes('filter=') ? 4000 : 0))
    await page.goto(`${CASES}/${world.deep}`)
    await page.waitForTimeout(1500)
    const h1 = await page.locator('h1').allTextContents()
    await shot(page, 'first-paint-390-light', false)
    expect(h1, 'no title while the case is asked').toEqual([])
    await expect(page.getByRole('heading', { level: 1, name: DEEP })).toBeVisible()
    clean('the first paint')
  })
})

// ── P9 on the case page ─────────────────────────────────────────────────

test.describe('the strip labels (P9)', () => {
  for (const size of SIZES) {
    test(`ten days, and three runs on one day ${size.width}`, async ({ page, clean }) => {
      await page.setViewportSize(size)
      await theme(page, 'light')
      await dated(page)
      await openCase(page, world.deep)
      const days = await cutLabels(page.getByTestId('case-lastruns'))
      expect(days.cut, `cut labels in ${days.labels.join(' | ')}`).toEqual([])
      expect(days.unnamed).toEqual([])
      for (const l of days.labels) expect(l, 'a day, alone').not.toMatch(/\d:\d\d/)
      if (size.width === 1440) expect(new Set(days.labels).size, 'ten days').toBe(10)

      await openCase(page, world.three)
      const one = await cutLabels(page.getByTestId('case-lastruns'))
      expect(one.labels).toHaveLength(3)
      expect(one.cut, `cut labels in ${one.labels.join(' | ')}`).toEqual([])
      expect(one.unnamed).toEqual([])
      expect(one.labels[0], 'the first of the day reads the day').not.toMatch(/\d:\d\d/)
      expect(one.labels[1], 'the next reads the time').toMatch(/^\d{1,2}:\d\d$/)
      expect(one.labels[2]).toMatch(/^\d{1,2}:\d\d$/)
      clean('the labels')
    })
  }
})

// ── P12: the name first ─────────────────────────────────────────────────

/** every h1, header text and tab title the page ever draws */
async function record(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const seen = { h1: [] as string[], head: [] as string[], title: [] as string[] }
    ;(window as unknown as { __tc: typeof seen }).__tc = seen
    const push = (list: string[], text: string) => {
      if (text && list.at(-1) !== text) list.push(text)
    }
    new MutationObserver(() => {
      for (const h of document.querySelectorAll('h1')) push(seen.h1, h.textContent!.trim())
      const head = document.querySelector<HTMLElement>('[data-testid="case-head"]')
      if (head) push(seen.head, head.textContent ?? '')
      push(seen.title, document.title)
    }).observe(document, { subtree: true, childList: true, characterData: true })
  })
}
const recorded = (page: Page) => page.evaluate(() => (window as unknown as { __tc: { h1: string[]; head: string[]; title: string[] } }).__tc)

test.describe('the name first (P12)', () => {
  test('300 ms a read: the first title is the name, and another case in place shows nothing of the last', async ({ page, clean }) => {
    await theme(page, 'light')
    await record(page)
    await dated(page)
    let release = () => {}
    const gate = new Promise<void>((r) => (release = r))
    let answerAgain = () => {}
    const again = new Promise<void>((r) => (answerAgain = r))
    let holdThree = false
    let holdAgain = false
    await held(page, (url) => (holdAgain ? again : holdThree && url.includes(world.three) ? gate : 300))
    const order: string[] = []
    page.on('request', (r) => {
      if (r.url().includes(`${API}/testcases?`)) order.push('case asked')
    })
    page.on('requestfinished', (r) => {
      if (HISTORY.test(r.url())) order.push('history answered')
    })
    await page.goto(`${CASES}/${world.deep}?tab=comments`)
    await expect(page.getByRole('heading', { level: 1, name: DEEP })).toBeVisible()
    const first = await recorded(page)
    expect(first.h1, 'the only title ever drawn is the name').toEqual([DEEP])
    for (const t of first.title) expect(t, 'the tab title holds no full id').not.toContain(world.deep)
    for (const t of first.head) expect(t, "the header's text holds no full id").not.toContain(world.deep)
    expect(order.slice(0, 2), 'the case is asked beside the history, not after it').toEqual(['case asked', 'history answered'])

    // a case link in a comment: the route's component stays
    await expect(page.getByTestId('case-comments')).toContainText('the login case')
    holdThree = true
    await page.evaluate(() => ((window as unknown as { __inPlace: boolean }).__inPlace = true))
    await page.getByRole('link', { name: 'the login case' }).click()
    await expect(page).toHaveURL(new RegExp(world.three))
    await page.waitForTimeout(500)
    await expect(page.getByTestId('case-head'), 'no header while the next case is asked').toHaveCount(0)
    await expect(page.locator('h1')).toHaveCount(0)
    await expect(page.getByText(DEEP)).toHaveCount(0)
    expect(await page.title(), 'the tab title holds no full id').not.toContain(world.three)
    await expect(rows(page)).toHaveCount(0)
    expect(await page.evaluate(() => (window as unknown as { __inPlace?: boolean }).__inPlace), 'the move was in place: no reload').toBe(true)
    release()
    await expect(page.getByRole('heading', { level: 1, name: THREE })).toBeVisible()
    const both = await recorded(page)
    expect(both.h1).toEqual([DEEP, THREE])

    // the same case read again (a mute, answered here without a write): the
    // page stands while its reads are out
    await page.route(`**${API}/mutes`, (route) =>
      route.request().method() === 'POST' ? route.fulfill({ status: 201, json: { data: {} } }) : route.fallback(),
    )
    await page.getByTestId('case-actions').click()
    await page.getByTestId('case-mute-open').click()
    await page.getByTestId('mute-reason').fill('a second read')
    holdAgain = true
    const reread = page.waitForRequest((r) => r.url().includes(`${API}/testcases?`))
    await page.getByTestId('mute-reason').press('Enter')
    await reread
    await page.waitForTimeout(300)
    await expect(page.getByTestId('case-head'), 'the header stays over a second read').toHaveCount(1)
    await expect(page.getByRole('heading', { level: 1, name: THREE })).toBeVisible()
    await expect(rows(page)).toHaveCount(3)
    const answered = page.waitForResponse((r) => HISTORY.test(r.url()))
    answerAgain()
    await answered
    // the routes still fetching are let go quietly as the page closes
    await page.unrouteAll({ behavior: 'ignoreErrors' })
    clean('the name first')
  })
})

// ── P14: the rows under a finger ────────────────────────────────────────

/** the height over which a tap at the target's middle lands on it */
async function hitHeight(target: Locator): Promise<number> {
  return target.evaluate((el) => {
    el.scrollIntoView({ block: 'center' })
    const r = el.getBoundingClientRect()
    const x = r.left + r.width / 2
    const mid = r.top + r.height / 2
    const own = (y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    if (!own(mid)) return 0
    let up = mid
    let down = mid
    while (own(up - 0.25) && mid - up < 60) up -= 0.25
    while (own(down + 0.25) && down - mid < 60) down += 0.25
    return down - up
  })
}

test.describe('the rows under a finger (P14)', () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })

  test('44 px for every link, toggle and attach verb, and the run name whole', async ({ page, clean }) => {
    await theme(page, 'light')
    await dated(page)
    await openCase(page, world.deep)
    expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches)).toBe(true)
    const toggle = page.locator('[data-testid="case-run-toggle"]')
    if (await toggle.count()) await toggle.first().click()
    const targets = page.locator(
      '[data-testid="case-history"] .ttestrun, [data-testid="case-history"] [data-testid="case-run-toggle"], [data-testid="result-defect-links-attach"]',
    )
    const short: string[] = []
    for (const t of await targets.all()) {
      const h = await hitHeight(t)
      if (h < 43.5) short.push(`${(await t.textContent())!.trim()}: ${h}`)
    }
    expect(short, 'every target answers over 44 px').toEqual([])
    // 14 run links, 1 attempt link, 2 toggles, the verb
    await expect(targets).toHaveCount(18)
    await expect(page.locator('[data-testid="case-history"] > li.sub')).toHaveCount(1)

    const name = page.locator('[data-testid="case-history"] > li').first().locator('.tname')
    await expect(name).toHaveText('nightly#209')
    const cut = await name.evaluate((el) => el.scrollWidth - el.clientWidth)
    expect(cut, 'nightly#209 is whole').toBeLessThanOrEqual(0)
    const message = page.locator('[data-testid="case-history"] > li').first().locator('.tmsg')
    await expect(message).toContainText('AssertionError')
    // a failed run that passed on retry reads whole beside its toggle too
    const flake = page.locator('[data-testid="case-history"] .tname', { hasText: 'nightly#205' })
    expect(await flake.evaluate((el) => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(0)
    expect(await page.evaluate(() => document.documentElement.scrollWidth), 'the page stays inside').toBeLessThanOrEqual(390)
    clean('under a finger')
  })
})

// ── P15: the file input ─────────────────────────────────────────────────

test.describe('the file input (P15)', () => {
  for (const scheme of ['light', 'dark'] as const) {
    test(`named, out of the Tab order, and only where Attach stands ${scheme}`, async ({ page, clean }) => {
      await theme(page, scheme)
      await openCase(page, world.deep, '?tab=comments')
      const attach = page.getByTestId('comment-composer-attach')
      await expect(attach).toBeVisible()
      expect((await axeRead(page)).filter((v) => v.includes(':label('))).toEqual([])
      const input = page.getByTestId('comment-composer').locator('input[type="file"]')
      await expect(input).toHaveAttribute('aria-label', 'Attach files')
      await attach.focus()
      await page.keyboard.press('Tab')
      const focused = await page.evaluate(() => {
        const a = document.activeElement as HTMLElement
        return `${a.tagName.toLowerCase()}[type=${a.getAttribute('type') ?? ''}] ${a.textContent?.trim() ?? ''}`
      })
      console.log(`after Attach, Tab lands on ${focused}`)
      expect(focused).not.toContain('[type=file]')
      const chooser = page.waitForEvent('filechooser')
      await attach.click()
      await chooser

      await openCase(page, world.deep, '?tab=metadata')
      await page.getByTestId('case-description-edit').click()
      await expect(page.getByTestId('case-description-editor')).toBeVisible()
      await expect(page.getByTestId('case-description-editor').locator('input[type="file"]')).toHaveCount(0)
      expect((await axeRead(page)).filter((v) => v.includes(':label('))).toEqual([])
      clean('the file input')
    })
  }
})
