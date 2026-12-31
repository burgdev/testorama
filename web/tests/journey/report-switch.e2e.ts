/**
 * Journeys: the report's late answers (openspec fix-late-answers-and-order,
 * lot 2, items 3, 4 and 5).
 *
 * Each cell stages one condition, SHOOTS inside it and only then asserts, so
 * the same file is the lot's evidence recipe on both sides (design,
 * "Evidence"): with SWITCH_SHOTS set, every shot lands there with a
 * manifest.json of SWITCH_COMMIT and each sha256, and SWITCH_CLOCK (ms) is
 * the one instant both sides read as "now"; unset, no file is written.
 * EVERY shot of a cell comes before EVERY assertion of it: the base's run
 * reds at the end and still leaves the settled pictures the pair compares.
 *
 * S1 (item 3): run A is read and pinned; the run switcher goes to run B whose
 * read is held. The head, the actions menu and the Meta tab name B alone.
 * S2 (item 4): the run's suggestions held, its defect read: the pager states
 * no number and takes no step; then "1 / 5", the Next verb in its place.
 * S3 (item 5): the run's defects answer 500 and no suggestion: the error with
 * Retry, never "No defects". S4 (item 5): the suggestions answer 500 under a
 * landed defect: the row and one note with Retry. S5: the note's Retry takes
 * a finger.
 *
 * THE FIXTURE is a project of its own, `zz-switch`: run A with five failing
 * tests of five causes, the timeout's suggestion confirmed (one defect, four
 * suggestions), pinned, and carrying the wrapper's executor context (its
 * fact line's build chip, its Meta tab's executor rows); run B all passed.
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import type { APIRequestContext, Page } from '@playwright/test'
import { test, expect } from './helpers'
import { axeClean, mkRun, pose, POSES, PHONE, postResults, type Pose } from './falseFactsWorld'

const SHOTS = process.env.SWITCH_SHOTS ?? ''
const COMMIT = process.env.SWITCH_COMMIT ?? 'unnamed'
const CLOCK = Number(process.env.SWITCH_CLOCK ?? 0)

const PROJECT = 'zz-switch'
const API = `/api/v1/projects/${PROJECT}`
const AT = `/spaces/general/projects/${PROJECT}/testruns`

const FAILURES = [
  ['checkout', 'TimeoutError: checkout did not settle'],
  ['refund', 'AssertionError: the refund total is wrong'],
  ['voucher', 'KeyError: the voucher is missing'],
  ['gateway', 'ConnectionError: the payment gateway refused'],
  ['currency', 'ValueError: the currency is unknown'],
] as const

interface World {
  a: string
  b: string
  defect: string
}
let world: World

/** made once, found afterwards */
async function seed(request: APIRequestContext): Promise<World> {
  const made = await request.post('/api/v1/projects', { data: { name: PROJECT } })
  expect([200, 201, 409], `project ${PROJECT}`).toContain(made.status())
  const start = Date.UTC(2026, 11, 20, 8)
  // B first: run A is the newest, and each keeps its own start
  const b = await mkRun(request, PROJECT, `${PROJECT}#b`, {
    title: 'Switch run B',
    results: FAILURES.map(([name], i) => ({ name, status: 'passed' as const, start: start + i * 1000 })),
    finish: true,
  })
  // run A carries the wrapper's executor context (the create body's
  // `executor`): its fact line shows the build chip and its Meta tab the
  // executor rows, two facts of A the held head must not keep
  const madeA = await request.post(`/api/v1/projects/${PROJECT}/testruns`, {
    data: {
      external_ref: `${PROJECT}#a`,
      title: 'Switch run A',
      executor: { name: 'switch-ci', type: 'jenkins', buildName: 'switch', buildOrder: 41, buildUrl: 'https://ci.example.test/41' },
    },
  })
  expect(madeA.ok(), `run ${PROJECT}#a`).toBe(true)
  const aBody = (await madeA.json()) as { data?: { id: string }; id?: string }
  const a = aBody.data?.id ?? aBody.id!
  if (madeA.status() === 201) {
    await postResults(
      request,
      PROJECT,
      a,
      `${PROJECT}#a`,
      FAILURES.map(([name, message], i) => ({ name, status: 'failed' as const, start: start + 3_600_000 + i * 1000, message })),
    )
    const done = await request.post(`/api/v1/projects/${PROJECT}/testruns/${a}/finish`, { data: { finish_reason: 'explicit' } })
    expect(done.ok(), `finish ${PROJECT}#a`).toBe(true)
  }
  const defects = async () =>
    ((await (await request.get(`${API}/defects?limit=5&state=all`)).json()) as { data?: { id: string }[] }).data ?? []
  let defect = (await defects())[0]?.id
  if (!defect) {
    let timeout: { id: string } | undefined
    await expect
      .poll(async () => {
        const open = (await (await request.get(`${API}/triage/queue?testrun=${a}&state=open&kind=fingerprint&limit=20`)).json()) as {
          data?: { id: string; sampleMessage?: string }[]
        }
        timeout = open.data?.find((s) => s.sampleMessage?.startsWith('TimeoutError'))
        return open.data?.length ?? 0
      }, { message: 'the five causes are suggested', timeout: 20_000 })
      .toBe(FAILURES.length)
    const confirmed = await request.post(`${API}/triage/queue/${timeout!.id}/confirm`, { data: {} })
    expect(confirmed.ok(), 'the suggestion is confirmed').toBe(true)
    defect = ((await confirmed.json()) as { data: { defectId: string } }).data.defectId
    const pinned = await request.post(`${API}/testruns/${a}/pin`, { data: { reason: 'the switch journey' } })
    expect(pinned.ok(), 'run A is pinned').toBe(true)
  }
  return { a, b, defect }
}

test.beforeAll(async ({ playwright, baseURL }) => {
  const request = await playwright.request.newContext({ baseURL })
  world = await seed(request)
  await request.dispose()
})

test.beforeEach(async ({ page }) => {
  if (CLOCK) await page.clock.setFixedTime(CLOCK)
})

/** the evidence shot: nothing unless the recipe asked for one */
async function shot(page: Page, name: string): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  // a beat for what still paints (a wrong screen stays wrong)
  await page.waitForTimeout(900)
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

/** a route whose answers wait until release() */
async function hold(page: Page, url: (url: URL) => boolean): Promise<{ release: () => void; seen: () => number }> {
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

const runDefects = (u: URL) => u.pathname === `${API}/defects`
const runQueue = (u: URL) => u.pathname === `${API}/triage/queue` && u.searchParams.has('testrun')
const refuse = (page: Page, url: (url: URL) => boolean) =>
  page.route(url, (route) =>
    route.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: { code: 'internal', message: 'internal error' } }) }),
  )

const title = (page: Page) => page.locator('.rp-panehead h1')
const pager = (page: Page) => page.getByTestId('defect-pager-pos')
const next = (page: Page) => page.getByTestId('defect-next')
const pane = (page: Page) => page.getByTestId('pane-panel-defects')
/** the Defects tab past its placeholder, whatever it then says */
async function tabAnswered(page: Page): Promise<void> {
  await expect(pane(page)).toBeVisible()
  await expect(page.getByTestId('run-defects-loading')).toHaveCount(0)
}

/** the WCAG ratio of an element's text on the first painted surface under it */
const ratio = (page: Page, testid: string, child = '') =>
  page.getByTestId(testid).evaluate((root, selector) => {
    const el = (selector ? root.querySelector(selector) : root) as HTMLElement
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 1
    const paint = canvas.getContext('2d', { willReadFrequently: true })!
    const rgba = (color: string) => {
      paint.clearRect(0, 0, 1, 1)
      paint.fillStyle = color
      paint.fillRect(0, 0, 1, 1)
      return paint.getImageData(0, 0, 1, 1).data
    }
    let under: HTMLElement | null = el
    let ground = rgba('#fff')
    for (; under; under = under.parentElement) {
      const c = rgba(getComputedStyle(under).backgroundColor)
      if (c[3] === 255) {
        ground = c
        break
      }
    }
    const light = (c: Uint8ClampedArray) => {
      const [r, g, b] = [c[0]!, c[1]!, c[2]!].map((v) => {
        const s = v / 255
        return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
      })
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
    }
    const [hi, lo] = [light(rgba(getComputedStyle(el).color)), light(ground)].sort((x, y) => y - x)
    return Math.round(((hi! + 0.05) / (lo! + 0.05)) * 100) / 100
  }, child)

for (const p of POSES as Pose[]) {
  const narrow = p.size.width < 1024

  test(`S1, a switch with the new run's read held: the head, the menu and Meta name it alone, ${p.tag}`, async ({ page, clean }) => {
    await pose(page, p)
    await page.goto(`${AT}/${world.a}/report`)
    await expect(title(page)).toHaveText('Switch run A')
    await expect(page.getByTestId('rp-pinned-tag')).toBeVisible()
    await expect(page.locator('.rp-build-fact')).toHaveText('build 41')
    if (!narrow) await expect(page.getByTestId('report-overview-pane')).toContainText('Switch run A')
    await expect(page.getByTestId('pane-panel-tests').locator('.trow').first()).toBeVisible()
    await shot(page, `s1-settled-a-${p.tag}`)
    if (SHOTS) await axeClean(page, `S1 settled A ${p.tag}`)

    const read = await hold(page, (u) => u.pathname === `${API}/testruns/${world.b}`)
    await page.getByTestId('run-switcher').first().click()
    // the lineage is the default view (run A's external ref): all runs
    await page.getByTestId('run-switcher-scope').click()
    await page.getByTestId(`run-switcher-opt-${world.b}`).click()
    await expect(page).toHaveURL((u) => u.pathname.includes(world.b))
    await expect.poll(read.seen).toBeGreaterThan(0)
    await shot(page, `s1-held-${p.tag}`)
    if (SHOTS) await axeClean(page, `S1 held ${p.tag}`)
    const held = {
      title: await title(page).innerText(),
      sub: (await page.locator('.rp-sub').innerText()).trim(),
      facts: await page.getByTestId('run-time-fact').count(),
      build: await page.locator('.rp-build-fact').count(),
      pinned: await page.getByTestId('rp-pinned-tag').count(),
    }
    await page.getByTestId('report-menu').click()
    await expect(page.getByTestId('menu-compare')).toBeVisible()
    await shot(page, `s1-held-menu-${p.tag}`)
    if (SHOTS) await axeClean(page, `S1 held menu ${p.tag}`)
    const verbs = (await page.getByTestId('menu-pin').count()) + (await page.getByTestId('menu-hide').count())
    await page.keyboard.press('Escape')
    await expect(page.getByTestId('menu-compare')).toHaveCount(0)
    await page.getByTestId('pane-tab-meta').click()
    await expect(page.getByTestId('pane-panel-meta')).toBeVisible()
    await shot(page, `s1-held-meta-${p.tag}`)
    if (SHOTS) await axeClean(page, `S1 held Meta ${p.tag}`)
    const meta = {
      loading: await page.getByTestId('run-meta-loading').isVisible(),
      text: await page.getByTestId('run-meta-body').innerText(),
      links: await page.getByTestId('run-meta-links').count(),
    }

    // the condition is over: the new run lands, and its settled screen is
    // shot before the cell reads what it caught inside the condition
    read.release()
    await expect(title(page)).toHaveText('Switch run B')
    await page.getByTestId('pane-tab-tests').click()
    await expect(page.getByTestId('pane-panel-tests').locator('.trow').first()).toBeVisible()
    if (!narrow) await expect(page.getByTestId('report-overview-pane')).toContainText('Switch run B')
    await shot(page, `s1-settled-b-${p.tag}`)
    if (SHOTS) await axeClean(page, `S1 settled B ${p.tag}`)

    const short = `RUN-${world.b.slice(-7)}`
    // the id chip's prefix and tail are two inline boxes: innerText breaks
    // the line between them
    const bare = (s: string) => s.replace(/\s+/g, '').toUpperCase()
    expect(bare(held.title)).toBe(bare(short))
    expect(bare(held.sub), 'no chip, word or tag of run A').toBe(bare(short))
    expect(held.facts, 'no fact line').toBe(0)
    expect(held.build, 'no build chip of run A').toBe(0)
    expect(held.pinned).toBe(0)
    expect(verbs, 'no Keep forever or Hide verb').toBe(0)
    expect(meta.loading, 'the Meta tab waits as at a first load').toBe(true)
    expect(meta.text, 'no property of the former run').not.toMatch(/switch-ci|jenkins|Executor|Environments/)
    expect(meta.text, 'nothing is said of an unread run').not.toContain('No metadata')
    expect(meta.links).toBe(0)
    clean('S1')
  })

  test(`S2, the suggestions held: the pager waits for both feeds, ${p.tag}`, async ({ page, clean }) => {
    await pose(page, p)
    const queue = await hold(page, runQueue)
    // below wide no row is picked for the reader: the address names the pick
    await page.goto(`${AT}/${world.a}/report#tab=defects${narrow ? `&pick=${world.defect}` : ''}`)
    await expect.poll(queue.seen).toBeGreaterThan(0)
    await expect(next(page)).toBeVisible()
    await shot(page, `s2-queue-held-${p.tag}`)
    if (SHOTS) await axeClean(page, `S2 held ${p.tag}`)
    // the place is the pager's own box: at both widths the arrows hang off
    // the pane's right edge, so a collapsed position would move the title
    // (the sheet) or the spacer (the bar), never the arrows
    const held = { text: await pager(page).innerText(), off: await next(page).isDisabled(), box: await pager(page).boundingBox() }

    // the condition is over: the queue answers, the settled tab is shot
    queue.release()
    await expect(pager(page)).toHaveText('1 / 5')
    await expect(next(page)).toBeEnabled()
    const settled = await pager(page).boundingBox()
    await shot(page, `s2-settled-${p.tag}`)
    if (SHOTS) await axeClean(page, `S2 settled ${p.tag}`)

    expect(held.text).toBe('')
    expect(held.off).toBe(true)
    expect(held.box, 'the pager keeps a place while it waits').not.toBeNull()
    expect(settled, 'the pager held its place').toEqual(held.box)
    clean('S2')
  })

  test(`S3, the defects read failed and no suggestion: the error with Retry, never "none", ${p.tag}`, async ({ page }) => {
    await pose(page, p)
    await refuse(page, runDefects)
    await page.route(runQueue, (route) => route.fulfill({ json: { data: [], page: { total: 0 } } }))
    await page.goto(`${AT}/${world.a}/report#tab=defects`)
    await tabAnswered(page)
    await shot(page, `s3-defects-failed-${p.tag}`)
    if (SHOTS) await axeClean(page, `S3 failed ${p.tag}`)

    await expect(pane(page)).toContainText('Defects unavailable: server error (500)')
    await expect(pane(page)).not.toContainText('No defects')
    const retry = pane(page).getByRole('button', { name: 'Retry' })
    await expect(retry).toBeVisible()
    const said = await ratio(page, 'pane-panel-defects', '[role="alert"]')
    console.log(`S3 ${p.tag}: the error's words ${said}:1`)
    expect(said).toBeGreaterThanOrEqual(4.5)

    await page.unroute(runDefects)
    await retry.click()
    await expect(pane(page).getByText('TimeoutError').first()).toBeVisible()
    await expect(pane(page)).not.toContainText('unavailable')
  })

  test(`S4, the suggestions read failed under a landed defect: the row and one note, ${p.tag}`, async ({ page }) => {
    await pose(page, p)
    await refuse(page, runQueue)
    await page.goto(`${AT}/${world.a}/report#tab=defects`)
    await tabAnswered(page)
    await expect(pane(page).getByText('TimeoutError').first()).toBeVisible()
    if (!narrow) await expect(pager(page)).toBeVisible()
    await shot(page, `s4-queue-failed-${p.tag}`)
    if (SHOTS) await axeClean(page, `S4 failed ${p.tag}`)

    const note = page.getByTestId('run-defects-note')
    await expect(note).toContainText('Suggestions unavailable: server error (500).')
    await expect(pane(page)).not.toContainText('No defects')
    if (!narrow) await expect(pager(page)).toHaveText('1 / 1')
    const text = await ratio(page, 'run-defects-note')
    const verb = await ratio(page, 'run-defects-retry')
    console.log(`S4 ${p.tag}: note ${text}:1, Retry ${verb}:1`)
    expect(text).toBeGreaterThanOrEqual(4.5)
    expect(verb).toBeGreaterThanOrEqual(4.5)

    await page.unroute(runQueue)
    await page.getByTestId('run-defects-retry').click()
    await expect(note).toHaveCount(0)
    await expect(pane(page).getByText('KeyError').first()).toBeVisible()
  })
}

test.describe('on a touch screen', () => {
  test.use({ hasTouch: true, isMobile: true, viewport: PHONE })

  test('S5, the note’s Retry takes a finger: 44 px where the tap lands', async ({ page }) => {
    await refuse(page, runQueue)
    await page.goto(`${AT}/${world.a}/report#tab=defects`)
    await tabAnswered(page)
    const retry = page.getByTestId('run-defects-retry')
    await retry.scrollIntoViewIfNeeded()
    const hit = await retry.evaluate((el) => {
      const r = el.getBoundingClientRect()
      const x = r.left + r.width / 2
      const y = r.top + r.height / 2
      const own = (px: number, py: number) => el.contains(document.elementFromPoint(px, py))
      const reach = (dx: number, dy: number) => {
        let d = 0
        while (d < 40 && own(x + dx * (d + 1), y + dy * (d + 1))) d++
        return d
      }
      return { width: reach(-1, 0) + reach(1, 0) + 1, height: reach(0, -1) + reach(0, 1) + 1, coarse: matchMedia('(pointer: coarse)').matches }
    })
    console.log(`S5: the Retry takes ${hit.width} by ${hit.height} px, coarse ${hit.coarse}`)
    expect(hit.coarse).toBe(true)
    // the verb's band: 44 tall by the control's own width (a text control
    // keeps its width, STYLEGUIDE "A11y floors"), never under the fine floor
    expect(hit.height).toBeGreaterThanOrEqual(43)
    expect(hit.width).toBeGreaterThanOrEqual(24)
    await page.unroute(runQueue)
    await retry.tap()
    await expect(page.getByTestId('run-defects-note')).toHaveCount(0)
  })
})
