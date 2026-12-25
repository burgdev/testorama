/**
 * Journey: the run view answers first (openspec improve-run-view; design §5).
 *
 * THE `@pair` CELLS ARE THE EVIDENCE PAIR (A18, the full form): each takes
 * its shots BEFORE it asserts (the base's cell reds on the assertions: a
 * cell that asserts first leaves no picture), then asserts the screen it
 * reached. Under TOR_RV_PAIRS=<dir> every shot is kept there and the
 * side's manifest.json names the side (TOR_RV_SIDE), the commit the server
 * was built at (TOR_RV_COMMIT) and each shot's sha256. The same file runs
 * twice: `--grep @pair` against a server built at the change's base, then
 * whole against the reviewed tip.
 *
 * THE FIXTURE is seed-journey.sh's `--runview` block, seeded by this file
 * into a project of its own (`runview`): it is not part of the default
 * seed, so the visual key views never see it. The chrome cell (P12) reads
 * the demo seed's `ci-nightly#1`.
 */
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import AxeBuilder from '@axe-core/playwright'
import type { Locator, Page } from '@playwright/test'
import { test, expect } from './helpers'

const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const PROJECT = 'runview'
const API = `/api/v1/projects/${PROJECT}/testruns`
const RUNS = `/spaces/general/projects/${PROJECT}/testruns`
const TITLE = 'Journey run view'
/** the failed and broken final attempts of #2, in the order they ran */
const FAILING = ['checkout/render', 'api/login', 'ui/smoke', 'checkout/discount', 'upload/large', 'api/session', 'search/rank']
const EXTERNAL = 'https://ci.example.org/runview/2/report'

const PAIRS = process.env.TOR_RV_PAIRS ?? ''
const sha256 = (buf: Buffer): string => createHash('sha256').update(buf).digest('hex')

/** one shot, two copies: the test's own output and, under TOR_RV_PAIRS,
 *  the pair's directory with the side's manifest (read back and merged: a
 *  red cell restarts the worker, and the base's cells red) */
async function shot(page: Page, name: string): Promise<void> {
  await page.mouse.move(0, 0)
  const bytes = await page.screenshot({ path: test.info().outputPath(`${name}.png`), animations: 'disabled' })
  console.log(`shot ${name}.png: ${bytes.length} bytes, sha256 ${sha256(bytes)}`)
  if (!PAIRS) return
  mkdirSync(PAIRS, { recursive: true })
  writeFileSync(join(PAIRS, `${name}.png`), bytes)
  const file = join(PAIRS, 'manifest.json')
  const manifest = existsSync(file)
    ? (JSON.parse(readFileSync(file, 'utf8')) as { shots: Array<{ name: string; bytes: number; sha256: string }> })
    : { side: process.env.TOR_RV_SIDE ?? '', commit: process.env.TOR_RV_COMMIT ?? '', base: BASE, recipe: 'web/tests/journey/run-view.e2e.ts', shots: [] }
  manifest.shots = [...manifest.shots.filter((s) => s.name !== name), { name, bytes: bytes.length, sha256: sha256(bytes) }]
  writeFileSync(file, JSON.stringify(manifest, null, 2) + '\n')
}

interface Seeded {
  earlier: string
  run: string
  first: string
  /** #2's final attempts by name */
  rid: Record<string, string>
}

async function seeded(page: Page): Promise<Seeded> {
  const runs = ((await (await page.request.get(`${API}?limit=200`)).json()) as { data: { id: string; externalRef?: string }[] }).data
  const by = (n: number) => runs.find((r) => r.externalRef === `journey-runview#${n}`)?.id ?? ''
  const [earlier, run, first] = [by(1), by(2), by(3)]
  expect(earlier && run && first, 'the three runview runs are seeded').toBeTruthy()
  const results = ((await (await page.request.get(`${API}/${run}/results?limit=50`)).json()) as {
    data: { id: string; name: string; isLatest: boolean }[]
  }).data
  return { earlier, run, first, rid: Object.fromEntries(results.filter((r) => r.isLatest).map((r) => [r.name, r.id])) }
}

type Scheme = 'light' | 'dark'
const WIDTHS = [
  { w: 1440, h: 900 },
  { w: 1024, h: 900 },
  { w: 390, h: 844 },
]

async function theme(page: Page, scheme: Scheme): Promise<void> {
  await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' })
}

/** the app holds a live event stream, so the network never idles: after
 *  the content assertion, the late reads (counts, islands) get a beat */
const settle = (page: Page): Promise<void> => page.waitForTimeout(900)

const tid = (page: Page, id: string): Locator => page.getByTestId(id)

/** the report with its head and its tree read */
async function openReport(page: Page, run: string, suffix = ''): Promise<void> {
  await page.goto(`${RUNS}/${run}/report/${suffix}`)
  await expect(tid(page, 'report-menu')).toBeVisible()
  await expect(page.locator('h1')).toBeVisible()
  // the Tests tab's tree; a report restored on another tab has it hidden
  // a report restored on another tab renders no tree
  if (!suffix.includes('tab=')) await expect(page.getByRole('treeitem').first()).toBeAttached()
  await expect(page.getByText('Loading the failed tests')).toHaveCount(0)
  await settle(page)
}

/** does a click at the control's centre land on it? */
const takesClick = (loc: Locator): Promise<boolean> =>
  loc.evaluate((el) => {
    const r = el.getBoundingClientRect()
    const hit = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)
    return !!hit && el.contains(hit)
  })

async function openMenu(page: Page): Promise<void> {
  // by keyboard: a base whose menu is clipped still yields its picture
  await tid(page, 'report-menu').focus()
  await page.keyboard.press('Enter')
  await expect(page.locator('[data-testid^="menu-"]').first()).toBeVisible()
}

async function serious(page: Page, where: string): Promise<string[]> {
  const res = await new AxeBuilder({ page }).analyze()
  const bad = res.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')
  console.log(`axe ${where}: ${res.violations.length} violation(s), ${bad.length} serious or critical`)
  return bad.map((v) => `${where}: ${v.impact} ${v.id} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)
}

const rows = (scope: Page | Locator): Locator => scope.getByTestId('run-attention-row')
const rowNames = async (scope: Page | Locator): Promise<string[]> => {
  const texts = await rows(scope).allInnerTexts()
  return texts.map((t) => FAILING.find((n) => t.includes(n)) ?? t)
}

/** a run of the cell's own, left live: one failed result */
async function liveRun(page: Page): Promise<{ id: string; finish: () => Promise<void> }> {
  const ref = `journey-runview-live-${Date.now()}`
  const made = (await (
    await page.request.post(API, { data: { external_ref: ref, title: 'Journey run view, live' } })
  ).json()) as { id?: string; data?: { id: string } }
  const id = made.data?.id ?? made.id ?? ''
  const res = await page.request.post(`${API}/${id}/results`, {
    data: [
      {
        uuid: ref,
        historyId: 'journey-runview-live',
        name: 'live/check',
        fullName: 'com.journey.runview.live.check',
        status: 'failed',
        stage: 'finished',
        start: Date.now() - 500,
        stop: Date.now(),
        labels: [{ name: 'suite', value: 'live' }, { name: 'branch', value: 'main' }],
      },
    ],
  })
  expect(res.ok(), `the live run takes a result (${res.status()})`).toBe(true)
  return {
    id,
    finish: async () => {
      const done = await page.request.post(`${API}/${id}/finish`, { data: {} })
      expect(done.ok(), `the live run finishes (${done.status()})`).toBe(true)
    },
  }
}

test.describe.configure({ mode: 'default' })

test.beforeAll(() => {
  execFileSync('bash', [join(ROOT, 'web/tests/journey/seed-journey.sh'), BASE, '--runview'], {
    cwd: ROOT,
    stdio: 'inherit',
  })
})

// ── A: a failed run with an external link, nothing selected ────────────────
for (const size of WIDTHS) {
  for (const scheme of ['light', 'dark'] as const) {
    test(`@pair run-view A ${size.w} ${scheme}: a failed run on arrival`, async ({ page, clean }) => {
      await page.setViewportSize({ width: size.w, height: size.h })
      await theme(page, scheme)
      const s = await seeded(page)
      await openReport(page, s.run)
      if (size.w >= 1024) await expect(tid(page, 'overview-meta').or(page.locator('.ov-verdict'))).toBeVisible()
      await shot(page, `a-${size.w}-${scheme}`)

      expect(await takesClick(tid(page, 'report-menu')), 'P1: the menu takes a click').toBe(true)
      await expect(tid(page, 'report-external-chip'), 'P1: no head link').toHaveCount(0)
      await expect(tid(page, 'report-live-dot'), 'P5: no dot on a finished run').toHaveCount(0)
      const fact = tid(page, 'run-time-fact')
      await expect(fact, 'P4: the relative start').toHaveText(/^started .*ago$/)
      await expect(fact).toHaveAttribute('title', /\d{4}|\d{1,2}:\d{2}/)
      await expect(page.getByRole('heading', { name: TITLE }), 'P2: the title once').toHaveCount(1)
      await expect(page.locator('h1')).toHaveText(TITLE)

      const card = tid(page, 'run-attention')
      await expect(card).toBeVisible()
      await expect(tid(page, 'run-attention-count')).toHaveText('7 of 12 tests')
      if (size.w >= 1024) {
        await expect(page.getByRole('heading', { level: 2, name: 'Overview' }), 'P2').toHaveCount(1)
        await expect(page.locator('.ov-title, .ov-verdict')).toHaveCount(0)
        await expect(tid(page, 'overview-meta'), 'P4: the absolute start and the duration').toContainText('started')
        await expect(tid(page, 'report-overview-btn'), 'P3: no second way').toHaveCount(0)
        await expect(rows(page)).toHaveCount(5)
        expect(await rowNames(page), 'P6: run order').toEqual(FAILING.slice(0, 5))
        expect(await card.evaluate((el) => el === el.parentElement!.firstElementChild), 'P6: first in the grid').toBe(true)
        await expect(page.getByRole('heading', { level: 3, name: 'Run totals' })).toBeVisible()
      } else {
        await expect(tid(page, 'report-overview-btn'), 'P3: the one way to the sheet').toBeVisible()
        await expect(rows(page), 'P10').toHaveCount(3)
        expect(await rowNames(page)).toEqual(FAILING.slice(0, 3))
      }
      // P7: the message as text: no element, no colour codes; none, the name alone
      const first = rows(page).first()
      await expect(first.getByTestId('run-attention-message')).toHaveText('<img src=x onerror=alert(1)> price block did not render</img>')
      await expect(card.locator('img[src="x"]')).toHaveCount(0)
      if (size.w >= 1024) {
        await expect(rows(page).nth(3).getByTestId('run-attention-message')).toHaveCount(0)
        await page.setViewportSize({ width: 1920, height: 1000 })
        await settle(page)
        expect(await takesClick(tid(page, 'report-menu')), 'P1: at 1920').toBe(true)
      }
      clean('a failed run on arrival')
    })
  }
}

// ── B: the same, the menu open ─────────────────────────────────────────────
for (const size of WIDTHS) {
  test(`@pair run-view B ${size.w}: the run's menu`, async ({ page, clean }) => {
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const s = await seeded(page)
    await openReport(page, s.run)
    await openMenu(page)
    await shot(page, `b-${size.w}-light`)

    const items = page.locator('[data-testid^="menu-"]')
    await expect(items.first(), 'P11: compare first').toHaveText('Compare with previous run')
    const external = tid(page, 'menu-reporturl')
    await expect(external, 'P1: an entry at every width').toHaveText('External report')
    await page.context().route('https://ci.example.org/**', (r) => r.fulfill({ contentType: 'text/html', body: 'the executor report' }))
    const popup = page.waitForEvent('popup')
    await external.click()
    const opened = await popup
    await opened.waitForLoadState()
    expect(opened.url()).toBe(EXTERNAL)
    await opened.close()
    clean('the menu')
  })
}

// ── C: a test selected; a defect picked ────────────────────────────────────
test('@pair run-view C 1440: the Overview verb beside a test and a picked defect', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await theme(page, 'light')
  const s = await seeded(page)
  await page.goto(`${RUNS}/${s.run}/report/#${s.rid['api/login']}`)
  await expect(tid(page, 'composed-verdict').first()).toBeVisible()
  await settle(page)
  await shot(page, 'c-test-1440-light')
  const verbBesideTest = await tid(page, 'report-overview-btn').count()
  const menuBesideTest = await takesClick(tid(page, 'report-menu'))

  // the report's Defects tab with nothing open: it picks its newest defect
  await page.goto(`${RUNS}/${s.run}/report/#tab=defects`)
  await expect(tid(page, 'run-defect-detail')).toBeVisible()
  await settle(page)
  await shot(page, 'c-defect-1440-light')

  expect(verbBesideTest, 'P3: back already leads to the overview').toBe(0)
  expect(menuBesideTest, 'P1: beside a test').toBe(true)
  expect(await takesClick(tid(page, 'report-menu')), 'P1: beside a defect').toBe(true)
  const verb = tid(page, 'report-overview-btn')
  await expect(verb, 'P3: over a picked defect the verb skips a level').toBeVisible()
  await verb.press('Enter')
  await expect(tid(page, 'run-defect-detail')).toHaveCount(0)
  await expect(page.getByRole('heading', { level: 2, name: 'Overview' })).toBeVisible()
  await expect(verb, 'P3: its press removes it').toHaveCount(0)
  await expect(tid(page, 'report-back-btn'), 'P3: focus lands on the back verb').toBeFocused()
  clean('the Overview verb')
})

// ── D: a passed run ────────────────────────────────────────────────────────
for (const size of [WIDTHS[0], WIDTHS[2]]) {
  test(`@pair run-view D ${size.w}: a passed run`, async ({ page, clean }) => {
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const s = await seeded(page)
    await openReport(page, s.earlier)
    await shot(page, `d-${size.w}-light`)
    if (size.w >= 1024) await expect(page.getByRole('heading', { level: 2, name: 'Overview' })).toBeVisible()
    await expect(tid(page, 'run-attention'), 'P6: nothing failed, no card').toHaveCount(0)
    await expect(tid(page, 'report-live-dot')).toHaveCount(0)
    await expect(tid(page, 'report-menu')).toBeVisible()
    clean('a passed run')
  })
}

// ── E: the summary sheet ───────────────────────────────────────────────────
for (const scheme of ['light', 'dark'] as const) {
  test(`@pair run-view E 390 ${scheme}: the summary sheet`, async ({ page, clean }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    await theme(page, scheme)
    const s = await seeded(page)
    await openReport(page, s.run)
    await tid(page, 'report-overview-btn').click()
    const sheet = tid(page, 'detail-sheet')
    await expect(sheet.locator('.overview')).toBeVisible()
    await settle(page)
    await shot(page, `e-390-${scheme}`)
    await expect(sheet.getByText('Overview', { exact: true }), 'P2: once in the sheet').toHaveCount(1)
    await expect(sheet.getByTestId('run-attention'), 'P10: the sheet does not repeat it').toHaveCount(0)
    await expect(sheet.getByTestId('overview-meta')).toContainText('started')
    await expect(sheet.locator('.ov-title, .ov-verdict')).toHaveCount(0)
    clean('the summary sheet')
  })
}

// ── F: compare, through the menu and on a branch's first run ───────────────
for (const size of [WIDTHS[0], WIDTHS[2]]) {
  test(`@pair run-view F ${size.w}: compare with the previous run`, async ({ page, clean }) => {
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const s = await seeded(page)
    await openReport(page, s.run, '?show=hidden')
    await openMenu(page)
    const answer = page.waitForResponse((r) => new URL(r.url()).pathname === `${API}/${s.run}/compare`)
    const entry = tid(page, 'menu-compare')
    const offered = (await entry.count()) === 1
    // a base without the entry still pictures the page it leads to
    if (offered) await entry.click()
    else await page.goto(`${RUNS}/${s.run}/compare/?show=hidden`)
    const res = await answer
    await expect(tid(page, 'compare-body')).toBeVisible()
    await settle(page)
    await shot(page, `f-compare-${size.w}-light`)

    expect(offered, 'P11: the menu has the door').toBe(true)
    const asked = new URL(res.url())
    expect(asked.searchParams.has('base'), 'P11: no base is sent').toBe(false)
    const env = (await res.json()) as { base?: { id?: string; resolved?: string } }
    expect(env.base).toMatchObject({ id: s.earlier, resolved: 'default' })
    const here = new URL(page.url())
    expect(here.pathname.replace(/\/$/, '')).toBe(`${RUNS}/${s.run}/compare`)
    expect(here.searchParams.get('show'), 'P11: the flags ride').toBe('hidden')
    expect(here.searchParams.has('base')).toBe(false)
    await page.goBack()
    await expect(tid(page, 'testrun-report'), 'P11: one history entry').toBeVisible()
    await expect(tid(page, 'report-menu')).toBeVisible()
    clean('compare')
  })

  // the server answers 404 no-eligible-base by design here: no `clean`
  test(`@pair run-view F ${size.w}: the first run of a branch`, async ({ page }) => {
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const s = await seeded(page)
    await page.goto(`${RUNS}/${s.first}/compare/`)
    const guidance = tid(page, 'compare-guidance')
    await expect(guidance).toBeVisible()
    await settle(page)
    await shot(page, `f-first-${size.w}-light`)
    await expect(guidance).toContainText('No earlier finished run on this branch to compare with. Pick a base run.')
    await expect(guidance).not.toContainText('report.history')
    await expect(guidance).not.toContainText('?base=')
    await expect(guidance.getByTestId('run-switcher')).toBeVisible()
  })
}

// ── G: a live run beside a finished one; the stream cut ────────────────────
test('@pair run-view G 1440: the dot on a live run, and on a finished run that lost its stream', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await theme(page, 'light')
  const s = await seeded(page)
  const live = await liveRun(page)
  await openReport(page, live.id)
  const dot = tid(page, 'report-live-dot')
  await expect(dot, 'P5: a live run wears the dot').toHaveAttribute('data-state', 'live')
  await shot(page, 'g-live-1440-light')

  // the finished run with its stream cut: pictured before anything asserts,
  // so the base leaves this picture too
  const stream = /\/api\/v1\/events/
  await page.route(stream, (r) => r.abort())
  await openReport(page, s.run)
  await expect(dot).toHaveAttribute('aria-label', 'Live updates paused, retrying')
  await shot(page, 'g-cut-1440-light')
  await page.unroute(stream)

  // P5: the run finishes under the reader: the dot goes, the stream stays
  await openReport(page, live.id)
  await expect(dot).toHaveAttribute('data-state', 'live')
  await live.finish()
  await expect(page.getByTestId('testrun-report').getByText('live now')).toHaveCount(0)
  await expect(dot, 'P5: a run that finishes loses the dot').toHaveCount(0)
  const pinned = await page.request.post(`${API}/${live.id}/pin`, { data: { reason: 'journey run view' } })
  expect(pinned.ok(), `pinned (${pinned.status()})`).toBe(true)
  await expect(tid(page, 'rp-pinned-tag'), 'P5: it still follows a pin').toBeVisible()
  await page.request.delete(`${API}/${live.id}/pin`)
})

// ── P6, P8, P9: the card ───────────────────────────────────────────────────
test('the card: Show all, a row selects as the tree does, keyboard too', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  const s = await seeded(page)
  await openReport(page, s.run, '?show=hidden#tab=meta')
  await expect(rows(page)).toHaveCount(5)
  await tid(page, 'run-attention-all').click()
  await expect(rows(page)).toHaveCount(7)
  expect(await rowNames(page), 'P6: final attempts only, in run order').toEqual(FAILING)
  await expect(rows(page).nth(5), 'focus moves to the first revealed row').toBeFocused()
  await expect(tid(page, 'run-attention-all')).toHaveCount(0)

  const before = await page.evaluate(() => history.length)
  await rows(page).nth(1).click()
  await expect(tid(page, 'composed-verdict').first()).toBeVisible()
  const here = new URL(page.url())
  expect(here.hash, 'P8: the tab is kept').toBe(`#${s.rid['api/login']}&tab=meta`)
  expect(here.searchParams.get('show'), 'P8: the flags are kept').toBe('hidden')
  expect(await page.evaluate(() => history.length), 'P8: one entry').toBe(before + 1)
  await page.goBack()
  await expect(rows(page).first(), 'P8: Back to the overview').toBeVisible()
  await rows(page).nth(2).press('Enter')
  await expect(tid(page, 'composed-verdict').first()).toBeVisible()
  expect(new URL(page.url()).hash).toBe(`#${s.rid['ui/smoke']}&tab=meta`)
  clean('the card')
})

test('the card fails alone and retries', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  const s = await seeded(page)
  const list = (u: URL) => u.pathname === `${API}/${s.run}/results` && (u.searchParams.get('filter') ?? '').startsWith('latest==true')
  await page.route(list, (r) =>
    r.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ error: 'unavailable', message: 'the store is busy' }) }),
  )
  await openReport(page, s.run)
  const card = tid(page, 'run-attention')
  await expect(card.getByTestId('run-attention-retry'), 'P9').toBeVisible()
  await expect(page.getByRole('heading', { level: 3, name: 'Run totals' }), 'P9: totals render').toBeVisible()
  await expect(page.getByRole('heading', { level: 3, name: 'Trend' }), 'P9: the trend renders').toBeVisible()
  await page.unroute(list)
  await card.getByTestId('run-attention-retry').click()
  await expect(rows(page)).toHaveCount(5)
})

// ── P10: the list in the Tests tab below 1024 ──────────────────────────────
test('at 390 the failed tests stand above the filter and leave under one', async ({ page, fetchFailures }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  const s = await seeded(page)
  await openReport(page, s.run)
  const card = tid(page, 'run-attention')
  await expect(rows(page)).toHaveCount(3)
  const cardBox = (await card.boundingBox())!
  const filterBox = (await page.locator('.rp-controls').boundingBox())!
  expect(cardBox.y + cardBox.height, 'P10: above the filter').toBeLessThanOrEqual(filterBox.y)

  // P10: a 44px band lands on each target, measured where a tap lands
  const targets = [rows(page).nth(0), rows(page).nth(1), rows(page).nth(2), tid(page, 'run-attention-all')]
  for (const [i, target] of targets.entries()) {
    await target.scrollIntoViewIfNeeded()
    const band = await target.evaluate((el) => {
      const r = el.getBoundingClientRect()
      const x = r.x + r.width / 2
      const lands = (y: number) => {
        const hit = document.elementFromPoint(x, y)
        return !!hit && el.contains(hit)
      }
      const mid = Math.round(r.y + r.height / 2)
      let up = 0
      let down = 0
      while (up < 60 && lands(mid - up - 1)) up++
      while (down < 60 && lands(mid + down + 1)) down++
      return up + down + 1
    })
    console.log(`hit band of target ${i}: ${band}px`)
    expect(band, `P10: target ${i}`).toBeGreaterThanOrEqual(44)
  }

  await tid(page, 'quick-failures').click()
  await expect(card, 'P10: gone under a filter').toBeHidden()
  await tid(page, 'quick-failures').click()
  await expect(card).toBeVisible()
  await rows(page).first().click()
  await expect(tid(page, 'detail-sheet')).toBeVisible()
  // one standing answer is not this change's: under the Failures filter the
  // tree re-reads an open group that holds no failure and the server says
  // 404 (the base's server does the same). Everything else must be clean
  expect(fetchFailures.filter((f) => !/^404 GET \S+\/results\/tree\?.*node=cart&/.test(f)), 'the list at 390').toEqual([])
})

// ── P12: the chrome above the tests ────────────────────────────────────────
for (const width of [1440, 1024]) {
  test(`the first test of ci-nightly#1 at ${width}`, async ({ page, clean }) => {
    await page.setViewportSize({ width, height: 900 })
    const projects = ((await (await page.request.get('/api/v1/projects?limit=100')).json()) as { data: { name: string }[] }).data
    let found: { project: string; id: string } | undefined
    for (const p of projects) {
      const runs = ((await (await page.request.get(`/api/v1/projects/${p.name}/testruns?limit=50`)).json()) as { data: { id: string; externalRef?: string }[] }).data
      const nightly = runs.find((r) => r.externalRef === 'ci-nightly#1')
      if (nightly) found = { project: p.name, id: nightly.id }
    }
    expect(found, 'the demo seed\'s ci-nightly#1').toBeTruthy()
    await page.goto(`/spaces/general/projects/${found!.project}/testruns/${found!.id}/report/`)
    await expect(tid(page, 'tree-group-by')).toBeVisible()
    const row = page.getByRole('treeitem').first()
    await expect(row).toBeVisible()
    await settle(page)
    const top = (await row.boundingBox())!.y
    console.log(`measured ${width}x900: the first tree row at ${Math.round(top)}px`)
    expect(top, 'P12').toBeLessThanOrEqual(410)

    await expect(tid(page, 'tree-group-by')).toHaveText('Suites')
    const label = tid(page, 'tree-group-by').locator('.tree-menu-label')
    expect(await label.evaluate((el) => el.scrollWidth <= el.clientWidth), 'P12: the name is whole').toBe(true)

    const pane = (await page.locator('.rp-controls').boundingBox())!
    for (const [id, words] of [
      ['quick-failures', /Failures/],
      ['quick-retry', /Retry/],
      ['quick-flaky', /Flaky/],
      ['quick-transition', /Transition/],
      ['quick-defect', /Defect/],
    ] as const) {
      const chip = tid(page, id)
      await expect(chip, `P12: ${id} keeps its words`).toContainText(words)
      const box = (await chip.boundingBox())!
      expect(box.x, id).toBeGreaterThanOrEqual(pane.x)
      expect(box.x + box.width, id).toBeLessThanOrEqual(pane.x + pane.width)
      expect(await takesClick(chip), `P12: ${id} takes a click`).toBe(true)
    }
    const strip = tid(page, 'quick-failures').locator('..')
    expect(await strip.evaluate((el) => el.scrollWidth <= el.clientWidth), 'P12: no scroll').toBe(true)
    clean('the chrome')
  })
}

// ── P13: a nav too long never cuts the actions ─────────────────────────────
test('the head keeps its menu when the nav is too long', async ({ page, clean }) => {
  await page.setViewportSize({ width: 1024, height: 900 })
  const s = await seeded(page)
  await openReport(page, s.run)
  await page.locator('.tor-pane-header:not(.tor-pane-header-l2) .tor-pane-header-nav').first().evaluate((el) => {
    const long = document.createElement('button')
    long.type = 'button'
    long.className = 'tor-pane-header-verb'
    long.textContent = 'A verb far too long for this pane, and then some more words after it'
    el.appendChild(long)
  })
  const head = (await page.locator('.tor-pane-header:not(.tor-pane-header-l2)').first().boundingBox())!
  const menu = (await tid(page, 'report-menu').boundingBox())!
  expect(menu.x + menu.width, 'P13: inside the header').toBeLessThanOrEqual(head.x + head.width + 0.5)
  expect(await takesClick(tid(page, 'report-menu')), 'P13: it takes a click').toBe(true)
  clean('the long nav')
})

// ── axe on A, B and E in both themes ───────────────────────────────────────
for (const scheme of ['light', 'dark'] as const) {
  for (const width of [1440, 390]) {
    test(`axe ${width} ${scheme}: the failed run, its menu and the sheet`, async ({ page, clean }) => {
      await page.setViewportSize({ width, height: width === 390 ? 844 : 900 })
      await theme(page, scheme)
      const s = await seeded(page)
      await openReport(page, s.run)
      await expect(rows(page).first()).toBeVisible()
      const found = await serious(page, `${width} ${scheme} arrival`)
      await openMenu(page)
      found.push(...(await serious(page, `${width} ${scheme} menu`)))
      await page.keyboard.press('Escape')
      if (width === 390) {
        await tid(page, 'report-overview-btn').click()
        await expect(tid(page, 'detail-sheet').locator('.overview')).toBeVisible()
        await settle(page)
        found.push(...(await serious(page, `${width} ${scheme} sheet`)))
      }
      expect(found).toEqual([])
      clean('axe')
    })
  }
}

// ── the two reviews' folds: the card's long names, Retry, the cap ──────────
const LONG = 'checkout keeps the discount line and the total in step when the coupon has expired and the basket is empty'

/** a finished run of the cell's own, on a branch of its own (it is no other
 *  run's default base), every named test failed */
async function failedRun(page: Page, what: string, names: string[]): Promise<string> {
  const ref = `journey-runview-fold-${Date.now()}`
  const made = (await (
    await page.request.post(API, { data: { external_ref: ref, title: `Journey run view, ${what}` } })
  ).json()) as { id?: string; data?: { id: string } }
  const id = made.data?.id ?? made.id ?? ''
  const res = await page.request.post(`${API}/${id}/results`, {
    data: names.map((name, i) => ({
      uuid: `${ref}-${i}`,
      historyId: `journey-runview-fold-${name}`,
      name,
      fullName: `com.journey.runview.fold.case${i}`,
      status: 'failed',
      statusDetails: { message: 'AssertionError: expected 81.00 but was 85.05' },
      stage: 'finished',
      start: Date.now() - 60000 + i * 500,
      stop: Date.now() - 60000 + i * 500 + 400,
      labels: [{ name: 'suite', value: 'fold' }, { name: 'branch', value: 'journey-fold' }],
    })),
  })
  expect(res.ok(), `the run takes its results (${res.status()})`).toBe(true)
  const done = await page.request.post(`${API}/${id}/finish`, { data: {} })
  expect(done.ok(), `the run finishes (${done.status()})`).toBe(true)
  return id
}

/** which end of a one-line text its box cuts off */
const cutEnds = (loc: Locator): Promise<{ start: boolean; end: boolean }> =>
  loc.evaluate((el) => {
    const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT)
    let node: Node = el
    while (walker.nextNode()) if (walker.currentNode.textContent!.trim()) node = walker.currentNode
    const box = el.getBoundingClientRect()
    const glyph = (i: number) => {
      const range = document.createRange()
      range.setStart(node, i)
      range.setEnd(node, i + 1)
      return range.getBoundingClientRect()
    }
    return { start: glyph(0).left < box.left - 1, end: glyph(node.textContent!.length - 1).right > box.right + 1 }
  })

test('@pair run-view H 390: a long name keeps its end', async ({ page, clean }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await theme(page, 'light')
  const id = await failedRun(page, 'a long name', [LONG])
  await openReport(page, id)
  await shot(page, 'h-390-light')
  const row = rows(page).first()
  expect(await cutEnds(row.locator('.attn-name')), 'the name loses its front, never its end').toEqual({ start: true, end: false })
  expect(await cutEnds(row.getByTestId('run-attention-message')), 'the error line keeps its start').toMatchObject({ start: false })
  clean('a long name')
})

for (const size of [WIDTHS[0], WIDTHS[2]]) {
  test(`@pair run-view I ${size.w}: Retry by keyboard keeps the focus`, async ({ page }) => {
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const s = await seeded(page)
    const list = (u: URL) => u.pathname === `${API}/${s.run}/results` && (u.searchParams.get('filter') ?? '').startsWith('latest==true')
    await page.route(list, (r) =>
      r.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ error: 'unavailable', message: 'the store is busy' }) }),
    )
    await openReport(page, s.run)
    const retry = tid(page, 'run-attention-retry')
    // the base has no card: its picture is the report as it arrived
    let again = false
    if (await retry.count()) {
      await retry.focus()
      const failed = page.waitForResponse((r) => list(new URL(r.url())))
      await page.keyboard.press('Enter')
      await failed
      await settle(page)
      again = await retry.evaluate((el) => el === document.activeElement)
      await page.unroute(list)
      await retry.focus()
      await page.keyboard.press('Enter')
      await expect(rows(page).first()).toBeVisible()
      await settle(page)
    }
    await shot(page, `i-${size.w}-light`)
    expect(again, 'a read that failed again leaves focus on the new Retry').toBe(true)
    await expect(rows(page).first(), 'a read that answered takes focus to its first row').toBeFocused()
  })
}

for (const size of [WIDTHS[0], WIDTHS[2]]) {
  test(`@pair run-view J ${size.w}: sixty failures, the card collapsed`, async ({ page, clean }) => {
    await page.setViewportSize({ width: size.w, height: size.h })
    await theme(page, 'light')
    const id = await failedRun(page, 'sixty failures', Array.from({ length: 60 }, (_, i) => `bulk/check-${String(i + 1).padStart(2, '0')}`))
    await openReport(page, id)
    await shot(page, `j-${size.w}-light`)
    await expect(rows(page)).toHaveCount(size.w >= 1024 ? 5 : 3)
    await expect(tid(page, 'run-attention-capped'), 'not said while the list is folded').toHaveCount(0)
    await tid(page, 'run-attention-all').click()
    await expect(rows(page)).toHaveCount(50)
    await expect(tid(page, 'run-attention-capped')).toBeVisible()
    clean('sixty failures')
  })
}
