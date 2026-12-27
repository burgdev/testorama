/**
 * Journeys: what stands while data is read (openspec fix-loading-states).
 *
 * Each cell holds the reads it names, reads the page, SHOOTS inside the
 * condition and only then asserts, so the same file is the change's evidence
 * recipe on both sides (design, "Evidence"): with LOADING_SHOTS set, every
 * shot lands there with a manifest.json of LOADING_COMMIT and each sha256;
 * unset, no file is written.
 *
 * J1 (lot 0, ruling R7): the report's tree opens to the first failure,
 * whichever of its reads answers first. THE FIXTURE is seed-journey.sh's
 * `--rows` run of 600 results (web-performance.e2e.ts measures it too).
 */
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { test, expect } from './helpers'
import { PHONE, WIDE } from './falseFactsWorld'

const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const SHOTS = process.env.LOADING_SHOTS ?? ''
const COMMIT = process.env.LOADING_COMMIT ?? 'unnamed'
const PROJECT = 'perf-rows'
const REF = 'perf-rows#1'

/** the rows the tree of the 600 result run holds, level 1 alone (the root
 *  and the three suites) and open to the first failure (with the first 200
 *  of Suite 0; one load-more row stands beside them, 36 px at every size) */
const LEVEL_1_ROWS = 4
const ARRIVAL_ROWS = 204
const MORE_ROW = 36

let run: string

test.beforeAll(async () => {
  execFileSync('bash', [resolve(ROOT, 'web/tests/journey/seed-journey.sh'), BASE, '--rows'], {
    cwd: ROOT,
    stdio: 'inherit',
  })
  const res = await fetch(`${BASE}/api/v1/projects/${PROJECT}/testruns?limit=10`)
  if (!res.ok) throw new Error(`the runs of ${PROJECT}: ${res.status}`)
  const runs = ((await res.json()) as { data: Array<{ id: string; externalRef?: string }> }).data
  const found = runs.find((r) => r.externalRef === REF)?.id
  if (!found) throw new Error(`${REF} is not on the server after its seed`)
  run = found
})

/** a route whose answers wait until release() */
async function hold(page: Page, url: RegExp): Promise<{ release: () => void; seen: () => number }> {
  let open!: () => void
  const gate = new Promise<void>((r) => (open = r))
  let seen = 0
  await page.route(url, async (route) => {
    seen++
    await gate
    await route.continue().catch(() => {})
  })
  return { release: open, seen: () => seen }
}

/** the evidence shot: nothing unless the recipe asked for one */
async function shot(page: Page, name: string): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  // a beat for what still paints (a wrong screen stays wrong)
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

/** axe's serious and critical violations, but ONE that stands on `main` on
 *  every opened tree with a capped level and is not this change's: the
 *  load-more row is a plain button inside role="tree". Only that node with
 *  only that child is let through */
async function axeClean(page: Page, where: string): Promise<void> {
  const res = await new AxeBuilder({ page }).analyze()
  const found = res.violations
    .filter((v) => v.impact === 'serious' || v.impact === 'critical')
    .flatMap((v) => v.nodes.map((n) => ({ id: v.id, at: n.target.join(' '), why: n.failureSummary ?? '' })))
    .filter((f) => !(f.id === 'aria-required-children' && f.at === '.tree-rows' && /not allowed: button\s*$/.test(f.why)))
    .map((f) => `${f.id}: ${f.at}`)
  expect(found, `${where}: axe`).toEqual([])
}

/** the rows the report's tree stands for, mounted or not: its height, the
 *  list's padding off, in rows of the height this pointer gives a row */
async function standing(page: Page): Promise<{ rows: number; leaves: number }> {
  return page.getByTestId('results-tree').evaluate((el, more) => {
    const style = getComputedStyle(el)
    const height = el.getBoundingClientRect().height - parseFloat(style.paddingTop) - parseFloat(style.paddingBottom)
    const row = el.querySelector('.trow')!.getBoundingClientRect().height
    // the capped suite's load-more row stays mounted as a tab stop
    const beside = el.querySelector('.load-more-row') ? more : 0
    return { rows: Math.round((height - beside) / row), leaves: el.querySelectorAll('.trow[aria-level="3"]').length }
  }, MORE_ROW)
}

/** below this width the Tests pane's body is not shown until the run answers
 *  (openspec improve-web-performance, R10) */
const WIDE_TIER = 1024

const treeHeight = (page: Page) =>
  page.getByTestId('results-tree').evaluate((el) => el.getBoundingClientRect().height)

/** call BEFORE the answer: reads the tree's height in the FIRST frame that
 *  shows the Tests pane's body (0 with no row seen in it), so a paint of
 *  fewer rows ahead of the whole tree cannot pass */
async function watchFirstShown(page: Page): Promise<() => Promise<number>> {
  type Watched = Window & { firstShown: Promise<number> }
  await page.evaluate(() => {
    ;(window as unknown as Watched).firstShown = new Promise((done) => {
      const look = () => {
        const body = document.querySelector('[data-testid="pane-panel-tests"] .rp-controls')
        if (!body || getComputedStyle(body).visibility !== 'visible') return void requestAnimationFrame(look)
        const tree = document.querySelector('[data-testid="results-tree"]')
        const row = tree?.querySelector('.trow')
        done(row && getComputedStyle(row).visibility === 'visible' ? tree!.getBoundingClientRect().height : 0)
      }
      look()
    })
  })
  return () => page.evaluate(() => (window as unknown as Watched).firstShown)
}

const report = () => `/spaces/general/projects/${PROJECT}/testruns/${run}/report`
const treeRows = (page: Page) => page.locator('[data-testid="results-tree"] .trow')
/** stands only once the run's own read has answered with failures */
const failuresToggle = (page: Page) => page.getByTestId('quick-failures')

const POSES = [
  { tag: '1440-light', device: { viewport: WIDE }, scheme: 'light' },
  { tag: '1440-dark', device: { viewport: WIDE }, scheme: 'dark' },
  { tag: '390-light', device: { viewport: PHONE, hasTouch: true, isMobile: true }, scheme: 'light' },
  { tag: '390-dark', device: { viewport: PHONE, hasTouch: true, isMobile: true }, scheme: 'dark' },
] as const

for (const pose of POSES) {
  test.describe(`J1, the tree opens to the first failure at ${pose.tag}`, () => {
    test.use(pose.device)
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: pose.scheme, reducedMotion: 'reduce' })
    })

    test("the run's read held", async ({ page, clean }) => {
      const read = await hold(page, new RegExp(`/api/v1/projects/${PROJECT}/testruns/${run}(\\?.*)?$`))
      await page.goto(report())
      // the tree appears once, whole: what stands with its first row is what
      // it opened to. Below the wide tier the Tests pane is blank while the
      // run is read: the rows stand unseen, and the first frame that shows
      // them is read as well
      const blank = pose.device.viewport.width < WIDE_TIER
      const firstRow = treeRows(page).first()
      if (blank) await expect(firstRow).toBeAttached()
      else await expect(firstRow).toBeVisible()
      const arrival = await standing(page)
      await expect(failuresToggle(page), 'the run is still unread').toHaveCount(0)
      expect(read.seen(), "the run's read was asked, and held").toBeGreaterThan(0)
      await shot(page, `j1-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the run's read held, ${pose.tag}`)
      if (blank) {
        const seen = page.locator('[data-testid="pane-panel-tests"] *:visible')
        await expect(seen, 'the pane is blank while the run is read').toHaveCount(0)
      }
      const firstShown = blank ? await watchFirstShown(page) : null

      read.release()
      await expect(failuresToggle(page), 'the run has answered').toHaveCount(1)
      await shot(page, `j1-settled-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the run answered, ${pose.tag}`)
      const settled = await standing(page)

      console.log(`loading · ${pose.tag}: ${arrival.rows} rows on arrival, ${settled.rows} settled`)
      expect(arrival.rows, 'open to the first failure at its first paint').toBe(ARRIVAL_ROWS)
      expect(arrival.leaves, 'down to the leaves').toBeGreaterThan(0)
      expect(settled.rows).toBe(ARRIVAL_ROWS)
      if (firstShown) {
        await expect(firstRow, 'the run has answered: the pane shows').toBeVisible()
        expect(await firstShown(), 'whole at the first frame that shows the pane').toBeCloseTo(await treeHeight(page), 0)
      }
      clean("the run's read held")
    })

    test("the tree's reads held", async ({ page, clean }) => {
      const reads = await hold(page, /\/results\/tree\?/)
      await page.goto(report())
      await expect(failuresToggle(page), 'the run has answered').toHaveCount(1)
      await expect(treeRows(page), 'no row before its read').toHaveCount(0)
      expect(reads.seen(), "the tree's first read was asked, and held").toBeGreaterThan(0)

      reads.release()
      await expect(treeRows(page).first()).toBeVisible()
      const arrival = await standing(page)
      expect(arrival.rows, 'open to the first failure at its first paint').toBe(ARRIVAL_ROWS)
      expect(arrival.rows).toBeGreaterThan(LEVEL_1_ROWS)
      expect(arrival.leaves, 'down to the leaves').toBeGreaterThan(0)
      clean("the tree's reads held")
    })
  })
}
