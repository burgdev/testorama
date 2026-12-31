/**
 * Journeys: a run's latest attempt by ONE rule (openspec
 * fix-late-answers-and-order, lot 3: item 1, the readers).
 *
 * The case page and the report's History tab under a history read HELD and
 * answered with a run's attempts OLDER first (the order the server's old
 * default served, `created:desc, seq:asc`; a feed may answer either way): the
 * shot on arrival INSIDE the wrong order, then the assertions (the design's
 * cells). The settled screens are the same two pages under the CORRECTED wire
 * (newest first, the order lot 1 serves): there the readers by the rule and
 * the readers by the wire agree, so lot 3 moves no pixel and the shots equal
 * the base's by sum. With ATTEMPT_ORDER_SHOTS set, every shot lands there with
 * a manifest.json of ATTEMPT_ORDER_COMMIT and each sha256; unset, no file is
 * written.
 *
 * THE FIXTURE: a project of its own, `zz-attempt-order`, one run of one test
 * body retried (two attempts: the first broke on a fixture, the retry failed
 * on an assertion) and one defect made by hand on the retry alone. Idempotent
 * by external ref and by uuid: the pair's two sides read one world.
 *
 * J1: the case page under the older-first wire: the header's defect line
 * names the newer attempt's defect and its testrun, never "No defect linked
 * yet"; the links feed is asked for the newer attempt's result alone.
 * J2: the report's History tab under the older-first wire: the run's entry
 * carries the newer attempt (its status; the entry is its own run's, so its
 * representative is read off the Base glyph's testid); its earlier attempt,
 * opened in place, is the older, linking the older result.
 * J3, settled: both pages under the corrected wire, the same assertions read.
 *
 * THE TRAIN'S EVIDENCE (the code review's section 6): the readers that ride the
 * server's order alone, UNSTAGED, in a project of its own, `zz-attempt-pair`.
 * The order within a run at a server without lot 1 is the id's, and the ids
 * come from a hash of the run, the file and the occurrence: the seed takes run
 * refs until the older attempt's id sorts above the newer (the wire then lists
 * the older first). J4: the compare view's default pair (`?case=`, the view's
 * own derivation): the newest attempt is the right side, the prior one the
 * left. Red without lot 1 (the sides swap), green with it. J5: one arrival
 * shot each of the report's Transition quick filter and of a history dot's
 * deep link on the same world; presence alone.
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import type { APIRequestContext, Locator, Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'
import { POSES, axeClean, pose } from './falseFactsWorld'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const SHOTS = process.env.ATTEMPT_ORDER_SHOTS ?? ''
const COMMIT = process.env.ATTEMPT_ORDER_COMMIT ?? 'unnamed'
/** for a pair: one instant (ms) both sides read as "now", AFTER the world's
 *  creation (the nav's "new test runs" badge stamps its first visit at the
 *  client's clock: a clock before the runs would let a timing badge in) */
const CLOCK = Number(process.env.ATTEMPT_ORDER_CLOCK ?? 0)
const PROJECT = 'zz-attempt-order'
const REF = 'ao-retried#1'
const FULL = 'ff.ao.retried_total'
const DEFECT_TITLE = 'ao: the retry assertion fails'
const PAIR_PROJECT = 'zz-attempt-pair'
/** each try is a coin in four (two bodies, each a half): forty tries miss
 *  once in a hundred thousand worlds */
const PAIR_TRIES = 40

interface Attempt {
  id: string
  status: string
  startMs: number
  seq: number
}
interface World {
  run: string
  caseId: string
  older: Attempt
  newer: Attempt
  defectId: string
}
let world: World

interface PairWorld {
  /** the run before the retried one: the transition's prior, and the run the
   *  history dot is clicked from */
  prior: string
  /** the run holding both retried bodies */
  run: string
  /** a later run of the dot's body, so the retried run's dot is not the last */
  later: string
  caseId: string
  older: string
  newer: string
  dotFrom: string
  dotOlder: string
  dotNewer: string
}
let pairWorld: PairWorld

const getData = async <T>(path: string): Promise<T[]> => {
  const res = await fetch(`${BASE}${path}`)
  if (!res.ok) throw new Error(`${path}: ${res.status}`)
  return ((await res.json()) as { data?: T[] }).data ?? []
}

/** the world: the project, the run with its two attempts, the defect on the
 *  newer attempt alone; found again on a second run */
async function seed(api: APIRequestContext): Promise<void> {
  const made = await api.post('/api/v1/projects', { data: { name: PROJECT } })
  expect([201, 409], `project ${PROJECT}`).toContain(made.status())
  const runs = ((await (await api.get(`/api/v1/projects/${PROJECT}/testruns?limit=50`)).json()) as { data?: { id: string; externalRef?: string }[] }).data ?? []
  let run = runs.find((r) => r.externalRef === REF)?.id
  if (!run) {
    const res = await api.post(`/api/v1/projects/${PROJECT}/testruns`, { data: { external_ref: REF, title: REF } })
    expect(res.status(), `testrun ${REF}`).toBe(201)
    const body = (await res.json()) as { data?: { id: string }; id?: string }
    run = body.data?.id ?? body.id!
  }
  // a run found without its attempts (a seed that stopped halfway) takes them
  const listed = await getData<{ id: string }>(`/api/v1/projects/${PROJECT}/testruns/${run}/results?limit=5`)
  if (listed.length < 2) {
    const t0 = Date.now() - 3 * 60_000
    const attempt = (i: number, status: string, message: string, start: number) => ({
      uuid: `${REF}-${PROJECT}-${i}`,
      historyId: `${PROJECT}:retried_total`,
      name: 'retried_total',
      fullName: FULL,
      status,
      stage: 'finished',
      start,
      stop: start + 1200,
      statusDetails: { message },
    })
    const posted = await api.post(`/api/v1/projects/${PROJECT}/testruns/${run}/results`, {
      data: [
        attempt(1, 'broken', 'fixture error: the product page never loaded', t0 - 60_000),
        attempt(2, 'failed', 'AssertionError: 5898 != 6797', t0),
      ],
    })
    expect(posted.ok(), 'the two attempts').toBe(true)
    const done = await api.post(`/api/v1/projects/${PROJECT}/testruns/${run}/finish`, { data: { finish_reason: 'explicit' } })
    expect(done.ok(), `finish ${REF}`).toBe(true)
  }
  // the two attempts as the case's history lists them
  let rows: Array<{ id: string; caseId: string; status: string; startMs: number; seq: number }> = []
  await expect
    .poll(async () => {
      rows = await getData(`/api/v1/projects/${PROJECT}/testruns/${run}/results?limit=50`)
      return rows.length
    }, { message: 'the run lists its two attempts', timeout: 20_000 })
    .toBe(2)
  const caseId = rows[0]!.caseId
  const history = await getData<Attempt & { caseId: string }>(`/api/v1/projects/${PROJECT}/testcases/${caseId}/results?limit=100&order=created:desc`)
  expect(history.length, 'the case holds the two attempts').toBe(2)
  const byStart = [...history].sort((a, b) => a.startMs - b.startMs || a.seq - b.seq)
  const [older, newer] = byStart
  expect(older!.status, 'the older attempt broke').toBe('broken')
  expect(newer!.status, 'the retry failed').toBe('failed')
  // the wire as the server serves it TODAY (logged, never asserted: lot 1
  // turns it; lot 3's readers stand on either order)
  console.log(`attempt-order: the server's wire lists ${history[0]!.id === older.id ? 'the OLDER' : 'the NEWER'} attempt first`)
  // the defect, on the newer attempt alone
  const defects = await getData<{ id: string; title: string }>(`/api/v1/projects/${PROJECT}/defects?limit=50&state=all`)
  let defectId = defects.find((d) => d.title === DEFECT_TITLE)?.id
  if (!defectId) {
    const res = await api.post(`/api/v1/projects/${PROJECT}/defects`, { data: { title: DEFECT_TITLE, category: 'product' } })
    expect(res.status(), `defect ${DEFECT_TITLE}`).toBe(201)
    defectId = ((await res.json()) as { data: { id: string } }).data.id
  }
  const links = await getData<{ defectId: string }>(`/api/v1/projects/${PROJECT}/results/${newer!.id}/defects`)
  if (!links.some((l) => l.defectId === defectId)) {
    const res = await api.post(`/api/v1/projects/${PROJECT}/results/${newer!.id}/defects`, { data: { defectId, note: 'the retry assertion' } })
    expect(res.ok(), 'the defect attached to the retry').toBe(true)
  }
  world = { run, caseId, older: { id: older!.id, status: older!.status, startMs: older!.startMs, seq: older!.seq }, newer: { id: newer!.id, status: newer!.status, startMs: newer!.startMs, seq: newer!.seq }, defectId }
  await triageSettled(PROJECT)
}

/** the triage pipeline settles before any shot: the report's Defects tab
 *  badge counts the run's suggestions, and a badge that lands mid-run would
 *  differ between two sides by timing alone */
async function triageSettled(project: string): Promise<void> {
  let last = -1
  let steady = 0
  for (let i = 0; i < 40 && steady < 3; i++) {
    const q = (await (await fetch(`${BASE}/api/v1/projects/${project}/triage/queue?limit=1`)).json()) as { page?: { total: number } }
    const total = q.page?.total ?? 0
    steady = total === last && total > 0 ? steady + 1 : 0
    last = total
    if (steady < 3) await new Promise((r) => setTimeout(r, 1000))
  }
  console.log(`attempt-order: ${project}'s triage queue holds ${last} suggestions (settled)`)
}

interface Body {
  name: string
  status: 'passed' | 'failed' | 'broken'
  start: number
}

/** a run of the pair world by external ref: made, filled and finished once,
 *  found afterwards (a run found without its results takes them) */
async function pairRun(api: APIRequestContext, ref: string, bodies: Body[]): Promise<string> {
  const made = await api.post(`/api/v1/projects/${PAIR_PROJECT}/testruns`, { data: { external_ref: ref, title: ref } })
  expect([200, 201], `testrun ${ref}`).toContain(made.status())
  const body = (await made.json()) as { data?: { id: string }; id?: string }
  const run = (body.data?.id ?? body.id)!
  const listed = await getData<{ id: string }>(`/api/v1/projects/${PAIR_PROJECT}/testruns/${run}/results?limit=10`)
  if (listed.length === 0) {
    const posted = await api.post(`/api/v1/projects/${PAIR_PROJECT}/testruns/${run}/results`, {
      data: bodies.map((b, i) => ({
        uuid: `${ref}-${b.name}-${i}`,
        historyId: `${PAIR_PROJECT}:${b.name}`,
        name: b.name,
        fullName: `ff.ao.${b.name}`,
        status: b.status,
        stage: 'finished',
        start: b.start,
        stop: b.start + 1200,
        ...(b.status === 'passed' ? {} : { statusDetails: { message: b.status === 'broken' ? `fixture error: ${b.name} never loaded` : `AssertionError: ${b.name} is wrong` } }),
      })),
    })
    expect(posted.ok(), `results of ${ref}`).toBe(true)
    const done = await api.post(`/api/v1/projects/${PAIR_PROJECT}/testruns/${run}/finish`, { data: { finish_reason: 'explicit' } })
    expect(done.ok(), `finish ${ref}`).toBe(true)
  }
  return run
}

type Listed = Attempt & { testrun?: { id: string } }
const caseHistory = (caseId: string) => getData<Listed>(`/api/v1/projects/${PAIR_PROJECT}/testcases/${caseId}/results?limit=100&order=created:desc`)

/** the two attempts a run holds of one case, by their start: never the wire's
 *  order, so both sides of a pair find the same ids */
async function attemptsOf(caseId: string, run: string): Promise<{ older: Listed; newer: Listed; wireFirst: string }> {
  let mine: Listed[] = []
  await expect
    .poll(async () => {
      mine = (await caseHistory(caseId)).filter((h) => h.testrun?.id === run)
      return mine.length
    }, { message: 'the run lists both attempts', timeout: 20_000 })
    .toBe(2)
  const [older, newer] = [...mine].sort((a, b) => a.startMs - b.startMs || a.seq - b.seq)
  return { older: older!, newer: newer!, wireFirst: mine[0]!.id }
}

/** the unstaged world: the first try whose two retried bodies both carry an
 *  older id above the newer one */
async function seedPair(api: APIRequestContext): Promise<void> {
  const made = await api.post('/api/v1/projects', { data: { name: PAIR_PROJECT } })
  expect([201, 409], `project ${PAIR_PROJECT}`).toContain(made.status())
  const t0 = Date.now() - 10 * 60_000
  for (let n = 1; n <= PAIR_TRIES; n++) {
    const pair = `retried_pair_${n}`
    const dot = `retried_dot_${n}`
    const prior = await pairRun(api, `aop-prior#${n}`, [
      { name: pair, status: 'broken', start: t0 },
      { name: dot, status: 'passed', start: t0 + 1000 },
    ])
    const run = await pairRun(api, `aop-retried#${n}`, [
      { name: pair, status: 'broken', start: t0 + 60_000 },
      { name: pair, status: 'failed', start: t0 + 120_000 },
      { name: dot, status: 'broken', start: t0 + 61_000 },
      { name: dot, status: 'failed', start: t0 + 121_000 },
    ])
    const rows = await getData<{ id: string; caseId: string; name: string }>(`/api/v1/projects/${PAIR_PROJECT}/testruns/${run}/results?limit=10`)
    const caseId = rows.find((r) => r.name === pair)!.caseId
    const dotCase = rows.find((r) => r.name === dot)!.caseId
    const a = await attemptsOf(caseId, run)
    const b = await attemptsOf(dotCase, run)
    if (!(a.older.id > a.newer.id && b.older.id > b.newer.id)) continue
    const later = await pairRun(api, `aop-later#${n}`, [{ name: dot, status: 'passed', start: t0 + 180_000 }])
    const dotFrom = (await caseHistory(dotCase)).find((h) => h.testrun?.id === prior)!.id
    expect([a.older.status, a.newer.status], 'the older broke, the retry failed').toEqual(['broken', 'failed'])
    pairWorld = { prior, run, later, caseId, older: a.older.id, newer: a.newer.id, dotFrom, dotOlder: b.older.id, dotNewer: b.newer.id }
    const side = (wireFirst: string, older: string) => (wireFirst === older ? 'the OLDER' : 'the NEWER')
    console.log(`attempt-order: the pair world is try ${n}; the server's wire lists ${side(a.wireFirst, a.older.id)} attempt first (the dot's body: ${side(b.wireFirst, b.older.id)})`)
    await triageSettled(PAIR_PROJECT)
    return
  }
  throw new Error(`no try in ${PAIR_TRIES} put both older ids above the newer`)
}

test.beforeAll(async ({ playwright }) => {
  test.setTimeout(180_000)
  const api = await playwright.request.newContext({ baseURL: BASE })
  await seed(api)
  await seedPair(api)
  await api.dispose()
})

/** the evidence shot: nothing unless the recipe asked for one. Each lands
 * with its sha256 in the log and in the directory's manifest.json, which
 * names the commit */
async function shot(page: Page, name: string): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  // a beat for the paint the assertion would wait for (a base that is
  // wrong stays wrong; a tip that is right has settled)
  await page.waitForTimeout(700)
  const png = await page.screenshot({ path: join(SHOTS, `${name}.png`), animations: 'disabled' })
  const sha256 = createHash('sha256').update(png).digest('hex')
  console.log(`shot ${name}.png commit=${COMMIT} sha256=${sha256}`)
  const file = join(SHOTS, 'manifest.json')
  const manifest = existsSync(file)
    ? (JSON.parse(readFileSync(file, 'utf8')) as { commit: string; shots: Record<string, string> })
    : { commit: COMMIT, shots: {} as Record<string, string> }
  manifest.commit = COMMIT
  manifest.shots[`${name}.png`] = sha256
  writeFileSync(file, JSON.stringify(manifest, null, 2) + '\n')
}

/** the case's history read, held until release() and then answered with the
 * server's own rows in the stated order: older first (the old default) or
 * newest first (lot 1's). Every reader of the endpoint on the page (the
 * case page's own read, the History tab's, the strip's) is held alike, so
 * one answer lands for all of them */
async function holdHistory(page: Page, order: 'older' | 'newest') {
  const url = new RegExp(`/api/v1/projects/${PROJECT}/testcases/[^/]+/results(?:\\?.*)?$`)
  let open!: () => void
  const gate = new Promise<void>((r) => (open = r))
  let seen = 0
  await page.route(url, async (route) => {
    seen++
    await gate
    const response = await route.fetch()
    const json = (await response.json()) as { data: Array<{ startMs: number; seq: number }> }
    json.data.sort((a, b) => (order === 'older' ? a.startMs - b.startMs || a.seq - b.seq : b.startMs - a.startMs || b.seq - a.seq))
    await route.fulfill({ response, json }).catch(() => {})
  })
  return { release: open, seen: () => seen }
}

/** WCAG's contrast ratio of an element's text against the first opaque
 * background behind it (the data chose the colour: logged with the shot) */
async function ratioOf(locator: Locator): Promise<number> {
  return locator.evaluate((el) => {
    const lum = (c: string) => {
      const [r, g, b] = c.match(/\d+(\.\d+)?/g)!.slice(0, 3).map(Number)
      const f = (v: number) => (v / 255 <= 0.03928 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4)
      return 0.2126 * f(r!) + 0.7152 * f(g!) + 0.0722 * f(b!)
    }
    let node: Element | null = el
    let bg = 'rgb(255, 255, 255)'
    while (node) {
      const c = getComputedStyle(node).backgroundColor
      if (c && !/rgba\(\d+, \d+, \d+, 0(\.\d+)?\)/.test(c) && c !== 'transparent') {
        bg = c
        break
      }
      node = node.parentElement
    }
    const l1 = lum(getComputedStyle(el).color)
    const l2 = lum(bg)
    return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05)
  })
}

/** away from a page with a read still held: leaving first cancels it. A
 * route dropped while its request waits lets the request through, and its
 * answer would serve the next open from the cache */
async function leave(page: Page): Promise<void> {
  await page.goto('about:blank')
  await page.unrouteAll({ behavior: 'ignoreErrors' })
}

const casePage = () => `/projects/${PROJECT}/testcases/${world.caseId}`
const historyTab = () => `/projects/${PROJECT}/testruns/${world.run}/report?tab=history#${world.newer.id}`

/** the case page read under a history answered in `order`: the shot on
 * arrival, then the defect line's assertions */
async function casePageUnder(page: Page, order: 'older' | 'newest', tag: string, where: string) {
  const feeds: string[] = []
  page.on('request', (r) => {
    if (/\/results\/[^/]+\/defects(\?.*)?$/.test(r.url())) feeds.push(r.url())
  })
  const held = await holdHistory(page, order)
  await page.goto(casePage())
  await appReady(page)
  await expect.poll(held.seen, { message: `${where}: the history read was asked` }).toBeGreaterThan(0)
  held.release()
  const section = page.getByTestId('case-defect-links')
  await expect(section, `${where}: the defect line stands`).toBeVisible()
  await shot(page, `case-${tag}`)
  if (SHOTS) await axeClean(page, `${where}: the case page`)
  if (SHOTS) console.log(`${where}: the defect line's words ${(await ratioOf(section)).toFixed(2)}:1; the header chip ${(await ratioOf(page.locator('[data-testid="case-head"] .tor-status-chip'))).toFixed(2)}:1`)
  // J1: the defect line names the NEWER attempt's defect and its testrun,
  // never the empty sentence (the base's red falls on this line); a defect
  // attached by hand stands in the evidence list, as its chip
  await expect(section, `${where}: never "No defect linked yet" over a newer attempt's defect`).not.toContainText('No defect linked yet')
  await expect(section).toContainText('Latest failure in')
  await expect(section).toContainText(REF)
  await expect(section.getByTestId(`result-defect-links-chip-${world.defectId}`), `${where}: the newer attempt's defect`).toBeVisible()
  await expect(section, `${where}: the defect by its title`).toContainText(DEFECT_TITLE)
  // the links feed was asked for the newer attempt's result alone
  expect(feeds.filter((u) => u.includes(`/results/${world.newer.id}/defects`)).length, `${where}: the newer attempt's links were read`).toBeGreaterThan(0)
  expect(feeds.filter((u) => u.includes(`/results/${world.older.id}/defects`)), `${where}: the older attempt's links were not read`).toEqual([])
}

/** the History tab read under a history answered in `order`: the shot on
 * arrival, then the entry's assertions */
async function historyUnder(page: Page, order: 'older' | 'newest', tag: string, where: string) {
  const held = await holdHistory(page, order)
  await page.goto(historyTab())
  await appReady(page)
  await expect.poll(held.seen, { message: `${where}: the history read was asked` }).toBeGreaterThan(0)
  held.release()
  const entry = page.getByTestId(`history-run-${world.run}`)
  await expect(entry, `${where}: the run's entry stands`).toBeVisible()
  await shot(page, `history-${tag}`)
  if (SHOTS) await axeClean(page, `${where}: the History tab`)
  if (SHOTS) console.log(`${where}: the entry's status words ${(await ratioOf(entry.locator('.row-icon'))).toFixed(2)}:1`)
  // J2: the entry carries the NEWER attempt: its status, and (this run is
  // the entry's own, so the entry reads "this testrun") the Base glyph,
  // whose testid names the representative; the older's never stands there
  await expect(entry.locator('.row-icon'), `${where}: the entry's status is the newer attempt's`).toHaveAttribute('title', 'failed')
  await expect(entry.getByTestId(`history-compare-base-${world.newer.id}`), `${where}: the entry's representative is the newer attempt`).toBeVisible()
  await expect(entry.getByTestId(`history-compare-base-${world.older.id}`), `${where}: never the older attempt`).toHaveCount(0)
  // its earlier attempt, opened in place, is the OLDER, linking its own result
  await entry.getByTestId(`history-run-toggle-${world.run}`).click()
  const earlier = page.getByTestId(`history-attempt-${world.older.id}`)
  await expect(earlier, `${where}: the earlier attempt stands under the entry`).toBeVisible()
  await expect(earlier.locator('.row-icon'), `${where}: the earlier attempt is the older`).toHaveAttribute('title', 'broken')
  await expect(earlier.locator('a.row-link'), `${where}: the earlier attempt links the older result`).toHaveAttribute('href', new RegExp(`#${world.older.id}$`))
  await expect(page.getByTestId(`history-attempt-${world.newer.id}`), `${where}: the representative is not repeated`).toHaveCount(0)
}

/** the compare view's default pair, unstaged: the shot on arrival, then the
 *  two sides */
async function defaultPair(page: Page, tag: string, where: string) {
  await page.goto(`/projects/${PAIR_PROJECT}/compare?case=${pairWorld.caseId}`)
  await appReady(page)
  const left = page.locator('.cmp-cell.left')
  const right = page.locator('.cmp-cell.right')
  await expect(right, `${where}: the pair stands`).toBeVisible()
  await shot(page, `pair-${tag}`)
  if (SHOTS) await axeClean(page, `${where}: the compare view`)
  // J4: the derivation reads the newest attempt as rows[0] (the right side)
  // and, the case never having passed, the prior one as rows[1] (the left)
  await expect(right, `${where}: the right side is the newest attempt`).toContainText('failed')
  await expect(left, `${where}: the left side is the prior attempt`).toContainText('broken')
}

/** the two other readers of the wire's order, on the same world: arrival
 *  shots, presence alone; what each settled on is logged, never asserted */
async function otherReaders(page: Page) {
  await page.goto(`/projects/${PAIR_PROJECT}/testruns/${pairWorld.run}/report`)
  await appReady(page)
  // the derivation reads one history per case, and the run holds two cases
  // (never "network idle": the report's live stream stays open)
  let answered = 0
  page.on('requestfinished', (r) => {
    if (/\/testcases\/[^/]+\/results\?/.test(r.url())) answered++
  })
  await page.getByTestId('quick-transition').click()
  await page.getByTestId('transition-regressed').click()
  await expect.poll(() => answered, { message: 'both histories answered' }).toBeGreaterThanOrEqual(2)
  await expect(page.getByText('Deriving transitions'), 'the derivation ended').toHaveCount(0)
  await expect(page.getByTestId('quick-transition'), 'the Transition filter stands').toBeVisible()
  await shot(page, 'transition-arrival-1440-light')
  console.log(`J5: under "regressed" the list is ${(await page.getByTestId('flat-empty').isVisible()) ? 'empty ("No results match")' : 'filled'}`)

  await page.goto(`/projects/${PAIR_PROJECT}/testruns/${pairWorld.prior}/report#${pairWorld.dotFrom}`)
  await appReady(page)
  const dot = page.locator(`.info-history-item[aria-label*="${pairWorld.run}"]`)
  await expect(dot, 'the retried run\'s history dot stands').toBeVisible()
  await dot.click()
  await page.waitForURL((u) => u.pathname.includes(pairWorld.run))
  await expect(page.getByTestId('composed-result-detail'), 'the dot\'s result stands').toContainText('ff.ao.retried_dot_')
  await expect(page.locator('[data-testid^="info-status-"]'), 'its document landed').toBeVisible()
  await shot(page, 'dot-arrival-1440-light')
  const opened = decodeURIComponent(new URL(page.url()).hash.slice(1))
  console.log(`J5: the dot opened ${opened === pairWorld.dotOlder ? 'the OLDER attempt' : opened === pairWorld.dotNewer ? 'the NEWER attempt' : opened}`)
}

for (const p of POSES) {
  test.describe(`lot 3 at ${p.tag}`, () => {
    test.use({ viewport: p.size })
    test.beforeEach(async ({ page }) => {
      await pose(page, p)
      if (CLOCK) await page.clock.setFixedTime(CLOCK)
    })

    test('J1: the case page under a history answered older first: the defect line names the newer attempt, never "No defect linked yet"', async ({ page, clean }) => {
      await casePageUnder(page, 'older', `arrival-${p.tag}`, `J1 ${p.tag}`)
      await leave(page)
      clean(`J1 ${p.tag}`)
    })

    test('J2: the History tab under a history answered older first: the entry carries the newer attempt, its earlier attempt the older', async ({ page, clean }) => {
      await historyUnder(page, 'older', `arrival-${p.tag}`, `J2 ${p.tag}`)
      await leave(page)
      clean(`J2 ${p.tag}`)
    })

    test('J3, settled: both pages under the corrected wire (newest first) read the same', async ({ page, clean }) => {
      await casePageUnder(page, 'newest', `settled-${p.tag}`, `J3 case ${p.tag}`)
      await leave(page)
      await historyUnder(page, 'newest', `settled-${p.tag}`, `J3 history ${p.tag}`)
      await leave(page)
      clean(`J3 ${p.tag}`)
    })

    test('J4: the compare view\'s default pair on a retried test, unstaged: the newest attempt against the prior one', async ({ page, clean }) => {
      await defaultPair(page, `arrival-${p.tag}`, `J4 ${p.tag}`)
      clean(`J4 ${p.tag}`)
    })

    if (p.tag === '1440-light') {
      test('J5: the Transition quick filter and a history dot on the same world: one arrival shot each', async ({ page, clean }) => {
        await otherReaders(page)
        clean(`J5 ${p.tag}`)
      })
    }
  })
}
