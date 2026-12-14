/**
 * fix-switcher-cursor-after-filter (design 4, pins 1 to 5): THE CURSOR
 * BELONGS TO A TESTRUN, NEVER TO A POSITION. The run switcher's keyboard
 * cursor (the option `aria-activedescendant` names, the one row under the
 * active class) is held by a testrun: the open hands it the current
 * testrun, and every change of the listed rows rests it on that testrun
 * wherever it is still listed, else on the first match. Before this change
 * the cursor was an index: a filter that removed a row above the current
 * testrun rested it on the testrun that took that index, and Enter opened
 * it; the scope toggle parked it on the newest testrun; a walk off the
 * current testrun was undone by the next filter.
 *
 * Cells (a real browser, Chromium, 1440 by 900 with a fine pointer), each
 * stating its world as facts read before it walks:
 *   pin 1  the report's trail switcher over every testrun of the project:
 *          "kept" typed a letter at a time keeps the cursor on the current
 *          testrun, at its place in the narrowed list; Enter stays quiet
 *   pin 2  the compare page's Base and Current selectors (found by their
 *          accessible names inside `.cv-actions`: the shell's trail carries
 *          a switcher on the report alone): the cursor on each selector's
 *          own testrun; Enter leaves `?base=` and the page's testrun
 *   pin 3  "passed" typed leaves the current testrun (failed) out: the
 *          cursor on the first match; Enter opens it
 *   pin 4  the scope toggle, read at once: the cursor on the current
 *          testrun (focus put back on the quick filter first: a pointer
 *          toggle leaves it on the scope button, where Enter re-toggles)
 *   pin 5  two walks from a reopen: a filter that keeps the walked testrun
 *          keeps the cursor on it; Enter opens the walked testrun
 *
 * THE WORLD is made here through the public API: five testruns of ONE
 * PROJECT of their own (a failed test restarts Playwright's worker and this
 * file's beforeAll with it: a project per world keeps every world's list
 * exact; its id sorts after the demo project's, so it takes no rail link of
 * another journey), created oldest first, one ref each (a testrun's identity
 * is (project, external_ref): the scoped lineage lists the current testrun
 * alone), so `created:desc` reads newest first: `Kept one`, `Kept two`,
 * `Kept three` (THE CURRENT, one failed result), `Kept six`, `Dropped
 * seven`. The current testrun sits at index 2; "kept" keeps four testruns
 * and removes the newest; "passed" removes the current testrun and keeps
 * four. The refs share no letter of the filters' words (the quick filter
 * matches the ref and the id too).
 *
 * THE ROAD to every testrun of the project with the cursor on the page's
 * testrun is the same in every cell: open (the scoped lineage: one row),
 * the scope toggle, a close through the engine's exit fade, a reopen (the
 * scope sticks; the open finds the page's testrun in the cached rows). A
 * filter typed right after the toggle would read the toggle's defect, not
 * the filter's. Every cell states the rows before it walks and records each
 * read; the reopen's cursor is asserted where a pin states it (pin 1) or
 * walks from it (pin 5), and each cell asserts its own pin's statements
 * alone, so a mutant's reds are the design's. The pins are SOFT: a red cell
 * still walks its whole road (the before, on a tree without the fix).
 *
 * NO READ FOLLOWS A FIXED SLEEP (journey-battery's law, "A journey waits on a
 * stable fact"): each waits ONE fact by a soft web-first assertion and then
 * reads and records: the cursor's index after a filter is typed or the
 * arrows walk, the options' count where the list lands (the reopen, the
 * toggle), the panel gone and the URL after Enter. At the reopen the fact is
 * the count, never the cursor's index: that one belongs to the pins that
 * state it (a wait that asserted it would red cells the design counts green
 * under a mutant). A wait that never comes gives up softly, and the cell
 * walks on to its pins.
 */
import { test, expect, appReady } from './helpers'
import type { APIRequestContext, Locator, Page } from '@playwright/test'

const STAMP = String(Date.now())
const PROJECT = `run-cursor-${STAMP}`
const PANEL = '.tor-pop'
const OPTIONS = `${PANEL} [role="option"]`
const FILTER = `${PANEL} [data-testid="run-switcher-filter"]`
const SCOPE = `${PANEL} [data-testid="run-switcher-scope"]`
/** the report's trail carries ONE switcher; the compare page's two sit in its actions row */
const TRAIL_SWITCHER = `[data-testid="run-switcher"]`
const COMPARE_ACTIONS = '.cv-actions'

type WorldRun = { key: string; title: string; ref: string; failed: boolean }
/** created oldest first; `created:desc` lists them newest first */
const WORLD: WorldRun[] = [
  { key: 'one', title: 'Kept one', ref: `cr-${STAMP}-1`, failed: false },
  { key: 'two', title: 'Kept two', ref: `cr-${STAMP}-2`, failed: false },
  { key: 'three', title: 'Kept three', ref: `cr-${STAMP}-3`, failed: true },
  { key: 'six', title: 'Kept six', ref: `cr-${STAMP}-6`, failed: false },
  { key: 'seven', title: 'Dropped seven', ref: `cr-${STAMP}-7`, failed: false },
]
/** THE WORLD's rows, newest first: the current testrun sits at index 2 */
const NEWEST_FIRST = WORLD.map((w) => w.title).reverse()
const CURRENT = 'Kept three'
/** "kept" keeps four testruns and removes the newest */
const KEPT_ROWS = NEWEST_FIRST.filter((t) => t !== 'Dropped seven')
/** "passed" removes the current testrun (failed) and keeps four */
const PASSED_ROWS = NEWEST_FIRST.filter((t) => t !== CURRENT)

type ListItem = { id: string; title?: string; verdict?: string; lifecycle?: string }
/** the world's testrun ids by key */
const world: Record<string, string> = {}

// ── the world, through the public API ─────────────────────────────────────

/** one result: the current testrun's fails, the others' passes (the demo
 *  seed's own wire: the JSON array body) */
async function postOneResult(request: APIRequestContext, id: string, w: WorldRun): Promise<void> {
  const start = Date.now() - 60_000
  const results = [{ uuid: `${w.ref}-only`, name: w.failed ? 'api/login' : 'checkout', status: w.failed ? 'failed' : 'passed', stage: 'finished', start, stop: start + 800 }]
  const r = await request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/results`, { data: results })
  expect(r.status(), `the result of ${w.title}`).toBe(200)
}

async function listRuns(request: APIRequestContext): Promise<ListItem[]> {
  const r = await request.get(`/api/v1/projects/${PROJECT}/testruns?limit=50&order=created:desc`)
  expect(r.status(), 'the project\'s testruns').toBe(200)
  const body = (await r.json()) as { data?: ListItem[] } | ListItem[]
  return Array.isArray(body) ? body : (body.data ?? [])
}

test.beforeAll(async ({ request }) => {
  for (const w of WORLD) {
    const r = await request.post(`/api/v1/projects/${PROJECT}/testruns`, { data: { external_ref: w.ref, title: w.title } })
    expect([200, 201], `create ${w.title}: ${r.status()}`).toContain(r.status())
    const body = (await r.json()) as { data?: { id: string } | null; id?: string }
    const id = body.data?.id ?? body.id
    expect(id, `create ${w.title}: the answer carries an id`).toBeTruthy()
    world[w.key] = id!
    if (r.status() === 201) {
      await postOneResult(request, id!, w)
      const finished = await request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } })
      expect(finished.status(), `${w.title} finishes`).toBe(200)
    }
  }
  // the world's facts off the list wire: the project's testruns are THE
  // WORLD, in its order, each with its verdict
  const rows = await listRuns(request)
  expect(rows.map((r) => r.title), 'the world, newest first, and nothing else').toEqual(NEWEST_FIRST)
  for (const w of WORLD) {
    const row = rows.find((r) => r.id === world[w.key])
    expect(row?.lifecycle, `${w.title} is finished`).toBe('finished')
    expect(row?.verdict, `${w.title}'s verdict`).toBe(w.failed ? 'failed' : 'passed')
  }
  console.log(`world: ${WORLD.map((w) => `${w.title} ${world[w.key]}`).join(', ')} (project ${PROJECT}, stamp ${STAMP})`)
})

// ── the reads ─────────────────────────────────────────────────────────────

const panelCount = (page: Page) => page.locator(PANEL).count()

type PanelRead = {
  /** the quick filter's text */
  text: string
  /** the listed rows' titles, in order */
  rows: string[]
  /** the rows under `aria-selected` */
  selected: string[]
  /** the rows under the active class */
  active: string[]
  /** the index of the option `aria-activedescendant` names, -1 for none */
  descendant: number
  /** the quick filter holds focus */
  filterFocused: boolean
  /** the scope toggle's pressed state */
  scope: string | null
}

async function readPanel(page: Page): Promise<PanelRead> {
  return page.locator(PANEL).evaluate((panel) => {
    const title = (o: Element) => (o.querySelector('.rs-title')?.textContent ?? '').trim()
    const filter = panel.querySelector<HTMLInputElement>('[data-testid="run-switcher-filter"]')
    const opts = [...panel.querySelectorAll('[role="option"]')]
    const ad = filter?.getAttribute('aria-activedescendant') || ''
    return {
      text: filter?.value ?? '',
      rows: opts.map(title),
      selected: opts.filter((o) => o.getAttribute('aria-selected') === 'true').map(title),
      active: opts.filter((o) => o.classList.contains('active')).map(title),
      descendant: ad ? opts.findIndex((o) => o.id === ad) : -1,
      filterFocused: filter !== null && document.activeElement === filter,
      scope: panel.querySelector('[data-testid="run-switcher-scope"]')?.getAttribute('aria-pressed') ?? null,
    }
  })
}

/** the cursor rests on `title`, alone, at `index`: the descendant names its
 *  option, ONE option is selected, ONE row wears the active class */
function expectCursorOn(read: PanelRead, title: string, index: number, cell: string): void {
  expect.soft(read.selected, `${cell}: one option is selected, the cursor's testrun`).toEqual([title])
  expect.soft(read.active, `${cell}: one row wears the active class, the cursor's`).toEqual([title])
  expect.soft(read.descendant, `${cell}: aria-activedescendant names the cursor's option`).toBe(index)
  expect.soft(read.rows[index], `${cell}: the option at the cursor's index`).toBe(title)
}

/** the world's rows as a fact, read before a cell walks: the list holds THE
 *  WORLD's testruns, newest first, and nothing else (a selector leaves the
 *  page's other side out: by its id, the titles repeat across worlds) */
function expectWorldRows(read: PanelRead, cell: string, ...leftOut: string[]): void {
  const wanted = WORLD.filter((w) => !leftOut.includes(w.key)).reverse()
  expect.soft(read.rows, `${cell}: the world's testruns, newest first`).toEqual(wanted.map((w) => w.title))
  for (const key of leftOut) {
    expect.soft(read.rows.includes(WORLD.find((w) => w.key === key)!.title), `${cell}: ${world[key]} (${WORLD.find((w) => w.key === key)!.title}) is left out`).toBe(false)
  }
}

const record = (cell: string, step: string, read: PanelRead) =>
  console.log(`read ${cell} ${step}: filter "${read.text}"; rows ${JSON.stringify(read.rows.slice(0, 6))}${read.rows.length > 6 ? ' …' : ''}; cursor ${read.descendant >= 0 ? `"${read.rows[read.descendant]}" at index ${read.descendant}` : 'none'}; selected ${JSON.stringify(read.selected)}; filter focused ${read.filterFocused}; scope ${read.scope}`)

// ── the facts a read waits (each ONE, soft and web-first: it retries by
// itself under playwright.config.ts's standard 8 s expect timeout, and a
// tree without the fix gives up softly, so the cell walks on) ──

/** the cursor's index: the search's `aria-activedescendant` names the option
 *  at `at` (an option's id ends `-opt-<index>`) */
async function cursorIndex(page: Page, at: number, note: string): Promise<void> {
  await expect.soft(page.locator(FILTER), `${note}: the cursor's index`).toHaveAttribute('aria-activedescendant', new RegExp(`-opt-${at}$`))
}

/** the options' count: the list has landed and rendered */
async function optionsCount(page: Page, count: number, note: string): Promise<void> {
  await expect.soft(page.locator(OPTIONS), note).toHaveCount(count)
}

/** the panel has left the page */
async function panelGone(page: Page, note: string): Promise<void> {
  await expect.soft(page.locator(PANEL), note).toHaveCount(0)
}

/** the page shows the report of a testrun of the world */
const reportUrl = (key: string) => new RegExp(`/testruns/${world[key]}/report(?:[?#]|$)`)

/** THE ROAD to every testrun of the project with the cursor on the page's
 *  testrun (`own`: its key in the world; `leftOut`: the keys the selector
 *  leaves out, the page's other side): open (the scoped lineage: that
 *  testrun's row alone), the scope toggle, a close through the engine's exit
 *  fade, a reopen (the scope sticks). Returns the panel at the reopen */
async function openEveryRun(page: Page, trigger: Locator, cell: string, own: string, leftOut: readonly string[] = []): Promise<PanelRead> {
  await trigger.click()
  await expect(page.locator(PANEL), `${cell}: the panel opens`).toBeVisible()
  await expect(page.locator(OPTIONS), `${cell}: the scoped lineage lists the page's testrun alone`).toHaveAttribute('data-testid', `run-switcher-opt-${world[own]}`)
  await expect(page.locator(SCOPE), `${cell}: the lineage scope is on`).toHaveAttribute('aria-pressed', 'true')
  await page.locator(SCOPE).click()
  await expect(page.locator(SCOPE), `${cell}: every testrun of the project`).toHaveAttribute('aria-pressed', 'false')
  // Wait for the scope-off list to settle and verify the immediate
  // (non-retrying) count before Escape so the reopen reads cached rows.
  const wantCount = WORLD.length - leftOut.length
  await optionsCount(page, wantCount, `${cell}: every testrun of the project settles before close`)
  expect(await page.locator(OPTIONS).count(), `${cell}: immediate pre-Escape options count holds every testrun`).toBe(wantCount)
  // a pointer toggle leaves focus on the scope button: Escape there closes
  // through the layer stack's one Esc owner, and the engine's exit fade
  // unmounts the panel (the next line's own fact)
  await page.keyboard.press('Escape')
  await expect(page.locator(PANEL), `${cell}: the panel closed`).toHaveCount(0)
  await trigger.click()
  await expect(page.locator(PANEL), `${cell}: the panel reopens`).toBeVisible()
  await optionsCount(page, wantCount, `${cell}: every testrun of the project is listed at the reopen`)
  const read = await readPanel(page)
  record(cell, 'at the reopen', read)
  return read
}

/** the filter typed a letter at a time (a real keyboard), then the cursor's
 *  index the cell reads next */
async function typeSlowly(page: Page, cell: string, text: string, cursorAt: number): Promise<void> {
  await page.locator(FILTER).pressSequentially(text, { delay: 40 })
  await cursorIndex(page, cursorAt, `${cell}: after "${text}"`)
}

/** the app's report route for a testrun of the world (it redirects the bare
 *  project path into the project's space) */
const reportPath = (key: string) => `/projects/${PROJECT}/testruns/${world[key]}/report`
/** the testrun a compare page shows (the id in its path), the base it
 *  compares against (the `base` query parameter) */
const compareTestrun = (page: Page) => new URL(page.url()).pathname.match(/\/testruns\/([^/]+)\/compare$/)?.[1] ?? null
const compareBase = (page: Page) => new URL(page.url()).searchParams.get('base')

// ── the cells ─────────────────────────────────────────────────────────────

test.describe('1440 by 900, a fine pointer', () => {
  test.use({ viewport: { width: 1440, height: 900 }, hasTouch: false })

  test('pin 1: over every testrun, "kept" typed a letter at a time keeps the cursor on the current testrun, at index 1; Enter leaves the page', async ({ page, clean }) => {
    const cell = 'pin 1'
    await page.goto(reportPath('three'))
    await appReady(page)
    const trigger = page.locator(TRAIL_SWITCHER).first()
    const atReopen = await openEveryRun(page, trigger, cell, 'three')
    expectWorldRows(atReopen, cell)
    expectCursorOn(atReopen, CURRENT, 2, `${cell}: the reopen parks the cursor on the current testrun (the open's law)`)
    await typeSlowly(page, cell, 'kept', 1)
    const afterKept = await readPanel(page)
    record(cell, 'after "kept"', afterKept)
    expect.soft(afterKept.rows, `${cell}: "kept" keeps four testruns and removes the newest`).toEqual(KEPT_ROWS)
    expectCursorOn(afterKept, CURRENT, 1, `${cell}: after "kept"`)
    const before = page.url()
    await page.keyboard.press('Enter')
    await panelGone(page, `${cell}: Enter closes the panel (nothing to open)`)
    console.log(`enter ${cell}: ${before} -> ${page.url()}; panels ${await panelCount(page)}`)
    expect.soft(page.url(), `${cell}: Enter on the current testrun leaves the URL`).toBe(before)
    clean(`${cell}: zero failed fetches`)
  })

  test('pin 2 (the Base selector): "kept" typed keeps the cursor on the base, at index 0; Enter leaves the base and the page', async ({ page, clean }) => {
    const cell = 'pin 2 (base)'
    await page.goto(`${reportPath('three').replace('/report', '/compare')}?base=${world.six}`)
    await appReady(page)
    const trigger = page.locator(COMPARE_ACTIONS).getByRole('button', { name: /^Choose the compare base run/ })
    await expect(trigger, `${cell}: the Base selector`).toHaveCount(1)
    await expect(trigger, `${cell}: the base is Kept six`).toHaveAccessibleName(/^Choose the compare base run: Kept six$/)
    const atReopen = await openEveryRun(page, trigger, cell, 'six', ['three'])
    expectWorldRows(atReopen, cell, 'three')
    await typeSlowly(page, cell, 'kept', 0)
    const afterKept = await readPanel(page)
    record(cell, 'after "kept"', afterKept)
    expectCursorOn(afterKept, 'Kept six', 0, `${cell}: after "kept"`)
    const before = page.url()
    await page.keyboard.press('Enter')
    await panelGone(page, `${cell}: Enter closes the panel (nothing to open)`)
    console.log(`enter ${cell}: ${before} -> ${page.url()}; panels ${await panelCount(page)}`)
    expect.soft(compareBase(page), `${cell}: Enter on the base leaves ?base=`).toBe(world.six)
    expect.soft(compareTestrun(page), `${cell}: Enter on the base leaves the page's testrun`).toBe(world.three)
    clean(`${cell}: zero failed fetches`)
  })

  test('pin 2 (the Current selector): "kept" typed keeps the cursor on the current testrun, at index 0; Enter leaves the page', async ({ page, clean }) => {
    const cell = 'pin 2 (current)'
    await page.goto(`${reportPath('three').replace('/report', '/compare')}?base=${world.six}`)
    await appReady(page)
    const trigger = page.locator(COMPARE_ACTIONS).getByRole('button', { name: /^Switch to another test run/ })
    await expect(trigger, `${cell}: the Current selector`).toHaveCount(1)
    await expect(trigger, `${cell}: the current testrun is Kept three`).toHaveAccessibleName(/^Switch to another test run: Kept three$/)
    const atReopen = await openEveryRun(page, trigger, cell, 'three', ['six'])
    expectWorldRows(atReopen, cell, 'six')
    await typeSlowly(page, cell, 'kept', 0)
    const afterKept = await readPanel(page)
    record(cell, 'after "kept"', afterKept)
    expectCursorOn(afterKept, CURRENT, 0, `${cell}: after "kept"`)
    const before = page.url()
    await page.keyboard.press('Enter')
    await panelGone(page, `${cell}: Enter closes the panel (nothing to open)`)
    console.log(`enter ${cell}: ${before} -> ${page.url()}; panels ${await panelCount(page)}`)
    expect.soft(compareTestrun(page), `${cell}: Enter on the current testrun leaves the page's testrun`).toBe(world.three)
    expect.soft(compareBase(page), `${cell}: Enter on the current testrun leaves ?base=`).toBe(world.six)
    clean(`${cell}: zero failed fetches`)
  })

  test('pin 3: "passed" typed leaves the current testrun out: the cursor on the first match; Enter opens it', async ({ page, clean }) => {
    const cell = 'pin 3'
    await page.goto(reportPath('three'))
    await appReady(page)
    const trigger = page.locator(TRAIL_SWITCHER).first()
    const atReopen = await openEveryRun(page, trigger, cell, 'three')
    expectWorldRows(atReopen, cell)
    await typeSlowly(page, cell, 'passed', 0)
    const afterPassed = await readPanel(page)
    record(cell, 'after "passed"', afterPassed)
    expect.soft(afterPassed.rows, `${cell}: "passed" removes the current testrun and keeps four`).toEqual(PASSED_ROWS)
    expectCursorOn(afterPassed, 'Dropped seven', 0, `${cell}: after "passed"`)
    await page.keyboard.press('Enter')
    await expect.soft(page, `${cell}: Enter opens the first match`).toHaveURL(reportUrl('seven'))
    await panelGone(page, `${cell}: Enter closes the panel`)
    console.log(`enter ${cell}: -> ${page.url()}; panels ${await panelCount(page)}`)
    clean(`${cell}: zero failed fetches`)
  })

  test('pin 4: the scope toggle, read at once: the cursor on the current testrun at index 2; Enter (focus back on the quick filter) leaves the page', async ({ page, clean }) => {
    const cell = 'pin 4'
    await page.goto(reportPath('three'))
    await appReady(page)
    const trigger = page.locator(TRAIL_SWITCHER).first()
    await trigger.click()
    await expect(page.locator(OPTIONS), `${cell}: the scoped lineage lists the current testrun alone`).toHaveAttribute('data-testid', `run-switcher-opt-${world.three}`)
    const atOpen = await readPanel(page)
    record(cell, 'at the open', atOpen)
    expectCursorOn(atOpen, CURRENT, 0, `${cell}: at the open`)
    await page.locator(SCOPE).click()
    await expect(page.locator(SCOPE), `${cell}: every testrun of the project`).toHaveAttribute('aria-pressed', 'false')
    await optionsCount(page, WORLD.length, `${cell}: every testrun of the project is listed`)
    const atToggle = await readPanel(page)
    record(cell, 'at the toggle', atToggle)
    expectWorldRows(atToggle, cell)
    expectCursorOn(atToggle, CURRENT, 2, `${cell}: at the toggle`)
    // a pointer toggle leaves focus on the scope button, where Enter would
    // re-toggle: the cell puts it back on the quick filter first
    await page.locator(FILTER).focus()
    expect(await page.locator(FILTER).evaluate((el) => document.activeElement === el), `${cell}: the quick filter holds focus`).toBe(true)
    const before = page.url()
    await page.keyboard.press('Enter')
    await panelGone(page, `${cell}: Enter closes the panel (nothing to open)`)
    console.log(`enter ${cell}: ${before} -> ${page.url()}; panels ${await panelCount(page)}`)
    expect.soft(page.url(), `${cell}: Enter on the current testrun leaves the URL`).toBe(before)
    clean(`${cell}: zero failed fetches`)
  })

  test('pin 5 (first walk): ArrowDown onto Kept two, "kept" typed: the cursor stays on Kept two, at index 2; Enter opens it', async ({ page, clean }) => {
    const cell = 'pin 5 (first walk)'
    await page.goto(reportPath('three'))
    await appReady(page)
    const trigger = page.locator(TRAIL_SWITCHER).first()
    const atReopen = await openEveryRun(page, trigger, cell, 'three')
    expectWorldRows(atReopen, cell)
    await page.keyboard.press('ArrowDown')
    await cursorIndex(page, 3, `${cell}: after ArrowDown`)
    const walked = await readPanel(page)
    record(cell, 'after ArrowDown', walked)
    expectCursorOn(walked, 'Kept two', 3, `${cell}: after ArrowDown`)
    await typeSlowly(page, cell, 'kept', 2)
    const afterKept = await readPanel(page)
    record(cell, 'after "kept"', afterKept)
    expect.soft(afterKept.rows, `${cell}: "kept" keeps four testruns and removes the newest`).toEqual(KEPT_ROWS)
    expectCursorOn(afterKept, 'Kept two', 2, `${cell}: after "kept"`)
    await page.keyboard.press('Enter')
    await expect.soft(page, `${cell}: Enter opens the walked testrun`).toHaveURL(reportUrl('two'))
    await panelGone(page, `${cell}: Enter closes the panel`)
    console.log(`enter ${cell}: -> ${page.url()}; panels ${await panelCount(page)}`)
    clean(`${cell}: zero failed fetches`)
  })

  test('pin 5 (second walk): ArrowDown twice onto Kept one, "kept" typed: the cursor stays on Kept one, at index 3; Enter opens it', async ({ page, clean }) => {
    const cell = 'pin 5 (second walk)'
    await page.goto(reportPath('three'))
    await appReady(page)
    const trigger = page.locator(TRAIL_SWITCHER).first()
    const atReopen = await openEveryRun(page, trigger, cell, 'three')
    expectWorldRows(atReopen, cell)
    await page.keyboard.press('ArrowDown')
    await page.keyboard.press('ArrowDown')
    await cursorIndex(page, 4, `${cell}: after ArrowDown twice`)
    const walked = await readPanel(page)
    record(cell, 'after ArrowDown twice', walked)
    expectCursorOn(walked, 'Kept one', 4, `${cell}: after ArrowDown twice`)
    await typeSlowly(page, cell, 'kept', 3)
    const afterKept = await readPanel(page)
    record(cell, 'after "kept"', afterKept)
    expect.soft(afterKept.rows, `${cell}: "kept" keeps four testruns and removes the newest`).toEqual(KEPT_ROWS)
    expectCursorOn(afterKept, 'Kept one', 3, `${cell}: after "kept"`)
    await page.keyboard.press('Enter')
    await expect.soft(page, `${cell}: Enter opens the walked testrun`).toHaveURL(reportUrl('one'))
    await panelGone(page, `${cell}: Enter closes the panel`)
    console.log(`enter ${cell}: -> ${page.url()}; panels ${await panelCount(page)}`)
    clean(`${cell}: zero failed fetches`)
  })
})
