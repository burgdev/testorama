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
 *
 * J4 (lot 1b, R5): a run whose detail is held, then answered 500, is named by
 * its short id in the trail and the selectors, never by its full id, and its
 * switcher draws no dot. J5 (R1): a space's counter bar waits for every
 * member; its head and its error state keep their place. J6 (R1): Settings
 * says "No projects yet" and "No spaces visible" only of a list it has read.
 * R3: the test case page and the four parts of one attribute each draw their
 * own shape. THE FIXTURE is the seeded demo project and its two nightly runs.
 *
 * J7 (lot 2, R6): the trend held, the overview's heading, times and totals
 * stand and the trend's card alone waits, at its own height. J8 (R6): below
 * 1024 the failed tests hold the height of their two-line rows, so the tree
 * does not move when they land. J9 (R1, R6): a defect whose reads are held
 * shows the detail's shape, its pager states no number and no sentence
 * stands. J10 (R1, R6): the report's first reads held, its status pills hold
 * no number, say "loading" and take no click; a test named by the address
 * shows the detail's skeleton from the first frame, never "resolving".
 * THE FIXTURE is the demo project's runs and first defect, and the run of
 * 600 results.
 *
 * J11 (lot 3, R1 and R3): both comparisons held, and the two other modes of
 * the unified one: no chip holds a number, each says "loading" and takes no
 * click; the pairs' places hold two-line rows; a failed read states no
 * number either. J12 (lot 3, R3): from the dashboards' address to a held
 * board, one board-shaped placeholder's cards stand at every step and no
 * sentence does; a failed read is the house error state with Retry. THE
 * FIXTURE is the demo's two nightly runs, a project of its own with one
 * confirmed defect, `zz-compare` (two finished runs and no board: the
 * default board's), one with a board of widgets, `zz-board`, and one with
 * an empty board, `zz-empty`.
 */
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import AxeBuilder from '@axe-core/playwright'
import type { APIRequestContext, Locator, Page } from '@playwright/test'
import { test, expect } from './helpers'
import { mkRun, PHONE, WIDE } from './falseFactsWorld'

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
async function hold(page: Page, url: RegExp | ((url: URL) => boolean)): Promise<{ release: () => void; seen: () => number }> {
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

/** as `hold`, the answer's tests each given an error line where the fixture
 *  has none: the rows that land are two lines high */
async function holdWithErrorLines(page: Page, url: (url: URL) => boolean): Promise<{ release: () => void; seen: () => number }> {
  let open!: () => void
  const gate = new Promise<void>((r) => (open = r))
  let seen = 0
  await page.route(url, async (route) => {
    seen++
    await gate
    const response = await route.fetch()
    const json = (await response.json()) as { data: Array<{ message?: string }> }
    for (const row of json.data) row.message ||= 'AssertionError: expected status 200, got 500'
    await route.fulfill({ response, json }).catch(() => {})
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
  expect.soft(found, `${where}: axe`).toEqual([])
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
async function placeOf(page: Page, list: Pick<List, 'root' | 'column'>, rows: '.tor-skeleton' | '[role="alert"]'): Promise<{ line: number; top: number }> {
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
        // and the screen is reached: the answer takes the placeholder's place
        // (the phone's overview sheet, opened above, covers the list: the
        // count is of the document, not of what is visible)
        await expect(page.locator(`${list.column} .skel`), 'the answered list, no placeholder').toHaveCount(0)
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

// ── the shell and the detail pages (lot 1b) ──────────────────────────────

const getData = async <T>(path: string): Promise<T[]> => {
  const res = await fetch(`${BASE}${path}`)
  if (!res.ok) throw new Error(`${path}: ${res.status}`)
  return ((await res.json()) as { data?: T[] }).data ?? []
}

/** the demo's two nightly runs (the comparison's sides) and one of its cases */
async function demoWorld(): Promise<{ current: string; base: string; testcase: string }> {
  const runs = await getData<{ id: string; externalRef?: string }>('/api/v1/projects/demo/testruns?limit=100')
  const byRef = (ref: string) => {
    const id = runs.find((r) => r.externalRef === ref)?.id
    if (!id) throw new Error(`${ref} is not on the server after its seed`)
    return id
  }
  const cases = await getData<{ id: string }>('/api/v1/projects/demo/testcases?limit=1&sort=name')
  if (!cases[0]) throw new Error('demo holds no test case')
  return { current: byRef('ci-nightly#2'), base: byRef('ci-nightly#1'), testcase: cases[0].id }
}

/** a route whose answers wait until fail(), and are then 500 */
async function holdThenFail(page: Page, url: RegExp): Promise<() => void> {
  let open!: () => void
  const gate = new Promise<void>((r) => (open = r))
  await page.route(url, async (route) => {
    await gate
    await route
      .fulfill({ status: 500, contentType: 'application/json', body: '{"message":"staged failure"}' })
      .catch(() => {})
  })
  return open
}

/** away from a page with reads still held: leaving first cancels them. A
 *  route dropped while its request waits lets the request through, and its
 *  answer would serve the next open from the cache */
async function leave(page: Page): Promise<void> {
  await page.goto('about:blank')
  await page.unrouteAll({ behavior: 'ignoreErrors' })
}

/** every read of a Settings page answered and drawn */
async function settingsSettled(page: Page): Promise<void> {
  await page.waitForLoadState('networkidle')
  await expect(page.locator('.settings-body .skel')).toHaveCount(0)
}

const FULL_RUN_ID = /run_[0-9a-z]{26}/i
const shortRun = (id: string) => `RUN-${id.slice(-7).toUpperCase()}`
const SHELL_AND_SELECTORS = 'header.topbar, [data-testid="run-switcher"]'

/** every text and accessible name the shell and the selectors hold (a title
 *  attribute is where the full id belongs, so no title is read) */
const spoken = (page: Page) =>
  page.locator(SHELL_AND_SELECTORS).evaluateAll((els) =>
    els.flatMap((el) =>
      [el, ...el.querySelectorAll('*')].flatMap((e) =>
        [e.getAttribute('aria-label'), ...[...e.childNodes].filter((n) => n.nodeType === 3).map((n) => n.textContent)]
          .map((t) => (t ?? '').trim())
          .filter(Boolean),
      ),
    ),
  )

/** what an unread run may say: its short id, never the full one, no dot.
 *  `ids` are the runs the page's switchers stand for, in their order */
async function namesUnread(page: Page, ids: string[], where: string): Promise<void> {
  const said = await spoken(page)
  expect.soft(said.filter((t) => FULL_RUN_ID.test(t)), `${where}: no full run id`).toEqual([])
  const switchers = page.locator('[data-testid="run-switcher"]')
  await expect.soft(switchers, `${where}: the switchers`).toHaveCount(ids.length)
  for (const [i, id] of ids.entries()) {
    const sw = switchers.nth(i)
    await expect.soft(sw, `${where}: the short id`).toHaveText(shortRun(id), { timeout: 100 })
    await expect.soft(sw, `${where}: the short id in the name`).toHaveAccessibleName(new RegExp(`: ${shortRun(id)}$`), { timeout: 100 })
    await expect.soft(sw, `${where}: the full id in the title`).toHaveAttribute('title', new RegExp(id), { timeout: 100 })
    await expect.soft(sw.locator('.rs-dot'), `${where}: no dot for a run not read`).toHaveCount(0, { timeout: 100 })
  }
}

/** in a comparison something follows each run's name: the selectors and the
 *  trail's link end where their words do */
async function noHole(page: Page, where: string): Promise<void> {
  const holes = await page.locator('[data-testid="run-switcher"], [data-testid="crumb-compare-run"]').evaluateAll((els) =>
    els.map((el) => {
      // the last thing drawn: the selector's caret, the link's own words
      const words = document.createRange()
      words.selectNodeContents(el.querySelector('.crumb-label') ?? el)
      const drawn = el.querySelector('svg') ?? words
      const end = drawn.getBoundingClientRect().right
      if (!end) throw new Error('nothing measured')
      return Math.round(el.getBoundingClientRect().right - end)
    }),
  )
  expect.soft(Math.max(...holes), `${where}: no hole after a run's name (${holes.join(', ')} px)`).toBeLessThanOrEqual(10)
}

interface SpaceMember {
  id: string
  spaceId?: string
  kind?: string
  testruns: number
}
/** the members of the general space, and the sum of their latest runs */
async function generalSpace(): Promise<{ members: number; total: number }> {
  const projects = (await getData<SpaceMember>('/api/v1/projects')).filter((p) => !p.spaceId)
  let total = 0
  let counted = 0
  for (const p of projects) {
    const [newest] = await getData<{ counters: { total: number } }>(`/api/v1/projects/${p.id}/testruns?limit=1&order=created:desc`)
    total += newest?.counters.total ?? 0
    if (newest || (p.kind !== 'virtual' && p.testruns === 0)) counted++
  }
  return { members: counted, total }
}

const SPACE = { root: '[data-testid="space-landing"]', column: '[data-testid="space-landing"]' }
const PROJECTS_READ = /\/api\/v1\/projects(\?.*)?$/
const SPACES_READ = /\/api\/v1\/admin\/spaces(\?.*)?$/
const emptyList = { status: 200, contentType: 'application/json', body: '{"data":[]}' }

/** the parts that are no table, and the shape each placeholder draws */
const SHAPED = [
  { name: 'testcase', shape: 'detail', url: (c: string) => `${DEMO}/testcases/${c}`, reads: /\/api\/v1\/projects\/demo\/testcases\/[^/]+\/results\?/, at: '.cdetail' },
  { name: 'description', shape: 'lines', url: (c: string) => `${DEMO}/testcases/${c}?tab=metadata`, reads: /\/api\/v1\/projects\/demo\/testcases\/[^/]+\/description(\?.*)?$/, at: '[data-testid="case-description-card"]' },
  { name: 'metrics', shape: 'lines', url: (c: string) => `${DEMO}/testcases/${c}?tab=metrics`, reads: /\/api\/v1\/projects\/demo\/metrics(\?.*)?$/, at: '[data-testid="case-metrics-tab"]' },
  { name: 'resolution-policy', shape: 'lines', url: () => '/settings?scope=global&section=defects', reads: /\/api\/v1\/admin\/triage\/resolution-policy(\?.*)?$/, at: '.settings-body' },
  { name: 'detection-policy', shape: 'lines', url: () => '/settings?scope=project&project=demo&section=detection-policy', reads: /\/api\/v1\/projects\/demo\/detection-policy(\?.*)?$/, at: '.settings-body' },
] as const

for (const pose of POSES) {
  test.describe(`lot 1b at ${pose.tag}`, () => {
    test.use(pose.device)
    test.beforeAll(seedBoard)
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: pose.scheme, reducedMotion: 'reduce' })
      if (CLOCK) await page.clock.setFixedTime(CLOCK)
    })

    for (const route of ['report', 'compare'] as const) {
      test(`J4, ${route}: a run that is not read is named by its short id`, async ({ page }) => {
        const world = await demoWorld()
        const ids = route === 'report' ? [world.current] : [world.base, world.current]
        const detail = new RegExp(`/api/v1/projects/demo/testruns/(${ids.join('|')})(\\?.*)?$`)
        const url =
          route === 'report'
            ? `${DEMO}/testruns/${world.current}/report`
            : `${DEMO}/testruns/${world.current}/compare?base=${world.base}`
        const switchers = page.locator('[data-testid="run-switcher"]')

        for (const end of ['held', 'failed'] as const) {
          await leave(page)
          const fail = await holdThenFail(page, detail)
          await page.goto(url)
          await expect(switchers).toHaveCount(ids.length)
          // the comparison names its base once its pairs have answered
          await expect.poll(async () => (await switchers.allInnerTexts()).filter((t) => t.trim()).length).toBe(ids.length)
          if (end === 'failed') {
            const answered = page.waitForResponse((r) => detail.test(r.url()))
            fail()
            await answered
            await page.waitForTimeout(500)
          }
          await shot(page, `j4-${route}-${end}-${pose.tag}`)
          if (SHOTS) await axeClean(page, `${route} ${end}, ${pose.tag}`)
          await namesUnread(page, ids, `${route} ${end}`)
          const link = page.getByTestId('crumb-compare-run')
          // the report's trail ends in the short id: it stands in the room a
          // long name may take, so the top bar does not wrap when it lands
          if (route === 'report' && pose.device.viewport.width >= WIDE_TIER) {
            expect.soft((await switchers.last().boundingBox())!.width, `${end}: the switcher's room`).toBeCloseTo(260, 0)
          }
          if (route === 'compare') await noHole(page, end)
          if (route === 'compare' && (await link.count())) {
            await expect.soft(link, `${end}: the trail's short id`).toHaveText(shortRun(world.current), { timeout: 100 })
            await expect.soft(link, `${end}: the trail's title`).toHaveAttribute('title', new RegExp(world.current), { timeout: 100 })
          }
        }

        // released, the run has its name and its dot
        await leave(page)
        await page.goto(url)
        const current = switchers.last()
        await expect(current).toHaveText('ci-nightly#2')
        await expect(current.locator('.rs-dot')).toHaveCount(1)
        // a live stream keeps the network busy: the screen is waited for
        await expect(page.locator('.skel')).toHaveCount(0)
        await expect(page.getByText('Loading run overview')).toHaveCount(0)
        await shot(page, `j4-${route}-settled-${pose.tag}`)
      })
    }

    for (const route of ['report', 'compare'] as const) {
      test(`J4, ${route}: a run read without a name shows its whole short id`, async ({ page }) => {
        const world = await demoWorld()
        await page.route(new RegExp(`/api/v1/projects/demo/testruns/(${world.current}|${world.base})(\\?.*)?$`), async (r) => {
          const response = await r.fetch()
          const json = await response.json()
          Object.assign(json.data, { title: '', externalRef: '' })
          await r.fulfill({ response, json })
        })
        await page.goto(`${DEMO}/testruns/${world.current}/${route === 'report' ? 'report' : `compare?base=${world.base}`}`)
        const current = page.locator('[data-testid="run-switcher"]').last()
        await expect(current.locator('.rs-dot'), 'the run is read').toHaveCount(1)
        await expect(current).toHaveText(shortRun(world.current))
        const cut = await current.locator('.rs-trigger-name').evaluate((el) => el.scrollWidth - el.clientWidth)
        expect.soft(cut, 'the short id is cut').toBeLessThanOrEqual(0)
        if (route === 'compare') await noHole(page, 'read without a name')
      })
    }

    test("J5: a member held, no counter bar; released, the whole sum", async ({ page, clean }) => {
      const whole = await generalSpace()
      const slow = await hold(page, /\/api\/v1\/projects\/demo\/testruns\?limit=1&/)
      await page.goto('/spaces/general')
      const space = page.getByTestId('space-landing')
      const rolled = async () => (await space.locator('.roll-n').allInnerTexts()).reduce((n, t) => n + Number(t), 0)
      await expect.poll(rolled, 'every other member is read').toBe(whole.members - 1)
      expect(slow.seen(), 'the slow member was asked, and held').toBeGreaterThan(0)
      await shot(page, `j5-member-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `a member held, ${pose.tag}`)
      await expect.soft(space.locator('.counters'), 'no counter bar').toHaveCount(0, { timeout: 100 })
      const firstMember = space.getByTestId('space-member').first()
      const before = (await firstMember.boundingBox())!.y

      slow.release()
      await expect.poll(rolled).toBe(whole.members)
      await expect(space.locator('.counters')).toHaveAccessibleName(new RegExp(`^Run totals: ${whole.total} total`))
      await shot(page, `j5-settled-${pose.tag}`)
      const after = (await firstMember.boundingBox())!.y
      console.log(`loading · space ${pose.tag} members: ${before.toFixed(1)} → ${after.toFixed(1)}`)
      expect(Math.abs(after - before), `the members moved when the bar landed (${before} → ${after})`).toBeLessThanOrEqual(2)
      clean('a member released')
    })

    // a narrow window where the bar takes a line of its own and a place of no
    // width would not
    test('J5: at 600 px the members stay where they stood when the bar lands', async ({ page, clean }) => {
      await page.setViewportSize({ width: 600, height: 900 })
      const whole = await generalSpace()
      const slow = await hold(page, /\/api\/v1\/projects\/demo\/testruns\?limit=1&/)
      await page.goto('/spaces/general')
      const space = page.getByTestId('space-landing')
      const rolled = async () => (await space.locator('.roll-n').allInnerTexts()).reduce((n, t) => n + Number(t), 0)
      await expect.poll(rolled, 'every other member is read').toBe(whole.members - 1)
      const firstMember = space.getByTestId('space-member').first()
      const before = (await firstMember.boundingBox())!.y
      slow.release()
      await expect(space.locator('.counters')).toHaveCount(1)
      await expect.poll(rolled).toBe(whole.members)
      const after = (await firstMember.boundingBox())!.y
      console.log(`loading · space 600 ${pose.tag} members: ${before.toFixed(1)} → ${after.toFixed(1)}`)
      expect(Math.abs(after - before), `the members moved when the bar landed (${before} → ${after})`).toBeLessThanOrEqual(2)
      clean('a member released at 600')
    })

    test('J5: a space on a slow line, then unread: the head keeps its place', async ({ page }) => {
      const fail = await holdThenFail(page, PROJECTS_READ)
      await page.goto('/spaces/general')
      const space = page.getByTestId('space-landing')
      await expect(space.locator('.skel').first()).toBeVisible()
      await page.waitForTimeout(500)
      await shot(page, `j5-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the space held, ${pose.tag}`)
      await expect.soft(space.locator('.tor-skeleton'), 'rows, as the members are').toHaveAttribute('data-shape', 'rows', { timeout: 100 })
      await claimsNothing(space, '.roll', 'the space held')
      await expect.soft(space, 'no empty space claimed').not.toContainText('No projects', { timeout: 100 })
      const held = await placeOf(page, SPACE, '.tor-skeleton')

      fail()
      const alert = space.locator('[role="alert"]').first()
      await alert.waitFor({ timeout: 4000 }).catch(() => {})
      await page.waitForTimeout(500)
      await shot(page, `j5-unread-${pose.tag}`)
      await expect(alert).toBeVisible()
      if (SHOTS) await axeClean(page, `the space unread, ${pose.tag}`)
      const failed = await placeOf(page, SPACE, '[role="alert"]')
      console.log(`loading · space ${pose.tag} failed: line ${held.line} → ${failed.line}, rows' place ${held.top.toFixed(1)} → ${failed.top.toFixed(1)}`)
      expect.soft(held.line, 'the count line is held while loading').toBeGreaterThan(0)
      expect.soft(failed.line, 'the count line keeps its height').toBeCloseTo(held.line, 0)
      expect.soft(Math.abs(failed.top - held.top), `the error state stands where the rows go (${held.top} → ${failed.top})`).toBeLessThanOrEqual(2)
    })

    test('J6: Settings, the project list held, then empty, then unread', async ({ page }) => {
      const read = await hold(page, PROJECTS_READ)
      await page.goto('/settings?scope=project')
      const settings = page.locator('section.settings')
      await expect(page.getByTestId('settings-project-select')).toBeVisible()
      await page.waitForTimeout(500)
      expect(read.seen(), 'the list was asked, and held').toBeGreaterThan(0)
      await shot(page, `j6-projects-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `Settings, the projects held, ${pose.tag}`)
      await expect.soft(settings, 'neither the select nor the guidance').not.toContainText('No projects yet', { timeout: 100 })
      await expect.soft(settings.locator('.settings-body .skel'), "the section's place").toBeVisible({ timeout: 100 })
      read.release()
      await settingsSettled(page)
      await shot(page, `j6-projects-settled-${pose.tag}`)

      await leave(page)
      await page.route(PROJECTS_READ, (route) => route.fulfill(emptyList))
      await page.goto('/settings?scope=project')
      await expect(page.getByTestId('settings-project-select'), 'the select says none').toContainText('No projects yet')
      await expect(settings.locator('.settings-body'), 'the guidance says none').toContainText('No projects yet')

      await leave(page)
      const fail = await holdThenFail(page, PROJECTS_READ)
      await page.goto('/settings?scope=project')
      await expect(page.getByTestId('settings-project-select')).toBeVisible()
      fail()
      const alert = settings.locator('.settings-body [role="alert"]')
      await alert.waitFor({ timeout: 4000 }).catch(() => {})
      await page.waitForTimeout(500)
      await shot(page, `j6-projects-unread-${pose.tag}`)
      await expect.soft(alert, 'the error state, never "none"').toHaveCount(1)
      if (SHOTS) await axeClean(page, `Settings, the projects unread, ${pose.tag}`)
      await expect.soft(settings).not.toContainText('No projects yet', { timeout: 100 })
    })

    test('J6: Settings, the space list held, then empty', async ({ page }) => {
      const read = await hold(page, SPACES_READ)
      await page.goto('/settings?scope=space')
      const settings = page.locator('section.settings')
      await expect(page.getByTestId('settings-space-select')).toBeVisible()
      await page.waitForTimeout(500)
      expect(read.seen(), 'the list was asked, and held').toBeGreaterThan(0)
      await shot(page, `j6-spaces-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `Settings, the spaces held, ${pose.tag}`)
      await expect.soft(settings, 'no "No spaces visible"').not.toContainText('No spaces visible', { timeout: 100 })
      await expect.soft(settings, 'no "No space selected"').not.toContainText('No space selected', { timeout: 100 })
      await expect.soft(settings.locator('.settings-body .skel'), "the section's place").toBeVisible({ timeout: 100 })
      read.release()
      await settingsSettled(page)
      await shot(page, `j6-spaces-settled-${pose.tag}`)

      await leave(page)
      await page.route(SPACES_READ, (route) => route.fulfill(emptyList))
      await page.goto('/settings?scope=space')
      await expect(page.getByTestId('settings-space-select')).toContainText('No spaces visible')
      await expect(settings.locator('.settings-body')).toContainText('No space selected')
    })

    for (const part of SHAPED) {
      test(`R3, ${part.name}: the placeholder has the ${part.shape} shape`, async ({ page, clean }) => {
        const world = await demoWorld()
        const read = await hold(page, part.reads)
        await page.goto(part.url(world.testcase))
        const drawn = page.locator(`${part.at} .tor-skeleton`).first()
        await expect(drawn, 'the placeholder stands').toBeVisible()
        expect(read.seen(), 'the read was asked, and held').toBeGreaterThan(0)
        await shot(page, `r3-${part.name}-${pose.tag}`)
        if (SHOTS) await axeClean(page, `${part.name} held, ${pose.tag}`)
        await expect.soft(drawn, 'the shape of what comes').toHaveAttribute('data-shape', part.shape, { timeout: 100 })
        await expect.soft(drawn.locator('.skel-row.head'), 'no columns').toHaveCount(0, { timeout: 100 })
        read.release()
        await expect(page.locator(`${part.at} .skel`)).toHaveCount(0)
        await expect(page.locator('.skel')).toHaveCount(0)
        await shot(page, `r3-${part.name}-settled-${pose.tag}`)
        clean(`${part.name} released`)
      })
    }
  })
}

// ── the report and the defect (lot 2) ────────────────────────────────────

/** the verdict trend's read, the one POST the overview makes */
const TREND_READ = /\/api\/v1\/projects\/demo\/dashboards\/data(\?.*)?$/
/** the attention card's own read: the run's failed and broken finals */
const FAILED_READ = (url: URL) =>
  url.pathname.endsWith('/results') && (url.searchParams.get('filter') ?? '').includes('status=in=(failed,broken)')
/** the report's first reads: the run and its results, the one-row one too */
const RUN_AND_RESULTS = (id: string) => (url: URL) =>
  url.pathname.endsWith(`/testruns/${id}`) || url.pathname.endsWith(`/testruns/${id}/results`)
const DOC_READ = /\/api\/v1\/projects\/demo\/testruns\/[^/]+\/results\/[^/]+\/document(\?.*)?$/
/** every read a defect's page makes of the registry */
const REGISTRY_READS = /\/api\/v1\/projects\/demo\/(defects|triage\/queue|mutes)(\/[^?]*)?(\?.*)?$/
const PILLS = ['total', 'failed', 'broken', 'passed', 'skipped'] as const
const PILL_WORDS = { total: 'Total', failed: 'Failed', broken: 'Broken', passed: 'Passed', skipped: 'Skipped' }

async function firstDefect(): Promise<string> {
  const [first] = await getData<{ id: string }>('/api/v1/projects/demo/defects?limit=1&state=open')
  if (!first) throw new Error('demo holds no open defect')
  return first.id
}

/** tops and heights, in page pixels; NaN for what is not on the page */
const geometry = (page: Page, selector: string) =>
  page.evaluate((q) => {
    const box = document.querySelector(q)?.getBoundingClientRect()
    return box ? { top: box.top, height: box.height } : { top: NaN, height: NaN }
  }, selector)

/** watches the page from its first script on for words that must never be
 *  drawn; `read` says whether one ever was */
async function watchForWords(page: Page, words: string): Promise<() => Promise<boolean>> {
  await page.addInitScript((w) => {
    const seen = window as unknown as { saidIt?: boolean }
    new MutationObserver(() => {
      if (document.body?.textContent?.includes(w)) seen.saidIt = true
    }).observe(document, { subtree: true, childList: true, characterData: true })
  }, words)
  return () => page.evaluate(() => (window as unknown as { saidIt?: boolean }).saidIt === true)
}

for (const pose of POSES) {
  const phone = pose.device.viewport.width < WIDE_TIER

  test.describe(`lot 2 at ${pose.tag}`, () => {
    test.use(pose.device)
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: pose.scheme, reducedMotion: 'reduce' })
      if (CLOCK) await page.clock.setFixedTime(CLOCK)
    })

    test('J7, the trend held: the overview stands and its card waits', async ({ page, clean }) => {
      const world = await demoWorld()
      const trend = await hold(page, TREND_READ)
      await page.goto(`${DEMO}/testruns/${world.current}/report${phone ? '#summary' : ''}`)
      const overview = page.locator('section.overview:visible')
      await expect(overview, 'the overview is on the page').toBeVisible()
      await expect.poll(() => trend.seen(), "the trend's read was asked, and held").toBeGreaterThan(0)
      await expect(page.getByTestId('status-total'), 'the run has answered').toContainText(/\d/)
      await page.waitForTimeout(600)
      await shot(page, `j7-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the trend held, ${pose.tag}`)

      // the sheet's own bar reads "Overview": the heading stands on the wide pane
      if (!phone) await expect.soft(overview.getByRole('heading', { name: 'Overview' }), 'the title').toBeVisible({ timeout: 100 })
      await expect.soft(overview.getByTestId('overview-meta'), 'the times').toBeVisible({ timeout: 100 })
      await expect.soft(overview.locator('.ov-summary .tsc-stat').first(), 'the totals').toBeVisible({ timeout: 100 })
      const card = overview.locator('.ov-trend')
      await expect.soft(card.getByRole('heading', { name: 'Trend' }), "the trend's card").toBeVisible({ timeout: 100 })
      await expect.soft(card.locator('.tor-shimmer'), 'the card waits').toBeVisible({ timeout: 100 })
      await expect.soft(card, 'the card says so').toContainText('Loading…', { timeout: 100 })
      await expect.soft(card, 'no sentence of an answer').not.toContainText('No trend data', { timeout: 100 })
      const held = await geometry(page, 'section.overview .ov-trend')

      trend.release()
      await expect(overview.locator('.trend-chart canvas')).toBeVisible()
      await expect(overview.locator('.ov-trend .tor-shimmer')).toHaveCount(0)
      await shot(page, `j7-settled-${pose.tag}`)
      const settled = await geometry(page, 'section.overview .ov-trend')
      console.log(`loading · ${pose.tag}: the trend's card ${held.height} held, ${settled.height} settled`)
      expect(Math.abs(settled.height - held.height), "the card holds its height").toBeLessThanOrEqual(2)
      clean('the trend released')
    })

    if (!phone) {
      test("J7, the overview's code held beside an unread run: the detail shape, never an empty pane", async ({ page, clean }) => {
        const world = await demoWorld()
        const code = await hold(page, /\/assets\/RunOverviewView-[^/]*\.js$/)
        const read = await hold(page, RUN_AND_RESULTS(world.current))
        await page.goto(`${DEMO}/testruns/${world.current}/report`)
        const pane = page.getByTestId('report-overview-pane')
        await expect(pane, 'the pane stands').toBeAttached()
        await expect.poll(() => code.seen(), "the overview's code was asked, and held").toBeGreaterThan(0)
        await shot(page, `j7-code-held-${pose.tag}`)
        if (SHOTS) await axeClean(page, `the overview's code held, ${pose.tag}`)
        await expect.soft(pane.locator('.tor-skeleton'), 'the detail shape').toHaveAttribute('data-shape', 'detail', { timeout: 100 })
        code.release()
        read.release()
        await expect(pane.locator('.trend-chart canvas')).toBeVisible()
        clean("the overview's code released")
      })
    }

    test("J7, the overview's code refused: the part's own error with Retry, never a skeleton without end", async ({ page, fetchFailures }) => {
      const world = await demoWorld()
      let refuse = true
      let asked = 0
      await page.route(/\/assets\/RunOverviewView-[^/]*\.js$/, async (route) => {
        asked++
        if (refuse) return route.abort()
        await route.continue()
      })
      await page.goto(`${DEMO}/testruns/${world.current}/report${phone ? '#summary' : ''}`)
      const pane = page.getByTestId('report-overview-pane').locator('visible=true')
      await expect.poll(() => asked, "the overview's code was asked, and refused").toBeGreaterThan(0)
      await expect(page.getByTestId('status-total'), 'the run has answered').toContainText(/\d/)
      await page.waitForTimeout(5000)
      await shot(page, `j7-code-refused-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the overview's code refused, ${pose.tag}`)
      await expect.soft(pane.getByRole('alert'), 'the error says so').toContainText('The run overview did not load', { timeout: 100 })
      await expect.soft(pane.locator('.tor-skeleton'), 'no placeholder stands').toHaveCount(0, { timeout: 100 })
      const retry = pane.getByRole('button', { name: 'Retry' })
      await expect(retry, 'Retry stands').toBeVisible({ timeout: 2000 })

      refuse = false
      await retry.click()
      await expect(pane.locator('.trend-chart canvas'), 'Retry draws the overview').toBeVisible()
      expect(fetchFailures.filter((f) => !f.includes('/assets/RunOverviewView-')), 'the refused code alone failed').toEqual([])
    })

    if (phone) {
      test('J8, the failed tests held: the tree does not move when they land', async ({ page, clean }) => {
        const failed = await holdWithErrorLines(page, FAILED_READ)
        await page.goto(report())
        const card = page.getByTestId('run-attention')
        await expect(card, 'the run has answered: the card stands').toBeVisible()
        await expect(treeRows(page).first(), 'the tree has landed').toBeVisible()
        expect(failed.seen(), "the failed tests' read was asked, and held").toBeGreaterThan(0)
        await shot(page, `j8-held-${pose.tag}`)
        if (SHOTS) await axeClean(page, `the failed tests held, ${pose.tag}`)

        const rows = card.locator('li:has(.attn-held)')
        await expect.soft(rows, 'three rows at most stand').toHaveCount(3, { timeout: 100 })
        await expect.soft(card.locator('.attn-held .attn-block.name'), 'a first line each').toHaveCount(3, { timeout: 100 })
        await expect.soft(card.locator('.attn-held .attn-block.msg'), 'and a second').toHaveCount(3, { timeout: 100 })
        await expect.soft(card, 'the card is busy').toHaveAttribute('aria-busy', 'true', { timeout: 100 })
        const held = { card: await geometry(page, '[data-testid="run-attention"]'), tree: await geometry(page, '[data-testid="results-tree"]') }

        failed.release()
        await expect(card.getByTestId('run-attention-row').first()).toBeVisible()
        await expect(card.locator('.attn-held')).toHaveCount(0)
        await expect(card.getByTestId('run-attention-message'), 'each row has its error line').toHaveCount(3)
        await shot(page, `j8-settled-${pose.tag}`)
        const settled = { card: await geometry(page, '[data-testid="run-attention"]'), tree: await geometry(page, '[data-testid="results-tree"]') }
        console.log(`loading · ${pose.tag}: the tree at ${held.tree.top} held, ${settled.tree.top} settled; the card ${held.card.height} → ${settled.card.height}`)
        expect(Math.abs(settled.tree.top - held.tree.top), "the tree's place").toBeLessThanOrEqual(2)
        expect(Math.abs(settled.card.height - held.card.height), "the section's height").toBeLessThanOrEqual(2)
        clean('the failed tests released')
      })
    }

    test("J9, a defect's reads held: the detail shape, no number, no sentence", async ({ page, clean }) => {
      const id = await firstDefect()
      const reads = await hold(page, REGISTRY_READS)
      await page.goto(`${DEMO}/defects/${id}`)
      const view = page.getByTestId('defect-view')
      await expect(view, 'the detail stands').toBeVisible()
      await expect.poll(() => reads.seen(), 'the reads were asked, and held').toBeGreaterThan(1)
      await shot(page, `j9-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `a defect held, ${pose.tag}`)

      const skeleton = view.locator('.tor-skeleton')
      await expect.soft(skeleton, 'the detail shape').toHaveAttribute('data-shape', 'detail', { timeout: 100 })
      await expect.soft(view, 'no sentence').not.toContainText(/loading defect|Nothing selected/i, { timeout: 100 })
      // the whole page on the wide tier, the sheet below it: no pager says zero
      const page_ = phone ? page.getByRole('dialog') : page.locator('.def-right')
      await expect.soft(page_, 'no "0 defects"').not.toContainText(/\b0 defects\b/, { timeout: 100 })
      for (const pager of await page.getByTestId('defect-pager-pos').all()) {
        await expect.soft(pager, 'the pager states no number').toHaveText('', { timeout: 100 })
      }

      reads.release()
      await expect(view.locator('.tor-skeleton[data-shape="detail"]')).toHaveCount(0)
      await expect(view.getByRole('tablist'), 'the defect has landed').toBeVisible()
      await shot(page, `j9-settled-${pose.tag}`)
      if (phone) await expect(page.getByTestId('defect-pager-pos'), 'the pager has its number').toHaveText(/\d/)
      clean('the defect released')
    })

    test('J9, a suggestion named by the address while the list is unread: the detail shape, no sentence', async ({ page, clean }) => {
      const [first] = await getData<{ id: string }>('/api/v1/projects/demo/triage/queue?limit=1')
      if (!first) throw new Error('demo holds no open suggestion')
      const reads = await hold(page, REGISTRY_READS)
      await page.goto(`${DEMO}/defects?s=${first.id}`)
      const view = page.getByTestId('defect-view')
      await expect(view, 'the detail stands').toBeVisible()
      await expect.poll(() => reads.seen(), 'the reads were asked, and held').toBeGreaterThan(1)
      await shot(page, `j9-suggestion-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `a suggestion held, ${pose.tag}`)
      await expect.soft(view.locator('.tor-skeleton'), 'the detail shape').toHaveAttribute('data-shape', 'detail', { timeout: 100 })
      await expect.soft(view, 'no sentence').not.toContainText('Nothing selected', { timeout: 100 })

      reads.release()
      await expect(view.locator('.tor-skeleton[data-shape="detail"]')).toHaveCount(0)
      await expect(view.getByRole('tablist'), 'the suggestion has landed').toBeVisible()
      clean('the suggestion released')
    })

    test("J10, the report's first reads held: the status pills hold no number", async ({ page, clean }) => {
      const world = await demoWorld()
      const read = await hold(page, RUN_AND_RESULTS(world.base))
      await page.goto(`${DEMO}/testruns/${world.base}/report`)
      await expect(page.getByTestId('status-total'), 'the pills stand').toBeAttached()
      await expect.poll(() => read.seen(), 'the reads were asked, and held').toBeGreaterThan(0)
      await shot(page, `j10-pills-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the report held, ${pose.tag}`)

      for (const key of PILLS) {
        const button = page.getByTestId(`status-${key}`)
        const said = await button.evaluate((el) =>
          [el.getAttribute('title'), el.querySelector('.tsc')?.getAttribute('title'), el.textContent].join(' | '),
        )
        expect.soft(said, `${key}: no number`).not.toMatch(/\d/)
        expect.soft(said, `${key}: says it is loading`).toContain(`${PILL_WORDS[key]}, loading`)
        await expect.soft(button, `${key}: takes no click`).toBeDisabled({ timeout: 100 })
        await expect.soft(button.locator('svg').first(), `${key}: keeps its icon`).toBeAttached({ timeout: 100 })
      }

      // below the wide tier the pane under the tabs shows nothing yet, and
      // so scrolls nothing
      if (phone) await expect.soft(page.getByTestId('pane-panel-tests'), 'the held pane').toHaveCSS('overflow-y', 'hidden', { timeout: 100 })

      read.release()
      await expect(page.getByTestId('status-total')).toBeEnabled()
      if (phone) await expect(page.getByTestId('pane-panel-tests'), 'the pane scrolls again').toHaveCSS('overflow-y', 'auto')
      await expect(page.getByTestId('status-total')).toContainText(/\d/)
      await expect(treeRows(page).first()).toBeVisible()
      await shot(page, `j10-pills-settled-${pose.tag}`)
      clean('the report released')
    })

    test('J10, the Defects tab while the run, then the results, are unread: the placeholder, no "No defects", no chip', async ({ page, clean }) => {
      const world = await demoWorld()
      const said = await watchForWords(page, 'No defects')
      const runRead = await hold(page, (u) => u.pathname.endsWith(`/testruns/${world.base}`))
      const results = await hold(page, (u) => u.pathname.endsWith(`/testruns/${world.base}/results`))
      await page.goto(`${DEMO}/testruns/${world.base}/report#tab=defects`)
      const pane = page.getByTestId('pane-panel-defects')
      const waits = pane.getByTestId('run-defects-loading')
      await expect(pane, 'the Defects pane stands').toBeVisible()
      await expect.poll(() => runRead.seen(), "the run's read was asked, and held").toBeGreaterThan(0)
      await page.waitForTimeout(600)
      await shot(page, `j10-defects-run-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the Defects tab, the run held, ${pose.tag}`)
      await expect.soft(waits, 'the run unread: the placeholder').toBeVisible({ timeout: 100 })
      await expect.soft(pane.getByTestId('registry-chips'), 'the run unread: no chip').toHaveCount(0, { timeout: 100 })

      runRead.release()
      // the pills stand with the Tests pane, not mounted on this arrival
      await expect(page.getByTestId('pane-tab-tests'), 'the run has answered').toContainText(/\d/)
      await expect.poll(() => results.seen(), 'the results were asked, and held').toBeGreaterThan(0)
      // past the tab data's trailing debounce
      await page.waitForTimeout(600)
      await shot(page, `j10-defects-results-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the Defects tab, the results held, ${pose.tag}`)
      await expect.soft(waits, 'the results unread: the placeholder').toBeVisible({ timeout: 100 })
      await expect.soft(pane.getByTestId('registry-chips'), 'the results unread: no chip').toHaveCount(0, { timeout: 100 })
      expect.soft(await said(), '"No defects" was never drawn').toBe(false)

      results.release()
      await expect(pane.getByTestId('registry-chips'), 'the list has landed').toBeVisible()
      await expect(waits).toHaveCount(0)
      await shot(page, `j10-defects-settled-${pose.tag}`)
      clean('the Defects tab released')
    })

    test('J10, a switch to a run not yet read: neither the pills nor the Tests badge hold a number', async ({ page, clean }) => {
      const world = await demoWorld()
      await page.goto(`${DEMO}/testruns/${world.base}/report`)
      const badge = page.getByTestId('pane-tab-tests')
      await expect(badge, 'the former run is read').toContainText(/\d/)
      await expect(treeRows(page).first()).toBeVisible()
      const read = await hold(page, RUN_AND_RESULTS(world.current))
      await page.getByTestId('run-switcher').locator('visible=true').first().click()
      // the panel opens scoped to the run's own ref
      await page.getByTestId('run-switcher-scope').click()
      await page.getByTestId(`run-switcher-opt-${world.current}`).click()
      await expect.poll(() => read.seen(), 'the other run was asked, and held').toBeGreaterThan(0)
      await page.waitForTimeout(600)
      await shot(page, `j10-switch-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `a switch of run held, ${pose.tag}`)
      console.log(`loading · switch ${pose.tag}: Tests "${await badge.textContent()}", Defects "${await page.getByTestId('pane-tab-defects').textContent()}"`)
      await expect.soft(badge, 'the Tests badge').not.toContainText(/\d/, { timeout: 100 })
      await expect.soft(page.getByTestId('status-total'), 'the Total pill').not.toContainText(/\d/, { timeout: 100 })

      read.release()
      await expect(badge).toContainText(/\d/)
      clean('the other run released')
    })

    test("J9, a suggestion named by the address, the list's read failed: its error with Retry, never \"Nothing selected\"", async ({ page }) => {
      const [first] = await getData<{ id: string }>('/api/v1/projects/demo/triage/queue?limit=1')
      if (!first) throw new Error('demo holds no open suggestion')
      const fail = await holdThenFail(page, REGISTRY_READS)
      await page.goto(`${DEMO}/defects?s=${first.id}`)
      // the reads are asked, and fail
      await page.waitForTimeout(500)
      fail()
      await expect(page.locator('[role="alert"]').first(), 'the failure is said').toBeAttached()
      await page.waitForTimeout(500)
      await shot(page, `j9-suggestion-unread-${pose.tag}`)
      if (SHOTS) await axeClean(page, `a suggestion, the list unread, ${pose.tag}`)
      await expect.soft(page.locator('body'), 'no sentence').not.toContainText('Nothing selected', { timeout: 100 })
      if (phone) await expect.soft(page.getByRole('dialog'), "the sheet yields to the list's error").toHaveCount(0, { timeout: 100 })
      // one error state for the page, and nothing over its Retry
      const retry = page.getByRole('button', { name: 'Retry' })
      await expect.soft(retry, 'one Retry').toHaveCount(1, { timeout: 100 })
      // nothing lies over it
      await retry.first().click({ trial: true, timeout: 2000 })

      await page.unroute(REGISTRY_READS)
      await retry.first().click()
      const view = page.getByTestId('defect-view')
      await expect(view.getByRole('tablist'), 'the suggestion lands').toBeVisible()
    })

    // at full width the list is hidden, and it alone holds the error
    if (!phone) {
      test("J9, a suggestion named by the address at full width, the list's read failed: its error with Retry, never a blank page", async ({ page }) => {
        const [first] = await getData<{ id: string }>('/api/v1/projects/demo/triage/queue?limit=1')
        if (!first) throw new Error('demo holds no open suggestion')
        const fail = await holdThenFail(page, REGISTRY_READS)
        await page.goto(`${DEMO}/defects?s=${first.id}&full=1`)
        await page.waitForTimeout(500)
        const answered = page.waitForResponse((r) => REGISTRY_READS.test(r.url()) && r.status() === 500)
        fail()
        await answered
        await page.waitForTimeout(1000)
        await shot(page, `j9-suggestion-unread-full-${pose.tag}`)
        if (SHOTS) await axeClean(page, `a suggestion at full width, the list unread, ${pose.tag}`)
        await expect.soft(page.locator('[role="alert"]'), 'one failure said').toHaveCount(1, { timeout: 100 })
        await expect.soft(page.locator('[role="alert"]').first(), 'and seen').toBeVisible({ timeout: 100 })
        const retry = page.getByRole('button', { name: 'Retry' })
        await expect.soft(retry, 'one Retry').toHaveCount(1, { timeout: 100 })
        await retry.first().click({ trial: true, timeout: 2000 })

        await page.unroute(REGISTRY_READS)
        await retry.first().click()
        await expect(page.getByTestId('defect-view').getByRole('tablist'), 'the suggestion lands').toBeVisible()
        await expect(page.locator('.def-body'), 'the list is hidden again').toHaveCount(0)
        await expect(page).toHaveURL(/[?&]full=1(&|$)/)
      })
    }

    test('J10, a test named by the address shows its detail skeleton from the first frame', async ({ page, clean }) => {
      const world = await demoWorld()
      const [result] = await getData<{ id: string }>(`/api/v1/projects/demo/testruns/${world.base}/results?limit=1`)
      if (!result) throw new Error('the run holds no result')
      const said = await watchForWords(page, 'resolving')
      const reads = await hold(page, RUN_AND_RESULTS(world.base))
      const doc = await hold(page, DOC_READ)
      await page.goto(`${DEMO}/testruns/${world.base}/report#${result.id}`)
      const skeleton = page.getByTestId('composed-loading').locator('visible=true')
      await expect.soft(skeleton, 'the skeleton before any answer').toBeVisible()
      await expect.poll(() => reads.seen(), 'the reads were asked, and held').toBeGreaterThan(0)
      await shot(page, `j10-address-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `a test by its address held, ${pose.tag}`)
      const unresolved = await geometry(page, '[data-testid="composed-loading"]')

      // the result answers, its document does not: the same skeleton stands
      reads.release()
      await expect.poll(() => doc.seen(), "the document's read was asked, and held").toBeGreaterThan(0)
      await expect(skeleton, 'the skeleton until the document lands').toBeVisible()
      await shot(page, `j10-document-held-${pose.tag}`)
      const documented = await geometry(page, '[data-testid="composed-loading"]')
      expect.soft(Math.abs(documented.top - unresolved.top), 'one skeleton, one place').toBeLessThanOrEqual(2)

      doc.release()
      await expect(page.getByTestId('composed-loading')).toHaveCount(0)
      await expect(page.getByTestId('composed-result-detail').locator('visible=true')).toBeVisible()
      await shot(page, `j10-address-settled-${pose.tag}`)
      expect(await said(), '"resolving" was never drawn').toBe(false)
      clean('the test released')
    })

    // the report's own placeholders keep their markup and wear the one class
    // (openspec fix-loading-states, task 2.5): its fill, and no motion under
    // reduced motion
    for (const part of [
      { name: 'tree', hash: '', reads: /\/results\/tree\?/, block: '[data-testid="report-tree-loading"] .tree-skel-block' },
      { name: 'defects-tab', hash: '#tab=defects', reads: /\/api\/v1\/projects\/demo\/(defects|triage\/queue)(\?.*)?$/, block: '[data-testid="run-defects-loading"] .rp-skblock' },
    ]) {
      test(`R4, ${part.name}: the report's placeholder takes the shared fill`, async ({ page, clean }) => {
        const world = await demoWorld()
        const read = await hold(page, part.reads)
        await page.goto(`${DEMO}/testruns/${world.base}/report${part.hash}`)
        const block = page.locator(part.block).first()
        await expect(block, 'the placeholder stands').toBeVisible()
        // the Defects tab's stands before its feeds are asked
        await expect.poll(() => read.seen(), 'the read was asked, and held').toBeGreaterThan(0)
        await shot(page, `r4-${part.name}-${pose.tag}`)
        if (SHOTS) await axeClean(page, `the ${part.name} held, ${pose.tag}`)
        const drawn = () =>
          block.evaluate((el) => {
            const probe = document.body.appendChild(document.createElement('i'))
            probe.style.background = 'var(--color-border-default)'
            const fill = getComputedStyle(probe).backgroundColor
            probe.remove()
            const style = getComputedStyle(el)
            return { fill: style.backgroundColor === fill, loop: style.animationName }
          })
        expect.soft(await drawn(), 'the fill, still under reduced motion').toEqual({ fill: true, loop: 'none' })
        await page.emulateMedia({ colorScheme: pose.scheme, reducedMotion: 'no-preference' })
        expect.soft((await drawn()).loop, 'the one loop').toBe('tor-shimmer')
        await page.emulateMedia({ colorScheme: pose.scheme, reducedMotion: 'reduce' })
        read.release()
        await expect(page.locator(part.block)).toHaveCount(0)
        clean(`the ${part.name} released`)
      })
    }
  })
}

// ── compare and the dashboards (lot 3) ───────────────────────────────────

const COMPARED = 'zz-compare'
const COMPARE_AT = `/spaces/general/projects/${COMPARED}`

/** a project of its own for the unified comparison (the demo holds no defect
 *  with an occurrence): two runs of one failing test and its variant, the
 *  first suggestion confirmed. Made once, found afterwards */
async function defectWorld(request: APIRequestContext): Promise<{ defect: string; run: string; result: string; testcase: string }> {
  const made = await request.post('/api/v1/projects', { data: { name: COMPARED } })
  expect([200, 201, 409], `project ${COMPARED}`).toContain(made.status())
  const start = Date.UTC(2026, 11, 20)
  for (const [n, variant] of [[1, 'failed'], [2, 'passed']] as const) {
    await mkRun(request, COMPARED, `${COMPARED}#${n}`, {
      results: [
        { name: 'checkout', fullName: 'shop.checkout', historyId: 'h-checkout', status: 'failed', start: start + n * 1000, message: 'TimeoutError: checkout did not settle' },
        { name: 'checkout', fullName: 'shop.checkout', historyId: 'h-checkout-b', status: variant, start: start + n * 1000 + 1 },
      ],
      finish: true,
    })
  }
  const api = `/api/v1/projects/${COMPARED}`
  const open = async () => ((await (await request.get(`${api}/defects?limit=1&state=open`)).json()) as { data?: { id: string }[] }).data?.[0]?.id
  let defect = await open()
  if (!defect) {
    let sug: { id: string } | undefined
    await expect
      .poll(async () => {
        sug = ((await (await request.get(`${api}/triage/queue?limit=1`)).json()) as { data?: { id: string }[] }).data?.[0]
        return !!sug
      }, { message: 'the failure is suggested', timeout: 20_000 })
      .toBe(true)
    const confirmed = await request.post(`${api}/triage/queue/${sug!.id}/confirm`, { data: {} })
    expect(confirmed.ok(), 'the suggestion is confirmed').toBe(true)
    defect = ((await confirmed.json()) as { data: { defectId: string } }).data.defectId
  }
  const detail = (await (await request.get(`${api}/defects/${defect}`)).json()) as { data: { occurrences: Array<{ resultId: string; testrunId: string; caseId: string }> } }
  const at = detail.data.occurrences[0]
  if (!at) throw new Error('the defect has no occurrence')
  return { defect, run: at.testrunId, result: at.resultId, testcase: at.caseId }
}

const chips = (page: Page) => page.locator('[data-testid="compare-filter-bar"] .cfb-chip')

/** every chip's words, name and title, and whether it takes a click */
async function chipFacts(page: Page): Promise<Array<{ text: string; name: string; title: string; disabled: boolean }>> {
  return chips(page).evaluateAll((els) =>
    els.map((el) => ({
      text: (el.textContent ?? '').trim(),
      name: el.getAttribute('aria-label') ?? '',
      title: el.getAttribute('title') ?? '',
      disabled: (el as HTMLButtonElement).disabled,
    })),
  )
}

/** no chip states a number; while a read is out each says so and takes no click */
async function chipsUnread(page: Page, end: 'held' | 'failed', where: string): Promise<void> {
  await expect(chips(page).first(), `${where}: the chips stand`).toBeVisible()
  const facts = await chipFacts(page)
  expect.soft(facts.length, `${where}: chips`).toBeGreaterThan(1)
  for (const f of facts) {
    expect.soft(`${f.text} ${f.name} ${f.title}`, `${where}: no number in "${f.text}"`).not.toMatch(/\d/)
    expect.soft(f.disabled, `${where}: "${f.text}" takes no click`).toBe(true)
    if (end === 'held') expect.soft(f.name, `${where}: "${f.text}" says it is loading`).toMatch(/, loading$/)
    else expect.soft(`${f.name} ${f.title}`, `${where}: "${f.text}" claims no wait`).not.toContain('loading')
  }
}

/** every chip states its number again */
async function chipsRead(page: Page, where: string): Promise<void> {
  await expect
    .poll(async () => (await chipFacts(page)).every((f) => /\d/.test(f.text)), { message: `${where}: the numbers land` })
    .toBe(true)
}

const placedAt = (l: Locator) =>
  l.evaluate((el) => {
    const r = el.getBoundingClientRect()
    return { left: r.left, width: r.width, top: r.top }
  })

const BOARD = 'zz-board'
const BOARD_AT = `/spaces/general/projects/${BOARD}/dashboards`

/** a project of its own with one board that has widgets; answers its id */
async function seedWidgetBoard(): Promise<string> {
  const send = (path: string, body: unknown) =>
    fetch(`${BASE}${path}`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify(body) })
  const made = await send('/api/v1/projects', { name: BOARD })
  if (![200, 201, 409].includes(made.status)) throw new Error(`the project ${BOARD}: ${made.status}`)
  const have = await getData<{ id: string }>(`/api/v1/projects/${BOARD}/dashboards`)
  if (have[0]) return have[0].id
  const templates = await getData<{ key: string; name: string; doc: unknown }>(`/api/v1/projects/${BOARD}/dashboards/templates`)
  const t = templates.find((x) => x.key === 'last-test-runs') ?? templates[0]
  if (!t) throw new Error('the server ships no dashboard template')
  const board = await send(`/api/v1/projects/${BOARD}/dashboards`, { name: 'Held board', scope: 'project', doc: t.doc })
  if (board.status !== 201) throw new Error(`the board of ${BOARD}: ${board.status} ${await board.text()}`)
  return ((await board.json()) as { data: { id: string } }).data.id
}

const boardCards = (page: Page) => page.locator('.tor-skeleton[data-shape="board"] .skel-card')
const SENTENCES = ['Opening…', 'Loading dashboard…', 'Loading widgets…', 'Dashboard not found']

/** from the first script on: which of the sentences were ever drawn, and how
 *  many frames had neither the placeholder's cards nor the board's grid once
 *  the cards had stood. A general-space address is answered by the server's
 *  move to the flat /projects/ form, whose resolver says "Opening…" while it
 *  reads the project list: that deep-link line stays (R9), so nothing drawn
 *  on the flat address counts */
async function watchBoard(page: Page): Promise<() => Promise<{ said: string[]; gaps: number }>> {
  await page.addInitScript((words) => {
    const w = window as unknown as { said: Set<string>; gaps: number; stood: boolean }
    w.said = new Set()
    w.gaps = 0
    w.stood = false
    new MutationObserver(() => {
      if (location.pathname.startsWith('/projects/')) return
      for (const s of words) if (document.body?.textContent?.includes(s)) w.said.add(s)
    }).observe(document, { subtree: true, childList: true, characterData: true })
    const look = () => {
      const cards = document.querySelector('.tor-skeleton[data-shape="board"] .skel-card')
      const grid = document.querySelector('[data-testid="dashboard-grid"]')
      if (cards) w.stood = true
      else if (w.stood && !grid) w.gaps++
      requestAnimationFrame(look)
    }
    requestAnimationFrame(look)
  }, SENTENCES)
  return () =>
    page.evaluate(() => {
      const w = window as unknown as { said: Set<string>; gaps: number }
      return { said: [...w.said], gaps: w.gaps }
    })
}

/** the placeholder's four cards stand, and no sentence */
async function cardsStand(page: Page, where: string): Promise<void> {
  await expect.soft(boardCards(page), `${where}: the placeholder's cards`).toHaveCount(4, { timeout: 4000 })
  await expect.soft(boardCards(page).first(), `${where}: seen`).toBeVisible({ timeout: 1000 })
  const text = await page.locator('.content').first().innerText()
  for (const s of SENTENCES) expect.soft(text, `${where}: no "${s}"`).not.toContain(s)
}

/** where the filter bar ends: the chips may wrap, and what stands under them
 *  must not move when a read fails */
const stripBottom = (page: Page) =>
  page.getByTestId('compare-filter-bar').evaluate((el) => el.getBoundingClientRect().bottom)

/** there is nothing to pick before the rail is read, and none after it failed */
const nothingToPick = (page: Page) =>
  expect.soft(page.getByTestId('cmp-selection-empty'), 'nothing to pick yet').toHaveCount(0, { timeout: 100 })

/** the placeholder's first card, or null where none stands */
const firstCardTop = async (page: Page): Promise<number | null> =>
  (await boardCards(page).count()) ? (await boardCards(page).first().boundingBox())!.y : null

/** the board's grid stands where its cards stood */
async function gridWhereCardsStood(page: Page, held: number | null): Promise<void> {
  const top = (await page.getByTestId('dashboard-grid').boundingBox())!.y
  expect.soft(held === null ? Infinity : Math.abs(held - top), 'the cards stood at the widgets\' top').toBeLessThanOrEqual(2)
}

/** the default board's runtime, the part that loads late */
const RUNTIME_CHUNK = /\/assets\/DashboardRuntime-[^/]*\.js$/

const EMPTY = 'zz-empty'

/** a project of its own with one board that holds no widget; answers its id */
async function seedEmptyBoard(): Promise<string> {
  const send = (path: string, body: unknown) =>
    fetch(`${BASE}${path}`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify(body) })
  const made = await send('/api/v1/projects', { name: EMPTY })
  if (![200, 201, 409].includes(made.status)) throw new Error(`the project ${EMPTY}: ${made.status}`)
  const have = await getData<{ id: string }>(`/api/v1/projects/${EMPTY}/dashboards`)
  if (have[0]) return have[0].id
  const board = await send(`/api/v1/projects/${EMPTY}/dashboards`, { name: 'Empty board', scope: 'project', doc: { version: 1, name: 'Empty board', widgets: [] } })
  if (board.status !== 201) throw new Error(`the board of ${EMPTY}: ${board.status} ${await board.text()}`)
  return ((await board.json()) as { data: { id: string } }).data.id
}

for (const pose of POSES) {
  test.describe(`lot 3 at ${pose.tag}`, () => {
    test.use(pose.device)
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ colorScheme: pose.scheme, reducedMotion: 'reduce' })
      if (CLOCK) await page.clock.setFixedTime(CLOCK)
    })

    test('J11, the run comparison held: no chip with a number, the pairs\' rows', async ({ page, clean }) => {
      const world = await demoWorld()
      const read = await hold(page, new RegExp(`/api/v1/projects/demo/testruns/${world.current}/compare(\\?.*)?$`))
      await page.goto(`${DEMO}/testruns/${world.current}/compare?base=${world.base}`)
      await expect.poll(() => read.seen(), { message: 'the pairing is asked' }).toBeGreaterThan(0)
      await expect(page.getByTestId('compare-loading')).toBeVisible()
      await shot(page, `j11-runs-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the run comparison held, ${pose.tag}`)
      await chipsUnread(page, 'held', 'the run comparison')
      const rows = page.getByTestId('compare-loading').locator('.tor-skeleton[data-shape="rows"]')
      await expect.soft(rows, 'the pairs\' places are rows').toBeVisible({ timeout: 2000 })
      await expect.soft(page.getByTestId('testrun-compare'), 'no sentence').not.toContainText(/pairing the two runs/i, { timeout: 100 })
      await expect.soft(page.locator('[data-testid="testrun-compare"] .tor-live-dot'), 'no live dot').toHaveCount(0, { timeout: 100 })
      const held = (await rows.count()) ? await placedAt(rows) : null

      read.release()
      await expect(page.getByTestId('compare-body').locator('.clist-row').first()).toBeVisible()
      await chipsRead(page, 'the run comparison')
      const list = await placedAt(page.getByTestId('compare-body').locator('.cv-list'))
      expect.soft(held && Math.abs(held.left - list.left), 'the rows stood where the list stands: left').toBeLessThanOrEqual(2)
      expect.soft(held && Math.abs(held.width - list.width), 'the rows stood where the list stands: width').toBeLessThanOrEqual(2)
      await shot(page, `j11-runs-settled-${pose.tag}`)
      clean('the run comparison held')
    })

    test('J11, the run comparison failed: no chip with a number', async ({ page }) => {
      const world = await demoWorld()
      const fail = await holdThenFail(page, new RegExp(`/api/v1/projects/demo/testruns/${world.current}/compare(\\?.*)?$`))
      await page.goto(`${DEMO}/testruns/${world.current}/compare?base=${world.base}`)
      await expect(page.getByTestId('compare-loading')).toBeVisible()
      const strip = await stripBottom(page)
      fail()
      await expect(page.getByTestId('compare-error')).toBeVisible()
      await shot(page, `j11-runs-failed-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the run comparison failed, ${pose.tag}`)
      await chipsUnread(page, 'failed', 'the run comparison failed')
      expect.soft(Math.abs(strip - (await stripBottom(page))), 'the strip holds its height').toBeLessThanOrEqual(2)
      await leave(page)
    })

    test('J11, the defect comparison held: no chip with a number, the pairs\' rows', async ({ page, clean, request }) => {
      const world = await defectWorld(request)
      const read = await hold(page, new RegExp(`/api/v1/projects/${COMPARED}/defects/${world.defect}/case-runs(\\?.*)?$`))
      await page.goto(`${COMPARE_AT}/compare/defect?defect=${world.defect}&run=${world.run}&result=${world.result}`)
      await expect.poll(() => read.seen(), { message: 'the case runs are asked' }).toBeGreaterThan(0)
      await expect(page.getByTestId('dcv-loading')).toBeVisible()
      await shot(page, `j11-defect-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the defect comparison held, ${pose.tag}`)
      await chipsUnread(page, 'held', 'the defect comparison')
      const rail = page.getByTestId('cmp-rail-defect')
      await expect.soft(rail.locator('.tor-skeleton[data-shape="rows"]'), 'the pairs\' places are rows').toBeVisible({ timeout: 2000 })
      await expect.soft(page.getByTestId('dcv-loading'), 'one sentence').toHaveText('Gathering the case runs…', { timeout: 100 })
      await expect.soft(page.getByTestId('dcv-loading'), 'busy').toHaveAttribute('aria-busy', 'true', { timeout: 100 })
      await expect.soft(rail.locator('.tor-live-dot'), 'no live dot').toHaveCount(0, { timeout: 100 })
      await nothingToPick(page)

      read.release()
      await expect(page.getByTestId('dcv-loading')).toHaveCount(0)
      await chipsRead(page, 'the defect comparison')
      await shot(page, `j11-defect-settled-${pose.tag}`)
      clean('the defect comparison held')
    })

    test('J11, the defect comparison failed: the error state with Retry, no number', async ({ page, request }) => {
      const world = await defectWorld(request)
      const fail = await holdThenFail(page, new RegExp(`/api/v1/projects/${COMPARED}/defects/${world.defect}/case-runs(\\?.*)?$`))
      await page.goto(`${COMPARE_AT}/compare/defect?defect=${world.defect}&run=${world.run}&result=${world.result}`)
      await expect(page.getByTestId('dcv-loading')).toBeVisible()
      await page.waitForTimeout(500)
      const strip = await stripBottom(page)
      fail()
      const failed = page.getByTestId('dcv-error')
      await expect(failed).toBeVisible()
      await shot(page, `j11-defect-failed-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the defect comparison failed, ${pose.tag}`)
      await expect.soft(failed, 'an alert').toHaveAttribute('role', 'alert', { timeout: 100 })
      await chipsUnread(page, 'failed', 'the defect comparison failed')
      expect.soft(Math.abs(strip - (await stripBottom(page))), 'the strip holds its height').toBeLessThanOrEqual(2)
      await nothingToPick(page)
      await page.unrouteAll({ behavior: 'ignoreErrors' })
      const retry = failed.getByRole('button', { name: 'Retry' })
      await expect(retry, 'Retry stands').toBeVisible({ timeout: 2000 })
      await retry.click()
      await expect(page.getByTestId('cmp-rail-defect').locator('[data-testid^="crg-run-"]').first()).toBeVisible()
      await chipsRead(page, 'the defect comparison after Retry')
    })

    test('J11, a pair of screenshots and texts still out: the lines are busy', async ({ page }) => {
      const world = await demoWorld()
      // the bytes never answer; both documents are given a screenshot and a
      // log of their own, so the pair differs
      await hold(page, /\/data\/attachments\//)
      await page.route(/\/api\/v1\/projects\/demo\/testruns\/[^/]+\/results\/[^/]+\/document$/, async (route) => {
        const response = await route.fetch()
        const json = (await response.json()) as { attachments?: unknown[] }
        const side = route.request().url().includes(world.base) ? 'base' : 'current'
        json.attachments = [
          { link: { id: `shot-${side}`, name: 'screen.png', contentType: 'image/png', contentLength: 64 } },
          { link: { id: `text-${side}`, name: 'log.txt', contentType: 'text/plain', contentLength: 64 } },
        ]
        await route.fulfill({ response, json }).catch(() => {})
      })
      await page.goto(`${DEMO}/testruns/${world.current}/compare?base=${world.base}`)
      await page.getByTestId('cmp-att-toggle').click()
      const thumbs = page.getByText('Loading screenshots…').first()
      await expect(thumbs).toBeVisible()
      await page.locator('[data-testid^="att-toggle-log.txt"]').click()
      const text = page.getByText('Loading text…')
      await expect(text).toBeVisible()
      await text.scrollIntoViewIfNeeded()
      // the pointer rests away: a hovered row's flag is not this state
      await page.mouse.move(0, 0)
      await shot(page, `j11-attachments-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the attachment pair held, ${pose.tag}`)
      await expect.soft(thumbs, 'busy').toHaveAttribute('aria-busy', 'true', { timeout: 100 })
      await expect.soft(text, 'busy').toHaveAttribute('aria-busy', 'true', { timeout: 100 })
      await leave(page)
    })

    for (const mode of ['history', 'matrix'] as const) {
      const reads = (world: { testcase: string; run: string }) =>
        mode === 'history'
          ? new RegExp(`/api/v1/projects/${COMPARED}/testcases/${world.testcase}/results(\\?.*)?$`)
          : new RegExp(`/api/v1/projects/${COMPARED}/testruns/${world.run}/results\\?.*full_name`)
      const rail = mode === 'history' ? 'cmp-rail-history' : 'cmp-rail-matrix'
      const none = /No other attempt|No attempts match|No variants|No parameter/

      for (const end of ['held', 'failed'] as const) {
        test(`J11, the ${mode} comparison ${end}: no chip with a number`, async ({ page, request }) => {
          const world = await defectWorld(request)
          let done: () => void
          if (end === 'held') done = (await hold(page, reads(world))).release
          else done = await holdThenFail(page, reads(world))
          await page.goto(`${COMPARE_AT}/compare/${mode}?run=${world.run}&result=${world.result}`)
          await expect(page.getByTestId(rail)).toBeVisible()
          let strip = 0
          if (end === 'failed') {
            await page.waitForTimeout(500)
            strip = await stripBottom(page)
            done()
            await expect.soft(page.getByTestId(rail).getByRole('alert'), 'the error state').toBeVisible({ timeout: 4000 })
          } else {
            await page.waitForTimeout(500)
          }
          await shot(page, `j11-${mode}-${end}-${pose.tag}`)
          if (SHOTS) await axeClean(page, `the ${mode} comparison ${end}, ${pose.tag}`)
          await chipsUnread(page, end, `the ${mode} comparison`)
          await expect.soft(page.getByTestId(rail), 'no sentence of none').not.toContainText(none, { timeout: 100 })
          if (end === 'failed') expect.soft(Math.abs(strip - (await stripBottom(page))), 'the strip holds its height').toBeLessThanOrEqual(2)
          await nothingToPick(page)
          if (end === 'held') done()
          await leave(page)
        })
      }
    }

    test('J12, from the dashboards\' address to a held board: the placeholder\'s cards at every step', async ({ page, clean }) => {
      await seedWidgetBoard()
      const list = await hold(page, new RegExp(`/api/v1/projects/${BOARD}/dashboards(\\?.*)?$`))
      const chunk = await hold(page, /\/assets\/DashboardBoardView-[^/]*\.js$/)
      const data = await hold(page, new RegExp(`/api/v1/projects/${BOARD}/dashboards/data$`))
      const watched = await watchBoard(page)
      await page.goto(BOARD_AT)

      await expect.poll(() => list.seen(), { message: 'the board list is asked' }).toBeGreaterThan(0)
      await page.waitForTimeout(300)
      await shot(page, `j12-list-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the board list held, ${pose.tag}`)
      await cardsStand(page, 'the list held')

      list.release()
      await expect.poll(() => chunk.seen(), { message: 'the board page is on its way' }).toBeGreaterThan(0)
      await page.waitForTimeout(300)
      await shot(page, `j12-page-held-${pose.tag}`)
      await cardsStand(page, 'the board page held')

      chunk.release()
      await expect.poll(() => data.seen(), { message: 'the widgets are asked' }).toBeGreaterThan(0)
      await expect(page.getByTestId('board-header')).toBeVisible()
      await shot(page, `j12-widgets-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the widgets held, ${pose.tag}`)
      await cardsStand(page, 'the widgets held')
      const held = await firstCardTop(page)

      data.release()
      await expect(page.getByTestId('dashboard-grid')).toBeVisible()
      await expect(page.locator('.tor-skeleton')).toHaveCount(0)
      await gridWhereCardsStood(page, held)
      await shot(page, `j12-settled-${pose.tag}`)
      const seen = await watched()
      expect.soft(seen.said, 'no sentence was ever drawn').toEqual([])
      expect.soft(seen.gaps, 'frames without the cards or the board').toBe(0)
      clean('the dashboards held')
    })

    test('J12, a board by its address: the placeholder, then no "not found"', async ({ page, clean }) => {
      const id = await seedWidgetBoard()
      const list = await hold(page, new RegExp(`/api/v1/projects/${BOARD}/dashboards(\\?.*)?$`))
      const watched = await watchBoard(page)
      await page.goto(`${BOARD_AT}/${id}`)
      await expect.poll(() => list.seen()).toBeGreaterThan(0)
      await page.waitForTimeout(300)
      await shot(page, `j12-direct-held-${pose.tag}`)
      await cardsStand(page, 'by address, the list held')
      await expect.soft(page.locator('.tor-skeleton[data-shape="board"] .skel-title'), 'the title\'s place').toBeVisible({ timeout: 1000 })
      list.release()
      await expect(page.getByTestId('dashboard-grid')).toBeVisible()
      expect.soft((await watched()).said, 'no sentence was ever drawn').toEqual([])
      clean('a board by its address')
    })

    for (const at of ['landing', 'board'] as const) {
      test(`J12, the ${at}'s failed read: the error state with Retry`, async ({ page }) => {
        const id = await seedWidgetBoard()
        const url = new RegExp(`/api/v1/projects/${BOARD}/dashboards(\\?.*)?$`)
        const fail = await holdThenFail(page, url)
        await page.goto(at === 'landing' ? BOARD_AT : `${BOARD_AT}/${id}`)
        await page.waitForTimeout(300)
        fail()
        const alert = page.locator('.board-area [role="alert"]')
        await expect.soft(alert, 'the failure, as an alert').toContainText('failed to load', { timeout: 4000 })
        await shot(page, `j12-${at}-failed-${pose.tag}`)
        if (SHOTS) await axeClean(page, `the ${at} failed, ${pose.tag}`)
        await expect.soft(page.locator('.board-area'), 'never "not found"').not.toContainText('not found', { timeout: 100 })
        await page.unrouteAll({ behavior: 'ignoreErrors' })
        await alert.getByRole('button', { name: 'Retry' }).click()
        await expect(page.getByTestId('dashboard-grid')).toBeVisible()
      })
    }

    test('J12, a project with runs and no board: the placeholder\'s cards until the widgets land', async ({ page, clean, request }) => {
      // the comparison's project: two finished runs, no board
      await defectWorld(request)
      const chunk = await hold(page, RUNTIME_CHUNK)
      const data = await hold(page, new RegExp(`/api/v1/projects/${COMPARED}/dashboards/data$`))
      const watched = await watchBoard(page)
      await page.goto(`${COMPARE_AT}/dashboards`)
      await expect.poll(() => chunk.seen(), { message: 'the runtime is on its way' }).toBeGreaterThan(0)
      await expect(page.getByTestId('dashboards-default')).toBeVisible()
      await page.waitForTimeout(300)
      await shot(page, `j12-noboard-code-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the default board's code held, ${pose.tag}`)
      await cardsStand(page, 'the runtime held')
      const first = await firstCardTop(page)

      chunk.release()
      await expect.poll(() => data.seen(), { message: 'the widgets are asked' }).toBeGreaterThan(0)
      await page.waitForTimeout(300)
      await shot(page, `j12-noboard-widgets-held-${pose.tag}`)
      await cardsStand(page, 'the default board\'s widgets held')
      const held = await firstCardTop(page)
      expect.soft(first === null || held === null ? Infinity : Math.abs(first - held), 'the cards do not move as the code lands').toBeLessThanOrEqual(2)

      data.release()
      await expect(page.getByTestId('dashboard-grid')).toBeVisible()
      await expect(page.locator('.tor-skeleton')).toHaveCount(0)
      await gridWhereCardsStood(page, held)
      await shot(page, `j12-noboard-settled-${pose.tag}`)
      const seen = await watched()
      expect.soft(seen.said, 'no sentence was ever drawn').toEqual([])
      expect.soft(seen.gaps, 'frames without the cards or the board').toBe(0)
      clean('the default board held')
    })

    test('J12, the default board whose code cannot be fetched: the error state with Retry', async ({ page, request }) => {
      await defectWorld(request)
      let refuse = true
      let refused = 0
      await page.route(RUNTIME_CHUNK, (route) => {
        if (!refuse) return route.continue()
        refused++
        return route.abort()
      })
      await page.goto(`${COMPARE_AT}/dashboards`)
      await expect.poll(() => refused, { message: 'the runtime is asked' }).toBeGreaterThan(0)
      await expect(page.getByTestId('dashboards-default')).toBeVisible()
      await page.waitForTimeout(500)
      await shot(page, `j12-noboard-code-failed-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the default board's code failed, ${pose.tag}`)
      const alert = page.getByTestId('dashboards-default').getByRole('alert')
      await expect(alert, 'the failure, as an alert').toContainText('The dashboard did not load', { timeout: 2000 })
      refuse = false
      await alert.getByRole('button', { name: 'Retry' }).click()
      await expect(page.getByTestId('dashboard-grid')).toBeVisible()
    })

    test('J12, the board\'s failed read is drawn as the landing\'s: one Retry', async ({ page }) => {
      const id = await seedWidgetBoard()
      const heights: number[] = []
      for (const at of [BOARD_AT, `${BOARD_AT}/${id}`]) {
        const fail = await holdThenFail(page, new RegExp(`/api/v1/projects/${BOARD}/dashboards(\\?.*)?$`))
        await page.goto(at)
        await page.waitForTimeout(300)
        fail()
        const retry = page.locator('.board-area [role="alert"]').getByRole('button', { name: 'Retry' })
        await expect(retry).toBeVisible()
        heights.push((await retry.boundingBox())!.height)
        await leave(page)
      }
      expect(Math.abs(heights[1]! - heights[0]!), `Retry ${heights.join(' against ')} px`).toBeLessThanOrEqual(0.5)
    })

    test('J12, a board without widgets: its empty state', async ({ page, clean }) => {
      const id = await seedEmptyBoard()
      await page.goto(`/spaces/general/projects/${EMPTY}/dashboards/${id}`)
      await expect(page.getByTestId('board-empty')).toBeVisible()
      await shot(page, `j12-board-empty-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the empty board, ${pose.tag}`)
      clean('the empty board')
    })

    test('J12, one widget\'s embed with its data held: lines, then the widget', async ({ page, clean }) => {
      const id = await seedWidgetBoard()
      const boards = await getData<{ id: string; doc: { widgets: Array<{ id: string }> } }>(`/api/v1/projects/${BOARD}/dashboards`)
      const wid = boards.find((b) => b.id === id)!.doc.widgets[0]!.id
      const data = await hold(page, new RegExp(`/api/v1/projects/${BOARD}/dashboards/data$`))
      await page.goto(`${BOARD_AT}/${id}/widgets/${wid}`)
      await expect.poll(() => data.seen(), { message: 'the widget is asked' }).toBeGreaterThan(0)
      await page.waitForTimeout(300)
      await shot(page, `j12-embed-held-${pose.tag}`)
      if (SHOTS) await axeClean(page, `the widget's embed held, ${pose.tag}`)
      await expect.soft(page.locator('.tor-skeleton[data-shape="lines"]'), 'the widget\'s lines').toBeVisible({ timeout: 2000 })
      data.release()
      await expect(page.locator('.tor-skeleton')).toHaveCount(0)
      await expect(page.getByTestId('board-focus')).toBeVisible()
      await shot(page, `j12-embed-settled-${pose.tag}`)
      clean('a widget\'s embed held')
    })
  })
}
