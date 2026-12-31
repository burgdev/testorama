/**
 * Journeys: the late answers of a project switch (openspec
 * fix-late-answers-and-order, lot 4, items 2 and 6).
 *
 * Each cell stages one condition, SHOOTS inside it and only then asserts, so
 * the same file is the lot's evidence recipe on both sides (design,
 * "Evidence"): with ANSWERS_SHOTS set, every shot lands there with a
 * manifest.json of ANSWERS_COMMIT and each sha256, and ANSWERS_CLOCK (ms) is
 * the one instant both sides read as "now"; unset, no file is written.
 * EVERY shot of a cell comes before EVERY assertion of it: the base's run
 * reds at the end and still leaves the settled pictures the pair compares.
 *
 * M1, M2 (item 2): Milestones of `zz-away`, away to `zz-away-b` and back
 * with every read held. M1 lets the first visit's answers in while the
 * second's are out: the placeholder stands. M2 lets the second's in, then
 * fails the first's: the rows and the badge stand.
 * M3: a Re-derive dry run of `zz-away`, then switched: the panel stays open
 * and holds no dry run of the former project.
 * D1, D2 (item 6): Defects filtered by its address, then switched: no chip
 * pressed, the bar empty, the new project read in full. D1's `?q=` is read
 * as a term of the filter (openspec fix-reader-visible-defects, item 4).
 * D3: a filter the server refused, then switched with the reads held: no
 * refusal stands while the new project is read.
 *
 * THE FIXTURE is two projects of its own, with milestones, unassigned runs
 * and defects. The cells write nothing.
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import type { APIRequestContext, Page, Route } from '@playwright/test'
import { test, expect } from './helpers'
import { axeClean, mkRun, pose, POSES, type Pose } from './falseFactsWorld'

const SHOTS = process.env.ANSWERS_SHOTS ?? ''
const COMMIT = process.env.ANSWERS_COMMIT ?? 'unnamed'
const CLOCK = Number(process.env.ANSWERS_CLOCK ?? 0)

const A = 'zz-away'
const B = 'zz-away-b'
const AT = (project: string, section: string) => `/spaces/general/projects/${project}/${section}`
const API = (project: string) => `/api/v1/projects/${project}`

const WORLD = {
  [A]: {
    milestones: ['away-1.0', 'away-1.1'],
    runs: 2,
    defects: ['login 500s on retry', 'login form loses the token', 'checkout never settles'],
  },
  [B]: {
    milestones: ['other-2.0'],
    runs: 3,
    defects: ['login page is blank', 'export stalls at 90 percent'],
  },
} as const

/** made once, found afterwards */
async function seed(request: APIRequestContext): Promise<void> {
  const start = Date.UTC(2026, 11, 20, 8)
  for (const [project, world] of Object.entries(WORLD)) {
    const made = await request.post('/api/v1/projects', { data: { name: project } })
    expect([200, 201, 409], `project ${project}`).toContain(made.status())
    for (let i = 0; i < world.runs; i++) {
      await mkRun(request, project, `${project}#${i}`, {
        title: `${project} run ${i + 1}`,
        results: [{ name: 'smoke', status: 'passed', start: start + i * 60_000 }],
        finish: true,
      })
    }
    const listed = async <T>(path: string) => ((await (await request.get(`${API(project)}/${path}`)).json()) as { data?: T[] }).data ?? []
    const milestones = (await listed<{ name: string }>('milestones')).map((m) => m.name)
    for (const name of world.milestones.filter((n) => !milestones.includes(n))) {
      const res = await request.post(`${API(project)}/milestones`, { data: { name, kind: 'milestone' } })
      expect(res.ok(), `milestone ${name}`).toBe(true)
    }
    const defects = (await listed<{ title: string }>('defects?limit=50&state=open')).map((d) => d.title)
    for (const title of world.defects.filter((t) => !defects.includes(t))) {
      const res = await request.post(`${API(project)}/defects`, { data: { title, category: 'test', note: 'journey-created (switch-answers)' } })
      expect(res.ok(), `defect ${title}`).toBe(true)
    }
  }
}

test.beforeAll(async ({ playwright, baseURL }) => {
  const request = await playwright.request.newContext({ baseURL })
  await seed(request)
  await request.dispose()
})

test.beforeEach(async ({ page }) => {
  if (CLOCK) await page.clock.setFixedTime(CLOCK)
})

/** the evidence shot: nothing unless the recipe asked for one */
async function shot(page: Page, name: string): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  // the pointer off the rows: a hover left by the switcher's pick paints one
  await page.mouse.move(0, 0)
  // a beat for what still paints (a wrong screen stays wrong)
  await page.waitForTimeout(900)
  // repainted whole: settled pixels keep a raster history that can differ by
  // a level between two builds of one screen
  await page.evaluate(async () => {
    const frame = () => new Promise(requestAnimationFrame)
    for (const filter of ['invert(1)', '']) {
      document.documentElement.style.filter = filter
      await frame()
      await frame()
    }
  })
  const png = await page.screenshot({
    path: join(SHOTS, `${name}.png`),
    animations: 'disabled',
    caret: 'hide',
    // the build stamps differ between any two builds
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
  await axeClean(page, name)
}

/** every request the url matches waits, each on its own: the test lets the
 *  Nth in, or fails it, when it chooses */
async function holdEach(page: Page, url: (url: URL) => boolean) {
  const held: { route: Route; done: () => void }[] = []
  await page.route(url, (route) => new Promise<void>((done) => held.push({ route, done })))
  /** resolves when the page has the answer in hand */
  const answered = async (n: number, answer: (route: Route) => Promise<void>) => {
    const request = held[n]!.route.request()
    const settled = page.waitForEvent('requestfinished', (r) => r === request)
    await answer(held[n]!.route)
    held[n]!.done()
    await settled
    // two frames: the page has drawn what the answer did, shots or none
    await page.evaluate(() => new Promise<void>((r) => requestAnimationFrame(() => requestAnimationFrame(() => r()))))
  }
  return {
    seen: () => held.length,
    release: (n: number) => answered(n, (route) => route.continue()),
    fail: (n: number) =>
      answered(n, (route) =>
        route.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: { code: 'internal', message: 'internal error' } }) }),
      ),
  }
}

/** the shell's project switcher, to `project`. Its menu renders the options
 *  in view alone, so a grown world's list is scrolled to the name */
async function switchProject(page: Page, project: string): Promise<void> {
  await page.getByTestId('project-switcher').click()
  const menu = page.locator('.tor-switcher-menu')
  const option = menu.getByText(project, { exact: true })
  const list = menu.locator('.v-vl').first()
  await expect(menu).toBeVisible()
  for (let i = 0; i < 100 && !(await option.count()); i++) {
    await list.evaluate((el) => (el.scrollTop += 120))
    await page.waitForTimeout(30)
  }
  await option.click()
  await expect(menu).toBeHidden()
  await expect(page).toHaveURL((u) => u.pathname.includes(`/projects/${project}/`))
}

const milestoneList = (project: string) => (u: URL) => u.pathname === `${API(project)}/milestones`
const unassignedBadge = (project: string) => (u: URL) =>
  u.pathname === `${API(project)}/testruns` && u.searchParams.get('limit') === '1'
const row = (page: Page, name: string) => page.getByTestId(`milestone-row-${name}`)
const badge = (page: Page) => page.locator('[data-testid="milestones-tab-unassigned"] .tab-count')
const skeleton = (page: Page) => page.getByTestId('milestones-view').locator('.skel').first()
const errorState = (page: Page) => page.getByTestId('milestones-view').locator('[role="alert"]')

/** zz-away, away to zz-away-b and back, every read of zz-away held */
async function awayAndBack(page: Page) {
  const list = await holdEach(page, milestoneList(A))
  const total = await holdEach(page, unassignedBadge(A))
  await page.goto(AT(A, 'milestones'))
  await expect.poll(list.seen).toBe(1)
  await expect.poll(total.seen).toBe(1)
  await switchProject(page, B)
  await expect(row(page, 'other-2.0')).toBeVisible()
  await expect(badge(page)).toHaveText('3')
  await switchProject(page, A)
  await expect.poll(list.seen).toBe(2)
  await expect.poll(total.seen).toBe(2)
  await expect(row(page, 'other-2.0')).toHaveCount(0)
  return { list, total }
}

/** what the Milestones page says right now */
const said = async (page: Page) => ({
  firstRow: await row(page, 'away-1.0').count(),
  placeholder: await skeleton(page).count(),
  error: await errorState(page).count(),
  badge: await badge(page).innerText(),
})

for (const p of POSES as Pose[]) {
  test(`M1, away and back with the first visit's answers let in first: the placeholder stands, ${p.tag}`, async ({ page, clean }) => {
    await pose(page, p)
    const { list, total } = await awayAndBack(page)
    await list.release(0)
    await total.release(0)
    await shot(page, `m1-first-let-in-${p.tag}`)
    const held = await said(page)

    await list.release(1)
    await total.release(1)
    await expect(row(page, 'away-1.0')).toBeVisible()
    await expect(badge(page)).toHaveText('2')
    await shot(page, `m1-settled-${p.tag}`)

    expect(held, 'the second visit is still being read').toEqual({ firstRow: 0, placeholder: 1, error: 0, badge: '·' })
    clean('M1')
  })

  test(`M2, the first visit's failure landing over the second's answers says nothing, ${p.tag}`, async ({ page }) => {
    await pose(page, p)
    const { list, total } = await awayAndBack(page)
    await list.release(1)
    await total.release(1)
    await expect(row(page, 'away-1.0')).toBeVisible()
    await expect(badge(page)).toHaveText('2')
    await list.fail(0)
    await total.fail(0)
    await shot(page, `m2-first-failed-late-${p.tag}`)

    expect(await said(page)).toEqual({ firstRow: 1, placeholder: 0, error: 0, badge: '2' })
  })

  test(`M3, a dry run of the former project is gone after a switch, ${p.tag}`, async ({ page, clean }) => {
    await pose(page, p)
    const preview = page.getByTestId('rederive-preview-result')
    await page.goto(AT(A, 'milestones'))
    await expect(row(page, 'away-1.0')).toBeVisible()
    await page.getByTestId('rederive-toggle').click()
    await page.getByTestId('rederive-preview').click()
    await expect(preview).toBeVisible()
    await shot(page, `m3-preview-a-${p.tag}`)

    await switchProject(page, B)
    await expect(row(page, 'other-2.0')).toBeVisible()
    await expect(badge(page)).toHaveText('3')
    await shot(page, `m3-switched-${p.tag}`)
    const switched = { body: await page.getByTestId('rederive-body').count(), preview: await preview.count() }

    expect(switched, 'the panel stays open, with no dry run of the former project').toEqual({ body: 1, preview: 0 })
    clean('M3')
  })

  test(`D1, Defects at ?status=open&q=login, switched: no chip pressed, the new project read in full, ${p.tag}`, async ({ page, clean }) => {
    const asked: URLSearchParams[] = []
    const former: URLSearchParams[] = []
    page.on('request', (r) => {
      const u = new URL(r.url())
      if (u.pathname === `${API(B)}/defects`) asked.push(u.searchParams)
      if (u.pathname === `${API(A)}/defects` && u.searchParams.get('limit') !== '1') former.push(u.searchParams)
    })
    await pose(page, p)
    const list = page.getByTestId('defect-list')
    await page.goto(`${AT(A, 'defects')}?status=open&q=login`)
    await expect(list.getByText('login 500s on retry').first()).toBeVisible()
    await expect(page.getByTestId('status-open')).toHaveAttribute('aria-pressed', 'true')
    await expect(list.getByText('checkout never settles')).toHaveCount(0)
    await shot(page, `d1-settled-a-${p.tag}`)

    await switchProject(page, B)
    // a row both sides show: the switched list has answered
    await expect(list.getByText('login page is blank').first()).toBeVisible()
    await shot(page, `d1-switched-${p.tag}`)
    const switched = {
      query: new URL(page.url()).search,
      open: await page.getByTestId('status-open').getAttribute('aria-pressed'),
      total: await page.getByTestId('status-total').getAttribute('aria-pressed'),
      other: await list.getByText('export stalls at 90 percent').count(),
    }

    // the link's word is a term of the bar's filter (openspec
    // fix-reader-visible-defects, R10): no read carries it as ?q=
    expect(former.length).toBeGreaterThan(0)
    for (const q of former) expect([q.get('q'), q.get('filter')], 'the former project is asked with the filter').toEqual([null, 'title~=login'])
    expect(switched.query, 'the switcher drops the query').toBe('')
    expect(switched.open, 'no chip stays pressed').toBe('false')
    expect(switched.total).toBe('true')
    expect(switched.other, 'the row the former search would hide').toBeGreaterThan(0)
    expect(asked.length).toBeGreaterThan(0)
    expect(asked.filter((q) => q.has('q') || q.has('filter')), 'no read under a former key').toEqual([])
    clean('D1')
  })

  test(`D2, Defects under a structured filter, switched: the bar is empty, ${p.tag}`, async ({ page, clean }) => {
    await pose(page, p)
    const list = page.getByTestId('defect-list')
    const bar = page.getByRole('search', { name: 'Filter defects' })
    await page.goto(`${AT(A, 'defects')}?filter=${encodeURIComponent('title~=checkout')}`)
    await expect(list.getByText('checkout never settles').first()).toBeVisible()
    await expect(list.getByText('login 500s on retry')).toHaveCount(0)
    await expect(bar).toContainText('checkout')
    await shot(page, `d2-settled-a-${p.tag}`)

    await switchProject(page, B)
    // the former filter matches nothing of B: the base has no row to wait for
    await expect(page.locator('.lane-wait')).toHaveCount(0)
    await expect(page.getByTestId('status-total')).toBeEnabled()
    await shot(page, `d2-switched-${p.tag}`)
    const switched = { bar: await bar.innerText(), rows: await list.getByText('export stalls at 90 percent').count() }

    expect(switched.bar, 'the bar holds no token of the former filter').not.toContain('checkout')
    expect(switched.rows).toBeGreaterThan(0)
    clean('D2')
  })

  // no `clean`: the refused read is the cell's own condition
  test(`D3, Defects under a refused filter, switched: no refusal stands while the new project is read, ${p.tag}`, async ({ page }) => {
    await pose(page, p)
    const refusal = page.getByTestId('filter-error')
    await page.goto(`${AT(A, 'defects')}?filter=${encodeURIComponent('nope==1')}`)
    await expect(refusal).toBeVisible()
    await shot(page, `d3-refused-a-${p.tag}`)

    const reads = await holdEach(page, (u) => u.pathname === `${API(B)}/defects`)
    await switchProject(page, B)
    await expect.poll(reads.seen).toBeGreaterThan(0)
    await shot(page, `d3-reading-b-${p.tag}`)

    expect(await refusal.count()).toBe(0)
  })
}
