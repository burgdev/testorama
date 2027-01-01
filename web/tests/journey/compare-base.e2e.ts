/**
 * Journeys: "Set as base" in the defect compare walks anew (openspec
 * fix-late-answers-and-order, lot 6: item 7).
 *
 * The defect compare with the NEW walk HELD: the shot on arrival inside the
 * condition (picking a base closes its menu), before the assertions; then the
 * answer. The settled screen (the first open, no base in the address) moves no
 * pixel. With COMPARE_BASE_SHOTS set, every shot lands there with a
 * manifest.json of COMPARE_BASE_COMMIT and each sha256 (the build stamp in the
 * nav masked: it names each side's commit), and axe reads each; unset, no file
 * is written.
 *
 * THE FIXTURE: a project of its own, `zz-compare-base`: one test failing with
 * one message in three runs, its suggestion confirmed into a defect with three
 * matching occurrences. Idempotent by external ref: the pair's two sides read
 * one world.
 *
 * J1, settled: the defect compare as it opens: the oldest occurrence is the
 * base.
 * J2: the newest occurrence set as base, its walk held: the rail loads with no
 * row of the former base, the base trigger and its menu name no base, the menu
 * lists no run of the former walk; the answer lands the new base.
 *
 * THE SECOND FIXTURE: `zz-compare-base-pages`: 52 tests failing with one
 * message (two pages of the walk, 50 cases each): the last by name alone in the
 * first run, so the oldest occurrence, the default base, is on page 2 (openspec
 * fix-ci-red-shards-2); the other 51 in the second; a later run in which the
 * first of them passed.
 *
 * J3: the base picked from page 2, the new walk's page 2 held: the pair stands
 * from what the view has read, its documents asked under their own run, and the
 * base menu lists every base it has read, each once, in date order, the new one
 * marked (openspec fix-reader-visible-defects, C5). Its
 * shots are taken with a page of the walk still out, the state that shows
 * the rail's own two axe findings (RAIL_OWN_AXE, below): they name those
 * and assert every other finding absent.
 * J4: the passed run as target: Swap is disabled and says why.
 * J5: page 2 held from the open: the default base is on no page read, its run
 * is read from the defect's occurrences and the pair stands (openspec
 * fix-ci-red-shards-2).
 *
 * THE BASE MENU AND THE HEAD (openspec fix-touch-rest, lot 2), each shot
 * before it asserts, in both themes when shots are kept:
 * C4 C5: the menu of the 52-run defect, opened for the default base and for a
 * base from page 2, a mouse and a finger at 320, 390, 820 and 1440: its card
 * inside the screen and the page no wider, the base's entry inside the list,
 * nothing else moved.
 * C7: the head in the three modes, both states of the rail, over a THIRD
 * FIXTURE `zz-compare-base-heads` (one test in two parameter variants, failing
 * in three runs, confirmed into one defect): from 1024 up "Side by side" ends
 * inside the pane, the verbs on one line, the base's id whole.
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import type { APIRequestContext, Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import { test, expect, appReady } from './helpers'
import { POSES, axeClean, mkRun, pose } from './falseFactsWorld'
import { collapsedRail } from './touchFloors'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const SHOTS = process.env.COMPARE_BASE_SHOTS ?? ''
const COMMIT = process.env.COMPARE_BASE_COMMIT ?? 'unnamed'
/** for a pair: one instant (ms) both sides read as "now", after the world's
 *  creation */
const CLOCK = Number(process.env.COMPARE_BASE_CLOCK ?? 0)
const PROJECT = 'zz-compare-base'
const RUNS = 3

interface Row {
  rid: string
  testrunId: string
  at: number
  match: boolean
}
interface World {
  defect: string
  /** the matching rows, oldest first */
  rows: Row[]
}
let world: World

const PAGES = 'zz-compare-base-pages'
const CASES = 52
interface PagedRow extends Row {
  status: string
  caseName: string
}
interface Paged {
  defect: string
  /** an occurrence the walk's first page does not hold */
  later: PagedRow
  /** the linked test's passing run */
  passed: PagedRow
}
let paged: Paged

async function seedPages(api: APIRequestContext): Promise<void> {
  const made = await api.post('/api/v1/projects', { data: { name: PAGES } })
  expect([201, 409], `project ${PAGES}`).toContain(made.status())
  const path = `/api/v1/projects/${PAGES}`
  const start = Date.UTC(2026, 11, 21)
  const result = (n: number, status: 'failed' | 'passed', at: number) => {
    const tag = String(n).padStart(2, '0')
    return {
      name: `order ${tag}`, fullName: `shop.order${tag}`, historyId: `h-compare-pages-${tag}`, status, start: at,
      ...(status === 'failed' ? { message: 'ConnectionError: the order service refused' } : {}),
    }
  }
  // the LAST test by name fails first, alone: its occurrence is the defect's
  // oldest, so the default base sits on page 2 of the walk in every world
  // (one run's occurrences share their instant, and which of them is the
  // oldest is then the draw of their ids)
  await mkRun(api, PAGES, `${PAGES}#1`, { results: [result(CASES - 1, 'failed', start)], finish: true })
  const get = async <T>(url: string) => (await (await api.get(url)).json()) as T
  let defect = (await get<{ data?: { id: string }[] }>(`${path}/defects?limit=1&state=open`)).data?.[0]?.id
  if (!defect) {
    let suggestion = ''
    await expect
      .poll(async () => {
        suggestion = (await get<{ data?: { id: string }[] }>(`${path}/triage/queue?limit=1`)).data?.[0]?.id ?? ''
        return suggestion
      }, { message: 'the failures are suggested', timeout: 20_000 })
      .not.toBe('')
    const confirmed = await api.post(`${path}/triage/queue/${suggestion}/confirm`, { data: {} })
    expect(confirmed.ok(), 'the suggestion is confirmed').toBe(true)
    defect = ((await confirmed.json()) as { data: { defectId: string } }).data.defectId
  }
  await mkRun(api, PAGES, `${PAGES}#2`, {
    results: Array.from({ length: CASES - 1 }, (_, n) => result(n, 'failed', start + 60_000 + n * 1000)),
    finish: true,
  })
  await mkRun(api, PAGES, `${PAGES}#3`, { results: [result(0, 'passed', start + 3_600_000)], finish: true })
  interface Walk { data?: { caseName: string; runs: PagedRow[] }[]; base?: { rid: string }; links?: { next?: string } }
  const rowsOf = (w: Walk) => (w.data ?? []).flatMap((g) => g.runs.map((r) => ({ ...r, caseName: g.caseName })))
  let first: PagedRow[] = []
  let second: PagedRow[] = []
  let oldest = ''
  await expect
    .poll(async () => {
      const one = await get<Walk>(`${path}/defects/${defect}/case-runs?limit=50`)
      first = rowsOf(one)
      oldest = one.base?.rid ?? ''
      second = one.links?.next ? rowsOf(await get<Walk>(one.links.next)) : []
      return [...first, ...second].filter((r) => r.match).length
    }, { message: 'every failure is an occurrence', timeout: 30_000 })
    .toBe(CASES)
  expect(second.map((r) => r.rid), 'the default base is on page 2').toContain(oldest)
  paged = {
    defect: defect!,
    later: second.find((r) => r.match && r.rid !== oldest)!,
    passed: [...first, ...second].find((r) => r.status === 'passed')!,
  }
}

async function seed(api: APIRequestContext): Promise<void> {
  const made = await api.post('/api/v1/projects', { data: { name: PROJECT } })
  expect([201, 409], `project ${PROJECT}`).toContain(made.status())
  const path = `/api/v1/projects/${PROJECT}`
  const start = Date.UTC(2026, 11, 20)
  for (let n = 1; n <= RUNS; n++) {
    await mkRun(api, PROJECT, `${PROJECT}#${n}`, {
      results: [{ name: 'checkout', fullName: 'shop.checkout', historyId: 'h-compare-base', status: 'failed', start: start + n * 1000, message: 'TimeoutError: checkout did not settle' }],
      finish: true,
    })
  }
  const get = async <T>(url: string) => (await (await api.get(url)).json()) as T
  const open = async () => (await get<{ data?: { id: string }[] }>(`${path}/defects?limit=1&state=open`)).data?.[0]?.id
  let defect = await open()
  if (!defect) {
    let suggestion = ''
    await expect
      .poll(async () => {
        suggestion = (await get<{ data?: { id: string }[] }>(`${path}/triage/queue?limit=1`)).data?.[0]?.id ?? ''
        return suggestion
      }, { message: 'the failure is suggested', timeout: 20_000 })
      .not.toBe('')
    const confirmed = await api.post(`${path}/triage/queue/${suggestion}/confirm`, { data: {} })
    expect(confirmed.ok(), 'the suggestion is confirmed').toBe(true)
    defect = ((await confirmed.json()) as { data: { defectId: string } }).data.defectId
  }
  let rows: Row[] = []
  await expect
    .poll(async () => {
      const walk = await get<{ data?: { runs: Row[] }[] }>(`${path}/defects/${defect}/case-runs`)
      rows = (walk.data ?? []).flatMap((g) => g.runs).filter((r) => r.match)
      return rows.length
    }, { message: 'every run is an occurrence', timeout: 20_000 })
    .toBe(RUNS)
  world = { defect, rows: rows.sort((a, b) => a.at - b.at) }
}

const HEAD = 'zz-compare-base-heads'
interface Head {
  defect: string
  run: string
  result: string
}
let head: Head

async function seedHead(api: APIRequestContext): Promise<void> {
  const made = await api.post('/api/v1/projects', { data: { name: HEAD } })
  expect([201, 409], `project ${HEAD}`).toContain(made.status())
  const path = `/api/v1/projects/${HEAD}`
  const start = Date.UTC(2026, 11, 22)
  let run = ''
  for (let n = 1; n <= RUNS; n++) {
    const ref = `${HEAD}#${n}`
    // the title's ` #n` is the trigger's run tail: the head's widest ordinary value
    const res = await api.post(`${path}/testruns`, { data: { external_ref: ref, title: `nightly checkout #${n}` } })
    expect(res.ok(), `testrun ${ref}`).toBe(true)
    const body = (await res.json()) as { data?: { id: string }; id?: string }
    run = (body.data?.id ?? body.id)!
    if (res.status() !== 201) continue
    const posted = await api.post(`${path}/testruns/${run}/results`, {
      data: ['chrome', 'firefox'].map((browser, i) => ({
        uuid: `${ref}-${browser}`, historyId: `h-compare-head-${browser}`, name: 'pays by card', fullName: 'shop.pays',
        status: 'failed', stage: 'finished', start: start + n * 60_000 + i * 1000, stop: start + n * 60_000 + i * 1000 + 400,
        parameters: [{ name: 'browser', value: browser }],
        statusDetails: { message: 'PaymentError: the card was not charged' },
      })),
    })
    expect(posted.ok(), `results of ${ref}`).toBe(true)
    const done = await api.post(`${path}/testruns/${run}/finish`, { data: { finish_reason: 'explicit' } })
    expect(done.ok(), `finish ${ref}`).toBe(true)
  }
  const get = async <T>(url: string) => (await (await api.get(url)).json()) as T
  let defect = (await get<{ data?: { id: string }[] }>(`${path}/defects?limit=1&state=open`)).data?.[0]?.id
  if (!defect) {
    let suggestion = ''
    await expect
      .poll(async () => {
        suggestion = (await get<{ data?: { id: string }[] }>(`${path}/triage/queue?limit=1`)).data?.[0]?.id ?? ''
        return suggestion
      }, { message: 'the failures are suggested', timeout: 20_000 })
      .not.toBe('')
    const confirmed = await api.post(`${path}/triage/queue/${suggestion}/confirm`, { data: {} })
    expect(confirmed.ok(), 'the suggestion is confirmed').toBe(true)
    defect = ((await confirmed.json()) as { data: { defectId: string } }).data.defectId
  }
  const results = (await get<{ data: { id: string }[] }>(`${path}/testruns/${run}/results?limit=10`)).data
  await expect
    .poll(async () => (await get<{ data?: unknown[] }>(`${path}/defects?result=${results[0]!.id}&limit=5`)).data?.length ?? 0, { message: 'the result has its defect', timeout: 20_000 })
    .toBe(1)
  head = { defect: defect!, run, result: results[0]!.id }
}

test.beforeAll(async ({ playwright }) => {
  test.setTimeout(120_000)
  const api = await playwright.request.newContext({ baseURL: BASE })
  await seed(api)
  await seedPages(api)
  await seedHead(api)
  await api.dispose()
})

/** the rail's own two axe findings, older than this lot and outside its zone
 *  (`CaseRunGroups.vue`): whenever a walk has another page its pager row is a
 *  direct child of the `role="tree"` element (`aria-required-children`,
 *  critical), and the selected row's "changed" tag fails contrast in the light
 *  poses. Read on the base build with a page held (the lane's probe), so the
 *  held walk's shots and the paged arrival (the contrast one stands with
 *  both pages in) NAME them, by rule and node, and assert every other
 *  finding absent; every other shot reads axe whole. The queue holds their
 *  cures; prune this the day they land */
const RAIL_OWN_AXE = new Set([
  'aria-required-children: .crg',
  'color-contrast: .selected > .crg-changed[data-testid="crg-changed-tag"]',
])

/** the evidence shot with its axe read: nothing unless the recipe asked for
 *  one. Each lands with its sha256 in the log and in the directory's
 *  manifest.json, which names the commit. `railOwn`: the shot is taken with
 *  a page of the walk out, the state that shows the rail's own two */
async function shot(page: Page, name: string, railOwn = false): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  // a beat for the paint the assertion would wait for (a base that is
  // wrong stays wrong; a tip that is right has settled)
  await page.waitForTimeout(700)
  const png = await page.screenshot({
    path: join(SHOTS, `${name}.png`),
    animations: 'disabled',
    mask: [page.getByTestId('nav-info-text')],
  })
  const sha256 = createHash('sha256').update(png).digest('hex')
  console.log(`shot ${name}.png commit=${COMMIT} sha256=${sha256}`)
  const file = join(SHOTS, 'manifest.json')
  const manifest = existsSync(file)
    ? (JSON.parse(readFileSync(file, 'utf8')) as { commit: string; shots: Record<string, string> })
    : { commit: COMMIT, shots: {} as Record<string, string> }
  manifest.commit = COMMIT
  manifest.shots[`${name}.png`] = sha256
  writeFileSync(file, JSON.stringify(manifest, null, 2) + '\n')
  // soft: a side of a pair takes every shot before it reds
  if (!railOwn) {
    await axeClean(page, name).catch((e: Error) => expect.soft(e.message, `${name}: axe`).toBe(''))
    return
  }
  const read = await new AxeBuilder({ page }).analyze()
  const lines = read.violations
    .filter((v) => v.impact === 'serious' || v.impact === 'critical')
    .flatMap((v) => v.nodes.map((n) => `${v.id}: ${n.target.join(' ').replace(/\[data-v-[^\]]*\]/g, '')}`))
  const own = lines.filter((line) => RAIL_OWN_AXE.has(line))
  console.log(`axe ${name}: the rail's own ${JSON.stringify(own)}`)
  expect(lines.filter((line) => !RAIL_OWN_AXE.has(line)), `${name}: axe`).toEqual([])
}

/** J2 past its arrival: soft, so that a side of a pair takes every shot
 *  before it reds */
const soft = expect.configure({ soft: true, timeout: 4_000 })

const shortRun = (id: string) => `RUN-${id.slice(-7).toUpperCase()}`

/** the base menu's entries, top to bottom (the menu open) */
const baseEntries = (page: Page) =>
  page.locator('.cmv-basemenu button').evaluateAll((els) => els.map((e) => e.getAttribute('data-testid') ?? ''))

/** the defect compare as it opens, its pair drawn */
async function openCompare(page: Page): Promise<void> {
  await page.goto(`/projects/${PROJECT}/compare/defect?defect=${world.defect}`)
  await appReady(page)
  await expect(page.getByTestId(`crg-run-${world.rows[1]!.rid}`)).toBeVisible()
  await expect(page.getByTestId('cmp-base-trigger')).toContainText(shortRun(world.rows[0]!.testrunId))
  // the default target's two documents have answered
  await expect(page).toHaveURL(new RegExp(`#${world.rows[1]!.rid}$`))
  await expect(page.getByTestId('pair-diff-pane')).toContainText('TimeoutError')
}

/** the walk of a NAMED base, held until release() */
async function holdNewWalk(page: Page) {
  let release!: () => void
  const gate = new Promise<void>((r) => (release = r))
  let seen = 0
  await page.route(
    (url) => url.pathname.endsWith('/case-runs') && url.searchParams.has('base'),
    async (route) => {
      seen++
      await gate
      await route.continue().catch(() => {})
    },
  )
  return { release, seen: () => seen }
}

/** the paged defect's compare, both pages in (Only matches walks on by itself) */
async function openPaged(page: Page, arrival = ''): Promise<void> {
  await page.goto(`/projects/${PAGES}/compare/defect?defect=${paged.defect}`)
  await appReady(page)
  await expect(page.getByTestId('crg-chip-matches')).toContainText(String(CASES))
  await expect(page.getByTestId('crg-more-row')).toHaveCount(0)
  // the arrival shot, inside the condition, before any assertion of the pair
  if (arrival) await shot(page, arrival, true)
  await expect(page.getByTestId('pair-diff-pane')).toContainText('ConnectionError')
}

for (const p of POSES) {
  test.describe(`lot 6 at ${p.tag}`, () => {
    test.use({ viewport: p.size })
    test.beforeEach(async ({ page }) => {
      await pose(page, p)
      if (CLOCK) await page.clock.setFixedTime(CLOCK)
    })

    test('J1, settled: the defect compare opens over its oldest occurrence', async ({ page, clean }) => {
      await openCompare(page)
      await shot(page, `settled-${p.tag}`)
      clean(`J1 ${p.tag}`)
    })

    test('J2: Set as base with the new walk held: no former row, no base named; the answer lands the new base', async ({ page, clean }) => {
      test.setTimeout(90_000)
      const where = `J2 ${p.tag}`
      const target = world.rows[RUNS - 1]!
      await openCompare(page)
      const held = await holdNewWalk(page)
      const trigger = page.getByTestId('cmp-base-trigger')
      await trigger.click()
      await page.getByTestId(`cmp-base-${target.rid}`).click()
      await expect(page, `${where}: the address names the new base`).toHaveURL(new RegExp(`base=${target.rid}`))
      await expect(page.getByTestId('cmp-base-menu')).toBeHidden()
      // the arrival shot, inside the condition, before any assertion of it
      await shot(page, `arrival-${p.tag}`)

      await soft.poll(held.seen, { message: `${where}: the new base asks a new walk` }).toBe(1)
      await soft(page.getByTestId('dcv-loading'), `${where}: the rail waits`).toBeVisible()
      await soft(page.locator('[data-testid^="crg-run-"]'), `${where}: no row of the former base`).toHaveCount(0)
      await soft(trigger.locator('.bt-value'), `${where}: the trigger names no base`).toHaveText('')
      await soft(trigger.locator('.bt-meta'), `${where}: nor a default`).toHaveCount(0)
      await trigger.click()
      await soft(page.getByTestId('cmp-base-oldest'), `${where}: the menu marks none`).not.toHaveClass(/\bon\b/)
      await soft(page.locator('.cmv-basemenu button'), `${where}: and lists no run of the former walk`).toHaveCount(1)
      await shot(page, `arrival-menu-${p.tag}`)
      await page.keyboard.press('Escape')
      await soft(page.getByTestId('cmp-base-menu')).toBeHidden()

      held.release()
      await soft(page.getByTestId('dcv-loading')).toHaveCount(0)
      await soft(page.getByTestId(`crg-run-${target.rid}`).getByTestId('crg-base-mark'), `${where}: the new base is marked`).toBeVisible()
      await soft(trigger.locator('.bt-value')).toHaveText(shortRun(target.testrunId))
      await soft(page.getByTestId('pair-diff-pane'), `${where}: the pair stands`).toContainText('TimeoutError')
      await shot(page, `answered-${p.tag}`)
      clean(where)
    })

    test('J3: a base picked from page 2: the pair stands before the new walk reads its row again', async ({ page, clean }) => {
      test.setTimeout(90_000)
      const where = `J3 ${p.tag}`
      const later = paged.later
      const asked: string[] = []
      page.on('request', (r) => {
        const path = new URL(r.url()).pathname
        if (path.endsWith('/document')) asked.push(path)
      })
      await openPaged(page, `arrival-paged-${p.tag}`)
      let release!: () => void
      const gate = new Promise<void>((r) => (release = r))
      let held = 0
      await page.route(
        (url) => url.pathname.endsWith('/case-runs') && url.searchParams.has('cursor') && url.searchParams.get('base') === later.rid,
        async (route) => {
          held++
          await gate
          await route.continue().catch(() => {})
        },
      )
      const trigger = page.getByTestId('cmp-base-trigger')
      await trigger.click()
      // the menu at rest, both pages in: Oldest, then every occurrence by date
      const atRest = await baseEntries(page)
      expect(atRest.length, `${where}: the whole walk is listed at rest`).toBe(CASES + 1)
      const at = atRest.indexOf(`cmp-base-${later.rid}`)
      expect(at, `${where}: the later base is one of them`).toBeGreaterThan(0)
      await page.getByTestId(`cmp-base-${later.rid}`).click()
      await expect(page, `${where}: the address names the new base`).toHaveURL(new RegExp(`base=${later.rid}`))
      await expect(page.getByTestId('cmp-base-menu')).toBeHidden()
      await soft.poll(() => held, { message: `${where}: the new walk asks its own page 2` }).toBe(1)
      await soft(page.getByTestId('pair-diff-pane'), `${where}: the pair stands`).toContainText('ConnectionError')
      await page.getByTestId('pair-header').scrollIntoViewIfNeeded().catch(() => {})
      await shot(page, `later-base-${p.tag}`, true)

      await soft(page.getByTestId('cmp-pair-error'), `${where}: no failed side`).toHaveCount(0)
      await soft(trigger.locator('.bt-value'), `${where}: the trigger names its run`).toHaveText(shortRun(later.testrunId))
      await soft(page.getByTestId('pair-header').locator('[title^="Base:"]'), `${where}: its status`).toHaveAttribute('title', 'Base: failed')
      await soft(page.locator('.cmv-pairline-chip.muted').first(), `${where}: its test`).toHaveText(later.caseName)
      expect.soft(asked.filter((a) => a.includes('/testruns//')), `${where}: no document under no run`).toEqual([])
      await trigger.click()
      // both sides of a pair scroll to the later base's place: the nearest
      // entry by date that this menu does list
      const now = new Set(await baseEntries(page))
      const beside = [...atRest.slice(at + 1), ...atRest.slice(0, at).reverse()].find((id) => now.has(id))!
      await page.getByTestId(beside).evaluate((el) => el.scrollIntoView({ block: 'center' }))
      await shot(page, `later-base-menu-${p.tag}`, true)
      await soft.poll(() => baseEntries(page), { message: `${where}: the menu lists every base read, each once, by date` }).toEqual(atRest)
      await soft(page.getByTestId(`cmp-base-${later.rid}`), `${where}: the new base is marked`).toHaveClass(/\bon\b/)
      await soft(page.locator('.cmv-basemenu button.on'), `${where}: and it alone`).toHaveCount(1)
      release()
      // the held page lands: its rows are not listed a second time
      await soft(page.getByTestId('crg-more-row')).toHaveCount(0)
      await soft.poll(() => baseEntries(page), { message: `${where}: with page 2 in` }).toEqual(atRest)
      await page.keyboard.press('Escape')
      await soft(page.getByTestId('cmp-base-menu')).toBeHidden()
      // the same address opened afresh: a named base on page 2, read when its
      // page lands
      await page.reload()
      await appReady(page)
      await expect(page.getByTestId('crg-more-row')).toHaveCount(0)
      await soft(page.getByTestId('pair-diff-pane'), `${where}: opened afresh, the pair stands`).toContainText('ConnectionError')
      await soft(trigger.locator('.bt-value')).toHaveText(shortRun(later.testrunId))
      expect.soft(asked.filter((a) => a.includes('/testruns//')), `${where}: opened afresh, no document under no run`).toEqual([])
      clean(where)
    })

    test('J4: the passed run as target: Swap is disabled and says why', async ({ page, clean }) => {
      test.setTimeout(90_000)
      const where = `J4 ${p.tag}`
      await openPaged(page)
      await page.getByTestId('crg-chip-matches').click()
      await page.evaluate((rid) => {
        window.location.hash = rid
      }, paged.passed.rid)
      await expect(page.getByTestId('pair-header').locator('[title^="Current:"]')).toHaveAttribute('title', 'Current: passed')
      const swap = page.getByTestId('cmp-swap')
      await page.evaluate(() => window.scrollTo(0, 0))
      await shot(page, `swap-no-occurrence-${p.tag}`)
      await soft(swap, `${where}: Swap is disabled`).toBeDisabled()
      await soft(swap, `${where}: and says why`).toHaveAttribute('title', 'Only an occurrence of the defect can be the base')
      clean(where)
    })

    test('J5: page 2 held from the open: the default base is on no page read, and the pair stands', async ({ page, clean }) => {
      test.setTimeout(90_000)
      const where = `J5 ${p.tag}`
      let release!: () => void
      const gate = new Promise<void>((r) => (release = r))
      let held = 0
      await page.route(
        (url) => url.pathname.endsWith('/case-runs') && url.searchParams.has('cursor'),
        async (route) => {
          held++
          await gate
          await route.continue().catch(() => {})
        },
      )
      await page.goto(`/projects/${PAGES}/compare/defect?defect=${paged.defect}`)
      await appReady(page)
      await soft.poll(() => held, { message: `${where}: the walk's page 2 is held` }).toBe(1)
      await soft(page.getByTestId('pair-diff-pane'), `${where}: the pair stands`).toContainText('ConnectionError')
      await soft(page.getByTestId('cmp-pair-error'), `${where}: no failed side`).toHaveCount(0)
      await soft(page.getByTestId('crg-more-row'), `${where}: page 2 is not in`).toHaveCount(1)
      await shot(page, `unread-base-${p.tag}`, true)
      release()
      clean(where)
    })
  })
}

// ── fix-touch-rest, lot 2: the base menu and the head ───────────────────

const THEMES = SHOTS ? (['light', 'dark'] as const) : (['light'] as const)
const POINTERS = [
  { pointer: 'mouse', touch: false },
  { pointer: 'touch', touch: true },
] as const

for (const { pointer, touch } of POINTERS) {
  for (const width of [320, 390, 820, 1440]) {
    test.describe(`the base menu at ${width}, ${pointer}`, () => {
      test.use({ viewport: { width, height: 844 }, hasTouch: touch, isMobile: touch })

      for (const theme of THEMES) {
        for (const base of ['default', 'later'] as const) {
          test(`C4 C5 @pair menu-${base} ${pointer} ${theme} ${width}`, async ({ page, clean }) => {
            test.setTimeout(90_000)
            const where = `${base} base ${pointer} ${width}`
            await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
            if (CLOCK) await page.clock.setFixedTime(CLOCK)
            const named = base === 'later' ? `&base=${paged.later.rid}` : ''
            await page.goto(`/projects/${PAGES}/compare/defect?defect=${paged.defect}${named}`)
            await appReady(page)
            await expect(page.getByTestId('crg-more-row')).toHaveCount(0)
            await expect(page.getByTestId('pair-diff-pane')).toContainText('ConnectionError')
            const trigger = page.getByTestId('cmp-base-trigger')
            await trigger.scrollIntoViewIfNeeded()
            const stood = (await trigger.boundingBox())!
            await trigger.click()
            const card = page.getByRole('dialog', { name: 'Pick the comparison base' })
            await expect(card.locator('.cmv-basemenu button')).toHaveCount(CASES + 1)
            await shot(page, `menu-${base}-${pointer}-${theme}-${width}`, true)

            // C4: the card on the screen, the page no wider
            const box = await card.evaluate((el) => {
              const r = el.getBoundingClientRect()
              return { left: r.left, right: r.right, page: document.documentElement.scrollWidth }
            })
            console.log(`${where}: card ${box.left} to ${box.right}, page ${box.page}`)
            expect.soft(box.left, `C4 ${where}: the card starts on the screen`).toBeGreaterThanOrEqual(0)
            expect.soft(box.right, `C4 ${where}: the card ends on the screen`).toBeLessThanOrEqual(width)
            expect.soft(box.page, `C4 ${where}: the page is no wider than the screen`).toBeLessThanOrEqual(width)

            // C5: the base's entry inside the list, nothing else moved
            // the default base is the oldest: the list's last entry, by date
            const entry = base === 'later' ? card.getByTestId(`cmp-base-${paged.later.rid}`) : card.locator('.cmv-basemenu button').last()
            const seen = await entry.evaluate((el) => {
              const menu = el.closest('[data-testid="cmp-base-menu"]')!
              const m = menu.getBoundingClientRect()
              const r = el.getBoundingClientRect()
              return { top: r.top - m.top, foot: m.bottom - r.bottom, scrolled: menu.scrollTop }
            })
            console.log(`${where}: the entry ${seen.top} under the list's top, ${seen.foot} over its foot, scrolled ${seen.scrolled}`)
            expect.soft(seen.top, `C5 ${where}: the entry is under the list's top`).toBeGreaterThanOrEqual(-0.5)
            expect.soft(seen.foot, `C5 ${where}: the entry is over the list's foot`).toBeGreaterThanOrEqual(-0.5)
            expect.soft((await trigger.boundingBox())!, `C5 ${where}: the page did not scroll`).toEqual(stood)
            await expect.soft(entry, `C6 ${where}: the run's own entry says it is the base`).toHaveAttribute('aria-current', 'true', { timeout: 1_000 })
            await expect.soft(card.locator('[aria-current]'), `C6 ${where}: and it alone`).toHaveCount(1, { timeout: 1_000 })
            clean(where)
          })
        }
      }
    })
  }
}

const HEAD_WIDTHS = { mouse: [1024, 1440], touch: [1024, 1180, 1440] } as const

for (const { pointer, touch } of POINTERS) {
  for (const width of HEAD_WIDTHS[pointer]) {
    test.describe(`the compare head at ${width}, ${pointer}`, () => {
      test.use({ viewport: { width, height: 800 }, hasTouch: touch, isMobile: touch })

      for (const theme of THEMES) {
        for (const rail of ['expanded', 'mini'] as const) {
          test(`C7 @pair head ${rail} ${pointer} ${theme} ${width}`, async ({ page, clean }) => {
            test.setTimeout(90_000)
            await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
            if (CLOCK) await page.clock.setFixedTime(CLOCK)
            if (rail === 'mini') await collapsedRail(page)
            const anchor = `run=${head.run}&result=${head.result}`
            for (const mode of ['history', 'matrix', 'defect'] as const) {
              const where = `${mode} ${rail} ${pointer} ${width}`
              const own = mode === 'defect' ? `defect=${head.defect}&` : ''
              await page.goto(`/projects/${HEAD}/compare/${mode}?${own}${anchor}`)
              await appReady(page)
              const trigger = page.getByTestId('cmp-base-trigger')
              await expect(trigger.locator('.bt-meta'), where).toBeVisible()
              await expect(trigger.locator('.bt-value'), where).toHaveText(mode === 'matrix' ? /chrome|firefox/ : /RUN-/)
              await expect(page.getByTestId('pair-diff-pane'), where).toBeVisible()
              for (const seg of ['History', 'Matrix']) await expect(page.getByTestId('cmp-mode-switch'), where).toContainText(seg)
              await page.waitForTimeout(400)
              await shot(page, `head-${mode}-${rail}-${pointer}-${theme}-${width}`, mode === 'defect')

              const read = await page.evaluate(() => {
                const one = (s: string) => document.querySelector<HTMLElement>(s)!
                const rect = (s: string) => one(s).getBoundingClientRect()
                const verbs = ['[data-testid="compare-zen"]', '[data-testid="cmp-mode-switch"]', '[data-testid="cmp-base-trigger"]', '[data-testid="cmp-swap"]', '[data-testid="cmp-viewmode"]']
                const mids = verbs.map((s) => rect(s).top + rect(s).height / 2)
                const value = one('[data-testid="cmp-base-trigger"] .bt-value')
                const id = /^RUN-[0-9A-Z]{7}/.exec(value.textContent!.trim())?.[0]
                let idEnd = 0
                if (id) {
                  const range = document.createRange()
                  const text = [...value.childNodes].find((n) => n.textContent!.includes(id))!
                  const at = text.textContent!.indexOf(id)
                  range.setStart(text, at)
                  range.setEnd(text, at + id.length)
                  idEnd = range.getBoundingClientRect().right
                }
                const meta = one('[data-testid="cmp-base-trigger"] .bt-meta')
                return {
                  pane: rect('.cmv-head').right,
                  end: rect('[data-testid="cmp-viewmode"]').right,
                  spread: Math.max(...mids) - Math.min(...mids),
                  id: id ?? value.textContent!.trim(),
                  idEnd,
                  valueEnd: value.getBoundingClientRect().right,
                  valueCut: value.scrollWidth - value.clientWidth,
                  labelCut: one('.bt-label').scrollWidth - one('.bt-label').clientWidth,
                  metaCut: meta.scrollWidth - meta.clientWidth,
                  metaPast: meta.getBoundingClientRect().right - rect('[data-testid="cmp-base-trigger"]').right,
                  trigger: rect('[data-testid="cmp-base-trigger"]').width,
                }
              })
              console.log(`${where}: ${JSON.stringify(read)}`)
              expect.soft(read.end, `C7 ${where}: "Side by side" ends inside the pane`).toBeLessThanOrEqual(read.pane + 0.5)
              expect.soft(read.spread, `C7 ${where}: the verbs are on one line`).toBeLessThanOrEqual(6)
              if (read.idEnd) expect.soft(read.idEnd, `C7 ${where}: the base's id is whole`).toBeLessThanOrEqual(read.valueEnd + 0.5)
              else expect.soft(read.valueCut, `C7 ${where}: the base's value is whole`).toBeLessThanOrEqual(0)
              expect.soft(read.labelCut, `C7 ${where}: the word Base is whole`).toBeLessThanOrEqual(0)
              expect.soft(read.metaPast, `C7 ${where}: the date gives way inside its trigger`).toBeLessThanOrEqual(0)
            }
            clean(`head ${rail} ${pointer} ${width}`)
          })
        }
      }
    })
  }
}
