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
 *
 * J2 (lot 1a, R1 and R2): each list with its first read held draws its head
 * and states nothing it has not read, on a fresh open and after a switch to
 * another project; a first read that fails keeps the head over the error
 * state, the count line's height held and empty, and nothing above the rows'
 * place moves. J3 (R2, R3): the list's first line stands where the
 * placeholder's first row stood. THE FIXTURE is the seeded demo project (it
 * holds no Custom patterns) and a project of its own with one board,
 * `zz-loading`: Manage dashboards reads it, and the switches land on it.
 */
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import AxeBuilder from '@axe-core/playwright'
import type { Locator, Page } from '@playwright/test'
import { test, expect } from './helpers'
import { PHONE, WIDE } from './falseFactsWorld'

const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const SHOTS = process.env.LOADING_SHOTS ?? ''
const COMMIT = process.env.LOADING_COMMIT ?? 'unnamed'
/** for a pair: one instant (ms) both sides read as "now", so that the ages
 *  on a settled screen do not differ between the two runs */
const CLOCK = Number(process.env.LOADING_CLOCK ?? 0)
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

/** the evidence shot (the page, or one element of it): nothing unless the
 *  recipe asked for one */
async function shot(page: Page, name: string, only?: Locator): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  // a beat for what still paints (a wrong screen stays wrong)
  await page.waitForTimeout(700)
  const png = await (only ?? page).screenshot({ path: join(SHOTS, `${name}.png`), animations: 'disabled' })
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

// ── the lists (lot 1a) ───────────────────────────────────────────────────

const DEMO = '/spaces/general/projects/demo'
/** the dashboards' own project: one board, so Manage opens with a group */
const BOARDS = 'zz-loading'

async function seedBoard(): Promise<void> {
  const send = (path: string, body: unknown) =>
    fetch(`${BASE}${path}`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify(body) })
  const made = await send('/api/v1/projects', { name: BOARDS })
  if (![200, 201, 409].includes(made.status)) throw new Error(`the project ${BOARDS}: ${made.status}`)
  const res = await fetch(`${BASE}/api/v1/projects/${BOARDS}/dashboards`)
  if (((await res.json()) as { data?: unknown[] }).data?.length) return
  const board = await send(`/api/v1/projects/${BOARDS}/dashboards`, {
    name: 'Loading board',
    scope: 'project',
    doc: { version: 2, name: 'Loading board', widgets: [] },
  })
  if (board.status !== 201) throw new Error(`the board of ${BOARDS}: ${board.status}`)
}

interface List {
  name: string
  url: string
  /** the reads a list's numbers and rows come from */
  reads: RegExp
  /** the view's own root: the shell around it is not read */
  root: string
  /** the column the placeholder and the list stand in */
  column: string
  title: string
  /** by test id or by button name: stands before the list has answered */
  verbs: Array<{ testid: string } | { button: string }>
  /** the filter field, where the list has one */
  filter: boolean
  /** every element that states a count in a pill, a chip or a tab */
  pills: string
  /** the list's first line: a row, or the heading it opens with */
  first: string
  /** J3 reads both tops from this element: Manage dashboards sits under
   * the dashboard tab strip, which holds its height while the boards
   * load, so both are read from the strip's top */
  from?: string
  /** the reads of another project held across a switch to it, after
   * `/api/v1/projects/{p}/`; absent where the switch is not read */
  switched?: string
  /** the verb that opens the overview's sheet on a phone */
  sheet?: string
}

const LISTS: List[] = [
  {
    name: 'runs',
    url: `${DEMO}/testruns`,
    reads: /\/api\/v1\/projects\/demo\/testruns(\?.*)?$/,
    root: '.testruns',
    column: '.testruns',
    title: 'Test runs',
    verbs: [{ testid: 'live-auto' }, { testid: 'manual-refresh' }],
    filter: true,
    pills: '.rp-sbtn',
    first: '.testruns thead tr, .testruns li.tor-list-row',
    switched: 'testruns',
  },
  {
    name: 'cases',
    url: `${DEMO}/testcases`,
    reads: /\/api\/v1\/projects\/demo\/testcases(\/counters)?(\?.*)?$/,
    root: '[data-testid="cases-view"]',
    column: '.cases .pane.list',
    title: 'Test cases',
    verbs: [{ testid: 'cases-overview-btn' }],
    filter: true,
    pills: '.rp-sbtn',
    first: '[data-testid="cases-list"] ul.rows > li',
    sheet: 'cases-overview-btn',
    switched: 'testcases(/counters)?',
  },
  {
    name: 'defects',
    url: `${DEMO}/defects`,
    reads: /\/api\/v1\/projects\/demo\/(defects|triage\/queue|mutes)(\?.*)?$/,
    root: '[data-testid="defect-list"]',
    column: '.def-body',
    title: 'Defects',
    verbs: [{ testid: 'registry-refresh' }, { testid: 'registry-menu' }],
    filter: true,
    pills: '.chipbtn',
    first: '[data-testid="registry-list"] > *',
    sheet: 'registry-overview-btn',
    switched: '(defects|triage/queue|mutes)',
  },
  {
    name: 'milestones',
    url: `${DEMO}/milestones`,
    reads: /\/api\/v1\/projects\/demo\/milestones(\?.*)?$/,
    root: '[data-testid="milestones-view"]',
    column: '[data-testid="milestones-view"]',
    title: 'Milestones',
    verbs: [{ testid: 'rederive-toggle' }, { testid: 'milestone-create-toggle' }],
    filter: false,
    // the Unassigned tab counts its own read, which is not held
    pills: '[data-testid="milestones-tab-list"]',
    first: '[data-testid="milestones-view"] thead tr, [data-testid="milestones-view"] .body li',
    // the list, and the runs the Unassigned badge counts
    switched: '(milestones|testruns)',
  },
  {
    name: 'projects',
    url: '/projects',
    reads: /\/api\/v1\/projects(\?.*)?$/,
    root: '[data-testid="projects-view"]',
    column: '[data-testid="projects-view"]',
    title: 'Projects',
    verbs: [{ button: 'New project' }],
    filter: false,
    pills: '.tab-count',
    first: '[data-testid="projects-view"] li.tor-list-row',
  },
  {
    name: 'manage',
    url: `/spaces/general/projects/${BOARDS}/dashboards/manage`,
    reads: new RegExp(`/api/v1/projects/${BOARDS}/dashboards(/templates)?(\\?.*)?$`),
    root: '[data-testid="dashboards-manage"]',
    column: '.dash-shell',
    title: 'Dashboards',
    verbs: [{ button: 'New dashboard' }],
    filter: false,
    pills: '.grp-h',
    first: '[data-testid="dashboards-manage"] .grp-h',
    from: '.dtabs-wrap',
  },
]

/** the head of a list: its title, its verbs and its filter, which takes input */
async function headStands(page: Page, list: List): Promise<void> {
  const root = page.locator(list.root)
  await expect.soft(root.getByRole('heading', { level: 1, name: list.title }), 'the title').toBeVisible({ timeout: 2000 })
  for (const v of list.verbs) {
    const verb = 'testid' in v ? root.getByTestId(v.testid) : root.getByRole('button', { name: v.button })
    await expect.soft(verb.first(), `the verb ${JSON.stringify(v)}`).toBeVisible({ timeout: 2000 })
  }
  if (list.filter) {
    await expect.soft(root.locator('.tor-filter-bar input').first(), 'the filter takes input').toBeEditable({ timeout: 2000 })
  }
}

/** nothing under `root` states what an unanswered read holds: no zero, no
 *  "No … yet", no number in a pill's text, name or title, no count line */
async function claimsNothing(root: Locator, pills: string, where: string): Promise<void> {
  const text = await root.innerText()
  expect.soft(text, `${where}: no zero`).not.toMatch(/(?<![\w.:/#-])0(?![\w.:/%-])/)
  expect.soft(text, `${where}: no "No … yet"`).not.toMatch(/\bNo\b[^\n]*\byet\b/)
  expect.soft(text, `${where}: no "Nothing"`).not.toContain('Nothing ')
  const said = await root.locator(pills).evaluateAll((els) =>
    els.map((el) =>
      [el, ...el.querySelectorAll('*')]
        .flatMap((e) => [e.getAttribute('aria-label'), e.getAttribute('title')])
        .concat(el.textContent)
        .filter(Boolean)
        .join(' | '),
    ),
  )
  expect.soft(said.filter((s) => /\d/.test(s)), `${where}: no number in a pill`).toEqual([])
  await expect.soft(root.locator('[data-testid="tor-page-header-count"], [data-testid="tor-pane-header-count"]'), `${where}: no count line`).toHaveCount(0, { timeout: 100 })
}

/** where the count line and the rows' place stand: the held line's height (0
 *  when none stands) and the top of the placeholder or of the error state */
async function placeOf(page: Page, list: List, rows: '.tor-skeleton' | '[role="alert"]'): Promise<{ line: number; top: number }> {
  const line = page.locator(list.root).locator('[data-testid="tor-page-header-counting"], [data-testid="tor-pane-header-counting"]')
  const height = (await line.count()) ? (await line.first().boundingBox())!.height : 0
  // an element the base build does not draw reads NaN, never a wait: its cell
  // reds AFTER the pair's shot, not before it
  const at = page.locator(`${list.column} ${rows}`).first()
  return { line: height, top: (await at.count()) ? (await at.boundingBox())!.y : NaN }
}

/** the first box of a selector inside a column: left, top and width */
const boxOf = async (page: Page, selector: string) => {
  const box = (await page.locator(selector).first().boundingBox())!
  return { left: box.x, top: box.y, width: box.width }
}

/** the shell's project switcher, to `project` */
async function switchProject(page: Page, project: string): Promise<void> {
  await page.getByTestId('project-switcher').click()
  await page.locator('.tor-switcher-menu').getByText(project, { exact: true }).click()
  await expect(page).toHaveURL(new RegExp(`/projects/${project}/`))
}

/** the overview's sheet on a phone claims nothing either */
async function sheetClaimsNothing(page: Page, list: List, name: string): Promise<void> {
  const verb = page.getByTestId(list.sheet!)
  if (!(await verb.isVisible())) return
  await verb.click()
  const sheet = page.getByRole('dialog')
  await expect(sheet).toBeVisible()
  await shot(page, name)
  if (SHOTS) await axeClean(page, name)
  await claimsNothing(sheet, list.pills, `${list.name}'s overview`)
}

/** the top of the first visible match inside `column`: in page pixels,
 * or below the column's `from` element where one is named */
const topOf = (page: Page, column: string, selector: string, from?: string) =>
  page.locator(column).evaluate((el, q) => {
    const tops = [...el.querySelectorAll(q.selector)]
      .map((e) => e.getBoundingClientRect())
      .filter((r) => r.height > 0)
      .map((r) => r.top)
    const base = q.from ? el.querySelector(q.from)?.getBoundingClientRect().top : 0
    return tops.length && base !== undefined ? Math.min(...tops) - base : null
  }, { selector, from })

for (const pose of POSES) {
  const phone = pose.device.viewport.width < WIDE_TIER

  test.describe(`J2, a list states nothing it has not read at ${pose.tag}`, () => {
    test.use(pose.device)
    test.beforeAll(seedBoard)
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: pose.scheme, reducedMotion: 'reduce' })
      if (CLOCK) await page.clock.setFixedTime(CLOCK)
    })

    for (const list of LISTS) {
      test(`${list.name}: the first read held`, async ({ page, clean }) => {
        const reads = await hold(page, list.reads)
        await page.goto(list.url)
        await expect(page.locator(`${list.column} .skel`).first(), 'the placeholder stands').toBeVisible()
        expect(reads.seen(), 'the read was asked, and held').toBeGreaterThan(0)
        await shot(page, `j2-${list.name}-${pose.tag}`)
        if (SHOTS) await axeClean(page, `${list.name} held, ${pose.tag}`)

        await headStands(page, list)
        await claimsNothing(page.locator(list.root), list.pills, list.name)
        if (phone && list.sheet) await sheetClaimsNothing(page, list, `j2-${list.name}-overview-${pose.tag}`)
        reads.release()
        clean(`${list.name} held`)
      })
    }

    for (const list of LISTS.filter((l) => l.switched)) {
      test(`${list.name}: switched to another project, its reads held`, async ({ page, clean }) => {
        await page.goto(list.url)
        await expect(page.locator(list.first).first(), "demo's list").toBeVisible()
        await expect(page.locator(`${list.column} .skel`)).toHaveCount(0)
        const reads = await hold(page, new RegExp(`/api/v1/projects/${BOARDS}/${list.switched}(\\?.*)?$`))
        await switchProject(page, BOARDS)
        await expect.poll(reads.seen, 'the new project was asked, and held').toBeGreaterThan(0)
        await page.waitForTimeout(500)
        await shot(page, `j2-${list.name}-switched-${pose.tag}`)
        if (SHOTS) await axeClean(page, `${list.name} switched, ${pose.tag}`)

        await headStands(page, list)
        const pills = list.name === 'milestones' ? '[data-testid^="milestones-tab-"]' : list.pills
        await claimsNothing(page.locator(list.root), pills, `${list.name} switched`)
        await expect.soft(page.locator(list.first), 'no row of the former project').toHaveCount(0, { timeout: 100 })
        await expect.soft(page.locator(`${list.column} .skel`).first(), 'the placeholder stands').toBeVisible({ timeout: 100 })
        await expect
          .soft(page.locator(list.root).locator('[data-testid="tor-page-header-counting"], [data-testid="tor-pane-header-counting"]'), 'the count line is held')
          .toHaveCount(1, { timeout: 100 })
        if (list.name === 'cases') {
          await expect.soft(page.locator(list.root), "no age of the former project's cases").not.toContainText('freshest', { timeout: 100 })
          await expect.soft(page.locator(`${list.root} .attn-row`), 'no case of the former project').toHaveCount(0, { timeout: 100 })
        }
        if (phone && list.sheet) await sheetClaimsNothing(page, list, `j2-${list.name}-switched-overview-${pose.tag}`)
        reads.release()
        clean(`${list.name} switched`)
      })
    }

    for (const list of LISTS) {
      test(`${list.name}: the first read fails and nothing above the rows' place moves`, async ({ page }) => {
        let fail!: () => void
        const gate = new Promise<void>((r) => (fail = r))
        await page.route(list.reads, async (route) => {
          await gate
          await route
            .fulfill({ status: 500, contentType: 'application/json', body: '{"message":"staged failure"}' })
            .catch(() => {})
        })
        await page.goto(list.url)
        await expect(page.locator(`${list.column} .skel`).first()).toBeVisible()
        await page.waitForTimeout(500)
        const held = await placeOf(page, list, '.tor-skeleton')

        fail()
        const alert = page.locator(`${list.column} [role="alert"]`).first()
        // the shot before the claim: a build that draws no error state still
        // leaves the pair its picture
        await alert.waitFor({ timeout: 4000 }).catch(() => {})
        await page.waitForTimeout(700)
        await shot(page, `j2-${list.name}-unread-${pose.tag}`)
        await expect(alert).toBeVisible()
        if (SHOTS) await axeClean(page, `${list.name} unread, ${pose.tag}`)
        const failed = await placeOf(page, list, '[role="alert"]')

        console.log(`loading · ${list.name} ${pose.tag} failed: line ${held.line} → ${failed.line}, rows' place ${held.top.toFixed(1)} → ${failed.top.toFixed(1)}`)
        expect(held.line, 'the count line is held while loading').toBeGreaterThan(0)
        expect.soft(failed.line, "the count line keeps its height").toBeCloseTo(held.line, 0)
        expect.soft(Math.abs(failed.top - held.top), `the error state stands where the rows go (${held.top} → ${failed.top})`).toBeLessThanOrEqual(2)
        await expect.soft(page.locator(list.root).locator('[data-testid$="-header-counting"] .tor-shimmer'), 'the line is empty').toHaveCount(0, { timeout: 100 })
        await headStands(page, list)
        await claimsNothing(page.locator(list.root), list.pills, `${list.name} failed`)
      })
    }

    test('defects: the first reads answered 500', async ({ page }) => {
      const defects = LISTS.find((l) => l.name === 'defects')!
      const failed = { status: 500, contentType: 'application/json', body: '{"message":"staged failure"}' }
      await page.route(defects.reads, (route) => route.fulfill(failed))
      // an outage takes the lane's own section too: the page still says it once
      await page.route(/\/api\/v1\/projects\/demo\/custom-patterns(\/plugin-opt-ins)?(\?.*)?$/, (route) => route.fulfill(failed))
      await page.goto(defects.url)
      const retry = page.getByRole('button', { name: 'Retry' })
      await expect(retry.first()).toBeVisible()
      await shot(page, `j2-defects-failed-${pose.tag}`)
      if (SHOTS) await axeClean(page, `defects failed, ${pose.tag}`)
      await headStands(page, defects)
      await expect.soft(page.locator(`${defects.column} [role="alert"]`), 'one error state in the column').toHaveCount(1)
      await expect.soft(page.getByTestId('custom-patterns-section'), 'no second failure line beside it').toHaveCount(0)
      await claimsNothing(page.locator(defects.root), defects.pills, 'defects failed')
    })
  })

  test.describe(`J3, the list lands where its placeholder stood at ${pose.tag}`, () => {
    test.use(pose.device)
    test.beforeAll(seedBoard)
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: pose.scheme, reducedMotion: 'reduce' })
      if (CLOCK) await page.clock.setFixedTime(CLOCK)
    })

    for (const list of LISTS) {
      test(`${list.name}: the first line`, async ({ page, clean }) => {
        const reads = await hold(page, list.reads)
        await page.goto(list.url)
        await expect(page.locator(`${list.column} .skel`).first()).toBeVisible()
        await page.waitForTimeout(500)
        const before = await topOf(page, list.column, '.skel-row', list.from)
        await shot(page, `j3-${list.name}-held-${pose.tag}`)
        // Manage dashboards: the tab strip above the page holds its height
        const strip = page.locator('.dtabs-wrap')
        const stripHeld = list.from ? (await strip.boundingBox())!.height : 0
        if (list.from) await shot(page, `j3-${list.name}-strip-held-${pose.tag}`, strip)
        // Projects from 1024 up: the placeholder is the cards' shape
        const cards = list.name === 'projects' && !phone
        const slot = cards ? await boxOf(page, `${list.column} .skel-row`) : null
        const drawn = page.locator(`${list.column} .tor-skeleton`)
        const shape = cards && (await drawn.count()) ? await drawn.getAttribute('data-shape') : null

        reads.release()
        await expect(page.locator(list.first).first()).toBeVisible()
        await expect(page.locator(`${list.column} .skel`)).toHaveCount(0)
        await page.waitForTimeout(700)
        const after = await topOf(page, list.column, list.first, list.from)
        await shot(page, `j3-${list.name}-settled-${pose.tag}`)
        if (list.name === 'defects') await expect(page.getByTestId('custom-patterns-section'), 'a project without patterns').toHaveCount(0)

        console.log(`loading · ${list.name} ${pose.tag}: placeholder ${before?.toFixed(1)}, list ${after?.toFixed(1)}`)
        expect(before, 'the placeholder has a row').not.toBeNull()
        if (list.from) {
          const stripSettled = (await strip.boundingBox())!.height
          console.log(`loading · ${list.name} ${pose.tag}: strip ${stripHeld} → ${stripSettled}`)
          expect.soft(Math.abs(stripSettled - stripHeld), `the tab strip moved (${stripHeld} → ${stripSettled})`).toBeLessThanOrEqual(1)
        }
        if (slot) {
          const card = await boxOf(page, list.first)
          expect.soft(shape, 'the placeholder draws cards').toBe('cards')
          for (const side of ['left', 'top', 'width'] as const) {
            expect.soft(Math.abs(card[side] - slot[side]), `the first card's ${side} (${slot[side]} → ${card[side]})`).toBeLessThanOrEqual(2)
          }
        }
        expect(Math.abs(after! - before!), `the first line moved (${before} → ${after})`).toBeLessThanOrEqual(2)
        clean(`${list.name}'s first line`)
      })
    }
  })
}
